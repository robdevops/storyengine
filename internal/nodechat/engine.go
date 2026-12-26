package nodechat

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/robdevops/storyengine/story"
)

// version is the format of the engine's states.
const version = 1

// Ending is the story's one ending: its last chapter's end.
const Ending = "\x01end:1"

// AnswerVar is the variable an Input's answer comes in.
const AnswerVar = "answer"

const (
	// longWait is the shortest wait posted as a delay, rather than as a
	// pause before a line.
	longWait = time.Minute
	// stepBudget is the most nodes one Step runs.
	stepBudget = 20_000
	// nameLength is the most a typed name keeps, in UTF-16 code units.
	nameLength = 30
)

// Options are what the engine needs besides the graph.
type Options struct {
	// Text is a term's text in the story's language.
	Text func(term string) (string, bool)
	// Lang is the language a media package's file is looked up by.
	Lang string
	// Picture names a picture of the build, for Result.Pictures; nil
	// shows none.
	Picture func(Pic) string
	// Labelled names a picture of the build with labels on it, as Picture
	// does; nil shows it without them.
	Labelled func(Pic, []Label) string
	// Video names a file's video, for Result.Videos; nil plays none.
	Video func(File) string
	// Sound names a sound clip of the build, for Result.Audio; nil plays
	// none.
	Sound func(Pic) string
	// Now is the time as the story is played, for the dates its texts
	// name.
	Now func() time.Time
}

// Engine plays a Game. It is safe for concurrent use: it keeps nothing
// per play.
type Engine struct {
	g      *Game
	o      Options
	eps    []episode
	digest string
	sites  []string
	media  map[string]int
	asked  map[string]bool // the nodes a condition or the game's code asks of, as CHAPTER_ID
	pics   []string
	sounds []string
	on     map[*Media][]spotted // the things to look at on each picture
}

// episode is what the engine works out of an Episode.
type episode struct {
	*Episode
	chats map[string]chat
	sites map[int]string
	// awaits are the callbacks that an event elsewhere ends.
	awaits map[string]bool
}

// chat is what is known of a chat before it is played.
type chat struct {
	group, hidden bool
	partner       int // who a chat with one person is with, -1 if not known
}

// Errors of New, Step and Carry.
var (
	ErrNoStory  = errors.New("a chat node graph with no chapter that can start")
	errNotState = errors.New("not a state of this story")
	errTarget   = errors.New("not a place the play is at")
	errStart    = errors.New("a new play has no state")
)

// New is the engine of g.
func New(g *Game, o Options) (*Engine, error) {
	e := &Engine{g: g, o: o, media: map[string]int{}, asked: map[string]bool{}}
	h := sha256.New()
	fmt.Fprintf(h, "nodechat %d\n", version)
	for i, m := range g.Media {
		if _, ok := e.media[m.Ref]; !ok && m.Ref != "" {
			e.media[m.Ref] = i
		}
	}
	ask := func(a Ask) {
		if a.Op == askNode || a.Op == askNodeMiss {
			e.asked[a.Flag] = true
		}
	}
	if g.Code != nil {
		for _, f := range g.Code.Facts {
			if f.Kind == factNode {
				e.asked[f.Ref] = true
			}
		}
	}
	for i := range g.Episodes {
		ep := episode{Episode: &g.Episodes[i], chats: map[string]chat{}, sites: map[int]string{}, awaits: map[string]bool{}}
		ep.ends()
		if ep.Start < 0 {
			return nil, fmt.Errorf("%w: chapter %d", ErrNoStory, i+1)
		}
		fmt.Fprintf(h, "chapter %d\n", ep.Start)
		for j, n := range ep.Nodes {
			fmt.Fprintf(h, "%d %d %q %d %v %q %q %q %v %v %+v\n", n.Kind, n.Op, n.ID, n.Path, n.Links, n.Term, n.Flag, n.Arg, n.Group, n.Secs, n.Props.Ask)
			if n.Props.Ask != nil {
				ask(*n.Props.Ask)
			}
			if n.Kind == Condition && n.Op == condNode {
				ask(Ask{Op: askNode, Flag: n.Arg + "_" + n.Flag})
			}
			if n.Kind == Loop && n.Op == loopStart {
				ep.sites[j] = ""
			}
			if n.Kind == Callback && ep.puzzle(&ep.Nodes[j]).kind == asksHub && len(ep.Nodes[j].normal()) > 0 {
				ep.sites[j] = ""
			}
			if n.Kind == Reply {
				ep.sources(j, 0)
			}
		}
		for _, j := range slices.Sorted(maps.Keys(ep.sites)) {
			id := fmt.Sprintf("\x01site:%d:%d", i+1, j)
			ep.sites[j] = id
			e.sites = append(e.sites, id)
		}
		ep.known()
		e.eps = append(e.eps, ep)
	}
	if len(e.eps) == 0 {
		return nil, ErrNoStory
	}
	e.digest = hex.EncodeToString(h.Sum(nil)[:8])
	e.place()
	e.scan()
	return e, nil
}

