package main

import (
	"cmp"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/assetcar/cartest"
	"github.com/robdevops/storyengine/internal/dexvm"
	"github.com/robdevops/storyengine/internal/machocode/machtest"
	"github.com/robdevops/storyengine/internal/nib/nibtest"
	"github.com/robdevops/storyengine/internal/objc"
	"github.com/robdevops/storyengine/story"
)

// lostTalk is a story whose app's rules are kept, not read: two links
// not joined by "|" are no choice in it.
const lostTalk = ":: StoryTitle\nPicnic\n\n:: Start\n<<set $tea = \"mint\">>The kettle whistles.\n[[Gate]]\n\n:: Gate\nA gate, and a dog.\n[[Hill]]\n\n:: Hill\nUp the hill.\n[[Pour the tea|Pour]] | [[Open the hamper|Hamper]]\n\n:: Pour\nTwo cups.\n\n:: Hamper\nBread.\n"

const lostApp = "com.example.alicepicnicaapl"

func lostOne(value string) lostRule {
	p := namePrint
	return lostRule{App: p(lostApp), Name: p("$tea"), Value: p(value),
		Busy:    [2]string{p("story_alice_is_busy"), p("story_bob_is_busy")},
		Waiting: [2]string{p("story_alice_is_waiting_for_you"), p("story_bob_is_waiting_for_you")},
		Checkpoints: [][2]string{
			{p(rewindPrefix + "1"), ""}, {p(rewindPrefix + "2"), p("Gate")}, {p(rewindPrefix + "3_new"), p("Hill")},
		}}
}

func lostStrings() map[string]string {
	return map[string]string{"story_alice_is_busy": "[Alice is busy]", "story_bob_is_busy": "[Bob is busy]",
		"story_alice_is_waiting_for_you": "[Alice waits]", "story_bob_is_waiting_for_you": "[Bob waits]",
		rewindPrefix + "1": "From the kettle", rewindPrefix + "2": "From the gate", rewindPrefix + "3_new": "From the hill"}
}

// TestLostRules: the rules kept for an iPhone app whose code is encrypted
// are the story's in storyengine and in the web player alike: its joined
// choices, its lines chosen by a variable and its checkpoints; none of
// them for another app, nor if a name of them isn't in the package.
func TestLostRules(t *testing.T) {
	was := lostRules
	t.Cleanup(func() { lostRules = was })
	tea := func(set string) string { return strings.ReplaceAll(lostTalk, `"mint"`, set) }
	for _, c := range []struct {
		name, app, src string
		kept           bool
		value          string
		so             bool // the variable has the value
	}{
		{"kept", lostApp, lostTalk, true, "mint", true},
		{"true", lostApp, tea("true"), true, "true", true},
		{"false", lostApp, tea("true>><<set $tea = false"), true, "true", false},
		{"another app", "com.example.bobpicnicaapl", lostTalk, false, "mint", true},
		{"no such passage", lostApp, strings.ReplaceAll(lostTalk, "Gate", "Fence"), false, "mint", true},
		{"another value", lostApp, strings.ReplaceAll(lostTalk, "mint", "black"), false, "mint", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			lostRules = append(was[:len(was):len(was)], lostOne(c.value))
			row, _ := json.Marshal(lostOne(c.value))
			strs := string(stringsJSON(lostStrings()))
			files := map[string]string{"StoryData_en.txt": c.src, "strings_en.json": strs, "Picnic": string(arm64Code(true))}
			pkg := filepath.Join(t.TempDir(), "a.ipa")
			writeFiles(t, filepath.Dir(pkg), map[string]string{"a.ipa": ipaOf(t, c.app, files)})
			vs, notes, _ := packageStories(pkg, "picnic")
			if len(vs) != 1 {
				t.Fatal(len(vs), notes)
			}
			st, err := story.Parse(strings.NewReader(c.src), "picnic")
			if err != nil {
				t.Fatal(err)
			}
			d, items := derive(vs[0], st)
			want := story.Derived{}
			if c.kept {
				want.Joined = true
				want.Busy = []story.Said{{If: "$tea is " + c.value, Text: "[Alice is busy]"}, {Text: "[Bob is busy]"}}
				want.Waiting = []story.Said{{If: "$tea is " + c.value, Text: "[Alice waits]"}, {Text: "[Bob waits]"}}
				want.Checkpoints = []story.Link{{Text: "From the kettle", Target: "Start"}, {Text: "From the gate", Target: "Gate"}, {Text: "From the hill", Target: "Hill"}}
			}
			if got := (story.Derived{Joined: d.Joined, Busy: d.Busy, Waiting: d.Waiting, Checkpoints: d.Checkpoints}); !reflect.DeepEqual(got, want) {
				t.Errorf("storyengine: %+v, items %+v", got, items)
			}
			var got any
			fanPage(t, pkg, nil, `LOST.push(`+string(row)+`); await open(); await sleep(60000);
const at = (id) => [E.chapterLabel(id), id], busy = () => [E.busyText(null), E.waitingText(null)], w = (await loadLangData("en")).w;
const out = { joined: !!w.joined, said: busy(), other: !w.said ? null : [w.said.StoryBusy.not, w.said.StoryWaiting.not], points: w.appCheckpoints ? w.checkpoints.map((c) => [c.text, c.target]) : null, reached: w.appCheckpoints ? E.getChapters(true).map(at) : null };
return out;`, &got)
			b, _ := json.Marshal(got)
			said := `{"joined":false,"other":null,"points":null,"reached":null,"said":[null,null]}`
			if c.kept {
				points := `[["From the kettle","Start"],["From the gate","Gate"],["From the hill","Hill"]]`
				said = `{"joined":true,"other":["[Bob is busy]","[Bob waits]"],"points":` + points + `,"reached":` + points + `,"said":["[Alice is busy]","[Alice waits]"]}`
				if !c.so {
					said = strings.ReplaceAll(said, `["[Alice is busy]","[Alice waits]"]`, `["[Bob is busy]","[Bob waits]"]`)
				}
			}
			if string(b) != said {
				t.Errorf("web player:\n%s\nwant\n%s", b, said)
			}
		})
	}
}

