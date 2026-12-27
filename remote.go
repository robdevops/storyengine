package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

// Fix files can be downloaded. STORY_TRANSLATIONS is an address to fetch
// translation and corrections files from, an https URL; empty, nothing
// is fetched. At ADDRESS/index.json is an index of the files there: for
// each, its path under the address, its kind, its language, the SHA-256
// of its bytes, and the packages it is meant for, by platform, app id
// and version. For each package read, the engine looks its app id up
// there, and for each of its languages with no fix file beside it picks
// a corrections file: the one listed for its version, else the one
// listed as made against another version, else the one most of whose
// fixes apply to its version. That file is downloaded, checked against
// its hash and kept beside the package as PACKAGE.fix.XX.fetched.json,
// then used as a fix file is (fix.go). A fix file put there by hand
// always wins. A language the package lacks takes a translation, picked
// the same way; and so does one it has, in place of its own, if the
// index lists a translation for that very version and build. The index is
// fetched once each time the engine starts, reloads or check runs, and
// kept beside the package too, in .storyengine-fixes-index.json, as a
// copy to use offline. Downloads happen while the packages are read, as
// the engine starts, reloads or check runs, and a reload gives a story already read the
// text that changed: a request waits at most remoteTimeout, and all
// of them at most remoteBudget a run, each reload being one (newRun).
// After that, or when the address can't be reached, what was kept from
// before is used, else nothing. Nothing fetched is run: a downloaded
// file is only ever read as a fix file. A running engine also fetches
// the index once a day, and reloads if it has changed (dailyFixes).
//
// An author's own story file (fixown.go) takes translations from there
// too, those the index lists for its name, on the platform "story".

// The limits and names of downloads.
const (
	remoteIndexFile  = "index.json"                    // the index, at the address
	remoteIndexCache = ".storyengine-fixes-index.json" // and kept, beside a package
	fetchedExt       = ".fetched.json"                 // a downloaded fix file's name ends in it: PACKAGE.fix.XX.fetched.json
	maxRemoteIndex   = 1 << 20                         // the most an index may hold
	remoteTimeout    = 10 * time.Second                // the most one request may take
	remoteBudget     = 30 * time.Second                // and all of a run's
	remoteFormat     = 1                               // the index's format, its "format"
	maxRemotePath    = 200                             // the longest path in an index
	maxRedirects     = 3
)

// The kinds of file an index lists.
const (
	kindCorrections = "corrections" // fixes to a language a game has
	kindTranslation = "translation" // a whole story in a language, one it lacks or has
)

// remote is the address to fetch fix files from, nil if the setting is
// empty, as it is unless run or check sets it.
var remote *remoteFixes

// remoteFixes fetches fix files from an address, each request once a run.
type remoteFixes struct {
	base   string // the address, with no "/" at its end
	client *http.Client
	logf   func(format string, args ...any) // nil to log nothing
	now    func() time.Time

	mu       sync.Mutex
	deadline time.Time    // when the run's time for requests is up, from its first
	tried    bool         // whether the index has been fetched this run
	index    *remoteIndex // as fetched this run, nil if it couldn't be
	indexRaw []byte
	indexAt  time.Time
	indexErr string            // why it couldn't be
	failed   map[string]string // a file's address, with its hash, that couldn't be fetched this run: why
	logged   map[string]bool   // the lines logged this run
	seen     string            // the SHA-256 of the last index fetched for a package, "" if none was
}

// newRemote is the downloader for the setting's address, raw; nil for
// an empty one. An address that isn't https is refused.
func newRemote(raw string, logf func(string, ...any)) (*remoteFixes, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Opaque != "" {
		return nil, fmt.Errorf("STORY_TRANSLATIONS is %q: use an https address with no query, like https://example.org/fixes; nothing is downloaded", raw)
	}
	client := &http.Client{Timeout: remoteTimeout, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" {
			return errors.New("redirected to an address that isn't https")
		}
		if len(via) > maxRedirects {
			return errors.New("redirected too many times")
		}
		return nil
	}}
	return &remoteFixes{base: strings.TrimRight(raw, "/"), client: client, logf: logf, now: time.Now,
		failed: map[string]string{}, logged: map[string]bool{}}, nil
}

// newRun starts a new run of reading the packages, as a reload or scan
// does in the same process: the time for requests, the index and the
// files that couldn't be fetched start afresh, so a later run fetches
// what an earlier one couldn't, and the index again.
func (r *remoteFixes) newRun() {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.newRunLocked()
}

