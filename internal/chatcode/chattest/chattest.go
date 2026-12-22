// Package chattest writes, for tests, the assembly of a small invented
// chat game whose story is its code, of the shape package chatcode
// finds: a base class Story with an int field Pick and an iterator Ask
// that waits for it, a class Window with an iterator Type(string, bool)
// that types a reply, and chapters deriving from Story whose iterator
// Run asks Alice a question and types her reply to Bob.
package chattest

import (
	"github.com/robdevops/storyengine/internal/clr/clrtest"
)

// Name is the assembly's name, which Unity gives a game's own scripts.
const Name = "Assembly-CSharp"

// Options change the game, each in a way that breaks its shape but for
// Chapters and Idle.
type Options struct {
	// Chapters is how many chapters there are; 1 if 0.
	Chapters int
	// Idle adds a chapter whose runner types but never asks.
	Idle bool
	// NoReset leaves out Ask's setting Pick to 0 before it waits.
	NoReset bool
	// NoTest leaves out Ask's test of Pick.
	NoTest bool
	// LongPick makes Pick a long.
	LongPick bool
	// WriterInt makes Type's second parameter an int.
	WriterInt bool
	// AbstractOnly makes the chapters abstract.
	AbstractOnly bool
	// NotDerived makes the chapters derive from MonoBehaviour, not Story.
	NotDerived bool
	// NoIterator makes Run a plain method, not an iterator.
	NoIterator bool
	// NeverAsks makes every chapter's runner type but never ask.
	NeverAsks bool
}

func ext(asm, ns, name string) *clrtest.Ext { return &clrtest.Ext{Asm: asm, Namespace: ns, Name: name} }

var (
	enumerator = clrtest.Class(ext("mscorlib", "System.Collections", "IEnumerator"))
	object     = clrtest.Class(ext("mscorlib", "System", "Object"))
	mono       = clrtest.Class(ext("UnityEngine", "UnityEngine", "MonoBehaviour"))
)

// iterator gives owner an iterator method name of args, whose state
// machine, a type nested in owner with a field for owner, runs next.
func iterator(owner *clrtest.Type, name string, args []clrtest.T, next func(outer clrtest.T, self clrtest.T) []clrtest.Ins) (*clrtest.Method, *clrtest.Type) {
	sm := &clrtest.Type{Name: "<" + name + ">d__0", Flags: 0x103, Outer: owner, Base: clrtest.Ptr(object),
		Fields: []*clrtest.Field{{Name: "<>4__this", Flags: 0x6, Type: clrtest.Class(owner)}}}
	sm.Methods = []*clrtest.Method{
		{Name: ".ctor", Flags: 0x1886, Ret: clrtest.Void, Code: []clrtest.Ins{clrtest.Ret}},
		{Name: "MoveNext", Flags: 0x1e1, Ret: clrtest.Bool, Code: next(clrtest.Class(owner), clrtest.Class(sm))},
	}
	m := &clrtest.Method{Name: name, Flags: 0x84, Ret: enumerator, Args: args, Code: []clrtest.Ins{
		clrtest.Newobj(clrtest.Class(sm)),
		clrtest.Ret,
	}}
	return m, sm
}

// Scripts is the game's assembly.
func Scripts(o Options) []byte {
	pick := clrtest.I4
	if o.LongPick {
		pick = clrtest.I8
	}
	window := &clrtest.Type{Name: "Window", Flags: 0x100001, Base: clrtest.Ptr(mono)}
	second := clrtest.Bool
	if o.WriterInt {
		second = clrtest.I4
	}
	window.Methods = []*clrtest.Method{{Name: "Type", Flags: 0x86, Ret: enumerator, Args: []clrtest.T{clrtest.String, second},
		Code: []clrtest.Ins{clrtest.Op(0x14), clrtest.Ret}}}

	story := &clrtest.Type{Name: "Story", Flags: 0x100081, Base: clrtest.Ptr(mono), Fields: []*clrtest.Field{
		{Name: "window", Flags: 0x4, Type: clrtest.Class(window)},
		{Name: "Pick", Flags: 0x4, Type: pick},
	}}
	ask, askSM := iterator(story, "Ask", []clrtest.T{clrtest.String, clrtest.String}, func(outer, self clrtest.T) []clrtest.Ins {
		var code []clrtest.Ins
		if !o.NoReset {
			code = append(code, clrtest.Op(0x02), clrtest.Ldfld(self, "<>4__this", outer), clrtest.LdcI4(0), clrtest.Stfld(outer, "Pick", pick))
		}
		if !o.NoTest {
			// if (Pick == 0) return true;
			code = append(code, clrtest.Op(0x02), clrtest.Ldfld(self, "<>4__this", outer), clrtest.Ldfld(outer, "Pick", pick),
				clrtest.Op(0x2d, 2), clrtest.LdcI4(1), clrtest.Ret)
		}
		return append(code, clrtest.LdcI4(0), clrtest.Ret)
	})
	story.Methods = []*clrtest.Method{ask}
	types := []*clrtest.Type{window, story, askSM}

	chapter := func(name string, asks bool) {
		base := clrtest.Class(story)
		if o.NotDerived {
			base = mono
		}
		flags := uint32(0x100001)
		if o.AbstractOnly {
			flags |= 0x80
		}
		c := &clrtest.Type{Name: name, Flags: flags, Base: clrtest.Ptr(base)}
		// body is the runner's code, given the code that loads the chapter.
		body := func(this []clrtest.Ins, end []clrtest.Ins) []clrtest.Ins {
			var code []clrtest.Ins
			if asks {
				code = append(code, this...)
				code = append(code, clrtest.Ldstr("Hi Bob"), clrtest.Ldstr("Bye Bob"),
					clrtest.Call(clrtest.Class(story), "Ask", false, enumerator, clrtest.String, clrtest.String), clrtest.Op(0x26))
			}
			code = append(code, this...)
			code = append(code, clrtest.Ldfld(clrtest.Class(story), "window", clrtest.Class(window)),
				clrtest.Ldstr("Hello Alice<<<<<Bob~"), clrtest.LdcI4(0),
				clrtest.Callvirt(clrtest.Class(window), "Type", enumerator, clrtest.String, second), clrtest.Op(0x26))
			return append(code, end...)
		}
		if o.NoIterator {
			m := &clrtest.Method{Name: "Run", Flags: 0x81, Ret: clrtest.Void, Code: body([]clrtest.Ins{clrtest.Op(0x02)}, []clrtest.Ins{clrtest.Ret})}
			c.Methods = []*clrtest.Method{m}
			types = append(types, c)
			return
		}
		run, sm := iterator(c, "Run", nil, func(outer, self clrtest.T) []clrtest.Ins {
			return body([]clrtest.Ins{clrtest.Op(0x02), clrtest.Ldfld(self, "<>4__this", outer)}, []clrtest.Ins{clrtest.LdcI4(0), clrtest.Ret})
		})
		c.Methods = []*clrtest.Method{run}
		types = append(types, c, sm)
	}
	n := max(o.Chapters, 1)
	names := []string{"Evening", "Morning", "Noon", "Night", "Dawn", "Dusk"}
	for i := range n {
		chapter(names[i%len(names)], !o.NeverAsks)
	}
	if o.Idle {
		chapter("Rehearsal", false)
	}
	a := clrtest.Asm{Name: Name, Types: types}
	return a.Bytes()
}
