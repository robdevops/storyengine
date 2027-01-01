package main

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/robdevops/storyengine/internal/axml"
	"github.com/robdevops/storyengine/internal/nodechat"
	"github.com/robdevops/storyengine/story"
)

// "storyengine slim PACKAGE" writes a slim copy of an Android game
// package: a package of the same layout, the same APKs by the same
// names, holding only what storyengine reads of it: its manifest and
// resource table, its story files and string tables, its code where the
// story's is read, its layouts, and the pictures its story shows. Its
// sounds, music, videos, native libraries, fonts and every other
// picture are left out. storyengine reads the slim copy as it reads any
// package, deriving everything from it as before; nothing in it points
// back to the full package.
//
// The copy is written only if it plays the same: each story read from
// it, as storyengine check -v reports it and in every field, each
// picture its story may show, and its map drawn for each value its
// story gives the map's variables, must be what the full package gives.
// Else nothing is written. The copy holds the list of the files left
// out of it (slimList), for a later storyengine to tell whether it reads
// one of them.
//
// A Unity build, zipped, in an Android package, or unpacked in a folder
// (slimBuild), is slimmed the same way: the copy is a zip of the same
// layout holding only the files that storyengine opens to read its
// story and the pictures it shows, each whole, as they are: its bundle
// data.unity3d, or its globalgamemanagers, scenes and the asset files
// they refer to; its code, in Managed/ if made with Mono, else its IL2CPP
// metadata and native library; and the resource files a shown picture's
// pixels are streamed from; and for Android its manifest, which holds the
// app's id. Its player, other native libraries, Mono's own files, sounds,
// music, videos and every other file are left out. Nothing in a Unity
// file is rewritten. A zip of split APKs of one is copied as one APK,
// its files at their places in their APKs (slimUnityAPKs). A build made
// with IL2CPP without its metadata or a native library storyengine reads
// is not supported.

// The files of an APK that storyengine always reads.
const (
	manifestFile = "AndroidManifest.xml"
	tableFile    = "resources.arsc"
)

// The paths in an APK slim keeps by their start: its assets, its
// layouts; and a Unity build's resource files, whose pixels a picture
// may stream.
const (
	assetsPrefix    = "assets/"
	layoutPrefix    = "res/layout"
	resPrefix       = "res/"
	zipSep          = "/"
	slimOutFlag     = "-o"
	slimSuffix      = ".slim"    // before a slim copy's .zip
	slimCopy        = "\x00copy" // a slim copy's path, in what a build folder is read as (playPrintAs)
	verboseFlag     = "-v"       // slim: what each copy keeps, and the notes on a package
	slimDeleteFlag  = "-delete"  // slim: delete each package whose copy was written and checked
	flagPrefix      = "-"
	slimFolder      = "slim"
	slimTemp        = ".slim-"
	normPath        = "\x00package"
	normBase        = "\x00name"
	bytesPerMB      = 1 << 20
	maxMapRenders   = 8
	maxMapResources = 1 << 16
	xmlExt          = ".xml"
	drawableType    = "drawable"
	maxDumpDepth    = 64
	unityCodeExt    = ".dll"
)

// slimRevision is the revision of what slim keeps, stamped on each copy
// it writes (slimStamp). It matters only to copies made before copies
// held the list of the files left out of them (slimList): such a copy of
// an older revision is noted as one to remake (slimStaleNote). A copy
// with its list is noted only if this storyengine reads a file it left
// out (slimLeftOut), whatever its revision. So bumping it, whenever slim
// starts keeping a file, or a kind of file, it left out before, only
// notes every copy without a list; bump cacheVersion then too, as the
// server keeps its finding on a copy with a list in its story cache. 1
// is the rules of the first copies, which carry no stamp.
const slimRevision = 1

// slimStampPrefix starts a slim copy's zip comment, followed by the
// revision that made it.
const slimStampPrefix = "storyengine slim revision "

// slimStamp is the zip comment of a slim copy slim writes now.
func slimStamp() string { return slimStampPrefix + strconv.Itoa(slimRevision) }

// slimRevisionOf is the slim revision of the package at pkg, from its
// zip comment, or 1 for an unstamped copy named as slim names one
// (NAME.slim.zip); false for a package that is no slim copy, or can't
// be read. Only the zip's end is read.
func slimRevisionOf(pkg string) (int, bool) {
	if comment, ok := zipComment(pkg); ok {
		if n, err := strconv.Atoi(strings.TrimPrefix(comment, slimStampPrefix)); err == nil && strings.HasPrefix(comment, slimStampPrefix) {
			return n, true
		}
	}
	stem := strings.TrimSuffix(filepath.Base(pkg), filepath.Ext(pkg))
	return 1, strings.HasSuffix(strings.ToLower(stem), slimSuffix)
}

// zipComment is the comment of the zip at path, if it has one short
// enough to be a slim stamp; false else.
func zipComment(path string) (string, bool) {
	const eocd, eocdSize, maxComment = "PK\x05\x06", 22, 64
	f, err := os.Open(path)
	if err != nil {
		return "", false
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", false
	}
	n := min(info.Size(), eocdSize+maxComment)
	tail := make([]byte, n)
	if _, err := f.ReadAt(tail, info.Size()-n); err != nil {
		return "", false
	}
	for i := len(tail) - eocdSize; i >= 0; i-- {
		if string(tail[i:i+4]) != eocd {
			continue
		}
		size := int(tail[i+20]) | int(tail[i+21])<<8
		if i+eocdSize+size == len(tail) {
			return string(tail[i+eocdSize:]), size > 0
		}
	}
	return "", false
}

// slimStaleNote is the note on the package at pkg if it is a slim copy
// made by an older storyengine, without files this one can read, and
// without its list of them, which would tell (slimLeftOut); "" else.
func slimStaleNote(pkg string) string {
	if rev, ok := slimRevisionOf(pkg); ok && rev < slimRevision {
		if _, listed := slimListOf(pkg); listed {
			return ""
		}
		return pkg + ": " + slimStaleText
	}
	return ""
}

// slimStaleText is what slimStaleNote says of a package.
const slimStaleText = "slim copy from an older storyengine; remake it with storyengine slim on the full package"

// unityStreamExts end the names of a Unity build's resource files.
var unityStreamExts = []string{".ress", ".resource"}

// storedExts are files already compressed, stored in the slim copy as
// they are.
var storedExts = []string{".png", ".jpg", ".jpeg", ".webp", ".gif"}

// slimPackage is "storyengine slim": it writes the slim copy of the
// package in args, and prints what it kept, in counts and sizes only.
func slimPackage(args []string, out io.Writer) int {
	o := slimFlags{verbose: slices.Contains(args, verboseFlag), delete: slices.Contains(args, slimDeleteFlag)}
	args = slices.DeleteFunc(slices.Clone(args), func(a string) bool { return a == verboseFlag || a == slimDeleteFlag })
	quiet, args := hasQuiet(args)
	pkg, dest, ok := slimArgs(args)
	if !ok {
		fmt.Fprint(out, `usage: storyengine slim [-v] [-q] [-delete] [PACKAGE|FOLDER] [-o OUT]

Writes a slim copy of PACKAGE, an Android game package (.apk, .zip,
.xapk, .apks or .apkm), an iPhone one (.ipa) or a zipped Unity build:
the same layout (an iPhone app's as an Android one's), holding only what storyengine reads of it, its story files, code and
the pictures its story shows, without its sounds, music, other
pictures, or a build's player and libraries; a zip of split APKs of a
Unity build is copied as one APK. storyengine reads it as it reads any
package; the web player needs the full package for the
app's look, music and sounds. It is written only if every story
read from it plays the same as from PACKAGE; else nothing is written,
and it exits 1.

OUT is the copy's file, or a folder, made if need be, to write it in
by PACKAGE's name ending .slim.zip (game.apk gives game.slim.zip); by
default beside PACKAGE if it is in the stories folder or a game's
folder in it, where the server reads the copy in its place; else the
current folder, or its slim/ folder for a PACKAGE in it. Its fix files
(PACKAGE.fix.XX.json) are copied beside the copy, by its name, so they
apply to it. A file there already is replaced only if it is a copy of
the same app, or OUT names it. A package and its slim copy in one folder are the same
app: storyengine reads the copy and leaves the full package out, unless
the copy was made from another version of the app, or by an older
storyengine with no list of what it left out, when it reads the full
package and says to remake the copy. A Unity build made with
IL2CPP without its metadata or native library is not supported. See
docs/bots/slim-packages.md.

It prints a line for each package: its size, and the copy's, or why no
copy was written; -v also says what each copy keeps and how it plays.

Once a package's copy is written, it gives the rm command that deletes
the package, needed then only for the web player's look, music and
sounds; but not for a package in the stories folder or a game's folder
whose copy is not beside it, as the server would go on reading the
package. With -delete, slim deletes each package whose copy was
written, read back and found to hold the same stories, and says so; it
keeps one, saying why, whose copy was not written, failed that check,
did not get all its fix files, or is not beside a package the server
reads, and then exits 1, as it does if a package can't be deleted. It never
deletes a slim copy, a fix file, nor a Unity build's folder; of a
package that is a symbolic link, it deletes the link, not the file it
links to.

A FOLDER, by default the current folder, slims each package in it but
slim copies, not those in its folders, and OUT is then a folder; of
packages whose copies would have one name, only the first. A FOLDER
with no package with a story in it but a Unity build unpacked, found as
a game folder's is, has the build slimmed: its copy is a zip, by
FOLDER's name ending .slim.zip.

On a terminal it shows its progress on stderr, a bar on one line for
each package, redrawn in place and erased before its line is printed;
-q, or stderr not a terminal, shows none.
`)
		return 2
	}
	if pkg == "" {
		pkg = "."
	}
	pkg = filepath.Clean(pkg) // ./game.apk is read as game.apk, as its stories' files are named
	bar := newProgress("slim", quiet)
	defer bar.End()
	out = bar.Wrap(out)
	if st, err := os.Stat(pkg); err == nil && st.IsDir() {
		return slimFolderOf(pkg, dest, o, out, bar)
	}
	return slimOne(pkg, dest, o, out, bar)
}

