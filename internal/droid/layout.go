package droid

import (
	"image"
	"image/color"
	"math"

	"github.com/robdevops/storyengine/internal/font"
	"github.com/robdevops/storyengine/internal/resample"
)

// size is a picture's size in dp: its pixels at the density its file is
// for.
func (p *picture) size() (float64, float64) {
	s := 160 / float64(max(p.density, 1))
	b := p.img.Bounds()
	return float64(b.Dx()) * s, float64(b.Dy()) * s
}

// content is the size n's own content takes: its picture's, its text's.
func (n *node) content() (float64, float64) {
	switch {
	case n.kind == "image" && n.pic != nil:
		return n.pic.size()
	case n.kind == "text":
		a, d := 0.0, 0.0
		if len(n.fonts) > 0 {
			a, d = n.fonts[0].Metrics(n.textSize)
		} else {
			a, d = n.textSize*0.93, n.textSize*0.24
		}
		return font.Width(n.fonts, n.text, n.textSize), a + d
	}
	return 0, 0
}

// measure works out n's size, in dp, within aw by ah available to it,
// its margins left out; fw or fh, if not negative, is a size it must
// take. A gone view takes none.
func (n *node) measure(aw, ah float64, fw, fh float64) {
	if n.vis == 8 {
		n.mw, n.mh = 0, 0
		return
	}
	own := func(spec, avail, force float64) float64 {
		switch {
		case force >= 0:
			return force
		case spec >= 0:
			return spec
		case spec == matchParent:
			return max(avail, 0)
		}
		return -1
	}
	w, h := own(n.w, aw, fw), own(n.h, ah, fh)
	iw, ih := aw, ah
	if w >= 0 {
		iw = w
	}
	if h >= 0 {
		ih = h
	}
	iw, ih = iw-n.p[0]-n.p[2], ih-n.p[1]-n.p[3]
	cw, ch := n.content()
	switch n.kind {
	case "linear":
		cw, ch = n.measureLinear(iw, ih, w >= 0, h >= 0)
	default:
		for _, k := range n.kids {
			k.measure(iw-k.m[0]-k.m[2], ih-k.m[1]-k.m[3], -1, -1)
			if k.vis != 8 {
				cw, ch = max(cw, k.mw+k.m[0]+k.m[2]), max(ch, k.mh+k.m[1]+k.m[3])
			}
		}
	}
	if w < 0 {
		w = min(cw+n.p[0]+n.p[2], max(aw, 0))
	}
	if h < 0 {
		h = min(ch+n.p[1]+n.p[3], max(ah, 0))
	}
	n.mw, n.mh = w, h
	if n.kind != "linear" { // children that match a parent that wraps them: again, at its size
		iw, ih = w-n.p[0]-n.p[2], h-n.p[1]-n.p[3]
		for _, k := range n.kids {
			if k.w == matchParent || k.h == matchParent {
				k.measure(iw-k.m[0]-k.m[2], ih-k.m[1]-k.m[3], -1, -1)
			}
		}
	}
}

// measureLinear measures a LinearLayout's children within iw by ih, its
// inside: those with a weight share what the others leave along its
// axis, if its own size there is set. It is the size they take.
func (n *node) measureLinear(iw, ih float64, setW, setH bool) (float64, float64) {
	main, cross := ih, iw
	setMain := setH
	if !n.vertical {
		main, cross, setMain = iw, ih, setW
	}
	mm := func(k *node) (float64, float64) { // a child's margins along and across
		if n.vertical {
			return k.m[1] + k.m[3], k.m[0] + k.m[2]
		}
		return k.m[0] + k.m[2], k.m[1] + k.m[3]
	}
	sz := func(k *node) (float64, float64) {
		if n.vertical {
			return k.mh, k.mw
		}
		return k.mw, k.mh
	}
	used, weight, maxCross := 0.0, 0.0, 0.0
	for _, k := range n.kids {
		if k.vis == 8 {
			k.mw, k.mh = 0, 0
			continue
		}
		a, c := mm(k)
		if n.vertical {
			k.measure(cross-c, max(main-used-a, 0), -1, -1)
		} else {
			k.measure(max(main-used-a, 0), cross-c, -1, -1)
		}
		s, x := sz(k)
		used += s + a
		weight += max(k.weight, 0)
		maxCross = max(maxCross, x+c)
	}
	if left := main - used; setMain && weight > 0 && left != 0 {
		used = 0
		for _, k := range n.kids {
			if k.vis == 8 {
				continue
			}
			a, c := mm(k)
			s, _ := sz(k)
			if k.weight > 0 {
				s = max(s+left*k.weight/weight, 0)
				if n.vertical {
					k.measure(cross-c, s, -1, s)
				} else {
					k.measure(s, cross-c, s, -1)
				}
			}
			s, x := sz(k)
			used += s + a
			maxCross = max(maxCross, x+c)
		}
	}
	for _, k := range n.kids { // children matching across: at the layout's size across
		_, c := mm(k)
		if k.vis != 8 && (n.vertical && k.w == matchParent || !n.vertical && k.h == matchParent) {
			if n.vertical {
				k.measure(cross-c, k.mh, -1, k.mh)
			} else {
				k.measure(k.mw, cross-c, k.mw, -1)
			}
		}
	}
	if n.vertical {
		return maxCross, used
	}
	return used, maxCross
}