// TestLostFills: the same for an app whose header has one line of each
// kind, with a word its code puts another string in the place of; a
// language whose texts do without the word has the other rules still.
func TestLostFills(t *testing.T) {
	was := lostRules
	t.Cleanup(func() { lostRules = was })
	r := lostOne("mint")
	r.Name, r.Value, r.Busy, r.Waiting = "", "", [2]string{}, [2]string{}
	r.Fills = [][2]string{{namePrint("$whoNow"), namePrint("name_alice")}}
	lostRules = append(was[:len(was):len(was)], r)
	row, _ := json.Marshal(r)
	for _, c := range []struct{ name, who, busy, long, waiting string }{
		{"filled", "$whoNow", "[Alice paints]", "[Alice sleeps]", "[Alice waits]"},
		{"without the word", "She", "[She paints]", "[She sleeps]", "[She waits]"},
		{"another word", "$whoElse", "", "", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			strs := lostStrings()
			for k := range strs {
				if strings.HasPrefix(k, "story_") {
					delete(strs, k)
				}
			}
			strs["name_alice"] = "Alice"
			strs["story_painter_is_busy"] = "[" + c.who + " paints]"
			strs["story_painter_is_busy_long"] = "[" + c.who + " sleeps]"
			strs["story_painter_is_waiting_for_you"] = "[" + c.who + " waits]"
			files := map[string]string{"StoryData_en.txt": lostTalk, "strings_en.json": string(stringsJSON(strs)), "Picnic": string(arm64Code(true))}
			pkg := filepath.Join(t.TempDir(), "a.ipa")
			writeFiles(t, filepath.Dir(pkg), map[string]string{"a.ipa": ipaOf(t, lostApp, files)})
			vs, notes, _ := packageStories(pkg, "picnic")
			if len(vs) != 1 {
				t.Fatal(len(vs), notes)
			}
			st, err := story.Parse(strings.NewReader(lostTalk), "picnic")
			if err != nil {
				t.Fatal(err)
			}
			d, items := derive(vs[0], st)
			text := func(ss []story.Said) string {
				if len(ss) != 1 {
					return ""
				}
				return ss[0].Text
			}
			if text(d.Busy) != c.busy || text(d.BusyLong) != c.long || text(d.Waiting) != c.waiting || !d.Joined || len(d.Checkpoints) != 3 {
				t.Errorf("storyengine: %+v, items %+v", d, items)
			}
			var got [5]any
			fanPage(t, pkg, nil, `LOST.push(`+string(row)+`); await open(); await sleep(60000);
const w = (await loadLangData("en")).w;
return [E.busyText(null) || "", E.busyText({ d: 3600000 }) || "", E.waitingText(null) || "", !!w.joined, w.checkpoints.length];`, &got)
			if want := [5]any{c.busy, c.long, c.waiting, true, 3.0}; got != want {
				t.Errorf("web player: %v, want %v", got, want)
			}
		})
	}
}

// lampTale is a story whose app moves a variable by a macro and shows one
// of its lines as a picture.
const lampTale = `:: StoryTitle
Lamp

:: Start
<<set $glow = 50>><<dim -10>>Alice lights a lamp.
[lamp]
[[Wait|Porch]]

:: Porch
<<dim +25>>Bob comes up the path.
[lamp]
<<set $broken = 1>>The lamp falls.
[lamp]
`

