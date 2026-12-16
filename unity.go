package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/fungus"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/layout"
	"github.com/robdevops/storyengine/story"
)

// A game package can also be a Unity build of a Fungus game, for a
// computer: its data folder, NAME_Data, with the game's scenes and its
// code in Managed/, in a game's folder, or zipped. Its story is read in
// memory (story.ParseFungus), in English, with the id NAME_en, or, dropped
// into the stories folder, the product name's id, and titled by the
// product name, which the data folder is named after. Its add-on is
// NAME_en.add.twee, as for any story.

// unityDataSuffix ends the name of a Unity build's data folder.
const unityDataSuffix = "_data"

// The files of a data folder that make it a build's: its bundle, or its
// loose first file and its code.
const (
	unityBundle  = "data.unity3d"
	unityManager = "globalgamemanagers"
	unityCode    = "managed"
)

// errUnityPictures is why a Unity build's pictures aren't shown.
var errUnityPictures = errors.New("a Unity build's pictures aren't read yet")

// isUnityData reports whether dir is a Unity build's data folder: named
// NAME_Data, with data.unity3d in it, or globalgamemanagers and Managed/.
func isUnityData(dir string) bool {
	if !strings.HasSuffix(strings.ToLower(filepath.Base(dir)), unityDataSuffix) {
		return false
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	has := func(name string, isDir bool) bool {
		return slices.ContainsFunc(entries, func(e os.DirEntry) bool { return e.IsDir() == isDir && strings.EqualFold(e.Name(), name) })
	}
	return has(unityBundle, false) || has(unityManager, false) && has(unityCode, true)
}

// unityDir is the data folder of the Unity build in dir, or in a folder
// of dir's, the first by name; "" if there is none.
func unityDir(dir string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	for _, e := range entries {
		if p := filepath.Join(dir, e.Name()); e.IsDir() && isUnityData(p) {
			return p
		}
	}
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		sub, _ := os.ReadDir(filepath.Join(dir, e.Name()))
		for _, s := range sub {
			if p := filepath.Join(dir, e.Name(), s.Name()); s.IsDir() && isUnityData(p) {
				return p
			}
		}
	}
	return ""
}

// unityZipData is the path in the zip at path of the data folder of the
// Unity build it holds, at its top or in a folder at its top; "" if it
// holds none. A macOS __MACOSX folder's and ._ files are no build's.
func unityZipData(p string) string {
	zr, err := zip.OpenReader(p)
	if err != nil {
		return ""
	}
	defer zr.Close()
	return zipData(&zr.Reader)
}

func zipData(z *zip.Reader) string {
	best := ""
	for _, f := range z.File {
		parts := strings.Split(f.Name, "/")
		if len(parts) < 2 || len(parts) > 3 || slices.ContainsFunc(parts, func(s string) bool {
			return strings.HasPrefix(s, "__MACOSX") || strings.HasPrefix(s, "._")
		}) {
			continue
		}
		base, dir := strings.ToLower(parts[len(parts)-1]), parts[len(parts)-2]
		if (base == unityBundle || base == unityManager) && strings.HasSuffix(strings.ToLower(dir), unityDataSuffix) {
			if d := strings.Join(parts[:len(parts)-1], "/"); best == "" || len(d) < len(best) {
				best = d
			}
		}
	}
	return best
}

// unityProduct is the product name a data folder's name gives: NAME of
// NAME_Data; "" for any other name.
func unityProduct(data string) string {
	base := path.Base(filepath.ToSlash(data))
	if !strings.HasSuffix(strings.ToLower(base), unityDataSuffix) {
		return ""
	}
	return strings.TrimSpace(base[:len(base)-len(unityDataSuffix)])
}

// unityID is the story id the product name of the data folder data
// gives a build dropped into the stories folder: as for an app's
// package id (cleanID); "" if none can be made, or data is "".
func unityID(data string) string { return cutID(cleanID(unityProduct(data))) }

// unityVariant is the variant of the story name of the Unity build whose
// data folder is data: a folder's, or ZIP!DIR in a zip, as v.unity has it.
func unityVariant(data, name string, addOn func(stem, id string) string) variant {
	dir := data
	if _, in, ok := strings.Cut(data, "!"); ok {
		dir = in
	}
	id := strings.ToLower(name) + "_en"
	title := story.TitleCase(unityProduct(dir))
	if title == "" { // a data folder named _Data alone
		title = story.TitleCase(name)
	}
	return variant{id: id, title: title, unity: data, addOn: addOn("", id)}
}

// unityZipFS is a data folder in a zip: a stored file is read where it
// is, any other into memory, within maxEntry each and maxNested in all.
type unityZipFS struct {
	f    *os.File
	size int64 // the zip's
	z    *zip.Reader
	dir  string

	mu    sync.Mutex
	total uint64
}

func (u *unityZipFS) entry(name string) *zip.File {
	full := u.dir + "/" + name
	for _, f := range u.z.File {
		if strings.EqualFold(f.Name, full) {
			return f
		}
	}
	return nil
}

func (u *unityZipFS) Open(name string) (io.ReaderAt, int64, error) {
	f := u.entry(name)
	if f == nil {
		return nil, 0, fmt.Errorf("%w: %q", unity.ErrMissing, name)
	}
	if f.Method == zip.Store && f.CompressedSize64 == f.UncompressedSize64 {
		off, err := f.DataOffset()
		if err != nil {
			return nil, 0, err
		}
		if off < 0 || off > u.size || f.UncompressedSize64 > uint64(u.size-off) { // its size as the zip says, not past its end
			return nil, 0, fmt.Errorf("%w: %q runs past the end of the zip", unity.ErrFormat, name)
		}
		return io.NewSectionReader(u.f, off, int64(f.UncompressedSize64)), int64(f.UncompressedSize64), nil
	}
	b, err := u.read(f)
	if err != nil {
		return nil, 0, err
	}
	return bytes.NewReader(b), int64(len(b)), nil
}

