package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/story"
)

// withGames makes games the built-in games, and titles their full
// titles, for the rest of t.
func withGames(t *testing.T, games []known, titles []string) {
	t.Helper()
	was, wasTitles := knownGames, fullTitles
	knownGames, fullTitles = games, titles
	t.Cleanup(func() { knownGames, fullTitles = was, wasTitles })
}

// The invented games of these tests: one titled in full, its app naming
// it "Alice and Bob"; one titled in full whose story has a title of its
// own; and one not titled.
var fullTitleGames = []known{
	{"Sea tales", "2019-03-07", []string{"Garden Tales: Alice and Bob", "aliceark"}},
	{"Sea tales", "2019-04-01", []string{"Garden Tales: Bob's Boat", "bobboat"}},
	{"Sea tales", "2019-05-01", []string{"Carol's Kite", "carolkite"}},
}

var fullTitleNames = []string{"Garden Tales: Alice and Bob", "Garden Tales: Bob's Boat"}

// TestAppTitleFull: the English story of a titled game, whose title is
// its app's name, takes the game's full title; its other languages keep
// the app's names; a story's own StoryTitle, and a game not titled, keep
// theirs.
func TestAppTitleFull(t *testing.T) {
	withGames(t, fullTitleGames, fullTitleNames)
	root := t.TempDir()
	writeFiles(t, filepath.Join(root, "aliceark"), map[string]string{"g.apk": headerApp(t, headerDex(true), headerLayout())})
	writeFiles(t, filepath.Join(root, "bobboat"), map[string]string{"g.apk": headerApp(t, headerDex(true), headerLayout(), "Bob's Garden")})
	writeFiles(t, filepath.Join(root, "carolkite"), map[string]string{"g.apk": headerApp(t, headerDex(true), headerLayout())})
	read := func(form string) map[string]*story.Story {
		vs, _ := scanFolder(filepath.Join(root, form))
		out := map[string]*story.Story{}
		for _, v := range vs {
			st, err := readVariant(v)
			if err != nil {
				t.Fatalf("%s %s: %v", form, v.id, err)
			}
			out[v.id] = st
		}
		return out
	}
	full := func(st *story.Story) bool {
		for _, d := range st.Derived {
			if strings.HasPrefix(d, "derived title: the game's full English title") {
				return true
			}
		}
		return false
	}
	a := read("aliceark")
	if en, fr := a["aliceark_en"], a["aliceark_fr"]; en == nil || fr == nil || en.Title != "Garden Tales: Alice and Bob" || fr.Title != "Le Jardin" || !full(en) || full(fr) {
		t.Errorf("titled game: %+v", a)
	}
	b := read("bobboat")
	if en, fr := b["bobboat_en"], b["bobboat_fr"]; en == nil || fr == nil || en.Title != "Bob's Garden" || fr.Title != "Bob's Garden" || full(en) {
		t.Errorf("its own title: %+v", b)
	}
	c := read("carolkite")
	if en, fr := c["carolkite_en"], c["carolkite_fr"]; en == nil || fr == nil || en.Title != "Alice and Bob" || fr.Title != "Le Jardin" || full(en) {
		t.Errorf("not titled: %+v", c)
	}
}

// TestPackageGame: a package's story is its game's by its id without its
// language, or, in a game folder named anything, by the id its app gives
// a dropped-in package; only an English one takes the full title.
func TestPackageGame(t *testing.T) {
	withGames(t, fullTitleGames, fullTitleNames)
	byKey := knownByKey(fullTitleGames)
	for _, c := range []struct {
		id, app, want string
	}{
		{"aliceark_de", "", "Garden Tales: Alice and Bob"},
		{"garden_en", "com.example.aliceark", "Garden Tales: Alice and Bob"},
		{"garden_en", "com.example.garden", ""},
		{"carolkite", "", "Carol's Kite"},
	} {
		g, found := packageGame(byKey, c.id, c.app)
		if got := g.keys; (c.want == "") == found || found && got[0] != c.want {
			t.Errorf("%s of %q: %v %v, want %q", c.id, c.app, got, found, c.want)
		}
	}
	for _, c := range []struct {
		id, app, title string
		full           bool
	}{
		{"aliceark_en", "", "Garden Tales: Alice and Bob", true},
		{"garden_en", "com.example.aliceark", "Garden Tales: Alice and Bob", true},
		{"aliceark", "", "Garden Tales: Alice and Bob", true},
		{"aliceark_de", "", "Alice und Bob", false},
		{"carolkite_en", "", "Alice und Bob", false},
		{"dave_en", "", "Alice und Bob", false},
	} {
		if title, full := appTitle(fullTitleGames, c.id, c.app, "Alice und Bob"); title != c.title || full != c.full {
			t.Errorf("%s of %q: %q %v, want %q %v", c.id, c.app, title, full, c.title, c.full)
		}
	}
}

