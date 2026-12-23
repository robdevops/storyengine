package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/robdevops/storyengine/story"
	"github.com/robdevops/storyengine/story/enginetest"
)

// engineStory is an engine story of e as a reader makes one: no
// passages, its start EngineStart, labelled "Day 1".
func engineStory(title string, e story.Engine) *story.Story {
	return &story.Story{Title: title, Start: story.EngineStart, Engine: e, Plain: "Alice", BusyOwn: true,
		Kept: slices.Clone(enginetest.FakeKept), Passages: map[string]*story.Passage{},
		Checkpoints: []story.Link{{Target: story.EngineStart, Text: "Day 1"}}}
}

// startWith (re)starts the rig's server as start does, with extra as
// stories read beside those in its folder, before the saves are
// restored.
func (r *rig) startWith(extra map[string]*story.Story) {
	r.t.Helper()
	cfg, err := loadConfig(func(k string) string {
		if k == "STORY_STATE_DIR" {
			return r.dir
		}
		return ""
	})
	if err != nil {
		r.t.Fatal(err)
	}
	s, st, err := openServer(cfg, r.clock, log.New(r.logs, "", 0))
	if err != nil {
		r.t.Fatal(err)
	}
	for id, x := range extra {
		s.stories[id] = x
	}
	s.finish(st)
	r.s = s
	caps := r.caps
	caps.Buttons, caps.WatchReplies = true, true
	r.c = connectCaps(r.t, r.s, caps, r.model)
	r.at = "0"
}

// restartWith is restart with extra as stories too.
func (r *rig) restartWith(extra map[string]*story.Story) {
	r.t.Helper()
	r.c.outbox(r.at)
	r.c.close()
	r.s.stopTimers()
	r.s.save()
	r.startWith(extra)
}

// newEngineRig is a rig whose story "chat" is played by e.
func newEngineRig(t *testing.T, e story.Engine) *rig {
	t.Helper()
	r := newRig(t, nil)
	r.restartWith(map[string]*story.Story{"chat": engineStory("Chat", e)})
	return r
}

// replyFake is the Fake with a Reply on its first menu's choices: one
// that differs from the button's text, and one the same.
type replyFake struct{ *enginetest.Fake }

func (f replyFake) Step(state []byte, target string, vars story.Vars) (story.Turn, error) {
	t, err := f.Fake.Step(state, target, vars)
	for i := range t.Choices {
		switch t.Choices[i].Text {
		case "Coffee?":
			t.Choices[i].Reply = "Coffee, please."
		case "A walk?":
			t.Choices[i].Reply = "A walk?"
		}
	}
	return t, err
}

// play is the rig's chat's play, as it is now.
func (r *rig) playOf(chat string) *play {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	if ch := r.s.chats[chat]; ch != nil {
		return ch.Play
	}
	return nil
}

// chainEngine is a story in a line, as long as asked: Alice asks
// questions in turn, each answered "Yes." or "No.", a new day starting
// every days questions, and it ends after the last. A state is 'C', the
// version, then each answer. Version 2 rewords question changed, if it
// isn't 0, and those after it: a state that answered one of them carries
// to it only from the last day before.
type chainEngine struct {
	questions, days int
	version         byte
	changed         int
	runs            atomic.Int32
}

// chainEnd is the chainEngine's one ending.
const chainEnd = "\x01end:00c0ffee00c0ffee"

func (e *chainEngine) Endings() []string { return []string{chainEnd} }
func (e *chainEngine) Sites() []string   { return []string{"\x01site:00c0ffee00c0ffee"} }
func (e *chainEngine) Assets() (pictures, sounds []string) {
	return nil, nil
}
func (e *chainEngine) Check(bool) []string { return nil }
func (e *chainEngine) Has(id string) bool {
	return story.EngineToken(id) || id == chainEnd || id == story.EngineRanOut
}

// answers are a state's answers, if it is a chainEngine's.
func (e *chainEngine) answers(state []byte) ([]byte, byte, bool) {
	if len(state) < 2 || state[0] != 'C' || len(state)-2 > e.questions {
		return nil, 0, false
	}
	for _, a := range state[2:] {
		if a > 1 {
			return nil, 0, false
		}
	}
	return state[2:], state[1], true
}

func (e *chainEngine) stateOf(answers []byte) []byte {
	return append([]byte{'C', e.version}, answers...)
}

// mark is the mark at question q, if a day starts there.
func (e *chainEngine) mark(answers []byte) *story.Mark {
	q := len(answers)
	if q == 0 || q%e.days != 0 || q == e.questions {
		return nil
	}
	n := q/e.days + 1
	return &story.Mark{ID: story.EngineDay(n), Label: "Day " + strconv.Itoa(n), State: e.stateOf(answers), Vars: story.Vars{}}
}

