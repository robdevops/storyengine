// Package machocode reads the strings an iPhone app's compiled code
// loads and what it does with them, function by function: its Mach-O
// executable's 64-bit ARM code, from Swift or Objective-C. It follows
// only the values that lead to a string or a small number, along the
// code's order, and the calls, stores and branches that use them; it
// runs nothing.
package machocode

import (
	"bytes"
	"debug/macho"
	"encoding/binary"
	"errors"
	"unicode/utf8"
)

// Op is one thing a function does.
type Op struct {
	At  uint64
	Str string // the string it loads, or of a short Swift one uses; or that Set or Then is of
	// Set is whether it stores the number Num just after the string
	// Str: an entry of a table from strings to an enum's cases.
	Set bool
	// Call is the function it calls, 0 if none, with its first
	// argument: the number Num, or, if Pass, the function's own first.
	Call uint64
	Pass bool
	Num  int // -1 if not known
	// Then and Else are where the code goes on if a string is the same
	// as Str, which the call compares it with, and if not; 0 if the call
	// is of no such kind.
	Then, Else uint64
}

// Func is a function's ops, in the order of its code.
type Func struct {
	At  uint64
	Ops []Op
	// Cases is the string it gives for each number its first argument
	// can be: the names of an enum's cases. nil if it isn't such a one.
	Cases []string

	code []byte
	img  *image
}

const (
	maxString = 1 << 10 // the longest string read
	maxCases  = 1 << 10 // the most cases of an enum read
	maxPath   = 256     // the most instructions Path follows
	// bias is what Swift takes from the address of a string that isn't
	// short: its object's header, before its bytes.
	bias = 32
)

var errNoCode = errors.New("no 64-bit ARM code that can be read")

// Read gives each function of the executable b, sorted by address. One encrypted, or for other processors only, has none that
// can be read.
func Read(b []byte) ([]Func, error) {
	f, err := open(b)
	if err != nil {
		return nil, err
	}
	text := f.Section("__text")
	if text == nil {
		return nil, errNoCode
	}
	code, err := text.Data()
	if err != nil {
		return nil, err
	}
	img := newImage(f)
	starts := functionStarts(f, b)
	if len(starts) == 0 {
		return nil, errNoCode
	}
	var out []Func
	for i, s := range starts {
		end := text.Addr + uint64(len(code))
		if i+1 < len(starts) {
			end = min(end, starts[i+1])
		}
		if s < text.Addr || s >= end {
			continue
		}
		fn := Func{At: s, code: code[s-text.Addr : end-text.Addr], img: img}
		fn.read()
		out = append(out, fn)
	}
	return out, nil
}

// HeadSize is how much of an executable's start Only32 needs.
const HeadSize = 4 << 10

// Only32 reports whether the executable that starts with head, its first
// HeadSize bytes or all of it, holds code for 32-bit processors only, as
// its header says: encrypted or not. It is false for what is no such
// file, or is cut short in its header.
func Only32(head []byte) bool {
	const (
		fatHeader, fatArch     = 8, 20
		fatHeader64, fatArch64 = 0xcafebabf, 32
		cpu64                  = 1 << 24 // the bit of a processor's number that says it is a 64-bit one
	)
	if len(head) < fatHeader {
		return false
	}
	if binary.LittleEndian.Uint32(head) == macho.Magic32 {
		return true
	}
	size := fatArch
	switch binary.BigEndian.Uint32(head) {
	case macho.MagicFat:
	case fatHeader64:
		size = fatArch64
	default:
		return false
	}
	n, list := binary.BigEndian.Uint32(head[4:]), head[fatHeader:]
	if n == 0 || uint64(n)*uint64(size) > uint64(len(list)) {
		return false
	}
	for i := range int(n) {
		if binary.BigEndian.Uint32(list[i*size:])&cpu64 != 0 {
			return false
		}
	}
	return true
}

// open is b's 64-bit ARM executable, its code not encrypted.
func open(b []byte) (*macho.File, error) {
	var f *macho.File
	if fat, err := macho.NewFatFile(bytes.NewReader(b)); err == nil {
		for _, a := range fat.Arches {
			if a.Cpu == macho.CpuArm64 {
				f = a.File
			}
		}
	} else if f, err = macho.NewFile(bytes.NewReader(b)); err != nil {
		return nil, err
	}
	if f == nil || f.Cpu != macho.CpuArm64 {
		return nil, errNoCode
	}
	for _, l := range f.Loads {
		if raw := l.Raw(); len(raw) >= 20 && f.ByteOrder.Uint32(raw) == lcEncryption64 && f.ByteOrder.Uint32(raw[16:]) != 0 {
			return nil, errNoCode
		}
	}
	return f, nil
}

