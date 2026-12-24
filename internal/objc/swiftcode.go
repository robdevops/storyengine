package objc

import (
	"encoding/binary"
	"maps"
	"slices"
	"strings"
)

// What a Swift app's functions are for is told by the shape of their
// code, as Sends tells it of a method's: what each register was last set
// to before a call, whatever branches lie between.

// SwiftMacro is a macro of the story's an app runs itself.
type SwiftMacro struct {
	Name string
	Run  *Func // takes the macro's whole number
}

// SwiftPicture is a line the app shows a picture for instead.
type SwiftPicture struct {
	Marker string
	Choose *Func // gives the picture's name
}

// held is what a register holds, as far as the code's order tells: a
// number, or what the call of that index gave in register reg.
type held struct {
	kind uint8
	n    uint64
	call int
	reg  uint8
}

const (
	heldNumber = 1
	heldResult = 2
)

// swiftUse is a call of a function's: of the app's own at to, or of a
// library's.
type swiftUse struct {
	at, to uint64
	name   string
	sel    string // the message, of objc_msgSend's
	arg    [5]held
}

type swiftTrace struct {
	uses []swiftUse
	strs []string  // the strings the code makes, each once
	reg  registers // at the end
}

type registers [32]held

func (g *registers) get(r uint32) held {
	if r == 31 {
		return held{kind: heldNumber}
	}
	return g[r]
}

func (g *registers) set(r uint32, v held) {
	if r != 31 {
		g[r] = v
	}
}

// after is what a call leaves: nothing known of the registers it needn't
// keep, but that the first few are what the call of index i gave, if i
// isn't -1.
func (g *registers) after(i int) {
	for r := range 18 {
		g[r] = held{}
		if r < 4 && i >= 0 {
			g[r] = held{kind: heldResult, call: i, reg: uint8(r)}
		}
	}
}

// step is what the instruction w of f's, at address pc, sets registers
// to; one that goes elsewhere sets none here.
func (g *registers) step(file *File, w uint32, pc uint64) {
	rd, rn, rm := w&31, w>>5&31, w>>16&31
	wide := w>>31 == 1
	switch {
	case w&0x7c000000 == 0x14000000, w&0x7e000000 == 0x34000000, w&0x7e000000 == 0x36000000,
		w&0xff000010 == 0x54000000, w&0xfe000000 == 0xd6000000, w&0xff000000 == 0xd4000000, w&0xfffff000 == 0xd5032000: // branches, brk, nop
	case w&0x1f000000 == 0x10000000: // adr, adrp
		off := uint64(int64(w>>5&0x7ffff<<2|w>>29&3) << 43 >> 43)
		at := pc + off
		if wide {
			at = pc&^4095 + off<<12
		}
		g.set(rd, held{kind: heldNumber, n: at})
	case w&0x1f800000 == 0x11000000: // add, sub, a number
		v, n := g.get(rn), uint64(w>>10&4095)<<(w>>22&1*12)
		switch {
		case rn == 31 || v.kind != heldNumber && n != 0:
			v = held{}
		case w>>30&1 == 1:
			v.n -= n
		default:
			v.n += n
		}
		if v.kind == heldNumber && !wide {
			v.n &= 1<<32 - 1
		}
		if rd != 31 || w>>29&1 == 0 {
			g.set(rd, v)
		}
	case w&0x7fe0ffe0 == 0x2a0003e0: // mov
		g.set(rd, g.get(rm))
	case w&0x7ffffc00 == 0x12001c00, w&0xfffffc00 == 0x92401c00: // and, 0xff: the byte a number of an enum's is
		v := g.get(rn)
		if v.kind == heldNumber {
			v.n &= 0xff
		}
		g.set(rd, v)
	case w&0xff800000 == 0xb2000000: // orr, a number
		v := g.get(rn)
		b, _, ok := mask(w>>22&1, w>>16&63, w>>10&63)
		if v.kind != heldNumber || !ok {
			v = held{}
		}
		v.n |= b
		g.set(rd, v)
	case w&0x1f800000 == 0x12800000: // movn, movz, movk
		shift := w >> 21 & 3 * 16
		n := uint64(w>>5&0xffff) << shift
		v := held{kind: heldNumber, n: n}
		switch w >> 29 & 3 {
		case 0:
			v.n = ^n
			if !wide {
				v.n &= 1<<32 - 1
			}
		case 3:
			if v = g.get(rd); v.kind == heldNumber {
				v.n = v.n&^(0xffff<<shift) | n
			}
		}
		g.set(rd, v)
	case w&0xffc00000 == 0xf9400000, w&0xff000000 == 0x58000000: // ldr, of what a number says, or a place near
		v, at := held{}, pc+uint64(int64(w>>5&0x7ffff)<<45>>43)
		if w>>31 == 1 {
			at = 0
			if from := g.get(rn); from.kind == heldNumber && rn != 31 {
				at = from.n + uint64(w>>10&4095)*8
			}
		}
		if s, _ := file.in(at, "__objc_selrefs"); s != nil {
			v = held{kind: heldNumber, n: file.ptr(at)}
		}
		g.set(rd, v)
	case w&0x0a000000 == 0x08000000: // a load or store
		if w>>26&1 == 1 {
			return // of a vector's
		}
		if w&0x3a000000 == 0x28000000 {
			if w>>22&1 == 1 {
				g.set(rd, held{})
				g.set(w>>10&31, held{})
			}
		} else if w>>22&3 != 0 || w&0x3b000000 == 0x18000000 {
			g.set(rd, held{})
		}
	case w&0x7f000000 == 0x1e000000, w&0x7f000000 == 0x1f000000: // of a fraction, but one moved out
		if w>>21&1 == 1 && w>>10&63 == 0 {
			g.set(rd, held{})
		}
	default:
		g.set(rd, held{})
	}
}

