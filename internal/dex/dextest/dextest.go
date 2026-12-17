// Package dextest writes small dex files for tests: strings, and classes
// whose methods hold code written by hand, as dex.Read reads them.
package dextest

import (
	"encoding/binary"
	"math"
	"slices"
)

// File is a dex file being written.
type File struct {
	strs    []string
	types   []uint32    // string index of each type
	protos  []proto     // each method's descriptor
	methods [][3]uint32 // type index, name index, proto index
	fields  [][3]uint32 // class's type index, name index, type index
	classes []class
}

// proto is a method's descriptor: its return type and parameters, by
// type index.
type proto struct {
	ret    uint32
	params []uint32
}

type class struct {
	typ   uint32
	codes []code
}

type code struct {
	method    uint32
	regs, ins uint16
	insns     []uint16
}

// Str is string s's index, added if new.
func (f *File) Str(s string) uint16 {
	if i := slices.Index(f.strs, s); i >= 0 {
		return uint16(i)
	}
	f.strs = append(f.strs, s)
	return uint16(len(f.strs) - 1)
}

// Type is the index of the type named desc, as "Lpkg/Class;".
func (f *File) Type(desc string) uint16 {
	s := uint32(f.Str(desc))
	if i := slices.Index(f.types, s); i >= 0 {
		return uint16(i)
	}
	f.types = append(f.types, s)
	return uint16(len(f.types) - 1)
}

// Method is the index of method name of class cls, taking nothing and
// returning nothing, "()V".
func (f *File) Method(cls, name string) uint16 { return f.MethodSig(cls, name, "V") }

// MethodSig is the index of method name of class cls returning type ret
// and taking params, each a type's descriptor, as "I" or
// "Ljava/lang/String;".
func (f *File) MethodSig(cls, name, ret string, params ...string) uint16 {
	pr := proto{ret: uint32(f.Type(ret))}
	for _, p := range params {
		pr.params = append(pr.params, uint32(f.Type(p)))
	}
	k := slices.IndexFunc(f.protos, func(x proto) bool { return x.ret == pr.ret && slices.Equal(x.params, pr.params) })
	if k < 0 {
		f.protos, k = append(f.protos, pr), len(f.protos)
	}
	m := [3]uint32{uint32(f.Type(cls)), uint32(f.Str(name)), uint32(k)}
	if i := slices.Index(f.methods, m); i >= 0 {
		return uint16(i)
	}
	f.methods = append(f.methods, m)
	return uint16(len(f.methods) - 1)
}

// Field is the index of field name, of type typ, of class cls.
func (f *File) Field(cls, name, typ string) uint16 {
	x := [3]uint32{uint32(f.Type(cls)), uint32(f.Str(name)), uint32(f.Type(typ))}
	if i := slices.Index(f.fields, x); i >= 0 {
		return uint16(i)
	}
	f.fields = append(f.fields, x)
	return uint16(len(f.fields) - 1)
}

// Code adds method name to class cls, with insns as its code, in 16
// registers, taking nothing.
func (f *File) Code(cls, name string, insns ...uint16) {
	f.CodeOf(f.Method(cls, name), 16, 0, insns...)
}

// CodeOf adds the code of method m, of the class it is of: insns, in
// regs registers, the last ins of them its arguments, "this" first.
func (f *File) CodeOf(m uint16, regs, ins uint16, insns ...uint16) {
	t := f.methods[m][0]
	i := slices.IndexFunc(f.classes, func(c class) bool { return c.typ == t })
	if i < 0 {
		f.classes, i = append(f.classes, class{typ: t}), len(f.classes)
	}
	f.classes[i].codes = append(f.classes[i].codes, code{uint32(m), regs, ins, insns})
}

