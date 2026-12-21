package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/ink"
)

// The plain-ink conformance check: a compiled ink story is played with
// internal/ink alone (no chat, no game rules: no clock, day counter,
// floor or directives) along seeded choices, and each run is written as
// one JSON line of hashes and counts, never story text. A driver run
// outside the repo does exactly the same with another ink runtime (a
// game's own C# runtime, say), so that the two can be compared run by
// run and field by field. It works on any compiled ink JSON: a game's,
// or an author's own story. inkchecklocal_test.go runs it on a file or
// package given at run time; TestInkCheckFormat runs it on an invented
// fixture.
//
// Both sides follow these definitions exactly.
//
// The choices of a run with seed s come from splitmix64 with state s
// (as a uint64): next() adds 0x9E3779B97F4A7C15 to the state, then
// z = state; z = (z^(z>>30))*0xBF58476D1CE4E5B9;
// z = (z^(z>>27))*0x94D049BB133111EB; returns z^(z>>31). At a choice
// list of n choices the run takes index next() % n.
//
// A run starts a new play and loops: while it can continue it calls
// Continue once (a step) and records the line and its tags; else, while
// choices are on offer, it records the list and takes one (a step);
// else it stops. Before a step, a run that has made max steps stops as
// "maxsteps".
//
// A hash H(items) is the SHA-256, in lower-case hex, of every item as
// its UTF-8 length in decimal, ":", then its UTF-8 bytes. enc(x) below
// is that same "<length>:x". The fields:
//   - lines: each string Continue returned, exactly, newline included.
//   - tags: per line, enc(tag) of each of its tags, concatenated
//     (internal/ink plays no tags, so its items are empty).
//   - choices: per list, enc(index) enc(text) of each choice offered.
//   - vars: at the end, per global sorted by the bytes of its name: the
//     name, then the value as "i:<decimal>", "f:<the float32's bits as 8
//     hex digits>", "s:<text>", "d:<path>" (a divert target), and in the
//     C# runtime also "p:<variable>" and "l:<list>".
//   - visits: at the end, per visit count, sorted by the bytes of its
//     path: the path, then the count in decimal.
//   - turn: the turn index at the end, a number.
//   - end: "end" (stopped with no error and no choices), "error" (a
//     runtime error stopped it: errclass "ranout" for running out of
//     content, else "other"), "maxsteps", or "exception" (the runtime
//     failed, errclass "exception"). errmsg hashes the error messages;
//     each runtime words them its own way, so it is not compared.
//   - n: counts of lines, choice lists, steps, globals and visit counts.
//
// With items, ev holds each step: "L" then the first 8 hex digits of
// H([line]) and of H([tags item]), or "C", those of H([choices item]),
// ":" and the index taken; and evstate, after each step, the first 8 hex
// digits of H([state]), where state is, concatenated: enc(name)
// enc(value) per global, "|", enc(path) enc(count) per visit count, "|",
// the turn index. The first step where two runs' ev or evstate differ
// is where they part.

// inkCheckN is a run's counts.
type inkCheckN struct {
	Lines   int `json:"lines"`
	Choices int `json:"choices"`
	Steps   int `json:"steps"`
	Vars    int `json:"vars"`
	Visits  int `json:"visits"`
}

// inkCheckRecord is one line of the output.
type inkCheckRecord struct {
	Part     string    `json:"part"`
	Seed     int64     `json:"seed"`
	Lines    string    `json:"lines"`
	Tags     string    `json:"tags"`
	Choices  string    `json:"choices"`
	Vars     string    `json:"vars"`
	Visits   string    `json:"visits"`
	Turn     int       `json:"turn"`
	End      string    `json:"end"`
	ErrClass string    `json:"errclass"`
	ErrMsg   string    `json:"errmsg"`
	N        inkCheckN `json:"n"`
	Ev       []string  `json:"ev,omitempty"`
	EvState  []string  `json:"evstate,omitempty"`
}

// inkCheckEnc is "<UTF-8 length>:s".
func inkCheckEnc(s string) string { return strconv.Itoa(len(s)) + ":" + s }

// inkCheckHasher hashes items one by one.
type inkCheckHasher struct {
	buf bytes.Buffer
	n   int
}

