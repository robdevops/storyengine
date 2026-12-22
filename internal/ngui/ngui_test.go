package ngui_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/clr/clrtest"
	"github.com/robdevops/storyengine/internal/ngui"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/unitytest"
)

const (
	corlib = "mscorlib"
	core   = "UnityEngine.CoreModule"
	game   = "Assembly-CSharp"
	public = clr.FieldPublic
	pubM   = 0x6 // a public method
	privM  = 0x1 // a private method
)

func base(t clrtest.T) *clrtest.T { return clrtest.Ptr(t) }

// code is a game's assemblies: the runtime's object, the engine's object
// classes, and the game's, which holds NGUI's widget, label and picture
// widget as NGUI shapes them, and a board that shows a note, a status
// and, at the end, a banner of the prefab it loads.
type code struct {
	d                                   *clr.Domain
	board                               *clr.Type
	note, status, banner, fade, picture *clr.Field
}

// How code sets the note's text: not at all, in the note's runner, by
// the board copying the status's text to it, from another class, or
// from a class of another assembly that refers to the game's.
const (
	setNone = iota
	setRunner
	setCopy
	setOther
	setAssembly
)

// plugin is the name of the assembly of setAssembly's class.
const plugin = "Plugin"

func newCode(t testing.TB, set int) code {
	t.Helper()
	obj := &clrtest.Type{Namespace: "System", Name: "Object"}
	ca := clrtest.Asm{Name: corlib, Types: []*clrtest.Type{obj}}

	sysObject := &clrtest.Ext{Asm: corlib, Namespace: "System", Name: "Object"}
	cls := func(ns, name string, b clrtest.Ref, fs ...*clrtest.Field) *clrtest.Type {
		return &clrtest.Type{Namespace: ns, Name: name, Base: base(clrtest.Class(b)), Fields: fs}
	}
	uobj := cls("UnityEngine", "Object", sysObject)
	comp := cls("UnityEngine", "Component", uobj)
	behav := cls("UnityEngine", "Behaviour", comp)
	mono := cls("UnityEngine", "MonoBehaviour", behav)
	sprite := cls("UnityEngine", "Sprite", uobj)
	ua := clrtest.Asm{Name: core, Types: []*clrtest.Type{uobj, comp, behav, mono, sprite}}

	ue := func(name string) *clrtest.Ext { return &clrtest.Ext{Asm: core, Namespace: "UnityEngine", Name: name} }
	field := func(name string, typ clrtest.T) *clrtest.Field {
		return &clrtest.Field{Name: name, Flags: public, Type: typ}
	}
	widget := cls("", "UIWidget", ue("MonoBehaviour"), field("mDepth", clrtest.I4))
	label := cls("", "UILabel", widget, field("mText", clrtest.String))
	label.Methods = []*clrtest.Method{
		{Name: "set_text", Flags: pubM, Ret: clrtest.Void, Args: []clrtest.T{clrtest.String}, Code: []clrtest.Ins{clrtest.Ret}},
		{Name: "get_text", Flags: pubM, Ret: clrtest.String, Code: []clrtest.Ins{clrtest.Ldstr("Alice"), clrtest.Ret}},
	}
	pic := cls("", "UI2DSprite", widget, field("mSprite", clrtest.Class(ue("Sprite"))))
	input := cls("", "UIInput", ue("MonoBehaviour"), field("label", clrtest.Class(label)), field("characterLimit", clrtest.I4))
	W, L, P := clrtest.Class(widget), clrtest.Class(label), clrtest.Class(pic)
	board := cls("", "Board", ue("MonoBehaviour"),
		field("note", L), field("status", L), field("banner", W), field("fade", W), field("picture", P))
	B := clrtest.Class(board)
	ld := func(name string, typ clrtest.T) []clrtest.Ins {
		return []clrtest.Ins{clrtest.Op(0x02), clrtest.Ldfld(B, name, typ), clrtest.Op(0x26)} // ldarg.0, ldfld, pop
	}
	// The note's runner, an iterator nested in the board.
	runner := &clrtest.Type{Name: "<NoteRunner>d__1", Outer: board, Base: base(clrtest.Class(sysObject)),
		Fields: []*clrtest.Field{{Name: "<>4__this", Flags: public, Type: B}}}
	R := clrtest.Class(runner)
	this := []clrtest.Ins{clrtest.Op(0x02), clrtest.Ldfld(R, "<>4__this", B)}
	moveNext := append(append([]clrtest.Ins{}, this...), clrtest.Ldfld(B, "note", L), clrtest.Op(0x26))
	if set == setRunner {
		moveNext = append(moveNext, this...)
		moveNext = append(moveNext, clrtest.Ldfld(B, "note", L), clrtest.Ldstr("Bob"), clrtest.Callvirt(L, "set_text", clrtest.Void, clrtest.String))
	}
	runner.Methods = []*clrtest.Method{
		{Name: ".ctor", Flags: pubM, Ret: clrtest.Void, Code: []clrtest.Ins{clrtest.Ret}},
		{Name: "MoveNext", Flags: privM, Ret: clrtest.Bool, Code: append(moveNext, clrtest.LdcI4(0), clrtest.Ret)},
	}
	banner := &clrtest.Method{Name: "BannerRunner", Flags: privM, Ret: clrtest.Void,
		Code: append(append(ld("banner", W), ld("fade", W)...), clrtest.Ret)}
	var other []*clrtest.Type
	board.Methods = []*clrtest.Method{
		{Name: "ShowNote", Flags: pubM, Ret: clrtest.Void, Code: []clrtest.Ins{clrtest.Newobj(R), clrtest.Op(0x26), clrtest.Ret}},
		{Name: "ShowStatus", Flags: pubM, Ret: clrtest.Void, Args: []clrtest.T{clrtest.String}, Code: []clrtest.Ins{
			clrtest.Op(0x02), clrtest.Ldfld(B, "status", L), clrtest.Op(0x03), clrtest.Callvirt(L, "set_text", clrtest.Void, clrtest.String), clrtest.Ret}},
		{Name: "Finish", Flags: pubM, Ret: clrtest.Void, Args: []clrtest.T{clrtest.Bool}, Code: []clrtest.Ins{
			clrtest.Op(0x02), clrtest.Call(B, "BannerRunner", false, clrtest.Void), clrtest.Ret}},
		{Name: "Begin", Flags: pubM, Ret: clrtest.Void, Code: append(append(ld("fade", W), ld("picture", P)...), clrtest.Ret)},
		{Name: "ShowPicture", Flags: pubM, Ret: clrtest.Void, Code: append(ld("picture", P), clrtest.Ret)},
		banner,
		{Name: "get_Instance", Flags: pubM | 0x10, Ret: B, Code: []clrtest.Ins{
			clrtest.Ldstr("Boards/Main"), clrtest.Call(clrtest.Class(ue("Resources")), "Load", true, clrtest.Class(ue("Object")), clrtest.String),
			clrtest.Op(0x26), clrtest.Op(0x14), clrtest.Ret}}, // pop, ldnull
	}
	switch set {
	case setCopy: // note.text = status.text
		board.Methods = append(board.Methods, &clrtest.Method{Name: "CopyStatus", Flags: privM, Ret: clrtest.Void, Code: []clrtest.Ins{
			clrtest.Op(0x02), clrtest.Ldfld(B, "note", L), clrtest.Op(0x02), clrtest.Ldfld(B, "status", L),
			clrtest.Callvirt(L, "get_text", clrtest.String), clrtest.Callvirt(L, "set_text", clrtest.Void, clrtest.String), clrtest.Ret}})
	case setOther: // board.note.text = "Bob", from another class
		other = append(other, cls("", "Other", sysObject))
		other[0].Methods = []*clrtest.Method{{Name: "Poke", Flags: pubM | 0x10, Ret: clrtest.Void, Args: []clrtest.T{B}, Code: []clrtest.Ins{
			clrtest.Op(0x02), clrtest.Ldfld(B, "note", L), clrtest.Ldstr("Bob"), clrtest.Callvirt(L, "set_text", clrtest.Void, clrtest.String), clrtest.Ret}}}
	}
	ga := clrtest.Asm{Name: game, Types: append([]*clrtest.Type{widget, label, pic, input, board, runner}, other...)}
	asms := []clrtest.Asm{ca, ua, ga}
	if set == setAssembly { // board.note.text = "Bob", from another assembly
		gB := clrtest.Class(&clrtest.Ext{Asm: game, Name: "Board"})
		gL := clrtest.Class(&clrtest.Ext{Asm: game, Name: "UILabel"})
		poker := cls("", "Other", sysObject)
		poker.Methods = []*clrtest.Method{{Name: "Poke", Flags: pubM | 0x10, Ret: clrtest.Void, Args: []clrtest.T{gB}, Code: []clrtest.Ins{
			clrtest.Op(0x02), clrtest.Ldfld(gB, "note", gL), clrtest.Ldstr("Bob"), clrtest.Callvirt(gL, "set_text", clrtest.Void, clrtest.String), clrtest.Ret}}}
		asms = append(asms, clrtest.Asm{Name: plugin, Types: []*clrtest.Type{poker}})
	}

	var d clr.Domain
	for _, a := range asms {
		asm, err := clr.Read(a.Bytes())
		if err != nil {
			t.Fatal(a.Name, err)
		}
		if err := d.Add(asm); err != nil {
			t.Fatal(err)
		}
	}
	bt, ok := d.Lookup(game, "", "Board")
	if !ok {
		t.Fatal("no board")
	}
	return code{d: &d, board: bt, note: bt.Field("note"), status: bt.Field("status"),
		banner: bt.Field("banner"), fade: bt.Field("fade"), picture: bt.Field("picture")}
}

