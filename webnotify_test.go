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

// webParts runs script in Node after the parts of the player's page that
// begin with each of starts, up to the first line that ends one, and decodes
// what it prints into out.
func webParts(t *testing.T, starts []string, script string, out any) {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	code := webCode(t, starts)
	file := filepath.Join(t.TempDir(), "run.js")
	if err := os.WriteFile(file, []byte(code+script), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(node, file)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	b, err := cmd.Output()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, stderr.String())
	}
	if err := json.Unmarshal(b, out); err != nil {
		t.Fatalf("%v in %q", err, b)
	}
}

// webCode is the code of the web player's parts that start so.
func webCode(t *testing.T, starts []string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("web", "player.html"))
	if err != nil {
		t.Fatal(err)
	}
	code := ""
	for _, s := range starts {
		_, rest, ok := strings.Cut(string(b), "\n"+s)
		if !ok {
			t.Fatalf("the player has no %q", s)
		}
		end := "\n}"
		if first, _, _ := strings.Cut(rest, "\n"); strings.HasSuffix(first, "}") || strings.HasSuffix(first, ";") || strings.Contains(first, "}; //") || strings.Contains(first, "; //") {
			end = "\n" // (all on one line)
		}
		body, _, _ := strings.Cut(rest, end)
		code += s + body + end + "\n"
	}
	return code
}

// notifyParts are the player's shared notifications, and notifyStubs what
// they use of the page.
var notifyParts = []string{"const NT = ", "function notifyMode(", "const canNotify = ", "const notifyOn = ", "const notifyCan = ", "function notifySays(", "const chimeHas = ", "const chimeOn = ", "const chimes = ", "const chimeRow = ", "function setNotifyMode(", "const notifyFailed = ", "const notifyText = ", "const notifyNote = ", "function notifyShow(", "function notifyLines(", "function notifyClear("}

const notifyStubs = `
const csHears = (names) => names.some(Boolean), csThemeSounds = () => (CS.skin.own && CS.skin.own.sounds) || {}; const APP = null, ownPage = null, prefs = { sound: true }, CS = { on: false }, G = { gameId: "made up", app: null, title: null }, appNotifyRow = () => false, savePrefs = () => {}, notifyIcon = () => undefined, decodeEntities = (s) => s, oneLine = (s) => s, toast = () => {};
const shown = []; class Notification { static permission = "granted"; constructor(title, o) { this.title = title; this.body = o.body; this.silent = o.silent; this.shut = false; shown.push(this); } close() { this.shut = true; } }
const window = { Notification, focus() { document.hidden = false; notifyClear(); } }, document = { hidden: false }; globalThis.Notification = Notification;
const told = () => shown.splice(0).map((n) => n.title + ": " + n.body);
`

// TestWebChimes checks when a message and a notification are heard: not by
// default, but with a story's own message sound, or once the reader says so,
// and never with the sound off.
func TestWebChimes(t *testing.T) {
	var got []bool
	webParts(t, notifyParts, notifyStubs+`
const chatSay = (k, t) => t, out = [], show = () => { notifyShow("Alice", { body: "Hi" }); out.push(!shown.pop().silent); }, story = (sounds) => { CS.on = true; CS.skin = { own: sounds && { sounds } }; };
show(); story(null); show(); story({}); show(); story({ message: "tap.mp3" }); show();
prefs.chime = false; show(); prefs.chime = true; show(); story(null); show(); out.push(chimeHas()); CS.on = false; out.push(chimeHas()); show(); prefs.sound = false; show();
let loud = 0; const row = chimeRow(() => { loud++; }); out.push(row.on); row.set(true); out.push(row.on, prefs.sound, loud === 1); row.set(false); out.push(row.on); prefs.sound = false; prefs.chime = true; out.push(row.on); prefs.sound = true; out.push(row.on && loud === 1);
console.log(JSON.stringify(out));`, &got)
	if want := []bool{false, false, false, true, false, true, false, false, true, true, false, false, true, true, true, false, false, true}; !reflect.DeepEqual(got, want) {
		t.Errorf("heard: %v, want %v", got, want)
	}
}

