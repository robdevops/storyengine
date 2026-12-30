package story

import (
	"fmt"
	"math/rand/v2"
	"os"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// nightGarden is the example story, in Twee.
func nightGarden(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("../testdata/chat/night-garden.twee")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// chatOf parses a chat story of passages, its settings line and all.
func chatOf(t *testing.T, passages string) *Story {
	t.Helper()
	st, err := ParseOwn(strings.NewReader(":: StoryTitle\nA test\n\n"+passages), "test")
	if err != nil {
		t.Fatal(err)
	}
	return st
}

// keptChat is chatOf with variables kept.
func keptChat(t *testing.T, kept, passages string) *Story {
	t.Helper()
	st, err := ParseOwn(strings.NewReader(":: StorySettings\nkept: "+kept+"\n\n"+passages), "test")
	if err != nil {
		t.Fatal(err)
	}
	return st
}

// chatWalk plays st, taking picks at its choices and answer at its
// questions, and returns each Turn.
func chatWalk(t *testing.T, st *Story, answer string, picks ...int) []Turn {
	t.Helper()
	var out []Turn
	var state []byte
	target, vars := EngineStart, Vars{}
	for range 200 {
		turn, err := st.Engine.Step(state, target, vars)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, turn)
		state, target, vars = turn.State, EngineGo, turn.Vars
		switch {
		case turn.End:
			return out
		case len(turn.Choices) > 0:
			if len(picks) == 0 {
				return out
			}
			target, picks = turn.Choices[picks[0]].Target, picks[1:]
		case turn.Input != nil:
			vars = Vars{turn.Input.Var: answer}
		}
	}
	t.Fatal("no end")
	return nil
}

func chatLines(turns []Turn) []string {
	var out []string
	for _, turn := range turns {
		out = append(out, turn.Lines...)
	}
	return out
}

// picksOf is choices' places written as digits.
func picksOf(s string) []int {
	var out []int
	for _, r := range s {
		out = append(out, int(r-'0'))
	}
	return out
}

func TestChatExampleEndings(t *testing.T) {
	st, err := ParseOwn(strings.NewReader(nightGarden(t)), "x")
	if err != nil {
		t.Fatal(err)
	}
	if st.Title != "Night garden" || st.Chat == nil {
		t.Fatalf("title %q, chat %v", st.Title, st.Chat)
	}
	if got := Check(st); len(got) > 0 {
		t.Errorf("check: %q", got)
	}
	for _, c := range []struct {
		picks string
		end   string
		last  string
	}{
		{"0000", "The new tenant", "Prickle moves in behind the tomato plants."},
		{"1111", "Still on", "Nobody ever found out who was in there."},
		{"0101", "Three keepers", "Bob gets up early for Prickle every day that week."},
		{"1012", "A midnight snack", "By morning, four tomatoes are gone."},
	} {
		turns := chatWalk(t, st, "Prickle", picksOf(c.picks)...)
		last := turns[len(turns)-1]
		e, ok := st.Ending(last.Place)
		if !ok || e.Text != c.end || last.Lines[len(last.Lines)-1] != c.last {
			t.Errorf("picks %s: ending %q, last line %q", c.picks, e.Text, last.Lines[len(last.Lines)-1])
		}
	}
	n := st.Playthrough(1, 60, 200)
	if n.Reached != 4 || n.Listed != 4 || n.Errors != 0 || n.Stuck != 0 || n.NeverOffered != 0 {
		t.Errorf("playthrough: %+v", n)
	}
}

func TestChatLines(t *testing.T) {
	st, err := ParseOwn(strings.NewReader(nightGarden(t)), "x")
	if err != nil {
		t.Fatal(err)
	}
	turns := chatWalk(t, st, "Prickle", 0, 0, 0, 1)
	want := []string{
		"[Day 2, evening]",
		"**Alice:** Are you awake?",
		"**Alice:** The greenhouse light is on. Nobody’s been in there since June.",
		"**Alice:** Outside. By the water barrel.",
		"**Alice:**",
		"**Alice:** Now listen to this.",
		"**Alice:**",
		"**Alice:** I’ll ask the others. Give me a bit.",
		"[Alice is busy]",
		"[Garden keepers] **Alice:** Someone’s in the greenhouse.",
		"[Bob joined]",
		"[Garden keepers] **Bob:** Who had the spare key last?",
		"[Garden keepers] **Bob:** 📍 North gate",
		"[Garden keepers] **Bob:** That’s where I left it. On the hook.",
		"[Garden keepers] **Bob:** Was it you?",
		"[Garden keepers] **Alice:** Then who took it?",
		"**Bob:** Between us, it’s the wind. It’s always the wind.",
		"**Bob:** Should I come over anyway?",
		"**Bob:** Fine. Boots on.",
		"**Bob:**",
		"**Alice:** Back. I can hear something moving behind the tomato plants.",
		"**Alice:** I need a plan.",
		"[Bob is on the way]",
		"[Garden keepers] **Bob:** At the greenhouse. I brought the big torch.",
	}
	got := chatLines(turns)
	for i, w := range want {
		if i >= len(got) || got[i] != w {
			t.Fatalf("line %d: %q, want %q", i, got[min(i, len(got)-1)], w)
		}
	}
	var waits []time.Duration
	pictures, clips, replies := []string{}, []string{}, []string{}
	for _, turn := range turns {
		if turn.Delay > 0 {
			waits = append(waits, turn.Delay)
		}
		for _, f := range turn.Pictures {
			pictures = append(pictures, f)
		}
		for i, f := range turn.Audio {
			clips = append(clips, f)
			if turn.Without[i] == "" {
				t.Error("a voice message with nothing to post without its file")
			}
		}
		for _, c := range turn.Choices {
			replies = append(replies, c.Reply)
		}
	}
	if !slices.Equal(waits, []time.Duration{2 * time.Second, 25 * time.Minute, 12 * time.Minute}) {
		t.Errorf("waits %v", waits)
	}
	if !slices.Equal(pictures, []string{"greenhouse-lit.png", "hedgehog.png"}) || !slices.Equal(clips, []string{"rustle.mp3", "steps.mp3"}) {
		t.Errorf("pictures %q, clips %q", pictures, clips)
	}
	if !slices.Contains(replies, "Not me") || !slices.Contains(replies, "Wait for Bob") {
		t.Errorf("replies %q", replies)
	}
}

func TestReadChat(t *testing.T) {
	cast := func(n string) bool { return n == "Alice" || n == "Bob" || n == "Zoë" }
	for _, c := range []struct {
		line string
		want chatEvent
	}{
		{"Alice: Hello: you", chatEvent{kind: "say", who: "Alice", text: "Hello: you"}},
		{"Zoë: Hi", chatEvent{kind: "say", who: "Zoë", text: "Hi"}},
		{"Me: Hi", chatEvent{kind: "say", text: "Me: Hi"}}, // no one of the story's
		{"Alice:[picture gate.png]", chatEvent{kind: "picture", who: "Alice", file: "gate.png"}},
		{"Alice:", chatEvent{kind: "say", who: "Alice"}},
		{"Note:", chatEvent{kind: "say", text: "Note:"}},
		{"10:30", chatEvent{kind: "say", text: "10:30"}},
		{"https://example.com", chatEvent{kind: "say", text: "https://example.com"}},
		{"Alice:\u00a0Hi", chatEvent{kind: "say", who: "Alice", text: "Hi"}},
		{"\ufeffAlice:\u202fHi", chatEvent{kind: "say", who: "Alice", text: "Hi"}},
		{"[ask pet\u00a0Name it]", chatEvent{kind: "ask", name: "pet", text: "Name it"}},
		{"Note: bring water", chatEvent{kind: "say", text: "Note: bring water"}},
		{"Alice: [picture gate.png: Look: there!]", chatEvent{kind: "picture", who: "Alice", file: "gate.png", text: "Look: there!"}},
		{"[picture gate.png]", chatEvent{kind: "picture", file: "gate.png"}},
		{"Bob: [voice steps.mp3]", chatEvent{kind: "voice", who: "Bob", file: "steps.mp3"}},
		{"Bob: [video fox.mp4: Cute]", chatEvent{kind: "video", who: "Bob", file: "fox.mp4", text: "Cute"}},
		{"Bob: [location North gate]", chatEvent{kind: "location", who: "Bob", text: "North gate"}},
		{"[chat Alice]", chatEvent{kind: "chat", text: "Alice"}},
		{"[group Garden keepers: Alice, Bob]", chatEvent{kind: "group", text: "Garden keepers", people: []string{"Alice", "Bob"}}},
		{"[group Garden keepers]", chatEvent{kind: "group", text: "Garden keepers"}},
		{"[Carol joined]", chatEvent{kind: "joined", name: "Carol", text: "Carol joined"}},
		{"[Bob left]", chatEvent{kind: "left", name: "Bob", text: "Bob left"}},
		{"[Nobody left]", chatEvent{kind: "status", text: "Nobody left"}},
		{"[wait 7s]", chatEvent{kind: "wait", wait: 7 * time.Second}},
		{"[skip 1h30m]", chatEvent{kind: "skip", wait: 90 * time.Minute}},
		{"[time 21:14]", chatEvent{kind: "time", clock: 21*60 + 14}},
		{"[day Day 2, evening]", chatEvent{kind: "day", text: "Day 2, evening"}},
		{"[ask pet Name the hedgehog]", chatEvent{kind: "ask", name: "pet", text: "Name the hedgehog"}},
		{"[ask $pet]", chatEvent{kind: "ask", name: "pet"}},
		{"[checkpoint Day 2]", chatEvent{kind: "checkpoint", text: "Day 2"}},
		{"[ending Still on: Nobody found out: ever.]", chatEvent{kind: "ending", name: "Still on", text: "Nobody found out: ever."}},
		{"[ending Still on]", chatEvent{kind: "ending", name: "Still on"}},
		{"[music chase.mp3]", chatEvent{kind: "music", file: "chase.mp3"}},
		{"[music far away.MP3 once]", chatEvent{kind: "music", file: "far away.MP3", once: true}},
		{"[music off]", chatEvent{kind: "music"}},
		{"[sound lamp falls.mp3]", chatEvent{kind: "sound", file: "lamp falls.mp3"}},
		{"[sound off]", chatEvent{kind: "status", text: "sound off"}},
		{"[music fades 7s]", chatEvent{kind: "status", text: "music fades", wait: 7 * time.Second, waits: true}},
		{"[profile Alice alice.png: Up late: always.]", chatEvent{kind: "profile", name: "Alice", file: "alice.png", text: "Up late: always."}},
		{"[profile Alice:]", chatEvent{kind: "profile", name: "Alice"}},
		{"[profile Garden keepers keepers.JPEG]", chatEvent{kind: "profile", name: "Garden keepers", file: "keepers.JPEG"}},
		{"[profile Alice]", chatEvent{kind: "status", text: "profile Alice"}},
		{"[profile Alice alice.gif]", chatEvent{kind: "status", text: "profile Alice alice.gif"}},
		{"[profile class: starts 5m]", chatEvent{kind: "status", text: "profile class: starts", wait: 5 * time.Minute, waits: true}},
		{"Alice: [profile Bob: Hm]", chatEvent{kind: "say", who: "Alice", text: "[profile Bob: Hm]"}},
		{"[Alice is busy 20m]", chatEvent{kind: "status", text: "Alice is busy", wait: 20 * time.Minute, waits: true}},
		{"[Alice est occupée 1d]", chatEvent{kind: "status", text: "Alice est occupée", wait: 24 * time.Hour, waits: true}},
		{"[signal lost 5m]", chatEvent{kind: "status", text: "signal lost", wait: 5 * time.Minute, waits: true}},
		{"[Alice is offline]", chatEvent{kind: "status", text: "Alice is offline"}},
		{"[pictrue gate.png]", chatEvent{kind: "status", text: "pictrue gate.png"}},
		{"[Alice] and [Bob]", chatEvent{kind: "say", text: "[Alice] and [Bob]"}},
	} {
		got := readChat(c.line, cast, "Garden keepers")
		if got.kind != c.want.kind || got.who != c.want.who || got.text != c.want.text || got.file != c.want.file || got.name != c.want.name ||
			got.wait != c.want.wait || got.waits != c.want.waits || got.once != c.want.once || got.clock != c.want.clock || !slices.Equal(got.people, c.want.people) {
			t.Errorf("%q: %+v, want %+v", c.line, got, c.want)
		}
	}
}

// Without the switch, a story's bracket lines are its text, as before.
func TestChatNeedsItsSetting(t *testing.T) {
	st, err := ParseOwn(strings.NewReader(":: Start\nAlice: Hi\n[wait 7s]\n[ask pet Name it]\n[[On|Two]]\n\n:: Two\n[ending Done]\n"), "x")
	if err != nil {
		t.Fatal(err)
	}
	r, err := st.Render(st.Passages["Start"], Vars{}, Visits{})
	if err != nil || st.Engine != nil || !slices.Equal(r.Lines, []string{"Alice: Hi", "[wait 7s]", "[ask pet Name it]"}) || r.Next != "Two" {
		t.Errorf("engine %v, result %+v, %v", st.Engine, r, err)
	}
}

func TestChatTweeCode(t *testing.T) {
	st := chatOf(t, `:: Start
[chat Alice]
<<set $n = 1>>Alice: One of <<print $n + 1>>.
[ask who Your name?]
<<if $who is "Bob">>Alice: Bob! Hello, $who.<<else>>Alice: Who is $who?<<endif>>
[ask who And now?]
Alice: So $who.
My town is <<textinput $town "[[Your town|Two]]">>

:: Two
Alice: $town it is, $who.
[[delay 25m^Alice is out|Three]]

:: Three
[[delay 7s|Four]]

:: Four
Alice: Game over
<<choice [[Yes^Oh yes.|Five]]>><<choice [[No|Five]]>>

:: Five
Alice: Bye.
`)
	turns := chatWalk(t, st, "Bob", 0)
	want := []string{"**Alice:** One of 2.", "**Alice:** Bob! Hello, Bob.", "**Alice:** So Bob.",
		"**Alice:** Bob it is, Bob.", "[Alice is out]", "**Alice:** Game over", "**Alice:** Bye."}
	if got := chatLines(turns); !slices.Equal(got, want) {
		t.Errorf("lines %q", got)
	}
	var waits []time.Duration
	var asks []string
	for _, turn := range turns {
		if turn.Delay > 0 {
			waits = append(waits, turn.Delay)
		}
		if turn.Input != nil {
			asks = append(asks, turn.Input.Ask)
		}
		for _, c := range turn.Choices {
			if c.Text == "Yes" && c.Reply != "Oh yes." {
				t.Errorf("reply %q", c.Reply)
			}
		}
	}
	if !slices.Equal(waits, []time.Duration{25 * time.Minute, 7 * time.Second}) || !slices.Equal(asks, []string{"Your name?", "And now?", "My town is"}) {
		t.Errorf("waits %v, asks %q", waits, asks)
	}
	if last := turns[len(turns)-1]; last.Place != chatEnd || !st.MayEnd(last.Place) {
		t.Errorf("place %q", last.Place)
	}
}

// An answer can't write a bracket line of its own.
func TestChatAnswerIsText(t *testing.T) {
	st := chatOf(t, ":: Start\n[chat Alice]\n[ask a Say]\n$a\nAlice: On.\n[ending Done]\n")
	turns := chatWalk(t, st, "[ending Oops]")
	if got := chatLines(turns); !slices.Equal(got, []string{"**Alice:** (ending Oops)", "**Alice:** On."}) {
		t.Errorf("lines %q", got)
	}
}

func TestChatSkipDelays(t *testing.T) {
	src := strings.Replace(nightGarden(t), ":: Start\n", ":: StorySettings\nshow countdown: on\nshow time away: on\nskip delays: on\n\n:: Start\n", 1)
	st, err := ParseOwn(strings.NewReader(src), "x")
	if err != nil {
		t.Fatal(err)
	}
	if !st.Chat.Countdown || !st.Chat.TimeAway || !st.Chat.SkipDelays {
		t.Errorf("settings %+v", st.Chat)
	}
	turns := chatWalk(t, st, "Prickle", 0, 0, 0, 1)
	for _, turn := range turns {
		if turn.Delay > maxSkipped {
			t.Errorf("a wait of %v", turn.Delay)
		}
	}
	// 21:14, then 1m, 2s, 25m, 3m, 3m and 12m
	s, err := st.Engine.(*ChatEngine).load(turns[len(turns)-1].State)
	if err != nil || s.Clock != (21*60+14+1+25+3+3+12)*60+2 || s.Day != "Day 2, evening" {
		t.Errorf("clock %d, day %q, %v", s.Clock, s.Day, err)
	}
}

func TestChatOneChatHasNoGroupName(t *testing.T) {
	st := chatOf(t, ":: Start\n[group Friends: Alice, Bob]\nAlice: Hi.\nBob: Hi.\n[Bob left]\n")
	turns := chatWalk(t, st, "")
	if got := chatLines(turns); !slices.Equal(got, []string{"**Alice:** Hi.", "**Bob:** Hi.", "[Bob left]"}) {
		t.Errorf("lines %q", got)
	}
}

func TestChatCheckpointsAndKept(t *testing.T) {
	st, err := ParseOwn(strings.NewReader(`:: StorySettings
kept: $met

:: Start
[chat Alice]
Alice: Morning.
[checkpoint Day 1]
<<if $met is "yes">>Alice: You again.<<else>>Alice: Have we met?<<endif>>
[[Leave|Out]]
[[Stay|Late]]

:: Late
[checkpoint Day 2]
<<set $met = "yes">>
Alice: Not gone?
[[On|Out]]

:: Out
[ending Out]
`), "x")
	if err != nil {
		t.Fatal(err)
	}
	turns := chatWalk(t, st, "", 1)
	var marks []*Mark
	for _, turn := range turns {
		if turn.Mark != nil {
			marks = append(marks, turn.Mark)
		}
	}
	if len(marks) != 2 || marks[0].Label != "Day 1" || marks[1].Label != "Day 2" || marks[0].ID == marks[1].ID || !EngineToken(marks[1].ID) {
		t.Fatalf("marks %+v", marks)
	}
	kept := turns[len(turns)-1].Vars
	if kept["met"] != "yes" {
		t.Errorf("kept %v", kept)
	}
	back, err := st.Engine.Step(marks[0].State, marks[0].ID, kept)
	if err != nil || len(back.Lines) != 1 || back.Lines[0] != "**Alice:** You again." || len(back.Choices) != 2 {
		t.Errorf("back: %+v, %v", back.Result, err)
	}
	if back.Mark == nil || back.Mark.ID != marks[0].ID {
		t.Errorf("mark %+v", back.Mark)
	}
}

// Gone back to a checkpoint inside a passage, the kept variables are as
// last saved: a <<set>> above it doesn't change them again, one after it
// does, also in a play saved since.
func TestChatKeptMidPassage(t *testing.T) {
	st := keptChat(t, "$count, $late", ":: Start\n<<set $count = $count + 1>>\n[chat Alice]\nAlice: Hi.\n[checkpoint Noon]\nAlice: Count $count\n[wait 1s]\n<<set $late = $late + 1>>Alice: Late $late\n[ending Done]\n")
	turns := chatWalk(t, st, "")
	mark, kept := turns[1].Mark, turns[len(turns)-1].Vars
	for i := range 3 {
		back, err := st.Engine.Step(mark.State, mark.ID, kept)
		if err != nil || !slices.Equal(back.Lines, []string{"**Alice:** Count 1"}) {
			t.Fatalf("back %d: %q, %v", i, back.Lines, err)
		}
		next, err := st.Engine.Step(back.State, EngineGo, nil)
		if want := fmt.Sprintf("**Alice:** Late %d", i+2); err != nil || !slices.Equal(next.Lines, []string{want}) {
			t.Fatalf("back %d: then %q, want %q, %v", i, next.Lines, want, err)
		}
		kept = next.Vars
	}
}

// A play saved at each step goes on in another process, and, carried to
// an edited story, at the same place.
func TestChatSaves(t *testing.T) {
	src := nightGarden(t)
	st, _ := ParseOwn(strings.NewReader(src), "x")
	again, _ := ParseOwn(strings.NewReader(src), "x")
	edited, _ := ParseOwn(strings.NewReader(strings.Replace(strings.Replace(src, "Alice: Are you awake?", "[wait 1s]\nAlice: Are you still awake?", 1),
		"[[Not me|nokey]]", "[[Not me!|nokey]]", 1)), "x")
	short, _ := ParseOwn(strings.NewReader(strings.Replace(src, "[[Not me|nokey]]\n[[I’ve still got it|key]]", "[[key]]", 1)), "x")
	turns := chatWalk(t, st, "Prickle", 0, 0, 0, 1)
	vars := Vars{}
	for i, turn := range turns[:len(turns)-1] {
		now, exact, _, err := again.Engine.Carry(turn.State)
		if err != nil || !exact || string(now) != string(turn.State) {
			t.Fatalf("turn %d: the same story: %v, %v", i, exact, err)
		}
		carried, exact, _, err := edited.Engine.Carry(turn.State)
		if err != nil || !exact {
			t.Fatalf("turn %d: the edited story: %v, %v", i, exact, err)
		}
		vars = Vars{}
		target := EngineGo
		if turn.Input != nil {
			vars["pet"] = "Prickle"
		} else if len(turn.Choices) > 0 {
			target = EngineChoice([]int{0, 0, 0, 1}[nth(turns[:i])])
		}
		a, err := again.Engine.Step(turn.State, target, vars)
		if err != nil || !slices.Equal(a.Lines, turns[i+1].Lines) {
			t.Fatalf("turn %d: %v\n%q\n%q", i, err, a.Lines, turns[i+1].Lines)
		}
		if b, err := edited.Engine.Step(carried, target, vars); err != nil || !slices.Equal(b.Lines, a.Lines) {
			t.Fatalf("turn %d, edited: %v\n%q\n%q", i, err, b.Lines, a.Lines)
		}
	}
	if _, exact, _, _ := short.Engine.Carry(turns[len(turns)-2].State); exact {
		t.Error("carried to a story without the choice")
	}
	if _, err := short.Engine.Step(turns[len(turns)-2].State, EngineGo, nil); err != ErrChanged {
		t.Errorf("a step from it: %v", err)
	}
}

// A checkpoint reached before the story was edited is still that one, not
// another put in before it since, or a wait.
func TestChatCarryMark(t *testing.T) {
	src := ":: Start\n[chat Alice]\nAlice: Tomatoes are up.\n[checkpoint Noon]\nAlice: Beans next.\n[wait 1s]\n[checkpoint Dusk]\nAlice: Peas last.\n[ending Done]\n"
	mark := chatWalk(t, chatOf(t, src), "")[3].Mark
	for old, edit := range map[string]string{
		"[checkpoint Dusk]": "[checkpoint Tea]\nAlice: Radishes.\n[checkpoint Dusk]",
		"[wait 1s]":         "[wait 1s]\nAlice: Radishes.\n[wait 1s]",
		"[wait 1s]\n":       "",
		"Dusk":              "Evening",
	} {
		turn, err := chatOf(t, strings.Replace(src, old, edit, 1)).Engine.Step(mark.State, mark.ID, nil)
		if err != nil || !slices.Equal(turn.Lines, []string{"**Alice:** Peas last."}) {
			t.Errorf("%q: %q, %v", edit, turn.Lines, err)
		}
	}
}

// A kept variable the first passage changes is changed once, also when the
// play is carried to an edited story.
func TestChatCarryKeptStart(t *testing.T) {
	src := ":: Start\n<<set $plays = $plays + 1>>\n[chat Alice]\nAlice: Hi.\n[wait 1s]\nAlice: Play $plays\n[ending Done]\n"
	turn, err := keptChat(t, "$plays", src).Engine.Step(nil, EngineStart, Vars{"plays": 4.0})
	if err != nil {
		t.Fatal(err)
	}
	edited := keptChat(t, "$plays", strings.Replace(src, "Hi.", "Hi!", 1)).Engine
	state, exact, _, err := edited.Carry(turn.State)
	if err != nil || !exact {
		t.Fatal(exact, err)
	}
	if turn, err = edited.Step(state, EngineGo, nil); err != nil || !slices.Equal(turn.Lines, []string{"**Alice:** Play 5"}) || turn.Vars["plays"] != 5.0 {
		t.Errorf("%q, %v, %v", turn.Lines, turn.Vars, err)
	}
}

// nth is how many choice points turns pass.
func nth(turns []Turn) int {
	n := 0
	for _, t := range turns {
		if len(t.Choices) > 0 {
			n++
		}
	}
	return n
}

func TestChatCheck(t *testing.T) {
	st := chatOf(t, `:: Start
[chat Alice]
[group Friends: Alice, Bob]
Alice: [pictrue gate.png]
[pictrue gate.png]
[picture gone.png]
Alice: [voice big.mp3]
Alcie: Hi.
Carol: One.
Carol: Two.
Note: bring water
[Alice is busy 20min]
[Alice is offline]
[wait 5x]
[time 25:00]
[Bob joned]
[sikp 3h]
[Delay: 25m]
[Relay lost 5m]
Alice:
10:30
https://example.com
[ending Done]
`)
	st.Engine.(*ChatEngine).Media = func(kind, file string) string {
		if file == "gone.png" {
			return "no such file"
		}
		return ""
	}
	got := strings.Join(Check(st), "\n")
	for _, want := range []string{
		`line 7, "Start": [pictrue gate.png]: "pictrue" is no keyword, so it is shown as text. Did you mean [picture …]?`,
		`line 8, "Start": [pictrue gate.png]: "pictrue" is no keyword`,
		`line 9, "Start": [picture gone.png]: no such file`,
		`line 11, "Start": "Alcie" is no one who can speak (1 time): shown as text. Did you mean "Alice"?`,
		`line 12, "Start": "Carol" is no one who can speak (2 times)`,
		`line 15, "Start": [Alice is busy 20min]: "20min" isn't a length`,
		`line 17, "Start": [wait 5x]: "5x" isn't a length`,
		`line 18, "Start": [time 25:00]: not written like [time 21:14]`,
		`line 19, "Start": [Bob joned]: "joned" is no keyword`,
		`line 20, "Start": [sikp]: "sikp" is no keyword, so it is shown as a status, with a wait. Did you mean [skip …]?`,
		`line 21, "Start": [Delay:]: "Delay:" is no keyword`,
		`line 23, "Start": Alice: nothing after the name`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q", want)
		}
	}
	if n := strings.Count(got, "\n") + 1; n != 12 {
		t.Errorf("%d problems:\n%s", n, got)
	}
}

