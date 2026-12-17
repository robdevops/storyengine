package story

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// This file reads stories in a waypoints/categories JSON format: a
// waypoints file maps each waypoint's name to its entries, run in order,
// and a categories file holds the choices' buttons. ParseWaypoints turns
// them into Twee, which Parse reads, so the story plays as one written in
// Twee would. See docs/FORMAT.md.

// maxJSON bounds a waypoints or categories file.
const maxJSON = 64 << 20

// wpEntry is one entry of a waypoint.
type wpEntry struct {
	Type     string          `json:"type"`
	JS       json.RawMessage `json:"js"`
	Waypoint string          `json:"waypoint"` // a text_input's waypoint
	JSSet    string          `json:"js_set"`   // a text_input's: what it shows once answered
	JSUnset  string          `json:"js_unset"` // a text_input's: what it shows till then
	Target   string          `json:"target"`   // a text_input's: what it stores the answer in
	// read says jsv and namev hold js() and name(), worked out once as
	// the file is read: the conversion asks for them again on each pass.
	read       bool
	jsv, namev string
}

// js is the entry's js: a string's value, or a number's text.
func (e wpEntry) js() string {
	if e.read {
		return e.jsv
	}
	return rawJS(e.JS)
}

// rawJS is a js field's value: a string's, or a number's text.
func rawJS(raw json.RawMessage) string {
	if s, ok := plainJSONString(raw); ok {
		return s
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	return strings.TrimSpace(string(raw))
}

// plainJSONString is raw's value if raw is a JSON string with no escape
// and no control character, in valid UTF-8, as most are: it is then the
// text between its quotes, as json.Unmarshal reads it, without its cost.
func plainJSONString(raw json.RawMessage) (string, bool) {
	if len(raw) < 2 || !bytes.HasPrefix(raw, []byte(`"`)) || !bytes.HasSuffix(raw, []byte(`"`)) {
		return "", false
	}
	in := raw[1 : len(raw)-1]
	if bytes.ContainsAny(in, "\\\"") || bytes.ContainsFunc(in, func(r rune) bool { return r < 0x20 }) {
		return "", false
	}
	if !utf8.Valid(in) {
		return "", false
	}
	return string(in), true
}

// name is the entry's js as a name: a JavaScript string's value, as a
// dialog's, choice's or waypoint's js is, or the js as it is.
func (e wpEntry) name() string {
	if e.read {
		return e.namev
	}
	return jsName(e.js())
}

// jsName is js as a name (wpEntry.name).
func jsName(js string) string {
	js = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(js), ";"))
	if v, rest, ok := jsString(js); ok && strings.TrimSpace(rest) == "" {
		return v
	}
	return js
}

// wpCategory is a choice's category: its actions are the choices.
type wpCategory struct {
	Identifier string `json:"identifier"`
	Actions    []struct {
		Identifier string `json:"identifier"` // the waypoint it leads to
		Title      string `json:"title"`
	} `json:"actions"`
}

// playedTypes are the entry types the engine plays; any other, like
// music or a web link, is left out by design, and counted.
var playedTypes = map[string]bool{"text": true, "dialog": true, "choice": true, "waypoint": true, "delay": true,
	"void": true, "game_over": true, "text_input": true, "if_block": true, "else_if_block": true, "else_block": true, "endif_block": true,
	"countdown": true, "urllink": true, "interface": true, "endinterface": true}

// wpNode is an entry, or an if with its branches.
type wpNode struct {
	e        wpEntry
	branches []wpBranch // set for an if
}

// wpBranch is one branch of an if: its condition, "" for the else.
type wpBranch struct {
	cond string
	body []wpNode
}

// spkSet is the speakers the next text entry may be in, by ID; "" is
// none: the story's own voice. A dialog names the speaker of the next
// text entry only.
type spkSet map[string]bool

// union is the speakers of a and b.
func union(a, b spkSet) spkSet {
	out := maps.Clone(a)
	if out == nil {
		out = spkSet{}
	}
	maps.Copy(out, b)
	return out
}

// subset reports whether every speaker of a is in b.
func subset(a, b spkSet) bool {
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}

// conv converts one story.
type conv struct {
	names     map[string]string     // waypoint → passage name
	waypoints map[string]string     // passage name → waypoint
	cats      map[string]wpCategory // by identifier
	speakers  []string              // the dialog IDs, in order of first use; the variable holds index+1, or 0 for none
	display   map[string]string     // speaker ID → display name, from StorySpeakers
	spkVar    string                // the variable holding the speaker, for lines it isn't known at
	jumpVar   string                // the variable holding a jump the rest of a path may cancel
	jumps     []string              // the passages the waypoint being converted may jump to at its path's end
	inline    int                   // how deep in an inlined if's branches the conversion is
	entry     map[string]spkSet     // the speakers a waypoint may be entered in
	grew      map[string]bool       // the waypoints whose entry grew since they were last worked out
	extra     map[string]int        // synthetic passages made, by waypoint passage
	out       *strings.Builder      // the Twee, nil while working out the speakers
	skipped   map[string]int        // what couldn't be played, by kind
	notes     map[string]int        // what is left out by design, by kind
	ends      map[string]bool       // passages a game_over in a branch ends at
	pending   []string              // synthetic passages of the waypoint being converted, as Twee
	personal  map[string]bool       // the variables a text_input stores personal data in, never set
	strs      fromStrings           // what it takes from the strings file
	used      int                   // the assignments of the checkpoints' array, counted as used
	// setOnly is the story variables the story never gives a value that
	// reads as not set (setsOnly), whose typeof reads as whether they are
	// set; unsetRead those read so; engineSets those engine.js writes.
	setOnly, unsetRead, engineSets map[string]bool
	wps                            map[string][]wpEntry // the waypoints, by name
	// engine is the story variables the app's engine.js reads, nil
	// without one; styles the speaker ids its styles.json has, nil
	// without one.
	engine, styles map[string]bool
	status         *StatusRule       // the app's header, as its code shows it; nil for none
	faces          *Faces            // the pictures beside its lines, by speaker; nil for none
	strMap         map[string]string // the strings file, nil if none can be read
	ifaceVar       string            // the variable holding whether the app's system interface is on, where it isn't known
	flagVar        string            // the variable holding the status flag
	asked          int               // the typed answers asked
	ticks, links   int               // the countdowns and web links played
	// What each pass would work out again, kept: a speaker's name as a
	// line starts with it (named), a text entry's lines (jsText), by its
	// js, a choice's text (linkText), by its title, and a void's
	// statements.
	nameTags map[string]string
	texts    map[string]*wpText
	titles   map[string]string
	stmts    map[string][]wpStatement // a void's statements (voidStatements), by waypoint passage and js
}

// wpText is a text entry's lines, as jsText reads them, and each as
// Twee, worked out once: plain, as styled has it for no speaker and
// after a name, and system, for the system's, "" till it is needed.
type wpText struct {
	lines         [][]seg
	ok            bool
	plain, system []string
}

