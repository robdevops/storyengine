package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/robdevops/storyengine/story"
)

// After a slim copy of a package file is written, slim says the package
// can now be deleted, with the rm command to do it (slimRmHint): the
// copy plays the same, and is read in its place. With -delete, it
// deletes the package itself, once the copy, in its place, reads back
// with the same stories and nothing it left out that they read
// (slimReadBack). Of a package the server reads, whose copy is not
// beside it (slimNotBeside), it says to keep it instead, and -delete
// keeps it, as the server would go on reading the package and lose its
// game without it. It never deletes anything else: a slim copy is never
// slimmed, nor is a package whose copy would be the package itself; fix
// files stay where they are, the package's beside it, the copy's beside
// the copy; a Unity build's folder is kept whole; and of a package that
// is a symbolic link, only the link is deleted (os.Remove), so the file
// it links to stays, which slim says.

// slimWebKeep says what the full package is still good for, once its
// slim copy is written, for a package whose stories the web player
// plays (webPlays): it plays the copy too, but in its own plain look
// (web/README.md).
const slimWebKeep = "keep it if you want the web player to show the app's own look, music and sounds"

// slimRemove deletes a package -delete deletes: a file, or a symbolic
// link, not what it links to. Tests set it to fail.
var slimRemove = os.Remove

// slimKeepOnFail is fail, the line for src not slimmed, followed, with
// -delete, by the line that says src is kept.
func slimKeepOnFail(src string, o slimFlags, out io.Writer, fail func(string, ...any) int) func(string, ...any) int {
	if !o.delete {
		return fail
	}
	return func(format string, a ...any) int {
		code := fail(format, a...)
		fmt.Fprintf(out, "%s: not deleted, as no copy of it was written\n", src)
		return code
	}
}

// slimAfter says, once job's copy is in its place, that its package can
// be deleted, or, with -delete, deletes it, if the copy, checked before
// it was moved there as checked, reads back the same (slimReadBack), and
// all its fix files were copied beside it, fixNote saying which were
// not; it is the exit code, 1 if the package was to be deleted and
// wasn't.
func slimAfter(job slimJob, checked os.FileInfo, fixNote []string, out io.Writer) int {
	if !job.fixes { // a Unity build unpacked into a folder
		if job.delete {
			fmt.Fprintf(out, "%s: not deleted, as slim -delete deletes a package file, not a build's folder\n", job.src)
		}
		return 0
	}
	target := slimLinkTarget(job.src)
	away := slimNotBeside(job)
	if !job.delete {
		switch {
		case away != "":
			fmt.Fprintf(out, "%s: keep it, as %s\n", job.src, away)
		case len(fixNote) == 0:
			fmt.Fprintln(out, slimRmHint(job, target))
		}
		return 0
	}
	keep := func(format string, a ...any) int {
		fmt.Fprintf(out, "%s: not deleted, as %s\n", job.src, fmt.Sprintf(format, a...))
		return 1
	}
	if away != "" {
		return keep("%s", away)
	}
	if len(fixNote) > 0 {
		return keep("not all its fix files are beside its copy")
	}
	if err := slimReadBack(job, checked); err != nil {
		return keep("its copy %s does not read back the same: %v", job.dest, err)
	}
	forgetSharedPkg(job.src) // not held open: Windows deletes no open file
	if err := slimRemove(job.src); err != nil {
		fmt.Fprintf(out, "%s: can't be deleted: %v\n", job.src, err)
		return 1
	}
	if target != "" {
		fmt.Fprintf(out, "%s: deleted, the link only: %s, which it linked to, is kept\n", job.src, target)
	} else {
		fmt.Fprintf(out, "%s: deleted\n", job.src)
	}
	return 0
}

// serverFolder reports whether the server reads the package files in
// dir: the stories folder, or a game's folder in it.
func serverFolder(dir string) bool {
	abs, err := filepath.Abs(dir)
	return err == nil && (isStoriesFolder(abs) || isStoriesFolder(filepath.Dir(abs)))
}

