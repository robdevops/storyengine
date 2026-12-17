package story

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// This file reads stories in the .nge node-graph XML format some apps ship: a
// <narrative> of <settings>, <nodes> and <connections>, each node of a
// kind its element names, joined by numbered output sockets. Like a
// waypoints story, the graph is turned into Twee and read by Parse. See
// docs/FORMAT.md.

// The node kinds, by element name without its "Node" ending, in lower
// case. The format spells the narrative kind with one r; both spellings
// are read.
const (
	ngeStart        = "start"
	ngeEnd          = "end"
	ngeNarrative    = "narrative"
	ngeCheckpoint   = "checkpoint"
	ngeQuestion     = "question"
	ngeWait         = "wait"
	ngeVariable     = "variable"
	ngeCondition    = "condition"
	ngePortal       = "portal"
	ngeChapter      = "chapter"
	ngeDefaultText  = "defaulttext"
	ngeDefaultAlert = "defaultnotification"
)

// ngeKindOrder is the kinds a default node's sockets stand for: socket s
// is the kind numbered s+1 by the app's engine, start being 1.
var ngeKindOrder = []string{ngeStart, ngeEnd, ngeNarrative, ngeCheckpoint, ngeQuestion, ngeWait, ngeVariable, ngeCondition, ngePortal}

// ngeText is a line of a node: its text, its colour, an index into the
// story's colours, -1 for its kind's own, and its delay, in seconds.
type ngeText struct {
	value string
	color int
	delay float64
}

// minBeat is the shortest text delay played as a <<beat>>: a shorter one
// is about as long as the engine's own pause to read a line.
const minBeat = 5.0

// textDelay is a text's delay attribute in seconds: the format counts
// half-seconds, as the apps' engine reads it, 1 s if it has none.
func textDelay(v string, has bool) float64 {
	if !has {
		return 1
	}
	return float64(leadingInt(v)) / 2
}

// ngeNode is a node of the graph.
type ngeNode struct {
	kind      string
	id        int
	texts     []ngeText
	answers   []string // a question's, in order
	varName   string
	varValue  string
	op        string
	wait      float64     // a wait's length, in seconds
	outs      map[int]int // the node each output socket leads to
	ownOrder  int         // its place in the file
	kindColor int         // its kind's colour index, -1 for none
}

// out is the nodes n's sockets lead to, in socket order.
func (n *ngeNode) out() []int {
	var out []int
	for _, s := range slices.Sorted(maps.Keys(n.outs)) {
		out = append(out, n.outs[s])
	}
	return out
}

// NGEOptions is what else a node-graph story's app has: its interface
// strings, Strings in the story's language and Fallback in its default
// one, each a spreadsheet XML table (ReadSheet), or nil for none. Their
// keys of a node's id label the story's checkpoints.
type NGEOptions struct {
	Strings, Fallback io.Reader
}

// ngeConv turns a graph into Twee.
type ngeConv struct {
	nodes    map[int]*ngeNode
	order    []int // the node ids in the file's order
	start    *ngeNode
	defaults map[string]map[int]int // the default nodes' targets, by default kind, by the node kind they stand for
	chain    map[int]bool           // the nodes only default nodes lead to
	need     map[int]bool           // the nodes written as passages
	queue    []int
	colors   int // how many colours the story has
	budget   int // how many more nodes the passage being written may play in place
	vars     map[string]string
	skipped  map[string]int
	notes    map[string]int
}

