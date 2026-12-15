package story

import (
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"
)

// The tests of what the apps' own engine reads in a story, as its
// library has it: lists, methods on a value, previous(), words in
// typographic quotes, either( … ) of bare items, HTML entities, the
// pace of <<slow>> and <<fast>>, and the macros and pictures an app runs
// from its code.

// TestListValues: an empty list, items put first, read by index, printed
// and compared; a checkpoint's copy of the variables keeps its list.
func TestListValues(t *testing.T) {
	s := parse(t, `:: Start
<<set $bag = []>><<set $bag.unshift("apple")>>
<<set $saved to $bag>><<set $bag.unshift("pear")>><<set $bag.push("plum")>>
<<if $bag[0] is "pear">>Pear first.<<endif>>
<<print $bag[1]>>|<<print $bag[5]>>|<<print $bag>>|<<print $saved>>
<<if $bag[5] is 0>>None there.<<endif>>
<<if $bag is $saved>>Same.<<else>>Not the same.<<endif>>
<<if $bag>>Full.<<endif>><<set $none = []>><<if not $none>>Empty.<<endif>>
<<set $odd.unshift(2)>><<print $odd>>`)
	v := Vars{}
	r := render(t, s, "Start", v)
	want := []string{"Pear first.", "apple||[pear, apple, plum]|[apple]", "None there.", "Not the same.", "Full.Empty.", "[2]"}
	if !slices.Equal(r.Lines, want) {
		t.Errorf("lines %q", r.Lines)
	}
	// A copy taken, as a checkpoint takes one, keeps its list as it was.
	s = parse(t, ":: Start\n<<set $bag.unshift(\"fig\")>>")
	before := Vars{"bag": []any{"apple"}}
	saved := maps.Clone(before)
	render(t, s, "Start", before)
	if !slices.Equal(saved["bag"].([]any), []any{"apple"}) || len(before["bag"].([]any)) != 2 {
		t.Errorf("the copy %v, the list %v", saved["bag"], before["bag"])
	}
	// Saved and read back, as a play's state is.
	b, err := json.Marshal(before)
	if err != nil {
		t.Fatal(err)
	}
	var back Vars
	if err := json.Unmarshal(b, &back); err != nil || !equal(back["bag"], before["bag"]) {
		t.Errorf("read back %v, %v", back, err)
	}
	if problems := Check(parse(t, ":: Start\n<<set $bag = [1, 2]>><<if $bag[0] is 1>>One.<<endif>>")); len(problems) > 0 {
		t.Errorf("problems %q", problems)
	}
	if r := render(t, parse(t, ":: Start\n<<set $bag = [1, 2]>>[<<print $bag[0.5]>>]"), "Start", Vars{}); !slices.Equal(r.Lines, []string{"[]"}) {
		t.Errorf("an index that isn't whole: %q", r.Lines)
	}
	if _, err := ParseCond(`$bag["x"`); err == nil {
		t.Error("a [ with no ] read")
	}
}

// TestLowerCase: a value's .toLowerCase() is its text in lower case; a
// method no expression knows reads as the value, as text, and Check
// says so.
func TestLowerCase(t *testing.T) {
	s := parse(t, `:: Start
<<if $name.toLowerCase() is "alice">>Hi, Alice.<<else>>Who?<<endif>>
<<print $name.toUpperCase()>> <<print $name.trim()>>`)
	for _, name := range []string{"ALICE", "Alice", "alice"} {
		if r := render(t, s, "Start", Vars{"name": name}); r.Lines[0] != "Hi, Alice." || r.Lines[1] != "ALICE "+name {
			t.Errorf("%s: %q", name, r.Lines)
		}
	}
	if r := render(t, s, "Start", Vars{"name": "Bob"}); r.Lines[0] != "Who?" {
		t.Errorf("Bob: %q", r.Lines)
	}
	if p := Check(s); !slices.ContainsFunc(p, func(l string) bool { return strings.Contains(l, ".trim() is no method") }) {
		t.Errorf("problems %q", p)
	}
}

// TestPrevious: previous() is the passage played before this one.
func TestPrevious(t *testing.T) {
	s := parse(t, ":: Start\n[[Hall]]\n\n:: Hall\n[[Yard]]\n\n:: Yard\n<<if previous() is \"Hall\">>From the hall.<<endif>><<print previous()>>")
	r, err := s.RenderAfter(s.Passages["Yard"], Vars{}, Visits{}, nil, "Hall")
	if err != nil || !slices.Equal(r.Lines, []string{"From the hall.Hall"}) {
		t.Errorf("%q, %v", r.Lines, err)
	}
	if r := render(t, s, "Yard", Vars{}); len(r.Lines) != 0 {
		t.Errorf("with none before: %q", r.Lines)
	}
	// A part made at a pause counts as its passage.
	s = parse(t, ":: Start\nAlice waits.\n[[delay 90s]]\nBob comes.\n[[Yard]]\n\n:: Yard\nHi.")
	if part := s.Passages["Start"].Body; !strings.Contains(part, "Start ~1") || !s.Continues("Start", "Start ~1") || s.Origin("Start ~1") != "Start" || s.Origin("Yard") != "Yard" {
		t.Errorf("the part: %q", part)
	}
}

