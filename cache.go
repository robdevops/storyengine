package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/robdevops/storyengine/story"
)

// Shared changes to snapshots, parsing or validation bump cacheVersion.
// Changes confined to one reader or the Android package layer bump only
// its revision. Zero revisions preserve keys written before this split.
// What a slim copy left out that its stories read (slimLeftOut) is kept
// with them, a cached result too: a change by which storyengine reads a
// file of a package it didn't before bumps a revision, or cacheVersion,
// so that it is found again.
const cacheVersion = 14

type cacheRevisions struct {
	unity, twee, graph, waypoints, ink, android int
}

var readerCacheRevisions = cacheRevisions{unity: 52, twee: 10, waypoints: 2, ink: 16, android: 8}

func (r cacheRevisions) reader(engine variantEngine) int {
	switch engine {
	case unityEngine:
		return r.unity
	case tweeEngine:
		return r.twee
	case graphEngine:
		return r.graph
	case inkEngine:
		return r.ink
	default:
		return r.waypoints
	}
}

func fileDigest(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return ""
	}
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		return ""
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

// Scan first so normal package selection, downloaded fixes and language
// discovery still run. All languages share one key because they can inherit
// data from another language in the same archive.
func packageKey(vs []variant, revisions cacheRevisions) string {
	if len(vs) == 0 || vs[0].archive == "" {
		return ""
	}
	return packageKeyOf(vs, revisions, fileDigest(vs[0].archive))
}

