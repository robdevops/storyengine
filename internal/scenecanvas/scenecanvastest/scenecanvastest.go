// Package scenecanvastest writes small builds of SceneCanvas node graphs
// for tests: .NET assemblies with the graph kit's classes, of the same
// field shapes, every field the reader passes over included, and the
// serialized files of a build that holds the graphs, as package
// scenecanvas reads them.
package scenecanvastest

import (
	"fmt"
	"math"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/clr/clrtest"
	"github.com/robdevops/storyengine/internal/unity/unitytest"
)

// The assemblies' names: the runtime's, the engine's and the game's.
const (
	Corlib = "mscorlib"
	Core   = "UnityEngine.CoreModule"
	Game   = "Assembly-CSharp"
)

// Unity is the engine version the builds say they were made with.
const Unity = "2022.3.62f2"

// The build's files.
const (
	Managers = "globalgamemanagers"
	Scripts  = "globalgamemanagers.assets" // the MonoScripts
	Shared   = "sharedassets0.assets"      // the graphs, contacts and items
	Scene    = "level0"                    // the PlayerHandler
)

const (
	public    = clr.FieldPublic
	private   = 0x1
	protected = 0x4
	enumValue = 0x606
	ser       = clr.TypeSerializable
)

func ext(asm, ns, name string) *clrtest.Ext { return &clrtest.Ext{Asm: asm, Namespace: ns, Name: name} }

var (
	sysObject = ext(Corlib, "System", "Object")
	sysValue  = ext(Corlib, "System", "ValueType")
	sysEnum   = ext(Corlib, "System", "Enum")
	sysList   = ext(Corlib, "System.Collections.Generic", "List`1")
)

func cls(ns, name string, flags uint32, b clrtest.Ref, fs ...*clrtest.Field) *clrtest.Type {
	return &clrtest.Type{Namespace: ns, Name: name, Flags: flags, Base: clrtest.Ptr(clrtest.Class(b)), Fields: fs}
}

// A field's kind, as the fixture writes it.
const (
	kStr = iota
	kBool
	kInt
	kFloat
	kDouble
	kRect
	kEnum   // an int enum, of type to
	kRef    // a reference to an object of class to
	kRefs   // a List of references to class to
	kArray  // an array of references to class to
	kHidden // a field Unity doesn't save: private, protected or NotSerialized
)

type fieldDef struct {
	name string
	kind int
	to   string // a class or enum of the game's, or of the engine's for kRef
	// flags are a kHidden field's, and its type is to, a class of the
	// game's or the engine's.
	flags uint16
}

type classDef struct {
	name, base string
	abstract   bool
	fields     []fieldDef
}

func f(name string, kind int, to ...string) fieldDef {
	d := fieldDef{name: name, kind: kind}
	if len(to) > 0 {
		d.to = to[0]
	}
	return d
}

func hidden(name string, flags uint16, to string) fieldDef {
	return fieldDef{name: name, kind: kHidden, to: to, flags: flags}
}

