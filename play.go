package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/story"
)

// play is a chat's playthrough of a story: where it is, its variables,
// the lines still to send and what follows them.
type play struct {
	Story   string        `json:"story"`
	Passage string        `json:"passage"`
	Vars    story.Vars    `json:"vars"`
	Lines   []string      `json:"lines,omitempty"`   // still to send, in order
	Choices []story.Link  `json:"choices,omitempty"` // offered once the lines are sent
	Open    bool          `json:"open,omitempty"`    // the choices are posted, waiting for a pick
	Ask     string        `json:"ask,omitempty"`     // the text that asked the open choice
	AskPost string        `json:"askPost,omitempty"` // the post op that asked it, with its buttons
	AskText string        `json:"askText,omitempty"` // that post's text, sent again when its buttons change
	Said    []string      `json:"said,omitempty"`    // the last lines sent, for the model reading a typed answer
	Loud    bool          `json:"loud,omitempty"`    // a wait just ended: the next post notifies
	Delay   time.Duration `json:"delay,omitempty"`   // a wait after the lines, before Next
	Waiting bool          `json:"waiting,omitempty"` // in that wait, until Due
	Next    string        `json:"next,omitempty"`    // the passage after the lines (and Delay)
	End     bool          `json:"end,omitempty"`     // the story ends after the lines
	Due     time.Time     `json:"due"`               // when the next line or step is due; zero while a choice is open or paused
	Paused  bool          `json:"paused,omitempty"`  // due past the posting window: waits for /story
	Step    int           `json:"step"`              // counts the choices offered, so a stale press is ignored
	Group   bool          `json:"group,omitempty"`
	Active  time.Time     `json:"active"`            // the chat's last /story, /pick or press: the posting window runs from it
	Buttons bool          `json:"buttons,omitempty"` // the chat shows buttons
	Mark    *mark         `json:"mark,omitempty"`    // the last checkpoint reached
	Reached []mark        `json:"reached,omitempty"` // every checkpoint reached, in the order first reached; none saved before it was kept
	Watch   string        `json:"watch,omitempty"`   // the ID of the watch that takes typed answers
	Run     int           `json:"run,omitempty"`     // the chat's count of plays, this one's
}

// mark is a checkpoint reached: the story, the passage and its label, and
// the variables as they were on entering it.
type mark struct {
	Story   string     `json:"story"`
	Passage string     `json:"passage"`
	Label   string     `json:"label"`
	Vars    story.Vars `json:"vars"`
}

// The engine's times. postWindow is how long after a chat's last use the
// bot lets an addon post there (24h), less a margin.
const (
	postWindow = 24*time.Hour - 5*time.Minute
	firstLine  = 2 * time.Second // after /story's answer, so it goes first
)

// askAlone asks a choice whose passage has no line before it.
const askAlone = "What do you do?"

// A line's pause is the time to read it: readStart for the eye to move to
// it, then perChar a character (200 words a minute, an average reading
// speed), at most maxPause.
const (
	readStart = 2 * time.Second
	perChar   = 60 * time.Millisecond
	maxPause  = 12 * time.Second
)

// pause is the wait before a line, the time to read it, by STORY_SPEED.
func (s *server) pause(line string) time.Duration {
	d := readStart + time.Duration(utf8.RuneCountInString(line))*perChar
	return s.scale(min(d, maxPause))
}

// scale is d by STORY_SPEED, at least a moment.
func (s *server) scale(d time.Duration) time.Duration {
	return max(time.Duration(float64(d)*s.cfg.Speed), 50*time.Millisecond)
}

// errNoPassage is a link to a passage the story doesn't have.
var errNoPassage = errors.New("a link to a passage that isn't there")

// errKind is what kind of error err is, for the log: never the story's
// text, so not a passage's name or a macro.
func errKind(err error) string {
	var e *story.Error
	switch {
	case errors.As(err, &e):
		return e.Kind
	case errors.Is(err, errNoPassage):
		return err.Error()
	}
	return "a mistake in the story"
}

// enterLocked moves p to passage name: it runs the passage, and its
// lines and what follows them become p's. s.mu is held.
func (s *server) enterLocked(p *play, name string) error {
	st := s.stories[p.Story]
	ps := st.Passages[name]
	if ps == nil {
		return errNoPassage
	}
	if cp, ok := st.Checkpoint(name); ok {
		m := mark{Story: p.Story, Passage: name, Label: cp.Text, Vars: maps.Clone(p.Vars)}
		p.Reached = reachedOf(p.Reached, p.Mark)
		if i := slices.IndexFunc(p.Reached, func(r mark) bool { return r.Passage == name }); i >= 0 {
			p.Reached[i] = m // entered again: its variables as they are now
		} else {
			p.Reached = append(p.Reached, m)
		}
		p.Mark = &m
	}
	r, err := st.Render(ps, p.Vars)
	if err != nil {
		return err
	}
	p.Passage, p.Lines, p.Choices, p.Open, p.Ask, p.AskPost = name, r.Lines, r.Choices, false, "", ""
	p.Delay, p.Waiting, p.Next, p.End = r.Delay, false, r.Next, r.End
	return nil
}

// reachedOf is the checkpoints reached, from list, or from last alone in
// a state saved before the list was kept.
func reachedOf(list []mark, last *mark) []mark {
	if len(list) == 0 && last != nil {
		return []mark{*last}
	}
	return list
}

