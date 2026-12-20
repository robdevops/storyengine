package main

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// afterStory is a story that ends at the first choice, with three posts
// after its ending, as an app's reminders to play again.
const afterStory = `:: Start
<<set $name to "Bob">>Hello, Alice.
<<choice [[Yes|End]]>> <<choice [[No|End]]>>

:: End
Bye.

:: StoryAfterEnd
[[delay 0.5h]]
[Play again, $name?]
[[delay 12h]]
[Still there?]
[[delay 1d]]
[Last call.]
`

// afterRig is a rig with afterStory, its clock at at, the night in UTC.
func afterRig(t *testing.T, at time.Time) *rig {
	r := newRig(t, nil)
	r.clock.now = at
	writeStory(t, filepath.Join(r.dir, "stories"), "late", afterStory)
	r.restart(nil)
	r.utc()
	return r
}

// utc sets the bot's time zone to UTC, and re-arms the timers of posts
// after an ending armed, as at a start, in the machine's.
func (r *rig) utc() {
	r.s.mu.Lock()
	r.s.loc = time.UTC
	for id, ch := range r.s.chats {
		if ch.Play == nil && ch.After != nil {
			r.s.armAfterLocked(id, ch)
		}
	}
	r.s.mu.Unlock()
}

// play plays afterStory to its ending, in a few seconds.
func (r *rig) play() {
	r.t.Helper()
	r.story("late", aliceDM, alice, true)
	r.clock.advance(10 * time.Second)
	r.pick("1", aliceDM, alice)
	r.clock.advance(20 * time.Second)
	r.ops()
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	if ch := r.s.chats[aliceDM]; ch.Play != nil || ch.After == nil {
		r.t.Fatal("not ended, or no posts after it")
	}
}

// afterPosts runs the clock on for d, and is when each post after an
// ending came due, after start, with its text.
func (r *rig) afterPosts(start time.Time, d time.Duration) (at []time.Duration, texts []string) {
	r.t.Helper()
	for end := r.clock.Now().Add(d); r.clock.Now().Before(end); {
		r.s.mu.Lock()
		due := r.s.laterAt(r.s.chats[aliceDM].After)
		r.s.mu.Unlock()
		r.clock.advance(10 * time.Minute)
		for _, o := range r.ops() {
			if o.Op == "post" && strings.HasPrefix(o.Text, "_[") && o.Text != "_[Waiting for your answer.]_" && o.Text != "_[user is away]_" { // not a question's reminder, nor a busy line
				if o.Silent {
					r.t.Errorf("post after the ending %q is silent", o.Text)
				}
				at, texts = append(at, due.Sub(start).Round(time.Minute)), append(texts, o.Text)
			}
		}
	}
	return at, texts
}

// TestAfterEnd: StoryAfterEnd's posts come after the ending, each after
// its delay and those before it, notifying, rendered as the story ended;
// one due past the posting window is dropped, never moved.
func TestAfterEnd(t *testing.T) {
	start := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	r := afterRig(t, start)
	r.play()
	at, texts := r.afterPosts(start, 3*24*time.Hour)
	want := []time.Duration{30 * time.Minute, 12*time.Hour + 30*time.Minute}
	if !slices.Equal(at, want) || !slices.Equal(texts, []string{"_[Play again, Bob?]_", "_[Still there?]_"}) {
		t.Fatalf("posts at %v %q, want %v", at, texts, want)
	}
	if strings.Contains(r.logs.String(), "Play again") {
		t.Errorf("story text reached the log:\n%s", r.logs)
	}
	if c := r.chatState(aliceDM); c.After != nil {
		t.Errorf("the post past the window kept: %+v", c.After)
	}
}

// TestAfterEndNight: a post due at night waits till 08:00, unless that
// is past the posting window, when it is dropped.
func TestAfterEndNight(t *testing.T) {
	start := time.Date(2026, 12, 13, 21, 45, 0, 0, time.UTC)
	r := afterRig(t, start)
	r.play()
	at, _ := r.afterPosts(start, 3*24*time.Hour)
	// 22:15 → 08:00; 10:15; the window ends at 21:40 the next day, so
	// the last, due the day after, is dropped.
	want := []time.Duration{10*time.Hour + 15*time.Minute, 12*time.Hour + 30*time.Minute}
	if !slices.Equal(at, want) {
		t.Fatalf("posts at %v, want %v", at, want)
	}

	// A post due at night, held till 08:00, past the window:
	// dropped.
	start = time.Date(2026, 12, 13, 23, 30, 0, 0, time.UTC)
	r = waitRig(t, start, afterSrc("1m", "20h", "10h"), time.Minute)
	at, _ = r.afterPosts(start, 3*24*time.Hour)
	// Ends 23:31; the first due 19:31 the next day; the window ends
	// 23:25 then; the second, due 05:31 after it, would wait till 08:00.
	want = []time.Duration{20*time.Hour + time.Minute}
	if !slices.Equal(at, want) {
		t.Fatalf("posts at %v, want %v", at, want)
	}
}

