package story

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
	"time"
)

// graph builds a node-graph document for a test: nodes, then
// connections, each written as the format writes it, the node a
// connection leaves as its "input".
type graph struct {
	nodes, conns []string
	colors       int
}

// node adds a node of kind (its element name) with id and the children
// given, as XML.
func (g *graph) node(kind string, id int, children ...string) {
	g.nodes = append(g.nodes, fmt.Sprintf(`<%s x="0" y="0" id="%d" color="0" title="Text">%s<connections><inputs/><outputs/></connections></%s>`,
		kind, id, strings.Join(children, ""), kind))
}

// wait adds a wait node of secs.
func (g *graph) wait(id int, secs string) {
	g.nodes = append(g.nodes, fmt.Sprintf(`<waitNode x="0" y="0" delay="%s" id="%d" color="0" title="Text"><text value=""/><connections/></waitNode>`, secs, id))
}

// link joins node from's output socket to node to.
func (g *graph) link(from, socket, to int) {
	g.conns = append(g.conns, fmt.Sprintf(`<connection inputID="%d" inputSocket="%d" outputID="%d" outputSocket="0" />`, from, socket, to))
}

// gtext is a text child.
func gtext(v string, attrs ...string) string {
	return fmt.Sprintf(`<text value="%s" %s/>`, v, strings.Join(attrs, " "))
}

// varOf is a variable and its operator.
func varOf(name, value, op string) string {
	return fmt.Sprintf(`<variable value="%s" name="%s"/><operator value="%s"/>`, value, name, op)
}

func (g *graph) String() string {
	colors := ""
	for i := range max(g.colors, 10) {
		colors += fmt.Sprintf(`<color index="%d" value="#FF00FF00"/>`, i)
	}
	return `<?xml version="1.0" encoding="utf-8"?><narrative><settings><nodeTextColors>` +
		`<color Name="Start" index="7"/><color Name="Narative" index="7"/></nodeTextColors><mapColors>` + colors +
		`</mapColors></settings><nodes>` + strings.Join(g.nodes, "\n") + `</nodes><connections>` +
		strings.Join(g.conns, "\n") + `</connections></narrative>`
}

