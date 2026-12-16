package clr

import (
	"strconv"
	"strings"
)

// Elem is a signature's element type, as ECMA-335 numbers them.
type Elem uint8

// The element types.
const (
	ElemVoid        Elem = 0x01
	ElemBool        Elem = 0x02
	ElemChar        Elem = 0x03
	ElemI1          Elem = 0x04
	ElemU1          Elem = 0x05
	ElemI2          Elem = 0x06
	ElemU2          Elem = 0x07
	ElemI4          Elem = 0x08
	ElemU4          Elem = 0x09
	ElemI8          Elem = 0x0a
	ElemU8          Elem = 0x0b
	ElemR4          Elem = 0x0c
	ElemR8          Elem = 0x0d
	ElemString      Elem = 0x0e
	ElemPtr         Elem = 0x0f
	ElemByRef       Elem = 0x10
	ElemValueType   Elem = 0x11
	ElemClass       Elem = 0x12
	ElemVar         Elem = 0x13
	ElemArray       Elem = 0x14
	ElemGenericInst Elem = 0x15
	ElemTypedByRef  Elem = 0x16
	ElemI           Elem = 0x18
	ElemU           Elem = 0x19
	ElemFnPtr       Elem = 0x1b
	ElemObject      Elem = 0x1c
	ElemSZArray     Elem = 0x1d
	ElemMVar        Elem = 0x1e
)

var primNames = map[Elem]string{
	ElemVoid: "void", ElemBool: "bool", ElemChar: "char", ElemI1: "sbyte", ElemU1: "byte",
	ElemI2: "short", ElemU2: "ushort", ElemI4: "int", ElemU4: "uint", ElemI8: "long",
	ElemU8: "ulong", ElemR4: "float", ElemR8: "double", ElemString: "string",
	ElemTypedByRef: "TypedReference", ElemI: "IntPtr", ElemU: "UIntPtr", ElemObject: "object",
}

// Sig is a type as a signature gives it.
type Sig struct {
	Elem Elem
	// Type is the named type of a ValueType, Class or GenericInst.
	Type *TypeName
	// Value is whether a GenericInst is of a value type.
	Value bool
	// Of is what an SZArray, Array, Ptr or ByRef is of.
	Of *Sig
	// Args are a GenericInst's type arguments.
	Args []*Sig
	// N is a Var's or MVar's index, or an Array's rank.
	N int
	// Fn is a FnPtr's method signature.
	Fn *MethodSig
}

// Prim reports whether s is a primitive type, string or object: one with
// no name to look up.
func (s *Sig) Prim() bool { _, ok := primNames[s.Elem]; return ok }

// Named is the type s names, through a GenericInst; nil if none.
func (s *Sig) Named() *TypeName {
	if s == nil {
		return nil
	}
	return s.Type
}

// String gives s much as C# writes it, with nested types after a slash.
func (s *Sig) String() string {
	if s == nil {
		return "?"
	}
	if n, ok := primNames[s.Elem]; ok {
		return n
	}
	switch s.Elem {
	case ElemValueType, ElemClass:
		return s.Type.String()
	case ElemGenericInst:
		args := make([]string, len(s.Args))
		for i, x := range s.Args {
			args[i] = x.String()
		}
		return s.Type.String() + "<" + strings.Join(args, ",") + ">"
	case ElemSZArray:
		return s.Of.String() + "[]"
	case ElemArray:
		return s.Of.String() + "[" + strings.Repeat(",", max(s.N-1, 0)) + "]"
	case ElemPtr:
		return s.Of.String() + "*"
	case ElemByRef:
		return s.Of.String() + "&"
	case ElemVar:
		return "!" + strconv.Itoa(s.N)
	case ElemMVar:
		return "!!" + strconv.Itoa(s.N)
	case ElemFnPtr:
		return "fnptr"
	}
	return "?"
}

// Subst is s with each Var n replaced by args[n], where there is one.
func Subst(s *Sig, args []*Sig) *Sig {
	return subst(s, args, 0)
}

func subst(s *Sig, args []*Sig, depth int) *Sig {
	if s == nil || depth > maxDepth {
		return s
	}
	switch s.Elem {
	case ElemVar:
		if s.N < len(args) && args[s.N] != nil {
			return args[s.N]
		}
	case ElemSZArray, ElemArray, ElemPtr, ElemByRef:
		c := *s
		c.Of = subst(s.Of, args, depth+1)
		return &c
	case ElemGenericInst:
		c := *s
		c.Args = make([]*Sig, len(s.Args))
		for i, x := range s.Args {
			c.Args[i] = subst(x, args, depth+1)
		}
		return &c
	}
	return s
}

