package ink

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync/atomic"
)

// This file is the play-time runtime: a line-for-line port of the C# ink
// runtime that shipped with ink version 17 (Story.cs, StoryState.cs,
// CallStack.cs, VariablesState.cs), for the programs New accepts. It is
// deterministic and keeps no global state: everything a play needs is in
// a State, which Clone copies cheaply and State and Restore save.
//
// Source references are to that runtime.

// EndKind says how a story stopped.
type EndKind int

// The end kinds.
const (
	EndNone   EndKind = iota // not ended: it can continue, or offers choices
	EndEnd                   // "end" (-> END)
	EndDone                  // "done" (-> DONE) with no choices
	EndRanOut                // ran out of content: the text so far is kept
	EndError                 // stopped by a runtime error (Err says which)
)

var endKindNames = [...]string{"none", "end", "done", "ran out", "error"}

func (k EndKind) String() string {
	if k >= 0 && int(k) < len(endKindNames) {
		return endKindNames[k]
	}
	return "end?"
}

// Choice is one choice on offer.
type Choice struct {
	Index  int    // its index among the choices on offer
	Text   string // the menu text: start content and choice-only content
	Path   string // the path of its choice point
	Target string // the path of the container it leads to
}

// State is one play of a program.
type State struct {
	p    *Program
	info *progInfo
	c    *core
	// spare is a core no one else holds, kept for Continue's next mark
	// to reuse.
	spare *core

	// OnLine, if set, is called at the end of every Continue with the
	// globals that Continue changed, in the order they first changed:
	// the reference runtime's batched variable observers (Story.cs:189,
	// 274; VariablesState.cs:21-45). A global counts as changed when it
	// is assigned another value object, even an equal one. SetVar outside
	// Continue calls it at once, as an unbatched observer.
	OnLine func(changed []string)
}

// vars is a variable map shared copy-on-write between states.
type vars = map[string]Value

// thread is what a choice keeps of the callstack at generation: the one
// element's pointer, evaluation mode and temps, and the previous object.
type thread struct {
	cont   *Object
	idx    int
	inExpr bool
	temps  vars // shared; never written
	prev   *Object
}

// pending is one generated choice.
type pending struct {
	cp   *Object
	text string
	th   thread
}

// core is the whole runtime state: what StoryState.Copy copies.
type core struct {
	// The single callstack element and thread.
	cont   *Object
	idx    int
	inExpr bool
	temps  vars
	prev   *Object

	eval    []Value
	out     []outItem
	choices []pending

	visits  map[string]int
	turns   map[string]int
	turn    int
	globals vars
	// shared says which of temps, visits, turns and globals another
	// core or a choice can also hold, so that a write must copy first.
	// It is this core's own, and Clone only sets its flags atomically,
	// so concurrent Clones of one State do not race.
	shared *cowFlags

	diverted *Object
	// endAt is the last "end" or "done" command run, for EndedAt.
	endAt    *Object
	safeExit bool
	// tag is, inside a tag, one more than the strings open where it
	// began, else 0: a tag's text is never output.
	tag    int
	errs   []string
	stop   EndKind
	serial int64
	// seed is what random picks follow, and random the last number RANDOM
	// drew, 0 for none since the seed was set (see random.go).
	seed, random int32

	// The variable-change batch of one Continue.
	batch   bool
	changed []string

	text   string
	textOK bool

	// undo, while marking, records each map write since mark, so that
	// rewind can take it back (see mark).
	marking bool
	undo    []undoEntry
}

// undoEntry is one map write since mark: the map, the key and the value
// it had before, if any.
type undoEntry struct {
	m   mapKind
	key string
	had bool
	n   int
	v   Value
}

type mapKind uint8

const (
	mTemps mapKind = iota
	mVisits
	mTurns
	mGlobals
)

// cowFlags marks the copy-on-write maps of one core that are shared.
type cowFlags struct{ temps, visits, turns, globals atomic.Bool }

func sharedFlags() *cowFlags {
	f := &cowFlags{}
	f.temps.Store(true)
	f.visits.Store(true)
	f.turns.Store(true)
	f.globals.Store(true)
	return f
}

// copy is StoryState.Copy: the maps are shared until either side writes.
// It writes nothing of c but c's shared flags, atomically.
func (c *core) copy() *core {
	n := *c
	n.eval = append([]Value(nil), c.eval...)
	n.out = append([]outItem(nil), c.out...)
	n.choices = append([]pending(nil), c.choices...)
	n.errs = append([]string(nil), c.errs...)
	n.changed = append([]string(nil), c.changed...)
	n.marking, n.undo = false, nil
	c.shared.temps.Store(true)
	c.shared.visits.Store(true)
	c.shared.turns.Store(true)
	c.shared.globals.Store(true)
	n.shared = sharedFlags()
	return &n
}

