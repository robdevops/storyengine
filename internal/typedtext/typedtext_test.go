package typedtext

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// show renders states one per line: "D:" for a draft, "S:" for the
// sent text, struck text in ~tildes~, and "|" after a message left
// behind.
func show(states []State) string {
	var lines []string
	for _, s := range states {
		p := "S: "
		if s.Draft {
			p = "D: "
		}
		l := p + s.Text(func(t string) string { return "~" + t + "~" })
		if s.LeftBehind {
			l += " |"
		}
		lines = append(lines, l)
	}
	return strings.Join(lines, "\n")
}

func bs(n int) string { return strings.Repeat("<", n) }

func TestApply(t *testing.T) {
	for _, c := range []struct {
		name, in, final string
		states          []string
		drafts          int
	}{
		{name: "no edits", in: "Alice waves~", final: "Alice waves",
			states: []string{"S: Alice waves"}},
		// The owner's three shapes, with invented words.
		{name: "whole draft erased", in: "bob likes tea" + bs(13) + "sounds fine~", final: "sounds fine",
			states: []string{"D: bob likes tea", "D: ~bob likes tea~ |", "S: sounds fine"}, drafts: 1},
		{name: "last word replaced", in: "Alice likes tea" + bs(3) + "cake~", final: "Alice likes cake",
			states: []string{"D: Alice likes tea", "D: Alice likes ~tea~ cake", "S: Alice likes cake"}, drafts: 1},
		{name: "part of a word erased", in: "Bob would bake bread" + bs(9) + "ike bread~", final: "Bob would bike bread",
			states: []string{"D: Bob would bake bread", "D: Bob would ~bake~ bike bread", "S: Bob would bike bread"}, drafts: 1},
		{name: "identical retype shows nothing", in: "Alice sings" + bs(2) + "gs~", final: "Alice sings",
			states: []string{"S: Alice sings"}},
		{name: "one-letter typo shown", in: "hi Bpb" + bs(2) + "ob~", final: "hi Bob",
			states: []string{"D: hi Bpb", "D: hi ~Bpb~ Bob", "S: hi Bob"}, drafts: 1},
		{name: "tail erased, nothing typed", in: "Alice runs fast" + bs(5) + "~", final: "Alice runs",
			states: []string{"D: Alice runs fast", "D: Alice runs ~fast~", "S: Alice runs"}, drafts: 1},
		// An erased word typed again further on is still struck.
		{name: "erased word typed again later", in: "Bob naps" + bs(4) + "often naps~", final: "Bob often naps",
			states: []string{"D: Bob naps", "D: Bob ~naps~ often naps", "S: Bob often naps"}, drafts: 1},
		{name: "two erased words typed again later", in: "A my best" + bs(7) + "one of my best pals~", final: "A one of my best pals",
			states: []string{"D: A my best", "D: A ~my best~ one of my best pals", "S: A one of my best pals"}, drafts: 1},
		{name: "erased word typed again in the middle", in: "A like" + bs(4) + "seems like B~", final: "A seems like B",
			states: []string{"D: A like", "D: A ~like~ seems like B", "S: A seems like B"}, drafts: 1},
		{name: "erased word and space typed again later", in: "Bob is kind " + bs(5) + "a kind man~", final: "Bob is a kind man",
			states: []string{"D: Bob is kind", "D: Bob is ~kind~ a kind man", "S: Bob is a kind man"}, drafts: 1},
		{name: "word after a fixed one kept in place", in: "Bob saw tea" + bs(6) + "ew tea~", final: "Bob sew tea",
			states: []string{"D: Bob saw tea", "D: Bob ~saw~ sew tea", "S: Bob sew tea"}, drafts: 1},
		{name: "erased to white space counts as whole", in: " Bob" + bs(3) + "Alice~", final: " Alice",
			states: []string{"D: Bob", "D: ~Bob~ |", "S: Alice"}, drafts: 1},
		{name: "cut inside the first word leaves it behind", in: "Bob dog" + bs(6) + " Alice~", final: "B Alice",
			states: []string{"D: Bob dog", "D: ~Bob dog~ |", "S: B Alice"}, drafts: 1},
		{name: "cut inside the first word, then a partial fix", in: "Bobby naps" + bs(8) + "b runs" + bs(4) + "reads~", final: "Bob reads",
			states: []string{"D: Bobby naps", "D: ~Bobby naps~ |", "D: Bob runs", "D: Bob ~runs~ reads", "S: Bob reads"}, drafts: 2},
		{name: "words erased back to a space", in: "Bob " + bs(4) + "  " + bs(1) + "Alice~", final: " Alice",
			states: []string{"D: Bob", "D: ~Bob~ |", "S: Alice"}, drafts: 1},
		{name: "two words struck, one typed", in: "Alice and Bob dance" + bs(13) + "sings~", final: "Alice sings",
			states: []string{"D: Alice and Bob dance", "D: Alice ~and Bob dance~ sings", "S: Alice sings"}, drafts: 1},
		{name: "two partial runs", in: "Alice met Bob" + bs(3) + "Carol at noon" + bs(4) + "dusk~", final: "Alice met Carol at dusk",
			states: []string{
				"D: Alice met Bob", "D: Alice met ~Bob~ Carol at noon",
				"D: Alice met Carol at noon", "D: Alice met Carol at ~noon~ dusk",
				"S: Alice met Carol at dusk"}, drafts: 2},
		{name: "whole erase then partial", in: "no" + bs(2) + "yes Bob" + bs(3) + "Alice~", final: "yes Alice",
			states: []string{"D: no", "D: ~no~ |", "D: yes Bob", "D: yes ~Bob~ Alice", "S: yes Alice"}, drafts: 2},
		{name: "partial then whole erase", in: "Bob sat" + bs(3) + "ran" + bs(7) + "Alice ran~", final: "Alice ran",
			states: []string{"D: Bob sat", "D: Bob ~sat~ ran", "D: Bob ran", "D: ~Bob ran~ |", "S: Alice ran"}, drafts: 2},
		{name: "two whole erases", in: "a" + bs(1) + "b" + bs(1) + "c~", final: "c",
			states: []string{"D: a", "D: ~a~ |", "D: b", "D: ~b~ |", "S: c"}, drafts: 2},
		{name: "run at the start erases nothing", in: bs(3) + "Bob~", final: "Bob",
			states: []string{"S: Bob"}},
		{name: "more backspaces than text", in: "Bob" + bs(9) + "Alice~", final: "Alice",
			states: []string{"D: Bob", "D: ~Bob~ |", "S: Alice"}, drafts: 1},
		{name: "run at the end erases everything", in: "Alice" + bs(5) + "~", final: "",
			states: []string{"D: Alice", "D: ~Alice~ |", "S: "}, drafts: 1},
		{name: "text after send never typed", in: "hi Bob~ and more<<", final: "hi Bob",
			states: []string{"S: hi Bob"}},
		{name: "no send", in: "hi Alx" + bs(1) + "ice", final: "hi Alice",
			states: []string{"D: hi Alx", "D: hi ~Alx~ Alice", "S: hi Alice"}, drafts: 1},
		{name: "hash typed in replies", in: "#1 Bob~", final: "#1 Bob",
			states: []string{"S: #1 Bob"}},
		{name: "unicode erased by character", in: "Zoë café" + bs(2) + "fe~", final: "Zoë cafe",
			states: []string{"D: Zoë café", "D: Zoë ~café~ cafe", "S: Zoë cafe"}, drafts: 1},
		{name: "emoji erased whole", in: "Bob 🙂" + bs(1) + "🙁~", final: "Bob 🙁",
			states: []string{"D: Bob 🙂", "D: Bob ~🙂~ 🙁", "S: Bob 🙁"}, drafts: 1},
		{name: "inner spacing kept", in: "Alice  sees Bob" + bs(3) + "Carol~", final: "Alice  sees Carol",
			states: []string{"D: Alice  sees Bob", "D: Alice  sees ~Bob~ Carol", "S: Alice  sees Carol"}, drafts: 1},
		{name: "one-word draft fixed stays one message", in: "Alicx" + bs(1) + "e~", final: "Alice",
			states: []string{"D: Alicx", "D: ~Alicx~", "S: Alice"}, drafts: 1},
		{name: "one-word draft fixed, then more words", in: "Bbo" + bs(2) + "ob naps~", final: "Bob naps",
			states: []string{"D: Bbo", "D: ~Bbo~", "S: Bob naps"}, drafts: 1},
		{name: "one-word draft erased whole is left behind", in: "Bob" + bs(3) + "Alice~", final: "Alice",
			states: []string{"D: Bob", "D: ~Bob~ |", "S: Alice"}, drafts: 1},
		{name: "first word cut by one letter", in: "Bob naps" + bs(6) + "naps~", final: "Bonaps",
			states: []string{"D: Bob naps", "D: ~Bob naps~ |", "S: Bonaps"}, drafts: 1},
		{name: "white space only erased", in: "Bob " + bs(1) + "!~", final: "Bob!",
			states: []string{"D: Bob", "D: ~Bob~ Bob!", "S: Bob!"}, drafts: 1},
		{name: "spaces draft shows nothing", in: "  " + bs(2) + "Bob~", final: "Bob",
			states: []string{"S: Bob"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := Apply(c.in)
			if got.Final != c.final {
				t.Errorf("Final = %q, want %q", got.Final, c.final)
			}
			if want := strings.Contains(c.in, "~"); got.Sent != want {
				t.Errorf("Sent = %v, want %v", got.Sent, want)
			}
			if s, w := show(got.States), strings.Join(c.states, "\n"); s != w {
				t.Errorf("states:\n%s\nwant:\n%s", s, w)
			}
			if got.Drafts != c.drafts {
				t.Errorf("Drafts = %d, want %d", got.Drafts, c.drafts)
			}
			last := got.States[len(got.States)-1]
			if last.Draft || last.LeftBehind || last.Struck() || last.Text(nil) != strings.TrimSpace(got.Final) {
				t.Errorf("last state %+v is not the sent text", last)
			}
		})
	}
}

