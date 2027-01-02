package main

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"
)

// ownPlayer is the web player without its parts for commercial games, as
// scripts/storyonly.js cuts it.
func ownPlayer(t *testing.T) []byte {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no Node")
	}
	b, err := exec.Command(node, "scripts/storyonly.js", "web/player.html").Output()
	if err != nil {
		if e, ok := err.(*exec.ExitError); ok {
			t.Fatalf("%v: %s", err, e.Stderr)
		}
		t.Fatal(err)
	}
	return b
}

// TestStoryOnlyLeavesNoReader checks that the cut page has no reader of a
// game's package, and nothing in its words about one.
func TestStoryOnlyLeavesNoReader(t *testing.T) {
	page := string(ownPlayer(t))
	page = regexp.MustCompile(`"d09G[A-Za-z0-9+/=]+"`).ReplaceAllString(page, `""`) // (the fonts)
	page = strings.Replace(page, "/nightly-android/campfire-engine.apk", "", 1)     // (where the Android app is)
	for _, re := range []string{
		`(?i)\bapks?\b`, `(?i)\bipa\b`, `\.obb\b`, `(?i)android package`, `iPhone`, `Unity`, `MonoGame`, `engine\.js`, `AndroidManifest`, `Info\.plist`,
		`classes\\?d?\*?\\?\.dex`, `(?i)il2cpp`, `libassemblies`, `global-metadata`, `resources\.arsc`, `waypoints_XX`, `(?i)game's package`, `runClassicScript`, `unLZ4`, `dvmRun`, `parseNge`, `STORY-ONLY`, `\bGAMES\b`,
		`body\.(skin|scn)`,
	} {
		if m := regexp.MustCompile(`.{0,60}(?:` + re + `).{0,60}`).FindString(page); m != "" {
			t.Errorf("the cut page still has %s: %q", re, m)
		}
	}
	whole, err := os.ReadFile("web/player.html")
	if err != nil {
		t.Fatal(err)
	}
	if len(page) > len(whole)/2 {
		t.Errorf("the cut page is %d bytes of %d", len(page), len(whole))
	}
}

// TestStoryOnlyMarks checks that a mark without its pair, and a use of what
// was cut, stop the cut.
func TestStoryOnlyMarks(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no Node")
	}
	const open, end = "/* [GAMES */", "/* GAMES] */"
	for _, x := range [][2]string{
		{"a", "is it cut already"},
		{open + "\na", "line 1: a part that does not end"},
		{"a\n" + end, "line 2: the end of a part"},
		{open + "\n" + open + "\n" + end, "line 2: a part begins inside"},
		{"/* [GAMES*/\na\n" + end, "line 1: a mark that is not"},
		{open + "\nconst lamp = [1, gate], pond = 2;\n" + end + "\nlight(pond);", "what was cut: pond"},
		{"lamp(); // GAMES\n" + open + "\nfunction lamp() {}\n" + end + "\n// the lamp\nx.lamp = 'lamp';", ""},
	} {
		f := filepath.Join(t.TempDir(), "p.html")
		if err := os.WriteFile(f, []byte(x[0]), 0o600); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command(node, "scripts/storyonly.js", f).CombinedOutput()
		if (err == nil) != (x[1] == "") || !strings.Contains(string(out), x[1]) {
			t.Errorf("%q: %v, %s; want %q", x[0], err, out, x[1])
		}
	}
}

