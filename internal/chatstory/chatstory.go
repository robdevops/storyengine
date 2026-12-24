// Package chatstory is the story.Engine of a chat game whose story is
// its own C# code (package chatvm plays its chapters): the chapters the
// game's loader plays, one after another, each a mark titled as the
// game's code titles it; the partner's lines, waited for as the game
// waits; the player's replies as drafts, edited as they are typed; the
// game's notes as the app's own lines; and the player's answers.
//
// Before a chapter the player is asked, as the game asks on its own
// screens, for what its code saves (chatvm.Game.Profile): before the
// first, their name and the name the chat shows their lines by, each
// typed; before each chapter that has icons, the icon they show, picked
// from that chapter's pictures or kept as it is. The name is always
// asked, as a play offers the first word of the player's display name
// on their chat network as its answer (story.NameTaker); the screen
// name is asked only when the chat network doesn't give one
// (story.ReaderName, story.ReaderHandle): their username there, else
// that first word.
//
// A play's state is the chapter it is in, the saved values as that
// chapter started and the answers given in it: each Step plays the
// chapter again from its start with those answers, which takes a few
// milliseconds, and posts what follows the last of them. The saved
// values are global, as the game's PlayerPrefs are: they are kept
// (Kept) across plays, so a chapter played again sees what later
// chapters set, as it does in the game.
package chatstory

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
	"time"
	"unicode/utf16"

	"github.com/robdevops/storyengine/internal/chatvm"
	"github.com/robdevops/storyengine/internal/clrvm"
	"github.com/robdevops/storyengine/internal/typedtext"
	"github.com/robdevops/storyengine/story"
)

// Kept is the one kept global of the engine's plays: the game's saved
// values, as encoded text.
const Kept = "prefs"

// The ids of the story's endings: the last chapter's end, and where
// that chapter's code can post a line saying the player goes away, its
// end once that line is posted (Away).
const (
	Ending = "\x01end:1"
	Away   = "\x01end:2"
)

// stateWait is how long each state of a draft is shown before the next,
// "typing…" shown throughout.
const stateWait = 2 * time.Second

// version is the format of the engine's states; a state of another
// version or another build of the game's code is carried (Carry).
const version = 1

// Options are what the engine shows that the game's code doesn't give.
type Options struct {
	// Code is the game's assembly as it is in the build: its digest
	// names the build in each state.
	Code []byte
	// Remember is the text of the note the game shows to say a choice
	// is remembered; "" if it isn't known, when the note is left out.
	Remember string
	// Overlay are the lines an end shows when its flag is set; none if
	// they aren't known.
	Overlay []string
	// Profile are the keys of the values the player is asked for before
	// a chapter (the package doc); a value whose key is "" isn't asked.
	Profile chatvm.Profile
	// Icons are the icons the player picks from before each chapter,
	// by its place in the story; a chapter with none asks for none.
	Icons [][]Icon
	// NameLength is the most a typed name keeps, in UTF-16 code units,
	// as the game's input fields take; 0 for no limit.
	NameLength int
}

// Icon is an icon the player can pick: ID is its value in the game's
// code, Picture the name of its picture, which Assets lists, and PNG
// the picture, which Picture gives.
type Icon struct {
	ID      int32
	Picture string
	PNG     []byte
}

// The questions before a chapter, as a state's Q names the one open.
const (
	askName = iota + 1
	askScreen
	askIcon
)

// AnswerVar is the variable an Input's answer comes in.
const AnswerVar = "answer"

// The app's own words for the questions.
const (
	askNameText   = "Your name?"
	askScreenText = "Your screen name?"
	askIconText   = "Pick your icon for this chapter."
	keepIconText  = "Keep current"
)

// Engine plays a chat game's story. It is safe for concurrent use: it
// keeps nothing per play.
type Engine struct {
	g      *chatvm.Game
	o      Options
	order  []int // the story's chapters, by their index in Code.Chapters
	labels []string
	sites  []string
	siteID map[clrvm.Caller]string
	digest string
	years  bool
	away   bool // the last chapter posts a line about the player
}

