package main

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/robdevops/storyengine/internal/fungus"
	"github.com/robdevops/storyengine/internal/unity/layout"
	"github.com/robdevops/storyengine/story"
)

// Fix files for a Unity build's package (fix.go): a fix of S:KEY replaces
// the text the game itself names KEY. Of a build with I2 Localization
// that is the term; of a Fungus game, whose own localisation names a
// command's text by its flowchart and its item id there,
// SCENE/FLOWCHART.ITEMID (fungusTexts). A chat game whose story is its
// code gives its lines no such names, so no fix file is for one. See
// docs/FORMAT.md.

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

// fungusMenu is the Fungus class of a choice.
const fungusMenu = "Fungus.Menu"

// fungusNameKey starts the key of a character's name, as Fungus's own
// localisation has it.
const fungusNameKey = "CHARACTER."

// fungusText is one text of a Fungus game: what it says, and what sets it.
type fungusText struct {
	text string
	set  func(string)
}

// fungusTexts are the texts of the Fungus game g, played with opts, by
// key: SCENE/FLOWCHART.ITEMID for the line of a Say or picture command
// or the label of a Menu, by its flowchart's name and its item id, as
// Fungus's own string ids have them; SCENE/MESSAGE for the label
// of a thing to click that sends that message; and SCENE/CLASS for the
// notice before the pictures that command shows. A key of two texts is
// neither's.
func fungusTexts(g *fungus.Game, opts *story.FungusOptions) map[string]fungusText {
	out, twice := map[string]fungusText{}, map[string]bool{}
	add := func(key, text string, set func(string)) {
		if strings.TrimSpace(text) == "" {
			return
		}
		if _, ok := out[key]; ok {
			twice[key] = true
		}
		out[key] = fungusText{text, set}
	}
	for _, s := range g.Scenes {
		scene := cmp.Or(strings.TrimSuffix(path.Base(s.Path), path.Ext(s.Path)), s.File)
		if s.Path == "" {
			scene = s.File
		}
		for _, fc := range s.Flowcharts {
			for _, b := range fc.Blocks {
				for _, cm := range b.Commands {
					field := ""
					if p, ok := opts.Pictures[cm.Class]; ok {
						field = p.Text
					} else if cm.Is(fungusSay) {
						field = "storyText"
					} else if cm.Class == fungusMenu {
						field = "text"
					}
					id, ok := cm.F.Field("itemId")
					if field == "" || cm.Off || !ok || id.Kind != layout.KindInt || id.Int < 0 {
						continue
					}
					v, _ := cm.F.Field(field)
					add(scene+"/"+fc.Name+"."+strconv.FormatInt(id.Int, 10), v.String,
						func(text string) { cm.F = withString(cm.F, field, text) })
				}
			}
		}
		labels := map[string]string{} // by message: the first thing's that sends it
		for _, h := range s.Hotspots {
			if _, ok := labels[h.Message]; !ok {
				labels[h.Message] = h.Label
			}
		}
		for _, message := range slices.Sorted(maps.Keys(labels)) {
			label := labels[message]
			add(scene+"/"+message, label, func(text string) {
				for i := range s.Hotspots {
					if h := &s.Hotspots[i]; h.Message == message && h.Label == label {
						h.Label = text
					}
				}
			})
		}
		for _, class := range slices.Sorted(maps.Keys(opts.PicturePrompts)) {
			prompts := opts.PicturePrompts[class]
			add(scene+"/"+class, prompts[s], func(text string) { prompts[s] = text })
		}
	}
	for key := range twice {
		delete(out, key)
	}
	return out
}

// withString is v with field name's string set to s.
func withString(v layout.Value, name, s string) layout.Value {
	v.Fields = slices.Clone(v.Fields)
	for i := range v.Fields {
		if v.Fields[i].Name == name {
			v.Fields[i].Value.String = s
		}
	}
	return v
}

// parseFungus is story.ParseFungus of g with the fixes f in its texts,
// and in its speakers' names, each by CHARACTER.NAME.
func parseFungus(g *fungus.Game, title string, opts story.FungusOptions, f *fixSet) (*story.Story, error) {
	if f == nil {
		return story.ParseFungus(g, title, opts)
	}
	texts := fungusTexts(g, &opts)
	// The speakers' names are known once the story is made: with no text
	// changed, which alone could not change them.
	named, err := story.ParseFungus(g, title, opts)
	if err != nil {
		return nil, err
	}
	names := map[string]bool{named.Plain: true}
	for _, n := range named.Speakers {
		names[n] = true
	}
	delete(names, "")
	source := func(key string) (string, bool) {
		if name, ok := strings.CutPrefix(key, fungusNameKey); ok && names[name] {
			return name, true
		}
		t, ok := texts[key]
		return t.text, ok
	}
	fixed := f.applyKeyed(keyedTexts{en: source, was: source, same: func(was, text string) bool {
		return slices.Equal(story.FungusTags(was), story.FungusTags(text))
	}})
	shown := map[string]string{}
	for key, t := range texts {
		shown[key] = t.text
		if text, ok := fixed[key]; ok {
			t.set(text)
		}
	}
	f.left(shown)
	st, err := story.ParseFungus(g, title, opts)
	if err != nil {
		return nil, err
	}
	rename := func(name string) string { return cmp.Or(fixed[fungusNameKey+name], name) }
	st.Plain = rename(st.Plain)
	for tag, name := range st.Speakers {
		st.Speakers[tag] = rename(name)
	}
	return st, nil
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

// macPlatform is the platform of a macOS app in the index of fix files
// to download (remote.go).
const macPlatform = "macos"

// unityMeta is the id and version of the app that the Unity build in a
// package, whose data folder is data, is in: an Android build's
// manifest's, or a macOS app's own Info.plist's; none for any other.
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
	f := zipEntry(z, about)
	if about == "" || f == nil {
		return appMeta{}
	}
	b, err := readEntry(f, maxEntry)
	if err != nil {
		return appMeta{}
	}
	m := infoMeta(b)
	if m.id != "" {
		m.platform = macPlatform
	}
	return m
}

// unityAppInfo is the file with the id and version of the app that the
// Unity build whose data folder in a zip or APK is data is in: an
// Android package's manifest, or a macOS app's Info.plist; "" for any
// other build, which has none.
func unityAppInfo(data string) string {
	if strings.EqualFold(data, il2cppAndroidData) {
		return manifestFile
	}
	if app, ok := cutSuffixFold(data, "/"+unityAppData); ok && strings.HasSuffix(strings.ToLower(app), unityAppSuffix) {
		return app + "/Contents/" + ipaInfo
	}
	return ""
}
