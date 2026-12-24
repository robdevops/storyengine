package main

import (
	"archive/zip"
	"bytes"
	"cmp"
	"io"
	"path"
	"slices"
	"strings"

	"github.com/robdevops/storyengine/internal/machocode"
	"github.com/robdevops/storyengine/internal/plist"
	"github.com/robdevops/storyengine/story"
)

// An iPhone app's package, an .ipa, is a zip holding the app's folder,
// Payload/NAME.app/, with its story files at its top. It is read as an
// Android package of the same app is: appView is its zip with each file
// of that folder named as the Android app would have it, in assets/. So
// every reader of a package's files reads an iPhone's too, and the same
// text of a story has the same place in both, for its saves and its fix
// files. The app's id, name and version are in its Info.plist. Its
// compiled code gives fewer of the story's rules than an Android
// package's (appcode.go): how choices are joined (machJoined), and those
// of machapp.go and objcapp.go. The others are taken from the story
// itself where it says them (derive), or not derived.

// The platforms of the packages the engine reads, as an index of fix
// files names them (remote.go).
const (
	androidPlatform = "android"
	iosPlatform     = "ios"
)

const (
	ipaExt       = ".ipa"
	ipaPayload   = "Payload/"
	ipaApp       = ".app"
	ipaInfo      = "Info.plist"        // the app's id, name and version, at its folder's top
	ipaNames     = "InfoPlist.strings" // its name in a language, in the folder XX.lproj
	ipaLang      = ".lproj"
	ipaCode      = "app.macho" // the app's compiled code, as ipaView names it: the file with the app folder's name
	ipaEngine    = "lle.js"    // its waypoints engine's script: engineFile in the Android app
	maxPlist     = 4 << 20
	ipaJapanese  = "_jp" // the end of its Japanese story files' names: Android's "_ja"
	androidJapan = "_ja"
)

// ipaSkips are the folders of an app's that hold other apps, a watch's
// and its extensions, or stand for one: none of theirs is the story's.
var ipaSkips = []string{"Watch/", "PlugIns/", "com.apple.WatchPlaceholder/"}

// ipaRoot is the app's folder in an iPhone package whose files are
// names, "Payload/NAME.app/"; "" if it is none.
func ipaRoot(names []string) string {
	for _, n := range names {
		rest, ok := strings.CutPrefix(n, ipaPayload)
		app, file, in := strings.Cut(rest, zipSep)
		if ok && in && file == ipaInfo && strings.HasSuffix(app, ipaApp) {
			return ipaPayload + app + zipSep
		}
	}
	return ""
}

// ipaView is the names appView gives the files of an iPhone package,
// names, by their own; nil if it is none. A file left out has none.
// Info.plist, each language's InfoPlist.strings and the app's code
// (ipaCode) are at the top, and the pictures at the top of its folder,
// and its asset catalog, which holds others, in ipaPictures. Its
// storyboards' interface files and its fonts are where ipaNibName says.
//
// Of the Twee files, those are read that the app's languages have, their
// names alike but for the language (tweeStem): apps ship drafts and old
// copies beside them. And where there are such files but no script of a
// waypoints engine, the waypoints and categories files beside them are
// an older form of the same story, and left out.
func ipaView(names []string) map[string]string {
	root := ipaRoot(names)
	if root == "" {
		return nil
	}
	var top []string // the files at the app folder's top
	for _, n := range names {
		if rest, ok := strings.CutPrefix(n, root); ok && rest != "" && !strings.Contains(rest, zipSep) {
			top = append(top, rest)
		}
	}
	stem := tweeStem(top)
	engine := slices.Contains(top, ipaEngine) || slices.Contains(top, engineFile)
	out := map[string]string{}
	for _, n := range names {
		rest, ok := strings.CutPrefix(n, root)
		if !ok || rest == "" || strings.HasSuffix(rest, zipSep) || slices.ContainsFunc(ipaSkips, func(s string) bool { return strings.HasPrefix(rest, s) }) {
			continue
		}
		dir, base := path.Split(rest)
		switch {
		case rest == strings.TrimSuffix(strings.TrimPrefix(root, ipaPayload), ipaApp+zipSep):
			out[n] = ipaCode
			continue
		case rest == ipaInfo, strings.HasSuffix(dir, ipaLang+zipSep) && strings.Count(dir, zipSep) == 1 && base == ipaNames:
			out[n] = rest
			continue
		case dir == "" && isIPAPicture(base):
			out[n] = ipaPictures + base
			continue
		case ipaNibName(rest) != "":
			out[n] = ipaNibName(rest)
			continue
		case rest == ipaCatalog:
			out[n] = ipaCatalogFile
			continue
		case dir != "" || !isStoryAsset(base) && base != ipaEngine:
		case base == ipaEngine:
			rest = engineFile
		case isTwee(base):
			if stem != "" {
				if s, ok := langStem(base); !ok || s != stem {
					continue
				}
			}
			rest = japanese(base)
		case stem != "" && !engine && (strings.HasPrefix(strings.ToLower(base), "waypoints_") || strings.HasPrefix(strings.ToLower(base), "categories_")):
			continue
		default:
			rest = japanese(base)
		}
		out[n] = assetsPrefix + rest
	}
	return out
}

