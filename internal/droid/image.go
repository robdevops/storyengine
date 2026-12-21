package droid

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
)

// picture is a picture decoded, as premultiplied RGBA, with the density
// its file is for and, for a 9-patch, its stretch areas.
type picture struct {
	img     *image.RGBA
	density int
	np      *ninePatch
}

// ninePatch is a compiled 9-patch's stretch areas, in its pixels: pairs
// of start and end, across and down.
type ninePatch struct {
	xs, ys []int
}

// decode decodes a PNG or JPEG picture; nil if it can't be (a WebP, for
// one).
func decode(b []byte, density int) *picture {
	im, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil
	}
	r := im.Bounds()
	if r.Dx() <= 0 || r.Dy() <= 0 || r.Dx() > maxSide || r.Dy() > maxSide {
		return nil
	}
	rgba, ok := im.(*image.RGBA)
	if !ok || r.Min != (image.Point{}) {
		rgba = image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
		draw.Draw(rgba, rgba.Bounds(), im, r.Min, draw.Src)
	}
	return &picture{img: rgba, density: density, np: npTc(b)}
}

// maxSide is the most pixels a picture read may be on a side.
const maxSide = 8192

// npTc is a compiled 9-patch's stretch areas, from its PNG's npTc chunk;
// nil if it has none.
func npTc(b []byte) *ninePatch {
	if len(b) < 8 || !bytes.Equal(b[:8], []byte("\x89PNG\r\n\x1a\n")) {
		return nil
	}
	for o := 8; o+8 <= len(b); {
		n := int(binary.BigEndian.Uint32(b[o:]))
		if n < 0 || o+12+n > len(b) {
			return nil
		}
		if string(b[o+4:o+8]) == "npTc" {
			c := b[o+8 : o+8+n]
			if len(c) < 32 {
				return nil
			}
			nx, ny := int(c[1]), int(c[2])
			if 32+4*(nx+ny) > len(c) {
				return nil
			}
			p := &ninePatch{}
			for i := range nx {
				p.xs = append(p.xs, int(int32(binary.BigEndian.Uint32(c[32+4*i:]))))
			}
			for i := range ny {
				p.ys = append(p.ys, int(int32(binary.BigEndian.Uint32(c[32+4*nx+4*i:]))))
			}
			return p
		}
		if string(b[o+4:o+8]) == "IDAT" {
			return nil
		}
		o += 12 + n
	}
	return nil
}

// encodePNG is img as a PNG, compressed as small as it can be.
func encodePNG(img image.Image) []byte {
	var b bytes.Buffer
	e := png.Encoder{CompressionLevel: png.BestCompression}
	if err := e.Encode(&b, img); err != nil {
		return nil
	}
	return b.Bytes()
}

// Fit is the picture draw draws, width pixels across, as a PNG, or, if
// that is over limit bytes, a JPEG; if that is over too, drawn again at
// 0.85 times the width, and again, down to minWidth: the file and its
// MIME type. False if it is over limit even then.
func Fit(draw func(width int) *image.RGBA, width, minWidth, limit int) ([]byte, string, bool) {
	for w := width; ; w = int(float64(w) * 0.85) {
		w = max(w, minWidth)
		img := draw(w)
		if b := encodePNG(img); b != nil && len(b) <= limit {
			return b, "image/png", true
		}
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err == nil && buf.Len() <= limit {
			return buf.Bytes(), "image/jpeg", true
		}
		if w == minWidth {
			return nil, "", false
		}
	}
}
