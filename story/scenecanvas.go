package story

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/robdevops/storyengine/internal/scenecanvas"
)

// This file turns a Unity game's SceneCanvas node graphs, one for each
// day, into a story, as Twee read by Parse: each node that shows a line
// a passage, each choice a link, the game's flags story variables, and
// each line timed as the game times it, its wait and typing given by a
// <<typing>>. See docs/bots/formats/unity-scenecanvas.md.

// SceneCanvasOptions is what else a SceneCanvas story needs: its lines'
// translator into the story's language, its title, and the game's own
// words for storyengine's small texts.
type SceneCanvasOptions struct {
	// Translate is a term's text in the story's language, and whether it
	// has one; nil takes each term as its own text.
	Translate func(term string) (string, bool)
	Title     string
	Words     SceneCanvasWords
}

// SceneCanvasWords are a SceneCanvas story's own words for storyengine's
// small texts: Busy, the busy line at a delay, Waiting, the reminder of
// a question unanswered, and Day, the word before a day's number in its
// checkpoint's label. "" keeps storyengine's English for that text.
type SceneCanvasWords struct{ Busy, Waiting, Day string }

// The game's timing of a line, as its MainNode.GetTypingTime and its
// player's SetNextDate and HeIsTyping work it out: the typing time is
// typingBase and typingPerChar a UTF-16 unit of the line, plus the
// node's own extra, at least typingLeast and at most typingMost more
// than the extra; "typing…" shows from typingShown into it; and a wait
// of busyFrom seconds or more, or of any minutes or hours, shows the
// contact busy.
const (
	typingPerChar float32 = 0.065
	typingBase    float32 = 0.45
	typingMost    float32 = 4
	typingLeast   float32 = 0.25
	typingShown           = 0.2
	busyFrom              = 10.0
)

// maxCanvasWait is the longest wait a node is given, in seconds, as a
// delay can be.
const maxCanvasWait = 30 * 24 * 3600

// typingTime is a line's typing time in seconds, as the game's
// MainNode.GetTypingTime works it out in float32 from the length of the
// translated line in UTF-16 code units and the node's addiTypingTime.
func typingTime(text string, addi float32) float32 {
	if addi != addi || math.IsInf(float64(addi), 0) {
		addi = 0
	}
	l := float32(len(utf16.Encode([]rune(text))))
	// The float32 conversion rounds the product on its own, as the game
	// does, so it is never fused with the sum into one rounding.
	t := addi + (float32(l*typingPerChar) + typingBase)
	if !(t >= typingLeast) {
		return typingLeast
	}
	return min(t, addi+typingMost)
}

// waitOf is node n's wait before it plays, in seconds, its parts that
// aren't finite and positive taken as 0, and whether the game shows its
// contact busy during it, so it is a delay of its own.
func waitOf(n *scenecanvas.Node) (secs float64, long bool) {
	part := func(v float64) float64 {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
			return 0
		}
		return v
	}
	h, m, s := part(n.Hours), part(n.Minutes), part(n.Seconds)
	secs = min(h*3600+m*60+s, maxCanvasWait)
	return secs, (h != 0 || m != 0 || s >= busyFrom) && secs >= 1
}

// scMode is how a node's passage is reached: in the story's course, as
// a day's first line, or again after a death.
type scMode uint8

const (
	scNormal scMode = iota
	scStart
	scRetry
)

// scKey is a passage the converter writes: node r's, its retry after a
// death ('r'), the wait before it as a choice's target ('w'), or the day
// whose start node it is ('s'); 'n' is the node's own.
type scKey struct {
	r    scenecanvas.Ref
	kind byte
}

// scConv turns a game's graphs into Twee.
type scConv struct {
	g       *scenecanvas.Game
	o       SceneCanvasOptions
	nodes   [][]scenecanvas.Node // the canvases' nodes, their bad links made null
	starts  []int                // each canvas's start node, -1 for none
	need    map[scKey]bool
	queue   []scKey
	budget  int  // how many more logic nodes the passage being written can still play in place
	tagged  bool // whether lines are in their speakers' tags, there being more than one
	speaks  map[int]bool
	skipped map[string]int
	notes   map[string]int
}

