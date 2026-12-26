package story

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// TestLineCode: a line's code is the same however its words are said,
// and differs where what it does would.
func TestLineCode(t *testing.T) {
	for _, c := range []struct {
		a, b  string
		same  bool
		words bool // whether a says anything
	}{
		{"Tea, Bob?", "Tee, Bob?", true, true},
		{"...", "…", true, false},
		{"[[Garden]]", "[[Garten|Garden]]", true, false},
		{"<<choice [[Garden]]>>", "<<choice [[Garten|Garden]]>>", true, true},
		{"[[Go|A]] | [[Stay|B]]", "[[Geh|A]] | [[Bleib|B]]", true, true},
		{"[[Go|A]] | [[Stay|B]]", "[[Bleib|B]] | [[Geh|A]]", false, true},
		{"[[Go|A]] | [[Stay|B]]", "[[Geh|A]] [[Bleib|B]]", false, true},
		{"[[Go|A]]", "[[Geh|A2]]", false, true},
		{"[[Go^I go|A]]", "[[Geh^Ich gehe|A]]", true, true},
		{"[[delay 13m|A]]", "[[delay 13m|A]]", true, false},
		{"[[delay 13m|A]]", "[[delay 17m|A]]", false, false},
		{"[[delay 13h^Bob is away|A]]", "[[delay 13h^Bob ist weg|A]]", true, true},
		{"[[delay 13h^Bob is away|A]]", "[[delay 13h|A]]", false, true},
		{"[[delay 35s^Bob is away]]", "[[delay 35s^Bob ist weg]]", true, true},
		{"[[Go|A]] | [[Stay|B]]", "[[Geh|A]] | oder [[Bleib|B]]", false, true},
		{"[[Go|A]] or [[Stay|B]]", "[[Geh|A]] [[Bleib|B]]", false, true},
		{"game_over", "Spiel vorbei", false, false},
		{"All done", "Game_Over", false, true},
		{`<<print "Yes, Bob">>`, `<<print "Er sagt \"ja\" zu Bob">>`, false, true},
		{`<<textinput $n "[[Name|A]]" "I am $n">>`, `<<textinput $n "[[Name|A]]" "Ich bin \"$n\"">>`, false, true},
		{`<<textinput $n "[[Name|A]]" "I am $n">>`, `<<textinput $n "[[Name|A]]" 'Ich bin $n'>>`, false, true},
		{`<<textinput $n [[Name|A]] "I am $n">>`, `<<textinput $n [[Dein Name|A]] "Ich bin $n">>`, true, true},
		{"Hi $name, it is $day.", "Es ist $day, $name.", true, true},
		{"Hi $name.", "Hallo.", false, true},
		{"<<if $a>>Hi $name<<else>>Hi<<endif>>", "<<if $a>>Ho<<else>>Ho $name<<endif>>", false, true},
		{"<<if $a>>Hi<<endif>>", "<<if $b>>Ho<<endif>>", false, true},
		{`<<print either("one", "two")>> left`, `noch <<print either("eins", "zwei")>>`, true, true},
		{`<<print $n>>`, `<<print $m>>`, false, false},
		{`<<set $a = "x">>`, `<<set $a = "y">>`, false, false},
		{`<<textinput $n "[[Name?|A]]" "I am">>`, `<<textinput $n "[[Dein Name?|A]]" "Ich bin">>`, true, true},
		{"<bob>Hi</bob> <i>there</i>", "<bob>Hallo</bob>", true, true},
		{"<bob>Hi</bob>", "<alice>Hi</alice>", false, true},
	} {
		a, words := LineCode(c.a, false)
		b, _ := LineCode(c.b, false)
		if slices.Equal(a, b) != c.same || words != c.words {
			t.Errorf("%q %q, %q %q: words %v", c.a, a, c.b, b, words)
		}
	}
	// a chat story has no end marker of the apps'
	a, words := LineCode("game_over", true)
	if b, _ := LineCode("Spiel vorbei", true); !words || !slices.Equal(a, b) {
		t.Errorf("in a chat story: %q, %q: words %v", a, b, words)
	}
}

// TestSourceLines: the lines are where the parsed passages have them.
func TestSourceLines(t *testing.T) {
	src := "\ufefflost\n:: A [tag]\r\n  one  \r\n\r\n// no\r\ntwo\n::B\nx\n:: A\nthree\n::\nnone\n:: C\nlast"
	got := map[string][]string{}
	for p, ls := range SourceLines([]byte(src)) {
		got[p] = nil
		for _, l := range ls {
			got[p] = append(got[p], src[l.Start:l.End])
		}
	}
	want := map[string][]string{"A": {"three"}, "B": {"x"}, "C": {"last"}}
	if !maps.EqualFunc(got, want, slices.Equal) {
		t.Errorf("%q", got)
	}
}

