package il2cpp

import (
	"bufio"
	"cmp"
	"encoding/binary"
	"fmt"
	"io"
	"slices"
)

// The ELF values the reader knows.
const (
	emX8664   = 62
	emAArch64 = 183

	ptLoad    = 1
	ptDynamic = 2

	pfW = 2

	dtNull     = 0
	dtPLTRelSz = 2
	dtHash     = 4
	dtSymTab   = 6
	dtRela     = 7
	dtRelaSz   = 8
	dtRelaEnt  = 9
	dtSymEnt   = 11
	dtRel      = 17
	dtRelSz    = 18
	dtPLTRel   = 20
	dtJmpRel   = 23
	dtRelrSz   = 35
	dtRelr     = 36
	dtRelrEnt  = 37
	dtGNUHash  = 0x6ffffef5

	dtAndroidRel     = 0x6000000f
	dtAndroidRelSz   = 0x60000010
	dtAndroidRela    = 0x60000011
	dtAndroidRelaSz  = 0x60000012
	dtAndroidRelr    = 0x6fffe000
	dtAndroidRelrSz  = 0x6fffe001
	dtAndroidRelrEnt = 0x6fffe003

	rAArch64Abs64    = 257
	rAArch64GlobDat  = 1025
	rAArch64Relative = 1027
	rX8664_64        = 1
	rX8664GlobDat    = 6
	rX8664Relative   = 8

	relaSize = 24
	symSize  = 24
	maxDyns  = 1 << 16 // entries of the dynamic table
)

// Binary is a shared library's image as the loader maps it at address 0:
// its PT_LOAD segments, with the relocations applied that write into its
// writable ones. It holds the writable segments in memory and reads the
// rest from the file when asked. Nothing changes it once opened, so
// goroutines can share it.
type Binary struct {
	// Machine is EM_AARCH64 (183) or EM_X86_64 (62), for a Mach-O library too.
	Machine uint16

	r    io.ReaderAt
	segs []segment // by vaddr, not overlapping
	shut bool      // one of them is encrypted
}

type segment struct {
	vaddr, memsz uint64
	off, filesz  uint64
	flags        uint32
	shut         bool     // encrypted: nothing of it is read
	data         []byte   // filesz bytes, for a writable segment; nil for the others
	reloc        []uint64 // for a writable segment, a bit per 8-byte word a relocation wrote
}

