package il2cpp

import (
	"cmp"
	"encoding/binary"
	"fmt"
	"io"
	"slices"
)

// The Mach-O values the reader knows.
const (
	machMagic64 = 0xfeedfacf
	machARM64   = 0x0100000c

	lcSegment64     = 0x19
	lcEncryption    = 0x21
	lcEncryption64  = 0x2c
	lcChainedFixups = 0x80000034

	machHead     = 32
	machSegment  = 72 // a segment's command, without its sections
	machWritable = 2  // in a segment's initial protection
	maxCommands  = 1 << 20
)

// openLibrary reads a build's native library, in either form: OpenELF and
// OpenMachO say which are read.
func openLibrary(r io.ReaderAt, size int64) (*Binary, error) {
	var h [4]byte
	if _, err := r.ReadAt(h[:], 0); err == nil && binary.LittleEndian.Uint32(h[:]) == machMagic64 {
		return OpenMachO(r, size)
	}
	return OpenELF(r, size)
}

func badMach(f string, a ...any) error {
	return fmt.Errorf("%w: Mach-O: %s", ErrFormat, fmt.Sprintf(f, a...))
}

// OpenMachO reads a 64-bit Mach-O library for arm64, an iPhone app's, of
// size bytes, from r, by its segments alone. Its pointers are in the file
// as they are for a library loaded where its segments say, or in chains,
// as linkers write them for iOS 14 on, which are followed (chains).
//
// In an app from the App Store the segment of its code is encrypted. The
// others aren't, and no more is done with that one than to note where it
// lies: a read there fails.
func OpenMachO(r io.ReaderAt, size int64) (*Binary, error) {
	if size < machHead || size > MaxBinary {
		return nil, badMach("size %d", size)
	}
	var h [machHead]byte
	if _, err := r.ReadAt(h[:], 0); err != nil {
		return nil, badMach("header: %v", err)
	}
	le := binary.LittleEndian
	if le.Uint32(h[:]) != machMagic64 {
		return nil, badMach("not a 64-bit library")
	}
	if cpu := le.Uint32(h[4:]); cpu != machARM64 {
		return nil, badMach("processor %#x is not read", cpu)
	}
	n, length := le.Uint32(h[16:]), le.Uint32(h[20:])
	if length > maxCommands || int64(length) > size-machHead {
		return nil, badMach("load commands")
	}
	cmds := make([]byte, length)
	if _, err := r.ReadAt(cmds, machHead); err != nil {
		return nil, badMach("load commands: %v", err)
	}
	b := &Binary{Machine: emAArch64, r: r}
	var mem, held uint64
	var order []segment // each segment command's, as the chains count them
	var fixups, shut []byte
	for i := range n {
		if len(cmds) < 8 {
			return nil, badMach("load command %d", i)
		}
		cmd, sz := le.Uint32(cmds), le.Uint32(cmds[4:])
		if sz < 8 || uint64(sz) > uint64(len(cmds)) {
			return nil, badMach("load command %d", i)
		}
		c := cmds[:sz]
		cmds = cmds[sz:]
		switch cmd {
		case lcChainedFixups:
			if fixups != nil || len(c) < 16 {
				return nil, badMach("chained pointers")
			}
			at, sz := le.Uint32(c[8:]), le.Uint32(c[12:])
			if sz > maxFixups || int64(at)+int64(sz) > size {
				return nil, badMach("chained pointers")
			}
			fixups = make([]byte, sz)
			if _, err := r.ReadAt(fixups, int64(at)); err != nil {
				return nil, badMach("chained pointers: %v", err)
			}
		case lcEncryption, lcEncryption64:
			if len(c) < 20 {
				return nil, badMach("load command %d", i)
			}
			if le.Uint32(c[16:]) != 0 {
				shut = c[8:16]
			}
		case lcSegment64:
			if len(c) < machSegment || len(order) >= maxPhdrs {
				return nil, badMach("segment")
			}
			s := segment{vaddr: le.Uint64(c[24:]), memsz: le.Uint64(c[32:]), off: le.Uint64(c[40:]), filesz: le.Uint64(c[48:])}
			order = append(order, s)
			if s.memsz == 0 {
				continue
			}
			if s.filesz > s.memsz || s.memsz > maxSegment || s.off > uint64(size) || s.filesz > uint64(size)-s.off || s.vaddr > ^uint64(0)-s.memsz {
				return nil, badMach("segment %d", len(b.segs))
			}
			if mem += s.memsz; mem > min(4*uint64(size), maxSegment) {
				return nil, badMach("segments take too much memory")
			}
			if le.Uint32(c[60:])&machWritable != 0 {
				if held += s.filesz; held > uint64(size) {
					return nil, badMach("writable segments overlap")
				}
				s.data = make([]byte, s.filesz)
				if _, err := r.ReadAt(s.data, int64(s.off)); err != nil {
					return nil, badMach("segment %d: %v", len(b.segs), err)
				}
			}
			b.segs = append(b.segs, s)
		}
	}
	slices.SortFunc(b.segs, func(x, y segment) int { return cmp.Compare(x.vaddr, y.vaddr) })
	for i := 1; i < len(b.segs); i++ {
		if b.segs[i].vaddr-b.segs[i-1].vaddr < b.segs[i-1].memsz {
			return nil, badMach("segments overlap")
		}
	}
	if shut != nil {
		from, n := uint64(le.Uint32(shut)), uint64(le.Uint32(shut[4:]))
		for i := range b.segs {
			s := &b.segs[i]
			if s.off >= from+n || from >= s.off+s.filesz {
				continue
			}
			if s.data != nil {
				return nil, badMach("its data is encrypted")
			}
			s.shut, b.shut = true, true
		}
	}
	if fixups != nil {
		if err := b.chains(fixups, order); err != nil {
			return nil, err
		}
	}
	return b, nil
}