func TestChatNoSwitchLoops(t *testing.T) {
	st := chatOf(t, ":: Start\n[chat Alice]\n[[Two]]\n\n:: Two\n[[Start]]\n")
	if r := st.Engine.Run(rand.New(rand.NewPCG(1, 2)), 50, nil); r.Err == nil {
		t.Error("a loop with no lines ends without an error")
	}
}

// Twine writes a story's passages in order of name, and its first in
// StoryData.
func TestChatTwineStart(t *testing.T) {
	src := ":: StoryData\n{\n  \"format\": \"Harlowe\",\n  \"start\": \"Opening\"\n}\n\n:: Attic\n[ending Attic]\n\n:: Opening\n[chat Alice]\nAlice: Morning.\n[[Up|Attic]]\n"
	st, err := ParseOwn(strings.NewReader(src+"\n:: StorySettings\n"), "x")
	if err != nil {
		t.Fatal(err)
	}
	if got := chatLines(chatWalk(t, st, "", 0)); len(got) != 1 || got[0] != "**Alice:** Morning." {
		t.Errorf("%q", got)
	}
	// so it is in a story of any kind, and over a passage called Start
	for _, src := range []string{src, src + "\n:: Start\nAlice: Late.\n", src + "\n:: Start\nAlice: Late.\n\n:: StorySettings\n"} {
		if st, err = ParseOwn(strings.NewReader(src), "x"); err != nil || (st.Engine == nil && st.Start != "Opening") || (st.Engine != nil && chatLines(chatWalk(t, st, "", 0))[0] != "**Alice:** Morning.") {
			t.Errorf("%q: starts at %q, %v", src, st.Start, err)
		}
	}
}

