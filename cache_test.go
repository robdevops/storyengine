package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/axml/axmltest"
	"github.com/robdevops/storyengine/story"
)

func TestPackageCache(t *testing.T) {
	r := newRig(t, nil)
	dir := filepath.Join(r.dir, "stories")
	archive := filepath.Join(dir, "game.slim.zip")
	write := func(title, hello string) {
		writeFiles(t, dir, map[string]string{
			"game.slim.zip": appAPK(t, "org.example.alice", map[string]string{"StoryData_en.txt": gameStory(title, hello)}),
		})
	}
	restart := func(hit bool, title, hello string) {
		t.Helper()
		before := len(r.logs.String())
		r.restart(nil)
		logs := r.logs.String()[before:]
		if strings.Count(logs, "game.slim.zip:") != 1 {
			t.Fatalf("expected one package log: %s", logs)
		}
		_, timing, ok := strings.Cut(logs, "game.slim.zip: (1 story) ")
		line, _, _ := strings.Cut(timing, "\n")
		if !ok || strings.HasSuffix(line, " (cached)") != hit {
			t.Fatalf("want cache hit %v: %s", hit, logs)
		}
		st := r.s.stories["alice_en"]
		if st == nil || st.Title != title {
			t.Fatalf("want %s: %s", title, logs)
		}
		if p := st.Passages["Start"]; p == nil || !strings.HasPrefix(p.Body, hello) {
			t.Fatalf("start %+v", p)
		}
	}
	write("Alice", "Hello.")
	restart(false, "Alice", "Hello.")
	restart(true, "Alice", "Hello.")
	write("Alice", "Hi.")
	restart(false, "Alice", "Hi.")
	write("Carol", "Hi.")
	restart(false, "Carol", "Hi.")
	path := filepath.Join(r.dir, "story-cache", sha256Hex([]byte(archive))+".cache")
	data, err := os.ReadFile(path)
	if err != nil || len(data) < 66 {
		t.Fatalf("cache: %v", err)
	}
	data[len(data)-2] ^= 1
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	restart(false, "Carol", "Hi.")
	restart(true, "Carol", "Hi.")
}

func TestPackageCacheUnavailable(t *testing.T) {
	r := newRig(t, nil)
	writeFiles(t, r.dir, map[string]string{"story-cache": "occupied", "stories/garden.zip": appAPK(t, "org.example.garden", map[string]string{"StoryData_en.txt": gameStory("Garden", "Hello.")})})
	r.restart(nil)
	if r.s.stories["garden_en"] == nil {
		t.Fatal(r.logs.String())
	}
}

func TestCacheResources(t *testing.T) {
	r := newRig(t, nil)
	dir := filepath.Join(r.dir, "stories")
	for _, folder := range []string{"faces", "light", "garden"} {
		if err := os.Mkdir(filepath.Join(dir, folder), 0700); err != nil {
			t.Fatal(err)
		}
	}
	writeFiles(t, dir, map[string]string{
		"faces/game.apk":  facesApp(t),
		"light/game.zip":  lightPackage(t),
		"garden/game.apk": planPackage(t, planApp{until: "Gate"}),
	})
	r.restart(nil)
	r.restart(nil)
	if strings.Count(r.logs.String(), "(cached)") != 3 {
		t.Fatal(r.logs.String())
	}
	st := r.s.stories["faces_en"]
	if st == nil || st.Voices == nil || st.Voices.Open == nil {
		t.Fatal("missing voices")
	}
	if b, err := st.Voices.Open(st.Voices.Speakers["bob"].Picture); err != nil || string(b) != facePNG {
		t.Fatal("missing portrait", err)
	}
	if st := r.s.stories["light_en"]; st == nil || st.Picture == nil || st.Picture.Choose == nil {
		t.Fatal("missing picture rule")
	}
	if st := r.s.stories["garden_en"]; st == nil || st.Map == nil {
		t.Fatal("missing map")
	}
}

func TestCacheTranslation(t *testing.T) {
	r := newRig(t, nil)
	_, pkg := fixGame(t, filepath.Join(r.dir, "stories"))
	for _, word := range []string{"Hallo", "Hello"} {
		writeFix(t, pkg, `[{"id":"W:Start#0","en":"`+fp("Hello, Bob.")+`","text":"`+word+`!"}]`)
		for range 2 {
			r.restart(nil)
			st := r.s.stories["alice_cn"]
			if st == nil || !strings.Contains(st.Passages["Start"].Body, word+"!") {
				t.Fatalf("missing %s: %s", word, r.logs.String())
			}
		}
	}
	if strings.Count(r.logs.String(), "(cached)") != 2 {
		t.Fatal(r.logs.String())
	}
}

