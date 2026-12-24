package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/story"
)

// emblem is a made-up picture of side pixels square: a spot on nothing,
// each n's its own.
func emblem(t *testing.T, side, n int) []byte {
	t.Helper()
	m := image.NewNRGBA(image.Rect(0, 0, side, side))
	for y := side / 4; y < side*3/4; y++ {
		for x := side / 4; x < side*3/4; x++ {
			m.SetNRGBA(x, y, color.NRGBA{uint8(40 * n), 200, 90, 255})
		}
	}
	return encoded(t, m)
}

func encoded(t *testing.T, m image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, m); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// withPacks has the engine know k's packs in t.
func withPacks(t *testing.T, k stickerPacks) {
	was := knownPacks
	knownPacks = k
	t.Cleanup(func() { knownPacks = was })
}

// TestSeeThrough: only a still PNG that shows nothing in a good part of
// itself is a sticker.
func TestSeeThrough(t *testing.T) {
	full, edge, veil := image.NewNRGBA(image.Rect(0, 0, 40, 40)), image.NewNRGBA(image.Rect(0, 0, 40, 40)), image.NewNRGBA(image.Rect(0, 0, 40, 40))
	for i := range 1600 {
		full.SetNRGBA(i%40, i/40, color.NRGBA{9, 9, 9, 255})
		veil.SetNRGBA(i%40, i/40, color.NRGBA{9, 9, 9, 128})
		if i >= 40 {
			edge.SetNRGBA(i%40, i/40, color.NRGBA{9, 9, 9, 255})
		}
	}
	paletted := image.NewPaletted(image.Rect(0, 0, 8, 8), color.Palette{color.NRGBA{}, color.NRGBA{9, 9, 9, 255}})
	spot := emblem(t, 40, 1)
	moving := slices.Concat(spot[:33], []byte("\x00\x00\x00\x08acTL12345678crc."), spot[33:])
	for _, tc := range []struct {
		name string
		b    []byte
		want bool
	}{
		{"an emblem", spot, true}, {"with a palette", encoded(t, paletted), true}, {"a full picture", encoded(t, full), false},
		{"a thin edge", encoded(t, edge), false}, {"a veil", encoded(t, veil), false}, {"a moving one", moving, false},
		{"a JPEG", []byte(jpegStart + "x"), false}, {"nothing", nil, false},
	} {
		if got := seeThrough(tc.b); got != tc.want {
			t.Errorf("%s: %v", tc.name, got)
		}
	}
}

// TestStickerPacksFile: stickerpacks.json is well made: each hash, ID and
// key in full, and no picture in two packs or two groups.
func TestStickerPacksFile(t *testing.T) {
	hash, id := regexp.MustCompile(`^[0-9a-f]{64}$`), regexp.MustCompile(`^[0-9a-f]{32}$`)
	k := readStickerPacks(stickerPacksFile)
	seen := map[string]bool{}
	for _, p := range k.Packs {
		if !hash.MatchString(p.Set) || !id.MatchString(p.PackID) || !hash.MatchString(p.PackKey) || len(p.Stickers) == 0 {
			t.Errorf("a pack %+v", p)
		}
		for h, n := range p.Stickers {
			if !hash.MatchString(h) || n < 0 || seen[h] {
				t.Errorf("sticker %s: %d", h, n)
			}
			seen[h] = true
		}
	}
	seen = map[string]bool{}
	for _, g := range k.Same {
		for _, h := range g {
			if !hash.MatchString(h) || seen[h] || len(g) < 2 {
				t.Errorf("the same picture %q", g)
			}
			seen[h] = true
		}
	}
}