// Music posts nothing, and Check looks at its files, and at the settings
// of music and reminders.
func TestChatMusicAndReminders(t *testing.T) {
	for set, want := range map[string]int{"": 0, "music: rain.mp3\nreminders: 20m, 6h": 0, "music: rain.mp3\nreminders: off": 0,
		"music: rain.mp3\nreminders: soon": 1, "music: rain.mp3\nreminders: 5s": 1, "music: rain": 1, "music: gone.mp3": 1} {
		st, err := ParseOwn(strings.NewReader(":: StorySettings\n"+set+"\n\n:: Start\n[chat Alice]\nAlice: Run!\n[music chase.mp3 once]\nAlice: Safe.\n[music off]\n[ending Done]\n"), "x")
		if err != nil {
			t.Fatal(err)
		}
		e := st.Engine.(*ChatEngine)
		e.Media = func(_, file string) string {
			if file == "gone.mp3" {
				return "gone"
			}
			return ""
		}
		if got := e.Check(false); len(got) != want {
			t.Errorf("%q: %q", set, got)
		}
		if got := chatLines(chatWalk(t, st, "")); !slices.Equal(got, []string{"**Alice:** Run!", "**Alice:** Safe."}) {
			t.Errorf("%q: %q", set, got)
		}
	}
}

