package droid

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"math/rand/v2"
	"testing"

	"github.com/robdevops/storyengine/internal/arsc"
	"github.com/robdevops/storyengine/internal/axml"
	"github.com/robdevops/storyengine/internal/axml/axmltest"
	"github.com/robdevops/storyengine/internal/font"
)

// res is an app's resources for the tests: values by id, files by path.
type res struct {
	vals  map[uint32]arsc.Value
	files map[string][]byte
}

func (r res) Pick(id uint32) (arsc.Value, int, bool) {
	v, ok := r.vals[id]
	return v, 160, ok
}

func (r res) Open(path string) ([]byte, error) {
	if b, ok := r.files[path]; ok {
		return b, nil
	}
	return nil, errors.New("no such file")
}

// pngOf is a w by h PNG, each pixel's colour at(x, y), with chunk, if
// set, an npTc chunk's data, after its header.
func pngOf(w, h int, at func(x, y int) color.Color, chunk []byte) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.Set(x, y, at(x, y))
		}
	}
	var b bytes.Buffer
	png.Encode(&b, img)
	out := b.Bytes()
	if chunk == nil {
		return out
	}
	c := binary.BigEndian.AppendUint32(nil, uint32(len(chunk)))
	c = append(c, "npTc"...)
	c = append(c, chunk...)
	c = binary.BigEndian.AppendUint32(c, crc32.ChecksumIEEE(c[4:]))
	return append(append(append([]byte(nil), out[:33]...), c...), out[33:]...) // after the signature and IHDR
}

func solid(c color.Color) func(int, int) color.Color { return func(int, int) color.Color { return c } }

var (
	red   = color.NRGBA{255, 0, 0, 255}
	grass = color.NRGBA{0, 255, 0, 255}
	blue  = color.NRGBA{0, 0, 255, 255}
	white = color.NRGBA{255, 255, 255, 255}
	clear = color.NRGBA{}
)

// attr makes an attribute.
func attr(id uint32, typ byte, data uint32) axml.Attr {
	return axml.Attr{Res: id, Type: typ, Data: data}
}

func dp(n int) uint32 { return uint32(int32(n)<<8) | 1 }

// The test screen's resources.
const (
	idBase    = 0x7f0a0001
	idAlice   = 0x7f0a0002
	idBob     = 0x7f0a0003
	idLabel   = 0x7f0a0004
	picBase   = 0x7f020001
	picAlice  = 0x7f020002
	picFrame  = 0x7f020003
	picTile   = 0x7f020004
	picNine   = 0x7f020005
	colorBlue = 0x7f040001
)

