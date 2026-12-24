package deepmap

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math/rand/v2"
	"slices"
	"testing"
)

// asIs is an Unpack of pieces that aren't packed.
func asIs(b []byte, limit int) ([]byte, error) { return b[:min(limit, len(b))], nil }

// pixels is a made-up picture: a wash of colour, and dots.
func pixels(w, h, size int) []byte {
	r := rand.New(rand.NewPCG(1, 2))
	out := make([]byte, w*h*size)
	for i := range out {
		k := i / size
		out[i] = byte(k%w + 3*(k/w) + 40*(i%size))
		if r.IntN(9) == 0 {
			out[i] = byte(r.IntN(256))
		}
	}
	return out
}

// tile is the part of pix, rows of stride pixels, at x, y.
func tile(pix []byte, stride, size, x, y, w, h int) []byte {
	var out []byte
	for k := range h {
		out = append(out, pix[((y+k)*stride+x)*size:][:w*size]...)
	}
	return out
}

// piece keeps the pixels pix, w by h, in one way; for listed, of the one
// colour list.
func piece(kind, size int, pix []byte, w, h int, list []byte) []byte {
	colour := size - 1 + size&1
	switch kind {
	case listed:
		var solid, number []byte
		for p := range slices.Chunk(pix, size) {
			solid = append(solid, p[colour:]...)
			for i := 0; ; i += size {
				if bytes.Equal(list[i:][:colour], p[:colour]) {
					number = append(number, byte(i/size))
					break
				}
			}
		}
		return append(solid, number...)
	case predicted:
		var solid, ways, high, low []byte
		up := make([]int, w*colour)
		for y := range h {
			var row []int
			for p := range slices.Chunk(pix[y*w*size:][:w*size], size) {
				if solid = append(solid, p[colour:]...); colour == 1 {
					row = append(row, int(p[0]))
					continue
				}
				// Colours are made of brightness and two differences, all whole:
				// of b, g and r, those that make each again, past 255 or not.
				b, g, r := int(p[0]), int(p[1]), int(p[2])
				mid := (b + r) >> 1
				if (b+r)&1 == 1 || (g+mid)&1 == 1 {
					panic("not a picture to keep so")
				}
				row = append(row, (g+mid)>>1, (b-r)>>1, (g-mid)>>1)
			}
			way := byte(y % 5)
			ways = append(ways, way)
			diff := slices.Clone(row)
			for i := len(row) - 1; i >= 0; i-- { // what is foretold, taken away
				diff[i] = row[i] - foretold(row, up, i, colour, way)
			}
			for _, d := range diff {
				v := d << 1
				if d < 0 {
					v = -d<<1 | 1
				}
				high, low = append(high, byte(v>>8)), append(low, byte(v))
			}
			up = row
		}
		return slices.Concat(solid, ways, high, low)
	}
	return pix
}

// foretold is what is foretold of row[i], a second telling of foretell.
func foretold(row, up []int, i, n int, way byte) int {
	left, corner, at := 0, 0, i/n*n
	if i >= n {
		left, corner = row[i-n], up[at-n]
	}
	switch way {
	case 2:
		return left
	case 3:
		return up[i]
	case 4:
		if i < n {
			return up[i]
		}
		return (left + up[i] + 1) / 2
	case 1:
		if i < n {
			return up[i]
		}
		a, b := up[at]-corner, row[at-n]-corner
		if a*a > b*b {
			return up[i]
		}
		return left
	}
	return 0
}

