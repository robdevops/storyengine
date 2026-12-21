package ink

import (
	"bytes"
	"math"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"
)

// All fixtures are invented, in the shapes inklecate writes.

func prog(t *testing.T, src string) *Program {
	t.Helper()
	p, err := Load([]byte(src))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	return p
}

func start(t *testing.T, src string) *State {
	t.Helper()
	s, err := New(prog(t, src))
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	return s
}

// lines continues to the next menu or the end.
func lines(t *testing.T, s *State) []string {
	t.Helper()
	var out []string
	for s.CanContinue() {
		line, err := s.Continue()
		if err != nil {
			t.Fatalf("continue: %v", err)
		}
		out = append(out, line)
	}
	return out
}

func menu(s *State) []string {
	var out []string
	for _, c := range s.Choices() {
		out = append(out, c.Text)
	}
	return out
}

// play continues, takes each pick in turn, and records every line and
// every menu ("[a|b]").
func play(t *testing.T, s *State, picks ...int) []string {
	t.Helper()
	var out []string
	for {
		out = append(out, lines(t, s)...)
		m := menu(s)
		if len(m) == 0 {
			return out
		}
		out = append(out, "["+strings.Join(m, "|")+"]")
		if len(picks) == 0 {
			return out
		}
		if err := s.Choose(picks[0]); err != nil {
			t.Fatal(err)
		}
		picks = picks[1:]
	}
}

func eq(t *testing.T, got, want []string) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// runAll steps to the next stop without splitting lines, as a caller
// that reads all the text at once would.
func runAll(s *State) string {
	c := s.c
	c.out = nil
	for s.c.canContinue() {
		s.step()
		if !s.c.canContinue() {
			s.tryFollowDefaultInvisibleChoice()
		}
	}
	return s.c.currentText()
}

const dedupe = `{"inkVersion":16,"root":[
"\n","^Alice: hi","\n","\n","^Bob: hello","\n","\n","\n","^Alice: bye","\n","end",{"#f":3}]}`

func TestNewlineDedupe(t *testing.T) {
	s := start(t, dedupe)
	eq(t, play(t, s), []string{"Alice: hi\n", "Bob: hello\n", "Alice: bye\n"})
	if s.Ended() != EndEnd {
		t.Errorf("ended %v", s.Ended())
	}
}

// A whitespace-only line survives only because Continue starts each line
// with an empty output: read all at once, its newline joins the line
// before. This is why the runtime keeps the line-by-line algorithm.
func TestWhitespaceLine(t *testing.T) {
	const src = `{"inkVersion":16,"root":["^Alice: hi","\n","^ ","\n","^Bob: hello","\n","end",{"#f":3}]}`
	eq(t, play(t, start(t, src)), []string{"Alice: hi\n", " \n", "Bob: hello\n"})
	if got := runAll(start(t, src)); got != "Alice: hi\n Bob: hello\n" {
		t.Errorf("run all %q", got)
	}
}

// A text that starts with whitespace and a newline loses its tail, as in
// the shipped runtime, whose tail scan repeats the head scan.
func TestHeadTailSplit(t *testing.T) {
	eq(t, splitHeadTailWhitespace(" \nAlice"), []string{" ", "\n"})
	eq(t, splitHeadTailWhitespace("\n"), []string{"\n"})
	eq(t, splitHeadTailWhitespace("\n\n Bob"), []string{"\n"})
	if splitHeadTailWhitespace("Bob\n") != nil {
		t.Error("text first is not split")
	}
}

const glue = `{"inkVersion":16,"root":[
"^Alice: one","\n","<>","^ two","\n",
"^Bob: I have ",
["G>","ev",{"VAR?":"n"},2,">","/ev",
 [{"->":".^.b","c":true},{"b":["^many","\n",{"->":".^.^.^.8"},null]}],
 [{"->":".^.b"},{"b":["^few","\n",{"->":".^.^.^.8"},null]}],
 "nop","G<",null],
"^ apples","\n",
"^Alice: ","ev",{"VAR?":"n"},"out","/ev","^ left","\n",
"end",
{"global decl":["ev",3,{"VAR=":"n"},"/ev","end",null],
 "#f":3}]}`

