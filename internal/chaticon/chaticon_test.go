package chaticon_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/png"
	"slices"
	"testing"

	"github.com/robdevops/storyengine/internal/chaticon"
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

	public    = clr.FieldPublic
	private   = 0x1
	static    = clr.FieldStatic
	enumValue = 0x606
	ser       = clr.TypeSerializable
)

func sys(name string) *clrtest.Ext { return &clrtest.Ext{Asm: corlib, Namespace: "System", Name: name} }
func ue(name string) *clrtest.Ext {
	return &clrtest.Ext{Asm: core, Namespace: "UnityEngine", Name: name}
}
func base(t clrtest.T) *clrtest.T { return clrtest.Ptr(t) }

func le32(v uint32) []byte { return binary.LittleEndian.AppendUint32(nil, v) }

func cls(ns, name string, flags uint32, b clrtest.Ref, fs ...*clrtest.Field) *clrtest.Type {
	return &clrtest.Type{Namespace: ns, Name: name, Flags: flags, Base: base(clrtest.Class(b)), Fields: fs}
}

func corlibAsm() []byte {
	obj := &clrtest.Type{Namespace: "System", Name: "Object"}
	value := cls("System", "ValueType", clr.TypeAbstract|ser, obj)
	enum := cls("System", "Enum", clr.TypeAbstract|ser, value)
	a := clrtest.Asm{Name: corlib, Types: []*clrtest.Type{obj, value, enum}}
	return a.Bytes()
}

func coreAsm() []byte {
	obj := cls("UnityEngine", "Object", 0, sys("Object"))
	comp := cls("UnityEngine", "Component", 0, obj)
	behav := cls("UnityEngine", "Behaviour", 0, comp)
	mono := cls("UnityEngine", "MonoBehaviour", 0, behav)
	mat := cls("UnityEngine", "Material", 0, obj)
	tex := cls("UnityEngine", "Texture", 0, obj)
	tex2 := cls("UnityEngine", "Texture2D", 0, tex)
	attr := cls("UnityEngine", "SerializeField", clr.TypeSealed, sys("Attribute"))
	a := clrtest.Asm{Name: core, Types: []*clrtest.Type{obj, comp, behav, mono, mat, tex, tex2, attr}}
	return a.Bytes()
}

// icons is a game's code: an enum of pets, an atlas class shaped as
// NGUI's, and a static class with lists of pets, one set from a field's
// data and two element by element, and a method naming each pet's
// sprite by a switch, a comparison and a default of String.Empty.
type icons struct {
	lists  [][]int32 // as the code sets them
	data   []int32   // the first list's, in the hidden field
	bytes  bool      // whether the enum is a byte's, not an int's
	beqVal int32     // the pet the comparison names, if not 7
}

