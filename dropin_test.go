package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/storyengine/internal/axml/axmltest"
)

// appAPK is an APK of the app with the package id app, holding assets.
func appAPK(t *testing.T, app string, assets map[string]string) string {
	files := map[string]string{"AndroidManifest.xml": string(axmltest.Manifest(app, true, false)), "classes.dex": "dex"}
	for name, src := range assets {
		files["assets/"+name] = src
	}
	return zipOf(t, files)
}

// TestAppStoryIDs: an app's package id gives ids from its last part,
// without the store's words, then its last two parts, and so on.
func TestAppStoryIDs(t *testing.T) {
	for app, want := range map[string][]string{
		"org.example.alice.google":               {"alice", "example-alice", "org-example-alice"},
		"org.example.alicegoog":                  {"alice", "example-alice", "org-example-alice"},
		"org.example.bob_garden.android":         {"bob-garden", "example-bob-garden", "org-example-bob-garden"},
		"org.example.Bob.app":                    {"bob", "example-bob", "org-example-bob"},
		"org.example.goog":                       {"example", "org-example"},
		"org.example.gpgoog":                     {"gpgoog", "example-gpgoog", "org-example-gpgoog"},
		"org.example.alice.go":                   {"go", "alice-go", "example-alice-go", "org-example-alice-go"},
		"org.example.roleplay":                   {"roleplay", "example-roleplay", "org-example-roleplay"},
		"org.example.bobsapp.play":               {"bobsapp", "example-bobsapp", "org-example-bobsapp"},
		"org.example.alicewhowalkedallday":       {"alicewhowalkedallday", "example-alicewhowalkedallday"},
		"org.averyveryverylongcompanyname.alice": {"alice", "eryverylongcompanyname-alice"},
		"__":                                     nil,
		"":                                       nil,
	} {
		if got := appStoryIDs(app); !slices.Equal(got, want) {
			t.Errorf("%q: %q, want %q", app, got, want)
		}
		for _, id := range appStoryIDs(app) {
			if !validStoryID(extraID(id+"_en", 99)) {
				t.Errorf("%q: %s.extra99_en is no id", app, id)
			}
		}
	}
}

// TestDroppedIn: a package file in the stories folder itself is read, its
// id made from its app's package id, the same when the file is renamed,
// else from the file's name; add-ons beside it are named after the id or
// the file; a second package of one app is left out, the first by name in
// any case read.
func TestDroppedIn(t *testing.T) {
	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	bob := map[string]string{"StoryData_en.txt": gameStory("Bob's Garden", "Hi from Bob.")}
	writeFiles(t, stories, map[string]string{
		"alice v2.apk":           appAPK(t, "org.example.alice.google", aliceAssets()),
		"Alice v3.xapk":          zipOf(t, map[string]string{"base.apk": appAPK(t, "org.example.alice.google", aliceAssets())}),
		"Bob Garden.zip":         splitZip(t, bob),
		"carol.apk":              appAPK(t, "org.example.carol", map[string]string{"StoryData_en.txt": gameStory("Carol", "Hi.")}),
		"Eve.apk":                appAPK(t, "__", map[string]string{"StoryData_en.txt": gameStory("Eve", "Hi.")}),
		"._dana.zip":             "AppleDouble",
		"alice_en.add.twee":      ":: StoryEndings\n[[Home|Bye]]\n",
		"Bob Garden_en.add.twee": ":: StoryEndings\n[[Garden|Bye]]\n",
	})
	want := []string{"alice", "alice_de", "alice_en", "bob-garden_en", "carol_en", "eve_en"}
	r.restart(nil)
	if got := storyIDs(r); !slices.Equal(got, want) {
		t.Fatalf("ids %q\n%s", got, r.logs)
	}
	if e, _ := r.s.stories["alice_en"].Ending("Bye"); e.Text != "Home" {
		t.Errorf("alice_en's add-on, by id: ending %q", e.Text)
	}
	if e, _ := r.s.stories["bob-garden_en"].Ending("Bye"); e.Text != "Garden" {
		t.Errorf("bob-garden_en's add-on, by file: ending %q", e.Text)
	}
	if got := r.s.stories["alice_de"].Title; got != "Alice at the Gate" {
		t.Errorf("alice_de's title %q", got)
	}
	if !strings.Contains(r.logs.String(), "story packages in the stories folder: 1 package note; run storyengine check -v") || strings.Contains(r.logs.String(), "dana") {
		t.Errorf("log:\n%s", r.logs)
	}
	var out bytes.Buffer
	checkFiles([]string{"-v", filepath.Join(stories, "Alice v3.xapk")}, &out)
	if want := "Alice v3.xapk: left out: it is the same app as alice v2.apk, org.example.alice.google\n"; !strings.HasSuffix(out.String(), "Alice v3.xapk: no story in it\n") || !strings.Contains(out.String(), want) {
		t.Errorf("check:\n%s", out.String())
	}
	r.story("alice_en", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) == 0 || !strings.HasPrefix(p[0], "Hello, Bob here.") {
		t.Errorf("played %q", p)
	}

	if err := os.Rename(filepath.Join(stories, "alice v2.apk"), filepath.Join(stories, "zz.apk")); err != nil {
		t.Fatal(err)
	}
	r.restart(nil)
	if got := storyIDs(r); !slices.Equal(got, want) || r.chatState(aliceDM).Play == nil {
		t.Errorf("renamed: ids %q\n%s", got, r.logs)
	}
}

