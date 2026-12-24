package objc

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"math/bits"
	"strconv"
	"strings"
)

// Host is what a run reaches of the story: its variables, by name with
// a "$" before it, each as text. Get is false for one not set; Set is
// called for each variable the run writes, only once it ends well.
type Host struct {
	Get func(name string) (string, bool)
	Set func(name, value string)
}

// ErrRun is a run that can't be done: an instruction or message it
// doesn't know, or too long a run.
var ErrRun = errors.New("the code can't be run")

func runErr(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrRun, fmt.Sprintf(format, args...))
}

// maxSteps limits a run's instructions, and maxPlaces the places on the
// stack it keeps values in.
const (
	maxSteps  = 10000
	maxPlaces = 1 << 12
)

const object = 64 // an object's type, an at sign

// value is what a register or a place in memory holds: a number, its
// bits, or, if obj isn't nil, an object. nil, the object, is the number 0.
type value struct {
	n   uint64
	obj any
}

// For an object a value is a string if text, else a number or an
// Object; in an App, a dictionary or a notification too.
type number struct{ text string }

// Object is an object, not nil, of which no more is known than what it
// is called, if anything.
type Object string

type place struct {
	at   uint64
	size int
}

// state is a run under way. reg 31 is the stack's pointer.
type state struct {
	f          *File
	reg        [32]value
	vec        [32]uint64 // the low 64 bits of each
	high       [32]uint64 // the high ones, kept only in a run of a Swift app's
	mem        map[place]value
	n, z, c, v bool // the flags
	host       Host
	app        *App // the app it runs in; nil for a run of one method
	writes     map[string]string
	order      []string
	sw         *swift // a run of a Swift app's function; nil for a method's
}

const stack = 1 << 40 // where the stack starts: past the file's addresses

// Run runs m with args, each a whole number. It is the method's result,
// by its type: an int64, a float64, a string, or nil for none or nil.
func (m *Method) Run(host Host, args ...int64) (any, error) {
	vs := make([]value, len(args))
	for i, a := range args {
		vs[i] = value{n: uint64(a)}
	}
	return m.runWith(host, "qQiIlLsScCB", vs)
}

// RunText is Run with args each a string.
func (m *Method) RunText(host Host, args ...string) (any, error) {
	vs := make([]value, len(args))
	for i, a := range args {
		vs[i] = value{obj: a}
	}
	return m.runWith(host, string(rune(object)), vs)
}

// runWith runs m with args, each of one of the types takes.
func (m *Method) runWith(host Host, takes string, args []value) (any, error) {
	shape := m.Shape()
	if shape == "" || shape == "?" || len(shape) != len(args)+1 || len(args) > 5 {
		return nil, runErr("a method taking what a run can't give")
	}
	s := &state{f: m.f, mem: map[place]value{}, host: host, writes: map[string]string{}}
	s.reg[0], s.reg[1], s.reg[31] = value{obj: Object("")}, value{n: 1}, value{n: stack}
	for i, a := range args {
		if !strings.ContainsRune(takes, rune(shape[i+1])) {
			return nil, runErr("a method taking what a run can't give")
		}
		s.reg[i+2] = a
	}
	if err := s.run(m); err != nil {
		return nil, err
	}
	out, err := s.result(shape[0])
	if err == nil && host.Set != nil {
		for _, k := range s.order {
			host.Set(k, s.writes[k])
		}
	}
	return out, err
}

// result is what the method that has run returned, of type c.
func (s *state) result(c byte) (any, error) {
	out := s.reg[0]
	switch {
	case c == 'v':
		return nil, nil
	case c == 'd':
		return math.Float64frombits(s.vec[0]), nil
	case c == 'f':
		return float64(math.Float32frombits(uint32(s.vec[0]))), nil
	case c == object:
		if out.obj == nil && out.n == 0 {
			return nil, nil
		}
		if t, ok := s.text(out); ok {
			return t, nil
		}
		return nil, runErr("a result it knows nothing of")
	case out.obj != nil:
		return nil, runErr("an object for a number")
	case strings.IndexByte("qQlL", c) >= 0:
		return int64(out.n), nil
	case c == 'B':
		return int64(out.n & 1), nil
	case c == 'c':
		return int64(int8(out.n)), nil
	case c == 'C':
		return int64(uint8(out.n)), nil
	case c == 's':
		return int64(int16(out.n)), nil
	case c == 'S':
		return int64(uint16(out.n)), nil
	case c == 'I':
		return int64(uint32(out.n)), nil
	}
	return int64(int32(out.n)), nil
}

// Refs is the constant strings m's code names and the messages it can
// send, each once, in the order of its code, up to its last return.
func (m *Method) Refs() (strs, sels []string) {
	seen := map[string]bool{}
	for _, r := range m.refs() {
		if r.str && !seen["s"+r.s] {
			seen["s"+r.s] = true
			strs = append(strs, r.s)
		} else if !r.str && !seen["m"+r.s] {
			seen["m"+r.s] = true
			sels = append(sels, r.s)
		}
	}
	return strs, sels
}

// Check is whether a run of m can be done, as far as can be told without
// one: each message it can send is one a run answers. A getter's is, of
// an object the run knows nothing of.
func (m *Method) Check() error {
	_, sels := m.Refs()
	for _, s := range sels {
		if strings.Contains(s, ":") && !known[s] {
			return runErr("a message it doesn't know, %s", s)
		}
	}
	if len(m.end()) == 0 {
		return runErr("a method whose end can't be told")
	}
	return nil
}

