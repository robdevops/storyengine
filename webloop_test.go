package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/story"
)

// Stories that go round in circles: loop is the infinite loop both players
// name, "" for none, rows how many lines a play shows before it stops, 0
// where that isn't counted, and ending whether one can be got to.
var loopChats = []struct {
	name, body, loop string
	rows             int
	ending           bool
}{
	{"two", "Alice: One\n[[Shed]]\n\n:: Shed\nBob: Two\n[[Start]]", "Start → Shed → Start", 2, false},
	{"later", "Alice: One\n[[Shed]]\n\n:: Shed\nBob: Two\n[[Yard]]\n\n:: Yard\nBob: Three\n[[Shed]]", "Shed → Yard → Shed", 3, false},
	{"itself", "Alice: One\n[[Start]]", "Start → Start", 1, false},
	{"silent", "Alice: One\n[[Shed]]\n\n:: Shed\n[[Yard]]\n\n:: Yard\n[[Shed]]", "Shed → Yard → Shed", 1, false},
	{"counting", "[set n + 1]\nAlice: $n\n[[Shed]]\n\n:: Shed\nBob: Two\n[[Start]]", "Start → Shed → Start", 2, false},
	{"wait", "Alice: One\n[wait 1h]\n[[Shed]]\n\n:: Shed\nBob: Two\n[[Start]]", "Start → Shed → Start", 0, false},
	{"delay", "Alice: One\n[[delay 3h20m|Shed]]\n\n:: Shed\nBob: Hm\n[[Start]]", "Start → Shed → Start", 0, false},
	{"mark", "Alice: One\n[checkpoint Gate]\nAlice: Two\n[[Start]]", "Start → Start", 2, false},
	{"button", "Alice: One\n[[Shed]]\n\n:: Shed\nBob: Two\n[[Back|Start]]", "", 0, false},
	{"you", "Alice: One\n[[Shed]]\n\n:: Shed\nBob: Two\nYou: Hm\n[[Start]]", "", 0, false},
	{"ask", "Alice: One\n[[Shed]]\n\n:: Shed\n[ask pet A pet?]\n[[Start]]", "", 0, false},
	{"never", "Alice: One\n[[Shed]]\n\n:: Shed\n[if key]\n[ending A]\n[end if]\n[[Start]]", "", 1, true},
	{"once", "Alice: One\n[[Shed]]\n\n:: Shed\n[if key]\n[ending A]\n[end if]\n[set key]\n[[Start]]", "", 0, true},
	{"thrice", "Alice: One\n[if visited(\"Start\") is 3]\n[ending A]\n[end if]\n[[Shed]]\n\n:: Shed\nBob: Two\n[[Start]]", "", 0, true},
	{"count", "[set n + 1]\nAlice: $n\n[if n is 40]\n[ending A]\n[end if]\n[[Start]]", "", 0, true},
	{"out", "Alice: One\n[[Shed]]\n[[Yard]]\n\n:: Shed\nBob: Two\n[[Start]]\n\n:: Yard\n[ending A]", "", 0, true},
	{"apart", "Alice: One\n\n:: Yard\n[ending A]", "", 1, false},
	{"word", "Alice: One\n[[Shed]]\n\n:: Shed\nBob: Two\n[[Delay the launch|Start]]\n[[Go|Yard]]\n\n:: Yard\n[ending A]", "", 0, true},
	{"pause", "Alice: One\n[[delay 7m47s]]\nAlice: Two\n[[Start]]", "Start → Start", 0, false},
	{"arrow", "Alice: One\n[[Go->Yard]]\n\n:: Yard\n[ending The [real] end]", "", 0, true},
	{"either", "Alice: One\n[[either(\"Yard\", \"Yard\")]]\n\n:: Yard\n[ending A]", "", 0, true},
	{"shown", "Alice: One\n<<display \"Yard\">>\n\n:: Yard\n[ending A]", "", 0, true},
	{"spaced", "Alice: One\nYou : hi\n[[Start]]", "", 0, false},
	{"over", "Alice: One\n[[Shed]]\n\n:: Shed\nThe end\n[[Start]]\n\n:: StoryEndMarker\nThe end", "", 0, true},
	{"capital", "Alice: One\n[if Visited(\"Start\") is 3]\n[ending A]\n[end if]\n[[Start]]", "", 3, true},
	{"note", "Alice: One\n// [ending A]\n[[Shed]]\n\n:: Shed\nBob: Two\n// [[Yard]]\n[[Start]]\n\n:: Yard\n[ending A]", "Start → Shed → Start", 2, false},
}

