package main

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/story"
)

// TestReloadNewText: a reload puts a translation changed at the address
// into the story already loaded, and a playthrough at a choice goes on
// in the new text; the other language's story stays the one it was. A
// file changed by hand is the same. With the address gone, the answer
// says so, and the text stays.
func TestReloadNewText(t *testing.T) {
	r := newRig(t, nil)
	gate := func(text string) string {
		return `{"lang": "cn", "fixes": [` + fixLine("W:Gate#0", "At the gate.", text) + `]}`
	}
	files := map[string]string{"a/one.json": gate("Tor eins.")}
	pkg := remotePkg(t, r.s.cfg.StoryDir, remoteApp, "1.0")
	entry := func() map[string]any { return cnEntry("a/one.json", pkgFor("1.0", 1, true)) }
	site := remoteSite(t, files, entry())
	site.use(t, nil)
	reload := func(want string) {
		t.Helper()
		got, err := r.s.reloadProgress(nil)
		if err != nil || got.String() != want {
			t.Fatalf("%q %v, want %q", got, err, want)
		}
	}
	reload("Added 2 stories")
	reload("Added 0 stories")
	r.story("alice_cn", aliceDM, alice, true)
	r.clock.advance(time.Minute)
	r.posts()
	p := r.s.chats[aliceDM].Play
	if p == nil || !p.Open {
		t.Fatal("not at a choice")
	}
	en, cn := r.s.stories["alice_en"], r.s.stories["alice_cn"]

	files["a/one.json"] = gate("Tor zwei.")
	files["index.json"] = indexOf(files, entry())
	reload("Added 0 stories, updated the text of 1")
	if r.s.stories["alice_en"] != en || r.s.stories["alice_cn"] == cn {
		t.Fatal("the wrong story was replaced")
	}
	if r.s.chats[aliceDM].Play != p || !p.Open {
		t.Fatal("the playthrough was disturbed")
	}
	i := slices.IndexFunc(p.Choices, func(l story.Link) bool { return l.Target == "Gate" })
	if i < 0 {
		t.Fatalf("no choice of the gate in %+v", p.Choices)
	}
	r.pick(strconv.Itoa(i+1), aliceDM, alice)
	r.clock.advance(time.Minute)
	if posts := strings.Join(r.posts(), "\n"); !strings.Contains(posts, "Tor zwei.") {
		t.Errorf("not in the new text: %q", posts)
	}

	hand := pkg + ".fix.cn.json"
	if err := os.WriteFile(hand, []byte(gate("Tor drei.")), 0o600); err != nil {
		t.Fatal(err)
	}
	reload("Added 0 stories, updated the text of 1")
	os.Remove(hand)
	reload("Added 0 stories, updated the text of 1")

	site.srv.Close()
	got, err := r.s.reloadProgress(nil)
	if s := got.String(); err != nil || !strings.HasPrefix(s, "Added 0 stories; the translations' index can't be had (") || strings.Contains(s, "\n") {
		t.Errorf("%q %v", s, err)
	}
}

