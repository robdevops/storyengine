package story

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"regexp"
	"slices"
	"strings"
	"sync"
)

// tweeChat is a Twee story in the chat format, a ChatSource. Its passages
// are rendered as any Twee story's; a line of one is then read as a
// bracket line or a message.
type tweeChat struct {
	s      *Story            // its passages, with no Engine
	marks  map[string]string // the checkpoints StoryCheckpoints lists, by passage
	digest func() string
	lines  func() []ChatLine
	// counts are the variables that start as numbers, those StoryInit sets
	// to one: an [ask]'s answer that is a number is kept as one in them.
	counts func() map[string]bool
	loops  func() *circles
}

// asChat is s, a Twee story in the chat format, as a
// story its Engine plays.
func (s *Story) asChat() *Story {
	s.Speakers, s.Plain, s.Player, s.DefaultSpeaker = nil, "", "", "" // a line's speaker is written before it
	for _, name := range s.sheets {
		delete(s.Passages, name)
		s.Order = slices.DeleteFunc(s.Order, func(n string) bool { return n == name })
	}
	c := &tweeChat{s: s, marks: map[string]string{}}
	for _, m := range s.Checkpoints {
		if m.Target != s.Start {
			c.marks[m.Target] = m.Text
		}
	}
	c.digest = sync.OnceValue(func() string {
		parts := []string{s.Start, fmt.Sprint(s.Joined, s.NeverAsk, s.EndMarks)}
		for _, name := range slices.Sorted(maps.Keys(s.Passages)) {
			if !special[name] || name == "StoryInit" || name == "StoryEndings" || name == "StoryCheckpoints" {
				parts = append(parts, name, s.Passages[name].Body)
			}
		}
		return chatDigest(parts...)
	})
	c.lines = sync.OnceValue(c.written)
	c.loops = sync.OnceValue(s.circles)
	c.counts = sync.OnceValue(func() map[string]bool {
		out := map[string]bool{}
		if v, err := c.start(0); err == nil {
			for name, x := range v {
				_, out[name] = x.(float64)
			}
		}
		return out
	})
	x := *s
	x.Start, x.Passages, x.Order, x.Twice, x.twiceAt, x.cont = EngineStart, map[string]*Passage{}, nil, nil, nil, nil
	x.Init, x.Busy, x.BusyLong, x.Wait, x.Status = nil, nil, nil, nil, nil
	x.Ends, x.Checkpoints = nil, []Link{{Text: s.Checkpoints[0].Text, Target: EngineStart}}
	x.chatEngine(c)
	return &x
}

// twineStart is the passage a story starts at by the "start" of its
// StoryData, which Twine writes in its Twee export: the passages are in
// order of name there. "" for none.
func (s *Story) twineStart() string {
	data := s.Passages["StoryData"]
	if data == nil {
		return ""
	}
	var d struct{ Start string }
	if json.Unmarshal([]byte(data.Body), &d) != nil || s.Passages[d.Start] == nil || special[d.Start] {
		return ""
	}
	return d.Start
}

// tweeChat is what s plays, if it is a Twee story in the chat format.
func (s *Story) tweeChat() *tweeChat {
	if e, ok := s.Engine.(*ChatEngine); ok {
		t, _ := e.src.(*tweeChat)
		return t
	}
	return nil
}

func (c *tweeChat) Digest() string    { return c.digest() }
func (c *tweeChat) Lines() []ChatLine { return c.lines() }

func (c *tweeChat) Check(each bool) []string {
	return append(c.s.check(each), c.unreached()...)
}

// chatBranch is a macro that starts or ends a part of an <<if>>.
var chatBranch = regexp.MustCompile(`<<\s*(if|else ?if|else|endif|/if)\b.*?>>`)

