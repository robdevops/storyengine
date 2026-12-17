package clr_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/clr/clrtest"
)

const (
	core   = "Engine.Core"
	facade = "Engine"
	corlib = "mscorlib"
)

var (
	sysObject   = &clrtest.Ext{Asm: corlib, Namespace: "System", Name: "Object"}
	sysEnum     = &clrtest.Ext{Asm: corlib, Namespace: "System", Name: "Enum"}
	sysAttr     = &clrtest.Ext{Asm: corlib, Namespace: "System", Name: "Attribute"}
	sysList     = &clrtest.Ext{Asm: corlib, Namespace: "System.Collections.Generic", Name: "List`1"}
	coreBehav   = &clrtest.Ext{Asm: core, Namespace: "Engine", Name: "Behaviour"}
	coreSerial  = &clrtest.Ext{Asm: core, Namespace: "Engine", Name: "SerializeField"}
	coreLog     = &clrtest.Ext{Asm: core, Namespace: "Engine", Name: "Debug"}
	facadeBehav = &clrtest.Ext{Asm: facade, Namespace: "Engine", Name: "Behaviour"}
)

// engine is the engine's core assembly: a base class for scripts, an
// attribute and a logger.
func engine() []byte {
	obj := &clrtest.Type{Namespace: "Engine", Name: "Object", Base: clrtest.Ptr(clrtest.Class(sysObject))}
	behav := &clrtest.Type{Namespace: "Engine", Name: "Behaviour", Base: clrtest.Ptr(clrtest.Class(obj))}
	attr := &clrtest.Type{Namespace: "Engine", Name: "SerializeField", Flags: clr.TypeSealed, Base: clrtest.Ptr(clrtest.Class(sysAttr))}
	log := &clrtest.Type{Namespace: "Engine", Name: "Debug", Base: clrtest.Ptr(clrtest.Class(sysObject)),
		Methods: []*clrtest.Method{{Name: "Log", Flags: clr.MethodStatic, Ret: clrtest.Void, Args: []clrtest.T{clrtest.Object}, Params: []string{"message"}, Code: []clrtest.Ins{clrtest.Ret}}}}
	a := clrtest.Asm{Name: core, Types: []*clrtest.Type{obj, behav, attr, log}}
	return a.Bytes()
}

// facadeAsm forwards the engine's types to its core assembly.
func facadeAsm() []byte {
	a := clrtest.Asm{Name: facade, Forwards: []*clrtest.Ext{{Asm: core, Namespace: "Engine", Name: "Behaviour"}}}
	return a.Bytes()
}

