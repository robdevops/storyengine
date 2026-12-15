// Package dexvm runs one method of an Android app's compiled code, as
// package dex reads it: enough for the arithmetic, tests and branches by
// which a game's app works out a value from its story's variables, or
// changes one. It runs no other method of the app's: the few library
// calls it knows it does itself, and any other makes the run fail, as
// does any instruction it doesn't know. A run that fails changes nothing.
package dexvm

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/robdevops/storyengine/internal/dex"
)

// Program is a method's code, read, with what it refers to: it keeps
// nothing of the dex file.
type Program struct {
	Class, Name, Sig string
	regs, ins        int
	units            []uint16
	strs             map[uint32]string    // the strings its code loads, by index
	calls            map[uint32][2]string // the methods it calls, by index: name and descriptor
	fields           map[uint32]string    // the fields it reads, by index
	types            map[uint32]string    // the types it checks, by index
}

// ErrRun is a run that can't be done: an instruction or call it doesn't
// know, an exception the app's code would throw, or too long a run.
var ErrRun = errors.New("the code can't be run")

func runErr(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrRun, fmt.Sprintf(format, args...))
}

// maxSteps is the most instructions a run may take.
const maxSteps = 10000

// Load reads method m of f, checking that each of its instructions is
// one a run knows; one it doesn't makes it fail.
func Load(f *dex.File, m dex.Method) (*Program, error) {
	regs, ins, units, err := f.Units(m)
	if err != nil {
		return nil, err
	}
	p := &Program{Class: m.Class, Name: m.Name, Sig: m.Sig, regs: regs, ins: ins, units: units,
		strs: map[uint32]string{}, calls: map[uint32][2]string{}, fields: map[uint32]string{}, types: map[uint32]string{}}
	for at := 0; at < len(units); {
		op, n := byte(units[at]), width(units, at)
		if n == 0 || at+n > len(units) {
			return nil, runErr("an instruction past the code's end")
		}
		if !known[op] && !(op == 0 && units[at] != 0) {
			return nil, runErr("an instruction %#02x it doesn't know", op)
		}
		switch {
		case op == 0x1a:
			p.strs[uint32(units[at+1])] = f.String(uint32(units[at+1]))
		case op == 0x1b:
			i := u32(units, at+1)
			p.strs[i] = f.String(i)
		case op == 0x1f:
			p.types[uint32(units[at+1])] = f.Type(uint32(units[at+1]))
		case op == 0x54 || op == 0x62:
			p.fields[uint32(units[at+1])] = f.FieldRef(uint32(units[at+1]))
		case op >= 0x6e && op <= 0x78 && op != 0x73:
			name, sig := f.MethodRef(uint32(units[at+1]))
			if !callable(name, sig) {
				return nil, runErr("a call it doesn't know, %s%s", name, sig)
			}
			p.calls[uint32(units[at+1])] = [2]string{name, sig}
		}
		at += n
	}
	return p, nil
}

// u32 is the 32-bit number at units[at:at+2].
func u32(units []uint16, at int) uint32 { return uint32(units[at]) | uint32(units[at+1])<<16 }

// width is the code units the instruction at units[at] takes, a payload
// one's whole; 0 if it can't be told.
func width(units []uint16, at int) int {
	op := byte(units[at])
	if op == 0 && units[at] != 0 && at+1 < len(units) { // a payload
		cnt := int(units[at+1])
		switch units[at] {
		case 0x100:
			return cnt*2 + 4
		case 0x200:
			return cnt*4 + 2
		case 0x300:
			if at+3 < len(units) {
				return (cnt*int(u32(units, at+2))+1)/2 + 4
			}
		}
		return 0
	}
	return widths[op]
}

// widths are the code units each instruction takes, by opcode; 0 for one
// a run doesn't know.
var widths = func() (w [256]int) {
	for _, r := range [][3]int{{0x00, 0x01, 1}, {0x02, 0x02, 2}, {0x03, 0x03, 3}, {0x04, 0x04, 1}, {0x05, 0x05, 2}, {0x06, 0x06, 3},
		{0x07, 0x07, 1}, {0x08, 0x08, 2}, {0x09, 0x09, 3}, {0x0a, 0x12, 1}, {0x13, 0x13, 2}, {0x14, 0x14, 3}, {0x15, 0x16, 2},
		{0x17, 0x17, 3}, {0x18, 0x18, 5}, {0x19, 0x1a, 2}, {0x1b, 0x1b, 3}, {0x1f, 0x1f, 2}, {0x28, 0x28, 1}, {0x29, 0x29, 2},
		{0x2a, 0x2c, 3}, {0x2d, 0x3d, 2}, {0x52, 0x58, 2}, {0x60, 0x66, 2}, {0x6e, 0x72, 3}, {0x74, 0x78, 3}, {0x7b, 0x8f, 1},
		{0x90, 0xaf, 2}, {0xb0, 0xcf, 1}, {0xd0, 0xe2, 2}} {
		for i := r[0]; i <= r[1]; i++ {
			w[i] = r[2]
		}
	}
	return w
}()

