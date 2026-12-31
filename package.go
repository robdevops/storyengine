package main

import (
	"archive/zip"
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/robdevops/storyengine/internal/axml"
)

// A game package is an Android app as its store ships it: a zip of split
// APKs (base.apk and config.*.apk, also as .xapk, .apks or .apkm), one
// .apk, or a slim copy of one (slim.go); or an iPhone app, an .ipa, seen as
// an APK (ipa.go). Its story files are in assets/, and are read from there:
// see scanFolder. A zip of a Unity build is a
// package too, read as unity.go says. An app unpacked into a folder, with
// assets/ in it, is no package.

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
	case ".zip", ".xapk", ".apks", ".apkm", ipaExt:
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
// tried: its base.apk, then its package files by name.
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
	return pkgs
}

// scanPackage is the variants of the story in the package at pkg, named
// name, as scanFolder gives them, and notes on what it leaves out; their
// app has its package id. A .txt file in it with no passage line is left
// out without a note: packages ship such files.
func scanPackage(pkg, name string, report ...func(error)) ([]variant, []string) {
	if vs, notes := scanStoryZip(pkg, name); len(vs) > 0 || len(notes) > 0 { // an author's
		return vs, notes
	}
	vs, notes, meta := packageStories(pkg, name, report...)
	for i := range vs {
		vs[i].archive = pkg
	}
	vs, more := fixNotes(pkg, meta, vs)
	notes = append(notes, more...) // a Unity build's fix file has nothing to correct in it
	if n := slimStaleNote(pkg); n != "" {
		notes = append(notes, n)
	}
	if len(vs) == 0 { // a copy with stories is judged as they are read (slimCopyCheck)
		if l, ok := slimListOf(pkg); ok {
			if n := slimLeftOutNote(pkg, slimLeftOut(pkg, l, nil, nil, unityWatch{})); n != "" {
				notes = append(notes, n)
			}
		}
	}
	return vs, notes
}

// packageStories is scanPackage without the package's fix files, and
// the app's id and version (none for a Unity build). A refused package
// is not read (refusal).
func packageStories(pkg, name string, report ...func(error)) ([]variant, []string, appMeta) {
	if why := refusal(pkg); why != "" {
		return nil, []string{pkg + ": " + why}, appMeta{}
	}
	if data := unityZipData(pkg); data != "" { // a Unity build (unity.go)
		return unityVariants(pkg+"!"+data, name), nil, appMeta{}
	}
	byPath, app := map[string][]byte{}, &pkgApp{}
	files, readDex, meta, ink, err := readPackageInk(pkg)
	if err != nil {
		reportStoryError(err, report)
		return nil, []string{fmt.Sprintf("%s: %v", pkg, err)}, appMeta{}
	}
	dir := filepath.Join(pkg, "assets")
	for n, b := range files {
		byPath[filepath.Join(dir, n)] = b
	}
	names := slices.Sorted(maps.Keys(files))
	app.id, app.iphone = meta.id, meta.platform == iosPlatform
	app.readDex = readDex // a top-level APK's not inflated here: a story cache hit seldom runs the dex
	app.open = func(name string, limit uint64) ([]byte, error) { return readAppFile(pkg, name, limit) }
	if app.iphone {
		app.open = ipaOpener(app.open)
	}
	app.list = func(prefix string, limit uint64) [][]byte { return readAppFiles(pkg, prefix, limit) }
	app.files = func() *appFiles { return openAppFiles(pkg) }
	vs, notes := scanFiles(dir, name, names, byPath, ink)
	app.noScreens = !slices.ContainsFunc(vs, func(v variant) bool { return v.readerEngine() == tweeEngine })
	if len(vs) > 0 && vs[0].readerEngine() == inkEngine { // a compiled-ink story's app is read through its shared files, its APK inflated once
		app.open = sharedReader(pkg)
	}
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
	out, readDex, app, _, err := readPackageInk(path)
	var dexes [][]byte
	if err == nil && readDex != nil {
		dexes = readDex()
	}
	return out, dexes, app, err
}

