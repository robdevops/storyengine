package main

import (
	"encoding/json"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/robdevops/signalbot/addon"
)

// signalbot lets an addon post in a chat at its addon block's rate: a
// bucket of tokens for each chat, refilled at per_minute and holding at
// most burst. It takes a token for each post (or reaction) it reads from
// the outbox, and drops a post that finds none, without a word to the
// addon. Typing, buttons, edit, delete and unwatch ops, and the answers to
// commands and presses, take none.
//
// So the engine keeps the same count for each chat, at STORY_RATE and
// STORY_BURST, and a post never goes to the outbox without a token. A
// story's next step waits for one (tick), its line typed meanwhile; a post
// made at once, by a press or a typed message, waits in the chat's held
// posts, in order, until one comes (flushLocked). Nothing is dropped, and
// with room to spare nothing changes.

// bucket is a chat's tokens, as signalbot counts them, as of At, and
// when it last filled up (zero: it has been full since it was made).
type bucket struct {
	Tokens float64   `json:"tokens"`
	At     time.Time `json:"at"`
	Full   time.Time `json:"full,omitzero"`
}

// heldOp is an op waiting for a token, in a chat's held posts: a post, or
// an op that names a held post. ID stands for a held post's ID until it
// goes to the outbox and has its own (heldPrefix).
type heldOp struct {
	Op  addon.Op  `json:"op"`
	ID  string    `json:"id,omitempty"`
	At  time.Time `json:"at"`            // when it was held
	Run int       `json:"run,omitempty"` // the play on then, if one was

	without *addon.Op // a post with a video, without it (postedVideoLocked)
}

// MarshalJSON leaves out h's video, too large to write with each change:
// after a restart its post goes without it, as in the outbox (save).
func (h heldOp) MarshalJSON() ([]byte, error) {
	type plain heldOp
	if h.Op.Video = nil; h.without != nil {
		h.Op.Text, h.Op.Images = h.without.Text, h.without.Images
	}
	return json.Marshal(plain(h))
}

// heldPrefix begins the ID a held post goes by until it is queued.
const heldPrefix = "held."

// readSlack is how much later than the one before the bot may read a
// post: a post waits for a token and this much more, so a post read late
// and the next read on time still find one.
const readSlack = time.Second

// holdFor is the longest a post is held, here and in the outbox
// (addon.Config.Keep): as long as the bot tries one while its network is
// down, so a long story loses no part of itself. One held longer, as over
// a long restart, is stale.
const holdFor = 24 * time.Hour

// counted reports whether signalbot takes a token for op.
func counted(op addon.Op) bool {
	return op.Op == "post" || op.Op == "react"
}

// inLine reports whether op, which names a post, keeps its place among the
// chat's posts: an edit, or a delete, whose post's reply keyboard goes
// with it, so the post with the next one goes first.
func inLine(op addon.Op) bool { return op.Op == draftEditOp || op.Op == deleteOp }

// every is the time signalbot takes to put back one token.
func (s *server) every() time.Duration { return time.Minute / time.Duration(s.cfg.Rate) }

// need is the tokens a post waits for: one, and readSlack's worth. With
// a burst smaller than that, the rest is time the bucket has been full
// (waitLocked).
func (s *server) need() float64 {
	return 1 + float64(readSlack)/float64(s.every())
}

// fillLocked is ch's bucket at now, refilled: a chat with none has a full
// one, as signalbot starts it. s.mu is held.
func (s *server) fillLocked(ch *chat, now time.Time) *bucket {
	burst := float64(s.cfg.Burst)
	if ch.Bucket == nil {
		ch.Bucket = &bucket{Tokens: burst, At: now}
	}
	b := ch.Bucket
	if now.After(b.At) {
		t := b.Tokens + float64(now.Sub(b.At))/float64(s.every())
		if t >= burst && b.Tokens < burst {
			b.Full = b.At.Add(time.Duration((burst - b.Tokens) * float64(s.every())))
		}
		b.Tokens, b.At = min(burst, t), now
	}
	return b
}

// waitLocked is how long from now until a post may go in ch with ahead
// posts held before it, each taking its token as it comes. s.mu is held.
func (s *server) waitLocked(ch *chat, now time.Time, ahead int) time.Duration {
	b := s.fillLocked(ch, now)
	have := b.Tokens
	if have >= float64(s.cfg.Burst) { // full: its time full counts too, up to readSlack
		have += float64(min(now.Sub(b.Full), readSlack)) / float64(s.every())
	}
	short := s.need() + float64(ahead) - have
	if short <= 1e-9 {
		return 0
	}
	return time.Duration(math.Ceil(short * float64(s.every())))
}

// heldPosts is how many of ch's held ops take a token.
func heldPosts(ch *chat) int {
	n := 0
	for _, h := range ch.Held {
		if counted(h.Op) {
			n++
		}
	}
	return n
}

// roomLocked is how long from now until chat's story may post: 0 if it
// may at once. Held posts that can go now go first. s.mu is held.
func (s *server) roomLocked(chat string, now time.Time) time.Duration {
	ch := s.chats[chat]
	if ch == nil {
		return 0
	}
	s.flushLocked(chat, ch, now)
	return s.waitLocked(ch, now, heldPosts(ch))
}