// known are the instructions a run knows. Of the field reads, only
// iget-object and sget-object: the object it reads is one the run knows
// nothing of, which only a call it knows of such an object may use.
var known = func() (k [256]bool) {
	for op, w := range widths {
		k[op] = w > 0 && !(op >= 0x52 && op <= 0x58 && op != 0x54) && !(op >= 0x60 && op <= 0x66 && op != 0x62) && op != 0x0d && op != 0x73
	}
	return k
}()

// Host is what a run reaches of the story: its variables, by name with
// a "$" before it, each as text. Get is false for one not set; Set is
// called for each variable the run writes, only once it ends well.
type Host struct {
	Get func(name string) (string, bool)
	Set func(name, value string)
}

// The objects a register may hold, but for text: an Integer, the map of
// the story's variables, or one the run knows nothing of.
type (
	box     int32
	varMap  struct{}
	unknown struct{}
)

// reg is a register: its 32 bits, and the object it holds, if any; nil,
// with the bits 0, is null.
type reg struct {
	bits uint32
	obj  any
}

// state is a run under way.
type state struct {
	p      *Program
	r      []reg
	host   Host
	writes map[string]string
	order  []string
	result reg  // the last call's result
	wide   bool // its result is two registers' worth
	hi     uint32
}

// Run runs the program with args, its arguments after its "this": each
// an int, an int64, a float64 or a string. It is the method's result: an
// int64 for a whole number or an Integer, a float64, a bool, a string, or
// nil for none or null.
func (p *Program) Run(host Host, args ...any) (any, error) {
	s := &state{p: p, r: make([]reg, p.regs), host: host, writes: map[string]string{}}
	at := p.regs - p.ins
	if at < 0 {
		return nil, runErr("more arguments than registers")
	}
	if !strings.HasPrefix(p.Sig, "(") {
		return nil, runErr("a method with no descriptor")
	}
	if at < p.regs && p.ins > paramWords(p.Sig) { // "this", unless it is static: an object the run knows nothing of
		s.r[at] = reg{obj: unknown{}}
		at++
	}
	for _, a := range args {
		if at >= p.regs {
			return nil, runErr("more arguments than the method takes")
		}
		switch a := a.(type) {
		case int:
			s.r[at] = reg{bits: uint32(int32(a))}
		case int64:
			if at+1 >= p.regs {
				return nil, runErr("more arguments than the method takes")
			}
			s.r[at], s.r[at+1] = reg{bits: uint32(a)}, reg{bits: uint32(uint64(a) >> 32)}
			at++
		case float64:
			if at+1 >= p.regs {
				return nil, runErr("more arguments than the method takes")
			}
			b := math.Float64bits(a)
			s.r[at], s.r[at+1] = reg{bits: uint32(b)}, reg{bits: uint32(b >> 32)}
			at++
		case string:
			s.r[at] = reg{obj: a}
		default:
			return nil, runErr("an argument of a kind it doesn't take")
		}
		at++
	}
	out, err := s.run()
	if err != nil {
		return nil, err
	}
	if host.Set != nil {
		for _, k := range s.order {
			host.Set(k, s.writes[k])
		}
	}
	return out, nil
}

// paramWords is the registers descriptor sig's parameters take: two for
// a long or a double, one for any other.
func paramWords(sig string) int {
	n := 0
	params, _, _ := strings.Cut(strings.TrimPrefix(sig, "("), ")")
	for k := 0; k < len(params); k++ {
		switch c := params[k:][:1]; {
		case c == "J" || c == "D":
			n += 2
		case c == "[":
			continue
		case c == "L":
			if j := strings.Index(params[k:], ";"); j >= 0 {
				k += j
			}
			n++
		default:
			n++
		}
	}
	return n
}

// get is register i; an error past the registers.
func (s *state) reg(i int) (reg, error) {
	if i < 0 || i >= len(s.r) {
		return reg{}, runErr("a register past the method's")
	}
	return s.r[i], nil
}

func (s *state) set(i int, v reg) error {
	if i < 0 || i >= len(s.r) {
		return runErr("a register past the method's")
	}
	s.r[i] = v
	return nil
}

// wideAt is the 64 bits of registers i and i+1.
func (s *state) wideAt(i int) (uint64, error) {
	lo, err := s.reg(i)
	if err != nil {
		return 0, err
	}
	hi, err := s.reg(i + 1)
	return uint64(lo.bits) | uint64(hi.bits)<<32, err
}

func (s *state) setWide(i int, v uint64) error {
	if err := s.set(i, reg{bits: uint32(v)}); err != nil {
		return err
	}
	return s.set(i+1, reg{bits: uint32(v >> 32)})
}

