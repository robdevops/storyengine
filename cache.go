package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/robdevops/storyengine/story"
)

// Shared changes to snapshots, parsing or validation bump cacheVersion.
// Changes confined to one reader or the Android package layer bump only
// its revision. Zero revisions preserve keys written before this split.
const cacheVersion = 11

type cacheRevisions struct {
	unity, twee, graph, waypoints, ink, android int
}

var readerCacheRevisions = cacheRevisions{unity: 31, twee: 1, ink: 7, android: 1}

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
	h := sha256.New()
	fmt.Fprintf(h, "story-cache-v%d\n", cacheVersion)
	add := func(path string) bool {
		digest := fileDigest(path)
		fmt.Fprintf(h, "%q %s\n", path, digest)
		return digest != ""
	}
	if !add(vs[0].archive) {
		return ""
	}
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
	Problems int
}

// The first line checks both the inputs and the entire payload. Verify it
// before decoding or attaching callbacks. Bad or missing files are misses.
func cachedReads(path, key string, vs []variant) []read {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var header [cacheHeaderSize]byte
	if _, err = io.ReadFull(f, header[:]); err != nil {
		return nil
	}
	h := sha256.New()
	io.WriteString(h, key)
	if _, err = io.Copy(h, f); err != nil || string(header[:]) != fmt.Sprintf("%x\n", h.Sum(nil)) {
		return nil
	}
	if _, err = f.Seek(int64(len(header)), io.SeekStart); err != nil {
		return nil
	}
	dec := json.NewDecoder(f)
	reads := make([]read, len(vs))
	for i, v := range vs {
		var e cacheEntry
		if dec.Decode(&e) != nil || e.Snapshot.Story == nil {
			return nil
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
				return nil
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
			reads[i] = read{st: st, problems: e.Problems}
			continue
		}
		if x.Engine != nil {
			// A chat game whose story is its code (unitychat.go): its
			// engine is built again from the package, in the background.
			if v.readerEngine() != unityEngine || !bytes.Equal(x.Engine, chatConf) || x.Sound || x.Map || x.Macros {
				return nil
			}
			lazy := lazyChat(v)
			st.Engine = lazy
			if x.Picture { // the icons', read with the engine
				st.Picture = lazyChatPicture(lazy)
			}
			reads[i] = read{st: st, problems: e.Problems}
			continue
		}
		if x.Voices != nil && x.Voices.Open {
			if v.app == nil || v.app.open == nil || st.Voices == nil {
				return nil
			}
			// Retain only the file opener, not the whole package and its assets.
			open := v.app.open
			st.Voices.Open = func(name string) ([]byte, error) { return open(name, maxPicture) }
		}
		if x.Sound {
			if st.Sound = packageSound(v.app); st.Sound == nil {
				return nil
			}
		}
		if x.Picture && v.unity != "" {
			data := v.unity
			st.Picture = &story.Picture{Open: func(name string) ([]byte, error) { return unityPicture(data, name) }, Slow: true}
		} else if x.Macros || x.Picture {
			codeRules(v, st)
			if x.Macros != (len(st.Macros) > 0) || x.Picture != (st.Picture != nil) {
				return nil
			}
		}
		if x.Map {
			m := mapFor(v, st)
			if m == nil {
				return nil
			}
			st.Map = m
		}
		reads[i] = read{st: st, problems: e.Problems}
	}
	return reads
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

func saveReads(path, key string, reads []read) error {
	for _, r := range reads {
		if r.err != nil || r.st == nil {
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
	for _, r := range reads {
		if err = enc.Encode(cacheEntry{r.st.Snapshot(), r.problems}); err != nil {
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

func (s *server) packageReads(vs []variant, reading func()) ([]read, bool) {
	key := packageKey(vs, readerCacheRevisions)
	if key == "" {
		reading()
		return readVariants(vs), false
	}
	name := vs[0].archive
	path := filepath.Join(s.cfg.StateDir, "story-cache", sha256Hex([]byte(name))+".cache")
	if reads := cachedReads(path, key, vs); reads != nil {
		for i, r := range reads {
			if l, ok := r.st.Engine.(*lazyEngine); ok {
				// The package no longer gives what was stored: say so,
				// and drop the stored reads, so that the next reading
				// reads it afresh and refuses the story, with why.
				id := vs[i].id
				l.failed = func(err error) {
					s.log.Log("warning", fmt.Sprintf("story %q can't be built from the story cache: %v; it is read afresh at the next reload", id, err))
					os.Remove(path)
				}
			}
		}
		return reads, true
	}
	reading()
	reads := readVariants(vs)
	if err := saveReads(path, key, reads); err != nil {
		s.log.Printf("story cache: %v", err)
	}
	return reads, false
}
