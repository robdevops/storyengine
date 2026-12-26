package story

import (
	"maps"
	"math/rand/v2"
	"strconv"
	"strings"
)

// Engine plays a story that is interpreted while it is played. It keeps
// no per-play state: each play holds its State, opaque bytes that Step
// returns and is given again. An Engine can keep a memory cache keyed by
// State.
type Engine interface {
	// Step plays on from state along target and returns what to post:
	//   EngineStart (state nil): a new play; vars hold the Kept values;
	//   EngineGo: go on after a delay or a cut;
	//   a choice Target from the last Turn ("\x01c<i>");
	//   an Input's Target (EngineGo), the reader's typed answer in
	//   vars[Input.Var];
	//   a Mark's ID: go on from that mark's State; the Turn reports the
	//   same Mark again, as entering a Twee checkpoint passage does.
	// One Step replays no more than 10,000 Continues, a generic budget.
	// A state saved by another build is replayed onto this one; if it no
	// longer fits, the error is ErrChanged.
	Step(state []byte, target string, vars Vars) (Turn, error)
	// Carry is state, saved by another build, on this one: exact when
	// every choice still fits; else at is the last mark passed before the
	// first that doesn't (nil: the start).
	Carry(state []byte) (now []byte, exact bool, at *Mark, err error)
	// Has reports whether id is one this engine gives out: a token Step
	// takes (EngineStart, EngineGo, "\x01c<i>", "\x01day<N>", syntax
	// only), an id in Endings(), or EngineRanOut. Every Turn's Place and
	// Next satisfies it, so past.go, moved.go and Found can treat a
	// play's Passage as they treat a Twee passage.
	Has(id string) bool
	// Endings and Sites are the static ending ids and choice-point ids.
	Endings() []string
	Sites() []string
	// Assets are every picture and clip the story can show or play,
	// from a static scan of its text, for slim and check.
	Assets() (pictures, sounds []string)
	// Check is the story's problems only: what makes it unplayable or
	// wrong (a part that can't run, no reachable ending, an EndError
	// reachable in the sample of the check CLI). Counts are not
	// problems: they go in Story.Notes and Story.Derived, which report
	// prints. Counts only, never text; each asks for more.
	Check(each bool) []string
	// Run plays once with random choices, as Step does, for Playthrough:
	// at most limit Steps (Turns), as Twee's limit counts passages
	// entered; delays are skipped.
	Run(rng *rand.Rand, limit int, kept Vars) RunResult
}

// Turn is what one Step of an Engine posts, and where the play is after
// it.
type Turn struct {
	// Result is what to post: Lines, Player, Pictures, Audio, Videos, Beats,
	// Waits, System, Drafts (only in a Story with Drafts), Choices,
	// Input, Delay, Next, End, OwnBusy, Speaker. Exactly one of
	// Choices, Input, Delay with Next, Next alone, or End describes what
	// follows; Next is EngineGo, each choice's Target "\x01c<i>", and an
	// Input's Target EngineGo, its Var not "\x01"-prefixed: the answer
	// is given only to the next Step, in its vars, and kept by no Turn.
	Result
	// State is the play after this turn, for the next Step.
	State []byte
	// Vars are the reserved engine keys ("\x01journey", "\x01ended",
	// each "\x01"-prefixed) and the Kept globals only.
	Vars Vars
	// Place is an ending's id at an End, EngineRanOut at a ran-out or
	// error end, else EngineGo; Has(Place) always holds. A play keeps it
	// as its Passage.
	Place string
	// Mark is a checkpoint reached at this turn's start, or nil.
	Mark *Mark
}

// Mark is a checkpoint an engine play passes, such as the start of a day:
// Step(State, ID, Vars) enters it again.
type Mark struct {
	ID, Label string // "\x01day3", "Day 3"
	State     []byte
	Vars      Vars
}

// RunResult is one random play of an Engine, for Playthrough.
type RunResult struct {
	End     string   // the ending's id, "" if none
	Err     error    // a Step error, or a ran-out end
	Stuck   bool     // limit hit
	Offered []string // sites offered
	Kept    Vars
	// Counts are engine-defined generic counters (days, floors applied,
	// …), with no story text, summed by Playthrough.
	Counts map[string]int
}