// TestDroppedInClash: two apps that want one id each take their next,
// whatever their files' names, so a rename moves no saves to the other
// game; the log and check say why.
func TestDroppedInClash(t *testing.T) {
	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	writeFiles(t, stories, map[string]string{
		"b.apk": appAPK(t, "org.example.alice", map[string]string{"StoryData_en.txt": gameStory("Example Alice", "Hi.")}),
		"a.apk": appAPK(t, "org.other.alice", map[string]string{"StoryData_en.txt": gameStory("Other Alice", "Hi.")}),
	})
	want := []string{"example-alice_en", "other-alice_en"}
	r.restart(nil)
	if got := storyIDs(r); !slices.Equal(got, want) || r.s.stories["example-alice_en"].Title != "Example Alice" {
		t.Fatalf("ids %q\n%s", got, r.logs)
	}
	if !strings.Contains(r.logs.String(), `story package "b.apk": story id example-alice, not alice: a.apk, beside it, wants it too`) {
		t.Errorf("log:\n%s", r.logs)
	}
	if err := os.Rename(filepath.Join(stories, "a.apk"), filepath.Join(stories, "z.apk")); err != nil {
		t.Fatal(err)
	}
	r.restart(nil)
	if got := storyIDs(r); !slices.Equal(got, want) || r.s.stories["example-alice_en"].Title != "Example Alice" {
		t.Errorf("renamed: ids %q\n%s", got, r.logs)
	}
}

// TestDroppedInTaken: a package's id a folder or story file in the
// stories folder has, in any language, is taken: it takes its next, and
// a package with none left is left out.
func TestDroppedInTaken(t *testing.T) {
	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	writeFiles(t, stories, map[string]string{
		"a.apk":       appAPK(t, "org.example.alice", map[string]string{"StoryData_en.txt": gameStory("Alice", "Hi.")}),
		"b.apk":       appAPK(t, "alice", map[string]string{"StoryData_en.txt": gameStory("Alice", "Hi.")}),
		"c.apk":       appAPK(t, "org.example.bob", aliceAssets()),
		"alice.txt":   gameStory("Alice", "Hi."),
		"bob_de.twee": gameStory("Bob", "Hi."),
	})
	writeFiles(t, filepath.Join(stories, "example-alice"), map[string]string{"StoryData_en.txt": gameStory("Alice", "Hi.")})
	r.restart(nil)
	want := []string{"alice", "bob_de", "example-alice_en", "example-bob", "example-bob_de", "example-bob_en", "org-example-alice_en"}
	if got := storyIDs(r); !slices.Equal(got, want) {
		t.Errorf("ids %q\n%s", got, r.logs)
	}
	var out bytes.Buffer
	checkFiles([]string{"-v", filepath.Join(stories, "b.apk")}, &out)
	if !strings.Contains(out.String(), "b.apk: left out: a folder, story file or other package here has or wants each id it could take: alice\n") {
		t.Errorf("check:\n%s", out.String())
	}
	out.Reset()
	checkFiles([]string{"-v", filepath.Join(stories, "c.apk")}, &out)
	if !strings.Contains(out.String(), "c.apk: story id example-bob, not bob: bob_de.twee, beside it, has it\n") {
		t.Errorf("check:\n%s", out.String())
	}
}

