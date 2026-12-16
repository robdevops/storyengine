package unity

// decodeLZ4Block decodes src, one block in the LZ4 block format (which
// LZ4HC writes too), into dst, which it must fill exactly.
func decodeLZ4Block(dst, src []byte) error {
	d, s := 0, 0
	for s < len(src) {
		tok := src[s]
		s++
		lit := int(tok >> 4)
		if lit == 15 {
			n, ok := lz4Len(src, &s)
			if !ok {
				return ErrFormat
			}
			lit += n
		}
		if lit > len(src)-s || lit > len(dst)-d {
			return ErrFormat
		}
		copy(dst[d:], src[s:s+lit])
		s += lit
		d += lit
		if s == len(src) {
			break // the last sequence has literals only
		}
		if len(src)-s < 2 {
			return ErrFormat
		}
		off := int(src[s]) | int(src[s+1])<<8
		s += 2
		if off == 0 || off > d {
			return ErrFormat
		}
		m := int(tok & 15)
		if m == 15 {
			n, ok := lz4Len(src, &s)
			if !ok {
				return ErrFormat
			}
			m += n
		}
		m += 4
		if m > len(dst)-d {
			return ErrFormat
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
	if d != len(dst) {
		return ErrFormat
	}
	return nil
}

// lz4Len reads the extra bytes of a length at *s: each adds its value,
// and 255 means another follows.
func lz4Len(src []byte, s *int) (int, bool) {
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
