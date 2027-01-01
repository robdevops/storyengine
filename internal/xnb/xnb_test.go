package xnb

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"strings"
	"testing"
)

const texReader = "Microsoft.Xna.Framework.Content.Texture2DReader"

// file describes an XNB file for the tests to write.
type file struct {
	version, flags byte
	readers        []string
	typ            int
	format, w, h   int
	levels         int
	data           []byte
	size           int // the data size stated; -1 for len(data)
}

// tex is a file holding one w by h texture in format, data as given.
func tex(format, w, h int, data []byte) file {
	return file{version: 5, flags: 0x40, readers: []string{texReader}, typ: 1,
		format: format, w: w, h: h, levels: 1, data: data, size: -1}
}

// uvarint appends n as a 7-bit encoded int.
func uvarint(b []byte, n int) []byte {
	for n >= 0x80 {
		b = append(b, byte(n)|0x80)
		n >>= 7
	}
	return append(b, byte(n))
}

// literals is src as one LZ4 block of literals only.
func literals(src []byte) []byte {
	n := len(src)
	out := []byte{byte(min(n, 15)) << 4}
	if n >= 15 {
		for n -= 15; n >= 255; n -= 255 {
			out = append(out, 255)
		}
		out = append(out, byte(n))
	}
	return append(out, src...)
}

// bytes writes f as an XNB file.
func (f file) bytes() []byte {
	var p []byte
	p = uvarint(p, len(f.readers))
	for _, r := range f.readers {
		p = uvarint(p, len(r))
		p = append(p, r...)
		p = binary.LittleEndian.AppendUint32(p, 0)
	}
	p = uvarint(p, 0)
	p = uvarint(p, f.typ)
	for _, v := range []int{f.format, f.w, f.h, f.levels} {
		p = binary.LittleEndian.AppendUint32(p, uint32(v))
	}
	for range f.levels {
		size := f.size
		if size < 0 {
			size = len(f.data)
		}
		p = binary.LittleEndian.AppendUint32(p, uint32(size))
		p = append(p, f.data...)
	}
	b := []byte{'X', 'N', 'B', 'a', f.version, f.flags, 0, 0, 0, 0}
	if f.flags&0xc0 != 0 {
		b = binary.LittleEndian.AppendUint32(b, uint32(len(p)))
		p = literals(p)
	}
	b = append(b, p...)
	binary.LittleEndian.PutUint32(b[6:], uint32(len(b)))
	return b
}

// colorData is the Color data of a 2 by 2 texture, premultiplied.
var colorData = []byte{
	255, 0, 0, 255, 0, 255, 0, 255,
	100, 50, 0, 128, 0, 0, 0, 0,
}

func TestDecodeColor(t *testing.T) {
	for name, f := range map[string]file{
		"lz4":          tex(0, 2, 2, colorData),
		"uncompressed": func() file { f := tex(0, 2, 2, colorData); f.flags = 0; return f }(),
		"version 4":    func() file { f := tex(0, 2, 2, colorData); f.version = 4; return f }(),
		"hidef":        func() file { f := tex(0, 2, 2, colorData); f.flags |= 1; return f }(),
		"two levels":   func() file { f := tex(0, 2, 2, colorData); f.levels = 2; return f }(),
		"more readers": func() file {
			f := tex(0, 2, 2, colorData)
			f.readers = append(f.readers, "Bob.ListReader")
			return f
		}(),
	} {
		img, err := Decode(f.bytes())
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if img.Rect != image.Rect(0, 0, 2, 2) || !bytes.Equal(img.Pix, colorData) {
			t.Errorf("%s: %v %v", name, img.Rect, img.Pix)
		}
		if w, h, err := Header(f.bytes()); w != 2 || h != 2 || err != nil {
			t.Errorf("%s: header %d %d %v", name, w, h, err)
		}
	}
}