// OpenELF reads a 64-bit little-endian ELF shared library for AArch64 or
// x86-64, of size bytes, from r. It reads only the program headers, the
// dynamic table and what that points to, never the section headers, which
// protected libraries often damage; it never runs or follows the
// library's init code. It applies the RELA relocations RELATIVE, and
// ABS64 and GLOB_DAT to defined symbols, and the RELR ones, in their
// standard and Android forms, as the loader would at address 0. Anything
// else, a 32-bit library or Android's packed relocations among them, is
// ErrFormat.
func OpenELF(r io.ReaderAt, size int64) (*Binary, error) {
	if size < 16 || size > MaxBinary {
		return nil, bad("size %d", size)
	}
	var h [64]byte
	if _, err := r.ReadAt(h[:min(size, 64)], 0); err != nil {
		return nil, bad("header: %v", err)
	}
	switch {
	case string(h[:4]) != "\x7fELF":
		return nil, bad("not an ELF file")
	case h[4] == 1:
		return nil, bad("32-bit code is not read")
	case h[4] != 2:
		return nil, bad("ELF class %d", h[4])
	case h[5] != 1:
		return nil, bad("big-endian code is not read")
	case size < 64:
		return nil, bad("size %d", size)
	}
	le := binary.LittleEndian
	b := &Binary{Machine: le.Uint16(h[18:]), r: r}
	if b.Machine != emAArch64 && b.Machine != emX8664 {
		return nil, bad("machine %d is not read", b.Machine)
	}
	phoff, phentsize, phnum := le.Uint64(h[32:]), le.Uint16(h[54:]), le.Uint16(h[56:])
	if phentsize != 56 || phnum > maxPhdrs || phoff > uint64(size) || uint64(size)-phoff < uint64(phnum)*56 {
		return nil, bad("program headers")
	}
	ph := make([]byte, int(phnum)*56)
	if _, err := r.ReadAt(ph, int64(phoff)); err != nil {
		return nil, bad("program headers: %v", err)
	}
	var dyn *[2]uint64 // offset, size
	var mem, held uint64
	for i := 0; i < int(phnum); i++ {
		p := ph[i*56:]
		typ, flags := le.Uint32(p), le.Uint32(p[4:])
		off, vaddr, filesz, memsz := le.Uint64(p[8:]), le.Uint64(p[16:]), le.Uint64(p[32:]), le.Uint64(p[40:])
		switch typ {
		case ptLoad:
			if memsz == 0 {
				continue
			}
			if filesz > memsz || memsz > maxSegment || off > uint64(size) || filesz > uint64(size)-off || vaddr > ^uint64(0)-memsz {
				return nil, bad("segment %d", i)
			}
			if mem += memsz; mem > min(4*uint64(size), maxSegment) {
				return nil, bad("segments take too much memory")
			}
			s := segment{vaddr: vaddr, memsz: memsz, off: off, filesz: filesz, flags: flags}
			if flags&pfW != 0 {
				if held += filesz; held > uint64(size) {
					return nil, bad("writable segments overlap")
				}
				s.data = make([]byte, filesz)
				if _, err := r.ReadAt(s.data, int64(off)); err != nil {
					return nil, bad("segment %d: %v", i, err)
				}
				s.reloc = make([]uint64, (filesz/8+63)/64)
			}
			b.segs = append(b.segs, s)
		case ptDynamic:
			if dyn != nil {
				return nil, bad("two dynamic tables")
			}
			if off > uint64(size) || filesz > uint64(size)-off || filesz > maxDyns*16 {
				return nil, bad("dynamic table")
			}
			dyn = &[2]uint64{off, filesz}
		}
	}
	slices.SortFunc(b.segs, func(x, y segment) int { return cmp.Compare(x.vaddr, y.vaddr) })
	for i := 1; i < len(b.segs); i++ {
		if b.segs[i].vaddr-b.segs[i-1].vaddr < b.segs[i-1].memsz {
			return nil, bad("segments overlap")
		}
	}
	if dyn == nil {
		return b, nil
	}
	d, err := b.readDynamic(dyn[0], dyn[1])
	if err != nil {
		return nil, err
	}
	if err := b.relocate(d); err != nil {
		return nil, err
	}
	return b, nil
}

func bad(f string, a ...any) error {
	return fmt.Errorf("%w: ELF: %s", ErrFormat, fmt.Sprintf(f, a...))
}

// readDynamic reads the dynamic table at off, of n bytes, up to DT_NULL,
// keeping the last value of each tag, as the loader does.
func (b *Binary) readDynamic(off, n uint64) (map[int64]uint64, error) {
	p := make([]byte, n/16*16)
	if _, err := b.r.ReadAt(p, int64(off)); err != nil {
		return nil, bad("dynamic table: %v", err)
	}
	d := map[int64]uint64{}
	for i := 0; i < len(p); i += 16 {
		tag := int64(binary.LittleEndian.Uint64(p[i:]))
		if tag == dtNull {
			break
		}
		d[tag] = binary.LittleEndian.Uint64(p[i+8:])
	}
	return d, nil
}