// end is m's code, up to where no branch of it goes past: nil if none.
func (m *Method) end() []byte {
	far := 0 // the farthest a branch so far goes
	for i := 0; i+4 <= len(m.code); i += 4 {
		w := binary.LittleEndian.Uint32(m.code[i:])
		to, jump := -1, false
		switch {
		case w&0xfc000000 == 0x14000000: // b: to another function, a call's end
			to, jump = i+int(int32(w<<6)>>4), true
			if _, ok := m.f.stubs[m.At+uint64(int64(to))]; ok || to < 0 {
				to = -1
			}
		case w&0xff000010 == 0x54000000, w&0x7e000000 == 0x34000000: // b.cond, cbz
			to = i + int(int32(w<<8)>>13<<2)
		case w&0x7e000000 == 0x36000000: // tbz
			to = i + int(int32(w<<13)>>18<<2)
		case w&0xfffffc1f == 0xd65f0000, w&0xfffffc1f == 0xd61f0000: // ret, br
			jump = true
		}
		if to > 0 && to < len(m.code) {
			far = max(far, to)
		}
		if jump && i >= far {
			return m.code[:i+4]
		}
	}
	return nil
}

// known are the messages with an argument a run answers.
var known = map[string]bool{
	"objectForKey:": true, "objectForKeyedSubscript:": true, "valueForKey:": true,
	"setObject:forKey:": true, "setObject:forKeyedSubscript:": true, "setValue:forKey:": true,
	"isEqual:": true, "isEqualToString:": true, "isEqualToNumber:": true,
	"stringWithFormat:": true, "stringWithString:": true,
	"numberWithInt:": true, "numberWithInteger:": true, "numberWithLong:": true,
}

func (s *state) run(m *Method) error {
	code := m.end()
	for pc, steps := 0, 0; ; steps++ {
		if steps >= maxSteps {
			return runErr("more than %d steps", maxSteps)
		}
		if s.app != nil {
			if *s.app.steps++; *s.app.steps > maxAppSteps {
				return runErr("more than %d steps in all", maxAppSteps)
			}
		}
		if pc < 0 || pc+4 > len(code) {
			return runErr("a jump past the code")
		}
		w := binary.LittleEndian.Uint32(code[pc:])
		next, end, err := s.step(w, m.At+uint64(pc))
		if err != nil || end {
			return err
		}
		pc = int(int64(next - m.At))
	}
}

// num is register r's number, 0 for 31, of 32 bits unless wide; an error
// if it holds an object.
func (s *state) num(r uint32, wide bool) (uint64, error) {
	if r == 31 {
		return 0, nil
	}
	v := s.reg[r]
	if v.obj != nil || s.sw.blind(v.n) {
		return 0, runErr("a sum of an object")
	}
	if !wide {
		v.n &= math.MaxUint32
	}
	return v.n, nil
}

func (s *state) set(r uint32, n uint64, wide bool) {
	if r == 31 {
		return
	}
	if !wide {
		n &= math.MaxUint32
	}
	s.reg[r] = value{n: n}
}

// add is a+b+carry, of 32 bits unless wide, setting the flags if flags.
func (s *state) add(a, b uint64, carry bool, wide, flags bool) uint64 {
	in := uint64(0)
	if carry {
		in = 1
	}
	if !wide {
		a, b = a&math.MaxUint32, b&math.MaxUint32
		sum := a + b + in
		out := sum & math.MaxUint32
		if flags {
			s.n, s.z, s.c = out>>31 == 1, out == 0, sum>>32 != 0
			s.v = (a^out)&(b^out)>>31&1 == 1
		}
		return out
	}
	out, over := bits.Add64(a, b, in)
	if flags {
		s.n, s.z, s.c = out>>63 == 1, out == 0, over != 0
		s.v = (a^out)&(b^out)>>63 == 1
	}
	return out
}

// holds is whether condition cond is met.
func (s *state) holds(cond uint32) bool {
	var ok bool
	switch cond >> 1 {
	case 0:
		ok = s.z
	case 1:
		ok = s.c
	case 2:
		ok = s.n
	case 3:
		ok = s.v
	case 4:
		ok = s.c && !s.z
	case 5:
		ok = s.n == s.v
	case 6:
		ok = s.n == s.v && !s.z
	default:
		return true
	}
	return ok != (cond&1 == 1)
}

func shifted(v uint64, kind, by uint32, wide bool) uint64 {
	if !wide {
		v &= math.MaxUint32
		by &= 31
	}
	switch kind {
	case 0:
		return v << by
	case 1:
		return v >> by
	case 2:
		if !wide {
			return uint64(int64(int32(v)) >> by)
		}
		return uint64(int64(v) >> by)
	}
	if !wide {
		return uint64(bits.RotateLeft32(uint32(v), -int(by)))
	}
	return bits.RotateLeft64(v, -int(by))
}

// mask is the two masks of a bitfield or a logical instruction of n,
// immr and imms, of 64 bits; false if it is none.
func mask(n, immr, imms uint32) (w, t uint64, ok bool) {
	size := bits.Len32(n<<6|^imms&63) - 1
	if size < 1 {
		return 0, 0, false
	}
	esize := uint32(1) << size
	S, R := imms&(esize-1), immr&(esize-1)
	run := func(ones uint32) uint64 {
		if ones >= 64 {
			return math.MaxUint64
		}
		return 1<<ones - 1
	}
	we := run(S + 1)
	if R > 0 {
		we = (we>>R | we<<(esize-R)) & run(esize)
	}
	te := run((S-R)&(esize-1) + 1)
	for i := uint32(0); i < 64; i += esize {
		w |= we << i
		t |= te << i
	}
	return w, t, true
}