func keeps(name string) bool {
	return slices.ContainsFunc(kept, func(k string) bool { return strings.HasPrefix(name, k) })
}

// trace follows f's code in order, up to address until if it isn't 0;
// only the instructions in, if it isn't nil.
func (f *Func) trace(in map[uint64]bool, until uint64) swiftTrace {
	var out swiftTrace
	reg := &out.reg
	file := f.app.f
	seen := map[string]bool{}
	strs := func() { // each string two registers hold, a call or jump being next
		for a := range 29 {
			if reg[a].kind != heldNumber || reg[a].n == 0 {
				continue
			}
			for b := range 29 {
				if t, ok := file.literal(reg[a], reg[b]); ok && !seen[t] {
					seen[t] = true
					out.strs = append(out.strs, t)
				}
			}
		}
	}
	call := func(u swiftUse) {
		copy(u.arg[:], reg[:5])
		if u.name == "_objc_msgSend" && reg[1].kind == heldNumber {
			u.sel = file.cstring(reg[1].n)
		}
		if strs(); !keeps(u.name) {
			out.uses = append(out.uses, u)
			reg.after(len(out.uses) - 1)
		}
	}
	for i := 0; i+4 <= len(f.code); i += 4 {
		w, pc := binary.LittleEndian.Uint32(f.code[i:]), f.At+uint64(i)
		if in != nil && !in[pc] {
			continue
		}
		if until != 0 && pc == until {
			break
		}
		switch {
		case w&0x7c000000 == 0x14000000: // b, bl
			to := pc + uint64(int64(w&0x3ffffff)<<38>>36)
			name, ok := file.stubs[to]
			if w>>31 == 1 || ok || to < f.At || to >= f.At+uint64(len(f.code)) {
				call(swiftUse{at: pc, to: to, name: name})
			} else {
				strs()
			}
		case w&0xfffffc1f == 0xd63f0000: // blr
			call(swiftUse{at: pc})
		case w == 0xd65f03c0: // ret
			strs()
		default:
			reg.step(file, w, pc)
		}
	}
	return out
}

