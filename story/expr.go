package story

import (
	"fmt"
	"math"
	"math/rand/v2"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Vars are a playthrough's variables, by name without the $: each value a
// float64, a string, or a list, a []any of them, as JSON keeps them. A
// variable not set is 0. A list is never changed in place: each change
// makes a new one, so copies of Vars made with maps.Clone, a checkpoint's
// say, keep theirs.
type Vars map[string]any

// Visits are the times each passage has been entered in a playthrough,
// by name, the passage being played included.
type Visits map[string]int

func (e env) intN(n int) int {
	if e.sim != nil {
		if e.sim.rng == nil {
			e.sim.random = e.sim.random || n > 1
			return 0
		}
		return e.sim.rng.IntN(n)
	}
	return rand.IntN(n)
}

// env is what an expression reads: the playthrough's variables, the
// passage's temporary ones (_name), which last until the next passage, and
// the visits, with the passage visited() alone counts.
type env struct {
	sim        *simulation
	vars, temp Vars
	seen       Visits
	here       string
	prev       string // the passage played before this one, as previous() reads it
}

// node is a parsed expression.
type node interface {
	eval(e env) any
}

type (
	lit    struct{ val any }
	varRef struct {
		name string
		temp bool // _name, not $name
	}
	unary struct {
		op string
		x  node
	}
	binary struct {
		op   string
		l, r node
	}
	visited  struct{ name string }  // visited("name"), or visited(): the passage played
	either   struct{ args []node }  // either(a, b, …): one of them, at random
	random   struct{ lo, hi node }  // random(a, b): a whole number from a to b, at random
	previous struct{}               // previous(): the passage played before this one
	list     struct{ items []node } // [a, b, …]: a list
	index    struct{ x, i node }    // x[i]: a list's item, from 0
	method   struct {               // x.name(): x as text, in lower or upper case
		x    node
		name string // lowercase
	}
)

func (previous) eval(e env) any { return e.prev }

func (n list) eval(e env) any {
	out := make([]any, 0, len(n.items))
	for _, x := range n.items {
		out = append(out, n.item(x.eval(e)))
	}
	return out
}

// item is x as a list holds it: a value, or a list's copy.
func (list) item(x any) any {
	if l, ok := x.([]any); ok {
		return slices.Clone(l)
	}
	return x
}

// eval is the list's item at the index, nil (read as not set) if x is
// not a list or has none there.
func (n index) eval(e env) any {
	l, ok := n.x.eval(e).([]any)
	k := num(n.i.eval(e))
	if !ok || k != math.Trunc(k) || k < 0 || k >= float64(len(l)) {
		return nil
	}
	return l[int(k)]
}

func (n method) eval(e env) any {
	switch t := Format(n.x.eval(e)); n.name {
	case "tolowercase":
		return strings.ToLower(t)
	case "touppercase":
		return strings.ToUpper(t)
	default: // as the apps' engine reads any other: the value as text
		return t
	}
}

// methods are the methods on a value an expression knows, by lowercase
// name; any other reads as the value, as text.
var methods = map[string]bool{"tolowercase": true, "touppercase": true}

func (n random) eval(e env) any {
	lo, hi := math.Round(num(n.lo.eval(e))), math.Round(num(n.hi.eval(e)))
	if hi < lo {
		lo, hi = hi, lo
	}
	if hi-lo > 1e9 {
		return lo
	}
	return lo + float64(e.intN(int(hi-lo)+1))
}

func (n lit) eval(env) any { return n.val }

// set reports whether the variable has been set.
func (n varRef) set(e env) bool {
	v := e.vars
	if n.temp {
		v = e.temp
	}
	_, ok := v[n.name]
	return ok
}

func (n varRef) eval(e env) any {
	v := e.vars
	if n.temp {
		v = e.temp
	}
	if x, ok := v[n.name]; ok {
		return x
	}
	return 0.0
}

func (n visited) eval(e env) any {
	if n.name == "" {
		return float64(e.seen[e.here])
	}
	return float64(e.seen[n.name])
}

func (n either) eval(e env) any { return n.args[e.intN(len(n.args))].eval(e) }

func (n unary) eval(e env) any {
	x := n.x.eval(e)
	switch n.op {
	case "not":
		return boolVal(!truthy(x))
	case "-":
		return -num(x)
	}
	return x
}

func (n binary) eval(e env) any {
	switch n.op {
	case "and":
		return boolVal(truthy(n.l.eval(e)) && truthy(n.r.eval(e)))
	case "or":
		return boolVal(truthy(n.l.eval(e)) || truthy(n.r.eval(e)))
	}
	l, r := n.l.eval(e), n.r.eval(e)
	switch n.op {
	case "==":
		return boolVal(equal(l, r))
	case "!=":
		return boolVal(!equal(l, r))
	case "<", "<=", ">", ">=":
		c := compare(l, r)
		return boolVal(n.op == "<" && c < 0 || n.op == "<=" && c <= 0 || n.op == ">" && c > 0 || n.op == ">=" && c >= 0)
	case "+":
		if ls, ok := l.(string); ok {
			return ls + Format(r)
		}
		if rs, ok := r.(string); ok {
			return Format(l) + rs
		}
		return finite(num(l) + num(r))
	case "-":
		return finite(num(l) - num(r))
	case "*":
		return finite(num(l) * num(r))
	case "/":
		if d := num(r); d != 0 {
			return finite(num(l) / d)
		}
		return 0.0
	case "%":
		if d := num(r); d != 0 {
			return math.Mod(num(l), d)
		}
		return 0.0
	}
	return 0.0
}

// finite is a sum, 0 for one past the largest, which JSON can't save.
func finite(f float64) float64 {
	if math.IsInf(f, 0) || math.IsNaN(f) {
		return 0
	}
	return f
}

// boolVal is a condition's result as a value: 1 or 0.
func boolVal(b bool) any {
	if b {
		return 1.0
	}
	return 0.0
}

// truthy reports whether x counts as true: a number not 0, a string not
// "", a list not empty.
func truthy(x any) bool {
	switch x := x.(type) {
	case string:
		return x != "" && x != "false"
	case float64:
		return x != 0
	case []any:
		return len(x) > 0
	}
	return false
}

// num is x as a number: a string that reads as one, else 0.
func num(x any) float64 {
	switch x := x.(type) {
	case float64:
		return x
	case string:
		if f, ok := number(x); ok {
			return f
		}
	}
	return 0
}

// numeric is text that is wholly a number.
var numeric = regexp.MustCompile(`^[+-]?(?:[0-9]+\.?[0-9]*|\.[0-9]+)(?:[eE][+-]?[0-9]+)?$`)

// number is text as the number it wholly is, if it is one.
func number(text string) (float64, bool) {
	text = strings.TrimSpace(text)
	if !numeric.MatchString(text) {
		return 0, false
	}
	f, err := strconv.ParseFloat(text, 64)
	return f, err == nil
}

// numbers is a and b as numbers to compare: both numbers, or one of them
// and the other text that is wholly a number, as Twine's JavaScript
// compares them: "10" gt 9.
func numbers(a, b any) (float64, float64, bool) {
	as, atext := a.(string)
	bs, btext := b.(string)
	if !atext && !btext {
		return num(a), num(b), true
	}
	if x, ok := a.(float64); ok {
		y, ok := number(bs)
		return x, y, ok
	}
	if y, ok := b.(float64); ok {
		x, ok := number(as)
		return x, y, ok
	}
	return 0, 0, false
}

// equal compares as numbers those numbers gives, else as text; two lists
// item by item, and a list never equals a value of another kind.
func equal(a, b any) bool {
	al, alist := a.([]any)
	bl, blist := b.([]any)
	if alist || blist {
		return alist && blist && slices.EqualFunc(al, bl, equal)
	}
	if x, y, ok := numbers(a, b); ok {
		return x == y
	}
	return Format(a) == Format(b)
}

// compare orders as numbers those numbers gives, else as text.
func compare(a, b any) int {
	if x, y, ok := numbers(a, b); ok {
		switch {
		case x < y:
			return -1
		case x > y:
			return 1
		}
		return 0
	}
	return strings.Compare(Format(a), Format(b))
}

// Format is a value as text shows it: a whole number without decimals; a
// list as "[a, b]", as the apps' engine prints one.
func Format(x any) string {
	switch x := x.(type) {
	case string:
		return x
	case []any:
		items := make([]string, len(x))
		for i, v := range x {
			items[i] = Format(v)
		}
		return "[" + strings.Join(items, ", ") + "]"
	case float64:
		if x == math.Trunc(x) && math.Abs(x) < 1e15 {
			return strconv.FormatInt(int64(x), 10)
		}
		return strconv.FormatFloat(x, 'f', -1, 64)
	}
	return ""
}

// words maps the word operators to the symbols the parser uses. null
// reads as 0, the value of a variable never set.
var words = map[string]string{
	"is": "==", "eq": "==", "isnot": "!=", "neq": "!=", "gt": ">", "gte": ">=", "lt": "<", "lte": "<=",
	"and": "and", "or": "or", "not": "not", "true": "true", "false": "false", "null": "false", "to": "to",
}

// token is one piece of an expression.
type token struct {
	kind string // "num", "str", "var", "temp", "op", "("/")", "["/"]", ",", "visited", "either", "random", "previous", "method"
	text string
	num  float64
	bare bool // a "str" that was a word no expression knows, read as its text
	// curly is a "str" that was a word in typographic quotes, “Bob”,
	// read with its quotes, as the apps' engine has it.
	curly bool
	at    int // where it starts in the expression
}

// curlyQuotes are the typographic quotes a word may start with.
var curlyQuotes = []string{"“", "”", "„", "«", "‘", "’", "‚"}

// tokenize splits an expression. A lone "=" is kept as "=" for the caller
// to read as assignment or, in a condition, equality.
func tokenize(s string) ([]token, error) {
	var out []token
	mark, start := 0, 0 // the tokens the last step made start at start
	placed := func() {
		for k := mark; k < len(out); k++ {
			out[k].at = start
		}
	}
	for i := 0; i < len(s); {
		placed()
		mark, start = len(out), i
		c := s[i]
		if q := curlyAt(s[i:]); q > 0 {
			// A word in typographic quotes, to a space, ">" or ")": its
			// own text, quotes and all, as the apps' engine compares it.
			j := i + q
			for j < len(s) && strings.IndexByte(" \t>)", s[j]) < 0 {
				j++
			}
			out = append(out, token{kind: "str", text: s[i:j], curly: true})
			i = j
			continue
		}
		switch {
		case c == ' ' || c == '\t':
			i++
		case c == '"' || c == '\'':
			j := strings.IndexByte(s[i+1:], c)
			if j < 0 {
				return nil, fmt.Errorf("a string with no closing quote")
			}
			out = append(out, token{kind: "str", text: s[i+1 : i+1+j]})
			i += j + 2
		case c == '$' || c == '_':
			j := i + 1
			for j < len(s) && isWordByte(s[j]) {
				j++
			}
			if j == i+1 {
				return nil, fmt.Errorf("a %c with no name", c)
			}
			kind := "var"
			if c == '_' {
				kind = "temp" // a temporary variable, as SugarCube's _name
			}
			out = append(out, token{kind: kind, text: s[i+1 : j]})
			i = j
		case c >= '0' && c <= '9' || c == '.' && i+1 < len(s) && s[i+1] >= '0' && s[i+1] <= '9':
			j := i
			for j < len(s) && (s[j] >= '0' && s[j] <= '9' || s[j] == '.') {
				j++
			}
			f, err := strconv.ParseFloat(s[i:j], 64)
			if err != nil {
				return nil, fmt.Errorf("a bad number %q", s[i:j])
			}
			out = append(out, token{kind: "num", num: f})
			i = j
		case strings.IndexByte("(),[]", c) >= 0:
			out = append(out, token{kind: string(c)})
			i++
		case c == "."[0] && i+1 < len(s) && isWordByte(s[i+1]):
			// .name(), a method on the value before it.
			j := i + 1
			for j < len(s) && isWordByte(s[j]) {
				j++
			}
			out = append(out, token{kind: "method", text: strings.ToLower(s[i+1 : j])})
			i = j
		case isWordByte(c):
			j := i
			for j < len(s) && isWordByte(s[j]) {
				j++
			}
			w := strings.ToLower(s[i:j])
			if w == "visited" || w == "either" || w == "random" || w == "previous" && strings.HasPrefix(strings.TrimLeft(s[j:], " \t"), "(") {
				out = append(out, token{kind: w})
				i = j
				continue
			}
			op, ok := words[w]
			if !ok {
				k := j
				for k < len(s) && strings.IndexByte(" \t", s[k]) >= 0 {
					k++
				}
				if strings.HasPrefix(s[k:], "(") {
					return nil, fmt.Errorf("an unknown function %q", s[i:j])
				}
				// A word no expression knows is its own text, as apps
				// reading Twee have it: <<set $place to home>>.
				out = append(out, token{kind: "str", text: s[i:j], bare: true})
				i = j
				continue
			}
			if op == "==" && w == "is" { // "is not" is !=
				k := i + len(w)
				for k < len(s) && (s[k] == ' ' || s[k] == '\t') {
					k++
				}
				if e := k + 3; e <= len(s) && strings.EqualFold(s[k:e], "not") && (e == len(s) || !isWordByte(s[e])) {
					op, j = "!=", e
				}
			}
			switch op {
			case "true":
				out = append(out, token{kind: "num", num: 1})
			case "false":
				out = append(out, token{kind: "num", num: 0})
			default:
				out = append(out, token{kind: "op", text: op})
			}
			i = j
		default:
			for _, op := range []string{"===", "!==", "==", "!=", ">=", "<=", "&&", "||", "+=", "-=", "*=", "/=", "=", "<", ">", "!", "+", "-", "*", "/", "%"} {
				if strings.HasPrefix(s[i:], op) {
					width := len(op)
					switch op {
					case "===":
						op = "=="
					case "!==":
						op = "!="
					case "&&":
						op = "and"
					case "||":
						op = "or"
					case "!":
						op = "not"
					}
					out = append(out, token{kind: "op", text: op})
					i += width
					goto next
				}
			}
			return nil, fmt.Errorf("an unexpected %q", string(c))
		next:
		}
	}
	placed()
	return out, nil
}

// curlyAt is the length of the typographic quote s starts with, 0 if it
// starts with none.
func curlyAt(s string) int {
	for _, q := range curlyQuotes {
		if strings.HasPrefix(s, q) {
			return len(q)
		}
	}
	return 0
}

// isWordByte reports whether c can be part of a name or word.
func isWordByte(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

// parser is a precedence-climbing parser over tokens.
type parser struct {
	toks []token
	i    int
	cond bool   // in a condition, a lone "=" is equality
	src  string // the expression the tokens are of
}

// precedence of the binary operators; higher binds tighter.
var precedence = map[string]int{
	"or": 1, "and": 2,
	"==": 3, "!=": 3, "=": 3,
	"<": 4, "<=": 4, ">": 4, ">=": 4,
	"+": 5, "-": 5,
	"*": 6, "/": 6, "%": 6,
}

func (p *parser) peek() *token {
	if p.i < len(p.toks) {
		return &p.toks[p.i]
	}
	return nil
}

func (p *parser) expr(min int) (node, error) {
	l, err := p.primary()
	if err != nil {
		return nil, err
	}
	for {
		t := p.peek()
		if t == nil || t.kind != "op" {
			return l, nil
		}
		op := t.text
		if op == "=" && !p.cond {
			return l, nil
		}
		prec, ok := precedence[op]
		if !ok || prec < min {
			return l, nil
		}
		p.i++
		r, err := p.expr(prec + 1)
		if err != nil {
			return nil, err
		}
		if op == "=" {
			op = "=="
		}
		l = binary{op: op, l: l, r: r}
	}
}

// primary is a value, with any index or method after it: $bag[0],
// $name.toLowerCase().
func (p *parser) primary() (node, error) {
	n, err := p.operand()
	for err == nil {
		t := p.peek()
		switch {
		case t != nil && t.kind == "[":
			p.i++
			var k node
			if k, err = p.expr(1); err != nil {
				return nil, err
			}
			if c := p.peek(); c == nil || c.kind != "]" {
				return nil, fmt.Errorf("a [ with no ]")
			}
			p.i++
			n = index{x: n, i: k}
		case t != nil && t.kind == "method":
			p.i++
			if c := p.peek(); c == nil || c.kind != "(" || p.i+1 >= len(p.toks) || p.toks[p.i+1].kind != ")" {
				return nil, fmt.Errorf("a method .%s that isn't .%s()", t.text, t.text)
			}
			p.i += 2
			n = method{x: n, name: t.text}
		default:
			return n, nil
		}
	}
	return nil, err
}

// operand is a value, a bracketed expression, or one with an operator
// before it.
func (p *parser) operand() (node, error) {
	t := p.peek()
	if t == nil {
		return nil, fmt.Errorf("an expression that ends too soon")
	}
	p.i++
	switch t.kind {
	case "num":
		return lit{t.num}, nil
	case "str":
		return lit{t.text}, nil
	case "var":
		return varRef{name: t.text}, nil
	case "temp":
		return varRef{name: t.text, temp: true}, nil
	case "visited":
		if c := p.peek(); c == nil || c.kind != "(" {
			return nil, fmt.Errorf("visited with no ()")
		}
		p.i++
		var n visited
		if c := p.peek(); c != nil && c.kind == "str" {
			n.name = strings.TrimSpace(c.text)
			p.i++
		}
		if c := p.peek(); c == nil || c.kind != ")" {
			return nil, fmt.Errorf("visited( with no )")
		}
		p.i++
		return n, nil
	case "random":
		if c := p.peek(); c == nil || c.kind != "(" {
			return nil, fmt.Errorf("random with no ()")
		}
		p.i++
		lo, err := p.expr(1)
		if err != nil {
			return nil, err
		}
		if c := p.peek(); c == nil || c.kind != "," {
			return nil, fmt.Errorf("random( with no second number")
		}
		p.i++
		hi, err := p.expr(1)
		if err != nil {
			return nil, err
		}
		if c := p.peek(); c == nil || c.kind != ")" {
			return nil, fmt.Errorf("random( with no )")
		}
		p.i++
		return random{lo: lo, hi: hi}, nil
	case "previous":
		if c := p.peek(); c == nil || c.kind != "(" || p.i+1 >= len(p.toks) || p.toks[p.i+1].kind != ")" {
			return nil, fmt.Errorf("previous that isn't previous()")
		}
		p.i += 2
		return previous{}, nil
	case "either":
		if c := p.peek(); c == nil || c.kind != "(" {
			return nil, fmt.Errorf("either with no ()")
		}
		p.i++
		open := p.i
		n, err := p.eitherArgs()
		if err != nil {
			if raw, ok := p.rawArgs(open); ok {
				return raw, nil
			}
		}
		return n, err
	case "[": // a list: [], [a, b]
		var n list
		if c := p.peek(); c != nil && c.kind == "]" {
			p.i++
			return n, nil
		}
		for {
			x, err := p.expr(1)
			if err != nil {
				return nil, err
			}
			n.items = append(n.items, x)
			c := p.peek()
			if c != nil && c.kind == "," {
				p.i++
				continue
			}
			if c == nil || c.kind != "]" {
				return nil, fmt.Errorf("a [ with no ]")
			}
			p.i++
			return n, nil
		}
	case "(":
		n, err := p.expr(1)
		if err != nil {
			return nil, err
		}
		if c := p.peek(); c == nil || c.kind != ")" {
			return nil, fmt.Errorf("a ( with no )")
		}
		p.i++
		return n, nil
	case "op":
		switch t.text {
		case "not": // binds tighter than any binary operator, as in JavaScript
			x, err := p.primary()
			return unary{op: "not", x: x}, err
		case "-":
			x, err := p.primary()
			return unary{op: "-", x: x}, err
		}
	}
	if t.kind == ")" || t.kind == "," || t.kind == "]" {
		return nil, fmt.Errorf("an unexpected %s", t.kind)
	}
	if t.kind == "method" {
		return nil, fmt.Errorf("an unexpected \".\"")
	}
	return nil, fmt.Errorf("an unexpected %q", t.text)
}

// eitherArgs is either( … )'s arguments, after its "(", to its ")": a
// comma before the ")" ends them.
func (p *parser) eitherArgs() (node, error) {
	var n either
	for {
		x, err := p.expr(1)
		if err != nil {
			return nil, err
		}
		n.args = append(n.args, x)
		c := p.peek()
		if c != nil && c.kind == "," {
			p.i++
			if c := p.peek(); c != nil && c.kind == ")" && len(n.args) > 0 {
				p.i++
				return n, nil
			}
			continue
		}
		if c == nil || c.kind != ")" {
			return nil, fmt.Errorf("either( with no )")
		}
		p.i++
		return n, nil
	}
}

// rawArgs reads either( … )'s arguments, from token open, after its "(",
// as the apps' engine does where they aren't expressions, "either(Alice
// Smith, Bob)": the text to its ")" cut at each comma, each item trimmed
// and its quotes dropped, empty ones at the end left out.
func (p *parser) rawArgs(open int) (node, bool) {
	depth := 0
	for k := open; k < len(p.toks); k++ {
		switch p.toks[k].kind {
		case "(":
			depth++
		case ")":
			if depth > 0 {
				depth--
				continue
			}
			from, to := p.toks[open-1].at+1, p.toks[k].at
			if open == k {
				from = to
			}
			if from > to || to > len(p.src) {
				return nil, false
			}
			n, ok := rawEither(p.src[from:to])
			if ok {
				p.i = k + 1
				for j := open; j < k; j++ { // its words are items, not words read as text by mistake
					p.toks[j].bare = false
				}
			}
			return n, ok
		}
	}
	return nil, false
}

// rawEither is either( … ) of inside, the text between its brackets, read
// as rawArgs says.
func rawEither(inside string) (node, bool) {
	items := strings.Split(inside, ",")
	for len(items) > 0 && strings.TrimSpace(items[len(items)-1]) == "" {
		items = items[:len(items)-1]
	}
	var n either
	for _, it := range items {
		n.args = append(n.args, lit{strings.NewReplacer(`"`, "", "'", "").Replace(strings.TrimSpace(it))})
	}
	return n, len(n.args) > 0
}

// eitherCall is a whole expression that is either( … ), its inside.
var eitherCall = regexp.MustCompile(`(?i)^\s*either\s*\((.*)\)\s*$`)

// Cond is a parsed condition, as <<if>> and <<elseif>> take.
type Cond struct {
	n      node
	vars   []string // the variables it reads
	visits []string // the passages its visited("name") reads
	bare   []string // the words it reads as their text, perhaps typos
	curly  []string // the words in typographic quotes it reads with their quotes
	odd    []string // the methods it reads as the value, as text: none it knows
}

// ParseCond parses a condition. A lone "=" is equality, as in many stories.
func ParseCond(s string) (Cond, error) {
	toks, err := tokenize(s)
	var n node
	if err == nil {
		p := &parser{toks: toks, cond: true, src: s}
		if n, err = p.expr(1); err == nil && p.i != len(toks) {
			err = moreAfter("the condition", toks, p.i)
		}
	}
	if err != nil {
		// either( … ) of items that aren't expressions, as the apps' engine reads them
		if m := eitherCall.FindStringSubmatch(s); m != nil && !strings.Contains(m[1], ")") {
			if raw, ok := rawEither(m[1]); ok {
				return Cond{n: raw}, nil
			}
		}
		return Cond{}, err
	}
	c := Cond{n: n, vars: readVars(toks), bare: bareWords(toks), curly: curlyWords(toks), odd: oddMethods(toks)}
	for i, t := range toks {
		if t.kind == "visited" && i+2 < len(toks) && toks[i+2].kind == "str" {
			c.visits = append(c.visits, strings.TrimSpace(toks[i+2].text))
		}
	}
	return c, nil
}

// True reports whether the condition holds for v.
func (c Cond) True(v Vars) bool { return truthy(c.n.eval(env{vars: v, temp: Vars{}})) }

// Text is the expression's value for v, as text shows it.
func (c Cond) Text(v Vars) string { return Format(c.n.eval(env{vars: v, temp: Vars{}})) }

// Set is one parsed assignment, as <<set>> takes: $name = expr, $name to
// expr, or $name += -= *= /= expr.
type Set struct {
	Name  string
	Temp  bool   // _name: a temporary variable
	op    string // "=", "to", "+=", "-=", "*=", "/=", or "unshift" or "push": $list.unshift(value)
	value node
	vars  []string
	bare  []string // the words it reads as their text, perhaps typos
	curly []string // the words in typographic quotes it reads with their quotes
	odd   []string // the methods it reads as the value, as text
	fixed string   // how it was read past a typo, as apps reading Twee do; "" for none
}

// ParseSet parses <<set>>'s arguments: one or more assignments, separated
// by ";" or ",".
func ParseSet(s string) ([]Set, error) {
	var out []Set
	for _, part := range splitTop(s) {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		toks, err := tokenize(part)
		if err != nil {
			return nil, err
		}
		if len(toks) >= 2 && (toks[0].kind == "var" || toks[0].kind == "temp") && toks[1].kind == "method" {
			a, err := listSet(part, toks)
			if err != nil {
				return nil, err
			}
			out = append(out, a)
			continue
		}
		fixed := ""
		if len(toks) >= 3 && toks[0].bare && toks[1].kind == "op" {
			// name = value, the $ left out: as apps reading Twee have it,
			// the variable $name.
			toks[0] = token{kind: "var", text: toks[0].text}
			fixed = fmt.Sprintf("a variable written without its $, read as $%s", toks[0].text)
		}
		if len(toks) < 3 || toks[0].kind != "var" && toks[0].kind != "temp" || toks[1].kind != "op" {
			return nil, fmt.Errorf("a set that isn't $name = value")
		}
		op := toks[1].text
		switch op {
		case "=", "to", "+=", "-=", "*=", "/=":
		case "==": // a typo apps reading Twee read past: assignment
			op = "="
			if fixed == "" {
				fixed = `"==" read as "="`
			}
		default:
			return nil, fmt.Errorf("a set with %q in place of =", op)
		}
		p := &parser{toks: toks[2:], src: part}
		n, err := p.expr(1)
		if err != nil {
			return nil, err
		}
		if p.i != len(toks)-2 {
			return nil, moreAfter("the value", toks[2:], p.i)
		}
		out = append(out, Set{Name: toks[0].text, Temp: toks[0].kind == "temp", op: op, value: n, vars: readVars(toks[2:]),
			bare: bareWords(toks[2:]), curly: curlyWords(toks[2:]), odd: oddMethods(toks[2:]), fixed: fixed})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("an empty set")
	}
	return out, nil
}

// listSet is $list.unshift(value) or $list.push(value), part, tokens
// toks: a list with value added first, or last. A variable that isn't a
// list becomes one, as the apps' engine has it.
func listSet(part string, toks []token) (Set, error) {
	op := toks[1].text
	if op != "unshift" && op != "push" {
		return Set{}, fmt.Errorf("a set with .%s, which isn't .unshift() or .push()", op)
	}
	if len(toks) < 4 || toks[2].kind != "(" || toks[len(toks)-1].kind != ")" {
		return Set{}, fmt.Errorf("a .%s that isn't .%s(value)", op, op)
	}
	in := toks[3 : len(toks)-1]
	p := &parser{toks: in, src: part}
	n, err := p.expr(1)
	if err != nil {
		return Set{}, err
	}
	if p.i != len(in) {
		return Set{}, moreAfter("the value", in, p.i)
	}
	return Set{Name: toks[0].text, Temp: toks[0].kind == "temp", op: op, value: n, vars: readVars(in), bare: bareWords(in), curly: curlyWords(in), odd: oddMethods(in)}, nil
}

// Apply does the assignment in v; a temporary variable's is forgotten.
func (a Set) Apply(v Vars) { a.apply(env{vars: v, temp: Vars{}}) }

// items is n and the items of l, those of the lists in it included,
// counted up to 1,001.
func items(l []any, n int) int {
	for _, x := range l {
		if n++; n > 1000 {
			break
		}
		if in, ok := x.([]any); ok {
			n = items(in, n)
		}
	}
	return n
}

func (a Set) apply(e env) {
	x := a.value.eval(e)
	was := varRef{name: a.Name, temp: a.Temp}
	switch a.op {
	case "+=", "-=", "*=", "/=":
		x = binary{op: a.op[:1], l: was, r: lit{x}}.eval(e)
	case "unshift", "push":
		l, _ := was.eval(e).([]any)
		x = list{}.item(x)
		if a.op == "unshift" {
			x = append([]any{x}, l...)
		} else {
			x = append(slices.Clone(l), x)
		}
	}
	// a value put into itself again and again would fill the memory
	switch v := x.(type) {
	case string:
		if len(v) > 10000 {
			if r := []rune(v); len(r) > 10000 {
				x = string(r[:10000])
			}
		}
	case []any:
		if items(v, 0) > 1000 {
			return
		}
	}
	if a.Temp {
		e.temp[a.Name] = x
	} else {
		e.vars[a.Name] = x
	}
}

// splitTop splits s at ";" and "," outside quotes and parentheses.
func splitTop(s string) []string {
	var out []string
	depth, start := 0, 0
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case strings.IndexByte("([", c) >= 0:
			depth++
		case strings.IndexByte(")]", c) >= 0:
			depth--
		case (c == ';' || c == ',') && depth == 0:
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return append(out, s[start:])
}

// moreAfter is the error for tokens left over at i, after what: naming
// the word read as text just before, most often the cause, as in
// "def $x".
func moreAfter(what string, toks []token, i int) error {
	if i > 0 && i <= len(toks) && toks[i-1].bare {
		return fmt.Errorf("more after %s: the word %q, read as text, is followed by more", what, toks[i-1].text)
	}
	return fmt.Errorf("more after %s", what)
}

// bareWords is the words toks read as their text; a passage visited()
// names is not one.
func bareWords(toks []token) []string {
	var out []string
	for i, t := range toks {
		if t.bare && (i < 2 || toks[i-2].kind != "visited") {
			out = append(out, t.text)
		}
	}
	return out
}

// curlyWords is the words in typographic quotes toks read.
func curlyWords(toks []token) []string {
	var out []string
	for _, t := range toks {
		if t.curly {
			out = append(out, t.text)
		}
	}
	return out
}

// oddMethods is the methods toks call that an expression doesn't know,
// read as the value, as text.
func oddMethods(toks []token) []string {
	var out []string
	for _, t := range toks {
		if t.kind == "method" && !methods[t.text] {
			out = append(out, t.text)
		}
	}
	return out
}

// readVars is the $variables tokens read; temporary ones are left out.
func readVars(toks []token) []string {
	var out []string
	for _, t := range toks {
		if t.kind == "var" {
			out = append(out, t.text)
		}
	}
	return out
}
