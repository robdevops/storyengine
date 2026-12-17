// Package axmltest writes binary XML files for tests: manifests and
// layouts.
package axmltest

import (
	"encoding/binary"
	"slices"
	"unicode/utf16"
)

// Manifest is a binary manifest whose <manifest> element has the
// package id pkg, after an android:versionCode attribute; with typed, the
// id is only the attribute's typed value; its strings are UTF-8 if utf8
// is set, else UTF-16.
func Manifest(pkg string, utf8, typed bool) []byte {
	strs := []string{"versionCode", "package", "manifest", "android", "http://schemas.android.com/apk/res/android", pkg}
	le := binary.LittleEndian
	var data []byte
	var offs []uint32
	for _, s := range strs {
		offs = append(offs, uint32(len(data)))
		if utf8 {
			data = append(data, byte(len(utf16.Encode([]rune(s)))), byte(len(s)))
			data = append(append(data, s...), 0)
			continue
		}
		u := utf16.Encode([]rune(s))
		data = le.AppendUint16(data, uint16(len(u)))
		for _, c := range u {
			data = le.AppendUint16(data, c)
		}
		data = le.AppendUint16(data, 0)
	}
	for len(data)%4 != 0 {
		data = append(data, 0)
	}
	flags := uint32(0)
	if utf8 {
		flags = 1 << 8
	}
	start := uint32(28 + 4*len(strs))
	pool := le.AppendUint16(nil, 1)
	pool = le.AppendUint16(pool, 28)
	pool = le.AppendUint32(pool, start+uint32(len(data)))
	for _, v := range []uint32{uint32(len(strs)), 0, flags, start, 0} {
		pool = le.AppendUint32(pool, v)
	}
	for _, o := range offs {
		pool = le.AppendUint32(pool, o)
	}
	pool = append(pool, data...)

	ns := le.AppendUint16(nil, 0x0100)
	ns = le.AppendUint16(ns, 16)
	for _, v := range []uint32{24, 1, 0xffffffff, 3, 4} {
		ns = le.AppendUint32(ns, v)
	}

	raw := uint32(5)
	if typed {
		raw = 0xffffffff
	}
	el := le.AppendUint16(nil, 0x0102)
	el = le.AppendUint16(el, 16)
	for _, v := range []uint32{36 + 2*20, 1, 0xffffffff, 0xffffffff, 2} {
		el = le.AppendUint32(el, v)
	}
	for _, v := range []uint16{20, 20, 2, 0, 0, 0} {
		el = le.AppendUint16(el, v)
	}
	attr := func(ns, name, raw uint32, typ byte, val uint32) {
		for _, v := range []uint32{ns, name, raw} {
			el = le.AppendUint32(el, v)
		}
		el = append(le.AppendUint16(el, 8), 0, typ)
		el = le.AppendUint32(el, val)
	}
	attr(4, 0, 0xffffffff, 0x10, 7) // android:versionCode="7"
	attr(0xffffffff, 1, raw, 0x03, 5)

	body := append(append(pool, ns...), el...)
	out := le.AppendUint16(nil, 3)
	out = le.AppendUint16(out, 8)
	out = le.AppendUint32(out, uint32(8+len(body)))
	return append(out, body...)
}

// Attr is an attribute of an Element: the resource id of its name, as
// android:id's 0x010100d0, and its typed value; a string's, Type 0x03,
// is Str. An attribute with no resource id, as a manifest's package,
// is named Name.
type Attr struct {
	Res  uint32
	Name string
	Type byte // 0x01 a reference, 0x03 a string, 0x10 a number
	Data uint32
	Str  string
}

// Element is an element of a Tree, by its name, with the elements in it.
type Element struct {
	Name  string
	Attrs []Attr
	Kids  []Element
}

// Tree is a binary XML file of elements es, in turn, each closed before
// the next, with UTF-8 strings and a resource map naming each
// attribute's name.
func Tree(es ...Element) []byte {
	le := binary.LittleEndian
	var strs []string
	var res []uint32
	index := func(s string) uint32 {
		if i := slices.Index(strs, s); i >= 0 {
			return uint32(i)
		}
		strs = append(strs, s)
		return uint32(len(strs) - 1)
	}
	var names func(es []Element)
	names = func(es []Element) { // attributes' names first, as the resource map indexes them
		for _, e := range es {
			for _, a := range e.Attrs {
				if a.Res != 0 && !slices.Contains(res, a.Res) {
					res = append(res, a.Res)
					strs = append(strs, "a"+string(rune('a'+len(res))))
				}
			}
			names(e.Kids)
		}
	}
	names(es)
	strs = append(strs, "") // past the resource map's names: a name no resource's
	var els []byte
	var write func(es []Element)
	write = func(es []Element) {
		for _, e := range es {
			el := le.AppendUint16(nil, 0x0102)
			el = le.AppendUint16(el, 16)
			for _, v := range []uint32{uint32(36 + 20*len(e.Attrs)), 1, 0xffffffff, 0xffffffff, index(e.Name)} {
				el = le.AppendUint32(el, v)
			}
			for _, v := range []uint16{20, 20, uint16(len(e.Attrs)), 0, 0, 0} {
				el = le.AppendUint16(el, v)
			}
			for _, a := range e.Attrs {
				raw, data := uint32(0xffffffff), a.Data
				if a.Type == 0x03 {
					raw = index(a.Str)
					data = raw
				}
				n := uint32(slices.Index(res, a.Res))
				if a.Res == 0 {
					n = index(a.Name)
				}
				for _, v := range []uint32{0xffffffff, n, raw} {
					el = le.AppendUint32(el, v)
				}
				el = append(le.AppendUint16(el, 8), 0, a.Type)
				el = le.AppendUint32(el, data)
			}
			els = append(els, el...)
			write(e.Kids)
			end := le.AppendUint16(nil, 0x0103)
			end = le.AppendUint16(end, 16)
			for _, v := range []uint32{24, 1, 0xffffffff, 0xffffffff, index(e.Name)} {
				end = le.AppendUint32(end, v)
			}
			els = append(els, end...)
		}
	}
	write(es)
	var data []byte
	var offs []uint32
	for _, s := range strs {
		offs = append(offs, uint32(len(data)))
		data = append(data, byte(len(utf16.Encode([]rune(s)))), byte(len(s)))
		data = append(append(data, s...), 0)
	}
	for len(data)%4 != 0 {
		data = append(data, 0)
	}
	start := uint32(28 + 4*len(strs))
	pool := le.AppendUint16(nil, 1)
	pool = le.AppendUint16(pool, 28)
	pool = le.AppendUint32(pool, start+uint32(len(data)))
	for _, v := range []uint32{uint32(len(strs)), 0, 1 << 8, start, 0} {
		pool = le.AppendUint32(pool, v)
	}
	for _, o := range offs {
		pool = le.AppendUint32(pool, o)
	}
	pool = append(pool, data...)
	rm := le.AppendUint16(nil, 0x0180)
	rm = le.AppendUint16(rm, 8)
	rm = le.AppendUint32(rm, uint32(8+4*len(res)))
	for _, r := range res {
		rm = le.AppendUint32(rm, r)
	}
	body := append(append(pool, rm...), els...)
	out := le.AppendUint16(nil, 3)
	out = le.AppendUint16(out, 8)
	out = le.AppendUint32(out, uint32(8+len(body)))
	return append(out, body...)
}
