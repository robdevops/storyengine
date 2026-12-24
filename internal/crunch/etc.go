package crunch

import (
	"encoding/binary"
	"image"
)

// The ETC formats, which Unity builds for Android use, in 4 by 4 blocks:
// 64 bits of colour, with 64 of alpha before them in ETC2RGBA8. An ETC1
// block (ETCRGB4) is an ETC2 one that uses none of the modes ETC2 added,
// so one decoder reads both (the OpenGL ES 3.0 specification, appendix
// C).

// etcModifiers are how much a pixel of each table is lighter, by its
// index.
var etcModifiers = [8][4]int{
	{2, 8, -2, -8}, {5, 17, -5, -17}, {9, 29, -9, -29}, {13, 42, -13, -42},
	{18, 60, -18, -60}, {24, 80, -24, -80}, {33, 106, -33, -106}, {47, 183, -47, -183},
}

// etcDistances are the distances of the T and H modes.
var etcDistances = [8]int{3, 6, 11, 16, 23, 32, 41, 64}

// eacModifiers are an alpha block's tables.
var eacModifiers = [16][8]int{
	{-3, -6, -9, -15, 2, 5, 8, 14}, {-3, -7, -10, -13, 2, 6, 9, 12},
	{-2, -5, -8, -13, 1, 4, 7, 12}, {-2, -4, -6, -13, 1, 3, 5, 12},
	{-3, -6, -8, -12, 2, 5, 7, 11}, {-3, -7, -9, -11, 2, 6, 8, 10},
	{-4, -7, -8, -11, 3, 6, 7, 10}, {-3, -5, -8, -11, 2, 4, 7, 10},
	{-2, -6, -8, -10, 1, 5, 7, 9}, {-2, -5, -8, -10, 1, 4, 7, 9},
	{-2, -4, -8, -10, 1, 3, 7, 9}, {-2, -5, -7, -10, 1, 4, 6, 9},
	{-3, -4, -7, -10, 2, 3, 6, 9}, {-1, -2, -3, -10, 0, 1, 2, 9},
	{-4, -6, -8, -9, 3, 5, 7, 8}, {-3, -5, -7, -9, 2, 4, 6, 8},
}

type etcColor [3]int

func (c etcColor) add(d int) etcColor { return etcColor{c[0] + d, c[1] + d, c[2] + d} }

// decodeETC decodes blocks, in rows, of a picture w wide and h high.
func decodeETC(blocks []byte, w, h int, alpha bool) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	i := 0
	for y := 0; y < h; y += 4 {
		for x := 0; x < w; x += 4 {
			var a [16]uint8
			for k := range a {
				a[k] = 255
			}
			if alpha {
				a = eacBlock(binary.BigEndian.Uint64(blocks[i:]))
				i += 8
			}
			px := etcBlock(binary.BigEndian.Uint64(blocks[i:]))
			i += 8
			for k, c := range px { // down each column in turn
				px, py := x+k/4, y+k%4
				if px < w && py < h {
					copy(m.Pix[m.PixOffset(px, py):], []byte{clamp8(c[0]), clamp8(c[1]), clamp8(c[2]), a[k]})
				}
			}
		}
	}
	return m
}

func clamp8(v int) uint8 { return uint8(min(max(v, 0), 255)) }

// eacBlock is a block's alpha.
func eacBlock(b uint64) (out [16]uint8) {
	base, mul, table := int(b>>56), int(b>>52&15), eacModifiers[b>>48&15]
	for k := range out {
		out[k] = clamp8(base + mul*table[b>>(45-3*k)&7])
	}
	return out
}

// etcBlock is a block's colours, some past a byte's ends.
func etcBlock(b uint64) (out [16]etcColor) {
	bits := func(at, n int) int { return int(b >> at & (1<<n - 1)) }
	bit := func(at int) int { return bits(at, 1) }
	index := func(k int) int { return bit(16+k)*2 + bit(k) }
	x4 := func(v int) int { return v * 17 }
	x5 := func(v int) int { return v<<3 | v>>2 }
	var c [2]etcColor
	if bits(33, 1) == 0 {
		for i, at := range []int{60, 52, 44} {
			c[0][i], c[1][i] = x4(bits(at, 4)), x4(bits(at-4, 4))
		}
	} else {
		for i, at := range []int{59, 51, 43} {
			v, d := bits(at, 5), bits(at-3, 3)
			if d > 3 {
				d -= 8
			}
			if v+d < 0 || v+d > 31 {
				switch i {
				case 0:
					return etcT(bits, index)
				case 1:
					return etcH(bits, index)
				}
				return etcPlanar(bits)
			}
			c[0][i], c[1][i] = x5(v), x5(v+d)
		}
	}
	tables := [2]int{bits(37, 3), bits(34, 3)}
	for k := range out {
		half := k / 8 // left and right
		if bit(32) > 0 {
			half = k % 4 / 2 // or top and bottom
		}
		out[k] = c[half].add(etcModifiers[tables[half]][index(k)])
	}
	return out
}

func etcT(bits func(at, n int) int, index func(int) int) (out [16]etcColor) {
	a := etcColor{17 * (4*bits(59, 2) + bits(56, 2)), 17 * bits(52, 4), 17 * bits(48, 4)}
	b := etcColor{17 * bits(44, 4), 17 * bits(40, 4), 17 * bits(36, 4)}
	d := etcDistances[bits(34, 2)<<1|bits(32, 1)]
	return paint([4]etcColor{a, b.add(d), b, b.add(-d)}, index)
}

func etcH(bits func(at, n int) int, index func(int) int) (out [16]etcColor) {
	a := etcColor{bits(59, 4), bits(56, 3)<<1 | bits(52, 1), bits(51, 1)<<3 | bits(47, 3)}
	b := etcColor{bits(43, 4), bits(39, 4), bits(35, 4)}
	n := 4*bits(34, 1) + 2*bits(32, 1)
	if a[0]<<8|a[1]<<4|a[2] >= b[0]<<8|b[1]<<4|b[2] {
		n |= 1
	}
	d := etcDistances[n]
	for i := range a {
		a[i], b[i] = 17*a[i], 17*b[i]
	}
	return paint([4]etcColor{a.add(d), a.add(-d), b.add(d), b.add(-d)}, index)
}

func paint(p [4]etcColor, index func(int) int) (out [16]etcColor) {
	for k := range out {
		out[k] = p[index(k)]
	}
	return out
}

func etcPlanar(bits func(at, n int) int) (out [16]etcColor) {
	x6 := func(v int) int { return v<<2 | v>>4 }
	x7 := func(v int) int { return v<<1 | v>>6 }
	o := etcColor{x6(bits(57, 6)), x7(bits(56, 1)<<6 | bits(49, 6)), x6(bits(48, 1)<<5 | bits(43, 2)<<3 | bits(39, 3))}
	h := etcColor{x6(bits(34, 5)<<1 | bits(32, 1)), x7(bits(25, 7)), x6(bits(19, 6))}
	v := etcColor{x6(bits(13, 6)), x7(bits(6, 7)), x6(bits(0, 6))}
	for k := range out {
		for i := range o {
			out[k][i] = (k/4*(h[i]-o[i]) + k%4*(v[i]-o[i]) + 4*o[i] + 2) / 4 // rounded either way, one below 0 is shown as 0
		}
	}
	return out
}
