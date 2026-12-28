package main

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/signalbot/addon"
)

// chatRig is a rig with story garden_en, src, in a folder of its own with
// the media given.
func chatRig(t *testing.T, name, src string, media map[string]string) *rig {
	t.Helper()
	r := newRig(t, nil)
	r.caps = addon.Capability{Video: 1 << 20}
	dir := filepath.Join(r.dir, "stories", "garden")
	writeFiles(t, dir, map[string]string{name: src})
	if media != nil {
		writeFiles(t, filepath.Join(dir, mediaDir), media)
	}
	r.restart(nil)
	return r
}

// playChat moves the rig's clock on by d, letting each file being read
// finish, and is what was posted: each post's text, after what it has
// with it.
func (r *rig) playChat(d time.Duration) (out []string, buttons [][]addon.Button) {
	r.t.Helper()
	for end := r.clock.Now().Add(d); r.clock.Now().Before(end); {
		r.clock.advance(100 * time.Millisecond)
		r.s.clips.reads.Wait()
		r.s.videos.reads.Wait()
		for _, o := range r.ops() {
			if o.Op != "post" {
				continue
			}
			with := ""
			for _, img := range o.Images {
				b, _ := base64.StdEncoding.DecodeString(img.Data)
				with += fmt.Sprintf("<%s %d %v>", img.Name, len(b), img.Sticker)
			}
			if o.Audio != nil {
				with += "<voice>"
			}
			if o.Video != nil {
				with += "<video>"
			}
			out, buttons = append(out, with+o.Text), o.Buttons
		}
	}
	return out, buttons
}

func wantPosts(t *testing.T, what string, got []string, want ...string) {
	t.Helper()
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("%s:\n got %q\nwant %q", what, got, want)
	}
}

const gardenChat = `:: StoryTitle
Garden

:: Start
[chat Alice]
[day Day 2, evening]
Alice: Look at this.
Alice: [picture gate.png]
Alice: [picture gate.png: Our gate.]
Alice: [voice steps.mp3]
Alice: [video fox.mp4: A fox!]
Alice: [location North gate]
[checkpoint Evening]
[wait 25m]
[group Garden keepers: Alice]
[Bob joined]
Bob: Hello, all.
Bob: Who has it?
[[Not me^Not me. I gave it back.|no]]
[[Alice does|she]]

:: no
Bob: Hm.
[Bob left]
[ask pet Name the hedgehog]
Alice: $pet it is.
[ending Named: That was that.]

:: she
Alice: Oh.
[ending Oh]
`

// What readers see of each line, with the files there and without.
func TestChatPosts(t *testing.T) {
	mp3, _ := mp3Of(2 * time.Second)
	r := chatRig(t, "garden_en.twee", gardenChat, map[string]string{"gate.png": pngA,
		"gate_en.png": pngA + "english", "steps.mp3": string(mp3), "fox.mp4": string(madeMP4(2*time.Second, 0, 10))})
	r.story("garden", aliceDM, alice, true)
	r.ops()
	got, _ := r.playChat(5 * time.Minute)
	n := len(pngA)
	wantPosts(t, "the first lines", got, "_[Day 2, evening]_", "**Alice:** Look at this.",
		fmt.Sprintf("<gate.png %d false>**Alice:**", n+7), fmt.Sprintf("<gate.png %d false>**Alice:** Our gate.", n+7),
		"<voice>**Alice:**", "<video>**Alice:** A fox!", "**Alice:** 📍 North gate", "_[Alice is busy]_")
	got, buttons := r.playChat(30 * time.Minute)
	wantPosts(t, "the group", got, "_[Bob joined]_", "[Garden keepers] **Bob:** Hello, all.", "[Garden keepers] **Bob:** Who has it?")
	if len(buttons) != 2 {
		t.Fatalf("buttons %v", buttons)
	}
	if why := r.story("rewind", aliceDM, alice, true); !strings.Contains(words(why), noBackText) {
		t.Errorf("a rewind while it plays: %q", words(why))
	}
	r.press(buttons[0][0].Data, aliceDM, alice)
	got, _ = r.playChat(time.Minute)
	wantPosts(t, "the choice taken, its longer words posted", got, "**You**: Not me. I gave it back.", "[Garden keepers] **Bob:** Hm.", "_[Bob left]_",
		"Name the hedgehog …\n_[Type your answer.]_")
	if why := r.press(buttons[1][0].Data, aliceDM, alice); !strings.Contains(why, "That choice has passed.") {
		t.Errorf("a past choice: %q", why)
	}
}