// ParseNGE reads a story in the node-graph XML format. name is its title
// unless an add-on has a StoryTitle passage; adds are add-on files, as
// Parse takes.
func ParseNGE(r io.Reader, opt NGEOptions, name string, adds ...io.Reader) (*Story, error) {
	var addBytes [][]byte
	for _, a := range adds {
		b, err := io.ReadAll(io.LimitReader(a, maxJSON))
		if err != nil {
			return nil, fmt.Errorf("add-on: %v", err)
		}
		addBytes = append(addBytes, b)
	}
	c := &ngeConv{nodes: map[int]*ngeNode{}, defaults: map[string]map[int]int{}, need: map[int]bool{},
		vars: map[string]string{}, skipped: map[string]int{}, notes: map[string]int{}}
	if err := c.read(r); err != nil {
		return nil, err
	}
	if c.start == nil {
		return nil, errors.New("no start node")
	}
	c.findChains()
	var src strings.Builder
	c.write(&src)
	var sheetNotes []string
	sheets := make([]map[string]string, 2)
	for i, sr := range []io.Reader{opt.Strings, opt.Fallback} {
		if sr == nil {
			continue
		}
		m, err := ReadSheet(sr)
		if err != nil {
			sheetNotes = append(sheetNotes, fmt.Sprintf("skipped: a strings table, as %v", err))
			continue
		}
		sheets[i] = m
	}
	strNotes := c.writeSpecial(&src, sheets, addBytes)
	readers := make([]io.Reader, len(addBytes))
	for i, b := range addBytes {
		readers[i] = bytes.NewReader(b)
	}
	s, err := Parse(strings.NewReader(src.String()), name, readers...)
	if err != nil {
		return nil, err
	}
	s.Skipped = append(counts("skipped", c.skipped), sheetNotes...)
	s.Notes = append(counts("left out", c.notes), strNotes...)
	if _, ok := c.defaults[ngeDefaultText][slices.Index(ngeKindOrder, ngeWait)]; ok {
		s.BusyAlways = true // its wait kind's line is shown at every wait
	}
	return s, nil
}

// kindOf is the kind of a node's element name, "" if it isn't a node's.
func kindOf(el string) string {
	k, ok := strings.CutSuffix(strings.ToLower(el), "node")
	if !ok || k == "" {
		return ""
	}
	if k == "narative" {
		return ngeNarrative
	}
	return k
}

// attr is the value of a's attribute name, "" if it has none.
func attr(a []xml.Attr, name string) string {
	v, _ := attrOK(a, name)
	return v
}

// attrOK is the value of a's attribute name, and whether it has one.
func attrOK(a []xml.Attr, name string) (string, bool) {
	for _, x := range a {
		if x.Name.Local == name {
			return x.Value, true
		}
	}
	return "", false
}

// digits are the decimal digits.
const digits = "0123456789"

// nameChars are the characters a variable's name keeps.
const nameChars = "_abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ" + digits

// leadingInt is the whole number s starts with, as C's atoi reads it: 0
// for none.
func leadingInt(s string) int {
	s = strings.TrimSpace(s)
	end := 0
	if strings.HasPrefix(s, "-") || strings.HasPrefix(s, "+") {
		end = 1
	}
	for end < len(s) && strings.IndexByte(digits, s[end]) >= 0 {
		end++
	}
	n, _ := strconv.Atoi(s[:end])
	return n
}

