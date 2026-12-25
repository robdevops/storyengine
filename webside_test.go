package main

import (
	"encoding/json"
	"reflect"
	"testing"
)

// sideStubs make a small story of node components and the things of a scene
// by hand: node(kind, path, links, more), a game of one chapter, and thing.
const sideStubs = `
const node = (kind, path, links, more) => ({ kind, path, who: -1, links: links.map((l) => (Array.isArray(l) ? l : [l, false])), from: [], op: 0, flag: "", arg: "", term: "", secs: 0, p: {}, ...more });
const chapter = (nodes, contacts, events) => ({ start: 0, nodes, contacts: contacts || {}, events: events || {}, names: {} });
const game = (ep) => ({ people: [{ ref: "alice", name: "Alice", speed: 0 }, { ref: "bob", name: "Bob", speed: 0 }], media: [], marks: [], dates: {}, episodes: [ep],
  times: { perReading: 0, reading: { min: 0, max: 0 }, reaction: { min: 0, max: 0 }, own: 1, perTyping: 0, typing: { min: 0, max: 0 }, action: { min: 0, max: 0 } } });
const engine = (ep) => new NODES.Engine(game(ep), { text: (t) => t, lang: "en", now: new Date(2025, 5, 1), live: true });
const all = new Map(); let ids = 0;
const go = (name, up, on = true) => { const n = { name, on, up: up || null, kids: [], comps: [], alpha: 1, f: { name: "scene" }, id: ++ids }; if (up) up.kids.push(n); all.set(n.id, n); return n; };
const thing = (cls, n, v, up) => { const t = { cls, up: up || [], on: true, v: v || {}, n, f: { name: "scene" }, id: ++ids }; n.comps.push(t); all.set(t.id, t); return t; };
const at = (t) => ({ f: 0, id: t.id });
// (a call with no value, or a word, a number, yes or no, or a thing)
const call = (t, name, a) => ({ m_CallState: 2, m_Target: at(t), m_MethodName: name, ...(a === undefined ? { m_Mode: 1 } : typeof a === "string" ? { m_Mode: 5, m_Arguments: { m_StringArgument: a } } : typeof a === "boolean" ? { m_Mode: 6, m_Arguments: { m_BoolArgument: a ? 1 : 0 } } : typeof a === "number" ? { m_Mode: 3, m_Arguments: { m_IntArgument: a } } : { m_Mode: 2, m_Arguments: { m_ObjectArgument: at(a) } }) });
const given = (t, name) => ({ m_CallState: 2, m_Target: at(t), m_MethodName: name, m_Mode: 0 });
const event = (...calls) => ({ m_PersistentCalls: { m_Calls: calls } });
let due = []; const after = (secs, f) => { const x = [secs, f]; due.push(x); return () => { due = due.filter((y) => y !== x); }; }, pass = () => { const l = due; due = []; for (const x of l) x[1](); };
const world = (o) => new SIDE.World({ ref: (c, p) => all.get(p.id) || null, after, saves: { main: {}, chap: {} }, ...o });
const say = (o) => console.log(JSON.stringify(o));
`

func sideEqual(t *testing.T, got map[string]any, want string) {
	t.Helper()
	w := map[string]any{}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatal(err)
	}
	for k := range got {
		if _, ok := w[k]; !ok {
			t.Errorf("%s: not looked for: %v", k, got[k])
		}
	}
	for k, x := range w {
		if !reflect.DeepEqual(got[k], x) {
			t.Errorf("%s: %v, want %v", k, got[k], x)
		}
	}
}