// finish is the method that ends a callback, called by an event.
const finish = "CallFinalContactDecision"

// ends notes the components that events of the chapter end.
func (ep *episode) ends() {
	for i := range ep.Nodes {
		for _, ev := range ep.Nodes[i].Events {
			for _, c := range ep.Events[ev.Arg] {
				if ev.Kind == EventGeneric && c.Method == finish && c.Ref != "" {
					ep.awaits[c.Ref] = true
				}
			}
		}
	}
}

// sources notes the nodes whose answers lead to node j, past conditions,
// as places to choose.
func (ep *episode) sources(j, depth int) {
	for _, f := range ep.Nodes[j].From {
		switch n := ep.Nodes[f]; {
		case n.Kind == Loop && n.Op == loopBranch:
			continue
		case n.Kind == Condition && depth < 8:
			ep.sources(f, depth+1)
		}
		ep.sites[f] = ""
	}
}

// known works out what each chat is: a group, a chat of others, or one
// with one person.
func (ep *episode) known() {
	count := map[string]map[int]int{}
	for i := range ep.Nodes {
		n := &ep.Nodes[i]
		k := ep.key(i)
		c, ok := ep.chats[k]
		if !ok {
			c.partner = -1
		}
		if n.Kind == Progress {
			c.group = c.group || n.Props.Group
			c.hidden = c.hidden || n.Props.Hidden
			if len(n.Props.Partners) == 1 && !n.Props.Group {
				c.partner = n.Props.Partners[0]
			}
		}
		if n.Kind == Chat && n.Who >= 0 {
			if count[k] == nil {
				count[k] = map[int]int{}
			}
			count[k][n.Who]++
		}
		ep.chats[k] = c
	}
	for i := range ep.Nodes {
		for _, ev := range ep.Nodes[i].Events {
			if ev.Path < 0 {
				continue
			}
			c := ep.chats[ep.key(ev.Path)]
			switch ev.Kind {
			case EventNewContact:
				if c.partner < 0 {
					c.partner = ev.Who
				}
			case EventNewGroup:
				c.group = true
			}
			ep.chats[ep.key(ev.Path)] = c
		}
	}
	for k, c := range ep.chats {
		if c.partner >= 0 {
			continue
		}
		best := 0
		for _, w := range slices.Sorted(maps.Keys(count[k])) {
			if count[k][w] > best {
				best, c.partner = count[k][w], w
			}
		}
		ep.chats[k] = c
	}
}

// key is node i's chat: its ProgressNode's flag, which several can share.
func (ep *episode) key(i int) string {
	p := ep.Nodes[i].Path
	if p < 0 {
		return ""
	}
	return ep.Nodes[p].Flag
}

// normal are n's links but the other way, and alt that way, -1 for none.
func (n *Node) normal() []int {
	var out []int
	for _, l := range n.Links {
		if !l.Alt {
			out = append(out, l.To)
		}
	}
	return out
}

func (n *Node) alt() int {
	for _, l := range n.Links {
		if l.Alt {
			return l.To
		}
	}
	return -1
}

func (n *Node) first() int {
	if t := n.normal(); len(t) > 0 {
		return t[0]
	}
	return -1
}

// contact is what callback n asks of the program.
func (ep *episode) contact(n *Node) Contact { return ep.Contacts[n.Flag] }

// scan lists the pictures the story can show, and the sound clips it can
// play.
func (e *Engine) scan() {
	pics, sounds := map[string]bool{}, map[string]bool{}
	start := &machine{e: e, s: &state{}}
	for i := range e.g.Media {
		m := &e.g.Media[i]
		f := e.fileOf(m)
		if s := start.shot(m); s != "" {
			pics[s] = true
		}
		if s := e.sound(f.Sound); s != "" {
			sounds[s] = true
		}
	}
	for _, p := range e.g.People {
		if s := e.picture(p.Face); s != "" {
			pics[s] = true
		}
	}
	for _, p := range e.AllPlaces() {
		for _, s := range p.Pictures {
			pics[s] = true
		}
	}
	e.pics, e.sounds = slices.Sorted(maps.Keys(pics)), slices.Sorted(maps.Keys(sounds))
}

func (e *Engine) picture(p Pic) string {
	if p.None() || e.o.Picture == nil {
		return ""
	}
	return e.o.Picture(p)
}