// planScreen is a map's screen: a base picture fit to the screen, Alice's
// marker in the middle, Bob's hidden by the code, a 9-patch at the top
// left, a label at the top right, and a bar along the bottom over a
// tiled frame, its view inset by a margin.
func planScreen(t *testing.T) Screen {
	t.Helper()
	nine := make([]byte, 32)
	nine[1], nine[2] = 2, 2
	for _, v := range []uint32{1, 2, 1, 2} {
		nine = binary.BigEndian.AppendUint32(nine, v)
	}
	r := res{vals: map[uint32]arsc.Value{
		picBase:   {Type: axml.TypeString, Str: "res/drawable/plan.png"},
		picAlice:  {Type: axml.TypeString, Str: "res/drawable/plan_alice_pond.png"},
		picFrame:  {Type: axml.TypeString, Str: "res/drawable/frame.xml"},
		picTile:   {Type: axml.TypeString, Str: "res/drawable/scan.png"},
		picNine:   {Type: axml.TypeString, Str: "res/drawable/box.9.png"},
		colorBlue: {Type: axml.TypeColorLo, Data: 0xff0000ff},
	}, files: map[string][]byte{
		"res/drawable/plan.png":            pngOf(100, 100, solid(grass), nil),
		"res/drawable/plan_alice_pond.png": pngOf(10, 10, solid(red), nil),
		"res/drawable/scan.png":            pngOf(1, 4, func(_, y int) color.Color { return map[bool]color.Color{true: white, false: clear}[y == 0] }, nil),
		"res/drawable/box.9.png": pngOf(3, 3, func(x, y int) color.Color {
			switch {
			case x != 1 && y != 1:
				return red
			case x == 1 && y == 1:
				return blue
			}
			return grass
		}, nine),
	}}
	r.files["res/drawable/frame.xml"] = mustTree(axml.Element{Name: "layer-list", Kids: []*axml.Element{
		{Name: "item", Kids: []*axml.Element{{Name: "bitmap", Attrs: []axml.Attr{attr(aSrc, axml.TypeReference, picTile), attr(aTileMode, axml.TypeIntDec, 1)}}}},
	}})
	match, wrap := uint32(0xffffffff), uint32(0xfffffffe)
	layout := &axml.Element{Name: "FrameLayout", Attrs: []axml.Attr{attr(aWidth, axml.TypeIntDec, match), attr(aHeight, axml.TypeIntDec, match)}, Kids: []*axml.Element{
		{Name: "ImageView", Attrs: []axml.Attr{attr(aID, axml.TypeReference, idBase), attr(aWidth, axml.TypeIntDec, match), attr(aHeight, axml.TypeIntDec, match),
			attr(aSrc, axml.TypeReference, picBase), attr(aScaleType, axml.TypeIntDec, 3)}},
		{Name: "ImageView", Attrs: []axml.Attr{attr(aID, axml.TypeReference, idAlice), attr(aWidth, axml.TypeIntDec, wrap), attr(aHeight, axml.TypeIntDec, wrap),
			attr(aLayoutGravity, axml.TypeIntHex, 0x11)}},
		{Name: "ImageView", Attrs: []axml.Attr{attr(aID, axml.TypeReference, idBob), attr(aWidth, axml.TypeDimension, dp(50)), attr(aHeight, axml.TypeDimension, dp(50)),
			attr(aSrc, axml.TypeReference, picAlice)}},
		{Name: "View", Attrs: []axml.Attr{attr(aWidth, axml.TypeDimension, dp(200)), attr(aHeight, axml.TypeDimension, dp(50)), attr(aBackground, axml.TypeReference, picNine)}},
		{Name: "TextView", Attrs: []axml.Attr{attr(aID, axml.TypeReference, idLabel), attr(aWidth, axml.TypeIntDec, wrap), attr(aHeight, axml.TypeIntDec, wrap),
			attr(aLayoutGravity, axml.TypeIntHex, 0x35), attr(aTextSize, axml.TypeDimension, 20<<8|2), attr(aTextColor, axml.TypeColorLo, 0xffffffff)}},
		{Name: "LinearLayout", Attrs: []axml.Attr{attr(aWidth, axml.TypeIntDec, match), attr(aHeight, axml.TypeIntDec, wrap), attr(aOrientation, axml.TypeIntDec, 1),
			attr(aLayoutGravity, axml.TypeIntHex, 0x50), attr(aBackground, axml.TypeReference, picFrame)}, Kids: []*axml.Element{
			{Name: "View", Attrs: []axml.Attr{attr(aWidth, axml.TypeIntDec, match), attr(aHeight, axml.TypeDimension, dp(40)), attr(aMarginLeft, axml.TypeDimension, dp(20)),
				attr(aBackground, axml.TypeReference, colorBlue)}},
		}},
	}}
	return Screen{Layout: layout, Res: r, System: font.System(), Set: map[uint32]Set{
		idAlice: {HasImg: true, Img: picAlice},
		idBob:   {HasVis: true, Vis: 8},
		idLabel: {HasText: true, Text: "Bob"},
	}}
}

// mustTree is e as a binary XML file.
func mustTree(e axml.Element) []byte {
	var conv func(e *axml.Element) axmltest.Element
	conv = func(e *axml.Element) axmltest.Element {
		out := axmltest.Element{Name: e.Name}
		for _, a := range e.Attrs {
			out.Attrs = append(out.Attrs, axmltest.Attr{Res: a.Res, Type: a.Type, Data: a.Data, Str: a.Str})
		}
		for _, k := range e.Kids {
			out.Kids = append(out.Kids, conv(k))
		}
		return out
	}
	return axmltest.Tree(conv(&e))
}

