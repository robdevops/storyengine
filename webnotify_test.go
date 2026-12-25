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
var notifyParts = []string{"const NT = ", "function notifyMode(", "function setNotifyMode(", "const notifyText = ", "function notifyShow(", "function notifyLines(", "function notifyClear("}

const notifyStubs = `
const APP = null, prefs = {}, G = { gameId: "made up", app: null, title: null }, appNotifyRow = () => false, savePrefs = () => {}, notifyIcon = () => undefined, decodeEntities = (s) => s, oneLine = (s) => s, toast = () => {};
const shown = []; class Notification { static permission = "granted"; constructor(title, o) { this.title = title; this.body = o.body; this.shut = false; shown.push(this); } close() { this.shut = true; } }
const window = { Notification, focus() { document.hidden = false; notifyClear(); } }, document = { hidden: false }; globalThis.Notification = Notification;
const told = () => shown.splice(0).map((n) => n.title + ": " + n.body);
`

// TestWebUniNotifies checks what a Unity game of node components notifies:
// who wrote and what, and who calls, only when turned on, while the page is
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
const out = { off: (document.hidden = true, come(say("a", 0, "Hello."))) };
setNotifyMode("grouped"); document.hidden = false; out.seen = come(say("a", 0, "Hello.")); document.hidden = true;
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
	webParts(t, append([]string{"function uniLines(", "function uniNews(", "function uniPut("}, notifyParts...), script, &got)
	for k, w := range want {
		if !reflect.DeepEqual(got[k], w) {
			t.Errorf("%s: %q, want %q", k, got[k], w)
		}
	}
}