// TestWebUniNotifies checks what a Unity game of node components notifies:
// who wrote and what, and who calls, unless turned off, while the page is
// hidden, once until it is in view again, and never of a skipped level, of
// what is the player's own or of what came due while the page was closed.
func TestWebUniNotifies(t *testing.T) {
	const script = notifyStubs + `
const names = ["Alice", "Bob"], logs = {}, $ = () => ({ hidden: true }), uniText = (t) => ({ ring: "Incoming call", video: "Incoming video call", sent: "{0} sent something" })[t] || "", uniName = (w) => names[w] || "", uniTitle = (k) => k, uniProfile = () => {}, uniShelve = () => {}, sideGiven = () => {}, uniSound = () => {};
let opened = "", rung = 0; const uniCallStarts = () => { rung++; }, uniOpen = (k) => { opened = k; }, uniShut = () => {};
const uniShort = (e) => e.say || (e.m >= 0 ? uniText("sent").replace("{0}", uniName(e.w)) : "");
const voice = { kind: "audio" }, ring = { kind: "call" }, video = { kind: "video" }, t0 = Date.now();
const UC = { on: true, from: 0, opened: t0, news: null, view: { at: "list" }, stay: 5, call: null, st: { game: { media: [voice, ring, video] } }, V: { phone: { v: { videoPhonecallText: "video", regularPhonecallText: "ring" } } }, E: {}, P: { ep: { chats: new Map() }, lines: [] }, S: { log: logs, talk: {}, state: {}, read: {}, pics: {}, prof: {} } };
const come = (...l) => { UC.P.lines = l; uniLines(); uniNews(); return told(); }, say = (k, who, words, more) => ({ k, who, words, at: t0 + 5, ...more });
setNotifyMode("off"); const out = { off: (document.hidden = true, come(say("a", 0, "Hello."))) };
delete prefs.notify; document.hidden = false; out.seen = come(say("a", 0, "Hello.")); document.hidden = true;
out.old = come(say("a", 0, "Too late.", { at: t0 - 1000 }));
out.own = come(say("a", -1, "Mine.", { me: true }), say("a", null, "Alice left.", { sys: true, ev: { kind: "leave", path: -1 } }));
out.skipped = come(say("a", null, "Mini-game skipped.", { sys: true, skip: true }), say("a", 0, "", { media: voice }));
out.first = come(say("a", 0, "One."), say("b", 1, "Two."), say("b", 1, "Three.")); out.next = come(say("a", 0, "Four."));
const n = NT.open; n.onclick(); out.click = [opened, String(document.hidden), String(n.shut), String(NT.open)]; document.hidden = true;
out.media = come(say("a", 0, "", { media: voice })); notifyClear();
out.call = come(say("a", 1, "Call", { sys: true, call: ring })); notifyClear(); out.video = come(say("a", 1, "Call", { sys: true, call: video })); notifyClear();
out.dialled = come(say("a", 1, "Call", { sys: true, call: ring, dialled: true })); out.rung = [String(rung)];
require("fs").writeSync(1, JSON.stringify(out));
`
	got, want := map[string][]string{}, map[string][]string{
		"off": {}, "seen": {}, "old": {}, "own": {}, "skipped": {},
		"first": {"Bob (2): Two.\nThree."}, "next": {}, "click": {"b", "false", "true", "null"},
		"media": {"Alice: Alice sent something"}, "call": {"Bob: Incoming call"}, "video": {"Bob: Incoming video call"},
		"dialled": {}, "rung": {"0"},
	}
	webParts(t, append([]string{"function uniLines(", "const uniTells = ", "function uniRinging(", "function uniNews(", "function uniPut("}, notifyParts...), script, &got)
	for k, w := range want {
		if !reflect.DeepEqual(got[k], w) {
			t.Errorf("%s: %q, want %q", k, got[k], w)
		}
	}
}

