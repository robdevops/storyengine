package main

import (
	"archive/zip"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/machocode/machtest"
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

// TestIPhoneBeside: a game's iPhone package beside its Android one is no
// error: check says why it is left out and passes, and the log says so.
// In a game's folder the Android one is read too, whatever their names,
// with the folder's ids; the order by name stays for other packages, and
// the iPhone one is read when the Android one has no story.
func TestIPhoneBeside(t *testing.T) {
	const why = "left out: it is the iPhone app of the same game as b.apk"
	ipa := ipaOf(t, "com.example2.alicepicnicaapl", ipaTwee())
	droid := remoteApk("com.example.alicepicnicgoog", "1.0")
	apk := zipOf(t, droid)
	for folder, id := range map[string]string{"": "alicepicnic_en", "outing": "outing_en"} {
		r := newRig(t, nil)
		dir := filepath.Join(r.dir, "stories", folder)
		writeFiles(t, dir, map[string]string{"a.ipa": ipa, "b.apk": apk})
		r.restart(nil)
		if line := filepath.Join(folder, "a.ipa") + ": " + why; r.s.stories[id] == nil || strings.Count(r.logs.String(), line) != 1 {
			t.Errorf("folder %q: story %v, log\n%s", folder, r.s.stories[id] != nil, r.logs)
		}
		path := filepath.Join(dir, "a.ipa")
		if out, code := checkOut("-q", path); code != 0 || !strings.HasPrefix(out, path+": "+why+"\n") || strings.Contains(out, "no story in it") || strings.Contains(out, "error") {
			t.Errorf("check %s: %d, %q", path, code, out)
		}
	}

	noStory := map[string]string{"assets/picture.bin": "none"}
	for n, b := range droid {
		if !strings.HasPrefix(n, "assets/") {
			noStory[n] = b
		}
	}
	other := zipOf(t, remoteApk("com.example.bobpicnic", "1.0"))
	for _, c := range []struct {
		name  string
		files map[string]string
		read  string
	}{
		{"the same game", map[string]string{"a.ipa": ipa, "b.apk": apk}, "b.apk"},
		{"two Android ones", map[string]string{"a.ipa": ipa, "b.apk": apk, "c.apk": apk}, "b.apk"},
		{"another game's", map[string]string{"a.ipa": ipa, "b.apk": other}, "a.ipa"},
		{"another game's first", map[string]string{"a.apk": other, "b.ipa": ipa, "c.apk": apk}, "a.apk"},
		{"no story in the Android one", map[string]string{"a.ipa": ipa, "b.apk": zipOf(t, noStory)}, "a.ipa"},
		{"Android ones only", map[string]string{"a.apk": apk, "b.apk": apk}, "a.apk"},
	} {
		dir := filepath.Join(t.TempDir(), "picnic")
		writeFiles(t, dir, c.files)
		vs, notes := scanFolder(dir)
		if len(vs) == 0 || filepath.Base(vs[0].archive) != c.read || !strings.HasPrefix(vs[0].id, "picnic_") {
			t.Errorf("%s: %d stories, notes %q", c.name, len(vs), notes)
		}
		if got := slices.ContainsFunc(notes, isIPhoneBesideNote); got != (c.read == "b.apk") {
			t.Errorf("%s: notes %q", c.name, notes)
		}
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

// ipaWith is an iPhone package of ipaTwee's story whose executable is code.
func ipaWith(t *testing.T, app string, code []byte) string {
	t.Helper()
	files := ipaTwee()
	files["Picnic"] = string(code)
	return ipaOf(t, app, files)
}

// arm64Code is an executable with 64-bit code, encrypted or not.
func arm64Code(encrypted bool) []byte {
	f := machtest.File{Encrypted: encrypted}
	f.Func().Ret()
	return f.Bytes()
}

// TestIPA32Bit: an iPhone app with 32-bit code only is refused, in one
// plain line, by check, slim, playthrough and the server, as is a slim
// copy of one with its executable; one with 64-bit code too, one
// encrypted, and one or a slim copy whose executable isn't there, are read.
func TestIPA32Bit(t *testing.T) {
	const app = "com.example.alicepicnicaapl"
	arm := machtest.Only32()
	bare := ipaTwee()
	delete(bare, "Picnic")
	renamed := ipaTwee()
	delete(renamed, "Picnic")
	renamed["Tea"] = string(arm)
	renamed["Info.plist"] = strings.Replace(ipaInfoOf(app, "1.0", "1"), "<dict>", "<dict><key>CFBundleExecutable</key><string>Tea</string>", 1)
	slim := func(code string) string {
		files := map[string]string{"Info.plist": ipaInfoOf(app, "1.0", "1"), "assets/StoryData_en.txt": tweeSrc}
		if code != "" {
			files["app.macho"] = code
		}
		return zipOf(t, files)
	}
	apk := remoteApk("com.example.alicepicnicgoog", "1.0")
	apk["app.macho"] = string(arm)
	for _, c := range []struct {
		name, file, pkg string
		refused         bool
	}{
		{"32-bit", "a.ipa", ipaWith(t, app, arm), true},
		{"32-bit, in a file for several", "a.ipa", ipaWith(t, app, machtest.Fat(arm)), true},
		{"32-bit, its executable by another name", "a.ipa", ipaOf(t, app, renamed), true},
		{"a slim copy of a 32-bit one", "a.slim.zip", slim(string(arm)), true},
		{"both", "a.ipa", ipaWith(t, app, machtest.Fat(arm, arm64Code(false))), false},
		{"both, encrypted", "a.ipa", ipaWith(t, app, machtest.Fat(arm, arm64Code(true))), false},
		{"64-bit, encrypted", "a.ipa", ipaWith(t, app, arm64Code(true)), false},
		{"no executable", "a.ipa", ipaOf(t, app, bare), false},
		{"a slim copy with no executable", "a.slim.zip", slim(""), false},
		{"an Android app", "a.apk", zipOf(t, apk), false},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			pkg := filepath.Join(dir, c.file)
			writeFiles(t, dir, map[string]string{c.file: c.pkg})
			vs, notes := packageVariants(pkg)
			line := pkg + ": a 32-bit iPhone app: storyengine needs a 64-bit one"
			if !c.refused {
				if len(vs) == 0 || slices.ContainsFunc(notes, isRefusedNote) {
					t.Errorf("%d stories, notes %q", len(vs), notes)
				}
				return
			}
			if len(vs) != 0 || !slices.Equal(notes, []string{line}) {
				t.Errorf("%d stories, notes %q", len(vs), notes)
			}
			for _, path := range []string{pkg, dir} {
				if out, code := checkOut("-q", "-v", path); out != line+"\n" || code != 1 {
					t.Errorf("check %s: %d, %q", path, code, out)
				}
				var out, errs strings.Builder
				if code := playthrough([]string{path, "-runs", "1", "-q"}, &out, &errs); out.String() != line+"\n" || code != 1 {
					t.Errorf("playthrough %s: %d, %q", path, code, out.String())
				}
			}
			var out strings.Builder
			if code := slimOne(pkg, filepath.Join(dir, "copy.zip"), slimFlags{}, &out, nil); code != 1 || !strings.Contains(out.String(), only32Text) {
				t.Errorf("slim: %d, %q", code, out.String())
			}
			if _, err := os.Stat(filepath.Join(dir, "copy.zip")); err == nil {
				t.Error("a slim copy written")
			}
		})
	}
}

// TestIPA32BitBeside: a 32-bit iPhone app beside a package of the same
// game that is read takes nothing from it, whatever their names and in a
// game's folder too: neither its place nor its id. A reload says it again.
func TestIPA32BitBeside(t *testing.T) {
	const app = "com.example.alicepicnicaapl"
	old := ipaWith(t, app, machtest.Only32())
	oldCopy := zipOf(t, map[string]string{"Info.plist": ipaInfoOf(app, "1.0", "1"), "assets/StoryData_en.txt": tweeSrc, "app.macho": string(machtest.Only32())})
	for name, pkg := range map[string]string{"b.ipa": ipaWith(t, app, arm64Code(false)), "b.apk": zipOf(t, remoteApk("com.example.alicepicnicgoog", "1.0"))} {
		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{"a.ipa": old, "a.slim.zip": oldCopy, name: pkg})
		want := []string{filepath.Join(dir, "a.ipa") + ": " + only32Text, filepath.Join(dir, "a.slim.zip") + ": " + only32Text}
		if ds, notes := droppedIn(dir, nil); len(ds) != 1 || filepath.Base(ds[0].path) != name || ds[0].id != "alicepicnic" || !slices.Equal(notes, want) {
			t.Errorf("%s: %+v, %q", name, ds, notes)
		}
		if vs, notes := scanFolder(dir); len(vs) == 0 || filepath.Base(vs[0].archive) != name || !slices.Equal(notes[:min(2, len(notes))], want) {
			t.Errorf("%s, a game's folder: %d stories, %q", name, len(vs), notes)
		}
	}

	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	writeFiles(t, stories, map[string]string{"a.ipa": old})
	r.restart(nil)
	line := "a.ipa: " + only32Text
	if r.s.stories["alicepicnic_en"] != nil || strings.Count(r.logs.String(), line) != 1 {
		t.Errorf("alone: log\n%s", r.logs)
	}
	writeFiles(t, stories, map[string]string{"b.ipa": ipaWith(t, app, arm64Code(false))})
	if n, err := r.s.reload(); err != nil || n != 2 || r.s.stories["alicepicnic_en"] == nil || strings.Count(r.logs.String(), line) != 2 {
		t.Errorf("reload: %d, %v, log\n%s", n, err, r.logs)
	}
}
