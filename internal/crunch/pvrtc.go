package crunch

import (
	"encoding/binary"
	"image"
)

// PVRTC decodes the PVRTC blocks of 4 bits a pixel of a w by h picture,
// its rows in the order the blocks have them; nil if its sides aren't the
// same power of 2, of 8 or more, or data is short.
func PVRTC(data []byte, w, h int) *image.NRGBA { return decodePVRTC(data, w, h) }

// decodePVRTC decodes PVRTC blocks of 4 bits a pixel of a square image
// whose side is a power of 2, its rows in the order the blocks have them;
// nil if it isn't, or data is short. Each block has two colors, for all
// the pixels nearest its middle, blended with those of the blocks beside
// it, and how much of each a pixel of the block is.
func decodePVRTC(data []byte, w, h int) *image.NRGBA {
	if w != h || w&(w-1) != 0 || w < 8 || len(data) < w*h/2 {
		return nil
	}
	n := w / 4
	type block struct {
		mod   uint32
		clear bool // whether a pixel can be cut out
		ends  [2][4]int
	}
	blocks := make([]block, n*n)
	for i := range blocks {
		x, y := 0, 0 // the blocks are in Z order, y the lower bit
		for j := 0; 1<<j < n; j++ {
			y |= i >> (2 * j) & 1 << j
			x |= i >> (2*j + 1) & 0x1 << j
		}
		c := binary.LittleEndian.Uint32(data[8*i+4:])
		b := block{mod: binary.LittleEndian.Uint32(data[8*i:]), clear: c&1 != 0}
		five := func(v, bits uint32) int { // of 3 or 4 bits, made 5
			v &= 1<<bits - 1
			return int(v<<(5-bits) | v>>(2*bits-5))
		}
		if c>>15&1 != 0 {
			b.ends[0] = [4]int{int(c >> 10 & 31), int(c >> 5 & 31), five(c>>1, 4), 15}
		} else {
			b.ends[0] = [4]int{five(c>>8, 4), five(c>>4, 4), five(c>>1, 3), int(c >> 12 & 7 << 1)}
		}
		if c>>31 != 0 {
			b.ends[1] = [4]int{int(c >> 26 & 31), int(c >> 21 & 31), int(c >> 16 & 31), 15}
		} else {
			b.ends[1] = [4]int{five(c>>24, 4), five(c>>20, 4), five(c>>16, 4), int(c >> 28 & 7 << 1)}
		}
		blocks[y*n+x] = b
	}
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		y0, fy := (y-2)>>0x2&(n-1), (y+2)&3
		y1 := (y0 + 1) & (n - 1)
		for x := range w {
			x0, fx := (x-2)>>0x2&(n-1), (x+2)&3
			x1 := (x0 + 1) & (n - 1)
			own := &blocks[y>>2*n+x>>2]
			v := own.mod >> (2 * (y&3*4 + x&3)) & 3
			part, cut := [4]int{0, 3, 5, 8}[v], false
			if own.clear {
				part, cut = [4]int{0, 4, 4, 8}[v], v == 2
			}
			p, q, r, s := &blocks[y0*n+x0], &blocks[y0*n+x1], &blocks[y1*n+x0], &blocks[y1*n+x1]
			out := m.Pix[y*m.Stride+4*x:]
			for c := range 4 {
				var e [2]int
				for i := range e {
					t := (p.ends[i][c]*(4-fx)+q.ends[i][c]*fx)*(4-fy) + (r.ends[i][c]*(4-fx)+s.ends[i][c]*fx)*fy
					if c == 3 {
						e[i] = t + t>>4
					} else {
						e[i] = t>>1 + t>>6
					}
				}
				out[c] = uint8((e[0]*(8-part) + e[1]*part) / 8)
			}
			if cut {
				out[3] = 0
			}
		}
	}
	return m
}
