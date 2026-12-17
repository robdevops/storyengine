// Package droid draws a screen of an Android app, as a phone in
// portrait shows it: its layout's views measured and placed as Android
// lays them out (a FrameLayout's children stacked in one cell, a
// LinearLayout's in a row or a column sharing what is left by weight),
// with their backgrounds, pictures and text, and what the screen's code
// set on them. Standard library only: its pictures are PNG or JPEG, its
// text drawn with package font.
package droid

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"

	"github.com/robdevops/storyengine/internal/arsc"
	"github.com/robdevops/storyengine/internal/axml"
	"github.com/robdevops/storyengine/internal/font"
)

// Phone is the phone a screen is drawn for, in dp: the web player's.
var Phone = [2]float64{411, 820}

// Res is an app's resources in the story's language: a resource's value,
// as a phone in portrait takes it, and the density it is for; and a file
// of the app by its path in it.
type Res interface {
	Pick(id uint32) (arsc.Value, int, bool)
	Open(path string) ([]byte, error)
}

// Set is what the screen's code set on a view: its picture, 0 for none,
// if HasImg; its text if HasText; its font, an asset's path, "" for
// none; its visibility (0, 4 or 8) if HasVis.
type Set struct {
	HasImg  bool
	Img     uint32
	HasText bool
	Text    string
	Font    string
	HasVis  bool
	Vis     int
}

// Screen is a screen to draw: its layout, the app's resources, what its
// code set on its views, by id, and its fonts: Font gives an asset's,
// nil if it can't be read, and System is the phone's own, for text in no
// font of the app's; nil for none.
type Screen struct {
	Layout *axml.Element
	Res    Res
	Set    map[uint32]Set
	Font   func(path string) *font.Font
	System *font.Font
}

// Android's attributes read, by resource id.
const (
	aTextSize      = 0x01010095
	aTextColor     = 0x01010098
	aGravity       = 0x010100af
	aLayoutGravity = 0x010100b3
	aOrientation   = 0x010100c4
	aID            = 0x010100d0
	aBackground    = 0x010100d4
	aPadding       = 0x010100d5
	aPaddingLeft   = 0x010100d6
	aPaddingTop    = 0x010100d7
	aPaddingRight  = 0x010100d8
	aPaddingBottom = 0x010100d9
	aVisibility    = 0x010100dc
	aWidth         = 0x010100f4
	aHeight        = 0x010100f5
	aMargin        = 0x010100f6
	aMarginLeft    = 0x010100f7
	aMarginTop     = 0x010100f8
	aMarginRight   = 0x010100f9
	aMarginBottom  = 0x010100fa
	aSrc           = 0x01010119
	aScaleType     = 0x0101011d
	aText          = 0x0101014f
	aWeight        = 0x01010181
	aDrawable      = 0x01010199
	aColor         = 0x010101a5
	aTileMode      = 0x01010201
	aPaddingStart  = 0x010103b3
	aPaddingEnd    = 0x010103b4
	aMarginStart   = 0x010103b5
	aMarginEnd     = 0x010103b6
)

// androidColours are Android's own colours (android.R.color), as ARGB.
var androidColours = map[uint32]uint32{
	0x01060000: 0xffaaaaaa, // darker_gray
	0x0106000b: 0xffffffff, // white
	0x0106000c: 0xff000000, // black
	0x0106000d: 0x00000000, // transparent
}

// node is a view of the layout, read.
type node struct {
	kind         string // "frame", "linear", "image", "text", "view"
	id           uint32
	w, h         float64 // dp; matchParent or wrapContent
	lg, g        int     // layout_gravity, gravity
	vertical     bool
	weight       float64
	m, p         [4]float64 // margins and padding: left, top, right, bottom
	vis          int        // 0, 4 or 8
	bg           *drawable
	pic          *picture
	scale        int // scaleType
	text         string
	textSize     float64
	textColor    uint32
	fonts        []*font.Font
	kids         []*node
	x, y, mw, mh float64 // where it is drawn, and its size, in dp
}

