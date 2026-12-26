package main

import (
	"archive/zip"
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/i2"
	"github.com/robdevops/storyengine/internal/il2cpp"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/layout"
	"github.com/robdevops/storyengine/story"
)

// A Unity build made with IL2CPP whose story is SceneCanvas graphs is one
// story for each language of its I2 sources that storyengine has: NAME_en,
// NAME_de and so on, English first, then in the sources' order. Its
// languages must be known when it is scanned, before the story cache is
// looked up, as that cache's key holds the stories' ids. So they are read
// once, the build's graphs and terms kept in memory for the stories' reads
// that follow (canvasGames), and the codes noted on disk for the next
// start (the unity-langs memo). Every other Unity build is one story, in
// English, as before.

// unityVariants are the variants of the story name of the Unity build
// whose data folder is data, as unityVariant takes it: unityVariant's
// alone, unless the build is made with IL2CPP and its languages can be
// read; then one for each of them, English first. A build whose
// languages can't be read is unityVariant's, and its read says why.
func unityVariants(data, name string) []variant {
	one := unityVariant(data, name)
	if !unityIsIL2CPP(data) {
		return []variant{one}
	}
	codes, err := unityLangs(data)
	if err != nil || len(codes) == 0 {
		return []variant{one}
	}
	vs := make([]variant, len(codes))
	for i, code := range codes {
		v := one
		v.id, v.unityLang = strings.ToLower(name)+"_"+code, code
		vs[i] = v
	}
	return vs
}

// unityIsIL2CPP reports, from its files' names alone, whether the Unity
// build whose data folder is data can be an IL2CPP build: it has IL2CPP
// metadata and no assembly in Managed/. A data folder in an APK in a zip,
// APK!DIR as a zip of split APKs has it in base.apk, is not listed, as
// listing needs that APK read: so it counts if the zip holds the APK,
// and unityLangs, reading it, tells; a build there not made with IL2CPP
// is one story, as any other.
func unityIsIL2CPP(data string) bool {
	if zipPath, dir, ok := strings.Cut(data, "!"); ok {
		zr, err := zip.OpenReader(zipPath)
		if err != nil {
			return false
		}
		defer zr.Close()
		if apk, _, nested := strings.Cut(dir, "!"); nested {
			return zipEntry(&zr.Reader, apk) != nil
		}
		names := map[string]bool{}
		for _, f := range zr.File {
			if isUnityCode(dir, f.Name) {
				return false
			}
			names[strings.ToLower(f.Name)] = true
		}
		meta, _, _ := il2cppFiles(dir, func(name string) bool { return names[strings.ToLower(name)] })
		return meta != ""
	}
	entries, _ := os.ReadDir(data)
	for _, e := range entries {
		if !e.IsDir() || !strings.EqualFold(e.Name(), unityCode) {
			continue
		}
		dlls, _ := os.ReadDir(filepath.Join(data, e.Name()))
		if slices.ContainsFunc(dlls, func(d os.DirEntry) bool {
			return !d.IsDir() && strings.EqualFold(filepath.Ext(d.Name()), unityCodeExt)
		}) {
			return false
		}
	}
	meta, _, _ := il2cppFiles(filepath.ToSlash(data), dirHas(data))
	return meta != ""
}

// canvasLang is a language a build's stories are in: storyengine's code
// for it, and the I2 code it is looked up by.
type canvasLang struct{ code, raw string }

// canvasLangs are the languages of the I2 sources set storyengine makes
// a story in, English first, then in the sources' order, with notes on
// those left out: disabled or not loaded ones, ones whose code, cut at
// its first - or _, storyengine has no language for, and a second one
// of the same language. With no source, the story is in English, each
// line its term.
func canvasLangs(set i2.Set) ([]canvasLang, []string) {
	if len(set) == 0 {
		return []canvasLang{{code: "en"}}, nil
	}
	var out []canvasLang
	var notes []string
	for _, l := range set.Languages() {
		base := l.Code
		if i := strings.IndexAny(base, "-_"); i >= 0 {
			base = base[:i]
		}
		sl, ok := findLang(base)
		switch {
		case l.Disabled:
			notes = append(notes, fmt.Sprintf("left out: language %q, disabled in the game", l.Code))
		case l.Unloaded:
			notes = append(notes, fmt.Sprintf("left out: language %q, whose texts are kept outside the build", l.Code))
		case !ok:
			notes = append(notes, fmt.Sprintf("left out: language %q, which storyengine has no language for", l.Code))
		case slices.ContainsFunc(out, func(c canvasLang) bool { return c.code == sl.code }):
			notes = append(notes, fmt.Sprintf("left out: language %q, a second %s", l.Code, sl.code))
		default:
			out = append(out, canvasLang{code: sl.code, raw: l.Code})
		}
	}
	if i := slices.IndexFunc(out, func(c canvasLang) bool { return c.code == "en" }); i > 0 {
		en := out[i]
		out = slices.Insert(slices.Delete(out, i, i+1), 0, en)
	}
	return out, notes
}

