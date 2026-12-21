package ink

import (
	"math"
	"strconv"
)

// ValueKind is the type of a runtime value. The order is the coercion
// order of the reference runtime (ValueType.cs): a native function
// converts all its arguments to the highest kind among them.
type ValueKind uint8

// The value kinds. Lists are outside the subset New accepts.
const (
	ValInt    ValueKind = iota // a 32-bit integer; booleans are 1 and 0
	ValFloat                   // a 32-bit float
	ValString                  // a string
	ValDivert                  // a divert target: Str is its path
	ValVoid                    // the empty result of "void"
)

var valueKindNames = [...]string{
	ValInt:    "int",
	ValFloat:  "float",
	ValString: "string",
	ValDivert: "divert target",
	ValVoid:   "void",
}

func (k ValueKind) String() string {
	if int(k) < len(valueKindNames) {
		return valueKindNames[k]
	}
	return "value(" + strconv.Itoa(int(k)) + ")"
}

// Value is one runtime value: a variable's, or one on the evaluation
// stack.
type Value struct {
	Kind  ValueKind
	Int   int     // ValInt, always in the 32-bit range
	Float float32 // ValFloat
	Str   string  // ValString: the text; ValDivert: the target path

	// id stands for the reference runtime's object identity, which
	// decides whether an assignment changes a global (VariablesState.cs:
	// 216 compares by reference): a literal from the program keeps the
	// identity of its program object (a positive number), and every
	// computed value is a new object (a negative serial). Zero is none.
	id int64
}

// IntVal, FloatVal and StringVal make values for SetVar.
func IntVal(n int) Value { return Value{Kind: ValInt, Int: int(int32(n))} }

// FloatVal makes a float value.
func FloatVal(f float32) Value { return Value{Kind: ValFloat, Float: f} }

// StringVal makes a string value.
func StringVal(s string) Value { return Value{Kind: ValString, Str: s} }

// String formats the value as the reference runtime's ToString does,
// which is what "out" prints: decimal integers, .NET's general float
// format in the invariant culture (where the reference uses the
// device's culture; see formatFloat), the string itself.
func (v Value) String() string {
	switch v.Kind {
	case ValInt:
		return strconv.Itoa(v.Int)
	case ValFloat:
		return formatFloat(v.Float)
	case ValString:
		return v.Str
	case ValDivert:
		return "DivertTargetValue(" + v.Str + ")"
	}
	return ""
}

// formatFloat is .NET Framework's float.ToString() in the invariant
// culture: the "G" format, 7 significant digits. A float-to-string cast
// in the reference is invariant too (FloatValue.cs), but its "out" of a
// float uses the device's current culture (Value.cs), so a de or fr
// device would print "1,5". The port prints the invariant form for both
// on purpose, so a play does not depend on the host's locale.
func formatFloat(f float32) string {
	switch {
	case math.IsNaN(float64(f)):
		return "NaN"
	case math.IsInf(float64(f), 1):
		return "Infinity"
	case math.IsInf(float64(f), -1):
		return "-Infinity"
	case f == 0:
		return "0" // negative zero too, as .NET Framework prints it
	}
	return strconv.FormatFloat(float64(f), 'G', 7, 32)
}

// sameObject reports whether a and b stand for the same runtime object.
func sameObject(a, b Value) bool { return a.id != 0 && a.id == b.id }

// truthy is IsTruthy (Story.cs:454-469).
func truthy(v Value) bool {
	switch v.Kind {
	case ValInt:
		return v.Int != 0
	case ValFloat:
		return v.Float != 0
	case ValString:
		return v.Str != ""
	case ValDivert:
		fail("a divert target (to %s) is used as a condition", v.Str)
	}
	return false
}

// nativeArity is the number of parameters of a native function.
func nativeArity(name string) int {
	if name == "_" || name == "!" {
		return 1
	}
	return 2
}