func (e *chainEngine) Carry(state []byte) ([]byte, bool, *story.Mark, error) {
	a, v, ok := e.answers(state)
	if !ok {
		return nil, false, nil, story.ErrChanged
	}
	if v == e.version || e.changed == 0 || len(a) < e.changed {
		return e.stateOf(a), true, nil, nil
	}
	for q := e.changed - 1; q > 0; q-- {
		if m := e.mark(a[:q]); m != nil {
			return m.State, false, m, nil
		}
	}
	return nil, false, nil, nil
}

func (e *chainEngine) turn(answers []byte) story.Turn {
	q := len(answers)
	t := story.Turn{State: e.stateOf(answers), Vars: story.Vars{}, Place: story.EngineGo, Mark: e.mark(answers)}
	t.Speaker = "alice"
	if q == e.questions {
		t.Lines, t.End, t.Place = []string{"That was all."}, true, chainEnd
		return t
	}
	t.Lines = []string{"Question " + strconv.Itoa(q+1) + "?"}
	t.Choices = []story.Link{{Text: "Yes.", Target: story.EngineChoice(0)}, {Text: "No.", Target: story.EngineChoice(1)}}
	return t
}

func (e *chainEngine) Step(state []byte, target string, vars story.Vars) (story.Turn, error) {
	if target == story.EngineStart {
		return e.turn(nil), nil
	}
	now, exact, _, err := e.Carry(state)
	if err != nil || !exact {
		return story.Turn{}, story.ErrChanged
	}
	a, _, _ := e.answers(now)
	switch {
	case target == story.EngineChoice(0) || target == story.EngineChoice(1):
		if len(a) == e.questions {
			return story.Turn{}, fmt.Errorf("no question")
		}
		return e.turn(append(slices.Clone(a), target[2]-'0')), nil
	case e.mark(a) != nil && target == e.mark(a).ID:
		return e.turn(a), nil
	}
	return story.Turn{}, fmt.Errorf("a target the story isn't at")
}

func (e *chainEngine) Run(rng *rand.Rand, limit int, kept story.Vars) story.RunResult {
	e.runs.Add(1)
	res := story.RunResult{Kept: story.Vars{}, Counts: map[string]int{"days": 1}}
	var state []byte
	target := story.EngineStart
	for steps := 0; ; steps++ {
		if steps == limit {
			res.Stuck = true
			return res
		}
		t, err := e.Step(state, target, nil)
		if err != nil {
			res.Err = err
			return res
		}
		if t.Mark != nil {
			res.Counts["days"]++
		}
		if t.End {
			res.End = t.Place
			return res
		}
		res.Offered = e.Sites()
		target, state = t.Choices[rng.IntN(len(t.Choices))].Target, t.State
	}
}

// loadingEngine is an Engine still being built until built is closed.
type loadingEngine struct {
	story.Engine
	built chan struct{}
}

func (e loadingEngine) Ready() bool {
	select {
	case <-e.built:
		return true
	default:
		return false
	}
}

// postsOf is the text of the posts among ops.
func postsOf(ops []outboxOp) []string {
	var out []string
	for _, o := range ops {
		if o.Op == "post" {
			out = append(out, o.Text)
		}
	}
	return out
}

// pressing is the data of the button labelled label among ops, the
// latest such.
func pressing(t *testing.T, ops []outboxOp, label string) string {
	t.Helper()
	for i := len(ops) - 1; i >= 0; i-- {
		for _, row := range ops[i].Buttons {
			for _, b := range row {
				if b.Label == label {
					return b.Data
				}
			}
		}
	}
	t.Fatalf("no button %q in %+v", label, ops)
	return ""
}

// answer presses label on the latest question in chat and plays on a
// minute: the ops queued meanwhile.
func (r *rig) answer(chat string, ops []outboxOp, label string) []outboxOp {
	r.t.Helper()
	if got := r.press(pressing(r.t, ops, label), chat, bob); got != "" {
		r.t.Fatalf("press %q: %q", label, got)
	}
	r.clock.advance(time.Minute)
	return r.ops()
}