// readUnityLang reads v, a story of a build made with IL2CPP in the
// language v.unityLang, from the build's graphs and terms, read once for
// all its stories.
func readUnityLang(v variant) (*story.Story, error) {
	d, err := canvasGameOf(v.unity)
	if err != nil {
		return nil, err
	}
	return canvasStory(v, d)
}

// unityLangs are the codes of the languages of the build made with
// IL2CPP whose data folder is data: as the unity-langs memo has them, if
// it is for the build as it is, else read, and the memo written.
func unityLangs(data string) ([]string, error) {
	file := unityLangFile(data)
	stamp := canvasStampOf(data)
	if file != "" {
		if codes, ok := readUnityLangMemo(file, stamp); ok {
			return codes, nil
		}
	}
	d, err := canvasGameOf(data)
	if err != nil {
		return nil, err
	}
	langs, _ := canvasLangs(d.set)
	codes := make([]string, len(langs))
	for i, l := range langs {
		codes[i] = l.code
	}
	if file != "" {
		writeUnityLangMemo(file, stamp, codes)
	}
	return codes, nil
}

// unityLangDirs is the folder of the unity-langs memo, "" for none.
var unityLangDirs atomic.Value

// setUnityLangDir sets the folder the unity-langs memo is kept in.
func setUnityLangDir(dir string) { unityLangDirs.Store(dir) }

// unityLangFile is the memo of the build whose data folder is data: in
// the folder setUnityLangDir set, named by the data folder's path; ""
// with no folder.
func unityLangFile(data string) string {
	dir, _ := unityLangDirs.Load().(string)
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, sha256Hex([]byte(data)))
}

// unityLangMemoVersion is the version of a unity-langs memo's line.
const unityLangMemoVersion = 1

// canvasStamp tells a build from another put in its place: its zip's, or
// in a folder its data folder's and IL2CPP files', size and last change,
// and a zip's sha256; and the unity reader's revision.
type canvasStamp struct {
	revision int
	size     int64
	mod      int64 // UnixNano
	digest   string
}

// canvasStampOf is the stamp of the build whose data folder is data; a
// build in a folder has no digest, "-".
func canvasStampOf(data string) canvasStamp {
	s := canvasStamp{revision: readerCacheRevisions.unity, digest: "-"}
	if zipPath, _, ok := strings.Cut(data, "!"); ok {
		st, err := os.Stat(zipPath)
		if err != nil {
			return s
		}
		s.size, s.mod = st.Size(), st.ModTime().UnixNano()
		s.digest = zipDigest(zipPath, st)
		return s
	}
	u := unityStampOf(data)
	s.size, s.mod = u.size, u.mod.UnixNano()
	meta, bin, _ := il2cppFiles(filepath.ToSlash(data), dirHas(data))
	for _, p := range []string{filepath.Join(data, filepath.FromSlash(meta)), filepath.FromSlash(bin)} {
		if st, err := os.Stat(p); err == nil && st.Mode().IsRegular() {
			s.size += st.Size()
			s.mod = max(s.mod, st.ModTime().UnixNano())
		}
	}
	return s
}

// digests are the zips' sha256, kept by path while their size and last
// change stay the same, so a scan hashes a zip once.
var digests = struct {
	sync.Mutex
	m map[string]keptDigest
}{m: map[string]keptDigest{}}

type keptDigest struct {
	size   int64
	mod    time.Time
	digest string
}

