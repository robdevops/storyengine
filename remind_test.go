package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/signalbot/addon"
)

// askedAt is when the question open in chat was posted.
func (r *rig) askedAt(chat string) time.Time {
	r.t.Helper()
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	p := r.s.chats[chat].Play
	if p == nil || !p.Open {
		r.t.Fatal("no question open")
	}
	return p.AskedAt
}

// until advances the clock to at, reading the ops on the way, as the bot
// does: the posts queued, and whether each notifies.
func (r *rig) until(at time.Time) (posts []string, loud []bool) {
	r.t.Helper()
	for r.clock.Now().Before(at) {
		r.clock.advance(min(at.Sub(r.clock.Now()), 30*time.Minute))
		for _, o := range r.ops() {
			if o.Op == "post" {
				posts, loud = append(posts, o.Text), append(loud, !o.Silent)
			}
		}
	}
	return posts, loud
}

// TestReminders: a question left unanswered is reminded of an hour after
// it is posted, and 23 hours after, each notifying; none comes once it
// is answered, nor after the story stops.
func TestReminders(t *testing.T) {
	r := newRig(t, nil)
	r.story("test", aliceDM, alice, true)
	r.clock.advance(time.Minute)
	r.ops()
	q := r.askedAt(aliceDM)
	if p, _ := r.until(q.Add(time.Hour - time.Second)); len(p) != 0 {
		t.Fatalf("before an hour %q", p)
	}
	if p, loud := r.until(q.Add(time.Hour)); !slices.Equal(p, []string{"_[Waiting for your answer.]_"}) || !loud[0] {
		t.Fatalf("an hour on %q %v", p, loud)
	}
	if p, _ := r.until(q.Add(23*time.Hour - time.Second)); len(p) != 0 {
		t.Fatalf("before 23 hours %q", p)
	}
	if p, loud := r.until(q.Add(23 * time.Hour)); !slices.Equal(p, []string{"_[Waiting for your answer.]_"}) || !loud[0] {
		t.Fatalf("23 hours on %q %v", p, loud)
	}
	if p, _ := r.until(q.Add(48 * time.Hour)); len(p) != 0 {
		t.Fatalf("after the second %q", p)
	}

	// Answered: none.
	r.story("restart", aliceDM, alice, true)
	r.clock.advance(time.Minute)
	r.ops()
	r.press("c.2.1.2", aliceDM, alice)
	if p, _ := r.until(r.clock.Now().Add(30 * time.Hour)); slices.Contains(p, "_[Waiting for your answer.]_") {
		t.Fatalf("a reminder after the answer %q", p)
	}
	// Stopped: none.
	r.story("restart", aliceDM, alice, true)
	r.clock.advance(time.Minute)
	r.ops()
	r.story("stop", aliceDM, alice, true)
	if p, _ := r.until(r.clock.Now().Add(30 * time.Hour)); len(p) != 0 {
		t.Fatalf("a reminder after a stop %q", p)
	}
	if strings.Contains(r.logs.String(), "Waiting for") {
		t.Errorf("story text reached the log:\n%s", r.logs)
	}
}

// TestReminderWindow: no reminder is posted past the posting window: the
// second comes 10 minutes before its end instead, if that is an hour or
// more after the first; else it, or both, are skipped.
func TestReminderWindow(t *testing.T) {
	for _, c := range []struct {
		delay string
		want  []time.Duration // after the start, the last use
	}{
		{"20h", []time.Duration{21 * time.Hour, postWindow - remindMargin}},
		{"22h", []time.Duration{23 * time.Hour}},
		{"23h", nil},
	} {
		t.Run(c.delay, func(t *testing.T) {
			r := newRig(t, nil)
			writeStory(t, filepath.Join(r.dir, "stories"), "late", ":: Start\nHello.\n[[delay "+c.delay+"|Ask]]\n:: Ask\n<<choice [[Yes|End]]>> <<choice [[No|End]]>>\n:: End\nBye.\n")
			r.restart(nil)
			r.story("late", aliceDM, alice, true)
			start := r.clock.Now()
			var got []time.Duration
			for r.clock.Now().Before(start.Add(3 * 24 * time.Hour)) {
				r.s.mu.Lock()
				due := r.s.chats[aliceDM].Play.remindAt() // what a reminder posted in this step was due at
				r.s.mu.Unlock()
				r.clock.advance(20 * time.Minute)
				for _, o := range r.ops() {
					if o.Op == "post" && o.Text == "_[Waiting for your answer.]_" {
						got = append(got, due.Sub(start).Round(time.Minute))
					}
				}
			}
			if !slices.Equal(got, c.want) {
				t.Fatalf("reminders at %v, want %v", got, c.want)
			}
		})
	}
}

