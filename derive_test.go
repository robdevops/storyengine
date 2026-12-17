package main

import (
	"bytes"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/dex/dextest"
	"github.com/robdevops/storyengine/story"
)

// gardenGame is a Twee story with a build stamp in its title, in
// capitals in part, Alice's
// tag, Bob's <<d>> ID, two endings before a shared last line, and a
// passage no path reaches, which leads to a third.
const gardenGame = `:: StoryTitle
ALICE At The Gate 240101

:: StoryEndMarker
THE END

:: Start
<al>Hello, Bob.</al>
<<d bo>>Hi, Alice.<<endd>>
[[delay 90s|Gate]]

:: Gate
Which way?
[[Up the hill|Hill]] | [[Into the wood|Wood]]

:: Hill
<<d bo>>Up we go.<<endd>>
[[Over]]

:: Wood
Dark here.
[[Over]]

:: Dream
<<d bo>>A dream of mine.<<endd>>
[[Wake]]

:: Wake
Morning.
[[Woken]]

:: Woken
THE END

:: Over
THE END
`

// gardenStrings is the game's strings file.
const gardenStrings = `<?xml version="1.0" encoding="utf-8"?>
<resources>
  <string name="alice">Alice Liddell</string>
  <string name="bob">Bob Builder</string>
  <string name="carol">Carol</string>
  <string name="frank">Frank</string>
  <string name="story_bob_is_busy">[Bob\'s busy]</string>
  <string name="story_alice_is_waiting_for_you">[Alice waits]</string>
  <string name="story_bob_is_waiting_for_you">[Bob waits]</string>
  <string name="story_carol_is_waiting_for_you">[Carol waits]</string>
  <string name="story_dave_is_busy_long">[Dave is away]</string>
  <string name="story_erin_is_busy_long">[Erin is away]</string>
  <string name="dialog_rewind_option_begin">Back to the start</string>
  <string name="dialog_rewind_option_gate">At the gate</string>
  <string name="dialog_rewind_option_wood">In the wood</string>
  <string name="dialog_bonus_upsell_button">Bob\'s Dream</string>
  <string name="dialog_bonus_upsell">"Bob dreams too."</string>
</resources>`

// gardenDex is the game's code: it names each speaker's tag before the
// id of their name, once with a call between, and a fourth speaker's,
// as another method does for fewer of them, pairs each
// rewind label's id with its passage, names the passage no path reaches
// and the one it leads to, and has a regular expression of two links
// joined by "|".
func gardenDex() string {
	var f dextest.File
	eq, look, log := f.Method("Ljava/lang/String;", "equals"), f.Method("Lgarden/Words;", "lookUp"), f.Method("Lgarden/Log;", "note")
	pair := f.Method("Landroid/util/Pair;", "<init>")
	var notify []uint16
	for _, sp := range [][2]string{{"al", "alice"}, {"bo", "bob"}, {"ca", "carol"}, {"fr", "frank"}} {
		notify = append(notify, dextest.Join(dextest.ConstString(1, f.Str(sp[0])), dextest.Invoke(eq, 0, 1))...)
		if sp[0] == "bo" {
			notify = append(notify, dextest.Join(dextest.ConstString(4, f.Str("tapped")), dextest.Invoke(log, 4))...)
		}
		notify = append(notify, dextest.Join(dextest.ConstString(2, f.Str(sp[1])), dextest.Invoke(look, 3, 2))...)
	}
	f.Code("Lgarden/Notify;", "title", append(notify, dextest.ReturnVoid()...)...)
	f.Code("Lgarden/Other;", "title", dextest.Join( // fewer of whose tags the story has
		dextest.ConstString(1, f.Str("bo")), dextest.Invoke(eq, 0, 1), dextest.ConstString(2, f.Str("bob")), dextest.Invoke(look, 3, 2),
		dextest.ConstString(1, f.Str("zed")), dextest.Invoke(eq, 0, 1), dextest.ConstString(2, f.Str("carol")), dextest.Invoke(look, 3, 2),
		dextest.ReturnVoid())...)
	rewind := dextest.Join(dextest.ConstString(1, f.Str("dialog_rewind_option_begin")), dextest.Invoke(pair, 0, 1, 2),
		dextest.ConstString(1, f.Str("dialog_rewind_option_"))) // a label's id's start, no label's
	for _, cp := range [][2]string{{"gate", "Gate"}, {"wood", "Wood"}} {
		rewind = append(rewind, dextest.Join(dextest.ConstString(1, f.Str("dialog_rewind_option_"+cp[0])),
			dextest.ConstString(2, f.Str(cp[1])), dextest.Invoke(pair, 0, 1, 2))...)
	}
	f.Code("Lgarden/Rewind;", "options", append(rewind, dextest.ReturnVoid()...)...)
	f.Code("Lgarden/Bonus;", "start", dextest.Join(dextest.ConstString(0, f.Str("Dream")), dextest.ConstString(0, f.Str("Wake")), dextest.ReturnVoid())...)
	f.Str(`\[\[(.*)\]\]\s*\|\s*\[\[(.*)\]\]`)
	return string(f.Bytes())
}

// gardenPackage is the game's package: a zip of split APKs.
func gardenPackage(t *testing.T) string {
	return gardenPackageOf(t, gardenGame)
}

