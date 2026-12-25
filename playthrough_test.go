package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/story"
)

func TestPlaythroughFolder(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"secret.twee": ":: Start\n[[Hidden]]\n:: Hidden\nPrivate line.\n", "other.tw": ":: Start\n[[Start]]\n"})
	writeFiles(t, filepath.Join(dir, "nested"), map[string]string{"broken.twee": ":: Start\n[[Missing]]\n"})
	var out bytes.Buffer
	args := []string{dir, "-runs", "3", "-steps", "4"}
	if playthrough(args, &out, &out) != 1 {
		t.Fatal(out.String())
	}
	file := filepath.Join(dir, "playthrough-results.json")
	b, err := os.ReadFile(file)
	var report trialReport
	if err != nil || json.Unmarshal(b, &report) != nil || len(report.Rows) != 3 {
		t.Fatal(err, out.String())
	}
	for _, secret := range []string{"Private line", "secret", "Hidden", "Missing", "Start", dir} {
		if strings.Contains(string(b), secret) {
			t.Fatal("leak", secret)
		}
	}
	// The table names each file by its base name, never its folder.
	for _, secret := range []string{"Private line", "Hidden", "Missing", dir} {
		if strings.Contains(out.String(), secret) {
			t.Fatal("leak", secret)
		}
	}
	if !strings.Contains(out.String(), "\n### secret.twee\n") {
		t.Fatal(out.String())
	}
	if report.Rows[0].Errors != 3 || report.Rows[1].Stuck != 3 || report.Rows[2].Reached != 1 {
		t.Fatal(report)
	}
	out.Reset()
	playthrough(args, &out, &out)
	if !strings.Contains(out.String(), "Changed 0, added 0, removed 0") {
		t.Fatal(out.String())
	}
	// A saved row whose counts differ, as after an engine change,
	// shows as changed rather than as added and removed.
	stuck := slices.IndexFunc(report.Rows, func(r trialRow) bool { return r.Stuck == 3 })
	if stuck < 0 {
		t.Fatal(report)
	}
	report.Rows[stuck].Stuck = 0
	if b, err = json.Marshal(report); err != nil || os.WriteFile(file, b, 0o600) != nil {
		t.Fatal(err)
	}
	out.Reset()
	playthrough(args, &out, &out)
	// The change names the story as the table does: title, file and language.
	if !strings.Contains(out.String(), "Changed 1") || !strings.Contains(out.String(), "\nOther (other.tw, -) changes: ") || !strings.Contains(out.String(), "stuck +3") {
		t.Fatal(out.String())
	}
}

func TestPlaythroughPackage(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"game.zip": splitZip(t, aliceAssets())})
	path := filepath.Join(dir, "game.zip")
	var out bytes.Buffer
	playthrough([]string{"-runs", "1", path}, &out, &out)
	if strings.Contains(out.String(), fileDigest(path)) || !strings.Contains(out.String(), "Alice Am Tor") {
		t.Fatal(out.String())
	}
	if !strings.Contains(helpText, "playthrough STORY|FOLDER") {
		t.Fatal("missing help")
	}
}

func TestPlaythroughOutputGuard(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "game.twee")
	src := ":: Start\nDone.\n"
	writeFiles(t, dir, map[string]string{"game.twee": src})
	var out bytes.Buffer
	if playthrough([]string{path, "-o", path}, &out, &out) != 1 {
		t.Fatal(out.String())
	}
	if b, _ := os.ReadFile(path); string(b) != src {
		t.Fatal("overwritten input")
	}
}

func TestPlaythroughComparison(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "game.twee")
	saved := filepath.Join(dir, "previous.json")
	writeFiles(t, dir, map[string]string{"game.twee": ":: Start\n[[Left|Done]] [[Right|Done]]\n:: Done\nDone.\n"})
	var out bytes.Buffer
	if playthrough([]string{path, "-o", saved}, &out, &out) != 0 {
		t.Fatal(out.String())
	}
	out.Reset()
	if playthrough([]string{path, "-compare", saved, "-seed", "9"}, &out, &out) != 0 || !strings.Contains(out.String(), "Comparison skipped") {
		t.Fatal(out.String())
	}
	writeFiles(t, dir, map[string]string{"game.twee": ":: Start\nDone.\n"})
	out.Reset()
	if playthrough([]string{path, "-compare", saved}, &out, &out) != 0 || !strings.Contains(out.String(), "added 1, removed 1") {
		t.Fatal(out.String())
	}
}

