// Package chatvmtest builds, for tests, a small invented chat game
// between Alice and Bob, of the shape package chatvm plays.
package chatvmtest

import (
	"encoding/binary"
	"math"
	"testing"

	"github.com/robdevops/storyengine/internal/chatcode"
	"github.com/robdevops/storyengine/internal/chatvm"
	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/clr/clrtest"
)

// code writes IL with labels: branches and switches name the label they
// go to, and are given their offsets once the code is written.
type code struct{ items []item }

type item struct {
	ins      clrtest.Ins
	size     int
	label    string
	op       byte
	to       []string
	isSwitch bool
}

func newCode() *code { return &code{} }

func (c *code) in(in clrtest.Ins, size int) *code {
	c.items = append(c.items, item{ins: in, size: size})
	return c
}

func (c *code) op(op uint16) *code { return c.in(clrtest.Op(op), 1) }

func (c *code) tok(in clrtest.Ins) *code { return c.in(in, 5) }

func (c *code) str(s string) *code { return c.tok(clrtest.Ldstr(s)) }

func (c *code) ldc(n int32) *code {
	switch {
	case n >= -1 && n <= 8:
		return c.in(clrtest.LdcI4(n), 1)
	case n >= -128 && n <= 127:
		return c.in(clrtest.LdcI4(n), 2)
	}
	return c.in(clrtest.LdcI4(n), 5)
}

func (c *code) ldcR4(f float32) *code {
	return c.in(clrtest.Op(0x22, binary.LittleEndian.AppendUint32(nil, math.Float32bits(f))...), 5)
}

func (c *code) label(l string) *code {
	c.items = append(c.items, item{label: l})
	return c
}

func (c *code) br(op byte, l string) *code {
	c.items = append(c.items, item{op: op, to: []string{l}, size: 5})
	return c
}

func (c *code) sw(ls ...string) *code {
	c.items = append(c.items, item{to: ls, isSwitch: true, size: 5 + 4*len(ls)})
	return c
}

func (c *code) done() []clrtest.Ins {
	at := map[string]int{}
	off := 0
	for _, it := range c.items {
		if it.label != "" {
			at[it.label] = off
		}
		off += it.size
	}
	var out []clrtest.Ins
	off = 0
	for _, it := range c.items {
		end := off + it.size
		switch {
		case it.label != "":
		case it.isSwitch:
			var ts []int32
			for _, l := range it.to {
				ts = append(ts, int32(at[l]-end))
			}
			out = append(out, clrtest.Switch(ts...))
		case it.to != nil:
			out = append(out, clrtest.Op(uint16(it.op), binary.LittleEndian.AppendUint32(nil, uint32(int32(at[it.to[0]]-end)))...))
		default:
			out = append(out, it.ins)
		}
		off = end
	}
	return out
}

const (
	corlib = "mscorlib"
	unity  = "UnityEngine"

	ldarg0  = 0x02
	ldarg1  = 0x03
	ldarg2  = 0x04
	ldarg3  = 0x05
	ldnull  = 0x14
	dup     = 0x25
	pop     = 0x26
	ret     = 0x2a
	stloc0  = 0x0a
	ldloc0  = 0x06
	opBr    = 0x38
	opBrf   = 0x39
	opBneUn = 0x40

	public   = 0x0006
	static   = 0x0010
	virtual  = 0x0040 | 0x0080
	newslot  = 0x0100
	abstract = 0x0400
	ctorFl   = 0x1886
	explicit = 0x1e1 // private final virtual hidebysig newslot
)

var (
	sysObject  = &clrtest.Ext{Asm: corlib, Namespace: "System", Name: "Object"}
	sysEnum    = &clrtest.Ext{Asm: corlib, Namespace: "System", Name: "Enum"}
	sysValue   = &clrtest.Ext{Asm: corlib, Namespace: "System", Name: "ValueType"}
	sysString  = &clrtest.Ext{Asm: corlib, Namespace: "System", Name: "String"}
	sysIEnum   = &clrtest.Ext{Asm: corlib, Namespace: "System.Collections", Name: "IEnumerator"}
	sysList    = &clrtest.Ext{Asm: corlib, Namespace: "System.Collections.Generic", Name: "List`1"}
	mono       = &clrtest.Ext{Asm: unity, Namespace: "UnityEngine", Name: "MonoBehaviour"}
	coroutineT = &clrtest.Ext{Asm: unity, Namespace: "UnityEngine", Name: "Coroutine"}
	waitSecs   = &clrtest.Ext{Asm: unity, Namespace: "UnityEngine", Name: "WaitForSeconds"}
	prefsT     = &clrtest.Ext{Asm: unity, Namespace: "UnityEngine", Name: "PlayerPrefs"}
	storeT     = &clrtest.Ext{Asm: "Store.Platform", Namespace: "Store", Name: "Stats"}

	obj    = clrtest.Class(sysObject)
	object = clrtest.Object
	str    = clrtest.String
	i4     = clrtest.I4
	r4     = clrtest.R4
	void   = clrtest.Void
	boolT  = clrtest.Bool
	ienum  = clrtest.Class(sysIEnum)
)

