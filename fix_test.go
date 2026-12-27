package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// fixWaypoints is a waypoints file of Alice and Bob's, with lines hello,
// gate and an expression line, hi + gameData.story.name + rest.
func fixWaypoints(hello, hi, rest, gate, bye string) string {
	return `{
"Start": [
	{"type": "void", "js": "gameData.story.name = \"Bob\";"},
	{"type": "dialog", "js": "\"alice\""},
	{"type": "text", "js": "\"` + hello + `\";"},
	{"type": "dialog", "js": "\"bob\""},
	{"type": "text", "js": "\"` + hi + `\" + gameData.story.name + \"` + rest + `\";"},
	{"type": "choice", "js": "\"next\""}
],
"Gate": [
	{"type": "text", "js": "\"` + gate + `\";"},
	{"type": "choice", "js": "\"again\""}
],
"Bye": [
	{"type": "text", "js": "\"` + bye + `, \" + gameData.story.name;"}
]
}`
}

// The categories in English, and in the other language, in another
// order, their actions too.
const (
	fixCategoriesEn = `[
{"identifier": "next", "actions": [
	{"identifier": "Gate", "title": "Stay", "short": "Stay", "full": "Stay here"},
	{"identifier": "Bye", "title": "Go", "short": "Go", "full": "Go home"}]},
{"identifier": "again", "actions": [
	{"identifier": "Bye", "title": "Leave", "short": "Leave", "full": "Leave now"}]}
]`
	fixCategoriesCn = `[
{"identifier": "again", "actions": [
	{"identifier": "Bye", "title": "Weg", "short": "Weg", "full": "Jetzt weg"}]},
{"identifier": "next", "actions": [
	{"identifier": "Bye", "title": "Geh", "short": "Geh", "full": "Geh heim"},
	{"identifier": "Gate", "title": "Bleib", "short": "Bleib", "full": "Bleib hier"}]}
]`
)

// fixGame writes, in a game's folder in root, a package of Alice and
// Bob's story in English and in the language "cn", and is the folder
// and the package's path.
func fixGame(t *testing.T, root string) (string, string) {
	dir := filepath.Join(root, "alice")
	writeFiles(t, dir, map[string]string{"game.apk": apkOf(t, map[string]string{
		"waypoints_en.json":  fixWaypoints("Hello, Bob.", "Hi ", ", Bob here.", "At the gate.", "Bye"),
		"categories_en.json": fixCategoriesEn,
		"strings_en.json":    `{"ui_ok": "OK", "ui_back": "Back"}`,
		"waypoints_cn.json":  fixWaypoints("Halo Bob.", "Hai ", ", hier Bob.", "Am Tor.", "Tschau"),
		"categories_cn.json": fixCategoriesCn,
		"strings_cn.json":    `{"ui_back": "Zurück", "ui_ok": "Gut"}`,
	})})
	return dir, filepath.Join(dir, "game.apk")
}

// fp is the fingerprint of English text src.
func fp(src string) string { return fingerprint(src) }

