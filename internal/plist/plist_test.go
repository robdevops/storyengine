package plist

import (
	"bytes"
	"encoding/binary"
	"maps"
	"testing"
	"unicode/utf16"
)

// binaryList is the bplist00 of a dictionary of strings, key then value,
// those not ASCII in UTF-16.
func binaryList(kv ...string) []byte {
	b := []byte("bplist00")
	var at []int
	size := func(kind byte, n int) []byte {
		if n < 15 {
			return []byte{kind | byte(n)}
		}
		return []byte{kind | 15, 0x10, byte(n)}
	}
	at = append(at, len(b))
	b = append(b, size(0xd0, len(kv)/2)...)
	for from := range 2 {
		for i := from; i < len(kv); i += 2 {
			b = append(b, byte(i+1))
		}
	}
	for _, s := range kv {
		at = append(at, len(b))
		u := utf16.Encode([]rune(s))
		if len(u) == len(s) {
			b = append(append(b, size(0x50, len(s))...), s...)
			continue
		}
		b = append(b, size(0x60, len(u))...)
		for _, c := range u {
			b = binary.BigEndian.AppendUint16(b, c)
		}
	}
	table := len(b)
	for _, a := range at {
		b = binary.BigEndian.AppendUint16(b, uint16(a))
	}
	b = append(b, 0, 0, 0, 0, 0, 0, 2, 1)
	b = binary.BigEndian.AppendUint64(b, uint64(len(at)))
	b = binary.BigEndian.AppendUint64(b, 0)
	return binary.BigEndian.AppendUint64(b, uint64(table))
}

// TestStrings: the strings of a list's top dictionary, in each of the
// forms an app's lists have.
func TestStrings(t *testing.T) {
	want := map[string]string{"Name": "Alice & Bob", "Place": "Teich “ü”, the long way round"}
	xml := `<?xml version="1.0" encoding="UTF-8"?><!DOCTYPE plist PUBLIC "x" "y"><plist version="1.0"><dict>
<key>Name</key><string>Alice &amp; Bob</string><key>Kinds</key><array><string>no</string><dict><key>Name</key><string>Carol</string></dict></array>
<key>On</key><true/><key>Place</key><string>Teich “ü”, the long way round</string></dict></plist>`
	old := "/* the names */\n\"Name\" = \"Alice & Bob\";\n// more\nPlace = \"Teich “ü”, the long way round\";\n"
	for name, b := range map[string][]byte{
		"xml": []byte(xml), "old": []byte(old),
		"binary": binaryList("Name", want["Name"], "Place", want["Place"]),
	} {
		got, err := Strings(b)
		if err != nil || !maps.Equal(got, want) {
			t.Errorf("%s: %q, %v", name, got, err)
		}
	}
}

// TestStringsRepeated: a small list whose every key and value is the same
// long string is refused, not read till its end.
func TestStringsRepeated(t *testing.T) {
	const n, chars = 200, 100_000
	b := append([]byte("bplist00"), 0xdf, 0x10, n)
	b = append(b, bytes.Repeat([]byte{1}, 2*n)...)
	long := len(b)
	b = binary.BigEndian.AppendUint32(append(b, 0x6f, 0x12), chars)
	b = append(b, bytes.Repeat([]byte{0, 'a'}, chars)...)
	table := len(b)
	b = binary.BigEndian.AppendUint16(binary.BigEndian.AppendUint16(b, 8), uint16(long))
	b = append(b, 0, 0, 0, 0, 0, 0, 2, 1)
	for _, x := range []int{2, 0, table} {
		b = binary.BigEndian.AppendUint64(b, uint64(x))
	}
	if got, err := Strings(b); err == nil {
		t.Errorf("%d strings", len(got))
	}
}

// TestStringsDamaged: a list cut short or changed anywhere gives no
// panic and doesn't hang.
func TestStringsDamaged(t *testing.T) {
	whole := binaryList("Name", "Alice", "Place", "Teich ü")
	for i := range whole {
		Strings(whole[:i])
		for _, x := range []byte{0, 0xff, 0xdf, 0x13} {
			b := bytes.Clone(whole)
			b[i] = x
			Strings(b)
		}
	}
	if _, err := Strings([]byte("neither")); err == nil {
		t.Error("no error")
	}
}