func TestPackageCacheReaderRevisions(t *testing.T) {
	archive := filepath.Join(t.TempDir(), "sample.zip")
	if err := os.WriteFile(archive, []byte("synthetic archive"), 0600); err != nil {
		t.Fatal(err)
	}
	unity := variant{archive: archive, id: "alice", title: "Alice", unity: "build"}
	twee := variant{archive: archive, id: "bob", title: "Bob", twee: "story.twee", app: &pkgApp{}}
	graph := variant{archive: archive, id: "graph", nge: "story.nge", app: &pkgApp{}}
	waypoints := variant{archive: archive, id: "waypoints", waypoints: "waypoints.json", app: &pkgApp{}}
	for _, tc := range []struct {
		name           string
		variants       []variant
		unity, android bool
	}{
		{"Unity", []variant{unity}, true, false},
		{"Twee", []variant{twee}, false, true},
		{"graph", []variant{graph}, false, true},
		{"waypoints", []variant{waypoints}, false, true},
		{"mixed", []variant{twee, unity}, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			legacy := fmt.Sprintf("story-cache-v%d\n%q %s\n", cacheVersion, archive, fileDigest(archive))
			for _, v := range tc.variants {
				legacy += fmt.Sprintf("%q %q %q\n", v.id, v.title, v.file())
			}
			base := packageKey(tc.variants, cacheRevisions{})
			if base != sha256Hex([]byte(legacy)) {
				t.Fatal("zero revisions changed the existing cache key")
			}
			if changed := packageKey(tc.variants, cacheRevisions{unity: 1}) != base; changed != tc.unity {
				t.Fatalf("Unity change invalidates this cache = %t, want %t", changed, tc.unity)
			}
			if changed := packageKey(tc.variants, cacheRevisions{android: 1}) != base; changed != tc.android {
				t.Fatalf("Android change invalidates this cache = %t, want %t", changed, tc.android)
			}
			if changed := packageKey(tc.variants, cacheRevisions{graph: 1}) != base; changed != (tc.name == "graph") {
				t.Fatalf("graph change invalidates this cache = %t", changed)
			}
		})
	}
}

// soundStory is a Twee story whose Start plays the clip hi.mp3, once
// alone and once with a caption.
const soundStory = ":: StoryTitle\nAlice\n\n:: StorySpeakers\nalice: Alice\nbob: Bob\n\n" +
	":: Start\nHello, Bob.\n<alice><<audio \"hi.mp3\">></alice>\n<alice><<audio \"hi.mp3\">>Listen.</alice>\n[[Bye]]\n\n:: Bye\nBye from Alice.\n"

// soundPackage is an app whose Twee story is story, holding the clips
// hi.mp3 and music.mp3, which nothing plays, beside its assets/.
func soundPackage(t *testing.T, story, hi string) string {
	return zipOf(t, map[string]string{
		"AndroidManifest.xml":     string(axmltest.Manifest("org.example.alice", true, false)),
		"classes.dex":             "dex",
		"assets/StoryData_en.txt": story,
		"hi.mp3":                  hi,
		"music.mp3":               "ID3 music",
	})
}

// TestCacheSound: a cached Twee story that plays a clip still reads it
// from its package, as one read afresh does, and Render keeps it.
func TestCacheSound(t *testing.T) {
	r := newRig(t, nil)
	writeFiles(t, filepath.Join(r.dir, "stories"), map[string]string{"alice.zip": soundPackage(t, soundStory, "ID3 hello")})
	for i := range 2 {
		r.restart(nil)
		if cached := strings.Contains(r.logs.String(), "(cached)"); cached != (i == 1) {
			t.Fatalf("load %d: cached %t\n%s", i, cached, r.logs.String())
		}
		st := r.s.stories["alice_en"]
		if st == nil || st.Sound == nil || st.Sound.Open == nil {
			t.Fatalf("load %d: no sound\n%s", i, r.logs.String())
		}
		if b, err := st.Sound.Open("hi.mp3"); err != nil || string(b) != "ID3 hello" {
			t.Fatalf("load %d: clip %q, %v", i, b, err)
		}
		if p := story.Check(st); len(p) != 0 {
			t.Fatalf("load %d: problems %v", i, p)
		}
		res, err := st.Render(st.Passages["Start"], story.Vars{}, nil)
		if err != nil || !maps.Equal(res.Audio, map[int]string{1: "hi.mp3", 2: "hi.mp3"}) {
			t.Fatalf("load %d: audio %v, %v", i, res.Audio, err)
		}
	}
}

// TestCacheSoundNoApp: a cached entry that records a Sound misses when
// its variant has no app to read clips from.
func TestCacheSoundNoApp(t *testing.T) {
	st, err := story.Parse(strings.NewReader(soundStory), "alice")
	if err != nil {
		t.Fatal(err)
	}
	st.Sound = &story.Sound{Open: func(string) ([]byte, error) { return nil, nil }}
	path := filepath.Join(t.TempDir(), "x.cache")
	if err := saveReads(path, "key", []read{{st: st}}); err != nil {
		t.Fatal(err)
	}
	if got := cachedReads(path, "key", []variant{{id: "alice", twee: "a.txt"}}); got != nil {
		t.Errorf("hit with no app: %v", got)
	}
	app := &pkgApp{open: func(name string, _ uint64) ([]byte, error) { return []byte("clip " + name), nil }}
	got := cachedReads(path, "key", []variant{{id: "alice", twee: "a.txt", app: app}})
	if len(got) != 1 || got[0].st.Sound == nil {
		t.Fatalf("no hit with an app: %v", got)
	}
	if b, err := got[0].st.Sound.Open("hi.mp3"); err != nil || string(b) != "clip hi.mp3" {
		t.Errorf("clip %q, %v", b, err)
	}
}

// TestCacheNoSound: a story that plays no clip is given no Sound, so
// its cached entry is as it was.
func TestCacheNoSound(t *testing.T) {
	r := newRig(t, nil)
	writeFiles(t, filepath.Join(r.dir, "stories"), map[string]string{"alice.zip": soundPackage(t, gameStory("Alice", "Hello."), "ID3 hello")})
	r.restart(nil)
	if st := r.s.stories["alice_en"]; st == nil || st.Sound != nil {
		t.Fatalf("sound on a story with no clip\n%s", r.logs.String())
	}
}