// unreached are the lines nobody gets to: what follows an [ending] in the
// same part of an <<if>>, or an <<if>> all of whose parts end, the first
// line of each such stretch; and the choices just before an [ending],
// which are never offered.
func (c *tweeChat) unreached() (out []string) {
	type level struct {
		ended, all, other bool // whether it had ended before; every part so far ends; it has an <<else>>
		picks             []string
	}
	for _, name := range c.s.Order {
		if special[name] {
			continue
		}
		p := c.s.Passages[name]
		var up []level
		var picks []string
		ended, told := false, false
		for i, line := range strings.Split(p.Body, "\n") {
			t := chatTrim(line)
			at := fmt.Sprintf("line %d, %q: ", p.Line+1+i, clip(name))
			branches := chatBranch.FindAllStringSubmatch(t, -1)
			for _, m := range branches {
				n := len(up) - 1
				switch word := m[1]; {
				case word == "if":
					up, picks = append(up, level{ended: ended, all: true, picks: picks}), nil
				case n < 0:
				case word == "endif" || word == "/if":
					ended, picks = up[n].ended || up[n].all && ended && up[n].other, up[n].picks
					up = up[:n]
				default:
					up[n].all = up[n].all && ended
					up[n].other = up[n].other || word == "else"
					ended, picks = up[n].ended, nil
				}
				told = told && ended
			}
			switch {
			case t == "" || len(branches) > 0:
			case ended:
				if !told {
					told = true
					out = append(out, at+fmt.Sprintf("%q is after an [ending], where the story stops, so nobody gets to it", clip(t)))
				}
			case Bracketed(t) && readChat(t, func(string) bool { return false }).kind == "ending":
				ended = true
				out = append(out, picks...)
			case strings.Contains(t, "[["):
				picks = append(picks, at+fmt.Sprintf("%q is just before an [ending], where the story stops, so it is never offered", clip(t)))
			}
		}
	}
	return out
}

// HasVar is ChatSource's: a Twee variable needs no declaring.
func (c *tweeChat) HasVar(string) bool { return true }

// written is the story's lines, as ChatSource's Lines.
func (c *tweeChat) written() []ChatLine {
	var out []ChatLine
	for _, name := range c.s.Order {
		if special[name] {
			continue
		}
		p := c.s.Passages[name]
		var b strings.Builder
		for _, pc := range splitShared(p.Body) {
			switch pc.kind {
			case "text":
				b.WriteString(pc.text)
			case "macro":
				if _, ok := printed(pc.text); ok {
					b.WriteString(Unknown)
				} else if m, rest := macroName(pc.text); m == "textinput" {
					if in, ok := parseInput(rest); ok { // its line is its question, not a message
						b.WriteString("[ask " + in.Var + " " + in.Text + "]")
					}
				}
			}
		}
		for i, line := range strings.Split(b.String(), "\n") {
			line = strings.TrimSpace(chatAskVar.ReplaceAllString(line, "${1}"))
			if t := varInText.ReplaceAllString(line, Unknown); t != "" {
				out = append(out, ChatLine{Where: fmt.Sprintf("line %d, %q", p.Line+1+i, clip(name)), Text: t})
			}
		}
		if t, ok := c.marks[name]; ok {
			out = append(out, ChatLine{Where: where(p), Text: "[checkpoint " + t + "]"})
		}
		if e, ok := c.s.Ending(name); ok && e.Text != "" {
			out = append(out, ChatLine{Where: where(p), Text: "[ending " + e.Text + "]"})
		}
	}
	return out
}

// Offers is ChatSource's.
func (c *tweeChat) Offers() []ChatLine {
	var out []ChatLine
	for _, name := range c.s.Order {
		if special[name] {
			continue
		}
		p := c.s.Passages[name]
		for _, pc := range splitShared(p.Body) {
			if pc.kind == "link" {
				out = append(out, ChatLine{Where: where(p), Text: varInText.ReplaceAllString(parseLink(pc.text).Text, Unknown)})
			}
		}
	}
	return out
}

// Sites is ChatSource's: each passage that can offer a choice.
func (c *tweeChat) Sites() []string {
	var out []string
	for name := range c.s.Reachable() {
		if len(c.s.choiceSites(siteOrigins{}, map[string]bool{name: true})) > 0 {
			out = append(out, "T:"+name)
		}
	}
	slices.Sort(out)
	return out
}

