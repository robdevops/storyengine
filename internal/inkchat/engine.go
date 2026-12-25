package inkchat

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/robdevops/storyengine/internal/ink"
	"github.com/robdevops/storyengine/story"
)

// The engine's reserved ids and keys.
const (
	journeyKey = "\x01journey" // Turn.Vars: the journey's destinations, comma-joined
	endedKey   = "\x01ended"   // Turn.Vars: set on the End turn
	endPrefix  = "\x01end:"    // an ending's id: this and 16 hex digits
	sitePrefix = "\x01site:"   // a choice point's id: this and 16 hex digits
)

// stepBudget is the most Continues one Step makes going forward (the
// generic budget of story.Engine); a Step that uses it up cuts the turn.
const stepBudget = 10000

var (
	errBadTarget = errors.New("inkchat: the play is not at that target")
	errRanOut    = errors.New("inkchat: the story ran out or stopped on an error")
	errStart     = errors.New("inkchat: a new play takes no state")
	errNoParts   = errors.New("inkchat: no ink parts")
)

// Engine plays compiled ink parts as a chat story (story.Engine). It
// keeps no per-play state: a play's State is its path (path.go), and an
// LRU of host states (lru.go) spares most replays. It is safe for
// concurrent use.
type Engine struct {
	parts []*ink.Program
	host  *Host

	k      float64 // the long-wait factor: longWaitFactor, or 1 with no clock lines
	dayVar string  // the day counter the host sets, "" for none
	dayWhy string  // why there is none
	floor  map[string]bool
	floors []string // the floor set, sorted
	track  string   // the place global followed for the journey, "" for none
	kept   []string
	logf   func(kind string)

	digest  [digestLen]byte
	full    [sha256.Size]byte
	clocked []bool              // per part: it has wait or clock lines
	hashes  []map[string]uint16 // per part: choice point path → h
	siteOf  []map[string]string // per part: choice point path → site id
	endings []string            // sorted ending ids
	endSet  map[string]bool     // the same, as a set
	pics    []string            // picture entries, sorted
	sounds  []string            // clip entries, sorted
	looked  []string            // texture entries the pictures' names look at (Consulted), sorted
	unsup   map[string]int      // Unsupported, over every part
	refused map[int]error       // parts ink.New refuses
	sites   []string            // sorted site ids
	mu      sync.Mutex          // guards cache
	cache   *lru                // host states by the hash of their path
}

// conf is what Conf stores: everything New works out besides the static
// scans, so that a snapshot skips detection.
type conf struct {
	Rev    int      `json:"rev"`
	Parts  string   `json:"parts"` // hex digest of the parts and Rev
	DayVar string   `json:"day_var"`
	DayWhy string   `json:"day_why"`
	Floor  []string `json:"floor"`
	Track  string   `json:"track"`
	Host   *Host    `json:"host"`
}

// New builds the engine for a variant's parts, in play order (prologues
// first), with the host learned from them (Learn; nil to learn it here
// from opt, or to take it from opt.Conf). It reads opt's Track, Kept,
// Conf and Log. Without Conf it finds the day counter and the floor set.
func New(parts []*ink.Program, h *Host, opt Options) (*Engine, error) {
	if len(parts) == 0 {
		return nil, errNoParts
	}
	for _, p := range parts {
		if p == nil || p.Root == nil {
			return nil, errors.New("inkchat: an ink part is empty")
		}
	}
	e := &Engine{parts: parts, k: 1, kept: slices.Clone(opt.Kept), logf: opt.Log, cache: newLRU(cacheSize)}
	ds := make([]string, len(parts))
	for i, p := range parts {
		ds[i] = p.Digest()
	}
	e.full = buildDigest(ds)
	copy(e.digest[:], e.full[:digestLen])

	var c conf
	if len(opt.Conf) > 0 {
		if err := json.Unmarshal(opt.Conf, &c); err != nil {
			return nil, fmt.Errorf("inkchat: the stored configuration does not read: %w", err)
		}
		if c.Rev != Rev || c.Parts != hex.EncodeToString(e.full[:]) {
			return nil, errors.New("inkchat: the stored configuration is for other parts or rules")
		}
		if h == nil {
			h = c.Host
		}
	}
	if h == nil {
		var err error
		if h, err = Learn(parts, opt); err != nil {
			return nil, err
		}
	}
	e.host = h
	e.scan()

	if len(opt.Conf) > 0 {
		e.dayVar, e.dayWhy = c.DayVar, c.DayWhy
		e.setFloor(c.Floor)
		e.track = c.Track
		if opt.Track != "" {
			e.track = opt.Track
		}
		return e, nil
	}
	e.track = opt.Track
	e.detect()
	return e, nil
}

