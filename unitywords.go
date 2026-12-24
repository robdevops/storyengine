package main

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/robdevops/storyengine/internal/i2"
	"github.com/robdevops/storyengine/story"
)

// A SceneCanvas story takes the game's own words for three of
// storyengine's small texts, the busy line, the reminder of a question
// unanswered and the word before a day's number, from the I2 terms the
// game shows them with, in the story's language. The terms are chosen by
// key and by how the game uses them, never by their text, and a word
// whose term is missing or ill-shaped keeps storyengine's English.

// canvasTerm is a way to find a word's term: the key itself, or the one
// key in a category that ends in a suffix.
type canvasTerm struct {
	key              string
	category, suffix string
}

// canvasWord is one of the words: its name in notes, its terms by
// preference, its length limit in characters, and whether it is a
// single word without digits (else a bracketed line).
type canvasWord struct {
	name  string
	terms []canvasTerm
	most  int
	word  bool
	set   func(*story.SceneCanvasWords, string)
}

// canvasTerms are the words and their terms: the busy line is the
// contact's away text, whose key begins with the contact's name and so
// is found by its category and suffix, else the game's away status; the
// reminder is the game's reminder notification; the day word is the
// header of the game's day statistics.
var canvasTerms = []canvasWord{
	{name: "the busy line", most: 80,
		terms: []canvasTerm{{category: "Others", suffix: " AwayText"}, {key: "Others/status_away"}},
		set:   func(w *story.SceneCanvasWords, t string) { w.Busy = t }},
	{name: "the reminder", most: 80,
		terms: []canvasTerm{{key: "Others/NotiReminder"}},
		set:   func(w *story.SceneCanvasWords, t string) { w.Waiting = t }},
	{name: "the day labels", most: 40, word: true,
		terms: []canvasTerm{{key: "Statistics/Stats_Header"}},
		set:   func(w *story.SceneCanvasWords, t string) { w.Day = t }},
}

// canvasWords picks the words from the game's I2 terms, whose text in
// the story's language in gives, by canvasTerms, and notes each one left in
// storyengine's English and why, with code names and counts only. With
// no I2 source there are no words and no notes.
func canvasWords(set i2.Set, in func(term string) (string, bool)) (story.SceneCanvasWords, []string) {
	var words story.SceneCanvasWords
	var notes []string
	if len(set) == 0 {
		return words, nil
	}
	for _, w := range canvasTerms {
		var why []string
		for _, ct := range w.terms {
			text, reason := ct.text(set, in)
			if reason == "" {
				text, reason = w.shape(text)
			}
			if reason == "" {
				w.set(&words, text)
				why = nil
				break
			}
			why = append(why, reason)
		}
		if why != nil {
			notes = append(notes, fmt.Sprintf("storyengine's English for %s: %s", w.name, strings.Join(why, "; ")))
		}
	}
	return words, notes
}

// text is ct's term's text, as in gives it, or why there is none.
func (ct canvasTerm) text(set i2.Set, in func(term string) (string, bool)) (text, why string) {
	key, what, none := ct.key, "term "+ct.key, "no term "+ct.key
	if key == "" {
		what, none = "the "+ct.category+" term ending in"+ct.suffix, "no "+ct.category+" term ending in"+ct.suffix
		many := ct.category + " terms ending in" + ct.suffix
		var found []string
		for _, k := range set.Keys(ct.category) {
			if strings.HasSuffix(k, ct.suffix) {
				found = append(found, k)
			}
		}
		switch len(found) {
		case 0:
			return "", none
		case 1:
			key = found[0]
		default:
			return "", fmt.Sprintf("%d %s", len(found), many)
		}
	}
	text, ok := in(key)
	if !ok {
		if !setHasKey(set, key) {
			return "", none
		}
		return "", what + " has no text in this language"
	}
	return text, ""
}

// setHasKey reports whether a source of set has the key.
func setHasKey(set i2.Set, key string) bool {
	cat, _, ok := strings.Cut(key, "/")
	if !ok {
		cat = ""
	}
	for _, k := range set.Keys(cat) {
		if k == key {
			return true
		}
	}
	return false
}

// shape checks text against w and gives the word, else the reason: a
// non-blank single line of up to w.most characters, without Twee link or
// macro marks; for a day word, a single word without digits; else a
// line wholly bracketed once wrapped, like storyengine's own.
func (w canvasWord) shape(text string) (string, string) {
	t := strings.TrimSpace(text)
	switch {
	case t == "":
		return "", "its term is blank"
	case strings.ContainsAny(t, "\r\n\u2028\u2029"):
		return "", "its term is more than one line"
	case utf8.RuneCountInString(t) > w.most:
		return "", fmt.Sprintf("its term is over %d characters", w.most)
	case strings.Contains(t, "[["), strings.Contains(t, "<<"), strings.Contains(t, ">>"):
		return "", "its term holds a Twee link or macro mark"
	}
	if w.word {
		if strings.IndexFunc(t, unicode.IsSpace) >= 0 {
			return "", "its term is more than one word"
		}
		if strings.IndexFunc(t, unicode.IsDigit) >= 0 {
			return "", "its term holds a digit"
		}
		return t, ""
	}
	if !story.Bracketed(t) {
		t = "[" + t + "]"
	}
	if !story.Bracketed(t) {
		return "", "its term's brackets don't pair"
	}
	return t, ""
}