func (s *state) run() (any, error) {
	u := s.p.units
	for pc, steps := 0, 0; ; steps++ {
		if steps >= maxSteps {
			return nil, runErr("more than %d steps", maxSteps)
		}
		if pc < 0 || pc >= len(u) {
			return nil, runErr("a jump past the code")
		}
		in := u[pc]
		op, a := byte(in), int(in>>8)
		n := width(u, pc)
		if n == 0 || pc+n > len(u) || !known[op] {
			return nil, runErr("an instruction %#02x it doesn't know", op)
		}
		next := pc + n
		A, B := a&15, a>>4 // a 12x instruction's registers
		var err error
		switch {
		case op == 0x00:
		case op == 0x01 || op == 0x07: // move, move-object
			var v reg
			if v, err = s.reg(B); err == nil {
				err = s.set(A, v)
			}
		case op == 0x02 || op == 0x08:
			var v reg
			if v, err = s.reg(int(u[pc+1])); err == nil {
				err = s.set(a, v)
			}
		case op == 0x03 || op == 0x09:
			var v reg
			if v, err = s.reg(int(u[pc+2])); err == nil {
				err = s.set(int(u[pc+1]), v)
			}
		case op >= 0x04 && op <= 0x06: // move-wide
			to, from := A, B
			if op == 0x05 {
				to, from = a, int(u[pc+1])
			} else if op == 0x06 {
				to, from = int(u[pc+1]), int(u[pc+2])
			}
			var v uint64
			if v, err = s.wideAt(from); err == nil {
				err = s.setWide(to, v)
			}
		case op == 0x0a || op == 0x0c: // move-result
			err = s.set(a, s.result)
		case op == 0x0b:
			err = s.setWide(a, uint64(s.result.bits)|uint64(s.hi)<<32)
		case op == 0x0e:
			return nil, nil
		case op == 0x0f || op == 0x11:
			var v reg
			if v, err = s.reg(a); err != nil {
				return nil, err
			}
			return s.result_(v, 0)
		case op == 0x10:
			var v uint64
			if v, err = s.wideAt(a); err != nil {
				return nil, err
			}
			return s.result_(reg{bits: uint32(v)}, uint32(v>>32))
		case op == 0x12:
			err = s.set(A, reg{bits: uint32(int32(int8(in>>8) >> 4))})
		case op == 0x13:
			err = s.set(a, reg{bits: uint32(int32(int16(u[pc+1])))})
		case op == 0x14:
			err = s.set(a, reg{bits: u32(u, pc+1)})
		case op == 0x15:
			err = s.set(a, reg{bits: uint32(u[pc+1]) << 16})
		case op == 0x16:
			err = s.setWide(a, uint64(int64(int16(u[pc+1]))))
		case op == 0x17:
			err = s.setWide(a, uint64(int64(int32(u32(u, pc+1)))))
		case op == 0x18:
			err = s.setWide(a, uint64(u32(u, pc+1))|uint64(u32(u, pc+3))<<32)
		case op == 0x19:
			err = s.setWide(a, uint64(u[pc+1])<<48)
		case op == 0x1a:
			err = s.set(a, reg{obj: s.p.strs[uint32(u[pc+1])]})
		case op == 0x1b:
			err = s.set(a, reg{obj: s.p.strs[u32(u, pc+1)]})
		case op == 0x1f: // check-cast: of text, or an Integer, to another class, fails
			var v reg
			if v, err = s.reg(a); err == nil && v.obj != nil {
				switch t := s.p.types[uint32(u[pc+1])]; v.obj.(type) {
				case string:
					if t != "Ljava/lang/String;" && t != "Ljava/lang/CharSequence;" && t != "Ljava/lang/Object;" {
						err = runErr("a cast of text to %s", t)
					}
				case box:
					if t != "Ljava/lang/Integer;" && t != "Ljava/lang/Number;" && t != "Ljava/lang/Object;" {
						err = runErr("a cast of a number to %s", t)
					}
				}
			}
		case op >= 0x28 && op <= 0x2a: // goto
			off := int(int8(in >> 8))
			if op == 0x29 {
				off = int(int16(u[pc+1]))
			} else if op == 0x2a {
				off = int(int32(u32(u, pc+1)))
			}
			next = pc + off
		case op == 0x2b || op == 0x2c: // packed-switch, sparse-switch
			var v reg
			if v, err = s.reg(a); err == nil {
				next, err = s.switchTo(pc, int32(v.bits), op == 0x2b, next)
			}
		case op >= 0x2d && op <= 0x31: // cmp
			var c int
			if c, err = s.cmp(op, int(u[pc+1]&0xff), int(u[pc+1]>>8)); err == nil {
				err = s.set(a, reg{bits: uint32(int32(c))})
			}
		case op >= 0x32 && op <= 0x3d: // if-test, if-testz
			var x, y reg
			if op <= 0x37 {
				x, err = s.reg(A)
				if err == nil {
					y, err = s.reg(B)
				}
			} else if x, err = s.reg(a); err == nil && x.obj != nil {
				y = reg{bits: 1} // an object is not null: for if-eqz and if-nez only
				if op > 0x39 {
					err = runErr("an object compared with 0")
				}
			}
			if err == nil {
				if op <= 0x37 && (x.obj != nil || y.obj != nil) {
					if op > 0x33 {
						err = runErr("objects ordered")
					}
					x, y = reg{bits: b2u(!same(x.obj, y.obj))}, reg{}
				}
				xi, yi := int32(x.bits), int32(y.bits)
				if op >= 0x38 {
					xi, yi = int32(x.bits)|int32(y.bits), 0
				}
				if [6]bool{xi == yi, xi != yi, xi < yi, xi >= yi, xi > yi, xi <= yi}[(op-0x32)%6] {
					next = pc + int(int16(u[pc+1]))
				}
			}
		case op == 0x54 || op == 0x62: // iget-object, sget-object: an object it knows nothing of
			to := a
			if op == 0x54 {
				to = A
			}
			err = s.set(to, reg{obj: unknown{}})
		case op >= 0x6e && op <= 0x78:
			err = s.invoke(op, a, u[pc+1], u[pc+2])
		case op >= 0x7b && op <= 0x8f:
			err = s.unop(op, A, B)
		case op >= 0x90 && op <= 0xaf:
			err = s.binop(op-0x90, a, int(u[pc+1]&0xff), int(u[pc+1]>>8), 0, false)
		case op >= 0xb0 && op <= 0xcf:
			err = s.binop(op-0xb0, A, A, B, 0, false)
		case op >= 0xd0 && op <= 0xd7: // lit16: add rsub mul div rem and or xor
			err = s.binop([]byte{0, 1, 2, 3, 4, 5, 6, 7}[op-0xd0], A, B, 0, int32(int16(u[pc+1])), true)
		case op >= 0xd8 && op <= 0xe2: // lit8
			err = s.binop([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}[op-0xd8], a, int(u[pc+1]&0xff), 0, int32(int8(u[pc+1]>>8)), true)
		default:
			err = runErr("an instruction %#02x it doesn't know", op)
		}
		if err != nil {
			return nil, err
		}
		pc = next
	}
}

