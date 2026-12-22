package ink

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strconv"
)

// VarUse is how the story uses one global, from a static scan of its
// evaluation tokens (Uses). Counts are of token sites, not of plays.
type VarUse struct {
	// Decl is the declared value; Kind is the declaration's kind (KInt,
	// KBool, KFloat, KText, KDivertTarget or KList), which tells an
	// integer from a boolean.
	Decl Value
	Kind ObjKind
	// Reads counts the "VAR?" reads and variable diverts outside the
	// global declarations.
	Reads int
	// Assigns counts the assignments outside the global declarations: a
	// "VAR=" with "re", or a "temp=" with "re" naming the global.
	Assigns int
	// Literals are the distinct integer literals assigned, ascending.
	Literals []int
	// NonLiteral counts the assignments of anything but an integer
	// literal.
	NonLiteral int
	// Cmps are the distinct comparisons with an integer constant, with
	// the global on the left ("3 < x" is x > 3), in operator then
	// constant order.
	Cmps []Cmp
	// Printed is set when the value is printed ("VAR?" then "out").
	Printed bool
	// SubConst is set when a constant is subtracted from it and the
	// result is assigned back ("VAR? x", constant, "-", "VAR= x").
	SubConst bool
	// Ordered is set when it is an operand of <, >, <=, >= or of
	// arithmetic.
	Ordered bool
	// ByRef counts the times it is passed by reference to a function
	// ("^var"): the callee can assign it, out of the scan's sight, so a
	// rule that needs it never assigned, or assigned only one way, must
	// reject it. Each also counts as a read and in Other.
	ByRef int
	// Other counts the reads whose use the scan does not classify: a
	// truth test, a comparison with something other than a constant, an
	// argument, an assignment to another variable, and so on.
	Other int
}

// Cmp is one comparison of a global with a constant.
type Cmp struct {
	Op    string // ==, !=, <, >, <= or >=
	Const int
}

// sym is one value on the scan's symbolic evaluation stack.
type sym struct {
	kind  int    // symOther, symVar, symConst
	name  string // symVar: the global; symOther: the global a constant was subtracted from, if any
	val   int    // symConst
	subOf string // a value "name - constant"
}

const (
	symOther = iota
	symVar
	symConst
)

var flipped = map[string]string{"==": "==", "!=": "!=", "<": ">", ">": "<", "<=": ">=", ">=": "<="}

var arithmetic = map[string]bool{"+": true, "-": true, "*": true, "/": true, "%": true}

var ordering = map[string]bool{"<": true, ">": true, "<=": true, ">=": true}

// unaryNatives are the native functions of one argument.
var unaryNatives = map[string]bool{
	"_": true, "!": true, "INT": true, "FLOAT": true, "FLOOR": true, "CEILING": true,
	"LIST_INVERT": true, "LIST_ALL": true, "LIST_MIN": true, "LIST_MAX": true,
	"LIST_COUNT": true, "LIST_VALUE": true,
}

// usesScan holds the facts Uses gathers.
type usesScan struct {
	p     *Program
	use   map[string]*VarUse
	lits  map[string]map[int]bool
	cmps  map[string]map[Cmp]bool
	stack []sym
	str   int // depth of string building ("str" … "/str")
}

// Uses gives, for every declared global, how the story uses it. It reads
// each container's tokens in order with a symbolic evaluation stack, so
// a comparison, a print or an assignment is seen whatever tokens lie
// between the read and its use; what it cannot classify it counts in
// Other. The global declarations themselves are not scanned.
func (p *Program) Uses() map[string]VarUse {
	sc := &usesScan{p: p, use: map[string]*VarUse{}, lits: map[string]map[int]bool{}, cmps: map[string]map[Cmp]bool{}}
	for _, d := range p.decls {
		sc.use[d.Name] = &VarUse{Decl: declValue(d), Kind: d.Kind}
	}
	sc.top(p.Root)
	out := make(map[string]VarUse, len(sc.use))
	for name, u := range sc.use {
		for v := range sc.lits[name] {
			u.Literals = append(u.Literals, v)
		}
		sort.Ints(u.Literals)
		for c := range sc.cmps[name] {
			u.Cmps = append(u.Cmps, c)
		}
		sort.Slice(u.Cmps, func(i, j int) bool {
			if u.Cmps[i].Op != u.Cmps[j].Op {
				return u.Cmps[i].Op < u.Cmps[j].Op
			}
			return u.Cmps[i].Const < u.Cmps[j].Const
		})
		out[name] = *u
	}
	return out
}

