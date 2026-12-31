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

// TestWebOfficial checks which packages the web player refuses: iPhone ones and
// Android ones that no known maker signed, or that were changed since;
// and that the web player on Android opens any copy of a game that is no
// longer sold there.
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
	for _, phone := range []bool{false, true} {
		before := ""
		if phone {
			before = `Object.defineProperty(navigator, "userAgent", { value: "Mozilla/5.0 (Linux; Android 15)" });`
		}
		var got []string
		webPageOf(t, player, before, `
for (const c of `+string(certs)+`) MAKER_CERTS.add(c); MAKER_APPS.add(textPrint("com.alice.")); GONE_APPS.add(textPrint("com.alice.old"));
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
			if phone {
				want = r.Phone
			}
			if (got[i] != "") != want || got[i] == "no story" {
				t.Errorf("web, Android %v, %s: %q", phone, r.Name, got[i])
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
