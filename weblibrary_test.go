package main

import (
	"slices"
	"testing"
)

// TestWebLibrary checks the player's library: every story opened is kept and
// listed with the last one first, and opens again where it was left; one
// deleted goes with its files, but not its place; one that can't be kept
// doesn't open by itself; the one story kept by an older page joins the list;
// and the app tells of the messages of a story that isn't on the screen.
func TestWebLibrary(t *testing.T) {
	const script = `
const until = async (f) => { for (let i = 0; i < 2000 && !f(); i++) await new Promise((r) => setTimeout(r, 100)); };
const out = [], file = (name, text) => ({ file: new File([text], name), path: name });
const rows = () => [...document.querySelectorAll("#libList li")].map((li) => (li.className || "-") + " " + li.querySelector("b").textContent).join(", ");
const keys = () => dbRun("files", "readonly", (st) => st.getAllKeys());
const go = async (n) => { document.querySelectorAll("#libList .go")[n].click(); await until(() => !loading); };
const lamp = ":: StoryTitle\nLamp\n\n:: Start\n[chat Alice]\nAlice: Is it dark?\n* [[Yes->Dark]]\n* [[No->Light]]\n\n:: Dark\nAlice: Then wait there.\n[wait 1d]\nAlice: Morning.\n\n:: Light\nAlice: Good.\n", pond = ":: StoryTitle\nPond\n\n:: Start\n[chat Bob]\nBob: The ducks left.\n";
await boot(); out.push("empty: " + $("#lib").hidden + " " + $("#welcome").hidden + " " + LT.at);
await handleInput([file("lamp.twee", lamp)]); await sleep(9000); csAnswer(0); await sleep(9000); const place = said().join();
showStart(); out.push(rows() + " | " + $("#tab-you").textContent + " | " + $("#libOpen").textContent + " | " + $("#welcome").hidden);
await handleInput([file("pond.twee", pond)]); await sleep(9000); showStart(); out.push(rows());
await go(1); out.push(CS.S.title + " " + (said().join() === place) + " " + $("#start").hidden + " " + (await kvGet("now") === G.gameId));
showStart(); out.push(rows()); const id = G.gameId;
out.push("tells: " + libAhead().map((x) => x.chat.replace(id, "ID").replace("\n", "|") + " " + x.body).join());
const its = libAhead()[0].chat; await handleInput([file("pond.twee", pond)]); await sleep(9000); showStart(); out.push("tells: " + libAhead().length + " " + rows()); await libTap(its); out.push("tapped: " + CS.S.title);
// a story that can't be kept
const real = IDBObjectStore.prototype.put; IDBObjectStore.prototype.put = function (v, k) { if (String(k).includes("reed")) throw new DOMException("full", "QuotaExceededError"); return real.call(this, v, k); };
await handleInput([file("reed.twee", pond.replace("Pond", "Reed"))]); IDBObjectStore.prototype.put = real;
out.push("full: " + CS.S.title + " " + (await loadStoredFiles()).size + " " + LIB.list.length + " " + /no room/.test($("#toasts").textContent));
// deleted, with the story open, and opened again
await handleInput(LIB.list.find((s) => s.title === "Lamp").id); showStart(); const lib = LIB.list.length;
document.querySelector("#libList li.on .bin").click(); await until(() => !$("#modalWrap").hidden); out.push($("#modalText").textContent); [...$("#modalBtns").children].pop().click(); await until(() => !CS.on && LIB.list.length < lib);
out.push("deleted: " + (lib - LIB.list.length) + " " + rows() + " " + CS.on + " " + $("#startBack").hidden + " " + (await keys()).filter((k) => k.includes("lamp")).length);
await handleInput([file("lamp.twee", lamp)]); await sleep(1000); out.push("again: " + (said().join() === place));
// what an older page kept
await dbRun("kv", "readwrite", (st) => { st.clear(); }); await dbRun("files", "readwrite", (st) => { st.clear(); st.put({ name: "cst/lamp.twee", path: "lamp.twee", blob: new Blob([lamp]) }, "cst/lamp.twee"); }); LIB.list = [];
chatStop(); await bootStory(); out.push("older: " + CS.S.title + " " + LIB.list.length + " " + (await keys()).every((k) => k.includes("\0")) + " " + (await loadStoredFiles()).size);
return out;`
	var got []string
	webPage(t, "", script, &got)
	want := []string{
		"empty: true false import",
		"on Lamp | You | Open… | true",
		"on Pond, - Lamp",
		"Lamp true true true",
		"on Lamp, - Pond",
		"tells: story:ID|Alice Morning.",
		"tells: 0 on Pond, - Lamp", "tapped: Lamp",
		"full: Reed 0 2 true",
		"Delete “Lamp” from your library? Your place in it is kept.",
		"deleted: 1 - Pond false true 0",
		"again: true",
		"older: Lamp 1 true 1",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}
