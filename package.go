package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/robdevops/storyengine/internal/axml"
)

// A game package is an Android app as its store ships it: a zip of split
// APKs (base.apk and config.*.apk, also as .xapk, .apks or .apkm), one
// .apk, or the app unpacked, a folder with assets/ in it. Its story files
// are in assets/, and are read as if they had been copied into the
// folder: see scanFolder. A zip of a Unity build is a package too, read
// as unity.go says.

// The most a package's entries may hold, uncompressed: a nested APK, or
// its story files in all, and a story file.
var maxNested, maxEntry uint64 = 256 << 20, 64 << 20

// maxManifest is the most a package's AndroidManifest.xml may hold.
const maxManifest = 4 << 20

// isPackage reports whether a file's name is a game package's, not a
// split APK's config or a hidden file's, like a macOS ._game.zip.
func isPackage(name string) bool {
	lower := strings.ToLower(filepath.Base(name))
	if strings.HasPrefix(lower, ".") {
		return false
	}
	switch filepath.Ext(lower) {
	case ".zip", ".xapk", ".apks", ".apkm":
		return true
	case ".apk":
		return !isSplitConfig(lower)
	}
	return false
}

// isSplitConfig reports whether an .apk's name is a split APK's config,
// config.XX.apk, one with no assets of the game's.
func isSplitConfig(name string) bool {
	lower := strings.ToLower(filepath.Base(name))
	return (strings.HasPrefix(lower, "config.") || strings.HasPrefix(lower, "split_config.")) && strings.Count(lower, ".") > 1
}

// isStoryAsset reports whether a file of a package's assets/ may be a
// story's: a Twee file, a waypoints, categories or strings file, or an
// Android strings file, strings_XX.xml.
func isStoryAsset(name string) bool {
	lower := strings.ToLower(name)
	for _, pre := range []string{"waypoints_", "categories_", "strings_"} {
		if strings.HasPrefix(lower, pre) && strings.HasSuffix(lower, ".json") {
			return true
		}
	}
	return strings.HasPrefix(lower, "strings_") && strings.HasSuffix(lower, ".xml") || isTwee(name) || lower == engineFile || lower == stylesFile
}

// isGraphAsset reports whether a file at path in a package's assets/,
// in a folder of it, may be a node-graph story's (story/nge.go): a .nge
// file, an interface strings table, Localization.xml, or the engine's
// settings, game.cfg, which name the folders of its languages; at most
// four folders deep.
func isGraphAsset(path string) bool {
	if !strings.Contains(path, "/") || strings.Count(path, "/") > 4 || strings.HasSuffix(path, "/") {
		return false
	}
	base := strings.ToLower(path[strings.LastIndex(path, "/")+1:])
	return strings.HasSuffix(base, graphExt) && len(base) > len(graphExt) || base == sheetFile || base == graphConfig
}

// readsAsset reports whether readPackage reads the file at path in a
// package's assets/: a story file at its top, or a node-graph story's.
func readsAsset(path string) bool {
	return path != "" && (!strings.Contains(path, "/") && isStoryAsset(path) || isGraphAsset(path))
}

// isDex reports whether a file at the top of an APK is its code,
// classes.dex, classes2.dex….
func isDex(name string) bool {
	lower := strings.ToLower(name)
	return strings.HasPrefix(lower, "classes") && strings.HasSuffix(lower, ".dex") && !strings.Contains(lower, "/")
}

// packagesIn is the game packages in a folder, in the order they are
// tried: its assets/ folder, its base.apk, then its package files by name.
func packagesIn(dir string, entries []os.DirEntry) []string {
	var pkgs []string
	for _, e := range entries {
		if !e.IsDir() && isPackage(e.Name()) {
			pkgs = append(pkgs, filepath.Join(dir, e.Name()))
		}
	}
	if i := slices.IndexFunc(pkgs, func(p string) bool { return strings.EqualFold(filepath.Base(p), "base.apk") }); i > 0 {
		pkgs[0], pkgs[i] = pkgs[i], pkgs[0]
	}
	if st, err := os.Stat(filepath.Join(dir, "assets")); err == nil && st.IsDir() {
		pkgs = slices.Insert(pkgs, 0, filepath.Join(dir, "assets"))
	}
	return pkgs
}

