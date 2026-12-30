package story

import (
	"strings"
	"unicode"
)

// A chat story's text is styled in Markdown, as the bots post it:
// **bold** or __bold__, *italics* or _italics_, and ~~strike~~. The web
// player shows the same (CHATS.styled and CHATS.bare in web/player.html).

// spaced reports whether r is part of a word of a script whose words
// stand apart: not Han, kana or Hangul.
func spaced(r rune) bool {
	if strings.ContainsRune("ーｰ", r) { // these count as no script's
		return false
	}
	return (unicode.IsLetter(r) || unicode.IsDigit(r) || r == 0x5f) && // an underscore
		!unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul)
}

// bare is text with its marks left out, for where none can be shown: a
// button.
func bare(text string) string {
	return spans([]rune(text), func(_, inner string) string { return inner })
}

// upright is text without its italics, for a line that is posted in
// italics as a whole.
func upright(text string) string {
	return spans([]rune(text), func(mark, inner string) string {
		if mark == "_" || mark == "*" {
			return inner
		}
		return mark + inner + mark
	})
}

// spans is rs with each styled span in it as wrap has it, by
// the rules the bots read Markdown by.
func spans(rs []rune, wrap func(mark, inner string) string) string {
	var b strings.Builder
	if len(rs) > 5000 { // (its time grows with the square of the length)
		return string(rs)
	}
next:
	for i := 0; i < len(rs); {
		for _, mark := range []string{"**", "__", "~~", "*", "_"} {
			c, n := rune(mark[0]), len(mark)
			if rs[i] != c || runOf(rs, i) < n || i+n >= len(rs) || unicode.IsSpace(rs[i+n]) || i > 0 && spaced(rs[i-1]) {
				continue
			}
			for j := i + n; j < len(rs); {
				l := runOf(rs, j)
				fits := l == n || mark != "~~" && n == 2 && l == 3
				if rs[j] == c && fits && j > i+n && !unicode.IsSpace(rs[j-1]) &&
					(j+l == len(rs) || !spaced(rs[j+l])) {
					b.WriteString(wrap(mark, spans(rs[i+n:j+l-n], wrap)))
					i = j + l
					continue next
				}
				j += l
			}
		}
		b.WriteRune(rs[i])
		i++
	}
	return b.String()
}

// runOf is how many times rs[i] repeats from i.
func runOf(rs []rune, i int) int {
	n := 1
	for i+n < len(rs) && rs[i+n] == rs[i] {
		n++
	}
	return n
}
