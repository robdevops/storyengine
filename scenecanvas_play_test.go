package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/storyengine/internal/scenecanvas"
	"github.com/robdevops/storyengine/story"
)

// scLines are the invented lines of canvasGame, by term.
var scLines = map[string]string{
	"hello": "Hello.",
	"again": "Hi, Bob, again.",
	"back":  "Back.",
	"later": "Later.",
	"ask":   "Left or right?",
	"left":  "Left",
	"right": "Right",
	"fell":  "Bob fell.",
	"night": "Good night.",
	"morn":  "Morning.",
	"which": "Which one?",
	"red":   "Red",
	"blue":  "Blue",
	"end":   "The end.",
	"other": "Another end.",
}

// scNode is a node of kind with term, leading to next, said by Alice.
func scNode(kind scenecanvas.Kind, term string, next scenecanvas.Ref) scenecanvas.Node {
	return scenecanvas.Node{Kind: kind, Term: term, Next: next, One: scenecanvas.Null, Two: scenecanvas.Null,
		Opti: scenecanvas.Null, From: 0, Item: -1}
}

// canvasGame is a game of two days. Day 1: a line, one 5s after it, one
// after a 20s wait, one after a 40s wait, then a question whose first
// answer is a death that asks it again and whose second ends the day,
// item 1 obtained before it. Day 2 asks a question of two endings, the
// first obtaining item 2.
func canvasGame() *scenecanvas.Game {
	at := func(c, n int) scenecanvas.Ref { return scenecanvas.Ref{Canvas: c, Node: n} }
	d1 := []scenecanvas.Node{
		scNode(scenecanvas.Start, "", at(0, 1)),
		scNode(scenecanvas.Text, "hello", at(0, 2)),
		scNode(scenecanvas.Text, "again", at(0, 3)),
		scNode(scenecanvas.Text, "back", at(0, 4)),
		scNode(scenecanvas.Text, "later", at(0, 5)),
		scNode(scenecanvas.Obtain, "", at(0, 6)),
		scNode(scenecanvas.Decision, "ask", scenecanvas.Null),
		scNode(scenecanvas.Death, "fell", at(0, 6)),
		scNode(scenecanvas.NextChapter, "night", scenecanvas.Null),
	}
	d1[2].Seconds, d1[3].Seconds, d1[4].Seconds = 5, 20, 40
	d1[5].Item = 0
	d1[6].One, d1[6].Two, d1[6].OptOne, d1[6].OptTwo = at(0, 7), at(0, 8), "left", "right"
	d2 := []scenecanvas.Node{
		scNode(scenecanvas.Start, "", at(1, 1)),
		scNode(scenecanvas.Text, "morn", at(1, 2)),
		scNode(scenecanvas.Decision, "which", scenecanvas.Null),
		scNode(scenecanvas.Obtain, "", at(1, 4)),
		scNode(scenecanvas.End, "end", scenecanvas.Null),
		scNode(scenecanvas.End, "other", scenecanvas.Null),
	}
	d2[3].Item = 1
	d2[2].One, d2[2].Two, d2[2].OptOne, d2[2].OptTwo = at(1, 3), at(1, 5), "red", "blue"
	return &scenecanvas.Game{Canvases: []scenecanvas.Canvas{{Nodes: d1, Next: 1}, {Nodes: d2, Next: 0}},
		Contacts: []scenecanvas.Contact{{Name: "Alice"}}, Items: 2}
}

// canvasRig is a rig whose story "canvas" is canvasGame read with words.
func canvasRig(t *testing.T, words story.SceneCanvasWords) *rig {
	t.Helper()
	st, err := story.ParseSceneCanvas(canvasGame(), story.SceneCanvasOptions{
		Translate: func(k string) (string, bool) { v, ok := scLines[k]; return v, ok }, Title: "Alice", Words: words})
	if err != nil {
		t.Fatal(err)
	}
	r := newRig(t, nil)
	r.restartWith(map[string]*story.Story{"canvas": st})
	return r
}

