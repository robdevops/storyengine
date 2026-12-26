package main

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/robdevops/signalbot/addon"
)

// A story never plays in a group. There, /story and starting a story go
// on in the sender's DM: the list, or the story started or picked up
// again, is posted there, with a report (dmTool), and the group gets a
// reaction once the report says it went, or, if it didn't, how to open a
// DM. Other story commands, and presses of a group's old buttons, get no
// answer there, or "out of date".

// The answers a group /story can have, when it can't go on in a DM: the
// bot doesn't offer it (an older bot, or its addon block without
// dm_from_groups), or it can't DM the sender at all.
const (
	noDMText   = "Stories play in a DM: send me /story there."
	cantDMText = "Stories play in a DM, and I can't open one with you: ask the bot's admin."
	outOfDate  = "That button is out of date."
)

// handoffDedupe is how long a second group /story asking the same of the
// same DM is taken as a double tap, and handoffLife how long a handoff
// waits for its report.
const (
	handoffDedupe = time.Minute
	handoffLife   = 15 * time.Minute
)

// handoff is a group's /story gone on to the sender's DM, until its
// post's report comes (dmReport). In memory only: a report is lost on a
// restart of either side anyway.
type handoff struct {
	Group   string    // c_…, the group
	Ref     string    // r_…, the command, for the reaction; "" for a press
	Sender  string    // u_…, in the group, for the fallback's name
	DM      string    // c_…, the DM
	Link    string    // the context's DMLink
	Network string    // the chat's network
	Buttons bool      // the DM shows buttons (goLocked)
	Run     int       // the DM's play started or resumed; 0 for a list
	Started bool      // Run was started by this handoff (so is paused until the report), not resumed
	Fresh   bool      // the DM's chat entry was made by this handoff
	Key     string    // what was asked, for the dedupe: the lower-cased arg, or the pressed story's id
	At      time.Time // when the command came
	Held    string    // the post's held ID (heldPrefix), until it is queued
}

// handsOff reports whether a group /story can go on in the sender's DM:
// the bot offers DMs from groups and reports, and gave this sender a DM.
func (s *server) handsOff(c *addon.Context) bool {
	return s.srv.DMFromGroups() && s.srv.Reports() && validID(c.DM, "c_")
}

// notHandedOff is the answer to a group /story that can't go on in a DM
// (handsOff).
func (s *server) notHandedOff() addon.Result {
	if !s.srv.DMFromGroups() || !s.srv.Reports() {
		return addon.Text(noDMText)
	}
	return addon.Text(cantDMText)
}

// groupStory is /story in a group: a story never plays there. The list,
// or the story started or picked up again, goes to the sender's DM as a
// post with a report (handOff); the group gets only a reaction, once the
// report says it went (dmReport), or how to open a DM. /story list is
// /story's list; the other /story commands, status among them unless a
// story is called that, get no answer there. name is /story's text, arg the same lower-cased; reset is whether it asks to
// reset a story.
func (s *server) groupStory(c *addon.Context, name, arg string, reset bool) addon.Result {
	if reset || arg != "list" && subcommand(arg) {
		return addon.Result{}
	}
	if arg == ifStatusCommand {
		s.mu.Lock()
		dm := s.chats[c.DM]
		if dm == nil {
			dm = &chat{}
		}
		asked := s.statusAskedLocked(dm, name, arg)
		s.mu.Unlock()
		if asked {
			return addon.Result{}
		}
	}
	if !s.handsOff(c) {
		return s.notHandedOff()
	}
	return s.handOff(c, c.Ref, arg, func(ch *chat) (string, string, string) {
		switch {
		case arg == "" && ch.Play != nil:
			return ch.Play.Story, "", ""
		case arg == "" || arg == "list":
			return "", "", ""
		}
		id, code, why := s.resolveLocked(ch, name)
		if id == "" && why == "" {
			why = "There's no story called " + clamp(unquote(name), 40) + "."
		}
		if why != "" {
			return "", "", why + " "
		}
		// Named in a group without a language, a story not on in the DM
		// starts in English there.
		if e, ok := langChoice(s.entriesLocked(), id); ok && code == "" && (ch.Play == nil || ch.Play.Story != id) &&
			s.stories[strings.ToLower(unquote(name))] == nil {
			if i := slices.Index(e.codes, "en"); i >= 0 {
				id = e.ids[i]
			}
		}
		return id, code, ""
	})
}