// scan does the static scans: the clocked parts, the choice hashes and
// sites, the endings, the assets, and what ink.New refuses.
func (e *Engine) scan() {
	n := len(e.parts)
	e.clocked = make([]bool, n)
	e.hashes = make([]map[string]uint16, n)
	e.siteOf = make([]map[string]string, n)
	e.endSet = map[string]bool{}
	e.unsup = map[string]int{}
	e.refused = map[int]error{}
	pics, sounds, looked := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for i, p := range e.parts {
		if _, err := ink.New(p); err != nil {
			e.refused[i] = err
		}
		for k, v := range p.Unsupported() {
			e.unsup[k] += v
		}
		sc := &scanner{}
		sc.container(p.Root, true, false)
		for _, l := range sc.lines {
			place := Raw
			if l.choice {
				place = InChoice
			}
			cl := e.host.Classify(l.text, place, l.afterChoice)
			switch cl.Kind {
			case KindWait, KindClock:
				if !l.choice {
					e.clocked[i] = true
					if cl.Kind == KindClock {
						// Clock lines say the story keeps the app's
						// clock: its long waits move it longWaitFactor
						// times as far. With waits alone they move it
						// by their face value.
						e.k = longWaitFactor
					}
				}
			case KindPicture:
				for _, a := range strings.Split(cl.Asset, " + ") {
					if a = strings.TrimSpace(a); a != "" {
						pics[a] = true
					}
				}
				e.host.consulted(cl.Text, looked)
			case KindDrop:
				if cl.Want == KindPicture {
					e.host.consulted(cl.Text, looked)
				}
			case KindAudio:
				sounds[cl.Asset] = true
			}
		}
		e.hashes[i] = choiceHashes(p)
		e.siteOf[i] = map[string]string{}
		for _, cp := range p.ChoicePoints() {
			s := sha256.Sum256([]byte(strconv.Itoa(i) + ":" + cp))
			id := sitePrefix + hex.EncodeToString(s[:8])
			e.siteOf[i][cp] = id
			e.sites = append(e.sites, id)
		}
		for _, id := range p.Ends(i == n-1) {
			e.endSet[endPrefix+id] = true
		}
	}
	for _, f := range e.host.d.CardsFrom {
		looked[f] = true
	}
	for _, cards := range e.host.d.Cards {
		for _, c := range cards {
			if c.Picture == "" {
				continue
			}
			for _, a := range strings.Split(c.Picture, " + ") {
				pics[a], looked[a] = true, true
			}
		}
	}
	slices.Sort(e.sites)
	e.sites = slices.Compact(e.sites)
	e.endings = sortedNames(e.endSet)
	e.pics, e.sounds, e.looked = sortedNames(pics), sortedNames(sounds), sortedNames(looked)
}

