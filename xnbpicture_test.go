package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/xnb"
	"github.com/robdevops/storyengine/story"
)

// Surface formats and flags of the XNB files the tests write.
const (
	testColor    = 0
	testBgra4444 = 3
	testDxt1     = 4
	testLZ4      = 0x40
	testLZX      = 0x80
)

// testXNB is an XNB file holding one w by h texture in format with data,
// with flags (0, testLZ4 or testLZX).
func testXNB(flags byte, format, w, h int, data []byte) []byte {
	uvarint := func(b []byte, n int) []byte {
		for n >= 0x80 {
			b = append(b, byte(n)|0x80)
			n >>= 7
		}
		return append(b, byte(n))
	}
	const reader = "Microsoft.Xna.Framework.Content.Texture2DReader"
	p := uvarint(nil, 1)
	p = uvarint(p, len(reader))
	p = append(p, reader...)
	p = binary.LittleEndian.AppendUint32(p, 0)
	p = uvarint(p, 0) // shared resources
	p = uvarint(p, 1) // the first reader's type
	for _, v := range []int{format, w, h, 1, len(data)} {
		p = binary.LittleEndian.AppendUint32(p, uint32(v))
	}
	p = append(p, data...)
	b := []byte{'X', 'N', 'B', 'w', 5, flags, 0, 0, 0, 0}
	if flags&(testLZ4|testLZX) != 0 {
		b = binary.LittleEndian.AppendUint32(b, uint32(len(p)))
		// one LZ4 block of literals only
		n := len(p)
		lit := []byte{byte(min(n, 15)) << 4}
		if n >= 15 {
			for n -= 15; n >= 255; n -= 255 {
				lit = append(lit, 255)
			}
			lit = append(lit, byte(n))
		}
		p = append(lit, p...)
	}
	b = append(b, p...)
	binary.LittleEndian.PutUint32(b[6:], uint32(len(b)))
	return b
}

// colorXNB is m as a Color XNB file, premultiplied as image.RGBA is.
func colorXNB(flags byte, m *image.RGBA) []byte {
	return testXNB(flags, testColor, m.Rect.Dx(), m.Rect.Dy(), m.Pix)
}

// canvas is a w by h picture, transparent but for the boxes, each in its
// colour, drawn in order.
func xpCanvas(w, h int, boxes ...any) *image.RGBA {
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(boxes); i += 2 {
		r, c := boxes[i].(image.Rectangle), boxes[i+1].(color.RGBA)
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				m.SetRGBA(x, y, c)
			}
		}
	}
	return m
}

var (
	xpRed   = color.RGBA{R: 220, G: 20, B: 20, A: 255}
	xpGreen = color.RGBA{R: 20, G: 200, B: 40, A: 255}
	xpBlue  = color.RGBA{R: 20, G: 40, B: 210, A: 255}
	xpClear = color.RGBA{}
)

// xpEntries is an opener of the xpEntries files, which records the limits
// asked for.
type xpEntries struct {
	files  map[string][]byte
	limits []uint64
}

func (e *xpEntries) open(name string, limit uint64) ([]byte, error) {
	e.limits = append(e.limits, limit)
	b, ok := e.files[name]
	if !ok {
		return nil, fmt.Errorf("no %s in it", name)
	}
	if uint64(len(b)) > limit {
		return nil, fmt.Errorf("%s is over the limit", name)
	}
	return b, nil
}

// xpOpenJPEG opens name through xnbOpener of files and decodes the JPEG it
// gives.
func xpOpenJPEG(t *testing.T, files map[string][]byte, name string) (image.Image, []byte) {
	t.Helper()
	b, err := xnbOpener((&xpEntries{files: files}).open)(name)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if len(b) > maxPicture {
		t.Fatalf("%s: %d bytes, over maxPicture", name, len(b))
	}
	if mime, _ := pictureType(name, b); mime != "image/jpeg" {
		t.Fatalf("%s: posted as %s, not a JPEG", name, mime)
	}
	m, err := jpeg.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatalf("%s: not a JPEG: %v", name, err)
	}
	return m, b
}