func cloneMap[V any](m map[string]V) map[string]V {
	n := make(map[string]V, len(m)+1)
	for k, v := range m {
		n[k] = v
	}
	return n
}

func (c *core) setTemp(name string, v Value) {
	if c.shared.temps.Load() {
		c.temps = cloneMap(c.temps)
		c.shared.temps.Store(false)
	}
	if c.marking {
		old, had := c.temps[name]
		c.undo = append(c.undo, undoEntry{m: mTemps, key: name, had: had, v: old})
	}
	c.temps[name] = v
}

func (c *core) incVisit(path string) {
	if c.shared.visits.Load() {
		c.visits = cloneMap(c.visits)
		c.shared.visits.Store(false)
	}
	if c.marking {
		old, had := c.visits[path]
		c.undo = append(c.undo, undoEntry{m: mVisits, key: path, had: had, n: old})
	}
	c.visits[path]++
}

func (c *core) setTurn(path string, turn int) {
	if c.shared.turns.Load() {
		c.turns = cloneMap(c.turns)
		c.shared.turns.Store(false)
	}
	if c.marking {
		old, had := c.turns[path]
		c.undo = append(c.undo, undoEntry{m: mTurns, key: path, had: had, n: old})
	}
	c.turns[path] = turn
}

func (c *core) setGlobalRaw(name string, v Value) {
	if c.shared.globals.Load() {
		c.globals = cloneMap(c.globals)
		c.shared.globals.Store(false)
	}
	if c.marking {
		old, had := c.globals[name]
		c.undo = append(c.undo, undoEntry{m: mGlobals, key: name, had: had, v: old})
	}
	c.globals[name] = v
}

// mark is Continue's look-ahead snapshot, the same as copy but for the
// maps: rather than share them copy-on-write, which makes the next write
// to each copy the whole map, c keeps writing them in place and records
// each write, for rewind to take back. Only one mark is held at a time;
// unmark drops it, rewind goes back to it.
// into, when not nil, is a core no one else holds, reused for the mark.
func (c *core) mark(into *core) *core {
	n := into
	if n == nil {
		n = &core{}
	}
	eval, out, choices := n.eval[:0], n.out[:0], n.choices[:0]
	*n = *c
	n.eval = append(eval, c.eval...)
	n.out = append(out, c.out...)
	n.choices = append(choices, c.choices...)
	n.errs = append([]string(nil), c.errs...)
	n.changed = append([]string(nil), c.changed...)
	n.marking, n.undo = false, nil
	c.marking, c.undo = true, c.undo[:0]
	return n
}

// unmark drops the mark: c keeps what it wrote.
func (c *core) unmark() { c.marking, c.undo = false, c.undo[:0] }

// rewind takes back c's map writes since snap, its mark, and returns snap
// with c's maps, now as they were at the mark: the state at the mark.
func (c *core) rewind(snap *core) *core {
	for i := len(c.undo) - 1; i >= 0; i-- {
		u := &c.undo[i]
		switch u.m {
		case mTemps:
			restore(c.temps, u.key, u.had, u.v)
		case mVisits:
			restore(c.visits, u.key, u.had, u.n)
		case mTurns:
			restore(c.turns, u.key, u.had, u.n)
		case mGlobals:
			restore(c.globals, u.key, u.had, u.v)
		}
	}
	snap.temps, snap.visits, snap.turns, snap.globals = c.temps, c.visits, c.turns, c.globals
	snap.shared = c.shared
	snap.undo = c.undo[:0]
	c.unmark()
	return snap
}

func restore[V any](m map[string]V, key string, had bool, v V) {
	if had {
		m[key] = v
	} else {
		delete(m, key)
	}
}

// current is the object at the pointer, or nil.
func (c *core) current() *Object {
	if c.cont != nil && c.idx < len(c.cont.Content) {
		return c.cont.Content[c.idx]
	}
	return nil
}

// setCurrent points at o (CallStack.cs:32-50): at its place in its
// parent's content, or at the start of o itself when it is a named-only
// container.
func (c *core) setCurrent(o *Object) {
	switch {
	case o == nil:
		c.cont, c.idx = nil, 0
	case o.Parent != nil && o.Index >= 0:
		c.cont, c.idx = o.Parent, o.Index
	case o.Kind == KContainer:
		c.cont, c.idx = o, 0
	default:
		c.cont, c.idx = nil, 0
	}
}

func (c *core) hasError() bool { return len(c.errs) > 0 }

