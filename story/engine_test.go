package story_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/robdevops/storyengine/story"
	"github.com/robdevops/storyengine/story/enginetest"
)

// The fake engine, of either script version, keeps every promise.
func TestFakeConformance(t *testing.T) {
	for _, v := range []int{1, 2} {
		t.Run("version "+strconv.Itoa(v), func(t *testing.T) {
			enginetest.Conformance(t, &enginetest.Fake{Version: v}, enginetest.Options{Kept: enginetest.FakeKept, Reset: func() {}})
		})
	}
}

// nondeterministic numbers each Turn it gives, so no two are the same.
type nondeterministic struct {
	*enginetest.Fake
	n atomic.Int64
}

func (e *nondeterministic) Step(state []byte, target string, vars story.Vars) (story.Turn, error) {
	t, err := e.Fake.Step(state, target, vars)
	t.Lines = append(t.Lines, "Line "+strconv.FormatInt(e.n.Add(1), 10))
	return t, err
}

// badTarget gives its choices Targets that Has refuses.
type badTarget struct{ *enginetest.Fake }

func (e badTarget) Step(state []byte, target string, vars story.Vars) (story.Turn, error) {
	if n, ok := strings.CutPrefix(target, "\x01x"); ok {
		target = "\x01c" + n
	}
	t, err := e.Fake.Step(state, target, vars)
	for i := range t.Choices {
		t.Choices[i].Target = "\x01x" + strconv.Itoa(i)
	}
	return t, err
}

// shiftedTarget gives choice i the Target of choice i+1, and takes it
// back: Has takes every Target, but the scheme is not "\x01c<i>".
type shiftedTarget struct{ *enginetest.Fake }

func (e shiftedTarget) Step(state []byte, target string, vars story.Vars) (story.Turn, error) {
	if n, ok := strings.CutPrefix(target, "\x01c"); ok {
		if i, err := strconv.Atoi(n); err == nil {
			target = story.EngineChoice(i - 1)
		}
	}
	t, err := e.Fake.Step(state, target, vars)
	for i := range t.Choices {
		t.Choices[i].Target = story.EngineChoice(i + 1)
	}
	return t, err
}

// dayNext waits for a day token, which Has takes, instead of EngineGo.
type dayNext struct{ *enginetest.Fake }

func (e dayNext) Step(state []byte, target string, vars story.Vars) (story.Turn, error) {
	if target == story.EngineDay(2) {
		target = story.EngineGo
	}
	t, err := e.Fake.Step(state, target, vars)
	if t.Next == story.EngineGo {
		t.Next = story.EngineDay(2)
	}
	return t, err
}

// notANumber keeps a NaN, and marks an Inf, the same at each Step: a JSON
// encoder refuses them, but the engine is deterministic.
type notANumber struct{ *enginetest.Fake }

func (e notANumber) Step(state []byte, target string, vars story.Vars) (story.Turn, error) {
	t, err := e.Fake.Step(state, target, vars)
	if _, ok := t.Vars["rounds"]; ok {
		t.Vars["rounds"] = math.NaN()
	}
	if t.Mark != nil {
		m := *t.Mark
		m.Vars = maps.Clone(m.Vars)
		if m.Vars == nil {
			m.Vars = story.Vars{}
		}
		m.Vars["rounds"] = math.NaN()
		m.Vars["\x01journey"] = math.Inf(1)
		t.Mark = &m
	}
	return t, err
}

func (e notANumber) Run(rng *rand.Rand, limit int, kept story.Vars) story.RunResult {
	r := e.Fake.Run(rng, limit, kept)
	if _, ok := r.Kept["rounds"]; ok {
		r.Kept["rounds"] = math.NaN()
	}
	return r
}

// blankAsset adds an empty name to the Fake's asset scan.
type blankAsset struct{ *enginetest.Fake }

func (e blankAsset) Assets() (pictures, sounds []string) {
	p, s := e.Fake.Assets()
	return append(p, ""), append([]string{""}, s...)
}

// offEnding ends at an id Has takes but Endings doesn't list.
type offEnding struct{ *enginetest.Fake }

const unlisted = "\x01end:0000000000000000"

func (e offEnding) Has(id string) bool { return id == unlisted || e.Fake.Has(id) }

func (e offEnding) Step(state []byte, target string, vars story.Vars) (story.Turn, error) {
	t, err := e.Fake.Step(state, target, vars)
	if t.End && t.Place != story.EngineRanOut {
		t.Place = unlisted
	}
	return t, err
}

