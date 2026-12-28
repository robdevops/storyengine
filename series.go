// This file, like GAMES.md and GAMES-CAVEATS.md, can name games:
// scripts/textguard.py lets their titles and headings through in these three alone.

package main

import (
	"slices"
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

// titled is whether g's first key is one of fullTitles.
func (g known) titled() bool {
	return slices.Contains(fullTitles, g.keys[0])
}

// The headings of the built-in games.
const (
	taylorHeading = "Taylor's storyline"
	greenHeading  = "Green series"
)

// knownGames are the built-in games (GAMES-CAVEATS.md lists all game-specific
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

// fullTitles are the first keys of the games of knownGames whose apps
// name them shorter: each is the game's full English title, which its
// English story takes in place of its app's name (appTitle), and which
// all its languages share (shareTitle).
var fullTitles = []string{"Lifeline: Crisis Line", "Lifeline: Flatline", "Lifeline: Whiteout"}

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
// by id), by its id without its language, or by an id its app (apps, the
// app's package id by story id) would give it as a dropped-in package:
// an author's own story file whose name is a key is not a game's.
func addKnown(stories map[string]*story.Story, games []known, packaged map[string]bool, apps map[string]string) {
	byKey := knownByKey(games)
	for id, st := range stories {
		code, ok := langOf(id)
		var g known
		found := false
		if packaged[id] {
			g, found = packageGame(byKey, id, apps[id])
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

// packageGame is the game of byKey (knownByKey) whose package's story is
// id, of the app app (its package id, "" for none): found by id without
// its language, or by an id the app gives a dropped-in package
// (appStoryIDs): a game folder's name, its stories' ids, is the owner's
// choice.
func packageGame(byKey map[string]known, id, app string) (known, bool) {
	base := id
	if _, ok := langOf(id); ok {
		base = id[:strings.LastIndexAny(id, "_.")]
	}
	for _, k := range append([]string{base}, appStoryIDs(app)...) {
		if g, found := byKey[key(k)]; found {
			return g, true
		}
	}
	return known{}, false
}

// knownByKey is games by each of their keys.
func knownByKey(games []known) map[string]known {
	byKey := map[string]known{}
	for _, g := range games {
		for _, k := range g.keys {
			byKey[key(k)] = g
		}
	}
	return byKey
}

// appTitle is the title of a package's story, id, that its app, app (its
// package id), names label, in the story's language: label, but for the
// English story of a game of games that is titled (packageGame finds it),
// the game's full title; full is whether it is that.
func appTitle(games []known, id, app, label string) (title string, full bool) {
	if code, ok := langOf(id); ok && code != "en" {
		return label, false
	}
	if g, found := packageGame(knownByKey(games), id, app); found && g.titled() {
		return g.keys[0], true
	}
	return label, false
}

// fullTitle reports whether title is the full title of a game of games
// that is titled.
func fullTitle(games []known, title string) bool {
	for _, g := range games {
		if g.titled() && g.keys[0] == title {
			return true
		}
	}
	return false
}

// shortTitle is a full title (fullTitle) as its app names the game,
// what follows its colon; "" if title is no full title, or has no colon.
func shortTitle(games []known, title string) string {
	if !fullTitle(games, title) {
		return ""
	}
	_, short, ok := strings.Cut(title, ":")
	if !ok {
		return ""
	}
	return strings.TrimSpace(short)
}
