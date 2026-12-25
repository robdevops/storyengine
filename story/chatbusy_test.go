package story

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// A [delay] of 30 seconds or more shows that whoever a private chat is
// with is busy, unless the story says otherwise or a status has just said it.
func TestChatBusy(t *testing.T) {
	for _, c := range []struct{ name, set, lang, body, wait, want string }{ // body's lines are parted by " / ", and WAIT is a [delay] of wait
		{"private", "", "", "[chat Alice] / Alice: Hi / WAIT", "30s", "[Alice is busy]"},
		{"nobody spoke yet", "", "", "[chat Alice] / WAIT", "2h", "[Alice is busy]"},
		{"the reader spoke last", "", "", "[chat Alice] / Alice: Hi / Me: Yo / WAIT", "2h", "[Alice is busy]"},
		{"short", "", "", "[chat Alice] / Alice: Hi / WAIT", "29s", ""},
		{"own only", "busy: own only", "", "[chat Alice] / Alice: Hi / WAIT", "2h", ""},
		{"every delay", "busy: every delay", "", "[chat Alice] / Alice: Hi / WAIT", "5s", "[Alice is busy]"},
		{"skipped", "skip delays: on", "", "[chat Alice] / Alice: Hi / WAIT", "2h", "[Alice is busy]"},
		{"after a status", "", "", "[chat Alice] / Alice: Hi / [Alice is offline] / WAIT", "2h", "[Alice is offline]"},
		{"spoke since", "", "", "[chat Alice] / [Alice is offline] / Alice: Hi / WAIT", "2h", "[Alice is busy]"},
		{"a second delay", "", "", "[chat Alice] / Alice: Hi / [Alice is out 1s] / WAIT", "2h", ""},
		{"group", "", "", "[group Team: Alice, Bob] / Alice: Hi / Bob: Hi / WAIT", "2h", ""},
		{"group, left", "", "", "[group Team: Alice, Bob] / Bob: Bye / [Bob left] / WAIT", "2h", "[Bob left]"},
		{"group, every delay", "busy: every delay", "", "[group Team: Alice, Bob] / Bob: Hi / WAIT", "2h", ""},
		{"back in private", "", "", "[group Team: Alice, Bob] / Bob: Hi / [chat Alice] / WAIT", "2h", "[Alice is busy]"},
		{"a link", "", "", "[chat Alice] / Alice: Hi / [[delay 25m|Two]]", "", "[Alice is busy]"},
		{"German", "", "de", "[chat Alice] / Alice: Hi / WAIT", "2h", "[Alice ist beschäftigt]"},
		{"a language with no words", "", "xx", "[chat Alice] / Alice: Hi / WAIT", "2h", ""},
	} {
		st, err := Parse(strings.NewReader(":: StorySettings\nformat: chat\n"+c.set+"\n\n:: Start\n"+strings.NewReplacer(" / ", "\n", "WAIT", "[delay "+c.wait+"]").Replace(c.body)+"\n\n:: Two\n[ending Done]\n"), "x")
		if err != nil {
			t.Fatal(err)
		}
		e := st.Engine.(*ChatEngine)
		e.Lang = c.lang
		turn, err := e.Step(nil, EngineStart, nil)
		if err == nil && turn.Delay == time.Second { // past the first wait
			turn, err = e.Step(turn.State, EngineGo, nil)
		}
		if err != nil || turn.Delay == 0 {
			t.Fatalf("%s: %+v, %v", c.name, turn, err)
		}
		got := ""
		if n := len(turn.Lines); n > 0 && strings.HasPrefix(turn.Lines[n-1], "[") {
			got = turn.Lines[n-1]
		}
		if got != c.want {
			t.Errorf("%s: the delay shows %q, want %q", c.name, got, c.want)
		}
	}
	// Every language's words have the place for the name, and both lines.
	var bad []string
	for code, w := range chatBusy {
		if strings.Count(w, "X") != 1 || strings.Count(chatWaiting[code], "X") != 1 {
			bad = append(bad, code)
		}
	}
	if len(chatWaiting) != len(chatBusy) {
		t.Errorf("%d languages have a reminder, %d a busy line", len(chatWaiting), len(chatBusy))
	}
	if slices.Sort(bad); bad != nil {
		t.Errorf("no one place for the name in %v", bad)
	}
}
