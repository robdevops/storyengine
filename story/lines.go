package story

import (
	"bytes"
	"encoding/xml"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// This file reads a Twee file's lines and strings for fix files, which
// replace a line's words and nothing else. See docs/bots/fix-files.md.

// SourceLine is where a passage's line is in its file: its first byte
// and the one after its last, the spaces around it left out.
type SourceLine struct{ Start, End int }

// SourceLines is the lines of each passage of Twee file src that say
// something, by passage: not empty ones or comments. Of a passage
// defined twice they are the later one's, as read has it.
func SourceLines(src []byte) map[string][]SourceLine {
	out := map[string][]SourceLine{}
	name := ""
	at := 0
	if bytes.HasPrefix(src, []byte("\ufeff")) {
		at = len("\ufeff")
	}
	for at < len(src) {
		end, next := len(src), len(src)
		if i := bytes.IndexByte(src[at:], '\n'); i >= 0 {
			end, next = at+i, at+i+1
		}
		line := src[at:end]
		if rest, ok := bytes.CutPrefix(line, []byte("::")); ok {
			if name, _ = passageName(string(rest)); name != "" {
				out[name] = nil
			}
		} else if t := bytes.TrimSpace(line); name != "" && len(t) > 0 && !bytes.HasPrefix(t, []byte("//")) {
			start := at + bytes.Index(line, t)
			out[name] = append(out[name], SourceLine{start, start + len(t)})
		}
		at = next
	}
	return out
}

// styleTags are the tags that only style words, which a translation can
// put elsewhere in its line; any other could name who speaks.
var styleTags = map[string]bool{"i": true, "b": true, "em": true, "strong": true, "u": true}

// IsStyleTag reports whether tag, in lower case, only styles words.
func IsStyleTag(tag string) bool { return styleTags[tag] }

var (
	// quotedRE is a string in an expression, which has no escapes.
	quotedRE    = regexp.MustCompile(`"[^"]*"|\x27[^\x27]*\x27`)
	linkInMacro = regexp.MustCompile(`\[\[(.*?)\]\]`)
)

// LineCode is the code in line, a passage's line of Twee: its macros,
// its links' targets, its speaker tags and its variables, in order, so
// that two lines with the same code differ only in what they say. What
// can be said in another order, the variables and what <<print>>s show,
// is sorted between one piece of other code and the next. words reports
// whether the line says anything a translation would change. An end
// marker of the apps' is code too, as the ending is known by it, but not
// in a chat story, which has none.
func LineCode(line string, chat bool) (code []string, words bool) {
	if (&Story{chat: chat}).endMark(htmlTag.ReplaceAllString(line, "")) {
		return []string{"end " + line}, false
	}
	run := 0 // where the pieces that can move, last in code, start
	fixed := func(c string) {
		slices.Sort(code[run:])
		code = append(code, c)
		run = len(code)
	}
	moves := func(c string) { code = append(code, c) }
	says := func(s string) {
		words = words || strings.ContainsFunc(s, unicode.IsLetter)
	}
	link := func(inside string, shown bool) string {
		l := parseLink(inside)
		if t := withReply(l.Text, ""); l.Text == l.Target && t.Reply != "" {
			if _, delay, _ := delayLink(t.Text); delay { // a wait that goes nowhere
				l = t
			}
		}
		if _, delay, _ := delayLink(l.Text); delay {
			says(l.Reply) // what is said while it waits
			busy := ""
			if l.Reply != "" {
				busy = "^"
			}
			return strings.ToLower(strings.Join(strings.Fields(l.Text), " ")) + busy + " " + l.Target
		}
		if shown || l.Text != l.Target {
			says(l.Text)
			says(l.Reply)
		}
		return "link " + l.Target
	}
	pieces := splitBody(line)
	links := 0
	for _, p := range pieces {
		if p.kind == "link" {
			links++
		}
	}
	for i, p := range pieces {
		switch p.kind {
		case "macro":
			m := strings.Join(strings.Fields(p.text), " ")
			if e, ok := printed(m); ok {
				for _, q := range quotedRE.FindAllString(e, -1) {
					says(q)
				}
				moves("print " + quotedRE.ReplaceAllString(e, `""`))
				continue
			}
			if name, rest, _ := strings.Cut(m, " "); strings.EqualFold(name, "textinput") {
				if in, ok := parseInput(rest); ok {
					says(in.Text)
					says(in.Reply)
					reply := ""
					if in.Reply != "" {
						reply = " reply"
					}
					fixed("textinput $" + in.Var + " " + in.Target + reply)
					continue
				}
			}
			fixed("macro " + linkInMacro.ReplaceAllStringFunc(m, func(l string) string {
				return "[[" + link(l[2:len(l)-2], true) + "]]"
			}))
		case "link":
			fixed(link(p.text, links > 1))
		default:
			rest := p.text
			// Links with only |s and spaces between are one choice, where
			// a story's are joined.
			if i > 0 && i+1 < len(pieces) && pieces[i-1].kind == "link" && pieces[i+1].kind == "link" && strings.Trim(rest, "| \t") == "" {
				fixed("joined")
			}
			at := 0
			for _, m := range codeInText.FindAllStringSubmatchIndex(rest, -1) {
				says(rest[at:m[0]])
				at = m[1]
				c := rest[m[0]:m[1]]
				switch {
				case strings.HasPrefix(c, "$"):
					moves("print " + c)
				case m[2] >= 0 && styleTags[strings.ToLower(rest[m[2]:m[3]])]:
				default:
					fixed(c)
				}
			}
			says(rest[at:])
		}
	}
	slices.Sort(code[run:])
	return code, words
}

// ShownVars returns the variables that Twee source src sets to strings
// and only displays: $v in a line, <<$v>> or <<print $v>>. Conditions and
// other macros must not mention them. Variables without any display are
// excluded, since the app might use those itself.
func ShownVars(src []byte) map[string]bool {
	set, seen, used := map[string]bool{}, map[string]bool{}, map[string]bool{}
	names := func(re *regexp.Regexp, s string, in map[string]bool) {
		for _, m := range re.FindAllStringSubmatch(s, -1) {
			in[m[1]] = true
		}
	}
	for name, ls := range SourceLines(src) {
		for _, l := range ls {
			line := string(src[l.Start:l.End])
			if SettingPassage(name) {
				names(nameInCode, line, used)
				continue
			}
			for _, p := range splitBody(line) {
				if p.kind != "macro" {
					in := used
					if p.kind == "text" && !strings.Contains(p.text, "<<") { // else a macro that isn't closed
						in = seen
					}
					names(varInCode, p.text, in)
					continue
				}
				if e, ok := printed(p.text); ok && varOnly.MatchString(strings.TrimSpace(e)) {
					names(varInCode, e, seen)
					continue
				}
				if m := setWords.FindStringSubmatch(p.text); m != nil {
					set[m[2]] = true
					continue
				}
				names(varInCode, p.text, used)
				bare := quotedRE.ReplaceAllString(linkInMacro.ReplaceAllString(p.text, ""), "")
				names(nameInCode, bare, used) // a $ can be left out
			}
		}
	}
	maps.DeleteFunc(set, func(v string, _ bool) bool { return used[v] || !seen[v] })
	return set
}

var (
	varOnly    = regexp.MustCompile(`^\$[A-Za-z_][A-Za-z0-9_]*$`)
	varInCode  = regexp.MustCompile(`\$([A-Za-z_][A-Za-z0-9_]*)`)
	nameInCode = regexp.MustCompile(`\b([A-Za-z_][A-Za-z0-9_]*)`)
	// setWords is a <<set>> of one variable to a string and nothing else.
	setWords = regexp.MustCompile(`^(\s*(?i:set)\s+\$([A-Za-z_][A-Za-z0-9_]*)\s*(?:=|\s(?i:to)\s)\s*)("[^"]*"|\x27[^\x27]*\x27)(\s*;?\s*)$`)
)

// LineCodeShown is LineCode with the words that line sets variables of
// shown, a story's ShownVars, to taken as words: they aren't in its code.
// A string with code in it, a tag or a variable, stays code.
func LineCodeShown(line string, shown map[string]bool, chat bool) (code []string, words bool) {
	said := false
	line = macroOrLink.ReplaceAllStringFunc(line, func(c string) string {
		in, ok := strings.CutPrefix(c, "<<")
		if in, ok = strings.CutSuffix(in, ">>"); !ok {
			return c
		}
		m := setWords.FindStringSubmatch(in)
		if m == nil || !shown[m[2]] || codeInText.MatchString(m[3]) || strings.TrimSpace(m[3][1:len(m[3])-1]) == "" {
			return c
		}
		said = said || strings.ContainsFunc(m[3], unicode.IsLetter)
		return "<<" + m[1] + "\"\x00\"" + m[4] + ">>"
	})
	code, words = LineCode(line, chat)
	return code, words || said
}

// CodeFits reports whether a line of code text can take the place of one
// of code was: the same, but that it can leave out a variable the line
// only shows: its value can be a word in another language.
func CodeFits(was, text []string) bool {
	for _, c := range was {
		if len(text) > 0 && text[0] == c {
			text = text[1:]
		} else if e, ok := strings.CutPrefix(c, "print "); !ok || !varOnly.MatchString(e) {
			return false
		}
	}
	return len(text) == 0
}

// codeInText is what is code in a line's text: a tag, a variable, or
// the | between links.
var codeInText = regexp.MustCompile(`</?([A-Za-z][A-Za-z0-9-]*)\s*/?>|\$[A-Za-z_][A-Za-z0-9_]*|\||\[\[|\]\]|<<|>>`)

// SettingPassage reports whether passage name is one of a story's
// settings, like StorySpeakers, which nobody is shown.
func SettingPassage(name string) bool { return special[name] }

// OnlyLink reports whether line is one link and nothing else, not a
// delay, whose text is also its target: a button, if the passage has
// another link, else just where the story goes on.
func OnlyLink(line string) bool {
	ps := splitBody(line)
	if len(ps) != 1 || ps[0].kind != "link" {
		return false
	}
	l := parseLink(ps[0].text)
	_, delay, _ := delayLink(l.Text)
	return !delay && l.Text == l.Target
}

// StringsXML is an Android strings file of strs, which ReadStrings reads
// back as they are.
func StringsXML(strs map[string]string) []byte {
	var b bytes.Buffer
	b.WriteString("<resources>\n")
	esc := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\x27", "\\\x27", "\n", `\n`, "\t", `\t`)
	for _, k := range slices.Sorted(maps.Keys(strs)) {
		b.WriteString(`<string name="`)
		xml.EscapeText(&b, []byte(k))
		b.WriteString(`">"`)
		xml.EscapeText(&b, []byte(esc.Replace(strs[k])))
		b.WriteString("\"</string>\n")
	}
	b.WriteString("</resources>\n")
	return b.Bytes()
}