// text is jsText(js), read once.
func (c *conv) text(js string) *wpText {
	if t, ok := c.texts[js]; ok {
		return t
	}
	t := &wpText{}
	t.lines, t.ok = jsText(js)
	t.plain, t.system = make([]string, len(t.lines)), make([]string, len(t.lines))
	for i, l := range t.lines {
		t.plain[i] = encode(l, "_")
	}
	if c.texts == nil {
		c.texts = map[string]*wpText{}
	}
	c.texts[js] = t
	return t
}

// title is linkText(t), worked out once.
func (c *conv) title(t string) string {
	if s, ok := c.titles[t]; ok {
		return s
	}
	s := linkText(t)
	if c.titles == nil {
		c.titles = map[string]string{}
	}
	c.titles[t] = s
	return s
}

// ParseWaypoints reads a story in the waypoints/categories JSON format.
// name is its title unless it has a StoryTitle waypoint, one text entry
// of a string, or an add-on has a StoryTitle passage; adds are add-on
// files, as Parse takes, whose StorySpeakers passage names the speakers.
func ParseWaypoints(waypoints, categories io.Reader, name string, adds ...io.Reader) (*Story, error) {
	return ParseWaypointsStrings(waypoints, categories, nil, name, adds...)
}

// ParseWaypointsStrings is ParseWaypoints with the story's strings file,
// strs, if it isn't nil: StoryBusy, StoryWaiting and StoryCheckpoints are
// made from it, unless an add-on has them. A strings file that can't be
// read is skipped, and the story read without it.
func ParseWaypointsStrings(waypoints, categories, strs io.Reader, name string, adds ...io.Reader) (*Story, error) {
	return ParseWaypointsWith(waypoints, categories, WaypointsOptions{Strings: strs}, name, adds...)
}

// ParseWaypointsWith is ParseWaypoints with what else the story's app
// has: opt.
func ParseWaypointsWith(waypoints, categories io.Reader, opt WaypointsOptions, name string, adds ...io.Reader) (*Story, error) {
	strs := opt.Strings
	var addBytes [][]byte
	for _, a := range adds {
		b, err := io.ReadAll(io.LimitReader(a, maxJSON))
		if err != nil {
			return nil, fmt.Errorf("add-on: %v", err)
		}
		addBytes = append(addBytes, b)
	}
	order, wps, err := readWaypoints(waypoints)
	if err != nil {
		return nil, fmt.Errorf("waypoints: %v", err)
	}
	if wps["Start"] == nil {
		return nil, fmt.Errorf("waypoints: no Start waypoint")
	}
	var cats []wpCategory
	if err := json.NewDecoder(noBOM(io.LimitReader(categories, maxJSON))).Decode(&cats); err != nil {
		return nil, fmt.Errorf("categories: %v", err)
	}
	// A StoryTitle waypoint, one text entry of a string, that nothing
	// leads to is the title, without a build stamp, in title case.
	if es := wps["StoryTitle"]; len(es) == 1 && es[0].Type == "text" && !ledTo("StoryTitle", wps, cats) {
		js := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(es[0].js()), ";"))
		if t, rest, ok := jsString(js); ok && strings.TrimSpace(rest) == "" && strings.TrimSpace(noControls(t)) != "" {
			name = strings.TrimSpace(noControls(t))
			if u, ok := Unstamped(name); ok { // before title case, which treats the last word as an edge
				name = u
			}
			name = TitleCase(name)
		}
	}
	c := &conv{names: map[string]string{}, cats: map[string]wpCategory{}, display: map[string]string{},
		skipped: map[string]int{}, notes: map[string]int{}, personal: map[string]bool{}, wps: wps}
	c.options(opt)
	var strErr error
	if strs != nil {
		var m map[string]string
		if m, strErr = readStrings(strs); strErr == nil {
			c.strMap = m
			c.plan(m, wps, order)
		}
	}
	for _, ct := range cats {
		c.cats[ct.Identifier] = ct
	}
	c.waypoints = map[string]string{}
	for _, w := range order {
		c.names[w] = safeName(w)
		c.waypoints[c.names[w]] = w
	}
	vars := map[string]bool{}
	c.setOnly, c.unsetRead = map[string]bool{}, map[string]bool{}
	given := map[string]bool{} // given a value that may read as not set
	for _, w := range order {
		for _, e := range wps[w] {
			switch e.Type {
			case "void":
				for v, ok := range setsOnly(e.js()) {
					given[v] = given[v] || !ok
				}
			case "text_input": // an answer may be "0", which reads as 0
				if v := inputVar(e); v != "" {
					given[v] = true
				}
				fallthrough
			default: // any other that writes one, which it doesn't run
				for _, v := range jsWrites(e.js()) {
					given[v] = true
				}
			}
			if id := c.speaker(e.name()); e.Type == "dialog" && id != "" && !slices.Contains(c.speakers, id) {
				c.speakers = append(c.speakers, id)
			}
			for _, m := range storyVar.FindAllStringSubmatch(e.js(), -1) {
				vars[m[1]] = true
			}
			if v := inputVar(e); e.Type == "text_input" && v != "" {
				vars[v] = true
				if c.engine == nil || c.engine[v] { // the app's own engine reads it: personal data
					c.personal[v] = true
				}
			}
		}
	}
	for v := range vars {
		c.setOnly[v] = !given[v] && !c.engineSets[v]
	}
	for _, b := range addBytes {
		if sp := AddOnPassage(b, "StorySpeakers"); sp != nil {
			for line := range strings.SplitSeq(sp.Body, "\n") {
				if id, nm, ok := strings.Cut(line, ":"); ok && strings.TrimSpace(id) != "" && strings.TrimSpace(nm) != "" {
					c.display[strings.TrimSpace(id)] = strings.TrimSpace(nm)
				}
			}
		}
	}
	c.spkVar = "__speaker"
	for vars[c.spkVar] {
		c.spkVar += "_"
	}
	c.jumpVar = "__jump"
	for vars[c.jumpVar] {
		c.jumpVar += "_"
	}
	c.ifaceVar, c.flagVar = "__system", "__flag"
	for vars[c.ifaceVar] {
		c.ifaceVar += "_"
	}
	for vars[c.flagVar] {
		c.flagVar += "_"
	}
	trees := map[string][]wpNode{}
	for _, w := range order {
		trees[w] = c.tree(wps[w])
	}
	unbalanced := maps.Clone(c.skipped)
	// A dialog's speaker carries over to the next text entry, even in the
	// next waypoint: work out who may be speaking as each is entered, till
	// nothing changes. A waypoint's speakers on the way out follow from
	// those it is entered in alone, so after the first pass only those
	// whose grew are worked out again, in the file's order.
	c.entry = map[string]spkSet{"Start": {"": true}}
	c.grew = map[string]bool{}
	for _, w := range order {
		c.grew[w] = true
	}
	for len(c.grew) > 0 {
		for _, w := range order {
			if c.grew[w] {
				delete(c.grew, w)
				c.waypoint(w, trees[w])
			}
		}
	}
	var src strings.Builder
	c.out = &src
	c.skipped, c.notes, c.used = unbalanced, map[string]int{}, 0 // counted again in the last pass
	c.asked, c.ticks, c.links = 0, 0, 0
	c.extra, c.ends = map[string]int{}, map[string]bool{}
	for _, w := range order {
		c.waypoint(w, trees[w])
	}
	var strNotes []string
	if strs != nil && strErr == nil {
		strNotes = c.writeStrings(addBytes)
	}
	strNotes = append(strNotes, c.writeStatus(addBytes)...)
	readers := make([]io.Reader, len(addBytes))
	for i, b := range addBytes {
		readers[i] = bytes.NewReader(b)
	}
	s, err := Parse(strings.NewReader(src.String()), name, readers...)
	if err != nil {
		return nil, err
	}
	s.Skipped = counts("skipped", c.skipped)
	if strErr != nil {
		s.Skipped = append(s.Skipped, fmt.Sprintf("skipped: the strings file, as %v", strErr))
	}
	s.Notes = append(counts("left out", c.notes), c.played()...)
	if len(c.unsetRead) > 0 {
		s.Notes = append(s.Notes, fmt.Sprintf("read typeof of %d variables as whether they are set, as the story never gives them 0, false, \"\", null or a value it works out", len(c.unsetRead)))
	}
	s.Notes = append(s.Notes, strNotes...)
	if c.faces != nil {
		s.Voices = c.voices()
	}
	s.BusyAlways = true // as its apps post the busy line at every delay
	return s, nil
}

