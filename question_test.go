package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/signalbot/addon"
)

const (
	timerQuestionText = "Do you want to enable disappearing messages?\n\na. _Yes, after 1 week_\nb. _No_"
	testStart         = "Starting 📖 Test Run\nSend /story stop to stop playing."
	week              = 604800
)

// timerRig is a rig on Signal, whose bot can turn on a DM's timer.
func timerRig(t *testing.T) *rig {
	t.Helper()
	r := newRig(t, nil)
	r.caps = addon.Capability{Network: "signal", Reports: true, DMFromGroups: true}
	r.restart(nil)
	return r
}

// timed is a context from Alice's DM whose timer is secs.
func (r *rig) timed(secs int64) callContext {
	c := from(aliceDM, alice, r.clock.Now())
	c.SetTimer, c.Timer = true, &secs
	return c
}

func (r *rig) timedStory(args string, secs int64) toolResult {
	r.t.Helper()
	return r.c.tool(storyTool, map[string]string{"args": args}, r.timed(secs))
}

func (r *rig) timedReply(text string, secs int64) toolResult {
	r.t.Helper()
	return r.c.tool(replyTool, map[string]string{"text": text}, r.timed(secs))
}

// Starting a story asks first, once in the chat, whether to turn on its
// disappearing messages, and the story starts right after the answer.
func TestTimerQuestion(t *testing.T) {
	for answer, yes := range map[string]bool{"A": true, "a.": true, " Yes! ": true, "y": true, "1": true, "B": false, "(b)": false, "NO": false, "n.": false} {
		r := timerRig(t)
		if got := words(r.timedStory("", 0)); strings.Contains(got, "isappearing") {
			t.Errorf("the list %q", got)
		}
		res := r.timedStory("test", 0)
		if words(res) != timerQuestionText || res.Meta == nil || res.Meta.Watch == nil || res.Meta.Watch.Until != r.clock.Now().Add(5*time.Minute).Format(time.RFC3339) {
			t.Fatalf("the question %+v", res)
		}
		asked := res.Meta.Watch.ID
		if r.clock.advance(time.Minute); r.chatState(aliceDM).Play != nil || len(r.ops()) != 0 {
			t.Fatal("started before the answer")
		}
		res = r.timedReply(answer, 0)
		ch := r.chatState(aliceDM)
		if ch.Play == nil || ch.Play.Story != "test" || !ch.TimerAsked || res.Meta == nil || res.Meta.Watch == nil || res.Meta.Watch.ID != ch.Play.watchName() {
			t.Fatalf("%q: %+v, %+v", answer, ch, res)
		}
		var kinds []string
		for _, o := range r.ops() {
			kinds = append(kinds, o.Op)
			switch o.Op {
			case "unwatch":
				if o.Watch != asked {
					t.Errorf("unwatched %q", o.Watch)
				}
			case "timer":
				if o.Timer != week || o.Chat != aliceDM {
					t.Errorf("the timer %+v", o)
				}
			case "post":
				if o.Text != testStart {
					t.Errorf("posted %q", o.Text)
				}
			}
		}
		want := []string{"unwatch", "post"}
		if yes {
			want = []string{"unwatch", "timer", "post"}
		}
		if !slices.Equal(kinds, want) {
			t.Fatalf("%q: ops %q, want %q", answer, kinds, want)
		}

		// Never again: after a stop, a reset and a restart.
		r.timedStory("reset", 0)
		r.restart(nil)
		if got := words(r.timedStory("test", 0)); got != testStart {
			t.Errorf("asked again: %q", got)
		}
		if got := words(r.timedStory("", 0)); got != "Resuming 📖 Test Run" {
			t.Errorf("resuming %q", got)
		}
	}
}

