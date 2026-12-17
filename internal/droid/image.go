package droid

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
	"math"
)

// picture is a picture decoded, as premultiplied RGBA, with the density
// its file is for and, for a 9-patch, its stretch areas.
type picture struct {
	img     *image.RGBA
	density int
	np      *ninePatch
}

// ninePatch is a compiled 9-patch's stretch areas, in its pixels: pairs
// of start and end, across and down.
type ninePatch struct {
	xs, ys []int
}

// decode decodes a PNG or JPEG picture; nil if it can't be (a WebP, for
// one).
func decode(b []byte, density int) *picture {
	im, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil
	}
	r := im.Bounds()
	if r.Dx() <= 0 || r.Dy() <= 0 || r.Dx() > maxSide || r.Dy() > maxSide {
		return nil
	}
	rgba, ok := im.(*image.RGBA)
	if !ok || r.Min != (image.Point{}) {
		rgba = image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
		draw.Draw(rgba, rgba.Bounds(), im, r.Min, draw.Src)
	}
	return &picture{img: rgba, density: density, np: npTc(b)}
}

// maxSide is the most pixels a picture read may be on a side.
const maxSide = 8192

// npTc is a compiled 9-patch's stretch areas, from its PNG's npTc chunk;
// nil if it has none.
func npTc(b []byte) *ninePatch {
	if len(b) < 8 || !bytes.Equal(b[:8], []byte("\x89PNG\r\n\x1a\n")) {
		return nil
	}
	for o := 8; o+8 <= len(b); {
		n := int(binary.BigEndian.Uint32(b[o:]))
		if n < 0 || o+12+n > len(b) {
			return nil
		}
		if string(b[o+4:o+8]) == "npTc" {
			c := b[o+8 : o+8+n]
			if len(c) < 32 {
				return nil
			}
			nx, ny := int(c[1]), int(c[2])
			if 32+4*(nx+ny) > len(c) {
				return nil
			}
			p := &ninePatch{}
			for i := range nx {
				p.xs = append(p.xs, int(int32(binary.BigEndian.Uint32(c[32+4*i:]))))
			}
			for i := range ny {
				p.ys = append(p.ys, int(int32(binary.BigEndian.Uint32(c[32+4*nx+4*i:]))))
			}
			return p
		}
		if string(b[o+4:o+8]) == "IDAT" {
			return nil
		}
		o += 12 + n
	}
	return nil
}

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

// drawScaled draws the area sr of src onto dst over what is there,
// stretched to the rectangle at (x, y) of size w by h, in pixels, within
// clip.
func drawScaled(dst *image.RGBA, src *image.RGBA, sr image.Rectangle, x, y, w, h float64, clip image.Rectangle) {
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

// encodePNG is img as a PNG, compressed as small as it can be.
func encodePNG(img image.Image) []byte {
	var b bytes.Buffer
	e := png.Encoder{CompressionLevel: png.BestCompression}
	if err := e.Encode(&b, img); err != nil {
		return nil
	}
	return b.Bytes()
}

// Fit is the picture draw draws, width pixels across, as a PNG, or, if
// that is over limit bytes, a JPEG; if that is over too, drawn again at
// 0.85 times the width, and again, down to minWidth: the file and its
// MIME type. False if it is over limit even then.
func Fit(draw func(width int) *image.RGBA, width, minWidth, limit int) ([]byte, string, bool) {
	for w := width; ; w = int(float64(w) * 0.85) {
		w = max(w, minWidth)
		img := draw(w)
		if b := encodePNG(img); b != nil && len(b) <= limit {
			return b, "image/png", true
		}
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err == nil && buf.Len() <= limit {
			return buf.Bytes(), "image/jpeg", true
		}
		if w == minWidth {
			return nil, "", false
		}
	}
}
