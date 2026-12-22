package ink

import (
	"reflect"
	"strings"
	"testing"
)

// All fixtures are invented, in the shapes inklecate writes.

// usesStory declares day 0, fee 50, coins 100, mood 0, score 10, spot 0,
// door 0, seen 0 and ready (a boolean), and uses each one its own way.
const usesStory = `{"inkVersion":21,"root":[
["ev",{"VAR?":"day"},10,"<","/ev",
[{"->":".^.b","c":true},
{"b":["^Alice = Early days.","\n",{"->":"later"},null]}],
"nop",
"^Bob = The fee is ","ev",{"VAR?":"fee"},"out","/ev","\n",
"^Alice = You have ","ev",{"VAR?":"coins"},"out","/ev","^ coins.","\n",
"ev",{"VAR?":"coins"},30,"-","/ev",{"VAR=":"coins","re":true},
"ev",{"VAR?":"coins"},0,">","/ev",{"->":"later","c":true},
"ev",20,{"VAR?":"coins"},"<=","/ev",{"->":"later","c":true},
"ev",{"VAR?":"coins"},0,">","/ev",{"->":"later","c":true},
"ev",{"VAR?":"mood"},5,"_","<","/ev",{"->":"later","c":true},
"ev",{"VAR?":"mood"},-2,"==","/ev",{"->":"later","c":true},
"ev",{"VAR?":"mood"},"out","/ev","\n",
"ev",{"VAR?":"mood"},1,"-","/ev",{"VAR=":"mood","re":true},
"ev",{"VAR?":"score"},3,"-","/ev",{"VAR=":"score","re":true},
"ev",{"VAR?":"score"},0,">","/ev",{"->":"later","c":true},
"ev",{"VAR?":"score"},{"VAR?":"day"},"+","/ev",{"temp=":"score","re":true},
"ev",3,"/ev",{"VAR=":"spot","re":true},
"ev",7,"/ev",{"VAR=":"spot","re":true},
"ev",3,"/ev",{"VAR=":"spot","re":true},
"ev",1,"/ev",{"VAR=":"door","re":true},
"ev",{"VAR?":"ready"},"/ev",{"->":"later","c":true},
"ev",{"VAR?":"seen"},"/ev",{"VAR=":"door","re":true},
"ev",{"VAR?":"fee"},"/ev",{"temp=":"left"},
"done",null],
"done",
{"later":["^Alice = Later.","\n","end",null],
"global decl":["ev",0,{"VAR=":"day"},50,{"VAR=":"fee"},100,{"VAR=":"coins"},0,{"VAR=":"mood"},10,{"VAR=":"score"},0,{"VAR=":"spot"},0,{"VAR=":"door"},0,{"VAR=":"seen"},false,{"VAR=":"ready"},"/ev","end",null]}]}`

func TestUses(t *testing.T) {
	u := prog(t, usesStory).Uses()
	if len(u) != 9 {
		t.Fatalf("Uses has %d globals, want 9: %v", len(u), u)
	}
	want := map[string]VarUse{
		"day": {Decl: IntVal(0), Kind: KInt, Reads: 2, Cmps: []Cmp{{"<", 10}}, Ordered: true, Other: 0},
		"fee": {Decl: IntVal(50), Kind: KInt, Reads: 2, Printed: true, Other: 1},
		"coins": {Decl: IntVal(100), Kind: KInt, Reads: 5, Assigns: 1, NonLiteral: 1,
			Cmps: []Cmp{{">", 0}, {">=", 20}}, Printed: true, SubConst: true, Ordered: true},
		"mood": {Decl: IntVal(0), Kind: KInt, Reads: 4, Assigns: 1, NonLiteral: 1,
			Cmps: []Cmp{{"<", -5}, {"==", -2}}, Printed: true, SubConst: true, Ordered: true},
		"score": {Decl: IntVal(10), Kind: KInt, Reads: 3, Assigns: 2, NonLiteral: 2,
			Cmps: []Cmp{{">", 0}}, SubConst: true, Ordered: true},
		"spot":  {Decl: IntVal(0), Kind: KInt, Assigns: 3, Literals: []int{3, 7}},
		"door":  {Decl: IntVal(0), Kind: KInt, Assigns: 2, Literals: []int{1}, NonLiteral: 1},
		"seen":  {Decl: IntVal(0), Kind: KInt, Reads: 1, Other: 1},
		"ready": {Decl: IntVal(0), Kind: KBool, Reads: 1, Other: 1},
	}
	// day is read twice: in its own condition and as an operand of +.
	for name, w := range want {
		if !reflect.DeepEqual(u[name], w) {
			t.Errorf("%s:\n got %+v\nwant %+v", name, u[name], w)
		}
	}
}