// TestWebSideStory: the story tells the page what a side scene can hear of
// (an event, a contact that starts, its end), waits there while it is held,
// and goes the way the scene ends the contact with.
func TestWebSideStory(t *testing.T) {
	var got map[string]any
	webUni(t, sideStubs+`
const ep = () => chapter([
  node("progress", 0, [1], { flag: "chat" }), node("events", 0, [2], { events: [{ kind: "generic", arg: "board opens", path: -1, who: -1, them: [] }] }),
  node("callback", 0, [3, [4, true]], { flag: "board", arg: "part two" }), node("chat", 0, [], { who: 0, term: "Bob read the board." }), node("chat", 0, [], { who: 0, term: "Bob missed the board." }),
], { board: { cls: "GenericContactWatcher", ref: "scene:7", start: [] } });
const told = (p) => p.lines.splice(0).map((l) => (l.side ? l.side : l.words)), begin = () => { const p = engine(ep()).play(); p.begin(); while (p.next()) p.step(p.next()); return p; };
const p = begin(), out = { start: told(p) };
out.held = p.release(new Set(["scene:7"])); out.other = (p.finished("scene:8"), told(p)); out.waits = p.s.p[0].w;
p.finished("scene:7"); while (p.next()) p.step(p.next()); out.yes = told(p);
const q = begin(); told(q); q.finished("scene:7", false); while (q.next()) q.step(q.next()); out.no = told(q);
const r = begin(); told(r); out.passed = r.release(new Set(["scene:9"]));
say(out);`, &got)
	sideEqual(t, got, `{
		"start": [{"event": "board opens"}, {"contact": "board", "arg": "part two"}],
		"held": false, "other": [], "waits": 3,
		"yes": [{"end": "board"}, "Bob read the board."],
		"no": [{"end": "board"}, "Bob missed the board."],
		"passed": true}`)
}

// TestWebSideTalk: a side scene's own graph: its paths side by side, what
// was said in each, the answers, contacts that wait and are asked again, and
// all of it taken up where it was kept.
func TestWebSideTalk(t *testing.T) {
	var got map[string]any
	webUni(t, sideStubs+`
const ep = chapter([
  node("progress", 0, [1], { flag: "garden" }), node("chat", 0, [2], { who: 0, term: "Who waters it?" }), node("decision", 0, [3, 4]), node("reply", 0, [5], { term: "Alice does." }), node("reply", 0, [6], { term: "Bob does." }),
  node("callback", 0, [6], { flag: "note" }), node("callback", 0, [7, [8, true]], { flag: "asks" }), node("chat", 0, [], { who: 1, term: "So you said." }), node("chat", 0, [], { who: 1, term: "Did you say?" }),
  node("progress", 9, [10], { flag: "shed" }), node("chat", 9, [11], { who: 1, term: "The shed is open." }), node("wait", 9, [12], { secs: 60 }), node("chat", 9, [], { who: 1, term: "It is shut again." }),
], { note: { cls: "", ref: "", start: [] }, asks: { cls: "", ref: "", start: [] } });
const run = (choice) => {
  let now = 1000, T = null; const known = new Set(), asked = [], o = { now: () => now, event: () => false, end: () => {}, start: (n) => { asked.push(n); if (n === "note") { known.add(n); T.pass(true); } else T.pass(known.has("note")); } };
  let s = {}; T = new SIDE.Talk(engine(ep), s, o); T.open(); T.go(); const words = () => Object.fromEntries(Object.entries(T.s.log).map(([k, l]) => [k, l.map((e) => (e.me ? "> " : "") + e.say)])), out = { first: words(), next: T.next() - now };
  T = new SIDE.Talk(engine(ep), JSON.parse(JSON.stringify(s)), o); const l = T.offers("garden"); out.offers = [l.length, T.offers("shed").length]; T.answer(l[choice]); out.asked = asked; out.ended = [T.ended("garden"), T.ended("shed")];
  now += 61000; out.more = T.go(); out.last = words(); out.shut = [T.ended("shed"), T.next()]; return out;
};
const said = run(0), not = run(1);
// (a contact that isn't passed at once waits, also after the page was closed, and can be asked again)
let open = false, T = null; const o = { now: () => 5, event: () => false, end: () => {}, start: () => { if (open) T.pass(true); } }, s = {}; T = new SIDE.Talk(engine(chapter([node("progress", 0, [1], { flag: "gate" }), node("callback", 0, [2], { flag: "key" }), node("chat", 0, [], { who: 0, term: "It turns." })])), s, o); T.go();
T = new SIDE.Talk(T.E, JSON.parse(JSON.stringify(s)), o); const waits = [T.ended("gate"), Object.keys(T.s.log).length]; T.again(o.start); waits.push(T.ended("gate")); open = true; T.again(o.start); waits.push(T.ended("gate"), T.s.log.gate.length);
const step = new SIDE.Talk(engine(ep), {}, { now: () => 5, event: () => false, end: () => {}, start: () => {} }); step.open(); const steps = [step.step("shed"), step.step("shed"), step.step("shed"), step.s.log.shed.length, "garden" in step.s.log];
say({ said, not, waits, steps });`, &got)
	sideEqual(t, got, `{
		"said": {"first": {"garden": ["Who waters it?"], "shed": ["The shed is open."]}, "next": 60000, "offers": [2, 0], "asked": ["note", "asks"], "ended": [true, false], "more": true,
			"last": {"garden": ["Who waters it?", "> Alice does.", "So you said."], "shed": ["The shed is open.", "It is shut again."]}, "shut": [true, 0]},
		"not": {"first": {"garden": ["Who waters it?"], "shed": ["The shed is open."]}, "next": 60000, "offers": [2, 0], "asked": ["asks"], "ended": [true, false], "more": true,
			"last": {"garden": ["Who waters it?", "> Bob does.", "Did you say?"], "shed": ["The shed is open.", "It is shut again."]}, "shut": [true, 0]},
		"waits": [false, 0, false, true, 1],
		"steps": [true, true, false, 2, false]}`)
}