// TestEnginePlay: an engine story plays as a Twee story does: lines, a
// picture's line and the reader's own, a menu, a choice whose reply
// differs from its button posted, a wait with its own bracketed busy
// line and no other, two days' marks, and an ending.
func TestEnginePlay(t *testing.T) {
	r := newEngineRig(t, replyFake{enginetest.NewFake()})
	if got := words(r.story("chat", bobChat, bob, true)); !strings.HasPrefix(got, "Starting 📖 Chat") {
		t.Fatalf("start %q", got)
	}
	r.clock.advance(time.Minute)
	ops := r.ops()
	if got := postsOf(ops); !slices.Equal(got, []string{"**Alice:** Hi Bob, are you awake?", "**You**: Barely.", "**Alice:** Look at this."}) {
		t.Fatalf("the start %q", got)
	}
	if p := r.playOf(bobChat); p.Passage != story.EngineGo || p.State == nil || p.Visits != nil || p.Mark != nil {
		t.Fatalf("the play %+v", p)
	}
	ops = r.answer(bobChat, ops, "Coffee?")
	got := postsOf(ops)
	if !slices.Equal(got, []string{"**You**: Coffee, please.", "**Alice:** Coffee suits Alice.", "**Alice:** The kettle wants ten more minutes.", "_[Alice is DOZING]_"}) {
		t.Fatalf("after coffee %q", got)
	}
	if !slices.ContainsFunc(ops, func(o outboxOp) bool {
		return o.Op == "buttons" && len(o.Buttons) > 0 && o.Buttons[0][0].Label == "✓ Coffee?"
	}) {
		t.Errorf("no ✓ on the choice made: %+v", ops)
	}
	r.clock.advance(5 * time.Minute)
	if got := r.posts(); len(got) != 0 {
		t.Fatalf("a second busy line, or the wait cut short: %q", got)
	}
	r.clock.advance(10 * time.Minute)
	ops = r.ops()
	if got := postsOf(ops); !slices.Equal(got, []string{"**Alice:** Back. Has Bob napped?", "**Alice:** Listen.", "**You**: Nice.", "_[Choices]_"}) {
		t.Fatalf("days two and three %q", got)
	}
	p := r.playOf(bobChat)
	if len(p.Reached) != 2 || p.Reached[0].Label != "Day 2" || p.Reached[1].Label != "Day 3" || p.Mark.Passage != story.EngineDay(3) ||
		p.Reached[0].State == "" || p.Reached[0].Speaker != "alice" {
		t.Fatalf("the marks %+v", p.Reached)
	}
	ops = r.answer(bobChat, ops, "Stay.")
	if got := postsOf(ops); len(got) != 2 || got[0] != "**Alice:** Then stay." || !strings.HasPrefix(got[1], "— The End —\n1 of 3 endings found.") {
		t.Fatalf("the ending %q", got)
	}
	r.s.mu.Lock()
	found := r.s.chats[bobChat].Found["chat"]
	r.s.mu.Unlock()
	if !slices.Equal(found, []string{enginetest.FakeEnding("stay")}) {
		t.Errorf("found %q", found)
	}
}

// TestEngineSameReply: a choice whose reply is its button's text posts
// no reply of its own: its button shows it chosen.
func TestEngineSameReply(t *testing.T) {
	r := newEngineRig(t, replyFake{enginetest.NewFake()})
	r.story("chat", bobChat, bob, true)
	r.clock.advance(time.Minute)
	ops := r.answer(bobChat, r.ops(), "A walk?")
	if got := postsOf(ops); !slices.Equal(got, []string{"**Alice:** The park is empty.", "**Alice:** Left or right?"}) {
		t.Fatalf("after the walk %q", got)
	}
	if !slices.ContainsFunc(ops, func(o outboxOp) bool {
		return o.Op == "buttons" && len(o.Buttons) > 1 && o.Buttons[1][0].Label == "✓ A walk?"
	}) {
		t.Errorf("no ✓ on the choice made: %+v", ops)
	}
}

// fakeToEnd plays r's chat's Fake story from its start to its ending
// "stay", by both days: the ops of its menus.
func fakeToEnd(r *rig) {
	r.t.Helper()
	r.story("chat", bobChat, bob, true)
	r.clock.advance(time.Minute)
	ops := r.answer(bobChat, r.ops(), "Coffee?")
	r.clock.advance(15 * time.Minute)
	ops = append(ops, r.ops()...)
	r.answer(bobChat, ops, "Stay.")
}

// TestEngineRewind: once an ending is found, /story rewind lists the
// start as "Day 1" and each day reached, in order; a rewind to one plays
// it again from its state, as it went the first time.
func TestEngineRewind(t *testing.T) {
	r := newEngineRig(t, enginetest.NewFake())
	fakeToEnd(r)
	if got := words(r.story("rewind nowhere", bobChat, bob, false)); got != "No checkpoint reached is called nowhere. Reached: Day 1, Day 2, Day 3." {
		t.Fatalf("/story rewind nowhere %q", got)
	}
	r.s.mu.Lock()
	ch := r.s.chats[bobChat]
	want := stateOfLocked(ch, ch.Reached[0].State)
	r.s.mu.Unlock()
	if got := words(r.story("rewind day 2", bobChat, bob, false)); got != "⏪ Day 2" {
		t.Fatalf("/story rewind day 2 %q", got)
	}
	p := r.playOf(bobChat)
	if p.Mark == nil || p.Mark.Passage != story.EngineDay(2) || len(p.Reached) != 1 {
		t.Fatalf("rewound to %+v, reached %+v", p.Mark, p.Reached)
	}
	r.s.mu.Lock()
	at := stateOfLocked(ch, p.Mark.State)
	r.s.mu.Unlock()
	if !bytes.Equal(at, want) || !bytes.Equal(p.State, want) { // day two's turn cuts at once: its state is the mark's
		t.Fatalf("the state %x, the mark's %x, want %x", p.State, at, want)
	}
	r.clock.advance(time.Minute)
	if got := r.posts(); !slices.Equal(got, []string{"**Alice:** Back. Has Bob napped?", "**Alice:** Listen.", "**You**: Nice.", "a. _Stay._\nb. _Leave._"}) {
		t.Fatalf("after the rewind %q", got)
	}
	if p := r.playOf(bobChat); len(p.Reached) != 2 || p.Reached[1].Label != "Day 3" {
		t.Fatalf("reached again %+v", p.Reached)
	}
	// Restarted: from the start, labelled "Day 1".
	r.story("restart", bobChat, bob, false)
	r.clock.advance(time.Minute)
	if got := r.posts(); len(got) == 0 || got[0] != "**Alice:** Hi Bob, are you awake?" {
		t.Fatalf("after the restart %q", got)
	}
}

