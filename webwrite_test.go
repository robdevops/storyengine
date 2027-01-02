package main

import (
	"encoding/base64"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// TestWritePage writes a story in the site's editor: it is kept in the
// browser, read back the same, and plays alike in the preview, the web player
// and storyengine.
func TestWritePage(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	cmd := exec.Command("node", "scripts/site.js", out)
	cmd.Env = append(os.Environ(), "LIBRARY=https://stories.test")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	const script = `
  const until = async (f) => { for (let n = 0; !await f(); n++) { if (n > 400) throw new Error("waited for " + f + " " + $("sorry").textContent + $("toast").textContent + $("state").textContent); await new Promise((r) => setTimeout(r, 20)); } };
  await until(() => run.at); const got = [D.title, stored];
  // a first change keeps the example, with its picture
  step(); by(start).text += "\nAlice: Over here."; draw(); replay(); await until(() => stored && !rec.sum.includes("NOT")); got.push((await shelf.list()).length, (await shelf.files(rec.id)).size);
  // a story of one's own
  await load(...blank(), true); got.push(stored, P.length); const p = by(start);
  step(); D.title = "The gate"; p.text = "[chat Alice]\nAlice: Is the gate open?\n[[It is|Open]]\n[[It isn't|Shut]]"; remake(p); named("Open").text = "[set seen to true]\nAlice: Then come in.\n[[Shut]]"; Object.assign(named("Shut"), { x: 510, y: 340, size: "Wide", colour: COLOURS[2] });
  named("Shut").text = "[if seen]\nAlice: Close it behind you.\n[else]\nAlice: Good.\n[end if]\n[ending The gate: It is shut.]"; portrait("Alice", await keepFile("alice.png", media.get("alice.png") || new Blob(["x"]))); draw(); show(true); await until(() => run.at === start);
  got.push(p.text.split("\n")[1], Object.keys(slips(p)).length);
  await save(); const text = whole(), again = twee.read((await shelf.get(rec.id)).text), shut = again.passages.find((q) => q.title === "Shut"); got.push(rec.file, again.title, again.start, shut.meta.position, shut.meta.size, shut.meta.colour === COLOURS[2], /^[0-9A-F-]{36}$/.test(again.data.ifid));
  lay(text); got.push(whole() === text);
  // from a passage in the middle, in the chat that is open there, with a variable set by hand
  await load(rec, media); from(named("Shut")); await until(() => run.at === named("Shut").id && run.who); got.push(run.who); force("seen", true); const said = () => $("frame").contentWindow.document.querySelector("#csMsgs").textContent; await until(() => said().includes("Close it behind you.")); got.push(said().includes("Good."));
  // the project as a zip, and back
  const zip = await packed((await shelf.folder({ ...rec, text }, media)).map((f) => ({ ...f, name: "gate/" + f.name }))), [r, m] = await takeZip(new File([zip], "gate.zip")); got.push(r.text === text, [...m.keys()].join());
  // a theme setting, and taken back
  setTo("skin", "neon"); setTo("light mine", "ff0000"); setTo("skin", "paper"); got.push(passageOf("StorySettings").text); await clearTheme(); got.push(!passageOf("StorySettings"));
  got.push(Object.values(slips(p, "[pictur a.png]\n[picture none.png]\n[wait soon]\nAlice: Hello.\n[Alice waves]")).length);
  // a published story, opened again with its author's key, and once more: the one that is here already
  const real = window.fetch, out = async () => { const was = rec.id; await login("Alice"); await stories(); await until(() => $("outCopy")); (document.querySelector("[data-out]") || document.querySelector(".shelf [data-open]:not(.on)")).click(); await until(() => rec && rec.id !== was); }; window.fetch = (u, o) => (String(u) === "https://stories.test/gate-x/story.zip" ? Promise.resolve(new Response(zip)) : real(u, o));
  library.call = async () => ({ name: "Alice", at: "alice", stories: [{ id: "gate-x", title: "The gate", author: "Alice", about: "It shuts.", genre: "drama", status: "live" }] });
  await out(); const first = rec.id; got.push(whole() === text, rec.web, rec.about.genre, !!rec.dirty, media.size); await load(...blank(), true); await out(); got.push(rec.id === first);
  $("bStory").click(); library.call = async () => ({ name: "Alice", at: "alice", stories: [] }); $("side").replaceChildren(); $("menu").querySelector("[data-t=open]").click(); await until(() => $("outCopy")); $("outLink").value = "https://campfires.ink/stories/gate-x/"; $("outCopy").click(); await until(() => rec.id !== first); got.push(!!rec.web, D.title);
  // touch: a finger on a passage moves the map, and once it is selected the passage; held, it moves any passage, or selects more; two zoom
  map.setPointerCapture = () => {}; $("side").hidden = true; fit(); const touch = (type, id, x, y, at = map) => at.dispatchEvent(new PointerEvent("pointer" + type, { bubbles: true, pointerId: id, pointerType: "touch", clientX: x, clientY: y, isPrimary: id === 7 })), card = (t) => [...$("cards").querySelectorAll("[data-id]")].find((c) => +c.dataset.id === named(t).id), look = view.x, had = named("Open").x;
  touch("down", 7, 300, 300, card("Open")); touch("move", 7, 340, 300); touch("up", 7, 340, 300); got.push(view.x - look, sel.size); await new Promise((r) => setTimeout(r, 460)); touch("down", 7, 300, 300, card("Open")); touch("up", 7, 300, 300); got.push(sel.size); await new Promise((r) => setTimeout(r, 460));
  const from2 = view.x; touch("down", 7, 300, 300, card("Open")); touch("move", 7, 340, 300); touch("up", 7, 340, 300); got.push(Math.round((named("Open").x - had) * view.z), view.x - from2);
  const hold = async (t, dx) => { touch("down", 7, 300, 300, card(t)); await new Promise((r) => setTimeout(r, 500)); if (dx) touch("move", 7, 300 + dx, 300); touch("up", 7, 300 + dx, 300); }, shutAt = named("Shut").x;
  await hold("Shut", 40); got.push(sel.size, Math.round((named("Shut").x - shutAt) * view.z), Math.round((named("Open").x - had) * view.z)); await hold("Open", 0); await hold("Shut", -40); got.push(sel.size, Math.round((named("Open").x - had) * view.z)); await hold("Open", 40); await hold("Shut", 0); got.push(sel.size); touch("down", 7, 300, 300, card("Shut")); await new Promise((r) => setTimeout(r, 500)); touch("up", 7, 300, 300); got.push(sel.size);
  const z = view.z; touch("down", 7, 300, 300); touch("down", 8, 400, 300); touch("move", 8, 350, 300); touch("up", 8, 350, 300); touch("up", 7, 300, 300); got.push(Math.round(100 * view.z / z), sel.size);
  // a passage with nothing in it is deleted at once, any other after a question
  { const count = P.length, q = add(); q.text = " \n"; ask([q.id]); got.push(P.length - count, $("sure").open); const v = add(); v.text = ""; ask([v.id, p.id]); got.push($("sure").open); $("sure").close(); remove([v.id]); }
  // a tap on the empty map closes the panel, with what was typed in it, and leaves the open passages; the next one minimises those
  { openIt(p.id); menuDo("theme"); const f = side("Theme", "<input id=typed>").querySelector("#typed"); let kept = ""; f.onchange = () => { kept = f.value; }; f.focus(); document.execCommand("insertText", false, "ink"); const tapMap = () => { touch("down", 7, 3, 4); touch("up", 7, 3, 4); }; tapMap(); got.push($("side").hidden + kept + wins.length); tapMap(); got.push(wins.length); tray = []; draw(); sel = new Set([named("Open").id, named("Shut").id]); }
  // the click after a double tap isn't for the window it opened; a later one is. A tap on a button there keeps the cursor in the text
  const press = (at, kind = "touch") => { const e = new PointerEvent("pointerdown", { bubbles: true, cancelable: true, pointerType: kind }); at.dispatchEvent(e); return e.defaultPrevented; }, click = (at) => at.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true }));
  shutAll(); tap = {}; for (let i = 0; i < 2; i++) { touch("down", 7, 300, 300, card("Open")); touch("up", 7, 300, 300); } const w = win(named("Open").id), bin = w.el.querySelector(".wdel"), plus = w.el.querySelector(".ins button"); click(bin); got.push($("sure").open); press(bin); click(bin); got.push($("sure").open); $("sure").close(); w.text.focus(); got.push(press(plus), press(plus, "mouse"));
  // the bar adds after the line the cursor is in, also when the last line is a name left alone; a toast over the bar lets a tap through
  const was = w.text.value; w.text.value = "Alice: One.\nAlice: Two.\nBob: "; w.text.setSelectionRange(3, 3); const q = (c) => w.el.querySelector(c); click(q('.wmark')); got.push(q(".pmark").offsetWidth > 0); click(q('.pmark [data-m="2"]')); click(q('.ins [aria-label="Wait"]')); click(q('.pmedia [data-m="1"]')); got.push(q(".pmedia").hidden, w.text.value); const rule = (n) => { click(q(".ins [aria-label='" + n + "']")); return !q(".pform").hidden && q(".pform").textContent; }, one = rule("If"), other = rule("Set variable"); got.push(!!one && !!other && one !== other, rule("Set variable")); click(q(".wlooks")); got.push(q(".sw").offsetWidth > 0, q(".ppal .note").offsetWidth); w.text.value = "[ending The gate: Shut.]"; w.text.dispatchEvent(new Event("input")); got.push(q(".sw").offsetWidth, q(".ppal .note").offsetWidth > 0, q(".ppal .wrap").offsetWidth > 0); w.text.value = was; w.text.dispatchEvent(new Event("input")); got.push(getComputedStyle($("toast")).pointerEvents); away(w.id);
  // a finger that moves the map while a passage is picked to join to picks none; a tap does, and its click is for nothing
  const lines = () => links(by(p.id).text).length, had2 = lines(); openIt(p.id); join(p); touch("down", 7, 300, 300, card("Shut")); touch("move", 7, 340, 300); touch("up", 7, 340, 300); got.push(lines() - had2, !!joining); touch("down", 7, 300, 300, card("Shut")); got.push(lines() - had2); touch("up", 7, 300, 300); click(win(p.id).el.querySelector(".wdel")); got.push(lines() - had2, !!joining, $("sure").open); away(p.id);
  // on a touch screen a new height leaves the view alone, and a new width fits the story
  const media2 = window.matchMedia, frames = () => new Promise((r) => setTimeout(r, 150)); window.matchMedia = (m) => (m === "(pointer:coarse)" ? { matches: true } : media2(m)); await frames(); view = { z: 1.2, x: -300, y: -300 }; place(); map.style.height = "300px"; await frames(); got.push(view.x); map.style.width = "350px"; await frames(); got.push(view.x === -300);
  return { got, text };
`
	var got struct {
		Error, Text string
		Got         []any
	}
	sitePage(t, out, "write", siteLogin+script, &got)
	if want := []any{"Base camp", false, 1.0, 2.0, false, 1.0, "[profile Alice alice.png]", 0.0,
		"the-gate_en.twee", "The gate", "Start", "300,200", "200,100", true, true, true,
		"Alice", false, true, "alice.png", "skin: paper\nlight mine: ff0000", true, 3.0,
		true, "gate-x", "drama", false, 1.0, true, false, "The gate",
		40.0, 0.0, 1.0, 40.0, 0.0, 1.0, 40.0, 40.0, 2.0, 0.0, 1.0, 2.0, 50.0, 2.0,
		0.0, false, true, "trueink1", 1.0,
		false, true, true, false, true, true, "Alice: One.\n[checkpoint The gate]\n[Alice is asleep 8h]\nAlice: Two.", true, false, true, 0.0, 0.0, true, true, "none", 0.0, true, 0.0, 1.0, false, false, -300.0, false}; !reflect.DeepEqual(got.Got, want) {
		t.Fatalf("%s\n got %v\nwant %v", got.Error, got.Got, want)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "the-gate_en.twee"), []byte(got.Text), 0o600); err != nil {
		t.Fatal(err)
	}
	if sameChats(t, dir, 4) == 0 || strings.Contains(got.Text, "\r") {
		t.Error("the story has no messages")
	}
}

// A translation in the editor: written line by line, kept when the story changes, in the preview, and out and in again.
func TestWriteTranslation(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	if b, err := exec.Command("node", "scripts/site.js", out).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	const script = `
  const until = async (f) => { for (let n = 0; !await f(); n++) { if (n > 400) throw new Error("waited for " + f + " " + $("sorry").textContent + $("toast").textContent); await new Promise((r) => setTimeout(r, 20)); } };
  await until(() => run.at); const got = [], side = $("side"), doc = () => $("frame").contentWindow.document, said = () => doc().querySelector("#csMsgs").textContent;
  await load(...blank(), true); const p = by(start); step(); D.title = "The gate"; p.text = "[chat Alice]\nAlice: Is the gate open?\nAlice: [picture gate.png: Our gate]\nAlice: …\n[[It is|Open]]\n[[Shut]]"; remake(p); named("Open").text = "[wait 10s]\nAlice: Then come in.\n[ending In: You are home.]"; named("Shut").text = "[Alice is asleep 8h]\n[ending Out: You are not.]"; draw(); await save();
  langsPanel(); $("lNew").value = "de"; $("lNew").onchange({ target: $("lNew") }); got.push($("lFar").textContent);
  const box = (t) => [...side.querySelectorAll("[data-of]")].find((d) => +d.dataset.of === named(t).id), show = async (t) => { box(t).open = true; await until(() => box(t).querySelector("textarea")); }, type = (t, n, v) => { const a = box(t).querySelector('[data-n="' + n + '"] textarea'); a.value = v; a.dispatchEvent(new Event("input", { bubbles: true })); };
  await show("Start"); type("Start", 0, "Ist das Tor offen?"); type("Start", 1, "Unser Tor"); type("Start", 3, "Ja [klar]"); type("Start", 4, "Zu"); await show("Open"); type("Open", 0, "Dann komm rein."); type("Open", 1, "Drin: ja"); await show("Shut"); type("Shut", 0, "Alice schläft");
  const who = side.querySelector('[data-person="alice"]'); who.value = "Alina"; who.dispatchEvent(new Event("input", { bubbles: true })); got.push($("lFar").textContent);
  const text = toldText("de"); await until(() => said().includes("Ist das Tor offen?")); got.push(doc().documentElement.lang, said().includes("Is the gate")); side.hidden = true; await until(() => said().includes("Is the gate open?"));
  // the story changes: a line reworded, one more, a passage renamed and back
  step(); p.text = p.text.replace("Is the gate open?", "Is the gate open yet?").replace("Alice: [pic", "Alice: Hm, wait.\nAlice: [pic"); rename(named("Shut"), "Closed"); draw(); got.push(howFar(tally(rec.tr.de)), toldText("de").includes("[[Zu|Closed]]")); back(past, next); got.push(toldText("de") === text); back(next, past);
  const slip = document.createElement("div"); slip.innerHTML = worth(); got.push(slip.querySelector("[data-tongue] span").textContent); await save(); got.push(Object.keys(rec.others).join());
  langPanel("de"); await show("Start"); got.push(box("Start").querySelector(".old .note").textContent); box("Start").querySelector(".old [data-same]").click(); got.push(howFar(tally(rec.tr.de)));
  // as a zip, and back: the same words, line by line
  await save(); const was = toldText("de"), zip = await packed((await shelf.folder(rec, media)).map((f) => ({ ...f, name: "gate/" + f.name }))); await bring(new File([zip], "gate.zip")); got.push(rec.file, Object.keys(rec.tr).join(), howFar(tally(rec.tr.de)), toldText("de") === was);
  // one whose lines are not the story's is kept as it is; one of another story is refused
  const other = await adopted("a_fr.twee", toldText("de").replace("[wait 10s]\n", "")); got.push(Object.keys(other.whole).join(), await adopted("a_fr.twee", ":: X\n[chat Bob]\nBob: Hi.") === null);
  return { got, text };
`
	var got struct {
		Error, Text string
		Got         []any
	}
	sitePage(t, out, "write", script, &got)
	if want := []any{"0 of 10 lines", "7 of 10 lines", "de", false, "7 of 11 lines, 1 to look at", true, true,
		"4 lines not translated yet. Readers see English there. 1 line changed in the story since.", "the-gate_de.twee", "It was: Is the gate open?", "7 of 11 lines",
		"the-gate_en.twee", "de", "7 of 11 lines", true, "Open", true}; !reflect.DeepEqual(got.Got, want) {
		t.Errorf("%s\n got %v\nwant %v", got.Error, got.Got, want)
	}
	for _, l := range []string{"[chat Alina]\n", "Alina: Ist das Tor offen?\n", "Alina: [picture gate.png: Unser Tor]\n", "[[Ja (klar)|Open]]\n[[Zu|Shut]]\n", "[ending Drin – ja: You are home.]", "[Alice schläft 8h]", `"translation-of": "en"`} {
		if !strings.Contains(got.Text, l) {
			t.Errorf("no %q in\n%s", l, got.Text)
		}
	}
}

// What a translation keeps: its lines while the story changes beside the open panel, the marks and the title through a file,
// the words of a deleted passage, a file that came with the project, and names that every object has.
func TestWriteTranslationKept(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	if b, err := exec.Command("node", "scripts/site.js", out).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	const script = `
  const until = async (f) => { for (let n = 0; !await f(); n++) { if (n > 400) throw new Error("waited for " + f + " " + $("toast").textContent); await new Promise((r) => setTimeout(r, 20)); } };
  await until(() => run.at); const got = {}, side = $("side"), change = (e, v) => { e.value = v; e.dispatchEvent(new Event("input", { bubbles: true })); };
  const box = (t) => [...side.querySelectorAll("[data-of]")].find((d) => +d.dataset.of === named(t).id), show = async (t) => { box(t).open = true; await until(() => box(t).querySelector("textarea")); }, area = (t, n) => box(t).querySelector('[data-n="' + n + '"] textarea'), type = (t, n, v) => { for (let k = 1; k <= v.length; k++) change(area(t, n), v.slice(0, k)); };
  const make = async (texts, title = "Gate") => { await load(...blank(), true); D.title = title; const p = by(start); p.text = texts.Start; remake(p); for (const [t, x] of Object.entries(texts)) { if (!named(t)) add(t, p); named(t).text = x; } draw(); await save(); }, lang = (c = "de") => { langsPanel(); $("lNew").value = c; $("lNew").onchange({ target: $("lNew") }); }, told = (t, c = "de") => twee.read(toldText(c)).passages.find((p) => p.title === t).text, zipped = async (l) => packed(Object.entries(l).map(([n, x]) => ({ name: "gate/" + n, blob: new Blob([x]) }))), far = () => howFar(tally(rec.tr.de));

  // a line that is there twice: what is typed for one goes for the other as a whole, and stays the first one's own
  await make({ Start: "[chat Alice]\nAlice: Hello?\nAlice: Are you there?\nAlice: Hello?" }); lang(); await show("Start"); type("Start", 0, "Hallo?"); got.twice = [told("Start"), area("Start", 2).value, rec.tr.de.passages.Start.at(-1).at(-1), far()]; type("Start", 2, "Hey?"); got.twice.push(told("Start"));

  // a line written above in the passage's window, and undone, with the panel open
  await make({ Start: "[chat Alice]\nAlice: One lamp.\nAlice: Two doors." }); lang(); await show("Start"); type("Start", 0, "Eine Lampe."); openIt(start); const w = win(start); side.hidden = false; side.scrollTop = 7;
  change(w.text, by(start).text.replace("Alice: One", "Alice: Good evening.\nAlice: One")); got.beside = [box("Start").open, [...side.querySelectorAll("[data-n] > p")].map((e) => e.textContent).join()]; type("Start", 2, "Zwei Türen."); got.beside.push(told("Start")); back(past, next); got.beside.push([...side.querySelectorAll("textarea")].map((e) => e.value).join());

  // a line deleted, another translated meanwhile, and the first one back: its words are there, and still where another passage shares them
  await make({ Start: "[chat Alice]\nAlice: One lamp.\nAlice: Two doors.\n[[Go on|Two]]", Two: "Alice: One lamp." }); lang(); await show("Start"); type("Start", 0, "Eine Lampe."); const full = by(start).text;
  by(start).text = full.replace("Alice: One lamp.\n", ""); draw(); type("Start", 0, "Zwei Türen."); got.back = [told("Two")]; by(start).text = full; draw(); got.back.push(told("Start"));
  // a fix file that no longer fits doesn't keep a German story file from being taken in
  const good = toldText("de"); delete rec.tr; rec.told = []; rec.others = { "gate_en.twee.fix.de.json": JSON.stringify({ fixes: [{ id: "T:Start#1", en: "00", text: "Alice: X" }] }), "gate_de.twee": good }; await readTold(); got.back.push(!!rec.tr && told("Start"), Object.keys(rec.others).join());

  // a fix file: a note is no line, and a line that moved is found by its fingerprint; one the story doesn't have now is left out
  await make({ Start: "[chat Alice]\n// my own note\nAlice: One lamp.\nAlice: Two doors." }); const fix = (fixes) => adopted("gate_en.twee.fix.de.json", JSON.stringify({ lang: "de", kind: "translation", fixes })), F = [{ id: "T:StoryTitle#0", en: "", text: "Das Tor" }, { id: "T:Start#1", en: await print("Alice: One lamp."), text: "Alice: Eine Lampe." }, { id: "T:Start#2", en: "", text: "Alice: Zwei Türen." }], words = (tr) => Object.values(tr.passages).flat().map((l) => l[1] + "=" + l[2]).join();
  const a = await fix(F); got.fix = [a.title, Object.keys(a.whole).length, words(a)]; by(start).text = by(start).text.replace("// my", "Alice: Good evening.\n// my"); F[2].en = await print("Alice: Two gates."); $("toast").textContent = ""; got.fix.push(words(await fix(F)), $("toast").textContent, await fix(F.slice(2)).then(() => "", (e) => e.message));

  // a German file with passage names of its own is there until the writer says so
  const en = twee.write({ title: "Gate", data: { ifid: crypto.randomUUID() }, start: "Start", rest: [], passages: [{ title: "Start", tags: [], meta: {}, text: "[chat Alice]\nAlice: Hello.\n[[Two]]" }, { title: "Two", tags: [], meta: {}, text: "Alice: Bye." }] }), de = en.replace("Hello.", "Hallo.").replace(":: Start", ":: Anfang").replace(":: Two", ":: Zwei").replace("[[Two]]", "[[Zwei]]").replace(/"Start"/, JSON.stringify("Anfang"));
  await bring(new File([await zipped({ "gate_en.twee": en, "gate_de.twee": de })], "gate.zip")); lang(); got.own = [$("sure").open, !!rec.tr?.de, $("lNew").value]; $("sure").close(); await save(); got.own.push(rec.others["gate_de.twee"] === de); rec.tr = { de: translate.fresh() }; got.own.push(Object.keys(othersOf("gate_en.twee")).join(), rec.others["gate_de.twee"] === de); delete rec.tr; othersOf("gate_en.twee"); lang(); $("sureYes").click(); await until(() => rec.tr?.de); got.own.push(Object.keys(othersOf("gate_en.twee")).join(), rec.others["gate_de.twee"] === de);

  // the title, a line changed since and one left as it is, out and in again; a translator's new words for a changed line are no longer to look at
  await make({ Start: "[chat Alice]\nAlice: Bring two lamps.\nAlice: Okay.\n[[Go on|Two]]", Two: "Alice: Bye." }); lang(); await show("Start"); type("Start", 0, "Bring zwei Lampen."); box("Start").querySelector('[data-n="1"] [data-same]').click(); change(side.querySelector("[data-title]"), "Das Tor");
  step(); by(start).text = by(start).text.replace("two", "nine"); draw(); const text = toldText("de"); got.marks = [far()]; await save(); await bring(new File([await packed((await shelf.folder(rec, media)).map((f) => ({ ...f, name: "gate/" + f.name })))], "gate.zip")); got.marks.push(far(), rec.tr.de.title, toldText("de") === text, twee.write(preview()).includes("Das Tor")); langPanel("de"); got.marks.push(twee.write(preview()).includes("Das Tor"), side.querySelector("[data-title]").value);
  rec.tr.de = await adopted("gate_de.twee", text.replace("Alice: Bring zwei", "Alice: Bring neun")); got.marks.push(far()); rec.tr.de = await adopted("gate_de.twee", text.replace(/,\s*"editor": \{[^]*?\n {2}\}/, "")); got.marks.push(far()); got.data = twee.read(text).data.editor;

  // a variable's new name, in a passage kept as a whole too, and undone
  await make({ Start: "[chat Alice]\n[set key]\nAlice: Take it.\n[[Go on|Two]]", Two: "[if key]\nAlice: It opens.\n[end if]" }); rec.tr = { de: await adopted("gate_de.twee", whole().replace("Alice: Take it.", "Alice: Nimm ihn.\nAlice: Ja, $key.") + "\n:: More\n[if not key]\nAlice: Nein.\n[end if]\n") }; step("", ["key", "lamp"]); rename2("key", "lamp"); draw(); got.vars = [toldText("de").match(/\[(?:set|if)[^\]]*\]|\$\w+/g).join(), tally(rec.tr.de).old]; back(past, next); got.vars.push(toldText("de").match(/\[(?:set|if)[^\]]*\]|\$\w+/g).join());

  // a passage deleted, another given its name, and both undone, and done and undone once more
  await make({ Start: "[chat Alice]\n[[In|Open]]\n[[Out|Shut]]", Open: "Alice: Come in.", Shut: "Alice: Go away." }); lang(); await show("Open"); type("Open", 0, "Komm rein."); await show("Shut"); type("Shut", 0, "Geh weg."); const both = toldText("de");
  remove([named("Open").id]); step(); rename(named("Shut"), "Open"); draw(); got.gone = [told("Open"), far()]; back(past, next); back(past, next); got.gone.push(toldText("de") === both, far()); back(next, past); back(next, past); got.gone.push(told("Open")); back(past, next); back(past, next); got.gone.push(toldText("de") === both);

  // the choices that led to a deleted passage go with it, and one undo brings all back; words in a sentence stay
  await make({ Start: "[chat Alice]\nAlice: Now?\n[[In|open]]\n[[Out|Shut]]\n// [[Old|Open]]\n<<if $key>>[[Climb|Open]]<<endif>>\nYou see [[a door|Open]] and [[a wall|Shut]].\n* [[Open]]\n[if key]\n[[picture gate.png|Open]]\n[end if]\n[if not key]\n[[Look|Open]]\n[[Wait|Shut]]\n[end if]", Open: "Alice: Come in.\n[[Again|Start]]", Shut: "[[Open]]" });
  lang(); await show("Start"); type("Start", 1, "Raus."); rec.tr.fr = await adopted("gate_fr.twee", toldText("de").replace("Alice: Now?", "Alice: Alors ?\nAlice: Oui ?")); const linked = whole(), had = [toldText("de"), toldText("fr")]; openIt(by(start).id); const typed = win(start).text;
  ask([named("Open").id]); got.links = [$("sureMore").textContent]; $("sureYes").click(); got.links.push(by(start).text, named("Shut").text, typed.value === by(start).text, $("toast").textContent, ["de", "fr"].map((c) => links(toldText(c).split("\n:: Start")[1]).filter((l) => low(l.to) === "open").length).join(), far()); back(past, next); got.links.push(whole() === linked, toldText("de") === had[0], toldText("fr") === had[1]); shutAll();

  // names every object has
  await make({ Start: "[chat Constructor]\nConstructor: Hi.\n[[In|constructor]]\n[[Out|__proto__]]", constructor: "Constructor: Come in." }); named("__proto__").text = "Constructor: Go away."; draw(); lang(); got.names = [side.querySelector('[data-person="constructor"]').value, told("Start").split("\n")[1]]; await show("constructor"); type("constructor", 0, "Komm rein."); await show("__proto__"); type("__proto__", 0, "Geh weg."); got.names.push(told("constructor"), told("__proto__"));
  await save(); await load(await shelf.get(rec.id), media); got.names.push(told("constructor"), told("__proto__")); rec.tr = { de: await adopted("gate_de.twee", toldText("de")) }; got.names.push(far()); return { got };
`
	var got struct {
		Error string
		Got   map[string]any
	}
	sitePage(t, out, "write", script, &got)
	want := map[string]any{
		"twice":  []any{"[chat Alice]\nAlice: Hallo?\nAlice: Are you there?\nAlice: Hallo?", "Hallo?", "", "2 of 3 lines", "[chat Alice]\nAlice: Hallo?\nAlice: Are you there?\nAlice: Hey?"},
		"beside": []any{true, "Good evening.,One lamp.,Two doors.", "[chat Alice]\nAlice: Good evening.\nAlice: Eine Lampe.\nAlice: Zwei Türen.", "Eine Lampe.,Zwei Türen."},
		"back":   []any{"Alice: Eine Lampe.", "[chat Alice]\nAlice: Eine Lampe.\nAlice: Zwei Türen.\n[[Go on|Two]]", "[chat Alice]\nAlice: Eine Lampe.\nAlice: Zwei Türen.\n[[Go on|Two]]", "gate_en.twee.fix.de.json"},
		"fix": []any{"Das Tor", 0.0, "One lamp.=Eine Lampe.,Two doors.=Zwei Türen.", "Good evening.=,One lamp.=Eine Lampe.,Two doors.=",
			"1 line of the translation left out: the story's own changed since.", "None of its lines is made from a line this story has now."},
		"own":   []any{true, false, "", true, "gate_de.twee,gate-2_de.twee", true, "gate_de.twee", false},
		"marks": []any{"2 of 4 lines, 1 to look at", "2 of 4 lines, 1 to look at", "Das Tor", true, false, true, "Das Tor", "2 of 4 lines", "1 of 4 lines"},
		"data":  map[string]any{"title": "Gate", "lines": []any{[]any{"Start", 0.0, "Bring two lamps.", "Bring zwei Lampen."}, []any{"Start", 1.0, "Okay.", "Okay."}}},
		"vars":  []any{"[set lamp],$lamp,[if lamp],[if not lamp]", 0.0, "[set key],$key,[if key],[if not key]"},
		"gone":  []any{"Alice: Geh weg.", "1 of 2 lines", true, "2 of 4 lines", "Alice: Geh weg.", true},
		"links": []any{"7 choices lead there and will be deleted too.", "[chat Alice]\nAlice: Now?\n[[Out|Shut]]\n// [[Old|Open]]\nYou see a door and [[a wall|Shut]].\n[if not key]\n[[Wait|Shut]]\n[end if]",
			"", true, "Deleted, with 7 choices that led there. Undo brings it back.", "0,0", "0 of 5 lines", true, true, true},
		"names": []any{"", "Constructor: Hi.", "Constructor: Komm rein.", "Constructor: Geh weg.", "Constructor: Komm rein.", "Constructor: Geh weg.", "2 of 5 lines"},
	}
	for k, w := range want {
		if !reflect.DeepEqual(got.Got[k], w) {
			t.Errorf("%s: %s\n got %q\nwant %q", k, got.Error, got.Got[k], w)
		}
	}
}

