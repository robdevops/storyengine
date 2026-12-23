package chatstory_test

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"github.com/robdevops/storyengine/internal/chatstory"
	"github.com/robdevops/storyengine/internal/chatvm/chatvmtest"
	"github.com/robdevops/storyengine/story"
	"github.com/robdevops/storyengine/story/enginetest"
)

func engine(t *testing.T, o chatvmtest.Options) *chatstory.Engine {
	t.Helper()
	gm := chatvmtest.Build(t, o)
	e, err := chatstory.New(gm.G, chatstory.Options{Code: gm.Bytes, Remember: "Bob will remember that", Overlay: []string{"Alice logs off", "Bob waits"}})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestConformance(t *testing.T) {
	for _, o := range []chatvmtest.Options{{}, {Loader: true, Years: true}, {Script: "Hi Bob<<<<<<Hello~"}} {
		enginetest.Conformance(t, engine(t, o), enginetest.Options{Kept: []string{chatstory.Kept}})
	}
}

// play steps e from the start, taking choice pick at each, and is its
// turns.
func play(t *testing.T, e *chatstory.Engine, vars story.Vars, pick int) []story.Turn {
	t.Helper()
	var out []story.Turn
	var state []byte
	target := story.EngineStart
	for range 50 {
		tu, err := e.Step(state, target, vars)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, tu)
		if tu.End {
			return out
		}
		target = story.EngineGo
		if len(tu.Choices) > 0 {
			target = tu.Choices[pick].Target
		}
		state, vars = tu.State, tu.Vars
	}
	t.Fatal("no end")
	return nil
}

func lineAt(tu story.Turn, text string) int { return slices.Index(tu.Lines, text) }

// TestTurns: the partner's lines, waited for as the chapter's clock
// waits; notes as the app's own; the choices' labels; the reply as a
// draft edited in place and then sent; the remember note and the end's
// overlay; and the chapters as marks.
func TestTurns(t *testing.T) {
	e := engine(t, chatvmtest.Options{Years: true})
	turns := play(t, e, story.Vars{}, 0)
	if len(turns) != 4 {
		t.Fatalf("%d turns", len(turns))
	}
	first := turns[0]
	if first.Mark == nil || first.Mark.ID != story.EngineDay(1) || first.Mark.Label != "2001" {
		t.Errorf("first mark %+v", first.Mark)
	}
	if i := lineAt(first, "Hi Alice"); i != 0 || first.System[i] || !slices.Equal(first.Waits[i], []story.Span{{D: 500 * time.Millisecond}}) {
		t.Errorf("first line %d, waits %v", i, first.Waits)
	}
	if i := lineAt(first, "Bob is here"); i < 0 || !first.System[i] ||
		!slices.Equal(first.Waits[i], []story.Span{{D: 1500 * time.Millisecond, Typing: true}, {D: 250 * time.Millisecond}}) {
		t.Errorf("note %d, waits %v", i, first.Waits)
	}
	var labels []string
	for _, c := range first.Choices {
		labels = append(labels, c.Text)
		if c.Reply != "" {
			t.Errorf("choice %q has a reply", c.Text)
		}
	}
	if !slices.Equal(labels, []string{"Yes", "No", "Maybe"}) {
		t.Errorf("choices %q", labels)
	}

	reply := turns[1]
	var drafts []story.Draft
	for i := range reply.Lines {
		if d, ok := reply.Drafts[i]; ok {
			drafts = append(drafts, d)
		}
	}
	if len(drafts) != 3 || drafts[0].Message != drafts[2].Message || drafts[0].Prefix != "Draft" || drafts[0].Text() != "Yes Bob" ||
		drafts[1].Text() != "Yes Alice" || !drafts[2].Sent || drafts[2].Prefix != "" || drafts[2].Text() != "Yes Alice" {
		t.Fatalf("drafts %+v", drafts)
	}
	if drafts[1].Spans[1] != (story.TextSpan{Kind: story.SpanStruck, Text: " Bob"}) {
		t.Errorf("struck %+v", drafts[1].Spans)
	}
	if !slices.Equal(reply.Waits[1], []story.Span{{D: 2 * time.Second, Typing: true}}) || !slices.Equal(reply.Waits[2], []story.Span{{D: 2 * time.Second, Typing: true}}) {
		t.Errorf("draft waits %v", reply.Waits)
	}
	if i := lineAt(reply, "Bob will remember that"); i < 0 || !reply.System[i] {
		t.Errorf("remember note %d", i)
	}
	if i := lineAt(reply, "Alice logs off"); i < 0 || !reply.System[i] || reply.Lines[i+1] != "Bob waits" {
		t.Errorf("overlay %d", i)
	}
	if reply.Next != story.EngineGo {
		t.Errorf("chapter's end goes on to %q", reply.Next)
	}

	second := turns[2]
	if second.Mark == nil || second.Mark.ID != story.EngineDay(2) || second.Mark.Label != "2002" || len(second.Choices) != 3 {
		t.Errorf("second chapter %+v", second.Mark)
	}
	last := turns[3]
	if !last.End || last.Place != chatstory.Ending || lineAt(last, "Hi again") < 0 {
		t.Errorf("last turn %+v", last)
	}
	if lineAt(last, "Alice logs off") >= 0 {
		t.Error("an overlay at an end with no flag")
	}
}

