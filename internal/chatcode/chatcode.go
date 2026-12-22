// Package chatcode recognises, by the shape of its code alone, a Unity
// game whose story is C# code that plays a chat: a base class of
// chapters with an int field that holds the player's answer and an
// iterator that waits until it is set, and chapters deriving from it
// whose iterators type the player's replies through a method taking a
// string and a bool. Nothing is matched by the names the game gives its
// classes, fields or methods; only .NET's own names (IEnumerator,
// MoveNext) are.
package chatcode

import (
	"slices"

	"github.com/robdevops/storyengine/internal/clr"
)

// Game is the shape found in a game's assembly.
type Game struct {
	// Base is the chapters' base class.
	Base *clr.Type
	// Answer is Base's int field that the player's choice is put in.
	Answer *clr.Field
	// Wait is Base's iterator that shows the choices, its string
	// parameters, and waits for Answer; WaitNext is its state machine's
	// MoveNext.
	Wait, WaitNext *clr.Method
	// Writer is the method, of another class, that a chapter's
	// iterators type the player's replies through: an instance method
	// taking a string and a bool and returning an IEnumerator.
	Writer *clr.Method
	// Chapters are Base's concrete subclasses whose iterators call
	// Writer, in the order the assembly defines them.
	Chapters []Chapter
}

// Chapter is a concrete subclass of the base class.
type Chapter struct {
	Type *clr.Type
	// Runners are its iterator methods whose state machines call the
	// writer, in the order it defines them; Next are their MoveNext
	// methods, in the same order.
	Runners, Next []*clr.Method
	// Waits is how many calls of Wait its runners make.
	Waits int
}

// maxDepth is the most base classes followed from a chapter to Base.
const maxDepth = 8

// Find is the game's shape in the assembly a, of the domain d that holds
// the assemblies a refers to; false if a has none. Of several base
// classes of that shape, the first the assembly defines whose chapters
// wait on an answer at least once is taken.
func Find(a *clr.Assembly, d *clr.Domain) (*Game, bool) {
	if a == nil {
		return nil, false
	}
	for _, b := range a.Types {
		if g, ok := gameOf(a, d, b); ok {
			return g, true
		}
	}
	return nil, false
}

// gameOf is the game whose base class is b, if b is one.
func gameOf(a *clr.Assembly, d *clr.Domain, b *clr.Type) (*Game, bool) {
	if b.Interface() {
		return nil, false
	}
	for _, w := range b.Methods {
		if w.Static() || !stringParams(w.Sig) {
			continue
		}
		next := moveNext(w)
		if next == nil {
			continue
		}
		answer := waitsOn(next, b)
		if answer == nil {
			continue
		}
		g := &Game{Base: b, Answer: answer, Wait: w, WaitNext: next}
		var subs []*clr.Type
		for _, t := range a.Types {
			if t != b && !t.Abstract() && !t.Interface() && derives(d, t, b) {
				subs = append(subs, t)
			}
		}
		if g.Writer = g.writer(subs); g.Writer == nil {
			continue
		}
		waits := 0
		for _, t := range subs {
			if c, ok := g.chapter(t); ok {
				g.Chapters = append(g.Chapters, c)
				waits += c.Waits
			}
		}
		if len(g.Chapters) > 0 && waits > 0 {
			return g, true
		}
	}
	return nil, false
}

// calls calls f with each iterator of t, its MoveNext, and the methods
// of t's assembly that MoveNext calls, in order.
func calls(t *clr.Type, f func(m, next *clr.Method, called []*clr.Method)) {
	for _, m := range t.Methods {
		next := moveNext(m)
		if next == nil {
			continue
		}
		ins, err := next.Instructions()
		if err != nil {
			continue
		}
		var called []*clr.Method
		for _, in := range ins {
			if in.Op != clr.OpCall && in.Op != clr.OpCallvirt {
				continue
			}
			if def := calledDef(next.Type.Assembly, in); def != nil {
				called = append(called, def)
			}
		}
		f(m, next, called)
	}
}

// writer is, of the writer-shaped methods that the iterators of the
// subclasses subs call, other than those of the base class and of the
// calling subclass and the types nested in it, the one whose callers
// wait on the answer most often, then the one most iterators call,
// then the first called; nil if none is called.
func (g *Game) writer(subs []*clr.Type) *clr.Method {
	type score struct{ waits, runners int }
	scores := map[*clr.Method]*score{}
	var order []*clr.Method
	for _, t := range subs {
		calls(t, func(_, _ *clr.Method, called []*clr.Method) {
			waits := 0
			var found []*clr.Method
			for _, def := range called {
				switch {
				case def == g.Wait:
					waits++
				case isWriter(def, g.Base) && !within(def.Type, t) && !slices.Contains(found, def):
					found = append(found, def)
				}
			}
			for _, def := range found {
				s := scores[def]
				if s == nil {
					s = &score{}
					scores[def] = s
					order = append(order, def)
				}
				s.waits += waits
				s.runners++
			}
		})
	}
	var best *clr.Method
	for _, m := range order {
		if s, b := scores[m], scores[best]; b == nil || s.waits > b.waits || s.waits == b.waits && s.runners > b.runners {
			best = m
		}
	}
	return best
}