// literal is the string lo and hi are the two words of, one the code
// holds.
func (f *File) literal(lo, hi held) (string, bool) {
	if lo.kind != heldNumber || hi.kind != heldNumber || hi.n>>61 != 7 && (hi.n>>60 != 8 || lo.n>>60 != 0xd) {
		return "", false
	}
	if hi.n>>61 == 7 {
		n := hi.n >> 56 & 15
		b := binary.LittleEndian.AppendUint64(nil, lo.n)
		b = binary.LittleEndian.AppendUint64(b, hi.n)[:15]
		if n == 0 || slices.ContainsFunc(b[:n], func(c byte) bool { return c < 0x20 || c > 0x7e }) || slices.ContainsFunc(b[n:], func(c byte) bool { return c != 0 }) {
			return "", false
		}
		return string(b[:n]), true
	}
	n := lo.n & (1<<48 - 1)
	if n > maxString {
		return "", false
	}
	b := f.bytes(hi.n&(foreign-1)+header, int(n)+1)
	if b == nil || b[n] != 0 || slices.Contains(b[:n], 0) {
		return "", false
	}
	return string(b[:n]), true
}

// reach is the instructions of f's that can come after the call at
// address at, by address, if what the call gives is the number n: a
// branch, or a jump by a table of distances, goes one way where that
// tells which. reg is what is known at the call.
func (f *Func) reach(at uint64, reg registers, n uint64) map[uint64]bool {
	type point struct {
		pc  uint64
		reg registers
	}
	in := map[uint64]bool{}
	file := f.app.f
	reg.after(-1)
	reg[0] = held{kind: heldNumber, n: n}
	word := func(pc uint64) uint32 {
		if pc < f.At || pc+4 > f.At+uint64(len(f.code)) || pc%4 != 0 {
			return 0
		}
		return binary.LittleEndian.Uint32(f.code[pc-f.At:])
	}
	for todo := []point{{at + 4, reg}}; len(todo) > 0; {
		p := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		pc, reg := p.pc, p.reg
		flags := state{} // of the last comparison, if known
		known := false
	path:
		for w := word(pc); w != 0 && !in[pc]; w = word(pc) {
			in[pc] = true
			next, also := pc+4, uint64(0) // also is where a branch that can't be told goes too
			v := reg.get(w & 31)
			if w>>31 == 0 {
				v.n &= 1<<32 - 1
			}
			branch := func(to uint64, told, taken bool) {
				if !told {
					also = to
				} else if taken {
					next = to
				}
			}
			switch {
			case w&0xfc000000 == 0x14000000: // b
				next = pc + uint64(int64(w&0x3ffffff)<<38>>36)
			case w&0xfc000000 == 0x94000000: // bl
				if !keeps(file.stubs[pc+uint64(int64(w&0x3ffffff)<<38>>36)]) {
					reg.after(-1)
				}
				known = false
			case w&0xfffffc1f == 0xd63f0000: // blr
				reg.after(-1)
				known = false
			case w&0xff000010 == 0x54000000: // b.cond
				branch(pc+uint64(int64(w>>5&0x7ffff)<<45>>43), known, flags.holds(w&15))
			case w&0x7e000000 == 0x34000000: // cbz, cbnz
				branch(pc+uint64(int64(w>>5&0x7ffff)<<45>>43), v.kind == heldNumber, v.n == 0 == (w>>24&1 == 0))
			case w&0x7e000000 == 0x36000000: // tbz, tbnz
				v = reg.get(w & 31)
				branch(pc+uint64(int64(w>>5&0x3fff)<<50>>48), v.kind == heldNumber, v.n>>(w>>31<<5|w>>19&31)&1 == uint64(w>>24&1))
			case w&0xfffffc1f == 0xd61f0000: // br
				to, ok := jump(file, [3]uint32{word(pc - 12), word(pc - 8), word(pc - 4)}, pc, w>>5&31, &reg)
				if !ok {
					break path
				}
				next = to
			case w == 0xd65f03c0, w&0xffe0001f == 0xd4200000: // ret, brk
				break path
			case w&0x7f80001f == 0x7100001f: // cmp
				a := reg.get(w >> 5 & 31)
				if known = a.kind == heldNumber; known {
					flags.add(a.n, ^(uint64(w>>10&4095) << (w >> 22 & 1 * 12)), true, w>>31 == 1, true)
				}
			default:
				if w&0x1f000000 == 0x0b000000 || w&0x1f800000 == 0x11000000 || w&0x1f000000 == 0x0a000000 || w&0x1f800000 == 0x12000000 {
					known = known && w>>29&1 == 0 // it can set the flags
				} else if w&0x3fe00000 == 0x3a400000 || w&0x7f200000 == 0x1e200000 {
					known = false
				}
				reg.step(file, w, pc)
			}
			if also != 0 {
				todo = append(todo, point{also, reg})
			}
			pc = next
		}
	}
	return in
}

