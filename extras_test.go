package main

import (
	"bytes"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/signalbot/addon"
)

// porchStory is a story in the folder tests' languages, titled title: a
// choice that ends it, and a bonus block nothing leads to, which starts
// at Night.
func porchStory(title, hello string) string {
	return ":: StoryTitle\n" + title + "\n\n:: Start\n" + hello + "\n" +
		"<<choice [[Wave|Bye]]>> | <<choice [[Leave|Bye]]>>\n\n" +
		":: Bye\nBye from Alice.\n\n" +
		":: Night\nBob is out late.\n<<choice [[Walk on|Far]]>> | <<choice [[Go home|Home]]>>\n\n" +
		":: Far\nBob walks on.\n\n:: Home\nBob is home.\n"
}

// writePorch writes the game porch, in English and German, each add-on
// naming its bonus story in its own language.
func writePorch(t *testing.T, dir string) {
	t.Helper()
	writeFiles(t, filepath.Join(dir, "porch"), map[string]string{
		"Story_en.txt":      porchStory("The Porch", "Alice is on the porch."),
		"Story_de.txt":      porchStory("Die Veranda", "Alice ist auf der Veranda."),
		"Story_en.add.twee": ":: StoryExtras\n[[Bob's Night^Bob has a story too.|Night]]\n",
		"Story_de.add.twee": ":: StoryExtras\n[[Bobs Nacht^Bob hat auch eine Geschichte.|Night]]\n",
	})
}

// TestExtraStories: a story's extra story is a story of its own, listed
// after it with its languages, started by its title at its passage, with
// its own endings; the story's ending offers it, by a button or a
// command, and check reports none of its passages as unreachable.
func TestExtraStories(t *testing.T) {
	r := newRig(t, nil)
	writePorch(t, filepath.Join(r.dir, "stories"))
	r.restart(nil)
	for id, title := range map[string]string{"porch_en": "The Porch", "porch.extra1_en": "Bob's Night", "porch.extra1_de": "Bob's Night"} {
		if st := r.s.stories[id]; st == nil || st.Title != title {
			t.Fatalf("story %s: %+v\n%s", id, st, r.logs)
		}
	}
	if got := words(r.story("list", aliceDM, alice, false)); !strings.Contains(got, "\nThe Porch\nBob's Night\nTest Run\n") {
		t.Fatalf("the list %q", got)
	}
	list := r.listPost(aliceDM, alice)
	if len(list.Buttons) != 3 || list.Buttons[1][0] != (addon.Button{Label: "Bob's Night", Data: "g:porch.extra1_de"}) || len(list.Buttons[1]) != 2 {
		t.Fatalf("the list's buttons %+v", list.Buttons)
	}

	// Started by its title, in German: at its passage, as its own story.
	if got := words(r.story(`"Bob's Night" de`, aliceDM, alice, false)); got != "Starting 📖 Bob's Night\nSend /story stop to stop playing." {
		t.Fatalf("start %q", got)
	}
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) != 1 || !strings.HasPrefix(p[0], "Bob is out late.\n") {
		t.Fatalf("the extra's start %q", p)
	}
	r.pick("2", aliceDM, alice)
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) != 2 || p[0] != "Bob is home." || !strings.HasPrefix(p[1], "— The End —\n1 of 2 endings found.\n/story restart") {
		t.Fatalf("the extra's end %q", p)
	}
	r.s.mu.Lock()
	found := r.s.chats[aliceDM].Found
	r.s.mu.Unlock()
	if !slices.Equal(found["porch.extra1_de"], []string{"Home"}) || found["porch_de"] != nil {
		t.Fatalf("found %v", found)
	}
	if got := words(r.story("restart", aliceDM, alice, false)); got != "🔄 Bob's Night" {
		t.Fatalf("restart %q", got)
	}
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) != 1 || !strings.HasPrefix(p[0], "Bob is out late.\n") {
		t.Fatalf("the extra restarted %q", p)
	}

	// The story's ending offers it: a button, with its line, in German.
	r.story(`"The Porch" de`, aliceDM, alice, true)
	r.clock.advance(time.Minute)
	r.ops()
	r.pick("1", aliceDM, alice)
	r.clock.advance(time.Minute)
	end := endOf(r.ops())
	r.s.mu.Lock()
	run := r.s.chats[aliceDM].Run
	r.s.mu.Unlock()
	press := fmt.Sprintf("x.%d.porch.extra1_de", run)
	if checkButtons(end.Buttons) != "" || !strings.HasSuffix(end.Text, "\nBob hat auch eine Geschichte.") ||
		!slices.Contains(end.Buttons[0], addon.Button{Label: "▶️ Bobs Nacht", Data: press}) {
		t.Fatalf("the ending %q %+v", end.Text, end.Buttons)
	}
	if got := r.press(press, aliceDM, alice); got != "" {
		t.Fatalf("its press %q", got)
	}
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) != 1 || p[0] != "Bob is out late." {
		t.Fatalf("the extra from the ending %q", p)
	}
	// Pressed again, with the extra on, it is out of date: it doesn't
	// stop the play.
	if got := r.press(press, aliceDM, alice); got != "That button is out of date." {
		t.Fatalf("its press again %q", got)
	}
	r.s.mu.Lock()
	on := r.s.chats[aliceDM].Play
	r.s.mu.Unlock()
	if on == nil || on.Run != run+1 {
		t.Fatalf("the play after the press again %+v", on)
	}
	// Without buttons, a command: in a German chat, the English one's
	// with its language; in an English one, the title alone.
	r.story("porch_en", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	r.ops()
	r.pick("1", aliceDM, alice)
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) != 2 || !strings.HasSuffix(p[1], "\nBob has a story too.\n/story \"Bob's Night\" en") {
		t.Fatalf("the ending without buttons %q", p)
	}
	r.s.mu.Lock()
	r.s.chats[aliceDM].Lang = "en"
	cmd := r.s.startCommandLocked(r.s.chats[aliceDM], "porch.extra1_en")
	r.s.mu.Unlock()
	if cmd != `/story "Bob's Night"` {
		t.Errorf("the command in an English chat %q", cmd)
	}

	var out bytes.Buffer
	checkFiles([]string{"-v", filepath.Join(r.dir, "stories", "porch")}, &out)
	if got := out.String(); strings.Contains(got, "no path") || !strings.Contains(got, `Story_de.txt: extra story "Bobs Nacht", from "Night": 2 endings`) ||
		!strings.Contains(got, "Story_en.txt: ok, 7 passages, 1 endings") {
		t.Errorf("check %q", got)
	}
}

