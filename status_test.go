package main

import (
	"cmp"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/storyengine/internal/arsc/arsctest"
	"github.com/robdevops/storyengine/internal/axml/axmltest"
	"github.com/robdevops/storyengine/internal/dex/dextest"
	"github.com/robdevops/storyengine/story"
)

// TestStoryStatus: a story's StoryStatus is posted, in brackets, before a
// question when it has changed since it was last posted, and before the
// end.
func TestStoryStatus(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "status", `:: StoryInit
<<set $beat to 1>>

:: StoryStatus
BEAT <<print $beat>>

:: Start
Hello.
<<choice [[Stay|Stay]]>>
<<choice [[Up|Up]]>>

:: Stay
Still around.
<<choice [[Up|Up]]>>
<<choice [[Stay|Stay]]>>

:: Up
<<set $beat to 2>>Faster.
[[Last]]

:: Last
Bye.
`)
	r.restart(nil)
	r.story("status", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) != 2 || p[0] != "_[BEAT 1]_" || !strings.HasPrefix(p[1], "Hello.") {
		t.Fatalf("the first question %q", p)
	}
	r.ops()
	r.pick("1", aliceDM, alice)
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) != 1 || !strings.HasPrefix(p[0], "Still around.") {
		t.Fatalf("unchanged %q", p)
	}
	r.pick("1", aliceDM, alice)
	r.clock.advance(time.Minute)
	p := r.posts()
	if len(p) < 3 || p[0] != "Faster." || p[1] != "Bye." || p[2] != "_[BEAT 2]_" {
		t.Fatalf("changed %q", p)
	}
}

// timed plays story src in Alice's DM for a minute: its posts, and when
// each came.
func timed(t *testing.T, src string) ([]string, []time.Duration) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "timed", src)
	r.restart(nil)
	r.story("timed", aliceDM, alice, false)
	var got []string
	var at []time.Duration
	start := r.clock.Now()
	for range 600 {
		r.clock.advance(100 * time.Millisecond)
		for _, p := range r.posts() {
			got = append(got, p)
			at = append(at, r.clock.Now().Sub(start))
		}
	}
	return got, at
}

// TestCountdownPlay: a countdown's seconds are posted a second apart,
// with no busy line, and the delay after it runs meanwhile: Go. comes
// after 0 as long after as after a delay of 2s alone.
func TestCountdownPlay(t *testing.T) {
	got, at := timed(t, ":: Start\nReady.\n<<countdown 3000>>\n[[delay 5s]]\nGo.\n")
	if len(got) < 6 || !slices.Equal(got[:6], []string{"Ready.", "3", "2", "1", "0", "Go."}) {
		t.Fatalf("posts %q", got)
	}
	for i := 2; i < 5; i++ {
		if d := at[i] - at[i-1]; d != time.Second {
			t.Errorf("%q came %v after %q", got[i], d, got[i-1])
		}
	}
	// a delay starts once the line before it is read: here, "0" both times
	plain, pat := timed(t, ":: Start\n0\n[[delay 2s]]\nGo.\n")
	if len(plain) < 2 || plain[1] != "Go." || at[5]-at[4] != pat[1]-pat[0] {
		t.Errorf("Go. came %v after 0, %v after a delay of 2s alone", at[5]-at[4], pat[1]-pat[0])
	}
}

