// Package clrtest writes small .NET assemblies for tests: types with base
// types, fields, attributes, nested types and generic parameters, and
// methods with IL code written by hand, as package clr reads them.
package clrtest

import (
	"bytes"
	"encoding/binary"
	"math/bits"
	"slices"
	"unicode/utf16"
)

// Ref is a type a signature names: a *Type of the assembly being written,
// or an *Ext of another.
type Ref interface{ ref() }

// Ext is a type of another assembly.
type Ext struct {
	Asm, Namespace, Name string
	Outer                *Ext
}

func (*Ext) ref() {}

// Type is a type the assembly defines.
type Type struct {
	Namespace, Name string
	Flags           uint32
	Base            *T // nil for none
	Outer           *Type
	Generics        []string
	Fields          []*Field
	Methods         []*Method
	Attrs           []Ref
}

func (*Type) ref() {}

// Field is a field.
type Field struct {
	Name  string
	Flags uint16
	Type  T
	Attrs []Ref
	// Data, if set, is the field's data at an RVA, as a compiler gives
	// the hidden field a static array of constants is copied from.
	Data []byte
}

// Method is a method. It is an instance method unless Flags has 0x10,
// and has code unless Code is nil; Fat gives its code a fat header.
type Method struct {
	Name   string
	Flags  uint16
	Ret    T
	Args   []T
	Params []string
	Code   []Ins
	Fat    bool
	Attrs  []Ref
	// Shares gives the method another's code, as no compiler would.
	Shares *Method

	rva uint32
}

// T is a type in a signature.
type T struct {
	elem  byte
	ref   Ref
	args  []T
	n     int
	value bool
}

// The primitive types.
var (
	Void   = T{elem: 0x01}
	Bool   = T{elem: 0x02}
	Char   = T{elem: 0x03}
	I1     = T{elem: 0x04}
	U1     = T{elem: 0x05}
	I2     = T{elem: 0x06}
	U2     = T{elem: 0x07}
	I4     = T{elem: 0x08}
	U4     = T{elem: 0x09}
	I8     = T{elem: 0x0a}
	U8     = T{elem: 0x0b}
	R4     = T{elem: 0x0c}
	R8     = T{elem: 0x0d}
	String = T{elem: 0x0e}
	Object = T{elem: 0x1c}
	IntPtr = T{elem: 0x18}
)

// Class is a reference type.
func Class(r Ref) T { return T{elem: 0x12, ref: r} }

// ValueType is a value type: a struct or an enum.
func ValueType(r Ref) T { return T{elem: 0x11, ref: r} }

// Array is a one-dimensional array of of.
func Array(of T) T { return T{elem: 0x1d, args: []T{of}} }

// Generic is generic reference type r given args.
func Generic(r Ref, args ...T) T { return T{elem: 0x15, ref: r, args: args} }

// GenericValue is generic value type r given args.
func GenericValue(r Ref, args ...T) T { return T{elem: 0x15, ref: r, args: args, value: true} }

// Var is the type's type parameter n.
func Var(n int) T { return T{elem: 0x13, n: n} }

// MVar is the method's type parameter n.
func MVar(n int) T { return T{elem: 0x1e, n: n} }

// Ptr returns a pointer to t.
func Ptr(t T) *T { return &t }

// Ins is an IL instruction.
type Ins struct {
	op      uint16
	raw     []byte
	str     string
	member  *member
	targets []int32
}

type member struct {
	owner  T
	name   string
	field  bool
	typ    T // a field's
	ret    T
	args   []T
	static bool
	gen    []T // a generic method's type arguments, by a MethodSpec
}

func opBytes(op uint16) []byte {
	if op > 0xff {
		return []byte{0xfe, byte(op)}
	}
	return []byte{byte(op)}
}

// Op is opcode op and its operand as given; two-byte opcodes are 0xFE00
// and their second byte.
func Op(op uint16, operand ...byte) Ins { return Ins{op: op, raw: operand} }

// LdcI4 loads n, by the shortest form.
func LdcI4(n int32) Ins {
	switch {
	case n >= -1 && n <= 8:
		return Op(uint16(0x16 + n))
	case n >= -128 && n <= 127:
		return Op(0x1f, byte(n))
	}
	return Op(0x20, binary.LittleEndian.AppendUint32(nil, uint32(n))...)
}