// Keeper is an Engine whose characters have profiles: who they are now,
// and what they gave, to look at again. left is how many lines of the
// state's turn are still to be posted: what comes with them isn't told.
type Keeper interface {
	// Contacts are the characters met, in order.
	Contacts(state []byte, left int) []Contact
	// ContactItem is item n of a Contact, as its lines, false for none.
	ContactItem(state []byte, left, n int) (Result, bool)
}

// Contact is a character's profile. Picture is as Result.Pictures name
// one, "" for none. Ref is what the story knows them by, whatever their
// name is now, "" if by that alone.
type Contact struct {
	Ref, Name, Status, Picture string
	Items                      []ContactItem
}

// ContactItem is one thing a character gave: N counts them over all the
// contacts, by when they came.
type ContactItem struct {
	N           int
	Kind, Title string // "picture", say, and what it is called, "" for nothing
}

// The tokens every Engine takes as Step's target, besides a choice's
// ("\x01c<i>") and a mark's ("\x01day<N>"), and the Place of an end that
// is no ending. They start with a control character no story has, so they
// never meet a story's own names.
const (
	EngineStart  = "\x01start"
	EngineGo     = "\x01go"
	EngineRanOut = "\x01ranout"
)

// ErrChanged is Step's error for a state, saved by another build, that no
// longer fits this one.
var ErrChanged = &Error{Kind: "story changed", msg: "the story changed since this was saved"}

// EngineChoice is the Target of choice i of a Turn: "\x01c<i>".
func EngineChoice(i int) string { return "\x01c" + strconv.Itoa(i) }

// EngineDay is the ID of the mark at the start of day n: "\x01day<n>".
func EngineDay(n int) string { return "\x01day" + strconv.Itoa(n) }

// EngineToken reports whether id is, by its syntax only, a token Step
// takes: EngineStart, EngineGo, "\x01c<i>" or "\x01day<N>", i and N
// written in decimal with no sign or leading zero. An Engine's Has
// accepts these, its Endings and EngineRanOut.
func EngineToken(id string) bool {
	if id == EngineStart || id == EngineGo {
		return true
	}
	if n, ok := strings.CutPrefix(id, "\x01c"); ok {
		return plainNumber(n)
	}
	if n, ok := strings.CutPrefix(id, "\x01day"); ok {
		return plainNumber(n)
	}
	return false
}

// plainNumber reports whether s is a whole number written plainly: digits
// only, with no leading zero but in "0", short enough for an int.
func plainNumber(s string) bool {
	if s == "" || len(s) > 9 || (s[0] == '0' && len(s) > 1) {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// Has reports whether n is a place the story has: one of its passages,
// or, for an engine story, an id its Engine gives out.
func (s *Story) Has(n string) bool {
	if s.Engine != nil {
		return s.Engine.Has(n)
	}
	return s.Passages[n] != nil
}

// RunAnswer is what an engine's Run, and a test's walk, types at an
// Input: the answer goes on to the Input's Target in the next Step's
// vars (Answered).
const RunAnswer = "Alice"

// The reader's names as their chat network gives them, which a play
// puts in Step's vars when it knows them, for an Engine that takes them
// (NameTaker): ReaderName their display name, ReaderHandle their
// username, without the @. They are given only to Step, and kept by no
// Turn.
const (
	ReaderName   = "\x01reader"
	ReaderHandle = "\x01handle"
)

// NameTaker is an Engine that takes the reader's names in Step's vars
// (ReaderName, ReaderHandle): TakesNames reports whether its story asks
// for a name they can give, and NameAsked which of its name questions,
// AsksName or AsksScreen, is open in a Turn's State: 0 if none is, or
// the State is none of its.
type NameTaker interface {
	TakesNames() bool
	NameAsked(state []byte) int
}

// The name questions a NameTaker asks: the reader's name, and the name
// the chat shows their lines by.
const (
	AsksName = iota + 1
	AsksScreen
)

// FirstName is the first word of display, a reader's display name: the
// name a story that asks theirs offers, as a full name could be more
// than they want a story to say. "" if it has none.
func FirstName(display string) string {
	if f := strings.Fields(display); len(f) > 0 {
		return f[0]
	}
	return ""
}

// Answered is the vars the Step after t is given in a Run: t's own,
// with RunAnswer for its Input's variable if it asks one.
func Answered(t Turn) Vars {
	vars := maps.Clone(t.Vars)
	if t.Input != nil {
		if vars == nil {
			vars = Vars{}
		}
		vars[t.Input.Var] = RunAnswer
	}
	return vars
}