// The editor's Test notes: the author makes links for test readers and turns them
// off, and the notes that came in are listed by passage, marked on the map, and done with.
func TestWriteNotes(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	cmd := exec.Command("node", "scripts/site.js", out)
	cmd.Env = append(os.Environ(), "LIBRARY=https://stories.test")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	const script = siteLogin + `
  const until = async (f) => { for (let n = 0; !await f(); n++) { if (n > 400) throw new Error("waited for " + f); await new Promise((r) => setTimeout(r, 20)); } };
  await until(() => run.at); const got = [], side = $("side"), sent = [], note = (id, passage, text, words, more) => ({ id, tester: "bob", name: "Bob", passage, who: "Alice", kind: "text", text, file: "", lang: "", note: words, variables: [], changed: 5, ...more });
  let links = [{ id: "bob", name: "Bob", made: 1, notes: 3 }], last = null, notes = [note("c", "Lost", "Gone.", "<i>Hm</i>"), note("b", "Open", "Alice is asleep", "Already?"), note("a", "Start ~1", "Bring 2 lamps.", "Why two?", { variables: [["lamps", "2"]] })];
  library.call = async (at, path, me, m) => { if (path !== "author" || !/^(?:testers|tester|untest|done)$/.test(m.do)) return {}; if (m.do !== "testers") sent.push([m.do, m.id, m.name || m.tester, m.jot || "", m.back ? "back" : ""].join(" ").trim());
    if (m.do === "tester") { links = [...links, { id: "new", name: m.name, made: 2, notes: 0 }]; return { id: "new" }; } if (m.do === "untest") links = links.filter((l) => l.id !== m.tester); if (m.do === "done") { if (m.back) { notes = [...notes, last]; last = null; } else { last = notes.find((n) => n.id === m.jot); notes = notes.filter((n) => n !== last); } } return { links, notes, last }; };
  await bring(new File([":: StoryTitle\nThe gate\n\n:: StoryData\n{\"format\":\"campfire\"}\n\n:: Start\n<<set $lamps to 2>>\n[chat Alice]\nAlice: Bring $lamps lamps.\n[[Right|Open]]\n\n:: Open\n<<set $lamps to 3>>\n[Alice is asleep]\nAlice: Good **night**.\n[ending Dark]\n"], "gate.twee"));
  jotsPanel(); got.push(!!$("jIn"), !!$("jNew")); await login("Alice"); await until(() => !$("jIn")); got.push(!!$("jNew")); rec.web = "gate"; jotsPanel(); await until(() => side.querySelector(".jotted"));
  got.push([...side.querySelectorAll("h3")].map((h) => h.textContent).join(), [...document.querySelectorAll(".jot")].map((e) => e.textContent).join(), [...side.querySelector(".jotted").children].slice(0, 4).map((e) => e.textContent).join("; "), side.querySelectorAll(".jotted i").length, side.querySelector("[data-link]").textContent);
  rename(named("Open"), "Ajar"); jotsPanel(); await until(() => side.querySelector(".jotted")); got.push(side.querySelectorAll("h3")[1].textContent); side.querySelector('[data-jot="1"]').click(); const w = win(named("Ajar").id); got.push(w.text.value.slice(w.text.selectionStart, w.text.selectionEnd));
  $("jName").value = "Eve"; $("jNew").requestSubmit(); await until(() => side.querySelectorAll(".jlink").length === 2); got.push($("jName").value); $("jName").value = "half"; side.querySelector('[data-done="2"]').click(); await until(() => $("jBack")); got.push(side.querySelectorAll(".jotted").length, $("jName").value); $("jBack").click(); await until(() => !$("jBack")); got.push(side.querySelectorAll(".jotted").length);
  side.querySelector('[data-end="0"]').click(); [...document.querySelectorAll("dialog[open] button")].find((b) => b.textContent === "Turn off").click(); await until(() => side.querySelectorAll(".jlink").length === 1); got.push(sent.join("|"));
  await account.out(); await until(() => $("jIn")); got.push(document.querySelectorAll(".jot").length); return { got };
`
	var got struct {
		Error string
		Got   []any
	}
	sitePage(t, out, "write", script, &got, "--window-size=1500,900")
	if want := []any{true, false, false, "Start,Open,No longer in the story", "1 note,1 note", "Why two?; Bob; Alice: Bring 2 lamps.; lamps: 2", 0.0, "https://stories.test/gate/play/?test=bob",
		"Ajar", "Alice is asleep", "", 2.0, "half", 3.0, "tester gate Eve|done gate bob a|done gate bob a back|untest gate bob", 0.0}; !reflect.DeepEqual(got.Got, want) {
		t.Errorf("%s\n got %v\nwant %v", got.Error, got.Got, want)
	}
}

// Export web page: one file with the player, the story and its picture,
// which plays on a page with nothing beside it, on a wide screen in a phone.
func TestWritePageExport(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	if b, err := exec.Command("node", "scripts/site.js", out).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	const script = `
  const until = async (f) => { for (let n = 0; !await f(); n++) { if (n > 400) throw new Error("waited for " + f); await new Promise((r) => setTimeout(r, 20)); } };
  await until(() => run.at); let file = null; window.showSaveFilePicker = undefined; URL.createObjectURL = (f) => { file = f; return "#"; }; const all = media;
  await load(...blank(), true); const p = by(start); D.title = "A <b> & {{ID}}"; p.text = "[chat Alice]\nAlice: [picture alice.png: Me]\nAlice: Hello, \"Bob\".\n[[Hi]]"; await keepFile("alice.png", all.get("base-camp.png")); draw(); await save();
  $("bStory").click(); $("menu").querySelector("[data-t=page]").click(); await until(() => file); const text = await file.text(), got = [text.includes("{{STORY}}"), text.includes("og.png")];
  const z = new DOMParser().parseFromString(text, "text/html"); got.push(z.title, z.getElementById("ownStory").dataset.id === D.data.ifid); const b = Uint8Array.from(atob(z.getElementById("ownStory").textContent), (c) => c.charCodeAt(0)), [r, m] = await takeZip(new File([b], "a.zip"));
  got.push(r.text === whole(), [...m.keys()].join());
  // the page, an app made of it and the Twee file open as they were made; other files say what is wrong
  const own = whole(), name = rec.file, back = async (f) => { await load(...blank(), true); let e = ""; await bring(f).catch((x) => { e = x.message; }); return e || [whole() === own, rec.file === name, [...media.keys()].join()].join(); };
  const app = (files) => new File([apkbuild.pack(files)], "gate.apk"), inApp = [{ name: "AndroidManifest.xml", data: new Uint8Array(9) }, { name: "assets/public/default.zip", data: b }];
  got.push(await back(new File([text], "gate.html")), await back(app(inApp)), await back(new File([own], name)), await back(app(inApp.slice(0, 1))), await back(new File(["<p>Hello</p>"], "gate.html"))); await load(r, m, true);
  // a click on the empty map leaves the open passages; the labels are icons
  map.setPointerCapture = () => {}; step(); by(start).text += "\n[wait 5s]\n[if seen]\nAlice: Hi.\n[end if]"; remake(by(start)); map.style.width = "1600px"; await new Promise((r) => setTimeout(r, 150)); for (const q of P.slice(0, 2)) openIt(q.id); const had = wins.length; for (const k of ["down", "up"]) map.dispatchEvent(new PointerEvent("pointer" + k, { bubbles: true, pointerId: 7, isPrimary: true, clientX: 5, clientY: 5 }));
  got.push(had, wins.length, tray.length, [...$("cards").querySelector("[data-id=\"" + start + "\"] footer").children].map((x) => x.title || x.textContent).join());
  $("bStory").click(); got.push([...$("menu").querySelectorAll("button[data-t]")].every((x) => x.querySelector("svg path")) && !$("menu").querySelector("[data-t=langs]")); $("menu").hidden = true;
  // a press that only closes the menu, or a right click, leaves the passages up; a stray page beside a project is skipped
  { const go = (o, button) => { for (const q of P.slice(0, 2)) openIt(q.id); $("menu").hidden = !o; for (const k of ["down", "up"]) map.dispatchEvent(new PointerEvent("pointer" + k, { bubbles: true, button, pointerId: 7, isPrimary: true, clientX: 5, clientY: 5 })); $("menu").hidden = true; return wins.length; }; got.push([go(true, 0), go(false, 2), go(false, 0)].map((x) => !x).join()); }
  // new passages go round the palette from the newest one's colour; black is for endings
  { const c = P.at(-1).colour, at = COLOURS.indexOf(c), l = COLOURS.map(() => add().colour); got.push(l.every((x, n) => x === COLOURS[(at + 1 + n) % COLOURS.length]), COLOURS.includes(BLACK)); const q = P.at(-1); step(); q.colour = "#123456"; got.push(add().colour === COLOURS[at]); }
  // passages open at the left, the right, second from the left, second from the right, and leave the middle to the map. Dragged, one goes to the nearest place
  { for (const w of [...wins]) lower(w.id); while (P.length < 4) add(); const four = P.slice(0, 4), had = HTMLElement.prototype.setPointerCapture; HTMLElement.prototype.setPointerCapture = () => {}; const l = [most()], free = () => { let x = 0, best = 0; for (const w of row) { best = Math.max(best, w.el.offsetLeft - x); x = w.el.offsetLeft + w.el.offsetWidth; } return Math.max(best, room() - x) / room(); };
    const at = () => row.map((w) => "abcd"[P.indexOf(by(w.id))] + "LRM"[w.side]).join(""), apart = () => row.slice(1).every((w, nth) => w.el.offsetLeft >= row[nth].el.offsetLeft + row[nth].el.offsetWidth + 13);
    const drag = (p, to) => { const e = win(p.id).el, go = (k, x) => e.dispatchEvent(new PointerEvent("pointer" + k, { bubbles: true, isPrimary: true, pointerId: 9, clientX: x, clientY: 9 })), x = e.offsetLeft; go("down", x); go("move", x + 9); go("move", to * (room() - e.offsetWidth)); go("up", 0); return at() + apart(); };
    four.forEach((p, nth) => { p.x = nth * 900; }); draw(); fit(); for (const p of four) { openIt(p.id); l.push(at() + apart() + (free() > .2)); } lower(four[3].id); lower(four[2].id); layout(); const [a, b] = four;
    l.push(at(), drag(a, .5), drag(a, 1), drag(a, .5), drag(b, 0), drag(a, .7)); for (const w of [...wins]) lower(w.id); map.style.width = "1200px"; for (const p of four.slice(0, 3)) openIt(p.id); l.push("narrow", at(), apart()); map.style.width = "1600px"; HTMLElement.prototype.setPointerCapture = had; got.push(l.join(" ")); }
  got.push(await back(new File(["<tw-storydata></tw-storydata>"], "gate.html")));
  // over the size a phone can hold it asks first; far over it, it refuses
  file = null; const size = (n) => { media.set("big.mp4", { size: n }); exportPage(); }; by(start).text += "\n// [video big.mp4]";
  size(9e8); got.push(idle().has("big.mp4"), spare() === 9e8); await until(() => file); file = null; by(start).text += "\n[video big.mp4]"; draw(); got.push(idle().has("big.mp4"));
  size(2e7); got.push($("sure").open, $("sureYes").textContent); $("sure").close(); size(9e8); got.push($("sure").open, $("toast").textContent.includes("too much for one page"), file); media.delete("big.mp4");
  // the bar below the map goes with the story it was for
  openIt(P[0].id); const bar = !$("tray").hidden; await load(...blank(), true); got.push(bar, $("tray").hidden);
  // what nothing in the story uses is in the project alone, which says so; a comment doesn't use a file, and skin.css, a setting and a file's other language do
  by(start).text = "[chat Alice]\nAlice: Hi.\n// [picture c.png]\n[picture a.png]"; setTo("text font", "d.woff2"); for (const n of ["a.png", "a_de.png", "b.png", "c.png", "d.woff2", "e.woff2", "f.png"]) await keepFile(n, new Blob(["x"])); await keepFile("skin.css", new Blob([".a{background:url(F.png)}"]));
  const sent = (l) => l.filter((f) => f.name.startsWith("media/")).map((f) => f.name.slice(6)); { const r = { ...rec, text: whole() }, few = sent(await shelf.lean(r, media)), all = sent(await shelf.folder(r, media)); got.push(all.filter((n) => !few.includes(n)).sort().join()); }
  { const files = ["face_happy.png", "song2.mp3", "gate.png", "tom&bob.png", "café.png", "lamp_es-419.png", "icon.png", "big_lamp.png", "spare.png", "spare.mp3"], left = (line) => [...shelf.idle(line, files, "")].map((n) => files.indexOf(n)).join("");
    got.push([left("[picture face_$mood.png]"), left("[music song$n.mp3]"), left("[picture <<if true>>gate<<else>>door<<endif>>.png]"), left("[picture $pic.png]"), left("<<set $p to $a + \"_lamp.png\">>"), left("[picture tom&amp;bob.png]\n[picture caf&#233;.png]\n[picture lamp.png]"), ["90s", "1.5h", "30m1h, 24h", "on", "2H", "30d1s", "30s"].map(reminds).join()].join(" ")); }
  $("toast").textContent = ""; exporting("zip"); await until(() => $("toast").textContent.includes("Warning")); got.push($("toast").textContent.slice($("toast").textContent.indexOf("Warning")));
  // they are deleted together, after a question that names them
  filesPanel(); $("fIdle").click(); got.push($("sure").open, $("sureSay").textContent, $("sureMore").textContent.split("\n")[0], media.size); $("sureYes").click(); await until(() => media.size < 6 && !$("fIdle")); got.push([...media.keys()].sort().join());
  $("bStory").click(); got.push([...$("menu").querySelectorAll("b")].map((b) => b.textContent).join(), $("menu").querySelector("[data-t=pub]") === null); // (a site with no library has nowhere to publish)
  return { got };
`
	var got struct {
		Error string
		Got   []any
	}
	sitePage(t, out, "write", script, &got)
	if want := []any{false, false, "A <b> & {{ID}}", true, true, "alice.png", "true,true,alice.png", "true,true,alice.png", "true,true,", "gate.apk isn't a story app: only an app made on this site's app page can be opened here.", "gate.html has no story in it: only a web page exported from the editor can be opened here.",
		2.0, 2.0, 0.0, "Image,Wait,Uses seen", true, "false,false,false", true, false, true, "4 aLtruetrue aLbRtruetrue aLcLbRtruetrue aLcLdRbRtruetrue aLbR aMbRtrue bMaRtrue aMbRtrue bLaMtrue bLaMtrue narrow aLcLbR true", "gate.html is a web page from Twine. In Twine, use Build → Export As Twee, and open the .twee file here.", true, true, false, true, "Export", false, true, nil, true, true,
		"b.png,c.png,e.woff2", "12345789 02345789 19 19 0123489 012789 true,true,true,true,false,false,false", "Warning: zip contains 1 KB of unused media", true, "Delete 3 unused files (1 KB)?", "b.png, c.png, e.woff2", 8.0, "a.png,a_de.png,d.woff2,f.png,skin.css", "Library,Story,Export", true}; !reflect.DeepEqual(got.Got, want) {
		t.Errorf("%s\n got %v\nwant %v", got.Error, got.Got, want)
	}
}

// TestExportedPageOpens opens a page as the editor exports it: the player in
// it is unpacked and plays the story, which stays where the editor finds it
// again. A browser that can't unpack it says so.
func TestExportedPageOpens(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	if b, err := exec.Command("node", "scripts/site.js", out).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	b, err := os.ReadFile(filepath.Join(out, "write/page.html"))
	if err != nil {
		t.Fatal(err)
	}
	zip, err := os.ReadFile(filepath.Join(out, "starter/story.zip"))
	if err != nil {
		t.Fatal(err)
	}
	if len(b) > 470000 {
		t.Errorf("the page is %d bytes without a story: put its size in pageSize in site/write.js too", len(b))
	}
	story := base64.StdEncoding.EncodeToString(zip)
	page := strings.NewReplacer("{{TITLE}}", "A &lt;b&gt;", "{{ID}}", "LAMP", "{{OLD}}", "Too old.", "{{STORY}}", story).Replace(string(b))
	for _, before := range []string{"", "delete window.DecompressionStream;"} {
		// (its timer outlives the page that starts it)
		watch := `<script>{ ` + before + ` let n = 0; const t = setInterval(() => {
  const f = document.querySelector("iframe"), q = (s) => document.querySelector(s), old = q("#old"), said = (f && f.contentDocument || document).querySelector("#csRows > *"); // (on a wide screen the player is in a frame)
  if (!said && !(old && !old.hidden) && n++ < 400) return; clearInterval(t);
  const own = document.querySelectorAll("#ownStory");
  fetch("/result", { method: "POST", body: JSON.stringify([document.title, document.compatMode, document.characterSet, own.length, own[0].dataset.id, own[0].textContent.length, !!q("#packed"), !!said, old ? old.innerText : ""]) });
}, 50); }</script>`
		var got []any
		chromePage(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			io.WriteString(w, strings.Replace(page, "<title>", watch+"<title>", 1))
		}), &got)
		want := []any{"Base camp", "CSS1Compat", "UTF-8", 1.0, "LAMP", float64(len(story)), false, true, ""}
		if before != "" {
			want[0], want[6], want[7], want[8] = "A <b>", true, false, "Too old."
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%q\n got %v\nwant %v", before, got, want)
		}
	}
}

// TestWriteLinks clicks where a link leads, with Ctrl or ⌘ held: that passage
// opens and the map stays. With Alt too it opens the other way, with Alt alone
// the name is copied, and without a key nothing opens. It checks that Tab in the box for a link fills in the first name
// that matches, and that a passage's button moves the map to it and is off then.
func TestWriteLinks(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	if b, err := exec.Command("node", "scripts/site.js", out).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	const script = `
  localStorage.setItem("campfires-window", "");
  const nap = (n) => new Promise((r) => setTimeout(r, n)), got = {}; while (!run.at) await nap(20);
  await bring(new File([":: StoryData\n{\"format\":\"campfire\",\"start\":\"Gate\"}\n\n:: Gate\n[chat Alice]\nAlice: Hi.\n[[Go in|Hall]]\n[[Again|Gate]]\n\n:: Hall {\"position\":\"900,700\"}\nAlice: Dark.\n\n:: Lamp\nAlice: Lit.\n"], "gate_en.twee"));
  const follows = (t, more) => { for (const [k, detail] of [["click", 1], ["click", 2], ["dblclick", 2]]) t.dispatchEvent(new MouseEvent(k, { bubbles: true, detail, ctrlKey: true, ...more })); };
  const close = () => { for (const w of [...wins]) away(w.id); }, gate = named("Gate"), at = () => [view.x, view.y, view.z].join(), dbl = (to, more) => { const t = win(gate.id).text; t.focus(); const n = t.value.indexOf(to) + 1; t.setSelectionRange(n, n); follows(t, more); };
  localStorage.setItem("campfires-window", "new"); openIt(gate.id); await nap(50); const had = whole(), was = at(); dbl("Hall]]", { ctrlKey: false }); got.plain = [wins.length, open === gate.id, whole() === had]; dbl("Hall]]"); await nap(300); got.open = [$("join").hidden, !!joining, !!win(named("Hall").id), open === named("Hall").id, at() === was, whole() === had];
  dbl("Gate]]"); got.open.push(open === gate.id, whole() === had);
  { const t = win(gate.id).text; t.focus(); t.setSelectionRange(t.value.length, t.value.length); document.execCommand("insertText", false, "\n[[Up|Attic]]"); dbl("Attic]]", { ctrlKey: false, metaKey: true }); got.open.push(!!named("Attic"), open === named("Attic")?.id, wins.length); }
  localStorage.setItem("campfires-window", "");
  // the title is copied from the button beside it and from the map's toolbar
  { const sent = []; Object.defineProperty(navigator, "clipboard", { configurable: true, value: { writeText: async (x) => { sent.push(x); } } });
    close(); openIt(gate.id); const w = win(gate.id).el; w.querySelector(".wcopy").click(); close(); sel = new Set([gate.id]); draw(); $("bar").querySelector("[data-do=copy]").click(); got.copied = [...sent, w.querySelector(".wcopy").nextElementSibling.className, $("bar").querySelector("[data-do=copy]").nextElementSibling.tagName]; openIt(gate.id);
    // one click: with Ctrl or ⌘ the passage opens, with Alt too the other way, and Alt alone copies; nothing without a key, on what the link says, with text marked or with Shift
    sent.length = 0; got.tapped = []; const tap = (of, more, long = 0) => { close(); openIt(gate.id); const t = win(gate.id).text, n = t.value.indexOf(of) + 1, had = sent.length; t.focus(); t.setSelectionRange(n, n + long); t.dispatchEvent(new MouseEvent("click", { bubbles: true, detail: 1, ...more })); got.tapped.push(wins.map((w) => by(w.id).title).join("+") + (sent.length > had ? "=" + sent.at(-1) : "")); }, ctrlKey = true, metaKey = true, altKey = true;
    for (const own of ["", "new"]) { localStorage.setItem("campfires-window", own); for (const more of [{ ctrlKey }, { metaKey }, { ctrlKey, altKey }, { metaKey, altKey }, { altKey }, {}]) tap("Hall]]", more); } localStorage.setItem("campfires-window", "");
    tap("Go in", { ctrlKey }); tap("Go in", { altKey }); tap("Hall]]", { ctrlKey }, 2); tap("Hall]]", { ctrlKey, shiftKey: true }); tap("Hall]]", { altKey, detail: 2 }); close(); openIt(gate.id); }
  // with the gear menu's switch off it takes this one's place, and the button back goes the way it came
  { const ids = () => wins.map((w) => by(w.id).title).join("+"), back = (n) => win(n.id).el.querySelector(".wback"), hall = named("Hall"), lamp = named("Lamp"), side = () => { const w = wins.at(-1); return [w.side, w.el.offsetLeft, w.el.offsetWidth].join(); };
    close(); openIt(lamp.id); openIt(gate.id); await nap(300); const slot = side(), old = whole(); got.back = [back(gate).ariaLabel, back(gate).disabled]; dbl("Hall]]"); got.back.push(ids(), side() === slot, back(hall).disabled, tray.length, at() === was);
    { const t = win(hall.id).text; t.focus(); t.setSelectionRange(t.value.length, t.value.length); document.execCommand("insertText", false, "\n[[Climb|Attic]]"); const n = t.value.indexOf("Attic") + 1; t.setSelectionRange(n, n); follows(t); }
    const attic = named("Attic"); // (with Ctrl, Back opens a window and leaves this one)
    back(attic).dispatchEvent(new MouseEvent("click", { bubbles: true, ctrlKey: true })); got.apart = [ids(), back(hall).disabled]; shut(hall.id); use(attic.id);
    got.back.push(ids(), hall.text.includes("Climb")); back(attic).click(); got.back.push(ids(), side() === slot); openIt(attic.id); back(hall).click(); got.back.push(ids(), back(gate).disabled);
    // what links here: a passage in the list takes this one's place, and Back returns. With Ctrl it gets a window
    { while (wins.length) shut(wins[0].id); openIt(hall.id); const q = (of) => win(hall.id).el.querySelector(of), list = () => [...q(".pinto").querySelectorAll("[data-from]")]; q(".winto").click(); got.into = [q(".pinto").hidden, list().map((b) => b.textContent).join("; "), list().length === P.filter((p) => links(p.text).some((l) => named(l.to) === hall)).length];
      q(".winto").click(); got.into.push(q(".pinto").hidden); q(".winto").click(); list()[0].click(); got.into.push(ids(), back(gate).disabled); back(gate).click(); got.into.push(ids()); q(".winto").click(); list()[0].dispatchEvent(new MouseEvent("click", { bubbles: true, ctrlKey: true })); got.into.push(ids());
      while (wins.length) shut(wins[0].id); openIt(attic.id); }
    // one that is deleted, or open elsewhere, is passed over, and a window opened anew begins anew
    close(); openIt(gate.id); dbl("Hall]]"); openIt(gate.id); got.back.push(back(hall).disabled); shut(gate.id); got.back.push(back(hall).disabled); lower(hall.id); openIt(hall.id); got.back.push(back(hall).disabled);
    // so does a double click on the map, for the window one was last in; with Ctrl or ⌘ there's one more
    map.setPointerCapture = () => {}; const card = (p, more) => { for (const k of ["down", "up", "down", "up"]) (k === "up" ? map : document.querySelector(".card[data-id='" + p.id + "']")).dispatchEvent(new PointerEvent("pointer" + k, { bubbles: true, button: 0, pointerId: 1, pointerType: "mouse", ...more })); };
    close(); card(gate); got.map2 = [ids(), back(gate).disabled]; card(lamp, { metaKey: true }); got.map2.push(ids()); use(gate.id); card(hall); got.map2.push(ids(), back(hall).disabled, open === hall.id, [...sel].join() === hall.id + "", tray.length); card(lamp); got.map2.push(ids(), open === lamp.id); back(hall).click(); got.map2.push(ids()); }
  close(); openIt(gate.id); win(gate.id).el.querySelector(".wjoin").click(); const over1 = $("join").getBoundingClientRect(), its = map.getBoundingClientRect(); got.over = [Math.abs((over1.left + over1.right) / 2 - (its.left + (its.width - pane()) / 2)) < 3]; const box = $("joinTo"), key = (k, more) => { const e = new KeyboardEvent("keydown", { key: k, bubbles: true, cancelable: true, ...more }); box.dispatchEvent(e); return e.defaultPrevented; };
  got.tab = [box.value, key("Tab")]; box.value = "LL"; got.tab.push(key("Tab", { shiftKey: true }), key("Tab"), box.value, key("Tab")); box.value = "zz"; got.tab.push(key("Tab"), box.value); box.value = "la"; key("Tab"); key("Enter"); got.tab.push(links(gate.text).some((l) => l.to === "Lamp"), $("join").hidden);
  got.names = [win(gate.id).el.querySelector(".wjoin").ariaLabel, !!$("joinGo")];
  close(); fit(); const hall = named("Hall"); openIt(hall.id); const b = () => win(hall.id).el.querySelector(".wmap"), wait = async () => { for (let n = 0; n < 100 && (going.on || !b().disabled); n++) await nap(20); };
  got.map = [b().ariaLabel, b().disabled]; b().click(); await wait(); const q = spotOf(hall); got.map.push(b().disabled, Math.abs(q[0] + q[2] * .5 - gap()) < 2, Math.abs(q[1] + q[3] * .5 - (map.clientHeight + over()) * .5) < 3, open === hall.id);
  view.x += 40; place(); got.map.push(b().disabled); view.x -= 40; place(); got.map.push(b().disabled); hall.x += 50; draw(); got.map.push(b().disabled);
  // where the window hides the map, it goes down so that the passage is seen
  close(); paned(false); map.style.width = "360px"; map.style.flex = "none"; layout(); await nap(300); openIt(hall.id); b().click(); got.small = [!win(hall.id), tray.includes(hall.id)]; for (let n = 0; n < 100 && going.on; n++) await nap(20); const r = spotOf(hall); got.small.push(Math.abs(r[0] + r[2] * .5 - map.clientWidth * .5) < 3);
  return { got: Object.entries(got).map(([k, v]) => k + " " + v.join()) };
`
	var got struct {
		Error string
		Got   []string
	}
	sitePage(t, out, "write", script, &got, "--window-size=1500,900")
	want := []string{
		"plain 1,true,true",
		"open true,false,true,true,true,true,true,true,true,true,3",
		"copied Gate,Gate,min,HR", "tapped Hall,Hall,Gate+Hall,Gate+Hall,Gate=Hall,Gate,Gate+Hall,Gate+Hall,Hall,Hall,Gate=Hall,Gate,Gate,Gate,Gate,Gate,Gate",
		"back Back,true,Lamp+Hall,true,false,0,true,Lamp+Attic,true,Lamp+Hall,true,Lamp+Attic+Gate,true,true,false,true",
		"apart Lamp+Attic+Hall,false", "into false,GateGo in,true,true,Gate,false,Hall,Hall+Gate",
		"map2 Gate,true,Gate+Lamp,Lamp+Hall,false,true,true,0,Hall+Lamp,true,Lamp+Gate",
		"over true",
		"tab Attic,false,false,true,Hall,false,false,zz,true,true",
		"names Link,false",
		"map Show on the tree map,false,true,true,true,true,false,true,false",
		"small true,true,true",
	}
	if got.Error != "" || !reflect.DeepEqual(got.Got, want) {
		t.Errorf("%s\n got %q\nwant %q", got.Error, got.Got, want)
	}
}

// TestWriteYou writes lines the reader says, "You: …": no character is made of
// the word, each is coloured as a choice, and Enter gives the next line to the
// one who spoke last.
func TestWriteYou(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no node")
	}
	out := t.TempDir()
	if b, err := exec.Command("node", "scripts/site.js", out).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	const script = `
  const nap = (n) => new Promise((r) => setTimeout(r, n)), got = {}; while (!run.at) await nap(20);
  await bring(new File([":: StoryData\n{\"format\":\"campfire\",\"start\":\"Gate\"}\n\n:: Gate\n[chat Alice]\nAlice: Hi.\nYou: Yes^Yes, hello."], "gate_en.twee"));
  const gate = named("Gate"); openIt(gate.id); const w = win(gate.id), t = w.text; t.focus(); t.setSelectionRange(t.value.length, t.value.length);
  got.who = [people(gate.text).map((c) => c[0] || c.name || c).join("+"), cast().map((c) => c.name || c[0] || c).join("+"), !!w.el.querySelector("pre .l")];
  t.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", bubbles: true, cancelable: true })); got.enter = [t.value.split("\n").at(-1)];
  got.slip = [Object.keys(slips(gate, "[chat Alice]\nAlice: Hi.\nYou: [voice hum.mp3]", -1)).join(), Object.keys(slips(gate, "[chat Alice]\nAlice: Hi.\nYou: Hm.", -1)).join()];
  // nobody can be added by that name, and many such lines don't slow the typing
  $("bCast").click(); $("castName").value = "You"; $("castNew").requestSubmit(); got.add = [cast().length, folk.size];
  for (let n = 0; n < 600; n++) P.push({ ...gate, id: 1000 + n, title: "P" + n, text: "You: One.\nYou: Two.\nYou: Three.\nYou: Four.\nYou: Five." }); const from = performance.now(); cast(); got.fast = [performance.now() - from < 200];
  return { got: Object.entries(got).map(([k, v]) => k + " " + v.join()) };
`
	var got struct {
		Error string
		Got   []string
	}
	sitePage(t, out, "write", script, &got, "--window-size=1500,900")
	want := []string{"who Alice,Alice,true", "enter Alice: ", "slip 2,", "add 1,0", "fast true"}
	if got.Error != "" || !reflect.DeepEqual(got.Got, want) {
		t.Errorf("%s\n got %q\nwant %q", got.Error, got.Got, want)
	}
}

