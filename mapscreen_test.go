package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"maps"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/robdevops/storyengine/internal/arsc/arsctest"
	"github.com/robdevops/storyengine/internal/axml/axmltest"
	"github.com/robdevops/storyengine/internal/dex/dextest"
	"github.com/robdevops/storyengine/internal/screen"
	"github.com/robdevops/storyengine/story"
)

// The invented garden app's resources: its views, layouts and pictures.
const (
	gvButton  = 0x7f0a0010
	gvCredits = 0x7f0a0011
	gvBase    = 0x7f0a0001
	gvAlice   = 0x7f0a0002
	gvBob     = 0x7f0a0003
	glPlan    = 0x7f030001
	glStory   = 0x7f030002
	glCredits = 0x7f030003
	gpPlan    = 0x7f020001
	gpAliceG  = 0x7f020002 // Alice in the garden
	gpAliceP  = 0x7f020003 // at the pond
	gpBobP    = 0x7f020004 // Bob at the pond
	gvBoth    = 0x7f0a0004
	gpBoth    = 0x7f020005 // Alice at the pond once Bob is away
)

// planApp is the shape of the invented garden app's code: how its
// story's button is hidden and shown, and whether its layout has the
// button gone.
type planApp struct {
	until    string // the constant the button is hidden by; "" for none
	neverOn  bool   // the code never shows it again
	gone     bool   // the button is gone in the layout
	noReads  bool   // the plan's code reads no variable
	language string // the story's language, "en" unless set
	both     bool   // a marker chosen by both variables together
	bobAway  int    // how many more places the story sends Bob to
}

