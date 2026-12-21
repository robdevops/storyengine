package unity

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
)

// ErrNoScript is a script object whose script is missing from the build;
// such objects are skipped.
var ErrNoScript = errors.New("script missing from the Unity build")

// FS is a build's data folder, the one named like "Game_Data": Open
// opens the file at a slash-separated path in it.
type FS interface {
	Open(name string) (io.ReaderAt, int64, error)
}

// Build is a whole Unity build: its serialized files, packed in the
// bundle data.unity3d or loose in its data folder.
type Build struct {
	fs     FS
	bundle *Bundle

	mu      sync.Mutex
	files   map[string]*SFile // by name in lower case
	closers []io.Closer
}

// bundleName is the name of a build's bundle in its data folder.
const bundleName = "data.unity3d"

// Scene is a scene of a build: its path in the game's project, and the
// file that holds it.
type Scene struct {
	Path, File string
}

// OpenBuild opens the build whose data folder is fsys: its bundle
// data.unity3d if it has one, and its globalgamemanagers file.
func OpenBuild(fsys FS) (*Build, error) {
	b := &Build{fs: fsys, files: map[string]*SFile{}}
	if r, n, err := fsys.Open(bundleName); err == nil {
		b.keep(r)
		if b.bundle, err = OpenBundle(r, n); err != nil {
			b.Close()
			return nil, err
		}
	}
	if _, err := b.File("globalgamemanagers"); err != nil {
		b.Close()
		return nil, err
	}
	return b, nil
}

// Unity is the version of Unity the build was made with, as its
// globalgamemanagers file gives it.
func (b *Build) Unity() string {
	f, err := b.File("globalgamemanagers")
	if err != nil {
		return ""
	}
	return f.Unity
}

func (b *Build) keep(r io.ReaderAt) {
	if c, ok := r.(io.Closer); ok {
		b.closers = append(b.closers, c)
	}
}

// Close closes the files the build opened.
func (b *Build) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	var err error
	for _, c := range b.closers {
		err = errors.Join(err, c.Close())
	}
	b.closers = nil
	return err
}

// candidates are the names a file named name may have: itself, its last
// part after an "archive:" prefix, and in the folder "Resources" for one
// in "library".
func candidates(name string) []string {
	if rest, ok := strings.CutPrefix(name, "archive:/"); ok {
		name = path.Base(rest)
	}
	c := []string{name}
	if len(name) > 8 && strings.EqualFold(name[:8], "library/") {
		c = append(c, "Resources/"+name[8:])
	}
	return c
}

// File opens the serialized file named name, regardless of case: from
// the bundle if it's there, else from the data folder.
func (b *Build) File(name string) (*SFile, error) {
	key := strings.ToLower(name)
	b.mu.Lock()
	defer b.mu.Unlock()
	if f := b.files[key]; f != nil {
		return f, nil
	}
	var r io.ReaderAt
	var n int64
	var src source
	err := fmt.Errorf("%w: %q", ErrMissing, name)
	for _, c := range candidates(name) {
		if b.bundle != nil {
			if nd, ok := b.bundle.node(c); ok {
				r, n, src, err = io.NewSectionReader(stream{b.bundle}, nd.Offset, nd.Size), nd.Size, source{name: bundleName, bundled: true, at: nd.Offset}, nil
				break
			}
		}
		if r, n, err = b.fs.Open(c); err == nil {
			b.keep(r)
			src = source{name: c}
			break
		}
		err = fmt.Errorf("%w: %q", ErrMissing, name)
	}
	if err != nil {
		return nil, err
	}
	f, err := ReadSerialized(r, n)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	f.Name, f.src = name, src
	b.files[key] = f
	return f, nil
}

// Files lists the names of the build's serialized files: those in its
// bundle, or for loose files those reachable from globalgamemanagers and
// the scenes.
func (b *Build) Files() []string {
	var names []string
	if b.bundle != nil {
		for _, n := range b.bundle.nodes {
			if n.Serialized() {
				names = append(names, n.Path)
			}
		}
		return names
	}
	seen := map[string]bool{}
	queue := []string{"globalgamemanagers"}
	if scenes, err := b.Scenes(); err == nil {
		for _, s := range scenes {
			queue = append(queue, s.File)
		}
	}
	for len(queue) > 0 && len(seen) < 1<<16 {
		name := queue[0]
		queue = queue[1:]
		if seen[strings.ToLower(name)] {
			continue
		}
		seen[strings.ToLower(name)] = true
		f, err := b.File(name)
		if err != nil {
			continue
		}
		names = append(names, f.Name)
		queue = append(queue, f.externals...)
	}
	return names
}