// A profile of nobody's and one whose picture is missing are said by
// Check, and a translation keeps the picture.
func TestChatProfile(t *testing.T) {
	st := chatOf(t, ":: Start\n[chat Alice]\n[group Garden keepers: Alice]\n[profile Garden keepers gone.png]\n[profile Alice alice.png: Up late.]\n[profile Alcie: Up late.]\n[profile $who: Hm]\n[profile Alice:]\nAlice: Hi.\n[ending Done]\n")
	e := st.Engine.(*ChatEngine)
	e.Media = func(kind, file string) string {
		return map[string]string{"profile gone.png": "gone"}[kind+" "+file]
	}
	if got := e.Check(false); len(got) != 2 || !strings.Contains(got[0], "[profile gone.png]: gone") || !strings.Contains(got[1], "of someone who can speak") {
		t.Errorf("%q", got)
	}
	for line, want := range map[string]string{"[profile Alice alice.png: Up late.]": "profile alice.png", "[profile Garden keepers keepers.png]": "profile keepers.png", "[profile Alice: Hm]": "profile "} {
		if code, words := ChatCode(line); code != want || words != strings.Contains(line, ":") {
			t.Errorf("%s: %q %v", line, code, words)
		}
	}
}

// Check names the settings of a story's look that can't be.
func TestChatSkin(t *testing.T) {
	for set, want := range map[string]string{
		"skin: Whazzup\nskin name: Greenhouse\nlight background: e6ecd9\nDark Bubble Text: #FFF\nlight mineText: 000\nbubbles: soft\npictures: round\ntext font: hand.woff2\nsent sound: tap.mp3\nchoice sound: tap.mp3\nlayout: log": "",
		"skin: chatty": `skin: "chatty" is no skin`, "bubbles: oval": `bubbles: "oval" isn't round, soft, square`,
		"light sky: fff": `light sky: no colour is called "sky"`, "dark mine: red": `dark mine: "red" isn't a colour`, "dark mine:": "in ink, with no #",
		"title font: hand.css": `title font: "hand.css" isn't a font file's name`, "message sound: gone.mp3": "message sound: gone.mp3: gone",
		"layout: grid":                          `layout: "grid" isn't log`,
		"Lock Skin: on\nskin: neon\nMode: Time": "", "lock skin: off\nmode: dark": "",
		"lock skin: neon": `lock skin: "neon" is neither on nor off`, "mode: night": `mode: "night" isn't light, dark or time`,
	} {
		st, err := ParseOwn(strings.NewReader(":: StorySettings\n"+set+"\n\n:: Start\n[chat Alice]\nAlice: Hi.\n[ending Done]\n"), "x")
		if err != nil {
			t.Fatal(err)
		}
		e := st.Engine.(*ChatEngine)
		e.Media = func(_, file string) string { return map[string]string{"gone.mp3": "gone"}[file] }
		if got := e.Check(false); (len(got) == 0) != (want == "") || len(got) > 1 || !strings.Contains(strings.Join(got, ""), want) {
			t.Errorf("%q: %q", set, got)
		}
	}
}