func TestDecode4444(t *testing.T) {
	// a=15 r=8 g=4 b=12; a=8 r=8 g=0 b=1; a=0; a=15 r=15 g=15 b=15
	vs := []uint16{0xf84c, 0x8801, 0x0000, 0xffff}
	var data []byte
	for _, v := range vs {
		data = binary.LittleEndian.AppendUint16(data, v)
	}
	img, err := Decode(tex(3, 2, 2, data).bytes())
	if err != nil {
		t.Fatal(err)
	}
	want := []byte{
		136, 68, 204, 255, 136, 0, 17, 136,
		0, 0, 0, 0, 255, 255, 255, 255,
	}
	if !bytes.Equal(img.Pix, want) {
		t.Fatalf("%v", img.Pix)
	}
	if c := img.RGBAAt(1, 0); c != (color.RGBA{136, 0, 17, 136}) {
		t.Fatalf("%v", c)
	}
}

// TestDecodePVRTC: an iPhone app's picture, of blocks each of one color,
// in Z order, its rows from the top; no color is above its alpha.
func TestDecodePVRTC(t *testing.T) {
	const side = 16
	// of 5 bits a color, both colors of a block the same: solid red, solid blue, and white of an alpha of 6 of 15
	red, blue, faint := uint32(0xfc00fc00), uint32(0x801f803e), uint32(0x3fff3ffe)
	data := make([]byte, 0, side*side/2)
	for i := range 16 { // the first 4 of the order are the top left's, the next 4 the bottom left's, then the right's
		c := []uint32{red, blue, faint, faint}[i/4]
		data = binary.LittleEndian.AppendUint32(data, 0)
		data = binary.LittleEndian.AppendUint32(data, c)
	}
	b := tex(53, side, side, data).bytes()
	if w, h, err := Header(b); w != side || h != side || err != nil {
		t.Errorf("header %dx%d, %v", w, h, err)
	}
	img, err := Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	if c := img.RGBAAt(4, 4); c.R < 240 || c.G > 8 || c.B > 8 || c.A != 255 {
		t.Errorf("top left %v", c)
	}
	if c := img.RGBAAt(4, 12); c.B < 240 || c.R > 8 || c.G > 8 || c.A != 255 {
		t.Errorf("bottom left %v", c)
	}
	if c := img.RGBAAt(12, 8); c.A < 80 || c.A > 120 || c.R != c.A || c.G != c.A {
		t.Errorf("right %v", c)
	}
	if _, err := Decode(tex(53, 8192, 8192, nil).bytes()); !errors.Is(err, ErrTooLarge) {
		t.Errorf("8192x8192: %v", err)
	}
	for name, f := range map[string]file{
		"short":          tex(53, side, side, data[8:]),
		"sides":          tex(53, side, side/2, data[:64]),
		"no power of 2":  tex(53, 12, 12, data[:72]),
		"the data of 16": tex(53, side, side, make([]byte, side*side*2)),
	} {
		if _, err := Decode(f.bytes()); !errors.Is(err, ErrFormat) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestDecodeRefused(t *testing.T) {
	good := tex(0, 2, 2, colorData)
	with := func(change func(*file)) []byte { f := good; change(&f); return f.bytes() }
	big := append([]byte("XNBa\x05\x40"), make([]byte, 8)...)
	binary.LittleEndian.PutUint32(big[6:], 14)
	binary.LittleEndian.PutUint32(big[10:], 64<<20+1)
	for name, c := range map[string]struct {
		b   []byte
		err error
	}{
		"lzx":         {with(func(f *file) { f.flags = 0x80 }), ErrLZX},
		"lzx hidef":   {with(func(f *file) { f.flags = 0x81 }), ErrLZX},
		"both":        {with(func(f *file) { f.flags = 0xc0 }), ErrFormat},
		"other bits":  {with(func(f *file) { f.flags = 0x42 }), ErrFormat},
		"version 6":   {with(func(f *file) { f.version = 6 }), ErrFormat},
		"magic":       {append([]byte("XNC"), good.bytes()[3:]...), ErrFormat},
		"dxt1":        {with(func(f *file) { f.format = 4 }), ErrSurface},
		"dxt3":        {with(func(f *file) { f.format = 5 }), ErrSurface},
		"dxt5":        {with(func(f *file) { f.format = 6 }), ErrSurface},
		"reader":      {with(func(f *file) { f.readers = []string{"Alice.SoundEffectReader"} }), ErrNotTexture},
		"second":      {with(func(f *file) { f.readers = []string{"Alice.SpriteFontReader", texReader} }), ErrNotTexture},
		"type id":     {with(func(f *file) { f.typ = 0 }), ErrNotTexture},
		"no readers":  {with(func(f *file) { f.readers = nil }), ErrFormat},
		"no levels":   {with(func(f *file) { f.levels = 0 }), ErrFormat},
		"zero width":  {with(func(f *file) { f.w = 0 }), ErrFormat},
		"negative":    {with(func(f *file) { f.h = -2 }), ErrFormat},
		"data size":   {with(func(f *file) { f.size = 15 }), ErrFormat},
		"short data":  {with(func(f *file) { f.data = f.data[:12] }), ErrFormat},
		"wide":        {with(func(f *file) { f.w = MaxSide + 1 }), ErrTooLarge},
		"tall":        {with(func(f *file) { f.h = MaxSide + 1 }), ErrTooLarge},
		"huge":        {big, ErrTooLarge},
		"empty":       {nil, ErrFormat},
		"stated size": {func() []byte { b := good.bytes(); return b[:len(b)-1] }(), ErrFormat},
	} {
		if _, err := Decode(c.b); !errors.Is(err, c.err) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, f := range map[string]file{"lz4": good, "uncompressed": func() file { f := good; f.flags = 0; return f }()} {
		b := f.bytes()
		for n := range len(b) {
			cut := append([]byte(nil), b[:n]...)
			if n >= 10 {
				binary.LittleEndian.PutUint32(cut[6:], uint32(n))
			}
			if _, err := Decode(cut); !errors.Is(err, ErrFormat) {
				t.Errorf("%s cut at %d: %v", name, n, err)
			}
		}
	}
}

func TestHeader(t *testing.T) {
	f := tex(0, 300, 200, make([]byte, 300*200*4))
	if w, h, err := Header(f.bytes()); w != 300 || h != 200 || err != nil {
		t.Fatalf("%d %d %v", w, h, err)
	}
	// reader names longer than the first part decoded
	f.readers = append(f.readers, strings.Repeat("Alice", 2000))
	if w, h, err := Header(f.bytes()); w != 300 || h != 200 || err != nil {
		t.Fatalf("long names: %d %d %v", w, h, err)
	}
	// only the dimensions are read: data cut short goes unnoticed
	f = tex(3, 4, 8, nil)
	if w, h, err := Header(f.bytes()); w != 4 || h != 8 || err != nil {
		t.Fatalf("no data: %d %d %v", w, h, err)
	}
	f.format = 4
	if _, _, err := Header(f.bytes()); !errors.Is(err, ErrSurface) {
		t.Fatal(err)
	}
	f.format, f.w = 0, MaxSide+1
	if _, _, err := Header(f.bytes()); !errors.Is(err, ErrTooLarge) {
		t.Fatal(err)
	}
	f.flags = 0x80
	if _, _, err := Header(f.bytes()); !errors.Is(err, ErrLZX) {
		t.Fatal(err)
	}
}

// rect is a w by h picture of transparent pixels, with c filling r.
func rect(w, h int, r image.Rectangle, c color.RGBA) *image.RGBA {
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			m.SetRGBA(x, y, c)
		}
	}
	return m
}

func TestCrop(t *testing.T) {
	red := color.RGBA{200, 0, 0, 255}
	m := rect(64, 64, image.Rect(10, 5, 30, 35), red)
	c := Crop(m)
	if c.Bounds().Dx() != 20 || c.Bounds().Dy() != 30 || c.At(c.Bounds().Min.X, c.Bounds().Min.Y) != red {
		t.Fatalf("%v", c.Bounds())
	}
	// faint pixels count
	m.SetRGBA(63, 63, color.RGBA{A: 1})
	if c := Crop(m); c.Bounds() != image.Rect(10, 5, 64, 64) {
		t.Fatalf("faint: %v", c.Bounds())
	}
	// not RGBA
	n := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	n.SetNRGBA(3, 4, color.NRGBA{1, 2, 3, 40})
	n.SetNRGBA(7, 4, color.NRGBA{1, 2, 3, 40})
	if c := Crop(n); c.Bounds() != image.Rect(3, 4, 8, 5) {
		t.Fatalf("nrgba: %v", c.Bounds())
	}
	clear := image.NewRGBA(image.Rect(0, 0, 8, 8))
	if c := Crop(clear); c != image.Image(clear) {
		t.Fatal("a transparent picture was changed")
	}
}

// layers are a picture with see-through parts, on a 64 by 64 canvas,
// whose box is 30 by 40, and an opaque one under it of 40 by 20.
func layers() (over, under *image.RGBA) {
	blue, green := color.RGBA{0, 0, 255, 255}, color.RGBA{0, 200, 0, 255}
	over = rect(64, 64, image.Rect(2, 3, 32, 43), blue)
	for y := 13; y < 33; y++ { // a window through it
		for x := 2; x < 32; x++ {
			over.SetRGBA(x, y, color.RGBA{})
		}
	}
	under = rect(40, 20, image.Rect(0, 0, 40, 20), green)
	return over, under
}

func TestCompose(t *testing.T) {
	over, under := layers()
	for _, order := range [][]*image.RGBA{{over, under}, {under, over}} {
		img, top := Compose(order, 1)
		if order[top] != over {
			t.Fatalf("top %d", top)
		}
		if img.Bounds().Dx() != 30 || img.Bounds().Dy() != 40 {
			t.Fatalf("%v", img.Bounds())
		}
		b := img.Bounds()
		if c := img.At(b.Min.X, b.Min.Y); c != (color.RGBA{0, 0, 255, 255}) {
			t.Errorf("top layer: %v", c)
		}
		// through the window, the layer under it, scaled to cover
		for _, p := range []image.Point{{0, 15}, {15, 20}, {29, 29}} {
			if c := img.At(b.Min.X+p.X, b.Min.Y+p.Y); c != (color.RGBA{0, 200, 0, 255}) {
				t.Errorf("under at %v: %v", p, c)
			}
		}
	}
	// scaled down under the window: black shows at its edge
	img, _ := Compose([]*image.RGBA{over, under}, 0.25)
	b := img.Bounds()
	if c := img.At(b.Min.X, b.Min.Y+15); c != (color.RGBA{0, 0, 0, 255}) {
		t.Errorf("edge: %v", c)
	}
	if c := img.At(b.Min.X+15, b.Min.Y+20); c != (color.RGBA{0, 200, 0, 255}) {
		t.Errorf("centre: %v", c)
	}
	// both opaque, or both see-through: undecided, the first is on top
	other := rect(10, 10, image.Rect(0, 0, 10, 10), color.RGBA{255, 0, 0, 255})
	if img, top := Compose([]*image.RGBA{other, under}, 1); top != 0 || img.Bounds().Dx() != 10 {
		t.Errorf("opaque: %d %v", top, img.Bounds())
	}
	if _, top := Compose([]*image.RGBA{under, over, over}, 1); top != 0 {
		t.Errorf("two see-through: %d", top)
	}
	// a fully transparent layer is never on top, nor sets the size
	clear := image.NewRGBA(image.Rect(0, 0, 50, 50))
	for _, order := range [][]*image.RGBA{{other, clear}, {clear, other}} {
		img, top := Compose(order, 1)
		if order[top] != other || img.Bounds().Dx() != 10 || img.Bounds().Dy() != 10 {
			t.Errorf("clear: %d %v", top, img.Bounds())
		}
		if c := img.At(img.Bounds().Min.X+5, img.Bounds().Min.Y+5); c != (color.RGBA{255, 0, 0, 255}) {
			t.Errorf("clear: %v", c)
		}
	}
	if img, top := Compose([]*image.RGBA{clear, over, under}, 1); top != 1 || img.Bounds().Dx() != 30 {
		t.Errorf("clear with see-through: %d %v", top, img.Bounds())
	}
	if img, top := Compose([]*image.RGBA{over}, 1); top != 0 || img.Bounds().Dx() != 30 {
		t.Errorf("one: %d %v", top, img.Bounds())
	}
	if img, top := Compose(nil, 1); img != nil || top != -1 {
		t.Errorf("none: %v %d", img, top)
	}
}

// lz4File is an XNB file whose payload p is held in the LZ4 block blk.
func lz4File(p, blk []byte) []byte {
	b := []byte{'X', 'N', 'B', 'a', 5, 0x40, 0, 0, 0, 0}
	b = binary.LittleEndian.AppendUint32(b, uint32(len(p)))
	b = append(b, blk...)
	binary.LittleEndian.PutUint32(b[6:], uint32(len(b)))
	return b
}

func TestTooLargeUncompressed(t *testing.T) {
	b := make([]byte, 10+MaxPayload+1)
	copy(b, "XNBa\x05\x00")
	binary.LittleEndian.PutUint32(b[6:], uint32(len(b)))
	if _, err := Decode(b); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("decode: %v", err)
	}
	if _, _, err := Header(b); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("header: %v", err)
	}
}