// readPackageInk is readPackage, with the compiled-ink story files it
// finds in assets/ (inkFiles): their names, by their paths in assets/.
// Their parts are not read, only sniffed: readInk reads them. In place
// of the code it gives readDex, which reads it, nil if there is no code
// to read (hasCode). The code of an APK at path is read when readDex is
// called, opening path again, which costs only its central directory;
// that of an APK in a zip at path is read here, while the APK is
// inflated, so as not to inflate it again, and readDex gives it.
func readPackageInk(path string) (map[string][]byte, func() [][]byte, appMeta, inkFiles, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return nil, nil, appMeta{}, inkFiles{}, fmt.Errorf("can't be read as a package: %w", err)
	}
	defer zr.Close()
	z, in, done, err := appZip(path, &zr.Reader)
	if err != nil {
		return nil, nil, appMeta{}, inkFiles{}, err
	}
	defer done()
	out := map[string][]byte{}
	var total uint64
	for _, f := range z.File {
		name, ok := strings.CutPrefix(f.Name, "assets/")
		if !ok || !readsAsset(name) {
			continue
		}
		if total += f.UncompressedSize64; total > maxNested {
			return nil, nil, appMeta{}, inkFiles{}, fmt.Errorf("%sits story files are over %d MB in all", in, maxNested>>20)
		}
		if out[name], err = readEntry(f, maxEntry); err != nil {
			return nil, nil, appMeta{}, inkFiles{}, fmt.Errorf("%s%w", in, err)
		}
	}
	ink, err := findInk(z, out, &total)
	if err != nil {
		return nil, nil, appMeta{}, inkFiles{}, fmt.Errorf("%s%w", in, err)
	}
	app := metaOf(z)
	var readDex func() [][]byte
	switch {
	case !hasCode(slices.Collect(maps.Keys(out))):
	case in != "": // z is an inflated APK: its code is read now
		dexes := zipDex(z)
		readDex = func() [][]byte { return dexes }
	default:
		readDex = func() [][]byte { return readPackageDex(path) }
	}
	return out, readDex, app, ink, nil
}

// readPackageDex is the code readPackage reads of the package at path:
// the classes*.dex files of the zip or APK holding its assets/, up to
// maxEntry each and maxNested in all; nil on a bad archive.
func readPackageDex(path string) [][]byte {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return nil
	}
	defer zr.Close()
	z, _, done, err := appZip(path, &zr.Reader)
	if err != nil {
		return nil
	}
	defer done()
	return zipDex(z)
}