// step does the instruction w, at address pc: where the code goes on, and
// whether it has returned.
func (s *state) step(w uint32, pc uint64) (next uint64, end bool, err error) {
	next = pc + 4
	rd, rn, rm := w&31, w>>5&31, w>>16&31
	wide := w>>31 == 1
	unknownOp := func() (uint64, bool, error) { return 0, false, runErr("an instruction %#08x it doesn't know", w) }
	// two reads the numbers of rn and rm
	two := func() (a, b uint64, err error) {
		if a, err = s.num(rn, wide); err == nil {
			b, err = s.num(rm, wide)
		}
		return a, b, err
	}
	switch {
	case w == 0xd503201f: // nop
	case w&0x1f000000 == 0x10000000: // adr, adrp
		off := uint64(int64(w>>5&0x7ffff<<2|w>>29&3) << 43 >> 43)
		if wide {
			s.set(rd, pc&^4095+off<<12, true)
		} else {
			s.set(rd, pc+off, true)
		}
	case w&0x1f800000 == 0x11000000: // add, sub, a number
		n := uint64(w >> 10 & 4095)
		if w>>22&1 == 1 {
			n <<= 12
		}
		sub, flags := w>>30&1 == 1, w>>29&1 == 1
		a := s.reg[rn]
		if a.obj != nil {
			switch {
			case n == 0 && !flags && wide: // mov
				s.reg[rd] = a
			case flags && sub && n == 0 && rd == 31: // compared with nil
				s.n, s.z, s.c, s.v = false, false, true, false
			default:
				return 0, false, runErr("a sum of an object")
			}
			break
		}
		if s.sw.blind(a.n) && (!wide || flags && n > 1) { // but whether it is nil, or -1
			return 0, false, runErr("a sum of an object")
		}
		if sub {
			n = s.add(a.n, ^n, true, wide, flags)
		} else {
			n = s.add(a.n, n, false, wide, flags)
		}
		if rd != 31 || !flags {
			s.reg[rd] = value{n: n}
		}
	case w&0x7f20fc00 == 0x4b000000 && wide && same(s.reg[rn], s.reg[rm]): // an object less itself
		s.set(rd, s.add(0, math.MaxUint64, true, true, w>>29&1 == 1), true)
	case w&0x1f200000 == 0x0b000000, w&0x1fe00000 == 0x0b200000: // add, sub, a register
		var a, b uint64
		stackToo := w>>21&1 == 1 // extended: of the stack's pointer too
		if stackToo && rn == 31 {
			a = s.reg[31].n
			b, err = s.num(rm, wide)
		} else {
			a, b, err = two()
		}
		if err != nil {
			return 0, false, err
		}
		sub, flags := w>>30&1 == 1, w>>29&1 == 1
		if stackToo {
			b = extended(b, w>>13&7) << (w >> 10 & 7)
		} else {
			b = shifted(b, w>>22&3, w>>10&63, wide)
		}
		if sub {
			b = ^b
		}
		out := s.add(a, b, sub, wide, flags)
		if rd == 31 && stackToo && !flags {
			s.reg[31] = value{n: out}
		} else {
			s.set(rd, out, wide)
		}
	case w&0x7fe0ffe0 == 0x2a0003e0: // mov
		switch {
		case rd == 31:
		case rm == 31:
			s.reg[rd] = value{}
		case wide:
			s.reg[rd] = s.reg[rm]
		default:
			var v uint64
			if v, err = s.num(rm, false); err != nil {
				return 0, false, err
			}
			s.set(rd, v, false)
		}
	case w&0x1f000000 == 0x0a000000: // and, orr, eor, ands and their nots
		a, b, err := two()
		if err != nil {
			return 0, false, err
		}
		b = shifted(b, w>>22&3, w>>10&63, wide)
		if w>>21&1 == 1 {
			b = ^b
		}
		s.logic(w, rd, a, b, wide)
	case w&0x1f800000 == 0x12000000: // and, orr, eor, ands, a number
		b, _, ok := mask(w>>22&1, w>>16&63, w>>10&63)
		if !ok {
			return unknownOp()
		}
		a, err := s.num(rn, wide)
		if err != nil {
			return 0, false, err
		}
		if rd == 31 && w>>29&3 != 3 {
			return unknownOp()
		}
		s.logic(w, rd, a, b, wide)
	case w&0x1f800000 == 0x12800000: // movn, movz, movk
		shift := w >> 21 & 3 * 16
		n := uint64(w>>5&0xffff) << shift
		switch w >> 29 & 3 {
		case 0:
			n = ^n
		case 2:
		case 3:
			old, err := s.num(rd, wide)
			if err != nil {
				return 0, false, err
			}
			n |= old &^ (0xffff << shift)
		default:
			return unknownOp()
		}
		s.set(rd, n, wide)
	case w&0x1f800000 == 0x13000000: // sbfm, bfm, ubfm: shifts, a part's own bits
		wm, tm, ok := mask(w>>22&1, w>>16&63, w>>10&63)
		a, err := s.num(rn, wide)
		if err != nil {
			return 0, false, err
		}
		if !ok || w>>22&1 != w>>31 {
			return unknownOp()
		}
		old, r, top := uint64(0), w>>16&63, w>>10&63
		if w>>29&3 == 1 {
			if old, err = s.num(rd, wide); err != nil {
				return 0, false, err
			}
		}
		bot := old&^wm | shifted(a, 3, r, wide)&wm
		switch w >> 29 & 3 {
		case 0:
			if a>>top&1 == 1 {
				old = math.MaxUint64
			}
		case 3:
			return unknownOp()
		}
		s.set(rd, old&^tm|bot&tm, wide)
	case w&0x7fa00000 == 0x13800000: // extr
		a, b, err := two()
		if err != nil {
			return 0, false, err
		}
		by, size := w>>10&63, uint32(32)
		if wide {
			size = 64
		}
		if by >= size {
			return unknownOp()
		}
		if by > 0 {
			b = b>>by | a<<(size-by)
		}
		s.set(rd, b, wide)
	case w&0x3fe00000 == 0x1a800000: // csel, csinc, csinv, csneg
		pick := rn
		yes := s.holds(w >> 12 & 15)
		if !yes {
			pick = rm
		}
		inc, inv := w>>10&3 == 1, w>>30&1 == 1
		if w>>10&3 > 1 {
			return unknownOp()
		}
		if yes || !inc && !inv {
			v := value{}
			if pick != 31 {
				v = s.reg[pick]
			}
			if v.obj != nil && !wide {
				return 0, false, runErr("a part of an object")
			}
			if v.obj != nil {
				if rd != 31 {
					s.reg[rd] = v
				}
				break
			}
			s.set(rd, v.n, wide)
			break
		}
		v, err := s.num(pick, wide)
		if err != nil {
			return 0, false, err
		}
		if inv {
			v = ^v
		}
		if inc {
			v++
		}
		s.set(rd, v, wide)
	case w&0x3fe00410 == 0x3a400000: // ccmn, ccmp
		if !s.holds(w >> 12 & 15) {
			s.n, s.z, s.c, s.v = w>>3&1 == 1, w>>2&1 == 1, w>>1&1 == 1, w&1 == 1
			break
		}
		a, err := s.num(rn, wide)
		b := uint64(rm)
		if err == nil && w>>11&1 == 0 {
			b, err = s.num(rm, wide)
		}
		if err != nil {
			return 0, false, err
		}
		if w>>30&1 == 1 {
			s.add(a, ^b, true, wide, true)
		} else {
			s.add(a, b, false, wide, true)
		}
	case w&0x7fe00000 == 0x1b000000: // madd, msub
		a, b, err := two()
		if err != nil {
			return 0, false, err
		}
		c, err := s.num(w>>10&31, wide)
		if err != nil {
			return 0, false, err
		}
		if w>>15&1 == 1 {
			c -= a * b
		} else {
			c += a * b
		}
		s.set(rd, c, wide)
	case w&0xffe00000 == 0x9b200000, w&0xffe00000 == 0x9ba00000: // smaddl, smsubl, umaddl, umsubl
		wide = false
		a, b, err := two()
		if err != nil {
			return 0, false, err
		}
		c, err := s.num(w>>10&31, true)
		if err != nil {
			return 0, false, err
		}
		if w>>23&1 == 0 {
			a, b = uint64(int64(int32(a))), uint64(int64(int32(b)))
		}
		if w>>15&1 == 1 {
			c -= a * b
		} else {
			c += a * b
		}
		s.set(rd, c, true)
	case w&0xffe0fc00 == 0x9b407c00, w&0xffe0fc00 == 0x9bc07c00: // smulh, umulh
		a, b, err := two()
		if err != nil {
			return 0, false, err
		}
		hi, _ := bits.Mul64(a, b)
		if w>>23&1 == 0 {
			if int64(a) < 0 {
				hi -= b
			}
			if int64(b) < 0 {
				hi -= a
			}
		}
		s.set(rd, hi, true)
	case w&0x7ffffc00 == 0x5ac00000, w&0x7ffffc00 == 0x5ac01000: // rbit, clz
		a, err := s.num(rn, wide)
		if err != nil {
			return 0, false, err
		}
		size := 32 << (w >> 31)
		if w>>12&1 == 1 {
			a = uint64(bits.LeadingZeros64(a) - 64 + size)
		} else {
			a = bits.Reverse64(a) >> (64 - size)
		}
		s.set(rd, a, wide)
	case w&0x7fe0f000 == 0x1ac00000 && w>>10&3 >= 2: // udiv, sdiv
		a, b, err := two()
		if err != nil {
			return 0, false, err
		}
		switch {
		case b == 0:
			a = 0
		case w>>10&1 == 0:
			a /= b
		case !wide:
			a = uint64(int64(int32(a)) / int64(int32(b)))
		case b == math.MaxUint64:
			a = -a
		default:
			a = uint64(int64(a) / int64(b))
		}
		s.set(rd, a, wide)
	case w&0x7fe0f000 == 0x1ac02000: // lsl, lsr, asr, ror, by a register
		a, b, err := two()
		if err != nil {
			return 0, false, err
		}
		s.set(rd, shifted(a, w>>10&3, uint32(b&63), wide), wide)
	case w&0xfc000000 == 0x14000000: // b
		to := pc + uint64(int64(w&0x3ffffff)<<38>>36)
		if name, ok := s.f.stubs[to]; ok {
			return 0, true, s.library(name)
		}
		return to, false, nil
	case w&0xfc000000 == 0x94000000: // bl
		to := pc + uint64(int64(w&0x3ffffff)<<38>>36)
		name, ok := s.f.stubs[to]
		if s.sw != nil {
			s.reg[30] = value{n: next}
			if !ok {
				return to, false, nil
			}
		} else if !ok {
			return 0, false, runErr("a call of another function")
		}
		return next, false, s.library(name)
	case s.sw != nil && w&0xffdffc1f == 0xd61f0000: // br, blr
		to := s.reg[rn].n
		call := w>>21&1 == 1
		if call {
			s.reg[30] = value{n: next}
		}
		if name, ok := s.f.stubs[to]; ok {
			return next, !call, s.library(name)
		}
		return to, false, nil
	case w&0xffe0001f == 0xd4200000: // brk
		return 0, false, runErr("a stop of the code's own")
	case w&0xff000010 == 0x54000000: // b.cond
		if s.holds(w & 15) {
			next = pc + uint64(int64(w>>5&0x7ffff)<<45>>43)
		}
	case w&0x7e000000 == 0x34000000: // cbz, cbnz
		zero := false
		if v := s.reg[rd]; rd == 31 {
			zero = true
		} else if v.obj == nil {
			zero = v.n == 0 || !wide && uint32(v.n) == 0
		}
		if zero == (w>>24&1 == 0) {
			next = pc + uint64(int64(w>>5&0x7ffff)<<45>>43)
		}
	case w&0x7e000000 == 0x36000000: // tbz, tbnz
		v, err := s.num(rd, true)
		bit := w>>31<<5 | w>>19&31
		if bit == 63 && s.reg[rd].obj == nil && s.sw.blind(s.reg[rd].n) { // no address has it set
			v, err = 0, nil
		}
		if err != nil {
			return 0, false, err
		}
		if v>>bit&1 == uint64(w>>24&1) {
			next = pc + uint64(int64(w>>5&0x3fff)<<50>>48)
		}
	case w == 0xd65f03c0: // ret
		return 0, true, nil
	case s.sw != nil && w&0xfffffc00 == 0xc89ffc00: // stlr
		v := s.reg[rd]
		if rd == 31 {
			v = value{}
		}
		return next, false, s.store(s.reg[rn], 0, 8, v)
	case w&0x0a000000 == 0x08000000:
		return next, false, s.memory(w, pc)
	case w&0x7f000000 == 0x1e000000, w&0x7f000000 == 0x1f000000:
		return next, false, s.float(w)
	case w&0xbfe0fc00 == 0x0ea01c00 && rn == rm: // mov, a vector
		s.vec[rd], s.high[rd] = s.vec[rn], 0
		if w>>30&1 == 1 {
			s.high[rd] = s.high[rn]
		}
	case w&0xffffffe0&^(31<<5) == 0x4e181c00: // mov, to the high half, kept in a Swift app's run
		if s.sw != nil {
			n, err := s.num(rn, true)
			if err != nil {
				return 0, false, err
			}
			s.high[rd] = n
		}
	case w&0x9ff80c00 == 0x0f000400: // movi, mvni
		n, ok := repeated(w)
		if !ok {
			return unknownOp()
		}
		s.vec[rd], s.high[rd] = n, 0
		if w>>30&1 == 1 {
			s.high[rd] = n
		}
	default:
		return unknownOp()
	}
	return next, false, nil
}

