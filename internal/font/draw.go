package font

import (
	"image"
	"image/color"
	"math"
	"slices"
)

// Metrics are the font's ascent and descent at size px, pixels per em:
// the ascent above the baseline and the descent below it, both positive.
func (f *Font) Metrics(px float64) (ascent, descent float64) {
	s := px / float64(f.unitsPerEm)
	return float64(f.ascent) * s, -float64(f.descent) * s
}

// pick is the font of fonts that has a glyph for r, and the glyph; nil
// if none has.
func pick(fonts []*Font, r rune) (*Font, int) {
	for _, f := range fonts {
		if f == nil {
			continue
		}
		if g := f.Index(r); g != 0 {
			return f, g
		}
	}
	return nil, 0
}

// Width is the width of text at size px drawn in the first of fonts that
// has each character; a character none has takes no room.
func Width(fonts []*Font, text string, px float64) float64 {
	w := 0.0
	for _, r := range text {
		if f, g := pick(fonts, r); f != nil {
			w += float64(f.advance(g)) * px / float64(f.unitsPerEm)
		}
	}
	return w
}

// Draw draws text onto dst in colour c, at size px, its baseline's start
// at (x, y), each character in the first of fonts that has it (a
// character none has is left out), within clip. It is the x after it.
func Draw(dst *image.RGBA, fonts []*Font, text string, x, y, px float64, c color.Color, clip image.Rectangle) float64 {
	var edges []edge
	for _, r := range text {
		f, g := pick(fonts, r)
		if f == nil {
			continue
		}
		s := px / float64(f.unitsPerEm)
		ox := x
		edges = flatten(edges, f.outline(g), func(p [2]float64) [2]float64 { return [2]float64{ox + p[0]*s, y - p[1]*s} })
		x += float64(f.advance(g)) * s
	}
	fill(dst, edges, c, clip.Intersect(dst.Bounds()))
	return x
}

// edge is a line of an outline, in pixels, y down.
type edge struct{ x0, y0, x1, y1 float64 }

// flatten adds the outline segs, placed by at, as lines.
func flatten(out []edge, segs []Segment, at func([2]float64) [2]float64) []edge {
	var cur, start [2]float64
	line := func(p [2]float64) {
		if p != cur {
			out = append(out, edge{cur[0], cur[1], p[0], p[1]})
		}
		cur = p
	}
	closeIt := func() {
		if cur != start {
			line(start)
		}
	}
	for _, sg := range segs {
		switch sg.Op {
		case MoveTo:
			closeIt()
			cur = at(sg.P[0])
			start = cur
		case LineTo:
			line(at(sg.P[0]))
		case QuadTo:
			p0, p1, p2 := cur, at(sg.P[0]), at(sg.P[1])
			n := steps(p0, p1, p2, p2)
			for k := 1; k <= n; k++ {
				t := float64(k) / float64(n)
				u := 1 - t
				line([2]float64{u*u*p0[0] + 2*u*t*p1[0] + t*t*p2[0], u*u*p0[1] + 2*u*t*p1[1] + t*t*p2[1]})
			}
		case CubicTo:
			p0, p1, p2, p3 := cur, at(sg.P[0]), at(sg.P[1]), at(sg.P[2])
			n := steps(p0, p1, p2, p3)
			for k := 1; k <= n; k++ {
				t := float64(k) / float64(n)
				u := 1 - t
				line([2]float64{u*u*u*p0[0] + 3*u*u*t*p1[0] + 3*u*t*t*p2[0] + t*t*t*p3[0],
					u*u*u*p0[1] + 3*u*u*t*p1[1] + 3*u*t*t*p2[1] + t*t*t*p3[1]})
			}
		}
	}
	closeIt()
	return out
}

// steps is the lines a curve through these points is drawn as: more
// for a longer one.
func steps(a, b, c, d [2]float64) int {
	l := math.Hypot(b[0]-a[0], b[1]-a[1]) + math.Hypot(c[0]-b[0], c[1]-b[1]) + math.Hypot(d[0]-c[0], d[1]-c[1])
	return min(max(int(l/3), 2), 32)
}

// sub is the rows sampled in each row of pixels.
const sub = 4

// fill fills the outline of edges onto dst in colour c, by the non-zero
// winding rule, within clip: each pixel covered as much as the outline
// covers it, sampled in sub rows, each exactly across.
func fill(dst *image.RGBA, edges []edge, c color.Color, clip image.Rectangle) {
	if len(edges) == 0 || clip.Empty() {
		return
	}
	minY, maxY := math.Inf(1), math.Inf(-1)
	for _, e := range edges {
		minY, maxY = min(minY, e.y0, e.y1), max(maxY, e.y0, e.y1)
	}
	y0, y1 := max(int(math.Floor(minY)), clip.Min.Y), min(int(math.Ceil(maxY)), clip.Max.Y)
	if y0 >= y1 {
		return
	}
	w := clip.Dx()
	cover := make([]float64, w+1)
	type cross struct {
		x   float64
		dir int
	}
	var xs []cross
	r, g, b, a := c.RGBA()
	for y := y0; y < y1; y++ {
		clear(cover)
		any := false
		for k := range sub {
			sy := float64(y) + (float64(k)+0.5)/sub
			xs = xs[:0]
			for _, e := range edges {
				if (e.y0 <= sy) == (e.y1 <= sy) {
					continue
				}
				t := (sy - e.y0) / (e.y1 - e.y0)
				d := 1
				if e.y1 < e.y0 {
					d = -1
				}
				xs = append(xs, cross{e.x0 + t*(e.x1-e.x0), d})
			}
			slices.SortFunc(xs, func(p, q cross) int {
				switch {
				case p.x < q.x:
					return -1
				case p.x > q.x:
					return 1
				}
				return 0
			})
			wind := 0
			for i, x := range xs {
				wind += x.dir
				if wind != 0 && i+1 < len(xs) {
					span(cover, x.x-float64(clip.Min.X), xs[i+1].x-float64(clip.Min.X), w, 1.0/sub)
					any = true
				}
			}
		}
		if !any {
			continue
		}
		for i := range w {
			cv := min(cover[i], 1)
			if cv <= 0 {
				continue
			}
			o := dst.PixOffset(clip.Min.X+i, y)
			al := float64(a) / 0xffff * cv
			p := dst.Pix[o : o+4 : o+4]
			for ch, v := range [3]uint32{r, g, b} { // c's channels are premultiplied by its alpha already
				p[ch] = uint8(float64(v>>8)*cv + float64(p[ch])*(1-al) + 0.5)
			}
			p[3] = uint8(255*al + float64(p[3])*(1-al) + 0.5)
		}
	}
}

// span adds weight times how much of each pixel the span from x0 to x1
// covers to cover, w pixels wide.
func span(cover []float64, x0, x1 float64, w int, weight float64) {
	x0, x1 = max(x0, 0), min(x1, float64(w))
	if x1 <= x0 {
		return
	}
	i0, i1 := int(x0), int(x1)
	if i0 == i1 {
		cover[i0] += (x1 - x0) * weight
		return
	}
	cover[i0] += (float64(i0+1) - x0) * weight
	for i := i0 + 1; i < i1; i++ {
		cover[i] += weight
	}
	if i1 < w {
		cover[i1] += (x1 - float64(i1)) * weight
	}
}
