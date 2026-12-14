package story

import (
	"errors"
	"fmt"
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
	r, err := s.Render(s.Passages[name], v, Visits{name: 1})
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
	s := parse(t, ":: Start\n<<set $Coins = 2>>You have <<$Coins>> coin<<if $Coins gt 1>>s<<endif>>, <<print $Coins + 1>> or <<= $Coins * 2>>.\n<<silently>><<$Coins>><<endsilently>>")
	if r := render(t, s, "Start", Vars{}); len(r.Lines) != 1 || r.Lines[0] != "You have 2 coins, 3 or 4." {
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
	if got := strings.Join(Check(s), "\n"); strings.Contains(got, `"Over"`) {
		t.Errorf("check reports the passage only endings lead to: %s", got)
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
	// A "<<choice" whose ">>" went astray before it: no text either.
	s = parse(t, ":: Start\nAlice waits.\n[[Open it|A]]>> | <<choice [[Knock twice|B]]\n:: A\na\n:: B\nb\n")
	if r := render(t, s, "Start", Vars{}); len(r.Lines) != 1 || r.Lines[0] != "Alice waits." || len(r.Choices) != 2 {
		t.Errorf("render %+v", r)
	}
	if got := strings.Join(Check(s), "\n"); strings.Contains(got, "shown as text") {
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
	for _, bad := range []string{"", "soon", "5x", "0s", "40d", "m", "1.5.5", "0.5s", "1..5m"} {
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

// The title is StoryTitle's first line with words, trimmed.
func TestTitleBlankLines(t *testing.T) {
	s := parse(t, ":: StoryTitle\n\n   \n  Alice and Bob  \nmore\n:: Start\nHi.\n")
	if s.Title != "Alice and Bob" {
		t.Errorf("title %q", s.Title)
	}
}

// A link whose text starts with the word "delay" but isn't one is an
// ordinary link, and the checker notes it.
func TestDelayWordLink(t *testing.T) {
	s := parse(t, ":: Start\nAlice waits.\n[[Delay the launch|Wait]]\n:: Wait\nBob waits too.\n")
	if r := render(t, s, "Start", Vars{}); r.Next != "Wait" || r.Delay != 0 {
		t.Errorf("render %+v", r)
	}
	if got := strings.Join(Check(s), "\n"); !strings.Contains(got, `a link starting "delay" that isn't a delay`) {
		t.Errorf("check: %s", got)
	}
	if got := Check(parse(t, ":: Start\n[[Delayed|Wait]]\n:: Wait\nok\n")); len(got) != 0 {
		t.Errorf("a word that only starts with delay: %q", got)
	}
}

// _name is a temporary variable, apart from $name, forgotten when the
// next passage is entered and never kept in Vars.
func TestTempVars(t *testing.T) {
	s := parse(t, ":: Start\n<<set _n = 2; $n = 5>><<set _n += 1>>Alice has _n: <<print _n>>, Bob $n.\n<<if _n is 3>>temp<<endif>>\n[[Next]]\n:: Next\nNow <<= _n>> and $n.\n")
	v := Vars{}
	if r := render(t, s, "Start", v); !slices.Equal(r.Lines, []string{"Alice has _n: 3, Bob 5.", "temp"}) {
		t.Errorf("lines %q", r.Lines)
	}
	if len(v) != 1 || v["n"] != 5.0 {
		t.Errorf("vars %v", v)
	}
	if r := render(t, s, "Next", v); !slices.Equal(r.Lines, []string{"Now 0 and 5."}) {
		t.Errorf("next passage %q", r.Lines)
	}
	if got := strings.Join(Check(s), "\n"); strings.Contains(got, "never set") {
		t.Errorf("check: %s", got)
	}
}

// "!" and "not" bind tighter than comparisons, as in JavaScript; "is
// not" is still "!=".
func TestNot(t *testing.T) {
	for src, want := range map[string]bool{
		"!$a == 1":      true, // (!0) == 1
		"not $b == 1":   false,
		"!($a == 1)":    true,
		"not $a and $b": true,
		"$b is not 1":   false,
		"$b is not 2":   true,
		"$b isnot 2":    true,
		"!$a + 1 == 2":  true,
		"not not $b":    true,
	} {
		c, err := ParseCond(src)
		if err != nil {
			t.Errorf("%q: %v", src, err)
			continue
		}
		if got := c.True(Vars{"a": 0.0, "b": 1.0}); got != want {
			t.Errorf("%q is %v", src, got)
		}
	}
	if _, err := ParseCond("$b is notable"); err == nil {
		t.Error("a word starting not was read as not")
	}
}

// A "|" after the last choice on a line is dropped, as is one alone.
func TestTrailingBar(t *testing.T) {
	s := parse(t, ":: Start\nPick one: <<choice [[Alice|A]]>> | <<choice [[Bob|B]]>> |\n:: A\na\n:: B\nb\n")
	if r := render(t, s, "Start", Vars{}); !slices.Equal(r.Lines, []string{"Pick one:"}) || len(r.Choices) != 2 {
		t.Errorf("render %+v", r)
	}
}

// <br> breaks the line, <hr> is dropped, a paired tag is bold and a
// tag alone is left as written.
func TestTags(t *testing.T) {
	s := parse(t, ":: Start\nAlice<br>Bob<BR/>and <green>quiet <<print 1>></green> <Bob>\n<hr>\nend\n")
	want := []string{"Alice", "Bob", "and **quiet 1** <Bob>", "end"}
	if r := render(t, s, "Start", Vars{}); !slices.Equal(r.Lines, want) {
		t.Errorf("lines %q\nwant %q", r.Lines, want)
	}
}

// The checker reports a macro split across lines, a second <<else>>, an
// <<elseif>> after <<else>>, and a passage looping straight to itself.
func TestCheckMore(t *testing.T) {
	s := parse(t, `:: Start
<<if $x is 1>>a<<else>>b<<else>>c<<endif>>
<<if $x is 2>>a<<else>>b<<elseif $x is 3>>c<<endif>>
<<if $x is 4>>a<<elseif $x is 5>>b<<else>>c<<endif>>
<<set $x =
1>>
[[Loop]]
:: Loop
Alice again.
[[Loop]]
:: Wait
[[delay 1m|Wait]]
`)
	got := strings.Join(Check(s), "\n")
	for _, want := range []string{
		`line 5 has a "<<" with no ">>"`,
		`a second <<else>> in one <<if>>`,
		`an <<elseif>> after <<else>>`,
		`"Loop": its one link leads straight back to it`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if strings.Count(got, "<<else>>") != 2 || strings.Contains(got, `"Wait": its one link`) {
		t.Errorf("too many:\n%s", got)
	}
}

// Links out of StoryInit are not followed: a passage only it links to is
// unreachable.
func TestInitLinks(t *testing.T) {
	s := parse(t, ":: StoryInit\n<<set $n = 1>>[[Hidden]]\n:: Start\nHi, Alice.\n:: Hidden\nBob.\n")
	if r := s.Reachable(); r["Hidden"] || !r["StoryInit"] || !r["Start"] {
		t.Errorf("reachable %v", r)
	}
	if got := strings.Join(Check(s), "\n"); !strings.Contains(got, `"Hidden": no path from Start`) {
		t.Errorf("check: %s", got)
	}
}

// A render error's Kind names neither the passage nor the macro.
func TestErrorKind(t *testing.T) {
	s := parse(t, ":: Alice's room\n<<if $x ++>>a<<endif>>\n")
	_, err := s.Render(s.Passages["Alice's room"], Vars{}, nil)
	var e *Error
	if !errors.As(err, &e) || e.Kind != "a bad expression" || !strings.Contains(err.Error(), "Alice's room") {
		t.Errorf("error %v", err)
	}
}

// A StoryCheckpoints link to Start gives it its label, in place of
// "Start of Story"; the first such link wins, and a bare one doesn't.
func TestCheckpointsStartLabel(t *testing.T) {
	for src, want := range map[string]string{
		":: StoryCheckpoints\n[[Start]]\n[[Day two|Two]]\n":                         "Start of Story",
		":: StoryCheckpoints\n[[Morning|Start]]\n[[Day two|Two]]\n[[Dawn|Start]]\n": "Morning",
	} {
		s := parse(t, ":: Start\nHello, Alice. [[Two]]\n:: Two\nBye, Bob.\n"+src)
		if got := fmt.Sprint(s.Checkpoints); got != fmt.Sprint([]Link{{Text: want, Target: "Start"}, {Text: "Day two", Target: "Two"}}) {
			t.Errorf("%q: %s", src, got)
		}
	}
}

// A speaker's paired tag is bold and <i> paired is italics, as an app
// showing the story as HTML shows them; <i> a passage doesn't close is
// left as written.
func TestSpeakerTagsAndItalics(t *testing.T) {
	s := parse(t, ":: Start\n<alice>Hi, I'm <i>here</i>.</alice>\n<bob>Bob too.</bob>\n:: Other\nan <I>odd</I> one, <em>yes</em>\n:: Lone\nPlain <i> left.\n")
	want := []string{"**Hi, I'm _here_.**", "**Bob too.**"}
	if r := render(t, s, "Start", Vars{}); !slices.Equal(r.Lines, want) {
		t.Errorf("lines %q\nwant %q", r.Lines, want)
	}
	if r := render(t, s, "Other", Vars{}); !slices.Equal(r.Lines, []string{"an _odd_ one, _yes_"}) {
		t.Errorf("lines %q", r.Lines)
	}
	if r := render(t, s, "Lone", Vars{}); !slices.Equal(r.Lines, []string{"Plain <i> left."}) {
		t.Errorf("lines %q", r.Lines)
	}
}

// A "^" in a link's text ends what its button shows; the rest is the
// reply said once it is picked. In a delay's link the rest is its busy
// line, shown in brackets.
func TestCaretLinks(t *testing.T) {
	s := parse(t, `:: Start
Alice asks.
[[Yes^Yes, Alice, I will.|A]] | [[No|B]]
:: A
Alice is off.
[[delay 2h^Alice is busy|B]]
:: B
Bob waits.
[[delay 420s|C]]
:: C
[[a^b]]
`)
	r := render(t, s, "Start", Vars{})
	if len(r.Choices) != 2 || r.Choices[0].Text != "Yes" || r.Choices[0].Reply != "Yes, Alice, I will." || r.Choices[0].Said() != "Yes, Alice, I will." ||
		r.Choices[1].Text != "No" || r.Choices[1].Reply != "" || r.Choices[1].Said() != "No" || !slices.Equal(r.Lines, []string{"Alice asks."}) {
		t.Errorf("choices: %+v", r)
	}
	if r := render(t, s, "A", Vars{}); r.Delay != 2*time.Hour || r.Next != "B" || !r.OwnBusy || !slices.Equal(r.Lines, []string{"Alice is off.", "[Alice is busy]"}) {
		t.Errorf("labelled delay: %+v", r)
	}
	if r := render(t, s, "B", Vars{}); r.Delay != 7*time.Minute || r.OwnBusy || !slices.Equal(r.Lines, []string{"Bob waits."}) {
		t.Errorf("delay: %+v", r)
	}
	if r := render(t, s, "C", Vars{}); r.Next != "a^b" {
		t.Errorf("a link with no text of its own is not cut: %+v", r)
	}
	if got := strings.Join(Check(s), "\n"); !strings.Contains(got, `a link to "a^b"`) {
		t.Errorf("check: %q", got)
	}
}

// null is 0, as a variable never set is.
func TestNull(t *testing.T) {
	s := parse(t, ":: Start\n<<set $a = 1>><<set $a = null>>Alice has $a.\n<<if $b is null>>Bob has none.<<endif>>\n")
	if r := render(t, s, "Start", Vars{}); !slices.Equal(r.Lines, []string{"Alice has 0.", "Bob has none."}) {
		t.Errorf("lines %q", r.Lines)
	}
}

// [[either(A, B)]] goes to one of them at random; the checker and
// Reachable see each.
func TestEitherLink(t *testing.T) {
	s := parse(t, ":: Start\nAlice flips a coin.\n[[either(Heads, 'Tails')]]\n:: Heads\nBob wins.\n:: Tails\nAlice wins.\n")
	got := map[string]bool{}
	for range 200 {
		r := render(t, s, "Start", Vars{})
		got[r.Next] = true
	}
	if len(got) != 2 || !got["Heads"] || !got["Tails"] {
		t.Errorf("went to %v", got)
	}
	if c := Check(s); len(c) != 0 {
		t.Errorf("check: %q", c)
	}
	if r := s.Reachable(); !r["Heads"] || !r["Tails"] {
		t.Errorf("reachable: %v", r)
	}
	if c := Check(parse(t, ":: Start\n[[either(Heads, Nowhere)]]\n:: Heads\nend\n")); len(c) != 1 || !strings.Contains(c[0], `"Nowhere"`) {
		t.Errorf("check: %q", c)
	}
}

// An <<if>> with no <<endif>> ends with its passage; the checker reports it.
func TestOpenIf(t *testing.T) {
	s := parse(t, ":: Start\n<<if $a is 1>>Alice.<<else>>Bob.\n[[End]]\n:: End\nbye\n")
	if r := render(t, s, "Start", Vars{"a": 1.0}); !slices.Equal(r.Lines, []string{"Alice."}) || r.Next != "" || !r.End {
		t.Errorf("a is 1: %+v", r)
	}
	if r := render(t, s, "Start", Vars{}); !slices.Equal(r.Lines, []string{"Bob."}) || r.Next != "End" {
		t.Errorf("a unset: %+v", r)
	}
	if got := strings.Join(Check(s), "\n"); !strings.Contains(got, "an <<if>> with no <<endif>>") {
		t.Errorf("check: %s", got)
	}
}

// A line starting "//" is a comment: it shows nothing, and the lines
// keep their numbers.
func TestCommentLines(t *testing.T) {
	s := parse(t, ":: Start\nAlice.\n  // a note for Bob <<set $x = 1>>\nBob, see http://example.com // not a comment\n<<if $x is 1>>set<<endif>>\n")
	if r := render(t, s, "Start", Vars{}); !slices.Equal(r.Lines, []string{"Alice.", "Bob, see http://example.com // not a comment"}) {
		t.Errorf("lines %q", r.Lines)
	}
}
