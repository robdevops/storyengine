package il2cpp_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/il2cpp"
	"github.com/robdevops/storyengine/internal/il2cpp/il2cpptest"
)

// sample is a small build's metadata: two images, Alice's with a class
// Alice.Note (two fields, one with an attribute) and a nested enum, and
// Bob's, which forwards a type; one generic parameter; and attribute
// constructors owned by Bob's attribute class.
func sample(version int) *il2cpptest.Meta {
	m := &il2cpptest.Meta{Version: version, Assemblies: 2}
	note := il2cpptest.TypeDef{
		Name: m.Str("Note"), Namespace: m.Str("Alice"),
		ByVal: 3, Declaring: -1, Parent: 7, Element: -1, GenericContainer: 0,
		Flags: 0x00100001, FieldStart: 0, FieldCount: 2, MethodStart: 0,
		Bits: 0, Token: 0x02000002,
	}
	mood := il2cpptest.TypeDef{
		Name: m.Str("Mood"), Namespace: m.Str(""),
		ByVal: 4, Declaring: 3, Parent: 8, Element: 9, GenericContainer: -1,
		Flags: 0x00000102, FieldStart: 2, FieldCount: 1, MethodStart: 1,
		Bits: 3, Token: 0x02000003,
	}
	attr := il2cpptest.TypeDef{
		Name: m.Str("Keep"), Namespace: m.Str("Bob"),
		ByVal: 5, Declaring: -1, Parent: 10, Element: -1, GenericContainer: -1,
		Flags: 0x00100101, FieldStart: 3, FieldCount: 0, MethodStart: 1, MethodCount: 2,
		Bits: 0, Token: 0x02000002,
	}
	m.TypeDefs = []il2cpptest.TypeDef{note, mood, attr}
	m.Fields = []il2cpptest.Field{
		{Name: m.Str("text"), Type: 11, Token: 0x04000001},
		{Name: m.Str("mood"), Type: 12, Token: 0x04000002},
		{Name: m.Str("value__"), Type: 13, Token: 0x04000003},
	}
	m.Methods = []il2cpptest.Method{
		{Name: m.Str("Read"), Owner: 0, Token: 0x06000001},
		{Name: m.Str(".ctor"), Owner: 2, Token: 0x06000001},
		{Name: m.Str(".ctor"), Owner: 2, Token: 0x06000002},
	}
	m.GenericParams = []il2cpptest.GenericParam{{Owner: 0, Name: m.Str("T"), Num: 0}, {Owner: 0, Name: m.Str("U"), Num: 1}}
	r0 := m.Attr(0x02000002, 1)    // on Alice.Note
	m.Attr(0x04000001, 1, 2)       // on its text field
	m.Attr(0x04000003, 2)          // on the enum's value__
	r3 := m.Attr(0x02000002, 1, 1) // on Bob.Keep, in Bob's image
	m.Images = []il2cpptest.Image{
		{Name: m.Str("Alice.dll"), TypeStart: 0, TypeCount: 2, ExportStart: 0, ExportCount: 0, AttrStart: r0, AttrCount: 3},
		{Name: m.Str("Bob.dll"), TypeStart: 2, TypeCount: 1, ExportStart: 0, ExportCount: 1, AttrStart: r3, AttrCount: 1},
	}
	m.Exported = []int32{0}
	return m
}

func read(t *testing.T, b []byte) *il2cpp.Metadata {
	t.Helper()
	md, err := il2cpp.ReadMetadata(b)
	if err != nil {
		t.Fatal(err)
	}
	return md
}

