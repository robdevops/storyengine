package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/axml/axmltest"
	"github.com/robdevops/storyengine/internal/chatcode/chattest"
	"github.com/robdevops/storyengine/internal/unity/unitytest"
	"github.com/robdevops/storyengine/story"
)

// inkFixes are fixes, of invented text, of the pieces of
// the garden's lines a play of one ending shows.
var inkFixes = strings.Join([]string{
	fixLine("T:happy#1", "Alice = See you", "Alice = Hasta luego"),
	fixLine("T:sad#0", "Alice = Bye then", "Alice = Pues adiós"),
	fixLine("S:presence-dozing", "Dozing", "Dormida"),
}, ",")

// inkLines is every line the story st plays, choice taken at
// each menu.
func inkLines(t *testing.T, st *story.Story, choice int) string {
	t.Helper()
	tr, err := st.Engine.Step(nil, story.EngineStart, story.Vars{})
	var out []string
	for range 100 {
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, joinTurn(tr))
		next := tr.Next
		if len(tr.Choices) > choice {
			next = tr.Choices[choice].Target
		}
		if tr.End || next == "" {
			break
		}
		tr, err = st.Engine.Step(tr.State, next, tr.Vars)
	}
	return strings.Join(out, "\n")
}

// TestInkTranslated: a translation of a compiled-ink story makes one in
// its language: its lines and strings in it, what it lacks in English,
// its pictures and clips the English one's, and the English as it was.
func TestInkTranslated(t *testing.T) {
	setAPKDir(t.TempDir())
	defer setAPKDir("")
	_, pkg := inkGame(t, t.TempDir())
	putFix(t, pkg, "es-419", "translation", inkFixes)
	st, v := storyIn(t, pkg, "es-419")
	if st == nil {
		t.Fatal("no story in es-419")
	}
	got := inkLines(t, st, 0)
	for _, want := range []string{"Hasta luego", "dormida", "Morning Bob"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in %q", want, got)
		}
	}
	if strings.Contains(got, "See you") {
		t.Errorf("English left: %q", got)
	}
	if n := strings.Join(st.Notes, "\n"); !strings.Contains(n, "translation es-419: 3 applied, 0 skipped") || !strings.Contains(n, "not translated, left in English") {
		t.Errorf("notes %q", st.Notes)
	}
	pics, sounds := st.Engine.Assets()
	if !slices.Equal(pics, []string{"assets/x/pics/beach.xnb"}) || !slices.Equal(sounds, []string{"assets/x/audio/en/hello_1.mp3"}) {
		t.Errorf("assets %q %q", pics, sounds)
	}
	if len(v.fix.files) != 0 {
		t.Error("the fixed parts are kept")
	}
	// On a cache hit the engine is built again from its configuration.
	conf, _, _ := storedInk(st.EngineConf)
	again := *st
	again.Engine = lazyInk(v, conf)
	if inkLines(t, &again, 0) != got {
		t.Error("built from its configuration, it plays otherwise")
	}
	if en, _ := storyIn(t, pkg, "en"); !strings.Contains(inkLines(t, en, 0), "See you") {
		t.Error("the English story is changed")
	}
	dir := t.TempDir()
	if out, code := slimOut("-v", pkg, "-o", dir); code != 0 || !strings.Contains(out, "1 fix files copied") {
		t.Fatalf("slim: %d\n%s", code, out)
	}
}