// startLocked begins story id in chat c afresh, as the chat's next run:
// from its start, or from checkpoint at with its variables, with before
// as the checkpoints reached on the way there. The watch of a playthrough
// it replaces is ended; if it fails, that one is left as it was. s.mu is
// held.
func (s *server) startLocked(c *addon.Context, ch *chat, id string, at *mark, before []mark) error {
	st := s.stories[id]
	now := s.clock.Now()
	p := &play{Story: id, Vars: story.Vars{}, Group: c.Group, Buttons: c.Buttons,
		Watch: watchID + "." + strconv.FormatInt(now.UnixNano(), 36)}
	start := st.Start
	if at != nil && at.Story == id && st.Passages[at.Passage] != nil {
		p.Vars, start, p.Reached = maps.Clone(at.Vars), at.Passage, slices.Clone(before)
		if p.Vars == nil {
			p.Vars = story.Vars{}
		}
	} else if st.Init != nil {
		if _, err := st.Render(st.Init, p.Vars); err != nil {
			return err
		}
	}
	if err := s.enterLocked(p, start); err != nil {
		return err
	}
	if old := ch.Play; old != nil {
		s.unwatchLocked(c.Chat, old)
	}
	ch.Run++
	p.Run = ch.Run
	ch.Play, ch.Back, ch.Reached, ch.EndPost, ch.EndText = p, nil, nil, "", ""
	return nil
}

// storyCommand is /story: with no story on, the list; else it resumes
// the one on. /story <id> starts a story, /story stop ends the one on,
// /story restart starts it again, /story rewind goes back to the last
// checkpoint reached, and /story rewind <label> to the one so labelled.
func (s *server) storyCommand(_ context.Context, c *addon.Context, raw json.RawMessage) (addon.Result, error) {
	arg, err := commandArgs(raw)
	if err != nil {
		return addon.Result{}, err
	}
	if !fromChat(c) {
		return addon.Text("/story works in a chat."), nil
	}
	arg = strings.ToLower(arg)
	if arg == "list" {
		return s.listResult(c, ""), nil
	}
	s.mu.Lock()
	ch := s.chatLocked(c.Chat)
	if ch == nil {
		s.mu.Unlock()
		return addon.Text("The story engine is full. Try again later."), nil
	}
	switch {
	case arg == "" && ch.Play == nil:
		s.mu.Unlock()
		return s.listResult(c, ""), nil
	case arg == "stop" || arg == "cancel" || arg == "quit" || arg == "end":
		p := ch.Play
		if p == nil {
			s.mu.Unlock()
			return addon.Text("No story is on. /story lists them."), nil
		}
		ch.Play, ch.Back, ch.Reached = nil, nil, nil
		s.stopLocked(c.Chat)
		s.markLocked(c.Chat, p, "■ Stopped")
		s.unwatchLocked(c.Chat, p)
		s.mu.Unlock()
		s.save()
		s.log.Printf("story stopped")
		return addon.Text("The story is stopped. /story lists them."), nil
	case arg == "restart" || arg == "rewind" || strings.HasPrefix(arg, "rewind "):
		var text, why string
		switch label := strings.TrimSpace(strings.TrimPrefix(arg, "rewind")); {
		case arg == "restart":
			text, _, why = s.againLocked(c, ch, againStart)
		case label != "":
			text, _, why = s.backLabelLocked(c, ch, label)
		default:
			text, _, why = s.againLocked(c, ch, againLatest)
		}
		if why != "" {
			s.mu.Unlock()
			s.save()
			return addon.Text(why), nil
		}
		s.goLocked(c, ch.Play)
		watch := s.watchLocked(c.Chat)
		s.mu.Unlock()
		s.save()
		return s.renew(watch, addon.Text(text)), nil
	case arg != "":
		if s.stories[arg] == nil {
			s.mu.Unlock()
			return s.listResult(c, "There's no story called "+clamp(arg, 40)+". "), nil
		}
		if why := s.openLocked(c, ch, arg); why != "" {
			s.mu.Unlock()
			return addon.Text(why), nil
		}
	}
	p := ch.Play
	s.goLocked(c, p)
	watch := s.watchLocked(c.Chat)
	s.mu.Unlock()
	s.save()
	return s.renew(watch, addon.Text("📖 "+s.stories[p.Story].Title)), nil
}

// openLocked starts story id in c's chat, unless it is the one on there,
// stopping any other once it has started. It is why it can't, or "". s.mu
// is held.
func (s *server) openLocked(c *addon.Context, ch *chat, id string) string {
	if ch.Play != nil && ch.Play.Story == id {
		return ""
	}
	old := ch.Play
	if err := s.startLocked(c, ch, id, nil, nil); err != nil {
		s.log.Printf("story %s can't start: %s", id, errKind(err))
		return "That story can't be played: its file has a mistake."
	}
	if old != nil {
		s.markLocked(c.Chat, old, "■ Stopped")
	}
	s.log.Printf("story %s started", id)
	return ""
}

// goLocked starts or resumes p for c: the posting window renewed, an open
// question asked again, as it may be far up, or the next step due, just
// after the command's answer if it is overdue. s.mu is held.
func (s *server) goLocked(c *addon.Context, p *play) {
	now := s.clock.Now()
	p.Active, p.Paused, p.Buttons = now, false, c.Buttons
	if p.Open {
		s.offerLocked(c.Chat, p)
		return
	}
	if first := now.Add(s.scale(firstLine)); p.Due.Before(first) {
		p.Due = first
	}
	s.armLocked(c.Chat, p)
}

// What againLocked plays from: the start, the last checkpoint reached,
// or, from 0 up, one of the checkpoints reached, by its index.
const (
	againStart  = -2
	againLatest = -1
)

// playedLocked is c's chat's story to play again: the one on, or the one
// that last ended, with the last checkpoint it reached and all it
// reached; or why there is none. s.mu is held.
func playedLocked(ch *chat) (id string, last *mark, reached []mark, why string) {
	switch {
	case ch.Play != nil:
		return ch.Play.Story, ch.Play.Mark, reachedOf(ch.Play.Reached, ch.Play.Mark), ""
	case ch.Back != nil:
		return ch.Back.Story, ch.Back, reachedOf(ch.Reached, ch.Back), ""
	}
	return "", nil, nil, "No story is on. /story lists them."
}

