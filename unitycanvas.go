package main

import (
	"cmp"
	"errors"
	"fmt"
	"iter"
	"slices"

	"github.com/robdevops/storyengine/internal/i2"
	"github.com/robdevops/storyengine/internal/nodechat"
	"github.com/robdevops/storyengine/internal/scenecanvas"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/layout"
	"github.com/robdevops/storyengine/story"
)

// A Unity build whose story is SceneCanvas graphs, their lines I2
// Localization terms, is read as one story for each of the game's
// languages storyengine has (unitylang.go): the graphs by package
// scenecanvas, the terms by package i2, both laid out by one
// layout.Layouts for the build's version of Unity, and the story made by
// story.ParseSceneCanvas with each term in the story's language.

// canvasData is what is kept of a build's SceneCanvas graphs once read:
// the graphs, the I2 sources searched in I2's order, and notes on what
// of them is left out, with counts and code names only.
type canvasData struct {
	game  *scenecanvas.Game
	nodes *nodechat.Game // a chat story of node graphs instead (unitynodes.go), if not nil
	set   i2.Set
	notes []string
}

// canvasDataOf reads the SceneCanvas graphs and the I2 sources of the
// build b, whose script classes src describes.
func canvasDataOf(b *unity.Build, src layout.Source) (*canvasData, error) {
	ver, ok := unity.ParseVersion(b.Unity())
	if !ok {
		ver = unity.Unity2019 // as fungus.Read takes a build that doesn't say
	}
	l := layout.NewFor(src, ver)
	g, err := scenecanvas.Read(b, l)
	var nodes *nodechat.Game
	if errors.Is(err, scenecanvas.ErrNone) && nodechat.Is(b, l) {
		nodes, err = nodechat.Read(b, l)
		if code, ok := src.(interface{ Literals() iter.Seq[string] }); ok && err == nil {
			nodes.Online.FromCode(code.Literals())
		}
	}
	if err != nil {
		return nil, err
	}
	srcs, notes, err := i2.Find(b, l)
	if err != nil {
		return nil, fmt.Errorf("its I2 sources: %w", err)
	}
	d := &canvasData{game: g, nodes: nodes, set: i2.Set(srcs), notes: notes}
	for _, s := range srcs {
		for _, n := range s.Notes {
			d.notes = append(d.notes, "an I2 source: "+n)
		}
	}
	if len(srcs) == 0 {
		d.notes = append(d.notes, "no I2 source: each line is its term as the graph has it")
	}
	slices.Sort(d.notes)
	d.notes = slices.Compact(d.notes)
	return d, nil
}

// readUnityCanvas reads the SceneCanvas graphs of the Unity build b,
// opened for v as ub, its classes laid out from src, as v's story.
func readUnityCanvas(v variant, ub *unityBuild, b *unity.Build, src layout.Source) (*story.Story, error) {
	d, err := canvasDataOf(b, src)
	if err != nil {
		return nil, err
	}
	return canvasStory(v, d)
}

// canvasStory is the story of v, in its language, English if it names
// none, of the graphs and terms d.
func canvasStory(v variant, d *canvasData) (*story.Story, error) {
	if d.nodes != nil {
		return nodesStory(v, d)
	}
	code := cmp.Or(v.unityLang, "en")
	langs, langNotes := canvasLangs(d.set)
	var translate func(string) (string, bool)
	var words story.SceneCanvasWords
	var wordNotes []string
	if len(d.set) > 0 {
		i := slices.IndexFunc(langs, func(l canvasLang) bool { return l.code == code })
		if i < 0 {
			return nil, fmt.Errorf("no language %s in this build", code)
		}
		in := func(raw string) func(string) (string, bool) {
			return func(term string) (string, bool) { return d.set.Text(term, raw) }
		}
		en := func(string) (string, bool) { return "", false }
		if e := slices.IndexFunc(langs, func(l canvasLang) bool { return l.code == "en" }); e >= 0 {
			en = in(langs[e].raw)
		}
		var done func()
		translate, done = termTexts(v.fix, en, in(langs[i].raw))
		defer done()
		words, wordNotes = canvasWords(d.set, translate)
	} else if err := v.fix.refuse(errNoKeys); err != nil {
		return nil, err
	}
	// NoRewind is not set: a day's restart and going back to an earlier
	// choice are both offered after an ending.
	st, err := story.ParseSceneCanvas(d.game, story.SceneCanvasOptions{Translate: translate, Title: v.title, Words: words})
	if err != nil {
		return nil, err
	}
	st.Notes = append(st.Notes, d.notes...)
	st.Notes = append(st.Notes, langNotes...)
	st.Notes = append(st.Notes, wordNotes...)
	return st, nil
}
