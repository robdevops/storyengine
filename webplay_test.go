package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// webPage runs script in the whole web player, in a real browser with a
// phone's window, once the page is up, and decodes what it gives into out.
// The page's clock goes 50 times as fast. The script has sleep(ms) and
// story(text), which plays a chat story, or goes on with it as after a
// reload; before runs ahead of the player.
func webPage(t *testing.T, before, script string, out any) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("web", "player.html"))
	if err != nil {
		t.Fatal(err)
	}
	webPageOf(t, openPlayer(t, b), before, script, out)
}

// openPlayer is the player b opening packages that no maker signed too, as
// the tests' are.
func openPlayer(t *testing.T, b []byte) []byte {
	t.Helper()
	const on = "\nconst OFFICIAL = true;\n"
	if !bytes.Contains(b, []byte(on)) {
		t.Fatal("the player has no OFFICIAL")
	}
	return bytes.Replace(b, []byte(on), []byte("\nconst OFFICIAL = false;\n"), 1)
}

// webPageOf is webPage with the player given.
func webPageOf(t *testing.T, player []byte, before, script string, out any) {
	t.Helper()
	head, tail, ok := strings.Cut(string(player), "\nboot();\n")
	if !ok {
		t.Fatal("the player has no boot()")
	}
	page := strings.Replace(head, "<head>", `<head><script>{
const now = Date.now, from = now(), later = setTimeout; Date.now = () => from + (now() - from) * 50; window.setTimeout = (f, ms, ...a) => later(f, ms / 50, ...a);
`+before+`}</script>`, 1) + `
const sleep = async (ms) => { await new Promise((r) => setTimeout(r, ms)); csRun(); };
const story = async (text) => { chatStop(); prefs.lang = {}; await startChat(new Map([["cst/gate.twee", { blob: new Blob([text]) }]]), true); await sleep(9000); };
const said = () => CS.chats.flatMap((c) => CS.log[c.id]).map((m) => (m.me ? "Me: " : "") + m.text), kept = () => JSON.parse(lsGet("play:" + CS.id));
(async () => {` + script + `})().catch((e) => String(e.stack)).then((x) => fetch("/result", { method: "POST", body: JSON.stringify(x) }));
` + tail
	chromePage(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, page)
	}), out)
}

// browserDir is a folder for a browser's own files. Its helpers can write there
// a moment after the browser has closed, which t.TempDir takes for a failure.
func browserDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "browser")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for i := 0; os.RemoveAll(dir) != nil && i < 20; i++ {
			time.Sleep(100 * time.Millisecond)
		}
	})
	return dir
}

// chromePage opens the front page of site in a real browser with a phone's
// window, or that of flags, and decodes what it posts to /result into out.
func chromePage(t *testing.T, site http.Handler, out any, flags ...string) {
	t.Helper()
	chrome := ""
	for _, n := range []string{"google-chrome", "chromium", "chromium-browser", "chrome"} {
		if p, err := exec.LookPath(n); err == nil {
			chrome = p
			break
		}
	}
	if chrome == "" {
		t.Skip("no Chrome")
	}
	result := make(chan []byte, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/result" {
			b, _ := io.ReadAll(r.Body)
			result <- b
		} else {
			site.ServeHTTP(w, r)
		}
	}))
	defer srv.Close()
	args := append([]string{"--headless", "--no-sandbox", "--disable-gpu", "--disable-background-networking", "--window-size=500,800", "--lang=en", "--user-data-dir=" + browserDir(t), "--remote-debugging-port=0"}, flags...)
	cmd := exec.Command(chrome, append(args, srv.URL)...)
	cmd.WaitDelay = 5 * time.Second
	if err := cmd.Start(); err != nil {
		t.Skipf("Chrome doesn't run here: %v", err)
	}
	defer func() {
		cmd.Process.Signal(os.Interrupt)
		late := time.AfterFunc(5*time.Second, func() { cmd.Process.Kill() }) // (one now and then never closes)
		defer late.Stop()
		cmd.Wait()
	}()
	select {
	case b := <-result:
		if err := json.Unmarshal(b, out); err != nil {
			t.Fatalf("%v: %.600q", err, b)
		}
	case <-time.After(time.Minute):
		t.Fatal("the page gave no result in a minute")
	}
}