// classes are the kit's classes, base classes first, with their fields
// in the order they declare them. A base of "" is ScriptableObject.
var classes = []classDef{
	{name: "BaseNode", abstract: true, fields: []fieldDef{f("windowRect", kRect), f("hasInputs", kInt), f("windowTitle", kStr)}},
	{name: "AlphaNode", base: "BaseNode", fields: []fieldDef{f("leadTo", kRef, "AlphaNode")}},
	{name: "ContentNode", base: "BaseNode", fields: []fieldDef{f("outPut", kRef, "MainNode"), f("outPutRect", kRect)}},
	{name: "TextContentNode", base: "ContentNode", fields: []fieldDef{f("c_Text", kStr)}},
	{name: "ImageContentNode", base: "ContentNode", fields: []fieldDef{f("c_Image", kRef, "UnityEngine.Sprite")}},
	{name: "AudioContentNode", base: "ContentNode", fields: []fieldDef{f("c_Audio", kRef, "UnityEngine.AudioClip")}},
	{name: "LinkContentNode", base: "ContentNode", fields: []fieldDef{f("c_Link", kStr)}},
	{name: "HelperNode", base: "BaseNode"},
	{name: "MainNode", base: "AlphaNode", fields: []fieldDef{
		f("hours", kDouble), f("minutes", kDouble), f("seconds", kDouble),
		f("content", kRef, "ContentNode"), f("contentRect", kRect),
		f("textFrom", kRef, "ContactItem"), f("addiTypingTime", kFloat)}},
	{name: "DeathNode", base: "MainNode"},
	{name: "DecisionNode", base: "MainNode", fields: []fieldDef{
		f("decisionOne", kRef, "TextContentNode"), f("decisionOneRect", kRect),
		f("decisionTwo", kRef, "TextContentNode"), f("decisionTwoRect", kRect),
		f("leadToOne", kRef, "AlphaNode"), f("leadToTwo", kRef, "AlphaNode")}},
	{name: "EndNode", base: "MainNode", fields: []fieldDef{f("endSwitch", kBool)}},
	{name: "NextChapterNode", base: "MainNode"},
	{name: "TextNode", base: "MainNode", fields: []fieldDef{f("affectNext", kBool)}},
	{name: "ModifyNode", base: "AlphaNode"},
	{name: "AddContactNode", base: "ModifyNode", fields: []fieldDef{
		f("addContact", kRef, "ContactItem"), f("misuseAsFullversionBlock", kBool), f("addContactInfo", kStr),
		hidden("guiContentMisuseAsBlock", private, "UnityEngine.GUIContent")}},
	{name: "InputCompareNode", base: "ModifyNode", fields: []fieldDef{f("toCompare", kStr)}},
	{name: "ObtainOptiStoryNode", base: "ModifyNode", fields: []fieldDef{f("obtainOptiItem", kRef, "OptionalItem")}},
	{name: "OptionalStoryNode", base: "ModifyNode", fields: []fieldDef{f("optiItem", kRef, "OptionalItem"), f("leadToOpti", kRef, "AlphaNode")}},
	{name: "StatisticAddNode", base: "ModifyNode", fields: []fieldDef{f("obtainStatistic", kRef, "StatisticItem"), f("decission", kInt), f("deciHelp", kBool)}},
	{name: "StatisticCalculationNode", base: "ModifyNode"},
	{name: "SwitchContactNode", base: "ModifyNode"},
	{name: "StartNode", base: "AlphaNode", fields: []fieldDef{f("startContact", kRef, "ContactItem")}},
	{name: "SceneCanvas", fields: []fieldDef{
		f("windows", kRefs, "BaseNode"), hidden("guid", private, "string"),
		f("relObjFolder", kStr), f("rel_prefix", kStr), f("loc_prefix", kStr), f("localized", kBool),
		f("leadToChapter", kRef, "SceneCanvas"), f("myStatistics", kRef, "StatisticList")}},
	{name: "ContactItem", fields: []fieldDef{f("contactName", kStr), f("status", kEnum, "ContactStatus")}},
	{name: "ContactList", fields: []fieldDef{f("contactList", kRefs, "ContactItem")}},
	{name: "OptionalItem", fields: []fieldDef{f("itemName", kStr), f("showItem", kBool), f("belongToDay", kStr)}},
	{name: "OptionalList", fields: []fieldDef{f("optionalList", kRefs, "OptionalItem")}},
	{name: "StatisticItem", fields: []fieldDef{
		f("itemName", kStr), f("showItem", kBool), f("headline", kStr), f("defaultStatText", kStr),
		f("rightStatText", kStr), f("leftStatText", kStr), f("plyrInvolvement", kEnum, "Involvement"),
		f("myRef", kRef, "StatPanelHandler")}},
	{name: "GlobalStatItem", base: "StatisticItem", fields: []fieldDef{f("unpersonal", kBool), f("stayAfterDeath", kBool)}},
	{name: "SpecialStatItem", base: "StatisticItem", fields: []fieldDef{f("refName", kStr), hidden("involveCounter", private, "int")}},
	{name: "StatisticList", fields: []fieldDef{
		f("name", kStr), f("fakeStats", kStr), f("compareInt", kInt),
		f("g_Stats", kArray, "GlobalStatItem"), f("s_Stats", kRefs, "SpecialStatItem")}},
	// The components of the scene derive from MonoBehaviour, marked by
	// their base "MonoBehaviour".
	{name: "StatPanelHandler", base: "MonoBehaviour"},
	{name: "PlayerReferences", base: "MonoBehaviour"},
	{name: "PlayerAlphaScript", base: "MonoBehaviour", fields: []fieldDef{hidden("my", protected, "PlayerReferences")}},
	{name: "PlayerHandler", base: "PlayerAlphaScript", fields: []fieldDef{
		f("enableLoading", kBool), f("myContact", kRef, "ContactItem"),
		f("currentScene", kRef, "SceneCanvas"), f("currentNode", kRef, "AlphaNode"),
		hidden("texting", private, "bool")}},
}

