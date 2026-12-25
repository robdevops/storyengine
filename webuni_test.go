package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/storyengine/internal/crunch"
	"github.com/robdevops/storyengine/internal/nodechat"
	"github.com/robdevops/storyengine/story"
)

// webUni runs script in Node with the web player's own code for the chat
// games made with Unity before it, and gives what it prints, as JSON, to
// out. The test is skipped where there is no Node.
func webUni(t *testing.T, script string, out any, args ...string) {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	b, err := os.ReadFile(filepath.Join("web", "player.html"))
	if err != nil {
		t.Fatal(err)
	}
	page := string(b)
	part := func(from, to string) string {
		_, code, ok := strings.Cut(page, from)
		code, _, ok2 := strings.Cut(code, to)
		if !ok || !ok2 {
			t.Fatalf("the player's code for these games isn't where it was: %q to %q", from, to)
		}
		return from + code
	}
	const stubs = `
const readBytes = async (blob, at, n) => new Uint8Array(await blob.slice(at, at + n).arrayBuffer());
const stemOf = (n) => n.split(/[\\/]/).pop().replace(/\.[^.]+$/, "");
`
	code := stubs + part("function unLZ4(", "\n// The assemblies of an assembly store") +
		part("\nconst UNI = (() =>", "\n/* ---------- a chat game made with Unity (its story a graph")
	file := filepath.Join(t.TempDir(), "run.js")
	if err := os.WriteFile(file, []byte(code+"\n"+script), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(node, append([]string{file}, args...)...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	b, err = cmd.Output()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, stderr.String())
	}
	if err := json.Unmarshal(b, out); err != nil {
		t.Fatalf("%v in %q", err, b)
	}
}

// uniTurns plays the graph story d in lang with a seed, answering "Bob"
// where a word is asked for: a row for each line, with its waits in ms,
// and for each stop.
func uniTurns(t *testing.T, d *canvasData, lang string, seed uint32) (out []string) {
	t.Helper()
	e, err := nodechat.New(d.nodes, nodechat.Options{Lang: lang, Now: time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC),
		Picture: func(p nodechat.Pic) string { return p.File }, Text: func(s string) (string, bool) { return d.set.Text(s, lang) }})
	if err != nil {
		t.Fatal(err)
	}
	var state []byte
	target, vars := story.EngineStart, story.Vars{}
	for len(out) < 1000 {
		r, err := e.Step(state, target, vars)
		if err != nil {
			t.Fatal(err)
		}
		for i, l := range r.Lines {
			var idle, typing int64
			for _, w := range r.Waits[i] {
				if w.Typing {
					typing += w.D.Milliseconds()
				} else {
					idle += w.D.Milliseconds()
				}
			}
			out = append(out, fmt.Sprint(l, " ", idle, " ", typing, " ", r.System[i], " ", r.Player[i]))
		}
		state, target, vars = r.State, story.EngineGo, nil
		switch {
		case r.End:
			return append(out, "end")
		case r.Delay > 0:
			out = append(out, fmt.Sprint("wait ", r.Delay.Milliseconds()))
		case r.Input != nil:
			out, vars = append(out, "ask "+r.Input.Ask), story.Vars{nodechat.AnswerVar: "Bob"}
		case len(r.Choices) > 0:
			var w []string
			for _, c := range r.Choices {
				w = append(w, c.Text)
			}
			seed = (seed*1103515245 + 12345) & 0x7fffffff
			out, target = append(out, "choose "+strings.Join(w, "|")), r.Choices[int(seed>>8)%len(w)].Target
		default:
			out = append(out, "next")
		}
	}
	return out
}