// choiceHashes gives each choice point of p its h: the hash of its static
// text (the strings its evaluation builds, start content included) and
// its named container.
func choiceHashes(p *ink.Program) map[string]uint16 {
	out := map[string]uint16{}
	var visit func(c *ink.Object)
	visit = func(c *ink.Object) {
		var buf strings.Builder
		inStr := false
		for _, o := range c.Content {
			switch o.Kind {
			case ink.KCmd:
				switch o.Text {
				case "ev":
					buf.Reset()
				case "str":
					inStr = true
				case "/str":
					inStr = false
				}
			case ink.KText:
				if inStr {
					buf.WriteString(o.Text)
				}
			case ink.KDivert:
				if inStr && !o.Var {
					if t, err := ink.ResolvePath(o, o.Target); err == nil && t.Kind == ink.KContainer {
						for _, x := range t.Content {
							if x.Kind == ink.KText {
								buf.WriteString(x.Text)
							}
						}
					}
				}
			case ink.KChoice:
				out[o.Path()] = choiceHash(Clean(buf.String()), ink.Named(o))
				buf.Reset()
			case ink.KContainer:
				if !inStr {
					visit(o)
				}
			}
		}
		for _, n := range c.NamedOnly {
			visit(n)
		}
	}
	visit(p.Root)
	return out
}

// detect finds the day counter and the floor set from the parts' uses.
func (e *Engine) detect() {
	hasClock := slices.Contains(e.clocked, true)
	names := map[string]bool{}
	var why string
	floor := map[string]bool{}
	for _, p := range e.parts {
		uses := p.Uses()
		if name, w := DayVar(uses, hasClock); name != "" {
			names[name] = true
		} else if why == "" || len(uses) > 0 {
			why = w
		}
		for _, f := range FloorSet(uses) {
			floor[f] = true
		}
	}
	switch len(names) {
	case 1:
		e.dayVar = sortedNames(names)[0]
	case 0:
		e.dayWhy = why
	default:
		e.dayWhy = "no day counter: the parts find " + strconv.Itoa(len(names)) + " different globals"
	}
	e.setFloor(sortedNames(floor))
}

func (e *Engine) setFloor(names []string) {
	e.floors = slices.Clone(names)
	e.floor = map[string]bool{}
	for _, n := range names {
		e.floor[n] = true
	}
}

// Conf is the engine's configuration as bytes for a snapshot: the day
// counter, the floor set, the place global, the learned host and Rev.
// New with it skips detection.
func (e *Engine) Conf() []byte {
	b, err := json.Marshal(conf{
		Rev: Rev, Parts: hex.EncodeToString(e.full[:]),
		DayVar: e.dayVar, DayWhy: e.dayWhy, Floor: e.floors, Track: e.track, Host: e.host,
	})
	if err != nil {
		return nil
	}
	return b
}

// K is the long-wait factor in use.
func (e *Engine) K() float64 { return e.k }

// SetCache sets how many host states the engine keeps (cacheSize by
// default), 0 for none; it drops every one kept.
func (e *Engine) SetCache(n int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.cache.resize(n)
}

// hashOf is the h of the choice point at path in part.
func (e *Engine) hashOf(part int, path string) uint16 {
	if h, ok := e.hashes[part][path]; ok {
		return h
	}
	return choiceHash("", path)
}

// log reports an end of an error kind, when Options.Log is set.
func (e *Engine) log(kind string) {
	if e.logf != nil {
		e.logf(kind)
	}
}

// Has reports whether id is one the engine gives out.
func (e *Engine) Has(id string) bool {
	return story.EngineToken(id) || id == story.EngineRanOut || e.endSet[id]
}

// Endings are the ids of the reachable "end" commands, and of the last
// part's "done" commands.
func (e *Engine) Endings() []string { return slices.Clone(e.endings) }

// Sites are the ids of the reachable choice points.
func (e *Engine) Sites() []string { return slices.Clone(e.sites) }

// Assets are the picture entries (composites split) and clips the static
// text names.
func (e *Engine) Assets() (pictures, sounds []string) {
	return slices.Clone(e.pics), slices.Clone(e.sounds)
}

// Consulted are the texture entries the static text's picture names
// look at as they resolve, whether they resolve or not: Assets' pictures,
// and every other entry of the same names, of the names a composite's
// split gives and of their "_X" variants. A copy of the package that
// keeps them all learns and resolves the static text's pictures the same.
func (e *Engine) Consulted() []string { return slices.Clone(e.looked) }

