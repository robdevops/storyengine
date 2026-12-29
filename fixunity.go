package main

import (
	"archive/zip"
	"errors"
	"fmt"
	"path"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/robdevops/storyengine/internal/unity"
)

// Fix files for a Unity build's package (fix.go): a fix of S:KEY replaces
// the text the game itself names KEY. Of a build with I2 Localization
// that is the term. A chat game whose story is its code gives its lines no
// such names, so no fix file is for one. See docs/bots/fix-files.md.

// keyedTexts are the texts of a story whose texts have keys.
type keyedTexts struct {
	// en is key's text in English, and was in the language a fix changes.
	en, was func(key string) (string, bool)
	// same reports whether text can take the place of was, its code kept.
	same func(was, text string) bool
}

// applyKeyed applies f's fixes to texts, once, and is the fixed ones, by
// key; none for a nil f.
func (f *fixSet) applyKeyed(texts keyedTexts) map[string]string {
	if f == nil {
		return nil
	}
	f.once.Do(func() {
		f.keyed = map[string]string{}
		if f.path == "" { // unitySources': only the English is wanted
			f.english = texts.en
			return
		}
		ff, err := readFixFile(f.path, f.lang)
		if err != nil {
			f.broken = err.Error()
			return
		}
		seen := map[string]bool{}
		for _, fx := range ff.Fixes {
			id, ok := parseFixID(fx.ID)
			src, found := "", false
			if ok && id.kind == idS {
				src, found = texts.en(id.key)
			}
			if !f.usable(fx, seen, src, found) {
				continue
			}
			was, ok := texts.was(id.key)
			if !ok {
				was = src
			}
			if text := strings.TrimSpace(*fx.Text); !texts.same(strings.TrimSpace(was), text) {
				f.counts.code++
			} else {
				f.keyed[id.key] = spaced(was, text)
				seen[fx.ID] = true
				f.counts.applied++
			}
		}
	})
	return f.keyed
}

// left counts the texts shown, by key, that a story made by a translation
// has no fix for.
func (f *fixSet) left(shown map[string]string) {
	if f == nil || !f.made {
		return
	}
	f.missing = 0
	for key, text := range shown {
		if _, ok := f.keyed[key]; !ok && hasLetter(text) {
			f.missing++
		}
	}
}

// termTexts are the texts of an I2 game's terms with f's fixes in them:
// en gives a term's English, was the text in the language the story is
// made from. text is a term's as the story has it, and noted then; done
// is to be called once the story is made.
func termTexts(f *fixSet, en, was func(term string) (string, bool)) (text func(term string) (string, bool), done func()) {
	if f == nil {
		return was, func() {}
	}
	fixed := f.applyKeyed(keyedTexts{en: en, was: was, same: sameMarks})
	var mu sync.Mutex
	shown := map[string]string{}
	return func(term string) (string, bool) {
		s, ok := was(term)
		if t, has := fixed[term]; has {
			s, ok = t, true
		}
		if ok {
			mu.Lock()
			shown[term] = s
			mu.Unlock()
		}
		return s, ok
	}, func() { f.left(shown) }
}

// errNoKeys is why a fix file can't be used on a game whose lines have no
// names or keys of its own.
var errNoKeys = errors.New("the game gives its lines no names a fix could be for")

// refuse makes f, of a story whose text no fix can name, unusable, for
// why: an error for a translation, whose story would be another
// language's as it is; else only its report's.
func (f *fixSet) refuse(why error) error {
	if f == nil {
		return nil
	}
	if f.made || f.base != "" || f.path == "" {
		return fmt.Errorf("no fix file can be used: %w", why)
	}
	f.once.Do(func() { f.broken = why.Error() })
	return nil
}

// unitySources is fixSources of the Unity build v's English story, read
// once for its texts.
func unitySources(v variant) func(id fixID) (string, bool) {
	f := &fixSet{lang: "en"}
	v.fix = f
	if _, err := readVariant(v); err != nil || f.english == nil {
		return func(fixID) (string, bool) { return "", false }
	}
	return func(id fixID) (string, bool) {
		if id.kind != idS {
			return "", false
		}
		return f.english(id.key)
	}
}

// The platforms of a build for a computer in the index of fix files to
// download (remote.go).
const (
	macPlatform     = "macos"
	windowsPlatform = "windows"
	linuxPlatform   = "linux"
)

