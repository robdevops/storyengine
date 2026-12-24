package inkchat

import (
	"slices"
	"strings"
)

// Directives are the head words of a story's directives, as its text
// alone tells them: Learn's shape test without the package's files, for
// telling a translation's words from the story's code before a Host is
// learned.
type Directives map[string]bool

// DirectivesIn are the directives of texts, a story's text strings: each
// head at least minUses of them start with, shapeShare of whose
// arguments fit one directive class's shape.
func DirectivesIn(texts []string) Directives {
	args := map[string][]string{}
	for _, t := range texts {
		if _, body := prefixed(Clean(t)); body != "" {
			if m := headRe.FindStringSubmatch(body); m != nil {
				args[m[1]] = append(args[m[1]], m[2])
			}
		}
	}
	out := Directives{}
	for head, as := range args {
		if len(as) < minUses {
			continue
		}
		out[head] = slices.ContainsFunc(shapes, func(k Kind) bool {
			n := 0
			for _, a := range as {
				if fits(k, a) {
					n++
				}
			}
			return float64(n) >= shapeShare*float64(len(as))
		})
	}
	return out
}

// prefixed is a line's speaker prefix, its word and "=", and the rest.
func prefixed(line string) (prefix, body string) {
	m := prefixRe.FindStringSubmatchIndex(line)
	if m == nil {
		return "", line
	}
	return line[m[2]:m[3]] + " =", line[m[1]:]
}

// Code is what of text, a text string of the story, is its code, which a
// translation keeps: its speaker prefix, and all of a directive. words
// is whether anything else is left, to translate.
func (d Directives) Code(text string) (code string, words bool) {
	prefix, body := prefixed(Clean(text))
	if m := headRe.FindStringSubmatch(body); m != nil && d[m[1]] &&
		slices.ContainsFunc(shapes, func(k Kind) bool { return fits(k, m[2]) }) {
		return prefix + " " + strings.Join(strings.Fields(body), " "), false
	}
	return prefix, body != ""
}
