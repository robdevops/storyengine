// Package il2cpptest writes small IL2CPP builds for tests: a
// global-metadata.dat and a libil2cpp.so that match, as package il2cpp
// reads them.
package il2cpptest

import (
	"encoding/binary"
	"slices"
)

// The header's sections a Meta fills, by index.
const (
	SecStrings       = 2
	SecMethods       = 5
	SecFields        = 11
	SecGenericParams = 12
	SecTypeDefs      = 19
	SecImages        = 20
	SecAssemblies    = 21
	SecAttrData      = 24
	SecAttrRanges    = 25
	SecExported      = 30
	// version 24's own
	SecAttrInfo24  = 26
	SecAttrTypes24 = 27
	SecExported24  = 31
	// Sections is how many (offset, size) pairs the header holds.
	Sections = 31
	// HeaderSize is the header's size in bytes, where the first section
	// starts.
	HeaderSize = 8 + 8*Sections
)

// TypeDef is an Il2CppTypeDefinition. Indices of none are -1.
type TypeDef struct {
	Name, Namespace          int32
	ByVal, Declaring, Parent int32
	Element                  int32
	GenericContainer         int32
	Flags                    uint32
	FieldStart, MethodStart  int32
	FieldCount, MethodCount  uint16
	Bits                     uint32
	Token                    uint32
}

// Field is an Il2CppFieldDefinition.
type Field struct {
	Name, Type int32
	Token      uint32
}

// Method is an Il2CppMethodDefinition; only its name and owner are set.
type Method struct {
	Name  int32
	Owner int32 // declaringType, a typedef index
	Token uint32
}

// GenericParam is an Il2CppGenericParameter.
type GenericParam struct {
	Owner, Name int32
	Num         uint16
}

// Image is an Il2CppImageDefinition.
type Image struct {
	Name                     int32
	TypeStart, TypeCount     int32
	ExportStart, ExportCount int32
	AttrStart, AttrCount     int32
}

// Range is an Il2CppCustomAttributeDataRange: a token and where its
// attribute data starts.
type Range struct {
	Token, Start uint32
}

// Info24 is version 24's Il2CppCustomAttributeTypeRange: a token, and
// where its attributes' types start in AttrTypes and how many they are.
type Info24 struct {
	Token        uint32
	Start, Count int32
}

// Meta is a global-metadata.dat being written. Its tables are written as
// given; Str, Attr and Blob help fill them.
type Meta struct {
	Version int // 24, 29 or 31; 0 is 29

	Strings       []byte
	TypeDefs      []TypeDef
	Fields        []Field
	Methods       []Method
	GenericParams []GenericParam
	Images        []Image
	Assemblies    int // empty records
	AttrData      []byte
	Ranges        []Range
	Exported      []int32
	Infos         []Info24 // version 24's, in place of Ranges
	AttrTypes     []int32

	// Raw gives the bytes of a section the tables above don't fill.
	Raw map[int][]byte
	// Pad puts that many zero bytes before a section.
	Pad map[int]int

	strs map[string]int32
}

// Str adds a name to the string table, once, and gives its index.
func (m *Meta) Str(s string) int32 {
	if i, ok := m.strs[s]; ok {
		return i
	}
	if m.strs == nil {
		m.strs = map[string]int32{}
	}
	i := int32(len(m.Strings))
	m.Strings = append(append(m.Strings, s...), 0)
	m.strs[s] = i
	return i
}

// Attr adds the attributes of a token: a range, and data holding the
// count and the constructors' method indices. It gives the range's index.
// Ranges must be added in each image's token order.
func (m *Meta) Attr(token uint32, ctors ...uint32) int32 {
	b := CompressedUint(uint32(len(ctors)))
	for _, c := range ctors {
		b = binary.LittleEndian.AppendUint32(b, c)
	}
	return m.Blob(token, b)
}

// Blob adds a range whose data is b as given.
func (m *Meta) Blob(token uint32, b []byte) int32 {
	m.Ranges = append(m.Ranges, Range{token, uint32(len(m.AttrData))})
	m.AttrData = append(m.AttrData, b...)
	return int32(len(m.Ranges) - 1)
}

// Attr24 adds the attributes of a token as version 24 has them: their
// types, as indices into the binary's. Like Attr's, in token order.
func (m *Meta) Attr24(token uint32, types ...int32) {
	m.Infos = append(m.Infos, Info24{token, int32(len(m.AttrTypes)), int32(len(types))})
	m.AttrTypes = append(m.AttrTypes, types...)
}

// SectionsOf is how many sections the header of a version holds, and
// HeaderSizeOf that header's size.
func SectionsOf(version int) int {
	if version == 24 {
		return 32
	}
	return Sections
}

func HeaderSizeOf(version int) int { return 8 + 8*SectionsOf(version) }

// CompressedUint is il2cpp's compressed form of v, in the shortest of the
// 1-, 2- and 4-byte forms; values from 1<<29 take 0xF0 and four bytes.
func CompressedUint(v uint32) []byte {
	switch {
	case v < 0x80:
		return []byte{byte(v)}
	case v < 0x4000:
		return []byte{0x80 | byte(v>>8), byte(v)}
	case v < 0x20000000:
		return []byte{0xC0 | byte(v>>24), byte(v >> 16), byte(v >> 8), byte(v)}
	}
	return binary.LittleEndian.AppendUint32([]byte{0xF0}, v)
}

