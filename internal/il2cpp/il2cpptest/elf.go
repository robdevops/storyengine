// Package il2cpptest builds the files of small made-up IL2CPP builds for
// tests: native libraries and metadata, with invented content only.
package il2cpptest

import (
	"encoding/binary"
	"slices"
)

// ELF values for the tests.
const (
	EMAArch64 = 183
	EMX8664   = 62

	PFX = 1
	PFW = 2
	PFR = 4

	DTNeeded    = 1
	DTInit      = 12
	DTInitArray = 25
	DTInitSz    = 27

	RAArch64Abs64    = 257
	RAArch64GlobDat  = 1025
	RAArch64JumpSlot = 1026
	RAArch64Relative = 1027
	RX8664Relative   = 8
)

// Hash says which symbol hash table a library has.
type Hash int

const (
	HashSysV Hash = iota // DT_HASH
	HashGNU              // DT_GNU_HASH only
	HashNone             // none: the symbol table runs to its segment's end
)

// ELF is a small 64-bit shared library. Its zero value, with segments
// added, is an AArch64 library with 4 KiB pages, RELA relocations, a
// DT_HASH table and the dynamic table in a read-only segment after the
// others.
type ELF struct {
	Machine uint16 // EMAArch64 if 0
	Class32 bool   // mark the header ELFCLASS32; the rest stays 64-bit
	Big     bool   // mark the header big-endian; the rest stays little-endian
	Align   uint64 // page size, 0x1000 if 0

	Segs   []*Seg
	Relocs []Reloc // RELA entries, beside those Pointer adds
	Syms   []Sym   // dynamic symbols from index 1
	Hash   Hash

	RELR        bool        // Pointer uses RELR, not RELA
	AndroidRELR bool        // the RELR table has Android's tags
	APS2        bool        // list a packed relocation table
	DynamicSeg  bool        // the dynamic table in a writable segment of its own, at the end
	Dyns        [][2]uint64 // more dynamic entries, such as DTNeeded or DTInit

	MachO bool      // an iPhone app's library instead: its segments and Cmds alone
	Cmds  []MachCmd // more of its load commands, for example LCChainedFixups

	// Chained has a Mach-O library's pointers in chains, of this kind (2
	// or 6). AppStore encrypts its segments of code, as an app from the
	// App Store has them.
	Chained  uint16
	AppStore bool

	relr []uint64
}

// MachCmd is a load command of a Mach-O library: its kind, and its bytes
// after the first two words.
type MachCmd struct {
	Cmd  uint32
	Data []byte
}

// Seg is a PT_LOAD segment. The library places the segments' bytes one
// after another in the file, each at the first offset that agrees with its
// Vaddr modulo the page size, so gaps between vaddrs give each segment its
// own vaddr-offset shift.
type Seg struct {
	Vaddr uint64
	Flags uint32 // PFR, PFW, PFX
	Data  []byte // the file part
	Memsz uint64 // len(Data) if smaller

	off uint64
}

// Reloc is a RELA relocation.
type Reloc struct {
	Off    uint64
	Type   uint32
	Sym    uint32
	Addend int64
}

// Sym is a dynamic symbol.
type Sym struct {
	Value   uint64
	Defined bool
}

// Seg adds a segment and returns it.
func (e *ELF) Seg(vaddr uint64, flags uint32, data []byte) *Seg {
	s := &Seg{Vaddr: vaddr, Flags: flags, Data: data}
	e.Segs = append(e.Segs, s)
	return s
}

// Pointer makes the word at va point to target, as a linker does: a
// RELATIVE relocation with the file word left zero, or with RELR, the
// target in the file word and va in the RELR table. va must lie in a
// segment's Data. A Mach-O library has the target in the file word alone.
func (e *ELF) Pointer(va, target uint64) {
	if e.RELR || e.MachO {
		for _, s := range e.Segs {
			if va >= s.Vaddr && va+8 <= s.Vaddr+uint64(len(s.Data)) {
				binary.LittleEndian.PutUint64(s.Data[va-s.Vaddr:], target)
			}
		}
		e.relr = append(e.relr, va)
		return
	}
	typ := uint32(RAArch64Relative)
	if e.Machine == EMX8664 {
		typ = RX8664Relative
	}
	e.Relocs = append(e.Relocs, Reloc{Off: va, Type: typ, Addend: int64(target)})
}

// RELREncode encodes the 8-aligned addresses as a RELR table.
func RELREncode(addrs []uint64) []uint64 {
	a := slices.Clone(addrs)
	slices.Sort(a)
	a = slices.Compact(a)
	var out []uint64
	for i := 0; i < len(a); {
		out = append(out, a[i])
		base := a[i] + 8
		i++
		for {
			var bits uint64
			for i < len(a) && a[i]-base < 63*8 {
				bits |= 1 << ((a[i] - base) / 8)
				i++
			}
			if bits == 0 {
				break
			}
			out = append(out, bits<<1|1)
			base += 63 * 8
		}
	}
	return out
}