// After an answer that is neither, the story starts, nothing set, and the
// next one asks.
func TestTimerUnclear(t *testing.T) {
	r := timerRig(t)
	writeStory(t, filepath.Join(r.dir, "stories"), "walk", ":: Start\nAlice walks.\n[[Go|Start]]\n")
	r.restart(nil)
	r.timedStory("test", 0)
	r.timedReply("hmm", 0)
	if ch := r.chatState(aliceDM); ch.Play == nil || ch.TimerAsked {
		t.Fatalf("after an unclear answer %+v", ch)
	}
	if got := r.posts(); !slices.Equal(got, []string{testStart}) {
		t.Errorf("posts %q", got)
	}
	// With a story on, the question still takes the next message.
	r.clock.advance(time.Minute) // its choice is open
	r.ops()
	res := r.timedStory("walk", 0)
	if words(res) != timerQuestionText || res.Meta.Watch.ID != r.chatState(aliceDM).Pending.Watch {
		t.Fatalf("the next story %+v", res)
	}
	r.timedReply("b", 0)
	if ch := r.chatState(aliceDM); ch.Play == nil || ch.Play.Story != "walk" || !ch.TimerAsked {
		t.Errorf("after no: %+v", ch)
	}
}

// The question lapses after 5 minutes, and /story takes it back.
func TestTimerLapses(t *testing.T) {
	r := timerRig(t)
	r.timedStory("test", 0)
	r.clock.advance(5 * time.Minute)
	r.timedReply("a", 0)
	if ch := r.chatState(aliceDM); ch.Play != nil || ch.TimerAsked || len(r.ops()) != 0 {
		t.Fatalf("a late answer: %+v", ch)
	}
	r.timedStory("test", 0)
	r.timedStory("stop", 0)
	r.ops()
	r.timedReply("a", 0)
	if ch := r.chatState(aliceDM); ch.Play != nil || ch.TimerAsked || len(r.ops()) != 0 {
		t.Fatalf("after /story stop: %+v", ch)
	}
	if got := words(r.timedStory("test", 0)); got != timerQuestionText {
		t.Errorf("then %q", got)
	}
	// Turned on by hand meanwhile: a yes only starts the story.
	r.timedReply("yes", 3600)
	for _, o := range r.ops() {
		if o.Op == "timer" {
			t.Error("set over a timer on")
		}
	}
	if ch := r.chatState(aliceDM); ch.Play == nil || !ch.TimerAsked {
		t.Errorf("not started: %+v", ch)
	}
}

// No question where the timer is on, or the bot can't set it: an older
// one, or one that takes no reply watch.
func TestTimerNotAsked(t *testing.T) {
	r := timerRig(t)
	if got := words(r.timedStory("test", 86400)); got != testStart {
		t.Errorf("already on: %q", got)
	}
	r = newRig(t, nil)
	r.c.close()
	r.c = connectCaps(t, r.s, addon.Capability{Network: "signal", Reports: true}, nil)
	if got := words(r.timedStory("test", 0)); got != testStart {
		t.Errorf("no reply watches: %q", got)
	}
	r = newRig(t, nil)
	if got := words(r.story("test", aliceDM, alice, false)); got != testStart {
		t.Errorf("no timers: %q", got)
	}
}

// The language question comes first, then the timer's, then the story in
// that language.
func TestTimerAfterLanguage(t *testing.T) {
	r := timerRig(t)
	r.writeTales("tale_en", "tale_de")
	lang := r.timedStory("Alice and Bob", 0)
	r.clock.advance(time.Second)
	res := r.timedReply("de", 0)
	if got := r.posts(); !slices.Equal(got, []string{timerQuestionText}) || r.chatState(aliceDM).Play != nil || res.Meta == nil || res.Meta.Watch == nil || res.Meta.Watch.ID == lang.Meta.Watch.ID {
		t.Fatalf("after the language %q, %+v", got, res)
	}
	r.timedReply("no", 0)
	if ch := r.chatState(aliceDM); ch.Play == nil || ch.Play.Story != "tale_de" || ch.Lang != "de" {
		t.Errorf("started %+v", ch)
	}
	r = timerRig(t)
	r.writeTales("tale_en", "tale_de")
	r.timedStory("Alice and Bob de", 0)
	r.timedReply("no", 0)
	if ch := r.chatState(aliceDM); ch.Play == nil || ch.Play.Story != "tale_de" || ch.Lang != "de" {
		t.Errorf("named with its language: %+v", ch)
	}
}

