// Package screen reads and runs a screen of an Android app's own, an
// activity a button opens, as the app shows it: which button opens it,
// the layout it shows, and what its code sets on that layout's views as
// it opens, by the story's variables. It runs the screen's onCreate and
// onResume with a small model of the calls they make (Android's and
// Java's own, and the app's own by their shapes), following both ways
// of a test it can't decide, and says which of the story's variables
// each picture it sets depends on. Package dexvm, by contrast, runs a
// method exactly or not at all.
package screen

import (
	"strings"

	"github.com/robdevops/storyengine/internal/dex"
)

// op is an instruction, decoded.
type op struct {
	at       int // where it is, in code units
	op       byte
	a, b, c  int
	lit      int64
	ref      string // the string, type or field it names
	call     string // an invoke's method, "Lpkg/Class;->name"
	proto    string // and its descriptor, "(I)V"
	regs     []int  // an invoke's registers
	to       int    // a branch's target, in code units
	cases    [][2]int64
	wr, wide int // the register an op not modelled writes, +1; wide if its pair
}

// method is a method's code, decoded.
type method struct {
	regs, ins int
	ops       []op
	at        map[int]int // each op's index, by where it is
}

// maxUnits is the most code units a method is read of.
const maxUnits = 1 << 15

// decode decodes method m of f.
func decode(f *dex.File, m dex.Method) (*method, error) {
	regs, ins, units, err := f.Units(m)
	if err != nil {
		return nil, err
	}
	if len(units) > maxUnits {
		return nil, dex.ErrFormat
	}
	out := &method{regs: regs, ins: ins, at: map[int]int{}}
	u := func(i int) int {
		if i < len(units) {
			return int(units[i])
		}
		return 0
	}
	s16 := func(i int) int64 { return int64(int16(u(i))) }
	s32 := func(i int) int64 { return int64(int32(uint32(u(i)) | uint32(u(i+1))<<16)) }
	for at := 0; at < len(units); {
		w := units[at]
		o := op{at: at, op: byte(w)}
		a := int(w >> 8)
		n := width[o.op]
		if o.op == 0 && a != 0 { // a payload
			switch a {
			case 1:
				n = u(at+1)*2 + 4
			case 2:
				n = u(at+1)*4 + 2
			case 3:
				n = (u(at+1)*(u(at+2)|u(at+3)<<16)+1)/2 + 4
			default:
				n = 1
			}
			at += max(n, 1)
			continue
		}
		in := func(lo, hi byte) bool { return o.op >= lo && o.op <= hi }
		switch {
		case o.op == 0x01 || o.op == 0x04 || o.op == 0x07 || o.op == 0x21 || in(0x7b, 0x8f) || in(0xb0, 0xcf):
			o.a, o.b = a&15, a>>4
		case o.op == 0x02 || o.op == 0x05 || o.op == 0x08:
			o.a, o.b = a, u(at+1)
		case o.op == 0x03 || o.op == 0x06 || o.op == 0x09:
			o.a, o.b = u(at+1), u(at+2)
		case in(0x0a, 0x11) || o.op == 0x1d || o.op == 0x1e || o.op == 0x27:
			o.a = a
		case o.op == 0x12:
			o.a, o.lit = a&15, int64(int8(a)>>4)
		case o.op == 0x13 || o.op == 0x16:
			o.a, o.lit = a, s16(at+1)
		case o.op == 0x14 || o.op == 0x17:
			o.a, o.lit = a, s32(at+1)
		case o.op == 0x15:
			o.a, o.lit = a, int64(int32(uint32(u(at+1))<<16))
		case o.op == 0x18 || o.op == 0x19:
			o.a = a
		case o.op == 0x1a:
			o.a, o.ref = a, f.String(uint32(u(at+1)))
		case o.op == 0x1b:
			o.a, o.ref = a, f.String(uint32(u(at+1))|uint32(u(at+2))<<16)
		case o.op == 0x1c || o.op == 0x1f || o.op == 0x22:
			o.a, o.ref = a, f.Type(uint32(u(at+1)))
		case o.op == 0x20 || o.op == 0x23:
			o.a, o.b, o.ref = a&15, a>>4, f.Type(uint32(u(at+1)))
		case in(0x52, 0x5f):
			o.a, o.b, o.ref = a&15, a>>4, f.FieldRef(uint32(u(at+1)))
		case in(0x60, 0x6d):
			o.a, o.ref = a, f.FieldRef(uint32(u(at+1)))
		case in(0x2d, 0x31) || in(0x44, 0x51) || in(0x90, 0xaf):
			o.a, o.b, o.c = a, u(at+1)&0xff, u(at+1)>>8
		case o.op == 0x28:
			o.to = at + int(int8(a))
		case o.op == 0x29:
			o.to = at + int(s16(at+1))
		case o.op == 0x2a:
			o.to = at + int(s32(at+1))
		case o.op == 0x2b || o.op == 0x2c:
			o.a = a
			p := at + int(s32(at+1))
			if p >= 0 && p+2 <= len(units) {
				cnt := u(p + 1)
				packed := u(p) == 0x100
				if cnt <= 4096 {
					for k := range cnt {
						if packed {
							o.cases = append(o.cases, [2]int64{int64(int32(int64(int32(uint32(u(p+2))|uint32(u(p+3))<<16)) + int64(k))), int64(at) + s32(p+4+2*k)})
						} else {
							o.cases = append(o.cases, [2]int64{s32(p + 2 + 2*k), int64(at) + s32(p+2+2*cnt+2*k)})
						}
					}
				}
			}
		case in(0x32, 0x37):
			o.a, o.b, o.to = a&15, a>>4, at+int(s16(at+1))
		case in(0x38, 0x3d):
			o.a, o.to = a, at+int(s16(at+1))
		case in(0x6e, 0x72):
			cnt := a >> 4
			x := u(at + 2)
			all := []int{x & 15, x >> 4 & 15, x >> 8 & 15, x >> 12 & 15, a & 15}
			o.regs = all[:min(cnt, 5)]
			o.call, o.proto = f.MethodRef(uint32(u(at + 1)))
		case in(0x74, 0x78):
			first := u(at + 2)
			for k := range min(a, 255) {
				o.regs = append(o.regs, first+k)
			}
			o.call, o.proto = f.MethodRef(uint32(u(at + 1)))
		case in(0xd0, 0xd7):
			o.a, o.b, o.lit = a&15, a>>4, s16(at+1)
		case in(0xd8, 0xe2):
			o.a, o.b, o.lit = a, u(at+1)&0xff, int64(int8(u(at+1)>>8))
		}
		if r, wide, ok := writes(o.op, a); ok {
			o.wr, o.wide = r+1, b2i(wide)
		}
		out.at[at] = len(out.ops)
		out.ops = append(out.ops, o)
		at += max(n, 1)
	}
	return out, nil
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// writes is the register an instruction the run doesn't model writes,
// and whether it writes its pair too.
func writes(op byte, a int) (int, bool, bool) {
	lo := a & 15
	switch {
	case op == 0x0d || op >= 0x2d && op <= 0x31 || op >= 0x44 && op <= 0x4a:
		return a, op == 0x45, true
	case op == 0x20 || op == 0x21 || op == 0x23 || op >= 0xd0 && op <= 0xd7:
		return lo, false, true
	case op >= 0x7b && op <= 0x8f:
		switch op {
		case 0x7d, 0x7e, 0x80, 0x81, 0x83, 0x86, 0x88, 0x89, 0x8b:
			return lo, true, true
		}
		return lo, false, true
	case op >= 0x90 && op <= 0xaf:
		return a, op >= 0x9b && op <= 0xa5 || op >= 0xab, true
	case op >= 0xb0 && op <= 0xcf:
		return lo, op >= 0xbb && op <= 0xc5 || op >= 0xcb, true
	case op >= 0xd8 && op <= 0xe2:
		return a, false, true
	}
	return 0, false, false
}

// width is the code units an instruction takes, by opcode.
var width = func() (w [256]int) {
	for i := range w {
		w[i] = 1
	}
	for _, r := range [][3]int{{2, 2, 2}, {3, 3, 3}, {5, 5, 2}, {6, 6, 3}, {8, 8, 2}, {9, 9, 3}, {0x13, 0x13, 2}, {0x14, 0x14, 3},
		{0x15, 0x16, 2}, {0x17, 0x17, 3}, {0x18, 0x18, 5}, {0x19, 0x1a, 2}, {0x1b, 0x1b, 3}, {0x1c, 0x1c, 2}, {0x1f, 0x20, 2},
		{0x22, 0x23, 2}, {0x24, 0x26, 3}, {0x29, 0x29, 2}, {0x2a, 0x2c, 3}, {0x2d, 0x3d, 2}, {0x44, 0x6d, 2}, {0x6e, 0x72, 3},
		{0x74, 0x78, 3}, {0x90, 0xaf, 2}, {0xd0, 0xe2, 2}, {0xfa, 0xfb, 4}, {0xfc, 0xfd, 3}, {0xfe, 0xff, 2}} {
		for i := r[0]; i <= r[1]; i++ {
			w[i] = r[2]
		}
	}
	return w
}()

// name is a call's method's name, "<init>" of "Lpkg/Class;-><init>".
func name(call string) string {
	_, n, _ := strings.Cut(call, "->")
	return n
}

// class is a call's method's class.
func class(call string) string {
	c, _, _ := strings.Cut(call, "->")
	return c
}

// ret is a descriptor's return type.
func ret(proto string) string {
	_, r, _ := strings.Cut(proto, ")")
	return r
}

// params is a descriptor's parameters' types.
func params(proto string) []string {
	p := strings.TrimPrefix(proto, "(")
	p, _, _ = strings.Cut(p, ")")
	var out []string
	for i := 0; i < len(p); {
		j := i
		for strings.HasPrefix(p[j:], "[") { // an array's
			j++
		}
		if strings.HasPrefix(p[j:], "L") {
			k := strings.Index(p[j:], ";")
			if k < 0 {
				return out
			}
			j += k
		}
		if j >= len(p) { // a damaged descriptor
			return out
		}
		out = append(out, p[i:j+1])
		i = j + 1
	}
	return out
}
