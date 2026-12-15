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
