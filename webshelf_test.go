package main

import (
	"encoding/base64"
	"encoding/json"
	"slices"
	"testing"
)

// TestWebShelf checks the start screen's four tabs: the lists of Top and New
// from the stories library, their words and button without a connection, one
// download of a story until its author changes it, and pasted links.
func TestWebShelf(t *testing.T) {
	const script = `
const until = async (f) => { for (let i = 0; i < 1000 && !f(); i++) await new Promise((r) => setTimeout(r, 100)); };
const out = []; setTimeout(() => fetch("/result", { method: "POST", body: JSON.stringify(out) }), 50 * 15000); const asked = [], twee = (name, text) => ":: StoryTitle\n" + name + "\n\n:: Start\n[chat Alice]\nAlice: " + text + "\n* [[Yes->End]]\n\n:: End\nAlice: Good.\n[ending The end]\n";
const enc = new TextEncoder(); let changed = 1, down = false, slow = null, adult = false; const real = window.fetch; LIBRARY = "https://library.test";
const story = (n) => ({ id: "s" + n, title: n === 1 ? "<b>Lamp</b>" : "Pond " + n, author: "Alice", langs: "en de", about: n === 1 ? "Is it dark?" : "", cover: n === 2, changed: 5 });
window.fetch = async (url, o) => {
  url = String(url); if (/^(data|blob):|result$/.test(url)) return real(url, o); asked.push(url.replace(LIBRARY, "") + (o && o.cache === "reload" ? " fresh" : "") + (o && o.body ? " " + o.body : "")); if (down) throw new TypeError("no network"); if (slow) await slow;
  if (url.includes("/api/stories")) { const more = url.includes("after="); return Response.json({ stories: more ? [story(2), story(3)] : [story(1), story(2)], after: more ? undefined : "x~1" }); }
  if (url.endsWith("s1/story.json")) return Response.json({ id: "s1", title: "Lamp", author: "Alice", adult, changed });
  if (url.endsWith("s1/story.zip")) return new Response(Uint8Array.from(atob(ZIPS[changed]), (c) => c.charCodeAt(0)));
  if (url.endsWith("/tale")) return new Response(twee("Tale", "Hi."), { headers: { "content-type": "text/plain" } });
  if (url.endsWith("/api/ending")) return Response.json({});
  return new Response("", { status: 404 });
};
const take = handleInput, seen = () => asked.splice(0).join(", "), net = () => [...document.querySelectorAll("#netList li")].map((li) => li.querySelector("b").textContent + "/" + li.querySelector("small").textContent + (li.querySelector("img") ? "/pic" : "")).join(", ");
const tab = async (t) => { $("#tab-" + t).click(); await until(() => !LT[t] || !LT[t].busy); }, shown = () => [...document.querySelectorAll("#start .pane")].filter((p) => !p.hidden).map((p) => p.id).join() + " " + $("#libTabs [aria-selected=true]").textContent;
await boot(); await until(() => LT.top && !LT.top.busy); out.push(shown() + " | " + seen()); out.push(net() + " | " + document.querySelector("#netList .about").textContent + " | " + $("#netMore").hidden);
$("#netMore").click(); await until(() => !LT.top.busy); out.push(net().split(", ").length + " " + $("#netMore").hidden + " " + seen());
await tab("new"); out.push(shown() + " | " + seen()); await tab("new"); out.push(seen());
down = true; await tab("new"); out.push($("#netMsg").textContent + " " + $("#netAgain").textContent + " " + $("#netList").children.length); down = false; seen(); $("#netAgain").click(); await until(() => !LT.new.busy); out.push($("#netMsg").hidden + " " + $("#netAgain").hidden + " " + seen());
// a pull with a finger
const box = $("#libNet"), touch = (y) => [new Touch({ identifier: 1, target: box, clientX: 50, clientY: y })], pull = (to) => { box.dispatchEvent(new TouchEvent("touchstart", { touches: touch(100) })); for (let y = 110; y <= to; y += 10) box.dispatchEvent(new TouchEvent("touchmove", { touches: touch(y), cancelable: true })); box.dispatchEvent(new TouchEvent("touchend", { touches: [] })); };
pull(150); out.push("short: " + seen()); pull(300); await until(() => !LT.new.busy); out.push("long: " + seen());
await tab("import"); out.push(shown() + " | " + $("#libOpen").textContent + " | " + $("#linkLabel").textContent); await tab("you"); out.push(shown() + " " + ($("#libNone").textContent.length > 10));
// a story of the library
await openLink("s1"); await sleep(4000); out.push(CS.S.title + " " + said().join() + " | " + seen()); out.push(LIB.list.map((x) => x.pub + " " + x.ver).join());
csAnswer(0); await sleep(9000); await until(() => asked.length); out.push(seen()); csAgain(null); await sleep(4000); csAnswer(0); await sleep(9000); out.push("told once: " + seen());
await openLink("s1"); out.push("kept: " + seen()); down = true; out.push("offline: " + await openLink("s1") + " " + seen()); down = false; changed = 2; await openLink("s1"); await sleep(4000); out.push("newer: " + seen() + ", kept " + LIB.list.map((x) => x.ver).join() + " " + said().join().includes("Version 2."));
// links
showStart(); out.push(shown()); await openUrl("campfires.ink/de/stories/s1?x"); out.push(seen()); showStart(); await openUrl("https://stories.campfires.ink/gone/play/"); out.push(seen() + " " + $("#startMsg").textContent.slice(0, 30)); await openUrl("other.test/tale"); await sleep(3000); out.push(CS.S.title + " " + seen() + " " + LIB.list.length + " " + ("pub" in LIB.list[0]));
showStart(); await openUrl("https://other.test/none"); out.push($("#startMsg").textContent.slice(0, 30)); seen();
for (const u of ["https://campfires.ink/stories/", "https://campfires.ink.evil.test/stories/s1", "https://evil.test/campfires.ink/stories/s1", "campfire://story/a-b"]) out.push(linkId(u) || "-");
down = true; showStart(); for (const id of ["s9"]) out.push(await openLink(id) + " " + $("#startMsg").textContent.slice(0, 20)); down = false;
adult = true; changed = 3; const wait = openLink("s1"); await until(() => !$("#modalWrap").hidden); out.push($("#modalText").textContent.slice(0, 24)); $("#modalBtns").children[0].click(); out.push(String(await wait));
LIBRARY = ""; LT.at = ""; showStart(); out.push($("#tab-top").hidden + " " + $("#tab-new").hidden + " " + $("#tab-you").hidden);
return out;`
	var got []string
	zips := []string{""}
	for _, v := range []string{"1", "2", "3"} {
		zips = append(zips, base64.StdEncoding.EncodeToString([]byte(zipOf(t, map[string]string{"lamp.twee": ":: StoryTitle\nLamp\n\n:: Start\n[chat Alice]\nAlice: Version " + v + ".\n* [[Yes->End]]\n\n:: End\nAlice: Good.\n[ending The end]\n"}))))
	}
	b, err := json.Marshal(zips)
	if err != nil {
		t.Fatal(err)
	}
	webPage(t, "", "const ZIPS = "+string(b)+";"+script, &got)
	want := []string{
		"libNet Top | /api/stories?order=top",
		"<b>Lamp</b>/Alice · English, Deutsch, Pond 2/Alice · English, Deutsch/pic | Is it dark? | false",
		"6 true /api/stories?order=top&after=x%7E1",
		"libNet New | /api/stories?",
		"/api/stories? fresh",
		"campfires.ink can’t be reached. Check your connection. Retry 2",
		"true true /api/stories? fresh",
		"short: ",
		"long: /api/stories? fresh",
		"welcome Import | Open… | Or paste a link to a story",
		"lib You true",
		"Lamp Version 1.,* | /s1/story.json, /s1/story.zip, /s1/cover?1",
		"s1 1",
		"/api/ending {\"story\":\"s1\",\"picks\":1}",
		"told once: ",
		"kept: /s1/story.json",
		"offline: true /s1/story.json",
		"newer: /s1/story.json, /s1/story.zip, /s1/cover?2, kept 2 true",
		"lib You",
		"/s1/story.json",
		"/gone/story.json There is no story at this link",
		"Tale https://other.test/tale 2 false",
		"Nothing could be loaded from t",
		"-",
		"-",
		"-",
		"a-b",
		"false campfires.ink can’t ",
		"This story is for adults",
		"false",
		"true true false",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// TestWebPictures checks the pictures of the stories in My library: a published
// story's from the library, asked for once and there without a connection;
// someone's in a story of one's own; and the flame where there is none or it
// can't be had.
func TestWebPictures(t *testing.T) {
	const script = `
const until = async (f) => { for (let i = 0; i < 1000 && !f(); i++) await new Promise((r) => setTimeout(r, 100)); };
const c = document.createElement("canvas"); c.width = 400; c.height = 300; c.getContext("2d").fillRect(0, 0, 400, 300); const png = await new Promise((r) => { c.toBlob(r, "image/png"); });
const out = [], real = window.fetch; let covers = 0; LIBRARY = "https://library.test";
window.fetch = async (url, o) => {
  url = String(url); if (/^(data|blob):|result$/.test(url)) return real(url, o);
  if (/cover/.test(url)) { covers++; return new Response(png); }
  if (url.endsWith("s1/story.json")) return Response.json({ id: "s1", title: "Lamp", adult: false, changed: 7 });
  if (url.endsWith("s1/story.zip")) return new Response(Uint8Array.from(atob(ZIP), (x) => x.charCodeAt(0)));
  return new Response("", { status: 404 });
};
const item = (name, data) => ({ file: new File([data], name), path: name }), pic = (id) => (LIB.list.find((x) => x.id === id) || {}).pic;
const rows = () => [...document.querySelectorAll("#libList li")].map((li) => { const go = li.querySelector(".go"); return li.querySelector("b").textContent + " " + go.firstElementChild.tagName; }).join(", ");
await boot(); await openLink("s1"); const lamp = G.gameId; await until(() => pic(lamp)); const b = await createImageBitmap(pic(lamp)); out.push(b.width + "x" + b.height + " " + covers + " " + LIB.list[0].pub);
await handleInput(lamp); await sleep(3000); out.push("again: " + covers + " " + !!pic(lamp));
await handleInput([item("pond.twee", ":: StoryTitle\nPond\n\n:: Start\n[chat Alice]\nAlice: Hello.\n[wait 1d]\n[profile Alice alice.png: Up late.]\nAlice: Look.\n"), item("alice.png", png)]); const pond = G.gameId; await until(() => pic(pond) !== undefined); out.push("own: " + (pic(pond) instanceof Blob));
await handleInput([item("reed.twee", ":: StoryTitle\nReed\n\n:: Start\n[chat Bob]\nBob: Hello.\n")]); const reed = G.gameId; await until(() => pic(reed) !== undefined); out.push("none: " + JSON.stringify(pic(reed)));
await libChange((l) => [...l, { id: "link:far", title: "Far", at: 1, link: "https://library.test/far/play/" }]); showStart(); const far = [...document.querySelectorAll("#libList img")].pop(); out.push(rows() + " " + far.src); LT.at = "you"; libShow(); await until(() => !document.querySelector("#libList li:last-child img")); out.push(rows());
return out;`
	var got []string
	zip := base64.StdEncoding.EncodeToString([]byte(zipOf(t, map[string]string{"lamp.twee": ":: StoryTitle\nLamp\n\n:: Start\n[chat Alice]\nAlice: Hi.\n"})))
	webPage(t, "", `const ZIP = "`+zip+`";`+script, &got)
	want := []string{"168x168 1 s1", "again: 1 true", "own: true", `none: ""`,
		"Reed I, Pond IMG, Lamp IMG, Far IMG https://library.test/far/cover", "Reed I, Pond IMG, Lamp IMG, Far I"}
	if !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}
