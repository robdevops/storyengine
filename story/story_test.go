package story

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

func parse(t *testing.T, src string) *Story {
	t.Helper()
	s, err := Parse(strings.NewReader(src), "test")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func render(t *testing.T, s *Story, name string, v Vars) Result {
	t.Helper()
	r, err := s.Render(s.Passages[name], v)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// The sample story parses, passes the checker, and has two endings.
func TestSample(t *testing.T) {
	f, err := os.Open("../stories/relay.twee")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	s, err := Parse(f, "relay")
	if err != nil {
		t.Fatal(err)
	}
	if s.Title != "The Relay Station" || s.Start != "Start" {
		t.Errorf("title %q, start %q", s.Title, s.Start)
	}
	if problems := Check(s); len(problems) > 0 {
		t.Errorf("problems: %q", problems)
	}
	if e := s.Endings(); !slices.Equal(e, []string{"Static", "Dawn"}) {
		t.Errorf("endings %q", e)
	}
}

// Headers take tags and metadata after the name; the first passage starts
// when there is no Start; text before the first passage is ignored.
func TestHeaders(t *testing.T) {
	s := parse(t, "ignored\n:: First [tag] {\"position\":\"1,1\"}\nHi\n[[Second]]\n::Second\nBye\n")
	if s.Start != "First" || s.Passages["Second"] == nil || s.Passages["First"].Body != "Hi\n[[Second]]" {
		t.Errorf("%+v", s)
	}
	d := parse(t, ":: A\nx\n:: B\nz\n:: A\ny\n")
	if d.Passages["A"].Body != "y" || !slices.Equal(d.Order, []string{"A", "B"}) || !slices.Equal(d.Twice, []string{"A"}) {
		t.Errorf("a passage defined twice: %+v", d)
	}
	if got := strings.Join(Check(d), "\n"); !strings.Contains(got, `"A": defined more than once; the last one is used`) {
		t.Errorf("check: %s", got)
	}
}

// <<$v>>, <<print e>> and <<= e>> show a value in the line.
func TestPrint(t *testing.T) {
	s := parse(t, ":: Start\n<<set $Pills = 2>>You have <<$Pills>> pill<<if $Pills gt 1>>s<<endif>>, <<print $Pills + 1>> or <<= $Pills * 2>>.\n<<silently>><<$Pills>><<endsilently>>")
	if r := render(t, s, "Start", Vars{}); len(r.Lines) != 1 || r.Lines[0] != "You have 2 pills, 3 or 4." {
		t.Errorf("render %q", r.Lines)
	}
	if got := strings.Join(Check(parse(t, ":: Start\n<<$nope>>")), "\n"); !strings.Contains(got, "$nope is read") {
		t.Errorf("check: %s", got)
	}
}

// StoryEndings: a listed passage ends the story, whatever its links, and
// the passage they led to is no longer an ending.
func TestStoryEndings(t *testing.T) {
	s := parse(t, `:: StoryEndings
[[Rescued|Saved]]
[[Lost]]
[[Nowhere]]
:: Start
<<choice [[Go|Saved]]>> | <<choice [[Stay|Lost]]>>
:: Saved
Safe.
[[delay 2s|Over]]
:: Lost
Gone.
[[delay 2s|Over]]
:: Over
over
`)
	if e, ok := s.Ending("Saved"); !ok || e.Text != "Rescued" {
		t.Errorf("Saved: %+v", e)
	}
	if e, ok := s.Ending("Lost"); !ok || e.Text != "" {
		t.Errorf("Lost: %+v", e)
	}
	if got := s.Endings(); !slices.Equal(got, []string{"Saved", "Lost"}) {
		t.Errorf("endings %q", got)
	}
	if r := render(t, s, "Saved", Vars{}); !r.End || r.Delay != 0 || r.Next != "" || len(r.Lines) != 1 {
		t.Errorf("render %+v", r)
	}
	if got := strings.Join(Check(s), "\n"); !strings.Contains(got, `a link to "Nowhere"`) {
		t.Errorf("check: %s", got)
	}
}

// The first StoryTitle is the title, and the checker says so.
func TestTitleTwice(t *testing.T) {
	s := parse(t, ":: StoryTitle\nFirst\n:: StoryTitle\nSecond\n:: Start\nHi.\n")
	if s.Title != "First" {
		t.Errorf("title %q", s.Title)
	}
	if got := strings.Join(Check(s), "\n"); !strings.Contains(got, "defined more than once; the first one is the title") {
		t.Errorf("check: %s", got)
	}
}

// A stray ">>" after a link is dropped, and the checker warns of it.
func TestStrayClose(t *testing.T) {
	s := parse(t, ":: Start\nGo?\n[[Yes|A]]>>\n[[No|B]]>>\n:: A\na\n:: B\nb\n")
	r := render(t, s, "Start", Vars{})
	if strings.Contains(strings.Join(r.Lines, "|"), ">>") || len(r.Choices) != 2 {
		t.Errorf("render %+v", r)
	}
	if got := strings.Join(Check(s), "\n"); !strings.Contains(got, `a stray ">>" after a link`) {
		t.Errorf("check: %s", got)
	}
}

// Links: a choice macro, plain links as choices, a delay, a single link,
// none (an ending), and the -> and <- forms.
func TestLinks(t *testing.T) {
	s := parse(t, `:: Start
One
Two
<<choice [[Go left|L]]>> | <<choice [[Go right|R]]>>
:: P
[[A|L]] [[B->R]]
:: D
Wait here.
[[delay 1h30m|L]]
:: G
[[R<-onward]]
:: L
The end.
:: R
Also.
`)
	r := render(t, s, "Start", Vars{})
	if !slices.Equal(r.Lines, []string{"One", "Two"}) || len(r.Choices) != 2 || r.Choices[1].Text != "Go right" || r.Choices[1].Target != "R" {
		t.Errorf("choice macros: %+v", r)
	}
	if r := render(t, s, "P", Vars{}); len(r.Choices) != 2 || r.Choices[1].Target != "R" {
		t.Errorf("plain links: %+v", r)
	}
	if r := render(t, s, "D", Vars{}); r.Delay != 90*time.Minute || r.Next != "L" || len(r.Lines) != 1 {
		t.Errorf("delay: %+v", r)
	}
	if r := render(t, s, "G", Vars{}); r.Next != "R" || r.Delay != 0 || len(r.Choices) != 0 {
		t.Errorf("one link: %+v", r)
	}
	if r := render(t, s, "L", Vars{}); !r.End || r.Lines[0] != "The end." {
		t.Errorf("ending: %+v", r)
	}
}

// set, if/elseif/else/endif (inline and over lines, nested), silently,
// <</if>>, and $var in text.
func TestMacros(t *testing.T) {
	s := parse(t, `:: Start
<<set $n = 2>><<set $name to "Mara">>
<<silently>><<set $n += 1>>hidden<<endsilently>>
Hello $name, n is $n.
<<if $n is 3>>three<<elseif $n gte 2>>two-ish<<else>>small<<endif>>
<<if $missing eq 0 and not ($n lt 1)>>
unset is 0
<<if $name == "Mara">>nested<</if>>
<<endif>>
<<if $n = 4>>wrong<<else if $n > 2>>else-if form<<endif>>
<<set $n = $n * 2 - 1; $flag to true>>
Now $n, $flag, $unknown.
`)
	v := Vars{}
	r := render(t, s, "Start", v)
	want := []string{"Hello Mara, n is 3.", "three", "unset is 0", "nested", "else-if form", "Now 5, 1, $unknown."}
	if !slices.Equal(r.Lines, want) {
		t.Errorf("lines %q\nwant %q", r.Lines, want)
	}
	if v["n"] != 5.0 || v["name"] != "Mara" || !r.End {
		t.Errorf("vars %v, end %v", v, r.End)
	}
}

// Delays read seconds to days; bad ones are refused.
func TestParseDelay(t *testing.T) {
	for in, want := range map[string]time.Duration{"30s": 30 * time.Second, "15m": 15 * time.Minute, "2h": 2 * time.Hour, "1h30m": 90 * time.Minute, "1d": 24 * time.Hour, "45": 45 * time.Second, "1.5h": 90 * time.Minute} {
		if d, err := ParseDelay(in); err != nil || d != want {
			t.Errorf("%q: %v %v", in, d, err)
		}
	}
	for _, bad := range []string{"", "soon", "5x", "0s", "40d", "m"} {
		if _, err := ParseDelay(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

// The checker reports each kind of problem.
func TestCheck(t *testing.T) {
	s := parse(t, `:: Start
<<if $x is 1>>a
[[Nowhere]]
<<set $y = >>
<<if $z ++>>b<<endif>>
[[delay soon|End]]
<<endsilently>>
:: End
<<silently>>bye
:: Orphan
lost
`)
	got := strings.Join(Check(s), "\n")
	for _, want := range []string{
		`a link to "Nowhere", which isn't a passage`,
		`<<set $y =>>`,
		`<<if $z ++>>`,
		`a delay`,
		`<<endsilently>> with no <<silently>>`,
		`an <<if>> with no <<endif>>`,
		`a <<silently>> with no <<endsilently>>`,
		`"Orphan": no path from Start reaches it`,
		`$x is read (first in "Start") but never set`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}
