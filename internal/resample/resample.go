// Package resample draws a picture scaled: shrunk by averaging the
// source pixels each pixel covers, enlarged by blending the two nearest.
package resample

import (
	"image"
	"image/draw"
	"math"
)

// tap is a source pixel and its weight, for one pixel drawn.
type tap struct {
	at int
	w  float64
}

// taps is, for each of the n pixels from start that a source of srcLen
// pixels covers, drawn at pos with size length (in pixels, as floats),
// the source pixels it takes: by how much of each it covers when
// shrinking, between the two nearest when enlarging.
func taps(start, n int, pos, length float64, srcLen int) [][]tap {
	out := make([][]tap, n)
	scale := float64(srcLen) / length // source pixels for each pixel drawn
	for i := range n {
		x0 := (float64(start+i) - pos) * scale
		x1 := x0 + scale
		if scale > 1 {
			var ts []tap
			sum := 0.0
			for s := max(int(math.Floor(x0)), 0); s < min(int(math.Ceil(x1)), srcLen); s++ {
				w := min(x1, float64(s+1)) - max(x0, float64(s))
				if w > 0 {
					ts = append(ts, tap{s, w})
					sum += w
				}
			}
			for k := range ts {
				ts[k].w /= sum
			}
			out[i] = ts
			continue
		}
		c := (x0+x1)/2 - 0.5
		s := int(math.Floor(c))
		f := c - float64(s)
		a, b := min(max(s, 0), srcLen-1), min(max(s+1, 0), srcLen-1)
		if a == b {
			out[i] = []tap{{a, 1}}
		} else {
			out[i] = []tap{{a, 1 - f}, {b, f}}
		}
	}
	return out
}

// Draw draws the area sr of src onto dst over what is there,
// stretched to the rectangle at (x, y) of size w by h, in pixels, within
// clip.
func Draw(dst *image.RGBA, src *image.RGBA, sr image.Rectangle, x, y, w, h float64, clip image.Rectangle) {
	if w <= 0 || h <= 0 || sr.Empty() {
		return
	}
	r := image.Rect(int(math.Floor(x)), int(math.Floor(y)), int(math.Ceil(x+w)), int(math.Ceil(y+h))).Intersect(clip).Intersect(dst.Bounds())
	if r.Empty() {
		return
	}
	cols := taps(r.Min.X, r.Dx(), x, w, sr.Dx())
	rows := taps(r.Min.Y, r.Dy(), y, h, sr.Dy())
	// the coverage of the edges' pixels, as the rectangle's edges cut them
	cover := func(p, a, b float64) float64 { return max(0, min(p+1, b)-max(p, a)) }
	for j, row := range rows {
		py := r.Min.Y + j
		cy := cover(float64(py), y, y+h)
		for i, col := range cols {
			px := r.Min.X + i
			cv := cy * cover(float64(px), x, x+w)
			if cv <= 0 {
				continue
			}
			var acc [4]float64
			for _, ty := range row {
				so := src.PixOffset(sr.Min.X, sr.Min.Y+ty.at)
				for _, tx := range col {
					p := src.Pix[so+4*tx.at : so+4*tx.at+4]
					wt := ty.w * tx.w
					acc[0] += float64(p[0]) * wt
					acc[1] += float64(p[1]) * wt
					acc[2] += float64(p[2]) * wt
					acc[3] += float64(p[3]) * wt
				}
			}
			o := dst.PixOffset(px, py)
			d := dst.Pix[o : o+4 : o+4]
			a := acc[3] * cv / 255
			for k := range 3 {
				d[k] = uint8(min(255, acc[k]*cv+float64(d[k])*(1-a)+0.5))
			}
			d[3] = uint8(min(255, acc[3]*cv+float64(d[3])*(1-a)+0.5))
		}
	}
}

// Scale is src's bounds drawn w by h pixels, as premultiplied RGBA; an
// empty picture if w or h is not above 0.
func Scale(src image.Image, w, h int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, max(w, 0), max(h, 0)))
	if dst.Rect.Empty() || src.Bounds().Empty() {
		return dst
	}
	Draw(dst, RGBA(src), src.Bounds().Sub(src.Bounds().Min), 0, 0, float64(w), float64(h), dst.Rect)
	return dst
}

// RGBA is m as premultiplied RGBA, m itself if it is so already, at the
// origin.
func RGBA(m image.Image) *image.RGBA {
	if r, ok := m.(*image.RGBA); ok && r.Rect.Min == (image.Point{}) {
		return r
	}
	b := m.Bounds()
	r := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(r, r.Rect, m, b.Min, draw.Src)
	return r
}