func TestChatPostsWithoutFiles(t *testing.T) {
	r := chatRig(t, "garden_en.twee", gardenChat, map[string]string{"gate.png": "no picture", "steps.mp3": strings.Repeat("x", maxClip+1),
		"fox.mp4": "none"})
	r.story("garden", aliceDM, alice, true)
	r.ops()
	got, _ := r.playChat(5 * time.Minute)
	wantPosts(t, "without", got, "_[Day 2, evening]_", "**Alice:** Look at this.",
		"**Alice:** [picture]", "**Alice:** Our gate.", "**Alice:** [voice message]", "**Alice:** A fox!", "**Alice:** 📍 North gate",
		"_[Alice is busy]_")
	for _, want := range []string{"isn't a PNG or JPEG file", "isn't in the story's media folder", "it is over 2 MB", "a video isn't an MP4"} {
		if !strings.Contains(r.logs.String(), want) {
			t.Errorf("no %q in the log\n%s", want, r.logs)
		}
	}
}

// A choice typed in the reader's own words stands for itself, unless the
// story has a longer line for it.
func TestChatTyped(t *testing.T) {
	for typed, want := range map[string][]string{
		"alice does": {"[Garden keepers] **Alice:** Oh.", "— The End: Oh —\n1 of 2 endings found.\n/story restart to play again.\n/story fast for fast mode."},
		"not me!":    {"**You**: Not me. I gave it back.", "[Garden keepers] **Bob:** Hm.", "_[Bob left]_", "Name the hedgehog …\n_[Type your answer.]_"},
	} {
		r := chatRig(t, "garden_en.twee", strings.Replace(gardenChat, "[checkpoint Evening]\n", "", 1), nil)
		r.story("garden", aliceDM, alice, false)
		r.playChat(35 * time.Minute)
		r.reply(typed, aliceDM, alice)
		got, _ := r.playChat(time.Minute)
		wantPosts(t, typed, got, want...)
	}
}

// A file's name can't reach out of the story's media folder.
func TestOwnMediaStaysInside(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"secret.png": pngA})
	writeFiles(t, filepath.Join(dir, mediaDir), map[string]string{"in.png": pngA})
	writeFiles(t, filepath.Join(dir, mediaDir, "sub"), map[string]string{"deep.png": pngA})
	if err := os.Symlink(filepath.Join(dir, "secret.png"), filepath.Join(dir, mediaDir, "link.png")); err != nil {
		t.Fatal(err)
	}
	m := ownMedia{dir: dir, lang: "de"}
	for name, ok := range map[string]bool{"in.png": true, "sub/deep.png": true, "../secret.png": false, "sub/../../secret.png": false,
		filepath.Join(dir, "secret.png"): false, "link.png": false, "": false, ".": false, "sub": false, `..\secret.png`: false, "none.png": false} {
		if _, err := m.picture(name); (err == nil) != ok {
			t.Errorf("%q: %v", name, err)
		}
	}
}

// Played on after a restart, in a wait, in a group and at an [ask]; then
// the ending, and back to a checkpoint from it, from Twee and from ink.
func TestChatRestarts(t *testing.T) {
	for _, file := range []string{"night-garden.twee", "night-garden.json"} {
		r := chatRig(t, "garden_en"+filepath.Ext(file), exampleFile(t, file), nil)
		r.story("night garden", aliceDM, alice, true)
		r.ops()
		again := func() { r.restart(nil) }
		var all []string
		answer := func(d time.Duration) (string, []addon.Button) {
			var last string
			var first []addon.Button
			for end := r.clock.Now().Add(d); r.clock.Now().Before(end); {
				got, buttons := r.playChat(20 * time.Second)
				all = append(all, got...)
				again()
				if len(got) > 0 && len(buttons) > 0 {
					return got[len(got)-1], buttons[0]
				}
				if p := r.playOf(aliceDM); p != nil && p.Input != nil && p.Open {
					return p.Input.Var, nil
				}
				if p := r.playOf(aliceDM); p == nil {
					return "", nil
				}
			}
			t.Fatalf("%s: no question in %v: %q", file, d, all)
			return last, first
		}
		for range 10 {
			q, buttons := answer(4 * time.Hour)
			if strings.Contains(q, "The End") {
				all = append(all, "end")
				break
			}
			if q == "pet" {
				r.reply("Prickle", aliceDM, alice)
				continue
			}
			if buttons == nil {
				break
			}
			r.press(buttons[0].Data, aliceDM, alice)
		}
		text := strings.Join(all, "\n")
		if !strings.Contains(text, "The End: The new tenant") || !strings.Contains(text, "1 of 4 endings found") {
			t.Fatalf("%s: %q", file, all)
		}
		if !strings.Contains(text, "Prickle moves in behind the tomato plants.") || !strings.Contains(text, "[Garden keepers] **Alice:** ") {
			t.Errorf("%s: %q", file, all)
		}
		if res := words(r.story("restart", aliceDM, alice, true)); !strings.Contains(res, "🔄 Night Garden") {
			t.Errorf("%s: again from the ending: %q", file, res)
		}
	}
}