// writeFix writes fix file fixes, a JSON array, for the package at pkg.
func writeFix(t *testing.T, pkg, fixes string) string {
	t.Helper()
	path := pkg + ".fix.cn.json"
	if err := os.WriteFile(path, []byte(`{"lang": "cn", "fixes": `+fixes+`}`), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// checkOut is check's output for args, and its exit code.
func checkOut(args ...string) (string, int) {
	var out bytes.Buffer
	code := checkFiles(args, &out)
	return out.String(), code
}

// cnFiles is the "cn" variant's story files, as the engine reads them,
// with its fixes, and its story.
func cnFiles(t *testing.T, dir string) (map[string]string, string) {
	t.Helper()
	vs, _ := packageVariants(dir)
	i := slices.IndexFunc(vs, func(v variant) bool { return strings.HasSuffix(v.id, "_cn") })
	if i < 0 {
		t.Fatalf("no cn variant: %v", vs)
	}
	v := vs[i]
	out := map[string]string{}
	for _, f := range []string{v.waypoints, v.categories, v.strs} {
		r, err := v.open(f)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(r)
		out[strings.TrimSuffix(filepath.Base(f), "_cn.json")] = string(b)
	}
	st, err := readVariant(v)
	if err != nil {
		t.Fatal(err)
	}
	var body strings.Builder
	for _, name := range st.Order {
		body.WriteString(st.Passages[name].Body + "\n")
	}
	return out, body.String()
}

// TestFixApplied: a fix file's fixes of a line, an action's field, found
// by its identifier though the language's categories are in another
// order, a string and an expression line's literals are applied as the
// package is read; one whose English has changed, of an id there is
// none of, that changes an expression's code or gives "text" for one,
// or gives no text, is skipped and counted, and check says so.
func TestFixApplied(t *testing.T) {
	dir, pkg := fixGame(t, t.TempDir())
	before, code := checkOut("-vv", dir)
	if code != 0 || strings.Contains(before, "fixes") {
		t.Fatalf("no fix file: %d\n%s", code, before)
	}
	writeFix(t, pkg, `[
	{"id": "W:Start#0", "en": "`+fp("Hello, Bob.")+`", "text": "Hallo again, \"Bob\".", "note": "Alice's"},
	{"id": "C:next#1.title", "en": "`+fp("Go")+`", "text": "Los"},
	{"id": "C:next#0.full", "en": "`+fp("Stay here")+`", "text": "Bleib doch hier"},
	{"id": "S:ui_ok", "en": "`+fp("OK")+`", "text": "Okay"},
	{"id": "W:Start#1", "en": "`+fp(`"Hi " + gameData.story.name + ", Bob here.";`)+`", "js": "\"Hallo \" + gameData.story.name + \", Bob hier.\";"},
	{"id": "W:Gate#0", "en": "`+fp("At the old gate.")+`", "text": "Am alten Tor."},
	{"id": "W:Nowhere#0", "en": "`+fp("Hello, Bob.")+`", "text": "Nirgends."},
	{"id": "W:Bye#0", "en": "`+fp(`"Bye, " + gameData.story.name;`)+`", "js": "\"Tschüss, \" + gameData.story.other;"},
	{"id": "W:Bye#0", "en": "`+fp(`"Bye, " + gameData.story.name;`)+`", "text": "Tschüss"},
	{"id": "S:ui_back", "en": "`+fp("Back")+`", "text": " "}
]`)
	files, body := cnFiles(t, dir)
	for _, want := range []string{"Hallo again", "Bob hier."} {
		if !strings.Contains(body, want) {
			t.Errorf("story lacks %q:\n%s", want, body)
		}
	}
	var wps map[string][]struct{ JS string }
	json.Unmarshal([]byte(files["waypoints"]), &wps)
	if got := wps["Start"][2].JS; got != `"Hallo again, \"Bob\".";` {
		t.Errorf("line: %q", got)
	}
	if got := wps["Start"][4].JS; got != `"Hallo " + gameData.story.name + ", Bob hier.";` {
		t.Errorf("expression: %q", got)
	}
	if got := wps["Bye"][0].JS; got != `"Tschau, " + gameData.story.name;` {
		t.Errorf("refused expression changed: %q", got)
	}
	want := strings.Replace(strings.Replace(fixCategoriesCn, `"title": "Geh"`, `"title": "Los"`, 1), `"full": "Bleib hier"`, `"full": "Bleib doch hier"`, 1)
	if files["categories"] != want {
		t.Errorf("categories:\n%s", files["categories"])
	}
	if files["strings"] != `{"ui_back": "Zurück", "ui_ok": "Okay"}` {
		t.Errorf("strings: %s", files["strings"])
	}
	if !strings.Contains(body, "Los") || strings.Contains(body, "Geh]") {
		t.Errorf("the choice's button isn't fixed:\n%s", body)
	}
	line := ": fixes cn: 5 applied, 5 skipped (1 changed source, 1 unknown id, 2 code mismatch, 1 other)\n"
	for _, args := range [][]string{{"-vv", dir}, {"-v", dir}, {"-v", pkg}} {
		out, code := checkOut(args...)
		if code != 0 || strings.Count(out, line) != 1 || !strings.Contains(out, filepath.Join(pkg, "assets", "waypoints_cn.json")+line) {
			t.Errorf("%q: %d\n%s", args, code, out)
		}
	}

	writeFix(t, pkg, `[{"id": "S:ui_ok", "en": "`+fp("OK")+`", "text": "Okay"}]`)
	out, _ := checkOut("-v", dir)
	if strings.Contains(out, "fixes") {
		t.Errorf("no skips, no -v:\n%s", out)
	}
	out, _ = checkOut("-vv", dir)
	if !strings.Contains(out, ": fixes cn: 1 applied, 0 skipped (0 changed source, 0 unknown id, 0 code mismatch, 0 other)\n") {
		t.Errorf("no skips, -v:\n%s", out)
	}
	var rest []string
	for _, l := range strings.SplitAfter(out, "\n") {
		if !strings.Contains(l, ": fixes cn: ") {
			rest = append(rest, l)
		}
	}
	if strings.Join(rest, "") != before {
		t.Errorf("-v: more than the fixes line changed:\n%s\n%s", before, out)
	}
}

// TestFixBroken: a fix file that isn't JSON, or is another language's,
// is a warning, and the story is read without it; one beside a Twee
// story's package is read too; one for a language the package hasn't
// is ignored.
func TestFixBroken(t *testing.T) {
	dir, pkg := fixGame(t, t.TempDir())
	clean, _ := cnFiles(t, dir)
	for name, src := range map[string]string{"bad": `{"lang": "cn", "fixes": [`, "other": `{"lang": "de", "fixes": []}`} {
		os.WriteFile(pkg+".fix.cn.json", []byte(src), 0o600)
		out, code := checkOut("-v", dir)
		if code != 0 || !strings.Contains(out, ": fixes cn: game.apk.fix.cn.json can't be used, as ") || strings.Count(out, ": ok,") != 2 {
			t.Errorf("%s: %d\n%s", name, code, out)
		}
		if files, _ := cnFiles(t, dir); files["waypoints"] != clean["waypoints"] {
			t.Errorf("%s: the story changed", name)
		}
	}
	os.Remove(pkg + ".fix.cn.json")
	os.WriteFile(pkg+".fix.fr.json", []byte(`{"lang": "fr", "fixes": []}`), 0o600)
	if out, _ := checkOut("-v", dir); !strings.Contains(out, pkg+": game.apk.fix.fr.json: ignored, as the package has no story in that language\n") {
		t.Errorf("no such language:\n%s", out)
	}

	root := t.TempDir()
	writeFiles(t, filepath.Join(root, "bob"), map[string]string{"game.zip": splitZip(t, aliceAssets()), "game.zip.fix.de.json": `{"lang": "de", "fixes": []}`})
	if out, _ := checkOut("-vv", filepath.Join(root, "bob")); !strings.Contains(out, "fixes de: 0 applied, 0 skipped") {
		t.Errorf("Twee:\n%s", out)
	}
}

// TestFixStamp: fixstamp fills in each fix's fingerprint from the
// package's English, keeping the file's order and its letters unescaped,
// and counts those it doesn't know; -check only reports.
func TestFixStamp(t *testing.T) {
	dir, pkg := fixGame(t, t.TempDir())
	path := pkg + ".fix.cn.json"
	os.WriteFile(path, []byte(`{"lang": "cn", "fixes": [
	{"id": "W:Start#0", "text": "\u4f60\u597d, Bob.", "note": "Alice's"},
	{"note": "first", "id": "C:next#1.short", "en": "0000000000000000", "text": "Los"},
	{"id": "S:ui_ok", "en": "`+fp("OK")+`", "text": "Okay"},
	{"id": "W:Nowhere#0", "text": "Nirgends."}
]}`), 0o600)
	stamp := func(args ...string) (string, int) {
		var out bytes.Buffer
		code := fixStamp(args, &out)
		return out.String(), code
	}
	if out, code := stamp("-check", pkg, path); code != 1 || out != path+": 1 up to date, 2 to stamp, 1 unknown id\n" {
		t.Errorf("-check: %d %q", code, out)
	}
	if out, code := stamp(pkg, path); code != 0 || out != path+": 2 stamped, 1 already up to date, 1 unknown id\n" {
		t.Errorf("stamp: %d %q", code, out)
	}
	b, _ := os.ReadFile(path)
	want := `{
  "lang": "cn",
  "fixes": [
    {
      "id": "W:Start#0",
      "en": "` + fp("Hello, Bob.") + `",
      "text": "你好, Bob.",
      "note": "Alice's"
    },
    {
      "note": "first",
      "id": "C:next#1.short",
      "en": "` + fp("Go") + `",
      "text": "Los"
    },
    {
      "id": "S:ui_ok",
      "en": "` + fp("OK") + `",
      "text": "Okay"
    },
    {
      "id": "W:Nowhere#0",
      "text": "Nirgends."
    }
  ]
}
`
	if string(b) != want {
		t.Errorf("stamped:\n%s", b)
	}
	if out, code := stamp("-check", pkg, path); code != 1 || out != path+": 3 up to date, 0 to stamp, 1 unknown id\n" {
		t.Errorf("-check after: %d %q", code, out)
	}
	if out, _ := checkOut("-vv", dir); !strings.Contains(out, ": fixes cn: 3 applied, 1 skipped (0 changed source, 1 unknown id, 0 code mismatch, 0 other)\n") {
		t.Errorf("check:\n%s", out)
	}
	if out, code := stamp(pkg); code != 2 || !strings.HasPrefix(out, "usage: storyengine fixstamp [-check] [-q] PACKAGE FIXFILE\n") {
		t.Errorf("usage: %d %q", code, out)
	}
}

// TestFixParts: ids, fingerprints of literals and expressions, and code
// tokens.
func TestFixParts(t *testing.T) {
	if got := fingerprint("Hello"); got != "185f8db32271fe25" {
		t.Errorf("fingerprint %s", got)
	}
	for js, want := range map[string]string{`"Hi, Bob.";`: "Hi, Bob.", ` "A\"b\u00e9" ; `: `A"bé`, `"Hi " + gameData.story.name;`: `"Hi " + gameData.story.name;`, `12`: "12"} {
		if got := jsSource(js); got != want {
			t.Errorf("jsSource(%q) = %q", js, got)
		}
	}
	for s, ok := range map[string]bool{"W:a#b#2": true, "C:x#0.full": true, "C:x#0.other": false, "S:k": true, "W:a#-1": false, "W:a#01": false, "X:a": false, "W:a": false} {
		if _, got := parseFixID(s); got != ok {
			t.Errorf("parseFixID(%q) = %v", s, got)
		}
	}
	a, _ := codeTokens(`"Hi " + engine.name + 'x' + ` + "`a`")
	b, _ := codeTokens(`"Hallo"+engine.name+"y"+'z'`)
	if !slices.Equal(a, b) {
		t.Errorf("%q != %q", a, b)
	}
	if _, ok := codeTokens(`"Hi`); ok {
		t.Error("unterminated")
	}
	for _, js := range []string{"\"Hi\nBob\"", "'Hi\r'"} {
		if _, ok := codeTokens(js); ok {
			t.Errorf("line break in %q", js)
		}
	}
	if _, ok := codeTokens("`Hi\nBob`"); !ok {
		t.Error("line break in a template literal")
	}
}

// TestFixMisaligned: a line's fix is skipped where the language's
// waypoint has another number of lines than the English's, as its Nth
// may be another's; two fixes of one action, by two English actions of
// one identifier, apply the first only, the second skipped.
func TestFixMisaligned(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "alice")
	cnWaypoints := strings.Replace(fixWaypoints("Halo Bob.", "Hai ", ", hier Bob.", "Am Tor.", "Tschau"),
		`"Gate": [`, `"Gate": [
	{"type": "text", "js": "\"Vor dem Tor.\";"},`, 1)
	enCategories := strings.Replace(fixCategoriesEn, `{"identifier": "Bye", "title": "Leave"`, `{"identifier": "Bye", "title": "Out"}, {"identifier": "Bye", "title": "Leave"`, 1)
	writeFiles(t, dir, map[string]string{"game.apk": apkOf(t, map[string]string{
		"waypoints_en.json":  fixWaypoints("Hello, Bob.", "Hi ", ", Bob here.", "At the gate.", "Bye"),
		"categories_en.json": enCategories,
		"strings_en.json":    `{"ui_ok": "OK"}`,
		"waypoints_cn.json":  cnWaypoints,
		"categories_cn.json": fixCategoriesCn,
		"strings_cn.json":    `{"ui_ok": "Gut"}`,
	})})
	pkg := filepath.Join(dir, "game.apk")
	writeFix(t, pkg, `[
	{"id": "W:Gate#0", "en": "`+fp("At the gate.")+`", "text": "Am alten Tor."},
	{"id": "W:Start#0", "en": "`+fp("Hello, Bob.")+`", "text": "Hallo again."},
	{"id": "C:again#0.title", "en": "`+fp("Out")+`", "text": "Raus"},
	{"id": "C:again#1.title", "en": "`+fp("Leave")+`", "text": "Fort"}
]`)
	files, _ := cnFiles(t, dir)
	if strings.Contains(files["waypoints"], "Am alten Tor") || !strings.Contains(files["waypoints"], "Hallo again.") {
		t.Errorf("waypoints:\n%s", files["waypoints"])
	}
	if !strings.Contains(files["categories"], `"title": "Raus"`) || strings.Contains(files["categories"], "Fort") {
		t.Errorf("categories:\n%s", files["categories"])
	}
	if out, _ := checkOut("-vv", dir); !strings.Contains(out, ": fixes cn: 2 applied, 2 skipped (0 changed source, 0 unknown id, 0 code mismatch, 2 other)\n") {
		t.Errorf("check:\n%s", out)
	}
}

// TestFixBlankLine: fixes apply on both sides of an entry without code
// that only one language's waypoint has; a fix of that entry is skipped.
func TestFixBlankLine(t *testing.T) {
	const gate = `"Gate": [`
	const blank = `
	{"type": "text", "js": "\"%s\";"},
	{"type": "text", "js": " ; "},`
	const line = `
	{"type": "text", "js": "\"%s\";"},`
	en := fixWaypoints("Hello, Bob.", "Hi ", ", Bob here.", "At the gate.", "Bye")
	cn := fixWaypoints("Halo Bob.", "Hai ", ", hier Bob.", "Am Tor.", "Tschau")
	with := func(s, entries, text string) string {
		return strings.Replace(s, gate, gate+fmt.Sprintf(entries, text), 1)
	}
	for _, c := range []struct {
		name, en, cn string
		after        int // the English number of the line after
	}{
		{"English", with(en, blank, "Before the gate."), with(cn, line, "Vor dem Tor."), 2},
		{"the language", with(en, line, "Before the gate."), with(cn, blank, "Vor dem Tor."), 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "alice")
			writeFiles(t, dir, map[string]string{"game.apk": apkOf(t, map[string]string{
				"waypoints_en.json":  c.en,
				"waypoints_cn.json":  c.cn,
				"categories_en.json": fixCategoriesEn,
				"categories_cn.json": fixCategoriesCn,
				"strings_en.json":    `{"ui_ok": "Yes"}`,
				"strings_cn.json":    `{"ui_ok": "Gut"}`,
			})})
			fixes := `[
	{"id": "W:Gate#0", "en": "` + fp("Before the gate.") + `", "text": "Vorm alten Tor."},
	{"id": "W:Gate#` + strconv.Itoa(c.after) + `", "en": "` + fp("At the gate.") + `", "text": "Am alten Tor."}`
			want := ": fixes cn: 2 applied, 0 skipped "
			if c.after == 2 {
				fixes += `,
	{"id": "W:Gate#1", "en": "` + fp(";") + `", "text": "Nichts."}`
				want = ": fixes cn: 2 applied, 1 skipped (0 changed source, 0 unknown id, 0 code mismatch, 1 other)\n"
			}
			writeFix(t, filepath.Join(dir, "game.apk"), fixes+"]")
			files, _ := cnFiles(t, dir)
			w := files["waypoints"]
			first, second := strings.Index(w, "Vorm alten Tor."), strings.Index(w, "Am alten Tor.")
			if first < 0 || second < first || strings.Contains(w, "Vor dem Tor.") || strings.Contains(w, "Am Tor.") || strings.Contains(w, "Nichts.") {
				t.Errorf("waypoints:\n%s", w)
			}
			if out, _ := checkOut("-vv", dir); !strings.Contains(out, want) {
				t.Errorf("check:\n%s", out)
			}
		})
	}
}

