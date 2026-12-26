package story

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"math/rand/v2"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// The chat format: a story whose lines are messages, "Alice: text", and
// bracket lines, "[picture gate.png]", the same whether it is written in
// Twee or ink. ChatEngine plays it; a ChatSource gives it the lines,
// Twee's (chattwee.go) or a compiled ink story's. See docs/FORMAT.md.

// ChatFormat is a chat story's own settings.
type ChatFormat struct {
	Countdown  bool `json:",omitempty"` // "show countdown: on"
	TimeAway   bool `json:",omitempty"` // "show time away: on"
	SkipDelays bool `json:",omitempty"` // "skip delays: on": each wait at most maxSkipped
	// Reminders is how long after a question is asked each reminder of it
	// comes, in order, by "reminders: 1h, 24h"; none for "reminders: off".
	Reminders    []time.Duration `json:",omitempty"`
	badReminders string          // the setting "reminders", if it is unreadable
	// Music is the file that plays over and over under the story, by
	// "music: rain.mp3", until a [music …] line says otherwise.
	Music string `json:",omitempty"`
	// skin is the settings of its look, each its key and value, for a
	// player that has skins; Check looks at them (chatcheck.go).
	skin [][2]string
}

// chatSkinKey is the settings of a story's look.
var chatSkinKey = regexp.MustCompile(`^(?:skin(?: name)?|bubbles|pictures|(?:text|title) font|(?:message|sent|choice) sound|layout|(?:light|dark) .+)$`)

// chatReminders are the times of a story that gives none, and
// maxChatReminders is the most one can give.
var chatReminders = []time.Duration{time.Hour, 24 * time.Hour}

const maxChatReminders = 10

// setReminders reads the setting "reminders": "off", or lengths of a
// minute or more, a comma between two. One it can't read leaves the
// times as they are without it.
func (c *ChatFormat) setReminders(v string) {
	c.Reminders, c.badReminders = slices.Clone(chatReminders), ""
	if v == "" || strings.EqualFold(v, "on") {
		return
	}
	if strings.EqualFold(v, "off") {
		c.Reminders = nil
		return
	}
	var at []time.Duration
	for l := range strings.SplitSeq(v, ",") {
		d, ok := chatSpan(strings.TrimSpace(l))
		if !ok || d < time.Minute {
			c.badReminders = v
			return
		}
		at = append(at, d)
	}
	slices.Sort(at)
	if at = slices.Compact(at); len(at) > maxChatReminders {
		c.badReminders = v
		return
	}
	c.Reminders = at
}

// maxSkipped is the longest wait of a story with "skip delays: on".
const maxSkipped = 5 * time.Second

// ChatSource is a chat story as written: its lines, and how to play them.
type ChatSource interface {
	// Digest is a hash of the story: a play saved by one with another is
	// carried over (Carry).
	Digest() string
	// Open starts a play, whose random picks follow seed, with the kept
	// variables as given.
	Open(seed uint64, kept Vars) (ChatScript, error)
	// Restore is the play Save saved, of a story with the same Digest.
	Restore(b []byte) (ChatScript, error)
	// Lines are the story's lines as written, Unknown for what only
	// playing shows.
	Lines() []ChatLine
	// Offers are the texts of the choices written in the story.
	Offers() []ChatLine
	// Sites are the ids of what a play can offer, for Offered.
	Sites() []string
	// Check is what is wrong with the story as its format has it.
	Check(each bool) []string
	// HasVar reports whether an [ask] can keep its answer in name.
	HasVar(name string) bool
}

// ChatScript is one play of a ChatSource.
type ChatScript interface {
	// Next is the next line, blank ones left out; ok is false at choices
	// and at the end.
	Next() (line string, ok bool, err error)
	Choices() []Link // each its Text, and its Reply, if it has one of its own
	Choose(i int) error
	// Offered is which of the source's Sites the Choices are.
	Offered() []string
	// Set gives variable name the reader's answer, just after Next gave
	// the [ask] line for it.
	Set(name, value string) error
	// Kept is the named variables' values, Rekeep gives them others.
	Kept(names []string) Vars
	Rekeep(kept Vars) error
	Clone() ChatScript
	Save() ([]byte, error)
}

// ChatLine is a line of a chat story as written, and where it is.
type ChatLine struct{ Where, Text string }

// Unknown stands in a ChatLine for text only playing shows.
const Unknown = "\x01"

// chatMark brackets, first in a line, what an <<img>> or <<audio>> of a
// Twee chat story shows, "picture gate.png": a character no text has.
const chatMark = "\uFDD0"

// chatSpace is a space in a line, no-break ones and the like too, as the
// web player's \s has them; chatTrim cuts them off its ends.
const chatSpace = `[\s\p{Z}\x{FEFF}]`

func chatTrim(line string) string {
	return strings.TrimFunc(line, func(r rune) bool { return unicode.IsSpace(r) || r == 0xFEFF })
}

var (
	chatMarked = regexp.MustCompile(chatMark + "(picture|voice) ([^" + chatMark + "]*)" + chatMark)
	// chatNamed is a line and the name before its colon, a speaker's only
	// if it is chatMe or in the cast: the space after the colon can be
	// missing, and all that follows it, as where a condition doesn't hold.
	chatNamed = regexp.MustCompile(`^([^:\[\]]{1,40}):` + chatSpace + `*(.*)$`)
)