// file builds a serialized file of game objects, each with a transform
// and script objects, the scripts' classes written once.
type file struct {
	f       unitytest.File
	next    int64
	scripts map[string]int64
}

func (f *file) id() int64 { f.next++; return f.next }

func (f *file) script(class string) unitytest.Ref {
	if f.scripts == nil {
		f.scripts = map[string]int64{}
	}
	id, ok := f.scripts[class]
	if !ok {
		id = f.id()
		f.scripts[class] = id
		f.f.Add(id, unity.ClassMonoScript, unitytest.MonoScript(class, class, "", game+".dll"))
	}
	return unitytest.Ref{Path: id}
}

// part is a game object to write: its scripts' classes and bodies, and
// its children.
type part struct {
	active   bool
	classes  []string
	bodies   []func(ids map[string]int64) []byte
	enabled  []bool
	name     string
	children []*part

	goID, trID int64
	mbIDs      []int64
}

// alloc gives p and its tree their ids.
func (f *file) alloc(p *part) {
	p.goID, p.trID = f.id(), f.id()
	for range p.classes {
		p.mbIDs = append(p.mbIDs, f.id())
	}
	for _, c := range p.children {
		f.alloc(c)
	}
}

// write writes p and its tree, under the transform father.
func (f *file) write(p *part, father int64, ids map[string]int64) {
	ref := func(id int64) unitytest.Ref { return unitytest.Ref{Path: id} }
	var kids []unitytest.Ref
	for _, c := range p.children {
		kids = append(kids, ref(c.trID))
	}
	f.f.Add(p.trID, unity.ClassTransform, unitytest.Transform{GameObject: ref(p.goID), Children: kids, Father: ref(father)}.Bytes())
	comps := []unitytest.Ref{ref(p.trID)}
	for i, class := range p.classes {
		var w unitytest.W
		on := len(p.enabled) <= i || p.enabled[i]
		w.PPtr(ref(p.goID)).U8(map[bool]uint8{true: 1, false: 0}[on]).Align().PPtr(f.script(class)).Str("")
		w.Raw(p.bodies[i](ids))
		f.f.Add(p.mbIDs[i], unity.ClassMonoBehaviour, w.Out())
		comps = append(comps, ref(p.mbIDs[i]))
	}
	var w unitytest.W
	w.I32(int32(len(comps)))
	for _, c := range comps {
		w.PPtr(c)
	}
	w.I32(0).Str(p.name).U16(0).U8(map[bool]uint8{true: 1, false: 0}[p.active]).Align()
	f.f.Add(p.goID, unity.ClassGameObject, w.Out())
	for _, c := range p.children {
		f.write(c, p.trID, ids)
	}
}