// ParseSceneCanvas reads a game of SceneCanvas graphs as a story. It
// fails only if the game has no canvases or its first has no start
// node.
func ParseSceneCanvas(g *scenecanvas.Game, o SceneCanvasOptions) (*Story, error) {
	if g == nil || len(g.Canvases) == 0 {
		return nil, errors.New("no canvases")
	}
	if o.Translate == nil {
		o.Translate = func(term string) (string, bool) { return term, true }
	}
	c := &scConv{g: g, o: o, need: map[scKey]bool{}, speaks: map[int]bool{},
		skipped: map[string]int{}, notes: map[string]int{}}
	src, err := c.twee()
	if err != nil {
		return nil, err
	}
	s, err := Parse(strings.NewReader(src), o.Title)
	if err != nil {
		return nil, err
	}
	for k, n := range g.Notes {
		c.notes[k] += n
	}
	s.Skipped = counts("skipped", c.skipped)
	s.Notes = counts("left out", c.notes)
	return s, nil
}

// twee is the game as Twee.
func (c *scConv) twee() (string, error) {
	c.clean()
	if c.starts[0] < 0 {
		return "", errors.New("no start node in the first canvas")
	}
	var body strings.Builder
	c.passage(scKey{scenecanvas.Ref{Canvas: 0, Node: c.starts[0]}, 's'})
	for len(c.queue) > 0 {
		k := c.queue[0]
		c.queue = c.queue[1:]
		fmt.Fprintf(&body, ":: %s\n", c.name(k))
		c.budget = maxInlineNodes
		c.write(&body, k)
		body.WriteString("\n\n")
	}
	var src strings.Builder
	c.writeSpecial(&src)
	src.WriteString(body.String())
	return src.String(), nil
}

// scMain reports whether a node of kind k shows a line and is a passage of
// its own; the others are logic, played in the passage leading to them.
func scMain(k scenecanvas.Kind) bool {
	switch k {
	case scenecanvas.Text, scenecanvas.Decision, scenecanvas.Death, scenecanvas.NextChapter, scenecanvas.End:
		return true
	}
	return false
}

// clean copies the game's nodes, making null each link to no node or to
// a content node, and each item and contact out of range, and counts
// them and the nodes passed through; it finds each canvas's start and
// who speaks.
func (c *scConv) clean() {
	c.nodes = make([][]scenecanvas.Node, len(c.g.Canvases))
	c.starts = make([]int, len(c.g.Canvases))
	for ci, cv := range c.g.Canvases {
		c.nodes[ci] = slices.Clone(cv.Nodes)
		c.starts[ci] = -1
	}
	fix := func(r *scenecanvas.Ref) {
		if r.IsNull() {
			*r = scenecanvas.Null
			return
		}
		if r.Canvas < 0 || r.Canvas >= len(c.nodes) || r.Node >= len(c.nodes[r.Canvas]) {
			c.skipped["links to no node"]++
			*r = scenecanvas.Null
			return
		}
		switch n := &c.nodes[r.Canvas][r.Node]; {
		case n.Kind == scenecanvas.Content:
			c.skipped["links to a content node"]++
			*r = scenecanvas.Null
		case leftOut(n):
			c.skipped["links to a node the reader left out"]++
			*r = scenecanvas.Null
		}
	}
	speakers := map[int]bool{}
	for ci := range c.nodes {
		for i := range c.nodes[ci] {
			n := &c.nodes[ci][i]
			for _, r := range []*scenecanvas.Ref{&n.Next, &n.One, &n.Two, &n.Opti} {
				fix(r)
			}
			if n.Item >= c.g.Items || n.Item < -1 {
				c.skipped["items not in the list"]++
				n.Item = -1
			}
			if n.From >= len(c.g.Contacts) || n.From < -1 {
				c.skipped["speakers not among the contacts"]++
				n.From = -1
			}
		}
	}
	for ci := range c.nodes {
		for i := range c.nodes[ci] {
			n := &c.nodes[ci][i]
			if leftOut(n) {
				continue // counted by the reader
			}
			switch n.Kind {
			case scenecanvas.Start:
				if c.starts[ci] < 0 {
					c.starts[ci] = i
				}
			case scenecanvas.StatAdd, scenecanvas.StatCalc:
				c.notes["statistics nodes, passed through"]++
			case scenecanvas.AddContact, scenecanvas.SwitchContact:
				c.notes["contact panels, passed through"]++
			case scenecanvas.Other:
				c.notes["nodes of a class not known, passed through"]++
			}
			switch n.Kind {
			case scenecanvas.Content, scenecanvas.End, scenecanvas.NextChapter:
			case scenecanvas.Decision:
				if n.One.IsNull() {
					c.skipped["choices that lead nowhere"]++
				}
				if n.Two.IsNull() {
					c.skipped["choices that lead nowhere"]++
				}
			case scenecanvas.Optional:
				if n.Next.IsNull() || n.Item >= 0 && n.Opti.IsNull() {
					c.skipped["nodes that lead nowhere"]++
				}
			default:
				if n.Next.IsNull() {
					c.skipped["nodes that lead nowhere"]++
				}
			}
			if scMain(n.Kind) && n.Kind != scenecanvas.End && n.From >= 0 {
				speakers[n.From] = true
			}
		}
	}
	c.speaks = speakers
	c.tagged = len(speakers) > 1
}