// TestReminderRestart: the reminders survive a restart of the engine, and
// a story's StoryWaiting is posted, with its variables, in italics.
func TestReminderRestart(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "wait", `:: StoryInit
<<set $name = "Bob">>

:: StoryWaiting
[$name is waiting for you.]
<<set $name = "Alice">>

:: Start
Hello.
<<choice [[Yes|End]]>> <<choice [[No|End]]>>

:: End
Bye, $name.
`)
	r.restart(nil)
	r.story("wait", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	r.ops()
	q := r.askedAt(aliceDM)
	r.until(q.Add(30 * time.Minute))
	data, err := os.ReadFile(filepath.Join(r.dir, "story.json"))
	if err != nil || !strings.Contains(string(data), `"askedAt"`) {
		t.Fatalf("story.json: %v %s", err, data)
	}
	r.restart(nil)
	if p, loud := r.until(q.Add(time.Hour)); !slices.Equal(p, []string{"_[Bob is waiting for you.]_"}) || !loud[0] {
		t.Fatalf("after a restart %q", p)
	}
	r.pick("1", aliceDM, alice)
	if p, _ := r.until(r.clock.Now().Add(time.Minute)); !slices.Contains(p, "Bye, Bob.") {
		t.Fatalf("StoryWaiting changed a variable %q", p)
	}
}

// TestFastMode: /story fast opens once the chat has reached an ending of
// the story; then lines come 1.5 seconds apart and delays last 3, by
// STORY_SPEED, the busy line and typing as ever; /story normal ends it;
// it is saved, and only for a story whose ending the chat has reached.
func TestFastMode(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "other", ":: Start\nHello there, Alice.\nHello there, Bob.\n")
	r.restart(nil)
	const closed = "Fast mode opens once you've reached an ending."
	if got := words(r.story("fast", aliceDM, alice, false)); got != closed {
		t.Errorf("with no story %q", got)
	}
	r.story("test", aliceDM, alice, false)
	if got := words(r.story("fast", aliceDM, alice, false)); got != closed {
		t.Errorf("before an ending %q", got)
	}
	r.clock.advance(time.Minute)
	r.pick("2", aliceDM, alice)
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) == 0 || p[len(p)-1] != "— The End —\n1 of 2 endings found.\n/story restart to play again.\n/story fast for fast mode." {
		t.Fatalf("the ending %q", p)
	}
	if got := words(r.story("fast", aliceDM, alice, false)); !strings.HasPrefix(got, "⏩ Fast mode") {
		t.Fatalf("/story fast %q", got)
	}
	r.restart(nil) // fast mode is saved

	r.story("restart", aliceDM, alice, false)
	r.typing = 0
	r.clock.advance(2 * time.Second)
	if p := r.posts(); !slices.Equal(p, []string{"Line one."}) {
		t.Fatalf("the first line %q", p)
	}
	r.clock.advance(1499 * time.Millisecond)
	if p := r.posts(); len(p) != 0 {
		t.Fatalf("a line too soon %q", p)
	}
	r.clock.advance(time.Millisecond)
	if p := r.posts(); len(p) != 1 || !strings.HasPrefix(p[0], "Line two.") {
		t.Fatalf("the question %q", p)
	}
	r.pick("1", aliceDM, alice)
	r.clock.advance(1500 * time.Millisecond)
	if p := r.posts(); !slices.Equal(p, []string{"You went left."}) {
		t.Fatalf("after the pick %q", p)
	}
	r.clock.advance(time.Second) // the delay starts: 3 seconds, its busy line posted
	if p := r.posts(); !slices.Equal(p, []string{"_[user is away]_"}) {
		t.Fatalf("at the delay %q", p)
	}
	r.clock.advance(4499 * time.Millisecond)
	if p := r.posts(); len(p) != 0 {
		t.Fatalf("during the delay %q", p)
	}
	r.clock.advance(time.Millisecond)
	if p := r.posts(); !slices.Equal(p, []string{"You remember the left path."}) {
		t.Fatalf("after the delay %q", p)
	}
	if r.typing == 0 {
		t.Error("no typing in fast mode")
	}
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) == 0 || !strings.HasSuffix(p[len(p)-1], "/story normal for the normal pace.") {
		t.Fatalf("the ending in fast mode %q", p)
	}

	// Another story, whose ending the chat hasn't reached: the usual pace.
	r.story("other", aliceDM, alice, false)
	r.clock.advance(2 * time.Second)
	r.posts()
	r.clock.advance(2 * time.Second)
	if p := r.posts(); len(p) != 0 {
		t.Fatalf("fast in another story %q", p)
	}

	// /story normal, and /story slow, end it.
	for _, arg := range []string{"normal", "slow"} {
		r.story("test", aliceDM, alice, false)
		if got := words(r.story("fast", aliceDM, alice, false)); !strings.HasPrefix(got, "⏩ Fast mode") {
			t.Fatalf("/story fast again %q", got)
		}
		if got := words(r.story(arg, aliceDM, alice, false)); got != "▶️ Normal pace." {
			t.Fatalf("/story %s %q", arg, got)
		}
		r.s.mu.Lock()
		fast := r.s.chats[aliceDM].Fast
		r.s.mu.Unlock()
		if fast {
			t.Fatalf("/story %s left fast mode on", arg)
		}
		r.story("other", aliceDM, alice, false)
	}

	// By STORY_SPEED, and a wait on is cut to fast mode's.
	r.restart(map[string]string{"STORY_SPEED": "0.5"})
	r.story("test", aliceDM, alice, false)
	r.story("fast", aliceDM, alice, false)
	r.ops()
	r.clock.advance(time.Second)
	r.clock.advance(750 * time.Millisecond)
	if p := r.posts(); len(p) != 2 {
		t.Fatalf("at speed 0.5 %q", p)
	}
	r.pick("1", aliceDM, alice)
	r.story("normal", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	if p := r.posts(); !slices.Equal(p, []string{"You went left.", "_[user is away]_"}) {
		t.Fatalf("a normal delay %q", p)
	}
	r.story("fast", aliceDM, alice, false)
	r.clock.advance(2250 * time.Millisecond) // the wait's 1.5 seconds, and the line's 0.75
	if p := r.posts(); !slices.Equal(p, []string{"You remember the left path."}) {
		t.Fatalf("the wait not cut %q", p)
	}
}