// keep is the picture pix kept in one way, in the first form or, if rows
// isn't nil, the second, each piece of so many rows.
func keep(kind, size, w, h int, pix, list []byte, rows []int) []byte {
	le := binary.LittleEndian
	out := make([]byte, 16)
	name := "dmap"
	if rows != nil {
		name = "dmp2"
	}
	out = append(append(out, name...), byte(kind), 1, 10, byte(size))
	if rows != nil {
		out = le.AppendUint16(le.AppendUint16(out, uint16(w)), uint16(rows[0]))
	}
	if kind == plain {
		if rows == nil {
			out = le.AppendUint32(out, 0)
		}
		out = append(out, pix...)
	}
	if kind == listed {
		out = append(le.AppendUint32(out, uint32(len(list)/size|(size-1+size&1)<<16)), list...)
	}
	add := func(x, y, w2, h2 int) {
		b := piece(kind, size, tile(pix, w, size, x, y, w2, h2), w2, h2, list)
		for kind == predicted && len(b)%8 != 0 {
			b = append(b, 0)
		}
		out = append(le.AppendUint32(out, uint32(len(b))), b...)
	}
	switch {
	case kind == plain:
	case rows == nil:
		for y := 0; y < h; y += 256 {
			for x := 0; x < w; x += 256 {
				add(x, y, min(256, w-x), min(256, h-y))
			}
		}
	default:
		for y := 0; y < h; {
			add(0, y, w, rows[0])
			y, rows = y+rows[0], rows[1:]
		}
	}
	le.PutUint64(out[8:], uint64(len(out)-16))
	return out
}

// TestDecode: pictures kept each way, in both forms, in one piece or
// more, are read back as they were.
func TestDecode(t *testing.T) {
	for _, form := range []struct {
		w, h int
		rows []int
	}{{7, 11, nil}, {300, 258, nil}, {7, 11, []int{11}}, {30, 12, []int{5, 6, 1}}} {
		for size := 1; size <= 4; size++ {
			for kind := plain; kind <= listed; kind++ {
				pix := pixels(form.w, form.h, size)
				var list []byte
				colour := size - 1 + size&1
				switch {
				case kind == listed:
					for i := range 5 * size {
						list = append(list, byte(i*37))
					}
					for i := range form.w * form.h {
						copy(pix[i*size:][:colour], list[i%7%5*size:])
					}
				case kind == predicted && colour == 3:
					for p := range slices.Chunk(pix, size) {
						p[0], p[1], p[2] = p[0]&^3, p[1]&^1, p[2]&^3
					}
				}
				got, n, err := Decode(keep(kind, size, form.w, form.h, pix, list, form.rows), form.w, form.h, asIs)
				if err != nil || n != size || !bytes.Equal(got, pix) {
					t.Errorf("%v, kind %d, %d bytes a pixel: %d, %v, alike %v", form, kind, size, n, err, bytes.Equal(got, pix))
				}
			}
		}
	}
}

// TestDecodeNot: a picture cut short, of another size, or kept in a way
// that isn't known is an error.
func TestDecodeNot(t *testing.T) {
	b := keep(exact, 4, 7, 11, pixels(7, 11, 4), nil, nil)
	for n := range len(b) {
		if _, _, err := Decode(b[:n], 7, 11, asIs); err == nil {
			t.Errorf("read of %d bytes", n)
		}
	}
	if _, _, err := Decode(b, 7, 12, asIs); !errors.Is(err, ErrDamaged) {
		t.Errorf("of another size: %v", err)
	}
	b[23] = 20
	if _, _, err := Decode(b, 7, 11, asIs); !errors.Is(err, ErrFormat) {
		t.Errorf("of 16 bits a colour: %v", err)
	}
}

func FuzzDecode(f *testing.F) {
	list := []byte{1, 2, 3, 0, 9, 8, 7, 0}
	for _, rows := range [][]int{nil, {5}, {2, 3}} {
		for kind := plain; kind <= listed; kind++ {
			pix := make([]byte, 6*5*4)
			for i := range pix {
				pix[i] = list[i%4]
			}
			if kind == predicted {
				clear(pix)
			}
			f.Add(keep(kind, 4, 6, 5, pix, list, rows), 6, 5)
		}
	}
	f.Fuzz(func(t *testing.T, b []byte, w, h int) {
		pix, size, err := Decode(b, w%600, h%600, asIs)
		if err == nil && len(pix) != w%600*(h%600)*size {
			t.Errorf("%d bytes for %d by %d of %d", len(pix), w, h, size)
		}
	})
}