// gardenPackageOf is the game's package with story game.
func gardenPackageOf(t *testing.T, game string) string {
	apk := zipOf(t, map[string]string{"classes.dex": gardenDex(), "assets/StoryData_en.txt": game, "assets/strings_en.xml": gardenStrings})
	return zipOf(t, map[string]string{"base.apk": apk, "config.en.apk": zipOf(t, map[string]string{"res/values/x.xml": "x"})})
}

// readOnly reads the folder story in dir's one variant.
func readOnly(t *testing.T, dir string) *story.Story {
	t.Helper()
	vs, _ := scanFolder(dir)
	if len(vs) != 1 {
		t.Fatalf("variants %+v", vs)
	}
	st, err := readVariant(vs[0])
	if err != nil {
		t.Fatal(err)
	}
	return st
}

// rendered is passage p of st as played with _speaker as given.
func rendered(t *testing.T, st *story.Story, p *story.Passage, speaker string) string {
	t.Helper()
	if p == nil {
		return "<none>"
	}
	r, err := st.RenderWith(p, story.Vars{}, story.Visits{}, story.Vars{"speaker": speaker})
	if err != nil {
		t.Fatal(err)
	}
	return strings.Join(r.Lines, "\n")
}

// TestDerive: a Twee story read from its game package gets the passages
// an add-on would give it, from its strings file, its code and its own
// text: its title without its build stamp, in title case, its speakers by the code's
// tags and names, but for one with no tag or line, the one it doesn't
// tag who has a waiting line the default, the busy line, a waiting line for each speaker, the one the
// story tags most's for any, the checkpoints the code pairs with
// labels, the endings before a last line, shared or not, the extra
// story the code names, not the passage it leads to, and joined choices. Two busy-long ids that aren't the
// speakers' make nothing, and check -v says so. The same story in a
// folder of its own gets none, but its title still loses its build stamp.
func TestDerive(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "garden")
	writeFiles(t, dir, map[string]string{"game.zip": gardenPackage(t)})
	st := readOnly(t, dir)
	if st.Title != "Alice at the Gate" {
		t.Errorf("title %q", st.Title)
	}
	if want := map[string]string{"al": "Alice Liddell", "bo": "Bob Builder", "ca": "Carol"}; !maps.Equal(st.Speakers, want) || st.DefaultSpeaker != "ca" {
		t.Errorf("speakers %q, default %q", st.Speakers, st.DefaultSpeaker)
	}
	if got := rendered(t, st, st.Busy, ""); got != "[Bob's busy]" || st.BusyLong != nil {
		t.Errorf("busy %q, busy long %v", got, st.BusyLong)
	}
	for spk, want := range map[string]string{"al": "[Alice waits]", "bo": "[Bob waits]", "ca": "[Carol waits]", "": "[Bob waits]", "fr": "[Bob waits]"} {
		if got := rendered(t, st, st.Wait, spk); got != want {
			t.Errorf("waiting for %q: %q", spk, got)
		}
	}
	if want := []story.Link{{Text: "Back to the start", Target: "Start"}, {Text: "At the gate", Target: "Gate"}, {Text: "In the wood", Target: "Wood"}}; !slices.Equal(st.Checkpoints, want) {
		t.Errorf("checkpoints %+v", st.Checkpoints)
	}
	var ends []string
	for _, e := range st.Ends {
		ends = append(ends, e.Target+":"+e.Text)
	}
	if !slices.Equal(ends, []string{"Hill:", "Wood:", "Wake:"}) {
		t.Errorf("endings %q", ends)
	}
	if len(st.Extras) != 1 || st.Extras[0].Link != (story.Link{Text: "Bob's Dream", Target: "Dream", Reply: "Bob dreams too."}) {
		t.Errorf("extras %+v", st.Extras)
	}
	if !st.Joined {
		t.Error("choices not joined")
	}
	var out bytes.Buffer
	vs, notes := packageVariants(dir)
	checkVariants(dir, vs, notes, true, &out)
	for _, want := range []string{"derived from its package: StoryTitle, StorySpeakers, StoryBusy, StoryWaiting, StoryCheckpoints, StoryEndings, StoryExtras, StorySettings (choices, default speaker) (",
		"derived StoryBusyLong: not made, as 2 ids match, not each a speaker's", "derived StoryCheckpoints: 3, from the code, labelled by the strings file; the add-on has none"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("check -v lacks %q:\n%s", want, out.String())
		}
	}
	plain := filepath.Join(t.TempDir(), "garden")
	writeFiles(t, plain, map[string]string{"StoryData_en.txt": gardenGame})
	if st := readOnly(t, plain); st.Title != "ALICE At The Gate" || st.Speakers != nil || st.Busy != nil {
		t.Errorf("a folder of its own's story: title %q, speakers %q", st.Title, st.Speakers)
	}
}

