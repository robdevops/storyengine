package il2cpp_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"runtime"
	"testing"

	"github.com/robdevops/storyengine/internal/il2cpp"
	"github.com/robdevops/storyengine/internal/il2cpp/il2cpptest"
)

func open(t *testing.T, e *il2cpptest.ELF) *il2cpp.Binary {
	t.Helper()
	b := e.Bytes()
	bin, err := il2cpp.OpenELF(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	return bin
}

func words(vals ...uint64) []byte {
	var b []byte
	for _, v := range vals {
		b = binary.LittleEndian.AppendUint64(b, v)
	}
	return b
}

func wantU64(t *testing.T, b *il2cpp.Binary, va, want uint64) {
	t.Helper()
	got, ok := b.U64(va)
	if !ok || got != want {
		t.Errorf("U64(%#x) = %#x, %v; want %#x, true", va, got, ok, want)
	}
}

func TestRelativeAtSegmentEdges(t *testing.T) {
	e := &il2cpptest.ELF{}
	e.Seg(0, il2cpptest.PFR|il2cpptest.PFX, words(0x11, 0x22))
	rw := e.Seg(0x2000, il2cpptest.PFR|il2cpptest.PFW, words(0, 0, 0, 0, 0, 0, 0, 0xab))
	rw.Memsz = 0x80
	e.Pointer(0x2000, 0x1000)                                                                                // first word
	e.Pointer(0x2038, 0x1038)                                                                                // last word
	e.Relocs = append(e.Relocs, il2cpptest.Reloc{Off: 0x203c, Type: il2cpptest.RAArch64Relative, Addend: 5}) // runs past the file part
	e.Pointer(0x2040, 0x1040)                                                                                // in the bss
	e.Pointer(0x8, 0x1008)                                                                                   // a read-only segment
	e.Pointer(0x9000, 0x1)                                                                                   // nowhere
	b := open(t, e)
	wantU64(t, b, 0x2000, 0x1000)
	wantU64(t, b, 0x2038, 0x1038)
	wantU64(t, b, 0x2040, 0)
	wantU64(t, b, 0x8, 0x22)
	if v, _ := b.U32(0x203c); v != 0 {
		t.Errorf("a relocation past the file part wrote %#x", v)
	}
	for va, want := range map[uint64]bool{0x2000: true, 0x2038: true, 0x2008: false, 0x2040: false, 0x8: false, 0x2004: false} {
		if got := b.Relocated(va); got != want {
			t.Errorf("Relocated(%#x) = %v, want %v", va, got, want)
		}
	}
}

func TestSymbolRelocations(t *testing.T) {
	e := &il2cpptest.ELF{Syms: []il2cpptest.Sym{{Value: 0x5000, Defined: true}, {Value: 0x6000}}}
	e.Seg(0, il2cpptest.PFR|il2cpptest.PFX, make([]byte, 64))
	e.Seg(0x2000, il2cpptest.PFR|il2cpptest.PFW, words(0, 0, 0x77, 0x1234, 0x99))
	e.Relocs = []il2cpptest.Reloc{
		{Off: 0x2000, Type: il2cpptest.RAArch64Abs64, Sym: 1, Addend: 8},
		{Off: 0x2008, Type: il2cpptest.RAArch64GlobDat, Sym: 1},
		{Off: 0x2010, Type: il2cpptest.RAArch64Abs64, Sym: 2, Addend: 8}, // undefined
		{Off: 0x2018, Type: il2cpptest.RAArch64JumpSlot, Sym: 1},
		{Off: 0x2020, Type: il2cpptest.RAArch64Abs64, Sym: 3}, // past the table
	}
	b := open(t, e)
	wantU64(t, b, 0x2000, 0x5008)
	wantU64(t, b, 0x2008, 0x5000)
	wantU64(t, b, 0x2010, 0)
	wantU64(t, b, 0x2018, 0x1234)
	wantU64(t, b, 0x2020, 0)
	if b.Relocated(0x2018) {
		t.Error("JUMP_SLOT applied")
	}
}

func TestX8664(t *testing.T) {
	e := &il2cpptest.ELF{Machine: il2cpptest.EMX8664}
	e.Seg(0x1000, il2cpptest.PFR|il2cpptest.PFW, words(0, 0))
	e.Pointer(0x1008, 0xbeef)
	// An AArch64 RELATIVE means something else on x86-64: ignored.
	e.Relocs = append(e.Relocs, il2cpptest.Reloc{Off: 0x1000, Type: il2cpptest.RAArch64Relative, Addend: 3})
	b := open(t, e)
	if b.Machine != il2cpptest.EMX8664 {
		t.Errorf("Machine = %d", b.Machine)
	}
	wantU64(t, b, 0x1008, 0xbeef)
	wantU64(t, b, 0x1000, 0)
}

func TestRELR(t *testing.T) {
	ptrs := []uint64{0x2000, 0x2008, 0x2010, 0x2100, 0x2000 + 8*70, 0x2000 + 8*200, 0x2000 + 8*201, 0x2000 + 8*511}
	for _, android := range []bool{false, true} {
		e := &il2cpptest.ELF{RELR: true, AndroidRELR: android}
		e.Seg(0x2000, il2cpptest.PFR|il2cpptest.PFW, make([]byte, 8*512))
		for _, p := range ptrs {
			e.Pointer(p, p+0x10000)
		}
		b := open(t, e)
		set := map[uint64]bool{}
		for _, p := range ptrs {
			set[p] = true
			wantU64(t, b, p, p+0x10000)
		}
		for va := uint64(0x2000); va < 0x2000+8*512; va += 8 {
			if b.Relocated(va) != set[va] {
				t.Errorf("android %v: Relocated(%#x) = %v", android, va, !set[va])
			}
		}
	}
	if got := il2cpptest.RELREncode(ptrs); len(got) != 6 {
		t.Errorf("RELR table has %d words, want 6: %#x", len(got), got)
	}
}

func TestShiftsAndBSS(t *testing.T) {
	e := &il2cpptest.ELF{}
	e.Seg(0, il2cpptest.PFR, words(1, 2, 3))
	e.Seg(0x5000, il2cpptest.PFR|il2cpptest.PFX, words(4, 5))
	d := e.Seg(0x9000, il2cpptest.PFR|il2cpptest.PFW, append(words(6), 0xaa, 0xbb, 0xcc, 0xdd))
	d.Memsz = 0x100
	e.Seg(0xc000, il2cpptest.PFR|il2cpptest.PFW, nil).Memsz = 0x40 // bss only
	raw := e.Bytes()
	if shifts := loadShifts(raw); len(shifts) < 4 || shifts[0] == shifts[1] || shifts[1] == shifts[2] {
		t.Fatalf("fixture shifts %#x are not distinct", shifts)
	}
	b := open(t, e)
	wantU64(t, b, 0x10, 3)
	wantU64(t, b, 0x5008, 5)
	wantU64(t, b, 0x9000, 6)
	wantU64(t, b, 0x9008, 0xddccbbaa) // the file part ends inside the word
	wantU64(t, b, 0x90f8, 0)
	wantU64(t, b, 0xc038, 0)
	if v, ok := b.U32(0x900a); !ok || v != 0xddcc {
		t.Errorf("U32 across the file part's end = %#x, %v", v, ok)
	}
}

// loadShifts reads each PT_LOAD's vaddr minus offset from a library.
func loadShifts(b []byte) []uint64 {
	le := binary.LittleEndian
	var out []uint64
	n := int(le.Uint16(b[56:]))
	for i := range n {
		p := b[64+56*i:]
		if le.Uint32(p) == 1 {
			out = append(out, le.Uint64(p[16:])-le.Uint64(p[8:]))
		}
	}
	return out
}

func TestOutOfBounds(t *testing.T) {
	e := &il2cpptest.ELF{}
	e.Seg(0x1000, il2cpptest.PFR, words(1, 2))
	e.Seg(0x3000, il2cpptest.PFR|il2cpptest.PFW, words(3, 4))
	b := open(t, e)
	wantU64(t, b, 0x1008, 2)
	wantU64(t, b, 0x3008, 4)
	for _, va := range []uint64{0x100c, 0x1010, 0x300c, 0x3010, 0xfff, 0, ^uint64(0) - 3} {
		if _, ok := b.U64(va); ok {
			t.Errorf("U64(%#x) read", va)
		}
	}
	if _, ok := b.U32(0x300c); !ok {
		t.Error("U32 at the segment's last word failed")
	}
	if _, ok := b.U32(0x300e); ok {
		t.Error("U32 past the segment's end read")
	}
	if !b.Mapped(0x3000) || !b.Mapped(0x300f) || b.Mapped(0x3010) || b.Mapped(0x2000) {
		t.Error("Mapped is wrong")
	}
}

func TestErrFormat(t *testing.T) {
	base := func() *il2cpptest.ELF {
		e := &il2cpptest.ELF{}
		e.Seg(0x1000, il2cpptest.PFR|il2cpptest.PFW, words(0))
		e.Pointer(0x1000, 0x10)
		return e
	}
	cases := map[string]func(e *il2cpptest.ELF){
		"32-bit":      func(e *il2cpptest.ELF) { e.Class32 = true },
		"big-endian":  func(e *il2cpptest.ELF) { e.Big = true },
		"arm":         func(e *il2cpptest.ELF) { e.Machine = 40 },
		"APS2":        func(e *il2cpptest.ELF) { e.APS2 = true },
		"REL":         func(e *il2cpptest.ELF) { e.Dyns = append(e.Dyns, [2]uint64{18, 16}) },
		"huge memsz":  func(e *il2cpptest.ELF) { e.Segs[0].Memsz = 1 << 31 },
		"memsz total": func(e *il2cpptest.ELF) { e.Seg(0x100000, il2cpptest.PFR, nil).Memsz = 1 << 24 },
		"overlap":     func(e *il2cpptest.ELF) { e.Seg(0x1004, il2cpptest.PFR, words(0)) },
		"bad RELA": func(e *il2cpptest.ELF) {
			e.Relocs = append(e.Relocs, il2cpptest.Reloc{Off: 0x1000})
			e.Dyns = append(e.Dyns, [2]uint64{9, 16})
		},
	}
	for name, change := range cases {
		e := base()
		change(e)
		b := e.Bytes()
		if _, err := il2cpp.OpenELF(bytes.NewReader(b), int64(len(b))); !errors.Is(err, il2cpp.ErrFormat) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	good := base().Bytes()
	for name, b := range map[string][]byte{
		"empty":     nil,
		"not ELF":   append([]byte("MZ"), good[2:]...),
		"truncated": good[:200],
		"header":    good[:40],
	} {
		if _, err := il2cpp.OpenELF(bytes.NewReader(b), int64(len(b))); !errors.Is(err, il2cpp.ErrFormat) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	tiny := base()
	tiny.Class32 = true
	if _, err := il2cpp.OpenELF(bytes.NewReader(tiny.Bytes()[:52]), 52); err == nil || !bytes.Contains([]byte(err.Error()), []byte("32-bit")) {
		t.Errorf("a 52-byte 32-bit header: err = %v", err)
	}
}

// pairIP builds a library shaped like one patched after linking: 16 KiB
// pages, a shift per segment, an extra tiny writable segment, an extra
// executable one holding an init stub, the dynamic table in its own
// segment at the end, and dynamic entries the reader must ignore.
func pairIP(hash il2cpptest.Hash, align uint64) *il2cpptest.ELF {
	e := &il2cpptest.ELF{Align: align, DynamicSeg: true, Hash: hash}
	e.Syms = []il2cpptest.Sym{{Value: 0x111, Defined: true}, {Value: 0x222, Defined: true}, {Value: 0x333, Defined: true}}
	e.Seg(0, il2cpptest.PFR, make([]byte, 0x100))
	e.Seg(0x8000, il2cpptest.PFR|il2cpptest.PFX, make([]byte, 0x40))
	e.Seg(0x14000, il2cpptest.PFR|il2cpptest.PFW, make([]byte, 0x40))                // the RELRO
	e.Seg(0x20000, il2cpptest.PFR|il2cpptest.PFW, make([]byte, 0x40)).Memsz = 0x1000 // data and bss
	e.Seg(0x30000, il2cpptest.PFR|il2cpptest.PFW, make([]byte, 16))                  // tiny
	e.Seg(0x40000, il2cpptest.PFR|il2cpptest.PFX, make([]byte, 0x20))                // init stub
	e.Pointer(0x14000, 0x8000)
	e.Pointer(0x20008, 0x14000)
	e.Pointer(0x30008, 0x20000)
	for i := range 4 {
		e.Relocs = append(e.Relocs, il2cpptest.Reloc{Off: 0x14010 + 8*uint64(i), Type: il2cpptest.RAArch64Abs64, Sym: uint32(i + 1)})
	}
	e.Dyns = [][2]uint64{
		{il2cpptest.DTNeeded, 0x7777},
		{il2cpptest.DTInit, 0x40000},
		{il2cpptest.DTInitArray, 0xdead0000},
		{il2cpptest.DTInitSz, 24},
	}
	return e
}

func TestPairIPShape(t *testing.T) {
	for _, hash := range []il2cpptest.Hash{il2cpptest.HashSysV, il2cpptest.HashGNU, il2cpptest.HashNone} {
		e := pairIP(hash, 0x4000)
		raw := e.Bytes()
		shifts := loadShifts(raw)
		seen := map[uint64]bool{}
		for _, s := range shifts {
			seen[s] = true
		}
		if len(shifts) != 8 || len(seen) < 4 {
			t.Fatalf("fixture: %d loads, shifts %#x", len(shifts), shifts)
		}
		b := open(t, e)
		wantU64(t, b, 0x14000, 0x8000)
		wantU64(t, b, 0x20008, 0x14000)
		wantU64(t, b, 0x30008, 0x20000)
		wantU64(t, b, 0x14010, 0x111)
		wantU64(t, b, 0x14018, 0x222)
		wantU64(t, b, 0x14020, 0x333)
		if hash != il2cpptest.HashNone {
			// Symbol 4 is past the table as its hash bounds it.
			wantU64(t, b, 0x14028, 0)
		}
	}
}

func TestDataWords(t *testing.T) {
	e := pairIP(il2cpptest.HashSysV, 0x4000)
	b := open(t, e)
	var vas []uint64
	b.DataWords(func(va uint64, at func(int) uint64) bool {
		vas = append(vas, va)
		switch va {
		case 0x14000:
			if at(0) != 0x8000 || at(2) != 0x111 || at(-1) != 0 || at(8) != 0 || at(7) != 0 {
				t.Errorf("at %#x: %#x %#x %#x", va, at(0), at(2), at(-1))
			}
		case 0x30008:
			if at(-1) != 0 || at(0) != 0x20000 || at(1) != 0 {
				t.Errorf("at %#x is wrong", va)
			}
		}
		return true
	})
	// RELRO 8 words, data 8 (the bss is not walked), tiny 2, then the
	// dynamic segment's.
	if len(vas) < 18 || vas[0] != 0x14000 || vas[7] != 0x14038 || vas[8] != 0x20000 || vas[15] != 0x20038 || vas[16] != 0x30000 || vas[17] != 0x30008 {
		t.Errorf("walked %#x", vas)
	}
	for _, va := range vas {
		if va < 0x14000 || va >= 0x40000 && va < 0x44000 {
			t.Errorf("walked a read-only word %#x", va)
		}
	}
	n := 0
	b.DataWords(func(uint64, func(int) uint64) bool { n++; return n < 3 })
	if n != 3 {
		t.Errorf("DataWords went on after false: %d calls", n)
	}
}

func FuzzOpenELF(f *testing.F) {
	// Small pages keep the seeds small, for the fuzzer's sake.
	f.Add(pairIP(il2cpptest.HashSysV, 16).Bytes())
	f.Add(pairIP(il2cpptest.HashGNU, 16).Bytes())
	r := &il2cpptest.ELF{RELR: true, AndroidRELR: true}
	r.Seg(0x1000, il2cpptest.PFR|il2cpptest.PFW, make([]byte, 64))
	r.Pointer(0x1000, 1)
	r.Pointer(0x1030, 2)
	f.Add(r.Bytes())
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 1<<20 {
			return
		}
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		b, err := il2cpp.OpenELF(bytes.NewReader(data), int64(len(data)))
		runtime.ReadMemStats(&after)
		if used := after.TotalAlloc - before.TotalAlloc; used > 16*uint64(len(data))+(4<<20) {
			t.Fatalf("%d bytes allocated for a %d-byte file", used, len(data))
		}
		if err != nil {
			if !errors.Is(err, il2cpp.ErrFormat) {
				t.Fatalf("err = %v", err)
			}
			return
		}
		b.DataWords(func(va uint64, at func(int) uint64) bool {
			at(-3)
			at(5)
			b.U64(va)
			b.Relocated(va)
			b.U32(va + 6)
			return true
		})
	})
}