// TestReloadOtherPackage: a package replaced since keeps the stories
// read from the old one, whatever its fixes: its passages could differ.
func TestReloadOtherPackage(t *testing.T) {
	r := newRig(t, nil)
	pkg := remotePkg(t, r.s.cfg.StoryDir, remoteApp, "1.0")
	if _, err := r.s.reload(); err != nil {
		t.Fatal(err)
	}
	was := r.s.stories["alice_cn"]
	remotePkg(t, r.s.cfg.StoryDir, remoteApp, "1.1")
	if err := os.WriteFile(pkg+".fix.cn.json", []byte(remoteFix("Hallo.")), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := r.s.reloadProgress(nil); err != nil || got != (reloaded{}) || r.s.stories["alice_cn"] != was {
		t.Errorf("%+v %v", got, err)
	}
}

// TestTextStampBase: a translation made from another of the package's
// languages has that language's fixes in its stamp too.
func TestTextStampBase(t *testing.T) {
	es := strings.NewReplacer("All eaten.", "Todo comido.").Replace(tweeSrc)
	pkg := tweeGame(t, map[string]string{"StoryData_es.txt": es})
	if err := os.WriteFile(pkg+".fix.es-419.json", []byte(`{"lang": "es-419", "kind": "translation", "base": "es", "fixes": [`+
		fixLine("T:End#0", "All eaten.", "Ya no queda nada.")+`]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	stamp := func() map[string]textStamp {
		vs, _ := packageVariants(pkg)
		out := map[string]textStamp{}
		for i, s := range textStamps(vs, "x") {
			out[ownCode(vs[i].id)] = s
		}
		return out
	}
	before := stamp()
	putFix(t, pkg, "es", "corrections", fixLine("T:End#0", "All eaten.", "Todo acabado."))
	after := stamp()
	if !before["es"].refixed(after["es"]) || !before["es-419"].refixed(after["es-419"]) || before["en"].refixed(after["en"]) {
		t.Errorf("%v, then %v", before, after)
	}
}

// TestBotReload: the bot's own reload has the engine read its stories
// again, and says in the bot's log what it found.
func TestBotReload(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, r.s.cfg.StoryDir, "second", strings.Replace(testStory, "The Test", "Second", 1))
	var got struct{}
	r.c.result(addon.MethodReload, nil, &got)
	if len(r.s.stories) != 2 {
		t.Fatalf("%d stories, want 2", len(r.s.stories))
	}
	if !strings.Contains(r.logs.String(), "reload: Added 1 story") {
		t.Fatalf("log %q", r.logs.String())
	}
}

// TestStoryMissingAtStart: a play whose story is missing at a start is
// set aside, and goes on at the next start or reload that finds it,
// unless another story is on.
func TestStoryMissingAtStart(t *testing.T) {
	for _, how := range []string{"restart", "reload", "other"} {
		r := newRig(t, nil)
		stories := r.s.cfg.StoryDir
		writeStory(t, stories, "second", strings.Replace(testStory, "The Test", "Second", 1))
		r.restart(nil)
		r.story("test", aliceDM, alice, true)
		r.clock.advance(time.Minute)
		was := r.playOf(aliceDM)
		os.Remove(filepath.Join(stories, "test.twee"))
		r.restart(nil)
		if r.playOf(aliceDM) != nil {
			t.Fatal("a play with no story is on")
		}
		if how == "other" {
			r.story("second", aliceDM, alice, true)
		}
		r.restart(nil) // still missing
		writeStory(t, stories, "test", testStory)
		if how == "reload" {
			r.s.reload()
		} else {
			r.restart(nil)
		}
		p := r.playOf(aliceDM)
		if how == "other" {
			if p == nil || p.Story != "second" || r.chatState(aliceDM).Aside == nil {
				t.Fatalf("with another story on: %+v", p)
			}
			r.story("test", aliceDM, alice, true)
			if r.chatState(aliceDM).Aside != nil {
				t.Fatal("still set aside once its story began afresh")
			}
			continue
		}
		if p == nil || p.Story != "test" || p.Run != was.Run || p.Step != was.Step || p.Passage != was.Passage || p.Watch == was.Watch {
			t.Fatalf("%s: put back as %+v", how, p)
		}
		r.ops()
		if got := r.press(choiceData(p.Run, p.Step, 1), aliceDM, alice); got != "" {
			t.Fatalf("%s: a press %q", how, got)
		}
		if r.clock.advance(time.Minute); len(r.ops()) == 0 {
			t.Fatalf("%s: the play doesn't go on", how)
		}
	}
}

// TestDailyFixes: a running engine looks at the address once a day, and
// has a changed translation with no reload asked for; it reads its
// stories again only when the index has changed, or when something
// couldn't be fetched before; and an address that can't be reached is
// tried again the next day.
func TestDailyFixes(t *testing.T) {
	r := newRig(t, nil)
	files := map[string]string{"a/one.json": remoteFix("Hallo.")}
	pkg := remotePkg(t, r.s.cfg.StoryDir, remoteApp, "1.0")
	entry := func() map[string]any { return cnEntry("a/one.json", pkgFor("1.0", 1, true)) }
	site := remoteSite(t, files, entry())
	down := "" // the path that can't be had
	site.handle = func(w http.ResponseWriter, _ *http.Request, p string) bool {
		if p == down {
			http.Error(w, "down", http.StatusServiceUnavailable)
		}
		return p == down
	}
	site.use(t, nil)
	if _, err := r.s.reload(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r.s.dailyFixes(ctx)
	change := func(text string) {
		files["a/one.json"] = remoteFix(text)
		files["index.json"] = indexOf(files, entry())
	}
	// day goes on by a day, and wants the stories read again or not, text
	// in the file kept, and line in the bot's log, "" for none.
	day := func(again bool, text, line string) {
		t.Helper()
		was, logged := r.s.stories["alice_cn"], r.logs.String()
		r.clock.advance(fixesEvery)
		if got := r.s.stories["alice_cn"] != was; got != again {
			t.Errorf("new text %v, want %v", got, again)
		}
		if b, _ := os.ReadFile(fetchedPath(pkg, "cn")); !strings.Contains(string(b), text) {
			t.Errorf("no %q in %s", text, b)
		}
		got := strings.TrimPrefix(r.logs.String(), logged)
		if !strings.Contains(got, line) || line == "" && strings.Contains(got, "daily check") {
			t.Errorf("log %q, want %q", got, line)
		}
	}
	const updated = "daily check for translations: Added 0 stories, updated the text of 1"
	n := site.count("index.json")
	day(false, `"Hallo."`, "")
	if got := site.count("index.json") - n; got != 1 {
		t.Errorf("the index fetched %d times with nothing changed, want 1", got)
	}
	change("Hallo, neu.")
	day(true, "Hallo, neu.", updated)
	change("Hallo, drei.")
	down = "index.json"
	day(false, "Hallo, neu.", "daily check for translations failed")
	down = "a/one.json"
	day(false, "Hallo, neu.", "can't be had")
	down = "" // the index is the same as at the last check, but not the file
	day(true, "Hallo, drei.", updated)
	cancel()
	change("Hallo, vier.")
	day(false, "Hallo, drei.", "")
}