var enums = []string{"ContactStatus", "Involvement"}

func classDefOf(name string) (classDef, bool) {
	for _, c := range classes {
		if c.name == name {
			return c, true
		}
	}
	return classDef{}, false
}

// Assemblies are the assemblies, by name.
func Assemblies() map[string][]byte {
	return map[string][]byte{Corlib: corlib(), Core: core(), Game: game()}
}

// Domain is the assemblies, read.
func Domain() (*clr.Domain, error) {
	var d clr.Domain
	as := Assemblies()
	for _, name := range []string{Corlib, Core, Game} {
		a, err := clr.Read(as[name])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if err := d.Add(a); err != nil {
			return nil, err
		}
	}
	return &d, nil
}

func corlib() []byte {
	obj := &clrtest.Type{Namespace: "System", Name: "Object"}
	value := cls("System", "ValueType", clr.TypeAbstract|ser, obj)
	enum := cls("System", "Enum", clr.TypeAbstract|ser, value)
	attr := cls("System", "Attribute", clr.TypeAbstract, obj)
	list := cls("System.Collections.Generic", "List`1", ser, obj)
	list.Generics = []string{"T"}
	a := clrtest.Asm{Name: Corlib, Types: []*clrtest.Type{obj, value, enum, attr, list}}
	return a.Bytes()
}

func core() []byte {
	const ns = "UnityEngine"
	obj := cls(ns, "Object", 0, sysObject)
	so := cls(ns, "ScriptableObject", 0, obj)
	comp := cls(ns, "Component", 0, obj)
	behav := cls(ns, "Behaviour", 0, comp)
	mb := cls(ns, "MonoBehaviour", 0, behav)
	attr := cls(ns, "SerializeField", clr.TypeSealed, ext(Corlib, "System", "Attribute"))
	sprite := cls(ns, "Sprite", clr.TypeSealed, obj)
	audio := cls(ns, "AudioClip", clr.TypeSealed, obj)
	gui := cls(ns, "GUIContent", ser, sysObject)
	r4 := func(names ...string) []*clrtest.Field {
		fs := make([]*clrtest.Field, len(names))
		for i, n := range names {
			fs[i] = &clrtest.Field{Name: n, Flags: private, Type: clrtest.R4}
		}
		return fs
	}
	rect := cls(ns, "Rect", clr.TypeSealed|ser, sysValue, r4("m_XMin", "m_YMin", "m_Width", "m_Height")...)
	a := clrtest.Asm{Name: Core, Types: []*clrtest.Type{obj, so, comp, behav, mb, attr, sprite, audio, gui, rect}}
	return a.Bytes()
}