func (c icons) asm() []byte {
	elem, beq := clrtest.I4, c.beqVal
	if c.bytes {
		elem = clrtest.U1
	}
	if beq == 0 {
		beq = 7
	}
	pet := cls("", "Pet", clr.TypeSealed, sys("Enum"), &clrtest.Field{Name: "value__", Flags: enumValue, Type: elem})
	petT := clrtest.ValueType(pet)
	i4 := func(n string) *clrtest.Field { return &clrtest.Field{Name: n, Flags: public, Type: clrtest.I4} }
	data := cls("", "SpriteData", ser, sys("Object"), &clrtest.Field{Name: "name", Flags: public, Type: clrtest.String},
		i4("x"), i4("y"), i4("width"), i4("height"), i4("borderLeft"),
		i4("paddingLeft"), i4("paddingRight"), i4("paddingTop"), i4("paddingBottom"))
	sf := []clrtest.Ref{ue("SerializeField")}
	list := &clrtest.Ext{Asm: corlib, Namespace: "System.Collections.Generic", Name: "List`1"}
	atlas := cls("", "UIAtlas", 0, ue("MonoBehaviour"),
		&clrtest.Field{Name: "material", Flags: private, Type: clrtest.Class(ue("Material")), Attrs: sf},
		&clrtest.Field{Name: "mSprites", Flags: private, Type: clrtest.Generic(list, clrtest.Class(data)), Attrs: sf},
		&clrtest.Field{Name: "mPixelSize", Flags: private, Type: clrtest.R4, Attrs: sf})
	var blob []byte
	for _, v := range c.data {
		if c.bytes {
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
	if c.bytes {
		stelem = 0x9c
	}
	var cctor []clrtest.Ins
	for i, l := range c.lists {
		cctor = append(cctor, clrtest.LdcI4(int32(len(l))), clrtest.Op(0x8d, le32(petTok)...))
		if i == 0 && c.data != nil {
			cctor = append(cctor, clrtest.Op(0x25), clrtest.Op(0xd0, le32(hiddenTok)...),
				clrtest.Call(clrtest.Class(&clrtest.Ext{Asm: corlib, Namespace: "System.Runtime.CompilerServices", Name: "RuntimeHelpers"}),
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
	code := []clrtest.Ins{clrtest.Ldsfld(clrtest.Class(sys("String")), "Empty", clrtest.String), clrtest.Op(0x0a),
		clrtest.Op(0x02), clrtest.LdcI4(1), clrtest.Op(0x59), clrtest.Switch(6+long, 14+long, 22+long),
		clrtest.Op(0x02), clrtest.LdcI4(beq), clrtest.Op(0x2e, 26), clrtest.Op(0x2b, 30)}
	code = append(code, str("alice_cat")...)
	code = append(code, clrtest.Op(0x2b, 22))
	code = append(code, str("bob_dog")...)
	code = append(code, clrtest.Op(0x2b, 14))
	code = append(code, str("alice_fish")...)
	code = append(code, clrtest.Op(0x2b, 6))
	code = append(code, str("bob_owl")...)
	code = append(code, clrtest.Op(0x06), clrtest.Ret)
	holder.Methods = []*clrtest.Method{
		{Name: ".cctor", Flags: 0x1891, Ret: clrtest.Void, Code: cctor, Fat: true},
		{Name: "SpriteOf", Flags: 0x96, Ret: clrtest.String, Args: []clrtest.T{petT}, Code: code, Fat: true},
	}
	a := clrtest.Asm{Name: game, Types: types}
	return a.Bytes()
}

func domain(t *testing.T, c icons) *clr.Domain {
	var d clr.Domain
	for _, b := range [][]byte{corlibAsm(), coreAsm(), c.asm()} {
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

var standard = icons{lists: [][]int32{{2, 1, 3}, {7, 2}, {3, 9}}, data: []int32{2, 1, 3}}

func TestScan(t *testing.T) {
	l, err := chaticon.Scan(domain(t, standard))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.EqualFunc(l.Chapters, standard.lists, slices.Equal) {
		t.Errorf("chapters %v, want %v", l.Chapters, standard.lists)
	}
	want := map[int32]string{1: "alice_cat", 2: "bob_dog", 3: "alice_fish", 7: "bob_owl", 9: ""}
	if len(l.Names) != len(want) {
		t.Errorf("names %v, want %v", l.Names, want)
	}
	for id, n := range want {
		if l.Names[id] != n {
			t.Errorf("icon %d named %q, want %q", id, l.Names[id], n)
		}
	}
}

func TestScanByteEnum(t *testing.T) {
	c := icons{lists: [][]int32{{200, 1}, {200, 3}}, data: []int32{200, 1}, bytes: true, beqVal: 200}
	l, err := chaticon.Scan(domain(t, c))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.EqualFunc(l.Chapters, c.lists, slices.Equal) {
		t.Errorf("chapters %v, want %v", l.Chapters, c.lists)
	}
	if l.Names[200] != "bob_owl" {
		t.Errorf("icon 200 named %q, want bob_owl", l.Names[200])
	}
}

func TestScanStelemOnly(t *testing.T) {
	c := icons{lists: [][]int32{{1}, {2, 3}}}
	l, err := chaticon.Scan(domain(t, c))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.EqualFunc(l.Chapters, c.lists, slices.Equal) {
		t.Errorf("chapters %v, want %v", l.Chapters, c.lists)
	}
}

func TestScanNone(t *testing.T) {
	var d clr.Domain
	for _, b := range [][]byte{corlibAsm(), coreAsm()} {
		a, _ := clr.Read(b)
		d.Add(a)
	}
	if _, err := chaticon.Scan(&d); !errors.Is(err, chaticon.ErrNone) {
		t.Errorf("Scan of code with no lists: %v, want ErrNone", err)
	}
}

// The texture is 8 by 4, each pixel's red its column and green its row
// from the top; the atlas's sprites are NGUI rectangles from the top
// left.
const texW, texH = 8, 4

func texture() []byte {
	var b []byte
	for r := range texH { // Unity's rows bottom first
		y := texH - 1 - r
		for x := range texW {
			b = append(b, byte(x), byte(y), 7, 255)
		}
	}
	return b
}

type sprite struct {
	name             string
	x, y, w, h       int32
	padL, padR, padT int32
}

func atlasBody(mat int64, sprites []sprite) []byte {
	var w unitytest.W
	w.PPtr(unitytest.Ref{Path: mat})
	w.I32(int32(len(sprites)))
	for _, s := range sprites {
		w.Str(s.name).I32(s.x).I32(s.y).I32(s.w).I32(s.h).I32(0).I32(s.padL).I32(s.padR).I32(s.padT).I32(0)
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

func build(t *testing.T, sprites []sprite) *unity.Build {
	f := unitytest.File{Version: 17, Unity: "2017.4.40f1"}
	f.Add(1, 115, unitytest.MonoScript("UIAtlas", "UIAtlas", "", game+".dll"))
	f.Add(2, 114, unitytest.MonoBehaviour(unitytest.Ref{}, unitytest.Ref{Path: 1}, "", atlasBody(3, sprites)))
	f.Add(3, 21, material(4))
	f.Add(4, 28, unitytest.Texture{Name: "Alice", Width: texW, Height: texH, Format: 4, Data: texture(), Unity: "2017.4"}.Bytes())
	b, err := unity.OpenBuild(unitytest.FS{"globalgamemanagers": f.Bytes()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { b.Close() })
	return b
}

func decode(t *testing.T, p []byte) *image.NRGBA {
	m, err := png.Decode(bytes.NewReader(p))
	if err != nil {
		t.Fatal(err)
	}
	n, ok := m.(*image.NRGBA)
	if !ok {
		t.Fatalf("a %T, want NRGBA", m)
	}
	return n
}

func TestRead(t *testing.T) {
	b := build(t, []sprite{
		{name: "alice_cat", x: 0, y: 0, w: 2, h: 2},
		{name: "bob_dog", x: 2, y: 1, w: 3, h: 2, padL: 1, padT: 1},
		{name: "alice_fish", x: 6, y: 2, w: 2, h: 2},
		{name: "bob_owl", x: 4, y: 0, w: 1, h: 1, padR: 2},
	})
	s, err := chaticon.Read(b, domain(t, standard))
	if err != nil {
		t.Fatal(err)
	}
	if s.Chapters() != 3 || s.Missing != 1 {
		t.Fatalf("%d chapters and %d missing, want 3 and 1", s.Chapters(), s.Missing)
	}
	var got [][]int32
	for n := 1; n <= s.Chapters(); n++ {
		var ids []int32
		for _, ic := range s.Chapter(n) {
			ids = append(ids, ic.ID)
		}
		got = append(got, ids)
	}
	if want := [][]int32{{2, 1, 3}, {7, 2}, {3}}; !slices.EqualFunc(got, want, slices.Equal) {
		t.Errorf("chapters %v, want %v", got, want)
	}
	if s.Chapter(0) != nil || s.Chapter(4) != nil {
		t.Error("a chapter out of range has icons")
	}
	dog, ok := s.Icon(2)
	if !ok {
		t.Fatal("no icon 2")
	}
	m := decode(t, dog.PNG)
	if dog.Width != 4 || dog.Height != 3 || m.Rect.Dx() != 4 || m.Rect.Dy() != 3 {
		t.Fatalf("icon 2 is %dx%d (%v), want 4x3", dog.Width, dog.Height, m.Rect)
	}
	for y := range 3 {
		for x := range 4 {
			c := m.NRGBAAt(x, y)
			if x == 0 || y == 0 {
				if c.A != 0 {
					t.Errorf("padding at %d,%d is %v", x, y, c)
				}
				continue
			}
			if want := (image.Point{2 + x - 1, 1 + y - 1}); int(c.R) != want.X || int(c.G) != want.Y || c.A != 255 {
				t.Errorf("pixel %d,%d is %v, want the texture's %v", x, y, c, want)
			}
		}
	}
	owl, _ := s.Icon(7)
	if owl.Width != 3 || owl.Height != 1 {
		t.Errorf("icon 7 is %dx%d, want 3x1", owl.Width, owl.Height)
	}
	if c := decode(t, owl.PNG).NRGBAAt(0, 0); c.R != 4 || c.G != 0 {
		t.Errorf("icon 7's pixel is %v, want the texture's 4,0", c)
	}
	if _, ok := s.Icon(9); ok {
		t.Error("an icon with no sprite has a picture")
	}
}

func TestReadOutsideTexture(t *testing.T) {
	for _, bad := range []sprite{
		{name: "bob_dog", x: 2, y: 1, w: 50000, h: 50000},
		{name: "bob_dog", x: 2, y: 1, w: 3, h: 2, padL: 1 << 30},
		{name: "bob_dog", x: 7, y: 3, w: 2, h: 1},
	} {
		b := build(t, []sprite{{name: "alice_cat", x: 0, y: 0, w: 2, h: 2}, bad})
		if _, err := chaticon.Read(b, domain(t, standard)); !errors.Is(err, ngui.ErrAtlas) {
			t.Errorf("%+v: %v, want ErrAtlas", bad, err)
		}
	}
}

func TestReadNoAtlas(t *testing.T) {
	f := unitytest.File{Version: 17, Unity: "2017.4.40f1"}
	b, err := unity.OpenBuild(unitytest.FS{"globalgamemanagers": f.Bytes()})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if _, err := chaticon.Read(b, domain(t, standard)); err == nil {
		t.Error("icons read from a build with no atlas")
	}
}