// ledTo reports whether a choice or an entry of a waypoint names
// waypoint w, which may then be led to.
func ledTo(w string, wps map[string][]wpEntry, cats []wpCategory) bool {
	for _, ct := range cats {
		for _, a := range ct.Actions {
			if a.Identifier == w {
				return true
			}
		}
	}
	for name, es := range wps {
		if name != w && slices.ContainsFunc(es, func(e wpEntry) bool { return e.name() == w || e.Waypoint == w || e.Target == w }) {
			return true
		}
	}
	return false
}

// counts is a line for each kind counted, in order of kind, after what.
func counts(what string, m map[string]int) []string {
	var out []string
	for _, k := range slices.Sorted(maps.Keys(m)) {
		out = append(out, fmt.Sprintf("%s: %d %s", what, m[k], k))
	}
	return out
}

// noBOM is r without a UTF-8 byte order mark at its start, which some
// tools write and JSON doesn't allow.
func noBOM(r io.Reader) io.Reader {
	br := bufio.NewReader(r)
	if b, err := br.Peek(3); err == nil && bytes.Equal(b, []byte("\xef\xbb\xbf")) {
		br.Discard(3)
	}
	return br
}

// readWaypoints decodes a waypoints file, keeping its order.
func readWaypoints(r io.Reader) ([]string, map[string][]wpEntry, error) {
	d := json.NewDecoder(noBOM(io.LimitReader(r, maxJSON)))
	if t, err := d.Token(); err != nil || t != json.Delim('{') {
		return nil, nil, fmt.Errorf("not a JSON object")
	}
	var order []string
	out := map[string][]wpEntry{}
	for d.More() {
		t, err := d.Token()
		if err != nil {
			return nil, nil, err
		}
		name, _ := t.(string)
		var es []wpEntry
		if err := d.Decode(&es); err != nil {
			return nil, nil, err
		}
		for i := range es {
			e := &es[i]
			e.jsv = rawJS(e.JS)
			e.namev, e.read = jsName(e.jsv), true
		}
		if _, dup := out[name]; !dup {
			order = append(order, name)
		}
		if len(order) > maxPassages {
			return nil, nil, fmt.Errorf("more than %d waypoints", maxPassages)
		}
		out[name] = es
	}
	return order, out, nil
}

// AddOnPassage is passage name in add-on b, if it has one.
func AddOnPassage(b []byte, name string) *Passage {
	s := &Story{Passages: map[string]*Passage{}}
	var title *Passage
	if s.read(bytes.NewReader(b), AddFile, &title) != nil {
		return nil
	}
	return s.Passages[name]
}

// safeWord is a waypoint name kept as its passage's name.
var safeWord = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

// safeName is waypoint w's passage name: w, if it is safe in Twee and not
// a special passage's; else "~" and w escaped. Neither has a space, which
// the synthetic passages' names have.
func safeName(w string) string {
	if safeWord.MatchString(w) && !special[w] {
		return w
	}
	return "~" + url.QueryEscape(w)
}

// tree nests a waypoint's flat if markers.
func (c *conv) tree(es []wpEntry) []wpNode {
	type open struct {
		n       *wpNode
		hasElse bool
	}
	var root []wpNode
	var stack []open
	add := func(n wpNode) {
		if len(stack) == 0 {
			root = append(root, n)
			return
		}
		b := &stack[len(stack)-1].n.branches
		(*b)[len(*b)-1].body = append((*b)[len(*b)-1].body, n)
	}
	for _, e := range es {
		switch e.Type {
		case "if_block":
			n := &wpNode{branches: []wpBranch{{cond: e.js()}}}
			stack = append(stack, open{n: n})
		case "else_if_block", "else_block":
			if len(stack) == 0 || stack[len(stack)-1].hasElse {
				c.skipped["unbalanced if markers"]++
				continue
			}
			top := &stack[len(stack)-1]
			cond := e.js()
			if e.Type == "else_block" {
				cond, top.hasElse = "", true
			} else if strings.TrimSpace(cond) == "" {
				cond = "false"
			}
			top.n.branches = append(top.n.branches, wpBranch{cond: cond})
		case "endif_block":
			if len(stack) == 0 {
				c.skipped["unbalanced if markers"]++
				continue
			}
			n := *stack[len(stack)-1].n
			stack = stack[:len(stack)-1]
			add(n)
		default:
			add(wpNode{e: e})
		}
	}
	for len(stack) > 0 {
		c.skipped["unbalanced if markers"]++
		n := *stack[len(stack)-1].n
		stack = stack[:len(stack)-1]
		add(n)
	}
	return root
}

// endMark stands for a game_over until its passage is known to have links.
const endMark = "\x00end\x00"

// waypoint converts waypoint w: into c.out, if set, else only to follow
// its speakers.
func (c *conv) waypoint(w string, nodes []wpNode) {
	home := c.names[w]
	spk := c.entry[w]
	if len(spk) == 0 {
		if c.out == nil {
			return // not reached yet
		}
		spk = spkSet{"": true}
	}
	c.pending, c.jumps = nil, nil
	var b strings.Builder
	c.seq(home, nodes, "", spk, &b)
	if c.out == nil {
		return
	}
	body := b.String()
	if len(c.jumps) > 0 { // no jump is pending as it starts
		body = fmt.Sprintf("<<set $%s to \"\">>\n", c.jumpVar) + body
	}
	c.passage(home, home, body)
	for _, p := range c.pending {
		c.out.WriteString(p)
	}
	if c.ends[home] {
		fmt.Fprintf(c.out, ":: %s ~end\n\n", home)
	}
}

