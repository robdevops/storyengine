package main

import (
	"bytes"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/dex/dextest"
	"github.com/robdevops/storyengine/story"
)

// gardenGame is a Twee story with a build stamp in its title, Alice's
// tag, Bob's <<d>> ID, two endings before a shared last line, and a
// passage no path reaches, which leads to a third.
const gardenGame = `:: StoryTitle
Alice at the Gate 240101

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
	apk := zipOf(t, map[string]string{"classes.dex": gardenDex(), "assets/StoryData_en.txt": gardenGame, "assets/strings_en.xml": gardenStrings})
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
// text: its title without its build stamp, its speakers by the code's
// tags and names, but for one with no tag or line, the one it doesn't
// tag who has a waiting line the default, the busy line, a waiting line for each speaker, the one the
// story tags most's for any, the checkpoints the code pairs with
// labels, the endings before a last line, shared or not, the extra
// story the code names, not the passage it leads to, and joined choices. Two busy-long ids that aren't the
// speakers' make nothing, and check -v says so. The same story in a
// folder of its own gets none.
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
	if st := readOnly(t, plain); st.Title != "Alice at the Gate 240101" || st.Speakers != nil || st.Busy != nil {
		t.Errorf("a folder of its own's story: title %q, speakers %q", st.Title, st.Speakers)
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
		"derived StoryTitle: the story's own, without its build stamp; the add-on's, played, differs"} {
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
		if got := said(strs, story.BusyKey, keys, map[string]int{"al": 2}, "StoryBusy", func(string, bool, string, ...any) {}); !slices.Equal(got, want) {
			t.Fatalf("busy %+v", got)
		}
	}
}

// FuzzAppCode: no code, however damaged, makes reading it panic.
func FuzzAppCode(f *testing.F) {
	f.Add([]byte(gardenDex()))
	f.Fuzz(func(t *testing.T, b []byte) { readAppCode([][]byte{b}) })
}