// read reads f into memory, within the limits.
func (u *unityZipFS) read(f *zip.File) ([]byte, error) {
	u.mu.Lock()
	u.total += f.UncompressedSize64
	over := u.total > maxNested
	u.mu.Unlock()
	if over {
		return nil, fmt.Errorf("its build is over %d MB in all", maxNested>>20)
	}
	return readEntry(f, maxEntry)
}

// unityBuild is a Unity build opened: its data folder's files, and its
// code's assemblies.
type unityBuild struct {
	fs     unity.FS
	dlls   [][]byte
	closer io.Closer
}

// openUnity opens the build whose data folder v.unity names.
func openUnity(data string) (*unityBuild, error) {
	if zipPath, dir, ok := strings.Cut(data, "!"); ok {
		f, err := os.Open(zipPath)
		if err != nil {
			return nil, err
		}
		st, err := f.Stat()
		if err != nil {
			f.Close()
			return nil, err
		}
		z, err := zip.NewReader(f, st.Size())
		if err != nil {
			f.Close()
			return nil, fmt.Errorf("can't be read as a package: %w", err)
		}
		u := &unityZipFS{f: f, size: st.Size(), z: z, dir: dir}
		b := &unityBuild{fs: u, closer: f}
		prefix := strings.ToLower(dir + "/" + unityCode + "/")
		for _, e := range z.File {
			lower := strings.ToLower(e.Name)
			rest, ok := strings.CutPrefix(lower, prefix)
			if !ok || strings.Contains(rest, "/") || !strings.HasSuffix(rest, ".dll") || len(b.dlls) >= clr.MaxAssemblies {
				continue
			}
			if dll, err := u.read(e); err == nil { // code that can't be read is left out
				b.dlls = append(b.dlls, dll)
			}
		}
		return b, nil
	}
	b := &unityBuild{fs: unity.DirFS(data)}
	entries, _ := os.ReadDir(data)
	for _, e := range entries {
		if !e.IsDir() || !strings.EqualFold(e.Name(), unityCode) {
			continue
		}
		code := filepath.Join(data, e.Name())
		dlls, _ := os.ReadDir(code)
		var total uint64
		for _, d := range dlls {
			st, err := d.Info()
			if err != nil || !st.Mode().IsRegular() || !strings.EqualFold(filepath.Ext(d.Name()), ".dll") || uint64(st.Size()) > maxEntry {
				continue
			}
			if total += uint64(st.Size()); total > maxNested || len(b.dlls) >= clr.MaxAssemblies {
				break
			}
			if dll, err := os.ReadFile(filepath.Join(code, d.Name())); err == nil {
				b.dlls = append(b.dlls, dll)
			}
		}
	}
	return b, nil
}

// Close closes the build's files.
func (b *unityBuild) Close() {
	if b.closer != nil {
		b.closer.Close()
	}
}

// readUnity reads a Unity build's Fungus game as a story, with its
// add-on if it has one.
func readUnity(v variant) (*story.Story, error) {
	ub, err := openUnity(v.unity)
	if err != nil {
		return nil, err
	}
	defer ub.Close()
	var d clr.Domain
	bad := 0
	for _, b := range ub.dlls {
		a, err := clr.Read(b)
		switch {
		case errors.Is(err, clr.ErrNotManaged):
		case err != nil:
			bad++
		default:
			d.Add(a)
		}
	}
	if len(d.Assemblies()) == 0 {
		return nil, errors.New("no .NET code in its Managed/ folder")
	}
	b, err := unity.OpenBuild(ub.fs)
	if err != nil {
		return nil, err
	}
	defer b.Close()
	g, err := fungus.Read(b, layout.CLR(&d), &d)
	if err != nil {
		return nil, err
	}
	opts, derived := unityRules(&d, g)
	var adds []io.Reader
	if v.addOn != "" {
		add, err := os.ReadFile(v.addOn)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		if err == nil {
			adds = append(adds, bytes.NewReader(add))
		}
	}
	st, err := story.ParseFungus(g, v.title, opts, adds...)
	if err != nil {
		return nil, err
	}
	if bad > 0 {
		st.Notes = append(st.Notes, fmt.Sprintf("left out: %d assemblies of its code that can't be read", bad))
	}
	if n := sum(g.Unread); n > 0 {
		st.Notes = append(st.Notes, fmt.Sprintf("left out: %d script objects whose data doesn't fit their class", n))
	}
	if n := sum(g.Orphans); n > 0 {
		st.Notes = append(st.Notes, fmt.Sprintf("left out: %d commands and variables in no block or flowchart", n))
	}
	if n := st.MacroUses("img"); n > 0 {
		st.Picture = &story.Picture{Open: func(string) ([]byte, error) { return nil, errUnityPictures }}
		st.Notes = append(st.Notes, fmt.Sprintf("left out: %d pictures, as %v: their lines are posted without them", n, errUnityPictures))
	}
	st.Derived = append(st.Derived, derived...)
	return st, nil
}

func sum(m map[string]int) int {
	n := 0
	for _, v := range m {
		n += v
	}
	return n
}