// TestWriteHops steps through a story by the points where all its routes meet:
// from the start, past the branches, a dead end and a way back, to the furthest
// passage and back again.
func TestWriteHops(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	if b, err := exec.Command("node", "scripts/site.js", out).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	const script = `
  while (!run.at) await new Promise((r) => setTimeout(r, 20)); window.matchMedia = () => ({ matches: true }); // (the map is there at once)
  const at = { Gate: ["Left", "Right"], Left: ["Hall"], Right: ["Hall", "Pit"], Pit: [], Hall: ["Stairs"], Stairs: ["Attic", "Cellar", "Hall"], Attic: ["Roof"], Cellar: ["Coal"], Coal: ["Roof"], Roof: ["Sky"], Sky: [], Lost: ["Sky"] };
  const text = Object.entries(at).map(([n, to], i) => ":: " + n + " {\"position\":\"" + i * 300 + ",0\"}\n" + (i ? "" : "[chat Alice]\n") + "Alice: Here.\n// [[Sky]]\n" + to.map((x) => "[[" + x + "]]\n").join("")).join("\n");
  await bring(new File([":: StoryData\n{\"format\":\"campfire\",\"start\":\"Gate\"}\n\n" + text], "gate_en.twee"));
  const now = () => [...sel].map((n) => by(n).title).join(), go = (id, n) => { const l = []; for (let i = 0; i < n; i++) { $(id).click(); l.push(now()); } return l.join(); }, from = (n) => { sel = new Set([named(n).id]); draw(); }, got = [meets().stops.map((n) => by(n).title).join()], had = whole();
  from("Gate"); got.push(go("bNext", 3), $("toast").hidden); $("bNext").click(); got.push(now(), $("toast").textContent, go("bPrev", 4), $("toast").textContent);
  for (const n of ["Pit", "Stairs", "Coal"]) { from(n); const a = go("bNext", 1); from(n); got.push(n + " " + a + " " + go("bPrev", 1)); }
  from("Lost"); got.push(go("bPrev", 1));
  // with nothing selected it goes on from what is in the middle, and the next one is in view
  shutAll(); const seen = (w, h) => { const b = box(named(now())), x = view.x + b.x * view.z, y = view.y + b.y * view.z; return x >= 0 && y >= 0 && x + b.w * view.z <= w && y + b.h * view.z <= h; }, mid = () => { const M = map.getBoundingClientRect(); return seen(M.width, M.height); };
  { const M = map.getBoundingClientRect(), b = box(named("Attic")); view = { z: 1, x: M.width / 2 - b.cx, y: M.height / 2 - b.cy }; sel = new Set(); draw(); } got.push(go("bNext", 1), mid(), whole() === had);
  // on a phone: from the Play tab, while a choice is aimed, and with a window open, whose map is there once it is closed
  Object.defineProperty(map, "getBoundingClientRect", { value: () => (document.body.classList.contains("play") ? new DOMRect() : new DOMRect(0, 0, 390, 700)) });
  Object.defineProperty(map, "clientWidth", { get: () => (document.body.classList.contains("play") ? 0 : 390) });
  Object.defineProperty(map, "clientHeight", { get: () => 700 }); const there = () => seen(390, 700);
  tab(true); from("Gate"); got.push(go("bNext", 1), there(), document.body.classList.contains("play")); openIt(named("Hall").id); got.push(go("bNext", 1), there(), wins.at(-1).id === named("Roof").id);
  return { got };
`
	var got struct {
		Error string
		Got   []any
	}
	sitePage(t, out, "write", script, &got)
	if want := []any{"Gate,Hall,Roof,Sky", "Hall,Roof,Sky", true, "Sky", "The story goes no further.", "Roof,Hall,Gate,Gate", "This is where the story starts.",
		"Pit Hall Gate", "Stairs Roof Hall", "Coal Roof Hall", "Sky", "Roof", true, true, "Hall", true, false, "Roof", true, true}; !reflect.DeepEqual(got.Got, want) {
		t.Errorf("%s\n got %v\nwant %v", got.Error, got.Got, want)
	}
}

// TestLockedPageExport exports a story that keeps to its skin, as every one does
// unless it says otherwise: the page holds no other skin and only the fonts it
// uses, with their licence, and plays. One whose readers can choose, by the
// switch under the theme, keeps them all.
func TestLockedPageExport(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	if b, err := exec.Command("node", "scripts/site.js", out).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	script := `
  const until = async (f) => { for (let n = 0; !await f(); n++) { if (n > 400) throw new Error("waited for " + f); await new Promise((r) => setTimeout(r, 20)); } };
  await until(() => run.at); let file = null; window.showSaveFilePicker = undefined; URL.createObjectURL = (f) => { file = f; return "#"; }; const got = [], pages = [];
  for (const set of ["skin: paper", "skin: paper\nlock skin: off", "bubbles: soft"]) {
    await bring(new File([` + strconv.Quote(skinStory("SET")) + `.replace("SET", set.split("\nlock")[0])], "gate_en.twee")); await themePanel(); const sw = $("tLock"); if (sw.checked || !$("tName").closest("label").nextElementSibling.contains(sw)) got.push("the switch"); if (set.includes("lock")) sw.click(); if (setting("lock skin") !== (sw.checked ? "off" : "") || sw.checked !== set.includes("lock")) got.push("the setting"); file = null; exportPage(); await until(() => file); const text = await file.text(), z = new DOMParser().parseFromString(text, "text/html").getElementById("packed");
    const s = await new Response(new Blob([Uint8Array.from(atob(z.textContent), (c) => c.charCodeAt(0))]).stream().pipeThrough(new DecompressionStream("deflate-raw"))).text(), of = (a) => { const at = s.indexOf(a); return s.slice(at, s.indexOf("\n};", at)); };
    got.push([(of("\nconst LOOKS = {").match(/\n *\w+: \{ name/g) || []).length, (of("\nconst CHAT_FONTS = {").match(/Chat\w+(?=: \[)/g) || []).join(), s.includes("SIL OPEN FONT LICENSE"), (s.match(/<template id="ph-/g) || []).length, new Set(s.match(/#ph\.\w+(?= \{)/g)).size, new TextEncoder().encode(s.slice(0, s.indexOf("\n<body>\n") + 8)).length === +z.dataset.top].join(" ")); pages.push(text);
  }
  return { got, page: pages[0], sizes: pages.map((p) => p.length) };
`
	var got struct {
		Error string
		Got   []string
		Page  string
		Sizes []int
	}
	sitePage(t, out, "write", script, &got)
	if want := []string{"2 ChatInt true 1 3 true", "19 ChatFig,ChatBri,ChatInt true 19 21 true", "1 ChatFig,ChatBri true 1 3 true"}; !reflect.DeepEqual(got.Got, want) {
		t.Fatalf("%s\n got %q\nwant %q", got.Error, got.Got, want)
	}
	if got.Sizes[0] > got.Sizes[1]-50000 || got.Sizes[2] > got.Sizes[1]-50000 {
		t.Errorf("the pages with one skin are %d and %d bytes, the whole one %d", got.Sizes[0], got.Sizes[2], got.Sizes[1])
	}
	t.Log(got.Sizes)
	watch := `<script>{ let n = 0; const t = setInterval(() => {
  const f = document.querySelector("iframe"), d = f && f.contentDocument || document, cs = d.querySelector("#cs"), said = d.querySelector("#csRows > *");
  if (!said && n++ < 400) return; clearInterval(t); fetch("/result", { method: "POST", body: JSON.stringify([document.title, !!said, !!cs && cs.classList.contains("paper")]) });
}, 50); }</script>`
	var plays []any
	chromePage(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, strings.Replace(got.Page, "<title>", watch+"<title>", 1))
	}), &plays)
	if want := []any{"The gate", true, true}; !reflect.DeepEqual(plays, want) {
		t.Errorf("the page plays as %v, want %v", plays, want)
	}
}

// TestWriteLongStory opens a story of 400 passages in the editor: only the
// passages and lines around view are on the page, plain blocks when far off,
// and moving, dragging, finding and naming work as in a short one.
func TestWriteLongStory(t *testing.T) {
	out := t.TempDir()
	if b, err := exec.Command("node", "scripts/site.js", out).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	script := `
  const text = [":: StoryTitle", "Long", "", ":: StoryData", '{"format":"campfire","start":"Room 0"}', ""];
  for (let n = 0; n < 400; n++) text.push(":: Room " + n + " {\"position\":\"" + (n % 20) * 230 + "," + Math.floor(n / 20) * 190 + "\",\"size\":\"100,100\"}", "Alice: Here is room " + n + ".", n < 399 ? "[[On|Room " + (n + 1) + "]]" : "[ending Out: The last room.]", "");
  localStorage.setItem("campfires-window", "");
  while (!run.at) await new Promise((done) => setTimeout(done, 50)); // (the example has opened)
  await bring(new File([text.join("\n")], "long_en.twee"));
  const got = [], cards = () => $("cards").children.length, paths = () => $("lines").children.length, has = (n) => !!$("cards").querySelector("[data-id='" + named("Room " + n).id + "']"), inView = () => P.every((p) => { const b = box(p), x = view.x + b.x * view.z, y = view.y + b.y * view.z; return x + b.w * view.z < 0 || y + b.h * view.z < 0 || x > map.clientWidth || y > map.clientHeight || !!$("cards").querySelector("[data-id='" + p.id + "']"); });
  view = { x: 0, y: 0, z: 1 }; draw(); got.push(P.length, has(0), has(399), cards() < 60, paths() < 120, inView());
  let ok = true; for (let i = 0; i < 60; i++) { map.dispatchEvent(new WheelEvent("wheel", { bubbles: true, cancelable: true, deltaX: 70, deltaY: 60 })); ok &&= inView() && cards() < 60; } got.push(ok, has(0));
  view = { x: 0, y: 0, z: .1 }; place(); got.push(inView(), $("world").classList.contains("far"), $("cards").querySelectorAll("h3").length); zoom(20, 0, 0); got.push(view.z, $("world").classList.contains("far"), has(0) && $("cards").querySelectorAll("h3").length === cards(), inView());
  const wide = map.style.width, tick = () => new Promise((done) => setTimeout(done, 200)); map.style.width = "200px"; await tick(); openIt(P[0].id); view = { x: 0, y: 0, z: 1 }; draw(); map.style.width = wide; await tick(); got.push(inView()); shut(P[0].id);
  // a passage that is dragged takes its lines along, and nothing else moves
  view = { x: 0, y: 0, z: 1 }; sel.clear(); draw(); const p = named("Room 1"), d = (i) => $("lines").children[i].getAttribute("d"), was = [d(0), d(1), d(2)], c = $("cards").querySelector("[data-id='" + p.id + "']"), e = (el, k, x) => el.dispatchEvent(new PointerEvent("pointer" + k, { bubbles: true, isPrimary: true, pointerId: 1, pointerType: "mouse", buttons: 1, clientX: x, clientY: 90 }));
  map.setPointerCapture = () => {}; const x = p.x; e(c, "down", 300); e(map, "move", 360); got.push(Math.round(p.x - x), $("cards").querySelector("[data-id='" + p.id + "']").style.left === p.x + "px", ...was.map((l, n) => n < 2 !== [...$("lines").children].some((o) => o.getAttribute("d") === l))); e(map, "up", 360);
  // a new name leads on, and is found
  step(); rename(p, "Hall"); draw(); got.push(named("Room 1") === undefined, named("hall") === p, P[0].text.includes("Hall"), faults().size); $("bUndo").click(); got.push(!!named("Room 1"), named("Hall") === undefined);
  // the details of the story have a button of their own
  $("bStory").click(); $("menu").querySelector("[data-t=about]").click(); got.push(!!$("aTitle") && !!$("aBy") && !!$("aLang")); $("bStory").click(); $("menu").querySelector("[data-t=theme]").click(); for (let n = 0; n < 200 && !$("tName"); n++) await new Promise((r) => setTimeout(r, 20)); got.push(!!$("tName"));
  // Info has the story's settings, each at its default until it is changed, and only a changed one is written
  aboutPanel(); { const l = [$("aRemind").value, $("aBusy").value, "[" + (passageOf("StorySettings")?.text || "") + "]"], put = (e, v) => { if (typeof v === "boolean") e.checked = v; else e.value = v; e.onchange({ target: e }); l.push((passageOf("StorySettings")?.text || "").trim().split("\n").join("; ")); };
    put($("aRemind"), "30m, 2h"); put($("aRemind"), "soon"); put($("aRemind"), "off"); put($("aBusy"), "own only"); put($("side").querySelector("[data-k='skip delays']"), true); put($("aRemind"), ""); put($("aBusy"), ""); put($("side").querySelector("[data-k='skip delays']"), false); got.push(l.join(" | ")); }
  return got;`
	var got []any
	sitePage(t, out, "write/", script, &got)
	want := []any{400.0, true, false, true, true, true, true, false, true, true, 0.0, 2.0, false, true, true, true, 60.0, true, true, true, true, true, true, true, 0.0, true, true, true, true, "1h, 24h |  | [] | reminders: 30m, 2h | reminders: 30m, 2h | reminders: off | reminders: off; busy: own only | reminders: off; busy: own only; skip delays: on | busy: own only; skip delays: on | skip delays: on | "}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("\n got %v\nwant %v", got, want)
	}
}

// TestWriteReopen opens published stories in the editor, with a stand-in for
// the library: damaged ones, one that is open already, one pressed twice, and
// ones the library has a newer version of. No text here or there is lost.
func TestWriteReopen(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	cmd := exec.Command("node", "scripts/site.js", out)
	cmd.Env = append(os.Environ(), "LIBRARY=https://stories.test")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	const script = `
  const until = async (f) => { for (let n = 0; !await f(); n++) { if (n > 400) throw new Error("waited for " + f + " " + $("toast").textContent + $("state").textContent); await new Promise((r) => setTimeout(r, 20)); } };
  const real = window.fetch, had = {}, listed = {}, got = {}; let slow = 0, asked = 0; await until(() => run.at);
  const text = (title, words, data = {}, meta = "") => ":: StoryTitle\n" + title + "\n\n:: StoryData\n" + JSON.stringify({ format: "campfire", ...data }) + "\n\n:: Start" + meta + "\n[chat Alice]\nAlice: " + words + "\n";
  const out = async (id, sha, t, changed = 5) => { had[id] = await packed([{ name: id + "_en.twee", blob: new Blob([t]) }]); listed[id] = { id, sha, changed, title: "The " + id, author: "Alice", about: "", genre: "drama", status: "live" }; };
  window.fetch = async (u, o) => { const m = /^https:\/\/stories\.test\/(.+)\/story\.zip$/.exec(String(u)); if (!m) return real(u, o); asked++; if (slow) await new Promise((r) => setTimeout(r, slow)); return had[m[1]] ? new Response(had[m[1]]) : new Response("", { status: 404 }); };
  library.call = async () => ({ name: "Alice", at: "alice", stories: Object.values(listed) });
  const press = async (id) => { await login("Alice"); go(listed[id], true); }, quiet = () => until(() => !opening), opened = async (id) => { await press(id); await quiet(); return $("toast").hidden ? "" : $("toast").textContent; };
  const write = async (words) => { step(); by(start).text += "\nBob: " + words; draw(); await save(); }, all = async () => (await shelf.list()).map((r) => r.web + "|" + r.title + "|" + ["One.", "Two.", "Mine."].filter((w) => r.text.includes(w)).join("")).sort().join();
  // the story that is open is as it was after one that can't be read, and what is wrong in a story's data is passed over
  await load(...blank(), true); await write("Hers."); const hers = rec.id, before = (await shelf.get(hers)).text; await out("odd", "1", ":: StoryData\n{\"format\":\"campfire\"}\n"); got.bad = [await opened("odd"), rec.id === hers, whole() === before, (await shelf.list()).length]; delete listed.odd;
  await out("folk", "1", text("Folk", "One.", { ifid: 5, editor: { folk: 5, vars: [["tea", 3], 7] } }, ' {"size":100,"position":[1],"colour":7}')); got.folk = [await opened("folk"), D.title, extra.size, folk.size, (await shelf.get(hers)).text === before];
  got.lost = await (async () => { await go({ id: "none", title: "" }); return $("toast").textContent; })();
  // the library's own title of it isn't taken for a new name given here
  got.title = [rec.title, rec.webTitle];
  // open already: it stays open, and is still kept
  await write("Mine."); const was = [rec.id, past.length]; got.again = [await opened("folk"), rec.id === was[0], readOnly, past.length === was[1]]; await load(await shelf.get(rec.id), new Map()); await load(rec, media); got.lock = readOnly;
  // pressed twice while it is fetched
  await shelf.drop(rec.id); rec = null; delete listed.folk; await load(await shelf.get(hers), new Map()); await out("gate", "1", text("Gate", "One.")); slow = 300; asked = 0; await press("gate"); await press("gate"); await quiet(); slow = 0; got.twice = [asked, (await shelf.list()).filter((r) => r.web === "gate").length];
  // a newer version, and no change in this browser: it takes the old one's place
  const gate = rec.id; rec.sum = ""; await save(); await out("gate", "2", text("Gate", "Two.")); got.newer = [await opened("gate"), rec.id === gate, whole().includes("Two."), rec.webSha, await all()];
  // the zip saved here is no publishing: changes are still asked about. Yours first, then the library's, with yours beside it
  await write("Mine."); rec.dirty = 0; rec.out = Date.now(); await save(); await out("gate", "3", text("Gate", "One.")); await opened("gate"); $("outOld").click(); await until(() => $("side").hidden); got.yours = [rec.id === gate, whole().includes("Mine."), await all()];
  await opened("gate"); $("outNew").click(); await until(() => rec.id !== gate); await quiet(); got.theirs = [whole().includes("Mine."), await all(), readOnly]; await write("Mine."); got.kept = await all();
  // open in another tab: nothing is changed under it
  const third = rec.id; await load(await shelf.get(hers), new Map()); await out("gate", "4", text("Gate", "Two.")); let free; navigator.locks.request("editor:" + third, () => new Promise((r) => { free = r; })); await until(() => free); await opened("gate"); $("outNew").click(); await quiet(); await until(() => !$("toast").hidden); got.tab = [$("toast").textContent.includes("another tab"), await all()]; free();
  // written while the page still waits for the story's lock: it is kept, as a change that isn't published
  const again = await shelf.get(third), leave = mineTo; mineTo = () => new Promise((r) => setTimeout(() => r(leave()), 300)); const wait = load({ ...again, webDirty: 0 }, new Map()); await until(() => rec.id === third); await write("Late."); await wait; await save(); const late = await shelf.get(third); got.late = [readOnly, late.text.includes("Late."), !!late.webDirty];
  return { got };
`
	var got struct {
		Error string
		Got   map[string]any
	}
	sitePage(t, out, "write", siteLogin+script, &got)
	if got.Error != "" {
		t.Fatal(got.Error)
	}
	want := map[string]any{
		"late": []any{false, true, true},
		"bad":  []any{"There is no passage in it.", true, true, 1.0}, "folk": []any{"Opened. Publish it again to send your changes to the same link.", "Folk", 1.0, 0.0, true},
		"lost": "There is no such story in the library: the link is wrong, or it was taken down.", "title": []any{"Folk", "Folk"},
		"again": []any{"It was in this browser already: this is what you had here.", true, false, true}, "lock": false, "twice": []any{1.0, 1.0},
		"newer":  []any{"The library's newer version is open.", true, true, "2", "gate|Gate|Two.,undefined|My story|"},
		"yours":  []any{true, true, "gate|Gate|Two.Mine.,undefined|My story|"},
		"theirs": []any{false, "gate|Gate|One.,undefined|My story|,|Gate|Two.Mine.", false}, "kept": "gate|Gate|One.Mine.,undefined|My story|,|Gate|Two.Mine.",
		"tab": []any{true, "gate|Gate|One.Mine.,undefined|My story|,|Gate|Two.Mine."},
	}
	for k, w := range want {
		if !reflect.DeepEqual(got.Got[k], w) {
			t.Errorf("%s:\n got %v\nwant %v", k, got.Got[k], w)
		}
	}
}

// TestWriteChats opens chats from the passage's bar: those there are, by
// name, and new ones, private or a group. Each new person has a colour of
// their own, the same in the player.
func TestWriteChats(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	if b, err := exec.Command("node", "scripts/site.js", out).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	const script = `
  const until = async (f) => { for (let n = 0; !await f(); n++) { if (n > 400) throw new Error("waited for " + f); await new Promise((r) => setTimeout(r, 20)); } };
  await until(() => run.at); await load(...blank(), true); const got = [], q = (s) => document.querySelector(".edit " + s), menu = () => q('[aria-label="Switch chat"]').click();
  openIt(start); got.push([...document.querySelectorAll(".ins button")].map((b) => b.ariaLabel).join()); const t = win(start).text; t.setSelectionRange(t.value.length, t.value.length);
  const fresh = (group, name, more) => { menu(); q('[data-chat="new"]').click(); if (group) q('[data-kind="1"]').click(); q('.newchat [name="name"]').value = name; if (more) q('.newchat [name="more"]').value = more; q(".newchat").requestSubmit(); };
  fresh(false, "Zoe"); fresh(true, "Friends"); got.push($("toast").textContent, q(".pchat").hidden, [...document.querySelectorAll(".newchat input[placeholder]")].map((e) => e.placeholder).join("; ")); q('[data-in="0"]').click(); q('.newchat [name="more"]').value = "Bob, alice, Carol"; q(".newchat").requestSubmit();
  fresh(false, "friends"); got.push($("toast").textContent); q(".pchat").hidden = true; menu(); got.push([...q(".pchat").querySelectorAll("[data-chat] span")].map((e) => e.textContent).join()); q('[data-chat="1"]').click(); got.push(t.value);
  const c = cast().map((x) => x.name + x.colour); got.push(c.map((x) => x.split("#")[0]).join(), new Set(c.map((x) => x.split("#")[1])).size);
  t.value = "<<set $lamp = 1>>\n[group Friends: Alice, Bob]\nAlice: Hi.\nBob: Hello.\n[[Hm]]"; t.dispatchEvent(new Event("input")); from(by(start));
  const inside = () => [...document.querySelector(".phone iframe").contentDocument.querySelectorAll(".km .kface rect, .km.kface rect, .kwho .kface rect")].map((r) => r.getAttribute("fill"));
  await until(() => new Set(inside()).size > 1); got.push(cast().slice(0, 2).every((x) => inside().includes(x.colour))); const on = () => !$("facts").hidden; got.push(on()); slim.matches || toFacts(true); got.push(!on()); return { got };
`
	var got struct {
		Error string
		Got   []any
	}
	sitePage(t, out, "write", script, &got)
	if want := []any{"Switch chat,Choice,Media,Wait,If,Set variable", "Who is in the group?", false, "Group name; Bob, Carol", "Friends is a group already. Pick another name.", "Alice,Friends,Zoe",
		"[chat Alice]\nAlice: Hello.\n[chat Zoe]\n[group Friends: Alice, Bob, Carol]\n[group Friends]", "Alice,Zoe,Bob,Carol", 4.0, true, true, false}; !reflect.DeepEqual(got.Got, want) {
		t.Errorf("%s\n got %v\nwant %v", got.Error, got.Got, want)
	}
}

// TestWritePlain checks that the editor's preview plays a plain Twee story, one
// with no chat in it: from a passage, at its place after a change, with what the
// writer set by hand, and that the story isn't marked as a chat story. Its
// lines come one by one, as a chat story's do.
func TestWritePlain(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	if b, err := exec.Command("node", "scripts/site.js", out).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	const script = `
  const until = async (f) => { for (let n = 0; !await f(); n++) { if (n > 400) throw new Error("waited for " + f); await new Promise((r) => setTimeout(r, 20)); } };
  await until(() => run.at); const got = [], doc = () => document.querySelector(".phone iframe").contentDocument, seen = (w) => () => doc().querySelector("#app").innerText.includes(w), shown = () => !doc().querySelector("#app").hidden;
  const press = (w) => [...doc().querySelectorAll("#app button")].find((b) => b.innerText.trim() === w).click(), write = (n, t) => { const p = named(n); step(); p.text = t; draw(); replay(); };
  await bring(new File([":: StoryTitle\nThe lamp\n\n:: Start\n<<silently>><<set $oil = 3, $wick = \"a, long\"; $day = 5>><<endsilently>>The lamp is lit.\n<<choice [[Lift it|Lift]]>> | <<choice [[Walk on|Leave]]>>\n\n:: Lift\n<<if $oil gte 5>>It is heavy.<<else>>It is light.<<endif>>\nAnd warm.\n<<choice [[Put it down|Leave]]>> | <<choice [[Hang it up|Leave]]>>\n\n:: Leave\nIt burns on.\n"], "lamp_en.twee"));
  await until(seen("The lamp is lit.")); await until(() => $("frame").contentWindow.document.querySelectorAll("#app button").length > 1); got.push(shown(), $("sorry").hidden, "format" in D.data, $("facts").innerText.trim().split(/\s+/).join(" "));
  got.push([...vars().values()].map((v) => v.name + ":" + v.kind + ":" + v.set.length).join());
  press("Lift it"); await until(seen("It is light.")); got.push(seen("And warm.")()); await until(seen("And warm.")); got.push(P.find((p) => p.id === run.at).title, run.vars.oil);
  write("Lift", named("Lift").text.replace("And warm.", "And cold.")); await until(seen("And cold.")); got.push(seen("The lamp is lit.")(), P.find((p) => p.id === run.at).title);
  force("oil", 7); await until(seen("It is heavy.")); got.push([run.vars.oil, run.vars.wick, run.vars.day].join());
  // a card shows the words, not the commands
  write("Lift", "<<silently>>Not this.<<endsilently>>It was dark: too dark.\n<<if $oil gte 5>>Bob waits.<<endif>>\n<<choice [[Put it down|Leave]]>> | <<choice [[Hang it up|Leave]]>>"); got.push($("cards").querySelector("[data-id=\"" + named("Lift").id + "\"] p").innerText); begin(named("Leave")); await until(seen("It burns on.")); got.push(seen("The lamp is lit.")());
  run.from = 0; run.forced = {}; write("Start", "[chat Bob]\nBob: A chat now.\n[[Go|Leave]]"); await until(() => run.who === "Bob"); got.push(shown());
  write("Start", "Plain again.\n[[Go|Leave]]"); await until(seen("Plain again.")); got.push(shown());
  try { understood(":: StoryData\n" + JSON.stringify({ format: "Harlowe" }) + "\n\n:: Start\nHi.\n"); got.push("read"); } catch (e) { got.push("refused"); }
  return { got };
`
	var got struct {
		Error string
		Got   []any
	}
	sitePage(t, out, "write", script, &got)
	if want := []any{true, true, false, "oil wick day", "oil:number:1,wick:words:1,day:number:1", false, "Lift", 3.0, true, "Lift", "7,a, long,5", "It was dark: too dark.\nBob waits.", false, false, true, "refused"}; !reflect.DeepEqual(got.Got, want) {
		t.Errorf("%s\n got %v\nwant %v", got.Error, got.Got, want)
	}
}

