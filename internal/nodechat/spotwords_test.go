package nodechat

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/story"
	"github.com/robdevops/storyengine/story/enginetest"
)

// spotsGraph is a chat where a picture is shown, then looked at for three
// things, then another for two.
func spotsGraph(word string) (*Game, Options) {
	var g graph
	g.ep.Contacts = map[string]Contact{"desk": {Class: "GenericContactSubStateWatcher"}}
	g.add(1, starts("a"), 2)
	g.add(1, Node{Kind: Callback, Flag: "desk", Arg: "first", Shows: []int{0}}, 3, 4, 5, -6)
	g.add(1, Node{Kind: Void, Arg: word}, 2)
	g.add(1, Node{Kind: Void, Arg: "fern"}, 2)
	g.add(1, Node{Kind: Void, Arg: "BO"}, 2)
	g.add(1, Node{Kind: Void}, 7)
	g.add(1, Node{Kind: Callback, Flag: "desk", Arg: "second", Shows: []int{1}}, 8, 9, -10)
	g.add(1, Node{Kind: Void, Arg: "moss"}, 7)
	g.add(1, Node{Kind: Void, Arg: "fern"}, 7)
	g.add(1, Node{Kind: Void}, 11)
	g.add(1, Node{Kind: Chapter})
	var media []Media
	for i := range 2 {
		media = append(media, Media{Kind: MediaPicture, Who: -1, Files: map[string]File{"": {Pic: Pic{ID: int64(i + 1)}}}})
	}
	return &Game{Episodes: []Episode{g.done()}, Media: media, People: []Person{{Ref: "al", Name: "Alice"}, {Ref: "bo", Name: "Bob"}}},
		Options{Text: func(s string) (string, bool) { return s, s != "" }, Lang: "en",
			Picture: func(p Pic) string { return fmt.Sprint("p", p.ID) }}
}

// TestSpotNames: a choice is a thing's name alone, a character's as the
// story has it or storyengine's own; one with none has its place among
// them, which stays as others are used up.
func TestSpotNames(t *testing.T) {
	word := slices.Sorted(maps.Keys(spotWords))[0]
	name := spotWords[word][0]
	g, o := spotsGraph(word)
	e, err := New(g, o)
	if err != nil {
		t.Fatal(err)
	}
	enginetest.Conformance(t, e, enginetest.Options{Seeds: 5})
	var state []byte
	target := story.EngineStart
	for _, want := range []string{name + " / Look at item 2 / Bob / Go on", "Look at item 2 / Bob / Go on"} {
		r, err := e.Step(state, target, nil)
		if err != nil {
			t.Fatal(err)
		}
		var choices []string
		for _, c := range r.Choices {
			choices = append(choices, c.Text)
		}
		if got := strings.Join(choices, " / "); got != want {
			t.Errorf("choices %q, want %q", got, want)
		}
		state, target = r.State, "\x01c0"
	}
}

// TestSpotWords: each name is there in every language, and its word is
// found however a graph writes it.
func TestSpotWords(t *testing.T) {
	for word, names := range spotWords {
		if len(names) != len(spotLangs) || slices.Contains(names, "") || word != strings.ToLower(word) {
			t.Errorf("%s: %q", word, names)
		}
	}
	g, o := spotsGraph("fern")
	for i, lang := range append(slices.Clone(spotLangs), "xx") {
		o.Lang = lang
		e, err := New(g, o)
		if err != nil {
			t.Fatal(err)
		}
		m := &machine{e: e, s: &state{}}
		for word, names := range spotWords {
			want := ""
			if i < len(names) {
				want = names[i]
			}
			if got := m.spotName(strings.ToUpper(word)); got != want {
				t.Errorf("%s in %s: %q, want %q", word, lang, got, want)
			}
		}
	}
}

// TestShownMoved: a play goes on where more media are read than when it was
// saved, and so have other numbers: a picture it has shown isn't posted
// again, and one it hasn't is, even with a number an old save kept.
func TestShownMoved(t *testing.T) {
	g, o := spotsGraph("fern")
	e, err := New(g, o)
	if err != nil {
		t.Fatal(err)
	}
	r, err := e.Step(nil, story.EngineStart, nil)
	if err != nil || len(r.Pictures) != 1 {
		t.Fatalf("%v, pictures %v", err, r.Pictures)
	}
	s, err := decode(r.State)
	if err != nil {
		t.Fatal(err)
	}
	s.set("\x02shown2", 1) // where the second picture is now

	more, _ := spotsGraph("fern")
	more.Media = append([]Media{{Kind: MediaStory, Who: -1}}, more.Media...)
	for i := range more.Episodes[0].Nodes {
		n := &more.Episodes[0].Nodes[i]
		for k := range n.Shows {
			n.Shows[k]++
		}
	}
	if e, err = New(more, o); err != nil {
		t.Fatal(err)
	}
	state := s.bytes()
	if _, exact, _, err := e.Carry(state); err != nil || !exact {
		t.Fatalf("exact %v, %v", exact, err)
	}
	var pics []string
	for _, pick := range []int{0, 2} { // a thing of the first, and on to the second
		r, err := e.Step(state, fmt.Sprintf("\x01c%d", pick), nil)
		if err != nil {
			t.Fatal(err)
		}
		pics, state = append(pics, slices.Collect(maps.Values(r.Pictures))...), r.State
	}
	if !slices.Equal(pics, []string{"p2"}) {
		t.Errorf("pictures %q, want the second only", pics)
	}
}

// TestCaption: a place's name comes after a heading in the story's
// language, and what is in it can't end the heading's bold.
func TestCaption(t *testing.T) {
	if len(locationHeads) != len(spotLangs) || locationHead("fr") != "**Lieu\u00a0:**" || locationHead("xx") != "**Location:**" {
		t.Errorf("%q", locationHeads)
	}
	o := Opened{Name: "The **old** mill_", head: locationHead("en")}
	if got := o.Caption(); got != "**Location:** The ∗∗old∗∗ millˍ" {
		t.Errorf("%q", got)
	}
	if o.Text = "It grinds oats."; !strings.HasSuffix(o.Caption(), "ˍ\nIt grinds oats.") {
		t.Errorf("%q", o.Caption())
	}
}
