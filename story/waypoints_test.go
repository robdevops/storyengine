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
		"**Alice:** Hi, it's Alice.", `She said "run".`, "Now!", "It’s \\o/ 'ok'", "I _really_ mean it.",
		"[Alice joined]", "Bob is _here_.", "**Bob:** Hello.", "? Go left / Go right",
		"**Alice:** Count is 2.", "Two.", "The end.", "END"})
	vars := Vars{}
	walk(t, s, vars)
	if vars["met"] != 1.0 || vars["count"] != 2.0 || vars["mood"] != "calm" {
		t.Errorf("vars %v", vars)
	}
	if p := Check(s); len(p) > 0 {
		t.Errorf("check: %q", p)
	}
	same(t, "notes", s.Notes, []string{
		"left out: 1 lines showing personal data", "left out: 1 music_start entries: music, not played in chat", "left out: 1 placement entries: the app's own services, not story",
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
			text("First time, Bob."), wait(20000), jump("Loop"),
			endif),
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

// A dialog names the speaker of the next text entry only: "system" in
// italics, others after their name, from StorySpeakers if it names them;
// other lines are plain. A speaker carried in from more than one
// waypoint is picked as the line plays.
func TestWaypointsSpeakers(t *testing.T) {
	w := wps{
		wp("Start", dialog("bob"), text("Bob here."), text("Plain."), choose("who")),
		wp("A", dialog("alice"), jump("Join")),
		wp("B", dialog("bob"), jump("Join")),
		wp("C", jump("Join")),
		wp("Join", text("Who speaks?"), text("Then?"), dialog("system"), text("[Bob left]"), dialog("system"), text("Quiet."), text("Done.")),
	}
	c := cats(map[string][]string{"who": {"Alice", "A", "Bob", "B", "No one", "C"}})
	s := parseWP(t, w, c)
	tail := []string{"Then?", "[Bob left]", "_Quiet._", "Done.", "END"}
	same(t, "alice", walk(t, s, Vars{}, 1), slices.Concat([]string{"**Bob:** Bob here.", "Plain.", "? Alice / Bob / No one", "**Alice:** Who speaks?"}, tail))
	same(t, "bob", walk(t, s, Vars{}, 2), slices.Concat([]string{"**Bob:** Bob here.", "Plain.", "? Alice / Bob / No one", "**Bob:** Who speaks?"}, tail))
	same(t, "no one", walk(t, s, Vars{}, 3), slices.Concat([]string{"**Bob:** Bob here.", "Plain.", "? Alice / Bob / No one", "Who speaks?"}, tail))
	named := parseWP(t, w, c, ":: StorySpeakers\nbob: Robert\n")
	same(t, "named", walk(t, named, Vars{}, 2), slices.Concat([]string{"**Robert:** Bob here.", "Plain.", "? Alice / Bob / No one", "**Robert:** Who speaks?"}, tail))
	if p := Check(named); len(p) > 0 {
		t.Errorf("check: %q", p)
	}
}

// A dialog styles the next text entry, all its lines, and no more; of two
// dialogs the second wins; a delay or a void between a dialog and its
// text doesn't end it.
func TestWaypointsDialogNextText(t *testing.T) {
	w := wps{
		wp("Start",
			dialog("alice"), rawText(`"One.\nTwo.";`), text("Three."),
			dialog("alice"), dialog("bob"), text("Bob wins."), text("Four."),
			dialog("alice"), wait(5000), void("gameData.story.n = 1;"), text("After the wait."), text("Five.")),
	}
	s := parseWP(t, w, "[]")
	same(t, "lines", walk(t, s, Vars{}), []string{
		"**Alice:** One.", "**Alice:** Two.", "Three.", "**Bob:** Bob wins.", "Four.",
		"~5s", "**Alice:** After the wait.", "Five.", "END"})
	if p := Check(s); len(p) > 0 {
		t.Errorf("check: %q", p)
	}
}

// A dialog that ends a waypoint styles the first text of the next.
func TestWaypointsDialogAcrossWaypoints(t *testing.T) {
	w := wps{
		wp("Start", text("Hello."), dialog("bob"), jump("Next")),
		wp("Next", text("Bob here."), text("Plain.")),
	}
	s := parseWP(t, w, "[]")
	same(t, "lines", walk(t, s, Vars{}), []string{"Hello.", "**Bob:** Bob here.", "Plain.", "END"})
}

// Even one speaker with more lines than the story's own voice is named:
// none posts plainly but the lines no dialog names.
func TestWaypointsNoMainSpeaker(t *testing.T) {
	w := wps{
		wp("Start", dialog("alice"), text("Alice, one."), dialog("alice"), text("Alice, two."),
			dialog("alice"), text("Alice, three."), text("Narration."), dialog("system"), text("[<i>Static</i>]")),
	}
	s := parseWP(t, w, "[]")
	same(t, "lines", walk(t, s, Vars{}), []string{
		"**Alice:** Alice, one.", "**Alice:** Alice, two.", "**Alice:** Alice, three.", "Narration.", "[Static]", "END"})
}

// A dialog in a branch with no text styles the first line after the
// branch on that path only, picked as the line plays; the line after
// that is plain on every path.
func TestWaypointsDialogInBranch(t *testing.T) {
	w := wps{
		wp("Start", dialog("alice"), text("Alice, first."),
			when("gameData.story.f"), dialog("bob"), endif,
			text("Who speaks?"), text("Plain."),
			when("gameData.story.g"), dialog("bob"), wait(20000), otherwise, text("No wait."), endif,
			text("Again?"), text("Plain again.")),
	}
	s := parseWP(t, w, "[]")
	same(t, "neither", walk(t, s, Vars{}), []string{
		"**Alice:** Alice, first.", "Who speaks?", "Plain.", "No wait.", "Again?", "Plain again.", "END"})
	same(t, "f", walk(t, s, Vars{"f": 1.0}), []string{
		"**Alice:** Alice, first.", "**Bob:** Who speaks?", "Plain.", "No wait.", "Again?", "Plain again.", "END"})
	same(t, "g", walk(t, s, Vars{"g": 1.0}), []string{
		"**Alice:** Alice, first.", "Who speaks?", "Plain.", "~20s", "**Bob:** Again?", "Plain again.", "END"})
	same(t, "f and g", walk(t, s, Vars{"f": 1.0, "g": 1.0}), []string{
		"**Alice:** Alice, first.", "**Bob:** Who speaks?", "Plain.", "~20s", "**Bob:** Again?", "Plain again.", "END"})
	if !strings.Contains(s.Passages["Start"].Body, "<<if $__speaker is ") {
		t.Errorf("no speaker variable:\n%s", s.Passages["Start"].Body)
	}
	if p := Check(s); len(p) != 2 {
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
		`[[Not a link]] costs $money <<now>> and """quotes""" | **bold**`, ":: not a passage", "::Bob end in [[x]]",
		"? Up] ] > > here / Title", "Den.", "END"})
	same(t, "title", walk(t, s, Vars{}, 2)[4:], []string{"Title.", "END"})
	if s.Title != "Alice and Bob" {
		t.Errorf("title %q", s.Title)
	}
	if p := Check(s); len(p) > 0 {
		t.Errorf("check: %q", p)
	}
}