// fileOf is media m's file in the story's language, else the one for the
// rest, with the subtitles of that one if its own has none.
func (e *Engine) fileOf(m *Media) File {
	rest := m.Files[""]
	f, ok := m.Files[e.o.Lang]
	if !ok {
		return rest
	}
	if len(f.Said) == 0 {
		f.Said = rest.Said
	}
	return f
}

// video names f's video, "" for none.
func (e *Engine) video(f File) string {
	if f.Video == "" || e.o.Video == nil {
		return ""
	}
	return e.o.Video(f)
}

// native is whether media m's file is in the story's language: made for
// it, and for no other.
func (e *Engine) native(m *Media) bool {
	f, ok := m.Files[e.o.Lang]
	if !ok || e.o.Lang == "" {
		return false
	}
	for l, o := range m.Files {
		if l != "" && l != e.o.Lang && o.Video == f.Video {
			return false
		}
	}
	return true
}

// Videos is each video of the story in its language, once, as
// Result.Videos name it.
func (e *Engine) Videos() []string {
	seen := map[string]bool{}
	for i := range e.g.Media {
		if s := e.video(e.fileOf(&e.g.Media[i])); s != "" {
			seen[s] = true
		}
	}
	return slices.Sorted(maps.Keys(seen))
}

// sound names a sound clip, "" for none.
func (e *Engine) sound(p Pic) string {
	if p.None() || e.o.Sound == nil {
		return ""
	}
	return e.o.Sound(p)
}

// state is a play as Step gives and takes it.
type state struct {
	V string `json:"v"` // the format and the graph
	E int    `json:"e"` // the chapter, from 0
	N string `json:"n,omitempty"`
	// B is what is remembered as the chapter started, C and X what has
	// been remembered or changed, and forgotten, since.
	B map[string]int `json:"b,omitempty"`
	C map[string]int `json:"c,omitempty"`
	X []string       `json:"x,omitempty"`
	// R are the characters renamed, by their name in the graph: a term;
	// as the chapter started, and since.
	R map[string]string `json:"r,omitempty"`
	M map[string]string `json:"m,omitempty"`
	// S is set once the chapter has started, D at the story's end, and F
	// too if it ran out.
	S bool `json:"s,omitempty"`
	D bool `json:"d,omitempty"`
	F bool `json:"f,omitempty"`
	// L and O are the branches left of each loop and set of chats.
	L map[string][]int `json:"l,omitempty"`
	O map[string][]int `json:"o,omitempty"`
	P []*lane          `json:"p,omitempty"` // the chats, by when they started
	I string           `json:"i,omitempty"` // the chat whose typed answer is asked for, with a "+" before
	H []held           `json:"h,omitempty"` // what the characters' profiles hold, in order
	K int              `json:"k,omitempty"` // how many of H were held as the chapter started
}

// lane is one chat's place.
type lane struct {
	K string `json:"k"`
	Q []item `json:"q,omitempty"`
	// A is the answers it waits at, and W the typed one: the node, 0 for
	// none, else its place and one. Z is set once a wrong one was typed.
	A   *item `json:"a,omitempty"`
	W   int   `json:"w,omitempty"`
	Z   bool  `json:"z,omitempty"`
	Cur int   `json:"c,omitempty"` // the last node, and one
	// By and Len are who wrote last there, and one, and how long it was.
	By  int `json:"b,omitempty"`
	Len int `json:"n,omitempty"`
	// Due is when the first of Q is done, in ms from now.
	Due int64 `json:"d,omitempty"`
}

// item is a node to run: from is the node whose answers are offered if
// it is one, and prev the node before it.
type item struct {
	N    int `json:"n"`
	From int `json:"f"`
	Prev int `json:"p"`
}

// alone is node n with none before it.
func alone(n int) item { return item{N: n, From: -1, Prev: -1} }

func (s *state) bytes() []byte {
	b, err := json.Marshal(s)
	if err != nil {
		panic(err) // a state of ints and strings always encodes
	}
	return b
}

func (s *state) get(k string) (int, bool) {
	if v, ok := s.C[k]; ok {
		return v, true
	}
	if slices.Contains(s.X, k) {
		return 0, false
	}
	v, ok := s.B[k]
	return v, ok
}

func (s *state) set(k string, v int) {
	s.X = slices.DeleteFunc(s.X, func(x string) bool { return x == k })
	if s.C == nil {
		s.C = map[string]int{}
	}
	s.C[k] = v
}

func (s *state) forget(k string) {
	delete(s.C, k)
	if _, ok := s.B[k]; ok && !slices.Contains(s.X, k) {
		s.X = append(s.X, k)
	}
}

// decode is b as a state of any build.
func decode(b []byte) (*state, error) {
	s := &state{}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if len(b) == 0 || !bytes.HasPrefix(b, []byte("{")) || d.Decode(s) != nil || d.More() || s.V == "" || s.E < 0 {
		return nil, errNotState
	}
	return s, nil
}

