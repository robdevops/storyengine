package main

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/storyengine/internal/axml/axmltest"
)

// zipOf is a zip of files, by name.
func zipOf(t *testing.T, files map[string]string) string {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, name := range slices.Sorted(maps.Keys(files)) {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(files[name]))
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// aliceAssets is a game's assets/: a Twee story in English and German,
// one with no language, and files that are no story.
func aliceAssets() map[string]string {
	return map[string]string{
		"StoryData_en.txt": gameStory("Alice at the Gate", "Hello, Bob here."),
		"StoryData_de.txt": gameStory("Alice am Tor", "Hallo, hier ist Bob."),
		"StoryData.txt":    "\ufeff" + gameStory("Alice at the Gate", "Hello, the old Bob here."),
		"licence.txt":      "Alice and Bob's licence.\n",
		"strings_en.xml":   "<resources/>",
	}
}

// apkOf is an APK holding assets, by name under assets/, and some other
// files, as an app's has.
func apkOf(t *testing.T, assets map[string]string) string {
	files := map[string]string{"classes.dex": "dex", "res/raw/tune.ogg": "ogg", "assets/fonts/a.ttf": "ttf"}
	for name, src := range assets {
		files["assets/"+name] = src
	}
	return zipOf(t, files)
}

// splitZip is a zip of split APKs: base.apk with assets, and a config
// APK with none.
func splitZip(t *testing.T, assets map[string]string) string {
	return zipOf(t, map[string]string{"base.apk": apkOf(t, assets), "config.en.apk": zipOf(t, map[string]string{"res/values/x.xml": "x"})})
}

// storyIDs is the ids of r's stories, but its test story.
func storyIDs(r *rig) []string {
	return slices.DeleteFunc(slices.Sorted(maps.Keys(r.s.stories)), func(id string) bool { return id == "test" })
}

// TestPackageSplitZip: a zip of split APKs in a game's folder is read as
// if its assets had been copied into the folder: the same ids, a .txt
// with no passage left out without a note.
func TestPackageSplitZip(t *testing.T) {
	r := newRig(t, nil)
	dir := filepath.Join(r.dir, "stories", "alice")
	writeFiles(t, dir, map[string]string{"game.zip": splitZip(t, aliceAssets())})
	r.restart(nil)
	if got := storyIDs(r); !slices.Equal(got, []string{"alice", "alice_de", "alice_en"}) {
		t.Fatalf("ids %q\n%s", got, r.logs)
	}
	if got := r.s.stories["alice_de"].Title; got != "Alice at the Gate" {
		t.Errorf("alice_de's title %q", got)
	}
	if strings.Contains(r.logs.String(), "left out") {
		t.Errorf("log:\n%s", r.logs)
	}
	r.story("alice_en", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) == 0 || !strings.HasPrefix(p[0], "Hello, Bob here.") {
		t.Errorf("played %q", p)
	}
}

// TestPackageWaypoints: an .apk of a waypoints game gives a story in each
// language, with its strings file.
func TestPackageWaypoints(t *testing.T) {
	r := newRig(t, nil)
	dir := filepath.Join(r.dir, "stories", "bob")
	writeFiles(t, dir, map[string]string{
		"bob.apk": apkOf(t, map[string]string{
			"waypoints_en.json":  gardenWaypoints("Hello from Alice.", "Bob is out.", "Back soon.", "I'm back.", "Staying.", "Alice waits on.", "Once more.", "Bye."),
			"categories_en.json": gardenCategories,
			"strings_en.json":    `{"story_bob_is_busy": "[Bob is busy]"}`,
			"engine.js":          "js",
			"notes.txt":          "Bob's notes.\n",
		}),
	})
	r.restart(nil)
	if got := storyIDs(r); !slices.Equal(got, []string{"bob_en"}) {
		t.Fatalf("ids %q\n%s", got, r.logs)
	}
	st := r.s.stories["bob_en"]
	if st.Title != "bob" || st.Busy == nil {
		t.Errorf("bob_en: title %q, busy %v", st.Title, st.Busy)
	}
}

// TestPackageForms: a package is also an .xapk whose app is not named
// base.apk, or the unzipped base.apk with its configs.
func TestPackageForms(t *testing.T) {
	root := t.TempDir()
	assets := map[string]string{"StoryData_en.txt": gameStory("Alice", "Hi, Bob.")}
	writeFiles(t, filepath.Join(root, "xapk"), map[string]string{"alice.xapk": zipOf(t, map[string]string{
		"manifest.json": "{}", "config.en.apk": zipOf(t, nil), "com.example.alice.apk": apkOf(t, assets), "icon.png": "png",
	})})
	writeFiles(t, filepath.Join(root, "split"), map[string]string{"base.apk": apkOf(t, assets), "config.de.apk": zipOf(t, nil)})
	for _, form := range []string{"xapk", "split"} {
		vs, notes := scanFolder(filepath.Join(root, form))
		if len(vs) != 1 || vs[0].id != form+"_en" || len(notes) != 0 {
			t.Errorf("%s: %+v, notes %q", form, vs, notes)
			continue
		}
		if st, err := readVariant(vs[0]); err != nil || st.Title != "Alice" {
			t.Errorf("%s: %v", form, err)
		}
	}
}

// TestPackageOwnFiles: a game's folder is read from its package, and
// story files beside it are left out, with a note; of two packages, the
// first by name is read, but a base.apk first.
func TestPackageOwnFiles(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "alice")
	writeFiles(t, dir, map[string]string{"Story_fr.txt": gameStory("Alice", "Salut."), "game.zip": splitZip(t, aliceAssets())})
	vs, notes := scanFolder(dir)
	if len(vs) != 3 || slices.ContainsFunc(vs, func(v variant) bool { return v.id == "alice_fr" }) || len(notes) != 1 ||
		notes[0] != filepath.Join(dir, "Story_fr.txt")+": ignored, as the folder's story is its game, game.zip; put a story of your own in a folder of its own" {
		t.Errorf("%d variants, notes %q", len(vs), notes)
	}
	os.Remove(filepath.Join(dir, "Story_fr.txt"))
	writeFiles(t, dir, map[string]string{"other.apk": apkOf(t, nil)})
	vs, notes = scanFolder(dir)
	if len(vs) != 3 || len(notes) != 1 || notes[0] != filepath.Join(dir, "other.apk")+": ignored, as the folder's package is game.zip" {
		t.Errorf("%d variants, notes %q", len(vs), notes)
	}
	dir = filepath.Join(root, "bob") // an unzipped split set: base.apk before any other
	writeFiles(t, dir, map[string]string{"base.apk": apkOf(t, aliceAssets()), "a.apk": apkOf(t, nil), "config.de.apk": zipOf(t, nil)})
	vs, notes = scanFolder(dir)
	if len(vs) != 3 || len(notes) != 1 || notes[0] != filepath.Join(dir, "a.apk")+": ignored, as the folder's package is base.apk" {
		t.Errorf("%d variants, notes %q", len(vs), notes)
	}
}

