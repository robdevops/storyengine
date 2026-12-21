package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/storyengine/story"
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
	if p := r.posts(); len(p) < 2 || p[0] != "**You**: _My name is "+want+"._" || p[1] != "Hi, "+want+"." {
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

// busyStory is a story whose delays are 45 seconds and 2 hours, bare,
// then one with its own busy line; settings goes in its StorySettings,
// and busy, if any, is its StoryBusy.
func busyStory(settings, busy string) string {
	src := ":: StorySpeakers\n: Alice\n\n"
	if settings != "" {
		src += ":: StorySettings\n" + settings + "\n\n"
	}
	if busy != "" {
		src += ":: StoryBusy\n" + busy + "\n\n"
	}
	return src + `:: Start
Hello.
[[delay 45s|Later]]

:: Later
Back.
[[delay 2h|Last]]

:: Last
Again.
[[delay 45s^Alice is dozing|End]]

:: End
Bye.
`
}

// busyPosts plays src to its end, and is its posts but the ending's.
func busyPosts(t *testing.T, src string) []string {
	t.Helper()
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "busy", src)
	r.restart(nil)
	r.story("busy", aliceDM, alice, false)
	var posts []string
	for range 180 { // as the bot reads its outbox
		r.clock.advance(time.Minute)
		posts = append(posts, r.posts()...)
	}
	return slices.DeleteFunc(posts, func(p string) bool { return strings.Contains(p, "The End") })
}

// TestBusyOwnOnly: with "busy: own only", a bare delay posts no busy
// line, however long, and a delay's own busy line is posted as ever, in
// brackets and italics, in no speaker's name.
func TestBusyOwnOnly(t *testing.T) {
	got := busyPosts(t, busyStory("busy: own only", ""))
	want := []string{"**Alice:** Hello.", "**Alice:** Back.", "**Alice:** Again.", "_[Alice is dozing]_", "**Alice:** Bye."}
	if !slices.Equal(got, want) {
		t.Fatalf("posts %q, want %q", got, want)
	}
}

// TestBusyUnchanged: a story without "busy:" posts the default busy
// line, "[user is away]" in italics, at a 45-second and a 2-hour delay,
// as before; its StoryBusy, if any, is posted as written, unbracketed
// text and all; a delay's own line is posted in its place.
func TestBusyUnchanged(t *testing.T) {
	if defaultBusy != "[user is away]" {
		t.Errorf("defaultBusy %q", defaultBusy)
	}
	got := busyPosts(t, busyStory("", ""))
	want := []string{"**Alice:** Hello.", "_[user is away]_", "**Alice:** Back.", "_[user is away]_", "**Alice:** Again.", "_[Alice is dozing]_", "**Alice:** Bye."}
	if !slices.Equal(got, want) {
		t.Errorf("default %q, want %q", got, want)
	}
	got = busyPosts(t, busyStory("", "Alice is out"))
	want = []string{"**Alice:** Hello.", "Alice is out", "**Alice:** Back.", "Alice is out", "**Alice:** Again.", "_[Alice is dozing]_", "**Alice:** Bye."}
	if !slices.Equal(got, want) {
		t.Errorf("StoryBusy %q, want %q", got, want)
	}
	got = busyPosts(t, busyStory("busy: every delay", "[Alice is out]"))
	want = []string{"**Alice:** Hello.", "_[Alice is out]_", "**Alice:** Back.", "_[Alice is out]_", "**Alice:** Again.", "_[Alice is dozing]_", "**Alice:** Bye."}
	if !slices.Equal(got, want) {
		t.Errorf("every delay %q, want %q", got, want)
	}
}

// TestPlayerPictureLabel: the reader's own picture with no caption is
// posted as theirs, "**You**:", with the picture; with a caption, after
// "**You**: " as ever; the texter's picture with no caption is posted
// in no name.
func TestPlayerPictureLabel(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "pics", `:: StorySettings
player speaker: bob

:: StorySpeakers
: Alice

:: Start
Hello.
<<img a.png>>
<bob><<img b.png>></bob>
<bob><<img b.png>>My garden.</bob>
Bye.
`)
	r.restart(nil)
	r.s.mu.Lock()
	r.s.stories["pics"].Picture = &story.Picture{Open: func(string) ([]byte, error) { return []byte(pngA), nil }}
	r.s.mu.Unlock()
	r.story("pics", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	var posts []outboxOp
	for _, o := range r.ops() {
		if o.Op == "post" && !strings.Contains(o.Text, "The End") {
			posts = append(posts, o)
		}
	}
	type post struct {
		text   string
		images int
	}
	var got []post
	for _, o := range posts {
		got = append(got, post{o.Text, len(o.Images)})
	}
	want := []post{{"**Alice:** Hello.", 0}, {"", 1}, {"**You**:", 1}, {"**You**: _My garden._", 1}, {"**Alice:** Bye.", 0}}
	if !slices.Equal(got, want) {
		t.Fatalf("posts %+v, want %+v", got, want)
	}
}
