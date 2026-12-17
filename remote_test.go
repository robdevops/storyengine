package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/robdevops/storyengine/internal/axml/axmltest"
)

// The app id of Alice and Bob's test game.
const remoteApp = "org.example.alicebob"

// remotePkg writes, in a game's folder in root, a package of Alice and
// Bob's story in English and "cn", its manifest naming app at version,
// build 1, and is the package's path.
func remotePkg(t *testing.T, root, app, version string) string {
	t.Helper()
	manifest := axmltest.Tree(axmltest.Element{Name: "manifest", Attrs: []axmltest.Attr{
		{Name: "package", Type: 0x03, Str: app},
		{Res: 0x0101021b, Type: 0x10, Data: 1},
		{Res: 0x0101021c, Type: 0x03, Str: version},
	}})
	files := map[string]string{"AndroidManifest.xml": string(manifest), "classes.dex": "dex"}
	for name, src := range map[string]string{
		"waypoints_en.json":  fixWaypoints("Hello, Bob.", "Hi ", ", Bob here.", "At the gate.", "Bye"),
		"categories_en.json": fixCategoriesEn,
		"waypoints_cn.json":  fixWaypoints("Halo Bob.", "Hai ", ", hier Bob.", "Am Tor.", "Tschau"),
		"categories_cn.json": fixCategoriesCn,
	} {
		files["assets/"+name] = src
	}
	dir := filepath.Join(root, "alice")
	writeFiles(t, dir, map[string]string{"game.apk": zipOf(t, files)})
	return filepath.Join(dir, "game.apk")
}

// remoteFix is a fix file in "cn" whose one fix gives the first line
// text.
func remoteFix(text string) string {
	return `{"lang": "cn", "fixes": [{"id": "W:Start#0", "en": "` + fp("Hello, Bob.") + `", "text": "` + text + `"}]}`
}

// fixSite is an address with an index and files, counting the requests
// for each path.
type fixSite struct {
	srv   *httptest.Server
	mu    sync.Mutex
	files map[string]string
	hits  map[string]int
}

// newFixSite serves files, by path, over TLS.
func newFixSite(t *testing.T, files map[string]string) *fixSite {
	s := &fixSite{files: files, hits: map[string]int{}}
	s.srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		p := strings.TrimPrefix(r.URL.Path, "/fixes/")
		s.hits[p]++
		b, ok := s.files[p]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(b))
	}))
	t.Cleanup(s.srv.Close)
	return s
}

// count is the requests for path so far, all of them for "".
func (s *fixSite) count(path string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if path != "" {
		return s.hits[path]
	}
	n := 0
	for _, h := range s.hits {
		n += h
	}
	return n
}

// use makes the site the address fixes are fetched from, for a new run
// at the time now gives.
func (s *fixSite) use(t *testing.T, now func() time.Time) *remoteFixes {
	t.Helper()
	r, err := newRemote(s.srv.URL+"/fixes/", nil)
	if err != nil {
		t.Fatal(err)
	}
	r.client = s.srv.Client()
	if now != nil {
		r.now = now
	}
	remote = r
	t.Cleanup(func() { remote = nil })
	return r
}

// indexOf is an index of entries, each a file's fields, its sha256
// filled in from the site's files where it is "".
func indexOf(files map[string]string, entries ...map[string]any) string {
	for _, e := range entries {
		if e["sha256"] == nil {
			e["sha256"] = sha256Hex([]byte(files[e["path"].(string)]))
		}
	}
	b, _ := json.Marshal(map[string]any{"format": 1, "files": entries})
	return string(b)
}

// cnEntry is an index entry of a corrections file in "cn" at path, for
// the packages given.
func cnEntry(path string, pkgs ...map[string]any) map[string]any {
	return map[string]any{"path": path, "kind": "corrections", "lang": "cn", "packages": pkgs}
}

// pkgFor is an index's package of the test app at version.
func pkgFor(version string, applied int, made bool) map[string]any {
	return map[string]any{"platform": "android", "id": remoteApp, "version": version, "build": "1", "applied": applied, "made_against": made}
}

// remoteSite is a site with files at their paths and an index of
// entries.
func remoteSite(t *testing.T, files map[string]string, entries ...map[string]any) *fixSite {
	files["index.json"] = indexOf(files, entries...)
	return newFixSite(t, files)
}