// load gives the machine of a state: from the LRU (a clone), else by
// replay; a state of another build is carried first.
func (e *Engine) load(state []byte) (*machine, error) {
	p, err := decodePath(state)
	if err != nil {
		return nil, errNotState
	}
	if p.digest != e.digest {
		m, exact, _, err := e.carry(p)
		if err != nil {
			return nil, err
		}
		if !exact {
			return nil, story.ErrChanged
		}
		return m, nil
	}
	key := sha256.Sum256(state)
	e.mu.Lock()
	if c := e.cache.get(key); c != nil {
		m := c.clone()
		e.mu.Unlock()
		return m, nil
	}
	e.mu.Unlock()
	return e.replay(p)
}

// keep puts m in the LRU under its state. m is not changed afterwards.
func (e *Engine) keep(state []byte, m *machine) {
	key := sha256.Sum256(state)
	e.mu.Lock()
	e.cache.put(key, m)
	e.mu.Unlock()
}

// toMenu advances m until it stops (a menu or the end), at most limit
// Continues, and reports each event to f (nil for none).
func (m *machine) toMenu(limit int, f func(pre *machine, ev event)) {
	for n := 0; m.st.CanContinue() && n < limit; n++ {
		var pre *machine
		if f != nil && m.dayPossible() {
			pre = m.clone()
		}
		ev := m.advance()
		if f != nil {
			f(pre, ev)
		}
	}
}

// replay rebuilds the machine of a path of this build.
func (e *Engine) replay(p playPath) (*machine, error) {
	m, err := e.fresh(p.kept, e.k)
	if err != nil {
		return nil, err
	}
	for _, c := range p.log {
		m.toMenu(maxCount, nil)
		if !m.atMenu() || m.failed {
			return nil, errNotState
		}
		ch := m.st.Choices()
		if c.i >= len(ch) || e.hashOf(m.part, ch[c.i].Path) != c.h {
			return nil, errNotState
		}
		if _, err := m.choose(c.i); err != nil {
			return nil, errNotState
		}
	}
	if p.stop {
		m.toMenu(maxCount, nil)
		if m.st.CanContinue() {
			return nil, errNotState
		}
		return m, nil
	}
	for m.n < p.n {
		if !m.st.CanContinue() {
			return nil, errNotState
		}
		m.advance()
	}
	if !m.st.CanContinue() {
		return nil, errNotState // a stop is written as one
	}
	return m, nil
}

// carry replays a path of any build onto this one: each choice matched
// by its index when its hash agrees, else by the one choice with its
// hash. Exact when every choice matches and the count is reachable; else
// at is the last day mark passed before the mismatch (nil: the start).
func (e *Engine) carry(p playPath) (m *machine, exact bool, at *story.Mark, err error) {
	m, err = e.fresh(p.kept, e.k)
	if err != nil {
		return nil, false, nil, err
	}
	note := func(pre *machine, ev event) {
		switch {
		case ev.mark && pre != nil:
			at = &story.Mark{ID: story.EngineDay(ev.day), Label: dayLabel(ev.day), State: pre.path(), Vars: pre.vars()}
		case ev.menu:
			at = &story.Mark{ID: story.EngineDay(m.menuDay), Label: dayLabel(m.menuDay), State: m.path(), Vars: m.vars()}
		}
	}
	for _, c := range p.log {
		m.toMenu(maxCount, note)
		if !m.atMenu() || m.failed {
			return nil, false, at, nil
		}
		j := e.match(m, c)
		if j < 0 {
			return nil, false, at, nil
		}
		if _, err := m.choose(j); err != nil {
			return nil, false, at, nil
		}
	}
	if p.stop {
		m.toMenu(maxCount, note)
		if m.st.CanContinue() {
			return nil, false, at, nil
		}
		return m, true, at, nil
	}
	for m.n < p.n {
		if !m.st.CanContinue() {
			return nil, false, at, nil
		}
		var pre *machine
		if m.dayPossible() {
			pre = m.clone()
		}
		note(pre, m.advance())
	}
	return m, true, at, nil
}