const (
	matchParent = -1
	wrapContent = -2
)

// drawable is a background: a colour, a picture stretched over the view,
// a bitmap tiled pixel for pixel, or layers of those.
type drawable struct {
	colour uint32
	hasCol bool
	pic    *picture
	tile   bool
	layers []*drawable
}

type reader struct {
	s     Screen
	depth int
	cache map[string]*picture
}

// Draw draws screen s, the phone widthPx pixels across, on black.
func Draw(s Screen, widthPx int) *image.RGBA {
	r := &reader{s: s, cache: map[string]*picture{}}
	root := r.node(s.Layout, 0)
	scale := float64(widthPx) / Phone[0]
	img := image.NewRGBA(image.Rect(0, 0, widthPx, int(math.Round(Phone[1]*scale))))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.Black), image.Point{}, draw.Src)
	if root == nil {
		return img
	}
	root.measure(Phone[0], Phone[1], Phone[0], Phone[1])
	root.place(0, 0)
	root.draw(img, scale, img.Bounds())
	return img
}

// maxNodes is the deepest a layout is read.
const maxNodes = 32

// value is a's value, its references followed in the resources; ok false
// if it can't be.
func (r *reader) value(a axml.Attr) (arsc.Value, int, bool) {
	v, d := arsc.Value{Type: a.Type, Data: a.Data, Str: a.Str}, 160
	for range 12 {
		if v.Type != axml.TypeReference {
			return v, d, true
		}
		if c, ok := androidColours[v.Data]; ok {
			return arsc.Value{Type: axml.TypeColorLo, Data: c}, 160, true
		}
		var ok bool
		if v, d, ok = r.s.Res.Pick(v.Data); !ok {
			return v, d, false
		}
	}
	return v, d, false
}

// dim is a's size in dp: a dimension, or a number (match_parent -1,
// wrap_content -2).
func (r *reader) dim(e *axml.Element, res uint32) (float64, bool) {
	a, ok := e.Attr(res)
	if !ok {
		return 0, false
	}
	v, _, ok := r.value(a)
	if !ok {
		return 0, false
	}
	switch v.Type {
	case axml.TypeDimension:
		x, unit := axml.Dimension(v.Data)
		return x * [6]float64{1, 1, 1, 160.0 / 72, 160, 160 / 25.4}[min(unit, 5)], true
	case axml.TypeIntDec, axml.TypeIntHex:
		return float64(int32(v.Data)), true
	}
	return 0, false
}

func (r *reader) int(e *axml.Element, res uint32) (int, bool) {
	a, ok := e.Attr(res)
	if !ok {
		return 0, false
	}
	v, _, ok := r.value(a)
	if !ok || v.Type < axml.TypeIntDec || v.Type > axml.TypeBool {
		return 0, false
	}
	return int(int32(v.Data)), true
}

func (r *reader) float(e *axml.Element, res uint32) float64 {
	a, ok := e.Attr(res)
	if !ok {
		return 0
	}
	v, _, ok := r.value(a)
	switch {
	case !ok:
	case v.Type == axml.TypeFloat:
		return float64(math.Float32frombits(v.Data))
	case v.Type == axml.TypeIntDec:
		return float64(int32(v.Data))
	}
	return 0
}

// colour is a colour's ARGB: a colour value, or a colour state list's
// last item.
func (r *reader) colour(a axml.Attr) (uint32, bool) {
	v, _, ok := r.value(a)
	if !ok {
		return 0, false
	}
	switch {
	case v.Type >= axml.TypeColorLo && v.Type <= axml.TypeColorHi:
		return v.Data, true
	case v.Type == axml.TypeString && strings.HasSuffix(v.Str, ".xml") && r.depth < 8:
		x := r.xml(v.Str)
		if x == nil || len(x.Kids) == 0 {
			return 0, false
		}
		r.depth++
		defer func() { r.depth-- }()
		for i := len(x.Kids) - 1; i >= 0; i-- {
			if c, ok := x.Kids[i].Attr(aColor); ok {
				return r.colour(c)
			}
		}
	}
	return 0, false
}