// TestPackageCheck: storyengine check takes a package, the folder it is
// in, and says why a package can't be read.
func TestPackageCheck(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "alice")
	writeFiles(t, dir, map[string]string{"game.zip": splitZip(t, aliceAssets())})
	label := filepath.Join(dir, "game.zip", "assets")
	for _, arg := range []string{dir, filepath.Join(dir, "game.zip")} {
		var out bytes.Buffer
		if code := checkFiles([]string{"-v", arg}, &out); code != 0 || strings.Count(out.String(), ": ok,") != 3 ||
			!strings.Contains(out.String(), filepath.Join(label, "StoryData_en.txt")+": ok, 4 passages, 1 endings") {
			t.Errorf("%s: %d\n%s", arg, code, out.String())
		}
	}

	writeFiles(t, root, map[string]string{
		"bad.apk":   "not a zip",
		"empty.zip": zipOf(t, map[string]string{"readme.md": "Alice"}),
		"big.apk":   apkOf(t, map[string]string{"StoryData_en.txt": gameStory("Alice", strings.Repeat("Bob. ", 1<<18))}),
	})
	defer func(n uint64) { maxEntry = n }(maxEntry)
	maxEntry = 1 << 20
	var out bytes.Buffer
	for name, want := range map[string]string{
		"bad.apk":   "bad.apk: can't be read as a package: zip: not a valid zip file\n",
		"empty.zip": "empty.zip: no assets/ in it, and no base.apk or other .apk with one\n",
		"big.apk":   "big.apk: assets/StoryData_en.txt is 2 MB, over the 1 MB limit\n",
	} {
		out.Reset()
		path := filepath.Join(root, name)
		if code := checkFiles([]string{"-v", path}, &out); code != 1 || out.String() != filepath.Join(root, want)+path+": no story in it\n" {
			t.Errorf("%s: %d\n%s", name, code, out.String())
		}
	}
}

