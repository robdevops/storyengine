// Package chaticontest builds invented games' icons for tests: the
// code that lists them (Code) and an NGUI atlas to cut their pictures
// from (AddAtlas).
package chaticontest

import (
	"encoding/binary"
	"slices"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/clr/clrtest"
	"github.com/robdevops/storyengine/internal/unity/unitytest"
)

// The assemblies the code refers to, and the game's own by default.
const (
	Corlib = "mscorlib"
	Core   = "UnityEngine.CoreModule"
	Game   = "Assembly-CSharp"
)

const (
	public    = clr.FieldPublic
	private   = 0x1
	static    = clr.FieldStatic
	enumValue = 0x606
	ser       = clr.TypeSerializable
)

func sys(name string) *clrtest.Ext { return &clrtest.Ext{Asm: Corlib, Namespace: "System", Name: name} }
func ue(name string) *clrtest.Ext {
	return &clrtest.Ext{Asm: Core, Namespace: "UnityEngine", Name: name}
}
func base(t clrtest.T) *clrtest.T { return clrtest.Ptr(t) }

func le32(v uint32) []byte { return binary.LittleEndian.AppendUint32(nil, v) }

func cls(ns, name string, flags uint32, b clrtest.Ref, fs ...*clrtest.Field) *clrtest.Type {
	return &clrtest.Type{Namespace: ns, Name: name, Flags: flags, Base: base(clrtest.Class(b)), Fields: fs}
}

// CorlibAsm is the least of a corlib the code needs.
func CorlibAsm() []byte {
	obj := &clrtest.Type{Namespace: "System", Name: "Object"}
	value := cls("System", "ValueType", clr.TypeAbstract|ser, obj)
	enum := cls("System", "Enum", clr.TypeAbstract|ser, value)
	a := clrtest.Asm{Name: Corlib, Types: []*clrtest.Type{obj, value, enum}}
	return a.Bytes()
}

// CoreAsm is the least of Unity's core module the code needs.
func CoreAsm() []byte {
	obj := cls("UnityEngine", "Object", 0, sys("Object"))
	comp := cls("UnityEngine", "Component", 0, obj)
	behav := cls("UnityEngine", "Behaviour", 0, comp)
	mono := cls("UnityEngine", "MonoBehaviour", 0, behav)
	mat := cls("UnityEngine", "Material", 0, obj)
	tex := cls("UnityEngine", "Texture", 0, obj)
	tex2 := cls("UnityEngine", "Texture2D", 0, tex)
	attr := cls("UnityEngine", "SerializeField", clr.TypeSealed, sys("Attribute"))
	a := clrtest.Asm{Name: Core, Types: []*clrtest.Type{obj, comp, behav, mono, mat, tex, tex2, attr}}
	return a.Bytes()
}

// DefaultBeq is the icon Code's comparison names if Beq is 0.
const DefaultBeq = 7

// Code is a game's code: an enum of pets, an atlas class shaped as
// NGUI's (its material a UnityEngine.Object, which any core module
// has), and a static class with lists of pets, the first set from a
// field's data if Data is given and the others element by element, and
// a method naming each pet's sprite by a switch, a comparison and a
// default of String.Empty: 1, 2 and 3 by the switch and Beq by the
// comparison, as Names gives them.
type Code struct {
	Lists    [][]int32 // as the code sets them, at most three
	Data     []int32   // the first list's, in the hidden field
	ByteEnum bool      // whether the enum is a byte's, not an int's
	Beq      int32     // the pet the comparison names, if not DefaultBeq
	Name     string    // the assembly's name, if not Game
}

// Names are the sprites the code names icons by, by icon.
func (c Code) Names() map[int32]string {
	return map[int32]string{1: "alice_cat", 2: "bob_dog", 3: "alice_fish", c.beq(): "bob_owl"}
}

func (c Code) beq() int32 {
	if c.Beq == 0 {
		return DefaultBeq
	}
	return c.Beq
}

// Asm is the name of the code's assembly.
func (c Code) Asm() string {
	if c.Name == "" {
		return Game
	}
	return c.Name
}

