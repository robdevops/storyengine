package inkchat

import (
	"bytes"
	"math/rand/v2"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/storyengine/internal/ink"
	"github.com/robdevops/storyengine/story"
	"github.com/robdevops/storyengine/story/enginetest"
)

var mainOpts = Options{Track: "spot", Kept: []string{"coins"}}

// walk plays e from the start with seed's random choices, as Run does,
// and returns its Turns.
func walk(t *testing.T, e *Engine, seed uint64) []story.Turn {
	t.Helper()
	rng := rand.New(rand.NewPCG(seed, 0))
	var out []story.Turn
	var state []byte
	target := story.EngineStart
	for range 200 {
		tu, err := e.Step(state, target, nil)
		if err != nil {
			t.Fatalf("seed %d, step %d: %v", seed, len(out), err)
		}
		out = append(out, tu)
		switch {
		case tu.End:
			return out
		case len(tu.Choices) > 0:
			target = tu.Choices[rng.IntN(len(tu.Choices))].Target
		default:
			target = story.EngineGo
		}
		state = tu.State
	}
	t.Fatalf("seed %d: no end in 200 steps", seed)
	return nil
}

// script plays e choosing the choices given, in order, and returns its
// Turns.
func script(t *testing.T, e *Engine, picks ...int) []story.Turn {
	t.Helper()
	var out []story.Turn
	var state []byte
	target := story.EngineStart
	for range 200 {
		tu, err := e.Step(state, target, nil)
		if err != nil {
			t.Fatalf("step %d: %v", len(out), err)
		}
		out = append(out, tu)
		switch {
		case tu.End:
			return out
		case len(tu.Choices) > 0:
			if len(picks) == 0 {
				return out
			}
			target, picks = story.EngineChoice(picks[0]), picks[1:]
		default:
			target = story.EngineGo
		}
		state = tu.State
	}
	t.Fatal("no end in 200 steps")
	return nil
}

// bare is a Turn with its states taken off, to compare plays of two
// builds.
func bare(tu story.Turn) story.Turn {
	tu.State = nil
	if tu.Mark != nil {
		m := *tu.Mark
		m.State = nil
		tu.Mark = &m
	}
	return tu
}

func lines(ts []story.Turn) []string {
	var out []string
	for _, tu := range ts {
		out = append(out, tu.Lines...)
	}
	return out
}

func TestConformance(t *testing.T) {
	for _, s := range []set{setA, setB} {
		e := withK(engine(t, mainOpts, mainTale(s)), 3)
		enginetest.Conformance(t, e, enginetest.Options{Kept: mainOpts.Kept, Reset: func() { e.SetCache(cacheSize) }})
		off := withK(engine(t, mainOpts, mainTale(s)), 3)
		off.SetCache(0)
		enginetest.Conformance(t, off, enginetest.Options{Kept: mainOpts.Kept})
		for seed := uint64(1); seed <= 20; seed++ {
			a, b := walk(t, e, seed), walk(t, off, seed)
			if !reflect.DeepEqual(a, b) {
				t.Fatalf("seed %d: the LRU changes the play", seed)
			}
			ra := e.Run(rand.New(rand.NewPCG(seed, 0)), 200, nil)
			rb := off.Run(rand.New(rand.NewPCG(seed, 0)), 200, nil)
			if !reflect.DeepEqual(ra, rb) {
				t.Fatalf("seed %d: the LRU changes Run: %+v %+v", seed, ra, rb)
			}
		}
		if off.cache.len() != 0 {
			t.Errorf("SetCache(0) kept %d states", off.cache.len())
		}
		if e.cache.len() == 0 {
			t.Error("the LRU kept nothing")
		}
	}
	// The other fixtures conform too.
	for name, e := range map[string]*Engine{
		"prologue": withK(engine(t, mainOpts, prologue(setA, "Alice = Once"), prologue(setA, "Bob = Upon"), mainTale(setA)), 3),
		"stable":   withK(engine(t, Options{}, replyDay(setA, false)), 3),
		"unstable": withK(engine(t, Options{}, replyDay(setA, true)), 3),
		"status":   engine(t, Options{}, statusTale(setA)),
	} {
		for _, v := range enginetest.Violations(e, enginetest.Options{Kept: mainOpts.Kept, Reset: func() { e.SetCache(cacheSize) }}) {
			t.Errorf("%s: %s", name, v)
		}
	}
}

func TestEngineSetsAgree(t *testing.T) {
	a := withK(engine(t, mainOpts, mainTale(setA)), 3)
	b := withK(engine(t, mainOpts, mainTale(setB)), 3)
	for seed := uint64(1); seed <= 20; seed++ {
		wa, wb := walk(t, a, seed), walk(t, b, seed)
		if len(wa) != len(wb) {
			t.Fatalf("seed %d: %d turns and %d", seed, len(wa), len(wb))
		}
		for i := range wa {
			if !reflect.DeepEqual(bare(wa[i]), bare(wb[i])) {
				t.Fatalf("seed %d, turn %d: the sets differ:\n%+v\n%+v", seed, i, wa[i], wb[i])
			}
		}
	}
	if !reflect.DeepEqual(a.Endings(), b.Endings()) {
		t.Error("the sets give other ending ids")
	}
}

// statusTale has two waits of one status word, then one of the other,
// then a line of Alice's and the other again.
func statusTale(s set) tale {
	return tale{s: s, root: []any{
		"Alice = Hi",
		"{W} 10m {S1}",
		"{W} 5m {S1}",
		"{W} 5m {S2}",
		"Alice = Back",
		"{W} 5m {S2}",
		"Alice = Done",
		finish(),
	}}
}