// Each look of the web player is a skin a story can name.
func TestChatSkinsArePlayers(t *testing.T) {
	b, err := os.ReadFile("../web/player.html")
	if err != nil {
		t.Fatal(err)
	}
	_, looks, _ := strings.Cut(string(b), "\nconst LOOKS = {\n")
	looks, _, _ = strings.Cut(looks, "\n};")
	var got []string
	for _, m := range regexp.MustCompile(`(?m)^  (\w+): \{`).FindAllStringSubmatch(looks, -1) {
		got = append(got, m[1])
	}
	if !slices.Equal(got, chatSkins) {
		t.Errorf("the player has %q, check %q", got, chatSkins)
	}
}

// The passage Twine keeps its own style sheet in is no part of a chat
// story: only the web player reads it.
func TestChatStylesheetPassage(t *testing.T) {
	st, err := ParseOwn(strings.NewReader(":: Look [stylesheet] {\"position\":\"0,0\"}\n.a { color: red }\n[[b]]\n\n:: Start [style]\n[chat Alice]\nAlice: Hi.\n[ending Done]\n"), "x")
	if err != nil {
		t.Fatal(err)
	}
	if got := st.Engine.(*ChatEngine).Check(false); len(got) != 0 || st.Passages["Look"] != nil {
		t.Errorf("%q", got)
	}
}

