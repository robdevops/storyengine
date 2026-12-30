package main

import (
	"encoding/base64"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/story"
)

// fanPage is what the web player makes of the package at pkg with the
// collection of files at an address, script run after it has opened.
func fanPage(t *testing.T, pkg string, files map[string]string, script string, got any) {
	t.Helper()
	b, err := os.ReadFile(pkg)
	if err != nil {
		t.Fatal(err)
	}
	all, _ := json.Marshal(files)
	in, _ := json.Marshal(map[string]string{"pkg": base64.StdEncoding.EncodeToString(b), "name": filepath.Base(pkg), "at": string(all)})
	webPage(t, `const real = window.fetch; window.IN = `+string(in)+`; window.AT = JSON.parse(IN.at); window.ASKED = [];
window.fetch = async (u, o) => { u = String(u); if (!u.startsWith("https://fans.test/fixes/")) return real(u, o); ASKED.push(u.slice(24)); const b = window.AT && AT[u.slice(24)]; return b === undefined || b === null ? new Response("", { status: 404 }) : new Response(b); };
`, `
bindStart(); showStart("");
const SEEN = {}, tw = CHATS.fixTwee, way = fanWay, pkg = () => new File([Uint8Array.from(atob(IN.pkg), (c) => c.charCodeAt(0))], IN.name);
CHATS.fixTwee = (T, ...a) => { const r = tw(T, ...a); SEEN.now = { text: r.text.split("\n").map((x) => x.trim()).join("\n").trim(), strings: r.s, applied: r.applied }; return r; };
fanWay = (T, d, en) => { way(T, d, en); SEEN.now = { ...d, applied: T.applied }; };
const langs = async () => { const out = {}; for (const l of G.langs) { SEEN.now = null; await loadLangData(l); if (SEEN.now) out[l] = SEEN.now; } return out; };
const set = async (text) => { $("#fanUrl").value = text; $("#fanForm").requestSubmit(); await sleep(1000); for (let n = 0; n < 40 && $("#fanSave").disabled; n++) await sleep(1000); return $("#fanSay").textContent; };
const open = async (...more) => { await handleInput([pkg(), ...more].map((file) => ({ file, path: file.name }))); await sleep(3000); };
return await Promise.race([(async () => { `+script+` })(), new Promise((r) => setTimeout(() => r("no end; the start screen says " + $("#startMsg").textContent + "; asked for " + ASKED.join() + "; " + document.body.innerText.slice(0, 300)), 1000000))]);
`, got)
}

// fanWant is each language's files with its fixes in them, as
// storyengine makes them.
func fanWant(t *testing.T, pkg string) map[string]map[string]any {
	t.Helper()
	out := map[string]map[string]any{}
	vs, _ := packageVariants(pkg)
	for _, v := range vs {
		if v.fix == nil {
			continue
		}
		f := v.fix
		v, err := readVariant(v)
		if err != nil || v == nil {
			t.Fatal(err)
		}
		f = f.afresh()
		f.apply()
		x := map[string]any{"applied": float64(f.counts.applied)}
		js := func(k, path string) {
			b := f.files[path]
			if b == nil {
				b, _ = f.rawOpen(path)
			}
			var d any
			if err := json.Unmarshal([]byte(strings.TrimPrefix(string(b), "\ufeff")), &d); err != nil {
				t.Fatalf("%s: %v", path, err)
			}
			x[k] = d
		}
		if f.tt != "" {
			b := f.files[f.tt]
			if b == nil {
				b, _ = f.rawOpen(f.tt)
			}
			var ls []string
			for _, l := range strings.Split(strings.TrimPrefix(string(b), "\ufeff"), "\n") {
				ls = append(ls, strings.TrimSpace(l))
			}
			x["text"] = strings.TrimSpace(strings.Join(ls, "\n"))
			b = f.files[f.ts]
			if b == nil {
				b, _ = f.rawOpen(f.ts)
			}
			strs, err := story.ReadStrings(f.ts, strings.NewReader(string(b)))
			if err != nil {
				t.Fatal(err)
			}
			m := map[string]any{}
			for k, s := range strs {
				m[k] = s
			}
			x["strings"] = m
		} else {
			js("w", f.tw)
			js("c", f.tc)
			js("s", f.ts)
		}
		out[ownCode(f.lang)] = x
	}
	return out
}

