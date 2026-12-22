package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"image"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/axml/axmltest"
	"github.com/robdevops/storyengine/internal/crunch"
	"github.com/robdevops/storyengine/internal/fungus/fungustest"
	"github.com/robdevops/storyengine/internal/i2"
	"github.com/robdevops/storyengine/internal/i2/i2test"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/unitytest"
	"github.com/robdevops/storyengine/story"
)

// slimOut is slim's output for args, and its exit code.
func slimOut(args ...string) (string, int) {
	var out bytes.Buffer
	code := slimPackage(args, &out)
	return out.String(), code
}

// zipFiles is the files of the zip b, by name.
func zipFiles(t *testing.T, b []byte) map[string][]byte {
	t.Helper()
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]byte{}
	for _, f := range z.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		out[f.Name], _ = io.ReadAll(r)
		r.Close()
	}
	return out
}

// zipNamesOf is the names of the files in the zip at path, in order.
func zipNamesOf(t *testing.T, path string) []string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return slices.Sorted(maps.Keys(zipFiles(t, b)))
}

// withJunk is the zip z with the files an app has that no story reads
// added: sounds, a native library, its signature, a picture nothing
// shows, a font and a watch's APK.
func withJunk(t *testing.T, z string) string {
	files := map[string]string{}
	for name, b := range zipFiles(t, []byte(z)) {
		files[name] = string(b)
	}
	maps.Copy(files, map[string]string{
		"res/raw/tune.ogg":         "ogg",
		"assets/music/theme.mp3":   "mp3",
		"lib/arm64-v8a/libgame.so": "so",
		"META-INF/CERT.SF":         "sig",
		"res/drawable/unused.png":  "\x89PNG unused",
		"assets/fonts/a.ttf":       "ttf",
		"res/raw/wear.apk":         zipOf(t, map[string]string{"assets/watch": "watch"}),
	})
	return zipOf(t, files)
}

// junk are the files withJunk adds.
var junk = []string{"res/raw/tune.ogg", "assets/music/theme.mp3", "lib/arm64-v8a/libgame.so", "META-INF/CERT.SF",
	"res/drawable/unused.png", "assets/fonts/a.ttf", "res/raw/wear.apk"}

// sameCheck fails t unless check -v gives the same for the package at
// full and its slim copy at slim, each by its own path.
func sameCheck(t *testing.T, full, slim string) {
	t.Helper()
	a, ca := checkOut("-vv", full)
	b, cb := checkOut("-vv", slim)
	if ca != cb || strings.ReplaceAll(a, full, "PKG") != strings.ReplaceAll(b, slim, "PKG") {
		t.Errorf("check differs: %d %d\n%s\n---\n%s", ca, cb, a, b)
	}
}

// TestSlimFaces: a waypoints game's slim copy keeps its manifest, story
// and string files, code, layouts and the speakers' pictures, and none
// of its sounds, libraries, other pictures or fonts; it is the same
// app, as check -v reads it, and plays the same.
func TestSlimFaces(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "faces")
	writeFiles(t, dir, map[string]string{"g.apk": withJunk(t, facesApp(t))})
	pkg := filepath.Join(dir, "g.apk")
	if err := os.Chmod(pkg, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir) // slim/ in the current folder, as the package is in it
	out, code := slimOut("-v", pkg)
	if code != 0 || !strings.Contains(out, "plays the same: 1 stories") || !strings.Contains(out, "3 pictures") {
		t.Fatalf("slim: %d\n%s", code, out)
	}
	slim := filepath.Join(dir, slimFolder, "g.slim.zip")
	// Let the kernel apply this test process's umask to the parent mode.
	probe, err := os.OpenFile(filepath.Join(filepath.Dir(slim), "mode-probe"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640)
	if err != nil {
		t.Fatal(err)
	}
	mode, err := probe.Stat()
	probe.Close()
	if err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(slim); err != nil || fi.Mode().Perm() != mode.Mode().Perm() {
		t.Fatalf("slim mode: %v %v, want %o", fi, err, mode.Mode().Perm())
	}
	names := zipNamesOf(t, slim)
	want := []string{"assets/categories_en.json", "assets/engine.js", "assets/strings_en.json", "assets/styles.json", "assets/waypoints_en.json",
		"classes.dex", "res/drawable/ab_talking.png", "res/drawable/bo.png", "res/drawable/robot.png", "resources.arsc"}
	if !slices.Equal(names, want) {
		t.Errorf("kept %q", names)
	}
	sameCheck(t, pkg, slim)
	st := readOnly(t, filepath.Join(dir, slimFolder))
	if st.Voices == nil || len(st.Voices.Speakers) != 3 {
		t.Fatalf("slim voices %+v", st.Voices)
	}
	for _, id := range []string{"bob", "robot"} {
		if b, err := st.Voices.Open(st.Voices.Speakers[id].Picture); err != nil || string(b) != facePNG {
			t.Errorf("%s's picture: %q %v", id, b, err)
		}
	}
}

// TestSlimPictureRows: a Twee game's slim copy of a zip of split APKs is
// a zip of its base.apk alone, with its code and each picture its code
// may choose for a line; it plays the same.
func TestSlimPictureRows(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "light")
	writeFiles(t, dir, map[string]string{"game.zip": lightPackage(t)})
	pkg := filepath.Join(dir, "game.zip")
	slim := filepath.Join(t.TempDir(), "light.apks")
	if out, code := slimOut(pkg, "-o", slim); code != 0 {
		t.Fatalf("slim: %d\n%s", code, out)
	}
	if names := zipNamesOf(t, slim); !slices.Equal(names, []string{"base.apk"}) {
		t.Fatalf("slim zip %q", names)
	}
	b, _ := os.ReadFile(slim)
	base := zipFiles(t, zipFiles(t, b)["base.apk"])
	if names := slices.Sorted(maps.Keys(base)); !slices.Equal(names, []string{"assets/StoryData_en.txt", "classes.dex", "res/drawable/a.png", "res/drawable/b.png", "resources.arsc"}) {
		t.Errorf("base.apk %q", names)
	}
	sameCheck(t, pkg, slim)
}

// TestSlimMap: a game with a map keeps the files its map screen draws
// with in the story's language, its layout and markers, but not
// another language's picture nor one the map never shows; its map is
// drawn the same.
func TestSlimMap(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "garden")
	writeFiles(t, dir, map[string]string{"garden.apk": withJunk(t, planPackage(t, planApp{}))})
	pkg := filepath.Join(dir, "garden.apk")
	t.Chdir(dir)
	out, code := slimOut("-v", pkg)
	if code != 0 || !strings.Contains(out, "1 maps") {
		t.Fatalf("slim: %d\n%s", code, out)
	}
	slim := filepath.Join(dir, slimFolder, "garden.slim.zip")
	names := zipNamesOf(t, slim)
	for _, f := range []string{"res/drawable/plan.png", "res/drawable/alice_garden.png", "res/drawable/alice_pond.png", "res/drawable/bob_pond.png", "res/layout/plan.xml", "AndroidManifest.xml"} {
		if !slices.Contains(names, f) {
			t.Errorf("%s left out: %q", f, names)
		}
	}
	for _, f := range append([]string{"res/drawable-de/alice_pond.png"}, junk...) {
		if slices.Contains(names, f) {
			t.Errorf("%s kept", f)
		}
	}
	full := readOnly(t, dir)
	st := readOnly(t, filepath.Join(dir, slimFolder))
	fm, sm := full.Map.(*storyMap), st.Map.(*storyMap)
	if fm == nil || sm == nil {
		t.Fatal("no map")
	}
	vars := map[string]any{"alice": "pond", "bob": "pond"}
	a, _, err := fm.render(vars)
	b, _, err2 := sm.render(vars)
	if err != nil || err2 != nil || !bytes.Equal(a, b) {
		t.Errorf("map drawn differently: %v %v", err, err2)
	}
}

// TestSlimMapBoth: a map marker the screen's code chooses by two
// variables together, only for Alice at the pond once Bob is away, is
// kept: each way to set both is tried, so its map is drawn the same for
// those values. With too many ways to try, the copy keeps every drawable
// the code may look up by name.
func TestSlimMapBoth(t *testing.T) {
	const both = "res/drawable/both.png"
	vars := map[string]any{"alice": "pond", "bob": "nowhere"}
	for _, g := range []planApp{{both: true}, {both: true, bobAway: maxProbes}} {
		dir := filepath.Join(t.TempDir(), "garden")
		writeFiles(t, dir, map[string]string{"garden.apk": planPackage(t, g)})
		into := filepath.Join(t.TempDir(), "not", "there") + string(filepath.Separator)
		out, code := slimOut("-v", filepath.Join(dir, "garden.apk"), "-o", into)
		if code != 0 || !strings.Contains(out, "1 maps") {
			t.Fatalf("%d away: slim: %d\n%s", g.bobAway, code, out)
		}
		if names := zipNamesOf(t, filepath.Join(into, "garden.slim.zip")); !slices.Contains(names, both) {
			t.Errorf("%d away: %s left out: %q", g.bobAway, both, names)
		}
		fm := readOnly(t, dir).Map.(*storyMap)
		sm := readOnly(t, into).Map.(*storyMap)
		if probes, all := mapProbes(fm, readOnly(t, dir)); all != (g.bobAway == 0) || len(probes) == 0 {
			t.Errorf("%d away: %d probes, all %t", g.bobAway, len(probes), all)
		}
		a, _, err := fm.render(vars)
		b, _, err2 := sm.render(vars)
		if err != nil || err2 != nil || !bytes.Equal(a, b) {
			t.Errorf("%d away: map drawn differently: %v %v", g.bobAway, err, err2)
		}
	}
	_, m := planMap(t, planApp{both: true})
	if avail, places := m.look(vars, story.Visits{"Start": 1}); !avail || !slices.Contains(places, "bob=nowhere") {
		t.Errorf("the marker of both not shown: %v %q", avail, places)
	}
}

