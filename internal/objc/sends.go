package objc

import "encoding/binary"

// Send is a message m's code sends, or a function of a library's it
// calls, as far as the code's order tells: what each register was last
// set to before it, whatever branches lie between.
type Send struct {
	At   uint64
	Sel  string    // the message; "" if not known, or for a function
	Func string    // the function, but for objc_msgSend's
	Str  [4]string // the constant string each argument after the message is
	Own  bool      // whether the object m is a method of gets it
	// From is the index of the send whose result it is sent to, and Arg
	// that whose result its first argument is; -1 if none is known.
	From, Arg int
}

type ref struct {
	s   string
	str bool // a constant string; else a message's name
}

func (m *Method) refs() []ref {
	_, out := m.trace()
	return out
}

// Sends is the messages m sends and the functions of libraries it calls,
// in the order of its code.
func (m *Method) Sends() []Send {
	out, _ := m.trace()
	return out
}

// trace follows m's code in order.
func (m *Method) trace() (sends []Send, refs []ref) {
	const own, from = 1, 2 // what a register's number is of: the method's object, a send's result
	type value struct {
		of int
		n  uint64
	}
	var reg [32]value
	reg[0], reg[31] = value{of: own}, value{n: stack}
	mem := map[uint64]value{}
	set := func(r uint32, v value) {
		if r != 31 {
			reg[r] = v
		}
	}
	kept := func(r uint32) value {
		if r == 31 {
			return value{}
		}
		return reg[r]
	}
	f := m.f
	load := func(at uint64) value {
		if at >= stack/2 {
			return mem[at]
		}
		if s, _ := f.in(at, "__objc_selrefs"); s != nil {
			v := f.ptr(at)
			if name := f.cstring(v); name != "" {
				refs = append(refs, ref{name, false})
			}
			return value{n: v}
		}
		return value{}
	}
	address := func(r uint32, at uint64) {
		set(r, value{n: at})
		if s, ok := f.constant(at); ok {
			refs = append(refs, ref{s, true})
		}
	}
	code := m.end()
	for i := 0; i+4 <= len(code); i += 4 {
		w, pc := binary.LittleEndian.Uint32(code[i:]), m.At+uint64(i)
		rd, rn, rm := w&31, w>>5&31, w>>16&31
		imm12 := uint64(w >> 10 & 4095)
		switch {
		case w&0x9f000000 == 0x10000000: // adr
			address(rd, pc+uint64(int64(w>>5&0x7ffff<<2|w>>29&3)<<43>>43))
		case w&0x9f000000 == 0x90000000: // adrp
			set(rd, value{n: pc&^4095 + uint64(int64(w>>5&0x7ffff<<2|w>>29&3)<<43>>43)<<12})
		case w&0xff800000 == 0x91000000: // add, a number
			v := reg[rn]
			if w>>22&1 == 1 {
				imm12 <<= 12
			}
			switch {
			case v.of != 0 && imm12 != 0:
				set(rd, value{})
			case v.of != 0, v.n == 0:
				set(rd, v)
			case rd == 31:
				reg[31] = value{n: v.n + imm12}
			default:
				address(rd, v.n+imm12)
			}
		case w&0xff800000 == 0xd1000000: // sub, a number
			v := reg[rn]
			if w>>22&1 == 1 {
				imm12 <<= 12
			}
			v.n -= imm12
			if rd == 31 {
				reg[31] = v
			} else {
				set(rd, v)
			}
		case w&0xffe0ffe0 == 0xaa0003e0: // mov
			set(rd, kept(rm))
		case w&0xff000000 == 0x58000000: // ldr, of an address of its own
			set(rd, load(pc+uint64(int64(w>>5&0x7ffff)<<45>>43)))
		case w&0xffc00000 == 0xf9400000: // ldr
			v := value{}
			if reg[rn].of == 0 && reg[rn].n != 0 {
				v = load(reg[rn].n + imm12*8)
			}
			set(rd, v)
		case w&0xffc00000 == 0xf9000000 && reg[rn].of == 0: // str
			mem[reg[rn].n+imm12*8] = kept(rd)
		case w&0xffc00000 == 0xa9000000 && reg[rn].of == 0: // stp
			at := reg[rn].n + uint64(int64(w>>15&0x7f)<<57>>54)
			mem[at], mem[at+8] = kept(rd), kept(w>>10&31)
		case w&0xffc00000 == 0xa9400000 && reg[rn].of == 0: // ldp
			at := reg[rn].n + uint64(int64(w>>15&0x7f)<<57>>54)
			a, b := mem[at], mem[at+8]
			set(rd, a)
			set(w>>10&31, b)
		case w&0xfc000000 == 0x94000000, w&0xfc000000 == 0x14000000: // bl, b
			call := w>>31 == 1
			name := f.stubs[pc+uint64(int64(w&0x3ffffff)<<38>>36)]
			if !call && name == "" {
				continue
			}
			switch name {
			case "_objc_release", "_objc_retain", "_objc_retainAutoreleasedReturnValue", "_objc_autorelease",
				"_objc_retainAutorelease", "_objc_autoreleaseReturnValue", "_objc_retainAutoreleaseReturnValue",
				"_objc_unsafeClaimAutoreleasedReturnValue", "_objc_claimAutoreleasedReturnValue":
				for r := uint32(1); r < 18; r++ {
					reg[r] = value{}
				}
				continue
			}
			s := Send{At: pc, Func: name, From: -1, Arg: -1}
			if name == "_objc_msgSend" {
				s.Func = ""
				if reg[1].of == 0 {
					s.Sel = f.cstring(reg[1].n)
				}
				s.Own = reg[0].of == own
				if at := reg[0].of; at >= from {
					s.From = reg[0].of - from
				}
				if reg[2].of >= from {
					s.Arg = reg[2].of - from
				}
				for k := range s.Str {
					if v := reg[2+k]; v.of == 0 {
						s.Str[k], _ = f.constant(v.n)
					}
				}
			}
			sends = append(sends, s)
			for r := range 18 {
				reg[r] = value{}
			}
			reg[0] = value{of: from + len(sends) - 1}
		case w&0x1c000000 == 0x14000000, w&0x0a000000 == 0x08000000 && (w>>22&3 == 0 || w>>26&1 == 1), w&0x0e000000 == 0x0e000000:
			// branches, other stores, fractions
			if w&0xfffffc1f == 0xd63f0000 { // blr
				for r := range 18 {
					reg[r] = value{}
				}
			}
		default:
			set(rd, value{})
		}
	}
	return sends, refs
}
