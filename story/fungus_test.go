package story

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/storyengine/internal/fungus"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/layout"
)

// The invented game's own classes.
const (
	aliceSays  = "Garden.AliceSays"
	bobSays    = "Garden.BobSays"
	bobThinks  = "Garden.BobThinks"
	aliceSends = "Garden.AliceSends"
	goTo       = "Garden.GoTo"
	forget     = "Garden.Forget"
	ringAgain  = "Garden.RingAgain"
	award      = "Garden.Award"
)

// gardenOptions are the options the caller works out for the invented
// game: Alice's lines plain, the stock Say Bob's own, Bob's thoughts
// named.
func gardenOptions() FungusOptions {
	chain := FungusChain{Prefix: "note", Key: "notes", Add: 1, AtEnd: true}
	return FungusOptions{
		Player: "bob",
		Speakers: map[string]FungusSpeaker{
			aliceSays: {}, aliceSends: {}, "": {Tag: "bob"}, bobThinks: {Italic: true},
		},
		Pictures:     map[string]FungusPicture{aliceSends: {Sprite: "picture", Text: "message", Final: "final", Offer: true}},
		SceneLoads:   map[string]string{goTo: "sceneName"},
		Wipes:        map[string][]string{forget: {"visits"}},
		Chains:       map[string]FungusChain{aliceSends: chain, ringAgain: {Prefix: "note", Key: "notes"}},
		Achievements: map[string]string{award: "id"},
	}
}

// A builder of hand-made Fungus games.
type fgame struct{ id int64 }

func (g *fgame) next() int64 { g.id++; return g.id }

func ent(name string, v layout.Value) layout.Entry { return layout.Entry{Name: name, Value: v} }

func vStr(s string) layout.Value  { return layout.Value{Kind: layout.KindString, String: s} }
func vInt(n int64) layout.Value   { return layout.Value{Kind: layout.KindInt, Int: n} }
func vBool(b bool) layout.Value   { return layout.Value{Kind: layout.KindBool, Bool: b} }
func vNum(f float64) layout.Value { return layout.Value{Kind: layout.KindFloat, Float: f} }
func vRef(id int64) layout.Value {
	return layout.Value{Kind: layout.KindPPtr, PPtr: unity.PPtr{PathID: id}}
}
func vObj(es ...layout.Entry) layout.Value {
	return layout.Value{Kind: layout.KindStruct, Fields: es}
}

func (g *fgame) cmd(class string, indent int, es ...layout.Entry) *fungus.Cmd {
	base := []string{"Fungus.Command"}
	if class == aliceSays || class == bobThinks || class == bobSays {
		base = []string{"Fungus.Say", "Fungus.Command"}
	}
	return &fungus.Cmd{ID: g.next(), Class: class, Base: base, Indent: indent, F: vObj(es...)}
}

func (g *fgame) say(class string, indent int, text string) *fungus.Cmd {
	return g.cmd(class, indent, ent("storyText", vStr(text)), ent("extendPrevious", vBool(false)))
}

func (g *fgame) menu(text string, to *fungus.Block, hide bool) *fungus.Cmd {
	return g.cmd("Fungus.Menu", 0, ent("text", vStr(text)), ent("targetBlock", vRef(to.ID)), ent("hideIfVisited", vBool(hide)),
		ent("interactable", vObj(ent("booleanRef", vRef(0)), ent("booleanVal", vBool(true)))),
		ent("hideThisOption", vObj(ent("booleanRef", vRef(0)), ent("booleanVal", vBool(false)))))
}

func (g *fgame) call(to *fungus.Block, mode int64, indent int) *fungus.Cmd {
	return g.cmd("Fungus.Call", indent, ent("targetBlock", vRef(to.ID)), ent("callMode", vInt(mode)), ent("startIndex", vInt(0)))
}

func (g *fgame) intData(n int64) layout.Value {
	return vObj(ent("integerRef", vRef(0)), ent("integerVal", vInt(n)))
}

func (g *fgame) ifInt(class string, indent int, v *fungus.Var, op, n int64) *fungus.Cmd {
	return g.cmd(class, indent, ent("variable", vRef(v.ID)), ent("compareOperator", vInt(op)), ent("integerData", g.intData(n)))
}

func (g *fgame) set(indent int, v *fungus.Var, op, n int64) *fungus.Cmd {
	return g.cmd("Fungus.SetVariable", indent, ent("variable", vRef(v.ID)), ent("setOperator", vInt(op)), ent("integerData", g.intData(n)))
}

func (g *fgame) wait(d float64) *fungus.Cmd {
	return g.cmd("Fungus.Wait", 0, ent("_duration", vObj(ent("floatRef", vRef(0)), ent("floatVal", vNum(d)))))
}

func (g *fgame) block(name string, h fungus.Handler) *fungus.Block {
	return &fungus.Block{ID: g.next(), Name: name, Handler: h}
}

func (g *fgame) intVar(key string, n int64) *fungus.Var {
	return &fungus.Var{ID: g.next(), Key: key, Kind: "Integer", Class: "Fungus.IntegerVariable", Init: n}
}

func (g *fgame) flowchart(vars []*fungus.Var, blocks ...*fungus.Block) *fungus.Flowchart {
	for i, b := range blocks {
		b.Index = i
	}
	return &fungus.Flowchart{ID: g.next(), Name: "Flowchart", Enabled: true, Blocks: blocks, Vars: vars}
}

var (
	enabled = fungus.Handler{Kind: fungus.HandlerEnabled}
	none    = fungus.Handler{}
)

func message(m string) fungus.Handler { return fungus.Handler{Kind: fungus.HandlerMessage, Message: m} }

// gateGame is a title scene with no flowchart, then the garden.
func gateGame(fcs ...*fungus.Flowchart) *fungus.Game {
	return &fungus.Game{Scenes: []*fungus.Scene{
		{Index: 0, Path: "Assets/Gate.unity", File: "level0"},
		{Index: 1, Path: "Assets/Garden.unity", File: "level1", Flowcharts: fcs},
	}}
}

func parseFungus(t *testing.T, g *fungus.Game, o FungusOptions) *Story {
	t.Helper()
	s, err := ParseFungus(g, "Alice at the Gate", o)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// played is a playthrough of s from Start, picking choices whose text
// starts with each of picks in turn: its lines, those that are the
// reader's marked "> ", and the choices offered last.
type played struct {
	lines   []string
	choices []string
	end     string
	vars    Vars
}

func playFungus(t *testing.T, s *Story, v Vars, picks ...string) played {
	t.Helper()
	if v == nil {
		v = Vars{}
	}
	seen := Visits{}
	cur := s.Start
	var out played
	for range 200 {
		p := s.Passages[cur]
		if p == nil {
			t.Fatalf("no passage %q", cur)
		}
		seen[cur]++
		r, err := s.Render(p, v, seen)
		if err != nil {
			t.Fatal(err)
		}
		for i, l := range r.Lines {
			if r.Player[i] {
				l = "> " + l
			}
			if r.Beats != nil && r.Beats[i] > 0 {
				l = "(" + r.Beats[i].String() + ") " + l
			}
			out.lines = append(out.lines, l)
		}
		switch {
		case len(r.Choices) > 0:
			out.choices = nil
			for _, c := range r.Choices {
				out.choices = append(out.choices, c.Text)
			}
			if len(picks) == 0 {
				out.vars = v
				return out
			}
			i := slices.IndexFunc(r.Choices, func(c Link) bool { return strings.HasPrefix(c.Text, picks[0]) })
			if i < 0 {
				t.Fatalf("no choice %q in %q", picks[0], out.choices)
			}
			picks = picks[1:]
			if r.Choices[i].Reply != "" {
				out.lines = append(out.lines, "> "+r.Choices[i].Reply)
			} else {
				out.lines = append(out.lines, "> "+r.Choices[i].Text)
			}
			cur = r.Choices[i].Target
		case r.Next != "":
			cur = r.Next
		default:
			out.end, out.choices, out.vars = cur, nil, v
			return out
		}
	}
	t.Fatal("no end")
	return out
}

// TestFungusLines: Say lines split at {wc}, a {w} and a Wait as beats,
// italics and bold, speakers by class, a line that extends the one
// before it, and text Twee would read as its own shown as written.
func TestFungusLines(t *testing.T) {
	g := &fgame{}
	n := g.intVar("rings", 3)
	start := g.block("Start", enabled)
	ext := g.say(aliceSays, 0, "and smiles.")
	ext.F = withField(ext.F, "storyText", "and smiles.")
	ext.F.Fields[1].Value.Bool = true
	start.Commands = []*fungus.Cmd{
		g.say(aliceSays, 0, "Hello, Bob.{wc}Are you {i}there{/i}?{w=2}"),
		g.say("Fungus.Say", 0, "Hi, {b}Alice{/b}. The bell rang {$rings} times."),
		g.wait(3),
		g.wait(0.5),
		g.say(bobThinks, 0, "{s=10}She waves"),
		ext,
		g.say(aliceSays, 0, ":: [[Gate]] <<set $x to 1>> {unknown}"),
		g.say(aliceSays, 0, "{wc}"),
		g.say(aliceSays, 0, "First{wc}{w=0.5}Second\nline"),
	}
	s := parseFungus(t, gateGame(g.flowchart([]*fungus.Var{n}, start)), gardenOptions())
	got := playFungus(t, s, nil)
	want := []string{
		"Hello, Bob.",
		"Are you _there_?",
		"(2s) > Hi, **Alice**. The bell rang 3 times.",
		"(3s) _She waves and smiles._",
		":: [[Gate]] <<set $x to 1>> {unknown}",
		"First",
		"Second",
		"line",
	}
	if !slices.Equal(got.lines, want) || got.end != "Start" {
		t.Errorf("lines %q\nwant  %q\nend %q", got.lines, want, got.end)
	}
	if !slices.ContainsFunc(s.Notes, func(n string) bool { return strings.Contains(n, "Waits under a second") }) {
		t.Errorf("notes %q", s.Notes)
	}
}

// TestFungusChoices: a Menu's options are offered once the block ends;
// one hidden once visited stays hidden until the scene starts again; a
// block that starts with the reader's line has it as the choice's
// reply, said once; and the hotspots' actions are offered only when no
// choice is.
func TestFungusChoices(t *testing.T) {
	g := &fgame{}
	start := g.block("Start", enabled)
	gate := g.block("Gate", none)
	bell := g.block("Bell", message("bell"))
	back := g.block("Back", none)
	start.Commands = []*fungus.Cmd{
		g.say(aliceSays, 0, "Bob?"),
		g.menu("Open the gate", gate, true),
		g.menu("Wait", back, false),
	}
	gate.Commands = []*fungus.Cmd{
		g.say("Fungus.Say", 0, "I open the gate.{wc}It creaks."),
		g.say(aliceSays, 0, "Thanks!"),
		g.call(start, callStop, 0),
	}
	back.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Still there?")}
	bell.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Ding."), g.call(start, callWait, 0)}
	fc := g.flowchart(nil, start, gate, bell, back)
	gm := gateGame(fc)
	gm.Scenes[1].Hotspots = []fungus.Hotspot{
		{Message: "bell", Label: "Ring the bell", Active: true},
		{Message: "nothing", Label: "Nothing", Active: true},
	}
	s := parseFungus(t, gm, gardenOptions())
	got := playFungus(t, s, nil, "Open")
	want := []string{"Bob?", "> I open the gate.", "> It creaks.", "Thanks!", "Bob?"}
	if !slices.Equal(got.lines, want) || !slices.Equal(got.choices, []string{"Wait"}) {
		t.Errorf("lines %q, choices %q", got.lines, got.choices)
	}
	// With no choice left, the actions are offered; the bell's block
	// plays, then the gate's option is still hidden.
	got = playFungus(t, s, nil, "Wait")
	if !slices.Equal(got.choices, []string{"Ring the bell"}) {
		t.Fatalf("lines %q, choices %q", got.lines, got.choices)
	}
	got = playFungus(t, s, nil, "Open", "Wait", "Ring")
	if want := []string{"Ding.", "Bob?"}; !slices.Equal(got.lines[len(got.lines)-2:], want) || !slices.Equal(got.choices, []string{"Wait"}) {
		t.Errorf("after the bell: lines %q, choices %q", got.lines, got.choices)
	}
	// A new start of the scene shows it again.
	if !strings.Contains(s.Passages["s1"].Body, "$seen_s1_1 to 0") {
		t.Errorf("scene start doesn't reset the seen flag:\n%s", s.Passages["s1"].Body)
	}
}

// TestFungusFlow: Ifs and their branches, an If left open at the end of
// its block, an Else with no If, a call that comes back, and one that
// ends its block on one branch only, so the commands after the If play
// only on the other.
func TestFungusFlow(t *testing.T) {
	g := &fgame{}
	n := g.intVar("rings", 0)
	start := g.block("Start", enabled)
	sub := g.block("Sub", none)
	far := g.block("Far", none)
	start.Commands = []*fungus.Cmd{
		g.set(0, n, setAdd, 2),
		g.call(sub, callWait, 0),
		g.ifInt("Fungus.If", 0, n, 3, 1), // rings > 1
		g.say(aliceSays, 1, "Many rings."),
		g.call(far, callStop, 1),
		g.cmd("Fungus.Else", 0),
		g.say(aliceSays, 1, "Few rings."),
		g.cmd("Fungus.End", 0),
		g.say(aliceSays, 0, "After the If."),
		g.cmd("Fungus.Else", 0),
		g.ifInt("Fungus.If", 0, n, 0, 5),
		g.say(aliceSays, 1, "Five."),
	}
	sub.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "In the sub.")}
	far.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Far away.")}
	s := parseFungus(t, gateGame(g.flowchart([]*fungus.Var{n}, start, sub, far)), gardenOptions())
	got := playFungus(t, s, nil)
	if want := []string{"In the sub.", "Many rings.", "Far away."}; !slices.Equal(got.lines, want) {
		t.Errorf("lines %q, want %q", got.lines, want)
	}
	// With fewer rings, the rest of the block plays.
	start.Commands[0] = g.set(0, n, setSubtract, 2)
	s = parseFungus(t, gateGame(g.flowchart([]*fungus.Var{n}, start, sub, far)), gardenOptions())
	got = playFungus(t, s, nil)
	if want := []string{"In the sub.", "Few rings.", "After the If."}; !slices.Equal(got.lines, want) {
		t.Errorf("lines %q, want %q", got.lines, want)
	}
	if !slices.ContainsFunc(s.Skipped, func(n string) bool { return strings.Contains(n, "1 Else, ElseIf or End commands with no If") }) ||
		!slices.ContainsFunc(s.Notes, func(n string) bool { return strings.Contains(n, "1 Ifs left open") }) {
		t.Errorf("skipped %q, notes %q", s.Skipped, s.Notes)
	}
}

