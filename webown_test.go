package main

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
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
