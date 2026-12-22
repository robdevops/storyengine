package chatvm

import (
	"sort"
	"strconv"
	"strings"

	"github.com/robdevops/storyengine/internal/clrvm"
	"github.com/robdevops/storyengine/internal/typedtext"
)

// Event is something a chapter shows or does, at a time on its clock.
// As a string (String), it is its kind and its fields joined by tabs,
// the reference driver's event format, text raw:
//
//	them T, you T, <note> T   a line (Role says whose; see Game.Kind)
//	draft D, strike P S N Q, wipe D   the player's reply as typed
//	waits k:ms,k:ms,...       the partner's pauses, k a pause kind
//	pause ms                  a wait of the chapter's own
//	choice A B C n            the three choices and the answer, 1 to 3
//	status T, remember        notes shown in the window
//	flag K i:<int>|s:<text>   a saved value set
//	end N 1|0                 the chapter's end, with its flag
//
// and any event a caller notes itself (Machine.Note).
type Event struct {
	// T is the time, in ms, on the chapter's clock.
	T int64
	// Kind and Fields are the event.
	Kind   string
	Fields []string
	// Role is whose line it is, for a line; RoleNone for any other.
	Role Role
	// Typed is the reply played out, for the player's line the writer
	// posts after its drafts, by the same rule as its draft, strike and
	// wipe events (whose states it shows); nil for any other.
	Typed *typedtext.Typed
	// Spans are the pauses of a waits event, in order.
	Spans []Span
	// Site is where a choice's Wait was started, as Suspended's.
	Site clrvm.Caller
}

// Span is one of the partner's pauses.
type Span struct {
	// Kind is the pause kind's value, and Name its name lowercased.
	Kind int32
	Name string
	Ms   int64
}

// String is the event as the reference driver writes it.
func (e Event) String() string {
	if len(e.Fields) == 0 {
		return e.Kind
	}
	return e.Kind + "\t" + strings.Join(e.Fields, "\t")
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// Pref is a saved value: an int, or a string if IsString.
type Pref struct {
	Int      int32
	String   string
	IsString bool
}

// Text is the value as a flag event writes it: "i:" and the int, or
// "s:" and the string.
func (p Pref) Text() string {
	if p.IsString {
		return "s:" + p.String
	}
	return "i:" + strconv.Itoa(int(p.Int))
}

// Prefs are saved values by key, PlayerPrefs as the game keeps them.
type Prefs map[string]Pref

// Clone is a copy of p.
func (p Prefs) Clone() Prefs {
	c := make(Prefs, len(p))
	for k, v := range p {
		c[k] = v
	}
	return c
}

// Items are p's keys and values, by key in byte order, each key then
// its value's Text: the order the reference driver hashes them in.
func (p Prefs) Items() []string {
	keys := make([]string, 0, len(p))
	for k := range p {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]string, 0, 2*len(keys))
	for _, k := range keys {
		out = append(out, k, p[k].Text())
	}
	return out
}