// ids are the path ids of the tree's named script objects and game
// objects: "name" for its first script object, "name/go" for its game
// object.
func ids(p *part, into map[string]int64) {
	if len(p.mbIDs) > 0 {
		into[p.name] = p.mbIDs[0]
	}
	into[p.name+"/go"] = p.goID
	for _, c := range p.children {
		ids(c, into)
	}
}

func (f *file) tree(roots ...*part) map[string]int64 {
	m := map[string]int64{}
	for _, r := range roots {
		f.alloc(r)
		ids(r, m)
	}
	for _, r := range roots {
		f.write(r, 0, m)
	}
	return m
}

func labelPart(name, text string) *part {
	return &part{active: true, name: name, classes: []string{"UILabel"},
		bodies: []func(map[string]int64) []byte{func(map[string]int64) []byte {
			var w unitytest.W
			return w.I32(3).Str(text).Out()
		}}}
}

func widgetPart(name string, children ...*part) *part {
	return &part{active: true, name: name, classes: []string{"UIWidget"}, children: children,
		bodies: []func(map[string]int64) []byte{func(map[string]int64) []byte {
			var w unitytest.W
			return w.I32(1).Out()
		}}}
}

func picturePart(name string) *part {
	return &part{active: true, name: name, classes: []string{"UI2DSprite"},
		bodies: []func(map[string]int64) []byte{func(map[string]int64) []byte {
			var w unitytest.W
			return w.I32(2).PPtr(unitytest.Ref{}).Out()
		}}}
}