// b2u is b as an int's bits.
func b2u(b bool) uint32 {
	if b {
		return 1
	}
	return 0
}

// same reports whether two objects are the same, as == has it: text or
// Integers equal, else the same kind of object the run knows nothing of.
func same(x, y any) bool { return x == y }

// result_ is a return's value, as the method's descriptor says.
func (s *state) result_(v reg, hi uint32) (any, error) {
	ret := s.p.Sig[strings.LastIndex(s.p.Sig, ")")+1:]
	switch ret {
	case "I", "S", "B", "C":
		return int64(int32(v.bits)), nil
	case "Z":
		return v.bits != 0, nil
	case "J":
		return int64(uint64(v.bits) | uint64(hi)<<32), nil
	case "D":
		return math.Float64frombits(uint64(v.bits) | uint64(hi)<<32), nil
	case "F":
		return float64(math.Float32frombits(v.bits)), nil
	}
	switch o := v.obj.(type) {
	case nil:
		return nil, nil
	case string:
		return o, nil
	case box:
		return int64(o), nil
	}
	return nil, runErr("a result it can't give")
}

// switchTo is where a switch on v at pc goes: next if no case is v.
func (s *state) switchTo(pc int, v int32, packed bool, next int) (int, error) {
	u := s.p.units
	at := pc + int(int32(u32(u, pc+1)))
	if at < 0 || at+2 > len(u) {
		return 0, runErr("a switch with no cases")
	}
	n := int(u[at+1])
	if packed {
		if at+4+2*n > len(u) {
			return 0, runErr("a switch past the code")
		}
		first := int32(u32(u, at+2))
		if k := int64(v) - int64(first); k >= 0 && k < int64(n) {
			return pc + int(int32(u32(u, at+4+2*int(k)))), nil
		}
		return next, nil
	}
	if at+2+4*n > len(u) {
		return 0, runErr("a switch past the code")
	}
	for k := range n {
		if int32(u32(u, at+2+2*k)) == v {
			return pc + int(int32(u32(u, at+2+2*n+2*k))), nil
		}
	}
	return next, nil
}

