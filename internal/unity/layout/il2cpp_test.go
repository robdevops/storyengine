package layout_test

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/clr/clrtest"
	"github.com/robdevops/storyengine/internal/il2cpp"
	it "github.com/robdevops/storyengine/internal/il2cpp/il2cpptest"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/layout"
	"github.com/robdevops/storyengine/internal/unity/unitytest"
)

func open(t testing.TB, bin, meta []byte) *il2cpp.Image {
	t.Helper()
	im, err := il2cpp.Open(bytes.NewReader(bin), int64(len(bin)), meta)
	if err != nil {
		t.Fatal(err)
	}
	return im
}

// il2Domain is d built with IL2CPP, as a Source.
func il2Domain(t testing.TB, d *clr.Domain) layout.Source {
	t.Helper()
	bin, meta := it.FromDomain(d)
	return layout.IL2CPP(open(t, bin, meta))
}

// describe writes n's layout out, for a message.
func describe(n *layout.Node) string {
	if n == nil {
		return "nil"
	}
	s := fmt.Sprintf("%d/%d/%s", n.Kind, n.Prim, n.Type)
	if n.Elem != nil {
		s += "[" + describe(n.Elem) + "]"
	}
	if len(n.Fields) > 0 {
		var fs []string
		for _, m := range n.Fields {
			a := ""
			if m.Align {
				a = "^"
			}
			fs = append(fs, m.Name+a+":"+describe(m.Node))
		}
		s += "{" + strings.Join(fs, " ") + "}"
	}
	return s
}

// TestIL2CPPParity: every class of the test assemblies has the same
// layout read through IL2CPP as through the assemblies, in each version
// of Unity whose rules differ.
func TestIL2CPPParity(t *testing.T) {
	d := domain(t)
	src := il2Domain(t, d)
	// These depend on a type no assembly defines, which a Mono build can
	// lack but an IL2CPP build can't: FromDomain makes it an empty class,
	// so they read through IL2CPP but not through the assemblies.
	stubbed := map[string]bool{"Garden.Missing": true, "Garden.Stray": true, "Garden.Strays": true,
		"UnityEngine.SerializeField": true}
	versions := []unity.Version{{Major: 5, Minor: 4}, unity.Unity5_5, unity.Unity5_6, unity.Unity2018, unity.Unity2019, unity.Unity2020, {Major: 2022, Minor: 3}}
	compared := 0
	for _, v := range versions {
		mono, il2 := layout.NewFor(layout.CLR(d), v), layout.NewFor(src, v)
		for _, a := range d.Assemblies() {
			for _, ty := range a.Types {
				ns, name := ty.Full()
				full := ty.String()
				want, werr := mono.Script(a.Name+".dll", ns, name)
				got, gerr := il2.Script(a.Name+".dll", ns, name)
				switch {
				case stubbed[full]:
					if werr == nil {
						t.Errorf("%v %s: read through the assemblies", v, full)
					}
				case werr != nil || gerr != nil:
					if !errors.Is(werr, layout.ErrFormat) || !errors.Is(gerr, layout.ErrFormat) {
						t.Errorf("%v %s: %v; through IL2CPP %v", v, full, werr, gerr)
					}
				case !reflect.DeepEqual(got, want):
					t.Errorf("%v %s:\n got %s\nwant %s", v, full, describe(got), describe(want))
				default:
					compared++
				}
			}
		}
	}
	if compared < 30*len(versions) {
		t.Errorf("%d layouts compared", compared)
	}
}