// The chained pointers the reader knows, those of arm64: a target's low 36
// bits, its high 8, how many 4-byte steps on the next one is, and whether
// it is another library's. The first kind's target is an address, the
// second's counts from the library's start.
const (
	chainedPtr64       = 2
	chainedPtr64Offset = 6

	chainNone  = 0xffff // a page with no pointer
	chainHead  = 22     // a segment's part, without its pages
	maxFixups  = 1 << 26
	pageSmall  = 0x1000
	pageNormal = 0x4000
)

// chains puts the pointers that fixups lists, LC_DYLD_CHAINED_FIXUPS's
// data, into the writable segments, as the loader would at the addresses
// the segments say; one into another library becomes 0. order has each
// segment command's segment.
func (b *Binary) chains(fixups []byte, order []segment) error {
	le := binary.LittleEndian
	bad := func() error { return badMach("chained pointers") }
	// part is fixups from at on, if it has n bytes there.
	part := func(at, n uint64) []byte {
		if at > uint64(len(fixups)) || uint64(len(fixups))-at < n {
			return nil
		}
		return fixups[at:]
	}
	head := part(0, 8)
	if head == nil || le.Uint32(head) != 0 {
		return bad()
	}
	starts := uint64(le.Uint32(head[4:]))
	list := part(starts, 4)
	if list == nil {
		return bad()
	}
	n := uint64(le.Uint32(list))
	if n > uint64(len(order)) || part(starts, 4+4*n) == nil {
		return bad()
	}
	var base uint64 // where the library starts: the segment that holds its header
	for _, s := range b.segs {
		if s.off == 0 && s.filesz > 0 {
			base = s.vaddr
		}
	}
	for k := range n {
		off := uint64(le.Uint32(list[4+4*k:]))
		if off == 0 {
			continue
		}
		p := part(starts+off, chainHead)
		if p == nil {
			return bad()
		}
		page, kind, pages := uint64(le.Uint16(p[4:])), le.Uint16(p[6:]), uint64(le.Uint16(p[20:]))
		if kind != chainedPtr64 && kind != chainedPtr64Offset {
			return badMach("chained pointers of kind %d are not read", kind)
		}
		s := b.seg(order[k].vaddr)
		if order[k].memsz == 0 || s == nil || s.data == nil || page != pageSmall && page != pageNormal || part(starts+off, chainHead+2*pages) == nil {
			return bad()
		}
		for i := range pages {
			at := uint64(le.Uint16(p[chainHead+2*i:]))
			if at == chainNone {
				continue
			}
			for next := uint64(1); next != 0; at += 4 * next {
				r := i*page + at
				if at >= page || r > s.filesz || s.filesz-r < 8 {
					return bad()
				}
				w := le.Uint64(s.data[r:])
				next = w >> 51 & 0xfff
				v := w&(1<<36-1) | w>>36&0xff<<56
				switch {
				case w>>63 != 0:
					v = 0
				case kind == chainedPtr64Offset:
					v += base
				}
				le.PutUint64(s.data[r:], v)
			}
		}
	}
	return nil
}