// zipDigest is the sha256 of the file at path, whose stat is st.
func zipDigest(path string, st os.FileInfo) string {
	digests.Lock()
	k, ok := digests.m[path]
	digests.Unlock()
	if ok && k.size == st.Size() && k.mod.Equal(st.ModTime()) {
		return k.digest
	}
	d := cmp.Or(fileDigest(path), "-")
	digests.Lock()
	digests.m[path] = keptDigest{st.Size(), st.ModTime(), d}
	digests.Unlock()
	return d
}

// readUnityLangMemo is the codes the memo file holds, if it is for the
// build of stamp, as written by writeUnityLangMemo: one line, its
// version, the revision, size, last change and digest, and the codes
// joined by commas, "-" for none.
func readUnityLangMemo(file string, stamp canvasStamp) ([]string, bool) {
	b, err := os.ReadFile(file)
	if err != nil || len(b) > 4096 {
		return nil, false
	}
	f := strings.Fields(string(b))
	if len(f) != 6 || f[0] != strconv.Itoa(unityLangMemoVersion) || f[1] != strconv.Itoa(stamp.revision) ||
		f[2] != strconv.FormatInt(stamp.size, 10) || f[3] != strconv.FormatInt(stamp.mod, 10) ||
		f[4] != stamp.digest || stamp.digest == "" {
		return nil, false
	}
	if f[5] == "-" {
		return nil, true
	}
	codes := strings.Split(f[5], ",")
	for _, c := range codes {
		if l, ok := findLang(c); !ok || l.code != c {
			return nil, false
		}
	}
	return codes, true
}

// writeUnityLangMemo writes the memo file of the build of stamp, whose
// languages are codes, in place of any before; one that can't be
// written is left, to be read again next time.
func writeUnityLangMemo(file string, stamp canvasStamp, codes []string) {
	list := strings.Join(codes, ",")
	if list == "" {
		list = "-"
	}
	line := fmt.Sprintf("%d %d %d %d %s %s\n", unityLangMemoVersion, stamp.revision, stamp.size, stamp.mod, stamp.digest, list)
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return
	}
	f, err := os.CreateTemp(filepath.Dir(file), ".unity-langs-*")
	if err != nil {
		return
	}
	_, err = f.WriteString(line)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(f.Name(), file)
	}
	if err != nil {
		os.Remove(f.Name())
	}
}

// canvasGameCap is how many builds' graphs and terms canvasGames keeps.
const canvasGameCap = 2

// canvasGames is the graphs and terms of the builds made with IL2CPP read
// last, by data folder, each read once for all its stories, while the
// build stays as it was.
var canvasGames = struct {
	sync.Mutex
	m    map[string]*canvasGameEntry
	tick uint64
}{m: map[string]*canvasGameEntry{}}

// canvasGameEntry is a build's graphs and terms, or why they can't be
// read, and the files of it opened and missed in reading them.
type canvasGameEntry struct {
	stamp canvasStamp
	once  sync.Once
	data  *canvasData
	err   error
	rec   *unityRecord
	used  uint64
}

// canvasBuilds counts the builds read by canvasGameOf, for tests.
var canvasBuilds atomic.Int64

// canvasGameOf is the graphs and terms of the build made with IL2CPP
// whose data folder is data: those kept, if the build is as it was, or
// else read now. The files read for them are traced, and noted as
// missed, as if read now, so that slim and its watch see them however
// they were read.
func canvasGameOf(data string) (*canvasData, error) {
	stamp := canvasStampOf(data)
	canvasGames.Lock()
	e := canvasGames.m[data]
	if e == nil || e.stamp != stamp {
		e = &canvasGameEntry{stamp: stamp}
		canvasGames.m[data] = e
		for len(canvasGames.m) > canvasGameCap {
			var oldest string
			for k, o := range canvasGames.m {
				if o != e && (oldest == "" || o.used < canvasGames.m[oldest].used) {
					oldest = k
				}
			}
			delete(canvasGames.m, oldest)
		}
	}
	canvasGames.tick++
	e.used = canvasGames.tick
	canvasGames.Unlock()
	e.once.Do(func() {
		canvasBuilds.Add(1)
		path := unityRecordPath(data)
		stop := recordUnityStart(path)
		e.data, e.err = buildCanvasGame(data)
		e.rec = stop()
	})
	e.rec.replay()
	return e.data, e.err
}

