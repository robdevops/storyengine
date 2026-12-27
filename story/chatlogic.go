package story

import (
	"fmt"
	"regexp"
	"strings"
)

// The lines of a Twee chat story that decide and count, [if key], [else],
// [end if] and [set trust + 1], are macros written the way its other lines
// are: ChatLogic makes each the macro it stands for, <<if $key>>, before
// the story is read, line for line. web/player.html does the same (CHATS).

var (
	chatOpening = regexp.MustCompile(`^\[(?:chat [^\[\]:]+|group [^\[\]:]+:[^\[\]]+)\]$`)
	chatAlmost  = regexp.MustCompile(`(?i)^\[` + chatSpace + `*(?:chat|group)\b[^\[\]]*\]$`)
	chatDecides = regexp.MustCompile(`^\[(if|else` + chatSpace + `*if|else|end` + chatSpace + `*if|set)(?:` + chatSpace + `+(.*))?\]$`)
	chatSets    = regexp.MustCompile(`^\$?([A-Za-z_][A-Za-z0-9_]*)` + chatSpace + `*(.*)$`)
	chatSetOp   = regexp.MustCompile(`^(?:(to\b|==?)|([-+*/])=?)` + chatSpace + `*(.+)$`)
	chatNames   = regexp.MustCompile(`\$([A-Za-z_][A-Za-z0-9_]*)|(?m:^)[^\S\n]*\[(?:set|ask) ([A-Za-z_][A-Za-z0-9_]*)`)
	chatWord    = regexp.MustCompile(`^[A-Za-z0-9_]+`)
	// harlowe is a macro of Twine's own story format, Harlowe.
	harlowe = regexp.MustCompile(`\((if|else-if|elseif|else|unless|set|put|link|link-goto|link-reveal|goto|go-to|print|display|live|after):`)
)

// blanks are what parts two words.
const blanks = " \t"

// ChatVars are the names of the variables in src, a Twee chat story's
// source: those it sets, asks for or writes with a $.
func ChatVars(src string) map[string]bool {
	out := map[string]bool{}
	for _, m := range chatNames.FindAllStringSubmatch(src, -1) {
		out[m[1]+m[2]] = true
	}
	return out
}

// ChatLogic is line, of a Twee chat story with the variables known, as the
// macro it stands for; or as it is, if it stands for none.
func ChatLogic(line string, known map[string]bool) string {
	if !strings.Contains(line, "[") {
		return line
	}
	m := chatDecides.FindStringSubmatch(chatTrim(line))
	if m == nil {
		return line
	}
	rest := chatTrim(m[2])
	switch word := m[1]; {
	case word == "if" && rest != "":
		return "<<if " + chatExpr(rest, known, false) + ">>"
	case word == "else" && rest == "":
		return "<<else>>"
	case word == "set":
		s := chatSets.FindStringSubmatch(rest)
		if s == nil || words[strings.ToLower(s[1])] != "" {
			return line
		}
		if s[2] == "" {
			return "<<set $" + s[1] + " to true>>"
		}
		o := chatSetOp.FindStringSubmatch(s[2])
		switch {
		case o == nil:
			return line
		case o[1] != "":
			return "<<set $" + s[1] + " to " + chatExpr(o[3], known, true) + ">>"
		}
		return "<<set $" + s[1] + " " + o[2] + "= " + chatExpr(o[3], known, false) + ">>"
	case strings.HasPrefix(word, "else") && word != "else" && rest != "":
		return "<<elseif " + chatExpr(rest, known, false) + ">>"
	case strings.HasPrefix(word, "end") && rest == "":
		return "<<endif>>"
	}
	return line
}