// cmp is a cmp instruction's result.
func (s *state) cmp(op byte, b, c int) (int, error) {
	order := func(x, y float64, nan int) int {
		switch {
		case math.IsNaN(x) || math.IsNaN(y):
			return nan
		case x < y:
			return -1
		case x > y:
			return 1
		}
		return 0
	}
	switch op {
	case 0x2d, 0x2e: // cmpl-float, cmpg-float
		x, err := s.reg(b)
		if err != nil {
			return 0, err
		}
		y, err := s.reg(c)
		return order(float64(math.Float32frombits(x.bits)), float64(math.Float32frombits(y.bits)), map[byte]int{0x2d: -1, 0x2e: 1}[op]), err
	case 0x2f, 0x30:
		x, err := s.wideAt(b)
		if err != nil {
			return 0, err
		}
		y, err := s.wideAt(c)
		return order(math.Float64frombits(x), math.Float64frombits(y), map[byte]int{0x2f: -1, 0x30: 1}[op]), err
	}
	x, err := s.wideAt(b)
	if err != nil {
		return 0, err
	}
	y, err := s.wideAt(c)
	switch {
	case int64(x) < int64(y):
		return -1, err
	case int64(x) > int64(y):
		return 1, err
	}
	return 0, err
}

// unop runs a 12x unary instruction: a negation or a conversion, to A
// from B.
func (s *state) unop(op byte, A, B int) error {
	x, err := s.reg(B)
	if err != nil {
		return err
	}
	w, _ := s.wideAt(B) // a wide source's: an error only for one that isn't
	i, l, f, d := int32(x.bits), int64(w), math.Float32frombits(x.bits), math.Float64frombits(w)
	if op == 0x7d || op == 0x7e || op == 0x80 || op == 0x84 || op == 0x85 || op == 0x86 || op == 0x8a || op == 0x8b || op == 0x8c {
		if _, err := s.wideAt(B); err != nil {
			return err
		}
	}
	put := func(v int32) error { return s.set(A, reg{bits: uint32(v)}) }
	putF := func(v float32) error { return s.set(A, reg{bits: math.Float32bits(v)}) }
	switch op {
	case 0x7b:
		return put(-i)
	case 0x7c:
		return put(^i)
	case 0x7d:
		return s.setWide(A, uint64(-l))
	case 0x7e:
		return s.setWide(A, uint64(^l))
	case 0x7f:
		return putF(-f)
	case 0x80:
		return s.setWide(A, math.Float64bits(-d))
	case 0x81:
		return s.setWide(A, uint64(int64(i)))
	case 0x82:
		return putF(float32(i))
	case 0x83:
		return s.setWide(A, math.Float64bits(float64(i)))
	case 0x84:
		return put(int32(l))
	case 0x85:
		return putF(float32(l))
	case 0x86:
		return s.setWide(A, math.Float64bits(float64(l)))
	case 0x87:
		return put(int32(toInt(float64(f), 32)))
	case 0x88:
		return s.setWide(A, uint64(toInt(float64(f), 64)))
	case 0x89:
		return s.setWide(A, math.Float64bits(float64(f)))
	case 0x8a:
		return put(int32(toInt(d, 32)))
	case 0x8b:
		return s.setWide(A, uint64(toInt(d, 64)))
	case 0x8c:
		return putF(float32(d))
	case 0x8d:
		return put(int32(int8(i)))
	case 0x8e:
		return put(int32(uint16(i)))
	}
	return put(int32(int16(i))) // 0x8f
}

// toInt is x as Java converts a floating-point number to a whole one of
// bits bits: towards 0, NaN 0, past the range its end.
func toInt(x float64, bits int) int64 {
	lo, hi := float64(math.MinInt32), float64(math.MaxInt32)
	if bits == 64 {
		lo, hi = math.MinInt64, math.MaxInt64
	}
	switch {
	case math.IsNaN(x):
		return 0
	case x <= lo:
		return int64(lo)
	case x >= hi:
		if bits == 64 {
			return math.MaxInt64
		}
		return math.MaxInt32
	}
	return int64(x)
}

// binop runs arithmetic k (add sub mul div rem and or xor shl shr ushr, as
// the int instructions order them, then long, float and double, eleven,
// eleven, five and five of them) into a from b and c, or, lit, from b and
// the literal n, rsub (k 1) being n less b.
func (s *state) binop(k byte, a, b, c int, n int32, lit bool) error {
	switch {
	case k < 11: // int
		x, err := s.reg(b)
		if err != nil {
			return err
		}
		y := reg{bits: uint32(n)}
		if !lit {
			if y, err = s.reg(c); err != nil {
				return err
			}
		}
		i, j := int32(x.bits), int32(y.bits)
		if lit && k == 1 {
			i, j = j, i
		}
		r, err := intOp(k, int64(i), int64(j), 32)
		if err != nil {
			return err
		}
		return s.set(a, reg{bits: uint32(int32(r))})
	case k < 22: // long
		x, err := s.wideAt(b)
		if err != nil {
			return err
		}
		var y uint64
		if k-11 >= 8 { // a shift's count is an int
			var r reg
			r, err = s.reg(c)
			y = uint64(r.bits)
		} else {
			y, err = s.wideAt(c)
		}
		if err != nil {
			return err
		}
		r, err := intOp(k-11, int64(x), int64(y), 64)
		if err != nil {
			return err
		}
		return s.setWide(a, uint64(r))
	case k < 27: // float
		x, err := s.reg(b)
		if err != nil {
			return err
		}
		y, err := s.reg(c)
		if err != nil {
			return err
		}
		r := floatOp(k-22, float64(math.Float32frombits(x.bits)), float64(math.Float32frombits(y.bits)))
		return s.set(a, reg{bits: math.Float32bits(float32(r))})
	}
	x, err := s.wideAt(b)
	if err != nil {
		return err
	}
	y, err := s.wideAt(c)
	if err != nil {
		return err
	}
	return s.setWide(a, math.Float64bits(floatOp(k-27, math.Float64frombits(x), math.Float64frombits(y))))
}