// slimNotBeside is why job's package is still needed, though its copy
// is written: it is in a folder the server reads (serverFolder) and the
// copy is not beside it, so the server would not read the copy in its
// place, and deleting the package would take its game away; "" if not.
func slimNotBeside(job slimJob) string {
	if !serverFolder(filepath.Dir(job.src)) {
		return ""
	}
	a, err1 := os.Stat(filepath.Dir(job.src))
	b, err2 := os.Stat(filepath.Dir(job.dest))
	if err1 == nil && err2 == nil && os.SameFile(a, b) {
		return ""
	}
	return fmt.Sprintf("its copy %s is not beside it, where the server would read the copy in its place", job.dest)
}

// statHeld is the FileInfo of the file at path, taken from the file
// held open, so that os.SameFile can still tell it once it is renamed:
// on Windows, os.Stat keeps only the path, and SameFile reads the file's
// id later through it, when it names no file any more.
func statHeld(path string) (os.FileInfo, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err == nil {
		os.SameFile(info, info) // and its id read now, while path names it, where Stat leaves it for later
	}
	return info, err
}

// slimRmHint is the line that says job's package can now be deleted,
// with the command to do it, as typed where slim was run; target is the
// file the package links to, if it is a symbolic link.
func slimRmHint(job slimJob, target string) string {
	line := "you can now safely run rm " + shellQuote(job.src)
	var why []string
	if target != "" {
		why = append(why, "it deletes the link, not "+target+", which it links to")
	}
	if slices.ContainsFunc(job.full, webPlays) {
		why = append(why, slimWebKeep)
	}
	if len(why) > 0 {
		line += " (" + strings.Join(why, "; ") + ")"
	}
	return line
}

// webPlays reports whether the web player plays v's story: a waypoints,
// Twee or node-graph story; not one of a Unity build, nor compiled ink.
func webPlays(v variant) bool {
	switch v.readerEngine() {
	case waypointsEngine, tweeEngine, graphEngine:
		return true
	}
	return false
}

// slimLinkTarget is the file the symbolic link at path links to, as it
// resolves; "" if path is no link.
func slimLinkTarget(path string) string {
	info, err := os.Lstat(path)
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		return ""
	}
	if to, err := filepath.EvalSymlinks(path); err == nil {
		return to
	}
	to, _ := os.Readlink(path)
	return to
}

// slimReadBack checks job's copy, in its place, before its package is
// deleted: it must be the file checked before it was moved there,
// checked, not the package itself, hold the same stories, by their ids,
// each of them read, and leave out nothing they read (slimLeftOut).
func slimReadBack(job slimJob, checked os.FileInfo) error {
	info, err := os.Stat(job.dest)
	if err != nil {
		return err
	}
	if !os.SameFile(checked, info) {
		return errors.New("it is not the file slim checked")
	}
	if src, err := os.Stat(job.src); err != nil || os.SameFile(src, info) {
		return errors.New("it is the package itself")
	}
	vs, _ := job.reread(job.dest)
	if len(vs) != len(job.full) {
		return fmt.Errorf("it holds %s, the package %d", plural(len(vs), "story", "stories"), len(job.full))
	}
	for i := range vs {
		if vs[i].id != job.full[i].id {
			return errors.New("its stories are not the package's")
		}
		vs[i].archive = job.dest // already read from it: this is the archive slimCopyCheck names
	}
	var bad error
	needs := slimCopyCheck(vs, func() []*story.Story {
		sts := make([]*story.Story, len(vs))
		for i, v := range vs {
			st, err := readVariant(v)
			if err != nil && bad == nil {
				bad = fmt.Errorf("a story can't be read: %v", err)
			}
			sts[i] = st
		}
		return sts
	})
	if bad != nil {
		return bad
	}
	if n := slimLeftOutNote(job.dest, needs); n != "" {
		return errors.New(strings.TrimPrefix(n, job.dest+": "))
	}
	return nil
}

// shellQuote is path as typed to a POSIX shell: as it is if it holds
// only letters, digits and _ . / + - : , @, else in single quotes, a
// single quote in it closing them, escaped, and opening them again; one
// starting with - starts with ./, so as not to be read as a flag.
func shellQuote(path string) string {
	if strings.HasPrefix(path, "-") {
		path = "./" + path
	}
	safe := path != ""
	for _, r := range path {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("_./+-:,@", r)) {
			safe = false
			break
		}
	}
	if safe {
		return path
	}
	return "'" + strings.ReplaceAll(path, "'", `'\''`) + "'"
}
