package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/axml/axmltest"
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

// TestKnownOtherPackage: the compiled-ink game in the list, found by its
// package id, is listed under Other with its release date.
func TestKnownOtherPackage(t *testing.T) {
	i := slices.IndexFunc(knownGames, func(g known) bool { return g.released == "2017-10-26" })
	if i < 0 {
		t.Fatal("no built-in game released 2017-10-26")
	}
	g := knownGames[i]
	if g.heading != otherHeading || len(idKeys(g)) != 1 || len(g.keys) != 2 || idKeys(g)[0] != g.keys[1] {
		t.Errorf("entry %q", g)
	}
	k := g.keys[1]
	sts := map[string]*story.Story{k + "_de": {Title: "Alice und Bob"}, k + "_ja": {Title: "Bob"}, "alice_en": {Title: "Alice"}}
	addKnown(sts, knownGames)
	for id, want := range map[string]string{k + "_de": otherHeading + " 2017-10-26", k + "_ja": otherHeading + " 2017-10-26", "alice_en": " 0001-01-01"} {
		if got := fmt.Sprintf("%s %s", sts[id].Category, sts[id].Released.Format("2006-01-02")); got != want {
			t.Errorf("%s: %q, want %q", id, got, want)
		}
	}
}

// TestKnownGamesTable: every built-in game has a heading, a date
// StorySettings' "released:" takes, and keys no other game has; and
// GAMES.md's table of release dates and headings lists each of them,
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
	b, err := os.ReadFile("GAMES.md")
	if err != nil {
		t.Fatal(err)
	}
	_, table, ok := strings.Cut(string(b), "| Game | Heading | Released |\n|------|---------|----------|\n")
	if !ok {
		t.Fatal("GAMES.md has no table of release dates")
	}
	table, _, _ = strings.Cut(table, "\n\n")
	if got := strings.Split(table, "\n"); !slices.Equal(got, rows) {
		t.Errorf("GAMES.md's table:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(rows, "\n"))
	}
}
