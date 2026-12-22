package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestUnityLangsOnce: the four stories of a build made with IL2CPP, read
// at once after its scan, share one read of the build.
func TestUnityLangsOnce(t *testing.T) {
	resetCanvasGames(t)
	p := glueAPK(t, t.TempDir(), "alice", glueLangs("en", "de", "ru", "pt"))
	before := canvasBuilds.Load()
	vs, _ := scanPackage(p, "alice")
	if got := ids(vs); !slices.Equal(got, []string{"alice_en", "alice_de", "alice_ru", "alice_pt"}) {
		t.Fatalf("ids %v", got)
	}
	var wg sync.WaitGroup
	for _, v := range vs {
		wg.Go(func() {
			st, err := readVariant(v)
			if err != nil || !storyHas(st, glueTexts[v.unityLang][1]) {
				t.Errorf("%s: %v", v.id, err)
			}
		})
	}
	wg.Wait()
	if n := canvasBuilds.Load() - before; n != 1 {
		t.Errorf("built %d times", n)
	}
	// Each read on its own, the build kept, builds nothing more.
	for _, v := range vs {
		if _, err := readVariant(v); err != nil {
			t.Fatal(err)
		}
	}
	if n := canvasBuilds.Load() - before; n != 1 {
		t.Errorf("built %d times", n)
	}
}

