package inkchat

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/robdevops/storyengine/internal/ink"
	"github.com/robdevops/storyengine/story"
)

// maxBeat is the longest bare wait carried to the next line as a beat; a
// longer one is a delay. It is the chat's own cap on a <<beat>> (main's
// maxBeat, play.go), so a beat here plays as one there.
const maxBeat = time.Hour

// machine is one play's host state: the ink state and what the host
// keeps beside it (plan2 §3). Everything in it is a function of the play's
// path, so replaying the path gives it back exactly; that is what lets
// the engine keep no per-play state.
type machine struct {
	e  *Engine
	k  float64 // the long-wait factor this machine plays at
	st *ink.State
	// part is the index of the ink part being played.
	part int
	// keptB is the kept start values as they are written in the path,
	// kept their decoded form.
	keptB []byte
	kept  map[string]any

	clock    Clock
	lastDate int // the latest date a posting line was on, -1 for none
	days     int // story dates so far: Day N
	marked   int // the latest day whose mark has been given
	menuDay  int // the day whose mark is the menu now on offer, 0 for none
	dated    int // the latest day whose date has been given, with a line or a menu
	opened   int // the parts whose first posting line has come
	status   int // the texter's status word (from 1), 0 online
	beat     time.Duration
	reply    bool // a choice was taken and its reply is still to come
	// first says a choice was taken and no posting line has come since:
	// the next one is read whole for the reading time (Host.ReadLength).
	first bool
	// text is the line being read as the story wrote it, before Clean,
	// for the reading time (Host.ReadLength).
	text string

	moved   bool // the journey has started
	origin  int  // where the journey is
	journey []leg

	n   int // Continues since the last choice
	log []taken

	// failed is set when a part to play next cannot start.
	failed bool

	// Counters, for RunResult.Counts.
	floors      int  // floors applied
	replyOdd    int  // replies with a prefix, or of a directive's kind
	replyTyping int  // typing lines passed over before a reply
	lastPost    Kind // the kind of the last posting line
	posted      bool // a posting line has been met
}

// leg is one stored pair of the journey: (from, to), with none set for
// the first move, which has no origin.
type leg struct {
	none     bool
	from, to int
}

// event is what one Continue gave the host.
type event struct {
	line *Class // a posting line, or nil
	// beat is the pause the line comes after (a <<beat>>), from the bare
	// waits before it.
	beat time.Duration
	// day is the Day N the line started, 0 for none; mark says its mark is
	// given at this line.
	day  int
	mark bool
	// date is the app's own line that says the day the line started, ""
	// for none; opens says the line is the first of its part, part.
	date  string
	opens bool
	part  int
	// reply says the line is a choice's reply.
	reply bool
	// cut says the turn stops after this Continue, after delay; status
	// says it is a status wait's (OwnBusy), and busy is the busy line to
	// post last, "" for none.
	cut bool
	// menu says the Continue reached a menu whose mark is the menu.
	menu   bool
	delay  time.Duration
	status bool
	busy   string
}

// fresh starts a play at the first part, with the kept start values kb
// (encodeKept's form).
func (e *Engine) fresh(kb []byte, k float64) (*machine, error) {
	kept, err := decodeKept(kb)
	if err != nil {
		return nil, errNotState
	}
	st, err := ink.New(e.parts[0])
	if err != nil {
		return nil, err
	}
	m := &machine{e: e, k: k, st: st, keptB: kb, kept: kept, lastDate: -1}
	if at, ok := e.clockBase(); ok {
		m.clock.t = time.Duration(at.Hour())*time.Hour + time.Duration(at.Minute())*time.Minute + time.Duration(at.Second())*time.Second
	}
	for _, name := range sortedNames(kept) {
		m.setKept(st, name, kept[name])
	}
	m.attach()
	return m, nil
}

// setKept sets global name of st to the kept value v, if st has it and
// v fits its kind.
func (m *machine) setKept(st *ink.State, name string, v any) {
	cur, ok := st.Var(name)
	if !ok {
		return
	}
	switch x := v.(type) {
	case float64:
		switch cur.Kind {
		case ink.ValInt:
			if x == math.Trunc(x) && x >= math.MinInt32 && x <= math.MaxInt32 {
				_ = st.SetVar(name, ink.IntVal(int(x)))
			}
		case ink.ValFloat:
			_ = st.SetVar(name, ink.FloatVal(float32(x)))
		}
	case string:
		if cur.Kind == ink.ValString {
			_ = st.SetVar(name, ink.StringVal(x))
		}
	}
}

// attach sets the ink state's observer to this machine's. Every clone
// gets it again before its first Continue: a clone of an ink state has
// none.
func (m *machine) attach() { m.st.OnLine = m.onLine }

// clone copies the machine, sharing nothing it writes. The source must
// not be changing (the ink runtime's Clone contract).
func (m *machine) clone() *machine {
	c := *m
	c.st = m.st.Clone()
	c.journey = slices.Clone(m.journey)
	c.log = slices.Clone(m.log)
	c.attach()
	return &c
}