func TestMetadataRecords(t *testing.T) {
	for _, v := range []int{29, 31} {
		m := sample(v)
		md := read(t, m.Bytes())
		if md.Version != v {
			t.Errorf("v%d: Version %d", v, md.Version)
		}
		if md.TypeDefs() != 3 || md.Fields() != 3 || md.Methods() != 3 || md.Images() != 2 || md.ExportedTypes() != 1 {
			t.Errorf("v%d: counts %d %d %d %d %d", v, md.TypeDefs(), md.Fields(), md.Methods(), md.Images(), md.ExportedTypes())
		}
		for i, w := range m.TypeDefs {
			got, ok := md.TypeDef(i)
			want := il2cpp.TypeDef{
				Name: w.Name, Namespace: w.Namespace, ByVal: w.ByVal, Declaring: w.Declaring,
				Parent: w.Parent, Element: w.Element, GenericContainer: w.GenericContainer,
				Flags: w.Flags, FieldStart: w.FieldStart, FieldCount: w.FieldCount,
				Bits: w.Bits, Token: w.Token,
			}
			if !ok || got != want {
				t.Errorf("v%d: TypeDef(%d) = %+v, %v; want %+v", v, i, got, ok, want)
			}
		}
		for i, w := range m.Fields {
			got, ok := md.Field(i)
			if want := (il2cpp.FieldDef{Name: w.Name, Type: w.Type, Token: w.Token}); !ok || got != want {
				t.Errorf("v%d: Field(%d) = %+v, %v; want %+v", v, i, got, ok, want)
			}
		}
		for i, w := range m.Images {
			got, ok := md.Image(i)
			want := il2cpp.ImageDef{
				Name: w.Name, TypeStart: w.TypeStart, TypeCount: w.TypeCount,
				ExportStart: w.ExportStart, ExportCount: w.ExportCount,
				AttrStart: w.AttrStart, AttrCount: w.AttrCount,
			}
			if !ok || got != want {
				t.Errorf("v%d: Image(%d) = %+v, %v; want %+v", v, i, got, ok, want)
			}
		}
		for i, w := range m.Methods {
			if got, ok := md.MethodOwner(uint32(i)); !ok || got != w.Owner {
				t.Errorf("v%d: MethodOwner(%d) = %d, %v; want %d", v, i, got, ok, w.Owner)
			}
		}
		for i, w := range m.GenericParams {
			if got, ok := md.GenericParamNum(int32(i)); !ok || got != int(w.Num) {
				t.Errorf("v%d: GenericParamNum(%d) = %d, %v", v, i, got, ok)
			}
		}
		if got, ok := md.Exported(0); !ok || got != 0 {
			t.Errorf("v%d: Exported(0) = %d, %v", v, got, ok)
		}
		if name := md.String(m.TypeDefs[0].Name); name != "Note" {
			t.Errorf("v%d: name %q", v, name)
		}
		if ns := md.String(m.TypeDefs[1].Namespace); ns != "" {
			t.Errorf("v%d: nested namespace %q", v, ns)
		}

		// Past the end of each table.
		if _, ok := md.TypeDef(3); ok {
			t.Error("TypeDef past the end")
		}
		if _, ok := md.TypeDef(-1); ok {
			t.Error("TypeDef(-1)")
		}
		if _, ok := md.Field(3); ok {
			t.Error("Field past the end")
		}
		if _, ok := md.Image(2); ok {
			t.Error("Image past the end")
		}
		if _, ok := md.MethodOwner(3); ok {
			t.Error("MethodOwner past the end")
		}
		if _, ok := md.MethodOwner(1 << 31); ok {
			t.Error("MethodOwner(1<<31)")
		}
		if _, ok := md.GenericParamNum(2); ok {
			t.Error("GenericParamNum past the end")
		}
		if _, ok := md.GenericParamNum(-1); ok {
			t.Error("GenericParamNum(-1)")
		}
		if _, ok := md.Exported(1); ok {
			t.Error("Exported past the end")
		}
	}
}

// TestMethodStride reads each version's file with the other's method
// size, which must fail: the stride is what tells them apart.
func TestMethodStride(t *testing.T) {
	m := sample(31)
	m.Methods = append(m.Methods, m.Methods...) // 6 * 36 is a multiple of 32 only with 8 methods
	m.Methods = append(m.Methods, m.Methods[:2]...)
	b := m.Bytes()
	md := read(t, b)
	if md.Methods() != 8 {
		t.Fatalf("v31: %d methods", md.Methods())
	}
	// The same bytes as v29 count 9 methods of 32 B, and the owners no
	// longer line up.
	binary.LittleEndian.PutUint32(b[4:], 29)
	md29 := read(t, b)
	if md29.Methods() != 9 {
		t.Fatalf("as v29: %d methods", md29.Methods())
	}
	if o, _ := md29.MethodOwner(1); o == 2 {
		t.Error("v29 stride read v31's owner")
	}
	// Seven v31 methods are 252 B, not a multiple of 32.
	m = sample(31)
	m.Methods = append(m.Methods, m.Methods...)
	m.Methods = append(m.Methods, m.Methods[0])
	b = m.Bytes()
	read(t, b)
	binary.LittleEndian.PutUint32(b[4:], 29)
	if _, err := il2cpp.ReadMetadata(b); !errors.Is(err, il2cpp.ErrFormat) {
		t.Errorf("v31 methods as v29: %v", err)
	}
}