// chatMacro is the mark of a macro, name and its argument rest, that
// shows a file as [picture …] or [voice …] does; "" for any other.
func chatMacro(name, rest string) string {
	kind := map[string]string{"img": "picture", "audio": "voice"}[name]
	file := imgName(rest)
	if kind == "" || file == "" {
		return ""
	}
	return chatMark + kind + " " + file + chatMark
}

// chatFiles is the marks in line, pictures first, and line without them.
func chatFiles(line string) (marks []string, rest string) {
	if !strings.Contains(line, chatMark) {
		return nil, line
	}
	marks = chatMarked.FindAllString(line, -1)
	slices.SortStableFunc(marks, func(a, b string) int { return strings.Compare(a[:len(chatMark)+1], b[:len(chatMark)+1]) }) // (picture, voice), each kind as written
	return marks, strings.TrimSpace(chatMarked.ReplaceAllString(line, ""))
}

// chatFileLines is the lines that show marks' files, one each: the first
// says text, whoever speaks it, and the rest are from the same person.
func chatFileLines(marks []string, text string) []string {
	out := slices.Clone(marks)
	m := chatNamed.FindStringSubmatch(text)
	for i := range out {
		if i == 0 {
			out[i] += text
		} else if m != nil && strings.TrimSpace(m[1]) == chatMe { // a line with no name is from who spoke last, never the reader
			out[i] += chatMe + ":"
		}
	}
	return out
}

// chatEvent is a chat story's line, read.
type chatEvent struct {
	kind   string // a bracket line's keyword; "say", "joined", "left", "status"
	who    string // the speaker, chatMe the reader; "" for none
	text   string // the message, caption, place, title, label or status
	file   string // a picture's, voice message's or video's
	name   string // an [ask]'s variable; whose a [profile] is
	people []string
	wait   time.Duration // a wait's, or how far the story's clock moves
	waits  bool          // a status that ends in a length
	once   bool          // a [music]'s, played once; one with no file is silence
	clock  int           // a [time]'s, in minutes
}

// chatMe is the reader's name before their own lines.
const chatMe = "Me"

var (
	// chatSpeaker is a line perhaps with a speaker nobody knows, for Check:
	// a time or a web address has no space after its colon.
	chatSpeaker  = regexp.MustCompile(`^([^:\[\]]{1,40}):` + chatSpace + `+(.+)$`)
	chatLength   = regexp.MustCompile(`^(?:[0-9]+(?:\.[0-9]+)?[smhd])+$`)
	chatTime     = regexp.MustCompile(`^([01]?[0-9]|2[0-3]):([0-5][0-9])$`)
	chatAsk      = regexp.MustCompile(`^\$?([A-Za-z_][A-Za-z0-9_]*)(?:` + chatSpace + `+(.+))?$`)
	chatAskLine  = regexp.MustCompile(`^` + chatSpace + `*\[ask \$?([A-Za-z_][A-Za-z0-9_]*)(?:` + chatSpace + `+(.+))?\]` + chatSpace + `*$`)
	chatAskVar   = regexp.MustCompile(`^(` + chatSpace + `*\[ask )\$`)
	chatKeywords = []string{"picture", "voice", "video", "location", "chat", "group", "delay", "day", "time", "later",
		"question", "ask", "checkpoint", "ending", "music", "profile"}
)

// chatSpan is a length as a bracket line writes it: 5s, 20m, 3h, 1h30m, 1d.
func chatSpan(s string) (time.Duration, bool) {
	if !chatLength.MatchString(s) {
		return 0, false
	}
	d, err := parseDelay(s, 0)
	return d, err == nil
}

// chatMusic reports whether file is named as music is.
func chatMusic(file string) bool {
	return len(file) > len(".mp3") && strings.EqualFold(file[len(file)-len(".mp3"):], ".mp3")
}

// chatPick is a choice that is a picture: "picture gate.png", or with a
// caption, "picture gate.png: Our gate".
var chatPick = regexp.MustCompile(`(?i)^picture` + chatSpace + `+([^:\[\]]+\.(?:png|jpe?g))` + chatSpace + `*(?::` + chatSpace + `*(.*))?$`)

// chatFace is whose a [profile] line is, and the picture after the name.
var chatFace = regexp.MustCompile(`(?i)^(.*[^\s\p{Z}\x{FEFF}])` + chatSpace + `+([^\s\p{Z}\x{FEFF}]+\.(?:png|jpe?g))$`)

// pickOf is the file and caption of a choice that is a picture.
func pickOf(text string) (file, caption string, ok bool) {
	m := chatPick.FindStringSubmatch(strings.TrimSpace(text))
	if m == nil {
		return "", "", false
	}
	return m[1], strings.TrimSpace(m[2]), true
}

// pickLabels are what the choices texts are called: each its own text; a
// picture "📷" and its caption, or, of several with none, its number.
func pickLabels(texts []string) []string {
	bare, n := 0, 0
	for _, t := range texts {
		if _, caption, ok := pickOf(t); ok && caption == "" {
			bare++
		}
	}
	out := slices.Clone(texts)
	for i, t := range texts {
		_, caption, ok := pickOf(t)
		switch {
		case !ok:
		case caption != "":
			out[i] = "📷 " + caption
		case bare == 1:
			out[i] = "📷"
		default:
			n++
			out[i] = fmt.Sprintf("📷 %d", n)
		}
	}
	return out
}