// errDotNet is why canvasGameOf has no build made with Mono.
var errDotNet = errors.New("its code is .NET code, not IL2CPP")

// dotNetGraphs is the graphs and terms of the build made with Mono whose
// data folder is data.
func dotNetGraphs(data string) (*canvasData, error) {
	ub, err := openUnity(data, true)
	if err != nil {
		return nil, err
	}
	defer ub.Close()
	var d clr.Domain
	for _, b := range ub.dlls {
		if a, err := clr.Read(b); err == nil {
			d.Add(a)
		}
	}
	b, err := unity.OpenBuild(ub.fs)
	if err != nil {
		return nil, err
	}
	defer b.Close()
	return canvasDataOf(b, layout.CLR(&d))
}

// buildCanvasGame reads the graphs and terms of the build made with
// IL2CPP whose data folder is data.
func buildCanvasGame(data string) (*canvasData, error) {
	ub, err := openUnity(data, true)
	if err != nil {
		return nil, err
	}
	defer ub.Close()
	for _, b := range ub.dlls {
		if _, err := clr.Read(b); err == nil {
			return nil, errDotNet
		}
	}
	code := ub.il2cpp
	switch {
	case code == nil:
		return nil, errors.New("no .NET code in its Managed/ folder, and no IL2CPP code")
	case code.err != nil:
		return nil, code.err
	}
	im, err := il2cpp.Open(code.bin, code.binSize, code.meta)
	if err != nil {
		return nil, fmt.Errorf("its IL2CPP code: %w", err)
	}
	b, err := unity.OpenBuild(ub.fs)
	if err != nil {
		return nil, err
	}
	defer b.Close()
	return canvasDataOf(b, layout.IL2CPP(im))
}

// unityRecordPath is the path a build's files are traced by: its zip's,
// or its data folder's.
func unityRecordPath(data string) string {
	if zipPath, _, ok := strings.Cut(data, "!"); ok {
		return zipPath
	}
	return data
}

// unityRecord is the files of a build, by the path it is traced by,
// opened (traceUnity), missed (missUnity) and whose code was looked for
// (codeUnity) while it was being recorded.
type unityRecord struct {
	path                 string
	mu                   sync.Mutex
	opened, missed, code []string
}

// unityRecorders are the records being made, by the path they are of.
var unityRecorders = struct {
	sync.Mutex
	m map[string][]*unityRecord
}{m: map[string][]*unityRecord{}}

// recordUnityStart starts recording the build traced by path; the stop
// it returns stops it, and is the record.
func recordUnityStart(path string) (stop func() *unityRecord) {
	r := &unityRecord{path: path}
	unityRecorders.Lock()
	unityRecorders.m[path] = append(unityRecorders.m[path], r)
	unityRecorders.Unlock()
	return func() *unityRecord {
		unityRecorders.Lock()
		defer unityRecorders.Unlock()
		rs := slices.DeleteFunc(unityRecorders.m[path], func(o *unityRecord) bool { return o == r })
		if len(rs) == 0 {
			delete(unityRecorders.m, path)
		} else {
			unityRecorders.m[path] = rs
		}
		return r
	}
}

// The kinds of file a record notes.
const (
	recordOpened = iota
	recordMissed
	recordCode
)

// recordUnity notes name, of the kind, for the records of the build
// traced by path.
func recordUnity(path string, kind int, name string) {
	unityRecorders.Lock()
	rs := slices.Clone(unityRecorders.m[path])
	unityRecorders.Unlock()
	for _, r := range rs {
		r.mu.Lock()
		switch kind {
		case recordOpened:
			r.opened = append(r.opened, name)
		case recordMissed:
			r.missed = append(r.missed, name)
		case recordCode:
			r.code = append(r.code, name)
		}
		r.mu.Unlock()
	}
}

// replay traces and notes the files of r again, for the traces and
// watches there are now.
func (r *unityRecord) replay() {
	if r == nil {
		return
	}
	r.mu.Lock()
	opened, missed, code := slices.Clone(r.opened), slices.Clone(r.missed), slices.Clone(r.code)
	r.mu.Unlock()
	for _, n := range opened {
		traceUnity(r.path, n)
	}
	for _, n := range missed {
		missUnity(r.path, n)
	}
	for _, d := range code {
		codeUnity(r.path, d)
	}
}
