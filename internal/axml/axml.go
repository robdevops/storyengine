// Package axml reads what the story engine needs of an Android app's
// binary AndroidManifest.xml: the app's package id, the "package"
// attribute of its first element, <manifest>. It reads no further than
// that element, and every offset it follows is checked against the
// file's size.
package axml

import (
	"encoding/binary"
	"errors"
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
	var pool []byte // the string pool chunk
	for o := uint64(u16(b, 2)); o+8 <= uint64(len(b)); {
		typ, size := u16(b, o), uint64(u32(b, o+4))
		if size < 8 || o+size > uint64(len(b)) {
			return "", ErrFormat
		}
		c := b[o : o+size]
		switch typ {
		case poolType:
			pool = c
		case elementType:
			return packageAttr(c, pool)
		}
		o += size
	}
	return "", ErrFormat
}

// packageAttr is the value of the attribute "package", in no namespace,
// of the element chunk c, its names in pool.
func packageAttr(c, pool []byte) (string, error) {
	hdr := uint64(u16(c, 2))
	start, size, n := uint64(u16(c, hdr+8)), uint64(u16(c, hdr+10)), uint64(u16(c, hdr+12))
	if pool == nil || size < 20 {
		return "", ErrFormat
	}
	for i := range n {
		a := hdr + start + i*size
		if a+20 > uint64(len(c)) {
			break
		}
		if u32(c, a) != 0xffffffff || str(pool, u32(c, a+4)) != "package" {
			continue
		}
		idx := u32(c, a+8) // its raw value, else its typed one
		if idx == 0xffffffff && c[a+15] == typeString {
			idx = u32(c, a+16)
		}
		if v := str(pool, idx); v != "" {
			return v, nil
		}
	}
	return "", ErrFormat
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