// tweePlay is a play of a tweeChat: the passage it is in, with what it
// was entered with, so that rendering it again gives the same lines.
type tweePlay struct {
	c *tweeChat

	Passage string   `json:"p"`
	Vars    Vars     `json:"v,omitempty"`
	Visits  Visits   `json:"n,omitempty"`
	Prev    string   `json:"b,omitempty"`
	Seed    uint64   `json:"s"`
	Entered uint64   `json:"e"`           // passages entered: with Seed, what random picks follow
	Answers []string `json:"a,omitempty"` // to the passage's [ask]s so far
	Line    int      `json:"l,omitempty"` // lines given out
	Seen    []string `json:"r,omitempty"` // the passages entered since the reader last did something or a wait, as round has them

	at *tweeShown // the passage rendered, once it is
}

// tweeShown is a passage rendered: its lines, what follows, and the
// variables after it, or up to the [ask] it stops at.
type tweeShown struct {
	lines []string
	r     Result
	vars  Vars
	asked bool
}

// chatShow is a render of a passage of a story in the chat format: the
// answers to its [ask]s, whether it stopped at one with none, and
// tweeChat's counts.
type chatShow struct {
	answers []string
	asked   bool
	counts  map[string]bool
}

// ask sets name to the next answer, a number if it is one and name
// starts as one, or stops the render.
func (c *chatShow) ask(name string, v Vars) {
	if c.asked = len(c.answers) == 0; !c.asked {
		v[name] = c.answers[0]
		if n, ok := number(c.answers[0]); ok && c.counts[name] {
			v[name] = n
		}
		c.answers = c.answers[1:]
	}
}

// start is the variables a play with seed starts with, StoryInit's.
func (c *tweeChat) start(seed uint64) (Vars, error) {
	v := Vars{}
	if c.s.Init == nil {
		return v, nil
	}
	_, err := c.s.renderAfter(c.s.Init, v, Visits{}, nil, "", &simulation{rng: rand.New(rand.NewPCG(seed, 0))})
	return v, err
}

// Open is ChatSource's.
func (c *tweeChat) Open(seed uint64) (ChatScript, error) {
	v, err := c.start(seed)
	if err != nil {
		return nil, err
	}
	p := &tweePlay{c: c, Vars: v, Visits: Visits{}, Seed: seed}
	p.enter(c.s.Start)
	return p, nil
}

// Restore is ChatSource's.
func (c *tweeChat) Restore(b []byte) (ChatScript, error) {
	p := &tweePlay{c: c}
	if err := json.Unmarshal(b, p); err != nil {
		return nil, malformed("a saved play that can't be read", "a saved play of a chat story: %v", err)
	}
	if p.Vars == nil {
		p.Vars = Vars{}
	}
	return p, nil
}

func (p *tweePlay) Save() ([]byte, error) { return json.Marshal(p) }

// Clone is ChatScript's: maps and rendered passages are replaced, never
// changed, so they can be shared.
func (p *tweePlay) Clone() ChatScript {
	x := *p
	return &x
}

// enter goes to passage name.
func (p *tweePlay) enter(name string) {
	p.Visits = maps.Clone(p.Visits)
	if p.Visits == nil {
		p.Visits = Visits{}
	}
	p.Visits[name]++
	p.Entered++
	p.Passage, p.Answers, p.Line, p.at = name, nil, 0, nil
}

// Fresh is told that the reader has done something, or a wait has passed:
// a passage played again after that isn't one of a circle.
func (p *tweePlay) Fresh() { p.Seen = nil }

// round reports whether passage name, just entered, was played before with
// nothing changed since, so that it would lead round to itself for ever.
func (p *tweePlay) round(name string) bool {
	c, key := p.c.loops(), "\x00"+name
	if !c.round[name] {
		b, err := json.Marshal(p.Vars)
		if !c.steady || err != nil {
			return false
		}
		key = chatDigest(name, string(b))
	}
	if slices.Contains(p.Seen, key) {
		return true
	}
	p.Seen = append(slices.Clone(p.Seen), key)
	return false
}

// leave goes on from the passage rendered to name.
func (p *tweePlay) leave(name string) {
	if p.Vars = p.at.vars; !p.c.s.Continues(p.Passage, name) {
		p.Prev = p.c.s.Origin(p.Passage)
	}
	p.enter(name)
}