// TestFungusDeep: a chain of blocks each calling the next, too long to
// be shown one inside another, goes on by links; a block calling
// itself goes on by a link too.
func TestFungusDeep(t *testing.T) {
	g := &fgame{}
	var blocks []*fungus.Block
	for i := range 12 {
		h := none
		if i == 0 {
			h = enabled
		}
		blocks = append(blocks, g.block("Step "+string(rune('A'+i)), h))
	}
	for i, b := range blocks {
		b.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Step "+string(rune('A'+i))+".")}
		if i < len(blocks)-1 {
			b.Commands = append(b.Commands, g.call(blocks[i+1], callStop, 0))
		}
	}
	rounds := g.intVar("rounds", 0)
	loop := g.block("Loop", none)
	blocks[len(blocks)-1].Commands = append(blocks[len(blocks)-1].Commands, g.menu("Again", loop, false))
	loop.Commands = []*fungus.Cmd{
		g.say(aliceSays, 0, "Round we go."),
		g.ifInt("Fungus.If", 0, rounds, 2, 2), // rounds < 2
		g.set(1, rounds, setAdd, 1),
		g.call(loop, callStop, 1),
		g.cmd("Fungus.End", 0),
	}
	s := parseFungus(t, gateGame(g.flowchart([]*fungus.Var{rounds}, append(blocks, loop)...)), gardenOptions())
	got := playFungus(t, s, nil)
	if len(got.lines) != 12 || got.lines[11] != "Step L." || !slices.Equal(got.choices, []string{"Again"}) {
		t.Errorf("lines %q, choices %q", got.lines, got.choices)
	}
	for _, sk := range s.Skipped {
		t.Errorf("skipped %q", sk)
	}
	if !strings.Contains(s.Passages["s1 Loop"].Body, "[[s1 Loop]]") {
		t.Errorf("loop:\n%s", s.Passages["s1 Loop"].Body)
	}
	// Played on, it goes round three times.
	got = playFungus(t, s, nil, "Again")
	if n := len(got.lines); n != 16 || got.lines[n-1] != "Round we go." || got.lines[n-3] != "Round we go." {
		t.Errorf("lines %q", got.lines)
	}
}

// TestFungusSaved: saved values, a wipe that keeps one key, the keys
// saved after it kept across playthroughs, a random number in Unity's
// range, and returns to the title scene as endings by achievement.
func TestFungusSaved(t *testing.T) {
	g := &fgame{}
	visits := g.intVar("visits", 0)
	roll := g.intVar("roll", 0)
	start := g.block("Start", enabled)
	start.Commands = []*fungus.Cmd{
		g.cmd("Fungus.LoadVariable", 0, ent("key", vStr("visits")), ent("variable", vRef(visits.ID))),
		g.set(0, visits, setAdd, 1),
		g.cmd("Fungus.SaveVariable", 0, ent("key", vStr("visits")), ent("variable", vRef(visits.ID))),
		g.cmd("Fungus.SaveVariable", 0, ent("key", vStr("roses")), ent("variable", vRef(visits.ID))),
		g.cmd("Fungus.RandomInteger", 0, ent("variable", vRef(roll.ID)), ent("minValue", g.intData(1)), ent("maxValue", g.intData(4))),
		g.cmd(forget, 0),
		g.cmd("Fungus.SaveVariable", 0, ent("key", vStr("won")), ent("variable", vRef(visits.ID))),
		g.ifInt("Fungus.If", 0, visits, 0, 1),
		g.cmd(award, 1, ent("id", vInt(0))),
		g.cmd("Fungus.Else", 0),
		g.cmd(award, 1, ent("id", vInt(1))),
		g.cmd("Fungus.End", 0),
		g.say(aliceSays, 0, "Goodbye."),
		g.cmd(goTo, 0, ent("sceneName", vStr("Gate"))),
	}
	s := parseFungus(t, gateGame(g.flowchart([]*fungus.Var{visits, roll}, start)), gardenOptions())
	body := s.Passages["s1 Start"].Body
	for _, want := range []string{"random(1, 4 - 1)", "$pp_roses to 0", "$s1_visits to $pp_visits"} {
		if !strings.Contains(body, want) {
			t.Errorf("no %q in\n%s", want, body)
		}
	}
	if strings.Contains(body, "$pp_visits to 0") {
		t.Errorf("the kept key is wiped:\n%s", body)
	}
	if !slices.Equal(s.Kept, []string{"pp_visits", "pp_won"}) {
		t.Errorf("kept %q", s.Kept)
	}
	got := playFungus(t, s, nil)
	if got.end != "ending 0" || !slices.Equal(got.lines, []string{"Goodbye."}) {
		t.Errorf("end %q, lines %q", got.end, got.lines)
	}
	got = playFungus(t, s, Vars{"pp_visits": 1.0})
	if got.end != "ending 1" {
		t.Errorf("second time: end %q", got.end)
	}
	if ends := s.Endings(); !slices.Equal(ends, []string{"ending 0", "ending 1"}) || strings.Contains(body, "[[ending]]") {
		t.Errorf("endings %q", ends)
	}
	if r, ok := got.vars["s1_roll"].(float64); !ok || r < 1 || r > 3 {
		t.Errorf("roll %v", got.vars["s1_roll"])
	}
	// Where a load leaves a variable as it is when nothing is saved,
	// whether a key is saved is kept too, and a wipe clears it.
	o := gardenOptions()
	o.LoadHasKey = true
	s = parseFungus(t, gateGame(g.flowchart([]*fungus.Var{visits, roll}, start)), o)
	body = s.Passages["s1 Start"].Body
	for _, want := range []string{"<<if $pph_visits is 1>><<set $s1_visits to $pp_visits>><<endif>>", "$pph_visits to 1", "$pph_roses to 0"} {
		if !strings.Contains(body, want) {
			t.Errorf("no %q in\n%s", want, body)
		}
	}
	if !slices.Equal(s.Kept, []string{"pp_visits", "pph_visits", "pp_won", "pph_won"}) {
		t.Errorf("kept %q", s.Kept)
	}
}