// TestSceneCanvasPlayTimes: a line comes its wait and its typing after
// the one before, "typing…" shown from 0.2s into its wait's end; the
// day's first line comes at once.
func TestSceneCanvasPlayTimes(t *testing.T) {
	r := canvasRig(t, story.SceneCanvasWords{})
	r.story("canvas", aliceDM, alice, false)
	start := r.waitFor("**Alice:** Hello.", time.Minute)
	got := upTo(r.timeline(start, time.Minute), "**Alice:** Hi, Bob, again.")
	// 15 UTF-16 units: 0.45s + 15 × 0.065s = 1.425s of typing, the first
	// 0.2s of it idle.
	if want := []string{"5.2s typing", "6.5s **Alice:** Hi, Bob, again."}; !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// canvasPosts plays canvasGame in Alice's DM, the first answer once and
// then the second, to its first ending, leaving its first question an
// hour unanswered: the posts, the ending's aside, and the ending's post.
func canvasPosts(t *testing.T, r *rig) ([]string, outboxOp) {
	t.Helper()
	r.story("canvas", aliceDM, alice, false)
	var posts []string
	var end outboxOp
	read := func(d time.Duration) {
		for stop := r.clock.Now().Add(d); r.clock.Now().Before(stop); {
			r.clock.advance(time.Second)
			for _, o := range r.ops() {
				switch {
				case o.Op != "post":
				case strings.HasPrefix(o.Text, "— The End"):
					end = o
				default:
					posts = append(posts, o.Text)
				}
			}
		}
	}
	read(5 * time.Minute)
	q := r.askedAt(aliceDM)
	read(q.Add(time.Hour + time.Second).Sub(r.clock.Now()))
	for _, a := range []string{"1", "2", "1"} {
		r.pick(a, aliceDM, alice)
		read(5 * time.Minute)
	}
	return posts, end
}

// canvasWant are the posts of canvasGame played by canvasPosts, busy
// the busy line and waiting the reminder.
func canvasWant(busy, waiting string) []string {
	return []string{
		"**Alice:** Hello.", "**Alice:** Hi, Bob, again.", "**Alice:** Back.", busy, "**Alice:** Later.",
		"**Alice:** Left or right?\n\na. _Left_\nb. _Right_", waiting,
		"**Alice:** Bob fell.", "**Alice:** Left or right?\n\na. _Left_\nb. _Right_",
		"**Alice:** Good night.", "**Alice:** Morning.", "**Alice:** Which one?\n\na. _Red_\nb. _Blue_",
		"_[The end.]_",
	}
}

// TestSceneCanvasPlay: with no words of the game's, a 20s delay posts
// no busy line and a 40s one storyengine's; the reminder is
// storyengine's; the death, the day's end and the ending are posted; a
// death asks its question again; the ending offers the days by "Day N",
// and a rewind to day 2 has day 1's flag and not day 2's.
func TestSceneCanvasPlay(t *testing.T) {
	r := canvasRig(t, story.SceneCanvasWords{})
	posts, end := canvasPosts(t, r)
	if want := canvasWant("_[user is away]_", "_[Waiting for your answer.]_"); !slices.Equal(posts, want) {
		t.Fatalf("posts %q\nwant  %q", posts, want)
	}
	if got := rewindLabels(r, aliceDM); !slices.Equal(got, []string{"⏪ Day 1", "⏪ Day 2"}) || !strings.Contains(end.Text, "/story rewind Day 2") {
		t.Fatalf("the ending's rewinds %q, its post %q", got, end.Text)
	}
	if got := words(r.story("rewind day 2", aliceDM, alice, false)); got != "⏪ Day 2" {
		t.Fatalf("/story rewind day 2 %q", got)
	}
	r.clock.advance(time.Minute)
	if got := r.posts(); len(got) != 2 || got[0] != "**Alice:** Morning." {
		t.Fatalf("after the rewind %q", got)
	}
	if p := r.playOf(aliceDM); p.Vars["o1"] == nil || p.Vars["o2"] != nil {
		t.Errorf("vars after the rewind %v", p.Vars)
	}
}

// TestSceneCanvasPlayWords: the game's words are the busy line, the
// reminder and the days' labels, on the ending's buttons and in
// /story rewind.
func TestSceneCanvasPlayWords(t *testing.T) {
	r := canvasRig(t, story.SceneCanvasWords{Busy: "Alice went to see Bob", Waiting: "Bob still waits", Day: "Round"})
	posts, end := canvasPosts(t, r)
	if want := canvasWant("_[Alice went to see Bob]_", "_[Bob still waits]_"); !slices.Equal(posts, want) {
		t.Fatalf("posts %q\nwant  %q", posts, want)
	}
	if got := rewindLabels(r, aliceDM); !slices.Equal(got, []string{"⏪ Round 1", "⏪ Round 2"}) || !strings.Contains(end.Text, "/story rewind Round 2") {
		t.Fatalf("the ending's rewinds %q, its post %q", got, end.Text)
	}
	if got := words(r.story("rewind round 2", aliceDM, alice, false)); got != "⏪ Round 2" {
		t.Fatalf("/story rewind round 2 %q", got)
	}
}

// rewindLabels are the labels of the rewind buttons an ending in chat
// offers.
func rewindLabels(r *rig, chat string) []string {
	r.t.Helper()
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	var out []string
	for _, b := range backMenu(r.s.stories["canvas"], r.s.chats[chat].Reached) {
		out = append(out, rewindButtonLabel(b.label))
	}
	return out
}