// TestStringsXML: strings written are read back as they are.
func TestStringsXML(t *testing.T) {
	want := map[string]string{"a": `  Bob's "tea" \n & <b>  two`, "b": "one\ntwo\tthree", "c&d": "你好", "e": ""}
	got, err := ReadStrings("strings_xx.xml", strings.NewReader(string(StringsXML(want))))
	if err != nil || !maps.Equal(got, want) {
		t.Errorf("%q %v", got, err)
	}
}

// TestShownVars: the words a line sets a variable to are a translation's
// to change only where the story does nothing but show the variable.
func TestShownVars(t *testing.T) {
	src := ":: StoryTitle\nPicnic\n\n:: StorySettings\nsnack: $kite\n\n:: Start\n" +
		`<<if $rain>><<set $drink = "tea">><<else>><<set $drink to 'juice'>><<endif>>` + "\n" +
		`<<set $cake = "plum">><<set $hat = "red">><<set $game = "chess">><<set $kite = "blue">><<set $n = 2>><<set $jam = "fig">><<set $sky = "grey">>` + "\n" +
		"Alice has $drink, <<$drink>> and <<print $drink>>, $cake, $hat and $game.\n" +
		`<<if $cake is "plum">>Bob smiles.<<endif>><<if hat is "red">>He waves.<<endif>><<set $lunch = $game + "!">>` + "\n" +
		"<<choice [[What drink is it?|Start]]>> | <<choice [[$jam|Start]]>>\n"
	shown := ShownVars([]byte(src))
	if len(shown) != 1 || !shown["drink"] {
		t.Fatal(shown)
	}
	for _, c := range []struct {
		a, b        string
		same, words bool
	}{
		{`<<if $rain>><<set $drink = "tea">><<endif>>`, `<<if $rain>><<set $drink = "Tee">><<endif>>`, true, true},
		{`<<set $drink to 'juice'>>`, `<<set $drink to 'Saft'>>`, true, true},
		{`<<set $drink = "tea">>`, `<<set $drink = "$n">>`, false, true},
		{`<<set $drink = "tea">>`, `<<set $drink = "<bob>">>`, false, true},
		{`<<set $drink = "tea">>`, `<<set $drink = "">>`, false, true},
		{`<<set $drink = "tea">>`, `<<set $drink = $cake>>`, false, true},
		{`<<set $drink = "tea">>`, `<<set $cake = "tea">>`, false, true},
		{`<<set $cake = "plum">>`, `<<set $cake = "Pflaume">>`, false, false},
		{`<<set $drink = "tea", $n = 3>>`, `<<set $drink = "Tee", $n = 3>>`, false, false},
	} {
		a, words := LineCodeShown(c.a, shown, false)
		b, _ := LineCodeShown(c.b, shown, false)
		if slices.Equal(a, b) != c.same || words != c.words {
			t.Errorf("%q %q, %q %q: words %v", c.a, a, c.b, b, words)
		}
	}
}

// A line's code can leave out a variable it only shows, and nothing else.
func TestCodeFits(t *testing.T) {
	for _, c := range []struct {
		was, text string
		fits      bool
	}{
		{"The <<$lamp>> lamp, $n times.", "Die Lampe, $n Mal.", true},
		{"The <<$lamp>> lamp, $n times.", "$n Mal <<$lamp>>.", true},
		{"The <<print $lamp>> lamp.", "Die Lampe.", true},
		{"<<if $a>>The <<$lamp>> lamp.<<endif>> $n", "<<if $a>>Die Lampe.<<endif>> $n", true},
		{"The lamp.", "Die Lampe <<$lamp>>.", false},
		{"$lamp", "$lamp $lamp", false},
		{"<<$lamp>><<if $a>>On<<endif>>", "<<if $a>><<$lamp>> an<<endif>>", false},
		{"<<print $n + 1>> lamps", "Lampen", false},
		{"<<if $a>>On<<endif>>", "An", false},
		{"[[On|Two]] | [[Off|Three]]", "[[An|Two]]", false},
		{"<<set $n = 1>>On", "An", false},
	} {
		was, _ := LineCode(c.was, false)
		text, _ := LineCode(c.text, false)
		if CodeFits(was, text) != c.fits {
			t.Errorf("%q %q, %q %q: not %v", c.was, was, c.text, text, c.fits)
		}
	}
}