// passage writes passage name, of waypoint passage home, to the pending
// Twee, settling its game_overs: a passage with no link ends where it is,
// else a game_over leads to home's shared ending passage.
func (c *conv) passage(home, name, body string) {
	if c.out == nil {
		return
	}
	if strings.Contains(body, endMark) {
		if len(scanLinks(strings.ReplaceAll(body, endMark, ""))) == 0 {
			body = strings.ReplaceAll(body, endMark, "")
		} else {
			body = strings.ReplaceAll(body, endMark, "[["+home+" ~end]]")
			c.ends[home] = true
		}
	}
	p := ":: " + name + "\n" + body + "\n\n"
	if name == home {
		c.out.WriteString(p)
		return
	}
	c.pending = append(c.pending, p)
}

// newPassage names a new synthetic passage of waypoint passage home.
func (c *conv) newPassage(home string) string {
	if c.extra == nil {
		c.extra = map[string]int{}
	}
	c.extra[home]++
	return home + " ~" + strconv.Itoa(c.extra[home])
}

// edge notes that the path goes on to waypoint passage target in
// speakers spk.
func (c *conv) edge(target string, spk spkSet) {
	w, ok := c.waypoints[target]
	if old := c.entry[w]; ok && !subset(spk, old) {
		c.entry[w] = union(old, spk)
		c.grew[w] = true
	}
}

// link is a link to waypoint w, noting the edge.
func (c *conv) link(w string, spk spkSet) string {
	target := c.names[w]
	if target == "" {
		target = safeName(w) // not a waypoint: the checker reports it
	}
	c.edge(target, spk)
	return target
}

// live reports whether nodes do anything the engine plays.
func (c *conv) live(nodes []wpNode) bool {
	return slices.ContainsFunc(nodes, func(n wpNode) bool { return n.branches != nil || c.plays(n.e.Type) })
}

// shown reports whether nodes, at any depth, show anything.
func (c *conv) shown(nodes []wpNode) bool {
	return slices.ContainsFunc(nodes, func(n wpNode) bool {
		return c.shows(n.e.Type) || slices.ContainsFunc(n.branches, func(b wpBranch) bool { return c.shown(b.body) })
	})
}

// unjump cancels any jump pending, as an entry is shown, once in a row.
func (c *conv) unjump(b *strings.Builder) {
	if len(c.jumps) == 0 {
		return
	}
	if reset := "<<set $" + c.jumpVar + " to \"\">>\n"; !strings.HasSuffix(b.String(), reset) {
		b.WriteString(reset)
	}
}

// stops reports whether nodes, at any depth, end their path or wait.
func stops(nodes []wpNode) bool {
	return slices.ContainsFunc(nodes, func(n wpNode) bool {
		switch n.e.Type {
		case "delay", "choice", "waypoint", "text_input", "game_over":
			return true
		}
		return slices.ContainsFunc(n.branches, func(b wpBranch) bool { return stops(b.body) })
	})
}

// seq converts nodes, in waypoint passage home, to b, in speakers spk;
// a path that comes to their end goes on to passage next, if it isn't "".
// It is the speakers at the end, or at next, through any passage made
// for a pause, and whether a path comes there.
func (c *conv) seq(home string, nodes []wpNode, next string, spk spkSet, b *strings.Builder) (spkSet, bool) {
	for i, n := range nodes {
		rest := nodes[i+1:]
		if n.branches != nil {
			if !stops(slices.Concat(branchBodies(n.branches)...)) || !c.live(rest) && next == "" {
				spk = c.inlineIf(home, n.branches, spk, c.live(rest) || c.shown(rest) || next != "", b)
				continue
			}
			return c.splitIf(home, n.branches, rest, next, spk, b)
		}
		e := n.e
		if c.shows(e.Type) && e.Type != "waypoint" {
			c.unjump(b)
		}
		switch e.Type {
		case "text":
			if strings.Trim(e.js(), "; \t\r\n") == "" { // an empty statement: the app shows nothing
				continue
			}
			t := c.text(e.js())
			if !t.ok {
				c.skipped["text lines of an expression it can't read"]++
			}
			for i, l := range t.lines {
				if slices.ContainsFunc(l, func(sg seg) bool { return c.personal[sg.v] }) {
					// It shows personal data, which is never asked.
					c.notes["lines showing personal data"]++
					continue
				}
				b.WriteString(c.line(t, i, spk))
				b.WriteByte('\n')
			}
			// The entry has used the dialog's speaker, shown or not: what
			// follows is in the story's own voice, till the next dialog.
			if ids := spk.ids(); len(ids) != 1 || !ids[""] {
				fmt.Fprintf(b, "<<set $%s to 0>>\n", c.spkVar)
				spk = spk.with("")
			}
		case "dialog":
			id := c.speaker(e.name())
			spk = spk.with(id)
			fmt.Fprintf(b, "<<set $%s to %d>>\n", c.spkVar, slices.Index(c.speakers, id)+1)
		case "interface", "endinterface":
			on := e.Type == "interface"
			spk = spk.inSystem(on)
			fmt.Fprintf(b, "<<set $%s to %d>>\n", c.ifaceVar, map[bool]int{false: 0, true: 1}[on])
		case "countdown":
			ms, err := strconv.ParseFloat(strings.TrimSpace(e.name()), 64)
			if err != nil || ms < 0 || ms > 24*3600*1000 {
				c.skipped["countdowns that aren't a number of milliseconds"]++
				continue
			}
			c.ticks++
			fmt.Fprintf(b, "<<countdown %d>>\n", int64(ms))
		case "urllink":
			c.links++
			b.WriteString(c.urlLink(e.name()) + "\n")
		case "void":
			for _, st := range c.statements(home, e.js()) {
				b.WriteString(st)
				b.WriteByte('\n')
			}
		case "choice":
			ct, ok := c.cats[e.name()]
			if !ok || len(ct.Actions) == 0 {
				c.skipped["choices whose category isn't there"]++
				continue
			}
			c.choices(ct, spk, b)
			c.after(rest)
			return spk, false
		case "waypoint":
			// As the engine plays it, a jump is taken at the path's end,
			// if nothing is shown after it: what follows is played first.
			// In an inlined if's branch, what follows the if may be.
			if next == "" && !c.shown(rest) && c.inline == 0 {
				if c.live(rest) {
					spk, _ = c.seq(home, rest, "", spk, b)
				}
				fmt.Fprintf(b, "[[%s]]\n", c.link(e.name(), spk))
				return spk, false
			}
			t := c.link(e.name(), spk)
			if !slices.Contains(c.jumps, t) {
				c.jumps = append(c.jumps, t)
			}
			fmt.Fprintf(b, "<<set $%s to %s>>\n", c.jumpVar, strconv.Quote(t))
		case "text_input":
			c.input(e, spk, b)
			c.after(rest)
			return spk, false
		case "game_over":
			b.WriteString(endMark + "\n")
			c.after(rest)
			return spk, false
		case "delay":
			delay, ok := delayOf(e.name())
			if !ok {
				c.skipped["delays that aren't a number of milliseconds"]++
				continue
			}
			k := slices.IndexFunc(rest, func(n wpNode) bool { return n.branches != nil || c.plays(n.e.Type) })
			switch {
			case k >= 0 && rest[k].branches == nil && rest[k].e.Type == "waypoint" && next == "" && !c.shown(rest[k+1:]): // a timed jump
				fmt.Fprintf(b, "[[%s|%s]]\n", delay, c.link(rest[k].e.name(), spk))
				c.after(rest[k+1:])
			case k < 0 && next != "":
				fmt.Fprintf(b, "[[%s|%s]]\n", delay, next)
				return spk, true
			case k < 0: // nothing follows: the path ends
			default: // a pause mid-passage: the rest is played after it
				cont := c.newPassage(home)
				fmt.Fprintf(b, "[[%s|%s]]\n", delay, cont)
				var cb strings.Builder
				end, open := c.seq(home, rest, next, spk, &cb)
				c.passage(home, cont, cb.String())
				return end, open
			}
			return spk, false
		default:
			switch f := c.flag(e.Type); {
			case f != "":
				fmt.Fprintf(b, "<<set $%s to %s>>\n", c.flagVar, f)
			case musicTypes[e.Type]:
				c.notes[e.Type+" entries: music, not played in chat"]++
			case serviceTypes[e.Type]:
				c.notes[e.Type+" entries: the app's own services, not story"]++
			default:
				c.notes[e.Type+" entries"]++
			}
		}
	}
	switch {
	case next != "":
		fmt.Fprintf(b, "[[%s]]\n", next)
	case c.inline == 0 && len(c.jumps) > 0: // the path's end: the jump pending, if any, is taken
		for i, t := range c.jumps {
			c.edge(t, spk)
			kw := "elseif"
			if i == 0 {
				kw = "if"
			}
			fmt.Fprintf(b, "<<%s $%s is %s>>\n[[%s]]\n", kw, c.jumpVar, strconv.Quote(t), t)
		}
		b.WriteString("<<endif>>\n")
	}
	return spk, true
}

