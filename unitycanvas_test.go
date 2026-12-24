package main

import (
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/fungus/fungustest"
	"github.com/robdevops/storyengine/internal/i2"
	"github.com/robdevops/storyengine/internal/i2/i2test"
	"github.com/robdevops/storyengine/internal/il2cpp/il2cpptest"
	sct "github.com/robdevops/storyengine/internal/scenecanvas/scenecanvastest"
	"github.com/robdevops/storyengine/internal/unity/unitytest"
	"github.com/robdevops/storyengine/story"
)

// glueAndroid is where an Android build's data folder is in its APK.
const glueAndroid = "assets/bin/Data"

// glueAssemblies are the assemblies of a build of SceneCanvas graphs
// whose terms are in I2 sources: the graph kit's classes and I2's, with
// a runtime and an engine core that have what both need.
func glueAssemblies() map[string][]byte {
	i2as, scas := i2test.Assemblies(""), sct.Assemblies()
	return map[string][]byte{
		i2test.Corlib: i2as[i2test.Corlib], sct.Core: scas[sct.Core],
		sct.Game: scas[sct.Game], i2test.I2: i2as[i2test.I2],
	}
}

// glueIL2CPP is glueAssemblies' code as IL2CPP makes it: its native
// library and its metadata.
func glueIL2CPP(t *testing.T) (bin, meta []byte) {
	t.Helper()
	var d clr.Domain
	as := glueAssemblies()
	for _, name := range []string{i2test.Corlib, sct.Core, sct.Game, i2test.I2} {
		a, err := clr.Read(as[name])
		if err != nil {
			t.Fatal(err)
		}
		if err := d.Add(a); err != nil {
			t.Fatal(err)
		}
	}
	return il2cpptest.FromDomain(&d)
}

// glueGraph is a graph of one day: Alice greets Bob, Bob answers, and
// the story ends; its lines are terms.
func glueGraph() sct.Build {
	return sct.Build{
		Contacts: []string{"Alice", "Bob"},
		Player:   true, Current: 1,
		Canvases: []sct.Canvas{{Nodes: []sct.Node{
			{Class: "StartNode", Next: sct.To(0, 1)},
			{Class: "TextNode", Next: sct.To(0, 2), Text: "Tag1/hello", From: 1, Seconds: 1},
			{Class: "TextNode", Next: sct.To(0, 3), Text: "Tag1/answer", From: 2, Seconds: 2},
			{Class: "EndNode", Text: "Tag1/bye"},
		}}},
	}
}

// glueTexts are glueGraph's lines in each language, by code.
var glueTexts = map[string][3]string{
	"en": {"Hello, Bob.", "Hi, Alice.", "Goodbye, Alice."},
	"de": {"Hallo, Bob.", "Hi, Alice, hallo.", "Tschüss, Alice."},
	"ru": {"Привет, Боб.", "Привет, Алиса.", "Пока, Алиса."},
	"pt": {"Olá, Bob.", "Oi, Alice.", "Tchau, Alice."},
}

// glueSource is an I2 global source of glueGraph's terms in langs, each
// language's texts glueTexts' for its code cut at a - or _.
func glueSource(langs []i2test.Lang) []byte {
	keys := []string{"Tag1/hello", "Tag1/answer", "Tag1/bye"}
	terms := make([]i2test.Term, len(keys))
	for i, k := range keys {
		terms[i] = i2test.Term{Key: k}
		for _, l := range langs {
			base, _, _ := strings.Cut(strings.ReplaceAll(l.Code, "_", "-"), "-")
			terms[i].Texts = append(terms[i].Texts, glueTexts[base][i])
		}
	}
	return i2test.Asset(langs, terms, i2test.Options{})
}

// glueData is the files of a data folder of glueGraph, in a bundle, with
// a global I2 source of its terms in langs; none if langs is nil.
func glueData(langs []i2test.Lang) map[string][]byte {
	var bun unitytest.Bundle
	fs := glueGraph().FS()
	for _, name := range slices.Sorted(maps.Keys(fs)) {
		bun.Add(name, fs[name], true)
	}
	if langs != nil {
		src := i2test.Build{NoResources: true, Sources: []i2test.Source{{Name: i2.GlobalName, Body: glueSource(langs)}}}
		bun.Add("resources.assets", src.FS()["resources.assets"], true)
	}
	return map[string][]byte{"data.unity3d": bun.Bytes()}
}

// glueAPK writes an Android package of glueGraph made with IL2CPP, with
// its terms in langs, as dir/NAME/game.apk, and is its path.
func glueAPK(t *testing.T, dir, name string, langs []i2test.Lang) string {
	t.Helper()
	bin, meta := glueIL2CPP(t)
	files := map[string][]byte{
		glueAndroid + "/Managed/Metadata/global-metadata.dat": meta,
		"lib/arm64-v8a/libil2cpp.so":                          bin,
	}
	for n, b := range glueData(langs) {
		files[glueAndroid+"/"+n] = b
	}
	p := filepath.Join(dir, name, "game.apk")
	writeTree(t, filepath.Dir(p), map[string][]byte{"game.apk": zipBytes(t, files, true)})
	return p
}

