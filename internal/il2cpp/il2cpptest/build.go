package il2cpptest

import (
	"encoding/binary"
	"fmt"
	"maps"
	"slices"
)

// Element tags of an Il2CppType, for Ref.Elem and Type.Elem.
const (
	ElemVoid        = 0x01
	ElemBool        = 0x02
	ElemChar        = 0x03
	ElemI1          = 0x04
	ElemU1          = 0x05
	ElemI2          = 0x06
	ElemU2          = 0x07
	ElemI4          = 0x08
	ElemU4          = 0x09
	ElemI8          = 0x0a
	ElemU8          = 0x0b
	ElemR4          = 0x0c
	ElemR8          = 0x0d
	ElemString      = 0x0e
	ElemPtr         = 0x0f
	ElemValueType   = 0x11
	ElemClass       = 0x12
	ElemVar         = 0x13
	ElemGenericInst = 0x15
	ElemI           = 0x18
	ElemObject      = 0x1c
	ElemSZArray     = 0x1d
	ElemMVar        = 0x1e
)

// Build is a made-up IL2CPP build: modules of types, written as a matching
// libil2cpp.so and global-metadata.dat. Its zero value with modules added
// is a v29 build for AArch64 whose library has a read-only and an
// executable segment, then one writable segment with the type records,
// the types table and the MetadataRegistration.
type Build struct {
	Version int // the metadata's, 29 if 0, or 24 or 31
	Modules []*Module

	// Lib gives the library's options (machine, page size, RELR, a
	// dynamic segment of its own) and any segments to add before the
	// build's own. Its Relocs and Syms are kept too.
	Lib ELF
	// DataAt is the writable segment's address; 0 puts it after the
	// others, 0x3000 past a page boundary, so its shift differs.
	DataAt uint64

	// Decoys writes that many runs of words that match the search
	// pattern but aren't a registration.
	Decoys int
	// Twice writes a second, valid, registration.
	Twice bool
	// NoRegistration leaves the registration out.
	NoRegistration bool
	// BadByVal gives the first typedef's own type the wrong typedef index.
	BadByVal bool
}

// Module is an assembly's image.
type Module struct {
	Name    string // such as "Assembly-CSharp.dll"
	Types   []*Type
	Exports []*Type // types of other modules this one forwards
}

// Type is a typedef. A nested type is listed in its module like any other,
// with Outer set.
type Type struct {
	Namespace, Name string
	Flags           uint32 // TypeAttributes
	ValueType, Enum bool
	// Elem is the tag of the type's own Il2CppType when it isn't a class
	// or struct: il2cpp tags System.Int32's ElemI4, for instance.
	Elem     byte
	Parent   *Ref
	Outer    *Type
	Generics []string // type parameter names
	// Underlying is an enum's underlying type.
	Underlying *Ref
	Fields     []*Member
	Attrs      []*Type // attribute types on the type
}

// Member is a field of a type.
type Member struct {
	Name  string
	Type  *Ref
	Attrs uint16  // FieldAttributes
	Has   []*Type // attribute types on the field
}

// Ref is a type as a field, base or type argument names it. Elem says
// which of the others count: Type for ElemClass, ElemValueType and
// ElemGenericInst (the generic definition), Args for ElemGenericInst, Of
// for ElemSZArray, and Var for ElemVar, a type parameter's position among
// those of the type the Ref appears in. A Ref can contain itself.
type Ref struct {
	Elem byte
	Type *Type
	Args []*Ref
	Of   *Ref
	Var  int
}

// Class is a Ref to a class.
func Class(t *Type) *Ref { return &Ref{Elem: ElemClass, Type: t} }

// Struct is a Ref to a value type.
func Struct(t *Type) *Ref { return &Ref{Elem: ElemValueType, Type: t} }

// Prim is a Ref to a primitive or other built-in type, by tag.
func Prim(elem byte) *Ref { return &Ref{Elem: elem} }

// Array is a Ref to a one-dimensional array of of.
func Array(of *Ref) *Ref { return &Ref{Elem: ElemSZArray, Of: of} }

// Generic is a Ref to generic type def given args.
func Generic(def *Type, args ...*Ref) *Ref {
	return &Ref{Elem: ElemGenericInst, Type: def, Args: args}
}