// TestPackageLooseSaves: a story played from a game's story file in the
// stories folder is a story of its own: once its game's package is in a
// folder in its place, the package's story starts afresh, and the saves
// stay with the file's id.
func TestPackageLooseSaves(t *testing.T) {
	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	writeFiles(t, stories, map[string]string{"StoryData_en.txt": gameStory("Alice", "Hello, Bob here.")})
	r.restart(nil)
	r.story("storydata_en", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	r.pick("2", aliceDM, alice)
	r.clock.advance(time.Minute)
	r.posts()

	os.Remove(filepath.Join(stories, "StoryData_en.txt"))
	writeFiles(t, filepath.Join(stories, "alice"), map[string]string{"game.zip": splitZip(t, map[string]string{"StoryData_en.txt": gameStory("Alice", "Hello, Bob here.")})})
	r.restart(nil)
	if c := r.chatState(aliceDM); c.Found["alice_en"] != nil || !slices.Equal(c.Found["storydata_en"], []string{"Bye"}) {
		t.Fatalf("after the move: %+v\n%s", c.Found, r.logs)
	}
}

// TestPackageCheckIgnored: check of a package the folder's story is not
// read from says why, and check of one it is read from names clashes
// beside the folder.
func TestPackageCheckIgnored(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "alice")
	writeFiles(t, root, map[string]string{"alice_en.twee": gameStory("Alice", "Hi.")})
	writeFiles(t, dir, map[string]string{"game.zip": splitZip(t, aliceAssets()), "zz.zip": splitZip(t, aliceAssets())})
	var out bytes.Buffer
	zz := filepath.Join(dir, "zz.zip")
	if code := checkFiles([]string{"-v", zz}, &out); code != 1 || out.String() != zz+": ignored, as the folder's package is game.zip\n"+zz+": no story in it\n" {
		t.Errorf("zz.zip: %d\n%s", code, out.String())
	}
	out.Reset()
	checkFiles([]string{"-v", filepath.Join(dir, "game.zip")}, &out)
	if want := "StoryData_en.txt: left out: alice_en.twee, beside the folder, is story alice_en too\n"; !strings.Contains(out.String(), want) {
		t.Errorf("game.zip: no clash\n%s", out.String())
	}
	writeFiles(t, dir, map[string]string{"Story_fr.txt": gameStory("Alice", "Salut.")})
	out.Reset()
	fr := filepath.Join(dir, "Story_fr.txt")
	if code := checkFiles([]string{"-v", fr}, &out); code != 0 || !strings.HasPrefix(out.String(), fr+": ignored, as the folder's story is its game, game.zip; put a story of your own in a folder of its own\n"+fr+": ok,") {
		t.Errorf("a story file beside the game: %d\n%s", code, out.String())
	}
}

// TestPackageChoice: a folder's packages are tried in turn until one has
// a story, hidden files are none, and config.apk is an app's name, not a
// split's.
func TestPackageChoice(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "alice")
	writeFiles(t, dir, map[string]string{
		"._game.zip": "AppleDouble",
		"backup.zip": zipOf(t, map[string]string{"notes.txt": "x"}),
		"game.zip":   splitZip(t, aliceAssets()),
		"zz.apk":     apkOf(t, aliceAssets()),
	})
	vs, notes := scanFolder(dir)
	if want := []string{
		filepath.Join(dir, "backup.zip") + ": no assets/ in it, and no base.apk or other .apk with one",
		filepath.Join(dir, "zz.apk") + ": ignored, as the folder's package is game.zip",
	}; len(vs) != 3 || !slices.Equal(notes, want) {
		t.Errorf("%d variants, notes %q", len(vs), notes)
	}
	if !isPackage("config.apk") || isPackage("config.en.apk") || isPackage("split_config.arm64_v8a.apk") {
		t.Error("isPackage")
	}
}

