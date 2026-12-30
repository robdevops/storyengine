package story

import (
	"fmt"
	"regexp"
	"strings"
)

// onward is the passage p always leads on to by itself, with or without a
// wait: "" where the reader picks or answers something, an ending stops
// the story, an <<if>> decides, or chance does.
func (s *Story) onward(p *Passage) string {
	if _, end := s.Ending(p.Name); end || special[p.Name] {
		return ""
	}
	pcs := s.played(p.Body)
	var text strings.Builder
	for _, pc := range pcs {
		switch pc.kind {
		case "text":
			text.WriteString(pc.text)
		case "macro":
			switch name, _ := macroName(pc.text); name {
			case "if", "choice", "textinput":
				return ""
			}
		}
	}
	if s.chat {
		for _, line := range strings.Split(text.String(), "\n") {
			switch readChat(chatTrim(line), func(string) bool { return false }).kind {
			case "you", "ask", "ending":
				return ""
			}
		}
	}
	links := s.linksIn(pcs, true)
	to := Link{}
	for _, l := range links {
		if _, ok, _ := delayLink(l.Text); ok && !l.Choice {
			to = l
			break
		}
	}
	if to.Target == "" {
		if len(links) != 1 || links[0].Choice || s.chat && links[0].Text != "" && links[0].Text != links[0].Target {
			return ""
		}
		to = links[0]
	}
	if len(to.Targets()) != 1 || s.Passages[to.Target] == nil {
		return ""
	}
	return to.Target
}

// rounds are s's infinite loops: passages that lead on to each other by
// themselves, round and round, with nothing in any of them to lead out.
// (roundsOf in web/player.html, which the editor asks too.)
func (s *Story) rounds() (out [][]string) {
	next, done := map[string]string{}, map[string]bool{}
	for _, name := range s.Order {
		next[name] = s.onward(s.Passages[name])
	}
	for _, name := range s.Order {
		at := map[string]int{}
		var way []string
		for name != "" && !done[name] {
			done[name], at[name] = true, len(way)
			way = append(way, name)
			name = next[name]
		}
		if n, ok := at[name]; ok {
			out = append(out, way[n:])
		}
	}
	return out
}

// loops says each of rounds, at its first passage.
func (s *Story) loops() (out []string) {
	for _, r := range s.rounds() {
		var way []string
		for _, name := range r {
			if name = clip(s.Origin(name)); len(way) == 0 || way[len(way)-1] != name {
				way = append(way, name)
			}
		}
		if len(way) == 1 || way[len(way)-1] != way[0] {
			way = append(way, way[0])
		}
		out = append(out, fmt.Sprintf("%s: an infinite loop, with no choice, question, ending or [if] to lead out of it: %s",
			where(s.Passages[r[0]]), strings.Join(way, " → ")))
	}
	return out
}

// shifting is what makes a passage play differently though no variable has
// changed: chance, and how the reader got there.
var shifting = regexp.MustCompile(`(?i)\b(?:visited|either|random|previous)\s*\(`)

// circles is what tells tweePlay that a play goes round in circles.
type circles struct {
	round  map[string]bool // the passages of the story's infinite loops
	steady bool            // whether a passage entered with the same variables always plays the same
}

func (s *Story) circles() *circles {
	c := &circles{round: map[string]bool{}, steady: true}
	for _, r := range s.rounds() {
		for _, name := range r {
			c.round[name] = true
		}
	}
	for _, p := range s.Passages {
		c.steady = c.steady && !shifting.MatchString(p.Body)
	}
	return c
}
