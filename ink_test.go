package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/robdevops/storyengine/internal/arsc/arsctest"
	"github.com/robdevops/storyengine/internal/axml/axmltest"
	"github.com/robdevops/storyengine/internal/ink"
	"github.com/robdevops/storyengine/story"
)

// The compiled-ink fixtures: invented chat stories written as compiled
// ink JSON, in directive set A. Alice texts, Bob reads. The story part
// has a lexicon knot no play reaches, which teaches the host the set's
// heads, status words and speakers; an intro part, with no choice, plays
// first.

// inkMenu is a menu of choice-only choices.
type inkMenu []inkChoice

type inkChoice struct {
	text string
	body []any
}

// inkItems turns items into ink content: a string is a line, an inkMenu a
// container of choices, a []any raw tokens.
func inkItems(in []any) []any {
	var out []any
	for _, it := range in {
		switch v := it.(type) {
		case string:
			out = append(out, "^"+v, "\n")
		case inkMenu:
			c := []any{}
			named := map[string]any{}
			for i, ch := range v {
				name := fmt.Sprintf("c-%d", i)
				c = append(c, "ev", "str", "^"+ch.text, "/str", "/ev", map[string]any{"*": ".^." + name, "flg": 20})
				named[name] = append(inkItems(ch.body), map[string]any{"#f": 5})
			}
			out = append(out, append(c, named))
		case []any:
			out = append(out, v...)
		default:
			panic(fmt.Sprintf("item %T", it))
		}
	}
	return out
}

// inkPart is a compiled ink part: root, then its knots and its globals.
func inkPart(root []any, knots map[string][]any, globals [][2]any) string {
	r := append(inkItems(root), "done")
	named := map[string]any{"#f": 1}
	for k, v := range knots {
		named[k] = append(inkItems(v), nil)
	}
	if len(globals) > 0 {
		decl := []any{"ev"}
		for _, g := range globals {
			decl = append(decl, g[1], map[string]any{"VAR=": g[0]})
		}
		named[ink.GlobalDeclName] = append(decl, "/ev", "end", nil)
	}
	b, err := json.Marshal(map[string]any{"inkVersion": 21, "root": append(r, named), "listDefs": map[string]any{}})
	if err != nil {
		panic(err)
	}
	return string(b)
}

// inkShow prints a global after a text.
func inkShow(prefix, v string) []any {
	return []any{"^" + prefix, "ev", map[string]any{"VAR?": v}, "out", "/ev", "\n"}
}

// inkLess subtracts c from a global.
func inkLess(v string, c int) []any {
	return []any{"ev", map[string]any{"VAR?": v}, c, "-", "/ev", map[string]any{"VAR=": v, "re": true}}
}

// inkBranch diverts to knot when v op c holds.
func inkBranch(v, op string, c int, knot string) []any {
	return []any{"ev", map[string]any{"VAR?": v}, c, op, "/ev", map[string]any{"->": knot, "c": true}}
}

func inkGo(knot string) []any { return []any{map[string]any{"->": knot}} }

// inkLexicon teaches the host set A: enough uses of every head in its
// place, the status words and the speaker convention.
func inkLexicon() []any {
	var items []any
	add := func(n int, tpl string) {
		for i := range n {
			items = append(items, strings.ReplaceAll(tpl, "{i}", fmt.Sprint(i)))
		}
	}
	add(40, "Alice = Hello number {i}")
	add(14, "Bob = Fine number {i}")
	add(3, "PAUSE 10m DOZING")
	add(3, "PAUSE 5m ERRAND")
	add(4, "PAUSE 20s")
	add(20, "CLOCK 7:05")
	add(20, "Alice = SHOW beach")
	add(6, "Alice = PLAY hello_1")
	add(6, "Alice = TYPING 2000")
	add(3, "TUNE 3")
	add(2, "TUNE HUSH")
	m := inkMenu{}
	for i := range 4 {
		m = append(m, inkChoice{"SHOW beach", []any{fmt.Sprintf("Bob = We went there %d", i)}})
	}
	return append(items, m, []any{"done"})
}

// talkPart is the story part, Alice's lines starting with hi: a day
// counter, a clock, a status wait, a picture, a menu, a voice and two
// endings.
func talkPart(hi string) string {
	return inkPart([]any{
		"Alice = " + hi,
		"CLOCK 23:50",
		"Alice = Late here",
		"PAUSE 10m DOZING",
		inkShow("Alice = Day ", "today"),
		"Alice = SHOW beach",
		"Alice = Coffee or tea?",
		inkMenu{
			{"Coffee", []any{"Bob = Coffee, please", inkLess("coins", 3), inkShow("Alice = Coins ", "coins"), inkGo("happy")}},
			{"Tea", []any{"Bob = Tea, please", inkGo("sad")}},
		},
	}, map[string][]any{
		"happy":   {"Alice = PLAY hello_1", "Alice = See you", []any{"end"}},
		"sad":     {inkBranch("today", ">", 1, "happy"), "Alice = Bye then", []any{"end"}},
		"lexicon": inkLexicon(),
	}, [][2]any{{"today", 0}, {"coins", 10}})
}

// introPart is a prologue: lines and no choice.
func introPart(hi string) string {
	return inkPart([]any{"Alice = " + hi, "Alice = The intro is short"}, nil, nil)
}

// inkTable is a strings table of at least minTableKeys keys.
func inkTable(lead string) string {
	m := map[string]string{
		"presence-online": "Online", "presence-dozing": "Dozing", "presence-errand": "On an errand",
		"presence-shift": lead,
	}
	for i := range minTableKeys {
		m[fmt.Sprintf("note-%d", i)] = fmt.Sprintf("Note %d", i)
	}
	b, _ := json.Marshal(m)
	return string(b)
}