// A "^" in a choice's text is kept whole, not read as a reply, and a line
// starting with "//" is shown, not read as a comment.
func TestWaypointsCaretAndSlashes(t *testing.T) {
	w := wps{
		wp("Start", text("// Alice waves."), text("  //Bob too"), choose("odd")),
		wp("Bob", text("Hi.")),
	}
	s := parseWP(t, w, cats(map[string][]string{"odd": {"Yes ^^", "Bob", "^_^", "Bob"}}))
	same(t, "lines", walk(t, s, Vars{}, 2), []string{
		"// Alice waves.", "//Bob too", "? Yes \u02c6\u02c6 / \u02c6_\u02c6", "Hi.", "END"})
	r, err := s.Render(s.Passages[s.Start], Vars{}, Visits{})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range r.Choices {
		if c.Reply != "" {
			t.Errorf("choice %q has reply %q", c.Text, c.Reply)
		}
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

// parseWPS is parseWP with strings file strs.
func parseWPS(t *testing.T, w wps, c, strs string, adds ...string) *Story {
	t.Helper()
	var as []io.Reader
	for _, a := range adds {
		as = append(as, strings.NewReader(a))
	}
	s, err := ParseWaypointsStrings(strings.NewReader(w.json()), strings.NewReader(c), strings.NewReader(strs), "Alice and Bob", as...)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// stringsStory is a story whose void assigns its checkpoints' waypoints,
// with arrays, as extra statements, that aren't.
func stringsStory(extra string) wps {
	return wps{
		wp("Start",
			void(`gameData.story.marks = ["Garden", "Bob's shed"];`+extra),
			text("Hello, Bob."), wait(60000), jump("Garden")),
		wp("Garden", text("In the garden."), jump("Bob's shed")),
		wp("Bob's shed", text("In the shed."), theEnd),
	}
}

// The strings file makes StoryBusy, StoryBusyLong, StoryWaiting and
// StoryCheckpoints: the checkpoints from the one array of as many
// waypoint names as there are labels, used, not skipped. A
// waypoints story posts the busy line at every delay.
func TestWaypointsStrings(t *testing.T) {
	strs := `{"story_alice_is_busy": "[Alice is busy]", "story_alice_is_busy_long": "[Alice is very busy]",
		"story_alice_is_waiting_for_you": "[Alice is waiting]", "dialog_rewind_option_1": "The garden",
		"dialog_rewind_option_2": "The shed", "dialog_rewind_option_4": "Not counted", "ui_ok": "OK"}`
	s := parseWPS(t, stringsStory(` gameData.story.tools = ["Garden"];`), "[]", strs)
	if r := render(t, s, "StoryBusy", Vars{}); !slices.Equal(r.Lines, []string{"[Alice is busy]"}) || s.Busy == nil {
		t.Errorf("busy %q", r.Lines)
	}
	if r := render(t, s, "StoryBusyLong", Vars{}); !slices.Equal(r.Lines, []string{"[Alice is very busy]"}) || s.BusyLong == nil || !s.BusyAlways {
		t.Errorf("busy long %q", r.Lines)
	}
	if r := render(t, s, "StoryWaiting", Vars{}); !slices.Equal(r.Lines, []string{"[Alice is waiting]"}) || s.Wait == nil {
		t.Errorf("waiting %q", r.Lines)
	}
	if got := fmt.Sprint(s.Checkpoints); got != fmt.Sprint([]Link{{Text: "Start of Story", Target: "Start"},
		{Text: "The garden", Target: "Garden"}, {Text: "The shed", Target: safeName("Bob's shed")}}) {
		t.Errorf("checkpoints %s", got)
	}
	same(t, "skipped", s.Skipped, []string{"skipped: 1 array assignments, as arrays aren't supported"})
	same(t, "notes", s.Notes, []string{"strings: made StoryBusy", "strings: made StoryBusyLong", "strings: made StoryWaiting",
		"strings: made StoryCheckpoints, 2 checkpoints", "strings: used 1 array assignments as the checkpoints' waypoints"})
	if p := Check(s); len(p) != 1 {
		t.Errorf("check: %q", p)
	}
	same(t, "played", walk(t, s, Vars{}), []string{"Hello, Bob.", "~1m0s", "In the garden.", "In the shed.", "END"})

	// No strings file, or one with none of its ids: nothing changes.
	w := stringsStory("")
	plain := parseWP(t, w, "[]")
	if plain.Busy != nil || plain.Wait != nil || len(plain.Checkpoints) != 1 || len(plain.Notes) != 0 ||
		!slices.Equal(plain.Skipped, []string{"skipped: 1 array assignments, as arrays aren't supported"}) {
		t.Errorf("no strings file: %+v", plain)
	}
	none := parseWPS(t, w, "[]", `{"ui_ok": "OK"}`)
	if none.Busy != nil || len(none.Checkpoints) != 1 || !slices.Equal(none.Notes, []string{"strings: none of its ids used"}) ||
		!slices.Equal(none.Order, plain.Order) {
		t.Errorf("no ids: %q %q", none.Notes, none.Order)
	}
}

// Two ids for the busy or waiting line, or no one array of waypoint
// names for the labels, make none of them, and say why.
func TestWaypointsStringsAmbiguous(t *testing.T) {
	labels := `"dialog_rewind_option_1": "The garden", "dialog_rewind_option_2": "The shed"`
	for _, c := range []struct {
		extra, strs string
		notes       []string
		skipped     int
	}{
		{"", `{"story_alice_is_busy": "[Alice is busy]", "story_bob_is_busy": "[Bob is busy]",
			"story_alice_is_waiting_for_you": "a", "story_bob_is_waiting_for_you": "b"}`,
			[]string{"strings: no StoryBusy, as 2 ids match story_*_is_busy", "strings: no StoryWaiting, as 2 ids match story_*_is_waiting_for_you"}, 1},
		{` gameData.story.other = ["Bob's shed", "Garden"];`, "{" + labels + "}",
			[]string{"strings: no StoryCheckpoints, as 2 arrays of 2 waypoint names, one for each dialog_rewind_option, are assigned"}, 2},
		{` gameData.story.again = ["Garden", "Bob's shed"];`, "{" + labels + "}", // the same array twice is one
			[]string{"strings: made StoryCheckpoints, 2 checkpoints", "strings: used 2 array assignments as the checkpoints' waypoints"}, 0},
		{` gameData.story.names = ["Garden", "Nowhere"];`, "{" + labels + `, "dialog_rewind_option_3": "Three"}`,
			[]string{"strings: no StoryCheckpoints, as no array of 3 waypoint names, one for each dialog_rewind_option, is assigned (1 of another length)"}, 2},
		{"", `{"dialog_rewind_option_1": " <i></i> ", "dialog_rewind_option_2": "The shed"}`,
			[]string{"strings: no StoryCheckpoints, as a dialog_rewind_option label is empty"}, 1},
	} {
		s := parseWPS(t, stringsStory(c.extra), "[]", c.strs)
		same(t, c.strs, s.Notes, c.notes)
		if n := len(s.Skipped); n != min(c.skipped, 1) || c.skipped > 0 && s.Skipped[0] != fmt.Sprintf("skipped: %d array assignments, as arrays aren't supported", c.skipped) {
			t.Errorf("%s: skipped %q", c.strs, s.Skipped)
		}
		if c.skipped > 0 && (s.Busy != nil || s.Wait != nil || len(s.Checkpoints) != 1) {
			t.Errorf("%s: made %v %v %v", c.strs, s.Busy, s.Wait, s.Checkpoints)
		}
	}
}

// A value is shown as written: no link, macro, variable or passage comes
// of it, and control characters are left out; a label can't end its link.
func TestWaypointsStringsEscapes(t *testing.T) {
	hostile := `[[Start]] <<set $x to 1>> $x\u0002\u0003 ]] >>\n:: Start\nBob [[Garden]]\u0000`
	strs := `{"story_bob_is_busy": "` + hostile + `", "story_bob_is_waiting_for_you": "\u0003<<if true>>[[x|Garden]]",
		"dialog_rewind_option_1": "a]] [[b|Start]] <<c>>|\u0002", "dialog_rewind_option_2": "-> <-"}`
	s := parseWPS(t, stringsStory(""), "[]", strs)
	if r := render(t, s, "StoryBusy", Vars{}); !slices.Equal(r.Lines, []string{"[[Start]] <<set $x to 1>> $x ]] >>", ":: Start", "Bob [[Garden]]"}) ||
		len(r.Choices) > 0 || r.Next != "" {
		t.Errorf("busy %q %+v", r.Lines, r)
	}
	if r := render(t, s, "StoryWaiting", Vars{}); !slices.Equal(r.Lines, []string{"<<if true>>[[x|Garden]]"}) || len(r.Choices) > 0 || r.Next != "" {
		t.Errorf("waiting %q", r.Lines)
	}
	if s.Passages["Start"].File != "" || !strings.Contains(s.Passages["Start"].Body, "Hello, Bob.") {
		t.Errorf("start %q", s.Passages["Start"].Body)
	}
	if got := fmt.Sprint(s.Checkpoints); got != fmt.Sprint([]Link{{Text: "Start of Story", Target: "Start"},
		{Text: "a] ] [ [b|Start] ] < <c> >|", Target: "Garden"}, {Text: "-> <-", Target: safeName("Bob's shed")}}) {
		t.Errorf("checkpoints %s", got)
	}
	if p := Check(s); len(p) != 0 {
		t.Errorf("check: %q", p)
	}
}

// An add-on's passage replaces one made from the strings file; a strings
// file that can't be read is skipped, and the story played without it.
func TestWaypointsStringsAddOnAndBad(t *testing.T) {
	strs := `{"story_alice_is_busy": "[Alice is busy]", "story_alice_is_waiting_for_you": "[Alice is waiting]"}`
	s := parseWPS(t, stringsStory(""), "[]", strs, ":: StoryBusy\n[Alice is out]\n")
	if r := render(t, s, "StoryBusy", Vars{}); !slices.Equal(r.Lines, []string{"[Alice is out]"}) {
		t.Errorf("busy %q", r.Lines)
	}
	if r := render(t, s, "StoryWaiting", Vars{}); !slices.Equal(r.Lines, []string{"[Alice is waiting]"}) {
		t.Errorf("waiting %q", r.Lines)
	}
	same(t, "notes", s.Notes, []string{"strings: made StoryBusy, replaced by the add-on's", "strings: made StoryWaiting"})
	for bad, why := range map[string]string{
		`{"story_alice_is_busy": "[Alice`: "it isn't valid JSON",
		`["story_alice_is_busy"]`:         "it isn't a JSON object",
		`null`:                            "it isn't a JSON object",
		`{"story_alice_is_busy": {"text": "[Alice is busy]"}}`: "it isn't a flat object of strings",
		`{"story_alice_is_busy": 1}`:                           "it isn't a flat object of strings",
		`{"story_alice_is_busy": null}`:                        "it isn't a flat object of strings",
	} {
		s := parseWPS(t, stringsStory(""), "[]", bad)
		if s.Busy != nil || len(s.Notes) != 0 || !slices.Contains(s.Skipped, "skipped: the strings file, as "+why) {
			t.Errorf("%s: %q %q", bad, s.Skipped, s.Notes)
		}
		same(t, bad, walk(t, s, Vars{}), []string{"Hello, Bob.", "~1m0s", "In the garden.", "In the shed.", "END"})
	}
}

// Start's label replaces "Start of Story", and a waypoint listed twice
// is one checkpoint: the second label is left out, and said to be.
func TestWaypointsStringsStartAndTwice(t *testing.T) {
	strs := `{"dialog_rewind_option_1": "The start", "dialog_rewind_option_2": "The garden", "dialog_rewind_option_3": "Again"}`
	s := parseWPS(t, stringsStory(` gameData.story.trail = ["Start", "Garden", "Garden"];`), "[]", strs)
	if got := fmt.Sprint(s.Checkpoints); got != fmt.Sprint([]Link{{Text: "The start", Target: "Start"}, {Text: "The garden", Target: "Garden"}}) {
		t.Errorf("checkpoints %s", got)
	}
	same(t, "notes", s.Notes, []string{"strings: made StoryCheckpoints, 2 checkpoints",
		"strings: used 1 array assignments as the checkpoints' waypoints",
		"strings: label 3 left out, as its waypoint is already a checkpoint"})
	same(t, "skipped", s.Skipped, []string{"skipped: 1 array assignments, as arrays aren't supported"})
}

// An add-on's StoryCheckpoints replaces those made, and the array they
// came from is then skipped, as it would be without the strings file.
func TestWaypointsStringsAddOnCheckpoints(t *testing.T) {
	strs := `{"dialog_rewind_option_1": "The garden", "dialog_rewind_option_2": "The shed"}`
	s := parseWPS(t, stringsStory(""), "[]", strs, ":: StoryCheckpoints\n[[Bob's garden|Garden]]\n")
	if got := fmt.Sprint(s.Checkpoints); got != fmt.Sprint([]Link{{Text: "Start of Story", Target: "Start"}, {Text: "Bob's garden", Target: "Garden"}}) {
		t.Errorf("checkpoints %s", got)
	}
	same(t, "notes", s.Notes, []string{"strings: made StoryCheckpoints, 2 checkpoints, replaced by the add-on's"})
	same(t, "skipped", s.Skipped, []string{"skipped: 1 array assignments, as arrays aren't supported"})
}

// A byte order mark at the start of any of the three files is skipped.
func TestWaypointsBOM(t *testing.T) {
	const bom = "\xef\xbb\xbf"
	w := stringsStory("")
	strs := bom + `{"story_alice_is_busy": "[Alice is busy]"}`
	s, err := ParseWaypointsStrings(strings.NewReader(bom+w.json()), strings.NewReader(bom+"[]"), strings.NewReader(strs), "Alice and Bob")
	if err != nil {
		t.Fatal(err)
	}
	if s.Busy == nil || len(s.Skipped) > 1 {
		t.Errorf("busy %v, skipped %q", s.Busy, s.Skipped)
	}
}

// As the engine plays a waypoint, a jump is taken at its path's end, and
// only if nothing shown follows it: shared lines after an if whose
// branches jump cancel those jumps, the last jump met deciding, and what
// only sets variables after a jump is played before it is taken.
func TestWaypointsJumpAtEnd(t *testing.T) {
	w := wps{
		wp("Start",
			when("gameData.story.x == true"), jump("Bob"), otherwise, jump("Carol"), endif,
			text("After."), jump("Done")),
		wp("Bob", text("Bob."), theEnd),
		wp("Carol", text("Carol."), theEnd),
		wp("Done", text("Alice is done."), when("gameData.story.x == true"), jump("Bob"), endif, void(`gameData.story.y = 1;`)),
	}
	s := parseWP(t, w, "[]")
	same(t, "x unset", walk(t, s, Vars{}), []string{"After.", "Alice is done.", "END"})
	v := Vars{"x": 1.0}
	same(t, "x set", walk(t, s, v), []string{"After.", "Alice is done.", "Bob.", "END"})
	if v["y"] != 1.0 {
		t.Errorf("vars %v", v)
	}
	if got := strings.Join(Check(s), "\n"); !strings.Contains(got, `"Carol": no path`) || strings.Contains(got, `"Bob": no path`) {
		t.Errorf("check:\n%s", got)
	}
}

// A jump in an if's branch is cancelled by an entry the engine shows
// after the if, though storyengine plays nothing of it: music, say.
func TestWaypointsJumpThenMusic(t *testing.T) {
	music := en{"type": "music", "js": strconv.Quote("tune")}
	w := wps{
		wp("Start", text("Alice."), when("gameData.story.x == true"), jump("Bob"), endif, music),
		wp("Bob", text("Bob."), theEnd),
	}
	s := parseWP(t, w, "[]")
	same(t, "x set", walk(t, s, Vars{"x": 1.0}), []string{"Alice.", "END"})
	same(t, "x unset", walk(t, s, Vars{}), []string{"Alice.", "END"})
}

// TestRawJS: an entry's js reads as json.Unmarshal reads it, the quick
// way for a plain string included.
func TestRawJS(t *testing.T) {
	for _, raw := range []string{`"Hello, Bob."`, `"Alice \"waits\""`, `"tab\there"`, "\"bad \xff byte\"", `"é ü"`, `"é"`, `42`, ` 7 `, `null`, `""`, "\"line\nbreak\""} {
		want := strings.TrimSpace(raw)
		var s string
		if json.Unmarshal([]byte(raw), &s) == nil {
			want = s
		}
		if got := rawJS(json.RawMessage(raw)); got != want {
			t.Errorf("rawJS(%q) = %q, want %q", raw, got, want)
		}
	}
}
