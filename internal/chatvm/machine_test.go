package chatvm_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/chatvm"
	"github.com/robdevops/storyengine/internal/chatvm/chatvmtest"
	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/clr/clrtest"
	"github.com/robdevops/storyengine/internal/clrvm"
)

// TestShape: the roles are found by the code's shape.
func TestShape(t *testing.T) {
	g := chatvmtest.Build(t, chatvmtest.Options{}).G
	for name, m := range map[string]string{
		"sender": g.Sender.Name, "scripted": g.Scripted.Name, "waits": g.Waits.Name, "buttons": g.Buttons.Name,
		"status": g.Status.Name, "remember": g.Remember.Name, "end": g.End.Name, "press": g.Press.Name,
	} {
		want := map[string]string{"sender": "Post", "scripted": "Script", "waits": "Pauses", "buttons": "Buttons",
			"status": "Note", "remember": "Remind", "end": "Finish", "press": "Press"}[name]
		if m != want {
			t.Errorf("%s is %s, not %s", name, m, want)
		}
	}
	if g.Values.Name != "Saved" || len(g.Guarded) != 1 || g.Guarded[0].Name != "Vault" {
		t.Errorf("values %v, guarded %v", g.Values, g.Guarded)
	}
	if g.Pause.Name != "Pause" || g.PauseKind.Name != "kind" || g.PauseTime.Name != "length" ||
		!slices.Equal(g.PauseKinds, []string{"Idle", "Typing", "Deleting"}) {
		t.Errorf("pause %v %v %v %v", g.Pause, g.PauseKind, g.PauseTime, g.PauseKinds)
	}
	if g.You != 0 || g.Them != 1 {
		t.Errorf("you %d, them %d", g.You, g.Them)
	}
	var kinds []string
	for v := range g.Messages {
		k, _ := g.Kind(int32(v))
		kinds = append(kinds, k)
	}
	if want := []string{"you", "them", "away", "aliceaway", "msg.notice"}; !slices.Equal(kinds, want) {
		t.Errorf("kinds %q, want %q", kinds, want)
	}
	if len(g.Entries) != 2 || g.Entries[0].Name != "Run" || g.Entries[0].Type.Name != "Evening" {
		t.Errorf("entries %v", g.Entries)
	}
	for _, n := range []string{"Story", "Evening", "Saved", "Pause"} {
		if ty := typeNamed(g, n); ty == nil || !g.Kept(ty) {
			t.Errorf("%s not kept", n)
		}
	}
	for _, n := range []string{"Window", "Vault", "Hub", "Ending"} {
		if ty := typeNamed(g, n); ty == nil || g.Kept(ty) {
			t.Errorf("%s kept", n)
		}
	}
}

func typeNamed(g *chatvm.Game, name string) *clr.Type {
	for _, ty := range g.Asm.Types {
		if ty.Name == name {
			return ty
		}
	}
	return nil
}

func events(m *chatvm.Machine) []string {
	var out []string
	for _, e := range m.Events {
		out = append(out, itoa(e.T)+" "+strings.ReplaceAll(e.String(), "\t", "|"))
	}
	return out
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	if neg {
		b = append([]byte{'-'}, b...)
	}
	return string(b)
}

func choose(answers ...int) (chatvm.Chooser, *[][3]string) {
	var asked [][3]string
	return func(l [3]string) (int, error) {
		asked = append(asked, l)
		if len(asked) > len(answers) {
			return 0, errors.New("asked too often")
		}
		return answers[len(asked)-1], nil
	}, &asked
}