// TestEngineRewindDay20: "day 2" is Day 2, not Day 20 or the others it
// starts.
func TestEngineRewindDay20(t *testing.T) {
	e := &chainEngine{questions: 24, days: 1, version: 1}
	r := newEngineRig(t, e)
	r.story("chat", bobChat, bob, true)
	r.clock.advance(time.Minute)
	ops := r.ops()
	for range e.questions {
		ops = r.answer(bobChat, ops, "Yes.")
	}
	if got := postsOf(ops); len(got) == 0 || !strings.HasPrefix(got[len(got)-1], "— The End —") {
		t.Fatalf("no ending %q", got)
	}
	r.s.mu.Lock()
	n := len(backMenu(r.s.stories["chat"], r.s.chats[bobChat].Reached))
	r.s.mu.Unlock()
	if n != 24 {
		t.Fatalf("%d checkpoints, want Day 1 to Day 24", n)
	}
	if got := words(r.story("rewind day 2", bobChat, bob, false)); got != "⏪ Day 2" {
		t.Fatalf("/story rewind day 2 %q", got)
	}
	r.clock.advance(time.Minute)
	if got := r.posts(); len(got) != 1 || !strings.HasPrefix(got[0], "**Alice:** Question 2?\n") {
		t.Fatalf("after the rewind %q", got)
	}
}

// TestEnginePastChoice: a past choice plays on from the state the
// question was asked at, and the same one again does too.
func TestEnginePastChoice(t *testing.T) {
	r := newEngineRig(t, enginetest.NewFake())
	fakeToEnd(r)
	r.s.mu.Lock()
	ch := r.s.chats[bobChat]
	a := ch.Asked[0]
	first := stateOfLocked(ch, a.State)
	r.s.mu.Unlock()
	if a.Passage != story.EngineGo || first == nil {
		t.Fatalf("the first question %+v", a)
	}
	for i := range 2 {
		if got := r.press(choiceData(a.Run, a.Step, 2), bobChat, bob); got != "" {
			t.Fatalf("past choice %d: %q", i, got)
		}
		r.clock.advance(time.Minute)
		if got := r.posts(); !slices.Contains(got, "**Alice:** The park is empty.") {
			t.Fatalf("past choice %d: %q", i, got)
		}
		p := r.playOf(bobChat)
		r.s.mu.Lock()
		turn, err := r.s.stories["chat"].Engine.Step(first, story.EngineChoice(1), story.Vars{})
		r.s.mu.Unlock()
		if err != nil || !bytes.Equal(p.State, turn.State) {
			t.Fatalf("past choice %d: state %x, want %x (%v)", i, p.State, turn.State, err)
		}
	}
}

// TestEnginePastChoiceChanged: a past choice whose state no longer fits
// the story read now is too old to go back to.
func TestEnginePastChoiceChanged(t *testing.T) {
	r := newEngineRig(t, &chainEngine{questions: 3, days: 10, version: 1})
	r.story("chat", bobChat, bob, true)
	r.clock.advance(time.Minute)
	ops := r.ops()
	for range 3 {
		ops = r.answer(bobChat, ops, "Yes.")
	}
	r.restartWith(map[string]*story.Story{"chat": engineStory("Chat", &chainEngine{questions: 3, days: 10, version: 2, changed: 1})})
	if got := r.press(choiceData(1, 2, 2), bobChat, bob); got != "That choice is too old to go back to." {
		t.Fatalf("past choice %q", got)
	}
}

