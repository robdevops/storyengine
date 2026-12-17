package font

// cff is a CFF table's outlines: its glyphs' Type 2 charstrings and the
// subroutines they call. A CID-keyed font's are read too, each glyph
// with its own font dict's local subroutines.
type cff struct {
	glyphs [][]byte
	global [][]byte
	local  [][]byte   // a plain font's local subroutines
	fdSubs [][][]byte // a CID-keyed font's, by font dict
	fdOf   []byte     // each glyph's font dict, for a CID-keyed font
}

// index reads a CFF INDEX at o of b: its objects, and the offset after
// it; false if it is damaged.
func index(b []byte, o int) ([][]byte, int, bool) {
	n := u16(b, o)
	if o+2 > len(b) {
		return nil, o, false
	}
	if n == 0 {
		return nil, o + 2, true
	}
	if o+3 > len(b) {
		return nil, o, false
	}
	size := int(b[o+2])
	if size < 1 || size > 4 {
		return nil, o, false
	}
	offAt := func(i int) int {
		p := o + 3 + i*size
		if p+size > len(b) {
			return -1
		}
		v := 0
		for k := range size {
			v = v<<8 | int(b[p+k])
		}
		return v
	}
	data := o + 3 + (n+1)*size - 1
	out := make([][]byte, n)
	prev := offAt(0)
	for i := range n {
		next := offAt(i + 1)
		if prev < 1 || next < prev || data+next > len(b) {
			return nil, o, false
		}
		out[i] = b[data+prev : data+next]
		prev = next
	}
	return out, data + prev, true
}

// dict reads a CFF DICT: each operator's operands, by operator (12 x as
// 1200 + x).
func dict(d []byte) map[int][]float64 {
	out := map[int][]float64{}
	var ops []float64
	for i := 0; i < len(d); {
		b0 := d[i]
		switch {
		case b0 <= 21:
			op := int(b0)
			i++
			if b0 == 12 && i < len(d) {
				op = 1200 + int(d[i])
				i++
			}
			out[op] = ops
			ops = nil
		case b0 == 28 && i+2 < len(d):
			ops = append(ops, float64(int16(uint16(d[i+1])<<8|uint16(d[i+2]))))
			i += 3
		case b0 == 29 && i+4 < len(d):
			ops = append(ops, float64(int32(uint32(d[i+1])<<24|uint32(d[i+2])<<16|uint32(d[i+3])<<8|uint32(d[i+4]))))
			i += 5
		case b0 == 30: // a real number, nibbles: not needed, skipped
			i++
			for i < len(d) && d[i]&0x0f != 0x0f && d[i]&0xf0 != 0xf0 {
				i++
			}
			i++
			ops = append(ops, 0)
		case b0 >= 32 && b0 <= 246:
			ops = append(ops, float64(int(b0)-139))
			i++
		case b0 >= 247 && b0 <= 250 && i+1 < len(d):
			ops = append(ops, float64((int(b0)-247)*256+int(d[i+1])+108))
			i += 2
		case b0 >= 251 && b0 <= 254 && i+1 < len(d):
			ops = append(ops, float64(-(int(b0)-251)*256-int(d[i+1])-108))
			i += 2
		default:
			return out
		}
		if len(ops) > 48 {
			return out
		}
	}
	return out
}

// readCFF reads a CFF table.
func readCFF(b []byte) (*cff, error) {
	if len(b) < 4 {
		return nil, ErrFormat
	}
	o := int(b[2])
	_, o, ok := index(b, o) // names
	if !ok {
		return nil, ErrFormat
	}
	tops, o, ok := index(b, o)
	if !ok || len(tops) == 0 {
		return nil, ErrFormat
	}
	_, o, ok = index(b, o) // strings
	if !ok {
		return nil, ErrFormat
	}
	c := &cff{}
	if c.global, _, ok = index(b, o); !ok {
		return nil, ErrFormat
	}
	top := dict(tops[0])
	at := func(ops []float64) int {
		if len(ops) == 0 {
			return -1
		}
		return int(ops[len(ops)-1])
	}
	cs := at(top[17])
	if cs <= 0 || cs >= len(b) {
		return nil, ErrFormat
	}
	if c.glyphs, _, ok = index(b, cs); !ok {
		return nil, ErrFormat
	}
	private := func(ops []float64) [][]byte {
		if len(ops) < 2 {
			return nil
		}
		size, off := int(ops[0]), int(ops[1])
		if off <= 0 || size < 0 || off+size > len(b) {
			return nil
		}
		p := dict(b[off : off+size])
		if s := at(p[19]); s > 0 && off+s < len(b) {
			subs, _, _ := index(b, off+s)
			return subs
		}
		return nil
	}
	c.local = private(top[18])
	if fda, fds := at(top[1236]), at(top[1237]); fda > 0 && fds > 0 && fda < len(b) && fds < len(b) { // FDArray, FDSelect
		fds2, _, ok := index(b, fda)
		if ok {
			for _, fd := range fds2 {
				c.fdSubs = append(c.fdSubs, private(dict(fd)[18]))
			}
			c.fdOf = fdSelect(b, fds, len(c.glyphs))
		}
	}
	return c, nil
}