// TestStrip checks that scripts/strip.js takes out comments and indentation,
// and nothing that only looks like one.
func TestStrip(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no Node")
	}
	for _, x := range [][2]string{
		{"<script>\n  // a\n  let a = 1; // b\n\n  /* c\n  d */ a++;\n</script>", "<script>\nlet a = 1;\na++;\n</script>"},
		{"<script>let a = 'x // y', b = \"/* z */\"; // c</script>", "<script>let a = 'x // y', b = \"/* z */\"; </script>"},
		{"<script>let a = `\n  <!-- b -->\n  // ${ [1] /* c */ .map((x) => `\n    ${x}`) } /* d */\n`;</script>", "<script>let a = `\n  <!-- b -->\n  // ${ [1]  .map((x) => `\n    ${x}`) } /* d */\n`;</script>"},
		{"<script>let a = 4, g = 2, b = a / 2 / g; // c\nif (a) /[/*]\\/'/.test(b); // d\n</script>", "<script>let a = 4, g = 2, b = a / 2 / g;\nif (a) /[/*]\\/'/.test(b);\n</script>"},
		{"<script>let a = [4], b = (a[0]) / 2, c = a[0] / 1. / 2, d = b++ / 2; // e\n</script>", "<script>let a = [4], b = (a[0]) / 2, c = a[0] / 1. / 2, d = b++ / 2;\n</script>"},
		{"<script>let a = 1, b = a+/* c */+a, c = () => { return/* d\n */1; };</script>", "<script>let a = 1, b = a+ +a, c = () => { return\n1; };</script>"},
		{"<style>\n  /* a */\n  b {content:\"/* c */\"} /* d */\n  e/* f */g {margin:0/* h */}\n  /* CS-BEGIN */\n</style>", "<style>\nb {content:\"/* c */\"}\ne g {margin:0}\n/* CS-BEGIN */\n</style>"},
		{"<p>\n  <!-- a -->\n  b // c</p>\n<script type=\"text/plain\" id=\"d\">\n  // e\n\n</script>", "<p>\nb // c</p>\n<script type=\"text/plain\" id=\"d\">\n  // e\n\n</script>"},
		{"<script>let a = 1; /* b</script>", "a comment that does not end"},
		{"<script>let a = (1;</script>", "that does not end"},
	} {
		f := filepath.Join(t.TempDir(), "p.html")
		if err := os.WriteFile(f, []byte(x[0]), 0o600); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command(node, "scripts/strip.js", f).CombinedOutput()
		if good := strings.HasPrefix(x[1], "<"); good != (err == nil) || good && string(out) != x[1] || !strings.Contains(string(out), x[1]) {
			t.Errorf("%q: %v\n got %q\nwant %q", x[0], err, out, x[1])
		}
	}
}

// TestStripPlayer checks that scripts/strip.js can read the whole player,
// games and all, as the app's build gives it: no other test does.
func TestStripPlayer(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no Node")
	}
	out, err := exec.Command(node, "scripts/strip.js", "web/player.html").Output()
	if err != nil {
		t.Fatalf("%v: %s", err, err.(*exec.ExitError).Stderr)
	}
	f := filepath.Join(t.TempDir(), "p.js")
	m := regexp.MustCompile(`(?s)\n<script>\n(.*?)</script>`).FindAllSubmatch(out, -1)
	if len(m) == 0 {
		t.Fatal("no script in the page")
	}
	for _, s := range m {
		if err := os.WriteFile(f, s[1], 0o600); err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command(node, "--check", f).CombinedOutput(); err != nil {
			t.Errorf("%v: %.400s", err, out)
		}
	}
}

// storyFolder is the files of a folder for the pages' script, by path, in base64.
func storyFolder(t *testing.T, dir string) string {
	t.Helper()
	files := map[string][]byte{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) == ".ink" {
			return err
		}
		rel, _ := filepath.Rel(filepath.Dir(dir), p)
		files[filepath.ToSlash(rel)], err = os.ReadFile(p)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	enc := map[string]string{}
	for n, b := range files {
		enc[n] = base64.StdEncoding.EncodeToString(b)
	}
	b, _ := json.Marshal(enc)
	return string(b)
}

const plainStory = `:: StoryTitle
The gate

:: Start
<<set $key to 0>>Alice: The gate is shut.
[[Look under the stone->Stone]]
[[Knock->Gate]]

:: Stone
<<set $key to 1>>A key lies there.
[[Try the gate->Gate]]

:: Gate
<<if $key is 1>>It opens.<<else>>Nobody comes.<<endif>>
[[Go home->Home]]

:: Home
Bob: You are back.
`

