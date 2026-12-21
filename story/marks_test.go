package story

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"
)

// TestPictureMarks checks a speaker whose picture has no initials is
// marked by the built-in table, unless the add-on names them, and by
// their id when the picture isn't in it.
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
		speakers: []string{"alice", "bird", "plain", "ab", "named", "lost"},
		display:  map[string]string{"named": "Bob"},
		faces: &Faces{Default: "alice", Open: open, Pictures: map[string]string{
			"alice": "res/alice.png", "bird": "res/bird.png", "plain": "res/plain.png",
			"ab": "res/ab.png", "named": "res/bird.png", "lost": "res/lost.png",
		}},
	}
	want := map[string]string{
		"alice": "**Alice:**", // the default speaker: their own name, not a mark
		"bird":  "🐦",
		"plain": "**Plain:**",
		"ab":    "**AB:**",  // initials first
		"named": "**Bob:**", // the add-on's name first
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
