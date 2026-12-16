package story

import (
	"cmp"
	"encoding/xml"
	"fmt"
	"io"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// This file holds what a game package's own files say of its story that
// an add-on would: Derived, the special passages and settings made of
// it, read between the story and its add-ons (ParseLayered), and the
// rules on a story's own text that find them. See docs/FORMAT.md.

// Derived is what a story's game package says of it. Each field set is
// a special passage, or a StorySettings line, of the layer Twee writes.
type Derived struct {
	Title                   string
	Busy, BusyLong, Waiting []Said // for each speaker; one with Speaker "" for any
	Checkpoints             []Link // Start's first
	Endings                 []string
	Speakers                [][2]string // tag and name
	Extras                  []Link      // title, target and the line offering it
	Joined                  bool
	DefaultSpeaker          string
}

// Said is a line of StoryBusy or StoryWaiting, for one speaker, by tag or
// <<d>> ID, or "" for any; or, with If, an <<if>>'s condition, when it
// holds.
type Said struct{ Speaker, Text, If string }

// Settings is d's StorySettings lines.
func (d Derived) Settings() []string {
	var out []string
	if d.Joined {
		out = append(out, "choices: joined")
	}
	if d.DefaultSpeaker != "" {
		out = append(out, "default speaker: "+d.DefaultSpeaker)
	}
	return out
}

// Twee is d as Twee: a passage for each field set, its text shown as
// written.
func (d Derived) Twee() string {
	var b strings.Builder
	pass := func(name string, lines ...string) {
		if len(lines) > 0 {
			fmt.Fprintf(&b, ":: %s\n%s\n\n", name, strings.Join(lines, "\n"))
		}
	}
	if t := strings.TrimSpace(noControls(d.Title)); t != "" {
		pass("StoryTitle", t)
	}
	for i, ss := range [][]Said{d.Busy, d.BusyLong, d.Waiting} {
		if len(ss) > 0 {
			pass([]string{"StoryBusy", "StoryBusyLong", "StoryWaiting"}[i], bySpeaker(ss))
		}
	}
	var lines []string
	for _, c := range d.Checkpoints {
		lines = append(lines, fmt.Sprintf("[[%s|%s]]", linkText(c.Text), c.Target))
	}
	pass("StoryCheckpoints", lines...)
	lines = nil
	for _, e := range d.Endings {
		lines = append(lines, fmt.Sprintf("[[%s|%s]]", e, e))
	}
	pass("StoryEndings", lines...)
	lines = nil
	for _, sp := range d.Speakers {
		lines = append(lines, sp[0]+": "+strings.TrimSpace(noControls(sp[1])))
	}
	pass("StorySpeakers", lines...)
	lines = nil
	for _, x := range d.Extras {
		lines = append(lines, fmt.Sprintf("[[%s^%s|%s]]", linkText(x.Text), linkText(x.Reply), x.Target))
	}
	pass("StoryExtras", lines...)
	pass("StorySettings", d.Settings()...)
	return b.String()
}

// bySpeaker is ss as one passage's body: the one line, or an <<if>> on
// _speaker, or on each one's If, the line for any speaker last.
func bySpeaker(ss []Said) string {
	if len(ss) == 1 && ss[0].Speaker == "" {
		return plainText(ss[0].Text)
	}
	var b strings.Builder
	for i, s := range ss {
		cond := cmp.Or(s.If, fmt.Sprintf("_speaker is %q", s.Speaker))
		switch {
		case s.Speaker == "" && s.If == "":
			b.WriteString("<<else>>")
		case i == 0:
			b.WriteString("<<if " + cond + ">>")
		default:
			b.WriteString("<<elseif " + cond + ">>")
		}
		b.WriteString(strings.ReplaceAll(plainText(s.Text), "\n", " "))
	}
	return b.String() + "<<endif>>"
}

// ReadStrings reads a strings file, named name: an Android strings file,
// strings_XX.xml, its <string name="id"> each, or a JSON one.
func ReadStrings(name string, r io.Reader) (map[string]string, error) {
	if !strings.EqualFold(filepath.Ext(name), ".xml") {
		return readStrings(r)
	}
	dec := xml.NewDecoder(io.LimitReader(r, maxJSON))
	out := map[string]string{}
	id, depth := "", 0 // depth: in a <string>, how many elements deep
	var text strings.Builder
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return out, nil
		} else if err != nil {
			return nil, fmt.Errorf("it isn't valid XML")
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if depth > 0 || t.Name.Local == "string" {
				if depth++; depth == 1 {
					id = ""
					for _, a := range t.Attr {
						if a.Name.Local == "name" {
							id = a.Value
						}
					}
					text.Reset()
				}
			}
		case xml.EndElement:
			if depth > 0 {
				if depth--; depth == 0 {
					out[id] = androidText(text.String())
				}
			}
		case xml.CharData:
			if depth > 0 {
				text.Write(t)
			}
		}
	}
}