// TestSlimStoriesFolder: a package in the stories folder itself needs
// -o, as slim/ there would be a game folder.
func TestSlimStoriesFolder(t *testing.T) {
	root := filepath.Join(t.TempDir(), "stories")
	writeFiles(t, root, map[string]string{"g.apk": facesApp(t)})
	t.Setenv("STORY_DIR", "")
	t.Chdir(root)
	if out, code := slimOut(filepath.Join(root, "g.apk")); code != 1 || !strings.Contains(out, "name where to write the copy with -o OUT") {
		t.Errorf("%d\n%s", code, out)
	}
	if _, err := os.Stat(filepath.Join(root, slimFolder)); err == nil {
		t.Error("a slim folder was made")
	}
	into := filepath.Join(t.TempDir(), "elsewhere", "g.apk")
	if out, code := slimOut(filepath.Join(root, "g.apk"), "-o", into); code != 0 {
		t.Errorf("-o: %d\n%s", code, out)
	}
}

// TestSlimGraph: a node-graph game's slim copy keeps its story files;
// its code, unread for such a game, is dropped.
func TestSlimGraph(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "graph")
	writeFiles(t, dir, map[string]string{"g.apk": withJunk(t, apkOf(t, graphAssets(true)))})
	pkg := filepath.Join(dir, "g.apk")
	into := t.TempDir()
	if out, code := slimOut(pkg, "-o", into+string(filepath.Separator)); code != 0 {
		t.Fatalf("slim: %d\n%s", code, out)
	}
	slim := filepath.Join(into, "g.slim.zip")
	names := zipNamesOf(t, slim)
	want := []string{"assets/x/game.cfg", "assets/x/plot/de/story.nge", "assets/x/plot/fr/story.nge", "assets/x/plot/jp/story.nge",
		"assets/x/plot/sample.nge", "assets/x/plot/story.nge", "assets/x/words/Localization.xml", "assets/x/words/de/Localization.xml", "assets/x/words/jp/Localization.xml"}
	if !slices.Equal(names, want) {
		t.Errorf("kept %q", names)
	}
	sameCheck(t, pkg, slim)
}

// TestSlimSame: the same package always gives the same bytes; a copy
// that doesn't play the same is not written, and leaves nothing behind.
func TestSlimSame(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "faces")
	writeFiles(t, dir, map[string]string{"g.apk": withJunk(t, facesApp(t))})
	pkg := filepath.Join(dir, "g.apk")
	one, two := t.TempDir(), t.TempDir()
	for _, o := range []string{one, two} {
		if out, code := slimOut(pkg, "-o", o); code != 0 {
			t.Fatalf("slim: %d\n%s", code, out)
		}
	}
	a, _ := os.ReadFile(filepath.Join(one, "g.slim.zip"))
	b, _ := os.ReadFile(filepath.Join(two, "g.slim.zip"))
	if len(a) == 0 || !bytes.Equal(a, b) {
		t.Errorf("two slim copies differ: %d and %d bytes", len(a), len(b))
	}

	// Bob's picture spoilt in the copy written: not written.
	slimWritten = func(path string) {
		b, _ := os.ReadFile(path)
		files := map[string]string{}
		for name, data := range zipFiles(t, b) {
			files[name] = string(data)
		}
		files["res/drawable/bo.png"] = "\x89PNG another"
		os.WriteFile(path, []byte(zipOf(t, files)), 0o600)
	}
	defer func() { slimWritten = nil }()
	three := t.TempDir()
	out, code := slimOut(pkg, "-o", three)
	if code != 1 || !strings.Contains(out, "not written, as the slim copy would not play the same: 3 pictures of the story g_en") {
		t.Errorf("spoilt: %d\n%s", code, out)
	}
	if entries, _ := os.ReadDir(three); len(entries) != 0 {
		t.Errorf("left behind: %v", entries)
	}
}

// TestSlimFixFile: a package's fix files are copied beside its slim
// copy, by its name, in a folder made for it, and apply to it as to the
// package.
func TestSlimFixFile(t *testing.T) {
	dir, pkg := fixGame(t, t.TempDir())
	writeFix(t, pkg, `[{"id": "W:Start#0", "en": "`+fp("Hello, Bob.")+`", "text": "Hallo again, Bob."}]`)
	other := filepath.Join(t.TempDir(), "alice") // not there: made
	out, code := slimOut(pkg, "-o", filepath.Join(other, "copy.apk"))
	if code != 0 || !strings.HasSuffix(out, " MB OK, 1 fix file copied\n") {
		t.Fatalf("slim: %d\n%s", code, out)
	}
	if _, err := os.Stat(filepath.Join(other, "copy.apk.fix.cn.json")); err != nil {
		t.Fatal(err)
	}
	full, _ := checkOut("-vv", dir)
	slim, _ := checkOut("-vv", other)
	line := ": fixes cn: 1 applied, 0 skipped"
	if !strings.Contains(full, line) || !strings.Contains(slim, line) {
		t.Errorf("fixes:\n%s\n---\n%s", full, slim)
	}
	// Once more: the fix file there is the same, so left as it is.
	if out, code = slimOut(pkg, "-o", filepath.Join(other, "copy.apk")); code != 0 || strings.Contains(out, "fix files copied") {
		t.Errorf("again: %d\n%s", code, out)
	}
}

// TestSlimRefused: slim needs one package and at most one -o; it writes
// no copy over the package itself, nor by a name storyengine wouldn't
// read, of a package with no story, or of a Unity build with no .NET
// code whose IL2CPP code can't be copied: with no metadata, for a
// computer or Android, an APK or a zip of split APKs; or without its
// native library, in the APK or the ABI's split.
func TestSlimRefused(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"g.apk":       facesApp(t),
		"none.zip":    zipOf(t, map[string]string{"assets/readme.md": "Alice"}),
		"il2cpp.zip":  string(zipTree(t, "Garden", map[string][]byte{gardenData + "/globalgamemanagers": []byte("gm"), gardenData + "/il2cpp_data/Metadata/global-metadata.dat": []byte("meta")}, false)),
		"android.zip": zipOf(t, map[string]string{"base.apk": zipOf(t, map[string]string{"assets/bin/Data/data.unity3d": "data", "classes.dex": "dex"})}),
		"android.apk": zipOf(t, map[string]string{"assets/bin/Data/data.unity3d": "data", "classes.dex": "dex"}),
		"nolib.apk":   zipOf(t, map[string]string{"assets/bin/Data/data.unity3d": "data", "assets/bin/Data/Managed/Metadata/global-metadata.dat": "meta"}),
		"nolib.zip": zipOf(t, map[string]string{
			"base.apk":             zipOf(t, map[string]string{"assets/bin/Data/data.unity3d": "data", "assets/bin/Data/Managed/Metadata/global-metadata.dat": "meta"}),
			"config.arm64_v8a.apk": zipOf(t, map[string]string{"lib/arm64-v8a/libunity.so": "so"}),
		}),
	})
	pkg := filepath.Join(root, "g.apk")
	for _, args := range [][]string{{pkg, pkg}, {pkg, "-x"}, {pkg, "-o"}, {pkg, "-o", "a.apk", "-o", "b.apk"}} {
		if out, code := slimOut(args...); code != 2 || !strings.HasPrefix(out, "usage: storyengine slim") {
			t.Errorf("%q: %d\n%s", args, code, out)
		}
	}
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{pkg, "-o", pkg}, "not written, as it is the package itself"},
		{[]string{pkg, "-o", filepath.Join(root, "g.txt")}, "not a package's name"},
		{[]string{filepath.Join(root, "g.txt")}, "not a game package file"},
		{[]string{filepath.Join(root, "none.zip")}, "nothing to slim, as storyengine reads no story in it"},
		{[]string{filepath.Join(root, "il2cpp.zip")}, "slim is not supported yet for this kind of package: a Unity build made with IL2CPP"},
		{[]string{filepath.Join(root, "android.zip")}, "slim is not supported yet for this kind of package: a Unity build made with IL2CPP, with no .NET code in its Managed folder\"\n"},
		{[]string{filepath.Join(root, "android.apk")}, "slim is not supported yet for this kind of package: a Unity build made with IL2CPP, with no .NET code in its Managed folder\"\n"},
		{[]string{filepath.Join(root, "nolib.apk")}, "slim is not supported yet for this kind of package: a Unity build made with IL2CPP, without its native library, libil2cpp.so\"\n"},
		{[]string{filepath.Join(root, "nolib.zip")}, "slim is not supported yet for this kind of package: a Unity build made with IL2CPP, without its native library, libil2cpp.so\"\n"},
	} {
		if out, code := slimOut(c.args...); code != 1 || !strings.Contains(out, c.want) {
			t.Errorf("%q: %d\n%s", c.args, code, out)
		}
	}
	if _, err := os.Stat(filepath.Join(root, slimFolder)); err == nil {
		t.Error("a slim folder was made")
	}
}

