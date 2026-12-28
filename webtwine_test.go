package main

import (
	"encoding/json"
	"os/exec"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/story"
)

// twineFormat is the story format of scripts/twineformat.js, as Twine reads it.
func twineFormat(t *testing.T) (f struct{ Name, Version, Source, Image, Hydrate string }) {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no Node")
	}
	b, err := exec.Command(node, "scripts/twineformat.js", "web/player.html").Output()
	if err != nil {
		t.Fatal(err)
	}
	s, ok := strings.CutPrefix(string(b), "window.storyFormat(")
	if s, ok2 := strings.CutSuffix(s, ");\n"); !ok || !ok2 {
		t.Fatal("not a story format")
	} else if err := json.Unmarshal([]byte(s), &f); err != nil {
		t.Fatal(err)
	}
	return f
}

// twineStory is a story as Twine puts it in a page: it begins at Hall, not at
// Start, and has names and lines that Twee would read as something else.
const twineStory = `<tw-storydata name="The gate" startnode="2" ifid="1B2C3D4E-0000-4000-8000-000000000001" format="campfire" hidden>` +
	`<style role="stylesheet" id="twine-user-stylesheet" type="text/twine-css">.lamp { color: red }</style><script role="script" id="twine-user-script" type="text/twine-javascript"></script>` +
	`<tw-passagedata pid="1" name="Start" tags="">[chat Bob]
Bob: Not here.
[ending Wrong]</tw-passagedata>` +
	`<tw-passagedata pid="2" name="Hall" tags="odd {tag}">[chat Alice]
Alice: 1 &lt; 2 &amp;amp; so on
:: Not a passage
Alice: [picture lamp.png: Look]
[[Go on|Yard [old] {x}]]
[[Wait]]</tw-passagedata>` +
	`<tw-passagedata pid="3" name="Yard [old] {x}" tags="">Alice: Here.
[ending Done: That is all.]</tw-passagedata><tw-passagedata pid="4" name="Wait" tags="">Alice: Hm.
[ending Late]</tw-passagedata></tw-storydata>`

// TestTwineFormat plays a page as Twine publishes it, and as its Play and Test
// open it: from the passage Twine marks, with its style sheet and the names it
// allows. Only a trial tells the author of a slip or a missing picture, and
// only a published page keeps the reader's place.
func TestTwineFormat(t *testing.T) {
	f := twineFormat(t)
	if f.Name != "campfire" || !strings.HasPrefix(f.Image, "data:image/svg+xml,") || strings.Count(f.Source, "{{STORY_DATA}}") != 1 {
		t.Fatalf("%s %.40s", f.Name, f.Image)
	}
	page := []byte(strings.NewReplacer("{{STORY_DATA}}", twineStory, "{{STORY_NAME}}", "The gate").Replace(f.Source))
	want := []any{[]any{"1 < 2 & so on", ":: Not a passage", "Look", "Me: Go on", "Here."}, "Done", ".lamp { color: red }", true}
	for hash, more := range map[string][]any{
		"":                 {false, false, true, 1.0},
		"#/stories/x/play": {true, false, true, 2.0},
		"#/stories/x/test": {true, true, true, 2.0},
	} {
		var got []any
		webPageOf(t, page, `location.hash = "`+hash+`"; window.told = ""; new MutationObserver(() => { for (const t of document.querySelectorAll(".toast")) told += t.textContent; }).observe(document, { subtree: true, childList: true, characterData: true });`, `
await twineBoot(document.querySelector("tw-storydata")); const quick = CS.S.skip; await sleep(20000);
if (CSM.asks[0]) csAnswer(0); for (let i = 0; i < 40 && CS.end === null; i++) await sleep(5000);
return [said(), CS.end && CS.end.title, await (await CSM.blob("skin.css")).text(), document.title === "The gate", told.includes("lamp.png"), quick, !!kept(), CSM.foot.length];`, &got)
		if w := append(append([]any{}, want...), more...); !reflect.DeepEqual(got, w) {
			t.Errorf("%q:\n got %q\nwant %q", hash, got, w)
		}
	}
}

