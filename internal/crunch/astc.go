package crunch

import (
	"encoding/binary"
	"image"
	mathbits "math/bits"
)

// astcSizes are the sides of the blocks of Unity's ASTC formats: those of
// a build before Unity 2019.1 with and without alpha, else one of each.
var astcSizes = map[int]int{48: 4, 49: 5, 50: 6, 51: 8, 52: 10, 53: 12, 54: 4, 55: 5, 56: 6, 57: 8, 58: 10, 59: 12}

// astcBad is the color of a block that can't be decoded, as the format
// has it.
var astcBad = [4]uint8{255, 0, 255, 255}

// astcLevels are how many values each range of the format's integer
// sequences has: the first 12 are those of weights.
var astcLevels = [...]int{2, 3, 4, 5, 6, 8, 10, 12, 16, 20, 24, 32, 40, 48, 64, 80, 96, 128, 160, 192, 256}

// astcRange is the bits of each value of a range of n levels, and what
// else it has: a trit, 3, a quint, 5, or neither, 1.
func astcRange(n int) (nbits, radix int) {
	for _, radix = range []int{1, 3, 5} {
		if n%radix == 0 && n/radix&(n/radix-1) == 0 {
			return mathbits.TrailingZeros(uint(n / radix)), radix
		}
	}
	return 0, 1
}

// astcSize is the bits count values of n levels take.
func astcSize(count, n int) int {
	b, radix := astcRange(n)
	switch radix {
	case 3:
		return count*b + (8*count+4)/5
	case 5:
		return count*b + (7*count+2)/3
	}
	return count * b
}

// bits128 is a block.
type bits128 struct{ lo, hi uint64 }

// at is the n bits, 32 at most, from bit i on; bits past the end are 0.
func (b bits128) at(i, n int) int {
	var v uint64
	switch {
	case i >= 128:
	case i >= 64:
		v = b.hi >> (i - 64)
	case i == 0:
		v = b.lo
	default:
		v = b.lo>>i | b.hi<<(64-i)
	}
	return int(v & (1<<n - 1))
}

// astcValue is a value of a sequence: its bits, and its trit or quint.
type astcValue struct{ m, d int }

// astcInts reads into out values of n levels from bit at of b, in all
// size bits, what follows them read as 0.
func astcInts(b bits128, at, n int, out []astcValue) {
	nb, radix := astcRange(n)
	end := at + astcSize(len(out), n)
	get := func(n int) int {
		n0 := min(n, max(end-at, 0))
		v := b.at(at, n0)
		at += n
		return v
	}
	switch radix {
	case 1:
		for i := range out {
			out[i] = astcValue{m: get(nb)}
		}
	case 3:
		for i := 0; i < len(out); i += 5 {
			var m [5]int
			t, sh := 0, 0
			for j, k := range [5]int{2, 0x2, 1, 2, 1} {
				m[j] = get(nb)
				t |= get(k) << sh
				sh += k
			}
			var d [5]int
			c := t & 31
			if t>>2&7 == 7 {
				c = t>>5&7<<2 | t&3
				d[3], d[4] = 2, 0x2
			} else if t>>5&3 == 3 {
				d[3], d[4] = t>>7, 2
			} else {
				d[3], d[4] = t>>5&3, t>>7
			}
			switch {
			case c&3 == 3:
				d[0], d[1], d[2] = c>>3&1<<0x1|c>>2&1&^(c>>3&1), c>>4, 2
			case c>>2&3 == 3:
				d[0], d[1], d[2] = c&3, 2, 0x2
			default:
				d[0], d[1], d[2] = c>>1&0x1<<1|c&1&^(c>>1&0x1), c>>2&3, c>>4
			}
			for j := i; j < min(i+5, len(out)); j++ {
				out[j] = astcValue{m[j-i], d[j-i]}
			}
		}
	case 5:
		for i := 0; i < len(out); i += 3 {
			var m [3]int
			q, sh := 0, 0
			for j, k := range [3]int{3, 2, 0x2} {
				m[j] = get(nb)
				q |= get(k) << sh
				sh += k
			}
			var d [3]int
			if q>>1&3 == 3 && q>>5 == 0 {
				z := ^q & 1
				d = [3]int{4, 4, q&1<<2 | q>>4&z<<1 | q>>3&z}
			} else {
				c := q & 31
				d[2] = q >> 5
				if q>>1&3 == 3 {
					d[2] = 4
					c = q>>3&3<<3 | ^(q>>5)&3<<1 | q&1
				}
				d[0], d[1] = c&7, c>>3
				if c&7 == 5 {
					d[0], d[1] = c>>3, 4
				}
			}
			for j := i; j < min(i+3, len(out)); j++ {
				out[j] = astcValue{m[j-i], d[j-i]}
			}
		}
	}
}