// androidText is a string's text, t, as Android reads it: the spaces
// at either end cut, those between not in quotes one space, the quotes
// cut, and each escape, a backslash and the character it stands for, or
// n, t or u and four hex digits, a new line, a tab or that character.
func androidText(t string) string {
	var b strings.Builder
	quoted, space := false, false
	t = strings.TrimSpace(t)
	for k := 0; k < len(t); k++ {
		c := t[k : k+1]
		white := !quoted && strings.Contains(" \t\n\r", c)
		switch {
		case c == `\` && k+1 < len(t):
			k++
			if n, err := strconv.ParseUint(t[k+1:min(k+5, len(t))], 16, 32); t[k] == 'u' && err == nil && k+5 <= len(t) {
				b.WriteRune(rune(n))
				k += 4
			} else {
				b.WriteString(cmp.Or(map[byte]string{'n': "\n", 't': "\t"}[t[k]], t[k:k+1]))
			}
		case c == `"`:
			quoted = !quoted
		case white && space:
		case white:
			b.WriteString(" ")
		default:
			b.WriteString(c)
		}
		space = white
	}
	return b.String()
}

// Keyed is the ids in strs that re matches, in order.
func Keyed(strs map[string]string, re *regexp.Regexp) []string {
	var out []string
	for _, k := range slices.Sorted(maps.Keys(strs)) {
		if re.MatchString(k) {
			out = append(out, k)
		}
	}
	return out
}

// stamp is a build stamp at the end of a title: a word of six or more
// digits.
var stamp = regexp.MustCompile(`\s+\d{6,}$`)

// Unstamped is title without a build stamp at its end, and whether it
// had one.
func Unstamped(title string) (string, bool) {
	t := stamp.ReplaceAllString(strings.TrimSpace(title), "")
	return t, t != strings.TrimSpace(title) && t != ""
}

// minorWords are those TitleCase writes in lower case inside a title.
var minorWords = map[string]bool{"a": true, "an": true, "the": true, "and": true, "or": true, "of": true, "in": true,
	"to": true, "on": true, "at": true, "for": true, "by": true, "with": true, "but": true, "nor": true}

// TitleCase is title, a game's, in title case: each word of Latin
// letters in capitals, longer than three letters (of any length if the
// title has no lower-case Latin letter, as then none can be told from
// the rest), with only its first a capital, and each minor word
// (minorWords), capitals or lower case or with only its first a capital,
// in lower case, but for the first and last word and one after a colon,
// which get only a first capital if in capitals. Other words, in mixed
// case or another script, are left as they are.
func TitleCase(title string) string {
	words := strings.Split(title, " ")
	shortest := 4 // the fewest letters a word in capitals given one capital has
	if !strings.ContainsFunc(title, func(r rune) bool { return unicode.IsLower(r) && unicode.Is(unicode.Latin, r) }) {
		shortest = 1
	}
	for i, w := range words {
		lead := strings.IndexFunc(w, unicode.IsLetter)
		if lead < 0 {
			continue
		}
		end := strings.LastIndexFunc(w, unicode.IsLetter)
		_, size := utf8.DecodeRuneInString(w[end:])
		core := w[lead : end+size]
		if strings.ContainsFunc(core, func(r rune) bool { return unicode.IsLetter(r) && !unicode.Is(unicode.Latin, r) }) {
			continue
		}
		lower, upper := strings.ToLower(core), strings.ToUpper(core)
		first, _ := utf8.DecodeRuneInString(core)
		capital := string(unicode.ToUpper(first)) + lower[len(string(unicode.ToLower(first))):]
		edge := i == 0 || i == len(words)-1 || strings.HasSuffix(strings.TrimRightFunc(strings.Join(words[:i], " "), unicode.IsSpace), ":")
		switch {
		case minorWords[lower] && !edge && (core == lower || core == upper || core == capital):
			core = lower
		case core == upper && (minorWords[lower] || utf8.RuneCountInString(strings.Map(keepLetters, core)) >= shortest):
			core = capital
		}
		words[i] = w[:lead] + core + w[end+size:]
	}
	return strings.Join(words, " ")
}