// planDex is the app's code: the story's screen has a button whose
// onClick, openPlan, starts the plan, and another, openCredits, the
// credits; update() hides the plan's button until a passage, then shows
// it. The plan shows its layout, and its markers by "plan_alice_" and
// "plan_bob_" and each one's place, by getIdentifier; the credits read
// no variable.
func planDex(g planApp) []byte {
	var f dextest.File
	const st, plan, credits = "Lgarden/Story;", "Lgarden/Plan;", "Lgarden/Credits;"
	str := "Ljava/lang/String;"
	intent := "Landroid/content/Intent;"
	initIntent := f.MethodSig(intent, "<init>", "V", "Landroid/content/Context;", "Ljava/lang/Class;")
	start := f.MethodSig(st, "startActivity", "V", intent)
	for _, o := range [][2]string{{"openPlan", plan}, {"openCredits", credits}} {
		f.CodeOf(f.MethodSig(st, o[0], "V", "Landroid/view/View;"), 4, 2, dextest.Join(
			dextest.Op2(0x22, 0, f.Type(intent)), dextest.Op2(0x1c, 1, f.Type(o[1])),
			dextest.Invoke(initIntent, 0, 2, 1), dextest.Invoke(start, 2, 0), dextest.ReturnVoid())...)
	}
	find := f.MethodSig(st, "findViewById", "Landroid/view/View;", "I")
	setVis := f.MethodSig("Landroid/view/View;", "setVisibility", "V", "I")
	index := f.MethodSig("Lgarden/Engine;", "indexOfWayPoint", "I", str)
	update := dextest.Join(dextest.Const(0, gvButton), dextest.Invoke(find, 3, 0), dextest.MoveResult(0))
	if g.until != "" {
		update = dextest.Join(update, dextest.ConstString(1, f.Str(g.until)), dextest.InvokeStatic(index, 1), dextest.MoveResultValue(1))
		if g.neverOn {
			update = dextest.Join(update, dextest.Const16(2, 8), dextest.Invoke(setVis, 0, 2), dextest.ReturnVoid())
		} else {
			update = dextest.Join(update, dextest.Op2(0x3b, 1, 8), // if-gez v1: to the showing
				dextest.Const16(2, 8), dextest.Invoke(setVis, 0, 2), dextest.ReturnVoid(),
				dextest.Const4(2, 0), dextest.Invoke(setVis, 0, 2), dextest.ReturnVoid())
		}
	} else {
		update = dextest.Join(update, dextest.ReturnVoid())
	}
	f.CodeOf(f.MethodSig(st, "update", "V"), 4, 1, update...)

	content := f.MethodSig(plan, "setContentView", "V", "I")
	f.CodeOf(f.MethodSig(plan, "onCreate", "V", "Landroid/os/Bundle;"), 3, 2, dextest.Join(
		dextest.Const(0, glPlan), dextest.Invoke(content, 1, 0), dextest.ReturnVoid())...)
	get := f.MethodSig("Lgarden/Engine;", "get", str, str)
	sbInit := f.MethodSig("Ljava/lang/StringBuilder;", "<init>", "V", str)
	app := f.MethodSig("Ljava/lang/StringBuilder;", "append", "Ljava/lang/StringBuilder;", str)
	toStr := f.MethodSig("Ljava/lang/StringBuilder;", "toString", str)
	res := f.MethodSig(plan, "getResources", "Landroid/content/res/Resources;")
	ident := f.MethodSig("Landroid/content/res/Resources;", "getIdentifier", "I", str, str, str)
	pfind := f.MethodSig(plan, "findViewById", "Landroid/view/View;", "I")
	setImg := f.MethodSig("Landroid/widget/ImageView;", "setImageResource", "V", "I")
	var resume []uint16
	for _, who := range []struct {
		name string
		view int32
	}{{"alice", gvAlice}, {"bob", gvBob}} {
		read := dextest.ConstString(0, f.Str("$"+who.name))
		if g.noReads {
			read = dextest.ConstString(0, f.Str(who.name))
		}
		resume = dextest.Join(resume, read, dextest.InvokeStatic(get, 0), dextest.MoveResult(0),
			dextest.Op2(0x22, 1, f.Type("Ljava/lang/StringBuilder;")), dextest.ConstString(2, f.Str("plan_"+who.name+"_")),
			dextest.Invoke(sbInit, 1, 2), dextest.Invoke(app, 1, 0), dextest.Invoke(toStr, 1), dextest.MoveResult(1),
			dextest.Invoke(res, 6), dextest.MoveResult(2), dextest.ConstString(3, f.Str("drawable")), dextest.ConstString(4, f.Str("garden")),
			[]uint16{0x6e | 4<<12, ident, 2 | 1<<4 | 3<<8 | 4<<12}, dextest.MoveResultValue(1),
			dextest.Const(2, who.view), dextest.Invoke(pfind, 6, 2), dextest.MoveResult(2), dextest.Invoke(setImg, 2, 1))
	}
	if g.both { // "plan_both_" + alice + "_at_" + bob
		resume = dextest.Join(resume, dextest.ConstString(0, f.Str("$alice")), dextest.InvokeStatic(get, 0), dextest.MoveResult(0),
			dextest.ConstString(5, f.Str("$bob")), dextest.InvokeStatic(get, 5), dextest.MoveResult(5),
			dextest.Op2(0x22, 1, f.Type("Ljava/lang/StringBuilder;")), dextest.ConstString(2, f.Str("plan_both_")),
			dextest.Invoke(sbInit, 1, 2), dextest.Invoke(app, 1, 0), dextest.ConstString(2, f.Str("_at_")), dextest.Invoke(app, 1, 2),
			dextest.Invoke(app, 1, 5), dextest.Invoke(toStr, 1), dextest.MoveResult(1),
			dextest.Invoke(res, 6), dextest.MoveResult(2), dextest.ConstString(3, f.Str("drawable")), dextest.ConstString(4, f.Str("garden")),
			[]uint16{0x6e | 4<<12, ident, 2 | 1<<4 | 3<<8 | 4<<12}, dextest.MoveResultValue(1),
			dextest.Const(2, gvBoth), dextest.Invoke(pfind, 6, 2), dextest.MoveResult(2), dextest.Invoke(setImg, 2, 1))
	}
	f.CodeOf(f.Method(plan, "onResume"), 7, 1, dextest.Join(resume, dextest.ReturnVoid())...)
	ccontent := f.MethodSig(credits, "setContentView", "V", "I")
	f.CodeOf(f.MethodSig(credits, "onCreate", "V", "Landroid/os/Bundle;"), 3, 2, dextest.Join(
		dextest.Const(0, glCredits), dextest.Invoke(ccontent, 1, 0), dextest.ReturnVoid())...)
	return f.Bytes()
}