// TestLeftBehind: a draft erased whole is left behind, and the sent
// text is a message of its own.
func TestLeftBehind(t *testing.T) {
	e := engine(t, chatvmtest.Options{Script: "Hi Bob<<<<<<Hello~"})
	reply := play(t, e, story.Vars{}, 0)[1]
	var drafts []story.Draft
	for i := range reply.Lines {
		if d, ok := reply.Drafts[i]; ok {
			drafts = append(drafts, d)
		}
	}
	if len(drafts) != 3 || !drafts[1].Left || drafts[1].Message != drafts[0].Message || drafts[2].Message == drafts[1].Message || !drafts[2].Sent {
		t.Fatalf("drafts %+v", drafts)
	}
}

// TestCarriedValues: the saved values are kept across plays, as the
// game's are: a chapter played again sees what a later chapter saved.
// With the loader, the chapter that asks whether Alice and Bob have
// met comes first.
func TestCarriedValues(t *testing.T) {
	e := engine(t, chatvmtest.Options{Loader: true})
	if e.Chapters() != 2 || e.Classes() != 3 || e.Titled() || e.FirstLabel() != "Chapter 1" {
		t.Errorf("%d chapters of %d, titled %v, %q", e.Chapters(), e.Classes(), e.Titled(), e.FirstLabel())
	}
	turns := play(t, e, story.Vars{}, 1)
	for _, tu := range turns {
		if lineAt(tu, "Hi again") >= 0 {
			t.Fatal("met before they meet")
		}
	}
	kept := turns[len(turns)-1].Vars
	if _, ok := kept[chatstory.Kept]; !ok {
		t.Fatalf("no kept values: %v", kept)
	}
	again := play(t, e, kept, 1)
	found := false
	for _, tu := range again {
		found = found || lineAt(tu, "Hi again") >= 0
	}
	if !found {
		t.Error("a replay forgets what was saved")
	}
	// Entering the first chapter's mark with the kept values does too.
	m := turns[0].Mark
	tu, err := e.Step(m.State, m.ID, kept)
	if err != nil {
		t.Fatal(err)
	}
	if tu.Mark == nil || tu.Mark.ID != m.ID {
		t.Errorf("entering the mark reports %+v", tu.Mark)
	}
	next, err := e.Step(tu.State, tu.Choices[1].Target, tu.Vars)
	if err != nil || lineAt(next, "Hi again") < 0 && lineAt(tu, "Hi again") < 0 {
		t.Errorf("the mark entered again forgets what was saved (%v)", err)
	}
}

// TestCarry: a state of another build of the game's code carries over
// when its answers still play; a junk state doesn't.
func TestCarry(t *testing.T) {
	gm := chatvmtest.Build(t, chatvmtest.Options{})
	old, err := chatstory.New(gm.G, chatstory.Options{Code: []byte("an older build")})
	if err != nil {
		t.Fatal(err)
	}
	e, err := chatstory.New(gm.G, chatstory.Options{Code: gm.Bytes})
	if err != nil {
		t.Fatal(err)
	}
	tu, err := old.Step(nil, story.EngineStart, story.Vars{})
	if err != nil {
		t.Fatal(err)
	}
	now, exact, _, err := e.Carry(tu.State)
	if err != nil || !exact || slices.Equal(now, tu.State) {
		t.Fatalf("carried exact %v, %v", exact, err)
	}
	a, err := old.Step(tu.State, story.EngineChoice(0), tu.Vars)
	if err != nil {
		t.Fatal(err)
	}
	b, err := e.Step(tu.State, story.EngineChoice(0), tu.Vars)
	if err != nil || !slices.Equal(a.Lines, b.Lines) {
		t.Errorf("a carried state plays otherwise (%v)", err)
	}
	if _, _, _, err := e.Carry([]byte("junk")); err == nil {
		t.Error("carried junk")
	}
	if _, err := e.Step([]byte(`{"v":"x","c":9,"s":true}`), story.EngineGo, nil); err == nil {
		t.Error("stepped a state of no chapter")
	}
}

