package crunch_test

import (
	"bytes"
	"errors"
	"image"
	"math/rand/v2"
	"testing"

	"github.com/robdevops/storyengine/internal/crunch"
	"github.com/robdevops/storyengine/internal/crunch/crunchtest"
)

// Colors of 565.
const (
	red   = 0xF800
	lime  = 0x07E0
	blue  = 0x001F
	white = 0xFFFF
	black = 0x0000
)

// px is the pixel at x, y.
func px(m *image.NRGBA, x, y int) [4]uint8 {
	i := m.PixOffset(x, y)
	return [4]uint8{m.Pix[i], m.Pix[i+1], m.Pix[i+2], m.Pix[i+3]}
}

// asBlock is a texture of one 4 by 4 block, flipped back so that its
// rows are as the block has them.
func asBlock(t *testing.T, format int, data []byte) *image.NRGBA {
	t.Helper()
	m, err := crunch.Texture(format, 4, 4, data)
	if err != nil {
		t.Fatal(err)
	}
	return flipped(m)
}

func flipped(m *image.NRGBA) *image.NRGBA {
	out := image.NewNRGBA(m.Rect)
	h := m.Rect.Dy()
	for y := range h {
		copy(out.Pix[y*out.Stride:(y+1)*out.Stride], m.Pix[(h-1-y)*m.Stride:])
	}
	return out
}

func TestDXT1(t *testing.T) {
	for _, tc := range []struct {
		name   string
		c0, c1 uint16
		want   [4][4]uint8
	}{
		{"four colors", red, blue, [4][4]uint8{{255, 0, 0, 255}, {0, 0, 255, 255}, {170, 0, 85, 255}, {85, 0, 170, 255}}},
		{"three and clear", blue, red, [4][4]uint8{{0, 0, 255, 255}, {255, 0, 0, 255}, {127, 0, 127, 255}, {0, 0, 0, 0}}},
		{"gray", white, black, [4][4]uint8{{255, 255, 255, 255}, {0, 0, 0, 255}, {170, 170, 170, 255}, {85, 85, 85, 255}}},
		{"lime", lime, black, [4][4]uint8{{0, 255, 0, 255}, {0, 0, 0, 255}, {0, 170, 0, 255}, {0, 85, 0, 255}}},
	} {
		var sel [16]uint8
		for i := range sel {
			sel[i] = uint8(i % 4)
		}
		m := asBlock(t, crunch.DXT1, crunchtest.DXT1(tc.c0, tc.c1, sel))
		for i := range 16 {
			if got := px(m, i%4, i/4); got != tc.want[i%4] {
				t.Errorf("%s: pixel %d = %v, want %v", tc.name, i, got, tc.want[i%4])
			}
		}
	}
}

func TestDXT5(t *testing.T) {
	var sel, csel [16]uint8
	for i := range sel {
		sel[i] = uint8(i % 8)
	}
	// The color block is always of four colors in DXT5, whatever the
	// order of its colors.
	color := crunchtest.DXT1(blue, red, csel)
	for _, tc := range []struct {
		name   string
		a0, a1 uint8
		want   [8]uint8
	}{
		{"eight alphas", 255, 0, [8]uint8{255, 0, 218, 182, 145, 109, 72, 36}},
		{"six and the ends", 0, 255, [8]uint8{0, 255, 51, 102, 153, 204, 0, 255}},
		{"equal", 9, 9, [8]uint8{9, 9, 9, 9, 9, 9, 0, 255}},
	} {
		m := asBlock(t, crunch.DXT5, crunchtest.DXT5(tc.a0, tc.a1, sel, color))
		for i := range 16 {
			got := px(m, i%4, i/4)
			if want := [4]uint8{0, 0, 255, tc.want[i%8]}; got != want {
				t.Errorf("%s: pixel %d = %v, want %v", tc.name, i, got, want)
			}
		}
	}
}