// langStem is what the Twee file called name is called but for its
// language, in lower case, and whether it has one.
func langStem(name string) (string, bool) {
	name = japanese(name)
	s := strings.ToLower(strings.TrimSuffix(name, path.Ext(name)))
	if _, ok := langOf(s); !ok {
		return "", false
	}
	return s[:strings.LastIndexAny(s, "_.")], true
}

// tweeStem is the langStem most of the Twee files of names have, the
// first by name on a tie; "" if none has a language.
func tweeStem(names []string) string {
	n := map[string]int{}
	best := ""
	for _, f := range slices.Sorted(slices.Values(names)) {
		if !isTwee(f) {
			continue
		}
		if s, ok := langStem(f); ok {
			if n[s]++; best == "" || n[s] > n[best] {
				best = s
			}
		}
	}
	return best
}

// japanese is a story file's name with Android's code for Japanese in
// place of the iPhone's.
func japanese(name string) string {
	ext := path.Ext(name)
	if s, ok := strings.CutSuffix(strings.TrimSuffix(name, ext), ipaJapanese); ok {
		return s + androidJapan + ext
	}
	return name
}

// zipNames is the names of the files in z.
func zipNames(z *zip.Reader) []string {
	out := make([]string, len(z.File))
	for i, f := range z.File {
		out[i] = f.Name
	}
	return out
}

// appView is z, or, if it is an iPhone package, its files as ipaView
// names them, in order, those left out gone.
func appView(z *zip.Reader) *zip.Reader {
	view := ipaView(zipNames(z))
	if view == nil {
		return z
	}
	out := &zip.Reader{Comment: z.Comment}
	for _, f := range z.File {
		if name, ok := view[f.Name]; ok {
			g := *f
			g.Name = name
			out.File = append(out.File, &g)
		}
	}
	return out
}

// only32Text is why an iPhone app with 32-bit code only is not read; each
// note that one is refused is its path, ": " and this.
const only32Text = "a 32-bit iPhone app: storyengine needs a 64-bit one"

// isOnly32Note reports whether the note n says a package is refused as a
// 32-bit iPhone app.
func isOnly32Note(n string) bool { return strings.HasSuffix(n, ": "+only32Text) }

// isOnly32 reports whether the package at path is an iPhone app, or a
// slim copy of one, whose executable has 32-bit code only: such an app is
// not read. One with 64-bit code too is, and one whose executable is not
// there, as slim leaves it out where no story needs it, or can't be told.
func isOnly32(path string) bool {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return false
	}
	defer zr.Close()
	find := func(name string) *zip.File {
		if i := slices.IndexFunc(zr.File, func(f *zip.File) bool { return f.Name == name }); i >= 0 {
			return zr.File[i]
		}
		return nil
	}
	root := ipaRoot(zipNames(&zr.Reader))
	info := find(root + ipaInfo)
	if info == nil {
		return false // no iPhone app
	}
	code := find(ipaCode) // a slim copy's
	if root != "" {
		code = nil
		if b, err := readEntry(info, maxPlist); err == nil {
			if m, err := plist.Strings(b); err == nil && m["CFBundleExecutable"] != "" {
				code = find(root + m["CFBundleExecutable"])
			}
		}
		if code == nil {
			code = find(root + strings.TrimSuffix(strings.TrimPrefix(root, ipaPayload), ipaApp+zipSep))
		}
	}
	if code == nil {
		return false
	}
	r, err := code.Open()
	if err != nil {
		return false
	}
	defer r.Close()
	head := make([]byte, machocode.HeadSize)
	n, _ := io.ReadFull(r, head)
	return machocode.Only32(head[:n])
}

// without32 is the package files pkgs but for those isOnly32 refuses, and
// a note on each of those.
func without32(pkgs []string) ([]string, []string) {
	var out, notes []string
	for _, p := range pkgs {
		if isOnly32(p) {
			notes = append(notes, p+": "+only32Text)
			continue
		}
		out = append(out, p)
	}
	return out, notes
}

// iphoneBeside is why an iPhone package is left out beside its game's
// Android one, before that package's name.
const iphoneBeside = "left out: it is the iPhone app of the same game as "

// iphoneBesideNote is the note that the iPhone package at path is left
// out for the package or game folder by, of the same game.
func iphoneBesideNote(path, by string) string { return path + ": " + iphoneBeside + by }

