package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/storyengine/story"
)

// waitFor runs r's clock on in steps of 100ms until text is posted,
// at most for d, and is when it was.
func (r *rig) waitFor(text string, d time.Duration) time.Time {
	r.t.Helper()
	for end := r.clock.Now().Add(d); r.clock.Now().Before(end); {
		r.clock.advance(100 * time.Millisecond)
		if slices.Contains(r.posts(), text) {
			return r.clock.Now()
		}
	}
	r.t.Fatalf("%q never posted", text)
	return time.Time{}
}

// timeline runs r's clock on for d in steps of 100ms, and is what was
// queued at each step, as "1.5s typing" or "3s Hi, Bob.", timed from
// start.
func (r *rig) timeline(start time.Time, d time.Duration) []string {
	r.t.Helper()
	var out []string
	for end := r.clock.Now().Add(d); r.clock.Now().Before(end); {
		r.clock.advance(100 * time.Millisecond)
		p := r.c.outbox(r.at)
		r.at = p.Cursor
		at := r.clock.Now().Sub(start)
		for _, o := range p.Ops {
			switch o.Op {
			case "typing":
				out = append(out, fmt.Sprintf("%v typing", at))
			case "post":
				out = append(out, fmt.Sprintf("%v %s", at, o.Text))
			}
		}
	}
	return out
}

// upTo is events up to and including the first that ends with text.
func upTo(events []string, text string) []string {
	if i := slices.IndexFunc(events, func(e string) bool { return strings.HasSuffix(e, " "+text) }); i >= 0 {
		return events[:i+1]
	}
	return events
}

// TestTypingPosts: each line after a <<typing>> comes its idle and its
// typing after the line before it, whatever the lines' lengths, with
// "typing…" shown from the start of its typing.
func TestTypingPosts(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "typed", ":: Start\nHello.\n<<typing 1s after 2s>>Hi, Bob, how was the long walk home last night?\n<<typing 2s>>Good.\n<<typing 0.5s after 4s>>Bye.\n")
	r.restart(nil)
	r.story("typed", aliceDM, alice, false)
	start := r.waitFor("Hello.", time.Minute)
	got := upTo(r.timeline(start, time.Minute), "Bye.")
	want := []string{
		"2s typing", "3s Hi, Bob, how was the long walk home last night?",
		"3s typing", "5s Good.",
		"9s typing", "9.5s Bye.",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// TestTypingAfterDelay: a passage's first line after a delay waits its
// own spans once the delay ends, not coming as it ends.
func TestTypingAfterDelay(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "typed", ":: Start\nHello.\n[[delay 1m|Next]]\n\n:: Next\n<<typing 1s after 2s>>Hi, Bob.\n")
	r.restart(nil)
	r.story("typed", aliceDM, alice, false)
	start := r.waitFor("Hello.", time.Minute)
	got := upTo(r.timeline(start, 2*time.Minute), "Hi, Bob.")
	// "Hello.": 2.2s to read, then the minute, then the line's 3s.
	if len(got) == 0 || got[len(got)-1] != "1m5.2s Hi, Bob." {
		t.Errorf("got %q", got)
	}
}

// TestTypingFast: in fast mode a line's own wait is cut as the chat's
// wait is, its typing in proportion.
func TestTypingFast(t *testing.T) {
	st, err := story.Parse(strings.NewReader(":: Start\n<<typing 6s after 2s>>Hi, Bob.\n<<typing 1s>>Bye.\n"), "typed")
	if err != nil {
		t.Fatal(err)
	}
	res, err := st.Render(st.Passages["Start"], story.Vars{}, story.Visits{"Start": 1})
	if err != nil {
		t.Fatal(err)
	}
	lines := playLines(res)
	r := newDraftRig(t, false, func(t *story.Turn) {})
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	if w, ty := r.s.linePause("chat", false, "Hello.", lines[0]); w != 8*time.Second || ty != 6*time.Second {
		t.Errorf("normal %v %v", w, ty)
	}
	if w, ty := r.s.linePause("chat", true, "Hello.", lines[0]); w != fastLine || ty != fastLine*6/8 {
		t.Errorf("fast %v %v", w, ty)
	}
	if w, ty := r.s.linePause("chat", true, "Hi, Bob.", lines[1]); w != time.Second || ty != time.Second {
		t.Errorf("fast, short %v %v", w, ty)
	}
}

// TestTypingRestart: a play saved during a line's own wait, a restart
// in its idle part, carries on at the same due time.
func TestTypingRestart(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "typed", ":: Start\nHello.\n<<typing 10s after 20s>>Hi, Bob.\n")
	r.restart(nil)
	r.story("typed", aliceDM, alice, false)
	start := r.waitFor("Hello.", time.Minute)
	got := r.timeline(start, 15*time.Second)
	r.restart(nil)
	got = append(got, upTo(r.timeline(start, 30*time.Second), "Hi, Bob.")...)
	// "typing…" is shown again 9s in, as a chat shows it for 10s at most.
	if want := []string{"20s typing", "29s typing", "30s Hi, Bob."}; !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}
