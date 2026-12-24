// Package font reads the outlines of a TrueType or OpenType font, with
// glyf or CFF outlines, and draws text with them: what a picture drawn
// of an app's screen needs of a font, with the standard library alone.
// It reads no hinting, kerning or shaping: each character is its glyph,
// placed by its advance. Every offset it follows is checked against the
// file's size.
package font

import (
	"encoding/binary"
	"errors"
)

// ErrFormat is a file that isn't a font it reads, or is damaged.
var ErrFormat = errors.New("not a TrueType or OpenType font, or a damaged one")

// Font is a font read.
type Font struct {
	b          []byte
	unitsPerEm int
	ascent     int // above the baseline, in font units
	descent    int // below it, as a negative number
	nMetrics   int
	hmtx       []byte
	cmap       []byte // the subtable read: format 4 or 12
	cmapFormat int
	loca       []byte
	locaLong   bool
	glyf       []byte
	nGlyphs    int
	cff        *cff
	name       string
}

// Name is the name f goes by, its PostScript name; "" for none.
func (f *Font) Name() string { return f.name }

// nameOf is the PostScript name in the font's table of names t.
func nameOf(t []byte) string {
	const postScript = 6
	at := u16(t, 4)
	for i := range u16(t, 2) {
		r := 6 + 12*i
		n, o := u16(t, r+8), at+u16(t, r+10)
		if r+12 > len(t) {
			break
		}
		if u16(t, r+6) != postScript || n == 0 || o+n > len(t) {
			continue
		}
		b := t[o : o+n]
		if u16(t, r) != 1 { // two bytes a letter, but on the Macintosh
			var one []byte
			for k := 1; k < n; k += 2 {
				one = append(one, b[k])
			}
			b = one
		}
		return string(b)
	}
	return ""
}

func u16(b []byte, o int) int {
	if o < 0 || o+2 > len(b) {
		return 0
	}
	return int(binary.BigEndian.Uint16(b[o:]))
}

func i16(b []byte, o int) int { return int(int16(u16(b, o))) }

func u32(b []byte, o int) int {
	if o < 0 || o+4 > len(b) {
		return 0
	}
	return int(binary.BigEndian.Uint32(b[o:]))
}

// Parse reads the font b, the first of a collection.
func Parse(b []byte) (*Font, error) {
	if len(b) >= 12 && string(b[:4]) == "ttcf" {
		o := u32(b, 12)
		if o <= 0 || o >= len(b) {
			return nil, ErrFormat
		}
		return parseAt(b, o)
	}
	return parseAt(b, 0)
}

func parseAt(b []byte, base int) (*Font, error) {
	if base+12 > len(b) {
		return nil, ErrFormat
	}
	switch v := u32(b, base); v {
	case 0x00010000, 0x4f54544f, 0x74727565: // 1.0, "OTTO", "true"
	default:
		return nil, ErrFormat
	}
	tables := map[string][]byte{}
	n := u16(b, base+4)
	for i := range n {
		r := base + 12 + 16*i
		if r+16 > len(b) {
			return nil, ErrFormat
		}
		off, size := u32(b, r+8), u32(b, r+12)
		if off < 0 || size < 0 || off+size > len(b) || off+size < off {
			return nil, ErrFormat
		}
		tables[string(b[r:r+4])] = b[off : off+size]
	}
	f := &Font{b: b, name: nameOf(tables["name"])}
	head, hhea, maxp := tables["head"], tables["hhea"], tables["maxp"]
	if len(head) < 54 || len(hhea) < 36 || len(maxp) < 6 {
		return nil, ErrFormat
	}
	f.unitsPerEm = u16(head, 18)
	if f.unitsPerEm < 16 || f.unitsPerEm > 16384 {
		return nil, ErrFormat
	}
	f.locaLong = i16(head, 50) == 1
	f.ascent, f.descent = i16(hhea, 4), i16(hhea, 6)
	if os2 := tables["OS/2"]; len(os2) >= 78 && f.ascent == 0 {
		f.ascent, f.descent = i16(os2, 68), i16(os2, 70)
	}
	f.nMetrics, f.hmtx = u16(hhea, 34), tables["hmtx"]
	f.nGlyphs = u16(maxp, 4)
	if err := f.readCmap(tables["cmap"]); err != nil {
		return nil, err
	}
	switch {
	case tables["CFF "] != nil:
		c, err := readCFF(tables["CFF "])
		if err != nil {
			return nil, err
		}
		f.cff = c
	case tables["glyf"] != nil && tables["loca"] != nil:
		f.glyf, f.loca = tables["glyf"], tables["loca"]
	default:
		return nil, ErrFormat
	}
	return f, nil
}

