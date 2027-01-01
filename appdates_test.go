package main

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/storyengine/story"
)

// dateCode is .NET code making a date of v, its numbers each in the
// shortest form, by a constructor of token's table.
func dateCode(table byte, v ...int) string {
	var b []byte
	for _, n := range v {
		switch {
		case n >= 0 && n <= 8:
			b = append(b, byte(0x16+n))
		case n < 128:
			b = append(b, 0x1f, byte(n))
		default:
			b = binary.LittleEndian.AppendUint32(append(b, 0x20), uint32(n))
		}
	}
	return string(append(b, 0x73, 9, 0, 0, table))
}

// storeOf is a native library holding an assembly store of dlls, every
// other one LZ4 compressed.
func storeOf(dlls ...string) string {
	le := binary.LittleEndian
	head := append([]byte("XABA"), make([]byte, 16)...)
	le.PutUint32(head[8:], uint32(len(dlls)))
	index := []byte("the index") // what it holds isn't read
	le.PutUint32(head[16:], uint32(len(index)))
	at := len(head) + len(index) + 28*len(dlls)
	var desc, data []byte
	for i, d := range dlls {
		b := []byte(d)
		if i%2 == 0 {
			b = le.AppendUint32([]byte("XALZ\x01\x00\x00\x00"), uint32(len(d)))
			n := len(d) // one run of literals, of 15 bytes or more
			b = append(b, 15<<4)
			for n -= 15; n >= 255; n -= 255 {
				b = append(b, 255)
			}
			b = append(append(b, byte(n)), d...)
		}
		e := make([]byte, 28)
		le.PutUint32(e[4:], uint32(at+len(data)))
		le.PutUint32(e[8:], uint32(len(b)))
		desc, data = append(desc, e...), append(data, b...)
	}
	return "\x7fELF padding" + string(slices.Concat(head, index, desc, data))
}

// gardenStore is a store whose story code starts the two parts of
// inkAPKFiles on two dates, among numbers that make none, beside an
// assembly of no story with a date of its own.
func gardenStore() string {
	return storeOf(
		"Garden.Code Ink.Runtime.Story "+
			dateCode(0x0a, 2031, 6, 14, 8, 40, 0)+
			dateCode(0x0a, 2031, 13, 14, 8, 40, 0)+ // no such month
			dateCode(0x06, 2031, 7, 14, 8, 40, 0)+ // an object of its own
			dateCode(0x0a, 2031, 7, 14)+ // no time
			dateCode(0x0a, 300, 6, 4, 8, 40, 0)+
			dateCode(0x0a, 2020, 2, 29, 10, 32, 0),
		"Other.Code "+dateCode(0x0a, 1999, 11, 27, 3, 48, 51),
	)
}

func TestStoreDates(t *testing.T) {
	want := []time.Time{time.Date(2031, 6, 14, 8, 40, 0, 0, time.UTC), time.Date(2020, 2, 29, 10, 32, 0, 0, time.UTC)}
	store := gardenStore()
	if got := storeDates([]byte(store)); !slices.Equal(got, want) {
		t.Errorf("dates %v", got)
	}
	// A damaged one gives none, or fewer, and never panics.
	for n := range len(store) {
		if got := storeDates([]byte(store[:n])); len(got) > 2 {
			t.Fatalf("cut at %d: %v", n, got)
		}
	}
	for _, off := range []int{8, 16, 33, 37} {
		b := []byte(store)
		copy(b[len("\x7fELF padding")+off:], "\xff\xff\xff\xff")
		storeDates(b)
	}
}