// TestFungusSwitches: a command turned off is skipped; a message two
// blocks start on plays both; a SetActive of a hotspot's game object
// hides and shows its action; and a command that sends a message whose
// block leaves the scene plays nothing more.
func TestFungusSwitches(t *testing.T) {
	g := &fgame{}
	start := g.block("Start", enabled)
	knock1 := g.block("Knock 1", message("knock"))
	knock2 := g.block("Knock 2", message("knock"))
	wait := g.block("Wait", none)
	sit := g.block("Sit", none)
	bell := g.block("Bell", message("bell"))
	leave := g.block("Leave", message("note0"))
	off := g.say(aliceSays, 0, "Never said.")
	off.Off = true
	active := func(on bool) *fungus.Cmd {
		return g.cmd("Fungus.SetActive", 0, ent("_targetGameObject", vObj(ent("gameObjectRef", vRef(0)), ent("gameObjectVal", vRef(500)))),
			ent("activeState", vObj(ent("booleanRef", vRef(0)), ent("booleanVal", vBool(on)))))
	}
	start.Commands = []*fungus.Cmd{
		off,
		active(false),
		g.cmd("Fungus.SendMessage", 0, ent("messageTarget", vInt(0)), ent("_message", vObj(ent("stringRef", vRef(0)), ent("stringVal", vStr("knock"))))),
		g.say(aliceSays, 0, "After the knocks."),
		g.menu("Wait", wait, false),
		g.menu("Sit", sit, false),
	}
	knock1.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Knock one.")}
	knock2.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Knock two.")}
	wait.Commands = []*fungus.Cmd{active(true), g.say(aliceSays, 0, "Waited.")}
	sit.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Sitting.")}
	bell.Commands = []*fungus.Cmd{g.cmd(ringAgain, 0), g.say(aliceSays, 0, "Not after leaving.")}
	leave.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Bye."), g.cmd(goTo, 0, ent("sceneName", vStr("Gate")))}
	gm := gateGame(g.flowchart(nil, start, knock1, knock2, wait, sit, bell, leave))
	gm.Scenes[1].Hotspots = []fungus.Hotspot{{Message: "bell", Label: "Ring the bell", GameObject: unity.PPtr{PathID: 500}, Active: true}}
	s := parseFungus(t, gm, gardenOptions())
	got := playFungus(t, s, nil, "Sit")
	want := []string{"Knock one.", "Knock two.", "After the knocks.", "> Sit", "Sitting."}
	if !slices.Equal(got.lines, want) || got.end != "s1 Sit" {
		t.Errorf("lines %q\nwant  %q\nend %q, choices %q", got.lines, want, got.end, got.choices)
	}
	got = playFungus(t, s, nil, "Wait")
	if !slices.Equal(got.choices, []string{"Ring the bell"}) {
		t.Errorf("after waiting: lines %q, choices %q", got.lines, got.choices)
	}
	got = playFungus(t, s, nil, "Wait", "Ring")
	if n := len(got.lines); got.lines[n-1] != "Bye." || got.end != "ending" {
		t.Errorf("after the bell: lines %q, end %q", got.lines, got.end)
	}
}

// TestFungusChain: a picture command's chain sends the next message
// once its block ends, to the block that sets the number it expects
// when two start on it; a final one sends none; and a command that sends
// the message again reaches the one under the saved number. What the
// game's code saves as a picture is taken is saved with it, but for the
// final one.
func TestFungusChain(t *testing.T) {
	g := &fgame{}
	notes := g.intVar("n", 0)
	start := g.block("Start", enabled)
	first := g.block("Note 1", message("note1"))
	stale := g.block("Old note 2", message("note2"))
	second := g.block("Note 2", message("note2"))
	again := g.block("Again", message("again"))
	send := func(text string, final bool) *fungus.Cmd {
		return g.cmd(aliceSends, 0, ent("picture", vRef(77)), ent("message", vStr(text)), ent("final", vBool(final)))
	}
	save := g.cmd("Fungus.SaveVariable", 0, ent("key", vStr("notes")), ent("variable", vRef(notes.ID)))
	start.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "I'll send you notes."), g.set(0, notes, setAssign, 0), save, send("The first.", false),
		g.say(aliceSays, 0, "Did you get it?")}
	first.Commands = []*fungus.Cmd{g.set(0, notes, setAssign, 1), save, send("", false)}
	stale.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Never played.")}
	second.Commands = []*fungus.Cmd{g.set(0, notes, setAssign, 2), save, send("The last.", true)}
	again.Commands = []*fungus.Cmd{g.cmd(ringAgain, 0)}
	gm := gateGame(g.flowchart([]*fungus.Var{notes}, start, first, stale, second, again))
	gm.Scenes[1].Hotspots = []fungus.Hotspot{{Message: "again", Label: "Read again", Active: true}}
	o := gardenOptions()
	o.PictureName = func(s *fungus.Scene, p unity.PPtr) string { return "note.png" }
	pic := o.Pictures[aliceSends]
	pic.Continues = true
	o.Pictures[aliceSends] = pic
	o.Takes = map[string][]FungusSave{aliceSends: {{Key: "lastNote", From: "notes"}, {Key: "read", From: "notes", Add: -1}, {Key: "got", Add: 3}}}
	s := parseFungus(t, gm, o)
	got := playFungus(t, s, nil)
	for k, want := range map[string]string{"pp_lastNote": "1", "pp_read": "0", "pp_got": "3"} {
		if v := Format(got.vars[k]); v != want {
			t.Errorf("$%s is %s, want %s", k, v, want)
		}
	}
	// With no package to show them, the pictures are left out.
	want := []string{"I'll send you notes.", "Did you get it?", "The first.", "[Incoming Picture]", "The last."}
	if !slices.Equal(got.lines, want) || !slices.Equal(got.choices, []string{"Read again"}) {
		t.Errorf("lines %q\nwant  %q\nchoices %q", got.lines, want, got.choices)
	}
	got = playFungus(t, s, nil, "Read")
	if n := len(got.lines); got.lines[n-1] != "The last." {
		t.Errorf("again: lines %q", got.lines)
	}
	if b := s.Passages["s1 Start"].Body; !strings.Contains(b, "<<offerimg note.png>>The first.") {
		t.Errorf("no picture in\n%s", b)
	}
	if b := s.Passages["s1 Note 1"].Body; !strings.Contains(b, "<<offerimg note.png>>[Incoming Picture]") {
		t.Errorf("missing caption in\n%s", b)
	}
	if b := s.Passages["s1 Note 1"].Body; strings.Contains(b, "Old note") || !strings.Contains(b, `<<display "s1 Note 2">>`) {
		t.Errorf("the duplicate handler is played:\n%s", b)
	}
}

func TestFungusWaitsForOfferBeforeDispatchingItsReply(t *testing.T) {
	g := &fgame{}
	note := g.intVar("note", 1)
	start := g.block("Start", enabled)
	reply := g.block("Reply", message("note1"))
	start.Commands = []*fungus.Cmd{
		g.set(0, note, setAssign, 1),
		g.cmd("Fungus.SaveVariable", 0, ent("key", vStr("notes")), ent("variable", vRef(note.ID))),
		g.cmd(aliceSends, 0, ent("message", vStr("A note.")), ent("final", vBool(true))),
		g.say(aliceSays, 0, "There is something for you."),
		g.cmd(ringAgain, 0),
	}
	reply.Commands = []*fungus.Cmd{g.say(bobThinks, 0, "Thank you for the note.")}
	opts := gardenOptions()
	pic := opts.Pictures[aliceSends]
	pic.Continues = true
	opts.Pictures[aliceSends] = pic
	s := parseFungus(t, gateGame(g.flowchart([]*fungus.Var{note}, start, reply)), opts)
	pass := s.Passages[s.Start]
	for _, accept := range []bool{false, true} {
		vars, visits := Vars{}, Visits{}
		before, err := s.RenderInteractive(pass, vars, visits, "")
		if err != nil || before.Decision == nil || strings.Contains(strings.Join(before.Lines, " "), "Thank you") {
			t.Fatalf("reply was available before the decision: %+v, %v", before, err)
		}
		after, err := s.ResumePicture(pass, vars, visits, "", before.Decision, accept)
		if err != nil || strings.Contains(strings.Join(after.Lines, " "), "Thank you") != accept {
			t.Fatalf("reply after accept=%v: %+v, %v", accept, after, err)
		}
	}
}

// TestFungusDefaults: with no speakers given, the one with the most
// lines is plain, stock Say the reader's, and another named after its
// class.
func TestFungusDefaults(t *testing.T) {
	g := &fgame{}
	start := g.block("Start", enabled)
	start.Commands = []*fungus.Cmd{
		g.say(aliceSays, 0, "One."), g.say(aliceSays, 0, "Two."), g.say("Fungus.Say", 0, "Mine."), g.say(bobThinks, 0, "Hmm."),
	}
	s := parseFungus(t, gateGame(g.flowchart(nil, start)), FungusOptions{})
	got := playFungus(t, s, nil)
	if want := []string{"One.", "Two.", "> Mine.", "**BobThinks:** Hmm."}; !slices.Equal(got.lines, want) {
		t.Errorf("lines %q, want %q", got.lines, want)
	}
}

func TestFungusScriptedExchangeUsesIncomingDialogue(t *testing.T) {
	g := &fgame{}
	start := g.block("Start", enabled)
	scripted := func(class, text string, wait bool) *fungus.Cmd {
		return g.cmd(class, 0, ent("storyText", vStr(text)), ent("waitForClick", vBool(wait)))
	}
	start.Commands = []*fungus.Cmd{
		scripted("Fungus.Say", "Are you coming?", true),
		scripted(aliceSays, "I am.", false),
		scripted("Fungus.Say", "See you there.", false),
		g.cmd("Fungus.Say", 0, ent("storyText", vStr("Bring a coat.")), ent("extendPrevious", vBool(true))),
		g.cmd("Fungus.PlaySFX", 0),
		scripted("Fungus.Say", "I'll head home.", true),
	}
	s := parseFungus(t, gateGame(g.flowchart(nil, start)), FungusOptions{})
	got := playFungus(t, s, nil)
	want := []string{"Are you coming?", "I am.", "See you there. Bring a coat.", "> I'll head home."}
	if !slices.Equal(got.lines, want) {
		t.Errorf("lines %q, want %q", got.lines, want)
	}
	r, err := s.Render(s.Passages["s1 Start"], Vars{}, Visits{})
	if err != nil || len(r.Unnamed) != 3 || r.Unnamed[3] {
		t.Errorf("unnamed %v, %v", r.Unnamed, err)
	}
}

// TestFungusExtendsItsOwnBox: a line that extends the one before it goes
// on from its own speaker's, past the empty lines of another's box, with
// one space between the parts.
func TestFungusExtendsItsOwnBox(t *testing.T) {
	g := &fgame{}
	start := g.block("Start", enabled)
	extend := func(class, text string) *fungus.Cmd {
		return g.cmd(class, 0, ent("storyText", vStr(text)), ent("extendPrevious", vBool(true)))
	}
	start.Commands = []*fungus.Cmd{
		g.say(aliceSays, 0, "Tea,"), g.say(bobSays, 0, ""), extend(aliceSays, " or cocoa?"),
		g.say(bobSays, 0, "Cocoa"), extend(aliceSays, ""), extend(bobSays, " for two."),
		g.say(aliceSays, 0, "Done."),
	}
	s := parseFungus(t, gateGame(g.flowchart(nil, start)), FungusOptions{})
	got := playFungus(t, s, nil)
	if want := []string{"Tea, or cocoa?", "**BobSays:** Cocoa for two.", "Done."}; !slices.Equal(got.lines, want) {
		t.Errorf("lines %q, want %q", got.lines, want)
	}
}

