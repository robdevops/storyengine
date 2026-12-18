package main

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// gameStory is a Twee story of the folder tests, titled title, with
// hello as its first line and a choice: to the gate, or the end.
func gameStory(title, hello string) string {
	return ":: StoryTitle\n" + title + "\n\n:: Start\n" + hello + "\n" +
		"<<choice [[Wait for Bob|Gate]]>> | <<choice [[Leave|Bye]]>>\n\n" +
		":: Gate\nBob is at the gate.\n<<choice [[Go in|Bye]]>> | <<choice [[Wait|Gate]]>>\n\n" +
		":: Bye\nBye from Alice.\n"
}

// writeFiles writes files, by name, in dir, which it creates.
func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, src := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// writeGames writes two games in folders of their own in dir, orchard and
// harbour, each a Story_XX.txt in English and German with the same file
// names, and an add-on for each English one.
func writeGames(t *testing.T, dir string) {
	t.Helper()
	writeFiles(t, filepath.Join(dir, "orchard"), map[string]string{
		"Story_en.txt":      gameStory("The Orchard", "Hello from the orchard, Alice here."),
		"Story_de.txt":      gameStory("Der Obstgarten", "Hallo aus dem Obstgarten."),
		"Story_en.add.twee": ":: StoryEndings\n[[Home|Bye]]\n",
	})
	writeFiles(t, filepath.Join(dir, "harbour"), map[string]string{
		"Story_en.txt":      gameStory("The Harbour", "Hello from the harbour, Bob here."),
		"Story_de.txt":      gameStory("The Harbour", "Hallo vom Hafen."),
		"Story_EN.add.twee": ":: StoryEndings\n[[Ashore|Bye]]\n",
	})
}

// TestTweeFolders: a folder of Twee files is a story in each language,
// its id the folder's name and the language, listed as one under one
// title; two games whose files have the same names don't clash, and each
// file takes the add-on beside it.
func TestTweeFolders(t *testing.T) {
	r := newRig(t, nil)
	writeGames(t, filepath.Join(r.dir, "stories"))
	r.restart(nil)
	for _, id := range []string{"orchard_en", "orchard_de", "harbour_en", "harbour_de", "test"} {
		if r.s.stories[id] == nil {
			t.Fatalf("no story %s:\n%s", id, r.logs)
		}
	}
	if len(r.s.stories) != 5 {
		t.Fatalf("%d stories", len(r.s.stories))
	}
	if got := r.s.stories["orchard_de"].Title; got != "The Orchard" { // a tie: the English title
		t.Errorf("orchard_de's title %q", got)
	}
	list := r.listPost(aliceDM, alice)
	var labels []string
	for _, row := range list.Buttons {
		labels = append(labels, row[0].Label)
		if row[0].Data != "s:test" && len(row) != 2 {
			t.Errorf("no language flag: %+v", row)
		}
	}
	if !slices.Contains(labels, "The Orchard") || !slices.Contains(labels, "The Harbour") || len(labels) != 3 {
		t.Fatalf("list %q", labels)
	}

	for _, game := range []struct{ id, hello, end string }{
		{"orchard_en", "Hello from the orchard, Alice here.", "— The End: Home —"},
		{"harbour_en", "Hello from the harbour, Bob here.", "— The End: Ashore —"},
	} {
		r.story(game.id, aliceDM, alice, false)
		r.clock.advance(time.Minute)
		if p := r.posts(); len(p) != 1 || !strings.HasPrefix(p[0], game.hello+"\n") {
			t.Fatalf("%s: start %q", game.id, p)
		}
		r.pick("2", aliceDM, alice)
		r.clock.advance(time.Minute)
		if p := r.posts(); len(p) != 2 || p[0] != "Bye from Alice." || !strings.HasPrefix(p[1], game.end+"\n1 of 1 endings found.") {
			t.Fatalf("%s: the end %q", game.id, p)
		}
	}
	r.story(`"The Orchard" de`, aliceDM, alice, false)
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) != 1 || !strings.HasPrefix(p[0], "Hallo aus dem Obstgarten.\n") {
		t.Fatalf("by title and language %q", p)
	}
}