// inkAPKFiles are the files of an invented compiled-ink app: parts in
// English, French and German, tables in English and French only, a
// picture, a clip, a JSON file that is neither, an ink part too deep to
// be read, and the app's name in English and French.
func inkAPKFiles() map[string]string {
	mp3, _ := mp3Of(2 * time.Second)
	pic := image.NewRGBA(image.Rect(0, 0, 8, 6))
	for i := range pic.Pix {
		pic.Pix[i] = 0xff
	}
	pic.Set(1, 1, color.RGBA{0x20, 0x40, 0x60, 0xff})
	manifest := axmltest.Tree(axmltest.Element{Name: "manifest"},
		axmltest.Element{Name: "application", Attrs: []axmltest.Attr{{Res: 0x01010001, Type: 1, Data: 0x7f080001}}})
	table := arsctest.Table(
		arsctest.Entry{ID: 0x7f080001, Type: "string", Path: "ALICE AND BOB"},
		arsctest.Entry{ID: 0x7f080001, Type: "string", Path: "LE JARDIN", Lang: "fr"})
	return map[string]string{
		"AndroidManifest.xml":                string(manifest),
		"resources.arsc":                     string(table),
		"assets/x/ink/talk-en.json":          talkPart("Morning Bob"),
		"assets/x/ink/intro-en.json":         introPart("Welcome to the intro"),
		"assets/x/ink/talk-fr.json":          "\ufeff  " + talkPart("Bonjour Bob"),
		"assets/x/ink/intro-fr.json":         introPart("Bienvenue"),
		"assets/x/ink/talk-de.json":          talkPart("Guten Morgen Bob"),
		"assets/x/strings/strings-en.json":   inkTable("Alice is "),
		"assets/x/strings/strings-fr.json":   inkTable("Alice est "),
		"assets/x/data/places.json":          `{"spots": [1, 2, 3]}`,
		"assets/a/b/c/d/e/deep-en.json":      talkPart("Too deep"),
		"assets/x/pics/beach.xnb":            string(xnbOf(pic)),
		"assets/x/audio/en/hello_1.mp3":      string(mp3),
		"assets/x/audio/en/never_played.mp3": string(mp3),
	}
}

