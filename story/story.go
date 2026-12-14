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
	"slices"
	"strings"
)

// Story is a parsed story.
type Story struct {
	Title string   // from the StoryTitle passage, or the caller's name
	Start string   // the passage played first: Start, else the first
	Init  *Passage // StoryInit, run once before Start, if there is one
	Busy  *Passage // StoryBusy: posted at each delay of 30s or more, if there is one
	Wait  *Passage // StoryWaiting: posted to remind a chat of a question unanswered, if there is one
	// Checkpoints are where a story can be rewound to, from StoryCheckpoints,
	// in its order; Start is always the first, labelled "Start of Story"
	// unless StoryCheckpoints gives it a label.
	Checkpoints []Link
	// Ends are the passages StoryEndings lists: the story ends at each,
	// whatever links it has, and its link's text, if any, names it.
	Ends []Link
	// Speakers are the tags StorySpeakers names, by lowercase tag, and
	// the name each line in one is shown after: <alice>…</alice> is
	// "**Alice:** …".
	Speakers map[string]string
	// EndMarks are StoryEndMarker's lines: a line that is one, case
	// aside, is never shown, and the story ends at its passage, unless a
	// link before it is taken.
	EndMarks []string
	// Joined is StorySettings' "choices: joined": only links joined by
	// "|" on one line, or <<choice>> links, are a choice; any other link
	// goes straight on, the first one taken winning.
	Joined   bool
	Passages map[string]*Passage // by name
	Order    []string            // the passages' names in the file's order
	Twice    []string            // names defined more than once: the last definition is kept
	// Skipped and Notes are what a story converted from another format
	// left out, as counts, without its text: Skipped what it couldn't
	// play, which Check reports, Notes what the engine ignores by design.
	Skipped []string
	Notes   []string
}

// Passage is one passage: its name and its raw body.
type Passage struct {
	Name string
	Body string
	Line int    // the line its header is on, for messages
	File string // AddFile if it came from an add-on, else ""
}

// special are Twine's passages that are not part of the story's text.
var special = map[string]bool{
	"StoryTitle": true, "StoryAuthor": true, "StorySubtitle": true, "StoryIncludes": true,
	"StoryInit": true, "StoryMenu": true, "StorySettings": true, "StoryData": true,
	"StoryBusy": true, "StoryWaiting": true, "StoryCheckpoints": true, "StoryEndings": true,
	"StorySpeakers": true, "StoryEndMarker": true,
}

// maxPassages and maxBody bound what a story may hold, so a bad file
// can't take all of memory.
const (
	maxPassages = 20000
	maxBody     = 64 << 10
)

// Parse reads a story from r. name is used as the title when the story has
// no StoryTitle passage. adds are add-on files: their passages are added
// to the story, replacing any of the same name.
func Parse(r io.Reader, name string, adds ...io.Reader) (*Story, error) {
	s := &Story{Title: name, Passages: map[string]*Passage{}}
	var title *Passage // the first StoryTitle, or an add-on's
	if err := s.read(r, "", &title); err != nil {
		return nil, err
	}
	for _, a := range adds {
		if err := s.read(a, AddFile, &title); err != nil {
			return nil, fmt.Errorf("add-on: %v", err)
		}
	}
	if title != nil {
		for line := range strings.SplitSeq(title.Body, "\n") { // its first line with words
			if t := strings.TrimSpace(line); t != "" {
				s.Title = t
				break
			}
		}
	}
	s.Init = s.Passages["StoryInit"]
	s.Busy = s.Passages["StoryBusy"]
	s.Wait = s.Passages["StoryWaiting"]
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
	s.Checkpoints = []Link{{Text: "Start of Story", Target: s.Start}}
	if cp := s.Passages["StoryCheckpoints"]; cp != nil {
		named := false // whether Start has been given a label
		for _, l := range scanLinks(cp.Body) {
			if l.Target == s.Start {
				if text := strings.TrimSpace(l.Text); !named && text != "" && text != l.Target {
					s.Checkpoints[0].Text, named = text, true
				}
				continue
			}
			if s.Passages[l.Target] != nil && !slices.ContainsFunc(s.Checkpoints, func(c Link) bool { return c.Target == l.Target }) {
				s.Checkpoints = append(s.Checkpoints, Link{Text: strings.TrimSpace(l.Text), Target: l.Target})
			}
		}
	}
	if es := s.Passages["StoryEndings"]; es != nil {
		for _, l := range scanLinks(es.Body) {
			if s.Passages[l.Target] != nil && !slices.ContainsFunc(s.Ends, func(e Link) bool { return e.Target == l.Target }) {
				name := strings.TrimSpace(l.Text)
				if name == l.Target {
					name = "" // [[passage]]: no name
				}
				s.Ends = append(s.Ends, Link{Text: name, Target: l.Target})
			}
		}
	}
	if sp := s.Passages["StorySpeakers"]; sp != nil {
		for line := range strings.SplitSeq(sp.Body, "\n") {
			if tag, name, ok := strings.Cut(line, ":"); ok && strings.TrimSpace(tag) != "" && strings.TrimSpace(name) != "" {
				if s.Speakers == nil {
					s.Speakers = map[string]string{}
				}
				s.Speakers[strings.ToLower(strings.TrimSpace(tag))] = strings.TrimSpace(name)
			}
		}
	}
	if em := s.Passages["StoryEndMarker"]; em != nil {
		for line := range strings.SplitSeq(em.Body, "\n") {
			if t := strings.TrimSpace(line); t != "" && !slices.Contains(s.EndMarks, t) {
				s.EndMarks = append(s.EndMarks, t)
			}
		}
	}
	if ss := s.Passages["StorySettings"]; ss != nil {
		for line := range strings.SplitSeq(ss.Body, "\n") {
			if k, v, ok := strings.Cut(line, ":"); ok && strings.EqualFold(strings.TrimSpace(k), "choices") {
				s.Joined = strings.EqualFold(strings.TrimSpace(v), "joined")
			}
		}
	}
	return s, nil
}

