package main

import (
	"cmp"
	"fmt"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/robdevops/storyengine/internal/ink"
	"github.com/robdevops/storyengine/internal/inkchat"
	"github.com/robdevops/storyengine/story"
)

// Fix files for a compiled-ink story's package (fix.go): a fix of
// T:KNOT#N replaces the Nth piece of text of the knot the author named
// KNOT, and one of S:KEY a string of its strings table. What of a piece
// is the story's code, its speaker prefix or a direction to the app,
// stays. O:KNOT#N names the piece in the language's own file, where the
// knot has another number of pieces than in English. In a translation made from another of the package's languages, a
// knot with another number of pieces there is the English one, if it is
// translated whole. See docs/bots/fix-files.md.

// inkText is a "^text" string of an ink part: its node, and whether it
// is a value the story computes with, not one it shows.
type inkText struct {
	n     *jnode
	value bool
}

// inkKnot is a knot's pieces of text, in the order of its file, blank
// ones left out, and the part they are in.
type inkKnot struct {
	doc   *jfile
	n     *jnode
	path  string
	texts []inkText
}

// text is piece n of k, "^" taken off.
func (k inkKnot) text(n int) (string, bool) {
	if n >= len(k.texts) {
		return "", false
	}
	s, _ := k.doc.str(k.texts[n].n)
	return strings.TrimPrefix(s, "^"), true
}

// inkKnots is the knots with text of the ink parts at paths, which read
// reads, by name. One name in two parts names neither's. With start set,
// the text before the first knot is the knot "".
func inkKnots(paths []string, read func(string) ([]byte, error), start bool) (map[string]inkKnot, error) {
	out, twice := map[string]inkKnot{}, map[string]bool{}
	for _, p := range paths {
		b, err := read(p)
		if err != nil {
			return nil, fmt.Errorf("%s can't be read: %v", filepath.Base(p), err)
		}
		doc, err := parseDoc(b)
		if err != nil {
			return nil, fmt.Errorf("%s can't be read: %v", filepath.Base(p), err)
		}
		root := doc.get(doc.root, "root")
		if root == nil || root.kind != chArray || len(root.kids) == 0 {
			return nil, fmt.Errorf("%s can't be read: it has no root", filepath.Base(p))
		}
		if first := root.kids[0]; start && first.kind == chArray {
			k := inkKnot{doc: doc, n: first, path: p}
			if k.collect(first); len(k.texts) > 0 {
				out[""] = k
			}
		}
		top := root.kids[len(root.kids)-1]
		for i, name := range top.keys {
			k := inkKnot{doc: doc, n: top.kids[i], path: p}
			k.collect(top.kids[i])
			if len(k.texts) == 0 {
				continue
			}
			if _, ok := out[name]; ok {
				twice[name] = true
			}
			out[name] = k
		}
	}
	for name := range twice {
		delete(out, name)
	}
	return out, nil
}

// inkBinary and inkUnary are ink's native functions, by how many values
// each takes; each gives one.
var (
	inkBinary = map[string]bool{"+": true, "-": true, "/": true, "*": true, "%": true, "==": true, ">": true, "<": true,
		">=": true, "<=": true, "!=": true, "&&": true, "||": true, "MIN": true, "MAX": true, "POW": true, "?": true, "!?": true}
	inkUnary = map[string]bool{"_": true, "!": true, "FLOOR": true, "CEILING": true, "INT": true, "FLOAT": true}
)

// The flags of an ink choice point: what it takes off the stack.
const (
	inkChoiceCond  = 1
	inkChoiceStart = 2
	inkChoiceOnly  = 4
)