// fits reports whether s is a state of this graph.
func (e *Engine) fits(s *state) bool {
	if s.E >= len(e.eps) || !s.S && (len(s.P) > 0 || s.D) || s.F && !s.D {
		return false
	}
	n := len(e.eps[s.E].Nodes)
	in := func(x int) bool { return x >= 0 && x < n }
	for _, m := range []map[string][]int{s.L, s.O} {
		for _, l := range m {
			for _, x := range l {
				if !in(x) {
					return false
				}
			}
		}
	}
	for _, p := range s.P {
		if p == nil || p.W < 0 || p.W > n || p.By < 0 || p.By > len(e.g.People) || p.Cur < 0 || p.Cur > n {
			return false
		}
		q := p.Q
		if p.A != nil {
			q = append(slices.Clone(q), *p.A)
		}
		for _, x := range q {
			if !in(x.N) || x.From < -1 || x.From >= n || x.Prev < -1 || x.Prev >= n {
				return false
			}
		}
	}
	return s.I == "" || s.typed() != nil
}

// typed is the chat whose typed answer is asked for.
func (s *state) typed() *lane {
	for _, p := range s.P {
		if "+"+p.K == s.I && p.W > 0 {
			return p
		}
	}
	return nil
}

// start is s as its chapter started.
func (e *Engine) start(s *state) *state {
	h := s.H
	if s.S {
		h = h[:min(max(s.K, 0), len(h))]
	}
	return &state{V: e.digest, E: s.E, N: s.N, B: s.B, R: s.R, H: slices.Clone(h)}
}

func (e *Engine) label(i int) string { return "Episode " + strconv.Itoa(i+1) }

func (e *Engine) mark(s *state) *story.Mark {
	return &story.Mark{ID: story.EngineDay(s.E + 1), Label: e.label(s.E), State: e.start(s).bytes()}
}

// Episodes is how many chapters the story has, and FirstLabel the
// first's.
func (e *Engine) Episodes() int      { return len(e.eps) }
func (e *Engine) FirstLabel() string { return e.label(0) }

// Has reports whether id is one the engine gives out.
func (e *Engine) Has(id string) bool {
	return story.EngineToken(id) || id == Ending || id == story.EngineRanOut
}

// Endings are the story's one.
func (e *Engine) Endings() []string { return []string{Ending} }

// Sites are the nodes answers are offered at.
func (e *Engine) Sites() []string { return slices.Clone(e.sites) }

// Assets are the media packages' pictures.
func (e *Engine) Assets() (pictures, sounds []string) {
	return slices.Clone(e.pics), slices.Clone(e.sounds)
}

// Carry is state b, saved by any build, on this one: exact on the same
// graph, or between chapters; else at is its chapter's start.
func (e *Engine) Carry(b []byte) (now []byte, exact bool, at *story.Mark, err error) {
	s, err := decode(b)
	if err != nil {
		return nil, false, nil, err
	}
	if s.V == e.digest {
		if !e.fits(s) {
			return nil, false, nil, errNotState
		}
		return b, true, nil, nil
	}
	if s.E >= len(e.eps) {
		return nil, false, nil, nil
	}
	if !s.S {
		return e.start(s).bytes(), true, nil, nil
	}
	return nil, false, e.mark(s), nil
}

// TakesNames reports that the story asks the reader's name.
func (e *Engine) TakesNames() bool { return true }

// NameAsked is story.AsksName if b is at that question.
func (e *Engine) NameAsked(b []byte) int {
	s, err := decode(b)
	if err != nil || s.V != e.digest || !e.fits(s) || s.I == "" {
		return 0
	}
	ep := &e.eps[s.E]
	if ep.puzzle(&ep.Nodes[s.typed().W-1]).kind == asksName {
		return story.AsksName
	}
	return 0
}

// Step plays on from state b along target.
func (e *Engine) Step(b []byte, target string, vars story.Vars) (story.Turn, error) {
	s := &state{V: e.digest}
	if target == story.EngineStart {
		if b != nil {
			return story.Turn{}, errStart
		}
	} else {
		var err error
		if s, err = decode(b); err != nil {
			return story.Turn{}, err
		}
		if s.V != e.digest {
			now, exact, _, err := e.Carry(b)
			if err != nil {
				return story.Turn{}, err
			}
			if !exact {
				return story.Turn{}, story.ErrChanged
			}
			s, _ = decode(now)
		}
	}
	t, s, _, err := e.step(s, target, vars)
	if err != nil {
		return story.Turn{}, err
	}
	t.State = s.bytes()
	return t, nil
}