// glueLangs are languages, by code, named after it.
func glueLangs(codes ...string) []i2test.Lang {
	out := make([]i2test.Lang, len(codes))
	for i, c := range codes {
		out[i] = i2test.Lang{Name: "Lang " + c, Code: c}
	}
	return out
}

// resetCanvasGames forgets the builds canvasGames keeps, and keeps no
// unity-langs memo, for the test.
func resetCanvasGames(t *testing.T) {
	t.Helper()
	clear := func() {
		canvasGames.Lock()
		canvasGames.m = map[string]*canvasGameEntry{}
		canvasGames.Unlock()
	}
	clear()
	old, _ := unityLangDirs.Load().(string)
	setUnityLangDir("")
	t.Cleanup(func() {
		clear()
		setUnityLangDir(old)
	})
}

// ids are the variants' ids.
func ids(vs []variant) []string {
	out := make([]string, len(vs))
	for i, v := range vs {
		out[i] = v.id
	}
	return out
}

// storyHas reports whether a passage of st holds text.
func storyHas(st *story.Story, text string) bool {
	for _, p := range st.Passages {
		if strings.Contains(p.Body, text) {
			return true
		}
	}
	return false
}

// TestUnityCanvasLangs: an Android package made with IL2CPP, of
// SceneCanvas graphs whose terms are in two languages, is a story in
// each, English first whatever the source's order, each read in its
// language; check reads both.
func TestUnityCanvasLangs(t *testing.T) {
	resetCanvasGames(t)
	p := glueAPK(t, t.TempDir(), "alice", glueLangs("de", "en"))
	vs, notes := scanPackage(p, "alice")
	if got := ids(vs); !slices.Equal(got, []string{"alice_en", "alice_de"}) || len(notes) != 0 {
		t.Fatalf("ids %v, notes %v", got, notes)
	}
	for _, v := range vs {
		st, err := readVariant(v)
		if err != nil {
			t.Fatalf("%s: %v", v.id, err)
		}
		lines := glueTexts[v.unityLang]
		other := glueTexts["de"]
		if v.unityLang == "de" {
			other = glueTexts["en"]
		}
		for i := range lines {
			if !storyHas(st, lines[i]) || storyHas(st, other[i]) {
				t.Errorf("%s: line %d not in its language", v.id, i)
			}
		}
		if st.NoRewind || len(st.Endings()) != 1 {
			t.Errorf("%s: NoRewind %v, endings %v", v.id, st.NoRewind, st.Endings())
		}
		if v.title != vs[0].title || v.unity != vs[0].unity {
			t.Errorf("%s: %+v", v.id, v)
		}
	}
	var out strings.Builder
	if code := checkFiles([]string{"-v", p}, &out); code != 0 || strings.Count(out.String(), ": ok, 6 passages, 1 endings") != 2 || strings.Contains(out.String(), "left out") {
		t.Errorf("check: %d\n%s", code, out.String())
	}
}

// TestUnityCanvasCodes: a language's I2 code is cut at its first - or
// _, so pt-BR is NAME_pt; a second of the same language, one
// storyengine has no language for, a disabled one and one not loaded
// are left out, each with a note.
func TestUnityCanvasCodes(t *testing.T) {
	resetCanvasGames(t)
	langs := glueLangs("en", "pt-BR", "pt_PT", "xx", "de", "ru")
	langs[4].Flags = 1 // disabled
	langs[5].Flags = 4 // not loaded
	p := glueAPK(t, t.TempDir(), "alice", langs)
	vs, _ := scanPackage(p, "alice")
	if got := ids(vs); !slices.Equal(got, []string{"alice_en", "alice_pt"}) {
		t.Fatalf("ids %v", got)
	}
	st, err := readVariant(vs[1])
	if err != nil {
		t.Fatal(err)
	}
	if !storyHas(st, glueTexts["pt"][0]) {
		t.Error("alice_pt is not in Portuguese")
	}
	for _, want := range []string{
		`left out: language "pt_PT", a second pt`,
		`left out: language "xx", which storyengine has no language for`,
		`left out: language "de", disabled in the game`,
		`left out: language "ru", whose texts are kept outside the build`,
	} {
		if !slices.Contains(st.Notes, want) {
			t.Errorf("no note %q in %q", want, st.Notes)
		}
	}
}

