package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPlaythroughFolder(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"secret.twee": ":: Start\n[[Hidden]]\n:: Hidden\nPrivate line.\n", "other.tw": ":: Start\n[[Start]]\n"})
	writeFiles(t, filepath.Join(dir, "nested"), map[string]string{"broken.twee": ":: Start\n[[Missing]]\n"})
	var out bytes.Buffer
	args := []string{dir, "-runs", "3", "-steps", "4"}
	if playthrough(args, &out) != 1 {
		t.Fatal(out.String())
	}
	file := filepath.Join(dir, "playthrough-results.json")
	b, err := os.ReadFile(file)
	var report trialReport
	if err != nil || json.Unmarshal(b, &report) != nil || len(report.Rows) != 3 {
		t.Fatal(err, out.String())
	}
	for _, secret := range []string{"Private line", "secret", "Hidden", "Missing", "Start", dir} {
		if strings.Contains(string(b)+out.String(), secret) {
			t.Fatal("leak", secret)
		}
	}
	if report.Rows[0].Errors != 3 || report.Rows[1].Stuck != 3 || report.Rows[2].Reached != 1 {
		t.Fatal(report)
	}
	out.Reset()
	playthrough(args, &out)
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
	playthrough(args, &out)
	if !strings.Contains(out.String(), "Changed 1") || !strings.Contains(out.String(), "stuck +3") {
		t.Fatal(out.String())
	}
}

func TestPlaythroughPackage(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"game.zip": splitZip(t, aliceAssets())})
	path := filepath.Join(dir, "game.zip")
	var out bytes.Buffer
	playthrough([]string{"-runs", "1", path}, &out)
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
	if playthrough([]string{path, "-o", path}, &out) != 1 {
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
	if playthrough([]string{path, "-o", saved}, &out) != 0 {
		t.Fatal(out.String())
	}
	out.Reset()
	if playthrough([]string{path, "-compare", saved, "-seed", "9"}, &out) != 0 || !strings.Contains(out.String(), "Comparison skipped") {
		t.Fatal(out.String())
	}
	writeFiles(t, dir, map[string]string{"game.twee": ":: Start\nDone.\n"})
	out.Reset()
	if playthrough([]string{path, "-compare", saved}, &out) != 0 || !strings.Contains(out.String(), "added 1, removed 1") {
		t.Fatal(out.String())
	}
}