// TestDraw: the screen drawn at a dp a pixel: the base picture fit in
// the middle on black, the marker the code set over it, a view the code
// hid left out, a 9-patch's corners kept and its middle stretched, the
// label's text, and the bar along the bottom inset by its margin over a
// frame tiled every 4 pixels.
func TestDraw(t *testing.T) {
	img := Draw(planScreen(t), 411)
	if b := img.Bounds(); b.Dx() != 411 || b.Dy() != 820 {
		t.Fatalf("size %v", b)
	}
	at := func(x, y int) color.RGBA { return img.RGBAAt(x, y) }
	for _, c := range []struct {
		name string
		x, y int
		want color.RGBA
	}{
		{"letterbox above the base", 300, 150, color.RGBA{0, 0, 0, 255}},
		{"the base", 300, 400, color.RGBA{0, 255, 0, 255}},
		{"Alice's marker", 205, 410, color.RGBA{255, 0, 0, 255}},
		{"no Bob: hidden", 25, 100, color.RGBA{0, 0, 0, 255}},
		{"the 9-patch's corner", 0, 0, color.RGBA{255, 0, 0, 255}},
		{"its far corner", 199, 49, color.RGBA{255, 0, 0, 255}},
		{"its top edge", 100, 0, color.RGBA{0, 255, 0, 255}},
		{"its middle", 100, 25, color.RGBA{0, 0, 255, 255}},
		{"the bar", 30, 800, color.RGBA{0, 0, 255, 255}},
		{"the frame's line", 10, 780, color.RGBA{255, 255, 255, 255}},
		{"between its lines", 10, 781, color.RGBA{0, 0, 0, 255}},
		{"its next line", 10, 784, color.RGBA{255, 255, 255, 255}},
		{"below the bar's top", 10, 779, color.RGBA{0, 0, 0, 255}},
	} {
		if got := at(c.x, c.y); got != c.want {
			t.Errorf("%s (%d, %d): %v, want %v", c.name, c.x, c.y, got, c.want)
		}
	}
	ink := 0
	for y := range 40 {
		for x := 350; x < 411; x++ {
			if p := at(x, y); p.R > 200 && p.G > 200 && p.B > 200 {
				ink++
			}
		}
	}
	if ink < 30 {
		t.Errorf("the label: %d white pixels", ink)
	}
	// At twice the size, the same at twice the place.
	big := Draw(planScreen(t), 822)
	if got := big.RGBAAt(410, 820); got != (color.RGBA{255, 0, 0, 255}) {
		t.Errorf("twice the size: %v", got)
	}
	// No picture set: the marker gone.
	s := planScreen(t)
	s.Set[idAlice] = Set{HasImg: true}
	if got := Draw(s, 411).RGBAAt(205, 410); got != (color.RGBA{0, 255, 0, 255}) {
		t.Errorf("a marker set to none: %v", got)
	}
}

// TestFit: a picture over the limit as a PNG is a JPEG; over it as that
// too, it is drawn smaller, down to the least width; under that, none.
func TestFit(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	noise := func(w int) *image.RGBA {
		img := image.NewRGBA(image.Rect(0, 0, w, w))
		for i := range img.Pix {
			img.Pix[i] = byte(rng.IntN(256))
			if i%4 == 3 {
				img.Pix[i] = 255
			}
		}
		return img
	}
	flat := func(w int) *image.RGBA { return image.NewRGBA(image.Rect(0, 0, w, w)) }
	if _, mime, ok := Fit(flat, 400, 200, 10000); !ok || mime != "image/png" {
		t.Errorf("a small picture: %q %v", mime, ok)
	}
	b, mime, ok := Fit(noise, 400, 100, 100000)
	if !ok || mime != "image/jpeg" || len(b) > 100000 {
		t.Errorf("noise: %q %d %v", mime, len(b), ok)
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil || cfg.Width >= 400 {
		t.Errorf("noise drawn %d across, %v", cfg.Width, err)
	}
	if _, _, ok := Fit(noise, 400, 300, 1000); ok {
		t.Error("a picture that can't fit")
	}
}
