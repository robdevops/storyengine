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

// TestWebPush checks the service worker's notifications while the player is
// closed: the server is told in how long to push and nothing of what is to
// come, a push shows what is due once, and the player's return drops the rest.
func TestWebPush(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no Node")
	}
	sw, err := os.ReadFile("web/sw.js")
	if err != nil {
		t.Fatal(err)
	}
	const empty = `const PUSH = "";`
	if strings.Count(string(sw), empty) != 1 {
		t.Fatal("web/sw.js has no place for the server's address")
	}
	file := filepath.Join(t.TempDir(), "sw.js")
	if err := os.WriteFile(file, []byte(pushStubs+strings.Replace(string(sw), empty, `const PUSH = "https://push.test/api/push";`, 1)+pushDriver), 0o600); err != nil {
		t.Fatal(err)
	}
	b, err := exec.Command(node, file).CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	var got []string
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	want := []string{
		"on true",
		"sent https://fcm.test/1 60000,120000", "text sent false",
		"early:",
		"first: Alice/One./story-a/heard false/Alice",
		"again: Alice/One./story-a/quiet true",
		"other: sent https://fcm.test/1 30000,60000,90000",
		"both late: Alice/Two./story-a/heard false/Alice,Bob/Three./story-b/heard true/Bob",
		"back: sent https://fcm.test/1 , up Bob",
		"back again:, up Bob",
		"tap: Alice at https://a.test/",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

const pushStubs = `
const on = {}, sent = [], shown = [], up = [], store = new Map(), told = []; let now = 1e12, sub = null; Date.now = () => now;
globalThis.addEventListener = (k, f) => { on[k] = f; };
globalThis.caches = { open: async (n) => ({ match: async (k) => { const v = store.get(n + k); return v === undefined ? undefined : new Response(v); }, put: async (k, r) => { store.set(n + k, await r.text()); } }) };
globalThis.fetch = async (u, o) => { if (!o) return new Response(JSON.stringify({ key: "k" })); sent.push(o.body); return new Response("{}"); };
globalThis.clients = { matchAll: async () => [{ url: "https://a.test/", postMessage: (m) => told.push(m.chat), focus: async () => { told.push("https://a.test/"); } }] };
globalThis.registration = {
  scope: "https://a.test/",
  pushManager: { getSubscription: async () => sub, subscribe: async () => (sub = { endpoint: "https://fcm.test/1" }) },
  showNotification: async (title, o) => { const i = up.findIndex((n) => n.tag === o.tag); if (i >= 0) up.splice(i, 1); up.push({ title, tag: o.tag, close() { up.splice(up.indexOf(this), 1); } }); shown.push([title, o.body, o.tag, (o.renotify ? "heard " : "quiet ") + o.silent, ...(o.renotify ? [o.data.chat] : [])].join("/")); },
  getNotifications: async ({ tag }) => up.filter((n) => n.tag === tag),
};
`

const pushDriver = `
(async () => {
  const out = [], run = async (k, e = {}) => { let p; on[k]({ ...e, waitUntil(x) { p = x; } }); await p; }, say = (data, ports) => run("message", { data, ports });
  const asked = () => sent.splice(0).map((b) => { const o = JSON.parse(b); return "sent " + o.to + " " + o.wait.join(); }).join(), seen = () => shown.splice(0).join();
  await say({ campfire: "push" }, [{ postMessage: (x) => out.push("on " + x) }]);
  const x = (sec, title, body, loud) => ({ at: now + sec * 1000, title, body, chat: title, loud });
  await say({ campfire: "ahead", tag: "story-a", page: "https://a.test/", list: [x(60, "Alice", "One.", true), x(120, "Alice", "Two.", true)] });
  const raw = sent.join(); out.push(asked(), "text sent " + /Alice|One/.test(raw));
  now += 10e3; await run("push"); out.push("early:" + seen());
  now += 50e3; await run("push"); out.push("first: " + seen());
  await run("push"); out.push("again: " + seen());
  now += 0; await say({ campfire: "ahead", tag: "story-b", page: "https://b.test/", list: [x(30, "Bob", "Hm.", false), x(90, "Bob", "Three.", false)] }); out.push("other: " + asked());
  now += 100e3; await run("push"); out.push("both late: " + seen());
  await say({ campfire: "here", tag: "story-a" }); out.push("back: " + asked() + ", up " + up.map((n) => n.title).join());
  await say({ campfire: "here", tag: "story-a" }); out.push("back again:" + asked() + ", up " + up.map((n) => n.title).join());
  await run("notificationclick", { notification: { close() {}, data: { page: "https://a.test/", chat: "Alice" } } }); out.push("tap: " + told.join(" at "));
  console.log(JSON.stringify(out));
})();`

// TestWebPushPage checks the page's side: what is to come is handed over when
// it is hidden, shown by the service worker from then on, and called off when
// the page is back. Without a push server the page shows its own.
func TestWebPushPage(t *testing.T) {
	var got []string
	webParts(t, append([]string{"function workerShow(", "const workerTell = ", "function notifyAway(", "function notifyBack("}, notifyParts...), `
const location = { href: "https://example.com/" };`+notifyStubs+`
const out = [], list = [{ at: 1, title: "Alice", body: "One." }]; G.started = true;
NT.worker = { active: { postMessage: (m) => out.push(m.campfire + " " + m.tag + " " + (m.list || []).length) } }; prefs.notify = { [G.gameId]: "grouped" };
const go = (push) => { NT.push = push; document.hidden = true; notifyAway(list); notifyLines([{ who: "Alice", text: "One." }]); out.push("own " + told().length); document.hidden = false; notifyBack(); };
go(true); go(false); NT.push = true; notifyAway([]); Notification.permission = "denied"; notifyAway(list); out.push(String(NT.armed));
console.log(JSON.stringify(out));`, &got)
	if want := []string{"ahead story-made up 1", "due story-made up 0", "own 0", "here story-made up 0", "own 1", "false"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
