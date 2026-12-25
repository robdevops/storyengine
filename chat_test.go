package main

import (
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/ink"
	"github.com/robdevops/storyengine/story"
)

// chatFile reads a chat story of testdata/chat: Twee, or ink exported to
// JSON.
func chatFile(t *testing.T, name string) *story.Story {
	t.Helper()
	path := filepath.Join("testdata", "chat", name)
	v := variant{id: "x_en", title: "x", twee: path}
	if isInk(path) {
		v.twee, v.inkOwn = "", path
	}
	st, err := readVariant(v)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

// chatPlay plays st: each digit of picks is the choice taken, and answers
// are what is typed. It is the lines, and the ending's title.
func chatPlay(t *testing.T, st *story.Story, picks string, answers ...string) (lines []string, end string) {
	t.Helper()
	var state []byte
	target, vars := story.EngineStart, story.Vars{}
	for range 1000 {
		turn, err := st.Engine.Step(state, target, vars)
		if err != nil {
			t.Fatal(err)
		}
		lines = append(lines, turn.Lines...)
		state, target, vars = turn.State, story.EngineGo, story.Vars{}
		switch {
		case turn.End:
			e, _ := st.Ending(turn.Place)
			return lines, e.Text
		case turn.Input != nil:
			vars[turn.Input.Var], answers = answers[0], answers[1:]
		case len(turn.Choices) > 0:
			if picks == "" {
				return lines, ""
			}
			i := int(picks[0] - '0')
			lines = append(lines, "> "+turn.Choices[i].Said())
			target, picks = turn.Choices[i].Target, picks[1:]
		}
	}
	t.Fatal("no end")
	return nil, ""
}

// The example plays the same from Twee and from ink, on each way to its
// four endings.
func TestChatTweeAndInk(t *testing.T) {
	twee, ink := chatFile(t, "night-garden.twee"), chatFile(t, "night-garden.json")
	if ink.Title != twee.Title || ink.Chat == nil || !slices.Equal(ink.Endings(), twee.Endings()) {
		t.Errorf("ink's title %q, endings %q", ink.Title, ink.Endings())
	}
	for picks, want := range map[string]string{"0000": "The new tenant", "1111": "Still on", "0101": "Three keepers", "1012": "A midnight snack"} {
		a, end := chatPlay(t, twee, picks, "Prickle")
		b, inkEnd := chatPlay(t, ink, picks, "Prickle")
		if end != want || inkEnd != want || !slices.Equal(a, b) {
			t.Errorf("%s: endings %q and %q\ntwee %q\n ink %q", picks, end, inkEnd, a, b)
		}
	}
	for _, st := range []*story.Story{twee, ink} {
		c := st.Playthrough(1, 60, 200)
		if c.Reached != 4 || c.Listed != 4 || c.Errors+c.Stuck+c.NeverOffered != 0 {
			t.Errorf("playthrough: %+v", c)
		}
	}
	e := ink.Engine.(*story.ChatEngine)
	e.Media = nil
	if got := story.Check(ink); len(got) != 0 {
		t.Errorf("check: %q", got)
	}
}

func TestInkChat(t *testing.T) {
	st := chatFile(t, "window.json")
	if st.Title != "The window" || !slices.Equal(st.Kept, []string{"met", "nights"}) {
		t.Errorf("title %q, kept %q", st.Title, st.Kept)
	}
	lines, end := chatPlay(t, st, "00", "Tom", "12")
	want := []string{"**Alice:** Who shut the window?", "> Bob did", "**Alice:** Hello, stranger.", "**Alice:** It is 1 night now.",
		"> It is Tom", "**Bob:** [note] An old cat, then.", "**Bob:** First time.", "Tom is in."}
	if end != "Cat" || !slices.Equal(lines, want) {
		t.Errorf("ending %q\n got %q\nwant %q", end, lines, want)
	}
	st.Engine.(*story.ChatEngine).Media = nil
	if got := story.Check(st); len(got) != 0 {
		t.Errorf("check: %q", got)
	}
	// Kept variables: another play starts with them, numbers as numbers.
	turn, err := st.Engine.Step(nil, story.EngineStart, story.Vars{"met": "yes", "nights": 2.0, "name": "no"})
	if err != nil || len(turn.Choices) != 3 || turn.Vars["nights"] != 2.0 {
		t.Fatalf("%+v, %v", turn.Result, err)
	}
	turn, err = st.Engine.Step(turn.State, turn.Choices[1].Target, nil)
	if err != nil || turn.Next != story.EngineGo {
		t.Fatalf("%+v, %v", turn, err)
	}
	mark, err := st.Engine.Step(turn.State, story.EngineGo, nil)
	if err != nil || mark.Mark == nil || mark.Mark.Label != "Morning" || mark.Lines[0] != "**Alice:** You again." || mark.Lines[1] != "**Alice:** It is 2 nights now." {
		t.Fatalf("%+v, %v", mark, err)
	}
	back, err := st.Engine.Step(mark.Mark.State, mark.Mark.ID, story.Vars{"met": "", "nights": 7.0})
	if err != nil || back.Lines[0] != "**Alice:** Hello, stranger." || back.Lines[1] != "**Alice:** It is 7 nights now." {
		t.Fatalf("%+v, %v", back.Result, err)
	}
	r := st.Engine.Run(rand.New(rand.NewPCG(1, 2)), 100, nil)
	if r.Err != nil || r.End == "" {
		t.Errorf("%+v", r)
	}
}

// Random picks in ink are as ink's own runtime makes them (its output for
// this story and these choices, its seed the story's or the play's), and
// tags and character codes are shown.
func TestInkChatRandom(t *testing.T) {
	lines, end := chatPlay(t, chatFile(t, "dice.json"), "0112", "x")
	want := []string{"**Alice:** You rolled 4, **then 6**, and -2.", "**Bob:** _Hm_, 124. A <b> & a **line**, <Bob>   5 < 6 'ok'.", "**Alice:** Younger.",
		"**Alice:** green and one.", "**Bob:** Second.", "**Bob:** Ay.", "**Alice:** Nothing, 1.", "> Go on, **Alice** & Bob",
		"**Alice:** white and two.", "**Bob:** First.", "**Bob:** Bee.", "**Alice:** Tea & _cake_.", "> Again, _Bob_?", `Yes "again".`,
		"**Alice:** blue and one.", "**Bob:** Last.", "**Alice:** Toast.", "> Again, _Bob_?", `Yes "again".`,
		"**Alice:** red and two.", "**Bob:** Last.", "**Alice:** Nothing, 9.", "> Stop now & then", "Stop now & then, **Bob**.", "**Bob:** 919275682"}
	if end != "Done" || !slices.Equal(lines, want) {
		t.Errorf("ending %q\n got %q\nwant %q", end, lines, want)
	}
	c := diceChat(t)
	for seed, want := range map[uint64]string{1: "Alice: You rolled 1, **then 6**, and -1.", 2: "Alice: You rolled 2, **then 2**, and -2.", 1<<32 - 77: "Alice: You rolled 2, **then 4**, and -1."} {
		p, err := c.Open(seed, nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := diceLines(t, c, p); got[0] != "[group Dice & tea: Alice, Bob]" || got[1] != want || got[3] != "[ask age How _old_, Bob & co?]" {
			t.Errorf("seed %d: %q", seed, got)
		}
	}
}

// TestInkKeptFinite: a float past the largest, which JSON can't save, isn't
// kept.
func TestInkKeptFinite(t *testing.T) {
	p, err := ink.Load([]byte(`{"inkVersion":21,"root":[["done",null],"done",{"global decl":["ev",0.5,{"VAR=":"big"},"/ev","end",null]}],"listDefs":{}}`))
	if err != nil {
		t.Fatal(err)
	}
	play, err := (&inkChat{p: p}).Open(1, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		big  float32
		kept int
	}{{1.5, 1}, {float32(math.Inf(1)), 0}, {float32(math.NaN()), 0}} {
		if err := play.(*inkPlay).st.SetVar("big", ink.FloatVal(c.big)); err != nil {
			t.Fatal(err)
		}
		if got := play.Kept([]string{"big"}); len(got) != c.kept {
			t.Errorf("%v: kept %v", c.big, got)
		}
	}
}

// diceChat is dice.json with no SEED_RANDOM, so that its picks follow the
// play's seed.
func diceChat(t *testing.T) *inkChat {
	t.Helper()
	p, err := ink.Load([]byte(unseeded(t)))
	if err != nil {
		t.Fatal(err)
	}
	p.Hosted()
	return &inkChat{p: p}
}

func unseeded(t *testing.T) string {
	t.Helper()
	const set = ",\n{\n\"VAR=\": \"seed\"\n}"
	src := exampleFile(t, "dice.json")
	out := strings.Replace(src, "\n7"+set, "\n0"+set, 1)
	if out == src {
		t.Fatal("no seed in dice.json")
	}
	return out
}

// diceLines is p's lines to its end: its first choice, its second, then its
// third taken, p saved and read again after each line.
func diceLines(t *testing.T, c *inkChat, p story.ChatScript) (out []string) {
	t.Helper()
	for pick := 0; ; {
		line, ok, err := p.Next()
		if err != nil {
			t.Fatal(err)
		}
		if ok {
			out = append(out, line)
			b, err := p.Save()
			if err != nil {
				t.Fatal(err)
			}
			if p, err = c.Restore(b); err != nil {
				t.Fatal(err)
			}
		} else if len(p.Choices()) == 0 {
			return out
		} else if err := p.Choose(pick); err != nil {
			t.Fatal(err)
		} else {
			pick++
		}
	}
}

// Only ink exported to JSON, with its switch, is a story.
func TestInkRecognised(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"a.json":                "\ufeff{\"inkVersion\":21,\"root\":[[\"done\",null],\"done\",null],\"listDefs\":{}}",
		"notes.json":            `{"name":"x"}`,
		"index.json":            `{"format":1,"inkVersion":21}`,
		"a_en.json.fix.fr.json": `{"inkVersion":21}`,
		"list.json":             `[1]`, "empty.json": ``, "ink.txt": `{"inkVersion":21}`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := isInk(filepath.Join(dir, name)); got != (name == "a.json") {
			t.Errorf("%s: %v", name, got)
		}
	}
	vs, _ := scanFolder(dir)
	if len(vs) != 1 {
		t.Fatalf("%d stories", len(vs))
	}
	if _, err := readVariant(vs[0]); err == nil || !strings.Contains(err.Error(), "# format: chat") {
		t.Errorf("ink with no switch: %v", err)
	}
}

// Ink that goes round in circles is an error, not a server that hangs.
func TestInkLoop(t *testing.T) {
	st, err := parseInkChat([]byte(`{"inkVersion":21,"root":[["#","^format: chat","/#","^[chat Alice]","\n",{"->":"a"},null],"done",{"a":[{"->":"a"},null]}],"listDefs":{}}`), "x")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Engine.Step(nil, story.EngineStart, nil); err == nil || !strings.Contains(err.Error(), "a loop with no way out") {
		t.Errorf("%v", err)
	}
}