// scanPackage is the variants of the story in the package at pkg, named
// name, as scanFolder gives them, with addOn finding each one's add-on,
// and notes on what it leaves out; their app has its package id. A .txt
// file in it with no passage line is left out without a note: packages
// ship such files.
func scanPackage(pkg, name string, addOn func(stem, id string) string) ([]variant, []string) {
	vs, notes, meta := packageStories(pkg, name, addOn)
	return vs, append(notes, fixNotes(pkg, meta, vs)...) // a Unity build's fix file has nothing to correct in it
}

// packageStories is scanPackage without the package's fix files, and
// the app's id and version (none for a Unity build).
func packageStories(pkg, name string, addOn func(stem, id string) string) ([]variant, []string, appMeta) {
	if st, err := os.Stat(pkg); err == nil && !st.IsDir() {
		if data := unityZipData(pkg); data != "" { // a Unity build (unity.go)
			return []variant{unityVariant(pkg+"!"+data, name, addOn)}, nil, appMeta{}
		}
	}
	dir, byPath := pkg, map[string][]byte{} // an unpacked app's assets/ is read from disk
	var names []string
	app := &pkgApp{}
	var meta appMeta // the app's id and version, to look its fixes up by (remote.go)
	if st, err := os.Stat(pkg); err == nil && st.IsDir() {
		entries, _ := os.ReadDir(pkg)
		for _, e := range entries {
			if !e.IsDir() && isStoryAsset(e.Name()) {
				names = append(names, e.Name())
			}
		}
		filepath.WalkDir(pkg, func(p string, d os.DirEntry, err error) error { // a node-graph story's, in folders
			rel, rerr := filepath.Rel(pkg, p)
			rel = filepath.ToSlash(rel)
			switch {
			case err != nil || rerr != nil:
			case d.IsDir() && rel != "." && strings.Count(rel, "/") >= 4:
				return filepath.SkipDir
			case d.Type().IsRegular() && isGraphAsset(rel):
				names = append(names, rel)
			}
			return nil
		})
		app.open = func(name string, limit uint64) ([]byte, error) { // beside assets/
			p := filepath.Join(filepath.Dir(pkg), filepath.FromSlash(name))
			if st, err := os.Stat(p); err != nil || !st.Mode().IsRegular() || uint64(st.Size()) > limit {
				return nil, fmt.Errorf("%s: no file within the limit", name)
			}
			return os.ReadFile(p)
		}
		app.list = func(prefix string, limit uint64) [][]byte { return readDirFiles(filepath.Dir(pkg), prefix, limit) }
		app.files = func() *appFiles { return openAppFiles("", filepath.Dir(pkg)) }
		if remote != nil { // its manifest, beside assets/, read only to look its fixes up
			if b, err := app.open("AndroidManifest.xml", maxManifest); err == nil {
				meta = manifestMeta(b)
			}
		}
		var total uint64 // its code, beside assets/, for a Twee story or an engine.js app's only
		if entries, _ = os.ReadDir(filepath.Dir(pkg)); !hasCode(names) {
			entries = nil
		}
		for _, e := range entries {
			if st, err := e.Info(); err == nil && isDex(e.Name()) && st.Mode().IsRegular() && uint64(st.Size()) <= maxEntry {
				if total += uint64(st.Size()); total > maxNested {
					break
				}
				if b, err := os.ReadFile(filepath.Join(filepath.Dir(pkg), e.Name())); err == nil {
					app.dex = append(app.dex, b)
				}
			}
		}
	} else {
		files, dexes, m, err := readPackage(pkg)
		if err != nil {
			return nil, []string{fmt.Sprintf("%s: %v", pkg, err)}, appMeta{}
		}
		meta = m
		dir = filepath.Join(pkg, "assets")
		for n, b := range files {
			byPath[filepath.Join(dir, n)] = b
		}
		names, app.dex, app.id = slices.Sorted(maps.Keys(files)), dexes, m.id
		app.open = func(name string, limit uint64) ([]byte, error) { return readAppFile(pkg, name, limit) }
		app.list = func(prefix string, limit uint64) [][]byte { return readAppFiles(pkg, prefix, limit) }
		app.files = func() *appFiles { return openAppFiles(pkg, "") }
	}
	vs, notes := scanFiles(dir, name, names, byPath, addOn)
	ref := &pkgRef{} // the English variant, else the first with a language: a no-language one is a story of its own
	for i := range vs {
		vs[i].app, vs[i].ref = app, ref
		if code, ok := langOf(vs[i].id); ok && (ref.v.id == "" || code == "en") {
			ref.v = vs[i]
		}
	}
	if len(vs) == 0 {
		notes = append(notes, pkg+": no story files in its assets/")
	}
	return vs, notes, meta
}