// againLocked plays c's chat's story again, from where says: its start,
// its last checkpoint, or a checkpoint it reached; the story on, or the
// one that last ended. It is the answer and whether it rewound to a
// checkpoint, or why it can't. The story on is left as it was if the new
// start fails. s.mu is held.
func (s *server) againLocked(c *addon.Context, ch *chat, where int) (text string, rewound bool, why string) {
	id, at, reached, why := playedLocked(ch)
	if why != "" {
		return "", false, why
	}
	st := s.stories[id]
	if st == nil {
		return "", false, "That story is gone. /story lists them."
	}
	switch {
	case where == againStart:
		at = nil
	case where >= len(reached):
		return "", false, "That button is out of date."
	case where >= 0:
		at = &reached[where]
	}
	if at != nil && at.Passage == st.Start {
		at = nil // from the start, its variables afresh
	}
	gone := at != nil && st.Passages[at.Passage] == nil
	if gone {
		at = nil
	}
	var before []mark // the checkpoints reached on the way to at, kept
	if at != nil {
		if k := slices.IndexFunc(reached, func(m mark) bool { return m.Passage == at.Passage }); k >= 0 {
			before = reached[:k]
		}
	}
	old := ch.Play
	if err := s.startLocked(c, ch, id, at, before); err != nil {
		s.log.Printf("story %s can't start: %s", id, errKind(err))
		return "", false, "That story can't be played: its file has a mistake."
	}
	if old != nil {
		label := "■ Restarted"
		if at != nil {
			label = "■ Rewound"
		}
		s.markLocked(c.Chat, old, label)
	}
	switch {
	case gone:
		s.log.Printf("story %s restarted: its checkpoint is gone", id)
		return "That checkpoint is gone; restarted from the start.", false, ""
	case at != nil:
		s.log.Printf("story %s rewound", id)
		return "⏪ " + at.Label, true, ""
	}
	s.log.Printf("story %s restarted", id)
	return "🔄 " + st.Title, false, ""
}

// backLabelLocked is /story rewind <label>: back to the checkpoint c's
// chat's story reached that label names, case aside, in full or by the
// start of it, if only one starts so; else why not, with the labels it
// could be. s.mu is held.
func (s *server) backLabelLocked(c *addon.Context, ch *chat, label string) (text string, rewound bool, why string) {
	id, _, reached, why := playedLocked(ch)
	if why != "" {
		return "", false, why
	}
	st := s.stories[id]
	if st == nil {
		return "", false, "That story is gone. /story lists them."
	}
	menu := backMenu(st, reached)
	label = strings.ToLower(label)
	found := slices.IndexFunc(menu, func(b backItem) bool { return strings.ToLower(b.label) == label })
	starts := 0
	if found < 0 {
		for i, b := range menu {
			if strings.HasPrefix(strings.ToLower(b.label), label) {
				found, starts = i, starts+1
			}
		}
	}
	if found < 0 || starts > 1 {
		names := make([]string, len(menu))
		for i, b := range menu {
			names[i] = b.label
		}
		why = "No checkpoint reached is called " + clamp(label, 40) + "."
		if starts > 1 {
			why = "Which checkpoint?"
		}
		return "", false, why + " Reached: " + strings.Join(names, ", ") + "."
	}
	return s.againLocked(c, ch, menu[found].at)
}

// backItem is a checkpoint an ending offers: its label, and where
// againLocked plays from to go back to it.
type backItem struct {
	label string
	at    int
}

// backMenu is the checkpoints of st among reached, in story order: its
// start first, always, then each other one reached, by its index there.
func backMenu(st *story.Story, reached []mark) []backItem {
	out := []backItem{{label: "Start of Story", at: againStart}}
	for _, cp := range st.Checkpoints {
		if cp.Target == st.Start {
			if cp.Text != "" {
				out[0].label = cp.Text
			}
			continue
		}
		if k := slices.IndexFunc(reached, func(m mark) bool { return m.Passage == cp.Target }); k >= 0 {
			out = append(out, backItem{label: cp.Text, at: k})
		}
	}
	return out
}

// fitLabel is s as a button's label: no space at either end, and at most
// 32 characters, a cut marked "…".
func fitLabel(s string) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > 32 {
		s = string(r[:31]) + "…"
	}
	return s
}

// choiceLabels is each choice's button label: its text, or its number when
// a text won't fit (32 characters) or two are the same; numbered says
// which. At most 5 choices get buttons, each on its own row.
func choiceLabels(cs []story.Link) (out []string, numbered bool) {
	for _, c := range cs[:min(len(cs), 5)] {
		t := strings.TrimSpace(c.Text)
		if t == "" || utf8.RuneCountInString(t) > 32 || slices.Contains(out, t) {
			numbered = true
		}
		out = append(out, t)
	}
	if numbered {
		for i := range out {
			out[i] = strconv.Itoa(i + 1)
		}
	}
	return out, numbered
}

