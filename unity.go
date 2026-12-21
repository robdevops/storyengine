package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io"
	"math"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/crunch"
	"github.com/robdevops/storyengine/internal/fungus"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/layout"
	"github.com/robdevops/storyengine/story"
	xdraw "golang.org/x/image/draw"
)

// A game package can also be a Unity build of a Fungus game made with
// Mono: its data folder, with the game's scenes and its code in Managed/,
// in a game's folder, or zipped. The data folder is found by what it
// holds, wherever the build's platform puts it: NAME_Data for Linux and
// Windows, NAME.app/Contents/Resources/Data for macOS, assets/bin/Data in
// an Android package. Its story is read in memory (story.ParseFungus), in
// English, with the id NAME_en, or, dropped into the stories folder, the
// product name's id, and titled by the product name, which the data
// folder or the macOS app is named after.

// unityDataSuffix ends the name of a Linux or Windows build's data folder.
const unityDataSuffix = "_data"

// A macOS build's data folder is NAME.app/Contents/Resources/Data.
const (
	unityAppSuffix = ".app"
	unityAppData   = "contents/resources/data"
)

// unityDataDepth is the deepest a build's data folder is looked for, in
// folders below the folder or zip it is in: a macOS app's is four down,
// and five in a folder of its own.
const unityDataDepth = 5

// unityDirLimit is the most folders unityDir reads.
const unityDirLimit = 1000

// The files of a data folder that make it a build's: its bundle, or its
// loose first file and its code.
const (
	unityBundle  = "data.unity3d"
	unityManager = "globalgamemanagers"
	unityCode    = "managed"
)

// isUnityData reports whether dir is a Unity build's data folder: with
// data.unity3d in it, or globalgamemanagers and Managed/.
func isUnityData(dir string, report ...func(error)) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		reportStoryError(err, report)
		return false
	}
	return holdsUnityData(entries)
}

// holdsUnityData reports whether a folder with entries is a Unity
// build's data folder, as isUnityData.
func holdsUnityData(entries []os.DirEntry) bool {
	has := func(name string, isDir bool) bool {
		return slices.ContainsFunc(entries, func(e os.DirEntry) bool { return e.IsDir() == isDir && strings.EqualFold(e.Name(), name) })
	}
	return has(unityBundle, false) || has(unityManager, false) && has(unityCode, true)
}

// notBuild reports whether a file or folder called name is no build's:
// a hidden one, or macOS's __MACOSX folder and ._ files.
func notBuild(name string) bool {
	return strings.HasPrefix(name, ".") || strings.HasPrefix(name, "__MACOSX")
}

// unityDir is the data folder of the Unity build in a folder of dir's,
// at most unityDataDepth down, the shallowest and then the first by name;
// "" if there is none in the first unityDirLimit folders read. Only an
// error reading dir itself is told of.
func unityDir(dir string, report ...func(error)) string {
	level, read := []string{dir}, 0
	for depth := range unityDataDepth + 1 {
		var next []string
		for _, d := range level {
			if read++; read > unityDirLimit {
				return ""
			}
			entries, err := os.ReadDir(d)
			if err != nil {
				if d == dir {
					reportStoryError(err, report)
				}
				continue
			}
			if depth > 0 && holdsUnityData(entries) {
				return d
			}
			if depth == unityDataDepth {
				continue
			}
			for _, e := range entries {
				if !e.IsDir() || notBuild(e.Name()) || strings.EqualFold(e.Name(), unityCode) {
					continue
				}
				if read+len(next) < unityDirLimit {
					next = append(next, filepath.Join(d, e.Name()))
				}
			}
		}
		level = next
	}
	return ""
}

// unityZipData is the path in the zip at path of the data folder of the
// Unity build it holds, in a folder at most unityDataDepth down; "" if
// it holds none.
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
		if len(parts) < 2 || len(parts) > unityDataDepth+1 || slices.ContainsFunc(parts, notBuild) {
			continue
		}
		if base := strings.ToLower(parts[len(parts)-1]); base == unityBundle || base == unityManager {
			if d := strings.Join(parts[:len(parts)-1], "/"); best == "" || len(d) < len(best) {
				best = d
			}
		}
	}
	return best
}