// splitPackage is a zip of split APKs whose base.apk holds files, stored
// or deflated.
func splitPackage(t *testing.T, files map[string]string, stored bool) string {
	t.Helper()
	apk := zipOf(t, files)
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	h := &zip.FileHeader{Name: "base.apk", Method: zip.Deflate}
	if stored {
		h.Method = zip.Store
	}
	w, err := z.CreateHeader(h)
	if err != nil {
		t.Fatal(err)
	}
	w.Write([]byte(apk))
	w, _ = z.Create("config.fr.apk")
	w.Write([]byte(zipOf(t, map[string]string{"res/values/x.xml": "<x/>"})))
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// inkGame is a folder holding an invented compiled-ink game as a zip of
// split APKs, base.apk deflated; its path, and its package's.
func inkGame(t *testing.T, root string) (string, string) {
	t.Helper()
	dir := filepath.Join(root, "garden")
	writeFiles(t, dir, map[string]string{"garden.apks": splitPackage(t, inkAPKFiles(), false)})
	return dir, filepath.Join(dir, "garden.apks")
}

// inkVariantsOf is the variants of the game in dir, by id.
func inkVariantsOf(t *testing.T, dir string) (map[string]variant, []string) {
	t.Helper()
	vs, notes := scanFolder(dir)
	out := map[string]variant{}
	for _, v := range vs {
		out[v.id] = v
	}
	return out, notes
}

// TestFileLang: a file's language is its stem's suffix after -, _ or .,
// one langs has.
func TestFileLang(t *testing.T) {
	for stem, want := range map[string]string{
		"talk-en": "en", "talk_fr": "fr", "talk.de": "de", "strings-ja": "ja", "a-b-cn": "zh",
		"talk": "", "talk-xx": "", "talk-": "", "en": "", "talk-EN": "en",
	} {
		if got := fileLang(stem); got != want {
			t.Errorf("fileLang(%q) = %q, want %q", stem, got, want)
		}
	}
	if _, ok := langOf("garden-en"); ok { // langOf is unchanged: a story id's language follows _ or .
		t.Error("langOf reads a - suffix")
	}
}

// TestInkSniff: only what starts as an ink part does, after a byte
// order mark and JSON whitespace, with whitespace between its brace and
// key too (pretty-printed, CRLF); a strings table is flat, all strings,
// and big enough.
func TestInkSniff(t *testing.T) {
	pretty, err := json.MarshalIndent(map[string]any{"inkVersion": 21, "root": []any{"^Alice: hi", "\n", "done", nil}, "listDefs": map[string]any{}}, "", "    ")
	if err != nil {
		t.Fatal(err)
	}
	z := zipReaderOf(t, map[string]string{
		"a.json": `{"inkVersion":21,"root":[]}`,
		"b.json": "\ufeff \n\t{\"inkVersion\":21}",
		"c.json": `{ "inkVersion":21}`,
		"d.json": `{"root":[],"inkVersion":21}`,
		"e.json": strings.Repeat(" ", 70) + `{"inkVersion":21}`,
		"f.json": ``,
		"g.json": string(pretty),
		"h.json": "\ufeff{\r\n\t\"inkVersion\": 21,\r\n\t\"root\": []\r\n}",
		"i.json": "\r\n{\r\n  \"inkVersion\" : 21 }",
		"j.json": `{ "inkVersio": 21}`, // a near miss: a shorter key
		"k.json": `{ "InkVersion":21}`,
		"l.json": `[ "inkVersion",21]`,
		"m.json": `{ {"inkVersion":21}}`,
		"n.json": "{\v\"inkVersion\":21}", // not JSON whitespace
		"o.json": "{\u00a0\"inkVersion\":21}",
		"p.json": "{" + strings.Repeat(" ", 60) + `"inkVersion":21}`, // past the sniff
		"q.json": "\ufeff\ufeff{\"inkVersion\":21}",
		"r.json": `{"inkVersion`,
	})
	want := map[string]bool{"a.json": true, "b.json": true, "c.json": true, "g.json": true, "h.json": true, "i.json": true}
	for _, f := range z.File {
		if got := isInkPart(f); got != want[f.Name] {
			t.Errorf("%s: ink %v", f.Name, got)
		}
	}
	if !isStringsTable([]byte(inkTable("Alice is "))) {
		t.Error("table not a table")
	}
	small := map[string]string{"a": "b"}
	nested := map[string]any{"n": map[string]string{"a": "b"}}
	for i := range minTableKeys {
		small[fmt.Sprint(i)] = "x"
		nested[fmt.Sprint(i)] = "x"
	}
	delete(small, "0")
	delete(small, "1")
	for _, m := range []any{small, nested, []string{"a"}} {
		b, _ := json.Marshal(m)
		if isStringsTable(b) {
			t.Errorf("%s… is a table", b[:20])
		}
	}
}

// zipReaderOf is the zip of files, open.
func zipReaderOf(t *testing.T, files map[string]string) *zip.Reader {
	t.Helper()
	b := zipOf(t, files)
	z, err := zip.NewReader(strings.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	return z
}

// TestInkVariants: a package's ink parts and tables make one variant per
// language with both, its prologue first; a language with parts and no
// table has none; a JSON file that is neither is kept aside, and a part
// five folders deep is never even sniffed.
func TestInkVariants(t *testing.T) {
	sniffed := map[string]int{}
	sniffHook = func(entry string, n int) { sniffed[entry] = n }
	defer func() { sniffHook = nil }()
	dir, pkg := inkGame(t, t.TempDir())
	vs, notes := inkVariantsOf(t, dir)
	if got := slices.Sorted(maps.Keys(vs)); !slices.Equal(got, []string{"garden_en", "garden_fr"}) {
		t.Fatalf("variants %v, notes %q", got, notes)
	}
	assets := filepath.Join(pkg, "assets")
	for _, lang := range []string{"en", "fr"} {
		v := vs["garden_"+lang]
		want := []string{filepath.Join(assets, "x/ink/intro-"+lang+".json"), filepath.Join(assets, "x/ink/talk-"+lang+".json")}
		if !slices.Equal(v.ink, want) || v.inkStrings != filepath.Join(assets, "x/strings/strings-"+lang+".json") {
			t.Errorf("%s: ink %q strings %q", lang, v.ink, v.inkStrings)
		}
		if v.readerEngine() != inkEngine || v.file() != want[0] || v.archive != pkg || v.app == nil {
			t.Errorf("%s: engine %s file %s archive %s", lang, v.readerEngine(), v.file(), v.archive)
		}
		if !slices.Equal(v.inkOther, []string{filepath.Join(assets, "x/data/places.json")}) {
			t.Errorf("%s: other JSON %q", lang, v.inkOther)
		}
		if _, ok := v.pkg[v.inkStrings]; !ok {
			t.Errorf("%s: table not read", lang)
		}
		if _, ok := v.pkg[v.ink[1]]; ok {
			t.Errorf("%s: a part read with the story files", lang)
		}
	}
	if !slices.ContainsFunc(notes, func(n string) bool { return strings.Contains(n, "language de left out") }) {
		t.Errorf("no note on the German parts: %q", notes)
	}
	if _, ok := sniffed["assets/a/b/c/d/e/deep-en.json"]; ok {
		t.Error("a part five folders deep was sniffed")
	}
	for name, n := range sniffed {
		if n > inkSniff {
			t.Errorf("%s: sniff read %d bytes", name, n)
		}
	}
	if len(sniffed) != 8 {
		t.Errorf("sniffed %v", slices.Sorted(maps.Keys(sniffed)))
	}
}

// TestInkPlayOrder: the prologues play first, by name, then the parts
// with choices, by name, whatever the order given.
func TestInkPlayOrder(t *testing.T) {
	load := func(s string) *ink.Program {
		p, err := ink.Load([]byte(s))
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	a, b, c := load(talkPart("A")), load(introPart("B")), load(introPart("C"))
	if got := playOrder([]*ink.Program{a, b, c}); got[0] != b || got[1] != c || got[2] != a {
		t.Error("prologues not first")
	}
}

// readInkVariant reads the game's variant id.
func readInkVariant(t *testing.T, dir, id string) (*story.Story, variant) {
	t.Helper()
	vs, notes := inkVariantsOf(t, dir)
	v, ok := vs[id]
	if !ok {
		t.Fatalf("no %s: %q", id, notes)
	}
	st, err := readVariant(v)
	if err != nil {
		t.Fatalf("%s: %v", id, err)
	}
	return st, v
}

// joinTurn is a turn's lines, joined.
func joinTurn(tr story.Turn) string { return strings.Join(tr.Lines, "\n") }

// TestReadInk: an ink variant's story is its engine's, with every field
// an engine story has, titled by the app's name in its language.
func TestReadInk(t *testing.T) {
	setAPKDir(t.TempDir())
	defer setAPKDir("")
	dir, _ := inkGame(t, t.TempDir())
	st, v := readInkVariant(t, dir, "garden_en")
	if st.Engine == nil || st.Start != story.EngineStart || st.Plain != "Alice" || !st.BusyOwn {
		t.Fatalf("story %+v", st)
	}
	if st.Title != "Alice and Bob" {
		t.Errorf("title %q", st.Title)
	}
	if fr, _ := readInkVariant(t, dir, "garden_fr"); fr.Title != "Le Jardin" {
		t.Errorf("French title %q", fr.Title)
	}
	if !reflect.DeepEqual(st.Checkpoints, []story.Link{{Target: story.EngineStart, Text: "Day 1"}}) {
		t.Errorf("checkpoints %+v", st.Checkpoints)
	}
	if st.Passages == nil || len(st.Passages) != 0 || st.Order != nil || st.Init != nil {
		t.Errorf("passages %v order %v", st.Passages, st.Order)
	}
	if _, _, ok := storedInk(st.EngineConf); !ok {
		t.Error("no stored configuration")
	}
	if !slices.ContainsFunc(st.Notes, func(n string) bool { return strings.HasPrefix(n, "ink parts: 2,") }) ||
		!slices.Contains(st.Notes, "day counter: found") {
		t.Errorf("notes %q", st.Notes)
	}
	if !slices.ContainsFunc(st.Derived, func(d string) bool { return strings.HasPrefix(d, "speakers:") }) ||
		!slices.ContainsFunc(st.Derived, func(d string) bool { return strings.HasPrefix(d, "derived title:") }) {
		t.Errorf("derived %q", st.Derived)
	}
	if p := story.Check(st); len(p) != 0 {
		t.Errorf("problems %q", p)
	}
	if len(st.Endings()) < 2 {
		t.Errorf("endings %q", st.Endings())
	}

	pics, sounds := st.Engine.Assets()
	if !slices.Equal(pics, []string{"assets/x/pics/beach.xnb"}) || !slices.Equal(sounds, []string{"assets/x/audio/en/hello_1.mp3"}) {
		t.Fatalf("assets %q %q", pics, sounds)
	}
	if st.Picture == nil || !st.Picture.Slow {
		t.Fatalf("picture %+v", st.Picture)
	}
	if b, err := st.Picture.Open(pics[0]); err != nil || len(b) < 3 || b[0] != 0xff || b[1] != 0xd8 {
		t.Errorf("picture: %d bytes, %v", len(b), err)
	}
	mp3, _ := mp3Of(2 * time.Second)
	if b, err := st.Sound.Open(sounds[0]); err != nil || !bytes.Equal(b, mp3) {
		t.Errorf("clip: %d bytes, %v", len(b), err)
	}

	// The prologue plays first, then the story, on to the menu.
	var lines []string
	tr, err := st.Engine.Step(nil, story.EngineStart, story.Vars{})
	for i := 0; err == nil && len(tr.Choices) == 0 && !tr.End && i < 50; i++ {
		lines = append(lines, joinTurn(tr))
		tr, err = st.Engine.Step(tr.State, tr.Next, tr.Vars)
	}
	lines = append(lines, joinTurn(tr))
	all := strings.Join(lines, "\n")
	if err != nil || len(tr.Choices) != 2 {
		t.Fatalf("no menu: %v %q", err, all)
	}
	if i, j := strings.Index(all, "Welcome to the intro"), strings.Index(all, "Morning Bob"); i < 0 || j < i {
		t.Errorf("intro not first: %q", all)
	}
	_ = v
}

// prettyPart is part pretty-printed as an editor saves it: a byte order
// mark, CRLF line ends and tabs, so whitespace stands between its '{'
// and its first key.
func prettyPart(t *testing.T, part string) string {
	t.Helper()
	var b bytes.Buffer
	if err := json.Indent(&b, []byte(part), "", "\t"); err != nil {
		t.Fatal(err)
	}
	return "\ufeff" + strings.ReplaceAll(b.String(), "\n", "\r\n")
}

// TestInkPrettyPart: a pretty-printed part is found, played in its
// place (a prologue first) and kept by slim, as a compact one is.
func TestInkPrettyPart(t *testing.T) {
	setAPKDir(t.TempDir())
	defer setAPKDir("")
	files := inkAPKFiles()
	files["assets/x/ink/intro-fr.json"] = prettyPart(t, introPart("Bienvenue"))
	if !strings.HasPrefix(files["assets/x/ink/intro-fr.json"], "\ufeff{\r\n\t\"") {
		t.Fatalf("not pretty: %q", files["assets/x/ink/intro-fr.json"][:8])
	}
	dir := filepath.Join(t.TempDir(), "garden")
	writeFiles(t, dir, map[string]string{"garden.apks": splitPackage(t, files, false)})
	st, v := readInkVariant(t, dir, "garden_fr")
	if len(v.ink) != 2 || !strings.HasSuffix(v.ink[0], "intro-fr.json") {
		t.Fatalf("parts %q", v.ink)
	}
	tr, err := st.Engine.Step(nil, story.EngineStart, story.Vars{})
	if err != nil || !strings.Contains(joinTurn(tr), "Bienvenue") {
		t.Errorf("first turn %q, %v", joinTurn(tr), err)
	}
	z := zipReaderOf(t, map[string]string{"assets/x/ink/intro-fr.json": files["assets/x/ink/intro-fr.json"]})
	uses := slimUses{story: map[string]bool{"x": true}}
	if !keptInkPart(z.File[0], "x/ink/intro-fr.json", uses) {
		t.Error("slim leaves the pretty-printed part out")
	}
}

// TestReadInkRefused: a part that can't be loaded, or that the runtime
// refuses, refuses its variant, and check says why.
func TestReadInkRefused(t *testing.T) {
	for name, part := range map[string]string{
		"old":    `{"inkVersion":5,"root":["done",null]}`,
		"random": `{"inkVersion":21,"root":["ev",6,"rnd","/ev","pop","done",null],"listDefs":{}}`,
	} {
		files := inkAPKFiles()
		files["assets/x/ink/talk-en.json"] = part
		dir := filepath.Join(t.TempDir(), "garden")
		writeFiles(t, dir, map[string]string{"garden.apk": zipOf(t, files)})
		vs, notes := scanFolder(dir)
		if len(vs) != 2 {
			t.Fatalf("%s: variants %d %q", name, len(vs), notes)
		}
		why := map[string]string{"old": "talk-en.json can't be read: ink: inkVersion 5", "random": "talk-en.json can't run"}[name]
		if _, err := readVariant(vs[0]); err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%s: %v", name, err)
		}
		var out bytes.Buffer
		if code := checkVariants(dir, vs, notes, false, &out); code != 1 || !strings.Contains(out.String(), why) {
			t.Errorf("%s: check %d:\n%s", name, code, out.String())
		}
		if _, err := readVariant(vs[1]); err != nil { // the French parts are fine
			t.Errorf("%s: French: %v", name, err)
		}
	}
}

// TestInkSharedOpener: reading a compiled-ink game inflates its nested
// APK once, for every part, picture and clip and the engine a cache
// hit builds; a stored one is never inflated.
func TestInkSharedOpener(t *testing.T) {
	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	writeFiles(t, filepath.Join(stories, "garden"), map[string]string{"garden.apks": splitPackage(t, inkAPKFiles(), false)})
	before := apkInflations.Load()
	r.restart(nil)
	st := r.s.stories["garden_en"]
	if st == nil || r.s.stories["garden_fr"] == nil {
		t.Fatal(r.logs.String())
	}
	for range 50 {
		if _, err := st.Picture.Open("assets/x/pics/beach.xnb"); err != nil {
			t.Fatal(err)
		}
	}
	for range 20 {
		if _, err := st.Sound.Open("assets/x/audio/en/hello_1.mp3"); err != nil {
			t.Fatal(err)
		}
	}
	files, err := os.ReadDir(filepath.Join(r.dir, "story-cache", "apk"))
	if err != nil || len(files) != 1 || !strings.HasSuffix(files[0].Name(), ".apk") {
		t.Fatalf("apk folder: %v %v", files, err)
	}
	if info, _ := files[0].Info(); info.Mode().Perm() != 0o600 {
		t.Errorf("mode %v", info.Mode())
	}
	kept := files[0].Name()

	// A new process: the inflated APK kept in the state folder is read
	// again, not inflated, not even into memory to find the app and its
	// story files.
	forgetShared()
	inflate := readNestedAPK
	var inMemory atomic.Int64
	readNestedAPK = func(apk *zip.File) ([]byte, error) { inMemory.Add(1); return inflate(apk) }
	r.restart(nil)
	// A read in the same process, its files open (a reload): no
	// inflating either, and the same story files as one in memory.
	pkg := filepath.Join(stories, "garden", "garden.apks")
	if !sharedOpen(pkg) {
		t.Fatal("no open shared files after a cache hit")
	}
	hit, _, _, hitFiles, err := readPackageInk(pkg)
	readNestedAPK = inflate
	if err != nil {
		t.Fatal(err)
	}
	if n := inMemory.Load(); n != 0 {
		t.Errorf("a cache hit inflated its APK into memory %d times", n)
	}
	dir := apkDir()
	setAPKDir("")
	cold, _, _, coldFiles, err := readPackageInk(pkg)
	setAPKDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(hit, cold) || !reflect.DeepEqual(hitFiles, coldFiles) {
		t.Errorf("story files read from open files: %v %v, in memory: %v %v", slices.Sorted(maps.Keys(hit)), hitFiles, slices.Sorted(maps.Keys(cold)), coldFiles)
	}
	l, ok := r.s.stories["garden_en"].Engine.(*lazyEngine)
	if !ok {
		t.Fatalf("no cache hit: %s", r.logs.String())
	}
	if l.Built() {
		t.Error("built at start, not played")
	}
	if _, err := l.wait(); err != nil {
		t.Fatal(err)
	}
	if n := apkInflations.Load() - before; n != 1 {
		t.Errorf("%d inflations", n)
	}
	if files, _ := os.ReadDir(filepath.Join(r.dir, "story-cache", "apk")); len(files) != 1 || files[0].Name() != kept {
		t.Errorf("apk folder after a new start: %v", files)
	}

	// A new build of the package: its old inflated APK goes, and its old
	// files are closed, their index with them, once no use holds them.
	old := sharedOf(pkg)
	if old == nil || old.isClosed() {
		t.Fatal("no open shared files")
	}
	old.acquire() // a read in progress
	files0 := inkAPKFiles()
	files0["assets/x/ink/intro-en.json"] = introPart("Welcome back")
	writeFiles(t, filepath.Join(stories, "garden"), map[string]string{"garden.apks": splitPackage(t, files0, false)})
	r.restart(nil)
	if n := apkInflations.Load() - before; n != 2 {
		t.Errorf("%d inflations after a new build", n)
	}
	if now := sharedOf(pkg); now == nil || now == old {
		t.Error("the old build's files are still the package's")
	}
	if old.isClosed() {
		t.Error("closed while a read holds them")
	}
	if _, err := old.read("assets/x/pics/beach.xnb", maxPictureEntry); err != nil {
		t.Errorf("a read in progress: %v", err)
	}
	old.release()
	if !old.isClosed() {
		t.Error("the old build's files are left open")
	}
	if files, _ := os.ReadDir(filepath.Join(r.dir, "story-cache", "apk")); len(files) != 1 || files[0].Name() == kept {
		t.Errorf("apk folder after a new build: %v", files)
	}

	// Stored, it is read where it is.
	dir = filepath.Join(t.TempDir(), "garden")
	writeFiles(t, dir, map[string]string{"garden.apks": splitPackage(t, inkAPKFiles(), true)})
	before = apkInflations.Load()
	st, _ = readInkVariant(t, dir, "garden_en")
	if _, err := st.Picture.Open("assets/x/pics/beach.xnb"); err != nil {
		t.Error(err)
	}
	if n := apkInflations.Load() - before; n != 0 {
		t.Errorf("stored: %d inflations", n)
	}
}

// sharedOf is the shared files of the package at pkg, if open.
func sharedOf(pkg string) *pkgFiles {
	sharedMu.Lock()
	s := sharedPkgs[pkg]
	sharedMu.Unlock()
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.files
}

// xnbNamed is an uncompressed XNB file of a w by h Color texture whose
// reader table has a second reader of the given name length.
func xnbNamed(w, h, nameLen int) []byte {
	const reader = "Microsoft.Xna.Framework.Content.Texture2DReader"
	p := []byte{2, byte(len(reader))}
	p = append(p, reader...)
	p = binary.LittleEndian.AppendUint32(p, 0)
	p = binary.AppendUvarint(p, uint64(nameLen))
	p = append(p, bytes.Repeat([]byte{'r'}, nameLen)...)
	p = binary.LittleEndian.AppendUint32(p, 0)
	p = append(p, 0, 1)
	for _, v := range []int{0, w, h, 1, 4 * w * h} {
		p = binary.LittleEndian.AppendUint32(p, uint32(v))
	}
	p = append(p, make([]byte, 4*w*h)...)
	b := []byte{'X', 'N', 'B', 'a', 5, 0, 0, 0, 0, 0}
	b = append(b, p...)
	binary.LittleEndian.PutUint32(b[6:], uint32(len(b)))
	return b
}

// TestInkIndexPrefix: indexing a package's textures reads only the start
// of each, all of one only when its header runs past that start; the
// index is kept with the package's files.
func TestInkIndexPrefix(t *testing.T) {
	pic := image.NewRGBA(image.Rect(0, 0, 8, 6))
	files := indexFiles(zipReaderOf(t, map[string]string{
		"assets/p/small.xnb": string(xnbOf(pic)),
		"assets/p/large.xnb": string(xnbNamed(300, 200, 8)),
		"assets/p/names.xnb": string(xnbNamed(40, 30, xnbHead+100)),
		"assets/p/bad.xnb":   strings.Repeat("z", xnbHead*2),
		"assets/p/clip.mp3":  "x",
	}), nil)
	var full, prefix []string
	pkgReadHook = func(name string) { full = append(full, name) }
	pkgPrefixHook = func(name string) { prefix = append(prefix, name) }
	defer func() { pkgReadHook, pkgPrefixHook = nil, nil }()
	x := inkIndexOf(files)
	want := map[string]image.Point{"assets/p/small.xnb": {8, 6}, "assets/p/large.xnb": {300, 200}, "assets/p/names.xnb": {40, 30}}
	if !maps.Equal(x.sizes, want) {
		t.Errorf("sizes %v", x.sizes)
	}
	if len(prefix) != 4 {
		t.Errorf("starts read: %q", prefix)
	}
	slices.Sort(full)
	if !slices.Equal(full, []string{"assets/p/bad.xnb", "assets/p/names.xnb"}) {
		t.Errorf("read in full: %q", full)
	}
	if inkIndexOf(files) != x || len(prefix) != 4 {
		t.Error("indexed again")
	}
}

// TestInkCachedBuildFails: a cached story whose build then fails, its
// package changed under it, is reported, and its stored reads dropped,
// so the next reading reads it afresh.
func TestInkCachedBuildFails(t *testing.T) {
	r := newRig(t, nil)
	dir, pkg := inkGame(t, filepath.Join(r.dir, "stories"))
	vs, _ := scanFolder(dir)
	if _, hit := r.s.packageReads(vs, func() {}); hit {
		t.Fatal("a hit on the first read")
	}
	vs, _ = scanFolder(dir)
	reads, hit := r.s.packageReads(vs, func() {})
	if !hit {
		t.Fatal("want a hit")
	}
	cache := filepath.Join(r.dir, "story-cache", sha256Hex([]byte(vs[0].archive))+".cache")
	if _, err := os.Stat(cache); err != nil {
		t.Fatal(err)
	}
	files := inkAPKFiles()
	delete(files, "assets/x/ink/talk-en.json")
	writeFiles(t, filepath.Dir(pkg), map[string]string{filepath.Base(pkg): splitPackage(t, files, false)})
	var l *lazyEngine
	for i, rd := range reads {
		if vs[i].id == "garden_en" {
			l, _ = rd.st.Engine.(*lazyEngine)
		}
	}
	if l == nil {
		t.Fatal("no lazy engine")
	}
	if _, err := l.wait(); err == nil {
		t.Fatal("built from a package without its part")
	}
	if _, err := l.Step(nil, story.EngineStart, story.Vars{}); err == nil {
		t.Error("a step of a story that can't be built")
	}
	if !strings.Contains(r.logs.String(), `story "garden_en" can't be built`) {
		t.Errorf("not reported: %s", r.logs.String())
	}
	if _, err := os.Stat(cache); !os.IsNotExist(err) {
		t.Errorf("stored reads kept: %v", err)
	}
}

// TestInkLazyAtStart: a compiled-ink story's engine is built only once
// it is played, after a fresh read and after a cache hit alike, and a
// saved play of it, carried over at start, doesn't build it then; the
// build done in time, its first step says nothing of loading.
func TestInkLazyAtStart(t *testing.T) {
	r := newRig(t, nil)
	inkGame(t, filepath.Join(r.dir, "stories"))
	r.restart(nil)
	lazy := func(id string) *lazyEngine {
		t.Helper()
		st := r.s.stories[id]
		if st == nil {
			t.Fatalf("no %s:\n%s", id, r.logs)
		}
		l, ok := st.Engine.(*lazyEngine)
		if !ok {
			t.Fatalf("%s: engine %T", id, st.Engine)
		}
		return l
	}
	for _, id := range []string{"garden_en", "garden_fr"} {
		if lazy(id).Built() {
			t.Errorf("%s built on a fresh read, not played", id)
		}
	}
	r.story("garden_en", aliceDM, alice, false)
	if _, err := lazy("garden_en").wait(); err != nil {
		t.Fatal(err)
	}
	r.clock.advance(time.Minute)
	posts := r.posts()
	if len(posts) == 0 || slices.Contains(posts, "_"+engineLoading+"_") {
		t.Fatalf("the first step %q", posts)
	}
	if lazy("garden_fr").Built() {
		t.Error("garden_fr built, not played")
	}
	if p := r.playOf(aliceDM); p == nil || p.State == nil {
		t.Fatalf("no saved play: %+v", p)
	}

	r.restart(nil)
	if !strings.Contains(r.logs.String(), "(cached)") {
		t.Fatalf("no hit:\n%s", r.logs)
	}
	if lazy("garden_en").Built() || lazy("garden_fr").Built() {
		t.Error("built at start, with a play saved")
	}
	if p := r.playOf(aliceDM); p == nil || p.State == nil || p.Story != "garden_en" {
		t.Fatalf("the saved play after a restart: %+v", p)
	}
}

// TestInkCarriedAtStart: a play saved by another build of a
// compiled-ink story, whose state the story read afresh after its
// package changed no longer fits, is carried over at start, saying so,
// not at its next step; its story's engine stays built, in play, and
// the others' go until played.
func TestInkCarriedAtStart(t *testing.T) {
	r := newRig(t, nil)
	dir, pkg := inkGame(t, filepath.Join(r.dir, "stories"))
	talk := func(first string) string { // a first choice, then a second menu
		return inkPart([]any{"Alice = Morning Bob", "Alice = Coffee or tea?",
			inkMenu{{first, []any{"Bob = " + first + ", please", "Alice = And now?",
				inkMenu{{"Walk", []any{"Bob = A walk", []any{"end"}}}, {"Stay", []any{"Bob = I stay", []any{"end"}}}}}}},
		}, map[string][]any{"lexicon": inkLexicon()}, [][2]any{{"today", 0}, {"coins", 10}})
	}
	write := func(first string) {
		files := inkAPKFiles()
		files["assets/x/ink/talk-en.json"] = talk(first)
		writeFiles(t, dir, map[string]string{filepath.Base(pkg): splitPackage(t, files, false)})
	}
	write("Coffee")
	r.restart(nil)
	r.story("garden_en", bobChat, bob, true)
	if st := r.s.stories["garden_en"]; st == nil {
		t.Fatalf("no garden_en:\n%s", r.logs)
	} else if l, ok := st.Engine.(*lazyEngine); !ok {
		t.Fatalf("engine %T", st.Engine)
	} else if _, err := l.wait(); err != nil {
		t.Fatal(err)
	}
	r.clock.advance(time.Hour)
	r.answer(bobChat, r.ops(), "Coffee")
	r.clock.advance(time.Hour)
	r.ops()
	if p := r.playOf(bobChat); p == nil || p.State == nil || !p.Open {
		t.Fatalf("not at its second menu: %+v", p)
	}
	write("Milk")
	before := len(r.logs.String())
	r.restart(nil)
	logs := r.logs.String()[before:]
	if strings.Contains(logs, "(cached)") {
		t.Fatalf("a hit on a changed package:\n%s", logs)
	}
	if !strings.Contains(logs, "story garden_en carried over: from") {
		t.Fatalf("not carried over at start:\n%s", logs)
	}
	r.clock.advance(time.Minute) // no tap: it goes on of itself
	if got := strings.Join(r.posts(), "\n"); !strings.Contains(got, "[The story was updated, so it goes on from ") {
		t.Fatalf("at start %q", got)
	}
	if _, ok := r.s.stories["garden_en"].Engine.(*lazyEngine); ok {
		t.Error("garden_en, in play, not kept built")
	}
	if l, ok := r.s.stories["garden_fr"].Engine.(*lazyEngine); !ok || l.Built() {
		t.Errorf("garden_fr, not played: engine %T", r.s.stories["garden_fr"].Engine)
	}
}

// TestInkNoAPKDir: with no folder to keep it in, as for the check
// command, the inflated APK is a file of its own that goes once read.
func TestInkNoAPKDir(t *testing.T) {
	setAPKDir("")
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	dir, _ := inkGame(t, t.TempDir())
	st, _ := readInkVariant(t, dir, "garden_en")
	if _, err := st.Sound.Open("assets/x/audio/en/hello_1.mp3"); err != nil {
		t.Error(err)
	}
	if left, _ := os.ReadDir(tmp); len(left) != 0 {
		t.Errorf("left in the temporary folder: %v", left)
	}
}

// inkSet assigns the integer n to a global.
func inkSet(v string, n int) []any {
	return []any{"ev", n, "/ev", map[string]any{"VAR=": v, "re": true}}
}

// mapTalkPart is talkPart with Bob's place followed on the journey map
// of newMapFixture: the global spot, declared 1, never read, moves to 4
// on the first day and to 7 on the second, then to 8 and 9 by coffee or
// 10 by tea; a knot no play reaches gives it the rest of its values.
func mapTalkPart(hi string) string {
	atlas := []any{}
	for _, n := range []int{2, 3, 5, 6, 11} {
		atlas = append(atlas, inkSet("spot", n))
	}
	atlas = append(atlas, "Alice = Somewhere else", []any{"end"})
	return inkPart([]any{
		"Alice = " + hi,
		inkSet("spot", 4),
		"CLOCK 23:50",
		"Alice = Late here",
		"PAUSE 10m DOZING",
		inkShow("Alice = Day ", "today"),
		inkSet("spot", 7),
		"Alice = SHOW beach",
		"Alice = Coffee or tea?",
		inkMenu{
			{"Coffee", []any{"Bob = Coffee, please", inkSet("spot", 8), inkLess("coins", 3), inkShow("Alice = Coins ", "coins"), inkGo("happy")}},
			{"Tea", []any{"Bob = Tea, please", inkSet("spot", 10), inkGo("sad")}},
		},
	}, map[string][]any{
		"happy":   {"Alice = PLAY hello_1", inkSet("spot", 9), "Alice = See you", []any{"end"}},
		"sad":     {inkBranch("today", ">", 1, "happy"), "Alice = Bye then", []any{"end"}},
		"atlas":   atlas,
		"lexicon": inkLexicon(),
	}, [][2]any{{"today", 0}, {"coins", 10}, {"spot", 1}})
}

// mapTable is inkTable with the map fixture's places named, its notes'
// keys ending in a word, so that only the names' family covers the
// places.
func mapTable(lead string) string {
	m := map[string]string{}
	if err := json.Unmarshal([]byte(inkTable(lead)), &m); err != nil {
		panic(err)
	}
	for k, v := range m {
		if strings.HasPrefix(k, "note-") {
			delete(m, k)
			m[k+"-text"] = v
		}
	}
	maps.Copy(m, newMapFixture().strings)
	b, _ := json.Marshal(m)
	return string(b)
}

// inkMapAPKFiles are inkAPKFiles with a journey map: the map fixture's
// JSON files, tiles and path art, the English story moving on it, and
// its strings table naming its places.
func inkMapAPKFiles() map[string]string {
	files := inkAPKFiles()
	f := newMapFixture()
	for name, b := range f.jsons {
		files[name] = string(b)
	}
	for name, b := range f.files {
		files[name] = string(b)
	}
	files["assets/x/ink/talk-en.json"] = mapTalkPart("Morning Bob")
	files["assets/x/strings/strings-en.json"] = mapTable("Alice is ")
	return files
}

// inkMapGame is a folder holding inkMapAPKFiles as a zip of split APKs,
// base.apk deflated; its path, and its package's.
func inkMapGame(t *testing.T, root string) (string, string) {
	t.Helper()
	dir := filepath.Join(root, "garden")
	writeFiles(t, dir, map[string]string{"garden.apks": splitPackage(t, inkMapAPKFiles(), false)})
	return dir, filepath.Join(dir, "garden.apks")
}

// inkMapFiles are the map fixture's files, which a map draws from.
func inkMapFiles() []string {
	f := newMapFixture()
	out := []string{"assets/g/data/world.json"}
	for name := range f.files {
		if !strings.HasPrefix(name, "assets/g/ui/") {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

// TestReadInkMap: a compiled-ink package with a journey map gives the
// story its map, the engine follows the place global, the stored
// configuration keeps the layout, and check's notes count what was
// found and name nothing of it; the French story, with no table naming
// places and no part moving on it, has none.
func TestReadInkMap(t *testing.T) {
	setAPKDir(t.TempDir())
	defer setAPKDir("")
	dir, _ := inkMapGame(t, t.TempDir())
	st, _ := readInkVariant(t, dir, "garden_en")
	m, ok := st.Map.(*inkMap)
	if !ok || m == nil {
		t.Fatalf("map %T, notes %q", st.Map, st.Notes)
	}
	if m.variable() != "spot" || m.layout().Names != "spot-name-" || m.layout().Cols != 2 {
		t.Errorf("layout %+v", m.layout())
	}
	if got := m.files(); !slices.Equal(got, inkMapFiles()) {
		t.Errorf("files %q, want %q", got, inkMapFiles())
	}
	conf, l, ok := storedInk(st.EngineConf)
	if !ok || l == nil || !reflect.DeepEqual(*l, m.layout()) || len(conf) == 0 {
		t.Fatalf("stored %v %+v", ok, l)
	}
	for _, want := range []string{
		"journey: a place global is followed",
		"journey map: 12 points, 3 reference points, 3 simple paths, 2 composite paths",
		"journey map: tiles 2×2 of 64 px",
		"journey map: path art for 3 of 3 simple paths",
		"journey map: the variable that moves on it found",
		"journey map: the places' names found",
	} {
		if !slices.ContainsFunc(st.Notes, func(n string) bool { return strings.HasPrefix(n, want) }) {
			t.Errorf("no note %q: %q", want, st.Notes)
		}
	}
	noFixtureNames(t, mapNotes(st)...)

	// The journey, as the engine follows it, and the caption.
	tr, err := st.Engine.Step(nil, story.EngineStart, story.Vars{})
	for i := 0; err == nil && len(tr.Choices) == 0 && !tr.End && i < 50; i++ {
		tr, err = st.Engine.Step(tr.State, tr.Next, tr.Vars)
	}
	if err != nil || len(tr.Choices) != 2 {
		t.Fatalf("no menu: %v", err)
	}
	if j := tr.Vars[journeyVar]; j != "4,7" {
		t.Errorf("journey at the menu %q", j)
	}
	if c := m.caption(tr.Vars); c != "Place 7" {
		t.Errorf("caption %q", c)
	}

	fr, _ := readInkVariant(t, dir, "garden_fr")
	if fr.Map != nil {
		t.Errorf("French map %T", fr.Map)
	}
	if !slices.ContainsFunc(fr.Notes, func(n string) bool { return strings.HasPrefix(n, "no journey map: ") }) {
		t.Errorf("French notes %q", fr.Notes)
	}
	noFixtureNames(t, mapNotes(fr)...)

	// A package with no map: no Map at all, not a nil one, and no note
	// on a journey map in any variant (the engine's own line on its
	// journey global stays).
	plain, _ := inkGame(t, t.TempDir())
	for _, name := range []string{"garden_en", "garden_fr"} {
		st, _ := readInkVariant(t, plain, name)
		if st.Map != nil {
			t.Errorf("%s: map %T in a package with none", name, st.Map)
		}
		if n := slices.DeleteFunc(mapNotes(st), func(n string) bool { return !strings.Contains(n, "journey map") }); len(n) != 0 {
			t.Errorf("%s: notes on a map in a package with none: %q", name, n)
		}
	}
}

// mapNotes are st's notes on its journey map.
func mapNotes(st *story.Story) []string {
	return slices.DeleteFunc(slices.Clone(st.Notes), func(n string) bool { return !strings.Contains(n, "journey") })
}

// TestSlimInkMap: slim's play print covers a compiled-ink story's
// journey map by a check of its own, counted among the stories' maps,
// the same each time and changed by a tile; the slim copy keeps the
// map's JSON file, tiles and path art, and none of the package's other
// textures but what its stories show, and the map is drawn from the
// copy the same at the check's three journeys.
func TestSlimInkMap(t *testing.T) {
	setAPKDir(t.TempDir())
	defer setAPKDir("")
	dir, pkg := inkMapGame(t, t.TempDir())
	full, _ := readInkVariant(t, dir, "garden_en")
	fm := full.Map.(*inkMap)
	uses := slimUses{pics: map[string]bool{}, sounds: map[string]bool{}, mapFiles: map[string]bool{}}
	norm := func(s string) string { return s }
	check := inkMapUse(fm, "garden_en", &uses, norm)
	if uses.maps != 1 || check.label != "the map of the story garden_en" {
		t.Fatalf("%d maps, check %q", uses.maps, check.label)
	}
	if got := slices.Sorted(maps.Keys(uses.mapFiles)); !slices.Equal(got, inkMapFiles()) {
		t.Errorf("map files %q, want %q", got, inkMapFiles())
	}
	if js := inkMapJourneys(fm); len(js) != 3 || fm.key(js[0]) != "1|false" || fm.key(js[1]) != "1,2,3|false" ||
		fm.key(js[2]) != "1,2,3,4,5,6,7,8,9,10,11,12|true" {
		t.Errorf("journeys %v", js)
	}
	again := slimUses{mapFiles: map[string]bool{}}
	if inkMapUse(fm, "garden_en", &again, norm).sum != check.sum {
		t.Error("the map's check differs from one print to the next")
	}

	// Another inside a tile: another check.
	files := inkMapAPKFiles()
	tile := gradientTile(3, 2, 2)
	tile.Pix[tile.PixOffset(tileSide/2, tileSide/2)+2] = 0
	files["assets/g/mosaic/slab3.xnb"] = string(xnbOf(tile))
	otherDir := filepath.Join(t.TempDir(), "garden")
	writeFiles(t, otherDir, map[string]string{"garden.apks": splitPackage(t, files, false)})
	other, _ := readInkVariant(t, otherDir, "garden_en")
	om, ok := other.Map.(*inkMap)
	if !ok {
		t.Fatal("no map with another tile")
	}
	if inkMapUse(om, "garden_en", &again, norm).sum == check.sum {
		t.Error("another tile, the same check")
	}

	// The copy.
	var b bytes.Buffer
	if _, err := writeSlim(pkg, &b, uses); err != nil {
		t.Fatal(err)
	}
	slimDir := filepath.Join(t.TempDir(), "garden")
	writeFiles(t, slimDir, map[string]string{"garden.apks": b.String()})
	inner := zipFiles(t, zipFiles(t, b.Bytes())["base.apk"])
	for _, f := range inkMapFiles() {
		if _, ok := inner[f]; !ok {
			t.Errorf("%s left out", f)
		}
	}
	for _, f := range []string{"assets/g/ui/icon0.xnb", "assets/g/ui/4-7.xnb"} {
		if _, ok := inner[f]; ok {
			t.Errorf("%s kept", f)
		}
	}
	sm := newInkMap(fm.layout(), sharedReader(filepath.Join(slimDir, "garden.apks")), nil)
	for _, vars := range inkMapJourneys(fm) {
		a, _, err := fm.render(vars)
		c, _, err2 := sm.render(vars)
		if err != nil || err2 != nil || !bytes.Equal(a, c) {
			t.Errorf("%q drawn differently: %v %v", fm.key(vars), err, err2)
		}
	}
	if slimCopy := inkMapUse(sm, "garden_en", &again, norm); slimCopy.sum != check.sum {
		t.Error("the copy's map check differs")
	}
}

// TestInkFailedBuildReloaded: a cached story whose build fails at its
// first play, its package changed under it, plays once the package is
// back and the stories are reloaded: the reload replaces it.
func TestInkFailedBuildReloaded(t *testing.T) {
	r := newRig(t, nil)
	dir, pkg := inkGame(t, filepath.Join(r.dir, "stories"))
	r.restart(nil)
	r.restart(nil)
	if !strings.Contains(r.logs.String(), "(cached)") {
		t.Fatalf("no hit:\n%s", r.logs)
	}
	good, err := os.ReadFile(pkg)
	if err != nil {
		t.Fatal(err)
	}
	files := inkAPKFiles()
	delete(files, "assets/x/ink/talk-en.json")
	writeFiles(t, dir, map[string]string{filepath.Base(pkg): splitPackage(t, files, false)})
	r.story("garden_en", aliceDM, alice, false)
	l, ok := r.s.stories["garden_en"].Engine.(*lazyEngine)
	if !ok {
		t.Fatalf("engine %T", r.s.stories["garden_en"].Engine)
	}
	if _, err := l.wait(); err == nil {
		t.Fatal("built from a package without its part")
	}
	if !strings.Contains(r.logs.String(), "read afresh after a reload") {
		t.Fatalf("not reported:\n%s", r.logs)
	}
	if err := os.WriteFile(pkg, good, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := r.s.reload(); err != nil {
		t.Fatal(err)
	}
	st := r.s.stories["garden_en"]
	if st == nil || st.Engine == l {
		t.Fatal("not replaced by the reload")
	}
	r.posts()
	r.story("garden_en", aliceDM, alice, false)
	if l, ok := st.Engine.(*lazyEngine); ok {
		if _, err := l.wait(); err != nil {
			t.Fatal(err)
		}
	}
	r.clock.advance(time.Minute)
	if posts := r.posts(); !slices.ContainsFunc(posts, func(p string) bool { return strings.Contains(p, "Morning Bob") }) {
		t.Errorf("not played after the reload: %q\n%s", posts, r.logs)
	}
}
