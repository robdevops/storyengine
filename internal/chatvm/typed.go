package chatvm

import (
	"errors"
	"strings"

	"github.com/robdevops/storyengine/internal/typedtext"
)

// ErrTyped is a reply string that the game's own typing loop would fail
// on: a '<' with nothing left to erase, a reply with no '~', or, in a
// scripted string, a '#' with no digit after it.
var ErrTyped = errors.New("a typed reply the game can't type")

// replySteps are the events of the reply text the player types, in
// order, each its kind and fields: "draft" D, the field's text when a
// run of '<' starts, a new message if none is open, else an edit of
// it; "strike" P S N Q, the edit of the draft D whose run left text, by
// the text N it became (at the next run's start, or when sent): the
// words P before and Q after kept, the words S of D erased and the
// words N typed in their place (words as split at each space, so
// spacing is kept), or, for a draft of one word that a run cuts into
// and leaves some of, that word struck alone in the same message: P its
// leading spaces, S the rest, N and Q empty; "wipe" D, a draft erased
// whole, or of more words cut into its first word, left behind struck
// through; and last "you" F, the text sent. Text after the first '~'
// is never typed. This is the reference driver's rule, which the hashes
// compare; typedtext says how the states are shown.
func replySteps(text string) ([][]string, error) {
	var steps [][]string
	var field []rune
	pending, hasPending := "", false
	rs := []rune(text)
	sent := false
	for i := 0; i < len(rs); {
		r := rs[i]
		if r == typedtext.Send {
			sent = true
			break
		}
		if r != typedtext.Backspace {
			field = append(field, r)
			i++
			continue
		}
		d := string(field)
		if hasPending {
			steps = appendStrike(steps, pending, d)
		}
		steps = append(steps, []string{"draft", d})
		for i < len(rs) && rs[i] == typedtext.Backspace {
			if len(field) == 0 {
				return nil, ErrTyped
			}
			field = field[:len(field)-1]
			i++
		}
		switch cut := len(field) < firstWordEnd([]rune(d)); {
		case cut && len(field) > 0 && words(d) == 1:
			lead := d[:len(d)-len(strings.TrimLeft(d, " "))]
			steps = append(steps, []string{"strike", lead, d[len(lead):], "", ""})
			hasPending = false
		case cut || len(field) == 0:
			steps = append(steps, []string{"wipe", d})
			hasPending = false
		default:
			pending, hasPending = d, true
		}
	}
	if !sent {
		return nil, ErrTyped
	}
	if hasPending {
		steps = appendStrike(steps, pending, string(field))
	}
	return append(steps, []string{"you", string(field)}), nil
}

// firstWordEnd is where the first word of d ends (words split at
// spaces), or 0 if d has none: a run of '<' that cuts into it counts as
// the whole draft erased.
func firstWordEnd(d []rune) int {
	i := 0
	for i < len(d) && d[i] == ' ' {
		i++
	}
	if i == len(d) {
		return 0
	}
	for i < len(d) && d[i] != ' ' {
		i++
	}
	return i
}

// words is how many words d has, split at spaces.
func words(d string) int {
	n := 0
	for _, w := range strings.Split(d, " ") {
		if w != "" {
			n++
		}
	}
	return n
}

// appendStrike adds the strike of draft d by n, if a word of d is
// erased.
func appendStrike(steps [][]string, d, n string) [][]string {
	if s := strike(d, n); s != nil {
		steps = append(steps, append([]string{"strike"}, s...))
	}
	return steps
}

// strike is the edit of draft d by text n: the words both start with
// (p), those both end with after them (q), and between them the words
// of d erased and of n typed; nil if no word of d is erased. Words are
// the pieces between single spaces, empty ones included.
func strike(d, n string) []string {
	a, b := strings.Split(d, " "), strings.Split(n, " ")
	p := 0
	for p < len(a) && p < len(b) && a[p] == b[p] {
		p++
	}
	q := 0
	for q < len(a)-p && q < len(b)-p && a[len(a)-1-q] == b[len(b)-1-q] {
		q++
	}
	if len(a)-p-q == 0 {
		return nil
	}
	j := func(x []string) string { return strings.Join(x, " ") }
	return []string{j(a[:p]), j(a[p : len(a)-q]), j(b[p : len(b)-q]), j(a[len(a)-q:])}
}

