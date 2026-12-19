package main

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var titleWord = regexp.MustCompile(`[\pL\pN][\pL\pM\pN]*(?:['’][\pL\pM\pN]+)*`)

// displayTitle capitalizes lowercase words while preserving authored
// mixed case, acronyms, punctuation and the original title in story data.
func displayTitle(title string) string {
	words := titleWord.FindAllStringIndex(title, -1)
	var display strings.Builder
	end := 0
	for i, pos := range words {
		gap, word := title[end:pos[0]], title[pos[0]:pos[1]]
		display.WriteString(gap)
		if word == strings.ToLower(word) && (i == 0 || i == len(words)-1 ||
			strings.ContainsAny(gap, ":—") || !minorTitleWord(word)) {
			first, size := utf8.DecodeRuneInString(word)
			display.WriteRune(unicode.ToTitle(first))
			display.WriteString(word[size:])
		} else {
			display.WriteString(word)
		}
		end = pos[1]
	}
	display.WriteString(title[end:])
	return display.String()
}

func minorTitleWord(word string) bool {
	switch word {
	case "a", "an", "and", "as", "at", "but", "by", "for", "in", "nor", "of", "on", "or", "per", "the", "to", "via", "vs":
		return true
	}
	return false
}