// near is whether c is within 40 of want in each channel.
func xpNear(c color.Color, want color.RGBA) bool {
	r, g, b, _ := c.RGBA()
	d := func(v uint32, w uint8) bool { return int(v>>8)-int(w) < 40 && int(w)-int(v>>8) < 40 }
	return d(r, want.R) && d(g, want.G) && d(b, want.B)
}

func TestXNBPictureCropped(t *testing.T) {
	// a 30 by 20 opaque box in transparent padding
	m := xpCanvas(64, 48, image.Rect(10, 8, 40, 28), xpRed, image.Rect(10, 8, 20, 28), xpBlue)
	for _, flags := range []byte{0, testLZ4} {
		img, _ := xpOpenJPEG(t, map[string][]byte{"pics/beach.xnb": colorXNB(flags, m)}, "pics/beach.xnb")
		if got := img.Bounds().Size(); got != image.Pt(30, 20) {
			t.Fatalf("flags %#x: %v, want the cropped 30x20", flags, got)
		}
		if !xpNear(img.At(5, 10), xpBlue) || !xpNear(img.At(25, 10), xpRed) {
			t.Fatalf("flags %#x: colours %v %v, want xpBlue then xpRed", flags, img.At(5, 10), img.At(25, 10))
		}
	}
}

func TestXNBPictureTranslucentOnBlack(t *testing.T) {
	// a box half see-through, premultiplied, inside an opaque frame
	half := color.RGBA{R: 100, G: 100, B: 100, A: 128}
	m := xpCanvas(20, 20, image.Rect(2, 2, 18, 18), xpGreen, image.Rect(6, 6, 14, 14), half)
	img, _ := xpOpenJPEG(t, map[string][]byte{"a.xnb": colorXNB(0, m)}, "a.xnb")
	if got := img.Bounds().Size(); got != image.Pt(16, 16) {
		t.Fatalf("%v, want 16x16", got)
	}
	if !xpNear(img.At(8, 8), color.RGBA{R: 100, G: 100, B: 100}) {
		t.Fatalf("translucent middle is %v, want it drawn over black", img.At(8, 8))
	}
}

func TestXNBPictureFitsMaxPicture(t *testing.T) {
	// noise, far over maxPicture as a JPEG at its size
	const side = 1800
	rng := rand.New(rand.NewPCG(1, 2))
	m := image.NewRGBA(image.Rect(0, 0, side, side))
	for i := range m.Pix {
		m.Pix[i] = byte(rng.IntN(256))
		if i%4 == 3 {
			m.Pix[i] = 255
		}
	}
	var full bytes.Buffer
	if err := jpeg.Encode(&full, m, &jpeg.Options{Quality: unityJPEGQuality}); err != nil || full.Len() <= maxPicture {
		t.Fatalf("the fixture is %d bytes as a JPEG (%v), want it over maxPicture", full.Len(), err)
	}
	img, _ := xpOpenJPEG(t, map[string][]byte{"big.xnb": colorXNB(testLZ4, m)}, "big.xnb")
	if w, h := img.Bounds().Dx(), img.Bounds().Dy(); w >= side || w != h {
		t.Fatalf("%dx%d, want it shrunk, its shape kept", w, h)
	}
}