// MethodSize is the size of a method record in a metadata version.
func MethodSize(version int) int {
	if version == 31 {
		return 36
	}
	return 32
}

// Bytes writes the file: the header, then every section in index order.
func (m *Meta) Bytes() []byte {
	v := m.Version
	if v == 0 {
		v = 29
	}
	sec := make([][]byte, SectionsOf(v))
	le := binary.LittleEndian
	sec[SecStrings] = m.Strings
	for _, t := range m.TypeDefs {
		r := make([]byte, 88)
		for i, x := range []int32{t.Name, t.Namespace, t.ByVal, t.Declaring, t.Parent, t.Element, t.GenericContainer} {
			le.PutUint32(r[4*i:], uint32(x))
		}
		le.PutUint32(r[28:], t.Flags)
		le.PutUint32(r[32:], uint32(t.FieldStart))
		le.PutUint32(r[36:], uint32(t.MethodStart))
		le.PutUint16(r[64:], t.MethodCount)
		le.PutUint16(r[68:], t.FieldCount)
		le.PutUint32(r[80:], t.Bits)
		le.PutUint32(r[84:], t.Token)
		if v == 24 { // the type by reference, which comes next in the types table
			r = slices.Insert(r, 12, le.AppendUint32(nil, uint32(t.ByVal+1))...)
		}
		sec[SecTypeDefs] = append(sec[SecTypeDefs], r...)
	}
	for _, f := range m.Fields {
		sec[SecFields] = le.AppendUint32(sec[SecFields], uint32(f.Name))
		sec[SecFields] = le.AppendUint32(sec[SecFields], uint32(f.Type))
		sec[SecFields] = le.AppendUint32(sec[SecFields], f.Token)
	}
	for _, f := range m.Methods {
		r := make([]byte, MethodSize(v))
		le.PutUint32(r[0:], uint32(f.Name))
		le.PutUint32(r[4:], uint32(f.Owner))
		tok := 20 // after returnType, parameterStart, genericContainerIndex
		if v == 31 {
			tok = 24 // returnParameterToken comes before parameterStart
		}
		le.PutUint32(r[tok:], f.Token)
		sec[SecMethods] = append(sec[SecMethods], r...)
	}
	for _, g := range m.GenericParams {
		r := make([]byte, 16)
		le.PutUint32(r[0:], uint32(g.Owner))
		le.PutUint32(r[4:], uint32(g.Name))
		le.PutUint16(r[12:], g.Num)
		sec[SecGenericParams] = append(sec[SecGenericParams], r...)
	}
	for _, im := range m.Images {
		r := make([]byte, 40)
		for i, x := range []int32{im.Name, 0, im.TypeStart, im.TypeCount, im.ExportStart, im.ExportCount, -1, 1, im.AttrStart, im.AttrCount} {
			le.PutUint32(r[4*i:], uint32(x))
		}
		sec[SecImages] = append(sec[SecImages], r...)
	}
	sec[SecAssemblies] = make([]byte, 64*m.Assemblies)
	sec[SecAttrData] = m.AttrData
	for _, r := range m.Ranges {
		sec[SecAttrRanges] = le.AppendUint32(sec[SecAttrRanges], r.Token)
		sec[SecAttrRanges] = le.AppendUint32(sec[SecAttrRanges], r.Start)
	}
	exported := SecExported
	if v == 24 {
		exported = SecExported24
		for _, a := range m.Infos {
			for _, x := range []uint32{a.Token, uint32(a.Start), uint32(a.Count)} {
				sec[SecAttrInfo24] = le.AppendUint32(sec[SecAttrInfo24], x)
			}
		}
		for _, x := range m.AttrTypes {
			sec[SecAttrTypes24] = le.AppendUint32(sec[SecAttrTypes24], uint32(x))
		}
	}
	for _, e := range m.Exported {
		sec[exported] = le.AppendUint32(sec[exported], uint32(e))
	}
	for i, b := range m.Raw {
		sec[i] = b
	}

	out := make([]byte, HeaderSizeOf(v))
	le.PutUint32(out[0:], 0xFAB11BAF)
	le.PutUint32(out[4:], uint32(v))
	for i, b := range sec {
		out = append(out, make([]byte, m.Pad[i])...)
		le.PutUint32(out[8+8*i:], uint32(len(out)))
		le.PutUint32(out[12+8*i:], uint32(len(b)))
		out = append(out, b...)
	}
	return out
}

// SetSection changes the offset and size the header gives section i.
func SetSection(b []byte, i int, off, size int32) {
	binary.LittleEndian.PutUint32(b[8+8*i:], uint32(off))
	binary.LittleEndian.PutUint32(b[12+8*i:], uint32(size))
}

// Section is the offset and size the header gives section i.
func Section(b []byte, i int) (off, size int32) {
	return int32(binary.LittleEndian.Uint32(b[8+8*i:])), int32(binary.LittleEndian.Uint32(b[12+8*i:]))
}