// Var is a Ref to type parameter n of the type it appears in.
func Var(n int) *Ref { return &Ref{Elem: ElemVar, Var: n} }

// Index is the typedef index each type gets: the modules' types in order.
func (b *Build) Index(t *Type) int {
	i := 0
	for _, im := range b.Modules {
		for _, u := range im.Types {
			if u == t {
				return i
			}
			i++
		}
	}
	return -1
}

// record is an Il2CppType, or one of the structs a GENERICINST points
// to, in the writable segment.
type record struct {
	at   uint64 // offset in the segment
	data []byte
	ptrs map[int]uint64 // offset in data: target offset in the segment
}

// writer lays out the writable segment.
type writer struct {
	b      *Build
	recs   []*record
	size   uint64
	types  []uint64             // the types table: record offsets
	pos    map[uint64]int32     // record offset: index in types
	leaf   map[[4]uint64]uint64 // elem, data, attrs, byref: record offset
	refs   map[refKey]uint64
	tdIdx  map[*Type]int
	params map[*Type]int // first generic parameter's index
}

type refKey struct {
	r     *Ref
	ctx   *Type
	attrs uint16
}

func (w *writer) add(n int) *record {
	r := &record{at: w.size, data: make([]byte, n), ptrs: map[int]uint64{}}
	w.recs = append(w.recs, r)
	w.size += uint64((n + 7) / 8 * 8)
	return r
}

// leafType adds an Il2CppType with no pointer in it, once.
func (w *writer) leafType(elem byte, data uint64, attrs uint16, byref bool) uint64 {
	k := [4]uint64{uint64(elem), data, uint64(attrs), 0}
	if byref {
		k[3] = 1
	}
	if at, ok := w.leaf[k]; ok {
		return at
	}
	r := w.add(16)
	binary.LittleEndian.PutUint64(r.data, data)
	bits := uint32(attrs) | uint32(elem)<<16
	if byref {
		bits |= 1 << 29
	}
	binary.LittleEndian.PutUint32(r.data[8:], bits)
	w.leaf[k] = r.at
	return r.at
}

// ref adds the Il2CppType of ref r, as it appears in type ctx, with the
// given attributes.
func (w *writer) ref(r *Ref, ctx *Type, attrs uint16) uint64 {
	k := refKey{r, ctx, attrs}
	if at, ok := w.refs[k]; ok {
		return at
	}
	switch r.Elem {
	case ElemClass, ElemValueType:
		// il2cpp names a built-in type by its own tag wherever it is
		// used, as a base too: System.Object is ElemObject, never a class.
		elem := r.Elem
		if r.Type != nil && r.Type.Elem != 0 {
			elem = r.Type.Elem
		}
		at := w.leafType(elem, uint64(w.typedef(r.Type)), attrs, false)
		w.refs[k] = at
		return at
	case ElemVar:
		p, ok := w.params[ctx]
		if !ok || r.Var >= len(ctx.Generics) {
			panic(fmt.Sprintf("il2cpptest: type parameter %d of a type with fewer", r.Var))
		}
		at := w.leafType(r.Elem, uint64(p+r.Var), attrs, false)
		w.refs[k] = at
		return at
	case ElemSZArray:
		rec := w.add(16)
		binary.LittleEndian.PutUint32(rec.data[8:], uint32(attrs)|uint32(r.Elem)<<16)
		w.refs[k] = rec.at
		rec.ptrs[0] = w.ref(r.Of, ctx, 0)
		return rec.at
	case ElemGenericInst:
		rec := w.add(16)
		binary.LittleEndian.PutUint32(rec.data[8:], uint32(attrs)|uint32(r.Elem)<<16)
		w.refs[k] = rec.at
		// Il2CppGenericClass: type, context {class_inst, method_inst},
		// cached_class.
		gc := w.add(32)
		rec.ptrs[0] = gc.at
		if w.b.Version == 24 { // the typedef's index itself
			binary.LittleEndian.PutUint64(gc.data, uint64(w.typedef(r.Type)))
		} else {
			gc.ptrs[0] = w.leafType(ElemClass, uint64(w.typedef(r.Type)), 0, false)
		}
		// Il2CppGenericInst: type_argc, type_argv.
		inst := w.add(16)
		gc.ptrs[8] = inst.at
		binary.LittleEndian.PutUint32(inst.data, uint32(len(r.Args)))
		argv := w.add(8 * max(len(r.Args), 1))
		inst.ptrs[8] = argv.at
		for i, a := range r.Args {
			argv.ptrs[8*i] = w.ref(a, ctx, 0)
		}
		return rec.at
	}
	at := w.leafType(r.Elem, 0, attrs, false)
	w.refs[k] = at
	return at
}