// relocate applies the relocations the dynamic table d lists.
func (b *Binary) relocate(d map[int64]uint64) error {
	if d[dtAndroidRelaSz] != 0 || d[dtAndroidRelSz] != 0 || d[dtAndroidRela] != 0 || d[dtAndroidRel] != 0 {
		return bad("packed relocations are not read")
	}
	if d[dtRelSz] != 0 {
		return bad("REL relocations are not read")
	}
	syms, err := b.symbols(d)
	if err != nil {
		return err
	}
	if ent, ok := d[dtRelaEnt]; ok && ent != relaSize {
		return bad("RELA entry size %d", ent)
	}
	if err := b.rela(d[dtRela], d[dtRelaSz], syms); err != nil {
		return err
	}
	if pltrel, ok := d[dtPLTRel]; ok && pltrel == dtRela {
		if err := b.rela(d[dtJmpRel], d[dtPLTRelSz], syms); err != nil {
			return err
		}
	}
	for _, t := range [][3]int64{{dtRelr, dtRelrSz, dtRelrEnt}, {dtAndroidRelr, dtAndroidRelrSz, dtAndroidRelrEnt}} {
		if ent, ok := d[t[2]]; ok && ent != 8 {
			return bad("RELR entry size %d", ent)
		}
		if err := b.relr(d[t[0]], d[t[1]]); err != nil {
			return err
		}
	}
	return nil
}

// symtab is the dynamic symbol table, read one symbol at a time.
type symtab struct {
	b     *Binary
	off   uint64 // in the file
	n     uint64
	cache map[uint32]uint64
}

const undefined = ^uint64(0) // no value: an undefined symbol

// symbols finds the dynamic symbol table and its length: DT_HASH's
// nchain, else what DT_GNU_HASH covers, else up to its segment's end.
func (b *Binary) symbols(d map[int64]uint64) (*symtab, error) {
	va, ok := d[dtSymTab]
	if !ok {
		return &symtab{b: b}, nil
	}
	if ent, ok := d[dtSymEnt]; ok && ent != symSize {
		return nil, bad("symbol size %d", ent)
	}
	off, avail, ok := b.fileAt(va)
	if !ok {
		return nil, bad("symbol table outside the file")
	}
	n := avail / symSize
	if hva, ok := d[dtHash]; ok {
		var h [8]byte
		if !b.readFile(hva, h[:]) {
			return nil, bad("hash table outside the file")
		}
		n = uint64(binary.LittleEndian.Uint32(h[4:]))
	} else if gva, ok := d[dtGNUHash]; ok {
		var err error
		if n, err = b.gnuHashSyms(gva); err != nil {
			return nil, err
		}
	}
	if n > maxSyms || n > avail/symSize {
		return nil, bad("symbol table")
	}
	return &symtab{b: b, off: off, n: n, cache: map[uint32]uint64{}}, nil
}

// gnuHashSyms counts the symbols a DT_GNU_HASH table at va covers: one
// past the end of the chain of its highest bucket.
func (b *Binary) gnuHashSyms(va uint64) (uint64, error) {
	var h [16]byte
	if !b.readFile(va, h[:]) {
		return 0, bad("GNU hash table outside the file")
	}
	le := binary.LittleEndian
	nbuckets, symoff, bloom := uint64(le.Uint32(h[:])), uint64(le.Uint32(h[4:])), uint64(le.Uint32(h[8:]))
	if nbuckets > maxSyms || bloom > maxSyms {
		return 0, bad("GNU hash table")
	}
	buckets := va + 16 + bloom*8
	off, avail, ok := b.fileAt(buckets)
	if !ok || avail < nbuckets*4 {
		return 0, bad("GNU hash table outside the file")
	}
	br := bufio.NewReader(io.NewSectionReader(b.r, int64(off), int64(nbuckets*4)))
	var top uint64
	for range nbuckets {
		var w [4]byte
		if _, err := io.ReadFull(br, w[:]); err != nil {
			return 0, bad("GNU hash table: %v", err)
		}
		top = max(top, uint64(le.Uint32(w[:])))
	}
	if top < symoff {
		return symoff, nil
	}
	chain := buckets + nbuckets*4
	for i := top; ; i++ {
		var w [4]byte
		if i-symoff > maxSyms || !b.readFile(chain+(i-symoff)*4, w[:]) {
			return 0, bad("GNU hash chain")
		}
		if le.Uint32(w[:])&1 != 0 {
			return i + 1, nil
		}
	}
}

