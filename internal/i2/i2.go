// Package i2 reads the language sources of I2 Localization, a Unity
// library that keeps a game's texts as terms, each with a key and a text
// for every language. It reads them from the build's saved objects, as
// laid out by package layout, and looks texts up as I2 does. It never
// fetches anything: a source that I2 would update from Google is read
// as it was saved.
package i2

import (
	"cmp"
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/layout"
)

// The namespace of I2's classes, and its two source classes: an asset,
// a ScriptableObject, and a component of a scene. Both keep their data
// in the field mSource. The assembly that holds them is not fixed.
const Namespace, ClassAsset, ClassComponent = "I2.Loc", "LanguageSourceAsset", "LanguageSource"

// GlobalName is the name of I2's global source: the asset it loads by
// that path in a Resources folder.
const GlobalName = "I2Languages"

// Missing translation actions, OnMissingTranslation's values.
const (
	MissingEmpty       = 0 // the text is ""
	MissingFallback    = 1 // the text in another language
	MissingShowWarning = 2 // a warning: missing here
	MissingShowTerm    = 3 // the key itself: missing here
)

// Term types; only Text terms are lines.
const termText = 0

// Language flags.
const (
	flagDisabled  = 1
	flagNotLoaded = 4
)

// googleNever is the GoogleUpdateFrequency that never updates.
const googleNever = 1

// Language is a language of a source.
type Language struct {
	Name, Code string
	Disabled   bool // Flags&1
	Unloaded   bool // Flags&4 or Compressed: its texts are kept outside the source
}

// Source is a language source: its languages, and its Text terms.
type Source struct {
	Name      string // the object's m_Name ("I2Languages" for I2's global source)
	Languages []Language
	Missing   int // OnMissingTranslation: 0 Empty, 1 Fallback, 2 ShowWarning, 3 ShowTerm
	Skipped   int // terms not of TermType Text
	// File and PathID are where Find found the source.
	File   string
	PathID int64
	// Global is I2's global source; Component, a scene's LanguageSource.
	Global, Component bool
	// Referenced is false for an asset that is neither the global source
	// nor a scene's: I2 uses one only if something refers to it, which
	// isn't checked, so it is searched last.
	Referenced bool
	// Notes say what of the source isn't used as saved, with counts and
	// code names only.
	Notes []string

	terms []term
	byKey map[string]int
	fold  bool
}

type term struct {
	key  string
	text []string
}

