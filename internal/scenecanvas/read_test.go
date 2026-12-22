package scenecanvas_test

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/scenecanvas"
	sct "github.com/robdevops/storyengine/internal/scenecanvas/scenecanvastest"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/layout"
	"github.com/robdevops/storyengine/internal/unity/unitytest"
)

func open(t *testing.T, b sct.Build) (*unity.Build, *layout.Layouts) {
	t.Helper()
	d, err := sct.Domain()
	if err != nil {
		t.Fatal(err)
	}
	ub, err := unity.OpenBuild(b.FS())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ub.Close() })
	v, ok := unity.ParseVersion(ub.Unity())
	if !ok {
		t.Fatalf("version %q", ub.Unity())
	}
	return ub, layout.NewFor(layout.CLR(d), v)
}

func read(t *testing.T, b sct.Build) *scenecanvas.Game {
	t.Helper()
	ub, l := open(t, b)
	g, err := scenecanvas.Read(ub, l)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

var null = scenecanvas.Null

func at(c, n int) scenecanvas.Ref { return scenecanvas.Ref{Canvas: c, Node: n} }

// node is a node of kind k and class with no links.
func node(k scenecanvas.Kind, class string) scenecanvas.Node {
	return scenecanvas.Node{Kind: k, Class: class, Next: null, One: null, Two: null, Opti: null, From: -1, Item: -1}
}

func content() scenecanvas.Node { return node(scenecanvas.Content, "TextContentNode") }

// garden is two days of Alice's and Bob's chat: the first starts, talks,
// asks, dies once and ends the day; the second sets and tests a flag,
// counts a statistic and ends.
func garden() sct.Build {
	return sct.Build{
		Contacts: []string{"Alice", "Bob"},
		Items:    []string{"Rake", "Seeds"},
		List:     []int{2, 1},
		Player:   true,
		Current:  1,
		Canvases: []sct.Canvas{
			{Next: 2, Nodes: []sct.Node{
				{Class: "StartNode", Next: sct.To(0, 1)},
				{Class: "TextNode", Next: sct.To(0, 2), Text: "Hello, Bob.", From: 1, Seconds: 2.5, AddTyping: 0.5},
				{Class: "DecisionNode", Text: "Shall we dig?", From: 1, Minutes: 1,
					OptOne: "Yes, Alice.", OptTwo: "No.", One: sct.To(0, 3), Two: sct.To(0, 4)},
				{Class: "DeathNode", Text: "Alice fell.", Next: sct.To(0, 2), Hours: 1},
				{Class: "NextChapterNode", Text: "Night falls.", From: 2},
			}},
			{Nodes: []sct.Node{
				{Class: "StartNode", Next: sct.To(1, 1)},
				{Class: "ObtainOptiStoryNode", Item: 1, Next: sct.To(1, 2)},
				{Class: "OptionalStoryNode", Item: 2, Next: sct.To(1, 3), Opti: sct.To(1, 4)},
				{Class: "StatisticAddNode", Next: sct.To(1, 4)},
				{Class: "StatisticCalculationNode", Next: sct.To(1, 5)},
				{Class: "EndNode", Text: "The end.", EndSwitch: true},
				{Class: "AddContactNode", Next: sct.To(1, 7)},
				{Class: "SwitchContactNode", Next: sct.To(1, 8)},
				{Class: "EndNode", Text: "Another end."},
			}},
		},
	}
}

func TestRead(t *testing.T) {
	g := read(t, garden())
	start := node(scenecanvas.Start, "StartNode")
	start.Next = at(0, 1)
	text := node(scenecanvas.Text, "TextNode")
	text.Next, text.Term, text.From, text.Seconds, text.AddTyping = at(0, 2), "Hello, Bob.", 0, 2.5, 0.5
	dec := node(scenecanvas.Decision, "DecisionNode")
	dec.Term, dec.From, dec.Minutes, dec.OptOne, dec.OptTwo, dec.One, dec.Two = "Shall we dig?", 0, 1, "Yes, Alice.", "No.", at(0, 3), at(0, 4)
	death := node(scenecanvas.Death, "DeathNode")
	death.Term, death.Next, death.Hours = "Alice fell.", at(0, 2), 1
	next := node(scenecanvas.NextChapter, "NextChapterNode")
	next.Term, next.From = "Night falls.", 1
	day1 := scenecanvas.Canvas{Next: 1, Nodes: []scenecanvas.Node{start, text, dec, death, next,
		content(), content(), content(), content(), content(), content()}}

	start2 := start
	start2.Next = at(1, 1)
	obtain := node(scenecanvas.Obtain, "ObtainOptiStoryNode")
	obtain.Item, obtain.Next = 1, at(1, 2) // Rake is second in the list
	opt := node(scenecanvas.Optional, "OptionalStoryNode")
	opt.Item, opt.Next, opt.Opti = 0, at(1, 3), at(1, 4)
	pass := func(k scenecanvas.Kind, class string, to int) scenecanvas.Node {
		n := node(k, class)
		n.Next = at(1, to)
		return n
	}
	end := node(scenecanvas.End, "EndNode")
	end.Term, end.EndSwitch = "The end.", true
	end2 := node(scenecanvas.End, "EndNode")
	end2.Term = "Another end."
	day2 := scenecanvas.Canvas{Next: -1, Nodes: []scenecanvas.Node{start2, obtain, opt,
		pass(scenecanvas.StatAdd, "StatisticAddNode", 4), pass(scenecanvas.StatCalc, "StatisticCalculationNode", 5),
		end, pass(scenecanvas.AddContact, "AddContactNode", 7), pass(scenecanvas.SwitchContact, "SwitchContactNode", 8),
		end2, content(), content()}}

	want := &scenecanvas.Game{
		Canvases: []scenecanvas.Canvas{day1, day2},
		Contacts: []scenecanvas.Contact{{Name: "Alice"}, {Name: "Bob"}},
		Items:    2,
		Notes:    map[string]int{},
	}
	if !reflect.DeepEqual(g, want) {
		for c := range min(len(g.Canvases), len(want.Canvases)) {
			for i := range min(len(g.Canvases[c].Nodes), len(want.Canvases[c].Nodes)) {
				if got, w := g.Canvases[c].Nodes[i], want.Canvases[c].Nodes[i]; !reflect.DeepEqual(got, w) {
					t.Errorf("node %d %d:\n got %+v\nwant %+v", c, i, got, w)
				}
			}
		}
		t.Fatalf("game:\n got %+v\nwant %+v", g, want)
	}
	// No title, folder or prefix of the graph is read.
	if s := fmt.Sprintf("%+v", g); strings.Contains(s, "Alice left") || strings.Contains(s, "Bob_") || strings.Contains(s, "Monday") {
		t.Errorf("a name of the graph was read: %s", s)
	}
}

func TestIs(t *testing.T) {
	ub, _ := open(t, garden())
	if !scenecanvas.Is(ub) {
		t.Error("Is is false for a build of canvases")
	}
	ub, l := open(t, sct.Build{Contacts: []string{"Alice"}, Player: true})
	if scenecanvas.Is(ub) {
		t.Error("Is is true for a build of no canvas")
	}
	if _, err := scenecanvas.Read(ub, l); !errors.Is(err, scenecanvas.ErrNone) {
		t.Errorf("Read of no canvas: %v", err)
	}
}

// days is n canvases, canvas i of i+1 StartNodes, so its count tells
// which it is, leading to next[i] (a number from 1, 0 for none).
func days(next ...int) []sct.Canvas {
	cs := make([]sct.Canvas, len(next))
	for i, n := range next {
		cs[i] = sct.Canvas{Next: n, Nodes: make([]sct.Node, i+1)}
		for j := range cs[i].Nodes {
			cs[i].Nodes[j].Class = "StartNode"
		}
	}
	return cs
}

// order is the order of g's canvases as days gave them, and their Next.
func order(g *scenecanvas.Game) (ids, next []int) {
	for _, c := range g.Canvases {
		ids = append(ids, len(c.Nodes)-1)
		next = append(next, c.Next)
	}
	return ids, next
}

func TestChapterOrder(t *testing.T) {
	for _, tc := range []struct {
		name          string
		b             sct.Build
		ids, next     []int
		note          string
		player, start bool
	}{
		{name: "currentScene", b: sct.Build{Canvases: days(0, 4, 2, 0), Player: true, Current: 3},
			ids: []int{2, 1, 3, 0}, next: []int{1, 2, -1, -1}, note: "canvases on no chapter's way, put after"},
		{name: "a cycle back to the first", b: sct.Build{Canvases: days(3, 1, 2), Player: true, Current: 2},
			ids: []int{1, 0, 2}, next: []int{1, 2, 0}},
		{name: "no PlayerHandler, one canvas led to by none", b: sct.Build{Canvases: days(0, 1, 2)},
			ids: []int{2, 1, 0}, next: []int{1, 2, -1}, note: "no PlayerHandler: the first chapter is guessed"},
		{name: "no PlayerHandler, a cycle", b: sct.Build{Canvases: days(2, 3, 1)},
			ids: []int{0, 1, 2}, next: []int{1, 2, 0}, note: "no PlayerHandler: the first chapter is guessed"},
		{name: "no PlayerHandler, two canvases led to by none", b: sct.Build{Canvases: days(0, 0, 2)},
			ids: []int{0, 1, 2}, next: []int{-1, -1, 1}, note: "canvases on no chapter's way, put after"},
		{name: "a null currentScene", b: sct.Build{Canvases: days(0, 1), Player: true},
			ids: []int{1, 0}, next: []int{1, -1}, note: "PlayerHandler's currentScene is no canvas: the first chapter is guessed"},
		{name: "a PlayerHandler cut short", b: sct.Build{Canvases: days(0, 1), Player: true, Current: 1, PlayerBody: []byte{1, 0}},
			ids: []int{1, 0}, next: []int{1, -1}, note: "PlayerHandler whose data doesn't fit its class: the first chapter is guessed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := read(t, tc.b)
			ids, next := order(g)
			if !reflect.DeepEqual(ids, tc.ids) || !reflect.DeepEqual(next, tc.next) {
				t.Errorf("order %v next %v, want %v %v", ids, next, tc.ids, tc.next)
			}
			if tc.note != "" && g.Notes[tc.note] == 0 {
				t.Errorf("notes %v, want %q", g.Notes, tc.note)
			}
			if tc.note == "" && len(g.Notes) != 0 {
				t.Errorf("notes %v", g.Notes)
			}
		})
	}
}