func declValue(d Decl) Value {
	switch d.Kind {
	case KInt, KBool:
		return IntVal(d.Int)
	case KFloat:
		return FloatVal(float32(d.Float))
	case KText:
		return StringVal(d.Str)
	case KDivertTarget:
		return Value{Kind: ValDivert, Str: d.Str}
	}
	return Value{Kind: ValVoid}
}

// top scans c with a fresh stack: the root and every named-only child,
// which flow never falls into.
func (sc *usesScan) top(c *Object) {
	if c.Parent != nil && c.Parent.Parent == nil && c.Name == GlobalDeclName && c.Index < 0 {
		return
	}
	saved, savedStr := sc.stack, sc.str
	sc.stack, sc.str = nil, 0
	sc.content(c)
	sc.flush()
	sc.stack, sc.str = saved, savedStr
}

// content scans a container's content in order, carrying the stack into
// nested content containers (a conditional's branch starts with the
// divert that pops the condition pushed before it), then its named-only
// children.
func (sc *usesScan) content(c *Object) {
	for _, o := range c.Content {
		if o.Kind == KContainer {
			sc.content(o)
			continue
		}
		sc.token(o)
	}
	for _, n := range c.NamedOnly {
		sc.top(n)
	}
}

func (sc *usesScan) push(s sym) { sc.stack = append(sc.stack, s) }

func (sc *usesScan) pop() sym {
	if len(sc.stack) == 0 {
		return sym{}
	}
	s := sc.stack[len(sc.stack)-1]
	sc.stack = sc.stack[:len(sc.stack)-1]
	return s
}

// other counts a read whose use is not classified.
func (sc *usesScan) other(s sym) {
	if s.kind == symVar {
		sc.use[s.name].Other++
	}
}

// flush drops the whole stack: what is left on it has an unknown use.
func (sc *usesScan) flush() {
	for _, s := range sc.stack {
		sc.other(s)
	}
	sc.stack = sc.stack[:0]
}

func (sc *usesScan) token(o *Object) {
	// "str" … "/str" builds a string: its text and glue push nothing, but
	// the evaluation inside it (an interpolated value, a conditional) is
	// scanned like any other, and the finished string is one value.
	if o.Kind == KCmd && o.Text == "str" {
		sc.str++
		return
	}
	if o.Kind == KCmd && o.Text == "/str" {
		if sc.str > 0 {
			sc.str--
		}
		sc.push(sym{})
		return
	}
	switch o.Kind {
	case KInt, KBool:
		sc.push(sym{kind: symConst, val: o.Int})
	case KFloat, KDivertTarget, KList, KCountRef:
		sc.push(sym{})
	case KVarPointer:
		// A global passed by reference: the callee can read or assign it.
		if u := sc.use[o.Text]; u != nil {
			u.Reads++
			u.Other++
			u.ByRef++
		}
		sc.push(sym{})
	case KVarRef:
		if u := sc.use[o.Text]; u != nil {
			u.Reads++
			sc.push(sym{kind: symVar, name: o.Text})
		} else {
			sc.push(sym{})
		}
	case KNative:
		sc.native(o.Text)
	case KCmd:
		sc.command(o.Text)
	case KAssign:
		sc.assign(o)
	case KDivert:
		sc.divert(o)
	case KChoice:
		for _, f := range []int{ChoiceHasCondition, ChoiceHasStartContent, ChoiceHasChoiceOnly} {
			if o.Flags&f != 0 {
				sc.other(sc.pop())
			}
		}
	}
}

