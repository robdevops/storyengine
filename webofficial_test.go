package main

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/apksig/apksigtest"
	"github.com/robdevops/storyengine/internal/axml/axmltest"
)

// phones are the browsers a game can be allowed on, by the names ALLOWED has
// for them.
var phones = map[string]string{
	"android":  `Object.defineProperty(navigator, "userAgent", { value: "Mozilla/5.0 (Linux; Android 15)" });`,
	"iphone":   `Object.defineProperty(navigator, "userAgent", { value: "Mozilla/5.0 (iPhone; CPU iPhone OS 26_5 like Mac OS X)" });`,
	"computer": "",
}

// TestWebOfficial checks which packages the web player opens of a game
// allowed as its maker signed it, and of one allowed in any copy on Android;
// and that it opens none of either on an iPhone, where neither is allowed.
func TestWebOfficial(t *testing.T) {
	const app, gone = "com.alice.tales.one", "com.alice.old.google"
	texts := map[string]string{"storydata_en.txt": ":: Start\nHello there, Bob.\n"}
	plain := []byte(appAPK(t, app, texts))
	signed, _, sha := signWith(t, plain, nil)
	other, _, _ := signWith(t, plain, nil)
	tampered := bytes.Clone(signed)
	tampered[bytes.Index(tampered, []byte("classes.dex"))+len("classes.dex")] ^= 1
	files := []string{"AndroidManifest.xml", string(axmltest.Manifest(app, true, false)), "classes.dex", "dex", "assets/storydata_en.txt", texts["storydata_en.txt"]}
	jar, jarSHA := apksigtest.JAR(t, files, false)
	attrs, attrsSHA := apksigtest.JAR(t, files, true)
	jarChanged := slices.Clone(jar)
	jarChanged[5] += "\nBob waves.\n"
	slim := func(b []byte) []byte {
		b = bytes.Clone(b)
		stamp := slimStamp()
		binary.LittleEndian.PutUint16(b[len(b)-0x02:], uint16(len(stamp)))
		return append(b, stamp...)
	}
	outer := func(files ...string) []byte { return apksigtest.Zip(t, files) }
	info := func(id string) string { return ipaInfoOf(id, "1.0", "1") }
	oldApp := []byte(appAPK(t, gone, texts))
	oldIPA := outer("Payload/A.app/Info.plist", info(gone), "Payload/A.app/StoryData_en.txt", tweeSrc)
	type row struct {
		Name, File string
		B          string
		Refused    bool // but on Android
		Phone      bool // on Android
		b          []byte
	}
	rows := []row{
		{"signed", "a.apk", "", false, false, signed},
		{"signed the older way", "a.apk", "", false, false, outer(jar...)},
		{"signed the older way, with attributes", "a.apk", "", false, false, outer(attrs...)},
		{"changed, signed the older way", "a.apk", "", true, true, outer(jarChanged...)},
		{"a file more, signed the older way", "a.apk", "", true, true, outer(append(slices.Clone(jar), "assets/more.txt", "Hello.")...)},
		{"unsigned", "a.apk", "", true, true, plain},
		{"by someone else", "a.apk", "", true, true, other},
		{"changed", "a.apk", "", true, true, tampered},
		{"a zip of a signed one", "a.zip", "", false, false, outer("base.apk", string(signed))},
		{"a zip of a signed one and another", "a.zip", "", true, true, outer("base.apk", string(signed), "config.en.apk", string(other))},
		{"a slim copy", "a.slim.zip", "", false, false, slim(plain)},
		{"a slim copy of a zip of APKs", "a.slim.zip", "", false, false, slim(outer("base.apk", string(plain)))},
		{"a slim copy of a zip of another game's APKs", "b.slim.zip", "", true, true, slim(outer("base.apk", appAPK(t, "com.bob.tales", texts)))},
		{"an app's files zipped again", "a.zip", "", true, true, outer("assets/storydata_en.txt", texts["storydata_en.txt"])},
		{"a slim copy of another game", "b.slim.zip", "", true, true, slim([]byte(appAPK(t, "com.bob.tales", texts)))},
		{"an iPhone package", "a.ipa", "", true, true, outer("Payload/A.app/Info.plist", info(app), "Payload/A.app/StoryData_en.txt", tweeSrc)},
		{"a slim copy of an iPhone package", "a.slim.zip", "", true, true, slim(outer("Info.plist", info(app), "assets/StoryData_en.txt", tweeSrc))},
		{"a game no longer sold, unsigned", "a.apk", "", true, false, oldApp},
		{"a game no longer sold, in a zip", "a.zip", "", true, false, outer("base.apk", string(oldApp))},
		{"a game no longer sold, for iPhone", "a.ipa", "", true, false, oldIPA},
	}
	for i, r := range rows {
		rows[i].B = base64.StdEncoding.EncodeToString(r.b)
	}
	player, err := os.ReadFile(filepath.Join("web", "player.html"))
	if err != nil {
		t.Fatal(err)
	}
	list, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	certs, err := json.Marshal([]string{sha, jarSHA, attrsSHA})
	if err != nil {
		t.Fatal(err)
	}
	for phone, before := range phones {
		var got []string
		webPageOf(t, player, before, `
for (const c of `+string(certs)+`) MAKER_CERTS.add(c);
ALLOWED.unshift({ apps: new Set([textPrint("com.alice.old")]), android: "any", iphone: "", computer: "" }, { apps: new Set([textPrint("com.alice.")]), android: "official", iphone: "", computer: "official" });
const out = [];
for (const r of `+string(list)+`) {
  const f = new File([Uint8Array.from(atob(r.B), (c) => c.charCodeAt(0))], r.File);
  try { const l = await gather([{ file: f, path: r.File }], () => {}); out.push(l.some((c) => /^storydata/.test(c.name)) ? "" : "no story"); } catch (e) { out.push(e.message); }
}
return out;`, &got)
		if len(got) != len(rows) {
			t.Fatalf("%q", got)
		}
		for i, r := range rows {
			want := r.Refused
			switch phone {
			case "android":
				want = r.Phone
			case "iphone":
				want = true
			}
			if (got[i] != "") != want || got[i] == "no story" {
				t.Errorf("web, on %s, %s: %q", phone, r.Name, got[i])
			}
		}
	}
	for _, m := range makers {
		for _, c := range m.certs {
			if !strings.Contains(string(player), `"`+c+`"`) {
				t.Errorf("the web player lacks the certificate %s", c)
			}
		}
	}
}

