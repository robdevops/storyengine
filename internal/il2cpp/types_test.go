package il2cpp_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/robdevops/storyengine/internal/il2cpp"
	it "github.com/robdevops/storyengine/internal/il2cpp/il2cpptest"
)

// garden is a small made-up build: a corlib, a Unity core module that
// UnityEngine.dll forwards to, a game assembly and a localisation
// assembly whose namespace the game assembly shares.
type garden struct {
	b *it.Build

	object, valueType, enum, int32, str, chunk, list, dict *it.Type
	behaviour, serializeField, note                        *it.Type
	alice, mood, spot, bob, box, box2, intBox              *it.Type
	locTerm, gameTerm                                      *it.Type
}

func newGarden() *garden {
	g := &garden{}
	g.object = &it.Type{Namespace: "System", Name: "Object", Flags: 0x2001, Elem: it.ElemObject}
	g.valueType = &it.Type{Namespace: "System", Name: "ValueType", Parent: it.Class(g.object)}
	g.enum = &it.Type{Namespace: "System", Name: "Enum", Parent: it.Class(g.valueType)}
	g.int32 = &it.Type{Namespace: "System", Name: "Int32", ValueType: true, Elem: it.ElemI4, Parent: it.Class(g.valueType)}
	g.str = &it.Type{Namespace: "System", Name: "String", Elem: it.ElemString, Parent: it.Class(g.object)}
	g.list = &it.Type{Namespace: "System.Collections.Generic", Name: "List`1", Generics: []string{"T"}, Parent: it.Class(g.object)}
	g.dict = &it.Type{Namespace: "System.Collections.Generic", Name: "Dictionary`2", Generics: []string{"TKey", "TValue"}, Parent: it.Class(g.object)}
	// A type nested in one whose own type il2cpp tags by its element type.
	g.chunk = &it.Type{Name: "Chunk", Outer: g.str, Flags: 0x3, Parent: it.Class(g.object)}
	corlib := &it.Module{Name: "mscorlib.dll", Types: []*it.Type{g.object, g.valueType, g.enum, g.int32, g.str, g.chunk, g.list, g.dict}}

	g.behaviour = &it.Type{Namespace: "UnityEngine", Name: "MonoBehaviour", Parent: it.Class(g.object)}
	g.serializeField = &it.Type{Namespace: "UnityEngine", Name: "SerializeField", Parent: it.Class(g.object)}
	core := &it.Module{Name: "UnityEngine.CoreModule.dll", Types: []*it.Type{g.behaviour, g.serializeField}}
	unity := &it.Module{Name: "UnityEngine.dll", Exports: []*it.Type{g.behaviour, g.serializeField}}

	g.note = &it.Type{Namespace: "Garden", Name: "NoteAttribute", Parent: it.Class(g.object)}
	g.alice = &it.Type{Namespace: "Garden", Name: "Alice", Flags: 0x100001, Parent: it.Class(g.behaviour)}
	g.mood = &it.Type{Name: "Mood", Outer: g.alice, Flags: 0x102, ValueType: true, Enum: true,
		Parent: it.Class(g.enum), Underlying: it.Prim(it.ElemI4),
		Fields: []*it.Member{{Name: "value__", Type: it.Prim(it.ElemI4), Attrs: 0x606}}}
	g.spot = &it.Type{Name: "Spot", Outer: g.mood, Flags: 0x2102, ValueType: true, Parent: it.Class(g.valueType),
		Fields: []*it.Member{{Name: "x", Type: it.Prim(it.ElemR4), Attrs: 6}}}
	g.bob = &it.Type{Namespace: "Garden", Name: "Bob", Flags: 0x2001, Parent: it.Class(g.object)}
	g.box = &it.Type{Namespace: "Garden", Name: "Box`1", Flags: 0x2001, Generics: []string{"T"}, Parent: it.Class(g.object),
		Fields: []*it.Member{{Name: "item", Type: it.Var(0), Attrs: 6}, {Name: "items", Type: it.Array(it.Var(0)), Attrs: 6}}}
	g.box2 = &it.Type{Namespace: "Garden", Name: "Pair`2", Flags: 0x2001, Generics: []string{"A", "B"},
		Parent: it.Generic(g.box, it.Var(1))}
	g.intBox = &it.Type{Namespace: "Garden", Name: "IntBox", Flags: 0x2001, Parent: it.Generic(g.box, it.Prim(it.ElemI4))}
	g.gameTerm = &it.Type{Namespace: "Alice.Loc", Name: "Term", Parent: it.Class(g.object)}
	g.alice.Fields = []*it.Member{
		{Name: "age", Type: it.Prim(it.ElemI4), Attrs: 6},
		{Name: "nick", Type: it.Prim(it.ElemString), Attrs: 1, Has: []*it.Type{g.note, g.serializeField}},
		{Name: "secret", Type: it.Prim(it.ElemString), Attrs: 1, Has: []*it.Type{g.note}},
		{Name: "friends", Type: it.Generic(g.list, it.Class(g.bob)), Attrs: 6},
		{Name: "pets", Type: it.Generic(g.dict, it.Prim(it.ElemString), it.Generic(g.list, it.Struct(g.int32))), Attrs: 6},
		{Name: "mood", Type: it.Struct(g.mood), Attrs: 6},
		{Name: "tags", Type: it.Array(it.Prim(it.ElemString)), Attrs: 6},
		{Name: "count", Type: it.Prim(it.ElemI4), Attrs: 0x16},
		{Name: "hidden", Type: it.Prim(it.ElemI4), Attrs: 0x86},
		{Name: "where", Type: it.Prim(it.ElemPtr), Attrs: 6},
	}
	game := &it.Module{Name: "Assembly-CSharp.dll", Types: []*it.Type{g.note, g.alice, g.mood, g.spot, g.bob, g.box, g.box2, g.intBox, g.gameTerm}}

	g.locTerm = &it.Type{Namespace: "Alice.Loc", Name: "Term", Flags: 0x2001, Parent: it.Class(g.object),
		Fields: []*it.Member{{Name: "key", Type: it.Prim(it.ElemString), Attrs: 6}}}
	loc := &it.Module{Name: "Alice.Loc.dll", Types: []*it.Type{g.locTerm}}

	g.b = &it.Build{Modules: []*it.Module{corlib, core, unity, game, loc}}
	return g
}