// TestLostCode: what an encrypted app's code does in the story, its macro,
// its picture row and its music, comes from the kept rules, and storyengine
// and the web player do the same with them.
func TestLostCode(t *testing.T) {
	was := lostRules
	t.Cleanup(func() { lostRules = was })
	p, fills := namePrint, nibtest.Value{Key: "UIAutoresizingMask", V: 18}
	rule := lostRule{App: p(lostApp), Fills: [][2]string{}, Checkpoints: [][2]string{},
		Macro: &lostMacro{Name: p("dim"), Var: p("glow"), Middle: 50},
		Picture: &lostRow{Marker: p("[lamp]"), Of: []lostTest{
			{Var: p("broken"), N: 1, Pic: p("shards")}, {Var: p("glow"), N: 60, Least: true, Unset: 50, Pic: p("bright")}, {Pic: p("faint")}}},
		Music: [][2]string{{p("elsewhere"), p("evening")}, {p("Porch"), p("path")}, {p("Start"), p("missing")}},
	}
	row, _ := json.Marshal(rule)
	label := nibtest.View{Class: "UILabel", W: 40, H: 20, Text: "None", Font: "Roboto-Regular", More: []nibtest.Value{fills}}
	button := nibtest.View{Class: "UIButton", W: 40, H: 20, Text: "None", More: []nibtest.Value{fills}}
	named := func(class string, h float64, kid nibtest.View) nibtest.View {
		return nibtest.View{Named: class, W: 40, H: h, Kids: []nibtest.View{kid}}
	}
	all := image.Rect(0, 0, 40, 80)
	files := map[string]string{"StoryData_en.txt": lampTale, "Picnic": string(arm64Code(true)), "Evening.mp3": "ID3", "path.mp3": "ID3",
		"Main.storyboardc/home-view-a.nib": string(nibtest.Views(nibtest.View{W: 40, H: 100, Field: "view", Kids: []nibtest.View{
			{Class: "UIImageView", W: 40, H: 100, Picture: "unused", More: []nibtest.Value{fills}},
			{Class: "UITableView", W: 40, H: 100, More: []nibtest.Value{fills}}}})),
		"CellContentTemplates.nib": string(nibtest.Views(nibtest.View{W: 40, H: 100, Kids: []nibtest.View{
			named("TextCellContent", 20, label), named("ChoiceCellContent", 20, button), named("ButtonCellContent", 20, button),
			named("LampCell", 50, nibtest.View{Class: "UIImageView", X: 10, Y: 5, W: 20, H: 30, Picture: "faint"})}})),
	}
	for _, n := range []string{"unused", "choice-btn-chosen-stretchable", "choice-btn-unchosen-stretchable", "shards", "bright", "faint@2x"} {
		files[n+".png"] = pngFill(40, 80, all, color.White)
	}
	pkg := filepath.Join(t.TempDir(), "a.ipa")
	writeFiles(t, filepath.Dir(pkg), map[string]string{"a.ipa": ipaOf(t, lostApp, files)})
	vs, notes, _ := packageStories(pkg, "lamp")
	if len(vs) != 1 {
		t.Fatal(len(vs), notes)
	}
	st, err := story.Parse(strings.NewReader(lampTale), "lamp")
	if err != nil {
		t.Fatal(err)
	}
	if c := lostCode(vs[0].app.get(), vs[0].app, st); c != nil && len(c.macros)+len(c.pics) > 0 {
		t.Error("a macro or a picture with no rule for the app")
	}
	broken := rule
	broken.Picture = &lostRow{Marker: rule.Picture.Marker, Of: append(slices.Clone(rule.Picture.Of[:2]), lostTest{Pic: p("gone")})}
	lostRules = []lostRule{broken}
	if c := lostCode(nil, vs[0].app, st); len(c.macros) != 1 || c.pics != nil {
		t.Errorf("with a picture the package has not: %+v", c)
	}
	lostRules = []lostRule{rule}
	codeRules(vs[0], st)
	if _, files := storyPictures(vs[0], st, nil); len(files) != 3 {
		t.Errorf("the pictures a slim copy keeps: %q", files)
	}
	code := lostCode(nil, vs[0].app, st)
	if len(code.macros) != 1 || code.macros[0].name != "dim" || len(code.pics) != 1 || code.pics[0].marker != "[lamp]" || !slices.Equal(code.pics[0].names, []string{"shards", "bright", "faint"}) {
		t.Fatalf("%+v", code)
	}
	// away from the middle rounded down, back to it up and one more; at 100, nothing of it counts
	host := func(vars map[string]string) dexvm.Host {
		return dexvm.Host{Get: func(k string) (string, bool) { v, ok := vars[k]; return v, ok }, Set: func(k, v string) { vars[k] = v }}
	}
	for _, c := range []struct {
		at   string
		n    int
		want string
	}{{"50", 10, "61"}, {"50", -10, "39"}, {"80", 10, "83"}, {"80", -10, "76"}, {"20", 5, "23"}, {"100", 7, "100"}, {"", 0, "-1"}, {"lit", 10, "1"}} {
		vars := map[string]string{"$glow": c.at}
		if c.at == "" {
			delete(vars, "$glow") // (the app's 0)
		}
		if _, err := code.macros[0].prog.Run(host(vars), c.n); err != nil {
			t.Error(err)
		}
		if got := vars["$glow"]; got != c.want {
			t.Errorf("%q by %d: %q, want %s", c.at, c.n, got, c.want)
		}
	}
	// the same in the web player, for every number at every value
	var want strings.Builder
	for at := -20; at <= 120; at++ {
		for n := -30; n <= 30; n++ {
			vars := map[string]string{"$glow": strconv.Itoa(at)}
			code.macros[0].prog.Run(host(vars), n)
			pic, _ := code.pics[0].prog.Run(host(vars))
			want.WriteString(vars["$glow"] + pic.(string)[:1] + ",")
		}
	}
	var got [6]any
	fanPage(t, pkg, nil, `LOST.length = 0; LOST.push(`+string(row)+`); await open(); await sleep(60000);
const story = (await loadLangData("en")).w, vars = { glow: 0 }, e = { vars }, first = {}; let all = "";
for (const n of ["shards", "bright", "faint"]) first[textPrint(n)] = n[0];
for (let at = -20; at <= 120; at++) for (let n = -30; n <= 30; n++) { vars.glow = at; story.macros.dim(e, String(n)); all += vars.glow + first[story.picRow.choose(vars)] + ","; }
const rows = () => E.getSequence().filter((n) => n.pic !== undefined).map((n) => first[n.pic]).join("");
const M = G.appMusic;
return [all === `+strconv.Quote(want.String())+`, rows(), first[story.picRow.choose({ broken: 1 })] + first[story.picRow.choose({ glow: "60" })] + first[story.picRow.choose({})],
  JSON.stringify(SK.picRow.img), document.querySelectorAll(".sk-pic img").length, [...M.keys].join() + " " + M.map.get("Porch").file.name + " " + M.map.get(M.def).file.name];`, &got)
	if want := [6]any{true, "fss", "sbf", `{"w":20,"h":30,"m":[0,5,0,15],"g":1}`, 3.0, "Porch path.mp3 evening.mp3"}; got != want {
		t.Errorf("web player: %v, want %v", got, want)
	}
}