// badMark gives another Turn when a mark is entered again.
type badMark struct{ *enginetest.Fake }

func (e badMark) Step(state []byte, target string, vars story.Vars) (story.Turn, error) {
	t, err := e.Fake.Step(state, target, vars)
	if strings.HasPrefix(target, "\x01day") {
		t.Lines = append(t.Lines, "Welcome back, Bob.")
	}
	return t, err
}

// pathPlace keeps where the play is in its Place, as a path into the
// story, which Has refuses.
type pathPlace struct{ *enginetest.Fake }

func (e pathPlace) Step(state []byte, target string, vars story.Vars) (story.Turn, error) {
	t, err := e.Fake.Step(state, target, vars)
	if err == nil && !t.End {
		t.Place = "alpha.0.c-" + strconv.Itoa(len(t.Lines))
	}
	return t, err
}

// unkept gives a Vars key that is neither reserved nor kept.
type unkept struct{ *enginetest.Fake }

func (e unkept) Step(state []byte, target string, vars story.Vars) (story.Turn, error) {
	t, err := e.Fake.Step(state, target, vars)
	if t.Vars != nil {
		t.Vars["mood"] = "sunny"
	}
	return t, err
}

// twoWays posts a Next with its choices.
type twoWays struct{ *enginetest.Fake }

func (e twoWays) Step(state []byte, target string, vars story.Vars) (story.Turn, error) {
	t, err := e.Fake.Step(state, target, vars)
	if len(t.Choices) > 0 {
		t.Next = story.EngineGo
	}
	return t, err
}

// farPicture shows a picture past its last line.
type farPicture struct{ *enginetest.Fake }

func (e farPicture) Step(state []byte, target string, vars story.Vars) (story.Turn, error) {
	t, err := e.Fake.Step(state, target, vars)
	if t.Pictures == nil {
		t.Pictures = map[int]string{}
	}
	t.Pictures[len(t.Lines)] = "beach"
	return t, err
}

// looseCarry carries its own states to new bytes.
type looseCarry struct{ *enginetest.Fake }

func (e looseCarry) Carry(state []byte) ([]byte, bool, *story.Mark, error) {
	now, exact, at, err := e.Fake.Carry(state)
	return append(now, 0), exact, at, err
}

// otherRun's Run ends otherwise than its Steps do.
type otherRun struct{ *enginetest.Fake }

func (e otherRun) Run(rng *rand.Rand, limit int, kept story.Vars) story.RunResult {
	r := e.Fake.Run(rng, limit, kept)
	r.End, r.Err = "", nil
	r.Stuck = true
	return r
}

// panicky panics at a choice.
type panicky struct{ *enginetest.Fake }

func (e panicky) Step(state []byte, target string, vars story.Vars) (story.Turn, error) {
	if strings.HasPrefix(target, "\x01c1") {
		panic("boom")
	}
	return e.Fake.Step(state, target, vars)
}

