package chatcode_test

import (
	"slices"
	"testing"

	"github.com/robdevops/storyengine/internal/chatcode"
	"github.com/robdevops/storyengine/internal/chatcode/chattest"
	"github.com/robdevops/storyengine/internal/clr"
)

func find(t *testing.T, o chattest.Options) (*chatcode.Game, bool) {
	t.Helper()
	a, err := clr.Read(chattest.Scripts(o))
	if err != nil {
		t.Fatal(err)
	}
	var d clr.Domain
	if err := d.Add(a); err != nil {
		t.Fatal(err)
	}
	return chatcode.Find(a, &d)
}

// TestFind: the invented game's shape is found, whatever its classes are
// called: the base class, its answer field, its waiting iterator and
// that iterator's MoveNext, the writer, and each chapter with its runner
// and how many times it asks, the one that never asks included.
func TestFind(t *testing.T) {
	g, ok := find(t, chattest.Options{Chapters: 3, Idle: true})
	if !ok {
		t.Fatal("not found")
	}
	if g.Base.Name != "Story" || g.Answer.Name != "Pick" || g.Wait.Name != "Ask" || g.WaitNext.Name != "MoveNext" || g.WaitNext.Type.Outer != g.Base {
		t.Errorf("base %v, answer %v, wait %v, next %v", g.Base, g.Answer.Name, g.Wait, g.WaitNext)
	}
	if g.Writer == nil || g.Writer.Type.Name != "Window" || g.Writer.Name != "Type" {
		t.Errorf("writer %v", g.Writer)
	}
	var names []string
	var waits []int
	for _, c := range g.Chapters {
		names = append(names, c.Type.Name)
		waits = append(waits, c.Waits)
		if len(c.Runners) != 1 || c.Runners[0].Name != "Run" || len(c.Next) != 1 || c.Next[0].Type.Outer != c.Type {
			t.Errorf("%s: runners %v, next %v", c.Type.Name, c.Runners, c.Next)
		}
	}
	if want := []string{"Evening", "Morning", "Noon", "Rehearsal"}; !slices.Equal(names, want) || !slices.Equal(waits, []int{1, 1, 1, 0}) {
		t.Errorf("chapters %q, waits %v", names, waits)
	}
}

// TestFindNot: code that lacks any part of the shape is no such game.
func TestFindNot(t *testing.T) {
	for name, o := range map[string]chattest.Options{
		"no reset":         {NoReset: true},
		"no test":          {NoTest: true},
		"long answer":      {LongPick: true},
		"writer of an int": {WriterInt: true},
		"abstract":         {AbstractOnly: true},
		"not derived":      {NotDerived: true},
		"no iterator":      {NoIterator: true},
		"never asks":       {NeverAsks: true, Idle: true},
	} {
		if g, ok := find(t, o); ok {
			t.Errorf("%s: found %v", name, g.Base)
		}
	}
	if _, ok := chatcode.Find(nil, &clr.Domain{}); ok {
		t.Error("found in no assembly")
	}
}

// TestFindDecoy: a writer-shaped method that a chapter which never asks
// calls first, or that a chapter defines for itself, is not taken for
// the writer.
func TestFindDecoy(t *testing.T) {
	for name, o := range map[string]chattest.Options{
		"earlier decoy": {Chapters: 2, Decoy: true},
		"own decoy":     {Chapters: 2, SelfDecoy: true},
		"both":          {Chapters: 2, Decoy: true, SelfDecoy: true, Idle: true},
	} {
		g, ok := find(t, o)
		if !ok {
			t.Errorf("%s: not found", name)
			continue
		}
		if g.Writer == nil || g.Writer.Type.Name != "Window" || g.Writer.Name != "Type" {
			t.Errorf("%s: writer %v", name, g.Writer)
		}
		var names []string
		var waits []int
		for _, c := range g.Chapters {
			names = append(names, c.Type.Name)
			waits = append(waits, c.Waits)
		}
		want, wantWaits := []string{"Evening", "Morning"}, []int{1, 1}
		if o.Idle {
			want, wantWaits = append(want, "Rehearsal"), append(wantWaits, 0)
		}
		if !slices.Equal(names, want) || !slices.Equal(waits, wantWaits) {
			t.Errorf("%s: chapters %q, waits %v", name, names, waits)
		}
	}
}

// TestFindTests: Ask's test of Pick is found in each form a compiler
// gives it, and not where Pick is compared with anything but 0.
func TestFindTests(t *testing.T) {
	zero, one := int32(0), int32(1)
	for _, c := range []struct {
		name    string
		test    uint16
		against *int32
		ok      bool
	}{
		{"brtrue.s", 0x2d, nil, true},
		{"brfalse.s", 0x2c, nil, true},
		{"brtrue", 0x3a, nil, true},
		{"brfalse", 0x39, nil, true},
		{"ceq 0", 0xfe01, &zero, true},
		{"beq.s 0", 0x2e, &zero, true},
		{"beq 0", 0x3b, &zero, true},
		{"bne.un.s 0", 0x33, &zero, true},
		{"bne.un 0", 0x40, &zero, true},
		{"ceq 1", 0xfe01, &one, false},
		{"beq.s 1", 0x2e, &one, false},
		{"bne.un 1", 0x40, &one, false},
		{"br", 0x2b, nil, false},
	} {
		g, ok := find(t, chattest.Options{Test: c.test, Against: c.against})
		if ok != c.ok {
			t.Errorf("%s: found %v", c.name, ok)
		} else if ok && g.Answer.Name != "Pick" {
			t.Errorf("%s: answer %v", c.name, g.Answer.Name)
		}
	}
}