// The global declarations are not uses, and an assignment to a temporary
// that shares no name with a global changes nothing.
func TestUsesIgnoresDeclarations(t *testing.T) {
	src := `{"inkVersion":21,"root":[["^Alice = Hi.","\n","done",null],"done",
{"global decl":["ev",4,{"VAR=":"spot"},"/ev","end",null]}]}`
	u := prog(t, src).Uses()["spot"]
	if want := (VarUse{Decl: IntVal(4), Kind: KInt}); !reflect.DeepEqual(u, want) {
		t.Errorf("got %+v, want %+v", u, want)
	}
}

// The uses of a value duplicated for a switch ("du", constant, "==")
// are comparisons, and a variable divert is a read.
func TestUsesSwitchAndVariableDivert(t *testing.T) {
	src := `{"inkVersion":21,"root":[
["ev",{"VAR?":"spot"},"/ev",["du",1,"==",{"->":".^.b","c":true},{"b":["pop","^Alice = One.","\n","done",null]}],
["du",2,"==",{"->":".^.b","c":true},{"b":["pop","^Alice = Two.","\n","done",null]}],"pop",
{"->":"where","var":true},"done",null],"done",
{"global decl":["ev",0,{"VAR=":"spot"},{"^->":"0"},{"VAR=":"where"},"/ev","end",null]}]}`
	u := prog(t, src).Uses()
	if got, want := u["spot"].Cmps, []Cmp{{"==", 1}, {"==", 2}}; !reflect.DeepEqual(got, want) {
		t.Errorf("spot cmps %v, want %v", got, want)
	}
	if u["spot"].Reads != 1 || u["spot"].Ordered {
		t.Errorf("spot %+v", u["spot"])
	}
	if w := u["where"]; w.Reads != 1 || w.Kind != KDivertTarget || w.Decl.Kind != ValDivert {
		t.Errorf("where %+v", w)
	}
}

// endStory: a menu of two choices, each leading to an ending knot, a
// third choice whose start content returns through a "$r" divert target
// to a choice reaching a fourth ending, and a knot no divert reaches.
const endStory = `{"inkVersion":21,"root":[
["^Alice = Coffee or tea?","\n",
"ev","str","^Coffee","/str","/ev",{"*":".^.c-0","flg":20},
"ev","str","^Tea","/str","/ev",{"*":".^.c-1","flg":20},
"ev",{"^->":"0.$r1"},{"temp=":"$r"},
"str",{"->":".^.s"},
[{"#n":"$r1"}],
"/str","/ev",{"*":".^.c-2","flg":18},
{"c-0":["^Bob = Coffee.","\n",{"->":"good"},null],
"c-1":["^Bob = Tea.","\n",{"->":"bad"},null],
"c-2":["^Bob = Bye.","\n",{"->":"wave"},null],
"s":["^Wave",{"->":"$r","var":true},null]}],
"done",
{"good":["^Alice = Lovely.","\n","end",null],
"bad":["^Alice = Oh no.","\n","end",null],
"wave":["^Alice = Bye then.","\n","end",null],
"lost":["^Alice = Nobody comes here.","\n","end",null],
"global decl":["ev","/ev","end",null]}]}`

func endOf(t *testing.T, p *Program, knot string) string {
	t.Helper()
	var id string
	p.Knot(knot).Walk(func(o *Object) bool {
		if o.Kind == KCmd && o.Text == "end" {
			id = EndID(o)
		}
		return true
	})
	if id == "" {
		t.Fatalf("no end in %s", knot)
	}
	return id
}

