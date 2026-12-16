package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/robdevops/storyengine/story"
)

// keptStory counts its plays in $count, which StorySettings keeps, and
// in $other, which it doesn't.
const keptStory = `:: StorySettings
kept: $count

:: StoryCheckpoints
[[Middle|Middle]]

:: Start
<<set $count to $count + 1>><<set $other to $other + 1>>Count <<print $count>>, other <<print $other>>.
[[Middle]]

:: Middle
<<set $count to $count + 1>>Middle <<print $count>>.
Which way?
[[Left|End]]
[[Right|End]]

:: End
Bye.
`

// TestKeptVars: a variable StorySettings' "kept:" names keeps its value
// across playthroughs, through a restart of the story, a rewind and a
// restart of the bot; any other starts afresh.
func TestKeptVars(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "kept", keptStory)
	r.restart(nil)
	play := func(want ...string) {
		t.Helper()
		r.clock.advance(time.Minute)
		if p := r.posts(); len(p) < len(want) || !slices.Equal(p[:len(want)], want) {
			t.Fatalf("posts %q, want %q first", p, want)
		}
	}
	r.story("kept", aliceDM, alice, false)
	play("Count 1, other 1.", "Middle 2.")
	r.pick("1", aliceDM, alice)
	play("Bye.")
	if k := r.chatState(aliceDM).Kept["kept"]; story.Format(k["count"]) != "2" || len(k) != 1 {
		t.Errorf("kept %v", k)
	}

	r.story("restart", aliceDM, alice, false)
	play("Count 3, other 1.", "Middle 4.")
	r.story("rewind", aliceDM, alice, false) // to Middle, entered with 3: the 4 is kept
	play("Middle 5.")

	r.restart(nil)
	r.story("restart", aliceDM, alice, false)
	play("Count 6, other 1.")

	// Each passage entered keeps it as it is then.
	r.clock.advance(time.Minute)
	r.posts()
	r.pick("2", aliceDM, alice)
	play("Bye.")
	if k := r.chatState(aliceDM).Kept["kept"]; story.Format(k["count"]) != "7" {
		t.Errorf("kept at the end %v", k)
	}
}

// TestKeptMoved: a story's kept variables move with its saves to the
// id StorySettings' "formerly:" gives it.
func TestKeptMoved(t *testing.T) {
	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	writeStory(t, stories, "kept", keptStory)
	r.restart(nil)
	r.story("kept", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	r.pick("1", aliceDM, alice)
	r.clock.advance(time.Minute)
	r.posts()
	if err := os.Remove(filepath.Join(stories, "kept.twee")); err != nil {
		t.Fatal(err)
	}
	writeStory(t, stories, "counted", keptStory+"\n:: StorySettings\nkept: $count\nformerly: kept\n")
	r.restart(nil)
	c := r.chatState(aliceDM)
	if k := c.Kept["counted"]; story.Format(k["count"]) != "2" || c.Kept["kept"] != nil {
		t.Errorf("kept after the move %v\n%s", c.Kept, r.logs)
	}
	r.story("counted", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) == 0 || p[0] != "Count 3, other 1." {
		t.Errorf("posts %q", p)
	}
}

// TestKeptPastChoice: a past choice, pressed after an ending, plays on
// with the kept variables as last saved, not as they were at the
// question, and saves them again as it goes.
func TestKeptPastChoice(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "steps", `:: StorySettings
kept: $k

:: Start
<<set $k += 1>><<set $n += 1>>
Hello: $k, $n.
<<choice [[Up|Up]]>> | <<choice [[Down|Down]]>>

:: Up
<<set $k += 1>><<set $n += 1>>
Up: $k, $n.

:: Down
<<set $k += 1>><<set $n += 1>>
Down: $k, $n.
`)
	r.restart(nil)
	r.story("steps", bobChat, alice, true)
	r.clock.advance(time.Minute)
	if q := question(r.ops()); q.Text != "Hello: 1, 1." {
		t.Fatalf("the question %+v", q)
	}
	r.press("c.1.1.1", bobChat, bob)
	r.clock.advance(time.Minute)
	if p := postTexts(r.ops()); !slices.Contains(p, "Up: 2, 2.") {
		t.Fatalf("up %q", p)
	}
	if got := r.press("c.1.1.2", bobChat, bob); got != "" {
		t.Fatalf("a past press after an ending: %q", got)
	}
	r.clock.advance(time.Minute)
	if p := postTexts(r.ops()); !slices.Contains(p, "Down: 3, 2.") {
		t.Errorf("down %q", p)
	}
	if k := r.chatState(bobChat).Kept["steps"]; story.Format(k["k"]) != "3" {
		t.Errorf("kept %v", k)
	}
}
