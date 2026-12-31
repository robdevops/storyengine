package main

import (
	"cmp"
	"encoding/json"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/clr/clrtest"
)

// webNet runs script in Node with the web player's own code for the games
// made with MonoGame before it, and gives what it prints, as JSON, to
// out. The test is skipped where there is no Node.
func webNet(t *testing.T, script string, out any, args ...string) {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	page, err := os.ReadFile(filepath.Join("web", "player.html"))
	if err != nil {
		t.Fatal(err)
	}
	_, code, ok := strings.Cut(string(page), "/* ---------- LZ4 blocks, ")
	code, _, ok2 := strings.Cut(code, "\nconst NET_PATH = ")
	if !ok || !ok2 {
		t.Fatal("the player's code for these games isn't where it was")
	}
	file := filepath.Join(t.TempDir(), "run.js")
	if err := os.WriteFile(file, []byte("/* "+code+"\n"+script), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(node, append([]string{file}, args...)...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	b, err := cmd.Output()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, stderr.String())
	}
	if err := json.Unmarshal(b, out); err != nil {
		t.Fatalf("%v in %q", err, b)
	}
}

// TestWebNetRuns: the web player reads the programs in an assembly store,
// packed or not, and runs their code: numbers of 32 and 64 bits as .NET
// has them, branches, switches, fields, inheritance and strings.
func TestWebNetRuns(t *testing.T) {
	op, ret := clrtest.Op, clrtest.Ret
	arg0, arg1 := op(0x02), op(0x03)
	object := clrtest.Class(&clrtest.Ext{Asm: "System.Runtime", Namespace: "System", Name: "Object"})
	str := clrtest.Class(&clrtest.Ext{Asm: "System.Runtime", Namespace: "System", Name: "String"})
	const static, virtual, override = 0x0096, 0x01c6, 0x00c6
	seed := &clrtest.Type{Namespace: "Garden", Name: "Seed", Flags: 1, Base: &object}
	oak := &clrtest.Type{Namespace: "Garden", Name: "Oak", Flags: 1, Base: clrtest.Ptr(clrtest.Class(seed))}
	own, sums := clrtest.Class(seed), &clrtest.Type{Namespace: "Garden", Name: "Sums", Flags: 1, Base: &object}
	seed.Fields = []*clrtest.Field{{Name: "height", Flags: 6, Type: clrtest.I4}}
	seed.Methods = []*clrtest.Method{
		{Name: ".ctor", Flags: 0x1886, Ret: clrtest.Void, Args: []clrtest.T{clrtest.I4}, Code: []clrtest.Ins{
			arg0, clrtest.Call(object, ".ctor", false, clrtest.Void), arg0, arg1, clrtest.Stfld(own, "height", clrtest.I4), ret}},
		{Name: "Name", Flags: virtual, Ret: clrtest.String, Code: []clrtest.Ins{clrtest.Ldstr("seed"), ret}},
		{Name: "Tell", Flags: 0x86, Ret: clrtest.String, Code: []clrtest.Ins{
			clrtest.Ldstr("Alice's "), arg0, clrtest.Callvirt(own, "Name", clrtest.String),
			clrtest.Call(str, "Concat", true, clrtest.String, clrtest.String, clrtest.String), ret}},
		{Name: "Height", Flags: 0x86, Ret: clrtest.I4, Code: []clrtest.Ins{arg0, clrtest.Ldfld(own, "height", clrtest.I4), ret}},
	}
	oak.Methods = []*clrtest.Method{
		{Name: ".ctor", Flags: 0x1886, Ret: clrtest.Void, Args: []clrtest.T{clrtest.I4}, Code: []clrtest.Ins{
			arg0, arg1, clrtest.LdcI4(100), op(0x58), clrtest.Call(own, ".ctor", false, clrtest.Void, clrtest.I4), ret}},
		{Name: "Name", Flags: override, Ret: clrtest.String, Code: []clrtest.Ins{clrtest.Ldstr("oak"), ret}},
	}
	two := []clrtest.T{clrtest.I4, clrtest.I4}
	sums.Fields = []*clrtest.Field{{Name: "é", Flags: 0x16, Type: clrtest.I4}, {Name: "ö", Flags: 0x16, Type: clrtest.I4}}
	sums.Methods = []*clrtest.Method{
		{Name: "To", Flags: static, Ret: clrtest.I4, Args: two[:1], Code: []clrtest.Ins{
			arg0, op(0x2d, 2), clrtest.LdcI4(0), ret, // 0 for 0
			arg0, arg0, clrtest.LdcI4(1), op(0x59), clrtest.Call(clrtest.Class(sums), "To", true, clrtest.I4, clrtest.I4), op(0x58), ret}},
		{Name: "Times", Flags: static, Ret: clrtest.I4, Args: two, Code: []clrtest.Ins{arg0, arg1, op(0x5a), ret}},
		{Name: "Wide", Flags: static, Ret: clrtest.I8, Args: two, Code: []clrtest.Ins{arg0, op(0x6a), arg1, op(0x6a), op(0x5a), ret}},
		{Name: "Over", Flags: static, Ret: clrtest.I4, Args: two, Code: []clrtest.Ins{arg0, arg1, op(0x5b), ret}},
		{Name: "Pick", Flags: static, Ret: clrtest.String, Args: two[:1], Code: []clrtest.Ins{
			arg0, clrtest.Switch(6, 12), clrtest.Ldstr("neither"), ret,
			clrtest.Ldstr("kite"), ret, clrtest.Ldstr("lantern"), ret}},
		{Name: "Apart", Flags: static, Ret: clrtest.I4, Code: []clrtest.Ins{ // two fields, named by one letter each
			clrtest.LdcI4(1), clrtest.Stsfld(clrtest.Class(sums), "é", clrtest.I4), clrtest.LdcI4(2), clrtest.Stsfld(clrtest.Class(sums), "ö", clrtest.I4),
			clrtest.Ldsfld(clrtest.Class(sums), "é", clrtest.I4), ret}},
	}
	dll := string((&clrtest.Asm{Name: "Garden.Code", Types: []*clrtest.Type{seed, oak, sums}}).Bytes())
	other := string((&clrtest.Asm{Name: "Other.Code", Types: []*clrtest.Type{{Namespace: "Other", Name: "Thing", Flags: 1, Base: &object}}}).Bytes())
	for _, order := range [][]string{{dll, other}, {other, dll}} { // packed, then not
		lib := filepath.Join(t.TempDir(), "lib.so")
		if err := os.WriteFile(lib, []byte(storeOf(order...)), 0o600); err != nil {
			t.Fatal(err)
		}
		got := map[string]any{}
		webNet(t, `
const all = netAssemblies(new Uint8Array(require("fs").readFileSync(process.argv[2]))).map((f) => new CLR.Asm(f()));
const env = { files: new Map(), saveFile() {}, now: () => 0, zone: () => 0 };
const $ = netRun(all.filter((a) => a.name === "Garden.Code"), netBase(env)), S = "Garden.Sums", oak = $.make("Garden.Oak", 7), seed = $.make("Garden.Seed", 7);
let fault = ""; try { $.call(S, "Over", 7, 0); } catch (e) { fault = "fault"; }
const bad = $.compileAll().bad;
console.log(JSON.stringify({ names: all.map((a) => a.name).sort(), to: $.call(S, "To", 10), apart: $.call(S, "Apart"), times: $.call(S, "Times", 123456789, 1000), wide: String($.call(S, "Wide", 123456789, 1000)),
  over: $.call(S, "Over", -7, 2), fault, pick: [0, 1, 2, -1].map((n) => $.call(S, "Pick", n)), oak: $.call("Garden.Seed", "Tell", oak), seed: $.call("Garden.Seed", "Tell", seed),
  height: $.call("Garden.Seed", "Height", oak), bad, missing: [...$.missing] }));`, &got, lib)
		want := map[string]any{
			"names": []any{"Garden.Code", "Other.Code"}, "to": 55.0, "apart": 1.0, "times": -1097262584.0, "wide": "123456789000",
			"over": -3.0, "fault": "fault", "pick": []any{"kite", "lantern", "neither", "neither"},
			"oak": "Alice's oak", "seed": "Alice's seed", "height": 107.0, "bad": []any{}, "missing": []any{},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got  %v\nwant %v", got, want)
		}
	}
}

