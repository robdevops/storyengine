// Package typedtext plays a reply the player "types" one key at a time,
// as some chat games script it: the reply is a string in which '<' is a
// backspace and '~' sends the message. It turns that string into the
// text that is sent, and into the states a single chat message goes
// through on the way, so that the chat layer can show the player's
// drafts and their corrections.
//
// Drafts. Each run of '<' ends a draft: the draft is the text in the
// field when the run starts. What happens to it depends on the run:
//
//   - The run erases every word, or cuts back inside the first word
//     (which counts as that word erased whole): the draft is shown,
//     then shown struck through, and that message is left behind; the
//     next draft (or the sent text) starts a new message. A one-word
//     draft cut back but not erased is shown struck through the same
//     way, but its message is not left behind: it then becomes the
//     next draft (or the sent text).
//   - The run erases only some of it: the draft is shown, then edited
//     to a word-level correction of the draft by the text in the field
//     when the next run starts (or when the message is sent). Words
//     erased are struck, with the words typed in their place right
//     after them, even where an erased word is typed again further on;
//     a word erased in part counts as erased whole and replaced; only
//     words typed again the same in the same place stay plain.
//
// A run whose every erased word is typed again the same, in the same
// place, shows nothing. The last state of the last
// message is the sent text.
//
// The package is pure: it knows nothing of networks, pauses or bold
// prefixes. Its spans say what is plain, struck or newly typed, and
// the caller renders them.
package typedtext

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Backspace, Send and Wait are the control characters of a typed
// string. Wait is followed by one digit d, a pause of d times
// WaitUnit; only scripted strings (Scripted) use it.
const (
	Backspace = '<'
	Send      = '~'
	Wait      = '#'
)

// WaitUnit is one step of a scripted pause.
const WaitUnit = 50 * time.Millisecond

// Kind is how a span of a message state is shown.
type Kind int

const (
	// Plain text, shown as it is.
	Plain Kind = iota
	// Struck text, erased by the player: shown struck through.
	Struck
	// Inserted text, typed in place of struck text. It is shown plain,
	// right after the struck span it replaces; the kind lets a renderer
	// mark it too if it wants.
	Inserted
)

func (k Kind) String() string {
	switch k {
	case Plain:
		return "plain"
	case Struck:
		return "struck"
	case Inserted:
		return "inserted"
	}
	return "?"
}

// Span is a piece of a message state: one or more words of the same
// kind, with the spacing they had between them. Spans are shown with
// one space between them.
type Span struct {
	Kind Kind
	Text string
}

// State is one look of a message.
type State struct {
	// Spans is the text, in order. A draft that is all plain has one
	// span.
	Spans []Span
	// Draft is true for every state but the sent text.
	Draft bool
	// LeftBehind is set on the last state of a message whose draft was
	// erased whole: the message stays as it is (struck through) and the
	// next state starts a new message.
	LeftBehind bool
}

// Text renders the state with strike wrapping each struck span (nil
// leaves struck text as it is), spans joined by one space.
func (s State) Text(strike func(string) string) string {
	var b strings.Builder
	for i, sp := range s.Spans {
		if i > 0 {
			b.WriteByte(' ')
		}
		if sp.Kind == Struck && strike != nil {
			b.WriteString(strike(sp.Text))
		} else {
			b.WriteString(sp.Text)
		}
	}
	return b.String()
}

// Struck reports whether any span is struck.
func (s State) Struck() bool {
	for _, sp := range s.Spans {
		if sp.Kind == Struck {
			return true
		}
	}
	return false
}

// Typed is a typed string played out.
type Typed struct {
	// Final is the text sent: the field when '~' is typed, or at the
	// end of the string if it has no '~'.
	Final string
	// Sent is false when the string has no '~': Final is then the text
	// left in the field.
	Sent bool
	// States are the message states in order, the last being Final
	// (with Draft false). Drafts come before it; a state with
	// LeftBehind ends one message and the next state begins another.
	States []State
	// Drafts counts the delete runs that showed a draft.
	Drafts int
}

// Apply plays a typed reply: each '<' erases the last character typed
// (none when the field is empty), the first '~' sends, and anything
// after it is never typed. Every other character, '#' included, is
// typed as it is.
func Apply(text string) Typed {
	return apply(text, false, nil)
}

