package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// TestWebAhead checks what the web player tells the mobile app to notify of
// while it is away: the next message to come, once, also after a wait, and
// the reminders of the question the story stops at; nothing of the player's
// own lines, nor of a story that has ended.
func TestWebAhead(t *testing.T) {
	stubs := webCode(t, []string{"function csAhead(", "const csPace = ", "const csWaitLen = "})
	script := stubs + `
const oneLine = (s) => s, notifyText = (s) => s, CHATLOOK = { brief: (m) => m.text }, csChat = (id) => CS.chats.find((c) => c.id === id);
const S = CHATS.stories([{ name: "gate.twee", text: ` + "`" + `:: Start
[chat Alice]
Alice: The gate is open.
Alice: Which one?
[wait 1200s]
[group Keepers: Alice, Bob]
Bob: Both of them.
Alice: Oh no.
[[Shut it|End]]
[[Prop it|End]]

:: End
Alice: Done.
[ending Shut]
` + "`" + ` }]).stories[0].langs[0].make();
let CS; const now = 1e12, out = [];
const see = (st, T, n) => { CS = { S, st, T, chats: [{ id: "Alice", title: "Alice" }, { id: "Keepers", title: "Keepers", group: true }], K: { n, at: now, seed: 1, start: 0 } }; const path = JSON.stringify(st.path); out.push(csAhead().map((x) => [Math.round((x.at - now) / 60000), x.chat, x.body].join(" / "))); if (JSON.stringify(st.path) !== path) out.push(["the play moved"]); };
let st = S.start(0, {}), T = S.play(st, {}); see(st, T, 0); see(st, T, T.events.length);
T = S.play(st, { g: 1 }); see(st, T, T.events.length); CS.K.rem = 1; out.push(csAhead().map((x) => x.title));
T = S.play(st, { c: 0 }); see(st, T, T.events.length);
console.log(JSON.stringify(out));
`
	var got [][]string
	webChat(t, script, &got)
	hour, day := "80 / Keepers / Alice is waiting for you", "1460 / Keepers / Alice is waiting for you"
	want := [][]string{{"0 / Alice / The gate is open.", hour, day}, {"20 / Keepers / Bob: Both of them.", hour, day},
		{"60 / Keepers / Alice is waiting for you", "1440 / Keepers / Alice is waiting for you"}, {"Keepers"}, {}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// mobilePage stands in for what mobile/app.js finds in the app.
const mobilePage = `
const kept = JSON.parse(process.argv[2]), log = [], on = {};
class Storage { constructor(o) { Object.assign(this, o); } getItem(k) { return k in this ? this[k] : null; } setItem(k, v) { this[k] = v; } removeItem(k) { delete this[k]; } }
globalThis.Storage = Storage;
globalThis.window = globalThis; globalThis.localStorage = new Storage(JSON.parse(process.argv[3]));
globalThis.document = { hidden: false, addEventListener: (k, f) => { on[k] = f; } }; globalThis.addEventListener = () => {}; globalThis.location = { reload: () => log.push("reload") };
globalThis.Capacitor = { addListener() {}, nativePromise: async (p, m, o) => { if (m === "keys") return { keys: Object.keys(kept) }; if (m === "get") return { value: kept[o.key] }; if (m === "set" && p === "Preferences") kept[o.key] = o.value; if (m === "remove") delete kept[o.key]; if (o.list) log.push("notes " + o.list.map((n) => n.title + ": " + n.body + (n.loud ? "!" : "")) + (o.pic ? " " + o.pic : "")); return { display: "granted" }; } };
`

// TestMobileSaves checks the mobile app's saves: each of the player's writes
// is kept in the app's own storage too, and put back when the page has lost
// it, before the player starts; and that one notification is asked for as a
// list of one, with the picture told before, and dropped when the app is
// back on the screen.
func TestMobileSaves(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	app, err := os.ReadFile(filepath.Join("mobile", "app.js"))
	if err != nil {
		t.Fatal(err)
	}
	const after = `
(async () => {
  await Promise.race([STORY_APP.ready, new Promise((r) => setTimeout(r, 50))]);
  if (!log.includes("reload")) { localStorage.setItem("save", "2"); localStorage.removeItem("old"); }
  new Notification("Alice", { body: "Hi" }); STORY_APP.picture("data:1"); new Notification("Bob", { body: "Hi", silent: true }); on.visibilitychange();
  console.log(JSON.stringify({ kept, page: { ...localStorage }, log }));
})();
`
	file := filepath.Join(t.TempDir(), "run.js")
	if err := os.WriteFile(file, []byte(mobilePage+string(app)+after), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, x := range []struct{ name, kept, page, want string }{
		{"same", `{"old":"1"}`, `{"old":"1"}`, `{"kept":{"save":"2"},"page":{"save":"2"},"log":["notes ","notes Alice: Hi!","notes Bob: Hi data:1","notes "]}`},
		{"lost", `{"save":"1"}`, `{"other":"1"}`, `{"kept":{"save":"1"},"page":{"save":"1"},"log":["notes ","reload","notes Alice: Hi!","notes Bob: Hi data:1","notes "]}`},
	} {
		b, err := exec.Command(node, file, x.kept, x.page).CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", x.name, err, b)
		}
		var got, want any
		if err := json.Unmarshal(b, &got); err != nil {
			t.Fatalf("%s: %v in %q", x.name, err, b)
		}
		if err := json.Unmarshal([]byte(x.want), &want); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %s, want %s", x.name, strings.TrimSpace(string(b)), x.want)
		}
	}
}

// TestWebMark checks that the app is told the picture of the story open, or
// else of the one viewed last, for its notifications, each once, and of none
// where the story has none.
func TestWebMark(t *testing.T) {
	const script = `
const c = el("canvas"); c.width = c.height = 40; const png = await new Promise((r) => c.toBlob(r, "image/png")), pics = window.pics;
const told = async (want) => { const last = () => pics.length ? pics.at(-1).slice(0, 11) : "none"; for (let i = 0; i < 100 && last() !== want; i++) await new Promise((r) => setTimeout(r, 200)); const l = last(); pics.length = 0; return l; }; // (the one before is sometimes told once more meanwhile)
const open = (title, pic) => handleInput([{ path: "g/" + title + ".twee", file: new File([":: StoryTitle\n" + title + "\n\n:: Start\n" + (pic ? "[profile Alice face.png]\n" : "") + "[chat Alice]\nAlice: Hello.\n[[Hi|Start]]\n"], title + ".twee") }, ...(pic ? [{ path: "g/media/face.png", file: new File([png], "face.png") }] : [])]);
const out = []; LIB.list = await kvGet("lib") || []; await open("Gate", true); while (LIB.list[0].pic === undefined) await new Promise((r) => setTimeout(r, 200)); await told("data:image/"); pics.length = 0; await libMark(); out.push(pics.length, typeof LIB.list[0].pic === "string" ? "none" : LIB.list[0].pic.size > 0);
await open("Pond", false); out.push(await told("")); const pond = LIB.list[0].id; await libGo(LIB.list[1].id); out.push(await told("data:image/"), LIB.list[0].id !== pond);
CS.on = false; E = null; await libMark(); out.push(pics.length); LIB.list.reverse(); await libMark(); out.push(await told(""));
await open("Gate", true); await told("data:image/"); G.gameId = "unkept"; await libMark(); out.push(pics.splice(0).join() === ""); return out;`
	var got []any
	webPage(t, `window.pics = []; window.STORY_APP = { ready: null, link: async () => "", linked() {}, story: async () => null, ahead() {}, opened() {}, full() {}, picture: (u) => window.pics.push(u) };`, script, &got)
	want := []any{0.0, true, "", "data:image/", true, 0.0, "", true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// TestMobileUpdate checks when the mobile app knows of a newer build of its
// own: by the number in the nightly release's text, which the workflow writes,
// for its own id only, and the same of the two apps there; and that it asks
// again soon only after an answer that failed.
func TestMobileUpdate(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	app, err := os.ReadFile(filepath.Join("mobile", "app.js"))
	if err != nil {
		t.Fatal(err)
	}
	flow, err := os.ReadFile(filepath.Join(".github", "workflows", "nightly.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(flow), `--notes "Build $(git rev-list --count HEAD). `) {
		t.Error("the release doesn't say its build number")
	}
	const run = `
(async () => {
  const native = Capacitor.nativePromise, out = [], seen = []; let id = "org.robstevens.campfire", body = "Build 41. An app.", status = 200, story = false;
  Capacitor.nativePromise = async (p, m, o) => (m === "getInfo" ? { id, build: "40" } : native(p, m, o));
  globalThis.fetch = async (url) => { if (url === "default.zip") return { ok: story }; seen.push(url); return { ok: status === 200, status, json: async () => ({ body }) }; };
  let now = Date.now(); Date.now = () => now; const ask = async () => { now += 700000; out.push(await STORY_APP.update()); };
  await ask(); story = true; await ask(); body = "Build 40. An app."; await ask(); body = "An app."; await ask(); status = 404; await ask(); status = 200; body = "Build 50."; out.push(await STORY_APP.update()); const n = seen.length; await STORY_APP.update(); out.push(seen.length - n);
  id = "com.example.gate"; await ask(); out.push(seen.length - n, new Set(seen).size, seen[0]); console.log(JSON.stringify(out));
})();
`
	file := filepath.Join(t.TempDir(), "run.js")
	if err := os.WriteFile(file, []byte(mobilePage+string(app)+run), 0o600); err != nil {
		t.Fatal(err)
	}
	b, err := exec.Command(node, file, "{}", "{}").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, b)
	}
	const at = "https://github.com/robdevops/storyengine/releases/download/nightly-android/campfire-engine"
	want := `["` + at + `.apk","` + at + `-example.apk","","","","` + at + `-example.apk",0,"",0,1,"https://api.github.com/repos/robdevops/storyengine/releases/tags/nightly-android"]`
	if got := strings.TrimSpace(string(b)); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

// TestMobileLinks checks that a link that starts the mobile app opens once,
// though Android tells of it again when the player listens, and that a later
// tap on it opens it again.
func TestMobileLinks(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	app, err := os.ReadFile(filepath.Join("mobile", "app.js"))
	if err != nil {
		t.Fatal(err)
	}
	const before = `
const held = [], heard = [], told = Capacitor.nativePromise; let start = process.argv[4]; globalThis.sessionStorage = new Storage({});
const tap = (url) => heard.length ? heard.forEach((f) => f({ url })) : held.push(url);
Capacitor.addListener = (p, e, f) => { if (e === "appUrlOpen") { heard.push(f); for (const url of held.splice(0)) f({ url }); } };
Capacitor.nativePromise = async (p, m, o) => m === "getLaunchUrl" ? { url: start } : told(p, m, o);
`
	const after = `
(async () => {
  const opened = [], open = (id) => opened.push(id); await STORY_APP.ready;
  if (start) tap(start); const id = await STORY_APP.link(); if (id) open(id);
  STORY_APP.linked(open); const once = opened.length; tap("campfire://story/the-gate"); tap("https://campfires.ink/stories/the-bell/");
  console.log(JSON.stringify([once, ...opened]));
})();
`
	file := filepath.Join(t.TempDir(), "run.js")
	if err := os.WriteFile(file, []byte(mobilePage+before+string(app)+after), 0o600); err != nil {
		t.Fatal(err)
	}
	for start, want := range map[string]string{
		"campfire://story/the-gate":   `[1,"the-gate","the-gate","the-bell"]`,
		"":                            `[0,"the-gate","the-bell"]`,
		"https://campfires.ink/play/": `[0,"the-gate","the-bell"]`,
	} {
		b, err := exec.Command(node, file, "{}", "{}", start).CombinedOutput()
		if got := strings.TrimSpace(string(b)); err != nil || got != want {
			t.Errorf("%q: %v, opened %s, want %s", start, err, got, want)
		}
	}
}

// TestWebMissed checks the notification of a message whose balloon went
// untouched: one, of the message's chat, until it is cleared, and none with
// the page away, with notifications off or without the permission.
func TestWebMissed(t *testing.T) {
	script := webCode(t, []string{"function csMissed("}) + `
const out = [], window = { Notification: 1 }, Notification = { permission: "granted" }, document = { hidden: false }, NT = { open: null, here: null }, G = { gameId: "gate" };
const oneLine = (s) => s, notifyText = (s) => s, notifyIcon = () => "", CHATLOOK = { brief: (m) => m.text }, notifyMode = () => mode; let mode = "off", now = [];
const notifyShow = (title, o) => { now.push(title + " / " + o.body + " / " + o.data); NT.open = 1; NT.here = null; };
const say = () => { now = []; csMissed({ id: "Keepers", title: "The keepers", group: true }, { who: "Bob", text: "Hello?" }); out.push([...now, String(NT.here)]); };
say(); mode = "grouped"; document.hidden = true; say(); document.hidden = false; Notification.permission = "denied"; say();
Notification.permission = "granted"; say(); say();
console.log(JSON.stringify(out));
`
	var got [][]string
	webChat(t, script, &got)
	want := [][]string{{"null"}, {"null"}, {"null"}, {"The keepers / Bob: Hello? / Keepers", "Keepers"}, {"Keepers"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestWebKeepsOpen: a new game that can't be started leaves the story that
// was open to go back to, started again if it was put away already, and no
// way back if the browser kept no copy of it.
func TestWebKeepsOpen(t *testing.T) {
	var got []string
	webParts(t, []string{"function startMsg(", "function showStart(", "const openFiles = ", "let loading = ", "async function handleInput(", "async function startGame("}, `
const libWord = (k) => k, lsSet = () => {}, lsGet = () => null, LT = { at: "" }, LIB = { list: [] }, LIBRARY = "", nodes = {}, $ = (s) => (nodes[s] = nodes[s] || { hidden: true, classList: { toggle() {} } }), none = () => {}, G = {}, NET = {}, UC = {}, CS = {}, SC = {}, APPCODE = "", PACK = "", musicEl = { pause() {} }; let E = null, bad, looked;
const closeMenu = none, allowedStart = none, fanTake = () => [], stopFade = none, scnLoopsSync = none, netShow = none, uniShow = none, csShow = none, libShow = none, libPicture = none, libLeave = none, baseName = (p) => p, tabSeen = () => { looked = !loading; }, chatStop = none, netStop = none, uniStop = none, isChatFiles = () => false, chatGather = async () => null, gather = async () => [{ name: "a", cls: "" }], fresh = new Map(), selectFiles = async () => fresh;
const validate = (f) => ({ missing: f === fresh && bad === "early" ? ["its texts"] : [], twee: true }), startTwee = async (f) => { E = f; if (f === fresh) throw new Error("It cannot run."); $("#start").hidden = true; $("#app").hidden = false; };
(async () => { const out = [], old = new Map([["story", 1]]); for ([bad, E] of [["late", old], ["early", old], ["late", null]]) { G.files = E; looked = false; showStart(""); await handleInput([{ path: "a" }]); out.push([$("#startMsg").textContent.split("\n")[0], $("#start").hidden ? "gone" : "shown", $("#app").hidden ? "hidden" : "seen", $("#startBack").hidden ? "no way back" : "back", E === old, G.files === fresh, looked].join()); } console.log(JSON.stringify(out)); })();`, &got)
	want := []string{"It cannot run.,shown,hidden,back,true,false,true", "Some required files are missing:,shown,hidden,back,true,false,true", "It cannot run.,shown,hidden,no way back,false,true,true"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// TestMobileLinksOff checks what the mobile app tells the player of links to
// published stories: whether they open in it, what turning that off asks of
// the app, and nothing where the app has no such choice.
func TestMobileLinksOff(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	app, err := os.ReadFile(filepath.Join("mobile", "app.js"))
	if err != nil {
		t.Fatal(err)
	}
	const before = `
const told = Capacitor.nativePromise; let on = process.argv[4] === "on" ? true : undefined;
Capacitor.nativePromise = async (p, m, o) => { if (m !== "links") return told(p, m, o); if (o.on !== undefined) on = o.on; return on === undefined ? {} : { on }; };
`
	const after = `
(async () => {
  const wait = () => new Promise((r) => setTimeout(r, 20)), out = []; await wait(); out.push(STORY_APP.opens); if (on) { STORY_APP.setOpens(false); out.push(STORY_APP.opens); await wait(); out.push(STORY_APP.opens, on); }
  console.log(JSON.stringify(out));
})();
`
	file := filepath.Join(t.TempDir(), "run.js")
	if err := os.WriteFile(file, []byte(strings.NewReplacer("on = {};", "heard = {};", "on[k] = f", "heard[k] = f").Replace(mobilePage)+before+string(app)+after), 0o600); err != nil {
		t.Fatal(err)
	}
	for how, want := range map[string]string{"on": "[true,false,false,false]", "": "[null]"} {
		b, err := exec.Command(node, file, "{}", "{}", how).CombinedOutput()
		if got := strings.TrimSpace(string(b)); err != nil || got != want {
			t.Errorf("%q: %v, %s, want %s", how, err, got, want)
		}
	}
}