// unityProduct is the product name a data folder's path gives: NAME of
// NAME_Data, or of NAME.app/Contents/Resources/Data; "" for any other.
func unityProduct(data string) string {
	data = path.Clean(filepath.ToSlash(data))
	base := path.Base(data)
	if strings.HasSuffix(strings.ToLower(base), unityDataSuffix) {
		return strings.TrimSpace(base[:len(base)-len(unityDataSuffix)])
	}
	app, rest := data, ""
	for range strings.Count(unityAppData, "/") + 1 {
		rest = path.Join(path.Base(app), rest)
		app = path.Dir(app)
	}
	name := path.Base(app)
	if !strings.EqualFold(rest, unityAppData) || !strings.HasSuffix(strings.ToLower(name), unityAppSuffix) {
		return ""
	}
	return strings.TrimSpace(name[:len(name)-len(unityAppSuffix)])
}

// unityID is the story id the product name of the data folder data
// gives a build dropped into the stories folder: as for an app's
// package id (cleanID); "" if none can be made, or data is "".
func unityID(data string) string { return cutID(cleanID(unityProduct(data))) }

// unityVariant is the variant of the story name of the Unity build whose
// data folder is data: a folder's, or ZIP!DIR in a zip, as v.unity has it.
func unityVariant(data, name string) variant {
	dir := data
	if _, in, ok := strings.Cut(data, "!"); ok {
		dir = in
	}
	id := strings.ToLower(name) + "_en"
	title := story.TitleCase(unityProduct(dir))
	if title == "" { // a data folder named _Data alone
		title = story.TitleCase(name)
	}
	return variant{id: id, title: title, unity: data}
}

// unityZipFS is a data folder in a zip: a stored file is read where it
// is, any other into memory, within maxEntry each and maxNested in all.
type unityZipFS struct {
	path string // the zip's, as it was opened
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
	traceUnity(u.path, f.Name)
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

// unityTrace is, for each zipped build being traced, by the zip's path
// as it is opened, each file of it storyengine opens, by its name in the
// zip: what slim keeps of it (slim.go).
var unityTrace = struct {
	sync.Mutex
	zips map[string]map[string]bool
}{zips: map[string]map[string]bool{}}

// traceUnity notes that the file name of the zip at path is opened, if
// that zip is traced.
func traceUnity(path, name string) {
	unityTrace.Lock()
	defer unityTrace.Unlock()
	if t := unityTrace.zips[path]; t != nil {
		t[name] = true
	}
}

// traceUnityStart starts tracing the zip at path; the stop it returns
// stops it, and is the files of it opened since.
func traceUnityStart(path string) (stop func() map[string]bool) {
	unityTrace.Lock()
	defer unityTrace.Unlock()
	t := map[string]bool{}
	unityTrace.zips[path] = t
	return func() map[string]bool {
		unityTrace.Lock()
		defer unityTrace.Unlock()
		delete(unityTrace.zips, path)
		return t
	}
}

// unityBuild is a Unity build opened: its data folder's files, and its
// code's assemblies.
type unityBuild struct {
	fs     unity.FS
	dlls   [][]byte
	closer io.Closer
}

// openUnity opens the build whose data folder v.unity names, and reads
// its code if code is set.
func openUnity(data string, code bool) (*unityBuild, error) {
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
		u := &unityZipFS{path: zipPath, f: f, size: st.Size(), z: z, dir: dir}
		b := &unityBuild{fs: u, closer: f}
		prefix := strings.ToLower(dir + "/" + unityCode + "/")
		var files []*zip.File
		for _, e := range z.File {
			rest, ok := strings.CutPrefix(strings.ToLower(e.Name), prefix)
			if code && ok && !strings.Contains(rest, "/") && strings.HasSuffix(rest, unityCodeExt) {
				files = append(files, e)
			}
		}
		keep := unityCodeKept(len(files), func(i int) (string, uint64) { return path.Base(files[i].Name), 0 })
		for i, e := range files {
			if !keep[i] {
				continue
			}
			traceUnity(zipPath, e.Name)
			if dll, err := u.read(e); err == nil { // code that can't be read is left out
				b.dlls = append(b.dlls, dll)
			}
		}
		return b, nil
	}
	b := &unityBuild{fs: unity.DirFS(data)}
	entries, _ := os.ReadDir(data)
	for _, e := range entries {
		if !code || !e.IsDir() || !strings.EqualFold(e.Name(), unityCode) {
			continue
		}
		code := filepath.Join(data, e.Name())
		dlls, _ := os.ReadDir(code)
		var files []os.FileInfo
		for _, d := range dlls {
			st, err := d.Info()
			if err == nil && st.Mode().IsRegular() && strings.EqualFold(filepath.Ext(d.Name()), unityCodeExt) && uint64(st.Size()) <= maxEntry {
				files = append(files, st)
			}
		}
		keep := unityCodeKept(len(files), func(i int) (string, uint64) { return files[i].Name(), uint64(files[i].Size()) })
		for i, st := range files {
			if !keep[i] {
				continue
			}
			if dll, err := os.ReadFile(filepath.Join(code, st.Name())); err == nil {
				b.dlls = append(b.dlls, dll)
			}
		}
	}
	return b, nil
}

