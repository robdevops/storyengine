package main

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/robdevops/storyengine/internal/fsb"
	"github.com/robdevops/storyengine/internal/nodechat"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/story"
)

// A Unity build made with IL2CPP can also hold a chat story kept as a
// graph of node components, a scene an episode, its texts I2
// Localization terms (internal/nodechat): several chats go on at once,
// so it is played by an engine of its own. It is read as a build of
// SceneCanvas graphs is (unitycanvas.go, unitylang.go): one story for
// each of its languages, the graph read once for them all.

// nodesConf is such a story's EngineConf, which a cache keeps: its
// engine is built again from the package (lazyNodes).
var nodesConf = []byte(`{"nodes":1}`)

// nodesEngine is the engine of v, in its language, of the graph and
// terms d, with notes on its languages.
func nodesEngine(v variant, d *canvasData) (*nodechat.Engine, []string, error) {
	code := cmp.Or(v.unityLang, "en")
	langs, notes := canvasLangs(d.set)
	at := func(code string) int {
		return slices.IndexFunc(langs, func(l canvasLang) bool { return l.code == code })
	}
	i := at(code)
	if i < 0 || len(d.set) == 0 {
		return nil, nil, fmt.Errorf("no language %s in this build", code)
	}
	in := func(raw string) func(string) (string, bool) {
		return func(term string) (string, bool) { return d.set.Text(term, raw) }
	}
	en := func(string) (string, bool) { return "", false }
	if e := at("en"); e >= 0 {
		en = in(langs[e].raw)
	}
	text, done := termTexts(v.fix, en, in(langs[i].raw))
	defer done()
	e, err := nodechat.New(d.nodes, nodechat.Options{Text: text, Lang: langs[i].code, Now: time.Now,
		Picture: nodesPictureName, Labelled: labelledName,
		Video: nodesVideoName, Sound: nodesSoundName})
	if err != nil {
		return nil, nil, err
	}
	e.Terms(func(term string) { text(term) }) // for done's report of the fixes used
	return e, notes, nil
}

// nodesStory is the story of v of the graph and terms d.
func nodesStory(v variant, d *canvasData) (*story.Story, error) {
	e, notes, err := nodesEngine(v, d)
	if err != nil {
		return nil, err
	}
	st := &story.Story{
		Title: v.title, Start: story.EngineStart, Engine: e, EngineConf: nodesConf,
		Passages:    map[string]*story.Passage{},
		Checkpoints: []story.Link{{Target: story.EngineStart, Text: e.FirstLabel()}},
		Picture:     nodesPicture(v), Videos: nodesVideos(v), Sound: nodesSound(v),
	}
	if e.Map() != nil {
		st.Map = &unityMap{v.unity, e}
	}
	counts := e.Counts()
	var out []string
	for _, k := range slices.Sorted(maps.Keys(counts)) {
		if counts[k] > 0 {
			out = append(out, fmt.Sprintf("%s: %d", k, counts[k]))
		}
	}
	st.Notes = append(st.Notes, fmt.Sprintf("episodes: %d", e.Episodes()), "in its graph: "+strings.Join(out, ", "))
	if n := len(e.AllPlaces()); n > 0 {
		st.Notes = append(st.Notes, fmt.Sprintf("places on its map: %d", n))
	}
	for _, k := range slices.Sorted(maps.Keys(d.nodes.Notes)) {
		st.Notes = append(st.Notes, fmt.Sprintf("left out: %d %s", d.nodes.Notes[k], k))
	}
	st.Notes = append(st.Notes, d.notes...)
	st.Notes = append(st.Notes, notes...)
	return st, nil
}

// nodesPicture reads the pictures of v's build.
func nodesPicture(v variant) *story.Picture {
	data := v.unity
	return &story.Picture{Open: func(name string) ([]byte, error) { return unityPicture(data, name) }, Slow: true}
}

// nodesSoundName names the sound clip p of the build: its file, and its
// place in it.
// nodesPictureName is a picture's name, for unityPicture: "@" and its
// quarter turns are last where it is turned.
func nodesPictureName(p nodechat.Pic) string {
	turn := ""
	if p.Turn > 0 {
		turn = "@" + strconv.Itoa(p.Turn)
	}
	return fmt.Sprintf("%s/%d/%d%s.png", p.File, p.Index, p.ID, turn)
}

func nodesSoundName(p nodechat.Pic) string { return fmt.Sprintf("%s/%d/%d.ogg", p.File, p.Index, p.ID) }

// nodesSound reads the sound clips of v's build, each put in an Ogg
// container as it is read, its sound left as it is.
func nodesSound(v variant) *story.Sound {
	data := v.unity
	return &story.Sound{Open: func(name string) ([]byte, error) {
		rest, id := path.Split(strings.TrimSuffix(name, ".ogg"))
		file, index := path.Split(strings.TrimSuffix(rest, "/"))
		at, err := strconv.ParseInt(index, 10, 32)
		if err != nil {
			return nil, errNoClip
		}
		n, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			return nil, errNoClip
		}
		b, err := unityClip(data, strings.TrimSuffix(file, "/"), unity.PPtr{FileID: int32(at), PathID: n}, maxClip)
		if err != nil {
			return nil, err
		}
		return fsb.Ogg(b)
	}}
}

var errNoClip = errors.New("no such sound clip")

// lazyNodes is the lazy Engine of v on a cache hit: built again from its
// package.
func lazyNodes(v variant) *lazyEngine {
	return &lazyEngine{ready: make(chan struct{}), build: func() (story.Engine, error) {
		v := v
		v.fix = v.fix.afresh()
		d, err := canvasGameOf(v.unity)
		if errors.Is(err, errDotNet) {
			d, err = dotNetGraphs(v.unity)
		}
		if err != nil {
			return nil, err
		}
		if d.nodes == nil {
			return nil, errors.New("not a chat story of node graphs")
		}
		e, _, err := nodesEngine(v, d)
		if err != nil {
			return nil, err
		}
		return e, nil
	}}
}