// Errors of Step and Carry.
var (
	ErrNoStory  = errors.New("a chat game with no chapter that plays to an end")
	errNotState = errors.New("not a state of this story")
	errTarget   = errors.New("not a place the play is at")
	errStart    = errors.New("a new play has no state")
)

// New is the engine of game g.
func New(g *chatvm.Game, o Options) (*Engine, error) {
	e := &Engine{g: g, o: o, order: g.Story(), siteID: map[clrvm.Caller]string{}}
	if len(e.order) == 0 {
		return nil, ErrNoStory
	}
	h := sha256.New()
	fmt.Fprintf(h, "chatstory %d\n", version)
	h.Write(o.Code)
	e.digest = hex.EncodeToString(h.Sum(nil)[:8])
	titles := g.Titles(len(e.order))
	e.years = titles != nil
	e.away = g.PostsPlayerNote(e.order[len(e.order)-1])
	for p, i := range e.order {
		label := "Chapter " + strconv.Itoa(p+1)
		if titles != nil {
			label = titles[p]
		}
		e.labels = append(e.labels, label)
		for k, s := range g.Sites(i) {
			if _, ok := e.siteID[s]; ok {
				continue
			}
			id := fmt.Sprintf("\x01site:%d:%d", p+1, k+1)
			e.siteID[s] = id
			e.sites = append(e.sites, id)
		}
	}
	return e, nil
}

// Chapters is how many chapters the story has, and Classes how many
// the game's code has.
func (e *Engine) Chapters() int { return len(e.order) }

// Classes is how many chapter classes the game's code has.
func (e *Engine) Classes() int { return len(e.g.Code.Chapters) }

// Titled reports whether the chapters' titles are the game's own, as
// its code gives them, rather than numbers.
func (e *Engine) Titled() bool { return e.years }

// Partner is the name the game shows the partner's lines by; "" if its
// code doesn't say.
func (e *Engine) Partner() string { return e.g.Partner }

// FirstLabel is the first chapter's title, the story's checkpoint.
func (e *Engine) FirstLabel() string { return e.labels[0] }

// state is a play as Step gives and takes it.
type state struct {
	// V names the engine's format and the game's build.
	V string `json:"v"`
	// C is the chapter, by its place in the story.
	C int `json:"c"`
	// P are the saved values as the chapter started (Prefs.Items).
	P []string `json:"p,omitempty"`
	// A are the answers given in the chapter, 1 to 3 each.
	A []int `json:"a,omitempty"`
	// O are the answers the choices shown give, by choice: set at a
	// choice. S is set once the chapter's start is posted, E at the end,
	// and R too if the play ran out there rather than ending.
	O []int `json:"o,omitempty"`
	S bool  `json:"s,omitempty"`
	E bool  `json:"e,omitempty"`
	R bool  `json:"r,omitempty"`
	// Q is the question open before the chapter starts (askName...);
	// P then holds the answers given so far.
	Q int `json:"q,omitempty"`
}

func (s state) bytes() []byte {
	b, err := json.Marshal(s)
	if err != nil {
		panic(err) // a state of ints and strings always encodes
	}
	return b
}

// decode is b as a state of any build; errNotState if it is none.
func decode(b []byte) (state, error) {
	var s state
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if len(b) == 0 || b[0] != '{' || d.Decode(&s) != nil || d.More() || s.V == "" || s.C < 0 || len(s.P)%2 != 0 || s.Q < 0 || s.Q > askIcon || s.Q > 0 && s.S {
		return state{}, errNotState
	}
	for _, a := range append(slices.Clone(s.A), s.O...) {
		if a < 1 || a > 3 {
			return state{}, errNotState
		}
	}
	if _, err := prefsOf(s.P); err != nil {
		return state{}, errNotState
	}
	return s, nil
}

// fits reports whether s is a state of this engine's story shape.
func (e *Engine) fits(s state) bool {
	switch {
	case s.C >= len(e.order):
		return false
	case !s.S:
		return len(s.A) == 0 && len(s.O) == 0 && !s.E && !s.R && (s.Q == 0 || slices.Contains(e.asks(s.C), s.Q))
	case s.E:
		return len(s.O) == 0 && (s.R || s.C == len(e.order)-1)
	}
	return len(s.O) > 0 && !s.R
}