// slimFlags are slim's flags: -v, and -delete.
type slimFlags struct {
	verbose, delete bool
}

// slim's progress bar, for each package: the share of it that each of
// its stages ends at, as measured: playing (reading and playing the
// package, playPrint), writing the copy, replaying
// (reading and playing the copy), then comparing the two.
const (
	slimPlayedShare  = 0.48
	slimWrittenShare = 0.51
	slimRereadShare  = 0.99
)

// slimFolderOf slims each package in dir, not in its folders, to dest:
// a folder, by default as slimDest gives it. A package that is itself a
// slim copy (slimRevisionOf) is skipped, and one whose copy's name
// another's before it has, in any case, is not slimmed, as one copy
// would be written over the other. A folder with no package with
// a story in it, but a Unity build, has the build slimmed (slimBuild):
// the same order a game's folder is read in, its packages first.
func slimFolderOf(dir, dest string, o slimFlags, out io.Writer, bar *progress) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		fmt.Fprintf(out, "%s: can't be read\n", dir)
		return 1
	}
	var pkgs []string
	for _, e := range entries {
		if e.Type().IsRegular() && isPackage(e.Name()) {
			pkgs = append(pkgs, filepath.Join(dir, e.Name()))
		}
	}
	// the stories folder is no game's folder; as the reader, a build when no package has a story
	if data := unityDir(dir); data != "" && !isStoriesFolder(dir) && !slices.ContainsFunc(pkgs, hasStory) {
		return slimBuild(dir, data, dest, o, out, bar)
	}
	if len(pkgs) == 0 {
		fmt.Fprintf(out, "%s: no game package in it (.apk, .zip, .xapk, .apks, .apkm or .ipa), nor a Unity build\n", dir)
		return 1
	}
	if dest != "" && !strings.HasSuffix(dest, string(filepath.Separator)) {
		dest += string(filepath.Separator) // a folder, for more than one copy
	}
	code := 0
	named := map[string]string{} // the package slimmed, by its copy's name
	for _, p := range pkgs {
		if _, ok := slimRevisionOf(p); ok { // its full package's copy is made again, beside it or in OUT
			fmt.Fprintf(out, "%s: skipped, as it is a slim copy\n", p)
			continue
		}
		name := slimName(p)
		if first, ok := named[strings.ToLower(name)]; ok {
			code = max(code, slimKeepOnFail(p, o, out, slimFail(p, fileSize(p), out))("not written: %s's copy is also %s; slim it alone, naming its copy with -o OUT", filepath.Base(first), name))
			continue
		}
		named[strings.ToLower(name)] = p
		code = max(code, slimOne(p, dest, o, out, bar))
	}
	return code
}

// hasStory reports whether storyengine reads a story in the package pkg.
func hasStory(pkg string) bool {
	vs, _, _ := packageStories(pkg, strings.TrimSuffix(filepath.Base(pkg), filepath.Ext(pkg)))
	return len(vs) > 0
}

// slimJob is one slim copy to write: of a package file, or of a Unity
// build unpacked into a folder.
type slimJob struct {
	src   string // the package file, or the build's folder, as named in lines
	size  int64  // its size, of all its files for a folder
	dest  string // the copy's file
	full  []variant
	notes []string
	// trace is the zip, or the data folder, of a Unity build, whose files
	// opened are traced (unityTrace); "" for others.
	trace string
	// paths are read as the same in both prints (playPrint); alias,
	// pairs of an old and a new string, are what the full print is read
	// as first: a build folder's data folder as its place in the copy.
	paths, alias []string
	// write writes the copy to w, calling step, if it isn't nil, with how
	// far it is, of a total, in bytes.
	write  func(w io.Writer, uses slimUses, step func(done, total int64)) (slimKept, error)
	reread func(copy string) ([]variant, []string) // the copy's variants and notes
	fixes  bool                                    // whether src has fix files to copy beside the copy; so too, src is a package file, for -delete (slimAfter)
	bar    *progress                               // its progress bar, nil for none
	delete bool                                    // -delete: delete src, a package file, once its copy is written and checked (slimAfter)
}

// slimOne writes the slim copy of the package pkg to dest, as slim does,
// with its own progress bar on bar.
func slimOne(pkg, dest string, o slimFlags, out io.Writer, bar *progress) int {
	bar.Begin(filepath.Base(pkg))
	info, err := os.Stat(pkg)
	fail := slimKeepOnFail(pkg, o, out, slimFail(pkg, fileSize(pkg), out))
	if err != nil || !info.Mode().IsRegular() || !isPackage(pkg) {
		return fail("not a game package file (.apk, .zip, .xapk, .apks, .apkm or .ipa)")
	}
	if isOnly32(pkg) {
		return fail(only32Text)
	}
	if kind := slimUnsupported(pkg); kind != "" {
		return fail("slim is not supported yet for this kind of package: %s", kind)
	}
	dest, ok := slimDestOf(pkg, dest, info, fail)
	if !ok {
		return 1
	}
	if _, copied := slimRevisionOf(pkg); copied {
		return fail("is a slim copy: slim its full package")
	}
	name := strings.TrimSuffix(filepath.Base(pkg), filepath.Ext(pkg))
	bar.Stage("reading", 0, 0)
	full, notes := slimVariants(pkg, pkg, name)
	job := slimJob{src: pkg, size: info.Size(), dest: dest, full: full, notes: notes, paths: []string{pkg}, fixes: true,
		write: func(w io.Writer, uses slimUses, step func(done, total int64)) (slimKept, error) {
			return writeSlimStep(pkg, w, uses, step)
		},
		reread: func(copy string) ([]variant, []string) { return slimVariants(copy, pkg, name) }, bar: bar, delete: o.delete}
	if data := unityZipData(pkg); data != "" {
		job.trace = pkg
		if apk, _, nested := strings.Cut(data, "!"); nested { // copied as one APK (slimUnityAPKs)
			job.alias = []string{pkg + "!" + apk + "!", pkg + "!"}
		}
	}
	return runSlim(job, o, out, fail)
}

// slimBuild writes the slim copy of the Unity build unpacked in dir,
// whose data folder is data, to dest: a zip of the build's files as a
// zip of dir holds them (of the folder dir is in, for a macOS app), by
// dir's name ending .slim.zip, and its story read as dir's is.
func slimBuild(dir, data, dest string, o slimFlags, out io.Writer, bar *progress) int {
	bar.Begin(filepath.Base(dir))
	if abs, err := filepath.Abs(dir); err == nil { // read the same from wherever it is run
		data = filepath.Join(abs, mustRel(dir, data))
		dir = abs
	}
	total, err := treeSize(dir)
	size := " " + megabytes(total) + " MB"
	if err != nil {
		size = ""
	}
	fail := slimFail(dir, size, out)
	if err != nil {
		return fail("can't be read: %v", err)
	}
	if kind := slimUnsupportedDir(data); kind != "" {
		return fail("slim is not supported yet for this kind of build: %s", kind)
	}
	root, name := dir, filepath.Base(dir)
	if stem, ok := cutSuffixFold(name, unityAppSuffix); ok { // a macOS app: the copy holds it by its name
		root, name = filepath.Dir(dir), stem
	}
	at := filepath.ToSlash(mustRel(root, data))                       // the data folder's place in the copy
	dest, ok := slimDestOf(filepath.Join(dir, name), dest, nil, fail) // by default as for a package in dir
	if !ok {
		return 1
	}
	job := slimJob{src: dir, size: total, dest: dest, full: unityVariants(data, name), trace: data,
		paths: []string{dir}, alias: []string{data, slimCopy + "!" + at},
		write: func(w io.Writer, uses slimUses, step func(done, total int64)) (slimKept, error) {
			return writeSlimBuild(dir, data, at, w, uses, step)
		},
		bar: bar, delete: o.delete,
		reread: func(copy string) ([]variant, []string) {
			vs, notes, _ := packageStories(copy, name) // a build in a folder has no fix files
			return vs, notes
		}}
	return runSlim(job, o, out, fail)
}

// fileSize is the size of the file at path, as slim's lines give it
// (" N MB"); "" if it is no file.
func fileSize(path string) string {
	if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
		return " " + megabytes(info.Size()) + " MB"
	}
	return ""
}

// slimFail is the line for src not slimmed, of size (" N MB", or ""),
// written to out, and its exit code.
func slimFail(src, size string, out io.Writer) func(format string, a ...any) int {
	return func(format string, a ...any) int {
		fmt.Fprintf(out, "%s:%s Error: %q\n", src, size, fmt.Sprintf(format, a...))
		return 1
	}
}

// slimDestOf is the copy's file for src, of info if it is a file, and
// OUT dest, as slimDest gives it; false, the line written by fail, if it
// can't be: not a package's name, src itself, or, unless dest names it,
// a file there already that is not a copy of src's app (appKeys): it
// could be a slim copy made from a different package, read instead of it.
func slimDestOf(src, dest string, info os.FileInfo, fail func(string, ...any) int) (string, bool) {
	named := dest != "" && slimDest(src, dest) == dest
	dest = slimDest(src, dest)
	if abs, err := filepath.Abs(dest); err == nil {
		dest = abs // read the same from wherever it is run
	}
	if !isPackage(dest) {
		fail("%s: not a package's name: storyengine reads .apk, .zip, .xapk, .apks, .apkm or .ipa, but no config.*.apk", dest)
		return "", false
	}
	if info != nil {
		if same, err := sameFile(src, info, dest); err != nil || same {
			fail("%s: not written, as it is the package itself", dest)
			return "", false
		}
		if _, err := os.Stat(dest); err == nil && !named {
			if keys, _ := appKeys([]string{src, dest}); keys[0] != keys[1] {
				fail("%s: not written, as it is there, and not a copy of the same app; name it with -o OUT to replace it", dest)
				return "", false
			}
		}
	}
	return dest, true
}

