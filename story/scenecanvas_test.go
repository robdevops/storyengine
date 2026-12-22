package story

import (
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/storyengine/internal/scenecanvas"
)

// scLines are the invented lines of the test games, by term.
var scLines = map[string]string{
	"hi":   "Hi, Bob.",
	"how":  "Is Bob in?",
	"ask":  "Left or right?",
	"left": "Left",
	"rite": "Right",
	"dead": "Bob fell.",
	"day":  "Good night, Bob.",
	"bye":  "Bye.",
	"yes":  "Alice has the key.",
	"no":   "Alice has no key.",
	"more": "Alice walks on.",
}

// scTr is a translator of m.
func scTr(m map[string]string) func(string) (string, bool) {
	return func(k string) (string, bool) {
		v, ok := m[k]
		return v, ok
	}
}

// at is node n of canvas c.
func at(c, n int) scenecanvas.Ref { return scenecanvas.Ref{Canvas: c, Node: n} }

// scn is a node of kind with term, leading to next, said by contact 0.
func scn(kind scenecanvas.Kind, term string, next scenecanvas.Ref) scenecanvas.Node {
	return scenecanvas.Node{Kind: kind, Term: term, Next: next, One: scenecanvas.Null, Two: scenecanvas.Null,
		Opti: scenecanvas.Null, From: 0, Item: -1}
}

// scGame is a game of one canvas of nodes, Alice its one contact.
func scGame(nodes ...scenecanvas.Node) *scenecanvas.Game {
	return &scenecanvas.Game{Canvases: []scenecanvas.Canvas{{Nodes: nodes, Next: -1}}, Contacts: []scenecanvas.Contact{{Name: "Alice"}}, Items: 3}
}

// parseSC reads g with the test lines and words w, and checks that
// every line of every passage has a <<typing>>.
func parseSC(t *testing.T, g *scenecanvas.Game, w SceneCanvasWords) *Story {
	t.Helper()
	s, err := ParseSceneCanvas(g, SceneCanvasOptions{Translate: scTr(scLines), Title: "Alice", Words: w})
	if err != nil {
		t.Fatal(err)
	}
	typed(t, s)
	return s
}

// typed checks that each line of each of s's passages has its own
// wait, with any flags set or not.
func typed(t *testing.T, s *Story) {
	t.Helper()
	for _, name := range s.Order {
		if special[name] {
			continue
		}
		for _, v := range []Vars{{}, {"o1": 1.0, "o2": 1.0, "o3": 1.0}} {
			r, err := s.Render(s.Passages[name], v, Visits{name: 1})
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			if len(r.Lines) > 0 && len(r.Waits) != len(r.Lines) {
				t.Fatalf("%s: lines %q, waits %v", name, r.Lines, r.Waits)
			}
			for i, w := range r.Waits {
				if w == nil {
					t.Errorf("%s: line %q has no <<typing>>", name, r.Lines[i])
				}
			}
		}
	}
}

// al is line as Alice says it.
func al(line string) string { return "**Alice:** " + line }

// ms is secs to the millisecond.
func ms(secs float64) time.Duration { return time.Duration(math.Round(secs*1000)) * time.Millisecond }

// typedSpans are the spans of a line the contact types, after idle.
func typedSpans(idle float64, text string) []Span {
	return []Span{{D: ms(idle)}, {D: ms(float64(typingTime(text, 0)) - typingShown), Typing: true}}
}

