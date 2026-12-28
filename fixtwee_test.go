package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/story"
)

// tweeSrc is a story of Alice and Bob's as an app's Twee file.
const tweeSrc = "\ufeff:: StoryTitle\r\nPicnic\r\n\r\n:: Start\r\nThe kettle whistles, $name.\r\n\r\n// a comment\r\n<<if $tea is \"mint\">>Mint it is.<<else>>Plain, then.<<endif>>\r\n" +
	"[[Pour the tea|Pour]] | [[Open the hamper|Hamper]]\r\n\r\n:: Pour\r\nYou pour <i>two</i> cups.\r\n[[Hamper]]\r\n\r\n:: Hamper\r\nSandwiches for Bob.\r\n[[delay 37m|End]]\r\n\r\n:: End\r\nAll eaten.\r\n"

// tweeGame writes a package with tweeSrc in English and is its path.
func tweeGame(t *testing.T, more map[string]string) string {
	files := map[string]string{
		"StoryData_en.txt": tweeSrc,
		"strings_en.xml":   `<resources><string name="story_bob_is_busy">Bob is busy</string><string name="ui_ok">OK</string></resources>`,
		"strings_de.xml":   `<resources><string name="story_bob_is_busy">Bob hat zu tun</string></resources>`,
	}
	for k, v := range more {
		files[k] = v
	}
	dir := filepath.Join(t.TempDir(), "picnic")
	writeFiles(t, dir, map[string]string{"game.apk": apkOf(t, files)})
	return filepath.Join(dir, "game.apk")
}