// runSlim writes job's copy, if it plays the same, and says what it
// did, as slim does; fail writes the line for a copy not written.
func runSlim(job slimJob, o slimFlags, out io.Writer, fail func(string, ...any) int) int {
	verbose := o.verbose
	if len(job.full) == 0 {
		if verbose {
			for _, n := range job.notes {
				fmt.Fprintln(out, n)
			}
		}
		return fail("nothing to slim, as storyengine reads no story in it")
	}
	dest := job.dest
	if err := makeSlimDir(filepath.Dir(dest)); err != nil {
		return fail("%s: can't be made: %v", filepath.Dir(dest), err)
	}
	var stop func() map[string]bool
	if job.trace != "" {
		stop = traceUnityStart(job.trace)
	}
	fullPaths := job.paths
	if len(job.alias) > 0 {
		fullPaths = append([]string{slimCopy}, job.paths...)
	}
	bar := job.bar
	bar.Stage("playing", 0, slimPlayedShare)
	want, uses := playPrintStep(bar.Step, job.alias, job.full, job.notes, fullPaths...)
	if stop != nil {
		uses.unity = stop()
		if uses.unreadablePictures != 0 {
			return fail("%s: not written: %s could not be read from the input archive. Use the original game package.",
				dest, plural(uses.unreadablePictures, "story picture", "story pictures"))
		}
	}
	bar.Stage("writing", slimPlayedShare, slimWrittenShare)
	var step func(done, total int64)
	if bar != nil {
		step = bar.Step
	}
	tmp, kept, err := writeSlimTemp(dest, func(w io.Writer) (slimKept, error) { return job.write(w, uses, step) })
	if err != nil {
		return fail("%s: not written: %v", dest, err)
	}
	if err := addSlimList(tmp, kept.left); err != nil {
		os.Remove(tmp)
		return fail("%s: not written: %v", dest, err)
	}
	if slimWritten != nil {
		slimWritten(tmp)
	}
	bar.Stage("replaying", slimWrittenShare, slimRereadShare)
	slim, slimNotes := job.reread(tmp)
	got, _ := playPrintStep(bar.Step, nil, slim, slimNotes, append([]string{tmp}, job.paths...)...)
	bar.Stage("comparing", slimRereadShare, 1)
	if diff := printDiff(want, got); diff != "" {
		os.Remove(tmp)
		return fail("%s: not written, as the slim copy would not play the same: %s", dest, diff)
	}

	checked, err := statHeld(tmp)
	if err != nil {
		os.Remove(tmp)
		return fail("%s: can't be written", dest)
	}
	if err := os.Rename(tmp, dest); err != nil {
		os.Remove(tmp)
		return fail("%s: can't be written", dest)
	}
	if slimRenamed != nil {
		slimRenamed(dest)
	}
	fixed, fixNote := 0, []string(nil)
	if job.fixes {
		fixed, fixNote = copyFixFiles(job.src, dest)
	}
	outInfo, _ := os.Stat(dest)
	var outSize int64
	if outInfo != nil {
		outSize = outInfo.Size()
	}
	passages := 0
	for _, c := range want {
		passages += c.passages
	}
	if !verbose {
		line := fmt.Sprintf("%s: %s MB -> %s: %s MB OK", job.src, megabytes(job.size), dest, megabytes(outSize))
		if fixed > 0 {
			line += ", " + plural(fixed, "fix file", "fix files") + " copied"
		}
		fmt.Fprintln(out, line)
		for _, n := range fixNote {
			fmt.Fprintln(out, n)
		}
		return slimAfter(job, checked, fixNote, out)
	}
	if uses.unity != nil {
		fmt.Fprintf(out, "%s: %s MB, slim copy %s: %s MB, %d of its %d files kept (%d scene and asset files, %d code, %d resource files of pictures)\n",
			job.src, megabytes(job.size), dest, megabytes(outSize), kept.kept, kept.total, kept.story, kept.code, kept.pictures)
	} else {
		clips := ""
		if kept.sounds > 0 {
			clips = fmt.Sprintf(", %d sound clips", kept.sounds)
		}
		fmt.Fprintf(out, "%s: %s MB, slim copy %s: %s MB, %d of its %d files kept (%d story, %d code and layouts, %d pictures%s, %d of a map)\n",
			job.src, megabytes(job.size), dest, megabytes(outSize), kept.kept, kept.total, kept.story, kept.code, kept.pictures, clips, kept.mapped)
	}
	fmt.Fprintf(out, "%s: plays the same: %d stories, %d passages, %d pictures, %d maps\n", dest, len(job.full), passages, len(uses.pics), uses.maps)
	if fixed > 0 {
		fmt.Fprintf(out, "%s: %d fix files copied beside it\n", dest, fixed)
	}
	for _, n := range fixNote {
		fmt.Fprintln(out, n)
	}
	return slimAfter(job, checked, fixNote, out)
}

// slimWritten, if set, is called with the slim copy's file once it is
// written, before it is compared: for tests, to spoil it.
var slimWritten func(path string)

// slimRenamed, if set, is called with the slim copy's file once it is
// in its place, before -delete reads it back: for tests, to spoil it.
var slimRenamed func(path string)

// slimArgs is the package or folder and output slim is given, "" for
// none; false if args are not at most one of each and one -o OUT.
func slimArgs(args []string) (pkg, dest string, ok bool) {
	gotDest := false
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == slimOutFlag && i+1 < len(args) && !gotDest:
			dest, gotDest = args[i+1], true
			i++
		case strings.HasPrefix(a, flagPrefix) || pkg != "":
			return "", "", false
		default:
			pkg = a
		}
	}
	return pkg, dest, !gotDest || dest != ""
}

// slimDest is where the slim copy of pkg is written for an OUT of dest,
// named by slimName unless dest names the file: if dest is "", beside
// pkg if it is a package file the server reads (in the stories folder or
// a game's folder in it, serverFolder), where the server reads the copy
// in place of the package (slimOrder), from wherever slim is run; else
// the current folder, or its slim/ folder if pkg is in it, but beside
// pkg if the current folder is the stories folder, where a slim/ folder
// would be a game folder of its own; a folder if dest is one; else dest.
func slimDest(pkg, dest string) string {
	if dest == "" {
		if st, err := os.Stat(pkg); err == nil && st.Mode().IsRegular() && serverFolder(filepath.Dir(pkg)) {
			return filepath.Join(filepath.Dir(pkg), slimName(pkg))
		}
		here, _ := filepath.Abs(".")
		if inHere(pkg) && !isStoriesFolder(here) {
			here = filepath.Join(here, slimFolder)
		}
		return filepath.Join(here, slimName(pkg))
	}
	if st, err := os.Stat(dest); err == nil && st.IsDir() || strings.HasSuffix(dest, string(filepath.Separator)) || strings.HasSuffix(dest, zipSep) {
		return filepath.Join(dest, slimName(pkg))
	}
	return dest
}

// slimName is the slim copy's file name: pkg's, ending .slim.zip in
// place of its extension, as each kind of package is a zip.
func slimName(pkg string) string {
	base := filepath.Base(pkg)
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	if strings.HasSuffix(strings.ToLower(stem), slimSuffix) {
		stem = stem[:len(stem)-len(slimSuffix)]
	}
	return stem + slimSuffix + ".zip"
}

// inHere reports whether the file at path is in the current folder.
func inHere(path string) bool {
	a, err1 := filepath.Abs(filepath.Dir(path))
	b, err2 := filepath.Abs(".")
	return err1 == nil && err2 == nil && a == b
}

// sameFile reports whether dest is the file pkg, of info.
func sameFile(pkg string, info os.FileInfo, dest string) (bool, error) {
	a, err := filepath.Abs(pkg)
	if err != nil {
		return false, err
	}
	b, err := filepath.Abs(dest)
	if err != nil {
		return false, err
	}
	if a == b {
		return true, nil
	}
	if st, err := os.Stat(dest); err == nil {
		return os.SameFile(info, st), nil
	}
	return false, nil
}

// slimUnsupported is the kind of package pkg is, if slim doesn't
// support it: a Unity build with no .NET code in its Managed/ folder
// whose IL2CPP code can't be copied (slimIL2CPPGap); "" else.
func slimUnsupported(pkg string) string {
	data := unityZipData(pkg)
	if data == "" {
		return ""
	}
	zr, err := zip.OpenReader(pkg)
	if err != nil {
		return ""
	}
	defer zr.Close()
	has := slimZipHas(pkg, &zr.Reader)
	dir, names := data, has.top
	if apk, in, nested := strings.Cut(data, "!"); nested {
		dir, names = in, has.in(apk)
	}
	code := slices.ContainsFunc(names, func(n string) bool { return isUnityCode(dir, n) })
	return slimIL2CPPGap(data, code, has.has)
}

// slimIL2CPPGap is why slim can't copy the code of the Unity build whose
// data folder is data, if code, whether it has .NET code, is false, has
// saying whether a file is there as il2cppFiles takes it: it has no
// IL2CPP metadata, its native library is of a kind storyengine can't
// read, or it isn't there; "" if it can.
func slimIL2CPPGap(data string, code bool, has func(string) bool) string {
	if code {
		return ""
	}
	meta, bin, why := il2cppFiles(data, has)
	switch {
	case meta == "":
		return "a Unity build made with IL2CPP, with no .NET code in its Managed folder"
	case why != "":
		return why
	case !has(bin):
		_, lib, _ := strings.Cut(bin, "!")
		if lib == "" {
			lib = bin
		}
		return "a Unity build made with IL2CPP, without its native library, " + path.Base(lib)
	}
	return ""
}

// slimZipNames is the files of the zip at pkg, z, by name: top, at its
// top, and, for an APK in it, those of the APK, listed as splitNames
// lists them, once each.
type slimZipNames struct {
	pkg  string
	z    *zip.Reader
	top  []string
	apks map[string][]string
}

// slimZipHas is the names of the files of the zip at pkg, read as z.
func slimZipHas(pkg string, z *zip.Reader) *slimZipNames {
	n := &slimZipNames{pkg: pkg, z: z, apks: map[string][]string{}}
	for _, f := range z.File {
		n.top = append(n.top, f.Name)
	}
	return n
}

// in is the names of the files of the APK apk in the zip; nil if no
// APK of that name, whatever its case, is in the zip, or its list can't
// be read.
func (n *slimZipNames) in(apk string) []string {
	f := zipEntry(n.z, apk)
	if f == nil {
		return nil
	}
	names, ok := n.apks[f.Name]
	if !ok {
		names = splitNames(n.pkg, f)
		n.apks[f.Name] = names
	}
	return names
}