// jump is where the one at address pc, to what register to holds,
// goes, if the three instructions before it, ws, give that from a table
// of distances from an address, by a number known.
func jump(file *File, ws [3]uint32, pc uint64, to uint32, reg *registers) (uint64, bool) {
	adr, load, add := ws[0], ws[1], ws[2]
	base, off := add>>5&31, add>>16&31
	if add&0xffe0fc00 != 0x8b000000 || add&31 != to || load&0xffe0fc00 != 0xb8a07800 || load&31 != off ||
		adr&0x9f000000 != 0x10000000 || adr&31 != base {
		return 0, false
	}
	at, by := reg.get(load>>5&31), reg.get(load>>16&31)
	if at.kind != heldNumber || by.kind != heldNumber || load>>16&31 == off || by.n >= maxCases {
		return 0, false
	}
	b := file.bytes(at.n+by.n*4, 4)
	if b == nil {
		return 0, false
	}
	from := pc - 12 + uint64(int64(adr>>5&0x7ffff<<2|adr>>29&3)<<43>>43)
	return from + uint64(int64(int32(binary.LittleEndian.Uint32(b)))), true
}

// variables is whether f's code names a variable of the story's.
func (f *Func) variables() bool {
	return slices.ContainsFunc(f.trace(nil, 0).strs, func(s string) bool { return len(s) > 1 && strings.HasPrefix(s, "$") })
}

// Strings is the strings f's code holds, each once.
func (f *Func) Strings() []string { return f.trace(nil, 0).strs }

const maxCases = 1 << 8 // the most numbers a jump is by

const (
	swiftCases   = "_findStringSwitchCase"
	swiftCompare = "_stringCompareWithSmolCheck"
)

// Rules is what the app's functions do of the story's: a macro is a word
// one function turns into a number, by an array of them, and another
// jumps by, to where a function that reads a string's whole number has
// what it gives passed on to a function that names a variable; and a
// picture is one put up, after a string is compared with a marker, whose
// name is what a function that names a variable gives.
func (a *SwiftApp) Rules() ([]SwiftMacro, []SwiftPicture) {
	has := func(part string) bool {
		for _, n := range a.f.stubs {
			if strings.Contains(n, part) {
				return true
			}
		}
		return false
	}
	if !has(swiftCases) && !has(swiftCompare) {
		return nil, nil
	}
	traces := make([]swiftTrace, len(a.Funcs))
	words := map[uint64][]string{} // by the function that turns one into a number, that number's
	for i, f := range a.Funcs {
		traces[i] = f.trace(nil, 0)
		for _, u := range traces[i].uses {
			if !strings.Contains(u.name, swiftCases) {
				continue
			}
			if names := a.casesOf(f); names != nil {
				words[f.At] = names
			}
			break
		}
	}
	macros := map[string][]*Func{}
	var pics []SwiftPicture
	for i, f := range a.Funcs {
		t := traces[i]
		for _, u := range t.uses {
			names := words[u.to]
			if names == nil {
				continue
			}
			for name, run := range a.macros(f, u.at, names) {
				if !slices.Contains(macros[name], run) {
					macros[name] = append(macros[name], run)
				}
			}
		}
		pics = append(pics, a.pictures(t)...)
	}
	var out []SwiftMacro
	for _, name := range slices.Sorted(maps.Keys(macros)) {
		if run := macros[name]; len(run) == 1 {
			out = append(out, SwiftMacro{name, run[0]})
		}
	}
	return out, pics
}