// chatExpr is the expression s, of names with no $, as a macro has it. A
// word is a variable; one after "is", "=" or "to" that is no variable known
// is its own text, as are the words after it: [if mood is very happy]. text
// is whether s starts after such a word.
func chatExpr(s string, known map[string]bool, text bool) string {
	var b strings.Builder
	is, said := false, false // after an "is", which a "not" can follow; after a word that is text
	for s != "" {
		c := s[0]
		w := chatWord.FindString(s)
		switch {
		case strings.IndexByte(blanks, c) >= 0:
			b.WriteByte(c)
			s = s[1:]
			continue
		case strings.IndexByte("\"'", c) >= 0 || strings.HasPrefix(s, "“") || strings.HasPrefix(s, "”"):
			open, shut := s[:1], s[:1]
			if c >= 0x80 { // as a phone or a word processor writes them
				open, shut = s[:len("“")], "”"
			}
			in, rest, ok := strings.Cut(s[len(open):], shut)
			if !ok {
				b.WriteString(s)
				return b.String()
			}
			if len(shut) > 1 {
				shut = `"`
			}
			b.WriteString(shut + in + shut)
			s = rest
		case strings.IndexByte("$.", c) >= 0:
			w = chatWord.FindString(s[1:])
			b.WriteString(s[:1+len(w)])
			s = s[1+len(w):]
		case w == "":
			b.WriteByte(c)
			s = s[1:]
			if text = strings.HasPrefix(string(c)+s, "=") || strings.HasPrefix(string(c)+s, "!="); text {
				said = false
				continue
			}
		default:
			s = s[len(w):]
			op := words[strings.ToLower(w)]
			switch {
			case op == "==" || op == "!=" || op == "not" && is:
				b.WriteString(w)
				is, text, said = op == "==", true, false
				continue
			case op != "" || c >= '0' && c <= '9' || strings.HasPrefix(chatTrim(s), "("): // an operator, a number, visited("gate")
				b.WriteString(w)
			case said:
				t := strings.TrimRight(b.String(), " \t")
				b.Reset()
				b.WriteString(strings.TrimSuffix(t, `"`) + " " + w + `"`)
				continue
			case text && !known[w]:
				b.WriteString(`"` + w + `"`)
				is, text, said = false, false, true
				continue
			default:
				b.WriteString("$" + w)
			}
		}
		is, text, said = false, false, false
	}
	return b.String()
}

// IsChat reports whether src, a Twee story's source, is a chat story: its
// StorySettings has "format: chat". An author's own story,
// own, is one too, unless it has another format, if a line opens a chat,
// [chat Alice] or [group Neighbours: Alice, Bob]. A game's own files are
// never read as one by that.
func IsChat(src string, own bool) bool {
	in, chat, set := "", false, false
	for line := range strings.SplitSeq(strings.TrimPrefix(src, "\ufeff"), "\n") {
		if strings.HasPrefix(line, "::") {
			in, _ = passageName(line[2:])
			continue
		}
		if in == "StorySettings" {
			if k, v, ok := strings.Cut(line, ":"); ok && strings.EqualFold(strings.TrimSpace(k), "format") {
				chat, set = strings.EqualFold(strings.TrimSpace(v), "chat"), true
			}
		} else if own && !set && in != "" && !special[in] && chatOpening.MatchString(chatTrim(line)) {
			chat = true
		}
	}
	return chat
}

// ChatMacros is src, a Twee chat story's source, with each line that
// ChatLogic reads as the macro it stands for.
func ChatMacros(src string) string {
	known := ChatVars(src)
	lines := strings.Split(src, "\n")
	for i, l := range lines {
		lines[i] = ChatLogic(l, known)
	}
	return strings.Join(lines, "\n")
}

// ownFaults is what an author's own story, src, was perhaps meant to be:
// a chat story, whose [chat …] line is misspelt or missing, or one for
// another of Twine's story formats.
func ownFaults(src string, chat bool) []string {
	var out []string
	said, in := 0, ""
	for i, line := range strings.Split(src, "\n") {
		if strings.HasPrefix(line, "::") {
			in, _ = passageName(line[2:])
			continue
		}
		if in == "" || special[in] {
			continue
		}
		t := chatTrim(line)
		if m := harlowe.FindStringSubmatch(t); m != nil && len(out) < 20 {
			out = append(out, fmt.Sprintf("line %d: (%s:) is of Harlowe, a story format of Twine's, and is shown as text: write [if key], [else], [end if] and [set key], each on a line of its own", i+1, m[1]))
		}
		if !chat && chatAlmost.MatchString(t) && len(out) < 20 {
			out = append(out, fmt.Sprintf("line %d: %q isn't written like [chat Alice] or [group Neighbours: Alice, Bob], so the story isn't read as a chat story", i+1, clip(t)))
			said = -1 << 20
		}
		if chatSpeaker.MatchString(t) {
			said++
		}
	}
	if !chat && said > 1 {
		out = append(out, "no line like [chat Alice] or [group Neighbours: Alice, Bob]: if the story is to be a chat, start it with one")
	}
	return out
}
