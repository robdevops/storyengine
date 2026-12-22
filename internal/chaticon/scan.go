package chaticon

import (
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/robdevops/storyengine/internal/clr"
)

// ErrNone is code with no icon lists of the shape this package reads.
var ErrNone = errors.New("chaticon: no icon lists in the code")

// maxSteps is the most instructions the name method is followed for,
// for one icon.
const maxSteps = 1 << 14

// maxIcons caps an array's length.
const maxIcons = 1 << 12

// Lists are a game's icon lists as its code gives them: the icons
// offered at the start of each chapter, in order, by their enum values,
// and each one's sprite name, from the method that names them.
type Lists struct {
	Chapters [][]int32
	Names    map[int32]string
}

// Scan finds the icon lists in the code of d: in a type with a static
// method that takes an enum and returns a string, by a switch over the
// enum to string constants, and static fields that are arrays of that
// enum, set in the type's static constructor. Each such array is a
// chapter's list, in the order the type declares them; each icon in
// them is named by following the method for its value. Of more such
// types, the first with the most lists is taken.
func Scan(d *clr.Domain) (*Lists, error) {
	var best *Lists
	var errs []error
	for _, a := range d.Assemblies() {
		for _, t := range a.Types {
			name, enum := nameMethod(t)
			if name == nil {
				continue
			}
			l, err := listsOf(d, t, name, enum)
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", t, err))
				continue
			}
			if best == nil || len(l.Chapters) > len(best.Chapters) {
				best = l
			}
		}
	}
	if best == nil {
		return nil, errors.Join(append([]error{ErrNone}, errs...)...)
	}
	return best, nil
}

// nameMethod is t's static method that takes an enum and returns a
// string by a switch, and the enum's name; nil if it has none, or the
// enum has no arrays of it among t's static fields.
func nameMethod(t *clr.Type) (*clr.Method, *clr.TypeName) {
	for _, m := range t.Methods {
		if !m.Static() || m.Sig == nil || len(m.Sig.Params) != 1 || m.Sig.Ret == nil || m.Sig.Ret.Elem != clr.ElemString {
			continue
		}
		p := m.Sig.Params[0]
		if p.Elem != clr.ElemValueType || p.Type == nil || len(arrays(t, p.Type)) == 0 {
			continue
		}
		ins, err := m.Instructions()
		if err != nil {
			continue
		}
		sw, strs := false, 0
		for _, in := range ins {
			sw = sw || in.Op == clr.OpSwitch
			if in.Op == clr.OpLdstr {
				strs++
			}
		}
		if sw && strs > 0 {
			return m, p.Type
		}
	}
	return nil, nil
}

// arrays are t's static fields that are arrays of enum, in order.
func arrays(t *clr.Type, enum *clr.TypeName) []*clr.Field {
	var out []*clr.Field
	for _, f := range t.Fields {
		if f.Static() && f.Sig != nil && f.Sig.Elem == clr.ElemSZArray && f.Sig.Of != nil &&
			f.Sig.Of.Elem == clr.ElemValueType && sameName(f.Sig.Of.Type, enum) {
			out = append(out, f)
		}
	}
	return out
}

func sameName(x, y *clr.TypeName) bool {
	if x == nil || y == nil {
		return false
	}
	return x.String() == y.String()
}

// listsOf is the lists of type t, whose method name names enum's icons.
func listsOf(d *clr.Domain, t *clr.Type, name *clr.Method, enum *clr.TypeName) (*Lists, error) {
	et, ok := d.Resolve(enum)
	if !ok || !d.Derives(et, "System", "Enum") {
		return nil, errors.New("its icons' type is no enum of the code")
	}
	size, signed, err := enumSize(et)
	if err != nil {
		return nil, err
	}
	cctor := t.Method(".cctor")
	if cctor == nil {
		return nil, errors.New("no static constructor")
	}
	set, err := staticArrays(t.Assembly, cctor, size, signed)
	if err != nil {
		return nil, err
	}
	l := &Lists{Names: map[int32]string{}}
	for _, f := range arrays(t, enum) {
		ids, ok := set[f]
		if !ok {
			continue
		}
		l.Chapters = append(l.Chapters, ids)
		for _, id := range ids {
			if _, done := l.Names[id]; done {
				continue
			}
			s, err := follow(name, id)
			if err != nil {
				return nil, fmt.Errorf("naming icon %d: %w", id, err)
			}
			l.Names[id] = s
		}
	}
	if len(l.Chapters) == 0 {
		return nil, errors.New("no list is set in its static constructor")
	}
	return l, nil
}

// enumSize is the bytes of enum t's values, and whether they are
// signed.
func enumSize(t *clr.Type) (int, bool, error) {
	for _, f := range t.Fields {
		if f.Static() || f.Sig == nil {
			continue
		}
		switch f.Sig.Elem {
		case clr.ElemI1:
			return 1, true, nil
		case clr.ElemU1:
			return 1, false, nil
		case clr.ElemI2:
			return 2, true, nil
		case clr.ElemU2:
			return 2, false, nil
		case clr.ElemI4, clr.ElemU4:
			return 4, true, nil
		}
		break
	}
	return 0, false, errors.New("an enum of a size this package doesn't read")
}

