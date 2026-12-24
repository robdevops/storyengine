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
// username, her name is still asked, the question open as NameAsked
// says, and her username is the screen name, not asked: the first
// chapter then asks for its icon, and plays with the name typed and the
// username, each saved.
func TestNamesGiven(t *testing.T) {
	e := profileEngine(t)
	if !e.TakesNames() {
		t.Fatal("takes no names")
	}
	name := step(t, e, nil, story.EngineStart, names("Alice Liddell", "bob99"))
	if name.Input == nil || name.Mark == nil || name.Mark.ID != story.EngineDay(1) || e.NameAsked(name.State) != story.AsksName {
		t.Fatalf("first turn %+v", name)
	}
	if _, ok := name.Vars[story.ReaderName]; ok {
		t.Error("a turn keeps the reader's name")
	}
	vars := answer(name, "Alice")
	vars[story.ReaderName], vars[story.ReaderHandle] = "Alice Liddell", "bob99"
	icon := step(t, e, name.State, story.EngineGo, vars)
	if icon.Input != nil || len(icon.Choices) != 4 || e.NameAsked(icon.State) != 0 {
		t.Fatalf("icon turn %+v", icon)
	}
	if got := keptNames(t, icon); !slices.Equal(got, []string{"Alice", "bob99"}) {
		t.Errorf("saved %q", got)
	}
	first := step(t, e, icon.State, icon.Choices[1].Target, icon.Vars)
	prefixes, lines := sentPrefixes(t, e, first)
	if !slices.Equal(prefixes, []string{"bob99"}) || !slices.Contains(lines, "Alice waves") {
		t.Errorf("prefixes %q, lines %q", prefixes, lines)
	}
}

// TestNamesNoHandle: with a display name and no username, the screen
// name is the display name's first word.
func TestNamesNoHandle(t *testing.T) {
	e := profileEngine(t)
	name := step(t, e, nil, story.EngineStart, names("Bob Jones", ""))
	vars := answer(name, "Alice")
	vars[story.ReaderName] = "Bob Jones"
	icon := step(t, e, name.State, story.EngineGo, vars)
	if icon.Input != nil || len(icon.Choices) != 4 {
		t.Fatalf("icon turn %+v", icon)
	}
	if got := keptNames(t, icon); !slices.Equal(got, []string{"Alice", "Bob"}) {
		t.Errorf("saved %q", got)
	}
	prefixes, _ := sentPrefixes(t, e, step(t, e, icon.State, icon.Choices[0].Target, icon.Vars))
	if !slices.Equal(prefixes, []string{"Bob"}) {
		t.Errorf("prefixes %q", prefixes)
	}
}

// TestNamesClipped: a screen name longer than the game's field takes is
// cut to it and trimmed, as a typed one is.
func TestNamesClipped(t *testing.T) {
	e := profileEngine(t)
	for _, c := range []struct{ display, handle, want string }{
		{"Alice", "bobthebuilder99", "bobthebuilde"},
		{"Bobbington-Smythe Alice", "   ", "Bobbington-S"},
		{"Bobbingtonn Alice", "", "Bobbingtonn"},
	} {
		name := step(t, e, nil, story.EngineStart, names(c.display, c.handle))
		vars := answer(name, "Alice")
		vars[story.ReaderName], vars[story.ReaderHandle] = c.display, c.handle
		icon := step(t, e, name.State, story.EngineGo, vars)
		if got := keptNames(t, icon); !slices.Equal(got, []string{"Alice", c.want}) {
			t.Errorf("%q, %q: saved %q", c.display, c.handle, got)
		}
	}
}