// keepLetters is r if it is a letter, else nothing, for strings.Map.
func keepLetters(r rune) rune {
	if unicode.IsLetter(r) {
		return r
	}
	return -1
}

// MarkedEndings is the passages whose one way on leads to a passage
// with no links, all of whose lines are end markers: each an ending,
// before a last line it may share with others.
func (s *Story) MarkedEndings() []string {
	into := map[string][]string{}
	for _, name := range s.Order {
		if special[name] {
			continue
		}
		var to []string
		for _, l := range s.links(s.Passages[name].Body) {
			for _, t := range l.Targets() {
				if !slices.Contains(to, t) {
					to = append(to, t)
				}
			}
		}
		if len(to) == 1 {
			into[to[0]] = append(into[to[0]], name)
		}
	}
	end := map[string]bool{}
	for _, name := range s.Order {
		p := s.Passages[name]
		if len(into[name]) == 0 || special[name] || len(s.links(p.Body)) > 0 {
			continue
		}
		marks := 0
		for line := range strings.SplitSeq(p.Body, "\n") {
			if strings.TrimSpace(line) != "" && !s.endMark(line) {
				marks = -1
				break
			} else if strings.TrimSpace(line) != "" {
				marks++
			}
		}
		for _, e := range into[name] {
			end[e] = marks > 0
		}
	}
	return slices.DeleteFunc(slices.Clone(s.Order), func(name string) bool { return !end[name] })
}

// SpeakerIDs is the tags paired in a passage and the <<d>> IDs of the
// story, in lower case: those that may name who speaks, each with how
// many times the story uses it.
func (s *Story) SpeakerIDs() map[string]int {
	out := map[string]int{}
	for _, p := range s.Passages {
		paired := pairedTags(p.Body)
		for _, m := range htmlTag.FindAllStringSubmatch(p.Body, -1) {
			if name := strings.ToLower(m[2]); m[1] == "" && paired[name] {
				out[name]++
			}
		}
		for _, pc := range split(p.Body) {
			if m, rest := macroName(pc.text); pc.kind == "macro" && m == "d" && rest != "" {
				out[strings.ToLower(rest)]++
			}
		}
	}
	return out
}

// texts is the text of each line of each of s's passages, but the
// special ones and their blank lines, without its macros, links and tags.
func (s *Story) texts() map[string][]string {
	out := map[string][]string{}
	for name, p := range s.Passages {
		if special[name] {
			continue
		}
		for line := range strings.SplitSeq(p.Body, "\n") {
			if strings.TrimSpace(line) == "" {
				continue
			}
			var b strings.Builder
			for _, pc := range split(line) {
				if pc.kind == "text" || pc.kind == "verbatim" {
					b.WriteString(htmlTag.ReplaceAllString(pc.text, " ") + " ")
				}
			}
			out[name] = append(out[name], b.String())
		}
	}
	return out
}

// apostrophe writes a typographic apostrophe as a plain one.
var apostrophe = strings.NewReplacer("\u2019", "'")

// wordRE is a word: letters, perhaps joined by apostrophes.
var wordRE = regexp.MustCompile(`\p{L}+(?:['’]\p{L}+)*`)