// An ending whose title has a variable in it is posted with its title, and
// counted as found, beside those with none.
func TestChatEndingWithVariable(t *testing.T) {
	for more, want := range map[string]string{"": "1 of 1", "\n:: Two\n[ending Dusk: Late.]\n": "1 of 2"} {
		r := chatRig(t, "garden_en.twee", ":: Start\n[chat Alice]\n[set nm to \"Bob\"]\nAlice: Late.\n[ending Goodbye $nm: See you.]\n"+more, nil)
		r.story("garden", aliceDM, alice, false)
		r.ops()
		got, _ := r.playChat(time.Minute)
		if last := got[len(got)-1]; !strings.HasPrefix(last, "— The End: Goodbye Bob —\n"+want+" endings found.") {
			t.Errorf("the ending, want %s: %q", want, got)
		}
	}
}

// An ending offers the checkpoints passed, and the start; going back to
// one plays on from it.
func TestChatBack(t *testing.T) {
	src := strings.Replace(gardenChat, "[ask pet Name the hedgehog]\nAlice: $pet it is.\n", "", 1)
	r := chatRig(t, "garden_en.twee", src, nil)
	r.story("garden", aliceDM, alice, true)
	_, buttons := r.playChat(35 * time.Minute)
	r.press(buttons[1][0].Data, aliceDM, alice)
	got, buttons := r.playChat(time.Minute)
	if len(got) != 2 || !strings.Contains(got[1], "The End: Oh") || len(buttons) != 1 || len(buttons[0]) != 4 ||
		buttons[0][0].Label != "🔄 Start again" || !strings.Contains(buttons[0][2].Label, "Evening") {
		t.Fatalf("%q, buttons %v", got, buttons)
	}
	r.restart(nil)
	if why := r.press(buttons[0][2].Data, aliceDM, alice); why != "" {
		t.Fatalf("back: %q", why)
	}
	got, _ = r.playChat(30 * time.Second)
	wantPosts(t, "from the checkpoint", got, "_[Alice is busy]_")
	if why := r.press(buttons[0][0].Data, aliceDM, alice); why == "" {
		t.Error("an old ending's button works in a play")
	}
}

// A chat story's question left unanswered is reminded of by who asked it,
// in a private chat or a group, in the story's language, at the times any
// story's is, or the story's own; not with "reminders: off".
func TestChatReminders(t *testing.T) {
	day := []time.Duration{time.Hour, 23 * time.Hour}
	for _, c := range []struct {
		name, file, set, chat, want string
		at                          []time.Duration
	}{
		{"private", "garden_en.twee", "", "[chat Alice]", "_[Alice is waiting for you]_", day},
		{"group", "garden_en.twee", "", "[group Team: Bob, Alice]", "_[Alice is waiting for you]_", day},
		{"no language in the name", "garden.twee", "", "[chat Alice]", "_[Alice is waiting for you]_", day},
		{"German", "garden_de.twee", "", "[chat Alice]", "_[Alice wartet auf dich]_", day},
		{"a day is the bot's window", "garden_en.twee", "reminders: 1h, 24h", "[chat Alice]", "_[Alice is waiting for you]_", day},
		{"its own times", "garden_en.twee", "reminders: 6h, 20m,45m", "[chat Alice]", "_[Alice is waiting for you]_", []time.Duration{20 * time.Minute, 45 * time.Minute, 6 * time.Hour}},
		{"past the window", "garden_en.twee", "reminders: 2h, 3d", "[chat Alice]", "_[Alice is waiting for you]_", []time.Duration{2 * time.Hour}},
		{"no lengths", "garden_en.twee", "reminders: 1h, soon", "[chat Alice]", "_[Alice is waiting for you]_", day},
		{"off", "garden_en.twee", "reminders: off", "[chat Alice]", "", nil},
	} {
		r := chatRig(t, c.file, ":: StoryTitle\nGarden\n\n:: StorySettings\n"+c.set+"\n\n:: Start\n"+c.chat+"\nAlice: Well?\n[[Yes|Two]]\n[[No|Two]]\n\n:: Two\n[ending Done]\n", nil)
		r.story("garden", aliceDM, alice, true)
		r.clock.advance(time.Minute)
		r.ops()
		q := r.askedAt(aliceDM)
		for _, d := range c.at {
			got, _ := r.until(q.Add(d - time.Second))
			wantPosts(t, fmt.Sprint(c.name, ", before ", d), got)
			got, _ = r.until(q.Add(d))
			wantPosts(t, fmt.Sprint(c.name, ", at ", d), got, c.want)
		}
		got, _ := r.until(q.Add(100 * time.Hour))
		wantPosts(t, c.name+", after the last", got)
	}
}