// TestTwineNames checks that both players read a passage's name, as Twine
// writes it in Twee, the same way.
func TestTwineNames(t *testing.T) {
	names := []string{`Yard`, `Yard [a]`, `Yard \[old\] [a]`, `Yard \{x\} {"position":"40,75"}`, `gate\\lamp`, `gate\lamp`, `Yard\ \ `, `Yard\ [a]`, `end\`}
	var text strings.Builder
	for _, n := range names {
		text.WriteString(":: " + n + "\nLamp.\n\\:: Gate\n\n")
	}
	st, err := story.Parse(strings.NewReader(text.String()), "x")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(text.String())
	var got struct {
		Order []string
		Body  string
	}
	webPage(t, "", `const s = parseTwee(`+string(b)+`); return { Order: s.order, Body: s.passages.get("Yard").body };`, &got)
	if !reflect.DeepEqual(got.Order, st.Order) || len(got.Order) < 7 {
		t.Errorf("the page reads %q, the bot %q", got.Order, st.Order)
	}
	if !strings.Contains(got.Body, "\n:: Gate") {
		t.Errorf("%q", got.Body)
	}
}

// TestTwineButtons presses each button of the format's toolbar in a passage
// that Bob spoke in last: the line it writes is one both players know, it is
// from Bob, and the part to write over is selected.
func TestTwineButtons(t *testing.T) {
	f := twineFormat(t)
	script := `
const format = {}; new Function("return " + process.argv[2]).call(format); eval(process.argv[2].replace("call(this)", "call(format)"));
const it = format.editorExtensions.twine["^2.4.0-alpha1"].codeMirror, bar = it.toolbar(null, { foregroundColor: "#000" });
const buttons = bar.flatMap((b) => b.type === "menu" ? b.items.filter((x) => x.type === "button") : [b]);
const press = (id, text, from, to = from) => {
  const doc = { a: from, b: to, text, at: (p) => doc.text.split("\n").slice(0, p.line).reduce((n, l) => n + l.length + 1, 0) + p.ch,
    getCursor: (w) => (w === "from" ? doc.a : doc.b), getLine: (n) => doc.text.split("\n")[n], lastLine: () => doc.text.split("\n").length - 1, getSelection: () => doc.text.slice(doc.at(doc.a), doc.at(doc.b)),
    setCursor(p) { doc.a = doc.b = p; }, setSelection(a, b) { doc.a = a; doc.b = b; }, replaceSelection(s) { doc.text = doc.text.slice(0, doc.at(doc.a)) + s + doc.text.slice(doc.at(doc.b)); } };
  const was = globalThis.setTimeout; globalThis.setTimeout = (g) => g(); it.commands[id]({ getDoc: () => doc, focus() {} }); globalThis.setTimeout = was;
  return { ID: id, Text: doc.text, Picked: doc.getSelection() };
};
const start = "[group Neighbours: Alice, Bob]\nBob: Hello there.";
console.log(JSON.stringify({ Tops: bar.map((b) => b.label), Icons: bar.every((b) => /path d='M/.test(decodeURIComponent(b.icon))), Same: Object.keys(it.commands).length === buttons.length, All: buttons.map((b) => press(b.command, start, { line: 1, ch: 8 })),
  Marked: press("bold", start, { line: 1, ch: 5 }, { line: 1, ch: 10 }).Text, Line: press("strike", start, { line: 1, ch: 0 }, { line: 1, ch: 17 }).Text }));`
	out, err := exec.Command("node", "-e", script, "--", "x", f.Hydrate).Output()
	if err != nil {
		t.Fatal(err)
	}
	type pressed struct{ ID, Text, Picked string }
	var got struct {
		Tops         []string
		Icons, Same  bool
		All          []pressed
		Marked, Line string
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if !got.Icons || !got.Same || len(got.All) < 35 || strings.Join(got.Tops, " ") != "Message Choice Media Wait If Chats Ending Style More" {
		t.Errorf("%v icons %v same %v: %d", got.Tops, got.Icons, got.Same, len(got.All))
	}
	if !strings.HasSuffix(got.Marked, "Bob: **Hello** there.") || !strings.HasSuffix(got.Line, "Bob: ~~Hello there.~~") {
		t.Errorf("%q, %q", got.Marked, got.Line)
	}
	missing := regexp.MustCompile(`media/|media folder|\.(png|mp3|mp4)|but never set`)
	for _, p := range got.All {
		if p.Picked == "" && p.ID != "musicOff" || strings.ContainsAny(p.Text, "@{}") {
			t.Errorf("%s: %q, picked %q", p.ID, p.Text, p.Picked)
		}
		text := ":: Start\n" + p.Text + "\n[[What they answer]]\n\n:: What they answer\nBob: Yes.\n[[Next passage]]\n\n:: Next passage\n[ending Done]\n"
		if p.ID == "ending" {
			text = ":: Start\n" + p.Text + "\n"
		} else if p.ID == "theme" {
			text = ":: Start\nLamp.\n[ending Done]\n\n:: StorySettings\nformat: chat\n" + strings.TrimSpace(strings.SplitN(p.Text, "\n", 3)[2]) + "\n"
		}
		st, err := story.ParseOwn(strings.NewReader(text), "x")
		if err != nil {
			t.Errorf("%s: %v", p.ID, err)
			continue
		}
		for _, s := range story.Check(st) {
			if !missing.MatchString(s) {
				t.Errorf("%s: %s", p.ID, s)
			}
		}
		var web []any
		webChat(t, `console.log(JSON.stringify(CHATS.faults(process.argv[2], null)));`, &web, text)
		if len(web) > 0 {
			t.Errorf("%s: the page says %v", p.ID, web)
		}
	}
}
