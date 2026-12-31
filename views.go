package main

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/story"
)

// A story's choices can be views to look round at (story.Views). Where the
// chat can put another video in a post's place (addon.Context.EditVideo),
// they are one post, which shows one view's clip, with the views' numbers
// under it, the one shown highlighted, then Back, Next and the choice that
// goes on. A press swaps the clip, and the story stays where it is; only
// the view it waits for, and going on, are taken as choices. Elsewhere,
// views are choices like any other.

// turnPress marks the data of Back and Next, the number of a view after
// it, as two buttons with equal data are refused.
const turnPress = "v"

// maxViews is the most views whose numbers fit above the two rows of the
// other buttons, five to a row.
const maxViews = 15

// viewsLocked is whether p's choices are, once open, one post of views. The
// bot must be able to swap videos too: one before it could would change
// the buttons alone. s.mu is held.
func (s *server) viewsLocked(p *play) bool {
	return p.Views != nil && p.EditVideo && p.Buttons && p.Input == nil && p.Media == "" && p.Outgoing == "" &&
		len(p.Views.Clips) <= maxViews && len(p.Choices) == len(p.Views.Clips)+1 && s.srv.EditVideo()
}

// setViews makes v the views of p's choices to come. The same ones again
// open at the one last shown.
func (p *play) setViews(v *story.Views) {
	if v == nil || p.Views == nil || !reflect.DeepEqual(v.Clips, p.Views.Clips) {
		p.View = 0
	}
	p.Views, p.Look, p.ViewClip = v, 0, false
}

// viewWord is the view that text, "next" or "back", leads to from the one
// shown, or about to be; 0 for none.
func (p *play) viewWord(text string) int {
	at := p.View
	if p.Look > 0 {
		at = p.Look
	}
	switch fold(text) {
	case "next", "forward":
		at++
	case "back", "previous", "last":
		at--
	default:
		return 0
	}
	if at < 1 || at > len(p.Views.Clips) {
		return 0
	}
	return at
}

// lookLocked shows view n of p's open choices once its clip is read
// (showViewLocked), in place of any still being read. s.mu is held.
func (s *server) lookLocked(chat string, p *play, n int) {
	p.Look, p.Due, p.lookSince = n, s.clock.Now(), time.Time{}
	s.armLocked(chat, p)
}

// showViewLocked shows the view p.Look, now that it is due: in its open
// choices' post, or, if they have none yet, in a new one. It looks again
// later while the clip is being read, or the bot hasn't said what it
// takes. A clip that can't be shown is said to be so, the buttons as
// ever: in the post if it is only text, else in a new one, as signalbot
// leaves a video's caption alone. s.mu is held.
func (s *server) showViewLocked(chat string, p *play, now time.Time) {
	if p.lookSince.IsZero() {
		p.lookSince = now
	}
	switch {
	case !now.Before(p.Active.Add(postWindow)): // the bot would refuse it: /story asks again
		p.Look, p.Due = 0, time.Time{}
		return
	case !s.viewsLocked(p):
		if now.Sub(p.lookSince) < picturePatience { // just started, perhaps
			p.Due = now.Add(pictureRetry)
			return
		}
		p.Look, p.Due = 0, time.Time{}
		if p.AskPost == "" {
			s.offerLocked(chat, p, "")
		}
		return
	}
	clip := &p.Views.Clips[p.Look-1]
	if s.videoWaitLocked(chat, p, clip, now) {
		p.Due = now.Add(pictureRetry)
		return
	}
	r := s.videos.next[chat]
	anew := p.AskPost == "" || r.video == nil && p.ViewClip
	if wait := s.roomLocked(chat, now); anew && wait > 0 {
		r.at = now.Add(wait) // kept for this post till then
		p.Due = now.Add(wait)
		return
	}
	note := ""
	switch {
	case r.large:
		note = "This view's video is too large to show here."
	case r.stuck:
		note = "This view's video can't be sent just now."
	case r.video == nil:
		note = "This view's video isn't there."
	}
	op := addon.Op{Op: "buttons", Chat: chat, Post: p.AskPost, Video: s.takeVideoLocked(chat, p, clip)}
	if anew {
		s.markDataLocked(chat, p, "↓ Asked again below", "again")
		op.Op, op.Post, op.OnPress = "post", "", pressTool
	}
	p.View, p.Look, p.Due = p.Look, 0, time.Time{}
	op.Text, op.Buttons = p.viewText(note), p.viewButtons()
	p.AskText = op.Text
	p.ViewClip = op.Video != nil || !anew && p.ViewClip
	if !anew {
		s.queue(op)
		return
	}
	p.AskPost = s.postLocked(p, op)
	if ch := s.chats[chat]; ch != nil {
		s.rememberLocked(ch, p, p.AskPost, p.AskText)
	}
}

// maxViewText is the longest caption a video has, in UTF-16 code units, as
// Telegram counts it.
const maxViewText = 1000

// viewText is the text of p's post of views: what asked, unless it is too
// long for a caption, which view it shows, and note, if any.
func (p *play) viewText(note string) string {
	text := statusLine(fmt.Sprintf("View %d of %d", p.View, len(p.Views.Clips)))
	if note != "" {
		text += "\n" + statusLine(note)
	}
	if ask := styled(p.Ask); strings.TrimSpace(ask) != "" && len(utf16.Encode([]rune(ask+text))) < maxViewText {
		text = ask + "\n\n" + text
	}
	return text
}

// viewButtons are the buttons of p's post of views, the one shown
// highlighted. Back and Next are left out where there is no other.
func (p *play) viewButtons() [][]addon.Button {
	n := len(p.Views.Clips)
	var rows [][]addon.Button
	per := 5
	if r := (n + 4) / 5; r > 0 {
		per = (n + r - 1) / r
	}
	for i := 1; i <= n; i++ {
		if (i-1)%per == 0 {
			rows = append(rows, nil)
		}
		rows[len(rows)-1] = append(rows[len(rows)-1], addon.Button{Label: strconv.Itoa(i), Data: choiceData(p.Run, p.Step, i), Highlight: i == p.View})
	}
	var turn []addon.Button
	to := func(label string, i int) {
		if i >= 1 && i <= n {
			turn = append(turn, addon.Button{Label: label, Data: turnPress + strings.TrimPrefix(choiceData(p.Run, p.Step, i), pastPress)})
		}
	}
	to("◀ Back", p.View-1)
	to("Next ▶", p.View+1)
	if len(turn) > 0 {
		rows = append(rows, turn)
	}
	return append(rows, []addon.Button{{Label: choiceLabels(p.Choices)[n], Data: choiceData(p.Run, p.Step, n+1)}})
}