// TestRemoteVersions: of the corrections files listing the app, the
// one listed for its version is fetched; else the one made against
// another version; else the one most of whose fixes apply; and its fix
// is applied, the file kept beside the package.
func TestRemoteVersions(t *testing.T) {
	files := map[string]string{"a/one.json": remoteFix("Hallo von eins."), "a/two.json": remoteFix("Hallo von zwei."), "b/three.json": remoteFix("Hallo von drei.")}
	for _, c := range []struct {
		version, want string
		entries       []map[string]any
	}{
		{"2.0", "zwei", []map[string]any{cnEntry("a/one.json", pkgFor("1.0", 9, true)), cnEntry("a/two.json", pkgFor("2.0", 1, false)), cnEntry("b/three.json", pkgFor("3.0", 9, false))}},
		{"4.0", "eins", []map[string]any{cnEntry("a/one.json", pkgFor("1.0", 1, true)), cnEntry("a/two.json", pkgFor("2.0", 9, false))}},
		{"4.0", "drei", []map[string]any{cnEntry("a/one.json", pkgFor("1.0", 1, false)), cnEntry("b/three.json", pkgFor("3.0", 5, false))}},
	} {
		pkg := remotePkg(t, t.TempDir(), remoteApp, c.version)
		site := remoteSite(t, files, c.entries...)
		site.use(t, nil)
		out, _ := checkOut("-v", pkg)
		if !strings.Contains(out, "fixes cn: 1 applied, 0 skipped") {
			t.Errorf("%s: not applied:\n%s", c.version, out)
		}
		b, err := os.ReadFile(pkg + ".fix.cn.fetched.json")
		if err != nil || !strings.Contains(string(b), c.want) {
			t.Errorf("%s: kept %q, want %s's", c.version, b, c.want)
		}
		if c.version == "2.0" && !strings.Contains(out, "listed for version 2.0") {
			t.Errorf("why not said:\n%s", out)
		}
	}
}

// TestRemoteNoMatch: an index with nothing for the app fetches nothing
// and says so; a translation for it is skipped, as it isn't read yet.
func TestRemoteNoMatch(t *testing.T) {
	files := map[string]string{"a/one.json": remoteFix("Hallo."), "a/translation.fr.json": `{"lang": "fr", "fixes": []}`}
	other := cnEntry("a/one.json", map[string]any{"platform": "android", "id": "org.example.other", "version": "1.0"})
	tr := map[string]any{"path": "a/translation.fr.json", "kind": "translation", "lang": "fr", "packages": []map[string]any{pkgFor("1.0", 0, true)}}
	pkg := remotePkg(t, t.TempDir(), remoteApp, "1.0")
	site := remoteSite(t, files, other, tr)
	site.use(t, nil)
	out, code := checkOut("-v", pkg)
	if code != 0 || strings.Contains(out, "fixes cn") || !strings.Contains(out, "the index has no corrections for app "+remoteApp) ||
		!strings.Contains(out, "a/translation.fr.json is a translation into a language the game lacks, which isn't read yet: skipped") {
		t.Errorf("%d\n%s", code, out)
	}
	if site.count("a/one.json")+site.count("a/translation.fr.json") != 0 {
		t.Errorf("fetched: %v", site.hits)
	}
	if _, err := os.Stat(pkg + ".fix.cn.fetched.json"); err == nil {
		t.Error("a file kept")
	}
}

// TestRemoteHashMismatch: a file whose hash isn't the index's is not
// kept or used; one downloaded before is used instead.
func TestRemoteHashMismatch(t *testing.T) {
	files := map[string]string{"a/one.json": remoteFix("Hallo.")}
	bad := cnEntry("a/one.json", pkgFor("1.0", 1, true))
	bad["sha256"] = strings.Repeat("ab", 32)
	pkg := remotePkg(t, t.TempDir(), remoteApp, "1.0")
	site := remoteSite(t, files, bad)
	site.use(t, nil)
	out, _ := checkOut("-v", pkg)
	if strings.Contains(out, "fixes cn") || !strings.Contains(out, "its SHA-256 isn't the index's): none is used") {
		t.Errorf("used:\n%s", out)
	}
	if _, err := os.Stat(pkg + ".fix.cn.fetched.json"); err == nil {
		t.Error("kept")
	}
	writeFiles(t, filepath.Dir(pkg), map[string]string{"game.apk.fix.cn.fetched.json": remoteFix("Hallo von vorher.")})
	site.use(t, nil)
	out, _ = checkOut("-v", pkg)
	if !strings.Contains(out, "fixes cn: 1 applied") || !strings.Contains(out, "game.apk.fix.cn.fetched.json, downloaded before, is used") {
		t.Errorf("the one before not used:\n%s", out)
	}
}