// readChat reads a line of a chat story; cast tells who can speak, and
// chats are the groups that can have a [profile] too.
func readChat(line string, cast func(string) bool, chats ...string) chatEvent {
	line = chatTrim(line)
	if at := chatMarked.FindStringSubmatchIndex(line); at != nil && at[0] == 0 { // <<img gate.png>>, <<audio steps.mp3>>
		e := chatEvent{kind: line[at[2]:at[3]], file: line[at[4]:at[5]], text: strings.TrimSpace(line[at[1]:])}
		if m := chatNamed.FindStringSubmatch(e.text); m != nil {
			if name := strings.TrimSpace(m[1]); name == chatMe || cast(name) {
				e.who, e.text = name, strings.TrimSpace(m[2])
			}
		}
		return e
	}
	who := ""
	if m := chatNamed.FindStringSubmatch(line); m != nil {
		if name := strings.TrimSpace(m[1]); name == chatMe || cast(name) {
			who, line = name, strings.TrimSpace(m[2])
		}
	}
	say := chatEvent{kind: "say", who: who, text: line}
	if !Bracketed(line) {
		return say
	}
	in := strings.TrimSpace(line[1 : len(line)-1])
	word, rest, _ := strings.Cut(in, " ")
	rest = strings.TrimSpace(rest)
	title, after, colon := strings.Cut(rest, ":")
	title, after = strings.TrimSpace(title), strings.TrimSpace(after)
	if rest != "" {
		switch word {
		case "picture", "voice", "video":
			return chatEvent{kind: word, who: who, file: title, text: after}
		case "location":
			return chatEvent{kind: word, who: who, text: rest}
		}
	}
	if who != "" { // any other line of a speaker's is what they say
		return say
	}
	if rest != "" {
		switch word {
		case "chat":
			return chatEvent{kind: word, text: rest}
		case "group":
			e := chatEvent{kind: word, text: title}
			if colon {
				for n := range strings.SplitSeq(after, ",") {
					if n = strings.TrimSpace(n); n != "" {
						e.people = append(e.people, n)
					}
				}
			}
			return e
		case "delay", "later":
			d, _ := chatSpan(rest) // Check says so where it is none
			return chatEvent{kind: word, wait: d}
		case "time":
			if m := chatTime.FindStringSubmatch(rest); m != nil {
				h, _ := strconv.Atoi(m[1])
				min, _ := strconv.Atoi(m[2])
				return chatEvent{kind: word, clock: h*60 + min}
			}
		case "day", "question", "checkpoint":
			return chatEvent{kind: word, text: rest}
		case "ask":
			if m := chatAsk.FindStringSubmatch(rest); m != nil {
				return chatEvent{kind: word, name: m[1], text: strings.TrimSpace(m[2])}
			}
		case "ending":
			return chatEvent{kind: word, name: title, text: after}
		case "music":
			file, once := strings.CutSuffix(rest, " once")
			if file = strings.TrimSpace(file); chatMusic(file) {
				return chatEvent{kind: word, file: file, once: once}
			}
			if rest == "off" {
				return chatEvent{kind: word}
			}
		case "profile": // what it doesn't name stays as it was
			e := chatEvent{kind: word, name: title, text: after}
			if m := chatFace.FindStringSubmatch(title); m != nil {
				e.name, e.file = m[1], m[2]
			}
			if (colon || e.file != "") && (cast(e.name) || slices.Contains(chats, e.name)) {
				return e
			}
		}
	}
	for _, move := range []string{"joined", "left"} {
		if name, ok := strings.CutSuffix(in, " "+move); ok && (move == "joined" || cast(strings.TrimSpace(name))) {
			return chatEvent{kind: move, name: strings.TrimSpace(name), text: in}
		}
	}
	e := chatEvent{kind: "status", text: in}
	if i := strings.LastIndex(in, " "); i > 0 {
		if d, ok := chatSpan(in[i+1:]); ok {
			e.text, e.wait, e.waits = strings.TrimSpace(in[:i]), d, true
		}
	}
	return e
}

// ChatEngine is the Engine of a story in the chat format.
type ChatEngine struct {
	src    ChatSource
	conf   ChatFormat
	kept   []string // the variables the story keeps
	cast   []string // who the story's [chat], [group] and [joined] lines name
	chats  []string // the chats it opens
	ends   []string // its endings' titles
	labels []string // its checkpoints'
	pics   []string // its pictures, voice messages and videos
	voices []string
	videos []string
	// Media says what is wrong with a file of the story's, "picture",
	// "voice", "video" or "music", for Check; "" if nothing. Nil if the story has
	// no media folder.
	Media func(kind, file string) string
	// Lang is the story's language, by its code, for the words of its
	// own busy line (chatBusy); "" is English.
	Lang string
	// quiet and always are StorySettings' "busy: own only" and "busy:
	// every delay".
	quiet, always bool
}

var _ Engine = (*ChatEngine)(nil)

// NewChat is a story in the chat format from src, with settings, each a
// line as StorySettings has it.
func NewChat(title string, settings []string, src ChatSource) *Story {
	s := &Story{Title: title, Start: EngineStart, Passages: map[string]*Passage{}, chat: true}
	s.chatConf.setReminders("")
	s.Checkpoints = []Link{{Text: startLabel, Target: s.Start}}
	for _, l := range settings {
		s.setting(l)
	}
	s.chatEngine(src)
	return s
}