// Ldstr loads string s.
func Ldstr(s string) Ins { return Ins{op: 0x72, str: s} }

// Call calls method name of owner; static if static is set.
func Call(owner T, name string, static bool, ret T, args ...T) Ins {
	return Ins{op: 0x28, member: &member{owner: owner, name: name, ret: ret, args: args, static: static}}
}

// CallGeneric calls generic method name of owner, of as many type
// parameters as gen gives, with the type arguments gen, by a MethodSpec;
// static if static is set; virt for a callvirt.
func CallGeneric(owner T, name string, static, virt bool, gen []T, ret T, args ...T) Ins {
	op := uint16(0x28)
	if virt {
		op = 0x6f
	}
	return Ins{op: op, member: &member{owner: owner, name: name, ret: ret, args: args, static: static, gen: gen}}
}

// Callvirt calls instance method name of owner.
func Callvirt(owner T, name string, ret T, args ...T) Ins {
	return Ins{op: 0x6f, member: &member{owner: owner, name: name, ret: ret, args: args}}
}

// Newobj makes an object of owner by its constructor of args.
func Newobj(owner T, args ...T) Ins {
	return Ins{op: 0x73, member: &member{owner: owner, name: ".ctor", ret: Void, args: args}}
}

// Ldftn loads a pointer to method name of owner, as a delegate is made
// from; static if static is set.
func Ldftn(owner T, name string, static bool, ret T, args ...T) Ins {
	return Ins{op: 0xfe06, member: &member{owner: owner, name: name, ret: ret, args: args, static: static}}
}

// Ldfld loads field name, of type typ, of owner.
func Ldfld(owner T, name string, typ T) Ins {
	return Ins{op: 0x7b, member: &member{owner: owner, name: name, field: true, typ: typ}}
}

// Stfld stores field name, of type typ, of owner.
func Stfld(owner T, name string, typ T) Ins {
	return Ins{op: 0x7d, member: &member{owner: owner, name: name, field: true, typ: typ}}
}

// Ldsfld loads static field name, of type typ, of owner.
func Ldsfld(owner T, name string, typ T) Ins {
	return Ins{op: 0x7e, member: &member{owner: owner, name: name, field: true, typ: typ}}
}

// Stsfld stores static field name, of type typ, of owner.
func Stsfld(owner T, name string, typ T) Ins {
	return Ins{op: 0x80, member: &member{owner: owner, name: name, field: true, typ: typ}}
}

// Switch jumps by the value on the stack to each target, counted from
// the end of the instruction.
func Switch(targets ...int32) Ins { return Ins{op: 0x45, targets: targets} }

// Ret returns.
var Ret = Op(0x2a)

// Asm is an assembly being written.
type Asm struct {
	Name  string
	Types []*Type
	// Forwards are types forwarded to the assembly each names.
	Forwards []*Ext
	// Plus writes a PE32+ file; WideHeaps gives 4-byte heap indexes.
	Plus, WideHeaps bool

	strs, us, blob bytes.Buffer
	strIdx         map[string]uint32
	usIdx          map[string]uint32
	blobIdx        map[string]uint32
	rows           [0x2d][][]uint32
	typeRow        map[*Type]uint32
	extRow         map[*Ext]uint32
	asmRow         map[string]uint32
	specRow        map[string]uint32
	memberRow      map[string]uint32
	fieldRow       map[*Field]uint32
	methodRow      map[*Method]uint32
	code           bytes.Buffer
}

const (
	tModule          = 0x00
	tTypeRef         = 0x01
	tTypeDef         = 0x02
	tField           = 0x04
	tMethod          = 0x06
	tParam           = 0x08
	tMemberRef       = 0x0a
	tCustomAttribute = 0x0c
	tTypeSpec        = 0x1b
	tFieldRVA        = 0x1d
	tAssembly        = 0x20
	tAssemblyRef     = 0x23
	tExportedType    = 0x27
	tNestedClass     = 0x29
	tGenericParam    = 0x2a
	tMethodSpec      = 0x2b
	codeRVA          = 0x2000 + 72 // the code follows the CLI header
)

func (a *Asm) str(s string) uint32 {
	if s == "" {
		return 0
	}
	if i, ok := a.strIdx[s]; ok {
		return i
	}
	i := uint32(a.strs.Len())
	a.strs.WriteString(s)
	a.strs.WriteByte(0)
	a.strIdx[s] = i
	return i
}

