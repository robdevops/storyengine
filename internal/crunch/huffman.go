package crunch

// slack is how many bits past its end a part of a file may be read: as
// crunch does, they read as 0.
const slack = 64

// bits reads a part of a crunch file, most significant bit first.
type bits struct {
	b    []byte
	pos  int // in bits
	over int // bits read past the end
	err  error
}

func (r *bits) bit() (int, error) {
	if r.pos >= 8*len(r.b) {
		if r.over++; r.over > slack {
			return 0, ErrFormat
		}
		return 0, nil
	}
	v := int(r.b[r.pos>>3]>>(7-r.pos&7)) & 1
	r.pos++
	return v, nil
}

func (r *bits) get(n int) (int, error) {
	v := 0
	for range n {
		b, err := r.bit()
		if err != nil {
			return 0, err
		}
		v = v<<1 | b
	}
	return v, nil
}

// maxCodeSize is the longest Huffman code.
const maxCodeSize = 16

// model is a canonical Huffman code: how many codes of each length, and
// the symbols by length, then by value.
type model struct {
	count  [maxCodeSize + 1]int
	sorted []int
}

func (m *model) prepare(sizes []uint8) error {
	m.count = [maxCodeSize + 1]int{}
	m.sorted = m.sorted[:0]
	for _, s := range sizes {
		if s > maxCodeSize {
			return ErrFormat
		}
		m.count[s]++
	}
	left := 1
	for l := 1; l <= maxCodeSize; l++ {
		left = left<<1 - m.count[l]
		if left < 0 {
			return ErrFormat // more codes than fit
		}
	}
	for l := 1; l <= maxCodeSize; l++ {
		for sym, s := range sizes {
			if int(s) == l {
				m.sorted = append(m.sorted, sym)
			}
		}
	}
	return nil
}

func (r *bits) decode(m *model) (int, error) {
	code, first, index := 0, 0, 0
	for l := 1; l <= maxCodeSize; l++ {
		b, err := r.bit()
		if err != nil {
			return 0, err
		}
		code |= b
		n := m.count[l]
		if code >= first && code-first < n {
			return m.sorted[index+code-first], nil
		}
		index += n
		first = (first + n) << 1
		code <<= 1
	}
	return 0, ErrFormat
}

// The code-length code's symbols past 16, the code lengths themselves:
// runs of zeros and repeats of the last length.
const (
	smallZeroRun = 17
	largeZeroRun = 18
	smallRepeat  = 19
	largeRepeat  = 20
	numLengthSym = 21
)

// lengthOrder is the order in which the code-length code's lengths are
// sent, the likeliest first.
var lengthOrder = [numLengthSym]int{smallZeroRun, largeZeroRun, smallRepeat, largeRepeat, 0, 8, 7, 9, 6, 10, 5, 11, 4, 12, 3, 13, 2, 14, 1, 15, 16}

// maxSymbols is the most symbols a model may have.
const maxSymbols = 8192

// model reads a model: its number of symbols, then a code for code
// lengths, then each symbol's code length.
func (r *bits) model(m *model) error {
	n, err := r.get(14)
	if err != nil {
		return err
	}
	if n == 0 || n > maxSymbols {
		return ErrFormat // a model with no symbols can't decode one
	}
	sent, err := r.get(5)
	if err != nil {
		return err
	}
	if sent < 1 || sent > numLengthSym {
		return ErrFormat
	}
	var lens [numLengthSym]uint8
	for i := range sent {
		v, err := r.get(3)
		if err != nil {
			return err
		}
		lens[lengthOrder[i]] = uint8(v)
	}
	var lm model
	if err := lm.prepare(lens[:]); err != nil {
		return err
	}
	sizes := make([]uint8, n)
	for ofs := 0; ofs < n; {
		code, err := r.decode(&lm)
		if err != nil {
			return err
		}
		run, extra, min := 0, 0, 0
		switch code {
		case smallZeroRun:
			extra, min = 3, 3
		case largeZeroRun:
			extra, min = 7, 11
		case smallRepeat:
			extra, min = 2, 3
		case largeRepeat:
			extra, min = 6, 7
		default:
			if code > maxCodeSize {
				return ErrFormat
			}
			sizes[ofs] = uint8(code)
			ofs++
			continue
		}
		if run, err = r.get(extra); err != nil {
			return err
		}
		run += min
		if run > n-ofs {
			return ErrFormat
		}
		if code == smallRepeat || code == largeRepeat {
			if ofs == 0 || sizes[ofs-1] == 0 {
				return ErrFormat
			}
			for i := range run {
				sizes[ofs+i] = sizes[ofs-1]
			}
		}
		ofs += run
	}
	if err := m.prepare(sizes); err != nil {
		return err
	}
	if len(m.sorted) == 0 {
		return ErrFormat
	}
	return nil
}