// chatEngine makes s, a story in the chat format, play src.
func (s *Story) chatEngine(src ChatSource) {
	s.Chat = &s.chatConf
	e := &ChatEngine{src: src, conf: s.chatConf, kept: s.Kept, quiet: s.BusyOwn, always: s.BusyAlways}
	groups := map[string]bool{}
	add := func(list *[]string, name string) {
		if name != "" && !strings.Contains(name, Unknown) && !slices.Contains(*list, name) {
			*list = append(*list, name)
		}
	}
	nobody := func(string) bool { return false }
	lines := src.Lines()
	for _, l := range lines {
		switch ev := readChat(l.Text, nobody); ev.kind {
		case "group":
			groups[ev.text] = true
			add(&e.chats, ev.text)
			for _, n := range ev.people {
				add(&e.cast, n)
			}
		case "joined":
			add(&e.cast, ev.name)
		}
	}
	for _, l := range lines {
		if ev := readChat(l.Text, nobody); ev.kind == "chat" {
			add(&e.chats, ev.text)
			if !groups[ev.text] {
				add(&e.cast, ev.text)
			}
		}
	}
	for _, l := range lines {
		switch ev := readChat(l.Text, e.speaks); ev.kind {
		case "picture":
			add(&e.pics, ev.file)
		case "voice":
			add(&e.voices, ev.file)
		case "video":
			add(&e.videos, ev.file)
		case "ending":
			add(&e.ends, ev.name)
		case "checkpoint", "day":
			add(&e.labels, ev.text)
		}
	}
	for _, l := range src.Offers() {
		if file, _, ok := pickOf(l.Text); ok {
			add(&e.pics, file)
		}
	}
	for _, t := range e.ends {
		s.Ends = append(s.Ends, Link{Text: t, Target: chatEnd + t})
	}
	s.BusyOwn, s.BusyAlways = true, false
	s.Engine = e
}

// speaks reports whether name is one the story gives a speaker.
func (e *ChatEngine) speaks(name string) bool { return slices.Contains(e.cast, name) }

// chatEnd starts an ending's id, then its title: "" for an end with no
// [ending] line.
const chatEnd = "\x01end:"

// chatStep is a step of a play's way through its story: a choice taken,
// an answer typed, a number of waits and cuts gone past, or a checkpoint
// gone back to, with what the story kept since.
type chatStep struct {
	Choice int    `json:"c,omitempty"` // from 1
	Text   string `json:"t,omitempty"` // the choice's text
	Of     int    `json:"o,omitempty"` // how many were on offer, if another has that text too
	Answer string `json:"a,omitempty"`
	Goes   int    `json:"g,omitempty"`
	Mark   string `json:"m,omitempty"` // the checkpoint's label
	Nth    int    `json:"n,omitempty"` // and how many are passed before it since the last choice, answer or going back
	Kept   Vars   `json:"k,omitempty"`
}

// chatState is a play of a chat story, its State.
type chatState struct {
	Digest string              `json:"d"`
	Seed   uint64              `json:"seed"`
	Start  Vars                `json:"start,omitempty"` // the kept variables brought into it
	Path   []chatStep          `json:"path,omitempty"`
	Script json.RawMessage     `json:"s"`
	Open   []string            `json:"open,omitempty"` // the choices on offer
	Ask    string              `json:"ask,omitempty"`  // the variable of the question on offer
	Mark   string              `json:"mark,omitempty"` // the checkpoint the next Step enters
	Chat   string              `json:"chat,omitempty"` // the chat its lines are in
	Last   string              `json:"last,omitempty"` // who spoke last
	Told   bool                `json:"told,omitempty"` // a status was shown since anyone but the reader spoke
	Groups map[string][]string `json:"groups,omitempty"`
	Day    string              `json:"day,omitempty"`
	Dawn   string              `json:"dawn,omitempty"`   // the day the next Step opens with, at Mark
	Begun  bool                `json:"begun,omitempty"`  // a message was shown
	Clock  int                 `json:"clock,omitempty"`  // the story's own, in seconds from its first midnight
	Passed int                 `json:"passed,omitempty"` // the checkpoints passed, as a chatStep's Nth

	script ChatScript
}

// chatBudget is the most lines one Step reads.
const chatBudget = 10000

// Step is Engine's.
func (e *ChatEngine) Step(state []byte, target string, vars Vars) (Turn, error) {
	st, err := e.enter(state, target, vars)
	if err != nil {
		return Turn{}, err
	}
	t, _, err := e.play(st, target, vars)
	return t, err
}

// enter is the play saved as state, on this build, or a new one.
func (e *ChatEngine) enter(state []byte, target string, vars Vars) (*chatState, error) {
	if state == nil || target == EngineStart {
		return e.start(rand.Uint64(), vars)
	}
	st, err := e.load(state)
	if err == nil && st.Digest != e.src.Digest() {
		var exact bool
		if st, exact, _ = e.replay(st); !exact {
			err = ErrChanged
		}
	}
	return st, err
}

// start is a new play.
func (e *ChatEngine) start(seed uint64, kept Vars) (*chatState, error) {
	kept = keptOf(e.kept, kept)
	script, err := e.src.Open(seed, kept)
	if err != nil {
		return nil, err
	}
	return &chatState{Digest: e.src.Digest(), Seed: seed, Start: kept, script: script}, nil
}

// load reads state; the script of one of another build is left out.
func (e *ChatEngine) load(state []byte) (*chatState, error) {
	st := &chatState{}
	if err := json.Unmarshal(state, st); err != nil {
		return nil, malformed("a saved play that can't be read", "a saved play of a chat story: %v", err)
	}
	if st.Digest != e.src.Digest() {
		return st, nil
	}
	var err error
	st.script, err = e.src.Restore(st.Script)
	return st, err
}

// save is st as Step gives it out.
func (st *chatState) save() ([]byte, error) {
	b, err := st.script.Save()
	if err != nil {
		return nil, err
	}
	st.Script = b
	return json.Marshal(st)
}