// pngFill is a w by h PNG, clear but for the rectangle r in colour c.
func pngFill(w, h int, r image.Rectangle, c color.Color) string {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			img.Set(x, y, c)
		}
	}
	var b bytes.Buffer
	png.Encode(&b, img)
	return b.String()
}

// planStoryFile is the app's story: Alice goes from the garden to the
// gate, where the plan opens, and to the pond, where Bob is; once Bob is
// at "nowhere", a place with no picture.
const planStoryFile = `:: StoryTitle
Garden Plan

:: Start
<<set $alice to "garden">>
Alice is in the garden.
<<choice [[Walk|Gate]]>>

:: Gate
Alice is at the gate.
<<choice [[Walk on|Pond]]>>

:: Pond
<<set $alice to "pond">><<set $bob to "pond">>
They meet at the pond.
<<choice [[Bob leaves|Away]]>>

:: Away
<<set $bob to "nowhere">>
Bye.
`

// planPackage is the invented garden app's package, as g shapes it.
func planPackage(t *testing.T, g planApp) string {
	lang := cmpOr(g.language, "en")
	click := func(method string, id uint32) axmltest.Element {
		e := axmltest.Element{Name: "ImageView", Attrs: []axmltest.Attr{{Res: attrID, Type: 0x01, Data: id}, {Res: attrOnClick, Type: 0x03, Str: method}}}
		if g.gone && method == "openPlan" {
			e.Attrs = append(e.Attrs, axmltest.Attr{Res: attrVisibility, Type: 0x10, Data: 2})
		}
		return e
	}
	match := []axmltest.Attr{{Res: 0x010100f4, Type: 0x10, Data: 0xffffffff}, {Res: 0x010100f5, Type: 0x10, Data: 0xffffffff}}
	full := func(id uint32, more ...axmltest.Attr) axmltest.Element {
		return axmltest.Element{Name: "ImageView", Attrs: append(append([]axmltest.Attr{{Res: attrID, Type: 0x01, Data: id}}, match...), more...)}
	}
	files := map[string]string{
		"classes.dex": string(planDex(g)),
		"AndroidManifest.xml": string(axmltest.Tree(axmltest.Element{Name: "manifest", Attrs: []axmltest.Attr{{Name: "package", Type: 0x03, Str: "garden"}},
			Kids: []axmltest.Element{{Name: "application", Kids: []axmltest.Element{
				{Name: "activity", Attrs: []axmltest.Attr{{Res: 0x01010003, Type: 0x03, Str: ".Story"}}},
				{Name: "activity", Attrs: []axmltest.Attr{{Res: 0x01010003, Type: 0x03, Str: ".Credits"}}},
				{Name: "activity", Attrs: []axmltest.Attr{{Res: 0x01010003, Type: 0x03, Str: "garden.Plan"}}},
			}}}})),
		"res/layout/story.xml":   string(axmltest.Tree(axmltest.Element{Name: "FrameLayout", Kids: []axmltest.Element{click("openCredits", gvCredits), click("openPlan", gvButton)}})),
		"res/layout/credits.xml": string(axmltest.Tree(axmltest.Element{Name: "FrameLayout"})),
		"res/layout/plan.xml": string(axmltest.Tree(axmltest.Element{Name: "FrameLayout", Attrs: match, Kids: []axmltest.Element{
			full(gvBase, axmltest.Attr{Res: 0x01010119, Type: 0x01, Data: gpPlan}, axmltest.Attr{Res: 0x0101011d, Type: 0x10, Data: 1}),
			full(gvAlice, axmltest.Attr{Res: 0x0101011d, Type: 0x10, Data: 1}),
			full(gvBob, axmltest.Attr{Res: 0x0101011d, Type: 0x10, Data: 1}),
		}})),
		"res/drawable/plan.png":             pngFill(41, 82, image.Rect(0, 0, 41, 82), color.NRGBA{0, 128, 0, 255}),
		"res/drawable/alice_garden.png":     pngFill(41, 82, image.Rect(0, 0, 10, 10), color.NRGBA{255, 0, 0, 255}),
		"res/drawable/alice_pond.png":       pngFill(41, 82, image.Rect(30, 70, 41, 82), color.NRGBA{255, 0, 0, 255}),
		"res/drawable-de/alice_pond.png":    pngFill(41, 82, image.Rect(30, 70, 41, 82), color.NRGBA{255, 255, 0, 255}),
		"res/drawable/bob_pond.png":         pngFill(41, 82, image.Rect(0, 70, 10, 82), color.NRGBA{0, 0, 255, 255}),
		"resources.arsc":                    string(arsctest.Table(planEntries()...)),
		"assets/StoryData_" + lang + ".txt": planStoryFile,
	}
	if g.both {
		files["res/layout/plan.xml"] = string(axmltest.Tree(axmltest.Element{Name: "FrameLayout", Attrs: match, Kids: []axmltest.Element{
			full(gvBase, axmltest.Attr{Res: 0x01010119, Type: 0x01, Data: gpPlan}, axmltest.Attr{Res: 0x0101011d, Type: 0x10, Data: 1}),
			full(gvAlice, axmltest.Attr{Res: 0x0101011d, Type: 0x10, Data: 1}),
			full(gvBob, axmltest.Attr{Res: 0x0101011d, Type: 0x10, Data: 1}),
			full(gvBoth, axmltest.Attr{Res: 0x0101011d, Type: 0x10, Data: 1}),
		}}))
		files["res/drawable/both.png"] = pngFill(41, 82, image.Rect(15, 30, 26, 50), color.NRGBA{255, 0, 255, 255})
		files["resources.arsc"] = string(arsctest.Table(append(planEntries(),
			arsctest.Entry{ID: gpBoth, Type: "drawable", Path: "res/drawable/both.png", Name: "plan_both_pond_at_nowhere"})...))
	}
	if g.bobAway > 0 {
		var b strings.Builder
		b.WriteString(planStoryFile + "\n:: Wander\n")
		for i := range g.bobAway {
			fmt.Fprintf(&b, "<<set $bob to \"away%d\">>", i)
		}
		files["assets/StoryData_"+lang+".txt"] = b.String() + "\nOn.\n"
	}
	return zipOf(t, files)
}