// endMark reports whether line, as rendered, is one of s's EndMarks: the
// whole line, case, bold and italics aside.
func (s *Story) endMark(line string) bool {
	t := strings.TrimSpace(strings.Trim(strings.TrimSpace(line), "*_"))
	for _, m := range s.EndMarks {
		if strings.EqualFold(t, m) {
			return true
		}
	}
	return false
}

// AddFile is how an add-on file's passages are marked, for messages.
const AddFile = "add-on"

// read adds the passages in r to s. In one file, a later passage of the
// same name replaces the earlier, as in Tweego, and is noted in Twice;
// an add-on's replaces the story's own silently. title is the passage
// giving the title: the story's first StoryTitle, or an add-on's.
func (s *Story) read(r io.Reader, file string, title **Passage) error {
	sc := bufio.NewScanner(r)
	sc.Buffer(nil, 1<<20)
	var cur *Passage
	var body strings.Builder
	mine := map[string]bool{}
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
				return fmt.Errorf("line %d: a passage with no name", n)
			}
			if len(s.Passages) >= maxPassages {
				return fmt.Errorf("line %d: more than %d passages", n, maxPassages)
			}
			cur = &Passage{Name: name, Line: n, File: file}
			if name == "StoryTitle" && (*title == nil || file != "" && (*title).File == "") {
				*title = cur
			}
			switch {
			case mine[name]: // as Tweego does: the later one replaces it
				s.Twice = append(s.Twice, name)
			case s.Passages[name] == nil:
				s.Order = append(s.Order, name)
			}
			mine[name] = true
			s.Passages[name] = cur
			continue
		}
		if cur == nil {
			continue // anything before the first passage is ignored
		}
		if strings.HasPrefix(strings.TrimLeft(line, " \t"), "//") {
			line = "" // a comment line, as apps reading Twee have it: shown as nothing
		}
		if body.Len()+len(line) > maxBody {
			return fmt.Errorf("line %d: passage %q is over %d KB", n, clip(cur.Name), maxBody>>10)
		}
		body.WriteString(line)
		body.WriteByte('\n')
	}
	if err := sc.Err(); err != nil {
		return err
	}
	flush()
	return nil
}

// Ending is passage's entry in StoryEndings, if it is listed there.
func (s *Story) Ending(passage string) (Link, bool) {
	i := slices.IndexFunc(s.Ends, func(e Link) bool { return e.Target == passage })
	if i < 0 {
		return Link{}, false
	}
	return s.Ends[i], true
}

