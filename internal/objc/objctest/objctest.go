// Package objctest writes small iPhone executables for tests: classes
// of Objective-C, their methods' 64-bit ARM code written by hand, as
// objc.Read reads them.
package objctest

import (
	"bytes"
	"encoding/binary"
	"slices"
)

const (
	base       = 1 << 32 // where the file is loaded
	textAt     = base + 0x1000
	stubsAt    = base + 0x30000
	stringsAt  = base + 0x40000
	constantAt = base + 0x60000 // the constant string objects'
	namesAt    = base + 0x70000 // the messages' names'
	dataAt     = base + 0x80000 // the classes'
	listAt     = base + 0x90000 // the list of classes'
	linksAt    = base + 0xa0000 // the pointers to libraries' things'
	tablesAt   = base + 0xb0000 // the arrays' and tables of jumps'
)

// File is an executable being written.
type File struct {
	text, strs, constants, names, data, list []byte
	at                                       map[string]uint64 // a string's, constant's or name's address
	stubs, links                             []string
	starts                                   []uint64 // the functions'
	tables                                   []byte
	classes                                  []*class
	// Encrypted marks its code so.
	Encrypted bool
}

type class struct {
	name    string
	methods []method
	fields  []field
}

type field struct {
	name string
	at   uint64 // where how far in an object it is, is kept
}

type method struct {
	name, types string
	at          uint64
}

// Code is a method or function being written: the file's last.
type Code struct {
	f *File
	// At is a function's address.
	At uint64
}

// Method starts the method name of the class called class, of types.
func (f *File) Method(class_, name, types string) *Code {
	c := f.class(class_)
	c.methods = append(c.methods, method{name, types, textAt + uint64(len(f.text))})
	return &Code{f: f}
}

func (f *File) class(name string) *class {
	i := slices.IndexFunc(f.classes, func(c *class) bool { return c.name == name })
	if i < 0 {
		i = len(f.classes)
		f.classes = append(f.classes, &class{name: name})
	}
	return f.classes[i]
}

// Block starts a function of no class, a block a method passes on, and
// is its address too, for Address.
func (f *File) Block() (*Code, uint64) {
	return &Code{f: f}, textAt + uint64(len(f.text))
}

// Address sets register r to the address at, as a block's is taken: its
// page, then its place in it.
func (c *Code) Address(r uint32, at uint64) *Code {
	n := uint32(int64(at>>12) - int64(c.pc()>>12))
	return c.Op(0x90000000|n&3<<29|n>>2&0x7ffff<<5|r, 0x91000000|uint32(at&4095)<<10|r<<5|r)
}

func (f *File) keep(key string, at uint64) uint64 {
	if f.at == nil {
		f.at = map[string]uint64{}
	}
	f.at[key] = at
	return at
}

// cstring is the address of s.
func (f *File) cstring(s string) uint64 {
	if at := f.at["c"+s]; at != 0 {
		return at
	}
	at := f.keep("c"+s, stringsAt+uint64(len(f.strs)))
	f.strs = append(append(f.strs, s...), 0)
	return at
}

// Op adds instructions.
func (c *Code) Op(ws ...uint32) *Code {
	for _, w := range ws {
		c.f.text = binary.LittleEndian.AppendUint32(c.f.text, w)
	}
	return c
}

func (c *Code) pc() uint64 { return textAt + uint64(len(c.f.text)) }

// Move sets register to to register from.
func (c *Code) Move(to, from uint32) *Code { return c.Op(0xaa0003e0 | from<<16 | to) }

// Num sets register r to n, of 16 bits.
func (c *Code) Num(r, n uint32) *Code { return c.Op(0xd2800000 | n<<5 | r) }

// Str sets register r to the constant string s.
func (c *Code) Str(r uint32, s string) *Code {
	at := c.f.at["s"+s]
	if at == 0 {
		at = c.f.keep("s"+s, constantAt+uint64(len(c.f.constants)))
		for _, v := range []uint64{0, 0x7c8, c.f.cstring(s), uint64(len(s))} {
			c.f.constants = binary.LittleEndian.AppendUint64(c.f.constants, v)
		}
	}
	n := uint32(at - c.pc())
	return c.Op(0x10000000 | n&3<<29 | n>>2&0x7ffff<<5 | r) // adr
}

// Send sends the message sel to register 0.
func (c *Code) Send(sel string) *Code { return c.Sel(1, sel).Call("_objc_msgSend") }

// Sel sets register r to the name of the message sel.
func (c *Code) Sel(r uint32, sel string) *Code {
	at := c.f.at["m"+sel]
	if at == 0 {
		at = c.f.keep("m"+sel, namesAt+uint64(len(c.f.names)))
		c.f.names = binary.LittleEndian.AppendUint64(c.f.names, c.f.cstring(sel))
	}
	return c.Op(0x58000000 | uint32(at-c.pc())>>2&0x7ffff<<5 | r) // ldr
}