// TestLostMap: an iPhone app's map screen, its code encrypted, is shown
// by the rules kept for it, with its own interface files and pictures; an
// app with a picture of it missing has no map.
func TestLostMap(t *testing.T) {
	was := lostRules
	t.Cleanup(func() { lostRules = was })
	p := namePrint
	lostRules = []lostRule{{App: p("com.example.alicegarden"), Map: &lostMap{
		Class: p("Plan"), Var: p("alice"), Title: [2]string{p("titleView"), p("plan_title")},
		Base: [2]string{p("baseView"), p("plan")}, Here: [2]string{p("aliceView"), p("bobView")},
		Places: [][2]string{{p("garden"), p("plan_alice_garden")}, {p("pond"), p("plan_alice_pond")}, {p("nowhere"), ""}},
	}}}
	files := planFiles(t, "", false, false)
	files["Picnic"] = string(arm64Code(true))
	view := func(field string) nibtest.View { return nibtest.View{Class: "UIImageView", W: 40, H: 80, Field: field} }
	files["Main.storyboardc/plan-view.nib"] = string(nibtest.Views(nibtest.View{W: 40, H: 100, Field: "view", Kids: []nibtest.View{
		view("baseView"), view("aliceView"), view("bobView"),
		{Class: "UILabel", Y: 80, W: 40, H: 10, Field: "titleView", Text: "None", Font: "Roboto-Regular"}}}))
	files["plan-EN.png"] = pngFill(40, 80, image.Rect(0, 0, 40, 80), color.NRGBA{0, 0, 255, 255})
	files["plan_alice_pond-EN.png"] = pngFill(40, 80, image.Rect(0, 0, 4, 4), color.NRGBA{0, 255, 0, 255})
	read := func() (*storyMap, string) {
		dir := filepath.Join(t.TempDir(), "garden")
		writeFiles(t, dir, map[string]string{"garden.ipa": ipaOf(t, "com.example.alicegarden", files)})
		m, _ := readOnly(t, dir).Map.(*storyMap)
		return m, dir
	}
	m, dir := read()
	if m == nil {
		t.Fatal("no map")
	}
	if !reflect.DeepEqual(m.ms.vars, []string{"alice"}) || len(m.unlock) != 0 || m.never {
		t.Errorf("map %+v %+v", m.ms, m)
	}
	pic := func(name string) *objc.Shown { return &objc.Shown{HasPic: true, Pic: name} }
	at := func(name string) *objc.Shown {
		return &objc.Shown{HasPic: name != "-", Pic: strings.Trim(name, "-"), HasHidden: true, Hidden: name == "-"}
	}
	for _, c := range []struct {
		vars   story.Vars
		places []string
		alice  *objc.Shown
		bob    *objc.Shown
	}{
		{story.Vars{}, nil, nil, nil},
		{story.Vars{"alice": "attic"}, nil, nil, nil},
		{story.Vars{"alice": "nowhere"}, nil, at("-"), at("-")},
		{story.Vars{"alice": "pond"}, []string{"alice=pond"}, at("plan_alice_pond"), at("plan_alice_pond-EN")},
		{story.Vars{"alice": "garden"}, []string{"alice=garden"}, at("plan_alice_garden"), at("")}, // (no file for its text)
	} {
		want := map[string]*objc.Shown{"baseView": pic("plan-EN"), "titleView": {HasText: true, Text: "Garden"}}
		if c.alice != nil {
			want["aliceView"], want["bobView"] = c.alice, c.bob
		}
		if got := m.showIPA(c.vars); !reflect.DeepEqual(got, want) {
			t.Errorf("%v: %+v", c.vars, got)
		}
		if got := m.places(c.vars); !slices.Equal(got, c.places) {
			t.Errorf("%v: places %q", c.vars, got)
		}
	}
	vars := story.Vars{"alice": "pond"}
	b, _, err := m.render(vars)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(strings.NewReader(string(b)))
	if err != nil {
		t.Fatal(err)
	}
	k := img.Bounds().Dx() / 40
	for _, c := range []struct {
		x, y int
		want color.NRGBA
	}{{20, 40, color.NRGBA{0, 0, 255, 255}}, {36, 75, color.NRGBA{255, 0, 0, 255}}, {3, 1, color.NRGBA{0, 255, 0, 255}}} {
		if got := color.NRGBAModel.Convert(img.At(c.x*k, c.y*k)); got != c.want {
			t.Errorf("(%d, %d): %v, not %v", c.x, c.y, got, c.want)
		}
	}
	into := t.TempDir()
	var out strings.Builder
	if code := slimOne(filepath.Join(dir, "garden.ipa"), filepath.Join(into, "garden.zip"), slimFlags{}, &out, nil); code != 0 {
		t.Fatalf("slim: %s", out.String())
	}
	sm, _ := readOnly(t, into).Map.(*storyMap)
	if sm == nil {
		t.Fatal("no map in a slim copy")
	}
	if s, _, err := sm.render(vars); err != nil || string(s) != string(b) {
		t.Error("a slim copy's map drawn differently", err)
	}
	delete(files, "plan-EN.png")
	if m, _ := read(); m != nil && m.showIPA(vars)["baseView"].Pic != "" {
		t.Error("a picture that isn't there")
	}
	files["Assets.car"] = "none"
	if m, _ := read(); m != nil {
		t.Error("a map without its pictures")
	}
}

