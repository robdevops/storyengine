package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestTextInput: a <<textinput>> asks with the text before it, and the
// next message is the answer: kept in its variable, without markup and
// cut to length, said as the reader's reply, and the story goes on. A
// button press or /pick meanwhile is told to type; an empty answer is
// pointed back to the question.
func TestTextInput(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "name", ":: Start\nBob asks your name.\nMy name is <<textinput $name \"[[Done|Greet]]\">>\n"+
		":: Greet\nHi, <<print $name>>.\n")
	r.restart(nil)
	r.story("name", aliceDM, alice, true)
	r.clock.advance(time.Minute)
	if p := r.posts(); !slices.Equal(p, []string{"Bob asks your name.", "My name is …\n" + typeHint}) {
		t.Fatalf("asked %q", p)
	}
	if got := r.pick("1", aliceDM, alice); !strings.Contains(got, "Type your answer") {
		t.Errorf("/pick %q", got)
	}
	r.reply("**", aliceDM, alice)
	if p := r.posts(); len(p) != 1 || !strings.Contains(p[0], "Type your answer") {
		t.Errorf("an empty answer %q", p)
	}
	r.reply("  *Alice*\n  of the <b>garden</b> and a very long tail after that", aliceDM, alice)
	r.clock.advance(time.Minute)
	want := "Alice of the bgarden/b and a very long t" // 40 characters
	if p := r.posts(); len(p) < 2 || p[0] != "**You:** _My name is "+want+"._" || p[1] != "Hi, "+want+"." {
		t.Fatalf("answered %q", p)
	}
}

// TestSpeakerReminder: StoryWaiting and StoryBusy read _speaker, the
// speaker of the last line posted; a story's "busy: every delay" posts
// the busy line at a short delay too, and StoryBusyLong is posted at one
// of an hour or more.
func TestSpeakerReminder(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "voices", `:: StorySpeakers
alice: Alice
bob: Bob

:: StorySettings
default speaker: alice
busy: every delay

:: StoryWaiting
<<if _speaker is "bob">>[Bob is waiting]<<else>>[Alice is waiting]<<endif>>

:: StoryBusy
<<if _speaker is "bob">>[Bob is busy]<<else>>[Alice is busy]<<endif>>

:: StoryBusyLong
[Alice is away for long]

:: Start
Hello.
<<d bob>>Hi.<<endd>>
[[delay 5s|Later]]

:: Later
Back.
[[delay 2h|Last]]

:: Last
<<d bob>>Which way?<<endd>>
<<choice [[Left|End]]>> <<choice [[Right|End]]>>

:: End
Bye.
`)
	r.restart(nil)
	r.story("voices", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	if p := r.posts(); !slices.Equal(p, []string{"**Alice:** Hello.", "**Bob:** Hi.", "_[Bob is busy]_", "**Alice:** Back.", "_[Alice is away for long]_"}) {
		t.Fatalf("before the long delay %q", p)
	}
	r.clock.advance(2*time.Hour + time.Minute)
	r.ops()
	q := r.askedAt(aliceDM)
	if p, _ := r.until(q.Add(time.Hour)); !slices.Equal(p, []string{"_[Bob is waiting]_"}) {
		t.Fatalf("reminder %q", p)
	}
}

// TestRewindSpeaker: a rewind to a checkpoint restores _speaker as it was
// on reaching it, so its reminder names the speaker of the line before.
func TestRewindSpeaker(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "voices", `:: StoryCheckpoints
[[Ask|Ask]]

:: StorySpeakers
alice: Alice
bob: Bob

:: StoryWaiting
<<if _speaker is "bob">>[Bob is waiting]<<else>>[Someone is waiting]<<endif>>

:: Start
<<d bob>>Hi.<<endd>>
[[Ask]]

:: Ask
[[Left|End]] | [[Right|End]]

:: End
Bye.
`)
	r.restart(nil)
	r.story("voices", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	r.posts()
	r.pick("1", aliceDM, alice)
	r.clock.advance(time.Minute)
	r.posts()
	if got := words(r.story("rewind", aliceDM, alice, false)); !strings.HasPrefix(got, "⏪") {
		t.Fatalf("/story rewind %q", got)
	}
	r.clock.advance(time.Minute)
	r.ops()
	q := r.askedAt(aliceDM)
	if p, _ := r.until(q.Add(time.Hour)); !slices.Equal(p, []string{"_[Bob is waiting]_"}) {
		t.Fatalf("reminder after the rewind %q", p)
	}
}