// TestStoryOnlyPlays drops the example stories on the whole player and on the
// cut one, and plays each to an end: the same lines, choices, media, looks and
// saves in both.
func TestStoryOnlyPlays(t *testing.T) {
	script := `
const folder = (o) => Object.entries(o).map(([path, b]) => ({ file: new File([Uint8Array.from(atob(b), (c) => c.charCodeAt(0))], baseName(path)), path, folder: true }));
const out = {};
Math.random = () => 0.4;
for (const [name, l] of [["twee", folder(` + storyFolder(t, "testdata/between-floors") + `)], ["ink", folder(` + storyFolder(t, "testdata/between-floors-ink") + `)], ["skin", folder(` + storyFolder(t, "testdata/field-notes") + `)]]) {
  prefs.lang = {}; const kept = ask; let done = false;
  const press = setInterval(() => { const b = !$("#modalWrap").hidden && $("#modalBtns").firstChild; if (b) b.click(); }, 50);
  await handleInput(l); clearInterval(press);
  if (!CS.on) { out[name] = [$("#startMsg").textContent]; continue; }
  CS.S.skip = true;
  for (let n = 0; n < 400 && CS.end === null; n++) { const a = CSM.asks[0]; if (a) csAnswer(0, a.input != null ? "Bob" : undefined); await sleep(a ? 2000 : 20000); }
  out[name] = [CS.end !== null, CS.chats.map((c) => c.title), said(), [...CS.media].map(([n, m]) => n + " " + m.kind).sort(), CS.skin.id, !!CS.skin.own, kept_()];
}
chatStop();
await handleInput([{ file: new File([` + "`" + strings.ReplaceAll(plainStory, "$", `\$`) + "`" + `], "gate.twee"), path: "gate.twee" }]);
const rows = () => [...chat.children].map((x) => x.textContent), pick = async () => { for (let i = 0; i < 60 && !dock.querySelector("button"); i++) await sleep(5000); const b = dock.querySelector("button"); if (b) b.click(); return !!b; };
out.plain = []; while (await pick() && out.plain.length < 9) { await sleep(3000); out.plain.push(rows()); }
for (let i = 0; i < 20; i++) await sleep(5000);
out.plain.push(rows(), $("#hdrTitle").textContent); openMenu(); out.plain.push($("#sheet").textContent);
closeMenu(); await doRestart(false); await sleep(5000); out.plain.push(rows());
showStart(""); await handleInput([{ file: new File(["x"], "lamp.apk"), path: "lamp.apk" }]); out.plain.push(!!$("#startMsg").textContent);
return out;`
	script = strings.ReplaceAll(script, "kept_()", `(JSON.parse(lsGet("play:" + CS.id)) || {}).path`)
	whole, err := os.ReadFile("web/player.html")
	if err != nil {
		t.Fatal(err)
	}
	var got, want map[string][]any
	webPageOf(t, whole, "", script, &want)
	webPageOf(t, ownPlayer(t), "", script, &got)
	for name, w := range want {
		if name != "plain" && w[0] != true {
			t.Fatalf("%s: the whole player gives %.300v", name, w)
		}
		if !reflect.DeepEqual(got[name], w) {
			t.Errorf("%s: the cut page gives %.900v\nwant %.900v", name, got[name], w)
		}
	}
	if len(want) != 4 || len(want["plain"]) < 6 {
		t.Errorf("what was played: %.900v", want["plain"])
	}
}

