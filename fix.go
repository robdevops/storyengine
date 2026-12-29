package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/robdevops/storyengine/story"
)

// A fix file holds the owner's own corrections to a game package's text
// in one language: PACKAGE.fix.XX.json beside the package, XX the
// language's code. Each fix names a piece of text by an id, carries a
// fingerprint of the English it was made against, and the corrected
// text. The fixes are applied to the language's story files as they are
// read, before the story is parsed, by replacing those strings' bytes
// and nothing else; a fix whose English has changed since is skipped.
// Waypoints, Twee (fixtwee.go), compiled-ink (fixink.go) and Unity
// (fixunity.go) stories' packages have such ids.
// See docs/bots/fix-files.md.

// The bytes the parsers and ids look for, by name.
const (
	chApos      = 0x27
	chArray     = 0x5b
	chArrayEnd  = 0x5d
	chBackslash = 0x5c
	chBacktick  = 0x60
	chCR        = 0x0d
	chColon     = 0x3a
	chComma     = 0x2c
	chDollar    = 0x24
	chDot       = 0x2e
	chNL        = 0x0a
	chObject    = 0x7b
	chObjectEnd = 0x7d
	chOther     = 0x30
	chQuote     = 0x22
	chSpace     = 0x20
	chTab       = 0x09
	chUnder     = 0x5f
	idC         = 0x43
	idO         = 0x4f
	idS         = 0x53
	idT         = 0x54
	idW         = 0x57
)

// maxFixFile is the most a fix file may hold.
const maxFixFile = 16 << 20

// fixInfix is what comes between a package's file name and a fix file's
// language: PACKAGE.fix.XX.json.
const fixInfix = ".fix."

// fixFilesOf is the fix files beside the package at pkg, by language
// code, in lower case.
func fixFilesOf(pkg string) map[string]string {
	dir, base := filepath.Dir(pkg), strings.ToLower(filepath.Base(pkg))
	entries, _ := os.ReadDir(dir)
	out := map[string]string{}
	for _, e := range entries {
		lower := strings.ToLower(e.Name())
		rest, ok := strings.CutPrefix(lower, base+fixInfix)
		code, json := strings.CutSuffix(rest, ".json")
		if !ok || !json || code == "" || strings.Contains(code, ".") || e.IsDir() {
			continue
		}
		out[code] = filepath.Join(dir, e.Name())
	}
	return out
}

// fixNotes sets the fix set of each variant of vs, the package at pkg's,
// that has a fix file, and is those stories, one made for each language
// a translation is of (translated), and notes on
// the fix files it can't use. With an address to fetch them from (remote.go), a language with no fix
// file beside the package takes the one downloaded for meta, its app.
func fixNotes(pkg string, meta appMeta, vs []variant) ([]variant, []string) {
	files := fixFilesOf(pkg)
	if remote != nil {
		if len(vs) > 0 && vs[0].unity != "" {
			meta = unityMeta(vs[0].unity)
		}
		maps.Copy(files, remote.fixesFor(pkg, meta, vs, files))
	}
	if len(files) == 0 {
		return vs, nil
	}
	vs, made, broken := translated(vs, files)
	en := englishOf(vs)
	var notes []string
	used := map[string]bool{}
	shadowed := map[string]string{} // a file not used, as another of its language is: that one's name
	for i := range vs {
		code, path := "", ""
		var also []string
		for _, c := range slices.Sorted(maps.Keys(files)) {
			if !sameLang(vs[i].id, c) {
				continue
			}
			if path == "" || c == ownCode(vs[i].id) {
				if path != "" {
					also = append(also, code)
				}
				code, path = c, files[c]
			} else {
				also = append(also, c)
			}
		}
		if path == "" {
			continue
		}
		used[code] = true
		for _, c := range also {
			if !used[c] {
				shadowed[c] = filepath.Base(path)
			}
		}
		if !vs[i].fixable() {
			notes = append(notes, fmt.Sprintf("%s: %s: fix file not supported for this package type, ignored", pkg, filepath.Base(path)))
			continue
		}
		f := &fixSet{path: path, lang: code, pkg: vs[i].pkg, tw: vs[i].waypoints, tc: vs[i].categories, ts: vs[i].strs, tt: vs[i].twee}
		if v := vs[i]; len(v.ink) > 0 { // of its files, only its tables are kept
			f.ti, f.ts, f.read, f.pkg = v.ink, v.inkStrings, inkReader(v), map[string][]byte{v.inkStrings: v.pkg[v.inkStrings]}
		}
		if base, ok := made[vs[i].id]; ok {
			f.made, f.base = base == "", base
		}
		if en >= 0 {
			f.ew, f.ec, f.es, f.hasEn = vs[en].waypoints, vs[en].categories, vs[en].strs, true
			f.et = vs[en].twee
		}
		if len(vs[i].ink) > 0 && en >= 0 {
			f.ei, f.es = vs[en].ink, vs[en].inkStrings
			f.pkg[f.es] = vs[en].pkg[f.es]
		}
		vs[i].fix = f
	}
	for _, code := range slices.Sorted(maps.Keys(files)) {
		if used[code] {
			continue
		}
		if other, ok := shadowed[code]; ok {
			notes = append(notes, fmt.Sprintf("%s: %s: ignored, as %s is used for that language", pkg, filepath.Base(files[code]), other))
		} else if why, ok := broken[code]; ok {
			notes = append(notes, fmt.Sprintf("%s: %s: %s", pkg, filepath.Base(files[code]), why))
		} else {
			notes = append(notes, fmt.Sprintf("%s: %s: ignored, as the package has no story in that language", pkg, filepath.Base(files[code])))
		}
	}
	return vs, notes
}