// astcSpread are, by a range's trit or quint and bits, the factor of the
// trit or quint, and where in the result each bit but the lowest goes,
// for colors and for weights.
type astcSpread struct {
	c     int
	where []int
}

var astcColors = map[[2]int]astcSpread{
	{3, 1}: {204, nil}, {3, 2}: {93, []int{0x116}}, {3, 3}: {44, []int{0x085, 0x10a}},
	{3, 4}: {22, []int{0x041, 0x082, 0x104}}, {3, 5}: {11, []int{0x020, 0x040, 0x081, 0x102}},
	{3, 6}: {5, []int{0x010, 0x020, 0x040, 0x080, 0x101}},
	{5, 1}: {113, nil}, {5, 2}: {54, []int{0x10c}}, {5, 3}: {26, []int{0x082, 0x105}},
	{5, 4}: {13, []int{0x040, 0x081, 0x102}}, {5, 5}: {6, []int{0x020, 0x040, 0x080, 0x101}},
}

var astcWeights = map[[2]int]astcSpread{
	{3, 1}: {50, nil}, {3, 2}: {23, []int{0x45}}, {3, 3}: {11, []int{0x21, 0x42}},
	{5, 1}: {28, nil}, {5, 2}: {13, []int{0x42}},
}

// astcFull is v, of n levels, as a number of width bits, 8 for a color
// and 6 for a weight.
func astcFull(v astcValue, n, width int, spreads map[[2]int]astcSpread) int {
	nb, radix := astcRange(n)
	if radix == 1 { // its bits, again and again
		out := 0
		for at := width - nb; at > -nb; at -= nb {
			if at >= 0 {
				out |= v.m << at
			} else {
				out |= v.m >> -at
			}
		}
		return out
	}
	if nb == 0 { // of weights only
		if radix == 3 {
			return [3]int{0, 32, 63}[v.d]
		}
		return [5]int{0, 16, 32, 47, 63}[v.d]
	}
	s := spreads[[2]int{radix, nb}]
	t := v.d * s.c
	b := 0
	for i, w := range s.where {
		if v.m>>(i+1)&0x1 != 0 {
			b |= w
		}
	}
	t += b
	a := 0
	if v.m&1 != 0 {
		a = 1<<(width+1) - 0x1
	}
	return a&(1<<(width-1)) | (t^a)>>2
}

// astcFulls are astcFull of every value of a range, by its bits and
// trit or quint, once for all blocks.
type astcFulls [len(astcLevels)][][5]uint8

func astcTable(width int, count int, spreads map[[2]int]astcSpread) (t astcFulls) {
	for i, n := range astcLevels[:count] {
		nb, radix := astcRange(n)
		t[i] = make([][5]uint8, 1<<nb)
		for m := range t[i] {
			for d := range radix {
				v := astcFull(astcValue{m, d}, n, width, spreads)
				if width == 6 && v > 32 { // weights are of 64
					v++
				}
				t[i][m][d] = uint8(v)
			}
		}
	}
	return t
}

var (
	astcColorOf  = astcTable(8, len(astcLevels), astcColors)
	astcWeightOf = astcTable(6, 12, astcWeights)
)

// astcMode is a block's grid of weights: its size, whether it has two
// planes, and its range; ok is false for a mode the format reserves.
func astcMode(m int) (w, h int, dual bool, level int, ok bool) {
	r, a := m>>4&1, m>>5&3
	dual, high := m>>10&1 != 0, m>>9&1
	if m&3 != 0 {
		r |= m & 3 << 1
		b := m >> 7 & 3
		switch m >> 2 & 3 {
		case 0:
			w, h = b+4, a+2
		case 1:
			w, h = b+8, a+2
		case 2:
			w, h = a+2, b+8
		default:
			if b&2 != 0 {
				w, h = b&1+2, a+2
			} else {
				w, h = a+2, b&1+6
			}
		}
	} else {
		if m>>2&3 == 0 {
			return 0, 0, false, 0, false
		}
		r |= m >> 2 & 3 << 1
		switch m >> 7 & 3 {
		case 0:
			w, h = 12, a+2
		case 1:
			w, h = a+2, 12
		case 2:
			w, h, dual, high = a+6, m>>9&3+6, false, 0
		default:
			switch a {
			case 0:
				w, h = 6, 10
			case 1:
				w, h = 10, 6
			default:
				return 0, 0, false, 0, false
			}
		}
	}
	return w, h, dual, r - 2 + 6*high, r >= 2
}