// read decodes the graph, leniently: a bare "&" is text, as the apps'
// own XML reader takes it.
func (c *ngeConv) read(r io.Reader) error {
	d := xml.NewDecoder(noBOM(io.LimitReader(r, maxJSON)))
	d.Strict, d.AutoClose, d.Entity = false, xml.HTMLAutoClose, xml.HTMLEntity
	var stack []string
	var cur *ngeNode
	kindColors := map[string]int{}
	type conn struct{ from, socket, to int }
	var conns []conn
	root := false
	for {
		t, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("it isn't .nge node-graph XML: %v", err)
		}
		switch t := t.(type) {
		case xml.StartElement:
			el := t.Name.Local
			parent := ""
			if len(stack) > 0 {
				parent = stack[len(stack)-1]
			}
			stack = append(stack, el)
			switch {
			case len(stack) == 1:
				root = el == "narrative"
			case parent == "nodeTextColors" && el == "color":
				if k := kindOf(attr(t.Attr, "Name") + "Node"); k != "" {
					kindColors[k] = leadingInt(attr(t.Attr, "index"))
				}
			case parent == "mapColors" && el == "color":
				c.colors++
			case parent == "nodes":
				k := kindOf(el)
				if k == "" {
					c.skipped["elements in the nodes that aren't nodes"]++
					cur = nil
					break
				}
				id, err := strconv.Atoi(strings.TrimSpace(attr(t.Attr, "id")))
				if err != nil {
					return fmt.Errorf("a %s node with no id", k)
				}
				if c.nodes[id] != nil {
					return fmt.Errorf("two nodes with id %d", id)
				}
				if len(c.nodes) >= maxPassages {
					return fmt.Errorf("more than %d nodes", maxPassages)
				}
				cur = &ngeNode{kind: k, id: id, outs: map[int]int{}, ownOrder: len(c.order)}
				cur.wait, _ = strconv.ParseFloat(strings.TrimSpace(attr(t.Attr, "delay")), 64)
				c.nodes[id] = cur
				c.order = append(c.order, id)
				if k == ngeStart && c.start == nil {
					c.start = cur
				}
			case cur != nil && len(stack) == 4: // a node's own child
				switch el {
				case "text":
					col := -1
					if v := strings.TrimSpace(attr(t.Attr, "color")); v != "" {
						if n, err := strconv.Atoi(v); err == nil {
							col = n
						}
					}
					d, has := attrOK(t.Attr, "delay")
					cur.texts = append(cur.texts, ngeText{value: attr(t.Attr, "value"), color: col, delay: textDelay(d, has)})
				case "answer1", "answer2", "answer3", "answer4":
					cur.answers = append(cur.answers, attr(t.Attr, "value"))
				case "variable":
					cur.varName, cur.varValue = attr(t.Attr, "name"), attr(t.Attr, "value")
				case "operator":
					cur.op = strings.TrimSpace(attr(t.Attr, "value"))
				}
			case parent == "connections" && el == "connection" && len(stack) == 3:
				// A connection's "input" is the node it leaves, and the
				// socket it leaves by; its "output" the node it enters.
				from, e1 := strconv.Atoi(strings.TrimSpace(attr(t.Attr, "inputID")))
				socket, e2 := strconv.Atoi(strings.TrimSpace(attr(t.Attr, "inputSocket")))
				to, e3 := strconv.Atoi(strings.TrimSpace(attr(t.Attr, "outputID")))
				if e1 != nil || e2 != nil || e3 != nil || socket < 0 {
					c.skipped["connections that can't be read"]++
					break
				}
				conns = append(conns, conn{from, socket, to})
			}
		case xml.EndElement:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
			if len(stack) == 2 && stack[1] == "nodes" {
				cur = nil
			}
		}
	}
	if !root {
		return errors.New("it isn't .nge node-graph XML: no <narrative> root")
	}
	for _, n := range c.nodes {
		n.kindColor = -1
		if col, ok := kindColors[n.kind]; ok {
			n.kindColor = col
		}
	}
	for _, cn := range conns {
		n, to := c.nodes[cn.from], c.nodes[cn.to]
		if n == nil || to == nil {
			c.skipped["connections to or from no node"]++
			continue
		}
		if _, dup := n.outs[cn.socket]; dup {
			c.skipped["second connections of a socket"]++
			continue
		}
		n.outs[cn.socket] = cn.to
	}
	for _, id := range c.order {
		n := c.nodes[id]
		if n.kind != ngeDefaultText && n.kind != ngeDefaultAlert {
			continue
		}
		if c.defaults[n.kind] != nil {
			c.skipped["second default nodes of a kind"]++
			continue
		}
		c.defaults[n.kind] = map[int]int{}
		for s, to := range n.outs {
			c.defaults[n.kind][s] = to
		}
	}
	return nil
}

