// Package enginetest checks that a story.Engine keeps the interface's
// promises, on seeded random walks, and has a scripted Fake engine for
// tests of what plays engine stories.
package enginetest

import (
	"bytes"
	"fmt"
	"maps"
	"math/rand/v2"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/story"
)

// Options are how Conformance walks an engine.
type Options struct {
	// Seeds is how many random walks to take, seeded 1 to Seeds; 0 for
	// 20.
	Seeds int
	// Steps is the most Steps a walk takes, as Run's limit; 0 for 200.
	Steps int
	// Kept are the engine's kept globals: the only Turn.Vars keys,
	// besides "\x01"-prefixed ones.
	Kept []string
	// Reset, if set, clears the engine's memory cache, so a state is
	// stepped again from its bytes alone.
	Reset func()
}

// maxViolations is how many violations Violations reports at most.
const maxViolations = 50

// Conformance fails t with each of e's violations of the Engine
// interface's promises that Violations finds.
func Conformance(t *testing.T, e story.Engine, o Options) {
	t.Helper()
	for _, v := range Violations(e, o) {
		t.Error(v)
	}
}

// step is one Step of a walk: what it was given and what it gave.
type step struct {
	state  []byte
	target string
	vars   story.Vars
	turn   story.Turn
	err    error
}

// walked is one walk: its steps, and what Run would make of them.
type walked struct {
	steps []step
	res   story.RunResult // End, Err, Stuck and Kept only
}

// checker collects violations.
type checker struct {
	e   story.Engine
	o   Options
	out []string
}

func (c *checker) fail(format string, args ...any) {
	if len(c.out) < maxViolations {
		c.out = append(c.out, fmt.Sprintf(format, args...))
	}
}

// Violations are the ways e breaks the Engine interface's promises,
// each on a line, none if it keeps them all:
//  1. the same seed gives byte-identical Turns and states;
//  2. stepping a returned state again with the same target, the cache
//     cleared through o.Reset, gives the same Turn;
//  3. every choice's Target, Next, Mark.ID and Place satisfies Has, an
//     End's Place is in Endings() or is EngineRanOut, any other Place is
//     EngineGo;
//  4. exactly one of Choices, Input, Delay with Next, Next, or End
//     follows; an Input's Target is EngineGo and its Var is no reserved
//     key;
//  5. entering a Mark gives a Turn with the same Mark that goes on as
//     the original did;
//  6. Check is empty (e is to be a story with no problems);
//  7. Carry of a state on its own build is exact and the same state;
//  8. Run is a hand loop over Step with the same random stream;
//  9. Turn.Vars keys are "\x01"-prefixed or in o.Kept;
//  10. the Result maps and per-line slices index within Lines.
//
// It also asks that no call panics, that a walk's Steps give no error,
// that a bad target or state gives one, and that Run's Offered are among
// Sites().
func Violations(e story.Engine, o Options) []string {
	if o.Seeds <= 0 {
		o.Seeds = 20
	}
	if o.Steps <= 0 {
		o.Steps = 200
	}
	c := &checker{e: e, o: o}
	c.static()
	sites := e.Sites()
	kept := story.Vars{}
	for seed := uint64(1); seed <= uint64(o.Seeds); seed++ {
		start := maps.Clone(kept)
		w := c.walk(seed, start)
		if w == nil {
			continue
		}
		c.reset()
		if again := c.walk(seed, maps.Clone(start)); again != nil && !sameWalk(w, again) {
			c.fail("seed %d: the same seed gave different Turns (property 1)", seed)
		}
		for i, s := range w.steps {
			c.turn(seed, i, s)
		}
		c.restep(seed, w)
		c.marks(seed, w)
		c.carry(seed, w)
		c.run(seed, w, start, sites)
		kept = w.res.Kept
	}
	c.badInput()
	return c.out
}

func (c *checker) reset() {
	if c.o.Reset != nil {
		c.o.Reset()
	}
}