// offerLocked opens p's choices, asked by ask, or by the text that asked
// them before if ask is empty: one message, the question, with the
// choices as its buttons where the chat shows buttons; elsewhere, or where
// a button shows only a number, the choices numbered under it, with /pick.
// s.mu is held.
func (s *server) offerLocked(chat string, p *play, ask ...string) {
	if p.Open { // asked again: the earlier asking's buttons point here
		s.markDataLocked(chat, p, "↓ Asked again below", "again")
	}
	if !p.Open {
		p.Step++
		p.Open = true
	}
	p.Due = time.Time{}
	if len(ask) > 0 {
		p.Ask = ask[0]
	}
	if p.Ask == "" {
		p.Ask = askAlone
	}
	labels, numbered := choiceLabels(p.Choices)
	buttons := p.Buttons && len(p.Choices) <= 5
	var b strings.Builder
	b.WriteString(styled(p.Ask))
	if !buttons || numbered {
		b.WriteString("\n")
		picks := make([]string, len(p.Choices))
		for i, c := range p.Choices {
			fmt.Fprintf(&b, "\n%d. %s", i+1, c.Text)
			picks[i] = fmt.Sprintf("/pick %d", i+1)
		}
		if !buttons {
			b.WriteString("\n" + strings.Join(picks, " · "))
		}
	}
	op := addon.Op{Op: "post", Chat: chat, Text: b.String()}
	p.AskText = op.Text
	if buttons {
		op.OnPress = pressTool
		for i, l := range labels {
			op.Buttons = append(op.Buttons, []addon.Button{{Label: l, Data: fmt.Sprintf("p%d.%d", p.Step, i+1)}})
		}
	}
	p.AskPost = s.postLocked(p, op)
}

// markLocked replaces the buttons of p's open question with one that
// shows what became of it, such as the choice made. s.mu is held.
func (s *server) markLocked(chat string, p *play, label string) {
	s.markDataLocked(chat, p, label, "done")
}

// markDataLocked is markLocked with the button's data. s.mu is held.
func (s *server) markDataLocked(chat string, p *play, label, data string) {
	if !p.Open || p.AskPost == "" || !p.Buttons {
		return
	}
	label = fitLabel(label)
	// With its text: signalbot keeps a post's text in memory only, so
	// after a restart it can edit the post only if the op brings it.
	s.queue(addon.Op{Op: "buttons", Chat: chat, Post: p.AskPost, Text: p.AskText, Buttons: [][]addon.Button{{{Label: label, Data: data, Highlight: data == "done"}}}})
	p.AskPost, p.AskText = "", ""
}

// maxTyping is the longest pause before a line that shows typing: the
// bot shows it for 10 seconds at most.
const maxTyping = 10 * time.Second

// armLocked sets chat's timer for p's next line or step, if one is due.
// s.mu is held.
func (s *server) armLocked(chat string, p *play) {
	s.stopLocked(chat)
	if s.stopped || p.Due.IsZero() || p.Open || p.Paused {
		return
	}
	d := max(p.Due.Sub(s.clock.Now()), 0)
	if len(p.Lines) > 0 && d <= maxTyping {
		s.queue(addon.Op{Op: "typing", Chat: chat}) // as if the next line were being typed
	}
	s.timers[chat] = s.clock.AfterFunc(d, func() { s.tick(chat) })
}

// stopLocked stops chat's timer. s.mu is held.
func (s *server) stopLocked(chat string) {
	if t := s.timers[chat]; t != nil {
		t.Stop()
		delete(s.timers, chat)
	}
}

// stopTimers stops every timer, as the session ends.
func (s *server) stopTimers() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopped = true
	for chat := range s.timers {
		s.stopLocked(chat)
	}
}

// tick does chat's next step: a line, the choices, the start or end of a
// wait, the next passage, or the ending.
func (s *server) tick(chat string) {
	s.mu.Lock()
	ch := s.chats[chat]
	if ch == nil || ch.Play == nil || ch.Play.Paused || ch.Play.Open {
		s.mu.Unlock()
		return
	}
	p := ch.Play
	now := s.clock.Now()
	if now.Before(p.Due) { // re-armed meanwhile
		s.armLocked(chat, p)
		s.mu.Unlock()
		return
	}
	delete(s.timers, chat)
	if !now.Before(p.Active.Add(postWindow)) { // the bot would refuse a post now
		p.Paused, p.Due = true, time.Time{}
		s.mu.Unlock()
		s.save()
		s.log.Printf("story %s paused: past the posting window", p.Story)
		return
	}
	switch {
	case len(p.Lines) > 0:
		line := p.Lines[0]
		p.Lines = p.Lines[1:]
		if len(p.Lines) == 0 && len(p.Choices) > 0 { // the question: it carries the choices
			s.offerLocked(chat, p, line)
			break
		}
		s.postLocked(p, addon.Op{Op: "post", Chat: chat, Text: styled(line)})
		p.Said = append(p.Said, plain(line))[max(len(p.Said)+1-maxSaid, 0):]
		next := time.Second
		if len(p.Lines) > 0 {
			next = s.pause(p.Lines[0])
		}
		p.Due = now.Add(next)
	case len(p.Choices) > 0:
		s.offerLocked(chat, p)
	case p.Delay > 0 && !p.Waiting:
		p.Waiting, p.Due = true, now.Add(s.scale(p.Delay))
		if p.Delay >= minBusy { // the story's own delay, before STORY_SPEED
			s.queue(addon.Op{Op: "post", Chat: chat, Text: styled(s.storyBusyLocked(p))})
		}
		if !p.Due.Before(p.Active.Add(postWindow)) {
			s.queue(addon.Op{Op: "post", Chat: chat, Text: "(The story goes on in " + humanDuration(s.scale(p.Delay)) + ". If nobody here has used it since, send /story then to carry on.)"})
		}
	case p.Next != "":
		if p.Waiting { // back from a wait: the next post notifies
			p.Loud = true
		}
		if err := s.enterLocked(p, p.Next); err != nil {
			s.log.Printf("story %s stopped: %s", p.Story, errKind(err))
			ch.Play = nil
			s.unwatchLocked(chat, p)
			s.mu.Unlock()
			s.save()
			return
		}
		p.Due = now.Add(s.pauseFirst(p))
	default: // the end
		s.endLocked(chat, ch, p)
		s.mu.Unlock()
		s.save()
		return
	}
	s.armLocked(chat, p)
	s.mu.Unlock()
	s.save()
}