// startCo is MonoBehaviour.StartCoroutine.
var startCo = clrtest.Call(clrtest.Class(mono), "StartCoroutine", false, clrtest.Class(coroutineT), ienum)

// iterType is a compiler's iterator class nested in owner, with fields
// labels (strings, the parameters it is given), $this, $current and
// $PC, a constructor and the explicit IEnumerator.Current.
func iterType(owner *clrtest.Type, name string, labels ...string) *clrtest.Type {
	t := &clrtest.Type{Name: "<" + name + ">c__Iterator0", Flags: 0x100103, Outer: owner, Base: clrtest.Ptr(obj)}
	for _, l := range labels {
		t.Fields = append(t.Fields, &clrtest.Field{Name: l, Flags: 3, Type: str})
	}
	self := clrtest.Class(t)
	t.Fields = append(t.Fields,
		&clrtest.Field{Name: "$this", Flags: 3, Type: clrtest.Class(owner)},
		&clrtest.Field{Name: "$current", Flags: 3, Type: object},
		&clrtest.Field{Name: "$PC", Flags: 3, Type: i4})
	t.Methods = []*clrtest.Method{
		{Name: ".ctor", Flags: ctorFl, Ret: void, Code: newCode().op(ldarg0).tok(clrtest.Call(obj, ".ctor", false, void)).op(ret).done()},
		{Name: "System.Collections.IEnumerator.get_Current", Flags: explicit, Ret: object, Code: newCode().
			op(ldarg0).tok(clrtest.Ldfld(self, "$current", object)).op(ret).done()},
	}
	return t
}

// iterMethod is owner's iterator method of args, the strings it stores
// in the iterator's label fields in turn.
func iterMethod(owner *clrtest.Type, it *clrtest.Type, name string, labels ...string) *clrtest.Method {
	self := clrtest.Class(it)
	c := newCode().tok(clrtest.Newobj(self))
	var args []clrtest.T
	for i, l := range labels {
		c.op(dup).op(uint16(ldarg1 + i)).tok(clrtest.Stfld(self, l, str))
		args = append(args, str)
	}
	c.op(dup).op(ldarg0).tok(clrtest.Stfld(self, "$this", clrtest.Class(owner))).op(ret)
	return &clrtest.Method{Name: name, Flags: 0x86, Ret: ienum, Args: args, Code: c.done()}
}

// machine writes an iterator's MoveNext: a switch on $PC to each state,
// whose code body writes, ending in a yield or a branch to "end".
type machine struct {
	it, owner clrtest.T
}

func (mc machine) moveNext(states ...func(c *code)) *clrtest.Method {
	c := newCode().
		op(ldarg0).tok(clrtest.Ldfld(mc.it, "$PC", i4)).op(stloc0).
		op(ldarg0).ldc(-1).tok(clrtest.Stfld(mc.it, "$PC", i4)).
		op(ldloc0)
	var ls []string
	for i := range states {
		ls = append(ls, "s"+string(rune('0'+i)))
	}
	c.sw(ls...).br(opBr, "end")
	for i, s := range states {
		c.label(ls[i])
		s(c)
	}
	c.label("end").ldc(0).op(ret)
	return &clrtest.Method{Name: "MoveNext", Flags: public | virtual | newslot | 0x20, Ret: boolT, Fat: true, Code: c.done()}
}

// this loads the iterator's owner.
func (mc machine) this(c *code) *code {
	return c.op(ldarg0).tok(clrtest.Ldfld(mc.it, "$this", mc.owner))
}

// yield yields what load pushes and goes on at state next.
func (mc machine) yield(c *code, next int32, load func(c *code)) {
	c.op(ldarg0)
	load(c)
	c.tok(clrtest.Stfld(mc.it, "$current", object)).
		op(ldarg0).ldc(next).tok(clrtest.Stfld(mc.it, "$PC", i4)).ldc(1).op(ret)
}

// Game is the invented game: its assembly, as written and read, and
// the game chatvm finds in it.
type Game struct {
	Bytes []byte
	Asm   *clr.Assembly
	G     *chatvm.Game
}

// Method is the method name of the invented type t.
func (gm *Game) Method(t, name string) *clr.Method {
	for _, ty := range gm.Asm.Types {
		if ty.Name == t {
			return ty.Method(name)
		}
	}
	return nil
}

// Options vary the invented game.
type Options struct {
	// Script is the reply Alice types on the first answer.
	Script string
	// SideWait is how long, in seconds, the side coroutine waits.
	SideWait float32
	// Spin makes the second chapter's coroutine yield null for ever.
	Spin bool
	// Keeps makes kept code keep state across chapters: 1, a static
	// field written outside a static constructor; 2, a field written on
	// the window, a stubbed class's one object.
	Keeps int
	// Result, if set, is the result type of a stub the first chapter
	// calls first, dropping what it gives, of the game's struct type.
	Result func(spot clrtest.T) clrtest.T
	// Platform makes the method that calls the store also do more: 1,
	// call the saved values; 2, save a value itself.
	Platform int
	// FindErr, if set, takes Find's error and Build returns nil.
	FindErr *error
	// Loader adds a loader class whose method adds the chapters as
	// components, the second first, and an unused third chapter that
	// it doesn't add and that calls no end.
	Loader bool
	// Years adds a static method that gives each chapter's year, by
	// its index, as its code's switch does.
	Years bool
	// Away makes the second chapter, on its third answer, post a line
	// saying Alice goes away before it ends.
	Away bool
	// Profile adds what the player gives before a chapter: a sign-in
	// class that saves the screen name and then the name, each trimmed,
	// the screen name's key a static field the saved values' static
	// constructor sets; their getters; and an icon, an enum Face the
	// saved values read, that the first chapter answers with a line
	// ("Nice hat" for the second face) after its notice.
	Profile bool
	// Partner gives Bob his name in the code: static fields of the
	// saved values that their static constructor sets, a roster the
	// chapters add him and Carol to by them, and a row that sets up a
	// line on the screen from his, with its colour. 2 has the row load
	// Carol's too, and the window's coroutines his; 3, the row Carol's
	// and the window neither.
	Partner int
}

