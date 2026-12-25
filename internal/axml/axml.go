// Package axml reads what the story engine needs of an Android app's
// binary AndroidManifest.xml: the app's package id, the "package"
// attribute of its first element, <manifest>. It reads no further than
// that element, and every offset it follows is checked against the
// file's size.
package axml

import (
	"encoding/binary"
	"errors"
	"strconv"
	"unicode/utf16"
	"unicode/utf8"
)

// ErrFormat is a file that isn't a binary manifest, or is damaged, or
// has no package id.
var ErrFormat = errors.New("not a binary manifest with a package id, or a damaged one")

// Chunk types, and the string pool's UTF-8 flag.
const (
	xmlType     = 0x0003
	poolType    = 0x0001
	elementType = 0x0102
	utf8Flag    = 1 << 8
	typeString  = 0x03 // an attribute's typed value: a string
)

// Package is the package id of the binary manifest b.
func Package(b []byte) (string, error) {
	if u16(b, 0) != xmlType || u16(b, 2) < 8 {
		return "", ErrFormat
	}
	var pool texts
	for o := uint64(u16(b, 2)); o+8 <= uint64(len(b)); {
		typ, size := u16(b, o), uint64(u32(b, o+4))
		if size < 8 || o+size > uint64(len(b)) {
			return "", ErrFormat
		}
		c := b[o : o+size]
		switch typ {
		case poolType:
			pool.b = c
		case elementType:
			return packageAttr(c, &pool)
		}
		o += size
	}
	return "", ErrFormat
}

// packageAttr is the value of the attribute "package", in no namespace,
// of the element chunk c, its names in pool.
func packageAttr(c []byte, pool *texts) (string, error) {
	hdr := uint64(u16(c, 2))
	start, size, n := uint64(u16(c, hdr+8)), uint64(u16(c, hdr+10)), uint64(u16(c, hdr+12))
	if pool.b == nil || size < 20 {
		return "", ErrFormat
	}
	for i := range n {
		a := hdr + start + i*size
		if a+20 > uint64(len(c)) {
			break
		}
		if u32(c, a) != 0xffffffff || pool.str(u32(c, a+4)) != "package" {
			continue
		}
		idx := u32(c, a+8) // its raw value, else its typed one
		if idx == 0xffffffff && c[a+15] == typeString {
			idx = u32(c, a+16)
		}
		if v := pool.str(idx); v != "" {
			return v, nil
		}
	}
	return "", ErrFormat
}

// maxText is the most text read of a file, whose names and values can all
// be one long string.
const maxText = 16 << 20

// texts is a string pool chunk, and how much text was read of it.
type texts struct {
	b    []byte
	read int
}

// str is string i, "" if there is none or maxText is read.
func (t *texts) str(i uint32) string {
	if t.read > maxText {
		return ""
	}
	s := str(t.b, i)
	t.read += len(s)
	return s
}

// str is string i of the string pool chunk p, "" if it has none.
func str(p []byte, i uint32) string {
	count, flags, at := u32(p, 8), u32(p, 16), uint64(u32(p, 20))
	if i >= count || 28+uint64(i)*4+4 > uint64(len(p)) {
		return ""
	}
	o := at + uint64(u32(p, 28+uint64(i)*4))
	if flags&utf8Flag != 0 {
		_, o = length8(p, o) // its length in UTF-16
		n, o := length8(p, o)
		if o+n > uint64(len(p)) || !utf8.Valid(p[o:o+n]) {
			return ""
		}
		return string(p[o : o+n])
	}
	n := uint64(u16(p, o))
	if o += 2; n&0x8000 != 0 {
		n, o = (n&0x7fff)<<16|uint64(u16(p, o)), o+2
	}
	if o+2*n > uint64(len(p)) {
		return ""
	}
	us := make([]uint16, n)
	for j := range us {
		us[j] = uint16(u16(p, o+2*uint64(j)))
	}
	return string(utf16.Decode(us))
}

// length8 is a UTF-8 pool string's length at o, one byte or two, and
// the offset after it.
func length8(p []byte, o uint64) (uint64, uint64) {
	if o >= uint64(len(p)) {
		return 0, o
	}
	n := uint64(p[o])
	if n&0x80 != 0 && o+1 < uint64(len(p)) {
		return (n&0x7f)<<8 | uint64(p[o+1]), o + 2
	}
	return n, o + 1
}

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

// resMapType is the chunk that gives each attribute name in the string
// pool its resource id.
const resMapType = 0x0180

