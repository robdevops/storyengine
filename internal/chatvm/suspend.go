package chatvm

import (
	"errors"
	"fmt"

	"github.com/robdevops/storyengine/internal/clrvm"
)

// Suspended is the error a Replay chooser stops a run with when its
// answers are used up: the run is waiting on the player's answer to the
// choice of Labels, the choice after the Answered answers given.
//
// A run that stops so is suspended. The scheduler's state is not kept,
// as a coroutine's iterator object, the clock and the queue would have
// to be: a run is resumed by playing it again from the start, from the
// same saved values, with the answers given so far and the new one.
// A run is a pure function of those, so the state to save is them
// alone (see State); a whole chapter replays in a few milliseconds.
type Suspended struct {
	Labels   [3]string
	Answered int
	// Site is where the choice's Wait was started as a coroutine, one
	// of its chapter's Sites; zero if not known.
	Site clrvm.Caller
}

func (s *Suspended) Error() string {
	return fmt.Sprintf("waiting on the answer to choice %d", s.Answered+1)
}

// Replay is a chooser that gives the answers in turn and then stops the
// run with a *Suspended.
func Replay(answers []int) Chooser {
	c, _ := replay(answers)
	return c
}

// replay is Replay and how many of the answers it has given.
func replay(answers []int) (Chooser, *int) {
	i := 0
	return func(labels [3]string) (int, error) {
		if i >= len(answers) {
			return 0, &Suspended{Labels: labels, Answered: i}
		}
		i++
		return answers[i-1], nil
	}, &i
}

// ErrUnused is a run that ends with answers left over: a state saved of
// another run, or of the game as it was.
var ErrUnused = errors.New("the chapter ends with answers left over")

// State is a chapter's run as it is saved: the saved values as the
// chapter started, which chapter it is, and the answers given in it.
type State struct {
	// Prefs are the saved values as the chapter started.
	Prefs Prefs
	// Chapter is the chapter's index in the game's Code.Chapters, and
	// Number the chapter number its end event gives.
	Chapter, Number int
	// Answers are the answers given so far, 1 to 3 each.
	Answers []int
}

// Play runs the chapter of state s on a new machine, from its saved
// values, giving its answers. A run that ends is done: its error is
// nil, or ErrUnused if answers are left over. A run that waits on
// another answer returns that choice as a *Suspended, with the events
// up to it; to resume, append the answer to s.Answers and play again.
// Any other error is the run's.
func Play(g *Game, s State) (*Machine, *Suspended, error) {
	m := New(g)
	m.Prefs = s.Prefs.Clone()
	c, used := replay(s.Answers)
	err := m.Run(s.Chapter, s.Number, c)
	if sp, ok := err.(*Suspended); ok {
		sp.Site = m.site
		return m, sp, nil
	}
	if err == nil && *used < len(s.Answers) {
		err = fmt.Errorf("%w: %d of %d", ErrUnused, len(s.Answers)-*used, len(s.Answers))
	}
	return m, nil, err
}
