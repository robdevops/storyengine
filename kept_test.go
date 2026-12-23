package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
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

func TestResetErasesStoryProgress(t *testing.T) {
	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	writeStory(t, stories, "relay", ":: StoryTitle\nStart the Relay\n\n"+keptStory)
	writeStory(t, stories, "garden", keptStory)
	r.restart(nil)
	finish := func(id string) {
		t.Helper()
		r.story(id, aliceDM, alice, true)
		r.clock.advance(time.Minute)
		r.posts()
		r.pick("1", aliceDM, alice)
		r.clock.advance(time.Minute)
		r.posts()
	}

	finish("garden")
	finish("relay")
	ch := r.chatState(aliceDM)
	if len(ch.Found["relay"]) != 1 || ch.Back == nil || ch.EndPost == "" || len(ch.Asked) == 0 {
		t.Fatalf("test did not establish saved ending and choice history: %+v", ch)
	}
	resp := r.story(`"Start the Relay" reset`, aliceDM, alice, true)
	if got := words(resp); got != "_[Progress erased for Start the Relay. Start it again from /story.]_" {
		t.Fatalf("reset response %q", got)
	}
	r.restart(nil)
	ch = r.chatState(aliceDM)
	if len(ch.Kept["relay"]) != 0 || len(ch.Found["relay"]) != 0 || ch.Back != nil || ch.EndPost != "" ||
		slices.ContainsFunc(ch.Asked, func(a asked) bool { return a.Story == "relay" }) {
		t.Fatalf("reset left saved progress behind: %+v", ch)
	}
	if len(ch.Found["garden"]) != 1 || story.Format(ch.Kept["garden"]["count"]) != "2" {
		t.Fatalf("reset touched the other story: %+v", ch)
	}

	r.story("relay", aliceDM, alice, true)
	r.clock.advance(time.Minute)
	if posts := r.posts(); !slices.Contains(posts, "Count 1, other 1.") {
		t.Fatalf("expected a fresh start, got %q", posts)
	}
	r.story("relay reset", aliceDM, alice, true)
	ch = r.chatState(aliceDM)
	if ch.Play != nil || len(ch.Kept["relay"]) != 0 {
		t.Fatalf("reset left an active playthrough: %+v", ch)
	}
	for _, command := range []string{`reset "Start the Relay`, `reset "Start the Relay"`, "reset Start the Relay"} {
		finish("relay")
		if got := words(r.story(command, aliceDM, alice, true)); got != words(resp) {
			t.Fatalf("%q produced %q", command, got)
		}
		ch = r.chatState(aliceDM)
		if len(ch.Kept["relay"]) != 0 || len(ch.Found["relay"]) != 0 || len(ch.Found["garden"]) != 1 {
			t.Fatalf("%q erased the wrong progress: %+v", command, ch)
		}
	}
}

// TestResetAlone: /story reset with no name erases the story on, and
// nothing with none on.
func TestResetAlone(t *testing.T) {
	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	writeStory(t, stories, "relay", ":: StoryTitle\nStart the Relay\n\n"+keptStory)
	writeStory(t, stories, "garden", keptStory)
	r.restart(nil)
	for _, id := range []string{"garden", "relay"} {
		r.story(id, aliceDM, alice, true)
		r.clock.advance(time.Minute)
		r.posts()
		r.pick("1", aliceDM, alice)
		r.clock.advance(time.Minute)
		r.posts()
	}
	if got := words(r.story("reset", aliceDM, alice, true)); !strings.Contains(got, "No story is on") {
		t.Fatalf("with no story on: %q", got)
	}
	if ch := r.chatState(aliceDM); len(ch.Found["relay"]) != 1 || len(ch.Found["garden"]) != 1 {
		t.Fatalf("with no story on, it erased %v", ch.Found)
	}
	r.story("relay", aliceDM, alice, true)
	if !empty(r.groupStory("reset", alice, aliceDM, "")) {
		t.Fatal("a reset in a group has an answer")
	}
	if got := words(r.story(" Reset ", aliceDM, alice, true)); got != "_[Progress erased for Start the Relay. Start it again from /story.]_" {
		t.Fatalf("reset: %q", got)
	}
	if ch := r.chatState(aliceDM); ch.Play != nil || len(ch.Found["relay"]) != 0 || len(ch.Kept["relay"]) != 0 || len(ch.Found["garden"]) != 1 {
		t.Fatalf("reset erased the wrong progress: %+v", ch)
	}
	// A story titled with the word starts, as any title does.
	writeStory(t, stories, "word", ":: StoryTitle\nReset\n\n"+keptStory)
	r.restart(nil)
	r.story("garden", aliceDM, alice, true)
	if got := words(r.story("reset", aliceDM, alice, true)); !strings.HasPrefix(got, "Starting 📖 Reset") {
		t.Fatalf("a story called Reset: %q", got)
	}
}

