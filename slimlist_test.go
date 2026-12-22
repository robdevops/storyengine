package main

import (
	"archive/zip"
	"encoding/binary"
	"image"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// listOf is the list of the files left out of the slim copy at path,
// failing t if it holds none.
func listOf(t *testing.T, path string) slimList {
	t.Helper()
	l, ok := slimListOf(path)
	if !ok {
		t.Fatalf("%s: no list of the files left out", path)
	}
	return l
}

// relisted writes to path a zip of files that holds list, as a slim
// copy holds the list of the files left out of it.
func relisted(t *testing.T, path string, files map[string][]byte, list slimList) {
	t.Helper()
	s := map[string]string{}
	for k, v := range files {
		s[k] = string(v)
	}
	if err := os.WriteFile(path, []byte(zipOf(t, s)), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := addSlimList(path, list); err != nil {
		t.Fatal(err)
	}
}

// TestSlimList: a slim copy holds the list of the files slim left out
// of it, before its zip, where no reader sees it: its files are the
// ones kept, it reads and checks the same as the full package, and with
// nothing this storyengine reads left out, nothing is noted.
func TestSlimList(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "faces")
	writeFiles(t, dir, map[string]string{"g.apk": withJunk(t, facesApp(t))})
	pkg := filepath.Join(dir, "g.apk")
	copyPath := filepath.Join(t.TempDir(), "g.slim.zip")
	if out, code := slimOut(pkg, "-o", copyPath); code != 0 {
		t.Fatalf("slim: %d\n%s", code, out)
	}
	full, _ := os.ReadFile(pkg)
	var want []string
	kept := zipNamesOf(t, copyPath)
	for name := range zipFiles(t, full) {
		if !slices.Contains(kept, name) {
			want = append(want, name)
		}
	}
	slices.Sort(want)
	l := listOf(t, copyPath)
	if !slices.Equal(l.Files, want) || l.In != nil {
		t.Errorf("left out %q, want %q", l.Files, want)
	}
	for _, j := range junk {
		if !slices.Contains(l.Files, j) {
			t.Errorf("%s not listed", j)
		}
	}
	b, _ := os.ReadFile(copyPath)
	if !strings.HasPrefix(string(b), slimListMagic) {
		t.Error("no list before the zip")
	}
	sameCheck(t, pkg, copyPath)
	for _, flag := range []string{"-q", "-v"} {
		if out, _ := checkOut(flag, copyPath); strings.Contains(out, "slim copy") {
			t.Errorf("check %s noted:\n%s", flag, out)
		}
	}
	if _, ok := slimListOf(pkg); ok {
		t.Error("the full package has a list")
	}
}

// TestSlimListReaders: every kind of package slim copies, split APKs,
// compiled ink, a map, a zipped Unity build and one in a folder, holds
// its list, which names what was left out and nothing kept, and the
// copy, read with it, plays the same (slim compares it as written).
func TestSlimListReaders(t *testing.T) {
	root := t.TempDir()
	unityKept, unityAll, _ := slimBuildFiles()
	writeTree(t, filepath.Join(root, "build"), unityAll)
	inkDir := filepath.Join(root, "ink")
	writeFiles(t, inkDir, map[string]string{"g.apk": zipOf(t, inkSlimFiles(t))})
	writeFiles(t, filepath.Join(root, "light"), map[string]string{"game.zip": lightPackage(t)})
	writeFiles(t, filepath.Join(root, "garden"), map[string]string{"garden.apk": withJunk(t, planPackage(t, planApp{}))})
	writeTree(t, filepath.Join(root, "unity"), map[string][]byte{"game.zip": zipTree(t, "Garden", unityAll, false)})
	for _, c := range []struct {
		src  string
		left []string // some of the files left out, by their names in the list
	}{
		{filepath.Join(root, "light", "game.zip"), nil},
		{filepath.Join(inkDir, "g.apk"), nil},
		{filepath.Join(root, "garden", "garden.apk"), append([]string{"res/drawable-de/alice_pond.png"}, junk...)},
		{filepath.Join(root, "unity", "game.zip"), []string{"Garden/Alice at the Gate.x86_64", "Garden/" + gardenData + "/boot.config"}},
		{filepath.Join(root, "build"), []string{"UnityPlayer.so", gardenData + "/sharedassets2.resS"}},
	} {
		dest := filepath.Join(t.TempDir(), "c.slim.zip")
		if out, code := slimOut(c.src, "-o", dest); code != 0 {
			t.Fatalf("%s: slim: %d\n%s", c.src, code, out)
		}
		l := listOf(t, dest)
		names := l.Files
		for apk, left := range l.In {
			for _, n := range left {
				names = append(names, apk+"/"+n)
			}
		}
		if len(names) == 0 {
			t.Errorf("%s: nothing listed", c.src)
		}
		for _, n := range c.left {
			if !slices.Contains(names, n) {
				t.Errorf("%s: %s not listed: %q", c.src, n, names)
			}
		}
		for _, n := range zipNamesOf(t, dest) {
			if slices.Contains(l.Files, n) {
				t.Errorf("%s: %s kept and listed", c.src, n)
			}
		}
		if out, _ := checkOut("-q", dest); strings.Contains(out, "slim copy") {
			t.Errorf("%s: noted:\n%s", c.src, out)
		}
	}
	if len(unityKept) == 0 {
		t.Fatal("no build")
	}
}

// TestSlimLeftOutNeeded: a slim copy whose list names files this
// storyengine reads, which the copy is without, is noted, with how many
// by kind, at every level of check and once in the bot's log at
// each load, the cold one and the one from its story cache; another
// copy beside it, without such a file, is not.
func TestSlimLeftOutNeeded(t *testing.T) {
	src := t.TempDir()
	writeFiles(t, src, map[string]string{"alice.apk": withJunk(t, facesApp(t)), "bob.apk": withJunk(t, planPackage(t, planApp{}))})
	good := filepath.Join(t.TempDir(), "bob.slim.zip")
	made := filepath.Join(t.TempDir(), "alice.slim.zip")
	for src, dest := range map[string]string{filepath.Join(src, "alice.apk"): made, filepath.Join(src, "bob.apk"): good} {
		if out, code := slimOut(src, "-o", dest); code != 0 {
			t.Fatalf("slim: %d\n%s", code, out)
		}
	}
	// The copy as one made by a storyengine that left out a speaker's
	// picture and a story file this one reads.
	b, _ := os.ReadFile(made)
	files := zipFiles(t, b)
	const pic, strs = "res/drawable/bo.png", "assets/strings_fr.json"
	if files[pic] == nil {
		t.Fatalf("%s not kept", pic)
	}
	delete(files, pic)
	l := listOf(t, made)
	l.Files = append(l.Files, pic, strs)
	bad := filepath.Join(t.TempDir(), "alice.slim.zip")
	relisted(t, bad, files, l)

	note := bad + ": slim copy left out 2 files this storyengine reads (1 story file, 1 picture); " + slimRemake
	for _, flag := range []string{"-q", "-v", "-vv"} {
		if out, _ := checkOut(flag, bad); strings.Count(out, note) != 1 || strings.Contains(out, slimStaleText) {
			t.Errorf("check %s: want %q\n%s", flag, note, out)
		}
		if out, _ := checkOut(flag, good); strings.Contains(out, "slim copy") {
			t.Errorf("check %s of the other copy:\n%s", flag, out)
		}
	}

	r := newRig(t, nil)
	for name, path := range map[string]string{"alice.slim.zip": bad, "bob.slim.zip": good} {
		data, _ := os.ReadFile(path)
		if err := os.WriteFile(filepath.Join(r.s.cfg.StoryDir, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	logged := "alice.slim.zip: slim copy left out 2 files this storyengine reads (1 story file, 1 picture); " + slimRemake
	for load := 1; load <= 2; load++ {
		if _, err := r.s.reload(); err != nil {
			t.Fatal(err)
		}
		if logs := r.logs.String(); strings.Count(logs, logged) != load || strings.Count(logs, "slim copy") != load {
			t.Fatalf("load %d: log:\n%s", load, logs)
		}
	}
	logs := r.logs.String()
	read := logs[strings.LastIndex(logs, "alice.slim.zip: (1 story)"):]
	if read = read[:strings.Index(read, "\n")+1]; !strings.HasSuffix(read, " (cached)\n") {
		t.Errorf("the second load not from the story cache: log:\n%s", logs)
	}
}

// TestSlimLeftOutUnity: a slim copy of a zipped Unity build whose list
// names a file its story is read from, which the copy is without, is
// noted, as the reading looks for it and doesn't find it.
func TestSlimLeftOutUnity(t *testing.T) {
	_, all, _ := slimBuildFiles()
	root := t.TempDir()
	pkg := filepath.Join(root, "game.zip")
	writeTree(t, root, map[string][]byte{"game.zip": zipTree(t, "Garden", all, false)})
	made := filepath.Join(t.TempDir(), "game.slim.zip")
	if out, code := slimOut(pkg, "-o", made); code != 0 {
		t.Fatalf("slim: %d\n%s", code, out)
	}
	b, _ := os.ReadFile(made)
	files := zipFiles(t, b)
	scene := "Garden/" + gardenData + "/level1"
	if files[scene] == nil {
		t.Fatalf("%s not kept", scene)
	}
	delete(files, scene)
	l := listOf(t, made)
	l.Files = append(l.Files, scene)
	bad := filepath.Join(t.TempDir(), "game.slim.zip")
	relisted(t, bad, files, l)
	note := bad + ": slim copy left out 1 file this storyengine reads (1 story file); " + slimRemake
	if out, _ := checkOut("-q", bad); !strings.Contains(out, note) {
		t.Errorf("check: want %q\n%s", note, out)
	}
	if out, _ := checkOut("-q", made); strings.Contains(out, "slim copy") {
		t.Errorf("check of the copy as made:\n%s", out)
	}
}

// withoutKept is the slim copy at made with gone, a file it kept, taken
// out of it and added to its list, with what its contents tell, as a
// copy made by a storyengine that left gone out would be, written to a
// new file.
func withoutKept(t *testing.T, made, gone string) string {
	t.Helper()
	b, _ := os.ReadFile(made)
	files := zipFiles(t, b)
	if files[gone] == nil {
		t.Fatalf("%s not kept", gone)
	}
	delete(files, gone)
	l := listOf(t, made)
	l.Files = append(l.Files, gone)
	zr, err := zip.OpenReader(made)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name == gone {
			l.noteContents(f)
		}
	}
	bad := filepath.Join(t.TempDir(), filepath.Base(made))
	relisted(t, bad, files, l)
	return bad
}

// playsSame reports whether the packages a and b, slim copies of one
// package, play the same, as slim compares them.
func playsSame(a, b string) bool {
	vs, notes := scanPackage(a, "g")
	want, _ := playPrint(vs, notes, a)
	vs, notes = scanPackage(b, "g")
	got, _ := playPrint(vs, notes, b)
	return printDiff(want, got) == ""
}

// TestSlimLeftOutChosen: of a slim copy of a compiled-ink package and of
// a zipped Unity build, a file that its reading chooses by what is in
// the package, not by name, is noted when the copy is without it and
// its list names it, whenever that changes how the copy plays: an ink
// story's pictures, voice clips and JSON files, which it learns and
// resolves among the package's, and a build's assemblies of code and
// the files that make it a Unity build. The one exception is a Unity
// picture's pixels, looked for only once the picture is shown.
func TestSlimLeftOutChosen(t *testing.T) {
	root := t.TempDir()
	_, unityAll, _ := slimBuildFiles()
	writeFiles(t, filepath.Join(root, "ink"), map[string]string{"g.apk": zipOf(t, inkSlimFiles(t))})
	writeTree(t, filepath.Join(root, "unity"), map[string][]byte{"game.zip": zipTree(t, "Garden", unityAll, false)})
	data := "Garden/" + gardenData + "/"
	for _, c := range []struct {
		src  string
		want []string // kept files that must be noted when left out
	}{
		{filepath.Join(root, "ink", "g.apk"), []string{"assets/x/strings/strings-en.json", "assets/x/pics/sun.xnb", "assets/x/faces/moon.xnb", "assets/x/pics/beach.xnb", "assets/x/audio/en/hello_1.mp3", "assets/x/data/places.json"}},
		{filepath.Join(root, "unity", "game.zip"), []string{data + "Managed/Assembly-CSharp.dll", data + "Managed/UnityEngine.CoreModule.dll", data + "Managed/UnityEngine.UI.dll", data + "globalgamemanagers", data + "level0", data + "level1"}},
	} {
		made := filepath.Join(t.TempDir(), "g.slim.zip")
		if out, code := slimOut(c.src, "-o", made); code != 0 {
			t.Fatalf("%s: slim: %d\n%s", c.src, code, out)
		}
		b, _ := os.ReadFile(made)
		files := zipFiles(t, b)
		for _, gone := range zipNamesOf(t, made) {
			bad := withoutKept(t, made, gone)
			out, _ := checkOut("-q", bad)
			noted := strings.Contains(out, bad+": slim copy left out 1 file this storyengine reads")
			// judged as they were when the copy was made: a Unity
			// picture's pixels, and an ink part, kept by its contents
			asWas := slices.Contains(unityStreamExts, strings.ToLower(filepath.Ext(gone))) || sniffsInk(files[gone])
			if !noted && (slices.Contains(c.want, gone) || !asWas && !playsSame(made, bad)) {
				t.Errorf("%s: %s left out, not noted:\n%s", c.src, gone, out)
			}
		}
		for _, w := range c.want {
			if !slices.Contains(zipNamesOf(t, made), w) {
				t.Errorf("%s: %s not kept", c.src, w)
			}
		}
	}
}

// TestSlimLeftOutNoStory: a slim copy from which this storyengine reads
// no story, as it left out the files the stories are read from, which
// its list names, is noted as one to remake, at every level of check and
// in the bot's log, beside the note that it has none: a story file of an
// APK, and a zip of APKs' main APK.
func TestSlimLeftOutNoStory(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, filepath.Join(root, "a"), map[string]string{"alice.apk": withJunk(t, facesApp(t))})
	writeFiles(t, filepath.Join(root, "b"), map[string]string{"bob.apk": withJunk(t, planPackage(t, planApp{}))})
	writeFiles(t, filepath.Join(root, "c"), map[string]string{"game.zip": lightPackage(t)})
	var bads []string
	for _, c := range []struct{ src, gone string }{
		{filepath.Join(root, "a", "alice.apk"), "assets/waypoints_en.json"},
		{filepath.Join(root, "b", "bob.apk"), "assets/StoryData_en.txt"},
		{filepath.Join(root, "c", "game.zip"), "base.apk"},
	} {
		made := filepath.Join(t.TempDir(), strings.TrimSuffix(filepath.Base(c.src), filepath.Ext(c.src))+".slim.zip")
		if out, code := slimOut(c.src, "-o", made); code != 0 {
			t.Fatalf("%s: slim: %d\n%s", c.src, code, out)
		}
		bad := withoutKept(t, made, c.gone)
		if vs, _ := scanPackage(bad, "g"); len(vs) != 0 {
			t.Fatalf("%s: %d stories without %s", c.src, len(vs), c.gone)
		}
		note := bad + ": slim copy left out 1 file this storyengine reads (1 story file); " + slimRemake
		for _, flag := range []string{"-q", "-v"} {
			if out, _ := checkOut(flag, bad); strings.Count(out, note) != 1 {
				t.Errorf("check %s: want %q\n%s", flag, note, out)
			}
		}
		bads = append(bads, bad)
	}
	r := newRig(t, nil)
	data, _ := os.ReadFile(bads[0])
	if err := os.WriteFile(filepath.Join(r.s.cfg.StoryDir, "alice.slim.zip"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := r.s.reload(); err != nil {
		t.Fatal(err)
	}
	logged := "alice.slim.zip: slim copy left out 1 file this storyengine reads (1 story file); " + slimRemake
	if logs := r.logs.String(); strings.Count(logs, logged) != 1 {
		t.Errorf("log:\n%s", logs)
	}
}

// notTextures are invented .xnb files inkIndexOf leaves out of a
// package's textures, as xnb.Header refuses them, each named as a
// picture the ink story of inkSlimFiles shows: a font's, a texture
// compressed with LZX, and one whose header is broken.
func notTextures() map[string]string {
	const font = "Microsoft.Xna.Framework.Content.SpriteFontReader"
	p := []byte{1, byte(len(font))}
	p = append(p, font...)
	p = append(p, 0, 0, 0, 0, 0, 1)
	p = append(p, make([]byte, 64)...)
	b := []byte("XNBa\x05\x00")
	b = binary.LittleEndian.AppendUint32(b, uint32(10+len(p)))
	lzx := xnbOf(image.NewRGBA(image.Rect(0, 0, 4, 4)))
	lzx[5] |= 0x80
	return map[string]string{
		"assets/x/fonts/sun.xnb":    string(append(b, p...)),
		"assets/x/packed/moon.xnb":  string(lzx),
		"assets/x/broken/beach.xnb": "XNBa\x05\x00\xff\xff\xff\xff",
	}
}

// TestSlimListContents: slim lists, of the files it left out of a
// compiled-ink package, the .xnb files the package's index reads as
// textures and the JSON files findInk can read, and the copy is judged
// with only those: an .xnb file that is no texture, or one that can't be
// read, named as a picture its story shows, and a JSON file too big to
// be read with the parts, are not noted, as nothing the copy is without
// is read; a texture the story shows, left out, still is. A list
// without them, of a copy made before slim wrote them, takes none as
// read.
func TestSlimListContents(t *testing.T) {
	defer func(n uint64) { maxEntry = n }(maxEntry)
	maxEntry = 64 << 10
	files := inkSlimFiles(t)
	maps.Copy(files, notTextures())
	files["assets/x/data/large.json"] = `{"alice": "` + strings.Repeat("b", int(maxEntry)) + `"}`
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"g.apk": zipOf(t, files)})
	made := filepath.Join(t.TempDir(), "g.slim.zip")
	if out, code := slimOut(filepath.Join(dir, "g.apk"), "-o", made); code != 0 {
		t.Fatalf("slim: %d\n%s", code, out)
	}
	l := listOf(t, made)
	for name := range notTextures() {
		if !slices.Contains(l.Files, name) || slices.Contains(l.Textures, name) {
			t.Errorf("%s: listed %v, as a texture %v", name, slices.Contains(l.Files, name), slices.Contains(l.Textures, name))
		}
	}
	if want := []string{"assets/x/pics/unused.xnb"}; !slices.Equal(l.Textures, want) {
		t.Errorf("textures %q, want %q", l.Textures, want)
	}
	if !slices.Contains(l.Files, "assets/x/data/large.json") || slices.Contains(l.JSON, "assets/x/data/large.json") {
		t.Errorf("large.json: listed %q, read %q", l.Files, l.JSON)
	}
	if out, _ := checkOut("-q", made); strings.Contains(out, "slim copy") {
		t.Errorf("noted:\n%s", out)
	}

	split := filepath.Join(dir, "g.zip")
	writeFiles(t, dir, map[string]string{"g.zip": zipOf(t, map[string]string{"base.apk": zipOf(t, files), "config.en.apk": zipOf(t, map[string]string{"res/values/x.xml": "x"})})})
	madeSplit := filepath.Join(t.TempDir(), "g.slim.zip")
	if out, code := slimOut(split, "-o", madeSplit); code != 0 {
		t.Fatalf("slim of a zip of APKs: %d\n%s", code, out)
	}
	if ls := listOf(t, madeSplit); !slices.Equal(ls.Textures, l.Textures) || !slices.Equal(ls.JSON, l.JSON) || !slices.Contains(ls.In["base.apk"], "assets/x/fonts/sun.xnb") {
		t.Errorf("zip of APKs: textures %q, JSON %q, left out of base.apk %q", ls.Textures, ls.JSON, ls.In["base.apk"])
	}
	if out, _ := checkOut("-q", madeSplit); strings.Contains(out, "slim copy") {
		t.Errorf("zip of APKs noted:\n%s", out)
	}

	bad := withoutKept(t, made, "assets/x/pics/sun.xnb")
	note := bad + ": slim copy left out 1 file this storyengine reads (1 picture); " + slimRemake
	if out, _ := checkOut("-q", bad); !strings.Contains(out, note) {
		t.Errorf("want %q\n%s", note, out)
	}
	if l := listOf(t, bad); !slices.Contains(l.Textures, "assets/x/pics/sun.xnb") {
		t.Errorf("not a texture: %q", l.Textures)
	}

	b, _ := os.ReadFile(made)
	l.Textures, l.JSON = nil, nil
	old := filepath.Join(t.TempDir(), "g.slim.zip")
	relisted(t, old, zipFiles(t, b), l)
	if out, _ := checkOut("-q", old); strings.Contains(out, "slim copy") {
		t.Errorf("a list without its contents noted:\n%s", out)
	}
}