func TestOtherClasses(t *testing.T) {
	g := read(t, sct.Build{Player: true, Current: 1, Canvases: []sct.Canvas{{Nodes: []sct.Node{
		{Class: "StartNode", Next: sct.To(0, 1)},
		{Class: "InputCompareNode", Next: sct.To(0, 2)},
		{Class: "HelperNode"},
		{Class: "TextNode", Content: "ImageContentNode", Next: sct.To(0, 4)},
		{Class: "TextNode", Content: "LinkContentNode"},
		{Class: "AudioContentNode"},
	}}}})
	ns := g.Canvases[0].Nodes
	if n := ns[1]; n.Kind != scenecanvas.Other || n.Class != "InputCompareNode" || n.Next != at(0, 2) {
		t.Errorf("a ModifyNode not known: %+v", n)
	}
	if n := ns[2]; n.Kind != scenecanvas.Other || n.Class != "HelperNode" || !n.Next.IsNull() {
		t.Errorf("a BaseNode not known: %+v", n)
	}
	if n := ns[3]; n.Kind != scenecanvas.Text || n.Term != "" || n.Next != at(0, 4) {
		t.Errorf("a picture's line: %+v", n)
	}
	if n := ns[5]; n.Kind != scenecanvas.Content || n.Class != "AudioContentNode" {
		t.Errorf("a ContentNode of a class not known: %+v", n)
	}
	for i := 6; i < len(ns); i++ {
		if ns[i].Kind != scenecanvas.Content {
			t.Errorf("content %d: %+v", i, ns[i])
		}
	}
	want := map[string]int{
		"windows of a node class not known, passed through: InputCompareNode": 1,
		"windows of a node class not known, passed through: HelperNode":       1,
		"content that is no text, left out: ImageContentNode":                 1,
		"content that is no text, left out: LinkContentNode":                  1,
	}
	if !reflect.DeepEqual(g.Notes, want) {
		t.Errorf("notes %v", g.Notes)
	}
}