// newRunLocked is newRun with r.mu held.
func (r *remoteFixes) newRunLocked() {
	r.deadline, r.tried = time.Time{}, false
	r.index, r.indexRaw, r.indexAt, r.indexErr = nil, nil, time.Time{}, ""
	r.failed, r.logged = map[string]string{}, map[string]bool{}
}

// changed fetches the index, in a run of its own, and reports whether a
// reload is worth it: the index isn't the one last used, or the last run
// couldn't fetch the index or a file it lists.
func (r *remoteFixes) changed() (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	missed := len(r.failed) > 0 || r.indexErr != ""
	r.newRunLocked()
	b, err := r.get(r.base+"/"+remoteIndexFile, maxRemoteIndex)
	if err == nil {
		_, _, err = parseIndex(b)
	}
	if err != nil {
		if missed { // still to be fetched, at the next check
			r.seen = ""
		}
		return false, err
	}
	return missed || sha256Hex(b) != r.seen, nil
}

// trouble is what couldn't be had from the address this run, in a few
// words; "" if nothing was missed.
func (r *remoteFixes) trouble() string {
	if r == nil {
		return ""
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	switch {
	case r.indexErr != "":
		return fmt.Sprintf("the translations' index can't be had (%s)", r.indexErr)
	case len(r.failed) > 0:
		return plural(len(r.failed), "translation file", "translation files") + " can't be had; the log says why"
	}
	return ""
}

// remoteIndex is an index of the files at an address.
type remoteIndex struct {
	Format int          `json:"format"`
	Files  []remoteFile `json:"files"`
}

// remoteFile is a file an index lists.
type remoteFile struct {
	Path     string          `json:"path"`
	Game     string          `json:"game"`
	Kind     string          `json:"kind"`
	Lang     string          `json:"lang"`
	SHA256   string          `json:"sha256"`
	Fixes    int             `json:"fixes"`
	Packages []remotePackage `json:"packages"`
}

// remotePackage is a package a file is meant for, and how many of its
// fixes apply to it; made_against if the file was made against it.
type remotePackage struct {
	Platform    string `json:"platform"`
	ID          string `json:"id"`
	Version     string `json:"version"`
	Build       string `json:"build"`
	Applied     int    `json:"applied"`
	MadeAgainst bool   `json:"made_against"`
}

// remoteKeys is every key an index may have, in any of its objects, as
// the fields above name them.
var remoteKeys = map[string]bool{
	"format": true, "files": true,
	"path": true, "game": true, "kind": true, "lang": true, "sha256": true, "fixes": true, "packages": true,
	"platform": true, "id": true, "version": true, "build": true, "applied": true, "made_against": true,
}

// exactKeys reports an error unless every key of every object in JSON b
// is one of known, exactly as it is written there, and is once only in
// its object. encoding/json would take a key in another letter case as
// a field's, and the last of two keys the same, which an index is not
// to have.
func exactKeys(b []byte, known map[string]bool) error {
	dec := json.NewDecoder(bytes.NewReader(b))
	var value func() error
	value = func() error {
		tok, err := dec.Token()
		if err != nil {
			return err
		}
		switch tok {
		case json.Delim(chObject):
			seen := map[string]bool{}
			for dec.More() {
				k, err := dec.Token()
				if err != nil {
					return err
				}
				key, _ := k.(string)
				if !known[key] {
					return fmt.Errorf("the key %q isn't known", key)
				}
				if seen[key] {
					return fmt.Errorf("the key %q is there twice", key)
				}
				seen[key] = true
				if err := value(); err != nil {
					return err
				}
			}
			_, err = dec.Token()
		case json.Delim(chArray):
			for dec.More() {
				if err := value(); err != nil {
					return err
				}
			}
			_, err = dec.Token()
		}
		return err
	}
	return value()
}

// parseIndex reads index b strictly: one JSON object with the fields
// above only, each key exactly as they name it and once only, of the
// format known. A file listed with a path, kind, language or hash that
// isn't valid is left out, with a line saying so.
func parseIndex(b []byte) (*remoteIndex, []string, error) {
	if err := exactKeys(b, remoteKeys); err != nil {
		return nil, nil, fmt.Errorf("it isn't an index: %v", err)
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var idx remoteIndex
	if err := dec.Decode(&idx); err != nil {
		return nil, nil, fmt.Errorf("it isn't an index: %v", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, nil, errors.New("it isn't an index: more after its object")
	}
	if idx.Format != remoteFormat {
		return nil, nil, fmt.Errorf("its format is %d, not %d", idx.Format, remoteFormat)
	}
	var notes []string
	idx.Files = slices.DeleteFunc(idx.Files, func(f remoteFile) bool {
		why := ""
		switch {
		case !safeRemotePath(f.Path):
			why = "its path isn't a plain relative path to a .json file"
		case f.Kind != kindCorrections && f.Kind != kindTranslation:
			why = fmt.Sprintf("its kind %q isn't known", f.Kind)
		case !safeLang(f.Lang):
			why = fmt.Sprintf("its language %q isn't known", f.Lang)
		case !isSHA256(f.SHA256):
			why = "its sha256 isn't 64 hex digits"
		}
		if why != "" {
			notes = append(notes, fmt.Sprintf("an index entry is left out, as %s", why))
		}
		return why != ""
	})
	return &idx, notes, nil
}

// safeRemotePath reports whether p, a path in an index, is a plain
// relative one under the address: segments of letters, digits,
// hyphens, underscores and dots, none empty or starting with a dot, so
// no parent, ending in .json.
func safeRemotePath(p string) bool {
	if p == "" || len(p) > maxRemotePath || !strings.HasSuffix(p, ".json") {
		return false
	}
	for seg := range strings.SplitSeq(p, "/") {
		if seg == "" || seg[0] == chDot {
			return false
		}
		if strings.ContainsFunc(seg, func(r rune) bool { return !plainRune(r) && r != chDot }) {
			return false
		}
	}
	return true
}

// safeLang reports whether code is a language code the engine knows,
// of letters, digits, hyphens and underscores only, as it is put in a
// file's name.
func safeLang(code string) bool {
	if code == "" || len(code) > 16 || findLangCode(code) == "" {
		return false
	}
	return !strings.ContainsFunc(code, func(r rune) bool { return !plainRune(r) })
}

// chHyphen is the hyphen, by name.
const chHyphen = 0x2d

// plainRune reports whether r is an ASCII letter or digit, a hyphen or
// an underscore.
func plainRune(r rune) bool {
	return r < utf8.RuneSelf && (unicode.IsLetter(r) || unicode.IsDigit(r)) || r == chHyphen || r == chUnder
}

// isSHA256 reports whether s is a SHA-256 in hex.
func isSHA256(s string) bool {
	b, err := hex.DecodeString(s)
	return err == nil && len(b) == sha256.Size
}

// sha256Hex is the SHA-256 of b, in lower-case hex.
func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// get fetches the file at address u, at most limit bytes, within the
// run's time for requests.
func (r *remoteFixes) get(u string, limit int64) ([]byte, error) {
	now := r.now()
	if r.deadline.IsZero() {
		r.deadline = now.Add(remoteBudget)
	}
	left := r.deadline.Sub(now)
	if left <= 0 {
		return nil, errors.New("the time for downloads this run is up")
	}
	ctx, cancel := context.WithTimeout(context.Background(), min(left, remoteTimeout))
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	resp, err := r.client.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) { // its own message, without the address again
			err = ue.Err
		}
		return nil, fmt.Errorf("it can't be fetched: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the address answers %s", resp.Status)
	}
	if resp.ContentLength > limit {
		return nil, fmt.Errorf("it is over %d KiB", limit>>10)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("it can't be fetched: %v", err)
	}
	if int64(len(b)) > limit {
		return nil, fmt.Errorf("it is over %d KiB", limit>>10)
	}
	return b, nil
}

// keptIndex is an index as it is kept beside a package: the address it
// was fetched from, when, and the index.
type keptIndex struct {
	Address string          `json:"address"`
	Fetched time.Time       `json:"fetched"`
	Index   json.RawMessage `json:"index"`
}

// indexFor is the index, for a package in dir: as fetched this run, once
// for all its packages; else, offline, the copy kept in dir, however
// old; nil if there is none, with lines on where it came from.
func (r *remoteFixes) indexFor(dir string) (*remoteIndex, []string) {
	cache := filepath.Join(dir, remoteIndexCache)
	var kept *keptIndex
	var keptIdx *remoteIndex
	if b, err := os.ReadFile(cache); err == nil && len(b) <= 2*maxRemoteIndex {
		var k keptIndex
		if json.Unmarshal(b, &k) == nil && k.Address == r.base {
			if idx, _, err := parseIndex(k.Index); err == nil {
				kept, keptIdx = &k, idx
			}
		}
	}
	keep := func() []string { // this run's index, kept in dir
		if kept != nil && !kept.Fetched.Before(r.indexAt) {
			return nil
		}
		b, _ := json.Marshal(keptIndex{Address: r.base, Fetched: r.indexAt.UTC(), Index: r.indexRaw})
		if err := writeAtomic(cache, b); err != nil {
			return []string{fmt.Sprintf("the index can't be kept beside the package (%v): it is fetched again next run", err)}
		}
		return nil
	}
	if r.index != nil {
		return r.index, keep()
	}
	var notes []string
	if !r.tried {
		r.tried = true
		b, err := r.get(r.base+"/"+remoteIndexFile, maxRemoteIndex)
		var idx *remoteIndex
		var more []string
		if err == nil {
			idx, more, err = parseIndex(b)
		}
		if err != nil {
			r.indexErr = err.Error()
		} else {
			r.index, r.indexRaw, r.indexAt = idx, b, r.now()
			r.seen = sha256Hex(b)
			notes = append(notes, "the index was fetched")
			notes = append(notes, more...)
			return idx, append(notes, keep()...)
		}
	}
	if kept != nil {
		return keptIdx, []string{fmt.Sprintf("no index can be fetched (%s): the one fetched %s is used", r.indexErr, kept.Fetched.Format(time.DateOnly))}
	}
	return nil, []string{fmt.Sprintf("no index can be fetched (%s)", r.indexErr)}
}

// writeAtomic writes b to path, by a hidden file beside it renamed to it.
func writeAtomic(path string, b []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".fetching-*")
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		os.Remove(f.Name())
	}
	return err
}