// TestWebSideWorld: what the things of a scene do to each other when their
// events are raised, as the game's own components do it.
func TestWebSideWorld(t *testing.T) {
	var got map[string]any
	webUni(t, sideStubs+`
const out = {}, told = []; const w = world({ say: (t, s) => told.push(s), text: (t) => ({ hi: "Hello, {0}!" })[t] || t, final: (k, yes) => told.push([k, yes]), miss: (m) => told.push("no " + m), link: (t, yes) => told.push(yes ? "in" : "out") });
const top = go("top"), box = go("box", top, false), label = thing("Text", go("label", box)), note = thing("GenericOnEnable", box, { useUnityFunctionality: 1, onEnable: event(call(label, "set_text", "seen")), onDisable: event(call(label, "set_text", "gone")) });
const run = (...c) => { w.run(note, event(...c)); return told.splice(0); };
out.shown = [run(call(box, "SetActive", true)), run(call(box, "SetActive", true)), run(call(box, "SetActive", false)), run(call(top, "SetActive", false), call(box, "SetActive", true)), run(call(top, "SetActive", true))];
out.missed = run(call(label, "Sing"));
// (a canvas: its own switch, and the game object only when it is let)
const page = go("page", top, false), view = go("view", page), canvas = thing("Canvas", view), screen = (more) => thing("CanvasManager", page, { canvas: at(canvas), enableOnEnable: 1, ...more });
canvas.on = false; const a = screen({}), b = screen({ allowGameObjectHandling: 1 }), c = screen({ allowGameObjectHandling: 1, enableOnEnable: 0 }), look = () => [canvas.on, page.on]; view.on = false;
out.canvas = [(run(call(a, "EnableCanvas", true)), look()), view.on, (run(call(b, "EnableCanvas", true)), look()), (run(call(b, "EnableCanvas", false)), look()), (run(call(c, "EnableCanvas", true)), look())];
// (words filled in, a receiver's event by name, and its default)
const fills = thing("Filler", top, { locaReference: "hi", textTarget: at(label) }), hears = thing("StringReceiver", top, { targetEvents: [{ reference: "one", genericEvent: event(call(label, "set_text", "first")) }], defaultReaction: event(given(label, "set_text")) });
out.words = run(call(fills, "FillTextTarget", "Bob"), call(hears, "ManuallyHardCallFromReferences", "one"), call(hears, "ManuallyHardCallFromReferences", "Alice"));
// (every one of what is asked, or any)
const ifs = (any) => thing("GenericIfEvent", top, { questionStatement: any, statementsToPass: [{ target: at(box) }, { target: at(page) }], onSuccess: event(call(label, "set_text", "yes")), onFail: event(call(label, "set_text", "no")) });
page.on = false; out.ifs = run(call(ifs(0), "CallEvent"), call(ifs(1), "CallEvent"));
const taps = thing("Counter", top, { countDown: 3, clearEventOnFinish: 1, onFinish: event(call(label, "set_text", "three")) }); out.count = run(...Array(7).fill(call(taps, "Count")));
// (a pause, stopped once and let go on once)
const cool = thing("CoolDownHelper", top, { onCooldownStart: event(call(label, "set_text", "wait")), onCooldownEnd: event(call(label, "set_text", "go on")) });
out.cool = [run(call(cool, "StartCooldown", 2)), (pass(), told.splice(0)), run(call(cool, "StartCooldown", 2), call(cool, "KillCooldown")), (pass(), told.splice(0))];
// (what is kept: nothing is changed that was never begun)
const kept = thing("SaveHelper", top, { useableSaveReferenceTag: "board", saveTarget: 1 }), value = () => w.get(kept);
out.kept = [(run(call(kept, "ManipulateSpecialForumContent", "2")), value()), (run(call(kept, "TryCreateSpecialForumContent", "1")), value()), (run(call(kept, "TryCreateSpecialForumContent", "3")), value() === "1"), (run(call(kept, "ManipulateFirstSubSaveString", "read")), value()), (run(call(kept, "ManipulateSpecialForumContent", "2")), value()), SIDE.stage(value()), SIDE.stage("")];
// (a contact of the story: ended by its name, or by none; and what can end it, through events of events)
const ends = thing("ContactSubStateWatcher", top, {}), way = thing("GenericOnEnable", top, { onEnable: event(call(ends, "TryCallFinalContactDecision", "login")) }), far = thing("GenericOnEnable", top, { onEnable: event(call(way, "CallEvent", true)) }), key = w.key(ends);
w.start(ends, "login"); out.ends = [run(call(ends, "TryCallFinalContactDecision", "map")).length, run(call(ends, "TryCallAlternativeFinalContactDecision", "login")).map((x) => [x[0] === key, x[1]]), run(call(ends, "TryCallFinalContactDecision", "login")).length];
out.reach = [w.reach([far]).has(key), w.reach([cool]).size];
say(out);`, &got)
	sideEqual(t, got, `{
		"shown": [["seen"], [], ["gone"], [], ["seen"]],
		"missed": ["no Sing"],
		"canvas": [[true, false], true, [true, true], [false, false], [true, false]],
		"words": ["Hello, Bob!", "first", "Alice"],
		"ifs": ["no", "yes"], "count": ["three"],
		"cool": [["wait"], ["go on"], ["wait"], []],
		"kept": ["", "1", true, "1;read", "2;read", 2, 0],
		"ends": [0, [[true, false]], 0],
		"reach": [true, 0]}`)
}

