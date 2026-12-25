package story

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"
)

// Link is a link out of a passage: what it says and where it goes.
type Link struct {
	Text   string
	Target string
	Choice bool `json:",omitempty"` // written as <<choice [[…]]>>
	// Reply is the text after a "^" in the link's text, which Text stops
	// before: a choice's reply as said once picked, its button showing
	// Text; or a delay's busy line, "[[delay 2h^Bob is away|Next]]".
	Reply string `json:"Reply,omitempty"`
	// KeyboardReply includes opening lines that can be sent with Reply
	// on one reply key. KeyboardLines counts those extra lines.
	KeyboardReply string `json:",omitempty"`
	KeyboardLines int    `json:",omitempty"`
}

// Said is what the reader says on picking l: its Reply, else its Text.
func (l Link) Said() string {
	if l.Reply != "" {
		return l.Reply
	}
	return l.Text
}

// Result is a passage rendered for a playthrough: its lines, in order, and
// what follows them. Exactly one of Choices, Input, Delay with Next, Next
// alone, or End describes what follows.
type Result struct {
	Lines   []string      // the messages to send, each one line
	Choices []Link        // the reader picks one
	Input   *Input        // the reader types an answer: <<textinput>>
	Delay   time.Duration // wait this long, then go to Next
	Next    string        // the passage that follows, at once or after Delay
	End     bool          // the story ends here
	// OwnBusy says the delay's link has its own busy line, shown in
	// square brackets as the last of Lines, so no other is posted.
	OwnBusy bool
	// Speaker is the speaker of the last of the passage's own lines, its
	// tag or <<d>> ID, lowercase: "" for none, or no line. StoryBusy and
	// StoryWaiting read it as _speaker.
	Speaker string
	// Pace is, for each of Lines, how much longer than its own it takes
	// to come: 3 in <<slow>>, a third in <<fast>>; nil if each is 1.
	Pace []float64 `json:",omitempty"`
	// Beats is, for each of Lines, the least time it comes after the
	// line before it, a <<beat>>'s; nil if none has one.
	Beats []time.Duration `json:",omitempty"`
	// Pictures are the lines that show a picture (see Picture), by their
	// place in Lines: the picture's file in the game package. Such a
	// line's text, perhaps "", goes with the picture.
	Pictures map[int]string `json:",omitempty"`
	// Audio are the lines that play a sound clip (see Sound), by their
	// place in Lines: the clip's file in the game package. Such a line's
	// text, perhaps "", goes with the clip.
	Audio map[int]string `json:",omitempty"`
	// Clips say more of a line's clip in Audio, by the same places.
	Clips map[int]Clip `json:",omitempty"`
	// Videos are the lines that play a video (see Video), by their place
	// in Lines. Each line, its picture and those after it are as they are
	// read where the video can't be shown.
	Videos map[int]Video `json:",omitempty"`
	// Without is the text of each line whose picture, clip or video has no
	// words with it, by its place in Lines, posted where the file can't be:
	// "**Alice:** [picture]". Only a story in the chat format has them.
	Without map[int]string `json:",omitempty"`
	// PictureOffers marks pictures or notes that require a decision before being shown.
	PictureOffers map[int]bool `json:",omitempty"`
	// PictureRequests pairs a notification line with its later picture offer.
	PictureRequests map[int]string   `json:",omitempty"`
	Decision        *PictureDecision `json:",omitempty"`
	// Voices are the lines a <<d>> names the speaker of, in a story with
	// Voices, by their place in Lines: the speaker's id, lowercase. Such a
	// line is shown without the speaker's name, which a chat adds.
	Voices map[int]string `json:",omitempty"`
	// Player are the lines of the story's player speaker (Story's
	// Player), by their place in Lines: the reader's own, shown without
	// a speaker's name.
	Player map[int]bool `json:",omitempty"`
	// Thoughts marks inner dialogue, by its place in Lines.
	Thoughts map[int]bool `json:",omitempty"`
	// Unnamed are the lines of nobody the story names, by their place in
	// Lines (<<unnamed>>): shown without the plain speaker's name.
	Unnamed map[int]bool `json:",omitempty"`
	// Ticks are the lines of a <<countdown>>, by their place in Lines:
	// each comes a second after the line before it.
	Ticks []int `json:",omitempty"`
	// Waits is, for each of Lines, the wait before it as the story
	// authors it (see Span), in place of the chat's reading-time pace;
	// nil, or a line's nil, for that pace. Fast mode scales it down.
	Waits [][]Span `json:",omitempty"`
	// System marks the app's own lines, by their place in Lines, such as
	// someone signing on: shown in italics, with no speaker's name and
	// no brackets, and typed by nobody.
	System map[int]bool `json:",omitempty"`
	// Drafts are the lines that post a message and then edit it, by their
	// place in Lines (see Draft): their Lines are the text as it stands.
	// Only a Story with Drafts has them.
	Drafts map[int]Draft `json:",omitempty"`
	// Views says that Choices are views to look round at, and one that
	// goes on; nil if they aren't.
	Views *Views `json:",omitempty"`
}

// Views is a Result's Choices that are views to look at, in any order and
// as often as the reader likes, but for the last, which goes on. A chat
// that can show them otherwise need not take the choice of a view that
// changes nothing: any but the one Counts names only shows its clip, the
// same Choices then open again.
type Views struct {
	Clips  []Video // what each view shows, in the Choices' order
	Counts int     // the view the story waits for, from 0
}

// IncomingPicturePrompt is the chat's label for a picture awaiting consent.
const IncomingPicturePrompt = "Incoming Picture"

// Input is a question the reader answers by typing, as <<textinput $name
// "[[text|Target]]">> asks it: the answer is stored in the variable, and
// the story goes on to Target.
type Input struct {
	Var    string // the variable, without its $
	Text   string // the link's text
	Target string // where the story goes on
	// Ask is the text before the macro on its line, which asks; After is
	// the text after it there. They frame the answer as the reader's
	// reply: Ask, the answer, then After, or "." if there is none.
	Ask   string `json:",omitempty"`
	After string `json:",omitempty"`
	// Reply, if it isn't "", is the reader's reply in place of those: its
	// text, $name showing a variable, the answer's too, as the third,
	// quoted, argument gives it: <<textinput $name "[[…]]" "It is $name.">>.
	Reply string `json:",omitempty"`
	// Max, if it isn't 0, is the most an answer keeps, in UTF-16 code
	// units as .NET counts a string's length: an engine's game whose
	// text field takes no more. The chat's own limit holds too.
	Max int `json:",omitempty"`
}

