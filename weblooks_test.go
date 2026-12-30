package main

import (
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestWebLooks checks each of the chat player's own looks: it has every
// colour the first has, light and dark, words that can be read on what is
// behind them, and its name in the docs.
func TestWebLooks(t *testing.T) {
	type look struct {
		Name string `json:"name"`

		L map[string]string `json:"light"`
		D map[string]string `json:"dark"`
	}
	var got map[string]look
	webParts(t, []string{"const LOOKS = "}, `console.log(JSON.stringify(LOOKS));`, &got)
	doc, err := os.ReadFile("docs/campfire/looks.md")
	if err != nil {
		t.Fatal(err)
	}
	_, row, _ := strings.Cut(string(doc), "| `skin` |")
	row, _, _ = strings.Cut(row, "\n")
	lum := func(c string) float64 {
		var v [3]float64
		for i := range v {
			n := 0
			for _, r := range c[1+2*i : 3+2*i] {
				n = n*16 + strings.IndexRune("0123456789abcdef", r)
			}
			if v[i] = float64(n) / 255; v[i] <= 0.03928 {
				v[i] /= 12.92
			} else {
				v[i] = math.Pow((v[i]+0.055)/1.055, 2.4)
			}
		}
		return 0.2126*v[0] + 0.7152*v[1] + 0.0722*v[2]
	}
	pairs := [][2]string{{"text", "background"}, {"text", "panel"}, {"text", "button"}, {"muted", "background"}, {"muted", "panel"}, {"bubbleText", "bubble"}, {"mineText", "mine"}, {"accentText", "accent"}, {"active", "panel"}, {"active", "button"}, {"waitText", "wait"}}
	def := got["default"]
	if len(got) < 2 || len(def.L) == 0 {
		t.Fatalf("%d looks", len(got))
	}
	for id, l := range got {
		if !strings.Contains(row, "`"+id+"`") {
			t.Errorf("%s isn't in the docs' list of looks", id)
		}
		for mode, c := range map[string]map[string]string{"light": l.L, "dark": l.D} {
			var miss []string
			for k := range def.L {
				if len(c[k]) != 7 {
					miss = append(miss, k)
				}
			}
			if slices.Sort(miss); len(miss) > 0 {
				t.Errorf("%s %s: no colour for %v", id, mode, miss)
				continue
			}
			for _, p := range pairs {
				a, b := lum(c[p[0]]), lum(c[p[1]])
				if r := (max(a, b) + 0.05) / (min(a, b) + 0.05); r < 4.5 {
					t.Errorf("%s %s: %s on %s has a contrast of %.2f, less than 4.5", id, mode, p[0], p[1], r)
				}
			}
		}
	}
}

// A look can have a name of its own in Chinese.
func TestWebLookNames(t *testing.T) {
	var got []string
	webChat(t, webCode(t, []string{"const LOOKS = ", "const LOOK_DEFAULT = "})+`const out = []; for (const l of ["en", "ja", "zh"]) { CHATWORDS.use(l); out.push(lookName("wegossip"), lookName("whazzup")); } console.log(JSON.stringify(out));`, &got)
	if want := []string{"WeGossip", "Whazzup", "WeGossip", "Whazzup", "伪信", "Whazzup"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Each look has rules of its own for the parts of the screens, not only
// colours, and a doodle beside its name; none is left of a look that is
// gone. All send with the same paper plane, and none letters its choices.
func TestWebLookSheets(t *testing.T) {
	var got struct{ Looks, Doodles []string }
	webParts(t, []string{"const LOOKS = ", "const DOODLES = "}, `console.log(JSON.stringify({ Looks: Object.keys(LOOKS), Doodles: Object.keys(DOODLES) }));`, &got)
	b, err := os.ReadFile("web/player.html")
	if err != nil {
		t.Fatal(err)
	}
	page := string(b)
	_, css, ok := strings.Cut(page, "/* CS-BEGIN */")
	css, _, _ = strings.Cut(css, "</style>")
	if !ok || len(got.Looks) < 9 {
		t.Fatalf("%d looks", len(got.Looks))
	}
	for _, id := range got.Looks {
		if n := strings.Count(css, "\n#cs."+id+" "); n < 10 {
			t.Errorf("%s has %d rules of its own", id, n)
		}
		for _, part := range []string{".krow", "#csChat>header", ".kopt", ".kown"} {
			if !regexp.MustCompile(`#cs(?:\.` + id + `|:is\([^)]*\.` + id + `\b[^)]*\))[^{}]*` + regexp.QuoteMeta(part)).MatchString(css) {
				t.Errorf("%s has no rule for %s", id, part)
			}
		}
		if slices.Contains(got.Doodles, id) == (id == "default") {
			t.Errorf("%s: a doodle: %v", id, id == "default")
		}
	}
	for _, id := range got.Doodles {
		if !slices.Contains(got.Looks, id) {
			t.Errorf("doodle %s: not in LOOKS", id)
		}
	}
	for _, m := range regexp.MustCompile(`#cs\.([a-z]+)`).FindAllStringSubmatch(css, -1) {
		if !slices.Contains(append(got.Looks, "log", "open"), m[1]) {
			t.Errorf("#cs.%s: not in LOOKS", m[1])
		}
	}
	if n := strings.Count(page, `<button aria-label="${esc(word("send"))}">${PLANE}</button>`); n != 1 {
		t.Errorf("%d send buttons with the plane", n)
	}
	if strings.Contains(page, "<kbd") {
		t.Error("choices have letters")
	}
}

// TestWebPhones: each phone web/phone.html draws is that of a look of the
// player, which all have one, and has both a drawing and rules of its own.
func TestWebPhones(t *testing.T) {
	var looks, names []string
	webParts(t, []string{"const LOOKS = "}, `console.log(JSON.stringify(Object.keys(LOOKS)));`, &looks)
	b, err := os.ReadFile("web/phone.html")
	if err != nil {
		t.Fatal(err)
	}
	b = regexp.MustCompile(`(?s)<!--.*?-->`).ReplaceAll(b, nil)
	drawn, ruled := map[string]bool{}, map[string]bool{"plain": true}
	for _, m := range regexp.MustCompile(`<template id="ph-(\w+)"(?: data-room)?>`).FindAllSubmatch(b, -1) {
		drawn[string(m[1])] = true
	}
	for _, m := range regexp.MustCompile(`(?m)^#ph\.(\w+)`).FindAllSubmatch(b, -1) {
		ruled[string(m[1])] = true
	}
	for _, id := range looks {
		if !drawn[id] {
			t.Errorf("no phone for the look %s", id)
		}
	}
	for id := range drawn {
		if !slices.Contains(looks, id) || !ruled[id] {
			t.Errorf("the phone %s: a look %v, rules %v", id, slices.Contains(looks, id), ruled[id])
		}
	}
	for id := range ruled {
		if !drawn[id] && id != "plain" && id != "on" {
			t.Errorf("rules for the phone %s, which isn't drawn", id)
		}
	}
	// (the player puts its own on the phone, over those of the rules)
	webParts(t, []string{"const LOOK_VARS = "}, `console.log(JSON.stringify([...Object.values(LOOK_VARS), "r", "rs", "rface", "rkey"]));`, &names)
	for _, m := range regexp.MustCompile(`(?m)^#ph\.(\w+)(?:\.dark)? \{(.*)`).FindAllSubmatch(b, -1) {
		for _, v := range regexp.MustCompile(`--(\w+):`).FindAllSubmatch(m[2], -1) {
			if slices.Contains(names, string(v[1])) {
				t.Errorf("the phone %s sets --%s, which the player's own takes the place of", m[1], v[1])
			}
		}
	}
	if regexp.MustCompile(`(?:src|href)="(?:https?:)?//|url\(["']?https?:`).Match(b) {
		t.Error("the phones load something from elsewhere")
	}
}

// TestWebNamesOnce: no function or class of the player has the name of
// another, which would take its place without a word.
func TestWebNamesOnce(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("web", "player.html"))
	if err != nil {
		t.Fatal(err)
	}
	// (what stands in for a cut part has the names of that part: scripts/storyonly.js)
	b = regexp.MustCompile(`(?s)/\* \[STORY-ONLY\n.*?\nSTORY-ONLY\] \*/`).ReplaceAll(b, nil)
	webNamesOnce(t, b, 500)
	// (before its indentation goes, which tells the page's own names from those inside its functions)
	b, err = exec.Command("node", "-e", `process.stdout.write(require("./scripts/storyonly.js").only(require("fs").readFileSync("web/player.html", "utf8")))`).Output()
	if err != nil {
		t.Fatal(err)
	}
	webNamesOnce(t, b, 200)
}

func webNamesOnce(t *testing.T, b []byte, least int) {
	seen := map[string]int{}
	for _, m := range regexp.MustCompile(`(?m)^(?:async )?(?:function\*?|class) ([\w$]+)[ (]`).FindAllSubmatch(b, -1) {
		if seen[string(m[1])]++; seen[string(m[1])] == 2 {
			t.Errorf("the player has more than one %s", m[1])
		}
	}
	if len(seen) < least {
		t.Errorf("only %d names were found", len(seen))
	}
}