const (
	lcFunctionStarts = 0x26
	lcEncryption64   = 0x2c
)

// functionStarts is the address each function of f starts at, in order,
// as the linker lists them.
func functionStarts(f *macho.File, b []byte) []uint64 {
	text := f.Segment("__TEXT")
	if text == nil {
		return nil
	}
	link := f.Segment("__LINKEDIT")
	if link == nil {
		return nil
	}
	for _, l := range f.Loads {
		raw := l.Raw()
		if len(raw) < 16 || f.ByteOrder.Uint32(raw) != lcFunctionStarts {
			continue
		}
		off, size := uint64(f.ByteOrder.Uint32(raw[8:])), uint64(f.ByteOrder.Uint32(raw[12:]))
		if off < link.Offset || off+size > link.Offset+link.Filesz || size > uint64(len(b)) {
			return nil
		}
		data := make([]byte, size)
		if _, err := link.ReadAt(data, int64(off-link.Offset)); err != nil {
			return nil
		}
		var out []uint64
		for at := text.Addr; len(data) > 0; {
			d, n := binary.Uvarint(data)
			if n <= 0 || d == 0 {
				break
			}
			at += d
			data = data[n:]
			out = append(out, at)
		}
		return out
	}
	return nil
}

// image is where a file's strings are.
type image struct {
	order binary.ByteOrder
	all   []section // all that is read-only
	text  []section // of C strings
	cf    []section // of Objective-C's constant strings
}

type section struct {
	addr uint64
	data []byte
}

func newImage(f *macho.File) *image {
	img := &image{order: f.ByteOrder}
	for _, s := range f.Sections {
		var to *[]section
		if s.Seg == "__TEXT" {
			if d, err := s.Data(); err == nil {
				img.all = append(img.all, section{s.Addr, d})
			}
		}
		switch {
		case s.Name == "__cstring", s.Name == "__const" && s.Seg == "__TEXT":
			to = &img.text
		case s.Name == "__cfstring":
			to = &img.cf
		default:
			continue
		}
		if d, err := s.Data(); err == nil {
			*to = append(*to, section{s.Addr, d})
		}
	}
	return img
}

// at is the string at address a: a C string's start, or an Objective-C
// constant string.
func (img *image) at(a uint64) string {
	for _, s := range img.cf {
		if i, n := a-s.addr, uint64(len(s.data)); a >= s.addr && i%32 == 0 && i < n && n-i >= 32 {
			// the low bits of the pointer: the rest can hold a fixup's
			return img.cstring(img.order.Uint64(s.data[i+16:]) & (1<<36 - 1))
		}
	}
	return img.cstring(a)
}

// bytes is the n bytes at address a; nil if they aren't all there.
func (img *image) bytes(a uint64, n int) []byte {
	for _, s := range img.all {
		if i, all := a-s.addr, uint64(len(s.data)); a >= s.addr && i < all && all-i >= uint64(n) {
			return s.data[i:][:n]
		}
	}
	return nil
}

func (img *image) cstring(a uint64) string {
	for _, s := range img.text {
		i := a - s.addr
		if a < s.addr || i >= uint64(len(s.data)) || i > 0 && s.data[i-1] != 0 {
			continue
		}
		d := s.data[i:min(uint64(len(s.data)), i+maxString)]
		if n := bytes.IndexByte(d, 0); n > 0 && utf8.Valid(d[:n]) {
			return string(d[:n])
		}
	}
	return ""
}

// short is the short Swift string whose two words are lo and hi: up to
// 15 bytes, then 0xE0 and their number.
func short(lo, hi uint64) string {
	n := int(hi>>56) - 0xe0
	if n < 1 || n > 15 {
		return ""
	}
	var b [16]byte
	binary.LittleEndian.PutUint64(b[:], lo)
	binary.LittleEndian.PutUint64(b[8:], hi)
	for _, c := range b[n:15] {
		if c != 0 {
			return ""
		}
	}
	for _, c := range b[:n] {
		if c < 0x20 || c > 0x7e {
			return ""
		}
	}
	return string(b[:n])
}