// TestWebAllowed checks that the player's list of the games it opens, and
// where, says what GAMES.md does.
func TestWebAllowed(t *testing.T) {
	b, err := os.ReadFile("GAMES.md")
	if err != nil {
		t.Fatal(err)
	}
	_, table, ok := strings.Cut(string(b), "\n### What the web player and app open\n")
	if !ok {
		t.Fatal("GAMES.md has no list of what is opened where")
	}
	table, _, _ = strings.Cut(table, "\n### ")
	want := map[string]map[string]bool{} // by the beginning of an app id: what its maker's games are allowed
	n := 0
	for line := range strings.Lines(table) {
		c := strings.Split(line, "|")
		if len(c) != 6 || strings.HasPrefix(c[1], "-") || strings.Contains(c[2], "Android") {
			continue
		}
		n++
		rule := strings.Join([]string{strings.TrimSpace(c[2]), strings.TrimSpace(c[3]), strings.TrimSpace(c[4])}, ", ")
		found := false
		for _, m := range makers {
			if !slices.Contains(m.titles, strings.TrimSpace(c[1])) {
				continue
			}
			found = true
			for _, app := range m.apps {
				if want[app] == nil {
					want[app] = map[string]bool{}
				}
				want[app][rule] = true
			}
		}
		if !found {
			t.Errorf("no maker of the game in row %d", n)
		}
	}
	if n != 11 {
		t.Errorf("%d games in the list, want 11", n)
	}
	var apps []string
	for app := range want {
		apps = append(apps, app)
	}
	list, err := json.Marshal(apps)
	if err != nil {
		t.Fatal(err)
	}
	player, err := os.ReadFile(filepath.Join("web", "player.html"))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	webPageOf(t, player, "", `
return `+string(list)+`.map((app) => { const g = ALLOWED.find((x) => idIn(app, x.apps)); return g ? [g.android, g.iphone, g.computer].map((x) => x || "no").join(", ") : "none"; });`, &got)
	if len(got) != len(apps) {
		t.Fatalf("%q", got)
	}
	for i, app := range apps {
		if !want[app][got[i]] {
			t.Errorf("the player opens apps of maker %d so: %s; GAMES.md says %v", i, got[i], want[app])
		}
	}
}

// TestWebAllowedKept checks that a game kept from before starts only where it
// is allowed, and an author's own story everywhere.
func TestWebAllowedKept(t *testing.T) {
	player, err := os.ReadFile(filepath.Join("web", "player.html"))
	if err != nil {
		t.Fatal(err)
	}
	const own, refused = "", "campfires doesn't open this game on "
	for phone, before := range phones {
		want := []string{own, "", "campfires doesn't open this game", "which game this is can't be told: open its package again"}
		switch phone {
		case "iphone":
			want[1], want[3] = refused+"an iPhone or iPad", want[2]
		case "computer":
			want[1], want[3] = refused+"a computer", want[2]
		}
		want = append(want, want[3], want[1]) // (kept by an older player: a file of a package, and an id kept elsewhere)
		var got []string
		webPageOf(t, player, before, `
ALLOWED.unshift({ apps: new Set([textPrint("com.alice.old")]), android: "any", iphone: "", computer: "" });
const out = [], text = ":: Start\nHello there, Bob.\n[[Wave|End]]\n\n:: End\nBye.\n";
for (const more of [{}, { [PACK]: JSON.stringify({ id: "com.alice.old.one" }) }, { [PACK]: JSON.stringify({ id: "com.bob.tales" }) }, { [APPCODE]: "{}" }, { at: "assets/" }, { "scn/package.json": JSON.stringify({ pkg: "com.alice.old.one" }), at: "assets/" }]) {
  const at = more.at || ""; delete more.at;
  const files = new Map(Object.entries({ "storydata_en.txt": text, ...more }).map(([name, x]) => [name, { name, path: at + name, blob: new Blob([x]) }]));
  try { await startGame(files, true); out.push(E ? "" : "not started"); } catch (e) { out.push(e.message); }
}
return out;`, &got)
		if !slices.Equal(got, want) {
			t.Errorf("on %s: %q, want %q", phone, got, want)
		}
	}
}