// astcPart is which of n parts of a block the pixel at x, y is in, for
// the partition seed; small is whether the block has under 31 pixels.
func astcPart(seed, x, y, n int, small bool) int {
	if small {
		x, y = x*2, y*2
	}
	seed += (n - 1) * 1024
	p := uint32(seed)
	p ^= p >> 15
	p -= p << 17
	p += p << 7
	p += p << 4
	p ^= p >> 5
	p += p << 16
	p ^= p >> 7
	p ^= p >> 3
	p ^= p << 6
	p ^= p >> 17
	s1, s2 := 5, 5
	if n == 3 {
		s2 = 6
	}
	if seed&2 != 0 {
		s1 = 4
	}
	if seed&1 == 0 {
		s1, s2 = s2, s1
	}
	var v [4]int
	for i := range n {
		sx, sy := int(p>>(8*i)&15), int(p>>(8*i+4)&15)
		v[i] = (sx*sx>>s1*x + sy*sy>>s2*y + int(p>>(14-4*i))) & 63
	}
	best := 0
	for i := 1; i < 4; i++ {
		if v[i] > v[best] {
			best = i
		}
	}
	return best
}

// astcEnds are the two colors that the values v give in endpoint mode;
// ok is false for a mode of high dynamic range, which isn't read.
func astcEnds(mode int, v []int) (e [2][4]int, ok bool) {
	contract := func(c [4]int) [4]int { return [4]int{(c[0] + c[2]) >> 1, (c[1] + c[2]) >> 1, c[2], c[3]} }
	// offset moves a bit from v[i+1], then a signed offset, to v[i]
	offset := func(i int) (base, off int) {
		b, a := v[i], v[i+1]
		b = b>>1 | a&0x80
		a = a >> 1 & 0x3f
		if a&0x20 != 0 {
			a -= 0x40
		}
		return b, a
	}
	switch mode {
	case 0:
		e = [2][4]int{{v[0], v[0], v[0], 255}, {v[1], v[1], v[1], 255}}
	case 1:
		l := v[0]>>2 | v[1]&0xc0
		m := min(l+v[1]&0x3f, 255)
		e = [2][4]int{{l, l, l, 255}, {m, m, m, 255}}
	case 4:
		e = [2][4]int{{v[0], v[0], v[0], v[2]}, {v[1], v[1], v[1], v[3]}}
	case 5:
		l, dl := offset(0)
		a, da := offset(2)
		e = [2][4]int{{l, l, l, a}, {l + dl, l + dl, l + dl, a + da}}
	case 6, 10:
		a0, a1 := 255, 255
		if mode == 10 {
			a0, a1 = v[4], v[5]
		}
		e = [2][4]int{{v[0] * v[3] >> 8, v[1] * v[3] >> 8, v[2] * v[3] >> 8, a0}, {v[0], v[1], v[2], a1}}
	case 8, 12:
		e = [2][4]int{{v[0], v[2], v[4], 255}, {v[1], v[3], v[5], 255}}
		if mode == 12 {
			e[0][3], e[1][3] = v[6], v[7]
		}
		if v[1]+v[3]+v[5] < v[0]+v[2]+v[4] {
			e[0], e[1] = contract(e[1]), contract(e[0])
		}
	case 9, 13:
		r, dr := offset(0)
		g, dg := offset(2)
		b, db := offset(4)
		a, da := 255, 0
		if mode == 13 {
			a, da = offset(6)
		}
		e = [2][4]int{{r, g, b, a}, {r + dr, g + dg, b + db, a + da}}
		if dr+dg+db < 0 {
			e[0], e[1] = contract(e[1]), contract(e[0])
		}
	default:
		return e, false
	}
	for i := range e {
		for j, c := range e[i] {
			e[i][j] = min(max(c, 0), 255)
		}
	}
	return e, true
}

