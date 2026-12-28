// Package crunch reads what the story engine needs of a Unity
// texture's pixels: Unity's variant of the crunch format (its textures
// of formats 28, 29, 64 and 65, from Unity 2017.3 on), the blocks of
// DXT, ETC, ASTC and PVRTC, and a few plain formats, decoded to images.
package crunch

import (
	"encoding/binary"
	"errors"
)

// ErrFormat is the error for data that isn't a texture of the format it
// claims, or is one it can't read.
var ErrFormat = errors.New("crunch: not a texture it can read")

// MaxPixels is the most pixels a texture decoded may have.
const MaxPixels = 1 << 25

// The crunch formats of a file's header that Unity's crunched textures
// use.
const (
	crnDXT1  = 0
	crnDXT5  = 2
	crnETC1  = 10
	crnETC2A = 12
)

// crnSig begins a crunch file: "Hx".
const crnSig = 0x4878

// crnMinHeader is the size of a header with one level.
const crnMinHeader = 74

// palette is where a palette of a crunch file is, and how many entries
// it has.
type palette struct{ ofs, size, num int }

// header is a crunch file's header.
type header struct {
	width, height                    int
	levels, faces                    int
	format                           int
	color, colorSel, alpha, alphaSel palette
	tablesSize, tablesOfs            int
	levelOfs                         []int
}

func u24(b []byte) int { return int(b[0])<<16 | int(b[1])<<8 | int(b[2]) }

func readHeader(b []byte) (*header, error) {
	if len(b) < crnMinHeader || binary.BigEndian.Uint16(b) != crnSig {
		return nil, ErrFormat
	}
	size := int(binary.BigEndian.Uint16(b[2:]))
	dataSize := int(binary.BigEndian.Uint32(b[6:]))
	if size < crnMinHeader || size > len(b) || dataSize < size || dataSize > len(b) {
		return nil, ErrFormat
	}
	h := &header{
		width:  int(binary.BigEndian.Uint16(b[12:])),
		height: int(binary.BigEndian.Uint16(b[14:])),
		levels: int(b[16]),
		faces:  int(b[17]),
		format: int(b[18]),
	}
	pal := func(at int) palette {
		return palette{u24(b[at:]), u24(b[at+3:]), int(binary.BigEndian.Uint16(b[at+6:]))}
	}
	h.color, h.colorSel, h.alpha, h.alphaSel = pal(33), pal(41), pal(49), pal(57)
	h.tablesSize = int(binary.BigEndian.Uint16(b[65:]))
	h.tablesOfs = u24(b[67:])
	if h.width == 0 || h.height == 0 || h.levels == 0 || h.faces != 1 || 70+4*h.levels > size {
		return nil, ErrFormat
	}
	for i := range h.levels {
		h.levelOfs = append(h.levelOfs, int(binary.BigEndian.Uint32(b[70+4*i:])))
	}
	for _, p := range []palette{h.color, h.colorSel, h.alpha, h.alphaSel, {h.tablesOfs, h.tablesSize, 0}} {
		if p.size > 0 && (p.ofs < size || p.ofs > dataSize || p.size > dataSize-p.ofs) {
			return nil, ErrFormat
		}
	}
	return h, nil
}

// Unpack decodes the first level of a crunch file of Unity's variant to
// the blocks of a format: DXT1, DXT5, ETCRGB4 or ETC2RGBA8, a row of
// blocks at a time, as the file has them. It gives the level's size in
// pixels.
func Unpack(b []byte) (blocks []byte, width, height, format int, err error) {
	h, err := readHeader(b)
	if err != nil {
		return nil, 0, 0, 0, err
	}
	switch h.format {
	case crnDXT1:
		format = DXT1
	case crnDXT5:
		format = DXT5
	case crnETC1:
		format = ETCRGB4
	case crnETC2A:
		format = ETC2RGBA8
	default:
		return nil, 0, 0, 0, ErrFormat
	}
	if h.width*h.height > MaxPixels {
		return nil, 0, 0, 0, ErrFormat
	}
	dataSize := int(binary.BigEndian.Uint32(b[6:]))
	start, end := h.levelOfs[0], dataSize
	if h.levels > 1 {
		end = h.levelOfs[1]
	}
	if start < 70+4*h.levels || start > end || end > dataSize {
		return nil, 0, 0, 0, ErrFormat
	}
	bx, by := (h.width+3)/4, (h.height+3)/4
	// Each block takes at least a bit, its color selector, so a level
	// that claims more blocks than it has bits is damaged.
	if (bx+1)&^1*((by+1)&^1) > 8*(end-start)+slack {
		return nil, 0, 0, 0, ErrFormat
	}
	alpha, etc := format == DXT5 || format == ETC2RGBA8, format == ETCRGB4 || format == ETC2RGBA8
	d := &decoder{h: h, etc: etc}
	if err := d.palettes(b, alpha); err != nil {
		return nil, 0, 0, 0, err
	}
	if err := d.tables(b, alpha); err != nil {
		return nil, 0, 0, 0, err
	}
	bs := 8
	if alpha {
		bs = 16
	}
	out := make([]byte, bx*by*bs)
	unpack := d.unpack
	if etc {
		unpack = d.unpackETC
	}
	if err := unpack(b[start:end], out, bx, by, alpha); err != nil {
		return nil, 0, 0, 0, err
	}
	return out, h.width, h.height, format, nil
}

