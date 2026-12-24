package main

import (
	"archive/zip"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/story"
)

// ipaInfoOf is the Info.plist of an iPhone app of Alice and Bob's.
func ipaInfoOf(app, version, build string) string {
	return `<?xml version="1.0"?><plist version="1.0"><dict><key>CFBundleIdentifier</key><string>` + app + `</string><key>CFBundleName</key><string>picnic</string>` +
		`<key>CFBundleShortVersionString</key><string>` + version + `</string><key>CFBundleVersion</key><string>` + build + `</string></dict></plist>`
}

// ipaOf is an iPhone package with files in its app's folder, and an
// Info.plist of app, version 1.0, build 1.
func ipaOf(t *testing.T, app string, files map[string]string) string {
	t.Helper()
	out := map[string]string{"iTunesArtwork": "art", "Payload/": "", "Payload/Picnic.app/Info.plist": ipaInfoOf(app, "1.0", "1")}
	for name, src := range files {
		out["Payload/Picnic.app/"+name] = src
	}
	return zipOf(t, out)
}

// ipaTwee is tweeSrc's app for iPhone: its files in English and German.
func ipaTwee() map[string]string {
	return map[string]string{
		"StoryData_en.txt":              tweeSrc,
		"StoryData_de.txt":              strings.Replace(tweeSrc, "All eaten.", "Alles weg.", 1),
		"strings_en.json":               `{"story_bob_is_busy": "Bob is busy, } ", "ui_ok": "OK", }`,
		"strings_de.json":               `{"story_bob_is_busy": "Bob hat zu tun",` + "\n}\n",
		"en.lproj/InfoPlist.strings":    `"CFBundleDisplayName" = "Tea";`,
		"de.lproj/InfoPlist.strings":    `CFBundleDisplayName = "Tee";`,
		"Draft_en.txt":                  ":: Start\nA draft.\n",
		"waypoints_en.json":             "{}",
		"categories_en.json":            "[]",
		"Watch/W.app/waypoints_en.json": "{}",
		"Picnic":                        "\xcf\xfa\xed\xfe\x00Bob\x00" + `\[\[(.+)\]\] \| \[\[(.+)\]\]` + "\x00end\x00",
	}
}

// TestIPAView: an iPhone package's files get an Android app's names, its
// drafts, other apps and older story files left out.
func TestIPAView(t *testing.T) {
	names := []string{"Payload/Picnic.app/x.png"}
	for n := range ipaTwee() {
		names = append(names, "Payload/Picnic.app/"+n)
	}
	names = append(names, "Payload/Picnic.app/Main.storyboardc/a.nib", "Payload/Picnic.app/Base.lproj/Tea.storyboardc/b.nib", "Payload/Picnic.app/de.lproj/Tea.storyboardc/b.nib",
		"Payload/Picnic.app/Tea.storyboardc/Info.plist", "Payload/Picnic.app/tea.ttf", "Payload/Picnic.app/Watch/tea.ttf", "Payload/Picnic.app/Info.plist", "Payload/Picnic.app/StoryData_jp.txt", "iTunesArtwork")
	got := slices.Sorted(maps.Values(ipaView(names)))
	want := []string{"Info.plist", "app.macho", "assets/StoryData_de.txt", "assets/StoryData_en.txt", "assets/StoryData_ja.txt", "assets/Tea.storyboardc/Info.plist", "assets/de.lproj/Tea.storyboardc/b.nib", "assets/strings_de.json", "assets/strings_en.json", "de.lproj/InfoPlist.strings", "en.lproj/InfoPlist.strings", "fonts/tea.ttf", "nibs/Main.storyboardc/a.nib", "nibs/Tea.storyboardc/b.nib", "pictures/x.png"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q\nwant %q", got, want)
	}
	view := ipaView([]string{"Payload/A.app/Info.plist", "Payload/A.app/lle.js", "Payload/A.app/waypoints_jp.json", "Payload/A.app/categories_en.json"})
	if got := slices.Sorted(maps.Values(view)); !slices.Equal(got, []string{"Info.plist", "assets/categories_en.json", "assets/engine.js", "assets/waypoints_ja.json"}) {
		t.Errorf("a waypoints app's: %q", got)
	}
	if ipaView([]string{"assets/StoryData_en.txt", "Info.plist"}) != nil {
		t.Error("no iPhone package's files named")
	}
}

