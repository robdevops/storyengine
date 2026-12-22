package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/story"
	"github.com/robdevops/storyengine/story/enginetest"
)

// draftFake is the Fake with its first turn's lines put in place by
// lines: its menu kept.
type draftFake struct {
	*enginetest.Fake
	lines func(t *story.Turn)
}

func (f draftFake) Step(state []byte, target string, vars story.Vars) (story.Turn, error) {
	t, err := f.Fake.Step(state, target, vars)
	if err == nil && target == story.EngineStart {
		t.Lines, t.Player, t.Pictures, t.Beats = nil, nil, nil, nil
		f.lines(&t)
	}
	return t, err
}

// newDraftRig is a rig whose story "chat" is f's, with drafts if drafts.
func newDraftRig(t *testing.T, drafts bool, lines func(t *story.Turn)) *rig {
	t.Helper()
	r := newRig(t, nil)
	st := engineStory("Chat", draftFake{enginetest.NewFake(), lines})
	st.Drafts = drafts
	r.restartWith(map[string]*story.Story{"chat": st})
	return r
}

func TestSpansText(t *testing.T) {
	spans := []story.Span{{D: 1500 * time.Millisecond, Typing: true}, {D: 0}, {D: 2 * time.Second}}
	line := waitMark + spansText(spans) + waitMark + "Hi Bob."
	rest, got, ok := lineWaits(line)
	if !ok || rest != "Hi Bob." || !slices.Equal(got, spans) {
		t.Fatalf("lineWaits %q %v %v", rest, got, ok)
	}
	if _, _, ok := lineWaits("Hi Bob."); ok {
		t.Fatal("a wait in a line with none")
	}
	if w, ty := story.SpansWait(spans); w != 3500*time.Millisecond || ty != 3500*time.Millisecond {
		t.Fatalf("SpansWait %v %v", w, ty)
	}
	if w, ty := story.SpansWait([]story.Span{{D: time.Second}, {D: 2 * time.Second, Typing: true}, {D: time.Second}}); w != 4*time.Second || ty != 3*time.Second {
		t.Fatalf("SpansWait idle first %v %v", w, ty)
	}
}

func TestDraftText(t *testing.T) {
	for _, c := range []struct {
		d    story.Draft
		want string
	}{
		{story.Draft{Prefix: "Draft", Spans: []story.TextSpan{{Text: "I like tea"}}}, "**Draft:** I like tea"},
		{story.Draft{Prefix: "Draft", Spans: []story.TextSpan{{Text: "I like "}, {Kind: story.SpanStruck, Text: "tea"}, {Kind: story.SpanInserted, Text: " cake"}}}, "**Draft:** I like ~~tea~~ cake"},
		{story.Draft{Prefix: "Draft", Spans: []story.TextSpan{{Text: "I "}, {Kind: story.SpanStruck, Text: "bake "}, {Kind: story.SpanInserted, Text: "make "}, {Text: "bread"}}}, "**Draft:** I ~~bake~~ make bread"},
		{story.Draft{Prefix: "Draft", Spans: []story.TextSpan{{Kind: story.SpanStruck, Text: "see you soon"}}, Left: true}, "**Draft:** ~~see you soon~~"},
		{story.Draft{Prefix: "Bob", Spans: []story.TextSpan{{Text: "I like cake"}}, Sent: true}, "**Bob**: _I like cake_"},
		{story.Draft{Spans: []story.TextSpan{{Text: "ok"}}, Sent: true}, "**You**: _ok_"},
		{story.Draft{Spans: []story.TextSpan{{Text: "ok"}}}, "ok"},
	} {
		if got := draftText(c.d); got != c.want {
			t.Errorf("draftText %q, want %q", got, c.want)
		}
	}
	d := story.Draft{Message: "m1", Prefix: "Draft", Spans: []story.TextSpan{{Text: "I like "}, {Kind: story.SpanStruck, Text: "tea"}, {Kind: story.SpanInserted, Text: " cake"}}}
	if d.Text() != "I like  cake" {
		t.Errorf("Text %q", d.Text())
	}
	h, flag, text, ok := lineDraft(draftLine(d))
	if !ok || h != "m1" || flag != "" || text != "**Draft:** I like ~~tea~~ cake" {
		t.Fatalf("lineDraft %q %q %q %v", h, flag, text, ok)
	}
	d.Sent = true
	if _, flag, _, _ := lineDraft(draftLine(d)); flag != draftSent {
		t.Fatalf("flag %q", flag)
	}
	if _, _, _, ok := lineDraft("Hi Bob."); ok {
		t.Fatal("a draft in a plain line")
	}
}

// TestPlayLinesUnchanged: a result with none of the new fields keeps its
// lines as they were.
func TestPlayLinesUnchanged(t *testing.T) {
	r := story.Result{Lines: []string{"Hi Bob.", "[Alice is away]"}, Player: map[int]bool{1: true}, Beats: []time.Duration{0, time.Second}}
	got := playLines(r)
	want := []string{"Hi Bob.", beatMark + "1000" + beatMark + playerMark + "[Alice is away]"}
	if !slices.Equal(got, want) {
		t.Fatalf("playLines %q", got)
	}
	plain := story.Result{Lines: []string{"Hi Bob."}}
	if got := playLines(plain); &got[0] != &plain.Lines[0] {
		t.Fatal("plain lines copied")
	}
}

