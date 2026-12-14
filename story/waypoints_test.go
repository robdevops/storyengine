package story

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// en is a waypoint entry, as the tests write them.
type en = map[string]any

func text(s string) en     { return en{"type": "text", "js": strconv.Quote(s) + ";"} }
func rawText(js string) en { return en{"type": "text", "js": js} }
func dialog(id string) en  { return en{"type": "dialog", "js": strconv.Quote(id)} }
func choose(cat string) en { return en{"type": "choice", "js": strconv.Quote(cat)} }
func jump(w string) en     { return en{"type": "waypoint", "js": strconv.Quote(w)} }
func wait(ms int) en       { return en{"type": "delay", "js": strconv.Itoa(ms)} }
func when(js string) en    { return en{"type": "if_block", "js": js} }
func orWhen(js string) en  { return en{"type": "else_if_block", "js": js} }
func void(js string) en    { return en{"type": "void", "js": js} }

var (
	otherwise = en{"type": "else_block"}
	endif     = en{"type": "endif_block"}
	theEnd    = en{"type": "game_over", "js": ""}
)

// wps is a waypoints file: names and entries, in order.
type wps []struct {
	name string
	es   []en
}

func (w wps) json() string {
	var b strings.Builder
	b.WriteByte('{')
	for i, p := range w {
		if i > 0 {
			b.WriteByte(',')
		}
		k, _ := json.Marshal(p.name)
		v, _ := json.Marshal(p.es)
		b.Write(k)
		b.WriteByte(':')
		b.Write(v)
	}
	b.WriteByte('}')
	return b.String()
}

func wp(name string, es ...en) struct {
	name string
	es   []en
} {
	return struct {
		name string
		es   []en
	}{name, es}
}

// cats is a categories file: each category's two choices, as title and
// waypoint pairs.
func cats(cs map[string][]string) string {
	var out []map[string]any
	for _, id := range slices.Sorted(maps.Keys(cs)) {
		var acts []map[string]any
		for i := 0; i+1 < len(cs[id]); i += 2 {
			t := cs[id][i]
			acts = append(acts, map[string]any{"identifier": cs[id][i+1], "title": t, "short": t, "full": t, "destructive": false})
		}
		out = append(out, map[string]any{"identifier": id, "actions": acts})
	}
	b, _ := json.Marshal(out)
	return string(b)
}

func parseWP(t *testing.T, w wps, c string, adds ...string) *Story {
	t.Helper()
	var as []io.Reader
	for _, a := range adds {
		as = append(as, strings.NewReader(a))
	}
	s, err := ParseWaypoints(strings.NewReader(w.json()), strings.NewReader(c), "Alice and Bob", as...)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// walk plays s from Start as the engine does, picking picks in turn, with
// vars: its lines, "~" and each delay, "?" and each question's choices,
// and "END".
func walk(t *testing.T, s *Story, vars Vars, picks ...int) []string {
	t.Helper()
	var out []string
	seen := Visits{}
	name := s.Start
	for range 100 {
		seen[name]++
		r, err := s.Render(s.Passages[name], vars, seen)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		out = append(out, r.Lines...)
		switch {
		case len(r.Choices) > 0:
			var ts []string
			for _, c := range r.Choices {
				ts = append(ts, c.Text)
			}
			out = append(out, "? "+strings.Join(ts, " / "))
			if len(picks) == 0 {
				return out
			}
			name, picks = r.Choices[picks[0]-1].Target, picks[1:]
		case r.Delay > 0:
			out = append(out, "~"+r.Delay.String())
			name = r.Next
		case r.Next != "":
			name = r.Next
		default:
			return append(out, "END")
		}
		if s.Passages[name] == nil {
			t.Fatalf("no passage %q", name)
		}
	}
	t.Fatal("no end")
	return nil
}

func same(t *testing.T, what string, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s:\n got %q\nwant %q", what, got, want)
	}
}