// TestEngineSaved: a play's state, its marks' and its questions' go
// through story.json as they were, each state kept once in the chat.
func TestEngineSaved(t *testing.T) {
	r := newEngineRig(t, enginetest.NewFake())
	r.story("chat", bobChat, bob, true)
	r.clock.advance(time.Minute)
	ops := r.answer(bobChat, r.ops(), "Coffee?")
	r.clock.advance(15 * time.Minute)
	ops = r.ops()
	snapshot := func() []byte {
		r.s.mu.Lock()
		defer r.s.mu.Unlock()
		ch := r.s.chats[bobChat]
		b, err := json.Marshal(struct {
			State   []byte
			Mark    *mark
			Reached []mark
			Asked   []asked
			States  map[string][]byte
			Marks   map[string][]mark
		}{ch.Play.State, ch.Play.Mark, ch.Play.Reached, ch.Asked, ch.States, ch.Marks})
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	// The checkpoints the second question had reached, its marks' states
	// and all.
	reached := func() []byte {
		r.s.mu.Lock()
		defer r.s.mu.Unlock()
		ch := r.s.chats[bobChat]
		ms := reachedAt(ch, &ch.Asked[1])
		if len(ms) == 0 {
			t.Fatalf("the second question reached no checkpoint: %+v", ch.Asked[1])
		}
		var states [][]byte
		for _, m := range ms {
			if m.State == "" || stateOfLocked(ch, m.State) == nil {
				t.Fatalf("the checkpoint %+v has no state", m)
			}
			states = append(states, stateOfLocked(ch, m.State))
		}
		b, _ := json.Marshal(struct {
			Marks  []mark
			States [][]byte
		}{ms, states})
		return b
	}
	before, marks := snapshot(), reached()
	r.s.mu.Lock()
	ch := r.s.chats[bobChat]
	if len(ch.Asked) != 2 || ch.Asked[1].State == "" || ch.Asked[1].Marks == "" || len(ch.Marks) == 0 || len(ch.Play.Reached) != 2 || len(ch.States) != 3 { // the question of day three has its mark's state
		t.Fatalf("asked %+v, reached %+v, %d states", ch.Asked, ch.Play.Reached, len(ch.States))
	}
	r.s.mu.Unlock()
	r.restartWith(map[string]*story.Story{"chat": engineStory("Chat", enginetest.NewFake())})
	if after := snapshot(); !bytes.Equal(before, after) {
		t.Fatalf("after a restart\n%s\nwas\n%s", after, before)
	}
	if after := reached(); !bytes.Equal(marks, after) {
		t.Fatalf("the second question's checkpoints after a restart\n%s\nwere\n%s", after, marks)
	}
	if strings.Contains(r.logs.String(), "carried over") {
		t.Errorf("an unchanged play carried over:\n%s", r.logs)
	}
	// It plays on as it was.
	if got := postsOf(r.answer(bobChat, ops, "Leave.")); len(got) < 1 || got[0] != "**Alice:** Bye, Bob." {
		t.Fatalf("after the restart %q", got)
	}
}

// TestEngineSavesNotMoved: an engine story's unchanged saves, its play,
// marks, questions and endings found, stay as they are; saved under an
// id it had before, they move to it, as its marks' and endings' ids are
// all its own.
func TestEngineSavesNotMoved(t *testing.T) {
	r := newEngineRig(t, enginetest.NewFake())
	fakeToEnd(r)
	r.story("chat", bobChat, bob, true) // on again
	r.clock.advance(time.Minute)
	r.ops()
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	was, _ := json.Marshal(r.s.chats)
	logs := r.logs.String()
	r.s.moveSavesLocked()
	if now, _ := json.Marshal(r.s.chats); !bytes.Equal(was, now) || r.logs.String() != logs {
		t.Fatalf("unchanged saves moved:\n%s", strings.TrimPrefix(r.logs.String(), logs))
	}
	if strings.Contains(logs, "saves moved") || strings.Contains(logs, "saves left") {
		t.Fatalf("a load moved saves:\n%s", logs)
	}
	// Saved under the id "old": each place is one the story has.
	ch := r.s.chats[bobChat]
	ch.Play.Story, ch.Found["old"] = "old", ch.Found["chat"]
	delete(ch.Found, "chat")
	for i := range ch.Asked {
		ch.Asked[i].Story = "old"
	}
	r.s.formerly = map[string][]string{"old": {"chat"}}
	r.s.moveSavesLocked()
	if ch.Play.Story != "chat" || len(ch.Found["chat"]) != 1 || ch.Asked[0].Story != "chat" {
		t.Fatalf("not moved: %+v, found %v", ch.Play, ch.Found)
	}
}

// TestEngineCarried: a play saved by another build of its story plays on
// as it was if every answer it gave still fits; else from the last day
// that does, or from the start, saying so.
func TestEngineCarried(t *testing.T) {
	for _, tc := range []struct {
		name             string
		answers, changed int
		corrupt          bool
		first, how, then string
	}{
		{"exact", 2, 5, false, "", carriedExact, ""},
		{"day", 7, 5, false, "_[The story was updated, so it goes on from Day 2.]_", carriedCheckpoint, "**Alice:** Question 4?"},
		{"start", 2, 1, false, "_[The story was updated, so it goes on from the start.]_", carriedStart, "**Alice:** Question 1?"},
		{"newest mark", 7, 0, true, "_[The story was updated, so it goes on from Day 3.]_", carriedCheckpoint, "**Alice:** Question 7?"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newEngineRig(t, &chainEngine{questions: 10, days: 3, version: 1})
			r.story("chat", bobChat, bob, true)
			r.clock.advance(time.Minute)
			ops := r.ops()
			for range tc.answers {
				ops = r.answer(bobChat, ops, "Yes.")
			}
			if tc.corrupt {
				r.s.mu.Lock()
				r.s.chats[bobChat].Play.State = []byte("not a state")
				r.s.mu.Unlock()
			}
			e := &chainEngine{questions: 10, days: 3, version: 2, changed: tc.changed}
			r.restartWith(map[string]*story.Story{"chat": engineStory("Chat", e)})
			if want := "story chat carried over: " + tc.how; !strings.Contains(r.logs.String(), want) {
				t.Fatalf("no %q in\n%s", want, r.logs)
			}
			p := r.playOf(bobChat)
			if p.State[1] != 2 {
				t.Fatalf("the state %x, not this build's", p.State)
			}
			if tc.first == "" { // as it was: its question open
				if !p.Open {
					t.Fatalf("the play %+v", p)
				}
				got := postsOf(r.answer(bobChat, ops, "Yes."))
				if len(got) != 1 || got[0] != "**Alice:** Question 4?" {
					t.Fatalf("on %q", got)
				}
				return
			}
			r.story("", bobChat, bob, true)
			r.clock.advance(time.Minute)
			got := r.posts()
			if len(got) != 2 || got[0] != tc.first || got[1] != tc.then {
				t.Fatalf("carried over %q", got)
			}
			if strings.Contains(r.logs.String(), "Question") || strings.Contains(r.logs.String(), "Day ") {
				t.Errorf("story text in the log:\n%s", r.logs)
			}
		})
	}
}