// ownCode is the language code story id ends in, as its files have
// it, in lower case: "cn" for an id langOf gives "zh".
func ownCode(id string) string {
	return strings.ToLower(id[strings.LastIndexAny(id, "_.")+1:])
}

// sameLang reports whether story id is in language code, by the code
// its files have or another of the language's.
func sameLang(id, code string) bool {
	a, ok1 := langOf(id)
	b, ok2 := findLang(code)
	return ok1 && ok2 && a == b.code
}

// fixSet is a variant's fix file and, once applied, its story files
// with the fixes in them.
type fixSet struct {
	path, lang string
	pkg        map[string][]byte // the package's files, as the variant's
	tw, tc, ts string            // the language's waypoints, categories and strings files
	ew, ec, es string            // the English ones
	tt, et     string            // a Twee story's file, and the English one's, in place of the first two
	hasEn      bool
	ti, ei     []string                          // a compiled-ink story's parts, and the English ones, in place of a Twee's
	read       func(name string) ([]byte, error) // reads them
	english    func(key string) (string, bool)   // fixSources': a keyed text's English
	keyed      map[string]string                 // a Unity story's fixed texts, by key
	base       string                            // the story is that language's, translated: the package has none in its own
	made       bool                              // the story is the English one, translated: the package has none in its language
	from       string                            // an author's own file (fixown.go) that has the texts with no fix, by name; "" for a package's

	once    sync.Once
	files   map[string][]byte // the fixed files, by path
	counts  fixCounts
	missing int    // of a story made by a translation, the texts with none
	broken  string // why the fix file can't be used, "" if it can
	applied bool
}

// own reports whether f is a translation of an author's own story file.
func (f *fixSet) own() bool { return f.from != "" }

// fixCounts counts the fixes applied, and those skipped, by why.
type fixCounts struct {
	applied, changed, unknown, code, other int
}

func (c fixCounts) skipped() int { return c.changed + c.unknown + c.code + c.other }

// rawOpen opens path, of the package's files or else the folder, as it
// is, with no fixes.
func (f *fixSet) rawOpen(path string) ([]byte, error) {
	return readAllOf(f.pkg, path)
}

// file is the file at path with the fixes in it, if path is one of the
// files the fixes change.
func (f *fixSet) file(path string) ([]byte, bool) {
	if f == nil || path == "" || path != f.tw && path != f.tc && path != f.ts && path != f.tt && !slices.Contains(f.ti, path) {
		return nil, false
	}
	f.apply()
	b, ok := f.files[path]
	return b, ok
}

// report is the line check gives for the fixes, and whether it is a
// warning: a fix file that can't be used, or fixes skipped.
func (f *fixSet) report() (string, bool) {
	f.apply()
	if f.broken != "" {
		return fmt.Sprintf("fixes %s: %s can't be used, as %s: the story is read without its fixes", f.lang, filepath.Base(f.path), f.broken), true
	}
	c := f.counts
	kind, more := "fixes", ""
	if f.base != "" {
		kind, more = "translation", fmt.Sprintf("; the rest as in %s", cmp.Or(f.from, "the package's "+f.base))
	}
	if f.made {
		kind = "translation"
		if f.missing > 0 {
			more = fmt.Sprintf("; %d texts not translated, left %s", f.missing, cmp.Or(f.leftAs(), "in English"))
		}
	}
	return fmt.Sprintf("%s %s: %d applied, %d skipped (%d changed source, %d unknown id, %d code mismatch, %d other)%s",
		kind, f.lang, c.applied, c.skipped(), c.changed, c.unknown, c.code, c.other, more), c.skipped()+f.missing > 0
}