func openBuild(t *testing.T, b *it.Build) *il2cpp.Image {
	t.Helper()
	bin, meta := b.Bytes()
	im, err := il2cpp.Open(bytes.NewReader(bin), int64(len(bin)), meta)
	if err != nil {
		t.Fatal(err)
	}
	return im
}

func class(t *testing.T, im *il2cpp.Image, i int) *il2cpp.Class {
	t.Helper()
	c, err := im.Class(i)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func field(t *testing.T, c *il2cpp.Class, name string) il2cpp.Field {
	t.Helper()
	for _, f := range c.Fields {
		if f.Name == name {
			return f
		}
	}
	t.Fatalf("%s has no field %s", c.Name, name)
	return il2cpp.Field{}
}

// TestOpenShapes finds the registration in libraries of several shapes,
// each with decoy words that match the search's pattern.
func TestOpenShapes(t *testing.T) {
	for name, set := range map[string]func(b *it.Build){
		"plain":         func(b *it.Build) {},
		"v31":           func(b *it.Build) { b.Version = 31 },
		"v24":           func(b *it.Build) { b.Version = 24 },
		"iphone":        func(b *it.Build) { b.Version, b.Lib.MachO = 24, true },
		"iphone, newer": func(b *it.Build) { b.Lib.MachO = true },
		"relr":          func(b *it.Build) { b.Lib.RELR = true },
		"android":       func(b *it.Build) { b.Lib.RELR, b.Lib.AndroidRELR = true, true },
		"x86-64":        func(b *it.Build) { b.Lib.Machine = it.EMX8664 },
		"pairip": func(b *it.Build) {
			b.Lib.Align, b.Lib.DynamicSeg = 0x4000, true
			b.Lib.Seg(0, it.PFR, make([]byte, 0x200))
			b.Lib.Seg(0x4100, it.PFR|it.PFX, make([]byte, 0x80))
			b.Lib.Seg(0x8200, it.PFR|it.PFW, make([]byte, 16))
			b.Lib.Seg(0xc300, it.PFR|it.PFX, make([]byte, 0x40))
			b.DataAt = 0x14400
		},
	} {
		t.Run(name, func(t *testing.T) {
			g := newGarden()
			g.b.Decoys = 3
			set(g.b)
			im := openBuild(t, g.b)
			if want := g.b.Version; want != 0 && im.Version() != want || want == 0 && im.Version() != 29 {
				t.Errorf("Version = %d", im.Version())
			}
			if im.Classes() != 20 {
				t.Errorf("Classes = %d, want 20", im.Classes())
			}
			if im.Types() <= im.Classes() {
				t.Errorf("Types = %d", im.Types())
			}
			c := class(t, im, g.b.Index(g.alice))
			if c.Namespace != "Garden" || c.Name != "Alice" || c.Asm != "Assembly-CSharp" || len(c.Fields) != 10 {
				t.Errorf("Alice is %+v", c)
			}
			for i := range im.Classes() {
				class(t, im, i)
			}
		})
	}
}

func TestRegistrationErrors(t *testing.T) {
	for name, tc := range map[string]struct {
		set  func(b *it.Build)
		want string
	}{
		"none":      {func(b *it.Build) { b.NoRegistration, b.Decoys = true, 2 }, "not found"},
		"ambiguous": {func(b *it.Build) { b.Twice = true }, "ambiguous"},
		"bad byval": {func(b *it.Build) { b.BadByVal = true }, "not found"},
	} {
		t.Run(name, func(t *testing.T) {
			g := newGarden()
			tc.set(g.b)
			bin, meta := g.b.Bytes()
			_, err := il2cpp.Open(bytes.NewReader(bin), int64(len(bin)), meta)
			if !errors.Is(err, il2cpp.ErrFormat) || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("Open: %v, want ErrFormat %q", err, tc.want)
			}
		})
	}
}