// TestTypographicQuotes: a word in typographic quotes is read with its
// quotes, as the apps' engine compares it: never equal to a plain
// answer, but to the same word in the same quotes; Check says so.
func TestTypographicQuotes(t *testing.T) {
	s := parse(t, ":: Start\n<<if $name is “Bob”>>Bob!<<else>>Not him.<<endif>>\n<<set $x to “Bob”>><<if $x is “Bob”>>Same.<<endif>>")
	if r := render(t, s, "Start", Vars{"name": "Bob"}); !slices.Equal(r.Lines, []string{"Not him.", "Same."}) {
		t.Errorf("%q", r.Lines)
	}
	if p := Check(s); !slices.ContainsFunc(p, func(l string) bool {
		return strings.Contains(l, "“Bob”, in typographic quotes") && strings.Contains(l, "3 times")
	}) {
		t.Errorf("problems %q", p)
	}
}

// TestEitherFallback: either( … ) of items that aren't expressions is
// read as the apps' engine reads it: cut at each comma, quotes dropped,
// a comma at the end adding nothing; a list of expressions may end with
// a comma too.
func TestEitherFallback(t *testing.T) {
	s := parse(t, ":: Start\n<<print either (Red Apple, \"Pear\",) >>\n<<print either(\"Fig\", 'Plum',)>>\n<<print either (Alice's cat, Bob)>>")
	seen := map[string]bool{}
	for range 200 {
		r := render(t, s, "Start", Vars{})
		if len(r.Lines) != 3 {
			t.Fatalf("%q", r.Lines)
		}
		for _, l := range r.Lines {
			seen[l] = true
		}
	}
	for _, want := range []string{"Red Apple", "Pear", "Fig", "Plum", "Alices cat", "Bob"} {
		if !seen[want] {
			t.Errorf("never %q: %v", want, seen)
		}
	}
	if len(seen) != 6 {
		t.Errorf("seen %v", seen)
	}
	if p := Check(s); len(p) > 0 {
		t.Errorf("problems %q", p)
	}
}

// TestEntities: HTML entities in lines, choices and replies are shown as
// an app's HTML text shows them; an unknown one, or a bare "&", as
// written.
func TestEntities(t *testing.T) {
	s := parse(t, ":: Start\nAlice&apos;s key &amp; Bob&#39;s &#x41; &bogus; R&D\n[[Take Bob&apos;s^Alice&apos;s now|A]] | [[Leave|B]]\n\n:: A\n\n:: B\n")
	s.Joined = true
	r := render(t, s, "Start", Vars{})
	if !slices.Equal(r.Lines, []string{"Alice's key & Bob's A &bogus; R&D"}) || r.Choices[0].Text != "Take Bob's" || r.Choices[0].Reply != "Alice's now" {
		t.Errorf("%q, %+v", r.Lines, r.Choices)
	}
}

// TestPace: a line that is only <<slow>> makes the lines after it take
// three times as long, <<endslow>> ends it; <<fast>> a third; both, as
// long as neither; a pace macro inside a line is nothing.
func TestPace(t *testing.T) {
	s := parse(t, ":: Start\nOne.\n<<slow>>\nTwo.\n  <<FAST>>  \nThree.\n<<endslow>>\nFour.\n<<endfast>>\nFive. <<slow>>\nSix.\n[[delay 90s^Away|Next]]\n\n:: Next\nHi.")
	r := render(t, s, "Start", Vars{})
	if want := []float64{1, 3, 1, 1.0 / 3, 1, 1, 1}; !slices.Equal(r.Pace, want) || len(r.Lines) != 7 {
		t.Errorf("lines %q pace %v", r.Lines, r.Pace)
	}
	if r := render(t, s, "Next", Vars{}); r.Pace != nil {
		t.Errorf("a passage at its own pace: %v", r.Pace)
	}
}

