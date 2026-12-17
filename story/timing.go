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
// the reader's own line. Wide, if not 0, is the time of a Chinese or
// Japanese character in place of PerChar, a Korean syllable then
// counting two characters; else each character counts one.
type Timing struct {
	Read, PerChar, Most, First, Wide time.Duration
}

// DefaultTiming is the one pace of every story that gives none of its
// own: 2 seconds and a thirtieth of a second a character (4 seconds a
// 120, as the apps that time a line by its length count it), with no
// most, as those apps have none, and 2 seconds before a passage's first
// line. Of it and 1.5 seconds and 40 milliseconds a character, the pace
// to choose was the longer at an average message's length; this one is
// the longer for any line under 75 characters, and an average message,
// measured over stories of each kind the engine plays, is about 53. A Chinese or Japanese character
// takes 100 milliseconds, a Korean syllable two characters' time, which
// keeps a Korean line near an English one's.
var DefaultTiming = Timing{
	Read:    2 * time.Second,
	PerChar: time.Second / 30,
	First:   2 * time.Second,
	Wide:    100 * time.Millisecond,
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
