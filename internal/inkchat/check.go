package inkchat

import (
	"fmt"
	"strconv"
	"strings"
)

// Check is the story's problems only, as counts and part numbers, never
// story text: a part the runtime refuses (with the kinds of construct it
// holds that change play), and no reachable ending. each lists the
// refused parts one by one; without it they are summed.
func (e *Engine) Check(each bool) []string {
	var out []string
	var refused []int
	for i := range e.parts {
		if e.refused[i] != nil {
			refused = append(refused, i)
		}
	}
	if len(refused) > 0 {
		if each {
			for _, i := range refused {
				out = append(out, fmt.Sprintf("part %d of %d can't run: %s", i+1, len(e.parts), kinds(e.parts[i].Unsupported())))
			}
		} else {
			out = append(out, fmt.Sprintf("%d of %d parts can't run: %s", len(refused), len(e.parts), kinds(e.unsup)))
		}
	}
	if len(e.endings) == 0 {
		out = append(out, "no reachable ending")
	}
	return out
}

// kinds formats construct counts as "tunnel 2, thread 1", sorted by kind.
func kinds(m map[string]int) string {
	var s []string
	for _, k := range sortedNames(m) {
		if m[k] > 0 {
			s = append(s, k+" "+strconv.Itoa(m[k]))
		}
	}
	if len(s) == 0 {
		return "a construct the runtime refuses"
	}
	return strings.Join(s, ", ")
}

// Notes are the engine's findings as counts, for Story.Notes: parts and
// constructs outside the compiled subset, whether a day counter was found
// and why if not, how many globals are kept at 0 or more, whether a
// place global is followed, and k where the story has a clock.
// They hold no name or text; Words has the names.
func (e *Engine) Notes() []string {
	clocked := 0
	for _, c := range e.clocked {
		if c {
			clocked++
		}
	}
	out := []string{
		fmt.Sprintf("ink parts: %d, %d with wait or clock lines; endings %d, choice points %d", len(e.parts), clocked, len(e.endings), len(e.sites)),
	}
	if len(e.unsup) > 0 {
		out = append(out, "constructs outside the compiled subset: "+kinds(e.unsup))
	}
	if e.dayVar != "" {
		out = append(out, "day counter: found")
	} else {
		out = append(out, e.dayWhy)
	}
	out = append(out, fmt.Sprintf("floor set: %d globals", len(e.floors)))
	if e.track != "" {
		out = append(out, "journey: a place global is followed")
	} else {
		out = append(out, "journey: none")
	}
	switch {
	case clocked == 0:
		out = append(out, "long-wait factor: none, no clock")
	case e.k == 1:
		out = append(out, "long-wait factor k = 1.0 (no clock lines, waits at face value)")
	default:
		out = append(out, "long-wait factor k = "+strconv.FormatFloat(e.k, 'f', 1, 64))
	}
	screens := 0
	for _, c := range e.host.d.Cards {
		screens += len(c)
	}
	if e.dates() != nil {
		out = append(out, fmt.Sprintf("dates: the start of each part, from the app's code; its own screens: %d", screens))
	} else {
		out = append(out, fmt.Sprintf("dates: none found, days are numbered; its own screens: %d", screens))
	}
	out = append(out, fmt.Sprintf("assets: %d pictures, %d clips", len(e.pics), len(e.sounds)))
	return out
}

// Derived are the host's learned facts as counts (Host.Derived).
func (e *Engine) Derived() []string { return e.host.Derived() }

// Words are the names behind the counts, for check -vv only: the host's
// words, the day counter, the floor set and the place global. They are
// the package's own text: they stay local.
func (e *Engine) Words() []string {
	out := e.host.Words()
	if e.dayVar != "" {
		out = append(out, "day counter: "+e.dayVar)
	}
	if len(e.floors) > 0 {
		out = append(out, "floor set: "+strings.Join(e.floors, " "))
	}
	if e.track != "" {
		out = append(out, "place global: "+e.track)
	}
	return out
}