// TestBeat: a <<beat>> makes the next line of its passage come at least
// that long after the one before; two before one line, the longer; one
// in a branch not taken, or with no line after it, nothing; a bad one
// is reported and left out.
func TestBeat(t *testing.T) {
	s := parse(t, ":: Start\nOne.\n<<beat 6s>>\nTwo.\n<<if false>><<beat 9s>><<endif>>Three.\n<<beat 1m>><<beat 2s>>Four.\n<<beat 5s>>\n[[delay 90s^Away|Next]]\n\n:: Next\nHi.")
	r := render(t, s, "Start", Vars{})
	if want := []time.Duration{0, 6 * time.Second, 0, time.Minute, 0}; !slices.Equal(r.Beats, want) || len(r.Lines) != 5 {
		t.Errorf("lines %q beats %v", r.Lines, r.Beats)
	}
	if r := render(t, s, "Next", Vars{}); r.Beats != nil {
		t.Errorf("no beat: %v", r.Beats)
	}
	if ps := Check(s); len(ps) != 0 {
		t.Errorf("problems %q", ps)
	}
	for _, bad := range []string{"<<beat>>", "<<beat 2h>>", "<<beat Bob>>", "<<beat 0s>>"} {
		s := parse(t, ":: Start\n"+bad+"\nAlice.")
		if r := render(t, s, "Start", Vars{}); r.Beats != nil {
			t.Errorf("%s: beats %v", bad, r.Beats)
		}
		if ps := Check(s); len(ps) != 1 || !strings.Contains(ps[0], "a <<beat>> that isn't a delay of a second to an hour") {
			t.Errorf("%s: problems %q", bad, ps)
		}
	}
}

// TestTextInputFullStop: a typed answer after an asking text in Chinese
// or Japanese characters, with nothing after the macro, ends with "。".
func TestTextInputFullStop(t *testing.T) {
	for ask, want := range map[string]string{"名前は": "名前は アリス。", "My name is": "My name is Alice.", "": "Alice."} {
		answer := "Alice"
		if want != "Alice." && ask != "My name is" {
			answer = "アリス"
		}
		if got := (Input{Ask: ask}).Said(answer); got != want {
			t.Errorf("%q: %q, want %q", ask, got, want)
		}
	}
}

// TestCodeMacros: a macro of the story's app runs where it is played,
// inside <<silently>> too, but not in a branch not taken; one that fails
// changes nothing and plays on; any other macro is nothing.
func TestCodeMacros(t *testing.T) {
	s := parse(t, ":: Start\n<<glow 10>><<silently>><<glow $step>><<endsilently>><<if false>><<glow 100>><<endif>><<glow bad>><<fade 3>>\nDone.<<print $light>>")
	if n := s.MacroUses("glow"); n != 4 {
		t.Errorf("uses %d", n)
	}
	var got []int
	s.Macros = map[string]Macro{"glow": func(v Vars, n int) error {
		got = append(got, n)
		if n == 7 {
			return errors.New("too dim")
		}
		v["light"] = num(v["light"]) + float64(n)
		return nil
	}}
	r := render(t, s, "Start", Vars{"step": 7.0})
	if !slices.Equal(got, []int{10, 7}) || !slices.Equal(r.Lines, []string{"Done.10"}) {
		t.Errorf("runs %v, lines %q", got, r.Lines)
	}
}

// TestPictureLines: a line with the picture rule's marker shows the
// picture chosen for the variables as the passage ends, with the line's
// text, the marker left out; with none chosen, the text alone, and a
// line with no text is left out.
func TestPictureLines(t *testing.T) {
	s := parse(t, ":: Start\n<<slow>>\nshowpic\n<<endslow>>\nAlice waves. showpic\n<<set $won to 1>>Bye.")
	if n := s.MarkerLines("showpic"); n != 2 {
		t.Errorf("marker lines %d", n)
	}
	choose := func(v Vars) (string, error) {
		if Format(v["won"]) == "1" {
			return "res/drawable/a.png", nil
		}
		return "", errors.New("no picture")
	}
	s.Picture = &Picture{Marker: "showpic", Choose: choose}
	r := render(t, s, "Start", Vars{})
	if !slices.Equal(r.Lines, []string{"", "Alice waves.", "Bye."}) || len(r.Pictures) != 2 || r.Pictures[0] != "res/drawable/a.png" ||
		r.Pictures[1] != "res/drawable/a.png" || !slices.Equal(r.Pace, []float64{3, 1, 1}) {
		t.Errorf("%q %v %v", r.Lines, r.Pictures, r.Pace)
	}
	s = parse(t, ":: Start\n<<slow>>\nshowpic\n<<endslow>>\nAlice waves. showpic\nBye.")
	s.Picture = &Picture{Marker: "showpic", Choose: choose}
	if r := render(t, s, "Start", Vars{}); !slices.Equal(r.Lines, []string{"Alice waves.", "Bye."}) || r.Pictures != nil || r.Pace != nil {
		t.Errorf("none chosen: %q %v %v", r.Lines, r.Pictures, r.Pace)
	}
	s = parse(t, ":: Start\nHi.\n<<beat 8s>>\nshowpic\nAlice waves.\n")
	s.Picture = &Picture{Marker: "showpic", Choose: choose}
	if r := render(t, s, "Start", Vars{}); !slices.Equal(r.Lines, []string{"Hi.", "Alice waves."}) || !slices.Equal(r.Beats, []time.Duration{0, 8 * time.Second}) {
		t.Errorf("a beat before a line left out: %q %v", r.Lines, r.Beats)
	}
}