// SaidWith is the reader's reply that answer gives, the story's
// variables v as they are with it kept: its Reply, if it has one, else
// Said.
func (in Input) SaidWith(answer string, v Vars) string {
	if in.Reply == "" {
		return in.Said(answer)
	}
	t := varInText.ReplaceAllStringFunc(in.Reply, func(m string) string {
		if m[1:] == in.Var {
			return answer
		}
		if x, ok := v[m[1:]]; ok {
			return Format(x)
		}
		return ""
	})
	if t = strings.TrimSpace(entities(t)); t == "" {
		return answer
	}
	return t
}

// Said is the reader's reply that answer gives.
func (in Input) Said(answer string) string {
	after := in.After
	if after == "" {
		after = "." // or a Chinese or Japanese full stop, after text in those scripts
		if r, _ := utf8.DecodeLastRuneInString(in.Ask); unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana) {
			after = "。"
		}
	}
	if in.Ask == "" {
		return answer + after
	}
	return in.Ask + " " + answer + after
}

// parseInput reads <<textinput>>'s arguments: a variable, then a link,
// quoted or not, then perhaps the reply, quoted.
func parseInput(rest string) (Input, bool) {
	v, rest, _ := strings.Cut(strings.TrimSpace(rest), " ")
	name, ok := strings.CutPrefix(v, "$")
	if !ok || name == "" || strings.IndexFunc(name, func(r rune) bool { return r >= 128 || !isWordByte(byte(r)) }) >= 0 {
		return Input{}, false
	}
	m := macroOrLink.FindStringSubmatch(rest)
	if m == nil || m[2] == "" {
		return Input{}, false
	}
	l := parseLink(m[2])
	if l.Target == "" {
		return Input{}, false
	}
	in := Input{Var: name, Text: l.Text, Target: l.Target}
	at := strings.Index(rest, m[0])
	after := rest[at+len(m[0]):]
	if before := strings.TrimSpace(rest[:at]); before != "" { // the link's opening quote: its closing one follows it
		after = strings.TrimPrefix(after, before)
	}
	after = strings.TrimSpace(after)
	if after != "" {
		reply, ok := inputReply(after)
		if !ok {
			return Input{}, false
		}
		in.Reply = reply
	}
	return in, true
}

// inputReply is <<textinput>>'s third argument, after: text in double
// quotes, with none in it.
func inputReply(after string) (string, bool) {
	t, ok := strings.CutPrefix(after, `"`)
	if !ok || !strings.HasSuffix(t, `"`) || strings.Count(t, `"`) != 1 {
		return "", false
	}
	return strings.TrimSpace(strings.TrimSuffix(t, `"`)), true
}

// piece is one part of a passage's body: text, a macro, a link, or
// verbatim text, which only a converted story has (see verbatimMarks).
type piece struct {
	kind  string // "text", "macro", "link", "verbatim"
	text  string // the text, the macro's inside, the link's inside, or the verbatim text
	stray bool   // text that began with a stray ">>" after a link, dropped
	fixed bool   // a link whose passage was written "[[Name", read without the "[["
}

// verbatimMarks mark text a converted story shows as written: it starts
// with the first and ends with the second, control characters no Twee
// file has, so a story written in Twee reads as before.
const verbatimMarks = "\x02\x03"

// macroOrLink finds the next <<macro>>, [[link]] or verbatim text.
var macroOrLink = regexp.MustCompile(`<<(.*?)>>|\[\[(.*?)\]\]|\x02([^\x03]*)\x03`)

// split cuts body into pieces. A <<choice [[…]]>> macro keeps its link
// inside it. A ">>" just after a plain link, a typo for the end of a
// <<choice>>, is dropped, and the text after it marked stray; so is a
// "<<choice" just before a link whose ">>" is missing. A link starts at
// the last "[[" before its "]]".
//
// The pieces of each body are kept (see splitMemo), since the analyses
// split the same bodies many times over; every caller is handed a
// separate copy, free to edit.
func split(body string) []piece {
	return slices.Clone(splitShared(body))
}

// splitShared is split's pieces of body, shared with every other caller,
// so they are read only. The pieces are a function of the body alone,
// so a body edited by a fix or by parsing is only a body not kept yet.
func splitShared(body string) []piece {
	m := splitMemo.Load()
	if pcs, ok := m.pieces.Load(body); ok {
		return pcs.([]piece)
	}
	body = strings.Clone(body) // its pieces keep only it, not a file it was cut from
	pcs := splitBody(body)
	if m.bytes.Add(int64(len(body)+len(pcs)*pieceSize)) > splitMemoBytes {
		// Full: start again, rather than keep every body ever split,
		// in a server that reads stories for days.
		splitMemo.CompareAndSwap(m, &splitKept{})
		return pcs
	}
	m.pieces.Store(body, slices.Clip(pcs))
	return pcs
}

// splitKept is the pieces split has found, by body, and the bytes they
// take, roughly.
type splitKept struct {
	pieces sync.Map // body → []piece
	bytes  atomic.Int64
}

// splitMemo is the bodies split has cut, and their pieces: up to
// splitMemoBytes of them, roughly, before it starts again.
var splitMemo atomic.Pointer[splitKept]

func init() { splitMemo.Store(&splitKept{}) }

// splitMemoBytes bounds the bytes of bodies and pieces in splitMemo;
// checking the largest story kept about half as much.
const splitMemoBytes = 32 << 20

// pieceSize is the bytes one piece takes, its text aside.
const pieceSize = 48

// splitBody is split, without splitMemo.
func splitBody(body string) []piece {
	var out []piece
	text := func(t string, beforeLink bool) {
		var stray bool
		if n := len(out); n > 0 && out[n-1].kind == "link" {
			t, stray = strings.CutPrefix(t, ">>")
		}
		if open, ok := strings.CutSuffix(strings.TrimRight(t, " \t"), "<<choice"); beforeLink && ok {
			t = open
		}
		if t != "" || stray {
			out = append(out, piece{kind: "text", text: t, stray: stray})
		}
	}
	at := 0
	for _, m := range macroOrLink.FindAllStringSubmatchIndex(body, -1) {
		if m[0] > at {
			text(body[at:m[0]], m[4] >= 0)
		}
		switch {
		case m[2] >= 0:
			out = append(out, piece{kind: "macro", text: body[m[2]:m[3]]})
		case m[4] >= 0:
			// A "[[" in a link, "[[[[Go|A]]", is a broken link before it:
			// the link starts at the last one; but one just after the
			// link's "|" or "->", "[[Go|[[A]]", is a typo an app reading
			// Twee reads past: it is dropped.
			inside, fixed := body[m[4]:m[5]], false
			if i := strings.LastIndex(inside, "[["); i >= 0 {
				before := strings.TrimRight(inside[:i], " \t")
				if strings.HasSuffix(before, "|") || strings.HasSuffix(before, "->") {
					inside, fixed = before+inside[i+2:], true
				} else {
					out = append(out, piece{kind: "text", text: "[[" + inside[:i]})
					inside = inside[i+2:]
				}
			}
			out = append(out, piece{kind: "link", text: inside, fixed: fixed})
		default:
			out = append(out, piece{kind: "verbatim", text: body[m[6]:m[7]]})
		}
		at = m[1]
	}
	if at < len(body) {
		text(body[at:], false)
	}
	return out
}