// TestSlimFolder: slim given a folder, or none, slims each package in
// it, and OUT is a folder.
func TestSlimFolder(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{"g.apk": facesApp(t), "h.apk": facesApp(t), "notes.txt": "Alice"})
	t.Chdir(root)
	if out, code := slimOut(root); code != 0 || strings.Count(out, " MB OK\n") != 2 {
		t.Errorf("folder: %d\n%s", code, out)
	}
	for _, name := range []string{"g.apk", "h.apk"} {
		if _, err := os.Stat(filepath.Join(root, slimFolder, slimName(name))); err != nil {
			t.Error(err)
		}
	}
	dest := filepath.Join(t.TempDir(), "out")
	t.Chdir(root)
	if out, code := slimOut("-o", dest); code != 0 || strings.Count(out, " MB OK\n") != 2 {
		t.Errorf("here, -o: %d\n%s", code, out)
	}
	if _, err := os.Stat(filepath.Join(dest, "h.slim.zip")); err != nil {
		t.Error(err)
	}
	elsewhere := t.TempDir()
	t.Chdir(elsewhere) // from another folder, the copy is written in it
	if out, code := slimOut(filepath.Join(root, "g.apk")); code != 0 || !strings.HasSuffix(out, " -> "+filepath.Join(elsewhere, "g.slim.zip")+": 0.0 MB OK\n") {
		t.Errorf("elsewhere: %d\n%s", code, out)
	}
	if out, code := slimOut(filepath.Join(root, "h.apk"), "-o", "."); code != 0 || !strings.HasSuffix(out, " -> "+filepath.Join(elsewhere, "h.slim.zip")+": 0.0 MB OK\n") {
		t.Errorf("-o .: %d\n%s", code, out)
	}
	t.Chdir(t.TempDir())
	if out, code := slimOut(); code != 1 || !strings.Contains(out, "no game package in it") {
		t.Errorf("empty: %d\n%s", code, out)
	}
}

// TestSlimUnity: a zipped Unity build's slim copy keeps, whole, the files
// of its data folder storyengine opens, its scenes, its code and the
// resource file the postcard's pixels stream from, in the zip's layout
// and stored as they were; not its player, libraries, Mono's files, its
// sounds' resource file, another resource file, a file of pictures the
// story never shows, or macOS's copies. It plays the same, as check -v
// reads it, is the same bytes each time, and is not written if it would
// not play the same.
// slimBuildFiles is a Unity build of the garden for a computer, by path
// from the folder its data folder is in: the files its slim copy keeps,
// all of them, and the resource file the postcard's pixels stream from.
func slimBuildFiles() (kept, all map[string][]byte, stream string) {
	const unused = "sharedassets3.assets"
	stream = "sharedassets1.resS"
	files := map[string][]byte{}
	scenes := gardenScenesStreamed(stream)
	for name, b := range fungustest.Build(scenes...) {
		files[gardenData+"/"+name] = b
	}
	// The build refers to a file of pictures the story never shows.
	var gm, other unitytest.File
	gm.Externals = []string{unused}
	var paths []string
	for _, sc := range scenes {
		paths = append(paths, sc.Path)
	}
	gm.Add(1, 141, unitytest.BuildSettings(paths...))
	files[gardenData+"/"+unityManager] = gm.Bytes()
	other.Add(1, unity.ClassTexture2D, unitytest.Texture{Name: "other", Width: 4, Height: 4, Format: crunch.RGBA32, Data: make([]byte, 4*4*4)}.Bytes())
	for name, b := range fungustest.Assemblies() {
		files[gardenData+"/Managed/"+name+".dll"] = b
	}
	files[gardenData+"/"+stream] = gardenCard()
	dropped := map[string][]byte{
		"Alice at the Gate.x86_64":                       []byte("ELF"),
		"UnityPlayer.so":                                 []byte("ELF"),
		gardenData + "/sharedassets0.resource":           []byte("sounds"),
		gardenData + "/sharedassets2.resS":               []byte("other"),
		gardenData + "/Plugins/x86_64/libalice.so":       []byte("ELF"),
		gardenData + "/MonoBleedingEdge/etc/mono/config": []byte("xml"),
		gardenData + "/Managed/Extra/Bob.dll":            []byte("MZ"),
		gardenData + "/Resources/UnityPlayer.png":        []byte("\x89PNG"),
		gardenData + "/boot.config":                      []byte("cfg"),
		gardenData + "/" + unused:                        other.Bytes(),
	}
	all = maps.Clone(files)
	maps.Copy(all, dropped)
	return files, all, stream
}

func TestSlimUnity(t *testing.T) {
	files, all, stream := slimBuildFiles()
	root := t.TempDir()
	pkg := filepath.Join(root, "garden", "game.zip")
	writeTree(t, root, map[string][]byte{"garden/game.zip": zipTree(t, "Garden", all, false)})
	t.Chdir(filepath.Dir(pkg))
	out, code := slimOut("-v", pkg)
	dest := filepath.Join(root, "garden", slimFolder, "game.slim.zip")
	want := fmt.Sprintf("%d of its %d files kept (%d scene and asset files, %d code, 1 resource files of pictures)",
		len(files), 2*len(all), len(files)-len(fungustest.Assemblies())-1, len(fungustest.Assemblies()))
	if code != 0 || !strings.Contains(out, want) || !strings.Contains(out, "plays the same: 1 stories") || !strings.Contains(out, "1 pictures") {
		t.Fatalf("slim: %d, want %q\n%s", code, want, out)
	}
	var names []string
	for name := range files {
		names = append(names, "Garden/"+name)
	}
	if got := zipNamesOf(t, dest); !slices.Equal(got, slices.Sorted(slices.Values(names))) {
		t.Errorf("kept %q", got)
	}
	zr, err := zip.OpenReader(dest)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range zr.File {
		if f.Method != zip.Store {
			t.Errorf("%s: not stored", f.Name)
		}
	}
	zr.Close()
	sameCheck(t, pkg, dest)
	again := filepath.Join(root, "again.zip")
	if _, code := slimOut(pkg, "-o", again); code != 0 {
		t.Fatal("again")
	}
	a, _ := os.ReadFile(dest)
	b, _ := os.ReadFile(again)
	if !bytes.Equal(a, b) {
		t.Error("two slim copies differ")
	}
	// An input already missing a pictured resource must not pass just
	// because its output is missing the same bytes.
	incomplete := maps.Clone(all)
	delete(incomplete, gardenData+"/"+stream)
	missing := filepath.Join(root, "missing.zip")
	if err := os.WriteFile(missing, zipTree(t, "Garden", incomplete, false), 0o600); err != nil {
		t.Fatal(err)
	}
	missingOut := filepath.Join(root, "missing.slim.zip")
	if out, code := slimOut(missing, "-o", missingOut); code != 1 || !strings.Contains(out, "1 story picture could not be read from the input archive") {
		t.Fatalf("incomplete picture source: %d\n%s", code, out)
	}
	if _, err := os.Stat(missingOut); !os.IsNotExist(err) {
		t.Fatalf("incomplete slim copy should not exist: %v", err)
	}

	// A copy that loses the postcard's pixels is not written.
	defer func() { slimWritten = nil }()
	slimWritten = func(p string) { spoilZip(t, p, stream) }
	spoilt := filepath.Join(root, "spoilt.zip")
	if out, code := slimOut(pkg, "-o", spoilt); code != 1 || !strings.Contains(out, "not written, as the slim copy would not play the same: 1 pictures of the story") {
		t.Errorf("spoilt: %d\n%s", code, out)
	}
	if _, err := os.Stat(spoilt); err == nil {
		t.Error("spoilt copy written")
	}
}

func TestReloadSlimPackage(t *testing.T) {
	r := newRig(t, nil)
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"garden-2.apk": facesApp(t)})
	dest := filepath.Join(r.s.cfg.StoryDir, "garden-2.slim.zip")
	if out, code := slimOut(filepath.Join(dir, "garden-2.apk"), "-o", dest); code != 0 {
		t.Fatal(out)
	}
	if n, err := r.s.reload(); n != 1 || err != nil {
		t.Fatalf("added %d: %v, %s", n, err, r.logs.String())
	}
	if err := os.WriteFile(dest, []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if n, err := r.s.reload(); n != 0 || err != nil || !strings.Contains(r.logs.String(), "can't be read as a package") {
		t.Fatalf("added %d: %v, %s", n, err, r.logs.String())
	}
}