// maxPairs is the most pairs a list Pairs reads has.
const maxPairs = 256

// Pairs gives each list of pairs of short Swift strings that lies ready
// in the executable b, like the names of some keys: the number of
// pairs and twice it, then their strings. These lie beside the code, not
// in it, so one encrypted has them too.
func Pairs(b []byte) [][][2]string {
	var out [][][2]string
	word := binary.LittleEndian.Uint64
	for at := 0; len(b)-at >= 16; at += 8 {
		n := word(b[at:])
		if n < 2 || n > maxPairs || word(b[at+8:]) != 2*n || uint64(len(b)-at-16) < 32*n {
			continue
		}
		list := make([][2]string, 0, n)
		for p := b[at+16:]; uint64(len(list)) < n; p = p[32:] {
			k, v := short(word(p), word(p[8:])), short(word(p[16:]), word(p[24:]))
			if k == "" || v == "" {
				break
			}
			list = append(list, [2]string{k, v})
		}
		if uint64(len(list)) == n {
			out = append(out, list)
			at += int(8 + 32*n)
		}
	}
	return out
}

// value is what a register or a place in memory holds: the number n, or,
// if of isn't 0, n more than an unknown one, of, each unknown its own.
type value struct {
	of int
	n  uint64
}

// entry is the unknown a function's first argument is.
const entry = 1

// table is a value read from a table of jumps, at the place a function's
// first argument and off say.
type table struct {
	at     uint64
	size   int
	signed bool
	off    uint64
	base   uint64 // what the jump adds it to, shifted
	shift  int
}

// machine is what is known of a function's registers and of the memory
// it stores to, as its code is read.
type machine struct {
	img  *image
	next int
	reg  [32]value // 31 is the stack pointer
	tab  map[uint32]table
	mem  map[value]uint64
	ops  []Op
}

func (f *Func) machine() *machine {
	m := &machine{img: f.img, next: entry}
	m.forget(0, 31)
	return m
}

// forget makes registers from to last hold values not known.
func (m *machine) forget(from, last int) {
	for r := from; r <= last; r++ {
		m.reg[r] = value{of: m.next}
		m.next++
		delete(m.tab, uint32(r))
	}
}

func (m *machine) set(r uint32, v value) {
	if r != 31 {
		m.reg[r] = v
		delete(m.tab, r)
	}
}

// addr is register r set to address a, and the string there, which
// a pointer of Swift's being bias less than its address.
func (m *machine) addr(at uint64, r uint32, a uint64) {
	m.set(r, value{n: a})
	s := m.img.at(a)
	if s == "" {
		s = m.img.cstring(a + bias)
	}
	if s != "" {
		m.ops = append(m.ops, Op{At: at, Str: s, Num: -1})
	}
}

// swift is the Swift string whose two words are lo and hi, and whether
// it is a short one.
func (img *image) swift(lo, hi uint64) (string, bool) {
	if s := short(lo, hi); s != "" {
		return s, true
	}
	if hi>>60 == 8 {
		if s := img.cstring(hi&(1<<60-1) + bias); uint64(len(s)) == lo&(1<<48-1) {
			return s, false
		}
	}
	return "", false
}

// pair is the string registers a and a+1 hold.
func (m *machine) pair(a int) (string, bool) {
	if m.reg[a].of != 0 || m.reg[a+1].of != 0 {
		return "", false
	}
	return m.img.swift(m.reg[a].n, m.reg[a+1].n)
}

// store is v stored, a word, at place to.
func (m *machine) store(at uint64, to, v value) {
	if v.of != 0 {
		delete(m.mem, to)
		return
	}
	if m.mem == nil {
		m.mem = map[value]uint64{}
	}
	m.mem[to] = v.n
	for _, lo := range []value{to, {to.of, to.n - 8}} {
		a, ok := m.mem[lo]
		b, ok2 := m.mem[value{lo.of, lo.n + 8}]
		if s := short(a, b); ok && ok2 && s != "" {
			m.ops = append(m.ops, Op{At: at, Str: s, Num: -1})
		}
	}
}

// storeByte is v stored, a byte, at place to, perhaps after a string.
func (m *machine) storeByte(at uint64, to, v value) {
	a, ok := m.mem[value{to.of, to.n - 16}]
	b, ok2 := m.mem[value{to.of, to.n - 8}]
	if v.of != 0 || !ok || !ok2 {
		return
	}
	if s, _ := m.img.swift(a, b); s != "" {
		m.ops = append(m.ops, Op{At: at, Str: s, Set: true, Num: int(v.n & 0xff)})
	}
}