// unityCodeKept is which of the n assemblies of a build's code are
// read, each by its file's name and size: at most clr.MaxAssemblies, and
// maxNested in all. The game's own and its kits' are taken first, then
// Unity's core and UI, then Unity's other modules and packages, then
// .NET's; the rest are left out. Those kept are read in their order.
func unityCodeKept(n int, of func(i int) (name string, size uint64)) []bool {
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		na, _ := of(a)
		nb, _ := of(b)
		return unityCodeRank(na) - unityCodeRank(nb)
	})
	keep := make([]bool, n)
	var total uint64
	taken := 0
	for _, i := range order {
		_, size := of(i)
		if taken >= clr.MaxAssemblies || total+size > maxNested {
			break
		}
		total += size
		keep[i] = true
		taken++
	}
	return keep
}

// The ranks of a build's assemblies, the first taken first.
const (
	rankGame = iota
	rankEngineCore
	rankEngine
	rankSystem
)

// The assemblies, by name, of Unity's engine core and UI, which hold
// the classes a game's scripts derive from.
var unityCoreCode = []string{"unityengine", "unityengine.coremodule", "unityengine.ui", "unityengine.uimodule"}

// The names' starts of Unity's other assemblies, and of .NET's.
var (
	unityEngineCode = []string{"unityengine.", "unity."}
	unitySystemCode = []string{"mscorlib", "netstandard", "system", "mono.", "microsoft."}
)

// unityCodeRank is the rank of the assembly in the file name.
func unityCodeRank(name string) int {
	n := strings.ToLower(strings.TrimSuffix(name, filepath.Ext(name)))
	starts := func(pre []string) bool {
		return slices.ContainsFunc(pre, func(p string) bool { return strings.HasPrefix(n, p) })
	}
	switch {
	case slices.Contains(unityCoreCode, n):
		return rankEngineCore
	case starts(unityEngineCode):
		return rankEngine
	case starts(unitySystemCode):
		return rankSystem
	}
	return rankGame
}

// Close closes the build's files.
func (b *unityBuild) Close() {
	if b.closer != nil {
		b.closer.Close()
	}
}