func TestGlue(t *testing.T) {
	s := start(t, glue)
	eq(t, play(t, s), []string{"Alice: one two\n", "Bob: I have many apples\n", "Alice: 3 left\n"})
	// Ignoring the glue would split the branch's line.
	s = start(t, glue)
	if err := s.SetVar("n", IntVal(1)); err != nil {
		t.Fatal(err)
	}
	eq(t, play(t, s), []string{"Alice: one two\n", "Bob: I have few apples\n", "Alice: 1 left\n"})
}

const branches = `{"inkVersion":16,"root":[
{"->":"k"},"done",
{"k":[
 "^Alice: it is ",
 ["G>",
  ["ev",{"VAR?":"t"},10,"<","/ev",{"->":".^.b",
   "c":true},{"b":["^cold",{"->":".^.^.^.4"},null]}],
  ["ev",{"VAR?":"t"},20,"<","/ev",{"->":".^.b",
   "c":true},{"b":["^mild",{"->":".^.^.^.4"},null]}],
  [{"->":".^.b"},{"b":["^hot",{"->":".^.^.^.4"},null]}],
  "nop","G<",null],
 "^ today","\n",
 "ev",{"VAR?":"t"},15,">","/ev",
 [{"->":".^.b","c":true},{"b":["^Bob: take water","\n",{"->":".^.^.^.11"},null]}],
 [{"->":".^.b"},{"b":["^Bob: take a coat","\n",{"->":".^.^.^.11"},null]}],
 "nop","end",
 {"#f":3}],
 "global decl":["ev",0,{"VAR=":"t"},"/ev","end",null],
 "#f":3}]}`

func TestBranches(t *testing.T) {
	for _, tc := range []struct {
		t    int
		want []string
	}{
		{5, []string{"Alice: it is cold today\n", "Bob: take a coat\n"}},
		{15, []string{"Alice: it is mild today\n", "Bob: take a coat\n"}},
		{25, []string{"Alice: it is hot today\n", "Bob: take water\n"}},
	} {
		s := start(t, branches)
		if err := s.SetVar("t", IntVal(tc.t)); err != nil {
			t.Fatal(err)
		}
		eq(t, play(t, s), tc.want)
	}
}

// A choice with start content (flag 18), choice-only content (20), both
// (22), and a condition with choice-only content (21). The $r variable
// divert prints the start content into the menu text, then again into
// the output after the choice.
const flags = `{"inkVersion":16,"root":[
{"->":"cafe"},"done",
{"cafe":[
 "^Alice: what will you have?","\n",
 ["ev",{"^->":"cafe.2.$r1"},{"temp=":"$r"},
  "str",{"->":".^.s"},[{"#n":"$r1"}],
  "/str","/ev",{"*":".^.c",
  "flg":18},
  {"s":["^Tea",{"->":"$r","var":true},null],
   "c":["ev",{"^->":"cafe.2.c.$r2"},"/ev",
    {"temp=":"$r"},{"->":".^.^.s"},
    [{"#n":"$r2"}],"^, please","\n","\n",{"->":"after"},{"#f":7}]}],
 ["ev","str","^Coffee","/str","/ev",{"*":".^.c",
  "flg":20},
  {"c":["\n","^Bob: coffee for me","\n",{"->":"after"},{"#f":7}]}],
 ["ev",{"^->":"cafe.4.$r1"},{"temp=":"$r"},
  "str",{"->":".^.s"},[{"#n":"$r1"}],
  "/str","str","^ with milk","/str","/ev",{"*":".^.c",
  "flg":22},
  {"s":["^Cocoa",{"->":"$r","var":true},null],
   "c":["ev",{"^->":"cafe.4.c.$r2"},"/ev",
    {"temp=":"$r"},{"->":".^.^.s"},
    [{"#n":"$r2"}],"^ and cake","\n",{"->":"after"},{"#f":7}]}],
 ["ev","str","^Juice","/str",{"VAR?":"cash"},0,">","/ev",{"*":".^.c","flg":21},
  {"c":["^Bob: juice it is","\n",{"->":"after"},{"#f":7}]}],
 {"#f":3}],
 "after":["^Alice: coming up","\n","end",{"#f":3}],
 "global decl":["ev",0,{"VAR=":"cash"},"/ev","end",null],
 "#f":3}]}`