// isIPhoneBesideNote reports whether the note n is an iphoneBesideNote.
func isIPhoneBesideNote(n string) bool { return strings.Contains(n, ": "+iphoneBeside) }

// androidFirst is the package files pkgs of a game's folder, in the order
// they are tried, with the Android packages of an iPhone one's game, told
// by their apps' first ids as in droppedIn, moved to just before it, and
// the rest as they are; and those Android packages, by the iPhone one's
// path.
func androidFirst(pkgs []string) ([]string, map[string][]string) {
	if len(pkgs) < 2 {
		return pkgs, nil
	}
	iphone, android := map[string]string{}, map[string][]string{} // the game of each, and the packages of each game
	for _, p := range pkgs {
		m := readAppMeta(p)
		if id := appGame(m.id); m.platform == iosPlatform {
			iphone[p] = id
		} else if id != "" {
			android[id] = append(android[id], p)
		}
	}
	var out []string
	beside := map[string][]string{}
	for _, p := range pkgs {
		if as := android[iphone[p]]; len(as) > 0 {
			beside[p] = as
			out = append(out, as...)
		}
		out = append(out, p)
	}
	seen := map[string]bool{}
	return slices.DeleteFunc(out, func(p string) bool {
		was := seen[p]
		seen[p] = true
		return was
	}), beside
}

// isAPK reports whether z has an app's own files, an APK's or an iPhone
// app's (appView): else it can be a zip of APKs.
func isAPK(z *zip.Reader) bool {
	return slices.ContainsFunc(z.File, func(f *zip.File) bool { return strings.HasPrefix(f.Name, assetsPrefix) })
}

// infoMeta is the app's id and version in the Info.plist b, none if it
// has no id.
func infoMeta(b []byte) appMeta {
	m, err := plist.Strings(b)
	if err != nil || m["CFBundleIdentifier"] == "" {
		return appMeta{}
	}
	return appMeta{platform: iosPlatform, id: m["CFBundleIdentifier"], version: m["CFBundleShortVersionString"], build: m["CFBundleVersion"]}
}

// infoLabel is the app's name in story id's language, in an iPhone app
// whose files read reads and names lists, else its own name; "" for an
// app that is no iPhone's, or has none.
func infoLabel(id string, names []string, read func(name string) ([]byte, error)) string {
	b, err := read(ipaInfo)
	if err != nil {
		return ""
	}
	name := func(b []byte) string {
		m, _ := plist.Strings(b)
		return cmp.Or(strings.TrimSpace(m["CFBundleDisplayName"]), strings.TrimSpace(m["CFBundleName"]))
	}
	if lang, ok := langOf(id); ok {
		lang, _, _ = strings.Cut(strings.ToLower(lang), "-")
		for _, n := range names { // in order of name, so zh-Hans before zh-Hant
			dir, ok := strings.CutSuffix(n, ipaLang+zipSep+ipaNames)
			if !ok {
				continue
			}
			code, _, _ := strings.Cut(strings.ToLower(dir), "-")
			if code != lang {
				continue
			}
			if b, err := read(n); err == nil {
				if s := name(b); s != "" {
					return s
				}
			}
		}
	}
	return name(b)
}

// ipaLabel is label for an iPhone app.
func (p *pkgApp) ipaLabel(id string) string {
	if p.files == nil {
		return ""
	}
	files := p.files()
	defer files.Close()
	var names []string
	for _, z := range files.zips {
		names = append(names, zipNames(z)...)
	}
	slices.Sort(names)
	s := infoLabel(id, names, func(name string) ([]byte, error) { return files.read(name, maxPlist) })
	if strings.ContainsAny(s, "\n\r") {
		return ""
	}
	return story.TitleCase(s)
}

// isMach reports whether b is an iPhone app's compiled code: a Mach-O
// file, or several in one, a kind of processor each.
func isMach(b []byte) bool {
	return bytes.HasPrefix(b, []byte("\xcf\xfa\xed\xfe")) || bytes.HasPrefix(b, []byte("\xce\xfa\xed\xfe")) || bytes.HasPrefix(b, []byte("\xca\xfe\xba\xbe"))
}

// maxPattern is the longest text machJoined takes for an expression.
const maxPattern = 1 << 10

// machJoined reports whether a text in the compiled code b, each ended
// by a zero byte, is the app's expression of links joined by "|"
// (isJoined).
func machJoined(b []byte) bool {
	first := []byte(`\[\[`) // in each such expression
	for {
		i := bytes.Index(b, first)
		if i < 0 {
			return false
		}
		from := bytes.LastIndexByte(b[max(0, i-maxPattern):i], 0) + max(0, i-maxPattern) + 1
		to := bytes.IndexByte(b[i:], 0)
		if to < 0 {
			return false
		}
		if to <= maxPattern && isJoined(string(b[from:i+to])) {
			return true
		}
		b = b[i+to:]
	}
}