// onLine applies the floor and follows the journey after each Continue
// (and at once after a host SetVar).
func (m *machine) onLine(changed []string) {
	for _, name := range changed {
		if m.e.floor[name] {
			if v, ok := m.st.Var(name); ok && v.Kind == ink.ValInt && v.Int < 0 {
				if m.st.SetVar(name, ink.IntVal(0)) == nil {
					m.floors++
				}
			}
		}
		if name == m.e.track && m.e.track != "" {
			if v, ok := m.st.Var(name); ok && v.Kind == ink.ValInt {
				m.move(v.Int)
			}
		}
	}
}

// move applies the journey rule to a change of the place global: store
// (origin, dest) unless dest is the origin or the pair is stored already.
// The declared start value never enters the journey.
func (m *machine) move(dest int) {
	if m.moved && dest == m.origin {
		return
	}
	l := leg{none: !m.moved, from: m.origin, to: dest}
	if !m.moved {
		l.from = 0
	}
	if !slices.Contains(m.journey, l) {
		m.journey = append(m.journey, l)
	}
	m.moved, m.origin = true, dest
}

// clocked reports whether the part being played has a story clock.
func (m *machine) clocked() bool { return m.e.clocked[m.part] }

// dayPossible reports whether the next posting line would start a new
// day: the clock is on a date no posting line has been on.
func (m *machine) dayPossible() bool { return m.clocked() && m.clock.Date() > m.lastDate }

// atMenu reports whether the play is waiting for a choice.
func (m *machine) atMenu() bool { return !m.st.CanContinue() && len(m.st.Choices()) > 0 }

// advance does one Continue and applies the host's rules to its line
// (plan2 §3): cleaning, Classify, waits, status and beats, the clock, the
// day rule with the day counter's SetVar, and at a stop the menu's mark,
// a pending beat's delay and part changes. onLine applies the floor and
// follows the journey once the Continue is over. m must be able to
// continue.
func (m *machine) advance() event {
	var ev event
	text, err := m.st.Continue()
	m.n++
	if err == nil {
		if line := Clean(text); line != "" {
			m.text = text
			m.read(line, &ev)
		}
	}
	m.settle(&ev)
	return ev
}

// read applies the host's rules to one cleaned line.
func (m *machine) read(line string, ev *event) {
	h := m.e.host
	cl := h.Classify(line, Raw, m.reply)
	switch cl.Kind {
	case KindWait:
		if m.clocked() {
			m.clock.Wait(cl.Wait, m.k)
		}
		if m.reply || cl.Wait <= 0 {
			// Waits before a choice's reply move only the clock, as the
			// game's Choose zeroes the delay; 0 s waits do nothing.
			return
		}
		if cl.Status > 0 {
			ev.cut, ev.status, ev.delay = true, true, m.beat+cl.Wait
			m.beat = 0
			if cl.Status != m.status {
				m.status = cl.Status
				if b, ok := h.Busy(cl.Status); ok {
					ev.busy = b
				}
			}
			return
		}
		m.beat += cl.Wait
		if m.beat > maxBeat {
			ev.cut, ev.delay = true, m.beat
			m.beat = 0
		}
	case KindClock:
		if m.clocked() {
			m.clock.Set(cl.Clock/3600, cl.Clock%3600/60)
		}
	case KindCue:
	default:
		tok, _ := h.split(line)
		m.post(line, cl, tok != "", ev)
	}
}

// post applies the rules for a posting line: the day rule, the reading
// time, the status reset, the reply and the beat.
func (m *machine) post(line string, cl Class, prefixed bool, ev *event) {
	if m.part >= m.opened {
		ev.opens, ev.part = true, m.part
		m.opened = m.part + 1
	}
	if m.clocked() {
		if d := m.clock.Date(); d > m.lastDate {
			m.lastDate = d
			m.days++
			ev.day = m.days
			if m.days >= 2 && m.days > m.marked {
				ev.mark = true
				m.marked = m.days
			}
			if m.days > m.dated {
				ev.date = m.e.dayLine(m.days, m.clock)
				m.dated = m.days
			}
			m.bumpDay()
		}
	}
	if cl.Texter && m.status != 0 {
		// The texter's next posting line puts her back online, posting
		// nothing, as the game does.
		m.status = 0
	}
	if m.clocked() && cl.Kind != KindTyping {
		// The reading time: after the day rule, so the line itself is on
		// the clock as it was, and before the next Continue.
		m.clock.Read(m.e.host.ReadLength(m.text, m.first))
	}
	m.first = false
	m.posted, m.lastPost = true, cl.Kind
	switch {
	case m.reply && cl.ReplyCandidate():
		ev.reply = true
		m.reply = false
		if cl.Kind != KindMessage || prefixed {
			m.replyOdd++
		}
	case m.reply:
		if cl.Kind == KindTyping {
			m.replyTyping++
		}
	case cl.Kind == KindMessage || cl.Kind == KindPicture || cl.Kind == KindAudio:
		// The beat goes with a line the chat posts.
		ev.beat = m.beat
		m.beat = 0
	}
	ev.line = &cl
}