// SpeakerNames is the name s's text gives each speaker it tags with one
// of tags: the name (a word of letters, a capital and then lower case,
// the text never writes in lower case, nor is the plural, with an s, of
// one it does) that starts with the tag, case aside, the one written
// most, unless that is a title, written before a name more often than
// not, and a name is written after it; else the name most often written
// after a word starting with the tag, with only spaces between; "" if
// none is written twice.
func (s *Story) SpeakerNames(tags []string) []string {
	used, lower := map[string]int{}, map[string]bool{}
	var pairs [][2]string // each word, and the capitalised one after it with only spaces between
	for _, text := range s.texts() {
		text := strings.Join(text, "\n")
		at := wordRE.FindAllStringIndex(text, -1)
		for i, m := range at {
			w := text[m[0]:m[1]]
			if first, _ := utf8.DecodeRuneInString(w); unicode.IsLower(first) {
				lower[w] = true
			} else if !strings.ContainsAny(w, "'’") {
				used[w]++
				if i > 0 && strings.Trim(text[at[i-1][1]:m[0]], " \t") == "" {
					pairs = append(pairs, [2]string{text[at[i-1][0]:at[i-1][1]], w})
				}
			}
		}
	}
	isName := func(w string) bool {
		first, size := utf8.DecodeRuneInString(w)
		return unicode.IsUpper(first) && size < len(w) && strings.ToLower(w[size:]) == w[size:] &&
			!lower[strings.ToLower(w)] && !lower[strings.ToLower(strings.TrimSuffix(w, "s"))]
	}
	most := func(n map[string]int, ok func(string) bool) string {
		best := ""
		for _, w := range slices.Sorted(maps.Keys(n)) {
			if n[w] >= 2 && isName(w) && ok(w) && n[w] > n[best] {
				best = w
			}
		}
		return best
	}
	out := make([]string, len(tags))
	for i, tag := range tags {
		tag = strings.ToLower(tag)
		after := map[string]int{} // names after a word starting with tag
		for _, p := range pairs {
			if strings.HasPrefix(strings.ToLower(p[0]), tag) {
				after[p[1]]++
			}
		}
		named := most(used, func(w string) bool { return strings.HasPrefix(strings.ToLower(w), tag) })
		later := most(after, func(w string) bool { return w != named })
		titled := 0 // how often named is written before a name
		for _, p := range pairs {
			if p[0] == named && isName(p[1]) {
				titled++
			}
		}
		if named == "" || later != "" && 2*titled > used[named] {
			named = later
		}
		out[i] = named
	}
	return out
}

// scripts are those a word ends where its letters change from one to
// another of: a word may be written with no space before or after it.
var scripts = []*unicode.RangeTable{unicode.Latin, unicode.Cyrillic, unicode.Greek, unicode.Han, unicode.Hiragana,
	unicode.Katakana, unicode.Hangul, unicode.Arabic, unicode.Hebrew, unicode.Thai, unicode.Devanagari}