// asks are the questions before chapter c, in order.
func (e *Engine) asks(c int) []int {
	var out []int
	if c == 0 && e.o.Profile.Name != "" {
		out = append(out, askName)
	}
	if c == 0 && e.o.Profile.Screen != "" {
		out = append(out, askScreen)
	}
	if e.o.Profile.Icon != "" && c < len(e.o.Icons) && len(e.o.Icons[c]) > 0 {
		out = append(out, askIcon)
	}
	return out
}

// prefsOf is the saved values of items, as Prefs.Items gives them.
func prefsOf(items []string) (chatvm.Prefs, error) {
	p := chatvm.Prefs{}
	for i := 0; i+1 < len(items); i += 2 {
		v, err := prefOf(items[i+1])
		if err != nil {
			return nil, err
		}
		p[items[i]] = v
	}
	return p, nil
}

// prefOf is the saved value of text, as Pref.Text gives it.
func prefOf(text string) (chatvm.Pref, error) {
	switch {
	case strings.HasPrefix(text, "s:"):
		return chatvm.Pref{String: text[2:], IsString: true}, nil
	case strings.HasPrefix(text, "i:"):
		n, err := strconv.ParseInt(text[2:], 10, 32)
		if err != nil {
			return chatvm.Pref{}, err
		}
		return chatvm.Pref{Int: int32(n)}, nil
	}
	return chatvm.Pref{}, errors.New("a saved value of no kind")
}

// keptText is the kept global of saved values p.
func keptText(p chatvm.Prefs) string {
	b, err := json.Marshal(p.Items())
	if err != nil {
		panic(err)
	}
	return string(b)
}

// keptPrefs is the saved values the kept global of vars holds; none if
// it holds none, or none that can be read.
func keptPrefs(vars story.Vars) chatvm.Prefs {
	text, ok := vars[Kept].(string)
	if !ok {
		return nil
	}
	var items []string
	if json.Unmarshal([]byte(text), &items) != nil || len(items)%2 != 0 {
		return nil
	}
	p, err := prefsOf(items)
	if err != nil {
		return nil
	}
	return p
}

// keptVars is vars with only the engine's kept global.
func keptVars(vars story.Vars) story.Vars {
	out := story.Vars{}
	if x, ok := vars[Kept]; ok {
		out[Kept] = x
	}
	return out
}

// Has reports whether id is one the engine gives out.
func (e *Engine) Has(id string) bool {
	return story.EngineToken(id) || id == story.EngineRanOut || id == Ending || e.away && id == Away
}

// Endings are the story's endings: the last chapter's end, and its end
// once the player has gone away if its code can say so.
func (e *Engine) Endings() []string {
	if e.away {
		return []string{Ending, Away}
	}
	return []string{Ending}
}

// Sites are the story's choice points: in each chapter, each place its
// code waits on an answer.
func (e *Engine) Sites() []string { return slices.Clone(e.sites) }

// Picture is the picture of an icon named name; an error if no icon has
// it.
func (e *Engine) Picture(name string) ([]byte, error) {
	for _, c := range e.o.Icons {
		for _, ic := range c {
			if ic.Picture == name && ic.PNG != nil {
				return ic.PNG, nil
			}
		}
	}
	return nil, fmt.Errorf("chatstory: no icon's picture %q", name)
}

// Assets are the icons' pictures, once each; the story plays no clips.
func (e *Engine) Assets() (pictures, sounds []string) {
	if e.o.Profile.Icon == "" {
		return nil, nil
	}
	for _, c := range e.o.Icons {
		for _, ic := range c {
			if !slices.Contains(pictures, ic.Picture) {
				pictures = append(pictures, ic.Picture)
			}
		}
	}
	slices.Sort(pictures)
	return pictures, nil
}