// step is Step on a decoded state, changed in place: the turn, its State
// unset, the new state, and the sites of the turn's choices.
func (e *Engine) step(s *state, target string, vars story.Vars) (story.Turn, *state, []string, error) {
	fail := func(err error) (story.Turn, *state, []string, error) { return story.Turn{}, nil, nil, err }
	if !e.fits(s) || s.D {
		return fail(errNotState)
	}
	for i := range s.H { // all of the last turn's lines are posted
		s.H[i].B = 0
	}
	if !s.S {
		s.K = len(s.H)
	}
	e.keepsPlaces(s)
	m := &machine{e: e, ep: &e.eps[s.E], s: s}
	if name, _ := vars[story.ReaderName].(string); s.N == "" {
		s.N = trimName(story.FirstName(name))
	}
	switch {
	case !s.S:
		if target != story.EngineStart && target != story.EngineGo && target != story.EngineDay(s.E+1) {
			return fail(errTarget)
		}
		mark := e.mark(s)
		s.S = true
		m.add(alone(m.ep.Start), 0)
		t, sites := m.run()
		t.Mark = mark
		return t, m.s, sites, nil
	case s.I != "":
		if target != story.EngineGo {
			return fail(errTarget)
		}
		text, _ := vars[AnswerVar].(string)
		m.answer(text)
	case strings.HasPrefix(target, "\x01c") && story.EngineToken(target):
		if m.busy() {
			return fail(errTarget)
		}
		i, _ := strconv.Atoi(target[2:])
		o := m.offers()
		if i >= len(o) {
			return fail(errTarget)
		}
		m.take(o[i])
	case target == story.EngineGo && m.busy():
	default:
		return fail(errTarget)
	}
	t, sites := m.run()
	return t, m.s, sites, nil
}

// trimName is a name as the story keeps it.
func trimName(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	units := 0
	for i, r := range text {
		if units += utf16.RuneLen(r); units > nameLength {
			return strings.TrimSpace(text[:i])
		}
	}
	return text
}

// machine is a play under way in one Step.
type machine struct {
	e  *Engine
	ep *episode
	s  *state
	r  story.Result
	// now is the time in this turn, in ms, and last the last line's.
	now, last int64
	n         int // nodes run
}

func (m *machine) busy() bool {
	return slices.ContainsFunc(m.s.P, func(p *lane) bool { return len(p.Q) > 0 })
}

// lane is the chat k, made if there is none.
func (m *machine) lane(k string) *lane {
	for _, p := range m.s.P {
		if p.K == k {
			return p
		}
	}
	p := &lane{K: k}
	m.s.P = append(m.s.P, p)
	return p
}

// add puts x at the end of its chat's queue.
func (m *machine) add(x item, extra int64) {
	if x.N < 0 {
		return
	}
	p := m.lane(m.ep.key(x.N))
	p.Q = append(p.Q, x)
	if len(p.Q) == 1 {
		p.Due = m.now + extra + m.cost(p)
	}
}

// goOn queues node to, which follows x.
func (m *machine) goOn(x item, to int) {
	if to < 0 {
		return
	}
	from := x.N
	if m.ep.Nodes[x.N].Kind == Condition && x.Prev >= 0 {
		from = x.Prev
	}
	m.add(item{to, from, x.N}, 0)
}

func clamp(x, lo, hi float64) float64 { return max(lo, min(x, hi)) }

func (s Span) mid() float64 { return (s.Min + s.Max) / 2 }

func ms(secs float64) int64 { return int64(clamp(secs, 0, 1e6) * 1000) }

// cost is how long the first of p's queue takes, in ms: what is read
// and typed before a message comes, a pause, or nothing.
func (m *machine) cost(p *lane) int64 {
	n := &m.ep.Nodes[p.Q[0].N]
	idle, typing := m.times(p, n)
	return idle + typing
}

func (m *machine) times(p *lane, n *Node) (idle, typing int64) {
	t := &m.e.g.Times
	switch n.Kind {
	case Chat:
		read := clamp(float64(p.Len)*t.PerReading, t.Reading.Min, t.Reading.Max)
		if p.Len == 0 {
			read = t.Reaction.mid()
		} else if n.Who >= 0 && p.By == n.Who+1 {
			read *= t.Own
		}
		write := clamp(float64(m.length(n.Term))*t.PerTyping, t.Typing.Min, t.Typing.Max)
		if n.Who >= 0 && m.e.g.People[n.Who].Speed > 0 {
			write *= m.e.g.People[n.Who].Speed
		}
		return ms(read), ms(write + n.Props.Typo + n.Props.Pause)
	case Wait:
		return ms(n.Secs), 0
	case Events:
		for _, ev := range n.Events {
			switch ev.Kind {
			case EventMedia:
				if ev.Who >= 0 {
					typing += ms(2 * t.Action.mid())
				}
			case EventTyping:
				typing += ms(ev.N)
			case EventAdd, EventRemove, EventLeave:
				idle += ms(t.Action.mid() / 4)
			}
		}
	}
	return idle, typing
}