// Object is the object with path id id in the file named file.
func (b *Build) Object(file string, id int64) (*SFile, Object, error) {
	f, err := b.File(file)
	if err != nil {
		return nil, Object{}, err
	}
	o, ok := f.Find(id)
	if !ok {
		return nil, Object{}, fmt.Errorf("%w: object %d in %q", ErrMissing, id, file)
	}
	return f, o, nil
}

// Resolve is the object p refers to from file from.
func (b *Build) Resolve(from *SFile, p PPtr) (*SFile, Object, error) {
	if p.Null() {
		return nil, Object{}, fmt.Errorf("%w: a null reference", ErrMissing)
	}
	if p.FileID == 0 {
		o, ok := from.Find(p.PathID)
		if !ok {
			return nil, Object{}, fmt.Errorf("%w: object %d in %q", ErrMissing, p.PathID, from.Name)
		}
		return from, o, nil
	}
	if p.FileID < 0 || int(p.FileID) > len(from.externals) {
		return nil, Object{}, fmt.Errorf("%w: file %d of %q", ErrFormat, p.FileID, from.Name)
	}
	return b.Object(from.externals[p.FileID-1], p.PathID)
}

// Script is the script of a script object in file from, or ErrNoScript
// if its script is missing.
func (b *Build) Script(from *SFile, m MonoBehaviour) (MonoScript, error) {
	if m.Script.Null() {
		return MonoScript{}, ErrNoScript
	}
	f, o, err := b.Resolve(from, m.Script)
	if err != nil {
		return MonoScript{}, err
	}
	return f.MonoScript(o)
}

// Scenes lists the build's scenes in build order, from its build
// settings.
func (b *Build) Scenes() ([]Scene, error) {
	g, err := b.File("globalgamemanagers")
	if err != nil {
		return nil, err
	}
	for _, o := range g.objects {
		if o.ClassID != ClassBuildSettings {
			continue
		}
		paths, err := g.BuildSettings(o)
		if err != nil {
			return nil, err
		}
		scenes := make([]Scene, len(paths))
		for i, p := range paths {
			scenes[i] = Scene{p, fmt.Sprintf("level%d", i)}
		}
		return scenes, nil
	}
	return nil, fmt.Errorf("%w: build settings", ErrMissing)
}

// Resource opens a resource file of the build, like the one a
// texture's pixels are streamed from.
func (b *Build) Resource(name string) (io.ReaderAt, int64, error) {
	for _, c := range candidates(name) {
		if b.bundle != nil {
			if r, n, err := b.bundle.Open(c); err == nil {
				return r, n, nil
			}
		}
		if r, n, err := b.fs.Open(c); err == nil {
			b.mu.Lock()
			b.keep(r)
			b.mu.Unlock()
			return r, n, nil
		}
	}
	return nil, 0, fmt.Errorf("%w: %q", ErrMissing, name)
}

// DirFS is the data folder dir on disk. A name matches regardless of
// case.
func DirFS(dir string) FS { return dirFS(dir) }

type dirFS string

func (d dirFS) Open(name string) (io.ReaderAt, int64, error) {
	p := string(d)
	for _, part := range strings.Split(name, "/") {
		if part == "" || part == "." || part == ".." {
			return nil, 0, fmt.Errorf("%w: %q", ErrMissing, name)
		}
		next := filepath.Join(p, part)
		if _, err := os.Lstat(next); err != nil {
			entries, _ := os.ReadDir(p)
			for _, e := range entries {
				if strings.EqualFold(e.Name(), part) {
					next = filepath.Join(p, e.Name())
					break
				}
			}
		}
		p = next
	}
	f, err := os.Open(p)
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %q", ErrMissing, name)
	}
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		f.Close()
		return nil, 0, fmt.Errorf("%w: %q", ErrMissing, name)
	}
	return f, st.Size(), nil
}

// ZipFS is the data folder dir in the zip z. A name matches regardless of
// case; a file is read into memory when opened.
func ZipFS(z *zip.Reader, dir string) FS { return zipFS{z, strings.TrimSuffix(dir, "/")} }

type zipFS struct {
	z   *zip.Reader
	dir string
}

func (z zipFS) Open(name string) (io.ReaderAt, int64, error) {
	full := name
	if z.dir != "" {
		full = z.dir + "/" + name
	}
	for _, f := range z.z.File {
		if !strings.EqualFold(f.Name, full) || f.UncompressedSize64 > maxBundle {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, 0, err
		}
		b, err := io.ReadAll(io.LimitReader(rc, maxBundle))
		rc.Close()
		if err != nil {
			return nil, 0, err
		}
		return bytes.NewReader(b), int64(len(b)), nil
	}
	return nil, 0, fmt.Errorf("%w: %q", ErrMissing, name)
}