// postLocked queues post op of p's: silent, unless a wait has just ended,
// when it notifies, once. It is the op's ID. s.mu is held.
func (s *server) postLocked(p *play, op addon.Op) string {
	if p.Loud {
		p.Loud = false
		return s.queueLoud(op)
	}
	return s.queue(op)
}

// pauseFirst is the pause before a passage's first line.
func (s *server) pauseFirst(p *play) time.Duration {
	if len(p.Lines) > 0 {
		return s.pause(p.Lines[0])
	}
	return s.scale(time.Second)
}

// maxBack is the most checkpoints an ending offers: 5 rows of 5 buttons.
const maxBack = 25

// endLocked posts the ending, counts it for the chat, and ends the
// playthrough. s.mu is held.
func (s *server) endLocked(chat string, ch *chat, p *play) {
	st := s.stories[p.Story]
	if ch.Found == nil {
		ch.Found = map[string][]string{}
	}
	if !slices.Contains(ch.Found[p.Story], p.Passage) {
		ch.Found[p.Story] = append(ch.Found[p.Story], p.Passage)
	}
	all := endingsOf(st)
	found := 0
	for _, e := range ch.Found[p.Story] {
		if slices.Contains(all, e) {
			found++
		}
	}
	// Restart, or rewind to each checkpoint reached past the start:
	// buttons where the chat shows them, else commands.
	title := "— The End —"
	if e, ok := st.Ending(p.Passage); ok && e.Text != "" {
		title = "— The End: " + e.Text + " —"
	}
	text := fmt.Sprintf("%s\n%d of %d endings found.", title, found, len(all))
	reached := reachedOf(p.Reached, p.Mark)
	menu := backMenu(st, reached)
	op := addon.Op{Op: "post", Chat: chat}
	switch {
	case p.Buttons:
		if len(menu) > maxBack { // the start, and the latest in story order
			menu = append(menu[:1], menu[len(menu)-maxBack+1:]...)
		}
		op.OnPress = pressTool
		var row []addon.Button
		for _, b := range menu {
			// The buttons carry the run, so a press of an older ending's
			// is refused.
			btn := addon.Button{Label: "🔄 Restart", Data: fmt.Sprintf("restart.%d", p.Run)}
			if b.at != againStart {
				btn = addon.Button{Label: fitLabel("⏪ " + b.label), Data: fmt.Sprintf("back.%d.%d", p.Run, b.at)}
			}
			if row = append(row, btn); len(row) == 5 {
				op.Buttons, row = append(op.Buttons, row), nil
			}
		}
		if row != nil {
			op.Buttons = append(op.Buttons, row)
		}
	case len(menu) > 1:
		cmds := []string{"/story restart"}
		for _, b := range menu[1:] {
			cmds = append(cmds, "/story rewind "+b.label)
		}
		text += "\n" + strings.Join(cmds, " · ")
	default:
		text += "\n/story restart to play again."
	}
	op.Text = text
	if id := s.postLocked(p, op); op.Buttons != nil {
		ch.EndPost, ch.EndText = id, op.Text
	}
	ch.Back, ch.Reached = p.Mark, reached
	ch.Play = nil
	s.unwatchLocked(chat, p)
	s.stopLocked(chat)
	s.log.Printf("story %s ended: %d of %d endings found", p.Story, found, len(all))
}

// watchID begins the name of the watch that takes a chat's typed answers; watchFor is
// how long it is asked for, which the bot cuts to its watch_max. Each
// command, press and typed answer renews it.
const (
	watchID  = "story"
	watchFor = 48 * time.Hour
)

// watchLocked is the ID of the watch of the story on in chat, or "" if
// none is on. s.mu is held.
func (s *server) watchLocked(chat string) string {
	if ch := s.chats[chat]; ch != nil && ch.Play != nil {
		return ch.Play.watchName()
	}
	return ""
}

// renew is res with watch id, from watchLocked as the action that answers
// with res left it, asked for, renewed, if a story is on and the bot
// takes reply watches.
func (s *server) renew(id string, res addon.Result) addon.Result {
	if id == "" || !s.srv.WatchReplies() {
		return res
	}
	if res.Meta == nil {
		res.Meta = &addon.ResultMeta{}
	}
	res.Meta.Watch = &addon.Watch{ID: id, Replies: true, Tool: replyTool,
		Until: s.clock.Now().Add(watchFor).Format(time.RFC3339)}
	return res
}

// unwatchLocked ends p's watch in chat, so its messages go to the model
// again. s.mu is held.
func (s *server) unwatchLocked(chat string, p *play) {
	if s.srv.WatchReplies() {
		s.queue(addon.Op{Op: "unwatch", Chat: chat, Watch: p.watchName()})
	}
}

// watchName is the ID of p's watch: each playthrough has its own, so an
// unwatch of an earlier one, which the bot keeps for a while if it had
// already ended, never ends a later one before it begins.
func (p *play) watchName() string {
	if p.Watch == "" {
		return watchID
	}
	return p.Watch
}

