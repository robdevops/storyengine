package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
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
  const real = window.fetch, out = async () => { const was = rec.id; await published("k"); document.querySelector("[data-out]").click(); await until(() => rec && rec.id !== was); }; window.fetch = (u, o) => (String(u) === "https://stories.test/gate-x/story.zip" ? Promise.resolve(new Response(zip)) : real(u, o));
  library.call = async () => ({ stories: [{ id: "gate-x", title: "The gate", author: "Alice", about: "It shuts.", genre: "drama", status: "live" }] });
  await out(); const first = rec.id; got.push(whole() === text, rec.web, rec.about.genre, !!rec.dirty, media.size); await load(...blank(), true); await out(); got.push(rec.id === first);
  $("bStory").click(); $("menu").querySelector("[data-t=out]").click(); await until(() => $("outCopy")); $("outLink").value = "https://campfires.ink/stories/gate-x/"; library.call = async () => ({ stories: [] }); await published(); $("outLink").value = "https://campfires.ink/stories/gate-x/"; $("outCopy").click(); await until(() => rec.id !== first); got.push(!!rec.web, D.title);
  // touch: a finger on a passage moves the map, and once it is selected the passage; held, it selects more; two zoom
  map.setPointerCapture = () => {}; $("side").hidden = true; fit(); const touch = (type, id, x, y, at = map) => at.dispatchEvent(new PointerEvent("pointer" + type, { bubbles: true, pointerId: id, pointerType: "touch", clientX: x, clientY: y, isPrimary: id === 7 })), card = (t) => [...$("cards").querySelectorAll("[data-id]")].find((c) => +c.dataset.id === named(t).id), look = view.x, had = named("Open").x;
  touch("down", 7, 300, 300, card("Open")); touch("move", 7, 340, 300); touch("up", 7, 340, 300); got.push(view.x - look, sel.size); await new Promise((r) => setTimeout(r, 460)); touch("down", 7, 300, 300, card("Open")); touch("up", 7, 300, 300); got.push(sel.size); await new Promise((r) => setTimeout(r, 460));
  touch("down", 7, 300, 300, card("Open")); touch("move", 7, 340, 300); touch("up", 7, 340, 300); got.push(Math.round((named("Open").x - had) * view.z)); touch("down", 7, 300, 300, card("Shut")); await new Promise((r) => setTimeout(r, 500)); touch("up", 7, 300, 300); got.push(sel.size);
  const z = view.z; touch("down", 7, 300, 300); touch("down", 8, 400, 300); touch("move", 8, 350, 300); touch("up", 8, 350, 300); touch("up", 7, 300, 300); got.push(Math.round(100 * view.z / z), sel.size);
  return { got, text };
`
	var got struct {
		Error, Text string
		Got         []any
	}
	sitePage(t, out, "write", script, &got)
	if want := []any{"Base camp", false, 1.0, 1.0, false, 1.0, "[profile Alice alice.png]", 0.0,
		"the-gate_en.twee", "The gate", "Start", "300,200", "200,100", true, true, true,
		"Alice", false, true, "alice.png", "skin: paper\nlight mine: ff0000", true, 3.0,
		true, "gate-x", "drama", false, 1.0, true, false, "The gate",
		40.0, 0.0, 1.0, 40.0, 2.0, 50.0, 2.0}; !reflect.DeepEqual(got.Got, want) {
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
  const was = toldText("de"), zip = await packed((await shelf.folder(rec, media)).map((f) => ({ ...f, name: "gate/" + f.name }))); await bring(new File([zip], "gate.zip")); got.push(rec.file, Object.keys(rec.tr).join(), howFar(tally(rec.tr.de)), toldText("de") === was);
  // one whose lines are not the story's is kept as it is; one of another story is refused
  const other = adopted("a_fr.twee", toldText("de").replace("[wait 10s]\n", "")); got.push(Object.keys(other.whole).join(), adopted("a_fr.twee", ":: X\n[chat Bob]\nBob: Hi.") === null);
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

// Test readers' notes, imported: listed by passage, marked on the map, kept
// with the story but in none of its files, and gone one by one.
func TestWriteNotes(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no Node")
	}
	out := t.TempDir()
	if b, err := exec.Command("node", "scripts/site.js", out).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	const script = `
  const until = async (f) => { for (let n = 0; !await f(); n++) { if (n > 400) throw new Error("waited for " + f); await new Promise((r) => setTimeout(r, 20)); } };
  await until(() => run.at); const got = [], side = $("side"), notes = (t) => new File([t], "n.json"), text = ` + "`" + testNotes + "`" + `; await bring(new File([` + "`" + testNotesStory + "`" + `], "gate.twee"));
  for (const t of ["{}", text.replaceAll("Start", "Elsewhere").replaceAll("Open", "Elsewhere").replaceAll("Alice is asleep", "Hm")]) got.push(await bring(notes(t)).then(() => "", (e) => e.message.split(".").slice(-3)[0]));
  await bring(notes(text)); await bring(notes(text)); got.push(rec.notes.length, [...side.querySelectorAll("h3")].map((h) => h.textContent).join(), [...document.querySelectorAll(".jot")].map((e) => e.textContent).join(), [...side.querySelector(".jotted").children].slice(0, 3).map((e) => e.textContent).join("; "));
  rename(named("Open"), "Ajar"); jotsPanel(); got.push(side.querySelectorAll("h3")[1].textContent); side.querySelector('[data-jot="2"]').click(); const w = win(named("Ajar").id); got.push(w.text.value.slice(w.text.selectionStart, w.text.selectionEnd));
  side.querySelector('[data-done="0"]').click(); await save(); got.push((await shelf.get(rec.id)).notes.length, (await shelf.folder(rec, media)).length); return { got };
`
	var got struct {
		Error string
		Got   []any
	}
	sitePage(t, out, "write", script, &got)
	if want := []any{"json has no test notes in it", "None of these notes is on a passage of this story", 3.0, "Start,Open", "2 notes,1 note",
		"Why two?; Alice Bring 2 lamps.; lamps: 2", "Ajar", "Alice is asleep", 2.0, 1.0}; !reflect.DeepEqual(got.Got, want) {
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
  // over the size a phone can hold it asks first; far over it, it refuses
  file = null; const size = (n) => { media.set("big.mp4", { size: n }); exportPage(); }; size(2e7); got.push($("sure").open, $("sureYes").textContent); $("sure").close(); size(9e8); got.push($("sure").open, $("toast").textContent.includes("too much for one page"), file); media.delete("big.mp4");
  return { got };
`
	var got struct {
		Error string
		Got   []any
	}
	sitePage(t, out, "write", script, &got)
	if want := []any{false, false, "A <b> & {{ID}}", true, true, "alice.png", true, "Export", false, true, nil}; !reflect.DeepEqual(got.Got, want) {
		t.Errorf("%s\n got %v\nwant %v", got.Error, got.Got, want)
	}
}
