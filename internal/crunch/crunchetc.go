package crunch

import "encoding/binary"

// Crunch files of ETC blocks. An ETC block has two halves, side by side
// or one above the other, each with a color and a table of its own, so
// the file keeps one color an endpoint and names two for each block.

// etcEndpoints reads the colors: red, green and blue of 5 bits, then the
// table, a byte each from the lowest.
func (d *decoder) etcEndpoints(r *bits, n int) error {
	var dm model
	if err := r.model(&dm); err != nil {
		return err
	}
	d.colors = make([]uint32, n)
	var c uint32
	for i := range d.colors {
		for at := 0; at < 32; at += 8 {
			v, err := r.decode(&dm)
			if err != nil {
				return err
			}
			c += uint32(v) << at
		}
		c &= 0x1F1F1F1F
		d.colors[i] = c
	}
	return nil
}

// etcSelectors is a block's selectors as ETC has them, down each column
// in turn, from s, in the linear order (darkest to lightest) along
// what the halves are split by: rows of pixels if flip, else columns.
func etcSelectors(s uint32, flip bool) uint32 {
	var out uint32
	for k := range 16 { // k: the pixel's place in ETC's order
		at := k
		if flip {
			at = k%4*4 + k/4
		}
		v := s >> (2 * at) & 3
		// 0 is the most below, 1 a little below, 2 a little above, 3 the most
		// above: ETC's 3, 2, 0 and 1.
		e := [4]uint32{3, 2, 0, 1}[v]
		out |= e>>1<<(16+k) | e&1<<k
	}
	return out
}

// etcAlphaSelectors reads the alpha selectors: of each, first those of a
// block split by columns, then those of one split by rows, as 6 bytes
// most significant first.
func (d *decoder) etcAlphaSelectors(r *bits, n int) error {
	var dm model
	if err := r.model(&dm); err != nil {
		return err
	}
	d.alphaSels = make([]uint16, 6*n)
	var pairs [8]int
	for i := range n {
		var sel [2]uint64
		for p := range 16 {
			if p%2 == 0 {
				v, err := r.decode(&dm)
				if err != nil {
					return err
				}
				pairs[p/2] ^= v
			}
			v := uint64(pairs[p/2] >> (p % 2 * 3) & 7)
			if v <= 3 { // the steps down, the largest first
				v = 3 - v
			}
			sel[0] |= v << (45 - 3*p)
			sel[1] |= v << (45 - 3*(p%4*4+p/4))
		}
		for k, s := range sel {
			for j := range 3 {
				d.alphaSels[6*i+3*k+j] = uint16(s >> (32 - 16*j))
			}
		}
	}
	return nil
}

// unpackETC decodes a level's ETC blocks, bx by by of them, into out.
// Blocks come in pairs, one above the other, each pair's first symbol
// saying of both where the first half's endpoint comes from, as in
// unpack, or from the block above and to the left, and whether the
// second half has one of its own and how the halves lie.
func (d *decoder) unpackETC(level, out []byte, bx, by int, alpha bool) error {
	r := &bits{b: level}
	width, height := (bx+1)&^0x1, (by+1)&^0x1
	type ends struct{ color, alpha int }
	type above struct {
		ref           int
		first, second ends // the endpoints of the block's halves
	}
	buf := make([]above, width)
	var at, diagonal ends
	nColor, nAlpha := len(d.colors), len(d.alphas)
	step := func(m *model, v *int, n int) error {
		s, err := r.decode(m)
		if err != nil {
			return err
		}
		if *v += s; *v >= n {
			*v -= n
		}
		return nil
	}
	bs := 8
	if alpha {
		bs = 16
	}
	for y := range height {
		for x := range width {
			cell := &buf[x]
			ref := cell.ref
			if y&1 == 0 {
				g, err := r.decode(&d.reference)
				if err != nil {
					return err
				}
				ref, cell.ref = g&3|g>>2&12, g>>2&3|g>>4&12
			}
			switch ref & 3 {
			case 0:
				if err := step(&d.endpoint[0], &at.color, nColor); err != nil {
					return err
				}
				if alpha {
					if err := step(&d.endpoint[1], &at.alpha, nAlpha); err != nil {
						return err
					}
				}
				cell.first = at
			case 1:
				cell.first = at
			case 3:
				at = diagonal
				cell.first = at
			default:
				at = cell.first
			}
			first := at
			cs, err := r.decode(&d.selector[0])
			if err != nil {
				return err
			}
			as := 0
			if alpha {
				if as, err = r.decode(&d.selector[1]); err != nil {
					return err
				}
			}
			if ref>>2 != 0 {
				if err := step(&d.endpoint[0], &at.color, nColor); err != nil {
					return err
				}
			}
			diagonal, cell.second = cell.second, at
			if first.color >= nColor || at.color >= nColor || cs >= len(d.colorSels) || alpha && (first.alpha >= nAlpha || 6*as >= len(d.alphaSels)) {
				return ErrFormat
			}
			if x >= bx || y >= by {
				continue
			}
			flip := ref>>3 == 0
			p := out[(y*bx+x)*bs:]
			if alpha {
				sel := d.alphaSels[6*as:]
				if flip {
					sel = sel[3:]
				}
				binary.LittleEndian.PutUint16(p, d.alphas[first.alpha])
				for j := range 3 {
					binary.BigEndian.PutUint16(p[2+0x2*j:], sel[j])
				}
				p = p[8:]
			}
			binary.BigEndian.PutUint32(p, etcHead(d.colors[first.color], d.colors[at.color], flip))
			binary.BigEndian.PutUint32(p[4:], etcSelectors(d.colorSels[cs], flip))
		}
	}
	return nil
}

// etcHead is the first half of an ETC1 block of the endpoints a and b:
// the second color as steps from the first where it is near enough, else
// both in 4 bits.
func etcHead(a, b uint32, flip bool) uint32 {
	diff := true
	for i := 0; i < 24; i += 8 {
		if s := int(b>>i&31) - int(a>>i&31); s < -4 || s > 3 {
			diff = false
		}
	}
	h := a>>24&7<<5 | b>>24&7<<2
	if diff {
		h |= 2
	}
	if flip {
		h |= 1
	}
	for i := 0; i < 24; i += 8 { // red first, in the highest byte
		x, y := a>>i&31, b>>i&31
		if diff {
			h |= (x<<3 | (y-x)&7) << (24 - i)
		} else {
			h |= (x>>1<<4 | y>>1) << (24 - i)
		}
	}
	return h
}