// TestDeriveEndingsExtra: a passage before an end marker's that no play
// reaches, from Start or from a passage the code names, is no ending; an
// extra story is titled by a StoryTitle the story defines again among
// its own passages, without its build stamp, in title case; and check
// takes an add-on that also lists, unnamed, a passage with no link as
// the same, as it ends the story listed or not, but not one whose links
// are all in branches.
func TestDeriveEndingsExtra(t *testing.T) {
	game := strings.Replace(gardenGame, ":: Wake\n", ":: StoryTitle\nBOB'S DREAM OF THE SEA 240101\n\n:: Wake\n", 1) +
		"\n:: Letter\nNo one reads this.\n[[Over]]\n\n:: Note\n<<if $met is 1>>[[Hill]]<<endif>>\n"
	dir := filepath.Join(t.TempDir(), "garden")
	writeFiles(t, dir, map[string]string{"game.zip": gardenPackageOf(t, game)})
	st := readOnly(t, dir)
	var ends []string
	for _, e := range st.Ends {
		ends = append(ends, e.Target)
	}
	if !slices.Equal(ends, []string{"Hill", "Wood", "Wake"}) {
		t.Errorf("endings %q", ends)
	}
	if st.Title != "Alice at the Gate" || len(st.Extras) != 1 || st.Extras[0].Link != (story.Link{Text: "Bob's Dream of the Sea", Target: "Dream", Reply: "Bob dreams too."}) {
		t.Errorf("title %q, extras %+v", st.Title, st.Extras)
	}
	for add, want := range map[string]string{
		"[[Wake]]\n[[Hill]]\n[[Over]]\n[[Wood]]\n":         "is the same",
		"[[Hill]]\n[[Wood]]\n[[Wake]]\n[[Note]]\n":         "differs",
		"[[Hill]]\n[[Wood]]\n[[Wake]]\n[[The sea|Over]]\n": "differs",
	} {
		writeFiles(t, dir, map[string]string{"StoryData_en.add.twee": ":: StoryEndings\n" + add})
		var out bytes.Buffer
		vs, notes := packageVariants(dir)
		checkVariants(dir, vs, notes, true, &out)
		if line := "derived StoryEndings: 3, each the passage before an end marker's that a play reaches; the add-on's, played, " + want; !strings.Contains(out.String(), line) {
			t.Errorf("add-on %q: check -v lacks %q:\n%s", add, line, out.String())
		}
	}
}

// TestDeriveAddOn: an add-on's passages replace those derived, passage by
// passage, and its StorySettings lines theirs, setting by setting; check
// says which are played instead, and whether each is the same, its
// spaces aside, a title in other case not. An add-on's StorySpeakers
// replaces the default speaker derived too.
func TestDeriveAddOn(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "garden")
	writeFiles(t, dir, map[string]string{"game.zip": gardenPackage(t),
		"StoryData_en.add.twee": ":: StoryTitle\nalice at the gate\n\n:: StoryBusy\n[Bob's  busy]\n\n:: StoryCheckpoints\n[[Gate]]\n\n:: StorySettings\nreleased: 2019\ndefault speaker: al\n"})
	st := readOnly(t, dir)
	if st.Title != "alice at the gate" || len(st.Checkpoints) != 2 || st.Checkpoints[1] != (story.Link{Text: "Gate", Target: "Gate"}) {
		t.Errorf("title %q, checkpoints %+v", st.Title, st.Checkpoints)
	}
	if !st.Joined || st.DefaultSpeaker != "al" || st.Released.Year() != 2019 || len(st.Speakers) != 3 {
		t.Errorf("joined %v, default speaker %q, released %v, speakers %q", st.Joined, st.DefaultSpeaker, st.Released, st.Speakers)
	}
	var out bytes.Buffer
	vs, notes := packageVariants(dir)
	checkVariants(dir, vs, notes, true, &out)
	for _, want := range []string{"; the add-on's StoryTitle, default speaker, StoryBusy, StoryCheckpoints played instead (",
		"derived StoryBusy: its one id in the strings file; the add-on's, played, is the same",
		"derived default speaker: the one speaker the code names who has no tag in the story, but a busy or waiting line; the add-on's, played, differs",
		"derived StoryTitle: the story's own, without a build stamp, in title case; the add-on's, played, differs"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("check -v lacks %q:\n%s", want, out.String())
		}
	}
	writeFiles(t, dir, map[string]string{"StoryData_en.add.twee": ":: StorySpeakers\nbo: Bob\n"})
	if st := readOnly(t, dir); st.DefaultSpeaker != "" || st.Speakers["bo"] != "Bob" {
		t.Errorf("with the add-on's speakers: default speaker %q", st.DefaultSpeaker)
	}
}

// TestDeriveArrays: checkpoints the code fills an array of are labelled
// by their place, after Start's; the app unpacked has its code beside
// its assets/.
func TestDeriveArrays(t *testing.T) {
	var f dextest.File
	arr := f.Type("[Ljava/lang/String;")
	f.Code("Lgarden/Rewind;", "options", dextest.Join(
		dextest.ConstString(0, f.Str("dialog_rewind_option_1")), dextest.Const4(2, 2), dextest.NewArray(2, 2, arr),
		dextest.Const4(3, 0), dextest.ConstString(4, f.Str("Hill")), dextest.AputObject(4, 2, 3),
		dextest.Const4(3, 1), dextest.ConstString(4, f.Str("Wood")), dextest.AputObject(4, 2, 3), dextest.ReturnObject(2))...)
	strs := `<resources><string name="dialog_rewind_option_1">Start</string><string name="dialog_rewind_option_2">Hill</string>` +
		`<string name="dialog_rewind_option_3">Wood</string></resources>`
	dir := filepath.Join(t.TempDir(), "garden")
	writeFiles(t, dir, map[string]string{"classes.dex": string(f.Bytes())}) // the app unpacked
	writeFiles(t, filepath.Join(dir, "assets"), map[string]string{"StoryData_en.txt": gardenGame, "strings_en.xml": strs})
	st := readOnly(t, dir)
	if want := []story.Link{{Text: "Start", Target: "Start"}, {Text: "Hill", Target: "Hill"}, {Text: "Wood", Target: "Wood"}}; !slices.Equal(st.Checkpoints, want) {
		t.Errorf("checkpoints %+v", st.Checkpoints)
	}
}

