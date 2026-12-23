package main

import (
	"bytes"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/story"
)

// writeCategories writes stories with categories in dir: The Porch, a
// game in English and German, dated 2019, under "Garden  tales", its
// spaces made single, with an extra story, Bob's Night, of no category
// of its own; Bob's Zoo, dated 2020 by its German, under "Sea tales" in
// English only, so its languages disagree; Alice's Ark, May 2020, under
// Garden tales; Alice's Den, undated, under Garden tales; Bob's Raft,
// 2018, under Sea tales; Midway, dated 2017, whose category is "OTHER";
// and the rig's Test Run, with none.
func writeCategories(t *testing.T, dir string) {
	t.Helper()
	writeFiles(t, filepath.Join(dir, "porch"), map[string]string{
		"Story_en.txt": walkStory("The Porch", "released: 2019\ncategory: Garden  tales") + "\n:: StoryExtras\n[[Bob's Night|Night]]\n",
		"Story_de.txt": walkStory("The Porch", "released: 2019\ncategory: Garden tales") + "\n:: StoryExtras\n[[Bob's Night|Night]]\n",
	})
	writeFiles(t, filepath.Join(dir, "zoo"), map[string]string{
		"Story_en.txt": walkStory("Bob's Zoo", "released: 2021-03-04\ncategory: Sea tales"),
		"Story_de.txt": walkStory("Bob's Zoo", "released: 2020-01-02"),
	})
	writeStory(t, dir, "ark", walkStory("Alice's Ark", "released: May 5, 2020\ncategory: Garden tales"))
	writeStory(t, dir, "den", walkStory("Alice's Den", "category: Garden tales"))
	writeStory(t, dir, "raft", walkStory("Bob's Raft", "released: 2018\ncategory: Sea tales"))
	writeStory(t, dir, "mid", walkStory("Midway", "released: 2017\ncategory: OTHER"))
}

// TestListByCategory: with categories, the list has a heading for each,
// as written, its stories in order of release, an extra story just after
// its story, undated ones after; the headings by their earliest story,
// Other, for no category or one written so, last. A story's languages
// are listed under the heading most of them have, on a tie the English
// one's, and the log and check say they differ. The buttons follow the
// list's order, a row never holding two headings' stories, and the
// post's text names each heading's stories, as it does when a language
// change sends the post its list again.
func TestListByCategory(t *testing.T) {
	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	writeCategories(t, stories)
	r.restart(nil)
	want := "📚 Stories:\n\n**Sea tales**\nBob's Raft\nBob's Zoo\n\n**Garden tales**\nThe Porch\nBob's Night\nAlice's Ark\nAlice's Den\n\n**Other**\nMidway\nTest Run\n\n"
	if got := words(r.story("list", aliceDM, alice, false)); !strings.Contains(got, want) {
		t.Fatalf("the list %q", got)
	}

	r.ops()
	r.story("", aliceDM, alice, true)
	ops := r.ops()
	if len(ops) != 1 || ops[0].Op != "post" {
		t.Fatalf("the list post %+v", ops)
	}
	text := listText + "\n**Sea tales:** Bob's Raft · Bob's Zoo\n**Garden tales:** The Porch · Bob's Night · Alice's Ark · Alice's Den\n**Other:** Midway · Test Run"
	if ops[0].Text != text {
		t.Fatalf("the list post's text %q", ops[0].Text)
	}
	if why := checkButtons(ops[0].Buttons); why != "" {
		t.Fatalf("buttons: %s", why)
	}
	var rows []string
	for _, row := range ops[0].Buttons {
		var labels []string
		for _, b := range row {
			if !strings.HasPrefix(b.Data, flagPress) {
				labels = append(labels, b.Label)
			}
		}
		rows = append(rows, strings.Join(labels, "|"))
	}
	if got := strings.Join(rows, " / "); got != "Bob's Raft / Bob's Zoo / The Porch / Bob's Night / Alice's Ark / Alice's Den / Midway / Test Run" {
		t.Fatalf("the buttons %q", got)
	}

	post := ops[0]
	r.story(`"The Porch" de`, aliceDM, alice, false)
	var relist outboxOp
	for _, op := range r.ops() {
		if op.Op == "buttons" && op.Post == post.ID {
			relist = op
		}
	}
	if relist.Text != text || len(relist.Buttons) != 8 || len(relist.Buttons[2]) != 2 || relist.Buttons[2][1].Label != "🇩🇪" {
		t.Fatalf("the list in German %+v", relist)
	}

	if logs := r.logs.String(); !strings.Contains(logs, `story zoo_de: its languages' categories differ ("Other", "Sea tales"): listed under "Sea tales"`) ||
		strings.Contains(logs, "porch_de: its languages' categories") || strings.Contains(logs, "zoo.extra") {
		t.Fatalf("the log %s", logs)
	}
	var out bytes.Buffer
	if checkFiles([]string{"-v", filepath.Join(stories, "zoo")}, &out); !strings.Contains(out.String(), `zoo: its languages' categories differ ("Other", "Sea tales"): it is listed under "Sea tales"`) {
		t.Errorf("check zoo: %s", out.String())
	}
	out.Reset()
	if checkFiles([]string{"-v", filepath.Join(stories, "porch")}, &out); strings.Contains(out.String(), "categories differ") {
		t.Errorf("check porch: %s", out.String())
	}
}