// TestFungusSpeakersFound: with no speakers given, the reader's own
// lines are those that start the blocks the choices lead to, even of a
// class of the game's; the most of the rest are plain; a dialog box
// that shows no name is a thought's, and one that shows a name names
// its lines. A picture with no flag is the reader's.
func TestFungusSpeakersFound(t *testing.T) {
	g := &fgame{}
	start := g.block("Start", enabled)
	gate := g.block("Gate", none)
	path := g.block("Path", none)
	start.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Hi, Bob."), g.say(aliceSays, 0, "The gate or the path?"),
		g.say(bobThinks, 0, "Both <i>look</i> nice."), g.say("Fungus.Say", 0, "The gate creaks."),
		g.menu("The gate", gate, false), g.menu("The path", path, false)}
	gate.Commands = []*fungus.Cmd{g.say(bobSays, 0, "The gate, then."), g.say(aliceSays, 0, "Good."),
		g.cmd(aliceSends, 0, ent("picture", vRef(0)), ent("message", vStr("Look!")))}
	path.Commands = []*fungus.Cmd{g.say(bobSays, 0, "The path.")}
	o := FungusOptions{
		Pictures: map[string]FungusPicture{aliceSends: {Sprite: "picture", Text: "message"}},
		Dialogs:  map[string]FungusDialog{bobThinks: {}, "": {Named: true, Name: "Narrator"}, aliceSays: {Named: true, Name: "Alice"}},
	}
	s := parseFungus(t, gateGame(g.flowchart(nil, start, gate, path)), o)
	got := playFungus(t, s, nil, "The gate")
	want := []string{"Hi, Bob.", "The gate or the path?", "_Both look nice._", "**Narrator:** The gate creaks.",
		"> The gate, then.", "Good.", "> Look!"}
	if !slices.Equal(got.lines, want) {
		t.Errorf("lines %q, want %q", got.lines, want)
	}
	if s.Player != "me" {
		t.Errorf("player %q", s.Player)
	}
	r, err := s.Render(s.Passages["s1 Start"], Vars{}, Visits{})
	if err != nil || len(r.Thoughts) != 1 || !r.Thoughts[2] {
		t.Errorf("thought markers %v, error %v", r.Thoughts, err)
	}
}

// TestFungusRenamedSpeaker: a SetText of the text that shows a speaker's
// name renames their lines from there on, in the blocks reached after it
// too, but not those before it, nor a line reached both ways; one of any
// other text renames nobody.
func TestFungusRenamedSpeaker(t *testing.T) {
	g := &fgame{}
	setText := func(id int64, text string) *fungus.Cmd {
		return g.cmd("Fungus.SetText", 0, ent("targetTextObject", vRef(id)),
			ent("text", vObj(ent("stringRef", vRef(0)), ent("stringVal", vStr(text)))))
	}
	const label, other = 9001, 9002
	start := g.block("Start", enabled)
	stay := g.block("Stay", none)
	swap := g.block("Swap", none)
	after := g.block("After", none)
	both := g.block("Both", none)
	start.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Hi, Bob."), setText(other, "Noon"), g.say(aliceSays, 0, "Stay?"),
		g.menu("Stay", stay, false), g.menu("Go", swap, false)}
	stay.Commands = []*fungus.Cmd{g.say(bobSays, 0, "I'll stay."), g.say(aliceSays, 0, "Good."), g.call(both, callWait, 0)}
	swap.Commands = []*fungus.Cmd{g.say(bobSays, 0, "I'll go."), g.say(aliceSays, 0, "Bye."), setText(label, "Gardener"),
		g.call(after, callWait, 0), g.say(aliceSays, 0, "Mind the roses."), g.call(both, callWait, 0)}
	after.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Who's there?"), g.say(bobSays, 0, "Me.")}
	both.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "It's late.")}
	gm := gateGame(g.flowchart(nil, start, stay, swap, after, both))
	o := FungusOptions{
		Dialogs:   map[string]FungusDialog{aliceSays: {Named: true, Name: "Alice"}},
		NameTexts: map[string]map[int]int64{aliceSays: {1: label}},
	}
	s := parseFungus(t, gm, o)
	if s.Plain != "Alice" {
		t.Errorf("plain %q", s.Plain)
	}
	got := playFungus(t, s, nil, "Go")
	want := []string{"Hi, Bob.", "Stay?", "> I'll go.", "Bye.", "**Gardener:** Who's there?", "> Me.",
		"**Gardener:** Mind the roses.", "It's late."}
	if !slices.Equal(got.lines, want) {
		t.Errorf("lines %q\nwant  %q", got.lines, want)
	}
	got = playFungus(t, s, nil, "Stay")
	if want := []string{"Hi, Bob.", "Stay?", "> I'll stay.", "Good.", "It's late."}; !slices.Equal(got.lines, want) {
		t.Errorf("lines %q\nwant  %q", got.lines, want)
	}
	if !slices.ContainsFunc(s.Notes, func(n string) bool { return strings.Contains(n, "1 Fungus.SetText commands") }) {
		t.Errorf("notes %q", s.Notes)
	}
}

// TestFungusOneSpeaker: with no speakers given, a story whose lines are
// all of one class, as one with stock Say alone is, has them plain, even
// where they start the blocks the choices lead to: the reader talks with
// someone.
func TestFungusOneSpeaker(t *testing.T) {
	g := &fgame{}
	start := g.block("Start", enabled)
	gate := g.block("Gate", none)
	start.Commands = []*fungus.Cmd{g.say("Fungus.Say", 0, "Hi, Bob."), g.menu("The gate", gate, false)}
	gate.Commands = []*fungus.Cmd{g.say("Fungus.Say", 0, "The gate, then.")}
	s := parseFungus(t, gateGame(g.flowchart(nil, start, gate)), FungusOptions{})
	got := playFungus(t, s, nil, "The gate")
	if want := []string{"Hi, Bob.", "> The gate", "The gate, then."}; !slices.Equal(got.lines, want) {
		t.Errorf("lines %q, want %q", got.lines, want)
	}
	if s.Player != "" {
		t.Errorf("player %q", s.Player)
	}
}

// invoke is an InvokeMethod of the game's Garden.Keeper method, given
// args: a flowchart's id or a string each.
func (g *fgame) invoke(method string, args ...any) *fungus.Cmd {
	var ps []layout.Value
	for _, a := range args {
		v := vObj(ent("stringValue", vStr("")), ent("objectValue", vRef(0)))
		switch a := a.(type) {
		case int64:
			v.Fields[1].Value = vRef(a)
		case string:
			v.Fields[0].Value = vStr(a)
		}
		ps = append(ps, vObj(ent("objValue", v)))
	}
	return g.cmd(fcInvoke, 0, ent("targetComponentAssemblyName", vStr("Garden.Keeper, Assembly-CSharp, Version=0.0.0.0")),
		ent("targetComponentFullname", vStr("UnityEngine.Component[]")), ent("targetMethod", vStr(method)),
		ent("methodParameters", layout.Value{Kind: layout.KindList, Items: ps}), ent("callMode", vInt(0)))
}

// TestFungusRuns: an InvokeMethod of a method that starts a block plays
// as a Call: one that stops the flowchart's blocks first plays nothing
// after it, and one that doesn't goes on after the block; one of any
// other method is left out.
func TestFungusRuns(t *testing.T) {
	g := &fgame{}
	start := g.block("Start", enabled)
	gate := g.block("Gate", none)
	fc := g.flowchart(nil, start, gate)
	start.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Bob?"), g.invoke("Wave"), g.invoke("Open", fc.ID, "Gate"),
		g.say(aliceSays, 0, "Alice hums a tune."), g.invoke("Close", fc.ID), g.say(aliceSays, 0, "Never said.")}
	gate.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "The gate moves.")}
	o := gardenOptions()
	o.Runs = map[string]FungusRun{
		"Garden.Keeper::Close": {Params: 1, Flowchart: 0, Block: "Gate", BlockArg: -1, Stops: true},
		"Garden.Keeper::Open":  {Params: 2, Flowchart: 0, BlockArg: 1},
	}
	s := parseFungus(t, gateGame(fc), o)
	got := playFungus(t, s, nil)
	if want := []string{"Bob?", "The gate moves.", "Alice hums a tune.", "The gate moves."}; !slices.Equal(got.lines, want) {
		t.Errorf("lines %q, want %q", got.lines, want)
	}
	if !slices.Contains(s.Notes, "left out: 1 Fungus.InvokeMethod commands") {
		t.Errorf("notes %q", s.Notes)
	}
}

// TestFungusNoFlowchart: a game with no flowchart is an error, which
// says it isn't a Fungus game.
func TestFungusNoFlowchart(t *testing.T) {
	if _, err := ParseFungus(&fungus.Game{Scenes: []*fungus.Scene{{Index: 0}}}, "x", FungusOptions{}); err == nil ||
		!strings.Contains(err.Error(), "not a Fungus game") {
		t.Errorf("error %v", err)
	}
}

// TestFungusOldMenu: a Menu of an older Fungus, with no interactable or
// hideThisOption fields, is shown.
func TestFungusOldMenu(t *testing.T) {
	g := &fgame{}
	start := g.block("Start", enabled)
	gate := g.block("Gate", none)
	start.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Bob?"),
		g.cmd("Fungus.Menu", 0, ent("text", vStr("Open the gate")), ent("targetBlock", vRef(gate.ID)), ent("hideIfVisited", vBool(false)))}
	gate.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Thanks!")}
	s := parseFungus(t, gateGame(g.flowchart(nil, start, gate)), gardenOptions())
	if got := playFungus(t, s, nil, "Open"); !slices.Equal(got.lines, []string{"Bob?", "> Open the gate", "Thanks!"}) {
		t.Errorf("lines %q, choices %q", got.lines, got.choices)
	}
}

func (g *fgame) setActive(obj int64, on bool) *fungus.Cmd {
	return g.cmd("Fungus.SetActive", 0, ent("_targetGameObject", vObj(ent("gameObjectRef", vRef(0)), ent("gameObjectVal", vRef(obj)))),
		ent("activeState", vObj(ent("booleanRef", vRef(0)), ent("booleanVal", vBool(on)))))
}