// parseLink reads a link's inside: Target, Text|Target, Text->Target or
// Target<-Text. A "^" in a Text written apart from the Target ends it;
// what follows is the Reply.
func parseLink(s string) Link {
	s = strings.TrimSpace(s)
	if i := strings.LastIndex(s, "|"); i >= 0 {
		return withReply(s[:i], s[i+1:])
	}
	if i := strings.LastIndex(s, "->"); i >= 0 {
		return withReply(s[:i], s[i+2:])
	}
	if i := strings.Index(s, "<-"); i >= 0 {
		return withReply(s[i+2:], s[:i])
	}
	return Link{Text: s, Target: s}
}

// eitherLink is a link to one of several passages, at random:
// [[either(Alice, Bob)]].
var eitherLink = regexp.MustCompile(`^either\((.+)\)$`)

// Targets is the passages l may go to: its Target, or each passage an
// either( … ) names.
func (l Link) Targets() []string {
	m := eitherLink.FindStringSubmatch(l.Target)
	if m == nil {
		return []string{l.Target}
	}
	var out []string
	for _, t := range strings.Split(m[1], ",") {
		if t = strings.Trim(strings.TrimSpace(t), `"'`); t != "" {
			out = append(out, t)
		}
	}
	if len(out) == 0 {
		return []string{l.Target}
	}
	return out
}

// chosen is l going to one of its Targets, at random; its Text too, where
// it was the Target.
func (e env) chosen(l Link) Link {
	ts := l.Targets()
	t := ts[e.intN(len(ts))]
	if l.Text == l.Target {
		l.Text = t
	}
	l.Target = t
	return l
}

// replyKeySeparator separates converted choice reply metadata.
const replyKeySeparator = "\x1f"

// withReply is the link to target with text, cut at its first "^".
func withReply(text, target string) Link {
	l := Link{Text: strings.TrimSpace(text), Target: strings.TrimSpace(target)}
	if t, r, ok := strings.Cut(l.Text, "^"); ok {
		l.Text, l.Reply = strings.TrimSpace(t), strings.TrimSpace(r)
		if first, meta, ok := strings.Cut(l.Reply, replyKeySeparator); ok {
			if count, combined, ok := strings.Cut(meta, replyKeySeparator); ok {
				if n, err := strconv.Atoi(count); err == nil && n > 0 && combined != "" {
					l.Reply, l.KeyboardLines, l.KeyboardReply = first, n, combined
				}
			}
		}
	}
	return l
}

// printed is the expression a printing macro shows: <<print e>>, <<= e>>,
// or <<$v>>, as older story formats write it.
func printed(m string) (string, bool) {
	m = strings.TrimSpace(m)
	switch name, rest, _ := strings.Cut(m, " "); {
	case strings.HasPrefix(m, "$"):
		return m, true
	case strings.EqualFold(name, "print"):
		return rest, true
	case strings.HasPrefix(m, "="):
		return m[1:], true
	}
	return "", false
}

// macroName is a macro's name and the rest: "if $x is 1" is "if", "$x is
// 1". A closing <</if>> is "endif".
func macroName(m string) (string, string) {
	m = strings.TrimSpace(m)
	name, rest, _ := strings.Cut(m, " ")
	name = strings.ToLower(name)
	if strings.HasPrefix(name, "/") {
		name = "end" + name[1:]
	}
	if name == "else" && strings.HasPrefix(strings.TrimSpace(rest), "if ") {
		name, rest = "elseif", strings.TrimSpace(rest)[3:]
	}
	return name, strings.TrimSpace(rest)
}

// delayLink reads a link's text as a delay, "delay 2h30m": its length, and
// whether it is one. Text that starts with the word "delay" but isn't one,
// such as "Delay the launch", is an ordinary link; err says why, for the
// checker.
func delayLink(text string) (time.Duration, bool, error) {
	rest, ok := strings.CutPrefix(strings.ToLower(strings.TrimSpace(text)), "delay")
	if !ok || rest != "" && rest[0] != ' ' {
		return 0, false, nil
	}
	d, err := ParseDelay(strings.TrimSpace(rest))
	if err != nil {
		return 0, false, err
	}
	return d, true, nil
}

// ParseDelay reads a delay such as 30s, 15m, 2h, 1h30m or 1d, a number
// alone being seconds.
func ParseDelay(s string) (time.Duration, error) {
	return parseDelay(s, time.Second)
}

func parseDelay(s string, minimum time.Duration) (time.Duration, error) {
	s = strings.ReplaceAll(strings.ToLower(strings.TrimSpace(s)), " ", "")
	if s == "" {
		return 0, fmt.Errorf("a delay with no length")
	}
	if strings.Trim(s, "0123456789") == "" {
		s += "s"
	}
	var total time.Duration
	for s != "" {
		i := 0
		for i < len(s) && (s[i] >= '0' && s[i] <= '9' || s[i] == '.') {
			i++
		}
		if i == 0 || i == len(s) {
			return 0, fmt.Errorf("a delay %q that isn't like 30s, 15m, 2h or 1d", s)
		}
		n, err := strconv.ParseFloat(s[:i], 64)
		if err != nil {
			return 0, fmt.Errorf("a bad delay %q", s)
		}
		unit := time.Second
		j := i + 1
		switch s[i] {
		case 's':
		case 'm':
			unit = time.Minute
		case 'h':
			unit = time.Hour
		case 'd':
			unit = 24 * time.Hour
		default:
			return 0, fmt.Errorf("a delay unit %q that isn't s, m, h or d", s[i:i+1])
		}
		total += time.Duration(n * float64(unit))
		s = s[j:]
	}
	if total < minimum || total > 30*24*time.Hour {
		return 0, fmt.Errorf("a delay that isn't from %s to 30d", minimum)
	}
	return total, nil
}

// varInText is $name in text, which is shown with its value.
var varInText = regexp.MustCompile(`\$([A-Za-z_][A-Za-z0-9_]*)`)

// frame is one <<if>> level while rendering.
type frame struct {
	Outer bool // whether the text around the if is shown
	On    bool // whether this branch is taken
	Taken bool // whether a branch of this if was taken already
}

// htmlTag is an HTML-like tag in a passage's text, such as <green> or
// </green>, which marks text shown another way, or <br>.
var htmlTag = regexp.MustCompile(`<(/?)([A-Za-z][A-Za-z0-9-]*)\s*/?>`)

// pairedTags is the tags body both opens and closes, by lowercase name.
func pairedTags(body string) map[string]bool {
	open, shut := map[string]bool{}, map[string]bool{}
	for _, m := range htmlTag.FindAllStringSubmatch(body, -1) {
		if name := strings.ToLower(m[2]); m[1] == "" {
			open[name] = true
		} else {
			shut[name] = true
		}
	}
	for name := range open {
		if !shut[name] {
			delete(open, name)
		}
	}
	return open
}

