package story

import (
	"fmt"
	"slices"
	"sort"
)

// Check is what's wrong with s, each problem one line, in the file's
// order; none means the story plays. It reports links to passages that
// don't exist, passages no path reaches, unbalanced <<if>> and
// <<silently>>, bad delays and expressions, and variables read but never
// set.
func Check(s *Story) []string {
	var out []string
	for _, name := range s.Twice {
		out = append(out, fmt.Sprintf("%s: defined more than once; the last one is used", where(s.Passages[name])))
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
		depth, silent := 0, 0
		for _, pc := range split(p.Body) {
			switch pc.kind {
			case "link":
				out = append(out, checkLink(s, p, parseLink(pc.text))...)
			case "macro":
				mname, rest := macroName(pc.text)
				switch mname {
				case "if", "elseif":
					if mname == "if" {
						depth++
					} else if depth == 0 {
						out = append(out, fmt.Sprintf("%s: <<elseif>> with no <<if>>", where(p)))
					}
					c, err := ParseCond(rest)
					if err != nil {
						out = append(out, fmt.Sprintf("%s: <<%s %s>>: %v", where(p), mname, clip(rest), err))
						continue
					}
					note(c.vars, p.Name)
				case "else":
					if depth == 0 {
						out = append(out, fmt.Sprintf("%s: <<else>> with no <<if>>", where(p)))
					}
				case "endif":
					if depth == 0 {
						out = append(out, fmt.Sprintf("%s: <<endif>> with no <<if>>", where(p)))
					} else {
						depth--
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
						set[a.Name] = true
						note(a.vars, p.Name)
					}
				case "choice":
					for _, l := range scanLinks("<<" + pc.text + ">>") {
						out = append(out, checkLink(s, p, l)...)
					}
				}
			}
		}
		if depth > 0 {
			out = append(out, fmt.Sprintf("%s: an <<if>> with no <<endif>>", where(p)))
		}
		if silent > 0 {
			out = append(out, fmt.Sprintf("%s: a <<silently>> with no <<endsilently>>", where(p)))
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

// checkLink is what's wrong with link l in passage p.
func checkLink(s *Story, p *Passage, l Link) []string {
	var out []string
	if l.Target == "" {
		return []string{fmt.Sprintf("%s: a link with no passage", where(p))}
	}
	if s.Passages[l.Target] == nil {
		out = append(out, fmt.Sprintf("%s: a link to %q, which isn't a passage", where(p), clip(l.Target)))
	}
	if _, _, err := delayLink(l.Text); err != nil {
		out = append(out, fmt.Sprintf("%s: %v", where(p), err))
	}
	return out
}

// unreachable is the passages no link leads to from Start or StoryInit,
// whatever branches are taken, in the file's order; special passages are
// left out.
func unreachable(s *Story) []string {
	seen := map[string]bool{s.Start: true}
	todo := []string{s.Start}
	if s.Init != nil {
		todo = append(todo, s.Init.Name)
		seen[s.Init.Name] = true
	}
	for len(todo) > 0 {
		name := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		p := s.Passages[name]
		if p == nil {
			continue
		}
		for _, l := range scanLinks(p.Body) {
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
func where(p *Passage) string { return fmt.Sprintf("line %d, %q", p.Line, clip(p.Name)) }