// TestWebSideContact: a contact of a side scene's own talk that the scene's
// events end, rather than its handler, lets that talk go on, and the main
// story only hears of its own.
func TestWebSideContact(t *testing.T) {
	var got map[string]any
	webUni(t, sideStubs+webCode(t, []string{"function sideTalk("})+`
const top = go("top"), own = thing("GenericContactWatcher", top), other = thing("GenericContactWatcher", top);
const holder = thing("GameHolder", top, { events: [], contacts: [{ reference: "ours", contactOnStart: at(own), onStart: event(call(own, "CallFinalContactDecision", true)) }, { reference: "theirs", contactOnStart: at(own), onStart: event(call(other, "CallFinalContactDecision", true)) }] });
const ep = chapter([node("progress", 0, [1], { flag: "board" }), node("callback", 0, [2], { flag: "ours" }), node("chat", 0, [3], { who: 0, term: "Hi Bob." }), node("callback", 0, [4], { flag: "theirs" }), node("chat", 0, [], { who: 0, term: "Too soon." })]);
NODES.Reader = class { episode() { return ep; } holder() {} };
const T = { ref: (c, p) => all.get(p.id) || null }, UC = { b: null, lay: null, lang: "en", term: (t) => t, st: { game: game(ep) }, P: { s: { n: "Bob" } }, side: { T } }, main = [];
const A = { f: null, saves: { kept: {} } }; A.w = world({ final: (k, yes) => { if (A.talk && A.talk.asks() === k) A.talk.pass(yes); else main.push(k); } });
A.talk = sideTalk(A, holder, "board"); A.talk.go(); A.talk.go(); say({ said: A.talk.s.log.board.map((e) => e.say), main: main.length, over: A.talk.ended("board"), kept: Object.keys(A.saves.kept) });`, &got)
	sideEqual(t, got, `{"said": ["Hi Bob."], "main": 1, "over": false, "kept": ["board"]}`)
}