func TestMetadataHeader(t *testing.T) {
	good := sample(29).Bytes()
	read(t, good)
	padded := sample(31)
	padded.Pad = map[int]int{8: 4} // a gap between sections is fine
	read(t, padded.Bytes())

	mod := func(f func(b []byte) []byte) []byte { return f(bytes.Clone(good)) }
	cases := []struct {
		name string
		b    []byte
		want error
	}{
		{"empty", nil, il2cpp.ErrFormat},
		{"short", good[:7], il2cpp.ErrFormat},
		{"magic", mod(func(b []byte) []byte { b[0] ^= 1; return b }), il2cpp.ErrFormat},
		{"version 24", mod(func(b []byte) []byte { b[4] = 24; return b }), il2cpp.ErrVersion},
		{"version 30", mod(func(b []byte) []byte { b[4] = 30; return b }), il2cpp.ErrVersion},
		{"version -1", mod(func(b []byte) []byte { binary.LittleEndian.PutUint32(b[4:], 0xffffffff); return b }), il2cpp.ErrVersion},
		{"header cut", good[:100], il2cpp.ErrFormat},
		{"first offset", mod(func(b []byte) []byte {
			_, n := il2cpptest.Section(b, 0)
			il2cpptest.SetSection(b, 0, il2cpptest.HeaderSize+4, n)
			return b
		}), il2cpp.ErrFormat},
		{"section past end", mod(func(b []byte) []byte {
			o, _ := il2cpptest.Section(b, il2cpptest.SecStrings)
			il2cpptest.SetSection(b, il2cpptest.SecStrings, o, int32(len(b))-o+1)
			return b
		}), il2cpp.ErrFormat},
		{"section in header", mod(func(b []byte) []byte {
			il2cpptest.SetSection(b, 3, 16, 8)
			return b
		}), il2cpp.ErrFormat},
		{"negative offset", mod(func(b []byte) []byte {
			il2cpptest.SetSection(b, 3, -8, 0)
			return b
		}), il2cpp.ErrFormat},
		{"negative size", mod(func(b []byte) []byte {
			o, _ := il2cpptest.Section(b, 3)
			il2cpptest.SetSection(b, 3, o, -1)
			return b
		}), il2cpp.ErrFormat},
		{"cut file", good[:len(good)-1], il2cpp.ErrFormat},
	}
	for _, sec := range []int{il2cpptest.SecTypeDefs, il2cpptest.SecFields, il2cpptest.SecMethods,
		il2cpptest.SecImages, il2cpptest.SecGenericParams, il2cpptest.SecAttrRanges, il2cpptest.SecExported, il2cpptest.SecAssemblies} {
		cases = append(cases, struct {
			name string
			b    []byte
			want error
		}{fmt.Sprint("size of section ", sec), mod(func(b []byte) []byte {
			o, n := il2cpptest.Section(b, sec)
			il2cpptest.SetSection(b, sec, o, n-1)
			return b
		}), il2cpp.ErrFormat})
	}
	for _, c := range cases {
		_, err := il2cpp.ReadMetadata(c.b)
		if !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", c.name, err, c.want)
		}
	}
	big := make([]byte, il2cpp.MaxMetadata+1)
	copy(big, good)
	if _, err := il2cpp.ReadMetadata(big); !errors.Is(err, il2cpp.ErrFormat) {
		t.Errorf("over MaxMetadata: %v", err)
	}
}

func TestMetadataLimits(t *testing.T) {
	// A typedef table of 1<<20 + 1 records is refused, by its size alone.
	// Under a MaxMetadata of less than that the size limit refuses it
	// first.
	if il2cpp.MaxMetadata < 88*(1<<20+1)+1<<10 {
		t.Skip("MaxMetadata is below the typedef limit")
	}
	m := sample(29)
	m.Raw = map[int][]byte{il2cpptest.SecTypeDefs: make([]byte, 88*(1<<20+1))}
	if _, err := il2cpp.ReadMetadata(m.Bytes()); !errors.Is(err, il2cpp.ErrFormat) {
		t.Errorf("too many typedefs: %v", err)
	}
	m.Raw = map[int][]byte{il2cpptest.SecTypeDefs: make([]byte, 88*(1<<20))}
	if md, err := il2cpp.ReadMetadata(m.Bytes()); err != nil || md.TypeDefs() != 1<<20 {
		t.Errorf("1<<20 typedefs: %v", err)
	}
}