// TestLeftOut: a window that is null, listed a second time, or of a
// class not known whose data doesn't fit it is a node of kind Other with
// no class, and noted; a link to a window listed twice is to its first
// place.
func TestLeftOut(t *testing.T) {
	nodes := []sct.Node{
		{Class: "StartNode", Next: sct.To(0, 1)},
		{Class: "TextNode", Text: "Hi.", Next: sct.To(0, 2)},
		{Class: "HelperNode", Body: []byte{1, 2, 3}},
		{Class: "EndNode", Text: "Bye."},
	}
	windows := []unitytest.Ref{{Path: sct.NodePath(0, 0)}, {Path: sct.NodePath(0, 1)}, {Path: sct.NodePath(0, 2)},
		{Path: sct.NodePath(0, 3)}, {}, {Path: sct.NodePath(0, 1)}}
	for i := range 2 { // the two lines' content
		windows = append(windows, unitytest.Ref{Path: sct.NodePath(0, len(nodes)+i)})
	}
	g := read(t, sct.Build{Player: true, Current: 1, Canvases: []sct.Canvas{{Nodes: nodes,
		Body: sct.Body("SceneCanvas", sct.Fields{"windows": windows})}}})
	ns := g.Canvases[0].Nodes
	if len(ns) != 8 || ns[0].Next != at(0, 1) || ns[1].Kind != scenecanvas.Text || ns[1].Next != at(0, 2) {
		t.Fatalf("nodes %+v", ns)
	}
	for _, i := range []int{2, 4, 5} {
		if n := ns[i]; n.Kind != scenecanvas.Other || n.Class != "" || !n.Next.IsNull() {
			t.Errorf("window %d: %+v", i, n)
		}
	}
	want := map[string]int{
		"windows of a node class not known whose data doesn't fit it, made null: HelperNode": 1,
		"windows that are null or no script object":                                          1,
		"windows listed twice: the first place is kept":                                      1,
	}
	if !reflect.DeepEqual(g.Notes, want) {
		t.Errorf("notes %v", g.Notes)
	}
}