// play takes target from st and reads on to where the play next stops:
// the Turn, and which of the story's Sites it offers.
func (e *ChatEngine) play(st *chatState, target string, vars Vars) (Turn, []string, error) {
	said, label := "", "" // the choice taken, as the story has it and as its button does
	switch i, isChoice := choiceOf(target); {
	case target == EngineStart:
	case isChoice:
		if i >= len(st.Open) {
			return Turn{}, nil, ErrChanged
		}
		said, label, st.Passed = st.Open[i], pickLabels(st.Open)[i], 0
		step := chatStep{Choice: i + 1, Text: said}
		if slices.Index(st.Open, said) < i || slices.Contains(st.Open[i+1:], said) {
			step.Of = len(st.Open)
		}
		st.Path = append(st.Path, step)
		if err := st.script.Choose(i); err != nil {
			return Turn{}, nil, err
		}
	case st.Ask != "":
		a, _ := vars[st.Ask].(string)
		st.Path, st.Passed = append(st.Path, chatStep{Answer: a}), 0
		if err := st.script.Set(st.Ask, unbracketed.Replace(a)); err != nil {
			return Turn{}, nil, err
		}
	case st.Mark != "" && target != EngineGo: // gone back to
		st.Path = append(st.Path, chatStep{Mark: st.Mark, Nth: st.Passed, Kept: keptOf(e.kept, vars)})
	default:
		if n := len(st.Path); n > 0 && st.Path[n-1].Goes > 0 {
			st.Path[n-1].Goes++
		} else {
			st.Path = append(st.Path, chatStep{Goes: 1})
		}
	}
	var t Turn
	if st.Mark != "" {
		last := st.Path[len(st.Path)-1]
		if last.Mark != "" {
			if err := st.script.Rekeep(last.Kept); err != nil {
				return Turn{}, nil, err
			}
		}
		before := *st
		before.Path = before.Path[:len(before.Path)-1]
		if last.Goes > 1 {
			before.Path = append(slices.Clone(before.Path), chatStep{Goes: last.Goes - 1})
		}
		b, err := before.save()
		if err != nil {
			return Turn{}, nil, err
		}
		t.Mark = &Mark{ID: e.markID(st.Mark), Label: st.Mark, State: b, Vars: st.script.Kept(e.kept)}
		if st.Passed++; last.Mark != "" {
			st.Passed = 0
		}
	}
	if st.Dawn != "" {
		st.Day = st.Dawn
		t.Lines = append(t.Lines, "["+st.Day+"]")
	}
	st.Open, st.Ask, st.Mark, st.Dawn = nil, "", "", ""
	sites, err := e.read(st, &t, said, label)
	if err != nil {
		return Turn{}, nil, err
	}
	t.Vars = st.script.Kept(e.kept)
	if t.State, err = st.save(); err != nil {
		return Turn{}, nil, err
	}
	return t, sites, nil
}

// shown is text without control characters, which mark a line as a play
// keeps it.
func shown(text string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\t':
			return 0x20
		case unicode.IsControl(r):
			return -1
		}
		return r
	}, text)
}

// unbracketed is an answer as the story has it: with no square brackets,
// so that none makes a bracket line.
var unbracketed = strings.NewReplacer("[", "(", "]", ")", "\n", " ")

// choiceOf is the choice target takes, from 0, if it takes one.
func choiceOf(target string) (int, bool) {
	n, ok := strings.CutPrefix(target, "\x01c")
	if !ok || !plainNumber(n) {
		return 0, false
	}
	i, err := strconv.Atoi(n)
	return i, err == nil
}

// markID is the id of the checkpoint labelled label: its place among the
// story's, or, for one whose label only playing shows, a number of its own.
func (e *ChatEngine) markID(label string) string {
	if i := slices.Index(e.labels, label); i >= 0 {
		return EngineDay(i + 1)
	}
	return EngineDay(maxPassages + int(crc32.ChecksumIEEE([]byte(label))%100_000_000))
}