// bumpDay adds one to the day counter, right after the line's Continue
// and before the next, so the line saw the old value.
func (m *machine) bumpDay() {
	name := m.e.dayVar
	if name == "" {
		return
	}
	if v, ok := m.st.Var(name); ok && v.Kind == ink.ValInt {
		_ = m.st.SetVar(name, ink.IntVal(v.Int+1))
	}
}

// settle handles a stop after a Continue: at a menu, a pending beat
// becomes a delay and the menu's mark is decided; at the end of a part
// that is not the last, the next part starts; at the end, a pending beat
// becomes a delay.
func (m *machine) settle(ev *event) {
	if m.st.CanContinue() {
		return
	}
	if ch := m.st.Choices(); len(ch) > 0 {
		m.beatDelay(ev)
		next := m.days + 1
		if m.dayPossible() && next >= 2 && next > m.marked && m.stable(ch) {
			// Every choice posts its reply at the menu's clock, so each
			// starts the new date: the mark labels the menu.
			m.menuDay = next
			m.marked = next
			m.dated = next
			ev.menu = true
		}
		return
	}
	if m.st.Ended() == ink.EndDone && m.part+1 < len(m.e.parts) {
		m.nextPart()
		return
	}
	m.beatDelay(ev)
}

// beatDelay turns a pending beat, which no posting line will carry, into
// the turn's delay.
func (m *machine) beatDelay(ev *event) {
	if m.beat <= 0 {
		return
	}
	if !ev.cut {
		ev.cut = true
	}
	ev.delay += m.beat
	m.beat = 0
}

// stable reports whether the day is stable across a menu: no choice can
// reach a wait or clock line before its first posting line.
func (m *machine) stable(ch []ink.Choice) bool {
	for _, c := range ch {
		if !m.e.host.Stable(m.part, c.Path) {
			return false
		}
	}
	return true
}

// nextPart moves to the next part: globals carried by name, then the kept
// start values for globals the parts before did not have. The clock and
// days carry over.
func (m *machine) nextPart() {
	old := m.st
	st, err := ink.New(m.e.parts[m.part+1])
	if err != nil {
		m.failed = true
		return
	}
	for _, d := range m.e.parts[m.part+1].GlobalDecl() {
		if v, ok := old.Var(d.Name); ok {
			_ = st.SetVar(d.Name, v)
		} else if x, ok := m.kept[d.Name]; ok {
			m.setKept(st, d.Name, x)
		}
	}
	m.st = st
	m.part++
	m.attach()
}

// choose takes visible choice i: the log grows, the count restarts and
// the reply is awaited. A choice whose text is a picture is the player's
// reply itself: it is returned, to post as the player's picture (nil when
// it does not resolve), and no reply is awaited.
func (m *machine) choose(i int) (*Class, error) {
	ch := m.st.Choices()
	if i < 0 || i >= len(ch) {
		return nil, errBadTarget
	}
	h := m.e.hashOf(m.part, ch[i].Path)
	text := ch[i].Text
	if err := m.st.Choose(i); err != nil {
		return nil, err
	}
	m.log = append(m.log, taken{i: i, h: h})
	m.n = 0
	m.reply, m.first = true, true
	m.menuDay = 0
	if _, pic := m.e.host.Label(text); pic {
		m.reply = false
		if cl := m.e.host.Classify(text, InChoice, false); cl.Kind == KindPicture {
			return &cl, nil
		}
	}
	return nil, nil
}

// path is the machine's state as a path of this build: at a menu or the
// end, the stop itself, else the count.
func (m *machine) path() []byte {
	return playPath{digest: m.e.digest, kept: m.keptB, stop: !m.st.CanContinue(), n: m.n, log: m.log}.encode()
}

// vars are the Turn's Vars: the kept globals and, with a place global
// followed, the journey's destinations.
func (m *machine) vars() story.Vars {
	out := story.Vars{}
	for _, name := range m.e.kept {
		if v, ok := m.st.Var(name); ok {
			if x, ok := toVar(v); ok {
				out[name] = x
			}
		}
	}
	if m.e.track != "" {
		ds := make([]string, len(m.journey))
		for i, l := range m.journey {
			ds[i] = strconv.Itoa(l.to)
		}
		out[journeyKey] = strings.Join(ds, ",")
	}
	return out
}

// toVar is an ink value as a story variable: numbers as float64, as JSON
// gives them back.
func toVar(v ink.Value) (any, bool) {
	switch v.Kind {
	case ink.ValInt:
		return float64(v.Int), true
	case ink.ValFloat:
		return float64(v.Float), true
	case ink.ValString:
		return v.Str, true
	}
	return nil, false
}

// endID is how the play ended, once it can neither continue nor offer a
// choice: the ending's id, or "" for a ran-out or error end.
func (m *machine) endID() string {
	if m.failed {
		return ""
	}
	switch m.st.Ended() {
	case ink.EndEnd, ink.EndDone:
		if o := m.st.EndedAt(); o != nil {
			return endPrefix + ink.EndID(o)
		}
	}
	return ""
}