// collect adds the pieces of text of container c to k. A string the
// story makes ("str" to "/str") is one it shows only if a choice takes it
// as its text, or it is printed; any other, one it compares or keeps in a
// variable, is a value.
func (k *inkKnot) collect(c *jnode) {
	if c == nil || c.kind != chArray || len(c.kids) == 0 {
		return
	}
	var stack [][]int // each value on the stack: the pieces it is made of
	var str []int
	inStr, inTag := false, false
	pop := func() []int {
		if len(stack) == 0 {
			return nil
		}
		v := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		return v
	}
	shown := func(at []int) {
		for _, i := range at {
			k.texts[i].value = false
		}
	}
	for i, x := range c.kids {
		switch x.kind {
		case chArray:
			k.collect(x)
		case chObject:
			if i == len(c.kids)-1 { // the container's named ones, and its name and flags
				for _, sub := range x.kids {
					k.collect(sub)
				}
				continue
			}
			switch {
			case k.doc.get(x, "*") != nil:
				flags := 0
				if f := k.doc.get(x, "flg"); f != nil {
					fmt.Sscan(string(k.doc.b[f.start:f.end]), &flags)
				}
				if flags&inkChoiceCond != 0 {
					pop()
				}
				if flags&inkChoiceOnly != 0 {
					shown(pop())
				}
				if flags&inkChoiceStart != 0 {
					shown(pop())
				}
			case k.doc.get(x, "VAR=") != nil, k.doc.get(x, "temp=") != nil:
				pop()
			case k.doc.get(x, "CNT?") != nil, k.doc.get(x, "VAR?") != nil, k.doc.get(x, "^->") != nil, k.doc.get(x, "^var") != nil, k.doc.get(x, "list") != nil:
				stack = append(stack, nil)
			case k.doc.get(x, "->") != nil, k.doc.get(x, "#") != nil:
			default: // a function's call takes what it takes
				stack = nil
			}
		case chOther: // a number, true or false
			stack = append(stack, nil)
		case chQuote:
			s, _ := k.doc.str(x)
			if strings.HasPrefix(s, "^") {
				if strings.TrimSpace(s[1:]) == "" {
					continue
				}
				if inStr {
					str = append(str, len(k.texts))
				}
				k.texts = append(k.texts, inkText{x, inStr || inTag})
				continue
			}
			switch {
			case s == "str":
				inStr, str = true, nil
			case s == "/str":
				inStr = false
				stack = append(stack, str)
			case s == "#":
				inTag = true
			case s == "/#":
				inTag = false
			case s == "out":
				shown(pop())
			case s == "pop":
				pop()
			case s == "du":
				if len(stack) > 0 {
					stack = append(stack, stack[len(stack)-1])
				}
			case inkBinary[s]:
				pop()
				pop()
				stack = append(stack, nil)
			case inkUnary[s]:
				pop()
				stack = append(stack, nil)
			case s == "ev", s == "/ev", s == "\n", s == "nop", s == "<>":
			default:
				stack = nil
			}
		}
	}
}

// inkDirectives are the directives of the story of knots.
func inkDirectives(knots map[string]inkKnot) inkchat.Directives {
	var texts []string
	for _, k := range knots {
		for n, t := range k.texts {
			if s, _ := k.text(n); !t.value {
				texts = append(texts, s)
			}
		}
	}
	return inkchat.DirectivesIn(texts)
}

// textMarks are a string's own marks, which its translation keeps: the
// places its values go, and tags.
var textMark = regexp.MustCompile(`\{[^{}]*\}|<[^<>]*>|%[-+0-9.$]*[a-zA-Z@]`)

// sameMarks reports whether text can take the place of was: its marks
// the same, in any order.
func sameMarks(was, text string) bool {
	a, b := textMark.FindAllString(was, -1), textMark.FindAllString(text, -1)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}

// hasLetter reports whether s says something in letters.
func hasLetter(s string) bool { return strings.ContainsFunc(s, unicode.IsLetter) }

// spaced is text with the spaces was has at its ends.
func spaced(was, text string) string {
	in := strings.TrimSpace(was)
	i := strings.Index(was, in)
	return was[:i] + strings.TrimSpace(text) + was[i+len(in):]
}

// inkCode is what of a piece of text is the story's code, which a
// translation keeps, and whether it says anything else: a package's
// Directives' Code, or an author's story.ChatCode.
type inkCode func(text string) (code string, words bool)

// needsFix reports whether piece n of k says something a translation
// translates.
func (k inkKnot) needsFix(n int, code inkCode) bool {
	s, _ := k.text(n)
	_, words := code(s)
	return words && !k.texts[n].value && hasLetter(s)
}

// fixText is the edit of piece n of k that gives it text, or false if it
// can't have it: the piece's code would change, or it is one the story
// computes with.
func (k inkKnot) fixText(n int, text string, code inkCode) (fixEdit, bool) {
	was, _ := k.text(n)
	kept, words := code(was)
	if now, _ := code(text); !words || k.texts[n].value || now != kept || strings.ContainsAny(text, "\r\n\x00") {
		return fixEdit{}, false
	}
	x := k.texts[n].n
	return fixEdit{x.start, x.end, jsonString("^" + spaced(was, text))}, true
}