// Each broken fake fails Conformance on the property it breaks.
func TestConformanceFailsBrokenEngines(t *testing.T) {
	problems := &enginetest.Fake{Version: 1, Problems: []string{"1 part can't run"}}
	for _, c := range []struct {
		name string
		e    story.Engine
		want string
	}{
		{"nondeterministic Step", &nondeterministic{Fake: enginetest.NewFake()}, "(property 1)"},
		{"nondeterministic Step, stepped again", &nondeterministic{Fake: enginetest.NewFake()}, "(property 2)"},
		{"a Target Has refuses", badTarget{enginetest.NewFake()}, "Has refuses choice 0's Target"},
		{"choice Targets shifted by one", shiftedTarget{enginetest.NewFake()}, "choice 0's Target \"\\x01c1\" is not \"\\x01c0\" (property 3)"},
		{"a Next that is a day", dayNext{enginetest.NewFake()}, "is not EngineGo (property 3)"},
		{"an End Place outside Endings", offEnding{enginetest.NewFake()}, "is not in Endings() (property 3)"},
		{"a mark entered again differs", badMark{enginetest.NewFake()}, "(property 5)"},
		{"a Place like a path into the story", pathPlace{enginetest.NewFake()}, "Has refuses the Place \"alpha.0.c-"},
		{"a Vars key neither reserved nor kept", unkept{enginetest.NewFake()}, "(property 9)"},
		{"choices with a Next", twoWays{enginetest.NewFake()}, "(property 4)"},
		{"a picture past the lines", farPicture{enginetest.NewFake()}, "(property 10)"},
		{"Check with problems", problems, "(property 6)"},
		{"Carry to other bytes", looseCarry{enginetest.NewFake()}, "(property 7)"},
		{"a Run that isn't its Steps", otherRun{enginetest.NewFake()}, "(property 8)"},
		{"a panicking Step", panicky{enginetest.NewFake()}, "panicked"},
	} {
		t.Run(c.name, func(t *testing.T) {
			v := enginetest.Violations(c.e, enginetest.Options{Kept: enginetest.FakeKept})
			if !slices.ContainsFunc(v, func(s string) bool { return strings.Contains(s, c.want) }) {
				t.Errorf("no violation with %q in %d: %q", c.want, len(v), v)
			}
		})
	}
	// The clean fake gives none, with any options.
	for _, o := range []enginetest.Options{{Kept: enginetest.FakeKept}, {Seeds: 3, Steps: 2, Kept: enginetest.FakeKept}, {Seeds: 50, Steps: 1000, Kept: enginetest.FakeKept}} {
		if v := enginetest.Violations(enginetest.NewFake(), o); len(v) > 0 {
			t.Errorf("%+v: %q", o, v)
		}
	}
	// A NaN or an Inf kept the same at each Step is no violation.
	if v := enginetest.Violations(notANumber{enginetest.NewFake()}, enginetest.Options{Kept: enginetest.FakeKept}); len(v) > 0 {
		t.Errorf("NaN and Inf: %q", v)
	}
	// A kept global left out of Options is a violation.
	if v := enginetest.Violations(enginetest.NewFake(), enginetest.Options{}); !slices.ContainsFunc(v, func(s string) bool { return strings.Contains(s, "(property 9)") }) {
		t.Errorf("no property 9 violation without Kept: %q", v)
	}
}

// Has takes the tokens by syntax only.
func TestEngineToken(t *testing.T) {
	for _, id := range []string{story.EngineStart, story.EngineGo, "\x01c0", "\x01c12", "\x01day2", "\x01day31", story.EngineChoice(7), story.EngineDay(3)} {
		if !story.EngineToken(id) {
			t.Errorf("%q is no token", id)
		}
	}
	for _, id := range []string{"", "start", story.EngineRanOut, "\x01c", "\x01c-1", "\x01c01", "\x01cx", "\x01day", "\x01day2a", "\x01c1234567890", "\x01end:00", "c0", "alpha.0.c-1"} {
		if story.EngineToken(id) {
			t.Errorf("%q is a token", id)
		}
	}
	if story.EngineChoice(4) != "\x01c4" || story.EngineDay(2) != "\x01day2" {
		t.Error("EngineChoice or EngineDay")
	}
	if !errors.Is(story.ErrChanged, story.ErrChanged) || story.ErrChanged.Kind != "story changed" || story.ErrChanged.Error() == "" {
		t.Error("ErrChanged")
	}
}

func engineStory(e story.Engine) *story.Story {
	return &story.Story{Title: "Alice", Start: story.EngineStart, Engine: e}
}

// An engine story's endings, delays, assets, checks and places are its
// Engine's.
func TestEngineStoryDispatch(t *testing.T) {
	f := enginetest.NewFake()
	s := engineStory(f)
	if got := s.Endings(); !slices.Equal(got, f.Endings()) || len(got) != 3 {
		t.Errorf("Endings %q", got)
	}
	got := s.Endings()
	got[0] = "changed"
	if f.Endings()[0] == "changed" || s.Endings()[0] == "changed" {
		t.Error("Endings is not a copy")
	}
	for _, id := range f.Endings() {
		if !s.MayEnd(id) {
			t.Errorf("MayEnd(%q)", id)
		}
	}
	for _, id := range []string{story.EngineGo, story.EngineRanOut, "stay", ""} {
		if s.MayEnd(id) {
			t.Errorf("MayEnd(%q)", id)
		}
	}
	if !s.HasPlayDelay() {
		t.Error("HasPlayDelay")
	}
	if got := s.Imgs(); !slices.Equal(got, []string{"beach", "sunset"}) {
		t.Errorf("Imgs %q", got)
	}
	if got := s.Sounds(); !slices.Equal(got, []string{"hello_1"}) {
		t.Errorf("Sounds %q", got)
	}
	// An empty name from the scan is left out, as the Twee path does.
	blank := engineStory(blankAsset{f})
	if got := blank.Imgs(); !slices.Equal(got, []string{"beach", "sunset"}) {
		t.Errorf("Imgs with a blank %q", got)
	}
	if got := blank.Sounds(); !slices.Equal(got, []string{"hello_1"}) {
		t.Errorf("Sounds with a blank %q", got)
	}
	if p := story.Check(s); len(p) != 0 {
		t.Errorf("Check %q", p)
	}
	// Check is the engine's alone: a story's Skipped and bad settings
	// are not added to it.
	s.Skipped = []string{"1 thing skipped"}
	s.BadPace = "slowly"
	f.Problems = []string{"1 part can't run", "no ending is reached"}
	if p := story.Check(s); !slices.Equal(p, f.Problems) {
		t.Errorf("Check %q", p)
	}
	if p := story.CheckEach(s); !slices.Equal(p, f.Problems) {
		t.Errorf("CheckEach %q", p)
	}
	for _, id := range append(f.Endings(), story.EngineStart, story.EngineGo, story.EngineRanOut, "\x01c3", "\x01day9") {
		if !s.Has(id) {
			t.Errorf("Has(%q)", id)
		}
	}
	for _, id := range []string{"", "start", "stay", "alpha.0.c-1", "\x01end:0000000000000000"} {
		if s.Has(id) {
			t.Errorf("Has(%q)", id)
		}
	}
}