func TestXNBPicture4444(t *testing.T) {
	// Bgra4444: a, r, g, b from the high nibble down; 15 is 255
	px := func(a, r, g, b uint16) []byte {
		return binary.LittleEndian.AppendUint16(nil, a<<12|r<<8|g<<4|b)
	}
	var data []byte
	for y := range 8 {
		for x := range 16 {
			switch {
			case y < 2 || y >= 6: // transparent rows, cropped away
				data = append(data, px(0, 0, 0, 0)...)
			case x < 8:
				data = append(data, px(15, 15, 0, 0)...)
			default:
				data = append(data, px(15, 0, 0, 15)...)
			}
		}
	}
	files := map[string][]byte{"c.xnb": testXNB(testLZ4, testBgra4444, 16, 8, data)}
	img, _ := xpOpenJPEG(t, files, "c.xnb")
	if got := img.Bounds().Size(); got != image.Pt(16, 4) {
		t.Fatalf("%v, want the cropped 16x4", got)
	}
	if !xpNear(img.At(2, 2), color.RGBA{R: 255}) || !xpNear(img.At(13, 2), color.RGBA{B: 255}) {
		t.Fatalf("colours %v %v, want xpRed then xpBlue", img.At(2, 2), img.At(13, 2))
	}
}

// layers is a foreground, a xpRed ring with a see-through hole, cropped to
// 40x30, and an opaque xpGreen background of another shape.
func xpLayers() (fg, bg *image.RGBA) {
	fg = xpCanvas(60, 50, image.Rect(10, 10, 50, 40), xpRed, image.Rect(20, 15, 40, 35), xpClear)
	bg = xpCanvas(16, 9, image.Rect(0, 0, 16, 9), xpGreen)
	return fg, bg
}

func TestXNBPictureComposite(t *testing.T) {
	fg, bg := xpLayers()
	files := map[string][]byte{"fg/bob.xnb": colorXNB(testLZ4, fg), "bg/beach.xnb": colorXNB(0, bg)}
	for _, name := range []string{"fg/bob.xnb + bg/beach.xnb", "bg/beach.xnb + fg/bob.xnb"} {
		img, _ := xpOpenJPEG(t, files, name)
		if got := img.Bounds().Size(); got != image.Pt(40, 30) {
			t.Fatalf("%s: %v, want the foreground's cropped 40x30", name, got)
		}
		if !xpNear(img.At(3, 3), xpRed) {
			t.Fatalf("%s: frame is %v, want the foreground's xpRed", name, img.At(3, 3))
		}
		if !xpNear(img.At(20, 15), xpGreen) {
			t.Fatalf("%s: hole is %v, want the background behind it", name, img.At(20, 15))
		}
	}
}

func TestXNBPicturePNGAndJPEG(t *testing.T) {
	var p, j bytes.Buffer
	m := xpCanvas(12, 10, image.Rect(0, 0, 12, 10), xpBlue, image.Rect(0, 0, 4, 4), xpClear)
	if err := png.Encode(&p, m); err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(&j, xpCanvas(8, 6, image.Rect(0, 0, 8, 6), xpGreen), nil); err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{"a.png": p.Bytes(), "b.JPG": j.Bytes()}
	img, _ := xpOpenJPEG(t, files, "a.png")
	if got := img.Bounds().Size(); got != image.Pt(12, 10) {
		t.Fatalf("png: %v, want 12x10 as it is", got)
	}
	if !xpNear(img.At(1, 1), color.RGBA{}) || !xpNear(img.At(8, 8), xpBlue) {
		t.Fatalf("png: %v %v, want black where xpClear, then xpBlue", img.At(1, 1), img.At(8, 8))
	}
	img, _ = xpOpenJPEG(t, files, "b.JPG")
	if got := img.Bounds().Size(); got != image.Pt(8, 6) || !xpNear(img.At(4, 3), xpGreen) {
		t.Fatalf("jpg: %v %v", got, img.At(4, 3))
	}
	// a PNG layer under an XNB one
	fg, _ := xpLayers()
	files["fg.xnb"] = colorXNB(0, fg)
	img, _ = xpOpenJPEG(t, files, "fg.xnb + b.JPG")
	if got := img.Bounds().Size(); got != image.Pt(40, 30) || !xpNear(img.At(20, 15), xpGreen) {
		t.Fatalf("mixed: %v %v", got, img.At(20, 15))
	}
}

