// Package objc reads the classes of an iPhone app written in Objective-C
// from its executable's 64-bit ARM code, and runs one of their methods:
// enough for the arithmetic, tests and branches by which a game's app
// works out a value from its story's variables, or changes one. It runs
// no other method of the app's: the few messages it knows it answers
// itself, and any other makes the run fail, as does any instruction it
// doesn't know. A run that fails changes nothing. Package dexvm does the
// same for an Android app's.
package objc

import (
	"bytes"
	"debug/macho"
	"encoding/binary"
	"errors"
	"strings"
	"unicode/utf8"
)

// File is an executable's classes, and what their code refers to.
type File struct {
	order   binary.ByteOrder
	secs    []section
	base    uint64
	stubs   map[uint64]string // the functions of libraries, by the address called
	links   map[uint64]string // what of a library's the pointer at an address is filled in with
	Methods []*Method
	seen    int               // the entries of method lists read
	classes map[string]uint64 // where what each class has is, by its name
}

type section struct {
	name string
	addr uint64
	data []byte
}

// Method is a method of a class of the app's, not one of a category's.
type Method struct {
	Class, Name string
	Static      bool
	// Types is what it returns and takes, as the compiler writes them:
	// "v24@0:8q16" returns nothing and takes a 64-bit whole number.
	Types string
	At    uint64
	f     *File
	code  []byte
}

const (
	maxMethods = 1 << 17
	maxString  = 1 << 10
	maxCode    = 1 << 16
	pointer    = 1<<36 - 1 // the bits of a pointer that are its address: the rest can hold a fixup's
)

var errNoCode = errors.New("no Objective-C class whose 64-bit ARM code can be read")

// Read gives the classes of the executable b. One encrypted, or for
// other processors only, has none that can be read.
func Read(b []byte) (*File, error) {
	f, _, err := open(b)
	if err != nil {
		return nil, err
	}
	f.readClasses()
	if len(f.Methods) == 0 {
		return nil, errNoCode
	}
	return f, nil
}

// open is the executable b, but for its classes, and its 64-bit ARM part.
func open(b []byte) (*File, *macho.File, error) {
	var m *macho.File
	if fat, err := macho.NewFatFile(bytes.NewReader(b)); err == nil {
		for _, a := range fat.Arches {
			if a.Cpu == macho.CpuArm64 {
				m = a.File
			}
		}
	} else if m, err = macho.NewFile(bytes.NewReader(b)); err != nil {
		return nil, nil, err
	}
	if m == nil || m.Cpu != macho.CpuArm64 {
		return nil, nil, errNoCode
	}
	const encryption = 0x2c // LC_ENCRYPTION_INFO_64
	for _, l := range m.Loads {
		if raw := l.Raw(); len(raw) >= 20 && m.ByteOrder.Uint32(raw) == encryption && m.ByteOrder.Uint32(raw[16:]) != 0 {
			return nil, nil, errNoCode
		}
	}
	f := &File{order: m.ByteOrder, stubs: map[uint64]string{}, links: map[uint64]string{}}
	if s := m.Segment("__TEXT"); s != nil {
		f.base = s.Addr
	}
	for _, s := range m.Sections {
		if s.Flags&0xff == 1 { // zeros, none of them in the file
			continue
		}
		if d, err := s.Data(); err == nil {
			f.secs = append(f.secs, section{s.Name, s.Addr, d})
		}
		switch s.Name {
		case "__stubs":
			f.readStubs(m, s, 0, f.stubs)
		case "__got":
			f.readStubs(m, s, 8, f.links)
		}
	}
	return f, m, nil
}