// has reports whether the zip holds the file name, by its name at its
// top, or as APK!ENTRY in an APK in it, its case ignored.
func (n *slimZipNames) has(name string) bool {
	fold := func(names []string, name string) bool {
		return slices.ContainsFunc(names, func(s string) bool { return strings.EqualFold(s, name) })
	}
	if apk, entry, nested := strings.Cut(name, "!"); nested {
		return !strings.Contains(entry, "!") && fold(n.in(apk), entry)
	}
	return fold(n.top, name)
}

// slimVariants is the variants of the package at path, named name, and
// the notes on them, with the fix files of the package at fixesOf: the
// same fixes for a package and its slim copy.
func slimVariants(path, fixesOf, name string) ([]variant, []string) {
	vs, notes, _ := packageStories(path, name)
	vs, more := fixNotes(fixesOf, appMeta{}, vs) // fix files only, nothing downloaded
	return vs, append(notes, more...)
}

// megabytes is n bytes in MB, to a tenth.
func megabytes(n int64) string {
	return fmt.Sprintf("%.1f", float64(n)/bytesPerMB)
}

// slimCheck is one thing slim compares of a package and its copy: what
// it is, for a message, and the hash of all it is.
type slimCheck struct {
	label    string
	sum      [sha256.Size]byte
	passages int
}

// slimUses is what a package's stories read of it, beyond their story
// files and code: the pictures they show, the files their maps may draw
// with, how many maps they have, their sound clips, and the story files
// of their packages' main APKs that compiled-ink stories read, by their
// names in the APK, and the other textures their pictures' names are
// resolved among (looked).
type slimUses struct {
	story              map[string]bool
	pics               map[string]bool
	looked             map[string]bool // textures, beside pics, whose presence decides how an engine story's picture names resolve
	sounds             map[string]bool
	mapFiles           map[string]bool
	maps               int
	dated              bool // a compiled-ink story dates its days by the app's code (appDates)
	unreadablePictures int
	unity              map[string]bool // of a zipped Unity build, each file of it opened, by its name in the zip; nil for others
}

// playPrint is what slim compares of the stories vs, read from the
// package at paths[0], with notes on them: each story as check -v
// reports it and in all its fields, each picture it may show, and its
// map's pictures; any of paths, the package's own or another's in a
// note, is read as the same. It is also what the stories read of the
// package (slimUses).
func playPrint(vs []variant, notes []string, paths ...string) ([]slimCheck, slimUses) {
	return playPrintAs(nil, vs, notes, paths...)
}

// playPrintAs is playPrint, reading each of alias's pairs, an old string
// and a new, as the new, before paths are read: a build folder's data
// folder as its place in the slim copy, slimCopy!DIR, with slimCopy
// among paths, as the copy is read from there.
func playPrintAs(alias []string, vs []variant, notes []string, paths ...string) ([]slimCheck, slimUses) {
	return playPrintStep(nil, alias, vs, notes, paths...)
}

// playPrintStep is playPrintAs, calling step, if it isn't nil, with how
// many of the stories are played, of how many.
func playPrintStep(step func(done, total int64), alias []string, vs []variant, notes []string, paths ...string) ([]slimCheck, slimUses) {
	if step == nil {
		step = func(int64, int64) {}
	}
	var pairs []string
	for _, p := range paths {
		pairs = append(pairs, p, normPath)
	}
	for _, p := range paths {
		pairs = append(pairs, filepath.Base(p), normBase)
	}
	norm := strings.NewReplacer(pairs...).Replace
	if len(alias) > 0 {
		inPaths, first := norm, strings.NewReplacer(alias...).Replace
		norm = func(s string) string { return inPaths(first(s)) }
	}
	uses := slimUses{story: map[string]bool{}, pics: map[string]bool{}, looked: map[string]bool{}, sounds: map[string]bool{}, mapFiles: map[string]bool{}}
	var out []slimCheck
	var b bytes.Buffer
	for _, n := range notes {
		fmt.Fprintln(&b, n)
	}
	for _, v := range vs {
		fmt.Fprintf(&b, "%q %q %t %t\n", v.id, v.title, v.app != nil, v.fix != nil)
		for _, f := range []string{v.waypoints, v.categories, v.strs, v.engine, v.styles, v.twee, v.nge, v.loc, v.locDefault, v.old, v.unity} {
			fmt.Fprintf(&b, "%q ", f)
		}
		fmt.Fprintf(&b, "%q %q %q %q\n", v.older, v.ink, v.inkStrings, v.inkOther)
		for _, k := range slices.Sorted(maps.Keys(v.pkg)) {
			fmt.Fprintf(&b, "%q %x\n", k, sha256.Sum256(v.pkg[k]))
		}
		if v.readerEngine() == inkEngine {
			uses.dated = true
			inkFilesCheck(&b, v, uses.story)
		}
	}
	out = append(out, slimCheck{label: "its stories' files", sum: sha256.Sum256([]byte(norm(b.String())))})
	sums := map[string]string{}
	for i, v := range vs {
		step(int64(i), int64(len(vs)))
		st, err := readVariant(v)
		b.Reset()
		report(v.file(), st, err, true, &b)
		c := slimCheck{label: "the story " + v.id}
		if st != nil {
			x := *st
			x.Map = nil
			if e := x.Engine; e != nil {
				// an engine is what it plays (report's sample and the
				// fields above, EngineConf among them), not its insides,
				// which a dump would quote in quotes for each level
				x.Engine = nil
				pics, sounds := e.Assets()
				fmt.Fprintf(&b, "%T %q %q %q %q\n", e, e.Endings(), e.Sites(), pics, sounds)
				if c, ok := e.(interface{ Consulted() []string }); ok {
					// the textures its pictures' names resolve among,
					// each kept, so that they resolve the same
					looked := c.Consulted()
					fmt.Fprintf(&b, "%q\n", looked)
					for _, f := range looked {
						uses.looked[f] = true
					}
				}
				x.EngineConf = confUsing(x.EngineConf, append(layers(pics), sounds...))
			}
			dumpValue(&b, reflect.ValueOf(x), 0, map[uintptr]bool{})
			c.passages = len(st.Order)
		}
		c.sum = sha256.Sum256([]byte(norm(b.String())))
		out = append(out, c)
		if st == nil {
			continue
		}
		b.Reset()
		n, unreadable := pictureCheck(&b, v, st, uses.pics, sums)
		uses.unreadablePictures += unreadable
		out = append(out, slimCheck{label: fmt.Sprintf("%d pictures of the story %s", n, v.id), sum: sha256.Sum256(b.Bytes())})
		if clips := st.Sounds(); len(clips) > 0 {
			b.Reset()
			soundCheck(&b, st, clips, uses.sounds)
			out = append(out, slimCheck{label: fmt.Sprintf("%d sound clips of the story %s", len(clips), v.id), sum: sha256.Sum256(b.Bytes())})
		}
		if names := packedVideos(st); len(names) > 0 {
			b.Reset()
			for _, name := range names {
				if data, err := st.Videos.Open(name, int64(maxNested)); err != nil {
					fmt.Fprintf(&b, "%q: can't be read\n", name)
				} else {
					fmt.Fprintf(&b, "%q: %x\n", name, sha256.Sum256(data))
				}
			}
			out = append(out, slimCheck{label: fmt.Sprintf("%d videos of the story %s", len(names), v.id), sum: sha256.Sum256(b.Bytes())})
		}
		if m, ok := st.Map.(*storyMap); ok && m != nil {
			uses.maps++
			b.Reset()
			mapCheck(&b, m, st, uses.mapFiles)
			out = append(out, slimCheck{label: "the map of the story " + v.id, sum: sha256.Sum256([]byte(norm(b.String())))})
		} else if m, ok := st.Map.(*inkMap); ok && m != nil {
			out = append(out, inkMapUse(m, v.id, &uses, norm))
		} else if m, ok := st.Map.(*unityMap); ok && m != nil {
			uses.maps++
			b.Reset()
			unityMapCheck(&b, m)
			out = append(out, slimCheck{label: "the map of the story " + v.id, sum: sha256.Sum256([]byte(norm(b.String())))})
		}
	}
	step(int64(len(vs)), int64(len(vs)))
	return out, uses
}

// inkFilesCheck writes to b the hash of each part of v, a compiled-ink
// variant, read from its package as buildInk reads it, or that it can't
// be read, and adds to files each of v's story files, its parts and the
// tables and other JSON files read with them, by its name in the APK.
func inkFilesCheck(b *bytes.Buffer, v variant, files map[string]bool) {
	for _, k := range slices.Sorted(maps.Keys(v.pkg)) {
		files[inkEntry(v, k)] = true
	}
	shared, err := sharedFiles(v.archive)
	if err != nil {
		fmt.Fprintf(b, "its parts can't be read: %v\n", err)
	}
	for _, p := range v.ink {
		files[inkEntry(v, p)] = true
		if err != nil {
			continue
		}
		if data, err := shared.read(inkEntry(v, p), maxEntry); err != nil {
			fmt.Fprintf(b, "%q: can't be read\n", inkEntry(v, p))
		} else {
			fmt.Fprintf(b, "%q: %x\n", inkEntry(v, p), sha256.Sum256(data))
		}
	}
	if err == nil {
		shared.release()
	}
}