// Read is the source in v, a decoded LanguageSourceAsset or
// LanguageSource body, named name. Its data is in mSource; an old
// LanguageSource, from before I2 moved it there, keeps it in its own
// top-level fields, which are read when mSource holds no terms or
// languages.
func Read(name string, v layout.Value) (*Source, error) {
	s := &Source{Name: name}
	data, ok := v.Field("mSource")
	if !filled(data) && hasData(v) {
		data, ok = v, true
		s.note("an old I2 source, with its data outside mSource")
	}
	if !ok || !hasData(data) {
		return nil, fmt.Errorf("%w: an I2 source without mTerms and mLanguages", layout.ErrFormat)
	}
	terms, _ := data.Field("mTerms")
	langs, _ := data.Field("mLanguages")
	if f, ok := data.Field("CaseInsensitiveTerms"); ok {
		s.fold = f.Bool
	}
	if f, ok := data.Field("OnMissingTranslation"); ok {
		s.Missing = int(f.Int)
	}
	if f, ok := data.Field("GoogleUpdateFrequency"); ok && f.Int != googleNever {
		s.note("set to update from Google, which is never contacted")
	}
	unloaded := 0
	for _, l := range langs.Items {
		var lang Language
		for _, f := range l.Fields {
			switch f.Name {
			case "Name":
				lang.Name = f.Value.String
			case "Code":
				lang.Code = f.Value.String
			case "Flags":
				flags := f.Value.Uint | uint64(f.Value.Int)
				lang.Disabled = flags&flagDisabled != 0
				lang.Unloaded = lang.Unloaded || flags&flagNotLoaded != 0
			case "Compressed":
				lang.Unloaded = lang.Unloaded || f.Value.Bool
			}
		}
		if lang.Unloaded {
			unloaded++
		}
		s.Languages = append(s.Languages, lang)
	}
	if unloaded > 0 {
		s.note(fmt.Sprintf("%d of %d languages not loaded: their texts are kept outside the source", unloaded, len(s.Languages)))
	}
	s.byKey = make(map[string]int, len(terms.Items))
	dups, params := 0, 0
	for _, t := range terms.Items {
		var tm term
		typ := int64(termText)
		for _, f := range t.Fields {
			switch f.Name {
			case "Term":
				tm.key = f.Value.String
			case "TermType":
				typ = f.Value.Int
			case "Languages":
				tm.text = make([]string, len(f.Value.Items))
				for i, x := range f.Value.Items {
					tm.text[i] = x.String
				}
			}
		}
		if typ != termText {
			s.Skipped++
			continue
		}
		k := s.lookupKey(tm.key)
		if _, ok := s.byKey[k]; ok {
			dups++
			continue
		}
		if slices.ContainsFunc(tm.text, func(x string) bool { return strings.Contains(x, "{[") }) {
			params++
		}
		s.byKey[k] = len(s.terms)
		s.terms = append(s.terms, tm)
	}
	if dups > 0 {
		s.note(fmt.Sprintf("%d duplicate keys: the first of each is kept", dups))
	}
	if params > 0 {
		s.note(fmt.Sprintf("%d terms with parameters, left as they are", params))
	}
	return s, nil
}

// hasData reports whether v has the fields a source's data needs.
func hasData(v layout.Value) bool {
	_, terms := v.Field("mTerms")
	_, langs := v.Field("mLanguages")
	return terms && langs
}

// filled reports whether v, a source's data, holds terms or languages.
func filled(v layout.Value) bool {
	terms, _ := v.Field("mTerms")
	langs, _ := v.Field("mLanguages")
	return len(terms.Items) > 0 || len(langs.Items) > 0
}

func (s *Source) note(n string) { s.Notes = append(s.Notes, n) }

func (s *Source) lookupKey(key string) string {
	if s.fold {
		return strings.ToLower(key)
	}
	return key
}

// Len is the number of Text terms.
func (s *Source) Len() int { return len(s.terms) }

// Lang is the index of the enabled language with code, comparing the
// part before any '-' or '_' with no regard to case; -1 if there is none.
// A language whose whole code matches comes before one whose part does.
func (s *Source) Lang(code string) int {
	part := -1
	for i, l := range s.Languages {
		switch {
		case l.Disabled:
		case strings.EqualFold(l.Code, code):
			return i
		case part < 0 && strings.EqualFold(base(l.Code), base(code)):
			part = i
		}
	}
	return part
}

func base(code string) string {
	if i := strings.IndexAny(code, "-_"); i >= 0 {
		return code[:i]
	}
	return code
}

// found is how a source has a term's text in a language.
type found int

const (
	absent  found = iota // the source hasn't the key
	missing              // it has the key, but no text for the language
	present              // it has the text, maybe "" as Empty says
)

// Text is term key's text in language i: its default specialization
// (the part before the first "[i2s_"), its first plural form (before
// "[i2p_"), with missing text handled as Missing says. ok is false if
// the source hasn't the key, or if its text is missing and Missing
// shows a warning or the key, or falls back to no text: a warning or a
// key is not a line.
func (s *Source) Text(key string, i int) (text string, ok bool) {
	text, f := s.text(key, i)
	return text, f == present
}