func (w *writer) typedef(t *Type) int {
	i, ok := w.tdIdx[t]
	if !ok {
		panic("il2cpptest: a Ref to a type in no module")
	}
	return i
}

// index puts a record in the types table and gives its index.
func (w *writer) index(at uint64) int32 {
	if i, ok := w.pos[at]; ok {
		return i
	}
	w.pos[at] = int32(len(w.types))
	w.types = append(w.types, at)
	return w.pos[at]
}

// Bytes writes the build: the library and the metadata.
func (b *Build) Bytes() (bin, meta []byte) {
	w := &writer{b: b, pos: map[uint64]int32{}, leaf: map[[4]uint64]uint64{}, refs: map[refKey]uint64{}, tdIdx: map[*Type]int{}, params: map[*Type]int{}}
	var all []*Type
	for _, im := range b.Modules {
		for _, t := range im.Types {
			w.tdIdx[t] = len(all)
			all = append(all, t)
		}
	}
	m := &Meta{Version: b.Version, Assemblies: len(b.Modules)}
	var nParams, nContainers int32
	containers := map[*Type]int32{}
	for _, t := range all {
		if len(t.Generics) == 0 {
			continue
		}
		containers[t] = nContainers
		w.params[t] = int(nParams)
		for k, g := range t.Generics {
			m.GenericParams = append(m.GenericParams, GenericParam{Owner: nContainers, Name: m.Str(g), Num: uint16(k)})
		}
		nContainers++
		nParams += int32(len(t.Generics))
	}

	// Each typedef's own type and its this-type (by reference) come first,
	// as il2cpp lays them out.
	byval := make([]int32, len(all))
	for i, t := range all {
		elem := byte(ElemClass)
		switch {
		case t.Elem != 0:
			elem = t.Elem
		case t.ValueType || t.Enum:
			elem = ElemValueType
		}
		data := uint64(i)
		if i == 0 && b.BadByVal {
			data = uint64(len(all))
		}
		byval[i] = w.index(w.leafType(elem, data, 0, false))
		w.index(w.leafType(elem, data, 0, true))
	}

	// Attribute constructors: one method for each attribute type.
	ctor := map[*Type]uint32{}
	methodOf := func(t *Type) uint32 {
		if c, ok := ctor[t]; ok {
			return c
		}
		c := uint32(len(m.Methods))
		m.Methods = append(m.Methods, Method{Name: m.Str(".ctor"), Owner: int32(w.typedef(t)), Token: 0x06000001 + c})
		ctor[t] = c
		return c
	}
	for _, t := range all {
		for _, a := range t.Attrs {
			methodOf(a)
		}
		for _, f := range t.Fields {
			for _, a := range f.Has {
				methodOf(a)
			}
		}
	}

	addAttrs := func(token uint32, types []*Type) {
		if len(types) == 0 {
			return
		}
		if b.Version == 24 {
			var is []int32
			for _, a := range types {
				is = append(is, byval[w.typedef(a)])
			}
			m.Attr24(token, is...)
			return
		}
		var cs []uint32
		for _, a := range types {
			cs = append(cs, ctor[a])
		}
		m.Attr(token, cs...)
	}
	attrCount := func() int32 { return int32(len(m.Ranges) + len(m.Infos)) }

	exported := map[*Module]int32{}
	for _, im := range b.Modules {
		exported[im] = int32(len(m.Exported))
		for _, e := range im.Exports {
			m.Exported = append(m.Exported, int32(w.typedef(e)))
		}
	}

	for _, im := range b.Modules {
		start := int32(len(m.TypeDefs))
		attrStart := attrCount()
		type attrs struct {
			token uint32
			types []*Type
		}
		var fieldRanges []attrs
		nField := uint32(0)
		for k, t := range im.Types {
			i := w.tdIdx[t]
			td := TypeDef{
				Name: m.Str(t.Name), Namespace: m.Str(t.Namespace),
				ByVal: byval[i], Declaring: -1, Parent: -1, Element: -1, GenericContainer: -1,
				Flags: t.Flags, FieldStart: int32(len(m.Fields)), FieldCount: uint16(len(t.Fields)),
				MethodStart: -1, Token: 0x02000001 + uint32(k),
			}
			if t.ValueType || t.Enum {
				td.Bits |= 1
			}
			if t.Enum {
				td.Bits |= 2
			}
			if c, ok := ctor[t]; ok {
				td.MethodStart, td.MethodCount = int32(c), 1
			}
			if t.Outer != nil {
				td.Declaring = byval[w.typedef(t.Outer)]
			}
			if t.Parent != nil {
				td.Parent = w.index(w.ref(t.Parent, t, 0))
			}
			if t.Underlying != nil {
				td.Element = w.index(w.ref(t.Underlying, t, 0))
			}
			if c, ok := containers[t]; ok {
				td.GenericContainer = c
			}
			addAttrs(td.Token, t.Attrs)
			for _, f := range t.Fields {
				nField++
				tok := 0x04000000 + nField
				m.Fields = append(m.Fields, Field{Name: m.Str(f.Name), Type: w.index(w.ref(f.Type, t, f.Attrs)), Token: tok})
				fieldRanges = append(fieldRanges, attrs{tok, f.Has})
			}
			m.TypeDefs = append(m.TypeDefs, td)
		}
		// Field tokens come after type tokens, so the ranges stay sorted.
		for _, r := range fieldRanges {
			addAttrs(r.token, r.types)
		}
		m.Images = append(m.Images, Image{
			Name: m.Str(im.Name), TypeStart: start, TypeCount: int32(len(im.Types)),
			ExportStart: exported[im], ExportCount: int32(len(im.Exports)),
			AttrStart: attrStart, AttrCount: attrCount() - attrStart,
		})
	}
	return w.library(len(all)), m.Bytes()
}