// fetchedPath is where the downloaded fix file in language code is kept
// for the package at pkg.
func fetchedPath(pkg, code string) string {
	return pkg + fixInfix + strings.ToLower(code) + fetchedExt
}

// fetchedFilesOf is the downloaded fix files kept beside the package at
// pkg, by language code, in lower case.
func fetchedFilesOf(pkg string) map[string]string {
	dir, base := filepath.Dir(pkg), strings.ToLower(filepath.Base(pkg))
	entries, _ := os.ReadDir(dir)
	out := map[string]string{}
	for _, e := range entries {
		rest, ok := strings.CutPrefix(strings.ToLower(e.Name()), base+fixInfix)
		code, kept := strings.CutSuffix(rest, fetchedExt)
		if ok && kept && safeLang(code) && e.Type().IsRegular() {
			out[code] = filepath.Join(dir, e.Name())
		}
	}
	return out
}

// pick is the file of kind, of the index's, for the language of story id
// in the app meta: the one listed for its version, the build
// too if it can be, else the one made against another version, else the
// one most of whose fixes apply to another; false if none lists the app.
func (idx *remoteIndex) pick(kind, id string, meta appMeta) (remoteFile, remotePackage, bool) {
	var best remoteFile
	var bestP remotePackage
	rank := func(p remotePackage) [4]int {
		exact, build, made := 0, 0, 0
		if meta.version != "" && p.Version == meta.version {
			exact = 1
			if meta.build != "" && p.Build == meta.build {
				build = 1
			}
		}
		if p.MadeAgainst {
			made = 1
		}
		return [4]int{exact, build, made, p.Applied}
	}
	found := false
	for _, f := range idx.Files {
		if f.Kind != kind || !sameLang(id, f.Lang) {
			continue
		}
		for _, p := range f.Packages {
			if p.Platform != meta.on() || p.ID != meta.id {
				continue
			}
			if a, b := rank(p), rank(bestP); !found || slices.Compare(a[:], b[:]) > 0 {
				best, bestP, found = f, p, true
			}
		}
	}
	return best, bestP, found
}