// same is whether a and b are one object, as far as is known: two
// called the same.
func same(a, b value) bool {
	x, ok := a.obj.(Object)
	y, ok2 := b.obj.(Object)
	return ok && ok2 && x != "" && x == y
}

// repeated is the 64 bits the instruction w, movi, sets each half of a
// vector to: a small number, over and over; false if it isn't one known.
func repeated(w uint32) (uint64, bool) {
	n, kind, not := uint64(w>>16&7<<5|w>>5&31), w>>12&15, w>>29&1 == 1
	switch {
	case kind&9 == 0: // of 32 bits each
		n <<= kind >> 1 & 3 * 8
		n |= n << 32
	case kind&13 == 8: // of 16
		n <<= kind >> 1 & 1 * 8
		n *= 0x0001000100010001
	case kind == 14 && !not: // of 8
		return n * 0x0101010101010101, true
	case kind == 14: // each bit a byte
		out := uint64(0)
		for i := range 8 {
			if n>>i&1 == 1 {
				out |= 0xff << (8 * i)
			}
		}
		return out, true
	default:
		return 0, false
	}
	if not {
		n = ^n
	}
	return n, true
}

func extended(v uint64, kind uint32) uint64 {
	switch kind {
	case 0:
		return uint64(uint8(v))
	case 1:
		return uint64(uint16(v))
	case 2:
		return uint64(uint32(v))
	case 4:
		return uint64(int64(int8(v)))
	case 5:
		return uint64(int64(int16(v)))
	case 6:
		return uint64(int64(int32(v)))
	}
	return v
}