// TestWebNotifyFirst checks that notifications are on from the start: the
// browser is asked once, at the first tap in an open story, but not when they
// are turned off, nor by a player that another page shows, unless that page
// is its phone. The player's own switch is on until the reader turns it off,
// and says why where they can't be shown.
func TestWebNotifyFirst(t *testing.T) {
	var got []string
	webParts(t, append([]string{"function notifyFirst("}, notifyParts...), notifyStubs+`
const chatSay = (k) => k; let asked = 0, start = true; const out = [], $ = () => ({ hidden: !start }); window.parent = window.top = window;
Notification.requestPermission = async () => { asked++; };
const tap = (permission) => { asked = 0; NT.asked = false; Notification.permission = permission; notifyFirst(); notifyFirst(); out.push([asked, notifyOn(), notifyCan(), notifySays()].join(" ")); };
tap("default"); G.started = true; tap("default"); start = false; tap("default"); tap("granted"); tap("denied");
window.parent = {}; tap("default"); window.parent = window.top = { campfireLook() {} }; tap("default"); window.top = {}; tap("default"); window.parent = window.top = window;
setNotifyMode("off"); tap("default"); tap("granted");
console.log(JSON.stringify(out));`, &got)
	if want := []string{"0 true false notifyWhen", "0 true false notifyWhen", "1 true false notifyWhen", "0 true true notifyWhen", "0 true false notifyBlocked",
		"0 true false notifyWhen", "1 true false notifyWhen", "0 true false notifyWhen", "0 false false notifyWhen", "0 false false notifyWhen"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestWebNotifySwitch opens the settings of a chat story in every theme, and
// those of a plain story, in a browser that hasn't allowed notifications yet:
// they are on, and can be turned off and on for the story in all of them.
func TestWebNotifySwitch(t *testing.T) {
	const script = `
const out = [], row = () => [...document.querySelectorAll("#panel [aria-checked]")].find((b) => /^Notifications/.test(b.textContent.trim())), on = () => row().getAttribute("aria-checked");
await story(":: Start\n[chat Alice]\nAlice: Shut it?\n[[Yes|End]]\n[[No|End]]\n\n:: End\nAlice: Done.\n\n:: StorySettings\nlock skin: off\n");
for (const k of Object.keys(LOOKS)) { prefs.look = { [G.gameId]: k }; CSM.settings(); if (on() !== "true") out.push(k); PANEL.close(); }
CSM.settings(); row().click(); out.push(Object.keys(LOOKS).length > 15, on(), notifyMode()); row().click(); out.push(on(), Notification.permission === "granted");
const was = window.Notification, says = () => row().querySelector("small").textContent; let is = "default", tell; window.Notification = class { static get permission() { return is; } static requestPermission() { return new Promise((r) => { tell = r; }); } };
row().click(); row().click(); row().focus(); const first = says(); is = "denied"; tell(is); await sleep(1000); out.push(says() !== first && /blocked/.test(says()), on(), document.activeElement === row()); window.Notification = was; PANEL.close(); chatStop();
await startGame(new Map([["storydata_en.txt", { blob: new Blob([":: Start\nAlice waves.\n[[Wave back|End]]\n[[Walk off|End]]\n\n:: End\nDone.\n"]) }]]), true);
openMenu(); out.push([...document.querySelectorAll("button")].some((b) => b.offsetParent && b.textContent === "Notifications: on" + notifyBut()));
return out;
`
	var got []any
	webPage(t, "", script, &got)
	if want := []any{true, "false", "off", "true", false, true, "true", true, true}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// aheadStubs are what gameAhead uses of the page, in the app.
const aheadStubs = `
const CS = { on: false }, NET = { on: false }, G = { started: true, title: "Tea" }, SC = { paused: false }, $ = () => ({ hidden: true }), oneLine = (s) => s, notifyText = (s) => s, REMIND_AT = [3600000, 82800000];
const typeName = (t) => t, alignOf = (s) => s, styleOf = (k) => k, DAY_HELD = 25 * 60000; let mode = "grouped", UC = { on: false }, E = null; const notifyMode = () => mode;
const now = 1e12; Date.now = () => now; const told = () => gameAhead().map((x) => [(x.at - now) / 60000, x.title, x.body, x.chat].join(" / "));
`

// TestWebEngineAhead checks what the app is told an engine's story will
// notify of: its next line that is a message come in, and the reminders of
// the question it stops at, or those after its ending that are still to come.
func TestWebEngineAhead(t *testing.T) {
	const script = aheadStubs + `
const line = (min, text, more) => ({ type: "text", styleKey: "left", processedValue: text, availableTime: now + min * 60000, ...more }), out = {};
const see = (seq, more) => { E = { getSequence: () => seq, ...more }; return told(); };
const talk = [line(-1, "Hello."), line(5, "Mine.", { styleKey: "right" }), line(6, "", { pic: 1 }), line(20, "The gate is open.", { who: "Alice" }), line(21, "Come in.")], ask = { type: "choice", availableTime: now + 21 * 60000 }, waits = { waitingText: () => "Alice is waiting." };
out.next = see(talk); out.ask = see([...talk, ask], waits); out.own = see([...talk, ask], { ...waits, remindAt: [60000] }); out.made = see([...talk, { ...ask, input_value: "x" }], waits);
out.late = see([talk[0], { ...ask, availableTime: now - 2 * 3600000 }], waits); out.end = see([talk[0], { type: "game_over", availableTime: now - 5 }], { endReminders: () => [{ after: 58000, text: "Again?" }] });
G.scn = true; SC.paused = true; out.paused = see(talk); G.scn = false; mode = "off"; out.off = see(talk);
console.log(JSON.stringify(out));
`
	got, want := map[string][]string{}, map[string][]string{
		"next": {"20 / Alice / The gate is open. / "},
		"ask":  {"20 / Alice / The gate is open. / ", "81 / Tea / Alice is waiting. / ", "1401 / Tea / Alice is waiting. / "},
		"own":  {"20 / Alice / The gate is open. / ", "22 / Tea / Alice is waiting. / "},
		"made": {"20 / Alice / The gate is open. / "}, "late": {"1260 / Tea / Alice is waiting. / "}, "end": {"1 / Tea / Again? / "}, "paused": {}, "off": {},
	}
	webParts(t, []string{"function gameAhead(", "function engineAhead(", "const notifyNote = ", "const notifiable = "}, script, &got)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// TestWebUniAhead checks what the app is told a Unity game will notify of:
// the next message or call of a game of node components, read ahead on a
// copy past what is the player's own, into the next chapter too, and none
// where the player has to act; and of a game of days, the next message and
// the reminder of the choice after it.
func TestWebUniAhead(t *testing.T) {
	const script = aheadStubs + `
const FILM_WAIT = "Videos.", filmLacks = (e) => e; const uniName = (w) => ["Alice", "Bob"][w] || "", uniTitle = (k) => k, uniText = (t) => t, uniShort = (e) => e.say, sideHeld = () => null, ring = { kind: "call" };
class Play {
  constructor(s) { this.s = s; this.lines = []; this.now = 0; }
  next() { return this.s.q.length ? this.s : null; } offers() { return this.s.ask ? [1] : []; } release() { return false; }
  step() { const x = this.s.q.shift(); this.now = x.at; if (x.end) return true; this.lines.push(x); return false; }
  chapter() { this.s = { q: this.s.later, later: [], e: this.s.q.length + this.s.later.filter((x) => x.film).length }; return this.s.q.length > 0; } begin() {}
}
const play = (q, later) => { const s = { q, later: later || [] }, P = new Play(s); UC = { on: true, from: now, P, E: { play: (x) => new Play(x) }, S: { log: {} }, V: { phone: { v: { regularPhonecallText: "Incoming call" } } }, st: { game: { media: [ring] } } }; const l = told(); return UC.P === P && P.s === s && s.q === q ? l.concat(String(q.length)) : ["the play moved"]; };
const say = (min, k, who, words, more) => ({ at: min * 60000, k, who, words, ...more }), out = {};
out.next = play([say(1, "a", -1, "Mine.", { me: true }), { at: 2, status: 1, who: 0 }, say(3, "a", null, "Bob left.", { sys: true }), say(40, "b", 1, "Back soon."), say(41, "a", 0, "Hello.")]);
out.call = play([say(9, "a", 0, "Call", { sys: true, call: ring, dialled: true }), say(10, "a", 0, "Call", { sys: true, call: ring })]);
out.chapter = play([{ at: 1, end: true }], [say(30, "a", 0, "Morning.")]); out.videos = play([{ at: 60000, end: true }], [say(30, "a", 0, "Morning.", { film: 1 })]); out.over = play([{ at: 1, end: true }]); out.ask = play([]);
const DAYS = { plain: (t) => t, Play: class {
  constructor(g, tr, s) { this.s = s; } due() { return this.s.q[0][0] * 60000 + now; }
  step() { const [at, text] = this.s.q.shift(); this.s.at = at * 60000 + now; if (!this.s.q.length) this.s.stop = this.s.then; return text ? { text } : null; }
} }, dayWho = () => "Bob"; let words = "Are you there?"; const dayTerm = () => words;
const day = (s) => { UC = { on: true, day: {}, P: { s }, st: { game: {} } }; const n = s.q.length, l = told(); return s.q.length === n ? l : ["the play moved"]; };
out.day = day({ q: [[1, ""], [30, "Hi."], [31, "Tea?"]], then: "ask" }); out.held = day({ q: [], stop: "ask", at: now - 5 * 60000 }); out.dayEnd = day({ q: [[30, "Bye."]], then: "end" }); words = ""; out.none = day({ q: [], stop: "ask", at: now });
console.log(JSON.stringify(out));
`
	got, want := map[string][]string{}, map[string][]string{
		"next": {"40 / Bob / Back soon. / b", "5"}, "call": {"10 / Alice / Incoming call / a", "2"}, "chapter": {"30 / Alice / Morning. / a", "1"}, "videos": {"1 / campfires / Videos. / ", "1"}, "over": {"1"}, "ask": {"0"},
		"day": {"30 / Bob / Hi. / ", "56 / Tea / Are you there? / "}, "held": {"20 / Tea / Are you there? / "}, "dayEnd": {"30 / Bob / Bye. / "}, "none": {},
	}
	webParts(t, []string{"function gameAhead(", "function uniAhead(", "function dayAhead(", "const uniTells = ", "function uniRinging(", "const notifyNote = "}, script, &got)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}