// Bytes lays out the library.
func (e *ELF) Bytes() []byte {
	if e.MachO {
		return e.machO()
	}
	le := binary.LittleEndian
	align := e.Align
	if align == 0 {
		align = 0x1000
	}
	machine := e.Machine
	if machine == 0 {
		machine = EMAArch64
	}
	var end uint64
	for _, s := range e.Segs {
		end = max(end, s.Vaddr+max(s.Memsz, uint64(len(s.Data))))
	}
	tables := (end + 2*align - 1) / align * align
	if tables == 0 {
		tables = align
	}

	// The tables segment: symbols, hash, relocations, then the dynamic
	// table unless it has a segment of its own.
	var t []byte
	pad := func() {
		for len(t)%8 != 0 {
			t = append(t, 0)
		}
	}
	at := func() uint64 { return tables + uint64(len(t)) }
	var dyn [][2]uint64
	symtab := at()
	t = append(t, make([]byte, 24)...)
	for _, s := range e.Syms {
		var p [24]byte
		if s.Defined {
			le.PutUint16(p[6:], 1)
		}
		le.PutUint64(p[8:], s.Value)
		t = append(t, p[:]...)
	}
	nsyms := uint32(len(e.Syms) + 1)
	dyn = append(dyn, [2]uint64{6, symtab}, [2]uint64{11, 24})
	switch e.Hash {
	case HashSysV:
		dyn = append(dyn, [2]uint64{4, at()})
		t = le.AppendUint32(t, 1)
		t = le.AppendUint32(t, nsyms)
		t = le.AppendUint32(t, 0)
		t = append(t, make([]byte, 4*nsyms)...)
	case HashGNU:
		dyn = append(dyn, [2]uint64{0x6ffffef5, at()})
		t = le.AppendUint32(t, 1) // buckets
		t = le.AppendUint32(t, 1) // symoffset
		t = le.AppendUint32(t, 1) // bloom words
		t = le.AppendUint32(t, 6)
		t = le.AppendUint64(t, ^uint64(0))
		if nsyms > 1 {
			t = le.AppendUint32(t, 1)
		} else {
			t = le.AppendUint32(t, 0)
		}
		for i := uint32(1); i < nsyms; i++ {
			h := uint32(0x1000 + 2*i)
			if i == nsyms-1 {
				h |= 1
			}
			t = le.AppendUint32(t, h)
		}
	}
	pad()
	if len(e.Relocs) > 0 {
		dyn = append(dyn, [2]uint64{7, at()}, [2]uint64{8, uint64(24 * len(e.Relocs))}, [2]uint64{9, 24})
		for _, r := range e.Relocs {
			t = le.AppendUint64(t, r.Off)
			t = le.AppendUint64(t, uint64(r.Sym)<<32|uint64(r.Type))
			t = le.AppendUint64(t, uint64(r.Addend))
		}
	}
	if len(e.relr) > 0 {
		tags := [3]uint64{36, 35, 37}
		if e.AndroidRELR {
			tags = [3]uint64{0x6fffe000, 0x6fffe001, 0x6fffe003}
		}
		enc := RELREncode(e.relr)
		dyn = append(dyn, [2]uint64{tags[0], at()}, [2]uint64{tags[1], uint64(8 * len(enc))}, [2]uint64{tags[2], 8})
		for _, w := range enc {
			t = le.AppendUint64(t, w)
		}
	}
	if e.APS2 {
		dyn = append(dyn, [2]uint64{0x60000011, at()}, [2]uint64{0x60000012, 8})
		t = append(t, "APS2\x00\x00\x00\x00"...)
	}
	dyn = append(dyn, e.Dyns...)
	dyn = append(dyn, [2]uint64{0, 0})
	var dynTable []byte
	for _, d := range dyn {
		dynTable = le.AppendUint64(dynTable, d[0])
		dynTable = le.AppendUint64(dynTable, d[1])
	}
	segs := slices.Clone(e.Segs)
	ts := &Seg{Vaddr: tables, Flags: PFR}
	segs = append(segs, ts)
	var ds *Seg
	if e.DynamicSeg {
		ds = &Seg{Vaddr: (at() + 2*align - 1) / align * align, Flags: PFR | PFW, Data: dynTable}
		segs = append(segs, ds)
	} else {
		ds = &Seg{Vaddr: at()}
		t = append(t, dynTable...)
		ds.Data = dynTable
	}
	ts.Data = t

	// The file: header, program headers, then each segment's bytes.
	nph := len(segs) + 1
	off := uint64(64 + 56*nph)
	for _, s := range segs {
		want := s.Vaddr % align
		for off%align != want {
			off++
		}
		s.off = off
		off += uint64(len(s.Data))
	}
	if !e.DynamicSeg {
		ds.off = ts.off + (ds.Vaddr - ts.Vaddr)
	}
	out := make([]byte, off)
	copy(out, "\x7fELF")
	out[4], out[5], out[6] = 2, 1, 1
	if e.Class32 {
		out[4] = 1
	}
	if e.Big {
		out[5] = 2
	}
	le.PutUint16(out[16:], 3)
	le.PutUint16(out[18:], machine)
	le.PutUint32(out[20:], 1)
	le.PutUint64(out[32:], 64)
	le.PutUint16(out[52:], 64)
	le.PutUint16(out[54:], 56)
	le.PutUint16(out[56:], uint16(nph))
	ph := out[64:]
	for i, s := range segs {
		p := ph[i*56:]
		le.PutUint32(p, 1)
		le.PutUint32(p[4:], s.Flags)
		le.PutUint64(p[8:], s.off)
		le.PutUint64(p[16:], s.Vaddr)
		le.PutUint64(p[24:], s.Vaddr)
		le.PutUint64(p[32:], uint64(len(s.Data)))
		le.PutUint64(p[40:], max(s.Memsz, uint64(len(s.Data))))
		le.PutUint64(p[48:], align)
		copy(out[s.off:], s.Data)
	}
	p := ph[len(segs)*56:]
	le.PutUint32(p, 2)
	le.PutUint32(p[4:], PFR|PFW)
	le.PutUint64(p[8:], ds.off)
	le.PutUint64(p[16:], ds.Vaddr)
	le.PutUint64(p[24:], ds.Vaddr)
	le.PutUint64(p[32:], uint64(len(dynTable)))
	le.PutUint64(p[40:], uint64(len(dynTable)))
	le.PutUint64(p[48:], 8)
	return out
}
