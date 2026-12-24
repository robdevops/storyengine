package nib

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	"github.com/robdevops/storyengine/internal/font"
	"github.com/robdevops/storyengine/internal/resample"
)

// View is a view: where it is in the one it is in, in points, and what
// it shows. ID is its place in the file.
type View struct {
	ID            int
	X, Y, W, H    float64
	Hidden, Clips bool
	Alpha         float64
	Back          color.NRGBA
	Picture       string // the name of one of the app's
	button        bool   // its picture is as large as it is, in the middle
	mode          int    // how its picture fills it
	Text, Font    string // its font by the name that goes by
	size          float64
	colour        color.NRGBA
	align         int
	shrinks       bool
	least         float64 // the least its text shrinks to, of 1
	Kids          []*View
	fromX, fromY  float64 // where its own top left is, for its kids
}

// The ways a picture fills a view, and a line of text lies in one.
const (
	modeFill = 0
	modeFit  = 1
	modeCrop = 2

	alignCentre = 1
	alignRight  = 2
)

const (
	maxDepth = 32
	maxViews = 1 << 12
	ownSize  = 17 // a label's text's, if the file has none
)

// View is the view of n's screen, with those in it; nil if it has none.
func (n *Nib) View() *View {
	outlets, _ := n.Outlets()
	at, ok := outlets["view"]
	if !ok {
		return nil
	}
	left := maxViews
	return n.view(at, 0, &left)
}

func (n *Nib) view(k, depth int, left *int) *View {
	box, centre := n.numbers(k, "UIBounds", 4), n.numbers(k, "UICenter", 2)
	if *left--; box == nil || depth > maxDepth || *left < 0 || n.class(k) == "_UILayoutGuide" {
		return nil
	}
	w, h := box[2], box[3]
	if centre == nil {
		centre = []float64{w / 2, h / 2}
	}
	v := &View{ID: k, X: centre[0] - w/2, Y: centre[1] - h/2, W: w, H: h, fromX: box[0], fromY: box[1],
		Hidden: n.whether(k, "UIHidden"), Clips: n.whether(k, "UIClipsToBounds"), Alpha: 1, Back: n.colour(n.to(k, "UIBackgroundColor"))}
	if n.get(k, "UIAlpha") != nil {
		v.Alpha = max(0, min(1, n.number(k, "UIAlpha")))
	}
	switch n.class(k) {
	case "UIImageView":
		v.Picture, v.mode = n.text(n.to(k, "UIImage"), "UIResourceName"), int(n.number(k, "UIContentMode"))
	case "UIButton":
		v.button = true
		states := n.list(k, "UIButtonStatefulContent") // by a number, 0 for its usual state
		for i := 0; i+1 < len(states); i += 2 {
			if n.number(states[i], "NS.intval") == 0 {
				v.Picture = n.text(n.to(states[i+1], "UIImage"), "UIResourceName")
			}
		}
	case "UILabel":
		f := n.to(k, "UIFont")
		v.Text, v.Font, v.size = n.text(k, "UIText"), n.text(f, "UIFontName"), n.number(f, "UIFontPointSize")
		if !(v.size > 0 && v.size < 1<<10) {
			v.size = ownSize
		}
		v.colour, v.align = color.NRGBA{A: 255}, int(n.number(k, "UITextAlignment"))
		if c := n.to(k, "UITextColor"); c >= 0 {
			v.colour = n.colour(c)
		}
		v.shrinks, v.least = n.whether(k, "UIAdjustsFontSizeToFit"), max(0.1, n.number(k, "UIMinimumScaleFactor"))
	}
	for _, kid := range n.list(k, "UISubviews") {
		if x := n.view(kid, depth+1, left); x != nil {
			v.Kids = append(v.Kids, x)
		}
	}
	return v
}

// colour is the colour object k is, none if it is none.
func (n *Nib) colour(k int) color.NRGBA {
	part := func(key string) uint8 { return uint8(max(0, min(1, n.number(k, key)))*255 + 0.5) }
	switch {
	case n.class(k) != "UIColor":
		return color.NRGBA{}
	case n.get(k, "UIWhite") != nil:
		w := part("UIWhite")
		return color.NRGBA{w, w, w, part("UIAlpha")}
	}
	return color.NRGBA{part("UIRed"), part("UIGreen"), part("UIBlue"), part("UIAlpha")}
}

// Assets is where a view's pictures and fonts are found, by name: a
// picture and how many of its pixels are a point, nil for none; the fonts
// a text is drawn with, the first that has each character.
type Assets interface {
	Picture(name string) (*image.RGBA, float64)
	Fonts(name string) []*font.Font
}