// TestResetWordInTitle: a title that starts or ends with the word reset
// starts its own story, never erasing another's progress; reset before
// or after that title erases its own.
func TestResetWordInTitle(t *testing.T) {
	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	writeStory(t, stories, "first", ":: StoryTitle\nReset Garden\n\n"+keptStory)
	writeStory(t, stories, "last", ":: StoryTitle\nGarden Reset\n\n"+keptStory)
	writeStory(t, stories, "garden", ":: StoryTitle\nGarden\n\n"+keptStory)
	r.restart(nil)
	finish := func(arg string) {
		t.Helper()
		r.story(arg, aliceDM, alice, true)
		r.clock.advance(time.Minute)
		r.posts()
		r.pick("1", aliceDM, alice)
		r.clock.advance(time.Minute)
		r.posts()
	}
	finish("garden")
	for _, tc := range []struct{ title, id string }{{"Reset Garden", "first"}, {"Garden Reset", "last"}} {
		finish(tc.title)
		ch := r.chatState(aliceDM)
		if len(ch.Found[tc.id]) != 1 || len(ch.Found["garden"]) != 1 {
			t.Fatalf("%q: found %v", tc.title, ch.Found)
		}
		if empty(r.groupStory(tc.title, alice, aliceDM, "")) {
			t.Fatalf("%q in a group has no answer", tc.title)
		}
	}
	if got := words(r.story("start Garden Reset", aliceDM, alice, true)); !strings.HasPrefix(got, "Starting 📖 Garden Reset") {
		t.Fatalf("start Garden Reset: %q", got)
	}
	r.story("stop", aliceDM, alice, true)
	if !empty(r.groupStory("reset test", alice, aliceDM, "")) || !empty(r.groupStory("test reset", alice, aliceDM, "")) {
		t.Fatal("a reset in a group has an answer")
	}
	for _, tc := range []struct{ arg, id, title string }{
		{"reset Reset Garden", "first", "Reset Garden"},
		{"Garden Reset reset", "last", "Garden Reset"},
		{"reset Garden Reset", "last", "Garden Reset"},
	} {
		finish(tc.id)
		if got := words(r.story(tc.arg, aliceDM, alice, true)); got != "_[Progress erased for "+tc.title+". Start it again from /story.]_" {
			t.Fatalf("%q: %q", tc.arg, got)
		}
		if ch := r.chatState(aliceDM); len(ch.Found[tc.id]) != 0 || len(ch.Found["garden"]) != 1 {
			t.Fatalf("%q erased the wrong progress: %v", tc.arg, ch.Found)
		}
	}

	// A title two stories share answers that, erasing nothing.
	writeStory(t, stories, "twin", ":: StoryTitle\nReset Garden\n\n"+keptStory)
	r.restart(nil)
	if got := words(r.story("Reset Garden", aliceDM, alice, true)); strings.Contains(got, "erased") {
		t.Fatalf("a shared title: %q", got)
	}
	if ch := r.chatState(aliceDM); len(ch.Found["garden"]) != 1 {
		t.Fatalf("a shared title erased %v", ch.Found)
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

func TestOpeningSceneRewindRunsNewGameLogic(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "room", `:: StorySettings
kept: $late, $milestone

:: StoryCheckpoints
[[Part 1|Room]]

:: Start
<<set $late to 0>>
A new day.
[[Room]]

:: Room
<<if $late is 1>>
Too late.
[[End]]
<<else>>
Choose how to spend the day.
<<choice [[Leave|Return]]>>
<<endif>>

:: Return
<<set $late to 1; $milestone to 1>>
[[Room]]

:: End
The day is over.
`)
	r.restart(nil)
	r.s.stories["room"].OpeningScene = "Room"
	r.story("room", aliceDM, alice, true)
	r.clock.advance(time.Minute)
	r.ops()
	r.pick("1", aliceDM, alice)
	r.clock.advance(time.Minute)
	ending := endOf(r.ops())
	if len(ending.Buttons) == 0 || len(ending.Buttons[0]) == 0 || ending.Buttons[0][0].Label != "⏪ Pt. 1" {
		t.Fatalf("missing opening rewind: %+v", ending)
	}
	if got := r.press(ending.Buttons[0][0].Data, aliceDM, alice); got != "" {
		t.Fatalf("opening rewind returned %q", got)
	}
	r.clock.advance(time.Minute)
	if got := r.posts(); !slices.Contains(got, "A new day.") || slices.Contains(got, "Too late.") {
		t.Fatalf("rewind did not run New Game: %q", got)
	}
	if got := story.Format(r.chatState(aliceDM).Kept["room"]["milestone"]); got != "1" {
		t.Fatalf("rewind erased the milestone: %q", got)
	}
}

func TestAuthoredNewGameEndingMenu(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "authored", keptStory)
	r.restart(nil)
	r.s.stories["authored"].AuthoredNewGame = true
	r.story("authored", aliceDM, alice, true)
	r.clock.advance(time.Minute)
	r.ops()
	r.pick("1", aliceDM, alice)
	r.clock.advance(time.Minute)
	ending := endOf(r.ops())
	if len(ending.Buttons) != 1 || len(ending.Buttons[0]) != 2 ||
		ending.Buttons[0][0].Label != "New Game" || ending.Buttons[0][1].Label != "Library" {
		t.Fatalf("unexpected ending buttons: %+v", ending.Buttons)
	}
	if got := r.press(ending.Buttons[0][0].Data, aliceDM, alice); got != "" {
		t.Fatalf("New Game returned %q", got)
	}
	r.clock.advance(time.Minute)
	if got := r.posts(); !slices.Contains(got, "Count 3, other 1.") {
		t.Fatalf("New Game failed to start a new run with saved progress: %q", got)
	}
}