// TestIPATwee: an iPhone package's Twee stories are read as an Android
// package's: their strings file, its last comma and all, and the rule
// for choices its code holds; and a slim copy of it is read the same.
func TestIPATwee(t *testing.T) {
	dir := t.TempDir()
	pkg := filepath.Join(dir, "picnic.ipa")
	writeFiles(t, dir, map[string]string{"picnic.ipa": ipaOf(t, "com.example.alicepicnicaapl", ipaTwee())})
	if m := readAppMeta(pkg); m != (appMeta{"ios", "com.example.alicepicnicaapl", "1.0", "1"}) {
		t.Errorf("meta %+v", m)
	}
	check := func(pkg string) {
		t.Helper()
		vs, notes := packageVariants(pkg)
		if len(vs) != 2 {
			t.Fatalf("%d stories, notes %q", len(vs), notes)
		}
		for i, want := range []struct{ busy, label, end string }{{"Bob hat zu tun", "Tee", "Alles weg."}, {"Bob is busy, }", "Tea", "All eaten."}} {
			st, err := readVariant(vs[i])
			if err != nil {
				t.Fatal(err)
			}
			if !st.Joined || !strings.Contains(st.Passages["End"].Body, want.end) {
				t.Errorf("%s: joined %t, %q", vs[i].id, st.Joined, st.Passages["End"].Body)
			}
			if d, _ := derive(vs[i], st); len(d.Busy) != 1 || strings.TrimSpace(d.Busy[0].Text) != want.busy {
				t.Errorf("%s: busy %+v", vs[i].id, d.Busy)
			}
			if got := vs[i].app.label(vs[i].id); got != want.label {
				t.Errorf("%s: label %q", vs[i].id, got)
			}
		}
	}
	check(pkg)
	copied := filepath.Join(dir, "copy.zip")
	var out strings.Builder
	if code := slimOne(pkg, copied, slimFlags{}, &out, nil); code != 0 {
		t.Fatalf("slim: %s", out.String())
	}
	check(copied)
	zr, err := zip.OpenReader(copied)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	if names := zipNames(&zr.Reader); !slices.Contains(names, "app.macho") || slices.Contains(names, "iTunesArtwork") {
		t.Errorf("the copy's files: %q", names)
	}
}

// TestIPAWaypoints: a waypoints app's stories are read too, and a fix
// file for them, of its strings too.
func TestIPAWaypoints(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{"lle.js": "", "strings_en.json": `{"ui_ok": "OK",}`, "strings_jp.json": `{"ui_ok": "Hai",}`}
	for name, src := range remoteApk(remoteApp, "1.0") {
		if base, ok := strings.CutPrefix(name, "assets/"); ok {
			files[strings.Replace(base, "_cn", "_jp", 1)] = src
		}
	}
	writeFiles(t, dir, map[string]string{
		"a.ipa":             ipaOf(t, "com.example.alicegate", files),
		"a.ipa.fix.ja.json": `{"lang": "ja", "fixes": [{"id": "W:Start#0", "en": "` + fp("Hello, Bob.") + `", "text": "Oi, Bob."}, {"id": "S:ui_ok", "en": "` + fp("OK") + `", "text": "Un"}]}`,
	})
	st, v := storyIn(t, filepath.Join(dir, "a.ipa"), "ja")
	if st == nil || !strings.Contains(st.Passages["Start"].Body, "Oi, Bob.") {
		t.Fatalf("not read, or not fixed: %+v", v)
	}
	if v.fix.counts.applied != 2 {
		t.Errorf("fixes: %+v", v.fix.counts)
	}
}

// TestIPASpeakers: an iPhone story's speakers are the tags its text
// names, two or more, but none that only style; and its extra story the
// one its later StoryTitle is for.
func TestIPASpeakers(t *testing.T) {
	src := ":: StoryTitle\nPicnic\n\n:: Start\n<ali>Hello, it's Alice.</ali>\nAlice waves. <i>Really.</i>\n<bob>Bob here.</bob>\nAnd Bob sits.\n<zz>Hm.</zz>\n[[End]]\n\n:: End\nTHE END\n\n" +
		":: Offer\n[[Pond]]\n\n:: StoryTitle\nThe Pond\n\n:: Pond\nA pond.\n"
	strs := map[string]string{"alice_upsell": "One more?", "alice_watch_upsell": "One more, on a watch?", "alice_upsell_button": "Go on"}
	_, derived := deriveIPA(t, src, strs)
	if want := [][2]string{{"ali", "Alice"}, {"bob", "Bob"}}; !slices.Equal(derived.Speakers, want) {
		t.Errorf("speakers %q", derived.Speakers)
	}
	if len(derived.Extras) != 1 || derived.Extras[0] != (story.Link{Text: "The Pond", Target: "Offer", Reply: "One more?"}) {
		t.Errorf("extras %+v", derived.Extras)
	}
	if _, derived = deriveIPA(t, strings.ReplaceAll(src, "Bob", "it"), nil); derived.Speakers != nil || derived.Extras != nil {
		t.Errorf("with one name: %+v", derived)
	}
}