// TestDeriveRules: two passages no path reaches that the code names and
// that lead to each other are no extra story, and check -v says why; of
// two tags with one name's id, the first has its busy line, every time.
func TestDeriveRules(t *testing.T) {
	var f dextest.File
	f.Code("Lgarden/Bonus;", "start", dextest.Join(dextest.ConstString(0, f.Str("Dream")), dextest.ConstString(0, f.Str("Wake")), dextest.ReturnVoid())...)
	st, err := story.Parse(strings.NewReader(":: Start\nHi.\n\n:: Dream\nA dream.\n[[Wake]]\n\n:: Wake\nAwake.\n[[Dream]]\n"), "garden")
	if err != nil {
		t.Fatal(err)
	}
	d, items := derive(variant{app: &pkgApp{dex: [][]byte{f.Bytes()}}}, st)
	if d.Extras != nil || !slices.Contains(items, item{"StoryExtras", "the code names 2 passages no path reaches", false}) {
		t.Errorf("extras %+v, items %+v", d.Extras, items)
	}
	strs := map[string]string{"story_alice_is_busy": "[Alice is busy]", "story_bob_is_busy": "[Bob's busy]"}
	keys := map[string]string{"al": "alice", "bo": "bob", "bb": "bob"}
	want := []story.Said{{Speaker: "bb", Text: "[Bob's busy]"}, {Text: "[Alice is busy]"}}
	for range 50 {
		if got := said(strs, story.BusyKey, keys, map[string]int{"al": 2}, nil, "StoryBusy", func(string, bool, string, ...any) {}); !slices.Equal(got, want) {
			t.Fatalf("busy %+v", got)
		}
	}
}

// FuzzAppCode: no code, however damaged, makes reading it panic.
func FuzzAppCode(f *testing.F) {
	f.Add([]byte(gardenDex()))
	var g dextest.File
	g.Code("Lgarden/Busy;", "run", choiceCode(&g, "$met", "1", "story_alice_is_busy", "story_bob_is_busy", true, false)...)
	g.Code("Lgarden/Rewind;", "run", dialogCode(&g, "dialog_rewind_start", "dialog_rewind_gate_day2")...)
	g.Code("Lgarden/Reset;", "run", resetCode(&g, "", "", "Gate")...)
	f.Add(g.Bytes())
	f.Add(headerDex(true))
	f.Fuzz(func(t *testing.T, b []byte) { readAppCode([][]byte{b}) })
}

// meetGame is a Twee story that sets $met, as a number.
const meetGame = ":: Start\n<<set $met to 0>>Hello, Bob.\n[[Gate]]\n\n:: Gate\n<<set $met to 1>>Hi, Alice.\n[[Hill]]\n\n:: Hill\nUp.\n[[Wood]]\n\n:: Wood\nDark.\n"

// meetStrings is its strings file, as ids and texts.
var meetStrings = map[string]string{"story_alice_is_busy": "[Alice is busy]", "story_bob_is_busy": "[Bob is busy]",
	"dialog_rewind_start": "Back to the start", "dialog_rewind_gate_day2": "At the gate", "dialog_rewind_wood_day3": "In the wood",
	"dialog_rewind_sure": "Sure?", "dialog_rewind_option_gate": "By the gate", "alice_upsell_note": "Alice says hi", "bob_upsell_note": "Bob says hi"}

// choiceCode is a method that gets variable name, and if it is not null
// and equals value, if-eqz, or doesn't, if-nez, looks up a, and logs,
// else b; if wrong, null goes where a is looked up.
func choiceCode(f *dextest.File, name, value, a, b string, nez, wrong bool) []uint16 {
	get, eq := f.Method("Ljava/util/HashMap;", "get"), f.Method("Ljava/lang/String;", "equalsIgnoreCase")
	look, log := f.Method("Lgarden/Words;", "lookUp"), f.Method("Lgarden/Log;", "note")
	branch := dextest.IfEqz
	if nez {
		branch = dextest.IfNez
	}
	other := dextest.Join(dextest.ConstString(4, f.Str(b)), dextest.Invoke(look, 0, 4))
	then := dextest.Join(dextest.ConstString(4, f.Str(a)), dextest.Invoke(look, 0, 4), dextest.ConstString(5, f.Str("tapped")),
		dextest.Invoke(log, 5), dextest.Goto(int8(len(other)+1)))
	test := dextest.Join(dextest.ConstString(3, f.Str(value)), dextest.Invoke(eq, 2, 3), dextest.MoveResultValue(2))
	null := 2 + len(test) + 2 + len(then) // to the line if not equal
	if nez != wrong {
		null = 2 + len(test) + 2
	}
	return dextest.Join(dextest.ConstString(1, f.Str(name)), dextest.Invoke(get, 0, 1), dextest.MoveResult(2),
		dextest.IfEqz(2, int16(null)), test, branch(2, int16(2+len(then))), then, other, dextest.ReturnVoid())
}

