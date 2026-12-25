package main

import (
	"bytes"
	"maps"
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

// gardenAssets is the assets of the game garden's package: its story in
// the waypoints/categories JSON format, in English and German.
func gardenAssets() map[string]string {
	return map[string]string{
		"waypoints_en.json":  gardenWaypoints("Hello from Alice.", "Bob is out.", "Back soon.", "I'm back.", "Staying.", "Still here.", "Third time.", "Bye."),
		"categories_en.json": gardenCategories,
		"waypoints_DE.json":  gardenWaypoints("Hallo von Alice.", "Bob ist weg.", "Bin gleich da.", "Wieder da.", "Ich bleibe.", "Immer noch da.", "Zum dritten Mal.", "Tschüss."),
		"categories_de.json": gardenCategories,
		"strings_en.json":    `{"ui": "ignored"}`,
	}
}

// writeGarden writes the game folder garden in dir: its package, of
// gardenAssets with any assets given in their place. The English names
// its one checkpoint in its strings file, its waypoint in an array.
func writeGarden(t *testing.T, dir string, assets ...map[string]string) string {
	t.Helper()
	g := filepath.Join(dir, "garden")
	files := gardenAssets()
	files["waypoints_en.json"] = strings.Replace(files["waypoints_en.json"], `"Start": [`,
		`"Start": [{"type": "void", "js": "gameData.story.marks = [\"Gate\"];"},`, 1)
	files["strings_en.json"] = `{"ui": "ignored", "dialog_rewind_option_1": "The garden"}`
	for _, more := range assets {
		maps.Copy(files, more)
	}
	writeFiles(t, g, map[string]string{"garden.apk": apkOf(t, files)})
	return g
}

// TestFolderStory: a folder story is a story in each language, listed as
// one; it plays its speakers, its delay and its choices, takes its
// checkpoints from its strings file, counts visits, and a rewind
// restores them.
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
	if len(list.Buttons) != 2 || len(list.Buttons[0]) != 2 || list.Buttons[0][0].Label != "Garden" || list.Buttons[0][0].Data != "g:garden_de" {
		t.Fatalf("list %+v", list.Buttons)
	}

	r.story("garden_en", aliceDM, alice, false)
	r.clock.advance(5 * time.Minute)
	got := r.posts()
	want := []string{"**Alice:** Hello from Alice.", "Bob is out.", "**Bob:** Back soon.", "_[user is away]_", "I'm back.\n\na. _Stay_\nb. _Go_"}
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
	// No ending yet: a rewind is refused, and the story carries on.
	if got := words(r.story("rewind", aliceDM, alice, false)); got != "Rewind opens once the story reaches an ending." {
		t.Fatalf("rewind before an ending %q", got)
	}
	r.pick("2", aliceDM, alice)
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) != 2 || p[0] != "Bye." || !strings.HasPrefix(p[1], "— The End —\n1 of 1 endings found.") {
		t.Fatalf("the end %q", p)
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
	if p := r.posts(); len(p) != 2 || p[0] != "Bye." {
		t.Fatalf("the end again %q", p)
	}

	// The German: its speakers by their IDs too. A dialog names the next
	// text entry's speaker only.
	r.story("garden_de", aliceDM, alice, false)
	r.clock.advance(5 * time.Minute)
	if p := r.posts(); len(p) < 3 || p[0] != "**Alice:** Hallo von Alice." || p[1] != "Bob ist weg." || p[2] != "**Bob:** Bin gleich da." {
		t.Fatalf("german %q", p)
	}
	for _, private := range []string{"Alice.", "Stay", "The garden"} {
		if strings.Contains(r.logs.String(), private) {
			t.Errorf("%q reached the log:\n%s", private, r.logs)
		}
	}
}

// TestFolderCheck: storyengine check takes a game's folder or its
// package, and checks each language, saying what it left out.
func TestFolderCheck(t *testing.T) {
	g := writeGarden(t, t.TempDir())
	var out bytes.Buffer
	if code := checkFiles([]string{"-v", g}, &out); code != 0 ||
		!strings.Contains(out.String(), "waypoints_DE.json: ok, 5 passages, 1 endings") ||
		!strings.Contains(out.String(), "waypoints_en.json: ok, 6 passages, 1 endings") ||
		!strings.Contains(out.String(), "waypoints_en.json: left out: 1 music_start entries") {
		t.Errorf("folder: %d\n%s", code, out.String())
	}
	g = writeGarden(t, t.TempDir(), map[string]string{
		"waypoints_fr.json":  `{"Start": [{"type": "void", "js": "gameData.story.list = [\"a\"];"}, {"type": "waypoint", "js": "\"Nowhere\""}]}`,
		"categories_fr.json": `[]`,
	})
	out.Reset()
	if code := checkFiles([]string{"-v", g}, &out); code != 0 || !strings.Contains(out.String(), "isn't a passage") ||
		!strings.Contains(out.String(), "waypoints_fr.json: skipped: 1 array assignments, as arrays aren't supported") {
		t.Errorf("a bad language: %d\n%s", code, out.String())
	}
	g = writeGarden(t, t.TempDir(), map[string]string{"waypoints_fr.json": `{"Start": []}`})
	out.Reset()
	if code := checkFiles([]string{"-v", g}, &out); code != 1 || !strings.Contains(out.String(), "waypoints_fr.json: no categories file") {
		t.Errorf("no categories: %d\n%s", code, out.String())
	}
	out.Reset()
	if code := checkFiles([]string{"-v", t.TempDir()}, &out); code != 1 || !strings.Contains(out.String(), "no game package, Unity build, or Twee or ink story file in it") {
		t.Errorf("an empty folder: %d\n%s", code, out.String())
	}
}