func fanSame(t *testing.T, got, want map[string]map[string]any) {
	t.Helper()
	if a, b := slices.Sorted(maps.Keys(got)), slices.Sorted(maps.Keys(want)); !slices.Equal(a, b) {
		t.Errorf("languages %q, storyengine's %q", a, b)
	}
	for l, w := range want {
		for k, x := range w {
			if !reflect.DeepEqual(got[l][k], x) {
				t.Errorf("%s: %s is\n%v\nstoryengine's\n%v", l, k, got[l][k], x)
			}
		}
	}
}

// fanTweeGame is a Twee package with a version, and what a collection
// has for it.
func fanTweeGame(t *testing.T) (string, map[string]string) {
	src := tweeSrc + "\r\n:: Nap\r\n[[delay 17m^Alice is reading]]\r\n[[delay 17m^Bob is reading]]\r\n[[End]]\r\n"
	es := strings.NewReplacer("All eaten.", "Todo comido.", "Sandwiches for Bob.", "Bocadillos para Bob.").Replace(src)
	fr := strings.Replace(src, "Sandwiches for Bob.\r\n", "Des sandwich.\r\nPour Bob.\r\n", 1)
	dir := filepath.Join(t.TempDir(), "picnic")
	files := map[string]string{"AndroidManifest.xml": remoteApk(remoteApp, "1.0")["AndroidManifest.xml"], "classes.dex": "dex"}
	for k, v := range map[string]string{
		"StoryData_en.txt": src, "StoryData_es.txt": es, "StoryData_fr.txt": fr,
		"strings_en.xml": `<resources><string name="story_bob_is_busy">Bob is busy</string><string name="ui_yes">OK</string></resources>`,
		"strings_de.xml": `<resources><string name="story_bob_is_busy">Bob hat zu tun</string></resources>`,
		"strings_es.xml": `<resources><string name="ui_yes">Vale</string><string name="story_bob_is_busy">Bob no puede</string></resources>`,
		"strings_fr.xml": `<resources><string name="ui_yes">Bien</string></resources>`,
	} {
		files["assets/"+k] = v
	}
	writeFiles(t, dir, map[string]string{"game.apk": zipOf(t, files)})
	body := func(lang, kind, base string, fixes ...string) string {
		return `{"lang": "` + lang + `", "kind": "` + kind + `", "base": "` + base + `", "fixes": [` + strings.Join(fixes, ",") + `]}`
	}
	col := map[string]string{
		"a/translation.de.json": body("de", "translation", "",
			fixLine("T:Start#0", "The kettle whistles, $name.", "$name, der Kessel pfeift."),
			fixLine("T:Start#1", `<<if $tea is "mint">>Mint it is.<<else>>Plain, then.<<endif>>`, `<<if $tea is "mint">>Also Minze.<<else>>Dann eben ohne.<<endif>>`),
			fixLine("T:Start#2", "[[Pour the tea|Pour]] | [[Open the hamper|Hamper]]", "[[Tee eingießen|Pour]] | [[Korb öffnen|Hamper]]"),
			fixLine("T:Pour#0", "You pour <i>two</i> cups.", "Zwei Tassen gießt du ein."),
			fixLine("T:Hamper#1", "[[delay 37m|End]]", "[[delay 17m|End]]"),
			fixLine("T:Nap#0", "[[delay 17m^Alice is reading]]", "[[delay 17m^Alice liest]]"),
			fixLine("T:Nap#1", "[[delay 17m^Bob is reading]]", "[[delay 27m^Bob liest]]"),
			fixLine("T:End#0", "All eaten, sadly.", "Alles weg."),
			fixLine("T:End#7", "All eaten.", "Alles weg."),
			fixLine("S:ui_yes", "OK", `Gut "so", nicht?`)),
		"a/translation.es-419.json": body("es-419", "translation", "es", fixLine("T:Hamper#0", "Sandwiches for Bob.", "Emparedados para Bob."), fixLine("S:ui_yes", "OK", "Dale")),
		"a/corrections.fr.json": body("fr", "corrections", "",
			fixLine("O:Hamper#0", "Des sandwich.", "Des sandwichs."), fixLine("O:Hamper#2", "[[delay 37m|End]]", "[[delay 37m|Start]]"), fixLine("O:Hamper#1", "Tarte pour Bob.", "Tarte pour Alice.")),
	}
	fanIndexOf(col)
	return filepath.Join(dir, "game.apk"), col
}