// TestRun: a run offers the story's sites and ends at its ending.
func TestRun(t *testing.T) {
	e := engine(t, chatvmtest.Options{})
	r := e.Run(rand.New(rand.NewPCG(1, 0)), 100, story.Vars{})
	if r.Err != nil || r.End != chatstory.Ending || len(r.Offered) != 2 || r.Counts["chapters"] != 2 || r.Counts["choices"] != 2 {
		t.Errorf("run %+v", r)
	}
	for _, o := range r.Offered {
		if !slices.Contains(e.Sites(), o) {
			t.Errorf("offered %q, no site", o)
		}
	}
	if len(e.Check(true)) != 0 {
		t.Errorf("check %q", e.Check(true))
	}
}

// TestCheck: a chapter that runs for ever is a problem.
func TestCheck(t *testing.T) {
	e := engine(t, chatvmtest.Options{Spin: true})
	if p := e.Check(false); len(p) != 1 {
		t.Errorf("check %q", p)
	}
	if p := e.Check(true); len(p) != 1 {
		t.Errorf("check each %q", p)
	}
}

// TestAway: where the last chapter can post a line saying Alice goes
// away, the story has two endings, and plays reach each.
func TestAway(t *testing.T) {
	if e := engine(t, chatvmtest.Options{}); len(e.Endings()) != 1 || e.Has(chatstory.Away) {
		t.Errorf("endings %q", e.Endings())
	}
	e := engine(t, chatvmtest.Options{Away: true})
	if !slices.Equal(e.Endings(), []string{chatstory.Ending, chatstory.Away}) || !e.Has(chatstory.Away) {
		t.Fatalf("endings %q", e.Endings())
	}
	turns := play(t, e, story.Vars{}, 2)
	if last := turns[len(turns)-1]; last.Place != chatstory.Away || lineAt(last, "Alice is away") < 0 {
		t.Errorf("away end %q at %q", last.Lines, last.Place)
	}
	if last := play(t, e, story.Vars{}, 0); last[len(last)-1].Place != chatstory.Ending {
		t.Errorf("end at %q", last[len(last)-1].Place)
	}
	reached := map[string]bool{}
	for seed := range uint64(20) {
		r := e.Run(rand.New(rand.NewPCG(seed, 0)), 100, story.Vars{})
		if r.Err != nil {
			t.Fatal(r.Err)
		}
		reached[r.End] = true
	}
	if !reached[chatstory.Ending] || !reached[chatstory.Away] || len(reached) != 2 {
		t.Errorf("runs reach %v", reached)
	}
	enginetest.Conformance(t, e, enginetest.Options{Kept: []string{chatstory.Kept}})
}

// TestRanOutCarries: a play that runs out in a chapter before the last
// is a state of the story: it carries exactly.
func TestRanOutCarries(t *testing.T) {
	e := engine(t, chatvmtest.Options{Loader: true, Spin: true})
	var tu story.Turn
	for _, tu = range play(t, e, story.Vars{}, 0) {
	}
	if tu.Place != story.EngineRanOut {
		t.Fatalf("ran out at %q", tu.Place)
	}
	if _, exact, at, err := e.Carry(tu.State); err != nil || !exact || at != nil {
		t.Errorf("carried exact %v, at %v (%v)", exact, at, err)
	}
}

// TestCarryChanged: a state of another build whose choices this build
// shows otherwise carries to the start of its chapter, with the saved
// values it had then; Step on it says the story changed.
func TestCarryChanged(t *testing.T) {
	gm := chatvmtest.Build(t, chatvmtest.Options{})
	old, err := chatstory.New(gm.G, chatstory.Options{Code: []byte("an older build")})
	if err != nil {
		t.Fatal(err)
	}
	e, err := chatstory.New(gm.G, chatstory.Options{Code: gm.Bytes})
	if err != nil {
		t.Fatal(err)
	}
	var tu story.Turn
	turns := play(t, old, story.Vars{}, 0)
	for _, tu = range turns {
		if tu.Mark != nil && tu.Mark.ID == story.EngineDay(2) {
			break
		}
	}
	var s map[string]any
	if err := json.Unmarshal(tu.State, &s); err != nil || len(tu.Choices) != 3 {
		t.Fatalf("second chapter's state %s (%v)", tu.State, err)
	}
	prefs, _ := json.Marshal(s["p"])
	s["o"] = []int{1, 2}
	changed, _ := json.Marshal(s)
	now, exact, at, err := e.Carry(changed)
	if err != nil || exact || now != nil || at == nil {
		t.Fatalf("carried exact %v, at %v (%v)", exact, at, err)
	}
	if at.ID != story.EngineDay(2) || at.Vars[chatstory.Kept] != string(prefs) || len(s["p"].([]any)) == 0 {
		t.Errorf("carried to %q with %v, want %s", at.ID, at.Vars, prefs)
	}
	if _, err := e.Step(changed, story.EngineChoice(0), tu.Vars); !errors.Is(err, story.ErrChanged) {
		t.Errorf("step: %v", err)
	}
	if _, err := e.Step(at.State, at.ID, at.Vars); err != nil {
		t.Errorf("step into the mark: %v", err)
	}
}
