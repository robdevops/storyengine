package crunchtest

import "encoding/binary"

// Half is the color of half an ETC block, 5 bits each of red, green and
// blue, and its table of steps.
type Half struct{ R, G, B, Table uint8 }

// apart is whether b is too far from a to be given as a step from it.
func (a Half) apart(b Half) bool {
	far := func(x, y uint8) bool { d := int(y) - int(x); return d < -4 || d > 3 }
	return far(a.R, b.R) || far(a.G, b.G) || far(a.B, b.B)
}

// ETC is an ETC1 block of two halves, b beside a, or below it if flip,
// and 16 selectors down each column in turn. Halves too far apart are
// kept in 4 bits a color, so each of theirs has to be even.
func ETC(a, b Half, flip bool, sel [16]uint8) []byte {
	out := make([]byte, 8)
	for i, c := range [3][2]uint8{{a.R, b.R}, {a.G, b.G}, {a.B, b.B}} {
		if a.apart(b) {
			out[i] = c[0]>>1<<4 | c[1]>>0x1
		} else {
			out[i] = c[0]<<3 | (c[1]-c[0])&7
		}
	}
	out[3] = a.Table<<5 | b.Table<<2
	if !a.apart(b) {
		out[3] |= 2
	}
	if flip {
		out[3] |= 1
	}
	var hi, lo uint16
	for i, v := range sel {
		hi |= uint16(v>>1&0x1) << i
		lo |= uint16(v&1) << i
	}
	binary.BigEndian.PutUint16(out[4:], hi)
	binary.BigEndian.PutUint16(out[6:], lo)
	return out
}

// EAC is the alpha half of an ETC2 block: its alpha, its step and table,
// and 16 selectors down each column in turn.
func EAC(base, step uint8, sel [16]uint8) []byte {
	v := uint64(base)<<56 | uint64(step)<<48
	for i, s := range sel {
		v |= uint64(s&7) << (45 - 3*i)
	}
	return binary.BigEndian.AppendUint64(nil, v)
}

// halves are the two halves of an ETC1 block, and whether they lie one
// above the other.
func halves(p []byte) (a, b Half, flip bool) {
	var x, y [3]uint8
	for i := range 3 {
		if p[3]&2 != 0 {
			x[i] = p[i] >> 3
			y[i] = x[i] + p[i]&7
			if p[i]&4 != 0 {
				y[i] -= 8
			}
		} else {
			x[i], y[i] = p[i]>>4<<1, p[i]&15<<1
		}
	}
	return Half{x[0], x[1], x[2], p[3] >> 5}, Half{y[0], y[1], y[2], p[3] >> 2 & 7}, p[3]&1 != 0
}

