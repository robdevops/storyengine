package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// TestWebFaults drops an author's files on the player, whole and cut: what
// it says of a slip in the story, and of a file that is no story.
func TestWebFaults(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	const start = ":: Start\n[chat Alice]\nAlice: Is the gate open?\n"
	read := func(f string) string {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	cases := []struct{ name, text, want string }{
		{"near.twee", start + "[pictrue gate.png]\nBob: Look.\n[ending Dusk]\n", "[pictrue gate.png]  Did you mean [picture …]?"},
		{"slow.twee", start + "[delay 47m]\nAlice: The lamp is lit.\n[ending Dusk]\n", "[delay 47m]  Did you mean [wait …]?"},
		{"sent.twee", start + "Alice: [sound lamp.mp3]\n[found the lamp]\n[ending Dusk]\n", "a sound that someone sends is a [voice …]"},
		{"sfx.twee", start + "[sfx lamp.mp3]\n[ending Dusk]\n", "[sfx lamp.mp3]  Did you mean [sound …]?"},
		{"me.twee", start + "Me: It is.\n[ending Dusk]\n", "Me: It is.  is shown as text. What the reader says starts with “You:”"},
		{"youfile.twee", start + "[set pic to \"me.png\"]\nYou: [picture $pic]\n[ending Dusk]\n", ""},
		{"youleft.twee", start + "You: [Alice left]\n[ending Dusk]\n", "You: [Alice left]  is left out"},
		{"you.twee", start + "You: It is.\nYou: [voice hum.mp3]\n[ending Dusk]\n", "You: [voice hum.mp3]  is left out"},
		{"bare.twee", start + "[wait]\n[ending Dusk]\n", "[wait]  isn't written like [wait 8s]."},
		{"open.twee", start + "[set key]\n[if key]\nAlice: It is.\n[ending Dusk]\n", "An [if …] in the passage “Start” has no [end if]."},
		{"format.twee", ":: StoryData\n{\"format\": \"Harlowe\"}\n\n" + start + "(if: $key is 1)[It opens.]\n[ending Dusk]\n", "written for the story format Harlowe"},
		{"hook.twee", start + "(if: $key is 1)[It opens.]\n[ending Dusk]\n", "Harlowe"},
		{"well.twee", start + "[set key]\n[if key]\nAlice: It is.\n[else]\nAlice: It isn't.\n[end if]\n[Alice is asleep 5m]\n[ending Dusk]\n", ""},
		{"cond.twee", start + "[if trust is > 2]\nAlice: It is.\n[end if]\n[ending Dusk]\n", "[if trust is > 2]  isn't readable: the player takes it as false."},
		{"unlike.twee", start + "[if trust > 2]\nAlice: It is.\n[else if trust <> 3]\nAlice: It was.\n[end if]\n[ending Dusk]\n", "[else if trust <> 3]  isn't readable"},
		{"quote.twee", start + "[if trust isn't 1]\nAlice: It is.\n[end if]\n[ending Dusk]\n", "[if trust isn't 1]  isn't readable"},
		{"set.twee", start + "[set count to 7 lamps]\n[ending Dusk]\n", "[set count to 7 lamps]  isn't readable: the player skips it."},
		{"init.twee", start + "[ending Dusk]\n\n:: StoryInit\n[set trust to 1]\n[set count to 7 lamps]\n", "[set count to 7 lamps]  isn't readable: the player skips it."},
		{"words.twee", start + "[set mood to très joyeux]\n[if mood is\u00a0très joyeux]\nAlice: It is.\n[end if]\n[ending Dusk]\n", ""},
		{"between-floors_en.twee", read("testdata/between-floors/between-floors_en.twee"), ""},
		{"field-notes_en.twee", read("testdata/field-notes/field-notes_en.twee"), ""},
		{"night-garden.json", read("testdata/chat/night-garden.json"), ""},
		{"caps.twee", ":: Start\n[Chat Alice]\nAlice: Is the gate open?\nAlice: Hello?\n", "[Chat Alice]  isn't written like [chat Alice]"},
		{"none.twee", ":: Start\nAlice: Is the gate open?\nBob: It is shut.\n", "No line opens a chat."},
		{"gate.ink", "[chat Alice]\nAlice: Is the gate open?\n-> END\n", "Export to JSON"},
		{"gate.html", "<html><tw-storydata name=\"Gate\"></tw-storydata></html>", "Export As Twee"},
		{"gate.json", `{"inkVersion":21,"root":[["^Alice: Is the gate open?","\n","end",null],null],"listDefs":{}}`, "[chat Alice]"},
	}
	files := [][2]string{}
	for _, c := range cases {
		files = append(files, [2]string{c.name, c.text})
	}
	in, _ := json.Marshal(files)
	script := `const out = [];
for (const [name, text] of ` + string(in) + `) {
  chatStop(); showStart(""); let said = "";
  const press = setInterval(() => { const b = !$("#modalWrap").hidden && $("#modalBtns").firstChild; if (b) { said += $("#modalText").textContent + "\n"; b.click(); } }, 20);
  await handleInput([{ file: new File([text], name), path: name }]); clearInterval(press);
  out.push(said + ($("#start").hidden ? "" : $("#startMsg").textContent));
}
chatStop();
return out;`
	whole, err := os.ReadFile("web/player.html")
	if err != nil {
		t.Fatal(err)
	}
	var got, cut []string
	webPageOf(t, whole, "", script, &got)
	webPageOf(t, ownPlayer(t), "", script, &cut)
	if len(got) != len(cases) || !slices.Equal(got, cut) {
		t.Errorf("the cut page says %q\nthe whole one %q", cut, got)
	}
	for i, c := range cases[:min(len(cases), len(got))] {
		if c.want == "" && got[i] != "" || !strings.Contains(got[i], c.want) || strings.Count(got[i], "•") > 1 && c.name != "format.twee" {
			t.Errorf("%s: says %q, want %q", c.name, got[i], c.want)
		}
	}
}

// TestSiteFaults reads the same faulty files on the site's page in German and
// on the English one, in a browser set to German: what the player says of
// them is in the page's language, there and in the editor's preview.
func TestSiteFaults(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	cmd := exec.Command("node", "scripts/site.js", out)
	cmd.Env = append(os.Environ(), "LIBRARY=https://stories.test")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	// a few words for the test, as the page of a language has them; and English was chosen on the English page
	words := map[string]string{
		"{line}  Did you mean [{word} …]?":    "{line}  Meinst du [{word} …]?",
		"{line}  isn't written like {forms}.": "{line}  schreibt man so: {forms}.",
		"[ask pet Name the hedgehog]":         "[ask tier Nenne den Igel]",
		"… and {n} more":                      "… und {n} mehr",
		"{file}: left out, as it isn't JSON":  "{file}: fehlt, denn es ist kein JSON",
		"{file} is Inky's own file, which only Inky reads. In Inky, use File → Export to JSON, and drop the .json file here.": "{file} liest nur Inky.",
		"The story file has no passages": "Die Datei hat keine Abschnitte",
	}
	b, _ := json.Marshal(words)
	for name, more := range map[string]string{"de/words.js": "Object.assign(WORDS, " + string(b) + ");", "words.js": ""} {
		file := filepath.Join(out, name)
		had, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		before, after, ok := strings.Cut(string(had), "// the top of the site")
		if !ok {
			t.Fatal("words.js isn't as it was")
		}
		if name == "words.js" {
			before += "localStorage.setItem(\"campfires-language\", \"en\");\n"
		}
		if err := os.WriteFile(file, []byte(before+more+"\n// the top of the site"+after), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	const read = `
  const f = (name, text) => ({ file: new File([text], name), path: "gate/" + name, folder: true }), top = ":: Start\n[chat Alice]\nAlice: Hi.\n", end = "[ending Dusk]\n", got = [];
  const told = () => got.push(...($("story").querySelector("li") ? [...$("story").querySelectorAll("li")].map((l) => l.textContent) : [$("story").textContent]));
  await setStory([f("a_en.twee", top + "[pictrue gate.png]\n[ask]\n" + end), f("a_en.twee.fix.fr.json", "{")]); told();
  await setStory([f("a_en.twee", top + "abcdefgh".split("").map((c) => "[pictrue " + c + "]\n").join("") + end)]); got.push([...$("story").querySelectorAll("li")].pop().textContent.split("\n\n").pop());
  await setStory([f("gate.ink", "[chat Alice]")]); told();
  return { got };
`
	const write = `
  const w = await player; try { await w.playStory([{ name: "story_en.twee", blob: new Blob([":: StoryTitle\nGate\n"]) }], { again: true }); } catch (e) { return { got: [e.message] }; }
`
	for _, c := range []struct {
		page, script string
		want         []string
	}{
		{"de/publish", read, []string{"a_en.twee.fix.fr.json: fehlt, denn es ist kein JSON", "[pictrue gate.png]  Meinst du [picture …]?", "[ask]  schreibt man so: [ask tier Nenne den Igel].", "… und 2 mehr", "gate.ink liest nur Inky."}},
		{"publish", read, []string{"a_en.twee.fix.fr.json: left out, as it isn't JSON", "[pictrue gate.png]  Did you mean [picture …]?", "[ask]  isn't written like [ask pet Name the hedgehog].", "… and 2 more",
			"gate.ink is Inky's own file, which only Inky reads. In Inky, use File → Export to JSON, and drop the .json file here."}},
		{"de/write", write, []string{"Die Datei hat keine Abschnitte"}},
		{"write", write, []string{"The story file has no passages"}},
	} {
		var got struct {
			Error string
			Got   []string
		}
		sitePage(t, out, c.page, c.script, &got, "--lang=de", "--accept-lang=de")
		if !reflect.DeepEqual(got.Got, c.want) {
			t.Errorf("%s: %s got %q, want %q", c.page, got.Error, got.Got, c.want)
		}
	}
}
