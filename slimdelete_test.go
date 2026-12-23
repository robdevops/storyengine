package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// exists reports whether there is a file, or a link, at path.
func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// slimHint is the line slim prints for a package whose copy was
// written, pkg as typed, of a story the web player plays.
func slimHint(pkg string) string {
	return "you can now safely run rm " + pkg + " (" + slimWebKeep + ")\n"
}

// TestSlimHint: without -delete, each package whose copy was written is
// followed by the rm command that deletes it, as typed where slim was
// run, and the package is kept; in the stories folder, elsewhere, and
// with -o.
func TestSlimHint(t *testing.T) {
	root := filepath.Join(t.TempDir(), "stories")
	writeFiles(t, root, map[string]string{"g.apk": appAPK(t, "org.example.alice", aliceAssets())})
	t.Setenv("STORY_DIR", "")
	t.Chdir(root)
	out, code := slimOut("g.apk")
	if code != 0 || !strings.HasSuffix(out, " MB OK\n"+slimHint("g.apk")) || !exists("g.apk") {
		t.Errorf("stories folder: %d\n%s", code, out)
	}
	elsewhere := t.TempDir()
	t.Chdir(elsewhere)
	pkg := filepath.Join(root, "g.apk")
	if out, code := slimOut(pkg); code != 0 || !strings.HasSuffix(out, slimHint(pkg)) || !exists(pkg) {
		t.Errorf("elsewhere: %d\n%s", code, out)
	}
	if !exists(filepath.Join(root, "g.slim.zip")) || exists(slimFolder) {
		t.Error("elsewhere: the copy is not beside the package")
	}
	// With -o elsewhere, the server would still read the package: no rm.
	away := filepath.Join(elsewhere, "x", "g.slim.zip")
	if out, code := slimOut("-v", pkg, "-o", "x/"); code != 0 || !strings.HasSuffix(out, pkg+": keep it, as its copy "+away+" is not beside it, where the server would read the copy in its place\n") || strings.Contains(out, "rm ") || !exists(pkg) {
		t.Errorf("-v -o: %d\n%s", code, out)
	}
	// Away from the stories folder, wherever the copy goes.
	pkg = filepath.Join(elsewhere, "h.apk")
	writeFiles(t, elsewhere, map[string]string{"h.apk": appAPK(t, "org.example.alice", aliceAssets())})
	if out, code := slimOut(pkg, "-o", t.TempDir()+"/"); code != 0 || !strings.HasSuffix(out, slimHint(pkg)) {
		t.Errorf("-o, not the stories folder: %d\n%s", code, out)
	}
}

// TestSlimHintQuoted: the rm command quotes a package's path for a
// shell when it needs it, and one starting with - starts with ./.
func TestSlimHintQuoted(t *testing.T) {
	for in, want := range map[string]string{
		"g.apk":                  "g.apk",
		"/a/b-c_d.e+f:g,h@i.apk": "/a/b-c_d.e+f:g,h@i.apk",
		"Alice and Bob.apk":      "'Alice and Bob.apk'",
		"Bob's game.apk":         `'Bob'\''s game.apk'`,
		"-x.apk":                 "./-x.apk",
		"-x y.apk":               "'./-x y.apk'",
		"$HOME/*.apk":            "'$HOME/*.apk'",
		"a\"b.apk":               `'a"b.apk'`,
		"~/g.apk":                "'~/g.apk'",
		"":                       "''",
	} {
		if got := shellQuote(in); got != want {
			t.Errorf("%q: %s, want %s", in, got, want)
		}
	}
	dir := t.TempDir()
	t.Chdir(dir)
	for _, name := range []string{"Bob's game.apk", "-x.apk"} {
		writeFiles(t, dir, map[string]string{name: appAPK(t, "org.example.alice", aliceAssets())})
		arg := name
		if strings.HasPrefix(name, "-") {
			arg = "./" + name // else read as a flag
		}
		if out, code := slimOut(arg, "-o", "out/"); code != 0 || !strings.HasSuffix(out, slimHint(shellQuote(arg))) {
			t.Errorf("%s: %d\n%s", name, code, out)
		}
	}

	// ./ before a package's name is read as without it.
	writeFiles(t, dir, map[string]string{"b.apk": appAPK(t, "org.example.alice", aliceAssets())})
	if out, code := slimOut("./b.apk", "-o", "out/"); code != 0 || !strings.HasSuffix(out, slimHint("b.apk")) {
		t.Errorf("./b.apk: %d\n%s", code, out)
	}

	// A story the web player doesn't play: no word of it.
	job := slimJob{src: "g.zip", full: []variant{{ink: []string{"part.json"}}}}
	if got := slimRmHint(job, ""); got != "you can now safely run rm g.zip" {
		t.Errorf("ink: %q", got)
	}
	job.full = append(job.full, variant{waypoints: "w.json"})
	if got := slimRmHint(job, "/b/real.apk"); got != "you can now safely run rm g.zip (it deletes the link, not /b/real.apk, which it links to; "+slimWebKeep+")" {
		t.Errorf("link: %q", got)
	}
}