// TestWebSideShows: scenes that hold recordings, cameras or states: what
// can be heard so far, the row of cameras with an end at each side, and the
// state that comes in place of another.
func TestWebSideShows(t *testing.T) {
	var got map[string]any
	webUni(t, sideStubs+webCode(t, []string{"function sideFiles(", "function sideStream(", "function sideStates("})+`
const top = go("top"), told = [], out = {}, heard = () => told.splice(0).join(", ");
const UC = { V: {}, ui: { say: () => {}, ref: (c, p) => all.get(p.id) } }, uniText = (x) => x, uniSubs = () => {}, sideStyle = () => {}, sideFilms = () => {}, sideAfter = () => {}, sideFile = (c) => c.n.name;
let ended = null; const uniSpeak = (f, o) => { const does = (x) => () => told.push(x); ended = o.done; does("play " + f)(); return { stop: does("quiet"), hold: (yes) => told.push(yes ? "held" : "on") }; };
const app = () => ({ ui: UC.ui, w: world({}), does: {}, all: () => [] });
const files = app(), book = thing("Book", top, { possTargetLibrary: ["Alice", "Bob"].map((n) => ({ targetName: n, targetAudio: at(thing("Sound", go(n, top))), onFinishTrigger: n })) }); sideFiles(files, book); const f = files.does;
f.OnStartingSceneWithCurrentState(null, null, 1); f.PlayPressed(); f.PausePressed(); f.PlayPressed(); ended(); f.ChangeCurrentTrack(null, null, 1); f.PlayPressed(); f.StopPressed(); out.one = heard();
f.OnUpdateScene(null, null, 2); f.ChangeCurrentTrack(null, null, 1); f.PlayPressed(); f.ChangeCurrentTrack(null, null, -1); out.two = heard();
const cams = ["pond", "barn", "lane"].map((n) => go(n, top, false)), [left, right] = ["left", "right"].map((n) => thing("Button", go(n, top))), stream = app();
stream.w.event = (t, yes) => { t.on = yes; }; const show = thing("Show", top, { surveillanceLibrary: cams.map(at), lastCamViewBtn: at(left), nextCamViewBtn: at(right) }); sideStream(stream, show); const c = stream.does;
const look = () => [cams.map((n) => (n.on ? "on" : "off")).join(" "), left.v.m_Interactable ? "back" : "", right.v.m_Interactable ? "ahead" : ""].join("/"), move = (d) => { c.ChangeCurrentSurveillanceCam(null, null, d); return look(); };
c.StartSurveillanceCams(); out.cams = [look(), move(-1), move(1), move(1), move(1), move(-1)];
const wire = app(), marks = ["dawn", "dusk"].map((n) => go(n, top)); wire.w.event = (t, yes) => told.push(t.name + (yes ? " comes" : " was")); sideStates(wire, thing("States", top, { startStateReference: "dawn", genericStateTargets: marks.map(at) }));
wire.does.InitializeWithState(null, null, ""); wire.does.CallNextStateWhileOpened(null, null, "dusk"); wire.does.CallNextStateWhileOpened(null, null, "noon"); out.states = heard();
say(out);`, &got)
	sideEqual(t, got, `{
		"one": "play Alice, held, on, play Alice, quiet",
		"two": "play Bob, quiet",
		"cams": ["on off off//ahead", "on off off//ahead", "off on off/back/ahead", "off off on/back/", "off off on/back/", "off on off/back/ahead"],
		"states": "dawn was, dusk comes"}`)
}

