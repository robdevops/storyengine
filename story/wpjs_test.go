package story

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
)

// typeof of a story variable the story only ever gives a value that reads
// as set, a string that isn't empty, a number that isn't 0 or true,
// reads as whether it is set, either quote, with == or ===, != or !==;
// one also given 0, or a value worked out, can't be read.
func TestWaypointsTypeof(t *testing.T) {
	w := wps{
		wp("Start",
			when(`typeof gameData.story.pet == 'undefined'`), void(`gameData.story.pet = "cat";`), endif,
			when(`typeof gameData.story.pet === "undefined"`), text("Bob has no pet."), endif,
			when(`typeof gameData.story.pet != 'undefined'`), text("Bob has a pet."), endif,
			when(`gameData.story.pet == "cat"`), text("It is a cat."), endif,
			when(`typeof gameData.story.count !== 'undefined'`), text("Counted."), endif,
			when(`typeof gameData.story.n == 'undefined'`), text("No n."), endif,
			void(`gameData.story.count = 3; gameData.story.n = 0;`),
			when(`typeof gameData.story.m == 'undefined'`), text("No m."), endif,
			void(`gameData.story.m = gameData.story.count + 1;`)),
	}
	s := parseWP(t, w, "[]")
	same(t, "played", walk(t, s, Vars{}), []string{"Bob has a pet.", "It is a cat.", "END"})
	same(t, "skipped", s.Skipped, []string{"skipped: 2 conditions it can't read, taken as false"})
	if !slices.Contains(s.Notes, `read typeof of 2 variables as whether they are set, as the story never gives them 0, false, "", null or a value it works out`) {
		t.Errorf("notes %q", s.Notes)
	}
}

// null reads as not set; a story variable's .toLowerCase() and
// .toUpperCase() are read; a single & between two tests, comparisons or
// negations, is "and", but one between others still can't be read; a
// text entry of an empty statement shows nothing.
func TestWaypointsMoreJS(t *testing.T) {
	w := wps{
		wp("Start",
			void(`gameData.story.mood = "calm"; gameData.story.mood = null;`),
			when("gameData.story.mood"), text("A mood."), otherwise, text("No mood."), endif,
			void(`gameData.story.low = gameData.story.name.toLowerCase(); gameData.story.up = gameData.story.name.toUpperCase ();`),
			when(`gameData.story.low == "alice"`), text("Hello, Alice."), endif,
			when(`gameData.story.up == 'ALICE'`), text("HELLO."), endif,
			rawText(" ; "),
			when(`gameData.story.low == "alice" & ! gameData.story.met`), text("New here."), endif,
			when(`gameData.story.low == "bob" & !gameData.story.met`), text("Bob is new."), endif,
			when(`gameData.story.n & 1`), text("Odd."), endif),
	}
	s := parseWP(t, w, "[]")
	same(t, "played", walk(t, s, Vars{"name": "ALIce"}), []string{"No mood.", "Hello, Alice.", "HELLO.", "New here.", "END"})
	same(t, "met", walk(t, s, Vars{"name": "Alice", "met": 1.0}), []string{"No mood.", "Hello, Alice.", "HELLO.", "END"})
	same(t, "skipped", s.Skipped, []string{"skipped: 1 conditions it can't read, taken as false"})
}

// bitAnd reads & as && only between tests.
func TestBitAnd(t *testing.T) {
	for js, want := range map[string]string{
		`gameData.story.a == "x" & !gameData.story.b`:                    `gameData.story.a == "x"  && !gameData.story.b`,
		`gameData.story.a == "a&b" & gameData.story.n > 2`:               `gameData.story.a == "a&b"  && gameData.story.n > 2`,
		`gameData.story.a & gameData.story.b`:                            `gameData.story.a & gameData.story.b`,
		`gameData.story.a == 1 && gameData.story.b`:                      `gameData.story.a == 1 && gameData.story.b`,
		`(gameData.story.a == 1) & !gameData.story.b`:                    `(gameData.story.a == 1) & !gameData.story.b`,
		`gameData.story.a == 1 | gameData.story.b == 2`:                  `gameData.story.a == 1 | gameData.story.b == 2`,
		`gameData.story.a == 1 || !gameData.story.b & !gameData.story.c`: `gameData.story.a == 1  || !gameData.story.b  && !gameData.story.c`,
	} {
		if got := bitAnd(js); got != want {
			t.Errorf("bitAnd(%s) = %q, want %q", js, got, want)
		}
	}
}