// TestAfterEndCancelled: playing again, or /story stop, ends the posts
// after an ending; the engine's restart doesn't, and a /story renews
// their posting window.
func TestAfterEndCancelled(t *testing.T) {
	start := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	r := afterRig(t, start)
	r.play()
	r.story("restart", aliceDM, alice, true)
	r.clock.advance(time.Minute)
	if at, _ := r.afterPosts(start, 2*24*time.Hour); len(at) != 0 {
		t.Fatalf("posts after playing again at %v", at)
	}

	r = afterRig(t, start)
	r.play()
	if got := words(r.story("stop", aliceDM, alice, true)); !strings.Contains(got, "no more reminders") {
		t.Errorf("stop says %q", got)
	}
	if at, _ := r.afterPosts(start, 2*24*time.Hour); len(at) != 0 {
		t.Fatalf("posts after a stop at %v", at)
	}

	r = afterRig(t, start)
	r.play()
	r.restart(nil)
	r.utc()
	r.clock.advance(20 * time.Minute) // the window from 09:20:30 on
	r.story("", aliceDM, alice, true)
	r.ops()
	at, _ := r.afterPosts(start, 3*24*time.Hour)
	if want := []time.Duration{30 * time.Minute, 12*time.Hour + 30*time.Minute}; !slices.Equal(at, want) {
		t.Fatalf("posts after a restart at %v, want %v", at, want)
	}
}

// afterSrc is a story that ends on its own after wait, with posts after
// its ending after each of delays, the first saying who spoke last.
func afterSrc(wait string, delays ...string) string {
	src := ":: StorySpeakers\nalice: Alice\n\n:: Start\n<alice>Hello, Bob.</alice>\n[[delay " + wait + "|End]]\n\n:: End\n<alice>Bye.</alice>\n\n:: StoryAfterEnd\n"
	for i, d := range delays {
		if i == 0 {
			src += "[[delay " + d + "]]\n[<<if _speaker is \"alice\">>Alice<<else>>Nobody<<endif>> waits.]\n"
		} else {
			src += "[[delay " + d + "]]\n[Post " + strconv.Itoa(i+1) + ".]\n"
		}
	}
	return src
}

// waitRig is a rig whose story "wait" is src, started at start in
// aliceDM and run on till a minute after its ending.
func waitRig(t *testing.T, start time.Time, src string, wait time.Duration) *rig {
	r := newRig(t, nil)
	r.clock.now = start
	writeStory(t, filepath.Join(r.dir, "stories"), "wait", src)
	r.restart(nil)
	r.utc()
	r.story("wait", aliceDM, alice, true)
	r.clock.advance(wait + time.Minute) // its posts left for afterPosts
	if c := r.chatState(aliceDM); c.Play != nil || !slices.Contains(c.Found["wait"], "End") {
		t.Fatalf("not ended: %+v", c)
	}
	return r
}

// TestAfterEndSpeaker: a post after an ending may use _speaker, the
// speaker of the last line as the story ended.
func TestAfterEndSpeaker(t *testing.T) {
	start := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	r := waitRig(t, start, afterSrc("1m", "0.5h"), time.Minute)
	if _, texts := r.afterPosts(start, 2*time.Hour); !slices.Equal(texts, []string{"_[Alice waits.]_"}) {
		t.Fatalf("posts %q", texts)
	}
}

// TestAfterEndLateEnding: a story that ends on its own near the end of
// the posting window posts nothing after the ending that would come
// under an hour after it, though moving it would put it in the past.
func TestAfterEndLateEnding(t *testing.T) {
	start := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	// It ends at 08:50 the next day; the window ends at 08:55.
	r := waitRig(t, start, afterSrc("23h50m", "0.5h", "12h"), 23*time.Hour+50*time.Minute)
	if at, texts := r.afterPosts(start, 3*24*time.Hour); len(at) != 0 {
		t.Fatalf("posts at %v %q", at, texts)
	}
	if c := r.chatState(aliceDM); c.After != nil {
		t.Errorf("posts kept %+v", c.After)
	}
}

// TestAfterEndPastWindow: one due past the window is not posted, nor any
// after it, though one before it was.
func TestAfterEndPastWindow(t *testing.T) {
	start := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	// Ends at 09:01; posts due 08:01 and 10:01 the next day; the window
	// ends at 08:55.
	r := waitRig(t, start, afterSrc("1m", "23h", "2h", "1h"), time.Minute)
	if _, texts := r.afterPosts(start, 3*24*time.Hour); !slices.Equal(texts, []string{"_[Alice waits.]_"}) {
		t.Fatalf("posts %q", texts)
	}
}

