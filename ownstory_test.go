package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/story"
)

// exampleFile is a file of testdata/chat.
func exampleFile(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "chat", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// ownDir is a folder night-garden with files in it.
func ownDir(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "night-garden")
	writeFiles(t, dir, files)
	return dir
}

// ownIDs is the ids of vs.
func ownIDs(vs []variant) (ids []string) {
	for _, v := range vs {
		ids = append(ids, v.id)
	}
	return ids
}

// readOwnID reads the story id of vs.
func readOwnID(t *testing.T, vs []variant, id string) (*story.Story, variant) {
	t.Helper()
	i := slices.Index(ownIDs(vs), id)
	if i < 0 {
		t.Fatalf("no story %s in %q", id, ownIDs(vs))
	}
	st, err := readVariant(vs[i])
	if err != nil {
		t.Fatal(err)
	}
	return st, vs[i]
}

// A translation file beside an author's Twee or ink file makes the story
// in its language: lines by the same ids as a package's, fingerprinted,
// one not translated left as it is, and one that would change a bracket
// line's keyword, file or length refused.
func TestOwnTranslation(t *testing.T) {
	for _, c := range []struct{ file, status string }{
		{"night-garden.twee", "T:go in#1"},
		{"night-garden.json", "T:go_in#1"},
	} {
		ext := filepath.Ext(c.file)
		dir := ownDir(t, map[string]string{"night-garden_en" + ext: exampleFile(t, c.file)})
		pkg := filepath.Join(dir, "night-garden_en"+ext)
		first := "T:Start#3"
		if ext == ".json" {
			first = "T:start#3"
		}
		path := putFix(t, pkg, "fr", "translation", `{"id":"`+first+`","text":"Alice: Tu dors ?"},
{"id":"`+c.status+`","text":"[Alice est dans la serre 4m]"},
{"id":"T:nowhere#1","text":"Bob: Quoi ?"}`)
		var out bytes.Buffer
		if code := fixStamp([]string{"-check", pkg, path}, &out); code != 1 {
			t.Errorf("%s: fixstamp -check: %d %s", ext, code, out.String())
		}
		out.Reset()
		if code := fixStamp([]string{pkg, path}, &out); code != 0 || !strings.Contains(out.String(), "2 stamped, 0 already up to date, 1 unknown id") {
			t.Errorf("%s: fixstamp: %d %s", ext, code, out.String())
		}
		vs, notes := scanFolder(dir)
		if ids := ownIDs(vs); !slices.Equal(ids, []string{"night-garden_en", "night-garden_fr"}) || len(notes) != 0 {
			t.Fatalf("%s: stories %q, notes %q", ext, ids, notes)
		}
		fr, v := readOwnID(t, vs, "night-garden_fr")
		en, _ := readOwnID(t, vs, "night-garden_en")
		lines, end := chatPlay(t, fr, "0000", "Prickle")
		was, _ := chatPlay(t, en, "0000", "Prickle")
		if fr.Title != en.Title || end != "The new tenant" || len(lines) != len(was) {
			t.Fatalf("%s: title %q, ending %q\n%q", ext, fr.Title, end, lines)
		}
		for i, l := range was {
			switch l {
			case "**Alice:** Are you awake?":
				l = "**Alice:** Tu dors ?"
			case "[Alice is busy]": // a [delay]'s own line
				l = "[Alice n'est pas disponible]"
			}
			if lines[i] != l && lines[i] != "[Alice est dans la serre]" {
				t.Errorf("%s: line %d is %q, not %q", ext, i, lines[i], l)
			}
		}
		if s, _ := v.fix.report(); !strings.Contains(s, "2 applied, 1 skipped (0 changed source, 1 unknown id, 0 code mismatch") || !strings.Contains(s, "left as in night-garden_en"+ext) {
			t.Errorf("%s: %s", ext, s)
		}
		out.Reset()
		checkFiles([]string{"-v", dir}, &out)
		if !strings.Contains(out.String(), "translation fr: 2 applied, 1 skipped") {
			t.Errorf("%s: check of the folder\n%s", ext, out.String())
		}
		out.Reset()
		checkFiles([]string{"-v", pkg}, &out)
		if !strings.Contains(out.String(), "translation fr: 2 applied, 1 skipped") {
			t.Errorf("%s: check of the file\n%s", ext, out.String())
		}

		// A line changed since keeps its own words, as does one whose
		// translation is another bracket line.
		putFix(t, pkg, "fr", "translation", fixLine(first, "Alice: You up?", "Alice: Tu dors ?")+`,
`+fixLine(c.status, "[Alice is in the greenhouse 4m]", "[Alice est dans la serre 9m]")+","+fixLine("T:look#1", "Alice: [picture greenhouse-lit.png]", "Alice: [picture other.png]"))
		vs, _ = scanFolder(dir)
		_, v = readOwnID(t, vs, "night-garden_fr")
		if s, _ := v.fix.report(); !strings.Contains(s, "0 applied, 3 skipped (1 changed source, 0 unknown id, 2 code mismatch") {
			t.Errorf("%s: %s", ext, s)
		}
	}
}

