// Package clr reads what the story engine needs of a .NET assembly, a
// game's compiled scripts: its types with their base types, fields and
// attributes, which say how a game's objects are saved, and its methods'
// code, scanned for the strings and calls it holds. It runs nothing. A
// Domain holds a game's assemblies together and follows references from
// one to another.
package clr

import (
	"bytes"
	"encoding/binary"
	"errors"
	"sync"
	"unicode/utf16"
)

// ErrFormat is a file that isn't a .NET assembly, or is damaged, or one in
// a form this package doesn't read.
var ErrFormat = errors.New("not a .NET assembly, or a damaged one")

// ErrNotManaged is a Windows DLL that holds no .NET code, like a native
// plugin beside a game's scripts.
var ErrNotManaged = errors.New("a DLL with no .NET code")

const (
	// MaxAssembly is the most bytes an assembly may have.
	MaxAssembly = 64 << 20
	// MaxAssemblies is the most assemblies a Domain holds.
	MaxAssemblies = 64
	// MaxCode is the most bytes of code a method may have.
	MaxCode  = 1 << 20
	maxDepth = 32   // nesting of signatures, types and references
	maxName  = 1024 // bytes of a full type name, as .NET allows
)

type section struct{ va, vsize, raw, rawSize uint32 }

// Assembly is a .NET assembly.
type Assembly struct {
	// Name is the assembly's name, as other assemblies refer to it.
	Name string
	// Refs are the names of the assemblies it refers to.
	Refs []string
	// Types are its types, nested ones included, in the order they are
	// defined.
	Types []*Type

	b        []byte
	sections []section
	strs     []byte // the heaps
	us       []byte
	blob     []byte
	tabs     tables
	byName   map[string]*Type // "ns\x00Outer/Inner"
	fields   []*Field         // by row, from 0
	methods  []*Method
	typeRefs []*TypeName // by row; nil until made
	making   []bool
	forwards map[string]string // "ns\x00name": the assembly it is forwarded to
	members  map[uint32]*Member

	mu      sync.Mutex // over what follows, and members
	budget  int64      // bytes left to decode: strings, signatures and code
	strMemo map[uint32]string
	usMemo  map[uint32]string
	specs   map[uint32]*Sig
	code    map[uint32][]Instr // by RVA
}

// spend takes n bytes of decoding from the budget, a few times the
// file's size, so that damaged tables pointing again and again at one
// long string or signature don't make the work grow beyond it. A sound
// file decodes each thing once.
func (a *Assembly) spend(n int) bool {
	a.budget -= int64(n)
	return a.budget >= 0
}

// u16 and u32 read little-endian numbers from b; a read out of range
// gives 0.
func u16(b []byte, o uint64) uint32 {
	if o+2 > uint64(len(b)) {
		return 0
	}
	return uint32(binary.LittleEndian.Uint16(b[o:]))
}

func u32(b []byte, o uint64) uint32 {
	if o+4 > uint64(len(b)) {
		return 0
	}
	return binary.LittleEndian.Uint32(b[o:])
}

// Read reads the assembly in b, which it keeps.
func Read(b []byte) (*Assembly, error) {
	if len(b) > MaxAssembly || len(b) < 0x40 || b[0] != 'M' || b[1] != 'Z' {
		return nil, ErrFormat
	}
	a := &Assembly{b: b, budget: 8*int64(len(b)) + MaxCode, strMemo: map[uint32]string{}, usMemo: map[uint32]string{},
		specs: map[uint32]*Sig{}, code: map[uint32][]Instr{}, members: map[uint32]*Member{}}
	pe := uint64(u32(b, 0x3c))
	if u32(b, pe) != 0x4550 { // "PE\0\0"
		return nil, ErrFormat
	}
	nsec := u16(b, pe+6)
	optSize := uint64(u16(b, pe+20))
	opt := pe + 24
	var dirs uint64
	switch u16(b, opt) {
	case 0x10b: // PE32
		dirs = opt + 96
	case 0x20b: // PE32+
		dirs = opt + 112
	default:
		return nil, ErrFormat
	}
	ndirs := uint64(u32(b, dirs-4))
	sec := opt + optSize
	if sec+uint64(nsec)*40 > uint64(len(b)) || dirs > sec {
		return nil, ErrFormat
	}
	for i := range uint64(nsec) {
		o := sec + i*40
		a.sections = append(a.sections, section{u32(b, o+12), u32(b, o+8), u32(b, o+20), u32(b, o+16)})
	}
	if ndirs <= 14 || dirs+15*8 > sec {
		return nil, ErrNotManaged
	}
	cliRVA, cliSize := u32(b, dirs+14*8), u32(b, dirs+14*8+4)
	if cliRVA == 0 || cliSize == 0 {
		return nil, ErrNotManaged
	}
	cli := a.at(cliRVA, 72)
	if cli == nil {
		return nil, ErrFormat
	}
	md := a.at(u32(cli, 8), u32(cli, 12))
	if md == nil {
		return nil, ErrFormat
	}
	if err := a.streams(md); err != nil {
		return nil, err
	}
	if err := a.build(); err != nil {
		return nil, err
	}
	return a, nil
}

