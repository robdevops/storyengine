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
const format = {}; new Function("return " + process.argv[2]).call(format); eval(process.argv[2].replace("call(this,", "call(format,"));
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

// TestTwineLabels asks for the toolbar in each of its languages: every
// label is in it, or in English when we don't have the language.
func TestTwineLabels(t *testing.T) {
	f := twineFormat(t)
	out, err := exec.Command("node", "-e", `
const format = {}; new Function("return " + process.argv[2]).call(format); const it = format.editorExtensions.twine["^2.4.0-alpha1"].codeMirror;
const all = (locale) => it.toolbar(null, { foregroundColor: "#000", locale }).flatMap((b) => [b, ...(b.items || [])]).map((b) => b.label).filter(Boolean), en = all("en-US");
const same = (l) => all(l).filter((w, i) => w === en[i]).length;
console.log(JSON.stringify([all("de")[0], all("pt-BR")[0], all("zh-CN")[0], all(undefined)[0], en.length, ...["de", "es", "fr", "ja", "ko", "ru", "zh-TW"].map(same)]));`, "--", "x", f.Hydrate).Output()
	if err != nil {
		t.Fatal(err)
	}
	var got []any
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if want := []any{"Nachricht", "Message", "消息", "Message"}; !reflect.DeepEqual(got[:4], want) || got[4].(float64) < 40 {
		t.Errorf("%q", got)
	}
	for i, n := range got[5:] { // (a few words are the same: Video, Chats, Message, Style)
		if n.(float64) > 5 {
			t.Errorf("language %d has %v labels in English", i, n)
		}
	}
}

// TestTwineMistakes colours lines as Twine's editor does: the lines marked as
// mistakes are those that the player finds, too.
func TestTwineMistakes(t *testing.T) {
	f := twineFormat(t)
	lines := []string{"[wait 8s]", "[wiat 8s]", "[Wait 8s]", "[pictre gate.png]", "Alice: [pictre gate.png]", "Alice: [picture gate.png]", "[picture]", "[music rain]", "[music rain.mp3 once]", "[music off]", "[signal lost]",
		"[Alice is away 8s]", "[Alice is offline]", "[esle]", "[ending]", "[photo gate.png]", "[location]", "[chat]", "[ask 3]", "[ask pet Name it]", "[checkpoint Day 2]", "[chekpoint Day 2]", "[profile Alice]", "[profile Alice: Hi]",
		"[Bob is busy]", "Alice: [sound door.mp3]", "Alice: [loudly] Hi", "[set 3]", "[set trust + 1]", "[set key]", "Me: Hi", "you: Hi", "YOU: Hi", "You: Hi", "Alice: Hi", "Hello: there", "// [wiat 8s]", "[[Go|Next]]", "[if]", "[delay 3s]", "[midnight 3s]",
		"[if key]", "[end if]", "[ wait 8s]", "[ wiat 8s ]", "[music Off]", "[music rain.mp3 ONCE]", "[music rain.MP3]", "Me:Hi", "you:Hi", "You:Hi", "Alice:Hi", "[if key]\nAlice: Hi\n[end if ]", "[ if key]\nAlice: Hi\n[ endif\t]",
		"You: [voice hello.mp3]", "You: [video yard.mp4]", "You: [picture gate.gif]", "You: [picture gate.png]", "You: [picture gate.JPG: Look]", "You: [location The gate]", "You: [location]", "You: [wait 8s]", "You: [laughs]", "You: [picture $x]", "You: [wiat 8s]", "You: [sound a.mp3]", "You: [picture gate.png] Hi", "You: [ending Done]", "You: [checkpoint Two]", "You: [set key]", "You: [chat Bob]", "You: [ask pet]", "You: [music rain.mp3]", "You: [profile Alice: Hi]", "You: [wait]", "You: [voice]", "You: [picture]", "Alice: [location]", "Alice: [voice]", "Alice: [wait 8s]", "[ else]", "[ set key]", "[ end if]", "[ ending Done]", "[ chat Bob]", "[ laughs]", "You: [voicemail]", "You: [music]", "You: [ending]", "You: [ask 3]", "You: [set 3]", "You: [else]", "You: [end if]", "You: [if key]", "You: [if]", "You: [profile Alice]", "[ checkpoint Two]", "[ ask pet]", "[ music rain.mp3]", "[ profile Alice: Hi]", "[ group Us: Alice, Bob]", "[ location The gate]", "You: [vioce a.mp3]",
		"[if key]\nAlice: Hi\n[else]\nAlice: No\n[end if]", "<<if $key>>\n[end if]"}
	in, _ := json.Marshal(lines)
	var player, editor []bool
	webChat(t, `console.log(JSON.stringify(JSON.parse(process.argv[2]).map((l) => { const text = ":: Start\n[chat Alice]\nAlice: Hm.\n" + l + "\n[[Next]]\n\n:: Next\n[ending Done]\n"; return CHATS.faults(text, CHATS.stories([{ name: "x.twee", text }]).stories[0].langs[0].make()).length > 0; })));`, &player, string(in))
	out, err := exec.Command("node", "-e", `
const format = {}; new Function("return " + process.argv[2]).call(format); const mode = format.editorExtensions.twine["^2.4.0-alpha1"].codeMirror.mode();
// a line as CodeMirror gives it to a mode
class Line {
  constructor(all, n) { this.all = all; this.n = n; this.string = all[n]; this.pos = 0; }
  sol() { return this.pos === 0; } eol() { return this.pos >= this.string.length; } peek() { return this.string[this.pos]; } next() { return this.string[this.pos++]; } lookAhead(n) { return this.all[this.n + n]; }
  match(re) { const m = this.string.slice(this.pos).match(re); if (!m || m.index) return null; this.pos += m[0].length; return m; } eatWhile(re) { while (!this.eol() && re.test(this.peek())) this.pos++; }
}
console.log(JSON.stringify(JSON.parse(process.argv[3]).map((l) => {
  const all = ("[chat Alice]\nAlice: Hm.\n" + l + "\n[[Next]]").split("\n"), state = mode.startState(); let wrong = false;
  all.forEach((x, n) => { const s = new Line(all, n); while (!s.eol()) { const was = s.pos; if (mode.token(s, state) === "error") wrong = true; if (s.pos === was) throw new Error("stuck in " + x); } });
  return wrong;
})));`, "--", "x", f.Hydrate, string(in)).Output()
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(out, &editor); err != nil {
		t.Fatal(err)
	}
	marked := 0
	for i, l := range lines {
		if player[i] != editor[i] {
			t.Errorf("%q: the player says %v, the editor %v", l, player[i], editor[i])
		} else if editor[i] {
			marked++
		}
	}
	if marked < 15 || marked > len(lines)-15 {
		t.Errorf("%d of %d lines are marked", marked, len(lines))
	}
}