// readCmap takes the font's Unicode character map: a format 12 subtable,
// else a format 4 one, of a Unicode or Windows Unicode encoding.
func (f *Font) readCmap(c []byte) error {
	n := u16(c, 2)
	best, bestFormat := []byte(nil), 0
	for i := range n {
		r := 4 + 8*i
		pid, eid, off := u16(c, r), u16(c, r+2), u32(c, r+4)
		if off <= 0 || off >= len(c) || !(pid == 0 || pid == 3 && (eid == 1 || eid == 10)) {
			continue
		}
		sub := c[off:]
		switch format := u16(sub, 0); {
		case format == 12 && len(sub) >= 16:
			l := u32(sub, 4)
			if l > len(sub) || l < 16 {
				continue
			}
			best, bestFormat = sub[:l], 12
		case format == 4 && bestFormat != 12 && len(sub) >= 14:
			l := u16(sub, 2)
			if l > len(sub) || l < 14 {
				l = len(sub)
			}
			best, bestFormat = sub[:l], 4
		}
	}
	if best == nil {
		return ErrFormat
	}
	f.cmap, f.cmapFormat = best, bestFormat
	return nil
}

// Index is the glyph of character r; 0, the missing glyph, if the font
// has none.
func (f *Font) Index(r rune) int {
	c := f.cmap
	if f.cmapFormat == 12 {
		n := u32(c, 12)
		lo, hi := 0, n
		for lo < hi {
			m := (lo + hi) / 2
			g := 16 + 12*m
			start, end := u32(c, g), u32(c, g+4)
			switch {
			case int(r) < start:
				hi = m
			case int(r) > end:
				lo = m + 1
			default:
				return u32(c, g+8) + int(r) - start
			}
		}
		return 0
	}
	if r > 0xffff {
		return 0
	}
	segs := u16(c, 6) / 2
	for i := range segs {
		end := u16(c, 14+2*i)
		if int(r) > end {
			continue
		}
		start := u16(c, 16+2*segs+2*i)
		if int(r) < start {
			return 0
		}
		delta := u16(c, 16+4*segs+2*i)
		ro := 16 + 6*segs + 2*i
		rangeOff := u16(c, ro)
		if rangeOff == 0 {
			return (int(r) + delta) & 0xffff
		}
		g := u16(c, ro+rangeOff+2*(int(r)-start))
		if g == 0 {
			return 0
		}
		return (g + delta) & 0xffff
	}
	return 0
}

// Has reports whether the font has a glyph for r.
func (f *Font) Has(r rune) bool { return f.Index(r) != 0 }

// advance is glyph g's advance width, in font units.
func (f *Font) advance(g int) int {
	if f.nMetrics == 0 {
		return f.unitsPerEm / 2
	}
	if g >= f.nMetrics {
		g = f.nMetrics - 1
	}
	return u16(f.hmtx, 4*g)
}

// Segment is a part of a glyph's outline: a move (a contour's start), a
// line, a quadratic or a cubic curve to P[n-1], its control points
// before it; in font units, y up.
type Segment struct {
	Op int // MoveTo, LineTo, QuadTo, CubicTo
	P  [3][2]float64
}

// The kinds of a Segment.
const (
	MoveTo = iota
	LineTo
	QuadTo
	CubicTo
)

// maxSegments is the most segments a glyph's outline is read of.
const maxSegments = 1 << 14

// outline is glyph g's outline.
func (f *Font) outline(g int) []Segment {
	if g < 0 || g >= f.nGlyphs {
		return nil
	}
	if f.cff != nil {
		return f.cff.outline(g)
	}
	var out []Segment
	f.glyfOutline(g, 0, [6]float64{1, 0, 0, 1, 0, 0}, &out)
	return out
}

// glyfAt is glyph g's data in glyf.
func (f *Font) glyfAt(g int) []byte {
	var a, b int
	if f.locaLong {
		a, b = u32(f.loca, 4*g), u32(f.loca, 4*g+4)
	} else {
		a, b = 2*u16(f.loca, 2*g), 2*u16(f.loca, 2*g+2)
	}
	if a < 0 || b <= a || b > len(f.glyf) {
		return nil
	}
	return f.glyf[a:b]
}