// TestDroppedInFolderApp: a package in the stories folder of an app a
// game folder's package is is left out, with a note.
func TestDroppedInFolderApp(t *testing.T) {
	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	writeFiles(t, filepath.Join(stories, "mygame"), map[string]string{"game.apk": appAPK(t, "org.example.alice", aliceAssets())})
	writeFiles(t, stories, map[string]string{"dropped.apk": appAPK(t, "org.example.alice", aliceAssets())})
	r.restart(nil)
	if got := storyIDs(r); !slices.Equal(got, []string{"mygame", "mygame_de", "mygame_en"}) {
		t.Errorf("ids %q\n%s", got, r.logs)
	}
	var out bytes.Buffer
	checkFiles([]string{"-v", filepath.Join(stories, "dropped.apk")}, &out)
	if !strings.Contains(out.String(), "dropped.apk: left out: it is the same app as the game folder mygame/, org.example.alice\n") {
		t.Errorf("check:\n%s", out.String())
	}
}

// TestDroppedInAddOns: an add-on is one story's: named after a package's
// id, it is not another's by its file's name, nor is a story file's.
func TestDroppedInAddOns(t *testing.T) {
	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	en := map[string]string{"StoryData_en.txt": gameStory("Alice", "Hi.")}
	writeFiles(t, stories, map[string]string{
		"alice.zip":         appAPK(t, "org.example.bob", en),
		"x.zip":             appAPK(t, "org.example.alice", en),
		"carol.zip":         appAPK(t, "org.example.dave", en),
		"carol_en.twee":     gameStory("Carol", "Hi."),
		"alice_en.add.twee": ":: StoryEndings\n[[Home|Bye]]\n",
		"carol_en.add.twee": ":: StoryEndings\n[[Porch|Bye]]\n",
	})
	r.restart(nil)
	for id, want := range map[string]string{"alice_en": "Home", "bob_en": "", "dave_en": "", "carol_en": "Porch"} {
		if e, _ := r.s.stories[id].Ending("Bye"); e.Text != want {
			t.Errorf("%s: ending %q, want %q\n%s", id, e.Text, want, r.logs)
		}
	}
}

// TestDroppedInCheck: check of a package file in a folder named stories,
// or in STORY_DIR, reads it as the engine does, its add-on beside it too;
// in another folder it is that folder's game package.
func TestDroppedInCheck(t *testing.T) {
	root := t.TempDir()
	stories := filepath.Join(root, "stories")
	writeFiles(t, stories, map[string]string{
		"game.apk":         appAPK(t, "org.example.alice", aliceAssets()),
		"game_en.add.twee": ":: StoryEndings\n[[Home|Bye]]\n",
	})
	var out bytes.Buffer
	checkFiles([]string{"-v", filepath.Join(stories, "game.apk")}, &out)
	for _, want := range []string{"game.apk/assets/StoryData_en.txt: ok", "game.apk/assets/StoryData.txt: ok", "game.apk/assets/StoryData_de.txt: ok"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("no %q in\n%s", want, out.String())
		}
	}
	out.Reset()
	if code := checkFiles([]string{"-v", filepath.Join(stories, "game_en.add.twee")}, &out); code != 0 || strings.Count(out.String(), ": ok,") != 1 || !strings.Contains(out.String(), "StoryData_en.txt: ok") {
		t.Errorf("add-on: %d\n%s", code, out.String())
	}

	other := filepath.Join(root, "tales")
	writeFiles(t, other, map[string]string{"game.apk": appAPK(t, "org.example.alice", aliceAssets()), "bob_en.add.twee": ":: StoryEndings\n[[Home|Bye]]\n"})
	vs, _ := packageVariants(filepath.Join(other, "game.apk"))
	if len(vs) != 3 || vs[0].id != "tales" {
		t.Errorf("a game folder's: %+v", vs)
	}
	t.Setenv("STORY_DIR", other)
	if vs, _ = packageVariants(filepath.Join(other, "game.apk")); len(vs) != 3 || vs[0].id != "alice" {
		t.Errorf("STORY_DIR's: %+v", vs)
	}
}

// TestCheckFolderOfPackages: check on a folder of several packages, not
// the stories folder, reads each package and Twee file in it on its own,
// and leaves out hidden folders and those with no game.
func TestCheckFolderOfPackages(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"a.apk":    appAPK(t, "org.example.alice", aliceAssets()),
		"b.apk":    appAPK(t, "org.example.bob", aliceAssets()),
		"bob.twee": ":: Start\nHello, Bob.\n",
	})
	for _, sub := range []string{"notes", ".cache"} {
		writeFiles(t, filepath.Join(dir, sub), map[string]string{"todo.txt": "Alice"})
	}
	var out bytes.Buffer
	if code := checkFiles([]string{dir}, &out); code != 0 || strings.Count(out.String(), " — 3 languages") != 2 || !strings.Contains(out.String(), "3 stories checked; all can be played") {
		t.Errorf("%d\n%s", code, out.String())
	}
}

