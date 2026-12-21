package inkchat

import (
	"sort"
	"strconv"

	"github.com/robdevops/storyengine/internal/ink"
)

// The story's special globals are found by how the story uses them
// (ink.Program.Uses), never by name: no name, value or count from any one
// story is written here.

// minPlaces is the fewest distinct literal values a global needs to be
// a candidate for the journey map's location: a shape threshold with a
// wide margin under what a journey assigns.
const minPlaces = 10

// intGlobal reports whether u is an integer global (not a boolean).
func intGlobal(u ink.VarUse) bool { return u.Kind == ink.KInt && u.Decl.Kind == ink.ValInt }

// DayVar finds the story's day counter: the only integer global that is
// declared 0, read, never assigned by the story (nor passed by reference,
// which can assign it), and used with an
// ordering comparison or arithmetic, in a story with wait or clock lines
// (hasClock). The host counts days and sets it. With none, or more than
// one, there is no day counter, and why says so (counts only).
func DayVar(uses map[string]ink.VarUse, hasClock bool) (name, why string) {
	if !hasClock {
		return "", "no day counter: the story has no wait or clock lines"
	}
	var found []string
	for n, u := range uses {
		if intGlobal(u) && u.Decl.Int == 0 && u.Reads > 0 && u.Assigns == 0 && u.ByRef == 0 && u.Ordered {
			found = append(found, n)
		}
	}
	switch len(found) {
	case 0:
		return "", "no day counter: no integer global is declared 0, read, never assigned, and compared or counted with"
	case 1:
		return found[0], ""
	}
	return "", "no day counter: " + strconv.Itoa(len(found)) + " globals fit the rule, so none is used"
}

// FloorSet lists, sorted, the integer globals kept at 0 or above (rule
// R3): declared 0 or more, assigned by the story, compared at least once
// and only ever with constants of 0 or more, printed, and with constants
// subtracted from it, and never passed by reference (a callee's change is
// out of the scan's sight). Such a global is an amount the story shows and
// spends from but never tests below zero, so a negative value is only
// ever a printing fault.
func FloorSet(uses map[string]ink.VarUse) []string {
	var out []string
	for n, u := range uses {
		if !intGlobal(u) || u.ByRef > 0 || u.Decl.Int < 0 || u.Assigns == 0 || len(u.Cmps) == 0 || !u.Printed || !u.SubConst {
			continue
		}
		ok := true
		for _, c := range u.Cmps {
			if c.Const < 0 {
				ok = false
			}
		}
		if ok {
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return out
}

// PlaceCandidates gives the globals that could follow the reader's place
// on a journey map, with their values: integer globals assigned only
// integer literals, with at least minPlaces distinct values, and never
// read by the story (only the host watches them). Main keeps the one
// whose values are all ids of the map's journey table.
func PlaceCandidates(uses map[string]ink.VarUse) map[string][]int {
	out := map[string][]int{}
	for n, u := range uses {
		if intGlobal(u) && u.Reads == 0 && u.ByRef == 0 && u.Assigns > 0 && u.NonLiteral == 0 && len(u.Literals) >= minPlaces {
			out[n] = append([]int(nil), u.Literals...)
		}
	}
	return out
}