// Carry is state, saved by any build, on this one: exact when its
// answers still play on this build as they did; else at is the start of
// its chapter.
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
	if s.C >= len(e.order) {
		return nil, false, nil, nil
	}
	s.V = e.digest
	start := state{V: e.digest, C: s.C, P: s.P}
	if !s.S && s.Q == 0 {
		start = s
	}
	mark := &story.Mark{ID: story.EngineDay(s.C + 1), Label: e.labels[s.C], State: start.bytes(), Vars: story.Vars{Kept: keptText(mustPrefs(s.P))}}
	if !e.fits(s) {
		return nil, false, mark, nil
	}
	if s.S {
		prefs, _ := prefsOf(s.P)
		_, sp, err := chatvm.Play(e.g, chatvm.State{Prefs: prefs, Chapter: e.order[s.C], Number: s.C + 1, Answers: s.A})
		switch {
		case err != nil:
			return nil, false, mark, nil
		case sp == nil:
			if !s.E || len(s.O) > 0 {
				return nil, false, mark, nil
			}
		case !slices.Equal(offered(sp.Labels), s.O):
			return nil, false, mark, nil
		}
	}
	return s.bytes(), true, nil, nil
}

func mustPrefs(items []string) chatvm.Prefs {
	p, _ := prefsOf(items)
	return p
}

// offered is the answers of the choices of labels shown: each one with
// a label.
func offered(labels [3]string) []int {
	var out []int
	for i, l := range labels {
		if l != "" {
			out = append(out, i+1)
		}
	}
	return out
}

// Step plays on from state along target.
func (e *Engine) Step(b []byte, target string, vars story.Vars) (story.Turn, error) {
	t, _, err := e.step(b, target, vars)
	return t, err
}

// step is Step, also giving the site of the choice the turn ends on,
// "" if none or not known.
func (e *Engine) step(b []byte, target string, vars story.Vars) (story.Turn, string, error) {
	var s state
	if target == story.EngineStart {
		if b != nil {
			return story.Turn{}, "", errStart
		}
		s = state{V: e.digest}
		b = s.bytes()
	} else {
		var err error
		if s, err = decode(b); err != nil {
			return story.Turn{}, "", err
		}
		if s.V != e.digest {
			now, exact, _, err := e.Carry(b)
			if err != nil {
				return story.Turn{}, "", err
			}
			if !exact {
				return story.Turn{}, "", story.ErrChanged
			}
			b = now
			s, _ = decode(now)
		}
		if !e.fits(s) {
			return story.Turn{}, "", errNotState
		}
	}
	var answers []int
	cut := len(s.A) // the choice events before what this turn posts
	switch {
	case !s.S && s.Q == 0 && (target == story.EngineStart || target == story.EngineGo || target == story.EngineDay(s.C+1)):
		cut = 0
	case !s.S && s.Q > 0:
		return e.answer(s, target, vars)
	case s.S && len(s.O) > 0 && strings.HasPrefix(target, "\x01c") && story.EngineToken(target):
		j, _ := strconv.Atoi(target[2:])
		if j >= len(s.O) {
			return story.Turn{}, "", errTarget
		}
		answers = append(slices.Clone(s.A), s.O[j])
		cut = len(answers)
	default:
		return story.Turn{}, "", errTarget
	}
	prefs := mustPrefs(s.P)
	var mark *story.Mark
	if !s.S {
		for k, v := range keptPrefs(vars) {
			prefs[k] = v
		}
		mark = &story.Mark{ID: story.EngineDay(s.C + 1), Label: e.labels[s.C], State: b, Vars: keptVars(vars)}
		if q := e.fill(e.asks(s.C), 0, prefs, vars); q != 0 {
			t := e.ask(state{V: e.digest, C: s.C, P: prefs.Items(), Q: q}, prefs)
			t.Mark = mark
			return t, "", nil
		}
	}
	return e.play(s, prefs, answers, cut, mark, vars)
}