func (sc *usesScan) native(name string) {
	if unaryNatives[name] {
		a := sc.pop()
		switch {
		case name == "_" && a.kind == symConst:
			sc.push(sym{kind: symConst, val: -a.val})
			return
		case name == "_" && a.kind == symVar:
			sc.use[a.name].Ordered = true
		default:
			sc.other(a)
		}
		sc.push(sym{})
		return
	}
	b, a := sc.pop(), sc.pop()
	_, isCmp := flipped[name]
	switch {
	case isCmp && a.kind == symVar && b.kind == symConst:
		sc.compare(a.name, name, b.val)
	case isCmp && a.kind == symConst && b.kind == symVar:
		sc.compare(b.name, flipped[name], a.val)
	case ordering[name] || arithmetic[name]:
		for _, s := range []sym{a, b} {
			if s.kind == symVar {
				sc.use[s.name].Ordered = true
			}
		}
		if name == "-" && a.kind == symVar && b.kind == symConst {
			sc.push(sym{subOf: a.name})
			return
		}
	default:
		sc.other(a)
		sc.other(b)
	}
	sc.push(sym{})
}

func (sc *usesScan) compare(name, op string, c int) {
	if ordering[op] {
		sc.use[name].Ordered = true
	}
	m := sc.cmps[name]
	if m == nil {
		m = map[Cmp]bool{}
		sc.cmps[name] = m
	}
	m[Cmp{Op: op, Const: c}] = true
}

func (sc *usesScan) command(name string) {
	switch name {
	case "ev", "/ev", "nop", "thread", "#", "/#":
	case "out":
		if a := sc.pop(); a.kind == symVar {
			sc.use[a.name].Printed = true
		}
	case "pop":
		sc.other(sc.pop())
	case "du":
		if len(sc.stack) > 0 {
			sc.push(sc.stack[len(sc.stack)-1])
		} else {
			sc.push(sym{})
		}
	case "visit", "turns", "choiceCnt", "void":
		sc.push(sym{})
	case "readc", "turn", "srnd", "lrnd":
		sc.other(sc.pop())
		if name != "srnd" {
			sc.push(sym{})
		}
	case "rnd", "seq", "listInt":
		sc.other(sc.pop())
		sc.other(sc.pop())
		sc.push(sym{})
	case "range":
		sc.other(sc.pop())
		sc.other(sc.pop())
		sc.other(sc.pop())
		sc.push(sym{})
	default:
		// "done", "end", "~ret", "->->" and anything unknown: the flow
		// leaves, or the stack effect is not known.
		sc.flush()
	}
}

func (sc *usesScan) assign(o *Object) {
	v := sc.pop()
	u := sc.use[o.Text]
	if u == nil || !(o.Global || !o.NewDecl) {
		// A temporary: the value read into it is not followed.
		sc.other(v)
		return
	}
	u.Assigns++
	switch {
	case v.kind == symConst:
		m := sc.lits[o.Text]
		if m == nil {
			m = map[int]bool{}
			sc.lits[o.Text] = m
		}
		m[v.val] = true
		return
	case v.subOf == o.Text:
		u.SubConst = true
	default:
		sc.other(v)
	}
	u.NonLiteral++
}

func (sc *usesScan) divert(o *Object) {
	if o.Var {
		if u := sc.use[o.Text]; u != nil {
			u.Reads++
			u.Other++
		}
	}
	switch o.Call {
	case CallFunction:
		sc.flush()
		return
	case CallExternal:
		for i := 0; i < int(o.ExArgs); i++ {
			sc.other(sc.pop())
		}
		sc.push(sym{})
		return
	}
	if o.Cond {
		sc.other(sc.pop())
	}
}

// pos is a place in the flow: an index in a container's content.
type pos struct {
	c *Object
	i int
}

// reach walks the static flow graph from the start of the root: each
// container's content in order, into nested content containers and on
// past them, along diverts, choice targets and every divert target
// literal (which covers the "$r" returns of choice content), stopping at
// unconditional diverts, variable diverts, "end", "done", returns and
// tunnel returns. Falling off the end of a content container goes on
// after it in its parent; a named-only container falls nowhere. It
// returns every object reached, a set that must not be written: it is
// worked out once and kept.
func (p *Program) reach() objSet {
	p.reachOnce.Do(func() { p.reached = p.findReach() })
	return p.reached
}

