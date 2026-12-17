// Package dex reads what the story engine needs of an Android app's
// compiled code, a classes.dex file: its methods, and in each the
// constants its code loads and passes on, in order. It runs nothing, and
// follows no branch: a register holds the last constant put in it. Units
// gives a method's code as it is, for package dexvm to run.
package dex

import (
	"encoding/binary"
	"errors"
	"slices"
	"unicode/utf16"
)

// ErrFormat is a file that isn't a dex file, or is damaged.
var ErrFormat = errors.New("not a dex file, or a damaged one")

// File is a dex file.
type File struct {
	b                                              []byte
	nStr, oStr, oType, nType, oMeth, nMeth, oClass uint32
	nClass, nProto, oProto, nField, oField         uint32
	spent, read                                    int // code units, and class data numbers, read: each bounded by the file's size
	strs                                           map[uint32]string
	decoded                                        int // bytes of strings decoded, bounded likewise
}

// Read reads the dex file b.
func Read(b []byte) (*File, error) {
	if len(b) < 0x70 || string(b[:4]) != "dex\n" {
		return nil, ErrFormat
	}
	f := &File{b: b, strs: map[uint32]string{}}
	f.nStr, f.oStr, f.nType, f.oType = f.u32(0x38), f.u32(0x3c), f.u32(0x40), f.u32(0x44)
	f.nMeth, f.oMeth, f.nClass, f.oClass = f.u32(0x58), f.u32(0x5c), f.u32(0x60), f.u32(0x64)
	f.nProto, f.oProto, f.nField, f.oField = f.u32(0x48), f.u32(0x4c), f.u32(0x50), f.u32(0x54)
	for _, t := range [][3]uint32{{f.nStr, f.oStr, 4}, {f.nType, f.oType, 4}, {f.nMeth, f.oMeth, 8}, {f.nClass, f.oClass, 32},
		{f.nProto, f.oProto, 12}, {f.nField, f.oField, 8}} {
		if uint64(t[0])*uint64(t[2])+uint64(t[1]) > uint64(len(b)) {
			return nil, ErrFormat
		}
	}
	return f, nil
}

func (f *File) u32(o uint32) uint32 {
	if uint64(o)+4 > uint64(len(f.b)) {
		return 0
	}
	return binary.LittleEndian.Uint32(f.b[o:])
}

func (f *File) u16(o uint32) uint32 {
	if uint64(o)+2 > uint64(len(f.b)) {
		return 0
	}
	return uint32(binary.LittleEndian.Uint16(f.b[o:]))
}

func (f *File) at(o uint32) byte {
	if uint64(o) >= uint64(len(f.b)) {
		return 0
	}
	return f.b[o]
}

// uleb reads an unsigned LEB128 number at *p, moving *p past it.
func (f *File) uleb(p *uint32) uint32 {
	var r uint32
	for s := 0; s < 35; s += 7 {
		x := f.at(*p)
		*p++
		r |= uint32(x&0x7f) << s
		if x < 0x80 {
			break
		}
	}
	return r
}

// String is string i of the file, "" if there is none: its modified
// UTF-8, each one to three bytes one UTF-16 unit, decoded. A file whose
// strings overlap past what it could hold is damaged: they are "".
func (f *File) String(i uint32) string {
	if s, ok := f.strs[i]; ok || i >= f.nStr {
		return s
	}
	p := f.u32(f.oStr + 4*i)
	f.uleb(&p)
	var u []uint16
	for c := f.at(p); c != 0 && f.decoded < 2*len(f.b); c = f.at(p) {
		f.decoded++
		switch {
		case c < 0x80:
			u, p = append(u, uint16(c)), p+1
		case c&0xe0 == 0xc0:
			u, p = append(u, uint16(c&0x1f)<<6|uint16(f.at(p+1)&0x3f)), p+2
		default:
			u, p = append(u, uint16(c&0x0f)<<12|uint16(f.at(p+1)&0x3f)<<6|uint16(f.at(p+2)&0x3f)), p+3
		}
	}
	f.strs[i] = string(utf16.Decode(u))
	return f.strs[i]
}

// Strings is every string of the file.
func (f *File) Strings() []string {
	out := make([]string, f.nStr)
	for i := range out {
		out[i] = f.String(uint32(i))
	}
	return out
}

func (f *File) typ(i uint32) string {
	if i >= f.nType {
		return ""
	}
	return f.String(f.u32(f.oType + 4*i))
}