// TestWriteArrows presses the arrow keys: they go from passage to passage as
// the map lies, with Shift they move it, and neither while somebody types. The
// space bar follows the first choice, and Escape closes the passage.
func TestWriteArrows(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	if b, err := exec.Command("node", "scripts/site.js", out).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	const script = `
  while (!run.at) await new Promise((r) => setTimeout(r, 20));
  const out = [], rest = (ms) => new Promise((r) => setTimeout(r, ms)), key = (type, key, on = document.body, more = {}) => on.dispatchEvent(new KeyboardEvent(type, { key, bubbles: true, cancelable: true, shiftKey: true, ...more })), stopped = async () => { while (going.on) await rest(20); };
  const go = async (name, keys, ms, on, more) => { const was = { ...view }; for (const k of keys) key("keydown", k, on, more); await rest(ms); const x = Math.sign(Math.round(view.x - was.x)), y = Math.sign(Math.round(view.y - was.y)); for (const k of keys) key("keyup", k, on, more); await stopped(); out.push(name + " " + "-=+"[x + 1] + "-=+"[y + 1]); return Math.hypot(view.x - was.x, view.y - was.y); };
  await go("east", ["ArrowRight"], 200); await go("west", ["ArrowLeft"], 200); await go("south", ["ArrowDown"], 200); await go("north", ["ArrowUp"], 200); await go("both", ["ArrowRight", "ArrowDown"], 200);
  // a short press moves it a little, a long one further, and once the key is up it stays where it is
  const a = await go("short", ["ArrowRight"], 0), b = await go("long", ["ArrowRight"], 700); out.push(a > 20 && a < 200, b > a * 2); const at = view.x; await rest(100); out.push(at === view.x);
  // not with another key, in a passage's text, or behind a question
  await go("option", ["ArrowRight"], 100, document.body, { altKey: true }); openIt(P[0].id); await go("text", ["ArrowRight"], 100, win(P[0].id).text); $("sure").showModal(); await go("asked", ["ArrowRight"], 100); $("sure").close();
  // nor on after the window lost the keyboard
  key("keydown", "ArrowRight"); await rest(100); dispatchEvent(new Event("blur")); await stopped(); out.push("blur " + held.size);
  // plain: the next passage that way. The one straight ahead comes before a nearer one aside
  shutAll(); await bring(new File([":: StoryData\n{\"format\":\"campfire\",\"start\":\"Gate\"}\n\n" + Object.entries({ Gate: "0,0", Hall: "600,20", Pit: "300,280", Attic: "0,600", Roof: "1500,600" }).map(([n, at]) => ":: " + n + " {\"position\":\"" + at + "\"}\n" + (n === "Gate" ? "[chat Alice]\n" : "") + "Alice: Here.\n" + ({ Gate: "[[Go in|Hall]]\n[[Look up|Roof]]\n", Hall: "[[Pit]]\n" }[n] || "")).join("\n")], "gate_en.twee"));
  sel = new Set([named("Gate").id]); draw(); const plain = { shiftKey: false }, now = () => [...sel].map((n) => by(n).title).join("+"), step = async (k, more) => { key("keydown", "Arrow" + k, document.activeElement, { ...plain, ...more }); await stopped(); return now(); }, seen = () => { const b = box(named(now())), x = view.x + b.x * view.z, y = view.y + b.y * view.z; return x >= 0 && y >= 0 && x + b.w * view.z <= room() && y + b.h * view.z <= map.clientHeight; };
  for (const k of ["Left", "Right", "Down", "Down", "Right", "Left", "Up"]) out.push(await step(k), seen()); out.push(document.activeElement.dataset.id === String(named(now()).id));
  // the map stays still while the passage shows in full, beside an open one too, and moves for one that doesn't
  { const at = () => [view.x, view.y].map(Math.round).join(), M = $("map").getBoundingClientRect(); view.z = .5; view.x = 60; view.y = over() + 40; sel = new Set([named("Gate").id]); draw(); let was = at(); await step("Right"); await step("Down"); out.push(now(), at() === was); openIt(named("Roof").id); open = 0; sel = new Set([named("Gate").id]); draw(); was = at(); await step("Right"); out.push(now(), at() === was); view.x = 60 - 300; place(); was = at(); await step("Left"); await step("Left"); out.push(now(), at() !== was, seen()); wins.slice().forEach((w) => away(w.id)); view.z = 1; view.x = view.y = 0; sel = new Set([named("Gate").id]); draw(); }
  // straight after the map was moved, too
  key("keydown", "ArrowRight"); await rest(150); key("keyup", "Shift"); await step("Down"); out.push(now(), seen()); await step("Up");
  // one held since Shift was let go changes nothing
  key("keydown", "ArrowRight"); key("keyup", "Shift"); const last = now(); await step("Left", { repeat: true }); out.push(now() === last);
  // the space bar follows the first choice, from the start when nothing is selected, and stays where there is none. The passage's name stands above the map
  const esc1 = (on) => { key("keydown", "Escape", on || document.activeElement, plain); return now() + " and " + ["none", "one"][wins.length]; }, space = async () => { key("keydown", " ", document.activeElement, plain); await stopped(); return now(); };
  shutAll(); sel = new Set(); draw(); out.push(!$("at").textContent); for (let n = 0; n < 4; n++) out.push(await space(), $("at").textContent === now());
  // Escape closes the passage they write in and leaves it selected, then lets go of it, and without one the arrows move the map
  openIt(named("Gate").id); openIt(named("Hall").id); out.push("open " + wins.length); { const n = $("at").getBoundingClientRect(); out.push(wins.every((w) => { const r = w.el.getBoundingClientRect(); return r.bottom <= n.top; })); } win(named("Hall").id).text.focus(); out.push(esc1(), esc1());
  await go("free", ["ArrowRight"], 200, document.body, plain); out.push(now() + "none");
  await go("control", ["ArrowDown"], 200, document.body, { shiftKey: false, ctrlKey: true });
  // what a search finds: down and up go through it, a press shows one on the map, and Enter opens it
  shutAll(); wins.slice().forEach((w) => away(w.id)); search(); $("look").value = "here"; $("look").oninput(); const hit = (k) => { key("keydown", k, document.activeElement, plain); return document.activeElement.querySelector?.("b")?.textContent || document.activeElement.id; };
  $("look").focus(); out.push(hit("ArrowDown"), hit("ArrowDown"), hit("ArrowUp"), hit("ArrowUp"), hit("ArrowDown"), hit("ArrowDown")); document.activeElement.click(); out.push(now() + wins.length); hit("ArrowDown"); hit("Enter"); out.push(now() + wins.length, document.activeElement === win(named("Pit").id)?.text);
  // its two buttons: one shows it on the map, the other opens it
  shutAll(); wins.slice().forEach((w) => away(w.id)); const two = (n, k) => { $("hits").children[n].querySelector(k).click(); out.push(now() + wins.length); }; two(0, "[data-show]"); { const b = $("hits").children[1].querySelector("[data-go]"), c = () => b.dispatchEvent(new MouseEvent("click", { bubbles: true, detail: 1 })); c(); c(); out.push(now() + wins.length); } out.push($("hits").querySelectorAll("button").length === 2 * $("hits").children.length);
  // with Command, or Alt where there is none: up to the start, down to the furthest ending from here, and to the sides the common points and checkpoints
  shutAll(); await bring(new File([":: StoryData\n{\"format\":\"campfire\",\"start\":\"Gate\"}\n\n" + Object.entries({ Gate: "[chat Alice]\nAlice: Here.\n[[Hall]]\n[[Pit]]", Hall: "Alice: Hall.\n[[Attic]]", Attic: "[checkpoint Up here]\nAlice: Attic.\n[[Yard]]", Pit: "Alice: Pit.\n[[Yard]]\n[[Hole]]", Hole: "Alice: Dark.\n[ending Lost]", Yard: "Alice: Out.\n[[Pond]]\n[[Gate]]", Pond: "Alice: Wet.\n[[Road]]", Road: "Alice: Home.\n[ending Home]" }).map(([n, x], i) => ":: " + n + " {\"position\":\"" + i * 400 + ",0\"}\n" + x + "\n").join("\n")], "yard_en.twee"));
  const leap = async (from, k, more) => { if (from) { sel = new Set([named(from).id]); open = 0; draw(); } key("keydown", "Arrow" + k, document.body, { shiftKey: false, ...more }); await stopped(); return now(); }, cmd = { metaKey: true }, alt = { altKey: true };
  out.push(await leap("Pond", "Up", cmd), await leap("", "Down", alt), await leap("Hole", "Down", cmd), await leap("Pit", "Down", cmd), "right", await leap("Gate", "Right", cmd), await leap("", "Right", alt), await leap("", "Right", cmd), "left", await leap("Road", "Left", cmd), await leap("", "Left", cmd), await leap("", "Left", alt), "pit", await leap("Pit", "Right", cmd), await leap("Pit", "Left", cmd), seen());
  // from a button at the side and from the preview too, where the browser would go back a page; the map's plain arrows aren't for those. A story opened next has no passage touched last
  { const b = $("side").appendChild(document.createElement("button")), f = $("frame").contentDocument.body, hit = (on, more) => !on.dispatchEvent(new KeyboardEvent("keydown", { key: "ArrowLeft", bubbles: true, cancelable: true, ...more }));
    sel = new Set([named("Attic").id]); draw(); out.push("side " + hit(b, alt) + " " + now(), hit(b, {})); sel = new Set([named("Attic").id]); draw(); out.push("preview " + hit(f, cmd) + " " + now(), hit(f, {})); b.remove(); lay(whole()); draw(); toMap(); out.push(now()); }
  return { out: out.join() };`
	var got struct{ Error, Out string }
	sitePage(t, out, "write", script, &got, "--window-size=1500,900")
	if want := "east -=,west +=,south =-,north =+,both --,short ==,long -=,true,true,true,option ==,text ==,asked ==,blur 0,Gate,true,Hall,true,Pit,true,Attic,true,Roof,true,Attic,true,Gate,true,true,Pit,true,Hall,true,Gate,true,true,Attic,true,true,true,Gate,true,Hall,true,Pit,true,Pit,true,open 2,true,Hall and one, and one,free -=,none,control =-,Gate,Hall,Gate,look,Gate,Hall,Hall0,Pit1,true,Gate0,Hall1,true,Gate,Road,Hole,Road,right,Attic,Yard,Road,left,Yard,Attic,Gate,pit,Yard,Gate,true,side true Gate,false,preview true Gate,false,Gate"; got.Error != "" || got.Out != want {
		t.Errorf("%s\n got %s\nwant %s", got.Error, got.Out, want)
	}
}

// TestWriteShortcuts presses the shortcuts: with Control, or by themselves. In a
// text, copy, paste and undo stay the text's own. A double click zooms.
func TestWriteShortcuts(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	if b, err := exec.Command("node", "scripts/site.js", out).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	const script = `
  localStorage.setItem("campfires-window", ""); while (!run.at) await new Promise((r) => setTimeout(r, 20));
  const out = [], rest = (ms) => new Promise((r) => setTimeout(r, ms)), press = (key, more = { ctrlKey: true }, on = document.body) => { const e = new KeyboardEvent("keydown", { key, bubbles: true, cancelable: true, ...more }); on.dispatchEvent(e); return e.defaultPrevented; };
  const head = () => (panels().length ? $(panels().at(-1)).querySelector("h2")?.textContent : "shut"), off = () => shutAll();
  for (const k of ["c", "v", "m"]) { out.push(press(k), head()); off(); }
  out.push(press("f"), head(), document.activeElement === $("look")); off(); $("bStory").click(); const first = $("menu").querySelector("button"); first.focus(); press("ArrowDown", {}, first); out.push(document.activeElement === $("menu").querySelectorAll("button")[1]); off();
  // another alphabet's letter counts by its key
  out.push(press("\u0441", { ctrlKey: true, code: "KeyC" }), head()); off();
  const n = P.length; press("n", {}); press("n", { altKey: true }); out.push(P.length - n); press("z"); out.push(P.length - n); press("Z", { ctrlKey: true, shiftKey: true }); out.push(P.length - n); press("z"); press("z"); press("y"); out.push("again " + (P.length - n)); press("z");
  const folded = () => document.body.classList.contains("fold"); press("P", { shiftKey: true }); out.push(folded()); press("p"); out.push(folded());
  sel = new Set([start]); open = 0; draw(); press("ArrowRight", { altKey: true }); out.push(sel.has(start)); press("ArrowLeft", { altKey: true }); out.push(sel.has(start));
  // in a text
  openIt(P[0].id); const t = win(P[0].id).text, had = P.length; t.focus(); out.push(t.spellcheck, t.lang === D.lang); t.setSelectionRange(0, 3); out.push(press("c", undefined, t), press("v", undefined, t), press("n", {}, t), press("P", { shiftKey: true }, t), press("ArrowLeft", undefined, t), head(), P.length - had); out.push(press("m", undefined, t), head()); off();
  // with nothing marked, C goes from the text to the map, and back to that passage once nothing is selected
  t.focus(); t.setSelectionRange(0, 0); out.push("map " + press("t", { altKey: true }, t), document.activeElement === t, [...sel].join() === P[0].id + ""); sel = new Set(); open = 0; draw(); press("t", { altKey: true }); out.push([...sel].join() === P[0].id + "");
  // twice on the empty map: closer, and with Shift away again. The open passage stays
  HTMLElement.prototype.setPointerCapture = () => {}; const at = { bubbles: true, pointerId: 9, pointerType: "mouse", button: 0, clientX: map.getBoundingClientRect().left + 30, clientY: map.getBoundingClientRect().bottom - 90 }, click = (more) => { for (const k of ["pointerdown", "pointerup"]) map.dispatchEvent(new PointerEvent(k, { ...at, ...more })); };
  await rest(500); const z = view.z; click(); click(); out.push(view.z > z); await rest(500); out.push(wins.length); click({ shiftKey: true }); click({ shiftKey: true }); out.push(Math.abs(view.z - z) < .001); await rest(500); out.push(wins.length); click(); await rest(500); out.push("up " + wins.length + ", down " + tray.length);
  // Minimise all puts them in the bar and brings them back as they stood, with what Back goes to; one opened meanwhile ends that
  // the live preview is a window too: furthest right, and the others make room for it. It can be closed, but not minimised
  { const v = $("live"), l = [], edge = () => Math.max(...wins.map((w) => w.el.offsetLeft + w.el.offsetWidth)), chips = () => $("tray").querySelectorAll("[data-up]").length, had = !document.body.classList.contains("fold");
    paned(true); while (wins.length) shut(wins[0].id); openIt(P[1].id); openIt(P[0].id); for (const w of row) w.side = RIGHT; layout(); const next = () => edge() === map.clientWidth - pane() - GAP && edge() < v.offsetLeft; l.push(v.offsetLeft + v.offsetWidth === map.clientWidth - GAP, next()); $("bPlay").click(); l.push(v.offsetWidth, edge() === map.clientWidth - GAP, chips()); paned(true); l.push(next());
    canvas(); l.push(v.offsetWidth > 200, wins.length, chips(), $("tray").lastChild.getAttribute("aria-label")); canvas(); l.push(v.offsetWidth > 200, wins.length); $("bPlay").click(); l.push(playing()); $("bPlay").click(); l.push(v.offsetWidth > 200); paned(had); out.push("preview " + l.join(" ")); }
  { const bare = () => $("tray").querySelector("[data-bare]"), at = () => row.map((w) => w.id + "/" + w.side + "/" + w.past).join() + ":" + open; openIt(P[1].id); win(P[0].id)?.past.push(P[2].id); use(P[0].id); const was = at(), l = []; bare().click(); l.push(wins.length, tray.length, bare().getAttribute("aria-label")); bare().click(); l.push(at() === was, tray.length, bare().getAttribute("aria-label"));
    bare().click(); openIt(P[0].id); l.push(wins.length, bare().getAttribute("aria-label")); bare().click(); $("tray").querySelector("[data-x='" + P[0].id + "']").click(); l.push("left " + tray.length); lower(P[1].id); tucked = null; bare().click(); l.push("back " + wins.length);
    // the button stands last, after all that is minimised; with little room only their colours, by name in the tip
    for (const w of [...wins]) lower(w.id); while (P.length < 9) add(); for (const p of P.slice(0, 9)) { openIt(p.id); lower(p.id); } const all = [...$("tray").children]; l.push("in all " + all.length + " with the button at " + all.indexOf(bare()), $("tray").className); const wide = map.style.width; map.style.width = "420px"; layout(); const box = $("tray").getBoundingClientRect(), dot = $("tray").querySelector("[data-up]"); l.push($("tray").className, dot.offsetWidth, dot.dataset.tip === by(+dot.dataset.up).title, box.right <= $("zoom").getBoundingClientRect().left); map.style.width = wide;
    // which window twice on a passage opens in is as the settings say, on a narrow page the same one until it is chosen, and the other way with Ctrl or ⌘
    l.push(apart({}), apart({ metaKey: true })); localStorage.setItem("campfires-window", "new"); l.push(apart({}), apart({ ctrlKey: true })); localStorage.removeItem("campfires-window");
    const kept = P.slice(2).map((p) => p.id); tray = []; P = P.filter((p) => !kept.includes(p.id) || p.id === kept[0]); sel = new Set(); openIt(P[0].id); draw(); out.push("canvas " + l.join(" ")); }
  // who goes back into the passage at once keeps it, and the preview's shortcut leaves them in its text
  openIt(P[0].id); click(); openIt(P[0].id); await rest(500); const w = win(P[0].id).text; w.focus(); press("p", undefined, w); out.push("left " + wins.length, document.activeElement === w); press("p", undefined, w);
  // a selection left in it doesn't hold the shortcut back, and a panel closes the menu
  w.select(); w.blur(); $("bStory").click(); out.push(press("c"), head(), $("menu").hidden); off();
  // Tab goes round the open passages, from the map to the first of them, and stays the browser's own on a button
  const [one, two] = P; wins.slice().forEach((w) => away(w.id)); document.activeElement?.blur(); out.push(press("Tab", {})); openIt(one.id); openIt(two.id); const text = () => row.findIndex((w) => w.text === document.activeElement), tabs = (more = {}) => { press("Tab", more, document.activeElement); return text() + (open === row[text()]?.id ? "ok" : "no"); };
  document.activeElement?.blur(); out.push(tabs(), tabs(), tabs(), tabs({ shiftKey: true }), tabs({ shiftKey: true }), press("Tab", {}, row[0].el.querySelector(".min"))); away(two.id); win(one.id).text.focus(); out.push(press("Tab", {}, document.activeElement));
  // in a passage: between its name and its text, play from it, and join it
  const name = win(one.id).el.querySelector(".name"), it = () => (document.activeElement === name ? "name" : document.activeElement === win(one.id).text ? "text" : "none"); for (const k of ["r", "R", "e"]) { press(k, undefined, document.activeElement); out.push(it()); } press("e", undefined, document.activeElement); name.focus(); out.push(press("Tab", {}, name), it()); name.focus(); out.push(press("Tab", { shiftKey: true }, name), it()); win(one.id).text.focus();
  press("e", undefined, document.activeElement); name.select(); document.execCommand("insertText", false, "Renamed"); press("Enter", {}, name); out.push(it(), by(one.id).title); let played = 0; win(one.id).el.querySelector(".wplay").addEventListener("click", () => played++); out.push(press("s", undefined, document.activeElement), played, it(), press("l", undefined, document.activeElement), joining === one.id); joined();
  // from the map, the same letters export the story; R is the browser's own there
  const files = [], save = window.showSaveFilePicker; saveAs = (kind) => { files.push(kind); return false; }; const typed = win(one.id).text; typed.blur(); out.push(press("r", {}), press("r")); press("e"); for (let n = 0; !files.length && n < 200; n++) await rest(20); await rest(50); out.push(files.join("+"), press("o")); await rest(200); out.push(head()); off(); window.showSaveFilePicker = save;
  // the browser's zoom is the map's, in a text too
  const was = view.z, field = win(one.id).text; out.push(press("=", undefined, field), view.z > was, press("-", undefined, field), Math.abs(view.z - was) < .001, press("0"), press("=", {}, field)); fit();
  // from the preview too; and nothing behind a question
  const inner = $("frame").contentWindow; out.push(press("c", undefined, inner.document.body), head()); off(); $("sure").showModal(); out.push(press("c"), head()); $("sure").close();
  return { out: out.join() };`
	var got struct{ Error, Out string }
	sitePage(t, out, "write", script, &got, "--window-size=1500,900")
	if want := "true,Characters,true,Variables,true,Pictures and sounds,true,Search,true,true,true,Characters,1,0,1,again 1,true,false,false,true,true,true,false,false,false,false,false,shut,0,true,Pictures and sounds,map true,false,true,true,true,1,true,1,up 1, down 0,preview true true 0 true 0 true true 0 2 Restore all true 2 false true,canvas 0 2 Restore all true 0 Minimise all 1 Minimise all left 1 back 1 in all 10 with the button at 9  dots 38 true true false true true false,left 1,true,true,Characters,true,false,0ok,1ok,0ok,1ok,0ok,false,false,name,text,name,true,text,false,name,text,Renamed,true,1,text,true,true,false,false,page,true,My stories,true,true,true,true,true,false,true,Characters,false,shut"; got.Error != "" || got.Out != want {
		t.Errorf("%s\n got %s\nwant %s", got.Error, got.Out, want)
	}
}

// TestWriteKeyboard checks that a passage's window ends above the keyboard of a
// touch screen, with the buttons under its text in view.
func TestWriteKeyboard(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	if b, err := exec.Command("node", "scripts/site.js", out).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	var got struct {
		Error string
		Out   []string
	}
	sitePage(t, out, "write", `
  const out = [], media = window.matchMedia.bind(window); window.matchMedia = (q) => (q === "(pointer:coarse)" ? { matches: true } : media(q));
  for (let n = 0; n < 100 && !(P.length && run.who); n++) await new Promise((r) => setTimeout(r, 50));
  openIt(P[0].id); const e = win(P[0].id).el, bottom = (q) => e.querySelector(q).getBoundingClientRect().bottom; win(P[0].id).text.focus();
  $("tabs").style.display = "none"; // (as a style for touch screens only does)
  for (const left of [420, 250, 170]) {
    Object.defineProperty(visualViewport, "height", { value: left, configurable: true }); visualViewport.dispatchEvent(new Event("resize")); await new Promise((r) => setTimeout(r, 50));
    out.push([bottom(".ins") <= left, bottom(".code") <= e.querySelector(".ins").getBoundingClientRect().top, e.querySelector(".code").clientHeight > 40].join());
  }
  delete visualViewport.height; visualViewport.dispatchEvent(new Event("resize")); out.push(document.body.style.height + (e.querySelector(".head").offsetHeight > 0));
  // the bar at the bottom goes while the keyboard is there, and the window has its room; so too where the page itself is made shorter
  const rest = () => new Promise((r) => setTimeout(r, 80)), bar = () => ["tray", "state", "zoom"].map((n) => $(n).offsetHeight > 0).join() + "," + (map.clientHeight - over() - high()); await rest(); out.push(bar());
  Object.defineProperty(visualViewport, "height", { value: 560, configurable: true }); visualViewport.dispatchEvent(new Event("resize")); await rest(); out.push(bar());
  delete visualViewport.height; visualViewport.dispatchEvent(new Event("resize")); await rest(); out.push(bar());
  const tall = innerHeight; Object.defineProperty(window, "innerHeight", { value: 560, configurable: true }); Object.defineProperty(visualViewport, "height", { value: 560, configurable: true }); dispatchEvent(new Event("resize")); await rest(); out.push($("zoom").offsetHeight + "");
  document.activeElement.blur(); await rest(); out.push(($("zoom").offsetHeight > 0) + "");
  await new Promise((r) => setTimeout(r, 1300)); win(P[0].id).text.focus(); await rest(); out.push(($("zoom").offsetHeight > 0) + ""); return { out };`, &got, "--window-size=1180,1000")
	if want := []string{"true,true,true", "true,true,true", "true,true,true", "true", "true,true,true,78", "false,false,false,16", "true,true,true,78", "0", "true", "true"}; got.Error != "" || !reflect.DeepEqual(got.Out, want) {
		t.Errorf("%s got %q, want %q", got.Error, got.Out, want)
	}
}

// TestWriteDrafts keeps the editor's stories in an author's account: another
// device's changes come in, a change on both asks which stays, and a story
// deleted comes back. A small stand-in plays the library.
func TestWriteDrafts(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	cmd := exec.Command("node", "scripts/site.js", out)
	cmd.Env = append(os.Environ(), "LIBRARY=https://stories.test")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	got := map[string]any{}
	sitePage(t, out, "write", `
  const until = async (f) => { for (let n = 0; n < 400; n++) { const x = await f(); if (x) return x; await new Promise((r) => setTimeout(r, 25)); } throw new Error("never: " + f); };
  await until(() => run.at); const got = {}, rows = new Map(), bits = new Map(), real = library.call, no = (status) => Object.assign(new Error("no " + status), { status });
  library.call = async (at, path, who, m, ...more) => {
    if (path !== "draft") return m.do === "me" ? { name: "Alice", at: "alice" } : m.do === "mine" ? { stories: [], gone: [], passkeys: [] } : real(at, path, who, m, ...more);
    if (m.do === "drafts") return { drafts: [...rows].map(([id, r]) => ({ id, ...r, main: r.files[0] })), used: 0, most: 1e8 };
    const r = rows.get(m.id); if ((r ? r.rev : 0) !== m.rev) throw no(409);
    if (m.do === "bin") r.gone = Date.now(); if (m.do === "unbin") r.gone = 0;
    if (m.do !== "draft") return { rev: ++r.rev };
    const missing = m.files.map((f) => f.name).filter((n) => !bits.has(n)); if (missing.length) return { at: "k", missing };
    rows.set(m.id, { rev: m.rev + 1, changed: Date.now(), gone: 0, head: m.head, files: m.files.map((f) => f.name) }); return { rev: m.rev + 1 };
  };
  library.putBit = async (at, key, name, data) => { bits.set(name, data); }; library.getBit = async (at, who, name) => bits.get(name) || Promise.reject(no(404));
  let rowId; const add = async (line) => { P[0].text += "\n" + line; await flush(); }, at = (k) => [...document.querySelectorAll("#mine button")].find((b) => b.dataset[k] === rowId), clouds = () => [...document.querySelectorAll("[data-cloud]")].map((b) => b.className).join();
  await load(shelf.record(":: StoryTitle\nThe gate\n\n:: Start\n[chat Bob]\nBob: Hello?\n", "gate_en.twee"), new Map([["a.png", new Blob([new Uint8Array([1, 2, 3])])]]), true);
  await add("Bob: One"); await stories(); const told = () => [...document.querySelectorAll("[data-cloud]")].map((b) => b.getAttribute("aria-label")).join(); got.out = clouds() + told();
  const seed = await crypto.subtle.importKey("raw", new Uint8Array(32), "HKDF", false, ["deriveKey", "deriveBits"]), who = { by: "Alice", spki: new Uint8Array(1), seed };
  await account.enter({ who }); await drafts.sync(); await stories(); got.first = clouds() + told(); const id = rowId = rec.id; got.files = bits.size;
  got.locked = ![...bits.values()].some((b) => new TextDecoder().decode(b).includes("Hello")) && !rows.get(id).head.includes("gate");

  // another device: the same story, changed there
  const vault = await passkey.vault(who), pack = async (s) => new Uint8Array(await new Response(new Blob([s]).stream().pipeThrough(new CompressionStream("deflate-raw"))).arrayBuffer());
  const there = async (line) => { const r = rows.get(id), old = new Uint8Array(await new Response(new Blob([await vault.open(bits.get(r.files[0]))]).stream().pipeThrough(new DecompressionStream("deflate-raw"))).arrayBuffer()), x = JSON.parse(new TextDecoder().decode(old)); x.text = x.text.replace("Bob: One", "Bob: One\n" + line); x.changed = Date.now(); const b = await vault.shut(await pack(JSON.stringify(x))), name = "n" + r.rev; bits.set(name, b); rows.set(id, { ...r, rev: r.rev + 1, files: [name, ...r.files.slice(1)] }); };
  await there("Bob: Two"); await drafts.sync(); got.pulled = rec.text.includes("Bob: Two") && !readOnly; got.media = media.size;
  await add("Bob: Here"); await there("Bob: There"); await drafts.sync(); got.asked = drafts.of(id); (await until(() => document.querySelector('[data-which="both"]'))).click(); await until(() => drafts.of(id) === "ok" && $("side").hidden); await drafts.sync();
  got.both = (await shelf.list()).map((r) => (r.id === id ? "same" : "new") + /Here/.test(r.text) + /There/.test(r.text)).sort().join(); got.kept = rows.size;
  await stories(); at("drop").click(); (await until(() => [...document.querySelectorAll("button")].find((b) => b.textContent === $t("Delete") && b.offsetParent))).click(); await until(() => rows.get(id).gone); const gone = await until(() => document.querySelector("[data-back]")), left = gone.textContent; gone.click(); await until(() => !rows.get(id).gone && at("open")); got.back = left.includes("30 days") && !(await shelf.get(id));
  at("open").click(); await until(() => rec && rec.id === id && rec.text.includes("There")); got.again = media.size;
  // written on while it is sent, then deleted while it is sent, and deleted there while it is written on here
  const put = library.putBit; let mid = null; library.putBit = async (...x) => { const f = mid; mid = null; if (f) await f(); return put(...x); };
  mid = async () => { P[0].text += "\nBob: Late"; await flush(); }; await add("Bob: Soon"); await drafts.sync(); got.late = drafts.of(id); await drafts.sync(); got.late += drafts.of(id);
  rows.get(id).gone = 1; rows.get(id).rev++; const rowsWere = library.call; library.call = async (at, path, who, m, ...more) => { const r = await rowsWere(at, path, who, m, ...more); if (m.do === "drafts" && mid) { const f = mid; mid = null; await f(); } return r; };
  mid = async () => { P[0].text += "\nBob: Wait"; await flush(); }; await drafts.sync(); await drafts.sync(); got.stays = !!(await shelf.get(id)) && !rows.get(id).gone;
  // asked about one version, answered when there is another
  await add("Bob: Mine"); await there("Bob: A"); await drafts.sync(); const shown = drafts.asked(id).row.rev; await there("Bob: B"); await drafts.choose(id, "here", shown); got.newer = drafts.of(id) + (rows.get(id).rev - shown); await drafts.choose(id, "here", shown + 1); got.newer += drafts.of(id);
  const other = (await shelf.list()).find((r) => r.id !== id).id, had = rows.get(id).files.length; await add("Bob: Last"); library.call = rowsWere; mid = async () => { drafts.dropped(id, () => shelf.drop(id)); await until(async () => !(await shelf.get(id))); }; await drafts.sync(); await until(() => rows.get(id).gone); got.whole = rows.get(id).files.length === had;
  // written on after another tab deleted it: it is kept with its files. And one that is deleted while it is opened doesn't open
  await load(shelf.record(":: Start\nTwo tabs\n", "tabs_en.twee"), new Map([["b.png", new Blob([new Uint8Array(4)])]]), true); await add("One"); const tabs = rec.id; await shelf.drop(tabs); await add("Two"); got.tabs = (await shelf.files(tabs)).size;
  const old = await shelf.get(tabs); rec = null; await shelf.drop(tabs); await load(old, new Map()); got.tabs += rec.id !== tabs && !(await shelf.get(tabs)) ? " closed" : " open";
  // opened as it was a moment before another device's version came
  const newer = await shelf.get(other); await shelf.keep({ ...newer, text: newer.text + "Bob: Newest\n", changed: Date.now() }, new Map()); rec = null; await load(newer, new Map()); got.newest = rec.text.includes("Newest");
  // what one author kept here at the log out isn't the next one's
  rec = null; await load(await shelf.get(other), await shelf.files(other)); await drafts.claim(); await shelf.keep(shelf.record(":: Start\nHi\n", "own_en.twee"), new Map()); rows.clear();
  await account.enter({ who: { by: "Bob", spki: new Uint8Array(2), seed } }); await drafts.sync(); got.next = drafts.of(other) + rows.has(other) + rows.size; await account.enter({ who }); rows.clear(); await drafts.sync(); got.next += drafts.of(other);
  // the dialog at the log out says so when there are older versions, which no account has
  const leaving = async () => { $("account").click(); [...document.querySelectorAll(".accMenu button")].find((b) => b.textContent === $t("Log out")).click(); const d = await until(() => [...document.querySelectorAll("dialog[open]")].find((x) => x.querySelector(".both"))), b = [...d.querySelectorAll(".both button")].map((x) => x.textContent).join(), older = d.textContent.includes("Their older versions are stored only in this browser."); d.close(); await until(() => !d.isConnected || !d.open); await new Promise((r) => setTimeout(r, 50)); return b + older; };
  for (const r of await drafts.mine()) await shelf.past.drop(r.id); got.leave = await leaving(); const [first1] = await drafts.mine(); await shelf.past.add(first1, new Map(), true); got.leave += " " + await leaving();
  got.mine = (await drafts.mine()).length; await drafts.clear(); got.cleared = (await shelf.list()).length; got.rows = rows.size;
  return got;`, &got)
	want := map[string]any{"out": "outThe gate: Saved in this browser only", "first": "okThe gate: Saved to your account", "leave": "Keep local copies,Delete local copiesfalse Keep local copies,Delete local copiestrue", "files": 2.0, "locked": true, "pulled": true, "media": 1.0, "asked": "ask", "both": "newtruefalse,samefalsetrue", "kept": 2.0, "back": true, "again": 1.0, "late": "waitok", "stays": true, "newer": "ask1ok", "whole": true, "newest": true, "tabs": "1 closed", "next": "offfalse1ok", "mine": 1.0, "cleared": 1.0, "rows": 1.0}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %v\nwant %v", got, want)
	}
}

