// Package fonttest makes fonts for tests.
package fonttest

import "encoding/binary"

// Square is a TrueType font made for the tests: 1000 units to the em, its
// character r a square 500 wide and 700 high on the baseline, advancing
// 600; no other character. r is one of two bytes in UTF-16.
func Square(r uint16) []byte {
	be := binary.BigEndian
	var glyph []byte
	for _, v := range []int16{1, 0, 0, 500, 700, 3, 0} { // contours, bbox, the contour's last point, no instructions
		glyph = be.AppendUint16(glyph, uint16(v))
	}
	const onCurve = 1 // with 16-bit coordinates
	glyph = append(glyph, onCurve, onCurve, onCurve, onCurve)
	for _, v := range []int16{0, 500, 0, -500} {
		glyph = be.AppendUint16(glyph, uint16(v))
	}
	for _, v := range []int16{0, 0, 700, 0} {
		glyph = be.AppendUint16(glyph, uint16(v))
	}
	for len(glyph)%4 != 0 {
		glyph = append(glyph, 0)
	}
	head := make([]byte, 54)
	be.PutUint32(head, 0x00010000)
	be.PutUint16(head[18:], 1000)
	be.PutUint16(head[50:], 1) // long offsets
	hhea := make([]byte, 36)
	be.PutUint16(hhea[4:], 800)
	be.PutUint16(hhea[6:], uint16(0xffff-199)) // -200
	be.PutUint16(hhea[34:], 2)
	maxp := make([]byte, 6)
	be.PutUint32(maxp, 0x00005000)
	be.PutUint16(maxp[4:], 2)
	hmtx := []byte{0, 0, 0, 0, 2, 88, 0, 0} // .notdef 0, r 600
	loca := be.AppendUint32(be.AppendUint32(be.AppendUint32(nil, 0), 0), uint32(len(glyph)))
	// cmap: one Windows Unicode format 4 subtable, r and the end.
	var sub []byte
	for _, v := range []uint16{4, 32, 0, 4, 4, 1, 0, r, 0xffff, 0, r, 0xffff, 1 - r, 1, 0, 0} {
		sub = be.AppendUint16(sub, v)
	}
	cmap := be.AppendUint16(be.AppendUint16(nil, 0), 1)
	cmap = be.AppendUint16(be.AppendUint16(cmap, 3), 1)
	cmap = be.AppendUint32(cmap, 12)
	cmap = append(cmap, sub...)
	tables := []struct {
		tag  string
		data []byte
	}{{"cmap", cmap}, {"glyf", glyph}, {"head", head}, {"hhea", hhea}, {"hmtx", hmtx}, {"loca", loca}, {"maxp", maxp}}
	out := be.AppendUint32(nil, 0x00010000)
	out = be.AppendUint16(out, uint16(len(tables)))
	out = append(out, make([]byte, 6)...)
	off := 12 + 16*len(tables)
	var body []byte
	for _, t := range tables {
		out = append(out, t.tag...)
		out = be.AppendUint32(out, 0)
		out = be.AppendUint32(out, uint32(off+len(body)))
		out = be.AppendUint32(out, uint32(len(t.data)))
		body = append(body, t.data...)
		for len(body)%4 != 0 {
			body = append(body, 0)
		}
	}
	return append(out, body...)
}