// A profile line says that it has changed, but not before its person
// first writes, and takes no time, from Twee and from ink.
func TestChatProfileUpdated(t *testing.T) {
	for name, src := range map[string]string{
		"garden_en.twee": ":: StoryTitle\nGarden\n\n:: Start\n[chat Alice]\n[profile Alice alice.png: Up late.]\nAlice: Hi.\n[profile Alice:]\nAlice: Bye.\n[[Ready|Two]]\n[[Off|Two]]\n\n:: Two\n[ending Done]\n",
		"garden_en.json": `{"inkVersion":21,"root":[["#","^title: Garden","/#","^[chat Alice]","\n","^[profile Alice alice.png: Up late.]","\n","^Alice: Hi.","\n","^[profile Alice:]","\n","^Alice: Bye.","\n",` +
			`"ev","str","^Ready","/str","/ev",{"*":"0.c-0","flg":20},{"c-0":["\n","^[ending Done]","\n","end",{"#f":5}]}],"done",{"#f":1}],"listDefs":{}}`,
	} {
		r := chatRig(t, name, src, nil)
		r.story("garden", aliceDM, alice, true)
		r.ops()
		got, _ := r.playChat(time.Minute)
		wantPosts(t, name, got, "**Alice:** Hi.", "_[Alice has updated their profile]_", "**Alice:** Bye.")
	}
}

// Choices that are pictures are posted before their buttons, from Twee
// and from ink.
func TestChatPictureButtons(t *testing.T) {
	twee := ":: StoryTitle\nGarden\n\n:: Start\n[chat Alice]\nAlice: Which?\n" +
		"[[picture gate.png|Gate]]\n[[picture shed.png: Our shed|Out]]\n[[None|Out]]\n\n:: Gate\nAlice: Gate.\n[ending Done]\n\n:: Out\n[ending Out]\n"
	inkJSON := `{"inkVersion":21,"root":[["#","^title: Garden","/#","^[chat Alice]","\n","^Alice: Which?","\n",` +
		`"ev","str","^picture gate.png","/str","/ev",{"*":"0.c-0","flg":20},"ev","str","^picture shed.png: Our shed","/str","/ev",{"*":"0.c-1","flg":20},` +
		`"ev","str","^None","/str","/ev",{"*":"0.c-2","flg":20},` +
		`{"c-0":["\n","^Alice: Gate.","\n","^[ending Done]","\n","end",{"#f":5}],"c-1":["\n","^[ending Out]","\n","end",{"#f":5}],"c-2":["\n","^[ending Out]","\n","end",{"#f":5}]}],"done",{"#f":1}],"listDefs":{}}`
	pic := fmt.Sprintf("%d false>", len(pngA))
	for name, src := range map[string]string{"garden_en.twee": twee, "garden_en.json": inkJSON} {
		r := chatRig(t, name, src, map[string]string{"gate.png": pngA, "shed.png": pngA})
		if res := words(r.story("garden", aliceDM, alice, true)); !strings.Contains(res, "Garden") {
			t.Fatalf("%s: %q", name, res)
		}
		got, buttons := r.playChat(time.Minute)
		wantPosts(t, name, got, "**Alice:** Which?", "<gate.png "+pic+"📷", "<shed.png "+pic+"📷 Our shed")
		if len(buttons) != 3 || buttons[0][0].Label != "📷" || buttons[1][0].Label != "📷 Our shed" || buttons[2][0].Label != "None" {
			t.Fatalf("%s: buttons %v", name, buttons)
		}
		r.press(buttons[0][0].Data, aliceDM, alice)
		if got, _ = r.playChat(time.Minute); len(got) == 0 || strings.Contains(strings.Join(got, "\n"), "gate.png") || !strings.Contains(strings.Join(got, "\n"), "**Alice:** Gate.") {
			t.Errorf("%s: after: %q", name, got)
		}
	}
}