// findChains marks the nodes only default nodes lead to: their lines are
// shown for other nodes, not as the story's own.
func (c *ngeConv) findChains() {
	story := c.reach([]int{c.start.id})
	var roots []int
	for _, m := range c.defaults {
		roots = append(roots, slices.Collect(maps.Values(m))...)
	}
	c.chain = map[int]bool{}
	for id := range c.reach(roots) {
		if !story[id] {
			c.chain[id] = true
		}
	}
}

// reach is the nodes a path from one of ids reaches, ids included.
func (c *ngeConv) reach(ids []int) map[int]bool {
	seen := map[int]bool{}
	for len(ids) > 0 {
		id := ids[len(ids)-1]
		ids = ids[:len(ids)-1]
		if seen[id] || c.nodes[id] == nil {
			continue
		}
		seen[id] = true
		ids = append(ids, c.nodes[id].out()...)
	}
	return seen
}

// name is node id's passage name.
func (c *ngeConv) name(id int) string {
	if c.start != nil && id == c.start.id {
		return "Start"
	}
	return "n" + strconv.Itoa(id)
}

// passage is a link's target, node id's passage, written in its turn.
func (c *ngeConv) passage(id int) string {
	if !c.need[id] {
		c.need[id] = true
		c.queue = append(c.queue, id)
	}
	return c.name(id)
}

// varName is a story variable's name for the graph's variable v: its
// letters, digits and underscores, others made underscores.
func (c *ngeConv) varName(v string) string {
	if n, ok := c.vars[v]; ok {
		return n
	}
	var b strings.Builder
	for _, r := range strings.TrimSpace(v) {
		if r < 128 && strings.ContainsRune(nameChars, r) {
			b.WriteRune(r)
		} else {
			b.WriteString("_")
		}
	}
	n := b.String()
	if n == "" || strings.IndexByte(digits, n[0]) >= 0 {
		n = "v" + n
	}
	if strings.HasPrefix(n, "__") { // the engine's own
		n = "v" + n
	}
	c.vars[v] = n
	return n
}

// text writes text t as a line, in a tag of its colour if colored and
// that isn't its kind's own, after a <<beat>> of its delay if beats and
// that is minBeat or more, so an empty text with a delay is a beat too.
func (c *ngeConv) text(b *strings.Builder, t ngeText, kindColor int, colored, beats bool) {
	if beats && t.delay >= minBeat {
		fmt.Fprintf(b, "<<beat %ss>>\n", strconv.FormatFloat(min(t.delay, 3600), 'f', -1, 64))
	}
	if l := c.line(t, kindColor, colored); l != "" {
		b.WriteString(l + "\n")
	}
}

// line is text t as a Twee line, in a tag of its colour if that isn't
// its kind's own, shown as written; "" for an empty one.
func (c *ngeConv) line(t ngeText, kindColor int, colored bool) string {
	e := encode([]seg{{text: t.value}}, "")
	if strings.TrimSpace(e) == "" {
		return ""
	}
	if colored && t.color >= 0 && t.color < c.colors && t.color != kindColor {
		tag := "c" + strconv.Itoa(t.color)
		return "<" + tag + ">" + e + "</" + tag + ">"
	}
	return e
}