// translates reports whether idx lists a translation into story id's
// language for the very package meta is of: its app, version and build.
func (idx *remoteIndex) translates(id string, meta appMeta) bool {
	_, p, ok := idx.pick(kindTranslation, id, meta)
	return ok && meta.version != "" && p.Version == meta.version && (p.Build == "" || meta.build == "" || p.Build == meta.build)
}

// download puts file f of the index at path, unless it is there: had
// says it was. A file that couldn't be had isn't tried again this run.
func (r *remoteFixes) download(f remoteFile, path string) (had bool, err error) {
	want := strings.ToLower(f.SHA256)
	if b, err := os.ReadFile(path); err == nil && sha256Hex(b) == want {
		return true, nil
	}
	u := r.base + "/" + f.Path
	key := u + "#" + f.SHA256
	if why := r.failed[key]; why != "" {
		return false, errors.New(why)
	}
	b, err := r.get(u, maxFixFile)
	if err == nil && sha256Hex(b) != want {
		err = errors.New("its SHA-256 isn't the index's")
	}
	if err == nil {
		if err = writeAtomic(path, b); err != nil {
			err = fmt.Errorf("keeping it beside the package failed: %v", err)
		}
	}
	if err != nil {
		r.failed[key] = err.Error()
	}
	return false, err
}