// The attributes read of a layout and a manifest, by resource id:
// android:id, android:visibility, android:label.
const (
	attrID         = 0x010100d0
	attrVisibility = 0x010100dc
	attrLabel      = 0x01010001
)

// typeReference is an attribute's typed value: a resource id.
const typeReference = 0x01

// attr is one attribute of an element: its name's resource id, if it
// has one, its name, and its typed value's type and data.
type attr struct {
	res       uint32
	name      string
	typ       byte
	data, raw uint32
}

// elements calls each with the name and attributes of every element of
// the binary XML file b, in order, till each returns false.
func elements(b []byte, each func(name string, attrs []attr) bool) error {
	if u16(b, 0) != xmlType || u16(b, 2) < 8 {
		return ErrFormat
	}
	var pool texts
	var resMap []uint32
	for o := uint64(u16(b, 2)); o+8 <= uint64(len(b)); {
		typ, size := u16(b, o), uint64(u32(b, o+4))
		if size < 8 || o+size > uint64(len(b)) {
			return ErrFormat
		}
		c := b[o : o+size]
		switch typ {
		case poolType:
			pool.b = c
		case resMapType:
			resMap = resMap[:0]
			for k := uint64(u16(c, 2)); k+4 <= size; k += 4 {
				resMap = append(resMap, u32(c, k))
			}
		case elementType:
			hdr := uint64(u16(c, 2))
			start, asize, n := uint64(u16(c, hdr+8)), uint64(u16(c, hdr+10)), uint64(u16(c, hdr+12))
			var as []attr
			for i := range n {
				a := hdr + start + i*asize
				if asize < 20 || a+20 > uint64(len(c)) {
					break
				}
				x := attr{name: pool.str(u32(c, a+4)), typ: c[a+15], data: u32(c, a+16), raw: u32(c, a+8)}
				if k := u32(c, a+4); uint64(k) < uint64(len(resMap)) {
					x.res = resMap[k]
				}
				as = append(as, x)
			}
			if !each(pool.str(u32(c, hdr+4)), as) {
				return nil
			}
		}
		o += size
	}
	return nil
}

// ViewIDs is the resource id of each view of the binary layout b that
// has one and isn't gone itself, in order.
func ViewIDs(b []byte) ([]uint32, error) {
	var out []uint32
	err := elements(b, func(_ string, as []attr) bool {
		id, gone := uint32(0), false
		for _, a := range as {
			switch {
			case a.res == attrID && a.typ == typeReference:
				id = a.data
			case a.res == attrVisibility && a.data == 2:
				gone = true
			}
		}
		if id != 0 && !gone {
			out = append(out, id)
		}
		return true
	})
	return out, err
}

// Label is the resource id of the app's name in the binary manifest b,
// its <application> element's android:label; 0 if it has none, or names
// it as a string, not a resource.
func Label(b []byte) (uint32, error) {
	id := uint32(0)
	err := elements(b, func(name string, as []attr) bool {
		if name != "application" {
			return true
		}
		for _, a := range as {
			if a.res == attrLabel && a.typ == typeReference {
				id = a.data
			}
		}
		return false
	})
	return id, err
}

// Element is an element of a binary XML file, a layout's view or a
// drawable's part: its name, its attributes and the elements in it.
type Element struct {
	Name  string
	Attrs []Attr
	Kids  []*Element
}

// Attr is an attribute: its name's resource id, if it has one, as
// android:id's 0x010100d0, its name, and its typed value: its type, as
// Android's Res_value has them (TypeReference, TypeString…), its data,
// and its string, for a string.
type Attr struct {
	Res  uint32
	Name string
	Type byte
	Data uint32
	Str  string
}

// The types of a typed value read.
const (
	TypeReference = 0x01
	TypeString    = 0x03
	TypeFloat     = 0x04
	TypeDimension = 0x05
	TypeFraction  = 0x06
	TypeIntDec    = 0x10
	TypeIntHex    = 0x11
	TypeBool      = 0x12
	TypeColorLo   = 0x1c // the colours, #aarrggbb to #rgb, are 0x1c to 0x1f
	TypeColorHi   = 0x1f
)

// maxDepth is the deepest a Tree's elements are read; deeper ones are
// left out.
const maxDepth = 64