// TestAfterEndDown: of the posts that came due while the engine was
// down, only one is posted.
func TestAfterEndDown(t *testing.T) {
	start := time.Date(2026, 12, 13, 8, 0, 0, 0, time.UTC)
	r := afterRig(t, start)
	r.play() // posts due 08:30, 20:30; the window ends 07:55 the next day
	r.c.outbox(r.at)
	r.c.close()
	r.s.stopTimers()
	r.s.save()
	r.clock.now = r.clock.now.Add(12*time.Hour + 40*time.Minute) // 20:40, both due
	r.start(nil)
	r.utc()
	// Only one of the two due; the last, past the window, dropped.
	if _, texts := r.afterPosts(start, 2*24*time.Hour); !slices.Equal(texts, []string{"_[Play again, Bob?]_"}) {
		t.Fatalf("posts %q", texts)
	}
}

// TestAfterEndStoryGone: posts after an ending whose story is gone at a
// start are dropped.
func TestAfterEndStoryGone(t *testing.T) {
	r := afterRig(t, time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC))
	r.play()
	if err := os.Remove(filepath.Join(r.dir, "stories", "late.twee")); err != nil {
		t.Fatal(err)
	}
	r.restart(nil)
	if c := r.chatState(aliceDM); c.After != nil {
		t.Fatalf("posts kept %+v", c.After)
	}
}

// TestAfterEndMoved: posts after an ending go with their story to the id
// that names its old one in "formerly:".
func TestAfterEndMoved(t *testing.T) {
	start := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	r := afterRig(t, start)
	r.play()
	stories := filepath.Join(r.dir, "stories")
	os.Remove(filepath.Join(stories, "late.twee"))
	writeStory(t, stories, "later", afterStory+"\n:: StorySettings\nformerly: late\n")
	r.restart(nil)
	r.utc()
	if c := r.chatState(aliceDM); c.After == nil || c.After.Story != "later" {
		t.Fatalf("posts after the ending %+v", c.After)
	}
	if _, texts := r.afterPosts(start, time.Hour); !slices.Equal(texts, []string{"_[Play again, Bob?]_"}) {
		t.Fatalf("posts %q", texts)
	}
}

// TestAfterEndPastChoice: a past choice taken again, after the ending,
// ends the posts after it.
func TestAfterEndPastChoice(t *testing.T) {
	start := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	r := newRig(t, nil)
	r.clock.now = start
	writeStory(t, filepath.Join(r.dir, "stories"), "late", afterStory)
	r.restart(nil)
	r.utc()
	r.story("late", bobChat, alice, true)
	r.clock.advance(time.Minute)
	q := question(r.ops())
	if len(q.Buttons) != 2 {
		t.Fatalf("question %+v", q)
	}
	r.press(q.Buttons[0][0].Data, bobChat, bob)
	r.clock.advance(time.Minute)
	r.ops()
	if c := r.chatState(bobChat); c.Play != nil || c.After == nil {
		t.Fatalf("not ended, or no posts after it: %+v", c)
	}
	if got := r.press(q.Buttons[1][0].Data, bobChat, bob); got != "" {
		t.Fatalf("a past press %q", got)
	}
	if c := r.chatState(bobChat); c.After != nil {
		t.Fatalf("posts after a past choice %+v", c.After)
	}
}

// TestAfterEndPace: an ending's pace button, pressed, renews the posting
// window, as /story does.
func TestAfterEndPace(t *testing.T) {
	start := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	r := newRig(t, nil)
	r.clock.now = start
	writeStory(t, filepath.Join(r.dir, "stories"), "late", strings.Replace(afterStory, ":: End\n", ":: End\n[[delay 5s]]\n", 1))
	r.restart(nil)
	r.utc()
	r.story("late", aliceDM, alice, true)
	r.clock.advance(10 * time.Second)
	r.pick("1", aliceDM, alice)
	r.clock.advance(20 * time.Second)
	var pace string
	for _, o := range r.ops() {
		for _, row := range o.Buttons {
			for _, b := range row {
				if strings.HasPrefix(b.Data, "fast.") || strings.HasPrefix(b.Data, "normal.") {
					pace = b.Data
				}
			}
		}
	}
	if pace == "" {
		t.Fatal("no pace button at the ending")
	}
	r.clock.advance(20 * time.Minute)
	r.press(pace, aliceDM, alice)
	r.ops()
	if c := r.chatState(aliceDM); c.After == nil || !c.After.Active.Equal(r.clock.Now()) {
		t.Fatalf("window not renewed %+v", c.After)
	}
}