// write writes the story's passages: Start, then each node a link leads
// to, and each node with lines or choices, or an ending, that no default
// node alone leads to.
func (c *ngeConv) write(b *strings.Builder) {
	for _, id := range c.order {
		n := c.nodes[id]
		switch n.kind {
		case ngeNarrative:
			if c.chain[id] || !c.hasLines(n) {
				continue
			}
		case ngeQuestion, ngeCheckpoint, ngeEnd:
			if c.chain[id] {
				continue
			}
		case ngeStart:
		default:
			continue
		}
		c.passage(id)
	}
	for len(c.queue) > 0 {
		id := c.queue[0]
		c.queue = c.queue[1:]
		n := c.nodes[id]
		fmt.Fprintf(b, ":: %s\n", c.name(id))
		c.budget = maxInlineNodes
		c.body(b, n)
		b.WriteString("\n\n")
	}
	reached := c.reach([]int{c.start.id})
	for _, id := range c.order {
		n := c.nodes[id]
		switch {
		case n.kind == ngeDefaultText || n.kind == ngeDefaultAlert:
		case c.chain[id]:
		case !c.need[id] && !reached[id]: // a passage no path reaches is reported by check
			c.notes["nodes no path from the start reaches"]++
		}
		if n.kind == ngeVariable || n.kind == ngeCondition {
			for _, t := range n.texts {
				if strings.TrimSpace(t.value) != "" {
					c.notes["editor notes on variable and condition nodes"]++
				}
			}
		}
	}
}

// inlined reports whether node n is played inside the passages leading
// to it, never a passage of its own unless a link names it.
func (c *ngeConv) inlined(n *ngeNode) bool {
	switch n.kind {
	case ngeVariable, ngeCondition, ngeWait, ngePortal, ngeChapter:
		return true
	case ngeNarrative:
		return !c.hasLines(n)
	}
	return false
}

// hasLines reports whether n has a line with text.
func (c *ngeConv) hasLines(n *ngeNode) bool {
	return slices.ContainsFunc(n.texts, func(t ngeText) bool { return strings.TrimSpace(t.value) != "" })
}

// body writes node n's passage: its lines, then the way on.
func (c *ngeConv) body(b *strings.Builder, n *ngeNode) {
	if dk := slices.Index(ngeKindOrder, n.kind); dk >= 0 && n.kind != ngeWait && !c.hasLines(n) {
		if to, ok := c.defaults[ngeDefaultText][dk]; ok { // its kind's lines, as the app shows them for a node with none
			c.inline(b, to, map[int]bool{}, true)
		}
	}
	switch n.kind {
	case ngeQuestion:
		if len(n.texts) > 0 {
			c.text(b, n.texts[0], n.kindColor, true, true)
		}
		var choices []string
		for i, a := range n.answers {
			to, ok := n.outs[i]
			if !ok {
				c.skipped["answers that lead nowhere"]++
				continue
			}
			text := linkText(a)
			if text == "" {
				text = "…"
			}
			choices = append(choices, fmt.Sprintf("<<choice [[%s|%s]]>>", text, c.passage(to)))
		}
		b.WriteString(strings.Join(choices, " | "))
		return
	case ngeWait:
		c.wait(b, n, map[int]bool{n.id: true})
		return
	case ngeVariable, ngeCondition:
		c.goTo(b, n.id, map[int]bool{}, true)
		return
	}
	for _, t := range n.texts {
		c.text(b, t, n.kindColor, true, true)
	}
	if n.kind != ngeEnd {
		c.next(b, n, map[int]bool{n.id: true})
	}
}

// next writes the way on from node n, which isn't a question or a
// condition: to its one output, or to one of its outputs at random, as
// the app picks one; none ends the story.
func (c *ngeConv) next(b *strings.Builder, n *ngeNode, seen map[int]bool) {
	outs := n.out()
	switch len(outs) {
	case 0:
	case 1:
		c.goTo(b, outs[0], seen, false)
	default:
		fmt.Fprintf(b, "[[%s]]", c.either(outs))
	}
}

// maxInline bounds how many nodes in a row are played in one passage,
// and maxInlineNodes how many in all: past it, a node a passage would
// play in place is a link to its own passage, so nodes that several
// branches share are not written once for each way to them.
const (
	maxInline      = 64
	maxInlineNodes = 256
)