// deriveIPA is what derive makes of src, an iPhone app's story, with
// strs its strings file.
func deriveIPA(t *testing.T, src string, strs map[string]string) (*story.Story, story.Derived) {
	t.Helper()
	st, err := story.Parse(strings.NewReader(src), "picnic")
	if err != nil {
		t.Fatal(err)
	}
	d, _ := derive(variant{strs: "strings_en.json", pkg: map[string][]byte{"strings_en.json": stringsJSON(strs)}, app: &pkgApp{iphone: true}}, st)
	return st, d
}

// TestMachJoined: only a whole text of the code that is the expression
// counts.
func TestMachJoined(t *testing.T) {
	re := `\[\[(.+)\]\] \| \[\[(.+)\]\]`
	for s, want := range map[string]bool{
		"":                     false,
		re:                     false, // cut short: no end
		re + "\x00":            true,
		"a\x00" + re + "\x00b": true,
		`\[\[(.+)\]\]` + "\x00" + ` \| \[\[(.+)\]\]` + "\x00":             false,
		strings.Repeat("a", maxPattern) + re + "\x00":                     true,
		`\[\[` + strings.Repeat("a", 2*maxPattern) + "\x00" + re + "\x00": true,
	} {
		if got := machJoined([]byte(s)); got != want {
			t.Errorf("%.40q: %t", s, got)
		}
	}
}

// TestDroppedInIPhone: a game's iPhone package beside its Android one is
// left out, whatever their names, and alone takes the game's id.
func TestDroppedInIPhone(t *testing.T) {
	dir := t.TempDir()
	ipa := ipaOf(t, "com.example2.alicepicnicaapl", ipaTwee())
	writeFiles(t, dir, map[string]string{"a.ipa": ipa, "b.apk": zipOf(t, remoteApk("com.example.alicepicnicgoog", "1.0"))})
	ds, notes := droppedIn(dir, nil)
	if len(ds) != 1 || ds[0].id != "alicepicnic" || filepath.Base(ds[0].path) != "b.apk" || len(notes) != 1 || !strings.Contains(notes[0], "a.ipa: left out: it is the iPhone app of the same game as b.apk") {
		t.Errorf("both: %+v, %q", ds, notes)
	}
	if err := os.Remove(filepath.Join(dir, "b.apk")); err != nil {
		t.Fatal(err)
	}
	if ds, notes = droppedIn(dir, nil); len(ds) != 1 || ds[0].id != "alicepicnic" || len(notes) != 0 {
		t.Errorf("alone: %+v, %q", ds, notes)
	}
}

// TestTranslationOver: a translation put beside a package takes the
// place of its own story in that language, untranslated lines in
// English; corrections only change it.
func TestTranslationOver(t *testing.T) {
	for kind, want := range map[string][2]string{"translation": {"Nichts mehr.", "Sandwiches for Bob."}, "corrections": {"Nichts mehr.", "Brote für Bob."}} {
		pkg := tweeGame(t, map[string]string{"StoryData_de.txt": strings.NewReplacer("All eaten.", "Alles weg.", "Sandwiches for", "Brote für").Replace(tweeSrc)})
		putFix(t, pkg, "de", kind, fixLine("T:End#0", "All eaten.", "Nichts mehr."))
		st, v := storyIn(t, pkg, "de")
		if st == nil {
			t.Fatal("no story")
		}
		if got := [2]string{strings.TrimSpace(st.Passages["End"].Body), strings.TrimSpace(strings.Split(st.Passages["Hamper"].Body, "\n")[0])}; got != want {
			t.Errorf("%s: %q", kind, got)
		}
		if filepath.Base(v.strs) != "strings_de.xml" {
			t.Errorf("%s: strings %q", kind, v.strs)
		}
	}
}