// TestPlaythroughCompareByVariant: -compare matches a story by its
// variant, not its place in the archive, so an extra story read before
// another doesn't make that one look changed; a report saved without
// variants is matched by place.
func TestPlaythroughCompareByVariant(t *testing.T) {
	row := func(index int, variant string, reached int) trialRow {
		return trialRow{title: "Alice", SHA256: "sum", Index: index, Variant: variant, Counts: story.Counts{Runs: 1, Reached: reached}}
	}
	old := &trialReport{Format: 1, Seed: 1, Runs: 1, Steps: 1, Rows: []trialRow{row(1, "a", 1), row(2, "b", 2)}}
	now := trialReport{Format: 1, Seed: 1, Runs: 1, Steps: 1, Rows: []trialRow{row(1, "a", 1), row(2, "x", 0), row(3, "b", 2)}}
	var out bytes.Buffer
	now.print(&out, old, false)
	if !strings.Contains(out.String(), "Changed 0, added 1, removed 0") {
		t.Fatal(out.String())
	}
	for i := range old.Rows {
		old.Rows[i].Variant = ""
	}
	out.Reset()
	now.print(&out, old, false)
	if !strings.Contains(out.String(), "Changed 1, added 1, removed 0") {
		t.Fatal(out.String())
	}
}

// TestPlaythroughCompareRenamed: an archive read again under another
// name keeps its rows' variants, so -compare finds no change.
func TestPlaythroughCompareRenamed(t *testing.T) {
	if variantKey("alice_en", "") != variantKey("bob_en", "") || variantKey("alice_en", "") == variantKey("alice_de", "") {
		t.Fatal("variant depends on the archive's name or not on its language")
	}
	if variantKey("alice_en", "") == variantKey("alice_en", "start") {
		t.Fatal("an extra story shares its story's variant")
	}
	report := func(name string) *trialReport {
		r := &trialReport{Format: 1, Seed: 1, Runs: 1, Steps: 1}
		for _, code := range []string{"en", "de"} {
			if err := r.add("sum", "alice.zip", name+"_"+code, nil, errors.New("none")); err != nil {
				t.Fatal(err)
			}
		}
		return r
	}
	var out bytes.Buffer
	report("bob").print(&out, report("alice"), false)
	if !strings.Contains(out.String(), "Changed 0, added 0, removed 0") {
		t.Fatal(out.String())
	}
}

// TestPlaythroughTable: a block per file, headed by its base name, a row
// per story with its language, and columns padded by display width.
func TestPlaythroughTable(t *testing.T) {
	sum := strings.Repeat("ab", 32)
	row := func(file, lang string, extra int, title string) trialRow {
		return trialRow{title: title, file: file, lang: lang, extra: extra, SHA256: sum, Counts: story.Counts{Runs: 2, Reached: 1, Listed: 2}}
	}
	r := trialReport{Seed: 1, Runs: 2, Steps: 3, Rows: []trialRow{
		row("alice.zip", "en", 0, "Alice | Bob"),
		row("alice.zip", "ja", 0, "アリス：ボブ"),
		row("alice.zip", "en", 1, "Alice Again"),
		row("bob.twee", "", 0, ""),
	}}
	r.Rows[3].SHA256 = strings.Repeat("cd", 32)
	var out bytes.Buffer
	r.print(&out, nil, false)
	text := out.String()
	for _, want := range []string{"\n### alice.zip\n\n| Language ", "\n### bob.twee\n", `Alice \| Bob`, "| en, extra 1 | Alice Again ", "| -           | Untitled "} {
		if !strings.Contains(text, want) {
			t.Fatalf("no %q in\n%s", want, text)
		}
	}
	if strings.Contains(text, "Story") || strings.Contains(text, sum[:checksumLen]) {
		t.Fatal(text)
	}
	width := 0
	for _, line := range strings.Split(text, "\n") {
		if !strings.HasPrefix(line, "|") {
			continue
		}
		if width == 0 {
			width = displayWidth(line)
		}
		if displayWidth(line) != width {
			t.Fatalf("misaligned %q in\n%s", line, text)
		}
	}
	out.Reset()
	r.print(&out, nil, true)
	if !strings.Contains(out.String(), "| Checksum     | Language ") || !strings.Contains(out.String(), "| "+sum[:checksumLen]+" | ja ") || strings.Contains(out.String(), sum[:checksumLen+1]) {
		t.Fatal(out.String())
	}
}

