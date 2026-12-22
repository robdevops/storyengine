package main

import (
	"errors"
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
// in Chat) to Text. signalbot's add-on protocol has none yet (#47 S1):
// draftCapable says where it has. It is counted (rate.go) as a post, as
// on Signal an edit is a new message: held behind posts held before it,
// and taking a token. If S1 rates edits otherwise, counted follows it.
const draftEditOp = "edit"

// draftCapable is what a bot offers once its add-on protocol can say,
// per network, whether it edits an addon's sent posts (draftEditOp) and
// shows "~~struck~~" text as struck through. The signalbot of today has
// neither, so it isn't one: a story with drafts plays nowhere (canDraft).
type draftCapable interface {
	CanEdit(network string) bool
	CanStrike(network string) bool
}

// errNoDrafts is why a story with drafts can't play in a chat: its
// network can't edit the bot's posts or show struck-through text.
var errNoDrafts = errors.New("the chat's network can't edit posts or strike text through, which the story's drafts need")

// cantDraft is the reader's answer then.
const cantDraft = "That story can't be played here: it edits its messages as they are typed, striking words through, and this chat can't show that."

// canDraft reports whether network can play drafts: edit posts and
// strike text through.
func (s *server) canDraft(network string) bool {
	if s.draftCaps != nil {
		return s.draftCaps(network)
	}
	d, ok := any(s.srv).(draftCapable)
	return ok && d.CanEdit(network) && d.CanStrike(network)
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
// its text as a reply (asReply).
func draftText(d story.Draft) string {
	var b strings.Builder
	if d.Sent {
		who := d.Prefix
		if who == "" {
			who = "You"
		}
		b.WriteString("**" + who + "**: ")
		var t strings.Builder
		writeSpans(&t, d.Spans)
		b.WriteString(asReply(t.String()))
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
// started; false if chat's network can't, and nothing is posted. s.mu
// is held.
func (s *server) draftLocked(chat string, p *play, line string) bool {
	if !s.canDraft(p.Network) {
		return false
	}
	handle, flag, text, _ := lineDraft(line)
	if id := p.Drafts[handle]; id != "" {
		s.queue(addon.Op{Op: draftEditOp, Chat: chat, Post: id, Text: text})
	} else if id = s.postLocked(p, addon.Op{Op: "post", Chat: chat, Text: text}); id != "" && flag == "" {
		if p.Drafts == nil {
			p.Drafts = map[string]string{}
		}
		p.Drafts[handle] = id
	}
	if flag != "" {
		delete(p.Drafts, handle)
	}
	if flag == draftSent && text != "" {
		p.Said = append(p.Said, plain(text))[max(len(p.Said)+1-maxSaid, 0):]
	}
	return true
}
