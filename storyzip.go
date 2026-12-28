package main

import (
	"archive/zip"
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
)

// The most a zipped story's files hold together, unpacked, and how many
// there are at most.
const (
	maxStoryZip      = 2 << 30
	maxStoryZipFiles = 10000
)

// gameFile is a file only a game's package has: assets/ only at its top, as
// an author's story can have a folder of that name in its own.
var gameFile = regexp.MustCompile(`(?i)^assets/|(^|/)(AndroidManifest\.xml|Payload/.*|[^/]+_Data/.*|[^/]+\.(apk|obb|ipa))$`)

// zippedStory is the files of an author's story in the zip file at pkg,
// as a stories library gives them, by the names they have in the story's
// folder: the story's files, and those in its media folder. All of it can
// be in a folder of the zip's own. nil if it is no such zip.
func zippedStory(z *zip.Reader) map[string]*zip.File {
	top, first := "", true // the folder all is in
	var files []*zip.File
	for _, f := range z.File {
		if gameFile.MatchString(f.Name) {
			return nil
		}
		if strings.HasSuffix(f.Name, "/") || strings.HasPrefix(f.Name, "__MACOSX/") || strings.HasPrefix(path.Base(f.Name), ".") {
			continue
		}
		dir, _, in := strings.Cut(f.Name, "/")
		if !in {
			dir = ""
		}
		if first {
			top, first = dir, false
		} else if top != dir {
			top = ""
		}
		files = append(files, f)
	}
	if top == mediaDir {
		top = ""
	}
	out, story := map[string]*zip.File{}, false
	for _, f := range files {
		name := f.Name
		if top != "" {
			name = strings.TrimPrefix(name, top+"/")
		}
		if strings.ContainsAny(name, "\\:\x00") || !filepath.IsLocal(filepath.FromSlash(name)) || path.Clean(name) != name {
			continue
		}
		dir, _, in := strings.Cut(name, "/")
		if in && !strings.EqualFold(dir, mediaDir) {
			continue
		}
		if !in {
			switch strings.ToLower(path.Ext(name)) {
			case ".twee", ".tw", ".txt", ".json":
				story = true
			}
		}
		if _, ok := out[name]; !ok {
			out[name] = f
		}
	}
	if !story || len(out) > maxStoryZipFiles {
		return nil
	}
	return out
}

// storyZips is the folders zipped stories are unpacked into: with an
// apkDir, one beside it for each, kept for the next start; else
// temporary ones, which dropStoryZips takes away.
var storyZips struct {
	sync.Mutex
	temp string
	used map[string]bool // the kept folders in use, by path
}

// scanStoryZip is the variants of an author's story in the zip file at
// pkg, named name, as scanFolder gives those of its folder, and notes on
// what is left out; none if it holds no such story.
func scanStoryZip(pkg, name string) ([]variant, []string) {
	if !strings.EqualFold(filepath.Ext(pkg), ".zip") {
		return nil, nil
	}
	z, err := zip.OpenReader(pkg)
	if err != nil {
		return nil, nil // it is told of as a package
	}
	defer z.Close()
	files := zippedStory(&z.Reader)
	if files == nil {
		return nil, nil
	}
	dir, err := unpackStoryZip(pkg, files)
	if err != nil {
		return nil, []string{pkg + ": can't be unpacked: " + err.Error()}
	}
	var names []string
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	vs, notes := scanFiles(dir, name, names, nil, inkFiles{})
	if len(vs) == 0 && !slices.ContainsFunc(names, func(n string) bool { return !strings.EqualFold(filepath.Ext(n), ".txt") }) {
		return nil, nil // some notes, and no story
	}
	for i := range vs {
		vs[i].zipped = pkg
	}
	for i, n := range notes {
		notes[i] = strings.ReplaceAll(n, dir+string(filepath.Separator), pkg+"/")
	}
	return vs, notes
}

// unpackStoryZip is the folder that files, those of the zip at pkg, are
// unpacked into: only once for a zip as it is.
func unpackStoryZip(pkg string, files map[string]*zip.File) (string, error) {
	storyZips.Lock()
	defer storyZips.Unlock()
	var all uint64
	for _, f := range files {
		all += f.UncompressedSize64
		if all > maxStoryZip || f.UncompressedSize64 > maxStoryZip {
			return "", errors.New("its files are over 2 GB")
		}
	}
	key := sha256Hex([]byte(pkg))[:16]
	in := ""
	if d := apkDir(); d != "" {
		in = filepath.Join(filepath.Dir(d), "zipped")
	} else {
		if storyZips.temp == "" {
			t, err := os.MkdirTemp("", "storyengine-")
			if err != nil {
				return "", err
			}
			storyZips.temp = t
		}
		in = storyZips.temp
	}
	final := filepath.Join(in, key+"-"+fileDigest(pkg))
	if storyZips.used == nil {
		storyZips.used = map[string]bool{}
	}
	storyZips.used[final] = true
	if st, err := os.Stat(final); err == nil && st.IsDir() {
		return final, nil
	}
	if err := os.MkdirAll(in, 0700); err != nil {
		return "", err
	}
	tmp, err := os.MkdirTemp(in, ".unpacking-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	for name, f := range files {
		if err := unpackFile(f, filepath.Join(tmp, filepath.FromSlash(name))); err != nil {
			return "", err
		}
	}
	return final, os.Rename(tmp, final)
}

// unpackFile writes f's contents to the new file at to.
func unpackFile(f *zip.File, to string) error {
	if err := os.MkdirAll(filepath.Dir(to), 0700); err != nil {
		return err
	}
	r, err := f.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	w, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if errors.Is(err, os.ErrExist) {
		return nil // two names that are one here
	}
	if err != nil {
		return err
	}
	n, err := io.Copy(w, io.LimitReader(r, int64(f.UncompressedSize64)+1)) // reading to the end checks its checksum
	if err == nil && uint64(n) != f.UncompressedSize64 {
		err = errors.New("a file's size is not the one the zip gives")
	}
	if cerr := w.Close(); err == nil {
		err = cerr
	}
	return err
}

// newStoryZips forgets which kept folders are in use, before the stories
// are read, and oldStoryZips takes away those that aren't, at the bot's
// start only: after a reload, a story loaded before still reads its media
// from its folder, though its zip has changed or gone.
func newStoryZips() {
	storyZips.Lock()
	defer storyZips.Unlock()
	storyZips.used = nil
}

func oldStoryZips() {
	storyZips.Lock()
	defer storyZips.Unlock()
	d := apkDir()
	if d == "" {
		return
	}
	in := filepath.Join(filepath.Dir(d), "zipped")
	entries, _ := os.ReadDir(in)
	for _, e := range entries {
		if p := filepath.Join(in, e.Name()); !storyZips.used[p] {
			os.RemoveAll(p)
		}
	}
}

// dropStoryZips takes away the temporary folders of a command.
func dropStoryZips() {
	storyZips.Lock()
	defer storyZips.Unlock()
	if storyZips.temp != "" {
		os.RemoveAll(storyZips.temp)
		storyZips.temp = ""
	}
}
