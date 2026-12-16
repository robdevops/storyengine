package layout

import (
	"sync"

	"github.com/robdevops/storyengine/internal/clr"
)

// CLR is a Source over the .NET assemblies of a Mono build.
func CLR(d *clr.Domain) Source { return &clrSource{d: d, types: map[*clr.Type]*clrType{}} }

type clrSource struct {
	d     *clr.Domain
	mu    sync.Mutex
	types map[*clr.Type]*clrType
}

func (s *clrSource) Lookup(asm, ns, name string) (Type, bool) {
	t, ok := s.d.Resolve(&clr.TypeName{Assembly: asm, Namespace: ns, Name: name})
	if !ok {
		return nil, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	ct, ok := s.types[t]
	if !ok {
		ct = &clrType{t: t}
		s.types[t] = ct
	}
	return ct, true
}

type clrType struct {
	t      *clr.Type
	once   sync.Once
	fields []Field
}

func (c *clrType) Name() (ns, name string) { return c.t.Full() }
func (c *clrType) Serializable() bool      { return c.t.Serializable() }
func (c *clrType) Abstract() bool          { return c.t.Abstract() }
func (c *clrType) Interface() bool         { return c.t.Interface() }

func (c *clrType) Base() (*TypeExpr, bool) {
	if c.t.Extends == nil {
		return nil, false
	}
	return expr(c.t.Extends, 0), true
}

func (c *clrType) Fields() []Field {
	c.once.Do(func() {
		for _, f := range c.t.Fields {
			c.fields = append(c.fields, Field{
				Name:           f.Name,
				Type:           expr(f.Sig, 0),
				Public:         f.Public(),
				Static:         f.Static(),
				Const:          f.Flags&clr.FieldLiteral != 0,
				ReadOnly:       f.Flags&clr.FieldInitOnly != 0,
				NotSerialized:  f.Flags&clr.FieldNotSerialized != 0,
				SerializeField: f.Has("UnityEngine", "SerializeField"),
			})
		}
	})
	return c.fields
}

// Enum is the type of an enum's instance field, value__.
func (c *clrType) Enum() (Prim, bool) {
	if c.t.Extends == nil || !c.t.Extends.Type.Is("System", "Enum") {
		return NoPrim, false
	}
	for _, f := range c.t.Fields {
		if !f.Static() && f.Sig != nil {
			if p, ok := prims[f.Sig.Elem]; ok {
				return p, true
			}
		}
	}
	return Int32, true
}

var prims = map[clr.Elem]Prim{
	clr.ElemBool: Bool, clr.ElemChar: Char, clr.ElemI1: Int8, clr.ElemU1: UInt8,
	clr.ElemI2: Int16, clr.ElemU2: UInt16, clr.ElemI4: Int32, clr.ElemU4: UInt32,
	clr.ElemI8: Int64, clr.ElemU8: UInt64, clr.ElemR4: Float32, clr.ElemR8: Float64,
}

// expr is signature s as a TypeExpr.
func expr(s *clr.Sig, depth int) *TypeExpr {
	if s == nil || depth > maxBases {
		return &TypeExpr{}
	}
	if p, ok := prims[s.Elem]; ok {
		return &TypeExpr{Kind: ExprPrim, Prim: p}
	}
	named := func(k ExprKind) *TypeExpr {
		if s.Type == nil {
			return &TypeExpr{}
		}
		ns, name := s.Type.Full()
		return &TypeExpr{Kind: k, Asm: s.Type.Assembly, Namespace: ns, Name: name}
	}
	switch s.Elem {
	case clr.ElemString:
		return &TypeExpr{Kind: ExprString}
	case clr.ElemValueType, clr.ElemClass:
		return named(ExprNamed)
	case clr.ElemGenericInst:
		e := named(ExprGeneric)
		if e.Kind == ExprGeneric {
			for _, a := range s.Args {
				e.Args = append(e.Args, expr(a, depth+1))
			}
		}
		return e
	case clr.ElemSZArray:
		return &TypeExpr{Kind: ExprArray, Elem: expr(s.Of, depth+1)}
	case clr.ElemVar:
		return &TypeExpr{Kind: ExprVar, Var: s.N}
	}
	return &TypeExpr{}
}