// TestTweeFolderCheck: storyengine check takes a folder of Twee files,
// a file in it or its add-on, and says what it leaves out: a second file
// for a language, Twee files beside waypoints files, and a language whose
// id a file beside the folder has.
func TestTweeFolderCheck(t *testing.T) {
	dir := t.TempDir()
	writeGames(t, dir)
	g := filepath.Join(dir, "orchard")
	var out bytes.Buffer
	if code := checkFiles([]string{"-v", g}, &out); code != 0 ||
		!strings.Contains(out.String(), "Story_en.txt: ok, 5 passages, 1 endings") ||
		!strings.Contains(out.String(), "Story_de.txt: ok, 4 passages, 1 endings") ||
		!strings.Contains(out.String(), "its languages' titles differ") {
		t.Errorf("folder: %d\n%s", code, out.String())
	}
	out.Reset()
	if code := checkFiles([]string{"-v", filepath.Join(g, "Story_en.add.twee")}, &out); code != 0 || strings.Count(out.String(), ": ok,") != 1 || !strings.Contains(out.String(), "Story_en.txt: ok") {
		t.Errorf("add-on: %d\n%s", code, out.String())
	}

	writeFiles(t, g, map[string]string{"Other.en.twee": gameStory("The Orchard", "Hi."), "Story.txt": gameStory("The Orchard", "Hi there.")})
	writeFiles(t, dir, map[string]string{"orchard_de.twee": gameStory("Elsewhere", "Hi.")})
	vs, notes := scanFolder(g)
	var ids []string
	for _, v := range vs {
		ids = append(ids, v.id)
	}
	if !slices.Equal(ids, []string{"orchard", "orchard_de", "orchard_en"}) || len(notes) != 1 || !strings.Contains(notes[0], "Story_en.txt: left out: Other.en.twee is story orchard_en too") {
		t.Errorf("ids %q, notes %q", ids, notes)
	}

	// A .txt with no passage, notes or a licence, is no story, whatever
	// its name.
	writeFiles(t, filepath.Join(dir, "meadow"), map[string]string{"Story_en.txt": gameStory("Meadow", "Hi."), "notes.txt": "Alice wrote these notes.\n", "Readme_en.txt": "Bob's readme.\n"})
	vs, notes = scanFolder(filepath.Join(dir, "meadow"))
	if len(vs) != 1 || vs[0].id != "meadow_en" || len(notes) != 2 || !strings.Contains(notes[0], "Readme_en.txt: ignored, as it has no :: passage line") || !strings.Contains(notes[1], "notes.txt: ignored") {
		t.Errorf("stray text files: %+v, notes %q", vs, notes)
	}
	out.Reset()
	if code := checkFiles([]string{"-v", filepath.Join(dir, "meadow")}, &out); code != 0 {
		t.Errorf("stray text files, check: %d\n%s", code, out.String())
	}

	out.Reset()
	checkFiles([]string{"-v", g}, &out)
	if !strings.Contains(out.String(), "Story_de.txt: left out: orchard_de.twee, beside the folder, is story orchard_de too") {
		t.Errorf("a clash:\n%s", out.String())
	}

	writeFiles(t, filepath.Join(dir, "garden"), map[string]string{"waypoints_en.json": `{"Start": [{"type": "text", "js": "\"Hi.\";"}]}`, "categories_en.json": "[]", "Story_en.txt": gameStory("Garden", "Hi.")})
	out.Reset()
	if code := checkFiles([]string{"-v", filepath.Join(dir, "garden")}, &out); code != 0 || !strings.Contains(out.String(), "garden: "+looseWaypoints) || !strings.Contains(out.String(), "Story_en.txt: ok") {
		t.Errorf("waypoints and Twee: %d\n%s", code, out.String()) // the waypoints files, copied out of a package, are not read
	}
}