// headerDex is a waypoints game's code with the header's shapes: it reads
// $beat, clamped to 0..10, and $gone, which makes the level -2, from its
// save; it shows the level as 7 below 0, else times 5 plus 50; it shows
// two titles in capitals, and a flag, by a method passed a boolean
// field, one of two strings; it numbers the entry types by a switch on
// their names' hashes; and one entry type sets the flag in a switch on
// the type, the others of its case clear it.
func headerDex(withFlag bool) []byte {
	var f dextest.File
	const hdr = "Lgarden/Header;"
	str := "Ljava/lang/String;"
	obj := "Lorg/json/JSONObject;"
	get := f.MethodSig(obj, "get", "Ljava/lang/Object;", str)
	getInt := f.MethodSig(obj, "getInt", "I", str)
	level := f.Field(hdr, "level", "I")
	shield := f.Field(hdr, "shield", "Z")
	find := f.MethodSig(hdr, "findViewById", "Landroid/view/View;", "I")
	setText := f.MethodSig("Landroid/widget/TextView;", "setText", "V", "Ljava/lang/CharSequence;")
	upper := f.MethodSig(str, "toUpperCase", str)
	word := f.MethodSig(hdr, "word", str, str)
	format := f.MethodSig(str, "format", str, str, "[Ljava/lang/Object;")
	show := f.MethodSig(hdr, "showShield", "V", "Z")

	// read(JSONObject save): this is v8, save v9.
	f.CodeOf(f.MethodSig(hdr, "read", "V", obj), 10, 2, dextest.Join(
		dextest.ConstString(0, f.Str("story")), dextest.Invoke(get, 9, 0), dextest.MoveResult(0),
		dextest.ConstString(1, f.Str("beat")), dextest.Invoke(getInt, 0, 1), dextest.MoveResultValue(1),
		dextest.Op2(0x3b, 1, 3), // if-gez v1: past the next
		dextest.Const4(1, 0),
		dextest.Const16(2, 10),
		dextest.If2(0x37, 1, 2, 3), // if-le v1, v2: past the next
		[]uint16{0x01 | 0x21<<8},   // move v1, v2
		dextest.FieldOp(0x59, 1, 8, level),
		dextest.Const4(4, 1),
		dextest.ConstString(3, f.Str("gone")), dextest.Invoke(getInt, 0, 3), dextest.MoveResultValue(3),
		dextest.If2(0x33, 3, 4, 4), // if-ne v3, v4: past the next two
		dextest.Const4(5, -2),
		dextest.FieldOp(0x59, 5, 8, level),
		dextest.ReturnVoid())...)

	// label(int n): this is v8, n v9.
	f.CodeOf(f.MethodSig(hdr, "label", "V", "I"), 10, 2, dextest.Join(
		dextest.Const(0, 0x7f0a0001), dextest.Invoke(find, 8, 0), dextest.MoveResult(0),
		dextest.Op2(0x3b, 9, 4), // if-gez v9: past the next two
		dextest.Const16(1, 7),
		dextest.Goto(3),
		dextest.Lit8(0xda, 1, 9, 5),  // mul-int/lit8 v1, v9, 5
		dextest.Lit8(0xd8, 1, 1, 50), // add-int/lit8 v1, v1, 50
		dextest.ConstString(2, f.Str("%d")), dextest.InvokeStatic(format, 2, 1), dextest.MoveResult(2),
		dextest.Invoke(setText, 0, 2),
		dextest.ReturnVoid())...)

	// header(): this is v8.
	title := func(view int32, key string) []uint16 {
		return dextest.Join(
			dextest.Const(0, view), dextest.Invoke(find, 8, 0), dextest.MoveResult(0),
			dextest.ConstString(1, f.Str(key)), dextest.Invoke(word, 8, 1), dextest.MoveResult(1),
			dextest.Invoke(upper, 1), dextest.MoveResult(1),
			dextest.Invoke(setText, 0, 1))
	}
	header := dextest.Join(title(0x7f0a0002, "hdr_beat"), title(0x7f0a0003, "hdr_shield"))
	if withFlag {
		header = dextest.Join(header, dextest.FieldOp(0x55, 2, 8, shield), dextest.Invoke(show, 8, 2))
	}
	f.CodeOf(f.MethodSig(hdr, "header", "V"), 9, 1, dextest.Join(header, dextest.ReturnVoid())...)

	// showShield(boolean on): this is v8, on v9.
	f.CodeOf(show, 10, 2, dextest.Join(
		dextest.Const(0, 0x7f0a0004), dextest.Invoke(find, 8, 0), dextest.MoveResult(0),
		dextest.IfEqz(9, 4),
		dextest.ConstString(1, f.Str("hdr_up")),
		dextest.Goto(2),
		dextest.ConstString(1, f.Str("hdr_down")),
		dextest.Invoke(upper, 1), dextest.MoveResult(1),
		dextest.Invoke(setText, 0, 1),
		dextest.ReturnVoid())...)

	// static typeOf(String name): name is v2; a switch on its hash, then
	// equals, as Java compiles a switch on strings.
	hash := f.MethodSig(str, "hashCode", "I")
	equals := f.MethodSig(str, "equals", "Z", "Ljava/lang/Object;")
	names := []string{"text", "shieldup", "shielddown", "choice"}
	var keys []int32
	for _, n := range names {
		h := int32(0)
		for _, c := range []byte(n) {
			h = 31*h + int32(c)
		}
		keys = append(keys, h)
	}
	order := []int{0, 1, 2, 3}
	slices.SortFunc(order, func(a, b int) int { return cmp.Compare(keys[a], keys[b]) })
	head := dextest.Join(dextest.Invoke(hash, 2), dextest.MoveResultValue(0))
	sw := len(head)
	notFound := dextest.Join(dextest.Const4(0, -1), dextest.Op(0x0f, 0))
	var cases [][]uint16
	for i, n := range names {
		c := dextest.Join(dextest.ConstString(1, f.Str(n)), dextest.Invoke(equals, 2, 1), dextest.MoveResultValue(1))
		c = dextest.Join(c, dextest.IfEqz(1, 0), dextest.Const4(0, int8(i+1)), dextest.Op(0x0f, 0))
		cases = append(cases, c)
	}
	at := sw + 3 + len(notFound)
	var body []uint16
	where := make([]int32, len(names))
	for i, c := range cases {
		where[i] = int32(at - sw)
		c[len(c)-3] = uint16(int16(sw + 3 - (at + len(c) - 4))) // if-eqz: back to not found
		body, at = append(body, c...), at+len(c)
	}
	var sk, st []int32
	for _, i := range order {
		sk, st = append(sk, keys[i]), append(st, where[i])
	}
	types := dextest.Join(head, dextest.Switch(true, 0, int32(at-sw)), notFound, body, dextest.SwitchPayload(true, sk, st))
	f.CodeOf(f.MethodSig(hdr, "typeOf", "I", str), 3, 1, types...)

	// play(Entry e): this is v8, e v9; types 2 and 3 share a case, which
	// sets the flag for 2 and clears it for 3.
	getType := f.MethodSig("Lgarden/Entry;", "getType", "I")
	play := dextest.Join(dextest.Invoke(getType, 9), dextest.MoveResultValue(0))
	psw := len(play)
	caseAt := psw + 3 + 1
	shared := dextest.Join(
		dextest.Invoke(getType, 9), dextest.MoveResultValue(1),
		dextest.Const4(2, 2),
		dextest.If2(0x33, 1, 2, 4), // if-ne v1, v2: to clear
		dextest.Const4(3, 1),
		dextest.FieldOp(0x5c, 3, 8, shield),
		dextest.ReturnVoid(),
		dextest.Const4(3, 0),
		dextest.FieldOp(0x5c, 3, 8, shield),
		dextest.ReturnVoid())
	play = dextest.Join(play, dextest.Switch(false, 0, int32(caseAt+len(shared)-psw)), dextest.ReturnVoid(), shared,
		dextest.SwitchPayload(false, []int32{2}, []int32{int32(caseAt - psw), int32(caseAt - psw)}))
	f.CodeOf(f.MethodSig(hdr, "play", "V", "Lgarden/Entry;"), 10, 2, play...)
	return f.Bytes()
}