// TestIL2CPPDecode: data decodes the same through IL2CPP's layouts.
func TestIL2CPPDecode(t *testing.T) {
	l := layout.New(il2Domain(t, domain(t)))
	decode := func(name string, body []byte) string {
		t.Helper()
		n, err := l.Script(game+".dll", "Garden", name)
		if err != nil {
			t.Fatal(err)
		}
		v, err := layout.Decode(n, body)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return show(v)
	}
	var w unitytest.W
	w.PPtr(unitytest.Ref{Path: 1}).I32(1).PPtr(unitytest.Ref{Path: 2}).Str("Hello, Bob")
	if got, want := decode("AliceSays", w.Out()), `{item:@0:1 items:[@0:2] line:"Hello, Bob"}`; got != want {
		t.Errorf("AliceSays: %s, want %s", got, want)
	}
	var e unitytest.W
	if got := decode("Enums", e.U8(2).Align().U64(1<<33).Out()); got != "{mood:2 size:8589934592}" {
		t.Errorf("Enums: %s", got)
	}
}

// TestIL2CPPFields: which fields are saved follows their flags and
// attributes as il2cpp keeps them, on the field's own type.
func TestIL2CPPFields(t *testing.T) {
	n, err := layout.New(il2Domain(t, domain(t))).Script(game, "Garden", "Fields")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, m := range n.Fields {
		names = append(names, m.Name)
	}
	// Left out: shared (static), max (const), fixed (read-only), temp (not
	// serialized) and secret (private).
	if got := strings.Join(names, " "); got != "kept shown" {
		t.Errorf("saved %q, want the private SerializeField one and the public one", got)
	}
	src := il2Domain(t, domain(t))
	ty, ok := src.Lookup(game, "Garden", "Fields")
	if !ok {
		t.Fatal("Fields not found")
	}
	want := map[string]layout.Field{
		"shared": {Public: true, Static: true},
		"max":    {Public: true, Static: true, Const: true},
		"fixed":  {Public: true, ReadOnly: true},
		"temp":   {Public: true, NotSerialized: true},
		"secret": {},
		"kept":   {SerializeField: true},
		"shown":  {Public: true},
	}
	for _, f := range ty.Fields() {
		w := want[f.Name]
		w.Name, w.Type = f.Name, f.Type
		if f != w {
			t.Errorf("%s: %+v, want %+v", f.Name, f, w)
		}
		if f.Type.Kind != layout.ExprPrim || f.Type.Prim != layout.Int32 {
			t.Errorf("%s: type %s", f.Name, f.Type)
		}
	}
}

// il2Garden is a made-up IL2CPP build's model: a corlib, a core module
// that UnityEngine.dll forwards to, a game assembly, and two images
// that share a namespace and a class name.
type il2Garden struct {
	b                               *it.Build
	object, str, behaviour, sf, pot *it.Type
}