func TestOpenErrors(t *testing.T) {
	bin, meta := newGarden().b.Bytes()
	if _, err := il2cpp.Open(bytes.NewReader(bin), int64(len(bin)), meta[:100]); !errors.Is(err, il2cpp.ErrFormat) {
		t.Errorf("cut metadata: %v", err)
	}
	if _, err := il2cpp.Open(bytes.NewReader(bin[:100]), 100, meta); !errors.Is(err, il2cpp.ErrFormat) {
		t.Errorf("cut library: %v", err)
	}
	// Typedefs whose fields overlap, adding up to more than the table:
	// each of them lists every field.
	over := bytes.Clone(meta)
	off, size := it.Section(over, it.SecTypeDefs)
	_, fsize := it.Section(over, it.SecFields)
	for k := range int(size) / 88 {
		binary.LittleEndian.PutUint32(over[int(off)+88*k+32:], 0)
		binary.LittleEndian.PutUint16(over[int(off)+88*k+68:], uint16(fsize/12))
	}
	if _, err := il2cpp.Open(bytes.NewReader(bin), int64(len(bin)), over); !errors.Is(err, il2cpp.ErrFormat) {
		t.Errorf("field counts over the table: %v", err)
	}
	// The metadata of another build: its typedef count matches nothing.
	other := &it.Build{Modules: []*it.Module{{Name: "Bob.dll", Types: []*it.Type{{Namespace: "Bob", Name: "Only"}}}}}
	_, meta2 := other.Bytes()
	if _, err := il2cpp.Open(bytes.NewReader(bin), int64(len(bin)), meta2); !errors.Is(err, il2cpp.ErrFormat) {
		t.Errorf("mismatched files: %v", err)
	}
}