func TestChoiceFlags(t *testing.T) {
	s := start(t, flags)
	got := play(t, s, 0)
	eq(t, got, []string{"Alice: what will you have?\n", "[Tea|Coffee|Cocoa with milk]", "Tea, please\n", "Alice: coming up\n"})
	ch := start(t, flags)
	lines(t, ch)
	c := ch.Choices()
	if len(c) != 3 || c[2].Index != 2 || c[2].Path != "cafe.4.11" || c[2].Target != "cafe.4.c" {
		t.Errorf("choices %+v", c)
	}
	eq(t, play(t, start(t, flags), 1), []string{"Alice: what will you have?\n", "[Tea|Coffee|Cocoa with milk]", "Bob: coffee for me\n", "Alice: coming up\n"})
	eq(t, play(t, start(t, flags), 2), []string{"Alice: what will you have?\n", "[Tea|Coffee|Cocoa with milk]", "Cocoa and cake\n", "Alice: coming up\n"})
	s = start(t, flags)
	s.SetVar("cash", IntVal(2))
	eq(t, play(t, s, 3), []string{"Alice: what will you have?\n", "[Tea|Coffee|Cocoa with milk|Juice]", "Bob: juice it is\n", "Alice: coming up\n"})
	if s.Turn() != 1 || s.VisitCount("cafe.5.c") != 1 || s.VisitCount("cafe") != 1 || s.VisitCount("after") != 1 {
		t.Errorf("turn %d, visits %v", s.Turn(), s.VisitCounts())
	}
}

// Once-only choices in a loop disappear once taken; with none left the
// knot reaches its done.
const loop = `{"inkVersion":16,"root":[
{"->":"ask"},"done",
{"ask":[
 "^Bob: ask me","\n",
 ["ev","str","^Alice: why?","/str","/ev",{"*":".^.c",
  "flg":20},{"c":["^Bob: because","\n",{"->":"ask"},{"#f":7}]}],
 ["ev","str","^Alice: how?","/str","/ev",{"*":".^.c",
  "flg":20},{"c":["^Bob: like so","\n",{"->":"ask"},{"#f":7}]}],
 ["ev","str","^Alice: again","/str","/ev",{"*":".^.c",
  "flg":4},{"c":["^Bob: sure","\n",{"->":"ask"},{"#f":7}]}],
 "done",{"#f":3}],
 "#f":3}]}`

func TestOnceOnlyAndSticky(t *testing.T) {
	s := start(t, loop)
	eq(t, play(t, s, 1, 1, 0, 0), []string{
		"Bob: ask me\n", "[Alice: why?|Alice: how?|Alice: again]",
		"Bob: like so\n", "Bob: ask me\n", "[Alice: why?|Alice: again]",
		"Bob: sure\n", "Bob: ask me\n", "[Alice: why?|Alice: again]",
		"Bob: because\n", "Bob: ask me\n", "[Alice: again]",
		"Bob: sure\n", "Bob: ask me\n", "[Alice: again]",
	})
	// A divert into the knot the flow is already in enters no new
	// container, so the knot is counted once (Story.cs:380-411).
	if n := s.VisitCount("ask"); n != 1 {
		t.Errorf("ask visited %d times", n)
	}
	if s.Ended() != EndNone {
		t.Errorf("ended %v with a choice on offer", s.Ended())
	}
}

// An invisible default is never offered; when it is all that is left, it
// is taken within the same Continue.
const fallback = `{"inkVersion":16,"root":[
{"->":"door"},"done",
{"door":[
 "^Alice: knock","\n",
 ["ev","str","^Bob: who is it?","/str","/ev",{"*":".^.c",
  "flg":20},{"c":["^Alice: me","\n",{"->":"door"},{"#f":7}]}],
 [{"*":".^.c","flg":24},{"c":["^Bob: nobody left","\n","end",{"#f":7}]}],
 "done",{"#f":3}],
 "#f":3}]}`

func TestInvisibleDefault(t *testing.T) {
	s := start(t, fallback)
	eq(t, play(t, s, 0), []string{"Alice: knock\n", "[Bob: who is it?]", "Alice: me\n", "Alice: knock\n", "Bob: nobody left\n"})
	// No global declarations: the turn index starts at -1.
	if s.Ended() != EndEnd || s.Turn() != 1 {
		t.Errorf("ended %v, turn %d", s.Ended(), s.Turn())
	}
}