// TestShareFullTitle: a titled game's full title, its English story's,
// is the one its languages share, though most have another; a game with
// none shares the title most have; neither changes the others' titles
// before they share.
func TestShareFullTitle(t *testing.T) {
	withGames(t, fullTitleGames, fullTitleNames)
	sts := func(titles ...string) []*story.Story {
		var out []*story.Story
		for _, s := range titles {
			out = append(out, &story.Story{Title: s})
		}
		return out
	}
	ids := []string{"aliceark_de", "aliceark_en", "aliceark_fr", "aliceark_ja"}
	s := sts("Alice and Bob", "Garden Tales: Alice and Bob", "Alice and Bob", "Le Jardin")
	if !shareTitle(ids, s) {
		t.Error("titles differ: want true")
	}
	for i, st := range s {
		if st.Title != "Garden Tales: Alice and Bob" {
			t.Errorf("%s: %q", ids[i], st.Title)
		}
	}
	s = sts("Alice and Bob", "Bob and Alice", "Alice and Bob", "Le Jardin") // English, not a full title, is outvoted
	shareTitle(ids, s)
	for i, st := range s {
		if st.Title != "Alice and Bob" {
			t.Errorf("not titled: %s: %q", ids[i], st.Title)
		}
	}
	s = sts("Garden Tales: Alice and Bob", "Alice and Bob", "Alice and Bob", "Le Jardin") // a full title, but the German one's
	shareTitle(ids, s)
	for i, st := range s {
		if st.Title != "Alice and Bob" {
			t.Errorf("full title not English: %s: %q", ids[i], st.Title)
		}
	}
}

// TestTitledByShortName: /story finds a titled game by its full title and
// by its app's name, which it had before; a story titled so itself is the
// one that name finds; the list shows the game once, under its heading,
// by its full title, its other languages' titles nowhere.
func TestTitledByShortName(t *testing.T) {
	withGames(t, fullTitleGames, fullTitleNames)
	r := newRig(t, nil)
	writeFiles(t, filepath.Join(r.dir, "stories", "aliceark"), map[string]string{"g.apk": headerApp(t, headerDex(true), headerLayout())})
	r.restart(nil)
	if st := r.s.stories["aliceark_fr"]; st == nil || st.Title != "Garden Tales: Alice and Bob" || st.Category != "Sea tales" {
		t.Fatalf("aliceark_fr: %+v", st)
	}
	list := words(r.story("", aliceDM, alice, false))
	if strings.Count(list, "Garden Tales: Alice and Bob") != 1 || strings.Contains(list, "Le Jardin") || !strings.Contains(list, "Sea tales") {
		t.Errorf("list %q", list)
	}
	for _, name := range []string{"Garden Tales: Alice and Bob", "alice and bob", "Alice and Bob fr"} {
		got := words(r.story(name, aliceDM, alice, false))
		if !strings.Contains(got, "Garden Tales: Alice and Bob") || strings.Contains(got, "There's no story") {
			t.Errorf("%s: %q", name, got)
		}
		r.story("stop", aliceDM, alice, false)
	}
	writeStory(t, filepath.Join(r.dir, "stories"), "other", ":: StoryTitle\nAlice and Bob\n\n:: Start\nHello.\n")
	r.restart(nil)
	if got := words(r.story("alice and bob", aliceDM, alice, false)); !strings.HasPrefix(got, "Starting 📖 Alice and Bob\n") {
		t.Errorf("a story titled so: %q", got)
	}
}

// TestFullTitlesKnown: each of fullTitles is a built-in game's first key,
// with a colon before its app's name.
func TestFullTitlesKnown(t *testing.T) {
	for _, title := range fullTitles {
		if !fullTitle(knownGames, title) || shortTitle(knownGames, title) == "" {
			t.Errorf("%q: not a built-in game's first key, or no colon", title)
		}
	}
}
