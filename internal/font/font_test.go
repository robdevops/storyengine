package font

import (
	"encoding/binary"
	"image"
	"image/color"
	"testing"
)

// squareFont is a TrueType font made for the tests: 1000 units to the
// em, its "A" a square 500 wide and 700 high on the baseline, advancing
// 600; no other character.
func squareFont() []byte {
	be := binary.BigEndian
	var glyph []byte
	for _, v := range []int16{1, 0, 0, 500, 700, 3, 0} { // contours, bbox, the contour's last point, no instructions
		glyph = be.AppendUint16(glyph, uint16(v))
	}
	glyph = append(glyph, 1, 1, 1, 1) // on the curve, x and y as words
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
	hmtx := []byte{0, 0, 0, 0, 2, 88, 0, 0} // .notdef 0, "A" 600
	loca := be.AppendUint32(be.AppendUint32(be.AppendUint32(nil, 0), 0), uint32(len(glyph)))
	// cmap: one Windows Unicode format 4 subtable, "A" and the end.
	var sub []byte
	for _, v := range []uint16{4, 32, 0, 4, 4, 1, 0, 'A', 0xffff, 0, 'A', 0xffff, 0xffff - 'A' + 2, 1, 0, 0} {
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

// TestDraw: a glyph drawn where its outline is, placed by its advance;
// a character no font has takes no room; the next font in the list
// draws what the first lacks.
func TestDraw(t *testing.T) {
	f, err := Parse(squareFont())
	if err != nil {
		t.Fatal(err)
	}
	if !f.Has('A') || f.Has('Z') {
		t.Error("the font's characters")
	}
	if a, d := f.Metrics(100); a != 80 || d != 20 {
		t.Errorf("metrics %v %v", a, d)
	}
	if w := Width([]*Font{f}, "AZA", 100); w != 120 {
		t.Errorf("width %v", w)
	}
	img := image.NewRGBA(image.Rect(0, 0, 140, 100))
	end := Draw(img, []*Font{f}, "AZA", 10, 90, 100, color.Black, img.Bounds())
	if end != 130 {
		t.Errorf("the end %v", end)
	}
	for _, c := range []struct {
		x, y int
		ink  bool
	}{{35, 55, true}, {11, 21, true}, {65, 55, false}, {95, 55, true}, {35, 15, false}, {35, 95, false}, {125, 55, false}} {
		if ink := img.RGBAAt(c.x, c.y).A == 255; ink != c.ink {
			t.Errorf("(%d, %d): ink %v", c.x, c.y, ink)
		}
	}
	sys := System()
	if sys == nil || !sys.Has('Z') {
		t.Fatal("no system font")
	}
	if sys.Name() != "Roboto-Regular" || f.Name() != "" {
		t.Errorf("names %q, %q", sys.Name(), f.Name())
	}
	img = image.NewRGBA(image.Rect(0, 0, 200, 100))
	Draw(img, []*Font{f, sys}, "AZ", 0, 80, 100, color.Black, img.Bounds())
	ink := 0
	for x := 70; x < 200; x++ {
		for y := range 100 {
			if img.RGBAAt(x, y).A > 128 {
				ink++
			}
		}
	}
	if ink < 200 {
		t.Errorf("the second font's Z: %d pixels", ink)
	}
	if _, err := Parse([]byte("not a font")); err != ErrFormat {
		t.Errorf("not a font: %v", err)
	}
}

// FuzzParse: no file, however damaged, makes the reader or the drawing
// panic.
func FuzzParse(f *testing.F) {
	f.Add(squareFont())
	f.Fuzz(func(t *testing.T, b []byte) {
		ft, err := Parse(b)
		if err != nil {
			return
		}
		img := image.NewRGBA(image.Rect(0, 0, 32, 32))
		Draw(img, []*Font{ft}, "AZ", 0, 24, 24, color.Black, img.Bounds())
	})
}
