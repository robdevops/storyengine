package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/story"
)

// pastStory counts in $n how often Alice went up, and says it at each
// step and at both endings.
const pastStory = `:: Start
<<set $n = 1>>
Hello, Alice.
<<choice [[Up|Up]]>> | <<choice [[Down|Down]]>>

:: Up
<<set $n += 1>>
Up: $n.
<<choice [[Again|Up]]>> | <<choice [[Stop|End]]>>

:: Down
Down: $n.

:: End
Bye, Bob: $n.
`

// question is the last post with buttons among ops.
func question(ops []outboxOp) outboxOp {
	var q outboxOp
	for _, o := range ops {
		if o.Op == "post" && len(o.Buttons) > 0 && !strings.HasPrefix(o.Text, "— The End") {
			q = o
		}
	}
	return q
}

// postTexts is the text of the posts among ops.
func postTexts(ops []outboxOp) []string {
	var out []string
	for _, o := range ops {
		if o.Op == "post" {
			out = append(out, o.Text)
		}
	}
	return out
}

// TestPastChoice: a past choice's buttons stay; pressed before an ending,
// they are refused; after one, a press goes back to that question, with
// its variables as they were there, and plays on from the choice, as a new
// run, the play on replaced; an older run's question works too, after a
// restart; one too old, or whose passage is gone, doesn't.
func TestPastChoice(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "updown", pastStory)
	r.restart(nil)
	r.story("updown", bobChat, alice, true)
	r.clock.advance(time.Minute)
	q1 := question(r.ops())
	if q1.Text != "Hello, Alice." || len(q1.Buttons) != 2 || q1.Buttons[0][0].Data != "c.1.1.1" {
		t.Fatalf("the first question %+v", q1)
	}
	if got := r.press("c.1.1.1", bobChat, bob); got != "" { // Up: 2
		t.Fatalf("press %q", got)
	}
	r.clock.advance(time.Minute)
	q2 := question(r.ops())
	if q2.Text != "Up: 2." || q2.Buttons[1][0].Data != "c.1.2.2" {
		t.Fatalf("the second question %+v", q2)
	}

	// Before an ending: refused, the play left as it is.
	if got := r.press("c.1.1.2", bobChat, bob); got != "You can change a past choice once you've reached an ending." {
		t.Errorf("a past press before an ending: %q", got)
	}
	if got := r.press("c.1.1.1", bobChat, bob); got != "Already chosen." {
		t.Errorf("a past choice made, pressed: %q", got)
	}
	if ops := r.ops(); len(ops) != 0 {
		t.Errorf("a refused press did something: %+v", ops)
	}

	r.press("c.1.2.1", bobChat, bob) // Again: Up: 3
	r.clock.advance(time.Minute)
	r.ops()
	r.press("c.1.3.2", bobChat, bob) // Stop
	r.clock.advance(time.Minute)
	if p := postTexts(r.ops()); !slices.Contains(p, "Bye, Bob: 3.") {
		t.Fatalf("the ending %q", p)
	}

	// After it: Stop at the second question, where $n was 2.
	if got := r.press("c.1.2.2", bobChat, bob); got != "" {
		t.Fatalf("a past press after an ending: %q", got)
	}
	ops := r.ops()
	if len(ops) < 2 || ops[0].Op != "buttons" || ops[0].Post != q2.ID || ops[0].Text != q2.Text ||
		ops[0].Buttons[0][0] != (addon.Button{Label: "Again", Data: "c.1.2.1"}) ||
		ops[0].Buttons[1][0] != (addon.Button{Label: "✓ Stop", Data: "c.1.2.2", Highlight: true}) ||
		ops[1].Text != "⏪ _Back to here:_ ✓ Stop" || ops[1].ReplyTo != q2.ID {
		t.Fatalf("the past question not marked %+v", ops)
	}
	r.clock.advance(time.Minute)
	if p := postTexts(r.ops()); len(p) != 2 || p[0] != "Bye, Bob: 2." || !strings.HasPrefix(p[1], "— The End") {
		t.Fatalf("after going back %q", p)
	}
	r.s.mu.Lock()
	run := r.s.chats[bobChat].Run
	r.s.mu.Unlock()
	if run != 2 {
		t.Errorf("run %d, want 2", run)
	}

	// The first run's first question, after a restart of the engine:
	// Down, with $n as it was there. The choice made pressed again plays
	// its path again.
	r.restart(nil)
	r.ops()
	if got := r.press("c.1.1.2", bobChat, alice); got != "" {
		t.Fatalf("an old run's question: %q", got)
	}
	r.clock.advance(time.Minute)
	if p := postTexts(r.ops()); !slices.Contains(p, "Down: 1.") {
		t.Fatalf("after going back to run 1 %q", p)
	}
	if got := r.press("c.1.1.2", bobChat, alice); got != "" {
		t.Fatalf("the choice made, pressed after an ending: %q", got)
	}
	r.clock.advance(time.Minute)
	if p := postTexts(r.ops()); !slices.Contains(p, "Down: 1.") {
		t.Fatalf("the same path again %q", p)
	}

	// Mid-question: the open question is marked rewound.
	r.press("c.1.1.1", bobChat, alice)
	r.clock.advance(time.Minute)
	open := question(r.ops())
	if open.Text != "Up: 2." {
		t.Fatalf("the open question %+v", open)
	}
	if got := r.press("c.1.3.1", bobChat, alice); got != "" { // Again, from $n 3
		t.Fatalf("a press mid-question %q", got)
	}
	ops = r.ops()
	if len(ops) == 0 || ops[0].Op != "buttons" || ops[0].Post != open.ID || len(ops[0].Buttons) != 1 || ops[0].Buttons[0][0].Label != "■ Rewound" {
		t.Fatalf("the open question not marked %+v", ops)
	}
	r.clock.advance(time.Minute)
	if q := question(r.ops()); q.Text != "Up: 4." {
		t.Fatalf("after going back mid-question %+v", q)
	}

	// Gone: no such question, a malformed button, a passage no longer in
	// the story, and one asked over 7 days ago.
	if got := r.press("c.9.1.1", bobChat, alice); got != "That choice is too old to go back to." {
		t.Errorf("no such question: %q", got)
	}
	if got := r.press("c.1.x.1", bobChat, alice); got != "That button is out of date." {
		t.Errorf("a malformed button: %q", got)
	}
	writeStory(t, filepath.Join(r.dir, "stories"), "updown", strings.Replace(pastStory, ":: Up\n", ":: Higher\n", 1))
	r.restart(nil)
	if got := r.press("c.1.2.1", bobChat, alice); got != "That choice is too old to go back to." {
		t.Errorf("a passage gone: %q", got)
	}
	r.clock.advance(8 * 24 * time.Hour)
	if got := r.press("c.1.1.2", bobChat, alice); got != "That choice is too old to go back to." {
		t.Errorf("a week old: %q", got)
	}
	if strings.Contains(r.logs.String(), "Alice") || strings.Contains(r.logs.String(), "Up:") {
		t.Errorf("story text reached the log:\n%s", r.logs)
	}
}