// match finds the choice on offer that c names, or -1.
func (e *Engine) match(m *machine, c taken) int {
	ch := m.st.Choices()
	if c.i < len(ch) && e.hashOf(m.part, ch[c.i].Path) == c.h {
		return c.i
	}
	found := -1
	for j, x := range ch {
		if e.hashOf(m.part, x.Path) == c.h {
			if found >= 0 {
				return -1
			}
			found = j
		}
	}
	return found
}

func dayLabel(n int) string { return "Day " + strconv.Itoa(n) }

// Carry is a state, saved by any build, on this one.
func (e *Engine) Carry(state []byte) (now []byte, exact bool, at *story.Mark, err error) {
	p, err := decodePath(state)
	if err != nil {
		return nil, false, nil, errNotState
	}
	if p.digest == e.digest {
		if _, err := e.load(state); err != nil {
			return nil, false, nil, err
		}
		return state, true, nil, nil
	}
	m, exact, at, err := e.carry(p)
	if err != nil {
		return nil, false, nil, err
	}
	if !exact {
		return nil, false, at, nil
	}
	return m.path(), true, nil, nil
}

// Step plays on from state along target.
func (e *Engine) Step(state []byte, target string, vars story.Vars) (story.Turn, error) {
	t, _, err := e.step(state, target, vars)
	return t, err
}

// step is Step, also giving the machine the turn ends on.
func (e *Engine) step(state []byte, target string, vars story.Vars) (story.Turn, *machine, error) {
	var m *machine
	var err error
	if target == story.EngineStart {
		if state != nil {
			return story.Turn{}, nil, errStart
		}
		m, err = e.fresh(encodeKept(e.startKept(vars)), e.k)
	} else {
		m, err = e.load(state)
	}
	if err != nil {
		return story.Turn{}, nil, err
	}
	// The path the play starts from on this build: a state of another
	// build carried by load has this build's path, not the caller's bytes.
	start := m.path()
	var first *Class
	switch {
	case target == story.EngineStart || target == story.EngineGo:
	case strings.HasPrefix(target, "\x01c") && story.EngineToken(target):
		i, _ := strconv.Atoi(target[2:])
		if !m.atMenu() {
			return story.Turn{}, nil, errBadTarget
		}
		if first, err = m.choose(i); err != nil {
			return story.Turn{}, nil, errBadTarget
		}
	case strings.HasPrefix(target, "\x01day") && story.EngineToken(target):
	default:
		return story.Turn{}, nil, errBadTarget
	}
	t, end := e.play(m, first)
	if strings.HasPrefix(target, "\x01day") {
		if t.Mark == nil || t.Mark.ID != target || !bytes.Equal(t.Mark.State, start) {
			return story.Turn{}, nil, errBadTarget
		}
	}
	e.keep(t.State, end)
	return t, end, nil
}

// startKept is the Kept values a new play starts with, as stored.
func (e *Engine) startKept(vars story.Vars) map[string]any {
	out := map[string]any{}
	for _, name := range e.kept {
		switch x := vars[name].(type) {
		case float64:
			out[name] = x
		case float32:
			out[name] = float64(x)
		case int:
			out[name] = float64(x)
		case int64:
			out[name] = float64(x)
		case bool:
			if x {
				out[name] = float64(1)
			} else {
				out[name] = float64(0)
			}
		case string:
			out[name] = x
		}
	}
	return out
}

