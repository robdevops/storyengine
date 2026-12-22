package chatstory_test

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/chatstory"
	"github.com/robdevops/storyengine/internal/chatvm/chatvmtest"
	"github.com/robdevops/storyengine/story"
	"github.com/robdevops/storyengine/story/enginetest"
)

// nameLength is the most the invented game's input fields take.
const nameLength = 12

// profileEngine is the invented game with a profile: three icons before
// its first chapter, one before its second.
func profileEngine(t *testing.T) *chatstory.Engine {
	t.Helper()
	return profileEngineOf(t, nameLength)
}

// profileEngineOf is profileEngine with names of at most max units.
func profileEngineOf(t *testing.T, max int) *chatstory.Engine {
	t.Helper()
	gm := chatvmtest.Build(t, chatvmtest.Options{Profile: true})
	e, err := chatstory.New(gm.G, chatstory.Options{Code: gm.Bytes, Profile: gm.G.Profile(), NameLength: max, Icons: [][]chatstory.Icon{
		{{ID: 1, Picture: "icon/1.png"}, {ID: 2, Picture: "icon/2.png"}, {ID: 3, Picture: "icon/3.png"}},
		{{ID: 3, Picture: "icon/3.png"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestProfileConformance(t *testing.T) {
	enginetest.Conformance(t, profileEngine(t), enginetest.Options{Kept: []string{chatstory.Kept}})
}

// step is e's Step, failing t on an error.
func step(t *testing.T, e *chatstory.Engine, state []byte, target string, vars story.Vars) story.Turn {
	t.Helper()
	tu, err := e.Step(state, target, vars)
	if err != nil {
		t.Fatal(err)
	}
	return tu
}

// answer is the vars after tu with text typed.
func answer(tu story.Turn, text string) story.Vars {
	vars := story.Vars{}
	for k, v := range tu.Vars {
		vars[k] = v
	}
	vars[tu.Input.Var] = text
	return vars
}

// TestProfile: the first chapter asks for a name, a screen name and an
// icon, in turn, each typed name trimmed and cut to twelve; an empty
// answer is asked again; the chapter then plays with them, the name in
// its lines and the screen name the sent lines' prefix. The second
// chapter asks only for its icon; keeping it keeps the one picked.
func TestProfile(t *testing.T) {
	e := profileEngine(t)
	if pics, _ := e.Assets(); !slices.Equal(pics, []string{"icon/1.png", "icon/2.png", "icon/3.png"}) {
		t.Errorf("assets %q", pics)
	}
	name := step(t, e, nil, story.EngineStart, story.Vars{})
	if name.Input == nil || name.Input.Max != nameLength || name.Input.Target != story.EngineGo || len(name.Lines) != 0 ||
		name.Mark == nil || name.Mark.ID != story.EngineDay(1) {
		t.Fatalf("name turn %+v", name)
	}
	again := step(t, e, name.State, story.EngineGo, answer(name, "   "))
	if again.Input == nil || again.Input.Ask != name.Input.Ask || again.Mark != nil {
		t.Fatalf("an empty name is not asked again: %+v", again)
	}
	screen := step(t, e, again.State, story.EngineGo, answer(again, "  Alice Liddell-Smith "))
	if screen.Input == nil || screen.Input.Ask == name.Input.Ask {
		t.Fatalf("screen name turn %+v", screen)
	}
	icon := step(t, e, screen.State, story.EngineGo, answer(screen, " bob99 "))
	if icon.Input != nil || len(icon.Choices) != 4 || icon.Choices[3].Text != "Keep current" || icon.Pictures[2] != "icon/2.png" ||
		!icon.System[0] || !icon.System[2] || icon.Lines[2] != "b" {
		t.Fatalf("icon turn %+v", icon)
	}
	first := step(t, e, icon.State, icon.Choices[1].Target, icon.Vars)
	if first.Mark != nil {
		t.Error("the chapter is marked again after its questions")
	}
	var lines []string
	tu := first
	for tu.Mark == nil {
		lines = append(lines, tu.Lines...)
		for i, d := range tu.Drafts {
			if d.Sent && d.Prefix != "bob99" {
				t.Errorf("sent line %d's prefix %q", i, d.Prefix)
			}
		}
		target := story.EngineGo
		if len(tu.Choices) > 0 {
			target = tu.Choices[0].Target
		}
		if tu.End {
			t.Fatal("no second chapter")
		}
		tu = step(t, e, tu.State, target, tu.Vars)
	}
	if !slices.Contains(lines, "Alice Lidd waves") {
		t.Errorf("no line with the name cut to twelve and trimmed: %q", lines)
	}
	if !slices.Contains(lines, "Nice hat") {
		t.Errorf("the icon picked is not the saved one: %q", lines)
	}
	second := tu
	if second.Input != nil || len(second.Choices) != 2 || second.Mark == nil || second.Mark.ID != story.EngineDay(2) {
		t.Fatalf("second chapter's icon turn %+v", second)
	}
	kept := step(t, e, second.State, second.Choices[1].Target, second.Vars)
	if kept.Mark != nil || len(kept.Choices) == 0 {
		t.Errorf("second chapter %+v", kept)
	}
	if _, err := e.Step(second.State, story.EngineChoice(2), second.Vars); err == nil {
		t.Error("a choice past keep is taken")
	}
	// Starting the first chapter again asks again.
	if re := step(t, e, name.Mark.State, story.EngineDay(1), name.Mark.Vars); re.Input == nil {
		t.Errorf("first chapter again %+v", re)
	}
}

// TestProfileRun: a run types its answer and picks icons.
func TestProfileRun(t *testing.T) {
	r := profileEngine(t).Run(rand.New(rand.NewPCG(1, 2)), 1000, nil)
	if r.Err != nil || r.End != chatstory.Ending || r.Counts["inputs"] != 2 || r.Counts["icons"] != 2 {
		t.Errorf("run %+v", r)
	}
}

func TestTrimName(t *testing.T) {
	for in, want := range map[string]string{
		"  Bob  ":               "Bob",
		"Alice Liddell":         "Alice Liddel",
		"Alice       Bob":       "Alice",
		"\U0001F600Alice123456": "\U0001F600Alice12345",
		"":                      "",
	} {
		if got := chatstory.TrimName(in, nameLength); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
	for in, want := range map[string]string{" Alice Liddell-Smith ": "Alice Liddell-Smith", "Bob": "Bob", "Alice Bob": "Alice"} {
		max := 0
		if want == "Alice" {
			max = 6
		}
		if got := chatstory.TrimName(in, max); got != want {
			t.Errorf("%q, at most %d: %q, want %q", in, max, got, want)
		}
	}
}

// TestNoNameLength: a game whose input fields take any length asks for
// a name of any length and keeps it whole.
func TestNoNameLength(t *testing.T) {
	e := profileEngineOf(t, 0)
	name := step(t, e, nil, story.EngineStart, story.Vars{})
	if name.Input == nil || name.Input.Max != 0 {
		t.Fatalf("name turn %+v", name)
	}
}

// names are the vars of a reader whose chat network gives their display
// name and, if not "", their username.
func names(name, handle string) story.Vars {
	v := story.Vars{story.ReaderName: name}
	if handle != "" {
		v[story.ReaderHandle] = handle
	}
	return v
}

// keptNames are the saved string values in tu's kept global, in order.
func keptNames(t *testing.T, tu story.Turn) []string {
	t.Helper()
	text, _ := tu.Vars[chatstory.Kept].(string)
	var items []string
	if err := json.Unmarshal([]byte(text), &items); err != nil {
		t.Fatalf("kept %q: %v", text, err)
	}
	var out []string
	for i := 1; i < len(items); i += 2 {
		if s, ok := strings.CutPrefix(items[i], "s:"); ok {
			out = append(out, s)
		}
	}
	return out
}

// sentPrefixes plays on from tu, taking the first choice, to the next
// chapter's mark, and is the prefixes of the sent lines and the lines.
func sentPrefixes(t *testing.T, e *chatstory.Engine, tu story.Turn) (prefixes, lines []string) {
	t.Helper()
	for {
		lines = append(lines, tu.Lines...)
		for _, d := range tu.Drafts {
			if d.Sent && !slices.Contains(prefixes, d.Prefix) {
				prefixes = append(prefixes, d.Prefix)
			}
		}
		if tu.End {
			t.Fatal("no second chapter")
		}
		target := story.EngineGo
		if len(tu.Choices) > 0 {
			target = tu.Choices[0].Target
		}
		next := step(t, e, tu.State, target, tu.Vars)
		if next.Mark != nil {
			return prefixes, lines
		}
		tu = next
	}
}

// TestNamesGiven: where the chat network gives Alice's display name and
// username, neither is asked: the first chapter asks only for its icon,
// and plays with her display name as her name and her username as her
// screen name, each saved.
func TestNamesGiven(t *testing.T) {
	e := profileEngine(t)
	if !e.TakesNames() {
		t.Fatal("takes no names")
	}
	icon := step(t, e, nil, story.EngineStart, names("Alice", "bob99"))
	if icon.Input != nil || len(icon.Choices) != 4 || icon.Mark == nil || icon.Mark.ID != story.EngineDay(1) {
		t.Fatalf("first turn %+v", icon)
	}
	if got := keptNames(t, icon); !slices.Equal(got, []string{"Alice", "bob99"}) {
		t.Errorf("saved %q", got)
	}
	if _, ok := icon.Vars[story.ReaderName]; ok {
		t.Error("a turn keeps the reader's name")
	}
	first := step(t, e, icon.State, icon.Choices[1].Target, icon.Vars)
	prefixes, lines := sentPrefixes(t, e, first)
	if !slices.Equal(prefixes, []string{"bob99"}) || !slices.Contains(lines, "Alice waves") {
		t.Errorf("prefixes %q, lines %q", prefixes, lines)
	}
}

// TestNamesNoHandle: with a display name and no username, the screen
// name is the display name.
func TestNamesNoHandle(t *testing.T) {
	e := profileEngine(t)
	icon := step(t, e, nil, story.EngineStart, names("Bob", ""))
	if icon.Input != nil || len(icon.Choices) != 4 {
		t.Fatalf("first turn %+v", icon)
	}
	if got := keptNames(t, icon); !slices.Equal(got, []string{"Bob", "Bob"}) {
		t.Errorf("saved %q", got)
	}
	prefixes, _ := sentPrefixes(t, e, step(t, e, icon.State, icon.Choices[0].Target, icon.Vars))
	if !slices.Equal(prefixes, []string{"Bob"}) {
		t.Errorf("prefixes %q", prefixes)
	}
}

// TestNamesClipped: names longer than the game's field takes are cut
// to it and trimmed, as typed ones are.
func TestNamesClipped(t *testing.T) {
	e := profileEngine(t)
	icon := step(t, e, nil, story.EngineStart, names("Alice Liddell-Smith", "bobthebuilder99"))
	if got := keptNames(t, icon); !slices.Equal(got, []string{"Alice Liddel", "bobthebuilde"}) {
		t.Errorf("saved %q", got)
	}
	// A username of only spaces is none: the display name, cut.
	icon = step(t, e, nil, story.EngineStart, names("Alice Liddell-Smith", "   "))
	if got := keptNames(t, icon); !slices.Equal(got, []string{"Alice Liddel", "Alice Liddel"}) {
		t.Errorf("saved %q", got)
	}
}

// TestNamesNone: with no display name the names are asked, as before,
// even with a username, which then answers the screen name.
func TestNamesNone(t *testing.T) {
	e := profileEngine(t)
	for _, vars := range []story.Vars{{}, {story.ReaderName: "  "}} {
		if tu := step(t, e, nil, story.EngineStart, vars); tu.Input == nil {
			t.Errorf("%v: not asked: %+v", vars, tu)
		}
	}
	name := step(t, e, nil, story.EngineStart, story.Vars{story.ReaderHandle: "bob99"})
	if name.Input == nil {
		t.Fatalf("first turn %+v", name)
	}
	vars := answer(name, "Alice")
	vars[story.ReaderHandle] = "bob99"
	icon := step(t, e, name.State, story.EngineGo, vars)
	if icon.Input != nil || len(icon.Choices) != 4 {
		t.Fatalf("the screen name asked with a username: %+v", icon)
	}
	if got := keptNames(t, icon); !slices.Equal(got, []string{"Alice", "bob99"}) {
		t.Errorf("saved %q", got)
	}
}

// TestNamesResume: a play saved at the name question, before the chat
// network gave names, goes on once it does: with nothing typed, both
// names are its; with a name typed, that is the name, and the screen
// name is the username. Saved at the screen name, that is filled too.
func TestNamesResume(t *testing.T) {
	e := profileEngine(t)
	name := step(t, e, nil, story.EngineStart, story.Vars{})
	if name.Input == nil {
		t.Fatalf("first turn %+v", name)
	}
	vars := names("Alice", "bob99")
	vars[chatstory.Kept] = name.Vars[chatstory.Kept]
	icon := step(t, e, name.State, story.EngineGo, vars)
	if icon.Input != nil || len(icon.Choices) != 4 {
		t.Fatalf("resumed %+v", icon)
	}
	if got := keptNames(t, icon); !slices.Equal(got, []string{"Alice", "bob99"}) {
		t.Errorf("saved %q", got)
	}
	vars = answer(name, "Bob")
	vars[story.ReaderName], vars[story.ReaderHandle] = "Alice", "bob99"
	icon = step(t, e, name.State, story.EngineGo, vars)
	if got := keptNames(t, icon); icon.Input != nil || !slices.Equal(got, []string{"Bob", "bob99"}) {
		t.Errorf("typed name, then %+v, saved %q", icon.Input, got)
	}
	screen := step(t, e, name.State, story.EngineGo, answer(name, "Bob"))
	if screen.Input == nil {
		t.Fatalf("screen name turn %+v", screen)
	}
	vars = names("Alice", "")
	vars[chatstory.Kept] = screen.Vars[chatstory.Kept]
	icon = step(t, e, screen.State, story.EngineGo, vars)
	if got := keptNames(t, icon); icon.Input != nil || !slices.Equal(got, []string{"Bob", "Alice"}) {
		t.Errorf("resumed at the screen name %+v, saved %q", icon.Input, got)
	}
}

// TestNamesRun: a run is given no names, so it still types them.
func TestNamesRun(t *testing.T) {
	r := profileEngine(t).Run(rand.New(rand.NewPCG(1, 2)), 1000, nil)
	if r.Counts["inputs"] != 2 {
		t.Errorf("run %+v", r)
	}
}