// leftOut reports whether n is a window the reader left out: one that
// plays as no node, which the reader has counted.
func leftOut(n *scenecanvas.Node) bool { return n.Kind == scenecanvas.Other && n.Class == "" }

// node is the node r names; r is never null.
func (c *scConv) node(r scenecanvas.Ref) *scenecanvas.Node { return &c.nodes[r.Canvas][r.Node] }

// name is passage k's name.
func (c *scConv) name(k scKey) string {
	switch k.kind {
	case 's':
		if k.r.Canvas == 0 {
			return "Start"
		}
		return "d" + strconv.Itoa(k.r.Canvas+1)
	case 'n':
		return fmt.Sprintf("d%dn%d", k.r.Canvas+1, k.r.Node)
	}
	return fmt.Sprintf("d%dn%d%c", k.r.Canvas+1, k.r.Node, k.kind)
}

// passage is a link's target, passage k, written in its turn.
func (c *scConv) passage(k scKey) string {
	if !c.need[k] {
		c.need[k] = true
		c.queue = append(c.queue, k)
	}
	return c.name(k)
}

// write writes passage k's body.
func (c *scConv) write(b *strings.Builder, k scKey) {
	switch k.kind {
	case 's': // a day's start: its first node at once
		to := c.node(k.r).Next
		switch {
		case to.IsNull():
		case scMain(c.node(to).Kind):
			c.body(b, to, scStart)
		default:
			c.goTo(b, to, map[scenecanvas.Ref]bool{})
		}
	case 'w':
		secs, _ := waitOf(c.node(k.r))
		fmt.Fprintf(b, "[[delay %s|%s]]", seconds(secs), c.passage(scKey{k.r, 'n'}))
	case 'r':
		c.body(b, k.r, scRetry)
	default:
		if scMain(c.node(k.r).Kind) {
			c.body(b, k.r, scNormal)
			return
		}
		c.budget--
		c.logic(b, k.r, map[scenecanvas.Ref]bool{k.r: true})
	}
}

// seconds is secs written as a delay's length, to the millisecond.
func seconds(secs float64) string {
	return strconv.FormatFloat(math.Round(secs*1000)/1000, 'f', -1, 64) + "s"
}