// reply is a typed answer: a message in a DM, or a reply to the story's
// messages in a group, while a story is on. At an open choice, a number or
// a choice's exact words pick it; anything else the model reads, and picks
// the choice it means, or the question is asked again. Otherwise it is
// told the story is going on.
func (s *server) reply(_ context.Context, c *addon.Context, raw json.RawMessage) (addon.Result, error) {
	var a struct {
		Text string `json:"text"`
	}
	if err := addon.DecodeArgs(raw, &a); err != nil {
		return addon.Result{}, err
	}
	if !fromChat(c) {
		return addon.Result{}, nil
	}
	text := strings.TrimSpace(a.Text)
	s.mu.Lock()
	ch := s.chats[c.Chat]
	if ch == nil || ch.Play == nil {
		s.mu.Unlock()
		return addon.Result{}, nil
	}
	p := ch.Play
	now := s.clock.Now()
	p.Active = now
	switch {
	case p.Paused: // carry on, as /story does
		p.Paused = false
		if first := now.Add(s.scale(firstLine)); p.Due.Before(first) {
			p.Due = first
		}
		s.armLocked(c.Chat, p)
	case !p.Open: // the other side is busy: it sits there unread
	case text == "":
		s.hintLocked(c.Chat, p)
	default:
		if n := plainPick(text, p.Choices); n > 0 {
			s.typedLocked(c, p.Step, n)
		} else if s.srv.CanSample() && !s.asking[c.Chat] {
			s.asking[c.Chat] = true
			go s.ask(c, p.Run, p.Step, slices.Clone(p.Said), plain(p.Ask), slices.Clone(p.Choices), text)
		} else if !s.asking[c.Chat] {
			if n := overlapPick(text, p.Choices); n > 0 {
				s.typedLocked(c, p.Step, n)
			} else {
				s.hintLocked(c.Chat, p)
			}
		}
	}
	watch := s.watchLocked(c.Chat)
	s.mu.Unlock()
	s.save()
	return s.renew(watch, addon.Result{}), nil
}

// defaultBusy is posted at a delay in a story with no StoryBusy.
const defaultBusy = "[user is away]"

// minBusy is the shortest delay that posts the busy line, as in the
// original app: a shorter one waits silently.
const minBusy = 30 * time.Second

// styled is text as posted: each line wholly in square brackets, such as
// "[Bob is away]", in italics. A link left as written, "[[…]]", is not,
// nor is "[Alice] and [Bob]", whose first bracket closes before its end.
func styled(text string) string {
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		if t := strings.TrimSpace(l); bracketed(t) {
			lines[i] = "_" + t + "_"
		}
	}
	return strings.Join(lines, "\n")
}

// bracketed is whether t is wholly in square brackets: the one it opens
// with closes at its end, with something between.
func bracketed(t string) bool {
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

// plain is a line without the bold the story's paired tags became, for
// the model reading a typed answer.
func plain(line string) string {
	return strings.ReplaceAll(line, "**", "")
}

// storyBusyLocked is what is posted as a delay starts: p's story's
// StoryBusy, rendered with p's variables, which it can't change; else
// defaultBusy. s.mu is held.
func (s *server) storyBusyLocked(p *play) string {
	st := s.stories[p.Story]
	if st.Busy == nil {
		return defaultBusy
	}
	r, err := st.Render(st.Busy, maps.Clone(p.Vars))
	if text := strings.TrimSpace(strings.Join(r.Lines, "\n")); err == nil && text != "" {
		return text
	}
	return defaultBusy
}

// plainPick is the choice text picks without the model, from 1: its
// number, or its words, case and punctuation aside; else the one choice
// whose words start with or hold text's (of 4 letters or more), or whose
// words text's hold; 0 if none, or several.
func plainPick(text string, cs []story.Link) int {
	if n, err := strconv.Atoi(strings.TrimSpace(text)); err == nil && n >= 1 && n <= len(cs) {
		return n
	}
	t := fold(text)
	if t == "" {
		return 0
	}
	for i, c := range cs {
		if fold(c.Text) == t {
			return i + 1
		}
	}
	if len([]rune(t)) < 4 {
		return 0
	}
	found := 0
	for i, c := range cs {
		f := fold(c.Text)
		if f != "" && (strings.Contains(" "+f+" ", " "+t+" ") || strings.HasPrefix(f, t) || strings.Contains(" "+t+" ", " "+f+" ")) {
			if found != 0 {
				return 0 // more than one: the model decides
			}
			found = i + 1
		}
	}
	return found
}

// hintLocked answers a typed answer that picks no choice: a short
// pointer to the question above, not the question again, which would
// leave two sets of buttons. s.mu is held.
func (s *server) hintLocked(chat string, p *play) {
	text := "↑ Pick one of the choices above, or type its number."
	if !p.Buttons {
		text = "↑ Send /pick and a choice's number, or type the choice."
	}
	s.queue(addon.Op{Op: "post", Chat: chat, Text: text})
}

// overlapPick is the one choice that shares the most of text's words, not
// counting the few that say nothing; 0 if none shares any, or it's a tie.
func overlapPick(text string, cs []story.Link) int {
	mine := map[string]bool{}
	for _, w := range strings.Fields(fold(text)) {
		if !filler[w] {
			mine[w] = true
		}
	}
	best, bestN, tie := 0, 0, false
	for i, c := range cs {
		n, seen := 0, map[string]bool{}
		for _, w := range strings.Fields(fold(c.Text)) {
			if mine[w] && !seen[w] {
				seen[w] = true
				n++
			}
		}
		switch {
		case n > bestN:
			best, bestN, tie = i+1, n, false
		case n == bestN && n > 0:
			tie = true
		}
	}
	if bestN == 0 || tie {
		return 0
	}
	return best
}

// filler are words too common to tell choices apart.
var filler = map[string]bool{"a": true, "an": true, "the": true, "i": true, "to": true, "of": true, "and": true,
	"or": true, "is": true, "it": true, "that": true, "this": true, "in": true, "on": true, "be": true, "s": true}

// maxSaid is how many of the last lines sent the model reading a typed
// answer sees.
const maxSaid = 6

// fold is s in lower case with only its letters, digits and single spaces.
func fold(s string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }), " ")
}