// static checks what doesn't need a walk: Endings, Sites and Check.
func (c *checker) static() {
	ends := c.e.Endings()
	for _, id := range ends {
		if !c.e.Has(id) {
			c.fail("ending %q: Has refuses it (property 3)", id)
		}
		if id == story.EngineRanOut || story.EngineToken(id) {
			c.fail("ending %q: a token, not an ending's id", id)
		}
	}
	if len(ends) != len(uniq(ends)) {
		c.fail("Endings() lists an id twice")
	}
	if s := c.e.Sites(); len(s) != len(uniq(s)) {
		c.fail("Sites() lists an id twice")
	}
	for _, tok := range []string{story.EngineStart, story.EngineGo, story.EngineRanOut, story.EngineChoice(0), story.EngineDay(2)} {
		if !c.e.Has(tok) {
			c.fail("Has refuses the token %q (property 3)", tok)
		}
	}
	for _, each := range []bool{false, true} {
		if p := c.safeCheck(each); len(p) > 0 {
			c.fail("Check(%v) is not empty on a story with no problems: %d lines (property 6)", each, len(p))
		}
	}
}

func uniq(s []string) []string {
	out := slices.Clone(s)
	slices.Sort(out)
	return slices.Compact(out)
}

// walk plays from the start with seed's random stream, choosing as Run
// is to: Choices[rng.IntN(len(Choices))] at choices, story.RunAnswer at an
// Input, EngineGo after a delay or a cut. kept holds the kept globals at the start, and is
// updated as Run's are. Nil if a Step panicked.
func (c *checker) walk(seed uint64, kept story.Vars) *walked {
	rng := rand.New(rand.NewPCG(seed, 0))
	w := &walked{res: story.RunResult{Kept: story.Vars{}}}
	for _, k := range c.o.Kept {
		if x, ok := kept[k]; ok {
			w.res.Kept[k] = x
		}
	}
	var state []byte
	target, vars := story.EngineStart, maps.Clone(w.res.Kept)
	for n := 0; ; n++ {
		if n == c.o.Steps {
			w.res.Stuck = true
			return w
		}
		t, err, ok := c.safeStep(state, target, maps.Clone(vars))
		if !ok {
			c.fail("seed %d, step %d: Step panicked", seed, n)
			return nil
		}
		w.steps = append(w.steps, step{state: state, target: target, vars: maps.Clone(vars), turn: t, err: err})
		if err != nil {
			c.fail("seed %d, step %d: Step failed on a walk: %v", seed, n, err)
			w.res.Err = err
			return w
		}
		for _, k := range c.o.Kept {
			if x, ok := t.Vars[k]; ok {
				w.res.Kept[k] = x
			} else {
				delete(w.res.Kept, k)
			}
		}
		switch {
		case t.End && t.Place == story.EngineRanOut:
			w.res.Err = fmt.Errorf("ran out")
			return w
		case t.End:
			w.res.End = t.Place
			return w
		case len(t.Choices) > 0:
			target = t.Choices[rng.IntN(len(t.Choices))].Target
		case t.Input != nil:
			target = t.Input.Target
		default:
			target = story.EngineGo
		}
		state, vars = t.State, story.Answered(t)
	}
}

// encode is t, and err, as bytes to compare; without its State if
// noState. It is a deep print of the Turn, pointers followed and map
// keys sorted, so two equal Turns encode alike even when JSON can't take
// them (a NaN or an Inf in Vars) or a pointer (Mark, Input) differs.
func encode(t story.Turn, err error, noState bool) string {
	if noState {
		t.State = nil
	}
	var b strings.Builder
	deep(&b, reflect.ValueOf(t))
	if err != nil {
		b.WriteString("\x00error: " + err.Error())
	}
	return b.String()
}

// sameDeep is whether a and b deep-print alike: reflect.DeepEqual, but
// with a NaN equal to itself.
func sameDeep(a, b any) bool {
	var x, y strings.Builder
	deep(&x, reflect.ValueOf(a))
	deep(&y, reflect.ValueOf(b))
	return x.String() == y.String()
}