// pictureCheck writes to b each picture story st, of variant v, may
// show, by its file, and its bytes' hash, or that it can't be read, and
// adds each file to pics. It counts the pictures and any it cannot read.
// What it found of a picture that every language's story reads the same is
// kept in sums, and not read again for the next.
func pictureCheck(b *bytes.Buffer, v variant, st *story.Story, pics map[string]bool, sums map[string]string) (n, unreadable int) {
	check := func(file string, open func(string) ([]byte, error), same string) {
		pics[file] = true
		n++
		key := same + "\x00" + file
		sum := sums[key]
		if same == "" || sum == "" {
			sum = "can't be read"
			if data, err := open(file); err == nil {
				sum = fmt.Sprintf("%x", sha256.Sum256(data))
			}
			if same != "" {
				sums[key] = sum
			}
		}
		if sum == "can't be read" {
			unreadable++
		}
		fmt.Fprintf(b, "%q: %s\n", file, sum)
	}
	voices, files := storyPictures(v, st, st.Imgs())
	for _, f := range voices {
		check(f, st.Voices.Open, "")
	}
	if p := st.Picture; p != nil && p.Open != nil {
		same := "" // where each language's story reads its pictures by their names alone: xnbOpener's, nodesPicture's
		if v.readerEngine() == inkEngine {
			same = v.archive
		} else if _, ok := st.Engine.(*nodechat.Engine); ok {
			same = v.unity
		}
		for _, f := range files {
			check(f, p.Open, same)
		}
	} else {
		for _, f := range files {
			pics[f] = true
			fmt.Fprintf(b, "%q: no picture reader\n", f)
		}
		n, unreadable = n+len(files), unreadable+len(files)
	}
	return n, unreadable
}

// storyPictures is the file of every picture that st, the story of
// variant v, can put up, as pictureCheck reads them: the voices' ones,
// if they have a reader, and the others, of imgs, st's Imgs, among them.
func storyPictures(v variant, st *story.Story, imgs []string) (voices, files []string) {
	if vc := st.Voices; vc != nil && vc.Open != nil {
		for _, f := range append([]string{vc.Call}, speakerPictures(vc)...) {
			if f != "" {
				voices = append(voices, f)
			}
		}
	}
	files = imgs
	if st.Engine != nil {
		files = layers(files)
	}
	if p := st.Picture; p != nil && p.Open != nil {
		if code := lostCode(v.app.get(), v.app, st); code != nil {
			for _, cp := range code.pics {
				if cp.marker == p.Marker {
					files = append(files, cp.files(v.app)...)
				}
			}
		}
	}
	return voices, files
}

// speakerPictures is the picture of each of vc's speakers, by their ids
// in order.
func speakerPictures(vc *story.Voices) []string {
	var out []string
	for _, id := range slices.Sorted(maps.Keys(vc.Speakers)) {
		out = append(out, vc.Speakers[id].Picture)
	}
	return out
}

// confUsing is conf, an engine's stored configuration, as JSON, with
// the index of the package's files it was learned with narrowed to
// files, those its story shows and plays: of each list, each object
// whose "path" is a file not among them is left out, and a list so left
// empty is left out of its object. What else the engine learned of the
// package's files, as its counts of how names resolved, is kept, so a
// copy that resolves a name another way prints apart. conf as it is if
// it is not JSON.
func confUsing(conf []byte, files []string) []byte {
	var v any
	if json.Unmarshal(conf, &v) != nil {
		return conf
	}
	var narrow func(v any) any
	narrow = func(v any) any {
		switch x := v.(type) {
		case map[string]any:
			for k, e := range x {
				l, isList := e.([]any)
				n := narrow(e)
				if isList && len(l) > 0 && len(n.([]any)) == 0 {
					delete(x, k)
				} else {
					x[k] = n
				}
			}
		case []any:
			out := []any{}
			for _, e := range x {
				if o, ok := e.(map[string]any); ok {
					if p, ok := o["path"].(string); ok && !slices.Contains(files, p) {
						continue
					}
				}
				out = append(out, narrow(e))
			}
			return out
		}
		return v
	}
	b, err := json.Marshal(narrow(v))
	if err != nil {
		return conf
	}
	return b
}

// layers is files, an engine story's pictures, with each composite,
// "A + B", as its layers, A and B, each once, in order: what is kept of
// a package is the files of its layers.
func layers(files []string) []string {
	var out []string
	for _, f := range files {
		for _, l := range strings.Split(f, compositeSep) {
			if l = strings.TrimSpace(l); l != "" && !slices.Contains(out, l) {
				out = append(out, l)
			}
		}
	}
	return out
}

// soundCheck writes to b, for each of clips, story st's sound clips, its
// file and the hash of its bytes (or a note that it is unreadable), and
// adds each file to sounds.
func soundCheck(b *bytes.Buffer, st *story.Story, clips []string, sounds map[string]bool) {
	for _, file := range clips {
		sounds[file] = true
		if st.Sound == nil || st.Sound.Open == nil {
			fmt.Fprintf(b, "%q: no sound reader\n", file)
		} else if data, err := st.Sound.Open(file); err != nil {
			fmt.Fprintf(b, "%q: can't be read\n", file)
		} else {
			fmt.Fprintf(b, "%q: %x\n", file, sha256.Sum256(data))
		}
	}
}

// mapCheck writes to b what story st's map m is: its summary, the
// variables it reads, its picture drawn, as pixels, for the first
// maxMapRenders of its probes (mapProbes), and each file of the app its
// screen draws with for any of them (mapFiles), by its bytes' hash; and
// adds those files to files.
func mapCheck(b *bytes.Buffer, m *storyMap, st *story.Story, files map[string]bool) {
	fmt.Fprintf(b, "%s\n%q %q %t %q\n", m.summary(), m.ms.vars, m.unlock, m.never, m.lang)
	probes, all := mapProbes(m, st)
	fmt.Fprintf(b, "%d probes, all: %t\n", len(probes), all)
	if x := m.ms.ios; x != nil && x.kept == nil { // for its other languages too
		x.kept = m.ms.app.assets()
	}
	for _, vars := range probes[:min(len(probes), maxMapRenders)] {
		fmt.Fprintf(b, "%q ", m.key(vars))
		draw, done, err := m.draw(vars)
		if err != nil {
			fmt.Fprintf(b, "%v\n", err)
			continue
		}
		img := draw(mapWidth)
		done()
		fmt.Fprintf(b, "%v %x\n", img.Bounds(), sha256.Sum256(img.Pix))
	}
	used := mapFiles(m, probes, all)
	if m.ms.app.files != nil {
		app := m.ms.app.files()
		for _, f := range slices.Sorted(maps.Keys(used)) {
			data, err := app.read(f, maxEntry)
			fmt.Fprintf(b, "%q %x %t\n", f, sha256.Sum256(data), err == nil)
		}
		app.Close()
	}
	maps.Copy(files, used)
}

// unityMapCheck writes to b what the map m of a chat story of node graphs
// is: its places, and its picture with none, one and all of them open.
func unityMapCheck(b *bytes.Buffer, m *unityMap) {
	var refs []string
	if e := m.nodes(true); e != nil {
		for _, p := range e.AllPlaces() {
			fmt.Fprintf(b, "%q\n", p)
			refs = append(refs, p.Ref)
		}
	}
	for _, n := range []int{0, min(1, len(refs)), len(refs)} {
		img, err := m.picture(refs[:n])
		if err != nil {
			fmt.Fprintf(b, "%d: can't be drawn\n", n)
			continue
		}
		fmt.Fprintf(b, "%d: %v %x\n", n, img.Rect, sha256.Sum256(img.Pix))
	}
}

// inkMapUse is the check of story id's journey map m, a compiled-ink
// story's, its text read as norm reads it (playPrintAs); it counts m
// among uses' maps and adds its files to uses' map files.
func inkMapUse(m *inkMap, id string, uses *slimUses, norm func(string) string) slimCheck {
	uses.maps++
	var b bytes.Buffer
	inkMapCheck(&b, m, uses.mapFiles)
	return slimCheck{label: "the map of the story " + id, sum: sha256.Sum256([]byte(norm(b.String())))}
}

// inkMapCheck writes to b what a compiled-ink story's journey map m is:
// its layout, each of its files (the JSON file, the tiles and the path
// art) by its bytes' hash, and its picture drawn at inkMapJourneys; and
// adds those files to files.
func inkMapCheck(b *bytes.Buffer, m *inkMap, files map[string]bool) {
	fmt.Fprintf(b, "%+v\n", m.layout()) // fmt sorts its maps
	for _, f := range m.files() {
		files[f] = true
		data, err := m.read(f, maxEntry)
		fmt.Fprintf(b, "%q %x %t\n", f, sha256.Sum256(data), err == nil)
	}
	for _, vars := range inkMapJourneys(m) {
		fmt.Fprintf(b, "%q ", m.key(vars))
		data, mime, err := m.render(vars)
		if err != nil {
			fmt.Fprintf(b, "%v\n", err)
			continue
		}
		fmt.Fprintf(b, "%s %x\n", mime, sha256.Sum256(data))
	}
}

// inkMapJourneys are the three journeys slim draws map m at, its point
// ids ascending: to the lowest id, by the lowest three, and by every id
// to the end.
func inkMapJourneys(m *inkMap) []story.Vars {
	ids := slices.Sorted(maps.Keys(m.layout().Points))
	journey := func(n int) string {
		s := make([]string, min(n, len(ids)))
		for i := range s {
			s[i] = strconv.Itoa(ids[i])
		}
		return strings.Join(s, ",")
	}
	return []story.Vars{
		{journeyVar: journey(1)},
		{journeyVar: journey(3)},
		{journeyVar: journey(len(ids)), endedVar: float64(1)},
	}
}

// mapProbes are the values of st's variables slim tries map m with,
// each once: every way to give each of m's variables either no value or
// one a <<set>> of st's gives it, if those are at most maxProbes, and
// all is true; else, as mapFor tries them, a play's start and each value
// of each variable with the first of each other's.
func mapProbes(m *storyMap, st *story.Story) (probes []story.Vars, all bool) {
	values := make([][]any, len(m.ms.vars))
	ways := 1
	for i, n := range m.ms.vars {
		values[i] = st.SetValues(n)
		if ways *= len(values[i]) + 1; ways > maxProbes {
			ways = maxProbes + 1
		}
	}
	seen := map[string]bool{}
	add := func(vars story.Vars) {
		if k := m.key(vars); !seen[k] && len(probes) < maxProbes {
			seen[k] = true
			probes = append(probes, vars)
		}
	}
	if ways <= maxProbes {
		pick := make([]int, len(values)) // 0: unset; i: values[n][i-1]
		for {
			vars := story.Vars{}
			for i, p := range pick {
				if p > 0 {
					vars[m.ms.vars[i]] = values[i][p-1]
				}
			}
			add(vars)
			if !nextPick(pick, values) {
				return probes, true
			}
		}
	}
	add(story.Vars{})
	for i, n := range m.ms.vars {
		for _, x := range values[i] {
			vars := story.Vars{}
			for j, o := range m.ms.vars {
				if len(values[j]) > 0 {
					vars[o] = values[j][0]
				}
			}
			vars[n] = x
			add(vars)
		}
	}
	return probes, false
}

