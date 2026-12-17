package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/fungus"
	"github.com/robdevops/storyengine/internal/fungus/fungustest"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/layout"
	"github.com/robdevops/storyengine/story"
)

// porchScene is a scene the title may start besides the garden: Alice
// says a line, and the title is loaded with no medal unlocked.
func porchScene() *fungustest.Scene {
	s := &fungustest.Scene{Path: fungustest.PorchPath}
	fc := s.Object("Porch", true)
	s.Add(fc, "Fungus", "Flowchart", fungustest.Flowchart())
	blk := s.Add(fc, "Fungus", "Block", nil)
	enabled := s.Add(fc, "Fungus", "FlowchartEnabled", fungustest.Handler(blk))
	say := s.Add(fc, "Garden", "AliceSays", fungustest.Say(1, 0, "The porch is quiet.", false))
	home := s.Add(fc, "Garden", "Path", fungustest.Path(2, 0, "Title"))
	s.Replace(blk, fungustest.Block(1, "Porch", enabled, say, home))
	return s
}

// titleScene is a title with no flowchart and a button for each of the
// title's methods named.
func titleScene(methods ...string) *fungustest.Scene {
	const on, void = 2, 1
	s := &fungustest.Scene{Path: "Assets/Title.unity"}
	ts := s.Add(s.Object("Title", true), "Garden", "TitleScreen", nil)
	for _, m := range methods {
		s.AddTo(s.Object(m, true), fungustest.UI, "UnityEngine.UI", "Button", true,
			fungustest.Event(fungustest.Call{Target: ts, Method: m, Mode: void, State: on}))
	}
	return s
}

// newGame reads the garden game with the title given, then the porch,
// and is its rules, the notes on them, and its story.
func newGame(t *testing.T, title *fungustest.Scene) (story.FungusOptions, []string, *story.Story) {
	t.Helper()
	b, err := unity.OpenBuild(fungustest.Build(title, gardenScenes()[1], porchScene()))
	if err != nil {
		t.Fatal(err)
	}
	d, err := fungustest.Domain()
	if err != nil {
		t.Fatal(err)
	}
	g, err := fungus.Read(b, layout.CLR(d), d)
	if err != nil {
		t.Fatal(err)
	}
	o, notes := unityRules(d, g)
	st, err := story.ParseFungus(g, "Garden", o)
	if err != nil {
		t.Fatal(err)
	}
	return o, notes, st
}