func TestMetadataStrings(t *testing.T) {
	m := sample(29)
	alice := m.Str("Alice")
	long := m.Str(strings.Repeat("b", 1024))
	tooLong := m.Str(strings.Repeat("o", 1025))
	md := read(t, m.Bytes())
	if s := md.String(alice); s != "Alice" {
		t.Errorf("String = %q", s)
	}
	if s := md.String(alice + 1); s != "lice" {
		t.Errorf("String inside = %q", s)
	}
	if s := md.String(long); len(s) != 1024 {
		t.Errorf("1024-byte name: %d bytes", len(s))
	}
	if s := md.String(tooLong); s != "" {
		t.Errorf("over-long name: %d bytes", len(s))
	}
	if md.String(-1) != "" || md.String(int32(len(m.Strings))) != "" {
		t.Error("index outside the table")
	}

	// A name lacking its NUL, which reaches the table's last byte.
	m = sample(29)
	m.Strings = append(m.Strings, "Bob"...)
	md = read(t, m.Bytes())
	if s := md.String(int32(len(m.Strings) - 3)); s != "" {
		t.Errorf("unterminated name: %q", s)
	}
}

func TestAttributes(t *testing.T) {
	for _, v := range []int{29, 31} {
		m := sample(v)
		md := read(t, m.Bytes())
		check := func(image int, token uint32, want []uint32) {
			t.Helper()
			if got := md.Attributes(image, token); !slices.Equal(got, want) {
				t.Errorf("v%d: Attributes(%d, %#x) = %v, want %v", v, image, token, got, want)
			}
		}
		check(0, 0x02000002, []uint32{1})
		check(0, 0x04000001, []uint32{1, 2})
		check(0, 0x04000003, []uint32{2}) // the image's last range
		check(1, 0x02000002, []uint32{1, 1})
		check(0, 0x04000002, nil) // no range
		check(0, 0x01000000, nil) // below the first
		check(0, 0x7fffffff, nil) // above the last
		check(1, 0x04000001, nil) // another image's
		check(2, 0x02000002, nil) // no such image
		check(-1, 0x02000002, nil)
		for _, c := range md.Attributes(0, 0x04000001) {
			if o, ok := md.MethodOwner(c); !ok || md.String(m.TypeDefs[o].Name) != "Keep" {
				t.Errorf("v%d: ctor %d owned by %d", v, c, o)
			}
		}
	}
}

// TestAttributeData covers the count's forms and damaged data. Each case
// is the sole range, so its data extends through the section's last byte.
func TestAttributeData(t *testing.T) {
	ctors := func(n int) []byte {
		var b []byte
		for i := range n {
			b = binary.LittleEndian.AppendUint32(b, uint32(i))
		}
		return b
	}
	seq := func(n int) []uint32 {
		out := make([]uint32, n)
		for i := range out {
			out[i] = uint32(i)
		}
		return out
	}
	cases := []struct {
		name string
		data []byte
		want []uint32
	}{
		{"one byte", append([]byte{2}, ctors(2)...), seq(2)},
		{"zero", []byte{0}, []uint32{}},
		{"two bytes", append([]byte{0x80, 0x81}, ctors(0x81)...), seq(0x81)},
		{"four bytes", append([]byte{0xC0, 0, 0x01, 0x02}, ctors(0x102)...), seq(0x102)},
		{"0xF0", append([]byte{0xF0, 3, 0, 0, 0}, ctors(3)...), seq(3)},
		{"with arguments", append(append([]byte{1}, ctors(1)...), 1, 2, 3), seq(1)},
		{"at the limit", append(il2cpptest.CompressedUint(1<<16), ctors(1<<16)...), seq(1 << 16)},
		{"over the limit", append(il2cpptest.CompressedUint(1<<16+1), ctors(1<<16+1)...), nil},
		{"0xFE", append([]byte{0xFE}, ctors(4)...), nil},
		{"0xFF", append([]byte{0xFF}, ctors(4)...), nil},
		{"bad form 0xE0", append([]byte{0xE0}, ctors(4)...), nil},
		{"bad form 0xF1", append([]byte{0xF1}, ctors(4)...), nil},
		{"cut two bytes", []byte{0x80}, nil},
		{"cut four bytes", []byte{0xC0, 0, 0}, nil},
		{"cut 0xF0", []byte{0xF0, 1, 0, 0}, nil},
		{"count past the data", append([]byte{3}, ctors(2)...), nil},
		{"empty", []byte{}, nil},
	}
	for _, c := range cases {
		for _, v := range []int{29, 31} {
			m := sample(v)
			m.Ranges, m.AttrData = nil, nil
			r := m.Blob(0x02000002, c.data)
			m.Images[0].AttrStart, m.Images[0].AttrCount = r, 1
			m.Images[1].AttrStart, m.Images[1].AttrCount = 0, 0
			got := read(t, m.Bytes()).Attributes(0, 0x02000002)
			if !slices.Equal(got, c.want) || (got == nil) != (c.want == nil) {
				t.Errorf("v%d %s: %d ctors, want %d", v, c.name, len(got), len(c.want))
			}
		}
	}
}

