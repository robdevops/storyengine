package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/ink"
	"github.com/robdevops/storyengine/internal/inkchat"
	"github.com/robdevops/storyengine/story"
)

// The differential harness (plan2 §8.4 item 2): a compiled-ink package's
// variants are replayed through Engine.Step along given choice indices,
// and each run is written as hashes only, so that a model of the same
// rules, run outside the repo, can be compared with it run by run. It
// writes no story text: only languages, seeds, hashes, counts and how
// each run ended. inklocal_test.go runs it on a package given at run
// time; TestInkDiffFormat runs it on the invented fixture.

// inkDiffJourney is the reserved Turn.Vars key of the journey (inkchat's).
const inkDiffJourney = "\x01journey"

// inkDiffSteps bounds the Steps of one run; a run that uses them all
// counts as stuck.
const inkDiffSteps = 100000

// inkDiffRun is one run as items, before hashing. Each list is what its
// hash covers, in order:
//   - Lines: every posted line, "P|" for the player's or "-|" else,
//     then "M:" and a message's text, "I:" and a picture's names, or
//     "A:" and a clip's name (base names, lower case, no extension; a
//     composite's joined by "+"); and "R:" and a choice's Reply, where
//     the chat posts it, right after the choice. The engine's own busy
//     line is left out.
//   - Menus: each choice list, the buttons' texts joined by "\x1f".
//   - Days: each day break, "N@i", day N starting at line i.
//   - DayVar: the day counter's value at each menu and at the end ("-"
//     when the story has none).
//   - Journey: the journey's destinations at the end.
//   - End: "end", "ranout", "error", "stuck", "stop" (the indices ran out
//     at a menu) or "badindex" (an index the menu doesn't have).
type inkDiffRun struct {
	Lines, Menus, Days, DayVar []string
	Journey, End               string
}

// inkDiffRecord is one line of the output file.
type inkDiffRecord struct {
	Lang    string         `json:"lang"`
	Seed    int            `json:"seed"`
	Lines   string         `json:"lines"`
	Choices string         `json:"choices"`
	Days    string         `json:"days"`
	DayVar  string         `json:"dayvar"`
	Journey string         `json:"journey"`
	End     string         `json:"end"`
	N       map[string]int `json:"n"`
	// Items, written only when asked for, are each list's items hashed
	// one by one, to find where two runs part.
	Items map[string][]string `json:"items,omitempty"`
}

// inkDiffHash is the first 8 hex digits of the SHA-256 of items joined
// by "\x1e".
func inkDiffHash(items []string) string {
	h := sha256.Sum256([]byte(strings.Join(items, "\x1e")))
	return hex.EncodeToString(h[:])[:8]
}

// record is the run as the file has it, with each item's hash if items.
func (r inkDiffRun) record(lang string, seed int, items bool) inkDiffRecord {
	rec := inkDiffRecord{
		Lang: lang, Seed: seed,
		Lines: inkDiffHash(r.Lines), Choices: inkDiffHash(r.Menus), Days: inkDiffHash(r.Days),
		DayVar: inkDiffHash(r.DayVar), Journey: inkDiffHash([]string{r.Journey}), End: r.End,
		N: map[string]int{"lines": len(r.Lines), "menus": len(r.Menus), "days": len(r.Days), "dayvar": len(r.DayVar)},
	}
	if items {
		rec.Items = map[string][]string{}
		for name, l := range map[string][]string{"lines": r.Lines, "choices": r.Menus, "days": r.Days, "dayvar": r.DayVar} {
			hs := make([]string, len(l))
			for i, it := range l {
				hs[i] = inkDiffHash([]string{it})
			}
			rec.Items[name] = hs
		}
	}
	return rec
}

// inkDiffName is an asset's name as hashed: its base name, lower case,
// with no extension; a composite's ("A + B") joined by "+".
func inkDiffName(asset string) string {
	var out []string
	for _, a := range strings.Split(asset, " + ") {
		b := path.Base(strings.TrimSpace(a))
		out = append(out, strings.ToLower(strings.TrimSuffix(b, path.Ext(b))))
	}
	return strings.Join(out, "+")
}

// inkDiffLines are a Turn's lines as items, its busy line left out.
func inkDiffLines(t story.Turn) []string {
	var out []string
	for i, l := range t.Lines {
		_, pic := t.Pictures[i]
		_, clip := t.Audio[i]
		if i == len(t.Lines)-1 && t.OwnBusy && !pic && !clip && strings.HasPrefix(l, "[") && strings.HasSuffix(l, "]") {
			continue
		}
		who := "-|"
		if t.Player[i] {
			who = "P|"
		}
		switch {
		case pic:
			out = append(out, who+"I:"+inkDiffName(t.Pictures[i]))
		case clip:
			out = append(out, who+"A:"+inkDiffName(t.Audio[i]))
		default:
			out = append(out, who+"M:"+l)
		}
	}
	return out
}

