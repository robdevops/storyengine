package main

import (
	"bytes"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
)

// TestWebOffline checks the player as a browser's app, as the site has it:
// its page opens from what its service worker kept when the network is gone,
// is the newest one when it isn't, and other pages are left alone. Switched
// off, as it is for now, a browser that had it drops it.
func TestWebOffline(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no Node")
	}
	dir := t.TempDir()
	if b, err := exec.Command(node, "scripts/site.js", dir).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	play, err := os.ReadFile(filepath.Join(dir, "play", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Count(play, []byte("const PWA = false;")) != 1 {
		t.Fatal("the player has no switch for it")
	}
	play = regexp.MustCompile(`<meta http-equiv="Content-Security-Policy"[^>]*>`).ReplaceAll(play, nil) // (it lets only the page's own script run)
	var down, off atomic.Bool
	var version atomic.Value
	version.Store("one")
	files := http.FileServer(http.Dir(dir))
	var got map[string]any
	chromePage(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch p := r.URL.Path; {
		case p == "/":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(offlineDriver))
		case p == "/set":
			if q := r.URL.Query(); q.Has("version") {
				version.Store(q.Get("version"))
			} else if q.Has("off") {
				off.Store(true)
			} else {
				down.Store(q.Get("down") == "1")
			}
		case down.Load():
			panic(http.ErrAbortHandler)
		case p == "/play/":
			w.Header().Set("Content-Type", "text/html")
			page := string(play)
			if !off.Load() {
				page = strings.Replace(page, "const PWA = false;", "const PWA = true;", 1)
			}
			w.Write([]byte(strings.Replace(page, "<body", `<body data-version="`+version.Load().(string)+`"`, 1)))
		default:
			files.ServeHTTP(w, r)
		}
	}), &got)
	want := map[string]any{"first": "one", "newer": "two", "offline": "two", "query": "two", "other": "", "scopes": []any{"/play/"}, "links": []any{"player.webmanifest", "icon-192.png"},
		"off": "two", "left": []any{}, "kept": []any{}, "offLinks": 0.0}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

const offlineDriver = `<!doctype html><iframe id="f"></iframe><script>(async () => {
const f = document.getElementById("f"), out = {}, nap = (ms) => new Promise((d) => setTimeout(d, ms));
const open = async (at) => { const on = new Promise((d) => { f.onload = d; }); f.src = at; await on; try { return f.contentDocument.body.dataset.version || ""; } catch (e) { return ""; } };
try {
  out.first = await open("/play/");
  for (let i = 0; i < 200; i++) { const r = await navigator.serviceWorker.getRegistration("/play/"); if (r && r.active && await caches.match(location.origin + "/play/")) break; await nap(50); }
  out.links = [...f.contentDocument.querySelectorAll('link[rel="manifest"], link[rel="apple-touch-icon"]')].map((l) => l.getAttribute("href"));
  await fetch("/set?version=two"); out.newer = await open("/play/"); await nap(300);
  await fetch("/set?down=1"); out.offline = await open("/play/?again"); out.query = await open("/play/?a=1#b"); out.other = await open("/starter/");
  out.scopes = (await navigator.serviceWorker.getRegistrations()).map((r) => new URL(r.scope).pathname);
  await fetch("/set?down=0"); await fetch("/set?off=1"); out.off = await open("/play/");
  for (let i = 0; i < 200 && ((await navigator.serviceWorker.getRegistrations()).length || (await caches.keys()).length); i++) await nap(50);
  out.left = (await navigator.serviceWorker.getRegistrations()).map((r) => r.scope); out.kept = await caches.keys();
  out.offLinks = f.contentDocument.querySelectorAll('link[rel="manifest"]').length;
} catch (e) { out.error = String(e); }
fetch("/result", { method: "POST", body: JSON.stringify(out) });
})();</script>`

// TestWebWorkerNotifies checks notifications in a browser that shows them
// only from a service worker: shown silent, closed when the page is back, and
// a tap opens what it is of.
func TestWebWorkerNotifies(t *testing.T) {
	var got []string
	webParts(t, append([]string{"function workerShow("}, notifyParts...), `
const location = { href: "https://example.com/" };`+notifyStubs+`
Notification = class { constructor() { throw new TypeError("Illegal constructor"); } }; Notification.permission = "granted"; window.Notification = Notification;
(async () => {
  const up = [], out = [], nap = () => new Promise((d) => setTimeout(d, 5)); document.hidden = true; prefs.notify = { [G.gameId]: "grouped" };
  NT.worker = { showNotification: async (title, o) => { up.push({ title, o, close() { up.splice(up.indexOf(this), 1); } }); }, getNotifications: async ({ tag }) => up.filter((n) => n.o.tag === tag) };
  notifyLines([{ who: "Alice", text: "One." }], false, () => out.push("opened")); await nap();
  out.push(up.map((n) => n.title + ": " + n.o.body + " " + n.o.silent + " " + n.o.data.page).join());
  notifyLines([{ who: "Bob", text: "Two." }]); await nap(); out.push(String(up.length));
  NT.tap(); notifyClear(); await nap(); out.push(String(up.length));
  notifyLines([{ who: "Bob", text: "Three." }]); notifyClear(); await nap(); out.push(String(up.length));
  console.log(JSON.stringify(out));
})();`, &got)
	if want := []string{"Alice: One. true https://example.com/", "1", "opened", "0", "0"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestWebNotifyFaults checks what the reader is told of notifications: one at
// once when they are turned on, the browser's reason when it shows none, and
// that the device had paused the page when a message comes long after its time.
func TestWebNotifyFaults(t *testing.T) {
	var got []string
	webParts(t, append([]string{"function workerShow(", "function notifyAsk(", "function notifyTry(", "function notifyLate("}, notifyParts...), `
const location = { href: "https://example.com/" };`+strings.Replace(notifyStubs, "toast = () => {}", "toast = (x) => out.push(x), out = [], chatSay = (k) => k", 1)+`
Notification = class { constructor() { throw new TypeError("Illegal constructor"); } }; Notification.permission = "granted"; window.Notification = Notification;
const heard = []; document.addEventListener = (k, f) => heard.push(f); document.removeEventListener = (k, f) => heard.splice(heard.indexOf(f), 1);
(async () => {
  const nap = () => new Promise((d) => setTimeout(d, 5)), show = (hidden) => { document.hidden = hidden; for (const f of heard.slice()) f(); };
  NT.worker = { showNotification: async (title, o) => { out.push("shown " + title + " " + o.body); }, getNotifications: async () => [] };
  setNotifyMode("grouped", true); await nap();
  NT.worker.showNotification = async () => { throw new Error("Refused."); };
  setNotifyMode("grouped", true); await nap();
  document.hidden = true; notifyLines([{ who: "Alice", text: "One." }]); await nap(); out.push(String(NT.open));
  notifyLate(Date.now() - 60000); out.push("not away"); NT.away = Date.now() - 90000;
  notifyLate(Date.now() - 1000); notifyLate(Date.now() - 100000); out.push("on time");
  notifyLate(Date.now() - 60000); out.push("hidden"); show(false); show(true); show(false); notifyLate(Date.now() - 60000);
  console.log(JSON.stringify(out));
})();`, &got)
	if want := []string{"shown notify notifyWhen", "noNotify (Refused.)", "noNotify (Refused.)", "null", "not away", "on time", "hidden", "notifyLate"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