// TestWebSideGiven: a scene the story waits for is opened when the medium
// that tells it how far the story is has come, from whomever, and not before.
func TestWebSideGiven(t *testing.T) {
	var got map[string]any
	webUni(t, sideStubs+webCode(t, []string{"const sideHas = ", "function sidePacks(", "function sideGiven("})+`
const top = go("top"), key = thing("Pack", top, { yedName: "key" }), map = thing("Pack", top, { yedName: "map" }), told = [];
const by = thing("Reactions", top, { charPackageReactions: [{ reference: at(key) }, { reference: at(map) }] }), shed = { told: true, on: "shed", h: thing("Links", top, { onConnectedEvent: event(call(by, "TryCallReactionEvent")) }) };
let wait = { L: shed }; const sideWaits = () => wait, sideOpen = (on) => { told.push("opens " + on); UC.side.app = { L: shed }; }, sideClose = () => { told.push("shuts"); UC.side.app = null; }, uniNow = () => 90000;
const UC = { S: { prof: { 0: [7], 1: [3] } }, E: { media: new Map([["key", 3], ["map", 4], ["hat", 7]]) }, side: { T: { ref: (c, p) => all.get(p.id) || null } } };
const come = (i, when) => { sideGiven(i, when); return [...told.splice(0), UC.side.late ? "late" : "now"].join(", "); };
const out = { packs: sidePacks(shed).join(), has: [3, 4, 7].map(sideHas), other: come(7, 89000), first: come(3, 89000), again: come(4, 1000) }; wait = null; out.idle = come(3, 89000).split(", ").length; say(out);`, &got)
	sideEqual(t, got, `{"packs": "3,4", "has": [true, false, true], "other": "now", "first": "opens shed, now", "again": "shuts, opens shed, late", "idle": 1}`)
}

// TestWebSideHolds: which waits of the story a side scene holds back: those
// it ends, and those that end with another of them, but none once only
// these are left.
func TestWebSideHolds(t *testing.T) {
	var got map[string]any
	webParts(t, []string{"function sideHeld(", "const sideWaits = "}, `
const P = { s: { e: 0, p: [] }, node: (x) => x, contact: (i) => ({ ref: "c" + i }), next: () => busy }; let busy = null;
const UC = { P, side: { eps: [{ first: new Set(["c0"]), held: new Set(["c0", "c1"]), of: { c0: "the board" } }, { first: new Set(), held: new Set(), of: {} }] } };
const look = (...w) => { P.s.p = w.map((i) => ({ w: i + 1 })); const h = sideHeld(), x = sideWaits(); return [h ? [...h].join() : "", x ? x.L : ""]; };
const out = { none: look(), ends: look(0), both: look(1, 0), left: look(1), other: look(2), mixed: look(1, 2) }; busy = {}; out.busy = look(0); busy = null; P.s.e = 1; out.later = look(0); UC.side = null; out.plain = look(0);
console.log(JSON.stringify(out));`, &got)
	sideEqual(t, got, `{
		"none": ["", ""], "ends": ["c0,c1", "the board"], "both": ["c0,c1", "the board"], "left": ["", ""], "other": ["c0,c1", ""], "mixed": ["c0,c1", ""],
		"busy": ["c0,c1", ""], "later": ["", ""], "plain": ["", ""]}`)
}