// Strings with a waypoint's name as an id label the checkpoints of the
// one array of such waypoints, as the app looks them up, before the
// numbered labels; with no numbered labels, too. Two such arrays leave
// the numbered labels.
func TestWaypointsStringsKeyedCheckpoints(t *testing.T) {
	keyed := fmt.Sprint([]Link{{Text: "Start of Story", Target: "Start"},
		{Text: "Morning", Target: "Garden"}, {Text: "Bob's shed at night", Target: safeName("Bob's shed")}})
	numbered := fmt.Sprint([]Link{{Text: "Start of Story", Target: "Start"},
		{Text: "The garden", Target: "Garden"}, {Text: "The shed", Target: safeName("Bob's shed")}})
	for _, c := range []struct {
		extra, labels, want string
		note                bool
	}{
		{"", "", keyed, true},
		{"", `, "dialog_rewind_option_1": "The garden", "dialog_rewind_option_2": "The shed"`, keyed, true},
		{` gameData.story.tools = ["Garden"];`, `, "dialog_rewind_option_1": "The garden", "dialog_rewind_option_2": "The shed"`, numbered, false},
	} {
		strs := `{"Garden": "Morning", "Bob's shed": "Bob's shed at night", "ui_ok": "OK"` + c.labels + "}"
		s := parseWPS(t, stringsStory(c.extra), "[]", strs)
		if got := fmt.Sprint(s.Checkpoints); got != c.want {
			t.Errorf("%q %q: checkpoints %s", c.extra, c.labels, got)
		}
		if slices.Contains(s.Notes, "strings: the checkpoints' labels are those with their waypoints' names as ids") != c.note ||
			!slices.Contains(s.Notes, "strings: made StoryCheckpoints, 2 checkpoints") {
			t.Errorf("%q %q: notes %q", c.extra, c.labels, s.Notes)
		}
	}
}

// typeof of a story variable that may be given a value that reads as not
// set can't be read: a string of 0 or of spaces, as "0" equals 0 here; a
// typed answer, which may be "0"; one written by a statement it can't
// run, by an entry other than a void, or by engine.js. The note counts
// only the conditions read whole.
func TestWaypointsTypeofGiven(t *testing.T) {
	unset := func(v string) en { return when(`typeof gameData.story.` + v + ` == 'undefined'`) }
	w := wps{
		wp("Start",
			unset("zero"), text("No zero."), endif,
			unset("blank"), text("No blank."), endif,
			unset("answer"), text("No answer."), endif,
			unset("guarded"), text("No guarded."), endif,
			unset("chained"), text("No chained."), endif,
			unset("shown"), text("No shown."), endif,
			unset("engine"), text("No engine."), endif,
			when(`typeof gameData.story.pet == 'undefined' && gameData.story.pet.trim()`), text("Half read."), endif,
			unset("cake"), text("No cake."), endif,
			void(`gameData.story.zero = "0"; gameData.story.blank = "  "; gameData.story.cake = "lemon";`),
			void(`if (gameData.story.cake) gameData.story.guarded = "yes";`),
			void(`gameData.story.top = gameData.story.chained = "yes";`),
			void(`gameData.story.pet = "cat";`),
			rawText(`gameData.story.shown = "yes";`),
			en{"type": "text_input", "js_set": `"a"`, "js_unset": `"b"`, "waypoint": "End", "target": "gameData.story.answer"}),
		wp("End", text("The end."), theEnd),
	}
	s := parseWPO(t, w, "[]", WaypointsOptions{Engine: []byte(`gameData.story.engine = "on"; if (gameData.story.zero) {}`)})
	if got := walk(t, s, Vars{}); !slices.Contains(got, "No cake.") || slices.ContainsFunc(got, func(l string) bool { return l != "No cake." && strings.HasPrefix(l, "No ") }) {
		t.Errorf("played %q", got)
	}
	same(t, "skipped", s.Skipped, []string{"skipped: 1 assignments of an expression it can't read",
		"skipped: 8 conditions it can't read, taken as false", "skipped: 1 statements it can't run",
		"skipped: 1 text lines of an expression it can't read"})
	if !slices.Contains(s.Notes, `read typeof of 1 variables as whether they are set, as the story never gives them 0, false, "", null or a value it works out`) {
		t.Errorf("notes %q", s.Notes)
	}
}

// setsOnly tells, for each story variable a void writes, whether it only
// gives it values that read as set.
func TestSetsOnly(t *testing.T) {
	for js, want := range map[string]map[string]bool{
		`gameData.story.a = "x"; gameData.story.b = 2; gameData.story.c = true;`:      {"a": true, "b": true, "c": true},
		`gameData.story.a = "0"; gameData.story.b = " 0.0 "; gameData.story.c = " ";`: {"a": false, "b": false, "c": false},
		`gameData.story.a = "x"; gameData.story.a = 0;`:                               {"a": false},
		`gameData.story.a++; --gameData.story.b; gameData.story.c += "x";`:            {"a": false, "b": false, "c": false},
		`if (gameData.story.a == 1) gameData.story.b = "x";`:                          {"b": false},
		`gameData.story.a = gameData.story.b = "x";`:                                  {"a": false, "b": false},
		`delete gameData.story.a; gameData.story.b ??= "x";`:                          {"a": false, "b": false},
		`gameData.story.a == 1; gameData.story.b <= 2; gameData.story.c != "x";`:      {},
	} {
		if got := setsOnly(js); !maps.Equal(got, want) {
			t.Errorf("setsOnly(%s) = %v, want %v", js, got, want)
		}
	}
}