// deep writes v to b, deterministically; a number as its value, so
// an int and a float64 that are equal write alike, as JSON had them.
func deep(b *strings.Builder, v reflect.Value) {
	switch v.Kind() {
	case reflect.Invalid:
		b.WriteString("nil")
	case reflect.Pointer, reflect.Interface:
		if v.IsNil() {
			b.WriteString("nil")
			return
		}
		b.WriteByte('(')
		deep(b, v.Elem())
		b.WriteByte(')')
	case reflect.Struct:
		b.WriteByte('{')
		for i := range v.NumField() {
			b.WriteString(v.Type().Field(i).Name + ":")
			deep(b, v.Field(i))
			b.WriteByte(',')
		}
		b.WriteByte('}')
	case reflect.Slice, reflect.Array:
		if v.Kind() == reflect.Slice && v.IsNil() {
			b.WriteString("nil")
			return
		}
		b.WriteByte('[')
		for i := range v.Len() {
			deep(b, v.Index(i))
			b.WriteByte(',')
		}
		b.WriteByte(']')
	case reflect.Map:
		if v.IsNil() {
			b.WriteString("nil")
			return
		}
		keys := v.MapKeys()
		ks := make([]string, len(keys))
		for i, k := range keys {
			var kb strings.Builder
			deep(&kb, k)
			ks[i] = kb.String()
		}
		idx := make([]int, len(keys))
		for i := range idx {
			idx[i] = i
		}
		slices.SortFunc(idx, func(i, j int) int { return strings.Compare(ks[i], ks[j]) })
		b.WriteString("map[")
		for _, i := range idx {
			b.WriteString(ks[i] + ":")
			deep(b, v.MapIndex(keys[i]))
			b.WriteByte(',')
		}
		b.WriteByte(']')
	case reflect.String:
		b.WriteString(strconv.Quote(v.String()))
	case reflect.Float32, reflect.Float64:
		b.WriteString(strconv.FormatFloat(v.Float(), 'g', -1, 64))
	default:
		fmt.Fprintf(b, "%v", v)
	}
}

func sameWalk(a, b *walked) bool {
	if len(a.steps) != len(b.steps) {
		return false
	}
	for i := range a.steps {
		if encode(a.steps[i].turn, a.steps[i].err, false) != encode(b.steps[i].turn, b.steps[i].err, false) {
			return false
		}
	}
	return true
}

// turn checks one Turn on its own: properties 3, 4, 9 and 10.
func (c *checker) turn(seed uint64, i int, s step) {
	if s.err != nil {
		return
	}
	t := s.turn
	at := fmt.Sprintf("seed %d, step %d", seed, i)
	// 3
	if !c.e.Has(t.Place) {
		c.fail("%s: Has refuses the Place %q (property 3)", at, t.Place)
	}
	switch {
	case t.End && t.Place != story.EngineRanOut && !slices.Contains(c.e.Endings(), t.Place):
		c.fail("%s: an End whose Place %q is not in Endings() (property 3)", at, t.Place)
	case !t.End && t.Place != story.EngineGo:
		c.fail("%s: a Place %q that is not EngineGo before the end (property 3)", at, t.Place)
	}
	if t.Next != "" && !c.e.Has(t.Next) {
		c.fail("%s: Has refuses Next %q (property 3)", at, t.Next)
	} else if t.Next != "" && t.Next != story.EngineGo {
		c.fail("%s: Next %q is not EngineGo (property 3)", at, t.Next)
	}
	for j, l := range t.Choices {
		if !c.e.Has(l.Target) {
			c.fail("%s: Has refuses choice %d's Target %q (property 3)", at, j, l.Target)
		} else if l.Target != story.EngineChoice(j) {
			c.fail("%s: choice %d's Target %q is not %q (property 3)", at, j, l.Target, story.EngineChoice(j))
		}
	}
	if t.Mark != nil && !c.e.Has(t.Mark.ID) {
		c.fail("%s: Has refuses the Mark's ID %q (property 3)", at, t.Mark.ID)
	}
	// 4
	n := 0
	for _, b := range []bool{len(t.Choices) > 0, t.Input != nil, t.Next != "", t.End} {
		if b {
			n++
		}
	}
	if n != 1 {
		c.fail("%s: %d of Choices, Input, Next and End, not exactly one (property 4)", at, n)
	}
	if t.Delay > 0 && t.Next == "" {
		c.fail("%s: a Delay with no Next (property 4)", at)
	}
	if in := t.Input; in != nil && (in.Target != story.EngineGo || in.Var == "" || strings.HasPrefix(in.Var, "\x01")) {
		c.fail("%s: an Input whose Target %q is not EngineGo, or whose Var %q is reserved or empty (property 4)", at, in.Target, in.Var)
	}
	// 9
	for k := range t.Vars {
		if !strings.HasPrefix(k, "\x01") && !slices.Contains(c.o.Kept, k) {
			c.fail("%s: a Vars key %q neither reserved nor kept (property 9)", at, k)
		}
	}
	if t.Mark != nil {
		for k := range t.Mark.Vars {
			if !strings.HasPrefix(k, "\x01") && !slices.Contains(c.o.Kept, k) {
				c.fail("%s: a Mark's Vars key %q neither reserved nor kept (property 9)", at, k)
			}
		}
	}
	// 10
	lines := len(t.Lines)
	bad := func(what string, keys []int) {
		for _, k := range keys {
			if k < 0 || k >= lines {
				c.fail("%s: %s names line %d of %d (property 10)", at, what, k, lines)
			}
		}
	}
	bad("Player", slices.Collect(maps.Keys(t.Player)))
	bad("Pictures", slices.Collect(maps.Keys(t.Pictures)))
	bad("Audio", slices.Collect(maps.Keys(t.Audio)))
	bad("Voices", slices.Collect(maps.Keys(t.Voices)))
	bad("PictureOffers", slices.Collect(maps.Keys(t.PictureOffers)))
	bad("Thoughts", slices.Collect(maps.Keys(t.Thoughts)))
	bad("Ticks", t.Ticks)
	if len(t.Beats) > lines {
		c.fail("%s: %d Beats for %d lines (property 10)", at, len(t.Beats), lines)
	}
	if len(t.Pace) > lines {
		c.fail("%s: %d Paces for %d lines (property 10)", at, len(t.Pace), lines)
	}
}