// Assembly is the code's assembly.
func (c Code) Assembly() []byte {
	elem, beq := clrtest.I4, c.beq()
	if c.ByteEnum {
		elem = clrtest.U1
	}
	pet := cls("", "Pet", clr.TypeSealed, sys("Enum"), &clrtest.Field{Name: "value__", Flags: enumValue, Type: elem})
	petT := clrtest.ValueType(pet)
	i4 := func(n string) *clrtest.Field { return &clrtest.Field{Name: n, Flags: public, Type: clrtest.I4} }
	data := cls("", "SpriteData", ser, sys("Object"), &clrtest.Field{Name: "name", Flags: public, Type: clrtest.String},
		i4("x"), i4("y"), i4("width"), i4("height"), i4("borderLeft"),
		i4("paddingLeft"), i4("paddingRight"), i4("paddingTop"), i4("paddingBottom"))
	sf := []clrtest.Ref{ue("SerializeField")}
	list := &clrtest.Ext{Asm: Corlib, Namespace: "System.Collections.Generic", Name: "List`1"}
	atlas := cls("", "UIAtlas", 0, ue("MonoBehaviour"),
		&clrtest.Field{Name: "material", Flags: private, Type: clrtest.Class(ue("Object")), Attrs: sf},
		&clrtest.Field{Name: "mSprites", Flags: private, Type: clrtest.Generic(list, clrtest.Class(data)), Attrs: sf},
		&clrtest.Field{Name: "mPixelSize", Flags: private, Type: clrtest.R4, Attrs: sf})
	var blob []byte
	for _, v := range c.Data {
		if c.ByteEnum {
			blob = append(blob, byte(v))
		} else {
			blob = binary.LittleEndian.AppendUint32(blob, uint32(v))
		}
	}
	hidden := &clrtest.Field{Name: "Alice", Flags: static | 0x3, Type: clrtest.I8, Data: blob}
	impl := cls("", "Hidden", clr.TypeSealed, sys("Object"), hidden)
	arr := clrtest.Array(petT)
	holder := cls("", "Table", clr.TypeAbstract|clr.TypeSealed, sys("Object"))
	names := []string{"ListA", "ListB", "ListC"}
	for _, n := range names {
		holder.Fields = append(holder.Fields, &clrtest.Field{Name: n, Flags: public | static, Type: arr})
	}
	holder.Fields = append(holder.Fields, &clrtest.Field{Name: "Count", Flags: public | static, Type: clrtest.I4})
	types := []*clrtest.Type{pet, data, atlas, impl, holder}
	petTok := uint32(0x02000000 | (slices.Index(types, pet) + 2))
	row := uint32(1)
	for _, t := range types[:slices.Index(types, impl)] {
		row += uint32(len(t.Fields))
	}
	hiddenTok := 0x04000000 | row
	stelem := uint16(0x9e)
	if c.ByteEnum {
		stelem = 0x9c
	}
	var cctor []clrtest.Ins
	for i, l := range c.Lists {
		cctor = append(cctor, clrtest.LdcI4(int32(len(l))), clrtest.Op(0x8d, le32(petTok)...))
		if i == 0 && c.Data != nil {
			cctor = append(cctor, clrtest.Op(0x25), clrtest.Op(0xd0, le32(hiddenTok)...),
				clrtest.Call(clrtest.Class(&clrtest.Ext{Asm: Corlib, Namespace: "System.Runtime.CompilerServices", Name: "RuntimeHelpers"}),
					"InitializeArray", true, clrtest.Void, clrtest.Class(sys("Array")), clrtest.ValueType(sys("RuntimeFieldHandle"))))
		} else {
			for j, v := range l {
				cctor = append(cctor, clrtest.Op(0x25), clrtest.LdcI4(int32(j)), clrtest.LdcI4(v), clrtest.Op(stelem))
			}
		}
		cctor = append(cctor, clrtest.Stsfld(clrtest.Class(holder), names[i], arr))
	}
	cctor = append(cctor, clrtest.LdcI4(3), clrtest.Stsfld(clrtest.Class(holder), "Count", clrtest.I4), clrtest.Ret)
	str := func(s string) []clrtest.Ins { return []clrtest.Ins{clrtest.Ldstr(s), clrtest.Op(0x0a)} }
	// offsets: 0 ldsfld, 5 stloc.0, 6 ldarg.0, 7 ldc.i4.1, 8 sub, 9 switch
	// to 26, then ldarg.0, ldc.i4.7, beq.s at 28 to 56, br.s at 30 to 62;
	// cases at 32, 40, 48 (each ldstr, stloc.0, br.s) and 56; 62 ldloc.0;
	// all after the switch later by the bytes ldc.i4 takes beyond one.
	long := int32(0)
	switch {
	case beq < -128 || beq > 127:
		long = 4
	case beq < -1 || beq > 8:
		long = 1
	}
	n := c.Names()
	code := []clrtest.Ins{clrtest.Ldsfld(clrtest.Class(sys("String")), "Empty", clrtest.String), clrtest.Op(0x0a),
		clrtest.Op(0x02), clrtest.LdcI4(1), clrtest.Op(0x59), clrtest.Switch(6+long, 14+long, 22+long),
		clrtest.Op(0x02), clrtest.LdcI4(beq), clrtest.Op(0x2e, 26), clrtest.Op(0x2b, 30)}
	code = append(code, str(n[1])...)
	code = append(code, clrtest.Op(0x2b, 22))
	code = append(code, str(n[2])...)
	code = append(code, clrtest.Op(0x2b, 14))
	code = append(code, str(n[3])...)
	code = append(code, clrtest.Op(0x2b, 6))
	code = append(code, str(n[beq])...)
	code = append(code, clrtest.Op(0x06), clrtest.Ret)
	holder.Methods = []*clrtest.Method{
		{Name: ".cctor", Flags: 0x1891, Ret: clrtest.Void, Code: cctor, Fat: true},
		{Name: "SpriteOf", Flags: 0x96, Ret: clrtest.String, Args: []clrtest.T{petT}, Code: code, Fat: true},
	}
	a := clrtest.Asm{Name: c.Asm(), Types: types}
	return a.Bytes()
}