// SameNames is, for each of names, each a name written in ref, the same
// story in another language, the string of s's text written where it is,
// "" if none. A name's lines are those of ref with it, each matched with
// the line of s's passage of the same name, or its whole text if it
// hasn't as many lines; with without[i] not "", no line with a word
// starting with that counts for the name, in its lines or out. Of the
// strings of letters in at least a third of the name's lines, the best
// is the one whose lines match them best, by F1 (twice those with both,
// over those with either, counted each), the longest on a tie. The name
// is the best, or, if one of those that start it or start with it,
// matching at least three quarters as well, is written as a word (all
// of a run of letters, or of one script's in it, with no Chinese
// character, as nothing marks where a word of them ends), the one
// written most so.
func (s *Story) SameNames(ref *Story, names, without []string) []string {
	const longest = 12                                       // the most letters a string may have
	theirs, mine := map[string]string{}, map[string]string{} // the text of each line, or passage
	ours := s.texts()
	for p, lines := range ref.texts() {
		switch {
		case len(ours[p]) == 0:
		case len(ours[p]) != len(lines):
			theirs[p], mine[p] = strings.Join(lines, "\n"), strings.Join(ours[p], "\n")
		default:
			for i := range lines {
				at := fmt.Sprintf("%s\x00%d", p, i)
				theirs[at], mine[at] = lines[i], ours[p][i]
			}
		}
	}
	for p, lines := range ours {
		if _, ok := ref.Passages[p]; !ok {
			mine[p] = strings.Join(lines, "\n")
		}
	}
	has, skip := make([][]string, len(names)), make([][]string, len(names)) // for each name, its lines, and those left out
	for _, p := range slices.Sorted(maps.Keys(theirs)) {
		ws := wordRE.FindAllString(apostrophe.Replace(theirs[p]), -1)
		for i, n := range names {
			switch {
			case slices.ContainsFunc(ws, func(w string) bool { return without[i] != "" && strings.HasPrefix(strings.ToLower(w), without[i]) }):
				skip[i] = append(skip[i], p)
			case n != "" && slices.ContainsFunc(ws, func(w string) bool { return w == n || strings.HasPrefix(w, n+"'") }):
				has[i] = append(has[i], p)
			}
		}
	}
	count := func(lines []string, keep func(string) bool) map[string]int { // the strings in lines, in how many of them
		out := map[string]int{}
		for _, p := range lines {
			seen := map[string]bool{}
			grams(mine[p], longest, func(g string, _ bool) {
				if !seen[g] && keep(g) {
					seen[g] = true
					out[g]++
				}
			})
		}
		return out
	}
	in, left := make([]map[string]int, len(names)), make([]map[string]int, len(names)) // each name's strings, in how many of its lines, and of those left out
	all := map[string]int{}                                                            // those strings, in how many of s's lines
	for i, ps := range has {
		in[i] = count(ps, func(string) bool { return true })
		maps.DeleteFunc(in[i], func(g string, n int) bool { return 3*n < len(ps) })
		left[i] = count(skip[i], func(g string) bool { _, ok := in[i][g]; return ok })
		for g := range in[i] {
			all[g] = 0
		}
	}
	words := map[string]int{} // how many times each is written as a word
	for _, text := range mine {
		seen := map[string]bool{}
		grams(text, longest, func(g string, word bool) {
			if _, ok := all[g]; ok && !seen[g] {
				seen[g] = true
				all[g]++
			}
			if _, ok := all[g]; ok && word && !strings.ContainsFunc(g, func(r rune) bool { return unicode.Is(unicode.Han, r) }) {
				words[g]++
			}
		})
	}
	out := make([]string, len(names))
	for i, ps := range has {
		f1 := func(g string) float64 { return float64(2*in[i][g]) / float64(len(ps)+all[g]-left[i][g]) }
		top := 0.0
		for g := range in[i] {
			top = max(top, f1(g))
		}
		best, word := "", ""
		for _, g := range slices.Sorted(maps.Keys(in[i])) {
			if f1(g) == top && utf8.RuneCountInString(g) > utf8.RuneCountInString(best) {
				best = g
			}
		}
		for _, g := range slices.Sorted(maps.Keys(in[i])) {
			if f1(g) >= 0.75*top && (strings.HasPrefix(g, best) || strings.HasPrefix(best, g)) && words[g] > words[word] {
				word = g
			}
		}
		out[i] = cmp.Or(word, best)
	}
	return out
}

// grams calls each with each string of letters in text, of two to most,
// and whether it is a word: all of a run of letters, or of a script in
// one (scripts).
func grams(text string, most int, each func(g string, word bool)) {
	var at, script []int // where each letter of a run starts, and its script
	flush := func(end int) {
		at = append(at, end)
		edge := func(k int) bool { // whether a word may start or end at letter k
			return k == 0 || k == len(script) || script[k-1] != script[k] && script[k-1] > 0 && script[k] > 0
		}
		for i := 0; i+2 < len(at); i++ {
			for j := i + 2; j < len(at) && j-i <= most; j++ {
				each(text[at[i]:at[j]], edge(i) && edge(j))
			}
		}
		at, script = at[:0], script[:0]
	}
	for k, r := range text {
		if unicode.IsLetter(r) || unicode.IsMark(r) {
			at = append(at, k)
			script = append(script, 1+slices.IndexFunc(scripts, func(t *unicode.RangeTable) bool { return unicode.Is(t, r) }))
		} else if len(at) > 0 {
			flush(k)
		}
	}
	if len(at) > 0 {
		flush(len(text))
	}
}