// TestWebUniPlays: the web player reads an Android package's Unity data
// (its bundle, the fields of its scripts from the program, its texts and
// graph), and plays the story as storyengine does: the same lines, waits,
// choices and questions, on plays with the same seeds in each language.
func TestWebUniPlays(t *testing.T) {
	dir := t.TempDir()
	apk, err := os.ReadFile(nodesAPK(t, dir))
	if err != nil {
		t.Fatal(err)
	}
	data := filepath.Join(dir, "x")
	writeTree(t, data, zipFiles(t, apk))
	d, err := buildCanvasGame(filepath.Join(data, filepath.FromSlash(glueAndroid)))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{}
	for _, lang := range []string{"en", "de"} {
		for seed := uint32(1); seed <= 8; seed++ {
			want[fmt.Sprint(lang, seed)] = uniTurns(t, d, lang, seed)
		}
	}
	var got struct {
		Langs []string
		Plays map[string][]string
		Kept  bool
	}
	webUni(t, `
const fs = require("fs"), D = process.argv[2], blob = (p) => new Blob([fs.readFileSync(p)]);
(async () => {
  const b = await UNI.Build.open(new Map([["data.unity3d", blob(D + "/assets/bin/Data/data.unity3d")]]));
  const im = await IL2.Image.open(blob(D + "/lib/arm64-v8a/libil2cpp.so"), new Uint8Array(fs.readFileSync(D + "/assets/bin/Data/Managed/Metadata/global-metadata.dat")));
  const L = new IL2.Layouts(im), lay = (s) => L.script(s); for (const n of b.list()) await b.load(n);
  // (as the player keeps them: read back from JSON)
  const g = JSON.parse(JSON.stringify(new NODES.Reader(b, lay).read())), set = NODES.tables(b, lay), langs = NODES.languages(set), plays = {}; let kept = true;
  for (const [code, raw] of langs) for (let seed = 1; seed <= 8; seed++) {
    const E = new NODES.Engine(g, { text: NODES.lookup(JSON.parse(JSON.stringify(NODES.texts(set, raw)))), lang: code, now: new Date(2025, 5, 1) }), out = (plays[code + seed] = []); let p = E.play(), x = seed; p.begin();
    while (out.length < 1000) {
      const r = p.go(); for (const l of p.lines) out.push([l.text, l.idle, l.typing, !!l.sys, !!l.me].join(" ")); p.lines = []; p.last = p.now;
      if (r === "end") { if (!p.chapter()) { out.push("end"); break; } out.push("next"); p.now = p.last = 0; p.begin(); continue; }
      if (r === "out") { out.push("out"); break; }
      if (r === "wait") { out.push("wait " + p.wait); continue; }
      if (p.typed()) { out.push("ask " + p.asked(p.typed())); p.answer("Bob"); continue; }
      // (saved and taken up again at each choice)
      const s = JSON.stringify(p.s), q = E.play(JSON.parse(s)); q.now = p.now; q.last = p.last; kept = kept && JSON.stringify(q.s) === s; p = q;
      const o = p.offers(); out.push("choose " + p.offerWords(o).join("|")); x = (Math.imul(x, 1103515245) + 12345) & 0x7fffffff; p.take(o[(x >>> 8) % o.length]);
    }
  }
  console.log(JSON.stringify({ langs: langs.map((l) => l[0]), plays, kept }));
})();`, &got, data)
	if !reflect.DeepEqual(got.Langs, []string{"en", "de"}) || !got.Kept {
		t.Errorf("languages %v, kept %v", got.Langs, got.Kept)
	}
	for k, w := range want {
		if g := got.Plays[k]; !reflect.DeepEqual(g, w) {
			t.Errorf("play %s:\n%s\nwant\n%s", k, strings.Join(g, "\n"), strings.Join(w, "\n"))
		}
	}
}

// TestWebUniPictures: the web player decodes textures as storyengine
// does, whole and in part.
func TestWebUniPictures(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	type pic struct {
		F, W, H int
		Data    []byte
	}
	var pics []pic
	var want []string
	for _, f := range []struct{ format, block int }{{34, 8}, {45, 8}, {47, 16}} {
		p := pic{f.format, 30, 21, make([]byte, 8*6*f.block)}
		r.Read(p.Data)
		m, err := crunch.Texture(p.F, p.W, p.H, p.Data)
		if err != nil {
			t.Fatal(err)
		}
		pics = append(pics, p)
		want = append(want, base64.StdEncoding.EncodeToString(m.Pix))
		var cut []byte
		for y := 4; y < 4+11; y++ {
			cut = append(cut, m.Pix[y*m.Stride+5*4:y*m.Stride+(5+17)*4]...)
		}
		want = append(want, base64.StdEncoding.EncodeToString(cut))
	}
	in, _ := json.Marshal(pics)
	file := filepath.Join(t.TempDir(), "in.json")
	if err := os.WriteFile(file, in, 0o600); err != nil {
		t.Fatal(err)
	}
	var got []string
	webUni(t, `
const out = [], b64 = (a) => Buffer.from(a.buffer, a.byteOffset, a.length).toString("base64");
for (const p of JSON.parse(require("fs").readFileSync(process.argv[2], "utf8"))) {
  const d = new Uint8Array(Buffer.from(p.Data, "base64")), t = { fmt: p.F, w: p.W, h: p.H };
  out.push(b64(PIX.pixels(t, d, 0, 0, 0, p.W, p.H)));
  const from = (p.H - 15) >> 2, row = 8 * (p.F === 47 ? 16 : 8); out.push(b64(PIX.pixels(t, d.slice(from * row), from, 5, p.H - 15, 17, 11)));
}
console.log(JSON.stringify(out));`, &got, file)
	if !reflect.DeepEqual(got, want) {
		t.Error("the pictures differ")
	}
}