// leftAs is how a text an author's translation leaves out is, "" for a
// package's.
func (f *fixSet) leftAs() string {
	if f.own() {
		return "as in " + f.from
	}
	return ""
}

// apply reads the fix file and applies its fixes, once.
func (f *fixSet) apply() {
	f.once.Do(func() {
		ff, err := readFixFile(f.path, f.lang)
		if err != nil {
			f.broken = err.Error()
			return
		}
		fixes := ff.Fixes
		switch {
		case f.tt != "":
			f.applyTwee(fixes)
			return
		case len(f.ti) > 0:
			f.applyInk(fixes)
			return
		}
		target := wpDocs{}
		en := wpDocs{}
		load := func(path string) (*jfile, error) {
			if path == "" {
				return nil, nil
			}
			b, err := f.rawOpen(path)
			if err != nil {
				return nil, err
			}
			return parseDoc(b)
		}
		for _, p := range []struct {
			path string
			jf   **jfile
		}{{f.tw, &target.w}, {f.tc, &target.c}, {f.ts, &target.s}} {
			if *p.jf, err = load(p.path); err != nil {
				f.broken = fmt.Sprintf("%s can't be read: %v", filepath.Base(p.path), err)
				return
			}
		}
		if f.hasEn {
			for _, p := range []struct {
				path string
				jf   **jfile
			}{{f.ew, &en.w}, {f.ec, &en.c}, {f.es, &en.s}} {
				*p.jf, _ = load(p.path) // an English file that can't be read has no ids
			}
		}
		if f.made { // the same files: an id's action is the English one itself
			if target.w, target.c = en.w, en.c; f.ts == f.es {
				target.s = en.s
			}
		}
		edits := map[*jfile][]fixEdit{}
		seen := map[string]bool{}
		hit := map[fixTarget]bool{}
		for _, fx := range fixes {
			jf, e, why := planFix(fx, target, en, seen, hit)
			switch why {
			case fixApplied:
				edits[jf] = append(edits[jf], e)
				f.counts.applied++
			case fixChanged:
				f.counts.changed++
			case fixUnknown:
				f.counts.unknown++
			case fixCode:
				f.counts.code++
			default:
				f.counts.other++
			}
		}
		f.files = map[string][]byte{}
		for path, jf := range map[string]*jfile{f.tw: target.w, f.tc: target.c, f.ts: target.s} {
			if jf != nil && len(edits[jf]) > 0 {
				f.files[path] = jf.edit(edits[jf])
			}
		}
		if f.made {
			f.missing = en.untranslated(seen)
		}
	})
}

// fix is one entry of a fix file.
type fix struct {
	ID   string  `json:"id"`
	En   string  `json:"en"`
	Text *string `json:"text"`
	JS   *string `json:"js"`
}

// fixFile is a fix file: its language, its kind, "translation" for one
// of a whole language, the language that one is made from, "" for
// English, and its fixes.
type fixFile struct {
	Lang  string `json:"lang"`
	Kind  string `json:"kind"`
	Base  string `json:"base"`
	Fixes []fix  `json:"fixes"`
}

// readFixFile reads the fix file at path, for language lang.
func readFixFile(path, lang string) (*fixFile, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, errors.New("it can't be read")
	}
	if st.Size() > maxFixFile {
		return nil, fmt.Errorf("it is over %d MB", maxFixFile>>20)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.New("it can't be read")
	}
	var ff fixFile
	if err := json.Unmarshal(bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")), &ff); err != nil {
		return nil, errors.New("it isn't valid JSON of a fix file")
	}
	if a, b := findLangCode(ff.Lang), findLangCode(lang); ff.Lang != "" && !strings.EqualFold(ff.Lang, lang) && (a == "" || a != b) {
		return nil, fmt.Errorf("its lang is not %q, its name's", lang)
	}
	return &ff, nil
}

// findLangCode is the code langs has for code, "" if none.
func findLangCode(code string) string {
	l, _ := findLang(code)
	return l.code
}

// Why a fix is applied or skipped.
const (
	fixApplied = iota
	fixChanged
	fixUnknown
	fixCode
	fixOther
)

// fixEdit replaces the bytes of a JSON value, from start to end, with
// value, a JSON string.
type fixEdit struct {
	start, end int
	value      []byte
}

// fixTarget is a value a fix edits: its document and where it starts.
type fixTarget struct {
	jf    *jfile
	start int
}

