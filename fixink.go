package main

import (
	"cmp"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/robdevops/storyengine/internal/inkchat"
)

// Fix files for a compiled-ink story's package (fix.go): a fix of
// T:KNOT#N replaces the Nth piece of text of the knot the author named
// KNOT, and one of S:KEY a string of its strings table. What of a piece
// is the story's code, its speaker prefix or a direction to the app,
// stays. See docs/FORMAT.md.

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
// reads, by name. One name in two parts names neither's.
func inkKnots(paths []string, read func(string) ([]byte, error)) (map[string]inkKnot, error) {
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
		top := root.kids[len(root.kids)-1]
		for i, name := range top.keys {
			k := inkKnot{doc: doc, path: p}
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

// applyInk is apply for a compiled-ink story's fixes.
func (f *fixSet) applyInk(fixes []fix) {
	target, err := inkKnots(f.ti, f.read)
	if err != nil {
		f.broken = err.Error()
		return
	}
	en := target
	if !slices.Equal(f.ti, f.ei) {
		if en, err = inkKnots(f.ei, f.read); err != nil {
			en = nil // an English file that can't be read has no ids
		}
	}
	directives := inkDirectives(en)
	enStrs, strs := f.readStrs(f.es), f.readStrs(f.ts)
	edits := map[string][]fixEdit{}
	docs := map[string]*jfile{}
	seen := map[string]bool{}
	fixedStrs := false
	for _, fx := range fixes {
		id, ok := parseFixID(fx.ID)
		src, found := "", false
		switch {
		case !ok:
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
			if !sameMarks(was, text) || strings.Count(was, "\n") != strings.Count(text, "\n") {
				f.counts.code++
				continue
			}
			strs[id.key], fixedStrs = text, true
		} else {
			k := target[id.key]
			if len(k.texts) != len(en[id.key].texts) { // its Nth is perhaps another piece
				f.counts.other++
				continue
			}
			was, _ := k.text(id.n)
			code, words := directives.Code(was)
			if now, _ := directives.Code(text); !words || k.texts[id.n].value || now != code || strings.ContainsAny(text, "\r\n\x00") {
				f.counts.code++
				continue
			}
			n := k.texts[id.n].n
			docs[k.path] = k.doc
			edits[k.path] = append(edits[k.path], fixEdit{n.start, n.end, jsonString("^" + spaced(was, text))})
		}
		seen[fx.ID] = true
		f.counts.applied++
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
		for n, t := range k.texts {
			s, _ := k.text(n)
			if _, words := directives.Code(s); words && !t.value && hasLetter(s) && !seen[fmt.Sprintf("T:%s#%d", name, n)] {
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
		tt: f.tt, et: f.et, hasEn: f.hasEn, ti: f.ti, ei: f.ei, read: f.read, base: f.base, made: f.made}
}

// inkSources is fixSources of v, a compiled-ink package's English story.
func inkSources(v variant) func(id fixID) (string, bool) {
	knots, _ := inkKnots(v.ink, inkReader(v))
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
