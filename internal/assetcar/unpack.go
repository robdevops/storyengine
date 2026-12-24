package assetcar

import (
	"encoding/binary"
	"math/bits"
)

// unRLE unpacks rows of runs: a header of three numbers, the last two
// the picture's width and height, each row's place in d, which rows
// alike can share, and at each, runs: a number whose top bit is set for
// one pixel said again as many times as the rest of it, else for as many
// pixels.
func unRLE(d []byte, rows, width, size, stride int) ([]byte, error) {
	le := binary.LittleEndian
	if len(d) < 12+4*rows || int64(le.Uint32(d[4:])) != int64(width) || int64(le.Uint32(d[8:])) != int64(rows) {
		return nil, ErrDamaged
	}
	out := make([]byte, 0, rows*stride)
	for y := range rows {
		at := le.Uint32(d[12+4*y:])
		if uint64(at) > uint64(len(d)) {
			return nil, ErrDamaged
		}
		for run, left := d[at:], width; left > 0; {
			if len(run) < 4 {
				return nil, ErrDamaged
			}
			n := le.Uint32(run)
			again, k := n>>31 == 1, int(n&^(1<<31))
			if run = run[4:]; k == 0 || k > left {
				return nil, ErrDamaged
			}
			left -= k
			if again {
				if len(run) < size {
					return nil, ErrDamaged
				}
				for range k {
					out = append(out, run[:size]...)
				}
				run = run[size:]
				continue
			}
			if len(run) < k*size {
				return nil, ErrDamaged
			}
			out, run = append(out, run[:k*size]...), run[k*size:]
		}
		out = append(out, make([]byte, stride-width*size)...)
	}
	return out, nil
}

// unPalette unpacks pixels that are each the number of one of up to
// maxColours colours listed before them, of two bytes if there are over
// 256, all packed by LZFSE. Those of one byte are kept as if two made a
// number of two bytes, its high one first. A colour is its opacity, then
// its red, green and blue: a pixel's bytes from the last to the first.
func unPalette(d []byte, rows, width, size, stride int) ([]byte, error) {
	const mark, head, maxColours = 0xcafef00d, 10, 1 << 12
	if size != 4 {
		return nil, ErrFormat
	}
	b, err := unLZFSE(d, head+4*maxColours+2*rows*width)
	if err != nil {
		return nil, err
	}
	le := binary.LittleEndian
	if len(b) < head || le.Uint32(b) != mark {
		return nil, ErrFormat
	}
	n := int(le.Uint16(b[8:]))
	b = b[head:]
	each := 1
	if n > 256 {
		each = 2
	}
	if n > maxColours || len(b) < 4*n || len(b)-4*n < each*rows*width {
		return nil, ErrDamaged
	}
	colours, b := b[:4*n], b[4*n:]
	out := make([]byte, rows*stride)
	for y := range rows {
		for x := range width {
			at := y*width + x
			var i int
			if each == 2 {
				i = int(le.Uint16(b[2*at:]))
			} else if i = int(b[at]); at^1 < rows*width { // two by two, the second first
				i = int(b[at^1])
			}
			if i >= n {
				return nil, ErrDamaged
			}
			c := colours[i*4:]
			copy(out[y*stride+x*4:], []byte{c[3], c[2], c[1], c[0]})
		}
	}
	return out, nil
}

// again adds to out the n bytes at distance dist before its end, which
// can run on into those it adds, of those from start on.
func again(out []byte, start, dist, n int) ([]byte, error) {
	if dist < 1 || dist > len(out)-start {
		return nil, ErrDamaged
	}
	for at := len(out) - dist; n > 0; {
		k := min(n, len(out)-at)
		out = append(out, out[at:at+k]...)
		at += k
		n -= k
	}
	return out, nil
}