// inkDiffValue is a kept value as an item.
func inkDiffValue(vars story.Vars, name string) string {
	if name == "" {
		return "-"
	}
	switch x := vars[name].(type) {
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case string:
		return x
	}
	return "-"
}

// inkDiffPlay replays choices through e.Step from a new play. dayVar is
// the day counter's name, kept by e ("" for none).
func inkDiffPlay(e story.Engine, choices []int, dayVar string) inkDiffRun {
	var r inkDiffRun
	var state []byte
	target, vars := story.EngineStart, story.Vars{}
	reply := "" // a choice's Reply, posted once the next turn's mark is placed
	k := 0
	for n := 0; ; n++ {
		if n >= inkDiffSteps {
			r.End = "stuck"
			return r
		}
		t, err := e.Step(state, target, vars)
		if err != nil {
			r.End = "error"
			return r
		}
		if t.Mark != nil {
			if d, ok := strings.CutPrefix(t.Mark.ID, "\x01day"); ok {
				r.Days = append(r.Days, d+"@"+strconv.Itoa(len(r.Lines)))
			}
		}
		if reply != "" {
			r.Lines = append(r.Lines, "R:"+reply)
			reply = ""
		}
		r.Lines = append(r.Lines, inkDiffLines(t)...)
		switch {
		case t.End:
			r.DayVar = append(r.DayVar, inkDiffValue(t.Vars, dayVar))
			if j, ok := t.Vars[inkDiffJourney].(string); ok {
				r.Journey = j
			}
			r.End = "end"
			if t.Place == story.EngineRanOut {
				r.End = "ranout"
			}
			return r
		case len(t.Choices) > 0:
			texts := make([]string, len(t.Choices))
			for i, c := range t.Choices {
				texts[i] = c.Text
			}
			r.Menus = append(r.Menus, strings.Join(texts, "\x1f"))
			r.DayVar = append(r.DayVar, inkDiffValue(t.Vars, dayVar))
			if k >= len(choices) {
				r.End = "stop"
				return r
			}
			i := choices[k]
			k++
			if i < 0 || i >= len(t.Choices) {
				r.End = "badindex"
				return r
			}
			reply, target = t.Choices[i].Reply, t.Choices[i].Target
		default:
			target = t.Next
		}
		state, vars = t.State, t.Vars
	}
}

// inkDiffEngine is the engine of v, a compiled-ink variant, as main
// builds it, rebuilt from its configuration to keep the day counter (so
// each Turn's Vars hold it) and to follow track, the place global, when
// given. It is the day counter's name, too, read from the engine's
// words: it is not written anywhere.
func inkDiffEngine(v variant, track string) (*inkchat.Engine, string, error) {
	b, err := buildInk(v, nil)
	if err != nil {
		return nil, "", err
	}
	dayVar := ""
	for _, w := range b.e.Words() {
		if name, ok := strings.CutPrefix(w, "day counter: "); ok {
			dayVar = name
		}
	}
	files, err := sharedFiles(v.archive)
	if err != nil {
		return nil, "", err
	}
	defer files.release()
	var progs []*ink.Program
	for _, file := range v.ink {
		data, err := files.read(inkEntry(v, file), maxEntry)
		if err != nil {
			return nil, "", err
		}
		p, err := ink.Load(data)
		if err != nil {
			return nil, "", err
		}
		progs = append(progs, p)
	}
	opt := inkchat.Options{Conf: b.e.Conf(), Track: track}
	if dayVar != "" {
		opt.Kept = []string{dayVar}
	}
	e, err := inkchat.New(playOrder(progs), b.host, opt)
	if err != nil {
		return nil, "", err
	}
	return e, dayVar, nil
}

// inkDiffChoices reads a choices file: per language, per seed (a decimal
// string), the choice indices of the run.
func inkDiffChoices(file string) (map[string]map[string][]int, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var c map[string]map[string][]int
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("%s: %v", file, err)
	}
	return c, nil
}

// inkDiffVariants are the compiled-ink variants of the package at pkg, by
// language.
func inkDiffVariants(pkg string) (map[string]variant, error) {
	abs, err := filepath.Abs(pkg)
	if err != nil {
		return nil, err
	}
	vs, _ := scanPackage(abs, filepath.Base(filepath.Dir(abs)))
	out := map[string]variant{}
	for _, v := range vs {
		if v.readerEngine() != inkEngine {
			continue
		}
		lang, ok := langOf(v.id)
		if !ok {
			continue
		}
		out[lang] = v
	}
	if len(out) == 0 {
		return nil, errors.New("no compiled-ink variant in the package")
	}
	return out, nil
}