// show renders the passage the play is in.
func (p *tweePlay) show() (*tweeShown, error) {
	if p.at != nil {
		return p.at, nil
	}
	s := p.c.s
	ps := s.Passages[p.Passage]
	if ps == nil {
		return nil, malformed("a link to no passage", "a link to %q, which isn't a passage", clip(p.Passage))
	}
	at := &tweeShown{vars: maps.Clone(p.Vars)}
	sim := &simulation{rng: rand.New(rand.NewPCG(p.Seed, p.Entered)), chat: &chatShow{answers: p.Answers, counts: p.c.counts()}}
	if t, ok := p.c.marks[p.Passage]; ok {
		at.lines = append(at.lines, "[checkpoint "+t+"]")
	}
	r, err := s.render(ps, at.vars, maps.Clone(p.Visits), Vars{}, p.Prev, sim)
	if err != nil {
		return nil, err
	}
	at.r, at.asked = r, sim.chat.asked
	for _, l := range r.Lines {
		if chatTrim(l) != "" {
			at.lines = append(at.lines, l)
		}
	}
	if end, listed := s.Ending(p.Passage); !at.asked && listed {
		at.r = Result{End: true}
		if end.Text != "" {
			at.lines = append(at.lines, "[ending "+end.Text+"]")
		}
	}
	if !at.asked {
		switch {
		case at.r.Input != nil:
			at.lines = append(at.lines, strings.TrimSpace("[ask "+r.Input.Var+" "+r.Input.Hint())+"]")
		case at.r.OwnBusy: // [[delay 25m^Alice is busy|Next]]
			n := len(at.lines) - 1
			at.lines[n] = strings.TrimSuffix(at.lines[n], "]") + " " + chatLengthOf(r.Delay) + "]"
		case at.r.Delay > 0:
			at.lines = append(at.lines, "[wait "+chatLengthOf(r.Delay)+"]")
		}
	}
	p.at = at
	return at, nil
}

// Hint is what in's question asks for: the text before it, or its
// link's.
func (in Input) Hint() string {
	if in.Ask != "" {
		return in.Ask
	}
	return in.Text
}

// errRound is Next's when the story goes round in circles.
var errRound = errors.New("the story goes round in circles")

// chatHops is the most passages with no lines a play goes through.
const chatHops = 1000

// Next is ChatScript's.
func (p *tweePlay) Next() (string, bool, error) {
	if p.Line == 0 && len(p.Seen) == 0 && len(p.Answers) == 0 {
		p.round(p.Passage)
	}
	for range chatHops {
		at, err := p.show()
		if err != nil {
			return "", false, err
		}
		if p.Line < len(at.lines) {
			p.Line++
			return at.lines[p.Line-1], true, nil
		}
		if at.asked || at.r.Next == "" {
			return "", false, nil
		}
		if p.leave(at.r.Next); p.round(p.Passage) {
			return "", false, errRound
		}
	}
	return "", false, malformed("a loop", "passage %q: links that lead on with no line to show", clip(p.Passage))
}

// Choices is ChatScript's.
func (p *tweePlay) Choices() []Link {
	if at, err := p.show(); err == nil && !at.asked {
		return at.r.Choices
	}
	return nil
}

// Choose is ChatScript's.
func (p *tweePlay) Choose(i int) error {
	at, err := p.show()
	if err != nil {
		return err
	}
	if i < 0 || i >= len(at.r.Choices) {
		return ErrChanged
	}
	p.leave(at.r.Choices[i].Target)
	return nil
}

func (p *tweePlay) Offered() []string { return []string{"T:" + p.Passage} }

// Set is ChatScript's.
func (p *tweePlay) Set(name, value string) error {
	at, err := p.show()
	if err != nil {
		return err
	}
	if !at.asked && at.r.Input != nil && at.r.Input.Var == name { // a <<textinput>>
		x := *at
		x.vars = maps.Clone(at.vars)
		x.vars[name] = value
		p.at = &x
		p.leave(at.r.Input.Target)
		return nil
	}
	p.Answers, p.at = append(slices.Clone(p.Answers), value), nil
	return nil
}

var _ ChatSource = (*tweeChat)(nil)