// PartnerName is Bob's name as the invented game's code has it
// (Options.Partner).
const PartnerName = "Bob"

// The keys of the invented game's profile (Options.Profile), as its
// code saves them.
const (
	NameKey   = "name"
	ScreenKey = "screen"
	IconKey   = "face"
)

// Build writes a small chat game between Alice and Bob of the shape the
// scheduler plays: a base class Story with an answer field and a wait
// Ask for it; a chat window class Window whose coroutines and methods
// are stubs played by role; a pause class and its kind; a static class
// of saved values and a guarded one; and two chapters.
func Build(t testing.TB, o Options) *Game {
	t.Helper()
	if o.Script == "" {
		o.Script = "Yes Bob<<<Alice~"
	}
	if o.SideWait == 0 {
		o.SideWait = 1
	}
	kind := &clrtest.Type{Name: "Kind", Flags: clr.TypeSealed | 1, Base: clrtest.Ptr(clrtest.Class(sysEnum)), Fields: []*clrtest.Field{
		{Name: "value__", Flags: 0x606, Type: i4},
		{Name: "Idle", Flags: 0x8056, Type: i4}, {Name: "Typing", Flags: 0x8056, Type: i4}, {Name: "Deleting", Flags: 0x8056, Type: i4},
	}}
	line := &clrtest.Type{Name: "Line", Flags: clr.TypeSealed | 1, Base: clrtest.Ptr(clrtest.Class(sysEnum)), Fields: []*clrtest.Field{
		{Name: "value__", Flags: 0x606, Type: i4},
		{Name: "AliceLine", Flags: 0x8056, Type: i4}, {Name: "BobLine", Flags: 0x8056, Type: i4},
		{Name: "BobAway", Flags: 0x8056, Type: i4}, {Name: "AliceAway", Flags: 0x8056, Type: i4}, {Name: "Notice", Flags: 0x8056, Type: i4},
	}}
	kindT, lineT := clrtest.ValueType(kind), clrtest.ValueType(line)

	pause := &clrtest.Type{Name: "Pause", Flags: 0x100001, Base: clrtest.Ptr(obj), Fields: []*clrtest.Field{
		{Name: "kind", Flags: 6, Type: kindT}, {Name: "length", Flags: 6, Type: r4},
	}}
	pauseT := clrtest.Class(pause)
	pause.Methods = []*clrtest.Method{{Name: ".ctor", Flags: ctorFl, Ret: void, Args: []clrtest.T{kindT, r4}, Code: newCode().
		op(ldarg0).tok(clrtest.Call(obj, ".ctor", false, void)).
		op(ldarg0).op(ldarg1).tok(clrtest.Stfld(pauseT, "kind", kindT)).
		op(ldarg0).op(ldarg2).tok(clrtest.Stfld(pauseT, "length", r4)).op(ret).done()}}
	listT := clrtest.Generic(sysList, pauseT)

	// The window: every method a stub.
	window := &clrtest.Type{Name: "Window", Flags: 0x100001, Base: clrtest.Ptr(clrtest.Class(mono)), Fields: []*clrtest.Field{
		{Name: "shown", Flags: 6, Type: i4},
	}}
	windowT := clrtest.Class(window)
	nothing := newCode().op(ldnull).op(ret).done()
	echo := iterType(window, "Echo")
	echo.Name = "<Echo>c__Iterator1"
	fade := iterType(window, "Fade")
	glow := iterType(window, "Glow")
	glow.Name = "<Glow>c__Iterator2"
	postM := clrtest.Callvirt(windowT, "Post", ienum, str, lineT, r4)
	echoMC := machine{clrtest.Class(echo), windowT}
	fadeMC := machine{clrtest.Class(fade), windowT}
	glowMC := machine{clrtest.Class(glow), windowT}
	echo.Methods = append(echo.Methods, echoMC.moveNext(func(c *code) {
		if o.Partner == 2 {
			c.str(PartnerName).op(pop)
		}
		echoMC.this(c).str("").ldc(0).ldcR4(0).tok(postM).op(pop).br(opBr, "end")
	}))
	fade.Methods = append(fade.Methods, fadeMC.moveNext(func(c *code) {
		fadeMC.yield(c, 1, func(c *code) { c.ldcR4(2.5).tok(clrtest.Newobj(clrtest.Class(waitSecs), r4)) })
	}, func(c *code) { c.br(opBr, "end") }))
	glow.Methods = append(glow.Methods, glowMC.moveNext(func(c *code) {
		glowMC.yield(c, 1, func(c *code) { c.ldcR4(2.5).tok(clrtest.Newobj(clrtest.Class(waitSecs), r4)) })
	}, func(c *code) { c.br(opBr, "end") }))
	window.Methods = []*clrtest.Method{
		{Name: "Type", Flags: 0x86, Ret: ienum, Args: []clrtest.T{str, boolT}, Code: nothing},
		{Name: "Post", Flags: 0x86, Ret: ienum, Args: []clrtest.T{str, lineT, r4}, Code: nothing},
		{Name: "Script", Flags: 0x86, Ret: ienum, Args: []clrtest.T{str}, Code: nothing},
		{Name: "Pauses", Flags: 0x86, Ret: ienum, Args: []clrtest.T{listT}, Code: nothing},
		{Name: "Buttons", Flags: 0x86, Ret: void, Args: []clrtest.T{str, str, str}, Code: newCode().op(ret).done()},
		{Name: "Note", Flags: 0x86, Ret: void, Args: []clrtest.T{str}, Code: newCode().
			op(ldarg0).op(ldarg0).tok(clrtest.Call(windowT, "Fade", false, ienum)).tok(startCo).op(pop).op(ret).done()},
		{Name: "Remind", Flags: 0x86, Ret: void, Code: newCode().
			op(ldarg0).op(ldarg0).tok(clrtest.Call(windowT, "Glow", false, ienum)).tok(startCo).op(pop).op(ret).done()},
		{Name: "Clear", Flags: 0x86, Ret: void, Code: newCode().op(ret).done()},
		{Name: "Fade", Flags: 0x81, Ret: ienum, Code: newCode().tok(clrtest.Newobj(clrtest.Class(fade))).op(ret).done()},
		{Name: "Glow", Flags: 0x81, Ret: ienum, Code: newCode().tok(clrtest.Newobj(clrtest.Class(glow))).op(ret).done()},
		{Name: "Echo", Flags: 0x81, Ret: ienum, Code: newCode().tok(clrtest.Newobj(clrtest.Class(echo))).op(ret).done()},
	}

	ending := &clrtest.Type{Name: "Ending", Flags: 0x100001, Base: clrtest.Ptr(clrtest.Class(mono))}
	ending.Methods = []*clrtest.Method{{Name: "Finish", Flags: 0x86, Ret: void, Args: []clrtest.T{boolT}, Code: newCode().op(ret).done()}}
	endingT := clrtest.Class(ending)
	spot := &clrtest.Type{Name: "Spot", Flags: 0x100109, Base: clrtest.Ptr(clrtest.Class(sysValue)), Fields: []*clrtest.Field{
		{Name: "x", Flags: 6, Type: i4},
	}}
	hub := &clrtest.Type{Name: "Hub", Flags: 0x100001, Base: clrtest.Ptr(obj)}
	hub.Methods = []*clrtest.Method{
		{Name: "Screen", Flags: public | static, Ret: windowT, Code: nothing},
		{Name: "Close", Flags: public | static, Ret: endingT, Code: nothing},
		{Name: "Count", Flags: public | static, Ret: i4, Code: newCode().ldc(7).op(ret).done()},
	}
	var big clrtest.T
	if o.Result != nil {
		big = o.Result(clrtest.ValueType(spot))
		hub.Methods = append(hub.Methods, &clrtest.Method{Name: "Big", Flags: public | static, Ret: big, Code: nothing})
	}
	if o.Partner > 0 {
		hub.Methods = append(hub.Methods, &clrtest.Method{Name: "Add", Flags: public | static, Ret: void, Args: []clrtest.T{str, str}, Code: newCode().op(ret).done()})
	}
	hubT := clrtest.Class(hub)

	// The saved values, which run as compiled.
	saved := &clrtest.Type{Name: "Saved", Flags: 0x100181, Base: clrtest.Ptr(obj), Fields: []*clrtest.Field{
		{Name: "times", Flags: 0x16, Type: i4},
	}}
	savedT := clrtest.Class(saved)
	face := &clrtest.Type{Name: "Face", Flags: clr.TypeSealed | 1, Base: clrtest.Ptr(clrtest.Class(sysEnum)), Fields: []*clrtest.Field{
		{Name: "value__", Flags: 0x606, Type: i4},
		{Name: "Plain", Flags: 0x8056, Type: i4}, {Name: "Hat", Flags: 0x8056, Type: i4}, {Name: "Scarf", Flags: 0x8056, Type: i4},
	}}
	faceT := clrtest.ValueType(face)
	pp := clrtest.Class(prefsT)
	strT := clrtest.Class(sysString)
	meet := newCode().str("met").ldc(1).tok(clrtest.Call(pp, "SetInt", true, void, str, i4))
	if o.Keeps == 1 {
		meet.ldc(1).tok(clrtest.Stsfld(savedT, "times", i4))
	}
	saved.Methods = []*clrtest.Method{
		{Name: "Meet", Flags: public | static, Ret: void, Code: meet.op(ret).done()},
		{Name: "Met", Flags: public | static, Ret: boolT, Code: newCode().
			str("met").ldc(0).tok(clrtest.Call(pp, "GetInt", true, i4, str, i4)).op(ret).done()},
		{Name: "Name", Flags: public | static, Ret: str, Code: newCode().
			str("name").str("Alice").tok(clrtest.Call(pp, "GetString", true, str, str, str)).op(ret).done()},
		{Name: "Call", Flags: public | static, Ret: void, Args: []clrtest.T{str}, Code: newCode().
			str("nick").op(ldarg0).tok(clrtest.Call(pp, "SetString", true, void, str, str)).op(ret).done()},
		{Name: "Shout", Flags: public | static, Ret: str, Args: []clrtest.T{str}, Code: newCode().
			op(ldarg0).tok(clrtest.Callvirt(strT, "ToUpperInvariant", str)).op(ret).done()},
		{Name: "Hush", Flags: public | static, Ret: str, Args: []clrtest.T{str}, Code: newCode().
			op(ldarg0).tok(clrtest.Callvirt(strT, "ToLower", str)).tok(clrtest.Callvirt(strT, "Trim", str)).op(ret).done()},
		{Name: "Size", Flags: public | static, Ret: i4, Args: []clrtest.T{str}, Code: newCode().
			op(ldarg0).tok(clrtest.Callvirt(strT, "get_Length", i4)).op(ret).done()},
		{Name: "Same", Flags: public | static, Ret: boolT, Args: []clrtest.T{str, str}, Code: newCode().
			op(ldarg0).op(ldarg1).tok(clrtest.Call(strT, "op_Equality", true, boolT, str, str)).op(ret).done()},
		{Name: "Blank", Flags: public | static, Ret: boolT, Args: []clrtest.T{str}, Code: newCode().
			op(ldarg0).tok(clrtest.Call(strT, "IsNullOrEmpty", true, boolT, str)).op(ret).done()},
		{Name: "Join", Flags: public | static, Ret: str, Args: []clrtest.T{str, str}, Code: newCode().
			op(ldarg0).str(" and ").op(ldarg1).tok(clrtest.Call(strT, "Concat", true, str, str, str, str)).op(ret).done()},
		{Name: "Empty", Flags: public | static, Ret: str, Code: newCode().
			tok(clrtest.Ldsfld(strT, "Empty", str)).op(ret).done()},
		{Name: "Tally", Flags: public | static, Ret: i4, Code: newCode().
			tok(clrtest.Call(hubT, "Count", true, i4)).op(ret).done()},
	}
	// constants are the static fields the saved values' static
	// constructor sets.
	var constants [][2]string
	if o.Profile {
		constants = append(constants, [2]string{"screenKey", ScreenKey})
	}
	if o.Partner > 0 {
		constants = append(constants, [2]string{"partner", PartnerName}, [2]string{"friend", "Carol"}, [2]string{"colour", "[0000ff]"})
	}
	if len(constants) > 0 {
		cctor := newCode()
		for _, f := range constants {
			saved.Fields = append(saved.Fields, &clrtest.Field{Name: f[0], Flags: 0x16, Type: str})
			cctor.str(f[1]).tok(clrtest.Stsfld(savedT, f[0], str))
		}
		saved.Methods = append(saved.Methods, &clrtest.Method{Name: ".cctor", Flags: 0x1891, Ret: void, Code: cctor.op(ret).done()})
	}
	var row *clrtest.Type
	if o.Partner > 0 {
		show := newCode().tok(clrtest.Ldsfld(savedT, "colour", str)).op(pop)
		if o.Partner > 1 {
			show.tok(clrtest.Ldsfld(savedT, "friend", str)).op(pop)
		}
		show.tok(clrtest.Ldsfld(savedT, "partner", str)).str(": ").op(ldarg1).
			tok(clrtest.Call(strT, "Concat", true, str, str, str, str)).op(pop).op(ret)
		row = &clrtest.Type{Name: "Row", Flags: 0x100001, Base: clrtest.Ptr(clrtest.Class(mono)), Methods: []*clrtest.Method{
			{Name: "Show", Flags: 0x86, Ret: void, Args: []clrtest.T{str, lineT}, Code: show.done()},
		}}
	}
	var signIn *clrtest.Type
	if o.Profile {
		saved.Methods = append(saved.Methods,
			&clrtest.Method{Name: "Handle", Flags: public | static, Ret: str, Code: newCode().
				tok(clrtest.Ldsfld(savedT, "screenKey", str)).str("bob").tok(clrtest.Call(pp, "GetString", true, str, str, str)).op(ret).done()},
			&clrtest.Method{Name: "Look", Flags: public | static, Ret: faceT, Code: newCode().
				str(IconKey).ldc(1).tok(clrtest.Call(pp, "GetInt", true, i4, str, i4)).op(ret).done()})
		setString := clrtest.Call(pp, "SetString", true, void, str, str)
		trim := clrtest.Callvirt(strT, "Trim", str)
		signIn = &clrtest.Type{Name: "SignIn", Flags: 0x100001, Base: clrtest.Ptr(clrtest.Class(mono)), Methods: []*clrtest.Method{
			{Name: "Enter", Flags: 0x86, Ret: void, Args: []clrtest.T{str, str}, Code: newCode().
				op(ldarg2).tok(clrtest.Call(strT, "IsNullOrEmpty", true, boolT, str)).br(0x3a, "out").
				tok(clrtest.Ldsfld(savedT, "screenKey", str)).op(ldarg2).tok(trim).tok(setString).
				str(NameKey).op(ldarg1).tok(trim).tok(setString).
				label("out").op(ret).done()},
		}}
	}
	vault := &clrtest.Type{Name: "Vault", Flags: 0x100181, Base: clrtest.Ptr(obj)}
	vault.Methods = []*clrtest.Method{{Name: "Peek", Flags: public | static, Ret: void, Code: newCode().
		str("key").tok(clrtest.Call(pp, "HasKey", true, boolT, str)).op(pop).op(ret).done()}}
	vaultT := clrtest.Class(vault)

	// The base class.
	story := &clrtest.Type{Name: "Story", Flags: 0x100081, Base: clrtest.Ptr(clrtest.Class(mono)), Fields: []*clrtest.Field{
		{Name: "window", Flags: 4, Type: windowT},
		{Name: "Answer", Flags: 4, Type: i4},
	}}
	storyT := clrtest.Class(story)
	ask := iterType(story, "Ask", "a", "b", "c")
	askT := clrtest.Class(ask)
	askMC := machine{askT, storyT}
	ask.Methods = append(ask.Methods, askMC.moveNext(func(c *code) {
		askMC.this(c).ldc(0).tok(clrtest.Stfld(storyT, "Answer", i4))
		askMC.this(c).tok(clrtest.Ldfld(storyT, "window", windowT)).
			op(ldarg0).tok(clrtest.Ldfld(askT, "a", str)).
			op(ldarg0).tok(clrtest.Ldfld(askT, "b", str)).
			op(ldarg0).tok(clrtest.Ldfld(askT, "c", str)).
			tok(clrtest.Callvirt(windowT, "Buttons", void, str, str, str)).br(opBr, "s1")
	}, func(c *code) {
		askMC.this(c).tok(clrtest.Ldfld(storyT, "Answer", i4)).br(0x3a, "end")
		askMC.yield(c, 1, func(c *code) { c.op(ldnull) })
	}))
	awake := newCode().op(ldarg0).tok(clrtest.Call(hubT, "Screen", true, windowT)).tok(clrtest.Stfld(storyT, "window", windowT))
	if o.Keeps == 2 {
		awake.op(ldarg0).tok(clrtest.Ldfld(storyT, "window", windowT)).ldc(1).tok(clrtest.Stfld(windowT, "shown", i4))
	}
	award := newCode().str("done").tok(clrtest.Call(clrtest.Class(storeT), "Unlock", true, boolT, str)).op(pop)
	switch o.Platform {
	case 1:
		award.tok(clrtest.Call(savedT, "Meet", true, void))
	case 2:
		award.str("won").ldc(1).tok(clrtest.Call(pp, "SetInt", true, void, str, i4))
	}
	story.Methods = []*clrtest.Method{
		iterMethod(story, ask, "Ask", "a", "b", "c"),
		{Name: "Press", Flags: public | virtual | newslot | abstract, Ret: void, Args: []clrtest.T{i4}},
		{Name: "Awake", Flags: 0x81, Ret: void, Code: awake.op(ret).done()},
		{Name: "Award", Flags: 0x84, Ret: void, Code: award.op(ret).done()},
		{Name: ".ctor", Flags: ctorFl, Ret: void, Code: newCode().op(ldarg0).tok(clrtest.Call(clrtest.Class(mono), ".ctor", false, void)).op(ret).done()},
	}
	askCall := clrtest.Call(storyT, "Ask", false, ienum, str, str, str)
	finish := func(c *code, show bool) *code {
		n := int32(0)
		if show {
			n = 1
		}
		return c.tok(clrtest.Call(hubT, "Close", true, endingT)).ldc(n).tok(clrtest.Callvirt(endingT, "Finish", void, boolT))
	}
	press := func(ct clrtest.T) *clrtest.Method {
		return &clrtest.Method{Name: "Press", Flags: public | virtual, Ret: void, Args: []clrtest.T{i4}, Code: newCode().
			op(ldarg0).op(ldarg1).tok(clrtest.Stfld(storyT, "Answer", i4)).op(ret).done()}
	}
	ctor := &clrtest.Method{Name: ".ctor", Flags: ctorFl, Ret: void, Code: newCode().op(ldarg0).tok(clrtest.Call(storyT, ".ctor", false, void)).op(ret).done()}

	// The first chapter.
	evening := &clrtest.Type{Name: "Evening", Flags: 0x100001, Base: clrtest.Ptr(storyT)}
	eveningT := clrtest.Class(evening)
	run := iterType(evening, "Run")
	side := iterType(evening, "Side")
	side.Name = "<Side>c__Iterator1"
	rmc := machine{clrtest.Class(run), eveningT}
	smc := machine{clrtest.Class(side), eveningT}
	win := func(mc machine, c *code) *code { return mc.this(c).tok(clrtest.Ldfld(storyT, "window", windowT)) }
	// start pushes StartCoroutine of what load pushes, on the chapter.
	start := func(mc machine, c *code, load func(c *code)) {
		mc.this(c)
		load(c)
		c.tok(startCo)
	}
	run.Methods = append(run.Methods, rmc.moveNext(
		func(c *code) { // Bob says hello after half a second
			if o.Result != nil {
				c.tok(clrtest.Call(hubT, "Big", true, big)).op(pop)
			}
			if o.Partner > 0 {
				for _, f := range []string{"partner", "friend"} {
					c.tok(clrtest.Ldsfld(savedT, f, str)).tok(clrtest.Ldsfld(savedT, "colour", str)).
						tok(clrtest.Call(hubT, "Add", true, void, str, str))
				}
			}
			rmc.yield(c, 1, func(c *code) {
				start(rmc, c, func(c *code) { win(rmc, c).str("Hi Alice").ldc(1).ldcR4(0.5).tok(postM) })
			})
		},
		func(c *code) { // Bob types, then idles
			rmc.yield(c, 2, func(c *code) {
				start(rmc, c, func(c *code) {
					win(rmc, c).tok(clrtest.Newobj(listT)).
						op(dup).ldc(1).ldcR4(1.5).tok(clrtest.Newobj(pauseT, kindT, r4)).tok(clrtest.Callvirt(listT, "Add", void, clrtest.Var(0))).
						op(dup).ldc(0).ldcR4(0.25).tok(clrtest.Newobj(pauseT, kindT, r4)).tok(clrtest.Callvirt(listT, "Add", void, clrtest.Var(0))).
						tok(clrtest.Callvirt(windowT, "Pauses", ienum, listT))
				})
			})
		},
		func(c *code) { // a note, a saved value, a side coroutine, and a choice
			win(rmc, c).str("Bob is here").tok(clrtest.Callvirt(windowT, "Note", void, str))
			c.tok(clrtest.Call(savedT, "Meet", true, void)).tok(clrtest.Call(vaultT, "Peek", true, void))
			start(rmc, c, func(c *code) { rmc.this(c).tok(clrtest.Call(eveningT, "Side", false, ienum)) })
			c.op(pop)
			rmc.yield(c, 3, func(c *code) {
				start(rmc, c, func(c *code) { rmc.this(c).str("Yes").str("No").str("Maybe").tok(askCall) })
			})
		},
		func(c *code) { // Alice's reply, by the answer
			rmc.this(c).tok(clrtest.Ldfld(storyT, "Answer", i4)).ldc(1).br(opBneUn, "other")
			rmc.yield(c, 4, func(c *code) {
				start(rmc, c, func(c *code) {
					win(rmc, c).str(o.Script).ldc(0).tok(clrtest.Callvirt(windowT, "Type", ienum, str, boolT))
				})
			})
			c.label("other")
			rmc.yield(c, 4, func(c *code) {
				start(rmc, c, func(c *code) { win(rmc, c).str("Ok#2~").tok(clrtest.Callvirt(windowT, "Script", ienum, str)) })
			})
		},
		func(c *code) { // a reminder, and a wait of two seconds
			win(rmc, c).tok(clrtest.Callvirt(windowT, "Remind", void))
			win(rmc, c).tok(clrtest.Callvirt(windowT, "Clear", void))
			rmc.yield(c, 5, func(c *code) { c.ldcR4(2).tok(clrtest.Newobj(clrtest.Class(waitSecs), r4)) })
		},
		func(c *code) { // a notice made of the saved name, and a line by the face
			if o.Profile {
				c.tok(clrtest.Call(savedT, "Look", true, faceT)).ldc(2).br(opBneUn, "plain")
				start(rmc, c, func(c *code) { win(rmc, c).str("Nice hat").ldc(1).ldcR4(0).tok(postM) })
				c.op(pop).label("plain")
			}
			rmc.yield(c, 6, func(c *code) {
				start(rmc, c, func(c *code) {
					win(rmc, c).tok(clrtest.Call(savedT, "Name", true, str)).str(" waves").
						tok(clrtest.Call(strT, "Concat", true, str, str, str)).ldc(4).ldcR4(0).tok(postM)
				})
			})
		},
		func(c *code) {
			rmc.this(c).tok(clrtest.Call(storyT, "Award", false, void))
			finish(c, true).br(opBr, "end")
		},
	))
	side.Methods = append(side.Methods, smc.moveNext(
		func(c *code) {
			smc.yield(c, 1, func(c *code) { c.ldcR4(o.SideWait).tok(clrtest.Newobj(clrtest.Class(waitSecs), r4)) })
		},
		func(c *code) {
			start(smc, c, func(c *code) { win(smc, c).str("Bob again").ldc(1).ldcR4(0).tok(postM) })
			c.op(pop).br(opBr, "end")
		},
	))
	evening.Methods = []*clrtest.Method{iterMethod(evening, run, "Run"), iterMethod(evening, side, "Side"), press(eveningT), ctor}

	// The second chapter.
	morning := &clrtest.Type{Name: "Morning", Flags: 0x100001, Base: clrtest.Ptr(storyT)}
	morningT := clrtest.Class(morning)
	mrun := iterType(morning, "Run")
	mmc := machine{clrtest.Class(mrun), morningT}
	mwin := func(c *code) *code { return mmc.this(c).tok(clrtest.Ldfld(storyT, "window", windowT)) }
	states := []func(c *code){
		func(c *code) {
			c.tok(clrtest.Call(savedT, "Met", true, boolT)).br(opBrf, "ask")
			start(mmc, c, func(c *code) { mwin(c).str("Hi again").ldc(2).ldcR4(0.25).tok(postM) })
			c.op(pop).label("ask")
			mmc.yield(c, 1, func(c *code) {
				start(mmc, c, func(c *code) { mmc.this(c).str("Up").str("Down").str("Away").tok(askCall) })
			})
		},
		func(c *code) {
			mmc.yield(c, 2, func(c *code) {
				start(mmc, c, func(c *code) { mwin(c).str("Fine~").ldc(0).tok(clrtest.Callvirt(windowT, "Type", ienum, str, boolT)) })
			})
		},
		func(c *code) {
			if o.Spin {
				mmc.yield(c, 2, func(c *code) { c.op(ldnull) })
				return
			}
			if o.Away {
				mmc.this(c).tok(clrtest.Ldfld(storyT, "Answer", i4)).ldc(3).br(opBneUn, "stay")
				start(mmc, c, func(c *code) { mwin(c).str("Alice is away").ldc(3).ldcR4(0).tok(postM) })
				c.op(pop).label("stay")
			}
			finish(c, false).br(opBr, "end")
		},
	}
	mrun.Methods = append(mrun.Methods, mmc.moveNext(states...))
	morning.Methods = []*clrtest.Method{iterMethod(morning, mrun, "Run"), press(morningT), ctor}

	types := []*clrtest.Type{
		kind, line, pause, window, echo, fade, glow, ending, spot, hub, saved, vault,
		story, ask, evening, run, side, morning, mrun,
	}
	if o.Profile {
		types = append(types, face, signIn)
	}
	if o.Partner > 0 {
		types = append(types, row)
	}
	if o.Loader {
		// An unused chapter, which types a line and calls no end.
		rehearsal := &clrtest.Type{Name: "Rehearsal", Flags: 0x100001, Base: clrtest.Ptr(storyT)}
		rehearsalT := clrtest.Class(rehearsal)
		rrun := iterType(rehearsal, "Run")
		rmc := machine{clrtest.Class(rrun), rehearsalT}
		rrun.Methods = append(rrun.Methods, rmc.moveNext(func(c *code) {
			rmc.yield(c, 1, func(c *code) {
				start(rmc, c, func(c *code) {
					rmc.this(c).tok(clrtest.Ldfld(storyT, "window", windowT)).str("Hello~").ldc(0).tok(clrtest.Callvirt(windowT, "Type", ienum, str, boolT))
				})
			})
		}, func(c *code) { c.br(opBr, "end") }))
		rehearsal.Methods = []*clrtest.Method{iterMethod(rehearsal, rrun, "Run"), press(rehearsalT), ctor}
		gameObject := clrtest.Class(&clrtest.Ext{Asm: unity, Namespace: "UnityEngine", Name: "GameObject"})
		add := func(c *code, ch clrtest.T) *code {
			return c.op(ldnull).tok(clrtest.CallGeneric(gameObject, "AddComponent", false, true, []clrtest.T{ch}, clrtest.MVar(0))).op(pop)
		}
		load := newCode()
		add(add(load, morningT), eveningT).op(ret)
		loader := &clrtest.Type{Name: "Loader", Flags: 0x100001, Base: clrtest.Ptr(clrtest.Class(mono)), Methods: []*clrtest.Method{
			{Name: "Load", Flags: 0x86, Ret: void, Args: []clrtest.T{i4}, Code: load.done()},
		}}
		types = append(types, rehearsal, rrun, loader)
	}
	if o.Years {
		pick := func(texts ...string) *clrtest.Method {
			c := newCode().op(ldarg0)
			var ls []string
			for i := range texts {
				ls = append(ls, "y"+string(rune('0'+i)))
			}
			c.sw(ls...).str("").op(ret)
			for i, t := range texts {
				c.label(ls[i]).str(t).op(ret)
			}
			return &clrtest.Method{Name: "Pick", Flags: public | static, Ret: str, Args: []clrtest.T{i4}, Code: c.done()}
		}
		year, about := pick("2001", "2002", "2003"), pick("Alice at home", "Bob at work", "Both")
		year.Name, about.Name = "Year", "About"
		types = append(types, &clrtest.Type{Name: "Calendar", Flags: 0x100181, Base: clrtest.Ptr(obj), Methods: []*clrtest.Method{year, about}})
	}
	a := clrtest.Asm{Name: "Assembly-CSharp", Types: types}
	bytes := a.Bytes()
	asm, err := clr.Read(bytes)
	if err != nil {
		t.Fatal(err)
	}
	var d clr.Domain
	if err := d.Add(asm); err != nil {
		t.Fatal(err)
	}
	cg, ok := chatcode.Find(asm, &d)
	if !ok {
		t.Fatal("chatcode finds no game")
	}
	g, err := chatvm.Find(asm, cg)
	if o.FindErr != nil {
		*o.FindErr = err
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return &Game{Bytes: bytes, Asm: asm, G: g}
}