func (r *reader) xml(path string) *axml.Element {
	b, err := r.s.Res.Open(path)
	if err != nil {
		return nil
	}
	x, err := axml.Tree(b)
	if err != nil {
		return nil
	}
	return x
}

// picture is the picture resource id, as a phone in portrait takes it;
// nil if it is none, or can't be read.
func (r *reader) picture(id uint32) *picture {
	v, d, ok := r.s.Res.Pick(id)
	if !ok {
		return nil
	}
	return r.file(v, d)
}

func (r *reader) file(v arsc.Value, density int) *picture {
	if v.Type != axml.TypeString {
		return nil
	}
	lower := strings.ToLower(v.Str)
	if !strings.HasSuffix(lower, ".png") && !strings.HasSuffix(lower, ".jpg") && !strings.HasSuffix(lower, ".jpeg") {
		if strings.HasSuffix(lower, ".xml") { // a bitmap or nine-patch of a picture
			if d := r.drawableXML(r.xml(v.Str)); d != nil && d.pic != nil {
				return d.pic
			}
		}
		return nil
	}
	if p, ok := r.cache[v.Str]; ok {
		return p
	}
	var p *picture
	if b, err := r.s.Res.Open(v.Str); err == nil {
		p = decode(b, density)
	}
	r.cache[v.Str] = p
	return p
}

// drawable is the drawable of attribute a: a colour, a picture or a
// drawable's XML.
func (r *reader) drawable(a axml.Attr) *drawable {
	if r.depth > 8 {
		return nil
	}
	r.depth++
	defer func() { r.depth-- }()
	v, d, ok := r.value(a)
	switch {
	case !ok:
		return nil
	case v.Type >= axml.TypeColorLo && v.Type <= axml.TypeColorHi:
		return &drawable{colour: v.Data, hasCol: true}
	case v.Type != axml.TypeString:
		return nil
	case strings.HasSuffix(strings.ToLower(v.Str), ".xml"):
		return r.drawableXML(r.xml(v.Str))
	}
	if p := r.file(v, d); p != nil {
		return &drawable{pic: p}
	}
	return nil
}

// drawableXML reads a drawable's XML: a bitmap or nine-patch, a
// layer-list, a colour, an inset of one.
func (r *reader) drawableXML(x *axml.Element) *drawable {
	if x == nil || r.depth > 8 {
		return nil
	}
	r.depth++
	defer func() { r.depth-- }()
	own := func(e *axml.Element) *drawable {
		if a, ok := e.Attr(aDrawable); ok {
			return r.drawable(a)
		}
		if len(e.Kids) > 0 {
			return r.drawableXML(e.Kids[0])
		}
		return nil
	}
	switch x.Name {
	case "bitmap", "nine-patch":
		a, ok := x.Attr(aSrc)
		if !ok {
			return nil
		}
		d := r.drawable(a)
		if d == nil || d.pic == nil {
			return nil
		}
		t, _ := r.int(x, aTileMode)
		return &drawable{pic: d.pic, tile: t > 0}
	case "layer-list":
		out := &drawable{}
		for _, it := range x.Kids {
			if d := own(it); d != nil {
				out.layers = append(out.layers, d)
			}
		}
		if len(out.layers) == 0 {
			return nil
		}
		return out
	case "color":
		if a, ok := x.Attr(aColor); ok {
			if c, ok := r.colour(a); ok {
				return &drawable{colour: c, hasCol: true}
			}
		}
	case "inset", "clip", "scale", "rotate", "selector":
		for _, k := range x.Kids {
			if d := own(k); d != nil {
				return d
			}
		}
		return own(x)
	}
	return nil
}

// kindOf is the kind of view a layout element's name is.
func kindOf(name string, kids int) string {
	base := name[strings.LastIndex(name, ".")+1:]
	switch {
	case strings.HasSuffix(base, "ImageView") || strings.HasSuffix(base, "ImageButton"):
		return "image"
	case strings.HasSuffix(base, "TextView") || base == "Button" || strings.HasSuffix(base, "Button"):
		return "text"
	case base == "LinearLayout":
		return "linear"
	case kids > 0 || strings.HasSuffix(base, "Layout"):
		return "frame"
	}
	return "view"
}

