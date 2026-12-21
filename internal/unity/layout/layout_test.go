package layout_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/clr/clrtest"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/layout"
	"github.com/robdevops/storyengine/internal/unity/unitytest"
)

const (
	corlib = "mscorlib"
	core   = "UnityEngine.CoreModule"
	game   = "Assembly-CSharp"

	private   = 0x1
	public    = clr.FieldPublic
	static    = clr.FieldStatic
	enumValue = 0x606
	ser       = clr.TypeSerializable
)

func sys(name string) *clrtest.Ext { return &clrtest.Ext{Asm: corlib, Namespace: "System", Name: name} }
func ue(name string) *clrtest.Ext {
	return &clrtest.Ext{Asm: core, Namespace: "UnityEngine", Name: name}
}
func events(name string) *clrtest.Ext {
	return &clrtest.Ext{Asm: core, Namespace: "UnityEngine.Events", Name: name}
}

var (
	sysObject = sys("Object")
	sysValue  = sys("ValueType")
	sysEnum   = sys("Enum")
	sysMulti  = sys("MulticastDelegate")
	sysList   = &clrtest.Ext{Asm: corlib, Namespace: "System.Collections.Generic", Name: "List`1"}
	sysDict   = &clrtest.Ext{Asm: corlib, Namespace: "System.Collections.Generic", Name: "Dictionary`2"}
	serialize = ue("SerializeField")
)

func base(t clrtest.T) *clrtest.T { return clrtest.Ptr(t) }

// corlibAsm is the runtime's types that the rules look through.
func corlibAsm() []byte {
	obj := &clrtest.Type{Namespace: "System", Name: "Object"}
	value := &clrtest.Type{Namespace: "System", Name: "ValueType", Flags: clr.TypeAbstract | ser, Base: base(clrtest.Class(obj))}
	enum := &clrtest.Type{Namespace: "System", Name: "Enum", Flags: clr.TypeAbstract | ser, Base: base(clrtest.Class(value))}
	del := &clrtest.Type{Namespace: "System", Name: "Delegate", Flags: clr.TypeAbstract | ser, Base: base(clrtest.Class(obj))}
	multi := &clrtest.Type{Namespace: "System", Name: "MulticastDelegate", Flags: clr.TypeAbstract | ser, Base: base(clrtest.Class(del))}
	version := &clrtest.Type{Namespace: "System", Name: "Version", Flags: ser, Base: base(clrtest.Class(obj)),
		Fields: []*clrtest.Field{{Name: "major", Flags: public, Type: clrtest.I4}}}
	a := clrtest.Asm{Name: corlib, Types: []*clrtest.Type{obj, value, enum, del, multi, version}}
	return a.Bytes()
}