func (s *Source) text(key string, i int) (string, found) {
	n, ok := s.byKey[s.lookupKey(key)]
	if !ok {
		return "", absent
	}
	t := s.terms[n]
	if x := at(t.text, i); x != "" {
		return x, present
	}
	switch s.Missing {
	case MissingEmpty:
		return "", present
	case MissingFallback:
		for j, l := range s.Languages {
			if x := at(t.text, j); !l.Disabled && x != "" {
				return x, present
			}
		}
	}
	return "", missing
}

// at is the default text of texts[i], "" if there is none.
func at(texts []string, i int) string {
	if i < 0 || i >= len(texts) {
		return ""
	}
	x := texts[i]
	if j := strings.Index(x, "[i2s_"); j >= 0 {
		x = x[:j]
	}
	if j := strings.Index(x, "[i2p_"); j >= 0 {
		x = x[:j]
	}
	return x
}

// Set is several sources searched in order, as I2's LocalizationManager
// does.
type Set []*Source

// Text is term key's text in the language with code: from the first
// source that has both the key and the language enabled, or a later one
// if the first falls back to no text. A source without the language is
// passed over, as I2 passes it over, rather than falling back to
// another of its languages. ok is as Source.Text's.
func (s Set) Text(key, code string) (string, bool) {
	for _, src := range s {
		i := src.Lang(code)
		if i < 0 {
			continue
		}
		text, f := src.text(key, i)
		switch {
		case f == present:
			return text, true
		case f == missing && src.Missing != MissingFallback:
			return "", false
		}
	}
	return "", false
}

// Languages are the sources' languages, in the first source's order,
// then the new codes of later ones. Disabled ones are kept, marked.
func (s Set) Languages() []Language {
	var out []Language
	for _, src := range s {
		for _, l := range src.Languages {
			if !slices.ContainsFunc(out, func(o Language) bool { return strings.EqualFold(o.Code, l.Code) }) {
				out = append(out, l)
			}
		}
	}
	return out
}

// Keys are the keys whose part before the first '/' is category, the
// first source's first, each in its source's order; a key with no '/'
// is in the category "".
func (s Set) Keys(category string) []string {
	var keys []string
	seen := map[string]bool{}
	for _, src := range s {
		for _, t := range src.terms {
			c, _, ok := strings.Cut(t.key, "/")
			if !ok {
				c = ""
			}
			if c == category && !seen[t.key] {
				seen[t.key] = true
				keys = append(keys, t.key)
			}
		}
	}
	return keys
}

// classResourceManager is the class id of a build's ResourceManager, in
// globalgamemanagers, which maps Resources paths to assets.
const classResourceManager = 147