// slimStory is the story of the only variant of the game folder dir,
// and its id.
func slimStory(t *testing.T, dir string) (string, *story.Story) {
	t.Helper()
	vs := folderVariants(dir)
	if len(vs) != 1 {
		t.Fatalf("%s: %d variants", dir, len(vs))
	}
	st, err := readVariant(vs[0])
	if err != nil {
		t.Fatalf("%s: %v", dir, err)
	}
	return vs[0].id, st
}

// TestSlimUnityFolder: slim given a folder with a Unity build unpacked
// in it, and no package, writes the same slim zip as for the build
// zipped: the files of its data folder storyengine opens, by their paths
// in the folder, stored; it plays the same as the folder, and is not
// written if it would not. A macOS app's folder is slimmed with the app
// by its name in the zip. A folder with a package in it slims the
// package, as the package is what its story is read from.
func TestSlimUnityFolder(t *testing.T) {
	files, all, stream := slimBuildFiles()
	root := t.TempDir()
	build := filepath.Join(root, "garden")
	writeTree(t, build, all)
	t.Chdir(t.TempDir())
	out, code := slimOut("-v", build)
	dest, _ := filepath.Abs("garden.slim.zip")
	want := fmt.Sprintf("%d of its %d files kept (%d scene and asset files, %d code, 1 resource files of pictures)",
		len(files), len(all), len(files)-len(fungustest.Assemblies())-1, len(fungustest.Assemblies()))
	if code != 0 || !strings.Contains(out, build+": ") || !strings.Contains(out, want) || !strings.Contains(out, dest+": plays the same: 1 stories") || !strings.Contains(out, "1 pictures") {
		t.Fatalf("slim: %d, want %q\n%s", code, want, out)
	}
	if got := zipNamesOf(t, dest); !slices.Equal(got, slices.Sorted(maps.Keys(files))) {
		t.Errorf("kept %q", got)
	}
	zr, err := zip.OpenReader(dest)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range zr.File {
		if f.Method != zip.Store {
			t.Errorf("%s: not stored", f.Name)
		}
	}
	zr.Close()
	game := filepath.Join(root, "copy", "garden") // the copy in a game folder of the same name plays the same
	if err := os.MkdirAll(game, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(dest, filepath.Join(game, "garden.slim.zip")); err != nil {
		t.Fatal(err)
	}
	id, st := slimStory(t, build)
	cid, cst := slimStory(t, game)
	if id != cid || st.Title != cst.Title || !slices.Equal(st.Order, cst.Order) {
		t.Errorf("the copy: %s %q %d, the folder: %s %q %d", cid, cst.Title, len(cst.Order), id, st.Title, len(st.Order))
	}

	// A macOS app, given as its folder.
	app := filepath.Join(root, "mac", "Alice at the Gate.app")
	mac := map[string][]byte{"Contents/MacOS/Alice at the Gate": []byte("Mach-O")}
	var macKept []string
	for name, b := range all {
		if rest, ok := strings.CutPrefix(name, gardenData+"/"); ok {
			mac["Contents/Resources/Data/"+rest] = b
			if files[name] != nil {
				macKept = append(macKept, "Alice at the Gate.app/Contents/Resources/Data/"+rest)
			}
		}
	}
	writeTree(t, app, mac)
	writeFiles(t, filepath.Join(root, "mac", "other"), map[string]string{"a.txt": "Alice", "b.txt": "Bob"}) // not the app's
	macWant := fmt.Sprintf("%d of its %d files kept", len(macKept), len(mac))
	if out, code := slimOut("-v", app, "-o", filepath.Join(root, "out")+string(filepath.Separator)); code != 0 || !strings.Contains(out, macWant) {
		t.Fatalf("macOS app: %d, want %q\n%s", code, macWant, out)
	}
	if got := zipNamesOf(t, filepath.Join(root, "out", "Alice at the Gate.slim.zip")); !slices.Equal(got, slices.Sorted(slices.Values(macKept))) {
		t.Errorf("macOS app kept %q", got)
	}

	// A copy that loses the postcard's pixels is not written.
	defer func() { slimWritten = nil }()
	slimWritten = func(p string) { spoilZip(t, p, stream) }
	spoilt := filepath.Join(root, "spoilt.zip")
	if out, code := slimOut(build, "-o", spoilt); code != 1 || !strings.Contains(out, "not written, as the slim copy would not play the same: 1 pictures of the story") {
		t.Errorf("spoilt: %d\n%s", code, out)
	}
	if _, err := os.Stat(spoilt); err == nil {
		t.Error("spoilt copy written")
	}
	slimWritten = nil

	// With a zip with no story beside the build, the build is slimmed.
	writeFiles(t, build, map[string]string{"Extras.zip": zipOf(t, map[string]string{"notes.md": "Alice and Bob"})})
	extras := filepath.Join(root, "extras.zip")
	if out, code := slimOut(build, "-o", extras); code != 0 || !strings.Contains(out, build+": ") {
		t.Errorf("a zip and a build: %d\n%s", code, out)
	}
	if got := zipNamesOf(t, extras); !slices.Equal(got, slices.Sorted(maps.Keys(files))) {
		t.Errorf("a zip and a build: kept %q", got)
	}
	os.Remove(filepath.Join(build, "Extras.zip"))

	// With a package beside the build, the package is slimmed.
	writeFiles(t, build, map[string]string{"g.apk": facesApp(t)})
	both := filepath.Join(root, "both")
	if out, code := slimOut(build, "-o", both); code != 0 || strings.Count(out, " MB OK\n") != 1 || !strings.Contains(out, filepath.Join(build, "g.apk")+": ") {
		t.Errorf("a package and a build: %d\n%s", code, out)
	}
	if got, _ := os.ReadDir(both); len(got) != 1 || got[0].Name() != "g.slim.zip" {
		t.Errorf("a package and a build: wrote %v", got)
	}
}

// spoilZip rewrites the zip at p without its file named base.
func spoilZip(t *testing.T, p, base string) {
	t.Helper()
	zr, err := zip.OpenReader(p)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	zw := zip.NewWriter(&b)
	for _, f := range zr.File {
		if path.Base(f.Name) != base {
			zw.Copy(f)
		}
	}
	zw.Close()
	zr.Close()
	os.WriteFile(p, b.Bytes(), 0o600)
}

// TestSlimUnityFolderRefused: a Unity build in a folder with no .NET
// code whose IL2CPP code can't be copied, as it has no native library
// beside its data folder, or no metadata, as an app unpacked into a
// folder, is not slimmed, nor a folder with no build in it.
func TestSlimUnityFolderRefused(t *testing.T) {
	root := t.TempDir()
	writeTree(t, filepath.Join(root, "il2cpp"), map[string][]byte{
		gardenData + "/globalgamemanagers":                       []byte("gm"),
		gardenData + "/il2cpp_data/Metadata/global-metadata.dat": []byte("meta"),
		gardenData + "/Managed/Bob.pdb":                          []byte("pdb"),
	})
	writeTree(t, filepath.Join(root, "android"), map[string][]byte{"assets/bin/Data/data.unity3d": []byte("data"), "classes.dex": []byte("dex")})
	writeTree(t, filepath.Join(root, "none"), map[string][]byte{"notes/readme.md": []byte("Alice")})
	t.Chdir(t.TempDir())
	for dir, want := range map[string]string{
		"il2cpp":  "slim is not supported yet for this kind of build: a Unity build made with IL2CPP, without its native library, GameAssembly.so\"\n",
		"android": "slim is not supported yet for this kind of build: a Unity build made with IL2CPP, with no .NET code in its Managed folder\"\n",
		"none":    "no game package in it (.apk, .zip, .xapk, .apks or .apkm), nor a Unity build",
	} {
		if out, code := slimOut(filepath.Join(root, dir)); code != 1 || !strings.Contains(out, want) {
			t.Errorf("%s: %d\n%s", dir, code, out)
		}
	}
	if got, _ := os.ReadDir("."); len(got) != 0 {
		t.Errorf("wrote %v", got)
	}
}

// TestSlimUnityApp: a zipped macOS app of a Unity build is slimmed as
// any zipped build, its data folder in the app, and plays the same.
func TestSlimUnityApp(t *testing.T) {
	files, all, _ := slimBuildFiles()
	mac := map[string][]byte{"MacOS/Alice at the Gate": []byte("Mach-O")}
	var kept []string
	for name, b := range all {
		if rest, ok := strings.CutPrefix(name, gardenData+"/"); ok {
			mac["Resources/Data/"+rest] = b
			if files[name] != nil {
				kept = append(kept, "Alice at the Gate.app/Contents/Resources/Data/"+rest)
			}
		}
	}
	root := t.TempDir()
	pkg := filepath.Join(root, "garden", "game.zip")
	writeTree(t, root, map[string][]byte{"garden/game.zip": zipTree(t, "Alice at the Gate.app/Contents", mac, true)})
	dest := filepath.Join(root, "game.slim.zip")
	if out, code := slimOut("-v", pkg, "-o", dest); code != 0 || !strings.Contains(out, "plays the same: 1 stories") || !strings.Contains(out, "1 pictures") {
		t.Fatalf("slim: %d\n%s", code, out)
	}
	if got := zipNamesOf(t, dest); !slices.Equal(got, slices.Sorted(slices.Values(kept))) {
		t.Errorf("kept %q", got)
	}
	sameCheck(t, pkg, dest)
	if _, st := slimStory(t, filepath.Dir(pkg)); st.Title != "Alice at the Gate" {
		t.Errorf("title %q", st.Title)
	}
}

// TestSlimSound: a Twee app's slim copy keeps the clip its story plays,
// and not one it doesn't, and plays the same; a copy whose clip differs
// is not written.
func TestSlimSound(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "alice")
	writeFiles(t, dir, map[string]string{"alice.zip": withJunk(t, soundPackage(t, soundStory, "ID3 hello"))})
	pkg := filepath.Join(dir, "alice.zip")
	o := t.TempDir()
	out, code := slimOut(pkg, "-o", o, "-v")
	if code != 0 {
		t.Fatalf("slim: %d\n%s", code, out)
	}
	if !strings.Contains(out, ", 1 sound clips, ") {
		t.Errorf("no clip counted:\n%s", out)
	}
	slim := filepath.Join(o, "alice.slim.zip")
	names := zipNamesOf(t, slim)
	if !slices.Contains(names, "hi.mp3") || slices.Contains(names, "music.mp3") {
		t.Errorf("kept %q", names)
	}
	for _, j := range junk {
		if slices.Contains(names, j) {
			t.Errorf("kept %s", j)
		}
	}
	sameCheck(t, pkg, slim)
	vs, notes := slimVariants(slim, slim, "alice")
	if len(vs) != 1 {
		t.Fatalf("slim copy's variants: %v %q", vs, notes)
	}
	st, err := readVariant(vs[0])
	if err != nil || st.Sound == nil {
		t.Fatalf("slim copy's story: %v", err)
	}
	if b, err := st.Sound.Open("hi.mp3"); err != nil || string(b) != "ID3 hello" {
		t.Errorf("slim copy's clip %q, %v", b, err)
	}

	// The clip spoilt in the copy written: not written.
	slimWritten = func(path string) {
		b, _ := os.ReadFile(path)
		files := map[string]string{}
		for name, data := range zipFiles(t, b) {
			files[name] = string(data)
		}
		files["hi.mp3"] = "ID3 hellp"
		os.WriteFile(path, []byte(zipOf(t, files)), 0o600)
	}
	defer func() { slimWritten = nil }()
	spoilt := t.TempDir()
	out, code = slimOut(pkg, "-o", spoilt)
	if code != 1 || !strings.Contains(out, "not written, as the slim copy would not play the same: 1 sound clips of the story alice_en") {
		t.Errorf("spoilt: %d\n%s", code, out)
	}
	if entries, _ := os.ReadDir(spoilt); len(entries) != 0 {
		t.Errorf("left behind: %v", entries)
	}
}

