package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/objc"
	"github.com/robdevops/storyengine/internal/objc/objctest"
	"github.com/robdevops/storyengine/story"
)

// headerForm is how an app of headerObjC's is unlike the plain one.
type headerForm struct {
	kept     bool // a level out of its range changes nothing, not shown as the nearest
	noFlag   bool // no entry changes the flag
	noTitle  bool // the flag has no title
	uneven   bool // the number isn't the level times one number plus another
	oneClear bool // every type but the one that sets the flag clears it
}

// headerObjC is an app with a header: its number is the save's "beat",
// from 0 to 10, times 5 plus 50, or 7 once "gone" is 1; its flag goes up
// with entries of one type and down with those of another, each told by
// a notification.
func headerObjC(form headerForm) *objctest.File {
	var f objctest.File
	const garden = "Garden"
	for i, name := range []string{"beatTitle", "beatLabel", "shieldTitle", "shieldLabel"} {
		f.Method(garden, name, "@16@0:8").Op(0xf9400400 + uint32(i)<<10).Ret() // ldr x0, [x0, #8 + 8*i]
	}
	f.Method(garden, "word:", "@24@0:8@16").Move(0, 2).Ret()
	// show gives label, of the garden in register 19, the text of id.
	show := func(c *objctest.Code, label, id string) {
		c.Move(0, 19).Send(label).Move(20, 0).Move(0, 19).Str(2, id).Send("word:").Send("uppercaseString").
			Move(2, 0).Move(0, 20).Send("setText:")
	}

	load := f.Method(garden, "viewDidLoad", "v16@0:8").Move(19, 0)
	show(load, "beatTitle", "hdr_beat")
	if !form.noTitle {
		show(load, "shieldTitle", "hdr_shield")
	}
	for _, o := range [][2]string{{"up:", "shield goes up"}, {"down:", "shield goes down"}} {
		load.Move(0, 19).Send("center").Move(2, 19).Sel(3, o[0]).Str(4, o[1]).Num(5, 0).Send("addObserver:selector:name:object:")
	}
	load.Num(2, 0).Move(0, 19).Send("down:").Num(2, 0).Move(0, 19).Send("showBeat:").Ret()

	for name, id := range map[string]string{"up:": "hdr_up", "down:": "hdr_down"} {
		c := f.Method(garden, name, "v24@0:8@16").Move(19, 0)
		show(c, "shieldLabel", id)
		c.Ret()
	}

	save := f.Method(garden, "save:", "v24@0:8@16").Move(19, 0).Move(0, 2).Str(2, "story").Send("objectForKeyedSubscript:").Move(20, 0).
		Str(2, "beat").Send("objectForKeyedSubscript:").Send("integerValue").Num(9, 10)
	if form.kept {
		save.Op(0xeb09001f, 0x54000008|5<<5). // cmp x0, x9; b.hi past the next message
							Move(2, 0).Move(0, 19).Send("showBeat:")
	} else {
		save.Op(0xf100001f, 0x9a80b3e0, 0xeb09001f, 0x9a80c120). // the nearest from 0 to x9
										Move(2, 0).Move(0, 19).Send("showBeat:")
	}
	save.Move(0, 20).Str(2, "gone").Send("objectForKeyedSubscript:").Send("integerValue").
		Zero(0, 5).Op(0x92800022).Move(0, 19).Send("showBeat:").Ret() // mov x2, #-2

	madd := uint32(0x9b092848) // madd x8, x2, x9, x10
	if form.uneven {
		madd = 0x9b022848 // madd x8, x2, x2, x10
	}
	f.Method(garden, "showBeat:", "v24@0:8q16").Move(19, 0).Num(9, 5).Num(10, 50).Op(madd).
		Num(9, 7).Op(0xf100005f, 0x9a88b128). // x8 = 7 if x2 < 0
		Op(0xf90003e8).                       // str x8, [sp]
		Send("beatLabel").Move(20, 0).Str(2, "%ld").Send("stringWithFormat:").Move(2, 0).Move(0, 20).Send("setText:").Ret()

	types := []string{"text", "shieldup", "shielddown", "choice"}
	kind := f.Method("Entry", "kindOf:", "q24@0:8@16").Move(19, 2)
	kind = kind.Op(0xaa1f03e0) // mov x0, xzr
	for i, n := range types {
		kind.Move(0, 19).Str(2, n).Send("isEqualToString:").Zero(0, 3).Num(0, uint32(i+1)).Ret()
	}
	kind.Num(0, 0).Ret()
	f.Method("Entry", "kind", "q16@0:8").Move(19, 0).Send("name").Move(2, 0).Move(0, 19).Send("kindOf:").Ret()

	play := f.Method(garden, "play:", "v24@0:8@16").Move(19, 0).Move(0, 2).Send("kind").Move(20, 0)
	post := func(kind, cond uint32, name string) { // unless cond holds of the kind given and kind
		play.Op(0xf100001f|kind<<10|20<<5, 0x54000000|6<<5|cond).
			Move(0, 19).Str(2, name).Num(3, 0).Send("postNotificationName:object:")
	}
	const eq, ne = 0, 1
	switch {
	case form.oneClear:
		post(2, eq, "shield goes down")
		post(2, ne, "shield goes up")
	case !form.noFlag:
		post(2, ne, "shield goes up")
		post(3, ne, "shield goes down")
	}
	play.Ret()
	return &f
}