// zipDex reads z's classes*.dex files, or an iPhone app's code, up to maxEntry each and maxNested
// in all.
func zipDex(z *zip.Reader) [][]byte {
	var dexes [][]byte
	var total uint64
	for _, f := range z.File {
		if !isDex(f.Name) && f.Name != ipaCode || f.UncompressedSize64 > maxEntry {
			continue
		}
		if total += f.UncompressedSize64; total > maxNested {
			break
		}
		if b, err := readEntry(f, maxEntry); err == nil { // code that can't be read is left out
			dexes = append(dexes, b)
		}
	}
	return dexes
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
	z, _, done, err := appZip(path, &zr.Reader)
	if err != nil {
		return nil
	}
	defer done()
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

// readAppFile reads the file name of the app in the package at path, as
// readPackage reads its assets: at most limit bytes.
func readAppFile(path, name string, limit uint64) ([]byte, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	z, in, done, err := appZip(path, &zr.Reader)
	if err != nil {
		return nil, err
	}
	defer done()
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

// readNestedAPK reads an APK in a package for assetZip, up to maxNested; a
// variable so that tests can count how often a load inflates one.
var readNestedAPK = func(apk *zip.File) ([]byte, error) { return readEntry(apk, maxNested) }

// assetZip is z, or, if it has no assets/, the APK in it (mainAPK),
// read, and what an error about that APK starts with.
func assetZip(z *zip.Reader) (*zip.Reader, string, error) {
	if z = appView(z); isAPK(z) {
		return z, "", nil
	}
	apk := mainAPK(z)
	if apk == nil {
		return nil, "", errors.New("no assets/ in it, and no base.apk or other .apk with one")
	}
	b, err := readNestedAPK(apk)
	if err != nil {
		return nil, "", err
	}
	in := apk.Name + ": "
	if z, err = zip.NewReader(bytes.NewReader(b), int64(len(b))); err != nil {
		return nil, "", fmt.Errorf("%scan't be read as a package: %w", in, err)
	}
	return z, in, nil
}

// appZip is assetZip of z, the zip of the package at path, and done,
// to be called once the zip it gives is no longer read. An APK in z
// already open in the package's shared files, or inflated into apkDir
// by an earlier start, is read from there (sharedInflated), its files
// the same, so that a story cache hit inflates nothing into memory;
// else it is inflated as assetZip does.
func appZip(path string, z *zip.Reader) (*zip.Reader, string, func(), error) {
	if files := sharedInflated(path, z); files != nil {
		return files.apk.z, files.apk.name + ": ", files.release, nil
	}
	az, in, err := assetZip(z)
	return az, in, func() {}, err
}

// sharedInflated is the shared files (sharedFiles) of the package at
// pkg, of zip z, held, if z has no assets/ and its APK (mainAPK) is
// already open in them or was inflated into apkDir (inflateAPK), of
// its size, by an earlier start; else nil, opening nothing. With no
// apkDir it is always nil.
func sharedInflated(pkg string, z *zip.Reader) *pkgFiles {
	dir := apkDir()
	if dir == "" || isAPK(appView(z)) {
		return nil
	}
	apk := mainAPK(z)
	if apk == nil || apk.UncompressedSize64 > maxNested {
		return nil
	}
	if !sharedOpen(pkg) {
		old, _ := filepath.Glob(filepath.Join(dir, sha256Hex([]byte(pkg))[:16]+"-*.apk"))
		if !slices.ContainsFunc(old, func(o string) bool {
			st, err := os.Stat(o)
			return err == nil && uint64(st.Size()) == apk.UncompressedSize64
		}) {
			return nil
		}
	}
	files, err := sharedFiles(pkg)
	if err != nil {
		return nil
	}
	if files.apk == nil || files.apk.name != apk.Name {
		files.release()
		return nil
	}
	return files
}

// sharedOpen reports whether the package at pkg has shared files open
// for the file as it is now (its size and time).
func sharedOpen(pkg string) bool {
	sharedMu.Lock()
	s := sharedPkgs[pkg]
	sharedMu.Unlock()
	if s == nil {
		return false
	}
	info, err := os.Stat(pkg)
	if err != nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.files != nil && s.size == info.Size() && s.mod.Equal(info.ModTime())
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
	return topFile(z, manifestFile)
}

// topFile is z's file name, a manifest, nil if it has none that can be
// read.
func topFile(z *zip.Reader, name string) []byte {
	i := slices.IndexFunc(z.File, func(f *zip.File) bool { return f.Name == name })
	if i < 0 {
		return nil
	}
	b, err := readEntry(z.File[i], maxManifest)
	if err != nil {
		return nil
	}
	return b
}

// appMeta is an app's platform, package id and version, as its manifest
// gives them: its versionName and its versionCode, the build; of an
// iPhone app, as its Info.plist does.
type appMeta struct{ platform, id, version, build string }

// on is the platform m's app is for, as an index of fix files names it.
func (m appMeta) on() string { return cmp.Or(m.platform, androidPlatform) }

// metaOf is the id and version of the app whose files are z, an APK's or
// an iPhone app's; none if it has no manifest with an id.
func metaOf(z *zip.Reader) appMeta {
	if b := manifestOf(z); b != nil {
		return manifestMeta(b)
	}
	if b := topFile(z, ipaInfo); b != nil {
		return infoMeta(b)
	}
	return appMeta{}
}

// manifestMeta is the app's id and version in the binary manifest b,
// none if it has no id.
func manifestMeta(b []byte) appMeta {
	id, err := axml.Package(b)
	if err != nil {
		return appMeta{}
	}
	name, code, _ := axml.Version(b)
	return appMeta{platform: androidPlatform, id: id, version: name, build: code}
}

// readApp is the app's package id of the package file at path, as
// readPackage gives it, without reading its story files.
func readApp(path string) string { return readAppMeta(path).id }

// readAppMeta is the app's package id and version of the package at
// path, as readApp reads them; none if it has no manifest with an id.
func readAppMeta(path string) appMeta {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return appMeta{}
	}
	defer zr.Close()
	z, _, done, err := appZip(path, &zr.Reader)
	if err != nil {
		return appMeta{}
	}
	defer done()
	return metaOf(z)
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
	// As io.ReadAll, but with room for the size the entry gives, at most
	// limit, so that a large one is not copied as it grows; one byte
	// more lets the read that finds the end need no more.
	b := make([]byte, 0, f.UncompressedSize64+1)
	for {
		n, err := r.Read(b[len(b):cap(b)])
		b = b[:len(b)+n]
		if err == io.EOF {
			return b, nil
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.Name, err)
		}
		if len(b) == cap(b) {
			b = append(b, 0)[:len(b)]
		}
	}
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
	if vs, notes := scanStoryZip(path, strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))); len(vs) > 0 {
		return vs, notes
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
// read once.
type appFiles struct {
	zips   []*zip.Reader
	closer io.Closer
}

// openAppFiles opens the files of the app in the package at path.
func openAppFiles(path string) *appFiles {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return &appFiles{}
	}
	a := &appFiles{closer: zr}
	if z := appView(&zr.Reader); isAPK(z) {
		a.zips = []*zip.Reader{z} // an APK itself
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

// A compiled-ink story's files are found in a package's assets/ by what
// they hold, not by their names (docs/bots/formats/compiled-ink.md):
// each .json file up to four folders deep that no other reader reads is
// sniffed, its first inkSniff bytes only. One that starts, after a byte
// order mark and JSON whitespace, with '{' and then, after more JSON
// whitespace, the key inkHead is an ink part. Only a package
// with a part reads more: each other such file, but a table of a
// language no part is in, whole (up to maxEntry, counted toward
// maxNested). A flat JSON object of strings of at least minTableKeys
// keys, in a language by its name (fileLang), is a strings table; the
// rest are kept for whatever else they hold. So a package with no ink
// reads no more of its JSON than the sniffs.

// inkSniff is the most of a JSON file read to tell whether it is an ink
// part. It leaves room for the byte order mark, the brace and the key
// with up to 48 bytes of whitespace around them: a pretty-printed part
// ("{\r\n\t\"inkVersion\"", or one indented by spaces) fits with room
// to spare.
const inkSniff = 64

// inkHead is the key a compiled ink part starts with, after its '{'.
var inkHead = []byte(`"inkVersion"`)

// minTableKeys is the fewest keys a strings table has (plan2 §6: a
// shape test with a wide margin).
const minTableKeys = 50

// sniffHook, if set, is told how many bytes each sniff read, for tests.
var sniffHook func(entry string, n int)

// inkFiles are a package's compiled-ink story files, by their paths in
// its assets/, each list sorted: its parts, unread, and its strings
// tables and other JSON files, read into the package's story files.
type inkFiles struct {
	parts, tables, others []string
}

// sniffsAsset reports whether the file at path in a package's assets/
// is sniffed for ink: a .json file up to four folders deep that
// readsAsset leaves.
func sniffsAsset(name string) bool {
	return strings.EqualFold(path.Ext(name), ".json") && strings.Count(name, "/") <= 4 && !strings.HasSuffix(name, "/") && !readsAsset(name)
}

// isInkPart reports whether the zip entry f is a compiled ink part, by
// its first inkSniff bytes.
func isInkPart(f *zip.File) bool {
	r, err := f.Open()
	if err != nil {
		return false
	}
	defer r.Close()
	b := make([]byte, inkSniff)
	n, _ := io.ReadFull(r, b)
	if sniffHook != nil {
		sniffHook(f.Name, n)
	}
	return sniffsInk(b[:n])
}

// sniffsInk reports whether b, the start of a JSON file, is the start
// of a compiled ink part: after an optional byte order mark and JSON
// whitespace, '{', more JSON whitespace, then the key inkHead.
func sniffsInk(b []byte) bool {
	const space = " \t\r\n" // JSON's whitespace (RFC 8259 §2)
	b = bytes.TrimLeft(bytes.TrimPrefix(b, []byte("\ufeff")), space)
	b, ok := bytes.CutPrefix(b, []byte("{"))
	return ok && bytes.HasPrefix(bytes.TrimLeft(b, space), inkHead)
}

// isStringsTable reports whether b is a flat JSON object of strings with
// at least minTableKeys keys.
func isStringsTable(b []byte) bool {
	var m map[string]string
	return json.Unmarshal(bytes.TrimPrefix(b, []byte("\ufeff")), &m) == nil && len(m) >= minTableKeys
}

// stemOf is a file's name without its folder or extension.
func stemOf(name string) string {
	b := path.Base(name)
	return strings.TrimSuffix(b, path.Ext(b))
}

// findInk finds the compiled-ink story files in z's assets/, as the
// comment above says; it adds the files it reads to out, and their
// sizes, and the parts', to total. A part is a story file: over maxEntry,
// or past maxNested in all, it is an error. The other files are left
// out if they don't fit.
func findInk(z *zip.Reader, out map[string][]byte, total *uint64) (inkFiles, error) {
	var ink inkFiles
	var rest []*zip.File
	for _, f := range z.File {
		name, ok := strings.CutPrefix(f.Name, "assets/")
		if !ok || !sniffsAsset(name) {
			continue
		}
		if !isInkPart(f) {
			rest = append(rest, f)
			continue
		}
		if f.UncompressedSize64 > maxEntry {
			return inkFiles{}, fmt.Errorf("%s is %d MB, over the %d MB limit", f.Name, (f.UncompressedSize64+1<<20-1)>>20, maxEntry>>20)
		}
		if *total += f.UncompressedSize64; *total > maxNested {
			return inkFiles{}, fmt.Errorf("its story files are over %d MB in all", maxNested>>20)
		}
		ink.parts = append(ink.parts, name)
	}
	if len(ink.parts) == 0 {
		return inkFiles{}, nil
	}
	langs := map[string]bool{}
	for _, p := range ink.parts {
		langs[fileLang(stemOf(p))] = true
	}
	for _, f := range rest {
		name := strings.TrimPrefix(f.Name, "assets/")
		lang := fileLang(stemOf(name))
		if lang != "" && !langs[lang] || f.UncompressedSize64 > maxEntry || *total+f.UncompressedSize64 > maxNested {
			continue
		}
		b, err := readEntry(f, maxEntry)
		if err != nil {
			continue
		}
		*total += f.UncompressedSize64
		out[name] = b
		if lang != "" && isStringsTable(b) {
			ink.tables = append(ink.tables, name)
		} else {
			ink.others = append(ink.others, name)
		}
	}
	slices.Sort(ink.parts)
	slices.Sort(ink.tables)
	slices.Sort(ink.others)
	return ink, nil
}

// pkgFiles are the files of a package's app, open, read by name: the
// APK's own, kept open while the process runs, so that a compiled-ink
// story's parts, pictures and clips are read from it with no new
// inflating of its APK. A package's are shared (sharedFiles): each use
// holds them (acquire, release), and once a new build of the package
// replaces them (retire) they are closed when the last use ends.
type pkgFiles struct {
	byName   map[string]*zip.File
	closer   io.Closer
	inflated string // the inflated APK in apkDir they are read from, if any
	// apk is the APK in the package they are of, if they are not the
	// package's own: by its name there, read from r, of size bytes, as z.
	apk *nestedAPK
	// bundle is the inflated data.unity3d of an iPhone app (ipaBundle),
	// if that is what the package is.
	bundle *os.File

	inkOnce sync.Once
	ink     *inkIndex // the textures and clips, indexed once (inkIndexOf)
	tiles   tileMemo  // the map tiles tileGrid read, for every variant

	datesOnce sync.Once
	dates     []time.Time // the dates in the app's code, read once (appDates)

	mu      sync.Mutex
	uses    int
	retired bool
	closed  bool
}

// acquire holds p for a use, until release.
func (p *pkgFiles) acquire() {
	p.mu.Lock()
	p.uses++
	p.mu.Unlock()
}

// release ends a use of p, closing it if it is retired and was the last.
func (p *pkgFiles) release() {
	p.mu.Lock()
	p.uses--
	done := p.retired && p.uses == 0
	p.mu.Unlock()
	if done {
		p.close()
	}
}

// retire marks p replaced: it is closed once no use holds it.
func (p *pkgFiles) retire() {
	p.mu.Lock()
	p.retired = true
	done := p.uses == 0
	p.mu.Unlock()
	if done {
		p.close()
	}
}

// close closes p's files, once, and removes the inflated APK they were
// read from, of a build no longer the package's (inflateAPK can't
// remove a file still open on every system).
func (p *pkgFiles) close() {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	p.closed = true
	inflated := p.inflated
	p.mu.Unlock()
	if p.closer != nil {
		p.closer.Close()
	}
	if inflated != "" {
		os.Remove(inflated)
	}
}

// isClosed reports whether p is closed, for tests.
func (p *pkgFiles) isClosed() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.closed
}

// read reads the app's file name, at most limit bytes.
func (p *pkgFiles) read(name string, limit uint64) ([]byte, error) {
	f := p.byName[name]
	if f == nil {
		return nil, fmt.Errorf("no %s in it", name)
	}
	if pkgReadHook != nil {
		pkgReadHook(name)
	}
	return readEntry(f, limit)
}

// readPrefix reads at most the first n bytes of the app's file name,
// and reports whether they are all of it.
func (p *pkgFiles) readPrefix(name string, n int) ([]byte, bool, error) {
	f := p.byName[name]
	if f == nil {
		return nil, false, fmt.Errorf("no %s in it", name)
	}
	if pkgPrefixHook != nil {
		pkgPrefixHook(name)
	}
	r, err := f.Open()
	if err != nil {
		return nil, false, err
	}
	defer r.Close()
	b := make([]byte, n)
	m, err := io.ReadFull(r, b)
	if errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF) {
		return b[:m], true, nil
	}
	if err != nil {
		return nil, false, err
	}
	return b, f.UncompressedSize64 <= uint64(n), nil
}