func TestHeaderPrefixOnly(t *testing.T) {
	f := tex(0, 64, 64, make([]byte, 64*64*4))
	f.flags = 0
	p := f.bytes()[10:]
	// the first 5000 bytes as literals, then a match at offset 0, which
	// is damage: only a decoder reading past the first 4096 bytes sees it
	const n = 5000
	blk := []byte{0xf0}
	for m := n - 15; ; m -= 255 {
		if m < 255 {
			blk = append(blk, byte(m))
			break
		}
		blk = append(blk, 255)
	}
	blk = append(blk, p[:n]...)
	blk = append(blk, 0, 0, 0x10, 'B')
	b := lz4File(p, blk)
	if w, h, err := Header(b); w != 64 || h != 64 || err != nil {
		t.Fatalf("header: %d %d %v", w, h, err)
	}
	if _, err := Decode(b); !errors.Is(err, ErrFormat) {
		t.Fatalf("decode: %v", err)
	}
}

func TestHeaderManyReaders(t *testing.T) {
	// more readers than the first 4096 bytes could hold: Header must
	// read further, as Decode does
	f := tex(0, 2, 2, colorData)
	for range 5000 {
		f.readers = append(f.readers, "B")
	}
	if _, err := Decode(f.bytes()); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if w, h, err := Header(f.bytes()); w != 2 || h != 2 || err != nil {
		t.Fatalf("header: %d %d %v", w, h, err)
	}
}

func FuzzDecode(f *testing.F) {
	data4444 := make([]byte, 2*2*2)
	for _, x := range []file{tex(0, 2, 2, colorData), tex(3, 2, 2, data4444)} {
		f.Add(x.bytes())
		x.flags = 0
		f.Add(x.bytes())
	}
	known := []error{ErrFormat, ErrLZX, ErrNotTexture, ErrSurface, ErrTooLarge}
	ours := func(err error) bool {
		for _, e := range known {
			if errors.Is(err, e) {
				return true
			}
		}
		return false
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		img, err := Decode(b)
		if err != nil && !ours(err) {
			t.Fatalf("decode: %v", err)
		}
		if err == nil && (img == nil || len(img.Pix) != 4*img.Rect.Dx()*img.Rect.Dy()) {
			t.Fatalf("decode: bad picture")
		}
		if _, _, err := Header(b); err != nil && !ours(err) {
			t.Fatalf("header: %v", err)
		}
	})
}