// intOp is whole-number arithmetic k on x and y, of bits bits, as Java
// has it: wrapping, and a division by 0 an exception.
func intOp(k byte, x, y int64, bits int) (int64, error) {
	wrap := func(v int64) int64 {
		if bits == 32 {
			return int64(int32(v))
		}
		return v
	}
	mask := int64(bits - 1)
	switch k {
	case 0:
		return wrap(x + y), nil
	case 1:
		return wrap(x - y), nil
	case 2:
		return wrap(x * y), nil
	case 3, 4:
		if y == 0 {
			return 0, runErr("a division by 0")
		}
		if y == -1 { // the one overflow: MIN / -1 is MIN, its remainder 0
			if k == 3 {
				return wrap(-x), nil
			}
			return 0, nil
		}
		if k == 3 {
			return wrap(x / y), nil
		}
		return wrap(x % y), nil
	case 5:
		return x & y, nil
	case 6:
		return x | y, nil
	case 7:
		return x ^ y, nil
	case 8:
		return wrap(x << (y & mask)), nil
	case 9:
		return x >> (y & mask), nil
	}
	if bits == 32 {
		return int64(int32(uint32(x) >> (y & mask))), nil
	}
	return int64(uint64(x) >> (y & mask)), nil
}

// floatOp is floating-point arithmetic k (add sub mul div rem) on x and y.
func floatOp(k byte, x, y float64) float64 {
	switch k {
	case 0:
		return x + y
	case 1:
		return x - y
	case 2:
		return x * y
	case 3:
		return x / y
	}
	return math.Mod(x, y)
}

// callable reports whether a run knows the call of method name, with
// descriptor sig: a library call it does itself, or one of the app's
// that reads the story's variables, or gets an object it knows nothing
// of.
func callable(name, sig string) bool {
	if _, ok := library[name+sig]; ok {
		return true
	}
	_, method, _ := strings.Cut(name, "->")
	switch {
	case method == "getVariables" && (sig == "()Ljava/util/HashMap;" || sig == "()Ljava/util/Map;"):
		return true
	case method == "getVariable" && (sig == "(Ljava/lang/String;)Ljava/lang/Object;" || sig == "(Ljava/lang/String;)Ljava/lang/String;"):
		return true
	case method == "getInstance" && strings.HasSuffix(sig, ";") && !strings.Contains(sig[strings.LastIndex(sig, ")"):], "Ljava/"):
		return true
	}
	return false
}

// call is a call's arguments, its receiver first for one that has one.
type call []reg

func (c call) str(i int) (string, bool) {
	if i >= len(c) {
		return "", false
	}
	switch o := c[i].obj.(type) {
	case string:
		return o, true
	case box:
		return strconv.Itoa(int(o)), true
	}
	return "", false
}

func (c call) i32(i int) int32 { return int32(c[i].bits) }

func (c call) f64(i int) float64 {
	return math.Float64frombits(uint64(c[i].bits) | uint64(c[i+1].bits)<<32)
}

func (c call) i64(i int) int64 { return int64(uint64(c[i].bits) | uint64(c[i+1].bits)<<32) }

// result is what a library call gives: one register's worth, or two.
type result struct {
	r    reg
	wide uint64
	isW  bool
}

func ofInt(v int32) result      { return result{r: reg{bits: uint32(v)}} }
func ofBool(b bool) result      { return result{r: reg{bits: b2u(b)}} }
func ofWide(v uint64) result    { return result{wide: v, isW: true} }
func ofDouble(v float64) result { return ofWide(math.Float64bits(v)) }
func ofObj(o any) result        { return result{r: reg{obj: o}} }

// text is the receiver as text: an error if it is null or not text.
func text(c call) (string, error) {
	if len(c) == 0 || c[0].obj == nil {
		return "", runErr("a call on null")
	}
	s, ok := c[0].obj.(string)
	if !ok {
		return "", runErr("a text call on what isn't text")
	}
	return s, nil
}

