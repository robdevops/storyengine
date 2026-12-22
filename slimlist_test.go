package main

import (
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