// askTokens is the most the model may write reading a typed answer: the
// number is a token or two, but a model that thinks first spends more;
// the addon block's max_tokens caps it.
const askTokens = 300

// askTimeout is how long the model has to read a typed answer.
var askTimeout = 60 * time.Second

// ask has the model read text, typed at choice step of run asked by
// question, and picks the choice it means; if it means none, or the model
// can't say, the question is asked again.
func (s *server) ask(c *addon.Context, run, step int, said []string, question string, choices []story.Link, text string) {
	var b strings.Builder
	if len(said) > 0 {
		fmt.Fprintf(&b, "The story's last messages, before the question:\n%s\n\n", strings.Join(said, "\n"))
	}
	fmt.Fprintf(&b, "The question: %s\n\nThe options:\n", question)
	for i, ch := range choices {
		fmt.Fprintf(&b, "%d. %s\n", i+1, ch.Text)
	}
	fmt.Fprintf(&b, "\nThe reader's message: %s", clamp(text, 500))
	zero := 0.0
	req := addon.SampleRequest{
		SystemPrompt: "You read a reader's message to an interactive story that asked them a question with numbered options. " +
			"Decide which option the message picks: by its number, its words, part of its words, or its meaning. " +
			"Be generous: the reader often types a word or two of an option, a short form of it, or the same idea in their own words, " +
			"such as \"key\" or \"where's that key\" for \"Where is the key?\"; pick the option the message is closest to. " +
			"Answer with that option's number alone, no other words. Answer 0 only if the message is unrelated to every option, " +
			"such as a greeting or a remark about something else.",
		Messages:    []addon.SampleMessage{{Role: "user", Content: addon.Content{Type: "text", Text: b.String()}}},
		MaxTokens:   askTokens,
		Temperature: &zero,
	}
	ctx, cancel := context.WithTimeout(context.Background(), askTimeout)
	res, err := s.srv.Sample(ctx, c.Chat, req)
	cancel()
	n := 0
	if err != nil {
		s.log.Printf("the model couldn't read a typed answer: %v (signalbot's log says why: \"a model request\")", err)
	} else if f := strings.FieldsFunc(res.Content.Text, func(r rune) bool { return !unicode.IsDigit(r) }); len(f) > 0 {
		n, _ = strconv.Atoi(f[0])
		if n < 0 || n > len(choices) {
			s.log.Printf("the model's answer to a typed answer was out of range")
		} else if n == 0 {
			s.log.Printf("the model saw no choice in a typed answer")
		}
	} else {
		s.log.Printf("the model's answer to a typed answer had no number (%d characters)", len(res.Content.Text))
	}
	s.mu.Lock()
	delete(s.asking, c.Chat)
	ch := s.chats[c.Chat]
	if ch == nil || ch.Play == nil || !ch.Play.Open || ch.Play.Run != run || ch.Play.Step != step {
		s.mu.Unlock()
		return // chosen meanwhile, stopped, or another play
	}
	if n < 1 || n > len(choices) {
		n = overlapPick(text, choices) // the model saw none: the words may still
	}
	if n >= 1 && n <= len(choices) {
		s.typedLocked(c, step, n)
	} else {
		s.hintLocked(c.Chat, ch.Play)
	}
	s.mu.Unlock()
	s.save()
}

// typedLocked picks choice n of step for a typed answer, and says so in
// the chat where the question has no buttons to mark, or why it can't be.
// s.mu is held.
func (s *server) typedLocked(c *addon.Context, step, n int) {
	p := s.chats[c.Chat].Play
	group := p.Group
	// Where the question has buttons, the one chosen shows ✓: enough.
	marked := p.Buttons && p.AskPost != "" && len(p.Choices) <= 5
	text, why := s.chooseLocked(c, step, n, false)
	switch {
	case why != "":
		s.queue(addon.Op{Op: "post", Chat: c.Chat, Text: why})
	case marked:
	case group:
		s.queue(addon.Op{Op: "post", Chat: c.Chat, Text: "{" + c.Sender + "} ➜ " + text})
	default:
		s.queue(addon.Op{Op: "post", Chat: c.Chat, Text: "➜ " + text})
	}
}

// pickCommand is /pick N.
func (s *server) pickCommand(_ context.Context, c *addon.Context, raw json.RawMessage) (addon.Result, error) {
	arg, err := commandArgs(raw)
	if err != nil {
		return addon.Result{}, err
	}
	if !fromChat(c) {
		return addon.Text("/pick works in a chat."), nil
	}
	n, err := strconv.Atoi(strings.TrimSpace(arg))
	if err != nil {
		return addon.Text("Which one? Send /pick and its number, such as /pick 1."), nil
	}
	s.mu.Lock()
	text, why := s.chooseLocked(c, -1, n, false)
	watch := s.watchLocked(c.Chat)
	s.mu.Unlock()
	s.save()
	if why != "" {
		return addon.Text(why), nil
	}
	return s.renew(watch, addon.Text("➜ "+text)), nil
}