// readPackage reads, by name, each story file directly in assets/ of the
// zip at path, or, if it has no assets/, of the APK in it: base.apk, a
// bundle's splits/base-master.apk, or its only other .apk but a config's;
// and, if it has a Twee story or an engine.js (hasCode), that zip's or APK's code, its classes*.dex
// files, as many as are within the limits, apart from the story's; and
// the app's package id and version, from that zip's or APK's
// AndroidManifest.xml, none if it has none that can be read.
func readPackage(path string) (map[string][]byte, [][]byte, appMeta, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return nil, nil, appMeta{}, fmt.Errorf("can't be read as a package: %w", err)
	}
	defer zr.Close()
	z, in, err := assetZip(&zr.Reader)
	if err != nil {
		return nil, nil, appMeta{}, err
	}
	out := map[string][]byte{}
	var dexes [][]byte
	var total uint64
	for _, f := range z.File {
		name, ok := strings.CutPrefix(f.Name, "assets/")
		if !ok || !readsAsset(name) {
			continue
		}
		if total += f.UncompressedSize64; total > maxNested {
			return nil, nil, appMeta{}, fmt.Errorf("%sits story files are over %d MB in all", in, maxNested>>20)
		}
		if out[name], err = readEntry(f, maxEntry); err != nil {
			return nil, nil, appMeta{}, fmt.Errorf("%s%w", in, err)
		}
	}
	var app appMeta
	if b := manifestOf(z); b != nil {
		app = manifestMeta(b)
	}
	if !hasCode(slices.Collect(maps.Keys(out))) {
		return out, nil, app, nil
	}
	total = 0
	for _, f := range z.File {
		if !isDex(f.Name) || f.UncompressedSize64 > maxEntry {
			continue
		}
		if total += f.UncompressedSize64; total > maxNested {
			break
		}
		if b, err := readEntry(f, maxEntry); err == nil { // code that can't be read is left out
			dexes = append(dexes, b)
		}
	}
	return out, dexes, app, nil
}

// hasCode reports whether a package's story files, names, are those of
// a story whose app's code is read: a Twee story's, or a waypoints
// story's with an engine.js, whose app may show a header (statusrule.go).
func hasCode(names []string) bool {
	return slices.ContainsFunc(names, isTwee) || slices.ContainsFunc(names, func(n string) bool { return strings.EqualFold(n, engineFile) })
}

// readAppFiles reads each file of the app in the package at path whose
// path in it starts with prefix, as readPackage reads its assets, in the
// zip's order: no more than limit bytes in all.
func readAppFiles(path, prefix string, limit uint64) [][]byte {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return nil
	}
	defer zr.Close()
	z, _, err := assetZip(&zr.Reader)
	if err != nil {
		return nil
	}
	var out [][]byte
	var total uint64
	for _, f := range z.File {
		if !strings.HasPrefix(f.Name, prefix) || strings.HasSuffix(f.Name, "/") {
			continue
		}
		if total += f.UncompressedSize64; total > limit {
			break
		}
		if b, err := readEntry(f, limit); err == nil {
			out = append(out, b)
		}
	}
	return out
}

// readDirFiles is readAppFiles for an app unpacked in dir.
func readDirFiles(dir, prefix string, limit uint64) [][]byte {
	var out [][]byte
	var total uint64
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		rel, rerr := filepath.Rel(dir, p)
		if err != nil || rerr != nil || d.IsDir() || !strings.HasPrefix(filepath.ToSlash(rel), prefix) {
			if d != nil && d.IsDir() && p != dir && !strings.HasPrefix(prefix, filepath.ToSlash(rel)) && !strings.HasPrefix(filepath.ToSlash(rel), prefix) {
				return filepath.SkipDir
			}
			return nil
		}
		st, err := d.Info()
		if err != nil || !st.Mode().IsRegular() {
			return nil
		}
		if total += uint64(st.Size()); total > limit {
			return filepath.SkipAll
		}
		if b, err := os.ReadFile(p); err == nil {
			out = append(out, b)
		}
		return nil
	})
	return out
}

