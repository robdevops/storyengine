package il2cpptest

import "encoding/binary"

// Load commands of a Mach-O library, for ELF.Cmds.
const (
	LCUUID          = 0x1b
	LCEncryption64  = 0x2c
	LCChainedFixups = 0x80000034
)

// machO lays the library out as an iPhone app's: a Mach-O file whose
// segments Align (16 KiB) apart hold their pointers as they are.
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
		body = append(body, s.Data...)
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

func machCmd(cmd uint32, data []byte) []byte {
	b := binary.LittleEndian.AppendUint32(nil, cmd)
	b = binary.LittleEndian.AppendUint32(b, uint32(8+len(data)))
	return append(b, data...)
}
