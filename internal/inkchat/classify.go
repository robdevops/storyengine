// Package inkchat plays compiled ink as a chat story. This file and its
// neighbours (learn.go, busy.go, resolve.go) are the host's reading of
// lines: who speaks, which lines are directives and of what class, the
// busy text for a status, and which package entry a picture or voice line
// names. Everything is learned once from a variant's static text, by
// shape only: no head word, speaker name or file name is written here.
package inkchat

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// Rev is the revision of the host's rules. Bump it whenever a rule here
// changes what a line becomes: saved play paths hash it, so every saved
// play is carried onto the new rules.
const Rev = 4

// Kind is what the host makes of a line.
type Kind int

// The line kinds.
const (
	KindMessage Kind = iota // text posted by a speaker
	KindPicture             // a picture, Asset naming it
	KindAudio               // a voice clip, Asset naming it
	KindWait                // a pause of Wait, with an optional Status
	KindClock               // sets the story clock to Clock seconds after midnight
	KindTyping              // a typing pause: posts nothing, counts as posting
	KindCue                 // a cue (music) that posts nothing
	KindDrop                // a line left out, such as an unresolved picture
)

var kindNames = [...]string{
	KindMessage: "message",
	KindPicture: "picture",
	KindAudio:   "voice",
	KindWait:    "wait",
	KindClock:   "clock",
	KindTyping:  "typing",
	KindCue:     "cue",
	KindDrop:    "drop",
}

func (k Kind) String() string {
	if k >= 0 && int(k) < len(kindNames) {
		return kindNames[k]
	}
	return "kind?"
}

// Place is where a directive candidate stands.
type Place uint8

// The places. Classify takes Raw for any story line (it finds a speaker
// prefix itself, making the place Prefixed) and InChoice for a choice's
// text.
const (
	Raw      Place = 1 << iota // the whole line
	Prefixed                   // the line after one speaker prefix
	InChoice                   // a choice's text
)

func (p Place) String() string {
	var parts []string
	for _, x := range []struct {
		p Place
		s string
	}{{Raw, "raw"}, {Prefixed, "after a prefix"}, {InChoice, "choice"}} {
		if p&x.p != 0 {
			parts = append(parts, x.s)
		}
	}
	if len(parts) == 0 {
		return "nowhere"
	}
	return strings.Join(parts, ", ")
}

// Class is the host's reading of one line.
type Class struct {
	Kind Kind
	// Texter and Player say who speaks; neither is narration or a
	// directive that posts nothing.
	Texter, Player bool
	// Text is the line with the speaker prefix and directive head taken
	// off: a message's text, or a directive's argument.
	Text string
	// Asset names a picture or clip entry; a composite picture is
	// "A + B".
	Asset string
	// Want is, for a Drop, the class the line would have had (Picture or
	// Audio).
	Want Kind
	// Wait is a wait's length, and Status the index (from 1) of its
	// status word, 0 for none.
	Wait   time.Duration
	Status int
	// Clock is the time a clock line sets, in seconds after midnight.
	Clock int
	// AfterChoice echoes Classify's argument: the line is the first after
	// a choice.
	AfterChoice bool
	// Other is set on a voice clip taken from another language's folder.
	Other bool
}

// Posting reports whether the line counts as posted for the day rule:
// every kind except Wait, Clock and Cue.
func (c Class) Posting() bool {
	return c.Kind != KindWait && c.Kind != KindClock && c.Kind != KindCue
}

// ReplyCandidate reports whether the line can be a choice's Reply
// preview: a posting line that is not a typing line.
func (c Class) ReplyCandidate() bool { return c.Posting() && c.Kind != KindTyping }

// The shapes. A speaker prefix is a capitalised word and "="; a directive
// candidate is a head of three or more capitals and an argument.
var (
	prefixRe = regexp.MustCompile(`^(\p{Lu}\p{Ll}+)\s+=\s*`)
	speakRe  = regexp.MustCompile(`^\p{Lu}\p{Ll}+\s+=`)
	headRe   = regexp.MustCompile(`^(\p{Lu}{3,})\s+(\S.*)$`)
	waitRe   = regexp.MustCompile(`^(\d+)\s*([smh])(?:\s+(\p{Lu}+))?$`)
	clockRe  = regexp.MustCompile(`^(\d{1,2}):(\d{1,2})$`)
	intRe    = regexp.MustCompile(`^\d+$`)
	tokenRe  = regexp.MustCompile(`^\S+$`)
	cueRe    = regexp.MustCompile(`^(?:\d+|\p{Lu}+)(?:\s+(?:\d+|\p{Lu}+))*$`)
)

// Clean is the cleaning every line gets before it is read: NULs dropped,
// tabs turned into spaces, spaces and newlines trimmed.
func Clean(s string) string {
	s = strings.ReplaceAll(s, "\x00", "")
	s = strings.ReplaceAll(s, "\t", " ")
	return strings.TrimSpace(s)
}

// parseWait reads a wait argument: its length and status word ("" for
// none). A length that overflows does not fit.
func parseWait(arg string) (time.Duration, string, bool) {
	m := waitRe.FindStringSubmatch(arg)
	if m == nil {
		return 0, "", false
	}
	n, err := strconv.ParseInt(m[1], 10, 64)
	unit := map[string]time.Duration{"s": time.Second, "m": time.Minute, "h": time.Hour}[m[2]]
	if err != nil || n > math.MaxInt64/int64(unit) {
		return 0, "", false
	}
	return time.Duration(n) * unit, m[3], true
}

// parseClock reads a clock argument as seconds after midnight.
func parseClock(arg string) (int, bool) {
	m := clockRe.FindStringSubmatch(arg)
	if m == nil {
		return 0, false
	}
	h, _ := strconv.Atoi(m[1])
	mi, _ := strconv.Atoi(m[2])
	return h*3600 + mi*60, true
}