// TestLostRulesSame: the web player keeps the same rules.
func TestLostRulesSame(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("web", "player.html"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?s)\nconst LOST = (\[.*?\n\]);`).FindSubmatch(b)
	if m == nil {
		t.Fatal("no LOST in the web player")
	}
	kept := slices.DeleteFunc(slices.Clone(lostRules), func(r lostRule) bool { return r.Status != nil || r.Faces || r.Dates != nil }) // (the header, and the word on pictures, are the bots' alone)
	for i := range kept {
		if m := kept[i].Map; m != nil {
			c := *m
			c.Class = "" // (which only this one needs)
			kept[i].Map = &c
		}
	}
	var got []lostRule
	if err := json.Unmarshal(regexp.MustCompile(`,\s*\]$`).ReplaceAll(m[1], []byte("]")), &got); err != nil || !reflect.DeepEqual(got, kept) {
		t.Errorf("web %+v, storyengine %+v, %v", got, kept, err)
	}
}

// TestWebLostMap: the web player's map of such an app opens from the
// button on its screen: the app's own layout, as large as fits by the
// shape the layout has, its own pictures, unpacked as they are shown, in
// the story's language, and the place the story's variable says.
func TestWebLostMap(t *testing.T) {
	p, fills := namePrint, nibtest.Value{Key: "UIAutoresizingMask", V: 18}
	rule, _ := json.Marshal(lostRule{App: p("com.example.alicegarden"), Fills: [][2]string{}, Checkpoints: [][2]string{}, Map: &lostMap{
		Var: p("alice"), Title: [2]string{p("titleView"), p("plan_title")},
		Base: [2]string{p("baseView"), p("plan")}, Here: [2]string{p("aliceView"), p("bobView")},
		Places: [][2]string{{p("garden"), p("plan_alice_garden")}, {p("pond"), p("plan_alice_pond")}, {p("nowhere"), ""}},
	}})
	view := func(field, pic string) nibtest.View {
		return nibtest.View{Class: "UIImageView", W: 40, H: 80, Field: field, Picture: pic, More: []nibtest.Value{fills, {Key: "UIContentMode", V: 1}}}
	}
	row := func(class string, kid nibtest.View) nibtest.View {
		return nibtest.View{Named: class, W: 40, H: 20, Kids: []nibtest.View{kid}}
	}
	label := nibtest.View{Class: "UILabel", W: 40, H: 20, Text: "None", Font: "Roboto-Regular", More: []nibtest.Value{fills}}
	button := nibtest.View{Class: "UIButton", W: 40, H: 20, Text: "None", More: []nibtest.Value{fills}}
	files := planFiles(t, "", false, false)
	files["Picnic"] = string(arm64Code(true))
	files["Main.storyboardc/home-view-a.nib"] = string(nibtest.Views(nibtest.View{W: 40, H: 100, Field: "view", Kids: []nibtest.View{
		{Class: "UIImageView", W: 40, H: 100, Picture: "unused", More: []nibtest.Value{fills}},
		{Class: "UITableView", W: 40, H: 100, More: []nibtest.Value{fills}}, {Class: "UIButton", W: 10, H: 10, Picture: "map-btn"}}}))
	files["CellContentTemplates.nib"] = string(nibtest.Views(nibtest.View{W: 40, H: 100, Kids: []nibtest.View{
		row("TextCellContent", label), row("ChoiceCellContent", button), row("ButtonCellContent", button)}}))
	files["Main.storyboardc/plan-view-b.nib"] = string(nibtest.Views(nibtest.View{W: 40, H: 100, Field: "view", Kids: []nibtest.View{
		{Y: 10, W: 40, H: 80, Shape: 0.5, Kids: []nibtest.View{view("baseView", ""), view("aliceView", "plan_unset"), view("bobView", ""),
			{Class: "UILabel", W: 40, H: 10, Field: "titleView", Text: "None", Font: "Roboto-Regular"},
			{Class: "UIButton", W: 10, H: 10, Picture: "map-btn", Shape: 0x01}}}}}))
	fill := func(r image.Rectangle, c color.Color) string { return pngFill(40, 80, r, c) }
	all := image.Rect(0, 0, 40, 80)
	raw := func(name, src string) cartest.Picture {
		m, err := png.Decode(strings.NewReader(src))
		if err != nil {
			t.Fatal(err)
		}
		return cartest.Raw(name, m)
	}
	files["Assets.car"] = string(cartest.Catalog(raw("plan-EN", fill(all, color.NRGBA{0, 0, 255, 255})),
		raw("plan_alice_garden", fill(image.Rect(20, 40, 40, 80), color.NRGBA{255, 0, 0, 255}))))
	files["plan_unset.png"] = fill(all, color.NRGBA{0, 255, 255, 255})
	files["plan_alice_pond.png"] = fill(image.Rect(0, 40, 20, 80), color.NRGBA{0, 255, 0, 255})
	for _, n := range []string{"map-btn", "choice-btn-chosen-stretchable", "choice-btn-unchosen-stretchable"} {
		files[n+".png"] = fill(all, color.White)
	}
	pkg := filepath.Join(t.TempDir(), "garden.ipa")
	if err := os.WriteFile(pkg, []byte(ipaOf(t, "com.example.alicegarden", files)), 0o644); err != nil {
		t.Fatal(err)
	}
	var got any
	fanPage(t, pkg, nil, `LOST.length = 0; LOST.push(`+string(rule)+`); await open();