// TestFungusParents: a hotspot is offered only while the game objects
// above it are active, as in Unity: a SetActive of one above it takes
// it away and gives it back, but only if its own object is on; one
// under an object that starts inactive waits for a SetActive to turn it
// on, and, if none does, is never offered, as in Unity; and a message
// two hotspots send is offered while either can be clicked.
func TestFungusParents(t *testing.T) {
	const bellObj, porch, knocker, shed, gong, gate, sign = 500, 600, 501, 601, 502, 503, 602
	g := &fgame{}
	start := g.block("Start", enabled)
	hide := g.block("Hide", none)
	flicker := g.block("Flicker", none)
	mute := g.block("Mute", none)
	lit := g.block("Light", none)
	leave := g.block("Leave", message("leave"))
	bell := g.block("Bell", message("bell"))
	knock := g.block("Knock", message("knock"))
	start.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Hello."), g.menu("Hide", hide, false), g.menu("Flicker", flicker, false),
		g.menu("Mute", mute, false), g.menu("Light", lit, false)}
	lit.Commands = []*fungus.Cmd{g.setActive(sign, true), g.say(aliceSays, 0, "The sign is lit.")}
	leave.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Bye.")}
	hide.Commands = []*fungus.Cmd{g.setActive(porch, false), g.say(aliceSays, 0, "The porch is dark.")}
	flicker.Commands = []*fungus.Cmd{g.setActive(porch, false), g.setActive(porch, true), g.say(aliceSays, 0, "The porch is lit.")}
	mute.Commands = []*fungus.Cmd{g.setActive(bellObj, false), g.setActive(porch, false), g.setActive(porch, true),
		g.say(aliceSays, 0, "The bell is gone.")}
	bell.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Ding.")}
	knock.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Knock.")}
	gm := gateGame(g.flowchart(nil, start, hide, flicker, mute, lit, bell, knock, leave))
	ref := func(id int64) unity.PPtr { return unity.PPtr{PathID: id} }
	gm.Scenes[1].Hotspots = []fungus.Hotspot{
		{Message: "bell", Label: "Ring the bell", GameObject: ref(bellObj), Active: true,
			Parents: []fungus.Parent{{GameObject: ref(porch), Active: true}}},
		{Message: "knock", Label: "Knock", GameObject: ref(knocker), Active: true,
			Parents: []fungus.Parent{{GameObject: ref(shed), Active: false}}},
		{Message: "bell", Label: "Ring the bell", GameObject: ref(gong), Active: false},
		{Message: "leave", Label: "Leave", GameObject: ref(gate), Active: true,
			Parents: []fungus.Parent{{GameObject: ref(sign), Active: false}}},
	}
	s := parseFungus(t, gm, gardenOptions())
	for _, c := range []struct {
		picks []string
		want  []string
	}{
		{[]string{"Hide"}, nil},
		{[]string{"Flicker"}, []string{"Ring the bell"}},
		{[]string{"Mute"}, nil},
		{[]string{"Light"}, []string{"Ring the bell", "Leave"}},
	} {
		got := playFungus(t, s, nil, c.picks...)
		if !slices.Equal(got.choices, c.want) {
			t.Errorf("after %q: choices %q, want %q", c.picks, got.choices, c.want)
		}
	}
	got := playFungus(t, s, nil, "Flicker", "Ring")
	if n := len(got.lines); got.lines[n-1] != "Ding." {
		t.Errorf("after the bell: lines %q", got.lines)
	}
	if !slices.Contains(s.Notes, "left out: 1 hotspots under a game object that starts inactive and that nothing played turns on, never offered") {
		t.Errorf("notes %q", s.Notes)
	}
}

// TestFungusParentsByVariable: a game object above a hotspot that
// starts inactive, and that only a SetActive of a variable's state or
// object may turn on, is taken as active, so its hotspot is offered,
// and a note says so.
func TestFungusParentsByVariable(t *testing.T) {
	const gate, sign, door, porch = 503, 602, 504, 603
	for _, byObject := range []bool{false, true} {
		g := &fgame{}
		lit := g.intVar("lit", 0)
		start := g.block("Start", enabled)
		light := g.block("Light", none)
		leave := g.block("Leave", message("leave"))
		start.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Hello."), g.menu("Light", light, false)}
		target, state := vObj(ent("gameObjectRef", vRef(0)), ent("gameObjectVal", vRef(sign))), vObj(ent("booleanRef", vRef(lit.ID)), ent("booleanVal", vBool(false)))
		if byObject {
			target, state = vObj(ent("gameObjectRef", vRef(lit.ID)), ent("gameObjectVal", vRef(0))), vObj(ent("booleanRef", vRef(0)), ent("booleanVal", vBool(true)))
		}
		light.Commands = []*fungus.Cmd{g.cmd("Fungus.SetActive", 0, ent("_targetGameObject", target), ent("activeState", state)),
			g.say(aliceSays, 0, "Bob flips the switch.")}
		leave.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Bye.")}
		gm := gateGame(g.flowchart([]*fungus.Var{lit}, start, light, leave))
		ref := func(id int64) unity.PPtr { return unity.PPtr{PathID: id} }
		gm.Scenes[1].Hotspots = []fungus.Hotspot{
			{Message: "leave", Label: "Leave", GameObject: ref(gate), Active: true, Parents: []fungus.Parent{{GameObject: ref(sign), Active: false}}},
			{Message: "leave", Label: "Leave", GameObject: ref(door), Active: true, Parents: []fungus.Parent{{GameObject: ref(porch), Active: false}}},
		}
		s := parseFungus(t, gm, gardenOptions())
		if got := playFungus(t, s, nil, "Light"); !slices.Equal(got.choices, []string{"Leave"}) {
			t.Errorf("by object %v: choices %q", byObject, got.choices)
		}
		const note = "left out: %d game objects above a hotspot that start inactive, taken as active, as a SetActive of a variable's may turn them on"
		taken, hidden := fmt.Sprintf(note, 1), "left out: 1 hotspots under a game object that starts inactive and that nothing played turns on, never offered"
		if byObject {
			taken, hidden = fmt.Sprintf(note, 2), ""
		}
		if !slices.Contains(s.Notes, taken) || hidden != "" && !slices.Contains(s.Notes, hidden) {
			t.Errorf("by object %v: notes %q", byObject, s.Notes)
		}
	}
}

// TestFungusEndingShown: once a block marks an ending, only the
// hotspots it sets active after that are offered, by their own object
// or one above it; the scene's others are not, even one set active
// just before.
func TestFungusEndingShown(t *testing.T) {
	const bellObj, door, button, card = 500, 501, 502, 600
	g := &fgame{}
	start := g.block("Start", enabled)
	win := g.block("Win", none)
	bell := g.block("Bell", message("bell"))
	open := g.block("Door", message("door"))
	menu := g.block("Menu", message("menu"))
	start.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Hello."), g.menu("Win", win, false)}
	win.Commands = []*fungus.Cmd{g.setActive(door, true), g.say(aliceSays, 0, "You did it."), g.cmd(award, 0, ent("id", vInt(2))),
		g.setActive(card, true)}
	bell.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Ding.")}
	open.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Creak.")}
	menu.Commands = []*fungus.Cmd{g.cmd(goTo, 0, ent("sceneName", vStr("Gate")))}
	gm := gateGame(g.flowchart(nil, start, win, bell, open, menu))
	ref := func(id int64) unity.PPtr { return unity.PPtr{PathID: id} }
	gm.Scenes[1].Hotspots = []fungus.Hotspot{
		{Message: "bell", Label: "Ring the bell", GameObject: ref(bellObj), Active: true},
		{Message: "door", Label: "Open the door", GameObject: ref(door), Active: false},
		{Message: "menu", Label: "Back to the title", GameObject: ref(button), Active: true,
			Parents: []fungus.Parent{{GameObject: ref(card), Active: false}}},
	}
	s := parseFungus(t, gm, gardenOptions())
	got := playFungus(t, s, nil, "Win")
	if want := []string{"Back to the title"}; !slices.Equal(got.choices, want) {
		t.Errorf("after the ending: choices %q, want %q", got.choices, want)
	}
	if got := playFungus(t, s, nil, "Win", "Back"); got.end != "ending 2" {
		t.Errorf("end %q, want ending 2", got.end)
	}
	if got := playFungus(t, s, nil); !slices.Equal(got.choices, []string{"Win"}) {
		t.Errorf("at the start: choices %q", got.choices)
	}
}

// TestFungusAwardOnTheWay: an achievement won along the way, by a block
// that sets no hotspot active after it, hides none of the scene's.
func TestFungusAwardOnTheWay(t *testing.T) {
	g := &fgame{}
	start := g.block("Start", enabled)
	prize := g.block("Prize", none)
	bell := g.block("Bell", message("bell"))
	start.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Hello."), g.menu("Prize", prize, false)}
	prize.Commands = []*fungus.Cmd{g.cmd(award, 0, ent("id", vInt(1))), g.say(aliceSays, 0, "A prize.")}
	bell.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Ding.")}
	gm := gateGame(g.flowchart(nil, start, prize, bell))
	gm.Scenes[1].Hotspots = []fungus.Hotspot{{Message: "bell", Label: "Ring the bell", GameObject: unity.PPtr{PathID: 500}, Active: true}}
	s := parseFungus(t, gm, gardenOptions())
	if got := playFungus(t, s, nil, "Prize"); !slices.Equal(got.choices, []string{"Ring the bell"}) {
		t.Errorf("after the prize: choices %q", got.choices)
	}
}

// TestFungusNestedParents: a hotspot under two game objects a SetActive
// switches is offered only while both are on, and one whose own object
// is above another hotspot's switches both with it.
func TestFungusNestedParents(t *testing.T) {
	const lamp, room, house = 510, 610, 611
	g := &fgame{}
	start := g.block("Start", enabled)
	out := g.block("Out", none)
	outIn := g.block("Gone", none)
	back := g.block("Back", none)
	l := g.block("Lamp", message("lamp"))
	e := g.block("Enter", message("enter"))
	start.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Hello."), g.menu("Out", out, false), g.menu("Gone", outIn, false), g.menu("Back", back, false)}
	out.Commands = []*fungus.Cmd{g.setActive(house, false), g.say(aliceSays, 0, "Hm.")}
	outIn.Commands = []*fungus.Cmd{g.setActive(house, false), g.setActive(room, false), g.setActive(house, true), g.say(aliceSays, 0, "Hm.")}
	back.Commands = []*fungus.Cmd{g.setActive(room, false), g.setActive(house, false), g.setActive(room, true), g.setActive(house, true), g.say(aliceSays, 0, "Hm.")}
	l.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Lit.")}
	e.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "In.")}
	gm := gateGame(g.flowchart(nil, start, out, outIn, back, l, e))
	ref := func(id int64) unity.PPtr { return unity.PPtr{PathID: id} }
	gm.Scenes[1].Hotspots = []fungus.Hotspot{
		{Message: "lamp", Label: "Light the lamp", GameObject: ref(lamp), Active: true,
			Parents: []fungus.Parent{{GameObject: ref(room), Active: true}, {GameObject: ref(house), Active: true}}},
		{Message: "enter", Label: "Enter", GameObject: ref(room), Active: true,
			Parents: []fungus.Parent{{GameObject: ref(house), Active: true}}},
	}
	s := parseFungus(t, gm, gardenOptions())
	for _, c := range []struct {
		pick string
		want []string
	}{{"Out", nil}, {"Gone", nil}, {"Back", []string{"Light the lamp", "Enter"}}} {
		got := playFungus(t, s, nil, c.pick)
		if !slices.Equal(got.choices, c.want) {
			t.Errorf("after %s: choices %q, want %q", c.pick, got.choices, c.want)
		}
	}
}