// TestExtraEndingButtons: an ending with many checkpoints and an extra
// story keeps to 5 rows of 5 buttons: its rewinds make room.
func TestExtraEndingButtons(t *testing.T) {
	r := newRig(t, nil)
	var b strings.Builder
	b.WriteString(":: StoryCheckpoints\n")
	for day := 1; day < 30; day++ {
		fmt.Fprintf(&b, "[[Day %[1]v|Leg%[1]v]]\n", day)
	}
	b.WriteString(":: StoryExtras\n[[Alice's Morning|Morning]]\n:: Morning\nAlice wakes.\n:: Start\nHi.\n[[Leg0]]\n")
	for leg := range 30 {
		fmt.Fprintf(&b, ":: Leg%v\nOn.\n[[Leg%v]]\n", leg, leg+1)
	}
	b.WriteString(":: Leg30\nBye.\n")
	writeStory(t, filepath.Join(r.dir, "stories"), "many", b.String())
	r.restart(map[string]string{"STORY_SPEED": "0.01"})
	r.story("many", aliceDM, alice, true)
	r.clock.advance(time.Hour)
	end := endOf(r.ops())
	if why := checkButtons(end.Buttons); why != "" {
		t.Fatalf("the bot would refuse the buttons: %s %+v", why, end.Buttons)
	}
	if len(end.Buttons) != 5 || end.Buttons[0][0].Label != "⏪ Day 7" || end.Buttons[4][2].Label != "⏪ Day 29" ||
		end.Buttons[4][4].Data != libraryPress || end.Buttons[4][3] != (addon.Button{Label: "▶️ Alice's Morning", Data: "x.1.many.extra1"}) {
		t.Errorf("the ending %+v", end.Buttons)
	}
}

