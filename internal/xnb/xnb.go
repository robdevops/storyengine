// Package xnb reads the pictures of XNB files, the content files of
// XNA and MonoGame: a Texture2D, uncompressed or compressed with LZ4,
// in the Color, Bgra4444 or RgbaPvrtc4Bpp surface format.
package xnb

import (
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"strings"

	"github.com/robdevops/storyengine/internal/crunch"
	"github.com/robdevops/storyengine/internal/lz4"
)

var (
	// ErrFormat is a file that is not an XNB file, or a damaged one.
	ErrFormat = errors.New("not an XNB file, or a damaged one")
	// ErrLZX is a file compressed with LZX, which isn't read.
	ErrLZX = errors.New("unsupported XNB compression")
	// ErrNotTexture is an XNB file that holds something other than a
	// Texture2D.
	ErrNotTexture = errors.New("XNB file that holds no texture")
	// ErrSurface is a texture in a surface format that isn't read.
	ErrSurface = errors.New("unsupported XNB surface format")
	// ErrTooLarge is a texture or payload beyond the limits.
	ErrTooLarge = errors.New("XNB texture too large")
)

const (
	// MaxSide is the widest and tallest texture read.
	MaxSide = 8192
	// MaxPayload is the largest payload read, once decompressed, and the
	// most a compressed texture's pixels can take.
	MaxPayload = 64 << 20

	flagHiDef = 0x01
	flagLZ4   = 0x40
	flagLZX   = 0x80

	formatColor    = 0
	formatBgra4444 = 3
	formatPVRTC4   = 53 // RgbaPvrtc4Bpp, an iPhone app's

	// headPrefix is how much of a compressed payload Header decodes
	// first; it holds the reader table and the dimensions unless the
	// reader names are unusually long.
	headPrefix = 4096
)

// errShort is a payload that ends before what is read from it.
var errShort = fmt.Errorf("%w: cut short", ErrFormat)

// Decode decodes the texture of an XNB file, its first mip level, as
// premultiplied RGBA, as XNB textures are stored.
func Decode(b []byte) (*image.RGBA, error) {
	p, err := payload(b, -1)
	if err != nil {
		return nil, err
	}
	t, err := parse(p, true)
	if err != nil {
		return nil, err
	}
	img := image.NewRGBA(image.Rect(0, 0, t.w, t.h))
	switch t.format {
	case formatColor:
		copy(img.Pix, t.data)
	case formatBgra4444:
		for i := range t.w * t.h {
			v := binary.LittleEndian.Uint16(t.data[2*i:])
			px := img.Pix[4*i : 4*i+4 : 4*i+4]
			px[0] = uint8(v>>8&15) * 17
			px[1] = uint8(v>>4&15) * 17
			px[2] = uint8(v&15) * 17
			px[3] = uint8(v>>12) * 17
		}
	case formatPVRTC4:
		m := crunch.PVRTC(t.data, t.w, t.h)
		if m == nil {
			return nil, fmt.Errorf("%w: %dx%d in PVRTC", ErrFormat, t.w, t.h)
		}
		for i := 0; i < len(m.Pix); i += 4 {
			a := m.Pix[i+3] // (the blocks are of premultiplied colors, which lose a little: none is kept above its alpha)
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = min(m.Pix[i], a), min(m.Pix[i+1], a), min(m.Pix[i+2], a), a
		}
	}
	return img, nil
}

// Header reads only the dimensions of an XNB file's texture, decoding
// no more of a compressed payload than it needs to.
func Header(b []byte) (w, h int, err error) {
	p, err := payload(b, headPrefix)
	if err != nil {
		return 0, 0, err
	}
	t, err := parse(p, false)
	if errors.Is(err, errShort) && len(p) == headPrefix {
		if p, err = payload(b, -1); err != nil {
			return 0, 0, err
		}
		t, err = parse(p, false)
	}
	if err != nil {
		return 0, 0, err
	}
	return t.w, t.h, nil
}