// decoder holds a crunch file's palettes and the models its levels are
// coded with.
type decoder struct {
	h         *header
	etc       bool     // its blocks are ETC's (crunchetc.go)
	colors    []uint32 // two 565 colors, the first in the low half; ETC's: one color of 5 bits a byte, and its table
	colorSels []uint32 // 2 bits a pixel, as DXT1 has them; ETC's: 2 bits a pixel, in the linear order
	alphas    []uint16 // two alphas, the first in the low byte; ETC's: an alpha, and its step and table
	alphaSels []uint16 // 3 a block: 3 bits a pixel, as DXT5 has them; ETC's: 6, 3 by columns, then 3 by rows
	reference model
	endpoint  [2]model
	selector  [2]model
}

// sub is the bit reader of a part of the file.
func sub(b []byte, p palette) *bits {
	if p.size == 0 {
		return &bits{}
	}
	return &bits{b: b[p.ofs : p.ofs+p.size]}
}

func (d *decoder) palettes(b []byte, alpha bool) error {
	h := d.h
	if h.color.num == 0 || h.colorSel.num == 0 || alpha && (h.alpha.num == 0 || h.alphaSel.num == 0) {
		return ErrFormat
	}
	// Each entry takes at least a bit a symbol.
	for _, p := range []palette{h.color, h.colorSel, h.alpha, h.alphaSel} {
		if p.num > 8*p.size+slack {
			return ErrFormat
		}
	}
	if err := d.colorEndpoints(sub(b, h.color), h.color.num); err != nil {
		return err
	}
	if err := d.colorSelectors(sub(b, h.colorSel), h.colorSel.num); err != nil {
		return err
	}
	if !alpha {
		return nil
	}
	if err := d.alphaEndpoints(sub(b, h.alpha), h.alpha.num); err != nil {
		return err
	}
	return d.alphaSelectors(sub(b, h.alphaSel), h.alphaSel.num)
}

func (d *decoder) colorEndpoints(r *bits, n int) error {
	if d.etc {
		return d.etcEndpoints(r, n)
	}
	var dm [2]model
	for i := range dm {
		if err := r.model(&dm[i]); err != nil {
			return err
		}
	}
	d.colors = make([]uint32, n)
	var a, b, c, e, f, g uint32
	for i := range d.colors {
		next := func(m *model, v *uint32, mask uint32) {
			s, err := r.decode(m)
			if err != nil && r.err == nil {
				r.err = err
			}
			*v = (*v + uint32(s)) & mask
		}
		next(&dm[0], &a, 31)
		next(&dm[1], &b, 63)
		next(&dm[0], &c, 31)
		next(&dm[0], &e, 31)
		next(&dm[1], &f, 63)
		next(&dm[0], &g, 31)
		if r.err != nil {
			return r.err
		}
		d.colors[i] = c | b<<5 | a<<11 | g<<16 | f<<21 | e<<27
	}
	return nil
}

func (d *decoder) colorSelectors(r *bits, n int) error {
	var dm model
	if err := r.model(&dm); err != nil {
		return err
	}
	d.colorSels = make([]uint32, n)
	var s uint32
	for i := range d.colorSels {
		for j := 0; j < 32; j += 4 {
			v, err := r.decode(&dm)
			if err != nil {
				return err
			}
			s ^= uint32(v) << j
		}
		if d.etc {
			d.colorSels[i] = s
			continue
		}
		// From the linear order (0, 1/3, 2/3, 1 of the way) to DXT1's.
		d.colorSels[i] = (s^s<<1)&0xAAAAAAAA | s>>1&0x55555555
	}
	return nil
}

func (d *decoder) alphaEndpoints(r *bits, n int) error {
	var dm model
	if err := r.model(&dm); err != nil {
		return err
	}
	d.alphas = make([]uint16, n)
	var a, b uint32
	for i := range d.alphas {
		sa, err := r.decode(&dm)
		if err != nil {
			return err
		}
		sb, err := r.decode(&dm)
		if err != nil {
			return err
		}
		a, b = (a+uint32(sa))&255, (b+uint32(sb))&255
		d.alphas[i] = uint16(a | b<<8)
	}
	return nil
}