// TestEngineMarkGone: a rewind to a day whose state no longer fits the
// story read now restarts it, saying so; one to a day that fits rewinds.
func TestEngineMarkGone(t *testing.T) {
	for _, tc := range []struct{ day, answer, first string }{
		{"day 3", "That checkpoint is gone; restarted from the start.", "**Alice:** Question 1?"},
		{"day 2", "⏪ Day 2", "**Alice:** Question 4?"},
	} {
		r := newEngineRig(t, &chainEngine{questions: 10, days: 3, version: 1})
		r.story("chat", bobChat, bob, true)
		r.clock.advance(time.Minute)
		ops := r.ops()
		for range 10 {
			ops = r.answer(bobChat, ops, "No.")
		}
		r.restartWith(map[string]*story.Story{"chat": engineStory("Chat", &chainEngine{questions: 10, days: 3, version: 2, changed: 5})})
		if got := words(r.story("rewind "+tc.day, bobChat, bob, false)); got != tc.answer {
			t.Fatalf("rewind to %s %q", tc.day, got)
		}
		r.clock.advance(time.Minute)
		if got := r.posts(); len(got) != 1 || !strings.HasPrefix(got[0], tc.first+"\n") {
			t.Fatalf("after the rewind to %s %q", tc.day, got)
		}
		if p := r.playOf(bobChat); p.State[1] != 2 {
			t.Errorf("rewound to %s: the state %x", tc.day, p.State)
		}
	}
}

// TestEngineMarkGoneUnbuilt: a rewind to a day whose state no longer
// fits, asked before the story read now has its Engine built, says so
// as one after the build does: the rewind waits for a build it can wait
// for, and a play rewound before one it can't is done starts from the
// start once it is, saying the checkpoint is gone.
func TestEngineMarkGoneUnbuilt(t *testing.T) {
	ended := func(t *testing.T) *rig {
		r := newEngineRig(t, &chainEngine{questions: 10, days: 3, version: 1})
		r.story("chat", bobChat, bob, true)
		r.clock.advance(time.Minute)
		ops := r.ops()
		for range 10 {
			ops = r.answer(bobChat, ops, "No.")
		}
		return r
	}
	t.Run("waited", func(t *testing.T) {
		r := ended(t)
		l := &lazyEngine{ready: make(chan struct{}), build: func() (story.Engine, error) {
			return &chainEngine{questions: 10, days: 3, version: 2, changed: 5}, nil
		}}
		r.restartWith(map[string]*story.Story{"chat": engineStory("Chat", l)})
		if l.Built() {
			t.Fatal("built at start")
		}
		if got := words(r.story("rewind day 3", bobChat, bob, false)); got != "That checkpoint is gone; restarted from the start." {
			t.Fatalf("rewind %q", got)
		}
		r.clock.advance(time.Minute)
		if got := r.posts(); len(got) != 1 || !strings.HasPrefix(got[0], "**Alice:** Question 1?\n") {
			t.Fatalf("after the rewind %q", got)
		}
	})
	t.Run("not waited", func(t *testing.T) {
		r := ended(t)
		built := make(chan struct{})
		r.restartWith(map[string]*story.Story{"chat": engineStory("Chat", loadingEngine{&chainEngine{questions: 10, days: 3, version: 2, changed: 5}, built})})
		if got := words(r.story("rewind day 3", bobChat, bob, false)); got != "⏪ Day 3" {
			t.Fatalf("rewind %q", got)
		}
		close(built)
		r.clock.advance(time.Minute)
		got := strings.Join(r.posts(), "\n")
		if !strings.Contains(got, "_"+checkpointGone+"_") || !strings.Contains(got, "**Alice:** Question 1?") || strings.Contains(got, "updated") {
			t.Fatalf("once built %q", got)
		}
		if p := r.playOf(bobChat); p == nil || p.State[1] != 2 || p.rewoundUnsure {
			t.Errorf("the play %+v", p)
		}
	})
}