// TestUnityCanvasNoI2: a build made with IL2CPP with no I2 source is one
// story, NAME_en, each line its term as the graph has it, and a note
// says so.
func TestUnityCanvasNoI2(t *testing.T) {
	resetCanvasGames(t)
	p := glueAPK(t, t.TempDir(), "alice", nil)
	vs, _ := scanPackage(p, "alice")
	if got := ids(vs); !slices.Equal(got, []string{"alice_en"}) {
		t.Fatalf("ids %v", got)
	}
	st, err := readVariant(vs[0])
	if err != nil {
		t.Fatal(err)
	}
	if !storyHas(st, "Tag1/hello") || !slices.Contains(st.Notes, "no I2 source: each line is its term as the graph has it") {
		t.Errorf("notes %q", st.Notes)
	}
	// Terms only in a language storyengine lacks: one story, NAME_en,
	// whose read fails, naming the missing language.
	resetCanvasGames(t)
	p = glueAPK(t, t.TempDir(), "bob", glueLangs("xx"))
	vs, _ = scanPackage(p, "bob")
	if got := ids(vs); !slices.Equal(got, []string{"bob_en"}) || vs[0].unityLang != "" {
		t.Fatalf("ids %v", got)
	}
	if _, err := readVariant(vs[0]); err == nil || err.Error() != "no language en in this build" {
		t.Errorf("read: %v", err)
	}
}

// TestUnityCanvasMono: a build made with Mono of SceneCanvas graphs is
// one story, NAME_en, read in English, though its terms are in two
// languages.
func TestUnityCanvasMono(t *testing.T) {
	resetCanvasGames(t)
	files := map[string][]byte{}
	for n, b := range glueData(glueLangs("de", "en")) {
		files[gardenData+"/"+n] = b
	}
	for n, b := range glueAssemblies() {
		files[gardenData+"/Managed/"+n+".dll"] = b
	}
	dir := t.TempDir()
	writeTree(t, filepath.Join(dir, "garden"), map[string][]byte{"garden.zip": zipTree(t, "Garden", files, false)})
	p := filepath.Join(dir, "garden", "garden.zip")
	vs, _ := scanPackage(p, "garden")
	want := unityVariant(p+"!Garden/"+gardenData, "garden")
	want.archive = p
	if len(vs) != 1 || !reflect.DeepEqual(vs[0], want) {
		t.Fatalf("variants %+v", vs)
	}
	st, err := readVariant(vs[0])
	if err != nil {
		t.Fatal(err)
	}
	if !storyHas(st, glueTexts["en"][0]) || storyHas(st, glueTexts["de"][0]) {
		t.Error("not read in English")
	}
}

// TestUnityCanvasFungus: a Fungus build's variants are unityVariant's,
// as before, and reading it builds no SceneCanvas game.
func TestUnityCanvasFungus(t *testing.T) {
	resetCanvasGames(t)
	files := map[string][]byte{}
	for name, b := range fungustest.Build(gardenScenes()...) {
		files[gardenData+"/"+name] = b
	}
	for name, b := range fungustest.Assemblies() {
		files[gardenData+"/Managed/"+name+".dll"] = b
	}
	dir := t.TempDir()
	writeTree(t, dir, map[string][]byte{"garden.zip": zipTree(t, "Garden", files, false)})
	p := filepath.Join(dir, "garden.zip")
	before := canvasBuilds.Load()
	vs, _ := scanPackage(p, "garden")
	want := unityVariant(p+"!Garden/"+gardenData, "garden")
	want.archive = p
	if len(vs) != 1 || !reflect.DeepEqual(vs[0], want) {
		t.Fatalf("variants %+v", vs)
	}
	if _, err := readVariant(vs[0]); err != nil {
		t.Fatal(err)
	}
	if canvasBuilds.Load() != before {
		t.Error("a SceneCanvas game was built")
	}
	data := filepath.Join(t.TempDir(), gardenData)
	writeTree(t, data, func() map[string][]byte {
		m := map[string][]byte{}
		for n, b := range files {
			m[strings.TrimPrefix(n, gardenData+"/")] = b
		}
		return m
	}())
	if got := unityVariants(data, "garden"); !reflect.DeepEqual(got, []variant{unityVariant(data, "garden")}) {
		t.Errorf("in a folder: %+v", got)
	}
}

// TestUnityCanvasFolder: a build made with IL2CPP in a folder, its
// library beside its data folder, is a story in each language too.
func TestUnityCanvasFolder(t *testing.T) {
	resetCanvasGames(t)
	bin, meta := glueIL2CPP(t)
	root := filepath.Join(t.TempDir(), "alice")
	files := map[string][]byte{"Alice_Data/il2cpp_data/Metadata/global-metadata.dat": meta, "GameAssembly.so": bin}
	for n, b := range glueData(glueLangs("en", "de")) {
		files["Alice_Data/"+n] = b
	}
	writeTree(t, root, files)
	vs, _ := scanFolder(root)
	if got := ids(vs); !slices.Equal(got, []string{"alice_en", "alice_de"}) {
		t.Fatalf("ids %v", got)
	}
	var wg sync.WaitGroup
	for _, v := range vs {
		wg.Go(func() {
			if _, err := readVariant(v); err != nil {
				t.Errorf("%s: %v", v.id, err)
			}
		})
	}
	wg.Wait()
}

// wordsIn is canvasWords of set's terms in lang, an I2 language code.
func wordsIn(set i2.Set, lang string) (story.SceneCanvasWords, []string) {
	return canvasWords(set, func(term string) (string, bool) { return set.Text(term, lang) })
}