// TestUnityLangMemo: the scan of a build made with IL2CPP writes its
// languages' codes to the unity-langs memo, and the next scan takes
// them from it, reading nothing, until the zip's size, last change or
// digest, or the unity reader's revision, is not the memo's.
func TestUnityLangMemo(t *testing.T) {
	resetCanvasGames(t)
	memoDir := filepath.Join(t.TempDir(), "unity-langs")
	setUnityLangDir(memoDir)
	p := glueAPK(t, t.TempDir(), "alice", glueLangs("en", "de"))
	data := p + "!" + glueAndroid
	file := unityLangFile(data)
	if file != filepath.Join(memoDir, sha256Hex([]byte(data))) {
		t.Fatalf("memo file %s", file)
	}
	forget := func() {
		canvasGames.Lock()
		canvasGames.m = map[string]*canvasGameEntry{}
		canvasGames.Unlock()
	}
	scan := func(what string, wantBuilt bool) {
		t.Helper()
		forget()
		before := canvasBuilds.Load()
		vs, _ := scanPackage(p, "alice")
		if got := ids(vs); !slices.Equal(got, []string{"alice_en", "alice_de"}) {
			t.Errorf("%s: ids %v", what, got)
		}
		if built := canvasBuilds.Load() != before; built != wantBuilt {
			t.Errorf("%s: built %v", what, built)
		}
	}
	scan("first", true)
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	st, _ := os.Stat(p)
	want := fmt.Sprintf("1 %d %d %d %s en,de\n", readerCacheRevisions.unity, st.Size(), st.ModTime().UnixNano(), fileDigest(p))
	if string(b) != want {
		t.Fatalf("memo %q, want %q", b, want)
	}
	scan("memo", false)

	edit := func(field int, to string) {
		t.Helper()
		f := strings.Fields(want)
		f[field] = to
		if err := os.WriteFile(file, []byte(strings.Join(f, " ")+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	edit(2, "1")
	scan("size", true)
	edit(3, "1")
	scan("last change", true)
	edit(4, strings.Repeat("0", 64))
	scan("digest", true)
	if b, _ := os.ReadFile(file); string(b) != want {
		t.Errorf("memo not written again: %q", b)
	}
	scan("memo again", false)

	defer func(r int) { readerCacheRevisions.unity = r }(readerCacheRevisions.unity)
	readerCacheRevisions.unity++
	scan("revision", true)
	readerCacheRevisions.unity--

	// The zip changed: its size and digest differ.
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(p, later, later); err != nil {
		t.Fatal(err)
	}
	scan("touched", true)
	// A memo that can't be read is read afresh.
	if err := os.WriteFile(file, []byte("Alice"), 0o600); err != nil {
		t.Fatal(err)
	}
	scan("broken", true)
	// With no memo folder, as for the CLI, a scan writes nothing.
	setUnityLangDir("")
	os.RemoveAll(memoDir)
	scan("no folder", true)
	if _, err := os.Stat(memoDir); !os.IsNotExist(err) {
		t.Errorf("memo folder: %v", err)
	}
}

// TestUnityLangReplay: the files of a build made with IL2CPP that its
// read opened are traced, and those it missed watched, when a story is
// read from the build kept, whether it was read before the trace began
// or during it.
func TestUnityLangReplay(t *testing.T) {
	for _, during := range []bool{false, true} {
		t.Run(fmt.Sprint("during ", during), func(t *testing.T) {
			resetCanvasGames(t)
			p := glueAPK(t, t.TempDir(), "alice", glueLangs("en", "de"))
			vs, _ := scanPackage(p, "alice")
			if len(vs) != 2 {
				t.Fatalf("ids %v", ids(vs))
			}
			if !during {
				if _, err := readVariant(vs[0]); err != nil {
					t.Fatal(err)
				}
			} else {
				canvasGames.Lock()
				canvasGames.m = map[string]*canvasGameEntry{}
				canvasGames.Unlock()
			}
			stop, watch := traceUnityStart(p), watchUnity(p)
			before := canvasBuilds.Load()
			if _, err := readVariant(vs[1]); err != nil {
				t.Fatal(err)
			}
			traced, w := stop(), watch()
			if built := canvasBuilds.Load() != before; built != during {
				t.Errorf("built %v", built)
			}
			for _, name := range []string{
				glueAndroid + "/data.unity3d",
				glueAndroid + "/Managed/Metadata/global-metadata.dat",
				"lib/arm64-v8a/libil2cpp.so",
			} {
				if !traced[name] {
					t.Errorf("%s not traced: %v", name, traced)
				}
			}
			if !w.code[glueAndroid] {
				t.Errorf("its code's folder not watched: %v", w.code)
			}
		})
	}
}

// TestUnityLangMissedReplay: a library missed by the read that built the
// build kept is noted as missed by a later read's watch too.
func TestUnityLangMissedReplay(t *testing.T) {
	resetCanvasGames(t)
	_, meta := glueIL2CPP(t)
	files := map[string][]byte{glueAndroid + "/Managed/Metadata/global-metadata.dat": meta}
	for n, b := range glueData(glueLangs("en")) {
		files[glueAndroid+"/"+n] = b
	}
	p := filepath.Join(t.TempDir(), "game.apk")
	if err := os.WriteFile(p, zipBytes(t, files, true), 0o600); err != nil {
		t.Fatal(err)
	}
	data := p + "!" + glueAndroid
	if _, err := canvasGameOf(data); err == nil {
		t.Fatal("read with no library")
	}
	watch := watchUnity(p)
	_, err := readVariant(variant{id: "game_en", unity: data, unityLang: "en"})
	if w := watch(); err == nil || !w.missed["lib/arm64-v8a/libil2cpp.so"] {
		t.Errorf("%v, missed %v", err, w.missed)
	}
	if got := unityVariants(data, "game"); len(got) != 1 || got[0].unityLang != "" {
		t.Errorf("variants %+v", got)
	}
}

// TestUnityLangPackageKey: the story cache's key of a build's stories
// in each language changes with the unity reader's revision, and with
// their languages.
func TestUnityLangPackageKey(t *testing.T) {
	resetCanvasGames(t)
	p := glueAPK(t, t.TempDir(), "alice", glueLangs("en", "de"))
	vs, _ := scanPackage(p, "alice")
	key := packageKey(vs, readerCacheRevisions)
	if key == "" {
		t.Fatal("no key")
	}
	revs := readerCacheRevisions
	revs.unity++
	if packageKey(vs, revs) == key {
		t.Error("the key is the same at another revision")
	}
	if packageKey(vs[:1], readerCacheRevisions) == key {
		t.Error("the key is the same with one language")
	}
	if packageKey(vs, readerCacheRevisions) != key {
		t.Error("the key changed")
	}
}

// TestUnityLangNested: a data folder in an APK in a zip, as a zip of
// split APKs has in base.apk, is asked for its languages, as its APK
// isn't listed, if the zip holds that APK; a build there that can't be
// read so is one story, unityVariant's.
func TestUnityLangNested(t *testing.T) {
	resetCanvasGames(t)
	p := filepath.Join(t.TempDir(), "alice.zip")
	if err := os.WriteFile(p, zipBytes(t, map[string][]byte{"base.apk": []byte("Alice")}, false), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		apk   string
		asked bool
	}{{"base.apk", true}, {"other.apk", false}} {
		data := p + "!" + c.apk + "!" + glueAndroid
		before := canvasBuilds.Load()
		got := unityVariants(data, "alice")
		if asked := canvasBuilds.Load() != before; asked != c.asked {
			t.Errorf("%s: asked %v", c.apk, asked)
		}
		if want := []variant{unityVariant(data, "alice")}; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %+v", c.apk, got)
		}
	}
}