// call is a call of the function to, at address at.
func (m *machine) call(at, to uint64) {
	for r := range 7 { // a short string passed
		if s, isShort := m.pair(r); isShort {
			m.ops = append(m.ops, Op{At: at, Str: s, Num: -1})
		}
	}
	o := Op{At: at, Call: to, Num: -1, Pass: m.reg[0] == value{of: entry}}
	if m.reg[0].of == 0 && m.reg[0].n < maxCases {
		o.Num = int(m.reg[0].n)
	}
	m.ops = append(m.ops, o)
	m.forget(0, 18) // not kept by the callee
}

// step is what the instruction w, at address pc, does; one that goes
// elsewhere only calls.
func (m *machine) step(w uint32, pc uint64) {
	rd, rn, rm := w&31, w>>5&31, w>>16&31
	wide := w>>31 == 1
	switch {
	case w&0x9f000000 == 0x10000000: // adr
		m.addr(pc, rd, pc+uint64(imm21(w)))
	case w&0x9f000000 == 0x90000000: // adrp
		m.set(rd, value{n: pc&^4095 + uint64(imm21(w)<<12)})
	case w&0x7f800000 == 0x11000000, w&0x7f800000 == 0x51000000: // add, sub, a number
		n := uint64(w >> 10 & 4095)
		if w>>22&1 == 1 {
			n <<= 12
		}
		v := m.reg[rn]
		if w>>30&1 == 1 {
			v.n -= n
		} else if v.n += n; v.of == 0 && wide && rd != 31 {
			m.addr(pc, rd, v.n)
			return
		}
		if rd == 31 {
			m.reg[31] = v
		}
		m.set(rd, v)
	case w&0x7fe0ffe0 == 0x2a0003e0: // mov
		if rm == 31 {
			m.set(rd, value{})
		} else {
			m.set(rd, m.reg[rm])
		}
	case w&0xfffffc00 == 0x12001c00, w&0xfffffc00 == 0x92401c00: // and 0xff: an enum's case, a byte
		m.set(rd, m.reg[rn])
	case w&0xff800000 == 0xb2000000 && m.reg[rn].of == 0 && rd != 31: // orr, a number
		v := value{n: bitmask(w)}
		if rn != 31 {
			v.n |= m.reg[rn].n
		}
		m.set(rd, v)
	case w&0xffe0fc00 == 0xaa000000 && m.reg[rn].of == 0 && m.reg[w>>16&31].of == 0 && rn != 31 && w>>16&31 != 31: // orr
		m.set(rd, value{n: m.reg[rn].n | m.reg[w>>16&31].n})
	case w&0x7f800000 == 0x52800000, w&0x7f800000 == 0x12800000: // movz, movn
		v := uint64(w>>5&0xffff) << (w >> 21 & 3 * 16)
		if w>>30&1 == 0 {
			v = ^v
		}
		if !wide {
			v &= 1<<32 - 1
		}
		m.set(rd, value{n: v})
	case w&0x7f800000 == 0x72800000 && m.reg[rd].of == 0: // movk
		shift := w >> 21 & 3 * 16
		m.set(rd, value{n: m.reg[rd].n&^(0xffff<<shift) | uint64(w>>5&0xffff)<<shift})
	case w&0xffe0fc00 == 0x8b000000 && m.reg[rn].of == 0 && rn != 31, w&0xffe0fc00 == 0x8b000800 && m.reg[rn].of == 0 && rn != 31: // add, a jump's
		t, ok := m.tab[rm]
		n := m.reg[rn].n
		m.forget(int(rd), int(min(rd, 30)))
		if ok && rd != 31 {
			t.base, t.shift = n, int(w>>10&63)
			m.tab[rd] = t
		}
	case w&0xffe0fc00 == 0x78607800, w&0xffe0fc00 == 0x38606800, w&0xffe0fc00 == 0xb8a07800: // ldrh, ldrb, ldrsw, of a table
		at, i := m.reg[rn], m.reg[rm]
		m.forget(int(rd), int(min(rd, 30)))
		if at.of == 0 && i.of == entry && rn != 31 && rd != 31 {
			if m.tab == nil {
				m.tab = map[uint32]table{}
			}
			m.tab[rd] = table{at: at.n, size: 1 << (w >> 30), signed: w>>30 == 2, off: i.n}
		}
	case w&0x0a000000 == 0x08000000: // other loads and stores
		m.memory(w, pc)
	case w&0xfc000000 == 0x94000000: // bl
		m.call(pc, target(w, pc))
	case w&0xfffffc1f == 0xd63f0000: // blr
		m.forget(0, 18)
	case w&0x1c000000 == 0x14000000, w&0x0e000000 == 0x0e000000: // other branches, and vectors
	case rd != 31:
		m.forget(int(rd), int(rd))
	}
}

