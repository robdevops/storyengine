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
// name, the files left out of that APK.
type slimList struct {
	Files []string            `json:"files"`
	In    map[string][]string `json:"in,omitempty"`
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
// one that can't be read): what slim would keep of the full package
// today, judged from the copy. For an Android package, each file its
// rules keep by name (apkKeep), and each its stories name, as slim finds
// them (storyUses); a compiled-ink part, kept by its contents, is judged
// as it was when the copy was made. For a Unity build, each file its
// reading looked for and didn't find, missed (watchUnityMisses), by its
// name in the zip; a file of a picture's pixels is looked for only once
// the picture is shown, so is not among them.
func slimLeftOut(pkg string, list slimList, vs []variant, sts []*story.Story, missed map[string]bool) []slimNeed {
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
	if data := zipData(&zr.Reader); data != "" {
		for _, name := range list.Files {
			for m := range missed {
				if strings.EqualFold(m, name) {
					need(name, unityKeep(data, name))
					break
				}
			}
		}
		return out
	}
	uses := storyUses(vs, sts)
	none := func(string) bool { return false }
	if slices.ContainsFunc(zr.File, func(f *zip.File) bool { return strings.HasPrefix(f.Name, assetsPrefix) }) {
		code := hasCode(slices.Concat(readAssets(appNames(pkg)), readAssets(list.Files)))
		for _, name := range list.Files {
			need(name, apkKeep(name, true, code, uses, none))
		}
		return out
	}
	main := ""
	if f := mainAPK(&zr.Reader); f != nil {
		main = f.Name
	}
	for _, name := range list.Files {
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
	stop := watchUnityMisses(pkg)
	sts := read()
	return slimLeftOut(pkg, list, vs, sts, stop())
}

// unityMisses is, for each zipped Unity build watched, by the zip's
// path as it is opened, each file of it storyengine looked for and did
// not find, by its name in the zip.
var unityMisses = struct {
	sync.Mutex
	zips map[string]map[string]bool
}{zips: map[string]map[string]bool{}}

// watchUnityMisses starts watching the zip at path for files looked for
// and not found (missUnity); the stop it returns stops it, and is those
// files.
func watchUnityMisses(path string) (stop func() map[string]bool) {
	unityMisses.Lock()
	defer unityMisses.Unlock()
	m := map[string]bool{}
	unityMisses.zips[path] = m
	return func() map[string]bool {
		unityMisses.Lock()
		defer unityMisses.Unlock()
		delete(unityMisses.zips, path)
		return m
	}
}

// missUnity notes that the file name, by its name in the zip at path,
// was looked for and not found, if that zip is watched.
func missUnity(path, name string) {
	unityMisses.Lock()
	defer unityMisses.Unlock()
	if m := unityMisses.zips[path]; m != nil {
		m[name] = true
	}
}