// Type is type i's descriptor, as "Lpkg/Class;" or "I"; "" if there is
// none.
func (f *File) Type(i uint32) string { return f.typ(i) }

// method is method i's class and name, as "Lpkg/Class;->name".
func (f *File) method(i uint32) string {
	if i >= f.nMeth {
		return ""
	}
	return f.typ(f.u16(f.oMeth+8*i)) + "->" + f.String(f.u32(f.oMeth+8*i+4))
}

// MethodRef is method i's class and name, as "Lpkg/Class;->name", and
// its descriptor, as "(ILjava/lang/String;)V"; "" if there is none.
func (f *File) MethodRef(i uint32) (name, sig string) {
	if i >= f.nMeth {
		return "", ""
	}
	return f.method(i), f.proto(f.u16(f.oMeth + 8*i + 2))
}

// maxParams is the most parameters a method may have, as Java allows.
const maxParams = 255

// proto is prototype i's descriptor, as "(I)V"; "" if there is none.
func (f *File) proto(i uint32) string {
	if i >= f.nProto {
		return ""
	}
	base := f.oProto + 12*i
	sig := "("
	if p := f.u32(base + 8); p != 0 {
		n := f.u32(p)
		if n > maxParams {
			return ""
		}
		for k := range n {
			sig += f.typ(f.u16(p + 4 + 2*k))
		}
	}
	return sig + ")" + f.typ(f.u32(base+4))
}

// FieldRef is field i, as "Lpkg/Class;->name:Type"; "" if there is none.
func (f *File) FieldRef(i uint32) string {
	if i >= f.nField {
		return ""
	}
	base := f.oField + 8*i
	return f.typ(f.u16(base)) + "->" + f.String(f.u32(base+4)) + ":" + f.typ(f.u16(base+2))
}

// Method is a method with code.
type Method struct {
	Class, Name string
	Sig         string // its descriptor, as "(I)V"
	code        uint32
}

// Methods is each method with code, class by class in the file's order,
// a class's direct methods before its virtual ones: no more than the
// file names, read from no more class data than it holds.
func (f *File) Methods() []Method {
	var out []Method
	for c := uint32(0); c < f.nClass; c++ {
		base := f.oClass + 32*c
		p := f.u32(base + 24)
		if p == 0 {
			continue
		}
		cls := f.typ(f.u32(base))
		sf, inf, dm, vm := f.uleb(&p), f.uleb(&p), f.uleb(&p), f.uleb(&p)
		more := func() bool { f.read += 3; return int(p) < len(f.b) && f.read <= len(f.b) }
		for k := uint64(0); k < uint64(sf)+uint64(inf) && more(); k++ {
			f.uleb(&p)
			f.uleb(&p)
		}
		for _, n := range []uint32{dm, vm} {
			idx := uint32(0)
			for k := uint32(0); k < n && more() && len(out) < int(f.nMeth); k++ {
				idx += f.uleb(&p)
				f.uleb(&p)
				if code := f.uleb(&p); code != 0 {
					_, sig := f.MethodRef(idx)
					out = append(out, Method{Class: cls, Name: f.String(f.u32(f.oMeth + 8*idx + 4)), Sig: sig, code: code})
				}
			}
		}
	}
	return out
}

// Op is one instruction of a method's code.
type Op struct {
	At  uint32 // where it is, in 16-bit code units
	Op  byte   // its opcode
	Str string // a const-string's string
	// Call and Args are an invoke's method, as "Lpkg/Class;->name", and
	// the strings its first five arguments hold, "" where a register
	// holds none.
	Call  string
	Args  []string
	Known int // how many of Args are strings
	// Nums are the numbers those arguments hold, where HasNum says one
	// does: a const's, or an Integer.valueOf's of one, boxed.
	Nums   []int64
	HasNum []bool
	To     uint32 // an if-test's or a goto's target, in code units
	// Sig is an invoke's method's descriptor, as "(I)V"; Field is the
	// field an instance or static field op reads or writes, as
	// "Lpkg/Class;->name:Type".
	Sig, Field string
	// Lit is the number a const loads, a move moves or a /lit8 or /lit16
	// op's literal, or, for an if-test of two registers, the number the
	// second holds; HasLit says it has one. A is the register a const
	// loads, or an if-test tests first; B the register it tests second.
	// For a move, a move-result, a conversion or an arithmetic op, A is
	// the register it sets and B and C those it reads (an op/2addr reads
	// A and B).
	Lit     int64
	HasLit  bool
	A, B, C uint32
	// Cases are a switch's keys, each with where it goes, in code units.
	Cases map[int32]uint32
	// Wide is the 64 bits a const-wide loads, as a double's or a long's;
	// HasWide says it loads some.
	Wide    uint64
	HasWide bool
}

