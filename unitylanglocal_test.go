//go:build local

package main

import (
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/scenecanvas"
	"github.com/robdevops/storyengine/story"
)

// TestUnityLangLocal reads the Unity build of SceneCanvas graphs in
// STORYENGINE_LOCAL_PACKAGE, a zip or folder, as a story in each of its
// languages, and logs counts only: the stories, the graph's terms each
// language resolves, what the graph reader left out, deaths that lead to
// a decision, in each language the lines holding '<' and the lines
// wholly in brackets, and which of storyengine's small texts take the
// game's words. It prints no names or text from the game. It skips
// unless that is set:
//
//	STORYENGINE_LOCAL_PACKAGE=PKG go test -tags local -run TestUnityLangLocal -count=1 -v .
func TestUnityLangLocal(t *testing.T) {
	pkg := os.Getenv("STORYENGINE_LOCAL_PACKAGE")
	if pkg == "" {
		t.Skip("set STORYENGINE_LOCAL_PACKAGE")
	}
	data := unityZipData(pkg)
	if data != "" {
		data = pkg + "!" + data
	} else if data = unityDir(pkg); data == "" {
		t.Fatal("no Unity build in it")
	}
	vs := unityVariants(data, "game")
	codes := make([]string, len(vs))
	for i, v := range vs {
		codes[i] = v.unityLang
	}
	t.Logf("%d stories, languages %v", len(vs), codes)
	d, err := canvasGameOf(data)
	if err != nil {
		t.Fatal(err)
	}
	g := d.game
	var terms []string
	deathsToDecision, nodes := 0, 0
	for _, c := range g.Canvases {
		for _, n := range c.Nodes {
			nodes++
			for _, term := range []string{n.Term, n.OptOne, n.OptTwo} {
				if term != "" {
					terms = append(terms, term)
				}
			}
			if n.Kind == scenecanvas.Death && !n.Next.IsNull() && g.Canvases[n.Next.Canvas].Nodes[n.Next.Node].Kind == scenecanvas.Decision {
				deathsToDecision++
			}
		}
	}
	t.Logf("%d canvases, %d nodes, %d terms used, %d contacts, %d items, %d I2 sources, %d deaths leading to a decision",
		len(g.Canvases), nodes, len(terms), len(g.Contacts), g.Items, len(d.set), deathsToDecision)
	for _, k := range slices.Sorted(maps.Keys(g.Notes)) {
		t.Logf("graph reader left out: %d %s", g.Notes[k], k)
	}
	t.Logf("%d notes on the I2 sources", len(d.notes))
	langs, langNotes := canvasLangs(d.set)
	t.Logf("%d languages, %d left out", len(langs), len(langNotes))
	for _, l := range langs {
		resolved, angled, bracketed := 0, 0, 0
		for _, term := range terms {
			text, ok := d.set.Text(term, l.raw)
			if !ok {
				continue
			}
			resolved++
			if strings.Contains(text, "<") {
				angled++
			}
			if story.Bracketed(strings.TrimSpace(text)) {
				bracketed++
			}
		}
		t.Logf("%s: %d of %d terms resolved, %d with '<', %d bracketed", l.code, resolved, len(terms), angled, bracketed)
		w, wordNotes := canvasWords(d.set, l.raw)
		t.Logf("%s: the game's words: busy line %t, reminder %t, day labels %t; %d left in storyengine's English",
			l.code, w.Busy != "", w.Waiting != "", w.Day != "", len(wordNotes))
	}
	for _, v := range vs {
		st, err := readVariant(v)
		if err != nil {
			t.Errorf("%s: %v", v.unityLang, err)
			continue
		}
		t.Logf("%s: %d passages, %d endings, %d checkpoints, %d notes", v.unityLang, len(st.Passages), len(st.Endings()), len(st.Checkpoints), len(st.Notes))
	}
}