// logic sets register rd to the and, or, exclusive or, or and with the
// flags, of a and b, as w says.
func (s *state) logic(w, rd uint32, a, b uint64, wide bool) {
	switch w >> 29 & 3 {
	case 0:
		a &= b
	case 1:
		a |= b
	case 2:
		a ^= b
	case 3:
		a &= b
		if !wide {
			a &= math.MaxUint32
			s.n = a>>31 == 1
		} else {
			s.n = a>>63 == 1
		}
		s.z, s.c, s.v = a == 0, false, false
	}
	s.set(rd, a, wide)
}

// load is the size bytes at address at: of the stack, or of the file. A
// class's or an object's own data is an object the run knows nothing of.
func (s *state) load(from value, off uint64, size int) (value, error) {
	if s.app != nil {
		if v, ok := s.app.load(from, off, size); ok {
			return v, nil
		}
	}
	if s.sw != nil {
		return s.sw.load(from.n+off, size)
	}
	if from.obj != nil {
		if size != 8 {
			return value{}, runErr("a number of an object's own")
		}
		return value{obj: Object("")}, nil
	}
	at := from.n + off
	if at >= stack/2 {
		v, ok := s.mem[place{at, size}]
		if !ok {
			return value{}, runErr("a part of the stack it hasn't set")
		}
		return v, nil
	}
	if sec, _ := s.f.in(at, ""); sec != nil && size == 8 {
		switch {
		case sec.name == "__objc_selrefs":
			return value{n: s.f.ptr(at)}, nil
		case sec.name == "__objc_classrefs", sec.name == "__got", sec.name == "__objc_superrefs":
			return value{obj: Object("")}, nil
		}
	}
	b := s.f.bytes(at, size)
	if b == nil {
		return value{}, runErr("an address out of the file")
	}
	var word [8]byte
	copy(word[:], b)
	return value{n: binary.LittleEndian.Uint64(word[:])}, nil
}

func (s *state) store(to value, off uint64, size int, v value) error {
	if s.sw != nil {
		return s.sw.store(to.n+off, size, v.n)
	}
	at := to.n + off
	if s.app != nil && s.app.store(to, off, size, v) {
		return nil
	}
	if to.obj != nil || at < stack/2 {
		return runErr("a change outside the stack")
	}
	for k := range s.mem {
		if k.at < at+uint64(size) && at < k.at+uint64(k.size) {
			delete(s.mem, k)
		}
	}
	if v.obj != nil && size != 8 {
		return runErr("a part of an object")
	}
	if len(s.mem) > maxPlaces {
		return runErr("too much on the stack")
	}
	s.mem[place{at, size}] = v
	return nil
}