// TestFixTwoFiles: of two fix files of one language, by its two codes,
// the one named as its story files are is used, and the other noted.
func TestFixTwoFiles(t *testing.T) {
	dir, pkg := fixGame(t, t.TempDir())
	writeFix(t, pkg, `[]`)
	os.WriteFile(pkg+".fix.zh.json", []byte(`{"lang": "zh", "fixes": []}`), 0o600)
	out, _ := checkOut("-vv", dir)
	if !strings.Contains(out, pkg+": game.apk.fix.zh.json: ignored, as game.apk.fix.cn.json is used for that language\n") || strings.Contains(out, "no story in that language") {
		t.Errorf("check:\n%s", out)
	}
}

// TestFixNotString: a "js" fix of a text entry whose js isn't a string
// is refused, its code tokens the same or not.
func TestFixNotString(t *testing.T) {
	w, _ := parseDoc([]byte(`{"A": [{"type": "text", "js": 12}]}`))
	docs := wpDocs{w: w}
	js := "12"
	_, _, why := planFix(fix{ID: "W:A#0", En: fp("12"), JS: &js}, docs, docs, map[string]bool{}, map[fixTarget]bool{})
	if why != fixCode {
		t.Errorf("why %d", why)
	}
}

// TestFixAddString: a "text" fix of a string English has and the
// language lacks adds it, two of them too; a "js" one, or one for a key
// neither has, is skipped as unknown.
func TestFixAddString(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "alice")
	writeFiles(t, dir, map[string]string{"game.apk": apkOf(t, map[string]string{
		"waypoints_en.json":  fixWaypoints("Hello, Bob.", "Hi ", ", Bob here.", "At the gate.", "Bye"),
		"categories_en.json": fixCategoriesEn,
		"strings_en.json":    `{"ui_ok": "OK", "ui_back": "Back", "ui_menu": "Menu"}`,
		"waypoints_cn.json":  fixWaypoints("Halo Bob.", "Hai ", ", hier Bob.", "Am Tor.", "Tschau"),
		"categories_cn.json": fixCategoriesCn,
		"strings_cn.json":    `{"ui_ok": "Gut"}`,
	})})
	pkg := filepath.Join(dir, "game.apk")
	writeFix(t, pkg, `[
	{"id": "S:ui_back", "en": "`+fp("Back")+`", "text": "Zurück"},
	{"id": "S:ui_menu", "en": "`+fp("Menu")+`", "text": "Menü"},
	{"id": "S:ui_menu", "en": "`+fp("Menu")+`", "text": "Liste"},
	{"id": "S:ui_none", "en": "`+fp("None")+`", "text": "Nichts"}
]`)
	files, _ := cnFiles(t, dir)
	var got map[string]string
	if err := json.Unmarshal([]byte(files["strings"]), &got); err != nil || got["ui_back"] != "Zurück" || got["ui_menu"] != "Menü" || got["ui_ok"] != "Gut" || len(got) != 3 {
		t.Errorf("strings %v %v:\n%s", got, err, files["strings"])
	}
	if out, _ := checkOut("-vv", dir); !strings.Contains(out, ": fixes cn: 2 applied, 2 skipped (0 changed source, 1 unknown id, 0 code mismatch, 1 other)\n") {
		t.Errorf("check:\n%s", out)
	}
	s, _ := parseDoc([]byte(`{"ui_ok": "Gut"}`))
	e, _ := parseDoc([]byte(`{"ui_ok": "OK", "ui_back": "Back"}`))
	js := `"Zurück"`
	if _, _, why := planFix(fix{ID: "S:ui_back", En: fp("Back"), JS: &js}, wpDocs{s: s}, wpDocs{s: e}, map[string]bool{}, map[fixTarget]bool{}); why != fixUnknown {
		t.Errorf("js on a string to add: why %d", why)
	}
}