// TestSpans: struck and inserted words come as their own spans, so a
// network can render them.
func TestSpans(t *testing.T) {
	got := Apply("Alice likes tea" + bs(3) + "cake~").States[1].Spans
	want := []Span{{Plain, "Alice likes"}, {Struck, "tea"}, {Inserted, "cake"}}
	if !slices.Equal(got, want) {
		t.Errorf("spans = %v, want %v", got, want)
	}
}

// TestDiff: a diff strikes whole words and keeps only words found in
// both at the same place.
func TestDiff(t *testing.T) {
	for _, c := range []struct{ old, new, want string }{
		{"a b c", "a b c", "a b c"},
		{"a b c", "a x c", "a ~b~ x c"},
		{"a b c", "a c", "a ~b c~ c"},
		{"a c", "a b c", "a ~c~ b c"},
		{"a b a", "a b c a", "a b ~a~ c a"},
		{"a b c", "a c b", "a ~b c~ c b"},
		{"a b", "a b c", "a b c"},
		{"x y", "p q", "~x y~ p q"},
		{"a b c d", "a x c y", "a ~b~ x c ~d~ y"},
		{"", "a", "a"},
	} {
		if got := diff(c.old, c.new).Text(func(s string) string { return "~" + s + "~" }); got != c.want {
			t.Errorf("diff(%q, %q) = %q, want %q", c.old, c.new, got, c.want)
		}
	}
}