func TestAttributeRanges(t *testing.T) {
	m := sample(29)
	m.Ranges, m.AttrData = nil, nil // many ranges, for the binary search
	var want [][]uint32
	for i := range 40 {
		ctors := []uint32{uint32(i), uint32(i + 1)}
		m.Attr(0x04000000+uint32(2*i+1), ctors[:i%3]...)
		want = append(want, ctors[:i%3])
	}
	m.Images[0].AttrStart, m.Images[0].AttrCount = 0, 40
	m.Images[1].AttrStart, m.Images[1].AttrCount = 30, 10 // overlapping is fine
	b := m.Bytes()
	md := read(t, b)
	for i := range 40 {
		tok := 0x04000000 + uint32(2*i+1)
		if got := md.Attributes(0, tok); !slices.Equal(got, want[i]) {
			t.Errorf("range %d: %v, want %v", i, got, want[i])
		}
		if md.Attributes(0, tok+1) != nil {
			t.Errorf("token between ranges %d and %d", i, i+1)
		}
		got := md.Attributes(1, tok)
		if i >= 30 != (got != nil) {
			t.Errorf("image 1, range %d: %v", i, got)
		}
	}

	// An image whose ranges run past the table, or start before it.
	bad := func(start, count int32) {
		t.Helper()
		m.Images[0].AttrStart, m.Images[0].AttrCount = start, count
		if got := read(t, m.Bytes()).Attributes(0, 0x04000001); got != nil {
			t.Errorf("ranges %d+%d: %v", start, count, got)
		}
	}
	bad(0, 41)
	bad(-1, 2)
	bad(1<<30, 1<<30)
	bad(0, -1)
	m.Images[0].AttrStart, m.Images[0].AttrCount = 0, 40

	// A range whose start is past the next one's, or past the data.
	m.Ranges[1].Start = m.Ranges[2].Start + 1
	if got := read(t, m.Bytes()).Attributes(0, m.Ranges[1].Token); got != nil {
		t.Errorf("range starting after the next: %v", got)
	}
	m = sample(29)
	m.Ranges[len(m.Ranges)-1].Start = uint32(len(m.AttrData) + 1)
	if got := read(t, m.Bytes()).Attributes(1, 0x02000002); got != nil {
		t.Errorf("range past the data: %v", got)
	}
}

func FuzzReadMetadata(f *testing.F) {
	for _, v := range []int{29, 31} {
		f.Add(sample(v).Bytes())
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) > 1<<20 {
			return
		}
		md, err := il2cpp.ReadMetadata(b)
		if err != nil {
			if !errors.Is(err, il2cpp.ErrFormat) && !errors.Is(err, il2cpp.ErrVersion) {
				t.Fatalf("error %v", err)
			}
			return
		}
		for i := range min(md.TypeDefs(), 64) {
			td, _ := md.TypeDef(i)
			md.String(td.Name)
			md.String(td.Namespace)
		}
		for i := range min(md.Fields(), 64) {
			fd, _ := md.Field(i)
			md.String(fd.Name)
		}
		for i := range min(md.Methods(), 64) {
			md.MethodOwner(uint32(i))
		}
		for i := range int32(min(md.ExportedTypes(), 64)) {
			md.Exported(i)
			md.GenericParamNum(i)
		}
		for i := range min(md.Images(), 16) {
			im, _ := md.Image(i)
			md.String(im.Name)
			for _, tok := range []uint32{0, 0x02000002, 0x04000001, 0x04000003, 0xffffffff} {
				for _, c := range md.Attributes(i, tok) {
					md.MethodOwner(c)
				}
			}
		}
	})
}