// Each kind of entry: text in JavaScript, speakers, assignments, a choice
// from its category, personal data skipped, and a line that would show
// it left out, types left out, game_over.
func TestWaypointsEntries(t *testing.T) {
	w := wps{
		wp("Start",
			dialog("alice"),
			text("Hi, it's Alice."),
			rawText(`"She said \"run\".\nNow!";`),
			rawText(`"It\u2019s \\o/ \'ok\'";`),
			text("I <i>really</i> mean it."),
			en{"type": "music_start", "js": `"tune"`},
			dialog("system"),
			text("[Alice joined]"),
			text("Bob is <i>here</i>."),
			dialog("bob"),
			text("Hello."),
			dialog("alice"),
			void(`gameData.story.met = true; gameData.story.count = 1;gameData.story.count ++; gameData.story.mood = "calm";`),
			choose("door")),
		wp("Left",
			rawText(`"Count is " + gameData.story.count + ".";`),
			when("gameData.story.count >= 2"), text("Two."), endif,
			en{"type": "placement", "js": `"x"`},
			en{"type": "text_input", "js_set": `"a"`, "js_unset": `"b"`, "waypoint": "Right", "target": "gameData.story.answer"},
		),
		wp("Right", rawText(`"Hi, " + gameData.story.answer + "!";`), text("The end."), theEnd),
	}
	s := parseWP(t, w, cats(map[string][]string{"door": {"Go left", "Left", "Go <i>right</i>", "Right"}}))
	same(t, "left", walk(t, s, Vars{}, 1), []string{
		"Hi, it's Alice.", `She said "run".`, "Now!", "It’s \\o/ 'ok'", "I _really_ mean it.",
		"[Alice joined]", "_Bob is here._", "**Bob:** Hello.", "? Go left / Go right",
		"Count is 2.", "Two.", "The end.", "END"})
	vars := Vars{}
	walk(t, s, vars)
	if vars["met"] != 1.0 || vars["count"] != 2.0 || vars["mood"] != "calm" {
		t.Errorf("vars %v", vars)
	}
	if p := Check(s); len(p) > 0 {
		t.Errorf("check: %q", p)
	}
	same(t, "notes", s.Notes, []string{
		"left out: 1 lines showing personal data", "left out: 1 music_start entries", "left out: 1 placement entries",
		"left out: 1 requests for personal data, played as declined"})
	same(t, "endings", s.Endings(), []string{"Right"})
}

// A delay mid-passage plays the rest after it: at the top, in a branch
// with what follows the branch, and just before an endif; a delay then a
// waypoint is a timed jump. visited() counts the waypoint's visits.
func TestWaypointsDelays(t *testing.T) {
	w := wps{
		wp("Start",
			text("One."), wait(30000), text("Two."),
			when("gameData.story.flag == true"),
			text("Flag on."), wait(60000), text("After the wait."),
			otherwise,
			text("Flag off."),
			endif,
			text("Both."), wait(15000), jump("Loop")),
		wp("Loop",
			when("engine.visited() > 1"),
			text("Back again, Bob."), jump("End"),
			otherwise,
			text("First time, Bob."), wait(20000),
			endif,
			jump("Loop")),
		wp("End", text("Bye.")),
	}
	s := parseWP(t, w, "[]")
	same(t, "flag off", walk(t, s, Vars{}), []string{
		"One.", "~30s", "Two.", "Flag off.", "Both.", "~15s",
		"First time, Bob.", "~20s", "Back again, Bob.", "Bye.", "END"})
	same(t, "flag on", walk(t, s, Vars{"flag": 1.0}), []string{
		"One.", "~30s", "Two.", "Flag on.", "~1m0s", "After the wait.", "Both.", "~15s",
		"First time, Bob.", "~20s", "Back again, Bob.", "Bye.", "END"})
	if !strings.Contains(s.Passages["Start"].Body, "[[delay 15s|Loop]]") && !slices.ContainsFunc(s.Order, func(n string) bool {
		return strings.Contains(s.Passages[n].Body, "[[delay 15s|Loop]]")
	}) {
		t.Error("no timed jump")
	}
	if p := Check(s); len(p) != 1 || !strings.HasPrefix(p[0], "$flag is read") {
		t.Errorf("check: %q", p)
	}
}

