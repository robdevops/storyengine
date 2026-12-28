package il2cpp

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"iter"
	"slices"
	"sort"
)

// ErrVersion is a metadata file of a version this package doesn't read.
var ErrVersion = errors.New("an IL2CPP metadata version this reader doesn't know")

// metadataMagic opens every global-metadata.dat.
const metadataMagic = 0xFAB11BAF

const (
	maxMembers    = 1 << 23 // fields, and methods, in a metadata file
	maxAttributes = 1 << 16 // attributes on one field or type
	maxString     = 1024    // bytes of a name, without its NUL
)

// The header's sections this reader uses, by index. They are the same in
// every version it reads.
const (
	secLiterals      = 0 // the code's strings: each its length and place in secLiteralData
	secLiteralData   = 1
	secStrings       = 2
	secMethods       = 5
	secFields        = 11
	secGenericParams = 12
	secTypeDefs      = 19
	secImages        = 20
	secAssemblies    = 21
	secAttrData      = 24
	secAttrRanges    = 25
	secExported      = 30

	// version 24 keeps attributes as types, not as calls of constructors
	secAttrInfo24  = 26 // a member's token, and the start and count of its entries in secAttrTypes24
	secAttrTypes24 = 27 // indices into the binary's types
	secExported24  = 31
)

// layout is what differs between metadata versions: how many sections the
// header lists and the size of each table's records. A table not listed
// isn't read, and its size isn't checked.
type layout struct {
	sections int
	record   map[int]int // section index: record size in bytes
}

// layouts are the versions this reader knows. v29 and v31 differ only in
// the method record, which v31 lengthens by returnParameterToken; the
// field this reader takes from it, declaringType, stays at +4. v24 is that
// of Unity 2019 and 2020: earlier builds call theirs 24 too, but have other
// sections, and are ErrFormat.
var layouts = map[int]layout{
	24: {32, map[int]int{
		secMethods: 32, secFields: 12, secGenericParams: 16, secTypeDefs: 92,
		secImages: 40, secAttrInfo24: 12, secAttrTypes24: 4, secExported24: 4,
	}},
	29: {31, map[int]int{
		secMethods: 32, secFields: 12, secGenericParams: 16, secTypeDefs: 88,
		secImages: 40, secAssemblies: 64, secAttrRanges: 8, secExported: 4,
	}},
	31: {31, map[int]int{
		secMethods: 36, secFields: 12, secGenericParams: 16, secTypeDefs: 88,
		secImages: 40, secAssemblies: 64, secAttrRanges: 8, secExported: 4,
	}},
}

type section struct{ off, size, n int } // n: records, for a table

// Metadata is an IL2CPP build's global-metadata.dat: the names, types,
// fields and attributes of its compiled scripts. It reads its tables in
// place and is safe to share once read.
type Metadata struct {
	// Version is the file's metadata version, 24, 29 or 31.
	Version int

	b   []byte
	sec []section
	rec map[int]int
}

// TypeDef is a type the build defines (Il2CppTypeDefinition).
type TypeDef struct {
	Name, Namespace int32 // string indices
	// ByVal, Declaring and Parent are indices into the binary's types,
	// -1 for none. Declaring is the outer type of a nested one.
	ByVal, Declaring, Parent int32
	// Element is an enum's underlying type, a type index.
	Element          int32
	GenericContainer int32
	Flags            uint32 // TypeAttributes
	FieldStart       int32
	FieldCount       uint16
	Bits             uint32 // bit 0 valuetype, bit 1 enum
	Token            uint32
}

// FieldDef is a field of a type (Il2CppFieldDefinition). Its
// FieldAttributes are in the binary's type it names, not here.
type FieldDef struct {
	Name, Type int32 // a string index and a type index
	Token      uint32
}

// ImageDef is one assembly's image (Il2CppImageDefinition): its name, its
// typedefs, the types it forwards to other images and its attribute
// ranges.
type ImageDef struct {
	Name                     int32 // a string index
	TypeStart, TypeCount     int32
	ExportStart, ExportCount int32
	AttrStart, AttrCount     int32
}