// TestEngineSpeech: no speech key walks an engine story's choices, even
// where it has a passage of a choice's name.
func TestEngineSpeech(t *testing.T) {
	st := engineStory("Chat", enginetest.NewFake())
	st.Passages[story.EngineChoice(0)] = &story.Passage{Name: story.EngineChoice(0), Body: "Coffee?"}
	p := &play{Story: "chat", Keyboard: true}
	budget := 64
	if got := p.walkSpeech(st, story.Link{Text: "Coffee?", Target: story.EngineChoice(0)}, story.EngineGo, "", story.Vars{}, nil, nil, &budget); got != nil || budget != 64 {
		t.Fatalf("walked %+v, budget %d", got, budget)
	}
}

// TestEngineCheck: check plays a sample of an engine story, printing its
// counts: a clean one is ok, one whose plays run out is not. The server
// reads one with no problems, and plays no sample.
func TestEngineCheck(t *testing.T) {
	clean := &chainEngine{questions: 5, days: 2, version: 1}
	var out bytes.Buffer
	if code := report("chat.zip", engineStory("Chat", clean), nil, false, &out); code != 0 ||
		!strings.Contains(out.String(), "chat.zip: ok, interpreted, 1 endings\n") ||
		!strings.Contains(out.String(), "chat.zip: sample of 30 runs: 1 of 1 endings reached, 0 errors, 0 stuck, 0 choice points never offered\n") ||
		!strings.Contains(out.String(), "chat.zip: sample days: 90 in all, 3 to 3 a run\n") {
		t.Fatalf("clean: %d\n%s", code, out.String())
	}
	if n := clean.runs.Load(); n != 30 {
		t.Errorf("%d runs", n)
	}
	out.Reset()
	if code := report("fake.zip", engineStory("Fake", enginetest.NewFake()), nil, false, &out); code != 1 ||
		!strings.Contains(out.String(), "sample runs end in an error or run out") || strings.Contains(out.String(), "ok, interpreted") {
		t.Fatalf("ran out: %d\n%s", code, out.String())
	}
	out.Reset()
	problem := enginetest.NewFake()
	problem.Problems = []string{"1 part can't run"}
	if code := report("bad.zip", engineStory("Bad", problem), nil, false, &out); code != 1 || !strings.Contains(out.String(), "bad.zip: 1 part can't run\n") {
		t.Fatalf("a problem: %d\n%s", code, out.String())
	}

	served := &chainEngine{questions: 5, days: 2, version: 1}
	if rd := checked(engineStory("Chat", served), nil); rd.problems != 0 {
		t.Errorf("%d problems", rd.problems)
	}
	r := newRig(t, nil)
	r.restartWith(map[string]*story.Story{"chat": engineStory("Chat", served)})
	if n := served.runs.Load(); n != 0 {
		t.Errorf("the server ran %d sample runs", n)
	}
	if strings.Contains(r.logs.String(), "problem") {
		t.Errorf("problems logged:\n%s", r.logs)
	}
}

// TestEngineSize: 300 questions over 14 days make a story.json of under
// 300 KB, each state kept once.
func TestEngineSize(t *testing.T) {
	e := &chainEngine{questions: 300, days: 23, version: 1}
	r := newEngineRig(t, e)
	r.story("chat", bobChat, bob, true)
	r.clock.advance(time.Minute)
	ops := r.ops()
	for i := range e.questions {
		ops = r.answer(bobChat, ops, []string{"Yes.", "No."}[i%2])
	}
	r.s.mu.Lock()
	ch := r.s.chats[bobChat]
	if len(ch.Asked) != maxAsked || len(ch.Reached) != 13 {
		t.Fatalf("%d asked, %d reached", len(ch.Asked), len(ch.Reached))
	}
	seen := map[string]bool{}
	for k, b := range ch.States {
		if seen[string(b)] || stateKey(b) != k {
			t.Fatalf("state %s kept twice or under another key", k)
		}
		seen[string(b)] = true
	}
	if len(ch.States) != maxAsked { // each day's state is its question's
		t.Errorf("%d states", len(ch.States))
	}
	r.s.mu.Unlock()
	r.s.save()
	files, _ := filepath.Glob(filepath.Join(r.dir, "story*.json"))
	if len(files) != 1 {
		t.Fatalf("saved as %q", files)
	}
	// The file as written.
	b, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	if len(b) >= 300<<10 {
		t.Errorf("story.json holds %d bytes", len(b))
	}
	t.Logf("story.json: %d bytes", len(b))
}