// restep steps each of w's states again, the cache cleared before each:
// property 2.
func (c *checker) restep(seed uint64, w *walked) {
	for i, s := range w.steps {
		c.reset()
		t, err, ok := c.safeStep(s.state, s.target, maps.Clone(s.vars))
		switch {
		case !ok:
			c.fail("seed %d, step %d: Step panicked stepped again (property 2)", seed, i)
		case encode(t, err, false) != encode(s.turn, s.err, false):
			c.fail("seed %d, step %d: stepped again, the Turn differs (property 2)", seed, i)
		}
	}
}

// marks enters each Mark of w again and plays on with the walk's own
// targets: property 5.
func (c *checker) marks(seed uint64, w *walked) {
	for i, s := range w.steps {
		m := s.turn.Mark
		if s.err != nil || m == nil {
			continue
		}
		at := fmt.Sprintf("seed %d, step %d, mark %q", seed, i, m.ID)
		c.reset()
		t, err, ok := c.safeStep(m.State, m.ID, maps.Clone(m.Vars))
		if !ok {
			c.fail("%s: Step panicked entering the mark (property 5)", at)
			continue
		}
		if err != nil {
			c.fail("%s: entering the mark failed: %v (property 5)", at, err)
			continue
		}
		if t.Mark == nil || t.Mark.ID != m.ID || t.Mark.Label != m.Label || !bytes.Equal(t.Mark.State, m.State) || !sameDeep(t.Mark.Vars, m.Vars) {
			c.fail("%s: entering the mark reports another Mark (property 5)", at)
			continue
		}
		if encode(t, nil, true) != encode(s.turn, nil, true) {
			c.fail("%s: entering the mark gives another Turn (property 5)", at)
			continue
		}
		for j := i + 1; j < len(w.steps); j++ {
			next := w.steps[j]
			t2, err2, ok := c.safeStep(t.State, next.target, story.Answered(t))
			if !ok || encode(t2, err2, true) != encode(next.turn, next.err, true) {
				c.fail("%s: after entering the mark, step %d goes on otherwise (property 5)", at, j)
				break
			}
			t = t2
		}
	}
}