// planFix is the edit fx makes to the target's documents, and the
// document, or why it is skipped. seen is the ids already applied, and
// hit the values: a second fix of one id, or of one value by another id
// (two English actions of one identifier), is skipped.
func planFix(fx fix, target, en wpDocs, seen map[string]bool, hit map[fixTarget]bool) (*jfile, fixEdit, int) {
	jf, e, why := planOne(fx, target, en, seen)
	if why != fixApplied {
		return jf, e, why
	}
	if e.start == e.end { // a string the language lacks, added: one per key, by seen
		seen[fx.ID] = true
		return jf, e, why
	}
	if hit[fixTarget{jf, e.start}] {
		return nil, fixEdit{}, fixOther
	}
	seen[fx.ID] = true
	hit[fixTarget{jf, e.start}] = true
	return jf, e, why
}

// planOne is planFix but for marking fx's id applied.
func planOne(fx fix, target, en wpDocs, seen map[string]bool) (*jfile, fixEdit, int) {
	if (fx.Text == nil) == (fx.JS == nil) || seen[fx.ID] {
		return nil, fixEdit{}, fixOther
	}
	if fx.Text != nil && strings.TrimSpace(*fx.Text) == "" {
		return nil, fixEdit{}, fixOther
	}
	id, ok := parseFixID(fx.ID)
	if !ok {
		return nil, fixEdit{}, fixUnknown
	}
	src, ok := en.source(id, en)
	if !ok {
		return nil, fixEdit{}, fixUnknown
	}
	if fx.En == "" {
		return nil, fixEdit{}, fixOther
	}
	if !strings.EqualFold(fx.En, fingerprint(src)) {
		return nil, fixEdit{}, fixChanged
	}
	at := id
	if id.kind == idW {
		if at.n, ok = lineIn(target.w, en.w, id); !ok {
			return nil, fixEdit{}, fixOther
		}
	}
	jf, n := target.find(at, en)
	if n == nil {
		if e, ok := target.addString(id, fx); ok {
			return target.s, e, fixApplied
		}
		return nil, fixEdit{}, fixUnknown
	}
	if id.kind != idW {
		if fx.JS != nil || n.kind != chQuote {
			return nil, fixEdit{}, fixOther
		}
		return jf, fixEdit{n.start, n.end, jsonString(*fx.Text)}, fixApplied
	}
	js := jf.jsOf(n)
	if fx.Text != nil {
		_, semi, ok := jsLiteral(js)
		if !ok || n.kind != chQuote {
			return nil, fixEdit{}, fixCode
		}
		code := string(jsonString(*fx.Text))
		if semi {
			code += ";"
		}
		return jf, fixEdit{n.start, n.end, jsonString(code)}, fixApplied
	}
	if n.kind != chQuote {
		return nil, fixEdit{}, fixCode
	}
	was, ok1 := codeTokens(js)
	now, ok2 := codeTokens(*fx.JS)
	if !ok1 || !ok2 || !slices.Equal(was, now) {
		return nil, fixEdit{}, fixCode
	}
	return jf, fixEdit{n.start, n.end, jsonString(*fx.JS)}, fixApplied
}

// fixID is a parsed fix id: W:KEY#N, C:CATEGORY#I.FIELD, T:PASSAGE#N,
// O:PASSAGE#N (or KNOT) or S:KEY.
type fixID struct {
	kind  byte // idW, idC, idT, idO or idS
	key   string
	n     int
	field string
}

// parseFixID parses a fix's id.
func parseFixID(s string) (fixID, bool) {
	kind, rest, ok := strings.Cut(s, ":")
	if !ok || len(kind) != 1 {
		return fixID{}, false
	}
	id := fixID{kind: kind[0], key: rest}
	switch id.kind {
	case idS:
		return id, true
	case idW, idC, idT, idO:
		i := strings.LastIndex(rest, "#")
		if i < 0 {
			return fixID{}, false
		}
		id.key, rest = rest[:i], rest[i+1:]
		if id.kind == idC {
			if rest, id.field, ok = strings.Cut(rest, "."); !ok || id.field != "title" && id.field != "short" && id.field != "full" {
				return fixID{}, false
			}
		}
		n, err := strconv.Atoi(rest)
		if err != nil || n < 0 || strconv.Itoa(n) != rest {
			return fixID{}, false
		}
		id.n = n
		return id, true
	}
	return fixID{}, false
}

// fingerprint is a fix's fingerprint of its English source text: the
// first 16 hex digits of its SHA-256.
func fingerprint(src string) string {
	h := sha256.Sum256([]byte(src))
	return hex.EncodeToString(h[:])[:16]
}

// jsLiteral is js's value if it is a single JSON string literal, with or
// without a trailing ";", which semi reports.
func jsLiteral(js string) (v string, semi, ok bool) {
	t := strings.TrimSpace(js)
	semi = strings.HasSuffix(t, ";")
	t = strings.TrimSpace(strings.TrimSuffix(t, ";"))
	if !strings.HasPrefix(t, `"`) {
		return "", semi, false
	}
	d := json.NewDecoder(strings.NewReader(t))
	if d.Decode(&v) != nil || strings.TrimSpace(t[d.InputOffset():]) != "" {
		return "", semi, false
	}
	return v, semi, true
}