// The gravity bits: across, centre 0x01, left 0x03, right 0x05; down,
// centre 0x10, top 0x30, bottom 0x50.
func hGravity(at, room, s float64, g int) float64 {
	switch g & 7 {
	case 1:
		return at + (room-s)/2
	case 5:
		return at + room - s
	}
	return at
}

func vGravity(at, room, s float64, g int) float64 {
	switch g & 0x70 {
	case 0x10:
		return at + (room-s)/2
	case 0x50:
		return at + room - s
	}
	return at
}

// place puts n at (x, y), and its children within it.
func (n *node) place(x, y float64) {
	n.x, n.y = x, y
	cx, cy := x+n.p[0], y+n.p[1]
	cw, ch := n.mw-n.p[0]-n.p[2], n.mh-n.p[1]-n.p[3]
	if n.kind != "linear" {
		for _, k := range n.kids {
			kx := hGravity(cx+k.m[0], cw-k.m[0]-k.m[2], k.mw, k.lg)
			ky := vGravity(cy+k.m[1], ch-k.m[1]-k.m[3], k.mh, k.lg)
			k.place(kx, ky)
		}
		return
	}
	total := 0.0
	for _, k := range n.kids {
		if k.vis == 8 {
			continue
		}
		if n.vertical {
			total += k.mh + k.m[1] + k.m[3]
		} else {
			total += k.mw + k.m[0] + k.m[2]
		}
	}
	at := 0.0
	if n.vertical {
		at = vGravity(cy, ch, total, n.g)
	} else {
		at = hGravity(cx, cw, total, n.g)
	}
	for _, k := range n.kids {
		if k.vis == 8 {
			k.place(at, at)
			continue
		}
		g := k.lg
		if g == 0 {
			g = n.g
		}
		if n.vertical {
			k.place(hGravity(cx+k.m[0], cw-k.m[0]-k.m[2], k.mw, g), at+k.m[1])
			at += k.mh + k.m[1] + k.m[3]
		} else {
			k.place(at+k.m[0], vGravity(cy+k.m[1], ch-k.m[1]-k.m[3], k.mh, g))
			at += k.mw + k.m[0] + k.m[2]
		}
	}
}

// px is a rectangle in dp, in pixels at scale.
func px(x, y, w, h, scale float64) (float64, float64, float64, float64) {
	return x * scale, y * scale, w * scale, h * scale
}

// draw draws n and its children onto img at scale pixels a dp, within
// clip, as Android clips children to their parent.
func (n *node) draw(img *image.RGBA, scale float64, clip image.Rectangle) {
	if n.vis != 0 {
		return
	}
	x, y, w, h := px(n.x, n.y, n.mw, n.mh, scale)
	box := image.Rect(int(math.Floor(x)), int(math.Floor(y)), int(math.Ceil(x+w)), int(math.Ceil(y+h)))
	clip = clip.Intersect(box)
	if clip.Empty() {
		return
	}
	if n.bg != nil {
		n.bg.paint(img, x, y, w, h, scale, clip)
	}
	cx, cy, cw, ch := px(n.x+n.p[0], n.y+n.p[1], n.mw-n.p[0]-n.p[2], n.mh-n.p[1]-n.p[3], scale)
	if n.kind == "image" && n.pic != nil && cw > 0 && ch > 0 {
		pw, ph := n.pic.size()
		pw, ph = pw*scale, ph*scale
		dx, dy, dw, dh := cx, cy, pw, ph
		fit := func(s float64, at int) { // at: 0 start, 1 centre, 2 end
			dw, dh = pw*s, ph*s
			dx, dy = cx+(cw-dw)*float64(at)/2, cy+(ch-dh)*float64(at)/2
		}
		switch n.scale {
		case 1: // fitXY
			dw, dh = cw, ch
		case 2, 3, 4: // fitStart, fitCenter, fitEnd
			fit(min(cw/pw, ch/ph), n.scale-2)
		case 5: // center
			fit(1, 1)
		case 6: // centerCrop
			fit(max(cw/pw, ch/ph), 1)
		case 7: // centerInside
			fit(min(1, cw/pw, ch/ph), 1)
		}
		inner := clip.Intersect(image.Rect(int(math.Floor(cx)), int(math.Floor(cy)), int(math.Ceil(cx+cw)), int(math.Ceil(cy+ch))))
		resample.Draw(img, n.pic.img, n.pic.img.Bounds(), dx, dy, dw, dh, inner)
	}
	if n.kind == "text" && n.text != "" && len(n.fonts) > 0 {
		size := n.textSize * scale
		a, d := n.fonts[0].Metrics(size)
		tw := font.Width(n.fonts, n.text, size)
		g := n.g
		if g == 0 {
			g = 0x33
		}
		tx := hGravity(cx, cw, tw, g)
		ty := vGravity(cy, ch, a+d, g) + a
		c := n.textColor
		font.Draw(img, n.fonts, n.text, tx, ty, size, color.NRGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), uint8(c >> 24)}, clip)
	}
	for _, k := range n.kids {
		k.draw(img, scale, clip)
	}
}