// coreAsm is the engine's: its object classes, SerializeField and the
// UnityEvent classes, as Unity 2019 defines them.
func coreAsm() []byte {
	cls := func(ns, name string, flags uint32, b clrtest.Ref, fs ...*clrtest.Field) *clrtest.Type {
		return &clrtest.Type{Namespace: ns, Name: name, Flags: flags, Base: base(clrtest.Class(b)), Fields: fs}
	}
	obj := cls("UnityEngine", "Object", 0, sysObject)
	comp := cls("UnityEngine", "Component", 0, obj)
	behav := cls("UnityEngine", "Behaviour", 0, comp)
	mono := cls("UnityEngine", "MonoBehaviour", 0, behav)
	so := cls("UnityEngine", "ScriptableObject", 0, obj)
	sprite := cls("UnityEngine", "Sprite", 0, obj)
	attr := cls("UnityEngine", "SerializeField", clr.TypeSealed, sys("Attribute"))
	enum := func(name string) *clrtest.Type {
		return cls("UnityEngine.Events", name, clr.TypeSealed, sysEnum, &clrtest.Field{Name: "value__", Flags: enumValue, Type: clrtest.I4})
	}
	mode, state := enum("PersistentListenerMode"), enum("UnityEventCallState")
	sf := []clrtest.Ref{serialize}
	args := cls("UnityEngine.Events", "ArgumentCache", ser, sysObject,
		&clrtest.Field{Name: "m_ObjectArgument", Flags: private, Type: clrtest.Class(obj), Attrs: sf},
		&clrtest.Field{Name: "m_ObjectArgumentAssemblyTypeName", Flags: private, Type: clrtest.String, Attrs: sf},
		&clrtest.Field{Name: "m_IntArgument", Flags: private, Type: clrtest.I4, Attrs: sf},
		&clrtest.Field{Name: "m_FloatArgument", Flags: private, Type: clrtest.R4, Attrs: sf},
		&clrtest.Field{Name: "m_StringArgument", Flags: private, Type: clrtest.String, Attrs: sf},
		&clrtest.Field{Name: "m_BoolArgument", Flags: private, Type: clrtest.Bool, Attrs: sf})
	call := cls("UnityEngine.Events", "PersistentCall", ser, sysObject,
		&clrtest.Field{Name: "m_Target", Flags: private, Type: clrtest.Class(obj), Attrs: sf},
		&clrtest.Field{Name: "m_MethodName", Flags: private, Type: clrtest.String, Attrs: sf},
		&clrtest.Field{Name: "m_Mode", Flags: private, Type: clrtest.ValueType(mode), Attrs: sf},
		&clrtest.Field{Name: "m_Arguments", Flags: private, Type: clrtest.Class(args), Attrs: sf},
		&clrtest.Field{Name: "m_CallState", Flags: private, Type: clrtest.ValueType(state), Attrs: sf})
	group := cls("UnityEngine.Events", "PersistentCallGroup", ser, sysObject,
		&clrtest.Field{Name: "m_Calls", Flags: private, Type: clrtest.Generic(sysList, clrtest.Class(call)), Attrs: sf})
	eventBase := cls("UnityEngine.Events", "UnityEventBase", clr.TypeAbstract|ser, sysObject,
		&clrtest.Field{Name: "m_Invokable", Flags: private, Type: clrtest.Object},
		&clrtest.Field{Name: "m_PersistentCalls", Flags: private, Type: clrtest.Class(group), Attrs: sf})
	event1 := cls("UnityEngine.Events", "UnityEvent`1", clr.TypeAbstract|ser, eventBase)
	event1.Generics = []string{"T0"}
	a := clrtest.Asm{Name: core, Types: []*clrtest.Type{obj, comp, behav, mono, so, sprite, attr, mode, state, args, call, group, eventBase, event1}}
	return a.Bytes()
}