// tags shows the tags in text: <br> is a line break, <hr> nothing, <i>
// or <em> paired in the passage italics, "_", as an app's HTML text shows
// them, a speaker's tag, one in speakers, a mark for flush to find (see
// speakerMarks), any other tag paired in the passage bold, "**" (a
// colour's <red>…</red>, say), and any other is left as written:
// <Bob>.
func tags(text string, paired map[string]bool, speakers map[string]string) string {
	return htmlTag.ReplaceAllStringFunc(text, func(t string) string {
		m := htmlTag.FindStringSubmatch(t)
		switch name := strings.ToLower(m[2]); {
		case name == "br":
			return "\n"
		case name == "hr":
			return ""
		case speakers[name] != "" && m[1] == "":
			return speakerOpen + name + speakerEnd
		case speakers[name] != "":
			return speakerClose + name + speakerEnd
		case paired[name] && (name == "i" || name == "em"):
			return "_"
		case paired[name]:
			return "**"
		}
		return t
	})
}

// Plain is t, a line or choice of a source other than Twee, with the tags
// paired in it and the HTML entities shown as Twee's are: <b> as bold,
// <i> as italics, &amp; as "&".
func Plain(t string) string {
	return entities(strings.ReplaceAll(tags(t, pairedTags(t), nil), "\n", " "))
}

// speakerOpen and speakerClose, then the tag's name and speakerEnd, mark
// where a speaker's tag opens and closes in a line being rendered:
// control characters no Twee text has (see verbatimMarks).
const (
	speakerOpen  = "\x04"
	speakerClose = "\x05"
	speakerEnd   = "\x06"
)

// speakerMark finds a speaker's mark.
var speakerMark = regexp.MustCompile("([\x04\x05])([^\x06]*)\x06")

// spoken is line as shown, its speaker's marks taken out, and its
// speaker: the first tag opened in it, else open, the one left open by
// the lines before it; and the speaker open after it.
func spoken(line, open string) (string, string, string) {
	who, carried, before := "", open, open
	line = speakerMark.ReplaceAllStringFunc(line, func(m string) string {
		name := m[1 : len(m)-1]
		if m[0] == speakerOpen[0] {
			if who == "" {
				who = name
			}
			open = name
		} else {
			if before == name {
				before = ""
			}
			if open == name { // back to the one open before the line, if still open
				open = before
			}
		}
		return ""
	})
	if who == "" {
		who = carried
	}
	return line, who, open
}

// speakerTags are the tags that mark a line's speaker, by lowercase tag,
// each with a name: StorySpeakers', and the player speaker's, whose
// lines are never shown after one.
func (s *Story) speakerTags() map[string]string {
	if s.Player == "" || s.Speakers[s.Player] != "" {
		return s.Speakers
	}
	m := maps.Clone(s.Speakers)
	if m == nil {
		m = map[string]string{}
	}
	m[s.Player] = s.Player
	return m
}

// named is line after the name of its speaker who, "**Alice:** line", if
// speakers names who; else as it is.
func named(line, who string, speakers map[string]string) string {
	if t := strings.TrimSpace(line); speakers[who] != "" && t != "" {
		return "**" + speakers[who] + ":** " + t
	}
	return line
}

// Error is a malformed passage met while rendering. Its text names the
// passage and quotes the macro; Kind says what is wrong without either,
// for a log.
type Error struct {
	Kind string
	msg  string
}

func (e *Error) Error() string { return e.msg }

// malformed is an *Error of kind, with the message format and args make.
func malformed(kind, format string, args ...any) error {
	return &Error{Kind: kind, msg: fmt.Sprintf(format, args...)}
}

// Render plays passage p with vars v, which its macros change, and seen,
// the visits so far, p's this one included; it returns what p shows and
// what follows. An error is a malformed passage, which the checker
// reports in full.
func (s *Story) Render(p *Passage, v Vars, seen Visits) (Result, error) {
	return s.RenderWith(p, v, seen, nil)
}

// RenderWith is Render with the passage's temporary variables starting
// as temp, like _speaker for StoryWaiting, which it may change.
func (s *Story) RenderWith(p *Passage, v Vars, seen Visits, temp Vars) (Result, error) {
	return s.RenderAfter(p, v, seen, temp, "")
}

// RenderAfter is RenderWith with prev the passage played before p, as
// previous() reads it: "" for none.
func (s *Story) RenderAfter(p *Passage, v Vars, seen Visits, temp Vars, prev string) (Result, error) {
	return s.renderAfter(p, v, seen, temp, prev, nil)
}

func (s *Story) renderAfter(p *Passage, v Vars, seen Visits, temp Vars, prev string, sim *simulation) (Result, error) {
	return s.renderResult(p, v, seen, temp, prev, sim, false, nil)
}

func (s *Story) renderResult(p *Passage, v Vars, seen Visits, temp Vars, prev string, sim *simulation, interactive bool, continuation *PictureDecision) (Result, error) {
	if temp == nil {
		temp = Vars{}
	}
	r, err := s.render(p, v, seen, temp, prev, sim, interactive, continuation)
	if err == nil && r.Decision == nil {
		if _, ok := s.Ending(p.Name); ok { // listed in StoryEndings: its links are not followed
			r = Result{Lines: r.Lines, End: true, Pace: r.Pace, Beats: r.Beats, Pictures: r.Pictures, Audio: r.Audio, PictureOffers: r.PictureOffers, PictureRequests: r.PictureRequests, Voices: r.Voices, Player: r.Player, Thoughts: r.Thoughts, Unnamed: r.Unnamed, Ticks: r.Ticks, Waits: r.Waits, System: r.System, Drafts: r.Drafts}
		}
	}
	return r, err
}