// jsSource is a text entry's js as the text a fingerprint is of: the
// string, if it is a single literal, else the js trimmed.
func jsSource(js string) string {
	if v, _, ok := jsLiteral(js); ok {
		return v
	}
	return strings.TrimSpace(js)
}

// codeTokens is js's code: its tokens outside its string literals, each
// literal one token, so two with the same tokens differ only in what
// their literals say. A template literal with ${} in it is a token as it
// is. It is false if a literal is unterminated, or a "" or ” one has a
// line break in it.
func codeTokens(js string) ([]string, bool) {
	var out []string
	for i := 0; i < len(js); {
		r, size := utf8.DecodeRuneInString(js[i:])
		switch {
		case unicode.IsSpace(r):
			i += size
		case r == chQuote || r == chApos || r == chBacktick:
			j := i + 1
			for j < len(js) && js[j] != byte(r) {
				if r != chBacktick && (js[j] == chNL || js[j] == chCR) {
					return nil, false // a line break ends no "" or '' literal in JavaScript
				}
				if js[j] == chBackslash {
					j++
				}
				j++
			}
			if j >= len(js) {
				return nil, false
			}
			lit := js[i : j+1]
			if r == chBacktick && strings.Contains(lit, "${") {
				out = append(out, lit)
			} else {
				out = append(out, "\x00string")
			}
			i = j + 1
		case r == chUnder || r == chDollar || unicode.IsLetter(r) || unicode.IsDigit(r):
			j := i
			for j < len(js) {
				r, size := utf8.DecodeRuneInString(js[j:])
				if r != chUnder && r != chDollar && r != chDot && !unicode.IsLetter(r) && !unicode.IsDigit(r) {
					break
				}
				j += size
			}
			out = append(out, js[i:j])
			i = j
		default:
			out = append(out, js[i:][:size])
			i += size
		}
	}
	return out, true
}

// jsonString is s as a JSON string, its non-ASCII letters as they are.
func jsonString(s string) []byte {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.Encode(s)
	return bytes.TrimSuffix(b.Bytes(), []byte("\n"))
}

// wpDocs is a waypoints story's files in one language, parsed; nil for
// one it doesn't have.
type wpDocs struct{ w, c, s *jfile }

// source is the text of id in d, English, for its fingerprint; en is
// the English files, d itself.
func (d wpDocs) source(id fixID, en wpDocs) (string, bool) {
	jf, n := d.find(id, en)
	if n == nil {
		return "", false
	}
	if id.kind == idW {
		return jsSource(jf.jsOf(n)), true
	}
	if n.kind != chQuote {
		return "", false
	}
	return jf.str(n)
}

// addString is the edit that adds string id, which English has and the
// language's strings file lacks, with fx's text: put first in the file's
// object, so no other value moves. Only a "text" fix adds one, and only
// to a file whose object has a key already, so a comma can follow it.
func (d wpDocs) addString(id fixID, fx fix) (fixEdit, bool) {
	if id.kind != idS || fx.Text == nil || d.s == nil || d.s.root.kind != chObject || len(d.s.root.keys) == 0 || d.s.get(d.s.root, id.key) != nil {
		return fixEdit{}, false
	}
	at := d.s.root.start + 1
	v := slices.Concat(jsonString(id.key), []byte{chColon}, jsonString(*fx.Text), []byte{chComma})
	return fixEdit{at, at, v}, true
}

// lineIn finds English "text" entry id.n of en, in waypoint id.key, in d:
// its index there. It is false if the two waypoints don't line up, as the
// Nth of one can be another's in the other. Where the entry counts differ,
// only entries with code are counted: a bare ";" shows nothing. If d has
// no such waypoint, id.n is returned, and find then finds nothing.
func lineIn(d, en *jfile, id fixID) (int, bool) {
	theirs, ours := textEntries(d, id.key), textEntries(en, id.key)
	if theirs == nil || len(theirs) == len(ours) {
		return id.n, true
	}
	if id.n >= len(ours) || !ours[id.n] {
		return 0, false
	}
	said := func(es []bool) (at []int) {
		for i, says := range es {
			if says {
				at = append(at, i)
			}
		}
		return at
	}
	to, from := said(theirs), said(ours)
	if len(to) != len(from) {
		return 0, false
	}
	return to[slices.Index(from, id.n)], true
}

