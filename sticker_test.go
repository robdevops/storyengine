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
		if !id.MatchString(p.PackID) || !hash.MatchString(p.PackKey) || len(p.Stickers) == 0 {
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
// sticker, with the pack stickerpacks.json has it in, in whichever size, if
// it has. A picture that isn't see-through is posted as before.
func TestStickerPost(t *testing.T) {
	photo := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	for i := range 16 {
		photo.SetNRGBA(i%4, i/4, color.NRGBA{1, 2, 3, 255})
	}
	files := map[string][]byte{"a.png": emblem(t, 40, 1), "b.png": emblem(t, 40, 2), "photo.png": encoded(t, photo)}
	hash := func(file string) string {
		h, err := pictureHash(files[file])
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	packs := func(hash string) stickerPacks {
		return stickerPacks{Packs: []stickerPack{{PackID: strings.Repeat("0b", 16), PackKey: strings.Repeat("0c", 32), Stickers: map[string]int{hash: 7}}}}
	}
	other := strings.Repeat("0f", 32) // the picture in another size
	twoSizes := packs(other)
	twoSizes.Same = [][]string{{other, hash("b.png")}}

	for _, tc := range []struct {
		name, shown   string
		packs         stickerPacks
		sticker, pack bool
	}{
		{"in a pack", "b.png", packs(hash("b.png")), true, true},
		{"in a pack in another size", "b.png", twoSizes, true, true},
		{"in no pack", "b.png", packs(hash("a.png")), true, false},
		{"a photo", "photo.png", packs(hash("photo.png")), false, false},
	} {
		withPacks(t, tc.packs)
		r := newRig(t, nil)
		writeStory(t, filepath.Join(r.dir, "stories"), "pic", ":: Start\nHello.\nshowpic Alice waves.\nBye.\n")
		r.restart(nil)
		r.s.mu.Lock()
		r.s.stories["pic"].Picture = &story.Picture{Marker: "showpic", Files: []string{"a.png", "b.png"},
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
		if img == nil || img.Data != base64.StdEncoding.EncodeToString(files[tc.shown]) || img.Sticker != tc.sticker || (img.Pack != nil) != tc.pack || tc.pack && img.Pack.Number != 7 {
			t.Errorf("%s: posted %+v", tc.name, img)
		}
	}
}

// TestPictureHash: the hash is of what a picture shows, not of how its file
// holds it.
func TestPictureHash(t *testing.T) {
	straight, deep := image.NewNRGBA(image.Rect(0, 0, 3, 2)), image.NewNRGBA64(image.Rect(0, 0, 3, 2))
	straight.SetNRGBA(1, 1, color.NRGBA{10, 20, 30, 128})
	deep.SetNRGBA64(1, 1, color.NRGBA64{10 * 0x101, 20 * 0x101, 30 * 0x101, 128 * 0x101})
	straight.SetNRGBA(2, 0, color.NRGBA{9, 9, 9, 0}) // a colour nobody sees
	hash := func(m image.Image, level png.CompressionLevel) string {
		var b bytes.Buffer
		if err := (&png.Encoder{CompressionLevel: level}).Encode(&b, m); err != nil {
			t.Fatal(err)
		}
		h, err := pictureHash(b.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	a, b, c := hash(straight, png.BestCompression), hash(straight, png.NoCompression), hash(deep, png.DefaultCompression)
	const want = "5141e777c320fae83364c9b514a6da8b87e2a1ceae97ca71954a4a8efedc6fd6"
	if a != want || b != want || c != want {
		t.Errorf("hashes %s, %s and %s", a, b, c)
	}
	other := hash(image.NewNRGBA(image.Rect(0, 0, 2, 3)), png.DefaultCompression)
	if other == a {
		t.Error("another picture has the same hash")
	}
	if _, err := pictureHash([]byte("not a picture")); err == nil {
		t.Error("something else has a hash")
	}
}
