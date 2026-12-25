package main

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/robdevops/signalbot/addon"
)

// Swap posts, of a map (unitymap.go) or contacts (contacts.go): in a chat
// whose bot can edit pictures (addon.Context.EditImages), its buttons,
// when pressed, edit the post they are under: picture, text and buttons.
// A swap post always has a picture, as Telegram can neither take one off
// a message nor add one to it.
//
// A button's data is KIND.STORY.WHAT.POST.N: hashes of the story and of
// what it shows, a place say, so it is of the same one whatever its
// number; the post's number (swapPost.Tag); and which of its pictures or
// pages. The data of a button that posts what it shows anew ends after
// WHAT.

// swapPost is a post whose content its buttons swap, as it is now.
type swapPost struct {
	Tag  int    `json:"tag"`  // its number in the chat, in its buttons' data
	Post string `json:"post"` // the post op
	swapShown
	next *swapShown // what is being drawn for it, nil for nothing
}

// swapShown is what a swap post shows.
type swapShown struct {
	What string `json:"what,omitempty"` // by its button's data; "" for the map itself
	N    int    `json:"n,omitempty"`    // which of its pictures or pages, from 0
}

// swapHome is WHAT in the data of the button back to the map.
const swapHome = "home"

// maxSwaps is the most swap posts kept for a chat, the latest: the
// buttons of an older one post anew.
const maxSwaps = 50

// The labels of the buttons to the picture or page before and after.
const (
	backArrow = "⬅️"
	nextArrow = "➡️"
)

// swaps reports whether a chat takes swap posts: it has buttons and
// picture edits (editImages), and its bot isn't older than those.
func (s *server) swaps(buttons, editImages bool) bool {
	return buttons && editImages && s.srv.EditImages()
}

// pressData is the data, of kind, of the button that posts what, of a
// story, anew.
func pressData(kind, story, what string) string {
	h := func(s string) string {
		sum := sha256.Sum256([]byte(s))
		return hex.EncodeToString(sum[:8])
	}
	return kind + "." + h(story) + "." + h(what)
}

// homeData is pressData's of the button back to the map.
func homeData(kind, story string) string {
	data := pressData(kind, story, "")
	return data[:strings.LastIndex(data, ".")+1] + swapHome
}

// inPost is data as a button of post tag has it, for picture or page n.
func inPost(data string, tag, n int) string {
	return data + "." + strconv.Itoa(tag) + "." + strconv.Itoa(n)
}

// swapOf undoes inPost: tag is 0 for a button that posts anew.
func swapOf(data string) (base string, tag, n int, ok bool) {
	p := strings.Split(data, ".")
	switch len(p) {
	case 3:
		return data, 0, 0, true
	case 5:
		tag, err := strconv.Atoi(p[3])
		n, err2 := strconv.Atoi(p[4])
		return strings.Join(p[:3], "."), tag, n, err == nil && err2 == nil && tag > 0 && n >= 0
	}
	return "", 0, 0, false
}

// swapRows makes rows, whose buttons post anew, those of post tag, the
// button of data shown highlighted and, as it shows picture or page n,
// for that one.
func swapRows(rows [][]addon.Button, tag int, shown string, n int) [][]addon.Button {
	for _, row := range rows {
		for i := range row {
			at := 0
			if row[i].Data == shown {
				row[i].Highlight, at = true, n
			}
			row[i].Data = inPost(row[i].Data, tag, at)
		}
	}
	return rows
}

// turnRow is the row of post tag under what data shows, at n of its
// count pictures or pages: home, the button back to the map or list, by its data,
// then the ones before and after, each left out where there is none.
func turnRow(home addon.Button, data string, tag, n, count int) []addon.Button {
	home.Data = inPost(home.Data, tag, 0)
	row := []addon.Button{home}
	if n > 0 {
		row = append(row, addon.Button{Label: backArrow, Data: inPost(data, tag, n-1)})
	}
	if n+1 < count {
		row = append(row, addon.Button{Label: nextArrow, Data: inPost(data, tag, n+1)})
	}
	return row
}

// swapLocked is ch's post tag, nil if it isn't kept. s.mu is held.
func (ch *chat) swapLocked(tag int) *swapPost {
	if ch == nil {
		return nil
	}
	if i := slices.IndexFunc(ch.Swaps, func(x swapPost) bool { return x.Tag == tag }); i >= 0 {
		return &ch.Swaps[i]
	}
	return nil
}

// newSwapLocked is the number of ch's next such post. s.mu is held.
func (ch *chat) newSwapLocked() int {
	ch.SwapTag++
	return ch.SwapTag
}

// keepSwapLocked keeps x, just posted, unless it was refused. s.mu is
// held.
func (ch *chat) keepSwapLocked(x swapPost) {
	if x.Post == "" {
		return
	}
	ch.Swaps = append(ch.Swaps, x)
	if n := len(ch.Swaps) - maxSwaps; n > 0 {
		ch.Swaps = slices.Delete(ch.Swaps, 0, n)
	}
}

// swapTo makes post x of chat show n of what, as view, which can take a
// while, has it: unless the post does already, or another of its buttons
// is pressed meanwhile. s.mu is held, and let go.
func (s *server) swapTo(chat string, x *swapPost, what string, n int, view func() addon.Op) {
	next := &swapShown{what, n}
	if *cmp.Or(x.next, &x.swapShown) == *next {
		s.mu.Unlock()
		return
	}
	x.next = next
	tag := x.Tag
	s.mapRenders.Add(1)
	s.mu.Unlock()
	go func() {
		defer s.mapRenders.Done()
		op := view()
		s.mu.Lock()
		if x := s.chats[chat].swapLocked(tag); x != nil && x.Post != "" && x.next == next {
			x.swapShown, x.next = *next, nil
			op.Op, op.Chat, op.Post = "buttons", chat, x.Post
			s.queue(op)
		}
		s.mu.Unlock()
		s.save()
	}()
}

// rowWidth is about how many characters go across a phone in a row of
// buttons, a button's own edges taking some, as large as the others'.
const (
	rowWidth   = 36
	buttonEdge = 1
)

// buttonRows puts bs in at most most rows, short labels side by side; nil
// if they don't fit.
func buttonRows(bs []addon.Button, most int) (rows [][]addon.Button) {
	all := make([][]addon.Button, len(bs))
	wide := 0 // the longest label in the last row
	for i, b := range bs {
		all[i] = []addon.Button{b}
		n := utf8.RuneCountInString(b.Label) + buttonEdge
		if last := len(rows) - 1; i > 0 && len(rows[last]) < 5 && (len(rows[last])+1)*max(wide, n) <= rowWidth {
			rows[last], wide = append(rows[last], b), max(wide, n)
			continue
		}
		rows, wide = append(rows, []addon.Button{b}), n
	}
	if len(rows) <= most {
		return rows
	}
	if !packRows(&all, most) {
		return nil
	}
	return all
}

// captionLen is s's length as Telegram counts a caption's.
func captionLen(s string) int { return len(utf16.Encode([]rune(s))) }

// stillLoading answers a press while its story's engine isn't built.
const stillLoading = "The story is still loading. Press again in a moment."

// doneIn runs f, and reports whether it was done in d.
func doneIn(d time.Duration, f func()) bool {
	done := make(chan struct{})
	go func() {
		f()
		close(done)
	}()
	select {
	case <-done:
		return true
	case <-time.After(d):
		return false
	}
}