// dxt5FromLinear maps an alpha selector in the linear order to DXT5's.
var dxt5FromLinear = [8]uint32{0, 2, 3, 4, 5, 6, 7, 1}

func (d *decoder) alphaSelectors(r *bits, n int) error {
	if d.etc {
		return d.etcAlphaSelectors(r, n)
	}
	var dm model
	if err := r.model(&dm); err != nil {
		return err
	}
	d.alphaSels = make([]uint16, 3*n)
	var lin [2]uint32
	for i := 0; i < len(d.alphaSels); i += 3 {
		var s [2]uint32
		for k := range s {
			for j := 0; j < 24; j += 6 {
				v, err := r.decode(&dm)
				if err != nil {
					return err
				}
				lin[k] ^= uint32(v) << j
				six := lin[k] >> j & 0x3F
				s[k] |= (dxt5FromLinear[six&7] | dxt5FromLinear[six>>3]<<3) << j
			}
		}
		d.alphaSels[i] = uint16(s[0])
		d.alphaSels[i+1] = uint16(s[0]>>16 | s[1]<<8)
		d.alphaSels[i+2] = uint16(s[1] >> 8)
	}
	return nil
}

func (d *decoder) tables(b []byte, alpha bool) error {
	r := sub(b, palette{d.h.tablesOfs, d.h.tablesSize, 0})
	if err := r.model(&d.reference); err != nil {
		return err
	}
	if err := r.model(&d.endpoint[0]); err != nil {
		return err
	}
	if err := r.model(&d.selector[0]); err != nil {
		return err
	}
	if !alpha {
		return nil
	}
	if err := r.model(&d.endpoint[1]); err != nil {
		return err
	}
	return r.model(&d.selector[1])
}

// unpack decodes a level's blocks, bx by by of them, into out. Blocks
// come in groups of 2 by 2, each group's first symbol saying where each
// of its blocks' endpoints come from: a new one, coded as a step from
// the last, the last one again, or the one of the block above.
func (d *decoder) unpack(level, out []byte, bx, by int, dxt5 bool) error {
	r := &bits{b: level}
	width, height := (bx+1)&^1, (by+1)&^1
	type above struct{ ref, color, alpha int }
	buf := make([]above, width)
	color, alpha := 0, 0
	nColor, nAlpha := len(d.colors), len(d.alphas)
	var group int
	bs := 8
	if dxt5 {
		bs = 16
	}
	for y := range height {
		for x := range width {
			if y&1 == 0 && x&1 == 0 {
				g, err := r.decode(&d.reference)
				if err != nil {
					return err
				}
				group = g
			}
			cell := &buf[x]
			var ref int
			if y&1 == 1 {
				ref = cell.ref
			} else {
				ref = group & 3
				group >>= 2
				cell.ref = group & 3
				group >>= 2
			}
			switch ref {
			case 0:
				dc, err := r.decode(&d.endpoint[0])
				if err != nil {
					return err
				}
				if color += dc; color >= nColor {
					color -= nColor
				}
				cell.color = color
				if dxt5 {
					da, err := r.decode(&d.endpoint[1])
					if err != nil {
						return err
					}
					if alpha += da; alpha >= nAlpha {
						alpha -= nAlpha
					}
					cell.alpha = alpha
				}
			case 1:
				cell.color, cell.alpha = color, alpha
			default:
				color, alpha = cell.color, cell.alpha
			}
			cs, err := r.decode(&d.selector[0])
			if err != nil {
				return err
			}
			as := 0
			if dxt5 {
				if as, err = r.decode(&d.selector[1]); err != nil {
					return err
				}
			}
			if color >= nColor || cs >= len(d.colorSels) || dxt5 && (alpha >= nAlpha || 3*as >= len(d.alphaSels)) {
				return ErrFormat
			}
			if x >= bx || y >= by {
				continue
			}
			p := out[(y*bx+x)*bs:]
			if dxt5 {
				sel := d.alphaSels[3*as:]
				binary.LittleEndian.PutUint16(p, d.alphas[alpha])
				binary.LittleEndian.PutUint16(p[2:], sel[0])
				binary.LittleEndian.PutUint16(p[4:], sel[1])
				binary.LittleEndian.PutUint16(p[6:], sel[2])
				p = p[8:]
			}
			binary.LittleEndian.PutUint32(p, d.colors[color])
			binary.LittleEndian.PutUint32(p[4:], d.colorSels[cs])
		}
	}
	return nil
}
