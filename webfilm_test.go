package main

import (
	"crypto/md5"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/storyengine/internal/il2cpp/il2cpptest"
	"github.com/robdevops/storyengine/internal/nodechat"
	nct "github.com/robdevops/storyengine/internal/nodechat/nodechattest"
)

// webChapters is where storyengine and the web player find the videos of
// the build whose data folder is data: for each language, each chapter's
// and its zip, and whom to ask for it.
func webChapters(t *testing.T, root, data string) (want, got map[string][]string) {
	t.Helper()
	d, err := buildCanvasGame(data)
	if err != nil {
		t.Fatal(err)
	}
	place := strings.NewReplacer(videoPacked, "uni/", videoMedia, "uni/media/")
	want = map[string][]string{}
	webUni(t, `
const fs = require("fs"), D = process.argv[2], blob = (p) => new Blob([fs.readFileSync(p)]);
(async () => {
  const b = await UNI.Build.open(new Map([["data.unity3d", blob(D + "/assets/bin/Data/data.unity3d")]]));
  const im = await IL2.Image.open(blob(D + "/lib/arm64-v8a/libil2cpp.so"), new Uint8Array(fs.readFileSync(D + "/assets/bin/Data/Managed/Metadata/global-metadata.dat")));
  const L = new IL2.Layouts(im), lay = (s) => L.script(s); for (const n of b.list()) await b.load(n);
  const g = new NODES.Reader(b, lay).read(), out = {}; NODES.asks(g.online, im.literals());
  for (const [lang] of [...NODES.languages(NODES.tables(b, lay)), ["xx"]]) {
    const E = new NODES.Engine(JSON.parse(JSON.stringify(g)), { text: (x) => x, lang }), o = E.online(); out[lang] = [[o.lang, o.pages.join(), o.word, o.base].join(" ")];
    for (let i = 0; i < g.episodes.length; i++) { const c = E.chapter(i); out[lang].push([c.videos.join(), c.zip.path, c.zip.mb].join(" ")); }
  }
  console.log(JSON.stringify(out));
})();`, &got, root)
	for lang := range got {
		e, err := nodechat.New(d.nodes, nodechat.Options{Lang: lang, Now: time.Now, Video: nodesVideoName, Text: func(s string) (string, bool) { return s, true }})
		if err != nil {
			t.Fatal(err)
		}
		l, pages, word, base := e.Online()
		want[lang] = []string{strings.Join([]string{l, strings.Join(pages, ","), word, base}, " ")}
		for i := range e.Episodes() {
			videos, p := e.Chapter(i)
			for i := range videos {
				videos[i] = place.Replace(videos[i])
			}
			want[lang] = append(want[lang], fmt.Sprintf("%s %s %v", strings.Join(videos, ","), p.Path, p.MB))
		}
	}
	return want, got
}

