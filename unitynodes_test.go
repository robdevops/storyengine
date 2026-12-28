package main

import (
	"bytes"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/fsb"
	"github.com/robdevops/storyengine/internal/fsb/fsbtest"
	"github.com/robdevops/storyengine/internal/i2"
	"github.com/robdevops/storyengine/internal/i2/i2test"
	"github.com/robdevops/storyengine/internal/il2cpp/il2cpptest"
	"github.com/robdevops/storyengine/internal/nodechat"
	nct "github.com/robdevops/storyengine/internal/nodechat/nodechattest"
	sct "github.com/robdevops/storyengine/internal/scenecanvas/scenecanvastest"
	"github.com/robdevops/storyengine/internal/unity/unitytest"
	"github.com/robdevops/storyengine/story"
)

// nodesAPK writes an Android package, made with IL2CPP, of the sample
// chat story of node graphs, its terms in English and German, and the
// German video and its sound clip in it, as dir/chat.apk, and is its path.
func nodesAPK(t *testing.T, dir string) string { return nodesAPKOf(t, dir, nct.Sample()) }

// nodesAPKOf is nodesAPK of the story sample.
func nodesAPKOf(t *testing.T, dir string, sample nct.Build) string {
	t.Helper()
	bin, meta := nodesCode(t, il2cpptest.FromDomain)
	writeTree(t, dir, map[string][]byte{"chat.apk": zipBytes(t, map[string][]byte{
		glueAndroid + "/Managed/Metadata/global-metadata.dat": meta,
		"lib/arm64-v8a/libil2cpp.so":                          bin,
		glueAndroid + "/data.unity3d":                         nodesData(sample),
		"assets/garten.mp4":                                   []byte("de"),
		glueAndroid + "/" + nct.SoundFile:                     nct.SoundBytes(),
	}, true)})
	return filepath.Join(dir, "chat.apk")
}

// nodesCode is the native library and the metadata of the chat games'
// code, as build makes them of it.
func nodesCode(t *testing.T, build func(*clr.Domain) (bin, meta []byte)) (bin, meta []byte) {
	t.Helper()
	as := nct.Assemblies()
	i2as := i2test.Assemblies("")
	as[i2test.Corlib], as[i2test.I2] = i2as[i2test.Corlib], i2as[i2test.I2]
	var d clr.Domain
	for _, name := range []string{i2test.Corlib, sct.Core, nct.Game, i2test.I2} {
		a, err := clr.Read(as[name])
		if err != nil {
			t.Fatal(err)
		}
		if err := d.Add(a); err != nil {
			t.Fatal(err)
		}
	}
	bin, meta = build(&d)
	return bin, il2cpptest.WithLiterals(meta, nct.Literals...)
}

// nodesData is the bundle of the story sample, its terms in English and
// German.
func nodesData(sample nct.Build) []byte {
	langs := glueLangs("de", "en")
	terms := make([]i2test.Term, len(nct.Keys))
	for i, k := range nct.Keys {
		terms[i] = i2test.Term{Key: k, Texts: []string{nct.Texts["de"][i], nct.Texts["en"][i]}}
	}
	var bun unitytest.Bundle
	fs := sample.FS()
	for _, name := range slices.Sorted(maps.Keys(fs)) {
		bun.Add(name, fs[name], true)
	}
	src := i2test.Build{NoResources: true, Sources: []i2test.Source{{Name: i2.GlobalName, Body: i2test.Asset(langs, terms, i2test.Options{})}}}
	bun.Add("resources.assets", src.FS()["resources.assets"], true)
	return bun.Bytes()
}