// checkScripted is ErrTyped if the game's scripted typing would fail on
// text: a '#' not followed by a digit, or a '<' with nothing to erase.
func checkScripted(text string) error {
	rs := []rune(text)
	n := 0
	for i := 0; i < len(rs); i++ {
		switch rs[i] {
		case typedtext.Send:
			n = 0
		case typedtext.Wait:
			i++
			if i >= len(rs) || rs[i] < '0' || rs[i] > '9' {
				return ErrTyped
			}
		case typedtext.Backspace:
			if n == 0 {
				return ErrTyped
			}
			n--
		default:
			n++
		}
	}
	return nil
}

// typedOf is the reply of steps (replySteps') played out as message
// states, so that the player's line shows by the same rule its events
// follow: each draft D a state of D; each strike P S N Q the draft
// edited, S struck and N inserted, shown as the reference driver
// renders it (the spaces at S's ends outside the strike); each wipe D
// the draft struck whole and left behind; and last the text sent.
func typedOf(steps [][]string) typedtext.Typed {
	var t typedtext.Typed
	for _, s := range steps {
		switch s[0] {
		case "draft":
			t.Drafts++
			t.States = append(t.States, typedtext.State{Spans: []typedtext.Span{{Kind: typedtext.Plain, Text: s[1]}}, Draft: true})
		case "strike":
			t.States = append(t.States, typedtext.State{Spans: strikeSpans(s[1], s[2], s[3], s[4]), Draft: true})
		case "wipe":
			t.States = append(t.States, typedtext.State{Spans: strikeSpans("", s[1], "", ""), Draft: true, LeftBehind: true})
		case "you":
			t.Final, t.Sent = s[1], true
			final := typedtext.State{}
			if s[1] != "" {
				final.Spans = []typedtext.Span{{Kind: typedtext.Plain, Text: s[1]}}
			}
			t.States = append(t.States, final)
		}
	}
	return t
}

// strikeSpans are the spans of a strike P S N Q whose Text, with spans
// joined by one space, is the reference driver's rendering: the
// non-empty pieces of P, S, N and Q joined by one space, S struck but
// for the spaces at its ends. Those spaces join the span before or
// after the struck one, which, all spaces, keeps the text the same.
func strikeSpans(p, s, n, q string) []typedtext.Span {
	core := strings.Trim(s, " ")
	if core == "" {
		var out []typedtext.Span
		for _, x := range []string{p, s, n, q} {
			if x != "" {
				out = append(out, typedtext.Span{Kind: typedtext.Plain, Text: x})
			}
		}
		return out
	}
	i := strings.Index(s, core)
	lead, trail := s[:i], s[i+len(core):]
	var out []typedtext.Span
	if p != "" {
		out = append(out, typedtext.Span{Kind: typedtext.Plain, Text: p + lead})
	} else if lead != "" {
		out = append(out, typedtext.Span{Kind: typedtext.Plain, Text: lead[1:]})
	}
	out = append(out, typedtext.Span{Kind: typedtext.Struck, Text: core})
	var after []typedtext.Span
	if n != "" {
		after = append(after, typedtext.Span{Kind: typedtext.Inserted, Text: n})
	}
	if q != "" {
		after = append(after, typedtext.Span{Kind: typedtext.Plain, Text: q})
	}
	if len(after) > 0 {
		after[0].Text = trail + after[0].Text
	} else if trail != "" {
		after = append(after, typedtext.Span{Kind: typedtext.Plain, Text: trail[1:]})
	}
	return append(out, after...)
}