func TestAuthoredWaits(t *testing.T) {
	r := newDraftRig(t, false, func(t *story.Turn) {})
	line := playLines(story.Result{Lines: []string{"Hi Bob."}, Waits: [][]story.Span{{{D: time.Second}, {D: 3 * time.Second, Typing: true}}}})[0]
	long := strings.Repeat("A long line for Bob to read. ", 20)
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	if w, ty := r.s.linePause("chat", false, long, line); w != 4*time.Second || ty != 3*time.Second {
		t.Errorf("authored %v %v", w, ty)
	}
	if w, ty := r.s.linePause("chat", true, long, line); w != fastLine || ty != fastLine*3/4 {
		t.Errorf("fast %v %v", w, ty)
	}
	idle := playLines(story.Result{Lines: []string{"Hi Bob."}, Waits: [][]story.Span{{{D: 7 * time.Second}}}})[0]
	if w, ty := r.s.linePause("chat", false, "", idle); w != 7*time.Second || ty != 0 {
		t.Errorf("idle %v %v", w, ty)
	}
	if w, _ := r.s.linePause("chat", false, "", "Hi Bob."); w == 7*time.Second {
		t.Errorf("the pace's wait unchanged? %v", w)
	}
	// A beat still makes the wait at least as long.
	beat := playLines(story.Result{Lines: []string{"Hi Bob."}, Beats: []time.Duration{5 * time.Second}, Waits: [][]story.Span{{{D: time.Second, Typing: true}}}})[0]
	if w, ty := r.s.linePause("chat", false, "", beat); w != 5*time.Second || ty != time.Second {
		t.Errorf("beat %v %v", w, ty)
	}
}

func TestSystemLines(t *testing.T) {
	r := newDraftRig(t, false, func(t *story.Turn) {
		t.Lines = []string{"Alice joins the chat.", "Hi Bob."}
		t.System = map[int]bool{0: true}
		t.Waits = [][]story.Span{{{D: 2 * time.Second}}, {{D: time.Second, Typing: true}}}
	})
	r.story("chat", bobChat, bob, true)
	r.clock.advance(time.Minute)
	if got := postsOf(r.ops()); !slices.Equal(got, []string{"_Alice joins the chat._", "**Alice:** Hi Bob."}) {
		t.Fatalf("posts %q", got)
	}
}

// TestDraftLineMarks: a draft that is also the player's or a speaker's
// is still a draft, and a system line with a speaker is still the app's.
func TestDraftLineMarks(t *testing.T) {
	d := story.Draft{Message: "m1", Prefix: "Draft", Spans: []story.TextSpan{{Text: "hi"}}}
	r := story.Result{Lines: []string{"hi", "Alice joins the chat."}, Drafts: map[int]story.Draft{0: d},
		Player: map[int]bool{0: true}, Voices: map[int]string{0: "bob", 1: "alice"}, System: map[int]bool{1: true}}
	lines := playLines(r)
	if !isDraftLine(lines[0]) || !playerLine(lines[0]) {
		t.Fatalf("draft %q", lines[0])
	}
	if lines[1] != systemMark+"Alice joins the chat." || !systemLine(lines[1]) {
		t.Fatalf("system %q", lines[1])
	}
	// A draft kept with marks before them still reads as one.
	for _, line := range []string{playerMark + draftLine(d), voiceMark + "bob" + voiceMark + draftLine(d)} {
		if h, _, text, ok := lineDraft(line); !ok || h != "m1" || text != "**Draft:** hi" {
			t.Errorf("lineDraft %q: %q %q %v", line, h, text, ok)
		}
	}
}

func TestSystemVoiced(t *testing.T) {
	r := newDraftRig(t, false, func(t *story.Turn) {
		t.Lines = []string{"Alice joins the chat."}
		t.System = map[int]bool{0: true}
		t.Voices = map[int]string{0: "alice"}
	})
	r.story("chat", bobChat, bob, true)
	r.clock.advance(time.Minute)
	if got := postsOf(r.ops()); len(got) == 0 || got[0] != "_Alice joins the chat._" {
		t.Fatalf("posts %q", got)
	}
}

// TestDraftEditHeld: an edit waits behind posts held before it, in
// order, and takes a token as a post does.
func TestDraftEditHeld(t *testing.T) {
	if !counted(addon.Op{Op: draftEditOp}) {
		t.Fatal("an edit not counted")
	}
	r := newDraftRig(t, false, func(t *story.Turn) {})
	r.story("chat", bobChat, bob, true)
	r.s.mu.Lock()
	ch := r.s.chats[bobChat]
	r.s.fillLocked(ch, r.clock.Now()).Tokens = 0 // the chat's tokens spent
	ch.Held = append(ch.Held, heldOp{Op: addon.Op{Op: "post", Chat: bobChat, Text: "Hi Bob."}, At: r.clock.Now(), ID: heldPrefix + "99"})
	id := r.s.gateLocked(addon.Op{Op: draftEditOp, Chat: bobChat, Post: "p1", Text: "hi"})
	n := len(ch.Held)
	r.s.mu.Unlock()
	if !strings.HasPrefix(id, heldPrefix) || n != 2 {
		t.Fatalf("edit sent ahead of a held post: %q, %d held", id, n)
	}
}

