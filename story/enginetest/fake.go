package enginetest

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/robdevops/storyengine/story"
)

// Fake is a scripted story.Engine over a small invented graph of nodes,
// for tests of the engine interface and of what plays engine stories.
// Alice texts Bob; each node posts its lines, then offers choices, waits,
// cuts, or ends. Two nodes start a day ("\x01day2", "\x01day3"), one
// line waits ten minutes with a busy line of its own, one choice runs out
// (EngineRanOut), and one is offered only once a play has ended before,
// through the kept global "rounds".
//
// Version is the script's version: version 2 is version 1 edited, a line
// added and two choices reworded, so a state saved on version 1 carries
// to version 2 exactly unless it took a reworded choice. A Fake is safe
// to use from many goroutines; it keeps no state of its own.
type Fake struct {
	Version int
	// Problems is what Check returns: nil for a clean story.
	Problems []string
}

// NewFake is the Fake of script version 1.
func NewFake() *Fake { return &Fake{Version: 1} }

// FakeKept are the Fake's kept globals.
var FakeKept = []string{"rounds"}

// fakeNode is a node of the Fake's graph.
type fakeNode struct {
	lines   []fakeLine
	mark    int           // the day it starts, 0 for none
	choices []fakeChoice  // offered after the lines
	delay   time.Duration // waited after the lines, with a busy line, then to
	cut     bool          // go on to `to` at once, in a turn of its own
	to      string
	end     bool // the story ends here, at this node's ending
	ranOut  bool // the story runs out here
}

type fakeLine struct {
	text    string
	player  bool   // Bob's own
	picture string // a picture shown with it
	audio   string // a clip played with it
	beat    time.Duration
}

type fakeChoice struct {
	text, to string
	again    bool // only once a play has ended before
}

// script is the Fake's graph for its version: by node name, the start
// "start".
func (f *Fake) script() map[string]*fakeNode {
	v2 := f.Version >= 2
	cafe := []fakeLine{{text: "Coffee suits Alice."}, {text: "The kettle wants ten more minutes.", beat: 2 * time.Second}}
	if v2 {
		cafe = append(cafe, fakeLine{text: "Maybe twenty."})
	}
	right, no := "Go right.", "No."
	if v2 {
		right, no = "Turn right.", "Not today."
	}
	return map[string]*fakeNode{
		"start": {
			lines: []fakeLine{{text: "Hi Bob, are you awake?"}, {text: "Barely.", player: true}, {text: "Look at this.", picture: "beach"}},
			choices: []fakeChoice{
				{text: "Coffee?", to: "cafe"},
				{text: "A walk?", to: "park"},
				{text: "Again?", to: "again", again: true},
			},
		},
		"cafe":  {lines: cafe, delay: 10 * time.Minute, to: "cafe2"},
		"cafe2": {mark: 2, lines: []fakeLine{{text: "Back. Has Bob napped?"}}, cut: true, to: "evening"},
		"evening": {
			mark:  3,
			lines: []fakeLine{{text: "Listen.", audio: "hello_1"}, {text: "Nice.", player: true}},
			choices: []fakeChoice{
				{text: "Stay.", to: "stay"},
				{text: "Leave.", to: "leave"},
			},
		},
		"park": {
			lines: []fakeLine{{text: "The park is empty."}, {text: "Left or right?", beat: time.Second}},
			choices: []fakeChoice{
				{text: "Go left.", to: "park2"},
				{text: right, to: "lost"},
			},
		},
		"park2": {
			mark:  2,
			lines: []fakeLine{{text: "Found a bench.", picture: "sunset"}},
			choices: []fakeChoice{
				{text: "Yes.", to: "leave"},
				{text: no, to: "stay"},
			},
		},
		"lost":  {lines: []fakeLine{{text: "Where did you go?"}}, ranOut: true},
		"stay":  {lines: []fakeLine{{text: "Then stay."}}, end: true},
		"leave": {lines: []fakeLine{{text: "Bye, Bob."}}, end: true},
		"again": {lines: []fakeLine{{text: "You again!"}}, end: true},
	}
}

// fakeEndings are the nodes that end the story, in order.
var fakeEndings = []string{"stay", "leave", "again"}

// fakeSites are the nodes that offer choices, in order.
var fakeSites = []string{"start", "evening", "park", "park2"}

// FakeEnding is the ending id of the Fake's node name.
func FakeEnding(name string) string { return "\x01end:" + hash16(name) }

// FakeSite is the site id of the Fake's node name.
func FakeSite(name string) string { return "\x01site:" + hash16(name) }

func hash16(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])[:16]
}

// choiceHash is the one byte a state keeps of a choice's text, by which
// a state carries to another version.
func choiceHash(text string) byte {
	h := sha256.Sum256([]byte(text))
	return h[0]
}