// TestFungusCodeActives: a game's own command whose code sets game
// objects active or inactive, as FungusOptions.Actives tells, is played
// as SetActives of them, where it is: one its field names, or the one
// a component it names is on. The curtain turns the shed off and the
// porch on, by a component on it, so the bell, under the porch, which
// starts inactive, is offered, and the knocker, under the shed, no
// longer is. Won with a medal, the curtain shows an end card: only the
// bell, set active after it, is offered.
func TestFungusCodeActives(t *testing.T) {
	const bellObj, knocker, porch, shed, porchLight = 500, 501, 600, 601, 700
	const curtain = "Garden.Curtain"
	g := &fgame{}
	start := g.block("Start", enabled)
	draw := g.block("Draw", none)
	wait := g.block("Wait", none)
	win := g.block("Win", none)
	bell := g.block("Bell", message("bell"))
	knock := g.block("Knock", message("knock"))
	pull := func() *fungus.Cmd {
		return g.cmd(curtain, 0, ent("shut", vRef(shed)), ent("show", vRef(porchLight)), ent("time", vNum(1)))
	}
	start.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Hello."), g.menu("Draw", draw, false), g.menu("Wait", wait, false),
		g.menu("Win", win, false)}
	draw.Commands = []*fungus.Cmd{pull(), g.say(aliceSays, 0, "The curtain moves.")}
	wait.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Nothing happens.")}
	win.Commands = []*fungus.Cmd{g.cmd(award, 0, ent("id", vInt(1))), pull()}
	bell.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Ding.")}
	knock.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Knock.")}
	gm := gateGame(g.flowchart(nil, start, draw, wait, win, bell, knock))
	ref := func(id int64) unity.PPtr { return unity.PPtr{PathID: id} }
	sc := gm.Scenes[1]
	sc.Hotspots = []fungus.Hotspot{
		{Message: "bell", Label: "Ring the bell", GameObject: ref(bellObj), Active: true,
			Parents: []fungus.Parent{{GameObject: ref(porch), Active: false}}},
		{Message: "knock", Label: "Knock", GameObject: ref(knocker), Active: true,
			Parents: []fungus.Parent{{GameObject: ref(shed), Active: true}}},
	}
	sc.Owners = map[int64]int64{bellObj: bellObj, knocker: knocker, porch: porch, shed: shed, porchLight: porch}
	o := gardenOptions()
	o.Actives = map[string][]FungusActive{curtain: {{Field: "shut"}, {Field: "show", On: true}}}
	s := parseFungus(t, gm, o)
	for _, c := range []struct {
		picks []string
		want  []string
	}{
		{[]string{"Wait"}, []string{"Knock"}},
		{[]string{"Draw"}, []string{"Ring the bell"}},
		{[]string{"Win"}, []string{"Ring the bell"}},
	} {
		if got := playFungus(t, s, nil, c.picks...); !slices.Equal(got.choices, c.want) {
			t.Errorf("after %q: choices %q, want %q", c.picks, got.choices, c.want)
		}
	}
	if got := playFungus(t, s, nil, "Draw", "Ring"); got.lines[len(got.lines)-1] != "Ding." {
		t.Errorf("after the bell: lines %q", got.lines)
	}
	if !strings.Contains(s.Passages["s1 Win"].Body, "$open_s1_0 to 1") {
		t.Errorf("the medal's curtain doesn't show the bell again:\n%s", s.Passages["s1 Win"].Body)
	}

	// Without the rule, the curtain is a command left out: the bell,
	// under the porch that starts inactive, is never offered.
	s = parseFungus(t, gm, gardenOptions())
	if got := playFungus(t, s, nil, "Draw"); !slices.Equal(got.choices, []string{"Knock"}) {
		t.Errorf("without the rule: choices %q", got.choices)
	}
}

// TestFungusNewGame: the title's New Game, as the caller reads it from
// the game's code, starts the story: the saved keys it deletes that are
// the story's reset, then the porch where the visits saved are over 0,
// else the garden's start shown; the title loaded with no ending marked,
// which the garden's start may reach, stays an ending. A New Game that
// tests a key the story doesn't save or load, saves one it does, or
// starts a scene with no flowchart, leaves Start as it was, and says
// which.
func TestFungusNewGame(t *testing.T) {
	const plain = `<<display "s1">>`
	game := func(medal bool) *fungus.Game {
		g := &fgame{}
		visits := g.intVar("visits", 0)
		start := g.block("Start", enabled)
		start.Commands = []*fungus.Cmd{
			g.cmd("Fungus.LoadVariable", 0, ent("key", vStr("visits")), ent("variable", vRef(visits.ID))),
			g.cmd("Fungus.SaveVariable", 0, ent("key", vStr("roses")), ent("variable", vRef(visits.ID))),
			g.say(aliceSays, 0, "Hello, Bob."),
			g.ifInt("Fungus.If", 0, visits, 0, 0),
		}
		if medal {
			start.Commands = append(start.Commands, g.cmd(award, 1, ent("id", vInt(0))))
		} else {
			start.Commands = append(start.Commands, g.say(aliceSays, 1, "Again?"))
		}
		start.Commands = append(start.Commands, g.cmd("Fungus.End", 0), g.cmd(goTo, 0, ent("sceneName", vStr("Gate"))))
		porch := g.block("Start", enabled)
		porch.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Back so soon?")}
		if medal {
			porch.Commands = append(porch.Commands, g.cmd(award, 0, ent("id", vInt(1))), g.cmd(goTo, 0, ent("sceneName", vStr("Gate"))))
		}
		gm := gateGame(g.flowchart([]*fungus.Var{visits}, start))
		gm.Scenes = append(gm.Scenes, &fungus.Scene{Index: 2, Path: "Assets/Porch.unity", File: "level2",
			Flowcharts: []*fungus.Flowchart{g.flowchart(nil, porch)}})
		return gm
	}
	routed := func() *FungusStart {
		return &FungusStart{Scene: 1, Routes: []FungusRoute{{Key: "visits", Cmp: 3, Value: 0, Scene: 2}}, Resets: []string{"roses", "volume"}, Saves: []string{"day"}}
	}
	o := gardenOptions()
	o.LoadHasKey = true
	o.Start = routed()
	s := parseFungus(t, game(true), o)
	start := "<<set $pp_roses to 0; $pph_roses to 0>>\n<<if $pp_visits gt 0>>[[s2]]<<else>>" + plain + "<<endif>>"
	if got := strings.TrimSpace(s.Passages["Start"].Body); got != start {
		t.Errorf("Start %q, want %q", got, start)
	}
	// The garden's start loads the title with no ending marked where
	// the visits saved aren't 0: that stays an ending.
	if got := strings.TrimSpace(s.Passages["ending"].Body); got != "" {
		t.Errorf("ending %q, want none", got)
	}
	if ends := s.Endings(); !slices.Equal(ends, []string{"ending", "ending 0", "ending 1"}) {
		t.Errorf("endings %q", ends)
	}
	if want := "derived New Game: the title's code starts part 1, or part 2 where a saved number gt 0, 1 saved keys of the story's deleted first; " +
		"the title shown with no ending marked stays an ending, as play may reach it before an ending is marked"; !slices.Contains(s.Derived, want) {
		t.Errorf("derived %q", s.Derived)
	}
	if got := playFungus(t, s, Vars{"pp_visits": 1.0, "pp_roses": 1.0}); !slices.Equal(got.lines, []string{"Back so soon?"}) || got.end != "ending 1" || got.vars["pp_roses"] != 0.0 {
		t.Errorf("a second visit: %q, %v", got.lines, got.vars)
	}
	if got := playFungus(t, s, nil); !slices.Equal(got.lines, []string{"Hello, Bob."}) || got.end != "ending 0" {
		t.Errorf("a first visit: %q, end %q", got.lines, got.end)
	}
	// With no ending marked by achievement, the title so loaded is still
	// one.
	s = parseFungus(t, game(false), o)
	if got := strings.TrimSpace(s.Passages["Start"].Body); got != start {
		t.Errorf("no award: Start %q", got)
	}
	if ends := s.Endings(); !slices.Contains(ends, "ending") || strings.TrimSpace(s.Passages["ending"].Body) != "" {
		t.Errorf("no award: endings %q, ending %q", ends, s.Passages["ending"].Body)
	}
	for what, c := range map[string]struct {
		change func(n *FungusStart)
		why    string
	}{
		"a key not the story's": {func(n *FungusStart) { n.Routes[0].Key = "day" }, "tests a key the story doesn't save or load"},
		"a key the story saves": {func(n *FungusStart) { n.Saves = append(n.Saves, "roses") }, "saves a key the story saves or loads too"},
		"the title":             {func(n *FungusStart) { n.Routes[0].Scene = 0 }, "starts a scene with no flowchart"},
		"no such scene":         {func(n *FungusStart) { n.Scene = 7 }, "starts a scene with no flowchart"},
		"no such comparison":    {func(n *FungusStart) { n.Routes[0].Cmp = 6 }, "makes a comparison Fungus has none for"},
	} {
		o.Start = routed()
		c.change(o.Start)
		s := parseFungus(t, game(true), o)
		if got := strings.TrimSpace(s.Passages["Start"].Body); got != plain {
			t.Errorf("%s: Start %q", what, got)
		}
		if ends := s.Endings(); !slices.Equal(ends, []string{"ending", "ending 0", "ending 1"}) {
			t.Errorf("%s: endings %q", what, ends)
		}
		if !slices.Contains(s.Derived, "derived New Game: none, as the title's code "+c.why) {
			t.Errorf("%s: derived %q", what, s.Derived)
		}
	}
}

