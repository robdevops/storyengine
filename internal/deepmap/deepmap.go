// Package deepmap reads a picture kept in Apple's deepmap compression, in
// either of its two forms, as an iPhone app's asset catalog has them. The
// forms have no published specification; they are as other open programs
// describe them, carfile-go (https://github.com/devcxm/carfile-go) most
// fully.
//
// Such a picture is pieces, each packed by LZFSE or LZVN: tiles of up to
// 256 by 256 pixels in the first form, some whole rows in the second. A
// piece is its pixels; or the number of each one's colour in a list; or
// how far each is from what those around it foretell.
package deepmap

import (
	"encoding/binary"
	"errors"
)

var (
	// ErrFormat is a picture kept in a way this package doesn't read.
	ErrFormat = errors.New("a kind of deepmap that isn't read")
	// ErrDamaged is a picture whose data doesn't hold.
	ErrDamaged = errors.New("a damaged deepmap")
)

// Unpack gives what the LZFSE blocks b hold, or, if b starts none, its
// LZVN codes: no more than limit bytes.
type Unpack func(b []byte, limit int) ([]byte, error)

// How a picture's pieces are kept.
const (
	plain     = 1 // the pixels, not packed
	predicted = 2
	exact     = 3
	listed    = 4 // by the numbers of colours
)

const (
	head     = 28 // before a picture's data, or its size in the first form
	tileSide = 256
	maxSide  = 1 << 14
	maxPixel = 1 << 25
	padding  = 16 // less than this follows a piece
)

// picture is what is known of one being read.
type picture struct {
	kind   byte
	size   int    // the bytes of a pixel
	colour int    // those of them but how opaque it is, the last if there is one
	list   []byte // the colours, for listed
	apart  int    // how many of a listed pixel's last bytes are kept apart from its colour
}

// Decode is the picture b, of width by rows pixels, row by row, and the
// bytes of each pixel: grey, or blue, green and red, then how opaque it
// is, where size is even.
func Decode(b []byte, width, rows int, unpack Unpack) (pix []byte, size int, err error) {
	le := binary.LittleEndian
	if len(b) < head || width < 1 || rows < 1 || width > maxSide || rows > maxSide || width*rows > maxPixel {
		return nil, 0, ErrDamaged
	}
	if n := le.Uint64(b[8:]); n < head-16 || n > uint64(len(b)-16) {
		return nil, 0, ErrDamaged
	} else {
		b = b[:16+n]
	}
	tiled := false
	rest := b[head:]
	switch string(b[16:20]) {
	case "dmap":
		tiled = true
		if b[20] != plain {
			rest = b[head-4:]
		}
	case "dmp2":
		if int(le.Uint16(b[24:])) != width || int(le.Uint16(b[26:])) > rows {
			return nil, 0, ErrDamaged
		}
	default:
		return nil, 0, ErrFormat
	}
	p := picture{kind: b[20], size: int(b[23])}
	if p.size < 1 || p.size > 4 || p.kind < plain || p.kind > listed { // 20 is of 16 bits a colour
		return nil, 0, ErrFormat
	}
	p.colour = p.size - 1 + p.size&1
	if p.kind == plain {
		if len(rest) != width*rows*p.size {
			return nil, 0, ErrDamaged
		}
		return append([]byte(nil), rest...), p.size, nil
	}
	number := func() (n int, ok bool) {
		if len(rest) < 4 {
			return 0, false
		}
		n, rest = int(le.Uint32(rest)), rest[4:]
		return n, true
	}
	if p.kind == listed {
		n, ok := number()
		held := n >> 16 // how many of a pixel's bytes the list gives
		if n &= 0xffff; held == 0 {
			held = p.colour
		}
		if !ok || held > p.size || n < 1 || n > 256 || len(rest) < n*p.size {
			return nil, 0, ErrDamaged
		}
		p.list, rest, p.apart = rest[:n*p.size], rest[n*p.size:], p.size-held
	}
	out := make([]byte, width*rows*p.size)
	for x, y := 0, 0; y < rows; {
		w, h := width-x, rows-y
		if tiled {
			w, h = min(w, tileSide), min(h, tileSide)
		}
		n, ok := number()
		if !ok || n < 1 || n > len(rest) {
			return nil, 0, ErrDamaged
		}
		each := p.rowBytes(w)
		t, err := unpack(rest[:n], each*h+padding-1)
		if err != nil {
			return nil, 0, err
		}
		rest = rest[n:]
		if got := len(t) / each; got < 1 || got > h || tiled && got != h || len(t)-got*each >= padding {
			return nil, 0, ErrDamaged
		} else {
			h = got
		}
		if !p.put(out[(y*width+x)*p.size:], t, w, h, width*p.size) {
			return nil, 0, ErrDamaged
		}
		if x += w; x == width {
			x, y = 0, y+h
		}
	}
	return out, p.size, nil
}