// image of random blocks, bx by by, from few endpoints and selectors so
// that the encoder uses every kind of reference.
func blocks(r *rand.Rand, bx, by int, dxt5 bool) []byte {
	var out []byte
	colors := []uint16{red, lime, blue, white, black, 0x1234}
	for range bx * by {
		var sel, asel [16]uint8
		pat := r.IntN(3)
		for i := range sel {
			sel[i] = uint8((i*pat + pat) % 4)
			asel[i] = uint8((i + pat) % 8)
		}
		c := crunchtest.DXT1(colors[r.IntN(2)], colors[2+r.IntN(4)], sel)
		if dxt5 {
			c = crunchtest.DXT5(uint8(r.IntN(2)*200), uint8(r.IntN(3)*7), asel, c)
		}
		out = append(out, c...)
	}
	return out
}

func TestCrunchTiny(t *testing.T) {
	// One block of one pixel: every model has a single symbol, and every
	// palette a single entry.
	var sel [16]uint8
	sel[0] = 2
	want := crunchtest.DXT1(red, blue, sel)
	file := crunchtest.Encode(1, 1, false, want)
	got, w, h, format, err := crunch.Unpack(file)
	if err != nil || w != 1 || h != 1 || format != crunch.DXT1 || !bytes.Equal(got, want) {
		t.Fatalf("Unpack = %x %d×%d %v %v, want %x", got, w, h, format, err, want)
	}
	m, err := crunch.Texture(crunch.DXT1Crunched, 1, 1, file)
	if err != nil {
		t.Fatal(err)
	}
	if got := px(m, 0, 0); got != [4]uint8{170, 0, 85, 255} {
		t.Errorf("pixel = %v", got)
	}
	if _, err := crunch.Texture(crunch.DXT5Crunched, 1, 1, file); !errors.Is(err, crunch.ErrFormat) {
		t.Errorf("a DXT1 file as DXT5: %v", err)
	}
	if _, err := crunch.Texture(crunch.DXT1Crunched, 2, 1, file); !errors.Is(err, crunch.ErrFormat) {
		t.Errorf("a file of another size: %v", err)
	}
}

func TestCrunch(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for _, dxt5 := range []bool{false, true} {
		for _, size := range [][2]int{{4, 4}, {8, 8}, {13, 9}, {28, 20}, {64, 36}} {
			w, h := size[0], size[1]
			want := blocks(r, (w+3)/4, (h+3)/4, dxt5)
			file := crunchtest.Encode(w, h, dxt5, want)
			plain, crunched := crunch.DXT1, crunch.DXT1Crunched
			if dxt5 {
				plain, crunched = crunch.DXT5, crunch.DXT5Crunched
			}
			got, gw, gh, format, err := crunch.Unpack(file)
			if err != nil || gw != w || gh != h || format != plain || !bytes.Equal(got, want) {
				t.Errorf("dxt5 %v %d×%d: Unpack = %d×%d %v %v, blocks same %v", dxt5, w, h, gw, gh, format, err, bytes.Equal(got, want))
				continue
			}
			a, err1 := crunch.Texture(plain, w, h, want)
			b, err2 := crunch.Texture(crunched, w, h, file)
			if err1 != nil || err2 != nil || !bytes.Equal(a.Pix, b.Pix) {
				t.Errorf("dxt5 %v %d×%d: textures differ: %v %v", dxt5, w, h, err1, err2)
			}
		}
	}
}

// etcBlocks is a level of random ETC blocks, bx by by, from few colors
// and selectors so that the encoder uses every kind of reference.
func etcBlocks(r *rand.Rand, bx, by int, alpha bool) []byte {
	var out []byte
	colors := []crunchtest.Half{{R: 1, G: 2, B: 3, Table: 4}, {R: 4, G: 5, B: 0, Table: 4}, {R: 30, G: 2, B: 16, Table: 7}, {R: 0, G: 28, B: 30, Table: 0}}
	for range bx * by {
		var sel, asel [16]uint8
		pat := r.IntN(3)
		for i := range sel {
			sel[i] = uint8((i*pat + pat + i/8) % 4)
			asel[i] = uint8((pat + 5*i) % 8)
		}
		if alpha {
			out = append(out, crunchtest.EAC(uint8(r.IntN(2)*200), uint8(r.IntN(3)*7), asel)...)
		}
		out = append(out, crunchtest.ETC(colors[r.IntN(4)], colors[r.IntN(4)], r.IntN(2) == 1, sel)...)
	}
	return out
}