// Opcodes the code is read with, beyond those clr names.
const (
	opLdarg3   = 0x05
	opLdloc0   = 0x06
	opLdloc3   = 0x09
	opStloc0   = 0x0a
	opStloc3   = 0x0d
	opStlocS   = 0x13
	opLdloc    = 0xfe0c
	opStloc    = 0xfe0e
	opBeqS     = 0x2e
	opBltUnS   = 0x37
	opBeq      = 0x3b
	opBltUn    = 0x44
	opConvI4   = 0x69
	opConvU4   = 0x6d
	opStelemI1 = 0x9c
	opStelemI2 = 0x9d
	opStelemI4 = 0x9e
	opStelem   = 0xa4
	opCgt      = 0xfe02
	opCgtUn    = 0xfe03
	opClt      = 0xfe04
	opCltUn    = 0xfe05
)

// array is an array the static constructor makes.
type array struct {
	items []int32
	set   []bool
}

// cval is a value on the static constructor's stack: a number, an
// array, a field token, or nothing known.
type cval struct {
	kind int // 0 unknown, 1 number, 2 array, 3 token
	n    int64
	arr  *array
	tok  uint32
}

// staticArrays are the arrays of numbers of size bytes each, signed or
// not, that the
// static constructor m of assembly a stores in its type's static
// fields, each made whole: by newarr, then either the elements one by
// one or RuntimeHelpers.InitializeArray from a field's data. An
// instruction it doesn't follow forgets the stack, so only a field set
// straight from such an array is given.
func staticArrays(a *clr.Assembly, m *clr.Method, size int, signed bool) (map[*clr.Field][]int32, error) {
	ins, err := m.Instructions()
	if err != nil {
		return nil, err
	}
	out := map[*clr.Field][]int32{}
	var st []cval
	pop := func() cval {
		if len(st) == 0 {
			return cval{}
		}
		v := st[len(st)-1]
		st = st[:len(st)-1]
		return v
	}
	for _, in := range ins {
		if n, ok := in.Int(); ok {
			st = append(st, cval{kind: 1, n: int64(n)})
			continue
		}
		switch in.Op {
		case clr.OpNop:
		case clr.OpDup:
			v := pop()
			st = append(st, v, v)
		case clr.OpPop:
			pop()
		case clr.OpNewarr:
			n := pop()
			if n.kind != 1 || n.n < 0 || n.n > maxIcons {
				st = append(st, cval{})
				continue
			}
			st = append(st, cval{kind: 2, arr: &array{items: make([]int32, n.n), set: make([]bool, n.n)}})
		case clr.OpLdtoken:
			st = append(st, cval{kind: 3, tok: in.Token()})
		case opStelemI1, opStelemI2, opStelemI4, opStelem:
			v, i, arr := pop(), pop(), pop()
			if v.kind == 1 && i.kind == 1 && arr.kind == 2 && i.n >= 0 && i.n < int64(len(arr.arr.items)) {
				arr.arr.items[i.n], arr.arr.set[i.n] = int32(v.n), true
			}
		case clr.OpCall:
			mem, ok := a.Member(in.Token())
			if !ok || !mem.Is("System.Runtime.CompilerServices", "RuntimeHelpers", "InitializeArray") {
				st = nil
				continue
			}
			tok, arr := pop(), pop()
			if tok.kind != 3 || arr.kind != 2 {
				continue
			}
			b, ok := a.FieldData(tok.tok, len(arr.arr.items)*size)
			if !ok {
				continue
			}
			for i := range arr.arr.items {
				arr.arr.items[i] = element(b[i*size:], size, signed)
				arr.arr.set[i] = true
			}
		case clr.OpStsfld:
			v := pop()
			mem, ok := a.Member(in.Token())
			f, isField := mem.Def.(*clr.Field)
			if !ok || !isField || v.kind != 2 || !whole(v.arr) {
				continue
			}
			out[f] = append([]int32(nil), v.arr.items...)
		default:
			st = nil
		}
	}
	return out, nil
}

func whole(a *array) bool {
	for _, s := range a.set {
		if !s {
			return false
		}
	}
	return true
}

// element is the value of size bytes at b, signed or not. Four bytes
// are read as the code's ldc.i4 loads them, whatever their sign.
func element(b []byte, size int, signed bool) int32 {
	switch {
	case size == 1 && signed:
		return int32(int8(b[0]))
	case size == 1:
		return int32(b[0])
	case size == 2 && signed:
		return int32(int16(binary.LittleEndian.Uint16(b)))
	case size == 2:
		return int32(binary.LittleEndian.Uint16(b))
	}
	return int32(binary.LittleEndian.Uint32(b))
}