// TestRemoteHandFileWins: a fix file put beside the package by hand is
// used, and nothing is fetched for its language.
func TestRemoteHandFileWins(t *testing.T) {
	files := map[string]string{"a/one.json": remoteFix("Hallo von dort.")}
	pkg := remotePkg(t, t.TempDir(), remoteApp, "1.0")
	writeFiles(t, filepath.Dir(pkg), map[string]string{"game.apk.fix.cn.json": remoteFix("Hallo von hier.")})
	site := remoteSite(t, files, cnEntry("a/one.json", pkgFor("1.0", 1, true)))
	site.use(t, nil)
	out, _ := checkOut("-v", pkg)
	if !strings.Contains(out, "fixes cn: 1 applied") || !strings.Contains(out, "none for cn, as game.apk.fix.cn.json, beside the package, is used") {
		t.Errorf("%s", out)
	}
	if n := site.count(""); n != 0 {
		t.Errorf("%d requests", n)
	}
	vs, _ := packageVariants(filepath.Dir(pkg))
	for _, v := range vs {
		if strings.HasSuffix(v.id, "_cn") && (v.fix == nil || filepath.Base(v.fix.path) != "game.apk.fix.cn.json") {
			t.Errorf("fixes from %+v", v.fix)
		}
	}
}

// TestRemoteOffline: once fetched, the fixes are applied with the
// address gone: from the index and file kept, or, with no index kept,
// from the file alone.
func TestRemoteOffline(t *testing.T) {
	files := map[string]string{"a/one.json": remoteFix("Hallo.")}
	pkg := remotePkg(t, t.TempDir(), remoteApp, "1.0")
	site := remoteSite(t, files, cnEntry("a/one.json", pkgFor("1.0", 1, true)))
	site.use(t, nil)
	if out, _ := checkOut("-v", pkg); !strings.Contains(out, "fixes cn: 1 applied") {
		t.Fatalf("not fetched:\n%s", out)
	}
	site.srv.Close()
	site.use(t, nil)
	if out, _ := checkOut("-v", pkg); !strings.Contains(out, "fixes cn: 1 applied") || !strings.Contains(out, "downloaded before as game.apk.fix.cn.fetched.json, is used") {
		t.Errorf("offline:\n%s", out)
	}
	os.Remove(filepath.Join(filepath.Dir(pkg), remoteIndexCache))
	site.use(t, nil)
	if out, _ := checkOut("-v", pkg); !strings.Contains(out, "fixes cn: 1 applied") || !strings.Contains(out, "no index can be fetched") {
		t.Errorf("offline, no index:\n%s", out)
	}
}

// TestRemoteIndexAge: the index kept is used for a day, then fetched
// again; and once a run however many packages ask.
func TestRemoteIndexAge(t *testing.T) {
	files := map[string]string{"a/one.json": remoteFix("Hallo.")}
	root := t.TempDir()
	pkg := remotePkg(t, root, remoteApp, "1.0")
	site := remoteSite(t, files, cnEntry("a/one.json", pkgFor("1.0", 1, true)))
	start := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		after time.Duration
		want  int
	}{{0, 1}, {time.Hour, 1}, {23 * time.Hour, 1}, {25 * time.Hour, 2}, {26 * time.Hour, 2}} {
		site.use(t, func() time.Time { return start.Add(c.after) })
		checkOut("-v", pkg)
		checkOut("-v", pkg)
		if n := site.count("index.json"); n != c.want {
			t.Errorf("after %v: the index fetched %d times, want %d", c.after, n, c.want)
		}
	}
	if n := site.count("a/one.json"); n != 1 {
		t.Errorf("the file fetched %d times", n)
	}
}