func TestCrunchETC(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 8))
	for _, alpha := range []bool{false, true} {
		plain, crunched := crunch.ETCRGB4, crunch.ETCCrunched
		if alpha {
			plain, crunched = crunch.ETC2RGBA8, crunch.ETC2Crunched
		}
		for _, size := range [][2]int{{1, 0x1}, {8, 8}, {13, 9}, {28, 20}, {64, 36}} {
			w, h := size[0], size[1]
			want := etcBlocks(r, (w+3)/4, (h+3)/4, alpha)
			file := crunchtest.EncodeETC(w, h, alpha, want)
			got, gw, gh, format, err := crunch.Unpack(file)
			if err != nil || gw != w || gh != h || format != plain || !bytes.Equal(got, want) {
				t.Errorf("alpha %v %d×%d: Unpack = %d×%d %v %v, blocks same %v", alpha, w, h, gw, gh, format, err, bytes.Equal(got, want))
				continue
			}
			a, err1 := crunch.Texture(plain, w, h, want)
			b, err2 := crunch.Texture(crunched, w, h, file)
			if err1 != nil || err2 != nil || !bytes.Equal(a.Pix, b.Pix) {
				t.Errorf("alpha %v %d×%d: textures differ: %v %v", alpha, w, h, err1, err2)
			}
			if _, err := crunch.Texture(crunch.DXT1Crunched, w, h, file); !errors.Is(err, crunch.ErrFormat) {
				t.Errorf("an ETC file as DXT1: %v", err)
			}
		}
	}
}

func TestPlain(t *testing.T) {
	// Two pixels a row, two rows, bottom row first.
	for _, tc := range []struct {
		format int
		data   []byte
		top    [4]uint8 // the top row's first pixel
	}{
		{crunch.Alpha8, []byte{1, 2, 3, 4}, [4]uint8{255, 255, 255, 3}},
		{crunch.RGB24, []byte{1, 2, 3, 0, 0, 0, 4, 5, 6, 0, 0, 0}, [4]uint8{4, 5, 6, 255}},
		{crunch.RGBA32, []byte{0, 0, 0, 0, 0, 0, 0, 0, 1, 2, 3, 4, 0, 0, 0, 0}, [4]uint8{1, 2, 3, 4}},
		{crunch.ARGB32, []byte{0, 0, 0, 0, 0, 0, 0, 0, 4, 1, 2, 3, 0, 0, 0, 0}, [4]uint8{1, 2, 3, 4}},
		{crunch.BGRA32, []byte{0, 0, 0, 0, 0, 0, 0, 0, 3, 2, 1, 4, 0, 0, 0, 0}, [4]uint8{1, 2, 3, 4}},
		{crunch.ARGB4444, []byte{0, 0, 0, 0, 0x23, 0x41, 0, 0}, [4]uint8{0x11, 0x22, 0x33, 0x44}},
		{crunch.RGBA4444, []byte{0, 0, 0, 0, 0x34, 0x12, 0, 0}, [4]uint8{0x11, 0x22, 0x33, 0x44}},
		{crunch.RGB565, []byte{0, 0, 0, 0, 0x00, 0xF8, 0, 0}, [4]uint8{255, 0, 0, 255}},
	} {
		m, err := crunch.Texture(tc.format, 2, 2, tc.data)
		if err != nil {
			t.Errorf("format %d: %v", tc.format, err)
			continue
		}
		if got := px(m, 0, 0); got != tc.top {
			t.Errorf("format %d: top left = %v, want %v", tc.format, got, tc.top)
		}
		if _, err := crunch.Texture(tc.format, 2, 2, tc.data[:len(tc.data)-1]); !errors.Is(err, crunch.ErrFormat) {
			t.Errorf("format %d short: %v", tc.format, err)
		}
	}
	if _, err := crunch.Texture(99, 1, 1, make([]byte, 64)); !errors.Is(err, crunch.ErrFormat) {
		t.Errorf("an unknown format: %v", err)
	}
}