// ReadMetadata reads a global-metadata.dat. It keeps b, which must not be
// changed afterwards. The header is checked hard: a file of another
// layout fails with ErrFormat rather than read wrong. A version other
// than 24, 29 or 31 is ErrVersion.
func ReadMetadata(b []byte) (*Metadata, error) {
	if len(b) > MaxMetadata {
		return nil, fmt.Errorf("metadata of %d bytes: %w", len(b), ErrFormat)
	}
	if len(b) < 8 {
		return nil, fmt.Errorf("metadata too short: %w", ErrFormat)
	}
	if binary.LittleEndian.Uint32(b) != metadataMagic {
		return nil, fmt.Errorf("no metadata magic: %w", ErrFormat)
	}
	v := int(int32(binary.LittleEndian.Uint32(b[4:])))
	lay, ok := layouts[v]
	if !ok {
		return nil, fmt.Errorf("metadata version %d: %w", v, ErrVersion)
	}
	head := 8 + 8*lay.sections
	if len(b) < head {
		return nil, fmt.Errorf("metadata header cut short: %w", ErrFormat)
	}
	m := &Metadata{Version: v, b: b, sec: make([]section, lay.sections), rec: lay.record}
	for i := range m.sec {
		off := int64(int32(binary.LittleEndian.Uint32(b[8+8*i:])))
		size := int64(int32(binary.LittleEndian.Uint32(b[12+8*i:])))
		if i == 0 && off != int64(head) {
			return nil, fmt.Errorf("metadata's first section at %d, not %d: %w", off, head, ErrFormat)
		}
		if off < int64(head) && size > 0 || off < 0 || size < 0 || off+size > int64(len(b)) {
			return nil, fmt.Errorf("metadata section %d (%d+%d) outside the file: %w", i, off, size, ErrFormat)
		}
		s := section{off: int(off), size: int(size)}
		if r := lay.record[i]; r > 0 {
			if s.size%r != 0 {
				return nil, fmt.Errorf("metadata section %d of %d bytes, not records of %d: %w", i, s.size, r, ErrFormat)
			}
			s.n = s.size / r
		}
		m.sec[i] = s
	}
	if n := m.sec[secTypeDefs].n; n > maxTypeDefs {
		return nil, fmt.Errorf("metadata with %d typedefs: %w", n, ErrFormat)
	}
	if n := m.sec[secFields].n; n > maxMembers {
		return nil, fmt.Errorf("metadata with %d fields: %w", n, ErrFormat)
	}
	if n := m.sec[secMethods].n; n > maxMembers {
		return nil, fmt.Errorf("metadata with %d methods: %w", n, ErrFormat)
	}
	return m, nil
}

// record is the i'th record of a table, or nil if there is none.
func (m *Metadata) record(sec, i int) []byte {
	s := m.sec[sec]
	if i < 0 || i >= s.n {
		return nil
	}
	r := m.rec[sec]
	return m.b[s.off+i*r : s.off+(i+1)*r]
}

func i32(b []byte, at int) int32  { return int32(binary.LittleEndian.Uint32(b[at:])) }
func u32(b []byte, at int) uint32 { return binary.LittleEndian.Uint32(b[at:]) }
func u16(b []byte, at int) uint16 { return binary.LittleEndian.Uint16(b[at:]) }

// Literals are the strings written in the build's code.
func (m *Metadata) Literals() iter.Seq[string] {
	return func(yield func(string) bool) {
		at, data := m.sec[secLiterals], m.sec[secLiteralData]
		text := m.b[data.off : data.off+data.size]
		for r := m.b[at.off : at.off+at.size]; len(r) >= 8; r = r[8:] {
			n, off := int64(u32(r, 0)), int64(i32(r, 4))
			if off < 0 || off+n > int64(len(text)) {
				continue
			}
			if !yield(string(text[off : off+n])) {
				return
			}
		}
	}
}

// TypeDefs is the number of typedefs.
func (m *Metadata) TypeDefs() int { return m.sec[secTypeDefs].n }

// Fields is the number of fields.
func (m *Metadata) Fields() int { return m.sec[secFields].n }

// Methods is the number of methods.
func (m *Metadata) Methods() int { return m.sec[secMethods].n }

