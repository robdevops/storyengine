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
		true, "gate-x", "drama", false, 1.0, true, false, "The gate"}; !reflect.DeepEqual(got.Got, want) {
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