// after counts what follows a path's end, which is never played.
func (c *conv) after(rest []wpNode) {
	if c.live(rest) {
		c.skipped["entries after a choice, jump or ending, never reached"]++
	}
}

func branchBodies(bs []wpBranch) [][]wpNode {
	out := make([][]wpNode, len(bs))
	for i, br := range bs {
		out[i] = br.body
	}
	return out
}

// inlineIf converts an if whose branches all come to its end, or that
// nothing follows: as an <<if>> in the passage; followed says whether
// anything does, so a branch's end is not its path's. It is the speakers
// after it.
func (c *conv) inlineIf(home string, bs []wpBranch, spk spkSet, followed bool, b *strings.Builder) spkSet {
	var out spkSet
	hasElse := false
	if followed {
		c.inline++
		defer func() { c.inline-- }()
	}
	for i, br := range bs {
		c.ifMacro(home, i, br.cond, b)
		hasElse = hasElse || br.cond == ""
		if s, open := c.seq(home, br.body, "", spk, b); open {
			out = union(out, s)
		}
	}
	b.WriteString("<<endif>>\n")
	if !hasElse {
		out = union(out, spk)
	}
	return out
}

// splitIf converts an if a branch of which waits or ends its path, with
// what follows it: each branch goes on to rest, as a passage of its own,
// or to next. It is the speakers on the paths to next, and whether any
// comes to it.
func (c *conv) splitIf(home string, bs []wpBranch, rest []wpNode, next string, spk spkSet, b *strings.Builder) (spkSet, bool) {
	to := next
	if c.live(rest) {
		to = c.newPassage(home)
	}
	var out spkSet
	hasElse, reached := false, false
	for i, br := range bs {
		c.ifMacro(home, i, br.cond, b)
		hasElse = hasElse || br.cond == ""
		if s, open := c.seq(home, br.body, to, spk, b); open {
			out, reached = union(out, s), true
		}
	}
	if !hasElse {
		fmt.Fprintf(b, "<<else>>\n[[%s]]\n", to)
		out, reached = union(out, spk), true
	}
	b.WriteString("<<endif>>\n")
	if to == next {
		return out, reached
	}
	var rb strings.Builder
	if len(out) == 0 {
		out = spk
	}
	end, open := c.seq(home, rest, next, out, &rb)
	c.passage(home, to, rb.String())
	return end, open && reached
}

// ifMacro writes branch i's macro, of condition cond, "" for the else.
func (c *conv) ifMacro(home string, i int, cond string, b *strings.Builder) {
	if cond == "" {
		b.WriteString("<<else>>\n")
		return
	}
	x, read, ok := c.jsExpr(bitAnd(cond), home)
	if ok {
		if _, err := ParseCond(x); err != nil {
			ok = false
		}
	}
	if ok {
		c.typeofRead(read)
	}
	if !ok {
		c.skipped["conditions it can't read, taken as false"]++
		x = "false"
	}
	if i == 0 {
		fmt.Fprintf(b, "<<if %s>>\n", x)
	} else {
		fmt.Fprintf(b, "<<elseif %s>>\n", x)
	}
}

// delayOf is a delay's js, in milliseconds, as a delay link's text.
func delayOf(js string) (string, bool) {
	ms, err := strconv.ParseFloat(strings.TrimSpace(js), 64)
	if err != nil || ms < 0 {
		return "", false
	}
	sec := max(int64(ms/1000+0.5), 1)
	return fmt.Sprintf("delay %ds", min(sec, 30*24*3600)), true
}

// storyVar is a story variable in the JavaScript.
var storyVar = regexp.MustCompile(`gameData\.story\.([A-Za-z_][A-Za-z0-9_]*)`)

// statements converts a void's JavaScript to <<set>> macros, counting
// those it can't.
func (c *conv) statements(home, js string) []string {
	var out []string
	for _, st := range c.voidStatements(home, js) {
		switch {
		case st.used:
			c.used++
		case strings.HasPrefix(st.kind, "comparisons"): // nothing to do, in the app either
			c.notes[st.kind]++
		case st.kind != "":
			c.skipped[st.kind]++
		default:
			out = append(out, "<<set "+st.set+">>")
		}
	}
	return out
}

// wpStatement is a statement of a void's JavaScript, as statements reads
// it: setOf's <<set>> argument, or the kind it is that can't be one, and
// whether it is then the checkpoints' array assigned (usedArray).
type wpStatement struct {
	set, kind string
	used      bool
}