// play goes on from m and returns the turn and the machine it ends on.
// first is a player picture to post first (a picture choice taken); a
// story that then writes the same picture as the player's next line, the
// choice's own text, has it posted once.
func (e *Engine) play(m *machine, first *Class) (story.Turn, *machine) {
	var r story.Result
	var mark *story.Mark
	post := func(cl *Class, text string, player bool, beat time.Duration) {
		i := len(r.Lines)
		r.Lines = append(r.Lines, text)
		switch cl.Kind {
		case KindPicture:
			if r.Pictures == nil {
				r.Pictures = map[int]string{}
			}
			r.Pictures[i] = cl.Asset
		case KindAudio:
			if r.Audio == nil {
				r.Audio = map[int]string{}
			}
			r.Audio[i] = cl.Asset
		}
		if player {
			if r.Player == nil {
				r.Player = map[int]bool{}
			}
			r.Player[i] = true
		}
		if beat > 0 {
			for len(r.Beats) < i {
				r.Beats = append(r.Beats, 0)
			}
			r.Beats = append(r.Beats, beat)
		}
		r.Speaker = ""
		if cl.Texter {
			r.Speaker = strings.ToLower(e.host.Tag())
		}
	}
	// own posts a line of the app's own, its screens and dates: in
	// italics, nobody's, and not the last speaker's either. It comes
	// after a pause of beat.
	own := func(c Card, beat time.Duration) {
		who := r.Speaker
		cl := &Class{}
		if c.Picture != "" {
			cl = &Class{Kind: KindPicture, Asset: c.Picture}
		}
		if r.System == nil {
			r.System = map[int]bool{}
		}
		r.System[len(r.Lines)] = true
		post(cl, c.Text, false, beat)
		r.Speaker = who
	}
	finish := func(m *machine) (story.Turn, *machine) {
		if r.Beats != nil {
			for len(r.Beats) < len(r.Lines) {
				r.Beats = append(r.Beats, 0)
			}
		}
		t := story.Turn{Result: r, State: m.path(), Vars: m.vars(), Place: story.EngineGo, Mark: mark}
		if r.End {
			t.Vars[endedKey] = float64(1)
			if id := m.endID(); id != "" && e.endSet[id] {
				t.Place = id
			} else {
				t.Place = story.EngineRanOut
				if m.st.Ended() == ink.EndError || m.failed {
					e.log("error")
				} else {
					e.log("ranout")
				}
			}
		}
		return t, m
	}
	if first != nil {
		post(first, "", true, 0)
	}
	for budget := stepBudget; ; budget-- {
		if !m.st.CanContinue() {
			if !m.atMenu() {
				r.End = true
				return finish(m)
			}
			if m.menuDay > 0 {
				if len(r.Lines) > 0 || mark != nil {
					r.Next = story.EngineGo
					return finish(m)
				}
				mark = &story.Mark{ID: story.EngineDay(m.menuDay), Label: dayLabel(m.menuDay), State: m.path(), Vars: m.vars()}
				own(Card{Text: e.dayLine(m.menuDay, m.clock)}, cardBeat)
			}
			r.Choices = e.links(m)
			return finish(m)
		}
		if budget == 0 {
			r.Next = story.EngineGo
			return finish(m)
		}
		var pre *machine
		var preVars story.Vars
		if m.dayPossible() {
			pre = m.clone()
			preVars = pre.vars()
		}
		ev := m.advance()
		if ev.mark && pre != nil {
			if len(r.Lines) > 0 || mark != nil {
				r.Next = story.EngineGo
				return finish(pre)
			}
			mark = &story.Mark{ID: story.EngineDay(ev.day), Label: dayLabel(ev.day), State: pre.path(), Vars: preVars}
		}
		if ev.opens || ev.date != "" {
			first := ev.part == 0 && ev.opens // nothing is before the play's first
			var cards []Card
			date := ev.date
			if ev.opens {
				var d string
				if cards, d = e.opening(ev.part); d != "" {
					date = d
				}
			}
			if date != "" {
				cards = append(slices.Clone(cards), Card{Text: date})
			}
			for i, c := range cards {
				beat := cardBeat
				if i == 0 {
					// The wait the story put before its line comes before
					// what is posted ahead of it.
					if beat = max(beat, ev.beat); first {
						beat = ev.beat
					}
					ev.beat = 0
				}
				own(c, beat)
			}
		}
		if cl := ev.line; cl != nil {
			echo := first != nil && cl.Player && cl.Kind == first.Kind && cl.Asset == first.Asset
			if cl.Kind != KindTyping {
				first = nil
			}
			switch {
			case echo: // posted already
			case ev.reply:
				// The chat posts the choice's Reply for a message; a
				// picture or a clip is posted as the player's.
				if cl.Kind == KindPicture || cl.Kind == KindAudio {
					post(cl, "", true, 0)
				}
			case cl.Kind == KindMessage:
				post(cl, cl.Text, cl.Player, ev.beat)
			case cl.Kind == KindPicture || cl.Kind == KindAudio:
				post(cl, "", cl.Player, ev.beat)
			}
		}
		if ev.cut {
			r.Delay, r.Next, r.OwnBusy = ev.delay, story.EngineGo, ev.status
			if ev.busy != "" {
				r.Lines = append(r.Lines, "["+ev.busy+"]")
				if r.Beats != nil {
					r.Beats = append(r.Beats, 0)
				}
			}
			return finish(m)
		}
	}
}

