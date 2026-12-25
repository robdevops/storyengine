package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/storyengine/internal/i2"
	"github.com/robdevops/storyengine/internal/i2/i2test"
	sct "github.com/robdevops/storyengine/internal/scenecanvas/scenecanvastest"
	"github.com/robdevops/storyengine/internal/unity/unitytest"
	"github.com/robdevops/storyengine/story"
)

// daysTexts are the terms of daysGraph, and their texts in English and
// German; one has no text in German, and one no words in either.
var daysTexts = [][3]string{
	{"a/hello", "Hello, Bob.", "Hallo, Bob."},
	{"a/path", "The path\nsplits at the pond. Which way do we go now?", "Der Weg teilt sich am Teich. Wohin?"},
	{"a/left", "Past the reeds", "Am Schilf vorbei"},
	{"a/right", "Past the <i>willow</i>", "An der Weide vorbei"},
	{"a/wet", "Alice fell in the pond.", "Alice fiel in den Teich."},
	{"a/lamp", "Here is a lamp!", "Hier ist eine Lampe!"},
	{"a/none", "Only in English.", ""},
	{"a/blank", " ", " "},
	{"a/night", "The sun sets.", "Die Sonne geht unter."},
	{"b/dark", "It is dark.", "Es ist dunkel."},
	{"b/light", "The lamp helps: I can see the gate over there, and somebody is waving at us from behind it.", "Die Lampe hilft."},
	{"b/tea", "Tea or cake?", "Tee oder Kuchen?"},
	{"b/bye", "Goodbye, Bob.", "Tschüss, Bob."},
	{"b/note", "[The end]", "[Das Ende]"},
}

// daysGraph is a graph of two days: a choice that ends in a death and
// goes back, an item found on one way and asked for on the next day,
// waits short and long, nodes that show nothing, a line with no text,
// and two
// endings.
func daysGraph() sct.Build {
	return sct.Build{
		Contacts: []string{"Alice"}, Items: []string{"lamp", "rope"},
		Player: true, Current: 1,
		Canvases: []sct.Canvas{
			{Next: 2, Nodes: []sct.Node{
				{Class: "StartNode", Next: sct.To(0, 1)},
				{Class: "TextNode", Next: sct.To(0, 2), Text: "a/hello", From: 1, Seconds: 3},
				{Class: "TextNode", Next: sct.To(0, 3), Text: "a/none", From: 1, Seconds: 2.5},
				{Class: "DecisionNode", Text: "a/path", From: 1, Seconds: 12, OptOne: "a/left", OptTwo: "a/right", One: sct.To(0, 4), Two: sct.To(0, 5)},
				{Class: "DeathNode", Next: sct.To(0, 3), Text: "a/wet", From: 1, Seconds: 1},
				{Class: "StatisticAddNode", Next: sct.To(0, 6)},
				{Class: "OptionalStoryNode", Next: sct.To(0, 7), Opti: sct.To(0, 9), Item: 1},
				{Class: "ObtainOptiStoryNode", Next: sct.To(0, 8), Item: 1},
				{Class: "TextNode", Next: sct.To(0, 9), Text: "a/lamp", From: 1, Minutes: 2, AddTyping: 1.3},
				{Class: "TextNode", Next: sct.To(0, 10), Text: "a/blank", From: 1, Hours: 1},
				{Class: "NextChapterNode", Text: "a/night", From: 1, Seconds: 20},
			}},
			{Nodes: []sct.Node{
				{Class: "StartNode", Next: sct.To(1, 9)},
				{Class: "StatisticCalculationNode", Next: sct.To(1, 2)},
				{Class: "DecisionNode", Text: "b/tea", From: 1, Seconds: 1, OptOne: "a/lamp", OptTwo: "a/none", One: sct.To(1, 3), Two: sct.To(1, 8)},
				{Class: "OptionalStoryNode", Next: sct.To(1, 4), Opti: sct.To(1, 5), Item: 1},
				{Class: "TextNode", Next: sct.To(1, 6), Text: "b/dark", From: 1, AddTyping: -3},
				{Class: "TextNode", Next: sct.To(1, 7), Text: "b/light", From: 1, Seconds: 9.9},
				{Class: "EndNode", Text: "b/note", Minutes: 1},
				{Class: "EndNode", Text: "b/bye", Seconds: 4, EndSwitch: true},
				{Class: "OptionalStoryNode", Next: sct.To(1, 4), Opti: sct.To(1, 5), Item: 2}, // never held
				{Class: "SwitchContactNode", Next: sct.To(1, 2)},
			}},
		},
	}
}