// Each day but the one that opens the story is a checkpoint, by its text
// or by that of a [checkpoint] beside it; others are still their own.
func TestChatDaysAreCheckpoints(t *testing.T) {
	st := chatOf(t, `:: Start
[chat Alice]
[wait 2s]
[day Monday]
Alice: One.
[day Tuesday]
Alice: Two.
[chat Alice]
[day Tuesday]
[day Wednesday]
[checkpoint The storm]
Alice: Three.
[checkpoint The gate]
[day Thursday]
Alice: Four.
[checkpoint The last choice]
Alice: Now?
[[Go|Out]]

:: Out
[ending Out]
`)
	turns := chatWalk(t, st, "", 0)
	want := []string{"[Monday]", "**Alice:** One.", "[Tuesday]", "**Alice:** Two.", "[Tuesday]", "[Wednesday]", "**Alice:** Three.",
		"[Thursday]", "**Alice:** Four.", "**Alice:** Now?"}
	if got := chatLines(turns); !slices.Equal(got, want) {
		t.Errorf("lines %q", got)
	}
	var labels []string
	first := map[string]string{"Tuesday": "[Tuesday]", "The storm": "[Wednesday]", "The gate": "[Thursday]", "The last choice": "**Alice:** Now?"}
	for _, turn := range turns {
		if turn.Mark == nil {
			continue
		}
		labels = append(labels, turn.Mark.Label)
		back, err := st.Engine.Step(turn.Mark.State, turn.Mark.ID, nil)
		if err != nil || len(back.Lines) == 0 || back.Lines[0] != first[turn.Mark.Label] || back.Mark == nil || back.Mark.ID != turn.Mark.ID {
			t.Errorf("back to %q: %+v, %v", turn.Mark.Label, back.Result, err)
		}
	}
	if !slices.Equal(labels, []string{"Tuesday", "The storm", "The gate", "The last choice"}) {
		t.Errorf("checkpoints %q", labels)
	}
}