// TestFungusNewGameUnmarked: the title loaded with no ending marked is
// played as New Game, and is no ending, where play reaches it only by a
// hotspot under a card that a block sets active once it marks an
// ending, or just before, with nothing the reader can act on between,
// past an If whose every branch marks one; else it stays one: a card
// set active before a line and then the mark, or before an If with no
// Else, or one that starts active, or a block that loads the title
// unmarked as the garden starts.
func TestFungusNewGameUnmarked(t *testing.T) {
	const button, card = 500, 600
	type winning func(g *fgame, show, mark func() *fungus.Cmd) []*fungus.Cmd
	game := func(win winning, shown, open bool) *fungus.Game {
		g := &fgame{}
		start := g.block("Start", enabled)
		won := g.block("Win", none)
		menu := g.block("Menu", message("menu"))
		start.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Hello."), g.menu("Win", won, false)}
		if open {
			start.Commands = append(start.Commands, g.cmd(goTo, 0, ent("sceneName", vStr("Gate"))))
		}
		won.Commands = win(g, func() *fungus.Cmd { return g.setActive(card, true) },
			func() *fungus.Cmd { return g.cmd(award, 0, ent("id", vInt(2))) })
		menu.Commands = []*fungus.Cmd{g.cmd(goTo, 0, ent("sceneName", vStr("Gate")))}
		gm := gateGame(g.flowchart(nil, start, won, menu))
		gm.Scenes[1].Hotspots = []fungus.Hotspot{{Message: "menu", Label: "Back to the title", GameObject: unity.PPtr{PathID: button}, Active: true,
			Parents: []fungus.Parent{{GameObject: unity.PPtr{PathID: card}, Active: shown}}}}
		return gm
	}
	after := func(g *fgame, show, mark func() *fungus.Cmd) []*fungus.Cmd {
		return []*fungus.Cmd{g.say(aliceSays, 0, "You did it."), mark(), show()}
	}
	just := func(g *fgame, show, mark func() *fungus.Cmd) []*fungus.Cmd {
		return []*fungus.Cmd{show(), mark(), g.say(aliceSays, 0, "You did it.")}
	}
	either := func(g *fgame, show, mark func() *fungus.Cmd) []*fungus.Cmd {
		n := g.intVar("tries", 0)
		m := mark()
		m.Indent = 1
		other := g.cmd(award, 1, ent("id", vInt(1)))
		return []*fungus.Cmd{show(), g.set(0, n, 0, 1), g.ifInt(fcIf, 0, n, 0, 1), m, g.cmd(fcElse, 0), other, g.cmd(fcEnd, 0)}
	}
	line := func(g *fgame, show, mark func() *fungus.Cmd) []*fungus.Cmd {
		return []*fungus.Cmd{show(), g.say(aliceSays, 0, "You did it."), mark()}
	}
	half := func(g *fgame, show, mark func() *fungus.Cmd) []*fungus.Cmd {
		n := g.intVar("tries", 0)
		m := mark()
		m.Indent = 1
		return []*fungus.Cmd{show(), g.ifInt(fcIf, 0, n, 0, 1), m, g.cmd(fcEnd, 0)}
	}
	o := gardenOptions()
	o.Start = &FungusStart{Scene: 1}
	for what, win := range map[string]winning{"after the mark": after, "just before the mark": just, "before an If, each way marked": either} {
		s := parseFungus(t, game(win, false, false), o)
		if ends := s.Endings(); slices.Contains(ends, "ending") {
			t.Errorf("%s: endings %q", what, ends)
		}
		if got := strings.TrimSpace(s.Passages["ending"].Body); got != "[[s1]]" {
			t.Errorf("%s: ending %q", what, got)
		}
		if want := "derived New Game: the title's code starts part 1; " +
			"the title shown with no ending marked is played as New Game, not listed as an ending"; !slices.Contains(s.Derived, want) {
			t.Errorf("%s: derived %q", what, s.Derived)
		}
	}
	s := parseFungus(t, game(after, false, false), o)
	if got := playFungus(t, s, nil, "Win", "Back"); got.end != "ending 2" {
		t.Errorf("end %q, want ending 2", got.end)
	}
	for what, gm := range map[string]*fungus.Game{
		"the card set active before a line":     game(line, false, false),
		"the card set active before an If":      game(half, false, false),
		"the card active from the start":        game(after, true, false),
		"the title loaded as the garden starts": game(after, false, true),
	} {
		s := parseFungus(t, gm, o)
		if ends := s.Endings(); !slices.Equal(ends, []string{"ending", "ending 2"}) {
			t.Errorf("%s: endings %q", what, ends)
		}
		if got := strings.TrimSpace(s.Passages["ending"].Body); got != "" {
			t.Errorf("%s: ending %q", what, got)
		}
	}
	// Without New Game, the title so loaded is an ending, as before.
	s = parseFungus(t, game(after, false, false), gardenOptions())
	if ends := s.Endings(); !slices.Equal(ends, []string{"ending", "ending 2"}) {
		t.Errorf("without New Game: endings %q", ends)
	}
}

func TestFungusFollowsOnlyAvailableViewTransition(t *testing.T) {
	const (
		panel = 500
		hall  = 501
		back  = 502
		bell  = 503
		note  = 504
		fade  = "Garden.FadePanels"
	)
	for _, tc := range []struct {
		name        string
		alternate   bool
		changesView bool
		hidesPanel  bool
		menu        bool
		want        []string
	}{
		{"only a view transition", false, true, true, false, []string{"Ring the bell"}},
		{"another action is available", true, true, true, false, []string{"Close the panel", "Read the note"}},
		{"ordinary interaction", false, false, true, false, []string{"Close the panel"}},
		{"transition leaves the control active", false, true, false, false, []string{"Close the panel"}},
		{"menu and view transition", true, true, true, true, []string{"Continue reading", "Leave this view"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := &fgame{}
			start := g.block("Start", enabled)
			close := g.block("Close", message("close"))
			exit := g.block("Hall", none)
			ring := g.block("Bell", message("ring"))
			read := g.block("Note", message("read"))
			fc := g.flowchart(nil, start, close, exit, ring, read)
			start.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "The panel opens.")}
			if tc.menu {
				start.Commands = append(start.Commands, g.menu("Continue reading", read, false))
			}
			close.Commands = []*fungus.Cmd{g.invoke("GoToHall", fc.ID)}
			exit.Commands = []*fungus.Cmd{g.cmd(fade, 0, ent("hide", vRef(panel)), ent("show", vRef(hall))),
				g.say(aliceSays, 0, "Alice waits in the hall.")}
			if !tc.hidesPanel {
				exit.Commands = append(exit.Commands, g.setActive(panel, true))
			}
			ring.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "A bell rings.")}
			read.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "A note is pinned here.")}
			game := gateGame(fc)
			ref := func(id int64) unity.PPtr { return unity.PPtr{PathID: id} }
			scene := game.Scenes[1]
			scene.Owners = map[int64]int64{panel: panel, hall: hall}
			scene.Hotspots = []fungus.Hotspot{
				{Message: "close", Label: "Close the panel", Active: true, GameObject: ref(back),
					Parents: []fungus.Parent{{GameObject: ref(panel), Active: true}}},
				{Message: "ring", Label: "Ring the bell", Active: true, GameObject: ref(bell),
					Parents: []fungus.Parent{{GameObject: ref(hall), Active: false}}},
				{Message: "read", Label: "Read the note", Active: tc.alternate, GameObject: ref(note)},
			}
			if tc.menu {
				scene.Hotspots[0].Label = scene.Hotspots[0].Message
			}
			opts := gardenOptions()
			opts.Runs = map[string]FungusRun{"Garden.Keeper::GoToHall": {
				Params: 1, Flowchart: 0, Block: "Hall", BlockArg: -1, Stops: true,
			}}
			opts.Actives = map[string][]FungusActive{fade: {{Field: "hide"}, {Field: "show", On: true}}}
			opts.ViewTransitions = map[string]bool{fade: tc.changesView}
			s := parseFungus(t, game, opts)
			got := playFungus(t, s, nil)
			if !slices.Equal(got.choices, tc.want) {
				t.Errorf("choices %q, want %q", got.choices, tc.want)
			}
			if slices.Equal(tc.want, []string{"Ring the bell"}) && !slices.Equal(got.lines, []string{"The panel opens.", "Alice waits in the hall."}) {
				t.Errorf("transition lines %q", got.lines)
			}
		})
	}
}

func TestFungusJoinsOpeningPlayerLinesInChoice(t *testing.T) {
	g := &fgame{}
	start := g.block("Start", enabled)
	reply := g.block("Reply", none)
	start.Commands = []*fungus.Cmd{g.menu("Answer", reply, false)}
	reply.Commands = []*fungus.Cmd{
		g.say("Fungus.Say", 0, "I found it"),
		g.say("Fungus.Say", 0, "Ready?"),
		g.say(aliceSays, 0, "Yes."),
	}
	s := parseFungus(t, gateGame(g.flowchart(nil, start, reply)), gardenOptions())
	r, err := s.Render(s.Passages[s.Start], Vars{}, Visits{})
	if err != nil || len(r.Choices) != 1 || r.Choices[0].Reply != "I found it" ||
		r.Choices[0].KeyboardReply != "I found it. Ready?" || r.Choices[0].KeyboardLines != 1 {
		t.Fatalf("choice replies %+v, error %v", r.Choices, err)
	}
	got := playFungus(t, s, nil, "Answer")
	if want := []string{"> I found it", "> Ready?", "Yes."}; !slices.Equal(got.lines, want) {
		t.Errorf("lines %q, want %q", got.lines, want)
	}
}

func TestFungusShowsImageRevealedAfterThought(t *testing.T) {
	g := &fgame{}
	start := g.block("Start", enabled)
	start.Commands = []*fungus.Cmd{
		g.say(bobThinks, 0, "I opened the window."),
		g.setActive(500, true),
		g.cmd("Fungus.FadeUI", 0, ent("targetObjects", layout.Value{Items: []layout.Value{vRef(500)}}),
			ent("targetAlpha", vObj(ent("floatVal", vNum(1))))),
	}
	game := gateGame(g.flowchart(nil, start))
	game.Scenes[1].UISprites = map[int64]unity.PPtr{500: {PathID: 501}}
	opts := gardenOptions()
	opts.PictureName = func(*fungus.Scene, unity.PPtr) string { return "garden.png" }
	s := parseFungus(t, game, opts)
	s.Picture = &Picture{Open: func(string) ([]byte, error) { return nil, nil }}
	r, err := s.Render(s.Passages[s.Start], Vars{}, Visits{})
	if err != nil || r.Pictures[0] != "garden.png" || !r.Thoughts[0] {
		t.Fatalf("thought and image must share a line: %+v, %v", r, err)
	}
}

func TestFungusUsesFadeTimingForRevealedChild(t *testing.T) {
	g := &fgame{}
	start := g.block("Start", enabled)
	start.Commands = []*fungus.Cmd{
		g.say(bobThinks, 0, "I opened the window."),
		g.setActive(500, true),
		g.cmd("Fungus.FadeUI", 0, ent("targetObjects", layout.Value{Items: []layout.Value{vRef(500)}}),
			ent("targetAlpha", vObj(ent("floatVal", vNum(1)))),
			ent("duration", vObj(ent("floatVal", vNum(1.5))))),
		g.setActive(501, true),
	}
	game := gateGame(g.flowchart(nil, start))
	scene := game.Scenes[1]
	scene.UISprites = map[int64]unity.PPtr{500: {PathID: 600}, 501: {PathID: 601}}
	scene.LargeArt = map[int64]bool{500: true, 501: true}
	scene.ArtParents = map[int64][]int64{501: {500}}
	opts := gardenOptions()
	opts.PictureName = func(_ *fungus.Scene, sprite unity.PPtr) string {
		return strconv.FormatInt(sprite.PathID, 10) + ".png"
	}
	s := parseFungus(t, game, opts)
	s.Picture = &Picture{Open: func(string) ([]byte, error) { return nil, nil }}
	r, err := s.Render(s.Passages[s.Start], Vars{}, Visits{})
	if err != nil || len(r.Pictures) != 1 || r.Pictures[1] != "601.png" || !r.Thoughts[0] ||
		!slices.Equal(r.Beats, []time.Duration{0, 1500 * time.Millisecond}) {
		t.Fatalf("expected a thought followed by only the revealed image after the fade: %+v, %v", r, err)
	}
}