// memory is what the load or store w, at address pc, does.
func (m *machine) memory(w uint32, pc uint64) {
	rd, rn, rt2 := w&31, w>>5&31, w>>10&31
	vector := w>>26&1 == 1
	if w&0x3b000000 == 0x18000000 { // ldr, of an address of its own
		if !vector && rd != 31 {
			m.forget(int(rd), int(rd))
		}
		return
	}
	to := m.reg[rn]
	word := func(r uint32) value {
		if r == 31 {
			return value{}
		}
		return m.reg[r]
	}
	if w&0x3a000000 == 0x28000000 { // stp, ldp
		scale := 3
		if vector {
			scale = 2 + int(w>>30)
		} else if w>>31 == 0 {
			scale = 2
		}
		off := uint64(int64(w>>15&0x7f) << 57 >> 57 << scale)
		mode := w >> 23 & 3 // 1 after, 2 at the offset, 3 before
		at := to
		if mode != 1 {
			at.n += off
		}
		if mode&1 == 1 {
			m.reg[rn] = value{to.of, to.n + off}
		}
		switch {
		case w>>22&1 == 1 && !vector:
			for _, r := range []uint32{rd, rt2} {
				if r != 31 {
					m.forget(int(r), int(r))
				}
			}
		case !vector && w>>31 == 1:
			a, b := word(rd), word(rt2)
			delete(m.mem, value{at.of, at.n + 8}) // not a string's end with a
			m.store(pc, at, a)
			m.store(pc, value{at.of, at.n + 8}, b)
		}
		return
	}
	at := to
	if w>>24&1 == 1 {
		at.n += uint64(w>>10&4095) << (w >> 30)
	} else if w>>21&1 == 0 {
		off := uint64(int64(w>>12&0x1ff) << 55 >> 55)
		mode := w >> 10 & 3 // 0 at the offset, 1 after, 3 before
		if mode != 1 {
			at.n += off
		}
		if mode&1 == 1 {
			defer func() { m.reg[rn] = value{to.of, to.n + off} }()
		}
	} else { // at a register's offset
		at = value{of: -1}
	}
	switch {
	case vector:
	case w>>22&3 != 0:
		if rd != 31 {
			m.forget(int(rd), int(rd))
		}
	case at.of < 0:
	case w>>30 == 3:
		m.store(pc, at, word(rd))
	case w>>30 == 0:
		m.storeByte(pc, at, word(rd))
	}
}

// target is where the branch w, at address pc, goes: b or bl.
func target(w uint32, pc uint64) uint64 {
	return pc + uint64(int64(w&0x3ffffff)<<38>>36)
}

// ends is whether the code doesn't go on after w: b, br or ret.
func ends(w uint32) bool {
	return w&0xfc000000 == 0x14000000 || w&0xfffffc1f == 0xd61f0000 || w&0xfffffc1f == 0xd65f0000
}

// at is the instruction of f at address pc; 0, none, if out of it.
func (f *Func) at(pc uint64) uint32 {
	if i, n := pc-f.At, uint64(len(f.code)); pc >= f.At && i < n && n-i >= 4 {
		return binary.LittleEndian.Uint32(f.code[i:])
	}
	return 0
}

// read sets f's ops and cases.
func (f *Func) read() {
	m := f.machine()
	for pc := f.At; pc < f.At+uint64(len(f.code))&^3; pc += 4 {
		w := f.at(pc)
		if w&0xfffffc1f == 0xd61f0000 && f.Cases == nil {
			if t, ok := m.tab[w>>5&31]; ok && t.base != 0 {
				f.cases(t, m)
			}
		}
		compared := ""
		if w&0xfc000000 == 0x94000000 {
			compared, _ = m.pair(2) // two strings' words, then
		}
		n := len(m.ops)
		m.step(w, pc)
		if compared != "" && len(m.ops) > n {
			o := &m.ops[len(m.ops)-1]
			if o.Then, o.Else = f.branch(pc + 4); o.Then != 0 {
				o.Str = compared
			}
		}
		if ends(w) { // what comes next is come to from elsewhere
			m.forget(0, 30)
		}
	}
	f.Ops = m.ops
}