// fanIndexOf adds the index of a collection's files.
func fanIndexOf(col map[string]string) {
	var es []map[string]any
	for _, p := range slices.Sorted(maps.Keys(col)) {
		kind, rest, _ := strings.Cut(filepath.Base(p), ".")
		es = append(es, map[string]any{"path": p, "game": "Picnic", "kind": kind, "lang": strings.TrimSuffix(rest, ".json"), "fixes": 3, "packages": []map[string]any{pkgFor("1.0", 1, true)}})
	}
	col["index.json"] = indexOf(col, es...)
}

// TestWebFanTwee: the web player downloads a game's translations and
// corrections from the address set in it, and makes of them what
// storyengine does; a file dropped wins; without the address the game is
// as it came; and an address that isn't a collection isn't kept.
func TestWebFanTwee(t *testing.T) {
	pkg, col := fanTweeGame(t)
	var got struct {
		Say, Bad, Off           string
		Kept, After             string
		Before, Langs, Again    []string
		All, Hand               map[string]map[string]any
		Asked, More             int
		Lost, Back, Reopen, Own []string
		Left, Played            []string
		Rest, First             string
	}
	fanPage(t, pkg, col, `
const got = {};
await open(); got.before = G.langs;
got.bad = await set("https://fans.test/fixes/none/"); got.say = await set("fans.test/fixes/"); got.kept = lsGet("fans");
ASKED.length = 0; await open(); got.langs = G.langs; got.all = await langs(); got.asked = ASKED.length;
// opened again, from what is kept: nothing is asked, and with the collection gone too
const id = G.gameId; ASKED.length = 0; await libGo(id); await sleep(3000); got.again = G.langs; got.more = ASKED.length;
AT = null; FANS.idx = null; await open(); got.lost = G.langs;
await open(new File([JSON.stringify({ lang: "de", kind: "translation", fixes: [{ id: "T:End#0", en: textPrint("All eaten."), text: "Leer." }] })], "mine.json")); got.own = [G.lang, ...G.langs]; got.hand = await langs();
got.off = await set(""); got.after = lsGet("fans") || ""; await open(); got.reopen = G.langs;
// a language that is being played stays, with no address and with one that no longer has it; and the one just dropped is opened again
AT = JSON.parse(IN.at); await set("fans.test/fixes/"); await open(); lsSet("save:" + id + ":es-419", "{}"); await set(""); await open(); got.played = G.langs;
got.rest = (await fanFetch("https://fans.test/fixes", JSON.parse(await G.files.get(PACK).blob.text()), ["en", "es", "fr"], { list: [{ sha: "a", lang: "xx", text: "" }, { sha: "b", lang: "yy", text: "" }] }, (l) => l === "xx")).list.map((x) => x.lang).filter((l) => l === "xx" || l === "yy").join();
{ const own = langFor(["en"]), at = "save:" + id + ":" + own, was = lsGet(at); lsDel(at); delete prefs.lang[id]; G.fresh = ["de"]; got.first = pickLanguage(); G.fresh = []; got.first += pickLanguage(); lsSet(at, was); }
confirmBox = async () => true; await libDrop((await kvGet("lib")).find((x) => x.id === id)); await sleep(3000); got.left = []; if (await kvGet(id + ":got")) got.left.push("got");
return got;`, &got)
	newFixSite(t, col).use(t, nil)
	fanSame(t, got.All, fanWant(t, pkg))
	if want := []string{"en", "es", "fr"}; !slices.Equal(got.Before, want) {
		t.Errorf("before: %q", got.Before)
	}
	all := []string{"de", "en", "es", "es-419", "fr"}
	for what, l := range map[string][]string{"langs": got.Langs, "again": got.Again, "lost": got.Lost} {
		if l = slices.Sorted(slices.Values(l)); !slices.Equal(l, all) {
			t.Errorf("%s: %q", what, l)
		}
	}
	if got.Asked != 3 && got.Asked != 4 || got.More != 0 {
		t.Errorf("asked %d times, then %d", got.Asked, got.More)
	}
	if got.Kept != "fans.test/fixes/" || !strings.Contains(got.Say, "1") || got.Bad == "" || got.Bad == got.Say || got.After != "" || got.Off == "" {
		t.Errorf("kept %q %q; says %q, %q, %q", got.Kept, got.After, got.Say, got.Bad, got.Off)
	}
	if len(got.Own) == 0 || got.Own[0] != "en" || !slices.Contains(got.Own, "de") || !strings.Contains(got.Hand["de"]["text"].(string), "Leer.") || strings.Contains(got.Hand["de"]["text"].(string), "Kessel") {
		t.Errorf("dropped: %q %v", got.Own, got.Hand["de"])
	}
	if l := slices.Sorted(slices.Values(got.Reopen)); !slices.Equal(l, []string{"de", "en", "es", "fr"}) {
		t.Errorf("with no address: %q", l)
	}
	if !slices.Contains(got.Played, "es-419") || got.Rest != "xx" || got.First != "dede" {
		t.Errorf("played: %q, kept %q, opens in %q", got.Played, got.Rest, got.First)
	}
	if len(got.Left) > 0 {
		t.Errorf("left after it is deleted: %q", got.Left)
	}
}