// A story of passages has its passages, and no engine's.
func TestStoryHasPassages(t *testing.T) {
	s, err := story.Parse(strings.NewReader(":: Start\nHi Bob. [[Next]]\n\n:: Next\nBye.\n"), "test")
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]bool{"Start": true, "Next": true, "Later": false, story.EngineGo: false, story.EngineStart: false} {
		if s.Has(id) != want {
			t.Errorf("Has(%q) = %v", id, !want)
		}
	}
	if s.HasPlayDelay() {
		t.Error("HasPlayDelay")
	}
	if got := s.Playthrough(1, 5, 100); !got.Engine.IsZero() || got.Engine.Map() != nil {
		t.Errorf("a story of passages has engine counts: %+v", got)
	}
}

// handPlaythrough is what Playthrough is to make of the fake: Run after
// Run, each with its own stream, the kept globals threaded.
func handPlaythrough(e story.Engine, seed uint64, runs, limit int) (story.Counts, map[string]story.EngineCount) {
	c := story.Counts{Runs: runs, Listed: len(e.Endings())}
	reached, offered := map[string]bool{}, map[string]bool{}
	kept := story.Vars{}
	var all []map[string]int
	for i := range runs {
		r := e.Run(rand.New(rand.NewPCG(seed, uint64(i))), limit, kept)
		kept = r.Kept
		for _, o := range r.Offered {
			offered[o] = true
		}
		all = append(all, r.Counts)
		switch {
		case r.Err != nil:
			c.Errors++
		case r.Stuck:
			c.Stuck++
		default:
			reached[r.End] = true
		}
	}
	c.Reached = len(reached)
	for _, s := range e.Sites() {
		if !offered[s] {
			c.NeverOffered++
		}
	}
	counts := map[string]story.EngineCount{}
	for _, k := range []string{"marks", "choices"} {
		n := story.EngineCount{Min: 1 << 30}
		for _, m := range all {
			n.Sum += m[k]
			n.Min, n.Max = min(n.Min, m[k]), max(n.Max, m[k])
		}
		counts[k] = n
	}
	return c, counts
}

// Playthrough plays an engine story through its Run, the same each time.
func TestEnginePlaythrough(t *testing.T) {
	s := engineStory(enginetest.NewFake())
	got := s.Playthrough(1, 100, 10000)
	if again := s.Playthrough(1, 100, 10000); again != got {
		t.Errorf("not the same twice: %+v, %+v", got, again)
	}
	want, counts := handPlaythrough(s.Engine, 1, 100, 10000)
	want.Engine = story.MakeEngineCounts(counts)
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	// Every ending is reached, the one that needs a play ended before
	// too, and some runs run out.
	if got.Runs != 100 || got.Listed != 3 || got.Reached != 3 || got.NeverOffered != 0 || got.Stuck != 0 || got.Errors == 0 || got.Errors == 100 {
		t.Errorf("counts %+v", got)
	}
	m := got.Engine.Map()
	if len(m) != 2 || m["choices"].Min < 1 || m["choices"].Max > 3 || m["marks"].Min != 0 || m["marks"].Max != 2 || m["choices"].Sum < 100 {
		t.Errorf("engine counts %+v", m)
	}
	// Kept is threaded: the first run, kept nothing, can't reach the
	// ending that needs one before.
	if first := s.Playthrough(1, 1, 10000); first.Reached > 1 {
		t.Errorf("one run reached %d", first.Reached)
	}
	// With room for one Step only, every run is stuck.
	if stuck := s.Playthrough(1, 10, 1); stuck.Stuck != 10 || stuck.Reached != 0 || stuck.Errors != 0 || stuck.NeverOffered != 3 { // the start offers its choices in its one Step
		t.Errorf("one step: %+v", stuck)
	}
	// Another seed gives other runs.
	if other := s.Playthrough(2, 100, 10000); other == got {
		t.Log("seed 2 gave the same counts as seed 1")
	}
}

