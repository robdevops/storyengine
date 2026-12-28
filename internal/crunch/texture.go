package crunch

import (
	"encoding/binary"
	"image"
	"math"
)

// Unity's texture formats this package decodes.
const (
	Alpha8       = 1
	ARGB4444     = 2
	RGB24        = 3
	RGBA32       = 4
	ARGB32       = 5
	RGB565       = 7
	DXT1         = 10
	DXT5         = 12
	RGBA4444     = 13
	BGRA32       = 14
	DXT1Crunched = 28
	DXT5Crunched = 29
	ETCCrunched  = 64
	ETC2Crunched = 65 // of ETC2RGBA8
	ETCRGB4      = 34
	ETC2RGB      = 45
	ETC2RGBA8    = 47
	PVRTCRGB4    = 32
	PVRTCRGBA4   = 33
)

// Texture decodes the first level of a Unity texture of format, width w
// and height h, from its data, upright: Unity keeps a texture's bottom
// row first, the image has its top row first.
func Texture(format, w, h int, data []byte) (*image.NRGBA, error) {
	if w <= 0 || h <= 0 || w > MaxPixels/h {
		return nil, ErrFormat
	}
	var m *image.NRGBA
	switch format {
	case DXT1Crunched, DXT5Crunched, ETCCrunched, ETC2Crunched:
		blocks, cw, ch, of, err := Unpack(data)
		if err != nil {
			return nil, err
		}
		if cw != w || ch != h || of != map[int]int{DXT1Crunched: DXT1, DXT5Crunched: DXT5, ETCCrunched: ETCRGB4, ETC2Crunched: ETC2RGBA8}[format] {
			return nil, ErrFormat
		}
		if of == DXT1 || of == DXT5 {
			m = decodeDXT(blocks, w, h, of == DXT5)
		} else {
			m = decodeETC(blocks, w, h, of == ETC2RGBA8)
		}
	case DXT1, DXT5:
		dxt5 := format == DXT5
		bs := 8
		if dxt5 {
			bs = 16
		}
		if len(data) < ((w+3)/4)*((h+3)/4)*bs {
			return nil, ErrFormat
		}
		m = decodeDXT(data, w, h, dxt5)
	case ETCRGB4, ETC2RGB, ETC2RGBA8:
		bs := 8
		if format == ETC2RGBA8 {
			bs = 16
		}
		if len(data) < ((w+3)/4)*((h+3)/4)*bs {
			return nil, ErrFormat
		}
		m = decodeETC(data, w, h, format == ETC2RGBA8)
	case PVRTCRGB4, PVRTCRGBA4:
		if m = decodePVRTC(data, w, h); m == nil {
			return nil, ErrFormat
		}
	default:
		if side := astcSizes[format]; side > 0 {
			if m = decodeASTC(data, w, h, side); m == nil {
				return nil, ErrFormat
			}
			break
		}
		px, ok := plain[format]
		if !ok {
			return nil, ErrFormat
		}
		if len(data)/px.size < w*h {
			return nil, ErrFormat
		}
		m = image.NewNRGBA(image.Rect(0, 0, w, h))
		for i := range w * h {
			r, g, b, a := px.get(data[i*px.size:])
			copy(m.Pix[4*i:], []byte{r, g, b, a})
		}
	}
	flip(m)
	return m, nil
}

// plain are the formats of a pixel at a time: its size in bytes, and
// its color.
var plain = map[int]struct {
	size int
	get  func(p []byte) (r, g, b, a uint8)
}{
	Alpha8: {1, func(p []byte) (r, g, b, a uint8) { return 255, 255, 255, p[0] }},
	ARGB4444: {2, func(p []byte) (r, g, b, a uint8) {
		v := binary.LittleEndian.Uint16(p)
		return four(v >> 8), four(v >> 4), four(v), four(v >> 12)
	}},
	RGBA4444: {2, func(p []byte) (r, g, b, a uint8) {
		v := binary.LittleEndian.Uint16(p)
		return four(v >> 12), four(v >> 8), four(v >> 4), four(v)
	}},
	RGB565: {2, func(p []byte) (r, g, b, a uint8) {
		r, g, b = rgb565(binary.LittleEndian.Uint16(p))
		return r, g, b, 255
	}},
	RGB24:  {3, func(p []byte) (r, g, b, a uint8) { return p[0], p[1], p[2], 255 }},
	RGBA32: {4, func(p []byte) (r, g, b, a uint8) { return p[0], p[1], p[2], p[3] }},
	ARGB32: {4, func(p []byte) (r, g, b, a uint8) { return p[1], p[2], p[3], p[0] }},
	BGRA32: {4, func(p []byte) (r, g, b, a uint8) { return p[2], p[1], p[0], p[3] }},
}

func four(v uint16) uint8 { return uint8(v&15) * 17 }

