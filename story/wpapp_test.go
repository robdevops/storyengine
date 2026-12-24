package story

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// parseWPO converts w with the app's files opt gives.
func parseWPO(t *testing.T, w wps, c string, opt WaypointsOptions) *Story {
	t.Helper()
	s, err := ParseWaypointsWith(strings.NewReader(w.json()), strings.NewReader(c), opt, "Alice and Bob")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// asks is a text_input entry storing its answer in variable v, asking
// with ask, showing the answer with set, going on to waypoint to.
func asks(v, ask, set, to string) en {
	return en{"type": "text_input", "target": "gameData.story." + v, "js_unset": ask, "js_set": set, "waypoint": to}
}

// petStory asks for Alice's pet's name, or her mail if v is "mail".
func petStory(v string) wps {
	return wps{
		wp("Start", text("Bob wants to know."),
			asks(v, `"Bob asks.\nIts name?";`, `"It is called "+gameData.story.`+v+`+".";`, "Named")),
		wp("Named", rawText(`"Hello, "+gameData.story.`+v+`+".";`), theEnd),
	}
}

// engineJS is an app's engine that reads one story variable itself.
var engineJS = []byte(`function send() { mail(gameData.story.mail); }`)

// A text_input the app's engine doesn't read is asked: the earlier lines
// of what it shows till answered are posted, its last one asks, and what
// it shows once answered is the reply, with the answer in it.
func TestWaypointsTypedAnswer(t *testing.T) {
	s := parseWPO(t, petStory("pet"), cats(nil), WaypointsOptions{Engine: engineJS})
	body := s.Passages["Start"].Body
	if !strings.Contains(body, `Its name?<<textinput $pet "[[Named]]" "It is called $pet.">>`) {
		t.Fatalf("Start:\n%s", body)
	}
	r, err := s.Render(s.Passages["Start"], Vars{}, Visits{})
	if err != nil {
		t.Fatal(err)
	}
	if r.Input == nil || !slices.Equal(r.Lines, []string{"Bob wants to know.", "Bob asks."}) {
		t.Fatalf("%+v", r)
	}
	if got := r.Input.SaidWith("Rex", Vars{}); got != "It is called Rex." {
		t.Errorf("said %q", got)
	}
	if r, err := s.Render(s.Passages[r.Input.Target], Vars{"pet": "Rex"}, Visits{}); err != nil || !slices.Contains(r.Lines, "Hello, Rex.") {
		t.Errorf("Named: %q %v", r.Lines, err)
	}
	if !slices.Contains(s.Notes, "asks 1 typed answers") {
		t.Errorf("notes %q", s.Notes)
	}
}

// One the engine reads is personal data, played as declined, and so is
// every one with no engine.js to tell.
func TestWaypointsPersonalInput(t *testing.T) {
	for _, c := range []struct {
		v      string
		engine []byte
	}{{"mail", engineJS}, {"pet", nil}} {
		s := parseWPO(t, petStory(c.v), cats(nil), WaypointsOptions{Engine: c.engine})
		if strings.Contains(s.Passages["Start"].Body, "textinput") {
			t.Errorf("%s asked:\n%s", c.v, s.Passages["Start"].Body)
		}
		got := walk(t, s, Vars{})
		same(t, c.v, got, []string{"Bob wants to know.", "END"})
		n := strings.Join(s.Notes, "\n")
		if !strings.Contains(n, "requests for personal data") || !strings.Contains(n, "lines showing personal data") {
			t.Errorf("%s notes %q", c.v, s.Notes)
		}
	}
}

// A typed code is compared exactly, as the app's JavaScript does.
func TestWaypointsTypedCode(t *testing.T) {
	w := wps{
		wp("Start", asks("code", `"The code?";`, `"";`, "Door")),
		wp("Door", when(`gameData.story.code == "4321"`), text("It opens."), otherwise, text("It stays shut."), endif, theEnd),
	}
	s := parseWPO(t, w, cats(nil), WaypointsOptions{Engine: engineJS})
	for code, want := range map[string]string{"4321": "It opens.", "4321 ": "It stays shut.", "abc": "It stays shut."} {
		r, err := s.Render(s.Passages["Door"], Vars{"code": code}, Visits{})
		if err != nil || len(r.Lines) == 0 || r.Lines[0] != want {
			t.Errorf("%q: %q %v", code, r.Lines, err)
		}
	}
	if r, _ := s.Render(s.Passages["Start"], Vars{}, Visits{}); r.Input == nil || r.Input.Reply != "" {
		t.Errorf("an empty reply: %+v", r.Input)
	}
}

// engine.visited("W") counts the visits to waypoint W; a name that isn't
// one is never visited.
func TestWaypointsEngineVisited(t *testing.T) {
	w := wps{
		wp("Start", jump("Garden")),
		wp("Garden", when(`engine.visited("Garden") > 1`), text("Again."), orWhen(`engine.visited("Shed") == false`), text("First."), endif, theEnd),
	}
	s := parseWPO(t, w, cats(nil), WaypointsOptions{})
	body := s.Passages["Garden"].Body
	if !strings.Contains(body, `visited("Garden") > 1`) {
		t.Fatalf("Garden:\n%s", body)
	}
	for n, want := range map[int]string{1: "First.", 2: "Again."} {
		r, err := s.Render(s.Passages["Garden"], Vars{}, Visits{"Garden": n})
		if err != nil || len(r.Lines) != 1 || r.Lines[0] != want {
			t.Errorf("%d visits: %q %v", n, r.Lines, err)
		}
	}
	if got := strings.Join(Check(s), "\n"); !strings.Contains(got, "isn't a passage") {
		t.Errorf("check %s", got)
	}
}

// With a styles file, the speakers are its keys: "system" in any case is
// the app's own voice, and an id it has no style of is the story's.
func TestWaypointsStyledSpeakers(t *testing.T) {
	w := wps{wp("Start",
		dialog("bob"), text("Hi."),
		dialog("System"), text("Signal lost."),
		dialog("Blue"), text("Blue text."), theEnd)}
	styles := []byte(`{"system": {}, "bob": {}, "default": {}}`)
	got := walk(t, parseWPO(t, w, cats(nil), WaypointsOptions{Styles: styles}), Vars{})
	plain := walk(t, parseWPO(t, w, cats(nil), WaypointsOptions{}), Vars{})
	if got[0] != plain[0] || got[2] == plain[2] || slices.Equal(got, plain) {
		t.Errorf("styled %q\n plain %q", got, plain)
	}
	if got[2] != "Blue text." {
		t.Errorf("an id with no style: %q", got[2])
	}
	if !strings.HasPrefix(got[1], "_") {
		t.Errorf("the system voice: %q", got[1])
	}
	// an iPhone app's can have a comma after the last entry
	styles = []byte(`{"system": {}, "bob": {"alignment": "left",}, "default": {},
}`)
	same(t, "last commas", walk(t, parseWPO(t, w, cats(nil), WaypointsOptions{Styles: styles}), Vars{}), got)
}

// Between interface and endinterface the app shows choices in capitals;
// a waypoint reached both in and out of it tests which.
func TestWaypointsInterface(t *testing.T) {
	iface := en{"type": "interface", "js": `"System"`}
	end := en{"type": "endinterface", "js": `"default"`}
	w := wps{
		wp("Start", text("Hi."), choose("a")),
		wp("In", iface, jump("Ask")),
		wp("Out", end, jump("Ask")),
		wp("Ask", text("Which?"), choose("b")),
		wp("Done", end, choose("c")),
		wp("Bye", theEnd),
	}
	c := cats(map[string][]string{"a": {"Go in", "In", "Stay out", "Out"}, "b": {"Straße", "Done", "No", "Bye"}, "c": {"Leave", "Bye", "Stay", "Bye"}})
	s := parseWPO(t, w, c, WaypointsOptions{})
	same(t, "in", walk(t, s, Vars{}, 1), []string{"Hi.", "? Go in / Stay out", "Which?", "? STRASSE / NO"})
	same(t, "out", walk(t, s, Vars{}, 2), []string{"Hi.", "? Go in / Stay out", "Which?", "? Straße / No"})
	same(t, "after", walk(t, s, Vars{}, 1, 1), []string{"Hi.", "? Go in / Stay out", "Which?", "? STRASSE / NO", "? Leave / Stay"})
	if !strings.Contains(s.Passages["Ask"].Body, "<<if $") {
		t.Errorf("Ask:\n%s", s.Passages["Ask"].Body)
	}
	if strings.Contains(s.Passages["Start"].Body, "<<if") {
		t.Errorf("Start:\n%s", s.Passages["Start"].Body)
	}
}

// A countdown posts each second down to 0, and the delay after it
// runs meanwhile, as the app's does.
func TestWaypointsCountdown(t *testing.T) {
	w := wps{wp("Start", text("Ready."), wait(2000), en{"type": "countdown", "js": "3000"}, wait(5000), text("Go."), theEnd)}
	s := parseWPO(t, w, cats(nil), WaypointsOptions{})
	got := walk(t, s, Vars{})
	same(t, "walk", got, []string{"Ready.", "~2s", "3", "2", "1", "0", "~2s", "Go.", "END"})
	if !slices.Contains(s.Notes, "plays 1 countdowns") {
		t.Errorf("notes %q", s.Notes)
	}
}

// A web link shows its label and address.
func TestWaypointsURLLink(t *testing.T) {
	w := wps{wp("Start", en{"type": "urllink", "js": "Alice's page | example.org"}, en{"type": "urllink", "js": "Bob | https://example.com/bob"}, theEnd)}
	s := parseWPO(t, w, cats(nil), WaypointsOptions{})
	same(t, "walk", walk(t, s, Vars{}), []string{"Alice's page: http://example.org", "Bob: https://example.com/bob", "END"})
}

// HTML tags show as their style, <b> as bold, or not at all; a "<<" is
// text.
func TestWaypointsTags(t *testing.T) {
	w := wps{wp("Start", text("A <b>bold</b> <x>word</x> and <<now>>."), theEnd)}
	s := parseWPO(t, w, cats(nil), WaypointsOptions{})
	same(t, "walk", walk(t, s, Vars{}), []string{"A **bold** word and <<now>>.", "END"})
	for in, want := range map[string]string{"<i>a</i>": "a", "<br/>b": "b", "<<b>>": "<<b>>", "x < y > z": "x < y > z"} {
		if got := noTags(in, true); got != want {
			t.Errorf("noTags(%q) = %q", in, got)
		}
	}
}

// The app's header, StatusRule, makes StoryStatus from the strings
// file's titles; entries of its Set and Clear types turn its flag on and
// off.
func TestWaypointsStatus(t *testing.T) {
	rule := &StatusRule{NumberTitle: "hdr_beat", Var: "beat", Dead: "gone", Lo: 0, Hi: 10, DeadLevel: -2, Below: 0, Mul: 5, Add: 50,
		FlagTitle: "hdr_shield", On: "hdr_up", Off: "hdr_down", Set: []string{"shieldup"}, Clear: []string{"shielddown"}}
	strs := `{"hdr_beat": "Beat", "hdr_shield": "Shield", "hdr_up": "up", "hdr_down": "Down"}`
	w := wps{
		wp("Start", text("Hi."), en{"type": "shieldup"}, text("Up."), en{"type": "shielddown"}, theEnd),
	}
	opt := WaypointsOptions{Strings: strings.NewReader(strs), Status: rule}
	s := parseWPO(t, w, cats(nil), opt)
	if s.Status == nil {
		t.Fatalf("no StoryStatus; notes %q", s.Notes)
	}
	for _, c := range []struct {
		v    Vars
		want string
	}{
		{Vars{}, "BEAT 50 · SHIELD DOWN"},
		{Vars{"beat": 3.0}, "BEAT 65 · SHIELD DOWN"},
		{Vars{"beat": 12.0, "__flag": 1.0}, "BEAT 100 · SHIELD UP"},
		{Vars{"beat": -1.0}, "BEAT 50 · SHIELD DOWN"},
		{Vars{"beat": 4.0, "gone": 1.0}, "BEAT 0 · SHIELD DOWN"},
	} {
		r, err := s.Render(s.Status, c.v, Visits{})
		if err != nil || strings.Join(r.Lines, " ") != c.want {
			t.Errorf("%v: %q %v", c.v, r.Lines, err)
		}
	}
	body := s.Passages["Start"].Body
	if !strings.Contains(body, "<<set $__flag to 1>>") || !strings.Contains(body, "<<set $__flag to 0>>") {
		t.Errorf("Start:\n%s", body)
	}
	// With a floor under 0, a level from it to 0 shows as Below.
	low := *rule
	low.Lo, low.Below = -3, 9
	s = parseWPO(t, w, cats(nil), WaypointsOptions{Strings: strings.NewReader(strs), Status: &low})
	for v, want := range map[float64]string{-1: "BEAT 9 · SHIELD DOWN", -5: "BEAT 9 · SHIELD DOWN", 2: "BEAT 60 · SHIELD DOWN"} {
		if r, err := s.Render(s.Status, Vars{"beat": v}, Visits{}); err != nil || strings.Join(r.Lines, " ") != want {
			t.Errorf("floor -3, %v: %q %v", v, r.Lines, err)
		}
	}
	// With no title for it in the strings file, none.
	opt = WaypointsOptions{Strings: strings.NewReader(`{"hdr_beat": "Beat"}`), Status: rule}
	if s := parseWPO(t, w, cats(nil), opt); s.Status != nil || !slices.ContainsFunc(s.Notes, func(n string) bool { return strings.HasPrefix(n, "status: no StoryStatus") }) {
		t.Errorf("made one: %q", s.Notes)
	}
	// Without the rule, the types are left out.
	if s := parseWPO(t, w, cats(nil), WaypointsOptions{}); s.Status != nil || strings.Contains(s.Passages["Start"].Body, "__flag") {
		t.Errorf("no rule:\n%s", s.Passages["Start"].Body)
	}
}

// The rule's number: Below under 0, else the level times Mul plus Add.
func TestStatusRuleShows(t *testing.T) {
	r := &StatusRule{Below: 7, Mul: 3, Add: 1}
	for n, want := range map[int]int{-2: 7, 0: 1, 4: 13} {
		if got := r.shows(n); got != want {
			t.Errorf("shows(%d) = %d", n, got)
		}
	}
}

// <<textinput>>'s third argument, in double quotes, is the reply; one
// that isn't quoted is reported and left out.
func TestTextInputReply(t *testing.T) {
	src := ":: Start\nBob asks your name.<<textinput $name \"[[Done|Greet]]\" \"I am $name, Bob is $friend.\">>\n:: Greet\nHi.\n"
	s := parse(t, src)
	r := render(t, s, "Start", Vars{})
	if r.Input == nil || r.Input.Reply != "I am $name, Bob is $friend." || r.Input.Target != "Greet" {
		t.Fatalf("%+v", r.Input)
	}
	if got := r.Input.SaidWith("Alice", Vars{"friend": "Bob"}); got != "I am Alice, Bob is Bob." {
		t.Errorf("said %q", got)
	}
	if got := (Input{Ask: "I am"}).SaidWith("Bob", nil); got != "I am Bob." {
		t.Errorf("no reply: %q", got)
	}
	if got := Check(s); len(got) != 0 {
		t.Errorf("check %q", got)
	}
	for _, bad := range []string{`"[[Greet]]" reply`, `"[[Greet]]" "a "b" c"`, `"[[Greet]]" "open`} {
		s := parse(t, ":: Start\n<<textinput $name "+bad+">>\n:: Greet\nHi.\n")
		if got := strings.Join(Check(s), "\n"); !strings.Contains(got, "a <<textinput>> that isn't") {
			t.Errorf("%s: check %s", bad, got)
		}
	}
}

// <<countdown ms>> posts the seconds left, one line each, down to 0,
// which pass in the delay after it; the
// checker reports one that isn't a number of milliseconds.
func TestCountdown(t *testing.T) {
	s := parse(t, ":: Start\nReady.\n<<countdown 2500>>\n[[delay 4s]]\nGo.\n")
	r := render(t, s, "Start", Vars{})
	if !slices.Equal(r.Lines, []string{"Ready.", "3", "2", "1", "0"}) || !slices.Equal(r.Ticks, []int{1, 2, 3, 4}) || r.Delay != time.Second {
		t.Errorf("%q ticks %v", r.Lines, r.Ticks)
	}
	if got := Check(s); len(got) != 0 {
		t.Errorf("check %q", got)
	}
	for _, bad := range []string{"soon", "-1", "3600001"} {
		if got := strings.Join(Check(parse(t, ":: Start\n<<countdown "+bad+">>\n")), "\n"); !strings.Contains(got, "a <<countdown>> that isn't") {
			t.Errorf("%s: check %s", bad, got)
		}
	}
}
