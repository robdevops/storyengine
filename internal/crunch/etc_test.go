package crunch

import (
	"encoding/binary"
	"image/color"
	"testing"
)

// on is a bit that is set.
const on = 1

// bitsAt is a block with each value at its lowest bit's place.
func bitsAt(at ...uint64) uint64 {
	var b uint64
	for i := 0; i < len(at); i += 2 {
		b |= at[i+1] << at[i]
	}
	return b
}

// TestETC: each mode of a block, with the colours the specification
// gives, worked out by hand. Pixels go down each column in turn; Unity's
// first row is the picture's last, so a row y of a block is 3-y here.
func TestETC(t *testing.T) {
	type px struct {
		x, y int
		want color.NRGBA
	}
	for _, c := range []struct {
		name  string
		block uint64
		px    []px
	}{
		{"two colours side by side", bitsAt(60, on, 56, 15, 52, 2, 48, 0, 44, 3, 40, 8, 37, 0, 34, on, 0, on, 31, on, 15, on), []px{ // pixel 0 large, 15 minus large
			{0, 0, color.NRGBA{25, 42, 59, 255}}, {1, on, color.NRGBA{19, 36, 53, 255}},
			{2, 0, color.NRGBA{255, 5, 141, 255}}, {3, 3, color.NRGBA{238, 0, 119, 255}}}},
		{"one above the other, a step apart", bitsAt(59, 16, 56, 7, 51, 4, 48, on, 43, 0, 40, 3, 33, on, 32, on), []px{
			{3, 1, color.NRGBA{134, 35, 2, 255}}, {0, 2, color.NRGBA{125, 43, 26, 255}}}},
		// red 0 less 1 is no colour: the T mode
		{"T", bitsAt(59, 0, 56, 7, 52, on, 48, 2, 44, 4, 40, 5, 36, 6, 34, on, 33, on, 32, 0, 17, on, 1, on, 18, on, 3, on), []px{
			{0, 0, color.NRGBA{51, 17, 34, 255}}, {0, 1, color.NRGBA{68 - 11, 85 - 11, 102 - 11, 255}},
			{0, 2, color.NRGBA{68, 85, 102, 255}}, {0, 3, color.NRGBA{68 + 11, 85 + 11, 102 + 11, 255}}}},
		// green 1 less 4: the H mode
		{"H", bitsAt(59, 2, 56, 0, 52, 0, 51, on, 50, on, 47, on, 43, 4, 39, 5, 35, 6, 34, 0, 33, on, 32, on, 17, on, 1, on, 18, on, 3, on), []px{
			{0, 0, color.NRGBA{34 + 11, 11, 153 + 11, 255}}, {0, 1, color.NRGBA{57, 74, 91, 255}},
			{0, 2, color.NRGBA{79, 96, 113, 255}}, {0, 3, color.NRGBA{23, 0, 142, 255}}}},
		// blue 0 less 4: planar, black with red to the right and green down
		{"planar", bitsAt(42, on, 33, on, 34, 31, 32, on, 6, 127), []px{
			{0, 0, color.NRGBA{0, 0, 0, 255}}, {1, 0, color.NRGBA{64, 0, 0, 255}},
			{3, 2, color.NRGBA{191, 128, 0, 255}}}},
	} {
		m, err := Texture(ETCRGB4, 4, 4, binary.BigEndian.AppendUint64(nil, c.block))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		for _, p := range c.px {
			if got := m.NRGBAAt(p.x, 3-p.y); got != p.want {
				t.Errorf("%s: %d,%d is %v, not %v", c.name, p.x, p.y, got, p.want)
			}
		}
	}
	// The alpha block comes before the colour one.
	b := binary.BigEndian.AppendUint64(nil, bitsAt(56, 100, 52, 2, 48, 1, 45, 7))
	b = binary.BigEndian.AppendUint64(b, bitsAt(60, 1, 56, 1))
	m, err := Texture(ETC2RGBA8, 4, 4, b)
	if err != nil {
		t.Fatal(err)
	}
	if a, b := m.NRGBAAt(0, 3).A, m.NRGBAAt(0, 2).A; a != 100+2*12 || b != 100-2*3 {
		t.Errorf("alpha %d and %d", a, b)
	}
	if _, err := Texture(ETC2RGBA8, 5, 4, b); err == nil {
		t.Error("a texture cut short is read")
	}
}
