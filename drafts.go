package main

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/story"
)

// waitMarks bracket a kept line's authored pause (story.Result's
// Waits), inside its beat and outside its other marks: each span "t"
// (typing) or "i" (idle) with its milliseconds, comma separated.
const waitMark = "\x17"

// systemMark starts the text of the app's own line (story.Result's
// System), after any other mark: shown in italics, typed by nobody.
const systemMark = "\x18"

// draftMark starts a line that posts a message and edits it later
// (story.Result's Drafts), as its whole text: the message's handle, then
// draftSent or draftLeft for its last state or "" for one edited again,
// then the text as posted, each after a draftMark.
const draftMark = "\x19"

const (
	draftSent = "s"
	draftLeft = "l"
)

// draftEditOp is the outbox's op that edits a post sent before (its Post,
// in Chat) to Text: signalbot's add-on edit op, which a bot takes when it
// says so (Server.Edits). It isn't counted against the rate (rate.go),
// and keeps its place among the posts in its chat.
const draftEditOp = "edit"

// errNoDrafts is why a story with drafts can't play in a chat: its
// network can't edit the bot's posts or show struck-through text.
var errNoDrafts = errors.New("the chat's network can't edit posts or strike text through, which the story's drafts need")

// cantDraft is the reader's answer then.
const cantDraft = "That story can't be played here: it edits its messages as they are typed, striking words through, and this chat can't show that."

// editCaps is what a chat can do with a story's drafts, as the bot said
// in the context of the call that started its play: the edits allowed
// per message (the bot's own limit where the network has none; 0, in a
// play saved before, for no limit), and the time after posting during which
// edits are allowed (0: no limit).
type editCaps struct {
	Limit  int           `json:"limit,omitempty"`
	Window time.Duration `json:"window,omitempty"`
}

// editMargin is how long before its message's edit window ends a draft
// is no longer edited into it, but posted as a message of its own: an
// edit op can sit in the outbox for a bit before the bot reads it.
const editMargin = time.Minute

// draftsIn is what c's chat can do with drafts: nil if it can't play them,
// because the bot takes no edit ops (an older one), or the chat's network
// can't edit its posts or show struck-through text.
func (s *server) draftsIn(c *addon.Context) *editCaps {
	if c == nil || s.srv == nil || !s.srv.Edits() || !c.Edit || !slices.Contains(c.Styles, addon.StyleStrike) {
		return nil
	}
	limit := c.EditLimit
	if limit <= 0 { // no limit of the network's: the bot's own, unsaid
		limit = botEditLimit
	}
	return &editCaps{Limit: limit, Window: time.Duration(max(c.EditWindow, 0)) * time.Second}
}

// botEditLimit is how many times signalbot edits one message where its
// network has no limit (Context.EditLimit 0): it drops any edit past
// that without a word, so a draft past it is posted as a message of its
// own instead.
const botEditLimit = 100

// draftPost is a draft's message as posted, still being edited: the post
// op's ID, when it was queued, and how many times it has been edited.
type draftPost struct {
	Post  string    `json:"post"`
	At    time.Time `json:"at"`
	Edits int       `json:"edits,omitempty"`
}

// editable reports whether caps' limits allow one more edit of d's
// message at now.
func (caps *editCaps) editable(d *draftPost, now time.Time) bool {
	switch {
	case d == nil || d.Post == "":
		return false
	case caps.Limit > 0 && d.Edits >= caps.Limit:
		return false
	case caps.Window > 0 && now.Sub(d.At) >= caps.Window-editMargin:
		return false
	}
	return true
}

// spansText is spans as a line keeps them between waitMarks.
func spansText(spans []story.Span) string {
	parts := make([]string, len(spans))
	for i, sp := range spans {
		k := "i"
		if sp.Typing {
			k = "t"
		}
		parts[i] = k + strconv.FormatInt(max(sp.D, 0).Milliseconds(), 10)
	}
	return strings.Join(parts, ",")
}

// lineWaits is line, a line as a play keeps it with its beat taken off,
// without its authored wait, and that wait; ok is false if it has none.
func lineWaits(line string) (rest string, spans []story.Span, ok bool) {
	body, found := strings.CutPrefix(line, waitMark)
	if !found {
		return line, nil, false
	}
	list, after, found := strings.Cut(body, waitMark)
	if !found {
		return line, nil, false
	}
	for _, part := range strings.Split(list, ",") {
		if len(part) < 2 || part[0] != 't' && part[0] != 'i' {
			continue
		}
		n, err := strconv.ParseInt(part[1:], 10, 64)
		if err != nil || n < 0 {
			continue
		}
		spans = append(spans, story.Span{D: min(time.Duration(n)*time.Millisecond, maxBeat), Typing: part[0] == 't'})
	}
	return after, spans, true
}

// lineUnpaced is line, as a play keeps it, without its beat and its
// authored wait.
func lineUnpaced(line string) string {
	line, _ = lineBeat(line)
	line, _, _ = lineWaits(line)
	return line
}