// unLZVN adds to out what the LZVN codes of d make, up to limit bytes in
// all: each code some bytes of its own (l), then m bytes said again from
// dist before.
func unLZVN(out, d []byte, limit int) ([]byte, error) {
	start, dist := len(out), 0
	for len(out) < limit {
		if len(d) == 0 {
			return nil, ErrDamaged
		}
		op := int(d[0])
		l, m, size := op>>6, op>>3&7+3, 1
		next := func(i int) int {
			if i < len(d) {
				return int(d[i])
			}
			return 0
		}
		switch {
		case op == 0x06: // the end
			return out, nil
		case op == 0x0e, op == 0x16: // nothing
			d = d[1:]
			continue
		case op>>4 == 0xf: // said again, from as far as before
			if l, m = 0, op&15; m == 0 {
				m, size = next(1)+16, 2
			}
		case op>>4 == 0xe: // its own only
			if l, m = op&15, 0; l == 0 {
				l, size = next(1)+16, 2
			}
		case op>>4 == 7, op>>4 == 13:
			return nil, ErrDamaged
		case op>>5 == 5: // a middling distance
			n := next(1) | next(2)<<8
			l, m, dist, size = op>>3&3, op&7<<2|n&3+3, n>>2, 3
		case op&7 == 7: // a long one
			dist, size = next(1)|next(2)<<8, 3
		case op&7 == 6: // as far as before
			if l == 0 {
				return nil, ErrDamaged
			}
		default:
			dist, size = op&7<<8|next(1), 2
		}
		if len(d) < size+l {
			return nil, ErrDamaged
		}
		out = append(out, d[size:size+l]...)
		if d = d[size+l:]; m > 0 && len(out) < limit {
			var err error
			if out, err = again(out, start, dist, min(m, limit-len(out))); err != nil {
				return nil, err
			}
		}
	}
	return out[:limit], nil
}

// unLZFSE is what the LZFSE blocks of d make, up to limit bytes.
func unLZFSE(d []byte, limit int) ([]byte, error) {
	le := binary.LittleEndian
	var out []byte
	for len(out) < limit {
		if len(d) < 4 {
			return nil, ErrDamaged
		}
		kind := string(d[:4])
		if kind == "bvx$" { // the end
			return out, nil
		}
		if len(d) < 12 {
			return nil, ErrDamaged
		}
		raw := le.Uint32(d[4:])
		if raw > 1<<30 {
			return nil, ErrDamaged
		}
		to := min(limit, len(out)+int(raw))
		switch kind {
		case "bvx-":
			b := part(d[8:], 0, raw)
			if b == nil {
				return nil, ErrDamaged
			}
			out, d = append(out, b[:to-len(out)]...), d[8+raw:]
		case "bvxn":
			n := le.Uint32(d[8:])
			b := part(d[12:], 0, n)
			if b == nil {
				return nil, ErrDamaged
			}
			var err error
			if out, err = unLZVN(out, b, to); err != nil {
				return nil, err
			}
			d = d[12+n:]
		case "bvx2":
			var n int
			var err error
			if out, n, err = unBVX2(out, d, to); err != nil {
				return nil, err
			}
			d = d[n:]
		default:
			return nil, ErrDamaged
		}
		if len(out) < to {
			return nil, ErrDamaged
		}
	}
	return out, nil
}

// A bvx2 block has literals, then triples of numbers: how many literals
// to put (L), how many bytes to say again (M) and from how far back (D),
// all coded by finite state entropy, the bits read from their end back.
const (
	statesL, statesM, statesD, statesLiteral = 64, 64, 256, 1024
	symsL, symsM, symsD, symsLiteral         = 20, 20, 64, 256
	maxLiterals, maxMatches                  = 40000, 10000
)

var (
	extraL = [symsL]uint8{16: 2, 17: 3, 18: 5, 19: 8}
	extraM = [symsM]uint8{16: 3, 17: 5, 18: 8, 19: 11}
	extraD = func() (out [symsD]uint8) {
		for i := range out {
			out[i] = uint8(i / 4)
		}
		return out
	}()
)

// bitsBack reads bits from the end of b back; left is how many are left,
// below 0 once too many were read.
type bitsBack struct {
	b    []byte
	left int
}

func (r *bitsBack) read(n uint8) uint32 {
	if r.left -= int(n); r.left < 0 {
		return 0
	}
	var w [8]byte
	copy(w[:], r.b[r.left>>3:])
	return uint32(binary.LittleEndian.Uint64(w[:]) >> (r.left & 7) & (1<<n - 1))
}

// state is a state of a decoder: the symbol it gives, as a number and
// how many bits to add to it, and the state after it.
type state struct {
	base         uint32
	extra, shift uint8
	delta        uint16
}