// payload is the payload of the XNB file b, decompressed; with prefix at
// or above 0, at most its first prefix bytes.
func payload(b []byte, prefix int) ([]byte, error) {
	if len(b) < 10 || string(b[:3]) != "XNB" {
		return nil, ErrFormat
	}
	if v := b[4]; v != 4 && v != 5 {
		return nil, fmt.Errorf("%w: version %d", ErrFormat, v)
	}
	flags := b[5]
	if flags&^(flagHiDef|flagLZ4|flagLZX) != 0 || flags&(flagLZ4|flagLZX) == flagLZ4|flagLZX {
		return nil, fmt.Errorf("%w: flags %#x", ErrFormat, flags)
	}
	if flags&flagLZX != 0 {
		return nil, ErrLZX
	}
	size := binary.LittleEndian.Uint32(b[6:])
	if size < 10 || uint64(size) > uint64(len(b)) {
		return nil, errShort
	}
	b = b[:size]
	if flags&flagLZ4 == 0 {
		if len(b)-10 > MaxPayload {
			return nil, ErrTooLarge
		}
		return b[10:], nil
	}
	if len(b) < 14 {
		return nil, errShort
	}
	usize := binary.LittleEndian.Uint32(b[10:])
	if usize > MaxPayload {
		return nil, ErrTooLarge
	}
	var p []byte
	var err error
	if prefix >= 0 && prefix < int(usize) {
		p, err = lz4.DecodePrefix(b[14:], prefix)
	} else {
		p, err = lz4.DecodeBlock(b[14:], int(usize))
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrFormat, err)
	}
	return p, nil
}

// texture is a Texture2D's first mip level.
type texture struct {
	format, w, h int
	data         []byte // nil unless asked for
}

// parse reads the reader table and the Texture2D of payload p; with
// data, its first level's data too.
func parse(p []byte, data bool) (texture, error) {
	r := reader{b: p}
	n := r.uvarint()
	if r.err == nil && n < 1 {
		return texture{}, fmt.Errorf("%w: %d readers", ErrFormat, n)
	}
	// a reader entry is 5 bytes or more, and in Header p is a prefix
	if r.err == nil && n > len(p)/5 {
		return texture{}, errShort
	}
	for i := range n {
		name := r.string()
		r.i32() // the reader's version
		if r.err != nil {
			return texture{}, r.err
		}
		if i == 0 && !strings.Contains(name, "Texture2DReader") {
			return texture{}, ErrNotTexture
		}
	}
	r.uvarint() // shared resources, which a texture doesn't use
	if typ := r.uvarint(); r.err == nil && typ != 1 {
		return texture{}, ErrNotTexture
	}
	t := texture{format: r.i32(), w: r.i32(), h: r.i32()}
	levels := r.i32()
	if r.err != nil {
		return texture{}, r.err
	}
	var bits int
	switch t.format {
	case formatColor:
		bits = 32
	case formatBgra4444:
		bits = 16
	case formatPVRTC4:
		bits = 4
	default:
		return texture{}, fmt.Errorf("%w %d", ErrSurface, t.format)
	}
	if t.w < 1 || t.h < 1 {
		return texture{}, fmt.Errorf("%w: %dx%d", ErrFormat, t.w, t.h)
	}
	if t.w > MaxSide || t.h > MaxSide || bits == 4 && t.w*t.h*4 > MaxPayload {
		return texture{}, fmt.Errorf("%w: %dx%d", ErrTooLarge, t.w, t.h)
	}
	if levels < 1 {
		return texture{}, fmt.Errorf("%w: no mip levels", ErrFormat)
	}
	if !data {
		return t, nil
	}
	size := int(r.u32())
	if r.err == nil && size != t.w*t.h*bits/8 {
		return texture{}, fmt.Errorf("%w: %d bytes for %dx%d", ErrFormat, size, t.w, t.h)
	}
	t.data = r.bytes(size)
	return t, r.err
}

// reader reads a payload's values in order; once one runs past the end,
// err is set and the rest read as zero.
type reader struct {
	b   []byte
	err error
}

func (r *reader) bytes(n int) []byte {
	if r.err != nil {
		return nil
	}
	if n < 0 || n > len(r.b) {
		r.err = errShort
		return nil
	}
	v := r.b[:n]
	r.b = r.b[n:]
	return v
}

func (r *reader) u32() uint32 {
	if v := r.bytes(4); v != nil {
		return binary.LittleEndian.Uint32(v)
	}
	return 0
}

func (r *reader) i32() int { return int(int32(r.u32())) }

// uvarint reads a 7-bit encoded int: 7 bits a byte, low bits first,
// the high bit set on every byte but the last.
func (r *reader) uvarint() int {
	n := 0
	for shift := 0; shift < 35; shift += 7 {
		v := r.bytes(1)
		if v == nil {
			return 0
		}
		n |= int(v[0]&0x7f) << shift
		if v[0] < 0x80 {
			if n > 1<<31-1 {
				break
			}
			return n
		}
	}
	if r.err == nil {
		r.err = fmt.Errorf("%w: bad 7-bit int", ErrFormat)
	}
	return 0
}

// string reads a 7-bit length and that many bytes.
func (r *reader) string() string { return string(r.bytes(r.uvarint())) }