// daysAPK is an Android package of daysGraph, made with IL2CPP.
func daysAPK(t *testing.T, dir string) string {
	t.Helper()
	terms := make([]i2test.Term, len(daysTexts))
	for i, x := range daysTexts {
		terms[i] = i2test.Term{Key: x[0], Texts: x[1:]}
	}
	var bun unitytest.Bundle
	fs := daysGraph().FS()
	for _, name := range slices.Sorted(maps.Keys(fs)) {
		bun.Add(name, fs[name], true)
	}
	src := i2test.Build{NoResources: true, Sources: []i2test.Source{{Name: i2.GlobalName, Body: i2test.Asset(glueLangs("en", "de"), terms, i2test.Options{})}}}
	bun.Add("resources.assets", src.FS()["resources.assets"], true)
	bin, meta := glueIL2CPP(t)
	p := filepath.Join(dir, "days.apk")
	writeTree(t, dir, map[string][]byte{"days.apk": zipBytes(t, map[string][]byte{
		glueAndroid + "/Managed/Metadata/global-metadata.dat": meta,
		"lib/arm64-v8a/libil2cpp.so":                          bin,
		glueAndroid + "/data.unity3d":                         bun.Bytes(),
	}, true)})
	return p
}

// daysTurns is a play of st by seed, a line each: a line's text and its
// quiet and typing times in milliseconds, a wait, and a choice.
func daysTurns(t *testing.T, st *story.Story, seed uint32) (out []string) {
	t.Helper()
	at, vars, visits := st.Start, story.Vars{}, story.Visits{}
	for len(out) < 20000 {
		visits[at]++
		r, err := st.Render(st.Passages[at], vars, visits)
		if err != nil {
			t.Fatal(err)
		}
		for i, l := range r.Lines {
			var idle, typing int64
			if i < len(r.Waits) {
				for _, w := range r.Waits[i] {
					if w.Typing {
						typing += w.D.Round(time.Millisecond).Milliseconds()
					} else {
						idle += w.D.Round(time.Millisecond).Milliseconds()
					}
				}
			}
			out = append(out, fmt.Sprint(l, " ", idle, " ", typing))
		}
		switch {
		case len(r.Choices) > 0:
			var w []string
			for _, c := range r.Choices {
				w = append(w, c.Text)
			}
			seed = (seed*1103515245 + 12345) & 0x7fffffff
			out, at = append(out, "choose "+strings.Join(w, "|")), r.Choices[int(seed>>8)%len(w)].Target
		case r.Next != "":
			if r.Delay > 0 {
				out = append(out, fmt.Sprint("wait ", r.Delay.Round(time.Millisecond).Milliseconds()))
			}
			at = r.Next
		default:
			return append(out, "end")
		}
	}
	return out
}