// TestListOtherOnly: stories whose only category is Other, written so,
// are listed as with none: no headings, in order of release.
func TestListOtherOnly(t *testing.T) {
	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	writeStory(t, stories, "raft", walkStory("Bob's Raft", "released: 2018\ncategory: other"))
	writeStory(t, stories, "ark", walkStory("Alice's Ark", "released: 2017"))
	r.restart(nil)
	if got := words(r.story("list", aliceDM, alice, false)); !strings.Contains(got, "📚 Stories:\nAlice's Ark\nBob's Raft\nTest Run\n\n") || strings.Contains(got, "**") {
		t.Fatalf("the list %q", got)
	}
	if res := r.story("", aliceDM, alice, true); words(res) != listText || res.Meta == nil || len(res.Meta.Buttons) != 3 {
		t.Fatalf("the list with buttons %+v", res)
	}
}

// packList puts no two headings' stories in a row, each row as full as
// 5 buttons and the fewest stories a row that fit allow; where the
// headings can't each have rows of their own, the rows are packed as
// with none.
func TestPackList(t *testing.T) {
	entries := func(spec string) []entry {
		var es []entry
		for i, f := range strings.Fields(spec) {
			h, n, _ := strings.Cut(f, ":")
			e := entry{label: fmt.Sprintf("S%d", i+1), ids: []string{fmt.Sprintf("s%d", i+1)}, cat: h}
			if n == "2" {
				e.ids = []string{fmt.Sprintf("s%d_de", i+1), fmt.Sprintf("s%d_en", i+1)}
				e.codes = []string{"de", "en"}
			}
			es = append(es, e)
		}
		return es
	}
	stories := entries("A:2 A:2 A:2 A:2 A:2 B:2 B:2 Other:2 Other:2")
	for _, lang := range []string{"en", "de"} {
		rows := pickerRows(&chat{Lang: lang}, 1, stories, "telegram")
		if len(rows) != 9 {
			t.Fatalf("got %d Telegram rows", len(rows))
		}
		for i, row := range rows {
			if len(row) != 2 || row[0].Label != stories[i].label || row[1].Label != langFlag(lang) {
				t.Fatalf("row %d: %+v", i, row)
			}
		}
	}
	for spec, want := range map[string]string{
		// one heading of five stories, four in two languages; one of three; Other
		"A:2 A:2 A:2 A:2 A:1 B:2 B:2 B:2 Other:2": "S1 S2 / S3 S4 S5 / S6 S7 / S8 / S9",
		"A:1 A:1 B:1 B:1 B:1 Other:1":             "S1 S2 / S3 S4 / S5 / S6",
		"A:1 A:1 A:1 B:2 B:2 B:2 Other:1 Other:1": "S1 S2 / S3 / S4 S5 / S6 / S7 S8",
		"A:2 B:2 C:2 D:2 E:2 Other:2":             "S1 S2 / S3 S4 / S5 S6",
	} {
		es := entries(spec)
		rows := listRows(nil, 1, es)
		if len(rows) > 5 && !packList(&rows, es) {
			t.Errorf("%s: not packed", spec)
			continue
		}
		var got []string
		for _, row := range rows {
			var labels []string
			for _, b := range row {
				if !strings.HasPrefix(b.Data, flagPress) {
					labels = append(labels, b.Label)
				}
			}
			got = append(got, strings.Join(labels, " "))
		}
		if why := checkButtons(rows); why != "" || strings.Join(got, " / ") != want {
			t.Errorf("%s: rows %q %s, want %q", spec, strings.Join(got, " / "), why, want)
		}
	}
}