// names is every file of the app, sorted.
func (p *pkgFiles) names() []string { return slices.Sorted(maps.Keys(p.byName)) }

// pkgReadHook, if set, is told the name of each file pkgFiles reads in
// full, and pkgPrefixHook of each it reads the start of, for tests.
var pkgReadHook, pkgPrefixHook func(name string)

// nestedAPK is an APK in a package, open: its name there, and its zip,
// read from r, of size bytes.
type nestedAPK struct {
	name string
	r    io.ReaderAt
	size int64
	z    *zip.Reader
}

// apkDirs is the folder a package's nested APK is inflated into, once
// (STATE_DIR/story-cache/apk, set by the server); none for a file of its
// own that goes when it is closed, as for the check command.
var apkDirs atomic.Value

// setAPKDir sets the folder nested APKs are inflated into.
func setAPKDir(dir string) { apkDirs.Store(dir) }

// apkDir is the folder nested APKs are inflated into, "" for none.
func apkDir() string {
	dir, _ := apkDirs.Load().(string)
	return dir
}

// apkInflations counts the nested APKs inflated, for tests.
var apkInflations atomic.Int64

// sharedPkg is a package's place in the registry: its files, with what
// they were opened from (the file's size and time, and its digest). Its
// mu is held while they are looked at or opened, so a package's hashing
// and inflating holds up only the uses of that package.
type sharedPkg struct {
	mu     sync.Mutex
	size   int64
	mod    time.Time
	digest string
	files  *pkgFiles
}

