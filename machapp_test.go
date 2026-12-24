package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/machocode/machtest"
	"github.com/robdevops/storyengine/story"
)

// machStrings are an iPhone app's strings; an id's place in machIDs is
// its case's number in the app's code.
var (
	machIDs = []string{"story_alice_is_busy", "story_bob_is_busy", "name_alice", "name_bob", "name_carol",
		"dialog_rewind_option_start", "dialog_rewind_option_gate", "dialog_rewind_option_wood", "story_someone_is_busy", "name_of_the_dog"}
	machStrings = map[string]string{"story_alice_is_busy": "[Alice is busy]", "story_bob_is_busy": "[Bob is busy]",
		"name_alice": "Alice", "name_bob": "Bob", "name_carol": "Carol", "name_of_the_dog": "Rex",
		"dialog_rewind_option_start": "The start", "dialog_rewind_option_gate": "By the gate", "dialog_rewind_option_wood": "In the wood",
		"story_someone_is_busy": "[$who is busy]"}
)

const machTalk = ":: Start\n<<set $met = false>><al>Hello, Bob.</al>\n[[Gate]]\n\n:: Gate\n<<set $met = true>><al>Hi.</al>\n<bo>Hm.</bo>\n[[Hill]]\n\n:: Hill\nUp.\n[[Wood]]\n\n:: Wood\nDark.\n"

// machDerived is what derive makes of machTalk in an iPhone app with the
// strings of ids, or all, and the functions code adds, look looking up
// an id by its number.
func machDerived(t *testing.T, ids []string, code func(f *machtest.File, look uint64)) (story.Derived, []item) {
	t.Helper()
	var f machtest.File
	code(&f, f.Lookup(f.Enum(machIDs...)))
	strs := map[string]string{}
	for _, id := range ids {
		strs[id] = machStrings[id]
	}
	st, err := story.Parse(strings.NewReader(machTalk), "talk")
	if err != nil {
		t.Fatal(err)
	}
	return derive(variant{strs: "strings_en.json", pkg: map[string][]byte{"strings_en.json": stringsJSON(strs)}, app: &pkgApp{iphone: true, dex: [][]byte{f.Bytes()}}}, st)
}

// num is the number of id's case.
func num(id string) uint64 { return uint64(slices.Index(machIDs, id)) }

// machLabels is code that loads each string of steps, a rewind label's
// id by its number, any other as it is.
func machLabels(f *machtest.File, look uint64, steps ...string) {
	c := f.Func()
	for i, s := range steps {
		if strings.HasPrefix(s, rewindPrefix) {
			c.Num(0, num(s)).Call(look)
		} else {
			c.Str(0, s).Keep(uint32(i))
		}
	}
	c.Ret()
}

// TestMachChoice: an iPhone app's two busy lines, one of which its code
// chooses by a variable the story sets.
func TestMachChoice(t *testing.T) {
	d, items := machDerived(t, []string{"story_alice_is_busy", "story_bob_is_busy"}, func(f *machtest.File, look uint64) {
		f.Func().Str(0, "$met").Keep(0).Str(2, "true").Call(look).
			Unless(4).Num(0, num("story_bob_is_busy")).Call(look).Jump(3).Num(0, num("story_alice_is_busy")).Call(look).Ret()
	})
	if want := []story.Said{{Text: "[Bob is busy]", If: "$met is true"}, {Text: "[Alice is busy]"}}; !slices.Equal(d.Busy, want) {
		t.Errorf("busy %+v, items %+v", d.Busy, items)
	}
}