if (!SK || !SK.map) return "no map: " + !!SK;
await sleep(60000);
const data = E.getPlayerData.bind(E), out = [], b = [...document.querySelectorAll("button.sk-corner")].find((x) => x.title === "Map"); // (its strings come later)
if (!b) return "no button"; b.focus(); if (b.title !== "Garden") return b.title;
for (const at of ["garden", "pond", "nowhere", "attic", ""]) {
  E.getPlayerData = () => ({ ...data(), vars: at ? { alice: at } : {} });
  b.click(); await sleep(20000);
  const box = document.querySelector(".sk-screen"), f = box.querySelector(".sk-map"), r = f.getBoundingClientRect(), all = box.getBoundingClientRect();
  const seen = [...f.querySelectorAll("canvas")].map((c) => [...c.getContext("2d").getImageData(30, 60, 1, 0x01).data].join("."));
  out.push([at, f.querySelector(".txt").textContent, Math.round(100 * r.width / r.height), r.width <= all.width + 1 && r.height <= all.height + 1, seen.join(" "), f.children.length].join(", "));
  const q = f.querySelector("button").getBoundingClientRect(), top = document.elementFromPoint(q.x + q.width / 2, q.y + q.height / 2);
  if (top.tagName !== "BUTTON") return "under " + top.className;
  top.click(); await sleep(1500);
  if (document.querySelector(".sk-screen")) return "still open";
}
return out;`, &got)
	want := []any{
		"garden, Garden, 50, true, 0.0.255.255 255.0.0.255, 4", // (no file for its text)
		"pond, Garden, 50, true, 0.0.255.255, 4",
		"nowhere, Garden, 50, true, 0.0.255.255, 3",
		"attic, Garden, 50, true, 0.0.255.255, 4", // (the layout's own picture, as in the bots)
		", Garden, 50, true, 0.0.255.255, 4",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%q", got)
	}
}

// TestLostPeople: an app whose encrypted code names the speakers, one of
// them never tagged in the story, and whose map shows two people, each
// in a colour of their own, or both in one place; in storyengine and in
// the web player alike. The places' names are read beside the code.
func TestLostPeople(t *testing.T) {
	was := lostRules
	t.Cleanup(func() { lostRules = was })
	p := namePrint
	r := lostRule{App: p("com.example.alicegarden"), Fills: [][2]string{{p("$whoNow"), p("name_alice")}},
		Speakers:    [][2]string{{p("robot"), p("name_robot")}, {p("alice"), p("name_alice")}, {p("bob"), p("name_bob")}},
		Checkpoints: [][2]string{{p(rewindPrefix + "1"), ""}, {p(rewindPrefix + "2"), p("Gate")}},
		Map: &lostMap{People: []lostPerson{
			{p("alice"), p("name_alice"), p("aliceView"), p("aliceText"), p("a")},
			{p("bob"), p("name_bob"), p("bobView"), p("bobText"), p("b")}},
			Both: p("ab"), Until: []string{p("Gate")},
			Places: [][2]string{{p("garden"), p("mint")}, {p("lawn"), p("mint")}, {p("pond"), p("blue")}, {p("lost"), ""}}}}
	row, _ := json.Marshal(r)
	r.Map.Class = p("Plan")
	lostRules = []lostRule{r}
	files := planFiles(t, "", false, false)
	delete(files, "Main.storyboardc/plan-view.nib")
	delete(files, "Main.storyboardc/home-view.nib")
	files["Main.storyboardc/home.nib"] = string(nibtest.Screen("home", "Home", "home-view-a"))
	files["Main.storyboardc/plan.nib"] = string(nibtest.Screen("plan", "Plan", "plan-view-b"))
	files["StoryData_en.txt"] = ":: Start\n<<set $alice = away>><<set $bob = away>>Beep.\n<<d alice>>A plan of the garden.<<endd>>\n[[Gate]]\n\n:: Gate\n<<d bob>>The gate is open.<<endd>>\n<<d bob>>Mind the dog.<<endd>>\n[[In|Shed]] | [[Out|Lane]]\n\n:: Shed\n<<set $alice = lawn>><<set $bob = pond>>Dark.\n\n:: Lane\nSunny.\n"
	files["strings_en.json"] = string(stringsJSON(map[string]string{"name_alice": "Alice", "name_bob": "Bob", "name_robot": "Robot",
		"story_person_is_busy": "[$whoNow paints]", "story_person_is_waiting_for_you": "[$whoNow waits]",
		rewindPrefix + "1": "From the start", rewindPrefix + "2": "From the gate"}))
	places := [][2]string{{"garden", "Garden"}, {"lawn", "Front lawn"}, {"pond", "Pond"}, {"lost", "???"}}
	code := func(places ...[2]string) string {
		f := machtest.File{Encrypted: true}
		f.Func().Ret()
		f.Pairs([2]string{"garden", "no list of them all"})
		f.Pairs(places...)
		return string(f.Bytes())
	}
	files["Picnic"] = code(places...)
	fills := nibtest.Value{Key: "UIAutoresizingMask", V: 18}
	view := func(field, pic string) nibtest.View {
		return nibtest.View{Class: "UIImageView", W: 40, H: 100, Field: field, Picture: pic, More: []nibtest.Value{fills}}
	}
	line := func(field string, y float64) nibtest.View {
		return nibtest.View{Class: "UILabel", Y: y, W: 40, H: 10, Field: field, Text: "Nobody", Font: "Roboto-Regular"}
	}
	files["Main.storyboardc/plan-view-b.nib"] = string(nibtest.Views(nibtest.View{W: 40, H: 100, Field: "view", Kids: []nibtest.View{
		view("", "plan"), view("aliceView", ""), view("bobView", ""), line("aliceText", 80), line("bobText", 90),
		{Class: "UIButton", W: 10, H: 10, Picture: "map-btn"}}}))
	row1 := func(class string, kid nibtest.View) nibtest.View {
		return nibtest.View{Named: class, W: 40, H: 20, Kids: []nibtest.View{kid}}
	}
	label := nibtest.View{Class: "UILabel", W: 40, H: 20, Text: "None", Font: "Roboto-Regular", More: []nibtest.Value{fills}}
	button := nibtest.View{Class: "UIButton", W: 40, H: 20, Text: "None", More: []nibtest.Value{fills}}
	files["Main.storyboardc/home-view-a.nib"] = string(nibtest.Views(nibtest.View{W: 40, H: 100, Field: "view", Kids: []nibtest.View{
		{Class: "UIImageView", W: 40, H: 100, Picture: "unused", More: []nibtest.Value{fills}},
		{Class: "UITableView", W: 40, H: 100, More: []nibtest.Value{fills}}, {Class: "UIButton", W: 10, H: 10, Picture: "map-btn"}}}))
	files["CellContentTemplates.nib"] = string(nibtest.Views(nibtest.View{W: 40, H: 100, Kids: []nibtest.View{
		row1("TextCellContent", label), row1("ChoiceCellContent", button), row1("ButtonCellContent", button)}}))
	all := image.Rect(0, 0, 40, 80)
	var pics []cartest.Picture
	for n, c := range map[string]color.NRGBA{"a-mint": {1, 0, 0, 255}, "a-blue": {2, 0, 0, 255}, "b-mint": {3, 0, 0, 255}, "b-blue": {4, 0, 0, 255}, "ab-mint": {5, 0, 0, 255}, "ab-blue": {6, 0, 0, 255}} {
		m, err := png.Decode(strings.NewReader(pngFill(40, 80, all, c)))
		if err != nil {
			t.Fatal(err)
		}
		pics = append(pics, cartest.Raw(n, m))
	}
	files["Assets.car"] = string(cartest.Catalog(pics...))
	for _, n := range []string{"plan", "map-btn", "choice-btn-chosen-stretchable", "choice-btn-unchosen-stretchable"} {
		files[n+".png"] = pngFill(40, 80, all, color.White)
	}
	write := func() string {
		dir := filepath.Join(t.TempDir(), "garden")
		writeFiles(t, dir, map[string]string{"garden.ipa": ipaOf(t, "com.example.alicegarden", files)})
		return dir
	}
	dir := write()
	st := readOnly(t, dir)
	m, _ := st.Map.(*storyMap)
	if m == nil {
		t.Fatal("no map")
	}
	if !reflect.DeepEqual(m.ms.vars, []string{"alice", "bob"}) || !slices.Equal(m.unlock, []string{"Gate"}) || m.never {
		t.Errorf("map %+v %+v", m.ms, m)
	}
	if want := map[string]string{"robot": "Robot", "alice": "Alice", "bob": "Bob"}; !reflect.DeepEqual(st.Speakers, want) || st.DefaultSpeaker != "robot" {
		t.Errorf("speakers %v, default %q", st.Speakers, st.DefaultSpeaker)
	}
	vs, _, _ := packageStories(filepath.Join(dir, "garden.ipa"), "garden")
	if len(vs) != 1 {
		t.Fatal(len(vs))
	}
	own, err := story.Parse(strings.NewReader(files["StoryData_en.txt"]), "garden")
	if err != nil {
		t.Fatal(err)
	}
	if d, _ := derive(vs[0], own); !slices.Contains(d.Waiting, story.Said{Text: "[Bob waits]"}) || len(d.Waiting) != 3 {
		t.Errorf("reminder %v", d.Waiting)
	}
	cases := []struct {
		alice, bob string
		want       string
	}{
		{"garden", "pond", "a-mint b-blue Alice: Garden, Bob: Pond"},
		{"lawn", "garden", "ab-mint - Alice: Front lawn, Bob: Garden"},
		{"lost", "pond", " b-blue Alice: ???, Bob: Pond"},
		{"garden", "", ""}, {"attic", "pond", ""},
	}
	for _, c := range cases {
		vars := story.Vars{"alice": c.alice}
		if c.bob != "" {
			vars["bob"] = c.bob
		}
		got, s := "", m.showIPA(vars)
		if len(s) > 0 {
			bob := s["bobView"].Pic
			if s["bobView"].Hidden {
				bob = "-"
			}
			got = s["aliceView"].Pic + " " + bob + " " + s["aliceText"].Text + ", " + s["bobText"].Text
		}
		if got != c.want {
			t.Errorf("%q %q: %q, want %q", c.alice, c.bob, got, c.want)
		}
	}
	var got any
	ask, _ := json.Marshal([][]string{{"garden", "pond"}, {"lawn", "garden"}, {"lost", "pond"}, {"garden", ""}, {"attic", "pond"}})
	fanPage(t, filepath.Join(dir, "garden.ipa"), nil, `LOST.length = 0; LOST.push(`+string(row)+`); await open();