// TestSceneCanvasTypingTime: the game's typing time, in float32, from
// the line's UTF-16 length, an emoji two units and a Cyrillic letter
// one, at least 0.25s and at most 4s more than the extra.
func TestSceneCanvasTypingTime(t *testing.T) {
	steps := func(l int, addi float32) float32 { // the game's sum, step by step
		p := float32(l) * typingPerChar
		p = float32(p)
		s := p + typingBase
		s = float32(s)
		return addi + s
	}
	for _, tc := range []struct {
		text string
		addi float32
		want float32
	}{
		{"", 0, 0.45},
		{"Hi, Bob.", 0, steps(8, 0)},
		{"Hi, Bob.", 0.5, steps(8, 0.5)},
		{strings.Repeat("a", 100), 0, 4},
		{strings.Repeat("a", 100), 2, 6},
		{"Hi", -1, 0.25},
		{"😀", 0, steps(2, 0)},
		{"Боб", 0, steps(3, 0)},
		{"Hi", float32(math.NaN()), steps(2, 0)},
		{"Hi", float32(math.Inf(1)), steps(2, 0)},
		// Rounded once for the product and once for the sum; one
		// rounding of both would be 0x3fc70a3d.
		{strings.Repeat("a", 17), 0, math.Float32frombits(0x3fc70a3e)},
	} {
		if got := typingTime(tc.text, tc.addi); got != tc.want {
			t.Errorf("typingTime(%q, %v) = %v (%#x), want %v (%#x)", tc.text, tc.addi, got, math.Float32bits(got), tc.want, math.Float32bits(tc.want))
		}
	}
	if typingTime("😀", 0) == typingTime("a", 0) || typingTime("Боб", 0) != typingTime("Bob", 0) {
		t.Error("an emoji isn't two units, or a Cyrillic letter one")
	}
}

// TestSceneCanvasLinear: a day's passages are named by day and node,
// the start's first line comes at once, a line the contact types comes
// its wait and typing after the one before, an ending's line its wait
// and typing with no "typing…", in brackets, said by no one; the spans
// follow the language's lines.
func TestSceneCanvasLinear(t *testing.T) {
	how := scn(scenecanvas.Text, "how", at(0, 3))
	how.Seconds = 3
	end := scn(scenecanvas.End, "bye", scenecanvas.Null)
	end.Seconds = 2
	g := scGame(scn(scenecanvas.Start, "", at(0, 1)), scn(scenecanvas.Text, "hi", at(0, 2)), how, end,
		scenecanvas.Node{Kind: scenecanvas.Content, Next: scenecanvas.Null, From: -1, Item: -1})
	s := parseSC(t, g, SceneCanvasWords{})
	if !slices.Equal(s.Order, []string{"StorySettings", "StorySpeakers", "StoryCheckpoints", "Start", "d1n2", "d1n3"}) {
		t.Fatalf("passages %q", s.Order)
	}
	if s.DefaultSpeaker != "c1" || s.Speakers["c1"] != "Alice" || s.Title != "Alice" || s.NoRewind {
		t.Errorf("speaker %q %v, title %q, no rewind %v", s.DefaultSpeaker, s.Speakers, s.Title, s.NoRewind)
	}
	r := render(t, s, "Start", Vars{})
	if !slices.Equal(r.Lines, []string{al("Hi, Bob.")}) || !reflect.DeepEqual(r.Waits, [][]Span{{}}) || r.Next != "d1n2" || r.Delay != 0 {
		t.Errorf("Start: %q %v → %q", r.Lines, r.Waits, r.Next)
	}
	r = render(t, s, "d1n2", Vars{})
	if want := [][]Span{typedSpans(3.2, "Is Bob in?")}; !reflect.DeepEqual(r.Waits, want) || r.Next != "d1n3" {
		t.Errorf("d1n2: %v, want %v → %q", r.Waits, want, r.Next)
	}
	r = render(t, s, "d1n3", Vars{})
	if want := [][]Span{{{D: ms(2 + float64(typingTime("Bye.", 0)))}}}; !slices.Equal(r.Lines, []string{"[Bye.]"}) || !reflect.DeepEqual(r.Waits, want) || !r.End || r.Speaker != "" {
		t.Errorf("d1n3: %q %v, want %v, speaker %q", r.Lines, r.Waits, want, r.Speaker)
	}
	if e := s.Endings(); !slices.Equal(e, []string{"d1n3"}) {
		t.Errorf("endings %q", e)
	}
	de := map[string]string{"hi": "Hallo, Bob.", "how": "Wie geht es dir heute?", "bye": "Tschüss."}
	sd, err := ParseSceneCanvas(g, SceneCanvasOptions{Translate: scTr(de)})
	if err != nil {
		t.Fatal(err)
	}
	if r := render(t, sd, "d1n2", Vars{}); !reflect.DeepEqual(r.Waits, [][]Span{typedSpans(3.2, de["how"])}) ||
		reflect.DeepEqual(r.Waits, [][]Span{typedSpans(3.2, "Is Bob in?")}) {
		t.Errorf("German spans %v", r.Waits)
	}
}