func (c *core) canContinue() bool { return c.current() != nil && !c.hasError() }

// runtimeError is a StoryException: raised with fail, caught where the
// reference runtime catches it.
type runtimeError struct{ msg string }

func (e *runtimeError) Error() string { return e.msg }

func fail(format string, args ...any) {
	panic(&runtimeError{fmt.Sprintf(format, args...)})
}

// catch turns a runtimeError panic into an error.
func catch(err *error) {
	if r := recover(); r != nil {
		re, ok := r.(*runtimeError)
		if !ok {
			panic(r)
		}
		*err = re
	}
}

// target is a resolved path: an object or why there is none.
type target struct {
	obj *Object
	err string
}

// progInfo is what the runtime works out once per program: the objects
// by number (for saved states), resolved paths, and the
// constructs it cannot run. It is never written after it is built.
type progInfo struct {
	objs    []*Object
	targets map[*Object]target // diverts, choice points, read counts
	paths   map[string]target  // divert target values, from the root
	refuse  error
}

// refusedCommands and refusedNatives are the constructs outside the
// runtime: they need functions, tunnels, threads, lists or tags, or belong to later runtimes.
var refusedCommands = map[string]string{
	"~ret": UnsupFunction, "->->": UnsupTunnel, "thread": UnsupThread,
	"turn": UnsupTurns, "listInt": UnsupList, "range": UnsupList,
	"lrnd": UnsupList, "#": UnsupTag, "/#": UnsupTag,
}

var refusedNatives = map[string]string{
	"?": UnsupList, "!?": UnsupList, "^": UnsupList, "LIST_INVERT": UnsupList,
	"LIST_ALL": UnsupList, "LIST_MIN": UnsupList, "LIST_MAX": UnsupList,
	"LIST_COUNT": UnsupList, "LIST_VALUE": UnsupList, "POW": UnsupFloat,
	"FLOOR": UnsupFloat, "CEILING": UnsupFloat, "INT": UnsupFloat, "FLOAT": UnsupFloat,
}

// runtime returns the program's runtime facts, working them out once.
func (p *Program) runtime() *progInfo {
	p.rtOnce.Do(func() { p.rt = buildInfo(p) })
	return p.rt
}

func resolveTarget(from *Object, path string) target {
	o, err := ResolvePath(from, path)
	if err != nil {
		return target{err: err.Error()}
	}
	return target{obj: o}
}

// resolveRoot resolves a divert target value's path from the root, as
// Story.ContentAtPath does: a leading "." is ignored.
func resolveRoot(root *Object, path string) target {
	pp, err := ParsePath(path)
	if err != nil {
		return target{err: err.Error()}
	}
	o, err := ContentAtPath(root, pp.Components)
	if err != nil {
		return target{err: err.Error()}
	}
	return target{obj: o}
}

func buildInfo(p *Program) *progInfo {
	in := &progInfo{objs: make([]*Object, 0, p.count), targets: map[*Object]target{}, paths: map[string]target{}}
	refused := map[string]int{}
	p.Root.Walk(func(o *Object) bool {
		in.objs = append(in.objs, o)
		if p.hosted && unsupportedKind(o) == UnsupTag {
			return true
		}
		switch o.Kind {
		case KDivert:
			if o.Call != CallNone {
				refused[unsupportedKind(o)]++
			} else if !o.Var {
				in.targets[o] = resolveTarget(o, o.Target)
			}
		case KChoice, KCountRef:
			in.targets[o] = resolveTarget(o, o.Target)
		case KDivertTarget:
			if _, ok := in.paths[o.Target]; !ok {
				in.paths[o.Target] = resolveRoot(p.Root, o.Target)
			}
		case KVarPointer, KList, KTag:
			refused[unsupportedKind(o)]++
		case KCmd:
			if k, ok := refusedCommands[o.Text]; ok {
				refused[k]++
			}
		case KNative:
			if k, ok := refusedNatives[o.Text]; ok {
				refused[k]++
			}
		}
		return true
	})
	if len(refused) > 0 {
		kinds := make([]string, 0, len(refused))
		for k, n := range refused {
			kinds = append(kinds, fmt.Sprintf("%s (%d)", k, n))
		}
		sort.Strings(kinds)
		in.refuse = errors.New("ink: the runtime cannot play " + strings.Join(kinds, ", "))
	}
	return in
}