func compress(b []byte, n uint32) []byte {
	switch {
	case n < 0x80:
		return append(b, byte(n))
	case n < 0x4000:
		return append(b, byte(n>>8|0x80), byte(n))
	}
	return append(b, byte(n>>24|0xc0), byte(n>>16), byte(n>>8), byte(n))
}

func (a *Asm) blobOf(p []byte) uint32 {
	if i, ok := a.blobIdx[string(p)]; ok {
		return i
	}
	i := uint32(a.blob.Len())
	a.blob.Write(compress(nil, uint32(len(p))))
	a.blob.Write(p)
	a.blobIdx[string(p)] = i
	return i
}

func (a *Asm) userString(s string) uint32 {
	if i, ok := a.usIdx[s]; ok {
		return i
	}
	u := utf16.Encode([]rune(s))
	var p []byte
	for _, c := range u {
		p = binary.LittleEndian.AppendUint16(p, c)
	}
	p = append(p, 0)
	i := uint32(a.us.Len())
	a.us.Write(compress(nil, uint32(len(p))))
	a.us.Write(p)
	a.usIdx[s] = i
	return i
}

func (a *Asm) add(t int, cols ...uint32) uint32 {
	a.rows[t] = append(a.rows[t], cols)
	return uint32(len(a.rows[t]))
}

func (a *Asm) asmRef(name string) uint32 {
	if r, ok := a.asmRow[name]; ok {
		return r
	}
	r := a.add(tAssemblyRef, 0, 0, 0, 0, 0, 0, a.str(name), 0, 0)
	a.asmRow[name] = r
	return r
}

// typeRef is r's TypeDefOrRef coded index.
func (a *Asm) typeRef(r Ref) uint32 {
	switch r := r.(type) {
	case *Type:
		return a.typeRow[r] << 2
	case *Ext:
		if row, ok := a.extRow[r]; ok {
			return row<<2 | 1
		}
		var scope uint32
		if r.Outer != nil {
			scope = a.typeRef(r.Outer)>>2<<2 | 3
		} else {
			scope = a.asmRef(r.Asm)<<2 | 2
		}
		row := a.add(tTypeRef, scope, a.str(r.Name), a.str(r.Namespace))
		a.extRow[r] = row
		return row<<2 | 1
	}
	panic("clrtest: no type")
}

func (a *Asm) sig(b []byte, t T) []byte {
	b = append(b, t.elem)
	switch t.elem {
	case 0x11, 0x12:
		b = compress(b, a.typeRef(t.ref))
	case 0x1d:
		b = a.sig(b, t.args[0])
	case 0x13, 0x1e:
		b = compress(b, uint32(t.n))
	case 0x15:
		if t.value {
			b = append(b, 0x11)
		} else {
			b = append(b, 0x12)
		}
		b = compress(b, a.typeRef(t.ref))
		b = compress(b, uint32(len(t.args)))
		for _, x := range t.args {
			b = a.sig(b, x)
		}
	}
	return b
}

func (a *Asm) methodSig(static bool, ret T, args []T) []byte {
	b := []byte{0x20}
	if static {
		b[0] = 0
	}
	b = compress(b, uint32(len(args)))
	b = a.sig(b, ret)
	for _, x := range args {
		b = a.sig(b, x)
	}
	return b
}

// typeOrSpec is t's TypeDefOrRef coded index: a TypeSpec unless t is a
// plain class or value type.
func (a *Asm) typeOrSpec(t T) uint32 {
	if t.elem == 0x11 || t.elem == 0x12 {
		return a.typeRef(t.ref)
	}
	s := string(a.sig(nil, t))
	if r, ok := a.specRow[s]; ok {
		return r<<2 | 2
	}
	r := a.add(tTypeSpec, a.blobOf([]byte(s)))
	a.specRow[s] = r
	return r<<2 | 2
}

