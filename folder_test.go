package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// gardenWaypoints is the folder tests' story in the waypoints/categories
// JSON format, with its lines in a language.
func gardenWaypoints(hello, out, soon, back, staying, still, third, bye string) string {
	return `{
"Start": [
	{"type": "dialog", "js": "\"alice\""},
	{"type": "text", "js": "\"` + hello + `\";"},
	{"type": "text", "js": "\"` + out + `\";"},
	{"type": "music_start", "js": "\"tune\""},
	{"type": "dialog", "js": "\"bob\""},
	{"type": "text", "js": "\"` + soon + `\";"},
	{"type": "delay", "js": "60000"},
	{"type": "text", "js": "\"` + back + `\";"},
	{"type": "choice", "js": "\"next\""}
],
"Gate": [
	{"type": "text", "js": "\"At the gate, Bob.\";"},
	{"type": "waypoint", "js": "\"Stay\""}
],
"Stay": [
	{"type": "if_block", "js": "engine.visited() > 2"},
	{"type": "text", "js": "\"` + third + `\";"},
	{"type": "else_if_block", "js": "engine.visited() > 1"},
	{"type": "text", "js": "\"` + still + `\";"},
	{"type": "else_block"},
	{"type": "text", "js": "\"` + staying + `\";"},
	{"type": "endif_block"},
	{"type": "choice", "js": "\"again\""}
],
"Bye": [
	{"type": "text", "js": "\"` + bye + `\";"},
	{"type": "game_over", "js": ""}
]
}`
}

const gardenCategories = `[
{"identifier": "next", "actions": [
	{"identifier": "Gate", "title": "Stay", "short": "Stay", "full": "Stay", "destructive": false},
	{"identifier": "Bye", "title": "Go", "short": "Go", "full": "Go", "destructive": false}]},
{"identifier": "again", "actions": [
	{"identifier": "Gate", "title": "Stay again", "short": "Stay again", "full": "Stay again", "destructive": false},
	{"identifier": "Bye", "title": "Leave", "short": "Leave", "full": "Leave", "destructive": false}]}
]`

// writeGarden writes the folder story garden, in English and German, with
// an add-on for the English, in dir.
func writeGarden(t *testing.T, dir string) string {
	t.Helper()
	g := filepath.Join(dir, "garden")
	os.MkdirAll(g, 0o700)
	files := map[string]string{
		"waypoints_en.json":  gardenWaypoints("Hello from Alice.", "Bob is out.", "Back soon.", "I'm back.", "Staying.", "Still here.", "Third time.", "Bye."),
		"categories_en.json": gardenCategories,
		"waypoints_DE.json":  gardenWaypoints("Hallo von Alice.", "Bob ist weg.", "Bin gleich da.", "Wieder da.", "Ich bleibe.", "Immer noch da.", "Zum dritten Mal.", "Tschüss."),
		"categories_de.json": gardenCategories,
		"garden_en.add.twee": ":: StoryEndings\n[[Home|Bye]]\n\n:: StorySpeakers\nalice: Ally\n\n:: StoryCheckpoints\n[[The garden|Gate]]\n",
		"strings_en.json":    `{"ui": "ignored"}`,
	}
	for name, src := range files {
		if err := os.WriteFile(filepath.Join(g, name), []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return g
}

// TestFolderStory: a folder story is a story in each language, listed as
// one; it plays its speakers, its delay and its choices, takes its
// add-on, counts visits, and a rewind restores them.
func TestFolderStory(t *testing.T) {
	r := newRig(t, nil)
	writeGarden(t, filepath.Join(r.dir, "stories"))
	r.restart(nil)
	if r.s.stories["garden_en"] == nil || r.s.stories["garden_de"] == nil || len(r.s.stories) != 3 {
		t.Fatalf("stories %v", slices.Collect(func(yield func(string) bool) {
			for id := range r.s.stories {
				yield(id)
			}
		}))
	}
	list := r.listPost(aliceDM, alice)
	if len(list.Buttons) != 2 || len(list.Buttons[0]) != 2 || list.Buttons[0][0].Label != "garden" || list.Buttons[0][0].Data != "g:garden_de" {
		t.Fatalf("list %+v", list.Buttons)
	}

	r.story("garden_en", aliceDM, alice, false)
	r.clock.advance(5 * time.Minute)
	got := r.posts()
	want := []string{"**Ally:** Hello from Alice.", "**Ally:** Bob is out.", "Back soon.", "_[user is away]_", "I'm back.\n\n1. _Stay_\n2. _Go_"}
	if !slices.Equal(got, want) {
		t.Fatalf("start:\n got %q\nwant %q", got, want)
	}
	r.pick("1", aliceDM, alice)
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) != 2 || p[0] != "At the gate, Bob." || !strings.HasPrefix(p[1], "Staying.\n") {
		t.Fatalf("stay %q", p)
	}
	r.restart(nil) // the visits are kept
	r.pick("1", aliceDM, alice)
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) != 2 || !strings.HasPrefix(p[1], "Still here.\n") {
		t.Fatalf("stay again %q", p)
	}
	if got := words(r.story("rewind", aliceDM, alice, false)); got != "⏪ The garden" {
		t.Fatalf("rewind %q", got)
	}
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) != 2 || !strings.HasPrefix(p[1], "Still here.\n") { // as on entering the checkpoint
		t.Fatalf("after the rewind %q", p)
	}
	r.pick("2", aliceDM, alice)
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) != 2 || p[0] != "Bye." || !strings.HasPrefix(p[1], "— The End: Home —\n1 of 1 endings found.") {
		t.Fatalf("the end %q", p)
	}

	// The German has no add-on: its speakers by their IDs. Bob, who has
	// the most lines, posts plainly.
	r.story("garden_de", aliceDM, alice, false)
	r.clock.advance(5 * time.Minute)
	if p := r.posts(); len(p) < 3 || p[0] != "**Alice:** Hallo von Alice." || p[2] != "Bin gleich da." {
		t.Fatalf("german %q", p)
	}
	for _, private := range []string{"Alice.", "Ally", "Stay", "garden_en.add"} {
		if strings.Contains(r.logs.String(), private) {
			t.Errorf("%q reached the log:\n%s", private, r.logs)
		}
	}
}