// eachForm runs a test on the garden as an Android build's, and as an
// iPhone's of older and newer metadata.
func eachForm(t *testing.T, test func(t *testing.T, g *garden)) {
	for name, set := range map[string]func(b *it.Build){
		"android": func(b *it.Build) {},
		"iphone":  func(b *it.Build) { b.Version, b.Lib.MachO = 24, true },
		"newer":   func(b *it.Build) { b.Lib.MachO = true },
	} {
		t.Run(name, func(t *testing.T) {
			g := newGarden()
			set(g.b)
			test(t, g)
		})
	}
}

func TestFieldTypes(t *testing.T) { eachForm(t, checkFieldTypes) }

func checkFieldTypes(t *testing.T, g *garden) {
	im := openBuild(t, g.b)
	alice := class(t, im, g.b.Index(g.alice))
	if alice.Flags != 0x100001 || alice.Bits != 0 {
		t.Errorf("Alice's flags %#x, bits %#x", alice.Flags, alice.Bits)
	}
	if p := alice.Parent; p == nil || p.Elem != il2cpp.ElemClass || p.Def != g.b.Index(g.behaviour) {
		t.Errorf("Alice's parent %+v", p)
	}
	if alice.Element != nil {
		t.Errorf("Alice has an element type")
	}

	age := field(t, alice, "age")
	if age.Type.Elem != il2cpp.ElemI4 || age.Attrs != 6 || age.Type.Attrs != 6 || age.SerializeField {
		t.Errorf("age is %+v %+v", age, age.Type)
	}
	if f := field(t, alice, "nick"); f.Type.Elem != il2cpp.ElemString || f.Attrs != 1 || !f.SerializeField {
		t.Errorf("nick is %+v", f)
	}
	if f := field(t, alice, "secret"); f.SerializeField {
		t.Errorf("secret has [SerializeField]")
	}
	if f := field(t, alice, "count"); f.Attrs != 0x16 {
		t.Errorf("static count's attrs %#x", f.Attrs)
	}
	if f := field(t, alice, "hidden"); f.Attrs != 0x86 {
		t.Errorf("hidden's attrs %#x", f.Attrs)
	}
	if f := field(t, alice, "where"); f.Type.Elem != il2cpp.ElemPtr || f.Type.Def != 0 || f.Type.Of != nil {
		t.Errorf("a pointer field is %+v", f.Type)
	}

	friends := field(t, alice, "friends").Type
	if friends.Elem != il2cpp.ElemGenericInst || friends.Def != g.b.Index(g.list) || len(friends.Args) != 1 ||
		friends.Args[0].Elem != il2cpp.ElemClass || friends.Args[0].Def != g.b.Index(g.bob) {
		t.Errorf("friends is %+v", friends)
	}
	pets := field(t, alice, "pets").Type
	if pets.Elem != il2cpp.ElemGenericInst || pets.Def != g.b.Index(g.dict) || len(pets.Args) != 2 ||
		pets.Args[0].Elem != il2cpp.ElemString {
		t.Fatalf("pets is %+v", pets)
	}
	inner := pets.Args[1]
	if inner.Elem != il2cpp.ElemGenericInst || inner.Def != g.b.Index(g.list) || len(inner.Args) != 1 ||
		inner.Args[0].Elem != il2cpp.ElemI4 {
		t.Errorf("pets' value type is %+v", inner)
	}
	// A built-in type has its own tag wherever it is named, System.Object
	// as a base too, with its typedef.
	if p := class(t, im, g.b.Index(g.valueType)).Parent; p == nil || p.Elem != il2cpp.ElemObject || p.Def != g.b.Index(g.object) {
		t.Errorf("ValueType's parent %+v", p)
	}
	if mood := field(t, alice, "mood").Type; mood.Elem != il2cpp.ElemValueType || mood.Def != g.b.Index(g.mood) {
		t.Errorf("mood is %+v", mood)
	}
	if tags := field(t, alice, "tags").Type; tags.Elem != il2cpp.ElemSZArray || tags.Of == nil || tags.Of.Elem != il2cpp.ElemString {
		t.Errorf("tags is %+v", tags)
	}

	list := class(t, im, g.b.Index(g.list))
	if list.Namespace != "System.Collections.Generic" || list.Name != "List`1" || list.Asm != "mscorlib" {
		t.Errorf("List is %s %s in %s", list.Namespace, list.Name, list.Asm)
	}
	if str := class(t, im, g.b.Index(g.str)); str.Name != "String" {
		t.Errorf("String is %+v", str)
	}
}