// play plays chapter s.C from saved values prefs, as they were when it
// started, with the answers given in it, the turn posting what comes
// after its cut-th choice.
func (e *Engine) play(s state, prefs chatvm.Prefs, answers []int, cut int, mark *story.Mark, vars story.Vars) (story.Turn, string, error) {
	start := prefs.Items()
	m, sp, err := chatvm.Play(e.g, chatvm.State{Prefs: prefs, Chapter: e.order[s.C], Number: s.C + 1, Answers: answers})
	t := e.turn(m, cut, s.C, len(answers))
	t.Mark = mark
	t.Place = story.EngineGo
	next := state{V: e.digest, C: s.C, P: start, A: answers, S: true}
	site := ""
	switch {
	case err != nil:
		t.Choices, t.Next, t.End, t.Place = nil, "", true, story.EngineRanOut
		next.E, next.R = true, true
		t.Vars = keptVars(vars)
		if m != nil {
			t.Vars = story.Vars{Kept: keptText(m.Prefs)}
		}
		t.State = next.bytes()
		return t, "", nil
	case sp != nil:
		next.O = offered(sp.Labels)
		if len(next.O) == 0 {
			t.End, t.Place = true, story.EngineRanOut
			next.E, next.R = true, true
			break
		}
		for j, a := range next.O {
			t.Choices = append(t.Choices, story.Link{Text: sp.Labels[a-1], Target: story.EngineChoice(j)})
		}
		site = e.siteID[sp.Site]
	case s.C+1 < len(e.order):
		next = state{V: e.digest, C: s.C + 1, P: m.Prefs.Items()}
		t.Next = story.EngineGo
	default:
		next.E = true
		t.End, t.Place = true, Ending
		if e.away && wentAway(m.Events) {
			t.Place = Away
		}
	}
	t.State = next.bytes()
	t.Vars = story.Vars{Kept: keptText(m.Prefs)}
	return t, site, nil
}

// ask is the turn that asks question s.Q before chapter s.C, the saved
// values so far prefs.
func (e *Engine) ask(s state, prefs chatvm.Prefs) story.Turn {
	t := story.Turn{State: s.bytes(), Place: story.EngineGo, Vars: story.Vars{Kept: keptText(prefs)}}
	switch s.Q {
	case askName, askScreen:
		q := askNameText
		if s.Q == askScreen {
			q = askScreenText
		}
		t.Input = &story.Input{Var: AnswerVar, Target: story.EngineGo, Ask: q, Reply: "$" + AnswerVar, Max: e.o.NameLength}
	case askIcon:
		r := &t.Result
		r.Lines = append(r.Lines, askIconText)
		r.Waits = append(r.Waits, []story.Span{{}})
		r.System = map[int]bool{0: true}
		r.Pictures = map[int]string{}
		for i, ic := range e.o.Icons[s.C] {
			n := iconKey(i)
			r.Pictures[len(r.Lines)] = ic.Picture
			r.System[len(r.Lines)] = true
			r.Lines = append(r.Lines, n)
			r.Waits = append(r.Waits, []story.Span{{}})
			t.Choices = append(t.Choices, story.Link{Text: n, Target: story.EngineChoice(i)})
		}
		t.Choices = append(t.Choices, story.Link{Text: keepIconText, Target: story.EngineChoice(len(e.o.Icons[s.C]))})
	}
	return t
}

// iconKey is the caption of the ith icon offered, from 0, and its
// choice's text: a letter in order, as a text menu keys it, the
// choice to keep the icon, last, taking the next; so the caption, the
// key and the place in the menu are one.
func iconKey(i int) string {
	if i < 26 {
		return string(rune('a' + i))
	}
	return strconv.Itoa(i + 1)
}

// answer takes the answer to question s.Q, along target with vars,
// and asks the next question or plays the chapter.
func (e *Engine) answer(s state, target string, vars story.Vars) (story.Turn, string, error) {
	prefs := mustPrefs(s.P)
	switch s.Q {
	case askName, askScreen:
		if target != story.EngineGo {
			return story.Turn{}, "", errTarget
		}
		text, _ := vars[AnswerVar].(string)
		name := TrimName(text, e.o.NameLength)
		if name == "" {
			return e.ask(s, prefs), "", nil
		}
		prefs[e.nameKey(s.Q)] = chatvm.Pref{String: name, IsString: true}
	case askIcon:
		icons := e.o.Icons[s.C]
		j, err := strconv.Atoi(strings.TrimPrefix(target, "\x01c"))
		if !strings.HasPrefix(target, "\x01c") || !story.EngineToken(target) || err != nil || j > len(icons) {
			return story.Turn{}, "", errTarget
		}
		if j < len(icons) {
			prefs[e.o.Profile.Icon] = chatvm.Pref{Int: icons[j].ID}
		}
	}
	asks := e.asks(s.C)
	if q := e.fill(asks, slices.Index(asks, s.Q)+1, prefs, vars); q != 0 {
		return e.ask(state{V: e.digest, C: s.C, P: prefs.Items(), Q: q}, prefs), "", nil
	}
	return e.play(state{V: e.digest, C: s.C}, prefs, nil, 0, nil, vars)
}