// apply is Apply; with scripted, "#d" is a wait of d units, appended to
// waits, and takes no place in the field.
func apply(text string, scripted bool, waits *[]time.Duration) Typed {
	var field []rune
	var runs []run // field text at each delete run's start and end
	inRun := false
	sent := false
	rs := []rune(text)
	for i := 0; i < len(rs); i++ {
		r := rs[i]
		if scripted && r == Wait && i+1 < len(rs) && isDigit(rs[i+1]) {
			*waits = append(*waits, time.Duration(rs[i+1]-'0')*WaitUnit)
			i++
			continue
		}
		if r == Send {
			sent = true
			break
		}
		if r == Backspace {
			if !inRun {
				runs = append(runs, run{draft: string(field)})
				inRun = true
			}
			if len(field) > 0 {
				field = field[:len(field)-1]
			}
			runs[len(runs)-1].cleared = len(words(string(field))) == 0
			runs[len(runs)-1].left = len(string(field))
			continue
		}
		inRun = false
		field = append(field, r)
	}
	t := Typed{Final: string(field), Sent: sent}
	// Each run's draft is compared with the next draft, or the sent
	// text after the last run.
	for i, ru := range runs {
		next := t.Final
		if i+1 < len(runs) {
			next = runs[i+1].draft
		}
		draft := words(ru.draft)
		if len(draft) == 0 {
			continue // nothing was in the field to erase
		}
		d := diff(ru.draft, next)
		if !ru.cleared && ru.left < draft[0].end && len(draft) == 1 {
			// A one-word draft fixed: shown struck alone, and the
			// same message then becomes the next text.
			t.Drafts++
			t.States = append(t.States,
				State{Spans: []Span{{Plain, join(ru.draft, draft)}}, Draft: true},
				State{Spans: []Span{{Struck, join(ru.draft, draft)}}, Draft: true})
			continue
		}
		if ru.cleared || ru.left < draft[0].end {
			// Erased whole, or cut back inside its first word: every
			// word of the draft is gone, so it is left behind.
			t.Drafts++
			t.States = append(t.States,
				State{Spans: []Span{{Plain, join(ru.draft, draft)}}, Draft: true},
				State{Spans: []Span{{Struck, join(ru.draft, draft)}}, Draft: true, LeftBehind: true})
			continue
		}
		if !d.Struck() {
			continue // erased and typed again the same
		}
		t.Drafts++
		t.States = append(t.States, State{Spans: []Span{{Plain, join(ru.draft, draft)}}, Draft: true}, d)
	}
	final := State{}
	if w := words(t.Final); len(w) > 0 {
		final.Spans = []Span{{Plain, join(t.Final, w)}}
	}
	t.States = append(t.States, final)
	return t
}

type run struct {
	draft   string // the field when the run starts
	cleared bool   // the run left no word in the field
	left    int    // the field's length in bytes when the run ends
}

func isDigit(r rune) bool { return r >= '0' && r <= '9' }

// word is a word's byte range in its string.
type word struct{ start, end int }

// words splits s at white space.
func words(s string) []word {
	var ws []word
	start := -1
	for i, r := range s {
		if unicode.IsSpace(r) {
			if start >= 0 {
				ws = append(ws, word{start, i})
				start = -1
			}
		} else if start < 0 {
			start = i
		}
	}
	if start >= 0 {
		ws = append(ws, word{start, len(s)})
	}
	return ws
}

// join is the text of ws in s, from the first word's start to the last
// word's end, with the spacing between them kept.
func join(s string, ws []word) string {
	if len(ws) == 0 {
		return ""
	}
	return s[ws[0].start:ws[len(ws)-1].end]
}

// diff is the draft-correction state of old edited into new, where new
// is what the player typed after erasing a tail of old: a word of old
// stays plain only if new has the same word at the same place (the
// same bytes at the same offset), which holds for the words before the
// cut and for words erased and typed again the same. Every other word
// of old is struck, and the words of new between the same plain words
// come right after it as inserted. No word is matched across places,
// so an erased word typed again further on is still struck.
func diff(oldS, newS string) State {
	a, b := words(oldS), words(newS)
	at := make(map[word]int, len(b)) // b's words by byte range
	for j, w := range b {
		at[w] = j
	}
	// twin is the index in b of a's word i kept in place, or -1.
	twin := func(i int) int {
		if j, ok := at[a[i]]; ok && oldS[a[i].start:a[i].end] == newS[b[j].start:b[j].end] {
			return j
		}
		return -1
	}
	var st State
	st.Draft = true
	add := func(k Kind, s string, ws []word) {
		if len(ws) == 0 {
			return
		}
		st.Spans = append(st.Spans, Span{k, join(s, ws)})
	}
	i, j := 0, 0
	for i < len(a) || j < len(b) {
		// A run of plain words.
		j0 := j
		for i < len(a) && j < len(b) && twin(i) == j {
			i++
			j++
		}
		add(Plain, newS, b[j0:j])
		// A hunk: old words up to the next kept one struck, then the
		// new words up to its twin.
		i0, j0 := i, j
		for i < len(a) && twin(i) < 0 {
			i++
		}
		j = len(b)
		if i < len(a) {
			j = twin(i)
		}
		add(Struck, oldS, a[i0:i])
		add(Inserted, newS, b[j0:j])
	}
	return st
}

// Step is one message of a scripted string: the waits before it, in
// order, and the message as typed.
type Step struct {
	Waits []time.Duration
	Typed
}

// Wait is the sum of the step's waits.
func (s Step) Wait() time.Duration {
	var d time.Duration
	for _, w := range s.Waits {
		d += w
	}
	return d
}

// Scripted plays a string the game types for the player by itself,
// unlike Apply's reply, which the player types: "#d" (one digit d) is a
// pause of d times WaitUnit and is not typed, and every '~' sends the
// field and typing carries on after it, so one string can send several
// messages. A '#' not followed by a digit is typed as it is. Text left
// after the last '~' comes as a last step with Sent false; a string
// that ends with '~' has no such step unless waits come after it.
func Scripted(text string) []Step {
	var steps []Step
	for {
		cut := strings.IndexRune(text, Send)
		seg := text
		if cut >= 0 {
			seg = text[:cut+utf8.RuneLen(Send)]
		}
		var waits []time.Duration
		t := apply(seg, true, &waits)
		if cut >= 0 || t.Final != "" || len(waits) > 0 {
			steps = append(steps, Step{Waits: waits, Typed: t})
		}
		if cut < 0 {
			return steps
		}
		text = text[cut+utf8.RuneLen(Send):]
	}
}