// at is n bytes at rva, or nil if they are not all in one section's data.
func (a *Assembly) at(rva, n uint32) []byte {
	for _, s := range a.sections {
		if rva < s.va || uint64(rva)-uint64(s.va)+uint64(n) > uint64(s.rawSize) {
			continue
		}
		o := uint64(s.raw) + uint64(rva-s.va)
		if o+uint64(n) > uint64(len(a.b)) {
			return nil
		}
		return a.b[o : o+uint64(n)]
	}
	return nil
}

// rest is the bytes from rva to the end of its section's data.
func (a *Assembly) rest(rva uint32) []byte {
	for _, s := range a.sections {
		if rva < s.va || uint64(rva-s.va) >= uint64(s.rawSize) {
			continue
		}
		o := uint64(s.raw) + uint64(rva-s.va)
		end := min(uint64(s.raw)+uint64(s.rawSize), uint64(len(a.b)))
		if o >= end {
			return nil
		}
		return a.b[o:end]
	}
	return nil
}

// streams finds the metadata's heaps and tables.
func (a *Assembly) streams(md []byte) error {
	if u32(md, 0) != 0x424a5342 { // "BSJB"
		return ErrFormat
	}
	vlen := uint64(u32(md, 12))
	o := 16 + (vlen+3)&^3
	n := u16(md, o+2)
	o += 4
	var tabs []byte
	for range n {
		off, size := uint64(u32(md, o)), uint64(u32(md, o+4))
		o += 8
		end := o
		for end < uint64(len(md)) && md[end] != 0 && end-o < 32 {
			end++
		}
		if end >= uint64(len(md)) || md[end] != 0 {
			return ErrFormat
		}
		name := string(md[o:end])
		o = (end + 4) &^ 3
		if off+size > uint64(len(md)) {
			return ErrFormat
		}
		s := md[off : off+size]
		switch name {
		case "#~", "#-":
			tabs = s
		case "#Strings":
			a.strs = s
		case "#US":
			a.us = s
		case "#Blob":
			a.blob = s
		}
	}
	if tabs == nil {
		return ErrFormat
	}
	return a.tabs.read(tabs)
}

// str is the #Strings heap's string at i; "" once the budget is spent.
func (a *Assembly) str(i uint32) string {
	if uint64(i) >= uint64(len(a.strs)) {
		return ""
	}
	if s, ok := a.strMemo[i]; ok {
		return s
	}
	s := a.strs[i:]
	j := bytes.IndexByte(s, 0)
	if j < 0 {
		j = len(s)
	}
	if !a.spend(j) {
		return ""
	}
	a.strMemo[i] = string(s[:j])
	return a.strMemo[i]
}

// uncompress reads an ECMA-335 compressed unsigned number at b[*p].
func uncompress(b []byte, p *int) (uint32, bool) {
	if *p >= len(b) {
		return 0, false
	}
	x := b[*p]
	switch {
	case x&0x80 == 0:
		*p++
		return uint32(x), true
	case x&0xc0 == 0x80:
		if *p+2 > len(b) {
			return 0, false
		}
		v := uint32(x&0x3f)<<8 | uint32(b[*p+1])
		*p += 2
		return v, true
	case x&0xe0 == 0xc0:
		if *p+4 > len(b) {
			return 0, false
		}
		v := uint32(x&0x1f)<<24 | uint32(b[*p+1])<<16 | uint32(b[*p+2])<<8 | uint32(b[*p+3])
		*p += 4
		return v, true
	}
	return 0, false
}

// heapBlob is the blob at i of heap h, after its length.
func heapBlob(h []byte, i uint32) ([]byte, bool) {
	p := int(i)
	if uint64(i) >= uint64(len(h)) {
		return nil, false
	}
	n, ok := uncompress(h, &p)
	if !ok || uint64(n) > uint64(len(h)-p) {
		return nil, false
	}
	return h[p : p+int(n)], true
}

// UserString is the string a token loads, as ldstr's operand.
func (a *Assembly) UserString(tok uint32) (string, bool) {
	if tok>>24 != 0x70 {
		return "", false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if s, ok := a.usMemo[tok]; ok {
		return s, true
	}
	b, ok := heapBlob(a.us, tok&0xffffff)
	if !ok || !a.spend(len(b)) {
		return "", false
	}
	u := make([]uint16, len(b)/2)
	for i := range u {
		u[i] = binary.LittleEndian.Uint16(b[2*i:])
	}
	s := string(utf16.Decode(u))
	a.usMemo[tok] = s
	return s, true
}