func (m *machine) length(term string) int {
	t, _ := m.e.o.Text(term)
	return len([]rune(t))
}

// run plays till every chat waits for the player, or a long wait, or the
// chapter's end.
func (m *machine) run() (story.Turn, []string) {
	turn := func() story.Turn {
		m.settled()
		for _, p := range m.s.P {
			if len(p.Q) > 0 {
				p.Due -= m.now
			} else {
				p.Due = 0
			}
		}
		for len(m.r.Waits) < len(m.r.Lines) {
			m.r.Waits = append(m.r.Waits, nil)
		}
		return story.Turn{Result: m.r, Place: story.EngineGo}
	}
	ranOut := func() (story.Turn, []string) {
		m.r.End, m.s.D, m.s.F = true, true, true
		t := turn()
		t.Place = story.EngineRanOut
		return t, nil
	}
	for {
		var p *lane
		for _, q := range m.s.P {
			if len(q.Q) > 0 && (p == nil || q.Due < p.Due) {
				p = q
			}
		}
		if p == nil {
			break
		}
		if m.n++; m.n > stepBudget {
			return ranOut()
		}
		if d := time.Duration(p.Due-m.now) * time.Millisecond; d >= longWait {
			m.now = p.Due
			m.r.Delay, m.r.Next = d, story.EngineGo
			return turn(), nil
		}
		m.now = max(m.now, p.Due)
		x := p.Q[0]
		p.Q = p.Q[1:]
		end := m.do(p, x)
		if end {
			return m.over(turn)
		}
		if len(p.Q) > 0 {
			// The next starts once this is done, unless do has just
			// queued it, which gave it its time.
			if p.Due <= m.now {
				p.Due = m.now + m.cost(p)
			}
		}
	}
	if q := m.s.typed(); q != nil {
		m.r.Input = m.input(q)
		return turn(), nil
	}
	o := m.offers()
	switch {
	case len(o) == 0:
		if m.release() {
			return m.run()
		}
		return ranOut()
	case len(o) == 1 && o[0].kind == offerType:
		m.s.I = "+" + o[0].p.K
		m.r.Input = m.input(o[0].p)
		return turn(), nil
	}
	many := slices.ContainsFunc(o, func(x offer) bool { return x.p != o[0].p })
	var sites []string
	for i, x := range o {
		l := story.Link{Text: m.offerText(x), Target: story.EngineChoice(i)}
		if many {
			l.Reply = l.Text
			l.Text = m.to(x.p) + l.Text
			if aside(l.Reply) {
				l.Reply = ""
			}
		}
		m.r.Choices = append(m.r.Choices, l)
		if x.kind == offerReply || x.kind == offerLook || x.kind == offerLeave {
			if id := m.ep.sites[x.site]; id != "" && !slices.Contains(sites, id) {
				sites = append(sites, id)
			}
		}
	}
	m.r.Views = m.views(o)
	return turn(), sites
}

// views says that offers o are views to look at, all of them videos that
// have nothing to read with them, and nothing else but going on; nil if
// they aren't.
func (m *machine) views(o []offer) *story.Views {
	var clips []story.Video
	last := len(o) - 1
	for i, x := range o {
		if x.site != o[0].site || i < last && x.kind != offerView || i == last && x.kind != offerOn {
			return nil
		}
		if x.kind == offerView {
			x := &m.e.g.Media[m.ep.Nodes[x.site].Views[x.node]]
			f := m.e.fileOf(x)
			name := m.e.video(f)
			if name == "" || len(f.Said) > 0 && !m.e.native(x) {
				return nil
			}
			clips = append(clips, story.Video{File: name, Text: m.offerText(o[i])})
		}
	}
	return &story.Views{Clips: clips, Counts: m.ep.Nodes[o[0].site].View}
}

// over ends the chapter: the next follows, or the story ends.
func (m *machine) over(turn func() story.Turn) (story.Turn, []string) {
	if m.s.E+1 == len(m.e.eps) {
		m.giveCode()
		m.s.P, m.s.D, m.r.End = nil, true, true
		t := turn()
		t.Place = Ending
		return t, nil
	}
	n := &state{V: m.s.V, E: m.s.E + 1, N: m.s.N, B: map[string]int{}, R: map[string]string{}, H: m.s.H}
	maps.Copy(n.B, m.s.B)
	for _, x := range m.s.X {
		delete(n.B, x)
	}
	maps.Copy(n.B, m.s.C)
	maps.Copy(n.R, m.s.R)
	maps.Copy(n.R, m.s.M)
	m.s = n
	m.r.Next = story.EngineGo
	return turn(), nil
}