// A choice that is a picture is shown before the choices, under what its
// button says.
func TestChatPictureChoices(t *testing.T) {
	st := chatOf(t, `:: Start
[chat Alice]
Alice: Pick a spot.
[[picture gate.png|Gate]]
[[picture path/oak tree.JPG|Oak]]
[[picture shed.png: Our shed^Our shed. It has a roof.|Shed]]
[[Neither|Out]]

:: Gate
Alice: The gate.
[[picture lamp.png|Out]]
[[Leave|Out]]

:: Oak
Alice: [picture other.png]
[ending Oak]

:: Shed
[ending Shed]

:: Out
[ending Out]
`)
	turns := chatWalk(t, st, "", 0, 0)
	first := turns[0]
	if want := []string{"**Alice:** Pick a spot.", "📷 1", "📷 2", "📷 Our shed"}; !slices.Equal(first.Lines, want) {
		t.Errorf("lines %q", first.Lines)
	}
	if p := first.Pictures; len(p) != 3 || p[1] != "gate.png" || p[2] != "path/oak tree.JPG" || p[3] != "shed.png" {
		t.Errorf("pictures %v", p)
	}
	for i, want := range []Link{{Text: "📷 1"}, {Text: "📷 2"}, {Text: "📷 Our shed", Reply: "Our shed. It has a roof."}, {Text: "Neither"}} {
		if c := first.Choices[i]; c.Text != want.Text || c.Said() != want.Said() {
			t.Errorf("choice %d: %q, said as %q", i, c.Text, c.Said())
		}
	}
	if next := turns[1]; !slices.Equal(next.Lines, []string{"**Alice:** The gate.", "📷"}) || next.Choices[0].Text != "📷" {
		t.Errorf("after: %q", next.Lines)
	}
	if turns = chatWalk(t, st, "", 1); len(turns[1].Pictures) != 1 {
		t.Errorf("the picture after a choice: %+v", turns[1].Result)
	}
	e := st.Engine.(*ChatEngine)
	e.Media = func(_, file string) string { return map[string]string{"shed.png": "gone"}[file] }
	if pics, _ := e.Assets(); !slices.Equal(pics, []string{"other.png", "gate.png", "path/oak tree.JPG", "shed.png", "lamp.png"}) {
		t.Errorf("files %q", pics)
	}
	if got := e.Check(false); len(got) != 1 || !strings.Contains(got[0], "shed.png: gone") {
		t.Errorf("check %q", got)
	}
}