// textEntries is, for each "text" entry of waypoint key of waypoints
// file d, whether it has any code; nil if d has no such waypoint.
func textEntries(d *jfile, key string) []bool {
	if d == nil {
		return nil
	}
	es := d.get(d.root, key)
	if es == nil || es.kind != chArray {
		return nil
	}
	says := []bool{}
	for _, e := range es.kids {
		if s, ok := d.str(d.get(e, "type")); ok && s == "text" {
			js := d.get(e, "js")
			says = append(says, js == nil || strings.Trim(d.jsOf(js), "; \t\r\n") != "")
		}
	}
	return says
}

// find is the node of id's value in d: a text entry's js, an action's
// field or a string; nil if d has no id. A category's action is found
// by its identifier, the one at id's index in en's category.
func (d wpDocs) find(id fixID, en wpDocs) (*jfile, *jnode) {
	switch id.kind {
	case idW:
		if d.w == nil {
			return nil, nil
		}
		es := d.w.get(d.w.root, id.key)
		if es == nil || es.kind != chArray {
			return nil, nil
		}
		n := 0
		for _, e := range es.kids {
			if t := d.w.get(e, "type"); t == nil || t.kind != chQuote {
				continue
			} else if s, _ := d.w.str(t); s != "text" {
				continue
			}
			if n == id.n {
				if js := d.w.get(e, "js"); js != nil && (js.kind == chQuote || js.kind == chOther) {
					return d.w, js
				}
				return nil, nil
			}
			n++
		}
	case idC:
		if d.c == nil || en.c == nil {
			return nil, nil
		}
		acts := en.c.actions(id.key)
		if id.n >= len(acts) {
			return nil, nil
		}
		ident := en.c.get(acts[id.n], "identifier")
		if d.c == en.c {
			if v := d.c.get(acts[id.n], id.field); v != nil && v.kind == chQuote {
				return d.c, v
			}
			return nil, nil
		}
		want, ok := en.c.str(ident)
		if ident == nil || !ok {
			return nil, nil
		}
		for _, a := range d.c.actions(id.key) {
			if got, ok := d.c.str(d.c.get(a, "identifier")); ok && got == want {
				if v := d.c.get(a, id.field); v != nil && v.kind == chQuote {
					return d.c, v
				}
				return nil, nil
			}
		}
	case idS:
		if d.s == nil {
			return nil, nil
		}
		if v := d.s.get(d.s.root, id.key); v != nil && v.kind == chQuote {
			return d.s, v
		}
	}
	return nil, nil
}

// jfile is a JSON file, parsed with where each value is in it.
type jfile struct {
	b    []byte
	root *jnode
}

// jnode is a value in a jfile: its kind, chObject, chArray, chQuote for
// a string, or chOther, and where its bytes start and end.
type jnode struct {
	kind       byte
	start, end int
	keys       []string // an object's
	kids       []*jnode // an object's values, or an array's
	index      map[string]int
	set        *string // fixstamp's: a string value set in place of the bytes
}

// parseDoc parses b, a JSON file, with or without a byte order mark.
func parseDoc(b []byte) (*jfile, error) {
	i := 0
	if bytes.HasPrefix(b, []byte("\xef\xbb\xbf")) {
		i = 3
	}
	if !json.Valid(b[i:]) {
		b = story.NoLastCommas(b)
	}
	if !json.Valid(b[i:]) {
		return nil, errors.New("it isn't valid JSON")
	}
	p := &jparser{src: b, at: i}
	return &jfile{b: b, root: p.value()}, nil
}

// jparser parses JSON known to be valid.
type jparser struct {
	src []byte
	at  int
}

func (p *jparser) ws() {
	for p.at < len(p.src) && (p.src[p.at] == chSpace || p.src[p.at] == chTab || p.src[p.at] == chNL || p.src[p.at] == chCR) {
		p.at++
	}
}

func (p *jparser) value() *jnode {
	p.ws()
	n := &jnode{start: p.at}
	switch c := p.src[p.at]; c {
	case chObject, chArray:
		n.kind = c
		p.at++
		for {
			p.ws()
			if p.src[p.at] == chObjectEnd || p.src[p.at] == chArrayEnd {
				p.at++
				break
			}
			if c == chObject {
				k := p.value()
				n.keys = append(n.keys, jsonUnquote(p.src[k.start:k.end]))
				p.ws()
				p.at++ // chColon
			}
			n.kids = append(n.kids, p.value())
			p.ws()
			if p.src[p.at] == chComma {
				p.at++
			}
		}
	case chQuote:
		n.kind = chQuote
		p.at++
		for p.src[p.at] != chQuote {
			if p.src[p.at] == chBackslash {
				p.at++
			}
			p.at++
		}
		p.at++
	default:
		n.kind = chOther
		for p.at < len(p.src) && !strings.ContainsRune(",}] \t\r\n", rune(p.src[p.at])) {
			p.at++
		}
	}
	n.end = p.at
	return n
}

