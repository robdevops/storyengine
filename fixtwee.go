package main

import (
	"bytes"
	"cmp"
	"fmt"
	"io"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/robdevops/storyengine/story"
)

// Fix files for a Twee story's package: a fix of T:PASSAGE#N replaces
// that passage's Nth line that says something, its code the same, one
// of O:PASSAGE#N the language's own Nth, where it has another number of
// lines than the English, and one of S:KEY a string of its strings file. And translations: a fix
// file whose "kind" is "translation" makes a story in a language,
// from its English one, whether or not the package has one. See docs/bots/fix-files.md.

// fixable reports whether v is of a kind fix files are for.
func (v variant) fixable() bool {
	return v.unity != "" || v.pkg != nil && (v.waypoints != "" || v.twee != "" || len(v.ink) > 0)
}

// translated adds to vs, a package's stories, one for each of files, the
// fix files by language, that is a translation: the English one's files,
// with the language's strings file if the package has one. In a language
// one of vs is in, it takes that story's place, its id kept. broken is
// why a file of a language none is in can't be used, by language.
//
// A translation with a "base" is made from the package's story in that
// language instead, as Latin American Spanish from its Spanish: what the
// file leaves out is the base's. made is each such story's base, "" if
// it is the English, by id.
func translated(vs []variant, files map[string]string) (out []variant, made map[string]string, broken map[string]string) {
	made, broken = map[string]string{}, map[string]string{}
	given := slices.Clone(vs)
	en := englishOf(vs)
	for _, code := range slices.Sorted(maps.Keys(files)) {
		if _, ok := findLang(code); !ok {
			if ff, err := readFixFile(files[code], code); err == nil && ff.Kind == kindTranslation {
				broken[code] = fmt.Sprintf("ignored, as storyengine doesn't know the language code %q", code)
			}
			continue
		}
		has := slices.IndexFunc(given, func(v variant) bool { return sameLang(v.id, code) })
		if has < 0 && len(vs) > len(given) && slices.ContainsFunc(vs[len(given):], func(v variant) bool { return sameLang(v.id, code) }) {
			continue // another file of the language has made its story
		}
		ff, err := readFixFile(files[code], code)
		if has >= 0 && (err != nil || ff.Kind != kindTranslation || en < 0 || has == en || !given[has].fixable() ||
			code != ownCode(given[has].id) && files[ownCode(given[has].id)] != "") {
			continue // corrections to the package's own
		}
		switch {
		case err != nil:
			broken[code] = "can't be used, as " + err.Error()
			continue
		case ff.Kind != kindTranslation:
			continue
		case en < 0:
			broken[code] = "ignored, as the package has no story in English to translate"
			continue
		}
		from, base := en, strings.ToLower(ff.Base)
		if sameLang(vs[en].id, base) {
			base = ""
		}
		if base != "" {
			if from = slices.IndexFunc(given, func(v variant) bool { return v.fixable() && sameLang(v.id, base) }); from < 0 {
				broken[code] = fmt.Sprintf("ignored, as the package has no story in %q, its base", ff.Base)
				continue
			}
		}
		v := given[from]
		v.id = v.id[:len(v.id)-len(ownCode(v.id))] + code
		v.old, v.older, v.fetched, v.fix = "", nil, nil, nil
		if has >= 0 {
			v.id, v.old, v.older, v.fetched = given[has].id, given[has].old, given[has].older, given[has].fetched
		}
		dir, ext := filepath.Dir(cmp.Or(v.strs, v.twee, v.waypoints)), filepath.Ext(v.strs)
		if v.strs == "" && v.twee == "" {
			ext = ".json" // waypoints' strings are always JSON
		}
		for _, p := range slices.Sorted(maps.Keys(v.pkg)) {
			e := strings.ToLower(filepath.Ext(p))
			stem := strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
			if rest, ok := strings.CutPrefix(strings.ToLower(stem), "strings_"); ok && filepath.Dir(p) == dir &&
				(e == ".xml" || e == ".json") && (ext == "" || strings.EqualFold(e, ext)) && sameLang("_"+rest, code) {
				v.strs = p
			}
		}
		if has >= 0 {
			vs[has] = v
		} else {
			vs = append(vs, v)
		}
		made[v.id] = base
	}
	if len(made) > 0 {
		slices.SortStableFunc(vs, func(a, b variant) int { return strings.Compare(a.id, b.id) })
	}
	return vs, made, broken
}

// englishOf is the index in vs of the story fixes are checked against,
// the English one; -1 if there is none.
func englishOf(vs []variant) int {
	return slices.IndexFunc(vs, func(v variant) bool { code, _ := langOf(v.id); return code == "en" && v.fixable() })
}

// tweeDoc is a Twee file and where its passages' lines are in it.
type tweeDoc struct {
	src   []byte
	lines map[string][]story.SourceLine
}