// fdSelect is each glyph's font dict, from an FDSelect at o.
func fdSelect(b []byte, o, n int) []byte {
	out := make([]byte, n)
	switch b[o] {
	case 0:
		for i := range n {
			if o+1+i < len(b) {
				out[i] = b[o+1+i]
			}
		}
	case 3:
		nr := u16(b, o+1)
		for r := range nr {
			p := o + 3 + 3*r
			first, fd, next := u16(b, p), byte(0), u16(b, p+3)
			if p+2 < len(b) {
				fd = b[p+2]
			}
			for g := first; g < next && g < n; g++ {
				out[g] = fd
			}
		}
	}
	return out
}

// bias is the bias of a subroutine number, by how many there are.
func bias(n int) int {
	switch {
	case n < 1240:
		return 107
	case n < 33900:
		return 1131
	}
	return 32768
}

// outline is glyph g's outline, its Type 2 charstring run.
func (c *cff) outline(g int) []Segment {
	if g >= len(c.glyphs) {
		return nil
	}
	local := c.local
	if c.fdOf != nil && g < len(c.fdOf) && int(c.fdOf[g]) < len(c.fdSubs) {
		local = c.fdSubs[c.fdOf[g]]
	}
	r := &charRun{c: c, local: local}
	r.run(c.glyphs[g], 0)
	if r.open {
		r.out = append(r.out, Segment{Op: LineTo, P: [3][2]float64{r.start}})
	}
	return r.out
}

// charRun is a Type 2 charstring run.
type charRun struct {
	c          *cff
	local      [][]byte
	stack      []float64
	x, y       float64
	start      [2]float64
	open       bool
	stems      int
	widthTaken bool
	out        []Segment
	done       bool
	steps      int
}

func (r *charRun) move(dx, dy float64) {
	if r.open {
		r.out = append(r.out, Segment{Op: LineTo, P: [3][2]float64{r.start}})
	}
	r.x, r.y = r.x+dx, r.y+dy
	r.start, r.open = [2]float64{r.x, r.y}, true
	r.out = append(r.out, Segment{Op: MoveTo, P: [3][2]float64{r.start}})
}

func (r *charRun) line(dx, dy float64) {
	r.x, r.y = r.x+dx, r.y+dy
	r.out = append(r.out, Segment{Op: LineTo, P: [3][2]float64{{r.x, r.y}}})
}

func (r *charRun) curve(a, b, c, d, e, f float64) {
	x1, y1 := r.x+a, r.y+b
	x2, y2 := x1+c, y1+d
	r.x, r.y = x2+e, y2+f
	r.out = append(r.out, Segment{Op: CubicTo, P: [3][2]float64{{x1, y1}, {x2, y2}, {r.x, r.y}}})
}

// width drops the glyph's width, if the stack holds one more operand
// than an operator takes (n, or a multiple of it).
func (r *charRun) width(odd bool) {
	if !r.widthTaken && odd && len(r.stack) > 0 {
		r.stack = r.stack[1:]
	}
	r.widthTaken = true
}