// Playthrough's JSON for a story of passages is as it was; an engine
// story's adds its counters, and both read back the same.
func TestPlaythroughJSON(t *testing.T) {
	twee := story.Counts{Runs: 3, Reached: 1, Listed: 2, Errors: 0, Stuck: 1, NeverOffered: 4}
	b, err := json.Marshal(twee)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"runs":3,"reached":1,"listed":2,"errors":0,"stuck":1,"never_offered":4}`; string(b) != want {
		t.Errorf("got %s, want %s", b, want)
	}
	var back story.Counts
	if err := json.Unmarshal(b, &back); err != nil || back != twee {
		t.Errorf("read back %+v, %v", back, err)
	}
	eng := engineStory(enginetest.NewFake()).Playthrough(1, 20, 10000)
	b, err = json.Marshal(eng)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	keys := slices.Sorted(maps.Keys(raw))
	if !slices.Equal(keys, []string{"engine", "errors", "listed", "never_offered", "reached", "runs", "stuck"}) {
		t.Errorf("keys %q", keys)
	}
	var counters map[string]story.EngineCount
	if err := json.Unmarshal(raw["engine"], &counters); err != nil || len(counters) != 2 {
		t.Errorf("engine %s: %v", raw["engine"], err)
	}
	back = story.Counts{}
	if err := json.Unmarshal(b, &back); err != nil || back != eng {
		t.Errorf("read back %+v, %v; want %+v", back, err, eng)
	}
	// Counters are kept in order, so equal maps make equal counts.
	a := story.MakeEngineCounts(map[string]story.EngineCount{"x": {Sum: 1}, "a": {Sum: 2, Max: 2}})
	z := story.MakeEngineCounts(map[string]story.EngineCount{"a": {Sum: 2, Max: 2}, "x": {Sum: 1}})
	if a != z || a.IsZero() || !story.MakeEngineCounts(nil).IsZero() || !story.MakeEngineCounts(map[string]story.EngineCount{}).IsZero() {
		t.Error("MakeEngineCounts")
	}
}

// A snapshot keeps the engine's conf blob, and not the engine.
func TestSnapshotKeepsEngineConf(t *testing.T) {
	conf := []byte{0, 1, 2, 0xff, 'A', 'l', 'i', 'c', 'e'}
	s := engineStory(enginetest.NewFake())
	s.EngineConf = conf
	b, err := json.Marshal(s.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	var x story.Snapshot
	if err := json.Unmarshal(b, &x); err != nil {
		t.Fatal(err)
	}
	got := x.Restore()
	if !bytes.Equal(got.EngineConf, conf) {
		t.Errorf("conf %v", got.EngineConf)
	}
	if got.Engine != nil {
		t.Error("the engine was kept")
	}
	if got.Start != story.EngineStart || got.Title != "Alice" {
		t.Errorf("story %q %q", got.Start, got.Title)
	}
	// A story of passages has none.
	plain := &story.Story{Title: "Bob", Start: "Start"}
	b, err = json.Marshal(plain.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(b, []byte(`"Engine"`)) || bytes.Contains(b, []byte(`"EngineConf"`)) {
		t.Errorf("a story of passages saves an engine: %s", b)
	}
	x = story.Snapshot{}
	if err := json.Unmarshal(b, &x); err != nil || x.Restore().EngineConf != nil {
		t.Errorf("conf %v, %v", x.Restore().EngineConf, err)
	}
}

// walkTo plays the fake from the start along targets.
func walkTo(t *testing.T, e story.Engine, targets ...string) story.Turn {
	t.Helper()
	turn, err := e.Step(nil, story.EngineStart, story.Vars{})
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range targets {
		if turn, err = e.Step(turn.State, target, turn.Vars); err != nil {
			t.Fatalf("%q: %v", target, err)
		}
	}
	return turn
}

// The fake's states carry to its next script version exactly unless a
// reworded choice was taken: then to the last mark before it, or the
// start.
func TestFakeCarry(t *testing.T) {
	v1, v2 := &enginetest.Fake{Version: 1}, &enginetest.Fake{Version: 2}
	// Coffee, the wait, the cut, Stay: no reworded choice.
	cafe := walkTo(t, v1, "\x01c0", story.EngineGo, story.EngineGo, "\x01c0")
	if !cafe.End || cafe.Place != enginetest.FakeEnding("stay") {
		t.Fatalf("cafe %+v", cafe)
	}
	now, exact, at, err := v2.Carry(cafe.State)
	if err != nil || !exact || at != nil || bytes.Equal(now, cafe.State) {
		t.Errorf("cafe: %v %v %v %v", now, exact, at, err)
	}
	if again, _, _, _ := v2.Carry(now); !bytes.Equal(again, now) {
		t.Error("carried twice")
	}
	// A state from another version still steps, onto this one's.
	mid := walkTo(t, v1, "\x01c0")
	if got, err := v2.Step(mid.State, story.EngineGo, mid.Vars); err != nil || got.Mark == nil || got.Mark.ID != "\x01day2" {
		t.Errorf("v1 state on v2: %+v, %v", got, err)
	}
	// The walk, the reworded right turn: back to the start.
	lost := walkTo(t, v1, "\x01c1", "\x01c1")
	if !lost.End || lost.Place != story.EngineRanOut {
		t.Fatalf("lost %+v", lost)
	}
	now, exact, at, err = v2.Carry(lost.State)
	if err != nil || exact || at != nil || now != nil {
		t.Errorf("lost: %v %v %v %v", now, exact, at, err)
	}
	if _, err := v2.Step(lost.State, story.EngineGo, lost.Vars); !errors.Is(err, story.ErrChanged) {
		t.Errorf("stepping a state that doesn't fit: %v", err)
	}
	// The walk, left, the reworded no: back to day 2.
	no := walkTo(t, v1, "\x01c1", "\x01c0", "\x01c1")
	now, exact, at, err = v2.Carry(no.State)
	if err != nil || exact || at == nil || at.ID != "\x01day2" || at.Label != "Day 2" || !bytes.Equal(now, at.State) {
		t.Fatalf("no: %v %v %+v %v", now, exact, at, err)
	}
	day2, err := v2.Step(at.State, at.ID, at.Vars)
	if err != nil || day2.Mark == nil || day2.Mark.ID != at.ID || len(day2.Choices) != 2 || day2.Choices[1].Text != "Not today." {
		t.Errorf("day 2 on v2: %+v, %v", day2, err)
	}
	// Junk is no state.
	if _, _, _, err := v2.Carry([]byte("Bob")); err == nil {
		t.Error("carried junk")
	}
}

// The fake offers its last choice only once a play ended before, by its
// kept global.
func TestFakeKept(t *testing.T) {
	f := enginetest.NewFake()
	first := walkTo(t, f)
	if len(first.Choices) != 2 || first.Vars["rounds"] != 0 {
		t.Fatalf("first %+v", first)
	}
	end := walkTo(t, f, "\x01c0", story.EngineGo, story.EngineGo, "\x01c1")
	if !end.End || end.Vars["rounds"] != 1 || end.Vars["\x01ended"] != true {
		t.Fatalf("end %+v", end)
	}
	// After JSON, as a chat saves it, the kept number is a float.
	var vars story.Vars
	b, _ := json.Marshal(end.Vars)
	_ = json.Unmarshal(b, &vars)
	second, err := f.Step(nil, story.EngineStart, vars)
	if err != nil || len(second.Choices) != 3 {
		t.Fatalf("second %+v, %v", second, err)
	}
	again, err := f.Step(second.State, "\x01c2", second.Vars)
	if err != nil || !again.End || again.Place != enginetest.FakeEnding("again") {
		t.Errorf("again %+v, %v", again, err)
	}
	// A wait posts its busy line and goes on.
	wait := walkTo(t, f, "\x01c0")
	if wait.Delay == 0 || wait.Next != story.EngineGo || !wait.OwnBusy || !strings.HasPrefix(wait.Lines[len(wait.Lines)-1], "[") || len(wait.Beats) != len(wait.Lines) {
		t.Errorf("wait %+v", wait)
	}
}

func TestFirstName(t *testing.T) {
	for in, want := range map[string]string{"Alice Liddell": "Alice", "  Bob ": "Bob", "": "", "   ": ""} {
		if got := story.FirstName(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}