func TestXNBPictureLimit(t *testing.T) {
	e := &xpEntries{files: map[string][]byte{"a.xnb": colorXNB(0, xpCanvas(2, 2, image.Rect(0, 0, 2, 2), xpRed))}}
	if _, err := xnbOpener(e.open)("a.xnb"); err != nil {
		t.Fatal(err)
	}
	if len(e.limits) != 1 || e.limits[0] < xnb.MaxPayload || e.limits[0] != maxPictureEntry {
		t.Fatalf("limits %v, want one of maxPictureEntry", e.limits)
	}
}

func TestXNBPictureErrors(t *testing.T) {
	opaque := xpCanvas(4, 4, image.Rect(0, 0, 4, 4), xpRed)
	lzx := colorXNB(testLZ4, opaque)
	lzx[5] = testLZX
	big := testXNB(0, testColor, xnb.MaxSide+1, 1, nil)
	files := map[string][]byte{
		"ok.xnb":    colorXNB(0, opaque),
		"lzx.xnb":   lzx,
		"dxt.xnb":   testXNB(testLZ4, testDxt1, 4, 4, make([]byte, 8)),
		"big.xnb":   big,
		"junk.xnb":  []byte("XNB not one at all"),
		"text.png":  []byte("not a picture"),
		"short.xnb": colorXNB(0, opaque)[:30],
		"hugepng.png": func() []byte {
			var b bytes.Buffer
			png.Encode(&b, image.NewGray(image.Rect(0, 0, xnb.MaxSide+1, 1)))
			return b.Bytes()
		}(),
		// Within xnb.MaxSide on each side, but more pixels than a Color
		// texture of xnb.MaxPayload bytes holds.
		"manypng.png": func() []byte {
			var b bytes.Buffer
			png.Encode(&b, image.NewGray(image.Rect(0, 0, 4097, 4097)))
			return b.Bytes()
		}(),
	}
	for name, want := range map[string]string{
		"lzx.xnb":              kindXNBLZX,
		"dxt.xnb":              kindXNBFormat,
		"junk.xnb":             kindXNBFormat,
		"short.xnb":            kindXNBFormat,
		"text.png":             kindXNBFormat,
		"big.xnb":              kindXNBSize,
		"hugepng.png":          kindXNBSize,
		"manypng.png":          kindXNBSize,
		"gone.xnb":             kindPictureMissing,
		"":                     kindPictureMissing,
		"ok.xnb + gone.xnb":    kindPictureMissing,
		"lzx.xnb + ok.xnb":     kindXNBLZX,
		"ok.xnb + dxt.xnb":     kindXNBFormat,
		" + ok.xnb":            kindPictureMissing,
		"ok.xnb + ":            kindPictureMissing,
		"ok.xnb + ok.xnb + ok": kindPictureMissing,
	} {
		_, err := xnbOpener((&xpEntries{files: files}).open)(name)
		if err == nil {
			t.Fatalf("%q: no error, want %s", name, want)
		}
		var e *story.Error
		if !errors.As(err, &e) || e.Kind != want || errKind(err) != want {
			t.Fatalf("%q: kind %q (%v), want %s", name, errKind(err), err, want)
		}
		for _, part := range []string{"lzx", "dxt", "junk", "short", "text", "big", "gone", "ok"} {
			if strings.Contains(err.Error(), part+".") {
				t.Fatalf("%q: error %q names the picture", name, err)
			}
		}
		if err.Error() == "" {
			t.Fatalf("%q: an empty message", name)
		}
	}
}

// TestMaxPictureEntry checks that an LZ4 XNB texture of the largest
// payload xnb reads fits in maxPictureEntry, at LZ4's worst case for
// incompressible data, with its 14-byte header.
func TestMaxPictureEntry(t *testing.T) {
	n := uint64(xnb.MaxPayload)
	if worst := 14 + n + n/255 + 16; worst > maxPictureEntry {
		t.Fatalf("LZ4 worst case %d bytes > maxPictureEntry %d", worst, uint64(maxPictureEntry))
	}
}