func (h *inkCheckHasher) add(s string) {
	h.buf.WriteString(inkCheckEnc(s))
	h.n++
}

func (h *inkCheckHasher) hex() string {
	sum := sha256.Sum256(h.buf.Bytes())
	return hex.EncodeToString(sum[:])
}

// inkCheckShort is the first 8 hex digits of H([item]).
func inkCheckShort(item string) string {
	sum := sha256.Sum256([]byte(inkCheckEnc(item)))
	return hex.EncodeToString(sum[:])[:8]
}

// inkCheckRand is splitmix64.
type inkCheckRand uint64

func (r *inkCheckRand) next() uint64 {
	*r += 0x9E3779B97F4A7C15
	z := uint64(*r)
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	return z ^ (z >> 31)
}

// inkCheckValue is a value as an item.
func inkCheckValue(v ink.Value) string {
	switch v.Kind {
	case ink.ValInt:
		return "i:" + strconv.Itoa(v.Int)
	case ink.ValFloat:
		return fmt.Sprintf("f:%08x", math.Float32bits(v.Float))
	case ink.ValString:
		return "s:" + v.Str
	case ink.ValDivert:
		return "d:" + v.Str
	case ink.ValVoid:
		return "?:Void"
	}
	return "?:" + v.Kind.String()
}