// TestSlimDelete: with -delete, a package whose copy was written and
// reads back the same is deleted, and its copy is then read in its
// place; its fix file is kept, as is its copy's. In the stories folder,
// elsewhere and with -o, and with -v.
func TestSlimDelete(t *testing.T) {
	root := filepath.Join(t.TempDir(), "stories")
	writeFiles(t, root, map[string]string{"g.apk": appAPK(t, "org.example.alice", aliceAssets())})
	t.Setenv("STORY_DIR", "")
	t.Chdir(root)
	out, code := slimOut("-delete", "g.apk")
	if code != 0 || !strings.HasSuffix(out, " MB OK\ng.apk: deleted\n") || exists("g.apk") || !exists("g.slim.zip") || strings.Contains(out, "rm ") {
		t.Errorf("stories folder: %d\n%s", code, out)
	}
	if ds, notes := droppedIn(root, nil); len(ds) != 1 || filepath.Base(ds[0].path) != "g.slim.zip" || ds[0].id != "alice" || len(notes) != 0 {
		t.Errorf("read %+v, notes %q", ds, notes)
	}
	// The copy itself, named: not slimmed, so kept.
	if out, code := slimOut("-delete", "g.slim.zip"); code != 1 || !strings.Contains(out, "g.slim.zip: not deleted, as no copy of it was written\n") || !exists("g.slim.zip") {
		t.Errorf("the copy: %d\n%s", code, out)
	}

	// Elsewhere, to its slim/ folder; and with -o, and -v.
	other := t.TempDir()
	writeFiles(t, other, map[string]string{"g.apk": appAPK(t, "org.example.alice", aliceAssets()), "h.apk": facesApp(t)})
	t.Chdir(other)
	if out, code := slimOut("g.apk", "-delete"); code != 0 || !strings.HasSuffix(out, "g.apk: deleted\n") || exists("g.apk") || !exists(filepath.Join(slimFolder, "g.slim.zip")) {
		t.Errorf("elsewhere: %d\n%s", code, out)
	}
	into := filepath.Join(t.TempDir(), "kept", "bob.zip")
	if out, code := slimOut("-v", "-delete", "h.apk", "-o", into); code != 0 || !strings.Contains(out, "plays the same") || !strings.HasSuffix(out, "h.apk: deleted\n") || exists("h.apk") || !exists(into) {
		t.Errorf("-v -o: %d\n%s", code, out)
	}

	// A fix file stays beside where its package was, and is copied
	// beside the copy.
	dir, pkg := fixGame(t, t.TempDir())
	fix := writeFix(t, pkg, `[{"id": "W:Start#0", "en": "`+fp("Hello, Bob.")+`", "text": "Hallo again, Bob."}]`)
	t.Chdir(dir)
	if out, code := slimOut("-delete", "game.apk"); code != 0 || !strings.HasSuffix(out, "1 fix file copied\ngame.apk: deleted\n") || exists(pkg) || !exists(fix) ||
		!exists(filepath.Join(dir, slimFolder, "game.slim.zip.fix.cn.json")) {
		t.Errorf("fix: %d\n%s", code, out)
	}
}