// New starts a play of p: it runs the global declarations, as
// ResetGlobals does (Story.cs:160-170), and points at the start of the
// root. It refuses programs with constructs outside the runtime:
// functions, tunnels, threads, externals, lists, tags (but see Hosted) and the natives of later runtimes.
func New(p *Program) (*State, error) {
	info := p.runtime()
	if info.refuse != nil {
		return nil, info.refuse
	}
	s := &State{p: p, info: info, c: &core{
		cont: p.Root, temps: vars{}, visits: map[string]int{}, turns: map[string]int{},
		globals: vars{}, turn: -1, shared: &cowFlags{},
	}}
	if gd := p.Root.Named[GlobalDeclName]; gd != nil {
		saved := s.c.current()
		if err := s.choosePath(gd); err != nil {
			return nil, err
		}
		s.continueInternal()
		if s.c.hasError() {
			return nil, fmt.Errorf("ink: %s: %s", GlobalDeclName, s.c.errs[0])
		}
		s.c.setCurrent(saved)
	}
	s.c.stop = EndNone
	s.c.out = nil
	s.c.dirty()
	return s, nil
}

// Program returns the program being played.
func (s *State) Program() *Program { return s.p }

// Clone returns an independent copy of the play, sharing nothing it
// writes. The copy has no OnLine. Clone and State only read the play
// (Clone sets its copy-on-write flags atomically), so any number of
// goroutines can call them on one State at once, but not while another
// method changes it.
func (s *State) Clone() *State {
	return &State{p: s.p, info: s.info, c: s.c.copy()}
}

// CanContinue reports whether Continue has more to give.
func (s *State) CanContinue() bool { return s.c.canContinue() }

// Ended says how the play stopped, or EndNone while it can continue or
// offers choices.
func (s *State) Ended() EndKind {
	if s.CanContinue() || len(s.Choices()) > 0 {
		return EndNone
	}
	if s.c.hasError() && s.c.stop != EndRanOut {
		return EndError
	}
	if s.c.stop == EndNone {
		return EndRanOut
	}
	return s.c.stop
}

// EndedAt is the "end" or "done" command that stopped the play, when
// Ended is EndEnd or EndDone, else nil. A host names the ending by it. A
// play made by Restore has none until it runs one.
func (s *State) EndedAt() *Object {
	if k := s.Ended(); k != EndEnd && k != EndDone {
		return nil
	}
	return s.c.endAt
}

// Err returns the runtime errors so far, other than running out of
// content, or nil.
func (s *State) Err() error {
	if !s.c.hasError() || s.c.stop == EndRanOut {
		return nil
	}
	return errors.New("ink: " + strings.Join(s.c.errs, "; "))
}

// Turn is the turn index: 0 after the global declarations, one more for
// each choice taken.
func (s *State) Turn() int { return s.c.turn }

// VisitCount is the visit count of the container at path, 0 if never
// counted (StoryState.VisitCountAtPathString).
func (s *State) VisitCount(path string) int { return s.c.visits[path] }

// VisitCounts returns a copy of all the visit counts, by path.
func (s *State) VisitCounts() map[string]int { return cloneMap(s.c.visits) }

// Var returns a global's value.
func (s *State) Var(name string) (Value, bool) {
	v, ok := s.c.globals[name]
	return v, ok
}

// Temp returns a temporary variable's value.
func (s *State) Temp(name string) (Value, bool) {
	v, ok := s.c.temps[name]
	return v, ok
}

// SetVar sets an existing global to an int, float or string value, as
// the host does through VariablesState's indexer. It counts as a change.
func (s *State) SetVar(name string, v Value) error {
	if _, ok := s.c.globals[name]; !ok {
		return fmt.Errorf("ink: variable %q doesn't exist, so can't be set", name)
	}
	switch v.Kind {
	case ValInt:
		// C#'s indexer can only be given an int32 here.
		if int(int32(v.Int)) != v.Int {
			return fmt.Errorf("ink: cannot set %q to %d, outside the 32-bit range", name, v.Int)
		}
		v.Float, v.Str = 0, ""
	case ValFloat:
		v.Int, v.Str = 0, ""
	case ValString:
		v.Int, v.Float = 0, 0
	default:
		return fmt.Errorf("ink: cannot set %q to a %v", name, v.Kind)
	}
	s.setGlobal(name, s.fresh(v))
	return nil
}

// fresh gives v a new identity: a value the runtime has just made.
func (s *State) fresh(v Value) Value {
	s.c.serial++
	v.id = -s.c.serial
	return v
}

// literal is the value of a program object pushed as it is.
func (s *State) literal(o *Object) Value {
	id := int64(o.num) + 1
	switch o.Kind {
	case KInt, KBool:
		return Value{Kind: ValInt, Int: o.Int, id: id}
	case KFloat:
		return Value{Kind: ValFloat, Float: float32(o.Float), id: id}
	case KText, KNewline:
		return Value{Kind: ValString, Str: o.Text, id: id}
	case KDivertTarget:
		return Value{Kind: ValDivert, Str: o.Target, id: id}
	}
	fail("cannot evaluate %v", o)
	return Value{}
}