// dialogCode is a method that looks up each id given and puts it under
// "slot0", "slot1"…, after a rewind id put under "title1".
func dialogCode(f *dextest.File, ids ...string) []uint16 {
	look, put := f.Method("Lgarden/Words;", "lookUp"), f.Method("Ljava/util/HashMap;", "put")
	code := dextest.Join(dextest.ConstString(1, f.Str("dialog_rewind_sure")), dextest.Invoke(look, 0, 1), dextest.MoveResult(1),
		dextest.ConstString(2, f.Str("title1")), dextest.Invoke(put, 3, 2, 1))
	for i, id := range ids {
		code = append(code, dextest.Join(dextest.ConstString(1, f.Str(id)), dextest.Invoke(look, 0, 1), dextest.MoveResult(1),
			dextest.ConstString(2, f.Str(fmt.Sprintf("slot%d", i))), dextest.Invoke(put, 3, 2, 1))...)
	}
	return append(code, dextest.ReturnVoid()...)
}

// resetCode is a method that resets to the index of each passage given,
// in order, to 0 for "", passing tag too if not "".
func resetCode(f *dextest.File, tag string, names ...string) []uint16 {
	reset, index := f.Method("Lgarden/Story;", "resetTo"), f.Method("Lgarden/Story;", "indexOf")
	call := dextest.Invoke(reset, 0, 1)
	if tag != "" {
		call = dextest.Join(dextest.ConstString(3, f.Str(tag)), dextest.Invoke(reset, 0, 1, 3))
	}
	var code []uint16
	for _, n := range names {
		if n == "" {
			code = append(code, dextest.Join(dextest.Const4(1, 0), call)...)
		} else {
			code = append(code, dextest.Join(dextest.ConstString(2, f.Str(n)), dextest.Invoke(index, 0, 2), dextest.MoveResultValue(1), call)...)
		}
	}
	return append(code, dextest.ReturnVoid()...)
}

// meetDerived is what derive makes of meetGame with the strings given
// and the code of the methods given.
func meetDerived(t *testing.T, strs map[string]string, methods ...func(*dextest.File) []uint16) (story.Derived, []item) {
	t.Helper()
	var f dextest.File
	for i, m := range methods {
		f.Code(fmt.Sprintf("Lgarden/M%d;", i), "run", m(&f)...)
	}
	xml := "<resources>"
	for _, id := range slices.Sorted(maps.Keys(strs)) {
		xml += fmt.Sprintf(`<string name="%s">%s</string>`, id, strs[id])
	}
	st, err := story.Parse(strings.NewReader(meetGame), "garden")
	if err != nil {
		t.Fatal(err)
	}
	return derive(variant{strs: "strings_en.xml", pkg: map[string][]byte{"strings_en.xml": []byte(xml + "</resources>")}, app: &pkgApp{dex: [][]byte{f.Bytes()}}}, st)
}