func newIL2Garden() *il2Garden {
	g := &il2Garden{}
	g.object = &it.Type{Namespace: "System", Name: "Object", Flags: 0x2001, Elem: it.ElemObject}
	g.str = &it.Type{Namespace: "System", Name: "String", Elem: it.ElemString, Parent: it.Class(g.object)}
	value := &it.Type{Namespace: "System", Name: "ValueType", Parent: it.Class(g.object)}
	corlib := &it.Module{Name: "mscorlib.dll", Types: []*it.Type{g.object, g.str, value}}

	uobj := &it.Type{Namespace: "UnityEngine", Name: "Object", Parent: it.Class(g.object)}
	comp := &it.Type{Namespace: "UnityEngine", Name: "Component", Parent: it.Class(uobj)}
	behav := &it.Type{Namespace: "UnityEngine", Name: "Behaviour", Parent: it.Class(comp)}
	g.behaviour = &it.Type{Namespace: "UnityEngine", Name: "MonoBehaviour", Parent: it.Class(behav)}
	g.sf = &it.Type{Namespace: "UnityEngine", Name: "SerializeField", Parent: it.Class(g.object)}
	// A saved struct of the core module's, which game code names through
	// UnityEngine.dll.
	g.pot = &it.Type{Namespace: "UnityEngine", Name: "Pot", Flags: 0x2101, ValueType: true, Parent: it.Class(value),
		Fields: []*it.Member{{Name: "size", Type: it.Prim(it.ElemI4), Attrs: 6}}}
	core := &it.Module{Name: "UnityEngine.CoreModule.dll", Types: []*it.Type{uobj, comp, behav, g.behaviour, g.sf, g.pot}}
	fwd := &it.Module{Name: "UnityEngine.dll", Exports: []*it.Type{g.behaviour, g.sf, g.pot}}

	sheet := func(field string, elem byte) *it.Type {
		return &it.Type{Namespace: "Alice.Words", Name: "Sheet", Parent: it.Class(g.behaviour),
			Fields: []*it.Member{
				{Name: field, Type: it.Prim(elem), Attrs: 1, Has: []*it.Type{g.sf}},
				{Name: "pot", Type: it.Struct(g.pot), Attrs: 6},
			}}
	}
	// Words.dll is first, so a lookup by name alone would find its Sheet.
	words := &it.Module{Name: "Words.dll", Types: []*it.Type{
		sheet("alice", it.ElemString),
		{Namespace: "Alice.Words", Name: "Book", Flags: 0x2001, Parent: it.Class(g.object),
			Fields: []*it.Member{{Name: "title", Type: it.Prim(it.ElemString), Attrs: 6}}},
	}}
	game := &it.Module{Name: "Assembly-CSharp.dll", Types: []*it.Type{sheet("bob", it.ElemI4)}}
	g.b = &it.Build{Modules: []*it.Module{corlib, core, fwd, words, game}}
	return g
}

// TestIL2CPPImages: a class is found in the image a script names, even
// when another image has a class of the same name, and through the
// types an image forwards.
func TestIL2CPPImages(t *testing.T) {
	g := newIL2Garden()
	bin, meta := g.b.Bytes()
	src := layout.IL2CPP(open(t, bin, meta))
	l := layout.New(src)
	for _, c := range []struct{ asm, want string }{
		{"Words.dll", "{alice:5/0/ pot:8/0/UnityEngine.Pot{size:2/7/}}"},
		{"Assembly-CSharp.dll", "{bob:2/7/ pot:8/0/UnityEngine.Pot{size:2/7/}}"},
	} {
		n, err := l.Script(c.asm, "Alice.Words", "Sheet")
		if err != nil {
			t.Fatalf("%s: %v", c.asm, err)
		}
		if got := describe(n); got != "8/0/Alice.Words.Sheet"+c.want {
			t.Errorf("%s: %s", c.asm, got)
		}
	}
	// Book is only in Words.dll, and nothing falls back to it.
	if _, err := l.Script("Assembly-CSharp", "Alice.Words", "Book"); !errors.Is(err, layout.ErrFormat) {
		t.Errorf("Book in the game's image: %v", err)
	}
	// A forwarded struct, by the image that forwards it.
	pot, err := l.Script("UnityEngine.dll", "UnityEngine", "Pot")
	if err != nil || describe(pot) != "8/0/UnityEngine.Pot{size:2/7/}" {
		t.Errorf("forwarded Pot: %s, %v", describe(pot), err)
	}
	ty, ok := src.Lookup("UnityEngine", "UnityEngine", "MonoBehaviour")
	if !ok {
		t.Fatal("forwarded MonoBehaviour not found")
	}
	if ns, name := ty.Name(); ns != "UnityEngine" || name != "MonoBehaviour" {
		t.Errorf("forwarded MonoBehaviour is %s.%s", ns, name)
	}
	// The field's type names the image that defines it.
	sheet, _ := src.Lookup("Assembly-CSharp", "Alice.Words", "Sheet")
	if e := sheet.Fields()[1].Type; e.Kind != layout.ExprNamed || e.Asm != "UnityEngine.CoreModule" || !e.Is("UnityEngine", "Pot") {
		t.Errorf("pot's type %+v", e)
	}
}