func (s *State) push(v Value) { s.c.eval = append(s.c.eval, v) }

func (s *State) pop() Value {
	c := s.c
	if len(c.eval) == 0 {
		fail("the evaluation stack is empty")
	}
	v := c.eval[len(c.eval)-1]
	c.eval = c.eval[:len(c.eval)-1]
	return v
}

// Choices returns the choices on offer: none while the play can
// continue, and never the invisible defaults (Story.cs:32-47).
func (s *State) Choices() []Choice {
	if s.c.canContinue() {
		return nil
	}
	var out []Choice
	for _, ch := range s.c.choices {
		if ch.cp.Flags&ChoiceInvisibleDefault != 0 {
			continue
		}
		ref := Choice{Index: len(out), Text: ch.text, Path: ch.cp.Path()}
		if t := s.info.targets[ch.cp].obj; t != nil {
			ref.Target = t.Path()
		}
		out = append(out, ref)
	}
	return out
}

// Choose takes choice i of Choices (ChooseChoiceIndex, Story.cs:859-866):
// the callstack goes back to where the choice was generated, then the
// play goes to the choice's container, a new turn.
func (s *State) Choose(i int) (err error) {
	visible := s.visibleChoices()
	if i < 0 || i >= len(visible) {
		return fmt.Errorf("ink: choice %d out of range (%d on offer)", i, len(visible))
	}
	ch := visible[i]
	to := s.info.targets[ch.cp].obj
	if to == nil || to.Kind != KContainer {
		return fmt.Errorf("ink: the target of the choice at %q is not a container", ch.cp.Path())
	}
	c := s.c
	c.cont, c.idx, c.inExpr, c.prev = ch.th.cont, ch.th.idx, ch.th.inExpr, ch.th.prev
	c.temps = ch.th.temps
	c.shared.temps.Store(true)
	c.stop = EndNone
	return s.choosePath(to)
}

func (s *State) visibleChoices() []pending {
	if s.c.canContinue() {
		return nil
	}
	var out []pending
	for _, ch := range s.c.choices {
		if ch.cp.Flags&ChoiceInvisibleDefault == 0 {
			out = append(out, ch)
		}
	}
	return out
}

// choosePath is ChoosePath (SetChosenPath, StoryState.cs:757-762, then
// VisitChangedContainersDueToDivert).
func (s *State) choosePath(to *Object) (err error) {
	defer catch(&err)
	c := s.c
	c.choices = nil
	c.setCurrent(to)
	c.turn++
	s.visitChangedContainersDueToDivert()
	return nil
}

// Continue plays on until a whole line of output is ready and returns that line, newline
// included (ContinueInternal, Story.cs:181-277). After each newline it
// keeps a snapshot; once more text follows the newline it goes back to
// the snapshot and stops, so the look-ahead is undone and done again by
// the next call. Running out of content ends the play with the text
// kept; any other runtime error ends it too and is returned.
func (s *State) Continue() (string, error) {
	if !s.c.canContinue() {
		return "", errors.New("ink: can't continue")
	}
	text, failed := s.continueInternal()
	if failed {
		return text, s.Err()
	}
	return text, nil
}

// maxSteps is the most steps a Continue takes, so that a story that goes
// round in circles ends in an error, and maxOut the most pieces a line has.
const (
	maxSteps = 100_000
	maxOut   = 5000
)