// TestTweeFolderClash: a story file beside a folder keeps its id, and
// the folder's language with that id is left out.
func TestTweeFolderClash(t *testing.T) {
	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	writeGames(t, stories)
	writeStory(t, stories, "orchard_de", gameStory("Elsewhere", "Bob, elsewhere."))
	r.restart(nil)
	if st := r.s.stories["orchard_de"]; st == nil || st.Title != "Elsewhere" || r.s.stories["orchard_en"] == nil {
		t.Fatalf("orchard_de %+v", st)
	}
	if !strings.Contains(r.logs.String(), `story file "orchard/Story_de.txt" left out: "orchard_de.twee" has the same story id`) {
		t.Errorf("log:\n%s", r.logs)
	}
}

// TestTweeFolderMovedSaves: a story played as a file in the stories
// folder, then moved into a folder of its own, keeps its saves under its
// new id, also when another game's file had the same name: the one whose
// passages the saves name.
func TestTweeFolderMovedSaves(t *testing.T) {
	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	writeFiles(t, stories, map[string]string{"Story_en.txt": gameStory("The Orchard", "Hello from the orchard, Alice here.")})
	r.restart(nil)
	r.story("story_en", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	r.pick("2", aliceDM, alice)
	r.clock.advance(time.Minute)
	r.story("story_en", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	r.pick("1", aliceDM, alice) // at the gate
	r.clock.advance(time.Minute)
	r.posts()

	writeFiles(t, filepath.Join(stories, "orchard"), map[string]string{"Story_en.txt": gameStory("The Orchard", "Hello from the orchard, Alice here.")})
	writeFiles(t, filepath.Join(stories, "harbour"), map[string]string{"Story_en.txt": ":: StoryTitle\nThe Harbour\n\n:: Start\nBob waves.\n"})
	os.Remove(filepath.Join(stories, "Story_en.txt"))
	r.restart(nil)
	c := r.chatState(aliceDM)
	if c.Play == nil || c.Play.Story != "orchard_en" || c.Play.Passage != "Gate" || !slices.Equal(c.Found["orchard_en"], []string{"Bye"}) || c.Found["story_en"] != nil {
		t.Fatalf("after the move: %+v\n%s", c, r.logs)
	}
	r.pick("1", aliceDM, alice)
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) != 2 || p[0] != "Bye from Alice." || !strings.Contains(p[1], "1 of 1 endings found.") {
		t.Fatalf("played on %q", p)
	}
}

// TestTweeFolderUnreadKeepsSaves: a story file still in the stories
// folder keeps its saves even when it can't be read, though a folder's
// file has its name.
func TestTweeFolderUnreadKeepsSaves(t *testing.T) {
	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	writeFiles(t, stories, map[string]string{"Story_en.txt": gameStory("The Orchard", "Hello from the orchard, Alice here.")})
	r.restart(nil)
	r.story("story_en", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	r.pick("2", aliceDM, alice)
	r.clock.advance(time.Minute)
	r.posts()

	writeFiles(t, filepath.Join(stories, "orchard"), map[string]string{"Story_en.txt": gameStory("The Orchard", "Hello from the orchard, Alice here.")})
	file := filepath.Join(stories, "Story_en.txt") // a link to no file: there, but it can't be read
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(r.dir, "gone.txt"), file); err != nil {
		t.Skip(err)
	}
	r.restart(nil)
	if r.s.stories["story_en"] != nil || r.s.stories["orchard_en"] == nil {
		t.Fatalf("stories %v", slices.Sorted(maps.Keys(r.s.stories)))
	}
	c := r.chatState(aliceDM)
	if c.Found["orchard_en"] != nil || !slices.Equal(c.Found["story_en"], []string{"Bye"}) || strings.Contains(r.logs.String(), "saves moved") {
		t.Fatalf("saves moved: %+v\n%s", c, r.logs)
	}
}
