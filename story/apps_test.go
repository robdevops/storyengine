package story

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// These tests are of what apps reading Twee do that a Twee story may
// rely on: typos they read past, <<d>> speakers, <<textinput>>,
// <<display>>, pauses with no passage, and joined choices' first line.

// has reports whether one of lines holds all of subs.
func has(lines []string, subs ...string) bool {
	return slices.ContainsFunc(lines, func(l string) bool {
		for _, s := range subs {
			if !strings.Contains(l, s) {
				return false
			}
		}
		return true
	})
}

// A header written "[[Name" is read as Name, and a link written
// "[[text|[[Name]]" goes there: the pair it is in stays a choice. A
// header with no name is left out with its text, not the whole story.
func TestLinkTypos(t *testing.T) {
	s := parse(t, ":: StorySettings\nchoices: joined\n:: Start\nBob waves.\n[[Wave back|Bob's room]] | [[Walk on|[[Alice's room]]\n"+
		":: Bob's room\nBob smiles.\n:: [[Alice's room\nAlice is home.\n::\nlost\n:: \nlost too\n")
	r := render(t, s, "Start", Vars{})
	if len(r.Choices) != 2 || r.Choices[1].Target != "Alice's room" || r.Choices[1].Text != "Walk on" {
		t.Fatalf("choices %+v", r.Choices)
	}
	if s.Passages["Alice's room"] == nil || len(s.Order) != 4 {
		t.Fatalf("passages %q", s.Order)
	}
	got := strings.Join(Check(s), "\n")
	for _, want := range []string{`line 8: a passage's name starts with "[["`, "line 10: a passage with no name, left out",
		"line 12: a passage with no name", `"Start": a link's passage starts with "[["`} {
		if !strings.Contains(got, want) {
			t.Errorf("check has no %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "isn't a passage") || strings.Contains(got, "reaches it") {
		t.Errorf("check:\n%s", got)
	}
}

// A word no expression knows is its own text, as apps reading Twee have
// it, which check notes, once a word; "==" in a <<set>> assigns, and a
// variable written without its $ is still set, each noted too.
func TestBareWords(t *testing.T) {
	s := parse(t, ":: Start\n<<set $place to garden>><<set $mood == happy>><<set count = 2>>"+
		"<<if $place is garden and $mood == happy>>Alice is in the garden.<<endif>>\n<<if $place is shed>>Bob<<endif>>\nCount $count.\n")
	v := Vars{}
	if r := render(t, s, "Start", v); !slices.Equal(r.Lines, []string{"Alice is in the garden.", "Count 2."}) {
		t.Errorf("lines %q", r.Lines)
	}
	if v["place"] != "garden" || v["mood"] != "happy" || v["count"] != 2.0 {
		t.Errorf("vars %v", v)
	}
	got := Check(s)
	for _, want := range []string{`"==" read as "="`, "without its $, read as $count", `the word "garden" is read as text (2 times in all)`,
		`the word "shed"`, `the word "happy" is read as text (2 times`} {
		if !slices.ContainsFunc(got, func(p string) bool { return strings.Contains(p, want) }) {
			t.Errorf("check has no %q: %q", want, got)
		}
	}
	if _, err := ParseCond("shout(1)"); err == nil || !strings.Contains(err.Error(), "unknown function") {
		t.Errorf("an unknown function: %v", err)
	}
	// random(a, b) is a whole number from a to b.
	c, err := ParseCond("random(1, 3)")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for range 200 {
		seen[c.Text(Vars{})] = true
	}
	if len(seen) != 3 || !seen["1"] || !seen["3"] {
		t.Errorf("random(1, 3) gave %v", seen)
	}
}

// A variable never set prints as nothing, as apps reading Twee print it.
func TestPrintUnset(t *testing.T) {
	s := parse(t, ":: Start\nHello <<print $name>>, from <<print _who>><<print $n>>.\n")
	if r := render(t, s, "Start", Vars{"n": 0.0}); !slices.Equal(r.Lines, []string{"Hello , from 0."}) {
		t.Errorf("lines %q", r.Lines)
	}
}

// <<d id>>…<<endd>> makes its whole line id's, with no carry to the next
// line if <<endd>> is missing; a line with none is the default speaker's,
// unless it is in square brackets; an ID StorySpeakers doesn't name is
// shown plain. The last line's speaker is the Result's.
func TestSpeakerMacro(t *testing.T) {
	s := parse(t, ":: StorySpeakers\nalice: Alice\nbob: Bob\n:: StorySettings\ndefault speaker: Bob\n:: Start\n"+
		"<<d alice>>Hi, Bob.<<endd>>\nHello, Alice.\n<<d system>>[Alice is away]<<endd>>\n<<d carol>>Carol waves.<<endd>>\n"+
		"[Bob is away]\nSo <<d alice>>this is mine<<endd>>.\n<<d alice>>No end\nNext line.\n<<d alice>>Last.<<endd>>\n")
	r := render(t, s, "Start", Vars{})
	want := []string{"**Alice:** Hi, Bob.", "**Bob:** Hello, Alice.", "[Alice is away]", "Carol waves.", "[Bob is away]",
		"**Alice:** So this is mine.", "**Alice:** No end", "**Bob:** Next line.", "**Alice:** Last."}
	if !slices.Equal(r.Lines, want) || r.Speaker != "alice" {
		t.Errorf("lines %q speaker %q", r.Lines, r.Speaker)
	}
	if r := render(t, parse(t, ":: Start\n<<d bob>>Hi.<<endd>>\n<<d system>>Bye.<<endd>>\n"), "Start", Vars{}); !slices.Equal(r.Lines, []string{"Hi.", "Bye."}) || r.Speaker != "system" {
		t.Errorf("no StorySpeakers: %q %q", r.Lines, r.Speaker)
	}
}

// StoryWaiting and StoryBusy can read _speaker, the speaker of the last
// line, which RenderWith passes.
func TestRenderWithTemp(t *testing.T) {
	s := parse(t, ":: Start\nHi.\n:: StoryWaiting\n<<if _speaker is \"bob\">>[Bob waits]<<else>>[Alice waits]<<endif>>\n")
	r, err := s.RenderWith(s.Passages["StoryWaiting"], Vars{}, Visits{}, Vars{"speaker": "bob"})
	if err != nil || !slices.Equal(r.Lines, []string{"[Bob waits]"}) {
		t.Errorf("%q %v", r.Lines, err)
	}
	if r := render(t, s, "StoryWaiting", Vars{}); !slices.Equal(r.Lines, []string{"[Alice waits]"}) {
		t.Errorf("no _speaker: %q", r.Lines)
	}
}

// <<textinput $name "[[text|Target]]">> asks for a typed answer: the text
// before it on its line asks, the text after frames the reply; the
// story goes on to Target, which the checker and the endings count. A
// variable StorySettings says is never asked for leaves it out.
func TestTextInput(t *testing.T) {
	src := ":: Start\nBob asks your name.\n<<d bob>>My name is <<textinput $name \"[[Done|Greet]]\">>!<<endd>>\n[[Skip]]\n" +
		":: Greet\nHi <<print $name>>.\n:: Skip\nBye.\n"
	s := parse(t, src)
	r := render(t, s, "Start", Vars{})
	if !slices.Equal(r.Lines, []string{"Bob asks your name."}) || r.Input == nil || len(r.Choices) > 0 || r.Next != "" || r.End {
		t.Fatalf("%+v", r)
	}
	in := *r.Input
	if in != (Input{Var: "name", Text: "Done", Target: "Greet", Ask: "My name is", After: "!"}) || in.Said("Alice") != "My name is Alice!" {
		t.Errorf("input %+v said %q", in, in.Said("Alice"))
	}
	if (Input{Ask: "I am"}).Said("Bob") != "I am Bob." || (Input{}).Said("Bob") != "Bob." {
		t.Error("said with no After")
	}
	if !s.Reachable()["Greet"] || slices.Contains(s.Endings(), "Start") || s.MayEnd("Start") {
		t.Errorf("reachable %v endings %q", s.Reachable(), s.Endings())
	}
	if got := Check(s); len(got) != 0 {
		t.Errorf("check %q", got)
	}
	never := parse(t, ":: StorySettings\nnever ask: $name, $age\n"+src)
	if r := render(t, never, "Start", Vars{}); r.Input != nil || r.Next != "Skip" || !never.NeverAsk["age"] {
		t.Errorf("never asked: %+v", r)
	}
	if got := strings.Join(Check(parse(t, ":: Start\n<<textinput $name>>\n")), "\n"); !strings.Contains(got, "a <<textinput>> that isn't") {
		t.Errorf("check of a bad one: %s", got)
	}
}

// <<display Name>> shows Name's passage where it is, its macros run with
// the same variables: a passage reached only so is reached, but no ending.
// One naming no passage shows nothing and is reported; one that shows
// itself stops.
func TestDisplay(t *testing.T) {
	s := parse(t, ":: Start\nAlice starts.\n<<display \"Bob's part\">>\nAlice ends, $n.\n<<display Loop>>\n[[Next]]\n"+
		":: Bob's part\n<<set $n = 2>>Bob one.\nBob two.\n:: Next\n<<display 'Missing'>>The end.\n:: Loop\nLoop<<display Loop>>\n")
	r := render(t, s, "Start", Vars{})
	if !slices.Equal(r.Lines[:4], []string{"Alice starts.", "Bob one.", "Bob two.", "Alice ends, 2."}) || r.Next != "Next" {
		t.Errorf("%+v", r)
	}
	if !s.Reachable()["Bob's part"] || !slices.Equal(s.Endings(), []string{"Next"}) {
		t.Errorf("reachable %v endings %q", s.Reachable(), s.Endings())
	}
	got := strings.Join(Check(s), "\n")
	if !strings.Contains(got, `<<display>> of "Missing", which isn't a passage`) || strings.Contains(got, "reaches it") {
		t.Errorf("check:\n%s", got)
	}
}

// A delay link with no passage is a pause: the passage is split there,
// outside any <<if>>, what follows played after it, its own busy line
// shown; an ending StoryEndings lists ends after its last part.
func TestPause(t *testing.T) {
	s := parse(t, ":: StoryEndings\n[[Start]]\n:: Start\nOne.\n[[delay 4m^Bob is away]]Two.\n<<if $x>>[[delay 6m]]<<endif>>\n[[delay 45s]]\nThree.\n"+
		":: Start ~1\nAlice's own.\n")
	if !slices.Equal(s.Order, []string{"StoryEndings", "Start", "Start ~2", "Start ~3", "Start ~1"}) {
		t.Fatalf("order %q", s.Order)
	}
	r := render(t, s, "Start", Vars{})
	if !slices.Equal(r.Lines, []string{"One.", "[Bob is away]"}) || r.Delay != 4*time.Minute || r.Next != "Start ~2" || !r.OwnBusy {
		t.Errorf("start %+v", r)
	}
	if r := render(t, s, "Start ~2", Vars{}); !slices.Equal(r.Lines, []string{"Two."}) || r.Delay != 45*time.Second || r.Next != "Start ~3" || r.OwnBusy {
		t.Errorf("second %+v", r)
	}
	if r := render(t, s, "Start ~3", Vars{}); !slices.Equal(r.Lines, []string{"Three."}) || !r.End {
		t.Errorf("third %+v", r)
	}
	if e, ok := s.Ending("Start ~3"); !ok || e.Target != "Start ~3" {
		t.Errorf("ends %+v", s.Ends)
	}
	if p := s.Passages["Start ~3"]; p.Line+1 != 8 { // its text starts on line 8
		t.Errorf("line %d", p.Line)
	}
	if got := Check(s); !slices.ContainsFunc(got, func(p string) bool { return strings.Contains(p, `"delay 6m", which isn't a passage`) }) {
		t.Errorf("check %q", got)
	}
}

// With joined choices a passage is played to the end of its first line
// with a link outside any <<if>>, as its apps play it: the lines and
// links after are not, which check reports.
func TestJoinedFirstLink(t *testing.T) {
	s := parse(t, ":: StorySettings\nchoices: joined\n:: Start\n<<if $x>>[[Early]]<<endif>>\nHi.\n[[Yes|A]] | [[No|B]]\nNot shown.\n[[C]]\n"+
		":: A\na\n:: B\nb\n:: C\nc\n:: Early\ne\n")
	r := render(t, s, "Start", Vars{})
	if !slices.Equal(r.Lines, []string{"Hi."}) || len(r.Choices) != 2 {
		t.Errorf("%+v", r)
	}
	got := strings.Join(Check(s), "\n")
	if !strings.Contains(got, `"Start": text after its first line with a link`) || !strings.Contains(got, `"C": no path`) {
		t.Errorf("check:\n%s", got)
	}
	s.Joined = false
	if r := render(t, s, "Start", Vars{}); !has(r.Lines, "Not shown.") {
		t.Errorf("not joined: %q", r.Lines)
	}
}

// A link with no text shows its passage's name, "_" as spaces; check
// reports it.
func TestEmptyLinkText(t *testing.T) {
	s := parse(t, ":: Start\n<<choice [[|Bob_waits]]>> <<choice [[^Hi|Alice]]>>\n:: Bob_waits\nb\n:: Alice\na\n")
	r := render(t, s, "Start", Vars{})
	if got := fmt.Sprint(r.Choices[0].Text, "/", r.Choices[1].Text, "/", r.Choices[1].Reply); got != "Bob waits/Alice/Hi" {
		t.Errorf("choices %s", got)
	}
	if got := Check(s); len(got) != 2 || !strings.Contains(got[0], "a choice with no text") {
		t.Errorf("check %q", got)
	}
}

// A <<textinput>> in <<silently>> is never asked: the passage's own links
// stand, and check notes it.
func TestTextInputSilently(t *testing.T) {
	s := parse(t, ":: Start\n<<silently>><<textinput $n \"[[ok|Alice]]\">><<endsilently>>\n[[Bob]]\n:: Alice\nHi.\n:: Bob\nBye.\n")
	r := render(t, s, "Start", Vars{})
	if r.Input != nil || r.Next != "Bob" {
		t.Fatalf("input %+v next %q", r.Input, r.Next)
	}
	got := strings.Join(Check(s), "\n")
	if !strings.Contains(got, "in <<silently>>: never asked") || !strings.Contains(got, `"Alice": no path`) {
		t.Errorf("check:\n%s", got)
	}
}

// A <<display>> of a passage with a pause brings the pause along, which
// check warns of.
func TestDisplayOfPause(t *testing.T) {
	s := parse(t, ":: Start\n<<display Bob>>\nAfter.\n[[End]]\n:: Bob\nOne.\n[[delay 90s]]\nTwo.\n:: End\nDone.\n")
	if got := strings.Join(Check(s), "\n"); !strings.Contains(got, `<<display>> of "Bob", which has a pause`) {
		t.Errorf("check:\n%s", got)
	}
}

// visited(Name) names a passage, not a word read as text; a word read
// as text that more follows is named in the error.
func TestVisitedBare(t *testing.T) {
	s := parse(t, ":: Start\n<<if visited(Start)>>Again.<<endif>>\n<<set $n to 1>>\n<<print $n>>\n")
	if got := strings.Join(Check(s), "\n"); strings.Contains(got, "read as text") {
		t.Errorf("check:\n%s", got)
	}
	if _, err := ParseCond("def $x"); err == nil || !strings.Contains(err.Error(), `"def"`) {
		t.Errorf("def $x: %v", err)
	}
	if _, err := ParseSet("$x to home $y"); err == nil || !strings.Contains(err.Error(), `"home"`) {
		t.Errorf("home $y: %v", err)
	}
	s = parse(t, ":: Start\n<<if $n is wet>>Hi.<<endif>>\n")
	if got := strings.Join(Check(s), "\n"); !strings.Contains(got, "(1 time in all)") || !strings.Contains(got, "prints as nothing") {
		t.Errorf("check:\n%s", got)
	}
}