// The process-wide registry of open packages, by path; sharedMu is held
// only to find or add a package's place.
var (
	sharedMu   sync.Mutex
	sharedPkgs = map[string]*sharedPkg{}
)

// sharedFiles is the files of the package at path, opened once for the
// file as it is (its path and digest) and kept open: opened again only
// once the file changes, the old ones retired. They are held for the
// caller, who releases them once done with them.
func sharedFiles(pkg string) (*pkgFiles, error) {
	sharedMu.Lock()
	s := sharedPkgs[pkg]
	if s == nil {
		s = &sharedPkg{}
		sharedPkgs[pkg] = s
	}
	sharedMu.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	info, err := os.Stat(pkg)
	if err != nil {
		return nil, err
	}
	if s.files != nil && s.size == info.Size() && s.mod.Equal(info.ModTime()) {
		s.files.acquire()
		return s.files, nil
	}
	digest := fileDigest(pkg)
	if digest == "" {
		return nil, fmt.Errorf("%s can't be read", filepath.Base(pkg))
	}
	if s.files != nil && s.digest == digest {
		s.size, s.mod = info.Size(), info.ModTime()
		s.files.acquire()
		return s.files, nil
	}
	files, err := openPkgFiles(pkg, digest)
	if err != nil {
		return nil, err
	}
	old := s.files
	s.size, s.mod, s.digest, s.files = info.Size(), info.ModTime(), digest, files
	files.acquire()
	if old != nil {
		old.retire()
	}
	return files, nil
}

