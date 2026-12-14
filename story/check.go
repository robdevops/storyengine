package story

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

// Check is what's wrong with s, each problem one line, in the file's
// order; none means the story plays. It reports links to passages that
// don't exist, passages no path reaches, unbalanced <<if>> and
// <<silently>>, a second <<else>>, macros and links split across lines,
// links after an end marker, bad delays and expressions, passages that
// loop to themselves, variables read but never set, and, first, what a
// converted story skipped.
func Check(s *Story) []string {
	out := slices.Clone(s.Skipped)
	for _, name := range s.Twice {
		used := "the last one is used"
		if name == "StoryTitle" {
			used = "the first one is the title"
		}
		out = append(out, fmt.Sprintf("%s: defined more than once; %s", where(s.Passages[name]), used))
	}
	set, read := map[string]bool{}, map[string]string{} // read: variable → first passage that reads it
	note := func(vars []string, where string) {
		for _, name := range vars {
			if _, ok := read[name]; !ok {
				read[name] = where
			}
		}
	}
	for _, name := range s.Order {
		p := s.Passages[name]
		var ifs []bool // each open <<if>>: whether its <<else>> was met
		silent := 0
		for i, line := range strings.Split(p.Body, "\n") {
			for _, pc := range split(line) { // as played: a "<<choice" just before its link is dropped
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
		for _, pc := range split(p.Body) {
			switch pc.kind {
			case "text":
				if pc.stray {
					out = append(out, fmt.Sprintf("%s: a stray \">>\" after a link, left out", where(p)))
				}
			case "link":
				out = append(out, checkLink(s, p, parseLink(pc.text))...)
			case "macro":
				mname, rest := macroName(pc.text)
				if e, ok := printed(pc.text); ok {
					c, err := ParseCond(e)
					if err != nil {
						out = append(out, fmt.Sprintf("%s: <<%s>>: %v", where(p), clip(strings.TrimSpace(pc.text)), err))
						continue
					}
					note(c.vars, p.Name)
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
					}
				case "choice":
					for _, l := range scanLinks("<<" + pc.text + ">>") {
						out = append(out, checkLink(s, p, l)...)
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
		if len(s.links(p.Body)) < len(scanLinks(p.Body)) {
			out = append(out, fmt.Sprintf("%s: a link after the end marker, which is never taken", where(p)))
		}
		if loopsToItself(s, p) {
			out = append(out, fmt.Sprintf("%s: its one link leads straight back to it, so it would loop forever", where(p)))
		}
	}
	for _, name := range unreachable(s) {
		out = append(out, fmt.Sprintf("%s: no path from %s reaches it", where(s.Passages[name]), clip(s.Start)))
	}
	var unset []string
	for name := range read {
		if !set[name] {
			unset = append(unset, name)
		}
	}
	sort.Strings(unset)
	for _, name := range unset {
		out = append(out, fmt.Sprintf("$%s is read (first in %q) but never set: it is always 0", name, clip(read[name])))
	}
	if len(s.Endings()) == 0 {
		out = append(out, "no passage ends the story: every passage has a link")
	}
	return out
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

// unreachable is the passages no link leads to from Start,
// whatever branches are taken, in the file's order; special passages are
// left out. A passage that only an ending StoryEndings lists leads to,
// such as a last passage the endings shared, is skipped on purpose, so
// it isn't one.
func unreachable(s *Story) []string {
	seen := s.Reachable()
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

// where names a passage and its line.
func where(p *Passage) string {
	if p.File != "" {
		return fmt.Sprintf("%s line %d, %q", p.File, p.Line, clip(p.Name))
	}
	return fmt.Sprintf("line %d, %q", p.Line, clip(p.Name))
}