// TestSlimDeleteRefused: -delete keeps a package, and says why, when no
// copy of it was written: -o names the package itself, or a link to it,
// or a file of another app; or its copy would not play the same.
func TestSlimDeleteRefused(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	writeFiles(t, dir, map[string]string{"g.apk": appAPK(t, "org.example.alice", aliceAssets()), "bob.zip": appAPK(t, "org.example.bob", aliceAssets())})
	if err := os.Link("g.apk", "same.zip"); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ to, why string }{
		{"g.apk", "not written, as it is the package itself"},
		{"same.zip", "not written, as it is the package itself"},
	} {
		out, code := slimOut("-delete", "g.apk", "-o", c.to)
		if code != 1 || !strings.Contains(out, c.why) || !strings.HasSuffix(out, "g.apk: not deleted, as no copy of it was written\n") || !exists("g.apk") || !exists(c.to) {
			t.Errorf("-o %s: %d\n%s", c.to, code, out)
		}
	}
	// Not a copy of the same app: not replaced, unless -o names it.
	if out, code := slimOut("-delete", "g.apk", "-o", "x/"); code != 0 || exists("g.apk") {
		t.Fatalf("x/: %d\n%s", code, out)
	}
	write := func() { writeFiles(t, dir, map[string]string{"g.apk": appAPK(t, "org.example.alice", aliceAssets())}) }
	write()
	writeFiles(t, filepath.Join(dir, "x"), map[string]string{"g.slim.zip": appAPK(t, "org.example.bob", aliceAssets())})
	if out, code := slimOut("-delete", "g.apk", "-o", "x/"); code != 1 || !strings.Contains(out, "not written, as it is there, and not a copy of the same app") ||
		!strings.HasSuffix(out, "g.apk: not deleted, as no copy of it was written\n") || !exists("g.apk") || readApp(filepath.Join(dir, "x", "g.slim.zip")) != "org.example.bob" {
		t.Errorf("another app's: %d\n%s", code, out)
	}
	// -o naming it: replaced, and the package deleted.
	if out, code := slimOut("-delete", "g.apk", "-o", "bob.zip"); code != 0 || exists("g.apk") || readApp(filepath.Join(dir, "bob.zip")) != "org.example.alice" {
		t.Errorf("-o bob.zip: %d\n%s", code, out)
	}
	write()

	slimWritten = func(path string) { os.WriteFile(path, []byte(zipOf(t, map[string]string{"x": "y"})), 0o600) }
	defer func() { slimWritten = nil }()
	if out, code := slimOut("-delete", "g.apk"); code != 1 || !strings.Contains(out, "would not play the same") || !strings.HasSuffix(out, "g.apk: not deleted, as no copy of it was written\n") || !exists("g.apk") {
		t.Errorf("not the same: %d\n%s", code, out)
	}
}

// TestSlimDeleteReadBack: a copy written, but that reads back other
// stories in its place, or that left out a file its stories read, keeps
// its package, and slim exits 1; as does a package that can't be
// deleted.
func TestSlimDeleteReadBack(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	write := func() { writeFiles(t, dir, map[string]string{"g.apk": appAPK(t, "org.example.alice", aliceAssets())}) }
	write()
	defer func() { slimRenamed, slimRemove = nil, os.Remove }()
	for _, c := range []struct {
		name  string
		spoil func(path string)
		why   string
	}{
		{"no story", func(path string) {
			os.WriteFile(path, []byte(zipOf(t, map[string]string{"x": "y"})), 0o600)
		}, "it holds 0 stories, the package 3"},
		{"replaced", func(path string) {
			os.Link(path, path+".old") // keeps its inode from the file put in its place
			os.WriteFile(path+".new", []byte(appAPK(t, "org.example.alice", aliceAssets())), 0o600)
			os.Rename(path+".new", path)
		}, "it is not the file slim checked"},
		{"left out", func(path string) {
			l, _ := slimListOf(path)
			l.Files = append(l.Files, "assets/StoryData_fr.txt")
			b, _ := os.ReadFile(path)
			os.WriteFile(path+".t", b, 0o600)
			if err := addSlimList(path+".t", l); err != nil {
				t.Fatal(err)
			}
			b, _ = os.ReadFile(path + ".t")
			os.WriteFile(path, b, 0o600) // in place, the file checked
			os.Remove(path + ".t")
		}, "slim copy left out 1 file this storyengine reads"},
	} {
		slimRenamed = func(path string) {
			c.spoil(path)
		}
		os.RemoveAll(slimFolder)
		write()
		out, code := slimOut("-delete", "g.apk")
		if code != 1 || !strings.Contains(out, " MB OK\ng.apk: not deleted, as its copy "+filepath.Join(dir, slimFolder, "g.slim.zip")+" does not read back the same: "+c.why) || !exists("g.apk") {
			t.Errorf("%s: %d\n%s", c.name, code, out)
		}
	}
	slimRenamed = nil
	os.RemoveAll(slimFolder)
	slimRemove = func(string) error { return errors.New("not allowed") }
	if out, code := slimOut("-delete", "g.apk"); code != 1 || !strings.HasSuffix(out, "g.apk: can't be deleted: not allowed\n") || !exists("g.apk") {
		t.Errorf("can't be deleted: %d\n%s", code, out)
	}
	slimRemove = os.Remove

	// A fix file not copied beside the copy, as one is there with other
	// fixes: kept, and without -delete no rm is offered.
	fixDir, pkg := fixGame(t, t.TempDir())
	writeFix(t, pkg, `[{"id": "W:Start#0", "en": "`+fp("Hello, Bob.")+`", "text": "Hallo again, Bob."}]`)
	writeFiles(t, filepath.Join(fixDir, slimFolder), map[string]string{"game.slim.zip.fix.cn.json": `{"lang": "cn", "fixes": []}`})
	t.Chdir(fixDir)
	if out, code := slimOut("game.apk"); code != 0 || strings.Contains(out, "rm ") || !strings.Contains(out, "left as it is") {
		t.Errorf("fix, no -delete: %d\n%s", code, out)
	}
	if out, code := slimOut("-delete", "game.apk"); code != 1 || !strings.HasSuffix(out, "game.apk: not deleted, as not all its fix files are beside its copy\n") || !exists(pkg) {
		t.Errorf("fix: %d\n%s", code, out)
	}
}