// platformStory is the platform an index lists an author's own story
// under, its id the story file's whole name.
const platformStory = "story"

// ownFixesFor is the downloaded translations of the author's story file
// at path, by language code, but for those languages has reports the
// story to have already, fetching what it must; and lines on what it
// did, for check -vv, which it logs too.
func (r *remoteFixes) ownFixesFor(path string, has func(code string) bool) (map[string]string, []string) {
	if r == nil {
		return nil, nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	name := filepath.Base(path)
	var lines []string
	note := func(format string, args ...any) {
		line := "downloads: " + fmt.Sprintf(format, args...)
		lines = append(lines, line)
		if key := path + "\x00" + line; r.logf != nil && !r.logged[key] {
			r.logged[key] = true
			r.logf("%s: %s", name, line)
		}
	}
	idx, from := r.indexFor(filepath.Dir(path))
	for _, l := range from {
		note("%s", l)
	}
	kept := fetchedFilesOf(path)
	out := map[string]string{}
	if idx == nil {
		for _, code := range slices.Sorted(maps.Keys(kept)) {
			if !has(code) {
				out[code] = kept[code]
				note("%s: %s, downloaded before, is used", code, filepath.Base(kept[code]))
			}
		}
		return out, lines
	}
	for _, f := range idx.Files {
		code := strings.ToLower(f.Lang)
		if f.Kind != kindTranslation || out[code] != "" || has(code) ||
			!slices.ContainsFunc(f.Packages, func(p remotePackage) bool { return p.Platform == platformStory && p.ID == name }) {
			continue
		}
		to := fetchedPath(path, code)
		switch had, err := r.download(f, to); {
		case had:
			note("%s: %s, downloaded before as %s, is used", code, f.Path, filepath.Base(to))
		case err == nil:
			note("%s: %s was downloaded as %s", code, f.Path, filepath.Base(to))
		case kept[code] != "":
			to = kept[code]
			note("%s: %s can't be had (%v): %s, downloaded before, is used", code, f.Path, err, filepath.Base(to))
		default:
			note("%s: %s can't be had (%v): none is used", code, f.Path, err)
			continue
		}
		out[code] = to
	}
	return out, lines
}

// fixesFor is, for the package at pkg, the app meta, with stories vs,
// the downloaded fix file of each of its stories' languages that has no
// fix file of the owner's, hand, beside it, and of each language its app
// has a translation into and the package lacks, by language code,
// fetching what it must; it adds lines on what it did to each
// story's fetched, for check -v, and logs them.
func (r *remoteFixes) fixesFor(pkg string, meta appMeta, vs []variant, hand map[string]string) map[string]string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var want []int // the stories whose fixes are looked for
	for i, v := range vs {
		if _, lang := langOf(v.id); lang && v.fixable() {
			want = append(want, i)
		}
	}
	if len(want) == 0 {
		return nil
	}
	first := want[0] // the story package-wide lines go to: the English one, else the first
	if j := slices.IndexFunc(want, func(i int) bool { code, _ := langOf(vs[i].id); return code == "en" }); j >= 0 {
		first = want[j]
	}
	note := func(i int, format string, args ...any) {
		line := "downloads: " + fmt.Sprintf(format, args...)
		vs[i].fetched = append(vs[i].fetched, line)
		if key := pkg + "\x00" + line; r.logf != nil && !r.logged[key] {
			r.logged[key] = true
			r.logf("%s: %s", filepath.Base(pkg), line)
		}
	}
	hand0 := slices.Sorted(maps.Keys(hand))
	want = slices.DeleteFunc(want, func(i int) bool {
		id := vs[i].id
		if c := slices.IndexFunc(hand0, func(c string) bool { return sameLang(id, c) }); c >= 0 {
			note(i, "none for %s, as %s, beside the package, is used", ownCode(id), filepath.Base(hand[hand0[c]]))
			return true
		}
		return false
	})
	out := map[string]string{}
	var idx *remoteIndex
	if meta.id == "" {
		note(first, "the package gives no app id that is certain, so none are looked for")
	} else {
		var lines []string
		idx, lines = r.indexFor(filepath.Dir(pkg))
		for _, l := range lines {
			note(first, "%s", l)
		}
	}
	kept := fetchedFilesOf(pkg)
	// fetch gets the file of kind for the language of story id, its lines
	// going to story i.
	fetch := func(i int, kind, id string) {
		keptCode := "" // a file kept from before, in this language
		for _, c := range slices.Sorted(maps.Keys(kept)) {
			if sameLang(id, c) {
				keptCode = c
				break
			}
		}
		if idx == nil {
			if keptCode != "" {
				out[keptCode] = kept[keptCode]
				note(i, "%s: %s, downloaded before, is used", ownCode(id), filepath.Base(kept[keptCode]))
			}
			return
		}
		f, p, ok := idx.pick(kind, id, meta)
		if !ok && sameLang(id, "en") { // most games' English has none
			return
		}
		if !ok {
			note(i, "%s: the index has no %s for app %s", ownCode(id), kind, meta.id)
			return
		}
		path := fetchedPath(pkg, f.Lang)
		why := ""
		switch {
		case meta.version != "" && p.Version == meta.version:
			why = "listed for version " + meta.version
		case p.MadeAgainst:
			why = fmt.Sprintf("made against version %s; this is %s", p.Version, cmp.Or(meta.version, "of no version"))
		default:
			why = fmt.Sprintf("listed for version %s; this is %s", p.Version, cmp.Or(meta.version, "of no version"))
		}
		had, err := r.download(f, path)
		if had {
			out[strings.ToLower(f.Lang)] = path
			note(i, "%s: %s (%s), downloaded before as %s, is used", ownCode(id), f.Path, why, filepath.Base(path))
			return
		}
		if err == nil {
			out[strings.ToLower(f.Lang)] = path
			note(i, "%s: %s (%s) was downloaded as %s", ownCode(id), f.Path, why, filepath.Base(path))
			return
		}
		if keptCode != "" {
			out[keptCode] = kept[keptCode]
			note(i, "%s: %s can't be had (%v): %s, downloaded before, is used", ownCode(id), f.Path, err, filepath.Base(kept[keptCode]))
		} else {
			note(i, "%s: %s can't be had (%v): none is used", ownCode(id), f.Path, err)
		}
	}
	for _, i := range want {
		kind := kindCorrections
		if idx != nil && !sameLang(vs[i].id, "en") && idx.translates(vs[i].id, meta) && englishOf(vs) >= 0 {
			kind = kindTranslation
		}
		fetch(i, kind, vs[i].id)
	}
	if englishOf(vs) < 0 { // nothing to translate from
		return out
	}
	// The languages the package lacks: those the index has a translation
	// into, or, with no index, those of the files kept.
	var lacks []string
	lack := func(code string) {
		in := func(id string) bool { return sameLang(id, code) }
		_, ok := findLang(code)
		if !ok {
			note(first, "none for %s, as storyengine doesn't know that language code", code)
			return
		}
		if slices.ContainsFunc(vs, func(v variant) bool { return in(v.id) }) || slices.ContainsFunc(lacks, in) {
			return
		}
		if c := slices.IndexFunc(hand0, func(c string) bool { return in("_" + c) }); c >= 0 {
			note(first, "none for %s, as %s, beside the package, is used", code, filepath.Base(hand[hand0[c]]))
			return
		}
		lacks = append(lacks, "_"+code)
	}
	if idx == nil {
		for _, c := range slices.Sorted(maps.Keys(kept)) {
			lack(c)
		}
	} else {
		for _, f := range idx.Files {
			if f.Kind == kindTranslation && slices.ContainsFunc(f.Packages, func(p remotePackage) bool { return p.Platform == meta.on() && p.ID == meta.id }) {
				lack(strings.ToLower(f.Lang))
			}
		}
	}
	for _, id := range lacks {
		fetch(first, kindTranslation, id)
	}
	return out
}