// TestExtraPlaces: an extra story is known by its link's place in
// StoryExtras: a language that leaves a link out keeps the others'
// places and titles; an extra whose id a story has is left out, the
// story keeping it, and the ending offers only the others, each with its
// own title and line. An extra titled like another story is logged.
func TestExtraPlaces(t *testing.T) {
	r := newRig(t, nil)
	dir := filepath.Join(r.dir, "stories")
	en := porchStory("The Porch", "Alice is on the porch.") + "\n:: Day\nBob wakes.\n"
	de := porchStory("Die Veranda", "Alice ist auf der Veranda.") + "\n:: Tag\nBob wacht auf.\n"
	writeFiles(t, filepath.Join(dir, "porch"), map[string]string{
		"Story_en.txt":      en,
		"Story_de.txt":      de,
		"Story_en.add.twee": ":: StoryExtras\n[[Bob's Night|Night]]\n[[Bob's Day^Bob's day is long.|Day]]\n",
		"Story_de.add.twee": ":: StoryExtras\n[[Bobs Nacht|Nacht]]\n[[Bobs Tag^Bobs Tag ist lang.|Tag]]\n",
	})
	writeStory(t, dir, "lake", ":: Start\nAlice swims.\n\n:: Out\nAlice is out.\n\n"+
		":: Night\nBob sleeps.\n\n:: Day\nBob wakes.\n<<choice [[Out]]>>\n\n:: StoryExtras\n[[Bob's Night|Night]]\n[[Bob's Dawn^Bob's day is long.|Day]]\n")
	writeFiles(t, filepath.Join(dir, "lake.extra1"), map[string]string{"Story.twee": ":: StoryTitle\nOther\n\n:: Start\nBob rows.\n"})
	writeStory(t, dir, "pond", ":: Start\nAlice fishes.\n\n:: Night\nBob fishes.\n\n:: StoryExtras\n[[Test Run|Night]]\n")
	r.restart(nil)
	if logs := r.logs.String(); !strings.Contains(logs, `story pond.extra1: its title, "Test Run", is story test's too`) ||
		strings.Contains(logs, "porch.extra2_de: its title") {
		t.Errorf("logs %s", logs)
	}
	for id, title := range map[string]string{"porch.extra2_de": "Bob's Day", "porch.extra2_en": "Bob's Day", "lake.extra1": "Other", "lake.extra2": "Bob's Dawn"} {
		if st := r.s.stories[id]; st == nil || st.Title != title {
			t.Fatalf("story %s: %+v\n%s", id, st, r.logs)
		}
	}
	if st := r.s.stories["porch.extra1_de"]; st != nil {
		t.Fatalf("an extra from a missing passage %+v", st)
	}
	if got := words(r.story(`"Bob's Day" de`, aliceDM, alice, false)); got != "Starting 📖 Bob's Day\nSend /story stop to stop playing." {
		t.Fatalf("start %q", got)
	}
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) == 0 || p[0] != "Bob wacht auf." {
		t.Fatalf("the extra's start %q", p)
	}

	r.story("lake", aliceDM, alice, true)
	r.clock.advance(time.Minute)
	end := endOf(r.ops())
	r.s.mu.Lock()
	run := r.s.chats[aliceDM].Run
	r.s.mu.Unlock()
	if !strings.HasSuffix(end.Text, "\nBob's day is long.") || strings.Contains(end.Text, "Night") ||
		!slices.Equal(end.Buttons[0], []addon.Button{{Label: "▶️ Bob's Dawn", Data: fmt.Sprintf("x.%d.lake.extra2", run)}, {Label: "📚 Library", Data: libraryPress}}) {
		t.Fatalf("the ending %q %+v", end.Text, end.Buttons)
	}
	r.story("lake", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) != 2 || !strings.HasSuffix(p[1], "\nBob's day is long.\n/story \"Bob's Dawn\"") {
		t.Fatalf("the ending without buttons %q", p)
	}
}