// TestFolderCheck: storyengine check takes a folder story, a file of
// one, or its add-on, and checks each language, saying what it left out.
func TestFolderCheck(t *testing.T) {
	g := writeGarden(t, t.TempDir())
	var out bytes.Buffer
	if code := checkFiles([]string{g}, &out); code != 0 ||
		!strings.Contains(out.String(), "waypoints_DE.json: ok, 5 passages, 1 endings") ||
		!strings.Contains(out.String(), "waypoints_en.json: ok, 8 passages, 1 endings") ||
		!strings.Contains(out.String(), "waypoints_en.json: left out: 1 music_start entries") {
		t.Errorf("folder: %d\n%s", code, out.String())
	}
	for _, f := range []string{"garden_en.add.twee", "waypoints_en.json"} {
		out.Reset()
		if code := checkFiles([]string{filepath.Join(g, f)}, &out); code != 0 || strings.Count(out.String(), ": ok,") != 1 || !strings.Contains(out.String(), "waypoints_en.json: ok") {
			t.Errorf("%s: %d\n%s", f, code, out.String())
		}
	}
	os.WriteFile(filepath.Join(g, "waypoints_fr.json"), []byte(`{"Start": [{"type": "void", "js": "gameData.story.list = [\"a\"];"}, {"type": "waypoint", "js": "\"Nowhere\""}]}`), 0o600)
	os.WriteFile(filepath.Join(g, "categories_fr.json"), []byte(`[]`), 0o600)
	out.Reset()
	if code := checkFiles([]string{g}, &out); code != 1 || !strings.Contains(out.String(), "isn't a passage") ||
		!strings.Contains(out.String(), "waypoints_fr.json: skipped: 1 array assignments, as arrays aren't supported") {
		t.Errorf("a bad language: %d\n%s", code, out.String())
	}
	os.Remove(filepath.Join(g, "categories_fr.json"))
	out.Reset()
	if code := checkFiles([]string{g}, &out); code != 1 || !strings.Contains(out.String(), "waypoints_fr.json: no categories file") {
		t.Errorf("no categories: %d\n%s", code, out.String())
	}
	out.Reset()
	if code := checkFiles([]string{t.TempDir()}, &out); code != 1 || !strings.Contains(out.String(), "no waypoints_XX.json") {
		t.Errorf("an empty folder: %d\n%s", code, out.String())
	}
}