// Find is every language source in b's serialized files, laid out by l:
// MonoBehaviours whose MonoScript is I2.Loc.LanguageSourceAsset or
// LanguageSource, in whatever assembly. The global source comes first:
// the asset at Resources path "I2Languages" in the build's
// ResourceManager, or failing that the asset named so. Then come the
// scene components, then the other assets, marked unreferenced; each
// kind in file and path-id order. notes count sources whose data
// doesn't fit their class, and the unreferenced ones.
func Find(b *unity.Build, l *layout.Layouts) (srcs []*Source, notes []string, err error) {
	type class struct {
		node      *layout.Node
		component bool
		err       error
	}
	classes := map[unity.MonoScript]*class{}
	var unfit, unread int
	var classErrs []string
	for _, name := range b.Files() {
		f, err := b.File(name)
		if err != nil {
			return nil, nil, err
		}
		objs := f.Objects()
		slices.SortStableFunc(objs, func(a, b unity.Object) int { return cmp.Compare(a.PathID, b.PathID) })
		for _, o := range objs {
			if o.ClassID != unity.ClassMonoBehaviour {
				continue
			}
			mb, err := f.MonoBehaviour(o)
			if err != nil {
				unread++
				continue
			}
			script, err := b.Script(f, mb)
			if err != nil {
				if !errors.Is(err, unity.ErrNoScript) {
					unread++
				}
				continue
			}
			if script.Namespace != Namespace || script.Class != ClassAsset && script.Class != ClassComponent {
				continue
			}
			c, ok := classes[script]
			if !ok {
				c = &class{component: script.Class == ClassComponent}
				c.node, c.err = l.Script(script.Assembly, script.Namespace, script.Class)
				if c.err != nil {
					classErrs = append(classErrs, c.err.Error())
				}
				classes[script] = c
			}
			if c.err != nil {
				continue
			}
			v, err := layout.Decode(c.node, mb.Body)
			if err != nil {
				unfit++
				continue
			}
			s, err := Read(mb.Name, v)
			if err != nil {
				unfit++
				continue
			}
			s.File, s.PathID, s.Component, s.Referenced = f.Name, o.PathID, c.component, c.component
			srcs = append(srcs, s)
		}
	}
	global := globalAsset(b, srcs)
	if global == nil {
		for _, s := range srcs {
			if !s.Component && s.Name == GlobalName {
				global = s
				break
			}
		}
	}
	others := 0
	for _, s := range srcs {
		if s == global {
			s.Global, s.Referenced = true, true
		} else if !s.Component {
			others++
		}
	}
	rank := func(s *Source) int {
		switch {
		case s.Global:
			return 0
		case s.Component:
			return 1
		}
		return 2
	}
	slices.SortStableFunc(srcs, func(a, b *Source) int { return cmp.Compare(rank(a), rank(b)) })
	slices.Sort(classErrs)
	for _, e := range slices.Compact(classErrs) {
		notes = append(notes, "an I2 class can't be laid out: "+e)
	}
	if unfit > 0 {
		notes = append(notes, fmt.Sprintf("%d I2 sources whose data doesn't fit their class", unfit))
	}
	if unread > 0 {
		notes = append(notes, fmt.Sprintf("%d script objects whose header or script can't be read", unread))
	}
	if others > 0 {
		notes = append(notes, fmt.Sprintf("%d I2 sources neither global nor in a scene, searched last", others))
	}
	return srcs, notes, nil
}

// globalAsset is the source among srcs that b's ResourceManager gives
// as the Resources path "I2Languages", or nil.
func globalAsset(b *unity.Build, srcs []*Source) *Source {
	g, err := b.File("globalgamemanagers")
	if err != nil {
		return nil
	}
	for _, o := range g.Objects() {
		if o.ClassID != classResourceManager {
			continue
		}
		data, err := g.Read(o)
		if err != nil {
			return nil
		}
		for _, e := range container(data) {
			if !strings.EqualFold(e.path, GlobalName) {
				continue
			}
			f, obj, err := b.Resolve(g, e.ptr)
			if err != nil {
				continue
			}
			for _, s := range srcs {
				if !s.Component && s.PathID == obj.PathID && sameFile(s.File, f.Name) {
					return s
				}
			}
		}
	}
	return nil
}

func sameFile(a, b string) bool {
	return strings.EqualFold(unity.Names(a)[0], unity.Names(b)[0])
}

type resource struct {
	path string
	ptr  unity.PPtr
}

// container is the m_Container of a ResourceManager's data, little-
// endian: its paths and the objects at them, as far as they can be read.
func container(b []byte) []resource {
	le := binary.LittleEndian
	p := 0
	u32 := func() (uint32, bool) {
		if len(b)-p < 4 {
			return 0, false
		}
		p += 4
		return le.Uint32(b[p-4:]), true
	}
	n, ok := u32()
	if !ok || int(n) > len(b)/16 {
		return nil
	}
	var out []resource
	for range n {
		size, ok := u32()
		if !ok || int(size) > len(b)-p {
			break
		}
		path := string(b[p : p+int(size)])
		p += int(size)
		p += (4 - p%4) % 4
		if len(b)-p < 12 {
			break
		}
		ptr := unity.PPtr{FileID: int32(le.Uint32(b[p:])), PathID: int64(le.Uint64(b[p+4:]))}
		p += 12
		out = append(out, resource{path, ptr})
	}
	return out
}