// readUnity reads a Unity build's Fungus game as a story.
func readUnity(v variant) (*story.Story, error) {
	ub, err := openUnity(v.unity, true)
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
	opts.PictureName = unityPictureName
	opts.ViewPictureName = unityViewPictureName
	st, err := story.ParseFungus(g, v.title, opts)
	if err != nil {
		return nil, err
	}
	st.NoRewind = true
	if bad > 0 {
		st.Notes = append(st.Notes, fmt.Sprintf("left out: %d assemblies of its code that can't be read", bad))
	}
	if n := sum(g.Unread); n > 0 {
		st.Notes = append(st.Notes, fmt.Sprintf("left out: %d script objects whose data doesn't fit their class", n))
	}
	if g.UnreadArt > 0 {
		st.Notes = append(st.Notes, fmt.Sprintf("left out: %d pictures of UI images that can't be read, of Unity %s", g.UnreadArt, b.Unity()))
	}
	if n := sum(g.Orphans); n > 0 {
		st.Notes = append(st.Notes, fmt.Sprintf("left out: %d commands and variables in no block or flowchart", n))
	}
	if n := st.MacroUses("img") + st.MacroUses("offerimg"); n > 0 {
		data := v.unity
		st.Picture = &story.Picture{Open: func(name string) ([]byte, error) { return unityPicture(data, name) }}
	}
	st.Derived = append(st.Derived, derived...)
	return st, nil
}

// unityPictureName names the picture of the sprite p refers to from
// scene s: FILE/FILEID/PATHID.png, FILE the scene's file.
func unityPictureName(s *fungus.Scene, p unity.PPtr) string {
	return fmt.Sprintf("%s/%d/%d.png", s.File, p.FileID, p.PathID)
}

func unityViewPictureName(s *fungus.Scene, object int64) string {
	name := strings.TrimSuffix(unityPictureName(s, s.UISprites[object]), ".png")
	if background, overlay := unityOverlay(s, object); !background.Null() {
		name += fmt.Sprintf("~%d~%d~%d~%d~%d~%d", background.FileID, background.PathID,
			overlay.Min.X, overlay.Min.Y, overlay.Max.X, overlay.Max.Y)
	}
	return name + ".png"
}

// overlayUnits keeps normalized placement in the cached picture name.
const overlayUnits = 1000000

// unityOverlay recognizes a separately revealed child of a scene image when both rectangles have fixed, axis-aligned layouts.
func unityOverlay(s *fungus.Scene, id int64) (unity.PPtr, image.Rectangle) {
	parents := s.ArtParents[id]
	if len(parents) == 0 {
		return unity.PPtr{}, image.Rectangle{}
	}
	background := s.UISprites[parents[0]]
	child, parent := s.ArtRects[id], s.ArtRects[parents[0]]
	if background.Null() || background == s.UISprites[id] ||
		parent.AnchorMin != parent.AnchorMax || child.AnchorMin != child.AnchorMax ||
		child.Rotation[0] != 0 || child.Rotation[1] != 0 || child.Rotation[2] != 0 {
		return unity.PPtr{}, image.Rectangle{}
	}
	var edges [4]int
	for axis := range 2 {
		size, base := float64(child.Size[axis]*child.Scale[axis]), float64(parent.Size[axis])
		start := float64(child.AnchorMin[axis]) + (float64(child.Position[axis])-size*float64(child.Pivot[axis]))/base
		if axis == 1 {
			start = 1 - start - size/base
		}
		end := start + size/base
		if !(base > 0 && size > 0 && start >= -4 && end <= 4) {
			return unity.PPtr{}, image.Rectangle{}
		}
		edges[axis] = int(math.Round(start * overlayUnits))
		edges[axis+2] = int(math.Round(end * overlayUnits))
	}
	rect := image.Rect(edges[0], edges[1], edges[2], edges[3])
	if rect.Empty() {
		return unity.PPtr{}, image.Rectangle{}
	}
	return background, rect
}

// unityCompositeOver reports whether the composite already contains the
// exact backdrop. Both sprite references are relative to the same scene.
func unityCompositeOver(composite, backdrop string) bool {
	dir, file, ok := strings.Cut(strings.TrimSuffix(composite, ".png"), "~")
	if !ok {
		return false
	}
	parts := strings.Split(file, "~")
	if len(parts) != 6 {
		return false
	}
	return backdrop == path.Join(path.Dir(path.Dir(dir)), parts[0], parts[1]+".png")
}