// TestSoundPrint: the play print of a story that plays a clip is the
// same for the same clip, by any package's path, and differs for a clip
// one byte apart, or one the package hasn't.
func TestSoundPrint(t *testing.T) {
	root := t.TempDir()
	print := func(name, pkg string) []slimCheck {
		t.Helper()
		path := filepath.Join(root, name)
		writeFiles(t, root, map[string]string{name: pkg})
		vs, notes := slimVariants(path, path, "alice")
		got, uses := playPrint(vs, notes, path)
		if !maps.Equal(uses.sounds, map[string]bool{"hi.mp3": true}) {
			t.Errorf("%s: sounds %v", name, uses.sounds)
		}
		return got
	}
	a := print("a.zip", soundPackage(t, soundStory, "ID3 hello"))
	if diff := printDiff(a, print("b.zip", soundPackage(t, soundStory, "ID3 hello"))); diff != "" {
		t.Errorf("same clip differs: %s", diff)
	}
	if diff := printDiff(a, print("c.zip", soundPackage(t, soundStory, "ID3 hellp"))); diff != "1 sound clips of the story alice_en" {
		t.Errorf("a clip a byte apart: %q", diff)
	}
	gone := zipOf(t, map[string]string{
		"AndroidManifest.xml":     string(axmltest.Manifest("org.example.alice", true, false)),
		"classes.dex":             "dex",
		"assets/StoryData_en.txt": soundStory,
	})
	if diff := printDiff(a, print("d.zip", gone)); !strings.Contains(diff, "1 sound clips of the story alice_en") {
		t.Errorf("no clip: %q", diff)
	}
}

// TestSlimSoundSplits: in a zip of split APKs, the clip is kept in the
// main APK, and the config APK, with no story, is left out.
func TestSlimSoundSplits(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "alice")
	writeFiles(t, dir, map[string]string{"alice.zip": zipOf(t, map[string]string{
		"base.apk":         soundPackage(t, soundStory, "ID3 hello"),
		"config.en.apk":    zipOf(t, map[string]string{"hi.mp3": "ID3 other"}),
		"manifest.json":    "{}",
		"icon.png":         "\x89PNG icon",
		"res/raw/tune.ogg": "ogg",
	})})
	pkg := filepath.Join(dir, "alice.zip")
	o := t.TempDir()
	if out, code := slimOut(pkg, "-o", o); code != 0 {
		t.Fatalf("slim: %d\n%s", code, out)
	}
	b, err := os.ReadFile(filepath.Join(o, "alice.slim.zip"))
	if err != nil {
		t.Fatal(err)
	}
	top := zipFiles(t, b)
	if got := slices.Sorted(maps.Keys(top)); !slices.Equal(got, []string{"base.apk"}) {
		t.Fatalf("slim zip holds %q, want only base.apk", got)
	}
	inner := zipFiles(t, top["base.apk"])
	names := slices.Sorted(maps.Keys(inner))
	if !slices.Contains(names, "hi.mp3") || slices.Contains(names, "music.mp3") {
		t.Errorf("base.apk kept %q", names)
	}
	if got := string(inner["hi.mp3"]); got != "ID3 hello" {
		t.Errorf("base.apk hi.mp3 = %q, want the main APK's clip", got)
	}
	sameCheck(t, pkg, filepath.Join(o, "alice.slim.zip"))
}

// The compiled-ink slim fixture: the ink app of ink_test.go, its English
// story part showing a composite of two layers in two folders, with a
// picture and clips nothing shows or plays, a music file and the files
// withJunk adds.

// inkSlimPart is an English story part: Alice shows the beach and the
// sun with the moon, a composite, plays a clip, says extra, and asks a
// choice.
func inkSlimPart(extra ...any) string {
	return inkPart(append([]any{
		"Alice = Morning Bob",
		"CLOCK 7:05",
		"Alice = SHOW beach",
		"Alice = Look up",
		"Alice = SHOW sun-moon",
		"PAUSE 10m DOZING",
		"Alice = PLAY hello_1",
	}, append(extra,
		"Alice = Coffee or tea?",
		inkMenu{
			{"Coffee", []any{"Bob = Coffee, please", inkGo("happy")}},
			{"Tea", []any{"Bob = Tea, please", inkGo("sad")}},
		},
	)...), map[string][]any{
		"happy":   {"Alice = See you", []any{"end"}},
		"sad":     {"Alice = Bye then", []any{"end"}},
		"lexicon": inkLexicon(),
	}, [][2]any{{"today", 0}})
}

// inkSlimFiles are the files of the fixture's base.apk.
func inkSlimFiles(t *testing.T) map[string]string {
	files := inkAPKFiles()
	pic := func(c byte) string {
		img := image.NewRGBA(image.Rect(0, 0, 4, 4))
		for i := range img.Pix {
			img.Pix[i] = c
		}
		return string(xnbOf(img))
	}
	files["assets/x/ink/talk-en.json"] = inkSlimPart()
	files["assets/x/pics/sun.xnb"] = pic(0x80)
	files["assets/x/faces/moon.xnb"] = pic(0x40)
	files["assets/x/pics/unused.xnb"] = pic(0x10)
	files["assets/x/music/theme.ogg"] = "OggS theme"
	files["assets/x/sfx/click.wav"] = "RIFF click"
	for name, b := range zipFiles(t, []byte(withJunk(t, zipOf(t, nil)))) {
		files[name] = string(b)
	}
	return files
}

// inkSlimKept are the files of its base.apk slim keeps: its manifest and
// resources, every ink part (the German one too, whose language has no
// table, for the note on it), the tables and the other JSON file, the
// pictures shown, both layers of the composite, and the clip played.
var inkSlimKept = []string{
	"AndroidManifest.xml",
	"assets/x/audio/en/hello_1.mp3",
	"assets/x/data/places.json",
	"assets/x/faces/moon.xnb",
	"assets/x/ink/intro-en.json",
	"assets/x/ink/intro-fr.json",
	"assets/x/ink/talk-de.json",
	"assets/x/ink/talk-en.json",
	"assets/x/ink/talk-fr.json",
	"assets/x/pics/beach.xnb",
	"assets/x/pics/sun.xnb",
	"assets/x/strings/strings-en.json",
	"assets/x/strings/strings-fr.json",
	"resources.arsc",
}