// nextPick moves pick, one choice for each of values (0 for none, k for
// its kth value), on to the next way to choose, as an odometer turns;
// false once every way is done.
func nextPick(pick []int, values [][]any) bool {
	for last := len(pick) - 1; last >= 0; last-- {
		if pick[last] < len(values[last]) {
			pick[last]++
			return true
		}
		pick[last] = 0
	}
	return false
}

// mapFiles is each file of the app map m's screen draws with on any of
// probes: its layout, each picture its code sets, as a phone in m's
// language takes them, each file those name in turn, and each font of
// its assets the code sets. Unless probes are all the values the story
// gives (mapProbes), it is also each resource the code holds as a
// number, and, if the code looks pictures up by name, every drawable:
// what values never tried may show.
func mapFiles(m *storyMap, probes []story.Vars, all bool) map[string]bool {
	if m.ms.ios != nil {
		return m.ipaMapFiles(probes, all)
	}
	out := map[string]bool{}
	t := m.tables()
	if t == nil || m.ms.app.files == nil {
		return out
	}
	app := m.ms.app.files()
	defer app.Close()
	seen := map[uint32]bool{}
	var walk func(id uint32)
	walk = func(id uint32) {
		if seen[id] || len(seen) > maxMapResources {
			return
		}
		seen[id] = true
		v, _, ok := t.Pick(id, m.lang)
		switch {
		case !ok:
		case v.Type == axml.TypeReference:
			walk(v.Data)
		case v.Type == axml.TypeString && strings.HasPrefix(v.Str, resPrefix):
			out[v.Str] = true
			if !strings.EqualFold(filepath.Ext(v.Str), xmlExt) {
				return
			}
			b, err := app.read(v.Str, maxEntry)
			if err != nil {
				return
			}
			if x, err := axml.Tree(b); err == nil {
				walkRefs(x, walk, 0)
			}
		}
	}
	walk(m.ms.layout)
	if !all {
		ids, byName := m.ms.scr.Resources()
		for _, id := range ids {
			walk(id)
		}
		if byName {
			for _, k := range t.Keys(drawableType) {
				walk(t.ID(drawableType, k))
			}
		}
	}
	for _, vars := range probes {
		fx := m.run(vars)
		if fx == nil {
			continue
		}
		for _, id := range slices.Sorted(maps.Keys(fx.Views)) {
			v := fx.Views[id]
			if v.Img && v.Pic != 0 {
				walk(v.Pic)
			}
			if v.Font != "" {
				out[assetsPrefix+strings.TrimPrefix(v.Font, zipSep)] = true
			}
		}
	}
	return out
}

// walkRefs calls walk with each resource an attribute of x, or of an
// element in it, refers to.
func walkRefs(x *axml.Element, walk func(uint32), depth int) {
	if x == nil || depth > maxDumpDepth {
		return
	}
	for _, a := range x.Attrs {
		if a.Type == axml.TypeReference {
			walk(a.Data)
		}
	}
	for _, k := range x.Kids {
		walkRefs(k, walk, depth+1)
	}
}

// printDiff is what differs between want and got, each a playPrint:
// "" if nothing does.
func printDiff(want, got []slimCheck) string {
	if len(want) != len(got) {
		return fmt.Sprintf("it has %d things to compare, not %d", len(got), len(want))
	}
	var diff []string
	for i := range want {
		if want[i] != got[i] {
			diff = append(diff, want[i].label)
		}
	}
	return strings.Join(diff, "; ")
}

// dumpValue writes all of v to b, for a hash, its maps in order, its
// functions as whether they are set, and a value of this package's
// types, a package's app, by its type alone; pointers on the way are
// those it is within, to stop at a cycle.
func dumpValue(b *bytes.Buffer, v reflect.Value, depth int, on map[uintptr]bool) {
	if depth > maxDumpDepth {
		b.WriteString("deep")
		return
	}
	switch v.Kind() {
	case reflect.Invalid:
		b.WriteString("nil")
	case reflect.Func, reflect.Chan, reflect.UnsafePointer:
		fmt.Fprintf(b, "%s %t", v.Kind(), v.IsNil())
	case reflect.Pointer:
		if v.IsNil() {
			b.WriteString("nil")
			return
		}
		if on[v.Pointer()] {
			b.WriteString("cycle")
			return
		}
		on[v.Pointer()] = true
		dumpValue(b, v.Elem(), depth+1, on)
		delete(on, v.Pointer())
	case reflect.Interface:
		if v.IsNil() {
			b.WriteString("nil")
			return
		}
		b.WriteString(v.Elem().Type().String())
		dumpValue(b, v.Elem(), depth+1, on)
	case reflect.Struct:
		t := v.Type()
		switch {
		case t == reflect.TypeFor[time.Time]():
			if v.CanInterface() {
				b.WriteString(v.Interface().(time.Time).UTC().Format(time.RFC3339Nano))
			}
			return
		case t.PkgPath() == "main":
			b.WriteString(t.String())
			return
		}
		b.WriteByte(chObject)
		for i := range t.NumField() {
			b.WriteString(t.Field(i).Name)
			b.WriteByte(chColon)
			dumpValue(b, v.Field(i), depth+1, on)
			b.WriteByte(chComma)
		}
		b.WriteByte(chObjectEnd)
	case reflect.Map:
		if v.IsNil() {
			b.WriteString("nil")
			return
		}
		type kv struct{ k, v string }
		var all []kv
		for it := v.MapRange(); it.Next(); {
			var kb, vb bytes.Buffer
			dumpValue(&kb, it.Key(), depth+1, on)
			dumpValue(&vb, it.Value(), depth+1, on)
			all = append(all, kv{kb.String(), vb.String()})
		}
		slices.SortFunc(all, func(a, b kv) int { return strings.Compare(a.k, b.k) })
		fmt.Fprintf(b, "map%d[", len(all))
		for _, e := range all {
			fmt.Fprintf(b, "%q:%q,", e.k, e.v)
		}
		b.WriteByte(chArrayEnd)
	case reflect.Slice, reflect.Array:
		if v.Kind() == reflect.Slice && v.IsNil() {
			b.WriteString("nil")
			return
		}
		fmt.Fprintf(b, "list%d[", v.Len())
		for i := range v.Len() {
			dumpValue(b, v.Index(i), depth+1, on)
			b.WriteByte(chComma)
		}
		b.WriteByte(chArrayEnd)
	case reflect.String:
		b.WriteString(strconv.Quote(v.String()))
	default:
		fmt.Fprintf(b, "%v", v)
	}
}

// slimKept is what a slim copy holds of its package's main APK: its
// files, of how many, and of them its story files, its code and
// layouts, its pictures and the files of its maps.
type slimKept struct {
	kept, total                           int
	story, code, pictures, sounds, mapped int
	left                                  slimList // the files left out
}

// count counts a file kept as kind.
func (k *slimKept) count(kind slimKind) {
	k.kept++
	switch kind {
	case keepStory:
		k.story++
	case keepCode:
		k.code++
	case keepPicture:
		k.pictures++
	case keepSound:
		k.sounds++
	case keepMap:
		k.mapped++
	}
}

// makeSlimDir creates missing destination directories with the same
// ownership and permission policy as their parents.
func makeSlimDir(dir string) error {
	info, err := os.Stat(dir)
	if err == nil {
		if !info.IsDir() {
			return fmt.Errorf("%s is not a directory", dir)
		}
		return nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	parent := filepath.Dir(dir)
	if err := makeSlimDir(parent); err != nil {
		return err
	}
	info, err = os.Stat(parent)
	if err != nil {
		return err
	}
	if err := os.Mkdir(dir, info.Mode().Perm()); err != nil {
		if errors.Is(err, os.ErrExist) {
			return makeSlimDir(dir)
		}
		return err
	}
	if err := inheritSlimOwner(dir, info); err != nil {
		os.Remove(dir)
		return err
	}
	return nil
}

// createSlimFile lets the kernel apply the umask to the destination
// directory's read and write permission bits.
func createSlimFile(name string) (*os.File, error) {
	dir, err := os.Stat(filepath.Dir(name))
	if err != nil {
		return nil, err
	}
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, dir.Mode().Perm()&0o666)
	if err != nil {
		return nil, err
	}
	if err := inheritSlimOwner(name, dir); err != nil {
		f.Close()
		os.Remove(name)
		return nil, err
	}
	return f, nil
}

// writeSlimTemp writes a slim copy, by write, to a new file in dest's
// folder, and is that file's path.
func writeSlimTemp(dest string, write func(io.Writer) (slimKept, error)) (string, slimKept, error) {
	f, err := createSlimFile(filepath.Join(filepath.Dir(dest), slimTemp+rand.Text()+filepath.Ext(dest)))
	if err != nil {
		return "", slimKept{}, err
	}
	kept, err := write(f)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(f.Name())
		return "", slimKept{}, err
	}
	return f.Name(), kept, nil
}

// writeSlim writes the slim copy of the package at pkg to w, keeping of
// it what its stories read, uses: if the package is an APK, the files of
// it they read; else, in the same zip, its main APK, so cut down, and,
// if a story has a map, the split APKs after it, cut down to what the
// map may draw with.
func writeSlim(pkg string, w io.Writer, uses slimUses) (slimKept, error) {
	return writeSlimStep(pkg, w, uses, nil)
}

