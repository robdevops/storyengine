package main

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/robdevops/signalbot/addon"
)

// TestFillersDeleted: a post there only for the reply keyboard is deleted
// once a later post has the keyboard, never while it holds it, and a post
// that says something is left.
func TestFillersDeleted(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "tea", `:: Start
<<choice [[Tea|Next]]>> <<choice [[Coffee|Next]]>>

:: Next
Alice pours.
Bob sits.
<<choice [[Finish|End]]>>

:: End
`)
	r.caps = addon.Capability{Deletes: true}
	r.restart(map[string]string{"STORY_KEYBOARD": "on"})
	say := func(tool, arg, text string) []outboxOp {
		t.Helper()
		ctx := from(aliceDM, alice, r.clock.Now())
		ctx.Buttons, ctx.Keyboard = true, true
		r.c.tool(tool, map[string]string{arg: text}, ctx)
		r.clock.advance(time.Minute)
		return slices.DeleteFunc(r.ops(), func(o outboxOp) bool { return o.Op != "post" && o.Op != deleteOp })
	}
	ops := say(storyTool, "args", "tea")
	if len(ops) == 0 || ops[len(ops)-1].Text != choicesFiller {
		t.Fatalf("asked %+v", ops)
	}
	first := ops[len(ops)-1].ID

	r.restart(map[string]string{"STORY_KEYBOARD": "on"}) // remembered over a restart
	ops = say(replyTool, "text", "Tea")
	at := slices.IndexFunc(ops, func(o outboxOp) bool { return o.Op == deleteOp })
	if at != 1 || ops[0].Text != "Alice pours." || !slices.Equal(ops[0].Keyboard, blankKeys(2)) || ops[1].Post != first {
		t.Fatalf("the filler isn't deleted after the next keyboard: %+v", ops)
	}
	for _, o := range ops[2:] {
		if o.Op == deleteOp {
			t.Fatalf("a post of the story is deleted: %+v", ops)
		}
	}

	// The ending takes the keyboard away by a filler that holds none, so
	// it goes at once.
	ops = say(replyTool, "text", "Finish")
	if len(ops) != 3 || !ops[0].NoKeyboard || ops[0].Text != keyboardFiller || ops[1].Op != deleteOp || ops[1].Post != ops[0].ID || len(ops[2].Buttons) == 0 {
		t.Fatalf("the ending %+v", ops)
	}
	if ch := r.s.chats[aliceDM]; ch.Filler != "" {
		t.Errorf("still remembered: %q", ch.Filler)
	}
}

// TestFillerReplaced: a post with the keyboard's same keys takes it over
// from a filler, one filler takes it from another, stopping deletes the
// last, and an older bot is sent no deletes.
func TestFillerReplaced(t *testing.T) {
	for _, can := range []bool{true, false} {
		r := newRig(t, nil)
		r.caps = addon.Capability{Deletes: can}
		r.restart(map[string]string{"STORY_KEYBOARD": "on"})
		s := r.s
		p := &play{Keyboard: true, UsedKeys: true, Keys: []string{"Tea"}}
		s.mu.Lock()
		s.chats[aliceDM] = &chat{Play: p}
		post := func(text string) string { return s.postLocked(p, addon.Op{Op: "post", Chat: aliceDM, Text: text}) }
		a := post(keyboardFiller) // blanks the keys
		post("Bob waves.")        // the same blank key
		post("Bob sits.")
		p.Outgoing, p.Open, s.cfg.Keyboard = "Hello", true, true
		b := post(dialogueFiller)
		p.Outgoing = "Hello again"
		c := post(dialogueFiller)
		s.keysPostedLocked(aliceDM, "")
		s.mu.Unlock()
		var gone []string
		var keys [][]string
		for _, o := range r.ops() {
			if o.Op == deleteOp {
				gone = append(gone, o.Post)
			} else {
				keys = append(keys, o.Keyboard)
			}
		}
		want, second := []string{a, b, c}, []string{blankReplyKey}
		if !can {
			want, second = nil, nil
		}
		if !slices.Equal(gone, want) || len(keys) != 5 || !slices.Equal(keys[1], second) || keys[2] != nil {
			t.Errorf("deletes %v: deleted %q, want %q; keys %q", can, gone, want, keys)
		}
	}
}

// TestFillerDeleteHeld: a delete waits behind a held post, so the next
// keyboard is there first, and one whose post was dropped goes nowhere.
func TestFillerDeleteHeld(t *testing.T) {
	r := newRig(t, nil)
	s := r.s
	s.mu.Lock()
	defer s.mu.Unlock()
	ch := &chat{Held: []heldOp{{ID: heldPrefix + "1", At: s.clock.Now(), Op: addon.Op{Op: "post", Chat: aliceDM, Text: "Hi."}}}, Filler: heldPrefix + "1"}
	s.fillLocked(ch, s.clock.Now()).Tokens = 0
	s.chats[aliceDM] = ch
	s.gateLocked(addon.Op{Op: deleteOp, Chat: aliceDM, Post: "p1"})
	if len(ch.Held) != 2 || ch.Held[1].Op.Op != deleteOp {
		t.Fatalf("held %+v", ch.Held)
	}
	s.renameLocked(ch, heldPrefix+"1", "p2")
	if ch.Filler != "p2" {
		t.Errorf("filler %q", ch.Filler)
	}
}

// blankKeys is a keyboard of n blank keys.
func blankKeys(n int) []string { return slices.Repeat([]string{blankReplyKey}, n) }

// TestBlankKeysKeepSize: a question's keys go blank one for one, through
// a wait too, and the next question's keys set the new size.
func TestBlankKeysKeepSize(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "tea", `:: Start
<<choice [[Tea|Pour]]>> <<choice [[Milk|Pour]]>> <<choice [[Juice|Pour]]>>

:: Pour
Alice pours.
Bob sits.
[[delay 4s|Later]]

:: Later
And now?
<<choice [[Drink|Done]]>> <<choice [[Leave|Done]]>>

:: Done
Alice nods.
Bob waves.
<<choice [[Finish|End]]>>

:: End
`)
	r.restart(map[string]string{"STORY_KEYBOARD": "on"})
	say := func(tool, arg, text string) (sizes []int) {
		ctx := from(aliceDM, alice, r.clock.Now())
		ctx.Buttons, ctx.Keyboard = true, true
		r.c.tool(tool, map[string]string{arg: text}, ctx)
		r.clock.advance(2 * time.Minute)
		for _, o := range r.ops() {
			if o.Op != "post" || len(o.Keyboard) == 0 {
				continue
			}
			n := len(o.Keyboard)
			if o.Keyboard[0] == blankReplyKey {
				n = -n
			}
			sizes = append(sizes, n)
		}
		return sizes
	}
	if got := say(storyTool, "args", "tea"); !slices.Equal(got, []int{3}) {
		t.Fatalf("asked %v", got)
	}
	if got := say(replyTool, "text", blankReplyKey); got != nil {
		t.Errorf("a blank key tapped: %v", got)
	}
	if got := say(replyTool, "text", "Milk"); !slices.Equal(got, []int{-3, 2}) {
		t.Errorf("after 3 choices, before 2: %v, want 3 blank keys, then 2", got)
	}
	if got := say(replyTool, "text", "Leave"); !slices.Equal(got, []int{-2, 1}) {
		t.Errorf("after 2 choices, before 1: %v", got)
	}
}
