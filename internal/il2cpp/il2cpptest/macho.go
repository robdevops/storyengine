package il2cpptest

import (
	"encoding/binary"
	"slices"
)

// Load commands of a Mach-O library, for ELF.Cmds.
const (
	LCUUID          = 0x1b
	LCEncryption64  = 0x2c
	LCChainedFixups = 0x80000034
)

// machO lays the library out as an iPhone app's: a Mach-O file whose
// segments Align (16 KiB) apart hold their pointers as they are, or in
// chains.
func (e *ELF) machO() []byte {
	le := binary.LittleEndian
	align := e.Align
	if align == 0 {
		align = 0x4000
	}
	cpu := uint32(0x0100000c)
	if e.Machine == EMX8664 {
		cpu = 0x01000007
	}
	cmds := [][]byte{machCmd(LCUUID, make([]byte, 16))}
	for _, c := range e.Cmds {
		cmds = append(cmds, machCmd(c.Cmd, c.Data))
	}
	var fixups []byte
	if e.Chained != 0 {
		fixups = e.chain()
		cmds = append(cmds, machCmd(LCChainedFixups, make([]byte, 8)))
	}
	linked := len(cmds) - 1 // the command of the chains
	if e.AppStore {
		cmds = append(cmds, machCmd(LCEncryption64, make([]byte, 16)))
	}
	locked := len(cmds) - 1 // the command of the encryption
	size := uint64(32)
	for _, c := range cmds {
		size += uint64(len(c))
	}
	off := size + uint64(len(e.Segs))*72
	var body []byte
	for _, s := range e.Segs {
		for (off+uint64(len(body)))%align != 0 {
			body = append(body, 0)
		}
		p := make([]byte, 64)
		copy(p, "__DATA")
		le.PutUint64(p[16:], s.Vaddr)
		le.PutUint64(p[24:], max(s.Memsz, uint64(len(s.Data))))
		le.PutUint64(p[32:], off+uint64(len(body)))
		le.PutUint64(p[40:], uint64(len(s.Data)))
		prot := uint32(1) // to read, to write, to run: the other way round than an ELF's
		if s.Flags&PFW != 0 {
			prot |= 2
		}
		if s.Flags&PFX != 0 {
			prot |= 4
		}
		le.PutUint32(p[48:], prot)
		le.PutUint32(p[52:], prot)
		cmds = append(cmds, machCmd(0x19, p))
		data := s.Data
		if e.AppStore && s.Flags&PFX != 0 {
			le.PutUint32(cmds[locked][8:], uint32(off)+uint32(len(body)))
			le.PutUint32(cmds[locked][12:], uint32(len(data)))
			le.PutUint32(cmds[locked][16:], 1)
			data = slices.Clone(data)
			for i := range data {
				data[i] ^= byte(0x5a + i*7)
			}
		}
		body = append(body, data...)
	}
	if fixups != nil {
		le.PutUint32(cmds[linked][8:], uint32(off)+uint32(len(body)))
		le.PutUint32(cmds[linked][12:], uint32(len(fixups)))
		body = append(body, fixups...)
	}
	var out []byte
	for _, v := range []uint32{0xfeedfacf, cpu, 0, 6, uint32(len(cmds)), uint32(off - 32), 0, 0} {
		out = le.AppendUint32(out, v)
	}
	for _, c := range cmds {
		out = append(out, c...)
	}
	return append(out, body...)
}

// chain writes the pointers that Pointer placed as chains, one a page of
// 16 KiB, and is the table that says where each begins.
func (e *ELF) chain() []byte {
	const page = 0x4000
	le := binary.LittleEndian
	out := make([]byte, 32)
	le.PutUint32(out[4:], 32)
	out = le.AppendUint32(out, uint32(len(e.Segs)))
	at := len(out)
	out = append(out, make([]byte, 4*len(e.Segs))...)
	all := slices.Clone(e.relr)
	slices.Sort(all)
	all = slices.Compact(all)
	for i, s := range e.Segs {
		pages := (len(s.Data) + page - 1) / page
		first := slices.Repeat([]uint16{0xffff}, pages)
		last := -1 // where the one before in this page is
		found := false
		for _, va := range all {
			if va < s.Vaddr || va >= s.Vaddr+uint64(len(s.Data)) {
				continue
			}
			r := int(va - s.Vaddr)
			if last >= 0 && last/page == r/page {
				le.PutUint64(s.Data[last:], le.Uint64(s.Data[last:])|uint64(r-last)/4<<51)
			} else {
				first[r/page] = uint16(r % page)
			}
			last, found = r, true
		}
		if !found {
			continue
		}
		le.PutUint32(out[at+4*i:], uint32(len(out)-32))
		out = le.AppendUint32(out, uint32(22+2*pages))
		out = le.AppendUint16(out, page)
		out = le.AppendUint16(out, e.Chained)
		out = le.AppendUint64(out, s.Vaddr)
		out = le.AppendUint32(out, 0)
		out = le.AppendUint16(out, uint16(pages))
		for _, p := range first {
			out = le.AppendUint16(out, p)
		}
		out = append(out, make([]byte, (4-len(out)%4)%4)...)
	}
	return out
}

func machCmd(cmd uint32, data []byte) []byte {
	b := binary.LittleEndian.AppendUint32(nil, cmd)
	b = binary.LittleEndian.AppendUint32(b, uint32(8+len(data)))
	return append(b, data...)
}