// Which files make a story in a language, and what is said of the rest.
func TestOwnTranslationNotes(t *testing.T) {
	twee := func(line string) string {
		return ":: StoryTitle\nNight garden\n\n:: StorySettings\nformat: chat\n\n:: Start\n[chat Alice]\nAlice: " + line + "\nAlice: Bye.\n"
	}
	files := map[string]string{
		"garden_en.twee":             twee("Hello."),
		"garden_de.twee":             twee("Hallo."),
		"garden_en.twee.fix.de.json": `{"kind":"translation","fixes":[]}`,
		"garden_en.twee.fix.en.json": `{"kind":"fix","fixes":[]}`,
		"garden_en.twee.fix.fr.json": `{"kind":"translation","base":"de","fixes":[{"id":"T:Start#2","en":"` + fp("Alice: Bye.") + `","text":"Alice: Salut."}]}`,
		"garden_en.twee.fix.it.json": `{"kind":"translation","base":"es","fixes":[]}`,
		"garden_en.twee.fix.xx.json": `{"kind":"translation","fixes":[]}`,
		"shed.twee":                  strings.Replace(twee("Hm."), "Night garden", "Shed", 1),
		"shed.twee.fix.fr.json":      `{"kind":"translation","fixes":[]}`,
		"notes.json":                 `{"name":"plain"}`,
	}
	dir := t.TempDir()
	writeFiles(t, dir, files)
	var names []string
	for n := range files {
		names = append(names, n)
	}
	slices.Sort(names)
	vs, notes := looseVariants(dir, names)
	if ids := ownIDs(vs); !slices.Equal(ids, []string{"garden_de", "garden_en", "garden_fr", "shed"}) {
		t.Errorf("stories %q", ids)
	}
	for i, want := range []string{"de.json: ignored, as garden_de.twee is the story in that language", "en.json: ignored, as it isn't a translation",
		`it.json: ignored, as the story has no file in "es", its base`, `xx.json: ignored, as storyengine doesn't know`, "name it shed_en.twee"} {
		if i >= len(notes) || !strings.Contains(notes[i], want) {
			t.Fatalf("notes %q", notes)
		}
	}
	for _, path := range []string{filepath.Join(dir, "garden_en.twee"), dir + "/./garden_en.twee", dir + "//garden_en.twee"} {
		vs, notes := fileVariants(path)
		if ids := ownIDs(vs); !slices.Equal(ids, []string{"garden_en"}) || len(notes) != 4 {
			t.Errorf("%s: stories %q, notes %q", path, ids, notes)
		}
	}
	fr, _ := readOwnID(t, vs, "garden_fr")
	if lines, _ := chatPlay(t, fr, ""); !slices.Equal(lines, []string{"**Alice:** Hallo.", "**Alice:** Salut."}) {
		t.Errorf("fr, from de: %q", lines)
	}
}

// The stories folder: Twee, ink and translations, loose and in folders,
// each story once with its languages, and no other JSON file.
func TestOwnStoriesLoaded(t *testing.T) {
	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	window, garden := exampleFile(t, "window.json"), exampleFile(t, "night-garden.twee")
	writeFiles(t, stories, map[string]string{
		"window_en.json":             window,
		"window_en.json.fix.de.json": `{"kind":"translation","fixes":[{"id":"T:#1","text":"Alice: Wer hat das Fenster zugemacht?"}]}`,
		"notes.json":                 `{"name":"plain"}`,
		"index.json":                 `{"stories":[]}`,
	})
	writeFiles(t, filepath.Join(stories, "night-garden"), map[string]string{
		"night-garden_en.twee":             garden,
		"night-garden_en.twee.fix.fr.json": `{"kind":"translation","fixes":[]}`,
		"night-garden_de.json":             exampleFile(t, "night-garden.json"),
		"notes.json":                       `{"name":"plain"}`,
	})
	r.restart(nil)
	want := []string{"night-garden_de", "night-garden_en", "night-garden_fr", "window_de", "window_en"}
	ids := storyIDs(r)
	for _, id := range want {
		if !slices.Contains(ids, id) {
			t.Errorf("no story %s in %q\n%s", id, ids, r.logs)
		}
	}
	for _, no := range []string{"notes", "index"} {
		if slices.ContainsFunc(ids, func(id string) bool { return strings.Contains(id, no) }) || strings.Contains(r.logs.String(), no+".json") {
			t.Errorf("%s.json taken for a story: %q\n%s", no, ids, r.logs)
		}
	}
	var out bytes.Buffer
	if code := playthrough([]string{stories, "-runs", "40", "-seed", "1"}, &out, &out); code != 0 || strings.Count(out.String(), "4/4") != 3 || strings.Count(out.String(), "The Window") != 2 {
		t.Errorf("playthrough: %d\n%s", code, out.String())
	}
}
