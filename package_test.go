package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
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
// with no passage left out without a note, and add-ons beside it, named
// after the file or after the id.
func TestPackageSplitZip(t *testing.T) {
	r := newRig(t, nil)
	dir := filepath.Join(r.dir, "stories", "alice")
	writeFiles(t, dir, map[string]string{
		"game.zip":              splitZip(t, aliceAssets()),
		"StoryData_en.add.twee": ":: StoryEndings\n[[Home|Bye]]\n",
		"alice_de.add.twee":     ":: StoryEndings\n[[Daheim|Bye]]\n",
	})
	r.restart(nil)
	if got := storyIDs(r); !slices.Equal(got, []string{"alice", "alice_de", "alice_en"}) {
		t.Fatalf("ids %q\n%s", got, r.logs)
	}
	if e, _ := r.s.stories["alice_en"].Ending("Bye"); e.Text != "Home" {
		t.Errorf("alice_en ending %q", e.Text)
	}
	if e, _ := r.s.stories["alice_de"].Ending("Bye"); e.Text != "Daheim" {
		t.Errorf("alice_de ending %q", e.Text)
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

// TestPackageSameAsCopied: a package gives the stories its assets give
// copied into a folder by hand.
func TestPackageSameAsCopied(t *testing.T) {
	root := t.TempDir()
	assets := aliceAssets()
	delete(assets, "licence.txt") // copied by hand, only the story files
	delete(assets, "strings_en.xml")
	writeFiles(t, filepath.Join(root, "copied", "alice"), assets)
	writeFiles(t, filepath.Join(root, "package", "alice"), map[string]string{"alice.apk": apkOf(t, aliceAssets())})
	for _, dir := range []string{"copied", "package"} {
		writeFiles(t, filepath.Join(root, dir, "alice"), map[string]string{"StoryData_en.add.twee": ":: StoryEndings\n[[Home|Bye]]\n"})
	}
	copied, notes := scanFolder(filepath.Join(root, "copied", "alice"))
	pkg, pnotes := scanFolder(filepath.Join(root, "package", "alice"))
	if len(copied) != 3 || len(pkg) != len(copied) || len(notes)+len(pnotes) != 0 {
		t.Fatalf("variants %d and %d, notes %q %q", len(copied), len(pkg), notes, pnotes)
	}
	for i, v := range copied {
		p := pkg[i]
		a, err := readVariant(v)
		if err != nil {
			t.Fatal(err)
		}
		b, err := readVariant(p)
		if err != nil {
			t.Fatal(err)
		}
		if v.id != p.id || v.old != p.old || a.Title != b.Title || !slices.Equal(a.Order, b.Order) || !slices.Equal(a.Endings(), b.Endings()) {
			t.Errorf("%s: %+v\nand %+v", v.id, v, p)
		}
		if want := filepath.Join(root, "package", "alice", "alice.apk", "assets", filepath.Base(v.twee)); p.twee != want {
			t.Errorf("%s: label %q", p.id, p.twee)
		}
	}
}

// TestPackageWaypoints: an .apk of a waypoints game gives a story in each
// language, with its strings file and its add-on, named after its id.
func TestPackageWaypoints(t *testing.T) {
	r := newRig(t, nil)
	dir := filepath.Join(r.dir, "stories", "bob")
	writeFiles(t, dir, map[string]string{
		"bob.apk": apkOf(t, map[string]string{
			"waypoints_en.json":  gardenWaypoints("Hello from Alice.", "Bob is out.", "Back soon.", "I'm back.", "Staying.", "Still here.", "Third time.", "Bye."),
			"categories_en.json": gardenCategories,
			"strings_en.json":    `{"story_bob_is_busy": "[Bob is busy]"}`,
			"engine.js":          "js",
			"notes.txt":          "Bob's notes.\n",
		}),
		"bob_en.add.twee": ":: StoryEndings\n[[Home|Bye]]\n",
	})
	r.restart(nil)
	if got := storyIDs(r); !slices.Equal(got, []string{"bob_en"}) {
		t.Fatalf("ids %q\n%s", got, r.logs)
	}
	st := r.s.stories["bob_en"]
	if e, _ := st.Ending("Bye"); st.Title != "bob" || st.Busy == nil || e.Text != "Home" {
		t.Errorf("bob_en: title %q, busy %v, ending %q", st.Title, st.Busy, e.Text)
	}
}

// TestPackageForms: a package is also an .xapk whose app is not named
// base.apk, the unzipped base.apk with its configs, or the app unpacked,
// a folder with assets/.
func TestPackageForms(t *testing.T) {
	root := t.TempDir()
	assets := map[string]string{"StoryData_en.txt": gameStory("Alice", "Hi, Bob.")}
	writeFiles(t, filepath.Join(root, "xapk"), map[string]string{"alice.xapk": zipOf(t, map[string]string{
		"manifest.json": "{}", "config.en.apk": zipOf(t, nil), "com.example.alice.apk": apkOf(t, assets), "icon.png": "png",
	})})
	writeFiles(t, filepath.Join(root, "split"), map[string]string{"base.apk": apkOf(t, assets), "config.de.apk": zipOf(t, nil)})
	writeFiles(t, filepath.Join(root, "unpacked", "assets"), assets)
	writeFiles(t, filepath.Join(root, "unpacked", "res"), map[string]string{"x.xml": "x"})
	for _, form := range []string{"xapk", "split", "unpacked"} {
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

// TestPackageOwnFiles: a folder's own story files are its story, and its
// package is left out, with a note; of two packages, the first by name is
// read, but a base.apk first.
func TestPackageOwnFiles(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "alice")
	writeFiles(t, dir, map[string]string{"Story_fr.txt": gameStory("Alice", "Salut."), "game.zip": splitZip(t, aliceAssets())})
	vs, notes := scanFolder(dir)
	if len(vs) != 1 || vs[0].id != "alice_fr" || len(notes) != 1 || notes[0] != filepath.Join(dir, "game.zip")+": ignored, as the folder has story files of its own" {
		t.Errorf("%+v, notes %q", vs, notes)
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
// in, or an add-on beside it, and says why a package can't be read.
func TestPackageCheck(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "alice")
	writeFiles(t, dir, map[string]string{"game.zip": splitZip(t, aliceAssets()), "StoryData_en.add.twee": ":: StoryEndings\n[[Home|Bye]]\n"})
	label := filepath.Join(dir, "game.zip", "assets")
	for _, arg := range []string{dir, filepath.Join(dir, "game.zip")} {
		var out bytes.Buffer
		if code := checkFiles([]string{arg}, &out); code != 0 || strings.Count(out.String(), ": ok,") != 3 ||
			!strings.Contains(out.String(), filepath.Join(label, "StoryData_en.txt")+": ok, 5 passages, 1 endings") {
			t.Errorf("%s: %d\n%s", arg, code, out.String())
		}
	}
	var out bytes.Buffer
	if code := checkFiles([]string{filepath.Join(dir, "StoryData_en.add.twee")}, &out); code != 0 || out.String() != filepath.Join(label, "StoryData_en.txt")+": ok, 5 passages, 1 endings\n" {
		t.Errorf("add-on: %d\n%s", code, out.String())
	}

	writeFiles(t, root, map[string]string{
		"bad.apk":   "not a zip",
		"empty.zip": zipOf(t, map[string]string{"readme.md": "Alice"}),
		"big.apk":   apkOf(t, map[string]string{"StoryData_en.txt": gameStory("Alice", strings.Repeat("Bob. ", 1<<18))}),
	})
	defer func(n uint64) { maxEntry = n }(maxEntry)
	maxEntry = 1 << 20
	for name, want := range map[string]string{
		"bad.apk":   "bad.apk: can't be read as a package: zip: not a valid zip file\n",
		"empty.zip": "empty.zip: no assets/ in it, and no base.apk or other .apk with one\n",
		"big.apk":   "big.apk: assets/StoryData_en.txt is 2 MB, over the 1 MB limit\n",
	} {
		out.Reset()
		path := filepath.Join(root, name)
		if code := checkFiles([]string{path}, &out); code != 1 || out.String() != filepath.Join(root, want)+path+": no waypoints_XX.json or Twee story file in it\n" {
			t.Errorf("%s: %d\n%s", name, code, out.String())
		}
	}
}

// TestPackageMovedSaves: a story played from a file in the stories folder
// keeps its saves once its game's package is in a folder in its place.
func TestPackageMovedSaves(t *testing.T) {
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
	if c := r.chatState(aliceDM); !slices.Equal(c.Found["alice_en"], []string{"Bye"}) || c.Found["storydata_en"] != nil {
		t.Fatalf("after the move: %+v\n%s", c.Found, r.logs)
	}
}

// TestPackageTopLevel: a package file in the stories folder itself is
// not read: the log says to put it in a folder of its own.
func TestPackageTopLevel(t *testing.T) {
	r := newRig(t, nil)
	writeFiles(t, filepath.Join(r.dir, "stories"), map[string]string{"alice.zip": splitZip(t, aliceAssets()), "._bob.zip": "AppleDouble"})
	r.restart(nil)
	if got := storyIDs(r); len(got) != 0 || !strings.Contains(r.logs.String(), `story package "alice.zip" ignored: put it in a folder of its own`) ||
		strings.Contains(r.logs.String(), "bob") {
		t.Errorf("ids %q\n%s", got, r.logs)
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
	if code := checkFiles([]string{zz}, &out); code != 1 || out.String() != zz+": ignored, as the folder's package is game.zip\n"+zz+": no waypoints_XX.json or Twee story file in it\n" {
		t.Errorf("zz.zip: %d\n%s", code, out.String())
	}
	out.Reset()
	checkFiles([]string{filepath.Join(dir, "game.zip")}, &out)
	if want := "StoryData_en.txt: left out: alice_en.twee, beside the folder, is story alice_en too\n"; !strings.Contains(out.String(), want) {
		t.Errorf("game.zip: no clash\n%s", out.String())
	}
	writeFiles(t, dir, map[string]string{"Story_fr.txt": gameStory("Alice", "Salut.")})
	out.Reset()
	game := filepath.Join(dir, "game.zip")
	if code := checkFiles([]string{game}, &out); code != 1 || out.String() != game+": ignored, as the folder has story files of its own\n"+game+": no waypoints_XX.json or Twee story file in it\n" {
		t.Errorf("own files: %d\n%s", code, out.String())
	}
}

// TestPackageChoice: a folder's packages are tried in turn until one has
// a story, hidden files are none, an assets/ that is a link is one, and
// config.apk is an app's name, not a split's.
func TestPackageChoice(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "alice")
	writeFiles(t, dir, map[string]string{
		"._game.zip":        "AppleDouble",
		"addons-backup.zip": zipOf(t, map[string]string{"alice_en.add.twee": "x"}),
		"game.zip":          splitZip(t, aliceAssets()),
		"zz.apk":            apkOf(t, aliceAssets()),
	})
	vs, notes := scanFolder(dir)
	if want := []string{
		filepath.Join(dir, "addons-backup.zip") + ": no assets/ in it, and no base.apk or other .apk with one",
		filepath.Join(dir, "zz.apk") + ": ignored, as the folder's package is game.zip",
	}; len(vs) != 3 || !slices.Equal(notes, want) {
		t.Errorf("%d variants, notes %q", len(vs), notes)
	}
	writeFiles(t, filepath.Join(root, "unpacked"), map[string]string{"StoryData_en.txt": gameStory("Alice", "Hi.")})
	dir = filepath.Join(root, "bob")
	writeFiles(t, dir, map[string]string{"a.zip": splitZip(t, aliceAssets())})
	if err := os.Symlink(filepath.Join(root, "unpacked"), filepath.Join(dir, "assets")); err != nil {
		t.Fatal(err)
	}
	vs, notes = scanFolder(dir)
	if len(vs) != 1 || vs[0].id != "bob_en" || !slices.Equal(notes, []string{filepath.Join(dir, "a.zip") + ": ignored, as the folder's package is assets"}) {
		t.Errorf("linked assets/: %+v, notes %q", vs, notes)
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
	if !strings.Contains(r.logs.String(), `story folder "bob": 1 files left out`) {
		t.Errorf("log:\n%s", r.logs)
	}
	var out bytes.Buffer
	apk := filepath.Join(r.dir, "stories", "bob", "bob.apk")
	if checkFiles([]string{apk}, &out); !strings.HasPrefix(out.String(), apk+": no story files in its assets/\n") {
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
	if _, _, err := readPackage(filepath.Join(root, "nested.zip")); err == nil || err.Error() != "base.apk: assets/StoryData_en.txt is 2 MB, over the 1 MB limit" {
		t.Errorf("nested: %v", err)
	}
	maxEntry = 2 << 20
	if _, _, err := readPackage(filepath.Join(root, "two.apk")); err == nil || err.Error() != "its story files are over 2 MB in all" {
		t.Errorf("in all: %v", err)
	}
	if _, code, err := readPackage(filepath.Join(root, "code.apk")); err != nil || len(code) != 1 {
		t.Errorf("code: %d files, %v", len(code), err)
	}
	if _, code, err := readPackage(filepath.Join(root, "wp.apk")); err != nil || code != nil {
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
	if _, _, err := readPackage(filepath.Join(root, "odd.apk")); err == nil || err.Error() != fmt.Sprintf("assets/StoryData_en.txt: unsupported compression method %d", method) {
		t.Errorf("method: %v", err)
	}
}

// nopCloser is a writer with a Close that does nothing.
type nopCloser struct{ io.Writer }

func (nopCloser) Close() error { return nil }