// TestEngineLoading: a play of a story whose Engine is still being built
// waits, saying so once, while another story plays on in another chat;
// once built, it starts.
func TestEngineLoading(t *testing.T) {
	built := make(chan struct{})
	r := newRig(t, nil)
	r.restartWith(map[string]*story.Story{
		"late": engineStory("Late", loadingEngine{enginetest.NewFake(), built}),
		"chat": engineStory("Chat", enginetest.NewFake()),
	})
	if got := words(r.story("late", aliceDM, alice, true)); !strings.HasPrefix(got, "Starting") {
		t.Fatalf("start %q", got)
	}
	r.story("chat", bobChat, bob, true)
	var slow, other []string
	for range 6 {
		r.clock.advance(10 * time.Second)
		for _, o := range r.ops() {
			if o.Op != "post" {
				continue
			}
			if o.Chat == aliceDM {
				slow = append(slow, o.Text)
			} else {
				other = append(other, o.Text)
			}
		}
	}
	if !slices.Equal(slow, []string{"_[The story is loading.]_"}) {
		t.Fatalf("the slow story %q", slow)
	}
	if len(other) != 3 || other[0] != "**Alice:** Hi Bob, are you awake?" {
		t.Fatalf("the other story %q", other)
	}
	if p := r.playOf(aliceDM); p.State != nil || p.Next != story.EngineStart {
		t.Fatalf("waiting %+v", p)
	}
	close(built)
	r.clock.advance(time.Minute)
	if got := r.posts(); len(got) != 3 || got[0] != "**Alice:** Hi Bob, are you awake?" {
		t.Fatalf("once built %q", got)
	}
}

// TestEngineLoadingQuick: a play whose Engine is built before its first
// short wait ends starts with no word of loading.
func TestEngineLoadingQuick(t *testing.T) {
	built := make(chan struct{})
	r := newRig(t, nil)
	r.restartWith(map[string]*story.Story{"late": engineStory("Late", loadingEngine{enginetest.NewFake(), built})})
	r.story("late", aliceDM, alice, true)
	if p := r.playOf(aliceDM); p == nil || p.Delay != engineFirstRetry || p.State != nil {
		t.Fatalf("waiting %+v", p)
	}
	close(built)
	r.clock.advance(time.Minute)
	got := r.posts()
	if slices.Contains(got, "_"+engineLoading+"_") || !slices.Contains(got, "**Alice:** Hi Bob, are you awake?") {
		t.Fatalf("once built %q", got)
	}
}

// TestEngineLoadingCarried: a play saved by another build of its story,
// read while the Engine is still being built, carries over once it is
// built: a choice made meanwhile waits, then the play goes on from the
// last day that fits, saying so, rather than stopping.
func TestEngineLoadingCarried(t *testing.T) {
	r := newEngineRig(t, &chainEngine{questions: 10, days: 3, version: 1})
	r.story("chat", bobChat, bob, true)
	r.clock.advance(time.Minute)
	ops := r.ops()
	for range 6 {
		ops = r.answer(bobChat, ops, "Yes.")
	}
	built := make(chan struct{})
	e := loadingEngine{&chainEngine{questions: 10, days: 3, version: 2, changed: 5}, built}
	r.restartWith(map[string]*story.Story{"chat": engineStory("Chat", e)})
	if strings.Contains(r.logs.String(), "carried over") {
		t.Fatalf("carried over while being built:\n%s", r.logs)
	}
	if got := r.press(pressing(t, ops, "Yes."), bobChat, bob); got != "" {
		t.Fatalf("press %q", got)
	}
	r.clock.advance(10 * time.Second)
	if got := r.posts(); !slices.Contains(got, "_[The story is loading.]_") {
		t.Fatalf("while being built %q", got)
	}
	close(built)
	r.clock.advance(time.Minute)
	ops = r.ops()
	got := postsOf(ops)
	if len(got) != 2 || got[0] != "_[The story was updated, so it goes on from Day 2.]_" || got[1] != "**Alice:** Question 4?" {
		t.Fatalf("once built %q", got)
	}
	if want := "story chat carried over: " + carriedCheckpoint; !strings.Contains(r.logs.String(), want) {
		t.Fatalf("no %q in\n%s", want, r.logs)
	}
	p := r.playOf(bobChat)
	if p == nil || p.State[1] != 2 || !p.Open {
		t.Fatalf("the play %+v", p)
	}
	if got := postsOf(r.answer(bobChat, ops, "No.")); len(got) != 1 || got[0] != "**Alice:** Question 5?" {
		t.Fatalf("on %q", got)
	}
}