// inkTurns are the first n Turns of st's play, taking each first choice,
// as text: lines, pictures, clips, delay and what comes next.
func inkTurns(t *testing.T, st *story.Story, n int) []string {
	t.Helper()
	var out []string
	tr, err := st.Engine.Step(nil, story.EngineStart, story.Vars{})
	for i := 0; i < n; i++ {
		if err != nil {
			t.Fatalf("turn %d: %v", i, err)
		}
		out = append(out, fmt.Sprintf("%q %v %v %v %q %v", tr.Lines, tr.Pictures, tr.Audio, tr.Delay, tr.Next, tr.Choices))
		next := tr.Next
		if len(tr.Choices) > 0 {
			next = tr.Choices[0].Target
		}
		tr, err = st.Engine.Step(tr.State, next, tr.Vars)
	}
	return out
}

// TestSlimInk: a compiled-ink package is slimmable; its slim copy keeps
// its parts, tables, the pictures shown (both layers of a composite) and
// the clips played, and drops the rest, music and sound effects among
// them; it prints and checks the same and plays the same first turns.
func TestSlimInk(t *testing.T) {
	setAPKDir(t.TempDir())
	defer setAPKDir("")
	dir := filepath.Join(t.TempDir(), "garden")
	writeFiles(t, dir, map[string]string{"garden.apks": splitPackage(t, inkSlimFiles(t), false)})
	pkg := filepath.Join(dir, "garden.apks")
	if !hasStory(pkg) || slimUnsupported(pkg) != "" {
		t.Fatalf("not slimmable: %t %q", hasStory(pkg), slimUnsupported(pkg))
	}

	vs, notes := slimVariants(pkg, pkg, "garden")
	want, uses := playPrint(vs, notes, pkg)
	for _, f := range []string{"assets/x/pics/beach.xnb", "assets/x/pics/sun.xnb", "assets/x/faces/moon.xnb"} {
		if !uses.pics[f] {
			t.Errorf("picture %s not used: %v", f, uses.pics)
		}
	}
	if len(uses.pics) != 3 || !maps.Equal(uses.sounds, map[string]bool{"assets/x/audio/en/hello_1.mp3": true}) {
		t.Errorf("pictures %v, clips %v", uses.pics, uses.sounds)
	}
	for _, f := range []string{"assets/x/ink/talk-en.json", "assets/x/ink/intro-fr.json", "assets/x/strings/strings-en.json", "assets/x/data/places.json"} {
		if !uses.story[f] {
			t.Errorf("story file %s not used: %v", f, uses.story)
		}
	}

	o := t.TempDir()
	out, code := slimOut(dir, "-o", o, "-v")
	if code != 0 {
		t.Fatalf("slim: %d\n%s", code, out)
	}
	if !strings.Contains(out, "8 story, 0 code and layouts, 3 pictures, 1 sound clips, 0 of a map") ||
		!strings.Contains(out, "plays the same: 2 stories, 0 passages, 3 pictures, 0 maps") {
		t.Errorf("counts:\n%s", out)
	}
	slim := filepath.Join(o, "garden.slim.zip")
	b, err := os.ReadFile(slim)
	if err != nil {
		t.Fatal(err)
	}
	top := zipFiles(t, b)
	if got := slices.Sorted(maps.Keys(top)); !slices.Equal(got, []string{"base.apk"}) {
		t.Fatalf("slim zip holds %q", got)
	}
	if got := slices.Sorted(maps.Keys(zipFiles(t, top["base.apk"]))); !slices.Equal(got, inkSlimKept) {
		t.Errorf("base.apk kept\n%q\nwant\n%q", got, inkSlimKept)
	}

	svs, snotes := slimVariants(slim, pkg, "garden")
	got, _ := playPrint(svs, snotes, slim, pkg)
	if diff := printDiff(want, got); diff != "" {
		t.Errorf("prints differ: %s", diff)
	}
	sameCheck(t, pkg, slim)
	for _, id := range []string{"garden_en", "garden_fr"} {
		full, _ := readInkVariant(t, dir, id)
		i := slices.IndexFunc(svs, func(v variant) bool { return v.id == id })
		if i < 0 {
			t.Fatalf("no %s in the copy", id)
		}
		st, err := readVariant(svs[i])
		if err != nil {
			t.Fatal(err)
		}
		if a, b := inkTurns(t, full, 3), inkTurns(t, st, 3); !slices.Equal(a, b) {
			t.Errorf("%s plays\n%q\nnot\n%q", id, b, a)
		}
		if id == "garden_en" {
			if pics, _ := st.Engine.Assets(); !slices.Contains(pics, "assets/x/faces/moon.xnb") {
				t.Errorf("assets %q", pics)
			}
			if p, err := st.Picture.Open("assets/x/pics/sun.xnb + assets/x/faces/moon.xnb"); err != nil || len(p) == 0 {
				t.Errorf("composite: %d bytes, %v", len(p), err)
			}
		}
	}
}

// TestSlimInkSpoilt: a copy whose composite's layer differs, or that
// lacks a part of a language with no table, is not written.
func TestSlimInkSpoilt(t *testing.T) {
	setAPKDir(t.TempDir())
	defer setAPKDir("")
	dir := filepath.Join(t.TempDir(), "garden")
	writeFiles(t, dir, map[string]string{"garden.apks": splitPackage(t, inkSlimFiles(t), false)})
	pkg := filepath.Join(dir, "garden.apks")
	for name, c := range map[string]struct {
		spoil func(files map[string]string)
		diff  string
	}{
		"layer": {func(f map[string]string) { f["assets/x/faces/moon.xnb"] = f["assets/x/pics/unused.xnb"] }, "3 pictures of the story garden_en"},
		"part":  {func(f map[string]string) { delete(f, "assets/x/ink/talk-de.json") }, "its stories' files"},
	} {
		slimWritten = func(path string) {
			b, _ := os.ReadFile(path)
			apk := map[string]string{}
			for n, d := range zipFiles(t, zipFiles(t, b)["base.apk"]) {
				apk[n] = string(d)
			}
			apk["assets/x/pics/unused.xnb"] = inkSlimFiles(t)["assets/x/pics/unused.xnb"]
			c.spoil(apk)
			delete(apk, "assets/x/pics/unused.xnb")
			os.WriteFile(path, []byte(zipOf(t, map[string]string{"base.apk": zipOf(t, apk)})), 0o600)
		}
		o := t.TempDir()
		out, code := slimOut(pkg, "-o", o)
		if code != 1 || !strings.Contains(out, "would not play the same: ") || !strings.Contains(out, c.diff) {
			t.Errorf("%s: %d\n%s", name, code, out)
		}
		if entries, _ := os.ReadDir(o); len(entries) != 0 {
			t.Errorf("%s: left behind %v", name, entries)
		}
	}
	slimWritten = nil
}

// TestLayers: an engine story's composite pictures are their layers.
func TestLayers(t *testing.T) {
	got := layers([]string{"a.xnb", "b.xnb + c.xnb", "c.xnb", " + d.xnb"})
	if want := []string{"a.xnb", "b.xnb", "c.xnb", "d.xnb"}; !slices.Equal(got, want) {
		t.Errorf("layers %q", got)
	}
}

// TestConfUsing: a stored configuration's index of files is narrowed to
// those given; what else it holds is kept, and not JSON is as it is.
func TestConfUsing(t *testing.T) {
	conf := `{"k":1,"host":{"pictures":{"sun":[{"path":"p/sun.xnb","w":4},{"path":"q/sun.xnb","w":4}],"moon":[{"path":"q/moon.xnb"}]},` +
		`"voices":{"hi":[{"path":"a/hi.mp3"}]},"tokens":["Alice","Bob"],"none":[],"counts":{"pic_resolved":1}}}`
	got := string(confUsing([]byte(conf), []string{"p/sun.xnb", "a/hi.mp3"}))
	want := `{"host":{"counts":{"pic_resolved":1},"none":[],"pictures":{"sun":[{"path":"p/sun.xnb","w":4}]},` +
		`"tokens":["Alice","Bob"],"voices":{"hi":[{"path":"a/hi.mp3"}]}},"k":1}`
	if got != want {
		t.Errorf("narrowed\n%s\nwant\n%s", got, want)
	}
	if got := string(confUsing([]byte("not json"), nil)); got != "not json" {
		t.Errorf("not JSON: %q", got)
	}
}

// inkResolveFiles are inkSlimFiles with textures that decide how its
// pictures' names resolve but that no story shows: another beach, in a
// folder the story's pictures outvote, and two variants of a sky, which
// Alice names alone, so it is dropped as ambiguous, and as one of them.
func inkResolveFiles(t *testing.T) map[string]string {
	files := inkSlimFiles(t)
	files["assets/x/thumbs/beach.xnb"] = files["assets/x/pics/unused.xnb"]
	files["assets/x/pics/sky_a.xnb"] = files["assets/x/pics/beach.xnb"]
	files["assets/x/pics/sky_b.xnb"] = files["assets/x/pics/sun.xnb"]
	files["assets/x/ink/talk-en.json"] = inkSlimPart("Alice = SHOW sky", "Alice = SHOW sky_a")
	return files
}

