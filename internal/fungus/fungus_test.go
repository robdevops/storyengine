package fungus_test

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/fungus"
	"github.com/robdevops/storyengine/internal/fungus/fungustest"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/layout"
	"github.com/robdevops/storyengine/internal/unity/unitytest"
)

func domain(t testing.TB) *clr.Domain {
	t.Helper()
	d, err := fungustest.Domain()
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func read(t testing.TB, code bool, scenes ...*fungustest.Scene) *fungus.Game {
	t.Helper()
	b, err := unity.OpenBuild(fungustest.Build(scenes...))
	if err != nil {
		t.Fatal(err)
	}
	d := domain(t)
	var c *clr.Domain
	if code {
		c = d
	}
	g, err := fungus.Read(b, layout.CLR(d), c)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// gate is a scene with no flowchart, as a title scene is.
func gate() *fungustest.Scene {
	s := &fungustest.Scene{Path: "Assets/Gate.unity"}
	s.Object("Title", true)
	return s
}

// garden is the scene of the garden: a flowchart whose blocks start on
// the flowchart starting, on a message and on nothing, with lines,
// a choice and an If.
func garden() *fungustest.Scene {
	s := &fungustest.Scene{Path: "Assets/Garden.unity"}
	fc := s.Object("Garden", true)
	// Path ids follow the order things are added; the blocks' order is
	// the game object's.
	s.Add(fc, "Fungus", "Flowchart", fungustest.Flowchart())
	start := s.Add(fc, "Fungus", "Block", nil)
	gateBlock := s.Add(fc, "Fungus", "Block", nil)
	bell := s.Add(fc, "Fungus", "Block", nil)
	enabled := s.Add(fc, "Fungus", "FlowchartEnabled", fungustest.Handler(start))
	message := s.Add(fc, "Fungus", "MessageReceived", fungustest.Message(bell, "bell"))
	hello := s.Add(fc, "Garden", "AliceSays", fungustest.Say(1, 0, "Hello, Bob.{wc}Are you there?", false))
	hi := s.AddTo(fc, fungustest.Game, "Fungus", "Say", false, fungustest.Say(2, 0, "Hi, Alice.", false)) // turned off
	menu := s.Add(fc, "Fungus", "Menu", fungustest.Menu(3, 0, "Open the gate", gateBlock, true))
	think := s.Add(fc, "Garden", "BobThinks", fungustest.Say(4, 1, "It creaks.", true))
	end := s.Add(fc, "Fungus", "End", fungustest.Command(5, 0))
	s.Replace(start, fungustest.Block(10, "Start", enabled, hello, hi, menu))
	s.Replace(gateBlock, fungustest.Block(11, "Gate", 0, think, end))
	s.Replace(bell, fungustest.Block(12, "Bell", message))
	s.Move(fc, bell, 2) // after the flowchart and Start, before Gate
	return s
}

func TestFlowchart(t *testing.T) {
	g := read(t, true, gate(), garden())
	if len(g.Scenes) != 2 || len(g.Scenes[0].Flowcharts) != 0 || len(g.Scenes[1].Flowcharts) != 1 {
		t.Fatalf("%+v", g.Scenes)
	}
	s := g.Scenes[1]
	if s.Index != 1 || s.Path != "Assets/Garden.unity" || s.File != "level1" {
		t.Errorf("scene %d %q %q", s.Index, s.Path, s.File)
	}
	fc := s.Flowcharts[0]
	if fc.Name != "Garden" || !fc.Enabled || s.Flowchart(unity.PPtr{PathID: fc.ID}) != fc {
		t.Errorf("flowchart %+v", fc)
	}
	var got []string
	for i, b := range fc.Blocks {
		if b.Index != i || s.Block(unity.PPtr{PathID: b.ID}) != b {
			t.Errorf("block %d: index %d", i, b.Index)
		}
		line := fmt.Sprintf("%s(%s%s):", b.Name, b.Handler.Kind, b.Handler.Message)
		for _, c := range b.Commands {
			line += fmt.Sprintf(" %s/%d", c.Class, c.Indent)
		}
		got = append(got, line)
	}
	want := []string{
		"Start(enabled): Garden.AliceSays/0 Fungus.Say/0 Fungus.Menu/0",
		"Bell(messagebell):",
		"Gate(): Garden.BobThinks/1 Fungus.End/0",
	}
	if !slices.Equal(got, want) {
		t.Errorf("blocks:\n got %q\nwant %q", got, want)
	}
	alice := fc.Blocks[0].Commands[0]
	if !alice.Is("Fungus.Say") || !alice.Is(fungus.ClassCommand) || alice.Is("Fungus.Menu") || alice.Asm != fungustest.Game ||
		!slices.Equal(alice.Base, []string{"Fungus.Say", "Fungus.Command", "UnityEngine.MonoBehaviour",
			"UnityEngine.Behaviour", "UnityEngine.Component", "UnityEngine.Object", "System.Object"}) {
		t.Errorf("%s: %q", alice.Class, alice.Base)
	}
	if alice.Off || !fc.Blocks[0].Commands[1].Off {
		t.Error("which commands are turned off")
	}
	if v, _ := alice.F.Field("storyText"); v.String != "Hello, Bob.{wc}Are you there?" {
		t.Errorf("text %q", v.String)
	}
	menu := fc.Blocks[0].Commands[2]
	if target, _ := menu.F.Field("targetBlock"); s.Block(target.PPtr) != fc.Blocks[2] {
		t.Errorf("menu target %+v", target)
	}
	if s.Block(unity.PPtr{FileID: 1, PathID: fc.Blocks[0].ID}) != nil {
		t.Error("a block of another file")
	}
	if len(g.Orphans) != 0 || len(g.Unread) != 0 {
		t.Errorf("orphans %v, unread %v", g.Orphans, g.Unread)
	}
}

func TestVariables(t *testing.T) {
	s := &fungustest.Scene{Path: "Assets/Shed.unity"}
	fc := s.Object("Shed", false)
	apples := s.Add(fc, "Fungus", "IntegerVariable", fungustest.IntVar(0, "apples", 3))
	open := s.Add(fc, "Fungus", "BooleanVariable", fungustest.BoolVar(1, "open", true))
	name := s.Add(fc, "Fungus", "StringVariable", fungustest.StringVar(2, "name", "Bob"))
	s.Add(fc, "Fungus", "IntegerVariable", fungustest.IntVar(0, "stray", 1)) // in no list
	s.Add(fc, "Fungus", "Flowchart", fungustest.Flowchart(open, apples, name, apples))
	b := s.Add(fc, "Fungus", "Block", nil)
	check := s.Add(fc, "Fungus", "If", fungustest.If(1, 0, 2, apples, 5))
	s.Replace(b, fungustest.Block(1, "Count", 0, check))
	g := read(t, false, s)
	f := g.Scenes[0].Flowcharts[0]
	if f.Enabled {
		t.Error("an inactive flowchart enabled")
	}
	var got []string
	for _, v := range f.Vars {
		got = append(got, fmt.Sprintf("%s %s %s %v(%T) %d", v.Key, v.Kind, v.Class, v.Init, v.Init, v.Scope))
	}
	want := []string{"open Boolean Fungus.BooleanVariable true(bool) 1", "apples Integer Fungus.IntegerVariable 3(int64) 0",
		"name String Fungus.StringVariable Bob(string) 2"}
	if !slices.Equal(got, want) {
		t.Errorf("vars:\n got %q\nwant %q", got, want)
	}
	cmd := f.Blocks[0].Commands[0]
	if v, _ := cmd.F.Field("variable"); g.Scenes[0].Var(v.PPtr) != f.Vars[1] {
		t.Errorf("If's variable %+v", v)
	}
	if n, _ := cmd.F.Get("integerData", "integerVal"); n.Int != 5 {
		t.Errorf("If's value %+v", n)
	}
	if !maps.Equal(g.Orphans, map[string]int{"Fungus.IntegerVariable": 1}) {
		t.Errorf("orphans %v", g.Orphans)
	}
}

// TestHotspots: clicks that send Fungus messages, straight to a
// flowchart or through the garden's own methods, and those that don't:
// a command's event, the pointer entering, a flowchart that can't be
// read.
func TestHotspots(t *testing.T) {
	const on, str, void = 2, 5, 1
	s := &fungustest.Scene{Path: "Assets/Porch.unity"}
	fc := s.Object("Porch", true)
	flow := s.Add(fc, "Fungus", "Flowchart", fungustest.Flowchart())
	b := s.Add(fc, "Fungus", "Block", nil)
	invoke := s.Add(fc, "Fungus", "InvokeEvent", append(fungustest.Command(1, 0),
		fungustest.Event(fungustest.Call{Target: flow, Method: "SendFungusMessage", Mode: str, Arg: "invoked", State: on})...))
	s.Replace(b, fungustest.Block(1, "Ring", s.Add(fc, "Fungus", "MessageReceived", fungustest.Message(b, "ring")), invoke))
	lost := s.Add(s.Object("Lost", true), "Fungus", "Flowchart", []byte{1})
	bellObj := s.Object("Bell", true)
	bell := s.Add(bellObj, "Garden", "Bell", fungustest.Bell(2))
	knocker := s.Add(s.Object("Knocker", true), "Garden", "Knocker", fungustest.Knocker("knock", 1))
	brass := s.Add(s.Object("Brass", true), "Garden", "BrassKnocker", fungustest.Knocker("brass knock", 1))
	button := func(name string, active bool, calls ...fungustest.Call) {
		s.AddTo(s.Object(name, active), fungustest.UI, "UnityEngine.UI", "Button", true, fungustest.Event(calls...))
	}
	button("Door", true, fungustest.Call{Target: flow, Method: "SendFungusMessage", Mode: str, Arg: "door", State: on},
		fungustest.Call{Target: flow, Method: "SendFungusMessage", Mode: str, Arg: "unheard", State: 0})
	button("Window", false, fungustest.Call{Target: flow, Method: "BroadcastFungusMessage", Mode: str, Arg: "window", State: on})
	button("Bell", true, fungustest.Call{Target: bell, Method: "Hover", Mode: str, Arg: "hover", State: on},
		fungustest.Call{Target: bell, Method: "Ring", Mode: str, Arg: "ring", State: on})
	button("Knocker", true, fungustest.Call{Target: knocker, Method: "Count", Mode: void, State: on},
		fungustest.Call{Target: knocker, Method: "Knock", Mode: void, State: on},
		fungustest.Call{Target: brass, Method: "Knock", Mode: void, State: on})
	button("Odd", true, fungustest.Call{Target: flow, Method: "Stop", Mode: void, State: on},
		fungustest.Call{Target: flow, Method: "SendFungusMessage", Mode: str, State: on},
		fungustest.Call{Target: 0, Method: "Ring", Mode: str, Arg: "nobody", State: on},
		fungustest.Call{Target: lost, Method: "SendFungusMessage", Mode: str, Arg: "lost", State: on})
	s.AddTo(s.Object("Gate", true), fungustest.UI, "UnityEngine.EventSystems", "EventTrigger", true, fungustest.Trigger(
		fungustest.Entry{ID: 0, Calls: []fungustest.Call{{Target: flow, Method: "BroadcastFungusMessage", Mode: str, Arg: "peek", State: on}}},
		fungustest.Entry{ID: 4, Calls: []fungustest.Call{{Target: flow, Method: "BroadcastFungusMessage", Mode: str, Arg: "gate", State: on}}}))

	show := func(g *fungus.Game) string {
		var hs []string
		for _, h := range g.Scenes[0].Hotspots {
			to := "all"
			if h.Flowchart != nil {
				to = h.Flowchart.Name
			}
			hs = append(hs, fmt.Sprintf("%s=%s>%s/%v", h.Message, h.Label, to, h.Active))
		}
		return strings.Join(hs, " ")
	}
	if got, want := show(read(t, true, s)), "door=door>Porch/true window=window>all/false ring=ring>all/true "+
		"knock=knock>all/true brass knock=brass knock>all/true gate=gate>all/true"; got != want {
		t.Errorf("with code:\n got %s\nwant %s", got, want)
	}
	if got, want := show(read(t, false, s)), "door=door>Porch/true window=window>all/false gate=gate>all/true"; got != want {
		t.Errorf("without code:\n got %s\nwant %s", got, want)
	}
	// Every call a click sets off of a script's method, given nothing or
	// a string, is kept as a click, whatever it does, code or none.
	var cs []string
	for _, c := range read(t, false, s).Scenes[0].Clicks {
		arg := ""
		if c.String {
			arg = c.Arg
		}
		cs = append(cs, fmt.Sprintf("%s/%s.%s(%s)", c.Asm, c.Class, c.Method, arg))
	}
	const g = fungustest.Game + "/"
	if got, want := strings.Join(cs, " "), g+"Fungus.Flowchart.SendFungusMessage(door) "+g+"Fungus.Flowchart.BroadcastFungusMessage(window) "+
		g+"Garden.Bell.Hover(hover) "+g+"Garden.Bell.Ring(ring) "+g+"Garden.Knocker.Count() "+g+"Garden.Knocker.Knock() "+
		g+"Garden.BrassKnocker.Knock() "+g+"Fungus.Flowchart.Stop() "+g+"Fungus.Flowchart.SendFungusMessage() "+
		g+"Fungus.Flowchart.SendFungusMessage(lost) "+g+"Fungus.Flowchart.BroadcastFungusMessage(gate)"; got != want {
		t.Errorf("clicks:\n got %s\nwant %s", got, want)
	}
}

// TestHotspotLabels: a hotspot is labelled by the caption its button
// shows, on its own game object or the one text below it, and by its
// message if it has none, several, or one too long for a label.
func TestHotspotLabels(t *testing.T) {
	const on, str = 2, 5
	s := &fungustest.Scene{Path: "Assets/Porch.unity"}
	fc := s.Object("Porch", true)
	flow := s.Add(fc, "Fungus", "Flowchart", fungustest.Flowchart())
	text := func(obj int64, caption string) {
		var w unitytest.W
		s.AddTo(obj, fungustest.UI, "UnityEngine.UI", "Text", true, w.Str(caption).Out())
	}
	place := func(obj int64, kids ...int64) {
		var refs []unitytest.Ref
		for _, k := range kids {
			refs = append(refs, fungustest.Ref(s.Raw(224, unitytest.Transform{GameObject: fungustest.Ref(k), Rect: true}.Bytes())))
		}
		s.Raw(224, unitytest.Transform{GameObject: fungustest.Ref(obj), Children: refs, Rect: true}.Bytes())
	}
	button := func(message string, captions ...string) {
		obj := s.Object(message, true)
		s.AddTo(obj, fungustest.UI, "UnityEngine.UI", "Button", true,
			fungustest.Event(fungustest.Call{Target: flow, Method: "SendFungusMessage", Mode: str, Arg: message, State: on}))
		var kids []int64
		for _, c := range captions {
			k := s.Object("Caption", true)
			text(k, c)
			kids = append(kids, k)
		}
		place(obj, kids...)
	}
	button("door", "Open  the\ndoor")
	button("bell")
	button("gate", "Left", "Right")
	button("shed", strings.Repeat("Bob ", 20))
	own := s.Object("window", true)
	s.AddTo(own, fungustest.UI, "UnityEngine.UI", "Button", true,
		fungustest.Event(fungustest.Call{Target: flow, Method: "SendFungusMessage", Mode: str, Arg: "window", State: on}))
	text(own, "Look out")
	var got []string
	for _, h := range read(t, false, s).Scenes[0].Hotspots {
		got = append(got, h.Message+"="+h.Label)
	}
	if want := []string{"door=Open the door", "bell=bell", "gate=gate", "shed=shed", "window=Look out"}; !slices.Equal(got, want) {
		t.Errorf("labels %q, want %q", got, want)
	}
}

// TestHotspotParents: a hotspot has the game objects above it, nearest
// first, with whether each starts active, found by each transform's
// father or, failing that, by the transform that has it as a child.
func TestHotspotParents(t *testing.T) {
	const on, str = 2, 5
	s := &fungustest.Scene{Path: "Assets/Shed.unity"}
	fc := s.Object("Shed", true)
	flow := s.Add(fc, "Fungus", "Flowchart", fungustest.Flowchart())
	shed := s.Object("Walls", false)
	shelf := s.Object("Shelf", true)
	box := s.Object("Box", true)
	s.AddTo(box, fungustest.UI, "UnityEngine.UI", "Button", true,
		fungustest.Event(fungustest.Call{Target: flow, Method: "SendFungusMessage", Mode: str, Arg: "open", State: on}))
	tBox := s.Raw(224, nil)
	tShelf := s.Raw(224, nil)
	s.Raw(4, unitytest.Transform{GameObject: fungustest.Ref(shed), Children: []unitytest.Ref{fungustest.Ref(tShelf)}}.Bytes())
	// The shelf names no father: the shed's children say where it is.
	s.ReplaceRaw(tShelf, unitytest.Transform{GameObject: fungustest.Ref(shelf), Children: []unitytest.Ref{fungustest.Ref(tBox)}, Rect: true}.Bytes())
	s.ReplaceRaw(tBox, unitytest.Transform{GameObject: fungustest.Ref(box), Father: fungustest.Ref(tShelf), Rect: true}.Bytes())
	g := read(t, false, s)
	hs := g.Scenes[0].Hotspots
	if len(hs) != 1 {
		t.Fatalf("%d hotspots", len(hs))
	}
	want := []fungus.Parent{{GameObject: unity.PPtr{PathID: shelf}, Active: true}, {GameObject: unity.PPtr{PathID: shed}, Active: false}}
	if !slices.Equal(hs[0].Parents, want) || !hs[0].Active || hs[0].GameObject.PathID != box {
		t.Errorf("hotspot %+v, want parents %+v", hs[0], want)
	}
	// A game object is its own; a component is its game object's.
	sc := g.Scenes[0]
	for id, wantGO := range map[int64]int64{shed: shed, box: box, flow: fc} {
		if got, ok := sc.GameObject(unity.PPtr{PathID: id}); !ok || got.PathID != wantGO {
			t.Errorf("game object of %d: %v %v, want %d", id, got, ok, wantGO)
		}
	}
	if _, ok := sc.GameObject(unity.PPtr{PathID: tBox}); ok {
		t.Errorf("a transform not on a game object's list has one")
	}
}

// TestOrphans: commands in no block, a block with no flowchart, a
// handler no block uses and objects that can't be read are left out
// and counted.
func TestOrphans(t *testing.T) {
	s := &fungustest.Scene{Path: "Assets/Shed.unity"}
	fc := s.Object("Shed", true)
	s.Add(fc, "Fungus", "Flowchart", fungustest.Flowchart())
	b := s.Add(fc, "Fungus", "Block", nil)
	said := s.Add(fc, "Fungus", "Say", fungustest.Say(1, 0, "Bob?", false))
	s.Add(fc, "Fungus", "Say", fungustest.Say(2, 0, "Alice?", false))
	s.Add(fc, "Fungus", "Say", []byte{1, 2, 3}) // damaged
	s.Add(fc, "Fungus", "KeyPressed", fungustest.Handler(b))
	s.Add(fc, "Garden", "Broken", nil)
	s.Replace(b, fungustest.Block(1, "Shed", 0, said, said, 999))
	lone := s.Object("Lone", true)
	lb := s.Add(lone, "Fungus", "Block", nil)
	s.Replace(lb, fungustest.Block(2, "Lone", 0))
	s.Raw(unity.ClassMonoBehaviour, unitytest.MonoBehaviour(unitytest.Ref{Path: lone}, unitytest.Ref{}, "", nil))
	g := read(t, true, s)
	f := g.Scenes[0].Flowcharts[0]
	if len(f.Blocks) != 1 || len(f.Blocks[0].Commands) != 1 {
		t.Fatalf("%+v", f.Blocks)
	}
	if want := map[string]int{"Fungus.Say": 1, "Fungus.KeyPressed": 1, "Fungus.Block": 1}; !maps.Equal(g.Orphans, want) {
		t.Errorf("orphans %v", g.Orphans)
	}
	if want := map[string]int{"Fungus.Say": 1, "Garden.Broken": 1}; !maps.Equal(g.Unread, want) {
		t.Errorf("unread %v", g.Unread)
	}
}

// TestUnreadOnce: a variable that can't be read is counted once, as
// unread, however many flowcharts list it.
func TestUnreadOnce(t *testing.T) {
	s := &fungustest.Scene{Path: "Assets/Shed.unity"}
	fc := s.Object("Shed", true)
	bad := s.Add(fc, "Fungus", "IntegerVariable", []byte{1})
	s.Add(fc, "Fungus", "Flowchart", fungustest.Flowchart(bad, bad))
	s.Add(s.Object("Loft", true), "Fungus", "Flowchart", fungustest.Flowchart(bad))
	g := read(t, false, s)
	if len(g.Orphans) != 0 || !maps.Equal(g.Unread, map[string]int{"Fungus.IntegerVariable": 1}) {
		t.Errorf("orphans %v, unread %v", g.Orphans, g.Unread)
	}
}

// TestHandlerKinds: a handler of another kind keeps its class.
func TestHandlerKinds(t *testing.T) {
	s := &fungustest.Scene{Path: "Assets/Shed.unity"}
	fc := s.Object("Shed", true)
	s.Add(fc, "Fungus", "Flowchart", fungustest.Flowchart())
	b := s.Add(fc, "Fungus", "Block", nil)
	s.Replace(b, fungustest.Block(1, "Key", s.Add(fc, "Fungus", "KeyPressed", fungustest.Handler(b))))
	g := read(t, false, s)
	if h := g.Scenes[0].Flowcharts[0].Blocks[0].Handler; h.Kind != "Fungus.KeyPressed" {
		t.Errorf("%+v", h)
	}
}

func TestBounded(t *testing.T) {
	s := &fungustest.Scene{Path: "Assets/Maze.unity"}
	fc := s.Object("Maze", true)
	s.Add(fc, "Fungus", "Flowchart", fungustest.Flowchart())
	body := fungustest.Block(1, "Room", 0)
	for range fungus.MaxBlocks + 1 {
		s.Add(fc, "Fungus", "Block", body)
	}
	b, err := unity.OpenBuild(fungustest.Build(s))
	if err != nil {
		t.Fatal(err)
	}
	d := domain(t)
	if _, err := fungus.Read(b, layout.CLR(d), d); !errors.Is(err, fungus.ErrFormat) {
		t.Errorf("%d blocks: %v", fungus.MaxBlocks+1, err)
	}
}

func TestNoScenes(t *testing.T) {
	b, err := unity.OpenBuild(unitytest.FS{"globalgamemanagers": (&unitytest.File{}).Bytes()})
	if err != nil {
		t.Fatal(err)
	}
	d := domain(t)
	if _, err := fungus.Read(b, layout.CLR(d), d); !errors.Is(err, unity.ErrMissing) {
		t.Errorf("no build settings: %v", err)
	}
	fs := fungustest.Build(gate())
	delete(fs, "level0")
	b, _ = unity.OpenBuild(fs)
	if _, err := fungus.Read(b, layout.CLR(d), d); !errors.Is(err, unity.ErrMissing) {
		t.Errorf("a missing scene: %v", err)
	}
}

func FuzzRead(f *testing.F) {
	d := domain(f)
	f.Add(fungustest.Build(gate(), garden())["level1"])
	f.Fuzz(func(t *testing.T, level []byte) {
		fs := fungustest.Build(gate())
		fs["level0"] = level
		b, err := unity.OpenBuild(fs)
		if err != nil {
			return
		}
		fungus.Read(b, layout.CLR(d), d)
	})
}

// TestDialogs: each dialog box is read with the scripts beside it and
// the name it shows: Alice's from the text beside the one her lines are
// written in; Bob's thoughts' box shows none.
func TestDialogs(t *testing.T) {
	s := garden()
	s.Dialog("AliceBox", "Alice")
	s.Dialog("ThoughtBox", "")
	g := read(t, false, gate(), s)
	ds := g.Scenes[1].Dialogs
	if len(ds) != 2 {
		t.Fatalf("dialogs %+v", ds)
	}
	for i, want := range []fungus.Dialog{
		{Scripts: []string{"Garden.AliceBox", "Fungus.Writer"}, Name: "Alice", Named: true},
		{Scripts: []string{"Garden.ThoughtBox", "Fungus.Writer"}},
	} {
		if d := ds[i]; !slices.Equal(d.Scripts, want.Scripts) || d.Name != want.Name || d.Named != want.Named || (d.Label != 0) != want.Named {
			t.Errorf("dialog %d: %+v, want %+v", i, d, want)
		}
	}
	if len(g.Scenes[0].Dialogs) != 0 {
		t.Errorf("gate dialogs %+v", g.Scenes[0].Dialogs)
	}
}

// TestUnreadArt: a UI image whose sprite can't be read is counted, and
// is no scene art; one that can be read and is large enough is.
func TestUnreadArt(t *testing.T) {
	s := garden()
	big := s.Raw(unity.ClassSprite, unitytest.Sprite{Name: "wide", Rect: [4]float32{0, 0, 1000, 500}}.Bytes())
	bad := s.Raw(unity.ClassSprite, []byte("Bob"))
	var w unitytest.W
	shown := s.Object("Backdrop", true)
	s.AddTo(shown, fungustest.UI, "UnityEngine.UI", "Image", true, w.PPtr(fungustest.Ref(big)).Out())
	var w2 unitytest.W
	broken := s.Object("Broken", true)
	s.AddTo(broken, fungustest.UI, "UnityEngine.UI", "Image", true, w2.PPtr(fungustest.Ref(bad)).Out())
	g := read(t, false, gate(), s)
	sc := g.Scenes[1]
	if g.UnreadArt != 1 || !sc.LargeArt[shown] || sc.LargeArt[broken] {
		t.Errorf("unread %d, large art %v", g.UnreadArt, sc.LargeArt)
	}
}

// TestCanvasArt: scene art is told by its share of the canvas it is
// drawn on. Under a 1280x720 scaler, 600x300 art is large and 1100x620
// art fills the screen; on the default 1080p canvas neither size would.
// A scaler that doesn't scale with the screen, or whose resolution is a
// typo, leaves the default canvas, and only the root canvas's scaler
// counts.
func TestCanvasArt(t *testing.T) {
	const (
		constantPixelSize   = 0
		scaleWithScreenSize = 1
	)
	s := garden()
	transforms := map[int64]unitytest.Ref{}
	art := func(name string, w, h float32) int64 {
		sprite := s.Raw(unity.ClassSprite, unitytest.Sprite{Name: name, Rect: [4]float32{0, 0, w, h}}.Bytes())
		g := s.Object(name, true)
		var b unitytest.W
		s.AddTo(g, fungustest.UI, "UnityEngine.UI", "Image", true, b.PPtr(fungustest.Ref(sprite)).Out())
		transforms[g] = fungustest.Ref(s.Raw(unity.ClassRectTransform, unitytest.Transform{GameObject: fungustest.Ref(g), Rect: true}.Bytes()))
		return g
	}
	// canvas adds a canvas over kids, with a scaler unless mode < 0.
	canvas := func(name string, mode int32, w, h float32, kids ...int64) int64 {
		g := s.Object(name, true)
		s.Component(g, unity.ClassCanvas, nil)
		if mode >= 0 {
			var b unitytest.W
			s.AddTo(g, fungustest.UI, "UnityEngine.UI", "CanvasScaler", true, b.I32(mode).F32(w).F32(h).Out())
		}
		var refs []unitytest.Ref
		for _, k := range kids {
			refs = append(refs, transforms[k])
		}
		transforms[g] = fungustest.Ref(s.Raw(unity.ClassRectTransform, unitytest.Transform{GameObject: fungustest.Ref(g), Children: refs, Rect: true}.Bytes()))
		return g
	}
	const noScaler = -1
	wide, full, chip := art("Wide", 600, 300), art("Full", 1100, 620), art("Chip", 500, 300)
	plain, tall := art("Plain", 600, 300), art("Tall", 900, 450)
	nested, inner := art("Nested", 600, 300), art("Inner", 600, 300)
	sub := canvas("SubCanvas", scaleWithScreenSize, 1920, 1080, inner)
	canvas("SmallCanvas", scaleWithScreenSize, 1280, 720, wide, full, chip, sub)
	canvas("FixedCanvas", constantPixelSize, 1280, 720, plain)
	canvas("TypoCanvas", scaleWithScreenSize, 1920, 10800, tall)
	// Unity ignores a nested canvas's scaler.
	canvas("BareCanvas", noScaler, 0, 0, canvas("PanelCanvas", scaleWithScreenSize, 1280, 720, nested))
	g := read(t, false, gate(), s)
	sc := g.Scenes[1]
	for id, want := range map[int64]bool{wide: true, full: true, chip: false, plain: false, tall: true, nested: false, inner: true} {
		if sc.LargeArt[id] != want {
			t.Errorf("art %d: large %v, want %v", id, sc.LargeArt[id], want)
		}
	}
	if sc.OpeningArt != sc.UISprites[full] {
		t.Errorf("opening art %v, want %v", sc.OpeningArt, sc.UISprites[full])
	}
}

// TestGameStarted: a block started by GameStarted starts with its scene,
// as one started by FlowchartEnabled does.
func TestGameStarted(t *testing.T) {
	s := &fungustest.Scene{Path: "Assets/Garden.unity"}
	fc := s.Object("Garden", true)
	s.Add(fc, "Fungus", "Flowchart", fungustest.Flowchart())
	start := s.Add(fc, "Fungus", "Block", nil)
	started := s.Add(fc, "Fungus", "GameStarted", fungustest.GameStarted(start))
	hello := s.Add(fc, "Garden", "AliceSays", fungustest.Say(1, 0, "Hello, Bob.", false))
	s.Replace(start, fungustest.Block(10, "Start", started, hello))
	g := read(t, false, gate(), s)
	if b := g.Scenes[1].Flowcharts[0].Blocks[0]; b.Handler.Kind != fungus.HandlerEnabled {
		t.Errorf("handler %+v", b.Handler)
	}
}

// TestCharacters: a scene's characters are named by their name text,
// else by their game object's name, and a Say's character is found by
// its reference.
func TestCharacters(t *testing.T) {
	s := &fungustest.Scene{Path: "Assets/Porch.unity"}
	fc := s.Object("Porch", true)
	s.Add(fc, "Fungus", "Flowchart", fungustest.Flowchart())
	alice := s.Add(s.Object("Alice object", true), "Fungus", "Character", fungustest.Character(" Alice "))
	bob := s.Add(s.Object("Bob", true), "Fungus", "Character", fungustest.Character(""))
	b := s.Add(fc, "Fungus", "Block", nil)
	said := s.Add(fc, "Fungus", "Say", fungustest.SayAs(1, 0, alice, "Hello, Bob.", false))
	s.Replace(b, fungustest.Block(1, "Porch", 0, said))
	sc := read(t, false, s).Scenes[0]
	if !maps.Equal(sc.Characters, map[int64]string{alice: "Alice", bob: "Bob"}) {
		t.Errorf("characters %v", sc.Characters)
	}
	cm := sc.Flowcharts[0].Blocks[0].Commands[0]
	if v, _ := cm.F.Field("character"); v.PPtr.PathID != alice {
		t.Fatalf("Say's character %+v", v)
	} else if name, ok := sc.Character(v.PPtr); !ok || name != "Alice" {
		t.Errorf("Say's character %q %v", name, ok)
	}
	if _, ok := sc.Character(unity.PPtr{}); ok {
		t.Errorf("no character found")
	}
}