// astcBlock decodes a block, of side pixels a side, into px, its rows one
// after the other.
func astcBlock(data []byte, side int, px [][4]uint8) {
	b := bits128{binary.LittleEndian.Uint64(data), binary.LittleEndian.Uint64(data[8:])}
	fill := func(c [4]uint8) {
		for i := range px {
			px[i] = c
		}
	}
	if b.at(0, 9) == 0x1fc { // one color
		if b.at(9, 1) != 0 {
			fill(astcBad)
			return
		}
		fill([4]uint8{data[9], data[11], data[13], data[15]})
		return
	}
	gw, gh, dual, level, ok := astcMode(b.at(0, 11))
	planes := 1
	if dual {
		planes = 2
	}
	count, parts := gw*gh*planes, b.at(11, 2)+1
	if !ok || gw > side || gh > side || count > 64 || dual && parts == 4 {
		fill(astcBad)
		return
	}
	size := astcSize(count, astcLevels[level])
	if size < 24 || size > 96 {
		fill(astcBad)
		return
	}
	// the colors' modes
	below := 128 - size // where the weights end
	var modes [4]int
	start := 17
	if parts == 1 {
		modes[0] = b.at(13, 4)
	} else {
		start = 29
		if kind := b.at(23, 2); kind == 0 {
			for i := range parts {
				modes[i] = b.at(25, 4)
			}
		} else {
			more := 3*parts - 4
			below -= more
			v := b.at(25, 4) | b.at(below, more)<<4
			for i := range parts {
				modes[i] = (kind-1+v>>i&1)<<2 | v>>(parts+2*i)&3
			}
		}
	}
	plane := -1
	if dual {
		below -= 2
		plane = b.at(below, 2)
	}
	// the colors
	n := 0
	for _, m := range modes[:parts] {
		n += m>>2*0x2 + 2
	}
	if n > 18 {
		fill(astcBad)
		return
	}
	q := len(astcLevels) - 1
	for q >= 0 && astcSize(n, astcLevels[q]) > below-start {
		q--
	}
	if q < 4 {
		fill(astcBad)
		return
	}
	var raw [64]astcValue
	astcInts(b, start, astcLevels[q], raw[:n])
	var vals [18]int
	for i, v := range raw[:n] {
		vals[i] = int(astcColorOf[q][v.m][v.d])
	}
	var ends [4][2][4]int
	var good [4]bool
	at := 0
	for i, m := range modes[:parts] {
		k := m>>2*0x2 + 2
		ends[i], good[i] = astcEnds(m, vals[at:at+k])
		at += k
	}
	// the weights, from the block's end backwards
	astcInts(bits128{mathbits.Reverse64(b.hi), mathbits.Reverse64(b.lo)}, 0, astcLevels[level], raw[:count])
	var grid [2][64]int
	for i, v := range raw[:count] {
		grid[i%planes][i/planes] = int(astcWeightOf[level][v.m][v.d])
	}
	seed, scale := b.at(13, 10), (1024+side/2)/(side-1)
	for i := range px {
		x, y := i%side, i/side
		gx, gy := (scale*x*(gw-1)+32)>>6, (scale*y*(gh-1)+32)>>6
		fx, fy := gx&15, gy&15
		k := gy>>4*gw + gx>>4
		w11 := (fx*fy + 8) >> 4
		var w [2]int
		for p := range planes {
			g := &grid[p]
			v := g[k] * (16 - fx - fy + w11)
			if fx > 0 {
				v += g[k+1] * (fx - w11)
			}
			if fy > 0 {
				v += g[k+gw] * (fy - w11)
			}
			if w11 > 0 {
				v += g[k+gw+1] * w11
			}
			w[p] = (v + 8) >> 4
		}
		part := 0
		if parts > 1 {
			part = astcPart(seed, x, y, parts, side*side < 31)
		}
		if !good[part] {
			px[i] = astcBad
			continue
		}
		for c := range 4 {
			f := w[0]
			if c == plane {
				f = w[1]
			}
			e := &ends[part]
			px[i][c] = uint8((e[0][c]*257*(64-f) + e[1][c]*257*f + 32) >> 14)
		}
	}
}

// decodeASTC decodes ASTC blocks of side pixels a side, of an image of w
// by h, its rows in the order the blocks have them; nil if data is short.
func decodeASTC(data []byte, w, h, side int) *image.NRGBA {
	bw := (w + side - 1) / side
	if len(data)/16 < bw*((h+side-1)/side) {
		return nil
	}
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	px := make([][4]uint8, side*side)
	for y := 0; y < h; y += side {
		for x := 0; x < w; x += side {
			astcBlock(data[16*(y/side*bw+x/side):], side, px)
			for i, p := range px {
				if x+i%side < w && y+i/side < h {
					copy(m.Pix[(y+i/side)*m.Stride+4*(x+i%side):], p[:])
				}
			}
		}
	}
	return m
}
