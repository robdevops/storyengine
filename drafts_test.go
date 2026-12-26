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
		{story.Draft{Prefix: "Draft", Spans: []story.TextSpan{{Kind: story.SpanStruck, Text: "bye for now"}}, Left: true}, "**Draft:** ~~bye for now~~"},
		{story.Draft{Prefix: "Bob", Spans: []story.TextSpan{{Text: "I like cake"}}, Sent: true}, "**Bob**: I like cake"},
		{story.Draft{Spans: []story.TextSpan{{Text: "ok"}}, Sent: true}, "**You**: ok"},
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

// TestDraftEditHeld: an edit takes no token, so it goes at once with the
// chat's tokens spent, but waits behind ops held before it, in order, as
// one naming a held post does.
func TestDraftEditHeld(t *testing.T) {
	if counted(addon.Op{Op: draftEditOp}) {
		t.Fatal("an edit counted")
	}
	r := newDraftRig(t, false, func(t *story.Turn) {})
	r.story("chat", bobChat, bob, true)
	r.ops()
	r.s.mu.Lock()
	ch := r.s.chats[bobChat]
	r.s.fillLocked(ch, r.clock.Now()).Tokens = 0 // the chat's tokens spent
	id := r.s.gateLocked(addon.Op{Op: draftEditOp, Chat: bobChat, Post: "p1", Text: "hi"})
	sent := len(ch.Held) == 0 && id != ""
	ch.Held = append(ch.Held, heldOp{Op: addon.Op{Op: "post", Chat: bobChat, Text: "Hi Bob."}, At: r.clock.Now(), ID: heldPrefix + "99"})
	r.s.gateLocked(addon.Op{Op: draftEditOp, Chat: bobChat, Post: "p1", Text: "hi there"})
	r.s.gateLocked(addon.Op{Op: draftEditOp, Chat: bobChat, Post: heldPrefix + "99", Text: "Hi Alice."})
	n := len(ch.Held)
	r.s.mu.Unlock()
	if !sent {
		t.Fatal("an edit held for a token")
	}
	if n != 3 {
		t.Fatalf("edits sent ahead of a held post: %d held", n)
	}
	var got []string
	for _, o := range r.ops() {
		got = append(got, o.Op+" "+o.Text)
	}
	if !slices.Equal(got, []string{"edit hi"}) {
		t.Fatalf("ops %q", got)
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

// allStyles are the five text styles, in signalbot's order.
var allStyles = []string{addon.StyleBold, addon.StyleItalic, addon.StyleStrike, addon.StyleMono, addon.StyleSpoiler}

// draftNets are the networks a story's drafts play on, with what the bot
// says of each in a call's context (its add-on protocol's edit table).
var draftNets = map[string]addon.Context{
	"signal":   {Network: "signal", Edit: true, EditLimit: 10, EditWindow: 86400, Styles: allStyles},
	"telegram": {Network: "telegram", Edit: true, EditWindow: 86400, Styles: allStyles},
	"discord":  {Network: "discord", Edit: true, EditWindow: 86400, Styles: allStyles},
}

// newEditRig is newDraftRig with a bot that takes edit ops (edits) on
// network.
func newEditRig(t *testing.T, edits bool, network string, lines func(t *story.Turn)) *rig {
	t.Helper()
	r := newRig(t, nil)
	r.caps.Edits, r.caps.Network = edits, network
	st := engineStory("Chat", draftFake{enginetest.NewFake(), lines})
	st.Drafts = true
	r.restartWith(map[string]*story.Story{"chat": st})
	return r
}

// storyIn is /story args by bob in his chat, with in's network and what
// it says the chat can edit and show.
func (r *rig) storyIn(args string, in addon.Context) toolResult {
	r.t.Helper()
	ctx := from(bobChat, bob, r.clock.Now())
	ctx.Buttons = true
	ctx.Network, ctx.Edit, ctx.EditLimit, ctx.EditWindow, ctx.Styles = in.Network, in.Edit, in.EditLimit, in.EditWindow, in.Styles
	return r.c.tool(storyTool, map[string]string{"args": args}, ctx)
}

func TestDraftsRefused(t *testing.T) {
	noStrike := draftNets["signal"]
	noStrike.Styles = []string{addon.StyleBold, addon.StyleItalic}
	noEdit := draftNets["signal"]
	noEdit.Edit = false
	for _, c := range []struct {
		name  string
		edits bool
		in    addon.Context
	}{
		{"older bot", false, draftNets["signal"]},
		{"no edit", true, noEdit},
		{"no strike", true, noStrike},
		{"no styles", true, addon.Context{Network: "signal", Edit: true}},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := newEditRig(t, c.edits, "signal", draftTurn)
			if got := words(r.storyIn("chat", c.in)); !strings.Contains(got, cantDraft) {
				t.Fatalf("start %q", got)
			}
			if r.playOf(bobChat) != nil {
				t.Fatal("a play started")
			}
			if !strings.Contains(r.logs.String(), "can't start: "+errNoDrafts.Error()) {
				t.Errorf("log %q", r.logs.String())
			}
			for _, o := range r.ops() {
				if o.Op == draftEditOp || strings.Contains(o.Text, "Cake or tea?") {
					t.Fatalf("played: %+v", o)
				}
			}
		})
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

// draftOps is ops as "post TEXT" and "edit POSTED > TEXT", each edit with
// the first text of the post it edits.
func draftOps(ops []outboxOp, ids map[string]string) []string {
	var got []string
	for _, o := range ops {
		switch o.Op {
		case "post":
			got = append(got, "post "+o.Text)
			ids[o.ID] = o.Text
		case draftEditOp:
			got = append(got, "edit "+ids[o.Post]+" > "+o.Text)
		}
	}
	return got
}

func TestDraftsEdited(t *testing.T) {
	for _, network := range []string{"signal", "telegram", "discord"} {
		t.Run(network+"/plain", func(t *testing.T) { testDraftsEdited(t, network, draftTurn) })
		t.Run(network+"/marked", func(t *testing.T) { testDraftsEdited(t, network, draftTurnMarked) })
	}
}

func testDraftsEdited(t *testing.T, network string, turn func(*story.Turn)) {
	r := newEditRig(t, true, network, turn)
	if got := words(r.storyIn("chat", draftNets[network])); !strings.HasPrefix(got, "Starting 📖 Chat") {
		t.Fatalf("start %q", got)
	}
	r.clock.advance(time.Minute)
	got := draftOps(r.ops(), map[string]string{})
	want := []string{
		"post **Alice:** Cake or tea?",
		"post **Draft:** I like tea",
		"edit **Draft:** I like tea > **Draft:** I like ~~tea~~ cake",
		"edit **Draft:** I like tea > **Bob**: I like cake",
		"post **Draft:** see you",
		"edit **Draft:** see you > **Draft:** ~~see you~~",
		"post **Bob**: bye",
	}
	if len(got) < len(want) || !slices.Equal(got[:len(want)], want) {
		t.Fatalf("ops %q", got)
	}
	if p := r.playOf(bobChat); p == nil || len(p.DraftPosts) != 0 {
		t.Fatalf("drafts left open %+v", p)
	}
}

// TestDraftsKeyboard: a draft to be edited leaves a change of the reply
// keyboard to the next post, as a post with one can't be edited.
func TestDraftsKeyboard(t *testing.T) {
	r := newEditRig(t, true, "telegram", draftTurn)
	r.storyIn("chat", draftNets["telegram"])
	p := r.playOf(bobChat)
	r.s.mu.Lock()
	p.Lines = p.Lines[slices.IndexFunc(p.Lines, isDraftLine):]
	p.Keyboard, p.Keys, p.UsedKeys = true, []string{"Coffee?"}, true
	r.s.mu.Unlock()
	r.clock.advance(time.Minute)
	changed := false
	for _, o := range r.ops() {
		if len(o.Keyboard) == 0 {
			continue
		}
		changed = true
		if strings.HasPrefix(o.Text, "**Draft:**") {
			t.Errorf("a draft with a keyboard: %+v", o)
		}
	}
	if !changed || !p.Keyboard {
		t.Error("the keyboard never changed")
	}
}

// TestDraftsEditLimits: a draft its message can't take, past the chat's
// edit limit or window, is posted as a message of its own, which the
// message's later drafts edit.
func TestDraftsEditLimits(t *testing.T) {
	limit := draftNets["signal"]
	limit.EditLimit = 1
	window := draftNets["signal"]
	window.EditWindow = 61 // an edit within a minute of the window's end is not tried
	for _, c := range []struct {
		name string
		in   addon.Context
		step time.Duration
		want []string
	}{
		{"limit", limit, time.Minute, []string{
			"post **Alice:** Cake or tea?",
			"post **Draft:** I like tea",
			"edit **Draft:** I like tea > **Draft:** I like ~~tea~~ cake",
			"post **Bob**: I like cake",
		}},
		{"window", window, time.Second, []string{
			"post **Alice:** Cake or tea?",
			"post **Draft:** I like tea",
			"post **Draft:** I like ~~tea~~ cake",
			"post **Bob**: I like cake",
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := newEditRig(t, true, "signal", draftTurn)
			r.storyIn("chat", c.in)
			var got []string
			ids := map[string]string{}
			for i := 0; i < 600 && len(got) < len(c.want); i++ {
				r.clock.advance(c.step)
				got = append(got, draftOps(r.ops(), ids)...)
			}
			if len(got) < len(c.want) || !slices.Equal(got[:len(c.want)], c.want) {
				t.Fatalf("ops %q", got)
			}
		})
	}
}

// TestDraftsStopped: a play with drafts restored with a bot that no
// longer takes edit ops stops at its first draft, saying why.
func TestDraftsStopped(t *testing.T) {
	r := newEditRig(t, true, "signal", draftTurn)
	r.storyIn("chat", draftNets["signal"])
	before := postsOf(r.ops())
	r.caps.Edits = false
	st := engineStory("Chat", draftFake{enginetest.NewFake(), draftTurn})
	st.Drafts = true
	r.restartWith(map[string]*story.Story{"chat": st})
	r.clock.advance(time.Minute)
	got := append(before, postsOf(r.ops())...)
	if !slices.Equal(got, []string{"**Alice:** Cake or tea?", statusLine(cantDraft)}) {
		t.Fatalf("posts %q", got)
	}
	if r.playOf(bobChat) != nil {
		t.Fatal("the play goes on")
	}
}

func TestEditable(t *testing.T) {
	at := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	caps := &editCaps{Limit: 2, Window: 10 * time.Minute}
	for _, c := range []struct {
		d    *draftPost
		now  time.Time
		want bool
	}{
		{nil, at, false},
		{&draftPost{At: at}, at, false}, // its post was dropped
		{&draftPost{Post: "p1", At: at}, at, true},
		{&draftPost{Post: "p1", At: at, Edits: 1}, at.Add(8 * time.Minute), true},
		{&draftPost{Post: "p1", At: at, Edits: 2}, at, false},
		{&draftPost{Post: "p1", At: at}, at.Add(9 * time.Minute), false},
	} {
		if got := caps.editable(c.d, c.now); got != c.want {
			t.Errorf("editable %+v at %v: %v", c.d, c.now.Sub(at), got)
		}
	}
	if !(&editCaps{}).editable(&draftPost{Post: "p1", At: at, Edits: 1000}, at.Add(1000*time.Hour)) {
		t.Error("no limits, yet not editable")
	}
	p := &play{Edits: caps, DraftPosts: map[string]*draftPost{"1": {Post: "p1", At: at}}}
	p.Lines = []string{draftLine(story.Draft{Message: "1", Prefix: "Draft", Spans: []story.TextSpan{{Text: "hi"}}})}
	if !p.editsNext(at) {
		t.Error("an edit next, not seen")
	}
	p.Lines[0] = draftLine(story.Draft{Message: "2", Prefix: "Draft", Spans: []story.TextSpan{{Text: "hi"}}})
	if p.editsNext(at) {
		t.Error("a new draft's post seen as an edit")
	}
}

// TestDraftsInLimits: a chat whose network has no edit limit of its own
// takes signalbot's.
func TestDraftsInLimits(t *testing.T) {
	r := newEditRig(t, true, "telegram", draftTurn)
	for network, want := range map[string]editCaps{
		"signal":   {Limit: 10, Window: 24 * time.Hour},
		"telegram": {Limit: botEditLimit, Window: 24 * time.Hour},
		"discord":  {Limit: botEditLimit, Window: 24 * time.Hour},
	} {
		c := draftNets[network]
		got := r.s.draftsIn(&c)
		if got == nil || *got != want {
			t.Fatalf("%s: %+v", network, got)
		}
	}
}

// TestDraftsHandedOff: a story with drafts started from a group plays in
// the sender's DM, which can edit and strike as the group can.
func TestDraftsHandedOff(t *testing.T) {
	r := newEditRig(t, true, "discord", draftTurn)
	r.caps.DMFromGroups, r.caps.Reports = true, true
	st := engineStory("Chat", draftFake{enginetest.NewFake(), draftTurn})
	st.Drafts = true
	r.restartWith(map[string]*story.Story{"chat": st})
	ctx := from(group, alice, r.clock.Now())
	in := draftNets["discord"]
	ctx.Buttons, ctx.DM = true, aliceDM
	ctx.Edit, ctx.EditLimit, ctx.EditWindow, ctx.Styles = in.Edit, in.EditLimit, in.EditWindow, in.Styles
	r.c.tool(storyTool, map[string]string{"args": "chat"}, ctx)
	h := handoffOf(t, r.ops())
	if h.Chat != aliceDM || !strings.HasPrefix(h.Text, "Starting 📖 Chat") {
		t.Fatalf("the DM post %+v", h)
	}
	r.report(h.ID, aliceDM, true, "")
	r.clock.advance(time.Minute)
	got := draftOps(r.ops(), map[string]string{})
	if !slices.Contains(got, "edit **Draft:** I like tea > **Draft:** I like ~~tea~~ cake") {
		t.Fatalf("ops %q", got)
	}
	if p := r.playOf(aliceDM); p == nil || p.Edits == nil {
		t.Fatalf("the DM's play %+v", p)
	}
}

// startOverFake is draftFake whose Carry finds no state of another build
// fits: a play carried over to it starts again.
type startOverFake struct{ draftFake }

func (startOverFake) Carry([]byte) ([]byte, bool, *story.Mark, error) { return nil, false, nil, nil }

// TestDraftsCarried: a play with drafts whose saved state no longer fits
// its story's rebuilt Engine starts again, keeping what its chat can
// edit and show.
func TestDraftsCarried(t *testing.T) {
	r := newEditRig(t, true, "signal", draftTurn)
	r.storyIn("chat", draftNets["signal"])
	r.ops()
	was := *r.playOf(bobChat).Edits
	st := engineStory("Chat", startOverFake{draftFake{enginetest.NewFake(), draftTurn}})
	st.Drafts = true
	r.restartWith(map[string]*story.Story{"chat": st})
	if want := "story chat carried over: " + carriedStart; !strings.Contains(r.logs.String(), want) {
		t.Fatalf("no %q in\n%s", want, r.logs)
	}
	p := r.playOf(bobChat)
	if p == nil || p.Edits == nil || *p.Edits != was {
		t.Fatalf("the carried play %+v", p)
	}
	r.clock.advance(time.Minute)
	if got := draftOps(r.ops(), map[string]string{}); !slices.Contains(got, "edit **Draft:** I like tea > **Draft:** I like ~~tea~~ cake") {
		t.Fatalf("ops %q", got)
	}
}

// TestDraftsRestarted: once storyengine restarts, the next state of an
// unfinished draft is a new post, never an edit of a post signalbot
// forgot on its own restart, so its sent line shows.
func TestDraftsRestarted(t *testing.T) {
	r := newEditRig(t, true, "signal", draftTurn)
	r.storyIn("chat", draftNets["signal"])
	ids := map[string]string{}
	var got []string
	for i := 0; i < 600 && !slices.Contains(got, "post **Draft:** I like tea"); i++ {
		r.clock.advance(time.Second)
		got = append(got, draftOps(r.ops(), ids)...)
	}
	if p := r.playOf(bobChat); p == nil || len(p.DraftPosts) != 1 {
		t.Fatalf("no draft in flight: %q", got)
	}
	st := engineStory("Chat", draftFake{enginetest.NewFake(), draftTurn})
	st.Drafts = true
	r.restartWith(map[string]*story.Story{"chat": st})
	if p := r.playOf(bobChat); p == nil || len(p.DraftPosts) != 0 {
		t.Fatalf("drafts kept over a restart: %+v", p)
	}
	r.clock.advance(time.Minute)
	got = draftOps(r.ops(), ids)
	if len(got) < 2 || got[0] != "post **Draft:** I like ~~tea~~ cake" || got[1] != "edit **Draft:** I like ~~tea~~ cake > **Bob**: I like cake" {
		t.Fatalf("after the restart %q", got)
	}
}