// branch is where the code goes on, from address pc, if what the call
// before gave is true and if it is false: 0 if it doesn't branch on it
// before another branch.
func (f *Func) branch(pc uint64) (then, other uint64) {
	m := f.machine()
	for range 32 {
		w := f.at(pc)
		if w == 0 || ends(w) || w&0xff000000 == 0x54000000 {
			return 0, 0
		}
		to, not := uint64(0), false
		switch {
		case w&0x7e000000 == 0x34000000: // cbz, cbnz
			to, not = pc+uint64(int64(w>>5&0x7ffff)<<45>>43), w>>24&1 == 0
		case w&0x7e000000 == 0x36000000 && w>>19&31 == 0 && w>>31 == 0: // tbz, tbnz, of the lowest bit
			to, not = pc+uint64(int64(w>>5&0x3fff)<<50>>48), w>>24&1 == 0
		case w&0x7c000000 == 0x34000000:
			return 0, 0
		}
		if to != 0 {
			if m.reg[w&31] != (value{of: entry}) {
				return 0, 0
			}
			if not {
				return pc + 4, to
			}
			return to, pc + 4
		}
		m.step(w, pc)
		pc += 4
	}
	return 0, 0
}

// Path is the ops of f's code from address pc on, along the jumps that
// are always made, until it branches or ends.
func (f *Func) Path(pc uint64) []Op {
	m, _ := f.path(f.machine(), pc)
	return m.ops
}

// path is m after the code Path follows, and whether it comes to a
// return.
func (f *Func) path(m *machine, pc uint64) (*machine, bool) {
	for range maxPath {
		w := f.at(pc)
		switch {
		case w&0xfffffc1f == 0xd65f0000:
			return m, true
		case w&0xfc000000 == 0x14000000:
			pc = target(w, pc)
			continue
		case w == 0, ends(w), w&0xff000000 == 0x54000000, w&0x7c000000 == 0x34000000:
			return m, false
		}
		m.step(w, pc)
		pc += 4
	}
	return m, false
}

// cases sets f's cases, from the table of jumps t, m being what is known
// where it jumps: the string each case returns.
func (f *Func) cases(t table, m *machine) {
	var out []string
	found := false
	for i := range maxCases {
		b := f.img.bytes(t.at+uint64(i*t.size), t.size)
		if b == nil {
			break
		}
		var n int64
		switch {
		case t.size == 1:
			n = int64(b[0])
		case t.size == 2:
			n = int64(binary.LittleEndian.Uint16(b))
		case t.signed:
			n = int64(int32(binary.LittleEndian.Uint32(b)))
		}
		to := t.base + uint64(n<<t.shift)
		if f.at(to) == 0 { // the table's end
			break
		}
		s := ""
		c := &machine{img: m.img, next: m.next, reg: m.reg}
		if m, ok := f.path(c, to); ok && m.reg[0].of == 0 && m.reg[1].of == 0 {
			s, _ = f.img.swift(m.reg[0].n, m.reg[1].n)
		}
		found = found || s != ""
		out = append(out, s)
	}
	if off := int(int64(-t.off)); found && off >= 0 && off < maxCases {
		f.Cases = append(make([]string, off), out...)
	}
}

// imm21 is the number an adr or adrp w holds.
func imm21(w uint32) int64 {
	return int64(w>>5&0x7ffff<<2|w>>29&3) << 43 >> 43
}

// bitmask is the number a 64-bit orr w holds: a run of ones, turned
// right, over and over.
func bitmask(w uint32) uint64 {
	imms, immr := w>>10&63, w>>16&63
	size := uint32(64)
	if w>>22&1 == 0 {
		for size = 32; size > 1 && imms&size != 0; size >>= 1 {
		}
	}
	ones, turn := imms&(size-1)+1, immr&(size-1)
	run := uint64(1)<<ones - 1
	if turn > 0 {
		run = run>>turn | run<<(size-turn)
	}
	if size < 64 {
		run &= 1<<size - 1
	}
	for ; size < 64; size *= 2 {
		run |= run << size
	}
	return run
}