// states is the table of a decoder of n states: freq is how many of them
// each symbol has, and extra the bits after each; nil if they don't add
// up.
func states(n int, freq []uint16, extra []uint8) []state {
	out := make([]state, 0, n)
	base := uint32(0)
	for sym, f := range freq {
		f := int(f)
		if f > n-len(out) {
			return nil
		}
		x := uint8(0)
		if extra != nil {
			x = extra[sym]
		}
		if f > 0 {
			k := bits.Len(uint(n)) - bits.Len(uint(f))
			split := 2*n>>k - f
			for j := range f {
				if j < split {
					out = append(out, state{base, x, uint8(k), uint16((f+j)<<k - n)})
				} else {
					out = append(out, state{base, x, uint8(k - 1), uint16((j - split) << (k - 1))})
				}
			}
		}
		base += 1 << x
	}
	if len(out) != n {
		return nil
	}
	return out
}

// next is the number at state *at of table, which it moves on.
func next(table []state, at *uint16, in *bitsBack) int {
	s := table[*at]
	*at = s.delta + uint16(in.read(s.shift))
	return int(s.base + in.read(s.extra))
}

// frequency is the number the low bits of b start with, and how many
// bits it takes.
func frequency(b uint32) (uint16, int) {
	switch {
	case b&15 == 15:
		return uint16(24 + b>>4&0x3ff), 14
	case b&7 == 7:
		return uint16(8 + b>>4&15), 8
	case b&7 == 3:
		return uint16(4 + b>>3&3), 5
	case b&3 == 1:
		return uint16(2 + b>>2&1), 3
	}
	return uint16(b >> 1 & 1), 2
}

// unBVX2 adds to out what the bvx2 block d starts with makes, up to
// limit bytes in all; and gives the block's length.
func unBVX2(out, d []byte, limit int) ([]byte, int, error) {
	const head = 32
	le := binary.LittleEndian
	bad := func() ([]byte, int, error) { return nil, 0, ErrDamaged }
	if len(d) < head {
		return bad()
	}
	v := [3]uint64{le.Uint64(d[8:]), le.Uint64(d[16:]), le.Uint64(d[24:])}
	field := func(i, at, n int) int { return int(v[i] >> at & (1<<n - 1)) }
	literals, literalSize, literalBits := field(0, 0, 20), field(0, 20, 20), field(0, 60, 3)-7
	matches, matchSize, matchBits := field(0, 40, 20), field(1, 40, 20), field(1, 60, 3)-7
	size := field(2, 0, 32)
	if literals > maxLiterals || literals%4 != 0 || matches > maxMatches || size < head || size+literalSize+matchSize > len(d) {
		return bad()
	}

	var freq [symsL + symsM + symsD + symsLiteral]uint16
	packed, word, have := d[head:size], uint32(0), 0
	for i := range freq {
		for have <= 24 && len(packed) > 0 {
			word |= uint32(packed[0]) << have
			packed, have = packed[1:], have+8
		}
		f, n := frequency(word)
		if n > have {
			return bad()
		}
		freq[i], word, have = f, word>>n, have-n
	}
	split := func(n int, i *int) []uint16 { *i += n; return freq[*i-n : *i] }
	at := 0
	tl := states(statesL, split(symsL, &at), extraL[:])
	tm := states(statesM, split(symsM, &at), extraM[:])
	td := states(statesD, split(symsD, &at), extraD[:])
	tu := states(statesLiteral, split(symsLiteral, &at), nil)
	if literals > 0 && tu == nil || matches > 0 && (tl == nil || tm == nil || td == nil) {
		return bad()
	}

	text := make([]byte, literals)
	in := bitsBack{d[size:][:literalSize], 8*literalSize + literalBits}
	var four [4]uint16
	for i := range four {
		four[i] = uint16(field(1, 10*i, 10))
	}
	for i := range text {
		text[i] = byte(next(tu, &four[i%4], &in))
	}
	if in.left < 0 {
		return bad()
	}

	in = bitsBack{d[size+literalSize:][:matchSize], 8*matchSize + matchBits}
	sl, sm, sd := uint16(field(2, 32, 10)), uint16(field(2, 42, 10)), uint16(field(2, 52, 10))
	if int(sl) >= statesL || int(sm) >= statesM || int(sd) >= statesD {
		return bad()
	}
	dist := 0
	for range matches {
		l, m, far := next(tl, &sl, &in), next(tm, &sm, &in), next(td, &sd, &in)
		if in.left < 0 || l > len(text) {
			return bad()
		}
		if far != 0 {
			dist = far
		}
		out, text = append(out, text[:l]...), text[l:]
		if len(out) >= limit {
			break
		}
		if m > 0 {
			var err error
			if out, err = again(out, 0, dist, min(m, limit-len(out))); err != nil {
				return bad()
			}
		}
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, size + literalSize + matchSize, nil
}