func TestStatusWords(t *testing.T) {
	for _, s := range []set{setA, setB} {
		ts := script(t, engine(t, Options{}, statusTale(s)))
		want := []struct {
			lines []string
			delay time.Duration
		}{
			{[]string{"Hi", "[Alice is dozing]"}, 10 * time.Minute},
			{nil, 5 * time.Minute},
			{[]string{"[Alice is on an errand]"}, 5 * time.Minute},
			{[]string{"Back", "[Alice is on an errand]"}, 5 * time.Minute},
		}
		if len(ts) != len(want)+1 {
			t.Fatalf("%d turns: %+v", len(ts), ts)
		}
		for i, w := range want {
			tu := ts[i]
			if !slices.Equal(tu.Lines, w.lines) || tu.Delay != w.delay || !tu.OwnBusy || tu.Next != story.EngineGo {
				t.Errorf("turn %d: %q delay %v own %v next %q", i, tu.Lines, tu.Delay, tu.OwnBusy, tu.Next)
			}
		}
		if end := ts[len(ts)-1]; !end.End || !slices.Equal(end.Lines, []string{"Done"}) {
			t.Errorf("end: %+v", end)
		}
	}
}

func TestBeatsAndDelays(t *testing.T) {
	e := engine(t, Options{}, tale{s: setA, root: []any{
		"Alice = One",
		"{W} 20s",
		"Alice = Two",
		"{W} 2h",
		menu{{"Fine", []any{"Bob = Fine", finish()}}},
	}})
	ts := script(t, e, 0)
	first := ts[0]
	if !slices.Equal(first.Lines, []string{"One", "Two"}) || !slices.Equal(first.Beats, []time.Duration{0, 20 * time.Second}) {
		t.Errorf("beats: %q %v", first.Lines, first.Beats)
	}
	if first.Delay != 2*time.Hour || first.OwnBusy || first.Next != story.EngineGo || len(first.Choices) > 0 {
		t.Errorf("the long wait: delay %v own %v next %q", first.Delay, first.OwnBusy, first.Next)
	}
	if menu := ts[1]; len(menu.Lines) != 0 || len(menu.Choices) != 1 || menu.Delay != 0 {
		t.Errorf("the menu: %+v", menu)
	}
}

// dayModel is the day rule written plainly, for the test: the value a
// line printing the day counter shows at each posting line. A posting
// line's text is text and the value it shows, read for a minute every
// 500 characters over.
type dayEvent struct {
	wait  time.Duration
	clock int // minutes after midnight, -1 for none
	post  bool
	text  string
}

func dayModel(evs []dayEvent, k float64, read bool) []int {
	var t time.Duration
	last, days, chars := -1, 0, 0
	var out []int
	for _, ev := range evs {
		switch {
		case ev.wait > 0:
			d := ev.wait
			if d > 5*time.Minute {
				d = time.Duration(float64(d) * k)
			}
			t += d
		case ev.clock >= 0 && !ev.post:
			day := t / (24 * time.Hour)
			at := day*24*time.Hour + time.Duration(ev.clock)*time.Minute
			if at < t {
				at += 24 * time.Hour
			}
			t = at
		case ev.post:
			out = append(out, days)
			shown := ev.text + strconv.Itoa(days)
			if d := int(t / (24 * time.Hour)); d > last {
				last = d
				days++
			}
			if !read {
				continue
			}
			for chars += len(shown); chars > 500; chars -= 500 {
				t += time.Minute
			}
		}
	}
	return out
}

func TestDays(t *testing.T) {
	// The model and the engine agree on a run of waits and clock lines.
	rng := rand.New(rand.NewPCG(7, 0))
	var root []any
	var evs []dayEvent
	for i := range 60 {
		switch rng.IntN(4) {
		case 0:
			m := []int{1, 4, 10, 45, 90}[rng.IntN(5)]
			root = append(root, "{W} "+strconv.Itoa(m)+"m")
			evs = append(evs, dayEvent{wait: time.Duration(m) * time.Minute, clock: -1})
		case 1:
			// Late evenings often, so that reading can reach midnight.
			h, m := rng.IntN(24), rng.IntN(60)
			if rng.IntN(2) == 0 {
				h = 23
			}
			root = append(root, "{C} "+strconv.Itoa(h)+":"+strconv.Itoa(m))
			evs = append(evs, dayEvent{clock: h*60 + m})
		default:
			// Long lines, so that reading moves the clock too.
			text := "Line " + strconv.Itoa(i) + strings.Repeat(" and on", rng.IntN(400)) + " day "
			root = append(root, show("Alice = "+text, "today"))
			evs = append(evs, dayEvent{post: true, clock: -1, text: text})
		}
	}
	root = append(root, finish())
	e := withK(engine(t, Options{}, tale{s: setA, globals: [][2]any{{"today", 0}}, root: append(root, branch("today", ">", 1, "x"))}), 3)
	want := dayModel(evs, 3, true)
	if slices.Equal(want, dayModel(evs, 3, false)) {
		t.Fatal("reading moves no day in the model run")
	}
	var got []int
	for _, l := range lines(script(t, e)) {
		if i := strings.LastIndex(l, " day "); i >= 0 {
			n, err := strconv.Atoi(l[i+5:])
			if err != nil {
				t.Fatal(err)
			}
			got = append(got, n)
		}
	}
	if len(want) < 20 || want[len(want)-1] < 3 {
		t.Fatalf("the model run is too short: %v", want)
	}
	if !slices.Equal(got, want) {
		t.Errorf("the day counter: got %v, the model %v", got, want)
	}

	// CLOCK 23:50, then a status wait of 10 m (×3): a new date.
	m := withK(engine(t, mainOpts, mainTale(setA)), 3)
	ts := script(t, m)
	day := ts[1]
	if day.Mark == nil || day.Mark.ID != story.EngineDay(2) || day.Mark.Label != "Day 2" {
		t.Fatalf("day 2 has no mark: %+v", day)
	}
	if !slices.Equal(day.Lines[:3], []string{"[Day 2, 00:20]", "Day 1", "Now 2"}) || !day.System[0] || day.Beats[0] != cardBeat {
		t.Errorf("the counter's line shows the old value, the next the new: %q", day.Lines)
	}
	if ts[0].Mark != nil {
		t.Error("day one has a mark")
	}
	again, err := m.Step(day.Mark.State, day.Mark.ID, day.Mark.Vars)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(again, day) {
		t.Errorf("entering the mark gives another turn:\n%+v\n%+v", again, day)
	}
	// At k = 1 the wait reaches midnight only: 23:50 and 10 minutes is
	// the next date too, but 23:45 is not.
	early := mainTale(setA)
	early.root[1] = "{C} 23:45"
	if ts := script(t, withK(engine(t, mainOpts, early), 1)); ts[1].Mark != nil {
		t.Error("a wait at face value started a day")
	}

	// A new date in mid-turn: the turn is cut before that line.
	mid := withK(engine(t, Options{}, tale{s: setA, globals: [][2]any{{"today", 0}}, root: []any{
		"Alice = Hi",
		"{C} 23:59",
		"{W} 2m",
		"Alice = Past midnight",
		show("Alice = Day ", "today"),
		branch("today", ">", 5, "x"),
		finish(),
	}, knots: map[string][]any{"x": {"Alice = X", finish()}}}), 3)
	ts = script(t, mid)
	if len(ts) != 2 || !slices.Equal(ts[0].Lines, []string{"Hi"}) || ts[0].Delay != 0 || ts[0].Next != story.EngineGo {
		t.Fatalf("no cut before day 2: %+v", ts)
	}
	if mk := ts[1].Mark; mk == nil || mk.ID != story.EngineDay(2) || !bytes.Equal(mk.State, ts[0].State) {
		t.Fatalf("day 2's mark: %+v", ts[1].Mark)
	}
	if !slices.Equal(ts[1].Lines, []string{"[Day 2, 00:01]", "Past midnight", "Day 2"}) || !slices.Equal(ts[1].Beats, []time.Duration{2 * time.Minute, 0, 0}) {
		t.Errorf("day 2: %q %v", ts[1].Lines, ts[1].Beats)
	}
	again, err = mid.Step(ts[1].Mark.State, ts[1].Mark.ID, ts[1].Mark.Vars)
	if err != nil || !reflect.DeepEqual(again, ts[1]) {
		t.Errorf("re-entering day 2: %v %+v", err, again)
	}
	if _, err := mid.Step(ts[0].State, story.EngineDay(3), nil); err == nil {
		t.Error("a mark the play is not at was taken")
	}
}