// links are the menu's choices: the button text (📷 for a picture,
// numbered when several show), and each other choice's Reply preview.
func (e *Engine) links(m *machine) []story.Link {
	ch := m.st.Choices()
	out := make([]story.Link, len(ch))
	var pics []int
	for j, c := range ch {
		label, pic := e.host.Label(c.Text)
		out[j] = story.Link{Text: label, Target: story.EngineChoice(j)}
		if pic {
			pics = append(pics, j)
			continue
		}
		out[j].Reply = e.preview(m, j)
	}
	if len(pics) > 1 {
		for n, j := range pics {
			out[j].Text += " " + strconv.Itoa(n+1)
		}
	}
	return out
}

// preview is choice j's Reply: the text of the first message after it,
// on a clone, "" when the first reply line is no message or none comes
// before the turn would stop.
func (e *Engine) preview(m *machine, j int) string {
	c := m.clone()
	if _, err := c.choose(j); err != nil {
		return ""
	}
	for n := 0; n < stepBudget && c.st.CanContinue(); n++ {
		ev := c.advance()
		if ev.reply {
			if ev.line.Kind == KindMessage {
				return ev.line.Text
			}
			return ""
		}
		if ev.cut || c.atMenu() {
			break
		}
	}
	return ""
}

// Run plays once through Step with random choices.
func (e *Engine) Run(rng *rand.Rand, limit int, kept story.Vars) story.RunResult {
	res := story.RunResult{Kept: story.Vars{}}
	for _, k := range e.kept {
		if x, ok := kept[k]; ok {
			res.Kept[k] = x
		}
	}
	offered := map[string]bool{}
	var last *machine
	var state []byte
	target, vars := story.EngineStart, story.Vars{}
	for k, v := range res.Kept {
		vars[k] = v
	}
loop:
	for n := 0; ; n++ {
		if n >= limit {
			res.Stuck = true
			break
		}
		t, m, err := e.step(state, target, vars)
		if err != nil {
			res.Err = err
			break
		}
		last = m
		for _, k := range e.kept {
			if x, ok := t.Vars[k]; ok {
				res.Kept[k] = x
			} else {
				delete(res.Kept, k)
			}
		}
		switch {
		case t.End && t.Place == story.EngineRanOut:
			res.Err = errRanOut
			break loop
		case t.End:
			res.End = t.Place
			break loop
		case len(t.Choices) > 0:
			for _, c := range m.st.Choices() {
				if id, ok := e.siteOf[m.part][c.Path]; ok {
					offered[id] = true
				}
			}
			target = t.Choices[rng.IntN(len(t.Choices))].Target
		default:
			target = story.EngineGo
		}
		state, vars = t.State, t.Vars
	}
	res.Offered = sortedNames(offered)
	res.Counts = map[string]int{}
	if last != nil {
		res.Counts["days"] = last.days
		res.Counts["floors"] = last.floors
		res.Counts["replyOdd"] = last.replyOdd
		if res.End != "" && last.lastPost == KindAudio {
			res.Counts["voiceLastEnding"] = 1
		}
	}
	return res
}
