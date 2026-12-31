// Package machtest writes small iPhone executables for tests: strings,
// and functions of 64-bit ARM code written by hand, as machocode.Read
// reads them.
package machtest

import (
	"bytes"
	"encoding/binary"
)

const (
	base     = 1 << 32        // where the file is loaded
	textAt   = base + 0x1000  // the code's address
	stringAt = base + 0x40000 // the strings'
	tableAt  = base + 0x80000 // the tables of jumps'
	bias     = 32             // before a string Swift names by its address
)

// File is an executable being written.
type File struct {
	text, strs, tables []byte
	starts             []uint64
	lists              []byte
	// Encrypted marks its code so.
	Encrypted bool
}

// Func is a function being written: the file's last.
type Func struct {
	f *File
	// At is its address.
	At uint64
}

// Func starts a function.
func (f *File) Func() *Func {
	at := textAt + uint64(len(f.text))
	f.starts = append(f.starts, at)
	return &Func{f, at}
}

// Op adds instructions.
func (c *Func) Op(ws ...uint32) *Func {
	for _, w := range ws {
		c.f.text = binary.LittleEndian.AppendUint32(c.f.text, w)
	}
	return c
}

// PC is the address of the next instruction.
func (c *Func) PC() uint64 { return textAt + uint64(len(c.f.text)) }

// Num sets register r to n.
func (c *Func) Num(r uint32, n uint64) *Func {
	c.Op(0xd2800000 | uint32(n&0xffff)<<5 | r) // movz
	for i := uint32(1); i < 4; i++ {
		if h := uint32(n >> (16 * i) & 0xffff); h != 0 {
			c.Op(0xf2800000 | i<<21 | h<<5 | r) // movk
		}
	}
	return c
}

// addr sets register r to address a.
func (c *Func) addr(r uint32, a uint64) *Func {
	n := uint32(a - c.PC())
	return c.Op(0x10000000 | n&3<<29 | n>>2&0x7ffff<<5 | r) // adr
}

// Str sets registers r and r+1 to the Swift string s, a short one by its
// bytes, a longer one by its address.
func (c *Func) Str(r uint32, s string) *Func {
	if len(s) < 16 {
		b := make([]byte, 16)
		copy(b, s)
		b[15] = 0xe0 | byte(len(s))
		return c.Num(r, binary.LittleEndian.Uint64(b)).Num(r+1, binary.LittleEndian.Uint64(b[8:]))
	}
	at := stringAt + uint64(len(c.f.strs))
	c.f.strs = append(append(c.f.strs, s...), 0)
	return c.Num(r, 0xd000<<48|uint64(len(s))).addr(r+1, at-bias).Op(0xb2410000 | (r+1)<<5 | (r + 1)) // orr, 1<<63
}

// Keep stores registers 0 and 1, a string, at the stack's place i.
func (c *Func) Keep(i uint32) *Func {
	return c.Op(0xa9000000 | i*4<<15 | 1<<10 | 31<<5) // stp x0, x1, [sp, #i*32]
}

// Entry stores the string s at the stack's place i and the number n
// after it, an entry of a table from strings to an enum's cases.
func (c *Func) Entry(i uint32, s string, n uint64) *Func {
	return c.Str(0, s).Keep(i).Num(2, n).Op(0x39000000 | (i*32+16)<<10 | 31<<5 | 2) // strb w2, [sp, #i*32+16]
}

// Call calls the function at to.
func (c *Func) Call(to uint64) *Func { return c.Op(0x94000000 | uint32(int64(to-c.PC())>>2)&0x3ffffff) }

// Jump goes n instructions on from itself.
func (c *Func) Jump(n int32) *Func { return c.Op(0x14000000 | uint32(n)&0x3ffffff) }

// Unless goes n instructions on from itself if register 0 is false.
func (c *Func) Unless(n uint32) *Func { return c.Op(0x36000000 | n<<5) } // tbz w0, #0

// Ret returns.
func (c *Func) Ret() *Func { return c.Op(0xd65f03c0) }

// Enum is the address of a function that returns the names of an enum's
// cases, by the number it is given.
func (f *File) Enum(names ...string) uint64 {
	c := f.Func()
	table := tableAt + uint64(len(f.tables))
	c.Op(0x92401c08) // and x8, x0, #0xff
	c.addr(9, table) // adr x9, table
	c.Op(0xb8a8792a) // ldrsw x10, [x9, x8, lsl #2]
	c.Op(0x8b0a0129) // add x9, x9, x10
	c.Op(0xd61f0120) // br x9
	for _, n := range names {
		f.tables = binary.LittleEndian.AppendUint32(f.tables, uint32(c.PC()-table))
		c.Str(0, n).Ret()
	}
	f.tables = append(f.tables, 0, 0, 0, 0x7f) // no case's
	return c.At
}