// pressInGroup is a press of a button in a group: a story in an old
// list there goes on in the presser's DM, as /story with its id does,
// with no reaction, which would land on the bot's own list. Any other
// button there is out of date.
func (s *server) pressInGroup(c *addon.Context, data string) addon.Result {
	id, plain := strings.CutPrefix(data, storyPress)
	if !plain {
		var ok bool
		if id, ok = strings.CutPrefix(data, groupPress); !ok {
			return addon.Text(outOfDate)
		}
	}
	if !s.handsOff(c) {
		return s.notHandedOff()
	}
	return s.handOff(c, "", id, func(ch *chat) (string, string, string) {
		if e, ok := groupOf(s.entriesLocked(), id); !plain && ok {
			return variantOf(ch, e), "", ""
		}
		if s.stories[id] == nil {
			return "", "", "That story is gone. "
		}
		return id, "", ""
	})
}

// dmContext is c, a group's context, as if from its sender's DM: on the
// same network, so what it can edit and show is the group's, and with
// the names it gives.
func dmContext(c *addon.Context) *addon.Context {
	return &addon.Context{Chat: c.DM, Sender: c.Sender, Name: c.Name, Handle: c.Handle, Buttons: c.Buttons, MaxButtons: c.MaxButtons, ButtonRows: c.ButtonRows, Network: c.Network, Sent: c.Sent,
		MaxImages: c.MaxImages, EditVideo: c.EditVideo, EditImages: c.EditImages, Edit: c.Edit, EditLimit: c.EditLimit, EditWindow: c.EditWindow, Styles: c.Styles, SetTimer: c.SetTimer}
}