// Tree is the binary XML file b as a tree: its first element, with
// those in it. Every offset is checked against the file's size.
func Tree(b []byte) (*Element, error) {
	if u16(b, 0) != xmlType || u16(b, 2) < 8 {
		return nil, ErrFormat
	}
	var pool texts
	var resMap []uint32
	var root *Element
	var stack []*Element
	skipped := 0 // elements open below maxDepth
	for o := uint64(u16(b, 2)); o+8 <= uint64(len(b)); {
		typ, size := u16(b, o), uint64(u32(b, o+4))
		if size < 8 || o+size > uint64(len(b)) {
			return nil, ErrFormat
		}
		c := b[o : o+size]
		switch typ {
		case poolType:
			pool.b = c
		case resMapType:
			resMap = resMap[:0]
			for k := uint64(u16(c, 2)); k+4 <= size; k += 4 {
				resMap = append(resMap, u32(c, k))
			}
		case elementType:
			if len(stack) >= maxDepth || skipped > 0 {
				skipped++
				break
			}
			e := &Element{Name: pool.str(u32(c, 16+4))}
			hdr := uint64(u16(c, 2))
			start, asize, n := uint64(u16(c, hdr+8)), uint64(u16(c, hdr+10)), uint64(u16(c, hdr+12))
			for i := range n {
				a := hdr + start + i*asize
				if asize < 20 || a+20 > uint64(len(c)) {
					break
				}
				x := Attr{Name: pool.str(u32(c, a+4)), Type: c[a+15], Data: u32(c, a+16)}
				if k := u32(c, a+4); uint64(k) < uint64(len(resMap)) {
					x.Res = resMap[k]
				}
				if raw := u32(c, a+8); raw != 0xffffffff {
					x.Str = pool.str(raw)
				} else if x.Type == TypeString {
					x.Str = pool.str(x.Data)
				}
				e.Attrs = append(e.Attrs, x)
			}
			if len(stack) == 0 {
				if root != nil { // a second root: the file is read no further
					return root, nil
				}
				root = e
			} else {
				p := stack[len(stack)-1]
				p.Kids = append(p.Kids, e)
			}
			stack = append(stack, e)
		case endElementType:
			switch {
			case skipped > 0:
				skipped--
			case len(stack) > 0:
				stack = stack[:len(stack)-1]
			}
		}
		o += size
	}
	if root == nil {
		return nil, ErrFormat
	}
	return root, nil
}

// endElementType closes an element.
const endElementType = 0x0103

// Attr is e's attribute whose name has resource id res; false if it has
// none.
func (e *Element) Attr(res uint32) (Attr, bool) {
	for _, a := range e.Attrs {
		if a.Res == res {
			return a, true
		}
	}
	return Attr{}, false
}

// Dimension is the size a dimension's data, d, gives, and its unit:
// 0 px, 1 dp, 2 sp, 3 pt, 4 in, 5 mm.
func Dimension(d uint32) (float64, int) {
	mult := [4]float64{1, 1.0 / (1 << 7), 1.0 / (1 << 15), 1.0 / (1 << 23)}
	return float64(int32(d)>>8) * mult[d>>4&3], int(d & 15)
}

// Activities is the class names of the <activity> elements of the binary
// manifest b, as written there, and its package id.
func Activities(b []byte) ([]string, string, error) {
	root, err := Tree(b)
	if err != nil {
		return nil, "", err
	}
	pkg := ""
	for _, a := range root.Attrs {
		if a.Name == "package" && a.Res == 0 {
			pkg = a.Str
		}
	}
	var out []string
	var walk func(e *Element)
	walk = func(e *Element) {
		if e.Name == "activity" {
			if a, ok := e.Attr(attrName); ok && a.Str != "" {
				out = append(out, a.Str)
			}
		}
		for _, k := range e.Kids {
			walk(k)
		}
	}
	walk(root)
	return out, pkg, nil
}

// attrName is android:name.
const attrName = 0x01010003

// The manifest's version attributes: android:versionCode, a whole
// number, and android:versionName, the version people see.
const (
	attrVersionCode = 0x0101021b
	attrVersionName = 0x0101021c
)

// Version is the app's version in the binary manifest b, as its
// <manifest> element gives it: its versionName, "" if it has none or
// names a resource for it, and its versionCode, in decimal, "" if it
// has none.
func Version(b []byte) (name, code string, err error) {
	root, err := Tree(b)
	if err != nil {
		return "", "", err
	}
	if a, ok := root.Attr(attrVersionName); ok && a.Type == TypeString {
		name = a.Str
	}
	if a, ok := root.Attr(attrVersionCode); ok && (a.Type == TypeIntDec || a.Type == TypeIntHex) {
		code = strconv.FormatUint(uint64(a.Data), 10)
	}
	return name, code, nil
}