func TestFlipCrop(t *testing.T) {
	// A 4 by 3 texture whose pixels are numbered from its bottom left:
	// Unity's order.
	data := make([]byte, 4*3)
	for i := range data {
		data[i] = byte(i)
	}
	m, err := crunch.Texture(crunch.Alpha8, 4, 3, data)
	if err != nil {
		t.Fatal(err)
	}
	if px(m, 0, 0)[3] != 8 || px(m, 3, 2)[3] != 3 {
		t.Errorf("not upright: top left %d, bottom right %d", px(m, 0, 0)[3], px(m, 3, 2)[3])
	}
	// A rectangle 2 wide and 2 high, 1 from the left and 1 from the
	// bottom: pixels 5, 6 and 9, 10, the top row first.
	c := crunch.Cut(m, 1, 1, 2, 2)
	if c.Rect.Dx() != 2 || c.Rect.Dy() != 2 {
		t.Fatalf("cut is %v", c.Rect)
	}
	if got := []uint8{px(c, 0, 0)[3], px(c, 1, 0)[3], px(c, 0, 1)[3], px(c, 1, 1)[3]}; !bytes.Equal(got, []uint8{9, 10, 5, 6}) {
		t.Errorf("cut = %v", got)
	}
	// A rectangle partly outside is cut to the texture.
	if c := crunch.Cut(m, 3, -1, 5, 9); c.Rect.Dx() != 1 || c.Rect.Dy() != 3 {
		t.Errorf("cut outside is %v", c.Rect)
	}
}

func TestDamaged(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	good := crunchtest.Encode(16, 16, true, blocks(r, 4, 4, true))
	if _, _, _, _, err := crunch.Unpack(good); err != nil {
		t.Fatal(err)
	}
	set := func(at int, v ...byte) []byte {
		b := bytes.Clone(good)
		copy(b[at:], v)
		return b
	}
	for name, b := range map[string][]byte{
		"empty":                  nil,
		"short":                  good[:40],
		"no signature":           set(0, 0, 0),
		"an unknown format":      set(18, 11),
		"two faces":              set(17, 2),
		"no width":               set(12, 0, 0),
		"a palette past its end": set(33, 0xFF, 0xFF, 0xFF),
		"too many pixels":        set(12, 0xFF, 0xFF, 0xFF, 0xFF),
		"too big for its bits":   set(12, 0x10, 0, 0x10, 0),
		"cut short":              good[:len(good)-20],
		"no colors":              set(39, 0, 0),
	} {
		if _, _, _, _, err := crunch.Unpack(b); !errors.Is(err, crunch.ErrFormat) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func FuzzCrunch(f *testing.F) {
	r := rand.New(rand.NewPCG(5, 6))
	f.Add(crunchtest.Encode(8, 8, false, blocks(r, 2, 2, false)))
	f.Add(crunchtest.Encode(12, 4, true, blocks(r, 3, 1, true)))
	f.Add(crunchtest.EncodeETC(8, 8, false, etcBlocks(r, 2, 0x2, false)))
	f.Add(crunchtest.EncodeETC(12, 4, true, etcBlocks(r, 3, 1, true)))
	f.Fuzz(func(t *testing.T, b []byte) {
		blocks, w, h, of, err := crunch.Unpack(b)
		if err != nil {
			return
		}
		format := map[int]int{crunch.DXT1: crunch.DXT1Crunched, crunch.DXT5: crunch.DXT5Crunched, crunch.ETCRGB4: crunch.ETCCrunched, crunch.ETC2RGBA8: crunch.ETC2Crunched}[of]
		m, err := crunch.Texture(format, w, h, b)
		if err != nil || m.Rect.Dx() != w || m.Rect.Dy() != h || len(blocks) == 0 {
			t.Fatalf("decoded blocks but not the texture: %v", err)
		}
	})
}
