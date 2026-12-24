package main

import (
	"bytes"
	"compress/flate"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/png"
	"io"
	"slices"
	"strings"
)

// Xcode rewrites the PNG pictures of an iPhone app into a kind of its
// own, marked by a first chunk "CgBI", that no browser or chat app
// reads: its picture data has no zlib header, its colours are in the
// order blue, green, red, and each is multiplied by how opaque its
// pixel is. plainPNG makes a plain PNG of one.

// maxPixels limits the size of a picture made plain.
const maxPixels = 1 << 25

var errPNG = errors.New("a picture that can't be read")

// pngStart starts a PNG file.
const pngStart = "\x89PNG\r\n\x1a\n"

// ipaOpener is open with each picture of an iPhone app's made plain, one
// of its asset catalog's among them.
func ipaOpener(open func(string, uint64) ([]byte, error)) func(string, uint64) ([]byte, error) {
	return func(name string, limit uint64) ([]byte, error) {
		if in, ok := strings.CutPrefix(name, ipaCatalogFile+zipSep); ok {
			return openCatalogPicture(open, strings.TrimSuffix(in, catalogPictureExt), limit)
		}
		b, err := open(name, limit)
		if err != nil || !strings.HasPrefix(name, ipaPictures) {
			return b, err
		}
		return plainPNG(b)
	}
}

// plainPNG is b as a plain PNG if it is Xcode's kind of one, else b.
func plainPNG(b []byte) ([]byte, error) {
	rest, ok := bytes.CutPrefix(b, []byte(pngStart))
	if !ok || len(rest) < 8 || string(rest[4:8]) != "CgBI" {
		return b, nil
	}
	var plain, data bytes.Buffer
	plain.WriteString(pngStart)
	chunk := func(kind string, d []byte) {
		binary.Write(&plain, binary.BigEndian, uint32(len(d)))
		body := append([]byte(kind), d...)
		plain.Write(body)
		binary.Write(&plain, binary.BigEndian, crc32.ChecksumIEEE(body))
	}
	for len(rest) >= 12 {
		n := uint64(binary.BigEndian.Uint32(rest))
		if n > uint64(len(rest)-12) {
			return nil, errPNG
		}
		kind, d := string(rest[4:8]), rest[8:8+n]
		rest = rest[12+n:]
		switch kind {
		case "IHDR":
			if n < 13 || uint64(binary.BigEndian.Uint32(d))*uint64(binary.BigEndian.Uint32(d[4:])) > maxPixels {
				return nil, errPNG
			}
			chunk(kind, d)
		case "PLTE", "tRNS":
			chunk(kind, d)
		case "IDAT":
			data.Write(d)
		}
	}
	var packed bytes.Buffer
	z := zlib.NewWriter(&packed)
	if _, err := io.Copy(z, io.LimitReader(flate.NewReader(&data), maxPixels*8+1<<20)); err != nil {
		return nil, errPNG
	}
	z.Close()
	chunk("IDAT", packed.Bytes())
	chunk("IEND", nil)
	m, err := png.Decode(&plain)
	if err != nil {
		return nil, errPNG
	}
	switch m := m.(type) {
	case *image.NRGBA:
		for p := range slices.Chunk(m.Pix, 4) {
			p[0], p[2] = p[2], p[0]
			if a := int(p[3]); a > 0 && a < 255 {
				for k := range 3 {
					p[k] = uint8(min(255, (int(p[k])*255+a/2)/a))
				}
			}
		}
	case *image.RGBA: // with no transparency
		for i := 0; i+4 <= len(m.Pix); i += 4 {
			m.Pix[i], m.Pix[i+2] = m.Pix[i+2], m.Pix[i]
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, m); err != nil {
		return nil, errPNG
	}
	return out.Bytes(), nil
}