// continueInternal is ContinueInternal; it reports whether a runtime
// error other than running out stopped the play.
func (s *State) continueInternal() (text string, failed bool) {
	s.c.out = s.c.out[:0]
	s.c.dirty()
	s.c.safeExit = false
	s.c.batch, s.c.changed = true, nil
	func() {
		defer func() {
			if r := recover(); r != nil {
				re, ok := r.(*runtimeError)
				if !ok {
					panic(r)
				}
				// An error drops a mark still held, as it drops the
				// snapshot: the play keeps what it wrote.
				s.c.unmark()
				s.addError(re.msg)
				if s.c.stop != EndRanOut {
					failed = true
				}
			}
		}()
		var snap *core
		for n := 0; ; n++ {
			if n == maxSteps {
				fail("no line in %d steps: a loop with no way out", maxSteps)
			}
			if len(s.c.out) > maxOut {
				fail("a line with no end")
			}
			s.step()
			if !s.c.canContinue() {
				s.tryFollowDefaultInvisibleChoice()
			}
			if !s.c.inStringEvaluation() {
				if snap != nil {
					t := s.c.currentText()
					n := len(snap.currentText())
					if t != snap.currentText() {
						if len(t) >= n && t[n-1] == '\n' {
							s.c, s.spare = s.c.rewind(snap), s.c
							snap = nil
							break
						}
						s.c.unmark()
						s.spare, snap = snap, nil
					}
				}
				if s.c.endsInNewline() {
					if s.c.canContinue() {
						if snap == nil {
							snap, s.spare = s.c.mark(s.spare), nil
						}
					} else if snap != nil && !s.p.hosted {
						s.c.unmark()
						s.spare, snap = snap, nil
					}
				}
			}
			if !s.c.canContinue() {
				break
			}
		}
		if snap != nil {
			s.c, s.spare = s.c.rewind(snap), s.c
		}
		if !s.c.canContinue() && len(s.c.choices) == 0 && !s.c.safeExit {
			s.c.stop = EndRanOut
			fail("ran out of content")
		}
	}()
	c := s.c
	c.safeExit = false
	c.batch = false
	changed := c.changed
	c.changed = nil
	text = c.currentText()
	if s.OnLine != nil {
		s.OnLine(changed)
	}
	return text, failed
}

// addError is AddError (Story.cs:1183-1197): record the error and end.
func (s *State) addError(msg string) {
	s.c.errs = append(s.c.errs, msg)
	if s.c.stop == EndNone {
		s.c.stop = EndError
	}
	s.forceEnd()
}

// forceEnd is StoryState.ForceEnd (StoryState.cs:741-755).
func (s *State) forceEnd() {
	c := s.c
	c.choices = nil
	c.setCurrent(nil)
	c.prev = nil
	c.safeExit = true
}

// tryFollowDefaultInvisibleChoice follows the first invisible default
// when every generated choice is one (Story.cs:1079-1090). Like the
// reference runtime it does not restore the choice's callstack.
func (s *State) tryFollowDefaultInvisibleChoice() {
	var first *pending
	for i := range s.c.choices {
		ch := &s.c.choices[i]
		if ch.cp.Flags&ChoiceInvisibleDefault == 0 {
			return
		}
		if first == nil {
			first = ch
		}
	}
	if first == nil {
		return
	}
	to := s.choiceTarget(first.cp)
	c := s.c
	c.choices = nil
	c.setCurrent(to)
	c.turn++
	s.visitChangedContainersDueToDivert()
}

// step is Step (Story.cs:294-363).
func (s *State) step() {
	c := s.c
	o := c.current()
	if o == nil {
		return
	}
	for o.Kind == KContainer {
		s.visitContainer(o, true)
		if len(o.Content) == 0 {
			break
		}
		c.cont, c.idx = o, 0
		o = o.Content[0]
	}
	push := !s.logic(o)
	if c.current() == nil {
		return
	}
	if o.Kind == KChoice {
		if ch, ok := s.processChoice(o); ok {
			c.choices = append(c.choices, ch)
		}
		push = false
	}
	if o.Kind == KContainer {
		push = false
	}
	if push {
		switch {
		case c.inExpr:
			s.push(s.literal(o))
		case o.Kind == KText || o.Kind == KNewline:
			c.pushText(o.Text)
		case o.Kind == KGlue:
			c.pushIndividual(outItem{kind: outGlue, glue: o})
		default:
			c.pushIndividual(outItem{kind: outValue, val: s.literal(o)})
		}
	}
	s.nextContent()
}

// visitContainer is VisitContainer (Story.cs:365-378).
func (s *State) visitContainer(o *Object, atStart bool) {
	if o.Flags&CountStartOnly == 0 || atStart {
		if o.Flags&CountVisits != 0 {
			s.c.incVisit(o.Path())
		}
		if o.Flags&CountTurns != 0 {
			s.c.setTurn(o.Path(), s.c.turn)
		}
	}
}

// visitChangedContainersDueToDivert counts the containers entered by a
// divert or a choice: those around the new object that were not around
// the previous one (Story.cs:380-411).
func (s *State) visitChangedContainersDueToDivert() {
	c := s.c
	cur := c.current()
	if cur == nil {
		return
	}
	var around []*Object
	if prev := c.prev; prev != nil {
		p := prev
		if p.Kind != KContainer {
			p = p.Parent
		}
		for ; p != nil; p = p.Parent {
			around = append(around, p)
		}
	}
	in := func(o *Object) bool {
		for _, a := range around {
			if a == o {
				return true
			}
		}
		return false
	}
	o := cur
	for p := o.Parent; p != nil && !in(p); p = p.Parent {
		s.visitContainer(p, len(p.Content) > 0 && o == p.Content[0])
		o = p
	}
}

