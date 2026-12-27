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

// remoteApk is the files of a package of Alice and Bob's story in
// English and "cn", its manifest naming app at version, build 1, by
// path in the package.
func remoteApk(app, version string) map[string]string {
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
	return files
}

// remotePkg writes, in a game's folder in root, a package of
// remoteApk's, and is the package's path.
func remotePkg(t *testing.T, root, app, version string) string {
	t.Helper()
	dir := filepath.Join(root, "alice")
	writeFiles(t, dir, map[string]string{"game.apk": zipOf(t, remoteApk(app, version))})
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
	srv    *httptest.Server
	mu     sync.Mutex
	files  map[string]string
	hits   map[string]int
	handle func(w http.ResponseWriter, r *http.Request, path string) bool // if set, answers a request first, true if it did
}

// newFixSite serves files, by path, over TLS.
func newFixSite(t *testing.T, files map[string]string) *fixSite {
	s := &fixSite{files: files, hits: map[string]int{}}
	s.srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		p := strings.TrimPrefix(r.URL.Path, "/fixes/")
		s.hits[p]++
		if s.handle != nil && s.handle(w, r, p) {
			return
		}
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
	r.client.Transport = s.srv.Client().Transport // the test server's certificate, with the redirect rules kept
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
		out, _ := checkOut("-vv", pkg)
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
// and says so; a language the package has takes no translation listed
// for another version of it.
func TestRemoteNoMatch(t *testing.T) {
	files := map[string]string{"a/one.json": remoteFix("Hallo."), "a/translation.cn.json": `{"lang": "cn", "kind": "translation", "fixes": []}`}
	other := cnEntry("a/one.json", map[string]any{"platform": "android", "id": "org.example.other", "version": "1.0"})
	tr := map[string]any{"path": "a/translation.cn.json", "kind": "translation", "lang": "cn", "packages": []map[string]any{pkgFor("0.9", 0, true)}}
	pkg := remotePkg(t, t.TempDir(), remoteApp, "1.0")
	site := remoteSite(t, files, other, tr)
	site.use(t, nil)
	out, code := checkOut("-vv", pkg)
	if code != 0 || strings.Contains(out, "fixes cn") || !strings.Contains(out, "the index has no corrections for app "+remoteApp) {
		t.Errorf("%d\n%s", code, out)
	}
	if site.count("a/one.json")+site.count("a/translation.cn.json") != 0 {
		t.Errorf("fetched: %v", site.hits)
	}
	if _, err := os.Stat(pkg + ".fix.cn.fetched.json"); err == nil {
		t.Error("a file kept")
	}
}

// TestRemoteEnglish: corrections to a game's own English are fetched and
// applied too, those of the other languages still checked against the
// English as the game has it; an index with none for it says nothing.
func TestRemoteEnglish(t *testing.T) {
	files := map[string]string{"a/one.json": remoteFix("Hallo."), "a/en.json": strings.Replace(remoteFix("Good evening, Bob."), `"cn"`, `"en"`, 1)}
	cn := cnEntry("a/one.json", pkgFor("1.0", 1, true))
	en := cnEntry("a/en.json", pkgFor("1.0", 1, true))
	en["lang"] = "en"
	for _, both := range []bool{true, false} {
		pkg := remotePkg(t, t.TempDir(), remoteApp, "1.0")
		entries := []map[string]any{cn}
		if both {
			entries = append(entries, en)
		}
		site := remoteSite(t, files, entries...)
		site.use(t, nil)
		out, _ := checkOut("-vv", pkg)
		if !strings.Contains(out, "fixes cn: 1 applied, 0 skipped") || strings.Contains(out, "fixes en: 1 applied, 0 skipped") != both || strings.Contains(out, "en: the index has no") {
			t.Errorf("both %v:\n%s", both, out)
		}
		st, _ := storyIn(t, pkg, "en")
		if st == nil || strings.Contains(st.Passages["Start"].Body, "Good evening, Bob.") != both {
			t.Errorf("both %v: the English isn't right", both)
		}
	}
}

// TestRemoteTranslationOver: a translation the index lists for the very
// package, its platform, version and build, takes the place of the
// package's own story in the language, over corrections to it, the story
// keeping its id; one for the other platform or another build doesn't.
func TestRemoteTranslationOver(t *testing.T) {
	files := map[string]string{"a/one.json": remoteFix("Hallo."), "a/all.json": `{"lang": "cn", "kind": "translation", "fixes": [{"id": "W:Start#0", "en": "` + fp("Hello, Bob.") + `", "text": "Ganz neu, Bob."}]}`}
	on := func(platform, build string) map[string]any {
		p := pkgFor("1.0", 1, true)
		p["platform"], p["build"] = platform, build
		return map[string]any{"path": "a/all.json", "kind": "translation", "lang": "cn", "packages": []map[string]any{p}}
	}
	for _, c := range []struct {
		platform, build string
		over            bool
	}{{"android", "1", true}, {"android", "2", false}, {"ios", "1", false}} {
		pkg := remotePkg(t, t.TempDir(), remoteApp, "1.0")
		remoteSite(t, files, cnEntry("a/one.json", pkgFor("1.0", 1, true)), on(c.platform, c.build)).use(t, nil)
		st, v := storyIn(t, pkg, "cn")
		if st == nil || !strings.HasSuffix(v.id, "_cn") {
			t.Fatalf("%+v: no story: %+v", c, v)
		}
		body := st.Passages["Start"].Body
		if got := strings.Contains(body, "Ganz neu, Bob."); got != c.over || strings.Contains(body, "hier Bob") == c.over {
			t.Errorf("%+v: %q", c, body)
		}
		if vs, _ := packageVariants(pkg); len(vs) != 2 {
			t.Errorf("%+v: %d stories", c, len(vs))
		}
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
	out, _ := checkOut("-vv", pkg)
	if strings.Contains(out, "fixes cn") || !strings.Contains(out, "its SHA-256 isn't the index's): none is used") {
		t.Errorf("used:\n%s", out)
	}
	if _, err := os.Stat(pkg + ".fix.cn.fetched.json"); err == nil {
		t.Error("kept")
	}
	writeFiles(t, filepath.Dir(pkg), map[string]string{"game.apk.fix.cn.fetched.json": remoteFix("Hallo von vorher.")})
	site.use(t, nil)
	out, _ = checkOut("-vv", pkg)
	if !strings.Contains(out, "fixes cn: 1 applied") || !strings.Contains(out, "game.apk.fix.cn.fetched.json, downloaded before, is used") {
		t.Errorf("the one before not used:\n%s", out)
	}
}

// TestRemoteHandFileWins: a fix file put beside the package by hand is
// used, and nothing is fetched for its language: only the index, which
// says what languages the package lacks there are translations into.
func TestRemoteHandFileWins(t *testing.T) {
	files := map[string]string{"a/one.json": remoteFix("Hallo von dort.")}
	pkg := remotePkg(t, t.TempDir(), remoteApp, "1.0")
	writeFiles(t, filepath.Dir(pkg), map[string]string{"game.apk.fix.cn.json": remoteFix("Hallo von hier.")})
	site := remoteSite(t, files, cnEntry("a/one.json", pkgFor("1.0", 1, true)))
	site.use(t, nil)
	out, _ := checkOut("-vv", pkg)
	if !strings.Contains(out, "fixes cn: 1 applied") || !strings.Contains(out, "none for cn, as game.apk.fix.cn.json, beside the package, is used") {
		t.Errorf("%s", out)
	}
	if n := site.count(""); n != site.count("index.json") {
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
	if out, _ := checkOut("-vv", pkg); !strings.Contains(out, "fixes cn: 1 applied") {
		t.Fatalf("not fetched:\n%s", out)
	}
	site.srv.Close()
	site.use(t, nil)
	if out, _ := checkOut("-vv", pkg); !strings.Contains(out, "fixes cn: 1 applied") || !strings.Contains(out, "downloaded before as game.apk.fix.cn.fetched.json, is used") {
		t.Errorf("offline:\n%s", out)
	}
	os.Remove(filepath.Join(filepath.Dir(pkg), remoteIndexCache))
	site.use(t, nil)
	if out, _ := checkOut("-vv", pkg); !strings.Contains(out, "fixes cn: 1 applied") || !strings.Contains(out, "no index can be fetched") {
		t.Errorf("offline, no index:\n%s", out)
	}
}

// TestRemoteIndexFresh: each run fetches the index, once however many
// packages ask, so a file changed since is had at the next start; a file
// that hasn't changed isn't fetched again.
func TestRemoteIndexFresh(t *testing.T) {
	files := map[string]string{"a/one.json": remoteFix("Hallo.")}
	pkg := remotePkg(t, t.TempDir(), remoteApp, "1.0")
	entry := func() map[string]any { return cnEntry("a/one.json", pkgFor("1.0", 1, true)) }
	site := remoteSite(t, files, entry())
	r := site.use(t, nil)
	run := func(index, file int, text string) {
		t.Helper()
		r.newRun()
		checkOut("-vv", pkg)
		checkOut("-vv", pkg)
		if a, b := site.count("index.json"), site.count("a/one.json"); a != index || b != file {
			t.Errorf("the index fetched %d times, the file %d, want %d and %d", a, b, index, file)
		}
		if b, _ := os.ReadFile(pkg + ".fix.cn.fetched.json"); !strings.Contains(string(b), text) {
			t.Errorf("no %q in %s", text, b)
		}
	}
	run(1, 1, "Hallo.")
	run(2, 1, "Hallo.")
	files["a/one.json"] = remoteFix("Hallo, neu.")
	files["index.json"] = indexOf(files, entry())
	run(3, 2, "Hallo, neu.")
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
	if out, _ := checkOut("-vv", pkg); !strings.Contains(out, fmt.Sprintf("no index can be fetched (it is over %d KiB)", maxRemoteIndex>>10)) {
		t.Errorf("a large index:\n%s", out)
	}
	big := strings.Repeat(" ", maxFixFile+1)
	files = map[string]string{"a/big.json": big}
	site = remoteSite(t, files, cnEntry("a/big.json", pkgFor("1.0", 1, true)))
	site.use(t, nil)
	if out, _ := checkOut("-vv", pkg); !strings.Contains(out, fmt.Sprintf("a/big.json can't be had (it is over %d KiB)", maxFixFile>>10)) {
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
	out, _ := checkOut("-vv", pkg)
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
	out, _ := checkOut("-vv", pkg)
	checkOut("-vv", pkg)
	if !strings.Contains(out, "fixes cn: 0 applied, 1 skipped (0 changed source, 0 unknown id, 1 code mismatch, 0 other)") {
		t.Errorf("%s", out)
	}
	if n := strings.Count(strings.Join(logged, "\n"), "was downloaded"); n != 1 {
		t.Errorf("logged %d times: %q", n, logged)
	}
}

// TestRemoteStrictKeys: an index with a key in another letter case, or
// one twice in an object, isn't read, as encoding/json alone would.
func TestRemoteStrictKeys(t *testing.T) {
	sum := strings.Repeat("ab", 32)
	entry := `{"path": "a/one.json", "kind": "corrections", "lang": "cn", "sha256": "` + sum + `", "packages": [{"platform": "android", "id": "org.example.alicebob", "version": "1.0"}]}`
	if idx, _, err := parseIndex([]byte(`{"format": 1, "files": [` + entry + `]}`)); err != nil || len(idx.Files) != 1 {
		t.Fatalf("a good index: %v %v", idx, err)
	}
	for _, b := range []string{
		`{"FORMAT": 1, "files": []}`,
		`{"format": 1, "format": 1, "files": []}`,
		`{"format": 1, "Files": [` + entry + `]}`,
		`{"format": 1, "files": [` + strings.Replace(entry, `"path"`, `"PATH"`, 1) + `]}`,
		`{"format": 1, "files": [` + strings.Replace(entry, `"kind": "corrections"`, `"kind": "corrections", "kind": "translation"`, 1) + `]}`,
		`{"format": 1, "files": [` + strings.Replace(entry, `"version"`, `"Version"`, 1) + `]}`,
		`{"format": 1, "files": [` + strings.Replace(entry, `"id"`, `"id": "org.example.other", "id"`, 1) + `]}`,
	} {
		if _, _, err := parseIndex([]byte(b)); err == nil {
			t.Errorf("%s read", b)
		}
	}
}

// TestRemoteRedirects: a redirect to an address that isn't https isn't
// followed, nor more than maxRedirects of them.
func TestRemoteRedirects(t *testing.T) {
	pkg := remotePkg(t, t.TempDir(), remoteApp, "1.0")
	site := newFixSite(t, map[string]string{})
	site.handle = func(w http.ResponseWriter, r *http.Request, p string) bool {
		http.Redirect(w, r, "http://"+r.Host+"/fixes/index.json", http.StatusFound)
		return true
	}
	site.use(t, nil)
	if out, _ := checkOut("-vv", pkg); !strings.Contains(out, "no index can be fetched (it can't be fetched: redirected to an address that isn't https)") {
		t.Errorf("to http:\n%s", out)
	}
	if n := site.count(""); n != 1 {
		t.Errorf("to http: %d requests", n)
	}

	site = newFixSite(t, map[string]string{})
	site.handle = func(w http.ResponseWriter, r *http.Request, p string) bool {
		http.Redirect(w, r, "/fixes/index.json", http.StatusFound)
		return true
	}
	site.use(t, nil)
	if out, _ := checkOut("-vv", pkg); !strings.Contains(out, "no index can be fetched (it can't be fetched: redirected too many times)") {
		t.Errorf("a loop:\n%s", out)
	}
	if n := site.count(""); n != maxRedirects+1 {
		t.Errorf("a loop: %d requests, want %d", n, maxRedirects+1)
	}
}

// TestRemoteTimes: a request is cut off when the run's time for
// requests is up, and none is made after; what was kept before is used.
func TestRemoteTimes(t *testing.T) {
	files := map[string]string{"a/one.json": remoteFix("Hallo.")}
	pkg := remotePkg(t, t.TempDir(), remoteApp, "1.0")

	// The address answers slowly: the request is cut off.
	site := remoteSite(t, files, cnEntry("a/one.json", pkgFor("1.0", 1, true)))
	site.handle = func(w http.ResponseWriter, r *http.Request, p string) bool {
		select {
		case <-r.Context().Done():
		case <-time.After(5 * time.Second):
		}
		return true
	}
	r := site.use(t, nil)
	r.deadline = time.Now().Add(200 * time.Millisecond)
	start := time.Now()
	out, _ := checkOut("-vv", pkg)
	if !strings.Contains(out, "no index can be fetched (it can't be fetched: context deadline exceeded)") {
		t.Errorf("slow:\n%s", out)
	}
	if d := time.Since(start); d > 3*time.Second {
		t.Errorf("slow: waited %v", d)
	}

	// The index takes all the run's time: the file isn't asked for.
	slow := true
	clock := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	site = remoteSite(t, files, cnEntry("a/one.json", pkgFor("1.0", 1, true)))
	site.handle = func(w http.ResponseWriter, r *http.Request, p string) bool {
		if p == "index.json" && slow {
			clock = clock.Add(remoteBudget + time.Second) // as if it took that long
		}
		return false
	}
	site.use(t, func() time.Time { return clock })
	out, _ = checkOut("-vv", pkg)
	if !strings.Contains(out, "a/one.json can't be had (the time for downloads this run is up): none is used") {
		t.Errorf("out of time:\n%s", out)
	}
	if n := site.count("a/one.json"); n != 0 {
		t.Errorf("out of time: the file fetched %d times", n)
	}

	// Next run, with time: the file is fetched; and the run after, out
	// of time again, the kept one is used.
	slow = false
	site.use(t, func() time.Time { return clock })
	if out, _ = checkOut("-vv", pkg); !strings.Contains(out, "fixes cn: 1 applied") {
		t.Errorf("next run:\n%s", out)
	}
	slow = true
	files["a/one.json"] = remoteFix("Hallo, neu.")
	files["index.json"] = indexOf(files, cnEntry("a/one.json", pkgFor("1.0", 1, true)))
	site.use(t, func() time.Time { return clock })
	if out, _ = checkOut("-vv", pkg); !strings.Contains(out, "the time for downloads this run is up): game.apk.fix.cn.fetched.json, downloaded before, is used") ||
		!strings.Contains(out, "fixes cn: 1 applied") {
		t.Errorf("out of time, kept:\n%s", out)
	}
}

// TestRemoteCantKeep: where nothing can be written beside the package,
// the index and file can't be kept, and each says so; nothing is used.
func TestRemoteCantKeep(t *testing.T) {
	files := map[string]string{"a/one.json": remoteFix("Hallo.")}
	check := func(t *testing.T, pkg string) {
		t.Helper()
		site := remoteSite(t, files, cnEntry("a/one.json", pkgFor("1.0", 1, true)))
		site.use(t, nil)
		out, _ := checkOut("-vv", pkg)
		if !strings.Contains(out, "the index can't be kept beside the package (") || !strings.Contains(out, "it is fetched again next run") ||
			!strings.Contains(out, "a/one.json can't be had (keeping it beside the package failed: ") || strings.Contains(out, "fixes cn") {
			t.Errorf("%s", out)
		}
	}
	// Names taken by folders: this works whoever runs the test.
	pkg := remotePkg(t, t.TempDir(), remoteApp, "1.0")
	for _, name := range []string{remoteIndexCache, "game.apk.fix.cn.fetched.json"} {
		if err := os.MkdirAll(filepath.Join(filepath.Dir(pkg), name, "x"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	check(t, pkg)

	// A read-only folder, unless the test runs as root, who may write to it.
	if os.Geteuid() == 0 {
		return
	}
	pkg = remotePkg(t, t.TempDir(), remoteApp, "1.0")
	if err := os.Chmod(filepath.Dir(pkg), 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(filepath.Dir(pkg), 0o755) })
	check(t, pkg)
}

// TestRemoteNewRun: each reload is a run of its own: one whose index
// took all the time for downloads leaves the file for the next reload,
// which fetches it.
func TestRemoteNewRun(t *testing.T) {
	r := newRig(t, nil)
	files := map[string]string{"a/one.json": remoteFix("Hallo.")}
	pkg := remotePkg(t, filepath.Join(r.dir, "stories"), remoteApp, "1.0")
	clock := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	site := remoteSite(t, files, cnEntry("a/one.json", pkgFor("1.0", 1, true)))
	slow := true
	site.handle = func(w http.ResponseWriter, r *http.Request, p string) bool {
		if p == "index.json" && slow {
			clock, slow = clock.Add(remoteBudget+time.Second), false // as if it took that long
		}
		return false
	}
	site.use(t, func() time.Time { return clock })
	fetched := fetchedPath(pkg, "cn")
	if _, err := r.s.reload(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(fetched); err == nil || site.count("a/one.json") != 0 {
		t.Fatal("fetched with no time left")
	}
	if _, err := r.s.reload(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(fetched); err != nil {
		t.Fatalf("the next reload didn't fetch it: %v", err)
	}
}
