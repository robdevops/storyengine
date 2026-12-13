// Package story reads interactive stories written in Twee, the text form
// of Twine 1 and Tweego stories, with real-time delays and choices, and
// renders their passages one at a time for a chat to play.
//
// A story is passages, each starting with a ":: Name" line. Passage text
// is shown a line at a time; links move on: [[delay 2h|Target]] after a
// real-time wait, [[Target]] or [[text|Target]] at once, and choices
// (<<choice [[text|Target]]>>, or two or more plain links) for the reader
// to pick. Macros keep memory: <<set $v = 1>>, <<if …>>…<<elseif …>>…
// <<else>>…<<endif>>, <<silently>>…<<endsilently>>. A passage with no
// links ends the story. See docs/FORMAT.md.
package story

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// Story is a parsed story.
type Story struct {
	Title    string              // from the StoryTitle passage, or the caller's name
	Start    string              // the passage played first: Start, else the first
	Init     *Passage            // StoryInit, run once before Start, if there is one
	Busy     *Passage            // StoryBusy: the answer to a message while no choice is open, if there is one
	Passages map[string]*Passage // by name
	Order    []string            // the passages' names in the file's order
	Twice    []string            // names defined more than once: the last definition is kept
}

// Passage is one passage: its name and its raw body.
type Passage struct {
	Name string
	Body string
	Line int // the line its header is on, for messages
}

// special are Twine's passages that are not part of the story's text.
var special = map[string]bool{
	"StoryTitle": true, "StoryAuthor": true, "StorySubtitle": true, "StoryIncludes": true,
	"StoryInit": true, "StoryMenu": true, "StorySettings": true, "StoryData": true,
	"StoryBusy": true,
}

// maxPassages and maxBody bound what a story may hold, so a bad file
// can't take all of memory.
const (
	maxPassages = 20000
	maxBody     = 64 << 10
)

// Parse reads a story from r. name is used as the title when the story has
// no StoryTitle passage.
func Parse(r io.Reader, name string) (*Story, error) {
	s := &Story{Title: name, Passages: map[string]*Passage{}}
	sc := bufio.NewScanner(r)
	sc.Buffer(nil, 1<<20)
	var cur *Passage
	var body strings.Builder
	flush := func() {
		if cur != nil {
			cur.Body = strings.TrimRight(body.String(), "\n")
			body.Reset()
		}
	}
	n := 0
	for sc.Scan() {
		n++
		line := strings.TrimRight(sc.Text(), "\r")
		if n == 1 {
			line = strings.TrimPrefix(line, "\ufeff")
		}
		if strings.HasPrefix(line, "::") {
			flush()
			name := passageName(line[2:])
			if name == "" {
				return nil, fmt.Errorf("line %d: a passage with no name", n)
			}
			if len(s.Passages) >= maxPassages {
				return nil, fmt.Errorf("line %d: more than %d passages", n, maxPassages)
			}
			cur = &Passage{Name: name, Line: n}
			if s.Passages[name] != nil { // as Tweego does: the later one replaces it
				s.Twice = append(s.Twice, name)
			} else {
				s.Order = append(s.Order, name)
			}
			s.Passages[name] = cur
			continue
		}
		if cur == nil {
			continue // anything before the first passage is ignored
		}
		if body.Len()+len(line) > maxBody {
			return nil, fmt.Errorf("line %d: passage %q is over %d KB", n, clip(cur.Name), maxBody>>10)
		}
		body.WriteString(line)
		body.WriteByte('\n')
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	flush()
	if t := s.Passages["StoryTitle"]; t != nil && strings.TrimSpace(t.Body) != "" {
		s.Title = strings.TrimSpace(strings.SplitN(t.Body, "\n", 2)[0])
	}
	s.Init = s.Passages["StoryInit"]
	s.Busy = s.Passages["StoryBusy"]
	if s.Passages["Start"] != nil {
		s.Start = "Start"
	} else {
		for _, name := range s.Order {
			if !special[name] {
				s.Start = name
				break
			}
		}
	}
	if s.Start == "" {
		return nil, fmt.Errorf("no passages")
	}
	return s, nil
}

// passageName is a header's name: the text after "::", without the
// [tags] and {metadata} Twee allows after it.
func passageName(h string) string {
	h = strings.TrimSpace(h)
	if i := strings.IndexAny(h, "[{"); i >= 0 {
		h = h[:i]
	}
	return strings.TrimSpace(h)
}

// Endings is the passages that end the story: those with no link, as
// written, whatever a branch would take. Special passages are left out.
func (s *Story) Endings() []string {
	var out []string
	for _, name := range s.Order {
		if special[name] {
			continue
		}
		if len(scanLinks(s.Passages[name].Body)) == 0 {
			out = append(out, name)
		}
	}
	return out
}

// clip is s cut for a message.
func clip(s string) string {
	if r := []rune(s); len(r) > 60 {
		return string(r[:60]) + "…"
	}
	return s
}
