package layout

import (
	"iter"
	"strconv"
	"sync"

	"github.com/robdevops/storyengine/internal/il2cpp"
)

// IL2CPP is a Source over the code of an IL2CPP build: its metadata and
// native library. A class the files describe wrongly is not found, which
// the layouts report as ErrFormat.
func IL2CPP(im *il2cpp.Image) Source { return &il2Source{im: im, types: map[int]*il2Type{}} }

type il2Source struct {
	im    *il2cpp.Image
	mu    sync.Mutex
	types map[int]*il2Type // by typedef index
}

// Literals are the strings written in the build's code.
func (s *il2Source) Literals() iter.Seq[string] { return s.im.Literals() }

func (s *il2Source) Lookup(asm, ns, name string) (Type, bool) {
	i, ok := s.im.Lookup(asm, ns, name)
	if !ok {
		return nil, false
	}
	return s.typ(i)
}

// typ is typedef i, made once.
func (s *il2Source) typ(i int) (*il2Type, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t, ok := s.types[i]; ok {
		return t, true
	}
	c, err := s.im.Class(i)
	if err != nil {
		return nil, false
	}
	t := &il2Type{s: s, c: c}
	s.types[i] = t
	return t, true
}

type il2Type struct {
	s      *il2Source
	c      *il2cpp.Class
	once   sync.Once
	fields []Field
}

// The TypeAttributes and FieldAttributes bits the layouts use, as
// ECMA-335 numbers them.
const (
	il2Interface    = 0x20
	il2Abstract     = 0x80
	il2Serializable = 0x2000
	il2EnumBit      = 2 // of Class.Bits

	il2Access        = 0x7
	il2Public        = 0x6
	il2Static        = 0x10
	il2InitOnly      = 0x20
	il2Literal       = 0x40
	il2NotSerialized = 0x80
)

func (t *il2Type) Name() (ns, name string) { return t.c.Namespace, t.c.Name }
func (t *il2Type) Serializable() bool      { return t.c.Flags&il2Serializable != 0 }
func (t *il2Type) Abstract() bool          { return t.c.Flags&il2Abstract != 0 }
func (t *il2Type) Interface() bool         { return t.c.Flags&il2Interface != 0 }

func (t *il2Type) Base() (*TypeExpr, bool) {
	p := t.c.Parent
	if p == nil {
		return nil, false
	}
	// il2cpp tags System.Object by its element type wherever it names
	// it, so a class whose base it is has an ElemObject parent; as a
	// field's type it stays one Unity never saves.
	if p.Elem == il2cpp.ElemObject {
		return t.s.named(p.Def, ExprNamed), true
	}
	return t.s.expr(p, 0), true
}

func (t *il2Type) Fields() []Field {
	t.once.Do(func() {
		for _, f := range t.c.Fields {
			t.fields = append(t.fields, Field{
				Name:           f.Name,
				Type:           t.s.expr(f.Type, 0),
				Public:         f.Attrs&il2Access == il2Public,
				Static:         f.Attrs&il2Static != 0,
				Const:          f.Attrs&il2Literal != 0,
				ReadOnly:       f.Attrs&il2InitOnly != 0,
				NotSerialized:  f.Attrs&il2NotSerialized != 0,
				SerializeField: f.SerializeField,
			})
		}
	})
	return t.fields
}

// Enum is the enum's underlying type, Int32 if it names none Unity
// saves, as for a Mono build.
func (t *il2Type) Enum() (Prim, bool) {
	if t.c.Bits&il2EnumBit == 0 {
		return NoPrim, false
	}
	if e := t.c.Element; e != nil {
		if p, ok := il2Prims[e.Elem]; ok {
			return p, true
		}
	}
	return Int32, true
}

var il2Prims = map[il2cpp.Elem]Prim{
	il2cpp.ElemBool: Bool, il2cpp.ElemChar: Char, il2cpp.ElemI1: Int8, il2cpp.ElemU1: UInt8,
	il2cpp.ElemI2: Int16, il2cpp.ElemU2: UInt16, il2cpp.ElemI4: Int32, il2cpp.ElemU4: UInt32,
	il2cpp.ElemI8: Int64, il2cpp.ElemU8: UInt64, il2cpp.ElemR4: Float32, il2cpp.ElemR8: Float64,
}

// named is typedef i as a TypeExpr of kind k, naming its own image, so
// a lookup of it never needs a fallback. One the files describe wrongly
// is named by its index, which no lookup finds.
func (s *il2Source) named(i int, k ExprKind) *TypeExpr {
	t, ok := s.typ(i)
	if !ok {
		return &TypeExpr{Kind: k, Name: "typedef " + strconv.Itoa(i)}
	}
	return &TypeExpr{Kind: k, Asm: t.c.Asm, Namespace: t.c.Namespace, Name: t.c.Name}
}

// expr is type r as a TypeExpr.
func (s *il2Source) expr(r *il2cpp.TypeRef, depth int) *TypeExpr {
	if r == nil || depth > maxBases {
		return &TypeExpr{}
	}
	if p, ok := il2Prims[r.Elem]; ok {
		return &TypeExpr{Kind: ExprPrim, Prim: p}
	}
	switch r.Elem {
	case il2cpp.ElemString:
		return &TypeExpr{Kind: ExprString}
	case il2cpp.ElemValueType, il2cpp.ElemClass:
		return s.named(r.Def, ExprNamed)
	case il2cpp.ElemGenericInst:
		e := s.named(r.Def, ExprGeneric)
		for _, a := range r.Args {
			e.Args = append(e.Args, s.expr(a, depth+1))
		}
		return e
	case il2cpp.ElemSZArray:
		return &TypeExpr{Kind: ExprArray, Elem: s.expr(r.Of, depth+1)}
	case il2cpp.ElemVar:
		return &TypeExpr{Kind: ExprVar, Var: r.Var}
	}
	return &TypeExpr{}
}
