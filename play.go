package main

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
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
	Delay   time.Duration `json:"delay,omitempty"`   // a wait after the lines, before Next
	Waiting bool          `json:"waiting,omitempty"` // in that wait, until Due
	Next    string        `json:"next,omitempty"`    // the passage after the lines (and Delay)
	End     bool          `json:"end,omitempty"`     // the story ends after the lines
	Due     time.Time     `json:"due"`               // when the next line or step is due; zero while a choice is open or paused
	Paused  bool          `json:"paused,omitempty"`  // due past the posting window: waits for /story
	Step    int           `json:"step"`              // counts the choices offered, so a stale press is ignored
	Group   bool          `json:"group,omitempty"`
	Starter string        `json:"starter"`
	Panel   string        `json:"panel,omitempty"`   // the watch of /story's answer, whose buttons show the choices
	Until   time.Time     `json:"until"`             // when the panel's watch ends, at the latest
	Active  time.Time     `json:"active"`            // the chat's last /story, /pick or press: the posting window runs from it
	Buttons bool          `json:"buttons,omitempty"` // the chat shows buttons
}

// The engine's times. postWindow is how long after a chat's last use the
// bot lets an addon post there (24h), less a margin; panelFor is how long
// the panel's watch is asked for, which the bot cuts to its watch_max.
const (
	postWindow = 24*time.Hour - 5*time.Minute
	panelFor   = 24 * time.Hour
	firstLine  = 2 * time.Second // after /story's answer, so it goes first
)

// pause is the wait before a line, scaled to its length, as if typed, by
// STORY_SPEED.
func (s *server) pause(line string) time.Duration {
	d := 1500*time.Millisecond + time.Duration(utf8.RuneCountInString(line))*40*time.Millisecond
	return s.scale(min(d, 8*time.Second))
}

// scale is d by STORY_SPEED, at least a moment.
func (s *server) scale(d time.Duration) time.Duration {
	return max(time.Duration(float64(d)*s.cfg.Speed), 50*time.Millisecond)
}

// enterLocked moves p to passage name: it runs the passage, and its
// lines and what follows them become p's. s.mu is held.
func (s *server) enterLocked(p *play, name string) error {
	st := s.stories[p.Story]
	ps := st.Passages[name]
	if ps == nil {
		return fmt.Errorf("a link to a passage that isn't there")
	}
	r, err := st.Render(ps, p.Vars)
	if err != nil {
		return err
	}
	p.Passage, p.Lines, p.Choices, p.Open = name, r.Lines, r.Choices, false
	p.Delay, p.Waiting, p.Next, p.End = r.Delay, false, r.Next, r.End
	return nil
}

// startLocked begins story id in chat c afresh. s.mu is held.
func (s *server) startLocked(c *addon.Context, ch *chat, id string) error {
	st := s.stories[id]
	p := &play{Story: id, Vars: story.Vars{}, Group: c.Group, Starter: c.Sender, Buttons: c.Buttons}
	if st.Init != nil {
		if _, err := st.Render(st.Init, p.Vars); err != nil {
			return err
		}
	}
	if err := s.enterLocked(p, st.Start); err != nil {
		return err
	}
	ch.Play = p
	return nil
}

// storyCommand is /story: with no story on, the list; else it resumes
// the one on. /story <id> starts a story, /story stop ends the one on,
// /story restart starts it again.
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
		return addon.Text(s.storyList()), nil
	}
	s.mu.Lock()
	ch := s.chatLocked(c.Chat)
	if ch == nil {
		s.mu.Unlock()
		return addon.Text("The story engine is full. Try again later."), nil
	}
	now := s.clock.Now()
	switch {
	case arg == "" && ch.Play == nil:
		s.mu.Unlock()
		return addon.Text(s.storyList()), nil
	case arg == "stop":
		p := ch.Play
		if p == nil {
			s.mu.Unlock()
			return addon.Text("No story is on. /story lists them."), nil
		}
		ch.Play = nil
		s.stopLocked(c.Chat)
		s.closePanelLocked(c.Chat, p)
		s.mu.Unlock()
		s.save()
		s.log.Printf("story stopped")
		return addon.Text("The story is stopped. /story lists them."), nil
	case arg == "restart":
		p := ch.Play
		if p == nil {
			s.mu.Unlock()
			return addon.Text("No story is on. /story lists them."), nil
		}
		s.closePanelLocked(c.Chat, p)
		if err := s.startLocked(c, ch, p.Story); err != nil {
			ch.Play = nil
			s.mu.Unlock()
			s.log.Printf("story %s can't start: %v", p.Story, err)
			return addon.Text("That story can't be played: its file has a mistake."), nil
		}
		s.log.Printf("story %s restarted", p.Story)
	case arg != "":
		if s.stories[arg] == nil {
			s.mu.Unlock()
			return addon.Text("There's no story called " + clamp(arg, 40) + ". " + s.storyList()), nil
		}
		if p := ch.Play; p != nil {
			s.closePanelLocked(c.Chat, p)
		}
		if ch.Play == nil || ch.Play.Story != arg {
			if err := s.startLocked(c, ch, arg); err != nil {
				ch.Play = nil
				s.mu.Unlock()
				s.log.Printf("story %s can't start: %v", arg, err)
				return addon.Text("That story can't be played: its file has a mistake."), nil
			}
			s.log.Printf("story %s started", arg)
		}
	}
	// Start or resume ch.Play: a fresh panel, the window renewed, and the
	// next line due.
	p := ch.Play
	p.Active, p.Paused, p.Buttons = now, false, c.Buttons
	if p.Open {
		s.offerLocked(c.Chat, p) // posted again, as the old ones may be far up
	} else {
		// A step overdue, or none set yet, comes just after this answer;
		// one still to come, such as a wait's end, keeps its time.
		if first := now.Add(s.scale(firstLine)); p.Due.Before(first) {
			p.Due = first
		}
		s.armLocked(c.Chat, p)
	}
	res := addon.Text(s.panelText(p))
	if c.Buttons && s.srv.WatchReplies() {
		p.Panel, p.Until = "s"+strconv.FormatInt(now.UnixNano(), 36), now.Add(panelFor)
		res.Meta = &addon.ResultMeta{
			Buttons: s.panelButtons(p),
			OnPress: pressTool,
			Watch:   &addon.Watch{ID: p.Panel, Replies: true, Until: p.Until.Format(time.RFC3339), Tool: replyTool},
		}
	} else {
		p.Panel = ""
	}
	s.mu.Unlock()
	s.save()
	return res, nil
}