// TestPackageBundle: a bundle's .apks, its app in splits/base-master.apk,
// is read.
func TestPackageBundle(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "alice")
	writeFiles(t, dir, map[string]string{"alice.apks": zipOf(t, map[string]string{
		"toc.pb": "toc", "splits/base-master.apk": apkOf(t, aliceAssets()), "splits/base-en.apk": zipOf(t, nil),
	})})
	if vs, notes := scanFolder(dir); len(vs) != 3 || len(notes) != 0 {
		t.Errorf("%+v, notes %q", vs, notes)
	}
}

// TestPackageNoStory: a package with no story files is noted, so the log
// says so at startup.
func TestPackageNoStory(t *testing.T) {
	r := newRig(t, nil)
	writeFiles(t, filepath.Join(r.dir, "stories", "bob"), map[string]string{"bob.apk": apkOf(t, map[string]string{"readme.txt": "Bob's notes."})})
	r.restart(nil)
	if !strings.Contains(r.logs.String(), `story folder "bob": 1 package note; run storyengine check -v`) {
		t.Errorf("log:\n%s", r.logs)
	}
	var out bytes.Buffer
	apk := filepath.Join(r.dir, "stories", "bob", "bob.apk")
	if checkFiles([]string{"-v", apk}, &out); !strings.HasPrefix(out.String(), apk+": no story files in its assets/\n") {
		t.Errorf("check:\n%s", out.String())
	}
}

// TestPackageLimits: a story file over the limit in a nested APK is named
// with the APK, the story files are limited in all too, and a compression
// method zip can't read is named. A Twee story's code is limited apart:
// code past the limit is left out; a waypoints story's isn't read.
func TestPackageLimits(t *testing.T) {
	root := t.TempDir()
	big := gameStory("Alice", strings.Repeat("Bob. ", 1<<18))
	writeFiles(t, root, map[string]string{
		"nested.zip": splitZip(t, map[string]string{"StoryData_en.txt": big}),
		"two.apk":    apkOf(t, map[string]string{"StoryData_en.txt": big, "StoryData_de.txt": big}),
		"code.apk":   zipOf(t, map[string]string{"assets/StoryData_en.txt": big, "classes.dex": big, "classes2.dex": big}),
		"wp.apk":     zipOf(t, map[string]string{"assets/waypoints_en.json": "[]", "classes.dex": "dex\n"}),
	})
	defer func(n, e uint64) { maxNested, maxEntry = n, e }(maxNested, maxEntry)
	maxNested, maxEntry = 2<<20, 1<<20
	if _, _, _, err := readPackage(filepath.Join(root, "nested.zip")); err == nil || err.Error() != "base.apk: assets/StoryData_en.txt is 2 MB, over the 1 MB limit" {
		t.Errorf("nested: %v", err)
	}
	maxEntry = 2 << 20
	if _, _, _, err := readPackage(filepath.Join(root, "two.apk")); err == nil || err.Error() != "its story files are over 2 MB in all" {
		t.Errorf("in all: %v", err)
	}
	if _, code, _, err := readPackage(filepath.Join(root, "code.apk")); err != nil || len(code) != 1 {
		t.Errorf("code: %d files, %v", len(code), err)
	}
	if _, code, _, err := readPackage(filepath.Join(root, "wp.apk")); err != nil || code != nil {
		t.Errorf("a waypoints story's code: %d files, %v", len(code), err)
	}

	const method = 0x7a51 // a method nothing reads
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	z.RegisterCompressor(method, func(w io.Writer) (io.WriteCloser, error) { return nopCloser{w}, nil })
	w, err := z.CreateHeader(&zip.FileHeader{Name: "assets/StoryData_en.txt", Method: method})
	if err != nil {
		t.Fatal(err)
	}
	w.Write([]byte(gameStory("Alice", "Hi.")))
	z.Close()
	writeFiles(t, root, map[string]string{"odd.apk": b.String()})
	if _, _, _, err := readPackage(filepath.Join(root, "odd.apk")); err == nil || err.Error() != fmt.Sprintf("assets/StoryData_en.txt: unsupported compression method %d", method) {
		t.Errorf("method: %v", err)
	}
}

// nopCloser is a writer with a Close that does nothing.
type nopCloser struct{ io.Writer }