// TestWebLanguage checks the Language setting of a chat story with two: the
// story, the chats and the player's own words change, and the reader's place,
// what they have read and the chat they are in stay. A story in one language
// has no such setting.
func TestWebLanguage(t *testing.T) {
	const script = `
const en = ":: StoryTitle\nGate\n\n:: Start\n[chat Alice]\nAlice: Ready?\n[[Yes|Two]]\n[[No|Two]]\n\n:: Two\n[group Keepers: Alice, Bob]\nBob: Which way?\n[[Left|End]]\n[[Right|End]]\n\n:: End\nBob: Done.\n[ending Home]\n";
const de = en.replace("Ready?", "Bereit?").replace("[[Yes|", "[[Ja|").replace("[[No|", "[[Nein|").replace("Keepers", "Wache").replace("Which way?", "Wohin?").replace("[[Left|", "[[Links|").replace("[[Right|", "[[Rechts|").replace("Done.", "Fertig.").replace("Home", "Daheim");
const files = new Map([["cst/gate_en.twee", { blob: new Blob([en]) }], ["cst/gate_de.twee", { blob: new Blob([de]) }]]), out = [];
const rows = () => [...document.querySelectorAll("#panel button")].map((b) => b.textContent.trim()), tap = (t) => [...document.querySelectorAll("#panel button")].find((b) => b.textContent.trim().startsWith(t)).click();
const see = () => out.push([CS.code, document.documentElement.lang, CHATLOOK.at || "", document.querySelector("#csTray .kq") ? document.querySelector("#csTray .kq").textContent : document.querySelector("#csTray [role=group]")?.ariaLabel || "", ...said(), ...CS.chats.map((c) => c.id + " " + (CS.K.read[c.id] || 0))]);
prefs.lang = {}; await startChat(files, true); await sleep(9000);
CHATLOOK.jump("Alice"); await sleep(500); csAnswer(1); await sleep(20000); CHATLOOK.jump("Keepers"); await sleep(500); see();
CSM.settings(); tap("Language"); out.push(rows().slice(-2)); tap("Deutsch"); await sleep(9000); see();
out.push([$("#panel h1").textContent, String(rows().some((r) => r.startsWith("Sprache"))), prefs.lang[CS.id]]);
PANEL.close(); csAnswer(0); await sleep(20000); see();
await csLang("en"); await sleep(9000); see(); out.push([lsGet("ends:" + CS.id)]);
await story(en); CSM.settings(); out.push([String(rows().some((r) => r.startsWith("Language")))]);
return out;
`
	var got [][]string
	webPage(t, "", script, &got)
	want := [][]string{
		{"en", "en", "Keepers", "Your response:", "Ready?", "Me: No", "Which way?", "Alice 2", "Keepers 1"},
		{"English", "Deutsch"},
		{"de", "de", "Wache", "Deine Antwort:", "Bereit?", "Me: Nein", "Wohin?", "Alice 2", "Wache 1"},
		{"Einstellungen", "true", "de"},
		{"de", "de", "Wache", "Ende: Daheim", "Bereit?", "Me: Nein", "Wohin?", "Me: Links", "Fertig.", "Alice 2", "Wache 3"},
		{"en", "en", "Keepers", "The end: Home", "Ready?", "Me: No", "Which way?", "Me: Left", "Done.", "Alice 2", "Keepers 3"},
		{`["Home"]`},
		{"false"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// deadEndStory has a choice that leads nowhere, a wait that does, and a
// checkpoint before a question.
const deadEndStory = `:: Start
[chat Alice]
Alice: Ready?
[[Yes|Two]]
[[No|Two]]

:: Two
[checkpoint The gate]
Alice: Which way?
[[Left|Nowhere]]
[[Right|Three]]
[[Wait|Four]]

:: Three
Alice: Here we are.
[ending The garden]

:: Four
Alice: Bob waters the garden.
[wait 100s]
[[Nowhere]]
`

// TestWebPlayError checks a chat story with an error in it: it is not an
// ending, the question it came after can be answered again, also after a
// reload, and the app is told of what comes before
// the error.
func TestWebPlayError(t *testing.T) {
	const script = `
const text = ` + "`" + deadEndStory + "`" + `, out = {}, see = () => { const q = CSM.asks[0]; return [q ? q.choices.join() : "", CS.end ? CS.end.title + "|" + (CS.end.stuck ? "stuck" : "") : "", lsGet("ends:" + CS.id) || "", CS.S && kept().path.map((p) => p.t || "g").join(), said().pop()].join(" / "); };
const toasts = () => [...document.querySelectorAll(".toast")].map((e) => (/can.t go on/.test(e.textContent) ? "error" : e.textContent));
await story(text); CHATLOOK.go("Alice"); csAnswer(0); await sleep(9000);
csAnswer(0, "to the left"); out.toasts = toasts(); await sleep(9000); out.wrong = see();
await story(text); out.again = see();
csAnswer(2); out.ahead = csAhead().map((x) => x.body); await sleep(150000); out.wait = see(); out.tray = $("#csTray h2").textContent.replace(/:.*/, "");
await story(text); out.reload = see();
csAgain(CS.marks[0].path); await sleep(9000); out.back = see(); csAnswer(1); await sleep(9000); out.right = see();
return out;`
	var got map[string]any
	webPage(t, "", script, &got)
	want := map[string]any{
		"toasts": []any{"error"},
		"wrong":  "Left,Right,Wait /  /  / Yes,g / Which way?",
		"again":  "Left,Right,Wait /  /  / Yes,g / Which way?",
		"wait":   " / |stuck /  / Yes,g,Wait / Bob waters the garden.", "tray": "The story can’t go on",
		"reload": " / |stuck /  / Yes,g,Wait / Bob waters the garden.",
		"ahead":  []any{"Bob waters the garden."},
		"back":   "Left,Right,Wait /  /  / Yes,g / Which way?",
		"right":  ` / The garden| / ["The garden"] / Yes,g,Right / Here we are.`,
	}
	for k, w := range want {
		if !reflect.DeepEqual(got[k], w) {
			t.Errorf("%s: %q, want %q", k, got[k], w)
		}
	}
}

// TestWebPlayOwnWords checks that words typed for an answer a changed story
// has no more are not shown for the answer given in its place.
func TestWebPlayOwnWords(t *testing.T) {
	const script = `
const text = (cs) => ":: Start\n[chat Alice]\nAlice: One?\n[[Left|Two]]\n[[Right|Two]]\n\n:: Two\nAlice: Two?\n" + cs.map((c) => "[[" + c + "|Three]]\n").join("") + "\n:: Three\nAlice: Three?\n[[Yes|Four]]\n[[No|Four]]\n\n:: Four\nAlice: Bye.\n";
await story(text(["Milk", "Water", "Tea"])); csAnswer(0, "the left one"); await sleep(9000); csAnswer(2, "a nice cup of tea"); await sleep(9000); const out = [said()];
await story(text(["Milk", "Water"])); out.push(said()); csAnswer(1); await sleep(9000); out.push(said());
await story(text(["Milk", "Water"])); out.push(said());
return out;`
	var got [][]string
	webPage(t, "", script, &got)
	cut := []string{"One?", "Me: the left one", "Two?"}
	want := [][]string{append(slices.Clip(cut), "Me: a nice cup of tea", "Three?"), cut, append(slices.Clip(cut), "Me: Water", "Three?"), append(slices.Clip(cut), "Me: Water", "Three?")}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}

// TestWebChatBanner checks that the banner of a new message opens the chat
// it came to, where another message has since put the chats in another order.
func TestWebChatBanner(t *testing.T) {
	const script = `
const logs = { Alice: [], Bob: [] }; let n = 0;
const M = { title: "Chats", lang: "en", day: "", read: {}, typing: {}, wait: null, end: null, asks: [], foot: [], look: csLook(), log: (id) => logs[id], url: () => null, face: () => null, changed() {},
  get chats() { const at = (id) => (logs[id].length ? logs[id][logs[id].length - 1].id : 0); return Object.keys(logs).sort((a, b) => at(b) - at(a)).map((id) => ({ id, title: id, people: [id], group: false, state: "" })); } };
const come = (id) => { const m = { id: ++n, k: "say", who: id, text: "Hello " + n, file: "", time: "" }; logs[id].push(m); CHATLOOK.came(id, m, true); };
CHATLOOK.start(M, "Alice"); come("Bob"); const says = $("#csBan b").textContent; come("Alice"); $("#csBan").click();
return [says, CHATLOOK.at];`
	var got []string
	webPage(t, "", script, &got)
	if want := []string{"Bob", "Bob"}; !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}

// TestWebChatSound checks that a [sound FILE] is heard once, as the story
// gets to it, with the music going on, and not late, after a reload, with the
// sound turned off, nor on going back; that a fourth takes the place of the
// first; and that a restart stops them.
func TestWebChatSound(t *testing.T) {
	const script = `
let T = Date.now(); Date.now = () => T;
const pass = (secs) => { for (let n = 0; n < secs * 4; n++) { T += 250; csRun(); } };
const text = ":: StorySettings\nmusic: rain.mp3\n\n:: Start\n[chat Alice]\nAlice: Listen.\n[sound lamp.mp3]\nAlice: Was that the lamp?\n[[Yes|Two]]\n[[No|Two]]\n\n:: Two\n[checkpoint Later]\n[Alice is away 1h]\n[sound lamp.mp3]\nAlice: Again!\n[[Oh|Three]]\n[[Yes|Three]]\n\n:: Three\n[sound lamp.mp3]\n[sound gate.mp3]\n[sound lamp.mp3]\n[sound gate.mp3]\nAlice: All of them.\n[[Bye|Four]]\n[[Yes|Four]]\n\n:: Four\nAlice: Bye.\n";
const load = async () => { chatStop(); prefs.lang = {}; await startChat(new Map([["cst/gate.twee", { blob: new Blob([text]) }], ...["rain", "lamp", "gate"].map((n) => ["cst/media/" + n + ".mp3", { blob: new Blob(["ID3 " + n]) }])]), true); };
const out = [], see = (what) => { out.push(what + ": " + played.splice(0).map(([a, src]) => (a === musicEl ? "music" : ["lamp", "gate"].find((n) => src === CSM.url(n + ".mp3", "sound")))).filter((n) => n !== "music").join() + (G.musicFile ? "" : " no music") + " " + soundEls.filter((a) => a.src).length); };
prefs.sound = prefs.music = true;
await load(); pass(20); see("first"); await load(); pass(20); see("reloaded");
csAnswer(0); pass(9); T += 7200000; csRun(); see("late"); pass(9);
csAnswer(0); pass(9); see("four"); csAgain(CS.marks[0].path); see("back");
prefs.sound = false; csAgain(null); pass(20); see("off"); return out;`
	const before = `window.played = []; HTMLMediaElement.prototype.play = function () { played.push([this, this.src]); return Promise.resolve(); };`
	var got []string
	webPage(t, before, script, &got)
	want := []string{"first: lamp 1", "reloaded:  0", "late:  0", "four: lamp,gate,lamp,gate 3", "back:  0", "off:  0"}
	if !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}

// TestWebChatSoundRows checks that a chat story's settings show Sound, Music and Message sounds only where there is something to hear,
// and that Message sounds follow Sound.
func TestWebChatSoundRows(t *testing.T) {
	const script = `
const mp3 = (n) => ["cst/media/" + n, { blob: new Blob(["ID3 " + n]) }], load = async (head, line, ...files) => { chatStop(); await startChat(new Map([["cst/gate.twee", { blob: new Blob([":: StorySettings\nskin: paper\n" + head + "\n\n:: Start\n[chat Alice]\nAlice: Listen.\n" + line + "\n[[Yes|Two]]\n\n:: Two\nBye.\n"]) }], ...files.map(mp3)]), true); };
const out = [], row = (k) => [...document.querySelectorAll("#panel button")].find((b) => b.textContent.startsWith(word(k))), rows = () => { CSM.settings(); const l = ["sound", "music", "chime"].filter(row).join("+"); history.back(); return l; };
prefs.sound = true; for (const a of [["", ""], ["", "[sound lamp.mp3]"], ["", "[sound lamp.mp3]", "lamp.mp3"], ["music: rain.mp3", "", "rain.mp3"], ["message sound: tap.mp3", ""], ["message sound: tap.mp3", "", "tap.mp3"], ["sent sound: tap.mp3", "", "tap.mp3"]]) { await load(...a); out.push(rows()); await sleep(2000); }
await load("message sound: tap.mp3", "", "tap.mp3"); CSM.settings(); const is = () => [prefs.sound, chimes()].join(); out.push(is()); row("sound").click(); out.push(is()); row("chime").click(); out.push(is()); row("chime").click(); out.push(is()); return out;`
	var got []string
	webPage(t, "", script, &got)
	want := []string{"", "", "sound", "music", "", "sound+chime", "sound", "true,true", "false,false", "true,true", "true,false"}
	if !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}

// TestWebChatBack checks that each press of the back button does something:
// after a reload or a restart with screens open, and after a notification has
// closed them.
func TestWebChatBack(t *testing.T) {
	const script = `
const out = [], see = async () => { await sleep(9000); out.push([CHATLOOK.at || "list", PANEL.on ? "settings" : "", (history.state && history.state.nav) || 0].join()); };
const text = ":: Start\n[chat Bob]\nBob: Hello.\n[chat Alice]\nAlice: Hello.\n[[Yes|Two]]\n[[No|Two]]\n\n:: Two\nBye.\n"; await story(text); await see();
CHATLOOK.go("Alice"); CSM.settings(); await see(); csGo("Bob"); await see(); history.back(); await see();
CSM.settings(); await see(); csGo("Bob"); await see(); CSM.settings(); await see(); history.back(); await see(); history.back(); await see();
CHATLOOK.go("Alice"); CSM.settings(); await see(); await story(text); await see(); csAgain(null); await see();
return out;`
	var got []string
	webPage(t, `history.replaceState({ nav: 0 }, ""); history.pushState({ nav: 1 }, ""); history.pushState({ nav: 2 }, "");`, script, &got)
	want := []string{"list,,0", "Alice,settings,2", "Bob,,1", "list,,0", "list,settings,1", "Bob,,1", "Bob,settings,2", "Bob,,1", "list,,0", "Alice,settings,2", "Alice,,1", "list,,0"}
	if !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}

// TestWebChatNames checks, in each skin, that a message says who sent it in
// a group, also over an emoji, and that none has a time.
func TestWebChatNames(t *testing.T) {
	const script = `
const text = ":: StorySettings\nskip delays: on\n\n:: Start\n[chat Alice]\nAlice: The gate is shut.\nAlice: The lamp is out too.\n[Alice is asleep 8h]\nAlice: The gate is open again.\n[Alice is on the ladder 4h]\nAlice: [voice steps.mp3]\n[Alice is on the ladder 24h]\nAlice: Now it is painted.\n[group Keepers: Alice, Bob]\nAlice: Who has the ladder?\nBob: ❤️\nBob: My heart, that is.\n";
await startChat(new Map([["cst/gate.twee", { blob: new Blob([text]) }], ["cst/media/steps.mp3", { blob: new Blob(["ID3 "]) }]]), true); await sleep(60000);
const out = {}, seen = (of) => [...document.querySelectorAll(of)].filter((e) => e.getClientRects().length).map((e) => e.textContent).join();
for (const id in LOOKS) { CS.skin = { id, own: null }; CHATLOOK.dress(); const l = []; for (const c of CS.chats) { CHATLOOK.go(c.id); l.push(seen("#csMsgs time"), seen("#csMsgs .km em")); } out[id] = l.join(" / "); }
return out;`
	var got map[string]string
	webPage(t, "", script, &got)
	want := map[string]string{"crapchat": " / Alice /  / Alice,Bob"}
	for _, id := range []string{"default", "whazzup", "telegrim", "xitter", "umessage", "bookface", "instasham", "wegossip", "bubblegum", "paper", "wildflower", "nightgarden", "neon", "terminal", "riot", "brick", "orbit", "walnut"} {
		want[id] = " /  /  / Alice,Bob"
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}

// TestWebChatFit checks two pictures: a profile's fills the page in the skin
// where it is that wide, and the one over a chat stays beside the list in a
// wide window.
func TestWebChatFit(t *testing.T) {
	const script = `
await story(":: Start\n[chat Alice]\nAlice: Hello.\n"); CHATLOOK.go("Alice"); const box = (d, s) => d.querySelector(s).getBoundingClientRect();
const small = document.createElement("canvas").toDataURL(); Object.defineProperty(CSM, "face", { value: () => small });
CS.skin = { id: "telegrim", own: null }; CHATLOOK.dress(); CHATLOOK.draw(); $("#csFace").click(); await sleep(20000); const out = [box(document, ".kprof").width - box(document, ".kbig").width];
const f = document.createElement("iframe"); f.style.width = "900px"; f.srcdoc = document.documentElement.outerHTML.replace(/<script[^]*?<\/script>/g, ""); await new Promise((r) => { f.onload = r; document.body.append(f); });
for (const id in LOOKS) { f.contentDocument.querySelector("#cs").className = id + " open"; if (box(f.contentDocument, "#csFace").x < box(f.contentDocument, "#csChat").x + 4) out.push(id); }
return out;`
	var got []any
	webPage(t, "", script, &got)
	if !reflect.DeepEqual(got, []any{0.0}) {
		t.Errorf("the profile's picture is %v px too narrow, and over the list in %v", got[0], got[1:])
	}
}

// TestWebAppTap checks that a tap on the app's notification opens its chat
// in an app without a story of its own too.
func TestWebAppTap(t *testing.T) {
	const script = `
await boot(); await story(":: Start\n[chat Bob]\nBob: Hello.\n[chat Alice]\nAlice: Hello.\n"); CHATLOOK.go("Alice"); for (const f of window.taps) f("Bob"); await sleep(9000);
return [CHATLOOK.at, String(window.taps.length)];`
	var got []string
	webPage(t, `window.taps = []; window.STORY_APP = { ready: null, link: async () => "", linked() {}, story: async () => null, ahead() {}, opened: (f) => window.taps.push(f) };`, script, &got)
	if want := []string{"Bob", "1"}; !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}

// TestWebAppBack checks the app's back button: it closes the question box as
// its Cancel does, the menu and the start screen over a story, and has the app
// left with nothing open.
func TestWebAppBack(t *testing.T) {
	const script = `
await boot(); const out = [String(APP.back())]; await story(":: Start\n[chat Bob]\nBob: Hello.\n");
const back = (q) => out.push(APP.back() + " " + document.querySelector(q).hidden);
const said = confirmBox("Sure?"); back("#modalWrap"); out.push(String(await said));
$("#menu").hidden = false; showStart(""); $("#menu").hidden = false; back("#start"); back("#menu"); out.push(String(!!history.state || APP.back()));
NET.on = true; NET.O = {}; out.push(APP.back() + " " + NET.O.$back); NET.dead = true; out.push(String(APP.back())); NET.on = NET.dead = false;
UC.on = true; UC.view = { at: "chat" }; UC.side = { app: {} }; out.push(APP.back() + " " + UC.view.at); UC.on = false;
return out;`
	var got []string
	webPage(t, `window.STORY_APP = { ready: null, link: async () => "", linked() {}, story: async () => null, ahead() {}, opened() {} };`, script, &got)
	if want := []string{"false", "true true", "false", "true true", "true true", "false", "true 1", "false", "false chat"}; !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}

// TestWebAppFull checks the app's switch that hides the phone's status bar:
// off at first, in the story's language, kept for the next start; a web page
// has none.
func TestWebAppFull(t *testing.T) {
	const story = `
await boot(); await story(":: Start\n[chat Bob]\nBob: Hello.\n"); CSM.settings();
const row = [...document.querySelectorAll("body *")].filter((e) => !e.children.length && e.textContent === "Full screen");`
	var web []string
	webPage(t, "", story+` return [String(row.length)];`, &web)
	if want := []string{"0"}; !slices.Equal(web, want) {
		t.Errorf("on the web %q, want %q", web, want)
	}
	var app []string
	webPage(t, `window.full = []; window.STORY_APP = { ready: null, link: async () => "", linked() {}, story: async () => null, ahead() {}, opened() {}, full: (on) => window.full.push(on) };`, story+`
const out = [String(row.length), String(fullRow()[0].on)]; fullRow()[0].set(true); out.push(String(window.full), String(JSON.parse(lsGet("prefs")).full), fullKey(() => {})[0][0]); return out;`, &app)
	if want := []string{"1", "false", "true", "true", "Full screen: on"}; !slices.Equal(app, want) {
		t.Errorf("in the app %q, want %q", app, want)
	}
}

// TestWebAppLinks checks the switch for links to published stories: only in
// the app that can choose, on as it says, and told when it is turned.
func TestWebAppLinks(t *testing.T) {
	const app = `window.told = []; window.STORY_APP = { ready: null, link: async () => "", linked() {}, story: async () => null, ahead() {}, opened() {}, full() {}, opens: true, setOpens(on) { this.opens = on; window.told.push(on); } };`
	const script = `
await boot(); await story(":: Start\n[chat Bob]\nBob: Hello.\n"); CSM.settings();
const row = () => [...document.querySelectorAll("#panel *")].filter((e) => !e.children.length && e.textContent === "Open campfires.ink links"), out = [String(row().length)];
if (window.told) { row()[0].closest("button, label").click(); out.push(String(window.told), String(fullRow()[1].on)); fullRow()[1].set(true); out.push(String(window.told)); }
return out;`
	for before, want := range map[string][]string{app: {"1", "false", "false", "false,true"}, strings.Replace(app, "opens: true, ", "", 1): {"0"}, "": {"0"}} {
		var got []string
		if want[0] == "0" {
			before = strings.Replace(before, "window.told = [];", "", 1)
		}
		webPage(t, before, script, &got)
		if !slices.Equal(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

// TestWebAppUpdate checks the link to a newer build of the mobile app, last in
// the settings: once it is found, also with them open, and gone with the build.
func TestWebAppUpdate(t *testing.T) {
	const script = `
await boot(); await story(":: Start\n[chat Bob]\nBob: Hello.\n"); CSM.settings();
const last = () => [...document.querySelectorAll("#panel section:last-of-type button")].pop().textContent, wait = () => new Promise((r) => setTimeout(r, 30)), out = [last() === "Update app"];
window.at = "#new-build"; CSM.settings(); await wait(); out.push(last() === "Update app"); [...document.querySelectorAll("#panel section:last-of-type button")].pop().click(); out.push(location.hash, updateKey()[0][0]);
window.at = ""; CSM.settings(); await wait(); out.push(last() === "Update app", updateKey().length); return out;`
	var got []any
	webPage(t, `window.at = ""; window.STORY_APP = { ready: null, link: async () => "", linked() {}, story: async () => null, ahead() {}, opened() {}, full() {}, update: async () => window.at };`, script, &got)
	if want := []any{false, true, "#new-build", "Update app", false, 0.0}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// TestWebPickStory checks that the button for story files offers every kind
// of file the player reads beside a chat story.
func TestWebPickStory(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("web", "player.html"))
	if err != nil {
		t.Fatal(err)
	}
	_, accept, _ := strings.Cut(string(b), `id="pickFiles" accept="`)
	accept, _, _ = strings.Cut(accept, `"`)
	var media map[string][]string
	webParts(t, []string{"const CHAT_MEDIA = "}, `console.log(JSON.stringify(CHAT_MEDIA));`, &media)
	for _, kinds := range media {
		for _, k := range kinds {
			if !slices.Contains(strings.Split(accept, ","), "."+k) {
				t.Errorf(".%s is not offered", k)
			}
		}
	}
}

// TestWebDropped checks what is kept of a story's files dropped: its media
// whatever the case of their names and in folders of their own, each exact
// name first, and all of it once the files are changed on disk; and what an
// app says of a folder with no chat story, and that its pickers take any file.
func TestWebDropped(t *testing.T) {
	const script = `
const drop = (l) => l.map(([path, text]) => { const file = new File([text === undefined ? new Uint8Array([0x89, 80, 78, 71]) : text], baseName(path)); return { file, path, folder: true }; });
const list = drop([["gate/gate.twee", ":: Start\n[chat Alice]\nAlice: Hello.\n"], ["gate/Media/Gate.PNG"], ["gate/Media/photos/pond.png"], ["gate/Media/lamp.png", "\xff"], ["gate/media/lamp.png"], ["gate/Skin.css", "p {}"], ["gate/notes/barn.png"]]);
const files = await chatGather(list, () => {}); await startGame(files, true);
const out = [[...files.keys()].sort().join(), ["gate.png", "Gate.PNG", "photos/pond.png", "lamp.png", "barn.png", "skin.css"].filter(csMedia).join()];
const f = new File(["Alice"], "a.txt"), copy = await copyOf(f)(); out.push(copy instanceof File ? "the file" : await copy.text());
const had = document.querySelectorAll("#start input[accept]").length; await boot(); out.push(had + " " + document.querySelectorAll("#start input[accept]").length, $("#startMsg").textContent);
return out;`
	var got []string
	webPage(t, `window.STORY_APP = { ready: null, link: async () => "", linked() {}, story: async () => new File(["Bob's notes"], "notes.txt"), ahead() {}, opened() {} };`, script, &got)
	want := []string{"cst/gate.twee,cst/media/Gate.PNG,cst/media/lamp.png,cst/media/photos/pond.png,cst/media/skin.css", "gate.png,Gate.PNG,photos/pond.png,lamp.png,skin.css", "Alice", "2 0", "There is no chat story in this app's folder."}
	if !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}

// TestWebAppEnds checks what an app that holds one story tells the library of
// an ending: its own id and the number of choices, once, and again after an
// answer that it isn't published; and nothing under an id that the app
// builder didn't make.
func TestWebAppEnds(t *testing.T) {
	const script = `
let status = 404; const real = window.fetch, sent = [], ways = []; window.fetch = async (url, o) => { if (!String(url).endsWith("/api/ending")) return real(url, o); sent.push(url + " " + o.body); return new Response("{}", { status }); };
const end = async () => { for (let n = 0; n < 200 && !(CS.K && CS.T.choices && CS.K.n === CS.T.events.length); n++) await sleep(100); csAnswer(0); for (let n = 0; n < 200 && !CS.end; n++) await sleep(100); await sleep(300); ways.push(sent.splice(0).join()); };
await boot(); await end(); status = 200; csAgain(null); await end(); csAgain(null); await end();
window.STORY_APP.id = async () => "com.example.gate"; lsDel("told:story.gate.k1"); csAgain(null); await end();
return ways;`
	var got []string
	webPage(t, `window.STORY_APP = { ready: null, library: "https://library.test", id: async () => "story.gate.k1", link: async () => "", linked() {}, story: async () => new File([":: StoryTitle\nGate\n\n:: Start\n[chat Alice]\nAlice: Is it open?\n* [[Yes->End]]\n\n:: End\nAlice: Good.\n[ending The end]\n"], "gate.twee"), ahead() {}, opened() {} };`, script, &got)
	told := `https://library.test/api/ending {"app":"story.gate.k1","picks":1}`
	if want := []string{told, told, "", ""}; !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}

// TestWebUniList checks the chats a Unity game lists: a line of the story
// with nobody on it is none, while nothing is said there; and the preview of
// a picture of the player's own has their name, and a short colour tag goes.
func TestWebUniList(t *testing.T) {
	var got []string
	webPage(t, "", madeUni(t)+`
await garden(); const S = UC.S, k = "nobody", out = [];
S.talk[k] = {}; S.log[k] = [{ say: "Puzzle skipped.", v: "skip", at: 1 }]; out.push([Object.keys(S.log).filter((q) => !uniNobody(q)).includes(k), uniUnread(k)].join());
S.log[k].push({ say: "Hello.", at: 2 }); out.push([!uniNobody(k), uniUnread(k)].join());
UC.term = (t) => (t === "Scripted/SendMediaText" ? "{0} has sent something" : t); UC.P.s.n = "Bob"; out.push(uniShort({ me: 1, w: -1, m: 0, say: "" }), UC.P.clean("Ask <#ff8800>Alice</color> now")); return out;`, &got)
	if want := []string{"false,0", "true,2", "Bob has sent something", "Ask Alice now"}; !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}

// TestWebAppSettings: an app's settings whose buttons get their listeners from
// a class ButterKnife makes work, and where that class was not kept, the
// player's own menu opens instead.
func TestWebAppSettings(t *testing.T) {
	var got []string
	webPage(t, "", `
const list = (regs, ins, ...l) => ({ regs, ins, list: l.map((o, at) => ({ at, ...o })) }), call = (op, cls, name, proto, ...r) => ({ op, r, ref: { cls, name, proto } });
const V = "Landroid/view/View;", D = "La/Dlg;", B = "La/Dlg$$ViewBinder;", K = "Lbutterknife/ButterKnife;", F = "Lbutterknife/ButterKnife$Finder;", page = 0x7f040001, button = 0x7f0c0001;
const code = {
  "La/Act;": { ["h(" + V + ")V"]: list(3, 2, { op: 0x22, a: 0, ref: D }, call(0x6e, D, "show", "(Landroid/app/FragmentManager;Ljava/lang/String;)V", 0, 0, 0), { op: 0x0e }) },
  [D]: { "onCreateDialog(Landroid/os/Bundle;)Landroid/app/Dialog;": list(5, 2, { op: 0x22, a: 0, ref: "Landroid/app/Dialog;" }, { op: 0x14, a: 1, l: page }, call(0x6e, "Landroid/view/LayoutInflater;", "inflate", "(I)" + V, 2, 1), { op: 0x0c, a: 2 }, call(0x6e, "Landroid/app/Dialog;", "setContentView", "(" + V + ")V", 0, 2),
    call(0x6e, "Landroid/app/Dialog;", "getWindow", "()Landroid/view/Window;", 0), { op: 0x0c, a: 1 }, call(0x6e, "Landroid/view/Window;", "getDecorView", "()" + V, 1), { op: 0x0c, a: 1 }, call(0x71, K, "bind", "(Ljava/lang/Object;" + V + ")V", 3, 1), { op: 0x11, a: 0 }) },
};
const made = {
  [B]: { ["bind(" + F + D + "Ljava/lang/Object;)V"]: list(7, 4, { op: 0x14, a: 0, l: button }, call(0x6e, F, "findRequiredView", "(Ljava/lang/Object;ILjava/lang/String;)" + V, 4, 6, 0, 0), { op: 0x0c, a: 1 }, { op: 0x22, a: 2, ref: "La/Dlg$$ViewBinder$1;" }, call(0x6e, V, "setOnClickListener", "(Landroid/view/View$OnClickListener;)V", 1, 2), { op: 0x0e }) },
  "La/Dlg$$ViewBinder$1;": { ["onClick(" + V + ")V"]: list(3, 2, { op: 0x12, a: 0, l: 1 }, { op: 0x67, a: 0, ref: "La/Dlg;.pressed:Z" }, { op: 0x0e }) },
};
const shown = [], out = []; skdApply = (x) => shown.push(...x.fx.map((f) => f.show).filter(Boolean));
for (const c of [code, { ...code, ...made }]) {
  skdLoad(); SKD.set = { open: ["La/Act;", "h(" + V + ")V"], code: c, sup: {}, layouts: { [page]: { kids: [{ id: button }] } }, str: {}, raw: {}, col: {} }; SKD.act = { k: "obj", cls: "La/Act;", f: {} };
  out.push(skdOpen() ? "settings" : "menu");
}
const o = shown[0].root.lis[button]; skdRun((x) => skdExec(x, o.cls, "onClick(" + V + ")V", [o, null])); return [...out, SKD.statics["La/Dlg;.pressed:Z"] ? "pressed" : "nothing"];`, &got)
	if want := []string{"menu", "settings", "pressed"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// madeUni is the page's garden(), which opens a small Unity game of nodes in
// the player's own look, and come(), which lets its next message come,
// or answers.
func madeUni(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	apk, err := os.ReadFile(nodesAPK(t, dir))
	if err != nil {
		t.Fatal(err)
	}
	writeTree(t, dir, zipFiles(t, apk))
	var story json.RawMessage
	webUni(t, `
const fs = require("fs"), D = process.argv[2], blob = (p) => new Blob([fs.readFileSync(p)]);
(async () => {
  const b = await UNI.Build.open(new Map([["data.unity3d", blob(D + "/assets/bin/Data/data.unity3d")]]));
  const L = new IL2.Layouts(await IL2.Image.open(blob(D + "/lib/arm64-v8a/libil2cpp.so"), new Uint8Array(fs.readFileSync(D + "/assets/bin/Data/Managed/Metadata/global-metadata.dat")))), lay = (s) => L.script(s); for (const n of b.list()) await b.load(n);
  const set = NODES.tables(b, lay); console.log(JSON.stringify({ game: new NODES.Reader(b, lay).read(), texts: NODES.texts(set, NODES.languages(set)[0][1]) }));
})();`, &story, dir)
	return `
UNI.Build.open = async () => ({ list: () => [], at: () => null }); setupAssets = async () => {};
const made = ` + string(story) + `, blob = (o) => ({ blob: new Blob([JSON.stringify(o)]) });
const garden = () => startGame(new Map([["uni/data.unity3d", { blob: new Blob([]) }], ["uni/story.json", blob({ v: UNI_READ, pkg: "garden", scene: "", game: made.game, nodes: {}, lines: {} })], ["uni/lang/en.json", blob(made.texts)]]), true);
const come = () => { uniSkip(); uniTick(); const o = UC.P.offers()[0]; if (!o) return; if (o.kind === "type") { UC.P.take(o); UC.P.answer("Bob"); } else uniTake(o, "Yes"); uniLines(); uniKeep(); uniTick(); }, lines = () => Object.values(UC.S.log).reduce((n, l) => n + l.length, 0);
`
}

// TestWebTabs checks a game open in two tabs: the one opened last keeps its
// progress, and the other one, left or closed, leaves that alone and goes on
// from it once it is looked at again. One opened behind the tab being played
// takes nothing.
func TestWebTabs(t *testing.T) {
	const script = `
const chat = ":: StorySettings\nskip delays: on\n\n:: Start\n[chat Alice]\nAlice: One?\n[[Left|Two]]\n[[Right|Two]]\n\n:: Two\nAlice: Two?\n[[Left|Start]]\n[[Right|Start]]\n";
const twee = ":: Start\nOne?\n<<choice [[Left|Two]]>> | <<choice [[Right|Two]]>>\n\n:: Two\nTwo?\n<<choice [[Left|Start]]>> | <<choice [[Right|Start]]>>\n";
const kinds = {
  chat: { open: () => story(chat), on: async () => { csAnswer(0); await sleep(9000); }, at: () => CS.K.path.length, key: () => "play:" + CS.id },
  twee: { open: () => startGame(new Map([["storydata_en.txt", { blob: new Blob([twee]) }]]), true), on: async () => { await sleep(60000); refresh(); dock.querySelector("button").click(); }, at: () => E.getSequence().length, key: saveKey },
  unity: { open: garden, on: async () => { for (let i = 0; i < 4; i++) come(); }, at: lines },
};
const show = (hidden) => { Object.defineProperty(document, "hidden", { value: hidden, configurable: true }); document.dispatchEvent(new Event("visibilitychange")); }, out = {};
for (const [k, { open, on, at, key }] of Object.entries(kinds)) {
  const get = async () => (key ? lsGet(key()) : JSON.stringify(await kvGet(UC.key))), put = (x) => (key ? lsSet(key(), x) : kvSet(UC.key, JSON.parse(x))), keep = () => { if (UC.on) uniKeep(true); if (E) persist(); };
  await open(); await on(); keep(); const old = await get(), first = at(); await on(); await on(); keep(); const newer = await get(), last = at();
  await put(old); if (UC.on) UC.on = false; if (CS.on) CS.on = false; await open(); const again = at(); // (this tab, at the older place)
  lsSet("tab:" + G.gameId, "another"); await put(newer); show(true); keep(); window.dispatchEvent(new Event("pagehide")); await sleep(9000); const kept = (await get()) === newer;
  show(false); await sleep(1000); while (loading) await sleep(1000); const seen = at(); await on(); keep(); await sleep(1000);
  out[k] = [first < last ? "" : "no play", again < last ? "" : "not older", kept ? "kept" : "overwritten", seen >= last ? "newer" : "older", (await get()) !== newer ? "goes on" : "not stored"].join(" ").trim();
}
document.hasFocus = () => true; const other = (oldValue) => { lsSet("tab:" + G.gameId, "another"); window.dispatchEvent(new StorageEvent("storage", { key: LS + "tab:" + G.gameId, oldValue, newValue: "another" })); return tabKeeps(); };
out.behind = other(null) + " " + other(TAB); // (opened behind this tab; taken back by the other)
return out;`
	var got map[string]string
	webPage(t, "", madeUni(t)+script, &got)
	for _, k := range []string{"chat", "twee", "unity"} {
		if want := "kept newer goes on"; got[k] != want {
			t.Errorf("%s: %q, want %q", k, got[k], want)
		}
	}
	if want := "true false"; got["behind"] != want {
		t.Errorf("the tab being played keeps its progress: %q, want %q", got["behind"], want)
	}
}

// TestWebUniReload checks that a Unity game's last answer survives a reload,
// even with the database write dropped while closing, and that the spare copy
// is deleted once the database confirms.
func TestWebUniReload(t *testing.T) {
	for _, drop := range []string{"", "IDBObjectStore.prototype.put = function () { this.transaction.abort(); };"} {
		script := `
if (sessionStorage.said) { await garden(); const n = lines(); uniKeep(true); const spare = () => Object.keys(localStorage).filter((k) => /late:/.test(k)).length; for (let k = 0; k < 100 && (!k || spare()); k++) await sleep(5000); return [n, +sessionStorage.said, spare()]; }
await garden(); UC.S.long = Array(3e5).fill("Alice"); window.setTimeout = () => 0; // (no delayed save)
for (const _ of [1, 2, 3]) come(); sessionStorage.said = lines(); ` + drop + ` location.reload(); await new Promise(() => {});`
		var got []int
		webPage(t, "", madeUni(t)+script, &got)
		if len(got) != 3 || got[0] < got[1] || got[1] == 0 || got[2] != 0 {
			t.Errorf("dropping %q: lines after, lines before, spare copies: %v", drop, got)
		}
	}
}

// TestWebLateCopy checks that a game's files survive packing into
// localStorage unchanged.
func TestWebLateCopy(t *testing.T) {
	var got []string
	webPage(t, "", `
const big = Uint8Array.from({ length: 70000 }, (_, at) => at * 7), fs = [["save", big], ["none", new Uint8Array(0)]];
lsSet("late:net:x", latePack(fs)); const back = new Map(await kvKept("net:x"));
return [String(back.get("save") instanceof Uint8Array && back.get("save").join() === big.join()), String(back.get("none").length), String(await kvKept("net:y"))];`, &got)
	if want := []string{"true", "0", "undefined"}; !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}

// TestWebUniUpdated checks that a play kept of another version of a Unity
// game asks whether to start again: that it goes on, or starts again, as
// told; that one the game can't go on from offers it too, and stays kept if
// refused; and that the same version, or a play kept before this was, asks
// nothing.
func TestWebUniUpdated(t *testing.T) {
	const script = `
await garden(); for (let i = 0; i < 4; i++) come(); uniKeep(true); await sleep(1000);
const kept = JSON.stringify(await kvGet(UC.key)), key = UC.key, n = lines(), g = JSON.stringify(made.game), out = [];
const open = async (label, play, change, press) => {
  await kvSet(key, JSON.parse(play)); UC.on = false; made.game = JSON.parse(g); change(made.game.episodes[0].nodes); let asked = 0, err = "";
  const said = garden().catch((e) => { err = " failed"; }); let over = false; said.then(() => { over = true; });
  while (!over) { await sleep(50); if (!$("#modalWrap").hidden) { $("#modalBtns").children[press[asked++]].click(); } }
  await sleep(1000); out.push(label + ": " + asked + " asked, " + (err || !UC.on ? "stopped" : lines() >= n ? "goes on" : "starts") + (UC.on ? "" : JSON.stringify(await kvGet(key)) === play ? ", as kept" : ", changed"));
};
const none = () => {}, other = (l) => { l[l.length - 1].term += "2"; }, cut = (l) => { l.length = 2; l[1].links = []; }, bare = JSON.stringify({ ...JSON.parse(kept), print: undefined });
await open("same", kept, none, []); await open("no print", bare, other, []); await open("on", kept, other, [0]); await open("again", kept, other, [1]);
await open("cut, again", kept, cut, [0, 1]); await open("cut, no", kept, cut, [0, 0]); await open("cut, no print", bare, cut, [1]);
return out;`
	var got []string
	webPage(t, "", madeUni(t)+script, &got)
	want := []string{"same: 0 asked, goes on", "no print: 0 asked, goes on", "on: 1 asked, goes on", "again: 1 asked, starts",
		"cut, again: 2 asked, starts", "cut, no: 2 asked, stopped, as kept", "cut, no print: 1 asked, starts"}
	if !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}

// TestWebUniMenu checks the menu's row that skips a wait, also where the
// message came while the menu was open, and that a Unity game says, once,
// that its progress can't be stored.
func TestWebUniMenu(t *testing.T) {
	const script = `
await garden(); const put = IDBObjectStore.prototype.put, out = []; IDBObjectStore.prototype.put = function (...a) { put.apply(this, a); this.transaction.abort(); };
for (let i = 0; i < 3; i++) { come(); uniKeep(true); await sleep(1500); } out.push([...document.querySelectorAll(".toast")].filter((e) => /would not store/.test(e.textContent)).length + " warned");
UC.plain = null; uniTick = () => {}; let due = uniNow() + 6e6; UC.P.next = () => due && { due };
for (const after of [due, null]) { due = uniNow() + 6e6; uniMenu(); if (!after) due = null; $("#sheet button").click(); out.push(($("#menu").hidden ? "closed" : "open") + (due && due > uniNow() + 1e5 ? ", waits" : "")); $("#menu").hidden = true; }
return out;`
	var got []string
	webPage(t, "", madeUni(t)+script, &got)
	if want := []string{"1 warned", "closed", "closed"}; !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}

// TestWebSceneRests checks that a scene engine's game stands still behind the
// start screen.
func TestWebSceneRests(t *testing.T) {
	const script = `
SC.on = true; const out = []; for (const hidden of [true, false, true]) { $("#start").hidden = hidden; for (const at of [1000, 1100, 1200]) scnFrame(at + out.length * 1000); out.push(Math.round(SC.clock)); }
return out;`
	var got []int
	webPage(t, "", script, &got)
	if want := []int{200, 200, 400}; !slices.Equal(got, want) {
		t.Errorf("the clock went to %v, want %v", got, want)
	}
}

// TestWebPanel makes choices as a reader does: the panel under the story
// stays as tall as it was, empty, until the next question, and the story
// above it doesn't move; in a chat story and in one with no chat. The
// chats' title has no picture of the theme, which the theme's setting has.
func TestWebPanel(t *testing.T) {
	const script = `
const gate = (chat, who) => ":: StoryTitle\nThe gate\n\n:: Start\n" + chat + who + "Shut it?\n[[Yes|Shut]]\n[[No|Shut]]\n[[Perhaps|Shut]]\n\n:: Shut\n" + who + "The gate shuts.\n[[delay 70s|Later]]\n\n:: Later\n" + who + "And the lock?\n[[Turn the key|Lock]]\n[[Walk off|Lock]]\n\n:: Lock\n" + who + "Done.\n";
const until = async (f) => { for (let n = 0; n < 400; n++) { const x = f(); if (x) return x; await sleep(500); } throw new Error("waited: " + f); }, out = [];
const go = async (box, log, picks) => {
  const see = () => { const r = box.getBoundingClientRect(); return [Math.round(r.height), Math.round(r.top), log.clientHeight]; };
  await until(() => picks().length === 3); const was = see(); picks()[0].click();
  await until(() => !picks().length); const empty = see(); await sleep(5000); const later = see(), still = !picks().length;
  await until(() => picks().length === 2); const next = see(); picks()[0].click(); await until(() => /Done/.test(log.textContent)); await sleep(9000);
  out.push([was[0] > 80, String(empty) === String(was), still && String(later) === String(was), next[0] < was[0], box.style.minHeight === ""]);
};
await story(gate("[chat Alice]\n", "Alice: ").replace("[[delay 70s|Later]]", "[wait 70s]\n[[Later]]").replace("Done.\n", "Done.\n[ending Shut]\n") + "\n:: StorySettings\nlock skin: off\n"); CHATLOOK.go("Alice");
await go($("#csTray"), $("#csLog"), () => $("#csTray").querySelectorAll("[data-pick]"));
const logos = document.querySelectorAll("#cs .kdoo").length; CSM.settings(); [...document.querySelectorAll("#panel button")].find((b) => b.textContent.trim().startsWith("Theme")).click();
out.push([logos === 0, document.querySelectorAll("#panel .kdoo").length > 9]); PANEL.close(); chatStop();
await startGame(new Map([["storydata_en.txt", { blob: new Blob([gate("", "")]) }]]), true);
await go($("#dock"), $("#scroll"), () => $("#dock").querySelectorAll(".choice"));
return out;
`
	var got [][]bool
	webPage(t, "", script, &got)
	if want := [][]bool{{true, true, true, true, true}, {true, true}, {true, true, true, true, true}}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// TestWebPanelLetsGo: the panel kept under a story leaves it its part of a
// screen turned meanwhile, and the one under a chat is let go once the next
// question comes in another chat, or a Unity game has nothing left to tell.
func TestWebPanelLetsGo(t *testing.T) {
	const script = `
const until = async (f) => { for (let n = 0; n < 400; n++) { const x = f(); if (x) return x; await sleep(500); } throw new Error("waited: " + f); }, out = [], tray = $("#csTray"), high = (e) => e.getBoundingClientRect().height;
await story(":: Start\n[chat Alice]\nAlice: Shut it?\n[[Yes|Bob]]\n[[No|Bob]]\n[[Perhaps|Bob]]\n\n:: Bob\n[wait 70s]\n[chat Bob]\nBob: And the lock?\n[[Turn the key|End]]\n[[Walk off|End]]\n\n:: End\nBob: Done.\n"); CHATLOOK.go("Alice");
const picks = () => tray.querySelectorAll("[data-pick]"); await until(() => picks().length === 3); const was = high(tray); picks()[0].click();
await until(() => !picks().length); const wait = high(tray); await until(() => tray.querySelector("[data-open]")); out.push(wait === was, high(tray) < was / 2); chatStop();
await garden(); for (let n = 0; n < 60 && !tray.classList.contains("kkeep"); n++) {
  const a = UPM.asks[0]; if (!a) { uniSkip(); uniTick(); continue; }
  if (CHATLOOK.at !== a.chat) CHATLOOK.go(a.chat); if (picks().length) picks()[0].click(); else UPM.answer(null, "Bob");
}
out.push(high(tray) > 40, /^[0-9]{2}:[0-9]{2}$/.test(($("#csMsgs .km time") || {}).textContent)); UC.P.next = () => null; uniDraw(); out.push(!tray.classList.contains("kkeep"), high(tray) < 40); UC.on = false; CHATLOOK.stop();
const oiled = Array.from({ length: 7 }, (_, i) => "[[" + "Oil hinge " + i + ", then bolt, latch, chain, rivet and padlock" + "|Shut]]").join("\n"), hinges = ":: Start\nAlice frowns.\n" + oiled + "\n\n:: Shut\nSqueak!\n[[delay 70s|Later]]\n\n:: Later\nSilence.\n";
await startGame(new Map([["storydata_en.txt", { blob: new Blob([hinges]) }]]), true);
const dock = $("#dock"); await until(() => dock.querySelectorAll(".choice").length === 7); const all = high(dock); dock.querySelector(".choice").click(); await until(() => dock.classList.contains("keep") && !dock.firstChild);
$("#app").style.cssText = "bottom:auto;height:390px"; out.push(all > 300, high(dock) < 0.63 * 390);
return out;
`
	var got []bool
	webPage(t, "", madeUni(t)+script, &got)
	if len(got) != 8 || slices.Contains(got, false) {
		t.Errorf("got %v, want all true", got)
	}
}

// TestWebPrefsShared: what another tab sets is taken over, and not undone
// by the next setting saved here.
func TestWebPrefsShared(t *testing.T) {
	const script = `
prefs.night = "on"; savePrefs(); const f = document.createElement("iframe"); document.body.append(f);
f.contentWindow.localStorage.setItem(LS + "prefs", JSON.stringify({ music: false, look: { gate: "walnut" } })); await sleep(9000);
prefs.sound = false; savePrefs(); return JSON.parse(lsGet("prefs"));`
	var got map[string]any
	webPage(t, "", script, &got)
	if want := map[string]any{"music": false, "sound": false, "lang": map[string]any{}, "look": map[string]any{"gate": "walnut"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// TestWebLoneSaved: a play saved when a link alone was followed with no tap
// keeps its answers, with that link tapped for the reader, also in a story
// edited since; one saved after that, with or without the mark of it, has
// its own taps, and a link reworded since is found by its place.
func TestWebLoneSaved(t *testing.T) {
	const script = `
const text = ":: StorySettings\nskip delays: on\n\n:: Start\n[chat Alice]\nAlice: Hello.\n[wait 1s]\n[[Go on|Two]]\n\n:: Two\nAlice: Which way?\n[wait 1s]\n[[Left|Shed]]\n[[Right|Pond]]\n\n:: Shed\nAlice: The shed.\n[[Knock|End]]\n[[Look in|Pond]]\n\n:: Pond\nAlice: The pond.\n\n:: End\nAlice: Nobody.\n", out = {};
await story(text); let fresh = kept();
const open = async (name, path, more, now = text) => {
  CS.on = false; const K = { ...fresh, path, n: 9, own: {}, ...more }; if (!K.lone) delete K.lone; lsSet("play:" + CS.id, JSON.stringify(K)); await story(now);
  out[name] = said().join(" ") + (Object.keys(CS.K.own).length ? " " + JSON.stringify(CS.K.own) : "") + (CS.K.lone ? "" : " unmarked");
};
const old = [{ g: 2 }, { c: 0, t: "Left" }, { c: 1, t: "Look in" }], since = [{ g: 1 }, { c: 0, t: "Go on" }, { g: 1 }, { c: 1, t: "Right" }];
await open("old", old, { lone: 0, own: { 1: "Peek in" } }); await open("old, edited", old, { lone: 0 }, text.replace("Hello.", "Hello!"));
await open("since", since, { lone: 0, own: { 1: "To the right" } }); await open("marked", since, {});
await open("reworded", since, {}, text.replace("Go on", "Onward")); await open("reworded, unmarked", since, { lone: 0 }, text.replace("Go on", "Onward"));
await open("answer reworded", old, { lone: 0 }, text.replace("Look in", "Peep in"));
await open("read, list", old, { lone: 0, open: null, read: { Alice: 5 } }); out["read, list"] = String(CS.K.read.Alice);
await story(text.replace("[[Go on|Two]]", "[[Two]]")); fresh = kept(); await open("none alone", [{ g: 2 }, { c: 0, t: "Lefts" }], { lone: 0 }, text.replace("[[Go on|Two]]", "[[Two]]"));
return out;`
	var got map[string]string
	webPage(t, "", script, &got)
	want := map[string]string{
		"old":                `Hello. Me: Go on Which way? Me: Left The shed. Me: Peek in The pond. {"2":"Peek in"}`,
		"old, edited":        "Hello! Me: Go on Which way? Me: Left The shed. Me: Look in The pond.",
		"since":              `Hello. Me: Go on Which way? Me: To the right The pond. {"1":"To the right"}`,
		"marked":             "Hello. Me: Go on Which way? Me: Right The pond.",
		"reworded":           "Hello. Me: Onward Which way? Me: Right The pond.",
		"answer reworded":    "Hello. Me: Go on Which way? Me: Left The shed. Me: Peep in The pond.",
		"read, list":         "6",
		"none alone":         "Hello. Which way? Me: Left The shed.",
		"reworded, unmarked": "Hello. Me: Onward Which way? Me: Right The pond.",
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s: %q, want %q", k, got[k], w)
		}
	}
}

// testLink is what a tester link has after ?test=, in the tests.
const testLink = "abcdefghjkmnpqrstuvwxyz234"

// Test mode, on by a tester link: a message tapped takes a note, which stays
// with its message when the story is opened once more, and goes to the library;
// later when there is no connection, and no more once the link was turned off.
func TestWebNotes(t *testing.T) {
	const script = `
G.only = true; G.place = "gate"; const out = [], sent = [], all = (q) => [...document.querySelectorAll(q)], real = fetch; let answer = 200;
window.fetch = async (u, o) => { if (u !== "/api/jot") return real(u, o); const d = JSON.parse(o.body); if (answer) sent.push(d); if (!answer) throw new TypeError("offline"); return { status: answer }; };
await story(":: StoryTitle\nThe gate\n\n:: StoryData\n{\"format\":\"campfire\"}\n\n:: Start\n<<set $lamps to 2>>\n[chat Alice]\nAlice: Bring $lamps lamps.\n[[Right|Open]]\n\n:: Open\n<<set $lamps to 3>>\n[Alice is asleep]\nAlice: Good **night**.\n[ending Dark]\n");
const tap = (t) => { all("#csMsgs [id^=csm]").find((e) => e.textContent.includes(t)).click(); return document.querySelector("#csNote"); }, write = (t, n) => { tap(t).value = n; document.querySelector("[data-jot='1']").click(); }, until = async (f) => { for (let n = 0; !f(); n++) { if (n > 400) throw new Error("waited for " + f); await sleep(100); } };
const enter = () => { if (CHATLOOK.at == null) document.querySelector("#csRows [data-open]").click(); }, notes = () => sent.filter((d) => d.jot), last = () => { const { jot } = notes().at(-1); return [jot.note || "gone", jot.passage, jot.who, jot.kind, jot.text, JSON.stringify(jot.variables)].join("; "); }, waits = () => csNotesOf(CS.tester).filter((n) => n.wait).length;
enter(); csTester("no link"); out.push(!!tap("Bring"), CS.testing); const asked = () => all("#modalBtns button").find((b) => b.textContent === "OK");
const on = csTester("` + testLink + `"); await until(asked); asked().click(); await on; await until(() => sent.length); out.push(CS.testing, sent[0].test === CS.tester && sent[0].story === "gate" && !sent[0].jot);
write("Bring 2", "Why?"); await until(() => notes().length === 1 && !waits()); out.push(last()); write("Bring 2", "Why two?"); await until(() => notes().length === 2 && !waits()); out.push(notes()[0].jot.id === notes()[1].jot.id);
answer = 0; document.querySelector("#csTray [data-pick]").click(); await until(() => all("#csMsgs [id^=csm]").some((e) => e.textContent.includes("night"))); await sleep(500); write("Right", "Too short"); write("asleep", "Already?"); write("night", "x"); tap("night"); document.querySelector("[data-jot='0']").click(); await sleep(500); out.push(all("[data-noted]").length, waits(), notes().length);
await startChat(CS.files, true); await sleep(500); enter(); out.push(all("[data-noted]").length, CS.testing); answer = 200; await until(() => !waits()); out.push(notes().slice(2).map((d) => d.jot.note || "gone").join(), csNotesOf(CS.tester).length);
await csTester(CS.tester); answer = 410; write("asleep", "Late"); await until(() => !CS.testing); out.push(all("[data-noted]").length, document.querySelector("#csSheet").open, !!tap("night") && document.querySelector("#csSheet").open); return out;`
	var got []any
	webPage(t, "", script, &got)
	if want := []any{false, false, true, true, "Why?; Start; Alice; say; Bring 2 lamps.; {\"lamps\":\"2\"}", true, 3.0, 3.0, 2.0, 3.0, true, "Too short,Already?,gone", 3.0, 0.0, false, false}; !reflect.DeepEqual(got, want) {
		t.Errorf("\n got %v\nwant %v", got, want)
	}
}

// A note is kept however its sheet closes, unless it is removed; it is of
// its passage as written, also after a pause, with the variables of its line;
// and one opened from the list is undone by back like any other screen.
func TestWebNotesKept(t *testing.T) {
	const script = `
await story(":: StoryTitle\nThe lamps\n\n:: StoryData\n{\"format\":\"campfire\"}\n\n:: Start\n<<set $lamps to 2>>\n[chat Alice]\nAlice: Bring $lamps lamps. <<set $lamps to 3>>\n[picture gate.png]\n[[delay 1s]]\nAlice: Hurry $lamps.\n<<set $lamps to 9>>\nAlice: Go.\n[[Right]]\n[[Wrong]]\n\n:: Right\n[ending A]\n\n:: Wrong\n[ending B]\n");
const out = [], all = (q) => [...document.querySelectorAll(q)], $s = document.querySelector("#csSheet"), box = () => document.querySelector("#csNote"), row = (l) => all("#panel button").find((b) => b.textContent.startsWith(l)).click();
if (CHATLOOK.at == null) document.querySelector("#csRows [data-open]").click(); lsSet("tester:` + testLink + `", "1"); window.fetch = ((real) => (u, o) => (u === "/api/jot" ? Promise.reject(new TypeError("offline")) : real(u, o)))(fetch); csTester("` + testLink + `"); await sleep(9000);
for (let n = 0; n < 200 && !document.querySelector("#csTray [data-pick]"); n++) await sleep(100);
const tap = (t) => { all("#csMsgs [id^=csm]").find((e) => e.textContent.includes(t)).click(); }, has = () => CS.jots.map((n) => n.note).join(), nap = () => sleep(9000);
const at = (type, e, x, y) => e.dispatchEvent(new (type === "click" ? MouseEvent : PointerEvent)(type, { bubbles: true, clientX: x, clientY: y }));
tap("Hurry"); box().value = "one"; const r = $s.getBoundingClientRect(), inside = [r.left + 5, r.top + 5], over = [r.left + 5, r.top - 20];
at("pointerdown", $s, ...inside); at("click", $s, ...inside); out.push($s.open); at("pointerdown", box(), ...inside); at("click", $s, ...over); out.push($s.open);
at("pointerdown", $s, ...over); at("click", $s, ...over); await nap(); out.push($s.open, has());
tap("Hurry"); box().value = "two"; $s.querySelector("[data-close]").click(); await nap(); out.push(has());
tap("Hurry"); box().value = ""; history.back(); await nap(); out.push($s.open, has());
tap("Bring"); box().value = "three"; CHATLOOK.stop(); out.push(has()); CHATLOOK.start(CSM, "Alice"); await nap();
out.push(CS.jots.map((n) => n.passage + n.variables.lamps).join());
CSM.settings(); row("Notes"); await nap(); row("two"); box().value = "four"; history.back(); await nap(); out.push($s.open, PANEL.on, document.querySelector("#panel main button").textContent.startsWith("four"));
history.back(); await nap(); history.back(); await nap(); out.push(PANEL.on, CHATLOOK.at);
const kept = Storage.prototype.setItem; Storage.prototype.setItem = () => { throw new Error("full"); }; tap("Go."); box().value = "five"; $s.querySelector("[data-close]").click(); await nap(); Storage.prototype.setItem = kept; out.push(has());
tap("Hurry"); $s.querySelector("[data-jot='0']").click(); await nap(); out.push(has()); const c = document.createElement("canvas"); c.width = c.height = 4; CS.media.set("gate.png", { kind: "picture", blob: await new Promise((go) => c.toBlob(go)), url: null });
csNoteOpen({ passage: "Start", kind: "picture", who: "Alice", text: "", file: "gate.png", variables: {} }); $s.querySelector("[data-see]").click(); out.push(document.querySelector("#csView").open); return out;`
	var got []any
	webPage(t, "", script, &got)
	if want := []any{true, true, false, "one", "two", false, "two", "two,three", "Start3,Start2", false, true, true, false, "Alice", "four,three,five", "three,five", true}; !reflect.DeepEqual(got, want) {
		t.Errorf("\n got %v\nwant %v", got, want)
	}
}

// The story inside a page (the editor's Export web page) is read in parts,
// and comes out as it went in.
func TestWebOwnPage(t *testing.T) {
	const script = `
const out = [], z = document.body.appendChild(Object.assign(document.createElement("script"), { type: "text/plain", id: "ownStory" })), raw = new Uint8Array(3000000).map((_, k) => k * 7);
let s = ""; for (let at = 0; at < raw.length; at += 3e4) s += btoa(String.fromCharCode(...raw.subarray(at, at + 3e4))); z.textContent = "\n" + s + "\n";
const back = new Uint8Array(await unpackOwn(z).arrayBuffer()); out.push(back.length === raw.length && back.every((x, k) => x === raw[k])); return out;`
	var got []any
	webPage(t, "", script, &got)
	if want := []any{true}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// TestWebPlayBefore: a play saved when stories had a clock and kept
// variables is found again by its texts: a step that a day took is not
// missed, and no other choice is made.
func TestWebPlayBefore(t *testing.T) {
	const script = `

const out = [], again = async (text, back) => { await story(text); const K = kept(); chatStop(); CS.on = false; lsSet("play:" + CS.id, JSON.stringify(Object.assign(K, { lone: 1, n: 0, at: Date.now() }, back))); await story(text); out.push(said().join(" | "), kept().lone); };
await again(":: Start\n[chat Alice]\nAlice: One.\n[day Day 2]\nAlice: Two.\n[wait 80h]\nAlice: Three.\n[[Yes|Next]]\n\n:: Next\nAlice: Four.\n[wait 80h]\nAlice: Five.\n", { path: [{ g: 2 }, { c: 0, t: "Yes" }] });
await again(":: Start\n[set nights to 1]\n[chat Alice]\nAlice: Who?\n[[Bob|Two]]\n[if nights > 1]\n[[Nobody|Two]]\n[end]\n[[Me|Two]]\n\n:: Two\nAlice: Oh.\n[[Yes|Start]]\n", { start: { nights: 2 }, path: [{ c: 1, t: "Nobody" }] });
return out;`
	var got []any
	webPage(t, "", script, &got)
	if want := []any{"One. | day Day 2 | Two. | Three. | Me: Yes | Four.", 2.0, "Who?", 2.0}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// TestWebChatOnline checks the top bar of a private chat: online, typing too,
// and the person's own status only while the story waits.
func TestWebChatOnline(t *testing.T) {
	var got []string
	webPage(t, "", `
const seen = [], see = () => { const s = $("#csWho small"), u = s && s.querySelector("u"); if (!u) return; const x = (u.className || "online") + ": " + s.innerText.trim(); if (seen.at(-0x01) !== x) seen.push(x); };
const draw = CHATLOOK.draw; CHATLOOK.draw = (...a) => { const r = draw.apply(CHATLOOK, a); see(); return r; };
chatStop(); prefs.lang = {};
await startChat(new Map([["cst/gate.twee", { blob: new Blob([":: Start\n[chat Alice]\nAlice: Hello.\n[Alice is offline]\nAlice: Or so it says.\n[Alice is away]\n[wait 2m]\nAlice: Home again.\n[Alice is asleep 1m]\nAlice: Morning.\n[Alice is away]\n[[Wave->End]]\n\n:: End\n[ending Done]\n"]) }]]), true);
CHATLOOK.go("Alice"); see();
for (let i = 0; i < 90 && !(CS.T.choices && CS.K.n === CS.T.events.length); i++) { await sleep(5000); see(); }
await sleep(3000); see(); csAnswer(0); for (let i = 0; i < 90 && !CS.end; i++) await sleep(5000); see();
return [...seen.filter((x, n) => x !== "online: online" || n === seen.length - 1), // (between two lines it is seen or not)
   CS.end ? "ended" : "going"];
`, &got)
	want := []string{"online: typing", "away: away", "online: typing", "off: asleep", "online: typing", "online: online", "ended"}
	if !slices.Equal(got, want) {
		t.Errorf("the top bar showed\n%q, want\n%q", got, want)
	}
}