// Draw draws v, width pixels across, on black: what is within the views
// in it, as a phone's narrower screen has none of the empty room beside
// them.
func Draw(v *View, width int, with Assets) *image.RGBA {
	x0, y0, x1, y1 := v.shown()
	scale := float64(width) / (x1 - x0)
	height := int(math.Round((y1 - y0) * scale))
	if !(height > 0 && height <= maxHeights*width) {
		x0, y0, scale, height = 0, 0, 1, width
	}
	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(dst, dst.Rect, image.Black, image.Point{}, draw.Src)
	d := drawer{dst, scale, with}
	d.view(v, -v.X-x0, -v.Y-y0, 1, dst.Rect)
	return dst
}

const maxHeights = 8 // the most times as high as it is wide a picture is

// shown is the part of v that the views in it that show are in, all of
// it if none does.
func (v *View) shown() (x0, y0, x1, y1 float64) {
	x0, y0, x1, y1 = v.W, v.H, 0, 0
	for _, k := range v.Kids {
		if x, y := k.X-v.fromX, k.Y-v.fromY; !k.Hidden && k.W > 0 && k.H > 0 {
			x0, y0, x1, y1 = min(x0, max(0, x)), min(y0, max(0, y)), max(x1, min(v.W, x+k.W)), max(y1, min(v.H, y+k.H))
		}
	}
	if x0 >= x1 || y0 >= y1 {
		return 0, 0, max(1, v.W), max(1, v.H)
	}
	return x0, y0, x1, y1
}

type drawer struct {
	dst   *image.RGBA
	scale float64
	with  Assets
}

// view draws v, in a view whose top left is at (ox, oy), in points, and
// that lets alpha of it through, within clip.
func (d drawer) view(v *View, ox, oy, alpha float64, clip image.Rectangle) {
	if alpha *= v.Alpha; v.Hidden || alpha == 0 {
		return
	}
	x, y := (ox+v.X)*d.scale, (oy+v.Y)*d.scale
	w, h := v.W*d.scale, v.H*d.scale
	box := image.Rect(int(math.Round(x)), int(math.Round(y)), int(math.Round(x+w)), int(math.Round(y+h))).Intersect(clip)
	if v.Clips {
		clip = box
	}
	if back := faint(v.Back, alpha); back.A > 0 {
		draw.Draw(d.dst, box, image.NewUniform(back), image.Point{}, draw.Over)
	}
	if v.Picture != "" {
		d.picture(v, x, y, w, h, alpha, clip)
	}
	if v.Text != "" {
		d.text(v, x, y, w, h, alpha, clip)
	}
	for _, k := range v.Kids {
		d.view(k, ox+v.X-v.fromX, oy+v.Y-v.fromY, alpha, clip)
	}
}

func faint(c color.NRGBA, alpha float64) color.NRGBA {
	c.A = uint8(float64(c.A)*alpha + 0.5)
	return c
}

func (d drawer) picture(v *View, x, y, w, h, alpha float64, clip image.Rectangle) {
	m, per := d.with.Picture(v.Picture)
	if m == nil || m.Rect.Empty() || !(per > 0) || w <= 0 || h <= 0 {
		return
	}
	pw, ph := float64(m.Rect.Dx()), float64(m.Rect.Dy())
	fit := func(s float64) { x, y, w, h = x+(w-pw*s)/2, (h-ph*s)/2+y, pw*s, ph*s }
	switch own := d.scale / per; {
	case v.button:
		fit(min(own, w/pw, h/ph))
	case v.mode == modeFill:
	case v.mode == modeFit:
		fit(min(w/pw, h/ph))
	case v.mode == modeCrop:
		fit(max(w/pw, h/ph))
	default: // at its own size: in the middle, the only place of those there are that is drawn
		fit(own)
	}
	if alpha < 1 {
		c := image.NewRGBA(m.Rect)
		draw.DrawMask(c, c.Rect, m, m.Rect.Min, image.NewUniform(color.Alpha{uint8(alpha*255 + 0.5)}), image.Point{}, draw.Src)
		m = c
	}
	resample.Draw(d.dst, m, m.Rect, x, y, w, h, clip)
}

// text draws v's text as one line, halfway down: smaller if it is too
// long and v's shrinks, and then cut short, with "…".
func (d drawer) text(v *View, x, y, w, h, alpha float64, clip image.Rectangle) {
	fonts := d.with.Fonts(v.Font)
	if len(fonts) == 0 || fonts[0] == nil {
		return
	}
	px, text := v.size*d.scale, v.Text
	wide := font.Width(fonts, text, px)
	if v.shrinks && wide > w {
		px *= max(v.least, w/wide)
		wide = font.Width(fonts, text, px)
	}
	const more = "…"
	for r := []rune(text); wide > w*1.001 && len(r) > 0; wide = font.Width(fonts, text, px) {
		r = r[:len(r)-1]
		text = string(r) + more
	}
	switch v.align {
	case alignCentre:
		x += (w - wide) / 2
	case alignRight:
		x += w - wide
	}
	up, down := fonts[0].Metrics(px)
	font.Draw(d.dst, fonts, text, x, y+(h-up-down)/2+up, px, faint(v.colour, alpha), clip)
}