// gateLocked queues op, or holds it, and is its ID: a post goes now if
// the chat has a token for it and no post held before it, else it is
// held; an op naming a held post is held behind it, and an edit or delete
// behind any op held, so it keeps its place among the chat's posts as the bot
// keeps it. Other ops go at once. s.mu is held.
func (s *server) gateLocked(op addon.Op) string {
	ch := s.chats[op.Chat]
	names := strings.HasPrefix(op.Post, heldPrefix) || strings.HasPrefix(op.ReplyTo, heldPrefix)
	if ch != nil && inLine(op) && !names {
		s.flushLocked(op.Chat, ch, s.clock.Now())
		names = len(ch.Held) > 0
	}
	if ch == nil || !counted(op) && !names {
		return s.send(op)
	}
	now := s.clock.Now()
	s.flushLocked(op.Chat, ch, now)
	if len(ch.Held) == 0 && !names && s.waitLocked(ch, now, 0) == 0 {
		s.fillLocked(ch, now).Tokens--
		return s.send(op)
	}
	h := heldOp{Op: op, At: now}
	if ch.Play != nil {
		h.Run = ch.Play.Run
	}
	if counted(op) {
		ch.Holds++
		h.ID = heldPrefix + strconv.Itoa(ch.Holds)
	}
	ch.Held = append(ch.Held, h)
	s.armFlushLocked(op.Chat, ch, now)
	return h.ID
}

// flushLocked queues ch's held ops that can go by now, in order, each
// post as its token comes, and arms the timer for the next. One held past
// holdFor is dropped, as the outbox would drop it. s.mu is held.
func (s *server) flushLocked(chat string, ch *chat, now time.Time) {
	dropped := 0
	defer func() {
		if dropped > 0 {
			s.log.Printf("%d held posts dropped: held over %s", dropped, holdFor)
		}
	}()
	for len(ch.Held) > 0 {
		h := ch.Held[0]
		switch {
		case now.Sub(h.At) > holdFor:
			if counted(h.Op) {
				dropped++
			}
			s.renameLocked(ch, h.ID, "")
		case inLine(h.Op) && h.Op.Post == "": // its post was dropped
		case !counted(h.Op):
			s.send(h.Op)
		case s.waitLocked(ch, now, 0) > 0:
			s.armFlushLocked(chat, ch, now)
			return
		default:
			s.fillLocked(ch, now).Tokens--
			id := s.send(h.Op)
			if h.without != nil {
				s.postedVideoLocked(chat, id, *h.without)
			}
			s.renameLocked(ch, h.ID, id)
		}
		ch.Held = ch.Held[1:]
	}
	ch.Held = nil
	if t := s.flushers[chat]; t != nil {
		t.Stop()
		delete(s.flushers, chat)
	}
}

// armFlushLocked sets chat's timer for its next held post's token. s.mu
// is held.
func (s *server) armFlushLocked(chat string, ch *chat, now time.Time) {
	if t := s.flushers[chat]; t != nil {
		t.Stop()
	}
	if s.stopped {
		return
	}
	s.flushers[chat] = s.clock.AfterFunc(s.waitLocked(ch, now, 0), func() {
		s.mu.Lock()
		if ch := s.chats[chat]; ch != nil {
			s.flushLocked(chat, ch, s.clock.Now())
		}
		s.mu.Unlock()
		s.save()
	})
}

// renameLocked gives what names held post id in ch its ID in the outbox,
// now it has one; "" if it was dropped. s.mu is held.
func (s *server) renameLocked(ch *chat, id, to string) {
	if id == "" {
		return
	}
	swap := func(v *string) {
		if *v == id {
			*v = to
		}
	}
	if p := ch.Play; p != nil {
		swap(&p.AskPost)
		for _, d := range p.DraftPosts {
			swap(&d.Post)
		}
	}
	swap(&ch.Filler)
	for i := range ch.Spent {
		swap(&ch.Spent[i].Post)
	}
	swap(&ch.EndPost)
	swap(&ch.ListPost)
	for i := range ch.Asked {
		swap(&ch.Asked[i].Post)
	}
	for i := range ch.Swaps {
		swap(&ch.Swaps[i].Post)
	}
	for i := range ch.Held {
		swap(&ch.Held[i].Op.Post)
		swap(&ch.Held[i].Op.ReplyTo)
	}
	s.renameHandoffLocked(ch, id, to)
	if to == "" { // a buttons op naming it, still held, can't go; a reply to it goes as a post
		ch.Held = slices.DeleteFunc(ch.Held, func(h heldOp) bool { return h.Op.Op == "buttons" && h.Op.Post == "" })
	}
}

// dropRunLocked drops chat's held posts made in run, as the play stops or
// is played again: they belong to what is gone (a question asked
// again, say) and would come after the new play's first posts. s.mu is held.
func (s *server) dropRunLocked(chat string, run int) {
	ch := s.chats[chat]
	if ch == nil || run == 0 {
		return
	}
	var gone []string
	ch.Held = slices.DeleteFunc(ch.Held, func(h heldOp) bool {
		if h.Run == run && h.ID != "" {
			gone = append(gone, h.ID)
		}
		return h.Run == run
	})
	for _, id := range gone {
		s.renameLocked(ch, id, "")
	}
	s.flushLocked(chat, ch, s.clock.Now())
}

// spareLocked reports whether chat may post now with room left for one
// more post: for a pointer, which only points at what is there already,
// so is left out rather than held ahead of the story. s.mu is held.
func (s *server) spareLocked(chat string) bool {
	ch := s.chats[chat]
	if ch == nil {
		return true
	}
	now := s.clock.Now()
	s.flushLocked(chat, ch, now)
	return len(ch.Held) == 0 && s.waitLocked(ch, now, 1) == 0
}