func rgb565(c uint16) (r, g, b uint8) {
	r5, g6, b5 := uint8(c>>11&31), uint8(c>>5&63), uint8(c&31)
	return r5<<3 | r5>>2, g6<<2 | g6>>4, b5<<3 | b5>>2
}

// flip turns m upside down.
func flip(m *image.NRGBA) {
	h := m.Rect.Dy()
	for y := range h / 2 {
		a := m.Pix[y*m.Stride : y*m.Stride+m.Stride]
		b := m.Pix[(h-1-y)*m.Stride : (h-1-y)*m.Stride+m.Stride]
		for i := range a {
			a[i], b[i] = b[i], a[i]
		}
	}
}

// decodeDXT decodes DXT1 or DXT5 blocks of a w by h image, its rows in
// the order the blocks have them.
func decodeDXT(blocks []byte, w, h int, dxt5 bool) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	bx := (w + 3) / 4
	bs := 8
	if dxt5 {
		bs = 16
	}
	var px [16][4]uint8
	for y := 0; y < h; y += 4 {
		for x := 0; x < w; x += 4 {
			blk := blocks[((y/4)*bx+x/4)*bs:]
			if dxt5 {
				colorBlock(blk[8:], &px, false)
				alphaBlock(blk, &px)
			} else {
				colorBlock(blk, &px, true)
			}
			for i, p := range px {
				if x+i&3 < w && y+i>>2 < h {
					copy(m.Pix[(y+i>>2)*m.Stride+4*(x+i&3):], p[:])
				}
			}
		}
	}
	return m
}

// colorBlock decodes a block's colors; DXT1's may have three colors and
// a clear one.
func colorBlock(b []byte, px *[16][4]uint8, dxt1 bool) {
	c0, c1 := binary.LittleEndian.Uint16(b), binary.LittleEndian.Uint16(b[2:])
	var pal [4][4]uint8
	r0, g0, b0 := rgb565(c0)
	r1, g1, b1 := rgb565(c1)
	pal[0] = [4]uint8{r0, g0, b0, 255}
	pal[1] = [4]uint8{r1, g1, b1, 255}
	mix := func(a, b uint8, wa, wb, d int) uint8 { return uint8((int(a)*wa + int(b)*wb) / d) }
	if c0 > c1 || !dxt1 {
		pal[2] = [4]uint8{mix(r0, r1, 2, 1, 3), mix(g0, g1, 2, 1, 3), mix(b0, b1, 2, 1, 3), 255}
		pal[3] = [4]uint8{mix(r0, r1, 1, 2, 3), mix(g0, g1, 1, 2, 3), mix(b0, b1, 1, 2, 3), 255}
	} else {
		pal[2] = [4]uint8{mix(r0, r1, 1, 1, 2), mix(g0, g1, 1, 1, 2), mix(b0, b1, 1, 1, 2), 255}
		pal[3] = [4]uint8{}
	}
	sel := binary.LittleEndian.Uint32(b[4:])
	for i := range px {
		px[i] = pal[sel>>(2*i)&3]
	}
}

// alphaBlock decodes a DXT5 block's alphas into px.
func alphaBlock(b []byte, px *[16][4]uint8) {
	a0, a1 := int(b[0]), int(b[1])
	var pal [8]uint8
	pal[0], pal[1] = uint8(a0), uint8(a1)
	if a0 > a1 {
		for i := 1; i <= 6; i++ {
			pal[i+1] = uint8(((7-i)*a0 + i*a1) / 7)
		}
	} else {
		for i := 1; i <= 4; i++ {
			pal[i+1] = uint8(((5-i)*a0 + i*a1) / 5)
		}
		pal[6], pal[7] = 0, 255
	}
	var sel uint64
	for i := 5; i >= 0; i-- {
		sel = sel<<8 | uint64(b[2+i])
	}
	for i := range px {
		px[i][3] = pal[sel>>(3*i)&7]
	}
}

// Cut is the part of upright image m that a rectangle of Unity's, x and
// y from its bottom left corner, covers, as far as it is in m: a
// sprite's picture cut from its texture.
func Cut(m *image.NRGBA, x, y, w, h float32) *image.NRGBA {
	H := m.Rect.Dy()
	x0 := int(math.Round(float64(x)))
	x1 := int(math.Round(float64(x + w)))
	top := H - int(math.Round(float64(y+h)))
	bottom := H - int(math.Round(float64(y)))
	r := image.Rect(x0, top, x1, bottom).Intersect(m.Rect)
	out := image.NewNRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	for row := range r.Dy() {
		copy(out.Pix[row*out.Stride:], m.Pix[(r.Min.Y+row)*m.Stride+4*r.Min.X:(r.Min.Y+row)*m.Stride+4*r.Max.X])
	}
	return out
}