// library writes the ELF file around the writable segment.
func (w *writer) library(nTypedefs int) []byte {
	b := w.b
	e := b.Lib
	e.Segs = slices.Clone(b.Lib.Segs)
	e.Relocs = slices.Clone(b.Lib.Relocs)
	if len(e.Segs) == 0 {
		e.Seg(0, PFR, make([]byte, 0x100))
		e.Seg(0x1000, PFR|PFX, make([]byte, 0x100))
	}
	at := b.DataAt
	if at == 0 {
		for _, s := range e.Segs {
			at = max(at, s.Vaddr+max(s.Memsz, uint64(len(s.Data))))
		}
		at = (at+0xfff)/0x1000*0x1000 + 0x3000
	}

	// After the records: the types table, then the per-typedef tables the
	// registration points to, then the registrations and decoys.
	table := w.add(8 * len(w.types))
	for i, t := range w.types {
		table.ptrs[8*i] = t
	}
	offsets := w.add(8 * max(nTypedefs, 1))
	sizes := w.add(8 * max(nTypedefs, 1))
	n := uint64(nTypedefs)
	reg := func() {
		r := w.add(8 * 16)
		le := binary.LittleEndian
		le.PutUint64(r.data[6*8:], uint64(len(w.types)))
		r.ptrs[7*8] = table.at
		le.PutUint64(r.data[10*8:], n)
		r.ptrs[11*8] = offsets.at
		le.PutUint64(r.data[12*8:], n)
		r.ptrs[13*8] = sizes.at
	}
	if !b.NoRegistration {
		reg()
	}
	for range b.Decoys {
		// The four words, after zeros where a registration's types table
		// would be named.
		r := w.add(8 * 10)
		binary.LittleEndian.PutUint64(r.data[48:], n)
		r.ptrs[56] = offsets.at
		binary.LittleEndian.PutUint64(r.data[64:], n)
		r.ptrs[72] = sizes.at
	}
	if b.Twice {
		reg()
	}

	data := make([]byte, w.size)
	for _, r := range w.recs {
		copy(data[r.at:], r.data)
	}
	e.Seg(at, PFR|PFW, data)
	for _, r := range w.recs {
		offs := slices.Sorted(maps.Keys(r.ptrs))
		for _, off := range offs {
			e.Pointer(at+r.at+uint64(off), at+r.ptrs[off])
		}
	}
	return e.Bytes()
}