// Call calls the function name of a library's.
func (c *Code) Call(name string) *Code {
	i := slices.Index(c.f.stubs, name)
	if i < 0 {
		i = len(c.f.stubs)
		c.f.stubs = append(c.f.stubs, name)
	}
	return c.Op(0x94000000 | uint32(stubsAt+uint64(i)*12-c.pc())>>2&0x3ffffff) // bl
}

// Zero goes n instructions on from itself if register r is 0.
func (c *Code) Zero(r, n uint32) *Code { return c.Op(0xb4000000 | n<<5 | r) } // cbz

// Ret returns.
func (c *Code) Ret() *Code { return c.Op(0xd65f03c0) }

// put adds the numbers vs to b.
func put(b *[]byte, vs ...any) uint64 {
	at := uint64(len(*b))
	var w bytes.Buffer
	for _, v := range vs {
		binary.Write(&w, binary.LittleEndian, v)
	}
	*b = append(*b, w.Bytes()...)
	return at
}

// Bytes is the file.
func (f *File) Bytes() []byte {
	for _, c := range f.classes {
		list := []any{uint32(24), uint32(len(c.methods))}
		for _, m := range c.methods {
			list = append(list, f.cstring(m.name), f.cstring(m.types), m.at)
		}
		methods := dataAt + put(&f.data, list...)
		fields := []any{uint32(32), uint32(len(c.fields))}
		for _, v := range c.fields {
			fields = append(fields, v.at, f.cstring(v.name), [2]uint64{})
		}
		ro := dataAt + put(&f.data, [3]uint64{}, f.cstring(c.name), methods, uint64(0), dataAt+put(&f.data, fields...))
		put(&f.list, dataAt+put(&f.data, [4]uint64{}, ro))
	}
	type section struct {
		name string
		at   uint64
		data []byte
	}
	stubs := make([]byte, 12*len(f.stubs))
	secs := []section{{"__text", textAt, f.text}, {"__stubs", stubsAt, stubs}, {"__cstring", stringsAt, f.strs}, {"__cfstring", constantAt, f.constants},
		{"__objc_selrefs", namesAt, f.names}, {"__objc_const", dataAt, f.data}, {"__objc_classlist", listAt, f.list},
		{"__got", linksAt, make([]byte, 8*len(f.links))}, {"__const", tablesAt, f.tables}}
	const header = 32
	size := 72 + 80*len(secs) + 24 + 80 + 24 + 72 + 16
	off := uint32(header + size)
	var cmds, data []byte
	name := func(s string) (b [16]byte) { copy(b[:], s); return b }
	total := uint64(off)
	for _, s := range secs {
		total += uint64(len(s.data))
	}
	put(&cmds, uint32(0x19), uint32(72+80*len(secs)), name("__TEXT"), uint64(base), uint64(1<<24), uint64(0), total, uint32(5), uint32(5), uint32(len(secs)), uint32(0))
	for _, s := range secs {
		var rest [7]uint32
		switch s.name { // its kind, its place in the table of indirect symbols, and each one's size
		case "__stubs":
			rest[2], rest[5] = 8, 12
		case "__got":
			rest[2], rest[4] = 6, uint32(len(f.stubs))
		}
		put(&cmds, name(s.name), name("__TEXT"), s.at, uint64(len(s.data)), off+uint32(len(data)), rest)
		data = append(data, s.data...)
	}
	symbols := []byte{0}
	var syms, indirect []byte
	for i, s := range slices.Concat(f.stubs, f.links) {
		put(&syms, uint32(len(symbols)), uint8(1), uint8(0), uint16(0), uint64(0))
		symbols = append(append(symbols, s...), 0)
		put(&indirect, uint32(i))
	}
	n, at := uint32(len(f.stubs)+len(f.links)), off+uint32(len(data))
	put(&cmds, uint32(2), uint32(24), at, n, at+uint32(len(syms)+len(indirect)), uint32(len(symbols)))
	var dy [18]uint32
	dy[12], dy[13] = at+uint32(len(syms)), n
	put(&cmds, uint32(0xb), uint32(80), dy)
	var starts []byte
	last := uint64(base)
	for _, s := range f.starts {
		starts = binary.AppendUvarint(starts, s-last)
		last = s
	}
	starts = append(starts, 0)
	from := at + uint32(len(syms)+len(indirect)+len(symbols))
	put(&cmds, uint32(0x19), uint32(72), name("__LINKEDIT"), uint64(base+1<<24), uint64(1<<14), uint64(from), uint64(len(starts)), [4]uint32{1, 1})
	put(&cmds, uint32(0x26), uint32(16), from, uint32(len(starts))) // LC_FUNCTION_STARTS
	crypt := uint32(0)
	if f.Encrypted {
		crypt = 1
	}
	put(&cmds, uint32(0x2c), uint32(24), uint32(0), uint32(0), crypt, uint32(0)) // LC_ENCRYPTION_INFO_64
	var out []byte
	put(&out, [8]uint32{0xfeedfacf, 0x0100000c, 0, 2, 6, uint32(size), 0, 0})
	return slices.Concat(out, cmds, data, syms, indirect, symbols, starts)
}