if (!SK || !SK.map) return "no map: " + !!SK;
const b = [...document.querySelectorAll("button.sk-corner")].find((x) => x.title === "Map");
if (!b) return "no button";
await sleep(60000);
const data = E.getPlayerData.bind(E), out = [];
E.getPlayerData = () => ({ ...data(), seen: { Start: 1 } }); skCorners(); out.push(b.hidden);
const own = G.tweePassages; G.tweePassages = new Map([["Alice", {}]]); skCorners(); // (a story open before this one)
G.tweePassages = own; skCorners(); out.push(b.hidden);
E.getPlayerData = data; skCorners(); out.push(b.hidden);
const lines = E.getSequence().filter((n) => n.type === "text").map((n) => n.who + "/" + n.processedValue);
out.push(lines.join(" "), E.busyText({ spk: "bob" }), E.busyText({ spk: "robot" }), E.waitingText(null));
for (const [alice, bob] of `+string(ask)+`) {
  E.getPlayerData = () => ({ ...data(), vars: bob ? { alice, bob } : { alice } });
  b.click(); await sleep(20000);
  const f = document.querySelector(".sk-screen .sk-map");
  out.push([...f.querySelectorAll("canvas")].map((c) => c.getContext("2d").getImageData(20, 40, 1, 0x01).data[0]).join(" ") + "|" + [...f.querySelectorAll(".txt")].map((x) => x.textContent).join(", "));
  f.querySelector("button").click(); await sleep(1500);
}
return out;`, &got)
	want := []any{true, true, false, "Robot/Beep. Alice/A plan of the garden. Bob/The gate is open. Bob/Mind the dog.", "[Bob paints]", "[Robot paints]", "[Bob waits]",
		"1 4|Alice: Garden, Bob: Pond", "5|Alice: Front lawn, Bob: Garden", "4|Alice: ???, Bob: Pond", "|Nobody, Nobody", "|Nobody, Nobody"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("web player: %q", got)
	}
	plain := string(files["strings_en.json"]) // a language that does without the word, and a tag for the one without
	files["strings_en.json"] = strings.ReplaceAll(plain, "$whoNow", "She")
	files["StoryData_en.txt"] = strings.Replace(files["StoryData_en.txt"], "Dark.", "<<d robot>>Dark.<<endd>>", 1)
	if st := readOnly(t, write()); st.DefaultSpeaker != "robot" || st.Speakers["robot"] != "Robot" {
		t.Errorf("speakers %v, default %q", st.Speakers, st.DefaultSpeaker)
	}
	files["Picnic"] = code(places[1:]...) // (a place without a name)
	if m, _ := readOnly(t, write()).Map.(*storyMap); m != nil {
		t.Error("a map without its places' names")
	}
}

// TestLostDoc: GAMES-CAVEATS.md shows the rules as they are.
func TestLostDoc(t *testing.T) {
	b, err := os.ReadFile("GAMES-CAVEATS.md")
	if err != nil {
		t.Fatal(err)
	}
	type object = map[string]any
	var got, want []object
	for _, m := range regexp.MustCompile("(?s)```json\n(.*?)```").FindAllStringSubmatch(string(b), -1) {
		var o object
		if err := json.Unmarshal([]byte(m[1]), &o); err != nil {
			t.Fatal(err)
		}
		delete(o, "packages")
		got = append(got, o)
	}
	for _, r := range lostRules {
		if r.Faces {
			f := lostStyleFaces[0]
			want = append(want, object{"kind": "app", "speakerPictures": object{"style": f.key, "usual": f.standard[0]}})
			continue
		}
		if r.Dates != nil {
			var ds []string
			for _, d := range r.Dates {
				ds = append(ds, d.Format("2006-01-02 15:04:05"))
			}
			want = append(want, object{"kind": "app", "parts": ds})
			continue
		}
		if h := r.Status; h != nil {
			want = append(want, object{"kind": "app", "header": object{
				"number": object{"title": h.NumberTitle, "variable": h.Var, "from": h.Lo, "to": h.Hi, "times": h.Mul, "plus": h.Add, "zeroIf": h.Dead},
				"flag":   object{"title": h.FlagTitle, "on": h.On, "off": h.Off, "set": h.Set, "clear": h.Clear},
			}})
			continue
		}
		o := object{"kind": "app", "choices": "joined"}
		var marks, speakers []object
		for _, c := range r.Checkpoints {
			marks = append(marks, object{"label": c[0], "passage": cmp.Or(c[1], "start")})
		}
		o["checkpoints"] = marks
		for _, s := range r.Speakers {
			speakers = append(speakers, object{"tag": s[0], "name": s[1]})
		}
		if speakers != nil {
			o["speakers"] = speakers
		}
		for k, ids := range map[string][2]string{"busy": r.Busy, "waiting": r.Waiting} {
			if r.Name != "" {
				o[k] = object{"variable": r.Name, "value": r.Value, "equal": ids[0], "other": ids[1]}
			} else {
				o[k] = object{"word": r.Fills[0][0], "name": r.Fills[0][1]}
			}
		}
		if m := r.Map; m != nil && m.People != nil {
			o["map"] = object{"people": m.People, "both": m.Both, "until": m.Until, "places": m.Places}
		} else if m != nil {
			o["map"] = object{"var": m.Var, "title": m.Title, "base": m.Base, "here": m.Here, "places": m.Places}
		}
		if m := r.Macro; m != nil {
			o["macro"] = object{"name": m.Name, "variable": m.Var, "middle": m.Middle}
		}
		if x := r.Picture; x != nil {
			var of []object
			for _, t := range x.Of {
				p := object{"picture": t.Pic}
				if t.Var != "" {
					p["variable"] = t.Var
					p[map[bool]string{false: "is", true: "orMore"}[t.Least]] = t.N
				}
				if t.Unset != 0 {
					p["unset"] = t.Unset
				}
				of = append(of, p)
			}
			o["picture"] = object{"line": x.Marker, "of": of}
		}
		if r.Music != nil {
			o["music"] = r.Music
		}
		want = append(want, o)
	}
	b, _ = json.Marshal(want)
	want = nil
	if err := json.Unmarshal(b, &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("GAMES-CAVEATS.md says %v, want %v", got, want)
	}
}