// garden is a game's scripts: lines that Alice says, a gate of Bob's
// with a generic base, a nested type, an enum and an attribute of its
// own.
func garden() []byte {
	keeper := &clrtest.Type{Namespace: "Garden", Name: "Keeper", Flags: clr.TypeSealed, Base: clrtest.Ptr(clrtest.Class(sysAttr))}
	mood := &clrtest.Type{Namespace: "Garden", Name: "Mood", Flags: clr.TypeSealed, Base: clrtest.Ptr(clrtest.Class(sysEnum)),
		Fields: []*clrtest.Field{{Name: "value__", Flags: 0x606, Type: clrtest.I4}}}
	line := &clrtest.Type{Namespace: "Garden", Name: "Line", Flags: clr.TypeAbstract | 1, Base: clrtest.Ptr(clrtest.Class(coreBehav))}
	line.Fields = []*clrtest.Field{
		{Name: "text", Flags: clr.FieldPublic, Type: clrtest.String},
		{Name: "count", Flags: 1, Type: clrtest.I4, Attrs: []clrtest.Ref{coreSerial}},
		{Name: "hidden", Flags: 1, Type: clrtest.I4},
		{Name: "shared", Flags: clr.FieldPublic | clr.FieldStatic, Type: clrtest.I4},
		{Name: "skip", Flags: clr.FieldPublic | clr.FieldNotSerialized, Type: clrtest.R4},
		{Name: "mood", Flags: clr.FieldPublic, Type: clrtest.ValueType(mood), Attrs: []clrtest.Ref{keeper}},
		{Name: "counts", Flags: clr.FieldPublic, Type: clrtest.Generic(sysList, clrtest.I4)},
		{Name: "names", Flags: clr.FieldPublic, Type: clrtest.Array(clrtest.String)},
	}
	line.Methods = []*clrtest.Method{{Name: "Say", Ret: clrtest.Void, Args: []clrtest.T{clrtest.String}, Params: []string{"what"}, Code: []clrtest.Ins{clrtest.Ret}}}
	alice := &clrtest.Type{Namespace: "Garden", Name: "AliceSays", Flags: 1, Base: clrtest.Ptr(clrtest.Class(line))}
	alice.Methods = []*clrtest.Method{
		{Name: "Greet", Ret: clrtest.Void, Code: []clrtest.Ins{
			clrtest.Op(0x02), // ldarg.0
			clrtest.Ldstr("Hello, Bob ☕"),
			clrtest.Call(clrtest.Class(line), "Say", false, clrtest.Void, clrtest.String),
			clrtest.Ldstr("at the gate"),
			clrtest.Call(clrtest.Class(coreLog), "Log", true, clrtest.Void, clrtest.Object),
			clrtest.Ret,
		}},
		{Name: "Count", Fat: true, Ret: clrtest.I4, Code: []clrtest.Ins{
			clrtest.Op(0x02),
			clrtest.Ldfld(clrtest.Class(line), "count", clrtest.I4),
			clrtest.LdcI4(1),
			clrtest.Op(0x58), // add
			clrtest.LdcI4(40),
			clrtest.LdcI4(100000),
			clrtest.LdcI4(-1),
			clrtest.Switch(0, 2, -3),
			clrtest.Op(0xfe01), // ceq
			clrtest.Op(0x2b, 0xfe),
			clrtest.Ret,
		}},
		{Name: "Abstract", Flags: clr.MethodAbstract | clr.MethodVirtual, Ret: clrtest.Void},
	}
	holder := &clrtest.Type{Namespace: "Garden", Name: "Holder`1", Flags: clr.TypeAbstract | 1, Base: clrtest.Ptr(clrtest.Class(coreBehav)),
		Generics: []string{"T"}, Fields: []*clrtest.Field{{Name: "item", Flags: clr.FieldPublic, Type: clrtest.Var(0)}}}
	gate := &clrtest.Type{Namespace: "Garden", Name: "BobGate", Flags: 1, Base: clrtest.Ptr(clrtest.Generic(holder, clrtest.String))}
	latch := &clrtest.Type{Name: "Latch", Flags: 2 | clr.TypeSerializable, Outer: gate, Base: clrtest.Ptr(clrtest.Class(sysObject)),
		Fields: []*clrtest.Field{{Name: "open", Flags: clr.FieldPublic, Type: clrtest.Bool}}}
	gate.Fields = []*clrtest.Field{{Name: "latch", Flags: clr.FieldPublic, Type: clrtest.Class(latch)}}
	a := clrtest.Asm{Name: "Garden", Types: []*clrtest.Type{keeper, mood, line, alice, holder, gate, latch}}
	return a.Bytes()
}

// orchard is a second game assembly with a nested type of the same name
// as garden's, and a field of garden's nested type.
func orchard() []byte {
	gate := &clrtest.Ext{Asm: "Garden", Namespace: "Garden", Name: "BobGate"}
	glatch := &clrtest.Ext{Asm: "Garden", Name: "Latch", Outer: gate}
	shed := &clrtest.Type{Namespace: "Orchard", Name: "Shed", Flags: 1, Base: clrtest.Ptr(clrtest.Class(facadeBehav)),
		Fields: []*clrtest.Field{{Name: "theirs", Flags: clr.FieldPublic, Type: clrtest.Class(glatch)}}}
	latch := &clrtest.Type{Name: "Latch", Flags: 2, Outer: shed, Base: clrtest.Ptr(clrtest.Class(sysObject))}
	shed.Fields = append(shed.Fields, &clrtest.Field{Name: "ours", Flags: clr.FieldPublic, Type: clrtest.Class(latch)})
	a := clrtest.Asm{Name: "Orchard", Types: []*clrtest.Type{shed, latch}, Plus: true, WideHeaps: true}
	return a.Bytes()
}

