package main

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"maps"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/crunch"
	"github.com/robdevops/storyengine/internal/crunch/crunchtest"
	"github.com/robdevops/storyengine/internal/il2cpp/il2cpptest"
	"github.com/robdevops/storyengine/internal/nodechat"
	nct "github.com/robdevops/storyengine/internal/nodechat/nodechattest"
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
		part("\nconst UNI = (() =>", "\n/* ---------- a chat game made with Unity (its story a graph") +
		part("\nconst CHATWORDS = (() =>", "\nconst word = ")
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
	e, err := nodechat.New(d.nodes, nodechat.Options{Lang: lang, Now: func() time.Time { return time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC) },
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
func TestWebUniPlays(t *testing.T) { uniBoth(t, nct.Sample()) }

// TestWebUniIPhone: so do they with the code of an iPhone app.
func TestWebUniIPhone(t *testing.T) { uniBothOf(t, nct.Sample(), il2cpptest.FromDomainIPhone) }

// TestWebUniAppStore: and with that of one from the App Store.
func TestWebUniAppStore(t *testing.T) { uniBothOf(t, nct.Sample(), il2cpptest.FromDomainAppStore) }

// TestWebUniCode: both players give the same code at the story's end, for
// the answers given, in the reader's language.
func TestWebUniCode(t *testing.T) {
	seen := map[string]bool{}
	for k, play := range uniBoth(t, nct.WithCode()) {
		last := play[len(play)-2]
		if words := "Dein Code"; strings.HasPrefix(k, "de") != strings.HasPrefix(last, words) {
			t.Errorf("play %s ends with %q", k, last)
		}
		_, last, _ = strings.Cut(last, "\n")
		code, _, _ := strings.Cut(last, " ")
		seen[code] = true
	}
	if !reflect.DeepEqual(seen, map[string]bool{"`zz-KK`": true, "`zz-qK`": true}) {
		t.Errorf("codes %v", seen)
	}
}

// TestWebUniSetPassed: where the story can go on past a set of chats, by a
// question whose end closes the set as the game's data says, the chats
// left of it are gone in both players, so that where they would lead
// isn't played again; where the data doesn't say so, they stay.
func TestWebUniSetPassed(t *testing.T) {
	for _, method := range []string{"ForceClosePearlChain", "SomethingElse"} {
		b := nct.Sample()
		b.Shared = append(b.Shared, nct.Object{Class: "GivenMetaProofContacter", Fields: nct.Fields{"proof": 6, "useableValue": "set"}})
		asks, alice, bob := nct.Ref{Shared: len(b.Shared)}, nct.Ref{Shared: 1}, nct.Ref{Shared: 2}
		in := func(path int, class string, f nct.Fields, to ...int) nct.Node {
			return nct.Node{Object: nct.Object{Class: class, Fields: f}, Under: path, To: to}
		}
		chat := func(name string, who nct.Ref, to int) nct.Node {
			n := in(0, "ProgressNode", nct.Fields{"progressFlag": name}, to)
			n.Props = []nct.Object{{Class: "SinglePartnerPropertyComponent", Fields: nct.Fields{"character": who}}}
			return n
		}
		nodes := []nct.Node{
			in(0, "ProgressNode", nct.Fields{"progressFlag": "start"}, 2),
			in(1, "EventNode", nil, 3, -4),
			in(1, "PearlChainNode", nct.Fields{"pearlType": 1, "flag": "set"}),
			in(1, "ReplyNode", nct.Fields{"textContent": "d1/yes"}, 5),
			in(1, "CallbackNode", nct.Fields{"flag": "past"}, 6),
			in(1, "ChatNode", nct.Fields{"textContent": "d2/bye", "character": alice}, 7), // where all lead
			in(1, "ReplyNode", nct.Fields{"textContent": "d1/no"}, 8),
			in(1, "ChapterNode", nil),
		}
		nodes[0].Props = []nct.Object{{Class: "MultiPartnersPropertyComponent", Fields: nct.Fields{"characters": []nct.Ref{alice, bob}}}}
		var group []nct.Ref
		for i, who := range []nct.Ref{alice, bob} {
			n := len(nodes) + 1
			group = append(group, nct.Ref{Node: n})
			nodes = append(nodes,
				in(1, "PearlChainNode", nct.Fields{"pearlType": 3, "flag": "set", "pearlTargets": []nct.Ref{{Node: 3}}}, n+1),
				chat([]string{"left", "right"}[i], who, n+2),
				in(n+1, "ReplyNode", nct.Fields{"textContent": "d1/kind"}, n+3),
				in(n+1, "PearlChainNode", nct.Fields{"pearlType": 4, "flag": "set", "pearlTargets": []nct.Ref{{Node: n}}}, 6))
		}
		nodes[2].Fields["pearlTargets"] = group
		b.Episodes = []nct.Episode{{Nodes: nodes, Holder: nct.Fields{"contacts": []nct.Fields{{"reference": "past", "contactOnStart": asks,
			"onEnd": nct.Fields{"m_PersistentCalls": nct.Fields{"m_Calls": []nct.Fields{{"m_Target": asks, "m_MethodName": method}}}}}}}}}
		plays, again := 0, 0 // the plays, and those that offered its chats after it
		for _, play := range uniBoth(t, b) {
			var offers []string
			for _, l := range play {
				if w, ok := strings.CutPrefix(l, "choose "); ok {
					offers = append(offers, w)
				}
			}
			if len(offers) < 2 || strings.Count(offers[0], "|") != 2 {
				t.Fatalf("not the choice between the way past and two chats: %q", play)
			}
			if strings.Contains(offers[1], "|") {
				again++
			}
			plays++
		}
		if closes := method == "ForceClosePearlChain"; closes && again > 0 || !closes && again == 0 {
			t.Errorf("%s: %d of %d plays offered a chat of the set after it was passed", method, again, plays)
		}
	}
}

// uniBoth plays the story b in the web player and in storyengine with the
// same seeds in each language, checks that they play it alike, and gives
// the plays.
func uniBoth(t *testing.T, sample nct.Build) map[string][]string {
	t.Helper()
	return uniBothOf(t, sample, il2cpptest.FromDomain)
}

// uniBothOf is uniBoth, with the game's code as build makes it.
func uniBothOf(t *testing.T, sample nct.Build, build func(*clr.Domain) (bin, meta []byte)) map[string][]string {
	t.Helper()
	dir := t.TempDir()
	apk, err := os.ReadFile(nodesAPKOf(t, dir, sample))
	if err != nil {
		t.Fatal(err)
	}
	data := filepath.Join(dir, "x")
	writeTree(t, data, zipFiles(t, apk))
	bin, meta := nodesCode(t, build)
	writeTree(t, data, map[string][]byte{"lib/arm64-v8a/libil2cpp.so": bin, glueAndroid + "/Managed/Metadata/global-metadata.dat": meta})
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
    const E = new NODES.Engine(g, { text: NODES.lookup(JSON.parse(JSON.stringify(NODES.texts(set, raw)))), lang: code, now: () => new Date(2025, 5, 1),
      words: (t) => { CHATWORDS.use(code); return t === NODES.SAY.code ? CHATWORDS.own(t) : t; } }), out = (plays[code + seed] = []); let p = E.play(), x = seed; p.begin();
    while (out.length < 1000) {
      const told = () => { for (const l of p.lines) out.push([l.text, l.idle, l.typing, !!l.sys, !!l.me].join(" ")); p.lines = []; }, r = p.go(); told(); p.last = p.now;
      if (r === "end") { if (!p.chapter()) { told(); out.push("end"); break; } out.push("next"); p.now = p.last = 0; p.begin(); continue; }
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
	return want
}

// TestWebUniPictures: the web player decodes textures as storyengine
// does, whole and in part.
func TestWebUniPictures(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	type pic struct {
		F, W, H   int
		Row, High int // the bytes of a row of blocks, and how high one is
		Data      []byte
	}
	var pics []pic
	var want []string
	for _, f := range []struct{ format, block, side int }{{34, 8, 4}, {45, 8, 4}, {47, 16, 4}, {33, 8, 0}, {64, 8, 4}, {65, 16, 4},
		{48, 16, 4}, {49, 16, 5}, {50, 16, 6}, {51, 16, 8}, {52, 16, 10}, {53, 16, 12}} {
		p := pic{F: f.format, W: 30, H: 21, High: f.side}
		if f.side == 0 { // PVRTC, whose textures are square
			p.W, p.H, p.High = 32, 32, 32
			p.Row = 32 * 32 / 2
		} else {
			p.Row = (p.W + f.side - 1) / f.side * f.block
		}
		p.Data = make([]byte, (p.H+p.High-1)/p.High*p.Row)
		r.Read(p.Data)
		if f.format == crunch.ETCCrunched || f.format == crunch.ETC2Crunched {
			alpha := f.format == crunch.ETC2Crunched
			p.Data = p.Data[:0]
			for range 8 * 6 {
				var sel, asel [16]uint8
				for i := range sel {
					sel[i], asel[i] = uint8(r.Intn(4)), uint8(r.Intn(8))
				}
				half := func() crunchtest.Half {
					return crunchtest.Half{R: uint8(2 * r.Intn(16)), G: uint8(2 * r.Intn(16)), B: uint8(2 * r.Intn(3)), Table: uint8(r.Intn(8))}
				}
				if alpha {
					p.Data = append(p.Data, crunchtest.EAC(uint8(r.Intn(4)*80), uint8(r.Intn(6)*40), asel)...)
				}
				p.Data = append(p.Data, crunchtest.ETC(half(), half(), r.Intn(2) == 1, sel)...)
			}
			p.Data = crunchtest.EncodeETC(p.W, p.H, alpha, p.Data)
		}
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
  let d = new Uint8Array(Buffer.from(p.Data, "base64")); const t = { fmt: p.F, w: p.W, h: p.H };
  if (p.F === 33) { const l = PIX.pvrtcBlocks(t, d); out.push(b64(PIX.pvrtc(t, l, 0, 0, p.W, p.H)), b64(PIX.pvrtc(t, l, 5, p.H - 15, 17, 11))); continue; }
  if (p.F > 60) { const c = CRN.unpack(d); t.fmt = c.fmt; d = c.blocks; }
  out.push(b64(PIX.pixels(t, d, 0, 0, 0, p.W, p.H)));
  const from = Math.floor((p.H - 15) / p.High), row = p.Row; out.push(b64(PIX.pixels(t, d.slice(from * row), from, 5, p.H - 15, 17, 11)));
}
console.log(JSON.stringify(out));`, &got, file)
	if !reflect.DeepEqual(got, want) {
		t.Error("the pictures differ")
	}
}

// TestWebUniSheet: sprites cut from one sheet that is unpacked whole read it
// once, and it is let go after the last of them.
func TestWebUniSheet(t *testing.T) {
	r := rand.New(rand.NewSource(3))
	flat := make([]byte, 8*8*16)
	pvrtc := make([]byte, 32*32/2)
	r.Read(pvrtc)
	in, _ := json.Marshal(map[int][]byte{33: pvrtc, crunch.ETC2Crunched: crunchtest.EncodeETC(32, 32, true, flat)})
	var got []string
	webPage(t, "", "const sheets = "+string(in)+`, out = [], plain = PIX.sprite;
for (const [fmt, data] of Object.entries(sheets)) {
  const all = Uint8Array.from(atob(data), (c) => c.charCodeAt(0)); let reads = 0;
  const head = () => { const l = [0, 32, 32, 0, +fmt, 0]; return { str: () => "", i32: () => l.shift(), u8: () => 0, align() {}, skip() {}, bytes: () => new Uint8Array(0), u32() { return this.at ? all.length : (this.at = 1, 0); } }; };
  const f = { name: "sheet", v: 201703, cur: head }, b = { at: (_, x) => [f, { id: x.id }], bytes: async () => { reads++; return all; } }, pics = new UniPictures(b, "en", () => {});
  PIX.sprite = (_, o) => ({ tex: { id: 7 }, w: 9, h: 9, border: Array(4).fill(0), ppu: 100, part: [o.id, 4, 9, 9] });
  const white = Array(3).fill(1), cuts = [1, 5, 12], l = cuts.map((id) => pics.sprite({ name: "sprites" }, { id })); for (const q of l) q.url(white); const held = [];
  for (const q of l) { await q.wait; held.push(!!pics.last.v); } const n = reads, last = {}, same = [];
  for (const x of cuts) same.push(String((await PIX.part(b, f, { id: 7 }, [x, 4, 9, 9], last)).px) === String((await PIX.part(b, f, { id: 7 }, [x, 4, 9, 9])).px));
  out.push([fmt, l.filter((q) => q.url(white)).length, n, held, same].join());
}
PIX.sprite = plain; return out;`, &got)
	if want := []string{"33,3,1,true,true,false,true,true,true", "65,3,1,true,true,false,true,true,true"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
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

// elfTables is a library as the engine's is: a list of two tables, the
// second made from the first, whose places are filled in as it is loaded.
func elfTables(whole, part []byte, at int, sums [2]uint32, size int) []byte {
	le := binary.LittleEndian
	const head, dyn, list, rela, data = 64, 0x100, 0x200, 0x300, 0x400
	b := make([]byte, data+len(whole)+len(part)+16)
	const va = 0x10000 // (where it is loaded: past where it is in the file)
	copy(b, "\x7fELF\x02\x01\x01")
	le.PutUint64(b[32:], head)
	le.PutUint16(b[56:], 2)
	seg := func(p int, kind uint32, off, n int) {
		le.PutUint32(b[p:], kind)
		le.PutUint64(b[p+8:], uint64(off))
		le.PutUint64(b[p+16:], uint64(off+va))
		le.PutUint64(b[p+32:], uint64(n))
	}
	seg(head, 1, 0, len(b))
	seg(head+56, 2, dyn, 48)
	for i, v := range []uint64{7, rela + va, 8, 72} { // DT_RELA, DT_RELASZ
		le.PutUint64(b[dyn+8*i:], v)
	}
	copy(b[data:], whole)
	copy(b[data+len(whole):], part)
	// an entry: its data's place, its size and checksum, what it is made from, and where the bytes of its own go
	const step = 0x28
	n := 0
	move := func(at, to int) {
		p := rela + 24*n
		le.PutUint64(b[p:], uint64(at+va))
		le.PutUint64(b[p+8:], 1027) // R_AARCH64_RELATIVE
		le.PutUint64(b[p+16:], uint64(to+va))
		n++
	}
	for i := range sums {
		p := list + step*i
		le.PutUint32(b[p+8:], uint32(size))
		le.PutUint32(b[p+12:], sums[i])
		move(p, data+i*len(whole))
	}
	p := list + step
	move(p+16, data)
	le.PutUint32(b[p+24:], uint32(at))
	le.PutUint32(b[p+28:], uint32(len(part)))
	return b
}

// TestWebUniSounds: a sound bank is read, its decoder's tables found in
// the engine's library, and its packets put in Ogg pages.
func TestWebUniSounds(t *testing.T) {
	le := binary.LittleEndian
	whole := make([]byte, 400)
	rand.New(rand.NewSource(1)).Read(whole)
	part := []byte{9, 8, 7}
	made := slices.Clone(whole)
	copy(made[50:], part)
	sums := [2]uint32{crc32.ChecksumIEEE(whole), crc32.ChecksumIEEE(made)}
	lib := elfTables(whole, part, 50, sums, len(whole))
	// a bank of plain samples: one channel at 22050 a second, with where its tables are said too
	samples := []byte("abcdef")
	bank := make([]byte, 0x3c)
	copy(bank, "FSB5")
	for at, v := range map[int]uint32{4: 1, 8: 1, 12: 16, 20: uint32(len(samples)), 24: 2} {
		le.PutUint32(bank[at:], v)
	}
	for _, v := range []uint32{5*2 + 1, 3 * 4, 11<<25 + 8, sums[1]} {
		bank = le.AppendUint32(bank, v)
	}
	bank = append(bank, samples...)
	var got struct {
		Sum  uint32
		Bank struct{ Codec, Setup, Hz, Ch, N uint32 }
		Data []byte
		Same [2]bool
		Ogg  bool
	}
	webUni(t, `
const [lib, bank, whole, made] = process.argv.slice(2).map((s) => new Uint8Array(Buffer.from(s, "base64"))), crc = [whole, made].map(SND.crc32);
const q = SND.bank(bank), l = SND.setups(lib, new Set(crc)), same = (a, b) => !!a && Buffer.compare(Buffer.from(a), Buffer.from(b)) === 0;
process.stdout.write(JSON.stringify({ sum: crc[0], bank: { codec: q.codec, setup: q.setup, hz: q.hz, ch: q.ch, n: q.n }, data: Buffer.from(q.data).toString("base64"), same: [same(l[crc[0]], whole), same(l[crc[1]], made)], ogg: SND.ogg(q, new Uint8Array(20)) !== null }));
`, &got, base64.StdEncoding.EncodeToString(lib), base64.StdEncoding.EncodeToString(bank), base64.StdEncoding.EncodeToString(whole), base64.StdEncoding.EncodeToString(made))
	if got.Sum != sums[0] || got.Bank != (struct{ Codec, Setup, Hz, Ch, N uint32 }{2, sums[1], 22050, 1, 3}) || !bytes.Equal(got.Data, samples) {
		t.Errorf("the bank: %+v", got)
	}
	if got.Same != [2]bool{true, true} {
		t.Errorf("the tables found: %v", got.Same)
	}
	if got.Ogg {
		t.Error("tables with no kinds of packet were used")
	}
}

// TestWebSoundTables: the web player has the same sound tables built in as
// internal/fsb, and gives only those asked for.
func TestWebSoundTables(t *testing.T) {
	files, _ := filepath.Glob("internal/fsb/setup/*.bin")
	want := map[string]string{}
	for _, f := range files {
		b := readBytesOf(t, f)
		want[strconv.FormatUint(uint64(crc32.ChecksumIEEE(b)), 10)] = base64.StdEncoding.EncodeToString(b)
	}
	if len(want) < 11 {
		t.Fatalf("%d tables", len(want))
	}
	got := map[string]string{}
	webUni(t, `
const ask = new Set([...process.argv[2].split(" ").map(Number), 7]);
SND.known(ask).then(async (l) => process.stdout.write(JSON.stringify(Object.fromEntries(Object.entries(l).map(([k, x]) => [k, Buffer.from(x).toString("base64")]).concat(Object.keys(await SND.known(new Set([7]))).map((k) => [k, "unasked"]))))));
`, &got, strings.Join(slices.Collect(maps.Keys(want)), " "))
	if !maps.Equal(got, want) {
		t.Errorf("the web player's %d tables aren't the %d of internal/fsb", len(got), len(want))
	}
}

// TestWebUniPlaces checks the places of the map a story opens on its way,
// and those worked out for a save kept before the page had a map: none
// before their place in the story, nor of an answer not taken.
func TestWebUniPlaces(t *testing.T) {
	const script = `
const src = require("fs").readFileSync(process.argv[2], "utf8"), at = src.indexOf("\nfunction uniWent("), one = src.indexOf("\nconst uniPlaces = "), UC = {}; eval("globalThis.uniWent = " + src.slice(at + 1, src.indexOf("\n}", at) + 2)); eval(src.slice(one + 1, src.indexOf("\n", one + 1)).replace("const ", "globalThis."));
const span = { min: 1, max: 1 }, node = (kind, links, o) => ({ kind, id: 0, links: links.map((l) => [l, false]), path: 0, who: -1, p: {}, ...o }), spot = (method, text) => [{ method, text, who: -1, cls: "", ref: "" }];
const ep = { start: 0, names: {}, contacts: { shown: { cls: "", ref: "", start: spot("AddMapSpot", "gate") } }, events: { mill: spot("AddAndShowMapUpdateOverlay", "mill"), pond: spot("OnlyAddMapUpdate", "pond"), bell: spot("Ring", "bell") }, nodes: [
  node("progress", [1], { flag: "alice", p: { partners: [0] } }), node("chat", [2], { who: 0, term: "hello" }), node("callback", [3], { flag: "shown" }), node("chat", [4, 5], { who: 0, term: "same" }),
  node("reply", [6], { term: "yes" }), node("reply", [7], { term: "no" }), node("events", [8], { events: [{ kind: "generic", arg: "mill", path: -1 }] }), node("events", [8], { events: [{ kind: "generic", arg: "bell", path: -1 }, { kind: "generic", arg: "pond", path: -1 }] }),
  node("chat", [9], { who: 0, term: "same" }), node("chat", [], { who: 0, term: "bye" })] };
const g = { media: [], people: [{ ref: "a", name: "Alice" }], marks: [], dates: {}, episodes: [ep], times: { perReading: 0, perTyping: 0, own: 1, reading: span, typing: span, reaction: span, action: span } };
const words = { Alice: "Alice", hello: "Hello, Bob.", same: "All right.", yes: "To the mill!", no: "To the pond!", bye: "See you there." }, out = {};
for (const live of [true, false]) for (const way of [0, 1]) {
  const E = (UC.E = new NODES.Engine(JSON.parse(JSON.stringify(g)), { text: (x) => words[x], lang: "en", now: () => new Date(), live })), P = (UC.P = E.play()), S = (UC.S = { s: P.s, log: { alice: [] } }), got = [], l = (out[(live ? "page " : "text ") + way] = []);
  const look = () => { for (const x of P.lines.splice(0)) if (x.place) got.push(x.place + (x.quiet ? " quietly" : "")); else if (x.words) S.log.alice.push({ say: x.words }); const w = got.join() + " / " + Object.keys(uniPlaces()).join(); if (l[l.length - 1] !== w) l.push(w); };
  P.begin(); for (let i = 0, q; i < 30 && (q = P.next()); i++) { P.step(q); look(); if (!P.next()) { const o = P.offers(); if (o.length) { S.log.alice.push({ say: words[["yes", "no"][way]] }); P.take(o[way]); look(); } } }
}
// (a place on one way of a check whose two ways meet again before any message: what the save remembers tells which was gone)
const fork = { start: 0, names: {}, contacts: {}, events: { mill: spot("AddMapSpot", "mill") }, nodes: [node("progress", [1], { flag: "alice", p: { partners: [0] } }), node("chat", [2], { who: 0, term: "hello" }),
  node("condition", [], { op: 2, flag: "key", links: [[3, false], [4, true]] }), node("events", [4], { events: [{ kind: "generic", arg: "mill", path: -1 }] }), node("chat", [5], { who: 0, term: "bye" }), node("chat", [], { who: 0, term: "same" })] };
for (const key of [false, true]) {
  const E = (UC.E = new NODES.Engine({ ...g, episodes: [fork] }, { text: (x) => words[x], lang: "en", now: () => new Date(), live: true })), P = (UC.P = E.play()), S = (UC.S = { s: P.s, log: { alice: [] } }), got = []; if (key) P.s.b.key = 1;
  P.begin(); for (let i = 0, q; i < 9 && (q = P.next()); i++) { P.step(q); for (const x of P.lines.splice(0)) if (x.place) got.push(x.place); else if (x.words) S.log.alice.push({ say: x.words }); } out["check " + key] = [got.join() + " / " + Object.keys(uniPlaces()).join()];
}
console.log(JSON.stringify(out));`
	var got map[string][]string
	webUni(t, script, &got, filepath.Join("web", "player.html"))
	want := map[string][]string{
		"check false": {" / "},
		"check true":  {"mill / mill"},
		"page 0":      {" / ", "gate / gate", "gate,mill / gate,mill"},
		"page 1":      {" / ", "gate / gate", "gate,pond quietly / gate,pond"},
		"text 0":      {" / ", " / gate", " / gate,mill"},
		"text 1":      {" / ", " / gate", " / gate,pond"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// TestWebUniShelves checks what a character's profile holds: what the story
// put there without a word only once the profile is open to all, what was
// sent in a chat or told of always, and what a save
// kept before the page filled the profiles gets.
func TestWebUniShelves(t *testing.T) {
	const script = `
const media = ["picture", "picture", "link", "motto", "motto", "pictures", "video"].map((kind, i) => ({ ref: "m" + i, kind, who: 0, parts: i === 5 ? [0, 1] : [] }));
const game = { media, people: [{ ref: "a", open: false }, { ref: "b", open: true }] }, UC = { st: { game } }, out = {}; let went = []; const uniWent = () => went;
const see = (w) => uniShelf(w).map((m) => m.ref).join(), fresh = (s) => (UC.S = { s, log: {}, prof: {} }), put = (...l) => l.map((q) => { uniShelve({ w: 0, ...q }); return see(0); }).join(" / ");
fresh(); out.quiet = put({ m: 0 }, { m: 2, sent: true }, { m: 6 }, { open: true }, { m: 1 }, { m: 0, off: true });
fresh(); out.sent = put({ m: 0 }, { m: 0, sent: true }, { m: 0 }, { m: 3, sent: true }, { m: 4 }, { m: 5, sent: true }, { m: 6, off: true });
fresh(); uniShelve({ w: 1, m: 1 }); out.open = see(1); uniShelve({ w: 1, m: 1, off: true }); out.off = see(1);
fresh({}); UC.S.log = { alice: [{ w: 0, m: 6 }, { w: 0, m: 2, me: 1 }, { w: 0, m: 2, v: "call" }, { w: 0 }] }; UC.S.prof = { 0: [3, 4] }; went = [{ w: 0, m: 1 }].map((q) => JSON.stringify(q)); uniShelfOld(); out.old = see(0) + " hidden " + UC.S.hid[0]; UC.S.prof = {}; uniShelfOld(); out.once = see(0);
console.log(JSON.stringify(out));`
	var got map[string]string
	webParts(t, []string{"function uniShelve(", "const uniOpenTo = ", "function uniShelf(", "function uniShelfOld("}, script, &got)
	want := map[string]string{
		"quiet": " / m2 / m2 / m0,m2,m6 / m0,m2,m6,m1 / m2,m6,m1",
		"sent":  " / m0 / m0 / m0,m3 / m0,m3 / m0,m3,m1 / m0,m3,m1",
		"open":  "m1",
		"off":   "",
		"old":   "m6,m3,m4 hidden 1",
		"once":  "",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// TestWebUniShelfRedraws: a profile seen again shows what the story put on it
// in the place of something it took away.
func TestWebUniShelfRedraws(t *testing.T) {
	var got []string
	webParts(t, []string{"function uniShelve(", "const uniOpenTo = ", "function uniShelf(", "function uniProfileDraw("}, `
const media = ["one", "two"].map((ref) => ({ ref, kind: "story", who: 0, parts: [] })), node = () => ({ on: true, show() {}, kids: [], add() {}, drop() { row.length = 0; } }), row = [], out = [];
const pre = node(); pre.up = node(); const ui = { node: (c, p) => (p === "place" ? pre : node()), ref: () => null, say() {}, put() {}, copy: () => ({ n: node(), v: {} }) }, shelf = { v: { stories: { prefab: "place" } } };
const UC = { lang: "en", ui, V: { who: { v: { relationField: {}, statusField: {} } }, shelf }, S: { prof: {} }, E: { fileOf: () => ({}) }, P: {}, st: { game: { media, people: [{ open: true }] } } };
for (const f of ["pictures", "videos", "audios", "links"]) shelf.v[f] = {};
const uniOn = () => {}, uniPic = () => null, uniIcon = () => null, uniName = () => "Alice", uniText = () => "", uniWords = () => {}, uniMediaIn = (r, e, m) => row.push(m.ref);
uniShelve({ w: 0, m: 0 }); uniProfileDraw(0); out.push(row.join()); uniShelve({ w: 0, m: 0, off: true }); uniShelve({ w: 0, m: 1 }); uniProfileDraw(0); out.push(row.join());
console.log(JSON.stringify(out));`, &got)
	if want := []string{"one", "two"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestWebUniThemes checks which of a game's themes can be picked, and that
// the one a save names, or else the game's own first one, is used over the
// plain settings.
func TestWebUniThemes(t *testing.T) {
	const script = `
const color = (key, target) => ({ callReference: key, target }), theme = (name, v) => ({ name, f: "file", v: { isPremium: false, allowInStore: true, displayableName: "name/" + name, colorTargets: [color("words", name)], ...v } });
const made = { plain: theme("plain", { colorTargets: [color("words", "plain"), color("edge", "plain")] }), sky: theme("sky"), sea: theme("sea", { imageTargets: [color("behind", { id: 7 }), color("gone", { id: 0 })] }), gold: theme("gold", { isPremium: true }), draft: theme("draft", { allowInStore: false }), all: { v: { dataList: ["sky", "gold", "sea", "draft"] } } };
const ui = { asset: (c, p) => made[p] || null, key: (a, p) => p }, uniText = (t) => (t === "name/sea" ? "The sea" : ""), UC = { ui, V: { theme: { v: { themes: "all", currentRealTemplate: "sky", defaultSettings: "plain" } } }, S: {} }, out = {};
for (const id of ["", "sea", "gold"]) { UC.S.theme = id; out[id] = [uniThemes().map((t) => t.id + " " + t.name + (t.on ? " on" : "")).join(), [...uniTheme(ui, UC.V.theme)].map(([k, x]) => k + "=" + (x.v.id || x.v)).join()]; }
UC.V = {}; out.none = uniThemes(); console.log(JSON.stringify(out));`
	var got map[string][]string
	webParts(t, []string{"function uniTheme(", "function uniThemes("}, script, &got)
	want := map[string][]string{
		"":     {"sky sky on,sea The sea", "words=sky,edge=plain"},
		"sea":  {"sky sky,sea The sea on", "words=sea,edge=plain,behind=7"},
		"gold": {"sky sky on,sea The sea", "words=sky,edge=plain"},
		"none": {},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// TestWebUniSilentCall: a call with nothing to see or hear stays for its
// three seconds, and one with subtitles for as long as they do.
func TestWebUniSilentCall(t *testing.T) {
	var got []string
	webParts(t, []string{"function uniSpeak(", "function uniCallOver(", "function uniHangUp(", "function uniAccept("}, `
let now = 0, look = null; const performance = { now: () => now }, setInterval = (f) => { look = f; return 1; }, clearInterval = () => { look = null; }, setTimeout = () => {};
const prefs = { sound: true }, FILM_GONE = "", uniVideo = () => null, uniTell = () => {}, uniDraw = () => {}, uniSubs = () => {}, uniTick = () => {}, uniKeep = () => {}, uniPic = () => null, out = [];
let file; const UC = { on: true, V: { game: { f: { name: "scene" } } }, P: { text: (t) => t, speaker: () => "Alice" }, E: { fileOf: () => file, called() {} }, from: 0 };
for (const [kind, said] of [["video", []], ["phone", []], ["phone", [{ at: 0, to: 5, term: "Hello Bob" }]]]) {
  now = 0; file = { said }; UC.call = { m: { kind }, w: 0, k: "a", state: "ring", since: 0, again: true }; const l = []; uniAccept();
  for (const t of [0, 2900, 3100, 5100]) { now = t; if (look) look(); l.push(UC.call ? "on" : "over"); }
  out.push(l.join(" "));
}
console.log(JSON.stringify(out));`, &got)
	if want := []string{"on on over over", "on on over over", "on on on over"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// uniSoundStubs are a browser's sound with a clock of its own, a clip of five
// seconds and what the page's functions of a Unity game's sound use of it.
const uniSoundStubs = `
let clock = 0; const looks = new Set(), sources = new Set(), performance = { now: () => clock * 1000 }, setInterval = (f) => { looks.add(f); return f; }, clearInterval = (f) => looks.delete(f);
class AudioContext { constructor() { this.state = "running"; this.destination = { heard: () => 1 }; } get currentTime() { return clock; } close() { return Promise.resolve(); }
  createGain() { const g = { gain: { value: 1 }, connect(to) { g.to = to; }, disconnect() { g.to = null; }, heard: () => (g.to ? g.gain.value * g.to.heard() : 0) }; return g; }
  createBufferSource() { const s = { connect(to) { s.to = to; }, start(_, at) { s.end = clock + s.buffer.duration - at; sources.add(s); }, stop() { sources.delete(s); } }; return s; } }
const rest = () => new Promise((r) => setImmediate(r)), pass = async (secs) => { clock += secs; for (const s of [...sources].filter((s) => !s.loop && s.end <= clock)) { sources.delete(s); s.onended(); }
  looks.forEach((look) => look()); await rest(); };
const heard = () => [...sources].filter((s) => s.to.heard() > 0).map((s) => s.buffer.name).sort().join("+") || "nothing";
UniSounds.prototype.samples = async (x) => x; const prefs = { sound: true, music: true }, savePrefs = () => {}, start = { hidden: true }, document = { hidden: false }, out = [];
`

// TestWebUniMuted: a call goes on when its sound is turned off, unheard, with
// its subtitles and its end, and is heard again when it is turned on; in the
// player's own look too, whose settings are a panel.
func TestWebUniMuted(t *testing.T) {
	var got []string
	webParts(t, []string{"class UniSounds {", "function uniMenu(", "function uniSpeak(", "function uniHush(", "function uniQuiet(", "function uniCallOver(", "function uniHangUp(", "function uniCallShut(", "function uniAccept(", "function chatSettings(", "const UPM = {"}, uniSoundStubs+`
const page = { appendChild() {}, addEventListener() {} }, $ = () => page, el = () => page, closeMenu = () => {}, none = () => {}, uniThemeRow = none, uniNotify = none, sideRows = none, filmMenu = none, uniMapOf = none, uniDraw = none, uniTick = none, uniTune = none, uniTell = none, uniCode = none, uniCodeRow = none;
let flip, words = ""; const chatSay = (k, t) => t, chatOn = (x) => (x ? "on" : "off"), uniNow = () => 0, uniRow = () => (h, k, l) => { for (const [t, f] of l) if (/^Sound/.test(t)) flip = f; }, uniSubs = (t) => { words = t; }, uniPic = (x) => x;
const PANEL = { open: (p) => { flip = () => p.groups()[0][0].set(!prefs.sound); } }, G = {}, CS = {}, CHATLOOK = {}, word = (k) => k, csLook = () => ({}), lookName = none, chimeRow = () => ({}), chimeHas = () => true, notifyRow = none, fullRow = () => [], updateKey = () => [], updateRow = () => [], updateLook = none, LOOKS = {};
const film = { film: true, currentTime: 0, duration: 5, muted: false, addEventListener(n, f) { this.over = f; }, pause: none, remove: none }, uniVideo = () => film, uniHold = none;
const UC = { on: true, langs: [], box: { querySelectorAll: () => (UC.call && UC.call.v ? [film] : []) }, S: { places: {} }, V: { phone: { v: {} }, game: { f: { name: "scene" } } }, ui: { node: () => ({}) }, P: { next: () => null, text: (t) => t, speaker: () => "" }, E: { fileOf: () => ({ sound: { name: "call", duration: 5 }, said: [{ at: 0, to: 2, term: "Hello Bob" }, { at: 2, to: 4, term: "Bye" }] }) }, from: 0 };
(async () => {
  const say = (what) => out.push(what + ": " + (UC.call ? "on, " + (UC.call.v ? (film.muted ? "nothing" : "film") : heard()) + ", " + words : "over"));
  UC.snd = new UniSounds(null, {}); UC.snd.wake();
  for (const kind of ["phone", "video"]) {
    film.currentTime = 0; UC.call = { m: { kind }, w: 0, k: "a", state: "ring", since: 0 }; uniAccept(); const go = (t) => { film.currentTime += t; return pass(t); }; await rest(); await go(1); uniMenu(); say(kind); flip(); say("off"); await go(2); say("later"); flip(); say("on"); await go(2); if (kind === "video") film.over(); say("end");
  }
  uniSpeak(UC.E.fileOf(), {}); await rest(); UPM.settings(); for (const w of ["plain off", "plain on"]) { flip(); out.push(w + ": " + heard()); }
  console.log(JSON.stringify(out));
})();`, &got)
	want := []string{"phone: on, call, Hello Bob", "off: on, nothing, Hello Bob", "later: on, nothing, Bye", "on: on, call, Bye", "end: over"}
	want = append(want, "video: on, film, Hello Bob", "off: on, nothing, Hello Bob", "later: on, nothing, Bye", "on: on, film, Bye", "end: over", "plain off: nothing", "plain on: call")
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// TestWebDaySounds: in a game told in days, a scene's own sound comes back
// when sound is turned on again, and the music plays while nothing else is
// heard.
func TestWebDaySounds(t *testing.T) {
	var got []string
	webParts(t, []string{"class UniSounds {", "function uniHush(", "function dayAudio(", "function dayMusic(", "const DAY_ACTS = {"}, uniSoundStubs+`
const $ = () => start, clips = { rain: { name: "rain", duration: 3 }, bell: { name: "bell", duration: 3 }, song: { name: "song", duration: 500 } }, dayRead = (c) => ({ clip: clips[c], awake: true, vol: 1, loop: c === "rain" }), toggle = { v: { m_IsOn: true } };
const D = { audio: new Map(), w: { set: { v: { sound: 1, music: 1 } }, music: { v: { trackList: ["song"] }, n: { get: () => null } } } }, UC = { day: D, box: { querySelectorAll: () => [] }, ui: { ref: () => toggle }, b: { at: (f, k) => clips[k] }, snd: new UniSounds(null, {}) };
(async () => {
  UC.snd.wake(); const flip = async (yes) => { toggle.v.m_IsOn = yes; DAY_ACTS.OnSoundToggleChanged(); await rest(); out.push((yes ? "on: " : "off: ") + heard()); };
  dayAudio("rain"); await rest(); out.push("rain: " + heard()); await flip(false); await flip(true); dayAudio("rain", true); await rest(); out.push("dry: " + heard());
  dayAudio("bell"); await rest(); out.push("bell: " + heard()); await pass(4); out.push("rung: " + heard());
  console.log(JSON.stringify(out));
})();`, &got)
	if want := []string{"rain: rain", "off: song", "on: rain", "dry: song", "bell: bell", "rung: song"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// TestWebNetPhone: an iPhone copy of a .NET game is refused with words of
// its own.
func TestWebNetPhone(t *testing.T) {
	var got []string
	webParts(t, []string{"function validate("}, `
const SCN_STORY = /^none$/, isNet = () => true, netLangs = () => ["en"];
console.log(JSON.stringify([["net/phone"], ["net/old"], ["net/x"], ["net/code"]].map((l) => String(validate(new Map(l.map((k) => [k, {}]))).missing[0] || "").slice(0, 30))));`, &got)
	if len(got) != 4 || !strings.Contains(got[0], "the game's program: an iPhone") || got[1] == got[0] || got[2] == got[0] || got[3] != "" {
		t.Errorf("%q", got)
	}
}

// TestWebUniNoTexts: a game with no texts to read is refused as it is dropped,
// before the open one is closed.
func TestWebUniNoTexts(t *testing.T) {
	var got []bool
	webParts(t, []string{"function validate(", "const UNI_LOOSE = ", "const uniLangs = "}, `
const SCN_STORY = /^none$/, isNet = () => false, all = ["uni/data.unity3d", "uni/story.json", "uni/lang/en.json"];
console.log(JSON.stringify([1, 2, 3].map((n) => validate(new Map(all.slice(0, n).map((k) => [k, {}]))).missing.length > 0)));`, &got)
	if want := []bool{true, true, false}; !reflect.DeepEqual(got, want) {
		t.Errorf("missing %v, want %v", got, want)
	}
}

// TestWebUniNote: the note of a new message, tapped, puts away the picture
// that is open over the chats before it goes to its chat.
func TestWebUniNote(t *testing.T) {
	var got []string
	webParts(t, []string{"const UNI_ACTS = "}, `
const did = [], uniShut = (quiet) => did.push("shut " + quiet), uniOpen = (k) => did.push("chat " + k), uniVisit = (w) => did.push("person " + w), UC = {};
for (const n of [{ k: "alice" }, { w: 1 }, null]) { UC.note = n; UNI_ACTS.OnNotationPressed(); }
console.log(JSON.stringify(did));`, &got)
	if want := []string{"shut true", "chat alice", "shut true", "person 1"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestWebUniHeld: a press kept up for a second opens the player's menu,
// but not one that moves, one in a field or one a side scene has taken.
func TestWebUniHeld(t *testing.T) {
	var got []string
	webParts(t, []string{"function uniBox(", "function sideSlider(", "function sidePress("}, `
class Node { constructor(tag, up) { this.tagName = tag; this.up = up; this.on = []; } addEventListener(n, f, first) { this.on.push([n, f, !!first]); } appendChild(x) { x.up = this; } contains(x) { for (; x; x = x.up) if (x === this) return true; return false; } getBoundingClientRect() { return { left: 0, width: 100 }; } }
const send = (at, n, x) => { let stop = false; const e = { target: at, clientX: x, clientY: 0, stopPropagation() { stop = true; } }, path = []; for (let q = at; q; q = q.up) path.push(q);
  for (const [l, first] of [[path.slice().reverse(), true], [path, false]]) for (const q of l) { for (const [m, f, g] of q.on) if (m === n && g === first) f(e); if (stop) return; } };
let due = null, menu = 0; const setTimeout = (f) => { due = f; return 1; }, clearTimeout = () => { due = null; }, openMenu = () => { menu++; };
const el = () => new Node("DIV"), navigator = {}, $ = () => ({ hidden: true }), document = { body: { insertBefore() {} } }, UC = { on: true, snd: { wake() {} } }, uniSize = () => {}, devicePixelRatio = 1;
class UniPictures {} const UGUI = { UI: class {} }, SIDE = { clamp: (x) => x }, sideStyle = () => {}, sideFree = () => true, sideHit = (A, x) => A.hit;
uniBox(); const box = el(); UC.frame.appendChild(box); const inBox = (tag) => { const n = new Node(tag); box.appendChild(n); return n; };
const A = { box, ui: { node: (c, p) => p, stale() {} }, w: { live: () => true, run() {} } }, scene = (v) => ({ v, n: { el: inBox("DIV"), get: () => null } });
const slide = scene({ m_HandleRect: { am: [], aM: [] } }), press = scene({ m_Delegates: [{ eventID: 2 }] }), tap = scene({ m_Delegates: [{ eventID: 4 }] });
sideSlider(A, slide); sidePress(A, press); sidePress(A, tap); const out = [];
for (const [what, at, to] of [["still", inBox("DIV"), 3], ["moved", inBox("DIV"), 40], ["field", inBox("INPUT"), 0], ["slider", slide.n.el, 0], ["held", press.n.el, 0], ["tapped", tap.n.el, 0]]) {
  A.hit = [press, tap].map((c) => c.n).find((n) => n.el === at); menu = 0; send(at, "pointerdown", 0); send(at, "pointermove", to); if (due) due(); send(at, "pointerup", to); out.push(what + " " + menu);
}
console.log(JSON.stringify(out));`, &got)
	if want := []string{"still 1", "moved 0", "field 0", "slider 0", "held 0", "tapped 1"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestWebUniAgain: a game kept by an older page is read again once, not
// each time it is opened.
func TestWebUniAgain(t *testing.T) {
	var got []string
	webParts(t, []string{"const UNI_LOOSE = ", "const UNI_READ = ", "const FILM_GOT = ", "async function uniAgain(", "async function startUni("}, `
let read = 0; const NODES = { Reader: class { read() { read++; return { media: [], people: [] }; } } }, b = { list: () => [] }, UNI = { Build: { open: async () => b } }, dbRun = async () => {};
const none = () => {}, netStop = none, uniStop = none, setupStyles = none, setupAssets = async () => {}, applySkin = none, uniLangs = () => [], kvGet = async () => null, uniPrint = none, uniResume = none, tabTakes = none, fanTake = none, uniTerms = none, fanAdded = () => [], fanPlan = async () => [], openDb = async () => null, SC = {}, G = {}, UC = {}; let E;
(async () => { const reads = []; for (const v of [4, 5, 6]) {
  read = 0; const files = new Map([["uni/story.json", { name: "uni/story.json", blob: new Blob([JSON.stringify({ v, pkg: "garden", scene: "", game: { media: [], people: [] }, nodes: {}, lines: {} })]) }]]);
  for (const stored of [true, true, true]) await startUni(files, stored); reads.push(read === 0 ? "never" : read === 1 ? "once" : "often");
} console.log(JSON.stringify(reads)); })();`, &got)
	if want := []string{"once", "once", "never"}; !reflect.DeepEqual(got, want) {
		t.Errorf("read again %q, want %q", got, want)
	}
}

// TestWebUniWakes: a sound asked for by the tap that starts the browser's
// sound is played once that has started, and given up if it never does.
func TestWebUniWakes(t *testing.T) {
	var got []bool
	webUni(t, `
const wait = setTimeout; globalThis.setTimeout = (f, ms) => wait(f, ms / 10);
let starts = true; const part = () => ({ gain: {}, connect() {}, start() {}, stop() {}, disconnect() {} });
globalThis.AudioContext = class { constructor() { this.state = "suspended"; this.currentTime = 0; } resume() { return new Promise((r) => { if (starts) wait(() => { this.state = "running"; r(); }, 5); }); } createGain() { return part(); } createBufferSource() { return part(); } };
(async () => { const out = []; for (starts of [true, false]) { const s = new UniSounds(null, {}); s.samples = async () => ({ duration: 1 }); s.wake(); out.push(!!(await s.play([]))); } console.log(JSON.stringify(out)); })();`, &got)
	if want := []bool{true, false}; !reflect.DeepEqual(got, want) {
		t.Errorf("played %v, want %v", got, want)
	}
}

// TestWebUniStore checks which place of the map leads to a game's
// merchandise, that it comes with the first other place, and that only an
// https address of the game's own data is opened, and only by its button.
func TestWebUniStore(t *testing.T) {
	const script = `
const call = (name, text, id) => ({ m_MethodName: name, m_Arguments: { m_StringArgument: text || "", m_ObjectArgument: { f: 0, id: id || 0 } } }), event = (...l) => ({ m_PersistentCalls: { m_Calls: l } });
const features = (n) => [{ featureList: [{ unlockCondition: 2, onUnlocking: event(call("AddMapSpot", "mill")) }, { unlockCondition: n, onUnlocking: event(call("SetActive"), call("AddMapSpot", "stall")) }] }];
const buttons = [{ m_OnClick: event(call("LocalizeableURLButtonPressed", "link/help")) }, { m_OnClick: event(call("MerchPressed", "here"), call("LocalizeableURLButtonPressed", "link/stall")) }], map = { specialActionHandling: [{ reference: "stall", genericEvents: { firstUseableEvent: event(call("SpecialMerchShopHandling", "", 9)) } }] };
const out = { found: [uniStore(features(1), buttons, map), uniStore(features(2), buttons, map), uniStore(features(1), buttons.slice(0, 1), map), uniStore(features(1), buttons, {})].map((x) => x && [x.place, x.card.id, x.term].join()) };
let words = {}, M = null; const uniMapOf = () => M, uniText = (t) => words[t] || "", UC = { term: (t) => words[t], S: { places: {} }, b: { at: (f, p) => p } }, opened = [], window = { open: (...a) => opened.push(a.join(" ")) };
const add = (places) => { UC.S.places = places; uniStoreAdd(); return Object.entries(UC.S.places).join(" "); };
M = { store: uniStore(features(1), buttons, map) }; out.places = []; out.opened = [];
for (const link of ["https://stall.example/alice", "http://stall.example/", "javascript:alert(1)", "", undefined]) {
  words = { "link/stall": link, stall_Button: "To the stall" }; out.places.push([add({}), add({ mill: 0 }), add({ mill: 0, stall: 0 })].join("; "));
  const button = (name) => ({ n: {}, v: { m_OnClick: event(call(name)) } }), l = [button("Close"), button("OpenSouvenirShop")], said = []; opened.length = 0;
  uniStoreCard({ ref: (c, p) => p, put() {}, say: (c, t) => said.push(c + ": " + t) }, { v: { buttonContent: "button" }, n: { all: () => l } }, { v: { spotName: "stall_header" } }, null);
  const before = opened.length; l[1].n.tap(); out.opened.push([said.join(), !!l[0].n.tap, before, opened.join()].join("; "));
}
M = null; out.places.push(add({ mill: 1 })); console.log(JSON.stringify(out));`
	var got map[string][]string
	webParts(t, []string{"function uniStore(", "function uniStoreUrl(", "function uniStoreAdd(", "function uniStoreCard("}, script, &got)
	with, without := "; mill,0 stall,1; mill,0 stall,0", "; mill,0; mill,0 stall,0"
	want := map[string][]string{
		"found":  {"stall,9,link/stall", "", "", ""},
		"places": {with, without, without, without, without, "mill,1"},
		"opened": {"button: To the stall; false; 0; https://stall.example/alice _blank noopener,noreferrer", "button: To the stall; false; 0; ", "button: To the stall; false; 0; ", "button: To the stall; false; 0; ", "button: To the stall; false; 0; "},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}