// readStubs names in into the functions the stubs in s jump to, or what its
// pointers, each of the size each if it isn't 0, are filled in with: s's
// place in the table of indirect symbols and each stub's size aren't
// among what debug/macho gives, so they are read from its load command.
func (f *File) readStubs(m *macho.File, s *macho.Section, each uint64, into map[uint64]string) {
	if m.Symtab == nil || m.Dysymtab == nil {
		return
	}
	const segment, header, size = 0x19, 72, 80
	for _, l := range m.Loads {
		raw := l.Raw()
		if len(raw) < header || m.ByteOrder.Uint32(raw) != segment {
			continue
		}
		for sec := raw[header:]; len(sec) >= size; sec = sec[size:] {
			if m.ByteOrder.Uint64(sec[32:]) != s.Addr || string(bytes.TrimRight(sec[:16], "\x00")) != s.Name {
				continue
			}
			first := int(m.ByteOrder.Uint32(sec[68:]))
			if each == 0 {
				each = uint64(m.ByteOrder.Uint32(sec[72:]))
			}
			for i := 0; each > 0 && uint64(i) < s.Size/each; i++ {
				if first+i >= len(m.Dysymtab.IndirectSyms) {
					return
				}
				if n := m.Dysymtab.IndirectSyms[first+i]; int64(n) < int64(len(m.Symtab.Syms)) {
					into[s.Addr+uint64(i)*each] = m.Symtab.Syms[n].Name
				}
			}
		}
	}
}

// in is the section address a is in, by name if name isn't "", and a's
// place in it.
func (f *File) in(a uint64, name string) (*section, uint64) {
	for i := range f.secs {
		s := &f.secs[i]
		if a >= s.addr && a-s.addr < uint64(len(s.data)) && (name == "" || s.name == name) {
			return s, a - s.addr
		}
	}
	return nil, 0
}

// bytes is the n bytes at address a, nil if they aren't all there.
func (f *File) bytes(a uint64, n int) []byte {
	s, i := f.in(a, "")
	if s == nil || uint64(len(s.data))-i < uint64(n) {
		return nil
	}
	return s.data[i:][:n]
}

func (f *File) u32(a uint64) uint32 {
	if b := f.bytes(a, 4); b != nil {
		return f.order.Uint32(b)
	}
	return 0
}

// ptr is the address kept at address a; 0 if it is none in the file, but
// one a library has. One kept as its distance from the file's start, as
// newer files do, is made an address.
func (f *File) ptr(a uint64) uint64 {
	b := f.bytes(a, 8)
	if b == nil {
		return 0
	}
	v := f.order.Uint64(b)
	if v>>63 == 1 { // to be filled in from a library
		return 0
	}
	v &= pointer
	if v != 0 && v < f.base {
		v += f.base
	}
	return v
}

func (f *File) cstring(a uint64) string {
	s, i := f.in(a, "")
	if s == nil {
		return ""
	}
	d := s.data[i:min(uint64(len(s.data)), i+maxString)]
	if n := bytes.IndexByte(d, 0); n > 0 && utf8.Valid(d[:n]) {
		return string(d[:n])
	}
	return ""
}

// constant is the string of the constant string object at address a, and
// whether there is one: one of ASCII.
func (f *File) constant(a uint64) (string, bool) {
	s, i := f.in(a, "__cfstring")
	if s == nil || i%32 != 0 {
		return "", false
	}
	const wide = 0x10 // in its flags: of 16-bit letters
	if f.u32(a+8)&wide != 0 {
		return "", false
	}
	return f.cstring(f.ptr(a + 16)), true
}

// maxBlocks limits the blocks listed.
const maxBlocks = 1 << 16