// writeSlimStep is writeSlim, calling step, if it isn't nil, with how far
// into the package it has read, of its size: its files are read in
// their order in it, each kept one copied as it is reached.
func writeSlimStep(pkg string, w io.Writer, uses slimUses, step func(done, total int64)) (slimKept, error) {
	f, err := os.Open(pkg)
	if err != nil {
		return slimKept{}, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return slimKept{}, err
	}
	at := &stepReaderAt{r: f, size: info.Size()}
	zr, err := zip.NewReader(at, info.Size())
	if err != nil {
		return slimKept{}, err
	}
	at.step = step // from here on: the zip's directory, at its end, has been read
	zw := zip.NewWriter(w)
	var kept slimKept
	if data := zipData(zr); data != "" {
		kept, err = slimUnity(zr, zw, data, uses)
	} else if data := unityZipData(pkg); strings.Contains(data, "!") {
		kept, err = slimUnityAPKs(pkg, zr, zw, data, uses)
	} else if z := appView(zr); isAPK(z) { // an iPhone app's copy is in an APK's layout, which reads the same
		kept, err = slimAPK(z, zw, uses, true)
	} else {
		kept, err = slimSplits(zr, zw, uses)
	}
	if err != nil {
		return slimKept{}, err
	}
	return kept, closeSlim(zw)
}

// closeSlim finishes the slim copy zw, stamped with slimRevision.
func closeSlim(zw *zip.Writer) error {
	if err := zw.SetComment(slimStamp()); err != nil {
		return err
	}
	return zw.Close()
}

// stepReaderAt is r, of size bytes, calling step, if it isn't nil, with
// where each read of it ends: for a progress bar.
type stepReaderAt struct {
	r    io.ReaderAt
	size int64
	step func(done, total int64)
}

func (s *stepReaderAt) ReadAt(p []byte, off int64) (int, error) {
	n, err := s.r.ReadAt(p, off)
	if s.step != nil {
		s.step(off+int64(n), s.size)
	}
	return n, err
}

// slimSplits writes to zw the cut-down copy of z, a zip of split APKs.
func slimSplits(z *zip.Reader, zw *zip.Writer, uses slimUses) (slimKept, error) {
	main := mainAPK(z)
	if main == nil {
		return slimKept{}, errors.New("no base.apk or other .apk with assets/ in it")
	}
	var kept slimKept
	var left slimList
	for _, f := range z.File {
		if f != main && splitKeep(f.Name, uses) == keepNone {
			if !strings.HasSuffix(f.Name, zipSep) {
				left.Files = append(left.Files, f.Name)
			}
			continue
		}
		b, err := readEntry(f, maxNested)
		if err != nil {
			return slimKept{}, err
		}
		in, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
		if err != nil {
			return slimKept{}, fmt.Errorf("%s: can't be read as a package: %w", f.Name, err)
		}
		var apk bytes.Buffer
		aw := zip.NewWriter(&apk)
		k, err := slimAPK(in, aw, uses, f == main)
		if err != nil {
			return slimKept{}, fmt.Errorf("%s: %w", f.Name, err)
		}
		if err := aw.Close(); err != nil {
			return slimKept{}, err
		}
		if f == main {
			kept = k
			left.Textures, left.JSON = k.left.Textures, k.left.JSON
		}
		if len(k.left.Files) > 0 {
			if left.In == nil {
				left.In = map[string][]string{}
			}
			left.In[f.Name] = k.left.Files
		}
		if err := copyEntry(zw, f.Name, bytes.NewReader(apk.Bytes())); err != nil {
			return slimKept{}, err
		}
	}
	kept.left = left
	return kept, nil
}

// splitKeep is what slim keeps the file name of a zip of split APKs as,
// other than its main APK, for stories that read uses of it: a split
// APK, at its top, if a story has a map, or a processor's if a
// compiled-ink story's dates are in the app's code.
func splitKeep(name string, uses slimUses) slimKind {
	if uses.dated && isABISplit(name) {
		return keepCode
	}
	if uses.maps > 0 && !strings.Contains(name, zipSep) && strings.EqualFold(filepath.Ext(name), ".apk") {
		return keepMap
	}
	return keepNone
}

// slimAPK writes to zw the files of the APK z that its stories read,
// uses, in its order: if it is the main APK, its manifest, resource
// table, story files (and every compiled-ink part, and the JSON files
// read with them, of a package with a compiled-ink story), code and
// layouts if its story's code is read, pictures (and the textures a
// compiled-ink story's picture names resolve among), and sound clips;
// and of any APK, the files of a map, and the code a compiled-ink story's
// dates are in.
func slimAPK(z *zip.Reader, zw *zip.Writer, uses slimUses, main bool) (slimKept, error) {
	var names []string
	for _, f := range z.File {
		if a, ok := strings.CutPrefix(f.Name, assetsPrefix); ok && readsAsset(a) {
			names = append(names, a)
		}
	}
	code := main && hasCode(names)
	var kept slimKept
	for _, f := range z.File {
		if strings.HasSuffix(f.Name, zipSep) {
			continue
		}
		kept.total++
		kind := apkKeep(f.Name, main, code, uses, func(asset string) bool { return keptInkPart(f, asset, uses) })
		if kind == keepNone {
			kept.left.Files = append(kept.left.Files, f.Name)
			if main && len(uses.story) > 0 {
				kept.left.noteContents(f)
			}
			continue
		}
		kept.count(kind)
		r, err := f.Open()
		if err != nil {
			return slimKept{}, fmt.Errorf("%s: %w", f.Name, err)
		}
		err = copyEntry(zw, f.Name, r)
		r.Close()
		if err != nil {
			return slimKept{}, fmt.Errorf("%s: %w", f.Name, err)
		}
	}
	return kept, nil
}

// slimKind is what slim keeps a file of a package as, as slimKept
// counts it, or keepNone for a file it leaves out.
type slimKind int

const (
	keepNone    slimKind = iota
	keepBase             // an APK's manifest and resource table
	keepStory            // a story file, or a Unity build's scene or asset file
	keepCode             // code, and an APK's layouts
	keepPicture          // a picture, or a Unity build's resource file of pictures
	keepSound            // a sound clip
	keepMap              // a file a map draws with, or an APK split kept for one
)

// catalog is whether any used picture comes out of an iPhone app's asset
// catalog, then kept whole.
func (u slimUses) catalog() bool {
	for f := range u.pics {
		if strings.HasPrefix(f, ipaCatalogFile+zipSep) {
			return true
		}
	}
	return false
}

// apkKeep is what slim keeps the file name of an APK as, for stories
// that read uses of it: main if it is the package's main APK, code if
// its story's code is read; inkPart, called only for a file of its
// assets/ that none of the rules before it keeps, with its name in
// them, reports whether it is a compiled-ink part kept (keptInkPart),
// known by its contents.
func apkKeep(name string, main, code bool, uses slimUses, inkPart func(asset string) bool) slimKind {
	asset, isAsset := strings.CutPrefix(name, assetsPrefix)
	switch {
	case name == manifestFile || name == tableFile || main && (name == ipaInfo || strings.HasSuffix(name, ipaLang+zipSep+ipaNames)):
		return keepBase
	case main && (isAsset && readsAsset(asset) || uses.story[name] || inkPart(asset)):
		return keepStory
	case code && (isDex(name) || name == ipaCode || strings.HasPrefix(name, layoutPrefix) || strings.HasPrefix(name, ipaNibs)):
		return keepCode
	case uses.dated && isAssemblyStore(name):
		return keepCode
	case main && (uses.pics[name] || uses.looked[name] || name == ipaCatalogFile && uses.catalog()):
		return keepPicture
	case main && uses.sounds[name]:
		return keepSound
	case uses.maps > 0 && uses.mapFiles[name]:
		return keepMap
	}
	return keepNone
}

// unityKeep is what slim keeps the file name, by its place in a zip, of
// a Unity build whose data folder is data there as, if its stories open
// it: an Android build's manifest or a macOS app's Info.plist; its code, .NET's or IL2CPP's, its
// metadata and native library; a resource file of pictures; or else a
// scene or asset file.
func unityKeep(data, name string) slimKind {
	switch {
	case name == manifestFile, path.Base(name) == ipaInfo, path.Base(name) == ipaNames:
		return keepBase
	case isUnityCode(data, name) || isIL2CPPCode(data, name):
		return keepCode
	case slices.Contains(unityStreamExts, strings.ToLower(path.Ext(name))):
		return keepPicture
	}
	return keepStory
}

// keptInkPart reports whether f, at asset in its APK's assets/ ("" if
// it is not in them), is a compiled-ink part, as findInk finds them, of
// a package with a compiled-ink story, uses: every part is kept, those
// of a language with no strings table too, so that the copy's notes on
// the parts left out are the package's.
func keptInkPart(f *zip.File, asset string, uses slimUses) bool {
	return len(uses.story) > 0 && strings.HasPrefix(f.Name, assetsPrefix) && sniffsAsset(asset) && isInkPart(f)
}

// slimUnity writes to zw the files of z, a zipped Unity build whose
// data folder is data, that its stories opened, uses.unity, in its
// order, each whole: stored if it is stored in z, which storyengine
// reads where it is, else deflated; and the file that holds the app's id
// and version (unityMeta), an Android package's manifest or a macOS
// app's Info.plist. A copy without the latter, made before slim kept it,
// plays the same, and only gets no downloaded fix files, so it raised no
// slimRevision.
func slimUnity(z *zip.Reader, zw *zip.Writer, data string, uses slimUses) (slimKept, error) {
	var kept slimKept
	about := unityAppInfo(data)
	for _, f := range z.File {
		if strings.HasSuffix(f.Name, zipSep) {
			continue
		}
		kept.total++
		if !uses.unity[f.Name] && (about == "" || !strings.EqualFold(f.Name, about)) {
			kept.left.Files = append(kept.left.Files, f.Name)
			continue
		}
		kept.count(unityKeep(data, f.Name))
		if err := copyWhole(zw, f.Name, f); err != nil {
			return slimKept{}, err
		}
	}
	return kept, nil
}

