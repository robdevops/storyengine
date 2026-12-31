package main

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/robdevops/signalbot/addon"
)

// TestFillers: choices with no text before them are asked by a filler, the
// next post blanks the keys, and a filler takes the keyboard away before
// the ending's buttons.
func TestFillers(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "tea", `:: Start
<<choice [[Tea|Next]]>> <<choice [[Coffee|Next]]>>

:: Next
Alice pours.
Bob sits.
<<choice [[Finish|End]]>>

:: End
`)
	r.restart(map[string]string{"STORY_KEYBOARD": "on"})
	say := func(tool, arg, text string) []outboxOp {
		t.Helper()
		ctx := from(aliceDM, alice, r.clock.Now())
		ctx.Buttons, ctx.Keyboard = true, true
		r.c.tool(tool, map[string]string{arg: text}, ctx)
		r.clock.advance(time.Minute)
		return slices.DeleteFunc(r.ops(), func(o outboxOp) bool { return o.Op != "post" })
	}
	ops := say(storyTool, "args", "tea")
	if len(ops) == 0 || ops[len(ops)-1].Text != choicesFiller {
		t.Fatalf("asked %+v", ops)
	}
	ops = say(replyTool, "text", "Tea")
	if ops[0].Text != "Alice pours." || !slices.Equal(ops[0].Keyboard, blankKeys(2)) {
		t.Fatalf("answered %+v", ops)
	}
	ops = say(replyTool, "text", "Finish")
	if len(ops) != 2 || !ops[0].NoKeyboard || ops[0].Text != keyboardFiller || len(ops[1].Buttons) == 0 {
		t.Fatalf("the ending %+v", ops)
	}
}

// TestSameKeysOnce: a post with the keys the keyboard has doesn't send
// them again.
func TestSameKeysOnce(t *testing.T) {
	r := newRig(t, nil)
	r.restart(map[string]string{"STORY_KEYBOARD": "on"})
	s := r.s
	p := &play{Keyboard: true, UsedKeys: true, Keys: []string{"Tea"}}
	s.mu.Lock()
	s.chats[aliceDM] = &chat{Play: p}
	for _, text := range []string{keyboardFiller, "Bob waves.", "Bob sits."} {
		s.postLocked(p, addon.Op{Op: "post", Chat: aliceDM, Text: text})
	}
	s.mu.Unlock()
	ops := r.ops()
	if len(ops) != 3 || !slices.Equal(ops[0].Keyboard, blankKeys(1)) || ops[1].Keyboard != nil || ops[2].Keyboard != nil {
		t.Errorf("posts %+v", ops)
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
	if got := say(replyTool, "text", blankReplyKey); !slices.Equal(got, []int{3}) {
		t.Errorf("a blank key tapped at a question: %v, want its keys again", got)
	}
	r.clock.advance(time.Hour) // its reminder has them too
	if ops := r.ops(); len(ops) != 1 || ops[0].Text != styled(defaultWaiting) || len(ops[0].Keyboard) != 3 || ops[0].Silent {
		t.Errorf("the reminder: %+v", ops)
	}
	if got := say(storyTool, "args", ""); !slices.Equal(got, []int{3}) {
		t.Errorf("/story at a question: %v, want its keys again", got)
	}
	if got := say(replyTool, "text", "Milk"); !slices.Equal(got, []int{-3, 2}) {
		t.Errorf("after 3 choices, before 2: %v, want 3 blank keys, then 2", got)
	}
	if got := say(replyTool, "text", "Leave"); !slices.Equal(got, []int{-2, 1}) {
		t.Errorf("after 2 choices, before 1: %v", got)
	}
}

// TestBlankKeysLongWait: a long wait leaves one blank key, from the post
// that shows it till the next question, and a short one leaves them all.
func TestBlankKeysLongWait(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "bus", `:: Start
<<choice [[Tea|Pour]]>> <<choice [[Milk|Pour]]>> <<choice [[Juice|Now]]>>

:: Pour
Alice pours.
Bob leaves for his bus.
[[delay 21m|Later]]

:: Now
[[delay 47m|Later]]

:: Later
Bob is back.
And now?
<<choice [[Drink|Start]]>> <<choice [[Leave|Start]]>>
`)
	r.restart(map[string]string{"STORY_KEYBOARD": "on"})
	keys := map[string]int{}
	say := func(tool, arg, text string) {
		clear(keys)
		ctx := from(aliceDM, alice, r.clock.Now())
		ctx.Buttons, ctx.Keyboard = true, true
		r.c.tool(tool, map[string]string{arg: text}, ctx)
		r.clock.advance(time.Hour)
		now := 0
		for _, o := range r.ops() {
			if len(o.Keyboard) > 0 {
				if now = len(o.Keyboard); o.Keyboard[0] == blankReplyKey {
					now = -now
				}
			}
			keys[o.Text] = now // (0: as it was)
		}
	}
	say(storyTool, "args", "bus")
	say(replyTool, "text", "Milk")
	if keys["Alice pours."] != -3 || keys["Bob leaves for his bus."] != -1 || keys["Bob is back."] != -1 {
		t.Errorf("a long wait after two lines: %v", keys)
	}
	say(replyTool, "text", "Drink")
	say(replyTool, "text", "Juice")
	if away := keys[styled(defaultBusy)]; away != -1 || keys["Bob is back."] != -1 {
		t.Errorf("a long wait at once: %v", keys)
	}
}

// TestNoFillerOverShortWait: after an answer, a short wait posts nothing
// only for the reply keyboard, as the line after it takes the old keys
// away; a long one with no busy line does.
func TestNoFillerOverShortWait(t *testing.T) {
	for _, c := range []struct {
		wait string
		want []string
	}{
		{"10s", []string{"_[Alice is asleep]_"}},
		{"45s", []string{keyboardFiller, "_[Alice is asleep]_"}},
	} {
		r := newRig(t, nil)
		writeStory(t, filepath.Join(r.dir, "stories"), "nap", `:: StorySettings
busy: own only

:: Start
<<choice [[Tea|Pause]]>> <<choice [[Coffee|Pause]]>>

:: Pause
[[delay `+c.wait+`|Nap]]

:: Nap
[[delay 3h20m^Alice is asleep|End]]

:: End
Bye.
`)
		r.restart(map[string]string{"STORY_KEYBOARD": "on"})
		var posts []outboxOp
		for _, say := range [][3]string{{storyTool, "args", "nap"}, {replyTool, "text", "Tea"}} {
			ctx := from(aliceDM, alice, r.clock.Now())
			ctx.Buttons, ctx.Keyboard = true, true
			r.c.tool(say[0], map[string]string{say[1]: say[2]}, ctx)
			r.clock.advance(2 * time.Minute)
			posts = slices.DeleteFunc(r.ops(), func(o outboxOp) bool { return o.Op != "post" })
		}
		var texts []string
		for _, o := range posts {
			texts = append(texts, o.Text)
		}
		if !slices.Equal(texts, c.want) {
			t.Errorf("after %s: posts %q, want %q", c.wait, texts, c.want)
		} else if len(posts[0].Keyboard) == 0 || posts[0].Keyboard[0] != blankReplyKey {
			t.Errorf("after %s: the old keys stay: %+v", c.wait, posts[0])
		}
	}
}
