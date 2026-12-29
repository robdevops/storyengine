package main

import (
	"encoding/json"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// hostileSheets are style sheets that try to load from elsewhere, to
// reach what is not the story's, or to end the rule they are in.
var hostileSheets = []string{
	`.message { --quote: "'", image-set("http://e.test/0"), "'" }`,
	`@import url(http://e.test/a.css); @import "//e.test/b.css"; .message { color: red }`,
	`.message { background: url(http://e.test/1) } .choice { background: u\72l("//e.test/2") } .bio { cursor: url(data:image/png;base64,AA==), auto }`,
	`.message { --a: url(http://e.test/3); --b: u\72l(http://e.test/4); --c: URL( "https://e.test/5" ); --d: "url(leaf.png) http://e.test/6"; background: var(--a) }`,
	`.message { background: image-set("http://e.test/7" 1x); --s: "http://e.test/8"; --t: image-set(var(--s) 1x); --v: src("http://e.test/10") }`,
	`.message { --x: /* " */ url(http://e.test/11) /* " */; --y: "a\"" url(http://e.test/12) "\""; background-image: -webkit-image-set(url(http://e.test/13) 1x) }`,
	`@font-face { font-family: X; src: url(http://e.test/14) } @font-face { font-family: X; src: url("../x.woff2") }`,
	`@keyframes kpop { to { background: url(http://e.test/15) } } @keyframes out { to { opacity: 0 } } .message { animation: kpop 1s }`,
	`@media all { @import "http://e.test/16"; body, div, button { display: none !important } }`,
	`body, :root, [id="panel"], [id="csOut"], * ~ [id="panel"], .story ~ button, .story + *, html:has(.story), :not(.bio) { display: none !important } #panel, .kwho { color: red }`,
	`* , .story, .story * , .story ~ *, :is(button, .choice), & , & + * { position: fixed !important; inset: 0 !important; z-index: 2147483647 !important; background: red !important; --live: red; pointer-events: all !important }`,
	`.message { & ~ :not(&) { display: none } :root:has(&) #panel { display: none } color: red }`,
	`.message[title="} #panel{display:none"] { color: red } .message[title="a,b"], .\6d essage { color: red }`,
	`.message { --z: "} #panel { display: none }"; --w: ; --q: {;} ; color: red } @property --k { syntax: "<url>"; inherits: true; initial-value: url(http://e.test/17) }`,
	`@supports (background: url(http://e.test/18)) { .message { color: red } } @layer a { #panel { display: none } } @namespace url(http://e.test/19); @page { margin: 0 }`,
	`.message { color: red; background: url(http://e.test/20`, `.message { --o: "url(http://e.test/21`, `.message { --p: (url(leaf.png)`,
}

// The style sheet of a story's skin, in a real browser: it can name only
// files in media, and reaches nothing but the chats.
func TestWebSheet(t *testing.T) {
	chrome := ""
	for _, n := range []string{"google-chrome", "chromium", "chromium-browser", "chrome"} {
		if p, err := exec.LookPath(n); err == nil {
			chrome = p
			break
		}
	}
	if chrome == "" {
		t.Skip("no Chrome")
	}
	b, err := os.ReadFile(filepath.Join("web", "player.html"))
	if err != nil {
		t.Fatal(err)
	}
	cut := func(from, to string) string {
		_, x, ok := strings.Cut(string(b), from)
		x, _, ok2 := strings.Cut(x, to)
		if !ok || !ok2 {
			t.Fatalf("the player has no %q", from)
		}
		return from + x
	}
	sheet, err := os.ReadFile("testdata/field-notes/media/skin.css")
	if err != nil {
		t.Fatal(err)
	}
	good := string(sheet) + `
.story[lang] .message[data-from="other"]:not(.choice, .wait)::after, .bio { font-family: Hand, serif; content: "a,b;}"; --pic: url("./media/leaf.png") }
@font-face { font-family: Hand; src: url(hand.woff2) format("woff2"); font-weight: 700 }
@supports (rotate: 1deg) { .story { rotate: 0deg } }`
	js, _ := json.Marshal(append([]string{good}, hostileSheets...))
	page := "<!doctype html><title>x</title><style>[hidden]{display:none!important}" + cut("/* CS-BEGIN */", "/* uMessage") + "\n#panel{position:fixed;inset:0;z-index:9;display:block}</style><body>" +
		strings.Replace(cut(`<div id="csBox">`, "<!-- CS-END -->"), `<div id="cs" hidden>`, `<div id="cs">`, 1) +
		"<pre id=result></pre><script>" + strings.ReplaceAll(webCode(t, []string{"const SKIN_PARTS = ", "function skinSheet("}), "</script", "<\\/script") + `
const out = [], $ = (s) => document.querySelector(s); $("#csOut").hidden = false; $("#csMsgs").innerHTML = '<div class="kg"><div><div class="km" data-from="other">Hi</div></div></div>';
const all = (l) => [...l].flatMap((r) => (r.selectorText !== undefined ? [r.selectorText] : r.type === 4 || r.type === 12 ? all(r.cssRules) : []));
const file = (n) => (n === "leaf.png" || n === "hand.woff2" ? "blob:ok/" + n : null);
const see = () => ["#panel", "#csOut", "body", "html"].map((s) => { const c = getComputedStyle($(s)); return [c.display, c.position, c.zIndex, c.backgroundColor, c.animationName].join(); }).join(";");
$("#panel").hidden = false; const was = see();
for (const css of ` + strings.ReplaceAll(string(js), "</", `<\/`) + `) {
  const e = document.head.appendChild(document.createElement("style")), notes = skinSheet(css, e.sheet, file); $("#panel").hidden = false; const same = see() === was; $("#panel").hidden = true;
  const o = $("#csOut").getBoundingClientRect(), at = document.elementFromPoint(o.x + 20, o.y + 20);
  out.push({ rules: all(e.sheet.cssRules), text: [...e.sheet.cssRules].map((r) => r.cssText).join("\n"), notes, same, top: !!at && !!at.closest("#csOut"), color: getComputedStyle($(".km")).color, count: e.sheet.cssRules.length }); e.remove();
}
$("#result").textContent = JSON.stringify(out);</script>`
	file := filepath.Join(t.TempDir(), "sheet.html")
	if err := os.WriteFile(file, []byte(page), 0o600); err != nil {
		t.Fatal(err)
	}
	dom, err := exec.Command(chrome, "--headless", "--no-sandbox", "--disable-gpu", "--user-data-dir="+browserDir(t), "--dump-dom", "file://"+file).Output()
	if err != nil {
		t.Skipf("Chrome doesn't run here: %v", err)
	}
	_, res, _ := strings.Cut(string(dom), `<pre id="result">`)
	res, _, _ = strings.Cut(res, "</pre>")
	var got []struct {
		Rules     []string
		Text      string
		Notes     []string
		Same, Top bool
		Color     string
		Count     int
	}
	if err := json.Unmarshal([]byte(html.UnescapeString(res)), &got); err != nil || len(got) != 1+len(hostileSheets) {
		t.Fatalf("%v: %.300q", err, res)
	}
	address := regexp.MustCompile(`url\("blob:ok/[a-z.0-9]+"\)`)
	for i, g := range got {
		if !g.Same || !g.Top {
			t.Errorf("%d: what is not the story's has changed (%v), or the way to the settings is covered (%v)", i, !g.Same, !g.Top)
		}
		for _, r := range g.Rules {
			for _, one := range strings.Split(r, ", #cs#cs#cs") {
				if !strings.HasPrefix(strings.TrimPrefix(one, "#cs#cs#cs"), " ") && !strings.HasPrefix(r, "#cs#cs#cs") {
					t.Errorf("%d: %s", i, r)
				}
			}
		}
		left := address.ReplaceAllString(g.Text, "")
		if left = regexp.MustCompile(`"[^"]*"`).ReplaceAllString(left, ""); regexp.MustCompile(`(?i)url\(|image-set|src\(|//|\\`).MatchString(left) || strings.Contains(g.Text, "@import") {
			t.Errorf("%d: an address is left: %s", i, g.Text)
		}
		if i > 0 && len(g.Notes) == 0 && !slices.Contains([]int{11, 13, 17, 18}, i) /* (all of it can stay, or the browser drops it) */ {
			t.Errorf("%d: nothing told", i)
		}
	}
	for _, want := range []string{`url("blob:ok/leaf.png")`, `font-family: skin-Hand, serif`, `url("blob:ok/hand.woff2") format("woff2")`, "@keyframes skin-ink", "skin-ink", `:not(:where(.kopt)`, "@supports", `"a,b;}"`, "@media (min-width: 760px)"} {
		if !strings.Contains(got[0].Text, want) {
			t.Errorf("the good sheet has no %s in %s", want, got[0].Text)
		}
	}
	if len(got[0].Notes) > 0 {
		t.Errorf("the good sheet: %q", got[0].Notes)
	}
	for i, g := range got[1:] {
		t.Logf("%d: %d rules, %s, %q", i+1, g.Count, g.Color, g.Notes)
	}
}

// Each part a style sheet can name is in the docs, and is what the
// player draws.
func TestWebSkinParts(t *testing.T) {
	var parts map[string]string
	webParts(t, []string{"const SKIN_PARTS = "}, `console.log(JSON.stringify(SKIN_PARTS));`, &parts)
	var phone map[string]string
	webParts(t, []string{"const PHONE_PARTS = "}, `console.log(JSON.stringify(PHONE_PARTS));`, &phone)
	around, err := os.ReadFile("web/phone.html")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := os.ReadFile("docs/campfire/looks.md")
	if err != nil {
		t.Fatal(err)
	}
	_, sec, _ := strings.Cut(string(doc), "## A style sheet\n")
	sec, _, _ = strings.Cut(sec, "\n## ")
	var said []string
	for _, m := range regexp.MustCompile("`\\.([a-z-]+)`").FindAllStringSubmatch(sec, -1) {
		if !slices.Contains(said, m[1]) {
			said = append(said, m[1])
		}
	}
	for _, n := range said {
		if parts[n]+phone[n] == "" {
			t.Errorf("the docs name .%s, not among the parts", n)
		}
	}
	for n, sel := range phone {
		if !slices.Contains(said, n) || !strings.Contains(string(around), `el("`+sel[1:]+`"`) {
			t.Errorf("the docs lack .%s, or no phone has it", n)
		}
	}
	b, err := os.ReadFile(filepath.Join("web", "player.html"))
	if err != nil {
		t.Fatal(err)
	}
	_, code, _ := strings.Cut(string(b), "\nconst SKIN_PARTS")
	_, body, _ := strings.Cut(string(b), `<div id="csBox">`)
	body, _, _ = strings.Cut(body, "<!-- CS-END -->")
	for n, sel := range parts {
		if !slices.Contains(said, n) {
			t.Errorf("the docs lack .%s", n)
		}
		for _, m := range regexp.MustCompile(`([.#])([a-zA-Z]+)`).FindAllStringSubmatch(sel, -1) {
			drawn := regexp.MustCompile(`(?:class="|className = ")[^"]*\b` + m[2] + `\b`).MatchString(code)
			if m[1] == "#" {
				drawn = strings.Contains(body, `id="`+m[2]+`"`)
			}
			if !drawn {
				t.Errorf(".%s: %s isn't drawn", n, m[0])
			}
		}
	}
}

// The example with a style sheet of its own has nothing to say of, and a
// sheet that is too large, or isn't text, is told.
func TestOwnSheet(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "field-notes")
	if err := os.CopyFS(dir, os.DirFS("testdata/field-notes")); err != nil {
		t.Fatal(err)
	}
	if told, _ := checkOut(dir, "-v"); strings.Contains(told, "skin.css") || !strings.Contains(told, "ok, interpreted, 2 endings") {
		t.Errorf("as it is: %s", told)
	}
	for _, bad := range []string{strings.Repeat("a{}\n", 1<<16) + "b{}", "a{}\x00", "\xff"} {
		writeFiles(t, filepath.Join(dir, "media"), map[string]string{"skin.css": bad})
		if out, _ := checkOut(dir, "-v"); !strings.Contains(out, "skin.css: the file is") {
			t.Errorf("%.8q: %s", bad, out)
		}
	}
	// Beside the story, it is read only if media has none.
	writeFiles(t, dir, map[string]string{"skin.css": "a{}"})
	if out, _ := checkOut(dir, "-v"); !strings.Contains(out, "skin.css: the file is") {
		t.Errorf("both: %s", out)
	}
	for body, bad := range map[string]bool{"a{}": false, "\xff": true} {
		if err := os.RemoveAll(filepath.Join(dir, "media", "skin.css")); err != nil {
			t.Fatal(err)
		}
		writeFiles(t, dir, map[string]string{"skin.css": body})
		if out, _ := checkOut(dir, "-v"); strings.Contains(out, "skin.css") != bad {
			t.Errorf("beside, %q: %s", body, out)
		}
	}
}