// edges reads four sides' sizes: all, then each, a start or end the
// left or right where the side has none of its own.
func (r *reader) edges(e *axml.Element, all, l, t, rt, b, s, en uint32) [4]float64 {
	var out [4]float64
	if x, ok := r.dim(e, all); ok {
		out = [4]float64{x, x, x, x}
	}
	for i, k := range [4][2]uint32{{l, s}, {t, 0}, {rt, en}, {b, 0}} {
		if x, ok := r.dim(e, k[0]); ok {
			out[i] = x
		} else if x, ok := r.dim(e, k[1]); ok && k[1] != 0 {
			out[i] = x
		}
	}
	return out
}

// node reads layout element e.
func (r *reader) node(e *axml.Element, depth int) *node {
	if e == nil || depth > maxNodes {
		return nil
	}
	n := &node{kind: kindOf(e.Name, len(e.Kids)), w: wrapContent, h: wrapContent, scale: 3, textSize: 14, textColor: 0xff000000}
	if a, ok := e.Attr(aID); ok && a.Type == axml.TypeReference {
		n.id = a.Data
	}
	if v, ok := r.dim(e, aWidth); ok {
		n.w = v
	}
	if v, ok := r.dim(e, aHeight); ok {
		n.h = v
	}
	n.lg, _ = r.int(e, aLayoutGravity)
	n.g, _ = r.int(e, aGravity)
	o, _ := r.int(e, aOrientation)
	n.vertical = o == 1
	n.weight = r.float(e, aWeight)
	n.m = r.edges(e, aMargin, aMarginLeft, aMarginTop, aMarginRight, aMarginBottom, aMarginStart, aMarginEnd)
	n.p = r.edges(e, aPadding, aPaddingLeft, aPaddingTop, aPaddingRight, aPaddingBottom, aPaddingStart, aPaddingEnd)
	if v, ok := r.int(e, aVisibility); ok {
		n.vis = [3]int{0, 4, 8}[min(max(v, 0), 2)]
	}
	if a, ok := e.Attr(aBackground); ok {
		n.bg = r.drawable(a)
	}
	set, coded := r.s.Set[n.id]
	if n.id == 0 {
		coded = false
	}
	if coded && set.HasVis {
		n.vis = set.Vis
	}
	if n.kind == "image" {
		switch {
		case coded && set.HasImg:
			if set.Img != 0 {
				n.pic = r.picture(set.Img)
			}
		default:
			if a, ok := e.Attr(aSrc); ok {
				if d := r.drawable(a); d != nil {
					n.pic = d.pic
					for d.pic == nil && len(d.layers) > 0 { // a layer-list: its last layer
						d = d.layers[len(d.layers)-1]
						n.pic = d.pic
					}
				}
			}
		}
		if st, ok := r.int(e, aScaleType); ok {
			n.scale = st
		}
	}
	if n.kind == "text" {
		if a, ok := e.Attr(aText); ok {
			if v, _, ok := r.value(a); ok && v.Type == axml.TypeString {
				n.text = v.Str
			}
		}
		if coded && set.HasText {
			n.text = set.Text
		}
		if v, ok := r.dim(e, aTextSize); ok && v > 0 {
			n.textSize = v
		}
		if a, ok := e.Attr(aTextColor); ok {
			if c, ok := r.colour(a); ok {
				n.textColor = c
			}
		}
		if coded && set.Font != "" && r.s.Font != nil {
			if f := r.s.Font(set.Font); f != nil {
				n.fonts = append(n.fonts, f)
			}
		}
		if r.s.System != nil {
			n.fonts = append(n.fonts, r.s.System)
		}
	}
	for _, k := range e.Kids {
		if c := r.node(k, depth+1); c != nil {
			n.kids = append(n.kids, c)
		}
	}
	return n
}