// TestWebNetWhole: a line the story has gone on to but not shown yet is
// kept when the game saves as a variable changes, and a game that saves
// at any other time plays as it would by itself.
func TestWebNetWhole(t *testing.T) {
	var got map[string]any
	webNet(t, `
const play = (early, on) => { // a story of six lines, whose place changes before the third and the fifth
  const LINES = ["one", "two", "three", "four", "five", "six"], S = "Ink.Runtime.Story", A = "Ink.Runtime.StoryState", types = { [S]: [], [A]: [] };
  const add = (t, n, k, f) => { const m = { n, gen: 0, pt: Array(k) }; m.f = (...x) => { m.f = f; return m.f(...x); }; types[t].push(m); return m; }; // (made on its first call, as compiled ones are)
  const story = { st: { at: 0, place: 0 } }; let file = "", points = [], due = false;
  const save = (point) => { file = json.f(story.st); if (point) points.push(file); };
  const state = add(S, "get_state", 0, (s) => s.st), copy = add(A, "Copy", 0, (st) => ({ ...st })), json = add(A, "ToJson", 0, (st) => JSON.stringify(st)), load = add(A, "LoadJson", 1, (st, x) => { Object.assign(st, JSON.parse(x)); });
  const tell = add(S, "VariableStateDidChangeEvent", 2, () => { if (early) save(true); else due = true; });
  const next = add(S, "Continue", 0, (s) => { const st = state.f(s), n = st.at++; if (n === 2 || n === 4) { st.place++; tell.f(s, "place", st.place); } return LINES[n]; });
  add(S, "ChooseChoiceIndex", 1, () => {});
  const $ = { named: (n) => ({ methods: () => types[n] || [] }) }, took = on ? netWhole($) : null;
  save(); const seen = [];
  while (story.st.at < 6) {
    let line = next.f(story); load.f(story.st, file); due = false; // (left before the line is shown, and opened again)
    if (story.st.at === 6) break;
    line = next.f(story); seen.push(line); save(due); due = false;
  }
  return { took, seen: seen.join(" "), points: points.map((p) => JSON.parse(p).at).join() };
};
const none = netWhole({ named: () => ({ methods: () => [] }) });
console.log(JSON.stringify({ none, was: play(true, false), early: play(true, true), late: play(false, true), bare: play(false, false) }));`, &got)
	all := "one two three four five six"
	want := map[string]any{
		"none":  false,
		"was":   map[string]any{"took": nil, "seen": "one two four six", "points": "3,5"},
		"early": map[string]any{"took": true, "seen": all, "points": "3,5"},
		"late":  map[string]any{"took": true, "seen": all, "points": "3,5"},
		"bare":  map[string]any{"took": nil, "seen": all, "points": "3,5"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %v\nwant %v", got, want)
	}
}

// TestWebNetText: a MonoGame game's numbers are written, and its patterns
// matched, as .NET 8 does it.
func TestWebNetText(t *testing.T) {
	var got struct {
		Double, Single []string
		Match          []string
	}
	webNet(t, `
const O = netBase({ files: new Map(), saveFile() {}, now: () => 0, zone: () => 0 }), $ = netRun([], O);
const find = (p, s) => { const r = new O["System.Text.RegularExpressions.Regex"](); r.ctor(p); const m = r.Match(s); return m.get_Success() ? m.get_Value() : "none"; };
console.log(JSON.stringify({ double: [1e-4, 1e-5, 1.5e-5, -1e-5, 0.5, 1e14, 1e15, 1.5e15, 1e16, -1e16, 1e17, 123456789012345680].map((x) => $.num(x)), single: [1e-4, 1e-5, 1.5e-5, 0.1, 1e8, 1e9].map((x) => $.num(Math.fround(x), true)),
  match: [find("^\\p{Lu}", "Alice"), find("^\\p{Lu}", "alice"), find("^\\w+$", "Zo\u00e9"), find("[\\w-]+:", "Zo\u00e9-1: Bob"), find("\\W+", "Zo\u00e9, Bob"), find("^\\w\\-\\w\\ \\#$", "\u00e9-b #"), find("\\d", "\u0663"), find("\\D", "\u0663"),
    find("[^\\]\\w]", "a]!"), find("^\\\\w$", "\\w"), find("^..$", "\u{1f600}") === "\u{1f600}" ? "two" : "one"] }));`, &got)
	for _, x := range []struct {
		name      string
		got, want []string
	}{
		{"double", got.Double, []string{"0.0001", "1E-05", "1.5E-05", "-1E-05", "0.5", "100000000000000", "1000000000000000", "1500000000000000", "10000000000000000", "-10000000000000000", "1E+17", "1.2345678901234568E+17"}},
		{"single", got.Single, []string{"0.0001", "1E-05", "1.5E-05", "0.1", "100000000", "1E+09"}},
		{"match", got.Match, []string{"A", "none", "Zoé", "Zoé-1:", ", ", "é-b #", "٣", "none", "!", `\w`, "two"}},
	} {
		if !slices.Equal(x.got, x.want) {
			t.Errorf("%s: got  %q\nwant %q", x.name, x.got, x.want)
		}
	}
}

// TestWebInkFloats: a translation leaves the story's numbers as they are
// written, for 1.0 is no whole number to the game's own runtime.
func TestWebInkFloats(t *testing.T) {
	const part = `{"inkVersion":20,"root":["done",{"happy":[["^Alice: 1.0 or 2.0?","\n","ev",1.0,2,"/",-3.0,1E+07,0.25,"out","/ev",{"#f":5}],"end",null],"global decl":["ev",3.0,{"VAR=":"height"},"/ev","end",null]}],"listDefs":{}}`
	in, _ := json.Marshal(map[string]any{
		"fix":   json.RawMessage(`{"lang": "it", "kind": "translation", "fixes": [` + fixLine("T:happy#0", "Alice: 1.0 or 2.0?", "Alice: 1.0 o 2.0?") + `]}`),
		"parts": []any{map[string]string{"en": part, "base": part}}, "strs": map[string]string{"en": "{}", "base": "{}"}})
	var got struct {
		Parts   []string
		Applied int
	}
	webNet(t, "const x = "+string(in)+";\nconsole.log(JSON.stringify(inkTranslate(x.fix, x.parts, x.strs)));", &got)
	if want := strings.Replace(part, " or ", " o ", 1); got.Applied != 1 || len(got.Parts) != 1 || got.Parts[0] != want {
		t.Errorf("%d applied\ngot  %q\nwant %q", got.Applied, got.Parts, want)
	}
}

// TestWebInkTranslate: the web player makes the same texts from a
// compiled-ink game's translation as storyengine does, and skips the same
// fixes.
func TestWebInkTranslate(t *testing.T) {
	setAPKDir(t.TempDir())
	defer setAPKDir("")
	files := inkAPKFiles()
	fr := strings.Replace(talkPart("Bonjour Bob"), "Alice = See you", "Alice = À plus", 1)
	files["assets/x/ink/talk-fr.json"] = strings.Replace(fr, `"^Alice = Bye then","\n"`, `"^Alice = Bon","\n","^Alice = Bonne nuit Bob","\n"`, 1)
	files["assets/x/strings/strings-fr.json"] = strings.Replace(files["assets/x/strings/strings-fr.json"], `"Note 2"`, `"Note 2\n"`, 1)
	dir := filepath.Join(t.TempDir(), "garden")
	writeFiles(t, dir, map[string]string{"garden.apks": splitPackage(t, files, false)})
	pkg := filepath.Join(dir, "garden.apks")
	fixes := strings.Join([]string{
		fixLine("T:happy#0", "Alice = PLAY hello_1", "Alice = SPIEL hallo"), // code
		fixLine("T:happy#1", "Alice = See you", "Bob = Bis bald"),           // code
		fixLine("T:happy#1", "Alice = See you", "Alice = Bis bald"),
		fixLine("T:happy#1", "Alice = See you", "Alice = Zweimal"), // a second
		fixLine("T:happy#9", "Alice = See you", "Alice = Mehr"),    // unknown
		fixLine("T:sad#0", "Alice = Bye then", "Alice = Weg"),      // the French has two lines here
		fixLine("S:note-1", "Note 9", "Notiz"),                     // changed
		fixLine("S:note-2", "Note 2", "Notiz zwei"),
		fixLine("S:presence-dozing", "Dozing", "Schläft"),
	}, ",")
	for lang, base := range map[string]string{"it": "", "es": "fr"} {
		fixed := `{"lang": "` + lang + `", "kind": "translation", "base": "` + base + `", "fixes": [` + fixes + `]}`
		if err := os.WriteFile(pkg+".fix."+lang+".json", []byte(fixed), 0o600); err != nil {
			t.Fatal(err)
		}
		st, v := storyIn(t, pkg, lang)
		if st == nil {
			t.Fatalf("no story in %s", lang)
		}
		f := v.fix.afresh()
		f.apply()
		text := func(path string) string {
			b, err := f.read(path)
			if err != nil {
				t.Fatal(err)
			}
			return strings.TrimSpace(strings.TrimPrefix(string(b), "\ufeff"))
		}
		type pair struct {
			En   string `json:"en"`
			Base string `json:"base"`
		}
		in := struct {
			Fix   json.RawMessage `json:"fix"`
			Parts []pair          `json:"parts"`
			Strs  pair            `json:"strs"`
		}{Fix: json.RawMessage(fixed), Strs: pair{files["assets/x/strings/strings-en.json"], files["assets/x/strings/strings-"+cmp.Or(base, "en")+".json"]}}
		for i := range f.ti {
			in.Parts = append(in.Parts, pair{text(f.ei[i]), text(f.ti[i])})
		}
		b, err := json.Marshal(in)
		if err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(t.TempDir(), "in.json")
		if err := os.WriteFile(file, b, 0o600); err != nil {
			t.Fatal(err)
		}
		var got struct {
			Parts         []string
			Strs          string
			Applied, Left int
		}
		webNet(t, `
const x = JSON.parse(require("fs").readFileSync(process.argv[2], "utf8"));
console.log(JSON.stringify(inkTranslate(x.fix, x.parts, x.strs)));`, &got, file)
		if got.Applied != f.counts.applied || f.made && got.Left != f.missing || f.counts.applied < 3 {
			t.Errorf("%s: %d applied, %d left; storyengine's %d, %d", lang, got.Applied, got.Left, f.counts.applied, f.missing)
		}
		same := func(name, js string, b []byte) {
			var a, c any
			if err := json.Unmarshal([]byte(js), &a); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(b, &c); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(a, c) {
				t.Errorf("%s: %s is not storyengine's:\n%s\n%s", lang, name, js, b)
			}
		}
		if len(got.Parts) != len(f.ti) {
			t.Fatalf("%d parts of %d", len(got.Parts), len(f.ti))
		}
		for i, p := range f.ti {
			b, ok := f.files[p]
			if !ok {
				b = []byte(text(p))
			}
			same(p, got.Parts[i], b)
		}
		strs := map[string]string{}
		if err := json.Unmarshal(f.files[f.ts], &strs); err != nil {
			t.Fatal(err)
		}
		all := map[string]string{} // storyengine writes the package's strings with the fixed ones
		if err := json.Unmarshal([]byte(in.Strs.Base), &all); err != nil {
			t.Fatal(err)
		}
		maps.Copy(all, strs)
		b, _ = json.Marshal(all)
		same("strings", got.Strs, b)
	}
}

// TestWebNetAlarms: an alarm a MonoGame game sets runs its receiver's own
// code when it is due, with what was put in its intent, and the notification
// that makes reaches the page. A later alarm for the same takes its place,
// and one cancelled never comes. What the alarms will show can be had ahead,
// for the app, with none shown or lost.
func TestWebNetAlarms(t *testing.T) {
	ext := func(asm, ns, name string) clrtest.T {
		return clrtest.Class(&clrtest.Ext{Asm: asm, Namespace: ns, Name: name})
	}
	const android, core = "Mono.Android", "Xamarin.AndroidX.Core"
	context, intent := ext(android, "Android.Content", "Context"), ext(android, "Android.Content", "Intent")
	receiver, notification := ext(android, "Android.Content", "BroadcastReceiver"), ext(android, "Android.App", "Notification")
	builder := clrtest.Class(&clrtest.Ext{Outer: &clrtest.Ext{Asm: core, Namespace: "AndroidX.Core.App", Name: "NotificationCompat"}, Name: "Builder"})
	manager := ext(core, "AndroidX.Core.App", "NotificationManagerCompat")
	arg1, arg2 := clrtest.Op(0x03), clrtest.Op(0x04)
	bell := &clrtest.Type{Namespace: "Garden", Name: "Bell", Flags: 1, Base: &receiver}
	bell.Methods = []*clrtest.Method{
		{Name: ".ctor", Flags: 0x1886, Ret: clrtest.Void, Code: []clrtest.Ins{clrtest.Op(0x02), clrtest.Call(receiver, ".ctor", false, clrtest.Void), clrtest.Ret}},
		{Name: "OnReceive", Flags: 0x00c6, Ret: clrtest.Void, Args: []clrtest.T{context, intent}, Code: []clrtest.Ins{
			arg1, clrtest.Call(manager, "From", true, manager, context),
			arg2, clrtest.Ldstr("number"), clrtest.LdcI4(0), clrtest.Callvirt(intent, "GetIntExtra", clrtest.I4, clrtest.String, clrtest.I4),
			arg1, clrtest.Ldstr("bells"), clrtest.Newobj(builder, context, clrtest.String),
			clrtest.Ldstr("Alice"), clrtest.Callvirt(builder, "SetContentTitle", builder, clrtest.String),
			arg2, clrtest.Ldstr("words"), clrtest.Callvirt(intent, "GetStringExtra", clrtest.String, clrtest.String),
			clrtest.Callvirt(builder, "SetContentText", builder, clrtest.String),
			clrtest.Callvirt(builder, "Build", notification),
			clrtest.Callvirt(manager, "Notify", clrtest.Void, clrtest.I4, notification), clrtest.Ret}},
	}
	lib := filepath.Join(t.TempDir(), "lib.so")
	dll := string((&clrtest.Asm{Name: "Garden.Code", Types: []*clrtest.Type{bell}}).Bytes())
	if err := os.WriteFile(lib, []byte(storeOf(dll)), 0o600); err != nil {
		t.Fatal(err)
	}
	var got map[string][]string
	webNet(t, webCode(t, []string{"function netAhead("})+`
const all = netAssemblies(new Uint8Array(require("fs").readFileSync(process.argv[2]))).map((f) => new CLR.Asm(f())), told = []; let $;
const env = { files: new Map(), saveFile() {}, now: () => Date.now(), zone: () => 0, lang: "en", read: () => null, receive: (cls, ctx, i) => $.make(cls).OnReceive(ctx, i), notify: (id, n) => { told.push(n ? id + " " + n.title + ": " + n.text : "gone " + id); } };
const O = netGame(env, netBase(env)); $ = netRun(all, O);
const make = (n, ...a) => { const o = new O[n](); if (o.ctor) o.ctor(...a); return o; }, act = make("Android.App.Activity"), clock = act.GetSystemService("alarm"), notes = act.GetSystemService("notification");
const pending = (id, words) => { const i = make("Android.Content.Intent", act, $.named("Garden.Bell")); i.PutExtra("number", id); i.PutExtra("words", words); return O["Android.App.PendingIntent"].GetBroadcast(act, id, i, 0); };
const set = (id, words, ms) => clock.Set(0, BigInt(Date.now() + ms), pending(id, words));
set(1, "Bob is at the gate.", 20); set(1, "Bob is at the door.", 40); set(2, "The kettle is on.", 60); set(3, "Nobody came.", 30); clock.Cancel(pending(3)); set(4, "Next week.", 7 * 864e5);
const NET = { O, dead: false }, hush = env.notify; env.notify = (id, n) => { if (NET.hear) NET.hear.push({ who: n.title, text: n.text }); else hush(id, n); };
const ahead = netAhead().sort((a, b) => a.at - b.at).map((x) => Math.round((x.at - Date.now()) / 864e5) + " " + x.who + ": " + x.text);
setTimeout(() => { const left = [...O.$alarms.keys()]; notes.Cancel(1); O.$still(); console.log(JSON.stringify({ told, ahead, left, after: [...O.$alarms.keys()] })); }, 200);
`, &got, lib)
	want := map[string][]string{
		"told":  {"1 Alice: Bob is at the door.", "2 Alice: The kettle is on.", "gone 1"},
		"ahead": {"0 Alice: Bob is at the door.", "0 Alice: The kettle is on.", "7 Alice: Next week."},
		"left":  {"Garden.Bell 4"}, "after": {},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// TestWebNetDays: the start of each of a MonoGame game's days is kept, and
// once an ending was reached the story goes back to one: the game's files
// are that day's again, its settings as they are now but for the language,
// and the later days are dropped. A game started again drops them too.
func TestWebNetDays(t *testing.T) {
	var got map[string]string
	webNet(t, webCode(t, []string{"const netDayIds = ", "function netDays(", "async function netDayBack("})+`
const kv = new Map(), toasts = [], log = []; let sure = true;
const kvKeep = (db, k, v) => { kv.set(k, structuredClone(v)); }, kvKept = async (k) => structuredClone(kv.get(k)), toast = (m) => { toasts.push(m.slice(0, 15)); }, closeMenu = () => {}, showStart = () => {};
const confirmBox = async (q) => { log.push(q); return sure; }, netStop = () => { log.push("stop"); }, netStart = () => { log.push("start"); }, netKeep = () => {}; setTimeout = (f) => f();
const kvGet = kvKept, tabKeeps = () => true, db = { transaction: () => ({ objectStore: () => ({ put: (v, k) => kvKeep(db, k, v) }) }) };
const NET = { on: true, db, key: "net:garden", fs: new Map(), jobs: [], days: { done: false, over: false, list: [] }, seen: [] };
const put = (o) => { for (const [k, v] of Object.entries(o)) NET.fs.set("/data/" + k + ".save", JSON.stringify(v)); netDays(); };
const days = () => NET.days.list.map((d) => d.id + "=" + d.n).join(" ") + (NET.days.done ? " done" : ""), out = {};
(async () => {
  put({ cn: { "current-language": "en", speed: 1 }, m: { m: ["0601"] }, m0601: { m: [] } }); out.before = days();
  put({ m0601: { m: ["Hello, Alice."] }, sv: 1 }); put({ m0601: { m: ["Hello, Alice.", "Hello, Bob."] }, sv: 2 });
  NET.jobs = [1]; put({ m: { m: ["0601", "0602"] }, m0602: { m: ["Rain."] }, sv: 3 }); out.busy = days(); NET.jobs = []; put({ sv: 4 });
  NET.over = false; put({ m: { m: ["0601", "0602", "0605"] }, m0605: { m: ["Sun."] }, sv: 5 }); out.three = days();
  NET.over = true; put({ sv: 6 }); put({ sv: 7 }); out.end = days(); out.toasts = toasts.join();
  put({ cn: { "current-language": "fr", speed: 3 } });
  sure = false; await netDayBack(NET.days.list[1]); out.no = log.join("|"); log.length = 0; sure = true;
  await netDayBack(NET.days.list[1]); out.back = days(); out.did = log.join("|"); out.files = [...NET.fs].map(([k, v]) => k.slice(6, -5) + ":" + v).join(" "); out.kept = JSON.stringify(kv.get("net:garden:days"));
  put({ m: { m: ["0601", "0602", "0604"] }, m0604: { m: ["Fog."] }, sv: 8 }); out.other = days();
  NET.fs.delete("/data/m0602.save"); NET.fs.delete("/data/m0604.save"); put({ m: { m: ["0601"] }, m0601: { m: [] } }); put({ m0601: { m: ["Hello, Alice."] } }); out.again = days();
  // begun before days were kept: the day it stands in has no start to go back to
  NET.days = { done: false, over: false, list: [] }; put({ m: { m: ["0601", "0602"] }, m0602: { m: ["Rain."] } }); NET.days.list = []; NET.seen = netDayIds(); put({ sv: 9 }); out.old = days();
  put({ m: { m: ["0601", "0602", "0603"] }, m0603: { m: ["Hail."] } }); out.next = days();
  NET.over = true; put({ m: { m: ["0601", "0602", "0603", "0606"] }, m0606: { m: ["The end."] } }); out.last = days(); // (an ending's own day)
  log.length = 0; const wait = netDayBack(NET.days.list[0]); NET.days = { list: [] }; await wait; out.moved = log.join("|"); // (opened again behind the question)
  console.log(JSON.stringify(out));
})();`, &got)
	const ask = "Go back to the start of Day 2? Everything after it is lost."
	want := map[string]string{
		"before": "", "busy": "0601=1", "three": "0601=1 0602=2 0605=3", "end": "0601=1 0602=2 0605=3 done", "toasts": "Earlier days ar",
		"no": ask, "did": ask + "|stop|start", "back": "0601=1 0602=2 done",
		"files": `cn:{"current-language":"en","speed":3} m:{"m":["0601","0602"]} m0601:{"m":["Hello, Alice.","Hello, Bob."]} sv:4 m0602:{"m":["Rain."]}`,
		"kept":  `{"done":true,"over":false,"list":[{"id":"0601","n":1},{"id":"0602","n":2}]}`,
		"other": "0601=1 0602=2 0604=3 done", "again": "0601=1 done", "old": "", "next": "0603=3", "last": "0603=3 done",
		"moved": "Go back to the start of Day 3? Everything after it is lost.",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}