// nextContent is NextContent (Story.cs:1008-1048) without the function
// and thread pops, which the runtime never has.
func (s *State) nextContent() {
	c := s.c
	c.prev = c.current()
	if c.diverted != nil {
		c.setCurrent(c.diverted)
		c.diverted = nil
		s.visitChangedContainersDueToDivert()
		if c.current() != nil {
			return
		}
	}
	if c.cont == nil {
		return
	}
	// IncrementContentPointer (Story.cs:1050-1077).
	c.idx++
	ok := true
	for c.idx >= len(c.cont.Content) {
		ok = false
		p := c.cont.Parent
		if p == nil || c.cont.Index < 0 {
			break
		}
		c.idx = c.cont.Index + 1
		c.cont = p
		ok = true
	}
	if !ok {
		c.cont = nil
	}
}

// processChoice is ProcessChoice (Story.cs:413-452).
func (s *State) processChoice(cp *Object) (pending, bool) {
	c := s.c
	show := true
	if cp.Flags&ChoiceHasCondition != 0 && !truthy(s.pop()) {
		show = false
	}
	var start, only string
	if cp.Flags&ChoiceHasChoiceOnly != 0 {
		only = s.popString()
	}
	if cp.Flags&ChoiceHasStartContent != 0 {
		start = s.popString()
	}
	if cp.Flags&ChoiceOnceOnly != 0 && s.visitCountFor(s.choiceTarget(cp)) > 0 {
		show = false
	}
	if !show {
		return pending{}, false
	}
	c.shared.temps.Store(true)
	return pending{cp: cp, text: start + only, th: thread{cont: c.cont, idx: c.idx, inExpr: c.inExpr, temps: c.temps, prev: c.prev}}, true
}

func (s *State) popString() string {
	v := s.pop()
	if v.Kind != ValString {
		fail("a choice's text is a %v, not a string", v.Kind)
	}
	return v.Str
}

func (s *State) choiceTarget(cp *Object) *Object {
	t := s.info.targets[cp]
	if t.obj == nil || t.obj.Kind != KContainer {
		fail("the target of the choice at %q is not a container", cp.Path())
	}
	return t.obj
}

// visitCountFor is VisitCountForContainer (Story.cs:1092-1103).
func (s *State) visitCountFor(o *Object) int {
	if o.Flags&CountVisits == 0 {
		fail("read count for %q unknown: its visits are not counted", o.Path())
	}
	return s.c.visits[o.Path()]
}

// turnsSinceFor is TurnsSinceForContainer (Story.cs:1120-1133).
func (s *State) turnsSinceFor(o *Object) int {
	if o.Flags&CountTurns == 0 {
		fail("turns since %q unknown: its turns are not counted", o.Path())
	}
	if t, ok := s.c.turns[o.Path()]; ok {
		return s.c.turn - t
	}
	return -1
}

func (s *State) getVar(name string) Value {
	if v, ok := s.c.globals[name]; ok {
		return v
	}
	if v, ok := s.c.temps[name]; ok {
		return v
	}
	fail("variable %q could not be found", name)
	return Value{}
}

// assign is VariablesState.Assign (VariablesState.cs:170-208).
func (s *State) assign(o *Object, v Value) {
	c := s.c
	global := o.Global
	if !o.NewDecl {
		_, global = c.globals[o.Text]
	}
	if global {
		s.setGlobal(o.Text, v)
		return
	}
	if !o.NewDecl {
		if _, ok := c.temps[o.Text]; !ok {
			fail("could not find temporary variable to set: %s", o.Text)
		}
	}
	c.setTemp(o.Text, v)
}

// setGlobal is SetGlobal (VariablesState.cs:210-226).
func (s *State) setGlobal(name string, v Value) {
	c := s.c
	old, had := c.globals[name]
	c.setGlobalRaw(name, v)
	if had && sameObject(old, v) {
		return
	}
	if c.batch {
		for _, n := range c.changed {
			if n == name {
				return
			}
		}
		c.changed = append(c.changed, name)
		return
	}
	if s.OnLine != nil {
		s.OnLine([]string{name})
	}
}

// containerAt resolves a divert target value to a container.
func (s *State) containerAt(v Value) *Object {
	if v.Kind != ValDivert {
		fail("expected a divert target, but saw a %v", v.Kind)
	}
	t := s.divertValueTarget(v.Str)
	if t.Kind != KContainer {
		fail("%q is not a container", v.Str)
	}
	return t
}