// SetsSo reports whether one of s's <<set>>s of $name, done alone,
// leaves c holding.
func (s *Story) SetsSo(name string, c Cond) bool {
	for _, p := range s.Passages {
		for _, pc := range split(p.Body) {
			if m, rest := macroName(pc.text); pc.kind == "macro" && m == "set" {
				sets, _ := ParseSet(rest)
				for _, a := range sets {
					if v := (Vars{}); a.Name == name && !a.Temp {
						if a.Apply(v); c.True(v) {
							return true
						}
					}
				}
			}
		}
	}
	return false
}

// SetValues is the values s's <<set>>s of $name leave it holding, each
// done alone, in the file's order, each once.
func (s *Story) SetValues(name string) []any {
	var out []any
	for _, pn := range s.Order {
		p := s.Passages[pn]
		if p == nil {
			continue
		}
		for _, pc := range split(p.Body) {
			if m, rest := macroName(pc.text); pc.kind == "macro" && m == "set" {
				sets, _ := ParseSet(rest)
				for _, a := range sets {
					if v := (Vars{}); a.Name == name && !a.Temp {
						a.Apply(v)
						if x, ok := v[name]; ok && !slices.Contains(out, x) && len(out) < maxSetValues {
							out = append(out, x)
						}
					}
				}
			}
		}
	}
	return out
}

// maxSetValues is the most values SetValues gives.
const maxSetValues = 256

// SamePassage reports whether special passage name's bodies a and b mean
// the same: the same checkpoints, in order, by label and passage, Start
// labelled startLabel the same as not at all; the
// same endings, extra stories, speakers or settings, in any order; the
// same title, or lines, spaces aside.
func SamePassage(name, a, b string) bool {
	marks := strings.NewReplacer(verbatimMarks[:1], "", verbatimMarks[1:], "")
	norm := func(body string) []string {
		var out []string
		switch name {
		case "StoryCheckpoints", "StoryEndings", "StoryExtras":
			for _, l := range scanLinks(body) {
				out = append(out, strings.TrimSpace(l.Text)+"|"+l.Target+"^"+strings.TrimSpace(l.Reply))
			}
			if name == "StoryCheckpoints" {
				if len(out) > 0 && strings.HasPrefix(out[0], startLabel+"|") {
					out = out[1:] // as Start is labelled with none
				}
				return out
			}
		default:
			for line := range strings.SplitSeq(body, "\n") {
				if f := strings.Fields(marks.Replace(line)); len(f) > 0 {
					out = append(out, strings.Join(f, " "))
				}
			}
			if name != "StorySpeakers" && name != "StorySettings" {
				return out
			}
			for i, l := range out {
				out[i] = strings.ToLower(l)
			}
		}
		slices.Sort(out)
		return out
	}
	return slices.Equal(norm(a), norm(b))
}

// SameEndings reports whether StoryEndings bodies a and b mean the same
// for s, as SamePassage says, but for an entry with no name whose
// passage has no link, which ends the story listed or not, and one
// whose passage s lacks, which play ignores: both are set aside.
func (s *Story) SameEndings(a, b string) bool {
	kept := func(body string) []string {
		var out []string
		for _, l := range scanLinks(body) {
			p := s.Passages[l.Target]
			name, reply := strings.TrimSpace(l.Text), strings.TrimSpace(l.Reply)
			if p == nil || (name == "" || name == l.Target) && reply == "" && s.cont[l.Target] == "" && s.ends(p.Body) {
				continue
			}
			out = append(out, name+"|"+l.Target+"^"+reply)
		}
		slices.Sort(out)
		return out
	}
	return slices.Equal(kept(a), kept(b))
}
