package main

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"slices"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/story"
)

// A story's still picture that is see-through around what it shows, such
// as an emblem, is posted as a sticker where the chat's network can send
// one (addon.Image.Sticker), and on dark grey elsewhere: signalbot
// decides. Only a line's own picture is: not a speaker's or a call's,
// nor a map.
//
// Signal's stickers come only from a published pack. The one set of
// pictures an app's code chooses a line's from (story.Picture.Files) is
// offered as one: of a pack in stickerpacks.json if it has the picture,
// so that every bot uses the same one, else for the bot to use its own,
// or to publish if its owner lets it.

// minSeeThrough is how much of a picture, one part in so many, nothing
// shows in if it is a sticker: more than a photo's rounded corners.
const minSeeThrough = 10

// maxSetSize limits the bytes of a sticker set's pictures in a post, with
// the post's own: signalbot's limit too, and small enough, in base64, for
// one op.
const maxSetSize = 2 << 20

// stickerPack is a pack of stickers published on Signal, as signalbot
// logs it once it has published one. Its pictures go by what they show
// (addon.PictureHash), so another release's art is never taken for it.
type stickerPack struct {
	Set      string         `json:"set"` // the set it was published for
	PackID   string         `json:"packId"`
	PackKey  string         `json:"packKey"`
	Stickers map[string]int `json:"stickers"` // each picture's hash: its number in the pack
}

// stickerPacks is stickerpacks.json: Packs, the packs every bot uses,
// never published twice, and Same, the hashes of one
// picture that apps hold in different sizes, as an Android and an iPhone
// one do, so that a pack made from either serves both.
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

// stickerSet is the set of stickers a story's code chooses its lines'
// pictures from, read once.
type stickerSet struct {
	of       *story.Picture
	id       string            // "" if it isn't one
	hashes   map[string]string // file: what it shows
	pictures []string          // in base64
	size     int               // in bytes
	known    bool              // a picture of it is in a known pack
}

// stickerSetLocked is the set of stickers that the picture file of story
// id's package is one of, for a post; nil if none. Its Pictures
// are filled in when signalbot has uploads on and stickerpacks.json lists
// none of the hashes. s.mu is held.
func (s *server) stickerSetLocked(id, file string) *addon.StickerSet {
	st := s.stories[id]
	if st == nil || st.Picture == nil || !slices.Contains(st.Picture.Files, file) {
		return nil
	}
	set := s.stickerSets[id]
	if set == nil || set.of != st.Picture {
		set = readStickerSet(st.Picture)
		if s.stickerSets == nil {
			s.stickerSets = map[string]*stickerSet{}
		}
		s.stickerSets[id] = set
	}
	hash := set.hashes[file]
	if set.id == "" || hash == "" {
		return nil
	}
	out := &addon.StickerSet{ID: set.id, Picture: hash, Pack: knownPacks.sticker(hash)}
	if !set.known && s.srv != nil && s.srv.StickerUpload() {
		out.Pictures = set.pictures
	}
	return out
}

// readStickerSet is the set of p's Files; its id is "" unless each can be
// read and is a sticker, and all fit in a post.
func readStickerSet(p *story.Picture) *stickerSet {
	set, none := &stickerSet{of: p, hashes: map[string]string{}}, &stickerSet{of: p}
	var hashes []string
	largest := 0
	for _, f := range p.Files {
		b, err := p.Open(f)
		if err != nil || !seeThrough(b) {
			return none
		}
		hash, err := addon.PictureHash(b)
		if err != nil {
			return none
		}
		set.hashes[f] = hash
		set.known = set.known || knownPacks.sticker(hash) != nil
		if slices.Contains(hashes, hash) {
			continue // two files of one picture
		}
		hashes = append(hashes, hash)
		set.pictures = append(set.pictures, base64.StdEncoding.EncodeToString(b))
		set.size, largest = set.size+len(b), max(largest, len(b))
	}
	if len(hashes) == 0 {
		return none
	}
	if set.size+largest > maxSetSize {
		set.pictures = nil
	}
	set.id = addon.StickerSetID(hashes)
	return set
}
