package story

import (
	"cmp"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// Check is what's wrong with s, each problem one line, in the file's
// order; none means the story plays. It reports links to passages that
// don't exist, passages no path reaches, unbalanced <<if>> and
// <<silently>>, a second <<else>>, macros and links split across lines,
// links after an end marker, bad delays and expressions, passages that
// loop to themselves, variables read but never set, and, first, what a
// converted story skipped. Passages no path reaches are reported a block
// at a time, a line for each group linked among themselves, by the
// passages the group starts at and how many it holds. An engine story's
// problems are its Engine's Check.
func Check(s *Story) []string { return check(s, false) }

// CheckEach is Check with a line for each passage no path reaches, in
// place of one for each block of them.
func CheckEach(s *Story) []string { return check(s, true) }

// check is Check, with each passage no path reaches on a line of its own
// if each is set.
func check(s *Story, each bool) []string {
	if s.Engine == nil {
		return s.check(each)
	}
	out := s.Engine.Check(each)
	if s.brackets {
		for i, l := range out {
			out[i] = asBrackets(l)
		}
	}
	return out
}

var (
	chatMacroSaid = regexp.MustCompile(`<<(if|elseif|else|endif|set)( .*?)?>>`)
	chatVarSaid   = regexp.MustCompile(`^\$([A-Za-z_][A-Za-z0-9_]*) is read`)
)

// asBrackets is problem, of a chat story that decides in bracket lines,
// with the macros they were read as named as they are written.
func asBrackets(problem string) string {
	problem = chatVarSaid.ReplaceAllString(problem, "$1 is read")
	return chatMacroSaid.ReplaceAllStringFunc(problem, func(m string) string {
		p := chatMacroSaid.FindStringSubmatch(m)
		word := map[string]string{"elseif": "else if", "endif": "end if"}[p[1]]
		return "[" + cmp.Or(word, p[1]) + strings.ReplaceAll(p[2], "$", "") + "]"
	})
}

// check is check for a story of passages.
func (s *Story) check(each bool) []string {
	out := slices.Clone(s.Skipped)
	if s.BadPace != "" {
		out = append(out, fmt.Sprintf("%s: pace: %s; the story keeps the default pace", where(s.Passages["StorySettings"]), s.BadPace))
	}
	if s.BadReleased != "" {
		out = append(out, fmt.Sprintf("%s: released: %q isn't a date, like 2019-03-07 or 7 March 2019; the story is listed as undated", where(s.Passages["StorySettings"]), clip(s.BadReleased)))
	}
	if s.BadBusy != "" {
		out = append(out, fmt.Sprintf("%s: busy: %q is neither \"every delay\" nor \"own only\"; the busy line is posted at delays of 30s or more", where(s.Passages["StorySettings"]), clip(s.BadBusy)))
	}
	if n := s.AudioLines(); n > 0 && !s.chat && (s.Sound == nil || s.Sound.Open == nil) {
		lines := "lines"
		if n == 1 {
			lines = "line"
		}
		out = append(out, fmt.Sprintf("%d <<audio>> %s, with no sounds to play: each line is posted as its text alone", n, lines))
	}
	for _, why := range s.badAfterEnd {
		out = append(out, fmt.Sprintf("%s: %s, left out", where(s.Passages["StoryAfterEnd"]), why))
	}
	for i, name := range s.Twice {
		used, at := "the last one is used", s.Passages[name]
		if i < len(s.twiceAt) {
			at = s.twiceAt[i] // (where it was defined again, not what replaced it later)
		}
		if name == "StoryTitle" {
			used = "the first one is the title"
			if s.titleAt != nil && s.titleAt.File != at.File {
				used = "the title is the one made from the package"
			}
		}
		out = append(out, fmt.Sprintf("%s: defined more than once; %s", where(at), used))
	}
	set, read := map[string]bool{}, map[string]string{} // read: variable → first passage that reads it
	note := func(vars []string, where string) {
		for _, name := range vars {
			if _, ok := read[name]; !ok {
				read[name] = where
			}
		}
	}
	bare, bareAt := map[string]int{}, map[string]string{} // words read as their text: how often, and where first
	var bareOrder []string
	noteBare := func(words []string, p *Passage) {
		for _, w := range words {
			if bare[w] == 0 {
				bareOrder = append(bareOrder, w)
				bareAt[w] = where(p)
			}
			bare[w]++
		}
	}
	// words in typographic quotes, and methods no expression knows: how
	// often, where first
	curly, odd := map[string]int{}, map[string]int{}
	curlyAt, oddAt := map[string]string{}, map[string]string{}
	var curlyOrder, oddOrder []string
	noteRead := func(words, methods []string, p *Passage) {
		for _, w := range words {
			if curly[w] == 0 {
				curlyOrder, curlyAt[w] = append(curlyOrder, w), where(p)
			}
			curly[w]++
		}
		for _, m := range methods {
			if odd[m] == 0 {
				oddOrder, oddAt[m] = append(oddOrder, m), where(p)
			}
			odd[m]++
		}
	}
	for _, name := range s.Order {
		p := s.Passages[name]
		var ifs []bool // each open <<if>>: whether its <<else>> was met
		silent := 0
		for i, line := range strings.Split(p.Body, "\n") {
			for _, pc := range splitShared(line) { // as played: a "<<choice" just before its link is dropped
				if pc.kind == "text" && strings.Contains(pc.text, "<<") {
					out = append(out, fmt.Sprintf("%s: line %d has a \"<<\" with no \">>\": a macro must be on one line, else it is shown as text", where(p), p.Line+1+i))
					break
				}
				if pc.kind == "text" && strings.Contains(pc.text, "[[") {
					out = append(out, fmt.Sprintf("%s: line %d has a \"[[\" with no \"]]\": a link must be on one line; its text to the line's end is left out", where(p), p.Line+1+i))
					break
				}
			}
		}
		if !s.chat {
			out = append(out, checkAudioLines(p)...)
		}
		for _, pc := range splitShared(p.Body) {
			switch pc.kind {
			case "text":
				if s.chat { // an [ask] sets its variable
					for line := range strings.SplitSeq(pc.text, "\n") {
						if m := chatAskLine.FindStringSubmatch(line); m != nil {
							set[m[1]] = true
						}
					}
				}
				if pc.stray {
					out = append(out, fmt.Sprintf("%s: a stray \">>\" after a link, left out", where(p)))
				}
			case "link":
				if pc.fixed {
					out = append(out, fmt.Sprintf("%s: a link's passage starts with \"[[\", read without it", where(p)))
				}
				if p.Name != "StoryAfterEnd" { // its delays, and its links' faults (badAfterEnd)
					out = append(out, checkLink(s, p, parseLink(pc.text))...)
				}
			case "macro":
				mname, rest := macroName(pc.text)
				if e, ok := printed(pc.text); ok {
					c, err := ParseCond(e)
					if err != nil {
						out = append(out, fmt.Sprintf("%s: <<%s>>: %v", where(p), clip(strings.TrimSpace(pc.text)), err))
						continue
					}
					note(c.vars, p.Name)
					noteBare(c.bare, p)
					noteRead(c.curly, c.odd, p)
					out = append(out, checkVisits(s, p, c)...)
					continue
				}
				switch mname {
				case "if", "elseif":
					switch {
					case mname == "if":
						ifs = append(ifs, false)
					case len(ifs) == 0:
						out = append(out, fmt.Sprintf("%s: <<elseif>> with no <<if>>", where(p)))
					case ifs[len(ifs)-1]:
						out = append(out, fmt.Sprintf("%s: an <<elseif>> after <<else>>, never taken", where(p)))
					}
					c, err := ParseCond(rest)
					if err != nil {
						out = append(out, fmt.Sprintf("%s: <<%s %s>>: %v", where(p), mname, clip(rest), err))
						continue
					}
					note(c.vars, p.Name)
					noteBare(c.bare, p)
					noteRead(c.curly, c.odd, p)
					out = append(out, checkVisits(s, p, c)...)
				case "else":
					switch {
					case len(ifs) == 0:
						out = append(out, fmt.Sprintf("%s: <<else>> with no <<if>>", where(p)))
					case ifs[len(ifs)-1]:
						out = append(out, fmt.Sprintf("%s: a second <<else>> in one <<if>>, never taken", where(p)))
					default:
						ifs[len(ifs)-1] = true
					}
				case "endif":
					if len(ifs) == 0 {
						out = append(out, fmt.Sprintf("%s: <<endif>> with no <<if>>", where(p)))
					} else {
						ifs = ifs[:len(ifs)-1]
					}
				case "silently":
					silent++
				case "endsilently":
					if silent == 0 {
						out = append(out, fmt.Sprintf("%s: <<endsilently>> with no <<silently>>", where(p)))
					} else {
						silent--
					}
				case "set":
					sets, err := ParseSet(rest)
					if err != nil {
						out = append(out, fmt.Sprintf("%s: <<set %s>>: %v", where(p), clip(rest), err))
						continue
					}
					for _, a := range sets {
						if !a.Temp {
							set[a.Name] = true
						}
						note(a.vars, p.Name)
						noteBare(a.bare, p)
						noteRead(a.curly, a.odd, p)
						if a.fixed != "" {
							out = append(out, fmt.Sprintf("%s: <<set %s>>: %s", where(p), clip(rest), a.fixed))
						}
					}
				case "choice":
					for _, l := range scanLinks("<<" + pc.text + ">>") {
						out = append(out, checkLink(s, p, l)...)
					}
				case "textinput":
					in, ok := parseInput(rest)
					if !ok {
						out = append(out, fmt.Sprintf("%s: a <<textinput>> that isn't <<textinput $name \"[[text|Passage]]\">>, perhaps with a reply in double quotes after the link, left out", where(p)))
						continue
					}
					if silent > 0 {
						out = append(out, fmt.Sprintf("%s: a <<textinput>> in <<silently>>: never asked", where(p)))
						continue
					}
					if !s.NeverAsk[in.Var] {
						set[in.Var] = true
					}
					out = append(out, checkLink(s, p, Link{Text: in.Text, Target: in.Target})...)
				case "countdown":
					if ms, err := strconv.Atoi(strings.TrimSpace(rest)); err != nil || ms < 0 || ms > maxCountdown {
						out = append(out, fmt.Sprintf("%s: a <<countdown>> that isn't a number of milliseconds up to an hour, left out", where(p)))
					}
				case "img":
					if s.chat {
						out = append(out, fmt.Sprintf("%s: an <<img>>, left out of a chat story: write [picture gate.png], or Alice: [picture gate.png]", where(p)))
					} else if imgName(rest) == "" {
						out = append(out, fmt.Sprintf("%s: an <<img>> that names no picture, a name with no space or one in double quotes, left out", where(p)))
					}
				case "audio":
					if s.chat {
						out = append(out, fmt.Sprintf("%s: an <<audio>>, left out of a chat story: write [voice steps.mp3], or Alice: [voice steps.mp3]", where(p)))
					} else if imgName(rest) == "" {
						out = append(out, fmt.Sprintf("%s: an <<audio>> that names no clip, a name with no space or one in double quotes, left out", where(p)))
					}
				case "beat":
					if _, ok := beatOf(rest); !ok {
						out = append(out, fmt.Sprintf("%s: a <<beat>> that isn't a delay of a second to an hour, left out", where(p)))
					}
				case "typing":
					if _, ok := typingOf(rest); !ok {
						out = append(out, fmt.Sprintf("%s: a <<typing>> that isn't a delay of 0s to an hour, perhaps with \"after\" and another, left out", where(p)))
					}
				case "display":
					if s.Passages[displayName(rest)] == nil {
						out = append(out, fmt.Sprintf("%s: <<display>> of %q, which isn't a passage: it shows nothing", where(p), clip(displayName(rest))))
					} else if s.cont[displayName(rest)] != "" {
						out = append(out, fmt.Sprintf("%s: <<display>> of %q, which has a pause: the pause, and its links, take over this passage", where(p), clip(displayName(rest))))
					}
				}
			}
		}
		if len(ifs) > 0 {
			out = append(out, fmt.Sprintf("%s: an <<if>> with no <<endif>>", where(p)))
		}
		if silent > 0 {
			out = append(out, fmt.Sprintf("%s: a <<silently>> with no <<endsilently>>", where(p)))
		}
		pcs := splitShared(p.Body)
		if len(s.linksIn(s.upToMark(pcs), false)) < len(s.linksIn(pcs, false)) {
			out = append(out, fmt.Sprintf("%s: a link after the end marker, which is never taken", where(p)))
		}
		if _, cut := joinedCut(pcs); s.Joined && cut && !special[p.Name] {
			out = append(out, fmt.Sprintf("%s: text after its first line with a link, outside any <<if>>, which with joined choices is never shown", where(p)))
		}
		if loopsToItself(s, p) {
			out = append(out, fmt.Sprintf("%s: its one link leads straight back to it, so it would loop forever", where(p)))
		}
	}
	walked := s.walk() // once, for both what is unreachable and the endings
	if each {
		for _, name := range unreachable(s, walked) {
			out = append(out, fmt.Sprintf("%s: no path from %s reaches it", where(s.Passages[name]), clip(s.Start)))
		}
	} else {
		for _, b := range blocks(s, unreachable(s, walked)) {
			out = append(out, b.line(s))
		}
	}
	var unset []string
	for name := range read {
		if !set[name] {
			unset = append(unset, name)
		}
	}
	sort.Strings(unset)
	for _, name := range unset {
		out = append(out, fmt.Sprintf("$%s is read (first in %q) but never set: it reads as 0, and prints as nothing", name, clip(read[name])))
	}
	for _, w := range bareOrder {
		times := "times"
		if bare[w] == 1 {
			times = "time"
		}
		out = append(out, fmt.Sprintf("%s: the word %q is read as text (%d %s in all): if it was meant as a variable, write $%s", bareAt[w], clip(w), bare[w], times, clip(w)))
	}
	for _, w := range curlyOrder {
		out = append(out, fmt.Sprintf("%s: the word %s, in typographic quotes, is read with its quotes, as the apps' engine reads it (%s in all): only the same word in the same quotes equals it", curlyAt[w], clip(w), times(curly[w])))
	}
	for _, m := range oddOrder {
		out = append(out, fmt.Sprintf("%s: .%s() is no method an expression knows: it reads as the value, as text (%s in all)", oddAt[m], clip(m), times(odd[m])))
	}
	if len(s.endingsIn(walked)) == 0 {
		out = append(out, "no passage ends the story: every passage has a link")
	}
	return out
}

// times is n times, in words.
func times(n int) string {
	if n == 1 {
		return "1 time"
	}
	return fmt.Sprintf("%d times", n)
}

// checkVisits is the problems in c's visited("name") in passage p.
func checkVisits(s *Story, p *Passage, c Cond) []string {
	var out []string
	for _, name := range c.visits {
		if s.Passages[name] == nil {
			out = append(out, fmt.Sprintf("%s: visited(%q), which isn't a passage: it is always 0", where(p), clip(name)))
		}
	}
	return out
}

// checkLink is what's wrong with link l in passage p.
func checkLink(s *Story, p *Passage, l Link) []string {
	var out []string
	if l.Target == "" {
		return []string{fmt.Sprintf("%s: a link with no passage", where(p))}
	}
	switch {
	case p.Name == "StoryExtras":
		out = append(out, checkExtra(s, p, l)...)
	case strings.TrimSpace(l.Text) == "":
		out = append(out, fmt.Sprintf("%s: a choice with no text: its button shows its passage's name", where(p)))
	}
	for _, t := range l.Targets() {
		if s.Passages[t] == nil {
			out = append(out, fmt.Sprintf("%s: a link to %q, which isn't a passage", where(p), clip(t)))
		}
	}
	if _, _, err := delayLink(l.Text); err != nil {
		out = append(out, fmt.Sprintf("%s: a link starting \"delay\" that isn't a delay (%v), so an ordinary link", where(p), err))
	}
	return out
}

// checkExtra lists the problems of link l in StoryExtras (p) besides a
// missing passage: a link dropped for want of a title, for a special
// target or for a repeated target, and a title equal to the story's.
func checkExtra(s *Story, p *Passage, l Link) []string {
	title := strings.TrimSpace(l.Text)
	switch {
	case title == "":
		return []string{fmt.Sprintf("%s: a link with no title: no extra story is made of it", where(p))}
	case special[l.Target]:
		return []string{fmt.Sprintf("%s: a link to %q, a special passage: no extra story is made of it", where(p), clip(l.Target))}
	case title == s.Title:
		return []string{fmt.Sprintf("%s: the extra story %q has its story's title: neither can be started by it", where(p), clip(title))}
	}
	for _, x := range s.Extras {
		if x.Target == l.Target && x.Text != title {
			return []string{fmt.Sprintf("%s: a second link to %q: only the first is an extra story", where(p), clip(l.Target))}
		}
	}
	return nil
}

// loopsToItself reports whether p's only link is a plain one back to p,
// with no delay: it would be played again and again at once.
func loopsToItself(s *Story, p *Passage) bool {
	if _, end := s.Ending(p.Name); end || special[p.Name] {
		return false
	}
	links := scanLinks(p.Body)
	if len(links) != 1 || links[0].Choice || links[0].Target != p.Name {
		return false
	}
	_, delay, _ := delayLink(links[0].Text)
	return !delay
}

// unreachable is, from s's walk w, the passages no link leads to from Start, nor from
// an extra story's start (StoryExtras), whatever branches are taken, in
// the file's order; special passages are left out. A passage that only
// an ending StoryEndings lists leads to, like a last passage the
// endings shared, is skipped on purpose, so it isn't one.
func unreachable(s *Story, w reached) []string {
	seen := maps.Clone(w.linked) // as Reachable, from s's walk w
	maps.Copy(seen, w.shown)
	for i := range s.Extras {
		maps.Copy(seen, s.Extra(i).Reachable())
	}
	var todo []string
	for name := range seen {
		if _, end := s.Ending(name); end && s.Passages[name] != nil {
			todo = append(todo, name)
		}
	}
	for len(todo) > 0 {
		name := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		p := s.Passages[name]
		if p == nil {
			continue
		}
		for _, l := range s.links(p.Body) {
			if !seen[l.Target] {
				seen[l.Target] = true
				todo = append(todo, l.Target)
			}
		}
	}
	var out []string
	for _, name := range s.Order {
		if !seen[name] && !special[name] {
			out = append(out, name)
		}
	}
	return slices.Clip(out)
}

// A block is passages no path reaches that are linked among themselves,
// by a link or a <<display>> either way, in the file's order. Its roots
// are those no other passage of the block leads to: where it starts. A
// block whose passages lead to each other in a loop has none.
type block struct {
	names, roots []string
	parts        int // of names, how many are parts made at a pause
}

// blocks groups names, passages no path reaches, into blocks, in the
// order of the passage each block's line names.
func blocks(s *Story, names []string) []block {
	at := make(map[string]int, len(names))
	for i, n := range names {
		at[n] = i
	}
	up := make([]int, len(names)) // a passage whose group this one joined, or itself
	for k := range up {
		up[k] = k
	}
	find := func(k int) int { // the passage that stands for k's group
		for up[k] != k {
			up[k], k = up[up[k]], up[k]
		}
		return k
	}
	led := make([]bool, len(names)) // led to from another passage of the block
	for i, n := range names {
		p := s.Passages[n]
		var to []string
		for _, l := range s.links(p.Body) {
			to = append(to, l.Target)
		}
		to = append(to, s.displayed(p.Body, 0)...)
		for _, t := range to {
			if j, ok := at[t]; ok && j != i {
				led[j] = true
				up[find(j)] = find(i)
			}
		}
	}
	part := map[string]bool{}
	for _, next := range s.cont {
		part[next] = true
	}
	var out []block
	index := map[int]int{} // a group → its block in out
	for i, n := range names {
		g := find(i)
		k, ok := index[g]
		if !ok {
			k = len(out)
			index[g] = k
			out = append(out, block{})
		}
		out[k].names = append(out[k].names, n)
		if part[n] {
			out[k].parts++
		}
		if !led[i] {
			out[k].roots = append(out[k].roots, n)
		}
	}
	slices.SortStableFunc(out, func(a, b block) int { return at[a.first()] - at[b.first()] })
	return out
}

// first is the passage b's line names: where it starts, or its first
// passage if it loops.
func (b block) first() string {
	if len(b.roots) > 0 {
		return b.roots[0]
	}
	return b.names[0]
}

// maxRoots is how many more of a block's roots its line names.
const maxRoots = 5

// line is b's line in Check: where it starts, or its first passage if
// it loops, and how many passages it holds.
// A part made by splitting a passage at a pause is not counted: it is
// not a passage of the file.
func (b block) line(s *Story) string {
	out := fmt.Sprintf("%s: no path from %s reaches it", where(s.Passages[b.first()]), clip(s.Start))
	switch others := len(b.names) - 1 - b.parts; others {
	case 0:
		return out
	case 1:
		out += ", nor the 1 other passage linked with it"
	default:
		out += fmt.Sprintf(", nor the %d other passages linked with it", others)
	}
	if len(b.roots) == 0 {
		return out + "; each is led to by another of them, in a loop"
	}
	more := b.roots[1:]
	if len(more) == 0 {
		return out
	}
	var names []string
	for _, n := range more[:min(len(more), maxRoots)] {
		names = append(names, fmt.Sprintf("%q", clip(n)))
	}
	list := strings.Join(names, ", ")
	if len(more) > maxRoots {
		list += fmt.Sprintf(" and %d more", len(more)-maxRoots)
	}
	return out + fmt.Sprintf("; nothing leads to %d more of them either: %s", len(more), list)
}

// where names a passage and its line.
func where(p *Passage) string {
	if p.File != "" {
		return fmt.Sprintf("%s line %d, %q", p.File, p.Line, clip(p.Name))
	}
	return fmt.Sprintf("line %d, %q", p.Line, clip(p.Name))
}

// checkAudioLines reports the <<audio>> macros of p's lines that are
// never played: a second one on a line, with no branch or break of the
// line between, which the last one replaces, and one on a
// <<textinput>>'s line, whose text frames the answer and plays nothing.
func checkAudioLines(p *Passage) []string {
	var out []string
	for i, line := range strings.Split(p.Body, "\n") {
		audio, input := false, false // an <<audio>>, a <<textinput>>, since the last branch or break
		dropped := false             // an <<audio>> on a <<textinput>>'s line was reported
		for _, pc := range splitShared(line) {
			if pc.kind != "macro" {
				continue
			}
			switch m, _ := macroName(pc.text); m {
			case "if", "elseif", "else", "endif", "beat", "typing", "countdown": // another branch, or a new line
				audio, input = false, false
			case "textinput":
				input = true
				if audio && !dropped {
					out = append(out, fmt.Sprintf("%s: line %d has an <<audio>> on a <<textinput>>'s line: it is never played", where(p), p.Line+1+i))
					dropped = true
				}
			case "audio":
				switch {
				case input:
					if !dropped {
						out = append(out, fmt.Sprintf("%s: line %d has an <<audio>> on a <<textinput>>'s line: it is never played", where(p), p.Line+1+i))
						dropped = true
					}
				case audio:
					out = append(out, fmt.Sprintf("%s: line %d has a second <<audio>>: only the last one on a line is played", where(p), p.Line+1+i))
				}
				audio = true
			}
		}
	}
	return out
}