// Lookup is the address of a function that looks up the name the
// function at enum gives for the number it is given.
func (f *File) Lookup(enum uint64) uint64 {
	c := f.Func()
	c.Call(enum).Ret()
	return c.At
}

// Bytes is the file.
func (f *File) Bytes() []byte {
	var starts []byte
	last := uint64(base)
	for _, s := range f.starts {
		starts = binary.AppendUvarint(starts, s-last)
		last = s
	}
	starts = append(starts, 0)
	type section struct {
		name string
		at   uint64
		data []byte
	}
	secs := []section{{"__text", textAt, f.text}, {"__cstring", stringAt, f.strs}, {"__const", tableAt, f.tables}}
	const header = 32
	size := 72 + 80*len(secs) + 72 + 16 + 24
	off := uint64(header + size)
	var cmds, data bytes.Buffer
	put := func(vs ...any) {
		for _, v := range vs {
			binary.Write(&cmds, binary.LittleEndian, v)
		}
	}
	name := func(s string) (b [16]byte) { copy(b[:], s); return b }
	total := off + uint64(len(f.text)+len(f.strs)+len(f.tables))
	put(uint32(0x19), uint32(72+80*len(secs)), name("__TEXT"), uint64(base), uint64(1<<24), uint64(0), total, uint32(5), uint32(5), uint32(len(secs)), uint32(0))
	for _, s := range secs {
		put(name(s.name), name("__TEXT"), s.at, uint64(len(s.data)), uint32(off)+uint32(data.Len()), [7]uint32{})
		data.Write(s.data)
	}
	put(uint32(0x19), uint32(72), name("__LINKEDIT"), uint64(base+1<<24), uint64(1<<14), total, uint64(len(starts)), uint32(1), uint32(1), uint32(0), uint32(0))
	put(uint32(0x26), uint32(16), uint32(total), uint32(len(starts))) // LC_FUNCTION_STARTS
	crypt := uint32(0)
	if f.Encrypted {
		crypt = 1
	}
	put(uint32(0x2c), uint32(24), uint32(0), uint32(0), crypt, uint32(0)) // LC_ENCRYPTION_INFO_64
	data.Write(starts)
	var out bytes.Buffer
	for _, v := range []uint32{0xfeedfacf, 0x0100000c, 0, 2, 4, uint32(size), 0, 0} {
		binary.Write(&out, binary.LittleEndian, v)
	}
	out.Write(cmds.Bytes())
	out.Write(data.Bytes())
	if f.lists != nil {
		out.Write(make([]byte, -out.Len()&7))
		out.Write(f.lists)
	}
	return out.Bytes()
}

// Pairs adds a list of pairs of short Swift strings, ready made, at the
// file's end.
func (f *File) Pairs(list ...[2]string) {
	f.lists = binary.LittleEndian.AppendUint64(f.lists, uint64(len(list)))
	f.lists = binary.LittleEndian.AppendUint64(f.lists, uint64(2*len(list)))
	for _, p := range list {
		for _, s := range p {
			var b [16]byte
			copy(b[:15], s)
			b[15] = 0xe0 + byte(len(s))
			f.lists = append(f.lists, b[:]...)
		}
	}
}

// Only32 returns the Mach-O header of a 32-bit ARM executable, and
// nothing after it.
func Only32() []byte {
	var b []byte
	for _, v := range []uint32{0xfeedface, 12, 11, 2, 0, 0, 0} {
		b = binary.LittleEndian.AppendUint32(b, v)
	}
	return b
}

// Fat is one file of the executables given, one for each kind of
// processor.
func Fat(files ...[]byte) []byte {
	const align = 4 << 10
	b := binary.BigEndian.AppendUint32(nil, 0xcafebabe)
	b = binary.BigEndian.AppendUint32(b, uint32(len(files)))
	at := align
	for _, f := range files {
		cpu, sub := binary.LittleEndian.Uint32(f[4:]), binary.LittleEndian.Uint32(f[8:])
		for _, v := range []uint32{cpu, sub, uint32(at), uint32(len(f)), 12} {
			b = binary.BigEndian.AppendUint32(b, v)
		}
		at += (len(f) + align - 1) / align * align
	}
	for _, f := range files {
		b = append(b, make([]byte, (align-len(b)%align)%align)...)
		b = append(b, f...)
	}
	return b
}
