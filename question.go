package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/robdevops/signalbot/addon"
)

// Questions a DM gets ahead of a new play: askLanguageLocked's, where a
// story in several languages is named without one, and askTimerLocked's,
// once a chat, on disappearing messages. A reply answers, and play begins.

// questionFor is how long a question waits for its answer.
const questionFor = 5 * time.Minute

// startQuestion is a DM's question.
type startQuestion struct {
	Until time.Time `json:"until"`
	Watch string    `json:"watch"` // its own: a play's ends with the play

	// The language's: the stories' title, their ids and their languages.
	Title string   `json:"title,omitempty"`
	IDs   []string `json:"ids,omitempty"`
	Codes []string `json:"codes,omitempty"`

	// The timer's: the story that waits, and its language if one was asked for.
	Story string `json:"story,omitempty"`
	Lang  string `json:"lang,omitempty"`
}

// askLocked makes q ch's question, in place of any other. s.mu is held.
func (s *server) askLocked(chat string, ch *chat, q *startQuestion) {
	s.clearQuestionLocked(chat, ch)
	now := s.clock.Now()
	q.Until, q.Watch = now.Add(questionFor), "ask."+strconv.FormatInt(now.UnixNano(), 36)
	ch.Pending = q
}

// clearQuestionLocked drops ch's question, if one waits. s.mu is held.
func (s *server) clearQuestionLocked(chat string, ch *chat) {
	if q := ch.Pending; q != nil {
		ch.Pending = nil
		if s.clock.Now().Before(q.Until) {
			s.queue(addon.Op{Op: "unwatch", Chat: chat, Watch: q.Watch})
		}
	}
}

// watching is res asking for the watch chat needs now: its question's
// until it lapses, else its play's, if either is on. It takes s.mu.
func (s *server) watching(chat string, res addon.Result) addon.Result {
	s.mu.Lock()
	id, until := s.watchLocked(chat), time.Time{}
	if ch := s.chats[chat]; ch != nil && ch.Pending != nil && s.clock.Now().Before(ch.Pending.Until) {
		id, until = ch.Pending.Watch, ch.Pending.Until
	}
	s.mu.Unlock()
	res = s.renew(id, res)
	if !until.IsZero() && res.Meta != nil && res.Meta.Watch != nil {
		res.Meta.Watch.Until = until.Format(time.RFC3339)
	}
	return res
}

// questionLocked answers ch's question with text, a message, and reports
// whether it took it: with a story on, one that is no language code is
// the story's. s.mu is held.
func (s *server) questionLocked(c *addon.Context, ch *chat, text string) bool {
	q := ch.Pending
	switch {
	case q == nil:
		return false
	case !s.clock.Now().Before(q.Until):
		ch.Pending = nil
		return false
	case q.Story != "":
		s.answerTimerLocked(c, ch, text)
	case ch.Play == nil || q.code(text) >= 0:
		s.chooseLanguageLocked(c, ch, text)
	default:
		return false
	}
	return true
}

// beginLocked starts story id in c's chat, setting its language to code
// if that isn't "", and is the notice that says so, or why it can't.
// s.mu is held.
func (s *server) beginLocked(c *addon.Context, ch *chat, id, code string) string {
	if s.stories[id] == nil {
		return "That story is gone. Send /story to see them."
	}
	if why := s.openLocked(c, ch, id); why != "" {
		return why
	}
	if code != "" && code != ch.Lang {
		ch.Lang = code
		s.relistLocked(c, ch)
		s.log.Printf("chat language set")
	}
	s.goLocked(c, ch.Play)
	return playNotice("Starting", s.stories[id].Title)
}

// code is the place of the language text names among q's, or -1.
func (q *startQuestion) code(text string) int {
	return slices.Index(q.Codes, strings.ToLower(strings.TrimSpace(text)))
}

func (q *startQuestion) prompt() string {
	codes := slices.Sorted(slices.Values(q.Codes))
	example := codes[0]
	if slices.Contains(codes, "en") {
		example = "en"
	}
	return fmt.Sprintf("Which language for %s? Reply with a code (%s), for example %s.", q.Title, strings.Join(codes, ", "), example)
}