// Bytes is the dex file.
func (f *File) Bytes() []byte {
	le := binary.LittleEndian
	oStr := uint32(0x70)
	oType := oStr + 4*uint32(len(f.strs))
	oProto := oType + 4*uint32(len(f.types))
	oField := oProto + 12*uint32(len(f.protos))
	oMeth := oField + 8*uint32(len(f.fields))
	oClass := oMeth + 8*uint32(len(f.methods))
	b := make([]byte, oClass+32*uint32(len(f.classes)))
	copy(b, "dex\n035\x00")
	for i, v := range []uint32{uint32(len(f.strs)), oStr, uint32(len(f.types)), oType, uint32(len(f.protos)), oProto,
		uint32(len(f.fields)), oField, uint32(len(f.methods)), oMeth, uint32(len(f.classes)), oClass} {
		le.PutUint32(b[0x38+4*i:], v)
	}
	uleb := func(v uint32) {
		for v >= 0x80 {
			b = append(b, byte(v)|0x80)
			v >>= 7
		}
		b = append(b, byte(v))
	}
	for i, s := range f.strs { // as UTF-8: the tests' strings need no more
		le.PutUint32(b[oStr+4*uint32(i):], uint32(len(b)))
		uleb(uint32(len(s)))
		b = append(append(b, s...), 0)
	}
	for i, t := range f.types {
		le.PutUint32(b[oType+4*uint32(i):], t)
	}
	for i, p := range f.protos {
		le.PutUint32(b[oProto+12*uint32(i)+4:], p.ret)
		if len(p.params) > 0 {
			for len(b)%4 != 0 {
				b = append(b, 0)
			}
			le.PutUint32(b[oProto+12*uint32(i)+8:], uint32(len(b)))
			b = le.AppendUint32(b, uint32(len(p.params)))
			for _, t := range p.params {
				b = le.AppendUint16(b, uint16(t))
			}
		}
	}
	for i, x := range f.fields {
		le.PutUint16(b[oField+8*uint32(i):], uint16(x[0]))
		le.PutUint16(b[oField+8*uint32(i)+2:], uint16(x[2]))
		le.PutUint32(b[oField+8*uint32(i)+4:], x[1])
	}
	for i, m := range f.methods {
		le.PutUint16(b[oMeth+8*uint32(i):], uint16(m[0]))
		le.PutUint16(b[oMeth+8*uint32(i)+2:], uint16(m[2]))
		le.PutUint32(b[oMeth+8*uint32(i)+4:], m[1])
	}
	for ci, c := range f.classes {
		var offs []uint32
		for _, cd := range c.codes {
			for len(b)%4 != 0 {
				b = append(b, 0)
			}
			offs = append(offs, uint32(len(b)))
			hdr := make([]byte, 16)
			le.PutUint16(hdr, cd.regs)
			le.PutUint16(hdr[2:], cd.ins)
			le.PutUint32(hdr[12:], uint32(len(cd.insns)))
			b = append(b, hdr...)
			for _, u := range cd.insns {
				b = le.AppendUint16(b, u)
			}
		}
		base := oClass + 32*uint32(ci)
		le.PutUint32(b[base:], c.typ)
		le.PutUint32(b[base+8:], 0xffffffff)
		le.PutUint32(b[base+24:], uint32(len(b)))
		uleb(0)
		uleb(0)
		uleb(uint32(len(c.codes))) // all direct, in order
		uleb(0)
		prev := uint32(0)
		for k, cd := range c.codes {
			uleb(cd.method - prev)
			prev = cd.method
			uleb(1)
			uleb(offs[k])
		}
	}
	return b
}

// The instructions the tests use, by register and index.

// ConstString is const-string vA, string s.
func ConstString(a uint8, s uint16) []uint16 { return []uint16{0x1a | uint16(a)<<8, s} }

// Const16 is const/16 vA, n.
func Const16(a uint8, n int16) []uint16 { return []uint16{0x13 | uint16(a)<<8, uint16(n)} }

// Const4 is const/4 vA, n.
func Const4(a uint8, n int8) []uint16 { return []uint16{0x12 | uint16(a&15)<<8 | uint16(n&15)<<12} }

// NewArray is new-array vA, vSize, type t.
func NewArray(a, size uint8, t uint16) []uint16 {
	return []uint16{0x23 | uint16(a&15)<<8 | uint16(size&15)<<12, t}
}

// AputObject is aput-object vV, vArr, vIndex.
func AputObject(v, arr, index uint8) []uint16 {
	return []uint16{0x4d | uint16(v)<<8, uint16(arr) | uint16(index)<<8}
}

// Invoke is invoke-virtual of method m with registers regs, at most 4.
func Invoke(m uint16, regs ...uint8) []uint16 {
	r := [4]uint16{}
	for i, x := range regs {
		r[i] = uint16(x & 15)
	}
	return []uint16{0x6e | uint16(len(regs))<<12, m, r[0] | r[1]<<4 | r[2]<<8 | r[3]<<12}
}

// InvokeStatic is invoke-static of method m with registers regs, at
// most 4.
func InvokeStatic(m uint16, regs ...uint8) []uint16 {
	in := Invoke(m, regs...)
	in[0] = in[0]&^0xff | 0x71
	return in
}

// IgetObject is iget-object vA, vObj, field x; IputObject the same,
// iput-object.
func IgetObject(a, obj uint8, x uint16) []uint16 {
	return []uint16{0x54 | uint16(a&15)<<8 | uint16(obj&15)<<12, x}
}

// IputObject is iput-object vA, vObj, field x.
func IputObject(a, obj uint8, x uint16) []uint16 {
	return []uint16{0x5b | uint16(a&15)<<8 | uint16(obj&15)<<12, x}
}