// Code is a method's code: its instructions, and the String[] arrays it
// fills, each whole, by the constants put in them.
type Code struct {
	Ops    []Op
	Arrays [][]string
}

// width is the code units an instruction takes, by opcode.
var width = func() (w [256]uint32) {
	for i := range w {
		w[i] = 1
	}
	for _, r := range [][3]uint32{{2, 2, 2}, {3, 3, 3}, {5, 5, 2}, {6, 6, 3}, {8, 8, 2}, {9, 9, 3}, {0x13, 0x13, 2}, {0x14, 0x14, 3},
		{0x15, 0x16, 2}, {0x17, 0x17, 3}, {0x18, 0x18, 5}, {0x19, 0x1a, 2}, {0x1b, 0x1b, 3}, {0x1c, 0x1c, 2}, {0x1f, 0x20, 2},
		{0x22, 0x23, 2}, {0x24, 0x26, 3}, {0x29, 0x29, 2}, {0x2a, 0x2c, 3}, {0x2d, 0x3d, 2}, {0x44, 0x6d, 2}, {0x6e, 0x72, 3},
		{0x74, 0x78, 3}, {0x90, 0xaf, 2}, {0xd0, 0xe2, 2}, {0xfa, 0xfb, 4}, {0xfc, 0xfd, 3}, {0xfe, 0xff, 2}} {
		for i := r[0]; i <= r[1]; i++ {
			w[i] = r[2]
		}
	}
	return w
}()

// value is what a register holds: a string, a number or a String[].
type value struct {
	s     string
	isStr bool
	n     int64
	isNum bool
	boxed bool // n, as an Integer.valueOf made it
	arr   []string
	set   []bool
}

// maxCode is the most code units a method is read of; a longer one is
// left unread.
const maxCode = 1 << 16