// goTo writes going on to node id: a link to its passage, or, for a node
// with nothing to show, what it does, in place. self is set when id's own
// passage is being written.
func (c *ngeConv) goTo(b *strings.Builder, id int, seen map[int]bool, self bool) {
	n := c.nodes[id]
	if !self && (!c.inlined(n) || seen[id] || len(seen) > maxInline || c.budget <= 0) {
		fmt.Fprintf(b, "[[%s]]", c.passage(id))
		return
	}
	c.budget--
	seen = maps.Clone(seen)
	seen[id] = true
	switch n.kind {
	case ngeVariable:
		b.WriteString(c.set(n))
		c.next(b, n, seen)
	case ngeCondition:
		yes, no := c.branches(n)
		fmt.Fprintf(b, "<<if %s>>", c.cond(n))
		if yes >= 0 {
			c.goTo(b, yes, seen, false)
		}
		b.WriteString("<<else>>")
		if no >= 0 {
			c.goTo(b, no, seen, false)
		}
		b.WriteString("<<endif>>")
	case ngeWait:
		c.wait(b, n, seen)
	default:
		c.next(b, n, seen)
	}
}

// branches is the nodes a condition goes on to: if true, its socket 1,
// else its socket 0, as the app numbers them; -1 for none. Without a
// socket 1, both go to socket 0.
func (c *ngeConv) branches(n *ngeNode) (int, int) {
	no, ok0 := n.outs[0]
	yes, ok1 := n.outs[1]
	if !ok0 {
		no = -1
	}
	if !ok1 {
		yes = no
	}
	return yes, no
}

// set is a variable node's assignment: "=" sets, "<" takes away, and any
// other operator adds, as the app's engine has it.
func (c *ngeConv) set(n *ngeNode) string {
	v, val := c.varName(n.varName), leadingInt(n.varValue)
	switch n.op {
	case "=":
		return fmt.Sprintf("<<set $%s = %d>>", v, val)
	case "<":
		return fmt.Sprintf("<<set $%s -= %d>>", v, val)
	}
	return fmt.Sprintf("<<set $%s += %d>>", v, val)
}

// ngeOps are a condition's operators, as Twee writes them.
var ngeOps = map[string]string{"=": "is", "!=": "neq", "<": "lt", "<=": "lte", ">": "gt", ">=": "gte"}

// cond is a condition node's test; one with an operator the app doesn't
// know is false.
func (c *ngeConv) cond(n *ngeNode) string {
	op, ok := ngeOps[n.op]
	if !ok {
		c.skipped["conditions with an unknown operator, taken as false"]++
		return "false"
	}
	return fmt.Sprintf("$%s %s %d", c.varName(n.varName), op, leadingInt(n.varValue))
}

// wait writes a wait node: a delay of its length in seconds, at least
// one, its own line, if it has one, being its busy line.
func (c *ngeConv) wait(b *strings.Builder, n *ngeNode, seen map[int]bool) {
	secs := int(math.Ceil(n.wait))
	if secs < 1 || math.IsNaN(n.wait) {
		secs = 1
	}
	secs = min(secs, 30*24*3600)
	busy := ""
	for _, t := range n.texts {
		if l := linkText(t.value); l != "" {
			busy = "^" + l
			break
		}
	}
	outs := n.out()
	switch len(outs) {
	case 0:
		fmt.Fprintf(b, "[[delay %ds%s]]", secs, busy)
	case 1:
		fmt.Fprintf(b, "[[delay %ds%s|%s]]", secs, busy, c.passage(outs[0]))
	default: // then one of them at random, as from any node but a question or a condition
		fmt.Fprintf(b, "[[delay %ds%s|%s]]", secs, busy, c.either(outs))
	}
}

// either is a link's target going to one of nodes ids' passages at
// random.
func (c *ngeConv) either(ids []int) string {
	var ts []string
	for _, o := range ids {
		ts = append(ts, strconv.Quote(c.passage(o)))
	}
	return "either(" + strings.Join(ts, ",") + ")"
}