// TestWebFanWaypoints: the same for a game of waypoints.
func TestWebFanWaypoints(t *testing.T) {
	for _, base := range []string{"", "cn"} {
		t.Run("base "+base, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "alice")
			files := remoteApk(remoteApp, "1.0")
			files["assets/strings_en.json"], files["assets/strings_cn.json"] = `{"ui_yes": "OK", "ui_back": "Back"}`, `{"ui_back": "Zurück", "ui_yes": "Gut"}`
			files["assets/engine.js"] = "window.createEngine = () => ({});"
			writeFiles(t, dir, map[string]string{"game.apk": zipOf(t, files)})
			pkg := filepath.Join(dir, "game.apk")
			js := func(id, en, to string) string {
				return `{"id": "` + id + `", "en": "` + fp(en) + `", "js": ` + string(jsonString(to)) + `}`
			}
			fixes := strings.Join([]string{
				fixLine("W:Start#0", "Hello, Bob.", `Hola, "Bob".`),
				js("W:Start#1", `"Hi " + gameData.story.name + ", Bob here.";`, `"Soy " + gameData.story.name + ", Bob.";`),
				js("W:Bye#0", `"Bye, " + gameData.story.name;`, `"Ay, " + gameData.story.other;`),
				fixLine("W:Gate#0", "At the old gate.", "En la puerta."),
				fixLine("W:Nowhere#0", "Hello, Bob.", "Nada."),
				fixLine("C:next#1.title", "Go", "Vete"), fixLine("C:next#0.full", "Remain", "Espera"),
				fixLine("S:ui_yes", "OK", "Vale"), fixLine("S:ui_none", "OK", "Vale"),
			}, ",")
			col := map[string]string{
				"b/translation.es-419.json": `{"lang": "es-419", "kind": "translation", "base": "` + base + `", "fixes": [` + fixes + `]}`,
				"b/corrections.cn.json":     `{"lang": "cn", "kind": "corrections", "fixes": [` + fixes + `]}`,
			}
			fanIndexOf(col)
			var got struct {
				Langs []string
				All   map[string]map[string]any
			}
			fanPage(t, pkg, col, `await set("https://fans.test/fixes"); ask = async () => true; bootEngine = refresh = async () => {}; await open(); return { langs: G.langs, all: await langs() };`, &got)
			newFixSite(t, col).use(t, nil)
			fanSame(t, got.All, fanWant(t, pkg))
			if !slices.Contains(got.Langs, "es-419") {
				t.Errorf("languages %q", got.Langs)
			}
		})
	}
}