// unityPicture is the picture, a PNG, that name (as unityPictureName
// gives it) names in the build whose data folder is data: the sprite's
// part of its texture.
func unityPicture(data, name string) ([]byte, error) {
	parts := strings.Split(strings.TrimSuffix(name, ".png"), "/")
	if len(parts) < 3 {
		return nil, fmt.Errorf("no picture %q in a Unity build", name)
	}
	file := strings.Join(parts[:len(parts)-2], "/")
	fileID, err1 := strconv.ParseInt(parts[len(parts)-2], 10, 32)
	layer := strings.Split(parts[len(parts)-1], "~")
	pathID, err2 := strconv.ParseInt(layer[0], 10, 64)
	if err1 != nil || err2 != nil {
		return nil, fmt.Errorf("no picture %q in a Unity build", name)
	}
	ub, err := openUnity(data, false)
	if err != nil {
		return nil, err
	}
	defer ub.Close()
	b, err := unity.OpenBuild(ub.fs)
	if err != nil {
		return nil, err
	}
	defer b.Close()
	from, err := b.File(file)
	if err != nil {
		return nil, err
	}
	sprite, err := unitySprite(b, from, unity.PPtr{FileID: int32(fileID), PathID: pathID})
	if err != nil {
		return nil, err
	}
	if len(layer) > 1 {
		if len(layer) != 7 {
			return nil, fmt.Errorf("invalid Unity overlay")
		}
		var values [6]int64
		for i, raw := range layer[1:] {
			n, err := strconv.ParseInt(raw, 10, 64)
			if err != nil || i == 0 && (n < 0 || n > math.MaxInt32) ||
				i >= 2 && (n < -4*overlayUnits || n > 4*overlayUnits) {
				return nil, fmt.Errorf("invalid Unity overlay")
			}
			values[i] = n
		}
		base, err := unitySprite(b, from, unity.PPtr{FileID: int32(values[0]), PathID: values[1]})
		if err != nil {
			return nil, err
		}
		bounds := base.Bounds()
		dst := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
		draw.Draw(dst, dst.Bounds(), base, bounds.Min, draw.Src)
		target := image.Rect(
			int(values[2]*int64(bounds.Dx())/overlayUnits), int(values[3]*int64(bounds.Dy())/overlayUnits),
			int(values[4]*int64(bounds.Dx())/overlayUnits), int(values[5]*int64(bounds.Dy())/overlayUnits))
		xdraw.BiLinear.Scale(dst, target, sprite, sprite.Bounds(), draw.Over, nil)
		sprite = dst
	}
	var out bytes.Buffer
	if err := png.Encode(&out, sprite); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func unitySprite(b *unity.Build, from *unity.SFile, ref unity.PPtr) (image.Image, error) {
	sf, o, err := b.Resolve(from, ref)
	if err != nil {
		return nil, err
	}
	sp, err := sf.Sprite(o)
	if err != nil {
		return nil, err
	}
	tf, o, err := b.Resolve(sf, sp.Texture)
	if err != nil {
		return nil, err
	}
	t, err := tf.Texture2D(o)
	if err != nil {
		return nil, err
	}
	pix := t.Data
	if t.Stream != "" && t.StreamSize > 0 {
		r, n, err := b.Resource(t.Stream)
		if err != nil {
			return nil, err
		}
		if t.StreamOffset > n || t.StreamSize > n-t.StreamOffset || uint64(t.StreamSize) > maxEntry {
			return nil, fmt.Errorf("%w: a texture past the end of %q", unity.ErrFormat, t.Stream)
		}
		pix = make([]byte, t.StreamSize)
		if _, err := r.ReadAt(pix, t.StreamOffset); err != nil && !errors.Is(err, io.EOF) {
			return nil, err
		}
	}
	m, err := crunch.Texture(int(t.Format), int(t.Width), int(t.Height), pix)
	if err != nil {
		return nil, fmt.Errorf("texture of format %d: %w", t.Format, err)
	}
	r := sp.TextureRect
	return crunch.Cut(m, r.X, r.Y, r.W, r.H), nil
}

func sum(m map[string]int) int {
	n := 0
	for _, v := range m {
		n += v
	}
	return n
}