// A voice message's words are its line, beside its clip; Twee's own
// <<img>> and <<audio>> are nothing in a chat story, as check says.
func TestChatFiles(t *testing.T) {
	st := chatOf(t, ":: Start\n[group Gate: Alice, Bob]\nBob: [picture gate.png: Look: there!]\n[voice far steps.mp3: I hear &amp; see]\nAlice: [voice mine.mp3]\n[ending Done]\n")
	turn, err := st.Engine.Step(nil, EngineStart, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(turn.Lines, []string{"**Bob:** Look: there!", "**Bob:** I hear & see", "**Alice:**"}) || turn.Pictures[0] != "gate.png" || turn.Audio[1] != "far steps.mp3" || turn.Audio[2] != "mine.mp3" ||
		turn.Without[1] != "" || turn.Without[2] != "**Alice:** [voice message]" {
		t.Errorf("lines %q, pictures %v, clips %v, without %v", turn.Lines, turn.Pictures, turn.Audio, turn.Without)
	}
	st = chatOf(t, ":: Start\n[chat Alice]\nAlice: Hi.<<img gate.png>>\n<<audio steps.mp3>>\n[ending Done]\n")
	if turn, err = st.Engine.Step(nil, EngineStart, nil); err != nil || !slices.Equal(turn.Lines, []string{"**Alice:** Hi."}) || len(turn.Pictures)+len(turn.Audio) > 0 {
		t.Errorf("lines %q, pictures %v, clips %v, %v", turn.Lines, turn.Pictures, turn.Audio, err)
	}
	problems := strings.Join(Check(st), "\n")
	for _, w := range []string{"write [picture gate.png]", "write [voice steps.mp3]"} {
		if strings.Count(problems, w) != 1 {
			t.Errorf("%q isn't in check once:\n%s", w, problems)
		}
	}
	// A voice message's words are to translate, its file is not.
	code, words := ChatCode("Bob: [voice steps.mp3: I can hear steps]")
	if other, _ := ChatCode("Bob: [voice steps.mp3: Schritte]"); !words || code != other || !strings.Contains(code, "steps.mp3") {
		t.Errorf("code %q, words %v", code, words)
	}
}

// A link that is a passage's only one is a button if it has words of its
// own, the reader's, and is followed at once if not; a line for "Me" is
// text, and check says what to write instead.
func TestChatOneReply(t *testing.T) {
	st := chatOf(t, ":: Start\n[chat Alice]\nAlice: Any luck?\n[[Found it.|Torch]]\n\n:: Torch\nAlice: Good.\n[[Tent]]\n\n:: Tent\nMe: Hm.\n[set key]\n[if key]\n[[Go in^I'm going in.|Two]]\n[else]\n[[Wait|Two]]\n[end if]\n\n:: Two\n[ending Done]\n")
	turns := chatWalk(t, st, "", 0, 0)
	if len(turns) != 3 || len(turns[0].Choices) != 1 || turns[0].Choices[0].Said() != "Found it." ||
		!slices.Equal(turns[1].Lines, []string{"**Alice:** Good.", "**Alice:** Me: Hm."}) || len(turns[1].Choices) != 1 || turns[1].Choices[0].Said() != "I'm going in." || !turns[2].End {
		t.Errorf("turns %+v", turns)
	}
	if n := len(st.Engine.Sites()); n != 2 {
		t.Errorf("%d places with a choice", n)
	}
	if got := Check(st); !slices.ContainsFunc(got, func(l string) bool {
		return strings.Contains(l, "\"Me\" is no one who can speak (1 time)") && strings.Contains(l, "You: Found it.")
	}) {
		t.Errorf("check %q", got)
	}
}

// A line of the reader's own, "You: …", is one button, tapped to go on to
// the next line: each its own, after which the passage's links are the
// choices they were. It carries over to another build of the story.
func TestChatYouLines(t *testing.T) {
	src := ":: Start\n[chat Alice]\nAlice: Awake?\nYou: Yes^Yes, I'm *up*.\nYou: [picture me.png: My tent]\nYou: [voice hum.mp3]\nYou:\nAlice: Good.\nYou: [location North gate]\n[[Look|Two]]\n[[Sleep|Two]]\n\n:: Two\nyou: Hm.\nYou: Bye\n[ending Done]\n"
	st := chatOf(t, src)
	turns := chatWalk(t, st, "", 0, 0, 0, 1, 0)
	var got []string
	for _, tn := range turns {
		s := strings.Join(tn.Lines, " / ")
		for i, c := range tn.Choices {
			s += " <" + c.Text + "=" + c.Said() + ">"
			if f := tn.Pictures[len(tn.Lines)-1]; i == 0 && f != "" {
				s += f
			}
		}
		got = append(got, strings.TrimSpace(s))
	}
	want := []string{"**Alice:** Awake? <Yes=Yes, I'm *up*.>", "📷 My tent <📷 My tent=📷 My tent>me.png", "**Alice:** Good. <📍 North gate=📍 North gate>",
		"<Look=Look> <Sleep=Sleep>", "**Alice:** you: Hm. <Bye=Bye>", ""}
	if !slices.Equal(got, want) || !turns[5].End {
		t.Errorf("turns %q", got)
	}
	if pics, _ := st.Engine.Assets(); !slices.Equal(pics, []string{"me.png"}) {
		t.Errorf("pictures %q", pics)
	}
	next := chatOf(t, strings.Replace(src, "Alice: Good.", "Alice: Very good.", 1))
	b, exact, _, err := next.Engine.Carry(turns[2].State)
	if err != nil || !exact {
		t.Fatalf("carried over: %v, %v", exact, err)
	}
	if tn, err := next.Engine.Step(b, EngineChoice(0), nil); err != nil || len(tn.Choices) != 2 {
		t.Errorf("after it %+v, %v", tn, err)
	}
	out := strings.Join(Check(st), "\n")
	for _, w := range []string{"You: [voice hum.mp3]: the reader can send words", "You:: the reader can send words", "\"you\" is no one who can speak"} {
		if !strings.Contains(out, w) {
			t.Errorf("check lacks %q: %s", w, out)
		}
	}
	// someone of that name speaks for themselves
	named := chatOf(t, ":: Start\n[group Friends: You, Alice]\nYou: Hi.\n[ending Done]\n")
	if tn := chatWalk(t, named, ""); len(tn) != 1 || !slices.Equal(tn[0].Lines, []string{"**You:** Hi."}) || !tn[0].End {
		t.Errorf("someone called You: %+v", tn)
	}
	out = strings.Join(Check(chatOf(t, ":: Start\n[chat Alice]\nYou: [wait 5s]\nYou: [picture me.gif]\nYou: [pictrue me.png]\nYou: [shrugs]\nYou: [profile Alice: Keeps bees]\nYou: [Alice left]\n[ending Done]\n")), "\n")
	if strings.Count(out, "the reader can send words") != 4 || strings.Count(out, "Did you mean [picture") != 1 || strings.Count(out, "\n") != 4 {
		t.Errorf("check: %s", out)
	}
	if l := Check(chatOf(t, ":: Start\n[chat Alice]\n[set pic to \"me.png\"]\nYou: [picture $pic]\n[ending Done]\n")); len(l) != 0 {
		t.Errorf("a picture in a variable: %q", l)
	}
}

// Run takes the steps Step does, though it saves none of them, and a story
// that never ends takes it no longer a step the more it has taken.
func TestChatRunSavesNothing(t *testing.T) {
	st := chatOf(t, ":: Start\n[chat Alice]\nAlice: $n\n[checkpoint Noon]\n[set n + 1]\n[ask pet Name?]\n[wait 5s]\nAlice: $pet\n[[Again|Start]]\n[[More|Start]]\n[[Stop|Two]]\n\n:: Two\n[ending Done $n]\n")
	e := st.Engine.(*ChatEngine)
	for seed := range uint64(20) {
		rng := rand.New(rand.NewPCG(seed, 1))
		got := e.Run(rng, 1000, nil)
		rng = rand.New(rand.NewPCG(seed, 1))
		s, err := e.start(rng.Uint64(), nil)
		if err != nil {
			t.Fatal(err)
		}
		state, err := s.save()
		var turn Turn
		for target := EngineStart; err == nil && !turn.End; {
			if turn, _, err = e.play(s, target, Answered(turn)); err == nil {
				state, target = turn.State, EngineGo
				if len(turn.Choices) > 0 {
					target = EngineChoice(rng.IntN(len(turn.Choices)))
				}
				s, err = e.load(state)
			}
		}
		if err != nil || got.Err != nil || got.End != turn.Place {
			t.Fatalf("seed %d: Run ends at %q (%v), its steps at %q (%v)", seed, got.End, got.Err, turn.Place, err)
		}
	}
	loop := chatOf(t, ":: Start\n[chat Alice]\nAlice: Hi.\n[[Again|Start]]\n[[More|Start]]\n").Engine.(*ChatEngine)
	var r RunResult
	run := func(n int) uint64 {
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		r = loop.Run(rand.New(rand.NewPCG(3, 1)), n, nil)
		runtime.ReadMemStats(&b)
		return b.TotalAlloc - a.TotalAlloc
	}
	if small, large := run(200), run(2000); !r.Stuck || large > 15*small {
		t.Errorf("stuck %v; bytes for 200 steps %d, for 2000 %d", r.Stuck, small, large)
	}
}
