package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/axml/axmltest"
	"github.com/robdevops/storyengine/internal/chatcode/chattest"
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
		if strings.Count(logs, "game.slim.zip: (") != 1 {
			t.Fatalf("expected one package log: %s", logs)
		}
		// A read, not a cache hit, says first that it has begun.
		if n := strings.Count(logs, "game.slim.zip: reading…"); n != 1 && !hit || n != 0 && hit {
			t.Fatalf("want a reading line only on a miss (hit %v): %s", hit, logs)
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

// TestCacheInk: a cache hit gives a compiled-ink story an engine, built
// later from its stored configuration with no learning, whose first
// turn is a fresh read's, and whose pictures and clips open; the hit
// reads nothing of the package until then, the code included.
func TestCacheInk(t *testing.T) {
	r := newRig(t, nil)
	dir, _ := inkGame(t, filepath.Join(r.dir, "stories"))
	vs, _ := scanFolder(dir)
	fresh, hit := r.s.packageReads(vs, func() {})
	if hit || len(fresh) != 2 || fresh[0].err != nil || !fresh[0].st.Picture.Slow {
		t.Fatalf("fresh %v %+v", hit, fresh)
	}
	if _, _, ok := storedInk(fresh[0].st.EngineConf); !ok {
		t.Fatal("no stored configuration")
	}
	// A fresh read keeps its built engine until the saved plays are
	// carried onto it; then, with no play on, it too is built again,
	// from what it learned, once played.
	var learnedOf []story.Engine // as read, its engines learned
	for i, rd := range fresh {
		if _, ok := rd.st.Engine.(*lazyEngine); ok {
			t.Fatalf("%s: fresh engine %T before the plays are carried", vs[i].id, rd.st.Engine)
		}
		learnedOf = append(learnedOf, rd.st.Engine)
	}
	r.s.mu.Lock()
	r.s.unbuildLocked()
	r.s.mu.Unlock()
	for i, rd := range fresh {
		if l, ok := rd.st.Engine.(*lazyEngine); !ok || l.Built() {
			t.Fatalf("%s: fresh engine %T, built", vs[i].id, rd.st.Engine)
		}
	}
	learned := inkLearned.Load()
	var names []string
	pkgReadHook = func(name string) { names = append(names, name) }
	defer func() { pkgReadHook = nil }()
	vs, _ = scanFolder(dir)
	reads, hit := r.s.packageReads(vs, func() {})
	if !hit || len(reads) != 2 {
		t.Fatalf("want a hit: %v %d", hit, len(reads))
	}
	if len(names) != 0 {
		t.Errorf("a hit read %q", names)
	}
	for i, rd := range reads {
		l, ok := rd.st.Engine.(*lazyEngine)
		if !ok || l.Built() {
			t.Fatalf("%s: engine %T, built before its first use", vs[i].id, rd.st.Engine)
		}
		want, err := learnedOf[i].Step(nil, story.EngineStart, story.Vars{})
		if err != nil {
			t.Fatal(err)
		}
		got, err := l.Step(nil, story.EngineStart, story.Vars{})
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: first turn %+v, want %+v (%v)", vs[i].id, got, want, err)
		}
		if !slices.Equal(l.Endings(), learnedOf[i].Endings()) {
			t.Errorf("%s: endings %q", vs[i].id, l.Endings())
		}
		if rd.st.Picture == nil || rd.st.Sound == nil {
			t.Fatalf("%s: no picture or sound", vs[i].id)
		}
		if _, err := rd.st.Picture.Open("assets/x/pics/beach.xnb"); err != nil {
			t.Error(err)
		}
		if _, err := rd.st.Sound.Open("assets/x/audio/en/hello_1.mp3"); err != nil {
			t.Error(err)
		}
	}
	if n := inkLearned.Load() - learned; n != 0 {
		t.Errorf("a hit learned %d times", n)
	}
	if !slices.ContainsFunc(names, func(n string) bool { return strings.HasPrefix(n, "assets/x/ink/") }) {
		t.Errorf("the build read no parts: %q", names)
	}
}

