package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// officialOnly is whether game packages are refused that aren't official
// Android ones: signed with a certificate of a maker in makers, and
// unchanged since. The web player has the same switch, OFFICIAL.
var officialOnly = true

// notOfficial starts why a package that isn't official is not read.
const notOfficial = "refused: "

// iphoneRefused is why an iPhone package is not read while officialOnly:
// nothing in it shows whether it is official.
const iphoneRefused = notOfficial + "an iPhone package: storyengine reads a game's official Android package"

// refusal is why the package at path is not read, "" if it is.
func refusal(path string) string {
	if officialOnly {
		if why := unofficial(path); why != "" {
			return why
		}
	}
	if isOnly32(path) {
		return only32Text
	}
	return ""
}

// isRefusedNote reports whether the note n says a package is refused.
func isRefusedNote(n string) bool {
	return strings.HasSuffix(n, ": "+only32Text) || strings.Contains(n, ": "+notOfficial)
}

// judged is what unofficial found of a package file, as it was then: a
// start asks several times, and the whole file is read for each answer.
var judged = struct {
	sync.Mutex
	m map[string]judgement
}{m: map[string]judgement{}}

type judgement struct {
	size int64
	at   time.Time
	why  string
}

// unofficial is why the package at path is not an official one, "" if it
// is, or if it is no phone's app: an author's zip, or a computer's build.
func unofficial(path string) string {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return ""
	}
	judged.Lock()
	j, ok := judged.m[path]
	judged.Unlock()
	if ok && j.size == info.Size() && j.at.Equal(info.ModTime()) {
		return j.why
	}
	why := judge(path, makers)
	judged.Lock()
	judged.m[path] = judgement{info.Size(), info.ModTime(), why}
	judged.Unlock()
	return why
}

// isAppFile reports whether f is one that signerNotes knows an app by, or
// an APK in a zip of them: it then checks their signature.
func isAppFile(f *zip.File) bool {
	return f.Name == manifestFile || f.Name == "classes.dex" || strings.EqualFold(filepath.Ext(f.Name), ".apk") && !strings.HasPrefix(f.Name, assetsPrefix)
}

// judge is unofficial of the makers ms, read from the file. A slim copy
// has no signature: one of a game of ms is taken for official, as slim
// makes none of another package.
func judge(path string, ms []maker) string {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return "" // for its reader to say
	}
	defer zr.Close()
	has := func(is func(name string) bool) bool {
		return slices.ContainsFunc(zr.File, func(f *zip.File) bool { return is(f.Name) })
	}
	slim := strings.HasPrefix(zr.Comment, slimStampPrefix)
	if ipaRoot(zipNames(&zr.Reader)) != "" || slim && has(func(n string) bool { return n == ipaInfo }) {
		return iphoneRefused
	}
	// An app's own files, or APKs, are in it: else it is an author's zip
	// or a computer's Unity build.
	assets := has(func(n string) bool { return strings.HasPrefix(n, assetsPrefix) })
	if slim {
		app := readApp(path) // the main APK's, of a zip of them
		apks := has(func(n string) bool { return strings.EqualFold(filepath.Ext(n), ".apk") })
		if app == "" && !assets && !apks || app != "" && makerOf(ms, []string{app}, nil) != nil {
			return ""
		}
		return notOfficial + "a slim copy of a game with no known maker"
	}
	// Any maker's certificate will do, whatever the app is called.
	all := maker{apps: []string{""}}
	for _, m := range ms {
		all.certs = append(all.certs, m.certs...)
	}
	warning, note := signerNotes([]maker{all}, path, nil)
	if warning == "" {
		if assets && note == "" && !slices.ContainsFunc(zr.File, isAppFile) {
			return notOfficial + "not an official copy: it isn't signed"
		}
		return ""
	}
	return notOfficial + strings.TrimPrefix(warning, path+": warning: ")
}
