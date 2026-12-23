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
		a, words := LineCode(c.a)
		b, _ := LineCode(c.b)
		if slices.Equal(a, b) != c.same || words != c.words {
			t.Errorf("%q %q, %q %q: words %v", c.a, a, c.b, b, words)
		}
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
