package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/axml/axmltest"
	"github.com/robdevops/storyengine/internal/chatcode/chattest"
	"github.com/robdevops/storyengine/internal/chatvm/chatvmtest"
	"github.com/robdevops/storyengine/story"
)

// appInkPackage is a zip of split APKs holding the invented compiled-ink
// app of inkAPKFiles, its manifest giving it the package id app.
func appInkPackage(t *testing.T, app string) string {
	t.Helper()
	files := inkAPKFiles()
	files["AndroidManifest.xml"] = string(axmltest.Tree(
		axmltest.Element{Name: "manifest", Attrs: []axmltest.Attr{{Name: "package", Type: 0x03, Str: app}}},
		axmltest.Element{Name: "application", Attrs: []axmltest.Attr{{Res: 0x01010001, Type: 1, Data: 0x7f080001}}}))
	return splitPackage(t, files, false)
}

// idKeys is the keys of g that are story ids an app's package id gives,
// not titles.
func idKeys(g known) []string {
	var out []string
	for _, k := range g.keys {
		if ids := appStoryIDs("org.example." + k); len(ids) > 0 && ids[0] == k {
			out = append(out, k)
		}
	}
	return out
}

// TestKnownPackageIDs: each variant NAME_xx of a compiled-ink package
// whose package id gives a built-in game's id key gets the game's
// heading and date, whatever its title, in every language it has.
func TestKnownPackageIDs(t *testing.T) {
	tested := 0
	for _, g := range knownGames {
		for _, k := range idKeys(g) {
			t.Run(k, func(t *testing.T) {
				r := newRig(t, nil)
				stories := filepath.Join(r.dir, "stories")
				writeFiles(t, stories, map[string]string{"bob.apks": appInkPackage(t, "org.example."+k)})
				r.restart(nil)
				want := []string{k + "_en", k + "_fr"}
				if got := storyIDs(r); !slices.Equal(got, want) {
					t.Fatalf("ids %q, want %q\n%s", got, want, r.logs)
				}
				date, ok := story.ParseDate(g.released)
				if !ok {
					t.Fatalf("date %q", g.released)
				}
				for _, id := range want {
					st := r.s.stories[id]
					if st.Category != g.heading || !st.Released.Equal(date) {
						t.Errorf("%s (title %q): heading %q, released %v; want %q, %v", id, st.Title, st.Category, st.Released, g.heading, date)
					}
				}
			})
			tested++
		}
	}
	if tested == 0 {
		t.Fatal("no built-in game is found by a package id")
	}
}

// otherPackageGame is the compiled-ink game in the list: the one entry
// under Other that a package id finds.
func otherPackageGame(t *testing.T) known {
	t.Helper()
	var found []known
	for _, g := range knownGames {
		if g.heading == otherHeading && len(idKeys(g)) == 1 {
			found = append(found, g)
		}
	}
	if len(found) != 1 {
		t.Fatalf("%d entries under Other found by a package id, want 1", len(found))
	}
	g := found[0]
	if len(g.keys) != 2 || g.keys[1] != idKeys(g)[0] {
		t.Fatalf("entry %q: want its title, then its id key", g)
	}
	return g
}

// TestKnownOtherPackage: the compiled-ink game in the list, found by its
// package id, is listed under Other with its release date.
func TestKnownOtherPackage(t *testing.T) {
	g := otherPackageGame(t)
	date, ok := story.ParseDate(g.released)
	if !ok {
		t.Fatalf("date %q", g.released)
	}
	k := g.keys[1]
	sts := map[string]*story.Story{k + "_de": {Title: "Alice und Bob"}, k + "_ja": {Title: "Bob"}, "alice_en": {Title: "Alice"}}
	addKnown(sts, knownGames, map[string]bool{k + "_de": true, k + "_ja": true, "alice_en": true}, nil)
	for id, want := range map[string]string{k + "_de": otherHeading + " " + date.Format("2006-01-02"), k + "_ja": otherHeading + " " + date.Format("2006-01-02"), "alice_en": " 0001-01-01"} {
		if got := fmt.Sprintf("%s %s", sts[id].Category, sts[id].Released.Format("2006-01-02")); got != want {
			t.Errorf("%s: %q, want %q", id, got, want)
		}
	}
}