// TestSlimInkResolvesTheSame: slim keeps the textures a compiled-ink
// story's picture names are resolved among, though it shows none of
// them, as a copy without them would resolve the names otherwise (the
// sky as its one variant left) or learn other folder scores; a copy
// that lacks one is not written.
func TestSlimInkResolvesTheSame(t *testing.T) {
	setAPKDir(t.TempDir())
	defer setAPKDir("")
	dir := filepath.Join(t.TempDir(), "garden")
	writeFiles(t, dir, map[string]string{"garden.apks": splitPackage(t, inkResolveFiles(t), false)})
	pkg := filepath.Join(dir, "garden.apks")

	st, _ := readInkVariant(t, dir, "garden_en")
	looked := st.Engine.(interface{ Consulted() []string }).Consulted()
	want := []string{"assets/x/faces/moon.xnb", "assets/x/pics/beach.xnb", "assets/x/pics/sky_a.xnb", "assets/x/pics/sky_b.xnb",
		"assets/x/pics/sun.xnb", "assets/x/thumbs/beach.xnb"}
	if !slices.Equal(looked, want) {
		t.Errorf("consulted %q, want %q", looked, want)
	}
	if pics, _ := st.Engine.Assets(); slices.Contains(pics, "assets/x/pics/sky_b.xnb") || slices.Contains(pics, "assets/x/thumbs/beach.xnb") {
		t.Errorf("assets %q", pics)
	}

	o := t.TempDir()
	out, code := slimOut(pkg, "-o", o, "-v")
	if code != 0 || !strings.Contains(out, "plays the same: 2 stories, 0 passages, 4 pictures, 0 maps") {
		t.Fatalf("slim: %d\n%s", code, out)
	}
	b, err := os.ReadFile(filepath.Join(o, "garden.slim.zip"))
	if err != nil {
		t.Fatal(err)
	}
	inner := zipFiles(t, zipFiles(t, b)["base.apk"])
	for _, f := range want {
		if _, ok := inner[f]; !ok {
			t.Errorf("%s left out", f)
		}
	}
	if _, ok := inner["assets/x/pics/unused.xnb"]; ok {
		t.Error("the unused picture kept")
	}

	for _, gone := range []string{"assets/x/thumbs/beach.xnb", "assets/x/pics/sky_b.xnb"} {
		slimWritten = func(path string) {
			b, _ := os.ReadFile(path)
			apk := map[string]string{}
			for n, d := range zipFiles(t, zipFiles(t, b)["base.apk"]) {
				apk[n] = string(d)
			}
			delete(apk, gone)
			os.WriteFile(path, []byte(zipOf(t, map[string]string{"base.apk": zipOf(t, apk)})), 0o600)
		}
		o := t.TempDir()
		out, code := slimOut(pkg, "-o", o)
		if code != 1 || !strings.Contains(out, "would not play the same: the story garden_en") {
			t.Errorf("without %s: %d\n%s", gone, code, out)
		}
		if entries, _ := os.ReadDir(o); len(entries) != 0 {
			t.Errorf("without %s: left behind %v", gone, entries)
		}
	}
	slimWritten = nil
}

// TestSlimInkMapPrint: slim's play print of a compiled-ink package with
// a journey map has the map's check, counts the map and takes the map's
// files as its own; the slim copy keeps them, prints the same and draws
// the map the same.
func TestSlimInkMapPrint(t *testing.T) {
	setAPKDir(t.TempDir())
	defer setAPKDir("")
	dir, pkg := inkMapGame(t, t.TempDir())
	vs, notes := slimVariants(pkg, pkg, "garden")
	want, uses := playPrint(vs, notes, pkg)
	if !slices.ContainsFunc(want, func(c slimCheck) bool { return c.label == "the map of the story garden_en" }) {
		t.Errorf("no map check: %v", want)
	}
	if slices.ContainsFunc(want, func(c slimCheck) bool { return c.label == "the map of the story garden_fr" }) {
		t.Error("a map check for the French story, which has no map")
	}
	if uses.maps != 1 {
		t.Errorf("%d maps", uses.maps)
	}
	if got := slices.Sorted(maps.Keys(uses.mapFiles)); !slices.Equal(got, inkMapFiles()) {
		t.Errorf("map files %q, want %q", got, inkMapFiles())
	}

	o := t.TempDir()
	out, code := slimOut(dir, "-o", o, "-v")
	if code != 0 || !strings.Contains(out, "plays the same: 2 stories, 0 passages, ") || !strings.Contains(out, " 1 maps") {
		t.Fatalf("slim: %d\n%s", code, out)
	}
	slim := filepath.Join(o, "garden.slim.zip")
	b, err := os.ReadFile(slim)
	if err != nil {
		t.Fatal(err)
	}
	inner := zipFiles(t, zipFiles(t, b)["base.apk"])
	for _, f := range inkMapFiles() {
		if _, ok := inner[f]; !ok {
			t.Errorf("%s left out", f)
		}
	}
	svs, snotes := slimVariants(slim, pkg, "garden")
	got, _ := playPrint(svs, snotes, slim, pkg)
	if diff := printDiff(want, got); diff != "" {
		t.Errorf("prints differ: %s", diff)
	}
	i := slices.IndexFunc(svs, func(v variant) bool { return v.id == "garden_en" })
	if i < 0 {
		t.Fatal("no garden_en in the copy")
	}
	st, err := readVariant(svs[i])
	if err != nil {
		t.Fatal(err)
	}
	full, _ := readInkVariant(t, dir, "garden_en")
	fm, sm := full.Map.(*inkMap), st.Map.(*inkMap)
	for _, vars := range inkMapJourneys(fm) {
		a, _, err := fm.render(vars)
		c, _, err2 := sm.render(vars)
		if err != nil || err2 != nil || !bytes.Equal(a, c) {
			t.Errorf("%q drawn differently: %v %v", fm.key(vars), err, err2)
		}
	}
}

// slimCanvasData is the bundle of an Android build of glueGraph made
// with IL2CPP, with its terms in English and German and the game's words
// (wordTerms).
func slimCanvasData() []byte {
	langs := glueLangs("en", "de")
	var terms []i2test.Term
	for i, k := range []string{"Tag1/hello", "Tag1/answer", "Tag1/bye"} {
		terms = append(terms, i2test.Term{Key: k, Texts: []string{glueTexts["en"][i], glueTexts["de"][i]}})
	}
	terms = append(terms, wordTerms()...)
	var bun unitytest.Bundle
	fs := glueGraph().FS()
	for _, name := range slices.Sorted(maps.Keys(fs)) {
		bun.Add(name, fs[name], true)
	}
	src := i2test.Build{NoResources: true, Sources: []i2test.Source{{Name: i2.GlobalName, Body: i2test.Asset(langs, terms, i2test.Options{})}}}
	bun.Add("resources.assets", src.FS()["resources.assets"], true)
	return bun.Bytes()
}

// The files of an Android build made with IL2CPP that slim keeps.
const (
	slimBundle = glueAndroid + "/data.unity3d"
	slimMeta   = glueAndroid + "/Managed/Metadata/global-metadata.dat"
	slimLib    = "lib/arm64-v8a/libil2cpp.so"
)

