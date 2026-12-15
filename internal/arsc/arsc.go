// Package arsc reads what the story engine needs of an Android app's
// compiled resource table, resources.arsc: the file a resource id names,
// as a picture's id in the app's code names the picture, and the text a
// string's id names, in each language.
package arsc

import (
	"encoding/binary"
	"errors"
	"unicode/utf16"
)

// ErrFormat is a file that isn't a resource table, or is damaged.
var ErrFormat = errors.New("not a resource table, or a damaged one")

// Chunk types.
const (
	tableType   = 0x0002
	stringPool  = 0x0001
	packageType = 0x0200
	typeType    = 0x0201
)

// Table is a resource table: for each resource id whose value is a file,
// the files it may be, one for each configuration.
type Table struct {
	files map[uint32][]entry
	types map[uint32]string // each type's name, "drawable", by its package and type id: 0xPPTT0000
}

// entry is one configuration's file for a resource.
type entry struct {
	path    string
	density int    // dots per inch the configuration is for: 0 for any
	plain   bool   // its configuration has no qualifier but density, and perhaps a version
	lang    string // its configuration's language, "" for none
	worded  bool   // its configuration has no qualifier but its language, region, density and version
}

// u16 and u32 read b at o, 0 past its end.
func u16(b []byte, o int) int {
	if o < 0 || o+2 > len(b) {
		return 0
	}
	return int(binary.LittleEndian.Uint16(b[o:]))
}

func u32(b []byte, o int) int {
	if o < 0 || o+4 > len(b) {
		return 0
	}
	return int(binary.LittleEndian.Uint32(b[o:]))
}

// pool is a string pool chunk's strings.
func pool(b []byte) []string {
	n, flags, start := u32(b, 8), u32(b, 16), u32(b, 20)
	if n > len(b)/4 || start > len(b) {
		return nil
	}
	utf8 := flags&0x100 != 0
	out := make([]string, n)
	for i := range n {
		o := start + u32(b, 28+4*i)
		if o < 0 || o >= len(b) {
			continue
		}
		if utf8 {
			length := func() int { // a length of one or two bytes
				if o >= len(b) {
					return 0
				}
				l := int(b[o])
				if o++; l&0x80 != 0 && o < len(b) {
					l = (l&0x7f)<<8 | int(b[o])
					o++
				}
				return l
			}
			length() // in characters
			l := length()
			if o+l <= len(b) {
				out[i] = string(b[o : o+l])
			}
			continue
		}
		l := u16(b, o)
		if o += 2; l&0x8000 != 0 {
			l = (l&0x7fff)<<16 | u16(b, o)
			o += 2
		}
		if o+2*l > len(b) {
			continue
		}
		u := make([]uint16, l)
		for k := range u {
			u[k] = uint16(u16(b, o+2*k))
		}
		out[i] = string(utf16.Decode(u))
	}
	return out
}

// Read reads the resource table b.
func Read(b []byte) (*Table, error) {
	if u16(b, 0) != tableType || u16(b, 2) < 12 || u32(b, 4) > len(b) {
		return nil, ErrFormat
	}
	t := &Table{files: map[uint32][]entry{}, types: map[uint32]string{}}
	var values []string
	for o := u16(b, 2); o+8 <= len(b); {
		size := u32(b, o+4)
		if size < 8 || o+size > len(b) {
			return nil, ErrFormat
		}
		c := b[o : o+size]
		switch u16(c, 0) {
		case stringPool:
			values = pool(c)
		case packageType:
			t.pkg(c, values)
		}
		o += size
	}
	return t, nil
}

// pkg reads a package chunk c, its values' strings values.
func (t *Table) pkg(c []byte, values []string) {
	id := uint32(u32(c, 8)) & 0xff
	var typeNames []string
	if o := u32(c, 0x10c); o > 0 && o < len(c) && u16(c, o) == stringPool {
		typeNames = pool(c[o:min(o+u32(c, o+4), len(c))])
	}
	for o := u16(c, 2); o+8 <= len(c); {
		size := u32(c, o+4)
		if size < 8 || o+size > len(c) {
			return
		}
		if u16(c, o) == typeType {
			t.typeChunk(id, c[o:o+size], values, typeNames)
		}
		o += size
	}
}