func TestScripted(t *testing.T) {
	ms := func(ns ...int) []time.Duration {
		var ds []time.Duration
		for _, n := range ns {
			ds = append(ds, time.Duration(n)*time.Millisecond)
		}
		return ds
	}
	for _, c := range []struct {
		name  string
		in    string
		final []string
		sent  []bool
		waits [][]time.Duration
	}{
		{name: "waits stripped", in: "Al#3ice#9~", final: []string{"Alice"}, sent: []bool{true},
			waits: [][]time.Duration{ms(150, 450)}},
		{name: "no waits", in: "Bob~", final: []string{"Bob"}, sent: []bool{true}, waits: [][]time.Duration{nil}},
		{name: "zero wait", in: "#0Bob~", final: []string{"Bob"}, sent: []bool{true}, waits: [][]time.Duration{ms(0)}},
		{name: "several sends", in: "#2hi~#5Bob<<<Alice~", final: []string{"hi", "Alice"}, sent: []bool{true, true},
			waits: [][]time.Duration{ms(100), ms(250)}},
		{name: "text left unsent", in: "hi~#1Bob", final: []string{"hi", "Bob"}, sent: []bool{true, false},
			waits: [][]time.Duration{nil, ms(50)}},
		{name: "trailing wait", in: "hi~#4", final: []string{"hi", ""}, sent: []bool{true, false},
			waits: [][]time.Duration{nil, ms(200)}},
		{name: "hash without digit typed", in: "a#b#~", final: []string{"a#b#"}, sent: []bool{true},
			waits: [][]time.Duration{nil}},
		{name: "empty", in: "", final: nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			steps := Scripted(c.in)
			if len(steps) != len(c.final) {
				t.Fatalf("%d steps, want %d: %+v", len(steps), len(c.final), steps)
			}
			for i, s := range steps {
				if s.Final != c.final[i] || s.Sent != c.sent[i] || !slices.Equal(s.Waits, c.waits[i]) {
					t.Errorf("step %d = %q sent %v waits %v; want %q %v %v",
						i, s.Final, s.Sent, s.Waits, c.final[i], c.sent[i], c.waits[i])
				}
			}
		})
	}
	if w := Scripted("#3a#4~")[0].Wait(); w != 350*time.Millisecond {
		t.Errorf("Wait() = %v", w)
	}
	// Drafts in a scripted string are played as in Apply.
	s := Scripted("Bob#2<<<#1Alice~")[0]
	if got := show(s.States); got != "D: Bob\nD: ~Bob~ |\nS: Alice" {
		t.Errorf("scripted drafts:\n%s", got)
	}
}