// TestNamesNone: with no names the screen name is asked too, as
// before; a username alone answers it.
func TestNamesNone(t *testing.T) {
	e := profileEngine(t)
	for _, vars := range []story.Vars{{}, {story.ReaderName: "  "}} {
		name := step(t, e, nil, story.EngineStart, vars)
		if name.Input == nil {
			t.Fatalf("%v: not asked: %+v", vars, name)
		}
		screen := step(t, e, name.State, story.EngineGo, answer(name, "Alice"))
		if screen.Input == nil || e.NameAsked(screen.State) != story.AsksScreen {
			t.Errorf("%v: screen name not asked: %+v", vars, screen)
		}
	}
	name := step(t, e, nil, story.EngineStart, story.Vars{story.ReaderHandle: "bob99"})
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
// network gave names, still wants the name typed once it does: nothing
// typed asks again, and once it is, the screen name is the username.
// Saved at the screen name question, the answer typed is the screen
// name, as NameAsked says that question is open.
func TestNamesResume(t *testing.T) {
	e := profileEngine(t)
	name := step(t, e, nil, story.EngineStart, story.Vars{})
	vars := names("Alice", "bob99")
	vars[chatstory.Kept] = name.Vars[chatstory.Kept]
	again := step(t, e, name.State, story.EngineGo, vars)
	if again.Input == nil || e.NameAsked(again.State) != story.AsksName {
		t.Fatalf("resumed with nothing typed %+v", again)
	}
	vars = answer(name, "Bob")
	vars[story.ReaderName], vars[story.ReaderHandle] = "Alice", "bob99"
	icon := step(t, e, name.State, story.EngineGo, vars)
	if got := keptNames(t, icon); icon.Input != nil || !slices.Equal(got, []string{"Bob", "bob99"}) {
		t.Errorf("typed name, then %+v, saved %q", icon.Input, got)
	}
	screen := step(t, e, name.State, story.EngineGo, answer(name, "Bob"))
	if screen.Input == nil || e.NameAsked(screen.State) != story.AsksScreen {
		t.Fatalf("screen name turn %+v", screen)
	}
	vars = answer(screen, "Alice")
	vars[story.ReaderName] = "Bob"
	icon = step(t, e, screen.State, story.EngineGo, vars)
	if got := keptNames(t, icon); icon.Input != nil || !slices.Equal(got, []string{"Bob", "Alice"}) {
		t.Errorf("resumed at the screen name %+v, saved %q", icon.Input, got)
	}
	if e.NameAsked(nil) != 0 || e.NameAsked([]byte("{}")) != 0 {
		t.Error("a name question in no state")
	}
}

// TestNamesRun: a run is given no names, so it still types them.
func TestNamesRun(t *testing.T) {
	r := profileEngine(t).Run(rand.New(rand.NewPCG(1, 2)), 1000, nil)
	if r.Counts["inputs"] != 2 {
		t.Errorf("run %+v", r)
	}
}

// TestNotesNamed: a note about the partner starts with his name, as the
// game's code has it, and one about the player with her screen name; the
// partner's own lines are as they are.
func TestNotesNamed(t *testing.T) {
	gm := chatvmtest.Build(t, chatvmtest.Options{Profile: true, Partner: 1, Away: true})
	e, err := chatstory.New(gm.G, chatstory.Options{Code: gm.Bytes, Profile: gm.G.Profile()})
	if err != nil {
		t.Fatal(err)
	}
	if e.Partner() != chatvmtest.PartnerName {
		t.Errorf("partner %q", e.Partner())
	}
	tu := step(t, e, nil, story.EngineStart, story.Vars{})
	system := map[string]bool{}
	for !tu.End {
		target, vars := story.EngineGo, tu.Vars
		switch {
		case tu.Input != nil:
			vars = answer(tu, "ann_1")
		case len(tu.Choices) > 0:
			target = tu.Choices[len(tu.Choices)-1].Target
		}
		tu = step(t, e, tu.State, target, vars)
		for i, l := range tu.Lines {
			system[l] = tu.System[i]
		}
	}
	for l, want := range map[string]bool{"Hi Alice": false, "Bob Hi again": true, "ann_1 Alice is away": true} {
		if sys, ok := system[l]; !ok || sys != want {
			t.Errorf("line %q: posted %v, a note %v; want a note %v", l, ok, sys, want)
		}
	}
}
