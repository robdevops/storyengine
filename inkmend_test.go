package main

import (
	"math/rand/v2"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/story"
)

// TestInkMended: a choice whose link one language's part lacks goes on
// where the package's other language goes, a cached build too, and check
// says so; the language with the link is as it was.
func TestInkMended(t *testing.T) {
	setAPKDir(t.TempDir())
	defer setAPKDir("")
	files := inkAPKFiles()
	const talk = "assets/x/ink/talk-fr.json"
	const link = `{"-\u003e":"sad"},`
	n := strings.Count(files[talk], link)
	if n != 1 {
		t.Fatalf("%d links to cut", n)
	}
	files[talk] = strings.Replace(files[talk], link, "", 1)
	dir := filepath.Join(t.TempDir(), "garden")
	writeFiles(t, dir, map[string]string{"garden.apks": splitPackage(t, files, false)})
	const note = "choices that led nowhere: 1 given"
	noted := func(st *story.Story) bool {
		return slices.ContainsFunc(st.Notes, func(n string) bool { return strings.HasPrefix(n, note) })
	}
	fr, v := readInkVariant(t, dir, "garden_fr")
	en, _ := readInkVariant(t, dir, "garden_en")
	if !noted(fr) || noted(en) {
		t.Errorf("notes %q, %q", fr.Notes, en.Notes)
	}
	conf, _, ok := storedInk(fr.EngineConf)
	if !ok {
		t.Fatal("no stored configuration")
	}
	learned := inkLearned.Load()
	b, err := buildInk(v, conf)
	if err != nil || inkLearned.Load() != learned {
		t.Fatalf("not built from the cache: %v", err)
	}
	for _, e := range []story.Engine{fr.Engine, b.e} {
		for seed := range uint64(20) {
			if r := e.Run(rand.New(rand.NewPCG(seed, 1)), 1000, nil); r.Err != nil {
				t.Fatalf("seed %d: %v", seed, r.Err)
			}
		}
	}

	// A play saved before the link was given carries on where it was.
	v.inkPeers = nil
	old, err := buildInk(v, nil)
	if err != nil {
		t.Fatal(err)
	}
	tr, err := old.e.Step(nil, story.EngineStart, story.Vars{})
	for err == nil && len(tr.Choices) == 0 && !tr.End {
		tr, err = old.e.Step(tr.State, tr.Next, tr.Vars)
	}
	if err != nil || len(tr.Choices) != 2 {
		t.Fatalf("no menu: %v", err)
	}
	if now, exact, _, err := fr.Engine.Carry(tr.State); err != nil || !exact || slices.Equal(now, tr.State) {
		t.Errorf("carried: exact %t, %v", exact, err)
	}

	// With no link in any language, check counts it, with the four of the
	// lexicon, which are the same in all.
	files["assets/x/ink/talk-en.json"] = strings.Replace(files["assets/x/ink/talk-en.json"], link, "", 1)
	dir = filepath.Join(t.TempDir(), "garden")
	writeFiles(t, dir, map[string]string{"garden.apks": splitPackage(t, files, false)})
	fr, _ = readInkVariant(t, dir, "garden_fr")
	if !slices.ContainsFunc(fr.Notes, func(n string) bool { return strings.HasPrefix(n, "choices that lead nowhere: 5,") }) {
		t.Errorf("notes %q", fr.Notes)
	}
}