// press is a press of a button: a story in the list, an ending's rewind
// or restart, a question's choice, or "done" once it is made. signalbot
// shows the presser the answer's text: why a press does nothing, or no
// text when it works.
func (s *server) press(_ context.Context, c *addon.Context, raw json.RawMessage) (addon.Result, error) {
	var a addon.Press
	if err := addon.DecodeArgs(raw, &a); err != nil {
		return addon.Result{}, err
	}
	if !fromChat(c) {
		return addon.Text("That button works in a chat."), nil
	}
	kind, runStr, hasRun := strings.Cut(a.Press, ".")
	switch {
	case a.Press == "done":
		return addon.Text("Already chosen."), nil
	case a.Press == "again":
		return addon.Text("Answer the question asked below."), nil
	case strings.HasPrefix(a.Press, storyPress):
		id := strings.TrimPrefix(a.Press, storyPress)
		s.mu.Lock()
		ch := s.chatLocked(c.Chat)
		var why string
		switch {
		case ch == nil:
			why = "The story engine is full. Try again later."
		case s.stories[id] == nil:
			why = "That story is gone. Send /story to see them."
		default:
			why = s.openLocked(c, ch, id)
		}
		if why != "" {
			s.mu.Unlock()
			return addon.Text(why), nil
		}
		s.goLocked(c, ch.Play)
		watch := s.watchLocked(c.Chat)
		s.mu.Unlock()
		s.save()
		return s.renew(watch, addon.Result{}), nil
	case kind == "rewind" || kind == "restart" || kind == "back":
		// An ending's button, with its run; one with none, from before
		// runs were counted, is taken as the latest's. back carries the
		// checkpoint's index too; rewind, from before there was one for
		// each, is the last.
		where := againLatest
		switch kind {
		case "restart":
			where = againStart
		case "back":
			r, i, ok := strings.Cut(runStr, ".")
			n, err := strconv.Atoi(i)
			if !ok || err != nil || n < 0 {
				return addon.Text("That button is out of date."), nil
			}
			runStr, where = r, n
		}
		s.mu.Lock()
		ch := s.chatLocked(c.Chat)
		var why, watch string
		if ch == nil {
			why = "The story engine is full. Try again later."
		} else if run, err := strconv.Atoi(runStr); hasRun && (err != nil || run != ch.Run) {
			why = "That button is out of date."
		} else {
			post, text := ch.EndPost, ch.EndText
			var rewound bool
			if _, rewound, why = s.againLocked(c, ch, where); why == "" {
				s.goLocked(c, ch.Play)
				label := "🔄 Restarted"
				if rewound {
					label = "⏪ Rewound"
				}
				if post != "" { // the ending's buttons show they were used
					s.queue(addon.Op{Op: "buttons", Chat: c.Chat, Post: post, Text: text, Buttons: [][]addon.Button{{{Label: label, Data: "done", Highlight: true}}}})
				}
			}
			watch = s.watchLocked(c.Chat)
		}
		s.mu.Unlock()
		s.save()
		if why != "" {
			return addon.Text(why), nil
		}
		return s.renew(watch, addon.Result{}), nil
	case strings.HasPrefix(a.Press, "p"):
		stepStr, nStr, ok := strings.Cut(a.Press[1:], ".")
		step, err1 := strconv.Atoi(stepStr)
		n, err2 := strconv.Atoi(nStr)
		if !ok || err1 != nil || err2 != nil {
			return addon.Text("That button is out of date."), nil
		}
		s.mu.Lock()
		_, why := s.chooseLocked(c, step, n, true)
		watch := s.watchLocked(c.Chat)
		s.mu.Unlock()
		s.save()
		if why != "" {
			return addon.Text(why), nil
		}
		return s.renew(watch, addon.Result{}), nil
	}
	return addon.Text("That button is out of date."), nil
}

// chooseLocked picks choice n (from 1) for c's chat: from a press of step,
// or /pick (step -1). It is the choice's text, or why it can't be. s.mu
// is held.
func (s *server) chooseLocked(c *addon.Context, step, n int, pressed bool) (string, string) {
	ch := s.chats[c.Chat]
	if ch == nil || ch.Play == nil {
		return "", "No story is on. Send /story to see them."
	}
	p := ch.Play
	switch {
	case !p.Open:
		return "", "There's no choice to make right now."
	case step >= 0 && step != p.Step:
		return "", "That choice has passed."
	case n < 1 || n > len(p.Choices):
		return "", fmt.Sprintf("Pick 1 to %d.", len(p.Choices))
	}
	choice := p.Choices[n-1]
	now := s.clock.Now()
	p.Active = now
	// The question's buttons show the choice made; in a group, a press
	// also says who made it, as /pick's answer does.
	if labels, numbered := choiceLabels(p.Choices); n <= len(labels) && !numbered {
		s.markLocked(c.Chat, p, "✓ "+labels[n-1])
	} else if t := strings.TrimSpace(choice.Text); t != "" {
		s.markLocked(c.Chat, p, "✓ "+t)
	} else {
		s.markLocked(c.Chat, p, "✓ "+strconv.Itoa(n))
	}
	if pressed && p.Group {
		s.queue(addon.Op{Op: "post", Chat: c.Chat, Text: "{" + c.Sender + "} ➜ " + choice.Text})
	}
	if err := s.enterLocked(p, choice.Target); err != nil {
		s.log.Printf("story %s stopped: %s", p.Story, errKind(err))
		ch.Play = nil
		s.unwatchLocked(c.Chat, p)
		return "", "That story has a mistake in it, so it stopped."
	}
	p.Due = now.Add(s.pauseFirst(p))
	s.armLocked(c.Chat, p)
	return choice.Text, ""
}

// humanDuration is d in words: "45 seconds", "20 minutes", "3 hours", "2
// days".
func humanDuration(d time.Duration) string {
	unit := func(n int64, one string) string {
		if n == 1 {
			return "1 " + one
		}
		return fmt.Sprintf("%d %ss", n, one)
	}
	switch {
	case d < time.Minute:
		return unit(max(int64(d.Round(time.Second)/time.Second), 1), "second")
	case d < time.Hour:
		return unit(int64(d.Round(time.Minute)/time.Minute), "minute")
	case d < 48*time.Hour:
		return unit(int64(d.Round(time.Hour)/time.Hour), "hour")
	}
	return unit(int64(d.Round(24*time.Hour)/(24*time.Hour)), "day")
}

// clamp cuts s to n runes, marking a cut with "…".
func clamp(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}