// copyWhole writes f to zw as name, whole: stored if it is stored,
// which storyengine reads where it is, else deflated.
func copyWhole(zw *zip.Writer, name string, f *zip.File) error {
	method := zip.Deflate
	if f.Method == zip.Store {
		method = zip.Store
	}
	r, err := f.Open()
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	err = copyEntryAs(zw, name, method, r)
	r.Close()
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// slimUnityAPKs writes to zw the slim copy of z, the zip of split APKs
// at pkg whose main APK holds the data folder of a Unity build, data
// (APK!DIR): one APK, flat, of the files of its APKs that its stories
// opened, uses.unity, by APK!NAME, each whole at its name in its APK, as
// slimUnity copies them, and the main APK's manifest, which holds the
// app's id. So the copy is read as an APK is, its data folder DIR. The
// files left out are listed by the names they would have in it, as if
// its APKs were one: of each APK, the main one first, each file not kept
// there, and each of the zip's own files that is no APK.
func slimUnityAPKs(pkg string, z *zip.Reader, zw *zip.Writer, data string, uses slimUses) (slimKept, error) {
	main, dir, _ := strings.Cut(data, "!")
	var kept slimKept
	written, left := map[string]bool{}, map[string]bool{}
	var leftOut []string
	leave := func(name string) {
		kept.total++
		if !left[strings.ToLower(name)] {
			left[strings.ToLower(name)] = true
			leftOut = append(leftOut, name)
		}
	}
	files := slices.Clone(z.File)
	slices.SortStableFunc(files, func(a, b *zip.File) int { // the main APK first
		return boolRank(!strings.EqualFold(a.Name, main)) - boolRank(!strings.EqualFold(b.Name, main))
	})
	for _, f := range files {
		if strings.HasSuffix(f.Name, zipSep) {
			continue
		}
		isMain := strings.EqualFold(f.Name, main)
		if !strings.EqualFold(path.Ext(f.Name), ".apk") {
			if !uses.unity[f.Name] {
				leave(f.Name)
				continue
			}
			kept.total++
			kept.count(unityKeep(dir, f.Name))
			written[strings.ToLower(f.Name)] = true
			if err := copyWhole(zw, f.Name, f); err != nil {
				return slimKept{}, err
			}
			continue
		}
		opened := isMain
		for name := range uses.unity {
			opened = opened || strings.HasPrefix(name, f.Name+"!")
		}
		if !opened {
			names := splitNames(pkg, f)
			if names == nil {
				leave(f.Name)
			}
			for _, n := range names {
				if !strings.HasSuffix(n, zipSep) {
					leave(n)
				}
			}
			continue
		}
		b, err := readEntry(f, maxNested)
		if err != nil {
			return slimKept{}, fmt.Errorf("%s: %w", f.Name, err)
		}
		in, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
		if err != nil {
			return slimKept{}, fmt.Errorf("%s: can't be read as a package: %w", f.Name, err)
		}
		for _, e := range in.File {
			if strings.HasSuffix(e.Name, zipSep) {
				continue
			}
			if written[strings.ToLower(e.Name)] || !uses.unity[f.Name+"!"+e.Name] && !(isMain && e.Name == manifestFile) {
				leave(e.Name)
				continue
			}
			kept.total++
			kept.count(unityKeep(dir, e.Name))
			written[strings.ToLower(e.Name)] = true
			if err := copyWhole(zw, e.Name, e); err != nil {
				return slimKept{}, fmt.Errorf("%s: %w", f.Name, err)
			}
		}
	}
	for _, n := range leftOut {
		if !written[strings.ToLower(n)] {
			kept.left.Files = append(kept.left.Files, n)
		}
	}
	return kept, nil
}

// boolRank is 1 for true, 0 for false.
func boolRank(b bool) int {
	if b {
		return 1
	}
	return 0
}

// writeSlimBuild writes to w the slim copy of the Unity build unpacked
// in the folder dir, whose data folder is data, at at in the copy: a
// zip of the files its stories opened, uses.unity, by their paths from
// data, each whole and stored, so read where it is, as from the folder:
// those of data, and those beside it, as an IL2CPP build's library, at
// their places beside it in the copy. Its total is of
// the files in dir, the build's folder or its macOS app.
// It calls step, if it isn't nil, with the bytes of them copied, of
// their total.
func writeSlimBuild(dir, data, at string, w io.Writer, uses slimUses, step func(done, total int64)) (slimKept, error) {
	var kept slimKept
	root := data // the folder the copy holds, at at in it
	for range strings.Split(at, zipSep) {
		root = filepath.Dir(root)
	}
	err := filepath.WalkDir(dir, func(file string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			kept.total++
			if rel, err := filepath.Rel(data, file); err != nil || !uses.unity[filepath.ToSlash(rel)] {
				kept.left.Files = append(kept.left.Files, filepath.ToSlash(mustRel(root, file)))
			}
		}
		return err
	})
	if err != nil {
		return slimKept{}, err
	}
	var total, copied int64
	for rel := range uses.unity {
		if info, err := os.Stat(filepath.Join(data, filepath.FromSlash(rel))); err == nil {
			total += info.Size()
		}
	}
	zw := zip.NewWriter(w)
	for _, rel := range slices.Sorted(maps.Keys(uses.unity)) {
		if step != nil {
			step(copied, total)
		}
		name := path.Join(at, rel) // a file beside the data folder, as an IL2CPP build's library, by its place in the copy
		if name == ".." || strings.HasPrefix(name, "../") {
			return slimKept{}, fmt.Errorf("%s: outside the build's folder", rel)
		}
		kept.count(unityKeep(at, name))
		f, err := os.Open(filepath.Join(data, filepath.FromSlash(rel)))
		if err != nil {
			return slimKept{}, fmt.Errorf("%s: %w", name, err)
		}
		if info, err := f.Stat(); err == nil {
			copied += info.Size()
		}
		err = copyEntryAs(zw, name, zip.Store, f)
		f.Close()
		if err != nil {
			return slimKept{}, fmt.Errorf("%s: %w", name, err)
		}
	}
	if step != nil {
		step(total, total)
	}
	return kept, closeSlim(zw)
}

// slimUnsupportedDir is the kind of Unity build whose data folder is
// data, if slim doesn't support it: one with no .NET code right in its
// Managed folder whose IL2CPP code can't be copied (slimIL2CPPGap); ""
// else.
func slimUnsupportedDir(data string) string {
	entries, _ := os.ReadDir(data)
	code := false
	for _, e := range entries {
		if !e.IsDir() || !strings.EqualFold(e.Name(), unityCode) {
			continue
		}
		dlls, _ := os.ReadDir(filepath.Join(data, e.Name()))
		code = code || slices.ContainsFunc(dlls, func(c os.DirEntry) bool {
			return c.Type().IsRegular() && strings.EqualFold(filepath.Ext(c.Name()), unityCodeExt)
		})
	}
	return slimIL2CPPGap(filepath.ToSlash(data), code, dirHas(data))
}

// treeSize is the size of all the files under dir.
func treeSize(dir string) (int64, error) {
	var n int64
	err := filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		info, err := d.Info()
		if err == nil {
			n += info.Size()
		}
		return err
	})
	return n, err
}

// mustRel is the path of target from base, which holds it.
func mustRel(base, target string) string {
	rel, err := filepath.Rel(base, target)
	if err != nil {
		return target
	}
	return rel
}

// cutSuffixFold is s without its suffix suffix, whatever its case, and
// whether s ends in it.
func cutSuffixFold(s, suffix string) (string, bool) {
	if len(s) > len(suffix) && strings.EqualFold(s[len(s)-len(suffix):], suffix) {
		return s[:len(s)-len(suffix)], true
	}
	return s, false
}

// isUnityCode reports whether name, in a zip, is an assembly of the
// code of the Unity build whose data folder is data: a .dll right in its
// Managed/ folder, as openUnity reads them.
func isUnityCode(data, name string) bool {
	rest, ok := strings.CutPrefix(strings.ToLower(name), strings.ToLower(data+zipSep+unityCode+zipSep))
	return ok && !strings.Contains(rest, zipSep) && strings.HasSuffix(rest, unityCodeExt)
}

// isIL2CPPCode reports whether name, in a zip, is the IL2CPP code of
// the Unity build whose data folder is data: its metadata, in the data
// folder as il2cppFiles finds it, or a native library il2cppFiles reads,
// anywhere in the zip.
func isIL2CPPCode(data, name string) bool {
	lower := strings.ToLower(name)
	for _, m := range il2cppMetadata {
		if lower == strings.ToLower(data+zipSep+m) {
			return true
		}
	}
	base := path.Base(lower)
	return base == strings.ToLower(il2cppAndroidLib) || base == strings.ToLower(il2cppLinuxLib) ||
		ipaUnity(data) != "" && strings.HasSuffix(name, "/"+il2cppIPhoneLib)
}

// copyEntry writes the file name, read from r, to zw: deflated, but a
// PNG or JPEG stored; with no time, for a deterministic copy.
func copyEntry(zw *zip.Writer, name string, r io.Reader) error {
	method := zip.Deflate
	if slices.Contains(storedExts, strings.ToLower(filepath.Ext(name))) {
		method = zip.Store
	}
	return copyEntryAs(zw, name, method, r)
}

// copyEntryAs writes the file name, read from r, to zw by method, with
// no time, for a deterministic copy.
func copyEntryAs(zw *zip.Writer, name string, method uint16, r io.Reader) error {
	w, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: method})
	if err != nil {
		return err
	}
	_, err = io.Copy(w, r)
	return err
}

// copyFixFiles copies the fix files of the package at pkg beside its
// slim copy at dest, named for it; it is how many it copied, and a note
// on each it left, as a file of that name is there with other fixes.
func copyFixFiles(pkg, dest string) (int, []string) {
	files := fixFilesOf(pkg)
	n := 0
	var notes []string
	for _, code := range slices.Sorted(maps.Keys(files)) {
		to := filepath.Join(filepath.Dir(dest), filepath.Base(dest)+fixInfix+code+".json")
		b, err := os.ReadFile(files[code])
		if err != nil {
			notes = append(notes, fmt.Sprintf("%s: can't be read, not copied", files[code]))
			continue
		}
		if old, err := os.ReadFile(to); err == nil {
			if !bytes.Equal(old, b) {
				notes = append(notes, fmt.Sprintf("%s: left as it is, as it differs from %s", to, filepath.Base(files[code])))
			}
			continue
		}
		f, err := createSlimFile(to)
		if err == nil {
			_, err = f.Write(b)
			err = errors.Join(err, f.Close())
			if err != nil {
				os.Remove(to)
			}
		}
		if err != nil {
			notes = append(notes, fmt.Sprintf("%s: can't be written: %v", to, err))
			continue
		}
		n++
	}
	return n, notes
}