// TestStickerPost: a see-through picture of a line's own is posted as a
// sticker, and one the app's code chooses with the set it is of. Set
// Pictures are filled in with uploads on, unless stickerpacks.json lists
// one, in whichever size. A
// picture that isn't see-through is posted as before, and a set with one
// is none.
func TestStickerPost(t *testing.T) {
	files := map[string][]byte{"a.png": emblem(t, 40, 1), "b.png": emblem(t, 40, 2), "c.png": emblem(t, 40, 3), "d.png": emblem(t, 40, 4)}
	var hashes, all []string
	for _, f := range []string{"a.png", "b.png", "c.png"} {
		h, err := addon.PictureHash(files[f])
		if err != nil {
			t.Fatal(err)
		}
		hashes, all = append(hashes, h), append(all, base64.StdEncoding.EncodeToString(files[f]))
	}
	set := []string{"a.png", "b.png", "c.png"}
	other := strings.Repeat("0f", 32) // the picture in another size
	packs := func(sticker string) stickerPacks {
		return stickerPacks{Packs: []stickerPack{{Set: strings.Repeat("0a", 32), PackID: strings.Repeat("0b", 16), PackKey: strings.Repeat("0c", 32), Stickers: map[string]int{sticker: 7}}}}
	}
	twoSizes := packs(other)
	twoSizes.Same = [][]string{{other, hashes[1]}}
	photo := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	for i := range 16 {
		photo.SetNRGBA(i%4, i/4, color.NRGBA{1, 2, 3, 255})
	}
	files["photo.png"] = encoded(t, photo)

	for _, tc := range []struct {
		name     string
		upload   bool
		shown    string
		files    []string
		packs    stickerPacks
		sticker  bool
		set      bool
		pictures int
		pack     bool
	}{
		{"uploads on", true, "b.png", set, stickerPacks{}, true, true, 3, false},
		{"uploads off", false, "b.png", set, stickerPacks{}, true, true, 0, false},
		{"known pack, uploads on", true, "b.png", set, packs(hashes[1]), true, true, 0, true},
		{"known pack, uploads off", false, "b.png", set, packs(hashes[1]), true, true, 0, true},
		{"known pack, other size", true, "b.png", set, twoSizes, true, true, 0, true},
		{"known pack, other picture", true, "b.png", set, packs(hashes[0]), true, true, 0, false},
		{"outside Files", true, "d.png", set, stickerPacks{}, true, false, 0, false},
		{"no Files", true, "b.png", nil, stickerPacks{}, true, false, 0, false},
		{"set with photo", true, "b.png", append(set[:3:3], "photo.png"), stickerPacks{}, true, false, 0, false},
		{"a photo", true, "photo.png", set, stickerPacks{}, false, false, 0, false},
	} {
		withPacks(t, tc.packs)
		r := newRig(t, nil)
		r.caps.StickerUpload = tc.upload
		writeStory(t, filepath.Join(r.dir, "stories"), "pic", ":: Start\nHello.\nshowpic Alice waves.\nBye.\n")
		r.restart(nil)
		r.s.mu.Lock()
		r.s.stories["pic"].Picture = &story.Picture{Marker: "showpic", Files: tc.files,
			Choose: func(story.Vars) (string, error) { return tc.shown, nil },
			Open:   func(name string) ([]byte, error) { return files[name], nil }}
		r.s.mu.Unlock()
		r.story("pic", aliceDM, alice, false)
		r.clock.advance(time.Minute)
		var img *addon.Image
		for _, o := range r.ops() {
			if o.Text == "Alice waves." && len(o.Images) == 1 {
				img = &o.Images[0]
			}
		}
		if img == nil || img.Data != base64.StdEncoding.EncodeToString(files[tc.shown]) || img.Sticker != tc.sticker || (img.Set != nil) != tc.set {
			t.Errorf("%s: posted %+v", tc.name, img)
			continue
		}
		if s := img.Set; s != nil && (s.ID != addon.StickerSetID(hashes) || s.Picture != hashes[1] || len(s.Pictures) != tc.pictures || tc.pictures > 0 && !slices.Equal(s.Pictures, all) || (s.Pack != nil) != tc.pack || s.Pack != nil && s.Pack.Number != 7) {
			t.Errorf("%s: of the set %+v, pack %+v", tc.name, s, s.Pack)
		}
	}
}