// inline writes the lines of a default node's chain from node id, a line
// each, its conditions as <<if>> across lines; colored keeps their
// colours. It stops at a node that asks, waits or ends.
func (c *ngeConv) inline(b *strings.Builder, id int, seen map[int]bool, colored bool) {
	for depth := 0; depth < maxInline; depth++ {
		n := c.nodes[id]
		if n == nil || seen[id] {
			return
		}
		if c.budget <= 0 {
			c.skipped["default lines past the most nodes one passage plays"]++
			return
		}
		c.budget--
		seen[id] = true
		switch n.kind {
		case ngeNarrative:
			for _, t := range n.texts {
				c.text(b, t, n.kindColor, colored, colored) // a special passage's lines, not colored, have no beats
			}
		case ngeVariable:
			b.WriteString(c.set(n) + "\n")
		case ngeCondition:
			yes, no := c.branches(n)
			fmt.Fprintf(b, "<<if %s>>\n", c.cond(n))
			if yes >= 0 {
				c.inline(b, yes, maps.Clone(seen), colored)
			}
			b.WriteString("<<else>>\n")
			if no >= 0 {
				c.inline(b, no, maps.Clone(seen), colored)
			}
			b.WriteString("<<endif>>\n")
			return
		case ngePortal, ngeChapter, ngeCheckpoint:
		default:
			return
		}
		outs := n.out()
		if len(outs) == 0 {
			return
		}
		id = outs[0]
	}
}

// writeAfterEnd writes StoryAfterEnd from the chain of nodes from node
// to, the ending kind's default notifications: as the apps' engine
// schedules them once an ending is reached, each text with words is
// posted after its own delay and those of the texts before it, added up;
// one due under a second after the one before joins its post. It is the
// count of posts.
func (c *ngeConv) writeAfterEnd(b *strings.Builder, to int) int {
	var body strings.Builder
	posts := 0
	var wait float64 // seconds since the last post
	seen := map[int]bool{}
	for n := c.nodes[to]; n != nil && !seen[n.id] && len(seen) < maxInlineNodes; {
		seen[n.id] = true
		for _, t := range n.texts {
			wait += t.delay
			line := plainText(t.value)
			if line == "" {
				continue
			}
			if secs := int(math.Ceil(wait)); secs >= 1 || posts == 0 {
				if secs >= 1 {
					fmt.Fprintf(&body, "[[delay %ds]]\n", min(secs, 30*24*3600))
				}
				wait = 0
				posts++ // a new post; a text due with the one before joins it
			}
			body.WriteString(strings.ReplaceAll(line, "\n", " ") + "\n")
		}
		outs := n.out()
		if len(outs) == 0 {
			break
		}
		n = c.nodes[outs[0]]
	}
	if posts > 0 {
		fmt.Fprintf(b, ":: StoryAfterEnd\n%s\n", body.String())
	}
	return posts
}

// keyID is a key ending in "_" and a whole number: its prefix and number.
var keyID = regexp.MustCompile(`^(.*_)([0-9]+)$`)