func TestFungusTransitionShowsPreparedChildInsteadOfBackdrop(t *testing.T) {
	g := &fgame{}
	start := g.block("Start", enabled)
	start.Commands = []*fungus.Cmd{
		g.setActive(500, true),
		g.cmd("Garden.ChangeView", 0, ent("next", vRef(550))),
		g.say(aliceSays, 0, "What a view."),
		g.cmd("Garden.ChangeView", 0, ent("next", vRef(600))),
	}
	game := gateGame(g.flowchart(nil, start))
	scene := game.Scenes[1]
	scene.UISprites = map[int64]unity.PPtr{500: {PathID: 700}, 550: {PathID: 750}, 600: {PathID: 800}}
	scene.LargeArt = map[int64]bool{500: true, 550: true, 600: true}
	scene.ArtParents = map[int64][]int64{500: {550}}
	scene.Owners = map[int64]int64{550: 550, 600: 600}
	opts := gardenOptions()
	opts.ViewTransitions = map[string]bool{"Garden.ChangeView": true}
	opts.Actives = map[string][]FungusActive{"Garden.ChangeView": {{Field: "next", On: true}}}
	opts.PictureName = func(_ *fungus.Scene, sprite unity.PPtr) string {
		return strconv.FormatInt(sprite.PathID, 10) + ".png"
	}
	s := parseFungus(t, game, opts)
	s.Picture = &Picture{Open: func(string) ([]byte, error) { return nil, nil }}
	r, err := s.Render(s.Passages[s.Start], Vars{}, Visits{})
	if err != nil || len(r.Pictures) != 2 || r.Pictures[0] != "700.png" || r.Pictures[2] != "800.png" {
		t.Fatalf("expected only the prepared child and the next view: %+v, %v", r, err)
	}
}

func TestFungusShowsOpeningArtAndLargePanelFade(t *testing.T) {
	g := &fgame{}
	start := g.block("Start", enabled)
	start.Commands = []*fungus.Cmd{
		g.cmd("Garden.ChangeView", 0, ent("next", vRef(550))),
		g.setActive(500, true),
		g.cmd("Fungus.PlaySFX", 0),
		g.cmd("Fungus.FadeUI", 0, ent("targetObjects", layout.Value{Items: []layout.Value{vRef(500)}}),
			ent("targetAlpha", vObj(ent("floatVal", vNum(1)))),
			ent("duration", vObj(ent("floatVal", vNum(0.5))))),
		g.setActive(600, true),
		g.say(aliceSays, 0, "Come in."),
	}
	game := gateGame(g.flowchart(nil, start))
	scene := game.Scenes[1]
	scene.OpeningArt = unity.PPtr{PathID: 700}
	scene.UISprites = map[int64]unity.PPtr{500: {PathID: 800}, 600: {PathID: 900}, 550: {PathID: 5500}}
	scene.LargeArt = map[int64]bool{500: true, 550: true}
	scene.RevealBackdrops = map[int64]bool{550: true}
	scene.Owners = map[int64]int64{550: 550}
	opts := gardenOptions()
	opts.ViewTransitions = map[string]bool{"Garden.ChangeView": true}
	opts.Actives = map[string][]FungusActive{"Garden.ChangeView": {{Field: "next", On: true}}}
	opts.PictureName = func(_ *fungus.Scene, sprite unity.PPtr) string {
		return strconv.FormatInt(sprite.PathID, 10) + ".png"
	}
	s := parseFungus(t, game, opts)
	s.Picture = &Picture{Open: func(string) ([]byte, error) { return nil, nil }}
	r, err := s.Render(s.Passages[s.Start], Vars{}, Visits{})
	if err != nil || len(r.Pictures) != 2 || r.Pictures[0] != "700.png" || r.Pictures[1] != "800.png" || !slices.Equal(r.Beats, []time.Duration{0, 500 * time.Millisecond, 0}) {
		t.Fatalf("expected only the opening view and the revealed panel: %+v, %v", r, err)
	}
}

// TestJoinSentences: lines join with a period only where a line ends
// in no mark of its own; a comma, colon, semicolon or dash is kept as
// written.
func TestJoinSentences(t *testing.T) {
	for _, c := range []struct {
		lines []string
		want  string
	}{
		{[]string{"Hi Bob", "Ready?"}, "Hi Bob. Ready?"},
		{[]string{"Hi Bob!", "Ready?"}, "Hi Bob! Ready?"},
		{[]string{"Well,", "maybe"}, "Well, maybe"},
		{[]string{"Listen:", "now"}, "Listen: now"},
		{[]string{"Wait;", "no"}, "Wait; no"},
		{[]string{"So -", "fine"}, "So - fine"},
		{[]string{"So —", "fine"}, "So — fine"},
		{[]string{"He said \"hi,\"", "then left"}, "He said \"hi,\" then left"},
	} {
		if got := JoinSentences(c.lines); got != c.want {
			t.Errorf("JoinSentences(%q) = %q, want %q", c.lines, got, c.want)
		}
	}
}

// TestFungusUnrunHandlers: a block started by a handler of a kind that
// isn't played is noted by the handler's class.
func TestFungusUnrunHandlers(t *testing.T) {
	g := &fgame{}
	start := g.block("Start", enabled)
	start.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "Hello, Bob.")}
	keyed := g.block("Keyed", fungus.Handler{Kind: "Fungus.KeyPressed"})
	keyed.Commands = []*fungus.Cmd{g.say(aliceSays, 0, "A key.")}
	s := parseFungus(t, gateGame(g.flowchart(nil, start, keyed)), gardenOptions())
	if !slices.Contains(s.Notes, "left out: 1 blocks started by Fungus.KeyPressed, which isn't played") {
		t.Errorf("notes %q", s.Notes)
	}
}

// TestFungusNewerForms: an If and a SetVariable saved in the form newer
// Fungus uses, with the variable in an anyVar, aren't run: the If is
// taken as false and both are noted.
func TestFungusNewerForms(t *testing.T) {
	g := &fgame{}
	n := g.intVar("rings", 0)
	start := g.block("Start", enabled)
	anyVar := ent("anyVar", vObj(ent("variable", vRef(n.ID)), ent("data", vObj(ent("integerData", g.intData(1))))))
	start.Commands = []*fungus.Cmd{
		g.cmd("Fungus.SetVariable", 0, ent("variable", vRef(0)), ent("setOperator", vInt(0)), anyVar),
		g.cmd("Fungus.If", 0, ent("variable", vRef(0)), ent("compareOperator", vInt(0)), anyVar),
		g.say(aliceSays, 1, "Set."),
		g.cmd("Fungus.Else", 0),
		g.say(aliceSays, 1, "Not set."),
		g.cmd("Fungus.End", 0),
	}
	s := parseFungus(t, gateGame(g.flowchart([]*fungus.Var{n}, start)), gardenOptions())
	got := playFungus(t, s, nil)
	if want := []string{"Not set."}; !slices.Equal(got.lines, want) {
		t.Errorf("lines %q, want %q", got.lines, want)
	}
	for _, want := range []string{
		"left out: 1 If and ElseIf commands in the form newer Fungus saves, which isn't read, taken as false",
		"left out: 1 SetVariable commands in the form newer Fungus saves, which isn't read",
	} {
		if !slices.Contains(s.Notes, want) {
			t.Errorf("notes %q, want %q", s.Notes, want)
		}
	}
}

// TestFungusSelfCall: a block's call of itself, in a mode that waits,
// plays it again from its first command, as Fungus does, and nothing
// after the call is played that time round.
func TestFungusSelfCall(t *testing.T) {
	for _, mode := range []int64{callWait, callContinue, callStop} {
		g := &fgame{}
		n := g.intVar("rounds", 0)
		start := g.block("Start", enabled)
		start.Commands = []*fungus.Cmd{
			g.say(aliceSays, 0, "Round."),
			g.ifInt("Fungus.If", 0, n, 2, 2), // rounds < 2
			g.set(1, n, setAdd, 1),
			g.call(start, mode, 1),
			g.say(aliceSays, 1, "Not played."),
			g.cmd("Fungus.End", 0),
			g.say(aliceSays, 0, "Out."),
		}
		s := parseFungus(t, gateGame(g.flowchart([]*fungus.Var{n}, start)), gardenOptions())
		got := playFungus(t, s, nil)
		if want := []string{"Round.", "Round.", "Round.", "Out."}; !slices.Equal(got.lines, want) {
			t.Errorf("mode %d: lines %q, want %q", mode, got.lines, want)
		}
		for _, note := range s.Notes {
			if strings.Contains(note, "inside itself") {
				t.Errorf("mode %d: note %q", mode, note)
			}
		}
	}
}

// TestFungusSelfCallWaited: a block that calls itself, in a block
// another waits for, is played once, and its caller goes on after it.
func TestFungusSelfCallWaited(t *testing.T) {
	for _, mode := range []int64{callWait, callContinue} {
		g := &fgame{}
		n := g.intVar("rounds", 0)
		start := g.block("Start", enabled)
		loop := g.block("Loop", none)
		start.Commands = []*fungus.Cmd{
			g.say(aliceSays, 0, "Before."),
			g.call(loop, callWait, 0),
			g.say(aliceSays, 0, "After."),
		}
		loop.Commands = []*fungus.Cmd{
			g.say(aliceSays, 0, "Round."),
			g.ifInt("Fungus.If", 0, n, 2, 2), // rounds < 2
			g.set(1, n, setAdd, 1),
			g.call(loop, mode, 1),
			g.cmd("Fungus.End", 0),
		}
		s := parseFungus(t, gateGame(g.flowchart([]*fungus.Var{n}, start, loop)), gardenOptions())
		got := playFungus(t, s, nil)
		if want := []string{"Before.", "Round.", "After."}; !slices.Equal(got.lines, want) {
			t.Errorf("mode %d: lines %q, want %q", mode, got.lines, want)
		}
		found := false
		for _, note := range s.Skipped {
			found = found || strings.Contains(note, "another waits for")
		}
		if !found {
			t.Errorf("mode %d: no note in %q", mode, s.Skipped)
		}
	}
}

// TestFungusCharacters: with no speakers given, stock Says of Fungus
// characters are each character's: the reader's, plain or tagged by the
// character's name, as Says of a class of the game's would be; the
// plain one's name is the story's Plain.
func TestFungusCharacters(t *testing.T) {
	g := &fgame{}
	alice, bob, keeper := g.next(), g.next(), g.next()
	says := func(who int64, text string) *fungus.Cmd {
		return g.cmd("Fungus.Say", 0, ent("character", vRef(who)), ent("storyText", vStr(text)), ent("extendPrevious", vBool(false)))
	}
	start := g.block("Start", enabled)
	gate := g.block("Gate", none)
	path := g.block("Path", none)
	start.Commands = []*fungus.Cmd{says(alice, "Hi, Bob."), says(alice, "The gate or the path?"), says(keeper, "Who goes there?"),
		g.menu("The gate", gate, false), g.menu("The path", path, false)}
	gate.Commands = []*fungus.Cmd{says(bob, "The gate, then."), says(alice, "Good.")}
	path.Commands = []*fungus.Cmd{says(bob, "The path.")}
	gm := gateGame(g.flowchart(nil, start, gate, path))
	gm.Scenes[1].Characters = map[int64]string{alice: "Alice", bob: "Bob", keeper: "Gate keeper"}
	s := parseFungus(t, gm, FungusOptions{})
	got := playFungus(t, s, nil, "The gate")
	want := []string{"Hi, Bob.", "The gate or the path?", "**Gate keeper:** Who goes there?", "> The gate, then.", "Good."}
	if !slices.Equal(got.lines, want) {
		t.Errorf("lines %q, want %q", got.lines, want)
	}
	if s.Player != "me" {
		t.Errorf("player %q", s.Player)
	}
	if s.Plain != "Alice" {
		t.Errorf("plain speaker %q, want the character's name", s.Plain)
	}
}