// panelText is the panel's text: the story's title, and the open choice.
func (s *server) panelText(p *play) string {
	title := s.stories[p.Story].Title
	if p.Open {
		return "📖 " + title + ": choose what happens next."
	}
	return "📖 " + title
}

// panelButtons is the panel's buttons: the open choices, or one that says
// where the story is.
func (s *server) panelButtons(p *play) [][]addon.Button {
	if !p.Open {
		return [][]addon.Button{{{Label: "📍 Where am I?", Data: "where"}}}
	}
	labels := choiceLabels(p.Choices)
	rows := make([][]addon.Button, 0, len(labels))
	for i, l := range labels {
		rows = append(rows, []addon.Button{{Label: l, Data: fmt.Sprintf("p%d.%d", p.Step, i+1)}})
	}
	return rows
}

// choiceLabels is each choice's button label: its text, or its number when
// a text won't fit (32 characters) or two are the same. At most 5 choices
// get buttons, each on its own row.
func choiceLabels(cs []story.Link) []string {
	var out []string
	plain := true
	for _, c := range cs[:min(len(cs), 5)] {
		t := strings.TrimSpace(c.Text)
		if t == "" || utf8.RuneCountInString(t) > 32 || slices.Contains(out, t) {
			plain = false
		}
		out = append(out, t)
	}
	if !plain {
		for i := range out {
			out[i] = strconv.Itoa(i + 1)
		}
	}
	return out
}

// panelLiveLocked reports whether p's panel can still change its buttons.
func (s *server) panelLiveLocked(p *play) bool {
	return p.Panel != "" && p.Buttons && s.clock.Now().Before(p.Until)
}

// setPanelLocked puts the panel's text and buttons for p as it is now.
// s.mu is held.
func (s *server) setPanelLocked(chat string, p *play) {
	if s.panelLiveLocked(p) {
		s.queue(addon.Op{Op: "buttons", Chat: chat, Watch: p.Panel, Text: s.panelText(p), Buttons: s.panelButtons(p)})
	}
}

// closePanelLocked ends p's panel: its buttons say the story ended, and its
// watch ends. s.mu is held.
func (s *server) closePanelLocked(chat string, p *play) {
	if !s.panelLiveLocked(p) {
		return
	}
	s.queue(addon.Op{Op: "buttons", Chat: chat, Watch: p.Panel, Text: "📖 " + s.stories[p.Story].Title + " (ended)",
		Buttons: [][]addon.Button{{{Label: "📚 Stories", Data: "list"}}}})
	s.queue(addon.Op{Op: "unwatch", Chat: chat, Watch: p.Panel})
	p.Panel = ""
}

// offerLocked posts p's choices, numbered with /pick, and puts them on the
// panel's buttons where it can. s.mu is held.
func (s *server) offerLocked(chat string, p *play) {
	if !p.Open {
		p.Step++
		p.Open = true
	}
	p.Due = time.Time{}
	var b strings.Builder
	picks := make([]string, len(p.Choices))
	for i, c := range p.Choices {
		fmt.Fprintf(&b, "%d. %s\n", i+1, c.Text)
		picks[i] = fmt.Sprintf("/pick %d", i+1)
	}
	b.WriteString(strings.Join(picks, " · "))
	if s.panelLiveLocked(p) {
		b.WriteString("\n(or the buttons on the story's first message)")
	}
	s.queue(addon.Op{Op: "post", Chat: chat, Text: b.String()})
	s.setPanelLocked(chat, p)
}