// TestKeyboardAfterChoicePress covers both an old question pressed after
// an ending and a current inline question in a run lacking keyboard support.
func TestKeyboardAfterChoicePress(t *testing.T) {
	const line = "Alice, please bring the notebook from the other room."
	for _, past := range []bool{false, true} {
		t.Run(strconv.FormatBool(past), func(t *testing.T) {
			r := newRig(t, nil)
			writeStory(t, filepath.Join(r.dir, "stories"), "keyboard", ":: StorySettings\nplayer speaker: me\n\n:: Start\nReady?\n"+
				"<<choice [[Continue|Continue]]>> <<choice [[Stop|End]]>>\n\n"+
				":: Continue\n<me>"+line+"</me>\nThanks.\n\n:: End\nDone.\n")
			r.restart(map[string]string{"STORY_KEYBOARD": "outgoing"})
			ctx := from(aliceDM, alice, r.clock.Now())
			ctx.Network, ctx.Buttons = "telegram", true
			r.c.tool(storyTool, map[string]string{"args": "keyboard"}, ctx)
			r.clock.advance(time.Minute)
			q := question(r.ops())
			if q.Text != "Ready?" || len(q.Buttons) != 2 {
				t.Fatalf("expected an inline question, got %+v", q)
			}
			data := q.Buttons[0][0].Data
			if past {
				r.c.tool(pressTool, map[string]string{"press": q.Buttons[1][0].Data}, ctx)
				r.clock.advance(time.Minute)
				if end := endOf(r.ops()); !strings.HasPrefix(end.Text, "— The End") {
					t.Fatalf("expected an ending, got %+v", end)
				}
			}

			ctx = from(aliceDM, alice, r.clock.Now())
			ctx.Network, ctx.Buttons, ctx.Keyboard, ctx.KeyboardMax = "telegram", true, true, 120
			if got := words(r.c.tool(pressTool, map[string]string{"press": data}, ctx)); got != "" {
				t.Fatalf("press %q", got)
			}
			r.clock.advance(time.Minute)
			var offered bool
			for _, op := range r.ops() {
				offered = offered || slices.Equal(op.Keyboard, []string{line})
				if op.Op == "post" && strings.Contains(op.Text, line) {
					t.Fatalf("player dialogue posted by bot: %q", op.Text)
				}
			}
			if !offered {
				t.Fatal("player dialogue was not offered on the reply keyboard")
			}
		})
	}
}