func (s *Story) render(p *Passage, v Vars, seen Visits, temp Vars, prev string, sim *simulation, interactive bool, continuation *PictureDecision) (res Result, err error) {
	var r Result
	var line strings.Builder
	var links []Link
	var plainSites, choiceSites []choiceSite
	e := env{sim: sim, vars: v, temp: temp, seen: seen, here: p.Name, prev: prev} // temporary variables start afresh in each passage
	body := s.expand(p.Body, 0)                                                   // with the passages it shows with <<display>>
	paired := pairedTags(body)
	tagged := s.speakerTags()
	stack := []frame{{Outer: true, On: true}}
	silent := 0
	active := func() bool { return stack[len(stack)-1].On }
	open := ""                 // the speaker whose tag is open, from a line before
	marked := -1               // the links taken before an end marker, once one is met
	cut := false               // after a "[[" with no "]]": the line's text is dropped till it ends
	var groups []int           // each link's group: links joined by "|" on one line share one
	var between []string       // the text since the last link taken
	said := ""                 // the speaker <<d>> names for the line being rendered
	var input *Input           // a <<textinput>> met
	asking := false            // the line's text after a <<textinput>> is its After
	slow, fast := false, false // in <<slow>>, <<fast>>: the lines' pace
	var paces []float64        // each line's pace
	var beats []time.Duration  // each line's least wait, a <<beat>>'s
	var beat time.Duration     // a <<beat>>'s, for the next line
	var waits [][]Span         // each line's own wait, a <<typing>>'s; nil for the pace's
	var typing []Span          // a <<typing>>'s, for the next line
	var pictured []int         // the lines that show a picture
	offeredContent, thought, unnamed := false, false, false
	request := ""
	img := ""       // the package's picture an <<img>> shows on the line being rendered
	audio := ""     // the package's sound clip an <<audio>> plays on the line being rendered
	var ticks []int // the lines of a countdown
	add := func(t string) {
		r.Lines = append(r.Lines, t)
		if sim != nil && sim.chat != nil {
			sim.chat.line(t, v)
		}
		pace := 1.0
		if slow != fast {
			if pace = 3; fast {
				pace = 1.0 / 3
			}
		}
		paces = append(paces, pace)
		if typing != nil { // its own wait, in place of the pace's and of a beat
			beat = 0
		}
		beats, beat = append(beats, beat), 0
		waits, typing = append(waits, typing), nil
	}
	// shown is l with its text and reply as shown: tags too, a speaker's
	// dropped, as a passage's lines show them. A link with no text shows
	// its passage's name, "_" as spaces.
	shown := func(l Link) Link {
		show := func(t string) string {
			t = speakerMark.ReplaceAllString(tags(t, paired, tagged), "")
			return strings.TrimSpace(strings.ReplaceAll(t, "\n", " ")) // a <br> too
		}
		l.Text, l.Reply = entities(show(l.Text)), entities(show(l.Reply))
		l.KeyboardReply = entities(show(l.KeyboardReply))
		if l.Text == "" {
			l.Text = strings.TrimSpace(strings.ReplaceAll(l.Target, "_", " "))
		}
		return l
	}
	flush := func() {
		raw := line.String()
		line.Reset()
		var marks []string // a chat story's pictures and clips on the line
		if sim != nil && sim.chat != nil {
			marks, raw = chatFiles(raw)
		}
		bare := speakerMark.ReplaceAllString(raw, "") // an end marker is one before a speaker's name is added
		t, who, after := spoken(raw, open)
		open = after
		voice := ""
		switch {
		case said != "" && s.Voices != nil && said != s.Player: // <<d id>>: the line is id's, named by the chat
			voice = said
		case said != "": // <<d id>>: the whole line is id's
			t, who = bare, said
		}
		said = ""
		pic, sound, offered, key, inner, nobody := img, audio, offeredContent, request, thought, unnamed
		img, audio, offeredContent, request, thought, unnamed = "", "", false, "", false, false
		if asking {
			input.After, asking = entities(strings.TrimSpace(bare)), false
			for _, m := range marks { // before the question
				add(m)
			}
			return
		}
		if s.Picture != nil && s.Picture.Marker != "" && strings.Contains(bare, s.Picture.Marker) {
			// A picture, and the line's text without its marker, in no
			// speaker's name, as the app's row for it shows them.
			pictured = append(pictured, len(r.Lines))
			if sound != "" { // <<audio>> on it: the line plays the clip, and is kept with it
				if r.Audio == nil {
					r.Audio = map[int]string{}
				}
				r.Audio[len(r.Lines)] = sound
			}
			add(entities(strings.TrimSpace(strings.ReplaceAll(speakerMark.ReplaceAllString(t, ""), s.Picture.Marker, ""))))
			return
		}
		if sim != nil && sim.chat != nil {
			m := chatAskLine.FindStringSubmatch(entities(t)) // [ask pet …]
			if marks != nil {
				said := ""
				if m == nil {
					said = entities(strings.TrimRight(strings.TrimSpace(t), "| \t"))
				}
				for _, l := range chatFileLines(marks, said) {
					add(l)
				}
			}
			if m != nil {
				if !s.NeverAsk[m[1]] {
					sim.chat.ask(m[1], v)
					add(entities(strings.TrimSpace(t)))
				}
			}
			if m != nil || marks != nil {
				return
			}
		}
		if who == "" && s.DefaultSpeaker != "" && !Bracketed(strings.TrimSpace(t)) {
			who = s.DefaultSpeaker
		}
		if t = strings.TrimRight(strings.TrimSpace(t), "| \t"); t != "" || pic != "" || sound != "" || key != "" { // a "|" between or after choices is no text
			if key != "" {
				if r.PictureRequests == nil {
					r.PictureRequests = map[int]string{}
				}
				r.PictureRequests[len(r.Lines)] = key
			}
			if pic != "" { // <<img>>: the line, perhaps empty, shows the picture
				if r.Pictures == nil {
					r.Pictures = map[int]string{}
				}
				r.Pictures[len(r.Lines)] = pic
			}
			if sound != "" { // <<audio>>: the line, perhaps empty, plays the clip
				if r.Audio == nil {
					r.Audio = map[int]string{}
				}
				r.Audio[len(r.Lines)] = sound
			}
			if offered {
				if r.PictureOffers == nil {
					r.PictureOffers = map[int]bool{}
				}
				r.PictureOffers[len(r.Lines)] = true
			}
			if pic == "" && sound == "" && s.endMark(bare) {
				if marked < 0 {
					marked = len(links)
				}
			} else {
				if inner {
					if r.Thoughts == nil {
						r.Thoughts = map[int]bool{}
					}
					r.Thoughts[len(r.Lines)] = true
				}
				if nobody {
					if r.Unnamed == nil {
						r.Unnamed = map[int]bool{}
					}
					r.Unnamed[len(r.Lines)] = true
				}
				switch {
				case s.Player != "" && who == s.Player && voice == "": // the reader's own line, in no one's name
					if r.Player == nil {
						r.Player = map[int]bool{}
					}
					r.Player[len(r.Lines)] = true
					add(entities(t))
				case voice != "":
					if r.Voices == nil {
						r.Voices = map[int]string{}
					}
					r.Voices[len(r.Lines)] = voice
					add(entities(t))
				default:
					add(named(entities(t), who, s.Speakers))
				}
				r.Speaker = who
			}
		}
	}
	pcs := split(body)
	if s.Joined { // as its apps play it: up to and including its first line with a link outside any <<if>>
		pcs, _ = joinedCut(pcs)
	}
	start := 0
	if continuation != nil {
		start = continuation.Position
		if continuation.Body != sha256.Sum256([]byte(body)) || start < 1 || start > len(pcs) ||
			len(continuation.Stack) == 0 || len(continuation.Links) != len(continuation.Groups) ||
			continuation.Marked < -1 || continuation.Marked > len(continuation.Links) {
			return r, malformed("stale picture decision", "cannot resume a picture decision after the passage changed")
		}
		stack = slices.Clone(continuation.Stack)
		links, groups = slices.Clone(continuation.Links), slices.Clone(continuation.Groups)
		between, input = slices.Clone(continuation.Between), continuation.Input
		marked, open, said = continuation.Marked, continuation.Open, continuation.Said
		beat, slow, fast, cut = continuation.Beat, continuation.Slow, continuation.Fast, continuation.Cut
		typing = slices.Clone(continuation.Typing)
	}
pieces:
	for i := start; i < len(pcs); i++ {
		if sim != nil && sim.chat != nil && sim.chat.asked {
			break
		}
		pc := pcs[i]
		if (pc.kind == "text" || pc.kind == "verbatim") && active() {
			between = append(between, pc.text)
		}
		switch pc.kind {
		case "text":
			// A "[[" with no "]]" on its line, a link broken by a typo,
			// is left out with the rest of its line.
			text := pc.text
			if cut {
				i := strings.IndexByte(text, '\n')
				if i < 0 {
					continue
				}
				text, cut = text[i:], false
			}
			for {
				i := strings.Index(text, "[[")
				if i < 0 {
					break
				}
				j := strings.IndexByte(text[i:], '\n')
				if j < 0 {
					text, cut = text[:i], true
					break
				}
				text = text[:i] + text[i+j:]
			}
			if !active() || silent > 0 {
				continue
			}
			text = tags(text, paired, tagged)
			valued := func(text string) string {
				return varInText.ReplaceAllStringFunc(text, func(m string) string {
					if x, ok := v[m[1:]]; ok {
						return Format(x)
					}
					return m
				})
			}
			if !s.chat {
				text = valued(text)
			}
			for i, part := range strings.Split(text, "\n") {
				if i > 0 {
					flush()
				}
				if s.chat { // each line after the [ask] before it
					if sim != nil && sim.chat != nil && sim.chat.asked {
						break pieces
					}
					part = valued(chatAskVar.ReplaceAllString(part, "${1}"))
				}
				line.WriteString(part)
			}
		case "verbatim":
			if active() && silent == 0 {
				line.WriteString(pc.text)
			}
		case "link":
			if active() {
				g := len(links)
				if t := strings.Join(between, ""); g > 0 && strings.Contains(t, "|") && strings.Trim(t, " \t|") == "" {
					g = groups[g-1] // joined to the link before
				}
				if sim.counting() {
					plainSites = append(plainSites, sim.origins.site(s, p, i, 0))
				}
				links = append(links, shown(e.chosen(parseLink(pc.text))))
				groups = append(groups, g)
				between = between[:0]
			}
		case "macro":
			name, rest := macroName(pc.text)
			if x, ok := printed(pc.text); ok {
				if !active() || silent > 0 {
					continue
				}
				c, err := ParseCond(x)
				if err != nil {
					return r, malformed("a bad expression", "passage %q: <<%s>>: %v", clip(p.Name), clip(strings.TrimSpace(pc.text)), err)
				}
				if ref, ok := c.n.(varRef); ok && !ref.set(e) {
					continue // a variable never set prints as nothing, as an app has it
				}
				line.WriteString(Format(c.n.eval(e)))
				continue
			}
			switch name {
			case "if":
				c, err := ParseCond(rest)
				if err != nil {
					return r, malformed("a bad expression", "passage %q: <<if %s>>: %v", clip(p.Name), clip(rest), err)
				}
				on := active() && truthy(c.n.eval(e))
				stack = append(stack, frame{Outer: active(), On: on, Taken: on})
			case "elseif":
				if len(stack) == 1 {
					return r, malformed("an unbalanced <<if>>", "passage %q: <<elseif>> with no <<if>>", clip(p.Name))
				}
				f := &stack[len(stack)-1]
				c, err := ParseCond(rest)
				if err != nil {
					return r, malformed("a bad expression", "passage %q: <<elseif %s>>: %v", clip(p.Name), clip(rest), err)
				}
				f.On = f.Outer && !f.Taken && truthy(c.n.eval(e))
				f.Taken = f.Taken || f.On
			case "else":
				if len(stack) == 1 {
					return r, malformed("an unbalanced <<if>>", "passage %q: <<else>> with no <<if>>", clip(p.Name))
				}
				f := &stack[len(stack)-1]
				f.On = f.Outer && !f.Taken
				f.Taken = true
			case "endif":
				if len(stack) == 1 {
					return r, malformed("an unbalanced <<if>>", "passage %q: <<endif>> with no <<if>>", clip(p.Name))
				}
				stack = stack[:len(stack)-1]
			case "silently":
				silent++
			case "endsilently":
				if silent > 0 {
					silent--
				}
			case "set":
				if !active() {
					continue
				}
				sets, err := ParseSet(rest)
				if err != nil {
					return r, malformed("a bad expression", "passage %q: <<set %s>>: %v", clip(p.Name), clip(rest), err)
				}
				for _, a := range sets {
					a.apply(e)
				}
			case "choice":
				if !active() {
					continue
				}
				for j, m := range macroOrLink.FindAllStringSubmatch(rest, -1) {
					if m[2] != "" {
						if sim.counting() {
							choiceSites = append(choiceSites, sim.origins.site(s, p, i, j))
						}
						l := shown(e.chosen(parseLink(m[2])))
						l.Choice = true
						links = append(links, l)
						groups = append(groups, len(groups))
					}
				}
			case "slow", "endslow", "fast", "endfast":
				// Alone on its line, as the apps' engine reads it, the pace
				// of the lines after it; anywhere else, nothing.
				if active() && rest == "" && aloneOnLine(pcs, i) {
					switch name {
					case "slow", "endslow":
						slow = name == "slow"
					default:
						fast = name == "fast"
					}
				}
			case "beat": // <<beat 6s>>: the next line comes at least that long after the one before
				if d, ok := beatOf(rest); ok && active() && silent == 0 {
					flush()
					beat = max(beat, d)
				}
			case "typing": // <<typing 1.1s after 3s>>: the next line comes 3s idle, then 1.1s "typing…", after the one before
				if spans, ok := typingOf(rest); ok && active() && silent == 0 {
					flush()
					typing = spans
				}
			case "countdown": // <<countdown ms>>: the seconds left, one line a second, down to 0
				ms, err := strconv.Atoi(strings.TrimSpace(rest))
				if !active() || silent > 0 || err != nil || ms < 0 || ms > maxCountdown {
					continue
				}
				flush()
				for n := (ms + 900) / 1000; n >= 0; n-- {
					ticks = append(ticks, len(r.Lines))
					add(strconv.Itoa(n))
				}
			case "picturedecision":
				if !active() || silent > 0 {
					continue
				}
				key, ok := pictureDecisionVariable(rest)
				if !ok {
					return r, malformed("invalid picture decision", "a picture decision needs a temporary variable")
				}
				if !interactive {
					// Existing analysis and conversion render as if the picture was accepted.
					e.temp[key] = 1.0
					continue
				}
				flush()
				if !r.PictureOffers[len(r.Lines)-1] {
					// The offered content is unavailable.
					e.temp[key] = 0.0
					continue
				}
				r.Decision = &PictureDecision{
					Position: i + 1, Line: len(r.Lines) - 1, Body: sha256.Sum256([]byte(body)), Variable: key,
					Temporary: e.temp, Stack: stack, Links: links, Groups: groups,
					Between: between, Input: input, Marked: marked, Open: open, Said: said,
					Beat: beat, Slow: slow, Fast: fast, Cut: cut, Typing: typing,
				}
				break pieces

			case "thought":
				if active() && silent == 0 {
					thought = true
				}
			case "unnamed":
				if active() && silent == 0 {
					unnamed = true
				}
			case "offertext":
				if active() && silent == 0 {
					offeredContent = true
				}
			case "picturerequest":
				if active() && silent == 0 && (interactive || (s.Picture != nil && s.Picture.Open != nil)) {
					request = strings.TrimSpace(rest)
				}
			case "img", "offerimg": // <<img NAME>>: the line shows the package's picture NAME
				if sim != nil && sim.chat != nil && active() && silent == 0 {
					line.WriteString(chatMacro(name, rest))
				} else if file := imgName(rest); file != "" && active() && silent == 0 && s.Picture != nil && s.Picture.Open != nil {
					img, offeredContent = file, name == "offerimg"
				}
			case "audio": // <<audio NAME>>: the line plays the package's sound clip NAME
				if sim != nil && sim.chat != nil && active() && silent == 0 {
					line.WriteString(chatMacro(name, rest))
				} else if file := imgName(rest); file != "" && active() && silent == 0 && s.Sound != nil && s.Sound.Open != nil {
					audio = file
				}
			case "d": // <<d id>>…<<endd>>: the line is id's
				if active() && silent == 0 {
					said = strings.ToLower(strings.TrimSpace(rest))
				}
			case "textinput":
				in, ok := parseInput(rest)
				if !active() || silent > 0 || input != nil || !ok || s.NeverAsk[in.Var] {
					continue // one never asked for, or in <<silently>>, is left out, as if declined
				}
				// The line's text so far asks; the rest of it frames the answer.
				ask, _, _ := spoken(line.String(), open)
				line.Reset()
				if sim != nil && sim.chat != nil {
					var marks []string
					marks, ask = chatFiles(ask)
					for _, m := range marks {
						add(m)
					}
				}
				in.Ask = strings.TrimSpace(ask)
				in.Text = shown(Link{Text: in.Text, Target: in.Target}).Text
				input, asking = &in, true
			default:
				// A macro of the story's app, run from its code (Macros).
				if m := s.Macros[name]; m != nil && active() {
					if n, ok := macroArg(rest, e); ok {
						m(v, n) // one that can't be run changes nothing; Check reports it
					}
				}
			}
			// Other macros are left out: they show nothing here.
		}
	}
	flush() // an <<if>> with no <<endif>> ends with the passage, as an app reads it; the checker reports it
	r.Ticks = ticks
	s.picture(&r, &paces, &beats, &waits, pictured, v)
	defer func() { // each line's pace, least wait and own wait, the delay's own busy line's 1 and none
		if err == nil && slices.ContainsFunc(paces, func(x float64) bool { return x != 1 }) {
			res.Pace = append(paces, slices.Repeat([]float64{1}, max(len(res.Lines)-len(paces), 0))...)[:len(res.Lines)]
		}
		if err == nil && slices.ContainsFunc(beats, func(d time.Duration) bool { return d > 0 }) {
			res.Beats = append(beats, make([]time.Duration, max(len(res.Lines)-len(beats), 0))...)[:len(res.Lines)]
		}
		if err == nil && slices.ContainsFunc(waits, func(w []Span) bool { return w != nil }) {
			res.Waits = append(waits, make([][]Span, max(len(res.Lines)-len(waits), 0))...)[:len(res.Lines)]
		}
	}()
	if r.Decision != nil {
		return r, nil
	}
	if marked >= 0 { // an end marker: the links after it aren't taken
		links, groups = links[:marked], groups[:marked]
	}
	if input != nil { // a typed answer is asked, whatever links the passage has
		r.Input = input
		return r, nil
	}
	var choices, plain []Link
	for _, l := range links {
		if l.Choice {
			choices = append(choices, l)
		} else {
			plain = append(plain, l)
		}
	}
	if s.Joined && len(choices) == 0 && len(links) > 0 {
		// Only links joined on one line are a choice: the first link
		// taken, or the first joined ones, win.
		n := 1
		for n < len(links) && groups[n] == groups[0] {
			n++
		}
		if plain = links[:1]; n > 1 {
			choices = links[:n]
			choiceSites = plainSites
		}
	}
	if len(choices) > 0 {
		sim.offered(choiceSites, len(choices))
		r.Choices = choices
		return r, nil
	}
	for _, l := range plain {
		if d, ok, _ := delayLink(l.Text); ok {
			if len(ticks) > 1 { // the countdown's seconds pass in the delay after it, as the app counts down while it waits
				d = max(d-time.Duration(len(ticks)-1)*time.Second, 0)
			}
			r.Delay, r.Next = d, l.Target
			if _, end := s.Ending(p.Name); l.Reply != "" && !end { // the busy line it shows, in brackets like any; none at a listed ending, which doesn't wait
				r.Lines = append(r.Lines, "["+l.Reply+"]")
				r.OwnBusy = true
			}
			return r, nil
		}
	}
	switch len(plain) {
	case 0:
		r.End = true
	case 1:
		r.Next = plain[0].Target
	default:
		sim.offered(plainSites, len(plain))
		r.Choices = plain
	}
	return r, nil
}