func TestChatLoops(t *testing.T) {
	dir, named := t.TempDir(), regexp.MustCompile(`(?i)infinite loop.*?: ((?:[^ ]+ → )+[^ .]+)`)
	twees := make([]string, len(loopChats))
	for i, c := range loopChats {
		twees[i] = ":: Start\n[chat Alice]\n[group Team: Alice, Bob]\n" + c.body + "\n"
		if err := os.WriteFile(filepath.Join(dir, c.name+".twee"), []byte(twees[i]), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	sameChats(t, dir, 1)
	var web []struct {
		Slips, Stops []string
		Said         int
	}
	webChat(t, `
console.log(JSON.stringify(process.argv.slice(2).map((text) => {
  const S = CHATS.stories([{ name: "a.twee", text }]).stories[0].langs[0].make(), st = S.start(0, {}); let Said = 0;
  for (let n = 0, t = S.play(st, {}); n < 5; n++) { Said += t.events.filter((e) => e.k === "say").length; if (!t.on) break; t = S.play(st, { g: 1 }); }
  return { Slips: CHATS.faults(text, S), Stops: CHATS.stops(S), Said };
})));`, &web, twees...)
	loop := func(l []string) (out string) {
		for _, s := range l {
			if m := named.FindStringSubmatch(s); m != nil {
				out += m[1]
			}
		}
		return out
	}
	for i, c := range loopChats {
		st, err := story.ParseOwn(strings.NewReader(twees[i]), "x")
		if err != nil {
			t.Fatal(err)
		}
		if got := loop(story.Check(st)); got != c.loop {
			t.Errorf("%s: check names %q, want %q", c.name, got, c.loop)
		}
		if a, b := loop(web[i].Slips), loop(web[i].Stops); a != c.loop || b != c.loop {
			t.Errorf("%s: the web player names %q and %q, want %q", c.name, a, b, c.loop)
		}
		if no := slices.ContainsFunc(web[i].Stops, func(s string) bool { return strings.Contains(s, "No ending") }); no == c.ending {
			t.Errorf("%s: %q", c.name, fmt.Sprint(web[i].Stops))
		}
		if c.rows > 0 && web[i].Said != c.rows {
			t.Errorf("%s: %d lines said, want %d", c.name, web[i].Said, c.rows)
		}
	}
}

// TestWriteLoops checks that the editor finds the same infinite loops and
// missing endings as the players, plays and publishes none of them, and the
// publish page neither; that its play button brings the preview back and
// plays from the start; and that a click on a line names its passages, a
// name goes to its passage, and twice on a line opens both.
func TestWriteLoops(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	cmd := exec.Command("node", "scripts/site.js", out)
	cmd.Env = append(os.Environ(), "LIBRARY=https://stories.test")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	var list []string
	for _, c := range loopChats {
		list = append(list, fmt.Sprintf("%q", ":: Start\n[chat Alice]\n"+c.body+"\n"))
	}
	script := `
  localStorage.setItem("campfires-window", "");
  const until = async (f) => { for (let n = 0; !await f(); n++) { if (n > 350) throw new Error("waited for " + f); await new Promise((r) => setTimeout(r, 20)); } }, rest = (n) => new Promise((r) => setTimeout(r, n));
  await until(() => run.at); const got = { Loops: [], Ends: [], Cards: [], Did: [] }, did = (...l) => got.Did.push(...l);
  for (const text of [` + strings.Join(list, ", ") + `]) {
    await bring(new File([text], "a.twee")); const l = halts().map((x) => x[0]);
    got.Loops.push(l.filter((x) => /^Infinite/.test(x)).map((x) => x.match(/: (.*?)\./)[1]).join(" ")); got.Ends.push(!l.some((x) => /^No ending/.test(x)));
    got.Cards.push([...faults()].filter(([, f]) => f[0] === "Infinite loop").length);
  }
  for (const text of [":: Start\nHello\n[[On|Shed]]\n\n:: Shed\nBye\n[[Back|Start]]\n", ":: Start\nHello\n[[Shed]]\n\n:: Shed\nBye\ngameover\n[[Start]]\n", ":: Start\nHello\n"]) { await bring(new File([text], "a.twee")); did(halts().length); } // (plain ones)
  await bring(new File([":: Start {\"position\":\"100,100\"}\n[chat Alice]\nAlice: One\n[[Shed]]\n\n:: Shed {\"position\":\"600,100\"}\nBob: Two\n[[Start]]\n"], "a.twee")); await until(() => !$("sorry").hidden); did($("sorry").textContent);
  $("bStory").click(); $("menu").querySelector("[data-t=pub]").click(); await until(() => !$("side").hidden); did(!$("side").hidden && $("side").querySelectorAll("[data-to]").length, !!document.querySelector("dialog[open]")); $("close").click(); await rest(600);
  HTMLElement.prototype.setPointerCapture = () => {}; const now2 = () => [...sel].map((n) => by(n).title).join(), press = (n) => { const l = $("linehits").children[n], q = l.getPointAtLength(l.getTotalLength() / 2), m = l.getScreenCTM(), at = { bubbles: true, button: 0, pointerId: 1, clientX: q.x * m.a + m.e, clientY: q.y * m.d + m.f + 4 }; const on = document.elementFromPoint(at.clientX, at.clientY); on.dispatchEvent(new PointerEvent("pointerdown", at)); map.dispatchEvent(new PointerEvent("pointerup", at)); };
  press(0); did($("lineBar").textContent); await rest(600); press(1); did($("lineBar").textContent, document.querySelectorAll("#lines .hot").length); await rest(600);
  const x = view.x, names = () => [...$("lineBar").querySelectorAll("[data-go]")].map((b) => b.textContent + b.getAttribute("aria-pressed")).join(), lit = () => [...document.querySelectorAll(".card")].filter((c) => sel.has(+c.dataset.id)).length + " " + now2(); $("lineBar").querySelector("button").click(); await until(() => view.x !== x); did(names(), lit()); [...$("lineBar").querySelectorAll("[data-go]")].at(-1).click(); did(names(), lit()); sel = new Set([way[0]]); draw(); did(names(), !way); await rest(600); press(0); press(lines.findIndex((l) => l[0].id === way[0] && l[0x01].id === way[1])); /* (a selected line is drawn last) */ await until(() => wins.length === 2); did(wins.map((w) => by(w.id).title).join(" "), $("at").textContent);
  for (const w of [...wins]) shut(w.id); step(); named("Shed").text = "Bob: Two\n[ending The end]"; draw(); paned(false); did(playing(), halts().length); $("bPlay").click(); did(playing()); await until(() => $("sorry").hidden && /One/.test($("frame").contentWindow.document.querySelector("#csMsgs")?.textContent)); did("One");
  return got;
`
	var got struct {
		Loops []string
		Ends  []bool
		Cards []int
		Did   []any
		Error string
	}
	sitePage(t, out, "write", script, &got, "--window-size=1500,900")
	if got.Error != "" {
		t.Fatal(got.Error)
	}
	for i, c := range loopChats {
		cards := max(0, strings.Count(c.loop, "→"))
		if got.Loops[i] != c.loop || got.Ends[i] != c.ending || got.Cards[i] != cards {
			t.Errorf("%s: the editor names %q (an ending: %v, on %d cards), want %q (%v, %d)", c.name, got.Loops[i], got.Ends[i], got.Cards[i], c.loop, c.ending, cards)
		}
	}
	if want := []any{2.0, 0.0, 0.0, "Infinite loop: Start → Shed → Start. No choice, question, ending or [if …] leads out of it.", 3.0, false, "Start → Shed", "Start → Shed", 1.0, "Starttrue,Shedfalse", "1 Start", "Startfalse,Shedtrue", "1 Shed", "", true, "Shed Start", "Start", false, 0.0, true, "One"}; !reflect.DeepEqual(got.Did, want) {
		t.Errorf("got %q\nwant %q", got.Did, want)
	}
	var kept []any
	sitePage(t, out, "publish", `
  const got = [], put = async (text) => { await setStory([{ file: new File([text], "a.twee"), path: "a.twee" }]); got.push(!!now.story, $("story").textContent.replace(/\s+/g, " ").includes("be published yet")); };
  await put(":: Start\n[chat Alice]\nAlice: One\n[[Shed]]\n\n:: Shed\nBob: Two\n[[Start]]\n"); await put(":: Start\n[chat Alice]\nAlice: One\n[ending The end]\n"); await put(":: Start\n[chat Alice]\nAlice: One\n");
  return got;
`, &kept)
	if want := []any{false, true, true, false, false, true}; !reflect.DeepEqual(kept, want) {
		t.Errorf("the publish page: got %v, want %v", kept, want)
	}
}