// forgetSharedPkg retires the shared files of the package at pkg, by
// any path naming it as pkg does, so that it is not held open as it is
// deleted: Windows deletes no file that is open.
func forgetSharedPkg(pkg string) {
	abs, err := filepath.Abs(pkg)
	if err != nil {
		return
	}
	sharedMu.Lock()
	var gone []*sharedPkg
	for p, s := range sharedPkgs {
		if a, err := filepath.Abs(p); err == nil && a == abs {
			gone = append(gone, s)
			delete(sharedPkgs, p)
		}
	}
	sharedMu.Unlock()
	for _, s := range gone {
		s.mu.Lock()
		if s.files != nil {
			s.files.retire()
			s.files = nil
		}
		s.mu.Unlock()
	}
}

// forgetShared retires every package's files and empties the registry,
// as a new process starts, for tests.
func forgetShared() {
	sharedMu.Lock()
	all := sharedPkgs
	sharedPkgs = map[string]*sharedPkg{}
	sharedMu.Unlock()
	for _, s := range all {
		s.mu.Lock()
		if f := s.files; f != nil {
			f.mu.Lock()
			f.inflated = "" // kept for the next start, as a process's are
			f.mu.Unlock()
			f.retire()
		}
		s.mu.Unlock()
	}
}

// sharedReader is a read through the shared files of the package at pkg:
// it opens them on first use, and again once the file changes.
func sharedReader(pkg string) func(name string, limit uint64) ([]byte, error) {
	return func(name string, limit uint64) ([]byte, error) {
		files, err := sharedFiles(pkg)
		if err != nil {
			return nil, err
		}
		defer files.release()
		return files.read(name, limit)
	}
}