// TestSceneCanvasWaits: a wait under 10s is the line's own, one of 10s
// or more, or of any minutes or hours, a delay before it, a choice
// target's in a passage of its own, a delay in an <<if>> too; parts
// that aren't finite and positive are 0.
func TestSceneCanvasWaits(t *testing.T) {
	nodes := []scenecanvas.Node{
		scn(scenecanvas.Start, "", at(0, 1)),
		scn(scenecanvas.Text, "hi", at(0, 2)),
		scn(scenecanvas.Text, "how", at(0, 3)),  // 9.9s
		scn(scenecanvas.Text, "more", at(0, 4)), // 10s
		scn(scenecanvas.Text, "how", at(0, 5)),  // a minute
		scn(scenecanvas.Text, "more", at(0, 6)), // 6h
		scn(scenecanvas.Decision, "ask", scenecanvas.Null),
		scn(scenecanvas.Text, "yes", at(0, 9)), // 20s
		scn(scenecanvas.Optional, "", at(0, 9)),
		scn(scenecanvas.End, "bye", scenecanvas.Null),
	}
	nodes[2].Seconds, nodes[3].Seconds, nodes[4].Minutes, nodes[5].Hours, nodes[7].Seconds = 9.9, 10, 1, 6, 20
	nodes[6].One, nodes[6].Two, nodes[6].OptOne, nodes[6].OptTwo = at(0, 7), at(0, 8), "left", "rite"
	nodes[8].Item, nodes[8].Opti = 0, at(0, 7)
	s := parseSC(t, scGame(nodes...), SceneCanvasWords{})
	for _, tc := range []struct {
		name, next string
		delay      time.Duration
		waits      []Span
	}{
		{"Start", "d1n2", 0, []Span{}},
		{"d1n2", "d1n3", 10 * time.Second, typedSpans(10.1, "Is Bob in?")},
		{"d1n3", "d1n4", time.Minute, typedSpans(0.2, "Alice walks on.")},
		{"d1n4", "d1n5", 6 * time.Hour, typedSpans(0.2, "Is Bob in?")},
		{"d1n5", "d1n6", 0, typedSpans(0.2, "Alice walks on.")},
		{"d1n7", "d1n9", 0, typedSpans(0.2, "Alice has the key.")},
	} {
		r := render(t, s, tc.name, Vars{})
		if r.Next != tc.next || r.Delay != tc.delay || len(r.Waits) != 1 || !reflect.DeepEqual(r.Waits[0], tc.waits) {
			t.Errorf("%s: → %q after %v, waits %v; want → %q after %v, %v", tc.name, r.Next, r.Delay, r.Waits, tc.next, tc.delay, tc.waits)
		}
	}
	r := render(t, s, "d1n6", Vars{})
	if len(r.Choices) != 2 || r.Choices[0].Target != "d1n7w" || r.Choices[1].Target != "d1n8" {
		t.Fatalf("choices %+v", r.Choices)
	}
	if r := render(t, s, "d1n7w", Vars{}); len(r.Lines) != 0 || r.Delay != 20*time.Second || r.Next != "d1n7" {
		t.Errorf("d1n7w: %q → %q after %v", r.Lines, r.Next, r.Delay)
	}
	if r := render(t, s, "d1n8", Vars{"o1": 1.0}); r.Delay != 20*time.Second || r.Next != "d1n7" {
		t.Errorf("d1n8 with the key: → %q after %v", r.Next, r.Delay)
	}
	if r := render(t, s, "d1n8", Vars{}); r.Delay != 0 || r.Next != "d1n9" {
		t.Errorf("d1n8 without: → %q after %v", r.Next, r.Delay)
	}
	for _, tc := range []struct {
		h, m, s float64
		secs    float64
		long    bool
	}{
		{0, 0, 9.9, 9.9, false},
		{0, 0, 10, 10, true},
		{-1, math.NaN(), 5, 5, false},
		{math.Inf(1), 0, 3, 3, false},
		{0, 0.001, 0, 0.06, false},
		{1000, 0, 0, maxCanvasWait, true},
	} {
		n := scn(scenecanvas.Text, "hi", scenecanvas.Null)
		n.Hours, n.Minutes, n.Seconds = tc.h, tc.m, tc.s
		if secs, long := waitOf(&n); math.Abs(secs-tc.secs) > 1e-9 || long != tc.long {
			t.Errorf("waitOf(%v, %v, %v) = %v, %v", tc.h, tc.m, tc.s, secs, long)
		}
	}
}