// TestCacheInkBadConf: an entry whose stored configuration is not this
// build's is a miss.
func TestCacheInkBadConf(t *testing.T) {
	r := newRig(t, nil)
	dir, _ := inkGame(t, filepath.Join(r.dir, "stories"))
	vs, _ := scanFolder(dir)
	reads, _ := r.s.packageReads(vs, func() {})
	key := packageKey(vs, readerCacheRevisions)
	path := filepath.Join(r.dir, "story-cache", sha256Hex([]byte(vs[0].archive))+".cache")
	if cachedReads(path, key, vs) == nil {
		t.Fatal("no hit")
	}
	for _, conf := range []string{"", "{}", `{"Rev": -1}`, "not json"} {
		for _, rd := range reads {
			rd.st.EngineConf = []byte(conf)
		}
		if err := saveReads(path, key, reads); err != nil {
			t.Fatal(err)
		}
		if cachedReads(path, key, vs) != nil {
			t.Errorf("conf %q hit", conf)
		}
	}
}

// TestPackageCacheInkRevisions: an ink change invalidates only the
// caches of ink stories, and an Android one those too.
func TestPackageCacheInkRevisions(t *testing.T) {
	archive := filepath.Join(t.TempDir(), "sample.zip")
	if err := os.WriteFile(archive, []byte("synthetic archive"), 0600); err != nil {
		t.Fatal(err)
	}
	inkV := variant{archive: archive, id: "garden_en", ink: []string{"assets/x/ink/talk-en.json"}, app: &pkgApp{}}
	twee := variant{archive: archive, id: "bob", twee: "story.twee", app: &pkgApp{}}
	if inkV.readerEngine() != inkEngine {
		t.Fatal(inkV.readerEngine())
	}
	base := packageKey([]variant{inkV}, cacheRevisions{})
	if packageKey([]variant{inkV}, cacheRevisions{ink: 1}) == base || packageKey([]variant{inkV}, cacheRevisions{android: 1}) == base {
		t.Error("ink cache kept over a revision")
	}
	if packageKey([]variant{twee}, cacheRevisions{ink: 1}) != packageKey([]variant{twee}, cacheRevisions{}) {
		t.Error("an ink change invalidated a Twee cache")
	}
	if readerCacheRevisions.ink < 1 || readerCacheRevisions.android < 1 {
		t.Errorf("revisions %+v", readerCacheRevisions)
	}
}

// TestCacheNoProblems: a cached entry holds only the story's snapshot.
// Packages aren't checked at load, so their problem count isn't cached,
// and the cache version was bumped when it went.
func TestCacheNoProblems(t *testing.T) {
	st, err := story.Parse(strings.NewReader(gameStory("Alice", "Hello.")), "alice")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "x.cache")
	if err := saveReads(path, "key", []read{{st: st, problems: 3}}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var e map[string]json.RawMessage
	if err := json.Unmarshal(data[cacheHeaderSize:], &e); err != nil {
		t.Fatal(err)
	}
	if _, ok := e["Snapshot"]; !ok || len(e) != 1 {
		t.Errorf("entry keys: %v", slices.Collect(maps.Keys(e)))
	}
	if got := cachedReads(path, "key", []variant{{id: "alice", twee: "a.txt"}}); len(got) != 1 || got[0].problems != 0 {
		t.Errorf("read back %v", got)
	}
}

// TestNoStoryLogged: a game whose story can't be read is said to have
// none in the bot's log, not counted as one.
func TestNoStoryLogged(t *testing.T) {
	r := newRig(t, nil)
	writeTree(t, filepath.Join(r.dir, "stories", "other"), chatFiles("Bob_Data", chattest.Options{NoReset: true}))
	r.restart(nil)
	logs := r.logs.String()
	if !strings.Contains(logs, "other: reading…") || !strings.Contains(logs, "other: no story storyengine can read; ") || strings.Contains(logs, "other: (") {
		t.Errorf("log %q", logs)
	}
}
