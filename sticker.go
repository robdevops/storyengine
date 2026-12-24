package main

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"slices"

	"github.com/robdevops/signalbot/addon"
)

// A story's still picture that is see-through around what it shows, such
// as an emblem, is posted as a sticker where the chat's network can send
// one (addon.Image.Sticker), and on dark grey elsewhere: signalbot
// decides. Only a line's own picture is: not a speaker's or a call's,
// nor a map.
//
// Signal's stickers come only from a pack published there, so a picture goes
// as one only if stickerpacks.json has the pack (addon.Image.Pack).

// minSeeThrough is how much of a picture, one part in so many, nothing
// shows in if it is a sticker: more than a photo's rounded corners.
const minSeeThrough = 10

// stickerPack is a pack of stickers published on Signal. Its pictures go by
// what they show (pictureHash), so another release's art is never taken
// for it.
type stickerPack struct {
	PackID   string         `json:"packId"`
	PackKey  string         `json:"packKey"`
	Stickers map[string]int `json:"stickers"` // each picture's hash: its number in the pack
}

// stickerPacks is stickerpacks.json: Packs, the packs every bot uses,
// and Same, the hashes of one picture that apps hold in different sizes,
// as an Android and an iPhone one do, so that a pack made from either
// serves both.
type stickerPacks struct {
	Packs []stickerPack `json:"packs"`
	Same  [][]string    `json:"same"`
}

//go:embed stickerpacks.json
var stickerPacksFile []byte

var knownPacks = readStickerPacks(stickerPacksFile)

func readStickerPacks(b []byte) (packs stickerPacks) {
	if err := json.Unmarshal(b, &packs); err != nil {
		panic("stickerpacks.json: " + err.Error()) // a test reads it
	}
	return packs
}

// sticker is the known pack's sticker that shows the picture hash, or nil.
func (k stickerPacks) sticker(hash string) *addon.StickerPack {
	same := []string{hash}
	for _, g := range k.Same {
		if slices.Contains(g, hash) {
			same = append(same, g...)
		}
	}
	for _, p := range k.Packs {
		for _, h := range same {
			if n, ok := p.Stickers[h]; ok {
				return &addon.StickerPack{ID: p.PackID, Key: p.PackKey, Number: n}
			}
		}
	}
	return nil
}

// seeThrough reports whether the picture b is a still PNG of which
// enough shows nothing at all to go as a sticker.
func seeThrough(b []byte) bool {
	cfg, err := png.DecodeConfig(bytes.NewReader(b))
	if err != nil || int64(cfg.Width)*int64(cfg.Height) > maxPixels || bytes.Contains(b[:min(len(b), 4096)], []byte("acTL")) {
		return false
	}
	m, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return false
	}
	if o, ok := m.(interface{ Opaque() bool }); ok && o.Opaque() {
		return false
	}
	r, empty := m.Bounds(), 0
	straight, _ := m.(*image.NRGBA)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			var a uint32
			if straight != nil {
				a = uint32(straight.NRGBAAt(x, y).A)
			} else {
				_, _, _, a = m.At(x, y).RGBA()
			}
			if a == 0 {
				empty++
			}
		}
	}
	return empty*minSeeThrough >= r.Dx()*r.Dy()
}

// pictureHash names what a PNG shows, in stickerpacks.json: the SHA-256, in
// hex, of its size as "WIDTHxHEIGHT\n" and its pixels in rows, 4 bytes a
// pixel (RGBA, not premultiplied; all zero where nothing shows). So two
// files that hold the same pixels have the same hash, however each was
// compressed.
func pictureHash(data []byte) (string, error) {
	m, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	b := m.Bounds()
	h := sha256.New()
	fmt.Fprintf(h, "%dx%d\n", b.Dx(), b.Dy())
	row := make([]byte, 0, 4*b.Dx())
	straight, _ := m.(*image.NRGBA)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		row = row[:0]
		for x := b.Min.X; x < b.Max.X; x++ {
			var c color.NRGBA
			if straight != nil {
				c = straight.NRGBAAt(x, y)
			} else {
				c = color.NRGBAModel.Convert(m.At(x, y)).(color.NRGBA)
			}
			if c.A == 0 {
				c = color.NRGBA{}
			}
			row = append(row, c.R, c.G, c.B, c.A)
		}
		h.Write(row)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