// TestGameEndings: an ending of one of a game's stories opens rewinds,
// past choices and fast mode in all of them, its other languages and its
// extra stories, as an app's one flag does; another game's stays shut.
func TestGameEndings(t *testing.T) {
	r := newRig(t, nil)
	writePorch(t, filepath.Join(r.dir, "stories"))
	r.restart(nil)
	found := func(id string) bool {
		r.s.mu.Lock()
		defer r.s.mu.Unlock()
		return r.s.foundLocked(r.s.chats[aliceDM], id)
	}
	game := []string{"porch_en", "porch_de", "porch.extra1_en", "porch.extra1_de"}
	if found("porch_en") {
		t.Fatal("open before any ending")
	}
	const closed = "Fast mode opens once you've reached an ending."
	r.story(`"Bob's Night" de`, aliceDM, alice, false)
	r.clock.advance(time.Minute)
	r.ops()
	if got := words(r.story("fast", aliceDM, alice, false)); got != closed {
		t.Fatalf("fast before an ending %q", got)
	}
	r.pick("2", aliceDM, alice) // the German extra story's ending
	r.clock.advance(time.Minute)
	r.ops()
	for _, id := range game {
		if !found(id) {
			t.Errorf("%s shut after an ending of the German extra story", id)
		}
	}
	if found("test") {
		t.Error("another game opened")
	}
	// The English story, never played, opens fast mode and rewinds.
	r.story(`"The Porch" en`, aliceDM, alice, false)
	r.clock.advance(time.Minute)
	r.ops()
	if got := words(r.story("fast", aliceDM, alice, false)); !strings.HasPrefix(got, "⏩ Fast mode") {
		t.Fatalf("fast in the English story %q", got)
	}
	if got := words(r.story("rewind", aliceDM, alice, false)); strings.Contains(got, "Rewind opens") {
		t.Fatalf("rewind in the English story %q", got)
	}
	r.story("stop", aliceDM, alice, false)
	r.story("test", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	r.ops()
	if got := words(r.story("rewind", aliceDM, alice, false)); got != "Rewind opens once the story reaches an ending." {
		t.Fatalf("rewind in another game %q", got)
	}
}

// TestLockLines: a rewind, fast mode or a past choice asked for before an
// ending gets storyengine's own line, in every story: settings that once
// worded them, from an add-on, load and are ignored, as any unknown
// setting.
func TestLockLines(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "own", ":: StorySettings\nrewind locked: Bob says: finish first.\nchoice locked: Later, Bob.\nfast locked:   Not   yet, Alice.\n\n"+
		":: Start\nAlice waits.\n<<choice [[Go|Mid]]>> <<choice [[Stay|Mid]]>>\n\n:: Mid\nBob waits.\n<<choice [[On|End]]>> <<choice [[Off|End]]>>\n\n:: End\nBye.\n")
	r.restart(nil)
	r.story("own", aliceDM, alice, true)
	r.clock.advance(time.Minute)
	q := question(r.ops())
	if len(q.Buttons) != 2 || q.Buttons[1][0].Data != "c.1.1.2" {
		t.Fatalf("the first question %+v", q)
	}
	if r.s.stories["own"] == nil {
		t.Fatal("a story with the old lock-line settings didn't load")
	}
	if got := words(r.story("rewind", aliceDM, alice, false)); got != "Rewind opens once the story reaches an ending." {
		t.Errorf("rewind %q", got)
	}
	if got := words(r.story("fast", aliceDM, alice, false)); got != "Fast mode opens once you've reached an ending." {
		t.Errorf("fast %q", got)
	}
	if got := r.press("c.1.1.1", aliceDM, alice); got != "" {
		t.Fatalf("press %q", got)
	}
	r.clock.advance(time.Minute)
	r.ops()
	if got := r.press("c.1.1.2", aliceDM, alice); got != "You can change a past choice once you've reached an ending." {
		t.Errorf("past choice %q", got)
	}
}
