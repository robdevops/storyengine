package xnb

import (
	"image"
	"image/color"
	"image/draw"

	"github.com/robdevops/storyengine/internal/resample"
)

// Crop is img cropped to the bounding box of its pixels with alpha above
// 0, or img itself if it has none, or is a box already.
func Crop(img image.Image) image.Image {
	b := img.Bounds()
	x0, y0, x1, y1 := b.Max.X, b.Max.Y, b.Min.X, b.Min.Y
	mark := func(x, y int) {
		x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x+1), max(y1, y+1)
	}
	if r, ok := img.(*image.RGBA); ok {
		for y := b.Min.Y; y < b.Max.Y; y++ {
			o := r.PixOffset(b.Min.X, y)
			row := r.Pix[o : o+4*b.Dx()]
			for i := 3; i < len(row); i += 4 {
				if row[i] != 0 {
					mark(b.Min.X+i/4, y)
				}
			}
		}
	} else {
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				if _, _, _, a := img.At(x, y).RGBA(); a != 0 {
					mark(x, y)
				}
			}
		}
	}
	box := image.Rect(x0, y0, x1, y1)
	if x0 >= x1 {
		box = image.Rectangle{}
	}
	if box.Empty() || box == b {
		return img
	}
	if s, ok := img.(interface {
		SubImage(image.Rectangle) image.Image
	}); ok {
		return s.SubImage(box)
	}
	out := image.NewRGBA(box)
	draw.Draw(out, box, img, box.Min, draw.Src)
	return out
}

// seeThrough is the share of a layer's cropped box with alpha below 255
// above which the layer is taken as the one on top.
const seeThrough = 0.05

// Compose draws picture layers as one: each is cropped first, and the
// one on top is the only one with alpha below 255 in more than 5% of
// its box, else the first. A layer with no pixel above alpha 0 is never
// on top unless all are such. The picture is that layer's size. Each other
// layer, in order, is scaled to cover it, keeping its aspect, then by
// underScale (1 if not above 0), centred on opaque black; the top one
// goes over them. top is the top layer's index; Compose of no layers is
// nil, -1.
func Compose(layers []*image.RGBA, underScale float64) (img image.Image, top int) {
	if len(layers) == 0 {
		return nil, -1
	}
	if underScale <= 0 {
		underScale = 1
	}
	cropped := make([]*image.RGBA, len(layers))
	top, first := -1, -1
	for i, l := range layers {
		cropped[i] = resample.RGBA(Crop(l))
		if blank(cropped[i]) {
			continue
		}
		if first < 0 {
			first = i
		}
		if translucent(cropped[i]) > seeThrough {
			if top >= 0 {
				top = -2 // undecided
			} else if top == -1 {
				top = i
			}
		}
	}
	if top < 0 {
		top = max(first, 0)
	}
	if len(layers) == 1 {
		return cropped[0], 0
	}
	t := cropped[top]
	cw, ch := float64(t.Rect.Dx()), float64(t.Rect.Dy())
	canvas := image.NewRGBA(t.Rect)
	draw.Draw(canvas, canvas.Rect, image.NewUniform(color.RGBA{A: 255}), image.Point{}, draw.Src)
	for i, l := range cropped {
		if i == top || blank(l) {
			continue
		}
		bw, bh := float64(l.Rect.Dx()), float64(l.Rect.Dy())
		s := max(cw/bw, ch/bh) * underScale
		w, h := bw*s, bh*s
		resample.Draw(canvas, l, l.Rect, (cw-w)/2, (ch-h)/2, w, h, canvas.Rect)
	}
	draw.Draw(canvas, canvas.Rect, t, t.Rect.Min, draw.Over)
	return canvas, top
}

// translucent is the share of m's pixels with alpha below 255.
func translucent(m *image.RGBA) float64 {
	b := m.Rect
	if b.Empty() {
		return 0
	}
	n := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		o := m.PixOffset(b.Min.X, y)
		row := m.Pix[o : o+4*b.Dx()]
		for i := 3; i < len(row); i += 4 {
			if row[i] != 255 {
				n++
			}
		}
	}
	return float64(n) / float64(b.Dx()*b.Dy())
}

// blank is whether m has no pixel with alpha above 0.
func blank(m *image.RGBA) bool {
	b := m.Rect
	for y := b.Min.Y; y < b.Max.Y; y++ {
		o := m.PixOffset(b.Min.X, y)
		row := m.Pix[o : o+4*b.Dx()]
		for i := 3; i < len(row); i += 4 {
			if row[i] != 0 {
				return false
			}
		}
	}
	return true
}