// handOff goes on with a group's /story, or press, in the sender's DM:
// pick names, for the DM's chat, the story to start or resume there and
// the language asked for, or, with no story, the list, after lead. Its
// post goes to the DM with a report; a story started there waits for it
// (dmReport), as does the answer to the question asked before one starts
// (askTimerLocked). The same asked again of the same DM, by key, within
// handoffDedupe, is a double tap: nothing more. ref is the command, for
// the reaction; "" for none. The answer is empty, or why nothing could
// be posted.
func (s *server) handOff(c *addon.Context, ref, key string, pick func(*chat) (id, code, lead string)) addon.Result {
	now := s.clock.Now()
	s.mu.Lock()
	for k, h := range s.handoffs {
		if now.Sub(h.At) >= handoffLife {
			delete(s.handoffs, k)
		}
	}
	for _, h := range s.handoffs {
		if h.DM == c.DM && h.Key == key && now.Sub(h.At) < handoffDedupe {
			s.mu.Unlock()
			return addon.Result{}
		}
	}
	fresh := s.chats[c.DM] == nil
	ch := s.chatLocked(c.DM)
	if ch == nil {
		s.mu.Unlock()
		return addon.Text(statusLine("The story engine is full. Try again later."))
	}
	s.usedLocked(c.DM, ch)
	dc := dmContext(c)
	h := &handoff{Group: c.Chat, Ref: ref, Sender: c.Sender, DM: c.DM, Link: c.DMLink, Network: cmp.Or(c.Network, s.srv.Network()),
		Buttons: c.Buttons, Fresh: fresh, Key: key, At: now}
	id, code, lead := pick(ch)
	// A story to start is made here but becomes the DM's only once its
	// post is queued: if the outbox refuses that, the DM is as it was.
	var op addon.Op
	var p *play
	waits := id != "" && s.asksTimerLocked(dc, ch, id)
	if waits {
		op = s.askTimerLocked(dc, ch, id, code)
	} else if id != "" {
		verb := "Resuming" // the story on there, picked up again; "Starting" for a new one
		if ch.Play == nil || ch.Play.Story != id {
			verb = "Starting"
			var err error
			if p, err = s.newPlayLocked(dc, id, nil, nil); err != nil {
				s.log.Printf("story %s can't start: %s", id, errKind(err))
				id, lead = "", cantPlayFor(err)+" "
			}
		}
		if id != "" {
			op = addon.Op{Op: "post", Text: playNotice(verb, s.stories[id].Title)}
		}
	}
	flags := false
	if id == "" && !waits {
		op, flags = s.listOpLocked(dc, ch, lead)
	}
	op.Chat, op.Report = c.DM, dmTool
	posted := s.queueLoud(op) // loud: it may be the first message there
	if posted == "" {
		if waits {
			ch.Pending = nil
		}
		if fresh { // nothing went there: nothing kept
			delete(s.chats, c.DM)
		}
		s.mu.Unlock()
		s.save()
		return addon.Text(statusLine("That couldn't be sent. Try again later."))
	}
	if id != "" && !waits {
		if p != nil {
			if strings.HasPrefix(posted, heldPrefix) { // held, it goes with the new play's run, not the one it replaces
				for i := range ch.Held {
					if ch.Held[i].ID == posted {
						ch.Held[i].Run = ch.Run + 1
					}
				}
			}
			old := ch.Play
			s.installLocked(dc, ch, p)
			if old != nil {
				s.markLocked(c.DM, old, "■ Stopped")
			}
			s.log.Printf("story %s started", id)
			// Nothing goes to the DM before the report says the post went.
			p.Paused, h.Started = true, true
			s.stopLocked(c.DM)
		}
		if code != "" && code != ch.Lang {
			ch.Lang = code
			s.relistLocked(dc, ch)
			s.log.Printf("chat language set")
		}
		h.Run = ch.Play.Run
	}
	if flags {
		ch.ListPost, ch.Lists = posted, ch.Lists+1
	}
	k := posted
	if strings.HasPrefix(posted, heldPrefix) {
		h.Held, k = posted, c.DM+" "+posted
	}
	s.handoffs[k] = h
	s.mu.Unlock()
	s.save()
	kind := "list"
	if id != "" {
		kind = "story"
	}
	s.log.Printf("story went to a DM (%s)", kind)
	return addon.Result{}
}

// renameHandoffLocked gives the handoff of held post id in ch its ID in
// the outbox, now it has one; "" drops it, as its post was (held past
// holdFor, its run dropped, or refused). Its group hears nothing more,
// as for a report lost, and a story it started waits in the DM for
// /story there. Its chat entry is never one it made: a new entry has a
// full bucket, so its first post goes at once. s.mu is held.
func (s *server) renameHandoffLocked(ch *chat, id, to string) {
	if !strings.HasPrefix(id, heldPrefix) {
		return
	}
	for k, h := range s.handoffs {
		if h.Held == id && s.chats[h.DM] == ch {
			delete(s.handoffs, k)
			if to == "" {
				s.log.Printf("a story's DM post was dropped before it went")
				continue
			}
			h.Held = ""
			s.handoffs[to] = h
		}
	}
}

