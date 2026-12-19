package main

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/robdevops/storyengine/story"
)

// TestPlayerLines: a line of StorySettings' player speaker is posted as
// the reader's own, "**You:** " and in italics, with no "typing…" before it,
// 2 seconds after the line before; the line after it waits only the
// pace's First, as after a pick. One just before a choice is posted on its own, not as the
// question.
func TestPlayerLines(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "you", `:: StorySettings
player speaker: me

:: StorySpeakers
bob: Bob

:: Start
<bob>Hi.</bob>
<me>Hello, Bob.</me>
<bob>Ready?</bob>
<me>Nearly.</me>
[[Go|End]]
[[Wait|End]]

:: End
Done.
`)
	r.restart(nil)
	r.story("you", aliceDM, alice, false)
	var posts []string
	var at []int // tenths of a second
	since := 0   // typing ops since the tick of the last post, which may type the line after it
	for i := 0; i < 600 && len(posts) < 5; i++ {
		before := r.typing
		r.clock.advance(100 * time.Millisecond)
		p := r.posts()
		if len(p) == 0 {
			since += r.typing - before
		}
		for _, x := range p {
			if (x == "**You:** _Hello, Bob._" || x == "**You:** _Nearly._") && since != 0 {
				t.Errorf("typing before %q", x)
			}
			at = append(at, i+1)
		}
		if len(p) > 0 {
			since = 0
		}
		posts = append(posts, p...)
	}
	if len(posts) < 5 || !slices.Equal(posts[:4], []string{"**Bob:** Hi.", "**You:** _Hello, Bob._", "**Bob:** Ready?", "**You:** _Nearly._"}) {
		t.Fatalf("posted %q", posts)
	}
	if at[1]-at[0] != 20 || at[3]-at[2] != 20 {
		t.Errorf("player lines not 2 seconds after the line before: %v", at)
	}
	// "**Bob:** Ready?" after the reader's line: the pace's First, as
	// after a pick.
	if want := int(story.DefaultTiming.First / (100 * time.Millisecond)); at[2]-at[1] > want+1 {
		t.Errorf("the line after a player line waits %d tenths, want at most %d", at[2]-at[1], want+1)
	}
	if posts[4] != "a. _Go_\nb. _Wait_" {
		t.Errorf("question %q", posts[4])
	}
}