func TestLinks(t *testing.T) {
	g := read(t, sct.Build{Player: true, Current: 1, Contacts: []string{"Alice"}, Canvases: []sct.Canvas{
		{Next: 2, Nodes: []sct.Node{
			{Class: "StartNode", Next: sct.To(1, 1)},
			{Class: "TextNode", Text: "Hi.", Next: sct.ToObject(sct.ContactPath(0))},
			{Class: "DecisionNode", Text: "Which?", One: sct.To(0, 1), Two: sct.ToObject(9999)},
			{Class: "TextNode", Text: "Hi again.", Fields: sct.Fields{"textFrom": unitytest.Ref{Path: sct.CanvasPath(0)}}},
		}},
		{Nodes: []sct.Node{{Class: "StartNode"}, {Class: "EndNode"}}},
	}})
	ns := g.Canvases[0].Nodes
	if !ns[0].Next.IsNull() || !ns[1].Next.IsNull() || ns[2].One != at(0, 1) || !ns[2].Two.IsNull() || ns[3].From != -1 {
		t.Errorf("nodes %+v", ns[:4])
	}
	want := map[string]int{
		"links into another canvas, made null":                          1,
		"links to an object that is no window, made null":               2,
		"textFrom links to an object that is no ContactItem, made null": 1,
	}
	if !reflect.DeepEqual(g.Notes, want) {
		t.Errorf("notes %v", g.Notes)
	}
}

