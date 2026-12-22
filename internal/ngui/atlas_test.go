package ngui_test

import (
	"errors"
	"image"
	"image/color"
	"testing"

	"github.com/robdevops/storyengine/internal/ngui"
)

func TestCut(t *testing.T) {
	m := image.NewNRGBA(image.Rect(0, 0, 4, 3))
	for y := range 3 {
		for x := range 4 {
			m.SetNRGBA(x, y, color.NRGBA{uint8(x), uint8(y), 1, 255})
		}
	}
	for _, c := range []struct {
		name string
		s    ngui.Sprite
		w, h int
		at   map[image.Point]image.Point // picture's pixel: texture's, or none if missing
	}{
		{"inside", ngui.Sprite{X: 1, Y: 1, W: 2, H: 2}, 2, 2,
			map[image.Point]image.Point{{0, 0}: {1, 1}, {1, 0}: {2, 1}, {0, 1}: {1, 2}, {1, 1}: {2, 2}}},
		{"padded", ngui.Sprite{X: 3, Y: 0, W: 1, H: 1, PadLeft: 2, PadBottom: 1}, 3, 2,
			map[image.Point]image.Point{{2, 0}: {3, 0}}},
		{"past the edge", ngui.Sprite{X: 3, Y: 2, W: 2, H: 2}, 2, 2,
			map[image.Point]image.Point{{0, 0}: {3, 2}}},
	} {
		p, err := ngui.Cut(m, c.s)
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if p.Rect.Dx() != c.w || p.Rect.Dy() != c.h {
			t.Errorf("%s: %v, want %dx%d", c.name, p.Rect, c.w, c.h)
			continue
		}
		for y := range c.h {
			for x := range c.w {
				got := p.NRGBAAt(x, y)
				from, ok := c.at[image.Point{x, y}]
				switch {
				case !ok && got.A != 0:
					t.Errorf("%s: %d,%d is %v, want transparent", c.name, x, y, got)
				case ok && (int(got.R) != from.X || int(got.G) != from.Y || got.A != 255):
					t.Errorf("%s: %d,%d is %v, want the texture's %v", c.name, x, y, got, from)
				}
			}
		}
	}
}

func TestCutTooBig(t *testing.T) {
	m := image.NewNRGBA(image.Rect(0, 0, 4, 3))
	for _, s := range []ngui.Sprite{
		{W: 50000, H: 50000},
		{W: 1, H: 1, PadLeft: 1<<31 - 1, PadRight: 1<<31 - 1},
		{W: 1, H: 1, PadTop: 1 << 13},
		{W: 1, H: -1},
		{W: 1, H: 1, PadBottom: -1},
	} {
		if p, err := ngui.Cut(m, s); !errors.Is(err, ngui.ErrAtlas) {
			t.Errorf("%+v: %v and %v, want ErrAtlas", s, p.Bounds(), err)
		}
	}
	if p, err := ngui.Cut(m, ngui.Sprite{W: 1, H: 1, PadLeft: 1<<13 - 1}); err != nil || p.Rect.Dx() != 1<<13 {
		t.Errorf("a sprite as wide as allowed: %v", err)
	}
}