// TestStoryOnlyOneSkin checks that the page cut for a story that keeps to its
// skin has no other skin's rules, looks the same as the whole player, offers
// no other skin, and stays dark as the story says.
func TestStoryOnlyOneSkin(t *testing.T) {
	page := ownPlayer(t)
	cut := func(set string) []byte {
		t.Helper()
		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{"gate_en.twee": skinStory(set)})
		c := exec.Command("node", "scripts/storyonly.js", "web/player.html", dir)
		c.Env = append(os.Environ(), "KEEP_INK=1")
		b, err := c.Output()
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	if b := cut("skin: neon\nlock skin: off"); !bytes.Equal(b, page) {
		t.Error("a story whose readers can choose has its page cut")
	}
	cmd := exec.Command("node", "-e", `
const { oneSkin } = require("./site/oneskin.js"), page = require("fs").readFileSync(0, "utf8"), of = (s, a) => { const at = s.indexOf(a); return s.slice(at, s.indexOf("\n};", at)); };
const names = (s) => [...of(s, "\nconst LOOKS = {").matchAll(/\n(\w+): \{ name/g)].map((m) => m[1]), all = names(page), out = [];
for (const id of all) {
  const p = oneSkin(page, id), left = new Set([...p.matchAll(/#cs\.(\w+)/g)].map((m) => m[1]).filter((n) => all.includes(n)));
  if (names(p).join() !== (id === "default" ? id : "default," + id) || [...left].some((n) => n !== id) || (of(p, "\nconst DOODLES = {").match(/\n\w+:/g) || []).join().trim() !== (id === "default" ? "" : id + ":") || p.length > page.length * 0.85) out.push([id, names(p), [...left], p.length]);
}
try { oneSkin(page, "lamp"); out.push("a skin there is not"); } catch (e) { /* as it should */ }
console.log(JSON.stringify([all.length, out]));`)
	cmd.Stdin = bytes.NewReader(page)
	b, err := cmd.CombinedOutput()
	if err != nil || strings.TrimSpace(string(b)) != "[19,[]]" {
		t.Errorf("each skin alone: %v, %s", err, b)
	}
	const play = `
await handleInput([{ file: new File([STORY], "gate.twee"), path: "gate.twee" }]); if (!CS.on) return { error: $("#startMsg").textContent };
prefs.look = { [G.gameId]: "paper" }; CHATLOOK.dress(); const cs = $("#cs"), out = { looks: [] };
const look = () => out.looks.push([getComputedStyle(cs).colorScheme, [...document.querySelectorAll("#cs, #cs *")].map((e) => { const c = getComputedStyle(e), v = ["color", "background", "font", "border", "borderRadius", "boxShadow", "padding", "animation"].map((k) => c[k]); return e.tagName + "." + e.id + v.join(); }).join("\n")]);
await sleep(5000); look();
for (let n = 0; n < 40 && CS.end === null; n++) await sleep(20000); look();
CSM.settings(); await sleep(100); out.theme = [...document.querySelectorAll("dialog[open] button")].some((b) => /Theme/.test(b.textContent));
const m = [...document.styleSheets].flatMap((s) => [...s.cssRules]).filter((r) => r.media && /99999px|min-width: 0px/.test(r.media.mediaText)).length; out.led = m > 0;
return out;`
	type played struct {
		Error      string
		Looks      [][2]string
		Theme, Led bool
	}
	for _, id := range []string{"nightgarden", "riot"} {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			set := "skin: " + id + "\nmode: dark"
			story, _ := json.Marshal(skinStory(set))
			script := strings.Replace(play, "STORY", string(story), 1)
			var one, whole played
			webPageOf(t, cut(set), "", script, &one)
			webPageOf(t, page, "", script, &whole)
			if one.Error != "" || len(one.Looks) != 2 || one.Looks[0][0] != "dark" || one.Looks[1][0] != "dark" || one.Theme || !one.Led {
				t.Fatalf("%s: %s, %d looks, %.20q, the themes offered: %v, dark rules led: %v", id, one.Error, len(one.Looks), one.Looks, one.Theme, one.Led)
			}
			if !reflect.DeepEqual(one, whole) {
				for i := range one.Looks {
					a, b := strings.Split(one.Looks[i][1], "\n"), strings.Split(whole.Looks[i][1], "\n")
					for j := range a {
						if j < len(b) && a[j] != b[j] {
							t.Errorf("%s, look %d: %.400s\nwant %.400s", id, i, a[j], b[j])
							break
						}
					}
				}
				t.Errorf("%s: the cut page looks unlike the whole one", id)
			}
		})
	}
}

// TestStoryOnlyInk checks that the page made for one story has the player of
// ink and its licence only when the story is ink, and plays either.
func TestStoryOnlyInk(t *testing.T) {
	ink := `{"inkVersion":21,"root":[["^[chat Alice]","\n","^Alice: Hi from ink.","\n",["done",{"#n":"g-0"}],null],"done",null],"listDefs":{}}`
	for _, c := range []struct{ name, file, text, says string }{
		{"twee", "gate.twee", skinStory("skin: neon"), "Hi."},
		{"ink", "gate.json", ink, "Hi from ink."},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			writeFiles(t, dir, map[string]string{c.file: c.text, "notes.json": `{"note":"inkVersion"}`})
			page, err := exec.Command("node", "scripts/storyonly.js", "web/player.html", dir).Output()
			if err != nil {
				t.Fatal(err)
			}
			if has := bytes.Contains(page, []byte(`id="inklicence"`)); has != (c.name == "ink") || bytes.Contains(page, []byte("const INKPLAY = null;")) == has {
				t.Errorf("ink's licence is in the page: %v", has)
			}
			var got struct {
				Error, Said string
				Ink, Fonts  bool
			}
			story, _ := json.Marshal(c.text)
			webPageOf(t, page, "", strings.NewReplacer("STORY", string(story), "FILE", c.file).Replace(`
await handleInput([{ file: new File([STORY], "FILE"), path: "FILE" }]); if (!CS.on) return { error: $("#startMsg").textContent };
await sleep(20000); CHATLOOK.go("Alice"); await sleep(5000);
const names = THIRD_PARTY.filter((x) => document.getElementById(x.text) && (!x.font || CHAT_FONTS[x.font])).map((x) => x.name);
return { said: $("#csMsgs").textContent, ink: names.includes("ink"), fonts: names.includes("Figtree") && names.includes("Inter") && names.includes("Bricolage Grotesque") };`), &got)
			if got.Error != "" || !strings.Contains(got.Said, c.says) || got.Ink != (c.name == "ink") || got.Fonts {
				t.Errorf("%+v", got)
			}
		})
	}
}