// memory does the load or store w, at address pc.
func (s *state) memory(w uint32, pc uint64) error {
	rd, rn, rt2 := w&31, w>>5&31, w>>10&31
	vector := w>>26&1 == 1
	// get and put move size bytes between a register and memory; a
	// vector's 16 are its low 8, all a run keeps of one
	get := func(r uint32, base value, off uint64, size int, signed, wide bool) error {
		v, err := s.load(base, off, min(size, 8))
		if err != nil {
			return err
		}
		if vector {
			if v.obj != nil {
				return runErr("an object as a fraction")
			}
			s.vec[r], s.high[r] = v.n, 0
			if size == 16 && s.sw != nil {
				v, err = s.load(base, off+8, 8)
				s.high[r] = v.n
			}
			return err
		}
		if signed {
			by := 64 - 8*size
			v.n = uint64(int64(v.n<<by) >> by)
			if !wide {
				v.n &= math.MaxUint32
			}
		}
		if r != 31 {
			s.reg[r] = v
		}
		return nil
	}
	put := func(r uint32, base value, off uint64, size int) error {
		var v value
		switch {
		case vector:
			v.n = s.vec[r]
		case r != 31:
			v = s.reg[r]
		}
		if size < 8 {
			if s.sw != nil && !vector && vague(v.n) {
				return runErr("a part of an object")
			}
			v.n &= 1<<(8*size) - 1
		}
		if size == 16 && s.sw != nil {
			if err := s.store(base, off+8, 8, value{n: s.high[r]}); err != nil {
				return err
			}
		}
		return s.store(base, off, min(size, 8), v)
	}
	switch {
	case w&0x3b000000 == 0x18000000: // ldr, of an address of its own
		at := pc + uint64(int64(w>>5&0x7ffff)<<45>>43)
		switch w >> 30 {
		case 0:
			return get(rd, value{}, at, 4, false, false)
		case 1:
			return get(rd, value{}, at, 8, false, true)
		case 2:
			if !vector {
				return get(rd, value{}, at, 4, true, true)
			}
			return get(rd, value{}, at, 16, false, true)
		}
		return nil // prfm
	case w&0x3a000000 == 0x28000000: // stp, ldp
		size := 8
		signed := false
		switch w >> 30 {
		case 0:
			size = 4
		case 1:
			signed = !vector
			if signed {
				size = 4
			}
		case 2:
			if vector {
				size = 16
			}
		default:
			return runErr("an instruction %#08x it doesn't know", w)
		}
		off := uint64(int64(w>>15&0x7f) << 57 >> 57 * int64(size))
		mode := w >> 23 & 3 // 1 after, 2 at the offset, 3 before, 0 as 2
		base, at := s.reg[rn], off
		if mode == 1 {
			at = 0
		}
		if mode&1 == 1 {
			if base.obj != nil {
				return runErr("a sum of an object")
			}
			s.reg[rn].n += off
		}
		for i, r := range []uint32{rd, rt2} {
			var err error
			if w>>22&1 == 1 {
				err = get(r, base, at+uint64(i*size), size, signed, true)
			} else {
				err = put(r, base, at+uint64(i*size), size)
			}
			if err != nil {
				return err
			}
		}
		return nil
	case w&0x3a000000 == 0x38000000: // ldr, str
		size := 1 << (w >> 30)
		opc := w >> 22 & 3
		load, signed, wide := opc != 0, false, true
		if vector {
			if opc >= 2 {
				if size != 1 {
					return runErr("an instruction %#08x it doesn't know", w)
				}
				size = 16
			}
			load = opc&1 == 1
		} else if opc >= 2 {
			if w>>30 == 3 {
				return nil // prfm
			}
			signed, wide = true, opc == 2
		}
		base := s.reg[rn]
		var off uint64
		switch {
		case w>>24&1 == 1:
			off = uint64(w>>10&4095) * uint64(size)
		case w>>21&1 == 0:
			n := uint64(int64(w>>12&0x1ff) << 55 >> 55)
			mode := w >> 10 & 3 // 0 and 2 at the offset, 1 after, 3 before
			if mode != 1 {
				off = n
			}
			if mode&1 == 1 {
				if base.obj != nil {
					return runErr("a sum of an object")
				}
				s.reg[rn].n += n
			}
		case w>>10&3 == 2:
			n, err := s.num(w>>16&31, true)
			if err != nil {
				return err
			}
			off = extended(n, w>>13&7)
			if w>>12&1 == 1 {
				off *= uint64(size)
			}
		default:
			return runErr("an instruction %#08x it doesn't know", w)
		}
		if load {
			return get(rd, base, off, size, signed, wide)
		}
		return put(rd, base, off, size)
	}
	return runErr("an instruction %#08x it doesn't know", w)
}