// TestLostDates: the dates of an iPhone app whose code holds none are
// those kept for its id, whatever the case of its letters; not an Android
// app's, nor another's.
func TestLostDates(t *testing.T) {
	want := []time.Time{time.Date(2030, 6, 1, 8, 0, 0, 0, time.UTC), time.Date(2030, 6, 2, 9, 30, 0, 0, time.UTC)}
	was := lostRules
	defer func() { lostRules = was }()
	lostRules = append(slices.Clone(was), lostRule{App: namePrint("com.example.garden"), Dates: want})
	if got := (&pkgApp{id: "com.example.Garden", iphone: true}).lostDates(); !slices.Equal(got, want) {
		t.Errorf("got %v", got)
	}
	for _, p := range []*pkgApp{nil, {id: "com.example.garden"}, {id: "com.example.other", iphone: true}} {
		if got := p.lostDates(); got != nil {
			t.Errorf("%+v: %v", p, got)
		}
	}
	files := map[string]string{"Picnic": string(arm64Code(true))}
	for n, b := range inkAPKFiles() {
		if n, ok := strings.CutPrefix(n, "assets/"); ok {
			files[n] = b
		}
	}
	months := `{"month-01":"January"`
	for m := time.February; m <= time.December; m++ {
		months += `,"month-` + time.Date(2000, m, 1, 0, 0, 0, 0, time.UTC).Format("01") + `":"` + m.String() + `"`
	}
	files["x/strings/strings-en.json"] = months + "," + strings.TrimPrefix(files["x/strings/strings-en.json"], "{")
	dir := filepath.Join(t.TempDir(), "garden")
	writeFiles(t, dir, map[string]string{"garden.ipa": ipaOf(t, "com.example.garden", files)})
	st, _ := readInkVariant(t, dir, "garden_en")
	tr, err := st.Engine.Step(nil, story.EngineStart, story.Vars{})
	if err != nil || len(tr.Lines) == 0 || tr.Lines[0] != "[June 1, 2030, 8:00 AM]" {
		t.Errorf("%q, %v", tr.Lines, err)
	}
}

// TestInkDates: a compiled-ink story's dates are read from the code in
// its package's split for a processor, or its one APK, and slim keeps
// that code.
func TestInkDates(t *testing.T) {
	setAPKDir(t.TempDir())
	defer setAPKDir("")
	const lib = "lib/arm64-v8a/libassemblies.arm64-v8a.blob.so"
	files := inkAPKFiles()
	months := `{"month-01":"January"`
	for m := time.February; m <= time.December; m++ {
		months += `,"month-` + time.Date(2000, m, 1, 0, 0, 0, 0, time.UTC).Format("01") + `":"` + m.String() + `"`
	}
	for _, l := range []string{"en", "fr"} {
		n := "assets/x/strings/strings-" + l + ".json"
		files[n] = months + "," + strings.TrimPrefix(files[n], "{")
	}
	split := zipOf(t, map[string]string{
		"base.apk":             zipOf(t, files),
		"config.arm64_v8a.apk": zipOf(t, map[string]string{lib: gardenStore(), "lib/arm64-v8a/libother.so": "so"}),
	})
	whole := map[string]string{lib: gardenStore()}
	for n, b := range files {
		whole[n] = b
	}
	for name, pkg := range map[string]string{"garden.apks": split, "garden.apk": zipOf(t, whole)} {
		dir := filepath.Join(t.TempDir(), "garden")
		writeFiles(t, dir, map[string]string{name: pkg})
		check := func(dir, what string) {
			t.Helper()
			st, _ := readInkVariant(t, dir, "garden_en")
			tr, err := st.Engine.Step(nil, story.EngineStart, story.Vars{})
			if err != nil {
				t.Fatal(err)
			}
			if tr.Lines[0] != "[February 29, 2020, 10:32 AM]" || !slices.Contains(tr.Lines, "[June 14, 2031, 8:40 AM]") {
				t.Errorf("%s, %s: %q", name, what, tr.Lines)
			}
		}
		check(dir, "the package")
		out := filepath.Join(t.TempDir(), "garden")
		if err := os.Mkdir(out, 0o700); err != nil {
			t.Fatal(err)
		}
		if msg, code := slimOut(dir, "-o", out); code != 0 {
			t.Fatalf("slim: %d\n%s", code, msg)
		}
		check(out, "its slim copy")
	}
}
