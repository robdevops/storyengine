package main

import (
	"encoding/base64"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/story"
)

// lookEngine has three views, a pond, a gate and a shed; the story waits
// for the gate's, with a one-time clip of a fox, then for the shed's, with
// one of an owl. "Go on" shows whichever are unseen.
type lookEngine struct{ *chainEngine }

func (lookEngine) Carry(state []byte) ([]byte, bool, *story.Mark, error) {
	return state, true, nil, nil
}

func (lookEngine) Has(string) bool { return true }

func (lookEngine) Step(state []byte, target string, _ story.Vars) (story.Turn, error) {
	left := []string{"fox", "owl"}
	t := story.Turn{Place: story.EngineGo}
	t.Videos = map[int]story.Video{}
	play := func(file string) {
		t.Videos[len(t.Lines)] = story.Video{File: file, Text: "Video: " + file}
		t.Lines = append(t.Lines, "Video")
	}
	at := 0
	if state != nil {
		at = int(state[0])
	}
	switch target {
	case story.EngineStart:
		at, t.Lines = 0, []string{"**Alice:** Look round."}
	case story.EngineChoice(at + 1):
		play(left[at])
		at++
	case story.EngineChoice(3):
		for ; at < 2; at++ {
			play(left[at])
		}
	default:
		play(map[string]string{story.EngineChoice(0): "pond", story.EngineChoice(1): "gate", story.EngineChoice(2): "shed"}[target])
	}
	t.State = []byte{byte(at)}
	if at == 2 {
		t.Lines, t.End, t.Place = append(t.Lines, "**Bob:** Seen it."), true, chainEnd
		return t, nil
	}
	t.Views = &story.Views{Counts: at + 1}
	for i, f := range []string{"pond", "gate", "shed"} {
		text := "View " + string(rune('1'+i))
		t.Views.Clips = append(t.Views.Clips, story.Video{File: f, Text: text})
		t.Choices = append(t.Choices, story.Link{Text: text, Target: story.EngineChoice(i)})
	}
	t.Choices = append(t.Choices, story.Link{Text: "Go on", Target: story.EngineChoice(3)})
	return t, nil
}

// lookRig plays a lookEngine to a chat that can swap a post's video, if
// swaps. The videos are those of files; one over 2000 bytes is too large.
type lookRig struct {
	*rig
	files map[string][]byte
	swaps bool
	posts map[string]string // each post seen, by its ID, as its first words
}

func newLookRig(t *testing.T, swaps bool) *lookRig {
	t.Helper()
	l := &lookRig{rig: newRig(t, nil), swaps: swaps, files: map[string][]byte{}, posts: map[string]string{}}
	for i, f := range []string{"pond", "gate", "shed", "fox", "owl"} {
		l.files[f] = madeMP4(time.Duration(i+1)*time.Second, 0, 100)
	}
	l.again(swaps)
	return l
}

// again restarts the engine, its bot able to swap videos or not.
func (l *lookRig) again(swaps bool) {
	l.t.Helper()
	l.caps = addon.Capability{Video: 2000, EditVideo: swaps}
	st := engineStory("Chat", lookEngine{&chainEngine{version: 1}})
	st.Plain = ""
	st.Videos = &story.Videos{Open: func(name string, most int64) ([]byte, error) {
		b, ok := l.files[name]
		switch {
		case !ok:
			return nil, story.ErrNoVideo
		case int64(len(b)) > most:
			return nil, story.ErrLargeVideo
		}
		return b, nil
	}}
	l.restartWith(map[string]*story.Story{"chat": st})
}

func (l *lookRig) context() callContext {
	c := from(aliceDM, alice, l.clock.Now())
	c.Buttons, c.EditVideo = true, l.swaps
	return c
}

func (l *lookRig) start(args string) {
	l.t.Helper()
	l.c.tool(storyTool, map[string]string{"args": args}, l.context())
}

// tap presses the button of the last op with buttons labelled so.
func (l *lookRig) tap(op outboxOp, label string) string {
	l.t.Helper()
	for _, row := range op.Buttons {
		for _, b := range row {
			if b.Label == label {
				return words(l.c.tool(pressTool, map[string]string{"press": b.Data}, l.context()))
			}
		}
	}
	l.t.Fatalf("no button %q in %+v", label, op.Buttons)
	return ""
}