// dmReport is the report of a handoff's post to a DM (handOff). Sent:
// the group's command gets its reaction, a story started there goes on,
// one resumed is picked up again, and the result asks for its reply
// watch, in the DM. Not sent: the group is told how to open a DM, the
// story waiting there for /story, and a list leaves nothing; the result
// says the link was offered, which gives the sender their DM.
func (s *server) dmReport(_ context.Context, _ *addon.Context, raw json.RawMessage) (addon.Result, error) {
	var r addon.Report
	if err := addon.DecodeArgs(raw, &r); err != nil {
		return addon.Result{}, err
	}
	s.mu.Lock()
	h := s.handoffs[r.Op]
	if h == nil || r.Chat != "" && r.Chat != h.DM {
		s.mu.Unlock()
		return addon.Result{}, nil
	}
	delete(s.handoffs, r.Op)
	ch := s.chats[h.DM]
	if r.Sent {
		if h.Ref != "" {
			s.queue(addon.Op{Op: "react", Chat: h.Group, Ref: h.Ref, Emoji: reaction(h.Network)})
		}
		if ch != nil && h.Run != 0 && ch.Play != nil && ch.Play.Run == h.Run {
			// One started here waits for this, unless /story in the DM has
			// picked it up already.
			if p := ch.Play; !h.Started || p.Paused {
				s.goLocked(&addon.Context{Chat: h.DM, Buttons: h.Buttons, Keyboard: p.Keyboard, KeyboardMax: p.KeyMax, MaxImages: p.MaxImages, EditVideo: p.EditVideo, EditImages: p.EditImages}, p)
			}
		}
		s.mu.Unlock()
		s.save()
		s.log.Printf("story's DM post went")
		return s.watching(h.DM, addon.Result{}), nil
	}
	id := s.queueLoud(addon.Op{Op: "post", Chat: h.Group, Text: howTo(h.Link, h.Sender)})
	if ch != nil {
		if ch.ListPost == r.Op {
			ch.ListPost = "" // its flags were never seen
		}
		ch.Pending = nil // nor was a question
		if h.Fresh && blank(ch) {
			delete(s.chats, h.DM) // nothing kept for someone who never opened the DM
		}
	}
	s.mu.Unlock()
	s.save()
	s.log.Printf("a DM post failed; said how to open one")
	res := addon.Result{}
	if id != "" && r.Reason == addon.ReportFailed {
		res.Meta = &addon.ResultMeta{LinkOffered: true}
	}
	return res, nil
}

// blank reports whether ch holds nothing a player made: no play, no
// ending found, no language, no question or answer about its timer, nothing to post.
// Its token count and list count aside.
func blank(ch *chat) bool {
	return ch.Play == nil && ch.Back == nil && len(ch.Reached) == 0 && ch.Run == 0 && len(ch.Found) == 0 && ch.After == nil &&
		len(ch.Asked) == 0 && len(ch.Held) == 0 && !ch.TimerAsked && ch.Lang == "" && ch.ListPost == "" && !ch.Fast && ch.EndPost == "" && ch.Filler == "" && len(ch.Spent) == 0 && ch.Pending == nil
}

// reaction is the emoji for a group /story that went on in the DM: 📩,
// or on Telegram, whose reactions are a fixed set without it, 👌.
func reaction(network string) string {
	if network == "telegram" {
		return "👌"
	}
	return "📩"
}

// howTo is how to open a DM with the bot, for someone it couldn't DM,
// posted in the group: name, their {u_…} placeholder, first, then the
// network's DM link (Context.DMLink) and what to do there, or, with
// none, words.
func howTo(link, name string) string {
	who := ""
	if name != "" {
		who = "{" + name + "}, "
	}
	var text string
	switch {
	case link == "":
		text = "I can't message you first: send me /story in a DM."
	case strings.HasPrefix(link, "https://t.me/"):
		// Pressing Start sends /start story, which Telegram's bot takes as /story.
		text = "I can't message you first: open " + link + "?start=story and press Start."
	case strings.HasPrefix(link, "https://discord.com/users/"):
		text = "I can't message you first: open " + link + ", press Message and send /story."
	default:
		text = "I can't message you first: open " + link + " and send /story."
	}
	return who + text
}

// stopGroupsLocked stops each group's playthrough, saved before stories
// left groups: its question marked, its watch ended, and the group's
// chat dropped. Nothing is posted there. s.mu is held.
func (s *server) stopGroupsLocked() {
	n := 0
	for id, c := range s.chats {
		if p := c.Play; p != nil && p.Group {
			s.markLocked(id, p, "■ Stopped")
			s.queue(addon.Op{Op: "unwatch", Chat: id, Watch: p.watchName()}) // as for a story gone: replies not known yet
			delete(s.chats, id)
			n++
		}
	}
	if n > 0 {
		s.log.Printf("%d group playthroughs stopped: stories play in DMs now", n)
	}
}