// TestRemoteUntrusted: an index entry whose path leaves the address, or
// with an unknown kind, language or hash, is left out; an index with a
// field not known, or over the size limit, isn't read; a file over the
// limit isn't kept.
func TestRemoteUntrusted(t *testing.T) {
	for _, p := range []string{"../x.json", "/x.json", "a/../x.json", "a//x.json", ".hidden/x.json", `a\x.json`, "a/x.txt", "a/x .json", "https://example.org/x.json", "a/%2e%2e/x.json"} {
		if safeRemotePath(p) {
			t.Errorf("%q let through", p)
		}
	}
	for _, p := range []string{"x.json", "game-1/corrections.cn.json", "a_b/c.d.json"} {
		if !safeRemotePath(p) {
			t.Errorf("%q refused", p)
		}
	}
	files := map[string]string{"a/one.json": remoteFix("Hallo.")}
	sum := sha256Hex([]byte(files["a/one.json"]))
	idx, notes, err := parseIndex([]byte(indexOf(files,
		map[string]any{"path": "../a/one.json", "kind": "corrections", "lang": "cn", "sha256": sum},
		map[string]any{"path": "a/one.json", "kind": "script", "lang": "cn", "sha256": sum},
		map[string]any{"path": "a/one.json", "kind": "corrections", "lang": "../cn", "sha256": sum},
		map[string]any{"path": "a/one.json", "kind": "corrections", "lang": "cn", "sha256": "abc"},
		map[string]any{"path": "a/one.json", "kind": "corrections", "lang": "cn", "sha256": sum})))
	if err != nil || len(idx.Files) != 1 || len(notes) != 4 {
		t.Errorf("%v %v %v", idx, notes, err)
	}
	for _, b := range []string{`{"format": 1, "files": [], "run": "x"}`, `{"format": 2, "files": []}`, `{"format": 1, "files": []} {}`, `[]`} {
		if _, _, err := parseIndex([]byte(b)); err == nil {
			t.Errorf("%s read", b)
		}
	}

	pkg := remotePkg(t, t.TempDir(), remoteApp, "1.0")
	site := newFixSite(t, map[string]string{"index.json": `{"format": 1, "files": [` + strings.Repeat(" ", maxRemoteIndex) + `]}`})
	site.use(t, nil)
	if out, _ := checkOut("-v", pkg); !strings.Contains(out, fmt.Sprintf("no index can be fetched (it is over %d KiB)", maxRemoteIndex>>10)) {
		t.Errorf("a large index:\n%s", out)
	}
	big := strings.Repeat(" ", maxFixFile+1)
	files = map[string]string{"a/big.json": big}
	site = remoteSite(t, files, cnEntry("a/big.json", pkgFor("1.0", 1, true)))
	site.use(t, nil)
	if out, _ := checkOut("-v", pkg); !strings.Contains(out, fmt.Sprintf("a/big.json can't be had (it is over %d KiB)", maxFixFile>>10)) {
		t.Errorf("a large file:\n%s", out)
	}
	if _, err := os.Stat(pkg + ".fix.cn.fetched.json"); err == nil {
		t.Error("kept")
	}
}

// TestRemoteSetting: an empty setting fetches nothing, and a file
// downloaded before isn't used; an address that isn't https is refused.
func TestRemoteSetting(t *testing.T) {
	if r, err := newRemote("  ", nil); r != nil || err != nil {
		t.Errorf("empty: %v %v", r, err)
	}
	for _, bad := range []string{"http://example.org/fixes", "ftp://example.org", "https://", "https://example.org/fixes?x=1", "https://bob@example.org/", "example.org"} {
		if r, err := newRemote(bad, nil); r != nil || err == nil {
			t.Errorf("%s: accepted", bad)
		}
	}
	files := map[string]string{"a/one.json": remoteFix("Hallo.")}
	site := remoteSite(t, files, cnEntry("a/one.json", pkgFor("1.0", 1, true)))
	pkg := remotePkg(t, t.TempDir(), remoteApp, "1.0")
	writeFiles(t, filepath.Dir(pkg), map[string]string{"game.apk.fix.cn.fetched.json": remoteFix("Hallo.")})
	remote = nil
	out, _ := checkOut("-v", pkg)
	if strings.Contains(out, "fixes") || strings.Contains(out, "downloads") || site.count("") != 0 {
		t.Errorf("%d requests:\n%s", site.count(""), out)
	}
	if cfg, _ := loadConfig(func(k string) string {
		return map[string]string{"STORY_STATE_DIR": "/s", "STORY_TRANSLATIONS": " https://example.org/fixes "}[k]
	}); cfg.Translations != "https://example.org/fixes" {
		t.Errorf("setting: %q", cfg.Translations)
	}
}

// TestRemoteFixChecked: a downloaded file's fixes are checked as a fix
// file's are: one that changes an expression line's code is skipped;
// and what is done is logged, once.
func TestRemoteFixChecked(t *testing.T) {
	src := `"Hi " + gameData.story.name + ", Bob here.";`
	files := map[string]string{"a/one.json": `{"lang": "cn", "fixes": [{"id": "W:Start#1", "en": "` + fp(src) + `", "js": "\"Hallo \" + gameData.story.secret + \".\";"}]}`}
	pkg := remotePkg(t, t.TempDir(), remoteApp, "1.0")
	site := remoteSite(t, files, cnEntry("a/one.json", pkgFor("1.0", 1, true)))
	r := site.use(t, nil)
	var logged []string
	r.logf = func(format string, args ...any) { logged = append(logged, fmt.Sprintf(format, args...)) }
	out, _ := checkOut("-v", pkg)
	checkOut("-v", pkg)
	if !strings.Contains(out, "fixes cn: 0 applied, 1 skipped (0 changed source, 0 unknown id, 1 code mismatch, 0 other)") {
		t.Errorf("%s", out)
	}
	if n := strings.Count(strings.Join(logged, "\n"), "was downloaded"); n != 1 {
		t.Errorf("logged %d times: %q", n, logged)
	}
}