// EncodeETC is a crunch file of one level, w by h pixels, of the blocks
// given, a row of them at a time: ETC1's, or with alpha ETC2's.
func EncodeETC(w, h int, alpha bool, blocks []byte) []byte {
	bx, by := (w+3)/4, (h+3)/4
	bs := 8
	if alpha {
		bs = 16
	}
	type blk struct {
		first, second, csel, alpha, asel int
		flip                             bool
	}
	var colors []Half
	var csels []uint32
	var alphas []uint16
	var asels []uint64
	bl := make([]blk, bx*by)
	for i := range bl {
		p := blocks[i*bs:]
		b := &bl[i]
		at := p[bs-8:]
		x, y, flip := halves(at)
		b.first, b.second, b.flip = index(&colors, x), index(&colors, y), flip
		// Selectors go along the way the halves are split.
		place := func(k int) int {
			if flip {
				return k%4*4 + k/4
			}
			return k
		}
		hi, lo := binary.BigEndian.Uint16(at[4:]), binary.BigEndian.Uint16(at[6:])
		var lin uint32
		for k := range 16 {
			v := [4]uint32{2, 3, 1, 0}[hi>>k&1<<0x1|lo>>k&1] // darkest first
			lin |= v << (2 * place(k))
		}
		b.csel = index(&csels, lin)
		if alpha {
			v := binary.BigEndian.Uint64(p)
			b.alpha = index(&alphas, uint16(p[0])|uint16(p[1])<<8)
			var lin uint64
			for k := range 16 {
				s := v >> (45 - 3*k) & 7
				if s <= 3 {
					s = 3 - s
				}
				lin |= s << (3 * place(k))
			}
			b.asel = index(&asels, lin)
		}
	}

	// The palettes.
	pals := []*Bits{{}, {}, {}, {}}
	c := coded{n: []int{32}}
	var prev Half
	for _, e := range colors {
		for _, v := range []uint8{e.R - prev.R, e.G - prev.G, e.B - prev.B, e.Table - prev.Table} {
			c.add(0, int(v&31))
		}
		prev = e
	}
	c.write(pals[0])
	c = coded{n: []int{16}}
	for i, s := range csels {
		if i > 0 {
			s ^= csels[i-1]
		}
		for j := 0; j < 32; j += 4 {
			c.add(0, int(s>>j&15))
		}
	}
	c.write(pals[1])
	if alpha {
		c = coded{n: []int{256}}
		var last uint16
		for _, e := range alphas {
			c.add(0, int(uint8(e-last)))
			c.add(0, int(uint8(e>>8-last>>8)))
			last = e
		}
		c.write(pals[2])
		c = coded{n: []int{64}}
		for i, s := range asels {
			if i > 0 {
				s ^= asels[i-1]
			}
			for j := 0; j < 48; j += 6 {
				c.add(0, int(s>>j&63))
			}
		}
		c.write(pals[3])
	}

	// The level: first where each block's halves come from, which a
	// block's reference and that of the one below say together.
	ws, hs := (bx+1)&^0x1, (by+1)&^0x1
	type ends struct{ color, alpha int }
	type cell struct{ first, second ends }
	type step struct {
		ref, color, alpha, second int
		b                         blk
	}
	buf, steps := make([]cell, ws), make([]step, ws*hs)
	var at, diagonal ends
	for y := range hs {
		for x := range ws {
			s := &steps[y*ws+x]
			if x < bx && y < by {
				s.b = bl[y*bx+x]
			} else {
				s.b = blk{first: at.color, second: at.color, alpha: at.alpha, flip: true}
			}
			first := ends{s.b.first, s.b.alpha}
			switch first {
			case at:
				s.ref = 1
			case buf[x].first:
				s.ref = 2
			case diagonal:
				s.ref = 3
			default:
				s.color = (first.color - at.color + len(colors)) % len(colors)
				if alpha {
					s.alpha = (first.alpha - at.alpha + len(alphas)) % len(alphas)
				}
			}
			if !s.b.flip {
				s.ref |= 8
			} else if s.b.second != s.b.first {
				s.ref |= 4
			}
			s.second = (s.b.second - s.b.first + len(colors)) % len(colors)
			at = ends{s.b.second, s.b.alpha}
			diagonal = buf[x].second
			buf[x] = cell{first, at}
		}
	}
	lv := coded{n: []int{256, len(colors), len(csels), max(1, len(alphas)), max(1, len(asels))}}
	for i, s := range steps {
		if i/ws%2 == 0 {
			low := steps[i+ws].ref
			lv.add(0, s.ref&3|low&3<<2|s.ref>>2<<4|low>>2<<6)
		}
		if s.ref&3 == 0 {
			lv.add(1, s.color)
			if alpha {
				lv.add(3, s.alpha)
			}
		}
		lv.add(2, s.b.csel)
		if alpha {
			lv.add(4, s.b.asel)
		}
		if s.ref>>2 != 0 {
			lv.add(1, s.second)
		}
	}
	kind := byte(10)
	if alpha {
		kind = 12
	}
	return file(w, h, kind, alpha, pals, []int{len(colors), len(csels), len(alphas), len(asels)}, lv)
}