// openPkgFiles opens the files of the app in the package at pkg, whose
// digest is digest: those of the package itself, if it has assets/, else
// of its APK (mainAPK). A stored APK is read where it is in the
// package; a compressed one is inflated, once, into apkDir, and read
// from there.
func openPkgFiles(pkg, digest string) (*pkgFiles, error) {
	zr, err := zip.OpenReader(pkg)
	if err != nil {
		return nil, fmt.Errorf("can't be read as a package: %w", err)
	}
	if f := ipaBundle(&zr.Reader); f != nil {
		bf, _, kept, err := openInflated(pkg, digest, f)
		if err != nil {
			zr.Close()
			return nil, fmt.Errorf("%s: %w", f.Name, err)
		}
		files := indexFiles(appView(&zr.Reader), closeBoth{bf, zr})
		files.bundle, files.inflated = bf, kept
		return files, nil
	}
	if z := appView(&zr.Reader); isAPK(z) {
		return indexFiles(z, zr), nil
	}
	defer zr.Close()
	apk := mainAPK(&zr.Reader)
	if apk == nil {
		return nil, errors.New("no assets/ in it, and no base.apk or other .apk with one")
	}
	if apk.UncompressedSize64 > maxNested {
		return nil, fmt.Errorf("%s is %d MB, over the %d MB limit", apk.Name, (apk.UncompressedSize64+1<<20-1)>>20, maxNested>>20)
	}
	in := apk.Name + ": "
	if apk.Method == zip.Store {
		off, err := apk.DataOffset()
		if err != nil {
			return nil, fmt.Errorf("%s%w", in, err)
		}
		f, err := os.Open(pkg)
		if err != nil {
			return nil, err
		}
		z, err := zip.NewReader(io.NewSectionReader(f, off, int64(apk.UncompressedSize64)), int64(apk.UncompressedSize64))
		if err != nil {
			f.Close()
			return nil, fmt.Errorf("%scan't be read as a package: %w", in, err)
		}
		files := indexFiles(z, f)
		files.apk = &nestedAPK{name: apk.Name, r: io.NewSectionReader(f, off, int64(apk.UncompressedSize64)), size: int64(apk.UncompressedSize64), z: z}
		return files, nil
	}
	af, size, kept, err := openInflated(pkg, digest, apk)
	if err != nil {
		return nil, fmt.Errorf("%s%w", in, err)
	}
	az, err := zip.NewReader(af, size)
	if err != nil {
		af.Close()
		return nil, fmt.Errorf("%scan't be read as a package: %w", in, err)
	}
	files := indexFiles(az, af)
	files.apk = &nestedAPK{name: apk.Name, r: af, size: size, z: az}
	files.inflated = kept
	return files, nil
}