// jsonUnquote is the value of raw, a JSON string.
func jsonUnquote(raw []byte) string {
	if s, ok := plainString(raw); ok {
		return s
	}
	var s string
	json.Unmarshal(raw, &s)
	return s
}

// plainString is raw's value if it has no escape in it.
func plainString(raw []byte) (string, bool) {
	in := raw[1 : len(raw)-1]
	if bytes.IndexByte(in, chBackslash) >= 0 || !utf8.Valid(in) {
		return "", false
	}
	return string(in), true
}

// get is the value of key in object n, the last if it has more than
// one, as a decoder reads it; nil if it has none, or n isn't an object.
func (d *jfile) get(n *jnode, key string) *jnode {
	if n == nil || n.kind != chObject {
		return nil
	}
	if len(n.keys) > 16 {
		if n.index == nil {
			n.index = make(map[string]int, len(n.keys))
			for i, k := range n.keys {
				n.index[k] = i
			}
		}
		if i, ok := n.index[key]; ok {
			return n.kids[i]
		}
		return nil
	}
	for i := len(n.keys) - 1; i >= 0; i-- {
		if n.keys[i] == key {
			return n.kids[i]
		}
	}
	return nil
}

// str is n's value, if it is a string.
func (d *jfile) str(n *jnode) (string, bool) {
	if n == nil || n.kind != chQuote {
		return "", false
	}
	if n.set != nil {
		return *n.set, true
	}
	return jsonUnquote(d.b[n.start:n.end]), true
}

// jsOf is a text entry's js: its string's value, or its number's text.
func (d *jfile) jsOf(n *jnode) string {
	if s, ok := d.str(n); ok {
		return s
	}
	return strings.TrimSpace(string(d.b[n.start:n.end]))
}

// actions is the actions of category cat in a categories file, the
// last category of that identifier, as the story reads them.
func (d *jfile) actions(cat string) []*jnode {
	if d.root.kind != chArray {
		return nil
	}
	for i := len(d.root.kids) - 1; i >= 0; i-- {
		c := d.root.kids[i]
		if id, ok := d.str(d.get(c, "identifier")); ok && id == cat {
			if a := d.get(c, "actions"); a != nil && a.kind == chArray {
				return a.kids
			}
			return nil
		}
	}
	return nil
}

// edit is d's bytes with edits made.
func (d *jfile) edit(edits []fixEdit) []byte {
	slices.SortStableFunc(edits, func(a, b fixEdit) int { return a.start - b.start })
	var out bytes.Buffer
	at := 0
	for _, e := range edits {
		if e.start < at { // two edits of one value: the first wins
			continue
		}
		out.Write(d.b[at:e.start])
		out.Write(e.value)
		at = e.end
	}
	out.Write(d.b[at:])
	return out.Bytes()
}

// write writes n, of d, to out as indented JSON, its strings' non-ASCII
// letters as they are.
func (d *jfile) write(out *bytes.Buffer, n *jnode, indent string) {
	switch n.kind {
	case chObject, chArray:
		closer := byte(chObjectEnd)
		if n.kind == chArray {
			closer = chArrayEnd
		}
		out.WriteByte(n.kind)
		if len(n.kids) == 0 {
			out.WriteByte(closer)
			return
		}
		for i, k := range n.kids {
			if i > 0 {
				out.WriteByte(chComma)
			}
			out.WriteString("\n" + indent + "  ")
			if n.kind == chObject {
				out.Write(jsonString(n.keys[i]))
				out.WriteString(": ")
			}
			d.write(out, k, indent+"  ")
		}
		out.WriteString("\n" + indent)
		out.WriteByte(closer)
	case chQuote:
		s, _ := d.str(n)
		out.Write(jsonString(s))
	default:
		out.Write(d.b[n.start:n.end])
	}
}

// fixstamp's progress bar: the share of it that reading the package,
// and then its English, takes, before the fixes are stamped.
const (
	fixStampReadShare    = 0.8
	fixStampEnglishShare = 0.95
)