// planEntries are the garden app's resources.
func planEntries() []arsctest.Entry {
	return []arsctest.Entry{
		{ID: gpPlan, Type: "drawable", Path: "res/drawable/plan.png", Name: "plan"},
		{ID: gpAliceG, Type: "drawable", Path: "res/drawable/alice_garden.png", Name: "plan_alice_garden"},
		{ID: gpAliceP, Type: "drawable", Path: "res/drawable/alice_pond.png", Name: "plan_alice_pond"},
		{ID: gpAliceP, Type: "drawable", Path: "res/drawable-de/alice_pond.png", Name: "plan_alice_pond", Lang: "de"},
		{ID: gpBobP, Type: "drawable", Path: "res/drawable/bob_pond.png", Name: "plan_bob_pond"},
		{ID: glPlan, Type: "layout", Path: "res/layout/plan.xml", Name: "plan"},
		{ID: glStory, Type: "layout", Path: "res/layout/story.xml", Name: "story"},
		{ID: glCredits, Type: "layout", Path: "res/layout/credits.xml", Name: "credits"},
	}
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// gardenMap is the story read from the garden package g shapes, and its
// map, nil for none.
func planMap(t *testing.T, g planApp) (*story.Story, *storyMap) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "garden")
	writeFiles(t, dir, map[string]string{"garden.apk": planPackage(t, g)})
	st := readOnly(t, dir)
	m, _ := st.Map.(*storyMap)
	return st, m
}

