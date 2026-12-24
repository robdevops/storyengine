package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"image"
	"io"
	"math"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/fungus"
	"github.com/robdevops/storyengine/internal/il2cpp"
	"github.com/robdevops/storyengine/internal/scenecanvas"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/layout"
	"github.com/robdevops/storyengine/story"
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
// it holds none. In a zip of split APKs, one with no assets/ of its own,
// it is looked for in the APK with the game's assets (mainAPK), and is
// APK!DIR, as base.apk!assets/bin/Data.
func unityZipData(p string) string {
	zr, err := zip.OpenReader(p)
	if err != nil {
		return ""
	}
	defer zr.Close()
	if d := zipData(&zr.Reader); d != "" {
		return d
	}
	if isAPK(appView(&zr.Reader)) {
		return ""
	}
	apk := mainAPK(&zr.Reader)
	if apk == nil {
		return ""
	}
	if d := zipDataOf(splitNames(p, apk)); d != "" {
		return apk.Name + "!" + d
	}
	return ""
}

// splitTail is how much of the end of a compressed APK in a zip
// splitNames keeps as it inflates it: its central directory, which
// lists its files, must be in it. A variable for tests.
var splitTail = 4 << 20

// splitLists are the names of the files of the APKs in zips splitNames
// listed, by the zip's path, while its size and last change stay the
// same, so a scan inflates an APK to list it once.
var splitLists = struct {
	sync.Mutex
	m map[string]splitList
}{m: map[string]splitList{}}

type splitList struct {
	size  int64
	mod   time.Time
	apk   string
	names []string
}

// splitNames is the names of the files of apk, an APK in the zip at p,
// as its central directory has them: read where it is if it is stored,
// else from its end as it is inflated, within maxNested, to nowhere: no
// file is written for the listing. nil when the listing fails.
func splitNames(p string, apk *zip.File) []string {
	st, err := os.Stat(p)
	if err != nil {
		return nil
	}
	splitLists.Lock()
	l, ok := splitLists.m[p]
	splitLists.Unlock()
	if ok && l.size == st.Size() && l.mod.Equal(st.ModTime()) && l.apk == apk.Name {
		return l.names
	}
	names := listAPK(p, apk)
	splitLists.Lock()
	splitLists.m[p] = splitList{st.Size(), st.ModTime(), apk.Name, names}
	splitLists.Unlock()
	return names
}

// listAPK is splitNames, read afresh.
func listAPK(p string, apk *zip.File) []string {
	if apk.UncompressedSize64 > maxNested {
		return nil
	}
	var z *zip.Reader
	if apk.Method == zip.Store && apk.CompressedSize64 == apk.UncompressedSize64 {
		off, err := apk.DataOffset()
		if err != nil {
			return nil
		}
		f, err := os.Open(p)
		if err != nil {
			return nil
		}
		defer f.Close()
		if z, err = zip.NewReader(io.NewSectionReader(f, off, int64(apk.UncompressedSize64)), int64(apk.UncompressedSize64)); err != nil {
			return nil
		}
	} else {
		r, err := apk.Open()
		if err != nil {
			return nil
		}
		defer r.Close()
		t := &tailWriter{keep: splitTail}
		n, err := io.Copy(t, io.LimitReader(r, int64(maxNested)+1))
		if err != nil || uint64(n) != apk.UncompressedSize64 {
			return nil
		}
		if z, err = zip.NewReader(t.reader(), n); err != nil {
			return nil
		}
	}
	names := make([]string, len(z.File))
	for i, f := range z.File {
		names[i] = f.Name
	}
	return names
}

// tailWriter keeps the last keep bytes, at least, of what is written to
// it.
type tailWriter struct {
	keep int
	buf  []byte
	n    int64 // written in all
}

func (t *tailWriter) Write(p []byte) (int, error) {
	t.n += int64(len(p))
	if len(p) >= t.keep {
		t.buf = append(t.buf[:0], p[len(p)-t.keep:]...)
		return len(p), nil
	}
	if len(t.buf)+len(p) > 2*t.keep {
		t.buf = append(t.buf[:0], t.buf[len(t.buf)-(t.keep-len(p)):]...)
	}
	t.buf = append(t.buf, p...)
	return len(p), nil
}