// TestDeriveChoice: two busy ids the code chooses between, comparing a
// variable the story sets equal to a number with it, give a busy line
// chosen by it, either way round the code branches, the string where it
// branches to, not the next, the other; a list's ids chosen the same way
// are passed over. A word compared, a variable the story never sets, nor
// to the number, a null going to the line if equal, a branch back, a
// third id or two methods choosing differently make nothing, and check
// -v says so.
func TestDeriveChoice(t *testing.T) {
	type method = func(*dextest.File) []uint16
	choice := func(name, value, a, b string, nez, wrong bool) method {
		return func(f *dextest.File) []uint16 { return choiceCode(f, name, value, a, b, nez, wrong) }
	}
	back := func(f *dextest.File) []uint16 { // Bob's, then a test of $met branching back to it, then Alice's
		get, eq, look := f.Method("Ljava/util/HashMap;", "get"), f.Method("Ljava/lang/String;", "equalsIgnoreCase"), f.Method("Lgarden/Words;", "lookUp")
		code := dextest.Join(dextest.ConstString(4, f.Str("story_bob_is_busy")), dextest.Invoke(look, 0, 4),
			dextest.ConstString(1, f.Str("$met")), dextest.Invoke(get, 0, 1), dextest.MoveResult(2),
			dextest.ConstString(3, f.Str("1")), dextest.Invoke(eq, 2, 3), dextest.MoveResultValue(2))
		return dextest.Join(code, dextest.IfEqz(2, int16(-len(code))), dextest.ConstString(4, f.Str("story_alice_is_busy")), dextest.Invoke(look, 0, 4), dextest.ReturnVoid())
	}
	ab := []string{"story_alice_is_busy", "story_bob_is_busy"}
	alice := []story.Said{{If: "$met is 1", Text: "[Alice is busy]"}, {Text: "[Bob is busy]"}}
	bob := []story.Said{{If: "$met is 1", Text: "[Bob is busy]"}, {Text: "[Alice is busy]"}}
	carol := maps.Clone(meetStrings)
	carol["story_carol_is_busy"] = "[Carol is busy]"
	none, ways := "2 ids match, not each a speaker's, nor chosen by a variable the story sets", "2 ids match, and the code chooses between them 2 ways"
	for _, c := range []struct {
		name    string
		strs    map[string]string
		methods []method
		want    []story.Said
		how     string
	}{
		{"if-eqz", meetStrings, []method{choice("$met", "1", "alice_upsell_note", "bob_upsell_note", false, false),
			choice("$met", "1", ab[0], ab[1], false, false), choice("$met", "1", ab[0], ab[1], false, false)}, alice, ""},
		{"if-nez", meetStrings, []method{choice("$met", "1", ab[0], ab[1], true, false)}, bob, ""},
		{"a word", meetStrings, []method{choice("$met", "yes", ab[0], ab[1], false, false)}, nil, none},
		{"never set", meetStrings, []method{choice("$gone", "1", ab[0], ab[1], false, false)}, nil, none},
		{"never set to it", meetStrings, []method{choice("$met", "2", ab[0], ab[1], false, false)}, nil, none},
		{"null if equal", meetStrings, []method{choice("$met", "1", ab[0], ab[1], false, true)}, nil, none},
		{"null if equal, if-nez", meetStrings, []method{choice("$met", "1", ab[0], ab[1], true, true)}, nil, none},
		{"a branch back", meetStrings, []method{back}, nil, none},
		{"a third id", carol, []method{choice("$met", "1", ab[0], ab[1], false, false)}, nil, "3 ids match, not each a speaker's, nor chosen by a variable the story sets"},
		{"two ways", meetStrings, []method{choice("$met", "1", ab[0], ab[1], false, false), choice("$met", "1", ab[1], ab[0], false, false)}, nil, ways},
	} {
		d, items := meetDerived(t, c.strs, c.methods...)
		if !slices.Equal(d.Busy, c.want) || c.how != "" && !slices.Contains(items, item{"StoryBusy", c.how, false}) {
			t.Errorf("%s: busy %+v, items %+v", c.name, d.Busy, items)
		}
	}

	var f dextest.File
	f.Code("Lgarden/Busy;", "run", choiceCode(&f, "$met", "1", "story_alice_is_busy", "story_bob_is_busy", false, false)...)
	xml := `<resources><string name="story_alice_is_busy">[Alice is busy]</string><string name="story_bob_is_busy">[Bob is busy]</string></resources>`
	dir := filepath.Join(t.TempDir(), "garden")
	writeFiles(t, dir, map[string]string{"classes.dex": string(f.Bytes()),
		"StoryData_en.add.twee": ":: StoryTitle\nGarden\n\n:: StoryBusy\n<<if $met is 1>>[Alice is busy]<<else>>[Bob is busy]<<endif>>\n"})
	writeFiles(t, filepath.Join(dir, "assets"), map[string]string{"StoryData_en.txt": meetGame, "strings_en.xml": xml})
	st := readOnly(t, dir)
	for at, want := range map[string]string{"Start": "[Bob is busy]", "Gate": "[Alice is busy]"} {
		vars := story.Vars{}
		if _, err := st.Render(st.Passages[at], vars, story.Visits{}); err != nil {
			t.Fatal(err)
		}
		if r, err := st.Render(st.Busy, vars, story.Visits{}); err != nil || strings.Join(r.Lines, "\n") != want {
			t.Errorf("busy after %s: %q, %v", at, r.Lines, err)
		}
	}
	var out bytes.Buffer
	vs, notes := packageVariants(dir)
	checkVariants(dir, vs, notes, true, &out)
	if want := "derived StoryBusy: 2 ids, chosen by a variable the story sets, as the code compares it; the add-on's, played, is the same"; !strings.Contains(out.String(), want) {
		t.Errorf("check -v lacks %q:\n%s", want, out.String())
	}
}