// glyfOutline adds glyph g's outline, transformed by m (a b c d e f:
// x' = a x + c y + e), to out; depth counts the composites it is in.
func (f *Font) glyfOutline(g, depth int, m [6]float64, out *[]Segment) {
	d := f.glyfAt(g)
	if len(d) < 10 || depth > 8 || len(*out) > maxSegments {
		return
	}
	tr := func(x, y float64) [2]float64 { return [2]float64{m[0]*x + m[2]*y + m[4], m[1]*x + m[3]*y + m[5]} }
	nc := i16(d, 0)
	if nc < 0 { // a composite
		o := 10
		for {
			flags, idx := u16(d, o), u16(d, o+2)
			o += 4
			var dx, dy float64
			if flags&1 != 0 {
				dx, dy = float64(i16(d, o)), float64(i16(d, o+2))
				o += 4
			} else {
				if o+2 > len(d) {
					return
				}
				dx, dy = float64(int8(d[o])), float64(int8(d[o+1]))
				o += 2
			}
			a, b, c, dd := 1.0, 0.0, 0.0, 1.0
			f2 := func(o int) float64 { return float64(i16(d, o)) / 16384 }
			switch {
			case flags&8 != 0:
				a = f2(o)
				dd = a
				o += 2
			case flags&0x40 != 0:
				a, dd = f2(o), f2(o+2)
				o += 4
			case flags&0x80 != 0:
				a, b, c, dd = f2(o), f2(o+2), f2(o+4), f2(o+6)
				o += 8
			}
			if flags&2 == 0 { // point matching: not read, placed at the origin
				dx, dy = 0, 0
			}
			sub := [6]float64{a, b, c, dd, dx, dy}
			mm := [6]float64{ // m after sub
				m[0]*sub[0] + m[2]*sub[1], m[1]*sub[0] + m[3]*sub[1],
				m[0]*sub[2] + m[2]*sub[3], m[1]*sub[2] + m[3]*sub[3],
				m[0]*sub[4] + m[2]*sub[5] + m[4], m[1]*sub[4] + m[3]*sub[5] + m[5],
			}
			f.glyfOutline(idx, depth+1, mm, out)
			if flags&0x20 == 0 || o >= len(d) {
				return
			}
		}
	}
	ends := make([]int, nc)
	for i := range nc {
		ends[i] = u16(d, 10+2*i)
	}
	if nc == 0 {
		return
	}
	np := ends[nc-1] + 1
	o := 10 + 2*nc
	o += 2 + u16(d, o) // the instructions
	if np > maxSegments || o > len(d) {
		return
	}
	flags := make([]byte, 0, np)
	for len(flags) < np && o < len(d) {
		fl := d[o]
		o++
		flags = append(flags, fl)
		if fl&8 != 0 && o < len(d) {
			n := int(d[o])
			o++
			for range n {
				if len(flags) < np {
					flags = append(flags, fl)
				}
			}
		}
	}
	if len(flags) < np {
		return
	}
	coords := func(short, same byte) []float64 {
		v, out := 0, make([]float64, np)
		for i, fl := range flags {
			switch {
			case fl&short != 0:
				if o >= len(d) {
					return nil
				}
				if fl&same != 0 {
					v += int(d[o])
				} else {
					v -= int(d[o])
				}
				o++
			case fl&same == 0:
				v += i16(d, o)
				o += 2
			}
			out[i] = float64(v)
		}
		return out
	}
	xs := coords(2, 16)
	ys := coords(4, 32)
	if xs == nil || ys == nil || o > len(d)+2 {
		return
	}
	start := 0
	for _, end := range ends {
		if end < start || end >= np {
			return
		}
		pts := make([][2]float64, 0, end-start+1)
		on := make([]bool, 0, end-start+1)
		for i := start; i <= end; i++ {
			pts, on = append(pts, tr(xs[i], ys[i])), append(on, flags[i]&1 != 0)
		}
		start = end + 1
		addQuadContour(pts, on, out)
	}
}

// addQuadContour adds a TrueType contour, its points pts, each on the
// curve or a control point, to out.
func addQuadContour(pts [][2]float64, on []bool, out *[]Segment) {
	n := len(pts)
	if n == 0 {
		return
	}
	mid := func(a, b [2]float64) [2]float64 { return [2]float64{(a[0] + b[0]) / 2, (a[1] + b[1]) / 2} }
	first := 0
	for first < n && !on[first] {
		first++
	}
	var start [2]float64
	if first == n { // no point on the curve: start between the first two
		start, first = mid(pts[0], pts[1%n]), 0
	} else {
		start = pts[first]
	}
	*out = append(*out, Segment{Op: MoveTo, P: [3][2]float64{start}})
	var ctrl *[2]float64
	for k := 1; k <= n; k++ {
		i := (first + k) % n
		p := pts[i]
		if on[i] {
			if ctrl != nil {
				*out = append(*out, Segment{Op: QuadTo, P: [3][2]float64{*ctrl, p}})
				ctrl = nil
			} else {
				*out = append(*out, Segment{Op: LineTo, P: [3][2]float64{p}})
			}
			continue
		}
		if ctrl != nil {
			m := mid(*ctrl, p)
			*out = append(*out, Segment{Op: QuadTo, P: [3][2]float64{*ctrl, m}})
		}
		c := p
		ctrl = &c
	}
	if ctrl != nil {
		*out = append(*out, Segment{Op: QuadTo, P: [3][2]float64{*ctrl, start}})
	}
}