// token is the token of the member m names.
func (a *Asm) token(m *member) uint32 {
	if t, ok := m.owner.ref.(*Type); ok && m.owner.elem != 0x15 {
		if m.field {
			for _, f := range t.Fields {
				if f.Name == m.name {
					return tField<<24 | a.fieldRow[f]
				}
			}
		} else {
			for _, x := range t.Methods {
				if x.Name == m.name {
					return tMethod<<24 | a.methodRow[x]
				}
			}
		}
	}
	var parent uint32 // MemberRefParent: TypeDef 0, TypeRef 1, TypeSpec 4
	switch c := a.typeOrSpec(m.owner); c & 3 {
	case 0:
		parent = c >> 2 << 3
	case 1:
		parent = c>>2<<3 | 1
	case 2:
		parent = c>>2<<3 | 4
	}
	var sig []byte
	switch {
	case m.field:
		sig = a.sig([]byte{0x06}, m.typ)
	case len(m.gen) > 0:
		sig = a.methodSig(m.static, m.ret, m.args)
		sig = append([]byte{sig[0] | 0x10}, compress(nil, uint32(len(m.gen)))...)
		sig = append(sig, a.methodSig(m.static, m.ret, m.args)[1:]...)
	default:
		sig = a.methodSig(m.static, m.ret, m.args)
	}
	k := string(binary.LittleEndian.AppendUint32(nil, parent)) + m.name + "\x00" + string(sig)
	r, ok := a.memberRow[k]
	if !ok {
		r = a.add(tMemberRef, parent, a.str(m.name), a.blobOf(sig))
		a.memberRow[k] = r
	}
	if len(m.gen) == 0 {
		return tMemberRef<<24 | r
	}
	inst := []byte{0x0a}
	inst = compress(inst, uint32(len(m.gen)))
	for _, x := range m.gen {
		inst = a.sig(inst, x)
	}
	return tMethodSpec<<24 | a.add(tMethodSpec, r<<1|1, a.blobOf(inst))
}

// attrCtor is the CustomAttributeType coded index of attribute type r's
// constructor.
func (a *Asm) attrCtor(r Ref) uint32 {
	if t, ok := r.(*Type); ok {
		return a.methodRow[t.ctor()]<<3 | 2
	}
	return a.token(&member{owner: Class(r), name: ".ctor", ret: Void})&0xffffff<<3 | 3
}

// ctor is t's constructor, added if t has none.
func (t *Type) ctor() *Method {
	for _, m := range t.Methods {
		if m.Name == ".ctor" {
			return m
		}
	}
	m := &Method{Name: ".ctor", Flags: 0x1886, Ret: Void, Code: []Ins{Ret}}
	t.Methods = append(t.Methods, m)
	return m
}

func (a *Asm) body(m *Method) uint32 {
	var c []byte
	for _, in := range m.Code {
		c = append(c, opBytes(in.op)...)
		switch {
		case in.member != nil:
			c = binary.LittleEndian.AppendUint32(c, a.token(in.member))
		case in.op == 0x72:
			c = binary.LittleEndian.AppendUint32(c, 0x70000000|a.userString(in.str))
		case in.op == 0x45:
			c = binary.LittleEndian.AppendUint32(c, uint32(len(in.targets)))
			for _, t := range in.targets {
				c = binary.LittleEndian.AppendUint32(c, uint32(t))
			}
		default:
			c = append(c, in.raw...)
		}
	}
	if !m.Fat && len(c) < 64 {
		rva := codeRVA + a.code.Len()
		a.code.WriteByte(byte(len(c))<<2 | 2)
		a.code.Write(c)
		return uint32(rva)
	}
	for a.code.Len()%4 != 0 {
		a.code.WriteByte(0)
	}
	rva := codeRVA + a.code.Len()
	h := binary.LittleEndian.AppendUint16(nil, 0x3003)
	h = binary.LittleEndian.AppendUint16(h, 8)
	h = binary.LittleEndian.AppendUint32(h, uint32(len(c)))
	h = binary.LittleEndian.AppendUint32(h, 0)
	a.code.Write(h)
	a.code.Write(c)
	return uint32(rva)
}

// fieldData puts a field's data with the code, at a multiple of 8, and
// is its RVA.
func (a *Asm) fieldData(b []byte) uint32 {
	for a.code.Len()%8 != 0 {
		a.code.WriteByte(0)
	}
	rva := codeRVA + a.code.Len()
	a.code.Write(b)
	return uint32(rva)
}

