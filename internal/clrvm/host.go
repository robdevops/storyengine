package clrvm

import (
	"strings"

	"github.com/robdevops/storyengine/internal/clr"
)

// Ref names a method, a constructor or a field, as a host looks it up:
// by its type and its signature as declared, so that overloads differ.
type Ref struct {
	// Type is the declaring type's full name, "Namespace.Outer/Inner",
	// with a generic type's arity ("List`1") but not its arguments; for
	// an array's methods, the array type ("string[]").
	Type string
	// Name is the member's name: ".ctor" for a constructor.
	Name string
	// Sig is a method's parameters and result, "(int,string)void", or a
	// field's type, as the declaration gives them: a type's own type
	// parameters written !0, !1, a method's !!0.
	Sig string
}

// String is r as a host's table keys it: "Type::Name(params)result",
// or "Type::Name:type" for a field.
func (r Ref) String() string {
	if strings.HasPrefix(r.Sig, "(") {
		return r.Type + "::" + r.Name + r.Sig
	}
	return r.Type + "::" + r.Name + ":" + r.Sig
}

// methodSig is the Sig of a method of signature s.
func methodSig(s *clr.MethodSig) string {
	var b strings.Builder
	b.WriteByte('(')
	for i, p := range s.Params {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(p.String())
	}
	b.WriteByte(')')
	b.WriteString(s.Ret.String())
	return b.String()
}

// ownerName is the Type of a Ref to a member of owner.
func ownerName(owner *clr.Sig) string {
	if owner == nil {
		return ""
	}
	if owner.Type != nil && (owner.Elem == clr.ElemClass || owner.Elem == clr.ElemValueType || owner.Elem == clr.ElemGenericInst) {
		return owner.Type.String()
	}
	return owner.String()
}

// RefOf is the Ref of member m, as a token gives it.
func RefOf(m *clr.Member) Ref {
	r := Ref{Type: ownerName(m.Owner), Name: m.Name}
	switch {
	case m.Method != nil:
		r.Sig = methodSig(m.Method)
	case m.Field != nil:
		r.Sig = m.Field.String()
	}
	return r
}

// MethodRef is the Ref of a method an assembly defines.
func MethodRef(m *clr.Method) Ref {
	return Ref{Type: m.Type.String(), Name: m.Name, Sig: methodSig(m.Sig)}
}

// FieldRef is the Ref of a field an assembly defines.
func FieldRef(f *clr.Field) Ref {
	return Ref{Type: f.Type.String(), Name: f.Name, Sig: f.Sig.String()}
}

// Call is a call a host does: of a method, or of a constructor by newobj.
type Call struct {
	// Ref is the method called: for a virtual call, the one the code
	// names, or the override the object's type has, where it has one.
	Ref Ref
	// Member is the method as the call's token gives it: with its
	// declaring type's type arguments (Member.Owner) and its own
	// (Member.Args) where generic. Nil for a method the run calls on its
	// own, as an override.
	Member *clr.Member
	// Method is the method, when an assembly of the domain defines it.
	Method *clr.Method
	// New is set for newobj: there is no This, and the result is the new
	// object.
	New bool
	// This is the object an instance method is called on; null for a
	// static one.
	This Value
	// Args are the call's arguments, after This.
	Args []Value
}

// Func does a call for the host. Its result is the method's, ignored for
// one that returns nothing; an error fails the run.
type Func func(vm *VM, c *Call) (Value, error)

// Host is what a run reaches beyond the code it runs. Every call, a
// constructor's by newobj included, is first looked up in the host,
// which can so stand in for a method an assembly defines; a call the
// host doesn't do runs the method's own code, if an assembly of the
// domain defines it, and fails the run if not. A Host's own effects are
// its own to keep or drop when a run fails: the run undoes only its own.
type Host interface {
	// Method is the function that does method r; false for none.
	Method(r Ref) (Func, bool)
	// Static is the value of static field r of a type no assembly of
	// the domain defines, as ldsfld loads it; false for none.
	Static(r Ref) (Value, bool)
}

// Table is a Host of fixed functions and values, keyed by Ref.String().
type Table struct {
	Methods map[string]Func
	Statics map[string]Value
}

// Method is the function t has for r.
func (t *Table) Method(r Ref) (Func, bool) {
	f, ok := t.Methods[r.String()]
	return f, ok
}

// Static is the value t has for r.
func (t *Table) Static(r Ref) (Value, bool) {
	v, ok := t.Statics[r.String()]
	return v, ok
}