// gardenAsm is a game's scripts, one for each rule.
func gardenAsm() []byte {
	var ts []*clrtest.Type
	typ := func(name string, flags uint32, b clrtest.T, fs ...*clrtest.Field) *clrtest.Type {
		t := &clrtest.Type{Namespace: "Garden", Name: name, Flags: flags, Base: base(b), Fields: fs}
		ts = append(ts, t)
		return t
	}
	f := func(name string, flags uint16, t clrtest.T, attrs ...clrtest.Ref) *clrtest.Field {
		return &clrtest.Field{Name: name, Flags: flags, Type: t, Attrs: attrs}
	}
	mono := clrtest.Class(ue("MonoBehaviour"))
	mood := typ("Mood", clr.TypeSealed, clrtest.Class(sysEnum), f("value__", enumValue, clrtest.U1))
	size := typ("Size", clr.TypeSealed, clrtest.Class(sysEnum), f("value__", enumValue, clrtest.I8))
	seed := typ("Seed", clr.TypeSealed|ser, clrtest.Class(sysValue), f("count", public, clrtest.I4), f("ripe", public, clrtest.Bool))
	link := typ("Link", ser, clrtest.Class(sysObject), f("n", public, clrtest.I4))
	link.Fields = append(link.Fields, f("next", public, clrtest.Class(link)))
	plain := typ("Plain", 0, clrtest.Class(sysObject), f("n", public, clrtest.I4))
	abstract := typ("Shape", clr.TypeAbstract|ser, clrtest.Class(sysObject), f("n", public, clrtest.I4))
	iface := typ("IThing", clr.TypeInterface|clr.TypeAbstract, clrtest.T{})
	iface.Base = nil
	callback := typ("Callback", clr.TypeSealed|ser, clrtest.Class(sysMulti))
	keeper := typ("Keeper`1", clr.TypeAbstract, clrtest.Class(ue("ScriptableObject")))
	keeper.Generics = []string{"T"}
	gate := typ("Gate", 0, clrtest.Generic(keeper, clrtest.I4))
	aliceEvent := typ("AliceEvent", ser, clrtest.Generic(events("UnityEvent`1"), clrtest.String))
	holder := typ("Holder`1", clr.TypeAbstract, mono,
		f("item", public, clrtest.Var(0)), f("items", public, clrtest.Generic(sysList, clrtest.Var(0))))
	holder.Generics = []string{"T"}
	tree := typ("Tree", ser, clrtest.Class(sysObject), f("leaves", public, clrtest.I4))
	oak := typ("Oak", ser, clrtest.Class(tree), f("acorns", public, clrtest.I4))
	nest := typ("Nest", ser, clrtest.Class(sysObject))
	nest.Fields = []*clrtest.Field{f("kids", public, clrtest.Generic(sysList, clrtest.Class(nest))),
		f("curves", public, clrtest.Array(clrtest.Class(ue("AnimationCurve"))))}

	typ("Prims", 0, mono,
		f("open", public, clrtest.Bool), f("b", public, clrtest.U1), f("sb", public, clrtest.I1),
		f("s", public, clrtest.I2), f("us", public, clrtest.U2), f("c", public, clrtest.Char),
		f("i", public, clrtest.I4), f("u", public, clrtest.U4), f("l", public, clrtest.I8),
		f("ul", public, clrtest.U8), f("f", public, clrtest.R4), f("d", public, clrtest.R8))
	typ("Strings", 0, mono, f("a", public, clrtest.String), f("b", public, clrtest.String))
	typ("Fields", 0, mono,
		f("shared", public|static, clrtest.I4), f("max", public|static|clr.FieldLiteral, clrtest.I4),
		f("fixed", public|clr.FieldInitOnly, clrtest.I4), f("temp", public|clr.FieldNotSerialized, clrtest.I4),
		f("secret", private, clrtest.I4), f("kept", private, clrtest.I4, serialize), f("shown", public, clrtest.I4))
	typ("Enums", 0, mono, f("mood", public, clrtest.ValueType(mood)), f("size", public, clrtest.ValueType(size)))
	typ("Lists", 0, mono,
		f("nums", public, clrtest.Array(clrtest.I4)), f("names", public, clrtest.Generic(sysList, clrtest.String)),
		f("raw", public, clrtest.Array(clrtest.U1)), f("jagged", public, clrtest.Array(clrtest.Array(clrtest.I4))),
		f("listOfArrays", public, clrtest.Generic(sysList, clrtest.Array(clrtest.I4))),
		f("dict", public, clrtest.Generic(sysDict, clrtest.String, clrtest.I4)), f("any", public, clrtest.Object),
		f("flags", public, clrtest.Array(clrtest.Bool)))
	typ("Structs", 0, mono,
		f("seed", public, clrtest.ValueType(seed)), f("seeds", public, clrtest.Array(clrtest.ValueType(seed))),
		f("plain", public, clrtest.Class(plain)), f("shape", public, clrtest.Class(abstract)),
		f("thing", public, clrtest.Class(iface)), f("callback", public, clrtest.Class(callback)),
		f("version", public, clrtest.Class(sys("Version"))), f("oak", public, clrtest.Class(oak)))
	typ("Deep", 0, mono, f("link", public, clrtest.Class(link)))
	typ("Nests", 0, mono, f("kids", public, clrtest.Generic(sysList, clrtest.Class(nest))))
	typ("Refs", 0, mono,
		f("pic", public, clrtest.Class(ue("Sprite"))), f("gate", public, clrtest.Class(gate)),
		f("gates", public, clrtest.Generic(sysList, clrtest.Class(gate))))
	typ("AliceSays", 0, clrtest.Generic(holder, clrtest.Class(gate)), f("line", public, clrtest.String))
	typ("Builtins", 0, mono,
		f("pos", public, clrtest.ValueType(ue("Vector3"))), f("col", public, clrtest.ValueType(ue("Color"))),
		f("c32", public, clrtest.ValueType(ue("Color32"))), f("rect", public, clrtest.ValueType(ue("Rect"))),
		f("mask", public, clrtest.ValueType(ue("LayerMask"))), f("at", public, clrtest.ValueType(ue("Vector2Int"))))
	typ("Curves", 0, mono, f("curve", public, clrtest.Class(ue("AnimationCurve"))), f("grad", public, clrtest.Class(ue("Gradient"))))
	pair := typ("Pair`1", ser, clrtest.Class(sysObject), f("left", public, clrtest.Var(0)), f("right", public, clrtest.Var(0)))
	pair.Generics = []string{"T"}
	typ("Generics", 0, mono, f("pair", public, clrtest.Generic(pair, clrtest.I4)),
		f("dict", public, clrtest.Generic(sysDict, clrtest.String, clrtest.I4)), f("n", public, clrtest.I4))
	typ("Events", 0, mono, f("onOpen", public, clrtest.Class(aliceEvent)))
	typ("Styled", 0, mono, f("style", public, clrtest.Class(ue("GUIStyle"))))
	lost := &clrtest.Ext{Asm: "Elsewhere", Namespace: "Garden", Name: "Lost"}
	typ("Missing", 0, mono, f("lost", public, clrtest.Class(lost)))
	stray := typ("Stray", 0, clrtest.Class(lost))
	typ("Strays", 0, mono, f("stray", public, clrtest.Class(stray)))
	a := clrtest.Asm{Name: game, Types: ts}
	return a.Bytes()
}