// inputPart is an input field that takes limit characters.
func inputPart(name string, limit int32) *part {
	return &part{active: true, name: name, classes: []string{"UIInput"},
		bodies: []func(map[string]int64) []byte{func(map[string]int64) []byte {
			var w unitytest.W
			return w.PPtr(unitytest.Ref{}).I32(limit).Out()
		}}}
}

// boardPart is the board, its fields pointing at the named objects.
func boardPart(note, status, banner, fade, pic string) *part {
	return &part{active: true, name: "board", classes: []string{"Board"},
		bodies: []func(map[string]int64) []byte{func(ids map[string]int64) []byte {
			var w unitytest.W
			for _, n := range []string{note, status, banner, fade, pic} {
				w.PPtr(unitytest.Ref{Path: ids[n]})
			}
			return w.Out()
		}}}
}

// build is a build of one scene and a prefab the board's code loads,
// whose banner is banner.
func build(t testing.TB, scene []*part, prefab []*part, path string) *unity.Build {
	t.Helper()
	var sc, res file
	sc.tree(scene...)
	m := res.tree(prefab...)
	var gm unitytest.File
	gm.Externals = []string{"resources.assets"}
	gm.Add(1, 141, unitytest.BuildSettings("Assets/One.unity"))
	var w unitytest.W
	w.I32(2)
	w.Str("other/thing").PPtr(unitytest.Ref{File: 1, Path: m["board"]})
	w.Str(path).PPtr(unitytest.Ref{File: 1, Path: m["board/go"]})
	w.I32(0) // dependent assets
	gm.Add(2, 147, w.Out())
	fs := unitytest.FS{"globalgamemanagers": gm.Bytes(), "level0": sc.f.Bytes(), "resources.assets": res.f.Bytes()}
	b, err := unity.OpenBuild(fs)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func sceneBoard() []*part {
	return []*part{
		boardPart("note", "status", "", "", ""),
		labelPart("note", "Bob saved the note."),
		labelPart("status", "Bob left."),
	}
}

func prefabBoard(banner *part) []*part {
	return []*part{boardPart("", "", "banner", "fade", ""), banner, widgetPart("fade")}
}

func method(t testing.TB, c code, name string) *clr.Method {
	t.Helper()
	m := c.board.Method(name)
	if m == nil {
		t.Fatal("no method", name)
	}
	return m
}

func TestOwnWidget(t *testing.T) {
	c := newCode(t, setNone)
	for _, tc := range []struct {
		method string
		want   *clr.Field
	}{
		{"ShowNote", c.note},  // through the iterator it makes
		{"Finish", c.banner},  // through the method it calls; fade is Begin's too
		{"ShowStatus", nil},   // the code sets its text
		{"Begin", nil},        // its picture is ShowPicture's too, and fade Finish's
		{"get_Instance", nil}, // shows nothing
		{"ShowPicture", nil},  // Begin shows it too
		{"BannerRunner", nil}, // private: the public Finish reaches all it does
	} {
		f, err := ngui.OwnWidget(c.d, method(t, c, tc.method))
		if tc.want == nil {
			if !errors.Is(err, ngui.ErrFormat) {
				t.Errorf("%s: %v, %v; want ErrFormat", tc.method, f, err)
			}
			continue
		}
		if err != nil || f != tc.want {
			t.Errorf("%s: %v, %v; want %s", tc.method, f, err, tc.want.Name)
		}
	}
	if f, err := ngui.OwnWidget(c.d, c.board.Nested[0].Method("MoveNext")); !errors.Is(err, ngui.ErrFormat) {
		t.Errorf("nested: %v, %v", f, err)
	}
}

func TestOwnWidgetTextSet(t *testing.T) {
	for _, set := range []int{setRunner, setCopy, setOther, setAssembly} {
		c := newCode(t, set)
		if f, err := ngui.OwnWidget(c.d, method(t, c, "ShowNote")); !errors.Is(err, ngui.ErrFormat) {
			t.Errorf("set %d: %v, %v; want ErrFormat", set, f, err)
		}
	}
}

func TestResourcePath(t *testing.T) {
	c := newCode(t, setNone)
	if p, ok := ngui.ResourcePath(c.board); !ok || p != "Boards/Main" {
		t.Errorf("%q, %v", p, ok)
	}
	if p, ok := ngui.ResourcePath(c.board.Nested[0]); ok {
		t.Errorf("runner: %q", p)
	}
}

func TestSceneLabel(t *testing.T) {
	c := newCode(t, setNone)
	b := build(t, sceneBoard(), prefabBoard(widgetPart("banner", labelPart("a", "Alice"))), "boards/main")
	r := ngui.New(b, c.d)
	if s, err := r.SceneLabel(c.note); err != nil || s != "Bob saved the note." {
		t.Errorf("note: %q, %v", s, err)
	}
	if s, err := r.SceneLabel(c.banner); !errors.Is(err, ngui.ErrFormat) {
		t.Errorf("banner, a null reference: %q, %v", s, err)
	}

	pic := build(t, append(sceneBoard()[:1:1], picturePart("note"), labelPart("status", "Bob")), prefabBoard(widgetPart("banner")), "boards/main")
	if s, err := ngui.New(pic, c.d).SceneLabel(c.note); !errors.Is(err, ngui.ErrPicture) {
		t.Errorf("picture: %q, %v", s, err)
	}

	two := build(t, append(sceneBoard(), boardPart("note", "status", "", "", "")), prefabBoard(widgetPart("banner")), "boards/main")
	if s, err := ngui.New(two, c.d).SceneLabel(c.note); !errors.Is(err, ngui.ErrFormat) {
		t.Errorf("two boards: %q, %v", s, err)
	}
}

func TestInputLimit(t *testing.T) {
	c := newCode(t, setNone)
	prefab := prefabBoard(widgetPart("banner"))
	for _, tc := range []struct {
		name   string
		inputs []*part
		want   int // -1 for ErrFormat
	}{
		{"two that take 8", []*part{inputPart("a", 8), inputPart("b", 8)}, 8},
		{"one with no limit", []*part{inputPart("a", 0)}, 0},
		{"a negative limit, none", []*part{inputPart("a", -1)}, 0},
		{"two that differ", []*part{inputPart("a", 8), inputPart("b", 9)}, -1},
		{"none", nil, -1},
	} {
		b := build(t, append(sceneBoard(), tc.inputs...), prefab, "boards/main")
		got, err := ngui.New(b, c.d).InputLimit()
		if tc.want < 0 {
			if !errors.Is(err, ngui.ErrFormat) {
				t.Errorf("%s: %d, %v; want ErrFormat", tc.name, got, err)
			}
		} else if err != nil || got != tc.want {
			t.Errorf("%s: %d, %v; want %d", tc.name, got, err, tc.want)
		}
	}
	// An input field in a prefab, not a scene, isn't counted.
	b := build(t, sceneBoard(), append(prefab, inputPart("a", 8)), "boards/main")
	if got, err := ngui.New(b, c.d).InputLimit(); !errors.Is(err, ngui.ErrFormat) {
		t.Errorf("in a prefab: %d, %v", got, err)
	}
}

func TestPrefabTexts(t *testing.T) {
	c := newCode(t, setNone)
	off := labelPart("off", "Bob is not shown")
	off.active = false
	disabled := labelPart("disabled", "Bob is not shown either")
	disabled.enabled = []bool{false}
	banner := widgetPart("banner",
		labelPart("top", "Alice and Bob"),
		off,
		widgetPart("inner", labelPart("empty", ""), disabled, labelPart("bottom", "Thanks, Alice")),
		labelPart("last", "The end"))
	b := build(t, sceneBoard(), prefabBoard(banner), "boards/main")
	lines, err := ngui.New(b, c.d).PrefabTexts(c.banner)
	if want := []string{"Alice and Bob", "Thanks, Alice", "The end"}; err != nil || !slices.Equal(lines, want) {
		t.Errorf("%q, %v; want %q", lines, err, want)
	}

	pic := build(t, sceneBoard(), prefabBoard(widgetPart("banner", labelPart("a", "Alice"), picturePart("b"))), "boards/main")
	if lines, err := ngui.New(pic, c.d).PrefabTexts(c.banner); !errors.Is(err, ngui.ErrPicture) {
		t.Errorf("picture: %q, %v", lines, err)
	}

	hidden := picturePart("b")
	hidden.enabled = []bool{false}
	sleeping := widgetPart("banner", labelPart("a", "Alice"), hidden)
	sleeping.active = false // turned on by code to be shown
	quiet := build(t, sceneBoard(), prefabBoard(sleeping), "boards/main")
	if lines, err := ngui.New(quiet, c.d).PrefabTexts(c.banner); err != nil || !slices.Equal(lines, []string{"Alice"}) {
		t.Errorf("a disabled picture, an inactive root: %q, %v", lines, err)
	}

	// The board's code sets the status's text: refused when the status is
	// a label of the banner, not when it is outside it.
	for _, in := range []bool{true, false} {
		banner := widgetPart("banner", labelPart("a", "Alice"))
		prefab := []*part{boardPart("", "status", "banner", "fade", ""), banner, widgetPart("fade")}
		if in {
			banner.children = append(banner.children, labelPart("status", "Bob"))
		} else {
			prefab = append(prefab, labelPart("status", "Bob"))
		}
		lines, err := ngui.New(build(t, sceneBoard(), prefab, "boards/main"), c.d).PrefabTexts(c.banner)
		if in && !errors.Is(err, ngui.ErrFormat) || !in && (err != nil || !slices.Equal(lines, []string{"Alice"})) {
			t.Errorf("status in the banner %v: %q, %v", in, lines, err)
		}
	}

	empty := build(t, sceneBoard(), prefabBoard(widgetPart("banner")), "boards/main")
	if lines, err := ngui.New(empty, c.d).PrefabTexts(c.banner); !errors.Is(err, ngui.ErrFormat) {
		t.Errorf("no text: %q, %v", lines, err)
	}

	elsewhere := build(t, sceneBoard(), prefabBoard(widgetPart("banner", labelPart("a", "Alice"))), "boards/other")
	if lines, err := ngui.New(elsewhere, c.d).PrefabTexts(c.banner); !errors.Is(err, ngui.ErrFormat) {
		t.Errorf("no resource at the path: %q, %v", lines, err)
	}
}

func TestContainerCutShort(t *testing.T) {
	c := newCode(t, setNone)
	var sc file
	sc.tree(sceneBoard()...)
	var gm unitytest.File
	gm.Add(1, 141, unitytest.BuildSettings("Assets/One.unity"))
	var w unitytest.W
	gm.Add(2, 147, w.I32(5).Str("boards/main").Out())
	b, err := unity.OpenBuild(unitytest.FS{"globalgamemanagers": gm.Bytes(), "level0": sc.f.Bytes()})
	if err != nil {
		t.Fatal(err)
	}
	if lines, err := ngui.New(b, c.d).PrefabTexts(c.banner); !errors.Is(err, ngui.ErrFormat) {
		t.Errorf("%q, %v", lines, err)
	}
}