// value is symbol i's value, or undefined.
func (t *symtab) value(i uint32) uint64 {
	if i == 0 {
		return 0
	}
	if uint64(i) >= t.n {
		return undefined
	}
	if v, ok := t.cache[i]; ok {
		return v
	}
	var s [symSize]byte
	v := undefined
	if _, err := t.b.r.ReadAt(s[:], int64(t.off+uint64(i)*symSize)); err == nil && binary.LittleEndian.Uint16(s[6:]) != 0 {
		v = binary.LittleEndian.Uint64(s[8:])
	}
	t.cache[i] = v
	return v
}

// rela applies the RELA table at va, of n bytes.
func (b *Binary) rela(va, n uint64, syms *symtab) error {
	if n == 0 {
		return nil
	}
	if n%relaSize != 0 || n/relaSize > maxRelocs {
		return bad("RELA table size %d", n)
	}
	off, avail, ok := b.fileAt(va)
	if !ok || avail < n {
		return bad("RELA table outside the file")
	}
	relative, abs, glob := uint32(rAArch64Relative), uint32(rAArch64Abs64), uint32(rAArch64GlobDat)
	if b.Machine == emX8664 {
		relative, abs, glob = rX8664Relative, rX8664_64, rX8664GlobDat
	}
	le := binary.LittleEndian
	br := bufio.NewReaderSize(io.NewSectionReader(b.r, int64(off), int64(n)), 1<<16)
	var e [relaSize]byte
	for range n / relaSize {
		if _, err := io.ReadFull(br, e[:]); err != nil {
			return bad("RELA table: %v", err)
		}
		at, info, addend := le.Uint64(e[:]), le.Uint64(e[8:]), le.Uint64(e[16:])
		switch typ := uint32(info); typ {
		case relative:
			b.put(at, addend)
		case abs, glob:
			if v := syms.value(uint32(info >> 32)); v != undefined {
				b.put(at, v+addend)
			} else {
				b.put(at, 0)
			}
		}
	}
	return nil
}

// relr applies the RELR table at va, of n bytes. At address 0 each word
// it names keeps the value the file holds.
func (b *Binary) relr(va, n uint64) error {
	if n == 0 {
		return nil
	}
	if n%8 != 0 || n/8 > maxRelocs {
		return bad("RELR table size %d", n)
	}
	off, avail, ok := b.fileAt(va)
	if !ok || avail < n {
		return bad("RELR table outside the file")
	}
	br := bufio.NewReaderSize(io.NewSectionReader(b.r, int64(off), int64(n)), 1<<16)
	var where uint64
	var e [8]byte
	for range n / 8 {
		if _, err := io.ReadFull(br, e[:]); err != nil {
			return bad("RELR table: %v", err)
		}
		w := binary.LittleEndian.Uint64(e[:])
		if w&1 == 0 {
			b.mark(w)
			where = w + 8
			continue
		}
		for i := uint64(0); w>>1 != 0; i++ {
			if w >>= 1; w&1 != 0 {
				b.mark(where + i*8)
			}
		}
		where += 63 * 8
	}
	return nil
}

// put writes v at va, as a relocation does, if the 8 bytes there lie in a
// writable segment's file part; it skips any other place.
func (b *Binary) put(va, v uint64) {
	if s := b.writable(va); s != nil {
		binary.LittleEndian.PutUint64(s.data[va-s.vaddr:], v)
		s.markAt(va)
	}
}

// mark notes a RELR relocation at va.
func (b *Binary) mark(va uint64) {
	if s := b.writable(va); s != nil {
		s.markAt(va)
	}
}

func (b *Binary) writable(va uint64) *segment {
	s := b.seg(va)
	if s == nil || s.data == nil || va-s.vaddr > s.filesz || s.filesz-(va-s.vaddr) < 8 {
		return nil
	}
	return s
}