func domain(t testing.TB) *clr.Domain {
	var d clr.Domain
	for _, b := range [][]byte{corlibAsm(), coreAsm(), gardenAsm()} {
		a, err := clr.Read(b)
		if err != nil {
			t.Fatal(err)
		}
		if err := d.Add(a); err != nil {
			t.Fatal(err)
		}
	}
	return &d
}

func script(t *testing.T, name string) *layout.Node {
	t.Helper()
	n, err := layout.New(layout.CLR(domain(t))).Script(game+".dll", "Garden", name)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// show writes v briefly: structs as {name:value …}, lists as [v …].
func show(v layout.Value) string {
	switch v.Kind {
	case layout.KindBool:
		return fmt.Sprint(v.Bool)
	case layout.KindInt:
		return fmt.Sprint(v.Int)
	case layout.KindUint:
		return fmt.Sprint(v.Uint)
	case layout.KindFloat:
		return fmt.Sprint(v.Float)
	case layout.KindString:
		return fmt.Sprintf("%q", v.String)
	case layout.KindPPtr:
		return fmt.Sprintf("@%d:%d", v.PPtr.FileID, v.PPtr.PathID)
	case layout.KindList:
		var s []string
		for _, i := range v.Items {
			s = append(s, show(i))
		}
		return "[" + strings.Join(s, " ") + "]"
	case layout.KindStruct:
		var s []string
		for _, f := range v.Fields {
			s = append(s, f.Name+":"+show(f.Value))
		}
		return "{" + strings.Join(s, " ") + "}"
	}
	return "?"
}

// check decodes body by script name's layout and compares it with want;
// with any byte more, or any less, it must fail.
func check(t *testing.T, name string, body []byte, want string) {
	t.Helper()
	n := script(t, name)
	v, err := layout.Decode(n, body)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if got := show(v); got != want {
		t.Errorf("%s:\n got %s\nwant %s", name, got, want)
	}
	if _, err := layout.Decode(n, append(slices.Clone(body), 0, 0, 0, 0)); !errors.Is(err, layout.ErrFormat) {
		t.Errorf("%s: 4 bytes more: %v", name, err)
	}
	if len(body) > 0 {
		if _, err := layout.Decode(n, body[:len(body)-1]); !errors.Is(err, layout.ErrFormat) {
			t.Errorf("%s: a byte less: %v", name, err)
		}
	}
}

func TestPrims(t *testing.T) {
	var w unitytest.W
	w.U8(1).Align().U8(200).Align().U8(0xff).Align()
	w.U16(0xfffe).Align().U16(65000).Align().U16('A').Align()
	w.I32(-7).U32(7).U64(1 << 40).U64(1 << 63).F32(1.5).U64(0x4004000000000000)
	check(t, "Prims", w.Out(), "{open:true b:200 sb:-1 s:-2 us:65000 c:65 i:-7 u:7 l:1099511627776 ul:9223372036854775808 f:1.5 d:2.5}")
}

func TestStrings(t *testing.T) {
	var w unitytest.W
	w.Str("Alice").Str("Bob ☕")
	check(t, "Strings", w.Out(), `{a:"Alice" b:"Bob ☕"}`)
}

// TestEndPadding: Unity leaves out the padding at the end of an object,
// and data with it reads the same.
func TestEndPadding(t *testing.T) {
	var w unitytest.W
	w.Str("Alice").Str("Bob")
	b := w.Out()
	if len(b)%4 == 0 {
		t.Fatal("no padding left out")
	}
	n := script(t, "Strings")
	v, err := layout.Decode(n, append(b, 0))
	if err != nil || show(v) != `{a:"Alice" b:"Bob"}` {
		t.Errorf("padded: %s, %v", show(v), err)
	}
}

func TestFields(t *testing.T) {
	var w unitytest.W
	check(t, "Fields", w.I32(3).I32(4).Out(), "{kept:3 shown:4}")
}

func TestEnums(t *testing.T) {
	var w unitytest.W
	check(t, "Enums", w.U8(2).Align().U64(1<<33).Out(), "{mood:2 size:8589934592}")
	if n := script(t, "Enums"); n.Field("mood").Type != "Garden.Mood" {
		t.Errorf("enum type %q", n.Field("mood").Type)
	}
}

func TestLists(t *testing.T) {
	var w unitytest.W
	w.I32(2).I32(10).I32(20)
	w.I32(2).Str("Alice").Str("Bob")
	w.Bytes([]byte{9, 8, 7, 6, 5})
	w.I32(3).U8(1).U8(0).U8(1).Align()
	check(t, "Lists", w.Out(), `{nums:[10 20] names:["Alice" "Bob"] raw:[9 8 7 6 5] flags:[true false true]}`)
}

func TestStructs(t *testing.T) {
	var w unitytest.W
	w.I32(5).U8(1).Align()
	w.I32(2).I32(1).U8(0).Align().I32(2).U8(1).Align()
	w.I32(3).I32(4)
	check(t, "Structs", w.Out(), "{seed:{count:5 ripe:true} seeds:[{count:1 ripe:false} {count:2 ripe:true}] oak:{leaves:3 acorns:4}}")
}

// TestDepth: a class that holds itself is saved MaxDepth deep.
func TestDepth(t *testing.T) {
	var w unitytest.W
	want := ""
	for i := range layout.MaxDepth {
		w.I32(int32(i))
		want += fmt.Sprintf("{n:%d", i)
		if i < layout.MaxDepth-1 {
			want += " next:"
		}
	}
	want = "{link:" + want + strings.Repeat("}", layout.MaxDepth) + "}"
	check(t, "Deep", w.Out(), want)
}

// TestDeepLists: lists at every depth, down to an engine struct's list
// of keys inside the deepest saved class.
func TestDeepLists(t *testing.T) {
	var w unitytest.W
	want := ""
	w.I32(1)
	for range layout.MaxDepth - 1 {
		w.I32(1)
		want += "{kids:["
	}
	w.I32(1).I32(1).F32(1).F32(2).F32(0).F32(0).I32(0).F32(0).F32(0).I32(2).I32(2).I32(4)
	want += "{curves:[{m_Curve:[{time:1 value:2 inSlope:0 outSlope:0 weightedMode:0 inWeight:0 outWeight:0}] " +
		"m_PreInfinity:2 m_PostInfinity:2 m_RotationOrder:4}]}"
	for range layout.MaxDepth - 1 {
		w.I32(0)
		want += "] curves:[]}"
	}
	check(t, "Nests", w.Out(), "{kids:["+want+"]}")
}

func TestRefs(t *testing.T) {
	var w unitytest.W
	w.PPtr(unitytest.Ref{File: 1, Path: 42}).PPtr(unitytest.Ref{Path: -3})
	w.I32(1).PPtr(unitytest.Ref{File: 2, Path: 9})
	check(t, "Refs", w.Out(), "{pic:@1:42 gate:@0:-3 gates:[@2:9]}")
	if n := script(t, "Refs"); n.Field("gate").Type != "Garden.Gate" {
		t.Errorf("reference type %q", n.Field("gate").Type)
	}
}

// TestGenericBase: a base class's fields come first, its type parameter
// given by the class.
func TestGenericBase(t *testing.T) {
	var w unitytest.W
	w.PPtr(unitytest.Ref{Path: 1}).I32(1).PPtr(unitytest.Ref{Path: 2}).Str("Hello, Bob")
	check(t, "AliceSays", w.Out(), `{item:@0:1 items:[@0:2] line:"Hello, Bob"}`)
}

func TestBuiltins(t *testing.T) {
	var w unitytest.W
	w.F32(1).F32(2).F32(3)
	w.F32(0.5).F32(0.25).F32(1).F32(1)
	w.U32(0x80402010)
	w.F32(1).F32(2).F32(30).F32(40)
	w.U32(5)
	w.I32(-1).I32(2)
	check(t, "Builtins", w.Out(), "{pos:{x:1 y:2 z:3} col:{r:0.5 g:0.25 b:1 a:1} c32:{rgba:2151686160} "+
		"rect:{x:1 y:2 width:30 height:40} mask:{m_Bits:5} at:{x:-1 y:2}}")
}

func TestCurves(t *testing.T) {
	var w unitytest.W
	w.I32(1).F32(0).F32(1).F32(0).F32(0).I32(0).F32(0.5).F32(0.5)
	w.I32(2).I32(2).I32(4)
	for i := range 8 {
		w.F32(float32(i)).F32(0).F32(0).F32(1)
	}
	for i := range 16 {
		w.U16(uint16(i))
	}
	w.I32(0).U8(2).U8(3).Align()
	n := script(t, "Curves")
	v, err := layout.Decode(n, w.Out())
	if err != nil {
		t.Fatal(err)
	}
	curve, _ := v.Get("curve", "m_Curve")
	if len(curve.Items) != 1 || show(curve.Items[0]) != "{time:0 value:1 inSlope:0 outSlope:0 weightedMode:0 inWeight:0.5 outWeight:0.5}" {
		t.Errorf("curve %s", show(curve))
	}
	if post, _ := v.Get("curve", "m_PostInfinity"); post.Int != 2 {
		t.Errorf("post-infinity %d", post.Int)
	}
	key, _ := v.Get("grad", "key7", "r")
	atime, _ := v.Get("grad", "atime7")
	alphas, _ := v.Get("grad", "m_NumAlphaKeys")
	if key.Float != 7 || atime.Uint != 15 || alphas.Uint != 3 {
		t.Errorf("gradient %s", show(v.Fields[1].Value))
	}
	if _, err := layout.Decode(n, append(w.Out(), 0, 0, 0, 0)); err == nil {
		t.Error("4 bytes more read")
	}
}

// TestUnityEvent: an event's persistent calls follow from the rules.
func TestUnityEvent(t *testing.T) {
	var w unitytest.W
	w.I32(1)
	w.PPtr(unitytest.Ref{Path: 5}).Str("Open").I32(5)
	w.PPtr(unitytest.Ref{}).Str("").I32(3).F32(0).Str("Alice").U8(1).Align()
	w.I32(2)
	check(t, "Events", w.Out(), `{onOpen:{m_PersistentCalls:{m_Calls:[{m_Target:@0:5 m_MethodName:"Open" m_Mode:5 `+
		`m_Arguments:{m_ObjectArgument:@0:0 m_ObjectArgumentAssemblyTypeName:"" m_IntArgument:3 m_FloatArgument:0 `+
		`m_StringArgument:"Alice" m_BoolArgument:true} m_CallState:2}]}}}`)
}

func TestNotFound(t *testing.T) {
	l := layout.New(layout.CLR(domain(t)))
	for _, name := range []string{"Missing", "Strays", "Styled", "Nobody"} {
		if _, err := l.Script(game, "Garden", name); !errors.Is(err, layout.ErrFormat) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// TestExact: data a byte short, a byte over or with a bad length fails.
func TestExact(t *testing.T) {
	n := script(t, "Lists")
	var w unitytest.W
	w.I32(0).I32(0).I32(0).I32(0)
	if _, err := layout.Decode(n, w.Out()); err != nil {
		t.Fatal(err)
	}
	if _, err := layout.Decode(n, append(w.Out(), 1)); !errors.Is(err, layout.ErrFormat) {
		t.Errorf("a byte over: %v", err)
	}
	if _, err := layout.Decode(n, w.Out()[:15]); !errors.Is(err, layout.ErrFormat) {
		t.Errorf("a byte short: %v", err)
	}
	var big unitytest.W
	big.I32(1 << 30).I32(0).I32(0).I32(0)
	if _, err := layout.Decode(n, big.Out()); !errors.Is(err, layout.ErrFormat) {
		t.Errorf("a long length: %v", err)
	}
}

// TestBounded: a list of values that take no bytes is held to 65,536
// items, and all values to MaxValues.
func TestBounded(t *testing.T) {
	empty := &layout.Node{Kind: layout.KindStruct}
	n := &layout.Node{Kind: layout.KindList, Elem: empty}
	for _, c := range []int32{1<<16 + 1, layout.MaxValues + 1} {
		var w unitytest.W
		w.I32(c)
		if _, err := layout.Decode(n, w.Out()); !errors.Is(err, layout.ErrFormat) {
			t.Errorf("%d empty values: %v", c, err)
		}
	}
	outer := &layout.Node{Kind: layout.KindList, Elem: n}
	var lists unitytest.W
	lists.I32(3).I32(1 << 15).I32(1 << 15).I32(1)
	if _, err := layout.Decode(outer, lists.Out()); !errors.Is(err, layout.ErrFormat) {
		t.Errorf("empty values in lists: %v", err)
	}
	var bools unitytest.W
	bools.I32(layout.MaxValues)
	bools.Raw(make([]byte, layout.MaxValues))
	flags := &layout.Node{Kind: layout.KindList, Elem: &layout.Node{Kind: layout.KindBool, Prim: layout.Bool}}
	if _, err := layout.Decode(flags, bools.Out()); !errors.Is(err, layout.ErrFormat) {
		t.Errorf("too many values: %v", err)
	}
	var ok unitytest.W
	ok.I32(1000)
	if v, err := layout.Decode(n, ok.Out()); err != nil || len(v.Items) != 1000 {
		t.Errorf("1000 empty values: %d, %v", len(v.Items), err)
	}
}

func FuzzDecode(f *testing.F) {
	d := domain(f)
	l := layout.New(layout.CLR(d))
	var nodes []*layout.Node
	for _, name := range []string{"Prims", "Strings", "Lists", "Structs", "Deep", "Refs", "AliceSays", "Builtins", "Curves", "Events"} {
		n, err := l.Script(game, "Garden", name)
		if err != nil {
			f.Fatal(err)
		}
		nodes = append(nodes, n)
	}
	var w unitytest.W
	f.Add(uint8(2), w.I32(1).I32(5).I32(1).Str("Bob").Out())
	f.Add(uint8(9), make([]byte, 40))
	f.Fuzz(func(t *testing.T, which uint8, b []byte) {
		n := nodes[int(which)%len(nodes)]
		if v, err := layout.Decode(n, b); err == nil && v.Kind != layout.KindStruct {
			t.Errorf("decoded a %d", v.Kind)
		}
	})
}

// TestVersions: what is saved follows the version of Unity: a generic
// class from 2020.1 on, a Keyframe's weights from 2018.1 on, and a
// Gradient's colours as Color32s before 5.6.
func TestVersions(t *testing.T) {
	d := domain(t)
	decode := func(v unity.Version, name string, body []byte) string {
		t.Helper()
		n, err := layout.NewFor(layout.CLR(d), v).Script(game+".dll", "Garden", name)
		if err != nil {
			t.Fatal(err)
		}
		got, err := layout.Decode(n, body)
		if err != nil {
			t.Fatalf("%v %s: %v", v, name, err)
		}
		return show(got)
	}
	var w unitytest.W
	w.I32(3).I32(4).I32(5)
	if got := decode(unity.Unity2020, "Generics", w.Out()); got != "{pair:{left:3 right:4} n:5}" {
		t.Errorf("2020.1: %s", got)
	}
	var w2 unitytest.W
	w2.I32(5)
	if got := decode(unity.Unity2019, "Generics", w2.Out()); got != "{n:5}" {
		t.Errorf("2019.1: %s", got)
	}

	var c unitytest.W
	c.I32(1).F32(0).F32(1).F32(0).F32(0)
	c.I32(2).I32(2).I32(4)
	for i := range 8 {
		c.U32(uint32(i))
	}
	for i := range 16 {
		c.U16(uint16(i))
	}
	c.I32(0).U8(2).U8(3).Align()
	if got := decode(unity.Version{Major: 5, Minor: 5}, "Curves", c.Out()); !strings.Contains(got, "{time:0 value:1 inSlope:0 outSlope:0}") ||
		!strings.Contains(got, "key7:{rgba:7}") || !strings.Contains(got, "m_Mode:0") {
		t.Errorf("5.5: %s", got)
	}
}