// draftTurn is Bob typing a reply that he edits, then a draft he wipes
// and a new one he sends.
func draftTurn(t *story.Turn) {
	ds := []story.Draft{
		{Message: "1", Prefix: "Draft", Spans: []story.TextSpan{{Text: "I like tea"}}},
		{Message: "1", Prefix: "Draft", Spans: []story.TextSpan{{Text: "I like "}, {Kind: story.SpanStruck, Text: "tea"}, {Kind: story.SpanInserted, Text: " cake"}}},
		{Message: "1", Prefix: "Bob", Spans: []story.TextSpan{{Text: "I like cake"}}, Sent: true},
		{Message: "2", Prefix: "Draft", Spans: []story.TextSpan{{Text: "see you"}}},
		{Message: "2", Prefix: "Draft", Spans: []story.TextSpan{{Kind: story.SpanStruck, Text: "see you"}}, Left: true},
		{Message: "3", Prefix: "Bob", Spans: []story.TextSpan{{Text: "bye"}}, Sent: true},
	}
	t.Lines = []string{"Cake or tea?"}
	t.Drafts = map[int]story.Draft{}
	for i, d := range ds {
		t.Drafts[i+1] = d
		t.Lines = append(t.Lines, d.Text())
	}
}

func TestDraftsRefused(t *testing.T) {
	r := newDraftRig(t, true, draftTurn)
	res := r.story("chat", bobChat, bob, true)
	if got := words(res); !strings.Contains(got, cantDraft) {
		t.Fatalf("start %q", got)
	}
	if r.playOf(bobChat) != nil {
		t.Fatal("a play started")
	}
	if !strings.Contains(r.logs.String(), "can't start: "+errNoDrafts.Error()) {
		t.Errorf("log %q", r.logs.String())
	}
}

// draftTurnMarked is draftTurn with Player and Voices also set on each
// draft line.
func draftTurnMarked(t *story.Turn) {
	draftTurn(t)
	t.Player, t.Voices = map[int]bool{}, map[int]string{}
	for i := range t.Drafts {
		t.Player[i], t.Voices[i] = true, "bob"
	}
}

func TestDraftsEdited(t *testing.T) {
	t.Run("plain", func(t *testing.T) { testDraftsEdited(t, draftTurn) })
	t.Run("marked", func(t *testing.T) { testDraftsEdited(t, draftTurnMarked) })
}

func testDraftsEdited(t *testing.T, turn func(*story.Turn)) {
	r := newDraftRig(t, true, turn)
	r.s.mu.Lock()
	r.s.draftCaps = func(string) bool { return true }
	r.s.mu.Unlock()
	if got := words(r.story("chat", bobChat, bob, true)); !strings.HasPrefix(got, "Starting 📖 Chat") {
		t.Fatalf("start %q", got)
	}
	r.clock.advance(time.Minute)
	var got []string
	ids := map[string]string{}
	for _, o := range r.ops() {
		switch o.Op {
		case "post":
			got = append(got, "post "+o.Text)
			ids[o.ID] = o.Text
		case draftEditOp:
			got = append(got, "edit "+ids[o.Post]+" > "+o.Text)
		}
	}
	want := []string{
		"post **Alice:** Cake or tea?",
		"post **Draft:** I like tea",
		"edit **Draft:** I like tea > **Draft:** I like ~~tea~~ cake",
		"edit **Draft:** I like tea > **Bob**: _I like cake_",
		"post **Draft:** see you",
		"edit **Draft:** see you > **Draft:** ~~see you~~",
		"post **Bob**: _bye_",
	}
	if len(got) < len(want) || !slices.Equal(got[:len(want)], want) {
		t.Fatalf("ops %q", got)
	}
	if p := r.playOf(bobChat); p == nil || len(p.Drafts) != 0 {
		t.Fatalf("drafts left open %+v", p)
	}
}

// TestDraftsStopped: a play with drafts restored where the network can't
// edit stops at its first draft, saying why.
func TestDraftsStopped(t *testing.T) {
	r := newDraftRig(t, true, draftTurn)
	r.s.mu.Lock()
	r.s.draftCaps = func(string) bool { return true }
	r.s.mu.Unlock()
	r.story("chat", bobChat, bob, true)
	r.s.mu.Lock()
	r.s.draftCaps = func(string) bool { return false }
	r.s.mu.Unlock()
	r.clock.advance(time.Minute)
	got := postsOf(r.ops())
	if !slices.Equal(got, []string{"**Alice:** Cake or tea?", statusLine(cantDraft)}) {
		t.Fatalf("posts %q", got)
	}
	if r.playOf(bobChat) != nil {
		t.Fatal("the play goes on")
	}
}