// Images is the number of images.
func (m *Metadata) Images() int { return m.sec[secImages].n }

// ExportedTypes is the number of exported (forwarded) type entries.
func (m *Metadata) ExportedTypes() int { return m.sec[m.exported()].n }

// exported is the section of the exported types.
func (m *Metadata) exported() int {
	if m.Version == 24 {
		return secExported24
	}
	return secExported
}

// TypeDef is the i'th typedef, false if there is none.
func (m *Metadata) TypeDef(i int) (TypeDef, bool) {
	r := m.record(secTypeDefs, i)
	if r == nil {
		return TypeDef{}, false
	}
	// 7 int32 indices, the flags, 8 int32 starts, then 8 uint16 counts of
	// which field_count is the third, then the bitfield and the token.
	// Version 24 has an index more, the type's by reference, after ByVal.
	if m.Version == 24 {
		r = append(slices.Clone(r[:12]), r[16:]...)
	}
	return TypeDef{
		Name:             i32(r, 0),
		Namespace:        i32(r, 4),
		ByVal:            i32(r, 8),
		Declaring:        i32(r, 12),
		Parent:           i32(r, 16),
		Element:          i32(r, 20),
		GenericContainer: i32(r, 24),
		Flags:            u32(r, 28),
		FieldStart:       i32(r, 32),
		FieldCount:       u16(r, 68),
		Bits:             u32(r, 80),
		Token:            u32(r, 84),
	}, true
}

// Field is the i'th field, false if there is none.
func (m *Metadata) Field(i int) (FieldDef, bool) {
	r := m.record(secFields, i)
	if r == nil {
		return FieldDef{}, false
	}
	return FieldDef{Name: i32(r, 0), Type: i32(r, 4), Token: u32(r, 8)}, true
}

// Image is the i'th image, false if there is none.
func (m *Metadata) Image(i int) (ImageDef, bool) {
	r := m.record(secImages, i)
	if r == nil {
		return ImageDef{}, false
	}
	// nameIndex, assemblyIndex, typeStart, typeCount, exportedTypeStart,
	// exportedTypeCount, entryPointIndex, token, customAttributeStart,
	// customAttributeCount.
	return ImageDef{
		Name:        i32(r, 0),
		TypeStart:   i32(r, 8),
		TypeCount:   i32(r, 12),
		ExportStart: i32(r, 16),
		ExportCount: i32(r, 20),
		AttrStart:   i32(r, 32),
		AttrCount:   i32(r, 36),
	}, true
}

// String is the NUL-terminated name at index i of the string table, or ""
// if i is outside it, or the name runs past the table or past maxString
// bytes.
func (m *Metadata) String(i int32) string {
	s := m.sec[secStrings]
	if i < 0 || int(i) >= s.size {
		return ""
	}
	b := m.b[s.off+int(i) : s.off+s.size]
	if len(b) > maxString+1 {
		b = b[:maxString+1]
	}
	n := bytes.IndexByte(b, 0)
	if n < 0 {
		return ""
	}
	return string(b[:n])
}

// GenericParamNum is the position of generic parameter i among its
// owner's (Il2CppGenericParameter.num), false if there is none.
func (m *Metadata) GenericParamNum(i int32) (int, bool) {
	r := m.record(secGenericParams, int(i))
	if r == nil {
		return 0, false
	}
	// ownerIndex, nameIndex, constraintsStart and constraintsCount (int16
	// each), num, flags.
	return int(u16(r, 12)), true
}

// MethodOwner is the typedef that declares method i, false if there is
// no such method.
func (m *Metadata) MethodOwner(i uint32) (int32, bool) {
	if uint64(i) > uint64(maxMembers) {
		return 0, false
	}
	r := m.record(secMethods, int(i))
	if r == nil {
		return 0, false
	}
	return i32(r, 4), true
}

// Exported is entry i of the exported types, a typedef index; false if
// there is none.
func (m *Metadata) Exported(i int32) (int32, bool) {
	r := m.record(m.exported(), int(i))
	if r == nil {
		return 0, false
	}
	return i32(r, 0), true
}