// readAppFile reads the file name of the app in the package at path, as
// readPackage reads its assets: at most limit bytes.
func readAppFile(path, name string, limit uint64) ([]byte, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	z, in, err := assetZip(&zr.Reader)
	if err != nil {
		return nil, err
	}
	for _, f := range z.File {
		if f.Name == name {
			b, err := readEntry(f, limit)
			if err != nil {
				return nil, fmt.Errorf("%s%w", in, err)
			}
			return b, nil
		}
	}
	return nil, fmt.Errorf("%sno %s in it", in, name)
}

// assetZip is z, or, if it has no assets/, the APK in it (mainAPK),
// read, and what an error about that APK starts with.
func assetZip(z *zip.Reader) (*zip.Reader, string, error) {
	if slices.ContainsFunc(z.File, func(f *zip.File) bool { return strings.HasPrefix(f.Name, "assets/") }) {
		return z, "", nil
	}
	apk := mainAPK(z)
	if apk == nil {
		return nil, "", errors.New("no assets/ in it, and no base.apk or other .apk with one")
	}
	b, err := readEntry(apk, maxNested)
	if err != nil {
		return nil, "", err
	}
	in := apk.Name + ": "
	if z, err = zip.NewReader(bytes.NewReader(b), int64(len(b))); err != nil {
		return nil, "", fmt.Errorf("%scan't be read as a package: %w", in, err)
	}
	return z, in, nil
}

// manifestApp is the app's package id in z's AndroidManifest.xml, ""
// if it has none that can be read.
func manifestApp(z *zip.Reader) string {
	app, _ := axml.Package(manifestOf(z))
	return app
}

// manifestOf is z's AndroidManifest.xml, nil if it has none that can be
// read.
func manifestOf(z *zip.Reader) []byte {
	i := slices.IndexFunc(z.File, func(f *zip.File) bool { return f.Name == "AndroidManifest.xml" })
	if i < 0 {
		return nil
	}
	b, err := readEntry(z.File[i], maxManifest)
	if err != nil {
		return nil
	}
	return b
}

// appMeta is an app's package id and version, as its manifest gives
// them: its versionName and its versionCode, the build.
type appMeta struct{ id, version, build string }

// manifestMeta is the app's id and version in the binary manifest b,
// none if it has no id.
func manifestMeta(b []byte) appMeta {
	id, err := axml.Package(b)
	if err != nil {
		return appMeta{}
	}
	name, code, _ := axml.Version(b)
	return appMeta{id: id, version: name, build: code}
}

// readApp is the app's package id of the package file at path, as
// readPackage gives it, without reading its story files.
func readApp(path string) string {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return ""
	}
	defer zr.Close()
	z, _, err := assetZip(&zr.Reader)
	if err != nil {
		return ""
	}
	return manifestApp(z)
}

// mainAPK is the APK in a zip of split APKs with the game's assets:
// base.apk or splits/base-master.apk, else its only .apk at the top but a
// config's.
func mainAPK(z *zip.Reader) *zip.File {
	var apks []*zip.File
	for _, f := range z.File {
		if strings.EqualFold(f.Name, "base.apk") || strings.EqualFold(f.Name, "splits/base-master.apk") {
			return f
		}
		if !strings.Contains(f.Name, "/") && strings.EqualFold(filepath.Ext(f.Name), ".apk") && !isSplitConfig(f.Name) {
			apks = append(apks, f)
		}
	}
	if len(apks) != 1 {
		return nil
	}
	return apks[0]
}

// readEntry is the zip entry f, if it holds at most limit bytes. Reading
// it to the end checks its size and checksum.
func readEntry(f *zip.File, limit uint64) ([]byte, error) {
	if f.UncompressedSize64 > limit {
		return nil, fmt.Errorf("%s is %d MB, over the %d MB limit", f.Name, (f.UncompressedSize64+1<<20-1)>>20, limit>>20)
	}
	r, err := f.Open()
	if errors.Is(err, zip.ErrAlgorithm) {
		return nil, fmt.Errorf("%s: unsupported compression method %d", f.Name, f.Method)
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", f.Name, err)
	}
	defer r.Close()
	b, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", f.Name, err)
	}
	return b, nil
}

// open opens the file at path of a variant: from its package if it is
// one of the package's, else from the folder.
func (v variant) open(path string) (io.ReadCloser, error) {
	if b, ok := v.fix.file(path); ok { // with its fix file's fixes in it (fix.go)
		return io.NopCloser(bytes.NewReader(b)), nil
	}
	if b, ok := v.pkg[path]; ok {
		return io.NopCloser(bytes.NewReader(b)), nil
	}
	return os.Open(path)
}

