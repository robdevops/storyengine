package main

import (
	"bytes"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// graphStory is a node-graph story: Start, a checkpoint, a line, and an
// ending.
func graphStory(line string) string {
	return fmt.Sprintf(`<?xml version="1.0"?><narrative><settings/><nodes>
<startNode id="0"/><checkpointNode id="7"><text value=""/></checkpointNode>
<narrativeNode id="8"><text value="%s"/></narrativeNode><endNode id="9"/></nodes><connections>
<connection inputID="0" inputSocket="0" outputID="7" outputSocket="0"/>
<connection inputID="7" inputSocket="0" outputID="8" outputSocket="0"/>
<connection inputID="8" inputSocket="0" outputID="9" outputSocket="0"/>
</connections></narrative>`, line)
}

// labels is a strings table labelling the checkpoint of graphStory.
func labels(label string) string {
	return `<Workbook xmlns="urn:schemas-microsoft-com:office:spreadsheet"><Table><Row><Cell><Data>mark_7</Data></Cell><Cell><Data>` +
		label + `</Data></Cell></Row></Table></Workbook>`
}

// graphAssets is a node-graph game's assets/: the story in the root
// folder and two language folders, a test graph of another name, the
// strings tables, and the engine's settings, which name the folders.
func graphAssets(cfg bool) map[string]string {
	a := map[string]string{
		"x/plot/story.nge":            graphStory("Hello, Bob."),
		"x/plot/jp/story.nge":         graphStory("Bob-san."),
		"x/plot/fr/story.nge":         graphStory("Salut, Bob."),
		"x/plot/de/story.nge":         graphStory("Hallo, Bob."),
		"x/plot/sample.nge":           graphStory("A sample."),
		"x/words/Localization.xml":    labels("Gate"),
		"x/words/jp/Localization.xml": labels("Mon"),
		"x/words/de/Localization.xml": labels("Tor"),
	}
	if cfg {
		a["x/game.cfg"] = "startup=x\nlocalization.language.default.path=x/words\n" +
			"localization.language.en.path=x/words\nlocalization.language.de.path=x/words/de\n" +
			"localization.language.ja.path=x/words/jp\nlocalization.language.fr.path=x/words/fr\n" +
			"; a later line wins\nlocalization.language.fr.path=x/words\n"
	}
	return a
}

// TestGraphPackage: a node-graph game's package is read from its
// folders: the files named most are its story, the root one in the root
// strings folder's language, those in folders in the language game.cfg
// gives each folder; each labels its checkpoints from its language's
// strings table, the last game.cfg names.
func TestGraphPackage(t *testing.T) {
	r := newRig(t, nil)
	dir := filepath.Join(r.dir, "stories", "bob")
	a := graphAssets(true)
	a["x/plot/de/game.cfg"] = "localization.language.ru.path=x/words/de\n" // the settings nearest the top win
	a["x/plot/de/more/story.nge"] = graphStory("Bob, deeper.")
	writeFiles(t, dir, map[string]string{"bob.apk": apkOf(t, a)})
	r.restart(nil)
	if got := storyIDs(r); !slices.Equal(got, []string{"bob_de", "bob_en", "bob_fr", "bob_ja"}) {
		t.Fatalf("ids %q\n%s", got, r.logs)
	}
	for id, want := range map[string]string{"bob_en": "Gate", "bob_ja": "Mon", "bob_fr": "Gate", "bob_de": "Tor"} {
		st := r.s.stories[id]
		if len(st.Checkpoints) != 2 || st.Checkpoints[1].Text != want || st.Title != "bob" {
			t.Errorf("%s: %+v, title %q", id, st.Checkpoints, st.Title)
		}
	}
	var out bytes.Buffer
	in := filepath.Join(dir, "bob.apk", "assets", "x", "plot")
	if code := checkFiles([]string{dir}, &out); code != 0 || strings.Count(out.String(), ": ok,") != 4 ||
		!strings.Contains(out.String(), filepath.Join(in, "sample.nge")+": left out, as the story's node-graph files are named story.nge\n") ||
		!strings.Contains(out.String(), filepath.Join(in, "jp", "story.nge")+": ok, 5 passages, 1 endings") ||
		!strings.Contains(out.String(), filepath.Join(in, "de", "more", "story.nge")+": left out, as it is two folders below the story's root file") {
		t.Errorf("check: %d\n%s", code, out.String())
	}
}

// TestGraphNoConfig: without game.cfg, a folder's name is its language,
// jp being Japanese's, and the root file is English, unless a folder is.
func TestGraphNoConfig(t *testing.T) {
	r := newRig(t, nil)
	writeFiles(t, filepath.Join(r.dir, "stories", "bob"), map[string]string{"bob.apk": apkOf(t, graphAssets(false))})
	a := graphAssets(false)
	a["x/plot/en/story.nge"] = graphStory("Hi, Bob.")
	a["x/plot/xx/story.nge"] = graphStory("Bob?")
	writeFiles(t, filepath.Join(r.dir, "stories", "alice"), map[string]string{"alice.apk": apkOf(t, a)})
	r.restart(nil)
	want := []string{"alice", "alice_de", "alice_en", "alice_fr", "alice_ja", "bob_de", "bob_en", "bob_fr", "bob_ja"}
	if got := storyIDs(r); !slices.Equal(got, want) {
		t.Fatalf("ids %q\n%s", got, r.logs)
	}
	if st := r.s.stories["bob_fr"]; len(st.Checkpoints) != 2 || st.Checkpoints[1].Text != "Gate" { // no table of its own: the root one
		t.Errorf("bob_fr: %+v", st.Checkpoints)
	}
	if st := r.s.stories["bob_de"]; len(st.Checkpoints) != 2 || st.Checkpoints[1].Text != "Tor" {
		t.Errorf("bob_de: %+v", st.Checkpoints)
	}
	vs, notes := scanFolder(filepath.Join(r.dir, "stories", "alice"))
	if len(vs) != 5 || !slices.ContainsFunc(notes, func(n string) bool {
		return strings.HasSuffix(n, "story.nge: left out, as its folder, xx, is no language's")
	}) {
		t.Errorf("%d variants, notes %q", len(vs), notes)
	}
}

// TestGraphUnpacked: an unpacked app's node-graph story is read from the
// folders of its assets/, and its id from game.cfg as in a package.
func TestGraphUnpacked(t *testing.T) {
	r := newRig(t, nil)
	for n, src := range graphAssets(true) {
		p := filepath.Join(r.dir, "stories", "bob", "assets", filepath.FromSlash(n))
		writeFiles(t, filepath.Dir(p), map[string]string{filepath.Base(p): src})
	}
	r.restart(nil)
	if got := storyIDs(r); !slices.Equal(got, []string{"bob_de", "bob_en", "bob_fr", "bob_ja"}) {
		t.Fatalf("ids %q\n%s", got, r.logs)
	}
	if st := r.s.stories["bob_ja"]; len(st.Checkpoints) != 2 || st.Checkpoints[1].Text != "Mon" {
		t.Errorf("bob_ja: %+v", st.Checkpoints)
	}
}

// TestGraphOnlyHere: the nested files of a node-graph story are no other
// story's: a Twee package with such a folder keeps its own story, and a
// Twee file ending in jp has no language.
func TestGraphOnlyHere(t *testing.T) {
	r := newRig(t, nil)
	a := aliceAssets()
	a["x/words/Localization.xml"] = labels("Gate")
	a["StoryData_jp.txt"] = gameStory("Alice", "Bob-san.")
	writeFiles(t, filepath.Join(r.dir, "stories", "alice"), map[string]string{"game.apk": apkOf(t, a)})
	r.restart(nil)
	if got := storyIDs(r); !slices.Equal(got, []string{"alice", "alice_de", "alice_en"}) {
		t.Errorf("ids %q\n%s", got, r.logs)
	}
}

// TestGraphConfig: game.cfg names the folder of each language's strings,
// the last line for a language winning, the root folder being the
// default's, or else the one most are in; the root story file is the
// first language in the root folder with no folder of its own.
func TestGraphConfig(t *testing.T) {
	g := readGraphConfig([]byte("localization.language.default.path=t\nlocalization.language.fr.path=t/fr\n" +
		"localization.language.en.path=t/\nlocalization.language.ja.path=t/jp\n x = y\nlocalization.language.fr.path=t\n" +
		"localization.language.de.x.path=t/de\nlocalization.language.xx.path=t/xx\n"))
	if g.def != "t" || g.root != "en" || !maps.Equal(g.folder, map[string]string{"fr": "fr", "jp": "ja"}) || g.strs["fr"] != "t" || g.strs["ja"] != "t/jp" {
		t.Errorf("%+v", g)
	}
	g = readGraphConfig([]byte("localization.language.ru.path=s/texts\nlocalization.language.de.path=s/texts/de\nlocalization.language.fr.path=s/texts/fr\n"))
	if g.def != "s/texts" || g.root != "ru" || len(g.folder) != 2 {
		t.Errorf("no default: %+v", g)
	}
	g = readGraphConfig([]byte("localization.language.default.path=t\nlocalization.language.fr.path=t\n" +
		"localization.language.fr.path=t/fr\nlocalization.language.en.path=t\n"))
	if g.root != "en" { // the first in the root folder with no folder of its own
		t.Errorf("root %q", g.root)
	}
	if c, ok := g.graphLang("JP"); !ok || c != "ja" {
		t.Errorf("jp: %q", c)
	}
	if _, ok := langOf("story_jp"); ok {
		t.Error("jp is a language of every story")
	}
}

// TestGraphAssetDepth: a node-graph story's files are read at most four
// folders deep in assets/.
func TestGraphAssetDepth(t *testing.T) {
	for p, want := range map[string]bool{"a/b/c/d/story.nge": true, "a/b/c/d/e/story.nge": false, "story.nge": false,
		"a/Localization.xml": true, "a/b/game.cfg": true, "a/.nge": false, "a/b/": false} {
		if got := isGraphAsset(p); got != want {
			t.Errorf("%s: %v", p, got)
		}
	}
}