// authoredWait is the wait before a line and how much of its end shows
// "typing…", by its authored spans: in fast mode a wait over fastLine
// is scaled down to it, its typing with it; then by STORY_SPEED.
func (s *server) authoredWait(fast bool, spans []story.Span) (wait, typing time.Duration) {
	wait, typing = story.SpansWait(spans)
	if fast && wait > fastLine {
		typing = time.Duration(float64(typing) * float64(fastLine) / float64(wait))
		wait = fastLine
	}
	if typing > 0 {
		typing = min(s.scale(typing), s.scale(wait))
	}
	return s.scale(wait), typing
}

// lineSystem is a line's text, as lineParts gives it, without its
// system mark, and whether it is the app's own (systemMark).
func lineSystem(text string) (string, bool) {
	return strings.CutPrefix(text, systemMark)
}

// draftText is d as posted: its prefix in bold, then its spans, each
// struck one in "~~", its spaces outside them. A sent one is the reader's
// line as any other (outboundLine): its prefix, or "You", in bold, then
// its text.
func draftText(d story.Draft) string {
	var b strings.Builder
	if d.Sent {
		who := d.Prefix
		if who == "" {
			who = "You"
		}
		b.WriteString("**" + who + "**: ")
		writeSpans(&b, d.Spans)
		return b.String()
	}
	if d.Prefix != "" {
		b.WriteString("**" + d.Prefix + ":** ")
	}
	writeSpans(&b, d.Spans)
	return b.String()
}

// writeSpans writes spans to b, each struck one in "~~", its spaces
// outside them.
func writeSpans(b *strings.Builder, spans []story.TextSpan) {
	for _, sp := range spans {
		if sp.Kind != story.SpanStruck {
			b.WriteString(sp.Text)
			continue
		}
		core := strings.TrimSpace(sp.Text)
		if core == "" {
			b.WriteString(sp.Text)
			continue
		}
		lead := sp.Text[:strings.Index(sp.Text, core)]
		b.WriteString(lead + "~~" + core + "~~" + sp.Text[len(lead)+len(core):])
	}
}

// draftLine is d as a play keeps it (draftMark).
func draftLine(d story.Draft) string {
	flag := ""
	switch {
	case d.Sent:
		flag = draftSent
	case d.Left:
		flag = draftLeft
	}
	return draftMark + strings.ReplaceAll(d.Message, draftMark, "") + draftMark + flag + draftMark + draftText(d)
}

// lineDraft is line's draft, as a play keeps it: its message's handle,
// its flag and its text as posted; ok is false if it isn't a draft. A
// speaker's or the player's mark (playLines adds neither to a draft) is
// passed over.
func lineDraft(line string) (handle, flag, text string, ok bool) {
	body, _, _ := lineParts(line)
	body, _ = lineVoice(body)
	body, _ = linePlayer(body)
	rest, found := strings.CutPrefix(body, draftMark)
	if !found {
		return "", "", "", false
	}
	handle, rest, found = strings.Cut(rest, draftMark)
	if !found {
		return "", "", "", false
	}
	flag, text, found = strings.Cut(rest, draftMark)
	if !found {
		return "", "", "", false
	}
	return handle, flag, text, true
}

// draftLocked posts p's draft line, or edits the post its message
// started; false if chat can't, and nothing is posted. One its message
// can't take, past the chat's edit limit or window, is posted as a
// message of its own, which later drafts of the message edit. s.mu is
// held.
func (s *server) draftLocked(chat string, p *play, line string) bool {
	if p.Edits == nil || s.srv == nil || !s.srv.Edits() {
		return false
	}
	handle, flag, text, _ := lineDraft(line)
	now := s.clock.Now()
	// A post that changes the reply keyboard can't be edited, so one to be
	// edited leaves the keys for the next post.
	keyboard := p.Keyboard
	p.Keyboard = keyboard && flag != ""
	defer func() { p.Keyboard = keyboard }()
	if d := p.DraftPosts[handle]; p.Edits.editable(d, now) {
		s.queue(addon.Op{Op: draftEditOp, Chat: chat, Post: d.Post, Text: text})
		d.Edits++
	} else if id := s.postLocked(p, addon.Op{Op: "post", Chat: chat, Text: text}); id != "" && flag == "" {
		if p.DraftPosts == nil {
			p.DraftPosts = map[string]*draftPost{}
		}
		p.DraftPosts[handle] = &draftPost{Post: id, At: now}
	} else {
		delete(p.DraftPosts, handle)
	}
	if flag != "" {
		delete(p.DraftPosts, handle)
	}
	if flag == draftSent && text != "" {
		p.Said = append(p.Said, plain(text))[max(len(p.Said)+1-maxSaid, 0):]
	}
	return true
}

// editsNext reports whether p's next line edits a draft's message, which
// takes no token (rate.go).
func (p *play) editsNext(now time.Time) bool {
	if len(p.Lines) == 0 || p.Edits == nil {
		return false
	}
	handle, _, _, ok := lineDraft(p.Lines[0])
	return ok && p.Edits.editable(p.DraftPosts[handle], now)
}