// replyDay is a day that starts on a choice's reply: the clock passes
// midnight in a bare wait before the menu. With unstable, the other
// choice waits on a status before its reply.
func replyDay(s set, unstable bool) tale {
	other := []any{"Bob = Tea", finish()}
	if unstable {
		other = []any{"{W} 10m {S1}", "Bob = Tea", finish()}
	}
	return tale{s: s, globals: [][2]any{{"today", 0}}, root: []any{
		"Alice = Hi",
		"{C} 23:50",
		"Alice = Late",
		"{W} 15m",
		menu{
			{"Coffee", []any{"Bob = Coffee", show("Alice = Day ", "today"), branch("today", ">", 5, "x"), finish()}},
			{"Tea", other},
		},
	}, knots: map[string][]any{"x": {"Alice = X", finish()}}}
}

func TestMarkAtMenu(t *testing.T) {
	e := withK(engine(t, Options{}, replyDay(setA, false)), 3)
	ts := script(t, e, 0)
	if len(ts) != 3 || ts[0].Delay != 15*time.Minute || ts[0].OwnBusy {
		t.Fatalf("turns: %+v", ts)
	}
	at := ts[1]
	if at.Mark == nil || at.Mark.ID != story.EngineDay(2) || !bytes.Equal(at.Mark.State, at.State) || len(at.Choices) != 2 || !slices.Equal(at.Lines, []string{"[Day 2, 00:35]"}) || !at.System[0] {
		t.Fatalf("the menu's mark: %+v", at)
	}
	if ts[2].Mark != nil || !slices.Equal(ts[2].Lines, []string{"Day 2"}) {
		t.Errorf("after the choice: %+v", ts[2])
	}

	u := withK(engine(t, Options{}, replyDay(setA, true)), 3)
	ts = script(t, u, 0)
	if ts[1].Mark != nil || len(ts[1].Choices) != 2 {
		t.Fatalf("an unstable menu has a mark: %+v", ts[1])
	}
	after := ts[2]
	if after.Mark == nil || after.Mark.ID != story.EngineDay(2) || bytes.Equal(after.Mark.State, ts[1].State) {
		t.Fatalf("the mark after the choice: %+v", after.Mark)
	}
	again, err := u.Step(after.Mark.State, after.Mark.ID, after.Mark.Vars)
	if err != nil || !reflect.DeepEqual(again, after) {
		t.Errorf("re-entering it: %v\n%+v\n%+v", err, again, after)
	}
}

// clockTale has clock lines that agree with waits at k = 3.
func clockTale(s set) tale {
	root := []any{"Alice = Start", "{C} 0:00"}
	for _, h := range []int{1, 7, 13} {
		root = append(root, "{C} "+strconv.Itoa(h)+":00", "Alice = Waiting", "{W} 2h", "{C} "+strconv.Itoa(h+6)+":00", "Alice = There")
	}
	return tale{s: s, root: append(root, finish())}
}