func diff(t *testing.T, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("events:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestRun: a chapter plays on the virtual clock as Unity runs it: a
// started coroutine runs at once to its first yield, a coroutine that
// yields another waits for it, a fire-and-forget one runs beside, and a
// choice is put when the wait yields with the buttons shown.
func TestRun(t *testing.T) {
	g := chatvmtest.Build(t, chatvmtest.Options{}).G
	m := chatvm.New(g)
	c, asked := choose(1)
	if err := m.Run(0, 1, c); err != nil {
		t.Fatal(err)
	}
	if len(*asked) != 1 || (*asked)[0] != [3]string{"Yes", "No", "Maybe"} {
		t.Errorf("asked %q", *asked)
	}
	diff(t, events(m), []string{
		"0 pause|500",
		"500 them|Hi Alice",
		"500 waits|typing:1500,idle:250",
		"2250 status|Bob is here",
		"2250 flag|met|i:1",
		"2250 pause|1000",
		"2250 choice|Yes|No|Maybe|1",
		"2250 draft|Yes Bob",
		"2250 strike|Yes|Bob|Alice|",
		"2250 you|Yes Alice",
		"2250 remember",
		"2250 pause|2000",
		"3250 them|Bob again",
		"4250 msg.notice|Alice waves",
		"4250 end|1|1",
	})
	if m.Now() != 4250 {
		t.Errorf("clock %d", m.Now())
	}
	if m.Counts["guard.secrets"] != 1 || m.Counts["them"] != 2 || m.Counts["choice"] != 1 {
		t.Errorf("counts %v", m.Counts)
	}
	for i, e := range m.Events {
		if e.Kind == "you" && (e.Role != chatvm.RolePlayer || e.Typed == nil || e.Typed.Final != "Yes Alice") {
			t.Errorf("reply %+v", e)
		}
		// The line as shown is its events: the draft, then the strike.
		if e.Kind == "you" && e.Typed != nil {
			st := e.Typed.States
			mark := func(s string) string { return "[" + s + "]" }
			if len(st) != 3 || m.Events[i-2].Kind != "draft" || st[0].Text(nil) != m.Events[i-2].Fields[0] ||
				st[1].Text(mark) != "Yes [Bob] Alice" || st[1].LeftBehind || st[2].Text(nil) != e.Fields[0] {
				t.Errorf("reply shown %+v", st)
			}
		}
		if e.Kind == "them" && e.Role != chatvm.RolePartner {
			t.Errorf("line %+v", e)
		}
		if e.Kind == "waits" && (len(e.Spans) != 2 || e.Spans[0] != (chatvm.Span{Kind: 1, Name: "typing", Ms: 1500})) {
			t.Errorf("waits %+v", e.Spans)
		}
	}
	var stubbed []string
	for d, n := range m.Stubs {
		stubbed = append(stubbed, d.Type.Name+"."+d.Name+"="+itoa(int64(n)))
	}
	slices.Sort(stubbed)
	if want := []string{"Ending.Finish=1", "Hub.Close=1", "Hub.Screen=1", "Story.Award=1", "Vault.Peek=1", "Window.Buttons=1",
		"Window.Clear=1", "Window.Note=1", "Window.Pauses=1", "Window.Post=3", "Window.Remind=1", "Window.Type=1"}; !slices.Equal(stubbed, want) {
		t.Errorf("stubs %q", stubbed)
	}
}

// TestScripted: a scripted reply waits as its '#' marks say and posts
// at its '~'.
func TestScripted(t *testing.T) {
	g := chatvmtest.Build(t, chatvmtest.Options{}).G
	m := chatvm.New(g)
	c, _ := choose(2)
	if err := m.Run(0, 1, c); err != nil {
		t.Fatal(err)
	}
	got := events(m)
	if !slices.Contains(got, "2250 choice|Yes|No|Maybe|2") || !slices.Contains(got, "2350 you|Ok") {
		t.Errorf("events %q", got)
	}
	if !slices.Contains(got, "2350 pause|2000") || !slices.Contains(got, "4350 end|1|1") {
		t.Errorf("events %q", got)
	}
}

// TestTies: timers that end at once run first in, first out: a side
// coroutine that wakes with the main one, queued before it, runs first.
func TestTies(t *testing.T) {
	g := chatvmtest.Build(t, chatvmtest.Options{SideWait: 2}).G
	m := chatvm.New(g)
	c, _ := choose(1)
	if err := m.Run(0, 1, c); err != nil {
		t.Fatal(err)
	}
	got := events(m)
	i := slices.Index(got, "4250 them|Bob again")
	j := slices.Index(got, "4250 msg.notice|Alice waves")
	if i < 0 || j != i+1 {
		t.Errorf("events %q", got)
	}
}

// TestChapters: saved values carry from one chapter to the next, and
// each starts its clock at 0; a chapter runs until no coroutine is
// left, a fire-and-forget one after its end included.
func TestChapters(t *testing.T) {
	g := chatvmtest.Build(t, chatvmtest.Options{}).G
	m := chatvm.New(g)
	c, asked := choose(1, 3)
	for i := range 2 {
		if err := m.NewChapter(); err != nil {
			t.Fatal(err)
		}
		m.Note("chapter", itoa(int64(i+1)))
		if err := m.Run(i, i+1, c); err != nil {
			t.Fatal(err)
		}
	}
	got := events(m)
	k := slices.Index(got, "0 chapter|2")
	if k < 0 {
		t.Fatalf("events %q", got)
	}
	diff(t, got[k:], []string{
		"0 chapter|2",
		"0 pause|250",
		"0 choice|Up|Down|Away|3",
		"0 you|Fine",
		"0 end|2|0",
		"250 away|Hi again",
	})
	if len(*asked) != 2 {
		t.Errorf("asked %q", *asked)
	}
	if !slices.Equal(m.Prefs.Items(), []string{"met", "i:1"}) {
		t.Errorf("prefs %q", m.Prefs.Items())
	}
}

// TestPrefs: saved values set before a run are read, make no event, and
// a string saved is kept as a string.
func TestPrefs(t *testing.T) {
	gm := chatvmtest.Build(t, chatvmtest.Options{})
	m := chatvm.New(gm.G)
	m.Prefs["name"] = chatvm.Pref{String: "Bob", IsString: true}
	m.Prefs["met"] = chatvm.Pref{Int: 1}
	vm := m.VM()
	if v, err := vm.Call(gm.Method("Saved", "Name")); err != nil || v != clrvm.String("Bob") {
		t.Errorf("name %v %v", v, err)
	}
	if v, err := vm.Call(gm.Method("Saved", "Met")); err != nil || v != clrvm.Int(1) {
		t.Errorf("met %v %v", v, err)
	}
	if _, err := vm.Call(gm.Method("Saved", "Call"), clrvm.String("Ally")); err != nil {
		t.Fatal(err)
	}
	if got := events(m); !slices.Equal(got, []string{"0 flag|nick|s:Ally"}) {
		t.Errorf("events %q", got)
	}
	if !slices.Equal(m.Prefs.Items(), []string{"met", "i:1", "name", "s:Bob", "nick", "s:Ally"}) {
		t.Errorf("prefs %q", m.Prefs.Items())
	}
}

// TestStrings: .NET's string members, by the invariant culture.
func TestStrings(t *testing.T) {
	gm := chatvmtest.Build(t, chatvmtest.Options{})
	vm := chatvm.New(gm.G).VM()
	call := func(name string, args ...clrvm.Value) clrvm.Value {
		t.Helper()
		v, err := vm.Call(gm.Method("Saved", name), args...)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return v
	}
	for _, c := range []struct {
		got, want clrvm.Value
	}{
		{call("Shout", clrvm.String("Alice")), clrvm.String("ALICE")},
		{call("Hush", clrvm.String("  BOB Ä ")), clrvm.String("bob ä")},
		{call("Size", clrvm.String("Bob 😀")), clrvm.Int(6)},
		{call("Same", clrvm.String("Bob"), clrvm.String("Bob")), clrvm.Int(1)},
		{call("Same", clrvm.String("Bob"), clrvm.Null), clrvm.Int(0)},
		{call("Same", clrvm.Null, clrvm.Null), clrvm.Int(1)},
		{call("Blank", clrvm.Null), clrvm.Int(1)},
		{call("Blank", clrvm.String("")), clrvm.Int(1)},
		{call("Blank", clrvm.String("Bob")), clrvm.Int(0)},
		{call("Join", clrvm.String("Alice"), clrvm.Null), clrvm.String("Alice and ")},
		{call("Empty"), clrvm.String("")},
		{call("Tally"), clrvm.Int(0)}, // a stub, of a class not kept
	} {
		if c.got != c.want {
			t.Errorf("got %v, want %v", c.got, c.want)
		}
	}
}

// TestReplay: a run that runs out of answers is suspended at the
// choice with its labels; played again with the answer it goes on, and
// its events are those of a run given all the answers at once.
func TestReplay(t *testing.T) {
	g := chatvmtest.Build(t, chatvmtest.Options{}).G
	s := chatvm.State{Prefs: chatvm.Prefs{}, Chapter: 0, Number: 1}
	m, sp, err := chatvm.Play(g, s)
	if err != nil || sp == nil {
		t.Fatalf("suspended %v, error %v", sp, err)
	}
	if err := m.Run(1, 2, nil); !errors.As(err, &sp) {
		t.Errorf("a suspended machine runs on: %v", err)
	}
	if sp.Labels != [3]string{"Yes", "No", "Maybe"} || sp.Answered != 0 {
		t.Errorf("suspended %+v", sp)
	}
	before := events(m)
	if before[len(before)-1] != "2250 pause|1000" {
		t.Errorf("events %q", before)
	}
	s.Answers = append(s.Answers, 2)
	m, sp, err = chatvm.Play(g, s)
	if err != nil || sp != nil {
		t.Fatalf("suspended %v, error %v", sp, err)
	}
	whole := chatvm.New(g)
	c, _ := choose(2)
	if err := whole.Run(0, 1, c); err != nil {
		t.Fatal(err)
	}
	diff(t, events(m), events(whole))
	if !slices.Equal(events(m)[:len(before)], before) {
		t.Error("a replay's events differ before the choice")
	}
	// One answer too many: the run ends with it left over.
	s.Answers = append(s.Answers, 1)
	if _, _, err := chatvm.Play(g, s); !errors.Is(err, chatvm.ErrUnused) {
		t.Errorf("an answer left over: %v", err)
	}
	if _, _, err := chatvm.Play(g, chatvm.State{Answers: []int{4}}); err == nil {
		t.Error("an answer of 4 is taken")
	}
}

// TestErrors: a run fails on a chapter that loops for ever, on a typed
// reply the game couldn't type, and on a chapter that doesn't exist;
// a machine that failed stays failed.
func TestErrors(t *testing.T) {
	g := chatvmtest.Build(t, chatvmtest.Options{Spin: true}).G
	m := chatvm.New(g)
	m.Budget = 1000
	c, _ := choose(1)
	if err := m.Run(1, 2, c); !errors.Is(err, chatvm.ErrBudget) {
		t.Errorf("spin: %v", err)
	}
	if err := m.NewChapter(); !errors.Is(err, chatvm.ErrBudget) {
		t.Errorf("after: %v", err)
	}
	for _, script := range []string{"Bob", "<Bob~"} {
		g := chatvmtest.Build(t, chatvmtest.Options{Script: script}).G
		c, _ := choose(1)
		if err := chatvm.New(g).Run(0, 1, c); !errors.Is(err, chatvm.ErrTyped) {
			t.Errorf("%q: %v", script, err)
		}
	}
	if err := chatvm.New(g).Run(5, 1, c); err == nil {
		t.Error("no chapter 5 runs")
	}
}

// TestOwnState: a game whose kept code would keep state from one
// chapter to the next, which a replay of one chapter loses, is refused;
// so is a method stubbed for its store calls that does more than call
// the store. As the game is, chapter 2 played after chapter 1 on one
// machine is chapter 2 played alone from the values chapter 1 left.
func TestOwnState(t *testing.T) {
	for _, o := range []chatvmtest.Options{{Keeps: 1}, {Keeps: 2}, {Platform: 1}, {Platform: 2}} {
		var err error
		o.FindErr = &err
		chatvmtest.Build(t, o)
		if !errors.Is(err, chatvm.ErrShape) {
			t.Errorf("%+v: %v", o, err)
		}
	}
	g := chatvmtest.Build(t, chatvmtest.Options{}).G
	m := chatvm.New(g)
	if err := m.Run(0, 1, chatvm.Replay([]int{1})); err != nil {
		t.Fatal(err)
	}
	prefs := m.Prefs.Clone()
	n := len(m.Events)
	if err := m.NewChapter(); err != nil {
		t.Fatal(err)
	}
	if err := m.Run(1, 2, chatvm.Replay([]int{2})); err != nil {
		t.Fatal(err)
	}
	alone, sp, err := chatvm.Play(g, chatvm.State{Prefs: prefs, Chapter: 1, Number: 2, Answers: []int{2}})
	if err != nil || sp != nil {
		t.Fatalf("suspended %v, error %v", sp, err)
	}
	diff(t, events(&chatvm.Machine{Events: m.Events[n:]}), events(alone))
}

// TestStubResults: a stub gives its type's zero, but for a result the
// run can't hold (a long, a double, a struct), where the run stops.
func TestStubResults(t *testing.T) {
	is := func(r clrtest.T) func(clrtest.T) clrtest.T { return func(clrtest.T) clrtest.T { return r } }
	for i, r := range []func(clrtest.T) clrtest.T{is(clrtest.I8), is(clrtest.U8), is(clrtest.R8), is(clrtest.IntPtr), func(spot clrtest.T) clrtest.T { return spot }} {
		g := chatvmtest.Build(t, chatvmtest.Options{Result: r}).G
		if err := chatvm.New(g).Run(0, 1, chatvm.Replay([]int{1})); !errors.Is(err, chatvm.ErrStubResult) {
			t.Errorf("result %d: %v", i, err)
		}
	}
	for i, r := range []clrtest.T{clrtest.I4, clrtest.R4, clrtest.String, clrtest.Bool} {
		g := chatvmtest.Build(t, chatvmtest.Options{Result: is(r)}).G
		if err := chatvm.New(g).Run(0, 1, chatvm.Replay([]int{1})); err != nil {
			t.Errorf("result %d: %v", i, err)
		}
	}
}