// run runs charstring cs, depth subroutines deep.
func (r *charRun) run(cs []byte, depth int) {
	if depth > 10 {
		r.done = true
		return
	}
	for i := 0; i < len(cs) && !r.done; {
		if r.steps++; r.steps > 1<<16 || len(r.out) > maxSegments {
			r.done = true
			return
		}
		b0 := cs[i]
		if b0 >= 32 || b0 == 28 {
			var v float64
			switch {
			case b0 == 28 && i+2 < len(cs):
				v, i = float64(int16(uint16(cs[i+1])<<8|uint16(cs[i+2]))), i+3
			case b0 >= 32 && b0 <= 246:
				v, i = float64(int(b0)-139), i+1
			case b0 >= 247 && b0 <= 250 && i+1 < len(cs):
				v, i = float64((int(b0)-247)*256+int(cs[i+1])+108), i+2
			case b0 >= 251 && b0 <= 254 && i+1 < len(cs):
				v, i = float64(-(int(b0)-251)*256-int(cs[i+1])-108), i+2
			case b0 == 255 && i+4 < len(cs):
				v, i = float64(int32(uint32(cs[i+1])<<24|uint32(cs[i+2])<<16|uint32(cs[i+3])<<8|uint32(cs[i+4])))/65536, i+5
			default:
				r.done = true
				return
			}
			if len(r.stack) < 48 {
				r.stack = append(r.stack, v)
			}
			continue
		}
		i++
		s := r.stack
		switch b0 {
		case 1, 3, 18, 23: // hstem, vstem, hstemhm, vstemhm
			r.width(len(s)%2 == 1)
			r.stems += len(r.stack) / 2
		case 19, 20: // hintmask, cntrmask
			r.width(len(s)%2 == 1)
			r.stems += len(r.stack) / 2
			i += (r.stems + 7) / 8
		case 21: // rmoveto
			r.width(len(s) > 2)
			s = r.stack
			if len(s) >= 2 {
				r.move(s[0], s[1])
			}
		case 22: // hmoveto
			r.width(len(s) > 1)
			s = r.stack
			if len(s) >= 1 {
				r.move(s[0], 0)
			}
		case 4: // vmoveto
			r.width(len(s) > 1)
			s = r.stack
			if len(s) >= 1 {
				r.move(0, s[0])
			}
		case 5: // rlineto
			for k := 0; k+1 < len(s); k += 2 {
				r.line(s[k], s[k+1])
			}
		case 6, 7: // hlineto, vlineto
			h := b0 == 6
			for k := range s {
				if h {
					r.line(s[k], 0)
				} else {
					r.line(0, s[k])
				}
				h = !h
			}
		case 8: // rrcurveto
			for k := 0; k+5 < len(s); k += 6 {
				r.curve(s[k], s[k+1], s[k+2], s[k+3], s[k+4], s[k+5])
			}
		case 24: // rcurveline
			k := 0
			for ; k+5 < len(s)-2; k += 6 {
				r.curve(s[k], s[k+1], s[k+2], s[k+3], s[k+4], s[k+5])
			}
			if k+1 < len(s) {
				r.line(s[k], s[k+1])
			}
		case 25: // rlinecurve
			k := 0
			for ; k+1 < len(s)-6; k += 2 {
				r.line(s[k], s[k+1])
			}
			if k+5 < len(s) {
				r.curve(s[k], s[k+1], s[k+2], s[k+3], s[k+4], s[k+5])
			}
		case 26: // vvcurveto
			k, dx := 0, 0.0
			if len(s)%4 == 1 {
				dx, k = s[0], 1
			}
			for ; k+3 < len(s); k += 4 {
				r.curve(dx, s[k], s[k+1], s[k+2], 0, s[k+3])
				dx = 0
			}
		case 27: // hhcurveto
			k, dy := 0, 0.0
			if len(s)%4 == 1 {
				dy, k = s[0], 1
			}
			for ; k+3 < len(s); k += 4 {
				r.curve(s[k], dy, s[k+1], s[k+2], s[k+3], 0)
				dy = 0
			}
		case 30, 31: // vhcurveto, hvcurveto
			h := b0 == 31
			for k := 0; k+3 < len(s); k += 4 {
				last := 0.0
				if len(s)-k == 5 {
					last = s[k+4]
				}
				if h {
					r.curve(s[k], 0, s[k+1], s[k+2], last, s[k+3])
				} else {
					r.curve(0, s[k], s[k+1], s[k+2], s[k+3], last)
				}
				h = !h
			}
		case 10, 29: // callsubr, callgsubr
			if len(s) == 0 {
				r.done = true
				return
			}
			subs := r.local
			if b0 == 29 {
				subs = r.c.global
			}
			n := int(s[len(s)-1]) + bias(len(subs))
			r.stack = s[:len(s)-1]
			if n < 0 || n >= len(subs) {
				r.done = true
				return
			}
			r.run(subs[n], depth+1)
			continue
		case 11: // return
			return
		case 14: // endchar
			r.width(len(s) == 1 || len(s) == 5)
			r.done = true
			return
		case 12:
			if i >= len(cs) {
				r.done = true
				return
			}
			op := cs[i]
			i++
			switch {
			case op == 35 && len(s) >= 12: // flex
				r.curve(s[0], s[1], s[2], s[3], s[4], s[5])
				r.curve(s[6], s[7], s[8], s[9], s[10], s[11])
			case op == 34 && len(s) >= 7: // hflex
				y := r.y
				r.curve(s[0], 0, s[1], s[2], s[3], 0)
				r.curve(s[4], 0, s[5], y-r.y, s[6], 0)
			case op == 36 && len(s) >= 9: // hflex1
				y := r.y
				r.curve(s[0], s[1], s[2], s[3], s[4], 0)
				r.curve(s[5], 0, s[6], s[7], s[8], y-r.y-s[7])
			case op == 37 && len(s) >= 11: // flex1
				x0, y0 := r.x, r.y
				dx := s[0] + s[2] + s[4] + s[6] + s[8]
				dy := s[1] + s[3] + s[5] + s[7] + s[9]
				r.curve(s[0], s[1], s[2], s[3], s[4], s[5])
				if abs(dx) > abs(dy) {
					r.curve(s[6], s[7], s[8], s[9], s[10], y0-(r.y+s[7]+s[9]))
				} else {
					r.curve(s[6], s[7], s[8], s[9], x0-(r.x+s[6]+s[8]), s[10])
				}
			}
		default: // an operator not read: its operands dropped
		}
		r.stack = r.stack[:0]
	}
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