// split finds the speaker and the body of a story line: the prefix token
// ("" for none) and the rest. Without a speaker convention no prefix is
// read.
func (h *Host) split(line string) (tok, body string) {
	if !h.d.Convention {
		return "", line
	}
	m := prefixRe.FindStringSubmatchIndex(line)
	if m == nil {
		return "", line
	}
	return line[m[2]:m[3]], line[m[1]:]
}

// ReadLength is how many characters of a posting line count toward the
// story clock's reading time (Clock.Read), as the app counted them: the
// line after its speaker prefix, the prefix taken to end one space after
// its "=", so further spaces count; a "=" with no space after it makes no
// prefix here. whole counts the line in full: the
// app counts the first line after a choice as the player's, with one
// prefix of the player's put on and taken off again, so a prefix of its
// own counts. Characters are UTF-16 code units, the app's string
// lengths: a character outside the Basic Multilingual Plane, as most
// emoji are, counts two.
//
// text is the line as the story wrote it, before Clean: the app trims
// less than the engine does, only spaces and line breaks at the ends,
// and turns tabs into spaces after that trim, so a tab or another space
// character at an end counts.
func (h *Host) ReadLength(text string, whole bool) int {
	line := strings.ReplaceAll(text, "\x00", "")
	line = strings.Trim(line, " \n")
	line = strings.ReplaceAll(line, "\t", " ")
	if !whole && h.d.Convention {
		if m := speakRe.FindStringIndex(line); m != nil {
			if r, n := utf8.DecodeRuneInString(line[m[1]:]); n > 0 && unicode.IsSpace(r) {
				line = line[m[1]+n:]
			}
		}
	}
	n := 0
	for _, r := range line {
		n += utf16.RuneLen(r)
	}
	return n
}

// Classify reads one line, at a place: Raw for a story line, InChoice for
// a choice's text. afterChoice marks the first line after a choice.
func (h *Host) Classify(line string, place Place, afterChoice bool) Class {
	line = Clean(line)
	c := Class{AfterChoice: afterChoice}
	body := line
	if place == InChoice {
		c.Player = h.d.Convention
	} else {
		var tok string
		tok, body = h.split(line)
		place = Raw
		if tok != "" {
			place = Prefixed
		}
		if h.d.Convention {
			c.Texter = tok == h.d.Tag
			c.Player = !c.Texter
		}
	}
	c.Text = body
	m := headRe.FindStringSubmatch(body)
	if m == nil {
		return c
	}
	hd := h.d.Heads[m[1]]
	if hd == nil || hd.Places&place == 0 {
		return c
	}
	d, ok := h.directive(hd.Class, m[2])
	if !ok {
		return c
	}
	d.Texter, d.Player, d.AfterChoice = c.Texter, c.Player, afterChoice
	if !d.Posting() || d.Kind == KindTyping {
		d.Texter, d.Player = false, false
	}
	return d
}

// directive reads arg as a directive of class k, and whether it fits.
func (h *Host) directive(k Kind, arg string) (Class, bool) {
	c := Class{Kind: k, Text: arg}
	switch k {
	case KindWait:
		d, word, ok := parseWait(arg)
		if !ok {
			return c, false
		}
		c.Wait = d
		if word != "" {
			for i, w := range h.d.Status {
				if w == word {
					c.Status = i + 1
				}
			}
		}
	case KindClock:
		s, ok := parseClock(arg)
		if !ok {
			return c, false
		}
		c.Clock = s
	case KindPicture:
		if !tokenRe.MatchString(arg) {
			return c, false
		}
		if r := h.resolvePicture(arg); r.asset != "" {
			c.Asset = r.asset
		} else {
			c.Kind, c.Want = KindDrop, KindPicture
		}
	case KindAudio:
		if !tokenRe.MatchString(arg) {
			return c, false
		}
		if e, other, ok := h.resolveVoice(arg); ok {
			c.Asset, c.Other = e.Path, other
		} else {
			c.Kind, c.Want = KindDrop, KindAudio
		}
	case KindTyping:
		if !intRe.MatchString(arg) {
			return c, false
		}
	case KindCue:
		if !cueRe.MatchString(arg) {
			return c, false
		}
	default:
		return c, false
	}
	return c, true
}

// Label is a choice's button text: "📷" and true when the text reads as a
// picture (resolved or not), else the cleaned text and false.
func (h *Host) Label(text string) (string, bool) {
	c := h.Classify(text, InChoice, false)
	if c.Kind == KindPicture || c.Kind == KindDrop && c.Want == KindPicture {
		return "📷", true
	}
	return Clean(text), false
}

// Tag is TEXTER's prefix token as written, or "" with no convention.
func (h *Host) Tag() string { return h.d.Tag }

// Convention reports whether the story has a speaker convention.
func (h *Host) Convention() bool { return h.d.Convention }

// StatusWords is the number of status words; Busy's status runs from 1
// to it.
func (h *Host) StatusWords() int { return len(h.d.Status) }

// Busy is the busy line's text for a status (from 1), and false when a
// wait with that status posts no line.
func (h *Host) Busy(status int) (string, bool) {
	if status < 1 || status > len(h.d.Busy) || h.d.Busy[status-1] == "" {
		return "", false
	}
	return h.d.Busy[status-1], true
}

// Stable reports whether a choice of part keeps the day stable: no path
// from the choice point at choicePath reaches a wait or clock line before
// its first posting line. Unknown choice points are stable.
func (h *Host) Stable(part int, choicePath string) bool {
	return !h.d.Unstable[strconv.Itoa(part)+":"+choicePath]
}