// TestMapFound: an app's map is the screen a button over the story
// opens, which reads the story's variables, found by the code's shape:
// its variables, the passage it opens at, and the places a playthrough
// shows; not a screen that reads none, a button gone in the layout or
// only ever hidden; a constant no passage has keeps it shut.
func TestMapFound(t *testing.T) {
	st, m := planMap(t, planApp{until: "Gate"})
	if m == nil {
		t.Fatalf("no map: %q", st.Derived)
	}
	if !slices.Equal(m.ms.vars, []string{"alice", "bob"}) || !slices.Equal(m.unlock, []string{"Gate"}) || m.never {
		t.Errorf("map %+v %+v", m.ms, m)
	}
	if want := "derived map: the app's map screen, its code reading 2 variable(s), open once 1 passage(s) its code waits for has been played"; !slices.Contains(st.Derived, want) {
		t.Errorf("derived %q", st.Derived)
	}
	for _, c := range []struct {
		vars   story.Vars
		visits story.Visits
		avail  bool
		places []string
	}{
		{story.Vars{"alice": "garden"}, story.Visits{"Start": 1}, false, nil},
		{story.Vars{"alice": "garden"}, story.Visits{"Gate": 1}, true, []string{"alice=garden"}},
		{story.Vars{"alice": "pond", "bob": "pond"}, story.Visits{"Gate": 1}, true, []string{"alice=pond", "bob=pond"}},
		{story.Vars{"alice": "pond", "bob": "nowhere"}, story.Visits{"Gate": 1}, true, []string{"alice=pond"}},
		{story.Vars{"alice": "nowhere", "bob": "nowhere"}, story.Visits{"Gate": 1}, false, nil}, // no picture set
	} {
		avail, places := m.look(c.vars, c.visits)
		if avail != c.avail || !slices.Equal(places, c.places) {
			t.Errorf("%v: %v %q", c.vars, avail, places)
		}
	}
	if m.key(story.Vars{"alice": "pond"}) == m.key(story.Vars{"alice": "garden"}) {
		t.Error("one key for two places")
	}
	if _, m := planMap(t, planApp{}); m == nil || len(m.unlock) != 0 || m.never {
		t.Errorf("open from the start: %+v", m)
	}
	if _, m := planMap(t, planApp{until: "Elsewhere"}); m == nil || !m.never {
		t.Errorf("a constant no passage has: %+v", m)
	} else if avail, _ := m.look(story.Vars{"alice": "garden"}, story.Visits{"Elsewhere": 1}); avail {
		t.Error("never open, yet open")
	}
	for name, g := range map[string]planApp{
		"a button only ever hidden": {until: "Gate", neverOn: true},
		"a button gone":             {gone: true},
		"no variable read":          {noReads: true},
	} {
		if st, m := planMap(t, g); m != nil || slices.ContainsFunc(st.Derived, func(d string) bool { return strings.HasPrefix(d, "derived map") }) {
			t.Errorf("%s: a map %+v", name, m)
		}
	}
}