// parseInt is Integer.parseInt: an optional sign, then digits, in range.
func parseInt(s string) (int32, error) {
	t := strings.TrimPrefix(strings.TrimPrefix(s, "+"), "-")
	if t == "" || strings.Trim(t, "0123456789") != "" || strings.Count(s[:len(s)-len(t)], "") > 2 {
		return 0, runErr("a number that isn't one")
	}
	n, err := strconv.ParseInt(s, 10, 32)
	if err != nil {
		return 0, runErr("a number out of range")
	}
	return int32(n), nil
}

// library are the library calls a run does itself, by name and
// descriptor.
var library = map[string]func(c call) (result, error){
	"Ljava/lang/Math;->abs(I)" +
		"I": func(c call) (result, error) {
		if v := c.i32(0); v < 0 {
			return ofInt(-v), nil
		}
		return ofInt(c.i32(0)), nil
	},
	"Ljava/lang/Math;->abs(D)D":   func(c call) (result, error) { return ofDouble(math.Abs(c.f64(0))), nil },
	"Ljava/lang/Math;->floor(D)D": func(c call) (result, error) { return ofDouble(math.Floor(c.f64(0))), nil },
	"Ljava/lang/Math;->ceil(D)D":  func(c call) (result, error) { return ofDouble(math.Ceil(c.f64(0))), nil },
	"Ljava/lang/Math;->sqrt(D)D":  func(c call) (result, error) { return ofDouble(math.Sqrt(c.f64(0))), nil },
	"Ljava/lang/Math;->pow(DD)D":  func(c call) (result, error) { return ofDouble(math.Pow(c.f64(0), c.f64(2))), nil },
	"Ljava/lang/Math;->round(D)J": func(c call) (result, error) {
		return ofWide(uint64(toInt(math.Floor(c.f64(0)+0.5), 64))), nil
	},
	"Ljava/lang/Math;->min(II)I": func(c call) (result, error) { return ofInt(min(c.i32(0), c.i32(1))), nil },
	"Ljava/lang/Math;->max(II)I": func(c call) (result, error) { return ofInt(max(c.i32(0), c.i32(1))), nil },
	"Ljava/lang/Math;->min(DD)D": func(c call) (result, error) { return ofDouble(math.Min(c.f64(0), c.f64(2))), nil },
	"Ljava/lang/Math;->max(DD)D": func(c call) (result, error) { return ofDouble(math.Max(c.f64(0), c.f64(2))), nil },
	"Ljava/lang/Integer;->parseInt(Ljava/lang/String;)I": func(c call) (result, error) {
		s, ok := c.str(0)
		if !ok {
			return result{}, runErr("a number from null")
		}
		n, err := parseInt(s)
		return ofInt(n), err
	},
	"Ljava/lang/Integer;->valueOf(I)Ljava/lang/Integer;": func(c call) (result, error) { return ofObj(box(c.i32(0))), nil },
	"Ljava/lang/Integer;->valueOf(Ljava/lang/String;)Ljava/lang/Integer;": func(c call) (result, error) {
		s, ok := c.str(0)
		if !ok {
			return result{}, runErr("a number from null")
		}
		n, err := parseInt(s)
		return ofObj(box(n)), err
	},
	"Ljava/lang/Integer;->intValue()I": func(c call) (result, error) {
		b, ok := c[0].obj.(box)
		if !ok {
			return result{}, runErr("a number from what isn't one")
		}
		return ofInt(int32(b)), nil
	},
	"Ljava/lang/Integer;->toString(I)Ljava/lang/String;": func(c call) (result, error) {
		return ofObj(strconv.Itoa(int(c.i32(0)))), nil
	},
	"Ljava/lang/String;->valueOf(I)Ljava/lang/String;": func(c call) (result, error) {
		return ofObj(strconv.Itoa(int(c.i32(0)))), nil
	},
	"Ljava/lang/String;->valueOf(J)Ljava/lang/String;": func(c call) (result, error) {
		return ofObj(strconv.FormatInt(c.i64(0), 10)), nil
	},
	"Ljava/lang/String;->valueOf(Ljava/lang/Object;)Ljava/lang/String;": func(c call) (result, error) {
		if c[0].obj == nil {
			return ofObj("null"), nil
		}
		s, ok := c.str(0)
		if !ok {
			return result{}, runErr("text of an object it knows nothing of")
		}
		return ofObj(s), nil
	},
	"Ljava/lang/String;->equals(Ljava/lang/Object;)Z": func(c call) (result, error) {
		s, err := text(c)
		if err != nil {
			return result{}, err
		}
		o, ok := c[1].obj.(string)
		return ofBool(ok && o == s), nil
	},
	"Ljava/lang/String;->equalsIgnoreCase(Ljava/lang/String;)Z": func(c call) (result, error) {
		s, err := text(c)
		if err != nil {
			return result{}, err
		}
		o, ok := c[1].obj.(string)
		return ofBool(ok && strings.EqualFold(o, s)), nil
	},
	"Ljava/lang/String;->contains(Ljava/lang/CharSequence;)Z": func(c call) (result, error) {
		s, err := text(c)
		if err != nil {
			return result{}, err
		}
		o, ok := c[1].obj.(string)
		if !ok {
			return result{}, runErr("a call on null")
		}
		return ofBool(strings.Contains(s, o)), nil
	},
	"Ljava/lang/String;->hashCode()I": func(c call) (result, error) {
		s, err := text(c)
		h := int32(0)
		for _, u := range utf16.Encode([]rune(s)) {
			h = 31*h + int32(u)
		}
		return ofInt(h), err
	},
	"Ljava/lang/String;->isEmpty()Z": func(c call) (result, error) {
		s, err := text(c)
		return ofBool(s == ""), err
	},
	"Ljava/util/Map;->get(Ljava/lang/Object;)Ljava/lang/Object;":                       nil, // on the story's variables: see invoke
	"Ljava/util/HashMap;->get(Ljava/lang/Object;)Ljava/lang/Object;":                   nil,
	"Ljava/util/Map;->put(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;":     nil,
	"Ljava/util/HashMap;->put(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;": nil,
	"Ljava/util/Map;->containsKey(Ljava/lang/Object;)Z":                                nil,
	"Ljava/util/HashMap;->containsKey(Ljava/lang/Object;)Z":                            nil,
}