// Bytes is the assembly as a DLL.
func (a *Asm) Bytes() []byte {
	a.strs.Reset()
	a.us.Reset()
	a.blob.Reset()
	a.code.Reset()
	a.strs.WriteByte(0)
	a.us.WriteByte(0)
	a.blob.WriteByte(0)
	a.strIdx, a.usIdx, a.blobIdx = map[string]uint32{}, map[string]uint32{}, map[string]uint32{}
	a.rows = [0x2d][][]uint32{}
	a.typeRow, a.extRow, a.asmRow = map[*Type]uint32{}, map[*Ext]uint32{}, map[string]uint32{}
	a.specRow, a.memberRow = map[string]uint32{}, map[string]uint32{}
	a.fieldRow, a.methodRow = map[*Field]uint32{}, map[*Method]uint32{}

	types := []*Type{{Name: "<Module>"}}
	types = append(types, a.Types...)
	for _, t := range types { // constructors for attribute types defined here
		for _, r := range t.Attrs {
			if x, ok := r.(*Type); ok {
				x.ctor()
			}
		}
		for _, f := range t.Fields {
			for _, r := range f.Attrs {
				if x, ok := r.(*Type); ok {
					x.ctor()
				}
			}
		}
		for _, m := range t.Methods {
			for _, r := range m.Attrs {
				if x, ok := r.(*Type); ok {
					x.ctor()
				}
			}
		}
	}
	nf, nm := uint32(1), uint32(1)
	for i, t := range types {
		a.typeRow[t] = uint32(i + 1)
		for _, f := range t.Fields {
			a.fieldRow[f] = nf
			nf++
		}
		for _, m := range t.Methods {
			a.methodRow[m] = nm
			nm++
		}
	}
	a.add(tModule, 0, a.str(a.Name+".dll"), 1, 0, 0)
	nf, nm = 1, 1
	np := uint32(1)
	for _, t := range types {
		var ext uint32
		if t.Base != nil {
			ext = a.typeOrSpec(*t.Base)
		}
		a.add(tTypeDef, t.Flags, a.str(t.Name), a.str(t.Namespace), ext, nf, nm)
		for _, f := range t.Fields {
			a.add(tField, uint32(f.Flags), a.str(f.Name), a.blobOf(a.sig([]byte{0x06}, f.Type)))
			if f.Data != nil {
				a.add(tFieldRVA, a.fieldData(f.Data), nf)
			}
			nf++
		}
		for _, m := range t.Methods {
			var rva uint32
			if m.Code != nil {
				rva = a.body(m)
			}
			if m.Shares != nil {
				rva = m.Shares.rva
			}
			m.rva = rva
			a.add(tMethod, rva, 0, uint32(m.Flags), a.str(m.Name), a.blobOf(a.methodSig(m.Flags&0x10 != 0, m.Ret, m.Args)), np)
			for i, p := range m.Params {
				a.add(tParam, 0, uint32(i+1), a.str(p))
				np++
			}
			nm++
		}
	}
	type ca struct{ parent, typ uint32 }
	var cas []ca
	for _, t := range types {
		for _, r := range t.Attrs {
			cas = append(cas, ca{a.typeRow[t]<<5 | 3, a.attrCtor(r)})
		}
		for _, f := range t.Fields {
			for _, r := range f.Attrs {
				cas = append(cas, ca{a.fieldRow[f]<<5 | 1, a.attrCtor(r)})
			}
		}
		for _, m := range t.Methods {
			for _, r := range m.Attrs {
				cas = append(cas, ca{a.methodRow[m] << 5, a.attrCtor(r)})
			}
		}
		if t.Outer != nil {
			a.add(tNestedClass, a.typeRow[t], a.typeRow[t.Outer])
		}
		for i, g := range t.Generics {
			a.add(tGenericParam, uint32(i), 0, a.typeRow[t]<<1, a.str(g))
		}
	}
	slices.SortStableFunc(cas, func(x, y ca) int { return int(x.parent) - int(y.parent) })
	for _, c := range cas {
		a.add(tCustomAttribute, c.parent, c.typ, a.blobOf([]byte{1, 0, 0, 0}))
	}
	a.add(tAssembly, 0x8004, 1, 0, 0, 0, 0, 0, a.str(a.Name), 0)
	for _, e := range a.Forwards {
		a.add(tExportedType, 0x200000, 0, a.str(e.Name), a.str(e.Namespace), a.asmRef(e.Asm)<<2|1)
	}
	return a.pe(a.metadata())
}