// TestWebUniPacked: a sheet that sprites were packed on is read, and a
// picture gets back the empty edges that were cut off it there. One that
// lies turned on it is not taken from it.
func TestWebUniPacked(t *testing.T) {
	var got map[string]any
	webUni(t, webCode(t, []string{"class UniPictures {"})+`
const buf = []; const u8 = (x) => buf.push(x & 255), i32 = (x) => { const b = Buffer.alloc(4); b.writeInt32LE(x | 0); buf.push(...b); }, i64 = (x) => { const b = Buffer.alloc(8); b.writeBigInt64LE(BigInt(x)); buf.push(...b); }, f32 = (...l) => { for (const x of l) { const b = Buffer.alloc(4); b.writeFloatLE(x); buf.push(...b); } }, ptr = (id) => { i32(0); i64(id); };
const str = (s) => { i32(s.length); for (const c of s) u8(c.charCodeAt(0)); while (buf.length % 4) u8(0); };
str("sheet"); i32(2); ptr(21); ptr(22); i32(2); str("leaf"); str("pot"); i32(2);
for (const k of [5, 6]) { i32(k); i32(0); i32(0); i32(0); i64(77); ptr(30 + k); ptr(0); f32(4, 8, 2, 3); f32(k, 2); f32(0, 0, 0, 0, 0, 0); f32(k === 5 ? 0 : 0.5); i32(k === 5 ? 3 : 7); i32(0); }
const b = Uint8Array.from(buf), dv = new DataView(b.buffer); let p = 0; const c = { u32: () => dv.getUint32((p += 4) - 4, true), i32: () => dv.getInt32((p += 4) - 4, true), f32: () => dv.getFloat32((p += 4) - 4, true), u64: () => Number(dv.getBigUint64((p += 8) - 8, true)), skip: (n) => { p += n; },
  str: () => { const n = c.i32(); p = (p + n + 3) & ~3; }, ptr: () => { c.i32(); return c.u64(); }, floats: (n) => Array.from({ length: n }, () => c.f32()), list: (each, f) => { for (let n = c.i32(); n > 0; n--) f(c); } };
const f = { v: 202103, name: "sheets", cur: () => { p = 0; return c; } }, m = PIX.atlas(f, {}), out = { sheet: [...m].map(([k, x]) => [k, x.tex, x.part, x.off, x.k, x.how]), all: p === b.length };
const dot = (n) => [n, n, n, 255], pic = { w: 2, h: 1, px: Uint8ClampedArray.from([...dot(7), ...dot(8)]) }, q = PIX.pad(pic, 3, 3, 1, 0), row = (y) => [0, 1, 2].map((x) => q.px[(y * 3 + x) * 4]);
const pics = Object.assign(Object.create(UniPictures.prototype), { b: { at: () => [f, { id: 9 }] }, sheets: new Map() }), found = (key, id) => { const x = pics.sheet(f, { key, atlas: { f: 0, id } }); return x ? x.tex.id || x.tex : 0; };
out.found = [found("5,0,0,0,77", 9), found("6,0,0,0,77", 9), found("7,0,0,0,77", 9), found("5,0,0,0,77", 0)];
out.pad = [row(0), row(1), row(2)]; out.whole = PIX.pad(pic, 2, 1, 0, 0) === pic; console.log(JSON.stringify(out));`, &got)
	sideEqual(t, got, `{
		"sheet": [["5,0,0,0,77", 35, [4, 8, 2, 3], [5, 2], 1, 3], ["6,0,0,0,77", 36, [4, 8, 2, 3], [6, 2], 0.5, 7]], "all": true, "found": [35, 0, 0, 0],
		"pad": [[0, 0, 0], [0, 0, 0], [0, 7, 8]], "whole": true}`)
}

// TestWebUniFades: how clear a group of a screen is, in the files that say
// first whether the group is on, and in the older ones that don't.
func TestWebUniFades(t *testing.T) {
	var got map[string]any
	webUni(t, `
const out = {}; for (const on of [true, false]) {
  const b = Buffer.alloc(on ? 24 : 20); let i = 12; if (on) { b[i] = 1; i += 4; } b.writeFloatLE(0.25, i);
  let p = 0; const cur = () => ({ ptr: () => { p = 12; }, skip: (n) => { p += n; }, f32: () => b.readFloatLE((p += 4) - 4) }), g = { id: 1, name: "g", on: true, comps: [2], tr: { id: 3, rot: [0, 0, 0, 1], pos: [0, 0, 0], sc: Array(3).fill(1), kids: [] } };
  const f = { name: "scene", byId: new Map([[2, { cls: 225, size: on ? 23 : 19 }]]), cur }; out[on ? "newer" : "older"] = new UGUI.Node({ b: null }, f, g, null, new Map()).alpha;
}
console.log(JSON.stringify(out));`, &got)
	sideEqual(t, got, `{"newer": 0.25, "older": 0.25}`)
}