// maxCountdown is the longest <<countdown>>, in milliseconds: an hour.
const maxCountdown = 3600 * 1000

// beatOf is a <<beat>>'s length: a delay, as a delay link writes it,
// of a second to an hour.
func beatOf(arg string) (time.Duration, bool) {
	d, err := parseDelay(arg, 100*time.Millisecond)
	return d, err == nil && d <= time.Hour
}

// typingOf is a <<typing>>'s wait, "TYPING" or "TYPING after IDLE",
// each a delay as a delay link writes it, of 0 to an hour: the IDLE
// span, then the TYPING one, each left out if 0; never nil.
func typingOf(arg string) ([]Span, bool) {
	t, idle, after := strings.Cut(strings.ToLower(arg), "after")
	typed, err := parseDelay(t, 0)
	if err != nil || typed > time.Hour {
		return nil, false
	}
	var before time.Duration
	if after {
		if before, err = parseDelay(idle, 0); err != nil || before > time.Hour {
			return nil, false
		}
	}
	spans := []Span{}
	if before > 0 {
		spans = append(spans, Span{D: before})
	}
	if typed > 0 {
		spans = append(spans, Span{D: typed, Typing: true})
	}
	return spans, true
}

// aloneOnLine reports whether pcs[i], a macro, is alone on its line,
// spaces aside.
func aloneOnLine(pcs []piece, i int) bool {
	before := i == 0 || pcs[i-1].kind == "text" && strings.HasSuffix(strings.TrimRight(pcs[i-1].text, " \t"), "\n")
	after := i == len(pcs)-1 || pcs[i+1].kind == "text" && (strings.HasPrefix(strings.TrimLeft(pcs[i+1].text, " \t"), "\n") ||
		i+1 == len(pcs)-1 && strings.TrimSpace(pcs[i+1].text) == "")
	return before && after
}