// TestAskedKept: the questions kept are the newest maxAsked, each for
// askedFor, and one asked again keeps its place with its newest post.
func TestAskedKept(t *testing.T) {
	r := newRig(t, nil)
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	ch := r.s.chatLocked(aliceDM)
	p := &play{Story: "test", Passage: "Start", Run: 1}
	for i := 1; i <= maxAsked+5; i++ {
		p.Step = i
		r.s.rememberLocked(ch, p, "post", "text")
	}
	if len(ch.Asked) != maxAsked || ch.Asked[0].Step != 6 {
		t.Fatalf("%d kept, the oldest step %d", len(ch.Asked), ch.Asked[0].Step)
	}
	r.s.rememberLocked(ch, p, "newer", "text")
	if i := ch.askedAt(1, maxAsked+5); i != maxAsked-1 || ch.Asked[i].Post != "newer" {
		t.Fatalf("asked again: at %d %+v", i, ch.Asked[i])
	}
	r.clock.mu.Lock()
	r.clock.now = r.clock.now.Add(askedFor)
	r.clock.mu.Unlock()
	p.Run = 2
	r.s.rememberLocked(ch, p, "post", "text")
	if len(ch.Asked) != 1 || ch.Asked[0].Run != 2 {
		t.Fatalf("a week on, %d kept", len(ch.Asked))
	}
}

// TestPastChoiceTwice: after an ending, a second press of the choice the
// play on has just made, such as a double tap, does nothing, rather than
// going back to play its path again.
func TestPastChoiceTwice(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "updown", pastStory)
	r.restart(nil)
	r.story("updown", aliceDM, alice, true)
	r.clock.advance(time.Minute)
	r.press("c.1.1.2", aliceDM, alice) // Down: the end
	r.clock.advance(time.Minute)
	r.story("restart", aliceDM, alice, true)
	r.clock.advance(time.Minute)
	r.ops()
	if got := r.press("c.2.1.1", aliceDM, alice); got != "" {
		t.Fatalf("the press %q", got)
	}
	if got := r.press("c.2.1.1", aliceDM, alice); got != "Already chosen." {
		t.Fatalf("the press again %q", got)
	}
	r.s.mu.Lock()
	run := r.s.chats[aliceDM].Run
	r.s.mu.Unlock()
	if run != 2 {
		t.Fatalf("run %d, want 2", run)
	}
	// Another of its choices goes back, as after any ending.
	if got := r.press("c.2.1.2", aliceDM, alice); got != "" {
		t.Fatalf("another choice %q", got)
	}
	r.clock.advance(time.Minute)
	if p := postTexts(r.ops()); !slices.Contains(p, "⏪ _Back to here:_ ✓ Down") || !slices.Contains(p, "Down: 1.") {
		t.Fatalf("after going back %q", p)
	}
}

// TestAskedAllChats: the questions kept are the newest maxAsked in all
// chats, as signalbot keeps the buttons of the addon's newest 300 posts;
// a question with no buttons isn't kept.
func TestAskedAllChats(t *testing.T) {
	r := newRig(t, nil)
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	a, b := r.s.chatLocked(aliceDM), r.s.chatLocked(bobChat)
	p := &play{Story: "test", Passage: "Start", Run: 1}
	for i := 1; i <= maxAsked; i++ {
		p.Step = i
		r.s.rememberLocked(a, p, "post", "text")
		r.clock.mu.Lock()
		r.clock.now = r.clock.now.Add(time.Second)
		r.clock.mu.Unlock()
	}
	p.Step = 1
	r.s.rememberLocked(b, p, "post", "text")
	if len(a.Asked)+len(b.Asked) != maxAsked || a.Asked[0].Step != 2 || len(b.Asked) != 1 {
		t.Fatalf("kept %d and %d, the oldest step %d", len(a.Asked), len(b.Asked), a.Asked[0].Step)
	}
	p.Step = 2
	r.s.rememberLocked(b, p, "", "text")
	if len(b.Asked) != 1 {
		t.Fatalf("a question without buttons kept: %d", len(b.Asked))
	}
}