// TestInkFixSkips: a fix that would change a line's speaker or a
// direction to the app, of a line that isn't there, or whose English has
// changed is skipped; and a translation can be made from another of the
// package's languages.
func TestInkFixSkips(t *testing.T) {
	setAPKDir(t.TempDir())
	defer setAPKDir("")
	files := inkAPKFiles()
	fr := strings.Replace(talkPart("Bonjour Bob"), "Alice = See you", "Alice = À plus", 1)
	fr = strings.Replace(fr, `"^Alice = Bye then","\n"`, `"^Alice = Bon","\n","^Alice = Bonne nuit Bob","\n"`, 1)
	files["assets/x/ink/talk-fr.json"] = fr
	// The French note 2 has a trailing newline, the English none.
	files["assets/x/strings/strings-fr.json"] = strings.Replace(files["assets/x/strings/strings-fr.json"], `"Note 2"`, `"Note 2\n"`, 1)
	dir := filepath.Join(t.TempDir(), "garden")
	writeFiles(t, dir, map[string]string{"garden.apks": splitPackage(t, files, false)})
	pkg := filepath.Join(dir, "garden.apks")
	os.WriteFile(pkg+".fix.de.json", []byte(`{"lang": "de", "kind": "translation", "base": "fr", "fixes": [`+strings.Join([]string{
		fixLine("T:happy#0", "Alice = PLAY hello_1", "Alice = SPIEL hallo"), // code
		fixLine("T:happy#1", "Alice = See you", "Bob = Bis bald"),           // code
		fixLine("T:happy#1", "Alice = See you", "Alice = Bis bald"),
		fixLine("T:happy#1", "Alice = See you", "Alice = Zweimal"), // other
		fixLine("T:happy#9", "Alice = See you", "Alice = Mehr"),    // unknown
		fixLine("T:sad#0", "Alice = Bye then", "Alice = Weg"),      // the French has two lines: the English knot
		fixLine("S:note-1", "Note 9", "Notiz"),                     // changed
		fixLine("S:note-2", "Note 2", "Notiz zwei"),
		fixLine("W:happy#1", "Alice = See you", "Alice = Nein"), // unknown
	}, ",")+`]}`), 0o600)
	st, _ := storyIn(t, pkg, "de")
	if st == nil {
		t.Fatal("no story in de")
	}
	if n := strings.Join(st.Notes, "\n"); !strings.Contains(n, "translation de: 3 applied, 6 skipped (1 changed source, 2 unknown id, 2 code mismatch, 1 other); the rest as in the package's fr") {
		t.Errorf("notes %q", st.Notes)
	}
	if got := inkLines(t, st, 0); !strings.Contains(got, "Bis bald") || !strings.Contains(got, "Bonjour Bob") {
		t.Errorf("lines %q", got)
	}
}