// TestIL2CPPOwnImages: classes of their own image, beside the game's, as
// a plugin's are; the CLR and IL2CPP layouts agree for both, the
// image named deciding.
func TestIL2CPPOwnImages(t *testing.T) {
	sheet := func(asm string, fs ...*clrtest.Field) []byte {
		ty := &clrtest.Type{Namespace: "Alice.Words", Name: "Sheet", Base: base(clrtest.Class(ue("MonoBehaviour"))), Fields: fs}
		a := clrtest.Asm{Name: asm, Types: []*clrtest.Type{ty}}
		return a.Bytes()
	}
	var d clr.Domain
	for _, b := range [][]byte{corlibAsm(), coreAsm(),
		sheet("Words", &clrtest.Field{Name: "alice", Flags: public, Type: clrtest.String}),
		sheet(game, &clrtest.Field{Name: "bob", Flags: private, Type: clrtest.I4, Attrs: []clrtest.Ref{serialize}})} {
		a, err := clr.Read(b)
		if err != nil {
			t.Fatal(err)
		}
		if err := d.Add(a); err != nil {
			t.Fatal(err)
		}
	}
	mono, il2 := layout.New(layout.CLR(&d)), layout.New(il2Domain(t, &d))
	for asm, want := range map[string]string{"Words": "alice", game: "bob"} {
		w, err := mono.Script(asm+".dll", "Alice.Words", "Sheet")
		if err != nil {
			t.Fatal(err)
		}
		g, err := il2.Script(asm+".dll", "Alice.Words", "Sheet")
		if err != nil {
			t.Fatal(err)
		}
		if len(g.Fields) != 1 || g.Fields[0].Name != want || !reflect.DeepEqual(g, w) {
			t.Errorf("%s: %s, want %s", asm, describe(g), describe(w))
		}
	}
}

// TestIL2CPPBroken: a class the files describe wrongly is not found.
func TestIL2CPPBroken(t *testing.T) {
	g := newIL2Garden()
	// The game's Sheet says it is nested in itself, so its name can't be
	// read.
	game := g.b.Modules[len(g.b.Modules)-1]
	game.Types[0].Outer = game.Types[0]
	bin, meta := g.b.Bytes()
	src := layout.IL2CPP(open(t, bin, meta))
	if _, ok := src.Lookup("Assembly-CSharp", "Alice.Words", "Sheet"); ok {
		t.Error("a class nested in itself found")
	}
	if _, err := layout.New(src).Script("Words", "Alice.Words", "Sheet"); err != nil {
		t.Errorf("the other image's: %v", err)
	}
}

// TestIL2CPPTypes: each class has the same name, flags and enum type
// through IL2CPP as through the assemblies.
func TestIL2CPPTypes(t *testing.T) {
	d := domain(t)
	mono, il2 := layout.CLR(d), il2Domain(t, d)
	n := 0
	for _, a := range d.Assemblies() {
		for _, ty := range a.Types {
			ns, name := ty.Full()
			w, ok1 := mono.Lookup(a.Name, ns, name)
			g, ok2 := il2.Lookup(a.Name, ns, name)
			if !ok1 || !ok2 {
				t.Errorf("%s: found %v, through IL2CPP %v", ty, ok1, ok2)
				continue
			}
			type flags struct {
				ns, name                   string
				ser, abstract, iface, enum bool
				prim                       layout.Prim
			}
			get := func(t layout.Type) flags {
				f := flags{ser: t.Serializable(), abstract: t.Abstract(), iface: t.Interface()}
				f.ns, f.name = t.Name()
				f.prim, f.enum = t.Enum()
				return f
			}
			if gf, wf := get(g), get(w); gf != wf {
				t.Errorf("%s: %+v, want %+v", ty, gf, wf)
			}
			if wf := get(w); wf.iface || wf.enum {
				n++
			}
		}
	}
	if n < 3 {
		t.Errorf("%d interfaces and enums", n)
	}
}