func TestStaticEnds(t *testing.T) {
	p := prog(t, endStory)
	good, bad, wave, lost := endOf(t, p, "good"), endOf(t, p, "bad"), endOf(t, p, "wave"), endOf(t, p, "lost")
	ids := map[string]bool{good: true, bad: true, wave: true, lost: true}
	if len(ids) != 4 {
		t.Fatalf("ending ids are not distinct: %v", ids)
	}
	for _, id := range []string{good, bad, wave, lost} {
		if len(id) != 16 || strings.Trim(id, "0123456789abcdef") != "" {
			t.Errorf("id %q is not 16 hex digits", id)
		}
	}
	got := p.Ends(false)
	want := sorted(good, bad, wave)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Ends(false) = %v, want %v (the unreachable one left out)", got, want)
	}
	var done *Object
	for _, o := range p.Root.Content {
		if o.Kind == KCmd && o.Text == "done" {
			done = o
		}
	}
	if got, want := p.Ends(true), sorted(good, bad, wave, EndID(done)); !reflect.DeepEqual(got, want) {
		t.Errorf("Ends(true) = %v, want %v (the root's done too)", got, want)
	}
	if got, want := p.ChoicePoints(), []string{"0.13", "0.22", "0.7"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ChoicePoints = %v, want %v", got, want)
	}
}