// TestMapRender: the map drawn as the app shows it: its base fit to the
// screen, each marker over it by the story's variables, a marker in the
// story's language its own; a place with no picture shows none.
func TestMapRender(t *testing.T) {
	pixel := func(m *storyMap, vars story.Vars, x, y int) color.NRGBA {
		t.Helper()
		b, mime, err := m.render(vars)
		if err != nil || mime != "image/png" || len(b) > maxPicture {
			t.Fatalf("render %v %q %d", err, mime, len(b))
		}
		img, err := png.Decode(bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		if w := img.Bounds().Dx(); w != mapWidth {
			t.Errorf("%d pixels across", w)
		}
		return color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
	}
	_, m := planMap(t, planApp{until: "Gate"})
	grass, red, blue := color.NRGBA{0, 128, 0, 255}, color.NRGBA{255, 0, 0, 255}, color.NRGBA{0, 0, 255, 255}
	// The phone is 1080 by 2155 pixels: a picture pixel of 41 by 82 is
	// about 26 by 26.
	for _, c := range []struct {
		vars story.Vars
		x, y int
		want color.NRGBA
	}{
		{story.Vars{"alice": "garden"}, 100, 100, red},
		{story.Vars{"alice": "garden"}, 1000, 2100, grass},
		{story.Vars{"alice": "pond", "bob": "pond"}, 1000, 2100, red},
		{story.Vars{"alice": "pond", "bob": "pond"}, 100, 2100, blue},
		{story.Vars{"alice": "pond", "bob": "nowhere"}, 100, 2100, grass},
		{story.Vars{"alice": "pond", "bob": "nowhere"}, 100, 100, grass},
	} {
		if got := pixel(m, c.vars, c.x, c.y); got != c.want {
			t.Errorf("%v at (%d, %d): %v, want %v", c.vars, c.x, c.y, got, c.want)
		}
	}
	_, de := planMap(t, planApp{until: "Gate", language: "de"})
	if got := pixel(de, story.Vars{"alice": "pond"}, 1000, 2100); got != (color.NRGBA{255, 255, 0, 255}) {
		t.Errorf("the German marker %v", got)
	}
}

// TestScreenCodeOnce pins that an app's screens are read with its code,
// asked for first by either or both at once, each as readScreenCode and
// readAppCode read them alone, and that its dex files are dropped as soon
// as either is: an app none of whose stories has a map that mapFor reads
// gets no screens, and keeps no dex files once its code is read.
func TestScreenCodeOnce(t *testing.T) {
	dex := [][]byte{planDex(planApp{})}
	wantCode, wantScreens := readAppCode(dex), readScreenCode(dex)
	if wantScreens == nil || len(wantScreens.openers) == 0 {
		t.Fatal("the plan app has no buttons that open a screen")
	}
	openers := func(s *screenCode) []screen.Opener {
		var out []screen.Opener
		for _, o := range s.openers {
			out = append(out, o.Opener)
		}
		return out
	}
	sameCode := func(name string, got *appCode) {
		t.Helper()
		if !reflect.DeepEqual(got.consts, wantCode.consts) || !reflect.DeepEqual(got.macros, wantCode.macros) {
			t.Errorf("%s: its code differs from readAppCode's", name)
		}
	}
	check := func(name string, p *pkgApp) {
		t.Helper()
		if p.dex != nil {
			t.Errorf("%s: its dex files kept once one was read", name)
		}
		sameCode(name, p.get())
		if got := p.screenCode(); got == nil || !reflect.DeepEqual(openers(got), openers(wantScreens)) {
			t.Errorf("%s: its screens differ from readScreenCode's", name)
		}
	}

	p := &pkgApp{dex: dex}
	p.get()
	check("code first", p)

	p = &pkgApp{dex: dex}
	p.screenCode()
	check("screens first", p)

	p = &pkgApp{dex: dex}
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			if i%2 == 0 {
				p.get()
			} else {
				p.screenCode()
			}
		})
	}
	wg.Wait()
	check("at once", p)

	// Code read on demand (readDex), as scanPackage gives it: read once,
	// screens and all, and the reader dropped.
	for _, first := range []string{"code", "screens"} {
		reads := 0
		p = &pkgApp{readDex: func() [][]byte { reads++; return dex }}
		if first == "code" {
			p.get()
		} else {
			p.screenCode()
		}
		check("on demand, "+first+" first", p)
		if reads != 1 || p.readDex != nil {
			t.Errorf("on demand, %s first: read its code %d times, reader kept %v", first, reads, p.readDex != nil)
		}
	}

	p = &pkgApp{readDex: func() [][]byte { return dex }, noScreens: true}
	sameCode("on demand, no screens", p.get())
	if p.screens != nil || p.screenCode() != nil || p.readDex != nil {
		t.Error("an app read on demand with no story mapFor reads read its screens, or kept its reader")
	}

	p = &pkgApp{dex: dex, noScreens: true}
	sameCode("no screens", p.get())
	if p.dex != nil || p.screens != nil || p.screenCode() != nil || p.mapScreen() != nil {
		t.Error("an app with no story mapFor reads read its screens, or kept its dex files")
	}

	if (*pkgApp)(nil).screenCode() != nil || (*pkgApp)(nil).mapScreen() != nil {
		t.Error("a nil app has screens")
	}
	if (&pkgApp{}).screenCode() != nil {
		t.Error("an app without code has screens")
	}
}