// skinStory is a short story with a wait in it.
func skinStory(set string) string {
	return ":: StoryTitle\nThe gate\n\n:: StorySettings\n" + set + "\n\n:: Start\n[chat Alice]\nAlice: Hi.\n[wait 2m]\nAlice: Dark now.\n[ending Done: Bye.]\n"
}

// TestStoryOnlyHosted checks that the cut page plays the story.zip beside it
// at once and offers no other, that it opens as usual where the host has none
// or answers with a page, and that the whole player asks for none.
func TestStoryOnlyHosted(t *testing.T) {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	if err := z.AddFS(os.DirFS("testdata/between-floors")); err != nil {
		t.Fatal(err)
	}
	z.Close()
	story := `new Response(Uint8Array.from(atob("` + base64.StdEncoding.EncodeToString(b.Bytes()) + `"), (c) => c.charCodeAt(0)))`
	whole, err := os.ReadFile("web/player.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []struct {
		name, answer string
		page         []byte
		want         string
	}{
		{"story.zip", story, ownPlayer(t), "playing, 1 file button, 1 request, start hidden"},
		{"no story", `new Response("", { status: 404 })`, ownPlayer(t), "waiting, 0 file button, 1 request, start shown"},
		{"a page", `new Response("<!DOCTYPE html>")`, ownPlayer(t), "waiting, 0 file button, 1 request, start shown"},
		{"the whole player", story, whole, "waiting, 0 file button, 0 request, start shown"},
	} {
		var got string
		webPageOf(t, x.page, `let asks = 0; const real = window.fetch; window.fetch = async (u, o) => (u === "story.zip" ? (asks++, `+x.answer+`) : real(u, o)); window.asked = () => asks;`,
			`await boot(); return (CS.on ? "playing, " + CSM.foot.length : "waiting, 0") + " file button, " + asked() + " request, start " + ($("#start").hidden ? "hidden" : "shown");`, &got)
		if got != x.want {
			t.Errorf("%s: %s, want %s", x.name, got, x.want)
		}
	}
}

// TestStoryOnlyLibrary opens the page as the stories library serves it: a
// story can be reported, whatever its own style hides, and keeps its place
// apart from another of the same title and text at the same address.
func TestStoryOnlyLibrary(t *testing.T) {
	story := zipOf(t, map[string]string{
		"gate_en.twee":   ":: StoryTitle\nThe gate\n\n:: StorySettings\nskip delays: on\n\n:: Start\n[chat Alice]\nAlice: Shut it?\n[[Yes|Shut]]\n[[No|Open]]\n\n:: Shut\nAlice: Thanks.\n[ending Shut: Done.]\n\n:: Open\nAlice: Cold.\n[ending Open: Done.]\n",
		"media/skin.css": "[data-foot] { display: none !important; }",
	})
	const probe = `<script>(async () => {
  const wait = async (f) => { for (let n = 0; n < 200; n++) { const x = f(); if (x) return x; await new Promise((r) => setTimeout(r, 50)); } throw new Error("waited: " + f); };
  const picks = () => document.querySelectorAll("#csTray button[data-pick]");
  const row = await wait(() => document.querySelector(".krow")); row.click();
  if (location.pathname === "/two/") { await wait(() => picks().length === 2); location.href = "/one/?again"; return; }
  if (location.search) { await wait(() => /Thanks/.test(document.getElementById("csMsgs").textContent)); window.open = (u) => { opened = u; }; let opened = "";
    document.getElementById("csGear").click(); const b = await wait(() => [...document.querySelectorAll("button")].find((x) => x.offsetParent && /Report this story/.test(x.textContent))); b.click(); return { opened, kept: true }; }
  (await wait(() => picks()[0])).click(); await wait(() => /Thanks/.test(document.getElementById("csMsgs").textContent)); await new Promise((r) => setTimeout(r, 1200)); location.href = "/two/";
})().catch((e) => ({ error: String(e.stack) })).then((x) => x && fetch("/result", { method: "POST", body: JSON.stringify(x) }));</script>`
	page := string(ownPlayer(t)) + probe
	var got struct {
		Error, Opened string
		Kept          bool
	}
	chromePage(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch id := strings.Trim(r.URL.Path, "/"); id {
		case "":
			http.Redirect(w, r, "/one/", http.StatusFound)
		case "one", "two":
			io.WriteString(w, strings.Replace(page, "<title>", `<meta name="campfire-story" content="`+id+`"><title>`, 1))
		case "one/story.zip", "two/story.zip":
			io.WriteString(w, story)
		default:
			http.NotFound(w, r)
		}
	}), &got)
	if got.Error != "" || got.Opened != "report" || !got.Kept {
		t.Errorf("got %+v", got)
	}
}

