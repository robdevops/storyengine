// This file, like GAMES.md, may name the games it describes:
// scripts/textguard.py lets their titles and headings through here alone.

package main

import (
	"strings"
	"unicode"

	"github.com/robdevops/storyengine/story"
)

// known is a game whose package holds no heading or release date for the
// story list, built in: its heading, its date, and the keys that find it
// (key).
type known struct {
	heading  string
	released string // as StorySettings' "released:" takes it
	keys     []string
}

// The headings of the built-in games.
const (
	taylorHeading = "Taylor's storyline"
	greenHeading  = "Green series"
)

// knownGames are the built-in games (GAMES.md lists all game-specific
// data in the code; keep it in step), found by the id their package gives
// them or their English title. Any other story has no heading, so it is
// listed under otherHeading.
var knownGames = []known{
	{taylorHeading, "2015-04-20", []string{"Lifeline"}},
	{taylorHeading, "2015-12-05", []string{"Lifeline: Silent Night"}},
	{taylorHeading, "2016-12-07", []string{"Lifeline: Halfway to Infinity", "lifelinehalftoinfinity"}},
	{taylorHeading, "2022-06-13", []string{"Lifeline: Beside You in Time", "lifelinebyit"}},
	{greenHeading, "2015-09-22", []string{"Lifeline 2: Bloodline", "Lifeline 2"}},
	{greenHeading, "2016-08-01", []string{"Lifeline: Crisis Line"}},
	{greenHeading, "2016-10-20", []string{"Lifeline: Flatline"}},
	{otherHeading, "2015-11-20", []string{"Emily is Away"}},
	{otherHeading, "2016-05-09", []string{"Lifeline: Whiteout"}},
	{otherHeading, "2017-10-26", []string{"Bury Me, My Love", "emma"}},
}

// key is s as knownGames' keys and ids are compared: lowercase letters
// and digits alone.
func key(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

// addKnown gives each story of a game in games the game's heading and
// date, where its own StorySettings gives none. A story is found by its
// title in English, or, if it was read from a game's package (packaged,
// by id), by its id without its language: an author's own story file
// whose name is a key is not a game's.
func addKnown(stories map[string]*story.Story, games []known, packaged map[string]bool) {
	byKey := map[string]known{}
	for _, g := range games {
		for _, k := range g.keys {
			byKey[key(k)] = g
		}
	}
	for id, st := range stories {
		base := id
		code, ok := langOf(id)
		if ok {
			base = id[:strings.LastIndexAny(id, "_.")]
		}
		var g known
		found := false
		if packaged[id] {
			g, found = byKey[key(base)]
		}
		if !found && (!ok || code == "en") {
			g, found = byKey[key(st.Title)]
		}
		if !found {
			continue
		}
		if st.Category == "" {
			st.Category = g.heading
		}
		if st.Released.IsZero() && st.BadReleased == "" {
			st.Released, _ = story.ParseDate(g.released)
		}
	}
}