// A delay in a nested branch carries on with the rest of every level.
func TestWaypointsNestedDelay(t *testing.T) {
	w := wps{
		wp("Start",
			when("gameData.story.a"),
			text("A."),
			when("gameData.story.b"), text("B."), wait(16000), text("B after."), endif,
			text("A after."),
			endif,
			text("Done.")),
	}
	s := parseWP(t, w, "[]")
	same(t, "none", walk(t, s, Vars{}), []string{"Done.", "END"})
	same(t, "a", walk(t, s, Vars{"a": 1.0}), []string{"A.", "A after.", "Done.", "END"})
	same(t, "a and b", walk(t, s, Vars{"a": 1.0, "b": 1.0}), []string{"A.", "B.", "~16s", "B after.", "A after.", "Done.", "END"})
}

// The conditions the format writes.
func TestWaypointsConditions(t *testing.T) {
	w := wps{
		wp("Start",
			when(`gameData.story.mood == "calm"`), text("Calm."),
			orWhen("gameData.story.mood"), text("Some mood."),
			otherwise, text("No mood."), endif,
			when("true"), text("Always."), endif,
			when("gameData.story.n >= 20"), text("Twenty."), endif,
			when("!gameData.story.met && gameData.story.n < 5"), text("New."), endif,
			when("engine.unknown()"), text("Never."), endif),
	}
	s := parseWP(t, w, "[]")
	same(t, "unset", walk(t, s, Vars{}), []string{"No mood.", "Always.", "New.", "END"})
	same(t, "calm", walk(t, s, Vars{"mood": "calm", "n": 20.0}), []string{"Calm.", "Always.", "Twenty.", "END"})
	same(t, "other", walk(t, s, Vars{"mood": "glum", "met": 1.0}), []string{"Some mood.", "Always.", "END"})
	same(t, "skipped", s.Skipped, []string{"skipped: 1 conditions it can't read, taken as false"})
	if p := Check(s); p[0] != s.Skipped[0] {
		t.Errorf("check: %q", p)
	}
}

// The main speaker is plain, "system" in italics, others after their
// name, from StorySpeakers if it names them; a speaker carried in from
// more than one waypoint is picked as the line plays.
func TestWaypointsSpeakers(t *testing.T) {
	w := wps{
		wp("Start", dialog("bob"), text("Bob here."), choose("who")),
		wp("A", dialog("alice"), text("Alice here."), text("Alice again."), jump("Join")),
		wp("B", jump("Join")),
		wp("Join", text("Who speaks?"), dialog("system"), text("[Bob left]"), text("Quiet.")),
	}
	c := cats(map[string][]string{"who": {"Alice", "A", "Bob", "B"}})
	s := parseWP(t, w, c)
	same(t, "alice", walk(t, s, Vars{}, 1), []string{"**Bob:** Bob here.", "? Alice / Bob", "Alice here.", "Alice again.", "Who speaks?", "[Bob left]", "_Quiet._", "END"})
	same(t, "bob", walk(t, s, Vars{}, 2), []string{"**Bob:** Bob here.", "? Alice / Bob", "**Bob:** Who speaks?", "[Bob left]", "_Quiet._", "END"})
	named := parseWP(t, w, c, ":: StorySpeakers\nbob: Robert\n")
	same(t, "named", walk(t, named, Vars{}, 2), []string{"**Robert:** Bob here.", "? Alice / Bob", "**Robert:** Who speaks?", "[Bob left]", "_Quiet._", "END"})
	if p := Check(named); len(p) > 0 {
		t.Errorf("check: %q", p)
	}
}