// TestTwineDesk uses the bar under a story that Twine's Test opened: it names
// the passage, starts it again as it was come to, changes a variable where the
// play is, and turns the waits on. A published page has no bar.
func TestTwineDesk(t *testing.T) {
	f := twineFormat(t)
	const it = `<tw-storydata name="The gate" startnode="1" ifid="A1" format="campfire" hidden><tw-passagedata pid="1" name="Start" tags="">[group Neighbours: Alice, Bob]
[set trust to 2]
Alice: Hello.
[[Go on|Yard &quot;old&quot;]]</tw-passagedata><tw-passagedata pid="2" name="Yard &quot;old&quot;" tags="">Bob: Trust is $trust.
[set key]
[[In|End]]</tw-passagedata><tw-passagedata pid="3" name="End" tags="">[set trust + 1]
[if key]
Alice: Open.
[else]
Alice: Shut.
[end if]
[ending Done]</tw-passagedata></tw-storydata>`
	page := []byte(strings.NewReplacer("{{STORY_DATA}}", it, "{{STORY_NAME}}", "The gate").Replace(f.Source))
	var none bool
	webPageOf(t, page, "", `await twineBoot(document.querySelector("tw-storydata")); return ![...document.documentElement.children].some((e) => e.shadowRoot);`, &none)
	if !none {
		t.Error("a published page has the bar")
	}
	var got []string
	webPageOf(t, page, "", `location.hash = "#/stories/x/test"; await twineBoot(document.querySelector("tw-storydata"));
const root = [...document.documentElement.children].find((e) => e.shadowRoot).shadowRoot, $1 = (id) => root.getElementById(id), out = [];
const now = async (how) => { await sleep(30000); out.push(how + ": " + $1("at").textContent + " | " + [...root.querySelectorAll("input")].map(({ type, checked, value, dataset }) => dataset.v + " " + (type === "checkbox" ? checked : value)).join(", ") + " | " + said().join(" / ") + " | " + CS.at); };
const put = async (k, v) => { const i = root.querySelector("[data-v=" + k + "]"); if (i.type === "checkbox") i.checked = v; else i.value = v; i.dispatchEvent(new Event("change", { bubbles: true })); };
$1("show").click(); await now("opened"); csAnswer(0); await now("on");
put("trust", "7"); await now("trust"); $1("anew").click(); await now("anew"); $1("anew").click(); await now("twice");
put("key", false); await now("key"); csAnswer(0); await now("shut");
$1("over").click(); await now("over"); $1("skip").click(); out.push("skip " + CS.S.skip + " " + $1("skip").getAttribute("aria-pressed"));
return out;`, &got)
	want := []string{
		`opened: Start | trust 2, key false | Hello. | Neighbours`,
		`on: Yard "old" | trust 2, key true | Hello. / Me: Go on / Trust is 2. | Neighbours`,
		`trust: Yard "old" | trust 7, key true | Hello. / Me: Go on / Trust is 7. | Neighbours`,
		`anew: Yard "old" | trust 7, key true | Trust is 7. | Neighbours`,
		`twice: Yard "old" | trust 7, key true | Trust is 7. | Neighbours`,
		`key: Yard "old" | trust 7, key false | Trust is 7. | Neighbours`,
		`shut: End | trust 8, key false | Trust is 7. / Me: In / Shut. | Neighbours`,
		`over: Start | trust 2, key false | Hello. | Neighbours`,
		`skip false false`,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}