// invoke runs an invoke instruction: op, its first byte after the
// opcode a, its method's index m, and its registers' unit regs.
func (s *state) invoke(op byte, a int, m, regs uint16) error {
	var rs []int
	if op >= 0x74 { // range
		for k := range a {
			rs = append(rs, int(regs)+k)
		}
	} else {
		all := []int{int(regs & 15), int(regs >> 4 & 15), int(regs >> 8 & 15), int(regs >> 12), a & 15}
		if a>>4 > 5 {
			return runErr("a call of more than 5 registers")
		}
		rs = all[:a>>4]
	}
	c := make(call, len(rs))
	for i, r := range rs {
		v, err := s.reg(r)
		if err != nil {
			return err
		}
		c[i] = v
	}
	ref, ok := s.p.calls[uint32(m)]
	if !ok {
		return runErr("a call it doesn't know")
	}
	name, sig := ref[0], ref[1]
	_, method, _ := strings.Cut(name, "->")
	set := func(r result) {
		s.result, s.hi = r.r, 0
		if r.isW {
			s.result, s.hi = reg{bits: uint32(r.wide)}, uint32(r.wide>>32)
		}
	}
	if f := library[name+sig]; f != nil {
		r, err := f(c)
		if err != nil {
			return err
		}
		set(r)
		return nil
	}
	switch {
	case method == "getVariables":
		set(ofObj(varMap{}))
	case method == "getVariable":
		key, ok := c.str(len(c) - 1)
		if !ok {
			return runErr("a variable with no name")
		}
		set(ofObj(s.lookup(key)))
	case method == "getInstance":
		set(ofObj(unknown{}))
	default: // a call on the map of the story's variables
		if len(c) < 2 {
			return runErr("a call on the variables with too few arguments")
		}
		if _, ok := c[0].obj.(varMap); !ok {
			return runErr("a map call on what isn't the story's variables")
		}
		key, ok := c.str(1)
		if !ok {
			return runErr("a variable with no name")
		}
		switch method {
		case "get":
			set(ofObj(s.lookup(key)))
		case "containsKey":
			set(ofBool(s.lookup(key) != nil))
		case "put":
			old := s.lookup(key)
			v, ok := c.str(2)
			if !ok {
				return runErr("a variable set to what isn't text")
			}
			if _, had := s.writes[key]; !had {
				s.order = append(s.order, key)
			}
			s.writes[key] = v
			set(ofObj(old))
		default:
			return runErr("a call it doesn't know")
		}
	}
	return nil
}

// lookup is the story's variable key as the run sees it: as it wrote it,
// else as the story has it; nil, null, if it isn't set.
func (s *state) lookup(key string) any {
	if v, ok := s.writes[key]; ok {
		return v
	}
	if s.host.Get != nil {
		if v, ok := s.host.Get(key); ok {
			return v
		}
	}
	return nil
}

// Consts is each number the program loads with a const instruction:
// what a method that picks one of several resources may pick.
func (p *Program) Consts() []int32 {
	var out []int32
	for at := 0; at < len(p.units); {
		op, n := byte(p.units[at]), width(p.units, at)
		if n == 0 || at+n > len(p.units) {
			break
		}
		switch op {
		case 0x14:
			out = append(out, int32(u32(p.units, at+1)))
		case 0x15:
			out = append(out, int32(uint32(p.units[at+1])<<16))
		}
		at += n
	}
	return out
}