// rowBytes is how many bytes each row of a piece w pixels wide takes.
func (p *picture) rowBytes(w int) int {
	switch p.kind {
	case predicted:
		return w*(p.size-p.colour) + 1 + 2*w*p.colour
	case listed:
		return w * (p.apart + 1)
	}
	return w * p.size
}

// put draws the piece t, w by h pixels, at the start of out, whose rows
// are stride bytes; false if it doesn't hold.
func (p *picture) put(out, t []byte, w, h, stride int) bool {
	switch p.kind {
	case exact:
		for y := range h {
			copy(out[y*stride:], t[y*w*p.size:][:w*p.size])
		}
	case listed:
		number := t[p.apart*w*h:]
		for y := range h {
			for x := range w {
				c, to := int(number[y*w+x])*p.size, out[y*stride+x*p.size:][:p.size]
				if c >= len(p.list) {
					return false
				}
				copy(to, p.list[c:])
				for k := range p.apart {
					to[p.size-p.apart+k] = t[k*w*h+y*w+x]
				}
			}
		}
	case predicted:
		return p.predict(out, t, w, h, stride)
	}
	return true
}

// predict is put of a piece kept as differences: first how opaque each
// pixel is, then each row's way of foretelling, then the high byte of
// every difference and then the low one of each, whose last bit is its
// sign. A colour is foretold, and differs, as brightness and two
// differences of colour.
func (p *picture) predict(out, t []byte, w, h, stride int) bool {
	n, area := p.colour, w*h
	solid := t[:area*(p.size-n)]
	t = t[len(solid):]
	ways, high, low := t[:h], t[h:][:area*n], t[h+area*n:][:area*n]
	row, up := make([]int, w*n), make([]int, w*n)
	for y := range h {
		for i := range row {
			v := int(high[y*w*n+i])<<8 | int(low[y*w*n+i])
			row[i] = v >> 1
			if v&1 == 1 {
				row[i] = -row[i]
			}
		}
		if ways[y] > 4 {
			return false
		}
		foretell(row, up, n, ways[y])
		for x := range w {
			c, to := row[x*n:][:n], out[y*stride+x*p.size:]
			if n == 1 {
				to[0] = byte(c[0])
			} else {
				to[0], to[1], to[2] = byte(c[0]-c[2]+c[1]), byte(c[0]+c[2]), byte(c[0]-c[2]-c[1])
			}
			if p.size > n {
				to[n] = solid[y*w+x]
			}
		}
		row, up = up, row
	}
	return true
}

// foretell adds to each of row, n for each pixel, what is foretold of it,
// from up, the row above: 0, nothing; 1, the pixel to the left or that
// above, whichever is less like the one between them; 2, the one to the
// left; 3, the one above; 4, halfway between the two.
func foretell(row, up []int, n int, way byte) {
	if way == 0 {
		return
	}
	apart := func(a, b int) int { return max(a-b, b-a) }
	for k := range row {
		first := k < n
		switch {
		case way == 3, first && way != 2:
			row[k] += up[k]
		case first:
		case way == 2:
			row[k] += row[k-n]
		case way == 4:
			row[k] += (row[k-n] + up[k] + 1) / 2
		default:
			at := k - k%n // the pixel's brightness
			corner := up[at-n]
			if apart(up[at], corner) > apart(row[at-n], corner) {
				row[k] += up[k]
			} else {
				row[k] += row[k-n]
			}
		}
	}
}