// TestScreensScanned pins which packages' apps read their screens: one
// with a Twee story does, as mapFor reads its map; a waypoints game's
// doesn't, and its read story, whose speakers' pictures are opened from
// the app's files, keeps neither the app nor its dex files.
func TestScreensScanned(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{"garden.apk": planPackage(t, planApp{}), "g.apk": facesApp(t)})
	vs, _ := scanPackage(filepath.Join(root, "garden.apk"), "garden")
	if len(vs) == 0 || vs[0].app == nil || vs[0].app.noScreens || (vs[0].app.dex == nil && vs[0].app.readDex == nil) {
		t.Fatalf("the Twee game's app reads no screens, or has no code: %d variant(s)", len(vs))
	}
	if st, m := planMap(t, planApp{}); st == nil || m == nil {
		t.Error("the Twee game has no map")
	}

	vs, _ = scanPackage(filepath.Join(root, "g.apk"), "faces")
	if len(vs) == 0 || vs[0].app == nil || !vs[0].app.noScreens {
		t.Fatalf("the waypoints game's app reads screens: %d variant(s)", len(vs))
	}
	freed := make(chan bool, 1)
	runtime.AddCleanup(vs[0].app, func(c chan bool) { c <- true }, freed)
	var sts []*story.Story
	for _, v := range vs {
		st, err := readVariant(v)
		if err != nil {
			t.Fatal(err)
		}
		if v.app.dex != nil || v.app.readDex != nil {
			t.Error("the waypoints game's dex files kept once its code was read")
		}
		sts = append(sts, st)
	}
	if sts[0].Voices == nil || sts[0].Voices.Open == nil {
		t.Fatal("the waypoints game has no speakers' pictures")
	}
	vs = nil
	for range 20 {
		runtime.GC()
		select {
		case <-freed:
			if b, err := sts[0].Voices.Open(sts[0].Voices.Call); err != nil || string(b) != facePNG {
				t.Errorf("the call's picture %q %v", b, err)
			}
			return
		case <-time.After(10 * time.Millisecond):
		}
	}
	t.Error("the read story keeps the waypoints game's app")
}

// TestMapCached: a translated story's map, from the story cache, is the
// one read: its strings are the translation's, kept there, so that
// loading it needn't apply all of the fix file's fixes again.
func TestMapCached(t *testing.T) {
	apk := planPackage(t, planApp{until: "Gate"})
	r, err := zip.NewReader(strings.NewReader(apk), int64(len(apk)))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{"assets/strings_en.xml": `<resources><string name="story_bob_is_busy">Bob is busy</string></resources>`}
	for _, f := range r.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(rc)
		rc.Close()
		files[f.Name] = string(b)
	}
	dir := filepath.Join(t.TempDir(), "garden")
	writeFiles(t, dir, map[string]string{"garden.apk": zipOf(t, files)})
	pkg := filepath.Join(dir, "garden.apk")
	putFix(t, pkg, "de", "translation", fixLine("S:story_bob_is_busy", "Bob is busy", "Bob hat zu tun"))
	vs, _ := packageVariants(pkg)
	key, path := packageKey(vs, cacheRevisions{}), filepath.Join(t.TempDir(), "x.cache")
	reads := readVariants(vs)
	if err := saveReads(path, key, reads); err != nil {
		t.Fatal(err)
	}
	vs, _ = packageVariants(pkg) // as the next start has them
	got := cachedReads(path, key, vs)
	if len(got) != 2 {
		t.Fatalf("%d stories from the cache, want 2", len(got))
	}
	for i, v := range vs {
		was, _ := reads[i].st.Map.(*storyMap)
		m, _ := got[i].st.Map.(*storyMap)
		if was == nil || m == nil {
			t.Fatalf("%s: map read %v, cached %v", v.id, was, m)
		}
		if len(was.strings) == 0 || !maps.Equal(m.strings, was.strings) || !slices.Equal(m.unlock, was.unlock) || m.lang != was.lang {
			t.Errorf("%s: read %+v, cached %+v", v.id, was, m)
		}
		if v.fix != nil && (v.fix.files != nil || !slices.Contains(slices.Collect(maps.Values(m.strings)), "Bob hat zu tun")) {
			t.Errorf("%s: its fixes applied again, or not in its map: %q", v.id, m.strings)
		}
		vars, visits := story.Vars{"alice": "pond"}, story.Visits{"Gate": 1}
		if ok, places := m.look(vars, visits); !ok || !slices.Equal(places, []string{"alice=pond"}) {
			t.Errorf("%s: %v %q", v.id, ok, places)
		}
	}
}