// TestObjCStatus: the header of an iPhone app is found by running its
// code, whether a level out of its range shows as the nearest or changes
// nothing; one of another shape isn't, with why.
func TestObjCStatus(t *testing.T) {
	want := story.StatusRule{NumberTitle: "hdr_beat", Var: "beat", Dead: "gone", Lo: 0, Hi: 10, DeadLevel: -1, Below: 7, Mul: 5, Add: 50,
		FlagTitle: "hdr_shield", On: "hdr_up", Off: "hdr_down", Set: []string{"shieldup"}, Clear: []string{"shielddown"}}
	for _, c := range []struct {
		name string
		form headerForm
		why  string // part of it; "" if the header is found
	}{
		{"nearest", headerForm{}, ""},
		{"kept", headerForm{kept: true}, ""},
		{"no flag", headerForm{noFlag: true}, "no entry type turns the flag on"},
		{"no title", headerForm{noTitle: true}, "no header's titles"},
		{"uneven", headerForm{uneven: true}, "no level"},
		{"every type clears", headerForm{oneClear: true}, "no entry type turns the flag on"},
	} {
		f, err := objc.Read(headerObjC(c.form).Bytes())
		if err != nil {
			t.Fatal(err)
		}
		got := objcStatus(f)
		switch {
		case c.why != "":
			if got.rule != nil || !strings.Contains(got.why, c.why) {
				t.Errorf("%s: %+v, %q", c.name, got.rule, got.why)
			}
		case got.rule == nil:
			t.Errorf("%s: none, as %s", c.name, got.why)
		default:
			r := *got.rule
			if !slices.Equal(r.Set, want.Set) || !slices.Equal(r.Clear, want.Clear) {
				t.Errorf("%s: set %q, clear %q", c.name, r.Set, r.Clear)
			}
			r.Set, r.Clear = nil, nil
			w := want
			w.Set, w.Clear = nil, nil
			if !sameRule(r, w) {
				t.Errorf("%s: %+v, want %+v", c.name, r, w)
			}
		}
	}
	f, err := objc.Read(lightObjC().Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if got := objcStatus(f); got.rule != nil || got.why == "" {
		t.Errorf("an app with no header: %+v, %q", got.rule, got.why)
	}
}

func sameRule(a, b story.StatusRule) bool {
	return a.NumberTitle == b.NumberTitle && a.Var == b.Var && a.Dead == b.Dead && a.Lo == b.Lo && a.Hi == b.Hi && a.DeadLevel == b.DeadLevel &&
		a.Below == b.Below && a.Mul == b.Mul && a.Add == b.Add && a.FlagTitle == b.FlagTitle && a.On == b.On && a.Off == b.Off
}

// TestDeriveStatusIPA: a waypoints game's iPhone package whose code
// shows a header gets StoryStatus as an Android one does; without it,
// none, with why.
func TestDeriveStatusIPA(t *testing.T) {
	root := t.TempDir()
	app := func(code []byte) string {
		return ipaOf(t, "org.example.garden", map[string]string{
			"Picnic": string(code), "lle.js": "engine.visited(); /* gone */",
			"waypoints_en.json": `{"Start": [{"type": "void", "js": "story.beat = 0;"}, {"type": "text", "js": "\"Hi, Bob.\";"}, {"type": "shieldup"}, {"type": "choice", "js": "\"next\""}],
"Bye": [{"type": "shielddown"}, {"type": "text", "js": "\"Bye.\";"}, {"type": "game_over", "js": ""}]}`,
			"categories_en.json": `[{"identifier": "next", "actions": [{"identifier": "Bye", "title": "Go", "short": "Go", "full": "Go", "destructive": false},
{"identifier": "Bye", "title": "Leave", "short": "Leave", "full": "Leave", "destructive": false}]}]`,
			"strings_en.json": `{"hdr_beat": "Beat", "hdr_shield": "Shield", "hdr_up": "up", "hdr_down": "down"}`,
		})
	}
	secret := headerObjC(headerForm{})
	secret.Encrypted = true
	writeFiles(t, filepath.Join(root, "full"), map[string]string{"g.ipa": app(headerObjC(headerForm{}).Bytes())})
	writeFiles(t, filepath.Join(root, "none"), map[string]string{"g.ipa": app(lightObjC().Bytes())})
	writeFiles(t, filepath.Join(root, "locked"), map[string]string{"g.ipa": app(secret.Bytes())})
	st := readOnly(t, filepath.Join(root, "full"))
	if st.Status == nil {
		t.Fatalf("no StoryStatus: %q %q", st.Notes, st.Derived)
	}
	for _, c := range []struct {
		v    story.Vars
		want string
	}{
		{story.Vars{}, "BEAT 50 · SHIELD DOWN"},
		{story.Vars{"beat": 3.0, "__flag": 1.0}, "BEAT 65 · SHIELD UP"},
		{story.Vars{"beat": 3.0, "gone": 1.0}, "BEAT 7 · SHIELD DOWN"},
	} {
		r, err := st.Render(st.Status, c.v, story.Visits{})
		if err != nil || strings.Join(r.Lines, " ") != c.want {
			t.Errorf("%v: %q %v", c.v, r.Lines, err)
		}
	}
	if !strings.Contains(st.Passages["Start"].Body, "<<set $__flag to 1>>") || !strings.Contains(st.Passages["Bye"].Body, "<<set $__flag to 0>>") {
		t.Errorf("Start:\n%s\nBye:\n%s", st.Passages["Start"].Body, st.Passages["Bye"].Body)
	}
	p := namePrint
	old := lostRules
	defer func() { lostRules = old }()
	rule := story.StatusRule{NumberTitle: p("hdr_beat"), Var: p("beat"), Dead: p("gone"), Hi: 10, DeadLevel: -1, Below: 7, Mul: 5, Add: 50,
		FlagTitle: p("hdr_shield"), On: p("hdr_up"), Off: p("hdr_down"), Set: []string{p("shieldup")}, Clear: []string{p("shielddown")}}
	lostRules = []lostRule{{App: p("org.example.garden"), Status: &rule}}
	lost := readOnly(t, filepath.Join(root, "locked"))
	if lost.Status == nil || lost.Status.Body != st.Status.Body || lost.Passages["Start"].Body != st.Passages["Start"].Body {
		t.Errorf("with the kept rule: %+v, want %+v", lost.Status, st.Status)
	}
	other := rule
	other.On = p("hdr_none") // no text of this story's
	lostRules[0].Status = &other
	for form, why := range map[string]string{"none": "reads no level", "locked": "derived StoryStatus: not made"} {
		st := readOnly(t, filepath.Join(root, form))
		if st.Status != nil || !slices.ContainsFunc(st.Derived, func(d string) bool { return strings.Contains(d, why) }) {
			t.Errorf("%s: %q", form, st.Derived)
		}
	}
}