// openInflated opens the file inflateAPK gives, of size bytes: kept is
// its name if it is kept in apkDir, "" if it goes once closed.
func openInflated(pkg, digest string, f *zip.File) (file *os.File, size int64, kept string, err error) {
	name, err := inflateAPK(pkg, digest, f)
	if err != nil {
		return nil, 0, "", err
	}
	file, err = os.Open(name)
	if apkDir() == "" {
		os.Remove(name) // a file of its own: it goes once closed
	} else {
		kept = name
	}
	if err != nil {
		return nil, 0, "", err
	}
	st, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, 0, "", err
	}
	return file, st.Size(), kept, nil
}

// inflateAPK is the file the package at pkg, of digest, has its APK apk,
// or an iPhone app its Unity bundle (ipaBundle), inflated into: in apkDir, named by the package's path and digest, kept
// for the next start (a file of an older digest of the same path goes);
// with no apkDir, a temporary file. It is inflated only if it isn't
// there already.
func inflateAPK(pkg, digest string, apk *zip.File) (string, error) {
	if apk.UncompressedSize64 > maxNested {
		return "", fmt.Errorf("it is %d MB, over the %d MB limit", (apk.UncompressedSize64+1<<20-1)>>20, maxNested>>20)
	}
	dir, final := apkDir(), ""
	if dir != "" {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return "", err
		}
		key := sha256Hex([]byte(pkg))[:16]
		final = filepath.Join(dir, key+"-"+digest+".apk")
		if st, err := os.Stat(final); err == nil && uint64(st.Size()) == apk.UncompressedSize64 {
			return final, nil
		}
		old, _ := filepath.Glob(filepath.Join(dir, key+"-*.apk"))
		for _, o := range old {
			if o != final {
				os.Remove(o)
			}
		}
	}
	r, err := apk.Open()
	if errors.Is(err, zip.ErrAlgorithm) {
		return "", fmt.Errorf("unsupported compression method %d", apk.Method)
	}
	if err != nil {
		return "", err
	}
	defer r.Close()
	tmp, err := os.CreateTemp(dir, ".inflating-*.apk") // 0600
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	apkInflations.Add(1)
	n, err := io.Copy(tmp, io.LimitReader(r, int64(maxNested)+1)) // reading to the end checks its checksum
	if err == nil && uint64(n) != apk.UncompressedSize64 {
		err = errors.New("its size is not the one its zip entry gives")
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return "", err
	}
	if final == "" {
		final = tmp.Name() + ".open"
	}
	if err := os.Rename(tmp.Name(), final); err != nil {
		return "", err
	}
	return final, nil
}

// indexFiles is z's files by name, the first of each name, z to be
// closed by closer.
func indexFiles(z *zip.Reader, closer io.Closer) *pkgFiles {
	p := &pkgFiles{byName: make(map[string]*zip.File, len(z.File)), closer: closer}
	for _, f := range z.File {
		if _, ok := p.byName[f.Name]; !ok && !strings.HasSuffix(f.Name, "/") {
			p.byName[f.Name] = f
		}
	}
	return p
}