func sorted(s ...string) []string {
	out := append([]string(nil), s...)
	for i := range out {
		for j := i + 1; j < len(out); j++ {
			if out[j] < out[i] {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}

// Ending ids hash content, not positions: a line inserted earlier in the
// same knot, in another knot or before the menu leaves them all as they
// were; editing the ending's own last line changes only its id.
func TestEndIDsStable(t *testing.T) {
	base := prog(t, endStory).Ends(true)
	same := map[string]string{
		"earlier in the same knot": strings.Replace(endStory, `"good":[`, `"good":["^Alice = Hmm.","\n",`, 1),
		"in another knot":          strings.Replace(endStory, `"bad":[`, `"bad":["^Alice = Wait.","\n",`, 1),
		"before the menu":          strings.Replace(endStory, `["^Alice = Coffee or tea?"`, `["^Alice = Morning!","\n","^Alice = Coffee or tea?"`, 1),
		"in an unreachable knot":   strings.Replace(endStory, `"lost":[`, `"lost":["^Bob = Hello?","\n",`, 1),
	}
	for name, src := range same {
		if src == endStory {
			t.Fatalf("%s: the edit did not apply", name)
		}
		if got := prog(t, src).Ends(true); !reflect.DeepEqual(got, base) {
			t.Errorf("a line %s changed the ids: %v, was %v", name, got, base)
		}
	}
	p := prog(t, strings.Replace(endStory, `^Alice = Lovely.`, `^Alice = Lovely!`, 1))
	got := p.Ends(true)
	if !reflect.DeepEqual(sorted(got...), got) || len(got) != len(base) {
		t.Fatalf("Ends not sorted or wrong length: %v", got)
	}
	m := map[string]bool{}
	for _, id := range base {
		m[id] = true
	}
	n := 0
	for _, id := range got {
		if !m[id] {
			n++
		}
	}
	if n != 1 {
		t.Errorf("editing an ending's last line changed %d ids, want 1", n)
	}
}

// Two ends after the same line in the same knot get distinct ids, and a
// knot's stitch is its own named container.
func TestEndIDOrdinalAndStitch(t *testing.T) {
	src := `{"inkVersion":21,"root":[[{"->":"twice"},"done",null],"done",
{"twice":[["ev",1,"/ev",
[{"->":".^.b","c":true},
{"b":["^Alice = Same.","\n","end",null]}],
"^Alice = Same.","\n","end",{"->":".^.^.part"},null],
{"part":["^Alice = Same.","\n","end",null]}],
"global decl":["ev","/ev","end",null]}]}`
	p := prog(t, src)
	var ends []*Object
	p.Knot("twice").Walk(func(o *Object) bool {
		if o.Kind == KCmd && o.Text == "end" {
			ends = append(ends, o)
		}
		return true
	})
	if len(ends) != 3 {
		t.Fatalf("%d ends", len(ends))
	}
	ids := map[string]bool{}
	for _, o := range ends {
		ids[EndID(o)] = true
	}
	if len(ids) != 3 {
		t.Errorf("ids not distinct: %v", ids)
	}
	if got := Named(ends[2]); got != "twice.part" {
		t.Errorf("Named(stitch end) = %q", got)
	}
	if got := Named(ends[0]); got != "twice" {
		t.Errorf("Named(knot end) = %q", got)
	}
	if got := Named(p.Root.Content[1]); got != "" {
		t.Errorf("Named(root done) = %q", got)
	}
}

// A value read inside string building (a choice's label) is a read and a
// print, and a global passed by reference is a read the scan cannot
// follow.
func TestUsesInStringAndByRef(t *testing.T) {
	src := `{"inkVersion":21,"root":[
["^Alice = Pick one.","\n",
"ev","str","^You have ","ev",{"VAR?":"spot"},"out","/ev","^ left","/str","/ev",{"*":".^.c-0","flg":20},
{"c-0":["\n","done",null]}],
"ev",{"^var":"day","ci":-1},"/ev",{"f()":"nudge"},"pop",
"ev",{"VAR?":"day"},3,"<","/ev",{"->":"nudge","c":true},
"done",
{"nudge":["ev",0,"/ev","~ret",null],
"global decl":["ev",0,{"VAR=":"spot"},0,{"VAR=":"day"},"/ev","end",null]}]}`
	u := prog(t, src).Uses()
	if want := (VarUse{Decl: IntVal(0), Kind: KInt, Reads: 1, Printed: true}); !reflect.DeepEqual(u["spot"], want) {
		t.Errorf("spot:\n got %+v\nwant %+v", u["spot"], want)
	}
	if d := u["day"]; d.Reads != 2 || d.ByRef != 1 || d.Other != 1 || d.Assigns != 0 {
		t.Errorf("day %+v", d)
	}
}

// menuStory: a menu whose second choice ends with no line of its own.
const menuStory = `{"inkVersion":21,"root":[
["^Alice = Linger or depart?","\n",
"ev","str","^Linger","/str","/ev",{"*":".^.c-0","flg":20},
"ev","str","^Depart","/str","/ev",{"*":".^.c-1","flg":20},
{"c-0":["\n",{"->":"stay"},null],
"c-1":["end",null]}],
"done",
{"stay":["^Bob = Lingering.","\n","end",null],
"global decl":["ev","/ev","end",null]}]}`

// gatherStory: two choice branches meeting at a gather that ends with no
// line of its own.
const gatherStory = `{"inkVersion":21,"root":[
["^Alice = Ready?","\n",
"ev","str","^Toast","/str","/ev",{"*":".^.c-0","flg":20},
"ev","str","^Jam","/str","/ev",{"*":".^.c-1","flg":20},
{"c-0":["^Bob = Toast.","\n",{"->":".^.^.g-0"},null],
"c-1":["^Bob = Jam.","\n",{"->":".^.^.g-0"},null],
"g-0":["end",null]}],
"done",
{"global decl":["ev","/ev","end",null]}]}`

// An ending's id follows its own way in flow: a choice added to the menu
// above it, or a line added in a sibling branch, leaves it as it was.
func TestEndIDsStableInWeave(t *testing.T) {
	cases := []struct{ name, base, edited string }{
		{"a choice added to the menu", menuStory, strings.Replace(strings.Replace(menuStory,
			`{"*":".^.c-1","flg":20},`, `{"*":".^.c-1","flg":20},"ev","str","^Kettle","/str","/ev",{"*":".^.c-2","flg":20},`, 1),
			`"c-1":["end",null]`, `"c-1":["end",null],"c-2":["^Bob = Kettle on.","\n",{"->":"stay"},null]`, 1)},
		{"a line in an earlier branch", gatherStory, strings.Replace(gatherStory,
			`"c-1":["^Bob = Jam.","\n",`, `"c-1":["^Bob = Jam.","\n","^Bob = Crumbs.","\n",`, 1)},
		{"a line in a sibling branch of the menu", menuStory, strings.Replace(menuStory,
			`"c-0":["\n",`, `"c-0":["\n","^Bob = Sure thing.","\n",`, 1)},
	}
	for _, tc := range cases {
		if tc.edited == tc.base {
			t.Fatalf("%s: the edit did not apply", tc.name)
		}
		base, got := prog(t, tc.base).Ends(false), prog(t, tc.edited).Ends(false)
		if len(base) == 0 || !reflect.DeepEqual(got, base) {
			t.Errorf("%s changed the ids: %v, was %v", tc.name, got, base)
		}
	}
	// The text-less ending keys on the menu's question, not on a label.
	p := prog(t, menuStory)
	var leave *Object
	p.Root.Walk(func(o *Object) bool {
		if o.Kind == KCmd && o.Text == "end" && o.Parent.Name == "c-1" {
			leave = o
		}
		return true
	})
	if got := endKey(namedContainer(leave), leave); got != "Alice = Linger or depart?" {
		t.Errorf("key of the text-less ending = %q", got)
	}
}

// reachByMap is reach as it was first written, with maps keyed by place
// and object: the bit sets must give the same objects.
func reachByMap(p *Program) map[*Object]bool {
	seen := map[pos]bool{}
	got := map[*Object]bool{}
	work := []pos{{p.Root, 0}}
	push := func(t *Object) {
		if t.Kind == KContainer {
			work = append(work, pos{t, 0})
		} else if t.Parent != nil && t.Index >= 0 {
			work = append(work, pos{t.Parent, t.Index})
		}
	}
	for len(work) > 0 {
		at := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[at] {
			continue
		}
		seen[at] = true
		got[at.c] = true
		c, i := at.c, at.i
		stopped := false
		for ; i < len(c.Content) && !stopped; i++ {
			o := c.Content[i]
			if i > at.i && seen[pos{c, i}] {
				stopped = true
				break
			}
			seen[pos{c, i}] = true
			got[o] = true
			switch o.Kind {
			case KContainer:
				work = append(work, pos{o, 0})
				stopped = true
			case KDivert:
				if !o.Var {
					if t, err := ResolvePath(o, o.Target); err == nil {
						push(t)
					}
				}
				thread := i > 0 && c.Content[i-1].Kind == KCmd && c.Content[i-1].Text == "thread"
				if o.Call == CallNone && !o.Cond && !thread {
					stopped = true
				}
			case KDivertTarget:
				if t, err := ResolvePath(p.Root, o.Target); err == nil {
					push(t)
				}
			case KChoice:
				if t, err := ResolvePath(o, o.Target); err == nil {
					push(t)
				}
			case KCmd:
				switch o.Text {
				case "end", "done", "~ret", "->->":
					stopped = true
				}
			}
		}
		if !stopped && c.Parent != nil && c.Index >= 0 {
			work = append(work, pos{c.Parent, c.Index + 1})
		}
	}
	return got
}

// A loop back into a container, a fall off the end of a content
// container into its parent, a named-only knot nothing reaches, and a
// knot reached only by a divert target: the bit sets agree with the maps.
const reachStory = `{"inkVersion":21,"root":[
["^Alice = Again?","\n",
 ["^Bob = Once more","\n",null],
 "ev","str","^Alice picks the blue kite","/str","/ev",{"*":".^.c-0","flg":20},
 "ev","str","^Bob flies the red kite instead","/str","/ev",{"*":".^.c-1","flg":20},
 {"c-0":["^Alice = Here we go.","\n",{"->":"0.0"},null],
  "c-1":["ev",{"^->":"later"},"/ev",{"temp=":"k"},{"->":"k","var":true},null]}],
"done",
{"later":["^Bob = Later then.","\n","end",null],
 "never":["^Alice = Nobody.","\n","end",null]}]}`

func TestReachSets(t *testing.T) {
	var ps []*Program
	for _, f := range []string{"tokens.json", "nested.json", "unsupported.json", "prologue.json", "choice.json"} {
		ps = append(ps, loadFile(t, f))
	}
	ps = append(ps, prog(t, endStory), prog(t, reachStory))
	for i, p := range ps {
		want := reachByMap(p)
		got := p.reach()
		n := 0
		p.Root.Walk(func(o *Object) bool {
			if got.has(o) != want[o] {
				t.Errorf("program %d: %v reached %v, want %v", i, o, got.has(o), want[o])
			}
			if want[o] {
				n++
			}
			return true
		})
		if n != len(want) {
			t.Errorf("program %d: %d reached objects in the tree, %d in all", i, n, len(want))
		}
	}
	p := prog(t, reachStory)
	got := p.reach()
	if !got.has(p.Knot("later")) || got.has(p.Knot("never")) {
		t.Errorf("later reached %v, never reached %v", got.has(p.Knot("later")), got.has(p.Knot("never")))
	}
}
