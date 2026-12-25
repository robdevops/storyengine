package arsc_test

import (
	"bytes"
	"encoding/binary"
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
	if ids := tb.IDs(); len(ids) != 2 || ids[0] != 0x7f080001 || ids[1] != 0x7f080002 {
		t.Errorf("ids %#x", ids)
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

// TestPick: a resource's value as a phone takes it: the language's own,
// by its alias too, else one in no language; of those, the density
// nearest xxhdpi from above, else the densest below; a colour's value;
// names both ways; and a split's table merged in.
func TestPick(t *testing.T) {
	base := arsctest.Table(
		arsctest.Entry{ID: 0x7f020000, Type: "drawable", Path: "res/drawable-mdpi/plan_alice_pond.png", Density: 160, Name: "plan_alice_pond"},
		arsctest.Entry{ID: 0x7f020000, Type: "drawable", Path: "res/drawable-zh-xxhdpi/plan_alice_pond.png", Density: 480, Lang: "zh", Name: "plan_alice_pond"},
		arsctest.Entry{ID: 0x7f020001, Type: "drawable", Path: "res/drawable-hdpi/plan_bob_shed.png", Density: 240, Name: "plan_bob_shed"},
		arsctest.Entry{ID: 0x7f020001, Type: "drawable", Path: "res/drawable-xxxhdpi/plan_bob_shed.png", Density: 640, Name: "plan_bob_shed"},
		arsctest.Entry{ID: 0x7f030000, Type: "color", Name: "pond_blue", Value: 0x1c, Data: 0xff2050a0},
	)
	split := arsctest.Table(
		arsctest.Entry{ID: 0x7f020000, Type: "drawable", Path: "res/drawable-xxhdpi/plan_alice_pond.png", Density: 480, Name: "plan_alice_pond"},
	)
	tb, err := arsc.Read(base)
	if err != nil {
		t.Fatal(err)
	}
	st, err := arsc.Read(split)
	if err != nil {
		t.Fatal(err)
	}
	if v, d, ok := tb.Pick(0x7f020000, "de"); !ok || v.Str != "res/drawable-mdpi/plan_alice_pond.png" || d != 160 {
		t.Errorf("before the split: %+v %d %v", v, d, ok)
	}
	tb.Merge(st)
	for _, c := range []struct {
		id      uint32
		lang    string
		want    string
		density int
	}{
		{0x7f020000, "de", "res/drawable-xxhdpi/plan_alice_pond.png", 480},
		{0x7f020000, "cn", "res/drawable-zh-xxhdpi/plan_alice_pond.png", 480},
		{0x7f020000, "", "res/drawable-xxhdpi/plan_alice_pond.png", 480},
		{0x7f020001, "en", "res/drawable-xxxhdpi/plan_bob_shed.png", 640},
	} {
		if v, d, ok := tb.Pick(c.id, c.lang); !ok || v.Str != c.want || d != c.density {
			t.Errorf("%#x in %q: %+v %d %v", c.id, c.lang, v, d, ok)
		}
	}
	if v, _, ok := tb.Pick(0x7f030000, "en"); !ok || v.Type != 0x1c || v.Data != 0xff2050a0 {
		t.Errorf("a colour %+v %v", v, ok)
	}
	if _, _, ok := tb.Pick(0x7f020009, "en"); ok {
		t.Error("a value for an id with none")
	}
	if typ, key := tb.Name(0x7f020001); typ != "drawable" || key != "plan_bob_shed" {
		t.Errorf("name %q %q", typ, key)
	}
	if tb.ID("drawable", "plan_alice_pond") != 0x7f020000 || tb.ID("color", "pond_blue") != 0x7f030000 || tb.ID("drawable", "pond_blue") != 0 {
		t.Error("ids by name")
	}
	if !arsc.SameLang("cn", "zh") || !arsc.SameLang("jp", "ja") || arsc.SameLang("de", "en") {
		t.Error("language aliases")
	}
}

// FuzzRead: no table, however damaged, makes the reader panic.
func FuzzRead(f *testing.F) {
	f.Add(arsctest.Table(arsctest.Entry{ID: 0x7f020000, Type: "drawable", Path: "res/drawable/alice.png"}))
	f.Fuzz(func(t *testing.T, b []byte) {
		if tb, err := arsc.Read(b); err == nil {
			tb.File(0x7f020000)
			tb.String(0x7f020000, "en")
			tb.Pick(0x7f020000, "en")
			tb.Name(0x7f020000)
		}
	})
}

// TestRepeated: a string pool with one long string at every index is
// refused, not decoded whole.
func TestRepeated(t *testing.T) {
	const units = 1 << 15
	read := func(n int) string { // the first string of a pool of n
		b := arsctest.Table(arsctest.Entry{ID: 0x7f020000, Type: "drawable", Path: "alice.png"})
		o := int(binary.LittleEndian.Uint16(b[2:])) // its values' pool, the first chunk
		rest := b[o+int(binary.LittleEndian.Uint32(b[o+4:])):]
		var pool []byte
		start := 28 + 4*n
		for _, x := range []int{0x1c0001, start + 2*units + 2, n, 0, 0, start, 0} {
			pool = binary.LittleEndian.AppendUint32(pool, uint32(x))
		}
		pool = append(pool, make([]byte, 4*n)...)
		pool = append(binary.LittleEndian.AppendUint16(pool, units-1), bytes.Repeat([]byte{'a', 0}, units)...)
		b = append(append(b[:o:o], pool...), rest...)
		binary.LittleEndian.PutUint32(b[4:], uint32(len(b)))
		tb, err := arsc.Read(b)
		if err != nil {
			t.Fatal(err)
		}
		s, _ := tb.File(0x7f020000)
		return s
	}
	if s := read(8); len(s) != units-1 {
		t.Errorf("a string of %d", len(s))
	}
	if s := read(1000); s != "" {
		t.Errorf("a string of %d, of a thousand the same", len(s))
	}
}
