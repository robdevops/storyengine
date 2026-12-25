package main

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/robdevops/storyengine/story"
)

// A slim copy holds the list of the files slim left out of it
// (slimList), so that a storyengine that reads more of a package than
// the one that made the copy can tell, of that copy alone, whether it
// now reads a file the copy is without (slimLeftOut).
//
// The list is written before the zip, as a self-extracting zip's
// program is (zip.Writer.SetOffset): slimListMagic, its length as 4
// bytes, big-endian, then the list as JSON, deflated. No entry of the
// zip holds it, so no reader of the zip, nor the copy's check, sees it:
// every zip reader finds the zip's entries from its end. The paths in
// it are the package's own file names, which can be a game's text, so
// a note on the copy gives only their count, by kind.

// slimListMagic starts a slim copy that holds its list.
const slimListMagic = "storyengine slim left out\n"

// maxSlimList is the most bytes a slim copy's list is read in, deflated
// or not.
const maxSlimList = 16 << 20

// slimList is the files slim left out of a copy, by their names in it:
// Files, of the copy's own zip; In, of each APK it holds, by the APK's
// name, the files left out of that APK. Of a package with a
// compiled-ink story, it also holds what slim read of the files left out
// of its app's APK (Files of an APK, or In of a zip of APKs' main APK)
// that a compiled-ink story's reading judges by their contents: Textures,
// each .xnb file whose header inkIndexOf reads as a texture's (xnbSize),
// not a font's, a sound's or one it can't read; and JSON, each JSON file
// findInk would sniff that it can read whole (readEntry, within
// maxEntry). A list without them, of a copy made before they were
// written, has none of either, and none is taken as read.
type slimList struct {
	Files    []string            `json:"files"`
	In       map[string][]string `json:"in,omitempty"`
	Textures []string            `json:"textures,omitempty"`
	JSON     []string            `json:"json,omitempty"`
}

// noteContents adds to l what the contents of f, a file slim left out
// of the app's APK of a package with a compiled-ink story, tell
// (Textures, JSON).
func (l *slimList) noteContents(f *zip.File) {
	if strings.EqualFold(path.Ext(f.Name), ".xnb") {
		one := &pkgFiles{byName: map[string]*zip.File{f.Name: f}}
		if _, _, err := xnbSize(one, f.Name); err == nil {
			l.Textures = append(l.Textures, f.Name)
		}
	}
	if asset, ok := strings.CutPrefix(f.Name, assetsPrefix); ok && sniffsAsset(asset) {
		if _, err := readEntry(f, maxEntry); err == nil {
			l.JSON = append(l.JSON, f.Name)
		}
	}
}

