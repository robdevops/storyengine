package clrvm

import (
	"fmt"
	"strconv"
	"unicode/utf8"

	"github.com/robdevops/storyengine/internal/clr"
)

// Kind is what a Value holds.
type Kind uint8

// The kinds of value.
const (
	KindNull   Kind = iota // a null reference
	KindInt                // an int32, a bool, a char or an enum
	KindFloat              // a float32
	KindString             // a string
	KindObject             // an object of a type the assemblies define
	KindArray              // a one-dimensional array
	KindHandle             // something the host made, opaque to the run
	kindStruct             // a field of a struct type the run can't hold
)

func (k Kind) String() string {
	switch k {
	case KindNull:
		return "null"
	case KindInt:
		return "int"
	case KindFloat:
		return "float"
	case KindString:
		return "string"
	case KindObject:
		return "object"
	case KindArray:
		return "array"
	case KindHandle:
		return "handle"
	}
	return "struct"
}

// Value is a value on the stack, in a local, an argument or a field. The
// zero Value is null.
type Value struct {
	k Kind
	i int32
	f float32
	s string
	o *Object
	a *Array
	h any
}

// Null is the null reference.
var Null = Value{}

// Int is an int32 value.
func Int(i int32) Value { return Value{k: KindInt, i: i} }

// Bool is a bool, as .NET holds one on the stack: 1 or 0.
func Bool(b bool) Value {
	if b {
		return Int(1)
	}
	return Int(0)
}

// Float is a float32 value.
func Float(f float32) Value { return Value{k: KindFloat, f: f} }

// String is a string value.
func String(s string) Value { return Value{k: KindString, s: s} }

// ObjectValue is a reference to o; null if o is nil.
func ObjectValue(o *Object) Value {
	if o == nil {
		return Null
	}
	return Value{k: KindObject, o: o}
}

// ArrayValue is a reference to a; null if a is nil.
func ArrayValue(a *Array) Value {
	if a == nil {
		return Null
	}
	return Value{k: KindArray, a: a}
}

// Handle is a reference to h, something the host made: the run can only
// pass it on, and give it back to the host's own calls.
func Handle(h any) Value {
	if h == nil {
		return Null
	}
	return Value{k: KindHandle, h: h}
}

// Kind is what v holds.
func (v Value) Kind() Kind { return v.k }

// IsNull reports whether v is the null reference.
func (v Value) IsNull() bool { return v.k == KindNull }

// AsInt is v's int32; false if v is not one.
func (v Value) AsInt() (int32, bool) { return v.i, v.k == KindInt }

// AsBool is v as a bool, any int but 0 being true; false if v is not an
// int.
func (v Value) AsBool() (bool, bool) { return v.i != 0, v.k == KindInt }

// AsFloat is v's float32; false if v is not one.
func (v Value) AsFloat() (float32, bool) { return v.f, v.k == KindFloat }

// AsString is v's string; false if v is not one. A null string is not.
func (v Value) AsString() (string, bool) { return v.s, v.k == KindString }

// AsObject is the object v refers to; nil if it refers to none.
func (v Value) AsObject() *Object { return v.o }

// AsArray is the array v refers to; nil if it refers to none.
func (v Value) AsArray() *Array { return v.a }

// AsHandle is what the host made that v refers to; nil if none.
func (v Value) AsHandle() any { return v.h }

// String describes v for an error: a string by its length alone.
func (v Value) String() string {
	switch v.k {
	case KindInt:
		return strconv.Itoa(int(v.i))
	case KindFloat:
		return strconv.FormatFloat(float64(v.f), 'g', -1, 32)
	case KindString:
		// A string's length, not its text, so that no error or log
		// that prints a value copies a game's text.
		return fmt.Sprintf("string of %d chars", utf8.RuneCountInString(v.s))
	case KindObject:
		return "object " + v.o.t.String()
	case KindArray:
		return fmt.Sprintf("array of %d", len(v.a.Items))
	case KindHandle:
		return fmt.Sprintf("handle %T", v.h)
	}
	return v.k.String()
}

// Object is an object of a type the assemblies define: its type and its
// fields' values, by field, its base types' included.
type Object struct {
	t      *clr.Type
	fields map[*clr.Field]Value
	order  []*clr.Field // most-derived type's first, each type's in order
}

// Type is the object's type.
func (o *Object) Type() *clr.Type { return o.t }

// Field is the object's field called name, looked for from its own type
// down through its base types; false if it has none.
func (o *Object) Field(name string) (Value, bool) {
	for _, f := range o.order {
		if f.Name == name {
			return o.fields[f], true
		}
	}
	return Null, false
}

// SetField sets the object's field called name, as Field finds it; false
// if it has none. It is for a host, between runs or in a call of its
// own, and a run that fails afterwards does not undo it.
func (o *Object) SetField(name string, v Value) bool {
	for _, f := range o.order {
		if f.Name == name {
			o.fields[f] = v
			return true
		}
	}
	return false
}

// Array is a one-dimensional array.
type Array struct {
	// Of is what the array is of, as newarr gives it.
	Of    *clr.Sig
	Items []Value
}