// Checkpoint is the checkpoint named passage is, if it is one.
func (s *Story) Checkpoint(passage string) (Link, bool) {
	i := slices.IndexFunc(s.Checkpoints, func(c Link) bool { return c.Target == passage })
	if i < 0 {
		return Link{}, false
	}
	return s.Checkpoints[i], true
}

// Reachable is the passages a link leads to from Start, whatever
// branches are taken, with Start and StoryInit. Links out of StoryInit,
// which is only run, and out of an ending StoryEndings lists are not
// followed.
func (s *Story) Reachable() map[string]bool {
	seen := map[string]bool{s.Start: true}
	todo := []string{s.Start}
	if s.Init != nil {
		seen[s.Init.Name] = true
	}
	for len(todo) > 0 {
		name := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		p := s.Passages[name]
		if _, end := s.Ending(name); p == nil || end {
			continue
		}
		for _, l := range s.links(p.Body) {
			if !seen[l.Target] {
				seen[l.Target] = true
				todo = append(todo, l.Target)
			}
		}
	}
	return seen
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

// Endings is the passages that end the story that a player can reach:
// those StoryEndings lists, and those with no link, as written,
// whatever a branch would take, or none before an end marker
// (StoryEndMarker). Special passages are left out. A passage whose links
// are all in branches can end the story too, when none is taken, but
// only playing it shows whether it does; the play counts it once found.
func (s *Story) Endings() []string {
	var out []string
	reach := s.Reachable()
	for _, name := range s.Order {
		if special[name] || !reach[name] {
			continue
		}
		if _, end := s.Ending(name); end || s.ends(s.Passages[name].Body) {
			out = append(out, name)
		}
	}
	return out
}

// ends reports whether body, as written, has no link before an end
// marker, or none at all.
func (s *Story) ends(body string) bool {
	return len(s.links(body)) == 0
}

// MayEnd reports whether the story can end at the passage name: one
// Endings counts, or one whose links before an end marker are all in an
// <<if>>'s branches, which only playing shows. A play counts an ending
// it reached only while MayEnd holds, so one a newer story gave a link
// no longer counts.
func (s *Story) MayEnd(name string) bool {
	p := s.Passages[name]
	if p == nil || special[name] {
		return false
	}
	if _, end := s.Ending(name); end {
		return true
	}
	depth := 0
	for _, pc := range s.upToMark(p.Body) {
		switch pc.kind {
		case "link":
			if depth == 0 {
				return false
			}
		case "macro":
			switch name, rest := macroName(pc.text); name {
			case "if":
				depth++
			case "endif":
				depth = max(depth-1, 0)
			case "choice":
				if depth == 0 && len(scanLinks("<<"+rest+">>")) > 0 {
					return false
				}
			}
		}
	}
	return true
}

// links is every link in body that play may take, whatever branch it is
// in: those before an end marker (StoryEndMarker), if it has one.
func (s *Story) links(body string) []Link {
	var b strings.Builder
	for _, pc := range s.upToMark(body) {
		switch pc.kind {
		case "link":
			b.WriteString("[[" + pc.text + "]]")
		case "macro":
			if name, _ := macroName(pc.text); name == "choice" {
				b.WriteString("<<" + pc.text + ">>")
			}
		}
	}
	return scanLinks(b.String())
}

// upToMark is body's pieces up to its first end marker, a line that is
// one as written, tags aside; all of them if it has none.
func (s *Story) upToMark(body string) []piece {
	pcs := split(body)
	if len(s.EndMarks) == 0 {
		return pcs
	}
	for i, pc := range pcs {
		if pc.kind == "text" && slices.ContainsFunc(strings.Split(htmlTag.ReplaceAllString(pc.text, ""), "\n"), s.endMark) {
			return pcs[:i]
		}
	}
	return pcs
}

// Bracketed reports whether t is wholly in square brackets: the one it
// opens with closes at its end, with something between. A link, "[[…]]",
// is not, nor is "[Alice] and [Bob]".
func Bracketed(t string) bool {
	if len(t) <= 2 || t[0] != '[' || strings.HasPrefix(t, "[[") {
		return false
	}
	depth := 0
	for i := range len(t) {
		switch t[i] {
		case '[':
			depth++
		case ']':
			if depth--; depth == 0 {
				return i == len(t)-1
			}
		}
	}
	return false
}

// clip is s cut for a message.
func clip(s string) string {
	if r := []rune(s); len(r) > 60 {
		return string(r[:60]) + "…"
	}
	return s
}