func game() []byte {
	types := map[string]*clrtest.Type{}
	var all []*clrtest.Type
	for _, e := range enums {
		t := cls("", e, clr.TypeSealed, sysEnum, &clrtest.Field{Name: "value__", Flags: enumValue, Type: clrtest.I4})
		types[e] = t
		all = append(all, t)
	}
	for _, c := range classes {
		flags := uint32(ser)
		if c.abstract {
			flags |= clr.TypeAbstract
		}
		var base clrtest.Ref
		switch c.base {
		case "":
			base = ext(Core, "UnityEngine", "ScriptableObject")
		case "MonoBehaviour":
			base = ext(Core, "UnityEngine", "MonoBehaviour")
		default:
			base = types[c.base]
		}
		t := cls("", c.name, flags, base)
		types[c.name] = t
		all = append(all, t)
	}
	ref := func(name string) clrtest.Ref {
		if t, ok := types[name]; ok {
			return t
		}
		if len(name) > 12 && name[:12] == "UnityEngine." {
			return ext(Core, "UnityEngine", name[12:])
		}
		panic("scenecanvastest: no class " + name)
	}
	for _, c := range classes {
		t := types[c.name]
		for _, d := range c.fields {
			var typ clrtest.T
			flags := uint16(public)
			switch d.kind {
			case kStr:
				typ = clrtest.String
			case kBool:
				typ = clrtest.Bool
			case kInt:
				typ = clrtest.I4
			case kFloat:
				typ = clrtest.R4
			case kDouble:
				typ = clrtest.R8
			case kRect:
				typ = clrtest.ValueType(ext(Core, "UnityEngine", "Rect"))
			case kEnum:
				typ = clrtest.ValueType(types[d.to])
			case kRef:
				typ = clrtest.Class(ref(d.to))
			case kRefs:
				typ = clrtest.Generic(sysList, clrtest.Class(ref(d.to)))
			case kArray:
				typ = clrtest.Array(clrtest.Class(ref(d.to)))
			case kHidden:
				flags = d.flags
				switch d.to {
				case "string":
					typ = clrtest.String
				case "int":
					typ = clrtest.I4
				case "bool":
					typ = clrtest.Bool
				default:
					typ = clrtest.Class(ref(d.to))
				}
			}
			t.Fields = append(t.Fields, &clrtest.Field{Name: d.name, Flags: flags, Type: typ})
		}
	}
	a := clrtest.Asm{Name: Game, Types: all}
	return a.Bytes()
}

// Fields are the values of an object's saved fields, by name: a string,
// bool, int32, float32, float64, unitytest.Ref or []unitytest.Ref. A
// field not given is written as a value of its own: a string or a
// rectangle that no reader should take, a zero number, a null reference
// or an empty list.
type Fields map[string]any

// Body is the saved data of an object of class name with fields fs.
func Body(name string, fs Fields) []byte {
	var w unitytest.W
	body(&w, name, fs)
	return w.Out()
}

func body(w *unitytest.W, name string, fs Fields) {
	c, ok := classDefOf(name)
	if !ok {
		panic("scenecanvastest: no class " + name)
	}
	if c.base != "" && c.base != "MonoBehaviour" {
		body(w, c.base, fs)
	}
	for _, d := range c.fields {
		v, given := fs[d.name]
		switch d.kind {
		case kStr:
			s, _ := v.(string)
			if !given {
				s = "Alice left this for Bob"
			}
			w.Str(s)
		case kBool:
			b, _ := v.(bool)
			if b {
				w.U8(1)
			} else {
				w.U8(0)
			}
			w.Align()
		case kInt, kEnum:
			i, _ := v.(int32)
			w.I32(i)
		case kFloat:
			x, _ := v.(float32)
			w.F32(x)
		case kDouble:
			x, _ := v.(float64)
			w.U64(math.Float64bits(x))
		case kRect:
			w.F32(1).F32(2).F32(30).F32(40)
		case kRef:
			r, _ := v.(unitytest.Ref)
			w.PPtr(r)
		case kRefs, kArray:
			rs, _ := v.([]unitytest.Ref)
			w.I32(int32(len(rs)))
			for _, r := range rs {
				w.PPtr(r)
			}
		}
	}
}

// Link is what a node leads to: a node of a canvas of the Build, or
// another object of Shared. The zero Link is none.
type Link struct {
	Canvas, Node int
	Path         int64 // an object of Shared by path id, if not 0
	set          bool
}

// To is a link to node n of canvas c of the Build.
func To(c, n int) Link { return Link{Canvas: c, Node: n, set: true} }

// ToObject is a link to the object of Shared with path id path.
func ToObject(path int64) Link { return Link{Path: path, set: true} }