// TestWriteSaved checks what the button at the top right tells of where the open
// story is kept: its icon, its look and its words.
func TestWriteSaved(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	cmd := exec.Command("node", "scripts/site.js", out)
	cmd.Env = append(os.Environ(), "LIBRARY=https://stories.test")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	got := map[string]string{}
	sitePage(t, out, "write", `
  for (let n = 0; !run.at && n < 400; n++) await new Promise((r) => setTimeout(r, 25));
  const got = {}, k = $("kept"), is = (at, says = "", broken = "") => { cloud.of = () => at; cloud.why = () => says; Object.defineProperty(cloud, "broken", { value: broken, configurable: true }); };
  const see = (n) => { tell(); got[n] = [Object.keys(ICON).find((i) => k.querySelector("path").getAttribute("d") === ICON[i]), ["bad", "warn", "idle"].filter((c) => k.classList.contains(c)).join(), k.getAttribute("aria-label"), $("state").className].join("|"); };
  is("wait"); stored = false; see("new"); stored = true; see("wait"); is("out"); see("out"); is("off"); see("off"); is("ok"); see("ok"); is("ask"); see("ask");
  is("wait", "", "no line"); see("line"); is("bad", "It is too large."); see("large"); is("ok"); trouble = "NOT saved"; see("trouble"); readOnly = true; see("tab"); return got;`, &got)
	want := map[string]string{
		"new": "disk|idle|Nothing to save yet|", "wait": "cloudwait||Saving to your account …|",
		"out": "disk||Saved in this browser only|", "off": "disk||Saved in this browser only|",
		"ok": "cloudok||Saved to your account|", "ask": "cloudbad|warn|Changed on two devices. Press to choose|",
		"line":    "cloudoff|warn|Saved in this browser only. Couldn't reach your account|",
		"large":   "cloudoff|warn|Saved in this browser only. It is too large.|",
		"trouble": "diskbad|bad|NOT saved|bad", "tab": "padlock|warn|Read only: open in another tab|warn",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %v\nwant %v", got, want)
	}
}

// Every icon that the editor's buttons ask for is there.
func TestWriteIcons(t *testing.T) {
	page, err := os.ReadFile("site/write.html")
	if err != nil {
		t.Fatal(err)
	}
	code, err := os.ReadFile("site/write.js")
	if err != nil {
		t.Fatal(err)
	}
	_, icons, _ := strings.Cut(string(code), "const ICON = {")
	icons, _, _ = strings.Cut(icons, "};")
	asked := regexp.MustCompile(`data-i="(\w+)"|\bib\("(\w+)"`).FindAllStringSubmatch(string(page)+string(code), -1)
	if len(asked) < 20 {
		t.Fatalf("only %d icons found", len(asked))
	}
	for _, m := range asked {
		if name := m[1] + m[2]; !regexp.MustCompile(`[ {,]` + name + `: "M`).MatchString(icons) {
			t.Errorf("no icon %q", name)
		}
	}
}