// A knot parameter is a temp; temps live on across knots and choices, as
// there is only one callstack element.
const params = `{"inkVersion":16,"root":[
"ev",5,"/ev",{"->":"greet"},"done",
{"greet":[{"temp=":"n"},
 "^Alice has ","ev",{"VAR?":"n"},"out","/ev","^ cats","\n",
 ["ev","str","^Bob: more","/str","/ev",{"*":".^.c",
  "flg":20},{"c":[{"->":"later"},{"#f":7}]}],
 {"#f":3}],
 "later":["ev",{"VAR?":"n"},1,"+","/ev",{"temp=":"n","re":true},"ev",{"VAR?":"n"},"out","/ev","^ now","\n","end",{"#f":3}],
 "#f":3}]}`

func TestParamsAndTemps(t *testing.T) {
	s := start(t, params)
	eq(t, play(t, s, 0), []string{"Alice has 5 cats\n", "[Bob: more]", "6 now\n"})
	if v, ok := s.Temp("n"); !ok || v.Kind != ValInt || v.Int != 6 {
		t.Errorf("temp n %v %v", v, ok)
	}
}

// A stopping sequence as the older compiler writes it, with visit, MIN,
// du and pop, and a read count.
const sequence = `{"inkVersion":16,"root":[
{"->":"talk"},"done",
{"talk":[
 ["ev","visit",2,"MIN","du",0,"==","/ev",{"->":".^.s0",
  "c":true},
  "ev","du",1,"==","/ev",
   {"->":".^.s1","c":true},
  "ev","du",2,"==","/ev",{"->":".^.s2","c":true},
  "nop",
  {"s0":["pop","^Bob: first",{"->":".^.^.21"},null],
   "s1":["pop","^Bob: second",{"->":".^.^.21"},null],
   "s2":["pop","^Bob: again",{"->":".^.^.21"},null],
   "#f":5}],
 "\n",
 "^Alice: visit ","ev",{"CNT?":"talk"},"out","/ev","\n",
 ["ev","str","^Alice: more","/str","/ev",{"*":".^.c","flg":4},{"c":[{"->":"hub"},{"#f":5}]}],
 {"#f":3}],
 "hub":[{"->":"talk"},{"#f":3}],
 "#f":3}]}`

func TestStoppingSequence(t *testing.T) {
	s := start(t, sequence)
	eq(t, play(t, s, 0, 0, 0), []string{
		"Bob: first\n", "Alice: visit 1\n", "[Alice: more]",
		"Bob: second\n", "Alice: visit 2\n", "[Alice: more]",
		"Bob: again\n", "Alice: visit 3\n", "[Alice: more]",
		"Bob: again\n", "Alice: visit 4\n", "[Alice: more]",
	})
	if n := s.VisitCount("talk.0"); n != 4 {
		t.Errorf("sequence counted %d", n)
	}
	if len(s.c.eval) != 0 {
		t.Errorf("evaluation stack left with %d values", len(s.c.eval))
	}
}

func TestEnds(t *testing.T) {
	for _, tc := range []struct {
		name, src string
		want      []string
		end       EndKind
	}{
		{"end", `{"inkVersion":16,"root":["^Alice: bye","\n","end","^Bob: unseen","\n",{"#f":3}]}`, []string{"Alice: bye\n"}, EndEnd},
		{"done", `{"inkVersion":16,"root":["^Alice: bye","\n","done","^Bob: unseen","\n",{"#f":3}]}`, []string{"Alice: bye\n"}, EndDone},
		{"ran out", `{"inkVersion":16,"root":[{"->":"k"},"done",{"k":["^Alice: bye","\n","^Bob: so long",null],"#f":3}]}`, []string{"Alice: bye\n", "Bob: so long"}, EndRanOut},
		{"empty", `{"inkVersion":16,"root":[null]}`, nil, EndRanOut},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := start(t, tc.src)
			eq(t, play(t, s), tc.want)
			if s.Ended() != tc.end || s.Err() != nil {
				t.Errorf("ended %v, err %v", s.Ended(), s.Err())
			}
			if _, err := s.Continue(); err == nil {
				t.Error("continued after the end")
			}
		})
	}
}