// MethodSig is a method's signature.
type MethodSig struct {
	HasThis bool
	// Generic is how many type parameters the method has.
	Generic int
	Ret     *Sig
	Params  []*Sig
}

// sigReader decodes signature blobs.
type sigReader struct {
	a     *Assembly
	b     []byte
	p     int
	bad   bool
	depth int
}

func (r *sigReader) byte() byte {
	if r.p >= len(r.b) {
		r.bad = true
		return 0
	}
	r.p++
	return r.b[r.p-1]
}

func (r *sigReader) num() uint32 {
	v, ok := uncompress(r.b, &r.p)
	if !ok {
		r.bad = true
	}
	return v
}

// typeDefOrRef reads a TypeDefOrRefOrSpecEncoded name.
func (r *sigReader) typeDefOrRef() *TypeName {
	v := r.num()
	t, row := decode(cTypeDefOrRef, v)
	n := r.a.typeName(t, row)
	if n == nil {
		r.bad = true
	}
	return n
}

func (r *sigReader) typ() *Sig {
	if r.depth++; r.depth > maxDepth {
		r.bad = true
	}
	defer func() { r.depth-- }()
	for !r.bad {
		e := Elem(r.byte())
		switch e {
		case 0x1f, 0x20: // custom modifiers
			r.typeDefOrRef()
			continue
		case 0x45, 0x41: // pinned, sentinel
			continue
		case ElemValueType, ElemClass:
			return &Sig{Elem: e, Type: r.typeDefOrRef()}
		case ElemVar, ElemMVar:
			return &Sig{Elem: e, N: int(r.num())}
		case ElemSZArray, ElemPtr, ElemByRef:
			return &Sig{Elem: e, Of: r.typ()}
		case ElemArray:
			s := &Sig{Elem: e, Of: r.typ(), N: int(r.num())}
			for range r.num() { // sizes
				r.num()
				if r.bad {
					break
				}
			}
			for range r.num() { // low bounds, signed: the same encoding
				r.num()
				if r.bad {
					break
				}
			}
			return s
		case ElemGenericInst:
			s := &Sig{Elem: e, Value: Elem(r.byte()) == ElemValueType, Type: r.typeDefOrRef()}
			n := r.num()
			if int64(n) > int64(len(r.b)-r.p) {
				r.bad = true
			}
			for i := uint32(0); i < n && !r.bad; i++ {
				s.Args = append(s.Args, r.typ())
			}
			return s
		case ElemFnPtr:
			return &Sig{Elem: e, Fn: r.method()}
		}
		if _, ok := primNames[e]; ok {
			return &Sig{Elem: e}
		}
		r.bad = true
	}
	return &Sig{}
}

func (r *sigReader) method() *MethodSig {
	if r.depth++; r.depth > maxDepth {
		r.bad = true
	}
	defer func() { r.depth-- }()
	m := &MethodSig{}
	c := r.byte()
	m.HasThis = c&0x20 != 0
	if c&0x10 != 0 {
		m.Generic = int(r.num())
	}
	n := r.num()
	if int64(n) > int64(len(r.b)-r.p) {
		r.bad = true
	}
	m.Ret = r.typ()
	for i := uint32(0); i < n && !r.bad; i++ {
		m.Params = append(m.Params, r.typ())
	}
	return m
}

// fieldSig decodes a field's signature blob.
func (a *Assembly) fieldSig(b []byte) (*Sig, bool) {
	if !a.spend(len(b)) {
		return nil, false
	}
	r := sigReader{a: a, b: b}
	if r.byte() != 0x06 {
		return nil, false
	}
	s := r.typ()
	return s, !r.bad
}

// methodSig decodes a method's signature blob.
func (a *Assembly) methodSig(b []byte) (*MethodSig, bool) {
	if !a.spend(len(b)) {
		return nil, false
	}
	r := sigReader{a: a, b: b}
	m := r.method()
	return m, !r.bad
}

// typeSpec decodes a TypeSpec's signature, row from 1.
func (a *Assembly) typeSpec(row uint32) (*Sig, bool) {
	if s, ok := a.specs[row]; ok {
		return s, s != nil
	}
	b, ok := heapBlob(a.blob, a.tabs.cell(tTypeSpec, row, 0))
	if !ok || row == 0 || row > a.tabs[tTypeSpec].rows || !a.spend(len(b)) {
		return nil, false
	}
	a.specs[row] = nil // a TypeSpec can't hold itself
	r := sigReader{a: a, b: b}
	s := r.typ()
	if r.bad {
		return nil, false
	}
	a.specs[row] = s
	return s, true
}