// copyStory is a story of n passages after its title and Start, each
// line of the first odd of them Bob's, not Alice's.
func copyStory(title string, n, odd int) string {
	var b strings.Builder
	fmt.Fprintf(&b, ":: StoryTitle\n%s\n\n:: Start\nAlice is here.\n[[On|P1]]\n\n", title)
	for i := 1; i <= n; i++ {
		who := "Alice"
		if i <= odd {
			who = "Bob"
		}
		next := fmt.Sprintf("P%d", i+1)
		if i == n {
			next = "Bye"
		}
		fmt.Fprintf(&b, ":: P%d\n%s says line %d.\n[[On|%s]]\n\n", i, who, i, next)
	}
	b.WriteString(":: Bye\nBye from Alice.\n")
	return b.String()
}

// TestOlderCopy: a game's story file in no language that is an older
// copy of one language's, 90% or more of its passages the same, line
// endings, trailing spaces and a byte order mark aside, is left out, in
// a folder or a package, with a note; the language's story takes its
// saves. Of no language's, or of two, it is a story of its own.
func TestOlderCopy(t *testing.T) {
	en, de := copyStory("Garden", 17, 0), copyStory("Garten", 17, 17) // 20 passages
	old := "\ufeff" + strings.ReplaceAll(strings.ReplaceAll(copyStory("Garden", 17, 1), "\n", " \r\n"), "line 5.", "line 5.\t")
	r := newRig(t, nil)
	dir := filepath.Join(r.dir, "stories", "garden")
	writeFiles(t, dir, map[string]string{"StoryData.txt": old, "StoryData_de.txt": de, "StoryData.add.twee": ":: StoryEndings\n[[Home|Bye]]\n"})
	r.restart(nil)
	if got := storyIDs(r); !slices.Equal(got, []string{"garden", "garden_de"}) {
		t.Fatalf("before: ids %q\n%s", got, r.logs)
	}
	r.story("garden", aliceDM, alice, false)
	r.clock.advance(10 * time.Second)
	r.posts()

	writeFiles(t, dir, map[string]string{"StoryData_en.txt": en})
	r.restart(nil)
	if got := storyIDs(r); !slices.Equal(got, []string{"garden_de", "garden_en"}) {
		t.Fatalf("ids %q\n%s", got, r.logs)
	}
	if p := r.chatState(aliceDM).Play; p == nil || p.Story != "garden_en" {
		t.Errorf("save: %+v\n%s", p, r.logs)
	}
	note := "StoryData.txt: an older copy of the _en story (19 of 20 passages the same); not listed, nor its add-on, StoryData.add.twee"
	for _, f := range []string{dir, filepath.Join(dir, "StoryData.txt"), filepath.Join(dir, "StoryData.add.twee")} {
		var out bytes.Buffer
		if checkFiles([]string{"-v", f}, &out); !strings.Contains(out.String(), note) {
			t.Errorf("check %s:\n%s", f, out.String())
		}
	}
	note = strings.TrimSuffix(note, ", nor its add-on, StoryData.add.twee")

	pkg := filepath.Join(r.dir, "pkg", "garden")
	writeFiles(t, pkg, map[string]string{"game.zip": splitZip(t, map[string]string{"StoryData.txt": old, "StoryData_de.txt": de, "StoryData_en.txt": en})})
	vs, notes := scanFolder(pkg)
	if len(vs) != 2 || !slices.Equal(vs[1].older, []string{"garden", "storydata"}) || len(notes) != 1 || !strings.HasSuffix(notes[0], "assets/"+note) {
		t.Errorf("package: %+v, notes %q", vs, notes)
	}

	for name, langs := range map[string]map[string]string{
		"17 of 20":       {"StoryData.txt": copyStory("Garden", 17, 3), "StoryData_en.txt": en},
		"two languages":  {"StoryData.txt": en, "StoryData_en.txt": en, "StoryData_fr.txt": en},
		"no other story": {"StoryData.txt": en},
	} {
		d := filepath.Join(r.dir, "more", strings.ReplaceAll(name, " ", ""))
		writeFiles(t, d, langs)
		vs, notes := scanFolder(d)
		if len(vs) != len(langs) || len(notes) != 0 {
			t.Errorf("%s: %+v, notes %q", name, vs, notes)
		}
	}
}

