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
