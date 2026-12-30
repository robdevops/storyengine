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

// A derived StoryTitle is the title, and the checker says so where the
// story itself defines its title twice, pointing at its second one.
func TestTitleTwiceDerived(t *testing.T) {
	s, err := ParseLayered(strings.NewReader(":: StoryTitle\nFirst\n:: Start\nHi.\n:: StoryTitle\nSecond\n"), "x",
		strings.NewReader(":: StoryTitle\nAlice's Own\n"))
	if err != nil {
		t.Fatal(err)
	}
	if s.Title != "Alice's Own" {
		t.Errorf("title %q", s.Title)
	}
	got := strings.Join(Check(s), "\n")
	if !strings.Contains(got, `line 5, "StoryTitle": defined more than once; the title is the one made from the package`) {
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

// Passages no path reaches are reported a block at a time: one line for
// each group linked among themselves, by where it starts and its size;
// CheckEach lists each passage.
func TestCheckBlocks(t *testing.T) {
	s := parse(t, `:: Start
Alice waits.
:: Lonely
Bob is alone.
:: Front door
[[Hall]]
:: Hall
[[Kitchen]] [[Garden]]
:: Kitchen
Bob cooks.
:: Back door
[[Garden]]
:: Garden
<<display "Shed">>
:: Shed
A shed.
:: Ping
[[Pong]]
:: Pong
[[Ping]]
`)
	got := Check(s)
	want := []string{
		`line 3, "Lonely": no path from Start reaches it`,
		`line 5, "Front door": no path from Start reaches it, nor the 5 other passages linked with it; nothing leads to 1 more of them either: "Back door"`,
		`line 17, "Ping": no path from Start reaches it, nor the 1 other passage linked with it; each is led to by another of them, in a loop`,
	}
	var lines []string
	for _, l := range got {
		if strings.Contains(l, "no path from") {
			lines = append(lines, l)
		}
	}
	if !slices.Equal(lines, want) {
		t.Errorf("blocks:\n%s\nwant:\n%s", strings.Join(lines, "\n"), strings.Join(want, "\n"))
	}
	each := strings.Join(CheckEach(s), "\n")
	if n := strings.Count(each, "no path from"); n != 9 || strings.Contains(each, "linked with it") {
		t.Errorf("each: %d lines:\n%s", n, each)
	}
	// One root leading to the rest; more roots than a line names.
	s = parse(t, ":: Start\nHi.\n:: Alice\n[[Bob]] [[Carol]]\n:: Bob\n[[Carol]]\n:: Carol\nEnd.\n")
	if got := strings.Join(Check(s), "\n"); got != `line 3, "Alice": no path from Start reaches it, nor the 2 other passages linked with it` {
		t.Errorf("one root: %s", got)
	}
	var b strings.Builder
	b.WriteString(":: Start\nHi.\n")
	for i := range 8 {
		fmt.Fprintf(&b, ":: Bob %d\n[[Hub]]\n", i)
	}
	b.WriteString(":: Hub\nAlice.\n")
	s = parse(t, b.String())
	if got := strings.Join(Check(s), "\n"); !strings.HasSuffix(got, `"Bob 0": no path from Start reaches it, nor the 8 other passages linked with it; nothing leads to 7 more of them either: "Bob 1", "Bob 2", "Bob 3", "Bob 4", "Bob 5" and 2 more`) {
		t.Errorf("many roots: %s", got)
	}
	// Blocks come in the order of the passage each line names, so a block
	// whose root is late in the file comes after one that starts earlier.
	s = parse(t, ":: Start\nHi.\n:: Cellar\nDark.\n:: Attic\nBob.\n:: Stairs\n[[Cellar]]\n")
	want = []string{
		`line 5, "Attic": no path from Start reaches it`,
		`line 7, "Stairs": no path from Start reaches it, nor the 1 other passage linked with it`,
	}
	if got := Check(s); !slices.Equal(got, want) {
		t.Errorf("order:\n%s", strings.Join(got, "\n"))
	}
	// A part made at a pause is not counted as a passage of its own.
	s = parse(t, ":: Start\nHi.\n:: Bob\nBob waits.\n[[delay 4m]]\n[[Carol]]\n:: Carol\nAlice.\n")
	if got := strings.Join(Check(s), "\n"); got != `line 3, "Bob": no path from Start reaches it, nor the 1 other passage linked with it` {
		t.Errorf("pause: %s", got)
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
	if r := render(t, s, "Next", v); !slices.Equal(r.Lines, []string{"Now  and 5."}) { // a variable never set prints as nothing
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
	if c, err := ParseCond("$b is notable"); err != nil || !c.True(Vars{"b": "notable"}) {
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
		`"Loop": an infinite loop, with no choice, question, ending or [if] to lead out of it: Loop → Loop`,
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
		":: StoryCheckpoints\n[[Start|Start]]\n[[Day two|Two]]\n":                   "Start", // its text written apart: kept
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
	s.Ends = []Link{{Target: "A"}}
	if r := render(t, s, "A", Vars{}); r.OwnBusy || !slices.Equal(r.Lines, []string{"Alice is off."}) {
		t.Errorf("a listed ending's delay: %+v", r)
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

// Tags StorySpeakers names are speakers: a line in one, or in one left
// open by a line before, is shown after the speaker's name. Other tags
// paired in the passage stay bold, and without StorySpeakers every tag
// is.
func TestSpeakerTags(t *testing.T) {
	s := parse(t, `:: StorySpeakers
alice: Alice
Bob : Bobby
nobody:

:: Start
<alice>Hi, Bob.</alice>
<red>All quiet.</red>
Plain words.
<BOB>Two
lines</BOB>
After.
<alice>Left open
`)
	r := render(t, s, "Start", Vars{})
	want := []string{"**Alice:** Hi, Bob.", "**All quiet.**", "Plain words.", "**Bobby:** Two", "**Bobby:** lines", "After.", "**Alice:** Left open"}
	if !slices.Equal(r.Lines, want) || !r.End {
		t.Errorf("%q", r.Lines)
	}
	if s.Speakers["nobody"] != "" || len(s.Speakers) != 2 {
		t.Errorf("speakers %q", s.Speakers)
	}
	plain := parse(t, ":: Start\n<alice>Hi, Bob.</alice>\n")
	if r := render(t, plain, "Start", Vars{}); !slices.Equal(r.Lines, []string{"**Hi, Bob.**"}) {
		t.Errorf("no speakers: %q", r.Lines)
	}
}

// A line StoryEndMarker names is never shown: the story ends at its
// passage, unless a link taken before it goes on, and a link after it is
// not taken. A passage with no link before it is an ending.
func TestEndMarker(t *testing.T) {
	src := `:: StoryEndMarker
THE END

:: Start
<<if $bonus is 1>>[[Epilogue]]<<else>>Bye, Bob.<<endif>>
See you, Alice.
<i>the end</i>
[[Start]]

:: Epilogue
Years later.
`
	s := parse(t, src)
	if r := render(t, s, "Start", Vars{}); !slices.Equal(r.Lines, []string{"Bye, Bob.", "See you, Alice."}) || !r.End {
		t.Errorf("no bonus: %+v", r)
	}
	if r := render(t, s, "Start", Vars{"bonus": 1.0}); !slices.Equal(r.Lines, []string{"See you, Alice."}) || r.Next != "Epilogue" || r.End {
		t.Errorf("bonus: %+v", r)
	}
	// Start ends only where its branch takes no link: playing shows that.
	if e := s.Endings(); !slices.Equal(e, []string{"Epilogue"}) {
		t.Errorf("endings %q", e)
	}
	last := parse(t, ":: StoryEndMarker\nTHE END\n\n:: Start\nBye.\nThe End\n[[Start]]\n")
	if e := last.Endings(); !slices.Equal(e, []string{"Start"}) {
		t.Errorf("a link after the marker: endings %q", e)
	}
	// The apps' own marker needs no StoryEndMarker: a line that is only
	// those two words as one, or joined by an underscore, or as Korean
	// writes them, case, spaces, bold and italics aside.
	for _, line := range []string{"GAME" + "OVER", "**Game" + "Over**", "_game_" + "over_", "게임" + "오버", "게임  오버"} {
		g := parse(t, ":: Start\nBye, Bob.\n"+line+"\n[[Start]]\n")
		if r := render(t, g, "Start", Vars{}); !slices.Equal(r.Lines, []string{"Bye, Bob."}) || !r.End {
			t.Errorf("%q: %+v", line, r)
		}
	}
	if r := render(t, parse(t, ":: Start\nIt is game over, Bob.\n"), "Start", Vars{}); len(r.Lines) != 1 {
		t.Errorf("in a sentence: %+v", r)
	}
	// Without StoryEndMarker, the line is a line.
	s = parse(t, strings.SplitN(src, "\n\n", 2)[1])
	if r := render(t, s, "Start", Vars{}); len(r.Lines) != 3 || r.Next != "Start" {
		t.Errorf("no marker: %+v", r)
	}
}

// A passage whose links are all in an <<if>> with no <<else>> ends the
// story when none is taken, but isn't one of the endings found by
// reading, as its conditions may never all be false.
func TestEndingsInBranches(t *testing.T) {
	s := parse(t, `:: Start
[[Maybe]] | [[End]]

:: Maybe
<<if $a is 1>>[[Go on|End]] | [[Stay|End]]
<<elseif $a is 2>>[[End]]
<<endif>>

:: End
Bye.
`)
	if e := s.Endings(); !slices.Equal(e, []string{"End"}) {
		t.Errorf("endings %q", e)
	}
	if r := render(t, s, "Maybe", Vars{}); !r.End {
		t.Errorf("Maybe: %+v", r)
	}
}

// A "[[" with no "]]" on its line is dropped, and what follows it on that
// line; the checker says so.
func TestBrokenLink(t *testing.T) {
	s := parse(t, ":: Start\nReady, Alice?\n[[Yes|A]] | [[No^Not yet|B\nMore.\n\n:: A\nGo.\n\n:: B\nWait.\n")
	r := render(t, s, "Start", Vars{})
	if !slices.Equal(r.Lines, []string{"Ready, Alice?", "More."}) || r.Next != "A" {
		t.Errorf("%+v", r)
	}
	if p := Check(s); !slices.ContainsFunc(p, func(x string) bool { return strings.Contains(x, `line 3 has a "[[" with no "]]"`) }) {
		t.Errorf("problems %q", p)
	}
}

// With StorySettings' "choices: joined", only links joined by "|" on one
// line are a choice: a link alone goes straight on, the first one taken
// winning.
func TestJoinedChoices(t *testing.T) {
	src := `:: StorySettings
undo: off
choices: joined

:: Start
<<if $a is 1>>[[Alice]]<<endif>>
Who's there?
[[Bob]]

:: Ask
Left or right?
[[Go left|Alice]] | [[Go right^Right it is|Bob]]

:: Jump
[[Alice]]
[[Go left|Alice]] | [[Go right|Bob]]

:: Alice
Hi.

:: Bob
Hey.
`
	s := parse(t, src)
	if !s.Joined {
		t.Fatal("not joined")
	}
	if r := render(t, s, "Start", Vars{"a": 1.0}); r.Next != "Alice" || r.Choices != nil || !slices.Equal(r.Lines, []string{"Who's there?"}) {
		t.Errorf("a=1: %+v", r)
	}
	if r := render(t, s, "Start", Vars{}); r.Next != "Bob" || r.Choices != nil {
		t.Errorf("a=0: %+v", r)
	}
	if r := render(t, s, "Ask", Vars{}); len(r.Choices) != 2 || r.Choices[1].Reply != "Right it is" || !slices.Equal(r.Lines, []string{"Left or right?"}) {
		t.Errorf("joined: %+v", r)
	}
	if r := render(t, s, "Jump", Vars{}); r.Next != "Alice" || r.Choices != nil {
		t.Errorf("a jump first: %+v", r)
	}
	// Without the setting, two plain links are a choice.
	s = parse(t, strings.Replace(src, "choices: joined", "", 1))
	if r := render(t, s, "Start", Vars{"a": 1.0}); len(r.Choices) != 2 || s.Joined {
		t.Errorf("not joined: %+v", r)
	}
}

// A link's text and reply show tags as a line does: <i> is italics, a
// speaker's tag is dropped.
func TestLinkTags(t *testing.T) {
	s := parse(t, ":: StorySpeakers\nalice: Alice\n\n:: Start\n[[Nod^Nods <i>quietly</i> to Bob|A]] | [[<alice>Morning, Bob</alice>|A]]\n\n:: A\nBye.\n")
	r := render(t, s, "Start", Vars{})
	if len(r.Choices) != 2 || r.Choices[0].Reply != "Nods _quietly_ to Bob" || r.Choices[1].Text != "Morning, Bob" {
		t.Errorf("%+v", r.Choices)
	}
}

// A speaker's tag opened in a line names its speaker, over one left open
// by a line before; with none opened, the open one does.
func TestSpeakerOpenedWins(t *testing.T) {
	s := parse(t, ":: StorySpeakers\nalice: Alice\nbob: Bob\n\n:: Start\n<alice>Hello\n<bob>Hi</bob> there\nAgain.\n")
	r := render(t, s, "Start", Vars{})
	if want := []string{"**Alice:** Hello", "**Bob:** Hi there", "**Alice:** Again."}; !slices.Equal(r.Lines, want) {
		t.Errorf("%q", r.Lines)
	}
}

// An end marker in a speaker's tag is one, when played as when the
// endings are counted.
func TestEndMarkerSpoken(t *testing.T) {
	s := parse(t, ":: StorySpeakers\nalice: Alice\n\n:: StoryEndMarker\nFIN\n\n:: Start\n<alice>Bye, Bob.</alice>\n<alice>FIN</alice>\n")
	r := render(t, s, "Start", Vars{})
	if !slices.Equal(r.Lines, []string{"**Alice:** Bye, Bob."}) || !r.End {
		t.Errorf("%+v", r)
	}
	if e := s.Endings(); !slices.Equal(e, []string{"Start"}) {
		t.Errorf("endings %q", e)
	}
}

// A link after an end marker is never taken: the checker says so, and a
// passage only it leads to is one no path reaches.
func TestLinkAfterEndMarker(t *testing.T) {
	s := parse(t, ":: StoryEndMarker\nFIN\n\n:: Start\nBye, Bob.\nFIN\n[[Later]]\n\n:: Later\nAlice waits.\n")
	p := Check(s)
	has := func(sub string) bool {
		return slices.ContainsFunc(p, func(x string) bool { return strings.Contains(x, sub) })
	}
	if !has("a link after the end marker") || !has(`"Later": no path`) {
		t.Errorf("problems %q", p)
	}
	if e := s.Endings(); !slices.Equal(e, []string{"Start"}) {
		t.Errorf("endings %q", e)
	}
}

// MayEnd: an ending, or a passage whose links are all in branches; not
// one with a link outside them. A <<choice>> with no link is no link.
func TestMayEnd(t *testing.T) {
	s := parse(t, ":: Start\n<<if $a is 1>>[[B]]<<endif>>\n\n:: B\n[[C]]\n\n:: C\n<<choice>>Bye.\n")
	for name, want := range map[string]bool{"Start": true, "B": false, "C": true, "Nowhere": false} {
		if got := s.MayEnd(name); got != want {
			t.Errorf("MayEnd(%s) = %v", name, got)
		}
	}
	if e := s.Endings(); !slices.Equal(e, []string{"C"}) {
		t.Errorf("endings %q", e)
	}
}

// A speaker closed in a line is no longer open after it.
func TestSpeakerClosed(t *testing.T) {
	s := parse(t, ":: StorySpeakers\nalice: Alice\nbob: Bob\n\n:: Start\n<alice>Hello\nyou</alice> <bob>Hi</bob>\nAgain.\n")
	r := render(t, s, "Start", Vars{})
	if want := []string{"**Alice:** Hello", "**Bob:** you Hi", "Again."}; !slices.Equal(r.Lines, want) {
		t.Errorf("%q", r.Lines)
	}
}

// A "[[" inside a link is a broken link before it: the link starts at
// the last "[[", and the checker reports the other.
func TestDoubledLinkStart(t *testing.T) {
	s := parse(t, ":: Start\n[[[[Go|A]] | [[Stay|B]]\n\n:: Two\n[[Hi [[Wave|A]]\n[[Start]]\n\n:: A\nGo.\n\n:: B\nWait.\n")
	r := render(t, s, "Start", Vars{})
	if len(r.Choices) != 2 || r.Choices[0].Text != "Go" || r.Choices[1].Text != "Stay" || len(r.Lines) != 0 {
		t.Errorf("%+v", r)
	}
	if r := render(t, s, "Two", Vars{}); len(r.Choices) != 2 || r.Choices[0].Text != "Wave" || len(r.Lines) != 0 {
		t.Errorf("two: %+v", r)
	}
	n := 0
	for _, x := range Check(s) {
		if strings.Contains(x, `has a "[[" with no "]]"`) {
			n++
		}
	}
	if n != 2 {
		t.Errorf("problems %q", Check(s))
	}
}

// TestAfterEndPassage: StoryAfterEnd's lines between two delays are a
// post, after the delays before it added up; a delay that isn't one, or
// another link, is reported, and it is no passage of the story's.
func TestAfterEndPassage(t *testing.T) {
	s, err := Parse(strings.NewReader(":: Start\nHi.\n\n:: StoryAfterEnd\nNow.\n[[delay 0.5h]]\n[Bob waits.]\nStill.\n[[delay 2h]]\n[[delay 3h]]\n[Alice too.]\n[[delay soon]]\n[[Start]]\n"), "x")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, l := range s.AfterEnd {
		got = append(got, l.After.String()+" "+strings.ReplaceAll(l.Passage.Body, "\n", "|"))
	}
	want := []string{"0s Now.", "30m0s [Bob waits.]|Still.", "5h30m0s [Alice too.]|[[Start]]"}
	if !slices.Equal(got, want) {
		t.Errorf("posts %q, want %q", got, want)
	}
	ps := Check(s)
	if len(ps) != 2 || !strings.Contains(ps[0], "a delay") || !strings.Contains(ps[1], "a link that isn't a delay") {
		t.Errorf("check %q", ps)
	}
}