// TestUnityNodes: an Android package made with IL2CPP, of a chat story
// of node graphs whose terms are in two languages, is a story in each,
// the graph read once for both; it is checked with no problems, played
// to its end, and read again from the story cache with its engines built
// again from the package.
func TestUnityNodes(t *testing.T) {
	resetCanvasGames(t)
	dir := t.TempDir()
	p := nodesAPK(t, dir)
	var out strings.Builder
	if code := checkFiles([]string{"-v", p}, &out); code != 0 || strings.Count(out.String(), ": ok, ") != 2 {
		t.Fatalf("check: %d\n%s", code, out.String())
	}
	for _, want := range []string{"episodes: 2", "calls: 1",
		"1 in the package, 0 in the media folder", "0 in the package, 0 in the media folder", "beside it, 1 not found",
		"group chats: 1", "typed answers: 1"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("no %q in:\n%s", want, out.String())
		}
	}
	out.Reset()
	if code := playthrough([]string{"-runs", "3", dir}, &out, &out); code != 0 {
		t.Fatalf("playthrough: %d\n%s", code, out.String())
	}
	r := newRig(t, nil)
	vs, _ := scanFolder(dir)
	if got := ids(vs); len(got) != 2 || !strings.HasSuffix(got[0], "_en") || !strings.HasSuffix(got[1], "_de") {
		t.Fatalf("ids %v", got)
	}
	before := canvasBuilds.Load()
	resetCanvasGames(t)
	fresh, hit := r.s.packageReads(vs, func() {})
	if hit || len(fresh) != 2 || fresh[0].err != nil || fresh[1].err != nil {
		t.Fatalf("fresh %v %+v", hit, fresh)
	}
	if n := canvasBuilds.Load() - before; n != 1 {
		t.Errorf("the graph was read %d times", n)
	}
	vs, _ = scanFolder(dir)
	reads, hit := r.s.packageReads(vs, func() {})
	if !hit || len(reads) != 2 {
		t.Fatalf("want a hit: %v %d", hit, len(reads))
	}
	for i, code := range []string{"en", "de"} {
		st := fresh[i].st
		if _, ok := st.Engine.(*nodechat.Engine); !ok || st.Checkpoints[0].Text != "Episode 1" || st.Picture == nil {
			t.Fatalf("%s: story %+v", code, st)
		}
		l, ok := reads[i].st.Engine.(*lazyEngine)
		if !ok || reads[i].st.Picture == nil {
			t.Fatalf("%s: engine %T", code, reads[i].st.Engine)
		}
		if !l.Has(nodechat.Ending) {
			t.Errorf("%s: the ending is no id", code)
		}
		vars := story.Vars{story.ReaderName: "Bob"}
		want, err := st.Engine.Step(nil, story.EngineStart, vars)
		if err != nil {
			t.Fatal(err)
		}
		hi := strings.ReplaceAll(nct.Texts[code][slices.Index(nct.Keys, "d1/hi")], "[reader]", "Bob")
		if want.Lines[0] != "**Alice:** "+hi {
			t.Errorf("%s: first line %q", code, want.Lines[0])
		}
		// Its call plays a video, the German one in the package, the
		// English one there once the owner has put it beside the package,
		// for the cached story too.
		file := map[string]string{"en": "media/garden.mp4", "de": "app/garten.mp4"}[code]
		if got := st.Engine.(*nodechat.Engine).Videos(); !slices.Equal(got, []string{file}) {
			t.Fatalf("%s: its videos %q", code, got)
		}
		if code == "en" {
			if _, err := reads[i].st.Videos.Open(file, 100); err != story.ErrNoVideo {
				t.Errorf("%s: a video that isn't there: %v", code, err)
			}
			writeTree(t, dir, map[string][]byte{file: []byte(code)})
		}
		for _, st := range []*story.Story{st, reads[i].st} {
			if b, err := st.Videos.Open(file, 100); err != nil || string(b) != code {
				t.Errorf("%s: its video %q, %v", code, b, err)
			}
		}
		// Its voice message is the build's own sound in an Ogg container.
		sounds := st.Sounds()
		if len(sounds) != 1 {
			t.Fatalf("%s: its sounds %q", code, sounds)
		}
		for _, st := range []*story.Story{st, reads[i].st} {
			b, err := st.Sound.Open(sounds[0])
			if err != nil || !fsb.IsOgg(b) || fsb.Duration(b) != 209*time.Millisecond || !bytes.Contains(b, fsbtest.Packets(10, 30)[9]) {
				t.Errorf("%s: its sound clip: %d bytes, %v", code, len(b), err)
			}
			for _, bad := range []string{"", "a.ogg", "level0/x/1.ogg", "level0/0/x.ogg", "level0/0/1.ogg", "level9/0/1.ogg", "../level0/0/1.ogg"} {
				if _, err := st.Sound.Open(bad); err == nil {
					t.Errorf("%s: opened %q", code, bad)
				}
			}
		}
		got, err := l.Step(nil, story.EngineStart, vars)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: first turn from the cache %+v, want %+v (%v)", code, got, want, err)
		}
	}
}

// TestSlimUnityNodes: a slim copy of a package of a chat story of node
// graphs keeps the video and the sound in it.
func TestSlimUnityNodes(t *testing.T) {
	resetCanvasGames(t)
	dir := t.TempDir()
	dest := filepath.Join(dir, "slim.apk")
	if out, code := slimOut("-v", nodesAPK(t, dir), "-o", dest); code != 0 || !strings.Contains(out, "plays the same: 2 stories") {
		t.Fatalf("slim: %d\n%s", code, out)
	}
	if !slices.Contains(zipNamesOf(t, dest), "assets/garten.mp4") {
		t.Error("the slim copy lost its video")
	}
	if !slices.Contains(zipNamesOf(t, dest), glueAndroid+"/"+nct.SoundFile) {
		t.Error("the slim copy lost its sound")
	}
}
