package nodechat

import (
	"encoding/json"
	"math"
	"slices"
	"testing"

	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/story"
	"github.com/robdevops/storyengine/story/enginetest"
)

func refsOf(l []Opened) (out []string) {
	for _, p := range l {
		out = append(out, p.Ref)
	}
	return out
}

// TestPlaces: a play keeps the places opened, each seen once the lines
// before it are posted, over chapters and back at a mark; a play from
// before they were kept has those it must have passed.
func TestPlaces(t *testing.T) {
	open := func(ref string) []Call { return []Call{{Method: "AddMapSpot", Text: ref, Who: -1, Whom: -1, Pack: -1}} }
	event := func(name string) Node { return Node{Kind: Events, Events: []Event{{Kind: EventGeneric, Arg: name}}} }
	a := graph{}
	a.add(1, starts("a"), 2)
	a.add(1, says(1, "Hello"), 3)
	a.add(1, event("mill"), 4)
	a.add(1, says(1, "See the mill?"), 5)
	a.add(1, reply("Yes"), 6)
	a.add(1, event("pond"), 7)
	a.add(1, says(1, "And the pond"), 8)
	a.add(1, reply("Bye"), 9)
	a.add(1, Node{Kind: Chapter})
	b := graph{}
	b.add(1, starts("a"), 2)
	b.add(1, says(1, "Hi again"), 3)
	b.add(1, reply("Hi"), 4)
	b.add(1, event("shop"), 5)
	b.add(1, says(1, "The shop"), 6)
	b.add(1, reply("Bye"), 7)
	b.add(1, Node{Kind: Chapter})
	one, two := a.done(), b.done()
	one.Events = map[string][]Call{"mill": open("mill"), "pond": append(open("pond"), open("mill")...)}
	two.Events = map[string][]Call{"shop": open("shop")}
	var l []Place
	for _, ref := range []string{"shop", "pond", "mill"} {
		l = append(l, Place{Ref: ref, Name: "The " + ref, Pics: []Pic{{File: "a", ID: int64(len(ref))}}})
	}
	g := &Game{Episodes: []Episode{one, two}, People: []Person{{Ref: "al", Name: "Alice"}, {Ref: "bo", Name: "Bob"}}, Map: &Map{Places: l}}
	opt := Options{Text: func(s string) (string, bool) { return s, s != "" }, Picture: func(p Pic) string { return string(rune('0' + p.ID)) }}
	e, err := New(g, opt)
	if err != nil {
		t.Fatal(err)
	}
	enginetest.Conformance(t, e, enginetest.Options{Seeds: 4})
	if pics, _ := e.Assets(); !slices.Equal(pics, []string{"4"}) {
		t.Errorf("pictures %q", pics)
	}
	old := func(b []byte) []byte { // as before places were kept
		s, err := decode(b)
		if err != nil {
			t.Fatal(err)
		}
		n := len(s.H)
		s.H = slices.DeleteFunc(s.H, func(h held) bool { return h.O == heldPlace })
		s.K = max(s.K-(n-len(s.H)), 0)
		b, _ = json.Marshal(s)
		return b
	}
	step := func(b []byte, to string) story.Turn {
		t.Helper()
		turn, err := e.Step(b, to, nil)
		if err != nil {
			t.Fatal(err)
		}
		return turn
	}
	check := func(what string, b []byte, left int, want ...string) {
		t.Helper()
		if got := refsOf(e.Places(b, left)); !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", what, got, want)
		}
	}
	turn := step(nil, story.EngineStart)
	n := len(turn.Lines)
	check("before the lines", turn.State, n)
	check("after the first line", turn.State, n-1, "mill")
	check("at the choice", turn.State, 0, "mill")
	check("an older save at the choice", old(turn.State), 0, "mill")
	first := turn.State
	turn = step(first, turn.Choices[0].Target)
	check("the next choice", turn.State, 0, "mill", "pond")
	after := step(old(first), step(nil, story.EngineStart).Choices[0].Target)
	check("an older save played on", after.State, 0, "mill", "pond")
	for turn.Mark == nil {
		to := story.EngineGo
		if len(turn.Choices) > 0 {
			to = turn.Choices[0].Target
		}
		turn = step(turn.State, to)
	}
	check("the next chapter", turn.State, 0, "mill", "pond")
	check("an older save there", old(turn.State), 0, "mill", "pond")
	from := step(turn.Mark.State, turn.Mark.ID)
	check("from its start", from.State, 0, "mill", "pond")
	turn = step(turn.State, turn.Choices[0].Target)
	check("the last", turn.State, 0, "mill", "pond", "shop")
	if got := e.Places(turn.State, 0)[2]; got.Name != "The shop" || !slices.Equal(got.Pictures, []string{"4"}) {
		t.Errorf("a place %+v", got)
	}
	if got := e.Places([]byte("{"), 0); got != nil {
		t.Errorf("of no state %+v", got)
	}
}

// TestLook: a place is posted as one gallery, its words on the first.
func TestLook(t *testing.T) {
	r := Opened{Name: "The mill", Text: "It grinds oats.", Pictures: []string{"a", "b"}}.Look()
	if !slices.Equal(r.Lines, []string{"**The mill**\nIt grinds oats.", ""}) || r.Pictures[0] != "a" || r.Pictures[1] != "b" || !r.System[0] {
		t.Errorf("%+v", r)
	}
}

// TestPlace: a rectangle is where its anchors, position, pivot, turn and
// scale put it.
func TestPlace(t *testing.T) {
	half := float32(math.Sqrt2 / 2)
	r := unity.UIRect{Rotation: [4]float32{2: half, 3: half},
		Scale:     [3]float32{2, 1},
		AnchorMin: [2]float32{0, 0.5}, AnchorMax: [2]float32{1, 0.5}, Position: [2]float32{1, 2}, Size: [2]float32{-6, 4}, Pivot: [2]float32{0.5, 0}}
	got := place(r, placed{at: [6]float64{1, 0, 0, 0, 1, 0}, w: 10, h: 20})
	if got.w != 4 || got.h != 4 {
		t.Fatalf("%v by %v", got.w, got.h)
	}
	// Its pivot, the middle of its lower edge, is at (6, 12); up is now to
	// the left, and along it twice as far is up.
	for _, c := range [][4]float64{{2, 0, 6, 12}, {4, 0, 6, 16}, {2, 4, 2, 12}} {
		x, y := got.at[0]*c[0]+got.at[1]*c[1]+got.at[2], got.at[3]*c[0]+got.at[4]*c[1]+got.at[5]
		if math.Abs(x-c[2]) > 1e-5 || math.Abs(y-c[3]) > 1e-5 {
			t.Errorf("(%v, %v) is at (%v, %v), want (%v, %v)", c[0], c[1], x, y, c[2], c[3])
		}
	}
}