// TestWebFilmPlaces: the web player finds in a package which videos each
// episode has, and where the app gets those it lacks, as storyengine does.
func TestWebFilmPlaces(t *testing.T) {
	dir := t.TempDir()
	apk, err := os.ReadFile(nodesAPKOf(t, dir, nct.Sample()))
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(dir, "x")
	writeTree(t, root, zipFiles(t, apk))
	bin, meta := nodesCode(t, il2cpptest.FromDomain)
	writeTree(t, root, map[string][]byte{"lib/arm64-v8a/libil2cpp.so": bin, glueAndroid + "/Managed/Metadata/global-metadata.dat": meta})
	want, got := webChapters(t, root, filepath.Join(root, filepath.FromSlash(glueAndroid)))
	if len(got) != 3 || !strings.Contains(want["en"][0], nct.MediaHost+"/first/where.php?key=") || !strings.Contains(want["de"][2], "two/all_de.zip") {
		t.Errorf("storyengine finds %q", want)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// listJSON is l as the player's code has it.
func listJSON(l []string) string {
	b, _ := json.Marshal(l)
	return string(b)
}

// TestWebFilmReply: an info page's answer, the word it is asked with and
// an address to fetch are read as storyengine reads them.
func TestWebFilmReply(t *testing.T) {
	replies := []string{
		"", "~platform*ios~en*https://a.test/;~platform*android~en* https://b.test/ ~de*https://c.test/",
		"\ufeff ~platform*android~de*x*y", "~platform*android;~platform*android~en*late", "en*https://d.test",
	}
	urls := []string{"http://a.test/x", "https://a.test/x", "ftp://a.test/x", "https://u:p@a.test/", "nothing", "javascript:alert(1)", ""}
	texts := []string{"", "a", "askDownloadPlaceOfServer", strings.Repeat("tea ", 14), strings.Repeat("x", 55), strings.Repeat("x", 56), strings.Repeat("ü", 64)}
	var want, got []string
	in := fmt.Sprintf("const R = %s, U = %s, T = %s;", listJSON(replies), listJSON(urls), listJSON(texts))
	for _, r := range replies {
		want = append(want, mediaBase(r, "en"), mediaBase(r, "de"))
	}
	for _, u := range urls {
		_, err := mediaURL(u)
		want = append(want, fmt.Sprint(err == nil))
	}
	for _, s := range texts {
		want = append(want, fmt.Sprintf("%x", md5.Sum([]byte(s))))
	}
	webParts(t, []string{"function md5(", "function filmUrl(", "function filmBase("}, in+`
console.log(JSON.stringify([...R.flatMap((r) => [filmBase(r, "en"), filmBase(r, "de")]), ...U.map((u) => String(!!filmUrl(u))), ...T.map(md5)]));`, &got)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// TestWebFilmDownload: at an episode whose videos the package lacks the
// story waits, asks, and goes on when they are downloaded, or without.
func TestWebFilmDownload(t *testing.T) {
	pkg, err := os.ReadFile(nodesAPKOf(t, t.TempDir(), nct.Sample()))
	if err != nil {
		t.Fatal(err)
	}
	b64 := base64.StdEncoding.EncodeToString
	zip := b64(mediaZipOf(t, "Garden.MP4", madeMP4(5*time.Second, 1, 0)))
	var got map[string][]string
	webPage(t, `const real = window.fetch; window.NET = null; window.LOG = [];
window.fetch = async (u, o) => { u = String(u); if (!u.startsWith("https://example.com/") && !u.startsWith("https://files.test/")) return real(u, o); LOG.push(u.replace(/[0-9a-f]{32}/, "MD5").concat(" ", (o.headers || {}).Range || "")); return window.NET(u, o); };`, `
const bytes = (b) => Uint8Array.from(atob(b), (c) => c.charCodeAt(0)), PKG = bytes("`+b64(pkg)+`"), ZIP = bytes("`+zip+`"), out = {};
const tick = async (f) => { for (let n = 0; n < 400 && !f(); n++) await sleep(500); return !!f(); };
bindStart(); showStart("");
const asks = []; let said = [], REPLY = () => "skip"; ask = async (text, l) => { asks.push(text.slice(0, 40) + "|" + l.map((x) => x.value).join()); await sleep(100); return REPLY(asks.length, text); };
const page = (u) => (u.includes("/first/") ? new Response("no", { status: 500 }) : new Response("~platform*android~en*https://files.test/new/"));
const whole = () => new Response(ZIP, { headers: { "content-length": String(ZIP.length) } });
const cut = (n, more) => new Response(new ReadableStream({ start(c) { c.enqueue(ZIP.slice(more || 0, n)); }, pull(c) { c.error(new TypeError("cut")); } }), { status: more ? 206 : 200, headers: { "content-length": String(ZIP.length - (more || 0)) } });
// plays to the second episode, answering what is asked
const run = async (name, net, reply) => {
  LOG.length = 0; asks.length = 0; window.NET = net; REPLY = reply; UC.S && uniStop();
  await dbRun("files", "readwrite", (st) => st.clear()).catch(() => {});
  await handleInput([{ file: new File([PKG], "chat.apk"), path: "chat.apk" }]); await tick(() => UC.on); await uniStart(null, "en"); FILM.part = null;
  const P = UC.P;
  for (let n = 0; n < 400 && !(P.s.e === 1 && (UC.held || P.s.on)); n++) {
    if (UC.held) { await sleep(500); continue; }
    if (UC.call) { UC.call = null; }
    const t = P.typed(); if (t) { P.answer("Bob"); } else if (P.offers().length) { const l = P.offers(), o = l.find((x) => x.kind === "skip") || l[(n * 7 >> 2) % l.length]; uniTake(o, P.offerText(o)); }
    UC.from -= 3600e3; uniTick(); await sleep(20);
  }
if (UC.held && name === "closed") { await tick(() => LOG.length > 2); const was = UC.S; uniKeep(true); await sleep(500); await uniStart(JSON.parse(JSON.stringify(was)), "en"); }
  await tick(() => !UC.held); await sleep(500);
  out[name] = [String(!!UC.P.s.on), [...UC.files.keys()].filter((n) => /\.mp4$/i.test(n)).sort().join(), asks.join("; "), LOG.join("; "), String(!!filmMenu()), String(!!uniVideo({ video: "garden" }))];
};
await run("downloaded", (u) => (u.includes(".php") ? page(u) : whole()), () => "get");
await run("skipped", () => whole(), () => "skip");
out.menu = [String(!!filmMenu())]; window.NET = (u) => (u.includes(".php") ? page(u) : whole()); const m = filmMenu(); /* (an episode that begins meanwhile waits for it) */ if (m) { LOG.length = 0; m.act(); await sleep(50); filmHold(); await tick(() => !UC.held); out.menu.push(LOG.filter((x) => /zip/.test(x)).length + " zip", String(asks.length)); await sleep(300); out.menu.push(String(!!uniVideo({ video: "garden" })), String(!!filmMenu())); }
let half = 0; await run("resumed", (u, o) => (u.includes(".php") ? page(u) : !half++ ? cut(1000) : cutless(o)), () => "get");
function cutless(o) { const at = +/=(\d+)-/.exec(o.headers.Range)[1]; return new Response(ZIP.slice(at), { status: 206, headers: { "content-length": String(ZIP.length - at) } }); }
await run("moved", (u) => (u.includes(".php") ? page(u) : u.includes("files.test") ? new Response("", { status: 404 }) : whole()), () => "get");
await run("shut", () => { throw new TypeError("Failed to fetch"); }, (n) => (n === 1 ? "get" : "skip"));
await run("broken", (u) => (u.includes(".php") ? page(u) : new Response("tea")), (n) => (n === 1 ? "get" : "skip"));
let hang = 0; await run("closed", (u, o) => (u.includes(".php") ? page(u) : hang++ ? whole() : new Promise((_, no) => o.signal.addEventListener("abort", () => no(new DOMException("x", "AbortError"))))), () => "get");
// stopped while it unpacks: no second download
const keeps = uniKeepVideos; uniKeepVideos = async (l, live) => { UC.film.ctl.abort(); return live() && keeps(l, live); };
await run("stopped", (u) => (u.includes(".php") ? page(u) : whole()), () => "get"); uniKeepVideos = keeps;
// no room to keep them: they play, and a reload asks again
const put = IDBObjectStore.prototype.put; IDBObjectStore.prototype.put = function (v, k) { if (/Garden/.test(k)) throw new Error("full"); return put.call(this, v, k); };
await run("full", (u) => (u.includes(".php") ? page(u) : whole()), () => "get"); IDBObjectStore.prototype.put = put; out.full.push(String(UC.files.has(FILM_GOT)));
return out;`, &got)
	const ask, pages = "This episode's videos are not in the pac|skip,get", "https://example.com/first/where.php?key=MD5 ; https://example.com/second/where.php?key=MD5 ; "
	const own, here, lacks = pages + "https://files.test/new/two/own.zip ", "uni/garten.mp4,uni/media/Garden.MP4", "uni/garten.mp4"
	// whether the story went on, the videos kept, what was asked of the reader and of the network, whether the menu offers them, whether one plays
	want := map[string][]string{
		"downloaded": {"true", here, ask, own, "false", "true"},
		"skipped":    {"true", lacks, ask, "", "true", "false"},
		"menu":       {"true", "1 zip", "1", "true", "false"},
		"resumed":    {"true", here, ask, own + "; https://files.test/new/two/own.zip bytes=1000-", "false", "true"},
		"moved":      {"true", here, ask, own + "; https://example.com/base/two/own.zip ", "false", "true"},
		"shut": {"true", lacks, ask + "; This page could not get the videos: thei|skip,again,link,open",
			pages + "https://example.com/base/two/own.zip ; https://example.com/base/two/own.zip ", "true", "false"},
		"broken":  {"true", lacks, ask + "; The videos of this episode could not be |skip,again", own, "true", "false"},
		"stopped": {"true", lacks, ask, own, "true", "false"},
		"full":    {"true", here, ask, own, "false", "true", "false"},
		"closed":  {"true", here, ask, own + "; " + own, "false", "true"},
	}
	for k, w := range want {
		if !reflect.DeepEqual(got[k], w) {
			t.Errorf("%s:\ngot  %q\nwant %q", k, got[k], w)
		}
	}
}

// TestWebFilmPieces: the app asks for a file piece by piece, tries one
// that fails again, and starts over when the server has another file.
func TestWebFilmPieces(t *testing.T) {
	var got map[string]string
	webParts(t, []string{"const filmBad = ", "const filmAsk = ", "async function filmGet(", "async function filmPull("}, `
const FILM = { stall: 1000, wait: 1, tries: 3, spare: 0, piece: 1000, part: null }, out = {}; let log = [], net;
const APP = { net: async (u, o) => { log.push(o.headers.Range.slice(6) + (o.headers["If-Range"] ? " " + o.headers["If-Range"] : "")); return net(o.headers); } };
const file = (c, n) => new Uint8Array(n).fill(c), part = (b, h, tag) => { const [, x, y] = /=(\d+)-(\d+)/.exec(h.Range), p = b.slice(+x, 1 + +y); return new Response(p, { status: 206, headers: { etag: tag, "content-length": String(p.length), "content-range": "bytes " + x + "-" + (+x + p.length - 1) + "/" + b.length } }); };
const run = async (name, f) => { log = []; net = f; FILM.part = null; let r; try { const b = new Uint8Array(await (await filmGet("https://a.test/x.zip", 1, new AbortController().signal, () => {})).arrayBuffer()); r = b.length + " of " + [...new Set(b)].join(); } catch (e) { r = e.kind; } out[name] = r + ": " + log.join("; "); };
(async () => {
  const a = file(7, 2500), b = file(9, 1500); let n = 0;
  await run("pieces", (h) => part(a, h, '"a"'));
  await run("one fails", (h) => (++n === 2 ? new Response("", { status: 503 }) : part(a, h, '"a"')));
  await run("another file", (h) => (h["If-Range"] ? new Response(b, { headers: { etag: '"b"', "content-length": "1500" } }) : part(a, h, '"a"')));
  await run("whole", () => new Response(b)); await run("gone", () => new Response("", { status: 410 })); await run("down", () => new Response("", { status: 500 }));
  await run("another version", (h) => { const first = h.Range.startsWith("bytes=0-"); return part(first ? a : file(9, 2500), h, JSON.stringify(first ? "a" : "b")); });
  await run("two servers", (h) => (h.Range.startsWith("bytes=0-") ? part(a, h, "") : new Response("", { status: 416 })));
  await run("too large", () => new Response(a, { headers: { "content-length": "2000000" } }));
  console.log(JSON.stringify(out));
})();`, &got)
	want := map[string]string{
		"pieces":       `2500 of 7: 0-999; 1000-1999 "a"; 2000-2999 "a"`,
		"one fails":    `2500 of 7: 0-999; 1000-1999 "a"; 1000-1999 "a"; 2000-2999 "a"`,
		"another file": `1500 of 9: 0-999; 1000-1999 "a"`,
		"whole":        "1500 of 9: 0-999", "gone": "gone: 0-999", "down": "bad: 0-999; 0-999; 0-999", "too large": "bad: 0-999",
		"another version": `bad: 0-999; 1000-1999 "a"; 0-999; 1000-1999 "a"; 0-999; 1000-1999 "a"`, "two servers": "bad: 0-999; 1000-1999; 0-999; 1000-1999; 0-999; 1000-1999",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// TestMobileNet: the app's own requests go by the phone, which its config
// has to turn on, and the page's fetch and XMLHttpRequest stay the browser's.
func TestMobileNet(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	b, err := os.ReadFile(filepath.Join("mobile", "capacitor.config.json"))
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		Plugins struct{ CapacitorHttp struct{ Enabled bool } }
	}
	if err := json.Unmarshal(b, &config); err != nil || !config.Plugins.CapacitorHttp.Enabled {
		t.Errorf("the app's requests by the phone are off: %v", err)
	}
	app, err := os.ReadFile(filepath.Join("mobile", "app.js"))
	if err != nil {
		t.Fatal(err)
	}
	// as Capacitor's bridge leaves them
	const before = `
const asked = []; class Real { open() { return "real"; } } window.CapacitorWebFetch = async (u) => { asked.push(u); };
window.CapacitorWebXMLHttpRequest = { fullObject: Real, prototype: Real.prototype, open: Real.prototype.open };
window.fetch = () => { throw new Error("patched"); }; window.XMLHttpRequest = class {}; Real.prototype.open = () => "patched";
`
	const after = `
(async () => { await STORY_APP.ready; await fetch("https://a.test/x"); await STORY_APP.net("https://a.test/?a=1&b=2", {}); console.log(JSON.stringify([new XMLHttpRequest().open(), ...asked])); })();
`
	file := filepath.Join(t.TempDir(), "run.js")
	if err := os.WriteFile(file, []byte(mobilePage+before+string(app)+after), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(node, file, "{}", "{}").CombinedOutput()
	if want := `["real","https://a.test/x","/_capacitor_http_interceptor_?u=https%3A%2F%2Fa.test%2F%3Fa%3D1%26b%3D2"]`; err != nil || strings.TrimSpace(string(out)) != want {
		t.Errorf("%v: got %s, want %s", err, out, want)
	}
}