// told lets the story go on for d, and is what is posted and changed, and
// the last op that has the views' buttons.
func (l *lookRig) told(d time.Duration) (out []string, last outboxOp) {
	l.t.Helper()
	for end := l.clock.Now().Add(d); l.clock.Now().Before(end); {
		l.clock.advance(100 * time.Millisecond)
		l.s.videos.reads.Wait()
		for _, o := range l.ops() {
			s := o.Op
			if o.Op == "post" {
				l.posts[o.ID] = strings.ReplaceAll(o.Text, "\n", " ")
			}
			s += " " + strings.ReplaceAll(o.Text, "\n", " ")
			if o.Video != nil {
				for f, b := range l.files {
					if base64.StdEncoding.EncodeToString(b) == o.Video.Data {
						s += " {" + f + "}"
					}
				}
			}
			var rows []string
			seen := map[string]bool{}
			for _, row := range o.Buttons {
				var labels []string
				for _, b := range row {
					if seen[b.Data] {
						l.t.Errorf("two buttons have the data %q", b.Data)
					}
					seen[b.Data] = true
					if b.Highlight {
						b.Label = "*" + b.Label
					}
					labels = append(labels, b.Label)
				}
				rows = append(rows, strings.Join(labels, " "))
			}
			if len(rows) > 1 {
				last = o
			}
			out = append(out, strings.TrimSpace(s+" "+strings.Join(rows, " / ")))
		}
	}
	return out, last
}