// reader reads what is kept, at its place in all that was written; a
// read before it fails.
func (t *tailWriter) reader() io.ReaderAt {
	return tailReader{b: t.buf, base: t.n - int64(len(t.buf))}
}

type tailReader struct {
	b    []byte
	base int64
}

func (t tailReader) ReadAt(p []byte, off int64) (int, error) {
	if off < t.base {
		return 0, fmt.Errorf("%w: before the end of the APK kept to list it", zip.ErrFormat)
	}
	i := off - t.base
	if i >= int64(len(t.b)) {
		return 0, io.EOF
	}
	n := copy(p, t.b[i:])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

func zipData(z *zip.Reader) string {
	names := make([]string, len(z.File))
	for i, f := range z.File {
		names[i] = f.Name
	}
	return zipDataOf(names)
}

// zipDataOf is zipData of a zip whose files are names.
func zipDataOf(names []string) string {
	best := ""
	for _, name := range names {
		parts := strings.Split(name, "/")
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

// unityZipFS is a data folder in a zip, or in an APK in a zip, as a zip
// of split APKs has it in base.apk: a stored file is read where it is,
// any other into memory, within maxEntry each and maxNested in all.
type unityZipFS struct {
	path string // the zip's, as it was opened
	f    io.ReaderAt
	size int64       // the zip's
	z    *zip.Reader // the zip's
	// apk, if not "", is the APK in the zip, by its name there, that
	// holds dir, read from apkF, of apkSize bytes, as apkZ: its files
	// are traced and missed as APK!NAME.
	apk     string
	apkF    io.ReaderAt
	apkSize int64
	apkZ    *zip.Reader
	dir     string // in the APK, if apk is set, else in the zip

	mu    sync.Mutex
	total uint64
}

// data is the zip, or APK, that holds the data folder, read from r, of
// size bytes.
func (u *unityZipFS) data() (z *zip.Reader, r io.ReaderAt, size int64) {
	if u.apk != "" {
		return u.apkZ, u.apkF, u.apkSize
	}
	return u.z, u.f, u.size
}

// named is the file name of the zip or APK that holds the data folder,
// by the name it is traced and missed by.
func (u *unityZipFS) named(name string) string {
	if u.apk != "" {
		return u.apk + "!" + name
	}
	return name
}

func (u *unityZipFS) entry(name string) *zip.File {
	z, _, _ := u.data()
	return zipEntry(z, u.dir+"/"+name)
}

func (u *unityZipFS) Open(name string) (io.ReaderAt, int64, error) {
	f := u.entry(name)
	if f == nil {
		missUnity(u.path, u.named(u.dir+"/"+name))
		return nil, 0, fmt.Errorf("%w: %q", unity.ErrMissing, name)
	}
	traceUnity(u.path, u.named(f.Name))
	_, r, size := u.data()
	return u.file(r, size, f, name, maxEntry)
}

// file is f, of the zip of size bytes in r: where it is if it is stored,
// else read into memory within limit and the limits in all. name is
// what an error calls it.
func (u *unityZipFS) file(r io.ReaderAt, size int64, f *zip.File, name string, limit uint64) (io.ReaderAt, int64, error) {
	if f.Method == zip.Store && f.CompressedSize64 == f.UncompressedSize64 {
		off, err := f.DataOffset()
		if err != nil {
			return nil, 0, err
		}
		if off < 0 || off > size || f.UncompressedSize64 > uint64(size-off) { // its size as the zip says, not past its end
			return nil, 0, fmt.Errorf("%w: %q runs past the end of the zip", unity.ErrFormat, name)
		}
		return io.NewSectionReader(r, off, int64(f.UncompressedSize64)), int64(f.UncompressedSize64), nil
	}
	b, err := u.readUpTo(f, limit)
	if err != nil {
		return nil, 0, err
	}
	return bytes.NewReader(b), int64(len(b)), nil
}

// read reads f into memory, within the limits.
func (u *unityZipFS) read(f *zip.File) ([]byte, error) { return u.readUpTo(f, maxEntry) }

// readUpTo reads f into memory, within limit and maxNested in all.
func (u *unityZipFS) readUpTo(f *zip.File, limit uint64) ([]byte, error) {
	u.mu.Lock()
	u.total += f.UncompressedSize64
	over := u.total > maxNested
	u.mu.Unlock()
	if over {
		return nil, fmt.Errorf("its build is over %d MB in all", maxNested>>20)
	}
	return readEntry(f, limit)
}

// zipEntry is the file name of z, its case ignored; nil if none.
func zipEntry(z *zip.Reader, name string) *zip.File {
	for _, f := range z.File {
		if strings.EqualFold(f.Name, name) {
			return f
		}
	}
	return nil
}

// has reports whether the zip holds the file name, by its name from the
// zip's root. A file of an APK in it, APK!ENTRY, is looked for only in
// the APK that holds the data folder, which is open.
func (u *unityZipFS) has(name string) bool {
	if outer, entry, nested := strings.Cut(name, "!"); nested {
		return u.apk != "" && strings.EqualFold(outer, u.apk) && !strings.Contains(entry, "!") && zipEntry(u.apkZ, entry) != nil
	}
	return zipEntry(u.z, name) != nil
}

// openRoot opens the file name, by its name from the zip's root, not
// from the data folder, or of an APK in the zip, as APK!ENTRY: where it
// is if it is stored, else read into memory within maxNested, as all the
// build's files are. It is traced by that name, the APK's and the
// entry's as the zips have them, and noted with missUnity if it isn't
// there.
func (u *unityZipFS) openRoot(name string) (io.ReaderAt, int64, error) {
	outer, entry, nested := strings.Cut(name, "!")
	miss := func() (io.ReaderAt, int64, error) {
		missUnity(u.path, name)
		return nil, 0, fmt.Errorf("%w: %q", unity.ErrMissing, name)
	}
	if nested && u.apk != "" && strings.EqualFold(outer, u.apk) { // the APK open already
		e := zipEntry(u.apkZ, entry)
		if e == nil {
			return miss()
		}
		traceUnity(u.path, u.apk+"!"+e.Name)
		return u.file(u.apkF, u.apkSize, e, name, maxNested)
	}
	f := zipEntry(u.z, outer)
	if f == nil {
		return miss()
	}
	if !nested {
		traceUnity(u.path, f.Name)
		return u.file(u.f, u.size, f, name, maxNested)
	}
	r, n, err := u.file(u.f, u.size, f, f.Name, maxNested)
	if err != nil {
		return nil, 0, err
	}
	z, err := zip.NewReader(r, n)
	if err != nil {
		return nil, 0, fmt.Errorf("%s can't be read as a package: %w", f.Name, err)
	}
	e := zipEntry(z, entry)
	if e == nil {
		return miss()
	}
	traceUnity(u.path, f.Name+"!"+e.Name)
	return u.file(r, n, e, name, maxNested)
}

// unityTrace is, for each build being traced, by the zip's path as it
// is opened, or the data folder's of one in a folder, each file of it
// storyengine opens, by its name in the zip, or its path, with /, from
// the data folder: what slim keeps of it (slim.go).
var unityTrace = struct {
	sync.Mutex
	zips map[string]map[string]bool
}{zips: map[string]map[string]bool{}}

// traceUnity notes that the file name of the zip at path is opened, if
// that zip is traced.
func traceUnity(path, name string) {
	recordUnity(path, recordOpened, name) // for canvasGameOf's replay (unitylang.go)
	unityTrace.Lock()
	defer unityTrace.Unlock()
	if t := unityTrace.zips[path]; t != nil {
		t[name] = true
	}
}

// traceUnityFile notes that file, of the build in a folder whose data
// folder is data, is opened, if that build is traced.
func traceUnityFile(data, file string) {
	if rel, err := filepath.Rel(data, file); err == nil {
		traceUnity(data, filepath.ToSlash(rel))
	}
}

// tracedDirFS is the data folder data of a build in a folder, as fs
// reads it, each file opened noted as traceUnityFile does.
type tracedDirFS struct {
	data string
	fs   unity.FS
}

func (t tracedDirFS) Open(name string) (io.ReaderAt, int64, error) {
	r, n, err := t.fs.Open(name)
	if f, ok := r.(*os.File); ok && err == nil {
		traceUnityFile(t.data, f.Name())
	}
	return r, n, err
}

// traceUnityStart starts tracing the zip, or the data folder, at path; the stop it returns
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
// code's assemblies, or, for a build made with IL2CPP, its IL2CPP code.
type unityBuild struct {
	fs     unity.FS
	dlls   [][]byte
	closer io.Closer
	// il2cpp is the build's IL2CPP code, if its code is read and it has
	// no assemblies but IL2CPP metadata; nil else.
	il2cpp *il2cppCode
}

// il2cppCode is the code of a Unity build made with IL2CPP: its metadata,
// and its native library, binSize bytes in bin, by binName; or err, why
// they can't be read.
type il2cppCode struct {
	meta    []byte
	bin     io.ReaderAt
	binSize int64
	binName string
	closer  io.Closer
	err     error
}

// The files of a Unity build made with IL2CPP. Its metadata is in its
// data folder: Managed/Metadata in an Android package's, il2cpp_data/
// Metadata in a computer's. Its native library is outside it: for
// Android, in lib/ABI/ of the APK whose data folder is assets/bin/Data,
// or of the ABI's split beside it, config.ABI.apk or split_config.ABI.apk
// (the ABI's name with _ for -); for Linux, GameAssembly.so beside the
// data folder.
var il2cppMetadata = []string{"Managed/Metadata/global-metadata.dat", "il2cpp_data/Metadata/global-metadata.dat"}

const (
	il2cppAndroidData = "assets/bin/Data"
	il2cppAndroidLib  = "libil2cpp.so"
	il2cppLinuxLib    = "GameAssembly.so"
	il2cppWindowsLib  = "GameAssembly.dll"
)

// il2cppABIs are the Android ABIs whose IL2CPP code is read, the first
// found taken; il2cpp32ABIs are those of 32-bit code, which isn't.
var (
	il2cppABIs   = []string{"arm64-v8a", "x86_64"}
	il2cpp32ABIs = []string{"armeabi-v7a", "x86"}
	il2cppSplits = []string{"config.", "split_config."}
)

// il2cppFiles is where the IL2CPP code of the Unity build whose data
// folder is data is, has saying whether a file is there, by its path, with
// /, from where data is from: a zip's root, with APK!ENTRY for a file of
// an APK in the zip, or a folder's. meta is the metadata, by its name in
// the data folder; "" if there is none, and so no IL2CPP code. bin is the
// native library, by its path as has takes it: the first that is there,
// or, if none is, the first looked for. why, if not "", is why the code
// can't be read, as for a 32-bit build.
func il2cppFiles(data string, has func(name string) bool) (meta, bin, why string) {
	for _, m := range il2cppMetadata {
		if has(data + "/" + m) {
			meta = m
			break
		}
	}
	if meta == "" {
		return "", "", ""
	}
	// The suffixes are cut from data itself, their case ignored, not from
	// data lowered, whose length can differ from data's.
	if n := len(data) - len(il2cppAndroidData); n >= 0 && strings.EqualFold(data[n:], il2cppAndroidData) {
		if root := data[:n]; root == "" || strings.HasSuffix(root, "/") || strings.HasSuffix(root, "!") {
			bin, why = il2cppAndroid(root, has)
			return meta, bin, why
		}
	}
	if app := unityAppSuffix + "/" + unityAppData; len(data) >= len(app) && strings.EqualFold(data[len(data)-len(app):], app) {
		return meta, "", "its IL2CPP code is for macOS, which storyengine can't read"
	}
	beside := func(name string) string {
		if dir := path.Dir(data); dir != "." {
			return dir + "/" + name
		}
		return name
	}
	switch {
	case has(beside(il2cppLinuxLib)):
		return meta, beside(il2cppLinuxLib), ""
	case has(beside(il2cppWindowsLib)):
		return meta, "", "its IL2CPP code is for Windows, which storyengine can't read"
	}
	return meta, beside(il2cppLinuxLib), ""
}

// il2cppAndroid is the native library of the Android build at root, ""
// for a zip's root, else the folder with / or APK with ! that holds
// assets/bin/Data, with the reason, if any, its code is not read, as
// il2cppFiles gives them.
func il2cppAndroid(root string, has func(name string) bool) (bin, why string) {
	lib := func(abi string) string { return "lib/" + abi + "/" + il2cppAndroidLib }
	apk, split := strings.CutSuffix(root, "!")
	splits := ""
	if dir := path.Dir(apk); split && dir != "." {
		splits = dir + "/"
	}
	find := func(abis []string) string {
		for _, abi := range abis {
			if has(root + lib(abi)) {
				return root + lib(abi)
			}
			if !split {
				continue
			}
			for _, pre := range il2cppSplits {
				if s := splits + pre + strings.ReplaceAll(abi, "-", "_") + ".apk"; has(s) {
					return s + "!" + lib(abi)
				}
			}
		}
		return ""
	}
	if bin := find(il2cppABIs); bin != "" {
		return bin, ""
	}
	if find(il2cpp32ABIs) != "" {
		return "", "a 32-bit IL2CPP build, which storyengine can't read"
	}
	return root + lib(il2cppABIs[0]), ""
}

// openIL2CPP opens the IL2CPP code of the build whose data folder, as
// il2cppFiles takes it, is data, and whose files are in fs: the metadata
// by its name there, the library with open; nil if it has none.
func openIL2CPP(fs unity.FS, data string, has func(string) bool, open func(name string) (io.ReaderAt, int64, io.Closer, error)) *il2cppCode {
	meta, bin, why := il2cppFiles(data, has)
	switch {
	case meta == "":
		return nil
	case why != "":
		return &il2cppCode{err: errors.New(why)}
	}
	r, n, err := fs.Open(meta)
	if err != nil {
		return &il2cppCode{err: err}
	}
	if c, ok := r.(io.Closer); ok {
		defer c.Close()
	}
	if n < 0 || uint64(n) > maxNested {
		return &il2cppCode{err: fmt.Errorf("its IL2CPP metadata is over %d MB", maxNested>>20)}
	}
	mb := make([]byte, n)
	if _, err := r.ReadAt(mb, 0); err != nil && !(errors.Is(err, io.EOF) && n == 0) {
		return &il2cppCode{err: err}
	}
	br, bn, closer, err := open(bin)
	if err != nil {
		return &il2cppCode{err: err}
	}
	return &il2cppCode{meta: mb, bin: br, binSize: bn, binName: bin, closer: closer}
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
		if apk, in, nested := strings.Cut(dir, "!"); nested {
			shared, err := openSplitData(zipPath, apk)
			if err != nil {
				f.Close()
				return nil, err
			}
			a := shared.apk
			u.apk, u.apkF, u.apkSize, u.apkZ, u.dir = a.name, a.r, a.size, a.z, in
			b.closer = closeBoth{f, releaser{shared}}
		}
		inner, _, _ := u.data()
		var files []*zip.File
		if code {
			codeUnity(zipPath, dir)
			for _, e := range inner.File {
				if isUnityCode(u.dir, e.Name) {
					files = append(files, e)
				}
			}
		}
		keep := unityCodeKept(len(files), func(i int) (string, uint64) { return path.Base(files[i].Name), 0 })
		for i, e := range files {
			if !keep[i] {
				continue
			}
			traceUnity(zipPath, u.named(e.Name))
			if dll, err := u.read(e); err == nil { // code that can't be read is left out
				b.dlls = append(b.dlls, dll)
			}
		}
		if code && len(b.dlls) == 0 {
			b.il2cpp = openIL2CPP(u, dir, u.has, func(name string) (io.ReaderAt, int64, io.Closer, error) {
				r, n, err := u.openRoot(name)
				return r, n, nil, err
			})
		}
		return b, nil
	}
	b := &unityBuild{fs: tracedDirFS{data, unity.DirFS(data)}}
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
			file := filepath.Join(code, st.Name())
			traceUnityFile(data, file)
			if dll, err := os.ReadFile(file); err == nil {
				b.dlls = append(b.dlls, dll)
			}
		}
	}
	if code && len(b.dlls) == 0 {
		b.il2cpp = openIL2CPP(b.fs, filepath.ToSlash(data), dirHas(data), func(name string) (io.ReaderAt, int64, io.Closer, error) {
			file := filepath.FromSlash(name)
			f, err := os.Open(file)
			if err != nil {
				return nil, 0, nil, fmt.Errorf("%w: %q", unity.ErrMissing, filepath.Base(file))
			}
			st, err := f.Stat()
			if err != nil {
				f.Close()
				return nil, 0, nil, err
			}
			traceUnityFile(data, file)
			return f, st.Size(), f, nil
		})
	}
	return b, nil
}