func newTweeDoc(src []byte) tweeDoc { return tweeDoc{src, story.SourceLines(src)} }

// line is passage p's Nth line.
func (d tweeDoc) line(p string, n int) (string, bool) {
	ls := d.lines[p]
	if n >= len(ls) {
		return "", false
	}
	return string(d.src[ls[n].Start:ls[n].End]), true
}

// readStrs is the strings of the strings file at path, nil if there is
// none, or it isn't readable.
func (f *fixSet) readStrs(path string) map[string]string {
	if path == "" {
		return nil
	}
	b, err := f.rawOpen(path)
	if err != nil {
		return nil
	}
	m, err := story.ReadStrings(path, bytes.NewReader(b))
	if err != nil {
		return nil
	}
	return m
}

// applyTwee is apply for a Twee story's fixes.
func (f *fixSet) applyTwee(fixes []fix) {
	b, err := f.rawOpen(f.tt)
	if err != nil {
		f.broken = fmt.Sprintf("%s can't be read: %v", filepath.Base(f.tt), err)
		return
	}
	target := newTweeDoc(b)
	var en tweeDoc
	if f.et == f.tt {
		en = target
	} else if b, err := f.rawOpen(f.et); f.hasEn && err == nil {
		en = newTweeDoc(b)
	}
	chat := f.own() && story.IsChat(string(target.src), true)
	shownIn, read := story.ShownVars, func(l string) string { return l }
	if chat { // [if key] and the like as the macros they stand for
		known := story.ChatVars(string(target.src))
		shownIn = func(b []byte) map[string]bool { return story.ShownVars([]byte(story.ChatMacros(string(b)))) }
		read = func(l string) string { return story.ChatLogic(l, known) }
	}
	shown, named := shownIn(target.src), chat && story.NamesYou(target.src)
	enStrs, strs := f.readStrs(f.es), f.readStrs(f.ts)
	var edits []fixEdit
	seen := map[string]bool{}
	fixedStrs := false
	for _, fx := range fixes {
		id, ok := parseFixID(fx.ID)
		src, found := "", false
		switch {
		case !ok:
		case id.kind == idO:
			src, found = target.line(id.key, id.n)
		case id.kind == idT:
			src, found = en.line(id.key, id.n)
		case id.kind == idS && strs != nil:
			src, found = enStrs[id.key]
		}
		switch {
		case fx.Text == nil || fx.JS != nil || seen[fx.ID] || strings.TrimSpace(*fx.Text) == "":
			f.counts.other++
			continue
		case !found:
			f.counts.unknown++
			continue
		case fx.En == "", id.kind != idS && story.SettingPassage(id.key) && id.key != "StoryTitle":
			f.counts.other++
			continue
		case !strings.EqualFold(fx.En, fingerprint(src)):
			f.counts.changed++
			continue
		}
		if id.kind == idS {
			strs[id.key] = *fx.Text
			fixedStrs = true
		} else {
			ls := target.lines[id.key]
			same := len(ls) == len(en.lines[id.key])
			if id.kind == idT && !same || // its Nth is perhaps another line's
				id.kind == idO && (same || f.base != "" || f.made) { // T names it, or it is no correction
				f.counts.other++
				continue
			}
			text := strings.TrimSpace(*fx.Text)
			was, _ := target.line(id.key, id.n)
			was = read(was)
			kept, _ := story.ChatCode(was)
			if now, _ := story.ChatCode(read(text)); !sameLineCode(was, read(text), shown, chat) || chat && (now != kept || !named && story.ChatYou(was) != story.ChatYou(text)) {
				f.counts.code++
				continue
			}
			edits = append(edits, fixEdit{ls[id.n].Start, ls[id.n].End, []byte(text)})
		}
		seen[fx.ID] = true
		f.counts.applied++
	}
	f.files = map[string][]byte{}
	if len(edits) > 0 {
		f.files[f.tt] = (&jfile{b: target.src}).edit(edits)
	}
	if fixedStrs {
		if strings.EqualFold(filepath.Ext(f.ts), ".xml") {
			f.files[f.ts] = story.StringsXML(strs)
		} else {
			f.files[f.ts] = stringsJSON(strs)
		}
	}
	if !f.made {
		return
	}
	shown = shownIn(en.src)
	for p, ls := range en.lines {
		if story.SettingPassage(p) {
			continue
		}
		buttons := 0
		for n := range ls {
			if l, _ := en.line(p, n); story.OnlyLink(l) {
				buttons++
			}
		}
		for n := range ls {
			l, _ := en.line(p, n)
			l = read(l)
			_, words := story.LineCodeShown(l, shown, chat)
			if _, says := story.ChatCode(l); chat && !says {
				words = false
			}
			if (words || buttons > 1 && story.OnlyLink(l)) && !seen[fmt.Sprintf("T:%s#%d", p, n)] {
				f.missing++
			}
		}
	}
}