// headerLayout is the app's layout, with views 0x7f0a0001 to 4 but those
// missing.
func headerLayout(missing ...uint32) []byte {
	var es []axmltest.Element
	for id := uint32(0x7f0a0001); id <= 0x7f0a0004; id++ {
		if !slices.Contains(missing, id) {
			es = append(es, axmltest.Element{Name: "TextView", Attrs: []axmltest.Attr{{Res: 0x010100d0, Type: 1, Data: id}}})
		}
	}
	return axmltest.Tree(es...)
}

// headerApp is a waypoints game's package, its code, layout and name,
// and the story's own title if one is given.
func headerApp(t *testing.T, dex, layout []byte, title ...string) string {
	manifest := axmltest.Tree(axmltest.Element{Name: "manifest"},
		axmltest.Element{Name: "application", Attrs: []axmltest.Attr{{Res: 0x01010001, Type: 1, Data: 0x7f080001}}})
	table := arsctest.Table(
		arsctest.Entry{ID: 0x7f080001, Type: "string", Path: "ALICE AND BOB"},
		arsctest.Entry{ID: 0x7f080001, Type: "string", Path: "LE JARDIN", Lang: "fr"})
	w := `{"Start": [{"type": "text", "js": "\"Hi, Bob.\";"}, {"type": "shieldup"}, {"type": "choice", "js": "\"next\""}],
"Bye": [{"type": "shielddown"}, {"type": "text", "js": "\"Bye.\";"}, {"type": "game_over", "js": ""}]}`
	c := `[{"identifier": "next", "actions": [{"identifier": "Bye", "title": "Go", "short": "Go", "full": "Go", "destructive": false},
{"identifier": "Bye", "title": "Leave", "short": "Leave", "full": "Leave", "destructive": false}]}]`
	for _, s := range title { // the story's own title, a StoryTitle waypoint
		w = strings.Replace(w, `{"Start"`, `{"StoryTitle": [{"type": "text", "js": "\"`+s+`\";"}], "Start"`, 1)
	}
	files := map[string]string{"classes.dex": string(dex), "res/layout/header.xml": string(layout), "AndroidManifest.xml": string(manifest),
		"resources.arsc": string(table), "assets/engine.js": "engine.visited();"}
	for _, l := range []string{"en", "fr"} {
		files["assets/waypoints_"+l+".json"] = w
		files["assets/categories_"+l+".json"] = c
		files["assets/strings_"+l+".json"] = `{"hdr_beat": "Beat", "hdr_shield": "Shield", "hdr_up": "up", "hdr_down": "down"}`
	}
	return zipOf(t, files)
}