// packageKeyOf is packageKey given archive, the package file's digest; an
// empty digest, of an unreadable file, gives an empty key.
func packageKeyOf(vs []variant, revisions cacheRevisions, archive string) string {
	if archive == "" {
		return ""
	}
	h := sha256.New()
	fmt.Fprintf(h, "story-cache-v%d\n", cacheVersion)
	add := func(path string) bool {
		digest := fileDigest(path)
		fmt.Fprintf(h, "%q %s\n", path, digest)
		return digest != ""
	}
	fmt.Fprintf(h, "%q %s\n", vs[0].archive, archive)
	for _, v := range vs {
		engine := v.readerEngine()
		if revision := revisions.reader(engine); revision != 0 {
			fmt.Fprintf(h, "reader %s %d\n", engine, revision)
		}
		if v.app != nil && revisions.android != 0 {
			fmt.Fprintf(h, "android %d\n", revisions.android)
		}
		fmt.Fprintf(h, "%q %q %q\n", v.id, v.title, v.file())
		if v.fix != nil && !add(v.fix.path) {
			return ""
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

const cacheHeaderSize = 2*sha256.Size + 1 // hex digest and newline

type cacheEntry struct {
	Snapshot story.Snapshot
	// LeftOut, of the first story only, is each file the package, a slim
	// copy, left out that its stories read (slimLeftOut).
	LeftOut []slimNeed `json:",omitempty"`
	// MapStrings is the app's strings file in the story's language, with
	// its fixes in, for a story with an app's map screen (mapWith).
	MapStrings map[string]string `json:",omitempty"`
}

// The first line checks both the inputs and the entire payload. Verify it
// before decoding or attaching callbacks. Bad or missing files are misses.
func cachedReads(path, key string, vs []variant) []read {
	reads, _ := cachedReadsLeft(path, key, vs)
	return reads
}

// cachedReadsLeft is cachedReads, and what the package, a slim copy,
// left out that its stories read, as saveReads kept it.
func cachedReadsLeft(path, key string, vs []variant) ([]read, []slimNeed) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil
	}
	defer f.Close()
	var header [cacheHeaderSize]byte
	if _, err = io.ReadFull(f, header[:]); err != nil {
		return nil, nil
	}
	h := sha256.New()
	io.WriteString(h, key)
	if _, err = io.Copy(h, f); err != nil || string(header[:]) != fmt.Sprintf("%x\n", h.Sum(nil)) {
		return nil, nil
	}
	if _, err = f.Seek(int64(len(header)), io.SeekStart); err != nil {
		return nil, nil
	}
	dec := json.NewDecoder(f)
	reads := make([]read, len(vs))
	var left []slimNeed
	for i, v := range vs {
		var e cacheEntry
		if dec.Decode(&e) != nil || e.Snapshot.Story == nil {
			return nil, nil
		}
		if i == 0 {
			left = e.LeftOut
		}
		x := e.Snapshot
		st := x.Restore()
		if v.readerEngine() == inkEngine {
			// Before the Android rebinds below, which would read the
			// package's code and miss (mapFor finds no map screen): the
			// engine is built later, from its stored configuration, and
			// its files, the map's included, read through the package's
			// shared files.
			conf, layout, ok := storedInk(x.Engine)
			if !ok || x.Map != (layout != nil) {
				return nil, nil
			}
			st.Engine = lazyInk(v, conf)
			if layout != nil {
				// Its layout as found, with no seam scoring again; the
				// places' names, from the strings table already read.
				var names map[string]string
				if layout.Names != "" {
					names = inkStrings(v)
				}
				st.Map = newInkMap(*layout, sharedReader(v.archive), names)
			}
			if x.Picture {
				st.Picture = inkPicture(v.archive)
			}
			if x.Sound {
				st.Sound = inkSound(v.archive)
			}
			reads[i] = read{st: st}
			continue
		}
		if bytes.Equal(x.Engine, nodesConf) {
			// A chat story of node graphs (unitynodes.go): built again
			// from the package too.
			if v.readerEngine() != unityEngine || !x.Picture || x.Macros {
				return nil, nil
			}
			st.Engine = lazyNodes(v)
			if x.Map {
				st.Map = &unityMap{v.unity, st.Engine}
			}
			st.Picture, st.Videos, st.Sound = nodesPicture(v), nodesVideos(v), nodesSound(v)
			reads[i] = read{st: st}
			continue
		}
		if x.Engine != nil {
			// A chat game whose story is its code (unitychat.go): its
			// engine is built again from the package, in the background.
			if v.readerEngine() != unityEngine || !bytes.Equal(x.Engine, chatConf) || x.Sound || x.Map || x.Macros {
				return nil, nil
			}
			lazy := lazyChat(v)
			st.Engine = lazy
			if x.Picture { // the icons', read with the engine
				st.Picture = lazyChatPicture(lazy)
			}
			reads[i] = read{st: st}
			continue
		}
		if x.Voices != nil && x.Voices.Open {
			if v.app == nil || v.app.open == nil || st.Voices == nil {
				return nil, nil
			}
			// Retain only the file opener, not the whole package and its assets.
			open := v.app.open
			st.Voices.Open = func(name string) ([]byte, error) { return open(name, maxPicture) }
		}
		if x.Sound {
			if st.Sound = packageSound(v.app); st.Sound == nil {
				return nil, nil
			}
		}
		if x.Macros || x.Picture {
			codeRules(v, st)
			if x.Macros != (len(st.Macros) > 0) || x.Picture != (st.Picture != nil) {
				return nil, nil
			}
		}
		if x.Map {
			m := mapWith(v, st, e.MapStrings)
			if m == nil {
				return nil, nil
			}
			st.Map = m
		}
		reads[i] = read{st: st}
	}
	return reads, left
}

// packageSound reads the sound clips of a story in app's package: clip
// NAME is the app's file NAME, by its path in the app, as for pictures,
// up to maxPicture bytes. It is nil for an app without an opener.
func packageSound(app *pkgApp) *story.Sound {
	if app == nil || app.open == nil {
		return nil
	}
	// Retain only the file opener, not the whole package and its assets.
	open := app.open
	return &story.Sound{Open: func(name string) ([]byte, error) { return open(name, maxPicture) }}
}

// saveReads keeps reads, the stories of a package, read with key, at
// path, with left, what the package, a slim copy, left out that they
// read.
func saveReads(path, key string, reads []read, left ...slimNeed) error {
	for _, r := range reads {
		if r.err != nil || r.st == nil || r.st.Chat != nil { // a chat story's engine isn't kept
			return nil
		}
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".building-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	h := sha256.New()
	io.WriteString(h, key)
	if _, err = f.Seek(cacheHeaderSize, io.SeekStart); err != nil {
		return err
	}
	enc := json.NewEncoder(io.MultiWriter(f, h))
	enc.SetEscapeHTML(false)
	for i, r := range reads {
		e := cacheEntry{Snapshot: r.st.Snapshot()}
		if i == 0 {
			e.LeftOut = left
		}
		if m, ok := r.st.Map.(*storyMap); ok && m != nil {
			e.MapStrings = m.strings
		}
		if err = enc.Encode(e); err != nil {
			return err
		}
	}
	if _, err = f.WriteAt([]byte(fmt.Sprintf("%x\n", h.Sum(nil))), 0); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// textStamp is what the text of a package's story comes from: the
// package, by its digest, "" if that isn't known, and the digests of the
// fix files in it, "" for none. A translation of an author's own story
// file has that file as its package.
type textStamp struct{ archive, fixes string }

// refixed reports whether a story stamped now is the one stamped t with
// other fixes in it: the same package's, so that all that differs is
// its text.
func (t textStamp) refixed(now textStamp) bool {
	return t.archive != "" && t.archive == now.archive && t.fixes != now.fixes
}

// textStamps is the stamp of each of vs, a package's stories, archive the
// package's digest. The fixes in a translation made from another of its
// languages than English are its own and that language's.
func textStamps(vs []variant, archive string) []textStamp {
	digests := map[string]string{} // by path
	digest := func(f *fixSet) string {
		d, ok := digests[f.path]
		if !ok {
			d = fileDigest(f.path)
			digests[f.path] = d
		}
		return d
	}
	out := make([]textStamp, len(vs))
	for i, v := range vs {
		out[i].archive = archive
		if v.fix == nil {
			continue
		}
		out[i].fixes = digest(v.fix)
		if v.own() {
			out[i].archive = fileDigest(v.file())
			continue
		}
		if v.fix.base == "" {
			continue
		}
		if b := slices.IndexFunc(vs, func(b variant) bool { return b.fix != nil && sameLang(b.id, v.fix.base) }); b >= 0 {
			out[i].fixes += " " + digest(vs[b].fix)
		}
	}
	return out
}

// packageReads is the stories of vs, a package's, read, each with its
// stamp, and whether they were in the story cache.
func (s *server) packageReads(vs []variant, reading func()) ([]read, bool) {
	archive := ""
	if len(vs) > 0 && vs[0].archive != "" {
		archive = fileDigest(vs[0].archive)
	}
	reads, hit := s.packageReadsOf(vs, archive, reading)
	for i, stamp := range textStamps(vs, archive) {
		reads[i].text = stamp
	}
	return reads, hit
}

func (s *server) packageReadsOf(vs []variant, archive string, reading func()) ([]read, bool) {
	key := packageKeyOf(vs, readerCacheRevisions, archive)
	if key == "" {
		reading()
		reads, left := readVariantsLeft(vs)
		s.slimLeftOutLog(vs, left)
		return reads, false
	}
	name := vs[0].archive
	path := filepath.Join(s.cfg.StateDir, "story-cache", sha256Hex([]byte(name))+".cache")
	if reads, left := cachedReadsLeft(path, key, vs); reads != nil {
		s.slimLeftOutLog(vs, left)
		for i, r := range reads {
			if l, ok := r.st.Engine.(*lazyEngine); ok {
				s.lazyFailed(l, vs[i].id, path)
			}
		}
		return reads, true
	}
	reading()
	reads, left := readVariantsLeft(vs)
	s.slimLeftOutLog(vs, left)
	if err := saveReads(path, key, reads, left...); err != nil {
		s.log.Printf("story cache: %v", err)
	}
	for i, r := range reads {
		// A compiled-ink story's built engine is kept for carrying the
		// saved plays, as a package update can call for; after that it
		// is dropped unless a play is on, and rebuilt at the first play,
		// as on a hit, from the configuration just learned (unbuildLocked).
		if r.st == nil || vs[i].readerEngine() != inkEngine {
			continue
		}
		if _, ok := r.st.Engine.(*lazyEngine); ok {
			continue
		}
		if conf, _, ok := storedInk(r.st.EngineConf); ok {
			l := lazyInk(vs[i], conf)
			s.lazyFailed(l, vs[i].id, path)
			s.unplayed = append(s.unplayed, unbuilt{r.st, l})
		}
	}
	return reads, false
}

// unbuilt is a story read afresh, its Engine built, and the lazy Engine
// to take its place, built again only when it is played.
type unbuilt struct {
	st   *story.Story
	lazy *lazyEngine
}

// unbuildLocked gives each story read afresh by loadStories (unplayed)
// its lazy Engine in place of the one built as it was read, unless a
// chat's play is on it: one in play keeps it, as it would be built again
// at once. It comes once the saved plays are carried onto the stories
// read (carryLocked), so that a play whose state no longer fits a story
// updated is carried at start, and saves are moved by an Engine with
// all its ids (moveSavesLocked). s.mu is held, or s is not yet shared.
func (s *server) unbuildLocked() {
	played := map[*story.Story]bool{}
	for _, c := range s.chats {
		if c != nil && c.Play != nil && s.stories[c.Play.Story] != nil {
			played[s.stories[c.Play.Story]] = true
		}
	}
	for _, u := range s.unplayed {
		if !played[u.st] {
			u.st.Engine = u.lazy
		}
	}
	s.unplayed = nil
}

// lazyFailed has l, the lazy engine of story id, stored in the story
// cache file path, say so if its build fails: the package no longer
// gives what was stored, so the stored reads are dropped, and the next
// reading reads it afresh and refuses the story, with why.
func (s *server) lazyFailed(l *lazyEngine, id, path string) {
	l.failed = func(err error) {
		s.log.Log("warning", fmt.Sprintf("story %q can't be built from the story cache: %v; it is read afresh after a reload", id, err))
		os.Remove(path)
	}
}

// readVariantsLeft is readVariants, and, if vs are a slim copy's
// stories, each file the copy left out that they read (slimCopyCheck).
func readVariantsLeft(vs []variant) ([]read, []slimNeed) {
	var reads []read
	left := slimCopyCheck(vs, func() []*story.Story {
		reads = readVariants(vs)
		sts := make([]*story.Story, len(reads))
		for i, r := range reads {
			sts[i] = r.st
		}
		return sts
	})
	return reads, left
}

// slimLeftOutLog logs, as a warning, the note on the package of vs, a
// slim copy, if it left out left, files its stories read.
func (s *server) slimLeftOutLog(vs []variant, left []slimNeed) {
	if len(left) == 0 {
		return
	}
	n := slimLeftOutNote(vs[0].archive, left)
	s.log.Log("warning", strings.ReplaceAll(n, s.cfg.StoryDir+string(filepath.Separator), ""))
}
