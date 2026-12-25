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

// labelsGraph is a chat where a picture is shown, then looked at for three
// things, then again, not posted anew, for one of those and another; then
// one with a thing nobody knows the place of.
func labelsGraph(word string) (*Game, Options) {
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
	g.add(1, Node{Kind: Callback, Flag: "desk", Arg: "second", Shows: []int{0}, Spots: []Spot{at("AL", 0.4), at("fern", 0.3)}}, 9, 10, -11)
	g.add(1, Node{Kind: Void, Arg: "AL"}, 8)
	g.add(1, Node{Kind: Void, Arg: "fern"}, 8)
	g.add(1, Node{Kind: Void}, 12)
	g.add(1, Node{Kind: Callback, Flag: "desk", Arg: "third", Shows: []int{1}, Spots: []Spot{{Word: "BO", Media: 1, X: 0.5, Y: 0.5}}}, 13, 14, -15)
	g.add(1, Node{Kind: Void, Arg: "BO"}, 12)
	g.add(1, Node{Kind: Void, Arg: "lost"}, 12)
	g.add(1, Node{Kind: Void}, 16)
	g.add(1, Node{Kind: Chapter})
	var media []Media
	for i, turn := range []int{1, 0} {
		media = append(media, Media{Kind: MediaPicture, Who: -1, Files: map[string]File{"": {Pic: Pic{ID: int64(i + 1), Turn: turn}}}})
	}
	return &Game{Episodes: []Episode{g.done()}, Media: media, People: []Person{{Ref: "al", Name: "Alice"}, {Ref: "bo", Name: "Bob"}}},
		Options{Text: func(s string) (string, bool) { return s, s != "" }, Lang: "en",
			Picture:  func(p Pic) string { return fmt.Sprint("p", p.ID) },
			Labelled: func(p Pic, l []Label) string { return fmt.Sprintf("p%d%v", p.ID, l) }}
}

// TestSpotLabels: a picture is posted with the names of the things to look
// at on it, as their choices have them, even by the callback before; one
// with no name has the number of its choice. A picture with a thing whose
// place isn't known, or whose number isn't the same each time, or turned
// otherwise than its scene has it, has none on it. A play saved before
// there were any goes on.
func TestSpotLabels(t *testing.T) {
	word := slices.Sorted(maps.Keys(spotWords))[0]
	name := spotWords[word][0]
	g, o := labelsGraph(word)
	e, err := New(g, o)
	if err != nil {
		t.Fatal(err)
	}
	enginetest.Conformance(t, e, enginetest.Options{Seeds: 5})
	labelled := "p1[{" + name + " 0.2 0.5} {2 0.3 0.5} {Bob 0.1 0.5} {Alice 0.4 0.5}]"
	if pics, _ := e.Assets(); !slices.Equal(pics, []string{labelled, "p2"}) {
		t.Errorf("pictures %q", pics)
	}
	steps := []struct {
		pick          int
		pics, choices string
	}{
		{0, labelled, name + " / Look at item 2 / Bob / Go on"},
		{0, "", "Look at item 2 / Bob / Go on"},
		{2, "", "Alice / Look at item 2 / Go on"},
		{2, "p2", "Bob / Look at item 2 / Go on"},
	}
	play := func(e *Engine, state []byte, from int) (states [][]byte) {
		t.Helper()
		target := story.EngineStart
		for i, x := range steps[from:] {
			i += from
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
			if got := strings.Join(pics, " "); e.o.Labelled != nil && got != x.pics {
				t.Errorf("step %d: pictures %q, want %q", i, got, x.pics)
			}
			if got := strings.Join(choices, " / "); got != x.choices {
				t.Errorf("step %d: choices %q, want %q", i, got, x.choices)
			}
			state = r.State
			states = append(states, state)
		}
		return states
	}
	play(e, nil, 0)

	old, was := labelsGraph(word)
	was.Labelled = nil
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

	for what, change := range map[string]func(*Game){
		"another number": func(g *Game) { g.Episodes[0].Nodes[7].Links = g.Episodes[0].Nodes[7].Links[1:] },
		"another turn":   func(g *Game) { g.Media[0].Files[""] = File{Pic: Pic{ID: 1}} },
	} {
		g, o := labelsGraph(word)
		change(g)
		e, err := New(g, o)
		if err != nil {
			t.Fatal(err)
		}
		if pics, _ := e.Assets(); !slices.Equal(pics, []string{"p1", "p2"}) {
			t.Errorf("%s: pictures %q", what, pics)
		}
	}
}