// body writes a line node's passage, reached as mode says: its line,
// then the way on.
func (c *scConv) body(b *strings.Builder, r scenecanvas.Ref, mode scMode) {
	n := c.node(r)
	c.line(b, n, mode)
	switch n.Kind {
	case scenecanvas.Text:
		c.goTo(b, n.Next, map[scenecanvas.Ref]bool{})
	case scenecanvas.Decision:
		var choices []string
		for _, o := range []struct {
			term string
			to   scenecanvas.Ref
		}{{n.OptOne, n.One}, {n.OptTwo, n.Two}} {
			if o.to.IsNull() {
				continue
			}
			text, ok := c.o.Translate(o.term)
			if !ok && o.term != "" {
				c.skipped["choices whose term isn't in the language"]++
			}
			t := linkText(text)
			if t == "" {
				t = "…"
			}
			choices = append(choices, fmt.Sprintf("<<choice [[%s|%s]]>>", t, c.choiceTarget(o.to)))
		}
		b.WriteString(strings.Join(choices, " | "))
	case scenecanvas.Death: // the game's retry: its leadTo again, the flags kept
		switch to := n.Next; {
		case to.IsNull():
		case scMain(c.node(to).Kind):
			fmt.Fprintf(b, "[[%s]]", c.passage(scKey{to, 'r'}))
		default:
			fmt.Fprintf(b, "[[%s]]", c.passage(scKey{to, 'n'}))
		}
	case scenecanvas.NextChapter:
		next := c.g.Canvases[r.Canvas].Next
		if next < 0 || next >= len(c.nodes) || c.starts[next] < 0 {
			c.skipped["chapters that lead to no day's start"]++
			return
		}
		fmt.Fprintf(b, "[[%s]]", c.passage(scKey{scenecanvas.Ref{Canvas: next, Node: c.starts[next]}, 's'}))
	}
}

// line writes node n's line, reached as mode says, after a <<typing>>
// of the game's timing; a line whose term has no text in the story's
// language is left out, with its wait.
func (c *scConv) line(b *strings.Builder, n *scenecanvas.Node, mode scMode) {
	if n.Term == "" {
		c.skipped["line nodes with no line"]++
		return
	}
	text, ok := c.o.Translate(n.Term)
	if !ok {
		c.skipped["lines whose term isn't in the language"]++
		return
	}
	flat := strings.TrimSpace(strings.Join(strings.FieldsFunc(text, func(r rune) bool { return r == '\n' || r == '\r' }), " "))
	if strings.TrimSpace(noTags(noControls(flat), false)) == "" {
		c.skipped["lines with no words"]++
		return
	}
	end := n.Kind == scenecanvas.End
	if end && !Bracketed(flat) {
		flat = "[" + flat + "]" // no one's: a line of the story's own
	}
	e := encode([]seg{{text: flat}}, "")
	if c.tagged && !end && n.From >= 0 {
		tag := "c" + strconv.Itoa(n.From+1)
		e = "<" + tag + ">" + e + "</" + tag + ">"
	}
	t := float64(typingTime(text, n.AddTyping))
	wait, long := waitOf(n)
	if mode != scNormal || long {
		wait = 0 // at once, after a delay of its own, or after a death
	}
	var idle, typed float64
	switch {
	case mode == scStart: // a day's first line comes at once
	case n.Kind == scenecanvas.Text || n.Kind == scenecanvas.Decision:
		idle, typed = wait+typingShown, max(t-typingShown, 0)
	default: // the game shows no "typing…" for these
		idle = wait + t
	}
	idle, typed = min(idle, 3600), min(typed, 3600)
	if idle > 0 {
		fmt.Fprintf(b, "<<typing %s after %s>>%s\n", seconds(typed), seconds(idle), e)
	} else {
		fmt.Fprintf(b, "<<typing %s>>%s\n", seconds(typed), e)
	}
}

// choiceTarget is the passage a choice of node r leads to: r's own, or
// for a node with a delay of its own one that waits it first.
func (c *scConv) choiceTarget(r scenecanvas.Ref) string {
	if n := c.node(r); scMain(n.Kind) {
		if _, long := waitOf(n); long {
			return c.passage(scKey{r, 'w'})
		}
	}
	return c.passage(scKey{r, 'n'})
}

