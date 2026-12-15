package arsc_test

import (
	"testing"

	"github.com/robdevops/storyengine/internal/arsc"
	"github.com/robdevops/storyengine/internal/arsc/arsctest"
)

// TestFile: a resource id is the file of its phone's configuration: one
// with no qualifier but density, the densest up to xxhdpi; one in a
// language only is a last resort; an id with no file, or of a value that
// isn't one, is none.
func TestFile(t *testing.T) {
	b := arsctest.Table(
		arsctest.Entry{ID: 0x7f020000, Type: "drawable", Path: "res/drawable-fr/alice.png", Lang: "fr"},
		arsctest.Entry{ID: 0x7f020000, Type: "drawable", Path: "res/drawable-mdpi/alice.png", Density: 160},
		arsctest.Entry{ID: 0x7f020000, Type: "drawable", Path: "res/drawable-xxhdpi/alice.png", Density: 480},
		arsctest.Entry{ID: 0x7f020000, Type: "drawable", Path: "res/drawable-xxxhdpi/alice.png", Density: 640},
		arsctest.Entry{ID: 0x7f020002, Type: "drawable", Path: "res/drawable-de/bob.png", Lang: "de"},
		arsctest.Entry{ID: 0x7f030001, Type: "raw", Path: "res/raw/tune.ogg"},
	)
	tb, err := arsc.Read(b)
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[uint32]string{0x7f020000: "res/drawable-xxhdpi/alice.png", 0x7f020002: "res/drawable-de/bob.png", 0x7f030001: "res/raw/tune.ogg"} {
		if got, ok := tb.File(id); !ok || got != want {
			t.Errorf("%#x: %q, %v", id, got, ok)
		}
	}
	if _, ok := tb.File(0x7f020001); ok {
		t.Error("a file for an id with none")
	}
	if tb.Type(0x7f020000) != "drawable" || tb.Type(0x7f030001) != "raw" {
		t.Errorf("types %q %q", tb.Type(0x7f020000), tb.Type(0x7f030001))
	}
	if _, err := arsc.Read([]byte("not a table")); err == nil {
		t.Error("read a table that isn't one")
	}
}

// TestString: a string's text in a language, else its text with no
// language; none for an id with neither.
func TestString(t *testing.T) {
	b := arsctest.Table(
		arsctest.Entry{ID: 0x7f080001, Type: "string", Path: "Alice's Garden"},
		arsctest.Entry{ID: 0x7f080001, Type: "string", Path: "Le jardin d'Alice", Lang: "fr"},
		arsctest.Entry{ID: 0x7f080002, Type: "string", Path: "Bobs Garten", Lang: "de"},
	)
	tb, err := arsc.Read(b)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		id         uint32
		lang, want string
		ok         bool
	}{
		{0x7f080001, "fr", "Le jardin d'Alice", true},
		{0x7f080001, "de", "Alice's Garden", true},
		{0x7f080001, "", "Alice's Garden", true},
		{0x7f080002, "de", "Bobs Garten", true},
		{0x7f080002, "en", "", false},
		{0x7f080003, "en", "", false},
	} {
		if got, ok := tb.String(c.id, c.lang); got != c.want || ok != c.ok {
			t.Errorf("%#x in %q: %q %v", c.id, c.lang, got, ok)
		}
	}
}

// FuzzRead: no table, however damaged, makes the reader panic.
func FuzzRead(f *testing.F) {
	f.Add(arsctest.Table(arsctest.Entry{ID: 0x7f020000, Type: "drawable", Path: "res/drawable/alice.png"}))
	f.Fuzz(func(t *testing.T, b []byte) {
		if tb, err := arsc.Read(b); err == nil {
			tb.File(0x7f020000)
			tb.String(0x7f020000, "en")
		}
	})
}