// cast converts v up to kind k (Value.Cast in IntValue.cs, FloatValue.cs).
func cast(v Value, k ValueKind) Value {
	if v.Kind == k {
		return v
	}
	switch {
	case v.Kind == ValInt && k == ValFloat:
		return Value{Kind: ValFloat, Float: float32(v.Int)}
	case v.Kind == ValInt && k == ValString:
		return Value{Kind: ValString, Str: strconv.Itoa(v.Int)}
	case v.Kind == ValFloat && k == ValString:
		return Value{Kind: ValString, Str: formatFloat(v.Float)}
	}
	fail("cannot convert a %v to a %v", v.Kind, k)
	return Value{}
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// callNative runs a native function on its arguments, in push order
// (NativeFunctionCall.cs:80-240): every argument is converted to the
// highest kind among them, and the operation is looked up for that kind.
// The result is a new value without identity; the caller gives it one.
func callNative(name string, args []Value) Value {
	top := ValInt
	for _, a := range args {
		if a.Kind == ValVoid {
			fail("an operation on a void value")
		}
		if a.Kind > top {
			top = a.Kind
		}
	}
	vs := make([]Value, len(args))
	for i, a := range args {
		vs[i] = cast(a, top)
	}
	cannot := func() Value {
		fail("cannot perform operation %q on %v", name, top)
		return Value{}
	}
	switch top {
	case ValInt:
		x := int32(vs[0].Int)
		if len(vs) == 1 {
			switch name {
			case "_":
				return IntVal(int(-x))
			case "!":
				return IntVal(b2i(x == 0))
			}
			return cannot()
		}
		y := int32(vs[1].Int)
		var r int32
		switch name {
		case "+":
			r = x + y
		case "-":
			r = x - y
		case "*":
			r = x * y
		case "/", "%":
			if y == 0 {
				fail("division by zero")
			}
			if x == math.MinInt32 && y == -1 {
				fail("integer overflow in %q", name)
			}
			if name == "/" {
				r = x / y // Go and C# both truncate toward zero
			} else {
				r = x % y
			}
		case "==":
			r = int32(b2i(x == y))
		case ">":
			r = int32(b2i(x > y))
		case "<":
			r = int32(b2i(x < y))
		case ">=":
			r = int32(b2i(x >= y))
		case "<=":
			r = int32(b2i(x <= y))
		case "!=":
			r = int32(b2i(x != y))
		case "&&":
			r = int32(b2i(x != 0 && y != 0))
		case "||":
			r = int32(b2i(x != 0 || y != 0))
		case "MAX":
			r = max(x, y)
		case "MIN":
			r = min(x, y)
		default:
			return cannot()
		}
		return IntVal(int(r))
	case ValFloat:
		x := vs[0].Float
		if len(vs) == 1 {
			switch name {
			case "_":
				return FloatVal(0 - x)
			case "!":
				return IntVal(b2i(x == 0))
			}
			return cannot()
		}
		y := vs[1].Float
		switch name {
		case "+":
			return FloatVal(x + y)
		case "-":
			return FloatVal(x - y)
		case "*":
			return FloatVal(x * y)
		case "/":
			return FloatVal(x / y)
		case "%":
			return FloatVal(float32(math.Mod(float64(x), float64(y))))
		case "==":
			return IntVal(b2i(x == y))
		case ">":
			return IntVal(b2i(x > y))
		case "<":
			return IntVal(b2i(x < y))
		case ">=":
			return IntVal(b2i(x >= y))
		case "<=":
			return IntVal(b2i(x <= y))
		case "!=":
			return IntVal(b2i(x != y))
		case "&&":
			return IntVal(b2i(x != 0 && y != 0))
		case "||":
			return IntVal(b2i(x != 0 || y != 0))
		case "MAX":
			return FloatVal(float32(math.Max(float64(x), float64(y))))
		case "MIN":
			return FloatVal(float32(math.Min(float64(x), float64(y))))
		}
		return cannot()
	case ValString:
		if len(vs) == 2 {
			switch name {
			case "+":
				return StringVal(vs[0].Str + vs[1].Str)
			case "==":
				return IntVal(b2i(vs[0].Str == vs[1].Str))
			case "!=":
				return IntVal(b2i(vs[0].Str != vs[1].Str))
			}
		}
		return cannot()
	case ValDivert:
		if len(vs) == 2 && name == "==" {
			return IntVal(b2i(samePath(vs[0].Str, vs[1].Str)))
		}
		return cannot()
	}
	return cannot()
}

// samePath compares two divert target paths as Path.Equals does: by
// relativity and components.
func samePath(a, b string) bool {
	pa, errA := ParsePath(a)
	pb, errB := ParsePath(b)
	if errA != nil || errB != nil {
		return a == b
	}
	return pa.String() == pb.String()
}