// macroArg is a code macro's argument, rest: a whole number, or an
// expression whose value is one.
func macroArg(rest string, e env) (int, bool) {
	if n, err := strconv.Atoi(strings.TrimSpace(rest)); err == nil {
		return n, true
	}
	c, err := ParseCond(rest)
	if err != nil {
		return 0, false
	}
	val := c.n.eval(e)
	if t, ok := val.(string); ok && !decimal.MatchString(strings.TrimSpace(t)) {
		return 0, false // not a number, as Integer.parseInt has it
	}
	x := num(val)
	if x != math.Trunc(x) || math.Abs(x) > math.MaxInt32 {
		return 0, false
	}
	return int(x), true
}

// picture gives r's lines at, each one that shows a picture, the
// picture Picture chooses for v, as the passage ends; if it chooses
// none, each is its text alone, or, with no text and no clip, left out, with its pace,
// the places of the lines after it in r's pictures, voices, player's
// lines and ticks moved up to match.
func (s *Story) picture(r *Result, paces *[]float64, beats *[]time.Duration, waits *[][]Span, at []int, v Vars) {
	if len(at) == 0 {
		return
	}
	if s.Picture.Choose != nil {
		if file, err := s.Picture.Choose(v); err == nil && file != "" {
			if r.Pictures == nil {
				r.Pictures = map[int]string{}
			}
			for _, i := range at {
				r.Pictures[i] = file
			}
			return
		}
	}
	for _, k := range slices.Backward(at) {
		if _, sound := r.Audio[k]; r.Lines[k] == "" && !sound {
			r.Lines, *paces = slices.Delete(r.Lines, k, k+1), slices.Delete(*paces, k, k+1)
			if k+1 < len(*beats) { // its beat goes to the line after it
				(*beats)[k+1] = max((*beats)[k+1], (*beats)[k])
			}
			*beats = slices.Delete(*beats, k, k+1)
			if k+1 < len(*waits) && (*waits)[k+1] == nil { // and its own wait, if it has none
				(*waits)[k+1] = (*waits)[k]
			}
			*waits = slices.Delete(*waits, k, k+1)
			r.Pictures = shifted(r.Pictures, k)
			r.Audio = shifted(r.Audio, k)
			r.PictureOffers = shifted(r.PictureOffers, k)
			r.PictureRequests = shifted(r.PictureRequests, k)
			r.Player = shifted(r.Player, k)
			r.Thoughts = shifted(r.Thoughts, k)
			r.Unnamed = shifted(r.Unnamed, k)
			r.Voices = shifted(r.Voices, k)
			for i, n := range r.Ticks {
				if n > k {
					r.Ticks[i] = n - 1
				}
			}
		}
	}
}