func TestContactsAndItems(t *testing.T) {
	b := sct.Build{Player: true, Current: 1,
		Contacts: []string{"Alice", "Bob", "Carol"},
		Items:    []string{"Rake", "Seeds", "Hose"},
		List:     []int{3, 1},
		Canvases: []sct.Canvas{{Nodes: []sct.Node{
			{Class: "StartNode", Next: sct.To(0, 1)},
			{Class: "TextNode", Text: "Hi.", From: 3, Next: sct.To(0, 2)},
			{Class: "ObtainOptiStoryNode", Item: 2, Next: sct.To(0, 3)},
			{Class: "OptionalStoryNode", Item: 1, Next: sct.To(0, 4), Opti: sct.To(0, 4)},
			{Class: "OptionalStoryNode", Item: 3, Next: sct.To(0, 5), Opti: sct.To(0, 5)},
			{Class: "ObtainOptiStoryNode", Fields: sct.Fields{"obtainOptiItem": unitytest.Ref{Path: sct.ContactPath(0)}}},
		}}},
	}
	g := read(t, b)
	names := []scenecanvas.Contact{{Name: "Alice"}, {Name: "Bob"}, {Name: "Carol"}}
	if !reflect.DeepEqual(g.Contacts, names) {
		t.Errorf("contacts %+v", g.Contacts)
	}
	ns := g.Canvases[0].Nodes
	// The list holds Hose, then Rake; Seeds is in none, so comes after.
	if ns[1].From != 2 || ns[2].Item != 2 || ns[3].Item != 1 || ns[4].Item != 0 || ns[5].Item != -1 || g.Items != 3 {
		t.Errorf("from %d, items %d %d %d %d of %d", ns[1].From, ns[2].Item, ns[3].Item, ns[4].Item, ns[5].Item, g.Items)
	}
	want := map[string]int{
		"items in no OptionalList, added after the listed ones":      1,
		"item links to an object that is no OptionalItem, made null": 1,
	}
	if !reflect.DeepEqual(g.Notes, want) {
		t.Errorf("notes %v", g.Notes)
	}

	b.NoList = true
	g = read(t, b)
	ns = g.Canvases[0].Nodes
	if ns[2].Item != 0 || ns[3].Item != 1 || ns[4].Item != 2 || g.Notes["no OptionalList: items in the order they are found"] != 1 {
		t.Errorf("with no list: items %d %d %d, notes %v", ns[2].Item, ns[3].Item, ns[4].Item, g.Notes)
	}
}

func TestBadBody(t *testing.T) {
	text := sct.Body("TextNode", sct.Fields{})
	for _, tc := range []struct {
		name string
		edit func(b *sct.Build)
	}{
		{"canvas cut short", func(b *sct.Build) { b.Canvases[1].Body = []byte{1, 0, 0} }},
		{"canvas too long", func(b *sct.Build) {
			b.Canvases[0].Body = append(sct.Body("SceneCanvas", sct.Fields{}), 0, 0, 0, 0)
		}},
		{"node cut short", func(b *sct.Build) { b.Canvases[0].Nodes[1].Body = text[:len(text)-3] }},
		{"node of the wrong class", func(b *sct.Build) {
			b.Canvases[0].Nodes[2].Body = sct.Body("TextNode", sct.Fields{})
		}},
		{"a list too long for its data", func(b *sct.Build) {
			w := unitytest.W{}
			b.Canvases[0].Body = w.I32(1 << 30).Out()
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := garden()
			tc.edit(&b)
			ub, l := open(t, b)
			g, err := scenecanvas.Read(ub, l)
			if !errors.Is(err, layout.ErrFormat) || g != nil {
				t.Errorf("got %v, %v", g, err)
			}
		})
	}
}