// writeSpecial writes the special passages the graph's default nodes and
// the strings tables give, and is the notes on them; adds are the
// add-ons, whose passages replace them.
func (c *ngeConv) writeSpecial(b *strings.Builder, sheets []map[string]string, adds [][]byte) []string {
	var notes []string
	made := func(name, what string) {
		n := "made " + name + what
		if slices.ContainsFunc(adds, func(a []byte) bool { return AddOnPassage(a, name) != nil }) {
			n += ", replaced by the add-on's"
		}
		notes = append(notes, n)
	}
	waitKind, askKind, endKind := slices.Index(ngeKindOrder, ngeWait), slices.Index(ngeKindOrder, ngeQuestion), slices.Index(ngeKindOrder, ngeEnd)
	if to, ok := c.defaults[ngeDefaultText][waitKind]; ok {
		var busy strings.Builder
		c.budget = maxInlineNodes
		c.inline(&busy, to, map[int]bool{}, false)
		if body := strings.TrimSpace(busy.String()); body != "" {
			fmt.Fprintf(b, ":: StoryBusy\n%s\n\n", body)
			made("StoryBusy", ", the wait kind's default line, shown at every wait")
		}
	}
	alerts := c.defaults[ngeDefaultAlert]
	for _, s := range slices.Sorted(maps.Keys(alerts)) {
		to := alerts[s]
		if s == endKind {
			if n := c.writeAfterEnd(b, to); n == 1 {
				made("StoryAfterEnd", ", the ending kind's default notification, 1 post")
			} else if n > 1 {
				made("StoryAfterEnd", fmt.Sprintf(", the ending kind's default notifications, %d posts", n))
			}
			continue
		}
		if s != askKind {
			c.notes["default notifications of a kind other than a question or an ending, as chat posts no reminder but theirs"]++
			continue
		}
		var first string
		if n := c.nodes[to]; n != nil {
			for _, t := range n.texts {
				if first = plainText(t.value); first != "" {
					break
				}
			}
		}
		if first != "" {
			fmt.Fprintf(b, ":: StoryWaiting\n%s\n\n", first)
			made("StoryWaiting", ", the question kind's first default notification")
		}
	}
	// The checkpoints, in the order a walk from the start first reaches
	// them, labelled by the strings keys of one prefix that end in their
	// ids.
	var cps []int
	seen, q := map[int]bool{c.start.id: true}, []int{c.start.id}
	for len(q) > 0 {
		n := c.nodes[q[0]]
		q = q[1:]
		if n.kind == ngeCheckpoint {
			cps = append(cps, n.id)
		}
		for _, o := range n.out() {
			if !seen[o] {
				seen[o] = true
				q = append(q, o)
			}
		}
	}
	if len(cps) == 0 {
		return notes
	}
	isCP := map[string]bool{}
	for _, id := range cps {
		isCP[strconv.Itoa(id)] = true
	}
	prefixes := map[string]int{}
	for _, sh := range sheets {
		for k := range sh {
			if m := keyID.FindStringSubmatch(k); m != nil && isCP[m[2]] {
				prefixes[m[1]]++
			}
		}
	}
	best, n, tie := "", 0, false
	for p, k := range prefixes {
		switch {
		case k > n:
			best, n, tie = p, k, false
		case k == n:
			tie = true
		}
	}
	if n == 0 || tie || n*2 < len(cps) {
		if len(prefixes) > 0 || slices.ContainsFunc(sheets, func(m map[string]string) bool { return m != nil }) {
			notes = append(notes, "no StoryCheckpoints, as no one key prefix of the strings tables names most checkpoints' ids")
		}
		return notes
	}
	label := func(id int) string {
		for _, sh := range sheets {
			if v, ok := sh[best+strconv.Itoa(id)]; ok && linkText(v) != "" {
				return linkText(v)
			}
		}
		return ""
	}
	b.WriteString(":: StoryCheckpoints\n")
	startKey := c.start.id // Start's label: its own key's, else that of the first node of its default lines
	if label(startKey) == "" {
		if to, ok := c.defaults[ngeDefaultText][slices.Index(ngeKindOrder, ngeStart)]; ok {
			startKey = to
		}
	}
	if l := label(startKey); l != "" {
		fmt.Fprintf(b, "[[%s|Start]]\n", l)
	}
	written, unlabelled := 0, 0
	for _, id := range cps {
		l := label(id)
		if l == "" { // each checkpoint the start reaches is a passage (write)
			unlabelled++
			continue
		}
		fmt.Fprintf(b, "[[%s|%s]]\n", l, c.name(id))
		written++
	}
	b.WriteString("\n")
	made("StoryCheckpoints", fmt.Sprintf(", %d checkpoints labelled by the strings tables", written))
	if unlabelled > 0 {
		notes = append(notes, fmt.Sprintf("left out of StoryCheckpoints: %d checkpoints with no label", unlabelled))
	}
	return notes
}
