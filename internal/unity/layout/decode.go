package layout

import (
	"encoding/binary"
	"math"

	"github.com/robdevops/storyengine/internal/unity"
)

// Value is decoded data: a bool, number, string, reference, list or
// struct, as its Kind says.
type Value struct {
	Kind Kind
	// Type is its node's: the full name of its class, struct or enum.
	Type   string
	Bool   bool
	Int    int64
	Uint   uint64
	Float  float64
	String string
	PPtr   unity.PPtr
	Items  []Value
	Fields []Entry
}

// Entry is a struct's field and its value.
type Entry struct {
	Name  string
	Value Value
}

// Field is the struct's field called name.
func (v Value) Field(name string) (Value, bool) {
	for _, f := range v.Fields {
		if f.Name == name {
			return f.Value, true
		}
	}
	return Value{}, false
}

// Get is the value at the path of field names from v.
func (v Value) Get(path ...string) (Value, bool) {
	for _, p := range path {
		var ok bool
		if v, ok = v.Field(p); !ok {
			return Value{}, false
		}
	}
	return v, true
}

// Decode decodes b, little-endian, by layout n. b starts at a multiple of
// 4 from the start of its object, as a script's fields do, and is used
// exactly: data left over or too short is ErrFormat. Unity leaves out
// the padding at the end of an object, so an alignment at the end of b
// needs none.
func Decode(n *Node, b []byte) (Value, error) {
	d := decoder{b: b, budget: MaxValues}
	v := d.value(n, 0)
	if d.err == nil && d.p != len(b) {
		return Value{}, errorf("%d bytes left over", len(b)-d.p)
	}
	if d.err != nil {
		return Value{}, d.err
	}
	return v, nil
}

type decoder struct {
	b      []byte
	p      int
	budget int
	empty  int // items read of lists of types that take no bytes
	err    error
}

func (d *decoder) fail(format string, args ...any) {
	if d.err == nil {
		d.err = errorf(format, args...)
	}
}

func (d *decoder) take(n int) []byte {
	if d.err != nil {
		return nil
	}
	if n < 0 || n > len(d.b)-d.p {
		d.fail("data ends early")
		return nil
	}
	d.p += n
	return d.b[d.p-n : d.p]
}

func (d *decoder) align() {
	if r := d.p % 4; r != 0 && d.err == nil {
		d.p = min(d.p+4-r, len(d.b))
	}
}

// count reads the length of a list or string of items of at least each
// bytes.
func (d *decoder) count(each int) int {
	b := d.take(4)
	if b == nil {
		return 0
	}
	n := int32(binary.LittleEndian.Uint32(b))
	if n < 0 || each > 0 && int(n) > (len(d.b)-d.p)/each {
		d.fail("a length of %d", n)
		return 0
	}
	return int(n)
}

// maxEmpty is the most items of types that take no bytes that lists in
// one decode may hold, so that a few lengths can't make a great many
// values.
const maxEmpty = 1 << 16

// depthLimit bounds nesting beyond what Layouts makes: a list and a
// struct for each of MaxDepth levels below the script's own fields, then
// in the deepest a list of an engine struct that holds a list of structs
// of numbers (an AnimationCurve's keys), five more.
const depthLimit = 2*MaxDepth + 5

func (d *decoder) value(n *Node, depth int) Value {
	if d.budget--; d.budget < 0 {
		d.fail("more than %d values", MaxValues)
	}
	if depth > depthLimit {
		d.fail("nested too deep")
	}
	if n == nil || d.err != nil {
		return Value{}
	}
	v := Value{Kind: n.Kind, Type: n.Type}
	switch n.Kind {
	case KindBool, KindInt, KindUint, KindFloat:
		d.prim(n.Prim, &v)
	case KindString:
		v.String = string(d.take(d.count(1)))
		d.align()
	case KindPPtr:
		if b := d.take(12); b != nil {
			v.PPtr = unity.PPtr{FileID: int32(binary.LittleEndian.Uint32(b)), PathID: int64(binary.LittleEndian.Uint64(b[4:]))}
		}
	case KindList:
		if n.Elem == nil {
			d.fail("a list of nothing")
			break
		}
		least := n.Elem.least()
		c := d.count(least)
		switch {
		case c > d.budget:
			d.fail("more than %d values", MaxValues)
		case least == 0 && c > maxEmpty-d.empty:
			d.fail("more than %d items that take no bytes", maxEmpty)
		case d.err == nil && c > 0:
			if least == 0 {
				d.empty += c
			}
			v.Items = make([]Value, 0, c)
		}
		for i := 0; i < c && d.err == nil; i++ {
			v.Items = append(v.Items, d.value(n.Elem, depth+1))
		}
		d.align()
	case KindStruct:
		v.Fields = make([]Entry, 0, len(n.Fields))
		for _, m := range n.Fields {
			v.Fields = append(v.Fields, Entry{m.Name, d.value(m.Node, depth+1)})
			if m.Align {
				d.align()
			}
		}
	default:
		d.fail("node of kind %d", n.Kind)
	}
	return v
}

// least is the fewest bytes n's data can take. A struct's is worked out
// by Layouts; one made otherwise counts as taking none.
func (n *Node) least() int {
	switch n.Kind {
	case KindBool, KindInt, KindUint, KindFloat:
		return n.Prim.Size()
	case KindString, KindList:
		return 4
	case KindPPtr:
		return 12
	}
	return n.min
}

func (d *decoder) prim(p Prim, v *Value) {
	b := d.take(p.Size())
	if b == nil {
		if d.err == nil {
			d.fail("no size for type %d", p)
		}
		return
	}
	le := binary.LittleEndian
	switch p {
	case Bool:
		v.Bool = b[0] != 0
	case Int8:
		v.Int = int64(int8(b[0]))
	case UInt8:
		v.Uint = uint64(b[0])
	case Int16:
		v.Int = int64(int16(le.Uint16(b)))
	case UInt16, Char:
		v.Uint = uint64(le.Uint16(b))
	case Int32:
		v.Int = int64(int32(le.Uint32(b)))
	case UInt32:
		v.Uint = uint64(le.Uint32(b))
	case Int64:
		v.Int = int64(le.Uint64(b))
	case UInt64:
		v.Uint = le.Uint64(b)
	case Float32:
		v.Float = float64(math.Float32frombits(le.Uint32(b)))
	case Float64:
		v.Float = math.Float64frombits(le.Uint64(b))
	}
}