// read reads st's lines into t up to a wait, a question, choices, a
// checkpoint or the end. said is the choice just taken, label what its
// button says; the choice's own line, if it is the next, was posted with it (reply).
func (e *ChatEngine) read(st *chatState, t *Turn, said, label string) (sites []string, err error) {
	t.Place = EngineGo
	add := func(text string) int {
		t.Lines = append(t.Lines, text)
		return len(t.Lines) - 1
	}
	for range chatBudget {
		line, ok, err := st.script.Next()
		if err != nil {
			return nil, err
		}
		if !ok {
			cs := st.script.Choices()
			if len(cs) == 0 {
				t.End, t.Place = true, chatEnd
				return nil, nil
			}
			for _, c := range cs {
				st.Open = append(st.Open, shown(c.Text))
			}
			labels := pickLabels(st.Open)
			for i, c := range cs {
				if file, _, ok := pickOf(st.Open[i]); ok { // shown before the choices, under what its button says
					t.Pictures = put(t.Pictures, add(labels[i]), file)
				}
				t.Choices = append(t.Choices, Link{Text: labels[i], Target: EngineChoice(i), Choice: true,
					Reply: e.reply(st, i, Link{Text: labels[i], Reply: shown(c.Reply)})})
			}
			return st.script.Offered(), nil
		}
		line = shown(line)
		ev := readChat(line, func(n string) bool { return e.speaks(n) || st.inChat(n) }, e.chats...)
		if said != "" {
			_, own := ownLine(ev, label)
			if file, _, ok := pickOf(said); ok && ev.kind == "picture" && ev.who == chatMe && ev.file == file {
				own = true
			}
			said = ""
			if own {
				continue
			}
		}
		st.Clock += int(ev.wait / time.Second)
		switch ev.kind {
		case "say", "picture", "voice", "video", "location":
			if ev.kind != "say" || ev.text != "" { // (a name alone says nothing)
				e.message(st, t, ev, add)
			}
		case "chat", "group":
			st.enterChat(ev)
		case "joined":
			if st.Groups[st.Chat] != nil && !st.inChat(ev.name) {
				st.Groups[st.Chat] = append(st.Groups[st.Chat], ev.name)
			}
			add("[" + ev.text + "]")
		case "left":
			if g := st.Groups[st.Chat]; g != nil {
				st.Groups[st.Chat] = slices.DeleteFunc(g, func(n string) bool { return n == ev.name })
			}
			add("[" + ev.text + "]")
		case "day":
			if label := e.dawn(st, t, ev.text); label != "" {
				st.Mark, st.Dawn, t.Next = label, ev.text, EngineGo
				return nil, nil
			}
			st.Day = ev.text
			add("[" + ev.text + "]")
		case "question":
			add(ev.text)
		case "time": // the next time it is that late
			day := st.Clock / 86400
			if now := st.Clock % 86400; ev.clock*60 < now {
				day++
			}
			st.Clock = day*86400 + ev.clock*60
		case "later", "music", "profile": // music and profiles are for a player: the bots have none
		case "delay", "status":
			if ev.kind == "status" {
				add("[" + ev.text + "]")
				st.Told = true
				if !ev.waits {
					continue
				}
				t.OwnBusy = true
			} else if b := e.busy(st, ev.wait); b != "" {
				add("[" + b + "]")
				st.Told, t.OwnBusy = true, true
			}
			t.Delay, t.Next = ev.wait, EngineGo
			if e.conf.SkipDelays {
				t.Delay = min(t.Delay, maxSkipped)
			}
			return nil, nil
		case "ask":
			st.Ask = ev.name
			t.Input = &Input{Var: ev.name, Text: ev.text, Target: EngineGo, Ask: ev.text, Reply: "$" + ev.name}
			return nil, nil
		case "checkpoint":
			st.Mark, t.Next = ev.text, EngineGo
			return nil, nil
		case "ending":
			if ev.text != "" {
				add(ev.text)
			}
			t.End, t.Place = true, chatEnd+ev.name
			return nil, nil
		}
	}
	t.End, t.Place = true, EngineRanOut
	return nil, nil
}

// dawn is the label of the checkpoint that a new day is: the day's own
// text, or that of a [checkpoint] right after it, which it takes. It is
// "" where the day makes none: the one the story opens with, one just
// after a checkpoint, and the day it is already.
func (e *ChatEngine) dawn(st *chatState, t *Turn, day string) string {
	if !st.Begun || day == st.Day || t.Mark != nil && len(t.Lines) == 0 {
		return ""
	}
	s := st.script.Clone()
	if line, ok, err := s.Next(); ok && err == nil {
		if ev := readChat(shown(line), e.speaks); ev.kind == "checkpoint" {
			st.script = s
			return ev.text
		}
	}
	return day
}

// minChatBusy is the shortest [delay] that shows a busy line of itself.
const minChatBusy = 30 * time.Second

// chatBusy is the busy line of a [delay], by language: X stands for the
// name. None says whether X is a man or a woman, which the story doesn't.
var chatBusy = map[string]string{
	"en":     "X is busy",
	"de":     "X ist beschäftigt",
	"fr":     "X n'est pas disponible",
	"es":     "X no puede responder ahora",
	"es-419": "X no puede responder ahora",
	"it":     "X non può rispondere ora",
	"pt":     "X não pode responder agora",
	"nl":     "X is bezig",
	"pl":     "X nie może teraz odpisać",
	"sv":     "X är upptagen",
	"tr":     "X meşgul",
	"ru":     "X не может сейчас ответить",
	"uk":     "X не може зараз відповісти",
	"ja":     "Xは取り込み中です",
	"ko":     "X 님은 지금 바빠요",
	"zh":     "X正在忙",
}

// busy is the line a [delay] of d shows by itself, "" for none: of a
// short one, in a story that wants none, in a group, with nobody to name,
// just after a status, which says it already, or in a language with no words for it.
func (e *ChatEngine) busy(st *chatState, d time.Duration) string {
	if e.quiet || d <= 0 || d < minChatBusy && !e.always || st.Told || st.Groups[st.Chat] != nil {
		return ""
	}
	return e.naming(chatBusy, st)
}

// chatWaiting is the reminder of a question left unanswered, by language,
// as chatBusy.
var chatWaiting = map[string]string{
	"en":     "X is waiting for you",
	"de":     "X wartet auf dich",
	"fr":     "X attend ta réponse",
	"es":     "X espera tu respuesta",
	"es-419": "X espera tu respuesta",
	"it":     "X aspetta la tua risposta",
	"pt":     "X aguarda uma resposta",
	"nl":     "X wacht op je antwoord",
	"pl":     "X czeka na odpowiedź",
	"sv":     "X väntar på ditt svar",
	"tr":     "X yanıtını bekliyor",
	"ru":     "X ждёт ответа",
	"uk":     "X чекає на відповідь",
	"ja":     "Xが返事を待っています",
	"ko":     "X 님이 답장을 기다리고 있어요",
	"zh":     "X在等你",
}