// TestMachSpeakers: an iPhone app's speakers, from a table from their
// tags to their names' ids, one of whom the story never tags its
// default; and a busy line for each, its "$who" the speaker's name; or,
// if the code puts one other string there, that; or none, if it isn't
// known.
func TestMachSpeakers(t *testing.T) {
	ids := []string{"name_alice", "name_bob", "name_carol", "name_of_the_dog", "story_someone_is_busy"}
	table := func(f *machtest.File) {
		f.Func().Entry(0, "al", num("name_alice")).Entry(1, "bo", num("name_bob")).Entry(2, "ca", num("name_carol")).Ret()
	}
	fill := func(f *machtest.File, look uint64, id string) {
		f.Func().Str(0, "$who").Keep(0).Num(0, num(id)).Call(look).Ret()
	}
	d, items := machDerived(t, ids, func(f *machtest.File, look uint64) { table(f); fill(f, look, "name_carol") })
	if want := [][2]string{{"al", "Alice"}, {"bo", "Bob"}, {"ca", "Carol"}}; !slices.Equal(d.Speakers, want) || d.DefaultSpeaker != "ca" {
		t.Errorf("speakers %q, default %q, items %+v", d.Speakers, d.DefaultSpeaker, items)
	}
	if want := []story.Said{{Speaker: "bo", Text: "[Bob is busy]"}, {Speaker: "ca", Text: "[Carol is busy]"}, {Text: "[Alice is busy]"}}; !slices.Equal(d.Busy, want) {
		t.Errorf("busy %+v", d.Busy)
	}
	d, _ = machDerived(t, ids, func(f *machtest.File, look uint64) { fill(f, look, "name_of_the_dog") })
	if want := []story.Said{{Text: "[Rex is busy]"}}; !slices.Equal(d.Busy, want) {
		t.Errorf("one name for all: %+v", d.Busy)
	}
	d, _ = machDerived(t, ids, func(f *machtest.File, look uint64) {
		fill(f, look, "name_of_the_dog")
		fill(f, look, "name_bob")
	})
	if d.Busy != nil {
		t.Errorf("two names: %+v", d.Busy)
	}
}

// TestMachNoCode: a "$word" in the line of an app whose code can't be
// read isn't shown as it is.
func TestMachNoCode(t *testing.T) {
	if d, _ := machDerived(t, []string{"story_someone_is_busy"}, func(*machtest.File, uint64) {}); d.Busy != nil {
		t.Errorf("busy %+v", d.Busy)
	}
}

// TestMachCheckpoints: an iPhone app's checkpoints, from each shape of
// code that lists them, and none from others.
func TestMachCheckpoints(t *testing.T) {
	const start, gate, wood = "dialog_rewind_option_start", "dialog_rewind_option_gate", "dialog_rewind_option_wood"
	ids := []string{start, gate, wood}
	want := []story.Link{{Text: "The start", Target: "Start"}, {Text: "By the gate", Target: "Gate"}, {Text: "In the wood", Target: "Wood"}}
	for name, c := range map[string]struct {
		steps []string
		ok    bool
	}{
		"each after its passage":  {[]string{start, "Gate", gate, "Wood", wood}, true},
		"one fewer each time":     {[]string{"Wood", start, gate, wood, "Gate", start, gate, start}, true},
		"one without its passage": {[]string{"Wood", start, gate, wood, start, gate, start}, false},
		"one listed twice":        {[]string{start, "Gate", gate, "Wood", gate}, false},
		"only labels":             {[]string{start, gate, wood}, false},
	} {
		d, items := machDerived(t, ids, func(f *machtest.File, look uint64) { machLabels(f, look, c.steps...) })
		if c.ok && !slices.Equal(d.Checkpoints, want) || !c.ok && d.Checkpoints != nil {
			t.Errorf("%s: %+v, items %+v", name, d.Checkpoints, items)
		}
	}
}

// TestMachNumberedCheckpoints: the labels of an app that numbers them,
// for the one run of passages its code lists, as many as they are.
func TestMachNumberedCheckpoints(t *testing.T) {
	st, err := story.Parse(strings.NewReader(machTalk), "talk")
	if err != nil {
		t.Fatal(err)
	}
	strs := map[string]string{"dialog_rewind_option_1": "The start", "dialog_rewind_option_2": "By the gate", "dialog_rewind_option_3": "In the wood"}
	derived := func(mid ...string) []story.Link {
		var f machtest.File
		c := f.Func()
		for _, s := range slices.Concat([]string{"dialog_rewind_option_1"}, mid, []string{"dialog_rewind_option_%ld"}) {
			c.Str(0, s).Keep(0)
		}
		c.Ret()
		d, _ := derive(variant{strs: "strings_en.json", pkg: map[string][]byte{"strings_en.json": stringsJSON(strs)}, app: &pkgApp{iphone: true, dex: [][]byte{f.Bytes()}}}, st)
		return d.Checkpoints
	}
	if want := []story.Link{{Text: "The start", Target: "Start"}, {Text: "By the gate", Target: "Gate"}, {Text: "In the wood", Target: "Wood"}}; !slices.Equal(derived("index", "Gate", "Wood", "key"), want) {
		t.Errorf("checkpoints %+v", derived("index", "Gate", "Wood", "key"))
	}
	for _, mid := range [][]string{{"Gate"}, {"Gate", "Hill", "Wood"}, {"Gate", "Wood", "key", "Hill", "Wood"}} {
		if got := derived(mid...); got != nil {
			t.Errorf("%q: %+v", mid, got)
		}
	}
}