// TestSlimDeleteFolder: the stories folder slimmed with -delete deletes
// each package whose copy was written, and keeps the others, saying
// why: one whose copy would have another's name, one with no story; a
// slim copy is skipped and kept, as is each fix file. It exits 1. Of
// two packages whose copies would have one name, each slimmed alone,
// the second is refused, so both are kept.
func TestSlimDeleteFolder(t *testing.T) {
	root := filepath.Join(t.TempDir(), "stories")
	writeFiles(t, root, map[string]string{
		"g.apk":             appAPK(t, "org.example.bob", aliceAssets()),
		"g.zip":             appAPK(t, "org.example.alice", slimAssets()),
		"h.apk":             facesApp(t),
		"n.apk":             appAPK(t, "org.example.none", nil),
		"c.slim.zip":        stamped(t, appAPK(t, "org.example.carol", aliceAssets())),
		"h.apk.fix.cn.json": `{"lang": "cn", "fixes": []}`,
	})
	t.Setenv("STORY_DIR", "")
	t.Chdir(root)
	out, code := slimOut("-delete")
	if code != 1 || strings.Count(out, ": deleted\n") != 2 || !strings.Contains(out, "g.apk: deleted\n") || !strings.Contains(out, "h.apk: deleted\n") ||
		!strings.Contains(out, "g.zip: not deleted, as no copy of it was written\n") || !strings.Contains(out, "n.apk: not deleted, as no copy of it was written\n") ||
		!strings.Contains(out, "c.slim.zip: skipped, as it is a slim copy\n") || strings.Contains(out, "c.slim.zip: not deleted") {
		t.Errorf("%d\n%s", code, out)
	}
	for name, want := range map[string]bool{"g.apk": false, "h.apk": false, "g.zip": true, "n.apk": true, "c.slim.zip": true, "g.slim.zip": true, "h.slim.zip": true, "h.apk.fix.cn.json": true} {
		if exists(name) != want {
			t.Errorf("%s: there %v", name, !want)
		}
	}

	dir := filepath.Join(t.TempDir(), "stories")
	writeFiles(t, dir, map[string]string{"g.apk": appAPK(t, "org.example.bob", aliceAssets()), "g.zip": appAPK(t, "org.example.alice", slimAssets())})
	t.Chdir(dir)
	if out, code := slimOut("g.apk"); code != 0 || !exists("g.apk") {
		t.Fatalf("g.apk: %d\n%s", code, out)
	}
	if out, code := slimOut("-delete", "g.zip"); code != 1 || !strings.HasSuffix(out, "g.zip: not deleted, as no copy of it was written\n") || !exists("g.zip") || !exists("g.apk") {
		t.Errorf("g.zip alone: %d\n%s", code, out)
	}
}