// shifted is m, a map by place in a passage's lines, with line k left
// out: the lines after it one place earlier.
func shifted[T any](m map[int]T, k int) map[int]T {
	if len(m) == 0 {
		return m
	}
	out := make(map[int]T, len(m))
	for i, x := range m {
		switch {
		case i < k:
			out[i] = x
		case i > k:
			out[i-1] = x
		}
	}
	return out
}

// imgName is the picture an <<img>>'s argument names: a name with no
// space, or one in double quotes; "" if it names none.
func imgName(arg string) string {
	arg = strings.TrimSpace(arg)
	if q, ok := strings.CutPrefix(arg, dquote); ok {
		if name, ok := strings.CutSuffix(q, dquote); ok {
			return strings.TrimSpace(name)
		}
		return ""
	}
	if strings.ContainsFunc(arg, unicode.IsSpace) {
		return ""
	}
	return arg
}

// dquote is a double quote, which may wrap an <<img>>'s name.
const dquote = "\""

// entities is t with its HTML entities, as an app's HTML text shows
// them: &amp; &lt; &gt; &quot; &apos; &nbsp; and numbered ones, &#39; or
// &#x27;; any other is left as written.
func entities(t string) string {
	if !strings.Contains(t, "&") {
		return t
	}
	return entity.ReplaceAllStringFunc(t, func(m string) string {
		name := m[1 : len(m)-1]
		if r, ok := namedEntities[strings.ToLower(name)]; ok {
			return r
		}
		var n uint64
		var err error
		if h, ok := strings.CutPrefix(strings.ToLower(name), "#x"); ok {
			n, err = strconv.ParseUint(h, 16, 32)
		} else {
			n, err = strconv.ParseUint(name[1:], 10, 32)
		}
		if err != nil || n == 0 || !utf8.ValidRune(rune(n)) {
			return m
		}
		return string(rune(n))
	})
}

// entity is an HTML entity, named or numbered.
var entity = regexp.MustCompile(`&(?:[A-Za-z]+|#[0-9]{1,7}|#[xX][0-9A-Fa-f]{1,6});`)

// namedEntities are the named entities entities shows.
var namedEntities = map[string]string{"amp": "&", "lt": "<", "gt": ">", "quot": `"`, "apos": "'", "nbsp": "\u00a0"}

// scanLinks is every link in body, whatever branch it is in: for the
// checker and for finding the endings. A <<choice>>'s links are marked;
// an either( … ) link is one link to each of its passages.
func scanLinks(body string) []Link {
	var out []Link
	add := func(l Link) {
		for _, t := range l.Targets() {
			c := l
			c.Target = t
			out = append(out, c)
		}
	}
	for _, pc := range splitShared(body) {
		switch pc.kind {
		case "link":
			add(parseLink(pc.text))
		case "macro":
			switch name, rest := macroName(pc.text); name {
			case "choice":
				for _, m := range macroOrLink.FindAllStringSubmatch(rest, -1) {
					if m[2] != "" {
						l := parseLink(m[2])
						l.Choice = true
						add(l)
					}
				}
			case "textinput":
				if in, ok := parseInput(rest); ok {
					add(Link{Text: in.Text, Target: in.Target})
				}
			}
		}
	}
	return out
}