// Blocks is the functions whose address the app's code takes, each once,
// in the order it does: the blocks its methods pass on among them, which
// are in no class's list. They have no name, class or types.
func (f *File) Blocks() []*Method {
	var out []*Method
	for _, t := range f.secs {
		if t.name != "__text" {
			continue
		}
		seen := map[uint64]bool{}
		for _, m := range f.Methods {
			seen[m.At] = true
		}
		var page [32]uint64 // the page each register was last set to
		for i := 0; i+4 <= len(t.data) && len(out) < maxBlocks; i += 4 {
			w, pc := binary.LittleEndian.Uint32(t.data[i:]), t.addr+uint64(i)
			far := uint64(int64(w>>5&0x7ffff<<2|w>>29&3) << 43 >> 43)
			at := uint64(0)
			switch {
			case w&0x9f000000 == 0x90000000: // adrp
				page[w&31] = pc&^4095 + far<<12
			case w&0x9f000000 == 0x10000000: // adr
				at = pc + far
			case w&0xffc00000 == 0x91000000 && page[w>>5&31] != 0: // add, a number
				at = page[w>>5&31] + uint64(w>>10&4095)
			case w&0xfffffc1f == 0xd65f0000: // ret
				page = [32]uint64{}
			}
			if at%4 != 0 || at < t.addr || at-t.addr >= uint64(len(t.data)) || seen[at] {
				continue
			}
			seen[at] = true
			code := t.data[at-t.addr:]
			out = append(out, &Method{At: at, f: f, code: code[:min(len(code), maxCode)]})
		}
	}
	return out
}

// readClasses lists the methods of the app's classes.
func (f *File) readClasses() {
	for _, s := range f.secs {
		if s.name != "__objc_classlist" {
			continue
		}
		for i := 0; i+8 <= len(s.data); i += 8 {
			class := f.ptr(s.addr + uint64(i))
			f.readMethods(class, false)
			f.readMethods(f.ptr(class), true)
		}
	}
}

// readMethods lists the methods of the class at address at.
func (f *File) readMethods(at uint64, static bool) {
	ro := f.ptr(at+32) &^ 7
	if at == 0 || ro == 0 {
		return
	}
	name, list := f.cstring(f.ptr(ro+24)), f.ptr(ro+32)
	if name != "" && !static {
		if f.classes == nil {
			f.classes = map[string]uint64{}
		}
		f.classes[name] = ro
	}
	if name == "" || list == 0 {
		return
	}
	flags, n := f.u32(list), f.u32(list+4)
	const small = 1 << 31 // each entry three 32-bit distances
	size, least := uint64(flags&0xfffc), uint64(24)
	if flags&small != 0 {
		least = 12
	}
	if size < least {
		return
	}
	for i := uint64(0); i < uint64(n) && f.seen < maxMethods; i++ {
		f.seen++
		at := list + 8 + i*size
		if f.bytes(at, int(least)) == nil {
			return
		}
		m := &Method{Class: name, Static: static, f: f}
		if flags&small != 0 {
			rel := func(a uint64) uint64 { return a + uint64(int64(int32(f.u32(a)))) }
			m.Name, m.Types, m.At = f.cstring(f.ptr(rel(at))), f.cstring(rel(at+4)), rel(at+8)
		} else {
			m.Name, m.Types, m.At = f.cstring(f.ptr(at)), f.cstring(f.ptr(at+8)), f.ptr(at+16)
		}
		if s, i := f.in(m.At, "__text"); s != nil {
			m.code = s.data[i:min(uint64(len(s.data)), i+maxCode)]
			f.Methods = append(f.Methods, m)
		}
	}
}

// Shape is the types of the values m returns and takes, after its object
// and its own name, a letter each: "vq" returns nothing and takes a
// 64-bit whole number, "@" returns an object and takes nothing.
func (m *Method) Shape() string {
	var out strings.Builder
	n := 0
	for i := 0; i < len(m.Types); i++ {
		switch c := m.Types[i]; {
		case strings.IndexByte("-0123456789", c) >= 0:
			continue
		case strings.IndexByte("rnNoORV", c) >= 0: // how it is passed
			continue
		case strings.IndexByte("v@:#cCsSiIlLqQfdB*", c) < 0: // a pointer, a structure
			return "?"
		default:
			if n != 1 && n != 2 {
				out.WriteByte(c)
			}
			n++
			if rest := m.Types[i:]; strings.HasPrefix(rest, `@"`) || strings.HasPrefix(rest, "@?") {
				return "?"
			}
		}
	}
	return out.String()
}