func TestNestedAndEnum(t *testing.T) { eachForm(t, checkNestedAndEnum) }

func checkNestedAndEnum(t *testing.T, g *garden) {
	im := openBuild(t, g.b)
	mood := class(t, im, g.b.Index(g.mood))
	if mood.Namespace != "Garden" || mood.Name != "Alice/Mood" {
		t.Errorf("Mood is named %q %q", mood.Namespace, mood.Name)
	}
	if mood.Bits != 3 || mood.Flags != 0x102 {
		t.Errorf("Mood's bits %#x, flags %#x", mood.Bits, mood.Flags)
	}
	if e := mood.Element; e == nil || e.Elem != il2cpp.ElemI4 {
		t.Errorf("Mood's underlying type %+v", e)
	}
	if f := field(t, mood, "value__"); f.Attrs != 0x606 || f.Type.Elem != il2cpp.ElemI4 {
		t.Errorf("value__ is %+v", f)
	}
	if c := class(t, im, g.b.Index(g.chunk)); c.Namespace != "System" || c.Name != "String/Chunk" {
		t.Errorf("Chunk is named %q %q", c.Namespace, c.Name)
	}
	spot := class(t, im, g.b.Index(g.spot))
	if spot.Namespace != "Garden" || spot.Name != "Alice/Mood/Spot" || spot.Bits != 1 || spot.Element != nil {
		t.Errorf("Spot is %+v", spot)
	}
}

func TestGenerics(t *testing.T) { eachForm(t, checkGenerics) }

func checkGenerics(t *testing.T, g *garden) {
	im := openBuild(t, g.b)
	box := class(t, im, g.b.Index(g.box))
	if f := field(t, box, "item"); f.Type.Elem != il2cpp.ElemVar || f.Type.Var != 0 {
		t.Errorf("item is %+v", f.Type)
	}
	if f := field(t, box, "items"); f.Type.Elem != il2cpp.ElemSZArray || f.Type.Of.Elem != il2cpp.ElemVar {
		t.Errorf("items is %+v", f.Type)
	}
	pair := class(t, im, g.b.Index(g.box2))
	p := pair.Parent
	if p == nil || p.Elem != il2cpp.ElemGenericInst || p.Def != g.b.Index(g.box) || len(p.Args) != 1 ||
		p.Args[0].Elem != il2cpp.ElemVar || p.Args[0].Var != 1 {
		t.Errorf("Pair's base is %+v", p)
	}
	ib := class(t, im, g.b.Index(g.intBox))
	if p := ib.Parent; p == nil || p.Elem != il2cpp.ElemGenericInst || len(p.Args) != 1 || p.Args[0].Elem != il2cpp.ElemI4 {
		t.Errorf("IntBox's base is %+v", p)
	}
}

// TestCycle: an array type that is its own element stops at the depth
// limit, and only its class fails.
func TestCycle(t *testing.T) {
	g := newGarden()
	loop := &it.Ref{Elem: it.ElemSZArray}
	loop.Of = loop
	g.bob.Fields = []*it.Member{{Name: "loop", Type: loop, Attrs: 6}}
	im := openBuild(t, g.b)
	if _, err := im.Class(g.b.Index(g.bob)); !errors.Is(err, il2cpp.ErrFormat) {
		t.Errorf("a cycle: %v", err)
	}
	class(t, im, g.b.Index(g.alice))
	if _, err := im.Class(im.Classes()); err == nil {
		t.Errorf("Class past the end gave no error")
	}
}

