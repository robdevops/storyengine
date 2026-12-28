package main

import (
	"archive/zip"
	"io"
	"log"
	"os"
	"path/filepath"
	"testing"
)

const zippedChat = ":: StoryTitle\nThe gate\n\n:: Start\n[chat Alice]\nAlice: Look at this.\n[picture gate.png: The gate]\n[[Go in|End]]\n\n:: End\n[ending Inside: Home.]\n"

func TestZippedStory(t *testing.T) {
	for name, c := range map[string]struct {
		files map[string]string
		want  int
	}{
		"at the top":          {map[string]string{"gate.twee": "", "media/gate.png": "", "notes/x.txt": ""}, 2},
		"in one folder":       {map[string]string{"gate/gate.json": "", "gate/media/gate.png": "", "__MACOSX/gate/._gate.json": "", "gate/.DS_Store": ""}, 2},
		"a game's app":        {map[string]string{"gate.twee": "", "AndroidManifest.xml": ""}, 0},
		"a game's folder":     {map[string]string{"assets/StoryData_en.txt": ""}, 0},
		"its own assets/":     {map[string]string{"gate/gate.twee": "", "gate/assets/x.psd": ""}, 1},
		"only pictures":       {map[string]string{"media/gate.png": ""}, 0},
		"names that climb up": {map[string]string{"gate.twee": "", "../x.twee": "", "media/../../y.png": "", "media/a\\b.png": "", "/z.twee": ""}, 1},
	} {
		pkg := filepath.Join(t.TempDir(), "x.zip")
		if err := os.WriteFile(pkg, []byte(zipOf(t, c.files)), 0o600); err != nil {
			t.Fatal(err)
		}
		if vs, _ := scanStoryZip(pkg, "x"); c.want == 0 && len(vs) > 0 {
			t.Errorf("%s: read as a chat story", name)
		}
		if got := len(zippedNames(t, pkg)); got != c.want {
			t.Errorf("%s: %d files, want %d", name, got, c.want)
		}
	}
	dropStoryZips()
}

// zippedNames is what zippedStory finds in the zip at pkg.
func zippedNames(t *testing.T, pkg string) map[string]*zip.File {
	t.Helper()
	z, err := zip.OpenReader(pkg)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	return zippedStory(&z.Reader)
}

// A zip from a stories library, dropped beside the other stories, is read
// with its pictures, and what is unpacked goes when the zip does.
func TestServerReadsZippedStory(t *testing.T) {
	state := t.TempDir()
	dir := filepath.Join(state, "stories")
	pkg := filepath.Join(dir, "the-gate.zip")
	writeFiles(t, dir, map[string]string{"the-gate.zip": zipOf(t, map[string]string{"gate_en.twee": zippedChat, "media/gate.png": pngA})})
	open := func() *server {
		t.Helper()
		s, _, err := openServer(config{StoryDir: dir, StateDir: state}, realClock{}, log.New(io.Discard, "", 0))
		if err != nil {
			t.Fatal(err)
		}
		if s.loadStories() == nil {
			oldStoryZips()
		}
		return s
	}
	kept := func() int {
		n, _ := filepath.Glob(filepath.Join(filepath.Dir(apkDir()), "zipped", "*"))
		return len(n)
	}
	s := open()
	if len(s.stories) != 1 {
		t.Fatalf("%d stories, want 1", len(s.stories))
	}
	for _, st := range s.stories {
		if st.Title != "The gate" || st.Picture == nil {
			t.Fatalf("title %q, pictures %v", st.Title, st.Picture != nil)
		}
		if b, err := st.Picture.Open("gate.png"); err != nil || string(b) != pngA {
			t.Errorf("its picture: %d bytes, %v", len(b), err)
		}
	}
	if open(); kept() != 1 {
		t.Errorf("%d folders kept, want 1", kept())
	}
	if err := os.WriteFile(pkg, []byte(zipOf(t, map[string]string{"gate_en.twee": zippedChat + "\n", "media/gate.png": pngA})), 0o600); err != nil {
		t.Fatal(err)
	}
	// a reload keeps the old text, and so the folder its pictures are in
	if _, err := s.reloadProgress(nil); err != nil {
		t.Fatal(err)
	}
	for _, st := range s.stories {
		if b, err := st.Picture.Open("gate.png"); err != nil || string(b) != pngA {
			t.Errorf("its picture after a reload: %d bytes, %v", len(b), err)
		}
	}
	if open(); kept() != 1 {
		t.Errorf("%d folders kept after an update, want 1", kept())
	}
	os.Remove(pkg)
	if s := open(); len(s.stories) != 0 || kept() != 0 {
		t.Errorf("%d stories and %d folders after the zip is gone", len(s.stories), kept())
	}
}