// Code reads method m's code. All the code read, from every method,
// can't be more than the file holds: past that, it is damaged.
func (f *File) Code(m Method) (Code, error) {
	size := f.u32(m.code + 12)
	start := uint64(m.code) + 16
	f.spent += int(min(size, maxCode+1))
	if m.code < 0x70 || start+2*uint64(size) > uint64(len(f.b)) || f.spent > len(f.b) || size > maxCode {
		return Code{}, ErrFormat
	}
	var c Code
	reg := map[uint32]*value{}
	var arrays []*value
	elems := int64(0) // the arrays' places, no more than the code can fill
	var boxed *value  // the Integer the op before made, for a move-result-object
	for at := uint32(0); at < size; {
		i := uint32(start) + 2*at
		op, a := f.at(i), uint32(f.at(i+1))
		n := width[op]
		if op == 0 && a != 0 { // a payload
			switch cnt := f.u16(i + 2); a {
			case 1:
				n = cnt*2 + 4
			case 2:
				n = cnt*4 + 2
			case 3:
				n = (cnt*f.u32(i+4)+1)/2 + 4
			}
			at += max(n, 1)
			continue
		}
		o := Op{At: at, Op: op}
		made := boxed
		boxed = nil
		switch {
		case op == 0x0c && made != nil: // move-result-object of an Integer.valueOf
			reg[a] = made
		case op == 0x12: // const/4
			reg[a&15] = &value{n: int64(int8(a) >> 4), isNum: true}
			o.Lit, o.HasLit, o.A = reg[a&15].n, true, a&15
		case op == 0x13: // const/16
			reg[a] = &value{n: int64(int16(f.u16(i + 2))), isNum: true}
			o.Lit, o.HasLit, o.A = reg[a].n, true, a
		case op == 0x14: // const
			reg[a] = &value{n: int64(int32(f.u32(i + 2))), isNum: true}
			o.Lit, o.HasLit, o.A = reg[a].n, true, a
		case op == 0x15: // const/high16: a resource id, say, whose low half is 0
			reg[a] = &value{n: int64(int32(f.u16(i+2)) << 16), isNum: true}
		case op >= 0x16 && op <= 0x19: // const-wide/16, /32, const-wide, /high16
			var w uint64
			switch op {
			case 0x16:
				w = uint64(int64(int16(f.u16(i + 2))))
			case 0x17:
				w = uint64(int64(int32(f.u32(i + 2))))
			case 0x18:
				w = uint64(f.u32(i+2)) | uint64(f.u32(i+6))<<32
			case 0x19:
				w = uint64(f.u16(i+2)) << 48
			}
			o.Wide, o.HasWide, o.A = w, true, a
			reg[a], reg[a+1] = nil, nil
		case op == 0x01 || op == 0x02: // move
			from, to := a>>4, a&15
			if op == 0x02 {
				from, to = f.u16(i+2), a
			}
			reg[to] = nil
			o.A, o.B = to, from
			if v := reg[from]; v != nil && v.isNum {
				reg[to], o.Lit, o.HasLit = v, v.n, true
			}
		case op == 0x2b || op == 0x2c: // packed-switch, sparse-switch
			o.A, o.Cases = a, f.cases(op, at, int32(f.u32(i+2)), size, start)
		case op == 0x1a || op == 0x1b: // const-string
			idx := f.u16(i + 2)
			if op == 0x1b {
				idx = f.u32(i + 2)
			}
			o.Str = f.String(idx)
			reg[a] = &value{s: o.Str, isStr: true}
		case op == 0x07, op == 0x08: // move-object
			from, to := a>>4, a&15
			if op == 0x08 {
				from, to = f.u16(i+2), a
			}
			reg[to] = reg[from]
		case op == 0x23: // new-array
			sz := reg[a>>4]
			reg[a&15] = nil
			if sz != nil && sz.isNum && sz.n > 0 && elems+sz.n <= int64(size) && f.typ(f.u16(i+2)) == "[Ljava/lang/String;" {
				elems += sz.n
				v := &value{arr: make([]string, sz.n), set: make([]bool, sz.n)}
				reg[a&15], arrays = v, append(arrays, v)
			}
		case op == 0x4d: // aput-object
			v, arr, ix := reg[a], reg[uint32(f.at(i+2))], reg[uint32(f.at(i+3))]
			if v != nil && v.isStr && arr != nil && arr.arr != nil && ix != nil && ix.isNum && ix.n >= 0 && ix.n < int64(len(arr.arr)) {
				arr.arr[ix.n], arr.set[ix.n] = v.s, true
			}
		case op >= 0x28 && op <= 0x2a: // goto, goto/16, goto/32: its target
			switch op {
			case 0x28:
				o.To = at + uint32(int32(int8(a)))
			case 0x29:
				o.To = at + uint32(int32(int16(f.u16(i+2))))
			default:
				o.To = at + f.u32(i+2)
			}
		case op >= 0x32 && op <= 0x3d: // if-test: its target, the second code unit, relative
			o.To = at + uint32(int32(int16(f.u16(i+2))))
			o.A = a
			if op <= 0x37 {
				o.A, o.B = a&15, a>>4
				if v := reg[a>>4]; v != nil && v.isNum {
					o.Lit, o.HasLit = v.n, true
				}
			}
		case op >= 0x6e && op <= 0x78 && op != 0x73: // invoke
			o.Call, o.Sig = f.MethodRef(f.u16(i + 2))
			var regs []uint32
			if op >= 0x74 {
				for r := range min(a, 5) {
					regs = append(regs, f.u16(i+4)+r)
				}
			} else {
				all := []uint32{uint32(f.at(i+4)) & 15, uint32(f.at(i+4)) >> 4, uint32(f.at(i+5)) & 15, uint32(f.at(i+5)) >> 4, a & 15}
				regs = all[:min(a>>4, 5)]
			}
			for _, r := range regs {
				s, n, num := "", int64(0), false
				v := reg[r]
				if v != nil && v.isStr {
					s = v.s
					o.Known++
				}
				if v != nil && (v.isNum || v.boxed) {
					n, num = v.n, true
				}
				o.Args, o.Nums, o.HasNum = append(o.Args, s), append(o.Nums, n), append(o.HasNum, num)
			}
			if o.Call == "Ljava/lang/Integer;->valueOf" && o.Sig == "(I)Ljava/lang/Integer;" && len(regs) == 1 {
				if v := reg[regs[0]]; v != nil && v.isNum {
					boxed = &value{n: v.n, boxed: true}
				}
			}
		default:
			switch {
			case op == 0x04: // move-wide
				o.A, o.B = a&15, a>>4
			case op == 0x05: // move-wide/from16
				o.A, o.B = a, f.u16(i+2)
			case op >= 0x0a && op <= 0x0c: // move-result
				o.A = a
			case op >= 0x7b && op <= 0x8f || op >= 0xb0 && op <= 0xcf: // a conversion, an op/2addr
				o.A, o.B = a&15, a>>4
			case op >= 0x90 && op <= 0xaf: // binop
				o.A, o.B, o.C = a, uint32(f.at(i+2)), uint32(f.at(i+3))
			}
			switch {
			case op >= 0xd0 && op <= 0xd7: // binop/lit16
				o.Lit, o.HasLit = int64(int16(f.u16(i+2))), true
			case op >= 0xd8 && op <= 0xe2: // binop/lit8
				o.Lit, o.HasLit = int64(int8(f.at(i+3))), true
			}
			if r, ok := dest(op, a, f.u16(i+2)); ok {
				reg[r] = nil
			}
			if op >= 0x52 && op <= 0x6d { // iget, iput, sget, sput
				o.Field = f.FieldRef(f.u16(i + 2))
			}
		}
		c.Ops = append(c.Ops, o)
		at += n
	}
	for _, v := range arrays {
		if !slices.Contains(v.set, false) {
			c.Arrays = append(c.Arrays, v.arr)
		}
	}
	return c, nil
}