// Node is a node of a canvas.
type Node struct {
	Class                   string // its script class, as "TextNode"
	Next, One, Two, Opti    Link   // leadTo, leadToOne, leadToTwo, leadToOpti
	Hours, Minutes, Seconds float64
	AddTyping               float32
	// Text, if not "", is the c_Text of its content, a TextContentNode
	// that is added to its canvas's windows after the canvas's Nodes.
	// Content, if not "", is the class of a content node of no text
	// to give it instead, as "ImageContentNode".
	Text, Content  string
	OptOne, OptTwo string // the c_Text of decisionOne and decisionTwo, added as Text is
	From           int    // textFrom: the contact's number from 1, 0 for none
	Item           int    // optiItem or obtainOptiItem: the item's number from 1, 0 for none
	EndSwitch      bool
	Fields         Fields // more fields, or fields to write in place of those above
	Body           []byte // if not nil, its data as it is
}

// Canvas is a SceneCanvas.
type Canvas struct {
	Nodes []Node
	Next  int    // leadToChapter: the canvas's number from 1, 0 for none
	Body  []byte // if not nil, its data as it is
}

// Build is a build's data folder holding SceneCanvas graphs: their
// classes' scripts in Scripts; the canvases, their nodes, the contacts,
// the items and an OptionalList in Shared; and in the scene Scene, a
// PlayerHandler if Player is set.
type Build struct {
	Canvases []Canvas
	Contacts []string // the ContactItems' contactName
	Items    []string // the OptionalItems' itemName
	// List is the OptionalList's items, by number from 1; nil lists
	// them all in order. NoList leaves the OptionalList out.
	List   []int
	NoList bool
	Player bool
	// Current is the canvas the PlayerHandler's currentScene is, by
	// number from 1; 0 for none.
	Current int
	// PlayerBody, if not nil, is the PlayerHandler's data as it is.
	PlayerBody []byte
}

// The path ids of Shared's objects.
const (
	firstContact = 100
	firstItem    = 200
	listPath     = 300
	canvasStride = 1000
	playerPath   = 10
)

// ContactPath is the path id of contact i (from 0) in Shared.
func ContactPath(i int) int64 { return firstContact + int64(i) }

// ItemPath is the path id of item i (from 0) in Shared.
func ItemPath(i int) int64 { return firstItem + int64(i) }

// CanvasPath is the path id of canvas c (from 0) in Shared.
func CanvasPath(c int) int64 { return canvasStride * int64(c+1) }

// NodePath is the path id of window n (from 0) of canvas c in Shared.
func NodePath(c, n int) int64 { return CanvasPath(c) + 1 + int64(n) }

// scriptPath is the path id of class name's MonoScript in Scripts.
func scriptPath(name string) int64 {
	for i, c := range classes {
		if c.name == name {
			return int64(i + 1)
		}
	}
	panic("scenecanvastest: no class " + name)
}

func (l Link) ref() unitytest.Ref {
	switch {
	case !l.set:
		return unitytest.Ref{}
	case l.Path != 0:
		return unitytest.Ref{Path: l.Path}
	}
	return unitytest.Ref{Path: NodePath(l.Canvas, l.Node)}
}

// Object writes script object id of class name, from file's point of
// view with Scripts as its first external, into file.
func Object(file *unitytest.File, id int64, name string, body []byte) {
	file.Add(id, 114, unitytest.MonoBehaviour(unitytest.Ref{}, unitytest.Ref{File: 1, Path: scriptPath(name)}, "", body))
}