// Waiting is the reminder of the question the play saved as state has
// open: that whoever spoke last, in a private chat or a group, waits for
// the reader. It is "" with nobody to name, or in a language with no
// words for it.
func (e *ChatEngine) Waiting(state []byte) string {
	var st chatState
	if json.Unmarshal(state, &st) != nil {
		return ""
	}
	return e.naming(chatWaiting, &st)
}

// naming is words' line in the story's language, English for none, for
// who spoke last, or a cast's single member; "" with no name or no words.
func (e *ChatEngine) naming(words map[string]string, st *chatState) string {
	who := st.Last
	if who == "" && len(e.cast) == 1 {
		who = e.cast[0]
	}
	line := words[cmp.Or(e.Lang, "en")]
	if who == "" || line == "" {
		return ""
	}
	return strings.Replace(line, "X", who, 1)
}

// inChat reports whether name is in a group of the play's.
func (st *chatState) inChat(name string) bool {
	for _, g := range st.Groups {
		if slices.Contains(g, name) {
			return true
		}
	}
	return false
}

// enterChat goes to the chat a [chat] or [group] line names.
func (st *chatState) enterChat(ev chatEvent) {
	st.Told = st.Told && st.Chat == ev.text
	st.Chat = ev.text
	if ev.kind == "group" && (ev.people != nil || st.Groups[ev.text] == nil) {
		if st.Groups == nil {
			st.Groups = map[string][]string{}
		}
		st.Groups[ev.text] = append([]string{}, ev.people...)
	}
	switch g := st.Groups[ev.text]; {
	case g == nil:
		st.Last = ev.text
	case !slices.Contains(g, st.Last):
		st.Last = ""
	}
}

// message adds a message to t: named after its speaker, and, in a group
// of a story with more than one chat, the group's name.
func (e *ChatEngine) message(st *chatState, t *Turn, ev chatEvent, add func(string) int) {
	who, text := ev.who, ev.text
	st.Begun = true
	switch {
	case who != "":
	case ev.kind != "say" && st.Last != "":
		who = st.Last
	case len(e.cast) == 1:
		who = e.cast[0]
	}
	if ev.kind == "location" {
		text = "📍 " + text
	}
	if who != "" && who != chatMe {
		st.Last, st.Told = who, false
	}
	named := func(text string) string {
		if who != "" && who != chatMe {
			text = strings.TrimSpace("**" + who + ":** " + text)
		}
		if st.Groups[st.Chat] != nil && len(e.chats) > 1 && who != "" && who != chatMe {
			text = "[" + st.Chat + "] " + text
		}
		return text
	}
	i := add(named(text))
	if who == chatMe {
		t.Player = put(t.Player, i, true)
	}
	if ev.file == "" {
		return
	}
	switch ev.kind {
	case "picture":
		t.Pictures = put(t.Pictures, i, ev.file)
	case "voice":
		t.Audio = put(t.Audio, i, ev.file)
	case "video":
		t.Videos = put(t.Videos, i, Video{File: ev.file, Text: named(text)})
	}
	if text == "" {
		t.Without = put(t.Without, i, named("["+chatMedia[ev.kind]+"]"))
	}
}

// chatMedia is what a message with no caption says in place of a file
// that can't be posted.
var chatMedia = map[string]string{"picture": "picture", "voice": "voice message", "video": "video"}

// put is m with v at i, made if it is nil.
func put[T any](m map[int]T, i int, v T) map[int]T {
	if m == nil {
		m = map[int]T{}
	}
	m[i] = v
	return m
}

// reply is what the reader says on taking choice i, text: the story's
// next line, if it is their own and has the choice's text in it; else
// the text.
func (e *ChatEngine) reply(st *chatState, i int, l Link) string {
	s := st.script.Clone()
	if s.Choose(i) == nil {
		if line, ok, err := s.Next(); ok && err == nil {
			if r, own := ownLine(readChat(shown(line), e.speaks), l.Text); own {
				return r
			}
		}
	}
	return l.Said()
}

// ownLine is the line ev, the first after choice text is taken, if it is
// the reader's saying of it: a "Me:" line with the text in it.
func ownLine(ev chatEvent, text string) (string, bool) {
	if ev.kind != "say" || ev.who != chatMe {
		return "", false
	}
	said, words := chatWords(ev.text), chatWords(text)
	if words == "  " { // no letters: an emoji, say
		return ev.text, strings.Contains(ev.text, strings.TrimSpace(text))
	}
	return ev.text, strings.Contains(said, words)
}

// chatWords is the words of t, in lower case, a space around each.
func chatWords(t string) string {
	return " " + strings.Join(strings.FieldsFunc(strings.ToLower(t), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r)
	}), " ") + " "
}

// Carry is Engine's.
func (e *ChatEngine) Carry(state []byte) ([]byte, bool, *Mark, error) {
	st, err := e.load(state)
	if err != nil {
		return nil, false, nil, err
	}
	if st.Digest == e.src.Digest() {
		return state, true, nil, nil
	}
	now, exact, at := e.replay(st)
	if !exact {
		return nil, false, at, nil
	}
	b, err := now.save()
	return b, err == nil, nil, err
}