// packageVariants is the variants of the folder story at path, and notes
// on what it leaves out; for a package file, those of the folder it is
// in that are read from it, or the note on why it is not read; in the
// stories folder itself, its own (droppedVariants).
func packageVariants(path string) ([]variant, []string) {
	path = filepath.Clean(path)
	if st, err := os.Stat(path); err != nil || st.IsDir() {
		return scanFolder(path)
	}
	if dir := filepath.Dir(path); isStoriesFolder(dir) {
		return droppedVariants(dir, path)
	}
	vs, notes := scanFolder(filepath.Dir(path))
	in := filepath.Join(path, "assets") + string(filepath.Separator)
	vs = slices.DeleteFunc(vs, func(v variant) bool { return !strings.HasPrefix(v.file(), in) && !strings.HasPrefix(v.unity, path+"!") })
	notes = slices.DeleteFunc(notes, func(n string) bool { return !strings.HasPrefix(n, path+": ") && !strings.HasPrefix(n, in) })
	return vs, notes
}

// appFiles is an app's files, open: those of its APK and, for a zip of
// split APKs, of each of its other APKs after it (a split's config of a
// language or a density, whose pictures its resources.arsc names), each
// read once; or those of an app unpacked in a folder.
type appFiles struct {
	dir    string
	zips   []*zip.Reader
	closer io.Closer
}

// openAppFiles opens the files of the app in the package at path, or
// unpacked in folder dir if dir isn't "".
func openAppFiles(path, dir string) *appFiles {
	if dir != "" {
		return &appFiles{dir: dir}
	}
	zr, err := zip.OpenReader(path)
	if err != nil {
		return &appFiles{}
	}
	a := &appFiles{closer: zr}
	if slices.ContainsFunc(zr.File, func(f *zip.File) bool { return strings.HasPrefix(f.Name, "assets/") }) {
		a.zips = []*zip.Reader{&zr.Reader} // an APK itself
		return a
	}
	main := mainAPK(&zr.Reader)
	apks := []*zip.File{}
	if main != nil {
		apks = append(apks, main)
	}
	for _, f := range zr.File {
		if f != main && !strings.Contains(f.Name, "/") && strings.EqualFold(filepath.Ext(f.Name), ".apk") {
			apks = append(apks, f)
		}
	}
	var total uint64
	for _, f := range apks {
		if total += f.UncompressedSize64; total > maxNested {
			break
		}
		b, err := readEntry(f, maxNested)
		if err != nil {
			continue
		}
		if z, err := zip.NewReader(bytes.NewReader(b), int64(len(b))); err == nil {
			a.zips = append(a.zips, z)
		}
	}
	return a
}

// read reads the app's file name, from the first APK that has it: at
// most limit bytes.
func (a *appFiles) read(name string, limit uint64) ([]byte, error) {
	if a.dir != "" {
		p := filepath.Join(a.dir, filepath.FromSlash(name))
		if !filepath.IsLocal(filepath.FromSlash(name)) {
			return nil, fmt.Errorf("%s: not a file of the app", name)
		}
		if st, err := os.Stat(p); err != nil || !st.Mode().IsRegular() || uint64(st.Size()) > limit {
			return nil, fmt.Errorf("%s: no file within the limit", name)
		}
		return os.ReadFile(p)
	}
	for _, z := range a.zips {
		for _, f := range z.File {
			if f.Name == name {
				return readEntry(f, limit)
			}
		}
	}
	return nil, fmt.Errorf("no %s in it", name)
}

// tables is the resources.arsc of each of the app's APKs, its own first.
func (a *appFiles) tables() [][]byte {
	if a.dir != "" {
		if b, err := a.read("resources.arsc", maxTable); err == nil {
			return [][]byte{b}
		}
		return nil
	}
	var out [][]byte
	for _, z := range a.zips {
		for _, f := range z.File {
			if f.Name == "resources.arsc" {
				if b, err := readEntry(f, maxTable); err == nil {
					out = append(out, b)
				}
			}
		}
	}
	return out
}

// Close closes the package's file.
func (a *appFiles) Close() {
	if a.closer != nil {
		a.closer.Close()
	}
}