// encode is l as the copy holds it, before its zip.
func (l slimList) encode() ([]byte, error) {
	l.Files = slices.Sorted(slices.Values(l.Files))
	if l.Files == nil {
		l.Files = []string{}
	}
	for k, v := range l.In {
		l.In[k] = slices.Sorted(slices.Values(v))
	}
	l.Textures = slices.Sorted(slices.Values(l.Textures))
	l.JSON = slices.Sorted(slices.Values(l.JSON))
	js, err := json.Marshal(l) // its maps' keys sorted
	if err != nil {
		return nil, err
	}
	var z bytes.Buffer
	fw, err := flate.NewWriter(&z, flate.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := fw.Write(js); err != nil {
		return nil, err
	}
	if err := fw.Close(); err != nil {
		return nil, err
	}
	out := append([]byte(slimListMagic), binary.BigEndian.AppendUint32(nil, uint32(z.Len()))...)
	return append(out, z.Bytes()...), nil
}

// addSlimList writes list before the zip of the slim copy at path, in
// place: each entry is copied as it is, unread, into a zip begun after
// the list, with the same comment.
func addSlimList(path string, list slimList) error {
	head, err := list.encode()
	if err != nil {
		return err
	}
	zr, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer zr.Close()
	f, err := createSlimFile(filepath.Join(filepath.Dir(path), slimTemp+"list-"+filepath.Base(path)))
	if err != nil {
		return err
	}
	done := false
	defer func() {
		if !done {
			f.Close()
			os.Remove(f.Name())
		}
	}()
	if _, err := f.Write(head); err != nil {
		return err
	}
	zw := zip.NewWriter(f)
	zw.SetOffset(int64(len(head)))
	for _, e := range zr.File {
		if err := zw.Copy(e); err != nil {
			return err
		}
	}
	if err := zw.SetComment(zr.Comment); err != nil {
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	done = true
	if err := os.Rename(f.Name(), path); err != nil {
		os.Remove(f.Name())
		return err
	}
	return nil
}

// slimListOf is the list of files left out of the slim copy at pkg, if
// it holds one; false for a package that holds none, a full package or
// a copy made before copies held them. Only the file's start is read.
func slimListOf(pkg string) (slimList, bool) {
	f, err := os.Open(pkg)
	if err != nil {
		return slimList{}, false
	}
	defer f.Close()
	head := make([]byte, len(slimListMagic)+4)
	if _, err := io.ReadFull(f, head); err != nil || string(head[:len(slimListMagic)]) != slimListMagic {
		return slimList{}, false
	}
	n := binary.BigEndian.Uint32(head[len(slimListMagic):])
	if n > maxSlimList {
		return slimList{}, false
	}
	js, err := io.ReadAll(io.LimitReader(flate.NewReader(io.LimitReader(f, int64(n))), maxSlimList))
	var l slimList
	if err != nil || json.Unmarshal(js, &l) != nil {
		return slimList{}, false
	}
	return l, true
}

// slimNeed is a file a slim copy left out that this storyengine reads
// of it: its name, as slimList has it, and what slim would keep it as.
type slimNeed struct {
	Name string   `json:"name"`
	Kind slimKind `json:"kind"`
}

// slimLeftOut is each file the slim copy at pkg, of list, left out that
// this storyengine reads of it, for its stories vs, read as sts (nil for
// one that can't be read; none for a copy with no story): what slim
// would keep of the full package today, judged from the copy and the
// names in list. Readers choose some files by what is in the package,
// so the names in list are taken as there:
//   - For a Unity build, each file its reading looked for and didn't
//     find (watchUnity), by its name in the zip; each assembly of code
//     it read that it would choose among the copy's and the list's; and,
//     if only the list's files make it a Unity build, the files that do.
//     A file of a picture's pixels is looked for only once the picture
//     is shown, so is not among them.
//   - For an Android package, each file its rules keep by name (apkKeep),
//     the main APK of a zip of APKs, and each its stories name, as slim
//     finds them (storyUses). A compiled-ink story is learnt again with
//     the list's textures and clips in its package (inkListedUses), and
//     each JSON file of the list that findInk would read with its parts
//     is a story file; a compiled-ink part, kept by its contents, is
//     judged as it was when the copy was made, as are the tiles of its
//     map, found by their sizes.
func slimLeftOut(pkg string, list slimList, vs []variant, sts []*story.Story, seen unityWatch) []slimNeed {
	zr, err := zip.OpenReader(pkg)
	if err != nil {
		return nil
	}
	defer zr.Close()
	var out []slimNeed
	need := func(name string, kind slimKind) {
		if kind != keepNone {
			out = append(out, slimNeed{name, kind})
		}
	}
	names := make([]string, len(zr.File))
	for i, f := range zr.File {
		names[i] = f.Name
	}
	all := slices.Concat(names, list.Files)
	if data := zipDataOf(all); data != "" {
		for _, n := range unityLeftOut(data, zipDataOf(names), names, list.Files, seen) {
			need(n, unityKeep(data, n))
		}
		return out
	}
	uses := storyUses(vs, sts)
	none := func(string) bool { return false }
	if slices.ContainsFunc(all, func(n string) bool { return strings.HasPrefix(n, assetsPrefix) }) {
		inkListedUses(&uses, pkg, vs, sts, list.Files, list)
		code := hasCode(slices.Concat(readAssets(appNames(pkg)), readAssets(list.Files)))
		for _, name := range list.Files {
			need(name, apkKeep(name, true, code, uses, none))
		}
		return out
	}
	main := mainAPKOf(all)
	inkListedUses(&uses, pkg, vs, sts, list.In[main], list)
	for _, name := range list.Files {
		if name == main {
			need(name, keepStory)
			continue
		}
		need(name, splitKeep(name, uses))
	}
	for _, apk := range slices.Sorted(maps.Keys(list.In)) {
		left := list.In[apk]
		code := apk == main && hasCode(slices.Concat(readAssets(appNames(pkg)), readAssets(left)))
		for _, name := range left {
			need(apk+zipSep+name, apkKeep(name, apk == main, code, uses, none))
		}
	}
	return out
}

// mainAPKOf is the name of the main APK of a zip of APKs whose files are
// names, as mainAPK finds it; "" for none.
func mainAPKOf(names []string) string {
	var apks []string
	for _, n := range names {
		if strings.EqualFold(n, "base.apk") || strings.EqualFold(n, "splits/base-master.apk") {
			return n
		}
		if !strings.Contains(n, "/") && strings.EqualFold(filepath.Ext(n), ".apk") && !isSplitConfig(n) {
			apks = append(apks, n)
		}
	}
	if len(apks) != 1 {
		return ""
	}
	return apks[0]
}

// unityLeftOut is each of left, the files a slim copy of a Unity build
// left out, that this storyengine reads of the build whose data folder
// is data, with them, as the copy is read: its data folder there (""
// for none) and its files kept. The reading saw of the copy seen: each
// file it looked for and didn't find, and each data folder whose code it
// read, whose assemblies are chosen among the kept and left out
// (unityCodeKept). If the copy is no Unity build without them, the files
// of left that make the data folder one are needed too.
func unityLeftOut(data, copyData string, kept, left []string, seen unityWatch) []string {
	var out []string
	for _, name := range left {
		if copyData != data && path.Dir(name) == data {
			if base := strings.ToLower(path.Base(name)); base == unityBundle || base == unityManager {
				out = append(out, name)
				continue
			}
		}
		for m := range seen.missed {
			if strings.EqualFold(m, name) {
				out = append(out, name)
				break
			}
		}
	}
	for _, dir := range slices.Sorted(maps.Keys(seen.code)) {
		var dlls []string
		listed := map[int]bool{}
		for _, n := range kept {
			if isUnityCode(dir, n) {
				dlls = append(dlls, n)
			}
		}
		for _, n := range left {
			if isUnityCode(dir, n) {
				listed[len(dlls)] = true
				dlls = append(dlls, n)
			}
		}
		keep := unityCodeKept(len(dlls), func(i int) (string, uint64) { return path.Base(dlls[i]), 0 })
		for i, n := range dlls {
			if keep[i] && listed[i] && !slices.Contains(out, n) {
				out = append(out, n)
			}
		}
	}
	return out
}

// inkListedUses adds to uses, of the stories vs of the slim copy at pkg,
// read as sts, what a compiled-ink package would read of the copy with
// left, the files left out of its main APK, in it: each of them that
// findInk would read with its parts, as a story file, a JSON file the
// list says can be read (list.JSON) in no language or a language of the
// copy's parts; and the textures (those the list says are, list.Textures)
// and clips among left that each compiled-ink story's engine, learnt
// again with them in its package's index, can put up or consults
// (inkUsesWith).
// The engine's learning and its pictures' names resolve among the
// package's textures and clips, so one left out is never seen in the
// copy's own reading.
func inkListedUses(uses *slimUses, pkg string, vs []variant, sts []*story.Story, left []string, list slimList) {
	textures, jsons := setOf(list.Textures), setOf(list.JSON)
	if langs := inkPartLangs(pkg); langs != nil {
		for _, n := range left {
			if asset, ok := strings.CutPrefix(n, assetsPrefix); ok && sniffsAsset(asset) && jsons[n] {
				if lang := fileLang(stemOf(asset)); lang == "" || langs[lang] {
					uses.story[n] = true
				}
			}
		}
	}
	var media []string
	for _, n := range left {
		switch strings.ToLower(path.Ext(n)) {
		case ".xnb":
			if textures[n] {
				media = append(media, n)
			}
		case ".mp3":
			media = append(media, n)
		}
	}
	if len(media) == 0 {
		return
	}
	for i, v := range vs {
		if v.readerEngine() != inkEngine || i >= len(sts) || sts[i] == nil {
			continue
		}
		v.fix = v.fix.afresh()
		pics, sounds, looked, err := inkUsesWith(v, media)
		if err != nil {
			continue
		}
		for _, f := range pics {
			uses.pics[f] = true
		}
		for _, f := range sounds {
			uses.sounds[f] = true
		}
		for _, f := range looked {
			uses.looked[f] = true
		}
	}
}

// setOf is names as a set.
func setOf(names []string) map[string]bool {
	s := make(map[string]bool, len(names))
	for _, n := range names {
		s[n] = true
	}
	return s
}

// inkPartLangs is the language of each compiled-ink part of the app in
// the package at pkg, as findInk finds them, "" for one in none; nil if
// it has none.
func inkPartLangs(pkg string) map[string]bool {
	files, err := sharedFiles(pkg)
	if err != nil {
		return nil
	}
	defer files.release()
	var langs map[string]bool
	for _, n := range files.names() {
		asset, ok := strings.CutPrefix(n, assetsPrefix)
		if !ok || !sniffsAsset(asset) {
			continue
		}
		if b, _, err := files.readPrefix(n, inkSniff); err == nil && sniffsInk(b) {
			if langs == nil {
				langs = map[string]bool{}
			}
			langs[fileLang(stemOf(asset))] = true
		}
	}
	return langs
}

// appNames is the name of each file of the app in the package at pkg,
// as its readers open it (sharedFiles).
func appNames(pkg string) []string {
	files, err := sharedFiles(pkg)
	if err != nil {
		return nil
	}
	defer files.release()
	return files.names()
}

// readAssets is, of names, files of an APK, the name in assets/ of each
// that storyengine reads as a story's (readsAsset), as slimAPK finds
// whether its code is read.
func readAssets(names []string) []string {
	var out []string
	for _, n := range names {
		if a, ok := strings.CutPrefix(n, assetsPrefix); ok && readsAsset(a) {
			out = append(out, a)
		}
	}
	return out
}

// storyUses is what the stories vs, read as sts (nil for one that
// can't be read), read of their package, by name, as playPrint gathers
// it, without reading any of it: their compiled-ink files, the textures
// their pictures' names resolve among, every picture they can put up, their
// sound clips, and the files of their maps.
func storyUses(vs []variant, sts []*story.Story) slimUses {
	uses := slimUses{story: map[string]bool{}, pics: map[string]bool{}, looked: map[string]bool{}, sounds: map[string]bool{}, mapFiles: map[string]bool{}}
	for i, v := range vs {
		if v.readerEngine() == inkEngine {
			uses.dated = true
			for _, k := range slices.Sorted(maps.Keys(v.pkg)) {
				uses.story[inkEntry(v, k)] = true
			}
			for _, p := range v.ink {
				uses.story[inkEntry(v, p)] = true
			}
		}
		if i >= len(sts) || sts[i] == nil {
			continue
		}
		st := sts[i]
		if c, ok := st.Engine.(interface{ Consulted() []string }); ok {
			for _, f := range c.Consulted() {
				uses.looked[f] = true
			}
		}
		imgs, sounds := st.Media()
		voices, files := storyPictures(v, st, imgs)
		for _, f := range slices.Concat(voices, files) {
			uses.pics[f] = true
		}
		for _, f := range sounds {
			uses.sounds[f] = true
		}
		if m, ok := st.Map.(*storyMap); ok && m != nil {
			uses.maps++
			probes, all := mapProbes(m, st)
			maps.Copy(uses.mapFiles, mapFiles(m, probes, all))
		} else if m, ok := st.Map.(*inkMap); ok && m != nil {
			uses.maps++
			for _, f := range m.files() {
				uses.mapFiles[f] = true
			}
		} else if m, ok := st.Map.(*unityMap); ok && m != nil {
			uses.maps++
		}
	}
	return uses
}

// slimLeftOutNote is the note on the slim copy at pkg that left out
// needs, files this storyengine reads; "" for none. It gives how many,
// by kind, as their names can be a game's text.
func slimLeftOutNote(pkg string, needs []slimNeed) string {
	if len(needs) == 0 {
		return ""
	}
	count := map[slimKind]int{}
	for _, n := range needs {
		count[n.Kind]++
	}
	var kinds []string
	for _, k := range slices.Sorted(maps.Keys(count)) {
		one, many := k.names()
		kinds = append(kinds, plural(count[k], one, many))
	}
	return fmt.Sprintf("%s: slim copy left out %s this storyengine reads (%s); %s", pkg, plural(len(needs), "file", "files"), strings.Join(kinds, ", "), slimRemake)
}

// slimRemake ends each note on a slim copy to make again.
const slimRemake = "remake it with storyengine slim on the full package"

// names is what a file kept as k is called, one and many.
func (k slimKind) names() (string, string) {
	switch k {
	case keepBase:
		return "manifest or resource table", "manifests and resource tables"
	case keepStory:
		return "story file", "story files"
	case keepCode:
		return "code file", "code files"
	case keepPicture:
		return "picture", "pictures"
	case keepSound:
		return "sound clip", "sound clips"
	case keepMap:
		return "map file", "map files"
	}
	return "other file", "other files"
}

// slimCopyCheck reads the stories vs of a package by read, and, if the
// package is a slim copy that holds its list, is each file it left out
// that they read (slimLeftOut); nil for any other package.
func slimCopyCheck(vs []variant, read func() []*story.Story) []slimNeed {
	if len(vs) == 0 || vs[0].archive == "" {
		read()
		return nil
	}
	pkg := vs[0].archive
	list, ok := slimListOf(pkg)
	if !ok {
		read()
		return nil
	}
	stop := watchUnity(pkg)
	sts := read()
	return slimLeftOut(pkg, list, vs, sts, stop())
}

// unityWatch is what storyengine did of a zipped Unity build watched
// (watchUnity): each file of it looked for and not found, missed, by its
// name in the zip, and each data folder, by its place in the zip, whose
// code's assemblies it read, code.
type unityWatch struct {
	missed, code map[string]bool
}

// unityWatches is the zipped Unity builds watched, by the zip's path as
// it is opened.
var unityWatches = struct {
	sync.Mutex
	zips map[string]unityWatch
}{zips: map[string]unityWatch{}}

// watchUnity starts watching the zip at path (missUnity, codeUnity); the
// stop it returns stops it, and is what was seen.
func watchUnity(path string) (stop func() unityWatch) {
	unityWatches.Lock()
	defer unityWatches.Unlock()
	w := unityWatch{missed: map[string]bool{}, code: map[string]bool{}}
	unityWatches.zips[path] = w
	return func() unityWatch {
		unityWatches.Lock()
		defer unityWatches.Unlock()
		delete(unityWatches.zips, path)
		return w
	}
}

// missUnity notes that the file name, by its name in the zip at path,
// was looked for and not found, if that zip is watched.
func missUnity(path, name string) {
	recordUnity(path, recordMissed, name)
	unityWatches.Lock()
	defer unityWatches.Unlock()
	if w, ok := unityWatches.zips[path]; ok {
		w.missed[name] = true
	}
}

// codeUnity notes that the code of the data folder dir, by its place in
// the zip at path, was read, if that zip is watched: its assemblies are
// found by listing the zip's files, not by name, so one left out is
// never looked for.
func codeUnity(path, dir string) {
	recordUnity(path, recordCode, dir)
	unityWatches.Lock()
	defer unityWatches.Unlock()
	if w, ok := unityWatches.zips[path]; ok {
		w.code[dir] = true
	}
}