// within reports whether t is o or a type nested in it, through at most
// maxDepth outer types.
func within(t, o *clr.Type) bool {
	for range maxDepth {
		if t == nil {
			return false
		}
		if t == o {
			return true
		}
		t = t.Outer
	}
	return false
}

// chapter is t as a chapter, if its iterators call g's writer.
func (g *Game) chapter(t *clr.Type) (Chapter, bool) {
	c := Chapter{Type: t}
	calls(t, func(m, next *clr.Method, called []*clr.Method) {
		writes, waits := false, 0
		for _, def := range called {
			switch def {
			case g.Wait:
				waits++
			case g.Writer:
				writes = true
			}
		}
		if writes {
			c.Runners = append(c.Runners, m)
			c.Next = append(c.Next, next)
			c.Waits += waits
		}
	})
	return c, len(c.Runners) > 0
}

// calledDef is the method the call in calls, if a defines it.
func calledDef(a *clr.Assembly, in clr.Instr) *clr.Method {
	mem, ok := a.Member(in.Token())
	if !ok {
		return nil
	}
	m, _ := mem.Def.(*clr.Method)
	return m
}

// isWriter reports whether m has the writer's shape: an instance method
// of a class other than base, taking a string and a bool, and returning
// an IEnumerator.
func isWriter(m *clr.Method, base *clr.Type) bool {
	s := m.Sig
	return !m.Static() && m.Type != base && s != nil && s.HasThis && s.Generic == 0 && enumerator(s.Ret) &&
		len(s.Params) == 2 && s.Params[0].Elem == clr.ElemString && s.Params[1].Elem == clr.ElemBool
}

// stringParams reports whether s is an instance method's returning an
// IEnumerator, with one or more parameters, all strings.
func stringParams(s *clr.MethodSig) bool {
	if s == nil || !s.HasThis || s.Generic != 0 || !enumerator(s.Ret) || len(s.Params) == 0 {
		return false
	}
	for _, p := range s.Params {
		if p.Elem != clr.ElemString {
			return false
		}
	}
	return true
}

// enumerator reports whether s is System.Collections.IEnumerator.
func enumerator(s *clr.Sig) bool {
	return s != nil && s.Elem == clr.ElemClass && s.Type != nil && s.Type.Is("System.Collections", "IEnumerator")
}

// moveNext is the MoveNext of the state machine of the iterator m: m
// returns an IEnumerator and makes an object of a type nested in its
// own, whose MoveNext it is; nil if m is no such iterator.
func moveNext(m *clr.Method) *clr.Method {
	if m.Sig == nil || !enumerator(m.Sig.Ret) {
		return nil
	}
	ins, err := m.Instructions()
	if err != nil {
		return nil
	}
	for _, in := range ins {
		if in.Op != clr.OpNewobj {
			continue
		}
		ctor := calledDef(m.Type.Assembly, in)
		if ctor == nil || ctor.Type.Outer != m.Type {
			continue
		}
		for _, n := range ctor.Type.Methods {
			if n.Name == "MoveNext" && !n.Static() && n.Sig != nil && len(n.Sig.Params) == 0 && n.Sig.Ret.Elem == clr.ElemBool {
				return n
			}
		}
	}
	return nil
}

// Conditional branches, beyond those package clr names.
const (
	opBeqS   clr.Op = 0x2e
	opBneUnS clr.Op = 0x33
	opBeq    clr.Op = 0x3b
	opBneUn  clr.Op = 0x40
)

// waitsOn is the int field of b that the state machine's MoveNext next
// sets to 0 and then tests against 0, as a wait for the answer does;
// nil if none.
func waitsOn(next *clr.Method, b *clr.Type) *clr.Field {
	ins, err := next.Instructions()
	if err != nil {
		return nil
	}
	a := next.Type.Assembly
	field := func(in clr.Instr) *clr.Field {
		if in.Op != clr.OpLdfld && in.Op != clr.OpStfld {
			return nil
		}
		mem, ok := a.Member(in.Token())
		if !ok {
			return nil
		}
		f, _ := mem.Def.(*clr.Field)
		if f == nil || f.Type != b || f.Static() || f.Sig == nil || f.Sig.Elem != clr.ElemI4 {
			return nil
		}
		return f
	}
	zero := func(in clr.Instr) bool { n, ok := in.Int(); return ok && n == 0 }
	reset := map[*clr.Field]bool{}
	for i, in := range ins {
		f := field(in)
		if f == nil {
			continue
		}
		if in.Op == clr.OpStfld {
			if i > 0 && zero(ins[i-1]) {
				reset[f] = true
			}
			continue
		}
		if !reset[f] || i+1 >= len(ins) {
			continue
		}
		switch nx := ins[i+1]; {
		case nx.Op == clr.OpBrtrue || nx.Op == clr.OpBrtrueS || nx.Op == clr.OpBrfalse || nx.Op == clr.OpBrfalseS:
			return f
		case zero(nx) && i+2 < len(ins):
			switch ins[i+2].Op {
			case clr.OpCeq, opBeq, opBeqS, opBneUn, opBneUnS:
				return f
			}
		}
	}
	return nil
}

// derives reports whether t derives from b, through at most maxDepth
// base classes.
func derives(d *clr.Domain, t, b *clr.Type) bool {
	for range maxDepth {
		var ok bool
		if t, _, ok = d.Base(t); !ok {
			return false
		}
		if t == b {
			return true
		}
	}
	return false
}