// inkCheckGlobals are the program's globals, sorted by their bytes.
func inkCheckGlobals(p *ink.Program) []string {
	var names []string
	for _, d := range p.GlobalDecl() {
		names = append(names, d.Name)
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// inkCheckState is the state item of evstate.
func inkCheckState(s *ink.State, globals []string) string {
	var b strings.Builder
	for _, name := range globals {
		v, _ := s.Var(name)
		b.WriteString(inkCheckEnc(name))
		b.WriteString(inkCheckEnc(inkCheckValue(v)))
	}
	b.WriteByte('|')
	visits := s.VisitCounts()
	for _, path := range slices.Sorted(maps.Keys(visits)) {
		b.WriteString(inkCheckEnc(path))
		b.WriteString(inkCheckEnc(strconv.Itoa(visits[path])))
	}
	b.WriteByte('|')
	b.WriteString(strconv.Itoa(s.Turn()))
	return b.String()
}

// inkCheckRun plays p once with seed, at most max steps.
func inkCheckRun(p *ink.Program, part string, seed int64, max int, items bool) inkCheckRecord {
	rec := inkCheckRecord{Part: part, Seed: seed}
	globals := inkCheckGlobals(p)
	var lines, tags, choices inkCheckHasher
	rng := inkCheckRand(uint64(seed))
	var errMsg string
	s, err := ink.New(p)
	if err != nil {
		rec.End, rec.ErrClass, errMsg = "exception", "exception", err.Error()
	}
	for s != nil && rec.End == "" {
		if s.CanContinue() {
			if rec.N.Steps == max {
				rec.End = "maxsteps"
				break
			}
			line, _ := s.Continue()
			rec.N.Steps++
			lines.add(line)
			tags.add("")
			if items {
				rec.Ev = append(rec.Ev, "L"+inkCheckShort(line)+inkCheckShort(""))
				rec.EvState = append(rec.EvState, inkCheckShort(inkCheckState(s, globals)))
			}
			continue
		}
		cs := s.Choices()
		if len(cs) == 0 {
			break
		}
		if rec.N.Steps == max {
			rec.End = "maxsteps"
			break
		}
		var b strings.Builder
		for _, c := range cs {
			b.WriteString(inkCheckEnc(strconv.Itoa(c.Index)))
			b.WriteString(inkCheckEnc(c.Text))
		}
		choices.add(b.String())
		pick := int(rng.next() % uint64(len(cs)))
		if items {
			rec.Ev = append(rec.Ev, "C"+inkCheckShort(b.String())+":"+strconv.Itoa(pick))
		}
		if err := s.Choose(pick); err != nil {
			rec.End, rec.ErrClass, errMsg = "exception", "exception", err.Error()
			break
		}
		rec.N.Steps++
		if items {
			rec.EvState = append(rec.EvState, inkCheckShort(inkCheckState(s, globals)))
		}
	}
	if s != nil && rec.End == "" {
		switch s.Ended() {
		case ink.EndRanOut:
			rec.End, rec.ErrClass, errMsg = "error", "ranout", "ran out of content"
		case ink.EndError:
			rec.End, rec.ErrClass = "error", "other"
			if err := s.Err(); err != nil {
				errMsg = err.Error()
			}
		default:
			rec.End = "end"
		}
	}
	var vars, visits inkCheckHasher
	if s != nil {
		for _, name := range globals {
			v, _ := s.Var(name)
			vars.add(name)
			vars.add(inkCheckValue(v))
		}
		counts := s.VisitCounts()
		for _, path := range slices.Sorted(maps.Keys(counts)) {
			visits.add(path)
			visits.add(strconv.Itoa(counts[path]))
		}
		rec.Turn = s.Turn()
	}
	var errH inkCheckHasher
	errH.add(errMsg)
	rec.Lines, rec.Tags, rec.Choices, rec.Vars, rec.Visits, rec.ErrMsg = lines.hex(), tags.hex(), choices.hex(), vars.hex(), visits.hex(), errH.hex()
	rec.N.Lines, rec.N.Choices, rec.N.Vars, rec.N.Visits = lines.n, choices.n, vars.n/2, visits.n/2
	return rec
}

// inkCheckWrite plays seeds first..last of p and writes a record a line
// to w.
func inkCheckWrite(w io.Writer, p *ink.Program, part string, first, last int64, max int, items bool) error {
	bw := bufio.NewWriter(w)
	for seed := first; seed <= last; seed++ {
		b, err := json.Marshal(inkCheckRun(p, part, seed, max, items))
		if err != nil {
			return err
		}
		bw.Write(append(b, '\n'))
	}
	return bw.Flush()
}

// inkCheckSource reads spec: a file, then "!entry" once per zip level
// (an entry of a zip inside a zip, say), all in memory.
func inkCheckSource(spec string) ([]byte, error) {
	parts := strings.Split(spec, "!")
	data, err := os.ReadFile(parts[0])
	if err != nil {
		return nil, err
	}
	for i, name := range parts[1:] {
		z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return nil, fmt.Errorf("%s: %v", strings.Join(parts[:i+1], "!"), err)
		}
		f, err := z.Open(name)
		if err != nil {
			return nil, err
		}
		// An archive inside is read up to maxNested, the story up to
		// maxEntry; one larger is an error, not cut short.
		limit := maxEntry
		if i < len(parts)-2 {
			limit = maxNested
		}
		data, err = io.ReadAll(io.LimitReader(f, int64(limit)+1))
		f.Close()
		if err != nil {
			return nil, err
		}
		if uint64(len(data)) > limit {
			return nil, fmt.Errorf("%s is larger than %d bytes", name, limit)
		}
	}
	return data, nil
}

// inkCheckSeeds reads "FIRST-LAST" or "N".
func inkCheckSeeds(s string) (int64, int64, error) {
	a, b, ok := strings.Cut(s, "-")
	if !ok {
		b = a
	}
	first, err1 := strconv.ParseInt(a, 10, 64)
	last, err2 := strconv.ParseInt(b, 10, 64)
	if err1 != nil || err2 != nil || last < first {
		return 0, 0, fmt.Errorf("seeds %q: want FIRST-LAST", s)
	}
	return first, last, nil
}

// The invented fixture: Alice offers two drinks, a global counts them
// and a float halves; tea runs out of content.
const inkCheckFixture = `{"inkVersion":17,"root":[
"^Alice: Coffee or tea?","\n",
["ev","str","^Coffee","/str","/ev",{"*":".^.c0","flg":20},
 "ev","str","^Tea","/str","/ev",{"*":".^.c1","flg":20},
 {"c0":["ev",{"VAR?":"cups"},1,"+",{"VAR=":"cups","re":true},{"VAR?":"half"},2.0,"/",{"VAR=":"half","re":true},"/ev","^Bob: Coffee.","\n","end",{"#f":7}],
  "c1":["^Bob: Tea.","\n",{"#f":7}]}],
"done",
{"global decl":["ev",0,{"VAR=":"cups"},1.0,{"VAR=":"half"},"str","^Alice","/str",{"VAR=":"who"},"/ev","end",null],
 "#f":3}]}`

// TestInkCheckFormat: the fixture's runs, their records' definitions,
// and no story text in them.
func TestInkCheckFormat(t *testing.T) {
	p, err := ink.Load([]byte(inkCheckFixture))
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := inkCheckWrite(&buf, p, "fixture", 0, 19, 100, true); err != nil {
		t.Fatal(err)
	}
	ends := map[string]int{}
	var recs []inkCheckRecord
	for _, l := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		var r inkCheckRecord
		if err := json.Unmarshal([]byte(l), &r); err != nil {
			t.Fatal(err)
		}
		recs = append(recs, r)
		ends[r.End+"/"+r.ErrClass]++
	}
	if len(recs) != 20 || ends["end/"] == 0 || ends["error/ranout"] == 0 || len(ends) != 2 {
		t.Fatalf("%d runs, ends %v", len(recs), ends)
	}
	for _, text := range []string{"Alice", "Bob", "Coffee", "Tea", "cups", "half"} {
		if strings.Contains(buf.String(), text) {
			t.Errorf("the output holds %q", text)
		}
	}
	// The coffee run by hand: its hashes as the definitions give them.
	var coffee inkCheckRecord
	for _, r := range recs {
		if r.End == "end" {
			coffee = r
			break
		}
	}
	h := func(items ...string) string {
		var x inkCheckHasher
		for _, it := range items {
			x.add(it)
		}
		return x.hex()
	}
	menu := "1:0" + inkCheckEnc("Coffee") + "1:1" + inkCheckEnc("Tea")
	want := inkCheckRecord{
		Part: "fixture", Seed: coffee.Seed,
		Lines: h("Alice: Coffee or tea?\n", "Bob: Coffee.\n"), Tags: h("", ""), Choices: h(menu),
		Vars:   h("cups", "i:1", "half", fmt.Sprintf("f:%08x", math.Float32bits(0.5)), "who", "s:Alice"),
		Visits: coffee.Visits, Turn: 1, End: "end", ErrMsg: h(""),
		N:  inkCheckN{Lines: 2, Choices: 1, Steps: 3, Vars: 3, Visits: coffee.N.Visits},
		Ev: []string{"L" + inkCheckShort("Alice: Coffee or tea?\n") + inkCheckShort(""), "C" + inkCheckShort(menu) + ":0", "L" + inkCheckShort("Bob: Coffee.\n") + inkCheckShort("")},
	}
	coffee.EvState = nil
	got, _ := json.Marshal(coffee)
	exp, _ := json.Marshal(want)
	if !bytes.Equal(got, exp) {
		t.Errorf("coffee run\n%s\nwant\n%s", got, exp)
	}
	// splitmix64 from 0: its first output, a published value.
	r := inkCheckRand(0)
	if n := r.next(); n != 0xe220a8397b1dcdaf {
		t.Errorf("splitmix64(0) = %x", n)
	}
	// A step bound stops the run before the step.
	if r := inkCheckRun(p, "fixture", 0, 1, false); r.End != "maxsteps" || r.N.Steps != 1 || r.N.Choices != 0 {
		t.Errorf("bounded run %+v", r)
	}
}

// TestInkCheckSource: a file inside a zip inside a zip, read in memory.
func TestInkCheckSource(t *testing.T) {
	mk := func(name string, data []byte) []byte {
		var b bytes.Buffer
		z := zip.NewWriter(&b)
		w, _ := z.Create(name)
		w.Write(data)
		z.Close()
		return b.Bytes()
	}
	dir := t.TempDir()
	outer := dir + "/outer.zip"
	if err := os.WriteFile(outer, mk("inner.apk", mk("assets/story.json", []byte(inkCheckFixture))), 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := inkCheckSource(outer + "!inner.apk!assets/story.json")
	if err != nil || string(b) != inkCheckFixture {
		t.Fatalf("%v", err)
	}
	if _, err := inkCheckSource(outer + "!inner.apk!missing.json"); err == nil {
		t.Error("a missing entry: no error")
	}
	if f, l, err := inkCheckSeeds("1-300"); err != nil || f != 1 || l != 300 {
		t.Errorf("seeds %d %d %v", f, l, err)
	}
	if _, _, err := inkCheckSeeds("3-1"); err == nil {
		t.Error("seeds 3-1: no error")
	}
}
