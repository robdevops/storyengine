package story

import (
	"strings"
	"time"
)

// Span is part of a line's authored wait (Result's Waits): so long with
// "typing…" shown, or idle.
type Span struct {
	D      time.Duration
	Typing bool `json:",omitempty"`
}

// SpansWait is the whole of spans' wait, and how much of its end shows
// "typing…": from the start of its first typing span on, as a chat's
// typing shows until the line comes.
func SpansWait(spans []Span) (wait, typing time.Duration) {
	seen := false
	for _, sp := range spans {
		d := max(sp.D, 0)
		wait += d
		if sp.Typing {
			seen = true
		}
		if seen {
			typing += d
		}
	}
	return wait, typing
}

// Draft is a line that posts a message or edits one posted before it
// (Result's Drafts): the message's first line posts it, each later one
// with the same Message edits it in place, until one is Sent or Left.
type Draft struct {
	// Message names the message within the play: lines with the same
	// Message edit the same post, till it is done.
	Message string
	// Prefix is shown in bold before the text, with a colon, such as
	// "Draft" or, once sent, the sender's name; "" for none.
	Prefix string `json:",omitempty"`
	// Spans are the text, in order.
	Spans []TextSpan
	// Sent is the message as sent: its last state. Left is a draft left
	// behind as it is, such as one wholly struck out: its last state
	// too, its next draft a message of its own.
	Sent bool `json:",omitempty"`
	Left bool `json:",omitempty"`
}

// Done is whether d is its message's last state.
func (d Draft) Done() bool { return d.Sent || d.Left }

// SpanKind is how a TextSpan of a Draft shows.
type SpanKind int

const (
	SpanPlain    SpanKind = iota // as typed
	SpanStruck                   // typed, then erased: struck through
	SpanInserted                 // typed in place of a struck span, right after it
)

// TextSpan is part of a Draft's text.
type TextSpan struct {
	Kind SpanKind `json:",omitempty"`
	Text string
}

// Text is d's text as it reads once its struck spans are gone.
func (d Draft) Text() string {
	var b strings.Builder
	for _, sp := range d.Spans {
		if sp.Kind != SpanStruck {
			b.WriteString(sp.Text)
		}
	}
	return b.String()
}