// paint paints a background over the rectangle at (x, y), w by h pixels.
func (d *drawable) paint(img *image.RGBA, x, y, w, h, scale float64, clip image.Rectangle) {
	switch {
	case d.layers != nil:
		for _, l := range d.layers {
			l.paint(img, x, y, w, h, scale, clip)
		}
	case d.hasCol:
		fillRect(img, clip, d.colour)
	case d.pic != nil && d.tile:
		pw, ph := d.pic.size()
		pw, ph = pw*scale, ph*scale
		if pw < 1 || ph < 1 {
			return
		}
		tile := image.NewRGBA(image.Rect(0, 0, int(math.Ceil(pw)), int(math.Ceil(ph))))
		resample.Draw(tile, d.pic.img, d.pic.img.Bounds(), 0, 0, pw, ph, tile.Bounds())
		for ty := y; ty < y+h; ty += ph {
			for tx := x; tx < x+w; tx += pw {
				resample.Draw(img, tile, image.Rect(0, 0, int(math.Ceil(pw)), int(math.Ceil(ph))), tx, ty, math.Ceil(pw), math.Ceil(ph), clip)
			}
		}
	case d.pic != nil && d.pic.np != nil:
		d.pic.nine(img, x, y, w, h, scale, clip)
	case d.pic != nil:
		resample.Draw(img, d.pic.img, d.pic.img.Bounds(), x, y, w, h, clip)
	}
}

// fillRect fills r with colour c, ARGB, over what is there.
func fillRect(img *image.RGBA, r image.Rectangle, c uint32) {
	a := float64(c>>24) / 255
	if a == 0 {
		return
	}
	col := [3]float64{float64(c >> 16 & 0xff), float64(c >> 8 & 0xff), float64(c & 0xff)}
	r = r.Intersect(img.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			o := img.PixOffset(x, y)
			p := img.Pix[o : o+4 : o+4]
			for k := range 3 {
				p[k] = uint8(col[k]*a + float64(p[k])*(1-a) + 0.5)
			}
			p[3] = uint8(255*a + float64(p[3])*(1-a) + 0.5)
		}
	}
}

// part is a part of a 9-patch along one axis: its source pixels, and
// where it is drawn.
type part struct {
	s0, s1 int
	d0, d1 float64
}

// parts is a 9-patch's parts along an axis of n source pixels, its
// stretch areas divs, drawn over length from at: the fixed parts at
// fixed pixels a source pixel, the stretched sharing the rest.
func parts(n int, divs []int, at, length, fixed float64) []part {
	var out []part
	stretchSrc, fixedLen := 0, 0.0
	prev := 0
	type span struct {
		s0, s1  int
		stretch bool
	}
	var spans []span
	for i := 0; i+1 < len(divs); i += 2 {
		a, b := min(max(divs[i], prev), n), min(max(divs[i+1], divs[i]), n)
		if a > prev {
			spans = append(spans, span{prev, a, false})
		}
		if b > a {
			spans = append(spans, span{a, b, true})
		}
		prev = b
	}
	if prev < n {
		spans = append(spans, span{prev, n, false})
	}
	for _, s := range spans {
		if s.stretch {
			stretchSrc += s.s1 - s.s0
		} else {
			fixedLen += float64(s.s1-s.s0) * fixed
		}
	}
	room := max(length-fixedLen, 0)
	for _, s := range spans {
		l := float64(s.s1-s.s0) * fixed
		if s.stretch {
			l = room * float64(s.s1-s.s0) / float64(max(stretchSrc, 1))
		}
		out = append(out, part{s.s0, s.s1, at, at + l})
		at += l
	}
	return out
}

// nine draws a 9-patch picture over the rectangle at (x, y), w by h
// pixels.
func (p *picture) nine(img *image.RGBA, x, y, w, h, scale float64, clip image.Rectangle) {
	b := p.img.Bounds()
	fixed := 160 / float64(max(p.density, 1)) * scale
	for _, row := range parts(b.Dy(), p.np.ys, y, h, fixed) {
		for _, col := range parts(b.Dx(), p.np.xs, x, w, fixed) {
			resample.Draw(img, p.img, image.Rect(col.s0, row.s0, col.s1, row.s1), col.d0, row.d0, col.d1-col.d0, row.d1-row.d0, clip)
		}
	}
}