// voidStatements is js's statements in waypoint passage home, read once for each.
func (c *conv) voidStatements(home, js string) []wpStatement {
	key := home + "\x00" + js
	if sts, ok := c.stmts[key]; ok {
		return sts
	}
	var sts []wpStatement
	for _, st := range splitJS(js) {
		st = strings.TrimSpace(st)
		if st == "" {
			continue
		}
		set, kind := c.setOf(st, home)
		sts = append(sts, wpStatement{set, kind, kind != "" && c.usedArray(st)})
	}
	if c.stmts == nil {
		c.stmts = map[string][]wpStatement{}
	}
	c.stmts[key] = sts
	return sts
}

// incDec is V++, V--, ++V or --V.
var incDec = regexp.MustCompile(`^(?:(\+\+|--)\s*gameData\.story\.(\w+)|gameData\.story\.(\w+)\s*(\+\+|--))$`)

// compare is a comparison of a story variable, standing as a statement.
var bareCompare = regexp.MustCompile(`^gameData\.story\.\w+\s*(?:===?|!==?|[<>]=?)[^=]`)

// assign is V = …, V += … and the like.
var assign = regexp.MustCompile(`^gameData\.story\.(\w+)\s*([-+*/]?=)([^=][\s\S]*)$`)

// setOf is statement st as <<set>>'s argument, or the kind of statement
// it is that can't be.
func (c *conv) setOf(st, home string) (string, string) {
	if m := incDec.FindStringSubmatch(st); m != nil {
		name, op := m[2]+m[3], m[1]+m[4]
		return fmt.Sprintf("$%s %c= 1", name, op[0]), ""
	}
	m := assign.FindStringSubmatch(st)
	if m == nil && bareCompare.MatchString(st) {
		return "", "comparisons standing as statements, which change nothing"
	}
	if m == nil {
		return "", "statements it can't run"
	}
	if v := strings.TrimSpace(m[3]); strings.HasPrefix(v, "[") {
		return "", "array assignments, as arrays aren't supported"
	}
	x, read, ok := c.jsExpr(m[3], home)
	set := fmt.Sprintf("$%s %s %s", m[1], m[2], x)
	if ok {
		if _, err := ParseSet(set); err != nil {
			ok = false
		}
	}
	if !ok {
		return "", "assignments of an expression it can't read"
	}
	c.typeofRead(read)
	return set, ""
}

// splitJS splits JavaScript at ";" outside strings.
func splitJS(js string) []string {
	var out []string
	start := 0
	var quote byte
	for i := 0; i < len(js); i++ {
		switch c := js[i]; {
		case quote != 0 && c == '\\':
			i++
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == ';':
			out = append(out, js[start:i])
			start = i + 1
		}
	}
	return append(out, js[start:])
}

// jsOps are the JavaScript operators an expression may have, longest
// first.
var jsOps = []string{"===", "!==", "==", "!=", ">=", "<=", "&&", "||", ">", "<", "!", "+", "-", "*", "/", "%", "(", ")", ","}