func read(t *testing.T, b []byte) *clr.Assembly {
	t.Helper()
	a, err := clr.Read(b)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func domain(t *testing.T, bs ...[]byte) *clr.Domain {
	t.Helper()
	var d clr.Domain
	for _, b := range bs {
		if err := d.Add(read(t, b)); err != nil {
			t.Fatal(err)
		}
	}
	return &d
}

func lookup(t *testing.T, d *clr.Domain, asm, ns, name string) *clr.Type {
	t.Helper()
	ty, ok := d.Lookup(asm, ns, name)
	if !ok {
		t.Fatalf("no %s.%s in %q", ns, name, asm)
	}
	return ty
}

// TestTypes: names, flags, field signatures and methods' parameters.
func TestTypes(t *testing.T) {
	a := read(t, garden())
	if a.Name != "Garden" || !slices.Contains(a.Refs, core) || !slices.Contains(a.Refs, corlib) {
		t.Errorf("name %q refs %q", a.Name, a.Refs)
	}
	line, ok := a.Lookup("Garden", "Line")
	if !ok || !line.Abstract() || line.Interface() || line.Serializable() {
		t.Fatalf("line %v %v", line, ok)
	}
	if line.Extends.String() != "Engine.Behaviour" || line.Extends.Type.Assembly != core {
		t.Errorf("line extends %v", line.Extends)
	}
	var got []string
	for _, f := range line.Fields {
		got = append(got, f.Name+":"+f.Sig.String())
	}
	want := []string{"text:string", "count:int", "hidden:int", "shared:int", "skip:float", "mood:Garden.Mood",
		"counts:System.Collections.Generic.List`1<int>", "names:string[]"}
	if !slices.Equal(got, want) {
		t.Errorf("fields\n%q\nwant\n%q", got, want)
	}
	f := line.Field("text")
	if !f.Public() || f.Static() || line.Field("hidden").Public() || !line.Field("shared").Static() ||
		line.Field("skip").Flags&clr.FieldNotSerialized == 0 {
		t.Errorf("field flags")
	}
	if s := line.Field("mood").Sig; s.Elem != clr.ElemValueType || s.Prim() {
		t.Errorf("mood %v", s)
	}
	if s := line.Field("counts").Sig; s.Elem != clr.ElemGenericInst || s.Value || len(s.Args) != 1 || s.Args[0].Elem != clr.ElemI4 {
		t.Errorf("counts %+v", s)
	}
	say := line.Method("Say")
	if say == nil || !slices.Equal(say.Params, []string{"what"}) || !say.Sig.HasThis || len(say.Sig.Params) != 1 ||
		say.Sig.Params[0].Elem != clr.ElemString || say.Sig.Ret.Elem != clr.ElemVoid || say.String() != "Garden.Line::Say" {
		t.Errorf("say %+v", say)
	}
	mood, _ := a.Lookup("Garden", "Mood")
	if mood.Extends.Type.String() != "System.Enum" || mood.Field("value__").Sig.Elem != clr.ElemI4 {
		t.Errorf("mood")
	}
	if _, ok := a.Lookup("Garden", "Latch"); ok {
		t.Errorf("nested type found by its own name")
	}
	if _, ok := a.Lookup("", "<Module>"); !ok {
		t.Errorf("no <Module>")
	}
}

// TestFieldAttrs: attributes of a type of another assembly, through a
// MemberRef, and of the same assembly, through its constructor's
// MethodDef.
func TestFieldAttrs(t *testing.T) {
	d := domain(t, garden())
	line := lookup(t, d, "Garden", "Garden", "Line")
	if c := line.Field("count"); !c.Has("Engine", "SerializeField") || len(c.Attrs) != 1 {
		t.Errorf("count attrs %+v", c.Attrs)
	}
	if line.Field("hidden").Has("Engine", "SerializeField") || line.Field("text").Attrs != nil {
		t.Errorf("attrs where there are none")
	}
	m := line.Field("mood")
	if !m.Has("Garden", "Keeper") || !bytes.Equal(m.Attrs[0].Value, []byte{1, 0, 0, 0}) {
		t.Errorf("mood attrs %+v", m.Attrs)
	}
	if k, ok := d.Resolve(m.Attrs[0].Type); !ok || k != lookup(t, d, "", "Garden", "Keeper") {
		t.Errorf("keeper resolves to %v", k)
	}
}

// TestGenericBase: a base type that is a generic type's instance, and the
// base chain followed across assemblies and a forwarding one.
func TestGenericBase(t *testing.T) {
	d := domain(t, garden(), orchard(), facadeAsm(), engine())
	gate := lookup(t, d, "Garden", "Garden", "BobGate")
	if gate.Extends.Elem != clr.ElemGenericInst || gate.Extends.String() != "Garden.Holder`1<string>" {
		t.Fatalf("gate extends %v", gate.Extends)
	}
	base, args, ok := d.Base(gate)
	if !ok || !base.Is("Garden", "Holder`1") || !slices.Equal(base.Generics, []string{"T"}) || len(args) != 1 {
		t.Fatalf("base %v %v %v", base, args, ok)
	}
	item := base.Field("item").Sig
	if item.Elem != clr.ElemVar || clr.Subst(item, args).Elem != clr.ElemString {
		t.Errorf("item %v", item)
	}
	if l := clr.Subst(clrSig(clr.ElemSZArray, item), args); l.String() != "string[]" {
		t.Errorf("subst array %v", l)
	}
	for _, ty := range []*clr.Type{gate, lookup(t, d, "Garden", "Garden", "AliceSays"), lookup(t, d, "Orchard", "Orchard", "Shed")} {
		if !d.Derives(ty, "Engine", "Object") || !d.Derives(ty, "System", "Object") || !d.Derives(ty, "Engine", "Behaviour") {
			t.Errorf("%v doesn't derive from the engine's object", ty)
		}
		if d.Derives(ty, "Garden", "Keeper") {
			t.Errorf("%v derives from keeper", ty)
		}
	}
	shed := lookup(t, d, "Orchard", "Orchard", "Shed")
	b, _, ok := d.Base(shed)
	if !ok || b.Assembly.Name != core {
		t.Errorf("shed's base, through the facade: %v %v", b, ok)
	}
	// Without the engine loaded, its name still tells.
	d2 := domain(t, garden())
	if !d2.Derives(lookup(t, d2, "", "Garden", "AliceSays"), "Engine", "Behaviour") {
		t.Errorf("unloaded base not seen")
	}
	if _, _, ok := d2.Base(lookup(t, d2, "", "Garden", "Line")); ok {
		t.Errorf("unloaded base resolved")
	}
}

func clrSig(e clr.Elem, of *clr.Sig) *clr.Sig { return &clr.Sig{Elem: e, Of: of} }

// TestNested: nested types of the same name in two assemblies, and a
// reference to one of them from the other.
func TestNested(t *testing.T) {
	d := domain(t, garden(), orchard())
	gate := lookup(t, d, "Garden", "Garden", "BobGate")
	gl := lookup(t, d, "Garden", "Garden", "BobGate/Latch")
	ol := lookup(t, d, "Orchard", "Orchard", "Shed/Latch")
	if gl == ol || gl.Outer != gate || !slices.Contains(gate.Nested, gl) || !gl.Serializable() || gl.String() != "Garden.BobGate/Latch" {
		t.Fatalf("latches %v %v", gl, ol)
	}
	if x, ok := d.Lookup("", "Garden", "BobGate/Latch"); !ok || x != gl {
		t.Errorf("any-assembly lookup %v", x)
	}
	shed := lookup(t, d, "Orchard", "Orchard", "Shed")
	theirs, ours := shed.Field("theirs").Sig, shed.Field("ours").Sig
	if r, ok := d.Resolve(theirs.Type); !ok || r != gl || theirs.Type.Assembly != "Garden" {
		t.Errorf("theirs %v resolves to %v", theirs, r)
	}
	if r, ok := d.Resolve(ours.Type); !ok || r != ol {
		t.Errorf("ours %v resolves to %v", ours, r)
	}
	if r, _ := d.Resolve(gate.Field("latch").Sig.Type); r != gl {
		t.Errorf("gate's latch %v", r)
	}
}

// TestIL: tiny and fat bodies, strings, calls to methods of the same
// assembly and of another, field loads, numbers and a switch.
func TestIL(t *testing.T) {
	a := read(t, garden())
	alice, _ := a.Lookup("Garden", "AliceSays")
	ins, err := alice.Method("Greet").Instructions()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, in := range ins {
		s := in.Op.String()
		switch in.Op {
		case clr.OpLdstr:
			v, ok := a.UserString(in.Token())
			if !ok {
				t.Errorf("ldstr %x", in.Token())
			}
			s += " " + v
		case clr.OpCall:
			m, ok := a.Member(in.Token())
			if !ok {
				t.Fatalf("call %x", in.Token())
			}
			s += " " + m.Owner.String() + "::" + m.Name
			if _, def := m.Def.(*clr.Method); def != (in.Token()>>24 == 6) {
				t.Errorf("def %v", m.Def)
			}
		}
		got = append(got, s)
	}
	want := []string{"ldarg.0", "ldstr Hello, Bob ☕", "call Garden.Line::Say", "ldstr at the gate", "call Engine.Debug::Log", "ret"}
	if !slices.Equal(got, want) {
		t.Errorf("greet\n%q\nwant\n%q", got, want)
	}
	if m, _ := a.Member(ins[4].Token()); !m.Is("Engine", "Debug", "Log") || m.Method.HasThis || m.Method.Params[0].Elem != clr.ElemObject {
		t.Errorf("log %+v", m)
	}
	count := alice.Method("Count")
	body, err := count.Body()
	if err != nil {
		t.Fatal(err)
	}
	ins, err = clr.Decode(body)
	if err != nil {
		t.Fatal(err)
	}
	var nums []int32
	for _, in := range ins {
		if n, ok := in.Int(); ok {
			nums = append(nums, n)
		}
	}
	if !slices.Equal(nums, []int32{1, 40, 100000, -1}) {
		t.Errorf("numbers %v", nums)
	}
	if m, ok := a.Member(ins[1].Token()); ins[1].Op != clr.OpLdfld || !ok || !m.Is("Garden", "Line", "count") || m.Field.Elem != clr.ElemI4 {
		t.Errorf("ldfld %v %+v", ins[1], m)
	}
	sw := ins[7]
	end := sw.Offset + 1 + 4 + 12
	if sw.Op != clr.OpSwitch || !slices.Equal(sw.Targets, []int{end, end + 2, end - 3}) {
		t.Errorf("switch %+v", sw)
	}
	if ins[8].Op != clr.OpCeq || ins[9].Op != clr.OpBrS || ins[9].Arg != int64(ins[9].Offset) || ins[10].Op != clr.OpRet {
		t.Errorf("tail %+v", ins[8:])
	}
	if b, err := alice.Method("Abstract").Body(); b != nil || err != nil {
		t.Errorf("abstract body %v %v", b, err)
	}
	for _, bad := range [][]byte{{0x24}, {0xfe}, {0x20, 1, 2}, {0x45, 0xff, 0xff, 0xff, 0xff}, {0xfe, 0x08}} {
		if _, err := clr.Decode(bad); !errors.Is(err, clr.ErrFormat) {
			t.Errorf("% x: %v", bad, err)
		}
	}
	if _, err := clr.Decode(make([]byte, clr.MaxCode+1)); err == nil {
		t.Errorf("code over the limit")
	}
}

// TestWide: PE32+, 4-byte heap indexes, and coded indexes made wide by
// many rows.
func TestWide(t *testing.T) {
	ty := &clrtest.Type{Namespace: "Garden", Name: "Many", Flags: 1, Base: clrtest.Ptr(clrtest.Class(sysObject))}
	for i := range 2100 {
		ty.Fields = append(ty.Fields, &clrtest.Field{Name: "f" + strconv.Itoa(i), Flags: clr.FieldPublic, Type: clrtest.I4})
	}
	ty.Fields[2099].Attrs = []clrtest.Ref{coreSerial}
	a := clrtest.Asm{Name: "Garden", Types: []*clrtest.Type{ty}, Plus: true, WideHeaps: true}
	x := read(t, a.Bytes())
	m, _ := x.Lookup("Garden", "Many")
	if len(m.Fields) != 2100 || !m.Fields[2099].Has("Engine", "SerializeField") || m.Fields[2098].Attrs != nil {
		t.Errorf("%d fields", len(m.Fields))
	}
	read(t, orchard())
}

// TestBounded: methods that share one long body decode it once, and
// fields that share a long name read it once.
func TestBounded(t *testing.T) {
	long := strings.Repeat("Bob", 20000)
	code := []clrtest.Ins{}
	for range 1000 {
		code = append(code, clrtest.Ldstr(long), clrtest.Op(0x26))
	}
	first := &clrtest.Method{Name: long, Ret: clrtest.Void, Code: append(code, clrtest.Ret)}
	ty := &clrtest.Type{Namespace: "Garden", Name: "Gate", Flags: 1, Methods: []*clrtest.Method{first}}
	for range 1000 {
		ty.Methods = append(ty.Methods, &clrtest.Method{Name: long, Ret: clrtest.Void, Shares: first})
		ty.Fields = append(ty.Fields, &clrtest.Field{Name: long, Type: clrtest.I4})
	}
	a := clrtest.Asm{Name: "Garden", Types: []*clrtest.Type{ty}}
	x := read(t, a.Bytes())
	g, _ := x.Lookup("Garden", "Gate")
	var d clr.Domain
	d.Add(x)
	start := time.Now()
	if n := walk(x, &d); n != 1001*2001 {
		t.Errorf("%d instructions", n)
	}
	a1, _ := g.Methods[0].Instructions()
	a2, _ := g.Methods[1000].Instructions()
	if &a1[0] != &a2[0] || g.Fields[999].Name != long {
		t.Errorf("not shared")
	}
	if el := time.Since(start); el > 20*time.Second {
		t.Errorf("took %v", el)
	}
}

// TestReject: files that aren't .NET assemblies, or are damaged.
func TestReject(t *testing.T) {
	good := garden()
	if _, err := clr.Read(good[:len(good)/2]); !errors.Is(err, clr.ErrFormat) {
		t.Errorf("half: %v", err)
	}
	native := slices.Clone(good)
	o := 0x80 + 24 + 96 + 14*8
	binary.LittleEndian.PutUint32(native[o:], 0)
	if _, err := clr.Read(native); !errors.Is(err, clr.ErrNotManaged) {
		t.Errorf("native: %v", err)
	}
	for _, b := range [][]byte{nil, []byte("MZ"), bytes.Repeat([]byte{0}, 512), append([]byte("MZ"), make([]byte, 600)...)} {
		if _, err := clr.Read(b); !errors.Is(err, clr.ErrFormat) {
			t.Errorf("% x…: %v", b[:min(len(b), 4)], err)
		}
	}
	big := make([]byte, clr.MaxAssembly+1)
	copy(big, good)
	if _, err := clr.Read(big); !errors.Is(err, clr.ErrFormat) {
		t.Errorf("too big: %v", err)
	}
	// A table this package can't size.
	i := bytes.Index(good, []byte("#~\x00\x00"))
	off := binary.LittleEndian.Uint32(good[i-8:])
	md := bytes.Index(good, []byte("BSJB"))
	bad := slices.Clone(good)
	bad[md+int(off)+15] |= 0x80 // valid bit 63
	if _, err := clr.Read(bad); !errors.Is(err, clr.ErrFormat) {
		t.Errorf("unknown table: %v", err)
	}
	var d clr.Domain
	for i := range clr.MaxAssemblies + 1 {
		a := clrtest.Asm{Name: "A" + strconv.Itoa(i)}
		err := d.Add(read(t, a.Bytes()))
		if (err != nil) != (i == clr.MaxAssemblies) {
			t.Errorf("assembly %d: %v", i, err)
		}
	}
	if err := d.Add(read(t, (&clrtest.Asm{Name: "a0"}).Bytes())); err != nil || len(d.Assemblies()) != clr.MaxAssemblies {
		t.Errorf("a duplicate: %v", err)
	}
}

// walk reads everything an assembly gives, as a game's reader would.
func walk(a *clr.Assembly, d *clr.Domain) int {
	n := 0
	for _, ty := range a.Types {
		_ = ty.String()
		d.Base(ty)
		d.Derives(ty, "Engine", "Object")
		for _, f := range ty.Fields {
			_ = f.Sig.String()
			d.Resolve(f.Sig.Named())
			for _, at := range f.Attrs {
				d.Resolve(at.Type)
			}
		}
		for _, m := range ty.Methods {
			ins, err := m.Instructions()
			if err != nil {
				continue
			}
			for _, in := range ins {
				n++
				a.UserString(in.Token())
				if mb, ok := a.Member(in.Token()); ok {
					_ = mb.Owner.String()
				}
				a.TypeOf(in.Token())
			}
		}
	}
	return n
}

func FuzzDLL(f *testing.F) {
	f.Add(garden())
	f.Add(orchard())
	f.Add(facadeAsm())
	f.Fuzz(func(t *testing.T, b []byte) {
		a, err := clr.Read(b)
		if err != nil {
			return
		}
		var d clr.Domain
		d.Add(a)
		if n := walk(a, &d); n > len(b) {
			t.Errorf("%d instructions from %d bytes", n, len(b))
		}
	})
}

// TestFuzzSeeds: every byte of each sample changed in turn reads, or
// fails, without a panic.
func TestFuzzSeeds(t *testing.T) {
	b := garden()
	for i := 0x80; i < len(b); i += 3 {
		c := slices.Clone(b)
		c[i] ^= 0xa5
		if a, err := clr.Read(c); err == nil {
			var d clr.Domain
			d.Add(a)
			walk(a, &d)
		}
	}
}