// putFix writes fixes as the package's translation into lang.
func putFix(t *testing.T, pkg, lang, kind, fixes string) string {
	t.Helper()
	path := pkg + ".fix." + lang + ".json"
	if err := os.WriteFile(path, []byte(`{"lang": "`+lang+`", "kind": "`+kind+`", "fixes": [`+fixes+`]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// storyIn is the package's story in language code, read, and its variant.
func storyIn(t *testing.T, pkg, code string) (*story.Story, variant) {
	t.Helper()
	vs, _ := packageVariants(pkg)
	i := slices.IndexFunc(vs, func(v variant) bool { return ownCode(v.id) == code })
	if i < 0 {
		return nil, variant{}
	}
	st, err := readVariant(vs[i])
	if err != nil {
		t.Fatal(err)
	}
	return st, vs[i]
}

func fixLine(id, en, text string) string {
	return `{"id": "` + id + `", "en": "` + fp(en) + `", "text": ` + string(jsonString(text)) + `}`
}

// TestTweeTranslated: a translation of a Twee story makes one in its
// language: the lines it has in it, the rest in English, the English
// story as it was; its strings are the package's own in the language,
// with the file's.
func TestTweeTranslated(t *testing.T) {
	pkg := tweeGame(t, nil)
	enBefore, _ := storyIn(t, pkg, "en")
	putFix(t, pkg, "de", "translation", strings.Join([]string{
		fixLine("T:Start#0", "The kettle whistles, $name.", "$name, der Kessel pfeift."),
		fixLine("T:Start#1", `<<if $tea is "mint">>Mint it is.<<else>>Plain, then.<<endif>>`, `<<if $tea is "mint">>Also Minze.<<else>>Dann eben ohne.<<endif>>`),
		fixLine("T:Start#2", "[[Pour the tea|Pour]] | [[Open the hamper|Hamper]]", "[[Tee eingießen|Pour]] | [[Korb öffnen|Hamper]]"),
		fixLine("T:Pour#0", "You pour <i>two</i> cups.", "Zwei Tassen gießt du ein."),
		fixLine("T:Hamper#1", "[[delay 37m|End]]", "[[delay 17m|End]]"),
		fixLine("T:End#0", "All eaten, sadly.", "Alles weg."),
		fixLine("T:End#7", "All eaten.", "Alles weg."),
		fixLine("S:ui_ok", "OK", `Gut "so", nicht?`),
	}, ","))
	st, v := storyIn(t, pkg, "de")
	if st == nil {
		t.Fatal("no story in de")
	}
	start := st.Passages["Start"].Body
	for _, want := range []string{"$name, der Kessel pfeift.", ">>Also Minze.<<", "[[Tee eingießen|Pour]] | [[Korb öffnen|Hamper]]"} {
		if !strings.Contains(start, want) {
			t.Errorf("no %q in %q", want, start)
		}
	}
	if b := st.Passages["Pour"].Body; !strings.HasPrefix(b, "Zwei Tassen") || !strings.Contains(b, "[[Hamper]]") {
		t.Errorf("Pour %q", b)
	}
	if b := st.Passages["Hamper"].Body; !strings.HasPrefix(b, "Sandwiches") {
		t.Errorf("Hamper %q", b)
	}
	f, err := v.open(v.strs)
	if err != nil {
		t.Fatal(err)
	}
	strs, err := story.ReadStrings(v.strs, f)
	f.Close()
	if err != nil || strs["ui_ok"] != `Gut "so", nicht?` || strs["story_bob_is_busy"] != "Bob hat zu tun" {
		t.Errorf("strings %v %v", strs, err)
	}
	enAfter, _ := storyIn(t, pkg, "en")
	if enBefore.Passages["Start"].Body != enAfter.Passages["Start"].Body {
		t.Error("the English changed")
	}
	out, _ := checkOut("-vv", pkg)
	if want := "translation de: 5 applied, 3 skipped (1 changed source, 1 unknown id, 1 code mismatch, 0 other); 2 texts not translated, left in English"; !strings.Contains(out, want) {
		t.Errorf("no %q in\n%s", want, out)
	}
	if !strings.Contains(out, "StoryData_en.txt (de)") {
		t.Errorf("no label in\n%s", out)
	}
}

// TestTranslationKind: a fix file that doesn't say it is a translation,
// or can't be read, makes no story in a language the package lacks; nor
// does a translation without English.
func TestTranslationKind(t *testing.T) {
	pkg := tweeGame(t, nil)
	line := fixLine("T:End#0", "All eaten.", "Todo comido.")
	path := putFix(t, pkg, "es", "corrections", line)
	if st, _ := storyIn(t, pkg, "es"); st != nil {
		t.Error("corrections made a story")
	}
	if out, _ := checkOut("-v", pkg); !strings.Contains(out, "ignored, as the package has no story in that language") {
		t.Error(out)
	}
	os.WriteFile(path, []byte("{"), 0o600)
	if out, _ := checkOut("-v", pkg); !strings.Contains(out, "can't be used, as it isn't valid JSON of a fix file") {
		t.Error(out)
	}
	putFix(t, pkg, "es", "translation", line)
	st, _ := storyIn(t, pkg, "es")
	if st == nil || st.Passages["End"].Body != "Todo comido." {
		t.Error("no story in es")
	}
}

// TestTweeCorrected: a fix file for a language a Twee package has
// corrects it, by the English lines, where the passage's lines line up.
func TestTweeCorrected(t *testing.T) {
	fr := strings.NewReplacer("All eaten.", "Tout est manger.", "Sandwiches for Bob.\r\n", "").Replace(tweeSrc)
	pkg := tweeGame(t, map[string]string{"StoryData_fr.txt": fr})
	path := putFix(t, pkg, "fr", "corrections", fixLine("T:End#0", "x", "Tout est mangé.")+","+fixLine("T:Hamper#0", "x", "Des sandwichs.")+","+
		fixLine("O:Hamper#0", "x", "[[delay 37m|End]]")+","+fixLine("O:End#0", "x", "Miettes de Bob.")+","+fixLine("O:Pour#0", "Tasses", "Miettes de Bob."))
	if out, code := checkOut("-v", pkg); code != 0 || !strings.Contains(out, "5 changed source") {
		t.Errorf("%d %s", code, out)
	}
	var b strings.Builder
	if code := fixStamp([]string{pkg, path}, &b); code != 0 || !strings.Contains(b.String(), "5 stamped, 0 already up to date, 0 unknown id") {
		t.Fatalf("%d %s", code, b.String())
	}
	st, _ := storyIn(t, pkg, "fr")
	if st.Passages["End"].Body != "Tout est mangé." {
		t.Errorf("End %q", st.Passages["End"].Body)
	}
	if out, _ := checkOut("-v", pkg); !strings.Contains(out, "fixes fr: 2 applied, 3 skipped (0 changed source, 0 unknown id, 0 code mismatch, 3 other)") {
		t.Error(out)
	}
}

// TestTweeOwnLines: a correction names a line of the language's own with
// an O id where its passage has another number of lines than the
// English, and is stamped with that line's fingerprint; one of changed
// text, with other code or past the end is skipped, and a translation
// has none.
func TestTweeOwnLines(t *testing.T) {
	fr := strings.Replace(tweeSrc, "Sandwiches for Bob.\r\n", "Des sandwich.\r\nPour Bob.\r\n", 1)
	pkg := tweeGame(t, map[string]string{"StoryData_fr.txt": fr})
	fixes := fixLine("O:Hamper#0", "Des sandwich.", "Des sandwichs.") + "," + fixLine("O:Hamper#2", "[[delay 37m|End]]", "[[delay 37m|Start]]") + "," +
		fixLine("O:Hamper#1", "Tarte pour Bob.", "Tarte pour Alice.") + "," + fixLine("O:Hamper#3", "Tarte pour Bob.", "Tarte pour Alice.")
	path := putFix(t, pkg, "fr", "corrections", fixes)
	st, v := storyIn(t, pkg, "fr")
	if b := st.Passages["Hamper"].Body; !strings.HasPrefix(b, "Des sandwichs.") || !strings.HasSuffix(b, "Pour Bob.\n[[delay 37m|End]]") {
		t.Errorf("Hamper %q", b)
	}
	if line, _ := v.fix.report(); !strings.Contains(line, "1 applied, 3 skipped (1 changed source, 1 unknown id, 1 code mismatch, 0 other)") {
		t.Error(line)
	}
	var b strings.Builder
	if fixStamp([]string{pkg, path}, &b); !strings.Contains(b.String(), "1 stamped, 2 already up to date, 1 unknown id") {
		t.Error(b.String())
	}
	putFix(t, pkg, "fr", "translation", fixes)
	if st, v = storyIn(t, pkg, "fr"); strings.Contains(st.Passages["Hamper"].Body, "sandwichs") {
		t.Error("used in a translation")
	}
	if line, _ := v.fix.report(); !strings.Contains(line, "0 applied, 4 skipped") {
		t.Error(line)
	}
}

// TestWaypointsTranslated: the same for a waypoints story.
func TestWaypointsTranslated(t *testing.T) {
	dir, pkg := fixGame(t, t.TempDir())
	putFix(t, pkg, "es", "translation", strings.Join([]string{
		fixLine("W:Start#0", "Hello, Bob.", "Hola, Bob."),
		fixLine("C:next#1.title", "Go", "Vete a casa"),
		fixLine("S:ui_ok", "OK", "Vale"),
		fixLine("S:ui_none", "OK", "Vale"),
	}, ","))
	st, v := storyIn(t, dir, "es")
	if st == nil {
		t.Fatal("no story in es")
	}
	var all strings.Builder
	for _, p := range st.Order {
		all.WriteString(st.Passages[p].Body + "\n")
	}
	for _, want := range []string{"Hola, Bob.", "Vete a casa", "[[Stay|", "At the gate."} {
		if !strings.Contains(all.String(), want) {
			t.Errorf("no %q in %s", want, all.String())
		}
	}
	line, warn := v.fix.report()
	if want := "translation es: 3 applied, 1 skipped (0 changed source, 1 unknown id, 0 code mismatch, 0 other); 11 texts not translated, left in English"; line != want || !warn {
		t.Errorf("%q, want %q", line, want)
	}
	if _, cn := cnFiles(t, dir); !strings.Contains(cn, "Halo Bob.") {
		t.Error("cn changed")
	}
}

// TestTranslationCached: a translation made, changed or taken away
// changes the package's story cache key.
func TestTranslationCached(t *testing.T) {
	pkg := tweeGame(t, nil)
	key := func() string { vs, _ := packageVariants(pkg); return packageKey(vs, readerCacheRevisions) }
	none := key()
	path := putFix(t, pkg, "es", "translation", fixLine("T:End#0", "All eaten.", "Todo comido."))
	one := key()
	putFix(t, pkg, "es", "translation", fixLine("T:End#0", "All eaten.", "No queda nada."))
	two := key()
	os.Remove(path)
	if none == "" || none == one || one == two || none != key() {
		t.Error("keys", none, one, two, key())
	}
}

// TestRemoteTranslation: a translation the index lists for the app, into
// a language the package lacks, is downloaded and read; one put beside
// the package by hand wins; with the address gone, the one kept is used.
func TestRemoteTranslation(t *testing.T) {
	es := func(text string) string {
		return `{"lang": "es", "kind": "translation", "fixes": [` + fixLine("W:Start#0", "Hello, Bob.", text) + `]}`
	}
	files := map[string]string{"a/translation.es.json": es("Hola, Bob.")}
	entry := map[string]any{"path": "a/translation.es.json", "kind": "translation", "lang": "es", "packages": []map[string]any{pkgFor("1.0", 1, true)}}
	pkg := remotePkg(t, t.TempDir(), remoteApp, "1.0")
	site := remoteSite(t, files, entry)
	site.use(t, nil)
	has := func(want string) {
		t.Helper()
		st, _ := storyIn(t, pkg, "es")
		if st == nil {
			t.Fatal("no story in es")
		}
		if b := st.Passages[st.Order[0]].Body; !strings.Contains(b, want) {
			t.Errorf("no %q in %q", want, b)
		}
	}
	has("Hola, Bob.")
	if out, _ := checkOut("-vv", pkg); !strings.Contains(out, "es: a/translation.es.json (listed for version 1.0)") {
		t.Error(out)
	}
	hand := pkg + ".fix.es.json"
	os.WriteFile(hand, []byte(es("Buenas, Bob.")), 0o600)
	has("Buenas, Bob.")
	os.Remove(hand)
	site.srv.Close()
	os.Remove(filepath.Join(filepath.Dir(pkg), remoteIndexCache))
	remote.newRun()
	has("Hola, Bob.")
}

// TestSlimTranslated: a slim copy of a package with a translation beside
// it keeps the strings files the translation reads, and plays it as the
// package does.
func TestSlimTranslated(t *testing.T) {
	pkg := tweeGame(t, nil)
	putFix(t, pkg, "de", "translation", fixLine("T:End#0", "All eaten.", "Alles weg."))
	dir := t.TempDir()
	if out, code := slimOut("-v", pkg, "-o", dir); code != 0 || !strings.Contains(out, "1 fix files copied") {
		t.Fatalf("%d\n%s", code, out)
	}
	slim := filepath.Join(dir, "game.slim.zip")
	st, v := storyIn(t, slim, "de")
	if st == nil || st.Passages["End"].Body != "Alles weg." {
		t.Fatal("no story in de")
	}
	f, err := v.open(v.strs)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if strs, err := story.ReadStrings(v.strs, f); err != nil || strs["story_bob_is_busy"] != "Bob hat zu tun" {
		t.Errorf("strings %v %v", strs, err)
	}
}

// TestTranslationLeft: the texts left in English are counted whatever
// shows them, a story's settings can't be translated, its title aside,
// and the package's strings in the language are read with no English
// ones.
func TestTranslationLeft(t *testing.T) {
	src := ":: StoryTitle\nPicnic\n\n:: StoryWaiting\nLater.\n\n:: Start\n[[Garden]]\n[[Cellar]]\n\n:: Garden\n[[delay 13h^Bob is away|Storyteller]]\n\n" +
		":: Cellar\n[[Storyteller]]\n\n:: Storyteller\nOnce, Alice slept.\ngame_over\n"
	dir := filepath.Join(t.TempDir(), "picnic")
	writeFiles(t, dir, map[string]string{"game.apk": apkOf(t, map[string]string{"StoryData_en.txt": src,
		"strings_de.xml": `<resources><string name="story_bob_is_busy">Bob hat zu tun</string></resources>`})})
	pkg := filepath.Join(dir, "game.apk")
	putFix(t, pkg, "de", "translation", fixLine("T:StoryTitle#0", "Picnic", "Picknick")+","+fixLine("T:StoryWaiting#0", "Later.", "Bald."))
	st, v := storyIn(t, pkg, "de")
	if st == nil || st.Title != "Picknick" || !strings.HasSuffix(v.strs, "strings_de.xml") {
		t.Fatalf("%+v", v)
	}
	line, _ := v.fix.report()
	if want := "translation de: 1 applied, 1 skipped (0 changed source, 0 unknown id, 0 code mismatch, 1 other); 4 texts not translated, left in English"; line != want {
		t.Errorf("%q, want %q", line, want)
	}
	putFix(t, pkg, "xq", "translation", "")
	if out, _ := checkOut("-v", pkg); !strings.Contains(out, `game.apk.fix.xq.json: ignored, as storyengine doesn't know the language code "xq"`) {
		t.Error(out)
	}
}

// TestTranslationSetWords: the words a story only shows, set in a line
// of code, are translated, and counted as left while they aren't.
func TestTranslationSetWords(t *testing.T) {
	set := `<<if $rain is 1>><<set $drink = "tea">><<else>><<set $drink = "juice">><<endif>>`
	src := ":: StoryTitle\nPicnic\n\n:: Start\n" + set + "\nAlice pours the <<$drink>>.\ngame_over\n"
	dir := filepath.Join(t.TempDir(), "picnic")
	writeFiles(t, dir, map[string]string{"game.apk": apkOf(t, map[string]string{"StoryData_en.txt": src})})
	pkg := filepath.Join(dir, "game.apk")
	most := fixLine("T:StoryTitle#0", "Picnic", "Picknick") + "," + fixLine("T:Start#1", "Alice pours the <<$drink>>.", "Alice gießt <<$drink>> ein.")
	putFix(t, pkg, "de", "translation", most)
	_, v := storyIn(t, pkg, "de")
	if line, _ := v.fix.report(); !strings.HasSuffix(line, "; 1 texts not translated, left in English") {
		t.Error(line)
	}
	putFix(t, pkg, "de", "translation", most+","+fixLine("T:Start#0", set, strings.NewReplacer("tea", "Tee", "juice", "Saft").Replace(set)))
	st, v := storyIn(t, pkg, "de")
	if line, _ := v.fix.report(); line != "translation de: 3 applied, 0 skipped (0 changed source, 0 unknown id, 0 code mismatch, 0 other)" {
		t.Error(line)
	}
	if b := st.Passages["Start"].Body; !strings.Contains(b, `"Tee"`) || !strings.Contains(b, `"Saft"`) || strings.Contains(b, "juice") {
		t.Errorf("%q", b)
	}
}

// TestTranslationBase: a translation with a base is the package's story
// in that language with the file's lines in it, beside the base, which
// stays as it was, both listed; one whose base the package lacks is
// ignored.
func TestTranslationBase(t *testing.T) {
	es := strings.NewReplacer("All eaten.", "Todo comido.", "You pour", "Sirves", "Sandwiches for Bob.", "Bocadillos para Bob.").Replace(tweeSrc)
	pkg := tweeGame(t, map[string]string{"StoryData_es.txt": es,
		"strings_es.xml": `<resources><string name="ui_ok">Vale</string><string name="story_bob_is_busy">Bob no puede</string></resources>`})
	write := func(base string) {
		t.Helper()
		fixes := fixLine("T:Hamper#0", "Sandwiches for Bob.", "Emparedados para Bob.") + "," + fixLine("S:ui_ok", "OK", "Dale")
		if err := os.WriteFile(pkg+".fix.es-419.json", []byte(`{"lang": "es-419", "kind": "translation", "base": "`+base+`", "fixes": [`+fixes+`]}`), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("es")
	st, v := storyIn(t, pkg, "es-419")
	if st == nil {
		t.Fatal("no story in es-419")
	}
	if a, b := st.Passages["Hamper"].Body, st.Passages["End"].Body; !strings.HasPrefix(a, "Emparedados") || b != "Todo comido." {
		t.Errorf("%q %q", a, b)
	}
	if strs := v.fix.readStrs(v.strs); strs["story_bob_is_busy"] != "Bob no puede" {
		t.Errorf("strings %v", strs)
	}
	if was, _ := storyIn(t, pkg, "es"); !strings.HasPrefix(was.Passages["Hamper"].Body, "Bocadillos") {
		t.Error("the base changed")
	}
	if line, warn := v.fix.report(); warn || line != "translation es-419: 2 applied, 0 skipped (0 changed source, 0 unknown id, 0 code mismatch, 0 other); the rest as in the package's es" {
		t.Errorf("%v %q", warn, line)
	}
	if langLabel("es") == langLabel("es-419") || langFlag("es") == langFlag("es-419") {
		t.Error("the two look the same in the menu")
	}
	write("fr")
	if st, _ := storyIn(t, pkg, "es-419"); st != nil {
		t.Error("a story with no base")
	}
	if out, _ := checkOut("-v", pkg); !strings.Contains(out, `ignored, as the package has no story in "fr", its base`) {
		t.Error(out)
	}
}

// TestTranslationBaseWaypoints: a waypoints story made from another of
// the package's languages is listed beside it, which stays as it was.
func TestTranslationBaseWaypoints(t *testing.T) {
	_, pkg := fixGame(t, t.TempDir())
	body := `{"lang": "es-419", "kind": "translation", "base": "cn", "fixes": [` + fixLine("W:Start#0", "Hello, Bob.", "Hola, Bob.") + `]}`
	if err := os.WriteFile(pkg+".fix.es-419.json", []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	text := func(code string) string {
		t.Helper()
		st, _ := storyIn(t, pkg, code)
		if st == nil {
			t.Fatalf("no story in %s", code)
		}
		return st.Passages[st.Order[0]].Body
	}
	if was, now := text("cn"), text("es-419"); !strings.Contains(was, "Halo Bob.") || !strings.Contains(now, "Hola, Bob.") || !strings.Contains(now, "hier Bob.") {
		t.Errorf("base %q\nmade from it %q", was, now)
	}
}