// TestSceneCanvasChoices: a decision's prompt, then its two choices,
// both kept when they lead to the same node, their text one link
// whatever it holds, "…" for one with no text.
func TestSceneCanvasChoices(t *testing.T) {
	lines := map[string]string{"hi": "Hi, Bob.", "ask": "Which way?", "odd": "Go ]] | ^ <<now>> [[", "bye": "Bye."}
	ask := scn(scenecanvas.Decision, "ask", scenecanvas.Null)
	ask.One, ask.Two, ask.OptOne, ask.OptTwo = at(0, 3), at(0, 3), "odd", "gone"
	g := scGame(scn(scenecanvas.Start, "", at(0, 1)), scn(scenecanvas.Text, "hi", at(0, 2)), ask, scn(scenecanvas.End, "bye", scenecanvas.Null))
	s, err := ParseSceneCanvas(g, SceneCanvasOptions{Translate: scTr(lines)})
	if err != nil {
		t.Fatal(err)
	}
	typed(t, s)
	r := render(t, s, "d1n2", Vars{})
	if !slices.Equal(r.Lines, []string{al("Which way?")}) || len(r.Choices) != 2 {
		t.Fatalf("d1n2: %q %+v", r.Lines, r.Choices)
	}
	if c := r.Choices; c[0].Text != "Go ] ] | ˆ < <now> > [ [" || c[0].Target != "d1n3" || c[1].Text != "…" || c[1].Target != "d1n3" {
		t.Errorf("choices %+v", c)
	}
	if !slices.Equal(s.Skipped, []string{"skipped: 1 choices whose term isn't in the language"}) {
		t.Errorf("skipped %q", s.Skipped)
	}
}

// TestSceneCanvasFlags: an item obtained is a variable set, one tested
// is an <<if>>, false until set; a null item sets nothing and tests as
// not held.
func TestSceneCanvasFlags(t *testing.T) {
	nodes := []scenecanvas.Node{
		scn(scenecanvas.Start, "", at(0, 1)),
		scn(scenecanvas.Text, "hi", at(0, 2)),
		scn(scenecanvas.Optional, "", at(0, 3)), // item 2, not yet set
		scn(scenecanvas.Text, "no", at(0, 4)),
		scn(scenecanvas.Obtain, "", at(0, 5)), // item 2
		scn(scenecanvas.Obtain, "", at(0, 6)), // no item
		scn(scenecanvas.Optional, "", at(0, 7)),
		scn(scenecanvas.Text, "more", at(0, 9)),
		scn(scenecanvas.Text, "yes", at(0, 10)),
		scn(scenecanvas.Optional, "", at(0, 10)), // no item
		scn(scenecanvas.End, "bye", scenecanvas.Null),
	}
	nodes[2].Item, nodes[2].Opti = 1, at(0, 8)
	nodes[4].Item = 1
	nodes[6].Item, nodes[6].Opti = 1, at(0, 8)
	nodes[9].Opti = at(0, 8)
	s := parseSC(t, scGame(nodes...), SceneCanvasWords{})
	if b := s.Passages["d1n3"].Body; !strings.Contains(b, "<<set $o2 to true>><<if $o2>>[[d1n8]]<<else>>[[d1n7]]<<endif>>") || strings.Count(b, "<<set") != 1 {
		t.Errorf("d1n3: %q", b)
	}
	if b := s.Passages["d1n7"].Body; !strings.HasSuffix(b, "[[d1n10]]") {
		t.Errorf("d1n7 with a null item: %q", b)
	}
	v := Vars{}
	lines, end := gwalk(t, s, v)
	if want := []string{al("Hi, Bob."), al("Alice has no key."), al("Alice has the key."), "[Bye.]"}; !slices.Equal(lines, want) || end != "d1n10" || v["o2"] != true && v["o2"] != 1.0 {
		t.Errorf("lines %q at %q, vars %v", lines, end, v)
	}
}