var schema = map[int][]byte{ // per column: 2 or 4 a fixed size, else a kind below
	tModule:          {2, cStr, cGuid, cGuid, cGuid},
	tTypeRef:         {cResolutionScope, cStr, cStr},
	tTypeDef:         {4, cStr, cStr, cTypeDefOrRef, cFieldIdx, cMethodIdx},
	tField:           {2, cStr, cBlob},
	tMethod:          {4, 2, 2, cStr, cBlob, cParamIdx},
	tParam:           {2, 2, cStr},
	tMemberRef:       {cMemberRefParent, cStr, cBlob},
	tCustomAttribute: {cHasCustomAttribute, cCustomAttributeType, cBlob},
	tTypeSpec:        {cBlob},
	tFieldRVA:        {4, cFieldIdx},
	tAssembly:        {4, 2, 2, 2, 2, 4, cBlob, cStr, cStr},
	tAssemblyRef:     {2, 2, 2, 2, 4, cBlob, cStr, cStr, cBlob},
	tExportedType:    {4, 4, cStr, cStr, cImplementation},
	tNestedClass:     {cTypeDefIdx, cTypeDefIdx},
	tGenericParam:    {2, 2, cTypeOrMethodDef, cStr},
	tMethodSpec:      {cMethodDefOrRef, cBlob},
}

const (
	cStr = 10 + iota
	cGuid
	cBlob
	cFieldIdx
	cMethodIdx
	cParamIdx
	cTypeDefIdx
	cResolutionScope
	cTypeDefOrRef
	cMemberRefParent
	cHasCustomAttribute
	cCustomAttributeType
	cImplementation
	cTypeOrMethodDef
	cMethodDefOrRef
)

// codedSets are each coded index's tables, by number, and its tag bits;
// tables this package doesn't write have no rows, and are left out.
var codedSets = map[byte]struct {
	tables []int
	n      int
}{
	cResolutionScope:     {[]int{tModule, tTypeRef, tAssemblyRef}, 4},
	cTypeDefOrRef:        {[]int{tTypeDef, tTypeRef, tTypeSpec}, 3},
	cMemberRefParent:     {[]int{tTypeDef, tTypeRef, tMethod, tTypeSpec}, 5},
	cHasCustomAttribute:  {[]int{tMethod, tField, tTypeRef, tTypeDef, tParam, tMemberRef, tModule, tTypeSpec, tAssembly, tAssemblyRef, tExportedType, tGenericParam}, 22},
	cCustomAttributeType: {[]int{tMethod, tMemberRef}, 5},
	cImplementation:      {[]int{tAssemblyRef, tExportedType}, 3},
	cTypeOrMethodDef:     {[]int{tTypeDef, tMethod}, 2},
	cMethodDefOrRef:      {[]int{tMethod, tMemberRef}, 2},
}

func (a *Asm) wide(c byte) bool {
	switch c {
	case cStr, cGuid, cBlob:
		return a.WideHeaps
	case cFieldIdx:
		return len(a.rows[tField]) >= 1<<16
	case cMethodIdx:
		return len(a.rows[tMethod]) >= 1<<16
	case cParamIdx:
		return len(a.rows[tParam]) >= 1<<16
	case cTypeDefIdx:
		return len(a.rows[tTypeDef]) >= 1<<16
	}
	s := codedSets[c]
	most := 0
	for _, t := range s.tables {
		most = max(most, len(a.rows[t]))
	}
	return most >= 1<<(16-bits.Len(uint(s.n-1)))
}

func pad4(b *bytes.Buffer) {
	for b.Len()%4 != 0 {
		b.WriteByte(0)
	}
}