// TestWebUniLayout: the web player lays out a Unity screen as Unity does:
// anchors and pivots, a canvas scaled to the screen, a column of bubbles
// as high as their texts, a grid, parts sized to fit and kept in shape.
func TestWebUniLayout(t *testing.T) {
	var got map[string][]float64
	webUni(t, `
const ui = new UGUI.UI({ b: { at: () => null }, measure: (h, st, w) => (w == null ? [h.length * 10, 12] : [Math.min(w, h.length * 10), 12 * Math.ceil(h.length * 10 / w)]), pictures: { emoji: (s) => s } });
const node = (name, r, comps, kids) => {
  const n = Object.assign(Object.create(UGUI.Node.prototype), { ui, name, on: true, up: null, kids: kids || [], am: [r[0], r[1]], aM: [r[2], r[3]], pos: [r[4], r[5]], size: [r[6], r[7]], piv: [r[8], r[9]], sc: Array(2).fill(1), rot: 0, x: 0, y: 0, w: 0, h: 0, alpha: 1 });
  n.comps = (comps || []).map(([cls, v, on]) => ({ cls, v, on: on !== false, n, up: [] })); for (const k of n.kids) k.up = n; return n;
};
const text = (s) => ["TextMeshProUGUI", { m_text: s, m_fontSize: 12, m_enableWordWrapping: true }], box = [0, 1, 0, 1, 0, 0, 0, 0, 0.5, 0.5];
const column = { m_Spacing: 4, m_Padding: { m_Left: 10, m_Right: 10, m_Top: 5, m_Bottom: 5 }, m_ChildControlWidth: 1, m_ChildControlHeight: 1 };
const root = node("root", [0, 0, 0, 0, 0, 0, 0, 0, 0, 0], [["CanvasScaler", { m_UiScaleMode: 1, m_ReferenceResolution: { x: 200, y: 400 }, m_MatchWidthOrHeight: 0 }]], [
  node("corner", [1, 0, 1, 0, -5, 5, 20, 10, 1, 0]),
  node("across", [0, 0.5, ...Array(2).fill(1), 0, 0, -20, 0, 0.5, 0.5]),
  node("list", [0, 0, 1, 0, 0, 0, 0, 0, 0.5, 0], [["VerticalLayoutGroup", column], ["ContentSizeFitter", { m_VerticalFit: 2 }]], [
    node("short", box, [text("Hi Alice")]), node("long", box, [text("Hello Bob, how is the garden?")]),
    node("off", box, [text("not seen")]), node("fixed", box, [["LayoutElement", { m_MinHeight: 40, m_MinWidth: -1, m_PreferredWidth: -1, m_PreferredHeight: -1, m_FlexibleWidth: -1, m_FlexibleHeight: -1, m_LayoutPriority: 1 }]]) ]),
  node("grid", [0, 1, 0, 1, 0, 0, 100, 100, 0, 1], [["GridLayoutGroup", { m_CellSize: { x: 40, y: 20 }, m_Spacing: { x: 5, y: 5 }, m_ChildAlignment: 0 }]], [node("g1", box), node("g2", box), node("g3", box)]),
  node("photo", [0, 0, 1, 0, 0, 0, 0, 10, 0.5, 0], [["AspectRatioFitter", { m_AspectMode: 1, m_AspectRatio: 2 }]]),
]);
root.kids[2].kids[2].on = false;
ui.root(root, 400, 900); const out = { scale: [root.k] }, walk = (n) => { if (!n.on) return; out[n.name] = [n.x, n.y, n.w, n.h]; n.kids.forEach(walk); }; walk(root);
console.log(JSON.stringify(out));`, &got)
	want := map[string][]float64{
		"scale": {2}, "root": {0, 0, 200, 450},
		"corner": {175, 435, 20, 10}, "across": {10, 0, 180, 225},
		"list": {0, 450 - 94, 200, 94}, "short": {10, 5, 80, 12}, "long": {10, 21, 180, 24}, "fixed": {10, 49, 0, 40},
		"grid": {0, 0, 100, 100}, "g1": {0, 0, 40, 20}, "g2": {45, 0, 40, 20}, "g3": {0, 25, 40, 20},
		"photo": {0, 350, 200, 100},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v\nwant %v", got, want)
	}
}