// TestSceneCanvasDeath: a death's line comes its wait and typing after
// the one before, with no "typing…", and links to the retry of its
// leadTo, which comes after its typing alone; flags set before the death
// stay set, and a decision is asked again.
func TestSceneCanvasDeath(t *testing.T) {
	nodes := []scenecanvas.Node{
		scn(scenecanvas.Start, "", at(0, 1)),
		scn(scenecanvas.Text, "hi", at(0, 2)),
		scn(scenecanvas.Decision, "ask", scenecanvas.Null),
		scn(scenecanvas.Obtain, "", at(0, 4)),
		scn(scenecanvas.Death, "dead", at(0, 2)),
		scn(scenecanvas.End, "bye", scenecanvas.Null),
	}
	nodes[2].Seconds = 5
	nodes[2].One, nodes[2].Two, nodes[2].OptOne, nodes[2].OptTwo = at(0, 3), at(0, 5), "left", "rite"
	nodes[3].Item = 0
	nodes[4].Seconds = 4
	s := parseSC(t, scGame(nodes...), SceneCanvasWords{})
	if r := render(t, s, "d1n2", Vars{}); !reflect.DeepEqual(r.Waits, [][]Span{typedSpans(5.2, "Left or right?")}) {
		t.Errorf("d1n2 %v", r.Waits)
	}
	r := render(t, s, "d1n4", Vars{})
	if want := [][]Span{{{D: ms(4 + float64(typingTime("Bob fell.", 0)))}}}; !slices.Equal(r.Lines, []string{al("Bob fell.")}) || !reflect.DeepEqual(r.Waits, want) || r.Next != "d1n2r" {
		t.Errorf("d1n4: %q %v → %q", r.Lines, r.Waits, r.Next)
	}
	r = render(t, s, "d1n2r", Vars{})
	if !slices.Equal(r.Lines, []string{al("Left or right?")}) || !reflect.DeepEqual(r.Waits, [][]Span{typedSpans(0.2, "Left or right?")}) || len(r.Choices) != 2 || r.Choices[0].Target != "d1n3" {
		t.Errorf("d1n2r: %q %v %+v", r.Lines, r.Waits, r.Choices)
	}
	v := Vars{}
	lines, end := gwalk(t, s, v, 0)
	if !slices.Equal(lines, []string{al("Hi, Bob."), al("Left or right?"), al("Bob fell."), al("Left or right?")}) || end != "d1n2r" || v["o1"] == nil {
		t.Errorf("lines %q at %q, vars %v", lines, end, v)
	}
}

// chapters is a game of four days, each a line and then the next day,
// the last day a choice of two endings, its chapter leading back to the
// first, which no node uses; day 2 obtains item 2 and day 1 item 1.
func chapters() *scenecanvas.Game {
	g := &scenecanvas.Game{Contacts: []scenecanvas.Contact{{Name: "Alice"}}, Items: 2}
	for d := range 3 {
		day := scn(scenecanvas.NextChapter, "day", scenecanvas.Null)
		day.Seconds = 2
		get := scn(scenecanvas.Obtain, "", at(d, 3))
		get.Item = d
		g.Canvases = append(g.Canvases, scenecanvas.Canvas{Next: d + 1, Nodes: []scenecanvas.Node{
			scn(scenecanvas.Start, "", at(d, 1)), scn(scenecanvas.Text, "hi", at(d, 2)), get, day}})
	}
	g.Canvases[2].Nodes[2].Item = -1
	ask := scn(scenecanvas.Decision, "ask", scenecanvas.Null)
	ask.One, ask.Two, ask.OptOne, ask.OptTwo = at(3, 3), at(3, 4), "left", "rite"
	g.Canvases = append(g.Canvases, scenecanvas.Canvas{Next: 0, Nodes: []scenecanvas.Node{
		scn(scenecanvas.Start, "", at(3, 1)), scn(scenecanvas.Text, "more", at(3, 2)), ask,
		scn(scenecanvas.End, "bye", scenecanvas.Null), scn(scenecanvas.End, "no", scenecanvas.Null)}})
	return g
}