// inkDiffPackage replays, for each language of choices the package has,
// each seed's indices, and writes one JSON record a line to out, sorted
// by language and seed, with each item's hash if items. A language the
// package lacks is an error. It returns the runs, for tests.
func inkDiffPackage(pkg, choicesFile, out, track string, items bool) (map[string]map[int]inkDiffRun, error) {
	choices, err := inkDiffChoices(choicesFile)
	if err != nil {
		return nil, err
	}
	vs, err := inkDiffVariants(pkg)
	if err != nil {
		return nil, err
	}
	f, err := os.Create(out)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	runs := map[string]map[int]inkDiffRun{}
	for _, lang := range slices.Sorted(maps.Keys(choices)) {
		v, ok := vs[lang]
		if !ok {
			return nil, fmt.Errorf("the package has no compiled-ink variant in language %s", lang)
		}
		e, dayVar, err := inkDiffEngine(v, track)
		if err != nil {
			return nil, fmt.Errorf("%s: %v", lang, err)
		}
		var seeds []int
		for s := range choices[lang] {
			n, err := strconv.Atoi(s)
			if err != nil {
				return nil, fmt.Errorf("%s: seed %q is not a number", lang, s)
			}
			seeds = append(seeds, n)
		}
		slices.Sort(seeds)
		runs[lang] = map[int]inkDiffRun{}
		for _, seed := range seeds {
			r := inkDiffPlay(e, choices[lang][strconv.Itoa(seed)], dayVar)
			runs[lang][seed] = r
			b, err := json.Marshal(r.record(lang, seed, items))
			if err != nil {
				return nil, err
			}
			w.Write(append(b, '\n'))
		}
	}
	if err := w.Flush(); err != nil {
		return nil, err
	}
	return runs, f.Close()
}

// inkDiffOutside is out as an absolute path, or an error if it lies in
// repo: the harness writes nothing into the repo.
func inkDiffOutside(repo, out string) (string, error) {
	r, err := filepath.Abs(repo)
	if err != nil {
		return "", err
	}
	abs, err := filepath.Abs(out)
	if err != nil {
		return "", err
	}
	if rel, err := filepath.Rel(r, abs); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%s is inside the repo", out)
	}
	return abs, nil
}

// TestInkDiffOutside: the output must lie outside the repo.
func TestInkDiffOutside(t *testing.T) {
	repo := t.TempDir()
	for out, ok := range map[string]bool{
		filepath.Join(repo, "out.jsonl"): false, repo: false, filepath.Join(repo, "a", "b"): false,
		filepath.Join(filepath.Dir(repo), "out.jsonl"): true, repo + "x": true,
	} {
		if _, err := inkDiffOutside(repo, out); (err == nil) != ok {
			t.Errorf("%s: %v", out, err)
		}
	}
}