// A state is fakeMagic, the version, the kept rounds at the start, then
// a token for each step past the start: tokenGo, or a choice's visible
// index followed by its choiceHash.
const (
	fakeMagic = 'F'
	tokenGo   = 0xff
)

// ErrRanOut is the Err of a Fake's Run that ran out.
var ErrRanOut = errors.New("the story ran out")

// Endings are the ids of the ending nodes.
func (f *Fake) Endings() []string {
	out := make([]string, len(fakeEndings))
	for i, n := range fakeEndings {
		out[i] = FakeEnding(n)
	}
	return out
}

// Sites are the ids of the nodes that offer choices.
func (f *Fake) Sites() []string {
	out := make([]string, len(fakeSites))
	for i, n := range fakeSites {
		out[i] = FakeSite(n)
	}
	return out
}

// Assets are the pictures and clips the script shows and plays, as a scan
// finds them: in the script's order, a picture twice.
func (f *Fake) Assets() (pictures, sounds []string) {
	return []string{"sunset", "beach", "sunset"}, []string{"hello_1"}
}

// Check is Problems.
func (f *Fake) Check(each bool) []string { return slices.Clone(f.Problems) }

// Has reports whether id is a token, an ending's id, or EngineRanOut.
func (f *Fake) Has(id string) bool {
	return story.EngineToken(id) || id == story.EngineRanOut || slices.Contains(f.Endings(), id)
}

// replayed is a state played onto the script: the node its last turn
// rendered, the state written for this version, the marks it passed, and
// whether every choice fitted; at a choice that doesn't, it stops there.
type replayed struct {
	node   string
	rounds int
	state  []byte
	marks  []story.Mark // each with its State and Vars
	exact  bool
}

// replay plays state onto the script. A state from another version is
// matched by its choices' hashes; an error is a state that is no Fake's.
func (f *Fake) replay(state []byte) (replayed, error) {
	if len(state) < 3 || state[0] != fakeMagic {
		return replayed{}, story.ErrChanged
	}
	g := f.script()
	r := replayed{node: "start", rounds: int(state[2]), state: []byte{fakeMagic, byte(f.Version), state[2]}, exact: true}
	same := int(state[1]) == f.Version
	for i := 3; i < len(state); i++ {
		n := g[r.node]
		var next string
		var tok []byte
		switch {
		case state[i] == tokenGo:
			if n.delay == 0 && !n.cut {
				if same {
					return replayed{}, story.ErrChanged
				}
				r.exact = false
				return r, nil
			}
			next, tok = n.to, []byte{tokenGo}
		default:
			if i+1 >= len(state) {
				return replayed{}, story.ErrChanged
			}
			idx, h := int(state[i]), state[i+1]
			i++
			vis := r.visible(n)
			at := -1
			if idx < len(vis) && choiceHash(vis[idx].text) == h {
				at = idx
			} else if !same {
				at = slices.IndexFunc(vis, func(c fakeChoice) bool { return choiceHash(c.text) == h })
			}
			if at < 0 {
				if same {
					return replayed{}, story.ErrChanged
				}
				r.exact = false
				return r, nil
			}
			next, tok = vis[at].to, []byte{byte(at), choiceHash(vis[at].text)}
		}
		r.node = next
		r.state = append(r.state, tok...)
		if m := g[next].mark; m > 0 {
			r.marks = append(r.marks, story.Mark{ID: story.EngineDay(m), Label: "Day " + strconv.Itoa(m), State: slices.Clone(r.state), Vars: story.Vars{"rounds": r.rounds}})
		}
	}
	return r, nil
}

// visible are n's choices offered with r's rounds.
func (r replayed) visible(n *fakeNode) []fakeChoice {
	var out []fakeChoice
	for _, c := range n.choices {
		if !c.again || r.rounds > 0 {
			out = append(out, c)
		}
	}
	return out
}

// Carry is state on this version.
func (f *Fake) Carry(state []byte) ([]byte, bool, *story.Mark, error) {
	r, err := f.replay(state)
	if err != nil {
		return nil, false, nil, err
	}
	if r.exact {
		return r.state, true, nil, nil
	}
	if len(r.marks) == 0 {
		return nil, false, nil, nil
	}
	m := r.marks[len(r.marks)-1]
	return m.State, false, &m, nil
}