// replay plays old, a play of another build, again on this one: exact
// when each choice it took is still offered where it took it, by its
// text, in its place or as the only one, or, where none says so, by its
// place, and each checkpoint it went back to is there, by its label, or,
// where the story has none such, by its place; at is the last checkpoint
// passed. Waits put in or left out since don't matter.
func (e *ChatEngine) replay(old *chatState) (now *chatState, exact bool, at *Mark) {
	st, err := e.start(old.Seed, old.Start)
	if err != nil {
		return nil, false, nil
	}
	var t Turn
	do := func(target string, vars Vars) bool {
		t, _, err = e.play(st, target, vars)
		if err == nil && t.Mark != nil {
			at = t.Mark
		}
		return err == nil
	}
	if !do(EngineStart, nil) {
		return nil, false, nil
	}
	walk := func(there func() bool) bool { // past waits and checkpoints
		for range chatBudget {
			if there() {
				return true
			}
			if t.Next != EngineGo || !do(EngineGo, nil) {
				return false
			}
		}
		return false
	}
	reach := func() bool { return walk(func() bool { return t.Next != EngineGo }) && !t.End } // a question
	named := func(mark string) bool { return slices.Contains(e.labels, mark) }
	for i, step := range old.Path {
		switch {
		case step.Goes > 0:
			if i < len(old.Path)-1 || named(old.Mark) {
				continue // walk goes past them
			}
			for n := 0; n < step.Goes && t.Next == EngineGo; n++ {
				if !do(EngineGo, nil) {
					return nil, false, at
				}
			}
		case step.Choice > 0:
			if !reach() || len(t.Choices) == 0 {
				return nil, false, at
			}
			k := step.Choice - 1
			switch i := slices.Index(st.Open, step.Text); {
			case i < 0:
			case step.Of > 0 && step.Of != len(st.Open):
				return nil, false, at // which of them isn't told
			case k < len(st.Open) && st.Open[k] == step.Text:
			case step.Of > 0 || slices.Contains(st.Open[i+1:], step.Text):
				return nil, false, at
			default:
				k = i
			}
			if k >= len(st.Open) || !do(EngineChoice(k), nil) {
				return nil, false, at
			}
		case step.Mark != "":
			n := step.Nth
			if !walk(func() bool {
				switch {
				case st.Mark == "":
					return false
				case named(step.Mark):
					return st.Mark == step.Mark
				}
				n--
				return n < 0
			}) || !do(e.markID(st.Mark), step.Kept) {
				return nil, false, at
			}
		default:
			if !reach() || t.Input == nil || !do(EngineGo, Vars{t.Input.Var: step.Answer}) {
				return nil, false, at
			}
		}
	}
	if (old.Open != nil || old.Ask != "") && !reach() {
		return nil, false, at
	}
	// The question it has open must be this one, its choices in their places.
	if old.Ask != st.Ask || len(old.Open) != len(st.Open) {
		return nil, false, at
	}
	for i, c := range old.Open {
		if st.Open[i] != c && slices.Contains(st.Open, c) {
			return nil, false, at
		}
	}
	if named(old.Mark) && !walk(func() bool { return st.Mark == old.Mark }) || old.Mark != "" && st.Mark == "" {
		return nil, false, at
	}
	return st, true, at
}

// Has is Engine's.
func (e *ChatEngine) Has(id string) bool {
	return EngineToken(id) || id == EngineRanOut || strings.HasPrefix(id, chatEnd)
}

// Endings is Engine's: the titles of the story's [ending] lines, or, in
// one with none, its end.
func (e *ChatEngine) Endings() []string {
	if len(e.ends) == 0 {
		return []string{chatEnd}
	}
	out := make([]string, len(e.ends))
	for i, t := range e.ends {
		out[i] = chatEnd + t
	}
	return out
}

// Sites is Engine's.
func (e *ChatEngine) Sites() []string { return e.src.Sites() }

// Assets is Engine's.
func (e *ChatEngine) Assets() (pictures, sounds []string) { return e.pics, e.voices }

// Run is Engine's.
func (e *ChatEngine) Run(rng *rand.Rand, limit int, kept Vars) (r RunResult) {
	st, err := e.start(rng.Uint64(), kept)
	target, vars := EngineStart, kept
	r.Counts = map[string]int{}
	for range limit {
		if err != nil {
			r.Err = err
			return r
		}
		var t Turn
		var sites []string
		if t, sites, err = e.play(st, target, vars); err != nil {
			continue
		}
		r.Kept, target, vars = t.Vars, EngineGo, Answered(t)
		switch {
		case t.End && t.Place == EngineRanOut:
			r.Err = malformed("no end of lines", "a chat story read %d lines with no wait or question", chatBudget)
			return r
		case t.End:
			r.End = t.Place
			if t.Place == chatEnd {
				r.Counts["ends with no [ending] line"]++
			}
			return r
		case len(t.Choices) > 0:
			r.Offered = append(r.Offered, sites...)
			r.Counts["choices"]++
			target = EngineChoice(rng.IntN(len(t.Choices)))
		case t.Input != nil:
			r.Counts["typed answers"]++
		case t.Delay > 0:
			r.Counts["waits"]++
		}
	}
	r.Stuck = true
	return r
}

// chatDigest is a hash of parts.
func chatDigest(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		fmt.Fprintf(h, "%d\x00%s", len(p), p)
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// keptOf is the variables of v named in kept.
func keptOf(kept []string, v Vars) Vars {
	out := Vars{}
	for _, k := range kept {
		if x, ok := v[k]; ok {
			out[k] = x
		}
	}
	return out
}

// Videos is every video the story can play, once each.
func (e *ChatEngine) Videos() []string { return slices.Clone(e.videos) }

// Cast is who can speak in the story.
func (e *ChatEngine) Cast() []string { return slices.Clone(e.cast) }
