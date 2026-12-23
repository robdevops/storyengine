package main

import (
	"archive/zip"
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/storyengine/internal/axml/axmltest"
)

// versionAPK is an APK of the app with the package id app, of the build
// code, holding assets.
func versionAPK(t *testing.T, app string, code uint32, assets map[string]string) string {
	manifest := axmltest.Tree(axmltest.Element{Name: "manifest", Attrs: []axmltest.Attr{
		{Res: 0x0101021b, Type: 0x10, Data: code}, // android:versionCode
		{Name: "package", Type: 0x03, Str: app},
	}})
	files := map[string]string{"AndroidManifest.xml": string(manifest), "classes.dex": "dex"}
	for name, src := range assets {
		files["assets/"+name] = src
	}
	return zipOf(t, files)
}

// stamped is the zip z with a slim copy's stamp (slimStamp) as its
// comment, as slim writes one.
func stamped(t *testing.T, z string) string {
	t.Helper()
	zr, err := zip.NewReader(strings.NewReader(z), int64(len(z)))
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	zw := zip.NewWriter(&out)
	for _, f := range zr.File {
		if err := zw.Copy(f); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.SetComment(slimStamp()); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

// slimAssets is aliceAssets with its English story's title marked, to
// tell which package was read.
func slimAssets() map[string]string {
	a := aliceAssets()
	a["StoryData_en.txt"] = gameStory("Alice at the Gate, slim", "Hello, Bob here.")
	return a
}

// TestSlimStoriesFolder: a package in the stories folder itself, slimmed
// from there, has its copy, and its fix files, written beside it, as a
// slim/ folder there would be a game folder; the stories folder slimmed
// writes each package's copy beside it, and skips a slim copy.
func TestSlimStoriesFolder(t *testing.T) {
	root := filepath.Join(t.TempDir(), "stories")
	writeFiles(t, root, map[string]string{"g.apk": facesApp(t)})
	t.Setenv("STORY_DIR", "")
	t.Chdir(root)
	if out, code := slimOut(filepath.Join(root, "g.apk")); code != 0 || !strings.HasSuffix(out, " -> "+filepath.Join(root, "g.slim.zip")+": 0.0 MB OK\n") {
		t.Errorf("%d\n%s", code, out)
	}
	if _, err := os.Stat(filepath.Join(root, slimFolder)); err == nil {
		t.Error("a slim folder was made")
	}
	into := filepath.Join(t.TempDir(), "elsewhere", "g.apk")
	if out, code := slimOut(filepath.Join(root, "g.apk"), "-o", into); code != 0 {
		t.Errorf("-o: %d\n%s", code, out)
	}
	if out, code := slimOut("g.slim.zip"); code != 1 || !strings.Contains(out, "not written, as it is the package itself") {
		t.Errorf("the copy itself: %d\n%s", code, out)
	}

	writeFiles(t, root, map[string]string{"h.apk": facesApp(t)})
	out, code := slimOut()
	if code != 0 || strings.Count(out, " MB OK\n") != 2 || !strings.Contains(out, "g.slim.zip: skipped, as it is a slim copy\n") {
		t.Errorf("folder: %d\n%s", code, out)
	}
	for _, name := range []string{"g.slim.zip", "h.slim.zip"} {
		if _, err := os.Stat(filepath.Join(root, name)); err != nil {
			t.Error(err)
		}
	}
	if _, err := os.Stat(filepath.Join(root, slimFolder)); err == nil {
		t.Error("a slim folder was made")
	}

	// Elsewhere, a folder's copies still go in its slim/ folder, and its
	// slim copies are skipped there too.
	other := t.TempDir()
	writeFiles(t, other, map[string]string{"g.apk": facesApp(t)})
	t.Chdir(other)
	if out, code := slimOut(); code != 0 || !strings.HasSuffix(out, " -> "+filepath.Join(other, slimFolder, "g.slim.zip")+": 0.0 MB OK\n") {
		t.Errorf("elsewhere: %d\n%s", code, out)
	}

	// A fix file goes beside the copy too, by its name.
	dir, pkg := fixGame(t, t.TempDir())
	writeFix(t, pkg, `[{"id": "W:Start#0", "en": "`+fp("Hello, Bob.")+`", "text": "Hallo again, Bob."}]`)
	t.Setenv("STORY_DIR", dir)
	t.Chdir(dir)
	if out, code := slimOut("game.apk"); code != 0 || !strings.HasSuffix(out, " MB OK, 1 fix file copied\n") {
		t.Fatalf("fix: %d\n%s", code, out)
	}
	if _, err := os.Stat(filepath.Join(dir, "game.slim.zip.fix.cn.json")); err != nil {
		t.Error(err)
	}
}

// TestSlimPreferred: of a package and its slim copy in the stories
// folder, the copy is read, whatever their names' order, stamped or
// named as a copy, and the full package left out with a note naming the
// copy; the story ids are the app's either way.
func TestSlimPreferred(t *testing.T) {
	const app = "org.example.alice"
	full, copy := appAPK(t, app, aliceAssets()), appAPK(t, app, slimAssets())
	for _, c := range []struct {
		files      map[string]string
		read, left string
	}{
		{map[string]string{"game.apk": full, "game.slim.zip": copy}, "game.slim.zip", "game.apk"},                                                     // the full package first by name
		{map[string]string{"org.example.alice.zip": full, "org.example.alice.slim.zip": copy}, "org.example.alice.slim.zip", "org.example.alice.zip"}, // the copy first
		{map[string]string{"b.apk": full, "a.zip": stamped(t, copy)}, "a.zip", "b.apk"},                                                               // a stamped copy, first
		{map[string]string{"a.apk": full, "b.zip": stamped(t, copy)}, "b.zip", "a.apk"},                                                               // and after
		{map[string]string{"a.xapk": zipOf(t, map[string]string{"base.apk": full}), "z.slim.zip": copy}, "z.slim.zip", "a.xapk"},                      // of a zip of split APKs
	} {
		dir := filepath.Join(t.TempDir(), "stories")
		writeFiles(t, dir, c.files)
		ds, notes := droppedIn(dir, nil)
		note := filepath.Join(dir, c.left) + ": left out: " + c.read + " is its slim copy"
		if len(ds) != 1 || filepath.Base(ds[0].path) != c.read || ds[0].id != "alice" || !slices.Equal(notes, []string{note}) {
			t.Errorf("%q: read %+v, notes %q", slices.Sorted(maps.Keys(c.files)), ds, notes)
		}
		var out bytes.Buffer
		checkFiles([]string{"-v", filepath.Join(dir, c.left)}, &out)
		if !strings.Contains(out.String(), note+"\n") {
			t.Errorf("check:\n%s", out.String())
		}
	}

	// Two full packages, or two copies, of one app: the first by name.
	dir := filepath.Join(t.TempDir(), "stories")
	writeFiles(t, dir, map[string]string{"b.apk": full, "a.apk": full, "d.slim.zip": copy, "c.slim.zip": copy})
	if ds, notes := droppedIn(dir, nil); len(ds) != 1 || filepath.Base(ds[0].path) != "c.slim.zip" || len(notes) != 3 ||
		notes[0] != filepath.Join(dir, "a.apk")+": left out: c.slim.zip is its slim copy" ||
		notes[1] != filepath.Join(dir, "b.apk")+": left out: c.slim.zip, of the same app, is read" ||
		notes[2] != filepath.Join(dir, "d.slim.zip")+": left out: it is the same app as c.slim.zip, "+app {
		t.Errorf("both: %+v %q", ds, notes)
	}
	dir = filepath.Join(t.TempDir(), "stories")
	writeFiles(t, dir, map[string]string{"b.apk": full, "a.apk": full})
	if ds, notes := droppedIn(dir, nil); len(ds) != 1 || filepath.Base(ds[0].path) != "a.apk" ||
		!slices.Equal(notes, []string{filepath.Join(dir, "b.apk") + ": left out: it is the same app as a.apk, " + app}) {
		t.Errorf("two full: %+v %q", ds, notes)
	}
}

// TestSlimPreferredOtherVersion: a slim copy made from another version
// of the app than the full package beside it is left out, whatever
// their names, and the full package read; the log warns, and check
// says, to remake the copy. In a game's folder too.
func TestSlimPreferredOtherVersion(t *testing.T) {
	const app = "org.example.alice"
	newer, copy := versionAPK(t, app, 8, aliceAssets()), versionAPK(t, app, 7, slimAssets())
	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	writeFiles(t, stories, map[string]string{"alice.apk": newer, "alice.slim.zip": copy})
	ds, notes := droppedIn(stories, nil)
	note := filepath.Join(stories, "alice.slim.zip") + ": left out: it is a slim copy of the app at build 7, and alice.apk beside it is at build 8; " + slimRemake
	if len(ds) != 1 || filepath.Base(ds[0].path) != "alice.apk" || !slices.Equal(notes, []string{note}) {
		t.Errorf("read %+v, notes %q", ds, notes)
	}
	r.restart(nil)
	logged := "alice.slim.zip: left out: it is a slim copy of the app at build 7, and alice.apk beside it is at build 8; " + slimRemake
	if got := r.s.stories["alice_en"]; got == nil || got.Title != "Alice at the Gate" || strings.Count(r.logs.String(), logged) != 1 {
		t.Errorf("log:\n%s", r.logs)
	}
	if out, _ := checkOut("-q", filepath.Join(stories, "alice.slim.zip")); !strings.Contains(out, note) {
		t.Errorf("check -q:\n%s", out)
	}

	// The same version: the copy, though its manifest gives a version name too.
	same := filepath.Join(t.TempDir(), "stories")
	writeFiles(t, same, map[string]string{"alice.apk": versionAPK(t, app, 7, aliceAssets()), "alice.slim.zip": copy})
	if ds, _ := droppedIn(same, nil); len(ds) != 1 || filepath.Base(ds[0].path) != "alice.slim.zip" {
		t.Errorf("same version: %+v", ds)
	}

	// A game's folder: the copy, before its full package by name, is read
	// when of the same version, else the full package.
	for _, c := range []struct {
		full, read string
		note       string
	}{
		{versionAPK(t, app, 7, aliceAssets()), "game.slim.zip", "game.apk: left out: game.slim.zip is its slim copy"},
		{newer, "game.apk", "game.slim.zip: left out: it is a slim copy of the app at build 7, and game.apk beside it is at build 8; " + slimRemake},
	} {
		dir := filepath.Join(t.TempDir(), "mygame")
		writeFiles(t, dir, map[string]string{"game.apk": c.full, "game.slim.zip": copy})
		vs, notes := scanFolder(dir)
		if len(vs) != 3 || filepath.Base(vs[0].archive) != c.read || !strings.HasPrefix(vs[0].id, "mygame") ||
			!slices.Contains(notes, filepath.Join(dir, c.note)) {
			t.Errorf("folder, %s: %d variants, notes %q", c.read, len(vs), notes)
		}
	}
}

// TestSlimPreferredSaves: a slim copy put beside a package in the
// stories folder is read in its place, by the same story ids, as both
// are of the app, so a play begun on the full package goes on.
func TestSlimPreferredSaves(t *testing.T) {
	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	writeFiles(t, stories, map[string]string{"game.apk": appAPK(t, "org.example.alice", aliceAssets())})
	want := []string{"alice", "alice_de", "alice_en"}
	r.restart(nil)
	if got := storyIDs(r); !slices.Equal(got, want) {
		t.Fatalf("ids %q\n%s", got, r.logs)
	}
	r.story("alice_en", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	if r.chatState(aliceDM).Play == nil {
		t.Fatal("no play")
	}
	writeFiles(t, stories, map[string]string{"game.slim.zip": appAPK(t, "org.example.alice", slimAssets())})
	r.restart(nil)
	if got := storyIDs(r); !slices.Equal(got, want) || r.s.stories["alice_en"].Title != "Alice at the Gate, slim" || r.chatState(aliceDM).Play == nil {
		t.Errorf("with the copy: ids %q\n%s", got, r.logs)
	}
}

// TestSlimStemClash: of two packages of other apps whose copies would
// have one name, g.apk and g.zip, slim given their folder slims g.apk
// and tells why g.zip is not slimmed; g.zip slimmed alone does not
// replace g.apk's copy, unless -o names it; g.apk slimmed again
// replaces its own.
func TestSlimStemClash(t *testing.T) {
	root := filepath.Join(t.TempDir(), "stories")
	writeFiles(t, root, map[string]string{"g.apk": appAPK(t, "org.example.bob", aliceAssets()), "g.zip": appAPK(t, "org.example.alice", slimAssets())})
	t.Setenv("STORY_DIR", "")
	t.Chdir(root)
	copied := filepath.Join(root, "g.slim.zip")
	out, code := slimOut()
	if code != 1 || strings.Count(out, " MB OK\n") != 1 || !strings.Contains(out, "g.zip: 0.0 MB Error: \"not written: g.apk's copy is also g.slim.zip; slim it alone, naming its copy with -o OUT\"\n") {
		t.Errorf("folder: %d\n%s", code, out)
	}
	if app := readApp(copied); app != "org.example.bob" {
		t.Errorf("g.slim.zip is of %q", app)
	}
	if out, code := slimOut("g.zip"); code != 1 || !strings.Contains(out, copied+": not written, as it is there, and not a copy of the same app; name it with -o OUT to replace it") {
		t.Errorf("g.zip alone: %d\n%s", code, out)
	}
	if app := readApp(copied); app != "org.example.bob" {
		t.Errorf("g.slim.zip is of %q, after g.zip alone", app)
	}
	if out, code := slimOut("g.apk"); code != 0 {
		t.Errorf("g.apk again: %d\n%s", code, out)
	}
	if out, code := slimOut("g.zip", "-o", "g.slim.zip"); code != 0 || readApp(copied) != "org.example.alice" {
		t.Errorf("-o: %d\n%s", code, out)
	}
}

// TestSlimCopyNotSlimmed: a slim copy named alone, though not named as
// one, is not slimmed: its full package is.
func TestSlimCopyNotSlimmed(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"a.zip": stamped(t, appAPK(t, "org.example.alice", aliceAssets()))})
	t.Chdir(dir)
	if out, code := slimOut("a.zip"); code != 1 || !strings.Contains(out, "is a slim copy: slim its full package") {
		t.Errorf("%d\n%s", code, out)
	}
	if _, err := os.Stat(filepath.Join(dir, slimFolder)); err == nil {
		t.Error("a slim folder was made")
	}
}

// TestSlimPreferredStale: a slim copy from an older storyengine, with no
// list of what it left out, is left out to be remade, as one of another
// version is, and the full package read; one with its list is read.
func TestSlimPreferredStale(t *testing.T) {
	const app = "org.example.alice"
	full := appAPK(t, app, aliceAssets())
	older := string(restamp(t, []byte(stamped(t, appAPK(t, app, slimAssets()))), slimStampPrefix+"0"))
	dir := filepath.Join(t.TempDir(), "stories")
	writeFiles(t, dir, map[string]string{"game.apk": full, "game.slim.zip": older})
	note := filepath.Join(dir, "game.slim.zip") + ": left out: it is a " + slimStaleText
	if ds, notes := droppedIn(dir, nil); len(ds) != 1 || filepath.Base(ds[0].path) != "game.apk" || !slices.Equal(notes, []string{note}) {
		t.Errorf("read %+v, notes %q", ds, notes)
	}
	game := filepath.Join(t.TempDir(), "mygame")
	writeFiles(t, game, map[string]string{"game.apk": full, "game.slim.zip": older})
	if vs, notes := scanFolder(game); len(vs) == 0 || filepath.Base(vs[0].archive) != "game.apk" ||
		!slices.Contains(notes, filepath.Join(game, "game.slim.zip")+": left out: it is a "+slimStaleText) {
		t.Errorf("folder: %d variants, notes %q", len(vs), notes)
	}
}