// Op is an instruction of one code unit, opcode op, its byte after it a.
func Op(op, a uint8) []uint16 { return []uint16{uint16(op) | uint16(a)<<8} }

// Op2 is an instruction of two code units: opcode op, a, then b.
func Op2(op, a uint8, b uint16) []uint16 { return []uint16{uint16(op) | uint16(a)<<8, b} }

// Binop is an instruction vAA, vBB, vCC of opcode op, add-int say.
func Binop(op, a, b, c uint8) []uint16 {
	return []uint16{uint16(op) | uint16(a)<<8, uint16(b) | uint16(c)<<8}
}

// MoveResult is move-result-object vA.
func MoveResult(a uint8) []uint16 { return []uint16{0x0c | uint16(a)<<8} }

// IfEqz is if-eqz vA, by off code units; IfNez the same, if-nez.
func IfEqz(a uint8, off int16) []uint16 { return []uint16{0x38 | uint16(a)<<8, uint16(off)} }

// IfNez is if-nez vA, by off code units.
func IfNez(a uint8, off int16) []uint16 { return []uint16{0x39 | uint16(a)<<8, uint16(off)} }

// Goto is goto, by off code units.
func Goto(off int8) []uint16 { return []uint16{0x28 | uint16(uint8(off))<<8} }

// MoveResultValue is move-result vA.
func MoveResultValue(a uint8) []uint16 { return []uint16{0x0a | uint16(a)<<8} }

// ReturnObject is return-object vA.
func ReturnObject(a uint8) []uint16 { return []uint16{0x11 | uint16(a)<<8} }

// ReturnVoid is return-void.
func ReturnVoid() []uint16 { return []uint16{0x0e} }

// Join is the instructions given, one after another.
func Join(insns ...[]uint16) []uint16 {
	var out []uint16
	for _, i := range insns {
		out = append(out, i...)
	}
	return out
}

// Const is const vA, n, of 32 bits.
func Const(a uint8, n int32) []uint16 {
	return []uint16{0x14 | uint16(a)<<8, uint16(uint32(n)), uint16(uint32(n) >> 16)}
}

// If2 is if-test op of vA and vB, if-ne say, by off code units.
func If2(op, a, b uint8, off int16) []uint16 {
	return []uint16{uint16(op) | uint16(a&15)<<8 | uint16(b&15)<<12, uint16(off)}
}

// Lit8 is op vA, vB, lit, an op of a literal of 8 bits, mul-int/lit8
// say.
func Lit8(op, a, b uint8, lit int8) []uint16 {
	return []uint16{uint16(op) | uint16(a)<<8, uint16(b) | uint16(uint8(lit))<<8}
}

// FieldOp is instance field op op vA, vObj, field x, iput-boolean say.
func FieldOp(op, a, obj uint8, x uint16) []uint16 {
	return []uint16{uint16(op) | uint16(a&15)<<8 | uint16(obj&15)<<12, x}
}

// Switch is a packed-switch, if sparse is false, else a sparse-switch,
// of vA, to its payload off code units on.
func Switch(sparse bool, a uint8, off int32) []uint16 {
	op := uint16(0x2b)
	if sparse {
		op = 0x2c
	}
	return []uint16{op | uint16(a)<<8, uint16(uint32(off)), uint16(uint32(off) >> 16)}
}

// SwitchPayload is a switch's payload: for each key, where it goes, in
// code units from the switch; keys in order. Packed, the keys are first
// and on.
func SwitchPayload(sparse bool, keys []int32, to []int32) []uint16 {
	word := func(out []uint16, v int32) []uint16 { return append(out, uint16(uint32(v)), uint16(uint32(v)>>16)) }
	if !sparse {
		out := word([]uint16{0x0100, uint16(len(to))}, keys[0])
		for _, t := range to {
			out = word(out, t)
		}
		return out
	}
	out := []uint16{0x0200, uint16(len(keys))}
	for _, k := range keys {
		out = word(out, k)
	}
	for _, t := range to {
		out = word(out, t)
	}
	return out
}

// ConstWide is const-wide/high16 vA, of a double whose low 48 bits are
// 0, as 1.5, 4 or 120.
func ConstWide(a uint8, d float64) []uint16 {
	return []uint16{0x19 | uint16(a)<<8, uint16(math.Float64bits(d) >> 48)}
}

// Op12 is op vA, vB of one code unit, both registers of 4 bits:
// int-to-double or add-double/2addr, say.
func Op12(op, a, b uint8) []uint16 {
	return []uint16{uint16(op) | uint16(a&15)<<8 | uint16(b&15)<<12}
}