func TestEngineLongWaitFactor(t *testing.T) {
	e := engine(t, Options{}, clockTale(setA))
	if k := e.K(); k != longWaitFactor {
		t.Errorf("k %v", k)
	}
	// From a snapshot: the same findings.
	again, err := New(e.parts, nil, Options{Conf: e.Conf()})
	if err != nil {
		t.Fatal(err)
	}
	if k := again.K(); k != longWaitFactor || !bytes.Equal(again.Conf(), e.Conf()) {
		t.Errorf("from the snapshot: k %v", k)
	}
	if _, err := New([]*ink.Program{mainTale(setA).load(t)}, nil, Options{Conf: e.Conf()}); err == nil {
		t.Error("a snapshot of other parts was taken")
	}
	// A story with waits but no clock lines keeps waits at face value:
	// its host learned with the lexicon, which has clock lines, its
	// parts without it.
	h := engine(t, Options{}, statusTale(setA)).host
	bare := statusTale(setA)
	bare.bare = true
	face, err := New([]*ink.Program{bare.load(t)}, h, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if k := face.K(); k != 1 {
		t.Errorf("no clock lines: k %v", k)
	}
	if !slices.Contains(face.Notes(), "long-wait factor k = 1.0 (no clock lines, waits at face value)") {
		t.Errorf("no clock lines: notes %q", face.Notes())
	}
}

func TestFloor(t *testing.T) {
	e := withK(engine(t, mainOpts, mainTale(setA)), 3)
	coffee := lines(script(t, e, 0, 0))
	if !slices.Contains(coffee, "Coins 0") {
		t.Errorf("coins under 0 not floored: %q", coffee)
	}
	if slices.Contains(coffee, "Rich") {
		t.Errorf("the floor changed a branch: %q", coffee)
	}
	tea := lines(script(t, e, 1, 0))
	if !slices.Contains(tea, "Mood -3") || !slices.Contains(tea, "Gloomy") {
		t.Errorf("mood was floored: %q", tea)
	}
	if !slices.Equal(e.floors, []string{"coins"}) {
		t.Errorf("floor set %q", e.floors)
	}
	floored := 0
	for seed := uint64(1); seed <= 10; seed++ {
		r := e.Run(rand.New(rand.NewPCG(seed, 0)), 200, nil)
		if hit := slices.Contains(lines(walk(t, e, seed)), "Coins 0"); hit != (r.Counts["floors"] > 0) {
			t.Errorf("seed %d: floored %v, counted %v", seed, hit, r.Counts)
		} else if hit {
			floored++
		}
	}
	if floored == 0 {
		t.Error("no run met the floor")
	}
}

func TestJourney(t *testing.T) {
	e := withK(engine(t, mainOpts, mainTale(setA)), 3)
	ts := script(t, e, 0, 0)
	end := ts[len(ts)-1]
	if j := end.Vars[journeyKey]; j != "4,7,4" {
		t.Errorf("journey %q", j)
	}
	if end.Vars[endedKey] != float64(1) {
		t.Errorf("ended %v", end.Vars[endedKey])
	}
	for _, tu := range ts[:len(ts)-1] {
		if _, ok := tu.Vars[endedKey]; ok {
			t.Error("ended before the end")
		}
	}
	// The stored pairs: the first move has no origin, a repeat is kept
	// once, a move to the origin is no move.
	m := &machine{}
	for _, d := range []int{4, 7, 7, 4, 7} {
		m.move(d)
	}
	if want := []leg{{none: true, to: 4}, {from: 4, to: 7}, {from: 7, to: 4}}; !reflect.DeepEqual(m.journey, want) {
		t.Errorf("legs %+v", m.journey)
	}
	if v := engine(t, Options{}, mainTale(setA)); v.track != "" {
		t.Error("a place global followed with no Track")
	} else if tu := script(t, v)[0]; tu.Vars[journeyKey] != nil {
		t.Error("a journey with no Track")
	}
}

// A picture choice whose picture the story then writes as the player's
// next line is posted once; the same picture later, or the other
// speaker's, is posted again.
func TestPictureChoiceEcho(t *testing.T) {
	for _, c := range []struct {
		name  string
		after []any
		want  int
	}{
		{"echo", []any{"{P} beach", "Alice = Nice beach", finish()}, 1},
		{"no echo", []any{"Alice = Nice beach", finish()}, 1},
		{"echo, then again", []any{"{P} beach", "{P} beach", "Alice = Nice beach", finish()}, 2},
		{"later", []any{"Alice = Nice beach", "Bob = {P} beach", finish()}, 2},
		{"the other's", []any{"Alice = {P} beach", finish()}, 2},
	} {
		e := engine(t, Options{}, tale{s: setA, root: []any{"Alice = Where?", menu{{"{P} beach", c.after}, {"Nowhere", []any{"Bob = Nowhere", finish()}}}}})
		e = withK(e, 3)
		n := 0
		for _, tu := range script(t, e, 0)[1:] {
			n += len(tu.Pictures)
		}
		if n != c.want {
			t.Errorf("%s: %d pictures, want %d", c.name, n, c.want)
		}
	}
}

func TestPictureChoice(t *testing.T) {
	e := withK(engine(t, mainOpts, mainTale(setA)), 3)
	ts := script(t, e, 2)
	at := ts[1]
	pic := at.Choices[2]
	if pic.Text != "📷" || pic.Reply != "" {
		t.Errorf("the picture choice: %+v", pic)
	}
	if at.Choices[0].Reply != "Coffee, please" {
		t.Errorf("the reply preview: %+v", at.Choices[0])
	}
	after := ts[2]
	asset := e.host.Classify(setA.sub("{P} beach"), InChoice, false).Asset
	if asset == "" || len(after.Lines) < 2 || after.Lines[0] != "" || after.Pictures[0] != asset || !after.Player[0] || after.Lines[1] != "Nice beach" {
		t.Errorf("after the picture choice: %+v", after)
	}
	pics, sounds := e.Assets()
	if !slices.Contains(pics, asset) || len(sounds) != 1 {
		t.Errorf("assets %q %q", pics, sounds)
	}
	// Several picture choices are numbered.
	two := withK(engine(t, Options{}, tale{s: setA, root: []any{"Alice = Pick", menu{
		{"{P} beach", []any{"Alice = A", finish()}},
		{"{P} beach", []any{"Alice = B", finish()}},
		{"Neither", []any{"Bob = Neither", finish()}},
	}}}), 3)
	ch := script(t, two)[0].Choices
	if ch[0].Text != "📷 1" || ch[1].Text != "📷 2" || ch[2].Text != "Neither" || ch[2].Reply != "Neither" {
		t.Errorf("choices %+v", ch)
	}
}

func prologue(s set, line string) tale {
	return tale{s: s, bare: true, root: []any{line}}
}

func TestPrologue(t *testing.T) {
	e := withK(engine(t, mainOpts, prologue(setA, "Alice = Once"), prologue(setA, "Bob = Upon"), mainTale(setA)), 3)
	ts := script(t, e, 0, 0)
	first := ts[0]
	if !slices.Equal(first.Lines, []string{"Once", "Upon", "Morning Bob", "Late here", "[Alice is dozing]"}) || first.Beats != nil {
		t.Errorf("the prologues: %q %v", first.Lines, first.Beats)
	}
	if ts[1].Mark == nil || ts[1].Mark.ID != story.EngineDay(2) {
		t.Errorf("the first line before a clock line is not day one: %+v", ts[1].Mark)
	}
	if e.clocked[0] || e.clocked[1] || !e.clocked[2] {
		t.Errorf("clocked %v", e.clocked)
	}
	r := e.Run(rand.New(rand.NewPCG(3, 0)), 200, nil)
	if r.Err != nil || r.Counts["days"] != 2 {
		t.Errorf("run: %+v", r)
	}
}

// states are every state and mark state of a scripted play.
func states(ts []story.Turn) [][]byte {
	var out [][]byte
	for _, tu := range ts {
		out = append(out, tu.State)
		if tu.Mark != nil {
			out = append(out, tu.Mark.State)
		}
	}
	return out
}

func TestCarry(t *testing.T) {
	old := withK(engine(t, mainOpts, mainTale(setA)), 3)
	played := script(t, old, 0, 0)

	// Appending a line keeps every state exact.
	appended := mainTale(setA)
	appended.knots["happy"] = []any{"Alice = {V} hello_1", "Alice = See you", "Alice = Later", finish()}
	e := withK(engine(t, mainOpts, appended), 3)
	for i, st := range states(played) {
		if now, exact, _, err := e.Carry(st); err != nil || !exact || now == nil {
			t.Errorf("appended, state %d: exact %v err %v", i, exact, err)
		}
	}

	// A day mark of the old build, entered on the appended build, plays
	// the same lines.
	marks := 0
	for i, tu := range played {
		if tu.Mark == nil {
			continue
		}
		marks++
		a, err := old.Step(tu.Mark.State, tu.Mark.ID, tu.Mark.Vars)
		if err != nil {
			t.Fatalf("old build, mark %d: %v", i, err)
		}
		b, err := e.Step(tu.Mark.State, tu.Mark.ID, tu.Mark.Vars)
		if err != nil || !reflect.DeepEqual(a.Lines, b.Lines) {
			t.Errorf("appended, mark %d: %v %q %q", i, err, a.Lines, b.Lines)
		}
	}
	if marks == 0 {
		t.Fatal("the played turns pass no day mark")
	}

	// Reordering two choices keeps them, by hash.
	swapped := mainTale(setA)
	mn := swapped.root[len(swapped.root)-1].(menu)
	swapped.root[len(swapped.root)-1] = menu{mn[1], mn[0], mn[2]}
	e = withK(engine(t, mainOpts, swapped), 3)
	for i, tu := range played[2:] {
		now, exact, _, err := e.Carry(tu.State)
		if err != nil || !exact {
			t.Fatalf("swapped, state %d: exact %v err %v", i, exact, err)
		}
		if tu.End {
			continue
		}
		a, _ := old.Step(tu.State, story.EngineGo, nil)
		b, err := e.Step(now, story.EngineGo, nil)
		if err != nil || !reflect.DeepEqual(a.Lines, b.Lines) {
			t.Errorf("swapped, state %d goes on otherwise: %q %q", i, a.Lines, b.Lines)
		}
	}
	// Step carries a state of another build itself.
	if _, err := e.Step(played[2].State, story.EngineGo, nil); err != nil {
		t.Errorf("Step on a carried state: %v", err)
	}

	// Deleting the chosen choice: not exact, back to the last day mark
	// before it.
	cut := mainTale(setA)
	cut.root[len(cut.root)-1] = menu{mn[1], mn[2]}
	e = withK(engine(t, mainOpts, cut), 3)
	now, exact, at, err := e.Carry(played[2].State)
	if err != nil || exact || now != nil || at == nil || at.ID != story.EngineDay(2) {
		t.Fatalf("deleted: exact %v at %+v err %v", exact, at, err)
	}
	tu, err := e.Step(at.State, at.ID, at.Vars)
	if err != nil || tu.Mark == nil || !reflect.DeepEqual(*tu.Mark, *at) {
		t.Errorf("entering the carried mark: %v %+v", err, tu.Mark)
	}
	if _, err := e.Step(played[2].State, story.EngineGo, nil); err != story.ErrChanged {
		t.Errorf("Step on a state that no longer fits: %v", err)
	}
	// Old marks on the deleted build: those before the cut play as before.
	kept := 0
	for i, tu := range played {
		if tu.Mark == nil {
			continue
		}
		a, _ := old.Step(tu.Mark.State, tu.Mark.ID, tu.Mark.Vars)
		b, err := e.Step(tu.Mark.State, tu.Mark.ID, tu.Mark.Vars)
		switch {
		case err == story.ErrChanged:
		case err == nil && reflect.DeepEqual(a.Lines, b.Lines):
			kept++
		default:
			t.Errorf("deleted, mark %d: %v %q %q", i, err, a.Lines, b.Lines)
		}
	}
	if kept == 0 {
		t.Error("deleted: no old mark plays as before")
	}

	// A day mark past the deleted choice no longer fits: ErrChanged.
	late := mainTale(setA)
	lm := late.root[len(late.root)-1].(menu)
	lm[0].body = append([]any{"{C} 23:58", "{W} 10m {S1}", show("Alice = Day ", "today")}, lm[0].body...)
	oldLate := withK(engine(t, mainOpts, late), 3)
	var past *story.Mark
	for _, tu := range script(t, oldLate, 0, 0) {
		if tu.Mark != nil {
			past = tu.Mark
		}
	}
	if past == nil || past.ID != story.EngineDay(3) {
		t.Fatalf("no day 3 mark past the choice: %+v", past)
	}
	late.root[len(late.root)-1] = menu{lm[1], lm[2]}
	if _, err := withK(engine(t, mainOpts, late), 3).Step(past.State, past.ID, past.Vars); err != story.ErrChanged {
		t.Errorf("a mark past the deleted choice: %v", err)
	}
	// A state before the first day mark goes back to the start.
	if _, exact, at, _ := e.Carry(played[0].State); !exact || at != nil {
		t.Errorf("the first state: exact %v at %v", exact, at)
	}
	if _, _, _, err := e.Carry([]byte{1, 2, 3}); err == nil {
		t.Error("Carry took junk")
	}
}

func TestIdsStable(t *testing.T) {
	old := withK(engine(t, mainOpts, mainTale(setA)), 3)
	grown := mainTale(setA)
	grown.root = slices.Insert(slices.Clone(grown.root), len(grown.root)-2, any("Alice = Something new"))
	grown.knots["happy"] = append([]any{"Alice = Before the end"}, grown.knots["happy"]...)
	grown.knots["sad"] = append([]any{"Alice = Before the end"}, grown.knots["sad"]...)
	e := withK(engine(t, mainOpts, grown), 3)
	if !reflect.DeepEqual(old.Endings(), e.Endings()) {
		t.Fatalf("ending ids changed: %q %q", old.Endings(), e.Endings())
	}
	idRe := regexp.MustCompile("^\x01end:[0-9a-f]{16}$")
	for _, id := range e.Endings() {
		if !idRe.MatchString(id) || !e.Has(id) {
			t.Errorf("ending id %q", id)
		}
	}
	for seed := uint64(1); seed <= 10; seed++ {
		a := old.Run(rand.New(rand.NewPCG(seed, 0)), 200, nil)
		b := e.Run(rand.New(rand.NewPCG(seed, 0)), 200, nil)
		if a.End == "" || a.End != b.End {
			t.Errorf("seed %d: ends %q and %q", seed, a.End, b.End)
		}
	}
	// States at a menu or the end stay where they are.
	for _, picks := range [][]int{{0, 0}, {1, 1}, {2, 0}} {
		for i, tu := range script(t, old, picks...) {
			now, exact, _, err := e.Carry(tu.State)
			if err != nil || !exact {
				t.Fatalf("%v, state %d: exact %v err %v", picks, i, exact, err)
			}
			if len(tu.Choices) == 0 && !tu.End {
				continue
			}
			a, _ := old.Step(tu.State, story.EngineGo, nil)
			b, err := e.Step(now, story.EngineGo, nil)
			if err != nil || !reflect.DeepEqual(bare(a), bare(b)) {
				t.Errorf("%v, state %d moved:\n%+v\n%+v", picks, i, a, b)
			}
		}
	}
}

func TestRanOutAndError(t *testing.T) {
	var kinds []string
	opt := Options{Log: func(k string) { kinds = append(kinds, k) }}
	out := engine(t, opt, tale{s: setA, root: []any{"Alice = Hi", goTo("open")}, knots: map[string][]any{"open": {"Alice = And then"}}})
	ts := script(t, out)
	end := ts[len(ts)-1]
	if !end.End || end.Place != story.EngineRanOut || !out.Has(end.Place) {
		t.Errorf("ran out: %+v", end)
	}
	r := out.Run(rand.New(rand.NewPCG(1, 0)), 100, nil)
	if r.Err == nil || r.End != "" {
		t.Errorf("Run on a ran-out: %+v", r)
	}
	bad := engine(t, opt, tale{s: setA, globals: [][2]any{{"coins", 1}}, root: []any{
		"Alice = Hi",
		[]any{"ev", map[string]any{"VAR?": "coins"}, 0, "/", "/ev", map[string]any{"VAR=": "coins", "re": true}},
		"Alice = Never",
		finish(),
	}})
	ts = script(t, bad)
	end = ts[len(ts)-1]
	if !end.End || end.Place != story.EngineRanOut {
		t.Errorf("error end: %+v", end)
	}
	if r := bad.Run(rand.New(rand.NewPCG(1, 0)), 100, nil); r.Err == nil {
		t.Error("Run took an error end")
	}
	if !slices.Contains(kinds, "ranout") || !slices.Contains(kinds, "error") {
		t.Errorf("logged %q", kinds)
	}
	// Check names no fixture text: the ran-out story has no ending.
	if p := out.Check(true); !slices.Equal(p, []string{"no reachable ending"}) {
		t.Errorf("check: %q", p)
	}
	if p := bad.Check(true); len(p) != 0 {
		t.Errorf("check: %q", p)
	}

	// The last posting line of an ending is counted when it is a clip.
	voice := engine(t, Options{}, tale{s: setA, root: []any{"Alice = Bye", "Alice = {V} hello_1", finish()}})
	if r := voice.Run(rand.New(rand.NewPCG(1, 0)), 100, nil); r.Err != nil || r.Counts["voiceLastEnding"] != 1 {
		t.Errorf("voice at the end: %+v", r)
	}
	if r := out.Run(rand.New(rand.NewPCG(1, 0)), 100, nil); r.Counts["voiceLastEnding"] != 0 {
		t.Errorf("voice at a ran-out: %+v", r)
	}
}

func TestClonesKeepRules(t *testing.T) {
	// A reply preview is played on a clone, which applies the floor.
	e := withK(engine(t, mainOpts, tale{s: setA, globals: mainGlobals, root: []any{
		"Alice = Pay?",
		branch("coins", ">", 100, "x"),
		show("Alice = Coins ", "coins"),
		menu{{"Pay", []any{less("coins", 30), "Alice = {T} 2000", show("Bob = I have ", "coins"), assign("spot", 3), "Alice = Ok", finish()}}},
	}, knots: map[string][]any{"x": {"Alice = X", finish()}}}), 3)
	ts := script(t, e, 0)
	if r := ts[0].Choices[0].Reply; r != "I have 0" {
		t.Errorf("the preview's floor: %q", r)
	}
	// States from the LRU are clones too: the floor and the journey go
	// on alike with it and without it.
	off := withK(engine(t, mainOpts, mainTale(setA)), 3)
	off.SetCache(0)
	on := withK(engine(t, mainOpts, mainTale(setA)), 3)
	for seed := uint64(1); seed <= 10; seed++ {
		a, b := walk(t, on, seed), walk(t, off, seed)
		for i := range a {
			if !reflect.DeepEqual(a[i].Vars, b[i].Vars) || !slices.Equal(a[i].Lines, b[i].Lines) {
				t.Fatalf("seed %d, turn %d: %v %v", seed, i, a[i].Vars, b[i].Vars)
			}
		}
		// Each step again from the cache.
		for i := 1; i < len(a); i++ {
			if a[i-1].End {
				break
			}
			target := story.EngineGo
			if len(a[i-1].Choices) > 0 {
				for j := range a[i-1].Choices {
					if tu, err := on.Step(a[i-1].State, story.EngineChoice(j), nil); err != nil || tu.Vars[journeyKey] == nil {
						t.Fatalf("seed %d, turn %d, choice %d: %v", seed, i, j, err)
					}
				}
				continue
			}
			tu, err := on.Step(a[i-1].State, target, nil)
			if err != nil || !reflect.DeepEqual(tu, a[i]) {
				t.Fatalf("seed %d, turn %d from the cache: %v", seed, i, err)
			}
		}
	}
}

func TestCheckAndNotes(t *testing.T) {
	e := withK(engine(t, mainOpts, mainTale(setA)), 3)
	if p := e.Check(false); len(p) != 0 {
		t.Errorf("check: %q", p)
	}
	text := strings.Join(append(append(e.Notes(), e.Derived()...), e.Check(true)...), "\n")
	for _, w := range []string{"Alice", "Bob", "coins", "mood", "spot", "today", "beach", "hello", "Coffee", "PAUSE", "CLOCK", "SHOW", "DOZING", "ERRAND", "lexicon", "middle", "happy"} {
		if strings.Contains(text, w) {
			t.Errorf("the notes hold %q", w)
		}
	}
	for _, want := range []string{"day counter: found", "floor set: 1 globals", "long-wait factor k = 3.0", "journey: a place global is followed"} {
		if !strings.Contains(text, want) {
			t.Errorf("the notes lack %q:\n%s", want, text)
		}
	}
	if w := strings.Join(e.Words(), "\n"); !strings.Contains(w, "today") || !strings.Contains(w, "coins") {
		t.Errorf("words: %q", w)
	}

	// A part the runtime refuses, and a story with no ending.
	tunnel := tale{s: setA, bare: true, root: []any{"Alice = Hi", []any{map[string]any{"->t->": "knot"}}}, knots: map[string][]any{"knot": {"Alice = In", []any{"->->"}}}}
	var parts []*ink.Program
	for _, tl := range []tale{tunnel, mainTale(setA)} {
		parts = append(parts, tl.load(t))
	}
	h, err := Learn(parts, Options{Strings: setA.table(), Pictures: pictures(), Voices: voices()})
	if err != nil {
		t.Fatal(err)
	}
	bad, err := New(parts, h, Options{})
	if err != nil {
		t.Fatal(err)
	}
	p := bad.Check(true)
	if len(p) != 1 || !strings.Contains(p[0], "part 1 of 2 can't run") || strings.Contains(p[0], "knot") {
		t.Errorf("check: %q", p)
	}
	none := engine(t, Options{}, tale{s: setA, root: []any{"Alice = Hi", goTo("loop")}, knots: map[string][]any{"loop": {"Alice = Again", goTo("loop")}}})
	if p := none.Check(false); !slices.Equal(p, []string{"no reachable ending"}) {
		t.Errorf("check: %q", p)
	}
}

func TestBadInput(t *testing.T) {
	e := withK(engine(t, mainOpts, mainTale(setA)), 3)
	first, err := e.Step(nil, story.EngineStart, story.Vars{"coins": float64(50), "mood": float64(2)})
	if err != nil {
		t.Fatal(err)
	}
	if first.Vars["coins"] != float64(50) {
		t.Errorf("kept start value: %v", first.Vars)
	}
	if _, ok := first.Vars["mood"]; ok {
		t.Error("a global that is not kept is in Vars")
	}
	if !e.Has(story.EngineChoice(12)) || !e.Has(story.EngineDay(40)) || e.Has("\x01nothing") || e.Has("\x01end:0000000000000000") {
		t.Error("Has")
	}
	for _, tc := range []struct {
		state  []byte
		target string
	}{
		{first.State, story.EngineChoice(0)},
		{first.State, "\x01c01"},
		{first.State, "nowhere"},
		{[]byte{0x01}, story.EngineGo},
		{append(slices.Clone(first.State), 0xff), story.EngineGo},
		{first.State[:len(first.State)-1], story.EngineGo},
	} {
		if _, err := e.Step(tc.state, tc.target, nil); err == nil {
			t.Errorf("Step took %q on % x", tc.target, tc.state)
		}
	}
	if _, err := e.Step(first.State, story.EngineStart, nil); err == nil {
		t.Error("a new play took a state")
	}
	// A kept start value is part of the state: it replays without the
	// cache.
	e.SetCache(0)
	tu, err := e.Step(first.State, story.EngineGo, nil)
	if err != nil || tu.Vars["coins"] != float64(50) {
		t.Errorf("the kept value replayed: %v %v", err, tu.Vars)
	}
}

// One Engine played from many goroutines at once gives the plays of a
// lone one, with a roomy LRU and with one so small it evicts all along.
// The CI runs the tests with -race.
func TestConcurrent(t *testing.T) {
	ref := withK(engine(t, mainOpts, mainTale(setA)), 3)
	ref.SetCache(0)
	const seeds = 12
	walks := make([][]story.Turn, seeds+1)
	runs := make([]story.RunResult, seeds+1)
	for seed := uint64(1); seed <= seeds; seed++ {
		walks[seed] = walk(t, ref, seed)
		runs[seed] = ref.Run(rand.New(rand.NewPCG(seed, 0)), 200, nil)
	}
	for _, size := range []int{cacheSize, 2} {
		t.Run(strconv.Itoa(size), func(t *testing.T) {
			e := withK(engine(t, mainOpts, mainTale(setA)), 3)
			e.SetCache(size)
			for g := range 8 {
				t.Run(strconv.Itoa(g), func(t *testing.T) {
					t.Parallel()
					for i := range seeds {
						seed := uint64((g+i)%seeds + 1)
						if got := walk(t, e, seed); !reflect.DeepEqual(got, walks[seed]) {
							t.Errorf("seed %d: the walk differs", seed)
						}
						if got := e.Run(rand.New(rand.NewPCG(seed, 0)), 200, nil); !reflect.DeepEqual(got, runs[seed]) {
							t.Errorf("seed %d: Run differs: %+v %+v", seed, got, runs[seed])
						}
					}
				})
			}
		})
	}
}

// A limit of 0 or less runs no Steps.
func TestRunNoLimit(t *testing.T) {
	e := withK(engine(t, mainOpts, mainTale(setA)), 3)
	for _, limit := range []int{0, -1} {
		if r := e.Run(rand.New(rand.NewPCG(1, 0)), limit, nil); !r.Stuck || r.End != "" || r.Err != nil || r.Counts["days"] != 0 {
			t.Errorf("limit %d: %+v", limit, r)
		}
	}
}

// The reading time on the story clock: posted text moves the clock a
// minute for every 500 characters over, so long messages late at night
// start the next day where short ones do not.
func TestReadingTime(t *testing.T) {
	a := func(n int) string { return "Alice = " + strings.Repeat("a", n) }
	days := func(root []any) int {
		t.Helper()
		if _, ok := root[len(root)-1].(menu); !ok {
			root = append(root, finish())
		}
		e := withK(engine(t, Options{}, tale{s: setA, root: root}), 3)
		r := e.Run(rand.New(rand.NewPCG(1, 0)), 200, nil)
		if r.Err != nil || r.End == "" {
			t.Fatalf("run: %+v", r)
		}
		return r.Counts["days"]
	}
	for _, c := range []struct {
		name string
		root []any
		want int
	}{
		// 1200 characters at 23:58 make two minutes: midnight.
		{"long", []any{"{C} 23:58", a(600), a(600), "Alice = End"}, 2},
		{"short", []any{"{C} 23:58", a(1), a(1), "Alice = End"}, 1},
		// A minute only once the count is over 500. The line itself is
		// on the clock as it was before it.
		{"500", []any{"{C} 23:59", a(500), "Alice = End"}, 1},
		{"501", []any{"{C} 23:59", a(501), "Alice = End"}, 2},
		{"501 alone", []any{"{C} 23:59", a(501)}, 1},
		// The count carries over from line to line.
		{"carried", []any{"{C} 23:59", a(200), a(200), a(200), "Alice = End"}, 2},
		{"not yet", []any{"{C} 23:59", a(200), a(200), "Alice = End"}, 1},
		// A typing line counts nothing.
		{"typing", []any{"{C} 23:59", a(500), "Alice = {T} 2000", "Alice = End"}, 1},
		// A wait line counts nothing either.
		{"waits", []any{"{C} 23:59", a(500), "{W} 20s", "Alice = End"}, 1},
		// The first line after a choice counts whole, its prefix too:
		// "Pick" is 4, "Bob = " and 495 more are 501.
		{"reply", []any{"{C} 23:59", "Alice = Pick", menu{{"Go", []any{"Bob = " + strings.Repeat("b", 495), "Alice = End", finish()}}}}, 2},
		{"not a reply", []any{"{C} 23:59", "Alice = Pick", "Bob = " + strings.Repeat("b", 495), "Alice = End"}, 1},
		// After a picture choice too: "Alice = " and 489 more are 497.
		{"after a picture", []any{"{C} 23:59", "Alice = Pick", menu{{"{P} beach", []any{a(489), "Alice = End", finish()}}}}, 2},
		// Only the first: "Pick", "Alice = Ok" whole and 480 are 494; the
		// 480 counted whole would be 502.
		{"only the first", []any{"{C} 23:59", "Alice = Pick", menu{{"Go", []any{"Alice = Ok", a(480), "Alice = End", finish()}}}}, 1},
	} {
		if got := days(c.root); got != c.want {
			t.Errorf("%s: %d days, want %d", c.name, got, c.want)
		}
	}
}

// TestReadingTimeUnclocked: a part with no clock counts nothing toward
// the reading time, and nothing of it carries into a clocked part. The
// 999 characters of the first part, counted, would leave 499 over (its
// minute the clock line then sets aside), and the second's "Hi" would
// take the clock past midnight before its last line.
func TestReadingTimeUnclocked(t *testing.T) {
	first := tale{s: setA, bare: true, root: []any{"Alice = " + strings.Repeat("a", 999)}}
	second := tale{s: setA, root: []any{"{C} 23:59", "Alice = Hi", "Alice = End", finish()}}
	e := withK(engine(t, Options{}, first, second), 3)
	r := e.Run(rand.New(rand.NewPCG(1, 0)), 200, nil)
	if r.Err != nil || r.End == "" {
		t.Fatalf("run: %+v", r)
	}
	if got := r.Counts["days"]; got != 1 {
		t.Errorf("%d days, want 1", got)
	}
}
