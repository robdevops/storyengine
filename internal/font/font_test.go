package font

import (
	"image"
	"image/color"
	"testing"

	"github.com/robdevops/storyengine/internal/font/fonttest"
)

// TestDraw: a glyph drawn where its outline is, placed by its advance;
// a character no font has takes no room; the next font in the list
// draws what the first lacks.
func TestDraw(t *testing.T) {
	f, err := Parse(fonttest.Square('A'))
	if err != nil {
		t.Fatal(err)
	}
	if !f.Has('A') || f.Has('Z') {
		t.Error("the font's characters")
	}
	if a, d := f.Metrics(100); a != 80 || d != 20 {
		t.Errorf("metrics %v %v", a, d)
	}
	if w := Width([]*Font{f}, "AZA", 100); w != 120 {
		t.Errorf("width %v", w)
	}
	img := image.NewRGBA(image.Rect(0, 0, 140, 100))
	end := Draw(img, []*Font{f}, "AZA", 10, 90, 100, color.Black, img.Bounds())
	if end != 130 {
		t.Errorf("the end %v", end)
	}
	for _, c := range []struct {
		x, y int
		ink  bool
	}{{35, 55, true}, {11, 21, true}, {65, 55, false}, {95, 55, true}, {35, 15, false}, {35, 95, false}, {125, 55, false}} {
		if ink := img.RGBAAt(c.x, c.y).A == 255; ink != c.ink {
			t.Errorf("(%d, %d): ink %v", c.x, c.y, ink)
		}
	}
	sys := System()
	if sys == nil || !sys.Has('Z') {
		t.Fatal("no system font")
	}
	if sys.Name() != "Roboto-Regular" || f.Name() != "" {
		t.Errorf("names %q, %q", sys.Name(), f.Name())
	}
	img = image.NewRGBA(image.Rect(0, 0, 200, 100))
	Draw(img, []*Font{f, sys}, "AZ", 0, 80, 100, color.Black, img.Bounds())
	ink := 0
	for x := 70; x < 200; x++ {
		for y := range 100 {
			if img.RGBAAt(x, y).A > 128 {
				ink++
			}
		}
	}
	if ink < 200 {
		t.Errorf("the second font's Z: %d pixels", ink)
	}
	if _, err := Parse([]byte("not a font")); err != ErrFormat {
		t.Errorf("not a font: %v", err)
	}
}

// FuzzParse: no file, however damaged, makes the reader or the drawing
// panic.
func FuzzParse(f *testing.F) {
	f.Add(fonttest.Square('A'))
	f.Fuzz(func(t *testing.T, b []byte) {
		ft, err := Parse(b)
		if err != nil {
			return
		}
		img := image.NewRGBA(image.Rect(0, 0, 32, 32))
		Draw(img, []*Font{ft}, "AZ", 0, 24, 24, color.Black, img.Bounds())
	})
}