// maxCases is the most cases a switch is read of.
const maxCases = 1 << 12

// cases is the keys and targets of the switch op at code unit at, whose
// payload is off code units from it, in code of size units from byte
// start; nil if its payload can't be read.
func (f *File) cases(op byte, at uint32, off int32, size uint32, start uint64) map[int32]uint32 {
	p := int64(at) + int64(off)
	if p < 0 || p+2 > int64(size) {
		return nil
	}
	b := uint32(start) + 2*uint32(p)
	n := f.u16(b + 2)
	want, w := uint32(0x100), int64(4+2*n) // the payload's ident and code units
	if op == 0x2c {
		want, w = 0x200, int64(2+4*n)
	}
	if f.u16(b) != want || n > maxCases || p+w > int64(size) {
		return nil
	}
	out := map[int32]uint32{}
	for k := range n {
		key, t := int32(f.u32(b+4))+int32(k), f.u32(b+8+4*k)
		if op == 0x2c {
			key, t = int32(f.u32(b+4+4*k)), f.u32(b+4+4*n+4*k)
		}
		out[key] = at + uint32(int32(t))
	}
	return out
}

// Units is method m's code as it is: the registers it uses, how many of
// them, the last, hold its arguments, its "this" first, and its code
// units. Like Code, all the code read can't be more than the file holds.
func (f *File) Units(m Method) (regs, ins int, units []uint16, err error) {
	size := f.u32(m.code + 12)
	start := uint64(m.code) + 16
	f.spent += int(min(size, maxCode+1))
	if m.code < 0x70 || start+2*uint64(size) > uint64(len(f.b)) || f.spent > len(f.b) || size > maxCode {
		return 0, 0, nil, ErrFormat
	}
	regs, ins = int(f.u16(m.code)), int(f.u16(m.code+2))
	if ins > regs {
		return 0, 0, nil, ErrFormat
	}
	units = make([]uint16, size)
	for k := range units {
		units[k] = uint16(f.u16(uint32(start) + 2*uint32(k)))
	}
	return regs, ins, units, nil
}

// dest is the register an instruction writes, if any, as Code tracks
// them: one it may have held a constant in is then unknown.
func dest(op byte, a, b uint32) (uint32, bool) {
	switch {
	case op == 0x01 || op == 0x04 || op == 0x20 || op == 0x21 || op >= 0x52 && op <= 0x58 ||
		op >= 0x7b && op <= 0x8f || op >= 0xb0 && op <= 0xd7:
		return a & 15, true
	case op == 0x02 || op == 0x05 || op >= 0x0a && op <= 0x0d || op >= 0x15 && op <= 0x19 || op == 0x1c || op == 0x22 ||
		op >= 0x2d && op <= 0x31 || op >= 0x44 && op <= 0x4a || op >= 0x60 && op <= 0x66 || op >= 0x90 && op <= 0xaf || op >= 0xd8 && op <= 0xe2:
		return a, true
	case op == 0x03 || op == 0x06 || op == 0x09:
		return b, true
	}
	return 0, false
}
