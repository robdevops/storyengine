package story

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

// A "pace:" setting's parts: READ pacePlus CHAR, then paceSep before
// each further part.
const (
	pacePlus = "+"
	paceSep  = ","
)

// Timing is how long a story's lines take to read, the wait after each:
// Read, and PerChar for each of its characters, at most Most if that
// isn't 0. The line after it waits for that, whatever its own length,
// as the apps time it: the wait comes from the line already shown.
// First is the wait before a passage's first line when no line of the
// story is there to read: after the reader's pick, at the start, after
// a delay. Weighted counts a Chinese or Japanese character three and a
// Korean syllable two, as the engine's default does; else each
// character counts one. From says where it was read from, "" for the
// engine's default.
type Timing struct {
	Read, PerChar, Most, First time.Duration
	Weighted                   bool
	From                       string
}

// DefaultTiming is the pace of a story that gives none and whose app's
// can't be read: 1.5 seconds and 40 milliseconds a character, at most 8
// seconds, about 300 words a minute, Chinese, Japanese and Korean
// weighted.
var DefaultTiming = Timing{
	Read:     1500 * time.Millisecond,
	PerChar:  40 * time.Millisecond,
	Most:     8 * time.Second,
	First:    1500 * time.Millisecond,
	Weighted: true,
}

// The words of a "pace:" setting: "1s + 40ms a character, at most 8s,
// first 2s".
const (
	paceChar  = "a character"
	paceMost  = "at most"
	paceFirst = "first"
)

// maxTiming is the longest a pace's wait or a character's time may be.
const maxTiming = time.Minute

// ParseTiming reads a "pace:" setting: READ + CHAR a character, then, a
// comma before each, "at most MOST" and "first FIRST", each a Go
// duration (1.5s, 40ms); First is Read if it gives none. Each character
// counts one.
func ParseTiming(v string) (Timing, error) {
	parts := strings.Split(v, paceSep)
	read, char, ok := strings.Cut(parts[0], pacePlus)
	char, ok2 := strings.CutSuffix(strings.TrimSpace(char), paceChar)
	if !ok || !ok2 {
		return Timing{}, errors.New(`not "READ + TIME a character"`)
	}
	var t Timing
	var err error
	dur := func(s string) time.Duration {
		d, e := time.ParseDuration(strings.TrimSpace(s))
		if e == nil && (d < 0 || d > maxTiming) {
			e = errors.New("not from 0 to a minute")
		}
		if e != nil && err == nil {
			err = e
		}
		return d
	}
	t.Read, t.PerChar = dur(read), dur(char)
	t.First = t.Read
	for _, p := range parts[1:] {
		p = strings.TrimSpace(p)
		if rest, ok := strings.CutPrefix(p, paceMost); ok {
			t.Most = dur(rest)
		} else if rest, ok := strings.CutPrefix(p, paceFirst); ok {
			t.First = dur(rest)
		} else if err == nil {
			err = errors.New(`not "at most TIME" or "first TIME": ` + strconv.Quote(p))
		}
	}
	return t, err
}

// String is t as a "pace:" setting reads it, each time to a tenth of a
// millisecond.
func (t Timing) String() string {
	d := func(d time.Duration) string { return d.Round(100 * time.Microsecond).String() }
	s := d(t.Read) + " + " + d(t.PerChar) + " " + paceChar
	if t.Most > 0 {
		s += ", " + paceMost + " " + d(t.Most)
	}
	if t.First != t.Read {
		s += ", " + paceFirst + " " + d(t.First)
	}
	return s
}