// Text Twee would read, waypoint names it couldn't, and a choice's text
// that would end its link are kept as written; control characters, which
// could end a line or its verbatim text, are left out.
func TestWaypointsEscapes(t *testing.T) {
	w := wps{
		wp("Start",
			text(`[[Not a link]] costs $money <<now>> and """quotes""" | <b>bold</b>`),
			text(":: not a passage"),
			rawText(`"::Bob \u0000end\u0000 \u0002in\u0003 \u0003[[x]]";`),
			choose("odd")),
		wp("Bob's [den]|x", text("Den.")),
		wp("StoryTitle", text("Title.")),
	}
	s := parseWP(t, w, cats(map[string][]string{"odd": {"Up]] >> here", "Bob's [den]|x", "Title", "StoryTitle"}}))
	same(t, "den", walk(t, s, Vars{"money": 3.0}, 1), []string{
		`[[Not a link]] costs $money <<now>> and """quotes""" | <b>bold</b>`, ":: not a passage", "::Bob end in [[x]]",
		"? Up] ] > > here / Title", "Den.", "END"})
	same(t, "title", walk(t, s, Vars{}, 2)[4:], []string{"Title.", "END"})
	if s.Title != "Alice and Bob" {
		t.Errorf("title %q", s.Title)
	}
	if p := Check(s); len(p) > 0 {
		t.Errorf("check: %q", p)
	}
}

// game_over in a branch ends there; what can't be played is skipped and
// counted.
func TestWaypointsEndsAndSkips(t *testing.T) {
	w := wps{
		wp("Start",
			void(`gameData.story.list = ["a", "b"]; gameData.story.x = engine.unknown("a", "b"); alert("hi");`),
			en{"type": "mystery", "js": ""},
			endif,
			when("gameData.story.over"), text("Over, Alice."), theEnd,
			otherwise, jump("Next"), endif),
		wp("Next", text("Next, Bob.")),
	}
	s := parseWP(t, w, "[]")
	same(t, "on", walk(t, s, Vars{}), []string{"Next, Bob.", "END"})
	same(t, "over", walk(t, s, Vars{"over": 1.0}), []string{"Over, Alice.", "END"})
	same(t, "endings", s.Endings(), []string{"Start ~end", "Next"})
	same(t, "skipped", s.Skipped, []string{
		"skipped: 1 array assignments, as arrays aren't supported",
		"skipped: 1 assignments of an expression it can't read",
		"skipped: 1 statements it can't run",
		"skipped: 1 unbalanced if markers"})
	if p := Check(s); !slices.Equal(p[:len(s.Skipped)], s.Skipped) {
		t.Errorf("check: %q", p)
	}
	for _, bad := range []string{`{}`, `[]`, `{"Begin": []}`} {
		if _, err := ParseWaypoints(strings.NewReader(bad), strings.NewReader("[]"), "x"); err == nil {
			t.Errorf("%s: no error", bad)
		}
	}
}

// jsString reads JavaScript's escapes.
func TestJSString(t *testing.T) {
	for in, want := range map[string]string{
		`"a\"b"`: `a"b`, `'it\'s'`: "it's", `"\\"`: `\`, `"x\ny"`: "x\ny", `"\u00e9\x41"`: "éA",
		`"\ud83d\ude00"`: "😀", `"\u{1F600}"`: "😀", `"\ud83d\ud83d"`: "\ufffd\ufffd", `"\ud83d\u0041"`: "\ufffdA",
	} {
		got, rest, ok := jsString(in)
		if !ok || got != want || rest != "" {
			t.Errorf("%s: %q %q %v", in, got, rest, ok)
		}
	}
	if _, _, ok := jsString(`"open`); ok {
		t.Error("an unclosed string")
	}
}

