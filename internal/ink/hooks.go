package ink

import (
	"strings"
	"time"
)

// This file holds the types shared by the compiler, the host model and
// the oracle: a line as the compiler sees it, the host's reading of it,
// and the hooks that add host behaviour (a clock, clamps) to the output.

// Piece is one part of a line: literal Text, or an Expr whose value is
// printed there (Twee expression text for the compiler, an opaque key for
// the oracle). Exactly one of the two is set.
type Piece struct {
	Text, Expr string
}

// Line is one output line with glue resolved. AfterChoice marks the first
// message line of a choice's body; InLabel marks a choice label.
type Line struct {
	Pieces      []Piece
	AfterChoice bool
	InLabel     bool
}

// Static returns the line's text when every piece is literal text, and
// false when any piece is an expression.
func (l Line) Static() (string, bool) {
	var sb strings.Builder
	for _, p := range l.Pieces {
		if p.Expr != "" {
			return "", false
		}
		sb.WriteString(p.Text)
	}
	return sb.String(), true
}

// Kind is what the host makes of a line.
type Kind int

// The line kinds.
const (
	Message Kind = iota // text posted by a speaker or as narration
	Picture             // a picture, Asset naming it
	Audio               // a voice clip, Asset naming it
	Wait                // a pause, Wait long, with an optional status
	Clock               // sets the host clock, to Clock seconds after midnight
	Typing              // a typing pause, Typing long
	Cue                 // a host cue (music) that posts nothing
	Drop                // a line left out, such as an unresolved picture
)

var lineKindNames = [...]string{
	Message: "message",
	Picture: "picture",
	Audio:   "audio",
	Wait:    "wait",
	Clock:   "clock",
	Typing:  "typing",
	Cue:     "cue",
	Drop:    "drop",
}

func (k Kind) String() string {
	if k >= 0 && int(k) < len(lineKindNames) {
		return lineKindNames[k]
	}
	return "kind?"
}

// Class is the host's reading of one line.
type Class struct {
	Kind Kind
	// Texter and Player say who speaks; neither means narration.
	Texter, Player bool
	// Tag is the speaker's display name, for the texter.
	Tag string
	// Pieces is the text to post, with the speaker prefix and directive
	// head taken off; for a picture or clip, its caption.
	Pieces []Piece
	// Asset names a picture or clip; a composite picture is "A + B".
	Asset string
	// Wait is a wait's length, and Status the index (from 1) of its
	// status word, 0 for none; Busy is the text posted for that status.
	Wait   time.Duration
	Status int
	Busy   string
	// Typing is a typing pause's length.
	Typing time.Duration
	// Clock is the time a clock line sets, in seconds after midnight.
	Clock int
}

// Host classifies the lines of a story and its choice labels.
type Host interface {
	// Classify reads one line.
	Classify(Line) Class
	// Label gives the button text for a choice label, and whether it is
	// a picture choice.
	Label(string) (string, bool /*picture*/)
}

// Hooks give the Twee the compiler adds for host behaviour. Each returns
// Twee text to insert, or "" for nothing.
type Hooks interface {
	// AfterLine follows a posted line of the given class, chars long.
	AfterLine(Class, int) string
	// AfterWait follows a wait of the given length.
	AfterWait(time.Duration) string
	// AtClock is a clock line setting the given seconds after midnight.
	AtClock(int) string
	// Clamp keeps the named global within its bounds.
	Clamp(global string) string
	// Init goes in the story's initialisation.
	Init() string
}

// NoHooks adds nothing.
var NoHooks Hooks = noHooks{}

type noHooks struct{}

func (noHooks) AfterLine(Class, int) string    { return "" }
func (noHooks) AfterWait(time.Duration) string { return "" }
func (noHooks) AtClock(int) string             { return "" }
func (noHooks) Clamp(string) string            { return "" }
func (noHooks) Init() string                   { return "" }