// Attributes are the method indices of the constructors of the attributes
// on the member or type with the given token in an image; the attribute's
// type is the constructor's MethodOwner. It is nil if the token has no
// range, or if the image's ranges or the attribute data are damaged, and
// empty if its range lists no attributes.
//
// An image's ranges are sorted by token. A range's data runs from its
// start up to where the following range starts, or, for the final range,
// up to the data section's close: a compressed count, then that many uint32
// constructor indices, then the arguments, which aren't read.
func (m *Metadata) Attributes(image int, token uint32) []uint32 {
	im, ok := m.Image(image)
	if !ok || m.Version == 24 {
		return nil
	}
	ranges := m.sec[secAttrRanges]
	start, count := int64(im.AttrStart), int64(im.AttrCount)
	if start < 0 || count <= 0 || start+count > int64(ranges.n) {
		return nil
	}
	tok := func(k int) uint32 { return u32(m.record(secAttrRanges, k), 0) }
	lo, hi := int(start), int(start+count)
	k := lo + sort.Search(hi-lo, func(j int) bool { return tok(lo+j) >= token })
	if k >= hi || tok(k) != token {
		return nil
	}
	data := m.sec[secAttrData]
	from := int64(u32(m.record(secAttrRanges, k), 4))
	to := int64(data.size)
	if k+1 < ranges.n {
		to = int64(u32(m.record(secAttrRanges, k+1), 4))
	}
	if from > to || to > int64(data.size) {
		return nil
	}
	blob := m.b[data.off+int(from) : data.off+int(to)]
	n, used, ok := compressedUint(blob)
	if !ok || n > maxAttributes || int64(n)*4 > int64(len(blob)-used) {
		return nil
	}
	out := make([]uint32, n)
	for j := range out {
		out[j] = u32(blob, used+4*j)
	}
	return out
}

// AttributeTypes are the types, as indices into the binary's, of the
// attributes on the member or type with the given token in an image, in
// metadata of version 24, which has no Attributes; nil as those are.
func (m *Metadata) AttributeTypes(image int, token uint32) []int32 {
	im, ok := m.Image(image)
	if !ok || m.Version != 24 {
		return nil
	}
	start, count := int64(im.AttrStart), int64(im.AttrCount)
	if start < 0 || count <= 0 || start+count > int64(m.sec[secAttrInfo24].n) {
		return nil
	}
	info := func(j int) []byte { return m.record(secAttrInfo24, int(start)+j) }
	k := sort.Search(int(count), func(j int) bool { return u32(info(j), 0) >= token })
	if k >= int(count) || u32(info(k), 0) != token {
		return nil
	}
	first, n := int64(i32(info(k), 4)), int64(i32(info(k), 8))
	if first < 0 || n < 0 || n > maxAttributes || first+n > int64(m.sec[secAttrTypes24].n) {
		return nil
	}
	out := make([]int32, n)
	for j := range out {
		out[j] = i32(m.record(secAttrTypes24, int(first)+j), 0)
	}
	return out
}

// compressedUint reads il2cpp's compressed uint32: one byte below 0x80,
// two bytes from 0x80 and four from 0xC0, big-endian, with the marker bits
// masked; 0xF0 and then four little-endian bytes; 0xFE and 0xFF for the
// two largest values. It gives the value, the bytes used and whether the
// form was valid.
func compressedUint(b []byte) (v uint32, n int, ok bool) {
	if len(b) == 0 {
		return 0, 0, false
	}
	c := b[0]
	switch {
	case c&0x80 == 0:
		return uint32(c), 1, true
	case c&0xC0 == 0x80:
		if len(b) < 2 {
			return 0, 0, false
		}
		return uint32(c&^0x80)<<8 | uint32(b[1]), 2, true
	case c&0xE0 == 0xC0:
		if len(b) < 4 {
			return 0, 0, false
		}
		return uint32(c&^0xC0)<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3]), 4, true
	case c == 0xF0:
		if len(b) < 5 {
			return 0, 0, false
		}
		return binary.LittleEndian.Uint32(b[1:]), 5, true
	case c == 0xFE:
		return 1<<32 - 2, 1, true
	case c == 0xFF:
		return 1<<32 - 1, 1, true
	}
	return 0, 0, false
}
