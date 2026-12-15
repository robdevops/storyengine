// Package dextest writes small dex files for tests: strings, and classes
// whose methods hold code written by hand, as dex.Read reads them.
package dextest

import (
	"encoding/binary"
	"slices"
)

// File is a dex file being written.
type File struct {
	strs    []string
	types   []uint32    // string index of each type
	methods [][2]uint32 // type index, name index
	classes []class
}

type class struct {
	typ   uint32
	codes []code
}

type code struct {
	method uint32
	insns  []uint16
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

// Method is the index of method name of class cls.
func (f *File) Method(cls, name string) uint16 {
	m := [2]uint32{uint32(f.Type(cls)), uint32(f.Str(name))}
	if i := slices.Index(f.methods, m); i >= 0 {
		return uint16(i)
	}
	f.methods = append(f.methods, m)
	return uint16(len(f.methods) - 1)
}

// Code adds method name to class cls, with insns as its code.
func (f *File) Code(cls, name string, insns ...uint16) {
	m, t := uint32(f.Method(cls, name)), uint32(f.Type(cls))
	i := slices.IndexFunc(f.classes, func(c class) bool { return c.typ == t })
	if i < 0 {
		f.classes, i = append(f.classes, class{typ: t}), len(f.classes)
	}
	f.classes[i].codes = append(f.classes[i].codes, code{m, insns})
}

// Bytes is the dex file.
func (f *File) Bytes() []byte {
	le := binary.LittleEndian
	oStr := uint32(0x70)
	oType := oStr + 4*uint32(len(f.strs))
	oMeth := oType + 4*uint32(len(f.types))
	oClass := oMeth + 8*uint32(len(f.methods))
	b := make([]byte, oClass+32*uint32(len(f.classes)))
	copy(b, "dex\n035\x00")
	for i, v := range []uint32{uint32(len(f.strs)), oStr, uint32(len(f.types)), oType, 0, 0, 0, 0, uint32(len(f.methods)), oMeth, uint32(len(f.classes)), oClass} {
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
	for i, m := range f.methods {
		le.PutUint16(b[oMeth+8*uint32(i):], uint16(m[0]))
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
			le.PutUint16(hdr, 16) // registers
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