// TestFolderStrings: a language's strings file in a package makes its
// busy line, and check says so; a bad one is reported while its story
// still plays.
func TestFolderStrings(t *testing.T) {
	r := newRig(t, nil)
	g := writeGarden(t, filepath.Join(r.dir, "stories"), map[string]string{
		"strings_de.json": `{"story_bob_is_busy": "[Bob ist beschäftigt]", "story_bob_is_busy_long": "[Lange weg]"}`,
		"strings_fr.json": `{"story_bob_is_busy": "[Bob est occupé]"}`,
		"strings_en.json": `{"story_bob_is_busy": "[Bob`,
	})
	r.restart(nil)
	if r.s.stories["garden_en"] == nil || r.s.stories["garden_de"] == nil {
		t.Fatal("a story left out")
	}
	r.story("garden_de", aliceDM, alice, false)
	r.clock.advance(5 * time.Minute)
	if p := r.posts(); len(p) < 4 || p[3] != "_[Bob ist beschäftigt]_" {
		t.Fatalf("german %q", p)
	}
	r.story("garden_en", bobChat, bob, false)
	r.clock.advance(5 * time.Minute)
	if p := r.posts(); len(p) < 4 || p[3] != "_[user is away]_" {
		t.Fatalf("english %q", p)
	}

	var out bytes.Buffer
	code := checkFiles([]string{"-v", g}, &out)
	for _, want := range []string{
		"waypoints_DE.json: strings: made StoryBusy\n",
		"waypoints_DE.json: strings: made StoryBusyLong\n",
		"waypoints_DE.json: ok, 7 passages",
		"waypoints_en.json: skipped: the strings file, as it isn't valid JSON",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("check: no %q in\n%s", want, out.String())
		}
	}
	if code != 0 { // notes alone don't fail it
		t.Errorf("check: %d", code)
	}
	t.Chdir(g) // checking the folder as "." still names its story after the folder
	for _, v := range folderVariants(".") {
		if !strings.HasPrefix(v.id, "garden_") {
			t.Errorf(`"." gave id %q`, v.id)
		}
	}
}

// TestLooseFiles: a game's files copied out of its package, a folder of
// waypoints files or an app unpacked into a folder, are no story: the
// stories folder starts without them, says nothing of them, and check
// answers as for any folder or file that is no story; a package put in
// their place is read.
func TestLooseFiles(t *testing.T) {
	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	loose := filepath.Join(stories, "garden")
	writeFiles(t, loose, gardenAssets())
	unpacked := filepath.Join(stories, "orchard")
	writeFiles(t, filepath.Join(unpacked, "assets"), map[string]string{"StoryData_en.txt": gameStory("Alice", "Hi.")})
	writeFiles(t, unpacked, map[string]string{"classes.dex": "dex", "AndroidManifest.xml": "xml"})
	r.restart(nil)
	if ids := storyIDs(r); len(ids) != 0 {
		t.Fatalf("stories %v", ids)
	}
	for _, dir := range []string{loose, unpacked} {
		if strings.Contains(r.logs.String(), dir) {
			t.Errorf("the log names %s:\n%s", dir, r.logs)
		}
	}

	var out bytes.Buffer
	for _, dir := range []string{loose, unpacked} {
		out.Reset()
		if code := checkFiles([]string{"-v", dir}, &out); code != 1 || out.String() != dir+": no game package, Unity build, or Twee or ink story file in it\n" {
			t.Errorf("check %s: %d\n%s", dir, code, out.String())
		}
	}
	for _, f := range []string{"waypoints_en.json", "strings_en.json"} {
		out.Reset()
		path := filepath.Join(loose, f)
		if code := checkFiles([]string{"-v", path}, &out); code != 1 || out.String() != path+": no passages\n" {
			t.Errorf("check %s: %d\n%s", f, code, out.String())
		}
	}

	writeGarden(t, stories) // the package beside them is read
	r.restart(nil)
	if r.s.stories["garden_en"] == nil || r.s.stories["garden_de"] == nil {
		t.Fatalf("stories %v", storyIDs(r))
	}

	meadow := filepath.Join(t.TempDir(), "meadow") // an author's folder with an assets/ of pictures is no unpacked app
	writeFiles(t, meadow, map[string]string{"Story_en.txt": gameStory("Meadow", "Hi, Bob.")})
	writeFiles(t, filepath.Join(meadow, "assets"), map[string]string{"bob.png": "png"})
	if vs, notes := scanFolder(meadow); len(vs) != 1 || vs[0].id != "meadow_en" || len(notes) != 0 {
		t.Errorf("an author's folder: %d variants, notes %q", len(vs), notes)
	}
}

// TestFolderNotCheckedAtLoad: a folder's languages are read at start but
// not checked, which costs more than reading them: the log has no count
// of a language's problems, and says to run check, which reports them.
func TestFolderNotCheckedAtLoad(t *testing.T) {
	r := newRig(t, nil)
	g := writeGarden(t, filepath.Join(r.dir, "stories"), map[string]string{
		"waypoints_fr.json":  `{"Start": [{"type": "void", "js": "gameData.story.list = [\"a\"];"}, {"type": "waypoint", "js": "\"Nowhere\""}]}`,
		"categories_fr.json": `[]`,
	})
	r.restart(nil)
	if r.s.stories["garden_fr"] == nil {
		t.Fatal("no garden_fr")
	}
	if logs := r.logs.String(); strings.Contains(logs, "problems;") ||
		!strings.Contains(logs, "stories from folders and packages aren't checked at start; run storyengine check for their problems") {
		t.Errorf("log:\n%s", logs)
	}
	var out bytes.Buffer
	checkFiles([]string{"-v", g}, &out)
	if !strings.Contains(out.String(), "isn't a passage") {
		t.Errorf("check:\n%s", out.String())
	}
}