// casesOf is the words f, which looks one up in an array, turns into the
// number of its place there: nil if it doesn't.
func (a *SwiftApp) casesOf(f *Func) []string {
	var names []string
	s := a.start(Host{})
	s.sw.looked = &names
	if s.setText(0, "?") != nil || s.runSwift(f.At) != nil || names == nil {
		return nil
	}
	for i, t := range names {
		if n, err := f.Number(t); err != nil || n&0xff != int64(i) {
			return nil
		}
	}
	return names
}

// macros is, by its name, the function f runs for each macro, once the
// call at address at has given the macro's number: the one, where f's
// code goes for that number alone, that is given what a function there
// reads as a string's whole number.
func (a *SwiftApp) macros(f *Func, at uint64, names []string) map[string]*Func {
	reg := f.trace(nil, at).reg
	seen := map[uint64]int{} // how many numbers an instruction is reached for
	var in []map[uint64]bool
	for n := range names {
		in = append(in, f.reach(at, reg, uint64(n)))
		for pc := range in[n] {
			seen[pc]++
		}
	}
	out := map[string]*Func{}
	for n, name := range names {
		maps.DeleteFunc(in[n], func(pc uint64, _ bool) bool { return seen[pc] > 1 })
		uses := f.trace(in[n], 0).uses
		var run []*Func
		for _, u := range uses {
			from := u.arg[0]
			if u.name != "" || from.kind != heldResult || from.reg != 0 {
				continue
			}
			read, does := a.Func(uses[from.call].to), a.Func(u.to)
			if read != nil && does != nil && does.variables() && reads(read) && !slices.Contains(run, does) {
				run = append(run, does)
			}
		}
		if len(run) == 1 {
			out[name] = run[0]
		}
	}
	return out
}

// reads is whether f gives the whole number a string is of.
func reads(f *Func) bool {
	for _, t := range []struct {
		s string
		n int64
	}{{"12", 12}, {"-7", -7}, {"3000000001", 3000000001}, {"0", 0}} {
		if n, err := f.Number(t.s); err != nil || n != t.n {
			return false
		}
	}
	return true
}

// pictures is the pictures put up by the function whose trace is t.
func (a *SwiftApp) pictures(t swiftTrace) []SwiftPicture {
	var out []SwiftPicture
	marker := ""
	result := func(v held, reg uint8) *swiftUse { // the call v is what came back of
		if v.kind != heldResult || v.reg != reg {
			return nil
		}
		return &t.uses[v.call]
	}
	for _, u := range t.uses {
		switch {
		case strings.Contains(u.name, swiftCompare):
			if s, ok := a.f.literal(u.arg[2], u.arg[3]); ok {
				marker = s
			}
		case strings.HasPrefix(u.sel, "setTitle:"), u.sel == "setText:", u.sel == "setAttributedText:":
			marker = ""
		case u.sel == "setImage:" && marker != "":
			img := result(u.arg[2], 0)
			if img == nil || img.sel != "imageNamed:" {
				continue
			}
			name := result(img.arg[2], 0)
			if name == nil || name.name != swiftBridge {
				continue
			}
			from := result(name.arg[0], 0)
			if from == nil || from != result(name.arg[1], 1) || from.name != "" {
				continue
			}
			if f := a.Func(from.to); f != nil && f.variables() {
				out = append(out, SwiftPicture{marker, f})
				marker = ""
			}
		}
	}
	return out
}

// swiftBridge makes a string of Swift's one of Objective-C's.
const swiftBridge = "_$sSS10FoundationE19_bridgeToObjectiveCSo8NSStringCyF"