// The texture is TexW by TexH, each pixel's red its column and green
// its row from the top; an atlas's sprites are NGUI rectangles from the
// top left.
const TexW, TexH = 8, 4

// Texture is the texture's pixels, RGBA32, Unity's rows bottom first.
func Texture() []byte {
	var b []byte
	for r := range TexH {
		y := TexH - 1 - r
		for x := range TexW {
			b = append(b, byte(x), byte(y), 7, 255)
		}
	}
	return b
}

// Sprite is one of an atlas's sprites.
type Sprite struct {
	Name             string
	X, Y, W, H       int32
	PadL, PadR, PadT int32
}

func atlasBody(mat int64, sprites []Sprite) []byte {
	var w unitytest.W
	w.PPtr(unitytest.Ref{Path: mat})
	w.I32(int32(len(sprites)))
	for _, s := range sprites {
		w.Str(s.Name).I32(s.X).I32(s.Y).I32(s.W).I32(s.H).I32(0).I32(s.PadL).I32(s.PadR).I32(s.PadT).I32(0)
	}
	return w.F32(1).Out()
}

// material is a Unity 2017.4 material with an unused texture property
// first, then its main texture.
func material(tex int64) []byte {
	var w unitytest.W
	w.Str("Bob").PPtr(unitytest.Ref{Path: 99}).Str("").U32(4).U8(0).U8(0).Align().I32(-1)
	w.I32(0).I32(0) // tags, disabled passes
	w.I32(2)
	w.Str("_AlphaTex").PPtr(unitytest.Ref{}).F32(1).F32(1).F32(0).F32(0)
	w.Str("_MainTex").PPtr(unitytest.Ref{Path: tex}).F32(1).F32(1).F32(0).F32(0)
	return w.I32(0).I32(0).Out()
}

// AddAtlas adds to f, a Unity 2017.4 file, an atlas of code c with
// sprites over the texture: its script, the atlas, its material and
// the texture, path ids first to first+3.
func AddAtlas(f *unitytest.File, first int64, c Code, sprites []Sprite) {
	f.Add(first, 115, unitytest.MonoScript("UIAtlas", "UIAtlas", "", c.Asm()+".dll"))
	f.Add(first+1, 114, unitytest.MonoBehaviour(unitytest.Ref{}, unitytest.Ref{Path: first}, "", atlasBody(first+2, sprites)))
	f.Add(first+2, 21, material(first+3))
	f.Add(first+3, 28, unitytest.Texture{Name: "Alice", Width: TexW, Height: TexH, Format: 4, Data: Texture(), Unity: "2017.4"}.Bytes())
}