func (nopCloser) Close() error { return nil }

// TestPackageHugeJSON: a story app holding a JSON asset two folders deep
// whose header says 300 MB loads as one without it, with no note of its
// size, and only its first bytes are read, to see that it is no ink part.
func TestPackageHugeJSON(t *testing.T) {
	files := map[string]string{
		"AndroidManifest.xml":     string(axmltest.Manifest("org.example.alice", true, false)),
		"classes.dex":             "dex",
		"assets/StoryData_en.txt": gameStory("Alice", "Hello."),
	}
	plain := filepath.Join(t.TempDir(), "alice")
	writeFiles(t, plain, map[string]string{"alice.apk": zipOf(t, files)})
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, name := range slices.Sorted(maps.Keys(files)) {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(files[name]))
	}
	var body bytes.Buffer
	fw, _ := flate.NewWriter(&body, flate.BestCompression)
	fw.Write([]byte(`{"spots": [` + strings.Repeat(`1, `, 1000) + `1]}`))
	fw.Close()
	w, err := z.CreateRaw(&zip.FileHeader{Name: "assets/data/big/huge.json", Method: zip.Deflate,
		CompressedSize64: uint64(body.Len()), UncompressedSize64: 300 << 20})
	if err != nil {
		t.Fatal(err)
	}
	w.Write(body.Bytes())
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	huge := filepath.Join(t.TempDir(), "alice")
	writeFiles(t, huge, map[string]string{"alice.apk": b.String()})

	sniffed := map[string]int{}
	sniffHook = func(entry string, n int) { sniffed[entry] += n }
	defer func() { sniffHook = nil }()
	want, wantNotes := scanFolder(plain)
	got, gotNotes := scanFolder(huge)
	if len(want) != 1 || len(got) != 1 || got[0].id != want[0].id || got[0].title != want[0].title || strings.TrimPrefix(got[0].file(), huge) != strings.TrimPrefix(want[0].file(), plain) {
		t.Fatalf("variants %+v, want %+v", got, want)
	}
	if !slices.Equal(gotNotes, wantNotes) {
		t.Errorf("notes %q, want %q", gotNotes, wantNotes)
	}
	for _, n := range gotNotes {
		if strings.Contains(n, "MB") {
			t.Errorf("note %q", n)
		}
	}
	if n, ok := sniffed["assets/data/big/huge.json"]; !ok || n > inkSniff {
		t.Errorf("sniffed %v", sniffed)
	}
	st, err := readVariant(got[0])
	if err != nil || st.Title != "Alice" {
		t.Fatalf("read: %v", err)
	}
}

// TestPackageSplitInk: a zip of split APKs whose base.apk, stored or
// compressed, holds no Unity build is read as before, by its assets: the
// same stories, with their app, none of them Unity's, and its base.apk
// only listed to tell, neither inflated to a file nor kept open.
func TestPackageSplitInk(t *testing.T) {
	for _, stored := range []bool{false, true} {
		t.Run(fmt.Sprint("stored ", stored), func(t *testing.T) {
			dir := t.TempDir()
			pkg := filepath.Join(dir, "game.zip")
			writeFiles(t, dir, map[string]string{"game.zip": splitPackage(t, map[string]string{"assets/StoryData_en.txt": gameStory("Alice", "Hello, Bob here."), "assets/StoryData_de.txt": gameStory("Alice", "Hallo, Bob.")}, stored)})
			before := apkInflations.Load()
			if d := unityZipData(pkg); d != "" {
				t.Errorf("a Unity build at %q", d)
			}
			vs, notes := scanPackage(pkg, "alice")
			if got := ids(vs); !slices.Equal(got, []string{"alice_de", "alice_en"}) || len(notes) > 0 {
				t.Fatalf("ids %v, notes %q", got, notes)
			}
			for _, v := range vs {
				if v.readerEngine() == unityEngine || v.app == nil || v.archive != pkg {
					t.Errorf("%s: %+v", v.id, v)
				}
			}
			if packageKey(vs, readerCacheRevisions) == "" {
				t.Error("no key")
			}
			if n := apkInflations.Load() - before; n != 0 || sharedOf(pkg) != nil {
				t.Errorf("%d inflations, shared %v", n, sharedOf(pkg) != nil)
			}
		})
	}
}