// unityMeta is the platform, id and version of the app that the Unity
// build in a package, whose data folder is data, is in: an Android
// build's manifest's, or a macOS app's own Info.plist's; of a Windows or
// Linux build, which has neither, by its player settings (playerMeta);
// none for any other. It is only for looking fix files up: slim copies,
// story ids and which packages are of one app go by readAppMeta, which
// gives a Windows, Linux or macOS build none.
func unityMeta(data string) appMeta {
	ub, err := openUnity(data, false)
	if err != nil {
		return appMeta{}
	}
	defer ub.Close()
	u, ok := ub.fs.(*unityZipFS)
	if !ok {
		return appMeta{}
	}
	z, _, _ := u.data()
	about := unityAppInfo(u.dir)
	if about == manifestFile {
		if b := manifestOf(z); b != nil {
			return manifestMeta(b)
		}
		return appMeta{}
	}
	if about == "" {
		return playerMeta(ub.fs, u.dir, besideUnity(z, u.path, u.dir))
	}
	f := zipEntry(z, about)
	if f == nil {
		return appMeta{}
	}
	b, err := readEntry(f, maxEntry)
	if err != nil {
		return appMeta{}
	}
	m := infoMeta(b)
	if m.id != "" && ipaUnity(u.dir) == "" {
		m.platform = macPlatform
	}
	return m
}

// unityAppInfo is the file with the id and version of the app that the
// Unity build whose data folder in a zip or APK is data is in: an
// Android package's manifest, or an iPhone's or a macOS app's Info.plist; "" for any
// other build, which has none.
func unityAppInfo(data string) string {
	if strings.EqualFold(data, il2cppAndroidData) {
		return manifestFile
	}
	if app := ipaUnity(data); app != "" {
		return app + ipaInfo
	}
	if app, ok := cutSuffixFold(data, "/"+unityAppData); ok && strings.HasSuffix(strings.ToLower(app), unityAppSuffix) {
		return app + "/Contents/" + ipaInfo
	}
	return ""
}

// playerMeta is the platform, id and version of the Windows or Linux
// build whose data folder in its zip is dir, read by fs, with the files
// named names beside it: none unless its platform, company and product
// are all certain, and no version unless that is.
func playerMeta(fs unity.FS, dir string, names []string) appMeta {
	platform := unityPlatform(names)
	if platform == "" || !strings.HasSuffix(strings.ToLower(dir), unityDataSuffix) {
		return appMeta{}
	}
	b, err := unity.OpenBuild(fs)
	if err != nil {
		return appMeta{}
	}
	defer b.Close()
	ps, err := b.PlayerSettings()
	if err != nil {
		return appMeta{}
	}
	id := defaultAppID(ps.Company, ps.Product, b.Unity())
	if id == "" {
		return appMeta{}
	}
	return appMeta{platform: platform, id: id, version: ps.Version}
}

// besideUnity is the names of the files beside the data folder dir of z,
// the zip at pkg; of a slim copy, those slim left out of it too, as its
// list has them.
func besideUnity(z *zip.Reader, pkg, dir string) []string {
	var out []string
	add := func(name string) {
		if strings.EqualFold(path.Dir(name), path.Dir(dir)) {
			out = append(out, path.Base(name))
		}
	}
	for _, f := range z.File {
		if !strings.HasSuffix(f.Name, zipSep) {
			add(f.Name)
		}
	}
	if list, ok := slimListOf(pkg); ok {
		for _, name := range list.Files {
			add(name)
		}
	}
	return out
}

// unityPlatform is the platform of the build with the files named names
// beside its data folder, by its program and Unity's player; "" if they
// are of neither Windows nor Linux, or of both.
func unityPlatform(names []string) string {
	windows, linux := false, false
	for _, name := range names {
		name = strings.ToLower(name)
		switch path.Ext(name) {
		case ".exe":
			windows = true
		case ".x86_64", ".x86":
			linux = true
		}
		windows = windows || name == "unityplayer.dll"
		linux = linux || name == "unityplayer.so"
	}
	switch {
	case windows && !linux:
		return windowsPlatform
	case linux && !windows:
		return linuxPlatform
	}
	return ""
}

// defaultAppID is the bundle identifier Unity itself gives a build for a
// computer of the game product by company, where its maker set no other:
// com.COMPANY.PRODUCT, which the game's macOS app has. Up to 2020.3 every
// character of the two that isn't a letter or digit is left out; from
// 2021.3 a space is a hyphen in its place. How a later version treats
// anything else, which of the two 2021.1 and 2021.2 do, and what becomes
// of a letter outside ASCII isn't known, so a name that needs it gives
// "", no id.
func defaultAppID(company, product, version string) string {
	hyphens, removes := false, false
	if v, ok := unity.ParseVersion(version); ok {
		hyphens = v.Major > 2021 || v.Major == 2021 && v.Minor >= 3
		removes = v.Major < 2021
	}
	part := func(name string) string {
		var out []byte
		for i := range len(name) {
			b := name[i]
			switch {
			case b >= utf8.RuneSelf:
				return ""
			case plainRune(rune(b)) && b != chHyphen && b != chUnder:
				out = append(out, b)
			case removes:
			case hyphens && b == chSpace && len(out) > 0 && out[len(out)-1] != chHyphen && i+1 < len(name):
				out = append(out, chHyphen)
			default:
				return ""
			}
		}
		return string(out)
	}
	company, product = part(company), part(product)
	if company == "" || product == "" {
		return ""
	}
	return "com." + company + "." + product
}