// TestFormerly: StorySettings' "formerly:" in an add-on gives a story the
// saves of an id it had before, here a game folder's, now a package in
// the stories folder.
func TestFormerly(t *testing.T) {
	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	assets := map[string]string{"StoryData_en.txt": gameStory("Alice", "Hello, Bob here.")}
	writeFiles(t, filepath.Join(stories, "mygame"), map[string]string{"game.zip": splitZip(t, assets)})
	r.restart(nil)
	r.story("mygame_en", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	r.pick("2", aliceDM, alice)
	r.clock.advance(time.Minute)
	r.posts()

	if err := os.RemoveAll(filepath.Join(stories, "mygame")); err != nil {
		t.Fatal(err)
	}
	writeFiles(t, stories, map[string]string{"game.apk": appAPK(t, "org.example.alice", assets), "alice_en.add.twee": ":: StorySettings\nformerly: MyGame_en\n"})
	r.restart(nil)
	if c := r.chatState(aliceDM); !slices.Equal(c.Found["alice_en"], []string{"Bye"}) || c.Found["mygame_en"] != nil {
		t.Errorf("after the move: %+v\n%s", c.Found, r.logs)
	}

	// Its extra story's saves move with it.
	os.Remove(filepath.Join(stories, "game.apk"))
	assets = map[string]string{"StoryData_en.txt": porchCopy()}
	writeFiles(t, filepath.Join(stories, "mygame"), map[string]string{"game.zip": splitZip(t, assets)})
	r.restart(nil)
	r.story("mygame.extra1_en", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	r.posts()
	if err := os.RemoveAll(filepath.Join(stories, "mygame")); err != nil {
		t.Fatal(err)
	}
	writeFiles(t, stories, map[string]string{"game.apk": appAPK(t, "org.example.alice", assets)})
	r.restart(nil)
	if p := r.chatState(aliceDM).Play; p == nil || p.Story != "alice.extra1_en" {
		t.Errorf("extra story: %+v\n%s", p, r.logs)
	}
}

// porchCopy is a story with an extra story, at Night, as an older copy
// of a language's would be.
func porchCopy() string {
	return porchStory("The Porch", "Alice is on the porch.") + "\n:: StoryExtras\n[[Bob's Night^Bob has a story too.|Night]]\n"
}

// TestOlderCopySaves: when a game's file in no language becomes an older
// copy of a language's, the language's story takes the saves of its id
// before it was in a folder, and its extra story those of its extra's.
func TestOlderCopySaves(t *testing.T) {
	for _, start := range []string{"storydata", "storydata.extra1", "garden.extra1"} {
		r := newRig(t, nil)
		stories := filepath.Join(r.dir, "stories")
		dir := filepath.Join(stories, "garden")
		if strings.HasPrefix(start, "garden") {
			writeFiles(t, dir, map[string]string{"StoryData.txt": porchCopy()})
		} else {
			writeFiles(t, stories, map[string]string{"StoryData.txt": porchCopy()})
		}
		r.restart(nil)
		r.story(start, aliceDM, alice, false)
		r.clock.advance(time.Minute)
		r.posts()
		if p := r.chatState(aliceDM).Play; p == nil || p.Story != start {
			t.Fatalf("%s: before: %+v\n%s", start, p, r.logs)
		}

		os.Remove(filepath.Join(stories, "StoryData.txt"))
		writeFiles(t, dir, map[string]string{"StoryData.txt": porchCopy(), "StoryData_en.txt": porchCopy()})
		r.restart(nil)
		want := "garden_en"
		if strings.HasSuffix(start, ".extra1") {
			want = "garden.extra1_en"
		}
		if p := r.chatState(aliceDM).Play; p == nil || p.Story != want {
			t.Errorf("%s: save %+v, want %s\n%s", start, p, want, r.logs)
		}
	}
}

// TestWaypointsTitle: a waypoints story's languages with their own
// titles are listed as one, by the title most have, on a tie the
// English one's, and check says their titles differ.
func TestWaypointsTitle(t *testing.T) {
	r := newRig(t, nil)
	g := writeGarden(t, filepath.Join(r.dir, "stories"))
	writeFiles(t, g, map[string]string{"garden_de.add.twee": ":: StoryTitle\nDer Garten\n", "garden_en.add.twee": ":: StoryTitle\nThe Garden\n"})
	r.restart(nil)
	if de, en := r.s.stories["garden_de"].Title, r.s.stories["garden_en"].Title; de != "The Garden" || en != "The Garden" {
		t.Errorf("titles %q, %q", de, en)
	}
	var out bytes.Buffer
	if checkFiles([]string{"-v", g}, &out); !strings.Contains(out.String(), "its languages' titles differ") {
		t.Errorf("check:\n%s", out.String())
	}
}