func (s *State) divertValueTarget(path string) *Object {
	t, ok := s.info.paths[path]
	if !ok {
		t = resolveRoot(s.p.Root, path)
	}
	if t.obj == nil {
		fail("divert target doesn't exist: %s (%s)", path, t.err)
	}
	return t.obj
}

// logic is PerformLogicAndFlowControl (Story.cs:471-845) for the
// runtime's subset. It reports whether o was a logic or flow object.
func (s *State) logic(o *Object) bool {
	c := s.c
	switch o.Kind {
	case KDivert:
		if o.Cond && !truthy(s.pop()) {
			return true
		}
		if o.Var {
			v := s.getVar(o.Text)
			if v.Kind != ValDivert {
				fail("tried to divert to a target from a variable, but %s holds a %v", o.Text, v.Kind)
			}
			c.diverted = s.divertValueTarget(v.Str)
		} else {
			t := s.info.targets[o]
			if t.obj == nil {
				fail("divert target doesn't exist: %s (%s)", o.Target, t.err)
			}
			c.diverted = t.obj
		}
		return true
	case KCmd:
		s.command(o)
		return true
	case KTag:
		return true
	case KAssign:
		s.assign(o, s.pop())
		return true
	case KVarRef:
		s.push(s.getVar(o.Text))
		return true
	case KCountRef:
		t := s.info.targets[o]
		if t.obj == nil || t.obj.Kind != KContainer {
			fail("read count target %q is not a container", o.Target)
		}
		s.push(s.fresh(IntVal(s.visitCountFor(t.obj))))
		return true
	case KNative:
		n := nativeArity(o.Text)
		if len(c.eval) < n {
			fail("trying to pop too many objects")
		}
		args := append([]Value(nil), c.eval[len(c.eval)-n:]...)
		c.eval = c.eval[:len(c.eval)-n]
		s.push(s.fresh(callNative(o.Text, args)))
		return true
	}
	return false
}

// command runs one control command.
func (s *State) command(o *Object) {
	c := s.c
	switch o.Text {
	case "ev":
		if c.inExpr {
			fail("already in expression evaluation")
		}
		c.inExpr = true
	case "/ev":
		if !c.inExpr {
			fail("not in expression evaluation")
		}
		c.inExpr = false
	case "out":
		if len(c.eval) > 0 {
			if v := s.pop(); v.Kind != ValVoid {
				c.pushText(v.String())
			}
		}
	case "du":
		if len(c.eval) == 0 {
			fail("the evaluation stack is empty")
		}
		s.push(c.eval[len(c.eval)-1])
	case "pop":
		s.pop()
	case "str":
		c.pushIndividual(outItem{kind: outBegin})
		if !c.inExpr {
			fail("expected to be in an expression when evaluating a string")
		}
		c.inExpr = false
	case "/str":
		var parts []string
		n := 0
		for i := len(c.out) - 1; i >= 0; i-- {
			it := c.out[i]
			n++
			if it.kind == outBegin {
				break
			}
			if it.kind == outText {
				parts = append(parts, it.text)
			}
		}
		c.out = c.out[:len(c.out)-n]
		c.dirty()
		var sb strings.Builder
		for i := len(parts) - 1; i >= 0; i-- {
			sb.WriteString(parts[i])
		}
		c.inExpr = true
		s.push(s.fresh(StringVal(sb.String())))
	case "choiceCnt":
		s.push(s.fresh(IntVal(len(c.choices))))
	case "turns":
		s.push(s.fresh(IntVal(s.turnsSinceFor(s.containerAt(s.pop())))))
	case "readc":
		s.push(s.fresh(IntVal(s.visitCountFor(s.containerAt(s.pop())))))
	case "visit":
		if c.cont == nil {
			fail("visit index outside a container")
		}
		s.push(s.fresh(IntVal(s.visitCountFor(c.cont) - 1)))
	case "done":
		c.safeExit = true
		c.setCurrent(nil)
		c.stop = EndDone
		c.endAt = o
	case "end":
		s.forceEnd()
		c.stop = EndEnd
		c.endAt = o
	case "void":
		s.push(s.fresh(Value{Kind: ValVoid}))
	case "nop":
	case "rnd":
		s.push(s.fresh(IntVal(s.randomIn())))
	case "srnd":
		c.seed, c.random = s.popInt("SEED_RANDOM's seed"), 0
		s.push(s.fresh(Value{Kind: ValVoid}))
	case "seq":
		s.push(s.fresh(IntVal(s.shuffled())))
	case "#":
		c.tag = 1 + c.openStrings()
	case "/#":
		c.tag = 0
	default:
		fail("unhandled control command %q", o.Text)
	}
}
