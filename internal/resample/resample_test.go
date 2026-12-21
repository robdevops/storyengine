package resample

import (
	"image"
	"image/color"
	"testing"
)

func fill(m *image.RGBA, r image.Rectangle, c color.RGBA) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			m.SetRGBA(x, y, c)
		}
	}
}

// TestScaleShrinkAverages: a pixel shrunk takes the average of the source
// pixels it covers, alpha weighted.
func TestScaleShrinkAverages(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 4, 2))
	fill(src, image.Rect(0, 0, 2, 2), color.RGBA{255, 0, 0, 255})
	fill(src, image.Rect(2, 0, 4, 2), color.RGBA{0, 0, 0, 0})
	got := Scale(src, 2, 1)
	if got.Rect != image.Rect(0, 0, 2, 1) {
		t.Fatalf("bounds %v", got.Rect)
	}
	if c := got.RGBAAt(0, 0); c != (color.RGBA{255, 0, 0, 255}) {
		t.Errorf("left %v", c)
	}
	if c := got.RGBAAt(1, 0); c != (color.RGBA{0, 0, 0, 0}) {
		t.Errorf("right %v", c)
	}
	half := Scale(src, 1, 1).RGBAAt(0, 0)
	if half.A < 127 || half.A > 128 || half.R != half.A || half.G != 0 || half.B != 0 {
		t.Errorf("half covered %v", half)
	}
}

// TestScaleEnlargeBlends: a picture enlarged blends its two nearest
// pixels, and keeps its edges.
func TestScaleEnlargeBlends(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	src.SetRGBA(0, 0, color.RGBA{0, 0, 0, 255})
	src.SetRGBA(1, 0, color.RGBA{200, 200, 200, 255})
	got := Scale(src, 8, 1)
	if got.RGBAAt(0, 0).R != 0 || got.RGBAAt(7, 0).R != 200 {
		t.Errorf("edges %v %v", got.RGBAAt(0, 0), got.RGBAAt(7, 0))
	}
	for x := 1; x < 8; x++ {
		if got.RGBAAt(x, 0).R < got.RGBAAt(x-1, 0).R {
			t.Fatalf("not a blend at %d: %v", x, got.Pix)
		}
	}
}

// TestScaleNonRGBA: a non-premultiplied picture not at the origin is
// scaled from its own bounds.
func TestScaleNonRGBA(t *testing.T) {
	src := image.NewNRGBA(image.Rect(3, 3, 5, 5))
	for y := 3; y < 5; y++ {
		for x := 3; x < 5; x++ {
			src.SetNRGBA(x, y, color.NRGBA{0, 255, 0, 128})
		}
	}
	c := Scale(src, 1, 1).RGBAAt(0, 0)
	if c.G < 127 || c.G > 128 || c.A < 127 || c.A > 128 {
		t.Errorf("got %v", c)
	}
	if !Scale(src, 0, 4).Rect.Empty() {
		t.Error("an empty size drawn")
	}
}

// TestDrawOver: a picture drawn over another, in a rectangle of the
// other, covers it there by its alpha and leaves the rest.
func TestDrawOver(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	fill(dst, dst.Rect, color.RGBA{0, 0, 255, 255})
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	src.SetRGBA(0, 0, color.RGBA{128, 0, 0, 128}) // half see-through red
	Draw(dst, src, src.Rect, 2, 2, 2, 2, dst.Rect)
	if c := dst.RGBAAt(0, 0); c != (color.RGBA{0, 0, 255, 255}) {
		t.Errorf("outside %v", c)
	}
	c := dst.RGBAAt(3, 3)
	if c.R != 128 || c.B < 126 || c.B > 128 || c.A != 255 {
		t.Errorf("inside %v", c)
	}
}
