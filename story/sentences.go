package story

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// sentenceGaps are the marks a line can end in that already part it
// from the next: a sentence's end, or a comma, colon, semicolon or dash.
const sentenceGaps = ".?!…,:;-–—"

// closes reports whether r, a space or punctuation other than such a
// mark, as a bracket or a quote is, can follow one.
func closes(r rune) bool {
	return unicode.IsSpace(r) || unicode.IsPunct(r) && !strings.ContainsRune(sentenceGaps, r)
}

// JoinSentences joins consecutive outgoing lines, preserving authored
// punctuation and adding a period between lines when a line ends in none.
func JoinSentences(lines []string) string {
	out := ""
	for i, line := range lines {
		if i > 0 {
			last, _ := utf8.DecodeLastRuneInString(strings.TrimRightFunc(lines[i-1], closes))
			if !strings.ContainsRune(sentenceGaps, last) {
				out += "."
			}
			out += " "
		}
		out += line
	}
	return out
}