func TestLookup(t *testing.T) {
	g := newGarden()
	im := openBuild(t, g.b)
	for _, tc := range []struct {
		asm, ns, name string
		want          *it.Type // nil: not found
	}{
		{"Assembly-CSharp", "Garden", "Alice", g.alice},
		{"Assembly-CSharp.dll", "Garden", "Alice", g.alice},
		{"assembly-csharp.DLL", "Garden", "Alice", g.alice},
		{"Assembly-CSharp", "Garden", "Alice/Mood", g.mood},
		{"Assembly-CSharp", "Garden", "Alice/Mood/Spot", g.spot},
		{"Assembly-CSharp", "Garden", "Mood", nil},
		{"Assembly-CSharp", "Garden", "Carol", nil},
		{"mscorlib", "Garden", "Alice", nil}, // a known image without it: no fallback
		// Forwarded by UnityEngine.dll to the core module.
		{"UnityEngine", "UnityEngine", "MonoBehaviour", g.behaviour},
		{"UnityEngine.dll", "UnityEngine", "SerializeField", g.serializeField},
		{"UnityEngine.CoreModule", "UnityEngine", "MonoBehaviour", g.behaviour},
		{"UnityEngine", "UnityEngine", "Object", nil},
		// The fallback, for no image or an unknown one: only a unique name.
		{"", "Garden", "Bob", g.bob},
		{"Carol", "Garden", "Bob", g.bob},
		{"", "Alice.Loc", "Term", nil},
		{"Carol", "Alice.Loc", "Term", nil},
		// One namespace in two images: each image's own.
		{"Alice.Loc", "Alice.Loc", "Term", g.locTerm},
		{"Assembly-CSharp", "Alice.Loc", "Term", g.gameTerm},
	} {
		i, ok := im.Lookup(tc.asm, tc.ns, tc.name)
		switch {
		case tc.want == nil && ok:
			t.Errorf("Lookup(%q, %q, %q) = %d, want none", tc.asm, tc.ns, tc.name, i)
		case tc.want != nil && (!ok || i != g.b.Index(tc.want)):
			t.Errorf("Lookup(%q, %q, %q) = %d, %v; want %d", tc.asm, tc.ns, tc.name, i, ok, g.b.Index(tc.want))
		}
	}
	term := class(t, im, g.b.Index(g.locTerm))
	if term.Asm != "Alice.Loc" || len(term.Fields) != 1 {
		t.Errorf("Term is %+v", term)
	}
}

func TestConcurrent(t *testing.T) {
	g := newGarden()
	im := openBuild(t, g.b)
	var wg sync.WaitGroup
	got := make([]*il2cpp.Class, 8)
	for k := range got {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, ok := im.Lookup("Garden", "Garden", "Alice"); !ok {
				t.Error("Lookup failed")
			}
			for i := range im.Classes() {
				c, err := im.Class(i)
				if err != nil {
					t.Error(err)
					return
				}
				if i == g.b.Index(g.alice) {
					got[k] = c
				}
			}
		}()
	}
	wg.Wait()
	for _, c := range got[1:] {
		if c != got[0] {
			t.Errorf("Class built twice")
		}
	}
}

func FuzzOpen(f *testing.F) {
	g := newGarden()
	bin, meta := g.b.Bytes()
	f.Add(bin, meta, uint32(0), byte(0))
	g.b.Version, g.b.Lib.RELR = 31, true
	bin, meta = g.b.Bytes()
	f.Add(bin, meta, uint32(len(bin)/2), byte(0xff))
	f.Fuzz(func(t *testing.T, bin, meta []byte, at uint32, x byte) {
		if len(bin) > 1<<20 || len(meta) > 1<<20 {
			return
		}
		// Change one byte of each, as a mutation the fuzzer is slow to
		// find in two inputs at once.
		if len(bin) > 0 {
			bin[int(at)%len(bin)] ^= x
		}
		if len(meta) > 0 {
			meta[int(at)%len(meta)] ^= x
		}
		im, err := il2cpp.Open(bytes.NewReader(bin), int64(len(bin)), meta)
		if err != nil {
			return
		}
		for i := range min(im.Classes(), 1000) {
			im.Class(i)
		}
		im.Lookup("Assembly-CSharp", "Garden", "Alice")
		im.Lookup("", "Garden", "Bob")
		im.Lookup("UnityEngine", "UnityEngine", "MonoBehaviour")
	})
}