// TestInkKnotSwap: in a translation made from another of the package's
// languages, a knot with another number of pieces of text there is the
// English one, with the fixes in it, if every piece that needs one has
// one and it fits in that language's story; else it stays that language's.
// Corrections never swap one.
func TestInkKnotSwap(t *testing.T) {
	setAPKDir(t.TempDir())
	defer setAPKDir("")
	bye := func(items ...any) string { // the story, its knot sad items
		s := inkPart([]any{"Alice = Morning Bob", inkMenu{{"Coffee", []any{inkGo("happy")}}, {"Tea", []any{"Bob = Tea, please", inkGo("sad")}}}},
			map[string][]any{"happy": {"Alice = See you", []any{"end"}}, "sad": items, "lexicon": inkLexicon()}, [][2]any{{"today", 0}, {"coins", 10}})
		return s
	}
	end := []any{"end"}
	menu := inkMenu{{"Wave", []any{end}}, {"\u2615", []any{"Bob = One cup", "Alice = Two for me", end}}}
	en := bye("Alice = Bye then", "Alice = Sleep well", menu)
	frItems := []any{"Alice = Bonne nuit", inkMenu{{"Salut", []any{end}}}}
	fixes := []string{
		fixLine("T:happy#0", "Alice = See you", "Alice = Bis bald"),
		fixLine("T:sad#0", "Alice = Bye then", "Alice = Also tschüss"),
		fixLine("T:sad#1", "Alice = Sleep well", "Alice = Schlaf \"gut\""),
		fixLine("T:sad#2", "Wave", "Winken"),
		fixLine("T:sad#4", "Bob = One cup", "Bob = Eine Tasse"),
		fixLine("T:sad#5", "Alice = Two for me", "Alice = Zwei für mich"),
	}
	stitched := func(stitch string, items ...any) string {
		var doc map[string]any
		if err := json.Unmarshal([]byte(bye(items...)), &doc); err != nil {
			t.Fatal(err)
		}
		root := doc["root"].([]any)
		sad := root[len(root)-1].(map[string]any)["sad"].([]any)
		sad[len(sad)-1] = map[string]any{stitch: append(inkItems([]any{"Alice = Out by the pond", end}), nil)}
		b, _ := json.Marshal(doc)
		return string(b)
	}
	toStitch := inkGo("sad.pond")
	pond := fixLine("T:sad#1", "Alice = Out by the pond", "Alice = Am Teich")
	const swapped, kept = "Also tschüss", "Bonne nuit"
	for _, c := range []struct {
		name    string
		en, fr  string
		kind    string
		fixes   []string
		counts  fixCounts
		has, no string // of the lines played, tea taken
	}{
		{"whole", en, bye(frItems...), "translation", fixes, fixCounts{applied: 6}, swapped, kept},
		{"a second fix, and one of the code", en, bye(frItems...), "translation",
			append([]string{fixLine("T:sad#1", "Alice = Sleep well", "Bob = Schlaf gut")}, append(slices.Clone(fixes), fixes[1])...),
			fixCounts{applied: 6, code: 1, other: 1}, swapped, kept},
		{"one missing", en, bye(frItems...), "translation", fixes[:5], fixCounts{applied: 1, other: 4}, kept, swapped},
		{"one not usable", en, bye(frItems...), "translation", append(slices.Clone(fixes[:5]), fixLine("T:sad#5", "Alice = Two for me", "Bob = Zwei")),
			fixCounts{applied: 1, other: 5}, kept, swapped},
		{"one changed", en, bye(frItems...), "translation", append(slices.Clone(fixes[:5]), fixLine("T:sad#5", "Alice = Three for me", "Alice = Drei")),
			fixCounts{applied: 1, changed: 1, other: 4}, kept, swapped},
		{"corrections", en, bye(frItems...), "corrections", fixes, fixCounts{applied: 1, other: 5}, kept, swapped},
		{"corrections by the French's own pieces", en, bye(frItems...), "corrections", []string{
			fixLine("O:sad#0", "Alice = Bonne nuit", "Alice = Dors bien"),
			fixLine("O:sad#0", "Alice = Bonne nuit", "Alice = Encore"),     // other: a second
			fixLine("O:sad#1", "Coucou", "Ciao"),                           // changed
			fixLine("O:sad#1", "Salut", "Bob = Salut"),                     // code
			fixLine("O:sad#9", "Salut", "Ciao"),                            // unknown
			fixLine("O:happy#0", "Alice = See you", "Alice = À plus tard"), // other: T names it
		}, fixCounts{applied: 1, changed: 1, unknown: 1, code: 1, other: 2}, "Dors bien", kept},
		{"a translation has no own pieces", en, bye(frItems...), "translation", append(slices.Clone(fixes), fixLine("O:sad#0", "Alice = Bonne nuit", "Alice = Weg")),
			fixCounts{applied: 6, other: 1}, swapped, "Weg"},
		{"a way out not there", strings.Replace(en, `"sad":[`, `"nook":["end",null],"sad":["ev",0,"/ev",{"->":"nook","c":true},`, 1), bye(frItems...),
			"translation", fixes, fixCounts{applied: 1, other: 5}, kept, swapped},
		{"a string kept, another there", bye("Alice = Bye then", []any{"ev", "str", "^mint", "/str", "/ev", map[string]any{"temp=": "tea"}}, end),
			bye("Alice = Bonne nuit", []any{"ev", "str", "^menthe", "/str", "/ev", map[string]any{"temp=": "tea"}}, "Alice = Oui", end),
			"translation", fixes[:2], fixCounts{applied: 1, other: 1}, kept, swapped},
		{"stitches", stitched("pond", "Alice = Bye then", toStitch), stitched("pond", "Alice = Bonne nuit", "Alice = Oui", toStitch),
			"translation", []string{fixes[1], pond}, fixCounts{applied: 2}, "Am Teich", kept},
		{"a stitch the rest leads to, not there", bye("Alice = Bye then", end),
			strings.Replace(stitched("pond", "Alice = Bonne nuit", toStitch), `"happy":[`, `"happy":["ev",0,"/ev",{"->":"sad.pond","c":true},`, 1),
			"translation", fixes[1:2], fixCounts{other: 1}, kept, swapped},
	} {
		files := inkAPKFiles()
		files["assets/x/ink/talk-en.json"], files["assets/x/ink/talk-fr.json"] = c.en, c.fr
		dir := filepath.Join(t.TempDir(), "garden")
		writeFiles(t, dir, map[string]string{"garden.apks": splitPackage(t, files, false)})
		pkg := filepath.Join(dir, "garden.apks")
		lang, base := "de", `, "base": "fr"`
		if c.kind == "corrections" {
			lang, base = "fr", ""
		}
		os.WriteFile(pkg+".fix."+lang+".json", []byte(`{"lang": "`+lang+`", "kind": "`+c.kind+`"`+base+`, "fixes": [`+strings.Join(c.fixes, ",")+`]}`), 0o600)
		st, v := storyIn(t, pkg, lang)
		if st == nil {
			t.Fatalf("%s: no story", c.name)
		}
		if v.fix.apply(); v.fix.broken != "" || v.fix.counts != c.counts || v.fix.missing != 0 {
			t.Errorf("%s: %+v, missing %d %s, want %+v", c.name, v.fix.counts, v.fix.missing, v.fix.broken, c.counts)
		}
		got := inkLines(t, st, 1)
		if !strings.Contains(got, c.has) || strings.Contains(got, c.no) {
			t.Errorf("%s: lines %q", c.name, got)
		}
		if c.name == "whole" && (!strings.Contains(got, `Schlaf "gut"`) || !strings.Contains(got, "Zwei für mich")) {
			t.Errorf("lines %q", got)
		}
	}
}