// TestSceneCanvasChapters: a day's end is its line, with no "typing…",
// then the next day's start, whose first line comes at once; each day
// is a checkpoint, "Day 1" to "Day 4"; the two endings are the story's,
// the last day's link back to the first adding nothing.
func TestSceneCanvasChapters(t *testing.T) {
	s := parseSC(t, chapters(), SceneCanvasWords{})
	var labels, targets []string
	for _, c := range s.Checkpoints {
		labels, targets = append(labels, c.Text), append(targets, c.Target)
	}
	if !slices.Equal(labels, []string{"Day 1", "Day 2", "Day 3", "Day 4"}) || !slices.Equal(targets, []string{"Start", "d2", "d3", "d4"}) {
		t.Errorf("checkpoints %q %q", labels, targets)
	}
	r := render(t, s, "d1n3", Vars{})
	if want := [][]Span{{{D: ms(2 + float64(typingTime("Good night, Bob.", 0)))}}}; !slices.Equal(r.Lines, []string{al("Good night, Bob.")}) || !reflect.DeepEqual(r.Waits, want) || r.Next != "d2" {
		t.Errorf("d1n3: %q %v → %q", r.Lines, r.Waits, r.Next)
	}
	if r := render(t, s, "d2", Vars{}); !reflect.DeepEqual(r.Waits, [][]Span{{}}) || r.Next != "d2n3" {
		t.Errorf("d2: %v → %q", r.Waits, r.Next)
	}
	if b := s.Passages["d2"].Body; !strings.Contains(b, "<<set $o2 to true>>[[d2n3]]") {
		t.Errorf("d2: %q", b)
	}
	if e := s.Endings(); !slices.Equal(e, []string{"d4n3", "d4n4"}) {
		t.Errorf("endings %q", e)
	}
	if p := Check(s); len(p) != 0 {
		t.Errorf("check: %q", p)
	}
}

// TestSceneCanvasWords: the game's words are StoryBusy and StoryWaiting,
// in brackets, as written but for tags, and the word before a day's
// number; with none, there are none, and the days are "Day N".
func TestSceneCanvasWords(t *testing.T) {
	s := parseSC(t, chapters(), SceneCanvasWords{Busy: "Alice went to see Bob", Waiting: "[Bob still waits]", Day: "Round"})
	if b := render(t, s, "StoryBusy", Vars{}); !slices.Equal(b.Lines, []string{"[Alice went to see Bob]"}) {
		t.Errorf("StoryBusy %q", b.Lines)
	}
	if w := render(t, s, "StoryWaiting", Vars{}); !slices.Equal(w.Lines, []string{"[Bob still waits]"}) {
		t.Errorf("StoryWaiting %q", w.Lines)
	}
	if c := s.Checkpoints; len(c) != 4 || c[0].Text != "Round 1" || c[3].Text != "Round 4" || c[3].Target != "d4" {
		t.Errorf("checkpoints %+v", c)
	}
	s = parseSC(t, chapters(), SceneCanvasWords{Busy: "Alice [hid] $5 | <b>now</b>", Waiting: " \n ", Day: "R|o$[n"})
	if b := render(t, s, "StoryBusy", Vars{}); !slices.Equal(b.Lines, []string{"[Alice [hid] $5 | now]"}) {
		t.Errorf("StoryBusy %q", b.Lines)
	}
	if s.Wait != nil || s.Checkpoints[1].Text != "R|o$[n 2" {
		t.Errorf("waiting %v, checkpoints %+v", s.Wait, s.Checkpoints)
	}
	s = parseSC(t, chapters(), SceneCanvasWords{})
	if s.Busy != nil || s.Wait != nil || s.Checkpoints[1].Text != "Day 2" || s.BusyAlways || s.BusyOwn {
		t.Errorf("no words: busy %v, waiting %v, checkpoints %+v", s.Busy, s.Wait, s.Checkpoints)
	}
	if strings.Contains(s.Passages["StorySettings"].Body, "busy") {
		t.Errorf("settings %q", s.Passages["StorySettings"].Body)
	}
}