// armLocked sets chat's timer for p's next line or step, if one is due.
// s.mu is held.
func (s *server) armLocked(chat string, p *play) {
	s.stopLocked(chat)
	if s.stopped || p.Due.IsZero() || p.Open || p.Paused {
		return
	}
	d := max(p.Due.Sub(s.clock.Now()), 0)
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
		s.queue(addon.Op{Op: "post", Chat: chat, Text: line})
		next := time.Second
		if len(p.Lines) > 0 {
			next = s.pause(p.Lines[0])
		}
		p.Due = now.Add(next)
	case len(p.Choices) > 0:
		s.offerLocked(chat, p)
	case p.Delay > 0 && !p.Waiting:
		p.Waiting, p.Due = true, now.Add(s.scale(p.Delay))
		if !p.Due.Before(p.Active.Add(postWindow)) {
			s.queue(addon.Op{Op: "post", Chat: chat, Text: "(The story goes on in " + humanDuration(s.scale(p.Delay)) + ". If nobody here has used it since, send /story then to carry on.)"})
		}
	case p.Next != "":
		if err := s.enterLocked(p, p.Next); err != nil {
			s.log.Printf("story %s stopped: %v", p.Story, err)
			ch.Play = nil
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

// pauseFirst is the pause before a passage's first line.
func (s *server) pauseFirst(p *play) time.Duration {
	if len(p.Lines) > 0 {
		return s.pause(p.Lines[0])
	}
	return s.scale(time.Second)
}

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
	text := fmt.Sprintf("— The End: %s —\n%d of %d endings found. /story %s to play again.", p.Passage, found, len(all), p.Story)
	s.queue(addon.Op{Op: "post", Chat: chat, Text: text})
	s.closePanelLocked(chat, p)
	ch.Play = nil
	s.stopLocked(chat)
	s.log.Printf("story %s ended: %d of %d endings found", p.Story, found, len(all))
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
	s.mu.Unlock()
	s.save()
	if why != "" {
		return addon.Text(why), nil
	}
	return addon.Text("➜ " + text), nil
}

// press is a press of the panel's buttons: a choice, "where", or "list".
// Its answer is the toast the presser sees.
func (s *server) press(_ context.Context, c *addon.Context, raw json.RawMessage) (addon.Result, error) {
	var a addon.Press
	if err := addon.DecodeArgs(raw, &a); err != nil {
		return addon.Result{}, err
	}
	toast := func(t string) (addon.Result, error) { return addon.Result{Meta: &addon.ResultMeta{Toast: t}}, nil }
	if !fromChat(c) {
		return toast("That button works in a chat.")
	}
	switch {
	case a.Press == "where":
		return toast(s.where(c.Chat))
	case a.Press == "list":
		return toast("Send /story to see the stories.")
	case strings.HasPrefix(a.Press, "p"):
		stepStr, nStr, ok := strings.Cut(a.Press[1:], ".")
		step, err1 := strconv.Atoi(stepStr)
		n, err2 := strconv.Atoi(nStr)
		if !ok || err1 != nil || err2 != nil {
			return toast("That button is out of date.")
		}
		s.mu.Lock()
		text, why := s.chooseLocked(c, step, n, true)
		s.mu.Unlock()
		s.save()
		if why != "" {
			return toast(why)
		}
		return toast("➜ " + clamp(text, 150))
	}
	return toast("That button is out of date.")
}

// where is what the "Where am I?" button says.
func (s *server) where(chat string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	ch := s.chats[chat]
	if ch == nil || ch.Play == nil {
		return "No story is on. Send /story to see them."
	}
	p := ch.Play
	switch {
	case p.Paused:
		return "The story is paused: send /story to carry on."
	case p.Open:
		return "Your choice: the buttons, or /pick and a number."
	case p.Waiting:
		return "The story goes on in " + humanDuration(p.Due.Sub(s.clock.Now())) + "."
	}
	return "The story is going on by itself."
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
	case s.cfg.StarterOnly && c.Sender != p.Starter:
		return "", "Only whoever started this story can choose."
	}
	choice := p.Choices[n-1]
	now := s.clock.Now()
	p.Active = now
	if pressed { // /pick's answer shows the choice; a press's toast is the presser's alone
		text := "➜ " + choice.Text
		if p.Group {
			text = "{" + c.Sender + "} ➜ " + choice.Text
		}
		s.queue(addon.Op{Op: "post", Chat: c.Chat, Text: text})
	}
	if err := s.enterLocked(p, choice.Target); err != nil {
		s.log.Printf("story %s stopped: %v", p.Story, err)
		s.closePanelLocked(c.Chat, p)
		ch.Play = nil
		return "", "That story has a mistake in it, so it stopped."
	}
	s.setPanelLocked(c.Chat, p)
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