// categoryOf is the heading most of a story's languages have, on a tie
// the English one's, else the first one's.
func TestCategoryOf(t *testing.T) {
	for _, c := range []struct {
		cats map[string]string // by id
		want string
	}{
		{map[string]string{"x_de": "Sea tales", "x_en": "Garden tales", "x_fr": "Sea tales"}, "Sea tales"},
		{map[string]string{"x_de": "Sea tales", "x_en": "Garden tales", "x_fr": "other"}, "Garden tales"},
		{map[string]string{"x_de": "Sea tales", "x_fr": "Garden tales"}, "Sea tales"},
		{map[string]string{"x_de": "", "x_en": "OTHER", "x_fr": "Sea tales"}, "Other"},
	} {
		stories := map[string]*story.Story{}
		for id, h := range c.cats {
			stories[id] = &story.Story{Category: h}
		}
		ids := slices.Sorted(maps.Keys(stories))
		if got, _ := categoryOf(stories, ids); got != c.want {
			t.Errorf("%v: %q, want %q", c.cats, got, c.want)
		}
	}
}

// TestOtherByTitle: Other's stories are listed by title, not by date.
func TestOtherByTitle(t *testing.T) {
	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	writeStory(t, stories, "raft", walkStory("Bob's Raft", "released: 2018\ncategory: Sea tales"))
	writeStory(t, stories, "zoo", walkStory("Zed's Zoo", "released: 2015"))
	writeStory(t, stories, "ark", walkStory("Alice's Ark", "released: 2022"))
	r.restart(nil)
	want := "**Other**\nAlice's Ark\nTest Run\nZed's Zoo\n"
	if got := words(r.story("list", aliceDM, alice, false)); !strings.Contains(got, want) {
		t.Fatalf("the list %q", got)
	}
}

// TestAddKnown: a built-in game's heading and date go to each of its
// stories, found by English title, or by id if read from a package,
// unless its own settings give them.
func TestAddKnown(t *testing.T) {
	games := []known{{"Sea tales", "2019-03-07", []string{"Alice's Ark", "aliceark"}}}
	own, _ := story.ParseDate("2001")
	sts := map[string]*story.Story{
		"aliceark_de": {Title: "Alices Arche"},
		"ark_en":      {Title: "Alice's Ark"},
		"ark_fr":      {Title: "Alice's Ark"},
		"aliceark_en": {Title: "Ark", Category: "Mine", Released: own},
		"aliceark_fr": {Title: "Bob"},
		"bob_en":      {Title: "Bob"},
	}
	addKnown(sts, games, map[string]bool{"aliceark_de": true, "aliceark_en": true, "bob_en": true}, nil)
	for id, want := range map[string]string{"aliceark_de": "Sea tales 2019", "ark_en": "Sea tales 2019", "ark_fr": " 1", "aliceark_en": "Mine 2001", "aliceark_fr": " 1", "bob_en": " 1"} {
		if got := fmt.Sprintf("%s %d", sts[id].Category, sts[id].Released.Year()); got != want {
			t.Errorf("%s: %q, want %q", id, got, want)
		}
	}
}