// TestInkKnots: a knot's pieces of text are counted through its weave,
// blank ones left out; a string the story computes with is no text to
// translate, one it shows, a choice's or one printed, is; and a knot
// named in two parts is neither's.
func TestInkKnots(t *testing.T) {
	str := func(s string) []any { return []any{"str", "^" + s, "/str"} }
	ops := slices.Concat([]any{"ev"}, str("mint"), []any{map[string]any{"VAR=": "tea", "re": true}}, // kept
		str("green"), []any{map[string]any{"VAR?": "tea"}, "==", map[string]any{"->": "end", "c": true}, "/ev"}, // compared
		[]any{"ev"}, str("Shown."), []any{"out", "/ev", "#", "^mood: calm", "/#"},
		[]any{"ev"}, str("Take it"), str("[Pour the mint]"), []any{1, "/ev", map[string]any{"*": ".^.c-0", "flg": 7}}) // start, only, condition
	parts := map[string]string{
		"a": inkPart(nil, map[string][]any{"tea": {"One", " ", ops, []any{[]any{"^Deep", nil}}}, "both": {"A"}}, nil),
		"b": inkPart(nil, map[string][]any{"both": {"B"}}, nil),
	}
	knots, err := inkKnots([]string{"a", "b"}, func(p string) ([]byte, error) { return []byte(parts[p]), nil }, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := slices.Collect(maps.Keys(knots)); !slices.Equal(got, []string{"tea"}) {
		t.Fatalf("knots %q", got)
	}
	want := []struct {
		text  string
		value bool
	}{{"One", false}, {"mint", true}, {"green", true}, {"Shown.", false}, {"mood: calm", true}, {"Take it", false}, {"[Pour the mint]", false}, {"Deep", false}}
	k := knots["tea"]
	if len(k.texts) != len(want) {
		t.Fatalf("%d texts", len(k.texts))
	}
	for i, w := range want {
		if s, _ := k.text(i); s != w.text || k.texts[i].value != w.value {
			t.Errorf("%d: %q %v, want %v", i, s, k.texts[i].value, w)
		}
	}
}

// gardenZip writes the garden game of gardenFiles, zipped, its data
// folder at data, with more files, and is its path.
func gardenZip(t *testing.T, data string, more map[string][]byte) string {
	t.Helper()
	files := gardenAt(data)
	maps.Copy(files, more)
	p := filepath.Join(t.TempDir(), "garden", "game.zip")
	writeTree(t, filepath.Dir(p), map[string][]byte{"game.zip": zipBytes(t, files, true)})
	return p
}

// gardenFixes are fixes of the garden's lines, an answer and a
// speaker's name.
var gardenFixes = strings.Join([]string{
	fixLine("S:d1/hello", "Hello, Bob.", "Hallo, Bob."),
	fixLine("S:d1/gate", "I open the gate.", "Ich öffne das Tor."),
	fixLine("S:d1/card", "A card for you.", "Eine Karte für dich."),
	fixLine("S:who/alice", "Alice", "Alicia"),
}, ",")

// TestTermsTranslated: a translation of a game of I2 terms makes a story
// in its language by its terms' keys, from the English, or the language
// it names as its base.
func TestTermsTranslated(t *testing.T) {
	resetCanvasGames(t)
	pkg := glueAPK(t, t.TempDir(), "alice", glueLangs("en", "de"))
	putFix(t, pkg, "fr", "translation", fixLine("S:Tag1/hello", "Hello, Bob.", "Salut, Bob.")+","+
		fixLine("S:Tag1/answer", "Hi, Alice.", "Salut, <b>Alice</b>.")+","+fixLine("S:Tag1/none", "Hi, Alice.", "Rien."))
	st, _ := storyIn(t, pkg, "fr")
	if st == nil || !storyHas(st, "Salut, Bob.") || !storyHas(st, "Hi, Alice.") || storyHas(st, "Hello, Bob.") {
		t.Fatalf("no story in fr, or not its text: %v", st)
	}
	if n := strings.Join(st.Notes, "\n"); !strings.Contains(n, "translation fr: 1 applied, 2 skipped (0 changed source, 1 unknown id, 1 code mismatch, 0 other); 2 texts not translated") {
		t.Errorf("notes %q", st.Notes)
	}
	os.WriteFile(pkg+".fix.es.json", []byte(`{"lang": "es", "kind": "translation", "base": "de", "fixes": [`+
		fixLine("S:Tag1/hello", "Hello, Bob.", "Hola, Bob.")+`]}`), 0o600)
	if st, _ = storyIn(t, pkg, "es"); st == nil || !storyHas(st, "Hola, Bob.") || !storyHas(st, glueTexts["de"][2]) {
		t.Error("no story in es made from the German")
	}
}

// TestChatNoFixes: a chat game whose story is its code has no names for
// its lines, so a fix file beside it is of no use, and check says why.
func TestChatNoFixes(t *testing.T) {
	files := chatFiles("Alice at the Gate_Data", chattest.Options{Chapters: 2})
	pkg := filepath.Join(t.TempDir(), "chat", "game.zip")
	writeTree(t, filepath.Dir(pkg), map[string][]byte{"game.zip": zipBytes(t, files, true)})
	putFix(t, pkg, "de", "translation", fixLine("S:one", "Hello", "Hallo"))
	if out, code := checkOut("-v", pkg); code == 0 || !strings.Contains(out, "(de): no fix file can be used: "+errNoKeys.Error()) {
		t.Errorf("%d\n%s", code, out)
	}
}

// TestFixStampKeyed: fixstamp fills in the English of the ids of
// compiled ink and of Unity builds.
func TestFixStampKeyed(t *testing.T) {
	setAPKDir(t.TempDir())
	defer setAPKDir("")
	resetCanvasGames(t)
	_, ink := inkGame(t, t.TempDir())
	for _, c := range []struct{ pkg, id, en string }{
		{ink, "T:happy#1", "Alice = See you"},
		{ink, "S:presence-dozing", "Dozing"},
		{gardenZip(t, gardenData, nil), "S:d1/gate", "I open the gate."},
		{glueAPK(t, t.TempDir(), "alice", glueLangs("en")), "S:Tag1/hello", "Hello, Bob."},
	} {
		path := putFix(t, c.pkg, "de", "translation", `{"id": "`+c.id+`", "text": "x"}, {"id": "S:no such", "text": "x"}`)
		var out bytes.Buffer
		if code := fixStamp([]string{c.pkg, path}, &out); code != 0 || !strings.Contains(out.String(), "1 stamped, 0 already up to date, 1 unknown id") {
			t.Errorf("%s: %d %s", c.id, code, out.String())
		}
		if b, _ := os.ReadFile(path); !strings.Contains(string(b), fp(c.en)) {
			t.Errorf("%s: not its English's fingerprint", c.id)
		}
	}
}

// TestFixStampOwn: an O id's fingerprint is of the text in the file's own
// language, not the English one's.
func TestFixStampOwn(t *testing.T) {
	setAPKDir(t.TempDir())
	defer setAPKDir("")
	files := inkAPKFiles()
	files["assets/x/ink/talk-fr.json"] = strings.Replace(files["assets/x/ink/talk-fr.json"], `"^Alice = Bye then","\n"`, `"^Alice = Bon","\n","^Alice = Bonne nuit Bob","\n"`, 1)
	pkg := filepath.Join(t.TempDir(), "garden.apks")
	writeFiles(t, filepath.Dir(pkg), map[string]string{"garden.apks": splitPackage(t, files, false)})
	for lang, want := range map[string]string{"fr": "1 stamped, 0 already up to date, 1 unknown id", "de": "0 stamped, 0 already up to date, 2 unknown id"} {
		path := putFix(t, pkg, lang, "corrections", `{"id": "O:sad#1", "text": "x"}, {"id": "O:sad#9", "text": "x"}`)
		var out bytes.Buffer
		if fixStamp([]string{pkg, path}, &out); !strings.Contains(out.String(), want) {
			t.Errorf("%s: %s", lang, out.String())
		}
		if b, _ := os.ReadFile(path); lang == "fr" && !strings.Contains(string(b), fp("Alice = Bonne nuit Bob")) {
			t.Error("not the French's fingerprint")
		}
	}
}

// macInfo is a macOS app's Info.plist of app id.
func macInfo(id string) []byte {
	return []byte(`<?xml version="1.0" encoding="UTF-8"?><plist version="1.0"><dict><key>CFBundleIdentifier</key><string>` + id +
		`</string><key>CFBundleShortVersionString</key><string>1.2</string><key>CFBundleVersion</key><string>7</string></dict></plist>`)
}

// TestUnityDownloads: a Unity build in a package is told by its app's id
// and version, an Android build's manifest's or a macOS app's own
// Info.plist's, so a translation listed for it is downloaded; a slim
// copy keeps that file.
func TestUnityDownloads(t *testing.T) {
	const mac = "Alice at the Gate.app/Contents/"
	manifest := axmltest.Tree(axmltest.Element{Name: "manifest", Attrs: []axmltest.Attr{
		{Name: "package", Type: 0x03, Str: remoteApp},
		{Res: 0x0101021b, Type: 0x10, Data: 7},
		{Res: 0x0101021c, Type: 0x03, Str: "1.2"},
	}})
	for _, c := range []struct {
		platform, data string
		more           map[string][]byte
	}{
		{"macos", mac + "Resources/Data", map[string][]byte{mac + "Info.plist": macInfo(remoteApp), mac + "Plugins/a.bundle/Contents/Info.plist": macInfo("org.example.plugin")}},
		{"android", "assets/bin/Data", map[string][]byte{"AndroidManifest.xml": manifest}},
		{"", gardenData, map[string][]byte{"Info.plist": macInfo(remoteApp)}},
	} {
		pkg := gardenZip(t, c.data, c.more)
		want := appMeta{}
		if c.platform != "" {
			want = appMeta{platform: c.platform, id: remoteApp, version: "1.2", build: "7"}
		}
		if got := unityMeta(pkg + "!" + c.data); got != want {
			t.Errorf("%s: %+v", c.data, got)
		}
		entry := map[string]any{"path": "a/translation.de.json", "kind": "translation", "lang": "de", "packages": []map[string]any{
			{"platform": cmp.Or(c.platform, "macos"), "id": remoteApp, "version": "1.2", "build": "7", "applied": 4, "made_against": true}}}
		site := remoteSite(t, map[string]string{"a/translation.de.json": `{"lang": "de", "kind": "translation", "fixes": [` + gardenFixes + `]}`}, entry)
		site.use(t, nil)
		st, _ := storyIn(t, pkg, "de")
		if (st != nil) != (c.platform != "") || st != nil && !strings.Contains(inkLines(t, st, 0), "Hallo, Bob.") {
			t.Errorf("%s: story in de %v", c.data, st != nil)
		}
		if c.platform == "" {
			continue
		}
		dir := t.TempDir()
		if out, code := slimOut(pkg, "-o", dir); code != 0 {
			t.Fatalf("%s: slim %d\n%s", c.data, code, out)
		}
		if got := unityMeta(filepath.Join(dir, "game.slim.zip") + "!" + c.data); got != want {
			t.Errorf("%s: its slim copy: %+v", c.data, got)
		}
	}
}

// playerZip is the garden game's build for a computer, made by Alice
// Bob, with its data folder at data, the files beside beside it, and the
// version given; "" for a build whose version isn't certain.
func playerZip(t *testing.T, data, version string, beside ...string) string {
	t.Helper()
	g := gardenGraph("")
	g.Player = &unitytest.PlayerSettings{Company: "Alice Bob", Product: "Alice at the Gate", Version: version}
	files := gardenAt(data)
	files[data+"/"+unityManager] = gardenBuilt(g)[unityManager]
	for _, name := range beside {
		files[path.Join(path.Dir(data), name)] = []byte("program")
	}
	p := filepath.Join(t.TempDir(), "garden", "game.zip")
	writeTree(t, filepath.Dir(p), map[string][]byte{"game.zip": zipBytes(t, files, true)})
	return p
}

// TestPlayerDownloads: a zipped Windows or Linux build is told by its
// player settings and the files beside its data folder, so a translation
// listed for it is downloaded, one for another version if its own isn't
// certain; its slim copy is told the same. How packages are grouped, by
// readAppMeta, knows nothing of it.
func TestPlayerDownloads(t *testing.T) {
	const id = "com.Alice-Bob.Alice-at-the-Gate"
	for _, c := range []struct {
		name, data, version, want string
		beside                    []string
	}{
		{"Linux", "Garden/Garden_Data", "1.2", "linux", []string{"Garden.x86_64"}},
		{"Linux, its player", "Garden_Data", "1.2", "linux", []string{"Garden", "UnityPlayer.so"}},
		{"Linux, 32-bit, no version", "Garden_Data", "first", "linux", []string{"Garden.x86"}},
		{"Windows", "Garden./Garden._Data", "1.2", "windows", []string{"Garden..exe", "UnityPlayer.dll"}},
		{"Windows, no version", "Garden_Data", "", "windows", []string{"Garden.EXE"}},
		{"both", "Garden_Data", "1.2", "", []string{"Garden.exe", "Garden.x86_64"}},
		{"neither", "Garden_Data", "1.2", "", []string{"readme.txt", "more/Garden.exe"}},
		{"no such data folder", "Garden/Data", "1.2", "", []string{"Garden.exe"}},
	} {
		pkg := playerZip(t, c.data, c.version, c.beside...)
		want := appMeta{}
		if c.want != "" {
			want = appMeta{platform: c.want, id: id}
			if c.version == "1.2" {
				want.version = "1.2"
			}
		}
		if got := unityMeta(pkg + "!" + c.data); got != want {
			t.Errorf("%s: %+v", c.name, got)
		}
		if got := readAppMeta(pkg); got != (appMeta{}) {
			t.Errorf("%s: readAppMeta gives %+v", c.name, got)
		}
		made := "1.2"
		if want.version == "" {
			made = "1.1"
		}
		entry := map[string]any{"path": "a/translation.de.json", "kind": "translation", "lang": "de", "packages": []map[string]any{
			{"platform": cmp.Or(c.want, "windows"), "id": id, "version": made, "applied": 4, "made_against": true}}}
		site := remoteSite(t, map[string]string{"a/translation.de.json": `{"lang": "de", "kind": "translation", "fixes": [` + gardenFixes + `]}`}, entry)
		site.use(t, nil)
		st, _ := storyIn(t, pkg, "de")
		if (st != nil) != (c.want != "") || st != nil && !strings.Contains(inkLines(t, st, 0), "Hallo, Bob.") {
			t.Errorf("%s: story in de %v", c.name, st != nil)
		}
		if c.want == "" {
			continue
		}
		dir := t.TempDir()
		if out, code := slimOut(pkg, "-o", dir); code != 0 {
			t.Fatalf("%s: slim %d\n%s", c.name, code, out)
		}
		if got := unityMeta(filepath.Join(dir, "game.slim.zip") + "!" + c.data); got != want {
			t.Errorf("%s: its slim copy: %+v", c.name, got)
		}
	}
}

// TestDefaultAppID: the id is as Unity makes it, by the version of Unity,
// and none where that isn't certain.
func TestDefaultAppID(t *testing.T) {
	for _, c := range []struct{ company, product, unity, want string }{
		{"Alice", "Gate2", "", "com.Alice.Gate2"},
		{"Alice", "Gate2", "6000.0.1f1", "com.Alice.Gate2"},
		{"Alice & Bob", "The Gate.", "2019.1.0f2", "com.AliceBob.TheGate"},
		{"Alice-Bob", "Gate_2", "2020.3.40f1", "com.AliceBob.Gate2"},
		{"Alice", "Gâte", "2020.3.40f1", ""},
		{"Alice Bob", "The Gate", "2022.3.4f1", "com.Alice-Bob.The-Gate"},
		{"Alice Bob", "The Gate", "2021.1.0f1", ""},
		{"Alice Bob", "The Gate", "", ""},
		{"Alice Bob", "The  Gate", "2022.3.4f1", ""},
		{"Alice", "The Gate!", "2022.3.4f1", ""},
		{"Alice", "…", "2019.1.0f2", ""},
	} {
		if got := defaultAppID(c.company, c.product, c.unity); got != c.want {
			t.Errorf("%q, %q, Unity %q: %q, want %q", c.company, c.product, c.unity, got, c.want)
		}
	}
}