// Step plays on from state along target.
func (f *Fake) Step(state []byte, target string, vars story.Vars) (story.Turn, error) {
	if target == story.EngineStart {
		if state != nil {
			return story.Turn{}, fmt.Errorf("a start from a state")
		}
		rounds := min(max(number(vars["rounds"]), 0), 200)
		return f.render(replayed{node: "start", rounds: rounds, state: []byte{fakeMagic, byte(f.Version), byte(rounds)}}), nil
	}
	r, err := f.replay(state)
	if err != nil {
		return story.Turn{}, err
	}
	if !r.exact {
		return story.Turn{}, story.ErrChanged
	}
	n := f.script()[r.node]
	switch {
	case target == story.EngineGo:
		if n.delay == 0 && !n.cut {
			return story.Turn{}, fmt.Errorf("go where the story doesn't wait")
		}
		r.node = n.to
		r.state = append(r.state, tokenGo)
	case strings.HasPrefix(target, "\x01c") && story.EngineToken(target):
		i, _ := strconv.Atoi(target[2:])
		vis := r.visible(n)
		if i >= len(vis) {
			return story.Turn{}, fmt.Errorf("no choice %d", i)
		}
		r.node = vis[i].to
		r.state = append(r.state, byte(i), choiceHash(vis[i].text))
	case n.mark > 0 && target == story.EngineDay(n.mark):
		// enter the mark again: the same turn
	default:
		return story.Turn{}, fmt.Errorf("a target the story isn't at")
	}
	return f.render(r), nil
}

// number is x as a whole number, as a play's variables hold one, perhaps
// after JSON; 0 if it is none.
func number(x any) int {
	switch v := x.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	}
	return 0
}

// render is the turn of r's node.
func (f *Fake) render(r replayed) story.Turn {
	n := f.script()[r.node]
	t := story.Turn{State: r.state, Vars: story.Vars{"rounds": r.rounds}, Place: story.EngineGo}
	for i, l := range n.lines {
		t.Lines = append(t.Lines, l.text)
		if l.player {
			if t.Player == nil {
				t.Player = map[int]bool{}
			}
			t.Player[i] = true
		}
		if l.picture != "" {
			if t.Pictures == nil {
				t.Pictures = map[int]string{}
			}
			t.Pictures[i] = l.picture
		}
		if l.audio != "" {
			if t.Audio == nil {
				t.Audio = map[int]string{}
			}
			t.Audio[i] = l.audio
		}
		if l.beat > 0 && t.Beats == nil {
			t.Beats = make([]time.Duration, len(n.lines))
		}
		if l.beat > 0 {
			t.Beats[i] = l.beat
		}
	}
	if n.mark > 0 {
		t.Mark = &story.Mark{ID: story.EngineDay(n.mark), Label: "Day " + strconv.Itoa(n.mark), State: slices.Clone(r.state), Vars: story.Vars{"rounds": r.rounds}}
	}
	switch {
	case len(n.choices) > 0:
		for i, c := range r.visible(n) {
			t.Choices = append(t.Choices, story.Link{Text: c.text, Target: story.EngineChoice(i)})
		}
	case n.delay > 0:
		t.Lines = append(t.Lines, "[Alice is DOZING]")
		if t.Beats != nil {
			t.Beats = append(t.Beats, 0)
		}
		t.Delay, t.Next, t.OwnBusy = n.delay, story.EngineGo, true
	case n.cut:
		t.Next = story.EngineGo
	case n.ranOut:
		t.End, t.Place = true, story.EngineRanOut
		t.Vars["\x01ended"] = true
	case n.end:
		t.End, t.Place = true, FakeEnding(r.node)
		t.Vars["rounds"] = min(r.rounds+1, 200)
		t.Vars["\x01ended"] = true
	}
	t.Speaker = "alice"
	return t
}

// Run plays once with random choices through Step: a choice is
// Choices[rng.IntN(len(Choices))], and a delay or cut goes on at once.
// Its Counts are "marks", the marks passed, and "choices", the choices
// made.
func (f *Fake) Run(rng *rand.Rand, limit int, kept story.Vars) story.RunResult {
	res := story.RunResult{Kept: story.Vars{}, Counts: map[string]int{"marks": 0, "choices": 0}}
	for _, k := range FakeKept {
		if x, ok := kept[k]; ok {
			res.Kept[k] = x
		}
	}
	var state []byte
	target, vars := story.EngineStart, res.Kept
	for steps := 0; ; steps++ {
		if steps == limit {
			res.Stuck = true
			return res
		}
		t, err := f.Step(state, target, vars)
		if err != nil {
			res.Err = err
			return res
		}
		for _, k := range FakeKept {
			if x, ok := t.Vars[k]; ok {
				res.Kept[k] = x
			} else {
				delete(res.Kept, k)
			}
		}
		if t.Mark != nil {
			res.Counts["marks"]++
		}
		switch {
		case t.End && t.Place == story.EngineRanOut:
			res.Err = ErrRanOut
			return res
		case t.End:
			res.End = t.Place
			return res
		case len(t.Choices) > 0:
			if site := FakeSite(f.nodeOf(t.State)); !slices.Contains(res.Offered, site) {
				res.Offered = append(res.Offered, site)
			}
			target = t.Choices[rng.IntN(len(t.Choices))].Target
			res.Counts["choices"]++
		default:
			target = story.EngineGo
		}
		state, vars = t.State, t.Vars
	}
}

// nodeOf is the node state's last turn rendered.
func (f *Fake) nodeOf(state []byte) string {
	r, _ := f.replay(state)
	return r.node
}
