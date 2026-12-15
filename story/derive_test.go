package story

import (
	"strings"
	"testing"
)

// TestReadStringsXML: an Android strings file's strings are read by name,
// with the text of the elements in them, their escapes, quotes and
// spaces read as Android does.
func TestReadStringsXML(t *testing.T) {
	m, err := ReadStrings("strings_en.xml", strings.NewReader(`<?xml version="1.0" encoding="utf-8"?>
<resources><string name="a">Bob\'s \"gate\"\nNext</string><string name="b">"  Alice &amp; Bob  "</string>
<string name="c"> Bob  <b>waits</b>\n
  \u00e9 </string></resources>`))
	if err != nil || m["a"] != "Bob's \"gate\"\nNext" || m["b"] != "  Alice & Bob  " || m["c"] != "Bob waits\n é" {
		t.Errorf("%q, %v", m, err)
	}
	if _, err := ReadStrings("strings_en.xml", strings.NewReader("<resources>")); err == nil {
		t.Error("a broken file read")
	}
}

// TestUnstamped: a title's build stamp, a last word of six or more
// digits, is cut; a shorter number is the title's own.
func TestUnstamped(t *testing.T) {
	for in, want := range map[string]string{"Alice at the Gate 240101": "Alice at the Gate", "Apollo 13": "", "Bob 2019": "", "123456": ""} {
		if got, ok := Unstamped(in); ok != (want != "") || ok && got != want {
			t.Errorf("%q: %q, %v", in, got, ok)
		}
	}
}

// TestParseLayered: a derived layer's passages replace the story's, and
// an add-on's theirs; the add-on's title wins over the layer's, the
// layer's over the story's, and check names the layer of a passage, but
// not for one the story has twice, which it replaced.
func TestParseLayered(t *testing.T) {
	src := ":: StoryTitle\nAlice 240101\n\n:: StoryTitle\nBob\n\n:: Start\nHi.\n[[Bye]]\n\n:: Bye\nBye.\n"
	layer := ":: StoryTitle\nAlice\n\n:: StoryBusy\n[Bob is busy]\n\n:: StoryCheckpoints\n[[Bye|Nowhere]]\n"
	s, err := ParseLayered(strings.NewReader(src), "x", strings.NewReader(layer))
	if err != nil || s.Title != "Alice" || s.Busy == nil || s.Busy.File != DerivedFile {
		t.Fatalf("%v, %+v", err, s)
	}
	if got := strings.Join(Check(s), "\n"); !strings.Contains(got, `derived line 7, "StoryCheckpoints"`) ||
		!strings.Contains(got, `"StoryTitle": defined more than once`) || strings.Contains(got, `derived line 1`) {
		t.Errorf("check %q", got)
	}
	s, _ = ParseLayered(strings.NewReader(src), "x", strings.NewReader(layer), strings.NewReader(":: StoryTitle\nAlice's Own\n\n:: StoryBusy\n[Away]\n"))
	if s.Title != "Alice's Own" || s.Busy.Body != "[Away]" {
		t.Errorf("with an add-on: %q, %q", s.Title, s.Busy.Body)
	}
}

// TestWaypointsTitle: a StoryTitle waypoint nothing leads to, one text
// entry of a string, is the story's title; an add-on's still wins.
func TestWaypointsTitle(t *testing.T) {
	w := wps{wp("Start", text("Hi."), theEnd), wp("StoryTitle", text("Alice's Garden"))}
	if s := parseWP(t, w, "[]"); s.Title != "Alice's Garden" {
		t.Errorf("title %q", s.Title)
	}
	if s := parseWP(t, w, "[]", ":: StoryTitle\nBob's Garden\n"); s.Title != "Bob's Garden" {
		t.Errorf("with an add-on: %q", s.Title)
	}
}

// TestSamePassage: lines are the same with their verbatim marks, at
// either end or within, or without; checkpoints the same with Start
// labelled as with no label, or not at all, but not labelled otherwise.
func TestSamePassage(t *testing.T) {
	for _, c := range []struct {
		name, a, b string
		same       bool
	}{
		{"StoryBusy", "<<if $met is 1>>" + verbatimMarks[:1] + "[Alice is busy]" + verbatimMarks[1:] + "<<else>>[Bob is busy]<<endif>>",
			"<<if $met is 1>>[Alice is busy]<<else>>[Bob is busy]<<endif>>", true},
		{"StoryBusy", "[Alice is busy]", "[Bob is busy]", false},
		{"StoryCheckpoints", "[[" + startLabel + "|Start]]\n[[At the gate|Gate]]", "[[At the gate|Gate]]", true},
		{"StoryCheckpoints", "[[Back home|Start]]\n[[At the gate|Gate]]", "[[At the gate|Gate]]", false},
	} {
		if got := SamePassage(c.name, c.a, c.b); got != c.same {
			t.Errorf("%s %q, %q: %v", c.name, c.a, c.b, got)
		}
	}
}