// TestDeriveDialog: a rewind dialog's labels, by key and number, go in
// order with the passages a method resets to, Start first when it names
// none, a passage when it names one; a method naming them in another
// order, but resetting to none, a dialog mixing other ids, one with one
// label, and the dialog again are passed over. Labels as many as no
// method's resets, or two methods', a reset to no passage, to none but
// first, or passed a string, a label with no text, two dialogs, or
// checkpoints found both this way and the other, unless alike, make
// none, and check -v says so.
func TestDeriveDialog(t *testing.T) {
	type method = func(*dextest.File) []uint16
	dialog := func(ids ...string) method {
		return func(f *dextest.File) []uint16 { return dialogCode(f, ids...) }
	}
	reset := func(tag string, names ...string) method {
		return func(f *dextest.File) []uint16 { return resetCode(f, tag, names...) }
	}
	days := func(f *dextest.File) []uint16 { // the passages, in the other order, with no reset
		index := f.Method("Lgarden/Story;", "indexOf")
		return dextest.Join(dextest.ConstString(2, f.Str("Wood")), dextest.Invoke(index, 0, 2), dextest.MoveResultValue(1),
			dextest.ConstString(2, f.Str("Gate")), dextest.Invoke(index, 0, 2), dextest.MoveResultValue(1), dextest.ReturnVoid())
	}
	options := func(f *dextest.File) []uint16 { // the other rule's: Start's label alone, the gate's with Gate
		pair := f.Method("Landroid/util/Pair;", "<init>")
		return dextest.Join(dextest.ConstString(3, f.Str("dialog_rewind_option_start")), dextest.ConstString(1, f.Str("dialog_rewind_option_gate")),
			dextest.ConstString(2, f.Str("Gate")), dextest.Invoke(pair, 0, 1, 2), dextest.ReturnVoid())
	}
	ids := []string{"dialog_rewind_start", "dialog_rewind_gate_day2", "dialog_rewind_wood_day3"}
	want := []story.Link{{Text: "Back to the start", Target: "Start"}, {Text: "At the gate", Target: "Gate"}, {Text: "In the wood", Target: "Wood"}}
	hill := slices.Clone(want)
	hill[0].Target = "Hill"
	blank, opts := maps.Clone(meetStrings), maps.Clone(meetStrings)
	blank[ids[1]] = " "
	opts["dialog_rewind_option_start"] = "Back to the start"
	made := "3, from the code's rewind dialog, labelled by the strings file, by order with the passages it resets to"
	noReset := "the rewind dialog's %d labels go with %d methods resetting to as many passages, not one"
	for _, c := range []struct {
		name    string
		strs    map[string]string
		methods []method
		want    []story.Link
		how     string // "" for no item
	}{
		{"in order", meetStrings, []method{days, dialog(ids...), dialog(ids[0], "alice_upsell_note"), dialog(ids[0]), reset("", "", "Gate", "Wood"), days, dialog(ids...)}, want, made},
		{"a passage first", meetStrings, []method{dialog(ids...), reset("", "Hill", "Gate", "Wood")}, hill, made},
		{"one label", meetStrings, []method{dialog(ids[0]), reset("", "", "Gate")}, nil, ""},
		{"too few labels", meetStrings, []method{dialog(ids[:2]...), reset("", "", "Gate", "Wood")}, nil, fmt.Sprintf(noReset, 2, 0)},
		{"two resets", meetStrings, []method{dialog(ids...), reset("", "", "Gate", "Wood"), reset("", "", "Wood", "Gate")}, nil, fmt.Sprintf(noReset, 3, 2)},
		{"no passage", meetStrings, []method{dialog(ids...), reset("", "", "Gate", "Nowhere")}, nil, fmt.Sprintf(noReset, 3, 0)},
		{"none but first", meetStrings, []method{dialog(ids...), reset("", "", "Gate", "")}, nil, fmt.Sprintf(noReset, 3, 0)},
		{"a string passed", meetStrings, []method{dialog(ids...), reset("now", "", "Gate", "Wood")}, nil, fmt.Sprintf(noReset, 3, 0)},
		{"no text", blank, []method{dialog(ids...), reset("", "", "Gate", "Wood")}, nil, "the rewind dialog's labels are not each in the strings file"},
		{"two dialogs", meetStrings, []method{dialog(ids...), dialog(ids[0], ids[2], ids[1]), reset("", "", "Gate", "Wood")}, nil, "the code has 2 rewind dialogs"},
		{"both ways", opts, []method{dialog(ids...), reset("", "", "Gate", "Wood"), options}, nil, "2 methods of the code list checkpoints"},
		{"both ways alike", opts, []method{dialog("dialog_rewind_option_start", "dialog_rewind_option_gate"), reset("", "", "Gate"), options},
			[]story.Link{{Text: "Back to the start", Target: "Start"}, {Text: "By the gate", Target: "Gate"}}, "2, from the code's rewind dialog, labelled by the strings file, by order with the passages it resets to"},
	} {
		d, items := meetDerived(t, c.strs, c.methods...)
		has := slices.ContainsFunc(items, func(it item) bool { return it.name == "StoryCheckpoints" })
		if !slices.Equal(d.Checkpoints, c.want) || c.how == "" && has || c.how != "" && !slices.Contains(items, item{"StoryCheckpoints", c.how, c.want != nil}) {
			t.Errorf("%s: checkpoints %+v, items %+v", c.name, d.Checkpoints, items)
		}
	}
}

// tideGame is a story in English whose code compares its speakers' tags,
// a colour's too, but names none of them, as Alice's start of her name
// and the professor's the word before his.
// TestDeriveTextSpeakersFirst: with no English story, the others follow
// the first with a language, not one with none, a story of its own,
// which follows none.
func TestDeriveTextSpeakersFirst(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "tide")
	de := strings.ReplaceAll(tideGameDe, "Doktor", "Professor")
	apk := zipOf(t, map[string]string{"classes.dex": tideDex(), "assets/StoryData.txt": tideGameOther, "assets/StoryData_de.txt": de, "assets/StoryData_fr.txt": tideGameFr})
	writeFiles(t, dir, map[string]string{"game.zip": apk})
	vs, _ := scanFolder(dir)
	want := map[string]map[string]string{"tide": {"al": "Alma", "prof": "Dave"}, "tide_de": {"al": "Alicia", "prof": "Bernd"}, "tide_fr": {"al": "Alix", "prof": "Bernard"}}
	if len(vs) != len(want) {
		t.Fatalf("variants %+v", vs)
	}
	for _, v := range vs {
		st, err := readVariant(v)
		if err != nil || !maps.Equal(st.Speakers, want[v.id]) {
			t.Errorf("%s: speakers %q, %v", v.id, st.Speakers, err)
		}
	}
}