// FS is the build's data folder.
func (b Build) FS() unitytest.FS {
	gm := unitytest.File{Unity: Unity, Externals: []string{Scripts}}
	gm.Add(1, 141, unitytest.BuildSettings("Assets/Scenes/Garden.unity"))
	scripts := unitytest.File{Unity: Unity}
	for _, c := range classes {
		scripts.Add(scriptPath(c.name), 115, unitytest.MonoScript(c.name, c.name, "", Game+".dll"))
	}
	shared := unitytest.File{Unity: Unity, Externals: []string{Scripts}}
	for i, name := range b.Contacts {
		Object(&shared, ContactPath(i), "ContactItem", Body("ContactItem", Fields{"contactName": name, "status": int32(1)}))
	}
	for i, name := range b.Items {
		Object(&shared, ItemPath(i), "OptionalItem", Body("OptionalItem", Fields{"itemName": name, "belongToDay": "Monday"}))
	}
	if !b.NoList {
		list := b.List
		if list == nil {
			for i := range b.Items {
				list = append(list, i+1)
			}
		}
		refs := make([]unitytest.Ref, len(list))
		for i, n := range list {
			refs[i] = unitytest.Ref{Path: ItemPath(n - 1)}
		}
		Object(&shared, listPath, "OptionalList", Body("OptionalList", Fields{"optionalList": refs}))
	}
	for c, cv := range b.Canvases {
		var windows []unitytest.Ref
		for i := range cv.Nodes {
			windows = append(windows, unitytest.Ref{Path: NodePath(c, i)})
		}
		next := int64(len(cv.Nodes))
		content := func(class, text string) unitytest.Ref {
			id := NodePath(c, int(next))
			next++
			fs := Fields{}
			if class == "" {
				class, fs["c_Text"] = "TextContentNode", text
			}
			Object(&shared, id, class, Body(class, fs))
			windows = append(windows, unitytest.Ref{Path: id})
			return unitytest.Ref{Path: id}
		}
		for i, n := range cv.Nodes {
			if n.Body != nil {
				Object(&shared, NodePath(c, i), n.Class, n.Body)
				continue
			}
			fs := Fields{
				"leadTo": n.Next.ref(), "leadToOne": n.One.ref(), "leadToTwo": n.Two.ref(),
				"leadToOpti": n.Opti.ref(),
				"hours":      n.Hours, "minutes": n.Minutes, "seconds": n.Seconds,
				"addiTypingTime": n.AddTyping, "endSwitch": n.EndSwitch,
				"hasInputs": int32(1), "decission": int32(2),
			}
			if n.Text != "" || n.Content != "" {
				fs["content"] = content(n.Content, n.Text)
			}
			if n.OptOne != "" {
				fs["decisionOne"] = content("", n.OptOne)
			}
			if n.OptTwo != "" {
				fs["decisionTwo"] = content("", n.OptTwo)
			}
			if n.From > 0 {
				fs["textFrom"] = unitytest.Ref{Path: ContactPath(n.From - 1)}
			}
			if n.Item > 0 {
				fs["optiItem"] = unitytest.Ref{Path: ItemPath(n.Item - 1)}
				fs["obtainOptiItem"] = unitytest.Ref{Path: ItemPath(n.Item - 1)}
			}
			fs["startContact"] = unitytest.Ref{Path: ContactPath(0)}
			for k, v := range n.Fields {
				fs[k] = v
			}
			Object(&shared, NodePath(c, i), n.Class, Body(n.Class, fs))
		}
		body := cv.Body
		if body == nil {
			var to unitytest.Ref
			if cv.Next > 0 {
				to = unitytest.Ref{Path: CanvasPath(cv.Next - 1)}
			}
			body = Body("SceneCanvas", Fields{"windows": windows, "leadToChapter": to,
				"rel_prefix": "Bob_" + fmt.Sprint(c+1), "localized": true})
		}
		Object(&shared, CanvasPath(c), "SceneCanvas", body)
	}
	level := unitytest.File{Unity: Unity, Externals: []string{Scripts, Shared}}
	if b.Player {
		var cur unitytest.Ref
		if b.Current > 0 {
			cur = unitytest.Ref{File: 2, Path: CanvasPath(b.Current - 1)}
		}
		body := b.PlayerBody
		if body == nil {
			body = Body("PlayerHandler", Fields{"enableLoading": true, "currentScene": cur,
				"myContact": unitytest.Ref{File: 2, Path: ContactPath(0)}})
		}
		level.Add(playerPath, 114, unitytest.MonoBehaviour(unitytest.Ref{Path: playerPath + 1},
			unitytest.Ref{File: 1, Path: scriptPath("PlayerHandler")}, "", body))
		level.Add(playerPath+1, 1, unitytest.GameObject("Phone", unitytest.Ref{Path: playerPath}))
	}
	return unitytest.FS{Managers: gm.Bytes(), Scripts: scripts.Bytes(), Shared: shared.Bytes(), Scene: level.Bytes()}
}