// jsExpr is JavaScript expression js as the engine writes it: story
// variables as $name, engine.visited() as visited("home"),
// engine.visited("W") as visited of waypoint W's passage; false if it
// has anything else. engine.either(…) is either(…).
// A typeof test against "undefined" reads as whether the variable is
// set, where setOnly says it can; read lists those variables, noted by
// the caller with typeofRead once the whole is read.
func (c *conv) jsExpr(js, home string) (x string, read []string, ok bool) {
	names, setOnly := c.names, c.setOnly
	var out []string
	s := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(js), ";"))
	for s != "" {
		switch c := s[0]; {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			s = s[1:]
			continue
		case c == '"' || c == '\'':
			v, rest, ok := jsString(s)
			if !ok {
				return "", nil, false
			}
			q, ok := quoted(v)
			if !ok {
				return "", nil, false
			}
			out, s = append(out, q), rest
			continue
		case c >= '0' && c <= '9' || c == '.':
			j := 0
			for j < len(s) && (s[j] >= '0' && s[j] <= '9' || s[j] == '.') {
				j++
			}
			out, s = append(out, s[:j]), s[j:]
			continue
		case isWordByte(c):
			j := 0
			for j < len(s) && (isWordByte(s[j]) || s[j] == '.') {
				j++
			}
			word := s[:j]
			s = s[j:]
			switch {
			case word == "true" || word == "false" || word == "null":
				out = append(out, word)
			case word == "typeof":
				m := typeofUnset.FindStringSubmatch(s)
				if m == nil || !setOnly[m[1]] {
					return "", nil, false
				}
				read = append(read, m[1])
				op := "=="
				if strings.HasPrefix(m[2], "!") {
					op = "!="
				}
				out, s = append(out, "$"+m[1], op, "0"), s[len(m[0]):]
			case word == "engine.visited":
				r := strings.TrimLeft(s, " \t")
				if !strings.HasPrefix(r, "(") {
					return "", nil, false
				}
				r = strings.TrimLeft(r[1:], " \t")
				target := home
				if w, after, ok := jsString(r); ok { // a waypoint's name
					if target = names[w]; target == "" {
						target = safeName(w) // not a waypoint: it reads 0, and the checker reports it
					}
					r = strings.TrimLeft(after, " \t")
				}
				if !strings.HasPrefix(r, ")") || strings.ContainsAny(target, `"\`) {
					return "", nil, false
				}
				out, s = append(out, fmt.Sprintf("visited(%q)", target)), r[1:]
			case word == "engine.either" && strings.HasPrefix(strings.TrimLeft(s, " \t"), "("):
				out = append(out, "either")
			default:
				m := storyVar.FindStringSubmatch(word)
				if m == nil || !strings.HasPrefix(word, m[0]) {
					return "", nil, false
				}
				switch rest := word[len(m[0]):]; {
				case rest == "":
					out = append(out, "$"+m[1])
				case (rest == ".toLowerCase" || rest == ".toUpperCase") && strings.HasPrefix(strings.TrimLeft(s, " \t"), "()"):
					out, s = append(out, "$"+m[1]+rest+"()"), strings.TrimLeft(s, " \t")[2:]
				default:
					return "", nil, false
				}
			}
			continue
		}
		found := false
		for _, op := range jsOps {
			if strings.HasPrefix(s, op) {
				out, s, found = append(out, op), s[len(op):], true
				break
			}
		}
		if !found {
			return "", nil, false
		}
	}
	if len(out) == 0 {
		return "", nil, false
	}
	return strings.Join(out, " "), read, true
}

// typeofUnset is the rest of a test of whether a story variable is
// undefined after typeof: its name, and the operator.
var typeofUnset = regexp.MustCompile(`^\s*gameData\.story\.(\w+)\s*(===?|!==?)\s*(?:"undefined"|'undefined')`)

// setsOnly is, for each story variable void js writes, whether every
// value it gives it reads as set: a string that is neither blank nor a
// number that is 0, as "0" equals 0 here, a number that isn't 0, or
// true, as JavaScript's typeof can then tell whether it was ever given
// one by the variable's value alone. A variable written any other way,
// as by a statement it can't run, may be given anything.
func setsOnly(js string) map[string]bool {
	out := map[string]bool{}
	give := func(v string, ok bool) {
		if _, seen := out[v]; !seen || !ok {
			out[v] = ok
		}
	}
	for _, st := range splitJS(js) {
		st = strings.TrimSpace(st)
		top, ok := "", false // the variable the statement as a whole assigns, and whether it reads as set
		if m := incDec.FindStringSubmatch(st); m != nil {
			top = m[2] + m[3]
		} else if m := assign.FindStringSubmatch(st); m != nil {
			top = m[1]
			if v := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(m[3]), ";")); m[2] == "=" {
				if t, rest, isStr := jsString(v); isStr {
					f, err := strconv.ParseFloat(strings.TrimSpace(t), 64)
					ok = strings.TrimSpace(t) != "" && (err != nil || f != 0) && strings.TrimSpace(rest) == ""
				} else if f, err := strconv.ParseFloat(v, 64); err == nil {
					ok = f != 0
				} else {
					ok = v == "true"
				}
			}
		}
		for i, v := range jsWrites(st) {
			if i == 0 && v == top {
				give(v, ok)
				continue
			}
			give(v, false)
		}
	}
	return out
}

// storyWrite is a write of a story variable in JavaScript: an
// assignment of any kind, ++, -- or delete.
var storyWrite = regexp.MustCompile(`(?:\+\+|--|\bdelete)\s*gameData\.story\.(\w+)|gameData\.story\.(\w+)\s*(?:\+\+|--|(?:\*\*|<<|>>>?|&&|\|\||\?\?|[-+*/%&|^])?=(?:[^=]|$))`)

// jsWrites is the story variables js writes, in order, as often as it
// does.
func jsWrites(js string) []string {
	var out []string
	for _, m := range storyWrite.FindAllStringSubmatch(js, -1) {
		out = append(out, m[1]+m[2])
	}
	return out
}

// bitAnd is condition js with each single & between two tests, a
// comparison or a negation, which JavaScript reads as a whole number
// that is true where both are, as &&; js itself if it has another.
func bitAnd(js string) string {
	var parts []string // js split at its && and || and & outside strings and brackets
	var b strings.Builder
	quote := ""
	depth, single := 0, false
	for k := 0; k < len(js); k++ {
		ch, rest := js[k:k+1], js[k:]
		switch {
		case quote != "":
			if ch == `\` && len(rest) > 1 {
				b.WriteString(ch)
				k++
				ch = js[k : k+1]
			} else if ch == quote {
				quote = ""
			}
		case ch == `"` || ch == "\x27":
			quote = ch
		case ch == "(":
			depth++
		case ch == ")":
			depth--
		case depth == 0 && (strings.HasPrefix(rest, "&&") || strings.HasPrefix(rest, "||")):
			parts = append(parts, b.String())
			b.Reset()
			b.WriteString("\x00" + rest[:2])
			k++
			continue
		case depth == 0 && ch == "&":
			parts = append(parts, b.String())
			b.Reset()
			b.WriteString("\x00&&")
			single = true
			continue
		case ch == "&" || ch == "|" && !strings.HasPrefix(rest, "||") && !strings.HasSuffix(js[:k], "|"):
			return js
		}
		b.WriteString(ch)
	}
	parts = append(parts, b.String())
	if !single {
		return js
	}
	var out strings.Builder
	for _, p := range parts {
		t := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(p, "\x00&&"), "\x00||"))
		if !strings.HasPrefix(t, "!") && !jsCompare.MatchString(t) {
			return js
		}
		out.WriteString(strings.ReplaceAll(p, "\x00", " "))
	}
	return out.String()
}

// jsCompare is a comparison of a story variable with a value.
var jsCompare = regexp.MustCompile(`^gameData\.story\.\w+\s*(?:===?|!==?|[<>]=?)\s*(?:"[^"]*"|\x27[^\x27]*\x27|-?[0-9.]+|true|false)$`)

// typeofRead notes read, the variables whose typeof a condition or an
// assignment read as whether they are set (jsExpr).
func (c *conv) typeofRead(read []string) {
	for _, v := range read {
		c.unsetRead[v] = true
	}
}

// quoted is v as a string in an engine expression, if it can be one.
func quoted(v string) (string, bool) {
	if strings.Contains(v, ">>") || noControls(v) != v {
		return "", false
	}
	switch {
	case !strings.Contains(v, `"`):
		return `"` + v + `"`, true
	case !strings.Contains(v, "'"):
		return "'" + v + "'", true
	}
	return "", false
}

// jsString reads the JavaScript string literal s starts with: its value,
// and what follows it.
func jsString(s string) (string, string, bool) {
	if s == "" || s[0] != '"' && s[0] != '\'' {
		return "", "", false
	}
	q := s[0]
	var b strings.Builder
	for i := 1; i < len(s); {
		c := s[i]
		switch {
		case c == q:
			return b.String(), s[i+1:], true
		case c != '\\':
			b.WriteByte(c)
			i++
			continue
		}
		if i+1 >= len(s) {
			return "", "", false
		}
		i += 2
		switch e := s[i-1]; e {
		case 'n':
			b.WriteByte('\n')
		case 't':
			b.WriteByte('\t')
		case 'r', 'b', 'f', 'v', '0':
		case '\n':
		case 'x':
			if i+2 > len(s) {
				return "", "", false
			}
			n, err := strconv.ParseUint(s[i:i+2], 16, 8)
			if err != nil {
				return "", "", false
			}
			b.WriteRune(rune(n))
			i += 2
		case 'u':
			var r rune
			if strings.HasPrefix(s[i:], "{") {
				j := strings.IndexByte(s[i:], '}')
				if j < 0 {
					return "", "", false
				}
				n, err := strconv.ParseUint(s[i+1:i+j], 16, 32)
				if err != nil {
					return "", "", false
				}
				r, i = rune(n), i+j+1
			} else {
				if i+4 > len(s) {
					return "", "", false
				}
				n, err := strconv.ParseUint(s[i:i+4], 16, 16)
				if err != nil {
					return "", "", false
				}
				r, i = rune(n), i+4
				if utf16Surrogate(r) && strings.HasPrefix(s[i:], `\u`) && i+6 <= len(s) {
					if lo, err := strconv.ParseUint(s[i+2:i+6], 16, 16); err == nil && lo >= 0xdc00 && lo < 0xe000 {
						r, i = 0x10000+(r-0xd800)<<10+(rune(lo)-0xdc00), i+6
					}
				}
			}
			if !utf8.ValidRune(r) {
				r = utf8.RuneError
			}
			b.WriteRune(r)
		default:
			b.WriteByte(e)
		}
	}
	return "", "", false
}