// TestDeriveTextSpeakersTwo: two methods that each compare as many of
// the story's tags, though different ones, name nobody.
func TestDeriveTextSpeakersTwo(t *testing.T) {
	var f dextest.File
	eq := f.Method("Ljava/lang/String;", "equals")
	for i, tags := range [][]string{{"al", "prof"}, {"al", "red"}} {
		var code []uint16
		for _, tag := range tags {
			code = append(code, dextest.Join(dextest.ConstString(1, f.Str(tag)), dextest.Invoke(eq, 0, 1))...)
		}
		f.Code("Ltide/Colours;", fmt.Sprint("of", i), append(code, dextest.ReturnVoid()...)...)
	}
	dir := filepath.Join(t.TempDir(), "tide")
	writeFiles(t, dir, map[string]string{"game.zip": zipOf(t, map[string]string{"classes.dex": string(f.Bytes()), "assets/StoryData_en.txt": tideGame})})
	vs, notes := packageVariants(dir)
	if len(vs) != 1 {
		t.Fatalf("variants %+v", vs)
	}
	if st, err := readVariant(vs[0]); err != nil || len(st.Speakers) != 0 {
		t.Errorf("speakers %q, %v", st.Speakers, err)
	}
	var out bytes.Buffer
	checkVariants(dir, vs, notes, true, &out)
	if want := "2 methods of the code compare as many of the story's tags"; !strings.Contains(out.String(), want) {
		t.Errorf("check -v lacks %q:\n%s", want, out.String())
	}
}

// tideGameOther is another story, with no language.
const tideGameOther = `:: Dock
<al>Alma here.</al>
<prof>Prof Dave here.</prof>
<al>Alma again.</al>
<prof>Prof Dave again.</prof>
`

// tideGameFr is the story in French, the doctor's title not starting
// with his tag.
const tideGameFr = `:: StoryTitle
Bassin

:: Start
<al>Allô ? Le docteur est là ? Ici Alix.</al>
<prof>Docteur Bernard ici. Entre, Alix.</prof>
<red>Alerte rouge</red>
[[Hall]]

:: Hall
<al>La salle est rouge et froide.</al>
<prof>Bernard salue. Alix salue aussi.</prof>
<prof>Docteur Bernard s'assoit.</prof>
[[Shed]]

:: Shed
<prof>Bernard ouvre la remise.</prof>
<al>Alix regarde dedans. Bernard rit.</al>
`

const tideGame = `:: StoryTitle
Tide Pool

:: Start
<al>Hello? Is the prof in? It is Alice.</al>
<prof>Prof Bob here. Come in, Alice.</prof>
<red>Red alert</red>
[[Hall]]

:: Hall
<al>The hall is red and cold.</al>
<prof>Bob waves. Alice waves back.</prof>
<prof>Prof Bob sits down.</prof>
[[Shed]]

:: Shed
<prof>Bob opens the shed.</prof>
<al>Alice looks in. Bob laughs.</al>
`

// tideGameDe is the story in German.
const tideGameDe = `:: StoryTitle
Gezeitenbecken

:: Start
<al>Hallo? Ist der Doktor da? Hier ist Alicia.</al>
<prof>Doktor Bernd hier. Komm rein, Alicia.</prof>
<red>Alarmstufe Rot</red>
[[Hall]]

:: Hall
<al>Die Halle ist rot und kalt.</al>
<prof>Bernd winkt. Alicia winkt zurück.</prof>
<prof>Doktor Bernd setzt sich.</prof>
[[Shed]]

:: Shed
<prof>Bernd öffnet den Schuppen.</prof>
<al>Alicia schaut hinein. Bernd lacht.</al>
`

// tideDex is the code: it compares each of the tags, and another, with
// one string, and loads a colour after each, but no name.
func tideDex() string {
	var f dextest.File
	eq := f.Method("Ljava/lang/String;", "equals")
	var code []uint16
	for _, tag := range []string{"al", "prof", "red", "zed"} {
		code = append(code, dextest.Join(dextest.ConstString(1, f.Str(tag)), dextest.Invoke(eq, 0, 1), dextest.ConstString(2, f.Str("#"+tag+"0000")))...)
	}
	f.Code("Ltide/Colours;", "of", append(code, dextest.ReturnVoid()...)...)
	return string(f.Bytes())
}

// TestDeriveTextSpeakers: where the code compares the story's tags but
// names no one, each speaker is named as the story's text names them,
// one it never names, the colour, left out; in another language, by
// the strings written where the English story's names are.
func TestDeriveTextSpeakers(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "tide")
	apk := zipOf(t, map[string]string{"classes.dex": tideDex(), "assets/StoryData_en.txt": tideGame, "assets/StoryData_de.txt": tideGameDe})
	writeFiles(t, dir, map[string]string{"game.zip": apk})
	vs, _ := scanFolder(dir)
	want := map[string]map[string]string{"tide_de": {"al": "Alicia", "prof": "Bernd"}, "tide_en": {"al": "Alice", "prof": "Bob"}}
	if len(vs) != len(want) {
		t.Fatalf("variants %+v", vs)
	}
	for _, v := range vs {
		st, err := readVariant(v)
		if err != nil || !maps.Equal(st.Speakers, want[v.id]) {
			t.Errorf("%s: speakers %q, %v", v.id, st.Speakers, err)
		}
	}
	var out bytes.Buffer
	vs, notes := packageVariants(dir)
	checkVariants(dir, vs, notes, true, &out)
	for _, want := range []string{"derived StorySpeakers: 2 of the 3 tags the code compares that the story has, named as the story's text names",
		"derived StorySpeakers: 2 of the 3 tags the code compares that the story has, named as written where the names its story in another language has are"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("check -v lacks %q:\n%s", want, out.String())
		}
	}
}