// Choices from one knot stay on offer when the flow diverts to another
// knot that adds its own.
const merged = `{"inkVersion":16,"root":[
{"->":"one"},"done",
{"one":[
 "^Alice: pick","\n",
 ["ev","str","^Alice: left","/str","/ev",{"*":".^.c",
  "flg":20},{"c":["^Bob: left","\n","end",{"#f":7}]}],
 {"->":"two"},{"#f":3}],
 "two":[
 "^Bob: or","\n",
 ["ev","str","^Alice: right","/str","/ev",{"*":".^.c",
  "flg":20},{"c":["^Bob: right","\n","end",{"#f":7}]}],
 {"#f":3}],
 "#f":3}]}`

func TestMergedMenu(t *testing.T) {
	eq(t, play(t, start(t, merged), 0), []string{"Alice: pick\n", "Bob: or\n", "[Alice: left|Alice: right]", "Bob: left\n"})
	eq(t, play(t, start(t, merged), 1), []string{"Alice: pick\n", "Bob: or\n", "[Alice: left|Alice: right]", "Bob: right\n"})
}

var fixtures = map[string]string{
	"dedupe": dedupe, "glue": glue, "branches": branches, "flags": flags, "loop": loop,
	"fallback": fallback, "params": params, "sequence": sequence, "merged": merged, "observe": observe,
}

