package story

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"image"
	"image/color"
	"image/png"
	"testing"
)

// TestPictureMarks checks a speaker whose picture has no initials is
// marked by the built-in table, and by their id when the picture isn't
// in it.
func TestPictureMarks(t *testing.T) {
	const known, other = "a picture in the table", "a picture not in it"
	sum := sha256.Sum256([]byte(known))
	pictureMarks[hex.EncodeToString(sum[:])] = "🐦"
	defer delete(pictureMarks, hex.EncodeToString(sum[:]))
	files := map[string]string{"res/bird.png": known, "res/plain.png": other, "res/ab.png": known, "res/alice.png": known}
	open := func(name string) ([]byte, error) {
		if b, ok := files[name]; ok {
			return []byte(b), nil
		}
		return nil, errors.New("no such file")
	}
	c := &conv{
		speakers: []string{"alice", "bird", "plain", "ab", "lost"},
		faces: &Faces{Default: "alice", Open: open, Pictures: map[string]string{
			"alice": "res/alice.png", "bird": "res/bird.png", "plain": "res/plain.png",
			"ab": "res/ab.png", "lost": "res/lost.png",
		}},
	}
	want := map[string]string{
		"alice": "**Alice:**", // the default speaker: their own name, not a mark
		"bird":  "🐦",
		"plain": "**Plain:**",
		"ab":    "**AB:**", // initials first
		"lost":  "**Lost:**",
	}
	v := c.voices()
	for id, w := range want {
		if got := v.Speakers[id].Mark; got != w {
			t.Errorf("%s: mark %q, want %q", id, got, w)
		}
	}
	if got := v.Speakers["bird"].Caption; got != "🐦" {
		t.Errorf("bird: caption %q", got)
	}
}

// TestPixelMarks: a picture's mark by its pixels is the same however its
// PNG is packed, and the speaker marked as the app's service is it, if
// the app names none and there is one such.
func TestPixelMarks(t *testing.T) {
	m := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	m.SetNRGBA(1, 1, color.NRGBA{200, 10, 20, 128})
	files := map[string][]byte{}
	for name, level := range map[string]png.CompressionLevel{"robot.png": png.BestCompression, "robot2.png": png.NoCompression} {
		var b bytes.Buffer
		(&png.Encoder{CompressionLevel: level}).Encode(&b, m)
		files[name] = b.Bytes()
	}
	files["bob.png"] = []byte("no picture")
	sum := pixelSum(files["robot.png"])
	if sum == "" || sum != pixelSum(files["robot2.png"]) || pixelSum(files["bob.png"]) != "" {
		t.Fatalf("sums %q, %q", sum, pixelSum(files["robot2.png"]))
	}
	pictureMarks[sum] = serviceMark
	defer delete(pictureMarks, sum)
	open := func(name string) ([]byte, error) { return files[name], nil }
	for _, c := range []struct {
		speakers      []string
		service, want string
	}{{[]string{"alice", "bobby", "Robot"}, "", "robot"}, {[]string{"robot", "Robot"}, "", ""}, {[]string{"bobby", "robot"}, "bobby", "bobby"}, {[]string{"bobby"}, "", ""}} {
		v := (&conv{speakers: c.speakers, faces: &Faces{Default: "alice", Service: c.service, Open: open, Pictures: map[string]string{
			"alice": "ab.png", "bobby": "bob2.png", "robot": "robot2.png", "Robot": "robot.png"}}}).voices()
		if v.Service != c.want {
			t.Errorf("%q: service %q, want %q", c.speakers, v.Service, c.want)
		}
	}
}