// do runs node x of chat p; true at the chapter's end.
func (m *machine) do(p *lane, x item) bool {
	n := &m.ep.Nodes[x.N]
	if n.Kind != Reply {
		p.Cur = x.N + 1
		if k := strconv.Itoa(m.s.E+1) + "_" + n.ID; m.e.asked[k] {
			m.s.set("\x02"+k, 1)
		}
	}
	first, alt := n.first(), n.alt()
	both := func() {
		m.goOn(x, first)
		if alt >= 0 && !m.ep.Nodes[alt].Props.Timed {
			m.goOn(x, alt)
		}
	}
	switch n.Kind {
	case Reply:
		p.A = &x
	case Chat:
		m.say(p, n)
		both()
	case Wait:
		both()
	case Events:
		for i := range n.Events {
			m.event(p, x, &n.Events[i])
		}
		both()
	case Condition:
		m.condition(x, n)
	case Progress:
		if n.Props.Clear {
			p.Q, p.A, p.W, p.Z = nil, nil, 0, false
		}
		m.goOn(x, first)
	case Loop:
		m.loop(p, x, n)
	case Pearl:
		m.pearl(p, x, n)
	case Callback:
		m.callback(p, x, n)
	case Blockade:
		m.blockade(p, n)
		both()
	case Chapter:
		// A chapter's first node is one too, with a way on.
		if len(n.Links) == 0 {
			return true
		}
		m.goOn(x, first)
	case Decision:
		both()
	default:
		m.goOn(x, first)
	}
	return false
}

func (m *machine) condition(x item, n *Node) {
	yes := true
	switch n.Op {
	case condRemember, condComplexRemember:
		m.remember(n)
	case condIf:
		_, yes = m.s.get(n.Flag)
	case condComplexIf:
		yes = m.compare(n.Flag, n.Arg)
	case condNode:
		_, yes = m.s.get("\x02" + n.Arg + "_" + n.Flag)
	}
	if yes {
		m.goOn(x, n.first())
		if n.Props.Forget && n.Op == condIf {
			m.s.forget(n.Flag)
		}
		return
	}
	alt := n.alt()
	if alt < 0 {
		m.goOn(x, n.first())
		return
	}
	// A false question whose other way is only to remember something does
	// so, and stops there.
	if a := &m.ep.Nodes[alt]; a.Kind == Condition && (a.Op == condRemember || a.Op == condComplexRemember) && len(a.Links) == 0 {
		m.remember(a)
		return
	}
	m.goOn(x, alt)
}

func (m *machine) remember(n *Node) {
	v, _ := m.s.get(n.Flag)
	if op, num, ok := strings.Cut(n.Arg, "_"); ok && n.Op == condComplexRemember {
		d, _ := strconv.Atoi(num)
		if op == "-" {
			d = -d
		}
		v += d
	}
	m.s.set(n.Flag, v)
}

// compare is whether what is remembered of flag fits "OP_N".
func (m *machine) compare(flag, arg string) bool {
	v, ok := m.s.get(flag)
	op, num, _ := strings.Cut(arg, "_")
	n, err := strconv.Atoi(num)
	return ok && err == nil && compare(v, op, n)
}

func compare(v int, op string, n int) bool {
	switch op {
	case "==":
		return v == n
	case "<":
		return v < n
	case "<=":
		return v <= n
	case ">":
		return v > n
	case ">=":
		return v >= n
	case "!=":
		return v != n
	}
	return false
}

// holds is whether condition a is met; none is.
func (m *machine) holds(a *Ask) bool {
	if a == nil {
		return true
	}
	switch a.Op {
	case askIf, askMiss:
		_, ok := m.s.get(a.Flag)
		return ok == (a.Op == askIf)
	case askComplexIf, askComplexMiss:
		i := strings.LastIndex(a.Flag, "_")
		if i < 0 {
			return false
		}
		j := strings.LastIndex(a.Flag[:i], "_")
		if j < 0 {
			return false
		}
		return m.compare(a.Flag[:j], a.Flag[j+1:]) == (a.Op == askComplexIf)
	case askNode, askNodeMiss:
		_, ok := m.s.get("\x02" + a.Flag)
		return ok == (a.Op == askNode)
	}
	return false
}

// left are the branches left of the loop n belongs to.
func (m *machine) left(n *Node) []int {
	l, ok := m.s.L[n.Flag]
	if !ok {
		l = n.Group
	}
	// A branch with a mark of its own is offered by how many are left.
	open := 0
	for _, b := range l {
		x := &m.ep.Nodes[b]
		if m.inLoop(x, len(l)) && m.holds(x.Props.Ask) {
			open++
		}
	}
	if open == 1 {
		l = slices.DeleteFunc(slices.Clone(l), func(b int) bool { return !m.holds(m.ep.Nodes[b].Props.Ask) })
	}
	if !slices.ContainsFunc(l, func(b int) bool { return m.inLoop(&m.ep.Nodes[b], len(l)) }) {
		l = []int{}
	}
	m.setLoop(n.Flag, l)
	return l
}