// goTo writes going on to node r: a link to a line node's passage, after
// a delay of its wait if it has one of its own, or a logic node played
// in place, seen being the logic nodes played on the way to it.
func (c *scConv) goTo(b *strings.Builder, r scenecanvas.Ref, seen map[scenecanvas.Ref]bool) {
	if r.IsNull() {
		return
	}
	n := c.node(r)
	if scMain(n.Kind) {
		if secs, long := waitOf(n); long {
			fmt.Fprintf(b, "[[delay %s|%s]]", seconds(secs), c.passage(scKey{r, 'n'}))
			return
		}
		fmt.Fprintf(b, "[[%s]]", c.passage(scKey{r, 'n'}))
		return
	}
	if seen[r] {
		c.skipped["logic nodes that lead round to themselves"]++
		return
	}
	if len(seen) > maxInline || c.budget <= 0 {
		fmt.Fprintf(b, "[[%s]]", c.passage(scKey{r, 'n'}))
		return
	}
	c.budget--
	seen = maps.Clone(seen)
	seen[r] = true
	c.logic(b, r, seen)
}

// logic writes logic node r's work and the way on from it.
func (c *scConv) logic(b *strings.Builder, r scenecanvas.Ref, seen map[scenecanvas.Ref]bool) {
	n := c.node(r)
	switch n.Kind {
	case scenecanvas.Obtain:
		if n.Item >= 0 {
			fmt.Fprintf(b, "<<set $o%d to true>>", n.Item+1)
		}
		c.goTo(b, n.Next, seen)
	case scenecanvas.Optional:
		if n.Item < 0 { // an item not set: never held
			c.goTo(b, n.Next, seen)
			return
		}
		fmt.Fprintf(b, "<<if $o%d>>", n.Item+1)
		c.goTo(b, n.Opti, seen)
		b.WriteString("<<else>>")
		c.goTo(b, n.Next, seen)
		b.WriteString("<<endif>>")
	default: // statistics, contact panels, a start and nodes not known go on
		c.goTo(b, n.Next, seen)
	}
}

// writeSpecial writes the story's settings, speakers, busy line,
// reminder and checkpoints, the days' starts, once the passages are
// written.
func (c *scConv) writeSpecial(b *strings.Builder) {
	b.WriteString(":: StorySettings\npace: 0s + 0s a character, first 0s\n")
	who := slices.Sorted(maps.Keys(c.speaks))
	if len(who) == 1 {
		fmt.Fprintf(b, "default speaker: c%d\n", who[0]+1)
	}
	b.WriteString("\n")
	var names strings.Builder
	for _, k := range who {
		if name := oneLine(c.g.Contacts[k].Name); name != "" {
			fmt.Fprintf(&names, "c%d: %s\n", k+1, name)
		}
	}
	if names.Len() > 0 {
		fmt.Fprintf(b, ":: StorySpeakers\n%s\n", names.String())
	}
	for _, w := range []struct{ name, text string }{{"StoryBusy", c.o.Words.Busy}, {"StoryWaiting", c.o.Words.Waiting}} {
		t := oneLine(noTags(w.text, false))
		if t == "" {
			continue
		}
		if !Bracketed(t) {
			t = "[" + t + "]"
		}
		fmt.Fprintf(b, ":: %s\n%s\n\n", w.name, encode([]seg{{text: t}}, ""))
	}
	day := oneLine(c.o.Words.Day)
	if day == "" {
		day = "Day"
	}
	b.WriteString(":: StoryCheckpoints\n")
	for ci, at := range c.starts {
		k := scKey{scenecanvas.Ref{Canvas: ci, Node: at}, 's'}
		if at >= 0 && c.need[k] {
			fmt.Fprintf(b, "[[%s|%s]]\n", linkText(day+" "+strconv.Itoa(ci+1)), c.name(k))
		}
	}
	b.WriteString("\n")
}

// oneLine is t on one line, its runs of spaces and control characters
// one space, trimmed.
func oneLine(t string) string {
	return strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if r < ' ' || r == 0x7f {
			return ' '
		}
		return r
	}, t)), " ")
}