// TestUnityNewGame: the title's New Game, read from its code, starts
// the story: its route by a saved number, through a method of its class
// and a lambda run once a fade ends, loading by name or by index, and
// by brtrue and brfalse. The porch loads the title with no ending
// marked as it starts, so that stays an ending. A title the rule
// doesn't fit starts the first scene as before: one load of a scene a
// ?: chooses, or a test of a number read with a default other than 0.
func TestUnityNewGame(t *testing.T) {
	const plain = `<<display "s1">>`
	const stays = "; the title shown with no ending marked stays an ending, as play may reach it before an ending is marked"
	const loads = "derived New Game: none, as New Game's scene loads are not each chosen by one test of a saved number"
	const other = "derived New Game: none, as New Game tests something other than a saved number against a constant"
	unmarked := []string{"ending", "ending 2"}
	some := &story.FungusStart{Scene: 1, Routes: []story.FungusRoute{{Key: fungustest.MedalKey, Cmp: 1, Value: 0, Scene: 2}}}
	for _, c := range []struct {
		name    string
		title   *fungustest.Scene
		start   *story.FungusStart
		note    string // in the notes, or the story's derived lines
		body    string // Start's
		ending  string // the passage of the title loaded with no ending marked
		endings []string
	}{
		{name: "no title code", title: titleScene(), body: plain, endings: unmarked},
		{name: "routed, by a lambda", title: titleScene("Back", "Begin"),
			start: &story.FungusStart{Scene: 1, Routes: []story.FungusRoute{{Key: fungustest.MedalKey, Cmp: 0, Value: 2, Scene: 2}},
				Resets: []string{fungustest.VolumeKey, fungustest.MusicKey}, Saves: []string{fungustest.VisitKey}},
			note:    "derived New Game: the title's code starts part 1, or part 2 where a saved number is 2" + stays,
			body:    `<<if $pp_medals is 2>>[[s2]]<<else>><<display "s1">><<endif>>`,
			endings: unmarked},
		{name: "plain", title: titleScene("Plain", "Back"), start: &story.FungusStart{Scene: 1},
			note: "derived New Game: the title's code starts part 1" + stays, body: plain, endings: unmarked},
		{name: "a story key deleted", title: titleScene("Wipe"),
			start: &story.FungusStart{Scene: 1, Routes: []story.FungusRoute{{Key: fungustest.MedalKey, Cmp: 5, Value: 1, Scene: 2}},
				Resets: []string{fungustest.HourKey}},
			note:    "derived New Game: the title's code starts part 1, or part 2 where a saved number gte 1, 1 saved keys of the story's deleted first" + stays,
			body:    "<<set $pp_hour to 0>>\n" + `<<if $pp_medals gte 1>>[[s2]]<<else>><<display "s1">><<endif>>`,
			endings: unmarked},
		{name: "unset, by brfalse", title: titleScene("Unset"), start: some,
			note: "derived New Game: the title's code starts part 1, or part 2 where a saved number is not 0" + stays,
			body: `<<if $pp_medals is not 0>>[[s2]]<<else>><<display "s1">><<endif>>`, endings: unmarked},
		{name: "some, by brtrue, with a default of 0", title: titleScene("Zero"), start: some,
			note: "derived New Game: the title's code starts part 1, or part 2 where a saved number is not 0" + stays,
			body: `<<if $pp_medals is not 0>>[[s2]]<<else>><<display "s1">><<endif>>`, endings: unmarked},
		{name: "a ?: of indexes", title: titleScene("Pick"), note: loads, body: plain, endings: unmarked},
		{name: "a ?: of names", title: titleScene("PickName"), note: loads, body: plain, endings: unmarked},
		{name: "a default other than 0", title: titleScene("Default"), note: other, body: plain, endings: unmarked},
		{name: "two clicks start a game", title: titleScene("Begin", "Plain"),
			note: "derived New Game: none, as 2 of the title's clicks load a scene with a flowchart", body: plain, endings: unmarked},
		{name: "a test of two saved numbers", title: titleScene("Odd"), note: other, body: plain, endings: unmarked},
		{name: "a story key saved", title: titleScene("Save"), start: &story.FungusStart{Scene: 1, Saves: []string{fungustest.MedalKey}},
			note: "derived New Game: none, as the title's code saves a key the story saves or loads too",
			body: plain, endings: unmarked},
	} {
		o, notes, st := newGame(t, c.title)
		switch {
		case c.start == nil && o.Start != nil, c.start != nil && (o.Start == nil || o.Start.Scene != c.start.Scene ||
			!slices.Equal(o.Start.Routes, c.start.Routes) || !slices.Equal(o.Start.Resets, c.start.Resets) || !slices.Equal(o.Start.Saves, c.start.Saves)):
			t.Errorf("%s: start %+v, want %+v", c.name, o.Start, c.start)
		}
		lines := append(notes, st.Derived...)
		if c.note != "" && !slices.Contains(lines, c.note) || c.note == "" && slices.ContainsFunc(lines, func(l string) bool { return strings.Contains(l, "New Game") }) {
			t.Errorf("%s: notes %q, want %q", c.name, lines, c.note)
		}
		if got := strings.TrimSpace(st.Passages["Start"].Body); got != c.body {
			t.Errorf("%s: Start %q, want %q", c.name, got, c.body)
		}
		if got := strings.TrimSpace(st.Passages["ending"].Body); got != c.ending {
			t.Errorf("%s: ending %q, want %q", c.name, got, c.ending)
		}
		var ends []string
		for _, e := range st.Ends {
			ends = append(ends, e.Target)
		}
		if !slices.Equal(ends, c.endings) {
			t.Errorf("%s: endings %q, want %q", c.name, ends, c.endings)
		}
	}
}

// TestRouteTest: a jump's test, as a route: each comparison of a saved
// number with a constant, short or long, either way round, and brtrue
// and brfalse as tests against 0; nothing else, nor a number read with
// a default other than 0.
func TestRouteTest(t *testing.T) {
	saved := ilValue{kind: ilSaved, key: "visits"}
	two := ilValue{kind: ilInt, n: 2}
	for _, c := range []struct {
		op   string
		x, y ilValue
		cmp  int // -1 for none
		n    int64
	}{
		{"beq.s", saved, two, 0, 2}, {"bne.un", saved, two, 1, 2}, {"blt.s", saved, two, 2, 2}, {"bgt", saved, two, 3, 2},
		{"ble", saved, two, 4, 2}, {"bge.s", saved, two, 5, 2},
		{"blt", two, saved, 3, 2}, {"bge", two, saved, 4, 2}, // 2 < visits: visits > 2
		{"brtrue.s", saved, ilValue{}, 1, 0}, {"brfalse", saved, ilValue{}, 0, 0},
		{"blt.un", saved, two, -1, 0}, {"beq", saved, saved, -1, 0}, {"beq", ilValue{kind: ilSaved}, two, -1, 0},
		{"beq", ilValue{kind: ilSaved, key: "visits", n: 1}, two, -1, 0}, {"brtrue", ilValue{kind: ilField}, ilValue{}, -1, 0},
		{"beq", ilValue{kind: ilSaved, key: "visits", dflt: true}, two, -1, 0}, {"brfalse", ilValue{kind: ilSaved, key: "visits", dflt: true}, ilValue{}, -1, 0},
	} {
		r, ok := routeTest(&ilEvent{kind: evBranch, op: c.op, x: c.x, y: c.y})
		if c.cmp < 0 && ok || c.cmp >= 0 && (!ok || r.Key != "visits" || r.Cmp != c.cmp || r.Value != c.n) {
			t.Errorf("%s %+v %+v: %+v %v", c.op, c.x, c.y, r, ok)
		}
	}
}