// TestKnownIDPlainStory: an author's Twee files named after a built-in
// game's id key, with titles of their own, are not that game's: they keep
// no heading and no date.
func TestKnownIDPlainStory(t *testing.T) {
	tested := 0
	for _, g := range knownGames {
		for _, k := range idKeys(g) {
			t.Run(k, func(t *testing.T) {
				r := newRig(t, nil)
				stories := filepath.Join(r.dir, "stories")
				writeStory(t, stories, k+"_en", walkStory("Alice's Porch", ""))
				writeStory(t, stories, k+"_fr", walkStory("Alice's Porch", ""))
				r.restart(nil)
				for _, id := range []string{k + "_en", k + "_fr"} {
					st := r.s.stories[id]
					if st == nil {
						t.Fatalf("no story %s\n%s", id, r.logs)
					}
					if st.Category != "" || !st.Released.IsZero() {
						t.Errorf("%s: heading %q, released %v; want none", id, st.Category, st.Released)
					}
				}
			})
			tested++
		}
	}
	if tested == 0 {
		t.Fatal("no built-in game is found by a package id")
	}
}

// TestKnownGamesTable: every built-in game has a heading, a date
// StorySettings' "released:" takes, and keys no other game has; and
// GAMES-CAVEATS.md's table of release dates and headings lists each of them,
// its English title first, and nothing else.
func TestKnownGamesTable(t *testing.T) {
	seen := map[string]int{}
	var rows []string
	for i, g := range knownGames {
		if g.heading == "" || len(g.keys) == 0 {
			t.Errorf("entry %d: %q", i, g)
			continue
		}
		if _, ok := story.ParseDate(g.released); !ok {
			t.Errorf("%s: date %q", g.keys[0], g.released)
		}
		for _, k := range g.keys {
			if j, dup := seen[key(k)]; dup {
				t.Errorf("key %q of entry %d is entry %d's too", k, i, j)
			}
			seen[key(k)] = i
		}
		rows = append(rows, fmt.Sprintf("| %s | %s | %s |", g.keys[0], g.heading, g.released))
	}
	b, err := os.ReadFile("GAMES-CAVEATS.md")
	if err != nil {
		t.Fatal(err)
	}
	_, table, ok := strings.Cut(string(b), "| Game | Heading | Released |\n|------|---------|----------|\n")
	if !ok {
		t.Fatal("GAMES-CAVEATS.md has no table of release dates")
	}
	table, _, _ = strings.Cut(table, "\n\n")
	if got := strings.Split(table, "\n"); !slices.Equal(got, rows) {
		t.Errorf("GAMES-CAVEATS.md's table:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(rows, "\n"))
	}
}

// TestKnownTitlesProduct: a Unity chat game dropped into the stories
// folder whose build's product name is a built-in game's English title,
// lowercased as a build can give it, is titled from it (unityVariant)
// and gets that game's heading and date.
func TestKnownTitlesProduct(t *testing.T) {
	gm := chatvmtest.Build(t, chatvmtest.Options{})
	for _, g := range knownGames {
		product := strings.ToLower(g.keys[0])
		t.Run(product, func(t *testing.T) {
			data := product + ".app/Contents/Resources/Data"
			files := chatFiles(data, chattest.Options{})
			files[data+"/Managed/"+chattest.Name+".dll"] = gm.Bytes
			r := newRig(t, nil)
			writeTree(t, filepath.Join(r.dir, "stories"), map[string][]byte{"game.zip": zipTree(t, "Game", files, true)})
			r.restart(nil)
			ids := storyIDs(r)
			if len(ids) != 1 {
				t.Fatalf("ids %q\n%s", ids, r.logs)
			}
			date, _ := story.ParseDate(g.released)
			st := r.s.stories[ids[0]]
			if key(st.Title) != key(g.keys[0]) || st.Category != g.heading || !st.Released.Equal(date) {
				t.Errorf("%s: title %q, heading %q, released %v; want %q, %v", ids[0], st.Title, st.Category, st.Released, g.heading, date)
			}
		})
	}
}