// TestAskedBytes: questions with large states let the oldest go, so a
// save stays under its cap, but never the last of a play on.
func TestAskedBytes(t *testing.T) {
	r := newRig(t, nil)
	r.s.mu.Lock()
	a, b := r.s.chatLocked(aliceDM), r.s.chatLocked(bobChat)
	b.Play = &play{Story: "test", Passage: "Start", Run: 1, Step: 1, State: []byte("b")}
	r.s.rememberLocked(b, b.Play, "post", "text")
	p := &play{Story: "test", Passage: "Start", Run: 1}
	for i := 1; i <= maxAsked; i++ {
		r.clock.mu.Lock()
		r.clock.now = r.clock.now.Add(time.Second)
		r.clock.mu.Unlock()
		p.Step, p.State = i, bytes.Repeat([]byte{byte(i), byte(i >> 8)}, 8<<10)
		r.s.rememberLocked(a, p, "post", "text")
	}
	if n := len(a.Asked); n < 50 || n >= maxAsked || a.Asked[n-1].Step != maxAsked || len(a.States) != n || len(b.Asked) != 1 {
		t.Errorf("kept %d with %d states, and %d", n, len(a.States), len(b.Asked))
	}
	err := r.s.doc.Save(saved{Chats: r.s.chats})
	r.s.mu.Unlock()
	if err != nil {
		t.Error(err)
	}
	if fi, err := os.Stat(r.s.doc.Path()); err != nil || fi.Size() > maxAskedBytes*21/20 {
		t.Errorf("the save's size is over the limit: %v %v", fi.Size(), err)
	}
}

func TestManyChoiceButtons(t *testing.T) {
	choices := make([]story.Link, maxChoiceButtons)
	for i := range choices {
		choices[i].Text = "Choice " + strconv.Itoa(i+1)
	}
	rows := choiceButtons(1, 1, choices, 21)
	if len(rows) != 5 || checkButtons(rows) != "" {
		t.Fatalf("invalid button rows: %+v", rows)
	}
	if b := rows[4][0]; !b.Highlight || b.Label != "✓ Choice 21" || b.Data != "c.1.1.21" {
		t.Fatalf("wrong selected button: %+v", b)
	}
	if choiceButtons(1, 1, append(choices, story.Link{}), 0) != nil {
		t.Fatal("sent more buttons than Signalbot accepts")
	}
}

func TestUnityRewindsUnavailable(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "room", keptStory)
	r.restart(nil)
	r.story("room", aliceDM, alice, true)
	r.clock.advance(time.Minute)
	var old outboxOp
	for _, op := range r.ops() {
		if len(op.Buttons) == 2 {
			old = op
		}
	}
	if len(old.Buttons) != 2 {
		t.Fatal("expected an existing inline menu from a previous build")
	}
	// An open menu and its recorded past choice can predate the update.
	r.s.stories["room"].NoRewind = true
	if got := words(r.story("rewind Middle", aliceDM, alice, true)); !strings.Contains(got, noRewindText) {
		t.Fatalf("checkpoint command returned %q", got)
	}
	if got := r.press(old.Buttons[0][0].Data, aliceDM, alice); got != "" {
		t.Fatalf("current choice stopped working: %q", got)
	}
	r.clock.advance(time.Minute)
	ops := r.ops()
	ending := endOf(ops)
	if len(ending.Buttons) != 1 || len(ending.Buttons[0]) != 2 ||
		ending.Buttons[0][0].Label != "New Game" || ending.Buttons[0][1].Data != libraryPress {
		t.Fatalf("unexpected ending buttons: %+v", ending.Buttons)
	}
	if !slices.ContainsFunc(ops, func(op outboxOp) bool {
		return op.Op == "buttons" && len(op.Buttons) == 1 &&
			len(op.Buttons[0]) == 1 && op.Buttons[0][0].Data == "done"
	}) {
		t.Fatal("chosen menu was not reduced to the selected button")
	}
	for _, data := range []string{old.Buttons[1][0].Data, "back.1.1"} {
		if got := r.press(data, aliceDM, alice); got != noRewindText {
			t.Fatalf("old button %q returned %q", data, got)
		}
	}
	if got := r.press(ending.Buttons[0][0].Data, aliceDM, alice); got != "" {
		t.Fatalf("New Game returned %q", got)
	}
	r.clock.advance(time.Minute)
	if !slices.Contains(r.posts(), "Count 3, other 1.") {
		t.Fatal("New Game did not restart the story with saved milestones")
	}
}