// fixStamp is "storyengine fixstamp": it fills in or refreshes the
// English fingerprint of each fix in a fix file, from its package, or
// with -check reports which need it; it prints counts only.
func fixStamp(args []string, out io.Writer) int {
	quiet, args := hasQuiet(args)
	check := slices.Contains(args, "-check")
	paths := slices.DeleteFunc(slices.Clone(args), func(a string) bool { return a == "-check" })
	if len(paths) != 2 || slices.ContainsFunc(paths, func(a string) bool { return strings.HasPrefix(a, "-") }) {
		fmt.Fprint(out, `usage: storyengine fixstamp [-check] [-q] PACKAGE FIXFILE
       storyengine fixstamp [-check] [-q] STORYFILE FIXFILE

Fills in or refreshes the "en" fingerprint of each fix in FIXFILE, a fix
file (PACKAGE.fix.XX.json) for the story in PACKAGE, from the package's
English, and rewrites FIXFILE in place, in its own order. For your own
story, STORYFILE is its Twee file, or its ink exported to JSON, and
FIXFILE its translation (STORYFILE.fix.XX.json). An O id's is of the text in
FIXFILE's own language. It prints counts only: fixes stamped, already up to date, and with an id the
English doesn't have, which are left as they are. With -check it changes
nothing, and exits 1 if any fix needs stamping or has an unknown id.
On a terminal it shows its progress on stderr, a bar on one line,
redrawn in place and erased before anything else is printed; -q, or
stderr not a terminal, shows none. See docs/bots/fix-files.md.
`)
		return 2
	}
	pkg, path := paths[0], paths[1]
	bar := newProgress("fixstamp "+filepath.Base(path), quiet)
	defer bar.End()
	out = bar.Wrap(out)
	b, err := os.ReadFile(path)
	if err == nil && len(b) > maxFixFile {
		err = errors.New("too big")
	}
	if err != nil {
		fmt.Fprintf(out, "%s: can't be read\n", path)
		return 1
	}
	jf, err := parseDoc(b)
	if err != nil || jf.root.kind != chObject {
		fmt.Fprintf(out, "%s: isn't valid JSON of a fix file\n", path)
		return 1
	}
	bar.Stage("reading "+filepath.Base(pkg), 0, fixStampReadShare)
	var vs []variant
	i := 0
	if st, err := os.Stat(pkg); err == nil && !st.IsDir() && !isPackage(pkg) && isOwnStory(pkg) { // an author's file, in whatever language
		vs, _ = fileVariants(pkg)
		i = slices.IndexFunc(vs, func(v variant) bool { return v.fix == nil })
	} else {
		vs, _ = packageVariants(pkg)
		i = englishOf(vs)
	}
	if i < 0 {
		fmt.Fprintf(out, "%s: no story in English with text a fix file can name in it\n", pkg)
		return 1
	}
	bar.Stage("reading its English", fixStampReadShare, fixStampEnglishShare)
	source := fixSources(vs[i])
	lang, _ := jf.str(jf.get(jf.root, "lang"))
	var own func(id fixID) (string, bool) // O ids', read when one is met
	var stamped, same, unknown int
	fixes := jf.get(jf.root, "fixes")
	if fixes != nil && fixes.kind == chArray {
		bar.Stage("stamping", fixStampEnglishShare, 1)
		for j, e := range fixes.kids {
			bar.Step(int64(j), int64(len(fixes.kids)))
			if e.kind != chObject {
				unknown++
				continue
			}
			s, _ := jf.str(jf.get(e, "id"))
			id, ok := parseFixID(s)
			var src string
			switch {
			case ok && id.kind == idO:
				if own == nil {
					if own = ownSource(vs, lang); own == nil {
						own = func(fixID) (string, bool) { return "", false }
					}
				}
				src, ok = own(id)
			case ok:
				src, ok = source(id)
			}
			if !ok {
				unknown++
				continue
			}
			fp := fingerprint(src)
			if old, ok := jf.str(jf.get(e, "en")); ok && old == fp {
				same++
				continue
			}
			stamped++
			if n := jf.get(e, "en"); n != nil {
				n.kind, n.set = chQuote, &fp
				continue
			}
			at := slices.Index(e.keys, "id") + 1
			e.keys = slices.Insert(e.keys, at, "en")
			e.kids = slices.Insert(e.kids, at, &jnode{kind: chQuote, set: &fp})
			e.index = nil
		}
	}
	if check {
		fmt.Fprintf(out, "%s: %d up to date, %d to stamp, %d unknown id\n", path, same, stamped, unknown)
		if stamped+unknown > 0 {
			return 1
		}
		return 0
	}
	var w bytes.Buffer
	jf.write(&w, jf.root, "")
	w.WriteByte(chNL)
	if !bytes.Equal(w.Bytes(), b) {
		if err := os.WriteFile(path, w.Bytes(), 0o600); err != nil {
			fmt.Fprintf(out, "%s: can't be written\n", path)
			return 1
		}
	}
	fmt.Fprintf(out, "%s: %d stamped, %d already up to date, %d unknown id\n", path, stamped, same, unknown)
	return 0
}