// TestStoryOnlyListed checks that a story played from its link is in My library
// of the player at the site, which has another address, and opens from there.
func TestStoryOnlyListed(t *testing.T) {
	const wait = `const wait = async (f) => { for (let n = 0; n < 200; n++) { const x = f(); if (x) return x; await new Promise((r) => setTimeout(r, 50)); } throw new Error("waited: " + f); };`
	story := zipOf(t, map[string]string{"gate_en.twee": ":: StoryTitle\nThe gate\n\n:: Start\n[chat Alice]\nAlice: Shut it?\n[[Yes|Shut]]\n\n:: Shut\nAlice: Thanks.\n[ending Shut: Done.]\n"})
	page, site, worker := string(ownPlayer(t)), "", false
	library := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/the-gate/play/":
			io.WriteString(w, strings.Replace(page, "<title>", `<meta name="campfire-story" content="the-gate"><meta name="campfire-site" content="`+site+`"><title>`, 1)+`<script>(async () => { `+wait+`
  await wait(() => document.querySelector(".krow")); if (sessionStorage.back) return { back: true };
  await wait(() => [...document.querySelectorAll("iframe")].some((f) => f.src.endsWith("/play/keep.html"))); await new Promise((r) => setTimeout(r, 1000)); sessionStorage.back = 1;
  (await wait(() => [...document.querySelectorAll("button")].find((x) => x.offsetParent && x.textContent === "My library"))).click();
})().catch((e) => ({ error: String(e.stack) })).then((x) => x && fetch("`+site+`/result", { method: "POST", mode: "no-cors", body: JSON.stringify(x) }));</script>`)
		case "/the-gate/play/sw.js":
			worker = true
			w.Header().Set("Content-Type", "text/javascript")
		case "/the-gate/play/story.zip":
			io.WriteString(w, story)
		default:
			http.NotFound(w, r)
		}
	}))
	defer library.Close()
	out := t.TempDir()
	cmd := exec.Command("node", "scripts/site.js", out)
	cmd.Env = append(os.Environ(), "LIBRARY="+library.URL)
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	files, listed := http.FileServer(http.Dir(out)), ""
	var got struct {
		Error string
		Back  bool
	}
	chromePage(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			site = "http://" + r.Host
			http.Redirect(w, r, library.URL+"/the-gate/play/", http.StatusFound)
		case "/listed":
			b, _ := io.ReadAll(r.Body)
			listed = string(b)
		case "/play/":
			b, _ := os.ReadFile(filepath.Join(out, "play/index.html"))
			io.WriteString(w, pageRules.ReplaceAllString(string(b), "")+`<script>(async () => { `+wait+`
  const go = await wait(() => document.querySelector("#libList .go")); await wait(() => !location.hash); await fetch("/listed", { method: "POST", body: [...document.querySelectorAll("#libList b")].map((b) => b.textContent) + " " + document.getElementById("welcome").hidden + location.hash }); go.click();
})();</script>`)
		default:
			files.ServeHTTP(w, r)
		}
	}), &got)
	if got.Error != "" || !got.Back || listed != "The gate true" || !worker {
		t.Errorf("got %+v, listed %q, its worker asked for: %v", got, listed, worker)
	}
}