// TakesNames reports whether the story asks for a name that the
// reader's chat network can give (story.NameTaker).
func (e *Engine) TakesNames() bool { return e.o.Profile.Name != "" || e.o.Profile.Screen != "" }

// NameAsked is the name question open in b, a state of this engine's
// story: story.AsksName, story.AsksScreen, or 0 (story.NameTaker).
func (e *Engine) NameAsked(b []byte) int {
	s, err := decode(b)
	if err != nil || s.S {
		return 0
	}
	switch s.Q {
	case askName:
		return story.AsksName
	case askScreen:
		return story.AsksScreen
	}
	return 0
}

// nameKey is the saved value's key of name question q.
func (e *Engine) nameKey(q int) string {
	if q == askScreen {
		return e.o.Profile.Screen
	}
	return e.o.Profile.Name
}

// knownScreen is the screen name that the reader's names in vars give,
// kept as a typed one is (TrimName): their username, else the first
// word of their display name (story.FirstName). It is "" if they give
// neither.
func (e *Engine) knownScreen(vars story.Vars) string {
	h, _ := vars[story.ReaderHandle].(string)
	// The cut can leave an underscore at the end, which Markdown
	// reads as closing italics: it is dropped too.
	if h := strings.Trim(TrimName(h, e.o.NameLength), "_ "); h != "" {
		return h
	}
	name, _ := vars[story.ReaderName].(string)
	return TrimName(story.FirstName(name), e.o.NameLength)
}

// fill answers the screen name question, if it is among asks from the
// kth on, with what the reader's names in vars give (knownScreen),
// saving it in prefs, and is the first question left to ask from
// there: the name, which is always asked, the screen name if they give
// none, or the icon; 0 if none.
func (e *Engine) fill(asks []int, k int, prefs chatvm.Prefs, vars story.Vars) int {
	for _, q := range asks[k:] {
		if q != askScreen {
			return q
		}
		name := e.knownScreen(vars)
		if name == "" {
			return q
		}
		prefs[e.nameKey(q)] = chatvm.Pref{String: name, IsString: true}
	}
	return 0
}

// TrimName is a typed name as the game's sign-in saves it: as much as
// its field takes, max UTF-16 code units (all of it if max is 0),
// trimmed. It is "" if nothing is left.
func TrimName(text string, max int) string {
	units := 0
	for i, r := range text {
		units += utf16.RuneLen(r)
		if max > 0 && units > max {
			text = text[:i]
			break
		}
	}
	return strings.TrimSpace(text)
}

// wentAway reports whether events hold a line about the player.
func wentAway(events []chatvm.Event) bool {
	for _, ev := range events {
		if ev.Role == chatvm.RolePlayerNote {
			return true
		}
	}
	return false
}

// Run plays once with random choices, through Step.
func (e *Engine) Run(rng *rand.Rand, limit int, kept story.Vars) story.RunResult {
	res := story.RunResult{Kept: story.Vars{}, Counts: map[string]int{}}
	if x, ok := kept[Kept]; ok {
		res.Kept[Kept] = x
	}
	var b []byte
	target, vars := story.EngineStart, keptVars(res.Kept)
	for n := 0; ; n++ {
		if n == limit {
			res.Stuck = true
			return res
		}
		t, site, err := e.step(b, target, vars)
		if err != nil {
			res.Err = err
			return res
		}
		if x, ok := t.Vars[Kept]; ok {
			res.Kept[Kept] = x
		} else {
			delete(res.Kept, Kept)
		}
		if t.Mark != nil {
			res.Counts["chapters"]++
		}
		for _, d := range t.Drafts {
			switch {
			case d.Left:
				res.Counts["drafts left"]++
			case !d.Sent:
				res.Counts["drafts"]++
			}
		}
		switch {
		case t.End && t.Place == story.EngineRanOut:
			res.Err = errors.New("the play ran out")
			return res
		case t.End:
			res.End = t.Place
			return res
		case t.Input != nil:
			res.Counts["inputs"]++
			target = t.Input.Target
		case len(t.Choices) > 0 && t.Pictures != nil:
			res.Counts["icons"]++
			target = t.Choices[rng.IntN(len(t.Choices))].Target
		case len(t.Choices) > 0:
			if site != "" {
				res.Offered = append(res.Offered, site)
			}
			res.Counts["choices"]++
			target = t.Choices[rng.IntN(len(t.Choices))].Target
		default:
			target = story.EngineGo
		}
		b, vars = t.State, story.Answered(t)
	}
}

