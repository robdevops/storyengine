package main

import (
	"maps"
	"strings"
	"time"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/story"
)

// afterEnd is what a story's StoryAfterEnd has still to post in a chat
// after its ending, as its app's reminders to play again: each post when
// it is due, from the ending. Playing again cancels them, as in the app.
type afterEnd struct {
	Story string `json:"story"`
	Run   int    `json:"run"` // the run that ended
	// Active is the chat's last use: the posting window runs from it.
	Active time.Time `json:"active"`
	// Ended is when the story ended, zero in a save from before it was
	// kept.
	Ended time.Time `json:"ended,omitzero"`
	// Last is when the last of them was posted, zero for none yet.
	Last  time.Time   `json:"last,omitzero"`
	Posts []laterPost `json:"posts"`
}

// laterPost is a post after an ending: its text and when it is due, as
// the story has it, before the night and the posting window move it.
type laterPost struct {
	At   time.Time `json:"at"`
	Text string    `json:"text"`
}

// The night, in the bot's time zone: a post after an ending due from
// nightStart till nightEnd waits till nightEnd. The chat's people may be
// asleep, where the app's notifications would only wait on the phone.
const (
	nightStart = 22
	nightEnd   = 8
)

// dayTime is t, or, at night, the morning after.
func (s *server) dayTime(t time.Time) time.Time {
	lt := t.In(s.loc)
	switch h := lt.Hour(); {
	case h >= nightStart:
		lt = lt.AddDate(0, 0, 1)
	case h >= nightEnd:
		return t
	}
	return time.Date(lt.Year(), lt.Month(), lt.Day(), nightEnd, 0, 0, 0, s.loc)
}

// dayBefore is t, or, at night, remindMargin before it began.
func (s *server) dayBefore(t time.Time) time.Time {
	lt := t.In(s.loc)
	switch h := lt.Hour(); {
	case h < nightEnd:
		lt = lt.AddDate(0, 0, -1)
	case h < nightStart:
		return t
	}
	return time.Date(lt.Year(), lt.Month(), lt.Day(), nightStart, 0, 0, 0, s.loc).Add(-remindMargin)
}

// laterAt is when a's next post is to be posted, or zero if none is to
// come: when it is due, or at night the morning after. Past the posting
// window, it is posted remindMargin before the window's end instead, or
// before the night if that is at night, if that is at least remindFirst
// after the one before, or after the ending for the first; else neither
// it nor any after it is posted, as for the reminders of a question.
func (s *server) laterAt(a *afterEnd) time.Time {
	if a == nil || len(a.Posts) == 0 {
		return time.Time{}
	}
	end := a.Active.Add(postWindow)
	at := s.dayTime(a.Posts[0].At)
	if !at.Before(end) {
		at = s.dayBefore(end.Add(-remindMargin))
		prev := a.Last
		if prev.IsZero() {
			prev = a.Ended // the ending's own post
		}
		if !prev.IsZero() && at.Sub(prev) < remindFirst {
			return time.Time{}
		}
	}
	if !at.Before(end) {
		return time.Time{}
	}
	return at
}

// afterEndLocked keeps p's story's posts after its ending, which p has
// just reached in chat, rendered with p's variables as it ends, and arms
// the timer for the first. s.mu is held.
func (s *server) afterEndLocked(chat string, ch *chat, p *play) {
	st := s.stories[p.Story]
	ch.After = nil
	if st == nil || len(st.AfterEnd) == 0 {
		return
	}
	now := s.clock.Now()
	a := &afterEnd{Story: p.Story, Run: p.Run, Active: p.Active, Ended: now}
	for _, l := range st.AfterEnd {
		r, err := st.RenderWith(l.Passage, maps.Clone(p.Vars), p.Visits, story.Vars{"speaker": p.Speaker})
		if text := strings.TrimSpace(strings.Join(r.Lines, "\n")); err == nil && text != "" {
			a.Posts = append(a.Posts, laterPost{At: now.Add(l.After), Text: text})
		}
	}
	if len(a.Posts) > 0 {
		ch.After = a
		s.armAfterLocked(chat, ch)
	}
}

// armAfterLocked sets chat's timer for its next post after an ending, if
// one is to come, and drops them if none is. It is the chat's timer while
// no story is on there. s.mu is held.
func (s *server) armAfterLocked(chat string, ch *chat) {
	s.stopLocked(chat)
	if ch.Play != nil || ch.After == nil {
		return
	}
	at := s.laterAt(ch.After)
	if at.IsZero() {
		ch.After = nil
		return
	}
	if s.stopped {
		return
	}
	s.timers[chat] = s.clock.AfterFunc(max(at.Sub(s.clock.Now()), 0), func() { s.later(chat) })
}

// later posts chat's next post after an ending, if it is due, notifying,
// and arms the timer for the one after. Any other that came due
// meanwhile, as when the engine was down, is skipped: one post, not
// two at once.
func (s *server) later(chat string) {
	s.mu.Lock()
	ch := s.chats[chat]
	if ch == nil || ch.Play != nil || ch.After == nil {
		s.mu.Unlock()
		return
	}
	a, now := ch.After, s.clock.Now()
	at := s.laterAt(a)
	if !at.IsZero() && now.Before(at) { // re-armed meanwhile
		s.armAfterLocked(chat, ch)
		s.mu.Unlock()
		return
	}
	delete(s.timers, chat)
	if !at.IsZero() && now.Before(a.Active.Add(postWindow)) {
		text := a.Posts[0].Text
		a.Posts, a.Last = a.Posts[1:], now
		for at := s.laterAt(a); !at.IsZero() && !now.Before(at); at = s.laterAt(a) {
			a.Posts = a.Posts[1:]
		}
		s.queueLoud(addon.Op{Op: "post", Chat: chat, Text: styled(text)})
		s.log.Printf("story %s: a post after its ending, %d to come", a.Story, len(a.Posts))
	} else {
		a.Posts = nil // the bot would refuse a post now
	}
	s.armAfterLocked(chat, ch)
	s.mu.Unlock()
	s.save()
}

// usedLocked renews the posting window of chat's posts after an ending,
// as the chat has just used the engine. s.mu is held.
func (s *server) usedLocked(chat string, ch *chat) {
	if ch != nil && ch.Play == nil && ch.After != nil {
		ch.After.Active = s.clock.Now()
		s.armAfterLocked(chat, ch)
	}
}