func (m *machine) setLoop(flag string, l []int) {
	if m.s.L == nil {
		m.s.L = map[string][]int{}
	}
	m.s.L[flag] = l
}

// inLoop is whether branch b is offered with count left.
func (m *machine) inLoop(b *Node, count int) bool {
	if b.Flag == "" {
		return true
	}
	op, num, _ := strings.Cut(b.Flag, "_")
	n, err := strconv.Atoi(num)
	return err == nil && compare(count, op, n+1)
}

func (m *machine) loop(p *lane, x item, n *Node) {
	start := func(of *Node) int {
		if len(of.Group) > 0 {
			return of.Group[0]
		}
		return -1
	}
	switch n.Op {
	case loopStart:
		if len(m.left(n)) > 0 {
			// It doesn't take the place of an answer open in its chat,
			// which goes on with the story.
			if p.A == nil || m.ep.Nodes[p.A.N].Kind != Reply {
				p.A = &x
			}
			return
		}
		m.goOn(x, n.alt())
	case loopRewind, loopClose:
		b := start(n)
		if b < 0 {
			m.goOn(x, n.first())
			return
		}
		at := start(&m.ep.Nodes[b])
		if at < 0 {
			m.goOn(x, n.first())
			return
		}
		sn := &m.ep.Nodes[at]
		l := m.left(sn)
		if n.Op == loopClose {
			l = nil
		} else if !n.Props.Keep {
			l = slices.DeleteFunc(slices.Clone(l), func(y int) bool { return y == b })
		}
		m.setLoop(sn.Flag, append([]int{}, l...))
		to := n.first()
		if to < 0 {
			to = at
		}
		if alt := n.alt(); len(m.left(sn)) == 0 && alt >= 0 {
			to = alt
		}
		m.goOn(x, to)
	default:
		m.goOn(x, n.first())
	}
}

// pearlKey is where the state keeps what a set of chats last did.
func pearlKey(flag string) string { return "\x02pearl" + flag }

// shut closes the chats left of a set, but p.
func (m *machine) shut(p *lane, left []int) {
	for _, o := range left {
		if t := m.ep.Nodes[o].first(); t >= 0 {
			if q := m.lane(m.ep.key(t)); q != p {
				q.Cur, q.A, q.W, q.Z = 0, nil, 0, false
			}
		}
	}
}

// closeSet ends the set of chats flag as the story goes on past it, if
// none of them was taken up: they would lead to the same place again.
func (m *machine) closeSet(p *lane, flag string) {
	if op, ok := m.s.get(pearlKey(flag)); ok && op == pearlOpen {
		m.shut(p, m.s.O[flag])
		m.s.set(pearlKey(flag), pearlClose)
		m.s.O[flag] = []int{}
	}
}

// pearl opens the chats of a set, or goes on in one of them: a chat
// taken up leaves the set and closes the others, till a rewind opens
// those left again or a close ends them all.
func (m *machine) pearl(p *lane, x item, n *Node) {
	first := func(b int) int {
		if b < 0 {
			return -1
		}
		if g := m.ep.Nodes[b].Group; len(g) > 0 {
			return g[0]
		}
		return -1
	}
	b := first(x.N) // the branch
	at := x.N       // the set's first node
	if n.Op != pearlOpen {
		at = first(b)
	}
	if at < 0 {
		m.goOn(x, n.first())
		return
	}
	left, ok := m.s.O[n.Flag]
	if !ok {
		left = m.ep.Nodes[at].Group
	}
	left = append([]int{}, left...)
	set := func() {
		m.s.set(pearlKey(n.Flag), n.Op)
		if m.s.O == nil {
			m.s.O = map[string][]int{}
		}
		m.s.O[n.Flag] = left
	}
	switch n.Op {
	case pearlOpen:
		set()
		for _, o := range left {
			m.add(item{m.ep.Nodes[o].first(), o, o}, 0)
		}
	case pearlClose:
		m.shut(p, left)
		left = []int{}
		set()
		m.goOn(x, n.first())
	case pearlOccupy:
		left = slices.DeleteFunc(left, func(o int) bool { return o == b })
		set()
		m.shut(p, left)
		m.goOn(x, n.first())
	case pearlRewind:
		to := n.first()
		if to < 0 {
			to = at
		}
		if alt := n.alt(); len(left) == 0 && alt >= 0 {
			to = alt
		}
		m.goOn(x, to)
	}
}