// zipStoring is a zip of files, each deflated but those in stored.
func zipStoring(t *testing.T, files map[string][]byte, stored ...string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, name := range slices.Sorted(maps.Keys(files)) {
		h := &zip.FileHeader{Name: name, Method: zip.Deflate}
		if slices.Contains(stored, name) {
			h.Method = zip.Store
		}
		w, err := z.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(files[name]); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// slimCanvasFiles are the files of an APK of glueGraph made with
// IL2CPP, with the game's words, its manifest of the app
// org.example.alice and its bundle stored, plus a library, the dex code
// and another library no story reads; and its native library.
func slimCanvasFiles(t *testing.T) (apk map[string][]byte, lib []byte) {
	t.Helper()
	bin, meta := glueIL2CPP(t)
	return map[string][]byte{
		manifestFile:                axmltest.Manifest("org.example.alice", true, false),
		slimBundle:                  slimCanvasData(),
		slimMeta:                    meta,
		"lib/arm64-v8a/libunity.so": []byte("ELF unity"),
		"lib/arm64-v8a/libextra.so": []byte("ELF extra"),
		"classes.dex":               []byte("dex"),
	}, bin
}

// slimCanvasKept checks that the slim copy at dest holds just the four
// files of an IL2CPP build slim keeps, the bundle stored and the rest
// deflated, and reads the same two stories as the package at pkg, the
// game's words included, as the same app.
func slimCanvasKept(t *testing.T, pkg, dest string) {
	t.Helper()
	zr, err := zip.OpenReader(dest)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range zr.File {
		names = append(names, f.Name)
		if want := f.Name == slimBundle; (f.Method == zip.Store) != want {
			t.Errorf("%s: method %d", f.Name, f.Method)
		}
	}
	zr.Close()
	if want := []string{manifestFile, slimMeta, slimBundle, slimLib}; !slices.Equal(slices.Sorted(slices.Values(names)), want) {
		t.Errorf("kept %q", names)
	}
	if got := unityZipData(dest); got != glueAndroid {
		t.Errorf("the copy's data folder %q", got)
	}
	if a, b := readApp(pkg), readApp(dest); a != "org.example.alice" || b != a {
		t.Errorf("apps %q and %q", a, b)
	}
	vs, notes := scanPackage(dest, "alice")
	if got := ids(vs); !slices.Equal(got, []string{"alice_en", "alice_de"}) || len(notes) != 0 {
		t.Fatalf("ids %v, notes %q", got, notes)
	}
	for i, v := range vs {
		st, err := readVariant(v)
		if err != nil {
			t.Fatalf("%s: %v", v.id, err)
		}
		if !storyHas(st, glueTexts[v.unityLang][1]) {
			t.Errorf("%s: not in its language", v.id)
		}
		if got, want := renderedLine(t, st, st.Busy), "["+wordTerms()[0].Texts[i]+"]"; got != want {
			t.Errorf("%s: busy %q, want %q", v.id, got, want)
		}
		if len(st.Checkpoints) != 1 || st.Checkpoints[0].Text != wordTerms()[2].Texts[i]+" 1" {
			t.Errorf("%s: checkpoints %+v", v.id, st.Checkpoints)
		}
	}
}

// TestSlimIL2CPP: an Android package of a Unity build made with IL2CPP
// is slimmed: its copy keeps, whole, its bundle, stored, its metadata,
// its native library and its manifest, and drops its other libraries
// and dex code. It plays the same in both its languages, the game's
// words included, and is the same app: beside the package, one of the
// two is left out. A copy without its library is noted as one to
// remake, as its reading looks for the library.
func TestSlimIL2CPP(t *testing.T) {
	resetCanvasGames(t)
	files, lib := slimCanvasFiles(t)
	files[slimLib] = lib
	root := t.TempDir()
	pkg := filepath.Join(root, "alice", "alice.apk")
	writeTree(t, filepath.Dir(pkg), map[string][]byte{"alice.apk": zipStoring(t, files, slimBundle)})
	dest := filepath.Join(root, "alice.slim.zip")
	out, code := slimOut("-v", pkg, "-o", dest)
	if want := "4 of its 7 files kept (1 scene and asset files, 2 code, 0 resource files of pictures)"; code != 0 || !strings.Contains(out, want) || !strings.Contains(out, "plays the same: 2 stories") {
		t.Fatalf("slim: %d, want %q\n%s", code, want, out)
	}
	slimCanvasKept(t, pkg, dest)
	sameCheck(t, pkg, dest)
	if got := slices.Sorted(slices.Values(listOf(t, dest).Files)); !slices.Equal(got, []string{"classes.dex", "lib/arm64-v8a/libextra.so", "lib/arm64-v8a/libunity.so"}) {
		t.Errorf("left out %q", got)
	}
	b, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	writeTree(t, filepath.Dir(pkg), map[string][]byte{"alice.slim.zip": b})
	_, notes := droppedIn(filepath.Dir(pkg), nil)
	if len(notes) != 1 || !strings.Contains(notes[0], "left out: it is the same app as alice.apk, org.example.alice") {
		t.Errorf("together: %q", notes)
	}

	bad := withoutKept(t, dest, slimLib)
	note := bad + ": slim copy left out 1 file this storyengine reads (1 code file); " + slimRemake
	if out, _ := checkOut("-q", bad); !strings.Contains(out, note) {
		t.Errorf("check: want %q\n%s", note, out)
	}
	if out, _ := checkOut("-q", dest); strings.Contains(out, "slim copy") {
		t.Errorf("check of the copy as made:\n%s", out)
	}
}

// TestSlimIL2CPPSplit: a zip of split APKs of a Unity build made with
// IL2CPP, as the Play Store gives one, its data folder in base.apk and
// its native library in its ABI's split, is slimmed to one APK of the
// files kept, at their places in their APKs, with base.apk's manifest:
// it reads the same stories, the game's words included, as the same
// app, and its list names the files left out as the one APK would.
func TestSlimIL2CPPSplit(t *testing.T) {
	resetCanvasGames(t)
	base, lib := slimCanvasFiles(t)
	abi := map[string][]byte{manifestFile: []byte("split"), slimLib: lib}
	for _, n := range []string{"lib/arm64-v8a/libunity.so", "lib/arm64-v8a/libextra.so"} {
		abi[n] = base[n]
		delete(base, n)
	}
	root := t.TempDir()
	pkg := filepath.Join(root, "alice.zip")
	writeTree(t, root, map[string][]byte{"alice.zip": zipBytes(t, map[string][]byte{
		"base.apk":             zipStoring(t, base, slimBundle),
		"config.arm64_v8a.apk": zipBytes(t, abi, true),
		"config.xxhdpi.apk":    zipBytes(t, map[string][]byte{"res/x.png": []byte("png")}, true),
	}, true)})
	dest := filepath.Join(t.TempDir(), "alice.slim.zip")
	out, code := slimOut("-v", pkg, "-o", dest)
	if want := "4 of its 9 files kept (1 scene and asset files, 2 code, 0 resource files of pictures)"; code != 0 || !strings.Contains(out, want) || !strings.Contains(out, "plays the same: 2 stories") {
		t.Fatalf("slim: %d, want %q\n%s", code, want, out)
	}
	slimCanvasKept(t, pkg, dest)
	if got := slices.Sorted(slices.Values(listOf(t, dest).Files)); !slices.Equal(got, []string{"classes.dex", "lib/arm64-v8a/libextra.so", "lib/arm64-v8a/libunity.so", "res/x.png"}) {
		t.Errorf("left out %q", got)
	}
	if out, _ := checkOut("-q", dest); strings.Contains(out, "slim copy") {
		t.Errorf("check of the copy:\n%s", out)
	}
}

// TestSlimIL2CPPFolder: a computer's Unity build made with IL2CPP,
// unpacked in a folder, is slimmed as a story in each of its languages:
// the copy keeps its bundle, its metadata and the library beside its
// data folder, at its place beside it, and not its player.
func TestSlimIL2CPPFolder(t *testing.T) {
	resetCanvasGames(t)
	bin, meta := glueIL2CPP(t)
	const data = "Bob_Data"
	build := filepath.Join(t.TempDir(), "bob")
	writeTree(t, build, map[string][]byte{
		data + "/data.unity3d":                             slimCanvasData(),
		data + "/il2cpp_data/Metadata/global-metadata.dat": meta,
		"GameAssembly.so":                                  bin,
		"UnityPlayer.so":                                   []byte("ELF player"),
	})
	t.Chdir(t.TempDir())
	out, code := slimOut("-v", build)
	dest, _ := filepath.Abs("bob.slim.zip")
	if code != 0 || !strings.Contains(out, "3 of its 4 files kept (1 scene and asset files, 2 code,") || !strings.Contains(out, dest+": plays the same: 2 stories") {
		t.Fatalf("slim: %d\n%s", code, out)
	}
	if got := zipNamesOf(t, dest); !slices.Equal(got, []string{data + "/data.unity3d", data + "/il2cpp_data/Metadata/global-metadata.dat", "GameAssembly.so"}) {
		t.Errorf("kept %q", got)
	}
}

// TestSlimIL2CPPXAPK: an .xapk of a Unity build made with IL2CPP, its
// native library in split_config.arm64_v8a.apk beside a 32-bit split,
// with the .xapk's own files at its top, is slimmed to one APK as a zip
// of split APKs is: its list names the .xapk's own files by their names
// and the 32-bit library at its place, and a copy as made is not noted.
func TestSlimIL2CPPXAPK(t *testing.T) {
	resetCanvasGames(t)
	base, lib := slimCanvasFiles(t)
	abi := map[string][]byte{manifestFile: []byte("split"), slimLib: lib, "lib/arm64-v8a/libunity.so": base["lib/arm64-v8a/libunity.so"]}
	delete(base, "lib/arm64-v8a/libunity.so")
	delete(base, "lib/arm64-v8a/libextra.so")
	root := t.TempDir()
	pkg := filepath.Join(root, "alice.xapk")
	writeTree(t, root, map[string][]byte{"alice.xapk": zipBytes(t, map[string][]byte{
		"base.apk":                     zipStoring(t, base, slimBundle),
		"split_config.arm64_v8a.apk":   zipBytes(t, abi, true),
		"split_config.armeabi_v7a.apk": zipBytes(t, map[string][]byte{manifestFile: []byte("split"), "lib/armeabi-v7a/libil2cpp.so": []byte("ELF 32")}, true),
		"manifest.json":                []byte("{}"),
		"icon.png":                     []byte("png"),
	}, true)})
	dest := filepath.Join(t.TempDir(), "alice.slim.zip")
	out, code := slimOut("-v", pkg, "-o", dest)
	if want := "4 of its 11 files kept (1 scene and asset files, 2 code, 0 resource files of pictures)"; code != 0 || !strings.Contains(out, want) {
		t.Fatalf("slim: %d, want %q\n%s", code, want, out)
	}
	slimCanvasKept(t, pkg, dest)
	if got := slices.Sorted(slices.Values(listOf(t, dest).Files)); !slices.Equal(got, []string{"classes.dex", "icon.png", "lib/arm64-v8a/libunity.so", "lib/armeabi-v7a/libil2cpp.so", "manifest.json"}) {
		t.Errorf("left out %q", got)
	}
	if out, _ := checkOut("-q", dest); strings.Contains(out, "slim copy") {
		t.Errorf("check of the copy:\n%s", out)
	}
}