func (a *Asm) metadata() []byte {
	var tb bytes.Buffer
	var valid uint64
	for t := range a.rows {
		if len(a.rows[t]) > 0 {
			valid |= 1 << t
		}
	}
	heaps := byte(0)
	if a.WideHeaps {
		heaps = 7
	}
	tb.Write([]byte{0, 0, 0, 0, 2, 0, heaps, 1})
	tb.Write(binary.LittleEndian.AppendUint64(nil, valid))
	tb.Write(binary.LittleEndian.AppendUint64(nil, 0))
	for t := range a.rows {
		if len(a.rows[t]) > 0 {
			tb.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(a.rows[t]))))
		}
	}
	for t := range a.rows {
		for _, row := range a.rows[t] {
			for i, c := range schema[t] {
				n := int(c)
				if c > 4 {
					n = 2
					if a.wide(c) {
						n = 4
					}
				}
				if n == 2 {
					tb.Write(binary.LittleEndian.AppendUint16(nil, uint16(row[i])))
				} else {
					tb.Write(binary.LittleEndian.AppendUint32(nil, row[i]))
				}
			}
		}
	}
	pad4(&tb)
	pad4(&a.strs)
	pad4(&a.us)
	pad4(&a.blob)
	streams := []struct {
		name string
		data []byte
	}{
		{"#~", tb.Bytes()}, {"#Strings", a.strs.Bytes()}, {"#US", a.us.Bytes()},
		{"#GUID", bytes.Repeat([]byte{0xab}, 16)}, {"#Blob", a.blob.Bytes()},
	}
	var hdr bytes.Buffer
	hdr.Write([]byte{'B', 'S', 'J', 'B', 1, 0, 1, 0, 0, 0, 0, 0, 12, 0, 0, 0})
	hdr.WriteString("v4.0.30319\x00\x00")
	hdr.Write([]byte{0, 0, byte(len(streams)), 0})
	size := hdr.Len()
	for _, s := range streams {
		size += 8 + (len(s.name)+4)&^3
	}
	off := size
	for _, s := range streams {
		hdr.Write(binary.LittleEndian.AppendUint32(nil, uint32(off)))
		hdr.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(s.data))))
		hdr.WriteString(s.name)
		hdr.WriteByte(0)
		pad4(&hdr)
		off += len(s.data)
	}
	for _, s := range streams {
		hdr.Write(s.data)
	}
	return hdr.Bytes()
}

// pe wraps the code and metadata md in a PE file of one section.
func (a *Asm) pe(md []byte) []byte {
	pad4(&a.code)
	mdRVA := uint32(codeRVA + a.code.Len())
	var sec []byte
	cli := binary.LittleEndian.AppendUint32(nil, 72)
	cli = binary.LittleEndian.AppendUint16(cli, 2)
	cli = binary.LittleEndian.AppendUint16(cli, 5)
	cli = binary.LittleEndian.AppendUint32(cli, mdRVA)
	cli = binary.LittleEndian.AppendUint32(cli, uint32(len(md)))
	cli = binary.LittleEndian.AppendUint32(cli, 1)
	cli = append(cli, make([]byte, 72-len(cli))...)
	sec = append(sec, cli...)
	sec = append(sec, a.code.Bytes()...)
	sec = append(sec, md...)
	raw := (len(sec) + 0x1ff) &^ 0x1ff

	b := make([]byte, 0x200)
	copy(b, "MZ")
	binary.LittleEndian.PutUint32(b[0x3c:], 0x80)
	p := b[0x80:]
	copy(p, "PE\x00\x00")
	optSize, magic, dirs := 0xe0, uint16(0x10b), 96
	if a.Plus {
		optSize, magic, dirs = 0xf0, 0x20b, 112
	}
	binary.LittleEndian.PutUint16(p[4:], 0x14c)
	binary.LittleEndian.PutUint16(p[6:], 1)
	binary.LittleEndian.PutUint16(p[20:], uint16(optSize))
	binary.LittleEndian.PutUint16(p[22:], 0x2102)
	o := p[24:]
	binary.LittleEndian.PutUint16(o, magic)
	binary.LittleEndian.PutUint32(o[32:], 0x2000) // section alignment
	binary.LittleEndian.PutUint32(o[36:], 0x200)  // file alignment
	binary.LittleEndian.PutUint32(o[dirs-4:], 16)
	binary.LittleEndian.PutUint32(o[dirs+14*8:], 0x2000)
	binary.LittleEndian.PutUint32(o[dirs+14*8+4:], 72)
	s := o[optSize:]
	copy(s, ".text")
	binary.LittleEndian.PutUint32(s[8:], uint32(len(sec)))
	binary.LittleEndian.PutUint32(s[12:], 0x2000)
	binary.LittleEndian.PutUint32(s[16:], uint32(raw))
	binary.LittleEndian.PutUint32(s[20:], 0x200)
	binary.LittleEndian.PutUint32(s[36:], 0x60000020)
	b = append(b, sec...)
	return append(b, make([]byte, raw-len(sec))...)
}
