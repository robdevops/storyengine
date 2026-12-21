// Package lz4 decodes blocks in the LZ4 block format, which LZ4HC
// writes too: the raw sequences, with no frame around them.
package lz4

import "errors"

// ErrFormat is a block that is damaged, or that doesn't decode to the
// size stated for it.
var ErrFormat = errors.New("damaged LZ4 block")

// DecodeBlock decodes src, one block, which must decode to exactly size
// bytes.
func DecodeBlock(src []byte, size int) ([]byte, error) {
	if size < 0 {
		return nil, ErrFormat
	}
	dst := make([]byte, size)
	if err := DecodeInto(dst, src); err != nil {
		return nil, err
	}
	return dst, nil
}

// DecodeInto decodes src, one block, into dst, which it must fill
// exactly.
func DecodeInto(dst, src []byte) error {
	d, err := decode(dst, src, false)
	if err != nil {
		return err
	}
	if d != len(dst) {
		return ErrFormat
	}
	return nil
}

// DecodePrefix decodes the first n bytes of src, one block, stopping
// there; an error if the block is damaged before them or ends sooner.
func DecodePrefix(src []byte, n int) ([]byte, error) {
	if n < 0 {
		return nil, ErrFormat
	}
	dst := make([]byte, n)
	d, err := decode(dst, src, true)
	if err != nil {
		return nil, err
	}
	if d != n {
		return nil, ErrFormat
	}
	return dst, nil
}

// decode decodes src into dst and says how much of dst it filled. With
// prefix it stops once dst is full, and a sequence running past dst is
// cut at its end rather than refused.
func decode(dst, src []byte, prefix bool) (int, error) {
	d, s := 0, 0
	for s < len(src) {
		if prefix && d == len(dst) {
			return d, nil
		}
		tok := src[s]
		s++
		lit := int(tok >> 4)
		if lit == 15 {
			n, ok := extra(src, &s)
			if !ok {
				return d, ErrFormat
			}
			lit += n
		}
		if lit > len(src)-s {
			return d, ErrFormat
		}
		if lit > len(dst)-d {
			if !prefix {
				return d, ErrFormat
			}
			return d + copy(dst[d:], src[s:s+lit]), nil
		}
		copy(dst[d:], src[s:s+lit])
		s += lit
		d += lit
		if s == len(src) {
			break // the last sequence has literals only
		}
		if len(src)-s < 2 {
			return d, ErrFormat
		}
		off := int(src[s]) | int(src[s+1])<<8
		s += 2
		if off == 0 || off > d {
			return d, ErrFormat
		}
		m := int(tok & 15)
		if m == 15 {
			n, ok := extra(src, &s)
			if !ok {
				return d, ErrFormat
			}
			m += n
		}
		m += 4
		if m > len(dst)-d {
			if !prefix {
				return d, ErrFormat
			}
			m = len(dst) - d
		}
		if off >= m {
			copy(dst[d:d+m], dst[d-off:])
		} else {
			for i := range m { // overlapping: a run repeated
				dst[d+i] = dst[d-off+i]
			}
		}
		d += m
	}
	return d, nil
}

// extra reads the extra bytes of a length at *s: each adds its value,
// and 255 means another follows.
func extra(src []byte, s *int) (int, bool) {
	n := 0
	for *s < len(src) {
		x := src[*s]
		*s++
		n += int(x)
		if x != 255 {
			return n, true
		}
	}
	return 0, false
}
