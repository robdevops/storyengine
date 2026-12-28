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
// as they are for a library loaded where its segments say, so none needs
// to be relocated; a library that has them in chains instead, as linkers
// can write for iOS 14 on, or whose code is encrypted, is ErrFormat.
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
			return nil, badMach("chained pointers are not read")
		case lcEncryption, lcEncryption64:
			if len(c) < 20 || le.Uint32(c[16:]) != 0 {
				return nil, badMach("its code is encrypted")
			}
		case lcSegment64:
			if len(c) < machSegment || len(b.segs) >= maxPhdrs {
				return nil, badMach("segment")
			}
			s := segment{vaddr: le.Uint64(c[24:]), memsz: le.Uint64(c[32:]), off: le.Uint64(c[40:]), filesz: le.Uint64(c[48:])}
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
	return b, nil
}