// float does w, an instruction of numbers with fractions.
func (s *state) float(w uint32) error {
	rd, rn, rm := w&31, w>>5&31, w>>16&31
	bad := runErr("an instruction %#08x it doesn't know", w)
	kind := w >> 22 & 3 // 0 of 32 bits, 1 of 64
	if kind > 1 {
		return bad
	}
	wide := w>>31 == 1
	double := kind == 1
	get := func(r uint32) float64 {
		if double {
			return math.Float64frombits(s.vec[r])
		}
		return float64(math.Float32frombits(uint32(s.vec[r])))
	}
	put := func(v float64, double bool) {
		if double {
			s.vec[rd] = math.Float64bits(v)
		} else {
			s.vec[rd] = uint64(math.Float32bits(float32(v)))
		}
	}
	if w>>24&31 == 0x1f { // fmadd, fmsub, fnmadd, fnmsub
		a, b, c := get(rn), get(rm), get(w>>10&31)
		if w>>15&1 != w>>21&1 {
			a = -a
		}
		if w>>21&1 == 1 {
			c = -c
		}
		if !double { // rounded once
			put(float64(float32(math.FMA(a, b, c))), false)
			return nil
		}
		put(math.FMA(a, b, c), true)
		return nil
	}
	if w>>21&1 == 0 {
		return bad
	}
	op := w >> 16 & 31
	switch {
	case w>>10&63 == 0: // to and from whole numbers
		switch op {
		case 2, 3: // scvtf, ucvtf
			n, err := s.num(rn, wide)
			if err != nil {
				return err
			}
			signed := op == 2
			if signed && !wide {
				n = uint64(int64(int32(n)))
			}
			switch {
			case signed && double:
				put(float64(int64(n)), true)
			case signed:
				s.vec[rd] = uint64(math.Float32bits(float32(int64(n))))
			case double:
				put(float64(n), true)
			default:
				s.vec[rd] = uint64(math.Float32bits(float32(n)))
			}
		case 0, 4, 8, 16, 24: // fcvtns, fcvtas, fcvtps, fcvtms, fcvtzs
			v := map[uint32]func(float64) float64{0: math.RoundToEven, 4: math.Round, 8: math.Ceil, 16: math.Floor, 24: math.Trunc}[op](get(rn))
			lo, hi := float64(math.MinInt32), float64(math.MaxInt32)
			if wide {
				lo, hi = math.MinInt64, math.MaxInt64
			}
			var n int64
			switch {
			case math.IsNaN(v):
			case v <= lo:
				n = int64(lo)
			case v >= hi && wide:
				n = math.MaxInt64
			case v >= hi:
				n = math.MaxInt32
			default:
				n = int64(v)
			}
			s.set(rd, uint64(n), wide)
		case 6: // fmov, out
			s.set(rd, s.vec[rn], wide)
		case 7: // fmov, in
			n, err := s.num(rn, wide)
			if err != nil {
				return err
			}
			s.vec[rd] = n
		default:
			return bad
		}
	case wide:
		return bad
	case w>>10&31 == 16: // one's own
		v := get(rn)
		switch w >> 15 & 63 {
		case 0:
		case 1:
			v = math.Abs(v)
		case 2:
			v = -v
		case 3:
			v = math.Sqrt(v)
		case 4, 5: // fcvt
			put(v, w>>15&1 == 1)
			return nil
		case 8, 14, 15: // frintn, frintx, frinti: to the nearest
			v = math.RoundToEven(v)
		case 9:
			v = math.Ceil(v)
		case 10:
			v = math.Floor(v)
		case 11:
			v = math.Trunc(v)
		case 12:
			v = math.Round(v)
		default:
			return bad
		}
		put(v, double)
	case w>>10&15 == 8: // fcmp
		a, b := get(rn), 0.0
		if w>>3&1 == 0 {
			b = get(rm)
		}
		s.n, s.z, s.c, s.v = a < b, a == b, !(a < b), math.IsNaN(a) || math.IsNaN(b)
	case w>>10&7 == 4 && rn == 0: // fmov, a number
		i := w >> 13 & 0xff
		v := float64(16+i&15) / 16 * math.Pow(2, float64(int(i>>4&7^4)-3))
		if i>>7 == 1 {
			v = -v
		}
		put(v, double)
	case w>>10&3 == 3: // fcsel
		if s.holds(w >> 12 & 15) {
			put(get(rn), double)
		} else {
			put(get(rm), double)
		}
	case w>>10&3 == 2:
		a, b := get(rn), get(rm)
		switch w >> 12 & 15 {
		case 0:
			a *= b
		case 1:
			a /= b
		case 2:
			a += b
		case 3:
			a -= b
		case 4, 6:
			a = math.Max(a, b)
		case 5, 7:
			a = math.Min(a, b)
		case 8:
			a = -(a * b)
		default:
			return bad
		}
		put(a, double)
	default:
		return bad
	}
	return nil
}

// library does the call of a library's function name.
func (s *state) library(name string) error {
	if s.sw != nil {
		return s.swiftCall(name)
	}
	return s.call(name)
}

// call does the call of the library's function name, its arguments in the
// registers: what comes back is in register 0.
func (s *state) call(name string) error {
	if s.app != nil {
		if done, err := s.app.call(s, name); done {
			return err
		}
	}
	switch name {
	case "_objc_msgSend":
		return s.send()
	case "_objc_release", "_objc_autoreleasePoolPop":
		s.after(value{})
		return nil
	case "_objc_retain", "_objc_autorelease", "_objc_retainAutorelease", "_objc_retainAutoreleasedReturnValue",
		"_objc_autoreleaseReturnValue", "_objc_retainAutoreleaseReturnValue", "_objc_unsafeClaimAutoreleasedReturnValue",
		"_objc_claimAutoreleasedReturnValue":
		s.after(s.reg[0])
		return nil
	case "_objc_autoreleasePoolPush":
		s.after(value{obj: Object("")})
		return nil
	}
	return runErr("a call it doesn't know, %s", strings.TrimPrefix(name, "_"))
}

// after sets register 0 to v and clears what calls needn't keep.
func (s *state) after(v value) {
	s.reg[0] = v
	for r := 1; r < 18; r++ {
		s.reg[r] = value{}
	}
}

// text is the text of a value that is a string or a number, or a
// constant string's address.
func (s *state) text(v value) (string, bool) {
	switch o := v.obj.(type) {
	case string:
		return o, true
	case number:
		return o.text, true
	case nil:
		return s.f.constant(v.n)
	}
	return "", false
}

