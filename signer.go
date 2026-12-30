package main

import (
	"archive/zip"
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/robdevops/storyengine/internal/apksig"
	"github.com/robdevops/storyengine/story"
)

// maker is who makes some of the supported games: how its Android apps'
// package ids start, the titles of its games, and the SHA-256 of each
// certificate it signs its apps with.
type maker struct {
	apps, titles, certs []string
}

// makerOf is the maker in ms of an app that has one of the package ids
// apps, or, for one under another id, of the game of sts; nil if none is.
func makerOf(ms []maker, apps []string, sts []*story.Story) *maker {
	for i, m := range ms {
		for _, p := range m.apps {
			if slices.ContainsFunc(apps, func(app string) bool { return strings.HasPrefix(strings.ToLower(app), p) }) {
				return &ms[i]
			}
		}
	}
	for i, m := range ms {
		for _, t := range m.titles {
			if slices.ContainsFunc(sts, func(st *story.Story) bool { return key(st.Title) == key(t) }) {
				return &ms[i]
			}
		}
	}
	return nil
}

// slimUnsigned ends the note on a slim copy of a supported game, shown
// without -vv too: nothing tells whether such a copy was changed.
const slimUnsigned = ": a slim copy has no signature: run storyengine check on the full package to see whether it is official"

// signerNotes says of the Android package at pkg, whose stories sts are,
// what its signatures tell. warning is that it is a game of a maker in
// ms, but not as the maker signed it. note is anything more to say:
// that this isn't known, or that it is official. Both are "" for a
// package that is no Android app.
func signerNotes(ms []maker, pkg string, sts []*story.Story) (warning, note string) {
	f, err := os.Open(pkg)
	if err != nil {
		return "", ""
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", ""
	}
	z, err := zip.NewReader(f, info.Size())
	if err != nil {
		return "", ""
	}
	app := strings.EqualFold(filepath.Ext(pkg), ".apk")
	var apks []*zip.File
	for _, f := range z.File {
		app = app || f.Name == manifestFile || f.Name == "classes.dex"
		if strings.EqualFold(filepath.Ext(f.Name), ".apk") && !strings.HasPrefix(f.Name, assetsPrefix) {
			apks = append(apks, f)
		}
	}
	if !app && len(apks) == 0 {
		return "", "" // an author's zip, a Unity build or an iPhone app
	}
	ids := []string{readApp(pkg), metaOf(z).id}
	unknown := func() string {
		if !slices.ContainsFunc(ids, func(id string) bool { return id != "" }) {
			return "" // no app to speak of: only files as one has them
		}
		return pkg + ": whether it is official isn't known: it isn't signed"
	}
	if comment, ok := zipComment(pkg); ok && strings.HasPrefix(comment, slimStampPrefix) { // its name alone is no proof
		if makerOf(ms, ids, sts) == nil {
			return "", unknown()
		}
		return "", pkg + slimUnsigned
	}
	// Files that storyengine reads from the zip itself, as it would an
	// app's or an iPhone app's, are in no APK in it, so none signs them.
	own := app || isAPK(appView(z)) || zipData(z) != ""
	type part struct {
		name string
		r    io.ReaderAt
		size int64
		err  error
	}
	parts := []part{{"", f, info.Size(), nil}}
	if !own {
		parts = nil
	}
	for _, a := range apks {
		r, size, err := apkIn(f, a)
		if !own {
			parts = append(parts, part{a.Name + ": ", r, size, err})
		}
		if err != nil {
			continue
		}
		if az, err := zip.NewReader(r, size); err == nil {
			ids = append(ids, metaOf(az).id)
		}
	}
	m := makerOf(ms, ids, sts)
	known := func(cert string) bool { return m != nil && slices.Contains(m.certs, cert) }
	var certs []string
	wrong, cant := "", ""
	for _, p := range parts {
		if p.err != nil {
			cant = cmp.Or(cant, p.err.Error())
			continue
		}
		got, err := apksig.Check(p.r, p.size, known)
		for _, c := range got {
			if !slices.Contains(certs, c) {
				certs = append(certs, c)
			}
		}
		switch {
		case err == nil || m == nil:
		case errors.Is(err, apksig.ErrCant):
			cant = cmp.Or(cant, p.name+err.Error())
		case errors.Is(err, apksig.ErrOther) && len(got) > 0:
			wrong = fmt.Sprintf("%sit isn't signed by the game's maker, but with the certificate %s", p.name, strings.Join(got, ", "))
		default:
			wrong = p.name + err.Error()
		}
		if wrong != "" {
			break
		}
	}
	switch {
	case m == nil && len(certs) > 0:
		return "", fmt.Sprintf("%s: whether it is official isn't known: no certificate of its maker is listed. Its own is %s", pkg, strings.Join(certs, ", "))
	case m == nil:
		return "", unknown()
	case wrong != "":
		return fmt.Sprintf("%s: warning: not an official copy: %s", pkg, wrong), ""
	case cant != "":
		return fmt.Sprintf("%s: warning: can't tell whether it is an official copy: %s", pkg, cant), ""
	}
	return "", pkg + ": official: signed by the game's maker, and unchanged since"
}

// apkIn is the APK a in the package f, read in place if it is stored as
// it is, else whole in memory.
func apkIn(f *os.File, a *zip.File) (io.ReaderAt, int64, error) {
	if a.Method == zip.Store {
		at, err := a.DataOffset()
		return io.NewSectionReader(f, at, int64(a.CompressedSize64)), int64(a.CompressedSize64), err
	}
	b, err := readEntry(a, maxNested)
	return bytes.NewReader(b), int64(len(b)), err
}

// reportSigner writes what the signatures of the package at pkg, whose
// stories sts are, tell (signerNotes): a warning at every level, as the
// story is perhaps not as its maker wrote it, and the rest if each is set.
func reportSigner(pkg string, sts []*story.Story, each bool, out io.Writer) {
	warning, note := signerNotes(makers, pkg, sts)
	if warning != "" {
		shown(out, "%s\n", warning)
	}
	if note != "" && (each || strings.HasSuffix(note, slimUnsigned)) {
		fmt.Fprintf(out, "%s\n", note)
	}
}