// checkBudget is the most scheduler steps Check lets a chapter take: a
// hundred times what the longest chapter known takes.
const checkBudget = 100_000

// Check is the story's problems: each chapter that can't be played to
// its end, answering 1, 2, 3 in turn. Counts only.
func (e *Engine) Check(each bool) []string {
	var out []string
	bad := 0
	for p, i := range e.order {
		m := chatvm.New(e.g)
		m.Budget = checkBudget
		n := 0
		err := m.Run(i, p+1, func([3]string) (int, error) {
			n++
			if n > 10_000 {
				return 0, errors.New("too many choices")
			}
			return 1 + (n-1)%3, nil
		})
		if err != nil {
			bad++
			if each {
				out = append(out, fmt.Sprintf("chapter %d can't be played to its end: it stops after %d events and %d choices", p+1, len(m.Events), n))
			}
		}
	}
	if bad > 0 && !each {
		out = append(out, fmt.Sprintf("%d of %d chapters can't be played to their end", bad, len(e.order)))
	}
	return out
}

// turn is the Turn of what machine m recorded after its cut-th choice
// event, in chapter c after the given answers.
func (e *Engine) turn(m *chatvm.Machine, cut, c, answered int) story.Turn {
	b := builder{e: e, tag: fmt.Sprintf("%d.%d", c+1, answered)}
	if m == nil {
		return story.Turn{}
	}
	if key := e.o.Profile.Screen; key != "" && m.Prefs[key].IsString {
		b.prefix = m.Prefs[key].String
	}
	events := m.Events
	for k, n := 0, 0; k < len(events) && n < cut; k++ {
		if events[k].Kind == "choice" {
			n++
			if n == cut {
				b.last, b.cursor = events[k].T, events[k].T
				events = events[k+1:]
				break
			}
		}
	}
	for _, ev := range events {
		b.event(ev)
	}
	return story.Turn{Result: b.r}
}

// builder makes a Turn's Result of a chapter's events.
type builder struct {
	e   *Engine
	r   story.Result
	tag string // names the turn's messages
	n   int    // messages begun
	// prefix is what the player's sent lines are shown by: their screen
	// name, "" if none.
	prefix string
	// last is the time of the last line posted; spans are the
	// partner's pauses from then, as times on the chapter's clock, and
	// cursor where they end.
	last, cursor int64
	spans        []span
}

type span struct {
	from, to int64
	typing   bool
}

func (b *builder) event(ev chatvm.Event) {
	text := ""
	if len(ev.Fields) > 0 {
		text = ev.Fields[0]
	}
	switch {
	case ev.Kind == "waits":
		at := max(ev.T, b.cursor)
		for _, sp := range ev.Spans {
			if sp.Ms <= 0 {
				continue
			}
			b.spans = append(b.spans, span{from: at, to: at + sp.Ms, typing: sp.Kind != 0})
			at += sp.Ms
		}
		b.cursor = at
	case ev.Role == chatvm.RolePlayer:
		b.reply(ev, text)
	case ev.Role == chatvm.RolePartner, ev.Role == chatvm.RoleOther:
		b.line(ev.T, text, false)
	case ev.Role == chatvm.RolePartnerNote:
		b.line(ev.T, about(b.e.g.Partner, text), true)
	case ev.Role == chatvm.RolePlayerNote:
		b.line(ev.T, about(b.prefix, text), true)
	case ev.Kind == "status" && text != "":
		b.line(ev.T, text, true)
	case ev.Kind == "remember" && b.e.o.Remember != "":
		b.line(ev.T, b.e.o.Remember, true)
	case ev.Kind == "end" && len(ev.Fields) > 1 && ev.Fields[1] == "1":
		for _, l := range b.e.o.Overlay {
			b.line(ev.T, l, true)
		}
	}
}