// TestDeriveStatus: a waypoints game whose code has the header's shapes,
// and whose layouts have its views, gets StoryStatus, and its title from
// the app's name, in its language, unless the story has its own;
// without the views, or without the flag's code, none.
func TestDeriveStatus(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, filepath.Join(root, "full"), map[string]string{"g.apk": headerApp(t, headerDex(true), headerLayout())})
	writeFiles(t, filepath.Join(root, "noview"), map[string]string{"g.apk": headerApp(t, headerDex(true), headerLayout(0x7f0a0004))})
	writeFiles(t, filepath.Join(root, "noflag"), map[string]string{"g.apk": headerApp(t, headerDex(false), headerLayout())})
	writeFiles(t, filepath.Join(root, "titled"), map[string]string{"g.apk": headerApp(t, headerDex(true), headerLayout(), "Bob's Garden")})
	read := func(form string) map[string]*story.Story {
		vs, _ := scanFolder(filepath.Join(root, form))
		out := map[string]*story.Story{}
		for _, v := range vs {
			st, err := readVariant(v)
			if err != nil {
				t.Fatalf("%s %s: %v", form, v.id, err)
			}
			out[v.id] = st
		}
		return out
	}
	full := read("full")
	en, fr := full["full_en"], full["full_fr"]
	if en == nil || fr == nil {
		t.Fatalf("variants %v", slices.Collect(maps.Keys(full)))
	}
	if en.Title != "Alice and Bob" || fr.Title != "Le Jardin" {
		t.Errorf("titles %q %q", en.Title, fr.Title)
	}
	if en.Status == nil {
		t.Fatalf("no StoryStatus: %q %q", en.Notes, en.Derived)
	}
	title := func(d string) bool { return strings.HasPrefix(d, "derived title:") }
	if !slices.ContainsFunc(en.Derived, title) {
		t.Errorf("no title derived: %q", en.Derived)
	}
	if st := read("titled")["titled_en"]; st == nil || st.Title != "Bob's Garden" || slices.ContainsFunc(st.Derived, title) { // its own title wins
		t.Errorf("titled: %+v", st)
	}
	for _, c := range []struct {
		v    story.Vars
		want string
	}{
		{story.Vars{}, "BEAT 50 · SHIELD DOWN"},
		{story.Vars{"beat": 3.0, "__flag": 1.0}, "BEAT 65 · SHIELD UP"},
		{story.Vars{"beat": 11.0}, "BEAT 100 · SHIELD DOWN"},
		{story.Vars{"beat": 3.0, "gone": 1.0}, "BEAT 7 · SHIELD DOWN"},
	} {
		r, err := en.Render(en.Status, c.v, story.Visits{})
		if err != nil || strings.Join(r.Lines, " ") != c.want {
			t.Errorf("%v: %q %v", c.v, r.Lines, err)
		}
	}
	if !strings.Contains(en.Passages["Start"].Body, "<<set $__flag to 1>>") || !strings.Contains(en.Passages["Bye"].Body, "<<set $__flag to 0>>") {
		t.Errorf("Start:\n%s\nBye:\n%s", en.Passages["Start"].Body, en.Passages["Bye"].Body)
	}
	for form, why := range map[string]string{"noview": "lack the views", "noflag": "no header's titles"} {
		st := read(form)[form+"_en"]
		if st == nil || st.Status != nil || !slices.ContainsFunc(st.Derived, func(d string) bool { return strings.Contains(d, why) }) {
			t.Errorf("%s: %+v", form, st)
		}
	}
}
