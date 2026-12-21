package main

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg" // a package's JPEG pictures
	_ "image/png"  // and its PNG ones
	"path"
	"strings"

	"github.com/robdevops/storyengine/internal/resample"
	"github.com/robdevops/storyengine/internal/xnb"
	"github.com/robdevops/storyengine/story"
)

// The kinds of error xnbOpener gives, as errKind logs them.
const (
	kindXNBLZX         = "xnb-lzx"         // an XNB file compressed with LZX
	kindXNBFormat      = "xnb-format"      // not a picture read, or a damaged one
	kindXNBSize        = "xnb-size"        // too large to read, or to fit in maxPicture
	kindPictureMissing = "picture-missing" // no such entry, or a name that names none
)

// compositeSep parts the layers of a composite picture's name, "A + B".
const compositeSep = " + "

// maxPictureEntry is the most bytes of a picture's entry xnbOpener reads:
// the largest XNB payload in LZ4 at its worst case, n + n/255 + 16
// bytes for n incompressible bytes, with room for the header.
const maxPictureEntry = xnb.MaxPayload + xnb.MaxPayload/255 + 1<<10

// pictureError is an error of xnbOpener's: a kind, and a message that
// names no picture, so the log carries no story text. It is a
// *story.Error of its kind to errKind.
type pictureError struct {
	kind, msg string
}

func (e *pictureError) Error() string { return e.msg }
func (e *pictureError) Unwrap() error { return &story.Error{Kind: e.kind} }

// xnbOpener is the Picture.Open of a package whose pictures are XNB
// textures, read through open (an entry, at most limit bytes). A name is
// one entry, or a composite "A + B" of two. One is decoded, cropped to
// its pixels with alpha above 0 and drawn on black; a composite's layers
// are decoded and drawn as one by xnb.Compose, its bottom layer scaled to
// cover the top one. PNG and JPEG entries are read as they are. Either
// way the picture is a JPEG of at most maxPicture bytes (fitPicture),
// which pictureType tells by its bytes. Its errors are pictureErrors.
func xnbOpener(open func(entry string, limit uint64) ([]byte, error)) func(name string) ([]byte, error) {
	return func(name string) ([]byte, error) {
		var m image.Image
		if a, b, ok := strings.Cut(name, compositeSep); ok {
			if a == "" || b == "" || strings.Contains(b, compositeSep) {
				return nil, &pictureError{kindPictureMissing, "a composite picture's name doesn't name two layers"}
			}
			var layers []*image.RGBA
			for _, entry := range []string{a, b} {
				l, err := readPictureEntry(open, entry)
				if err != nil {
					return nil, err
				}
				layers = append(layers, resample.RGBA(l))
			}
			m, _ = xnb.Compose(layers, 1.0)
		} else {
			l, err := readPictureEntry(open, name)
			if err != nil {
				return nil, err
			}
			if isXNB(name) {
				l = xnb.Crop(l)
			}
			m = l
		}
		out, err := fitPicture(onBlack(m), maxPicture)
		if err != nil {
			return nil, &pictureError{kindXNBSize, "a picture doesn't fit in the picture limit"}
		}
		return out, nil
	}
}

// isXNB is whether entry is, by its name, an XNB file rather than a PNG
// or a JPEG.
func isXNB(entry string) bool {
	switch strings.ToLower(path.Ext(entry)) {
	case ".png", ".jpg", ".jpeg":
		return false
	}
	return true
}

// readPictureEntry is the picture of the entry: an XNB texture, or a PNG
// or a JPEG.
func readPictureEntry(open func(string, uint64) ([]byte, error), entry string) (image.Image, error) {
	if entry == "" {
		return nil, &pictureError{kindPictureMissing, "a picture with no name"}
	}
	b, err := open(entry, maxPictureEntry)
	if err != nil {
		return nil, &pictureError{kindPictureMissing, "a picture isn't in the package, or can't be read from it"}
	}
	if !isXNB(entry) {
		return decodeImage(b)
	}
	m, err := xnb.Decode(b)
	switch {
	case err == nil:
		return m, nil
	case errors.Is(err, xnb.ErrLZX):
		return nil, &pictureError{kindXNBLZX, "an XNB picture compressed with LZX, which isn't read"}
	case errors.Is(err, xnb.ErrTooLarge):
		return nil, &pictureError{kindXNBSize, "an XNB picture too large to read"}
	case errors.Is(err, xnb.ErrSurface):
		return nil, &pictureError{kindXNBFormat, "an XNB picture in a surface format that isn't read"}
	case errors.Is(err, xnb.ErrNotTexture):
		return nil, &pictureError{kindXNBFormat, "an XNB file that holds no picture"}
	}
	return nil, &pictureError{kindXNBFormat, "a damaged XNB picture"}
}

// decodeImage is the PNG or JPEG picture b, if it is no larger than an
// XNB texture can be: no side over xnb.MaxSide, and no more pixels than
// a Color texture's xnb.MaxPayload holds.
func decodeImage(b []byte) (image.Image, error) {
	c, _, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil {
		return nil, &pictureError{kindXNBFormat, "a picture that isn't a PNG or a JPEG, or a damaged one"}
	}
	if c.Width < 1 || c.Height < 1 || c.Width > xnb.MaxSide || c.Height > xnb.MaxSide ||
		uint64(c.Width)*uint64(c.Height)*4 > xnb.MaxPayload {
		return nil, &pictureError{kindXNBSize, "a picture too large to read"}
	}
	m, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, &pictureError{kindXNBFormat, "a damaged picture"}
	}
	return m, nil
}

// onBlack is m drawn over opaque black, so it is a JPEG: m itself if it
// is opaque.
func onBlack(m image.Image) image.Image {
	if opaque(m) {
		return m
	}
	b := m.Bounds()
	out := image.NewRGBA(b)
	draw.Draw(out, b, image.NewUniform(color.RGBA{A: 255}), image.Point{}, draw.Src)
	draw.Draw(out, b, m, b.Min, draw.Over)
	return out
}