// A story started in a group asks in the sender's DM; the report of the
// question's post brings the watch for its answer.
func TestTimerFromGroup(t *testing.T) {
	r := timerRig(t)
	ask := func() outboxOp {
		t.Helper()
		ctx := from(group, alice, r.clock.Now())
		ctx.DM, ctx.SetTimer = aliceDM, true
		if res := r.c.tool(storyTool, map[string]string{"args": "test"}, ctx); !empty(res) {
			t.Fatalf("the group's answer %+v", res)
		}
		op := handoffOf(t, r.ops())
		if op.Chat != aliceDM || op.Text != timerQuestionText {
			t.Fatalf("the DM's post %+v", op)
		}
		return op
	}
	r.report(ask().ID, aliceDM, false, addon.ReportFailed)
	if r.hasChat(aliceDM) {
		t.Error("kept a DM that never opened")
	}
	r.ops()
	r.clock.advance(2 * time.Minute)
	res := r.report(ask().ID, aliceDM, true, "")
	if res.Meta == nil || res.Meta.Watch == nil || r.chatState(aliceDM).Play != nil {
		t.Fatalf("the report's result %+v", res)
	}
	r.timedStory("", 0) // any /story there takes it back
	r.timedReply("no", 0)
	if ch := r.chatState(aliceDM); ch.Play != nil || ch.TimerAsked {
		t.Errorf("answered after the list: %+v", ch)
	}
	r.clock.advance(2 * time.Minute)
	r.ops()
	r.report(ask().ID, aliceDM, true, "")
	r.timedReply("no", 0)
	if ch := r.chatState(aliceDM); ch.Play == nil || ch.Play.Story != "test" || ch.Play.Paused || !ch.TimerAsked {
		t.Errorf("after the answer %+v", ch)
	}
}

// TestQuestionKept: a question outlives the story on when it was asked,
// whose watch ends with it, and a restart.
func TestQuestionKept(t *testing.T) {
	r := timerRig(t)
	writeStory(t, filepath.Join(r.dir, "stories"), "walk", ":: Start\nAlice walks.\n[[delay 90s|Gate]]\n\n:: Gate\nBob greets Alice at the gate.\n")
	r.restart(nil)
	r.timedStory("walk", 86400)
	r.clock.advance(time.Minute)
	r.ops()
	asked := r.timedStory("test", 0).Meta.Watch.ID
	r.clock.advance(2 * time.Minute)
	if ch := r.chatState(aliceDM); ch.Play != nil {
		t.Fatalf("still playing %+v", ch.Play)
	}
	for _, o := range r.ops() {
		if o.Op == "unwatch" && o.Watch == asked {
			t.Error("the story's end took the question's watch")
		}
	}
	r.restart(nil)
	r.timedReply("yes", 0)
	if ch := r.chatState(aliceDM); ch.Play == nil || ch.Play.Story != "test" {
		t.Errorf("after the answer %+v", ch)
	}

	r = timerRig(t)
	r.writeTales("tale_en", "tale_de")
	r.timedStory("Alice and Bob", 0)
	r.restart(nil)
	r.timedReply("de", 0)
	if got := r.posts(); !slices.Equal(got, []string{timerQuestionText}) {
		t.Errorf("the language after a restart: %q", got)
	}
}

// TestQuestionLapsedResume: a story resumed from a group after a question
// in the DM lapsed asks for the play's own watch, not the question's.
func TestQuestionLapsedResume(t *testing.T) {
	r := timerRig(t)
	writeStory(t, r.s.cfg.StoryDir, "second", strings.Replace(testStory, "The Test", "Second", 1))
	r.restart(nil)
	r.story("test", aliceDM, alice, true)
	r.clock.advance(time.Minute)
	if got := words(r.timedStory("second", 0)); got != timerQuestionText {
		t.Fatalf("the question %q", got)
	}
	r.clock.advance(49 * time.Hour)
	r.ops()
	ctx := from(group, alice, r.clock.Now())
	ctx.DM = aliceDM
	r.c.tool(storyTool, map[string]string{"args": ""}, ctx)
	res := r.report(handoffOf(t, r.ops()).ID, aliceDM, true, "")
	want := r.clock.Now().Add(watchFor).Format(time.RFC3339)
	if res.Meta == nil || res.Meta.Watch == nil || res.Meta.Watch.ID != r.playOf(aliceDM).watchName() || res.Meta.Watch.Until != want {
		t.Fatalf("the report's result %+v", res.Meta)
	}
}