// sameLineCode reports whether text can take the place of was, a line of
// a Twee passage: one line, its code the same, but for a variable it only
// shows, which text can leave out, and the words it sets variables of
// shown to, which the story only shows. chat is whether it is a chat
// story.
func sameLineCode(was, text string, shown map[string]bool, chat bool) bool {
	if strings.ContainsAny(text, "\r\n\x02\x03\x04\x05\x06") || strings.HasPrefix(text, "::") || strings.HasPrefix(text, "//") {
		return false
	}
	a, _ := story.LineCodeShown(was, shown, chat)
	b, _ := story.LineCodeShown(text, shown, chat)
	return story.CodeFits(a, b)
}

// stringsJSON is a JSON strings file of strs.
func stringsJSON(strs map[string]string) []byte {
	var b bytes.Buffer
	b.WriteByte(chObject)
	for i, k := range slices.Sorted(maps.Keys(strs)) {
		if i > 0 {
			b.WriteByte(chComma)
		}
		b.Write(jsonString(k))
		b.WriteByte(chColon)
		b.Write(jsonString(strs[k]))
	}
	b.WriteByte(chObjectEnd)
	return b.Bytes()
}

// untranslated counts d's texts, a waypoints story's lines and actions
// in English, that say something and none of whose ids is in seen.
func (d wpDocs) untranslated(seen map[string]bool) int {
	n := 0
	count := func(id, text string) {
		if strings.ContainsFunc(text, unicode.IsLetter) && !seen[id] {
			n++
		}
	}
	if d.w != nil && d.w.root.kind == chObject {
		for i, key := range d.w.root.keys {
			if es := d.w.root.kids[i]; es.kind == chArray {
				at := 0
				for _, e := range es.kids {
					if t, _ := d.w.str(d.w.get(e, "type")); t != "text" {
						continue
					}
					if js := d.w.get(e, "js"); js != nil && js.kind == chQuote {
						count(fmt.Sprintf("W:%s#%d", key, at), jsWords(d.w.jsOf(js)))
					}
					at++
				}
			}
		}
	}
	if d.c != nil && d.c.root.kind == chArray {
		done := map[string]bool{}
		for _, c := range d.c.root.kids {
			cat, ok := d.c.str(d.c.get(c, "identifier"))
			if !ok || done[cat] {
				continue
			}
			done[cat] = true
			for i, a := range d.c.actions(cat) {
				for _, field := range []string{"title", "short", "full"} {
					s, _ := d.c.str(d.c.get(a, field))
					count(fmt.Sprintf("C:%s#%d.%s", cat, i, field), s)
				}
			}
		}
	}
	return n
}

// jsWords is what a text entry's js says: its literal, or the string
// literals of an expression.
func jsWords(js string) string {
	if v, _, ok := jsLiteral(js); ok {
		return v
	}
	var out []string
	for i := 0; i < len(js); i++ {
		if q := js[i]; q == chQuote || q == chApos || q == chBacktick {
			j := i + 1
			for j < len(js) && js[j] != q {
				if js[j] == chBackslash {
					j++
				}
				j++
			}
			out = append(out, js[i+1:min(j, len(js))])
			i = j
		}
	}
	return strings.Join(out, " ")
}

// readAllOf reads all of the file at path, of the package's files pkg.
func readAllOf(pkg map[string][]byte, path string) ([]byte, error) {
	r, err := variant{pkg: pkg}.open(path)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(io.LimitReader(r, int64(maxEntry)))
}

// fixSources is, for the English story v, what gives the text a fix's id
// names, for its fingerprint.
func fixSources(v variant) func(id fixID) (string, bool) {
	switch {
	case v.unity != "":
		return unitySources(v)
	case len(v.ink) > 0, v.inkOwn != "":
		return inkSources(v)
	case v.twee == "":
		var en wpDocs
		for _, p := range []struct {
			path string
			jf   **jfile
		}{{v.waypoints, &en.w}, {v.categories, &en.c}, {v.strs, &en.s}} {
			if p.path == "" {
				continue
			}
			if raw, err := readAllOf(v.pkg, p.path); err == nil {
				*p.jf, _ = parseDoc(raw)
			}
		}
		return func(id fixID) (string, bool) { return en.source(id, en) }
	}
	var d tweeDoc
	if b, err := readAllOf(v.pkg, v.twee); err == nil {
		d = newTweeDoc(b)
	}
	strs := (&fixSet{pkg: v.pkg}).readStrs(v.strs)
	return func(id fixID) (string, bool) {
		switch id.kind {
		case idT:
			return d.line(id.key, id.n)
		case idS:
			s, ok := strs[id.key]
			return s, ok
		}
		return "", false
	}
}