// Running to the next stop and splitting the text into lines gives the
// lines Continue gives one by one.
func TestRunAllEqualsLines(t *testing.T) {
	for name, src := range fixtures {
		for pick := 0; pick < 3; pick++ {
			a, b := start(t, src), start(t, src)
			for turn := 0; turn < 8; turn++ {
				want := strings.Join(lines(t, a), "")
				if got := runAll(b); got != want {
					t.Errorf("%s: run-all %q, lines %q", name, got, want)
				}
				ma, mb := menu(a), menu(b)
				if !reflect.DeepEqual(ma, mb) || len(ma) == 0 {
					if !reflect.DeepEqual(ma, mb) {
						t.Errorf("%s: menus %q and %q", name, ma, mb)
					}
					break
				}
				i := pick % len(ma)
				if err := a.Choose(i); err != nil {
					t.Fatal(err)
				}
				if err := b.Choose(i); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}

func TestCloneIndependent(t *testing.T) {
	for name, src := range fixtures {
		s := start(t, src)
		if s.CanContinue() {
			s.Continue()
		}
		before := s.State()
		c1, c2 := s.Clone(), s.Clone()
		if c1.OnLine != nil || !bytes.Equal(c1.State(), before) {
			t.Fatalf("%s: clone differs", name)
		}
		x := play(t, c1, 0, 0, 0, 0)
		c1.SetVar("n", IntVal(99))
		if !bytes.Equal(s.State(), before) || !bytes.Equal(c2.State(), before) {
			t.Errorf("%s: playing a clone changed another", name)
		}
		eq(t, play(t, c2, 0, 0, 0, 0), x)
		eq(t, play(t, s, 0, 0, 0, 0), x)
	}
}

// Saving and restoring at every stop round-trips the bytes, and the
// restored play goes on exactly as the original.
func TestStateRestore(t *testing.T) {
	for name, src := range fixtures {
		p := prog(t, src)
		for pick := 0; pick < 3; pick++ {
			a, _ := New(p)
			b, _ := New(p)
			for step := 0; step < 30; step++ {
				st := b.State()
				r, err := Restore(p, st)
				if err != nil {
					t.Fatalf("%s: restore: %v", name, err)
				}
				if got := r.State(); !bytes.Equal(got, st) {
					t.Fatalf("%s: round trip\n%s\n%s", name, st, got)
				}
				if !bytes.Equal(b.State(), st) {
					t.Fatalf("%s: State is not deterministic", name)
				}
				b = r
				if a.CanContinue() {
					x, errA := a.Continue()
					y, errB := b.Continue()
					if x != y || (errA == nil) != (errB == nil) {
						t.Fatalf("%s: %q, restored %q", name, x, y)
					}
					continue
				}
				ma, mb := menu(a), menu(b)
				if !reflect.DeepEqual(ma, mb) {
					t.Fatalf("%s: menus %q, restored %q", name, ma, mb)
				}
				if len(ma) == 0 {
					if a.Ended() != b.Ended() {
						t.Errorf("%s: ended %v, restored %v", name, a.Ended(), b.Ended())
					}
					break
				}
				a.Choose(pick % len(ma))
				b.Choose(pick % len(ma))
			}
			if !bytes.Equal(a.State(), b.State()) {
				t.Errorf("%s: final states differ", name)
			}
		}
	}
}

func TestRestoreRefuses(t *testing.T) {
	p := prog(t, flags)
	s, _ := New(p)
	lines(t, s)
	good := s.State()
	other := prog(t, loop)
	if _, err := Restore(other, good); err == nil {
		t.Error("restored onto another program")
	}
	for _, bad := range []string{
		``, `{}`, `[]`, `{"format":2}`,
		strings.Replace(string(good), `"th":{"c":`, `"th":{"c":9999`, 1),
		strings.Replace(string(good), `"cp":`, `"cp":99999`, 1),
		strings.Replace(string(good), `"format":1`, `"format":1,"extra":0`, 1),
		regexp.MustCompile(`"i":\d+`).ReplaceAllString(string(good), `"i":99999`),
		regexp.MustCompile(`"turn":-?\d+`).ReplaceAllString(string(good), `"turn":-77`),
	} {
		if _, err := Restore(p, []byte(bad)); err == nil {
			t.Errorf("restored %.60q", bad)
		}
	}
	r, err := Restore(p, good)
	if err != nil {
		t.Fatal(err)
	}
	eq(t, menu(r), []string{"Tea", "Coffee", "Cocoa with milk"})
}

// A saved int must fit in 32 bits, as the reference's IntValue does.
func TestRestoreRefusesWideInt(t *testing.T) {
	p := prog(t, glue)
	s, _ := New(p)
	good := string(s.State())
	bad := strings.Replace(good, `"n":3`, `"n":1099511627776`, 1)
	if bad == good {
		t.Fatalf("no saved int 3 in %s", good)
	}
	if _, err := Restore(p, []byte(bad)); err == nil {
		t.Error("restored a 41-bit int")
	}
}

// SetVar takes only what C#'s indexer can hold: an int outside 32 bits
// is refused rather than printed whole and compared truncated.
func TestSetVarRange(t *testing.T) {
	s := start(t, glue)
	if err := s.SetVar("n", Value{Kind: ValInt, Int: 1 << 40}); err == nil {
		t.Error("set a 41-bit int")
	}
	if err := s.SetVar("n", Value{Kind: ValFloat, Float: 1, Int: 7}); err != nil {
		t.Fatal(err)
	}
	if v, _ := s.Var("n"); v.Int != 0 || v.String() != "1" {
		t.Errorf("float set as %+v", v)
	}
}

// Clone only reads the play, so goroutines can clone one State at once
// (run with -race to see it).
func TestCloneConcurrent(t *testing.T) {
	s := start(t, glue)
	s.Continue()
	want := s.State()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c := s.Clone()
			c.SetVar("n", IntVal(1))
			play(t, c, 0)
		}()
	}
	wg.Wait()
	if !bytes.Equal(s.State(), want) {
		t.Error("cloning changed the source")
	}
	s.SetVar("n", IntVal(1))
	eq(t, play(t, s), []string{"Bob: I have few apples\n", "Alice: 1 left\n"})
}

// Globals are observed in a batch per Continue. An assignment made while
// looking past a newline is undone with the look-ahead, and reported with
// the line it belongs to. Assigning the same literal object again is no
// change, as the reference runtime compares by reference.
const observe = `{"inkVersion":16,"root":[
{"->":"tick"},"done",
{"tick":[
 "^Alice: tick","\n",
 "ev",7,"/ev",{"VAR=":"a","re":true},
 "ev",{"VAR?":"b"},1,"+","/ev",{"VAR=":"b","re":true},
 "^Bob: tock","\n",
 "ev",{"VAR?":"a"},"/ev",{"VAR=":"a","re":true},
 ["ev","str","^Alice: again","/str","/ev",{"*":".^.c",
  "flg":4},{"c":[{"->":"tick"},{"#f":5}]}],
 {"#f":3}],
 "global decl":["ev",0,{"VAR=":"a"},0,{"VAR=":"b"},"/ev","end",null],
 "#f":3}]}`

func TestOnLine(t *testing.T) {
	s := start(t, observe)
	var got [][]string
	s.OnLine = func(changed []string) { got = append(got, changed) }
	lines(t, s)
	s.Choose(0)
	lines(t, s)
	want := [][]string{nil, {"a", "b"}, nil, {"b"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	got = nil
	if err := s.SetVar("a", IntVal(7)); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, [][]string{{"a"}}) {
		t.Errorf("SetVar reported %q", got)
	}
	if err := s.SetVar("nobody", IntVal(1)); err == nil {
		t.Error("set an undeclared global")
	}
	if v, _ := s.Var("b"); v.Int != 2 {
		t.Errorf("b = %v", v)
	}
}

func TestRefused(t *testing.T) {
	for _, src := range []string{
		`{"inkVersion":16,"root":[{"f()":"fn"},"done",{"fn":["~ret",null]}]}`,
		`{"inkVersion":16,"root":[{"->t->":"tn"},"done",{"tn":["->->",null]}]}`,
		`{"inkVersion":16,"root":["thread",{"->":"x"},"done",{"x":["done",null]}]}`,
		`{"inkVersion":16,"root":["ev",1,3,"rnd","/ev","done",null]}`,
		`{"inkVersion":16,"root":[{"#":"an invented tag"},"done",null]}`,
		`{"inkVersion":21,"root":["ev",{"list":{}},"/ev","done",null]}`,
		`{"inkVersion":21,"root":["ev",1.5,"FLOOR","/ev","done",null]}`,
	} {
		if _, err := New(prog(t, src)); err == nil || !strings.Contains(err.Error(), "cannot play") {
			t.Errorf("%s: %v", src, err)
		}
		if _, err := Restore(prog(t, src), nil); err == nil {
			t.Errorf("%s: restored", src)
		}
	}
}

func TestNatives(t *testing.T) {
	i, f, str := IntVal, FloatVal, StringVal
	for _, tc := range []struct {
		op   string
		args []Value
		want string
	}{
		{"/", []Value{i(7), i(2)}, "3"},
		{"/", []Value{i(-7), i(2)}, "-3"},
		{"%", []Value{i(-7), i(2)}, "-1"},
		{"+", []Value{i(2147483647), i(1)}, "-2147483648"},
		{"*", []Value{i(65536), i(65536)}, "0"},
		{"_", []Value{i(4)}, "-4"},
		{"!", []Value{i(0)}, "1"},
		{"&&", []Value{i(2), i(0)}, "0"},
		{"||", []Value{i(0), i(-1)}, "1"},
		{"MIN", []Value{i(3), i(-1)}, "-1"},
		{"MAX", []Value{i(3), i(-1)}, "3"},
		{"+", []Value{str("Alice "), i(2)}, "Alice 2"},
		{"==", []Value{i(1), str("1")}, "1"},
		{"!=", []Value{str("Bob"), str("Bob")}, "0"},
		{"+", []Value{f(1.5), i(1)}, "2.5"},
		{"/", []Value{i(1), f(3)}, "0.3333333"},
		{"*", []Value{f(1e5), f(1e5)}, "1E+10"},
		{"/", []Value{f(1), f(0)}, "Infinity"},
		{">", []Value{f(1.5), i(1)}, "1"},
		{"+", []Value{str("x"), f(0.25)}, "x0.25"},
		{"==", []Value{{Kind: ValDivert, Str: "a.b"}, {Kind: ValDivert, Str: "a.b"}}, "1"},
	} {
		if got := callNative(tc.op, tc.args).String(); got != tc.want {
			t.Errorf("%v %s = %s, want %s", tc.args, tc.op, got, tc.want)
		}
	}
	for _, tc := range []struct {
		op   string
		args []Value
	}{
		{"/", []Value{i(1), i(0)}},
		{"%", []Value{i(1), i(0)}},
		{"-", []Value{str("a"), str("b")}},
		{"!", []Value{str("a")}},
		{"+", []Value{{Kind: ValDivert, Str: "a"}, i(1)}},
		{"+", []Value{{Kind: ValVoid}, i(1)}},
	} {
		func() {
			defer func() {
				if _, ok := recover().(*runtimeError); !ok {
					t.Errorf("%v %s did not fail", tc.args, tc.op)
				}
			}()
			callNative(tc.op, tc.args)
		}()
	}
}

func TestRuntimeError(t *testing.T) {
	s := start(t, `{"inkVersion":16,"root":["^Alice: one","\n","ev",1,0,"/","out","/ev","^Bob: two","\n","end",null]}`)
	// The error comes while looking past the first newline, so the first
	// Continue returns its line and the error.
	line, err := s.Continue()
	if line != "Alice: one\n" || err == nil || !strings.Contains(err.Error(), "division by zero") {
		t.Fatalf("%q %v", line, err)
	}
	if s.Ended() != EndError || s.CanContinue() || s.Err() == nil {
		t.Errorf("ended %v", s.Ended())
	}
	// Global declarations that run out of content.
	if _, err := New(prog(t, `{"inkVersion":16,"root":["done",{"global decl":["ev",1,{"VAR=":"x"},"/ev",null]}]}`)); err == nil {
		t.Error("a failing global declaration started")
	}
}

// choiceCnt, readc and turns, which the runtime runs although the
// compiler does not take them.
func TestCounts(t *testing.T) {
	s := start(t, `{"inkVersion":16,"root":[
{"->":"a"},"done",
{"a":[
 ["ev","str","^Alice: go","/str","/ev",{"*":".^.c",
  "flg":20},{"c":[{"->":"b"},{"#f":7}]}],
 "ev","choiceCnt","out","/ev","\n",
 {"#f":3}],
 "b":["ev",{"^->":"a"},"turns","out","/ev","^ ","ev",{"^->":"a"},"readc","out","/ev","\n","end",{"#f":3}],
 "#f":3}]}`)
	eq(t, play(t, s, 0), []string{"1\n", "[Alice: go]", "1 1\n"})
}

func TestFormatFloat(t *testing.T) {
	for f, want := range map[float32]string{1: "1", 0.1: "0.1", 1234567: "1234567", 12345678: "1.234568E+07", 0.00001: "1E-05", -2.5: "-2.5", float32(math.Copysign(0, -1)): "0"} {
		if got := formatFloat(f); got != want {
			t.Errorf("%v: %s, want %s", f, got, want)
		}
	}
}

// A play is deterministic: two plays of a program give the same states.
func TestDeterministic(t *testing.T) {
	p := prog(t, observe)
	a, _ := New(p)
	b, _ := New(p)
	play(t, a, 0, 0, 0)
	play(t, b, 0, 0, 0)
	if !bytes.Equal(a.State(), b.State()) {
		t.Error("states differ")
	}
}

// EndedAt names the "end" or "done" command that stopped the play, a
// clone taken before the end names the same one, and a play that ran out
// or failed has none.
func TestEndedAt(t *testing.T) {
	for _, cmd := range []string{"end", "done"} {
		t.Run(cmd, func(t *testing.T) {
			p := prog(t, `{"inkVersion":16,"root":["^Alice: hi","\n","^Bob: bye","\n","`+cmd+`","^Bob: unseen","\n",{"#f":3}]}`)
			s, err := New(p)
			if err != nil {
				t.Fatal(err)
			}
			want := p.Root.Content[4]
			if want.Kind != KCmd || want.Text != cmd {
				t.Fatalf("the fixture's command: %+v", want)
			}
			if s.EndedAt() != nil {
				t.Error("EndedAt before the play")
			}
			if _, err := s.Continue(); err != nil {
				t.Fatal(err)
			}
			c := s.Clone()
			play(t, s)
			if got := s.EndedAt(); got != want {
				t.Errorf("EndedAt %+v, want %+v", got, want)
			}
			play(t, c)
			if got := c.EndedAt(); got != want {
				t.Errorf("the clone's EndedAt %+v, want %+v", got, want)
			}
		})
	}
	out := start(t, `{"inkVersion":16,"root":[{"->":"k"},"done",{"k":["^Alice: bye","\n",null],"#f":3}]}`)
	play(t, out)
	if out.Ended() != EndRanOut || out.EndedAt() != nil {
		t.Errorf("ran out: ended %v at %+v", out.Ended(), out.EndedAt())
	}
	bad := start(t, `{"inkVersion":16,"root":["^Alice: one","\n","ev",1,0,"/","out","/ev","end",null]}`)
	for bad.CanContinue() {
		if _, err := bad.Continue(); err != nil {
			break
		}
	}
	if bad.Ended() != EndError || bad.EndedAt() != nil {
		t.Errorf("error: ended %v at %+v", bad.Ended(), bad.EndedAt())
	}
}