// TestSceneCanvasPassThrough: statistics, contact panels and nodes of
// classes not known go on to their leadTo, and are counted, with the
// reader's own notes.
func TestSceneCanvasPassThrough(t *testing.T) {
	g := scGame(scn(scenecanvas.Start, "", at(0, 1)), scn(scenecanvas.StatAdd, "", at(0, 2)), scn(scenecanvas.AddContact, "", at(0, 3)),
		scn(scenecanvas.Text, "hi", at(0, 4)), scn(scenecanvas.SwitchContact, "", at(0, 5)), scn(scenecanvas.StatCalc, "", at(0, 6)),
		scn(scenecanvas.Other, "", at(0, 7)), scn(scenecanvas.End, "bye", scenecanvas.Null))
	g.Canvases[0].Nodes[6].Class = "HelperNode"
	g.Notes = map[string]int{"canvases off the chapter chain": 1}
	s := parseSC(t, g, SceneCanvasWords{})
	lines, end := gwalk(t, s, Vars{})
	if !slices.Equal(lines, []string{al("Hi, Bob."), "[Bye.]"}) || end != "d1n7" {
		t.Errorf("lines %q at %q", lines, end)
	}
	want := []string{"left out: 1 canvases off the chapter chain", "left out: 2 contact panels, passed through",
		"left out: 1 nodes of a class not known, passed through", "left out: 2 statistics nodes, passed through"}
	if !slices.Equal(s.Notes, want) {
		t.Errorf("notes %q", s.Notes)
	}
}

// TestSceneCanvasLeftOut: a window the reader left out, of kind Other
// with no class, is no node: a link to it is null and counted, and it is
// not counted as a node of a class not known.
func TestSceneCanvasLeftOut(t *testing.T) {
	g := scGame(scn(scenecanvas.Start, "", at(0, 1)), scn(scenecanvas.Text, "hi", at(0, 2)), scn(scenecanvas.Other, "", at(0, 3)),
		scn(scenecanvas.End, "bye", scenecanvas.Null))
	g.Notes = map[string]int{"windows that are null or no script object": 1}
	s := parseSC(t, g, SceneCanvasWords{})
	if lines, end := gwalk(t, s, Vars{}); !slices.Equal(lines, []string{al("Hi, Bob.")}) || end != "Start" {
		t.Errorf("lines %q at %q", lines, end)
	}
	if want := []string{"skipped: 1 links to a node the reader left out", "skipped: 1 nodes that lead nowhere"}; !slices.Equal(s.Skipped, want) {
		t.Errorf("skipped %q", s.Skipped)
	}
	if want := []string{"left out: 1 windows that are null or no script object"}; !slices.Equal(s.Notes, want) {
		t.Errorf("notes %q", s.Notes)
	}
}

// TestSceneCanvasSpeakers: with more than one contact speaking, each
// line is in its speaker's tag and none is the default.
func TestSceneCanvasSpeakers(t *testing.T) {
	bob := scn(scenecanvas.Text, "how", at(0, 3))
	bob.From = 1
	g := scGame(scn(scenecanvas.Start, "", at(0, 1)), scn(scenecanvas.Text, "hi", at(0, 2)), bob, scn(scenecanvas.End, "bye", scenecanvas.Null))
	g.Contacts = append(g.Contacts, scenecanvas.Contact{Name: "Bob\nSmith"}, scenecanvas.Contact{Name: "Carol"})
	s := parseSC(t, g, SceneCanvasWords{})
	if s.DefaultSpeaker != "" || !reflect.DeepEqual(s.Speakers, map[string]string{"c1": "Alice", "c2": "Bob Smith"}) {
		t.Errorf("speaker %q, speakers %v", s.DefaultSpeaker, s.Speakers)
	}
	if r := render(t, s, "d1n2", Vars{}); r.Speaker != "c2" || !slices.Equal(r.Lines, []string{"**Bob Smith:** Is Bob in?"}) {
		t.Errorf("d1n2: %q by %q", r.Lines, r.Speaker)
	}
}