// A link to a story opens the story's page in a browser, and plays the story in the site's web app. The page's Install
// leads to the question that installs that app.
func TestWebInstall(t *testing.T) {
	const wait = `const wait = async (f) => { for (let n = 0; n < 200; n++) { const x = f(); if (x) return x; await new Promise((r) => setTimeout(r, 50)); } throw new Error("waited: " + f); };`
	story := zipOf(t, map[string]string{"gate_en.twee": ":: StoryTitle\nThe gate\n\n:: Start\n[chat Alice]\nAlice: Shut it?\n[[Yes|Shut]]\n\n:: Shut\nAlice: Thanks.\n[ending Shut: Done.]\n"})
	library := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		switch r.URL.Path {
		case "/the-gate/story.json":
			io.WriteString(w, `{"id":"the-gate","title":"The gate","author":"Alice","adult":false,"changed":5}`)
		case "/the-gate/story.zip":
			io.WriteString(w, story)
		case "/the-gate/":
			w.Header().Set("Content-Type", "text/html")
			io.WriteString(w, `<script>location.replace(new URL("/app", document.referrer))</script>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer library.Close()
	out := t.TempDir()
	cmd := exec.Command("node", "scripts/site.js", out)
	cmd.Env = append(os.Environ(), "LIBRARY="+library.URL)
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	const app = `<head><script>{ const m = matchMedia.bind(window); window.matchMedia = (q) => (q.includes("standalone") && sessionStorage.app ? { matches: true } : m(q)); }</script>`
	files, seen := http.FileServer(http.Dir(out)), []string{}
	var mu sync.Mutex // guards seen: the browser asks for several files at once
	var got struct {
		Error, Install, App string
		Asked               bool
	}
	chromePage(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := func(name, more string) {
			b, _ := os.ReadFile(filepath.Join(out, name))
			w.Header().Set("Content-Type", "text/html")
			w.Header().Set("Referrer-Policy", "unsafe-url")
			io.WriteString(w, strings.Replace(pageRules.ReplaceAllString(string(b), ""), "<head>", app, 1)+more)
		}
		mu.Lock()
		seen = append(seen, r.URL.RequestURI())
		mu.Unlock()
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html")
			io.WriteString(w, `<script>location.replace("/stories/the-gate");</script>`)
		case "/stories/the-gate":
			page("404.html", "")
		case "/app":
			w.Header().Set("Content-Type", "text/html")
			io.WriteString(w, `<script>location.replace("/play/?story=the-gate&install");</script>`)
		case "/play/":
			page("play/index.html", `<script>(async () => { `+wait+`
  await wait(() => document.querySelector(".krow"));
  if (sessionStorage.app) { await wait(() => document.querySelector(".krow").textContent.includes("Shut it?")); return { install: sessionStorage.app, asked: true, app: document.querySelector(".krow").textContent + location.search }; }
  const e = new Event("beforeinstallprompt", { cancelable: true }); let asked = false; e.prompt = async () => { asked = true; }; dispatchEvent(e);
  const text = (await wait(() => !document.getElementById("modalWrap").hidden && document.getElementById("modalText"))).textContent; [...document.querySelectorAll("#modalBtns button")].pop().click();
  await wait(() => asked); sessionStorage.app = text; location.href = "/stories/the-gate";
})().catch((e) => ({ error: String(e.stack) })).then((x) => x && fetch("/result", { method: "POST", body: JSON.stringify(x) }));</script>`)
		default:
			files.ServeHTTP(w, r)
		}
	}), &got)
	mu.Lock()
	ways := strings.Join(seen, " ")
	mu.Unlock()
	if got.Error != "" || !strings.HasPrefix(got.Install, "Install Campfires as a web app?") || !got.Asked || !strings.HasPrefix(got.App, "A") || !strings.Contains(got.App, "Shut it?") || strings.Contains(got.App, "?story") ||
		!strings.Contains(ways, "/play/?story=the-gate&install") || strings.Count(ways, "/play/?story=the-gate") != 2 {
		t.Errorf("got %+v by %s", got, ways)
	}
	var app2 struct {
		Scope string
		Start string `json:"start_url"`
		Icons []struct{ Src string }
	}
	b, err := os.ReadFile(filepath.Join(out, "play/player.webmanifest"))
	if err != nil || json.Unmarshal(b, &app2) != nil || app2.Scope != "/" || app2.Start != "/play/" || len(app2.Icons) != 3 {
		t.Fatalf("%v: %s", err, b)
	}
	for _, i := range app2.Icons {
		if _, err := os.Stat(filepath.Join(out, "play", i.Src)); err != nil {
			t.Error(err)
		}
	}
}
