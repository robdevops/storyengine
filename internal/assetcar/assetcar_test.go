package assetcar

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"slices"
	"testing"

	"github.com/robdevops/storyengine/internal/assetcar/cartest"
)

var le = binary.LittleEndian

// dots is a picture of w by h pixels, each its own colour, some clear.
func dots(w, h int) *image.RGBA {
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			a := uint8(255 - 60*(x%3))
			m.SetRGBA(x, y, color.RGBA{uint8(x*9) % a, uint8(y*7) % a, uint8(x+y) % a, a})
		}
	}
	return m
}

func open(t *testing.T, ps ...cartest.Picture) *Catalog {
	t.Helper()
	c, err := Read(cartest.Catalog(ps...))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// same checks that c's picture called name is want.
func same(t *testing.T, c *Catalog, name string, want *image.RGBA) {
	t.Helper()
	m, err := c.Image(name)
	if err != nil {
		t.Errorf("%s: %v", name, err)
		return
	}
	if g, ok := m.(*image.RGBA); !ok || g.Rect != want.Rect || !bytes.Equal(g.Pix, want.Pix) {
		t.Errorf("%s: %v differs", name, m.Bounds())
	}
	if !c.CanRead(name) {
		t.Errorf("%s: said not to be read", name)
	}
}

// literally is b as LZVN codes, all bytes of their own.
func literally(b []byte) []byte {
	var out []byte
	for part := range slices.Chunk(b, 271) {
		if len(part) < 16 {
			out = append(out, 0xe0|byte(len(part)))
		} else {
			out = append(out, 0xe0, byte(len(part)-16))
		}
		out = append(out, part...)
	}
	return append(out, 6, 0, 0, 0, 0, 0, 0, 0)
}

// stored is b as LZFSE blocks: half as it is, half of LZVN codes.
func stored(b []byte) []byte {
	half := len(b) / 2
	out := append(le.AppendUint32([]byte("bvx-"), uint32(half)), b[:half]...)
	codes := literally(b[half:])
	out = le.AppendUint32(le.AppendUint32(append(out, "bvxn"...), uint32(len(b)-half)), uint32(len(codes)))
	return append(append(out, codes...), "bvx$"...)
}

// deep is the pixels px, 4 bytes each, w in a row and of so many rows, in
// deepmap compression, all one piece packed by pack: in the second form,
// or in the first.
func deep(px []byte, w, rows int, second bool, pack func([]byte) []byte) []byte {
	b := append(make([]byte, 16), "dmap\x03\x01\x0a\x04"...)
	if second {
		copy(b[16:], "dmp2")
		b = le.AppendUint16(le.AppendUint16(b, uint16(w)), uint16(rows))
	}
	d := pack(px)
	b = append(le.AppendUint32(b, uint32(len(d))), d...)
	le.PutUint64(b[8:], uint64(len(b)-16))
	return b
}

// colours is a palette of n colours, and m drawn in the first of them.
func colours(n, w, h int) (packed []byte, m *image.RGBA) {
	b := append(le.AppendUint32(nil, 0xcafef00d), 1, 0, 0, 0)
	b = le.AppendUint16(b, uint16(n))
	at := func(i int) color.RGBA { return color.RGBA{uint8(i), uint8(i >> 8), 7, 255} }
	for i := range n {
		c := at(i)
		b = append(b, c.B, c.G, c.R, c.A)
	}
	m = image.NewRGBA(image.Rect(0, 0, w, h))
	numbers := make([]int, w*h)
	for i := range numbers {
		numbers[i] = 5 * i % n
		m.SetRGBA(i%w, i/w, at(numbers[i]))
	}
	for i := range numbers {
		switch {
		case n > 256:
			b = le.AppendUint16(b, uint16(numbers[i]))
		case i^1 < len(numbers):
			b = append(b, byte(numbers[i^1]))
		default:
			b = append(b, byte(numbers[i]))
		}
	}
	return stored(b), m
}

// TestKinds: a picture kept in each way that is read is, its pixels
// exact, and one in another way is told apart by its error.
func TestKinds(t *testing.T) {
	m := dots(7, 5)
	px := cartest.Pixels(m)
	of := func(name string, kind Compression, d []byte) cartest.Picture {
		return cartest.Picture{Name: name, Width: 7, Height: 5, Kind: uint32(kind), Data: d}
	}
	var runs []byte // each row's first pixel twice said as a run, the rest their own
	flat := image.NewRGBA(m.Rect)
	copy(flat.Pix, m.Pix)
	head := le.AppendUint32(le.AppendUint32(le.AppendUint32(nil, 0), 7), 5)
	for y := range 5 {
		flat.SetRGBA(1, y, flat.RGBAAt(0, y))
		head = le.AppendUint32(head, uint32(12+4*5+len(runs)))
		row := px[y*28:][:28]
		runs = append(le.AppendUint32(runs, 1<<31|2), row[:4]...)
		runs = append(le.AppendUint32(runs, 5), row[8:]...)
	}
	blocks := func(b []byte) (out []byte) { // three rows, then two
		for _, rows := range [][]byte{b[:3*28], b[3*28:]} {
			d := literally(rows)
			out = append(out, "KCBC\x00\x00\x00\x00\x00\x00\x00\x00"...)
			out = append(le.AppendUint32(le.AppendUint32(out, uint32(len(rows)/28)), uint32(len(d))), d...)
		}
		return out
	}
	wide := make([]byte, 5*40)
	for y := range 5 {
		copy(wide[y*40:], px[y*28:][:28])
	}
	strided := of("strided", Raw, wide)
	strided.Stride = 40
	few, fewM := colours(9, 7, 5)
	many, manyM := colours(300, 40, 9)
	grey := cartest.Picture{Name: "grey", Width: 2, Height: 1, Format: "GA8 ", Data: []byte{9, 255, 200, 100}}
	greyM := image.NewRGBA(image.Rect(0, 0, 2, 1))
	copy(greyM.Pix, []byte{9, 9, 9, 255, 100, 100, 100, 100})
	var file bytes.Buffer
	jpeg.Encode(&file, dots(16, 8), nil)
	photo := cartest.Picture{Name: "photo", Format: "JPEG", Whole: append([]byte("DWAR\x00\x00\x00\x00\x00\x00\x00\x00"), file.Bytes()...)}
	c := open(t, of("raw", Raw, px), of("rle", RLE, append(head, runs...)), of("lzvn", LZVN, literally(px)), of("lzfse", LZFSE, stored(px)),
		of("blocks", LZVN, blocks(px)), strided, of("few", Palette, few), cartest.Picture{Name: "many", Width: 40, Height: 9, Kind: uint32(Palette), Data: many},
		grey, photo, of("deep", Deepmap2, px), of("tiles", Deepmap, deep(px, 7, 5, false, literally)), of("rows", Deepmap2, deep(px, 7, 5, true, stored)),
		cartest.Picture{Name: "colour", Whole: []byte("RLOC")}, of("short", Raw, px[:50]))
	for name, want := range map[string]*image.RGBA{"raw": m, "rle": flat, "lzvn": m, "lzfse": m, "blocks": m, "strided": m, "tiles": m, "rows": m, "few": fewM, "many": manyM, "grey": greyM} {
		same(t, c, name, want)
	}
	if p, err := c.Image("photo"); err != nil || p.Bounds().Dx() != 16 || !c.CanRead("photo") {
		t.Errorf("photo: %v", err)
	}
	for name, want := range map[string]error{"deep": ErrDamaged, "colour": ErrFormat, "nobody": ErrFormat, "short": ErrDamaged} {
		if _, err := c.Image(name); !errors.Is(err, want) {
			t.Errorf("%s: %v, want %v", name, err, want)
		}
		if rs := c.Named(name); len(rs) > 0 {
			if m, err := rs[0].Image(); m != nil || err == nil {
				t.Errorf("%s: a picture %v, %v", name, m, err)
			}
		}
		if want == ErrFormat && c.CanRead(name) {
			t.Errorf("%s: said to be read", name)
		}
	}
	if got := c.Named("deep")[0].Compression.String(); got != "deepmap2" {
		t.Errorf("kind %q", got)
	}
	want := []string{"blocks", "colour", "deep", "few", "grey", "lzfse", "lzvn", "many", "photo", "raw", "rle", "rows", "short", "strided", "tiles"}
	if got := c.Names(); !slices.Equal(got, want) {
		t.Errorf("names %q", got)
	}
}

// TestBest: of a name's renditions the phone's, or any device's, of the
// largest scale is its picture, the plain one first; one that can't be
// read gives way to the next.
func TestBest(t *testing.T) {
	at := func(name string, w, scale int, idiom, look uint16) cartest.Picture {
		p := cartest.Raw(name, dots(w, 2))
		p.Scale, p.Idiom, p.Look = scale, idiom, look
		return p
	}
	deep := at("bob", 6, 3, 0, 0)
	deep.Kind = uint32(Deepmap)
	c := open(t, at("alice", 1, 1, 0, 0), at("alice", 9, 3, 2, 0), at("alice", 4, 2, 1, 1), at("alice", 3, 2, 1, 0), at("bob", 2, 1, 0, 0), deep)
	for name, width := range map[string]int{"alice": 3, "bob": 2} {
		same(t, c, name, dots(width, 2))
	}
	var got []int
	for _, r := range c.Named("alice") {
		got = append(got, r.Width)
	}
	if !slices.Equal(got, []int{3, 4, 1, 9}) {
		t.Errorf("order %v", got)
	}
	if r := c.Named("alice")[0]; r.Scale != 2 || r.Idiom != Phone || r.File != "alice.png" || r.Format != "ARGB" {
		t.Errorf("rendition %+v", r)
	}
}

// TestLinked: a picture that is a part of one packed of several is cut
// from it, measured from its bottom left, as a stretched one's slices
// are; one whose place is past it, or of none, is damaged.
func TestLinked(t *testing.T) {
	atlas := cartest.Raw("", dots(9, 8))
	atlas.Layout = layoutAtlas
	part := func(name string, r image.Rectangle, of int) cartest.Picture {
		return cartest.Picture{Name: name, Width: r.Dx(), Height: r.Dy(), Layout: layoutLink, Part: &r, Of: of}
	}
	button := cartest.Raw("button", dots(6, 5))
	button.Slices = []image.Rectangle{image.Rect(0, 0, 2, 1), image.Rect(4, 1, 6, 5), image.Rect(0, 0, 60, 1)}
	c := open(t, atlas,
		part("alice", image.Rect(1, 0, 5, 3), 0),
		part("bob", image.Rect(0, 5, 9, 8), 0),
		part("past", image.Rect(4, 4, 12, 6), 0),
		part("loop", image.Rect(1, 1, 4, 5), 4),
		button)
	cut := func(r image.Rectangle) *image.RGBA {
		out := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
		for y := range r.Dy() {
			for x := range r.Dx() {
				out.SetRGBA(x, y, dots(9, 8).RGBAAt(r.Min.X+x, r.Min.Y+y))
			}
		}
		return out
	}
	same(t, c, "alice", cut(image.Rect(1, 5, 5, 8)))
	same(t, c, "bob", cut(image.Rect(0, 0, 9, 3)))
	for _, n := range []string{"past", "loop"} {
		if _, err := c.Image(n); !errors.Is(err, ErrDamaged) {
			t.Errorf("%s: %v", n, err)
		}
	}
	if got := c.Named("button")[0].Slices; !slices.Equal(got, []image.Rectangle{image.Rect(0, 4, 2, 5), image.Rect(4, 0, 6, 4)}) {
		t.Errorf("slices %v", got)
	}
}

// TestDamaged: a file that is no catalog, or one cut short, or whose
// pages go round, is refused.
func TestDamaged(t *testing.T) {
	good := cartest.Catalog(cartest.Raw("alice", dots(3, 2)), cartest.Raw("bob", dots(3, 2)))
	round := slices.Clone(good)
	page := bytes.Index(round, []byte{0, 1, 0, 1}) // the last page, its next made itself
	for i := range uint32(64) {
		b := slices.Clone(round)
		binary.BigEndian.PutUint32(b[page+4:], i)
		Read(b)
	}
	for name, b := range map[string][]byte{"nothing": nil, "text": []byte("Alice waves to Bob, who waves back."), "cut": good[:len(good)-9], "head": good[:40]} {
		if _, err := Read(b); !errors.Is(err, ErrCatalog) {
			t.Errorf("%s: %v", name, err)
		}
	}
	big := cartest.Raw("big", dots(1, 1))
	big.Width, big.Height = 1<<14, 1<<13
	c := open(t, big)
	if _, err := c.Image("big"); !errors.Is(err, ErrDamaged) || c.Named("big")[0].Compression != Unreadable {
		t.Errorf("a picture too large: %v", err)
	}
}

// FuzzRead: no file makes reading it or a picture of it panic or hang.
func FuzzRead(f *testing.F) {
	px := cartest.Pixels(dots(7, 5))
	few, _ := colours(9, 7, 5)
	atlas := cartest.Raw("", dots(9, 8))
	r := image.Rect(1, 1, 4, 4)
	f.Add(cartest.Catalog(cartest.Raw("raw", dots(7, 5)), cartest.Picture{Name: "lzvn", Width: 7, Height: 5, Kind: uint32(LZVN), Data: literally(px)},
		cartest.Picture{Name: "lzfse", Width: 7, Height: 5, Kind: uint32(LZFSE), Data: stored(px)}, cartest.Picture{Name: "few", Width: 7, Height: 5, Kind: uint32(Palette), Data: few},
		cartest.Picture{Name: "tiles", Width: 7, Height: 5, Kind: uint32(Deepmap), Data: deep(px, 7, 5, false, literally)},
		cartest.Picture{Name: "rows", Width: 7, Height: 5, Kind: uint32(Deepmap2), Data: deep(px, 7, 5, true, stored)}))
	f.Add(cartest.Catalog(atlas, cartest.Picture{Name: "part", Layout: layoutLink, Part: &r}))
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) > 1<<16 {
			return
		}
		c, err := Read(b)
		if err != nil {
			return
		}
		pixels := 0
		for _, r := range c.Renditions {
			if pixels += r.Width * r.Height; pixels > 1<<20 {
				return
			}
			if m, err := r.Image(); (m == nil) == (err == nil) {
				t.Fatalf("picture %v, error %v", m, err)
			}
		}
	})
}