// TestInkDiffFormat runs the harness on the invented fixture: two
// languages, a run per choice and one whose indices stop at the menu,
// and checks the file's records, the items behind the hashes, and that
// no story text is written.
func TestInkDiffFormat(t *testing.T) {
	setAPKDir(t.TempDir())
	defer setAPKDir("")
	_, pkg := inkGame(t, t.TempDir())
	dir := t.TempDir()
	choices := filepath.Join(dir, "choices.json")
	writeFiles(t, dir, map[string]string{"choices.json": `{"en": {"0": [0], "1": [1], "2": []}, "fr": {"0": [0], "7": [5]}}`})
	out := filepath.Join(dir, "out.jsonl")
	runs, err := inkDiffPackage(pkg, choices, out, "", false)
	if err != nil {
		t.Fatal(err)
	}

	wantLines := []string{
		"-|M:Welcome to the intro", "-|M:The intro is short",
		"-|M:Morning Bob", "-|M:Late here", "-|M:Day 1", "-|I:beach", "-|M:Coffee or tea?",
		"R:Coffee, please", "-|M:Coins 7", "-|A:hello_1", "-|M:See you",
	}
	en := runs["en"][0]
	if !slices.Equal(en.Lines, wantLines) {
		t.Errorf("lines\n%q\nwant\n%q", en.Lines, wantLines)
	}
	if !slices.Equal(en.Menus, []string{"Coffee\x1fTea"}) || !slices.Equal(en.Days, []string{"2@4"}) ||
		!slices.Equal(en.DayVar, []string{"2", "2"}) || en.End != "end" || en.Journey != "" {
		t.Errorf("run %+v", en)
	}
	tea := runs["en"][1]
	if tea.End != "end" || !slices.Contains(tea.Lines, "R:Tea, please") || slices.Equal(tea.Lines, en.Lines) {
		t.Errorf("tea run %+v", tea)
	}
	if r := runs["en"][2]; r.End != "stop" || len(r.Menus) != 1 || len(r.DayVar) != 1 {
		t.Errorf("stopped run %+v", r)
	}
	if r := runs["fr"][7]; r.End != "badindex" {
		t.Errorf("bad index run %+v", r)
	}

	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"Morning", "Bonjour", "Coffee", "beach", "hello", "Alice", "Bob", "garden"} {
		if strings.Contains(string(b), text) {
			t.Errorf("the file holds %q", text)
		}
	}
	var recs []inkDiffRecord
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		var r inkDiffRecord
		if err := json.Unmarshal([]byte(l), &r); err != nil {
			t.Fatalf("%q: %v", l, err)
		}
		recs = append(recs, r)
	}
	var keys []string
	for _, r := range recs {
		keys = append(keys, r.Lang+":"+strconv.Itoa(r.Seed))
		for _, h := range []string{r.Lines, r.Choices, r.Days, r.DayVar, r.Journey} {
			if len(h) != 8 || strings.Trim(h, "0123456789abcdef") != "" {
				t.Errorf("hash %q", h)
			}
		}
	}
	if !slices.Equal(keys, []string{"en:0", "en:1", "en:2", "fr:0", "fr:7"}) {
		t.Errorf("records %q", keys)
	}
	if r := recs[0]; r.Lines != inkDiffHash(wantLines) || r.Choices != inkDiffHash([]string{"Coffee\x1fTea"}) ||
		r.Days != inkDiffHash([]string{"2@4"}) || r.DayVar != inkDiffHash([]string{"2", "2"}) ||
		r.Journey != inkDiffHash([]string{""}) || r.End != "end" ||
		r.N["lines"] != len(wantLines) || r.N["menus"] != 1 || r.N["days"] != 1 || r.N["dayvar"] != 2 {
		t.Errorf("record %+v", r)
	}
	if recs[0].Lines == recs[3].Lines {
		t.Error("English and French runs hash the same")
	}
	if inkDiffHash([]string{"a", "b"}) == inkDiffHash([]string{"ab"}) {
		t.Error("items are not separated")
	}

	// The same run again writes the same file.
	out2 := filepath.Join(dir, "again.jsonl")
	if _, err := inkDiffPackage(pkg, choices, out2, "", false); err != nil {
		t.Fatal(err)
	}
	if b2, _ := os.ReadFile(out2); string(b2) != string(b) {
		t.Error("a second run differs")
	}

	// A language the package lacks, and a seed that is no number, fail.
	writeFiles(t, dir, map[string]string{"de.json": `{"ja": {"0": []}}`, "seed.json": `{"en": {"x": []}}`})
	for _, f := range []string{"de.json", "seed.json", "missing.json"} {
		if _, err := inkDiffPackage(pkg, filepath.Join(dir, f), filepath.Join(dir, "x.jsonl"), "", false); err == nil {
			t.Errorf("%s: no error", f)
		}
	}
}

// TestInkDiffLines: the busy line is left out only as a delay's own last
// line; pictures, clips and the player's lines are marked.
func TestInkDiffLines(t *testing.T) {
	tr := story.Turn{Result: story.Result{
		Lines:    []string{"hi", "", "", "[away]", "[away]"},
		Pictures: map[int]string{1: "a/x/Beach.xnb + b/y/sun.xnb"},
		Audio:    map[int]string{2: "a/en/hello_1.mp3"},
		Player:   map[int]bool{1: true},
		OwnBusy:  true,
	}}
	want := []string{"-|M:hi", "P|I:beach+sun", "-|A:hello_1", "-|M:[away]"}
	if got := inkDiffLines(tr); !slices.Equal(got, want) {
		t.Errorf("lines %q, want %q", got, want)
	}
	tr.OwnBusy = false
	if got := inkDiffLines(tr); len(got) != 5 {
		t.Errorf("without OwnBusy: %q", got)
	}
	if v := inkDiffValue(story.Vars{"d": float64(3)}, "d"); v != "3" {
		t.Errorf("value %q", v)
	}
	if v := inkDiffValue(story.Vars{}, ""); v != "-" {
		t.Errorf("no counter: %q", v)
	}
}