// openSplitData is the shared files (sharedFiles) of the zip of split
// APKs at zipPath, held, whose APK with the game's assets is apk, and
// which holds a build's data folder: that APK is inflated once, into a
// file, not into memory, and its stored files are read where they are.
func openSplitData(zipPath, apk string) (*pkgFiles, error) {
	shared, err := sharedFiles(zipPath)
	if err != nil {
		return nil, err
	}
	if shared.apk == nil || !strings.EqualFold(shared.apk.name, apk) {
		shared.release()
		return nil, fmt.Errorf("%w: %q", unity.ErrMissing, apk)
	}
	return shared, nil
}

// releaser closes by releasing the shared files it holds.
type releaser struct{ p *pkgFiles }

func (r releaser) Close() error {
	r.p.release()
	return nil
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

// dirHas is has of il2cppFiles for the build in a folder whose data
// folder is data: a file in it is found as unity.DirFS finds it, its
// case ignored, any other by its path.
func dirHas(data string) func(name string) bool {
	return func(name string) bool {
		if rest, ok := strings.CutPrefix(name, filepath.ToSlash(data)+"/"); ok {
			r, _, err := unity.DirFS(data).Open(rest)
			if c, ok := r.(io.Closer); ok {
				c.Close()
			}
			return err == nil
		}
		st, err := os.Stat(filepath.FromSlash(name))
		return err == nil && st.Mode().IsRegular()
	}
}

// Close closes the build's files.
func (b *unityBuild) Close() {
	if b.closer != nil {
		b.closer.Close()
	}
	if b.il2cpp != nil && b.il2cpp.closer != nil {
		b.il2cpp.closer.Close()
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
	code := map[*clr.Assembly][]byte{} // each assembly's bytes, for a chat game's (unitychat.go)
	bad := 0
	for _, b := range ub.dlls {
		a, err := clr.Read(b)
		switch {
		case errors.Is(err, clr.ErrNotManaged):
		case err != nil:
			bad++
		default:
			d.Add(a)
			code[a] = b
		}
	}
	if len(d.Assemblies()) == 0 {
		return readUnityIL2CPP(v, ub)
	}
	b, err := unity.OpenBuild(ub.fs)
	if err != nil {
		return nil, err
	}
	defer b.Close()
	// SceneCanvas graphs are looked for only where the Fungus and chat
	// readers both fail, so a build read today keeps its story.
	orCanvas := func(err error) (*story.Story, error) {
		if isUnityCanvas(ub) {
			return readUnityCanvas(v, ub, b, layout.CLR(&d))
		}
		return nil, err
	}
	g, err := fungus.Read(b, layout.CLR(&d), &d)
	if err != nil || !hasFlowchart(g) {
		if c, cerr := unityChatIn(&d, code); cerr == nil { // a chat game whose story is its code (unitychat.go)
			if err := v.fix.refuse(errNoKeys); err != nil {
				return nil, err
			}
			return readUnityChat(v, c, b)
		}
	}
	if err != nil {
		return orCanvas(err)
	}
	opts, derived := unityRules(&d, g)
	opts.PictureName = unityPictureName
	opts.ViewPictureName = unityViewPictureName
	st, err := parseFungus(g, v.title, opts, v.fix)
	if err != nil {
		return orCanvas(err)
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
		st.Picture = &story.Picture{Open: func(name string) ([]byte, error) { return unityPicture(data, name) }, Slow: true}
	}
	st.Derived = append(st.Derived, derived...)
	return st, nil
}

// isUnityCanvas reports whether the build ub holds SceneCanvas graphs
// (scenecanvas.Is). The probe opens files no Fungus read opens, so a
// file absent from the zip is not passed to missUnity: slim copies of
// Fungus builds drop such files on purpose.
func isUnityCanvas(ub *unityBuild) bool {
	fs := ub.fs
	if u, ok := fs.(*unityZipFS); ok {
		fs = unmissedFS{u}
	}
	b, err := unity.OpenBuild(fs)
	if err != nil {
		return false
	}
	defer b.Close()
	return scenecanvas.Is(b)
}

// unmissedFS is the data folder of a zipped build as u opens it, but
// noting no file missed.
type unmissedFS struct{ u *unityZipFS }

func (m unmissedFS) Open(name string) (io.ReaderAt, int64, error) {
	if m.u.entry(name) == nil {
		return nil, 0, fmt.Errorf("%w: %q", unity.ErrMissing, name)
	}
	return m.u.Open(name)
}

// readUnityIL2CPP reads the story of the Unity build ub, opened for v,
// that has no .NET code: by its IL2CPP code, if it has that. Its classes
// are laid out from that code; the Fungus and chat readers need .NET
// code, so only its SceneCanvas graphs are read.
func readUnityIL2CPP(v variant, ub *unityBuild) (*story.Story, error) {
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
	return readUnityCanvas(v, ub, b, layout.IL2CPP(im))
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

func sum(m map[string]int) int {
	n := 0
	for _, v := range m {
		n += v
	}
	return n
}

// unityTitle titles st, the story of v, a Unity build's, as an app's
// stories are titled (readInk): by the name its Android manifest gives
// the app, in the story's language where it has one; a build with no
// manifest, or none that can be read, keeps the title its variant has,
// the product name of its data folder, or the name it was found by.
func unityTitle(v variant, st *story.Story) {
	if label := unityApp(v.unity).label(v.id); label != "" {
		st.Title = label
		st.Derived = append(st.Derived, "derived title: the app's name, from its manifest, in the story's language where it has one")
	}
}

// unityAndroidData is where an Android package keeps a Unity build's
// data folder, from the package's root.
const unityAndroidData = "assets/bin/Data"

// unityApp is the Android package that holds the Unity build whose data
// folder is data, as v.unity has it, its files read from the package's
// root: nil if the data folder isn't where an Android package keeps it.
// Only its manifest and resource table are read (label), through the
// build's files, so that slim keeps them.
func unityApp(data string) *pkgApp {
	_, dir, inZip := strings.Cut(data, "!")
	if !inZip {
		dir = filepath.ToSlash(data)
	}
	apk, dir, nested := strings.Cut(dir, "!")
	if !nested {
		dir, apk = apk, ""
	}
	if !strings.EqualFold(path.Base(path.Dir(path.Dir(dir))), "assets") || !strings.EqualFold(path.Base(path.Dir(dir)), "bin") || !strings.EqualFold(path.Base(dir), "Data") {
		return nil
	}
	root := path.Dir(path.Dir(path.Dir(dir)))
	if root == "." {
		root = ""
	}
	if root != "" && !strings.HasSuffix(root, "/") {
		root += "/"
	}
	if !inZip {
		return &pkgApp{open: func(name string, limit uint64) ([]byte, error) {
			return readFileUpTo(filepath.FromSlash(root+name), limit)
		}}
	}
	return &pkgApp{open: func(name string, limit uint64) ([]byte, error) {
		ub, err := openUnity(data, false)
		if err != nil {
			return nil, err
		}
		defer ub.Close()
		u, ok := ub.fs.(*unityZipFS)
		if !ok {
			return nil, fmt.Errorf("%w: %q", unity.ErrMissing, name)
		}
		name = root + name
		if apk != "" {
			name = apk + "!" + name
		}
		if !u.has(name) { // not noted as missed: a build need not be an app's
			return nil, fmt.Errorf("%w: %q", unity.ErrMissing, name)
		}
		r, n, err := u.openRoot(name)
		if err != nil {
			return nil, err
		}
		if c, ok := r.(io.Closer); ok {
			defer c.Close()
		}
		if n < 0 || uint64(n) > limit {
			return nil, fmt.Errorf("%s is over %d MB", name, limit>>20)
		}
		b := make([]byte, n)
		if _, err := r.ReadAt(b, 0); err != nil && !(errors.Is(err, io.EOF) && n == 0) {
			return nil, err
		}
		return b, nil
	}}
}

// readFileUpTo reads the file at name, if it is no more than limit bytes.
func readFileUpTo(name string, limit uint64) ([]byte, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, int64(limit)+1))
	if err != nil {
		return nil, err
	}
	if uint64(len(b)) > limit {
		return nil, fmt.Errorf("%s is over %d MB", filepath.Base(name), limit>>20)
	}
	return b, nil
}
