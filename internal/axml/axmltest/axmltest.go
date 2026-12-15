// Package axmltest writes binary AndroidManifest.xml files for tests.
package axmltest

import (
	"encoding/binary"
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