// values is the set of strings k computes with, sorted.
func (k inkKnot) values() []string {
	var out []string
	for n, t := range k.texts {
		if t.value {
			s, _ := k.text(n)
			out = append(out, s)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// inkSwap is the fixes of a knot that has another number of pieces of
// text in the language a translation is made from than in English: they
// can be used only in the English knot, taken whole in place of that
// language's.
type inkSwap struct {
	edits map[int]fixEdit // by piece, of the English file
	code  int             // fixes that would change a piece's code
	other int             // second fixes of a piece
}

// add adds a fix of piece n of k, the English knot.
func (s *inkSwap) add(k inkKnot, n int, text string, code inkCode) {
	if _, ok := s.edits[n]; ok {
		s.other++
	} else if e, ok := k.fixText(n, text, code); ok {
		s.edits[n] = e
	} else {
		s.code++
	}
}

// skipped is how many fixes s has, none of them used.
func (s *inkSwap) skipped() int { return len(s.edits) + s.code + s.other }

// knot is k, the English knot, with the fixes in it.
func (s *inkSwap) knot(k inkKnot) []byte {
	var edits []fixEdit
	for _, e := range s.edits {
		edits = append(edits, fixEdit{e.start - k.n.start, e.end - k.n.start, e.value})
	}
	return (&jfile{b: k.doc.b[k.n.start:k.n.end]}).edit(edits)
}

// swappable is which of swaps, by knot, can be made in target, the
// language's knots: those with a fix for every piece of the English
// knot, of en, that needs one, whose strings the story computes with are
// the language's too, and whose English knot fits in the language's
// story (ink.Program.Exchange).
func swappable(swaps map[string]*inkSwap, target, en map[string]inkKnot, code inkCode) map[string]bool {
	names := map[string][]string{} // by the language's part
	for name, s := range swaps {
		k, t := en[name], target[name]
		whole := t.n != nil && name != ink.GlobalDeclName && len(s.edits) > 0
		for n := 0; whole && n < len(k.texts); n++ {
			_, ok := s.edits[n]
			whole = ok || !k.needsFix(n, code)
		}
		if whole && slices.Equal(k.values(), t.values()) {
			names[t.path] = append(names[t.path], name)
		}
	}
	out := map[string]bool{}
	if len(names) == 0 {
		return out
	}
	from := map[string]*jfile{} // each part's English one, by its knots' names; nil if they are in two
	for name, t := range target {
		if k, ok := en[name]; ok {
			if was, ok := from[t.path]; ok && was != k.doc {
				k.doc = nil
			}
			from[t.path] = k.doc
		}
	}
	for path, names := range names {
		if from[path] == nil {
			continue
		}
		theirs, err := ink.Load(from[path].b)
		if err != nil {
			continue
		}
		ours, err := ink.Load(target[names[0]].doc.b)
		if err != nil {
			continue
		}
		maps.Copy(out, ours.Exchange(theirs, names))
	}
	return out
}

// applyInk is apply for a compiled-ink story's fixes.
func (f *fixSet) applyInk(fixes []fix) {
	target, err := inkKnots(f.ti, f.read, f.own())
	if err != nil {
		f.broken = err.Error()
		return
	}
	en := target
	if !slices.Equal(f.ti, f.ei) {
		if en, err = inkKnots(f.ei, f.read, f.own()); err != nil {
			en = nil // an English file that can't be read has no ids
		}
	}
	named := false // whether someone in the story is called You
	for _, k := range target {
		for n := range k.texts {
			if s, ok := k.text(n); ok && story.NamesYou([]byte(s)) {
				named = true
			}
		}
	}
	code := inkCode(func(line string) (string, bool) {
		c, words := story.ChatCode(line)
		if !named && story.ChatYou(line) {
			c = "You " + c
		}
		return c, words
	})
	if !f.own() {
		code = inkDirectives(en).Code
	}
	enStrs, strs := f.readStrs(f.es), f.readStrs(f.ts)
	edits := map[string][]fixEdit{}
	docs := map[string]*jfile{}
	seen := map[string]bool{}
	swaps := map[string]*inkSwap{}
	fixedStrs := false
	for _, fx := range fixes {
		id, ok := parseFixID(fx.ID)
		src, found := "", false
		switch {
		case !ok:
		case id.kind == idO:
			src, found = target[id.key].text(id.n)
			src = strings.TrimSpace(src)
		case id.kind == idT:
			src, found = en[id.key].text(id.n)
			src = strings.TrimSpace(src)
		case id.kind == idS && strs != nil:
			src, found = enStrs[id.key]
		}
		if !f.usable(fx, seen, src, found) {
			continue
		}
		text := strings.TrimSpace(*fx.Text)
		if id.kind == idS {
			was := cmp.Or(strs[id.key], src)
			if !sameMarks(was, text) || strings.Count(strings.TrimSpace(was), "\n") != strings.Count(text, "\n") {
				f.counts.code++
				continue
			}
			strs[id.key], fixedStrs = text, true
		} else {
			k := target[id.key]
			same := len(k.texts) == len(en[id.key].texts)
			if id.kind == idO && (same || f.base != "" || f.made) { // T names it, or it is no correction
				f.counts.other++
				continue
			}
			if id.kind == idT && !same { // its Nth is perhaps another piece
				if f.base == "" {
					f.counts.other++
					continue
				}
				if swaps[id.key] == nil {
					swaps[id.key] = &inkSwap{edits: map[int]fixEdit{}}
				}
				swaps[id.key].add(en[id.key], id.n, text, code)
				continue
			}
			e, ok := k.fixText(id.n, text, code)
			if !ok {
				f.counts.code++
				continue
			}
			docs[k.path] = k.doc
			edits[k.path] = append(edits[k.path], e)
		}
		seen[fx.ID] = true
		f.counts.applied++
	}
	swapped := swappable(swaps, target, en, code)
	for name, s := range swaps {
		if !swapped[name] {
			f.counts.other += s.skipped()
			continue
		}
		k := target[name]
		docs[k.path] = k.doc
		edits[k.path] = append(edits[k.path], fixEdit{k.n.start, k.n.end, s.knot(en[name])})
		f.counts.applied += len(s.edits)
		f.counts.code += s.code
		f.counts.other += s.other
	}
	f.files = map[string][]byte{}
	for path, es := range edits {
		f.files[path] = docs[path].edit(es)
	}
	if fixedStrs {
		f.files[f.ts] = stringsJSON(strs)
	}
	if !f.made {
		return
	}
	for name, k := range en {
		for n := range k.texts {
			if k.needsFix(n, code) && !seen[fmt.Sprintf("T:%s#%d", name, n)] {
				f.missing++
			}
		}
	}
	for key, s := range enStrs {
		if hasLetter(s) && !seen["S:"+key] {
			f.missing++
		}
	}
}

// usable reports whether fx, whose English is src if found, can be tried,
// and counts it if not: it has a text and an id the English has, applied
// by no fix before it, and was made against that English.
func (f *fixSet) usable(fx fix, seen map[string]bool, src string, found bool) bool {
	switch {
	case fx.Text == nil || fx.JS != nil || seen[fx.ID] || strings.TrimSpace(*fx.Text) == "":
		f.counts.other++
	case !found:
		f.counts.unknown++
	case fx.En == "":
		f.counts.other++
	case !strings.EqualFold(fx.En, fingerprint(src)):
		f.counts.changed++
	default:
		return true
	}
	return false
}

// inkReader reads the parts of v, a compiled-ink variant, by their paths.
func inkReader(v variant) func(path string) ([]byte, error) {
	read := sharedReader(v.archive)
	return func(path string) ([]byte, error) { return read(inkEntry(v, path), maxEntry) }
}

// afresh is f with nothing applied yet: a compiled-ink story's fixed
// parts, as big as its package's, are then kept only while its engine is
// built.
func (f *fixSet) afresh() *fixSet {
	if f == nil {
		return nil
	}
	return &fixSet{path: f.path, lang: f.lang, pkg: f.pkg, tw: f.tw, tc: f.tc, ts: f.ts, ew: f.ew, ec: f.ec, es: f.es,
		tt: f.tt, et: f.et, hasEn: f.hasEn, ti: f.ti, ei: f.ei, read: f.read, base: f.base, made: f.made, from: f.from}
}

// ownSource is what gives the text an O id names, the language's own, in
// vs, a package's stories; nil if it has none in language lang.
func ownSource(vs []variant, lang string) func(id fixID) (string, bool) {
	i := slices.IndexFunc(vs, func(v variant) bool { return (len(v.ink) > 0 || v.twee != "") && sameLang(v.id, lang) })
	if i < 0 {
		return nil
	}
	source := fixSources(vs[i])
	return func(id fixID) (string, bool) {
		id.kind = idT
		return source(id)
	}
}

// inkSources is fixSources of v, a compiled-ink package's English story,
// or an author's own.
func inkSources(v variant) func(id fixID) (string, bool) {
	paths, read := v.ink, inkReader(v)
	if v.own() {
		paths, read = []string{v.inkOwn}, (&fixSet{}).rawOpen
	}
	knots, _ := inkKnots(paths, read, v.own())
	strs := (&fixSet{pkg: v.pkg}).readStrs(v.inkStrings)
	return func(id fixID) (string, bool) {
		switch id.kind {
		case idT:
			s, ok := knots[id.key].text(id.n)
			return strings.TrimSpace(s), ok
		case idS:
			s, ok := strs[id.key]
			return s, ok
		}
		return "", false
	}
}