// daysScript plays a package's story in the page's own code as daysTurns
// does, saving and taking up the play again at each choice.
const daysScript = `
const fs = require("fs"), D = process.argv[2], blob = (p) => new Blob([fs.readFileSync(p)]);
(async () => {
  const data = D + "/assets/bin/Data/", b = await UNI.Build.open(new Map([["data.unity3d", blob(data + "data.unity3d")]]));
  const im = await IL2.Image.open(blob(D + "/lib/arm64-v8a/libil2cpp.so"), new Uint8Array(fs.readFileSync(data + "Managed/Metadata/global-metadata.dat")));
  const L = new IL2.Layouts(im), lay = (s) => L.script(s); for (const n of b.list()) await b.load(n);
  const g = JSON.parse(JSON.stringify(DAYS.read(b, lay))), set = NODES.tables(b, lay), langs = NODES.languages(set), plays = {}; let kept = true;
  for (const [code, raw] of langs) for (let seed = 1; seed <= +process.argv[3]; seed++) {
    const tr = NODES.lookup(JSON.parse(JSON.stringify(NODES.texts(set, raw)))), out = (plays[code + seed] = []); let p = new DAYS.Play(g, tr), x = seed; p.begin(0, 0);
    while (out.length < 20000) {
      if (p.s.p >= 0) {
        const t = p.times(), from = p.s.at, bare = p.node(p.s.p).k === "end"; if (t.delay) out.push("wait " + t.delay);
        const who = p.node(p.s.p).f, l = p.step(); if (l) out.push((!bare && who !== undefined ? "**" + g.people[who] + ":** " : "") + (bare && !/^\[[^\[\]]*\]$/.test(l.text) ? "[" + l.text + "]" : l.text) + " " + t.idle + " " + t.typing);
        if (p.s.at !== from + t.delay + t.idle + t.typing) kept = false;
      } else if (p.s.stop === "dead") p.retry(p.s.at);
      else if (p.s.stop === "ask") {
        const s = JSON.stringify(p.s); p = new DAYS.Play(g, tr, JSON.parse(s)); kept = kept && JSON.stringify(p.s) === s;
        const o = p.choices(); out.push("choose " + o.map((c) => c[1]).join("|")); x = (Math.imul(x, 1103515245) + 12345) & 0x7fffffff; p.choose(o[(x >>> 8) % o.length][0], p.s.at);
      } else { out.push("end"); break; }
    }
  }
  fs.writeSync(1, JSON.stringify({ langs: langs.map((l) => l[0]), is: DAYS.is(b), plays, kept }));
})();`

type daysPlays struct {
	Langs    []string
	Is, Kept bool
	Plays    map[string][]string
}

// daysStories are the stories of the data folder's canvases, by language.
func daysStories(t *testing.T, data string, langs []string) map[string]*story.Story {
	t.Helper()
	d, err := buildCanvasGame(data)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]*story.Story{}
	for _, l := range langs {
		if out[l], err = canvasStory(variant{unityLang: l}, d); err != nil {
			t.Fatal(err)
		}
	}
	return out
}

// TestWebDaysPlays: the web player reads the canvases of an Android
// package's days and plays them as storyengine does, in each language:
// the same lines, waits, choices, deaths and endings.
func TestWebDaysPlays(t *testing.T) {
	const seeds = 12
	dir := t.TempDir()
	apk, err := os.ReadFile(daysAPK(t, dir))
	if err != nil {
		t.Fatal(err)
	}
	data := filepath.Join(dir, "x")
	writeTree(t, data, zipFiles(t, apk))
	var got daysPlays
	webUni(t, daysScript, &got, data, fmt.Sprint(seeds))
	if !reflect.DeepEqual(got.Langs, []string{"en", "de"}) || !got.Is || !got.Kept {
		t.Errorf("languages %v, is %v, kept %v", got.Langs, got.Is, got.Kept)
	}
	all := ""
	for lang, st := range daysStories(t, filepath.Join(data, filepath.FromSlash(glueAndroid)), got.Langs) {
		for seed := uint32(1); seed <= seeds; seed++ {
			w, g := daysTurns(t, st, seed), got.Plays[fmt.Sprint(lang, seed)]
			all += strings.Join(w, "\n")
			if !slices.Equal(g, w) {
				t.Errorf("play %s %d:\n%s\nwant\n%s", lang, seed, strings.Join(g, "\n"), strings.Join(w, "\n"))
			}
		}
	}
	for _, s := range []string{"in the pond.", "wait 120000", "The lamp helps", "It is dark", "[The end]", "[Tschüss, Bob.]"} {
		if !strings.Contains(all, s) {
			t.Errorf("no play has %q", s)
		}
	}
}
