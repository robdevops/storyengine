package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPackageCache(t *testing.T) {
	r := newRig(t, nil)
	dir := filepath.Join(r.dir, "stories")
	archive := filepath.Join(dir, "game.slim.zip")
	write := func(title, ending string) {
		writeFiles(t, dir, map[string]string{
			"game.slim.zip":     appAPK(t, "org.example.alice", map[string]string{"StoryData_en.txt": gameStory(title, "Hello.")}),
			"alice_en.add.twee": ":: StoryEndings\n[[" + ending + "|Bye]]\n",
		})
	}
	restart := func(hit bool, title, ending string) {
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
		if e, _ := st.Ending("Bye"); e.Text != ending {
			t.Fatalf("ending %q", e.Text)
		}
	}
	write("Alice", "Home")
	restart(false, "Alice", "Home")
	restart(true, "Alice", "Home")
	write("Alice", "Gate")
	restart(false, "Alice", "Gate")
	write("Carol", "Gate")
	restart(false, "Carol", "Gate")
	path := filepath.Join(r.dir, "story-cache", sha256Hex([]byte(archive))+".cache")
	data, err := os.ReadFile(path)
	if err != nil || len(data) < 66 {
		t.Fatalf("cache: %v", err)
	}
	data[len(data)-2] ^= 1
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	restart(false, "Carol", "Gate")
	restart(true, "Carol", "Gate")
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