// TestWriteHold checks "Vars survive restarts" in the editor's preview
// section: off at first, and once ticked the next restart begins with the
// variables as they last were, also in a plain Twee story, while an edit
// played on in place counts nothing twice; it is saved nowhere.
func TestWriteHold(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	if b, err := exec.Command("node", "scripts/site.js", out).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	const script = `
  const until = async (f) => { for (let n = 0; !await f(); n++) { if (n > 350) throw new Error("waited for " + f + " " + $("sorry").textContent); await new Promise((r) => setTimeout(r, 20)); } };
  await until(() => run.at); const got = [], doc = () => $("frame").contentWindow.document, said = (of) => doc().querySelector(of).textContent.match(/Count \d+/g)?.pop(), hold = $("survive"), quiet = () => new Promise((r) => setTimeout(r, 400));
  const next = async (of, n) => { try { await until(() => said(of) === "Count " + n); await quiet(); await until(() => !run.busy && said(of)); } catch (e) { /* told below */ } got.push(said(of)); };
  got.push(lit("survive"), lit("skip"));
  await load(...blank(), true); const p = by(start), box = "#csMsgs"; step(); p.text = "[set n + 1]\n[chat Alice]\nAlice: Count $n\n[[On|End]]\n[[Off|End]]"; remake(p); named("End").text = "[ending Done: Bye.]"; draw(); await save();
  begin(); await next(box, 1); begin(); await quiet(); await next(box, 1);
  hold.click(); await quiet(); await next(box, 1); begin(); await next(box, 2); p.text += "\n// a note"; draw(); await save(); await quiet(); await next(box, 2);
  begin(); await next(box, 3); const tap = async (words) => { const b = () => [...doc().querySelectorAll("button")].find((b) => b.getClientRects().length && words.test(b.textContent)); await until(b); b().click(); };
  await tap(/^\W*On$/); await tap(/again/i); await next("#cs", 4);
  hold.click(); begin(); await next(box, 1); await save(); got.push(/hold|survive/i.test(JSON.stringify([rec, D])));
  await bring(new File([":: Start\n<<set $n = $n + 1>>\nCount $n\n\n[[Go|Two]]\n\n:: Two\nCount 0\n"], "plain.twee")); await until(() => run.at); begin(); await next("#app", 1);
  hold.click(); begin(); await next("#app", 2); begin(); await next("#app", 3);
  return got;
`
	var got []any
	sitePage(t, out, "write", script, &got, "--window-size=1500,900")
	if want := []any{false, true, "Count 1", "Count 1", "Count 1", "Count 2", "Count 2", "Count 3", "Count 4", "Count 1", false, "Count 1", "Count 2", "Count 3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// TestWriteAnew restarts the passage that plays: its variables, visits and
// the passage before are again what they were as the story came to it, also
// after an edit, while Start over goes back to the story's start.
func TestWriteAnew(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	if b, err := exec.Command("node", "scripts/site.js", out).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	const script = `
  const until = async (f) => { for (let n = 0; !await f(); n++) { if (n > 350) throw new Error("waited for " + f + " " + $("sorry").textContent); await new Promise((r) => setTimeout(r, 20)); } };
  await until(() => run.at); const got = [], doc = () => $("frame").contentWindow.document, quiet = () => new Promise((r) => setTimeout(r, 500)); let box = "#csMsgs";
  const all = () => doc().querySelector(box).textContent.match(/Count \d+ visit \d+ after \w+|Hello/g) || [], tell = async (why, n = 1) => { await quiet(); await until(() => !run.busy && all().length >= n); await quiet(); got.push(why + ": " + all().join(", ")); };
  const tap = async (words) => { const b = () => [...doc().querySelectorAll("button")].find((b) => b.getClientRects().length && words.test(b.textContent)); await until(b); b().click(); await quiet(); };
  const story = (open) => ":: Start\n" + open + "Hello\n[[Go in|Hall]]\n[[Stay|End]]\n\n:: Hall\n<<set $n = $n + 1>>" + (open ? "Alice: " : "") + "Count $n visit <<print visited()>> after <<print previous()>>.\n[[Round|Hall]]\n[[Out|End]]\n\n:: End\nBye\n";
  const play = async (text) => {
    await bring(new File([text], "hall.twee")); await until(() => run.at); begin(); await tell("start"); await tap(/Go in/); await tap(/Round/); await tell("twice round", 3);
    $("anew").click(); await tell("anew"); $("anew").click(); await tell("anew again"); got.push(by(run.at).title);
    named("Hall").text += "\n"; draw(); await save(); await quiet(); await tell("edited"); await tap(/Round/); await tell("on", 2); $("again").click(); await tell("over"); got.push(by(run.at).title);
  };
  await play(story("[chat Alice]\nAlice: ")); box = "#app"; await play(story(""));
  return got;
`
	var got []string
	sitePage(t, out, "write", script, &got, "--window-size=1500,900")
	want := []string{"start: Hello", "twice round: Hello, Count 1 visit 1 after Start, Count 2 visit 2 after Hall", "anew: Count 2 visit 2 after Hall", "anew again: Count 2 visit 2 after Hall", "Hall", "edited: Count 2 visit 2 after Hall", "on: Count 2 visit 2 after Hall, Count 3 visit 3 after Hall", "over: Hello", "Start"}
	want = append(want, want...) // the chat story, then the plain one
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestWriteAnewChat restarts a passage that two chats lead to: in the one it
// was come to from, also from its part after a pause, and with a variable set
// by hand; with the passage gone the story starts clean.
func TestWriteAnewChat(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	if b, err := exec.Command("node", "scripts/site.js", out).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	const script = `
  const until = async (f) => { for (let n = 0; !await f(); n++) { if (n > 350) throw new Error("waited for " + f + " " + $("sorry").textContent); await new Promise((r) => setTimeout(r, 20)); } };
  await until(() => run.at); const got = [], doc = () => $("frame").contentWindow.document, quiet = () => new Promise((r) => setTimeout(r, 500)), box = "#csMsgs";
  const all = () => doc().querySelector(box).textContent.match(/Count \d+ visit \d+ after \w+|Hello/g) || [];
  const tap = async (words) => { const b = () => [...doc().querySelectorAll("button")].find((b) => b.getClientRects().length && words.test(b.textContent)); await until(b); b().click(); await quiet(); };
  await bring(new File([":: Start\n[chat Alice]\nAlice: Hello\n[[One|Hall]]\n[[Two|Yard]]\n\n:: Yard\n[group Den: Alice, Bob]\nBob: Hello\n[[On|Hall]]\n[[Off|End]]\n\n:: Hall\nAlice: Count $n visit 0 after a.\n[[delay 2s]]\nAlice: Well?\n[[Yes|End]]\n[[No|End]]\n\n:: End\n[ending Out]\n\n:: StoryInit\n<<set $n = 1>>\n"], "two.twee"));
  await until(() => run.at); begin(); await tap(/Two/); await tap(/^\W*Den/); await tap(/^\W*On$/); await until(() => run.at === named("Hall").id && all().length > 1); force("n", 5); await quiet();
  for (let i = 0; i < 2; i++) { $("anew").click(); await until(() => !run.busy && all().length === 1); await quiet(); got.push([run.who, run.been.chat, by(run.at).title, $("anew").disabled, ...all()].join()); }
  const hall = named("Hall"); rename(hall, "Room"); draw(); await quiet(); got.push(String(run.been.id === hall.id)); begin(named("End"), run.came); await quiet(); step(); remove([named("End").id]); await quiet(); got.push(String(run.been));
  return got;
`
	var got []string
	sitePage(t, out, "write", script, &got, "--window-size=1500,900")
	if want := []string{"Den,Den,Hall,false,Count 5 visit 0 after a", "Den,Den,Hall,false,Count 5 visit 0 after a", "true", "null"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestWritePanels opens the panels beside each other: each is as tall as what
// is in it, none covers another, and their rows put a character or a variable
// into the passage in use or copy its name.
func TestWritePanels(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	if b, err := exec.Command("node", "scripts/site.js", out).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	const script = `
  while (!run.at) await new Promise((r) => setTimeout(r, 20));
  const got = {}, rest = (ms = 60) => new Promise((r) => setTimeout(r, ms)), rect = (n) => $(n).getBoundingClientRect(), names = () => panels().sort().join(), all = ["bCast", "bVars", "bFiles", "bFind"];
  const cover = () => { const l = ["live", ...panels()].map(rect).filter((q) => q.width), M = map.getBoundingClientRect(); return l.some((a, i) => a.bottom > M.bottom - 70 || a.left < 0 || l.some((b, j) => j > i && a.left < b.right && b.left < a.right && a.top < b.bottom && b.top < a.bottom)); };
  const snug = (n) => { const s = $(n), last = s.lastElementChild.getBoundingClientRect(); return s.scrollHeight <= s.clientHeight && Math.abs(rect(n).bottom - last.bottom - 16) < 2; };
  lay(":: StoryData\n{\"format\":\"campfire\",\"start\":\"Gate\"}\n\n:: Gate\n[chat Alice]\nAlice: Hi.\nYou: Hello.\n[set torch]\n[[Go on|Path]]\n\n:: Path\n[if torch]\nAlice: Light.\n[end if]"); extra.set("dog", "words"); P[0].colour = COLOURS[2]; draw(); await rest(); paned(true); openIt(P[0].id);
  $("bCast").click(); await rest(); got.one = [names(), snug("pCast"), $("bCast").getAttribute("aria-pressed"), $("bPlay").getAttribute("aria-pressed"), cover()].join();
  for (const b of all.slice(1)) $(b).click(); await rest(200); got.all = [names(), cover(), snug("pCast"), wins.every((w) => w.el.offsetLeft + w.el.offsetWidth <= Math.min(...panels().map((n) => $(n).offsetLeft)))].join();
  // into the passage: a character on a line of its own, a variable where the cursor is
  const t = win(P[0].id).text, press = (panel, row, what) => $(panel).querySelectorAll(".person")[row].querySelector("[data-" + what + "]").click(), say = "Alice: Hi."; let at = t.value.indexOf(say) + say.length; t.setSelectionRange(at, at);
  press("pCast", 0, "put"); got.put = [t.value.includes("Alice: Hi.\nAlice: \n"), document.activeElement === t].join(); press("pVars", 0, "put"); got.within = t.value.includes("\nAlice: $dog\n");
  let copied = []; Object.defineProperty(navigator, "clipboard", { configurable: true, value: { writeText: async (x) => { copied.push(x); } } }); press("pCast", 0, "copy"); press("pVars", 1, "copy"); await rest(); got.copy = copied.join();
  // they follow what is written, but nothing half typed in one is lost
  t.focus(); step(); t.value += "\nBob: Me too."; t.dispatchEvent(new Event("input", { bubbles: true })); await rest(700); got.follow = $("pCast").querySelectorAll(".person").length; $("castName").value = "Car"; t.value += "\nDave: And me."; t.dispatchEvent(new Event("input", { bubbles: true })); await rest(700); got.half = $("castName").value; $("castName").value = "";
  // the colour of a passage in what a search finds
  $("look").value = "gate"; $("look").oninput(); got.colour = $("hits").querySelector("i").style.getPropertyValue("--c") === tint(P[0]);
  // its buttons leave the cursor in the passage, and the wheel scrolls it; what is typed in one moves no other
  const press2 = (what, type) => !$("pCast").querySelector(what).dispatchEvent(new type[0](type[1], { bubbles: true, cancelable: true })), M = [MouseEvent, "mousedown"]; got.keeps = [press2("[data-put]", M), press2("[data-copy]", M), press2(".name", M), press2(".name", [WheelEvent, "wheel"])].join();
  { const at = () => ["pCast", "pVars", "pFiles"].map((n) => rect(n).left).join(), was = at(); let same = true; for (const q of ["", "a", "gate", "zz"]) { $("look").value = q; $("look").oninput(); await rest(); same &&= at() === was && panels().length === 4; } got.still = same; }
  // a name that is still being changed is copied as it is then, and one with an @ goes in as it is
  { const n = $("pCast").querySelector(".name"), c = $("pCast").querySelector("[data-copy]"); n.focus(); n.select(); document.execCommand("insertText", false, "@lice"); copied = []; c.click(); await rest(); $("pCast").querySelector("[data-put]").click(); got.renamed = [copied.join(), P[0].text.includes("@lice: Hi."), win(P[0].id).text.value.split("\n").includes("@lice: ")].join(); }
  $("bVars").click(); await rest(); got.shut = names(); { const r = map.getBoundingClientRect(), tap = () => { for (const k of ["pointerdown", "pointerup"]) map.dispatchEvent(new PointerEvent(k, { bubbles: true, button: 0, pointerId: 7, clientX: r.left + 6, clientY: r.bottom - 90 })); }; HTMLElement.prototype.setPointerCapture = () => {}; side("Theme", "<p>Paper</p>"); await rest(); got.tap = [names()]; tap(); await rest(); got.tap.push(names(), $("side").hidden); tap(); await rest(); got.tap.push(names()); } $("bPlay").click(); await rest(200); got.play = [playing(), $("bPlay").getAttribute("aria-pressed")].join(); got.fold = cover(); map.style.width = "600px"; layout(); $("bVars").click(); await rest(); got.narrow = names(); map.style.width = ""; layout(); shutAll(); got.none = names();
  // my stories: each with its own picture, or the fire
  { const c = document.createElement("canvas"); c.width = c.height = 8; const b = await new Promise((r) => c.toBlob(r)); for (const n of ["One", "Two"]) { const x = shelf.record(":: Start\nAlice: Hi.", "a.twee"); x.title = n; await shelf.keep(x, new Map(n === "One" ? [["icon.png", b]] : [])); } await stories(); await rest(300); got.pics = [...$("mine").querySelectorAll(".shelf")].filter((e) => /^(One|Two)/.test(e.textContent)).map((e) => e.querySelector("b").textContent + " " + e.querySelector(".thumb").firstElementChild?.tagName.toLowerCase()).sort().join(); shutAll(); }
  // on the map: who speaks, the reader too, as soon as the story has two characters: the reader is not counted
  const faces = () => [...$("cards").children].map((c) => [...c.querySelectorAll("footer .face")].map((f) => f.getAttribute("aria-label")).join("+")).join(); lay(":: StoryData\n{\"format\":\"campfire\",\"start\":\"Gate\"}\n\n:: Gate\n[chat Alice]\nAlice: Hi.\nYou: Hello.\n[[Path]]\n\n:: Path\nAlice: Light."); draw(); got.two = faces(); P[0].text = "[chat Alice]\nAlice: Hi.\n[[Path]]"; draw(); got.alone = faces(); P[0].text = "[chat Alice]\nAlice: Hi.\n[[Go on|Path]]"; draw(); got.answer = faces(); P[1].text = "[chat Bob]\nBob: Light."; draw(); got.both = faces();
  return Object.fromEntries(Object.entries(got).map(([k, v]) => [k, String(v)]));`
	want := map[string]string{"one": "pCast,true,true,true,false", "all": "pCast,pFiles,pFind,pVars,false,true,true", "put": "true,true", "within": "true", "copy": "Alice,$torch", "follow": "2", "half": "Car", "colour": "true", "keeps": "true,true,false,false", "still": "true", "renamed": "@lice,true,true", "play": "false,false", "pics": "One img,Two svg",
		"shut": "pCast,pFiles,pFind", "tap": "pCast,pFiles,pFind,side,pCast,pFiles,pFind,true,pCast,pFiles,pFind", "fold": "false", "narrow": "pVars", "none": "", "two": ",", "alone": ",", "answer": ",", "both": "Alice+You, the reader,Bob"}
	got := map[string]string{}
	sitePage(t, out, "write", script, &got, "--window-size=1900,1100")
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q\nwant %q", got, want)
	}
}

// The live preview is resized by its edges, its width and height each on its
// own, at most to the room there is. The page fills the phone in any shape and
// never gets smaller than a small phone's. A double click brings the usual
// size back.
func TestWritePreviewSize(t *testing.T) {
	out := t.TempDir()
	if err := exec.Command("node", "scripts/site.js", out).Run(); err != nil {
		t.Fatal(err)
	}
	script := `
  while (!run.at) await new Promise((r) => setTimeout(r, 20));
  HTMLElement.prototype.setPointerCapture = () => {}; const got = [], rest = () => new Promise((r) => setTimeout(r, 80)), wide = () => $("live").offsetWidth, phone = document.querySelector(".phone");
  const drag = async (way, x, y) => { const g = document.querySelector(".grip[data-way=" + way + "]"), at = (type, x, y) => g.dispatchEvent(new PointerEvent(type, { bubbles: true, cancelable: true, isPrimary: true, pointerId: 1, clientX: x, clientY: y })); at("pointerdown", 500, 500); at("pointermove", 500 + x, 500 + y); at("pointerup", 500 + x, 500 + y); await rest(); };
  // the page fills the phone; shape: the phone's height by its width
  const fits = () => { const f = $("frame").getBoundingClientRect(), p = phone.getBoundingClientRect(); return Math.abs(f.width - p.width + 14) < 2 && Math.abs(f.height - p.height + 14) < 2 && p.bottom <= $("live").getBoundingClientRect().bottom; };
  const size = () => [wide(), $("hold").offsetHeight].join("x"), shape = () => { const p = phone.getBoundingClientRect(); return (p.height / p.width).toFixed(2); }, page = () => [$("frame").offsetWidth, $("frame").offsetHeight].join("x");
  await rest(); got.push([size(), fits(), shape()]); await drag("x", -40, 0); got.push([size(), fits(), localStorage.getItem("campfires-preview"), map.style.getPropertyValue("--pane")]);
  await drag("y", 0, -200); got.push([size(), fits(), page()]); await drag("xy", -100, 90); got.push([size(), fits()]);
  await drag("x", -300, 0); got.push([size(), fits(), page()]); await drag("xy", 900, -900); got.push([size(), fits()]);
  await drag("y", 0, 3000); got.push([$("live").getBoundingClientRect().bottom <= map.getBoundingClientRect().bottom - 70, fits()]); await drag("y", 0, -5000);
  const g = $("gripX"), key = async (k) => { g.dispatchEvent(new KeyboardEvent("keydown", { key: k, bubbles: true, cancelable: true })); await rest(); }; await key("ArrowLeft"); await key("ArrowDown"); got.push([size(), g.getAttribute("aria-valuenow") === String(Math.round(phone.getBoundingClientRect().width))]);
  g.dispatchEvent(new MouseEvent("dblclick", { bubbles: true })); await rest(); got.push([size(), localStorage.getItem("campfires-preview"), shape()]);
  // with too little room for it, the size of the side that isn't moved is kept as it was
  keepSize([600, 3000]); await rest(); await key("ArrowLeft"); got.push([localStorage.getItem("campfires-preview"), $("hold").offsetHeight < 1500]); keepSize([3000, 500]); await rest(); await key("ArrowDown"); got.push([localStorage.getItem("campfires-preview"), wide() < 1500]);
  // panels under it are laid out again when only its height changes
  keepSize([348, 400]); await rest(); $("bCast").click(); await rest(); const cast = () => $("pCast").getBoundingClientRect(), under = cast().top > $("live").getBoundingClientRect().bottom; keepSize([348, 1300]); await rest(); got.push([under, cast().bottom <= innerHeight, cast().height > 48]); $("pCast").hidden = true;
  // two fingers on the page in the phone, or a pinch on a trackpad, make it larger and smaller, and it keeps its shape
  keepSize(0); await rest(); const w = $("frame").contentWindow, log = w.document.body, tip = (id, y) => new w.Touch({ identifier: id, target: log, screenX: 100, screenY: y }), two = (type, ...y) => log.dispatchEvent(new w.TouchEvent(type, { bubbles: true, cancelable: true, touches: y.map((v, id) => tip(id, v)) })), pinch = async (a, z) => { two("touchstart", 200 - a, 200 + a); const kept = two("touchmove", 200 - z, 200 + z); two("touchend", 200); await rest(); return kept; }, full = () => Math.round(phone.getBoundingClientRect().width);
  const kept = await pinch(100, 60); got.push([full(), shape(), kept, localStorage.getItem("campfires-preview")]); await pinch(60, 100); got.push([full(), wide()]); keepSize([300, 300]); await rest(); await pinch(100, 80); got.push([full(), $("hold").offsetHeight]);
  keepSize(0); await rest(); log.dispatchEvent(new w.WheelEvent("wheel", { bubbles: true, cancelable: true, ctrlKey: true, deltaY: 20 })); await rest(); await new Promise((r) => setTimeout(r, 300)); got.push([full(), LIVE.own[1]]); keepSize(0); await rest();
  return got.map(String);`
	var got []string
	sitePage(t, out, "write", script, &got, "--window-size=1600,1500")
	want := []string{"377x803,true,2.13", "417x803,true,417x803,431px", "417x603,true,403x589", "517x693,true", "817x693,true,803x679", "160x240,true", "true,true", "180x260,true", "377x803,,2.13", "620x3000,true", "3000x520,true", "true,true,true",
		"226,2.13,false,226x0", "377,377", "240,240", "309,0"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Desktop mode puts the theme's room and phone around the preview, which
// plays on in the same page: a theme's own drawing, its dark one, a story's
// rules for the phone, and the plain phone where the story has its own colours
// and the theme only a room. Clicks reach the phone, Escape closes it on the
// room only, and the editor behind can't be reached meanwhile.
func TestWriteDesktopMode(t *testing.T) {
	out := t.TempDir()
	if err := exec.Command("node", "scripts/site.js", out).Run(); err != nil {
		t.Fatal(err)
	}
	script := `
  const until = async (f) => { for (let n = 0; n < 300 && !f(); n++) await new Promise((r) => setTimeout(r, 30)); }, got = [], ph = (host = "room") => $(host).shadowRoot.querySelector("#ph"), inner = () => $("frame").contentWindow;
  const play = async (more, files = []) => { while (run.busy) await new Promise((r) => setTimeout(r, 30)); await bring(new File([":: StoryData\n{\"format\":\"campfire\",\"start\":\"Gate\"}\n\n:: StorySettings\n" + more + "\n\n:: Gate\n[chat Alice]\nAlice: Hi.\n[[Go in|Hall]]\n\n:: Hall\nAlice: Dark.\n[ending Home: Bob is home.]\n"], "gate_en.twee")); for (const [n, x] of files) media.set(n, x); await show(true); while (run.busy) await new Promise((r) => setTimeout(r, 30)); };
  const key = (on, k, w = window) => on.dispatchEvent(new w.KeyboardEvent("keydown", { key: k, code: "Key" + k.toUpperCase(), bubbles: true, cancelable: true })), fits = () => { const f = $("frame").getBoundingClientRect(), g = ph().querySelector(".phglass").getBoundingClientRect(); return ["x", "y", "width", "height"].every((k) => Math.abs(f[k] - g[k]) < 1); };
  await until(() => run.at && !run.busy); $("pull").click(); await play("skin: brick\nmode: light"); await until(() => by(run.at)?.title === "Gate"); await new Promise((r) => setTimeout(r, 400)); inner().mark = 1; const small = $("frame").getBoundingClientRect().width; $("desk").click(); await until(desked); got.push([desked(), ph().className, ph("foreground").className, fits(), document.activeElement.id, $("map").inert, ph().querySelectorAll(".phback>*").length > 0, ph("foreground").querySelectorAll(".phfront>*").length > 0]);
  await until(() => inner().document.querySelector(".kopt")); const c = inner().document.querySelector(".kopt").getBoundingClientRect(), f = $("frame").getBoundingClientRect(); got.push(document.elementFromPoint(f.x + c.x + c.width / 2, f.y + c.y + c.height / 2).id); inner().document.querySelector(".kopt").click(); await until(() => by(run.at)?.title === "Hall"); got.push(by(run.at).title);
  const many = P.length; key(inner().document.body, "Escape", inner()); got.push(desked()); key($("room"), "n"); got.push(P.length === many); key($("room"), "Escape"); got.push([desked(), document.activeElement.id, $("map").inert, $("room").hidden, Math.abs($("frame").getBoundingClientRect().width - small) < 1, inner().mark]);
  await play("skin: brick\nmode: dark", [["skin.css", new Blob([".phone-case { background: rgb(4, 5, 250); }\n@media (prefers-color-scheme: light) { .phone-case { background: rgb(9, 9, 9); } }"], { type: "text/css" })]]); $("desk").click(); await until(desked); await until(() => getComputedStyle(ph().querySelector(".phback")).backgroundColor === "rgb(4, 5, 250)"); got.push([ph().className, getComputedStyle(ph().querySelector(".phback")).backgroundColor, document.styleSheets[0].cssRules.length > 0]); $("roomNo").click(); got.push(desked()); media.clear();
  await play("skin: whazzup\nmode: light"); $("desk").click(); await until(desked); got.push(ph().className); $("roomNo").click(); await play("skin: whazzup\nmode: light\nlight background: aabbcc"); $("desk").click(); await until(desked); got.push(ph().className); $("roomNo").click();
  return got.map(String);`
	var got []string
	sitePage(t, out, "write", script, &got, "--window-size=1400,900")
	want := []string{"true,brick on,brick on,true,room,true,true,true", "frame", "Hall", "true", "true", "false,desk,false,true,true,1", "brick on dark,rgb(4, 5, 250),true", "false", "whazzup on", "plain on"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Link, above a passage's text, lets its target be picked on the map: the
// pointer is a crosshair until then. A narrow map hides the passage's window
// for that, a wide one keeps it.
func TestWritePick(t *testing.T) {
	out := t.TempDir()
	if err := exec.Command("node", "scripts/site.js", out).Run(); err != nil {
		t.Fatal(err)
	}
	const script = `
  while (!run.at) await new Promise((r) => setTimeout(r, 20));
  lay(":: StoryData\n{\"format\":\"campfire\",\"start\":\"Gate\"}\n\n:: Gate\n[chat Alice]\nAlice: Hi.\n[[Path]]\n\n:: Path\nAlice: Light.\n\n:: Well\nBob: Wet."); draw();
  const got = [], card = (n) => $("cards").querySelector("[data-id=\"" + named(n).id + "\"]"), look = () => { const w = win(named("Gate").id).el; return [getComputedStyle(map).cursor.startsWith("url("), getComputedStyle(card("Well")).cursor.startsWith("url("), getComputedStyle(w).display !== "none"].join(); };
  openIt(named("Gate").id); got.push(look()); const t = win(named("Gate").id).text; t.focus(); t.setSelectionRange(0, 0);
  const link = () => win(named("Gate").id).el.querySelector(".wjoin").click(); link(); got.push(look(), !!joining, $("join").hidden); joined(); got.push(look());
  link(); joined(named("Well")); got.push(look(), links(named("Gate").text).map((l) => l.to).join());
  return got.map(String);`
	for size, picking := range map[string]string{"1400,900": "true,true,true", "520,900": "true,true,false"} {
		var got []string
		sitePage(t, out, "write", script, &got, "--window-size="+size)
		want := []string{"false,false,true", picking, "true", "false", "false,false,true", "false,false,true", "Path,Well"}
		if strings.Join(got, "|") != strings.Join(want, "|") {
			t.Errorf("%s: got %q, want %q", size, got, want)
		}
	}
}

// The language is in the account's menu, in the editor as on the site's other
// pages: the story is saved before the page is left for another language, and
// the page stays if that fails. A site without accounts has a button for it.
func TestWriteLanguageMenu(t *testing.T) {
	const press = `
  const until = async (f) => { for (let n = 0; !f(); n++) { if (n > 300) throw new Error("waited for " + f); await new Promise((r) => setTimeout(r, 30)); } }, got = [], kept = () => localStorage.getItem("campfires-language") || "", shown = (e) => !e.hidden;`
	const menu = press + `
  const top = document.getElementById("account"), list = document.getElementById("accountMenu"), row = () => list.querySelector("[aria-label^='Language:']"); top.click();
  got.push([row().textContent, row().getAttribute("aria-label"), !document.getElementById("language")].join()); row().click(); got.push([list.querySelectorAll("button[lang]").length, document.activeElement.lang, shown(list)].join());
  list.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape" })); got.push([shown(list), document.activeElement.id].join());
  top.click(); got.push(!!row()); row().click(); list.querySelector("[lang=en]").click(); got.push([shown(list), kept()].join());`
	run := func(page, script, library string, want ...string) {
		t.Helper()
		out := t.TempDir()
		cmd := exec.Command("node", "scripts/site.js", out)
		cmd.Env = append(os.Environ(), "LIBRARY="+library)
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, b)
		}
		var got []string
		sitePage(t, out, page, script+"\n  return got.map(String);", &got, "--lang=en-US")
		if strings.Join(got, "|") != strings.Join(want, "|") {
			t.Errorf("%s: got %q, want %q", page, got, want)
		}
	}
	all := []string{"LanguageEn,Language: English,true", "8,en,true", "false,account", "true", "false,en"}
	run("stories", menu, "https://stories.test", all...)
	run("write", `while (!run.at) await new Promise((r) => setTimeout(r, 20));`+menu+`
  step(); by(start).text += "\nAlice: Over here."; draw(); got.push(await chooseLanguage.first(), (await shelf.get(rec.id)).text.includes("Over here."));
  trouble = "No room left."; await chooseLanguage("de"); got.push($("toast").textContent, kept(), location.pathname);`, "https://stories.test",
		append(all, "true", "true", "No room left.", "en", "/write/")...)
	run("write", press+`
  await until(() => run.at); const b = document.querySelector("#language button"), list = document.getElementById("languageMenu"); b.click(); got.push([b.textContent, shown(list), list.children.length, document.activeElement.lang].join());
  list.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape" })); got.push([shown(list), document.activeElement === b, !document.getElementById("account")].join());`, "", "En,true,8,en", "false,true,true")
}

// A passage's window is as tall as its text and some white space, and two of
// them stand one under the other only while each has that. A drag puts one
// under another, or beside it. In a search the names come first.
func TestWriteStack(t *testing.T) {
	out := t.TempDir()
	if err := exec.Command("node", "scripts/site.js", out).Run(); err != nil {
		t.Fatal(err)
	}
	script := `
  while (!run.at) await new Promise((r) => setTimeout(r, 20));
  const got = {}, rest = (ms = 80) => new Promise((r) => setTimeout(r, ms)); HTMLElement.prototype.setPointerCapture = () => {};
  lay(":: StoryData\n{\"format\":\"campfire\",\"start\":\"Gate\"}\n\n:: Gate\n[chat Alice]\nAlice: Hi, the well.\n[[Path]]\n\n:: Path\nAlice: Light.\n[[Well]]\n\n:: Well\nBob: Wet." + "\nBob: Drip.".repeat(60)); draw(); paned(false); map.style.width = "1600px"; map.style.height = "1000px"; await rest(150);
  const [gate, path, well] = P.map((p) => p.id), at = (n) => { const w = win(n); return w ? [w.el.offsetLeft, w.el.offsetTop, w.el.offsetHeight] : []; };
  const free = (n) => { const t = win(n).text, was = t.style.cssText; t.style.cssText += ";inset:auto;height:0"; const h = t.scrollHeight; t.style.cssText = was; return t.parentNode.offsetHeight - h; };
  const under = (a, b) => { const x = at(a), y = at(b); return x[0] === y[0] && y[1] >= x[1] + x[2]; }, spare = (...l) => l.every((n) => free(n) >= 46);
  openIt(gate); await rest(); got.short = [at(gate)[2] < 600, spare(gate)].join(); openIt(path); await rest(); got.under = [under(gate, path), spare(gate, path), stacks().length].join();
  // a long text has the whole height, and nothing stands under it
  openIt(well); await rest(); got.long = [win(well).high, at(well)[1] === at(gate)[1], at(well)[2] > 800, stacks().length, under(gate, path)].join(); shut(well); await rest();
  // written full, it grows, and the other one goes beside it before a line of white space is lost
  const t = win(gate).text; t.focus(); let kept = true, moved = 0; for (let k = 1; k < 24; k++) { t.value += "\nAlice: More."; t.dispatchEvent(new Event("input", { bubbles: true })); await rest(20); kept &&= win(gate).high ? spare(gate) : stacks().length === 2; if (!moved && stacks().length === 2) moved = k; } got.grows = [kept, moved > 2, wins.length, spare(path), document.activeElement === t].join();
  // a drag by the toolbar: under it is no place while there's no white space for it, and it is again when the text is short
  const drag = async (n, x, y) => { const e = win(n).el, b = e.querySelector(".top"), r = b.getBoundingClientRect(), ev = (type, X, Y) => b.dispatchEvent(new PointerEvent("pointer" + type, { bubbles: true, pointerId: 5, isPrimary: true, button: 0, clientX: X, clientY: Y })), M = map.getBoundingClientRect(), dx = x - e.offsetLeft, dy = y - e.offsetTop; ev("down", r.left, r.top); for (let k = 1; k <= 6; k++) ev("move", r.left + dx * k / 6, r.top + dy * k / 6); ev("up", r.left + dx, r.top + dy); await rest(); };
  await drag(path, at(gate)[0], 560); got.full = [under(gate, path), stacks().length].join(); t.value = "Alice: Hi."; t.dispatchEvent(new Event("input", { bubbles: true })); await rest(); got.shrinks = [at(gate)[2] < 600, stacks().length].join();
  await drag(path, at(gate)[0], 460); got.put = [under(gate, path), row.length].join(); await drag(gate, at(path)[0], 480); got.swap = under(path, gate); await drag(gate, at(path)[0] + 700, at(path)[1]); got.out = [stacks().length, at(gate)[1] === at(path)[1]].join();
  // too low for two: beside each other or in the bar, never without white space
  await drag(gate, at(path)[0], 480); map.style.height = "640px"; layout(); got.low = [stacks().length === 2 && wins.length === 2, spare(gate, path)].join(); map.style.width = "500px"; layout(); got.phone = [wins.length, wins[0].high].join();
  // wherever a passage is opened: in the place of the last one, or in a window of its own as the gear menu says, and with Ctrl the other way
  map.style.width = "1600px"; map.style.height = "1000px"; layout(); while (wins.length) shut(wins[0].id); openIt(gate); await search(); $("look").value = "drip"; $("look").oninput(); const hit = $("hits").querySelector("[data-go]"), key = (more) => hit.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", bubbles: true, ...more })), names = () => wins.map((w) => by(w.id).title).sort().join("+");
  const ways = []; for (const own of ["", "new"]) { localStorage.setItem("campfires-window", own); for (const more of [{}, { ctrlKey: true }, { metaKey: true }]) { while (wins.length) shut(wins[0].id); openIt(gate); key(more); ways.push(names()); } }
  localStorage.setItem("campfires-window", "new"); while (wins.length) shut(wins[0].id); openIt(gate); sel = new Set([path]); draw(); const pen = $("bar").querySelector("[data-do=edit]"); pen.click(); ways.push(names()); shut(path); sel = new Set([path]); draw(); pen.dispatchEvent(new MouseEvent("click", { bubbles: true, ctrlKey: true })); ways.push(names()); localStorage.removeItem("campfires-window"); got.ways = ways.join();
  $("look").value = "well"; $("look").oninput(); got.found = [...$("hits").querySelectorAll("b")].map((b) => b.textContent).join();
  // a drag on the map, or by a window's frame, selects no text; one in the text does
  while (wins.length) shut(wins[0].id); openIt(gate); const f = win(gate).el; got.selects = [map, f.querySelector(".top"), f.querySelector(".top").firstChild, win(gate).text].map((n) => n.dispatchEvent(new Event("selectstart", { bubbles: true, cancelable: true }))).join();
  return Object.fromEntries(Object.entries(got).map(([k, v]) => [k, String(v)]));`
	want := map[string]string{"selects": "false,false,false,true", "short": "true,true", "under": "true,true,1", "long": "0,true,true,2,true", "grows": "true,true,2,true,true", "full": "false,2", "shrinks": "true,2", "put": "true,2", "swap": "true", "out": "2,true", "low": "true,true", "phone": "1,0", "found": "Well,Path",
		"ways": "Well,Gate+Well,Gate+Well,Gate+Well,Well,Well,Gate+Path,Path"}
	got := map[string]string{}
	sitePage(t, out, "write", script, &got, "--window-size=1900,1200")
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q\nwant %q", got, want)
	}
}

// Panels are dragged by their title to the left or right of the map, under or in place of each other, and return there. With Ctrl a passage or a panel
// is dragged by any part of it, and what was pressed does nothing
func TestWriteMovePanels(t *testing.T) {
	out := t.TempDir()
	if err := exec.Command("node", "scripts/site.js", out).Run(); err != nil {
		t.Fatal(err)
	}
	const script = `
  let lands = true; const got = [], rest = (ms = 90) => new Promise((r) => setTimeout(r, ms)); while (!run.at) await rest(20); HTMLElement.prototype.setPointerCapture = () => {}; const cmd = MAC ? { metaKey: true } : { ctrlKey: true };
  const drag = async (on, x, y, more) => { const r = on.getBoundingClientRect(), a = [r.left + 5, r.top + 5], ev = (k, X, Y) => on.dispatchEvent(new PointerEvent("pointer" + k, { bubbles: true, cancelable: true, pointerId: 5, isPrimary: true, button: 0, clientX: X, clientY: Y, ...more })); on.dispatchEvent(new MouseEvent("mousedown", { bubbles: true, cancelable: true, ...more })); ev("down", ...a); for (let k = 1; k < 7; k++) ev("move", a[0] + (x - a[0]) * k / 6, a[1] + (y - a[1]) * k / 6); const l = $("land"), to = [l.hidden, l.offsetLeft, l.offsetTop].join(); ev("up", x, y); { const e = on.closest(".float,.edit"); lands &&= l.hidden && (to.startsWith("true") || to === [false, e.offsetLeft, e.offsetTop].join()); } on.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true, ...more })); await rest(); };
  const at = (n) => [$(n).offsetLeft, $(n).offsetTop], title = (n) => $(n).querySelector("h2"), side = (n) => ($(n).offsetLeft === GAP ? "left" : $(n).offsetLeft > 600 ? "right" : "middle"), under = (a, b) => at(a)[0] === at(b)[0] && at(b)[1] >= at(a)[1] + $(a).offsetHeight;
  openIt(start); $("bCast").click(); $("bVars").click(); await rest(); const w = win(start), x0 = w.el.offsetLeft; got.push(side("pCast"), side("pVars"), x0 === GAP);
  await drag(title("pCast"), 40, 90); got.push(side("pCast"), side("pVars"), w.el.offsetLeft === GAP + $("pCast").offsetWidth + GAP, $("pCast").style.transform === "");
  await drag(title("pVars"), 40, 600); got.push(under("pCast", "pVars")); await drag(title("pVars"), 40, 70); got.push(under("pVars", "pCast"));
  $("pCast").hidden = true; await rest(); $("bCast").click(); await rest(); got.push(under("pVars", "pCast"));
  // by anything in it, with Ctrl, and the button it was dragged by isn't pressed
  const shut_ = $("pCast").querySelector("[data-shut]"); await drag($("pCast").querySelector(".note"), 1200, 90); got.push(side("pCast")); await drag(shut_, 1200, 90, cmd); got.push(side("pCast"), $("pCast").hidden);
  w.text.focus(); w.text.setSelectionRange(3, 3); const was = [w.el.offsetLeft, w.el.offsetTop].join(); await drag(w.text, 1150, 600); got.push([w.el.offsetLeft, w.el.offsetTop].join() === was); await drag(w.text, 1150, 600, cmd); got.push([w.el.offsetLeft, w.el.offsetTop].join() === was, w.text.selectionStart, w.text.selectionEnd, wins.length);
  // another story starts with them where they always were
  lay(":: Gate\n[chat Alice]\nAlice: Hi.\n"); own_clear(); layout(); got.push(side("pVars"), lands);
  return got.map(String);`
	var got []string
	sitePage(t, out, "write", script, &got, "--window-size=1700,1000")
	if s := strings.Join(got, "|"); s != "right|right|true|left|right|true|true|true|true|true|left|right|false|true|false|3|3|1|right|true" {
		t.Errorf("got %q", s)
	}
}

// What is marked where: the passage in use has an orange outline, thinner while its text has the keys and none while a panel or the preview has them, and
// the passages a line leads to are blue. Writing starts after the last word of the text, Home and End go by whole lines, and words are made bold, italic or struck through
func TestWriteMarks(t *testing.T) {
	out := t.TempDir()
	if err := exec.Command("node", "scripts/site.js", out).Run(); err != nil {
		t.Fatal(err)
	}
	const script = `
  const got = {}, rest = (ms = 90) => new Promise((r) => setTimeout(r, ms)); while (!run.at) await rest(20); const put = (title, text) => { const p = P.find((q) => q.title === title) || add(title, 0, P.length * 200); p.text = text; return p.id; };
  const long = "Alice: " + "many words in a row ".repeat(20) + "end", gate = put("Gate", "Alice: Hello Bob.\n[[Path]]\n" + long + "\nAlice: Last."); put("Path", "Alice: Mud."); P.sort((a, b) => (a.id === gate ? -1 : b.id === gate ? 1 : 0)); start = gate; draw();
  while (wins.length) shut(wins[0].id); const cards = (c) => [...document.querySelectorAll(".card." + c)].map((e) => by(+e.dataset.id).title).join(), ring = () => { const s = getComputedStyle(document.querySelector(".card[data-id='" + gate + "']")).boxShadow; return s.includes("240, 138, 60") && +s.match(/0px 0px 0px ([\d.]+)px/)[1]; };
  const key = (k, more, on = t) => { const e = new KeyboardEvent("keydown", { key: k, bubbles: true, cancelable: true, ...more }); on.dispatchEvent(e); return e.defaultPrevented; }, cmd = MAC ? { metaKey: true } : { ctrlKey: true };
  sel = new Set([gate]); open = 0; draw(); $("bar").querySelector("[data-do=edit]").click(); await rest(); const t = win(gate).text; got.edit = [document.activeElement === t, t.selectionStart === t.value.length].join();
  const typing = ring(); t.blur(); await rest(); const onMap = ring(); $("bCast").click(); ($("pCast").querySelector("input,button")).focus(); await rest(); got.rings = [typing > 0, onMap > typing, ring()].join(); $("pCast").querySelector("[data-x],.x")?.click();
  const at = async (n) => { t.focus(); t.setSelectionRange(n, n); document.dispatchEvent(new Event("selectionchange")); await rest(); return cards("led"); }; got.leads = [await at(t.value.indexOf("Path")), await at(2)].join("|");
  const a = t.value.indexOf(long), z = a + long.length, mid = a + 150; t.setSelectionRange(mid, mid); key("Home"); const l = [t.selectionStart === a]; t.setSelectionRange(mid, mid); key("End"); l.push(t.selectionStart === z); t.setSelectionRange(mid, mid); key("Home", { shiftKey: true }); l.push(t.selectionStart === a, t.selectionEnd === mid, t.selectionDirection); got.ends = l.join();
  t.setSelectionRange(9, 9); const was = t.value, line = () => t.value.split("\n")[0], f = []; for (const [k, more] of ["b", "i", "X"].flatMap((c) => Array(2).fill([c, c === "X" ? { shiftKey: true } : {}]))) { key(k, { ...cmd, ...more }); f.push(line()); } got.words = f.join("|"); got.same = String(t.value === was);
  t.setSelectionRange(0, 30); key("b", cmd); got.several = t.value.split("\n").slice(0, 2).join("|"); key("z", cmd); got.undone = String(t.value === was);
  const all = (v, x = 0, y = v.length) => { const r = restyled(v, x, y, "**", "en"); return r ? v.slice(0, r.from) + r.text + v.slice(r.to) : "none"; }; got.choices = [all("[[Go in|Path]]"), all("[[Path]]"), all("[[Go in|Path]]", 4, 4), all("[wait 5s]\n// a note\nAlice: Mud\nMore mud"), all("Mud [[Go|Path]]")].join(" ; ");
  return got;`
	var got map[string]string
	want := map[string]string{"edit": "true,true", "rings": "true,true,false", "leads": "Path|", "ends": "true,true,true,true,backward", "same": "true", "undone": "true", "several": "Alice: **Hello Bob.**|[[Path]]",
		"words":   "Alice: **Hello** Bob.|Alice: Hello Bob.|Alice: *Hello* Bob.|Alice: Hello Bob.|Alice: ~~Hello~~ Bob.|Alice: Hello Bob.",
		"choices": "[[**Go in**|Path]] ; none ; [[**Go** in|Path]] ; [wait 5s]\n// a note\nAlice: **Mud**\n**More mud** ; **Mud** [[Go|Path]]"}
	sitePage(t, out, "write", script, &got, "--window-size=1500,900")
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %v\nwant %v", got, want)
	}
}

// My stories by its keys: the open one has the focus, the arrows go through them and Enter opens one. And the tags written in Info are kept for publishing
func TestWriteStoriesKeys(t *testing.T) {
	out := t.TempDir()
	cmd := exec.Command("node", "scripts/site.js", out)
	cmd.Env = append(os.Environ(), "LIBRARY=https://stories.test")
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	const script = `
  const got = [], rest = (ms = 90) => new Promise((r) => setTimeout(r, ms)); while (!run.at) await rest(20); for (const n of ["Mud", "Snow"]) { await load(...blank(), true); D.title = n; touched(); await flush(); await rest(); }
  const key = (k, more) => { const on = document.activeElement || document.body, e = new KeyboardEvent("keydown", { key: k, bubbles: true, cancelable: true, ...more }); if (on.dispatchEvent(e) && k === "Enter") on.click(); }, at = () => document.activeElement.querySelector?.("b")?.textContent || document.activeElement.tagName;
  document.activeElement?.blur(); key("o", MAC ? { metaKey: true } : { ctrlKey: true }); for (let n = 0; at() !== "Snow" && n < 50; n++) await rest(20); got.push(at()); key("ArrowDown"); got.push(at()); key("ArrowUp"); got.push(at()); key("ArrowDown"); await shelved(); await rest(); got.push(at()); key("Enter"); for (let n = 0; D.title !== "Mud" && n < 50; n++) await rest(20); got.push(D.title, panels().length);
  menuDo("about"); await rest(); const t = $("aTags"); t.value = "ghosts, snow , "; for (const k of ["input", "change"]) t.dispatchEvent(new Event(k, { bubbles: true })); await rest(); got.push(rec.about.tags, $("aWith").closest("details").open);
  return got.map(String);`
	var got []string
	sitePage(t, out, "write", script, &got, "--window-size=1500,900")
	if s := strings.Join(got, "|"); s != "Snow|Mud|Snow|Mud|Mud|0|ghosts,snow|false" {
		t.Errorf("got %q", s)
	}
}

// The preview is dragged by its phone's top or lower border, or with Ctrl by any part of it, its page too, and lands left or right on the map, where it stays. What
// is selected on the map has a thinner line while the keys go to a passage, and none while they go to a panel
func TestWriteMovePreview(t *testing.T) {
	out := t.TempDir()
	if err := exec.Command("node", "scripts/site.js", out).Run(); err != nil {
		t.Fatal(err)
	}
	const script = `
  const got = [], rest = (ms = 90) => new Promise((r) => setTimeout(r, ms)); while (!run.at) await rest(20); HTMLElement.prototype.setPointerCapture = () => {}; const cmd = MAC ? { metaKey: true } : { ctrlKey: true }, live = $("live");
  const drag = async (on, to, more, w = window) => { const ev = (k, X) => on.dispatchEvent(new w.PointerEvent("pointer" + k, { bubbles: true, cancelable: true, pointerId: 5, isPrimary: true, button: 0, clientX: X, clientY: 200, ...more })); ev("down", 200); for (let k = 1; k < 7; k++) ev("move", 200 + to * k / 6); const shown = !$("land").hidden; ev("up", 200 + to); await rest(300); return shown; };
  const side = () => (live.offsetLeft === GAP ? "left" : live.offsetLeft + live.offsetWidth === map.clientWidth - GAP ? "right" : "?"), edge = (a) => document.querySelector(".carry[data-at=" + a + "]"), apart = () => { const r = [live, ...wins.map((w) => w.el), ...panels().map((n) => $(n))].map((e) => e.getBoundingClientRect()); return r.every((a, i) => r.every((b, j) => j <= i || a.right <= b.left || b.right <= a.left || a.bottom <= b.top || b.bottom <= a.top)); };
  openIt(start); $("bCast").click(); $("bVars").click(); await rest(); got.push(side(), apart());
  got.push(await drag(edge("t"), -1200), side(), apart(), win(start).el.offsetLeft === live.offsetWidth + 2 * GAP, localStorage.getItem("campfires-preview-side"));
  const wide = live.offsetWidth; { const g = $("gripX"), at = (k, x) => g.dispatchEvent(new PointerEvent(k, { bubbles: true, cancelable: true, isPrimary: true, pointerId: 1, clientX: x, clientY: 300 })); at("pointerdown", 500); at("pointermove", 530); at("pointerup", 530); await rest(); } got.push(live.offsetWidth - wide, side(), apart()); keepSize(0);
  got.push(await drag(live.querySelector(".phone"), 1200), side()); got.push(await drag(edge("b"), 1200), side(), localStorage.getItem("campfires-preview-side"));
  const w = $("frame").contentWindow; got.push(await drag(w.document.body, -1500, {}, w), side()); got.push(await drag(w.document.body, -1500, cmd, w), side()); got.push(await drag(edge("t"), 60), side(), live.style.transform === "", $("land").hidden);
  const look = (n) => getComputedStyle(document.querySelector(".card[data-id='" + n + "']")).boxShadow, t = win(start).text; t.focus(); await rest(); const typing = look(start); t.blur(); await rest(); const onMap = look(start); got.push(typing !== onMap, onMap.includes("240, 138, 60"), typing.includes("240, 138, 60")); $("pCast").querySelector("input,button").focus(); await rest(); got.push(look(start).includes("240, 138, 60"));
  for (const n of ["pCast", "pVars"]) { const e = $(n).getBoundingClientRect(), at = document.elementFromPoint(e.left + e.width / 2, e.top + 5); got.push(at === $(n).firstElementChild); }
  return got.map(String);`
	var got []string
	sitePage(t, out, "write", script, &got, "--window-size=1900,1000")
	if s := strings.Join(got, "|"); s != "right|true|true|left|true|true|left|30|left|true|false|left|true|right|null|false|right|true|left|true|left|true|true|true|true|true|false|true|true" {
		t.Errorf("got %q", s)
	}
}

// In the lists of passages (Search, What links here) the space bar shows one on the map and Enter opens it, also when the list is made anew
// while the space bar is down
func TestWriteListKeys(t *testing.T) {
	out := t.TempDir()
	if err := exec.Command("node", "scripts/site.js", out).Run(); err != nil {
		t.Fatal(err)
	}
	const script = `
  const got = [], rest = (ms = 60) => new Promise((r) => setTimeout(r, ms)); while (!run.at) await rest(20);
  lay(":: Gate\n[[Hall]]\n[[Shed]]\n\n:: Hall\nA lamp.\n[[Shed]]\n\n:: Shed\nA lamp.\n"); draw(); await rest(); const [gate, hall, shed] = P.map((p) => p.id), key = (k) => document.activeElement.dispatchEvent(new KeyboardEvent("keydown", { key: k, bubbles: true, cancelable: true })), on = () => [...sel].map((n) => by(n).title).join(), open2 = () => wins.map((w) => by(w.id).title).join("+");
  $("bFind").click(); await rest(); $("look").value = "lamp"; $("look").oninput(); const at = (n) => $("hits").querySelector("[data-go='" + n + "']");
  const lit = () => [...document.querySelectorAll(".card.lit")].map((c) => by(+c.dataset.id).title).join(), mouse = (e, k, x) => e.dispatchEvent(new PointerEvent(k, { bubbles: k === "pointermove", pointerType: "mouse", clientX: x, clientY: 5 }));
  const lamps = [lit()]; at(hall).focus(); lamps.push(lit()); key("ArrowDown"); lamps.push(lit()); mouse(at(hall), "pointermove", 5); lamps.push(lit()); at(shed).blur(); at(shed).focus(); mouse(at(hall), "pointermove", 5); lamps.push(lit()); mouse(at(hall), "pointermove", 6); draw(); await rest(); lamps.push(lit()); mouse($("hits"), "pointerleave", 0); lamps.push(lit()); $("look").focus(); lamps.push(lit()); got.push(lamps.join("/"));
  at(hall).focus(); let taken = !key(" "); got.push(taken, on(), open2()); $("look").oninput(); at(shed).focus(); key(" "); got.push(on(), open2()); key("Enter"); got.push(open2());
  $("pFind").style.maxHeight = "90px"; $("pFind").scrollTop = 50; const down = $("pFind").scrollTop; window.dispatchEvent(new Event("blur")); document.body.dispatchEvent(new KeyboardEvent("keydown", { key: "f", code: "KeyF", bubbles: true, cancelable: true, ...MAC ? { metaKey: true } : { ctrlKey: true } })); got.push(down > 20, $("pFind").scrollTop, document.activeElement === $("look")); $("pFind").hidden = true;
  const q = (x) => win(shed).el.querySelector(x), row = (n) => q(".pinto [data-from='" + n + "']"); q(".winto").click(); row(gate).focus(); taken = !key(" "); got.push(taken, on(), open2(), q(".pinto").hidden); row(hall).focus(); key("Enter"); got.push(open2());
  while (wins.length) shut(wins[0].id); sel = new Set([shed]); draw(); $("bar").querySelector("[data-do=into]").click(); $("pop").querySelector("[data-from='" + gate + "']").focus(); key(" "); got.push(on(), open2());
  return got.map(String);`
	var got []string
	sitePage(t, out, "write", script, &got, "--window-size=1700,1000")
	if s := strings.Join(got, "|"); s != "/Hall/Shed/Hall/Shed/Hall/Shed/|true|Hall||Shed||Shed|true|0|true|true|Gate|Shed|false|Shed+Hall|Gate|" {
		t.Errorf("got %q", s)
	}
}

// TestWriteInfoThumbnail gives a story a thumbnail in Info: any picture, kept
// as a square icon.png. The starter story has one, and a project keeps the one
// that lies beside its story.
func TestWriteInfoThumbnail(t *testing.T) {
	out := t.TempDir()
	if err := exec.Command("node", "scripts/site.js", out).Run(); err != nil {
		t.Skip("no Node")
	}
	script := `
  while (!run.at) await new Promise((r) => setTimeout(r, 20));
  const until = async (f) => { for (let n = 0; n < 200; n++) { if (f()) return true; await new Promise((r) => setTimeout(r, 20)); } return false; }, got = [], b = (s) => $("aThumb").querySelector(s);
  await touched(); await flush(); aboutPanel(); got.push(await until(() => b("img")), !!b("[data-no]"));
  b("[data-no]").click(); got.push(await until(() => !b("[data-no]")), !!b("img"), media.has("icon.png"), !!(await shelf.file(rec.id, "icon.png")));
  const k = document.createElement("canvas"); k.width = 900; k.height = 600; k.getContext("2d").fillRect(0, 0, 900, 600); const pic = await new Promise((r) => k.toBlob(r)); let give = new File(["no"], "words.txt");
  $("pickFile").click = () => { Object.defineProperty($("pickFile"), "files", { configurable: true, value: [give] }); $("pickFile").onchange(); };
  b("[data-pick]").click(); await new Promise((r) => setTimeout(r, 200)); got.push(media.has("icon.png")); give = new File([pic], "Lift.png"); b("[data-pick]").click(); got.push(await until(() => b("img")));
  const kept = await shelf.file(rec.id, "icon.png"), m = await createImageBitmap(kept); got.push(kept.type, m.width, m.height);
  const [, all] = await shelf.take(await (await fetch("/example/story.zip")).blob()); got.push(!!all.get("icon.png"));
  return { got };
`
	var got struct {
		Error string
		Got   []any
	}
	sitePage(t, out, "write/", script, &got)
	if want := []any{true, true, true, false, false, false, false, true, "image/png", 512.0, 512.0, true}; !reflect.DeepEqual(got.Got, want) {
		t.Errorf("%s got %v, want %v", got.Error, got.Got, want)
	}
}

// TestWriteTrueSet picks [if …] and [set …] from lists: a variable is set to true
// or false, and an [else if …] is changed as one but not offered. A selected
// line's head has its colour, twice on a name it shows opens that passage, and
// a picture called icon is the thumbnail, however large it is.
func TestWriteTrueSet(t *testing.T) {
	out := t.TempDir()
	if err := exec.Command("node", "scripts/site.js", out).Run(); err != nil {
		t.Skip("no Node")
	}
	script := `
  while (!run.at) await new Promise((r) => setTimeout(r, 20)); const got = {}, nap = (n) => new Promise((r) => setTimeout(r, n)), until = async (f) => { for (let n = 0; n < 250; n++) { if (f()) return true; await nap(20); } return false; };
  HTMLElement.prototype.setPointerCapture = () => {}; await touched(); await flush(); while (wins.length) shut(wins[0].id);
  const p = by(start), form = () => win(p.id).el.querySelector(".pform"), press = (icon) => win(p.id).el.querySelectorAll(".ins button")[INSERT.findIndex((x) => x[1] === icon)].click(), put = (text, at) => { const t = win(p.id).text; t.value = text; t.dispatchEvent(new Event("input", { bubbles: true })); const n = text.indexOf(at); t.focus(); t.setSelectionRange(n, n); };
  const seen = () => [form().querySelector("b").textContent, form().querySelectorAll("b select,[data-k=word]").length, [...form().querySelector("[data-k=op]").options].map((o) => o.textContent).join("|")].join("; "), done = () => form().requestSubmit();
  openIt(p.id); const text = "[chat Alice]\n[set lamp]\n[if lamp]\nAlice: Light.\n[else if not lamp]\nAlice: Dark.\n[end if]\nAlice: Here.\n[[In|Hall]]"; put(text, "lamp]"); press("sets"); got.set = seen(); form().querySelector("[data-k=op]").value = "off"; form().dispatchEvent(new Event("change")); form().querySelector("[data-k=op]").dispatchEvent(new Event("change", { bubbles: true })); done(); got.line = win(p.id).text.value.split("\n")[1];
  put(text, "if lamp]"); press("fork"); got.if = seen(); form().hidden = true; put(text, "if not lamp]"); press("fork"); got.else = seen(); done(); got.kept = win(p.id).text.value === text; varPanel(); got.kind = $("pVars").querySelector("small").textContent.startsWith("True or false."); noPanels();
  // the arrow, and its names beside it
  const hall = named("Hall"); shut(p.id); sel.clear(); way = [p.id, hall.id]; draw(); const heads = () => [...$("lines").children].map((l) => l.getAttribute("marker-end") + l.getAttribute("class")).filter((x) => x.includes("ot")).join(); got.head = [heads(), [...$("lines").children].at(-1).getAttribute("class"), getComputedStyle(document.querySelector("#tipHot path")).fill === getComputedStyle($("lines").lastChild).stroke].join();
  const name = () => $("lineBar").querySelector("[data-go='" + hall.id + "']"); name().click(); got.one = [wins.length, [...sel].join() === hall.id + ""].join(); name().click(); got.two = [wins.length, open === hall.id].join(); shut(hall.id); sel.clear(); way = [p.id, hall.id]; draw(); name().click(); await nap(500); name().click(); got.slow = wins.length;
  // what links to a passage, from the map: the one clicked is selected there. Any other selection closes the list
  { while (wins.length) shut(wins[0].id); const pick = (p) => { sel = new Set([p.id]); draw(); }, into = () => $("bar").querySelector("[data-do=into]"), open2 = () => !$("pop").hidden; pick(hall); { openIt(hall.id); const names = (box) => { const all = [...box.children]; const from = all.findIndex((x) => x.tagName === "HR") + 1, to = all.findIndex((x, k) => k > from && x.tagName === "HR"); return all.slice(from, to < 0 ? all.length : to).map((x) => x.dataset.i + x.disabled).join(" "); }, inside = names(win(hall.id).el.querySelector(".top")); shut(hall.id); pick(hall); got.same = [names($("bar")) === inside, inside.split(" ").length, $("bar").children[3].tagName]; $("bar").querySelector("[data-do=mark]").click(); const at = () => [...$("pop").querySelectorAll("button")], was = [hall.text, start]; got.same.push(at().length, at()[0].disabled); at()[2].click(); got.same.push(hall.text === "[checkpoint Hall]\n" + was[0], open2()); $("bar").querySelector("[data-do=mark]").click(); got.same.push(at()[2].disabled); at()[0].click(); got.same.push(start === hall.id); start = was[1]; hall.text = was[0]; draw(); $("bar").firstChild.click(); const b = P.at(-1); got.plus = [$("bar").firstChild.dataset.do, links(hall.text).at(-1).to === b.title, [...sel].join() === b.id + "", P.filter((x) => x !== b).every((x) => { const [m, n] = [box(x), box(b)]; return m.x >= n.x + n.w || n.x >= m.x + m.w || m.y >= n.y + n.h || n.y >= m.y + m.h; }), P.length]; const old = JSON.parse(past.at(-1)).P; got.plus.push(got.plus.pop() - old.length, old.find((x) => x.id === hall.id).text === was[0]); P.splice(P.indexOf(b), 1); hall.text = was[0]; pick(hall); } into().click(); const all = [...$("pop").querySelectorAll("[data-from]")], from = all.map((b) => +b.dataset.from); got.into = [open2(), into().getAttribute("aria-expanded"), from.length === P.filter((x) => links(x.text).some((l) => named(l.to) === hall)).length && from.includes(p.id)]; into().click(); got.into.push(open2()); into().click(); $("pop").querySelector("[data-from='" + p.id + "']").click(); got.into.push(open2(), [...sel].join() === p.id + "", wins.length); pick(hall); into().click(); pick(p); got.into.push(open2()); // (it follows a change to the links, and doesn't stay without its passage)
    pick(hall); into().click(); const said = p.text; p.text = "Alice: No."; draw(); got.into.push([open2(), into().disabled].join("/")); p.text = said; draw(); into().click(); const y = view.y; view.y = 9000; place(); got.into.push(open2()); view.y = y; sel.clear(); draw();
    // the list opens a passage from the map, and shows it there from a window
    { const all = (box, b) => box.querySelector("[data-" + b + "='" + p.id + "']"); pick(hall); into().click(); got.reach = [!!all($("pop"), "pin")]; all($("pop"), "open").click(); got.reach.push(open2(), wins.map((w) => w.id).join() === p.id + ""); shut(p.id); openIt(hall.id); const q = (x) => win(hall.id).el.querySelector(x); q(".winto").click(); got.reach.push(!!all(q(".pinto"), "open")); view.x += 300; place(); all(q(".pinto"), "pin").click(); await nap(900); const [x, y] = centred(p); got.reach.push([...sel].join() === p.id + "", Math.hypot(x - view.x, y - view.y) < 2, wins.map((w) => w.id).join() === hall.id + "", q(".pinto").hidden); shut(hall.id); sel.clear(); draw(); }
    openIt(p.id); got.line2 = win(p.id).el.querySelector(".top hr").previousElementSibling.className; shut(p.id); }
  // passages have windows of their own, unless the switch is off
  got.own = [localStorage.getItem("campfires-window"), apart({}), apart({ ctrlKey: true })].join(); $("bGear").click(); got.box = $("apart").checked; $("apart").click(); got.off = [localStorage.getItem("campfires-window") === "", apart({})].join(); $("apart").click(); got.on = apart({}); const solid = () => getComputedStyle($("side")).backdropFilter === "none"; const slid = async (n) => { $("glass").value = n; $("glass").dispatchEvent(new Event("input")); await new Promise((r) => setTimeout(r, 20)); const w = $("frame").contentWindow, s = w.document.getElementById("sheet"); for (let k = 0; n < 100 && s.hidden && k < 150; k++) await new Promise((r) => setTimeout(r, 20)); /* (hidden while the preview begins) */ return [solid(), $("clearAt").value, localStorage.getItem("campfires-glass"), s.hidden || +s.style.opacity < 1].join(" "); }; await player; got.glass = [solid(), $("glass").value, await slid(100), $("frame").contentWindow.document.getElementById("sheet").hidden, await slid(60), $("frame").contentWindow.document.getElementById("sheet").hidden, await slid(10)].join(); shutAll(); { const v = $("live"), r = document.querySelector(".phone").getBoundingClientRect(), h = v.querySelector(".row").getBoundingClientRect(), at = (y) => { const e = document.elementFromPoint(r.left + r.width / 2, y); return e.id || e.tagName; }; $("frame").contentWindow.dispatchEvent(new PointerEvent("pointermove", { pointerType: "mouse" })); { const b = v.querySelector(".row"), seen = () => [b, $("facts")].map((x) => getComputedStyle(x).pointerEvents).join(" "), was = seen(), n = b.querySelector("hr").getBoundingClientRect(); got.bars = [was, h.left > r.left && h.right < r.right && Math.abs($("pull").getBoundingClientRect().bottom - r.top - 28) < 3, n.height > 9 && n.width < 2, Math.abs(r.width - v.offsetWidth) < 2]; got.bars = got.bars.join(); }
  got.bare = [getComputedStyle(v).backgroundColor, map.contains(document.elementFromPoint(r.left - 30, r.top + 60)), at(r.top + r.height / 2)].join(); keepSize([278, 400]); await nap(200); const b = v.querySelector(".row").getBoundingClientRect(); got.fits = [getComputedStyle($("hold")).pointerEvents, $("lamp").getBoundingClientRect().right <= b.right, b.right < innerWidth].join(); keepSize([200, 0]); await nap(200); got.edge = String(Math.abs(document.querySelector(".phone").getBoundingClientRect().right - v.getBoundingClientRect().right) < 2); keepSize(0);
    const box = v.querySelector(".row"), pull = $("pull"), tools = () => [v.classList.contains("drawn"), pull.getAttribute("aria-expanded"), getComputedStyle($("again")).visibility, $("facts").hidden].join(); got.pull = [tools()]; pull.click(); await nap(400); got.pull.push(tools()); got.pull.push([Math.abs(box.getBoundingClientRect().top - v.getBoundingClientRect().top - 7) < 2, Math.abs(pull.getBoundingClientRect().top - box.getBoundingClientRect().bottom) < 2].join()); { const n = P.length, was = localStorage.getItem("campfires-preview"), at2 = P[0].text;
      P[0].text += "\n<<set $one = 1>>\n<<set $two = 2>>\n<<set $three = 3>>\n<<set $four = 4>>"; facts(); const high = v.offsetHeight; toFacts(true); got.pull.push(tools()); const top = box.getBoundingClientRect().top; await nap(400); got.capped = [n > 0, v.offsetHeight === high, $("facts").getBoundingClientRect().top >= $("lamp").getBoundingClientRect().bottom, $("under").getBoundingClientRect().top === top]; { const l = v.getBoundingClientRect(); $("bVars").click(); await nap(400); const d = Object.values(SHOWS).map($).find((x) => !x.hidden).getBoundingClientRect(); got.capped.push(Math.abs(l.left - d.right - 14) < 2); $("bVars").click(); await nap(50); }
      const e = $("again").getBoundingClientRect(), hit = (x, y) => document.elementFromPoint(x, y)?.closest("button")?.id || ""; got.capped.push(hit(e.right - 2, e.top + 9)); P[0].text += Array.from({ length: 30 }, (_, k) => "\n<<set $more" + k + " = 5>>").join(""); facts(); const f = $("facts"), low = $("under").getBoundingClientRect().bottom; got.capped.push(f.children.length > 30 && f.scrollHeight > f.clientHeight + 99 && low < v.getBoundingClientRect().bottom - 60); P[0].text = at2; facts(); was ? localStorage.setItem("campfires-preview", was) : localStorage.removeItem("campfires-preview"); LIVE.own = 0; layout(); facts(); pull.click(); await nap(400); got.pull.push(tools()); pull.click(); await nap(50); toFacts(false); pull.click(); await nap(400); const r = pull.getBoundingClientRect(); got.capped.push(hit(r.left + r.width / 2, r.top + 6)); { const at = (type, y) => pull.dispatchEvent(new PointerEvent(type, { clientY: y, pointerId: 1, isPrimary: true })); HTMLElement.prototype.setPointerCapture = () => {}; const seen = [], drag = (by) => { at("pointerdown", 100); at("pointermove", 100 + by / 2); at("pointermove", 100 + by); at("pointerup", 100 + by); pull.dispatchEvent(new MouseEvent("click", { bubbles: true, detail: 1 })); seen.push(+v.classList.contains("drawn") + "" + +!$("facts").hidden); }; P[0].text += "\n<<set $one = 1>>"; facts(); for (const by of [60, 30, -15, -15, 250, -300]) drag(by); pull.click(); await nap(400); seen.push(+!$("facts").hidden, v.querySelector(".pulling #under") === null && !$("under").style.translate); const key = (k) => { pull.dispatchEvent(new KeyboardEvent("keydown", { key: k, bubbles: true, cancelable: true })); seen.push(+v.classList.contains("drawn") + "" + +!$("facts").hidden); }; key("ArrowUp"); key("ArrowUp"); key("ArrowDown"); key("ArrowDown"); key("ArrowUp"); key("ArrowUp"); pull.click(); toFacts(true); pull.click(); key("ArrowUp"); pull.click(); seen.push(+v.classList.contains("drawn") + "" + +!$("facts").hidden); for (const _ of "ab") { $("debug").click(); seen.push($("debug").getAttribute("aria-pressed") === String(!$("facts").hidden) && !$("debug").hidden && +!$("facts").hidden); } toFacts(false); pull.click(); P[0].text = at2; facts(); got.capped.push(seen.join("")); } await nap(400); got.capped = got.capped.join(); }
    got.pull.push(tools()); } localStorage.removeItem("campfires-window"); shutAll();
  // the examples of the help are lines as a passage has them
  $("bHelp").click(); const lines2 = [...document.querySelectorAll(".says:not(.firsts) code")].map((c) => c.textContent), told2 = P.length; add(); const demo = P.at(-1); demo.text = lines2.join("\n"); draw(); await nap(300); got.help = [lines2.length, document.querySelectorAll(".says:not(.firsts) code span").length, (openIt(demo.id), await nap(300), win(demo.id).el.querySelector(".why").textContent), P.length - told2].join(); remove([demo.id]); shutAll();
  // icon.png, over the size at which a photo is made smaller, and a JPEG of that name
  const k = document.createElement("canvas"), draws = async (w, h, type) => { k.width = w; k.height = h; const c = k.getContext("2d"), d = c.createImageData(w, h); for (let n = 0; n < d.data.length; n += 65536) crypto.getRandomValues(d.data.subarray(n, n + 65536)); for (let n = 3; n < d.data.length; n += 4) d.data[n] = 255; c.putImageData(d, 0, 0); return new Promise((r) => k.toBlob(r, type)); }, size = async (b) => { const m = await createImageBitmap(b); return [b.type, m.width, m.height].join(" "); };
  aboutPanel(); const has = media.get("icon.png"); if (has) await dropMedia("icon.png"); got.none = await until(() => !$("aThumb").querySelector("img")); const big1 = await draws(1200, 800, "image/png"); got.big = big1.size > 1500000; got.names = (await addFiles([new File([big1], "Icon.png")])).join(); got.icon = await size(await shelf.file(rec.id, "icon.png")); got.shown = await until(() => $("aThumb").querySelector("img") && $("aThumb").querySelector("[data-no]"));
  const jpeg = await draws(300, 200, "image/jpeg"); got.names2 = (await addFiles([new File([jpeg], "icon.jpg")])).join(); got.icon2 = await size(media.get("icon.png")); got.left = media.has("icon.jpg");
  openIt(p.id); put(text + "\nAlice: [picture icon.jpg]", "[set"); remake(p); draw(); got.names3 = (await addFiles([new File([jpeg], "icon.jpg")])).join() + " " + media.has("icon.jpg");
  // for a line of a passage it is a picture of its own
  const was = media.get("icon.png"); got.put = (await addFiles([new File([jpeg], "icon.jpg")], true)).join() + " " + (await addFiles([new File([jpeg], "icon.png")], true)).join() + " " + (media.get("icon.png") === was);
  got.zip = await size((await shelf.take(new File([apkbuild.pack([{ name: "a_en.twee", data: new TextEncoder().encode(":: Start\nAlice: Hi.\n") }, { name: "icon.jpg", data: new Uint8Array(await jpeg.arrayBuffer()) }])], "a.zip")))[1].get("icon.png"));
  return { got: Object.fromEntries(Object.entries(got).map(([a, b]) => [a, String(b)])) };
`
	var got struct {
		Error string
		Got   map[string]string
	}
	sitePage(t, out, "write/", script, &got, "--window-size=1500,900")
	want := map[string]string{"set": "Set; 0; to true|to false", "line": "[set lamp to false]", "if": "Show this only if; 0; is true|is false", "else": "Or else, if; 0; is true|is false", "kept": "true", "kind": "true",
		"reach": "false,false,true,false,true,true,true,false", "head": "url(#tipHot)hot,hot,true", "edge": "true", "capped": "true,true,true,true,true,again,true,pull,1011100011001true100010111000001101", "pull": "false,false,hidden,true,true,true,visible,true,true,true,true,true,visible,false,false,false,hidden,true,false,false,hidden,true", "bars": "auto auto,true,true,true", "one": "0,true", "two": "1,true", "slow": "0", "own": ",true,false", "box": "true", "off": "true,false", "on": "true", "glass": "false,70,true 100% 100 true,true,false 60% 60 true,false,false 10% 10 true", "bare": "rgba(0, 0, 0, 0),true,frame", "fits": "none,true,true", "into": "true,true,true,false,false,true,0,false,false/true,false", "line2": "wmap", "plus": "grow,true,true,true,1,true", "same": "true,6,HR,3,false,true,false,true,true", "help": "3,3,,1",
		"none": "true", "big": "true", "names": "icon.png", "icon": "image/png 512 512", "shown": "true", "names2": "icon.png", "icon2": "image/png 200 200", "left": "false", "names3": "icon.jpg true", "put": "icon-2.jpg icon-3.png true", "zip": "image/png 200 200"}
	if !reflect.DeepEqual(got.Got, want) {
		t.Errorf("%s\n got %v\nwant %v", got.Error, got.Got, want)
	}
}

// TestWriteTour opens the editor for the first time: nine steps show the buttons a
// story needs, once by themselves and again from the help. A story that loses its start
// begins with its topmost passage, one with no ending isn't published, and with no
// room left the window not used for longest makes way.
func TestWriteTour(t *testing.T) {
	out := t.TempDir()
	cmd := exec.Command("node", "scripts/site.js", out)
	cmd.Env = append(os.Environ(), "LIBRARY=https://stories.test")
	if err := cmd.Run(); err != nil {
		t.Skip("no Node")
	}
	const script = `localStorage.removeItem("campfires-tour");
  const got = {}, nap = (n) => new Promise((r) => setTimeout(r, n)), until = async (f) => { for (let n = 0; n < 250; n++) { if (f()) return true; await nap(20); } return false; };
  const ring = () => { const r = $("tourRing").getBoundingClientRect(); return (e) => { const b = e.getBoundingClientRect(); return Math.abs(b.x - 6 - r.x) < 2 && Math.abs(b.y - 6 - r.y) < 2; }; }, on = async (n, e) => { await until(() => $("tourAt").textContent[0] === String(n)); return until(() => { const x = e(); return x && !$("tourRing").hidden && ring()(x); }); };
  const ends = (f) => new Promise((r) => { $("tour").addEventListener("close", r, { once: true }); f(); }); // (the page hears of it a little later)
  got.alone = await until(() => $("tour").open); const mine = (q) => () => win(start) && win(start).el.querySelector(q), marks = [() => $("bNew"), () => map.querySelector(".card[data-id='" + start + "']"), mine(".name"), mine(".code"), mine(".ins"), mine(".wjoin"), () => $("bPlay"), () => $("menu").querySelector("[data-t=pub]"), () => $("bHelp")], steps = [];
  for (const [k, e] of marks.entries()) { steps.push(await on(k + 0x01, e)); $("tourSay").dispatchEvent(new PointerEvent("pointerdown", { bubbles: true })); $("tour").dispatchEvent(new KeyboardEvent("keydown", { key: "Delete", bubbles: true })); await nap(250); steps.push(!$("tourRing").hidden && !$("sure").open); $("tourOn").click(); } got.steps = steps; await nap(200); got.over = [$("tour").open, $("menu").hidden && $("prefs").hidden, localStorage.getItem("campfires-tour"), wins.length]; openIt(P[1].id); $("bHelp").click(); $("bTour").click(); for (let n = 0; n < 3; n++) { $("tourOn").click(); await nap(60); } await ends(() => $("tourNo").click()); got.back = [wins.map((w) => w.id).join() === String(P[1].id), open === P[1].id]; shut(P[1].id);
  // several open and none in use, one that was gone back in, and some put away together: as they stood
  const stood = () => JSON.stringify([wins.map((w) => [w.id, w.side, w.past]), row.filter((w) => wins.includes(w)).map((w) => w.id), tray, open, [...sel], !!tucked]), through = async (n) => { const old = stood(); tour(); for (let k = 0; k < n; k++) { $("tourOn").click(); await nap(60); } await ends(() => $("tour").close()); got.stood.push(stood() === old || old + " " + stood()); }; got.stood = [];
  for (const p of P.slice(1, 4)) openIt(p.id); takeOver(P[3].id, P[4].id, [P[3].id]); open = 0; sel = new Set([P[2].id]); draw(); await through(3); await through(8); openIt(start); canvas(); await through(4); canvas(); shutAll(); while (wins.length) shut(wins[0].id); tray = []; draw();
  $("bHelp").click(); got.help = [document.querySelectorAll(".firsts tr").length, document.querySelectorAll(".firsts ~ .says tr").length]; $("bTour").click(); got.again = [$("tour").open, $("side").hidden]; $("tourNo").click(); got.skip = $("tour").open;
  const card = (n, at) => ":: " + n + ' {"position":"' + at + '","size":"100,100"}\nAlice: Hi.\n\n';
  lay(card("Low", "300,500") + card("Top", "300,100") + card("Mid", "300,300")); draw(); got.start = [by(start).title]; remove([start]); got.start.push(by(start).title);
  await player; got.stops = halted() && $("side").querySelectorAll(".worth").length; by(start).text += "\n[ending The end]"; draw(); got.goes = !halted(); $("side").hidden = true;
  while (P.length < 9) add(); shutAll(); while (wins.length) shut(wins[0].id); localStorage.setItem("campfires-window", "new"); const ids = P.map((p) => p.id); openIt(ids[0]); openIt(ids[1]); const two = wins.length; use(ids[0]); for (const n of ids.slice(2)) { if (tray.length) break; openIt(n); } got.room = [two, tray.indexOf(ids[1]), tray.length];
  return { got };
`
	var got struct {
		Error string
		Got   map[string]any
	}
	sitePage(t, out, "write/", script, &got, "--window-size=1500,900")
	want := map[string]any{"alone": true, "steps": slices.Repeat([]any{true}, 18), "over": []any{false, true, "1", 0.0}, "back": []any{true, true}, "stood": []any{true, true, true}, "help": []any{4.0, 3.0}, "again": []any{true, true}, "skip": false,
		"start": []any{"Low", "Top"}, "stops": 1.0, "goes": true, "room": []any{2.0, 0.0, 1.0}}
	if !reflect.DeepEqual(got.Got, want) {
		t.Errorf("%s\n got %v\nwant %v", got.Error, got.Got, want)
	}
}

// TestWriteByHand changes variables in the editor's preview: what the story does
// with one later counts on from that, and an answer given before gives way to it.
func TestWriteByHand(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	const head = `
  const until = async (f) => { for (let n = 0; !await f(); n++) { if (n > 350) throw new Error([f, got, all(), run.busy, [...run.fresh], JSON.stringify([run.vars, run.forced]), run.through, doc().body.innerText.slice(-300), $("sorry").textContent].join(" ; ")); await new Promise((r) => setTimeout(r, 20)); } };
  const got = [], doc = () => $("frame").contentWindow.document, all = () => ([...doc().querySelectorAll("#cs .km, #app")].filter((e) => e.getClientRects().length).map((e) => e.innerText).join(" ").match(/(?:Trust|Pet) is \w+/g) || []).pop(), sees = (w) => until(() => !run.busy && all() === w);
  const tap = async (words) => { const b = () => [...doc().querySelectorAll("button")].find((b) => b.getClientRects().length && words.test(b.textContent)); await until(b); b().click(); };
  const put = (k, v) => { const i = $("facts").querySelector("[data-v=" + k + "]"); i.value = v; i.dispatchEvent(new Event("change", { bubbles: true })); }, box = (k) => $("facts").querySelector("[data-v=" + k + "]").value;
  const say = async (w) => { const f = () => doc().querySelector("#csTray input, #csTray textarea"); await until(f); const i = f(); i.value = w; i.dispatchEvent(new Event("input", { bubbles: true })); i.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", bubbles: true })); if (i.form) i.form.requestSubmit(); };
  await until(() => run.at);
`
	for name, x := range map[string][2]string{"chat": {`
  await bring(new File([":: Start\n[chat Alice]\n[set trust to 2]\nAlice: Trust is $trust.\n[[Go|Yard]]\n[[Out|End]]\n\n:: Yard\n[set trust + 1]\nAlice: Trust is $trust.\n[[On|Hall]]\n[[Out|End]]\n\n:: Hall\n[ask pet Name the pet]\nAlice: Pet is $pet.\n[[Up|Roof]]\n[[Out|End]]\n\n:: Roof\n[set trust + 1]\nAlice: Trust is $trust.\n[[Off|End]]\n[[Out|End]]\n\n:: End\n[ending Out]\n"], "hand.twee"));
  await sees("Trust is 2"); put("trust", "7"); await sees("Trust is 7"); await tap(/Go/); await sees("Trust is 8"); got.push(box("trust"));
  put("trust", "4"); await sees("Trust is 4"); put("pet", "Rex"); put("trust", "5"); await tap(/On/); await until(() => doc().querySelector("#csTray input, #csTray textarea")); await sees("Trust is 5"); got.push(all(), box("pet"));
  await say("Tom"); await sees("Pet is Tom"); await until(() => box("pet") === "Tom");
  put("pet", "Bea"); await sees("Pet is Bea"); got.push(box("pet")); await tap(/Up/); await sees("Trust is 6"); got.push(box("trust"));
  $("anew").click(); await until(() => run.been && !run.busy); await sees("Trust is 6"); got.push(run.vars.pet); put("trust", "1"); $("again").click(); await until(() => !run.been && !run.from); await sees("Trust is 2"); got.push(Object.keys(run.forced).length);
`, "8,Trust is 5,Rex,Bea,6,Bea,0"}, "plain": {`
  await bring(new File([":: Start\n<<set $trust = 2>>Trust is $trust.\n<<choice [[Go|Yard]]>> | <<choice [[Out|End]]>>\n\n:: Yard\n<<set $trust = $trust + 1>>Trust is $trust.\n<<choice [[On|End]]>> | <<choice [[Out|End]]>>\n\n:: End\nDone.\n"], "flat_en.twee"));
  await sees("Trust is 2"); put("trust", "7"); await sees("Trust is 7"); await tap(/Go/); await sees("Trust is 8"); put("trust", "3"); await sees("Trust is 3"); got.push(box("trust"));
  // a passage shown within another
  await bring(new File([":: Start\n<<display \"Setup\">>Trust is $trust.\n<<choice [[Go|End]]>> | <<choice [[Out|End]]>>\n\n:: Setup\n<<set $trust = 2>>\n\n:: End\nDone.\n"], "shown_en.twee"));
  await sees("Trust is 2"); put("trust", "7"); await sees("Trust is 7"); got.push(box("trust"));
`, "3,7"}, "names": {`
  await bring(new File([":: Start\n[chat Alice]\n[ask pet Name the pet]\nAlice: Pet is $pet.\n[[Up|End]]\n[[Out|End]]\n\n:: End\n[if trust > 5]\nAlice: Good.\n[end if]\n[ending Out]\n"], "new.twee"));
  // an answered variable with a new name, and a value typed just before a restart that keeps the variables
  await say("Tom"); await sees("Pet is Tom"); rename2("pet", "dog"); draw(); show(true); await until(() => run.vars.dog === "Tom" && !run.busy); put("dog", "Rex"); await sees("Pet is Rex"); got.push(box("dog"));
  if (!lit("survive")) $("survive").click(); await until(() => !run.busy); put("trust", "9"); $("again").click(); await until(() => !run.busy && !run.again && run.vars.trust === 9); got.push(run.vars.trust);
`, "Rex,9"}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			out := t.TempDir()
			if b, err := exec.Command("node", "scripts/site.js", out).CombinedOutput(); err != nil {
				t.Fatalf("%v: %s", err, b)
			}
			var got string
			sitePage(t, out, "write", head+x[0]+"\n  return got.join();\n", &got, "--window-size=1500,900")
			if got != x[1] {
				t.Errorf("got  %q\nwant %q", got, x[1])
			}
		})
	}
}

// TestWriteWidth: a passage's window is made wider or narrower by its edge beside the map, keeps that width, makes room when windows
// don't all fit, and takes the usual width again after a double click.
func TestWriteWidth(t *testing.T) {
	out := t.TempDir()
	if err := exec.Command("node", "scripts/site.js", out).Run(); err != nil {
		t.Fatal(err)
	}
	var got map[string]string
	sitePage(t, out, "write", `
  while (!run.at) await new Promise((r) => setTimeout(r, 50));
  HTMLElement.prototype.setPointerCapture = () => {}; const got = {}, wide = () => row.map((w) => w.el.offsetWidth), all = () => wide().join(), away = (w) => w.side + ":" + (w.side === LEFT ? w.el.offsetLeft : room() - w.el.offsetLeft - w.el.offsetWidth);
  const shown = (e) => [...e.querySelectorAll(".wside")].filter((g) => g.offsetWidth).map((g) => g.dataset.end).join(""), haul = (e, by) => { const g = [...e.querySelectorAll(".wside")].find((q) => q.offsetWidth), at = (k, x) => g.dispatchEvent(new PointerEvent(k, { pointerId: 7, isPrimary: true, button: 0, clientX: x, bubbles: true })); at("pointerdown", 500); at("pointermove", 500 + by / 2); at("pointermove", 500 + by); at("pointerup", 500 + by); };
  $("live").hidden = true; shutAll(); while (row.length) shut(row[0].id); openIt(P[1].id); openIt(P[2].id); got.shown = row.map((w) => shown(w.el)).join(); const usual = wide(); got.usual = String(usual[0] === usual[0x01]);
  haul(row[0].el, 60); got.left = [wide()[0] - usual[0], wide()[0x01] === usual[0x01], away(row[0]), away(row[0x01])].join(); haul(row[0x01].el, 50); got.right = [usual[0x01] - wide()[0x01], away(row[0x01])].join();
  haul(row[0].el, -900); got.least = String(wide()[0] === LEAST); haul(row[0].el, 3000); got.most = [wide()[0x01] === LEAST, row[0x01].el.offsetLeft >= row[0].el.offsetLeft + wide()[0] + GAP - 0x01].join();
  haul(row[0].el, -200); const was = wide()[0], n = row[0].id; takeOver(n, P[3].id, []); got.kept = String(wide()[0] === was); row[0].el.querySelector(".wside[data-end=r]").dispatchEvent(new MouseEvent("dblclick", { bubbles: true })); const most0 = wide()[0]; row[0].el.querySelector(".wside[data-end=r]").dispatchEvent(new MouseEvent("dblclick", { bubbles: true })); got.back = [most0 > was, wide()[0] === was].join(); got.none = String(row[0].el.classList.contains("pulled") || !!pull0());
  // clicked on the map, a passage has its buttons there, with its window open too; not while the window is in use
  const n2 = row[0].id; use(n2); got.used = String($("bar").hidden); sel = new Set([n2]); open = 0; draw(); got.clicked = String($("bar").hidden); use(n2); got.again = String($("bar").hidden);
  pull = row[0]; shut(n2); got.shut = String(pull === null);
  // a story's own style sheet shows through as well
  $("live").hidden = false; layout(); await player; media.set("skin.css", new Blob([".chat { background: rgb(4, 5, 250); }"], { type: "text/css" })); while (run.busy) await new Promise((r) => setTimeout(r, 50)); await show(true); { const w = $("frame").contentWindow, d = w.document; for (let k = 0; k < 60 && !got.sheet; k++) { await new Promise((r) => setTimeout(r, 50)); if ([...d.querySelectorAll("#sheet div")].some((q) => q.style.backgroundColor === "rgb(4, 5, 250)")) got.sheet = w.getComputedStyle(d.getElementById("csChat")).backgroundColor; } }
  function pull0() { return document.querySelector(".pulled"); }
  return got;`, &got, "--window-size=1500,900")
	want := map[string]string{"shown": "r,l", "usual": "true", "left": "60,true,0:14,1:14", "right": "50,1:14", "least": "true", "most": "true,true", "kept": "true", "back": "true,true", "none": "false", "used": "true", "clicked": "false", "again": "true", "shut": "true", "sheet": "rgba(0, 0, 0, 0)"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %v\nwant %v", got, want)
	}
}

// TestWriteConnect draws a link by dragging the dot under a passage, and deletes it in each of the three ways.
func TestWriteConnect(t *testing.T) {
	out := t.TempDir()
	if err := exec.Command("node", "scripts/site.js", out).Run(); err != nil {
		t.Fatal(err)
	}
	var got map[string]string
	sitePage(t, out, "write", `
  while (!run.at) await new Promise((r) => setTimeout(r, 50));
  HTMLElement.prototype.setPointerCapture = () => {}; document.querySelector("dialog[open]")?.close(); const got = {}; paned(false); shutAll(); while (row.length) shut(row[0].id); fit();
  const pair = P.filter((x) => !ends(x)).flatMap((a) => P.filter((z) => a !== z && !leads(a, z)).map((z) => [a, z]))[0], [a, z] = pair, key = [a.id, z.id], first = a.text;
  const mid = (e) => { const r = e.getBoundingClientRect(); return [r.x + r.width / 2, r.y + r.height / 2]; }, knob = (n) => $("knobs").querySelector("[data-from='" + n + "']"), card = (n) => $("cards").querySelector("[data-id='" + n + "']"), A = () => by(key[0]), Z = () => by(key[0x01]);
  const at = (k, e, [x, y]) => e.dispatchEvent(new PointerEvent(k, { pointerId: 7, isPrimary: true, button: 0, clientX: x, clientY: y, bubbles: true })), pulls = (to, done = true) => { const e = knob(key[0]), m = mid(e); at("pointerdown", e, m); at("pointermove", $("map"), [m[0] + 9, m[0x01] + 9]); at("pointermove", $("map"), to); if (done) at("pointerup", $("map"), to); };
  const hit = (k) => document.body.dispatchEvent(new KeyboardEvent("keydown", { key: k, bubbles: true }));
  got.dots = [$("knobs").children.length === P.filter((p) => !ends(p)).length, $("linehits").tagName].join();
  { const over = (to, type) => to.dispatchEvent(new PointerEvent("pointerover", { pointerId: 7, pointerType: type, bubbles: true })), shown = () => [...$("knobs").children].filter((k) => getComputedStyle(k).pointerEvents !== "none").map((k) => k.dataset.from).join("+"), is = (n) => shown() === String(n || ""), seen = []; sel.clear(); draw(); seen.push(is(0)); over(card(key[0]), "mouse"); seen.push(is(key[0])); draw(); seen.push(is(key[0])); over(knob(key[0]), "mouse"); seen.push(is(key[0])); over($("map"), "mouse"); seen.push(is(0)); over(card(key[0]), "touch"); seen.push(is(0)); sel = new Set([key[0]]); draw(); seen.push(is(0)); got.shows = seen.join(); }
  pulls(mid(card(key[0x01])), false); got.aims = [card(key[0x01]).classList.contains("to"), $("wire").hasAttribute("hidden")].join(); hit("Escape"); at("pointerup", $("map"), mid(card(key[0x01]))); got.escape = [leads(A(), Z()), tug, A().text === first].join();
  pulls(mid(card(key[0x01]))); got.joined = [leads(A(), Z()), card(key[0x01]).classList.contains("to"), $("wire").hasAttribute("hidden")].join(); const full = A().text; pulls(mid(card(key[0x01]))); got.once = String(A().text === full);
  { const e = knob(key[0]), m = mid(e); at("pointerdown", e, m); at("pointerup", $("map"), m); const was = A().text, to = mid(card(key[0x01])), press = (e, p) => { at("pointerdown", e, p); at("pointerup", e, p); }, state = () => !!tug + ":" + $("wire").hasAttribute("hidden"), seen = [state()]; press(e, m); seen.push(state()); /* (a double click) */ at("pointermove", $("map"), to); seen.push(card(key[0x01]).classList.contains("to")); at("pointermove", $("map"), [700, 860]); press($("map"), [700, 860]); seen.push(state(), A().text === was);
    way = [...key]; cutLine(); const cut = A().text; press(knob(key[0]), m); at("pointermove", $("map"), to); press(card(key[0x01]), to); seen.push(leads(A(), Z()), state(), joining); at("pointerdown", $("bUndo"), [9, 9]); $("bUndo").click(); press(knob(key[0]), m); hit("Escape"); seen.push(state()); press(knob(key[0]), m); at("pointerdown", $("bFind"), [9, 9]); seen.push(state(), A().text === cut); got.click = seen.join(); $("bUndo").click();
    join(A()); way = [...key]; cutLine(); got.busy = [joining, $("join").hidden].join(); $("bUndo").click(); }
  const line = () => { sel.clear(); way = [...key]; draw(); }; line(); got.named = [$("lineBar").querySelectorAll("[data-go]").length, $("lineBar").querySelectorAll("[data-cut]").length].join(); hit("Delete"); got.key = [leads(A(), Z()), way].join(); $("bUndo").click(); got.undone = String(leads(A(), Z()));
  line(); $("lineBar").querySelector("[data-cut]").click(); got.bin = [leads(A(), Z()), A().text === first].join(); $("bUndo").click();
  sel = new Set([key[0x01]]); draw(); $("bar").querySelector("[data-do=into]").click(); const rows = () => $("pop").querySelectorAll("[data-from]").length, n = rows(); $("pop").querySelector("[data-cut='" + key[0] + "']").click(); got.list = [leads(A(), Z()), n - rows(), $("pop").hidden].join(); $("bUndo").click();
  openIt(key[0x01]); const q = (x) => win(key[0x01]).el.querySelector(x); q(".winto").click(); const m = q(".pinto").querySelectorAll("[data-from]").length; q(".pinto [data-cut='" + key[0] + "']").click(); got.window = [leads(A(), Z()), m - q(".pinto").querySelectorAll("[data-from]").length, q(".pinto").hidden].join();
  return got;`, &got, "--window-size=1500,900")
	want := map[string]string{"dots": "true,g", "shows": "true,true,true,true,true,true,true", "aims": "true,false", "escape": "false,,true", "joined": "true,false,true", "once": "true", "click": "true:false,true:false,true,false:true,true,true,false:true,0,false:true,false:true,true", "busy": "0,true", "named": "2,1", "key": "false,", "undone": "true", "bin": "false,true", "list": "false,1,false", "window": "false,1,false"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %v\nwant %v", got, want)
	}
}

// TestWriteUnder puts a passage's window under the live preview: by itself where there's room, and by dragging, which makes the preview smaller.
func TestWriteUnder(t *testing.T) {
	out := t.TempDir()
	if err := exec.Command("node", "scripts/site.js", out).Run(); err != nil {
		t.Fatal(err)
	}
	var got map[string]string
	sitePage(t, out, "write", `
  while (!run.at) await new Promise((r) => setTimeout(r, 50));
  HTMLElement.prototype.setPointerCapture = () => {}; document.querySelector("dialog[open]")?.close(); const got = {}; paned(true); shutAll(); while (row.length) shut(row[0].id); for (const p of P) p.text = "Alice: Hi"; draw();
  const ids = () => below().map((w) => w.id).join(), live = $("live"), apart2 = () => wins.every((a) => [a.el, live].every((e) => [...wins.map((w) => w.el), live].every((o) => o === e || o.offsetLeft >= e.offsetLeft + e.offsetWidth || e.offsetLeft >= o.offsetLeft + o.offsetWidth || o.offsetTop >= e.offsetTop + e.offsetHeight || e.offsetTop >= o.offsetTop + o.offsetHeight)));
  const drag2 = (w, to) => { const e = w.el, r = e.getBoundingClientRect(), x = r.x + 4, y = r.y + 4, at = (k, a, b) => e.dispatchEvent(new PointerEvent(k, { pointerId: 7, isPrimary: true, button: 0, clientX: a, clientY: b, bubbles: true })); at("pointerdown", x, y); at("pointermove", x + 9, y + 9); at("pointermove", ...to); at("pointerup", ...to); };
  keepSize([180, 0]); const own2 = live.offsetWidth; for (const p of P.slice(0, 7)) { openIt(p.id); if (below().length) break; } got.itself = [below().length, below()[0]?.id === open, wins.length > 1, live.offsetWidth === own2, apart2()].join();
  const one = below()[0]; $("bCast").click(); got.panel = [$("pCast").offsetLeft + $("pCast").offsetWidth <= map.clientWidth - pane(), apart2()].join(); $("bCast").click();
  paned(false); got.shut = [ids(), wins.includes(one) && one.el.dataset.side].join(); paned(true); got.back = [ids() === String(one.id), one.el.dataset.side].join();
  while (row.length) shut(row[0].id); keepSize(0); await new Promise((r) => setTimeout(r, 100)); const tall = live.offsetHeight, m = map.getBoundingClientRect(); openIt(P[0].id); openIt(P[1].id); got.full = String(below().length);
  const w = win(P[0].id), r = live.getBoundingClientRect(); drag2(w, [r.x, r.y + r.height * .7]); got.dragged = [ids() === String(w.id), live.offsetHeight <= tall, apart2(), w.el.offsetWidth >= LEAST, w.el.offsetTop > live.offsetTop, w.el.offsetTop + w.el.offsetHeight <= map.clientHeight - foot() + 2].join();
  w.text.value = "Alice: Hi\n".repeat(90); w.text.dispatchEvent(new Event("input", { bubbles: true })); await new Promise((r) => setTimeout(r, 200)); layout(); got.long = [ids() === String(w.id), live.offsetHeight >= 320, w.el.offsetTop + w.el.offsetHeight <= map.clientHeight - foot() + 2, apart2()].join();
  arrive(P[1], true); got.kept = String(wins.includes(w) && ids() === String(w.id)); openIt(P[1].id);
  takeOver(w.id, P[2].id, [w.id]); got.taken = String(ids() === String(P[2].id)); drag2(win(P[2].id), [m.x + 20, m.y + 80]); got.out = [ids() !== String(P[2].id), apart2()].join();
  return got;`, &got, "--window-size=1500,1300")
	want := map[string]string{"itself": "1,true,true,true,true", "panel": "true,true", "shut": ",r", "back": "true,b", "full": "0", "dragged": "true,true,true,true,true,true", "long": "true,true,true,true", "kept": "true", "taken": "true", "out": "true,true"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %v\nwant %v", got, want)
	}
}

// An arrow clicked on the map shows its two names and a bin beside the pointer. They stay there while one of the names moves the
// map, move with the map after that, and go with the arrow.
func TestWriteLineBar(t *testing.T) {
	out := t.TempDir()
	if err := exec.Command("node", "scripts/site.js", out).Run(); err != nil {
		t.Fatal(err)
	}
	const script = `
  while (!run.at) await new Promise((r) => setTimeout(r, 20)); HTMLElement.prototype.setPointerCapture = () => {};
  lay(":: StoryData\n{\"format\":\"campfire\",\"start\":\"Gate\"}\n\n:: Gate\n[chat Alice]\nAlice: Hi.\n[[Path]]\n\n:: Path\nAlice: Light."); draw(); fit();
  const got = [], b = $("lineBar"), nap = (n) => new Promise((r) => setTimeout(r, n)), l = $("linehits").children[0], m = l.getPointAtLength(l.getTotalLength() / 2).matrixTransform(l.getScreenCTM()), at = (n) => l.isConnected && l.dispatchEvent(new PointerEvent(n, { bubbles: true, pointerId: 1, clientX: m.x, clientY: m.y }));
  got.push(b.hidden); at("pointerdown"); map.dispatchEvent(new PointerEvent("pointerup", { bubbles: true, pointerId: 1, clientX: m.x, clientY: m.y }));
  const r = () => b.getBoundingClientRect(), a = r(); got.push(b.textContent, a.left <= m.x && a.right >= m.x, Math.min(Math.abs(a.bottom - m.y), Math.abs(a.top - m.y)) < 30);
  b.querySelectorAll("[data-go]")[1].click(); await nap(900); got.push(Math.abs(r().left - a.left) < 1, [...sel].join() === named("Path").id + ""); view.x += 20; place(); got.push(Math.round(r().left - a.left));
  b.querySelector("[data-cut]").click(); got.push(b.hidden, links(named("Gate").text).length);
  return got.map(String);`
	var got []string
	sitePage(t, out, "write", script, &got, "--window-size=1400,900")
	if strings.Join(got, "|") != "true|Gate → Path|true|true|true|true|20|true|0" {
		t.Errorf("got %q", got)
	}
}

// The map, by mouse and by keys: a drag on it selects the passages in a box and with Shift moves the map, a list of what links to a passage is
// gone through with the arrow keys, Ctrl+C goes to the map and back, and Enter opens both passages of a line, side by side
func TestWriteMapKeys(t *testing.T) {
	out := t.TempDir()
	if err := exec.Command("node", "scripts/site.js", out).Run(); err != nil {
		t.Fatal(err)
	}
	const script = `
  while (!run.at) await new Promise((r) => setTimeout(r, 20)); HTMLElement.prototype.setPointerCapture = () => {};
  lay(":: StoryData\n{\"format\":\"campfire\",\"start\":\"Gate\"}\n\n:: Gate\n[chat Alice]\nAlice: Hi.\n[[Path]]\n[[Shed]]\n\n:: Path\nAlice: Light.\n[[Shed]]\n\n:: Shed\nAlice: Dark."); media.set("a.png", new Blob(["x"])); draw(); fit();
  const got = {}, n = (t) => named(t).id, [gate, path, shed] = ["Gate", "Path", "Shed"].map(n), card = (i) => document.querySelector(".card[data-id='" + i + "']").getBoundingClientRect(), at = (type, x, y, more) => map.dispatchEvent(new PointerEvent(type, { bubbles: true, pointerId: 1, pointerType: "mouse", button: 0, clientX: x, clientY: y, ...more })), key = (k, more) => (document.activeElement || document.body).dispatchEvent(new KeyboardEvent("keydown", { key: k, bubbles: true, cancelable: true, ...more })), ids = () => [...sel].sort().join(), empty = () => { while (wins.length) shut(wins[0].id); tray.length = 0; sel.clear(); way = null; draw(); };
  const r = card(gate), haul = (x, y, x2, y2, more) => { at("pointerdown", x, y, more); at("pointermove", x2, y2, more); const box = !$("lasso").hidden; at("pointerup", x2, y2, more); return box; };
  got.box = [haul(r.left - 20, r.top - 9, r.left + 20, r.top + 20), ids() === gate + "", $("lasso").hidden, $("at").textContent, !!$("at").querySelector("i")].join();
  { const p = card(path); got.more = [haul(p.left + 20, p.bottom + 12, p.left + 30, p.bottom - 9, { ctrlKey: true }), ids() === [gate, path].sort().join()].join(); }
  { const x = view.x; got.pan = [haul(r.left - 20, r.top - 9, r.left + 20, r.top - 9, { shiftKey: true }), Math.round(view.x - x), sel.size].join(); view.x = x; place(); }
  empty(); way = [gate, shed]; openIt(path); openIt(gate); sel.clear(); open = 0; draw(); way = [gate, shed]; document.activeElement.blur(); key("Enter"); got.line = [row.map((w) => by(w.id).title).join(">").includes("Gate>Shed"), wins.length].join();
  empty(); openIt(path); win(path).text.focus(); key("t", { altKey: true }); got.toggle = [document.activeElement.closest(".edit") === null]; key("t", { altKey: true }); got.toggle = [...got.toggle, document.activeElement === win(path).text, open === path].join();
  empty(); sel = new Set([shed]); draw(); const into = () => $("bar").querySelector("[data-do=into]"); into().dispatchEvent(new MouseEvent("click", { bubbles: true, detail: 1 })); key("ArrowDown"); const one = +document.activeElement.dataset.from; key("ArrowDown"); const two = +document.activeElement.dataset.from; key("Enter"); got.into = [one !== two, [gate, path].includes(one), !!win(two), $("pop").hidden].join();
  empty(); sel = new Set([shed]); draw(); got.grey = [into().disabled]; sel = new Set([gate]); draw(); got.grey.push(into().disabled); openIt(gate); openIt(shed); got.grey = [...got.grey, win(gate).el.querySelector(".winto").disabled, win(shed).el.querySelector(".winto").disabled].join();
  filesPanel(); use(shed); got.put = String(!document.querySelector("#pFiles [data-put]"));
  return got;`
	var got map[string]string
	want := map[string]string{"box": "true,true,true,Gate,true", "more": "true,true", "pan": "false,40,2", "line": "true,3", "toggle": "true,true,true", "into": "true,true,true,true", "grey": "false,true,true,false", "put": "true"}
	sitePage(t, out, "write", script, &got, "--window-size=1900,1000")
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %v\nwant %v", got, want)
	}
}

// An edit to a passage that the preview isn't on leaves it alone, until something is pressed there, which then plays with the new text, or the
// story comes to what was changed. Home, End and the page keys go where the arrow keys do with Alt or Command
func TestWriteCalmPreview(t *testing.T) {
	out := t.TempDir()
	if err := exec.Command("node", "scripts/site.js", out).Run(); err != nil {
		t.Fatal(err)
	}
	const script = `
  const got = [], nap = (n) => new Promise((r) => setTimeout(r, n)), until = async (f) => { for (let n = 0; !await f(); n++) { if (n > 250) throw new Error("waited for " + f + got); await nap(20); } };
  await until(() => run.at); const w = $("frame").contentWindow, doc = w.document; let plays = 0; const plays0 = w.playStory; w.playStory = (...a) => { plays++; return plays0(...a); };
  const write = async (n, t) => { named(n).text = t; draw(); replay(); await nap(550); await until(() => !run.busy); }, count = () => { const n = plays; plays = 0; return n; }, body = () => doc.body.innerText, tap = async (x) => { const b = () => [...doc.querySelectorAll("button")].find((b) => b.getClientRects().length && x.test(b.textContent)); await until(b); b().click(); };
  for (const chat of ["[chat Alice]\nAlice: ", ""]) {
    const a = chat && "Alice: "; while (run.busy) await nap(20);
    await bring(new File([":: Gate\n" + chat + "Hello\n[[Go in|Hall]]\n[[Leave|Exit]]\n\n:: Hall\n" + a + "Old hall\n[[Out|Yard]]\n[[Stop|Exit]]\n\n:: Yard\n" + a + "Old yard\n[[Back|Gate]]\n[[Stop|Exit]]\n\n:: Exit\n" + a + "Bye\n[ending Done: Bye.]\n"], "walk.twee")); await until(() => run.at && !run.busy); begin(); await until(() => by(run.at)?.title === "Gate" && !run.busy && /Hello/.test(body())); await nap(300);
    count(); await write("Hall", a + "New hall\n[[Out|Yard]]\n[[Stop|Exit]]"); got.push(count(), stale); await write("Gate", chat + "Hi there\n[[Go in|Hall]]\n[[Leave|Exit]]"); got.push(count(), stale, /Hi there/.test(body()));
    await write("Yard", a + "New yard\n[[Back|Gate]]\n[[Stop|Exit]]"); got.push(count()); await tap(/Go in/); await until(() => by(run.at).title === "Hall" && /New hall/.test(body())); got.push(count(), stale, /Old hall/.test(body()));
    await nap(300); await write("Yard", a + "Last yard\n[[Back|Gate]]\n[[Stop|Exit]]"); got.push(count()); await tap(/Out/); await until(() => /Last yard/.test(body())); got.push(count(), by(run.at).title);
    // one that was played already comes in with the next click
    await nap(300); await write("Hall", a + "Third hall\n[[Out|Yard]]\n[[Stop|Exit]]"); got.push(count(), stale); await tap(/Back/); await until(() => by(run.at).title === "Gate" && !run.busy); got.push(count(), stale);
  }
  while (wins.length) shut(wins[0].id); document.activeElement.blur(); getSelection().removeAllRanges(); const key = (k, more) => { document.body.dispatchEvent(new KeyboardEvent("keydown", { key: k, bubbles: true, cancelable: true, ...more })); return [...sel].map((n) => by(n).title).join(); }, same = (k, arrow) => { sel = new Set([named("Hall").id]); draw(); const x = key(k); sel = new Set([named("Hall").id]); draw(); return x === key(arrow, MAC ? { metaKey: true } : { altKey: true }) && x; };
  named("Yard").text = "Bye\n[ending Done: Bye.]"; draw(); got.push(same("Home", "ArrowUp"), same("End", "ArrowDown"), same("PageUp", "ArrowLeft") !== false, same("PageDown", "ArrowRight") !== false);
  return got.map(String);`
	var got []string
	sitePage(t, out, "write", script, &got, "--window-size=1500,900")
	one := "0|true|1|false|true|0|0|true|false|0|1|Yard|0|true|1|false|"
	if s := strings.Join(got, "|"); s != one+one+"Gate|Exit|true|true" {
		t.Errorf("got %q", s)
	}
}

// Older versions of a story: put by before a change, once an hour; looked at without touching the story, and gone back to
func TestWriteOlder(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	if b, err := exec.Command("node", "scripts/site.js", out).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	var got struct {
		Error string
		Got   []string
	}
	sitePage(t, out, "write", `
  const until = async (f) => { for (let n = 0; !await f(); n++) { if (n > 400) throw new Error("waited for " + f); await new Promise((r) => setTimeout(r, 25)); } };
  await until(() => run.at); const got = [], real = Date.now; let gone = 0; Date.now = () => real() + gone; const say = (...a) => got.push(a.join("|"));
  const write = async (w) => { named("Gate").text = "Alice: " + w; draw(); await flush(); await shelf.past.ids(); await new Promise((r) => setTimeout(r, 60)); }, all = async (id) => { const o = []; for (const v of await shelf.past.list(id)) { const [b, m] = await shelf.past.get(id, v.changed); o.push(b.text.match(/Alice: (\w+)/)[1] + [...m.keys()].map((n) => "+" + n).join("")); } return o.join(); };
  const button = () => $("mine").querySelector("[data-past=\"" + id + "\"]"), now = async () => (await shelf.get(id)).text.match(/Alice: (\w+)/)[1];
  await bring(new File([":: StoryTitle\nThe gate\n\n:: Gate\n[chat Alice]\nAlice: none\n[ending Done: Bye.]\n"], "gate_en.twee")); const id = rec.id;
  await write("one"); await write("two"); await stories(); say("new", await all(id), button().disabled, button().getAttribute("aria-label"));
  gone += 37e5; await write("three"); await write("four"); say("an hour on", await all(id));
  // a picture that is replaced is in the version before it
  gone += 37e5; await keepFile("gate.png", new Blob(["a"])); gone += 37e5; await keepFile("gate.png", new Blob(["b"])); say("files", await all(id), await (await shelf.past.get(id, (await shelf.past.list(id))[0].changed))[1].get("gate.png").text());
  await stories(); say("button", button().disabled, button().getAttribute("aria-label")); button().click(); await until(() => $("side").querySelector("[data-at]")); say("list", $("side").querySelectorAll("[data-at]").length, $("side").querySelector(".on").dataset.at);
  // looked at: the story stays as it is, and nothing is kept
  const at = [...$("side").querySelectorAll("[data-at]")].pop(); at.click(); await until(() => !$("older").hidden); await flush(); say("look", named("Gate").text.includes("two"), await now(), (await shelf.list()).length, stored, media.size);
  $("olderNow").click(); await until(() => rec?.id === id && stored); say("back", $("older").hidden, named("Gate").text.includes("four"), media.size);
  // changed: a story of its own
  await lookAt(id, +at.dataset.at); await write("five"); say("changed", $("older").hidden, rec.id !== id, D.title === "The gate (" + new Date(+at.dataset.at).toLocaleDateString(REGION, { dateStyle: "medium" }) + ")", (await shelf.get(rec.id)).title === D.title, (await shelf.get(id)).title, await now(), (await shelf.list()).length); await stories(); say("told", $("mine").textContent.includes("Made from an older version"));
  // gone back to: the one before it is a version too
  await lookAt(id, +at.dataset.at); $("olderBack").click(); await until(() => rec?.id === id && stored && $("older").hidden); say("restored", $("older").hidden, await now(), await all(id), media.size, (await shelf.list()).length, D.title);
  // another version that comes from the account or the library takes its place: always put by, within the hour too
  const n0 = (await shelf.past.list(id)).length; await shelf.keep({ ...await shelf.get(id), changed: Date.now() + 5 }, media); say("replaced", (await shelf.past.list(id)).length - n0);
  // thinned out: after a week the last of each day
  const t0 = new Date(2026, 0, 5, 9).getTime(), r = { ...rec, id: "x" }; for (const h of [0, 2, 4, 30, 32]) await shelf.past.add({ ...r, changed: t0 + h * 36e5 }, media, true, t0 + h * 36e5 + 1); const kept = async () => (await shelf.past.list("x")).map((v) => (v.changed - t0) / 36e5).join(); say("five", await kept());
  await shelf.past.add({ ...r, changed: t0 + 2400 * 36e5 }, media, true, t0 + 2400 * 36e5); say("thinned", await kept());
  await dropHere(id); say("deleted", (await shelf.past.list(id)).length, (await shelf.past.ids()).has("x")); return { got };`, &got)
	want := []string{"new||true|No older versions yet", "an hour on|two", "files|four+gate.png,four,two|a", "button|false|Older versions (stored only in your browser)", "list|4|0",
		"look|true|four|1|false|0", "back|true|true|1", "changed|true|true|true|true|The gate|four|2", "told|true", "restored|true|two|four+gate.png,four+gate.png,four,two|0|2|The gate",
		"replaced|1", "five|32,30,4,2,0", "thinned|2400,32,4", "deleted|0|true"}
	if !reflect.DeepEqual(got.Got, want) {
		t.Errorf("%s\n got %q\nwant %q", got.Error, got.Got, want)
	}
}

// Deleting a passage goes back to what was selected before it: a window, or a passage on the map
func TestWriteDeleteBack(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	if b, err := exec.Command("node", "scripts/site.js", out).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	var got struct {
		Error string
		Got   []string
	}
	sitePage(t, out, "write", `
  for (let n = 0; !run.at && n < 400; n++) await new Promise((r) => setTimeout(r, 25)); const got = [], at = (n) => named(n).id, pick = (...l) => { sel = new Set(l.map(at)); open = 0; draw(); };
  const say = (w) => got.push(w + ": " + [[...sel].map((n) => by(n).title).join("+"), "open " + (by(open)?.title || "none"), wins.map((q) => by(q.id).title).join("+"), wins.some((q) => q.text === document.activeElement) ? "typing" : ""].join("|"));
  const fresh = () => lay(["Ann", "Bea", "Cat", "Dot", "Eve"].map((n, i) => ":: " + n + " {\"position\":\"" + i * 150 + ",100\",\"size\":\"100,100\"}\n[chat Alice]\nAlice: Hello.\n").join("\n")); fresh(); draw();
  pick("Ann"); pick("Bea"); pick("Cat"); remove([at("Cat")]); say("map"); remove([at("Bea")]); say("twice"); back(past, next); say("undone");
  fresh(); pick("Ann"); openIt(at("Bea")); openIt(at("Cat")); remove([at("Cat")]); say("window"); remove([at("Bea")]); say("its card");
  fresh(); openIt(at("Ann")); pick("Dot"); remove([at("Dot")]); say("from the map to the window"); pick("Eve"); shut(at("Ann")); openIt(at("Eve")); remove([at("Eve")]); say("a window that was closed");
  fresh(); pick("Cat"); openIt(at("Ann")); lower(at("Ann")); openIt(at("Bea")); remove([at("Bea")]); say("one they minimised");
  fresh(); openIt(at("Ann")); takeOver(at("Ann"), at("Bea"), [at("Ann")]); takeOver(at("Bea"), at("Cat"), [at("Ann"), at("Bea")]); remove([at("Cat")]); say("in place"); got.push("back: " + wins[0].past.map((n) => by(n).title).join());
  fresh(); pick("Ann", "Bea"); pick("Cat", "Dot"); remove([at("Cat"), at("Dot")]); say("several");
  fresh(); pick("Ann"); growHere(named("Ann")); const made = [...sel][0]; remove([made]); say("made and deleted");
  fresh(); pick("Ann"); remove([at("Eve")]); say("not the one selected"); fresh(); pick("Ann"); remove([at("Ann")]); say("no trail"); return { got };`, &got)
	want := []string{"map: Bea|open none||", "twice: Ann|open none||", "undone: Ann|open none||", "window: Bea|open Bea|Bea|typing", "its card: Ann|open none||",
		"from the map to the window: Ann|open Ann|Ann|typing", "a window that was closed: Ann|open none||", "one they minimised: Ann|open none||", "in place: Bea|open Bea|Bea|typing", "back: Ann", "several: Ann+Bea|open none||",
		"made and deleted: Ann|open none||", "not the one selected: Ann|open none||", "no trail: |open none||"}
	if !reflect.DeepEqual(got.Got, want) {
		t.Errorf("%s\n got %q\nwant %q", got.Error, got.Got, want)
	}
}
