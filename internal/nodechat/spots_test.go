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
// things, then again, not posted anew, for one of those and another.
func spotsGraph(word string) (*Game, Options) {
	var g graph
	g.ep.Contacts = map[string]Contact{"desk": {Class: "GenericContactSubStateWatcher"}}
	at := func(word string, x float64) Spot { return Spot{Word: word, Turn: 1, X: x, Y: 0.5} }
	g.add(1, starts("a"), 2)
	g.add(1, Node{Kind: Callback, Flag: "desk", Arg: "shown", Shows: []int{0}}, 3)
	g.add(1, Node{Kind: Callback, Flag: "desk", Arg: "first", Shows: []int{0}, Spots: []Spot{at("BO", 0.1), at(word, 0.2), at("fern", 0.3)}}, 4, 5, 6, -7)
	g.add(1, Node{Kind: Void, Arg: word}, 3)
	g.add(1, Node{Kind: Void, Arg: "fern"}, 3)
	g.add(1, Node{Kind: Void, Arg: "BO"}, 3)
	g.add(1, Node{Kind: Void}, 8)
	g.add(1, Node{Kind: Callback, Flag: "desk", Arg: "second", Shows: []int{0}, Spots: []Spot{at("moss", 0.4), at("fern", 0.3)}}, 9, 10, -11)
	g.add(1, Node{Kind: Void, Arg: "moss"}, 8)
	g.add(1, Node{Kind: Void, Arg: "fern"}, 8)
	g.add(1, Node{Kind: Void}, 12)
	g.add(1, Node{Kind: Callback, Flag: "desk", Arg: "third", Shows: []int{1}, Spots: []Spot{{Word: "moss", Media: 1, X: 0.5, Y: 0.5}}}, 13, 14, -15)
	g.add(1, Node{Kind: Void, Arg: "moss"}, 12)
	g.add(1, Node{Kind: Void, Arg: "lost"}, 12) // nobody knows where
	g.add(1, Node{Kind: Void}, 16)
	g.add(1, Node{Kind: Chapter})
	var media []Media
	for i := range 2 {
		media = append(media, Media{Kind: MediaPicture, Who: -1, Files: map[string]File{"": {Pic: Pic{ID: int64(i + 1)}}}})
	}
	return &Game{Episodes: []Episode{g.done()}, Media: media, People: []Person{{Ref: "al", Name: "Alice"}, {Ref: "bo", Name: "Bob"}}},
		Options{Text: func(s string) (string, bool) { return s, s != "" }, Lang: "en",
			Picture: func(p Pic) string { return fmt.Sprint("p", p.ID) },
			Marked:  func(p Pic, z Marks) string { return fmt.Sprintf("p%d@%d%v", p.ID, z.Turn, z.At) }}
}

// TestSpotNumbers: a picture is posted with the numbers of the things to
// look at on it, even by the callback before; each choice has its thing's
// number, which stays as others are used up and where the picture isn't
// posted again, and its name: a character's as the story has it, or
// storyengine's own. A picture with a thing whose place isn't known has no
// numbers on it. A play saved before there were any goes on.
func TestSpotNumbers(t *testing.T) {
	word := slices.Sorted(maps.Keys(spotWords))[0]
	name := spotWords[word][0]
	g, o := spotsGraph(word)
	e, err := New(g, o)
	if err != nil {
		t.Fatal(err)
	}
	enginetest.Conformance(t, e, enginetest.Options{Seeds: 5})
	marked := "p1@1[[0.2 0.5] [0.3 0.5] [0.1 0.5] [0.4 0.5]]"
	if pics, _ := e.Assets(); !slices.Equal(pics, []string{marked, "p2"}) {
		t.Errorf("pictures %q", pics)
	}
	steps := []struct {
		pick          int
		pics, choices string
	}{
		{0, marked, "1. " + name + " / Look at item 2 / 3. Bob / Go on"},
		{0, "", "Look at item 2 / 3. Bob / Go on"},
		{2, "", "Look at item 4 / Look at item 2 / Go on"},
		{2, "p2", "Look at item 1 / Look at item 2 / Go on"},
	}
	play := func(e *Engine, state []byte, from int) (states [][]byte) {
		t.Helper()
		target := story.EngineStart
		for i, x := range steps {
			if i < from {
				continue
			}
			if i > 0 {
				target = fmt.Sprintf("\x01c%d", x.pick)
			}
			r, err := e.Step(state, target, nil)
			if err != nil {
				t.Fatal(err)
			}
			var pics, choices []string
			for _, k := range slices.Sorted(maps.Keys(r.Pictures)) {
				pics = append(pics, r.Pictures[k])
			}
			for _, c := range r.Choices {
				choices = append(choices, c.Text)
			}
			if got := strings.Join(pics, " "); e.o.Marked != nil && got != x.pics {
				t.Errorf("step %d: pictures %q, want %q", i, got, x.pics)
			}
			if got := strings.Join(choices, " / "); e.o.Marked != nil && got != x.choices {
				t.Errorf("step %d: choices %q, want %q", i, got, x.choices)
			}
			state = r.State
			states = append(states, state)
		}
		return states
	}
	play(e, nil, 0)

	old, was := spotsGraph(word)
	was.Marked = nil
	for i := range old.Episodes[0].Nodes {
		old.Episodes[0].Nodes[i].Spots = nil
	}
	before, err := New(old, was)
	if err != nil {
		t.Fatal(err)
	}
	for i, state := range play(before, nil, 0)[:3] {
		if _, exact, _, err := e.Carry(state); err != nil || !exact {
			t.Errorf("a save from before: exact %v, %v", exact, err)
		}
		play(e, state, i+1)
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
		for k := range n.Spots {
			n.Spots[k].Media++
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
	for _, leave := range []int{3, 2} {
		r, err := e.Step(state, fmt.Sprintf("\x01c%d", leave), nil)
		if err != nil {
			t.Fatal(err)
		}
		pics, state = append(pics, slices.Collect(maps.Values(r.Pictures))...), r.State
	}
	if !slices.Equal(pics, []string{"p2"}) {
		t.Errorf("pictures %q, want the second only", pics)
	}
}
