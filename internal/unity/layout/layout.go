// Package layout reads what the story engine needs of a Unity script's
// saved fields: which of a class's fields Unity saves, in what order and
// form, as each version of Unity does, worked out from the class's
// description, and the
// script's data decoded by them. A Source describes the classes: a .NET
// Domain for a Mono build, through CLR; another kind of build can give
// its own. Data is read only if its layout uses every byte of it, so a
// wrong layout never gives half-right values.
package layout

import (
	"errors"
	"fmt"
	"strconv"
)

// ErrFormat is data that its layout doesn't fit, or a layout that can't
// be worked out, as when a class it needs is missing.
var ErrFormat = errors.New("Unity script data that doesn't fit its layout")

const (
	// MaxDepth is how deep Unity 2019 nests the saved classes and structs
	// a script holds; any deeper are left out.
	MaxDepth = 7
	// MaxValues is the most values one decode may give.
	MaxValues = 1000000
	maxNodes  = 1 << 16 // nodes of the layouts one Layouts makes
	maxBases  = 32      // base types a class may have
)

// Prim is a primitive type.
type Prim uint8

// The primitive types.
const (
	NoPrim Prim = iota
	Bool
	Char
	Int8
	UInt8
	Int16
	UInt16
	Int32
	UInt32
	Int64
	UInt64
	Float32
	Float64
)

var primSizes = [...]int{NoPrim: 0, Bool: 1, Char: 2, Int8: 1, UInt8: 1, Int16: 2, UInt16: 2,
	Int32: 4, UInt32: 4, Int64: 8, UInt64: 8, Float32: 4, Float64: 8}

// Size is the bytes p takes; 0 for NoPrim.
func (p Prim) Size() int {
	if int(p) < len(primSizes) {
		return primSizes[p]
	}
	return 0
}

// ExprKind is the kind of a TypeExpr.
type ExprKind uint8

// The kinds of type expression.
const (
	// ExprOther is a type Unity never saves: object, a pointer,
	// an array of more than one dimension and the like.
	ExprOther ExprKind = iota
	ExprPrim
	ExprString
	// ExprNamed is a class, struct or enum.
	ExprNamed
	// ExprArray is a one-dimensional array of Elem.
	ExprArray
	// ExprGeneric is a generic type given Args.
	ExprGeneric
	// ExprVar is the Var'th type parameter of the type that holds it.
	ExprVar
)

// TypeExpr is a type as a field or a base type gives it.
type TypeExpr struct {
	Kind ExprKind
	Prim Prim
	// Asm names the defining assembly of a named or generic
	// type, as the reference gives it; Namespace and Name are the type's,
	// nested types written "Outer/Inner".
	Asm, Namespace, Name string
	Elem                 *TypeExpr
	Args                 []*TypeExpr
	Var                  int
}

// Is reports whether e names type name of namespace ns.
func (e *TypeExpr) Is(ns, name string) bool {
	return e != nil && (e.Kind == ExprNamed || e.Kind == ExprGeneric) && e.Namespace == ns && e.Name == name
}

func (e *TypeExpr) String() string {
	if e == nil {
		return "?"
	}
	switch e.Kind {
	case ExprPrim:
		return "prim" + strconv.Itoa(int(e.Prim))
	case ExprString:
		return "string"
	case ExprNamed:
		return fullName(e.Namespace, e.Name)
	case ExprArray:
		return e.Elem.String() + "[]"
	case ExprGeneric:
		s := fullName(e.Namespace, e.Name) + "<"
		for i, a := range e.Args {
			if i > 0 {
				s += ","
			}
			s += a.String()
		}
		return s + ">"
	case ExprVar:
		return "!" + strconv.Itoa(e.Var)
	}
	return "other"
}

func fullName(ns, name string) string {
	if ns == "" {
		return name
	}
	return ns + "." + name
}

// Field is a field of a type, with what decides whether Unity saves it.
type Field struct {
	Name string
	Type *TypeExpr
	// Public, Static, Const (a literal), ReadOnly (init-only) and
	// NotSerialized are the field's flags.
	Public, Static, Const, ReadOnly, NotSerialized bool
	// SerializeField is whether it has UnityEngine.SerializeField.
	SerializeField bool
}

// Type is a class, struct, enum or interface a Source describes. Types
// must be comparable, as pointers are, and a Source gives the same value
// for the same type each time.
type Type interface {
	// Name is the type's namespace and name, nested types written
	// "Outer/Inner".
	Name() (ns, name string)
	// Base is the type's base type; false if it has none.
	Base() (*TypeExpr, bool)
	// Fields are the type's own fields, in the order it declares them.
	Fields() []Field
	// Enum is the underlying type of an enum; false if it isn't one.
	Enum() (Prim, bool)
	Serializable() bool
	Abstract() bool
	Interface() bool
}

// Source finds types.
type Source interface {
	// Lookup is type name of namespace ns, nested types written
	// "Outer/Inner", defined in or forwarded from assembly asm.
	Lookup(asm, ns, name string) (Type, bool)
}

func errorf(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{ErrFormat}, args...)...)
}