// about is text, a note of the game's on who called name, as the game
// shows it: after the name.
func about(name, text string) string {
	if name == "" || text == "" {
		return text
	}
	return name + " " + text
}

// line posts text at time t on the chapter's clock: the app's own if
// system. It is the line's place in Lines.
func (b *builder) line(t int64, text string, system bool) int {
	i := len(b.r.Lines)
	b.r.Lines = append(b.r.Lines, text)
	b.wait(i, b.waitTo(t))
	if system {
		if b.r.System == nil {
			b.r.System = map[int]bool{}
		}
		b.r.System[i] = true
	}
	return i
}

// waitTo is the wait from the last line to time t, the partner's
// pauses in it as they are, the rest idle; t is then the last line's.
func (b *builder) waitTo(t int64) []story.Span {
	out := []story.Span{}
	at := b.last
	var rest []span
	for _, sp := range b.spans {
		if sp.from >= t {
			rest = append(rest, sp)
			continue
		}
		if sp.to > t {
			rest = append(rest, span{from: t, to: sp.to, typing: sp.typing})
		}
		from, to := max(sp.from, at), min(sp.to, t)
		if from > at {
			out = addSpan(out, from-at, false)
		}
		if to > from {
			out = addSpan(out, to-from, sp.typing)
			at = to
		}
	}
	if t > at {
		out = addSpan(out, t-at, false)
	}
	if len(out) == 0 {
		out = append(out, story.Span{})
	}
	b.spans, b.last = rest, max(t, b.last)
	return out
}

// addSpan adds ms of a span to spans, joined to the last if alike.
func addSpan(spans []story.Span, ms int64, typing bool) []story.Span {
	d := time.Duration(ms) * time.Millisecond
	if n := len(spans); n > 0 && spans[n-1].Typing == typing {
		spans[n-1].D += d
		return spans
	}
	return append(spans, story.Span{D: d, Typing: typing})
}

func (b *builder) wait(i int, spans []story.Span) {
	for len(b.r.Waits) < i {
		b.r.Waits = append(b.r.Waits, nil)
	}
	b.r.Waits = append(b.r.Waits, spans)
}

// reply posts the player's reply ev: each of its states a draft line,
// the first when it comes, each after it once the one before has been
// read, the last the text sent.
func (b *builder) reply(ev chatvm.Event, text string) {
	states := []typedtext.State{{Spans: []typedtext.Span{{Text: text}}}}
	if ev.Typed != nil && len(ev.Typed.States) > 0 {
		states = ev.Typed.States
	}
	handle := b.handle()
	for k, st := range states {
		i := len(b.r.Lines)
		b.r.Lines = append(b.r.Lines, st.Text(nil))
		if k == 0 {
			b.wait(i, b.waitTo(ev.T))
		} else {
			b.wait(i, []story.Span{{D: stateWait, Typing: true}})
		}
		d := story.Draft{Message: handle, Spans: textSpans(st.Spans), Sent: !st.Draft, Left: st.Draft && st.LeftBehind}
		if st.Draft {
			d.Prefix = "Draft"
		} else {
			d.Prefix = b.prefix
		}
		if b.r.Drafts == nil {
			b.r.Drafts = map[int]story.Draft{}
		}
		b.r.Drafts[i] = d
		if d.Left {
			handle = b.handle()
		}
	}
}

// handle names a new message of the turn.
func (b *builder) handle() string {
	b.n++
	return fmt.Sprintf("chat.%s.%d", b.tag, b.n)
}

// textSpans are a state's spans as a draft's, one space between each.
func textSpans(spans []typedtext.Span) []story.TextSpan {
	out := make([]story.TextSpan, 0, len(spans))
	for i, sp := range spans {
		t := sp.Text
		if i > 0 {
			t = " " + t
		}
		k := story.SpanPlain
		switch sp.Kind {
		case typedtext.Struck:
			k = story.SpanStruck
		case typedtext.Inserted:
			k = story.SpanInserted
		}
		out = append(out, story.TextSpan{Kind: k, Text: t})
	}
	return out
}