func TestDisplayWidth(t *testing.T) {
	for s, want := range map[string]int{
		"Alice":              5,
		"アリス":                6, // katakana
		"앨리스":                6, // Hangul
		"爱丽丝":                6, // CJK ideographs
		"Ａｌｉｃｅ":              10,
		"Alice：Bob":          10, // a fullwidth colon
		"e\u0301":            1,  // a combining accent
		"A\u200dB":           2,  // a zero width joiner
		"Алиса":              5,
		"\U00020000":         2,
		"Ali\u3000ce":        7, // an ideographic space
		"\uff61\uff71":       2, // halfwidth forms
		"\u1100\u1161\u11a8": 2, // a Hangul syllable in jamo
		"\U0001b001":         2, // a kana supplement letter
	} {
		if got := displayWidth(s); got != want {
			t.Errorf("displayWidth(%q) = %d, want %d", s, got, want)
		}
	}
}

// TestPlaythroughJSON: -json prints the results file's JSON alone, with
// no titles or paths, and the comparison goes to the other writer.
func TestPlaythroughJSON(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"game.zip": splitZip(t, aliceAssets())})
	path, saved := filepath.Join(dir, "game.zip"), filepath.Join(dir, "saved.json")
	var out, errOut bytes.Buffer
	if playthrough([]string{"--json", "-hash", "-runs", "2", "-o", saved, path}, &out, &errOut) != 0 || errOut.Len() != 0 {
		t.Fatal(out.String(), errOut.String())
	}
	var report trialReport
	dec := json.NewDecoder(bytes.NewReader(out.Bytes()))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&report); err != nil || dec.More() || len(report.Rows) == 0 || report.Rows[0].SHA256 != fileDigest(path) {
		t.Fatal(err, out.String())
	}
	if b, err := os.ReadFile(saved); err != nil || !bytes.Equal(b, out.Bytes()) {
		t.Fatal("not the saved results", err)
	}
	for _, secret := range []string{"Alice", "game.zip", dir} {
		if strings.Contains(out.String(), secret) {
			t.Fatal("leak", secret)
		}
	}
	out.Reset()
	if playthrough([]string{"-json", "-runs", "2", "-compare", saved, path}, &out, &errOut) != 0 || !json.Valid(out.Bytes()) || !strings.Contains(errOut.String(), "Changed 0, added 0, removed 0") {
		t.Fatal(out.String(), errOut.String())
	}
	out.Reset()
	errOut.Reset()
	if playthrough([]string{"-json", filepath.Join(dir, "none")}, &out, &errOut) != 1 || out.Len() != 0 || errOut.Len() == 0 {
		t.Fatal(out.String(), errOut.String())
	}
	out.Reset()
	errOut.Reset()
	if playthrough([]string{"-bogus", "-json", path}, &out, &errOut) != 2 || out.Len() != 0 || errOut.Len() == 0 {
		t.Fatal("a bad flag before -json:", out.String(), errOut.String())
	}
}

// TestPlaythroughKeys: rows of one package and language each have a key
// of their own, however many there are, so none counts as added.
func TestPlaythroughKeys(t *testing.T) {
	row := trialRow{SHA256: "ab", Variant: "en"}
	seen := map[rowKey]bool{}
	for _, k := range keys([]trialRow{row, row, row, row}, true) {
		seen[k] = true
	}
	if len(seen) != 4 {
		t.Errorf("%d keys for 4 rows", len(seen))
	}
}