// objSet is a set of one program's objects, one bit per object number.
type objSet []uint64

func newObjSet(p *Program) objSet { return make(objSet, (p.count+63)/64) }

func (s objSet) has(o *Object) bool { return s[o.num>>6]&(1<<(o.num&63)) != 0 }

func (s objSet) add(o *Object) { s[o.num>>6] |= 1 << (o.num & 63) }

// findReach is reach, worked out.
func (p *Program) findReach() objSet {
	// seen holds the places walked from: the place (c, i) is kept as the
	// object at c.Content[i] in seen, and the end of c, (c,
	// len(c.Content)), as c in seenEnd. Each object is in one place only.
	seen, seenEnd, got := newObjSet(p), newObjSet(p), newObjSet(p)
	saw := func(at pos) bool {
		if at.i < len(at.c.Content) {
			return seen.has(at.c.Content[at.i])
		}
		return seenEnd.has(at.c)
	}
	mark := func(at pos) {
		if at.i < len(at.c.Content) {
			seen.add(at.c.Content[at.i])
		} else {
			seenEnd.add(at.c)
		}
	}
	work := []pos{{p.Root, 0}}
	add := func(from *Object, path string) {
		t, err := ResolvePath(from, path)
		if err != nil {
			return
		}
		if t.Kind == KContainer {
			work = append(work, pos{t, 0})
		} else if t.Parent != nil && t.Index >= 0 {
			work = append(work, pos{t.Parent, t.Index})
		}
	}
	for len(work) > 0 {
		at := work[len(work)-1]
		work = work[:len(work)-1]
		if saw(at) {
			continue
		}
		mark(at)
		got.add(at.c)
		c, i := at.c, at.i
		stopped := false
		for ; i < len(c.Content) && !stopped; i++ {
			o := c.Content[i]
			if i > at.i && seen.has(o) {
				stopped = true
				break
			}
			seen.add(o)
			got.add(o)
			switch o.Kind {
			case KContainer:
				work = append(work, pos{o, 0})
				stopped = true
			case KDivert:
				if !o.Var {
					add(o, o.Target)
				}
				thread := i > 0 && c.Content[i-1].Kind == KCmd && c.Content[i-1].Text == "thread"
				if o.Call == CallNone && !o.Cond && !thread {
					stopped = true
				}
			case KDivertTarget:
				if t, err := ResolvePath(p.Root, o.Target); err == nil {
					if t.Kind == KContainer {
						work = append(work, pos{t, 0})
					} else if t.Parent != nil && t.Index >= 0 {
						work = append(work, pos{t.Parent, t.Index})
					}
				}
			case KChoice:
				add(o, o.Target)
			case KCmd:
				switch o.Text {
				case "end", "done", "~ret", "->->":
					stopped = true
				}
			}
		}
		if !stopped && c.Parent != nil && c.Index >= 0 {
			work = append(work, pos{c.Parent, c.Index + 1})
		}
	}
	return got
}

// Ends lists the ids (EndID) of the "end" commands reachable through the
// static flow graph, and, when last is set (the story's last part, where
// "done" ends the story), of the reachable "done" commands too. The ids
// are sorted and distinct.
func (p *Program) Ends(last bool) []string {
	got := p.reach()
	ids := map[string]bool{}
	p.Root.Walk(func(o *Object) bool {
		if o.Kind == KCmd && got.has(o) && (o.Text == "end" || last && o.Text == "done") {
			ids[EndID(o)] = true
		}
		return true
	})
	return sortedKeys(ids)
}

// ChoicePoints lists, sorted, the paths of the choice points reachable
// through the static flow graph.
func (p *Program) ChoicePoints() []string {
	got := p.reach()
	var out []string
	p.Root.Walk(func(o *Object) bool {
		if o.Kind == KChoice && got.has(o) {
			out = append(out, o.Path())
		}
		return true
	})
	sort.Strings(out)
	return out
}