func (l *lookRig) want(what string, got []string, want ...string) {
	l.t.Helper()
	if !slices.Equal(got, want) {
		l.t.Fatalf("%s:\n%s\nwant\n%s", what, strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

const (
	lookFirst = "post **Alice:** Look round.  _[View 1 of 3]_ {pond} *1 2 3 / Next ▶ / Go on"
	lookOne   = "buttons **Alice:** Look round.  _[View 1 of 3]_ {pond} *1 2 3 / Next ▶ / Go on"
	lookSeen  = "post **Bob:** Seen it."
)

// TestViewsInPlace: where the chat can swap a post's video, views are one
// post, whose clip a press, a typed number and next or back change; the
// one the story waits for plays its own once, and the views open again.
func TestViewsInPlace(t *testing.T) {
	l := newLookRig(t, true)
	l.start("chat")
	got, op := l.told(10 * time.Second)
	l.want("the views", got, lookFirst)
	first := op.ID

	// The gate's: the story goes on, and comes back to the views there.
	if why := l.tap(op, "Next ▶"); why != "" {
		t.Fatalf("Next: %q", why)
	}
	got, op = l.told(10 * time.Second)
	if len(got) != 3 || !strings.HasPrefix(got[0], "buttons **Alice:** Look round.  _[View 1 of 3]_") || !strings.Contains(got[0], "*✓ View 2") {
		t.Fatalf("the views' post once passed: %q", got)
	}
	l.want("the gate's own", got[1:], "post Video: fox {fox}", "post _[View 2 of 3]_ {gate} 1 *2 3 / ◀ Back Next ▶ / Go on")
	if op.ID == first {
		t.Fatal("no new post")
	}
	second := op.ID

	l.tap(op, "1")
	got, op = l.told(time.Second)
	l.want("1", got, "buttons _[View 1 of 3]_ {pond} *1 2 3 / Next ▶ / Go on")
	if op.Post != second {
		t.Fatalf("it changed %q, not %q", op.Post, second)
	}
	l.c.tool(replyTool, map[string]string{"text": "Next"}, l.context())
	got, _ = l.told(time.Second)
	l.want("next typed", got, "buttons _[View 2 of 3]_ {gate} 1 *2 3 / ◀ Back Next ▶ / Go on")
	l.c.tool(replyTool, map[string]string{"text": "back"}, l.context())
	l.told(time.Second)
	l.c.tool(replyTool, map[string]string{"text": "back"}, l.context())
	got, _ = l.told(time.Second)
	l.want("back at the first", got, "post ↑ Pick a number above, or type it, or next, back or go on.")
	l.c.tool(replyTool, map[string]string{"text": "2"}, l.context())
	got, op = l.told(time.Second)
	l.want("2 typed", got, "buttons _[View 2 of 3]_ {gate} 1 *2 3 / ◀ Back Next ▶ / Go on")

	// Two quick presses show the last.
	l.tap(op, "◀ Back")
	l.tap(op, "2")
	got, op = l.told(time.Second)
	l.want("two presses", got, "buttons _[View 2 of 3]_ {gate} 1 *2 3 / ◀ Back Next ▶ / Go on")

	l.tap(op, "Go on")
	got, _ = l.told(20 * time.Second)
	if len(got) < 3 || got[1] != "post Video: owl {owl}" || got[2] != lookSeen {
		t.Fatalf("going on: %q", got)
	}
}

// TestViewsGoOn: going on at once plays all the story waits for, in order.
func TestViewsGoOn(t *testing.T) {
	l := newLookRig(t, true)
	l.start("chat")
	_, op := l.told(10 * time.Second)
	l.tap(op, "Go on")
	got, _ := l.told(20 * time.Second)
	if len(got) < 4 || got[1] != "post Video: fox {fox}" || got[2] != "post Video: owl {owl}" || got[3] != lookSeen {
		t.Fatalf("%q", got)
	}
}

// TestViewsKept: the views go on after a restart, also one while a clip is
// read; are asked again by /story, at the one shown; and start afresh with
// the story.
func TestViewsKept(t *testing.T) {
	l := newLookRig(t, true)
	l.start("chat")
	_, op := l.told(10 * time.Second)
	l.again(true)
	l.tap(op, "1")
	got, op := l.told(time.Second)
	l.want("after a restart", got, lookOne)

	l.tap(op, "2")
	_, op = l.told(10 * time.Second)
	l.tap(op, "3")
	l.again(true) // in the wait for the owl's
	got, _ = l.told(10 * time.Second)
	if !slices.Contains(got, "post Video: owl {owl}") || !slices.Contains(got, lookSeen) {
		t.Fatalf("the third after a restart: %q", got)
	}

	l = newLookRig(t, true)
	l.start("chat")
	_, op = l.told(10 * time.Second)
	l.tap(op, "2")
	_, op = l.told(10 * time.Second)
	l.tap(op, "1")
	l.again(true) // before the clip is read
	got, _ = l.told(time.Second)
	l.want("a press before a restart", got, "buttons _[View 1 of 3]_ {pond} *1 2 3 / Next ▶ / Go on")
	l.start("")
	got, _ = l.told(time.Second)
	l.want("/story", got, "buttons _[View 1 of 3]_ ↓ Asked again below", "post _[View 1 of 3]_ {pond} *1 2 3 / Next ▶ / Go on")
	l.start("restart")
	got, _ = l.told(10 * time.Second)
	if got[len(got)-1] != lookFirst {
		t.Fatalf("from the start: %q", got)
	}
}

// TestViewsMissing: a view whose clip isn't there, or is too large, says
// so, and the others still show theirs.
func TestViewsMissing(t *testing.T) {
	l := newLookRig(t, true)
	delete(l.files, "pond")
	l.files["shed"] = madeMP4(time.Second, 0, 4000)
	l.start("chat")
	got, op := l.told(10 * time.Second)
	l.want("no first", got, "post **Alice:** Look round.  _[View 1 of 3]_ _[This view's video isn't there.]_ *1 2 3 / Next ▶ / Go on")
	l.tap(op, "3")
	got, op = l.told(time.Second)
	l.want("a large one", got, "buttons **Alice:** Look round.  _[View 3 of 3]_ _[This view's video is too large to show here.]_ 1 2 *3 / ◀ Back / Go on")
	l.files["pond"] = madeMP4(time.Second, 0, 100)
	l.tap(op, "1")
	got, op = l.told(time.Second)
	l.want("one that is there", got, lookOne)
	l.tap(op, "3") // the caption of a video isn't changed alone: a new post
	got, op = l.told(time.Second)
	l.want("a large one after a clip", got, "buttons **Alice:** Look round.  _[View 1 of 3]_ ↓ Asked again below",
		"post **Alice:** Look round.  _[View 3 of 3]_ _[This view's video is too large to show here.]_ 1 2 *3 / ◀ Back / Go on")
	l.tap(op, "1")
	got, _ = l.told(time.Second)
	l.want("and back", got, lookOne)
}

// TestViewsElsewhere: a chat that can't swap a post's video, or a bot from
// before it could, has the views as choices, each posting its clip.
func TestViewsElsewhere(t *testing.T) {
	const menu = "post **Alice:** Look round. View 1 / View 2 / View 3 / Go on"
	l := newLookRig(t, false)
	l.start("chat")
	got, op := l.told(10 * time.Second)
	l.want("no swaps", got, menu)
	l.tap(op, "View 1")
	got, _ = l.told(10 * time.Second)
	if len(got) != 3 || got[1] != "post Video: pond {pond}" || !strings.HasSuffix(got[2], "View 1 / View 2 / View 3 / Go on") {
		t.Fatalf("a view as a choice: %q", got)
	}

	l = newLookRig(t, true)
	l.swaps = false // this network can't
	l.start("chat")
	got, _ = l.told(10 * time.Second)
	l.want("another network", got, menu)

	// A bot that no longer can: the post's buttons are choices now.
	l = newLookRig(t, true)
	l.start("chat")
	_, op = l.told(10 * time.Second)
	l.again(false)
	l.swaps = false
	l.tap(op, "1")
	got, _ = l.told(10 * time.Second)
	if len(got) != 3 || got[1] != "post Video: pond {pond}" {
		t.Fatalf("an older bot: %q", got)
	}
	// And one that forgot as the first clip was read.
	l = newLookRig(t, true)
	l.start("chat")
	for l.playOf(aliceDM) == nil || l.playOf(aliceDM).Look == 0 {
		l.clock.advance(50 * time.Millisecond)
	}
	l.again(false)
	got, _ = l.told(20 * time.Second)
	l.want("an older bot, nothing posted", got, menu)
}