// askLanguageLocked asks which of e's languages to start, and is the
// question, or, where the bot takes no reply watch, how to name one.
// s.mu is held.
func (s *server) askLanguageLocked(chat string, ch *chat, e entry) string {
	if !s.srv.WatchReplies() {
		return fmt.Sprintf("%s is in: %s. Add one: /story %s %s", e.title, strings.Join(e.codes, ", "), e.title, e.codes[0])
	}
	q := &startQuestion{Title: e.title, IDs: e.ids, Codes: e.codes}
	s.askLocked(chat, ch, q)
	return q.prompt()
}

// Watch calls deliver posts through the outbox, not the tool's text.
func (s *server) chooseLanguageLocked(c *addon.Context, ch *chat, text string) {
	q := ch.Pending
	i := q.code(text)
	if i < 0 {
		s.queueLoud(addon.Op{Op: "post", Chat: c.Chat, Text: q.prompt()})
		return
	}
	s.clearQuestionLocked(c.Chat, ch)
	if id := q.IDs[i]; s.asksTimerLocked(c, ch, id) {
		s.queueLoud(s.askTimerLocked(c, ch, id, q.Codes[i]))
	} else {
		s.queueLoud(addon.Op{Op: "post", Chat: c.Chat, Text: s.beginLocked(c, ch, id, q.Codes[i])})
	}
}

// chatTimer is the disappearing-messages timer the question turns on.
const chatTimer = 7 * 24 * time.Hour

// timerAsk is the timer question. Its answers are lettered as a story's
// choices are, so it is practice for them.
var timerAsk = "Do you want to enable disappearing messages?\n\na. " + asReply("Yes, after 1 week") + "\nb. " + asReply("No")

// asksTimerLocked reports whether starting story id in c's chat asks
// first whether to turn on its disappearing messages: once a chat, for a
// story not on there, where the bot can turn them on, unless it says they
// are on. s.mu is held.
func (s *server) asksTimerLocked(c *addon.Context, ch *chat, id string) bool {
	return c.SetTimer && !c.Group && !ch.TimerAsked && s.srv.WatchReplies() &&
		(c.Timer == nil || *c.Timer == 0) && (ch.Play == nil || ch.Play.Story != id)
}

// askTimerLocked makes the timer question ch's, holding story id, and its
// language code, until the answer, and is its post. s.mu is held.
func (s *server) askTimerLocked(c *addon.Context, ch *chat, id, code string) addon.Op {
	s.askLocked(c.Chat, ch, &startQuestion{Story: id, Lang: code})
	return addon.Op{Op: "post", Chat: c.Chat, Text: timerAsk}
}

// timerAnswer is the answer text gives the timer question: 1 for yes, 2
// for no, by a letter as for a story's choice or by the word, in any case,
// whatever punctuation is around it; 0 if it is neither.
func timerAnswer(text string) int {
	t := strings.ToLower(strings.TrimFunc(text, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }))
	switch t {
	case "yes", "y":
		return 1
	case "no", "n":
		return 2
	}
	return choiceOf(t, 2, nil)
}

// answerTimerLocked takes text as the timer question's answer, and starts
// the story that waited. One that is neither yes nor no sets nothing, and
// the next story asks. s.mu is held.
func (s *server) answerTimerLocked(c *addon.Context, ch *chat, text string) {
	q, n := ch.Pending, timerAnswer(text)
	s.clearQuestionLocked(c.Chat, ch)
	ch.TimerAsked = n > 0
	if n == 1 && (c.Timer == nil || *c.Timer == 0) {
		s.queue(addon.Op{Op: "timer", Chat: c.Chat, Timer: int64(chatTimer / time.Second)})
	}
	s.queueLoud(addon.Op{Op: "post", Chat: c.Chat, Text: s.beginLocked(c, ch, q.Story, q.Lang)})
}
