package inkchat

import (
	"fmt"
	"testing"
	"time"
)

// TestDirectives: a head is a directive once enough texts use it with
// arguments of one shape; of a text, its speaker and a whole directive
// are code, the rest words to translate.
func TestDirectives(t *testing.T) {
	texts := []string{"Alice = Hello, Bob", "OK Bob", "RARE 10m"}
	for i := range minUses {
		texts = append(texts, fmt.Sprintf("PAUSE %dm", i+1), "Alice = SHOW beach", fmt.Sprintf("NEVER say so, Bob, %d of you", i))
	}
	d := DirectivesIn(texts)
	for _, c := range []struct {
		text, code string
		words      bool
	}{
		{"Alice = Hello, Bob", "Alice =", true},
		{" Hello, Bob ", "", true},
		{"PAUSE 10m", " PAUSE 10m", false},
		{"Alice = SHOW  beach", "Alice = SHOW beach", false},
		{"RARE 10m", "", true},
		{"NEVER say so, Bob, 3 of you", "", true},
		{"Alice =", "Alice =", false},
	} {
		if code, words := d.Code(c.text); code != c.code || words != c.words {
			t.Errorf("%q: %q, %v", c.text, code, words)
		}
	}
}

// TestDateLineRegion: a language of a region's date is as the language's.
func TestDateLineRegion(t *testing.T) {
	months := make([]string, 12)
	months[4] = "mayo"
	at := time.Date(2001, 5, 3, 9, 5, 0, 0, time.UTC)
	for _, lang := range []string{"es", "es-419"} {
		if got := (&Host{d: hostData{Lang: lang, Months: months}}).dateLine(at, true); got != "[3 de mayo de 2001, 09:05]" {
			t.Errorf("%s: %q", lang, got)
		}
	}
}

// TestAssetsLang: a translation's clips are those of the language it is
// played with, not one missing in its own.
func TestAssetsLang(t *testing.T) {
	v := VoiceIndex{}
	v.Add("voice/de/hi.mp3")
	v.Add("voice/en/hi.mp3")
	h := &Host{d: hostData{Lang: "fr", Assets: "de", Voices: v}}
	if e, other, ok := h.resolveVoice("hi"); !ok || other || e.Path != "voice/de/hi.mp3" {
		t.Errorf("%+v %v %v", e, other, ok)
	}
}