// visited() counts the passage's visits, visited("name") another's; the
// checker reports a name that isn't a passage.
func TestVisited(t *testing.T) {
	s := parse(t, ":: Start\n<<if visited() is 1>>First.<<else>>Again.<<endif>>\n<<if visited(\"Hall\") gt 0>>Been in the hall.<<endif>>\n[[Hall]]\n:: Hall\n<<if visited() lt 2>>[[Start]]<<else>>[[Out]]<<endif>>\n:: Out\nBye, Alice.\n")
	r, err := s.Render(s.Passages["Start"], Vars{}, Visits{"Start": 1})
	if err != nil || !slices.Equal(r.Lines, []string{"First."}) {
		t.Errorf("first %q %v", r.Lines, err)
	}
	r, _ = s.Render(s.Passages["Start"], Vars{}, Visits{"Start": 2, "Hall": 1})
	if !slices.Equal(r.Lines, []string{"Again.", "Been in the hall."}) {
		t.Errorf("again %q", r.Lines)
	}
	if p := Check(s); len(p) > 0 {
		t.Errorf("check: %q", p)
	}
	if p := strings.Join(Check(parse(t, ":: Start\n<<if visited(\"Nowhere\")>>x<<endif>>\n")), "\n"); !strings.Contains(p, `visited("Nowhere"), which isn't a passage`) {
		t.Errorf("check: %s", p)
	}
	for _, bad := range []string{"visited", "visited(", "visited(1)"} {
		if _, err := ParseCond(bad); err == nil {
			t.Errorf("%s: no error", bad)
		}
	}
}

// Text between verbatimMarks is shown as written; a Twee story's """ is
// text, as before.
func TestVerbatim(t *testing.T) {
	s := parse(t, ":: Start\n<<set $v = 1>>Say \x02[[no link]] $v <<no>>\x03 and \"\"\"$v\"\"\".\n")
	if r := render(t, s, "Start", Vars{}); fmt.Sprint(r.Lines) != `[Say [[no link]] $v <<no>> and """1""".]` || !r.End {
		t.Errorf("render %q", r.Lines)
	}
}

// The main speaker speaks the most lines as the story plays: a
// line after a branch with a dialog in it may be either speaker's.
func TestWaypointsMainSpeaker(t *testing.T) {
	w := wps{
		wp("Start", dialog("alice"), text("Alice, one."), text("Alice, two."),
			when("gameData.story.f"), dialog("bob"), text("Bob, one."), wait(20000), text("Bob, two."), endif,
			text("Who speaks?"), dialog("system"), text("[<i>Static</i>]")),
	}
	s := parseWP(t, w, "[]")
	same(t, "alice", walk(t, s, Vars{}), []string{"Alice, one.", "Alice, two.", "Who speaks?", "[Static]", "END"})
	same(t, "bob", walk(t, s, Vars{"f": 1.0}), []string{
		"Alice, one.", "Alice, two.", "**Bob:** Bob, one.", "~20s", "**Bob:** Bob, two.", "**Bob:** Who speaks?", "[Static]", "END"})
}

// engine.either picks one of its values at random, so every branch it
// leads to is played.
func TestWaypointsEither(t *testing.T) {
	w := wps{
		wp("Start",
			void(`gameData.story.pet = engine.either("cat", "dog", 'fish');`),
			when(`gameData.story.pet == "cat"`), text("Alice has a cat."),
			orWhen(`gameData.story.pet == "dog"`), text("Alice has a dog."),
			otherwise, text("Alice has a fish."), endif),
	}
	s := parseWP(t, w, "[]")
	same(t, "skipped", s.Skipped, nil)
	got := map[string]bool{}
	for range 200 {
		got[walk(t, s, Vars{})[0]] = true
	}
	if len(got) != 3 {
		t.Errorf("lines played: %v", got)
	}
}

func TestEither(t *testing.T) {
	sets, err := ParseSet(`$n to either(1, 2) + 10, $m to 3`)
	if err != nil || len(sets) != 2 {
		t.Fatalf("%v, %d sets", err, len(sets))
	}
	for range 50 {
		v := Vars{}
		sets[0].Apply(v)
		if n := v["n"]; n != 11.0 && n != 12.0 {
			t.Fatalf("n = %v", n)
		}
	}
	for _, bad := range []string{`either`, `either(`, `either(1,`, `either()`, `(1, 2)`} {
		if _, err := ParseCond(bad); err == nil {
			t.Errorf("%s: no error", bad)
		}
	}
}