// carry carries each state of w, and each mark's, onto its own build:
// property 7.
func (c *checker) carry(seed uint64, w *walked) {
	for i, s := range w.steps {
		if s.err != nil {
			continue
		}
		states := [][]byte{s.turn.State}
		if s.turn.Mark != nil {
			states = append(states, s.turn.Mark.State)
		}
		for _, st := range states {
			if st == nil {
				continue
			}
			var now []byte
			var exact bool
			var err error
			ok := safe(func() { now, exact, _, err = c.e.Carry(st) })
			switch {
			case !ok:
				c.fail("seed %d, step %d: Carry panicked (property 7)", seed, i)
			case err != nil || !exact || !bytes.Equal(now, st):
				c.fail("seed %d, step %d: Carry on its own build is not exact and the same (property 7)", seed, i)
			}
		}
	}
}

// run checks Run against the walk with the same seed: property 8.
func (c *checker) run(seed uint64, w *walked, kept story.Vars, sites []string) {
	var r story.RunResult
	c.reset()
	if !safe(func() { r = c.e.Run(rand.New(rand.NewPCG(seed, 0)), c.o.Steps, maps.Clone(kept)) }) {
		c.fail("seed %d: Run panicked (property 8)", seed)
		return
	}
	at := fmt.Sprintf("seed %d", seed)
	if r.End != w.res.End {
		c.fail("%s: Run ends at %q, Step at %q (property 8)", at, r.End, w.res.End)
	}
	if (r.Err != nil) != (w.res.Err != nil) {
		c.fail("%s: Run's error is %v, Step's %v (property 8)", at, r.Err, w.res.Err)
	}
	if r.Stuck != w.res.Stuck {
		c.fail("%s: Run's Stuck is %v, Step's %v (property 8)", at, r.Stuck, w.res.Stuck)
	}
	if !sameDeep(nonNil(r.Kept), nonNil(w.res.Kept)) {
		c.fail("%s: Run keeps other globals than Step (property 8)", at)
	}
	if r.End != "" && !slices.Contains(c.e.Endings(), r.End) {
		c.fail("%s: Run's End %q is not in Endings()", at, r.End)
	}
	for _, o := range r.Offered {
		if !slices.Contains(sites, o) {
			c.fail("%s: Run offered %q, which is not in Sites()", at, o)
		}
	}
}

func nonNil(v story.Vars) story.Vars {
	if v == nil {
		return story.Vars{}
	}
	return v
}

// badInput asks that a target the play isn't at, and a state that is no
// engine's, give an error, not a Turn or a panic.
func (c *checker) badInput() {
	t, err, ok := c.safeStep(nil, story.EngineStart, story.Vars{})
	if !ok || err != nil {
		return // reported by the walks
	}
	for _, target := range []string{story.EngineChoice(len(t.Choices) + 100), "\x01nothing"} {
		if _, err, ok := c.safeStep(t.State, target, t.Vars); !ok {
			c.fail("Step panicked on the target %q", target)
		} else if err == nil {
			c.fail("Step took the target %q, which the play isn't at", target)
		}
	}
	junk := []byte{0xfe, 0xed, 0xfa, 0xce, 0x00, 0x01}
	if _, err, ok := c.safeStep(junk, story.EngineGo, story.Vars{}); !ok {
		c.fail("Step panicked on a state that is no engine's")
	} else if err == nil {
		c.fail("Step took a state that is no engine's")
	}
	var cerr error
	if !safe(func() { _, _, _, cerr = c.e.Carry(junk) }) {
		c.fail("Carry panicked on a state that is no engine's")
	} else if cerr == nil {
		c.fail("Carry took a state that is no engine's")
	}
}

func (c *checker) safeStep(state []byte, target string, vars story.Vars) (t story.Turn, err error, ok bool) {
	ok = safe(func() { t, err = c.e.Step(state, target, vars) })
	return t, err, ok
}

func (c *checker) safeCheck(each bool) (p []string) {
	if !safe(func() { p = c.e.Check(each) }) {
		c.fail("Check(%v) panicked", each)
	}
	return p
}

// safe runs f, reporting whether it returned without a panic.
func safe(f func()) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	f()
	return true
}