// typeChunk reads one configuration's entries of a type, chunk c, of
// package id.
func (t *Table) typeChunk(id uint32, c []byte, values, typeNames []string) {
	hdr := u16(c, 2)
	if hdr < 24 || hdr > len(c) {
		return
	}
	tid, flags, n, start := uint32(c[8]), c[9], u32(c, 12), u32(c, 16)
	if n > len(c) || start > len(c) {
		return
	}
	if int(tid)-1 < len(typeNames) && tid > 0 {
		t.types[id<<24|tid<<16] = typeNames[tid-1]
	}
	cfg := c[20:hdr] // the configuration, its size first
	density := u16(cfg, 14)
	plain := true
	for k := 4; k < len(cfg); k++ { // any qualifier but density (14, 15) and version (24 to 27)
		if (k < 14 || k > 15) && (k < 24 || k > 27) && cfg[k] != 0 {
			plain = false
		}
	}
	lang, worded := "", true
	if len(cfg) >= 12 && cfg[8] >= 'a' && cfg[8] <= 'z' && cfg[9] >= 'a' && cfg[9] <= 'z' {
		lang = string(cfg[8:10])
	}
	for k := 4; k < len(cfg); k++ { // any qualifier but language and region (8 to 11), density and version
		if (k < 8 || k > 11) && (k < 14 || k > 15) && (k < 24 || k > 27) && cfg[k] != 0 {
			worded = false
		}
	}
	sparse := flags&0x01 != 0
	for i := range n {
		var e, off int
		switch {
		case sparse: // pairs of an entry's index and offset/4
			e, off = u16(c, hdr+4*i), u16(c, hdr+4*i+2)*4
		case flags&0x02 != 0: // 16-bit offsets/4
			e, off = i, u16(c, hdr+2*i)
			if off == 0xffff {
				continue
			}
			off *= 4
		default:
			e, off = i, u32(c, hdr+4*i)
			if off == 0xffffffff {
				continue
			}
		}
		at := start + off
		if at+16 > len(c) || u16(c, at+2)&0x0001 != 0 { // a complex entry: no file
			continue
		}
		v := at + u16(c, at)
		if v+8 > len(c) || c[v+3] != 0x03 { // a value that isn't a string
			continue
		}
		s := u32(c, v+4)
		if s >= len(values) {
			continue
		}
		rid := id<<24 | tid<<16 | uint32(e)
		t.files[rid] = append(t.files[rid], entry{path: values[s], density: density, plain: plain, lang: lang, worded: worded})
	}
}

// Type is the name of resource id's type, "drawable" for a picture; ""
// if the table has none.
func (t *Table) Type(id uint32) string { return t.types[id&0xffff0000] }

// File is the file resource id is for a phone, as the app would show it:
// of its configurations with no qualifier but density, the densest up to
// maxDensity, else the least dense; else its first. False if it is no
// file.
func (t *Table) File(id uint32) (string, bool) {
	es := t.files[id]
	if len(es) == 0 {
		return "", false
	}
	best := -1
	rank := func(e entry) int { // higher is better
		d := e.density
		switch {
		case d == 0 || d == 0xfffe: // any density, or none
			d = 160
		case d == 0xffff:
			d = 1
		}
		if d > maxDensity {
			return -d
		}
		return d
	}
	for i, e := range es {
		if e.plain && (best < 0 || rank(e) > rank(es[best])) {
			best = i
		}
	}
	if best < 0 {
		best = 0
	}
	return es[best].path, true
}

// maxDensity is the densest a phone's screen is taken to be: xxhdpi.
const maxDensity = 480

// String is resource id's text in language lang, a two-letter code, if
// the table has one for it, else its text with no language; false if it
// has neither.
func (t *Table) String(id uint32, lang string) (string, bool) {
	var def string
	found := false
	for _, e := range t.files[id] {
		switch {
		case !e.worded:
		case e.lang == lang && lang != "":
			return e.path, true
		case e.lang == "" && !found:
			def, found = e.path, true
		}
	}
	return def, found
}