func parseGraph(t *testing.T, g *graph, opt NGEOptions, adds ...string) *Story {
	t.Helper()
	var rs []io.Reader
	for _, a := range adds {
		rs = append(rs, strings.NewReader(a))
	}
	s, err := ParseNGE(strings.NewReader(g.String()), opt, "Alice", rs...)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// gwalk plays s from Start, taking answer i at each question in turn,
// till an ending: its lines, and the passage it ends at.
func gwalk(t *testing.T, s *Story, v Vars, answers ...int) ([]string, string) {
	t.Helper()
	var lines []string
	name := s.Start
	for range 100 {
		r, err := s.Render(s.Passages[name], v, Visits{})
		if err != nil {
			t.Fatal(err)
		}
		lines = append(lines, r.Lines...)
		switch {
		case len(r.Choices) > 0:
			if len(answers) == 0 {
				return lines, name
			}
			name, answers = r.Choices[answers[0]].Target, answers[1:]
		case r.Next != "":
			name = r.Next
		default:
			return lines, name
		}
	}
	t.Fatal("no ending")
	return nil, ""
}

// TestGraphLines: a node's texts are its lines, an empty one none, one
// of another colour than its kind's in a tag of its colour; text Twee
// would read otherwise is shown as written; a bare & is text; a node
// with no way on ends the story. The narrative kind may be spelt with
// one r, as the format spells it.
func TestGraphLines(t *testing.T) {
	var g graph
	g.node("startNode", 0)
	g.node("narativeNode", 5, gtext("Alice here."), gtext(""), gtext("Bob, quick!", `color="0"`), gtext("Same colour.", `color="7"`),
		gtext("Out of range.", `color="11"`), gtext("Cost: $5 [[now]] & then", `delay="12"`))
	g.node("endNode", 9)
	g.node("variableNode", 20, varOf("lost", "1", "="))
	g.link(0, 0, 5)
	g.link(5, 0, 9)
	g.link(20, 0, 9)
	s := parseGraph(t, &g, NGEOptions{})
	if !slices.Contains(s.Notes, "left out: 1 nodes no path from the start reaches") {
		t.Errorf("notes %q", s.Notes)
	}
	lines, end := gwalk(t, s, Vars{})
	want := []string{"Alice here.", "**Bob, quick!**", "Same colour.", "Out of range.", "Cost: $5 [[now]] & then"}
	if !slices.Equal(lines, want) || end != "n9" {
		t.Errorf("lines %q, ending %q", lines, end)
	}
	if ps := CheckEach(s); len(ps) != 0 || len(s.Endings()) != 1 {
		t.Errorf("check %q, endings %v", ps, s.Endings())
	}
}

// TestGraphWait: a wait is a delay of its seconds, rounded up, at least
// a second, and its own line, if any, is its busy line. One with two
// ways on takes one at random.
func TestGraphWait(t *testing.T) {
	for _, c := range []struct {
		secs string
		want time.Duration
	}{{"0.75", time.Second}, {"0.1", time.Second}, {"0", time.Second}, {"45", 45 * time.Second}, {"45.2", 46 * time.Second}, {"90.5", 91 * time.Second}} {
		var g graph
		g.node("startNode", 0)
		g.node("narrativeNode", 1, gtext("Wait for me."))
		g.wait(2, c.secs)
		g.node("narrativeNode", 3, gtext("Back."))
		g.link(0, 0, 1)
		g.link(1, 0, 2)
		g.link(2, 0, 3)
		s := parseGraph(t, &g, NGEOptions{})
		if r := render(t, s, "n1", Vars{}); r.Delay != c.want || r.Next != "n3" || r.OwnBusy {
			t.Errorf("%s: delay %v to %q", c.secs, r.Delay, r.Next)
		}
	}
	var g graph
	g.node("startNode", 0)
	g.nodes = append(g.nodes, `<waitNode delay="3" id="2"><text value="Bob is out."/></waitNode>`)
	g.node("narrativeNode", 3, gtext("Back."))
	g.link(0, 0, 2)
	g.link(2, 0, 3)
	s := parseGraph(t, &g, NGEOptions{})
	if r := render(t, s, "Start", Vars{}); !r.OwnBusy || !slices.Equal(r.Lines, []string{"[Bob is out.]"}) {
		t.Errorf("own busy line: %+v", r)
	}
	g = graph{}
	g.node("startNode", 0)
	g.wait(1, "3")
	g.node("narrativeNode", 2, gtext("Heads."))
	g.node("narrativeNode", 3, gtext("Tails."))
	g.link(0, 0, 1)
	g.link(1, 0, 2)
	g.link(1, 1, 3)
	s = parseGraph(t, &g, NGEOptions{})
	seen := map[string]bool{}
	for range 200 {
		r := render(t, s, "Start", Vars{})
		if r.Delay != 3*time.Second {
			t.Fatalf("delay %v", r.Delay)
		}
		seen[r.Next] = true
	}
	if !seen["n2"] || !seen["n3"] || len(seen) != 2 {
		t.Errorf("after the wait: %v", seen)
	}
}

// TestGraphQuestion: a question's text is a line, then a choice for each
// answer, the first answer going by socket 0; both may go to one node.
func TestGraphQuestion(t *testing.T) {
	var g graph
	g.node("startNode", 0)
	g.node("questionNode", 1, gtext("Left or right?"), `<answer1 value="Left"/>`, `<answer2 value="Right"/>`)
	g.node("narrativeNode", 2, gtext("Left it is."))
	g.node("narrativeNode", 3, gtext("Right it is."))
	g.node("questionNode", 4, gtext("Sure?"), `<answer1 value="Yes"/>`, `<answer2 value="Yes, sure"/>`)
	g.link(0, 0, 1)
	g.link(1, 0, 2)
	g.link(1, 1, 3)
	g.link(2, 0, 4)
	g.link(3, 0, 4)
	g.link(4, 0, 2)
	g.link(4, 1, 2)
	s := parseGraph(t, &g, NGEOptions{})
	r := render(t, s, "n1", Vars{})
	if !slices.Equal(r.Lines, []string{"Left or right?"}) || len(r.Choices) != 2 || r.Choices[0].Target != "n2" || r.Choices[1].Target != "n3" ||
		r.Choices[0].Text != "Left" || r.Choices[1].Text != "Right" {
		t.Errorf("question %+v", r)
	}
	if r := render(t, s, "n4", Vars{}); len(r.Choices) != 2 || r.Choices[0].Target != "n2" || r.Choices[1].Target != "n2" {
		t.Errorf("two answers to one node: %+v", r.Choices)
	}
}

// TestGraphConditions: a condition goes by socket 1 when true, by
// socket 0 when false, for each operator; an unknown operator is false.
// A variable node's "=" sets, "<" takes away, and any other operator
// adds, as the app's engine does.
func TestGraphConditions(t *testing.T) {
	for _, c := range []struct {
		set, setOp, op, value string
		want                  bool
	}{
		{"2", "=", "=", "2", true}, {"2", "=", "=", "3", false},
		{"2", "=", "!=", "3", true}, {"2", "=", "!=", "2", false},
		{"2", "=", "<", "3", true}, {"2", "=", "<", "2", false},
		{"2", "=", "<=", "2", true}, {"2", "=", "<=", "1", false},
		{"2", "=", ">", "1", true}, {"2", "=", ">", "2", false},
		{"2", "=", ">=", "2", true}, {"2", "=", ">=", "3", false},
		{"2", "=", "~", "2", false},
		{"1", "<", "=", "-1", true}, // takes away
		{"3", "!=", "=", "3", true}, // adds
		{"4", "+", ">=", "4", true}, // adds
		{"1", "<=", "=", "1", true}, // adds
	} {
		var g graph
		g.node("startNode", 0)
		esc := strings.NewReplacer("<", "&lt;", ">", "&gt;")
		g.node("variableNode", 1, gtext("an editor's note"), varOf("score", c.set, esc.Replace(c.setOp)))
		g.node("conditionNode", 2, varOf("score", c.value, esc.Replace(c.op)))
		g.node("narrativeNode", 3, gtext("False."))
		g.node("narrativeNode", 4, gtext("True."))
		g.link(0, 0, 1)
		g.link(1, 0, 2)
		g.link(2, 0, 3)
		g.link(2, 1, 4)
		s := parseGraph(t, &g, NGEOptions{})
		want := "n3"
		if c.want {
			want = "n4"
		}
		if _, end := gwalk(t, s, Vars{}); end != want {
			t.Errorf("%s %s then %s %s: %q", c.setOp, c.set, c.op, c.value, end)
		}
		wantCheck := 0
		if c.op == "~" {
			wantCheck = 1
		}
		if !slices.Contains(s.Notes, "left out: 1 editor notes on variable and condition nodes") || len(CheckEach(s)) != wantCheck {
			t.Errorf("notes %q, check %q", s.Notes, CheckEach(s))
		}
	}
}

// TestGraphRandom: a node with two ways on takes one at random.
func TestGraphRandom(t *testing.T) {
	var g graph
	g.node("startNode", 0)
	g.node("narrativeNode", 1, gtext("Coin toss."))
	g.node("narrativeNode", 2, gtext("Heads."))
	g.node("narrativeNode", 3, gtext("Tails."))
	g.link(0, 0, 1)
	g.link(1, 0, 2)
	g.link(1, 1, 3)
	s := parseGraph(t, &g, NGEOptions{})
	seen := map[string]bool{}
	for range 200 {
		_, end := gwalk(t, s, Vars{})
		seen[end] = true
	}
	if !seen["n2"] || !seen["n3"] || len(seen) != 2 {
		t.Errorf("endings %v", seen)
	}
}

// sheet is a spreadsheet XML table of rows of cells.
func sheet(rows ...[]string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0"?><Workbook xmlns="urn:schemas-microsoft-com:office:spreadsheet" xmlns:ss="urn:schemas-microsoft-com:office:spreadsheet"><Worksheet ss:Name="A"><Table>`)
	for _, r := range rows {
		b.WriteString("<Row>")
		for _, c := range r {
			fmt.Fprintf(&b, `<Cell><Data ss:Type="String">%s</Data></Cell>`, c)
		}
		b.WriteString("</Row>")
	}
	b.WriteString("</Table></Worksheet></Workbook>")
	return b.String()
}

// defaultsGraph is a story with default lines: a start node's, an end's
// by a variable, and a wait's; a question's reminder; and two
// checkpoints.
func defaultsGraph() *graph {
	var g graph
	g.node("startNode", 0)
	g.node("defaultTextNode", 100)
	g.node("defaultNotificationNode", 200)
	g.node("narrativeNode", 101, gtext("Signal found.", `color="9"`)) // start's
	g.node("conditionNode", 102, varOf("won", "1", "="))              // end's
	g.node("narrativeNode", 103, gtext("Alice is safe."))
	g.node("narrativeNode", 104, gtext("Signal lost."))
	g.node("narrativeNode", 105, gtext("[Alice is busy]")) // wait's
	g.node("narrativeNode", 201, gtext("Alice needs you."), gtext("Alice needs you."))
	g.node("narrativeNode", 202, gtext("Come back, Bob.", `delay="3600"`), gtext("", `delay="2"`), gtext("Bob? Alice again.", `delay="86400"`))
	g.node("narrativeNode", 203, gtext("Alice is typing."))
	g.link(100, 0, 101)
	g.link(100, 1, 102)
	g.link(102, 1, 103)
	g.link(102, 0, 104)
	g.link(100, 5, 105)
	g.link(200, 4, 201)
	g.link(200, 1, 202)
	g.link(200, 5, 203)
	g.node("checkpointNode", 10, gtext(""))
	g.node("questionNode", 11, gtext("Help?"), `<answer1 value="Yes"/>`, `<answer2 value="No"/>`)
	g.node("variableNode", 12, varOf("won", "1", "="))
	g.wait(13, "5")
	g.node("checkpointNode", 14, gtext(""))
	g.node("narrativeNode", 15, gtext("Phew."))
	g.node("endNode", 16)
	g.node("endNode", 17)
	g.link(0, 0, 10)
	g.link(10, 0, 11)
	g.link(11, 0, 12)
	g.link(12, 0, 13)
	g.link(13, 0, 14)
	g.link(14, 0, 15)
	g.link(15, 0, 16)
	g.link(11, 1, 17)
	return &g
}

// TestGraphDefaults: a default node's socket s gives the lines of the
// node kind s+1: the start's lines play before the story, the end's,
// with their conditions, at each ending, and the wait's are StoryBusy,
// posted at every wait; a question's default notification is
// StoryWaiting, and an ending's are StoryAfterEnd. Their nodes are no
// passages, nor unreachable.
func TestGraphDefaults(t *testing.T) {
	s := parseGraph(t, defaultsGraph(), NGEOptions{})
	lines, end := gwalk(t, s, Vars{}, 0)
	want := []string{"**Signal found.**", "Help?", "Phew.", "Alice is safe."}
	if !slices.Equal(lines, want) || end != "n16" {
		t.Errorf("won: %q at %q", lines, end)
	}
	lines, end = gwalk(t, s, Vars{}, 1)
	if want := []string{"**Signal found.**", "Help?", "Signal lost."}; !slices.Equal(lines, want) || end != "n17" {
		t.Errorf("lost: %q at %q", lines, end)
	}
	if r := render(t, s, "StoryBusy", Vars{}); !slices.Equal(r.Lines, []string{"[Alice is busy]"}) || !s.BusyAlways {
		t.Errorf("busy %q, every delay %v", r.Lines, s.BusyAlways)
	}
	if r := render(t, s, "StoryWaiting", Vars{}); !slices.Equal(r.Lines, []string{"Alice needs you."}) {
		t.Errorf("waiting %q", r.Lines)
	}
	for _, n := range []string{"n101", "n102", "n105", "n201"} {
		if s.Passages[n] != nil {
			t.Errorf("default line node %s is a passage", n)
		}
	}
	if ps := CheckEach(s); len(ps) != 0 || len(s.Endings()) != 2 {
		t.Errorf("check %q, endings %v", ps, s.Endings())
	}
	// The ending's default notifications are StoryAfterEnd: each text after
	// its delay, counted in half-seconds, and those before it added up.
	if len(s.AfterEnd) != 2 || s.AfterEnd[0].After != 30*time.Minute || s.AfterEnd[1].After != 30*time.Minute+time.Second+12*time.Hour {
		t.Fatalf("after the end %+v", s.AfterEnd)
	}
	for i, want := range []string{"Come back, Bob.", "Bob? Alice again."} {
		if r, err := s.Render(s.AfterEnd[i].Passage, Vars{}, nil); err != nil || !slices.Equal(r.Lines, []string{want}) {
			t.Errorf("after the end %d: %q %v", i, r.Lines, err)
		}
	}
	if !slices.Contains(s.Notes, "left out: 1 default notifications of a kind other than a question or an ending, as chat posts no reminder but theirs") ||
		!slices.Contains(s.Notes, "made StoryAfterEnd, the ending kind's default notifications, 2 posts") {
		t.Errorf("notes %q", s.Notes)
	}
	// A text due with the one before, no delay between, joins its post,
	// and the note counts the posts made.
	g := defaultsGraph()
	g.nodes = slices.DeleteFunc(g.nodes, func(n string) bool { return strings.Contains(n, `id="202"`) })
	g.node("narrativeNode", 202, gtext("Come back, Bob.", `delay="3600"`), gtext("Alice waits.", `delay="0"`), gtext("Bob? Alice again.", `delay="86400"`))
	js := parseGraph(t, g, NGEOptions{})
	if len(js.AfterEnd) != 2 || js.AfterEnd[0].After != 30*time.Minute || js.AfterEnd[1].After != 30*time.Minute+12*time.Hour {
		t.Fatalf("joined, after the end %+v", js.AfterEnd)
	}
	if r, err := js.Render(js.AfterEnd[0].Passage, Vars{}, nil); err != nil || !slices.Equal(r.Lines, []string{"Come back, Bob.", "Alice waits."}) {
		t.Errorf("joined post %q %v", r.Lines, err)
	}
	if !slices.Contains(js.Notes, "made StoryAfterEnd, the ending kind's default notifications, 2 posts") {
		t.Errorf("joined, notes %q", js.Notes)
	}
	g = defaultsGraph() // the busy line shown plain, whatever its colour
	g.nodes = slices.DeleteFunc(g.nodes, func(n string) bool { return strings.Contains(n, `id="105"`) })
	g.node("narrativeNode", 105, gtext("[Alice is busy]", `color="3"`))
	if r := render(t, parseGraph(t, g, NGEOptions{}), "StoryBusy", Vars{}); !slices.Equal(r.Lines, []string{"[Alice is busy]"}) {
		t.Errorf("coloured busy %q", r.Lines)
	}
	g = &graph{} // no defaults: no busy line at every delay
	g.node("startNode", 0)
	g.wait(1, "5")
	g.node("narrativeNode", 2, gtext("Back."))
	g.link(0, 0, 1)
	g.link(1, 0, 2)
	if s := parseGraph(t, g, NGEOptions{}); s.BusyAlways || s.Busy != nil {
		t.Error("a busy line without a wait kind's default")
	}
}

// TestGraphCheckpoints: checkpoints, in the order a walk from the start
// reaches them, are labelled by the strings keys of the one prefix
// ending in most of their ids, the language's table first, then the
// default one; Start by its default lines' first node's; one with no
// label is left out. An add-on's replaces them.
func TestGraphCheckpoints(t *testing.T) {
	lang := sheet([]string{"; a comment", "x"}, []string{"mark_14", "Later"}, []string{"other_10", "Wrong"}, []string{"mark_101", "Beginning"})
	def := sheet([]string{"mark_10", "First"}, []string{"mark_14", "Not this"}, []string{"key"})
	s := parseGraph(t, defaultsGraph(), NGEOptions{Strings: strings.NewReader(lang), Fallback: strings.NewReader(def)})
	want := []Link{{Text: "Beginning", Target: "Start"}, {Text: "First", Target: "n10"}, {Text: "Later", Target: "n14"}}
	if !slices.Equal(s.Checkpoints, want) {
		t.Errorf("checkpoints %+v", s.Checkpoints)
	}
	if !slices.Contains(s.Notes, "made StoryCheckpoints, 2 checkpoints labelled by the strings tables") {
		t.Errorf("notes %q", s.Notes)
	}
	s = parseGraph(t, defaultsGraph(), NGEOptions{Strings: strings.NewReader(sheet([]string{"mark_14", "Later"}))})
	if len(s.Checkpoints) != 2 || !slices.Contains(s.Notes, "left out of StoryCheckpoints: 1 checkpoints with no label") {
		t.Errorf("one of two labelled: %+v %q", s.Checkpoints, s.Notes)
	}
	s = parseGraph(t, defaultsGraph(), NGEOptions{Strings: strings.NewReader(sheet([]string{"mark_14", "Later"}, []string{"other_10", "First"}))})
	if len(s.Checkpoints) != 1 || !slices.Contains(s.Notes, "no StoryCheckpoints, as no one key prefix of the strings tables names most checkpoints' ids") {
		t.Errorf("two prefixes: %+v %q", s.Checkpoints, s.Notes)
	}
	var three graph // three checkpoints: a prefix naming one of them is not enough
	three.node("startNode", 0)
	for id := 1; id <= 3; id++ {
		three.node("checkpointNode", id, gtext(""))
		three.link(id-1, 0, id)
	}
	three.node("endNode", 4)
	three.link(3, 0, 4)
	s = parseGraph(t, &three, NGEOptions{Strings: strings.NewReader(sheet([]string{"mark_2", "Later"}))})
	if len(s.Checkpoints) != 1 || !slices.Contains(s.Notes, "no StoryCheckpoints, as no one key prefix of the strings tables names most checkpoints' ids") {
		t.Errorf("one of three: %+v %q", s.Checkpoints, s.Notes)
	}
	s = parseGraph(t, defaultsGraph(), NGEOptions{Strings: strings.NewReader(lang), Fallback: strings.NewReader(def)},
		":: StoryCheckpoints\n[[Bob's mark|n14]]\n\n:: StoryBusy\n[Bob is busy]\n")
	if len(s.Checkpoints) != 2 || s.Checkpoints[1].Text != "Bob's mark" || !slices.Contains(s.Notes, "made StoryCheckpoints, 2 checkpoints labelled by the strings tables, replaced by the add-on's") {
		t.Errorf("add-on's: %+v %q", s.Checkpoints, s.Notes)
	}
	if r := render(t, s, "StoryBusy", Vars{}); !slices.Equal(r.Lines, []string{"[Bob is busy]"}) {
		t.Errorf("add-on's busy %q", r.Lines)
	}
}

// TestGraphBeats: a text's delay, in half-seconds, of five seconds or
// more is a <<beat>> before its line, an empty text's before the next
// line; a shorter one, or none, is left to the engine's pace.
func TestGraphBeats(t *testing.T) {
	var g graph
	g.node("startNode", 0)
	g.node("narrativeNode", 1, gtext("Alice waits.", `delay="12"`), gtext("Bob is quick.", `delay="9"`), gtext("", `delay="20"`),
		gtext("Bob is back."), gtext("Done.", `delay="2"`))
	g.link(0, 0, 1)
	s := parseGraph(t, &g, NGEOptions{})
	r := render(t, s, "n1", Vars{})
	want := []time.Duration{6 * time.Second, 0, 10 * time.Second, 0}
	if !slices.Equal(r.Lines, []string{"Alice waits.", "Bob is quick.", "Bob is back.", "Done."}) || !slices.Equal(r.Beats, want) {
		t.Errorf("lines %q, beats %v", r.Lines, r.Beats)
	}
	if ps := CheckEach(s); len(ps) != 0 {
		t.Errorf("check %q", ps)
	}
}

// TestGraphShared: nodes played in place that several branches share
// are played in place only so many times in one passage, then linked
// to, so a run of conditions joining again stays small and plays the
// same.
func TestGraphShared(t *testing.T) {
	const n = 40
	var g graph
	g.node("startNode", 0)
	for i := 1; i <= n; i++ {
		g.node("conditionNode", i, varOf("coin", "1", "="))
		g.link(i-1, 0, i)
		if i > 1 {
			g.link(i-1, 1, i)
		}
	}
	g.node("variableNode", n+1, varOf("coin", "1", "="))
	g.node("narrativeNode", n+2, gtext("Bob made it."))
	g.link(n, 0, n+1)
	g.link(n, 1, n+2)
	g.link(n+1, 0, n+2)
	start := time.Now()
	s := parseGraph(t, &g, NGEOptions{})
	size := 0
	for _, p := range s.Passages {
		size += len(p.Body)
	}
	if size > 1<<20 || time.Since(start) > 10*time.Second {
		t.Fatalf("%d bytes of passages in %v", size, time.Since(start))
	}
	if lines, end := gwalk(t, s, Vars{}); !slices.Equal(lines, []string{"Bob made it."}) || end != fmt.Sprintf("n%d", n+2) {
		t.Errorf("lines %q at %q", lines, end)
	}
}

// TestGraphNames: a variable's name is a story variable's, one the
// engine keeps for its own, starting "__", made another.
func TestGraphNames(t *testing.T) {
	var g graph
	g.node("startNode", 0)
	g.node("variableNode", 1, varOf("__flag", "1", "="))
	g.node("variableNode", 2, varOf("9 lives", "2", "="))
	g.node("narrativeNode", 3, gtext("Hi, Bob."))
	g.link(0, 0, 1)
	g.link(1, 0, 2)
	g.link(2, 0, 3)
	s := parseGraph(t, &g, NGEOptions{})
	v := Vars{}
	gwalk(t, s, v)
	if v["v__flag"] != 1.0 || v["v9_lives"] != 2.0 || v["__flag"] != nil {
		t.Errorf("vars %v", v)
	}
}

// TestGraphBad: what isn't a graph is an error.
func TestGraphBad(t *testing.T) {
	for _, src := range []string{"", "<other/>", "<narrative><nodes><textNode/></nodes></narrative>",
		`<narrative><nodes><narativeNode id="1"/></nodes></narrative>`,
		`<narrative><nodes><startNode id="1"/><endNode id="1"/></nodes></narrative>`} {
		if _, err := ParseNGE(strings.NewReader(src), NGEOptions{}, "Alice"); err == nil {
			t.Errorf("%q read", src)
		}
	}
}

// TestReadSheet: a row's first cell is the key and its second the text,
// ss:Index skipping columns; comment rows, rows of one cell and a key's
// second row are left out; references are decoded, and a bare & is
// text.
func TestReadSheet(t *testing.T) {
	src := `<Workbook xmlns="urn:schemas-microsoft-com:office:spreadsheet" xmlns:ss="urn:schemas-microsoft-com:office:spreadsheet"><Table>` +
		`<Row><Cell><Data>greet</Data></Cell><Cell><Data>Hi &amp; bye, Bob & Alice</Data></Cell></Row>` +
		`<Row><Cell><Data>gap</Data></Cell><Cell ss:Index="3"><Data>third</Data></Cell></Row>` +
		`<Row><Cell><Data>skip</Data></Cell><Cell ss:Index="2"><Data>second</Data></Cell></Row>` +
		`<Row><Cell><Data>;section</Data></Cell><Cell><Data>x</Data></Cell></Row>` +
		`<Row><Cell><Data>alone</Data></Cell></Row>` +
		`<Row><Cell><Data>greet</Data></Cell><Cell><Data>again</Data></Cell></Row>` +
		`</Table></Workbook>`
	m, err := ReadSheet(strings.NewReader(src))
	if err != nil || len(m) != 2 || m["greet"] != "Hi & bye, Bob & Alice" || m["skip"] != "second" {
		t.Errorf("%v %q", err, m)
	}
	if _, err := ReadSheet(strings.NewReader("<Workbook/>")); err == nil {
		t.Error("a table with no rows read")
	}
}

func FuzzParseNGE(f *testing.F) {
	f.Add(defaultsGraph().String(), sheet([]string{"mark_10", "First"}))
	f.Add(`<narrative><nodes><startNode id="0"/><waitNode id="1" delay="2"/><narrativeNode id="2"><text value="" delay="20"/><text value="Bob." delay="11"/></narrativeNode><endNode id="3"/></nodes><connections><connection inputID="0" inputSocket="0" outputID="1"/><connection inputID="1" inputSocket="0" outputID="2"/><connection inputID="1" inputSocket="1" outputID="3"/></connections></narrative>`, "")
	f.Add(`<narrative><nodes><startNode id="0"/><conditionNode id="1"/></nodes><connections><connection inputID="0" inputSocket="0" outputID="1"/><connection inputID="1" inputSocket="1" outputID="1"/></connections></narrative>`, "<Row><Cell><Data>a & b")
	f.Fuzz(func(t *testing.T, src, strs string) {
		s, err := ParseNGE(strings.NewReader(src), NGEOptions{Strings: strings.NewReader(strs)}, "Alice")
		if err == nil {
			CheckEach(s)
		}
	})
}