// TestSlimDeleteLink: a package that is a symbolic link has its copy
// written beside the link; -delete deletes the link, not the file it
// links to, and says so, as the rm offered does.
func TestSlimDeleteLink(t *testing.T) {
	real := filepath.Join(t.TempDir(), "real.apk")
	if err := os.WriteFile(real, []byte(appAPK(t, "org.example.alice", aliceAssets())), 0o600); err != nil {
		t.Fatal(err)
	}
	target, err := filepath.EvalSymlinks(real)
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(t.TempDir(), "stories")
	writeFiles(t, root, map[string]string{})
	if err := os.Symlink(real, filepath.Join(root, "g.apk")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("STORY_DIR", "")
	t.Chdir(root)
	out, code := slimOut("g.apk")
	if code != 0 || !strings.HasSuffix(out, "you can now safely run rm g.apk (it deletes the link, not "+target+", which it links to; "+slimWebKeep+")\n") {
		t.Errorf("hint: %d\n%s", code, out)
	}
	out, code = slimOut("-delete", "g.apk")
	if code != 0 || !strings.HasSuffix(out, "g.apk: deleted, the link only: "+target+", which it linked to, is kept\n") || exists("g.apk") || !exists(real) || !exists("g.slim.zip") {
		t.Errorf("-delete: %d\n%s", code, out)
	}
}

// TestSlimDeleteBuild: a Unity build's folder is never deleted; a
// zipped build's package is, and the rm offered for it says nothing of
// the web player, which doesn't play it.
func TestSlimDeleteBuild(t *testing.T) {
	_, all, _ := slimBuildFiles()
	root := t.TempDir()
	build := filepath.Join(root, "garden")
	writeTree(t, build, all)
	t.Chdir(t.TempDir())
	if out, code := slimOut("-delete", build); code != 0 || !strings.HasSuffix(out, build+": not deleted, as slim -delete deletes a package file, not a build's folder\n") || !exists(build) {
		t.Errorf("folder: %d\n%s", code, out)
	}
	if out, code := slimOut(build, "-o", "again.zip"); code != 0 || strings.Contains(out, "rm ") {
		t.Errorf("folder, no -delete: %d\n%s", code, out)
	}
	writeTree(t, root, map[string][]byte{"game.zip": zipTree(t, "Garden", all, false)})
	pkg := filepath.Join(root, "game.zip")
	if out, code := slimOut(pkg); code != 0 || !strings.HasSuffix(out, " MB OK\nyou can now safely run rm "+pkg+"\n") {
		t.Errorf("zipped: %d\n%s", code, out)
	}
	if out, code := slimOut("-delete", pkg); code != 0 || !strings.HasSuffix(out, pkg+": deleted\n") || exists(pkg) {
		t.Errorf("zipped, -delete: %d\n%s", code, out)
	}
}

// TestSlimDeleteServer: the full package deleted while the server runs,
// its slim copy beside it already read in its place, a reload reads the
// same stories, by the same ids, a play going on, and warns of nothing.
func TestSlimDeleteServer(t *testing.T) {
	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	writeFiles(t, stories, map[string]string{"game.apk": appAPK(t, "org.example.alice", aliceAssets())})
	r.restart(nil)
	r.story("alice_en", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	t.Setenv("STORY_DIR", "")
	t.Chdir(stories)
	if out, code := slimOut("game.apk"); code != 0 {
		t.Fatalf("slim: %d\n%s", code, out)
	}
	if _, err := r.s.reload(); err != nil {
		t.Fatal(err)
	}
	want := storyIDs(r)
	if out, code := slimOut("-delete", "game.apk"); code != 0 || exists("game.apk") {
		t.Fatalf("slim -delete: %d\n%s", code, out)
	}
	before := len(r.logs.String())
	if _, err := r.s.reload(); err != nil {
		t.Fatal(err)
	}
	if got := storyIDs(r); !slices.Equal(got, want) || len(want) != 3 || r.chatState(aliceDM).Play == nil || strings.Contains(r.logs.String()[before:], "warning") {
		t.Errorf("ids %q, want %q\n%s", got, want, r.logs)
	}
	r.restart(nil)
	if got := storyIDs(r); !slices.Equal(got, want) || r.chatState(aliceDM).Play == nil {
		t.Errorf("restarted: ids %q\n%s", got, r.logs)
	}
}

// TestSlimDeleteGameFolder: a package the server reads, in a game's
// folder or the stories folder, has its copy written beside it, from
// wherever slim is run, so -delete deletes it and the server reads the
// same stories after a restart; one whose copy -o puts elsewhere, where
// the server would not read it, is kept, and no rm is offered for it.
func TestSlimDeleteGameFolder(t *testing.T) {
	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	game := filepath.Join(stories, "Alice")
	pkg := filepath.Join(game, "game.apk")
	write := func() {
		os.Remove(filepath.Join(game, "game.slim.zip"))
		writeFiles(t, game, map[string]string{"game.apk": appAPK(t, "org.example.alice", aliceAssets())})
	}
	write()
	r.restart(nil)
	want := storyIDs(r)
	if len(want) != 3 {
		t.Fatalf("ids %q\n%s", want, r.logs)
	}
	t.Setenv("STORY_DIR", "")
	restarted := func(name string) {
		t.Helper()
		r.restart(nil)
		if got := storyIDs(r); !slices.Equal(got, want) {
			t.Errorf("%s: ids %q, want %q\n%s", name, got, want, r.logs)
		}
	}

	// From the game's folder.
	t.Chdir(game)
	if out, code := slimOut("-delete"); code != 0 || !strings.HasSuffix(out, "game.apk: deleted\n") || exists(pkg) || !exists("game.slim.zip") || exists(slimFolder) {
		t.Errorf("game folder: %d\n%s", code, out)
	}
	restarted("game folder")
	write()
	if out, code := slimOut("-delete", "game.apk"); code != 0 || !strings.HasSuffix(out, "game.apk: deleted\n") || exists(pkg) || !exists("game.slim.zip") {
		t.Errorf("game folder, named: %d\n%s", code, out)
	}
	restarted("game folder, named")

	// From elsewhere.
	write()
	elsewhere := t.TempDir()
	t.Chdir(elsewhere)
	if out, code := slimOut("-delete", pkg); code != 0 || !strings.HasSuffix(out, pkg+": deleted\n") || exists(pkg) || !exists(filepath.Join(game, "game.slim.zip")) {
		t.Errorf("elsewhere: %d\n%s", code, out)
	}
	restarted("elsewhere")

	// -o elsewhere: kept, and still read.
	write()
	away := filepath.Join(elsewhere, "out", "game.slim.zip")
	if out, code := slimOut("-delete", pkg, "-o", "out/"); code != 1 || !strings.HasSuffix(out, pkg+": not deleted, as its copy "+away+" is not beside it, where the server would read the copy in its place\n") || !exists(pkg) || !exists(away) {
		t.Errorf("-o elsewhere: %d\n%s", code, out)
	}
	restarted("-o elsewhere")
	// -o in the stories folder, beside the game's folder, not in it: kept too.
	if out, code := slimOut("-delete", pkg, "-o", filepath.Join(stories, "alice.slim.zip")); code != 1 || !strings.Contains(out, "is not beside it") || !exists(pkg) {
		t.Errorf("-o the stories folder: %d\n%s", code, out)
	}
	os.Remove(filepath.Join(stories, "alice.slim.zip"))
	restarted("-o the stories folder")
	// -o beside it, by another name: deleted.
	if out, code := slimOut("-delete", pkg, "-o", filepath.Join(game, "bob.zip")); code != 0 || !strings.HasSuffix(out, pkg+": deleted\n") || exists(pkg) {
		t.Errorf("-o beside: %d\n%s", code, out)
	}
	restarted("-o beside")
}

// TestForgetSharedPkg: a package -delete deletes is no longer held open
// by the registry, as Windows deletes no open file, by whatever path it
// was opened by.
func TestForgetSharedPkg(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	writeFiles(t, dir, map[string]string{"g.apk": appAPK(t, "org.example.alice", aliceAssets())})
	files, err := sharedFiles("g.apk")
	if err != nil {
		t.Fatal(err)
	}
	files.release()
	forgetSharedPkg(filepath.Join(dir, "g.apk"))
	if !files.isClosed() || sharedOpen("g.apk") {
		t.Error("still open")
	}
}