func (s *segment) markAt(va uint64) {
	if r := va - s.vaddr; r%8 == 0 {
		s.reloc[r/512] |= 1 << (r / 8 % 64)
	}
}

// seg is the segment holding va, or nil.
func (b *Binary) seg(va uint64) *segment {
	i, _ := slices.BinarySearchFunc(b.segs, va, func(s segment, va uint64) int {
		if s.vaddr <= va {
			return -1
		}
		return 1
	})
	if i == 0 {
		return nil
	}
	s := &b.segs[i-1]
	if va-s.vaddr >= s.memsz {
		return nil
	}
	return s
}

// fileAt maps va to its file offset, with the bytes of its segment's file
// part from there on.
func (b *Binary) fileAt(va uint64) (off, avail uint64, ok bool) {
	s := b.seg(va)
	if s == nil || s.shut || va-s.vaddr >= s.filesz {
		return 0, 0, false
	}
	return s.off + va - s.vaddr, s.filesz - (va - s.vaddr), true
}

// readFile reads len(p) bytes at va from the file part of one segment.
func (b *Binary) readFile(va uint64, p []byte) bool {
	off, avail, ok := b.fileAt(va)
	if !ok || avail < uint64(len(p)) {
		return false
	}
	_, err := b.r.ReadAt(p, int64(off))
	return err == nil
}

// read reads len(p) bytes at va, all in one segment; the bytes past the
// segment's file part read as zero.
func (b *Binary) read(va uint64, p []byte) bool {
	s := b.seg(va)
	if s == nil || s.shut || s.memsz-(va-s.vaddr) < uint64(len(p)) {
		return false
	}
	clear(p)
	r := va - s.vaddr
	if r >= s.filesz {
		return true
	}
	n := min(uint64(len(p)), s.filesz-r)
	if s.data != nil {
		copy(p, s.data[r:r+n])
		return true
	}
	_, err := b.r.ReadAt(p[:n], int64(s.off+r))
	return err == nil
}

// U64 is the 8 bytes at va, relocated. It is false unless they all lie in
// one segment.
func (b *Binary) U64(va uint64) (uint64, bool) {
	var p [8]byte
	if !b.read(va, p[:]) {
		return 0, false
	}
	return binary.LittleEndian.Uint64(p[:]), true
}

// U32 is the 4 bytes at va. It is false unless they all lie in one
// segment.
func (b *Binary) U32(va uint64) (uint32, bool) {
	var p [4]byte
	if !b.read(va, p[:]) {
		return 0, false
	}
	return binary.LittleEndian.Uint32(p[:]), true
}

// Mapped says whether va lies in a segment.
func (b *Binary) Mapped(va uint64) bool {
	return b.seg(va) != nil
}

// Relocated says whether a relocation applied to the 8-byte word at va,
// which must be 8-aligned within its segment.
func (b *Binary) Relocated(va uint64) bool {
	s := b.seg(va)
	if s == nil || s.reloc == nil || (va-s.vaddr)%8 != 0 || va-s.vaddr >= s.filesz {
		return false
	}
	r := va - s.vaddr
	return s.reloc[r/512]&(1<<(r/8%64)) != 0
}

// DataWords calls fn for each 8-aligned word of the file part of the
// writable segments, in address order, until fn returns false. at(i) is
// the relocated word i words after va, or 0 past the segment's file part
// (or before its start, for a negative i).
func (b *Binary) DataWords(fn func(va uint64, at func(i int) uint64) bool) {
	for k := range b.segs {
		s := &b.segs[k]
		if s.data == nil {
			continue
		}
		first := (8 - s.vaddr%8) % 8
		var r uint64
		at := func(i int) uint64 {
			j := int64(r) + int64(i)*8
			if j < 0 || uint64(j) > s.filesz || s.filesz-uint64(j) < 8 {
				return 0
			}
			return binary.LittleEndian.Uint64(s.data[j:])
		}
		for r = first; r+8 <= s.filesz; r += 8 {
			if !fn(s.vaddr+r, at) {
				return
			}
		}
	}
}