// TestSceneCanvasRobust: a line whose term is missing is left out, its
// node still going on; links to no node, content or out of range are
// null and counted; logic nodes leading round to themselves are cut;
// a long chain of logic nodes is split into passages, and plays through.
func TestSceneCanvasRobust(t *testing.T) {
	nodes := []scenecanvas.Node{
		scn(scenecanvas.Start, "", at(0, 1)),
		scn(scenecanvas.Text, "gone", at(0, 2)),
		scn(scenecanvas.Text, "hi", at(0, 3)),
		scn(scenecanvas.Optional, "", at(0, 4)),
		scn(scenecanvas.Obtain, "", at(0, 3)), // back round to 3
		{Kind: scenecanvas.Content, From: -1, Item: -1},
		scn(scenecanvas.Text, "how", at(5, 0)),
		scn(scenecanvas.Text, "how", at(0, 5)),
	}
	nodes[3].Item, nodes[3].Opti = 0, at(0, 6)
	nodes[4].Item = 7
	nodes[2].From = 9
	s := parseSC(t, scGame(nodes...), SceneCanvasWords{})
	if r := render(t, s, "Start", Vars{}); len(r.Lines) != 0 || r.Next != "d1n2" {
		t.Errorf("Start: %q → %q", r.Lines, r.Next)
	}
	want := []string{"skipped: 1 items not in the list", "skipped: 1 lines whose term isn't in the language",
		"skipped: 1 links to a content node", "skipped: 1 links to no node", "skipped: 1 logic nodes that lead round to themselves",
		"skipped: 2 nodes that lead nowhere", "skipped: 1 speakers not among the contacts"}
	if !slices.Equal(s.Skipped, want) {
		t.Errorf("skipped %q", s.Skipped)
	}
	// A chain of 600 logic nodes: past 64 in a row, the rest go on in
	// passages of their own.
	chain := []scenecanvas.Node{scn(scenecanvas.Start, "", at(0, 1)), scn(scenecanvas.Text, "hi", at(0, 2))}
	for i := range 600 {
		chain = append(chain, scn(scenecanvas.StatAdd, "", at(0, i+3)))
	}
	chain = append(chain, scn(scenecanvas.End, "bye", scenecanvas.Null))
	s = parseSC(t, scGame(chain...), SceneCanvasWords{})
	if len(s.Order) < 10 || len(s.Order) > 20 {
		t.Errorf("%d passages", len(s.Order))
	}
	if lines, end := gwalk(t, s, Vars{}); !slices.Equal(lines, []string{al("Hi, Bob."), "[Bye.]"}) || end != "d1n602" {
		t.Errorf("lines %q at %q", lines, end)
	}
}

// TestSceneCanvasBad: a game with no canvases, or none starting its
// first, is no story.
func TestSceneCanvasBad(t *testing.T) {
	for _, g := range []*scenecanvas.Game{nil, {}, scGame(scn(scenecanvas.Text, "hi", scenecanvas.Null))} {
		if _, err := ParseSceneCanvas(g, SceneCanvasOptions{}); err == nil {
			t.Errorf("%+v read", g)
		}
	}
}

// FuzzParseSceneCanvas: any small graph reads, and is checked, without
// a panic, as long as its first canvas starts.
func FuzzParseSceneCanvas(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 200, 17, 33})
	f.Add([]byte{0, 1, 1, 1, 2, 7, 7, 3, 3, 3, 9, 4})
	f.Fuzz(func(t *testing.T, b []byte) {
		at := 0
		next := func() int {
			if at >= len(b) {
				return 0
			}
			at++
			return int(b[at-1])
		}
		ref := func(canvases int) scenecanvas.Ref {
			v := next()
			if v%7 == 0 {
				return scenecanvas.Null
			}
			return scenecanvas.Ref{Canvas: v % (canvases + 1), Node: next()%14 - 1}
		}
		canvases := 1 + next()%3
		g := &scenecanvas.Game{Contacts: []scenecanvas.Contact{{Name: "Alice"}, {Name: "Bob"}}, Items: next() % 3}
		terms := slices.Sorted(func(yield func(string) bool) {
			for k := range scLines {
				if !yield(k) {
					return
				}
			}
		})
		for range canvases {
			var cv scenecanvas.Canvas
			cv.Next = next()%(canvases+1) - 1
			for range next() % 12 {
				n := scenecanvas.Node{Kind: scenecanvas.Kind(next() % 14), Next: ref(canvases), One: ref(canvases), Two: ref(canvases),
					Opti: ref(canvases), Item: next()%5 - 2, From: next()%4 - 1, Term: terms[next()%len(terms)],
					OptOne: terms[next()%len(terms)], OptTwo: "", Seconds: float64(next()) / 4, Minutes: float64(next() % 3)}
				cv.Nodes = append(cv.Nodes, n)
			}
			g.Canvases = append(g.Canvases, cv)
		}
		s, err := ParseSceneCanvas(g, SceneCanvasOptions{Translate: scTr(scLines)})
		starts := slices.ContainsFunc(g.Canvases[0].Nodes, func(n scenecanvas.Node) bool { return n.Kind == scenecanvas.Start })
		if err != nil {
			if starts {
				t.Fatalf("a game that starts: %v", err)
			}
			return
		}
		CheckEach(s)
		typed(t, s)
	})
}