// TestFastButton: an ending's pace button, after Restart, turns fast mode
// on and shows the other; only the latest ending's works; the grid fits.
func TestFastButton(t *testing.T) {
	r := newRig(t, nil)
	r.story("test", group, alice, true)
	end := r.endOf()
	if why := checkButtons(end.Buttons); why != "" || end.Buttons[0][1] != (addon.Button{Label: "⏩ Fast mode", Data: "fast.1"}) {
		t.Fatalf("the ending %s %+v", why, end.Buttons)
	}
	if got := r.press("fast.1", group, bob); got != "" {
		t.Fatalf("press %q", got)
	}
	ops := r.ops()
	if len(ops) != 1 || ops[0].Op != "buttons" || ops[0].Post != end.ID || ops[0].Text != end.Text ||
		len(ops[0].Buttons[0]) != 2 || ops[0].Buttons[0][0] != end.Buttons[0][0] ||
		ops[0].Buttons[0][1] != (addon.Button{Label: "▶️ Normal pace", Data: "normal.1"}) {
		t.Fatalf("after the press %+v", ops)
	}
	if got := r.press("normal.1", group, bob); got != "" {
		t.Fatalf("press normal %q", got)
	}
	if ops := r.ops(); len(ops) != 1 || ops[0].Buttons[0][1] != (addon.Button{Label: "⏩ Fast mode", Data: "fast.1"}) {
		t.Fatalf("after normal %+v", ops)
	}
	r.press("fast.1", group, bob)
	r.ops()
	r.press("restart.1", group, bob)
	r.ops()
	if got := r.press("normal.1", group, bob); got != "That button is out of date." {
		t.Errorf("an older ending's %q", got)
	}
	if got := r.press("fast", group, bob); got != "That button is out of date." {
		t.Errorf("one with no run %q", got)
	}
	end = r.endOf()
	if end.Buttons[0][1] != (addon.Button{Label: "▶️ Normal pace", Data: "normal.2"}) {
		t.Fatalf("the ending in fast mode %+v", end.Buttons)
	}
}

// TestReminderDowntime: reminders that came due while the engine was down
// come as one, not one after another.
func TestReminderDowntime(t *testing.T) {
	r := newRig(t, nil)
	r.story("test", aliceDM, alice, true)
	r.clock.advance(time.Minute)
	r.ops()
	q := r.askedAt(aliceDM)
	r.c.outbox(r.at)
	r.c.close()
	r.s.stopTimers()
	r.s.save()
	r.clock.advance(23*time.Hour + 30*time.Minute) // down past both
	r.start(nil)
	if p, loud := r.until(r.clock.Now().Add(time.Minute)); !slices.Equal(p, []string{"_[Waiting for your answer.]_"}) || !loud[0] {
		t.Fatalf("after the downtime %q", p)
	}
	if p, _ := r.until(q.Add(48 * time.Hour)); len(p) != 0 {
		t.Fatalf("another reminder %q", p)
	}
}

// TestNoTypingPastWindow: a line due past the posting window shows no
// "typing…": it waits for /story.
func TestNoTypingPastWindow(t *testing.T) {
	r := newRig(t, nil)
	r.story("test", aliceDM, alice, true)
	r.ops()
	r.s.mu.Lock()
	p := r.s.chats[aliceDM].Play
	p.Active = r.clock.Now().Add(time.Second - postWindow)
	r.s.armLocked(aliceDM, p)
	r.s.mu.Unlock()
	r.typing = 0
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) != 0 || r.typing != 0 {
		t.Fatalf("past the window: posts %q, %d typing", p, r.typing)
	}
	r.s.mu.Lock()
	paused := r.s.chats[aliceDM].Play.Paused
	r.s.mu.Unlock()
	if !paused {
		t.Fatal("not paused")
	}
}