// Named is the knot or stitch o is in, by names: "knot", "knot.stitch",
// or "" outside every knot. It ignores the indices and the inner
// container names a weave adds, so an inserted line does not change it.
func Named(o *Object) string {
	knot := o.Knot()
	if knot == nil {
		return ""
	}
	for s := o; s != nil && s != knot; s = s.Parent {
		if s.Parent == knot && s.Index < 0 {
			return knot.Name + "." + s.Name
		}
	}
	return knot.Name
}

// namedContainer is the container Named names: the stitch, the knot, or
// the root outside every knot. A knot's named-only children are its
// stitches: inklecate puts a weave's inner containers (choice content,
// gathers) in the knot's content, never beside its stitches.
func namedContainer(o *Object) *Object {
	knot := o.Knot()
	if knot == nil {
		return o.Root()
	}
	for s := o; s != nil && s != knot; s = s.Parent {
		if s.Parent == knot && s.Index < 0 {
			return s
		}
	}
	return knot
}

// EndID is the content-hash id of an "end" or "done" command: 16 hex
// digits of SHA-256 over the command, its knot or stitch (Named), the
// static text of the last line before it in flow (endKey), and how many
// earlier commands of the same kind in that container have the same
// line. A line inserted anywhere off the way to it (in another knot, in
// a sibling choice branch, a new choice in the menu above it) leaves it
// unchanged; editing that line, or moving the ending to another knot or
// stitch, changes it.
func EndID(o *Object) string {
	box := namedContainer(o)
	key, seen, past := endKey(box, o), 0, false
	box.Walk(func(x *Object) bool {
		if past || x == o {
			past = true
			return false
		}
		// The root's knots and a knot's stitches have ids of their own.
		if x != box && x.Parent == box && x.Index < 0 && (box.Parent == nil || box.Parent.Parent == nil) {
			return false
		}
		if x.Kind == KCmd && x.Text == o.Text && endKey(box, x) == key {
			seen++
		}
		return true
	})
	h := sha256.Sum256([]byte(o.Text + "\x00" + Named(o) + "\x00" + key + "\x00" + strconv.Itoa(seen)))
	return hex.EncodeToString(h[:])[:16]
}

// endKey is the last line before o on its own way down from box: in each
// container from box to o's, the content before the child that holds o
// (for a named-only child, such as a choice's content, the content before
// the choice point that leads to it), into nested content containers but
// not their named-only children, and leaving out string building, so a
// choice's label is no line. The text after the last line break counts
// when there is some. "" when there is no line.
func endKey(box, o *Object) string {
	var chain []*Object
	for x := o; x != nil && x != box; x = x.Parent {
		chain = append(chain, x)
	}
	line, cur, str := "", "", 0
	var scan func(c *Object, upto int)
	scan = func(c *Object, upto int) {
		for _, x := range c.Content[:upto] {
			switch {
			case x.Kind == KContainer:
				scan(x, len(x.Content))
			case x.Kind == KCmd && x.Text == "str":
				str++
			case x.Kind == KCmd && x.Text == "/str":
				if str > 0 {
					str--
				}
			case str > 0:
			case x.Kind == KText:
				cur += x.Text
			case x.Kind == KNewline || x.Kind == KDivert || x.Kind == KChoice:
				if cur != "" {
					line, cur = cur, ""
				}
			}
		}
	}
	c := box
	for i := len(chain) - 1; i >= 0; i-- {
		x := chain[i]
		upto := x.Index
		if upto < 0 || upto > len(c.Content) {
			upto = choiceInto(c, x)
		}
		scan(c, upto)
		c = x
	}
	if cur != "" {
		return cur
	}
	return line
}

// choiceInto is how much of c's content comes before the way into its
// named-only child n: up to the choice point or divert in c's content
// (at any depth) that targets n, or all of it when none does.
func choiceInto(c, n *Object) int {
	for i, x := range c.Content {
		found := false
		x.Walk(func(y *Object) bool {
			if (y.Kind == KChoice || y.Kind == KDivert && !y.Var) && !found {
				if t, err := ResolvePath(y, y.Target); err == nil && t == n {
					found = true
				}
			}
			return !found && (y == x || y.Index >= 0)
		})
		if found {
			return i
		}
	}
	return len(c.Content)
}