// utf16Surrogate reports whether r is a UTF-16 pair's first half.
func utf16Surrogate(r rune) bool { return r >= 0xd800 && r < 0xdc00 }

// seg is a part of a text line: text, or a story variable shown.
type seg struct {
	text string
	v    string // the variable's name, if it is one
}

// jsText is a text entry's js, a string or strings and story variables
// joined with +, as lines of segments.
func jsText(js string) ([][]seg, bool) {
	s := strings.TrimSpace(js)
	var segs []seg
	for want := true; ; want = !want {
		s = strings.TrimLeft(s, " \t\r\n")
		if !want {
			if s == "" || s == ";" {
				break
			}
			if s[0] != '+' {
				return nil, false
			}
			s = s[1:]
			continue
		}
		if s != "" && (s[0] == '"' || s[0] == '\'') {
			v, rest, ok := jsString(s)
			if !ok {
				return nil, false
			}
			segs, s = append(segs, seg{text: v}), rest
			continue
		}
		m := storyVar.FindStringSubmatchIndex(s)
		if m == nil || m[0] != 0 {
			return nil, false
		}
		segs, s = append(segs, seg{v: s[m[2]:m[3]]}), s[m[1]:]
	}
	lines := [][]seg{nil}
	for _, sg := range segs {
		if sg.v != "" {
			lines[len(lines)-1] = append(lines[len(lines)-1], sg)
			continue
		}
		for i, part := range strings.Split(sg.text, "\n") {
			if i > 0 {
				lines = append(lines, nil)
			}
			if part != "" {
				lines[len(lines)-1] = append(lines[len(lines)-1], seg{text: part})
			}
		}
	}
	return slices.DeleteFunc(lines, func(l []seg) bool {
		return !slices.ContainsFunc(l, func(sg seg) bool { return sg.v != "" || strings.TrimSpace(sg.text) != "" })
	}), true
}

// italic is the <i> tag, shown as italics. A <b> is shown in bold, and
// any other tag left out, as the app's text shows it (noTags).
var italic = regexp.MustCompile(`(?i)</?i>`)

// line is a text line as Twee, styled for its speaker: none plain,
// "system" in italics, any other after their name in bold. Where
// the speaker isn't known till it is played, an <<if>> on the speaker
// variable picks the style.
func (c *conv) line(t *wpText, i int, spk spkSet) string {
	spk = spk.ids()
	plain := t.plain[i] // as styled has it for no speaker, and after a name
	if len(spk) == 1 && spk[""] {
		return plain
	}
	styles := map[string]string{} // by speaker
	for id := range spk {
		switch {
		case c.faces != nil:
			styles[id] = c.voiced(id, t.lines[i])
			continue
		}
		switch id {
		case "":
			styles[id] = plain
		case "system":
			if t.system[i] == "" {
				t.system[i] = c.styled(id, t.lines[i])
			}
			styles[id] = t.system[i]
		default:
			styles[id] = c.named(id) + plain
		}
	}
	var ids []string
	for _, id := range slices.Sorted(maps.Keys(styles)) {
		if styles[id] != plain {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return plain
	}
	if len(ids) == len(spk) && len(ids) == 1 {
		return styles[ids[0]]
	}
	var b strings.Builder
	for i, id := range ids {
		if i > 0 {
			b.WriteString("<<else")
		} else {
			b.WriteString("<<")
		}
		fmt.Fprintf(&b, "if $%s is %d>>%s", c.spkVar, slices.Index(c.speakers, id)+1, styles[id])
	}
	b.WriteString("<<else>>" + plain + "<<endif>>")
	return b.String()
}

// styled is line l as Twee for speaker id.
func (c *conv) styled(id string, l []seg) string {
	switch id {
	case "":
		return encode(l, "_")
	case "system":
		var flat strings.Builder
		for _, sg := range l {
			if sg.v != "" {
				flat.WriteString("x")
			}
			flat.WriteString(sg.text)
		}
		t := encode(l, "")
		if Bracketed(strings.TrimSpace(italic.ReplaceAllString(flat.String(), ""))) {
			return t
		}
		return "_" + t + "_"
	}
	return c.named(id) + encode(l, "_")
}

// named is what styled puts before a line of speaker id: their name, in
// bold. It is worked out once for each.
func (c *conv) named(id string) string {
	if s, ok := c.nameTags[id]; ok {
		return s
	}
	name := c.display[id]
	if name == "" {
		r, n := utf8.DecodeRuneInString(id)
		name = string(unicode.ToUpper(r)) + id[n:]
	}
	s := "**" + encode([]seg{{text: name}}, "") + ":** "
	if c.nameTags == nil {
		c.nameTags = map[string]string{}
	}
	c.nameTags[id] = s
	return s
}

// encode is l as Twee text shown as written, with <i> as mark, "_" for
// italics, or left out where mark is "". Text with anything Twee reads
// is put between verbatimMarks.
func encode(l []seg, mark string) string {
	var b strings.Builder
	for i, sg := range l {
		if sg.v != "" {
			fmt.Fprintf(&b, "<<print $%s>>", sg.v)
			continue
		}
		t := noControls(sg.text)
		if strings.Contains(t, "<") { // a tag, maybe
			t = noTags(italic.ReplaceAllString(t, mark), true)
		}
		if i == 0 {
			t = strings.TrimLeft(t, " \t")
		}
		if i == len(l)-1 {
			t = strings.TrimRight(t, " \t")
		}
		if needsVerbatim(t) {
			t = verbatimMarks[:1] + t + verbatimMarks[1:]
		}
		b.WriteString(t)
	}
	return b.String()
}

// noControls is t without control characters, tabs aside, which could
// end its line or its verbatim text.
func noControls(t string) string {
	return strings.Map(func(r rune) rune {
		if r != '\t' && (r < ' ' || r == 0x7f) {
			return -1
		}
		return r
	}, t)
}

// needsVerbatim reports whether text has anything Twee would read as
// other than text.
func needsVerbatim(t string) bool {
	return strings.ContainsAny(t, "<>[]$|") || strings.HasPrefix(t, "::") ||
		strings.HasPrefix(strings.TrimLeft(t, " \t"), "//")
}

// linkText is a choice's text, safe in a <<choice [[…|…]]>>: its <i>
// tags left out, a "]]" or ">>", which would end the link or macro,
// broken by a space, and a "^", which would cut the text short, made a
// lookalike.
func linkText(t string) string {
	t = noTags(italic.ReplaceAllString(noControls(t), ""), false)
	t = strings.ReplaceAll(t, "^", "\u02c6")
	for _, s := range []string{"]]", ">>", "[[", "<<"} {
		t = strings.ReplaceAll(t, s, s[:1]+" "+s[1:])
	}
	return strings.Join(strings.Fields(t), " ")
}