// send answers the message of register 1 to the object in register 0.
func (s *state) send() error {
	if s.reg[1].obj != nil {
		return runErr("a message it can't tell")
	}
	sel := s.f.cstring(s.reg[1].n)
	to := s.reg[0]
	if to.obj == nil && to.n == 0 { // nil answers any with nil
		s.vec[0] = 0
		s.after(value{})
		return nil
	}
	own, isText := s.text(to)
	_, known := to.obj.(Object)
	arg := func(r int) (string, error) {
		t, ok := s.text(s.reg[r])
		if !ok {
			return "", runErr("%s of an object it knows nothing of", sel)
		}
		return t, nil
	}
	whole := func(n int64) { s.after(value{obj: number{strconv.FormatInt(n, 10)}}) }
	switch sel {
	case "copy", "description":
		s.after(to)
		return nil
	case "objectForKey:", "objectForKeyedSubscript:", "valueForKey:":
		k, err := arg(2)
		if err != nil {
			return err
		}
		if !known {
			return runErr("%s of no dictionary", sel)
		}
		if !strings.HasPrefix(k, "$") { // a dictionary of a dictionary's
			s.after(value{obj: Object("")})
			return nil
		}
		v, ok := s.writes[k]
		if !ok && s.host.Get != nil {
			v, ok = s.host.Get(k)
		}
		if !ok {
			s.after(value{})
			return nil
		}
		s.after(value{obj: v})
		return nil
	case "setObject:forKey:", "setObject:forKeyedSubscript:", "setValue:forKey:":
		v, err := arg(2)
		if err != nil {
			return err
		}
		k, err := arg(3)
		if err != nil {
			return err
		}
		if !known || !strings.HasPrefix(k, "$") {
			return runErr("a change of what is no variable")
		}
		if _, ok := s.writes[k]; !ok {
			s.order = append(s.order, k)
		}
		s.writes[k] = v
		s.after(value{})
		return nil
	case "isEqual:", "isEqualToString:", "isEqualToNumber:":
		same := false
		if a := s.reg[2]; a.obj != nil || a.n != 0 {
			t, err := arg(2)
			if err != nil {
				return err
			}
			if !isText {
				return runErr("%s of an object it knows nothing of", sel)
			}
			_, a1 := to.obj.(number)
			_, b1 := a.obj.(number)
			same = a1 == b1 && t == own
		}
		n := uint64(0)
		if same {
			n = 1
		}
		s.after(value{n: n})
		return nil
	case "integerValue", "longLongValue", "intValue", "length", "floatValue", "doubleValue", "boolValue", "stringValue":
		if !isText {
			return runErr("%s of an object it knows nothing of", sel)
		}
		n := whole64(own)
		switch sel {
		case "length":
			if strings.IndexFunc(own, func(r rune) bool { return r > 0x7f }) >= 0 {
				return runErr("the length of a string not of ASCII")
			}
			n = int64(len(own))
		case "intValue":
			n = int64(uint32(max(math.MinInt32, min(math.MaxInt32, n))))
		case "boolValue":
			return runErr("a message it doesn't know, %s", sel)
		case "stringValue":
			s.after(value{obj: own})
			return nil
		case "floatValue", "doubleValue":
			v := fraction(own)
			s.after(value{})
			s.vec[0] = math.Float64bits(v)
			if sel == "floatValue" {
				s.vec[0] = uint64(math.Float32bits(float32(v)))
			}
			return nil
		}
		s.after(value{n: uint64(n)})
		return nil
	case "numberWithInt:", "numberWithInteger:", "numberWithLong:":
		n, err := s.num(2, true)
		if err != nil {
			return err
		}
		if sel == "numberWithInt:" {
			n = uint64(int64(int32(n)))
		}
		whole(int64(n))
		return nil
	case "stringWithString:":
		t, err := arg(2)
		if err != nil {
			return err
		}
		s.after(value{obj: t})
		return nil
	case "stringWithFormat:":
		t, err := arg(2)
		if err != nil {
			return err
		}
		if t, err = s.format(t); err != nil {
			return err
		}
		s.after(value{obj: t})
		return nil
	}
	if sel == "" || strings.Contains(sel, ":") || !known {
		return runErr("a message it doesn't know, %s", sel)
	}
	s.after(value{obj: Object("")}) // an object's own, as a property's
	return nil
}

// format is the string the format t makes of the arguments on the stack.
func (s *state) format(t string) (string, error) {
	var out strings.Builder
	at := uint64(0)
	for {
		before, after, more := strings.Cut(t, "%")
		out.WriteString(before)
		if !more {
			return out.String(), nil
		}
		t = after
		if strings.HasPrefix(t, "%") {
			out.WriteString("%")
			t = t[1:]
			continue
		}
		verb, size := "", 0
		for _, v := range []struct {
			verb string
			size int
		}{{"lld", 8}, {"li", 8}, {"ld", 8}, {"zd", 8}, {"d", 4}, {"i", 4}, {"@", 8}} {
			if strings.HasPrefix(t, v.verb) {
				verb, size = v.verb, v.size
				break
			}
		}
		if verb == "" {
			return "", runErr("a format it doesn't know")
		}
		t = t[len(verb):]
		v, err := s.load(s.reg[31], at, 8)
		if err != nil && size == 4 {
			v, err = s.load(s.reg[31], at, 4)
		}
		if err != nil {
			return "", err
		}
		at += 8
		switch {
		case verb == "@":
			x, ok := s.text(v)
			if !ok {
				return "", runErr("a format of an object it knows nothing of")
			}
			out.WriteString(x)
		case v.obj != nil:
			return "", runErr("an object for a number")
		case size == 4:
			out.WriteString(strconv.Itoa(int(int32(v.n))))
		default:
			out.WriteString(strconv.FormatInt(int64(v.n), 10))
		}
	}
}

// whole64 is the whole number text starts with, after spaces, as a string's
// integerValue: 0 if none, the nearest if it is too large.
func whole64(text string) int64 {
	text = strings.TrimLeft(text, " \t\n\r")
	i := 0
	if strings.HasPrefix(text, "-") || strings.HasPrefix(text, "+") {
		i = 1
	}
	for i < len(text) && text[i] >= '0' && text[i] <= '9' {
		i++
	}
	n, _ := strconv.ParseInt(text[:i], 10, 64) // of a number too large, the nearest
	return n
}

// fraction is the number text starts with, as a string's doubleValue.
func fraction(text string) float64 {
	text = strings.TrimLeft(text, " \t\n\r")
	for i := len(text); i > 0; i-- {
		if strings.IndexByte(".0123456789", text[i-1]) < 0 {
			continue
		}
		if strings.ContainsAny(text[:i], "xXpPnN_") {
			continue
		}
		if v, err := strconv.ParseFloat(text[:i], 64); err == nil {
			return v
		}
	}
	return 0
}
