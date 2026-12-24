package main

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/storyengine/internal/arsc/arsctest"
	"github.com/robdevops/storyengine/internal/dex/dextest"
	"github.com/robdevops/storyengine/story"
)

// The tests of what a game's app runs of its story in its own code, and
// of how the lines its library paces, or shows as pictures, are posted.

const (
	garden   = "Lgarden/Story;"
	list     = "Lgarden/List;"
	picA     = 0x7f020001
	picB     = 0x7f020002
	pngA     = "\x89PNG Alice's picture"
	pngB     = "\x89PNG Bob's picture"
	patternT = "Ljava/util/regex/Pattern;"
)

// lightDex is a fake app's code: a story class whose constructor keeps
// the regular expression <<glow (.+?)>> in a field, whose line method,
// where a line matches it, passes its group, read as a whole number, to
// glow(int), which adds it to $light; and a list whose row for a line
// with "showpic" in it shows the picture pick() chooses, a if $won is
// "1", else b, the line's text with the marker replaced by nothing.
func lightDex() []byte {
	var f dextest.File
	re := f.Field(garden, "glowRe", patternT)
	compile := f.MethodSig(patternT, "compile", patternT, "Ljava/lang/String;")
	f.CodeOf(f.MethodSig(garden, "<init>", "V"), 3, 1, dextest.Join(
		dextest.ConstString(0, f.Str("<<glow (.+?)>>")),
		dextest.InvokeStatic(compile, 0), dextest.MoveResult(0),
		dextest.IputObject(0, 2, re), dextest.ReturnVoid())...)
	group := f.MethodSig("Ljava/util/regex/Matcher;", "group", "Ljava/lang/String;", "I")
	parse := f.MethodSig("Ljava/lang/Integer;", "parseInt", "I", "Ljava/lang/String;")
	glow := f.MethodSig(garden, "glow", "V", "I")
	f.CodeOf(f.MethodSig(garden, "line", "V", "Ljava/lang/String;"), 6, 2, dextest.Join(
		dextest.IgetObject(0, 4, re),
		dextest.Invoke(group, 0, 1), dextest.MoveResult(2),
		dextest.InvokeStatic(parse, 2), dextest.MoveResultValue(2),
		dextest.Invoke(glow, 4, 2), dextest.ReturnVoid())...)
	vars := f.MethodSig(garden, "getVariables", "Ljava/util/HashMap;")
	get := f.MethodSig("Ljava/util/HashMap;", "get", "Ljava/lang/Object;", "Ljava/lang/Object;")
	put := f.MethodSig("Ljava/util/HashMap;", "put", "Ljava/lang/Object;", "Ljava/lang/Object;", "Ljava/lang/Object;")
	str := f.MethodSig("Ljava/lang/String;", "valueOf", "Ljava/lang/String;", "I")
	f.CodeOf(glow, 6, 2, dextest.Join(
		dextest.Invoke(vars, 4), dextest.MoveResult(0),
		dextest.ConstString(1, f.Str("$light")),
		dextest.Invoke(get, 0, 1), dextest.MoveResult(2),
		dextest.InvokeStatic(parse, 2), dextest.MoveResultValue(2),
		dextest.Op(0xb0, 2|5<<4), // add-int/2addr v2, v5
		dextest.InvokeStatic(str, 2), dextest.MoveResult(2),
		dextest.Invoke(put, 0, 1, 2), dextest.ReturnVoid())...)

	contains := f.MethodSig("Ljava/lang/String;", "contains", "Z", "Ljava/lang/CharSequence;")
	f.CodeOf(f.MethodSig(list, "getItemViewType", "I", "Ljava/lang/String;"), 4, 2, dextest.Join(
		dextest.ConstString(0, f.Str("showpic")),
		dextest.Invoke(contains, 3, 0), dextest.MoveResultValue(0), dextest.Op(0x0f, 0))...)
	replace := f.MethodSig("Ljava/lang/String;", "replace", "Ljava/lang/String;", "Ljava/lang/CharSequence;", "Ljava/lang/CharSequence;")
	pick := f.MethodSig(list, "pick", "Ljava/lang/Integer;")
	intValue := f.MethodSig("Ljava/lang/Integer;", "intValue", "I")
	setImage := f.MethodSig("Landroid/widget/ImageView;", "setImageResource", "V", "I")
	f.CodeOf(f.MethodSig(list, "getView", "V", "Ljava/lang/String;"), 8, 2, dextest.Join(
		dextest.ConstString(0, f.Str("showpic")), dextest.ConstString(1, f.Str("")),
		dextest.Invoke(replace, 7, 0, 1), dextest.MoveResult(2),
		dextest.Invoke(pick, 6), dextest.MoveResult(3),
		dextest.Invoke(intValue, 3), dextest.MoveResultValue(3),
		dextest.Invoke(setImage, 4, 3), dextest.ReturnVoid())...)
	getVar := f.MethodSig(garden, "getVariable", "Ljava/lang/Object;", "Ljava/lang/String;")
	inst := f.MethodSig(garden, "getInstance", garden)
	eq := f.MethodSig("Ljava/lang/String;", "equalsIgnoreCase", "Z", "Ljava/lang/String;")
	box := f.MethodSig("Ljava/lang/Integer;", "valueOf", "Ljava/lang/Integer;", "I")
	f.CodeOf(pick, 4, 1, dextest.Join(
		dextest.InvokeStatic(inst), dextest.MoveResult(0),
		dextest.ConstString(1, f.Str("$won")),
		dextest.Invoke(getVar, 0, 1), dextest.MoveResult(1),
		dextest.ConstString(2, f.Str("1")),
		dextest.Invoke(eq, 1, 2), dextest.MoveResultValue(2),
		dextest.IfEqz(2, 10),
		[]uint16{0x14 | 2<<8, picA & 0xffff, picA >> 16},
		dextest.InvokeStatic(box, 2), dextest.MoveResult(2), dextest.ReturnObject(2),
		[]uint16{0x14 | 2<<8, picB & 0xffff, picB >> 16},
		dextest.InvokeStatic(box, 2), dextest.MoveResult(2), dextest.ReturnObject(2),
	)...)
	return f.Bytes()
}

// lightGame is a story that uses the fake app's macro and picture row.
const lightGame = `:: StoryTitle
Alice in the Dark

:: Start
<<set $light to 1>><<set $won to 0>>
<<glow 5>><<glow 2>>Alice sees <<print $light>>.
[[Win]] | [[Lose]]

:: Win
<<set $won to 1>>
showpic Bob waves.
Bye.

:: Lose
showpic
Bye.
`

// lightPackage is the fake app's package: a zip of split APKs whose
// base has the code, the story, a resource table and the two pictures.
func lightPackage(t *testing.T) string { return lightPackageOf(t, lightGame) }

// lightPackageOf is lightPackage with game as its story.
func lightPackageOf(t *testing.T, game string) string {
	return zipOf(t, map[string]string{"base.apk": lightAPKOf(t, game), "config.en.apk": zipOf(t, map[string]string{"res/values/x.xml": "x"})})
}

// lightAPKOf is the APK in lightPackageOf.
func lightAPKOf(t *testing.T, game string) string {
	table := arsctest.Table(
		arsctest.Entry{ID: picA, Type: "drawable", Path: "res/drawable/a.png"},
		arsctest.Entry{ID: picB, Type: "drawable", Path: "res/drawable/b.png"},
	)
	return zipOf(t, map[string]string{"classes.dex": string(lightDex()), "assets/StoryData_en.txt": game,
		"resources.arsc": string(table), "res/drawable/a.png": pngA, "res/drawable/b.png": pngB})
}

// TestCodeRules: a story read from its package runs the macro its app's
// code runs, from that code, and shows, for a line with the marker the
// app's list tests for, the picture the code chooses by the story's
// variables, read from the package; check says so. The same story in a
// folder of its own runs none.
func TestCodeRules(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "light")
	writeFiles(t, dir, map[string]string{"game.zip": lightPackage(t)})
	st := readOnly(t, dir)
	if st.Macros["glow"] == nil || st.Picture == nil || st.Picture.Marker != "showpic" || !slices.Equal(st.Picture.Files, []string{"res/drawable/a.png", "res/drawable/b.png"}) {
		t.Fatalf("macros %v, picture %+v", st.Macros, st.Picture)
	}
	v := story.Vars{}
	r, err := st.Render(st.Passages["Start"], v, story.Visits{})
	if err != nil || r.Lines[0] != "Alice sees 8." || v["light"] != 8.0 {
		t.Errorf("lines %q, light %#v, %v", r.Lines, v["light"], err)
	}
	for passage, want := range map[string]string{"Win": "res/drawable/a.png", "Lose": "res/drawable/b.png"} {
		r, err := st.Render(st.Passages[passage], story.Vars{"won": 0.0}, story.Visits{})
		text := map[string]string{"Win": "Bob waves.", "Lose": ""}[passage]
		if err != nil || r.Pictures[0] != want || r.Lines[0] != text || len(r.Lines) != 2 {
			t.Errorf("%s: %q %v %v", passage, r.Lines, r.Pictures, err)
		}
	}
	if b, err := st.Picture.Open("res/drawable/a.png"); err != nil || string(b) != pngA {
		t.Errorf("the picture %q, %v", b, err)
	}
	if want := "derived from its package: macro <<glow>>, picture rows (storyengine check -v says how)"; !slices.Contains(st.Notes, want) {
		t.Errorf("notes %q, want %q", st.Notes, want)
	}
	var out bytes.Buffer
	checkFiles([]string{"-vv", dir}, &out)
	for _, want := range []string{"macro <<glow>>, picture rows (storyengine check -v", "derived macro <<glow>>: run from the code", "2 uses",
		`derived picture rows: a line with the marker the code's list tests for, "showpic", shows the picture the code chooses by the story's variables, of 2; 2 lines`} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("check has no %q:\n%s", want, out.String())
		}
	}
	plain := filepath.Join(t.TempDir(), "plain")
	writeFiles(t, plain, map[string]string{"light.twee": lightGame})
	if st := readOnly(t, plain); st.Macros != nil || st.Picture != nil {
		t.Errorf("a folder story's macros %v, picture %v", st.Macros, st.Picture)
	}
}

// TestCodeRulesWithDerived: when derive makes a passage too, the note
// names it first, then what the code rules made.
func TestCodeRulesWithDerived(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "light")
	game := strings.Replace(lightGame, "Alice in the Dark", "ALICE IN THE DARK", 1)
	writeFiles(t, dir, map[string]string{"game.zip": lightPackageOf(t, game)})
	st := readOnly(t, dir)
	if want := "derived from its package: StoryTitle, macro <<glow>>, picture rows (storyengine check -v says how)"; !slices.Contains(st.Notes, want) {
		t.Errorf("notes %q, want %q", st.Notes, want)
	}
}

// TestCodeRulesUnused: a macro or picture row the story doesn't use is
// not made, nor said.
func TestCodeRulesUnused(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "light")
	apk := zipOf(t, map[string]string{"classes.dex": string(lightDex()), "assets/StoryData_en.txt": ":: Start\nAlice waits.\n"})
	writeFiles(t, dir, map[string]string{"game.apk": apk})
	if st := readOnly(t, dir); st.Macros != nil || st.Picture != nil || slices.ContainsFunc(st.Notes, func(n string) bool { return strings.Contains(n, "glow") }) {
		t.Errorf("macros %v, picture %v, notes %q", st.Macros, st.Picture, st.Notes)
	}
}

// FuzzCodeRules: no code, however damaged, makes reading its macros and
// picture rows, or running them, panic.
func FuzzCodeRules(f *testing.F) {
	f.Add(lightDex())
	f.Add(lightObjC().Bytes())
	f.Fuzz(func(t *testing.T, b []byte) {
		app := readAppCode([][]byte{b})
		for _, m := range app.macros {
			if m.prog != nil {
				m.prog.Run(host(story.Vars{"light": 1.0}), 3)
			}
		}
		for _, p := range app.pics {
			if p.prog != nil {
				p.prog.Run(host(story.Vars{"won": "1"}))
			}
		}
	})
}

// TestPacedPosts: a line in <<slow>> takes three times as long to read,
// and the line after it waits for that.
func TestPacedPosts(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "paced", ":: Start\nHi, Bob.\n<<slow>>\nHi, Bob.\n<<endslow>>\nHi, Bob.\nBye.\n")
	r.restart(nil)
	if res := r.story("paced", aliceDM, alice, false); !strings.HasPrefix(words(res), "Starting") {
		t.Fatalf("start %q", words(res))
	}
	r.clock.advance(2 * time.Second)
	if p := r.posts(); !slices.Equal(p, []string{"Hi, Bob."}) {
		t.Fatalf("first %q", p)
	}
	// "Hi, Bob.": 2.267s to read; in <<slow>>, 6.8s.
	for _, wait := range []time.Duration{2267 * time.Millisecond, 6800 * time.Millisecond} {
		r.clock.advance(wait - time.Millisecond)
		if p := r.posts(); len(p) != 0 {
			t.Fatalf("after %v: too soon %q", wait, p)
		}
		r.clock.advance(time.Millisecond)
		if p := r.posts(); !slices.Equal(p, []string{"Hi, Bob."}) {
			t.Fatalf("after %v: %q", wait, p)
		}
	}
}

// TestBeatPosts: a line after a <<beat>> comes no sooner than the beat
// after the line before it.
func TestBeatPosts(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "beat", ":: Start\nHi, Bob.\n<<beat 20s>>\nHi, Bob.\nBye.\n")
	r.restart(nil)
	if res := r.story("beat", aliceDM, alice, false); !strings.HasPrefix(words(res), "Starting") {
		t.Fatalf("start %q", words(res))
	}
	r.clock.advance(2 * time.Second)
	if p := r.posts(); !slices.Equal(p, []string{"Hi, Bob."}) {
		t.Fatalf("first %q", p)
	}
	r.clock.advance(20*time.Second - time.Millisecond)
	if p := r.posts(); len(p) != 0 {
		t.Fatalf("the line after the beat too soon %q", p)
	}
	r.clock.advance(time.Millisecond)
	if p := r.posts(); !slices.Equal(p, []string{"Hi, Bob."}) {
		t.Fatalf("the line after the beat %q", p)
	}
}

// TestPicturePost: a line that shows a picture is posted with it, as an
// image, with the line's text; a picture that can't be read, or is too
// big, leaves the text alone, and a line with no text then posts
// nothing.
func TestPicturePost(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "pic", ":: Start\nHello.\nshowpic Alice waves.\nshowpic\nBye.\n")
	r.restart(nil)
	files := map[string]string{"res/drawable/a.png": pngA, "res/drawable-xxhdpi/big.jpg": strings.Repeat("x", maxPicture+1)}
	chosen := "res/drawable/a.png"
	r.s.mu.Lock()
	r.s.stories["pic"].Picture = &story.Picture{Marker: "showpic",
		Choose: func(story.Vars) (string, error) { return chosen, nil },
		Open: func(name string) ([]byte, error) {
			if b, ok := files[name]; ok {
				return []byte(b), nil
			}
			return nil, errors.New("no such file")
		}}
	r.s.mu.Unlock()
	r.story("pic", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	var got []string
	for _, o := range r.ops() {
		if o.Op != "post" {
			continue
		}
		var imgs []string
		for _, img := range o.Images {
			b, _ := base64.StdEncoding.DecodeString(img.Data)
			imgs = append(imgs, img.Name+" "+img.MimeType+" "+string(b))
		}
		got = append(got, o.Text+"|"+strings.Join(imgs, ","))
	}
	want := []string{"Hello.|", "Alice waves.|a.png image/png " + pngA, "|a.png image/png " + pngA, "Bye.|"}
	if !slices.Equal(got[:min(len(got), 4)], want) {
		t.Errorf("posts %q", got)
	}
	for _, c := range []string{"res/drawable-xxhdpi/big.jpg", "res/drawable/none.png"} {
		chosen = c
		r.story("restart", aliceDM, alice, false)
		r.clock.advance(time.Minute)
		if p := r.posts(); !slices.Contains(p, "Alice waves.") || slices.Contains(p, "") {
			t.Errorf("%s: %q", c, p)
		}
	}
	if !strings.Contains(r.logs.String(), "a picture is over 2 MB") || strings.Contains(r.logs.String(), "Alice") {
		t.Errorf("log:\n%s", r.logs)
	}
}

// TestPreviousPlay: previous() is the passage played before, a part
// made at a pause counting as its passage; a checkpoint keeps it, so a
// rewind to it has it again.
func TestPreviousPlay(t *testing.T) {
	st, err := story.Parse(strings.NewReader(":: StoryCheckpoints\n[[At the yard|Yard]]\n\n:: Start\n[[Hall]]\n\n:: Hall\nAlice waits.\n[[delay 90s]]\nBob left <<print previous()>>.\n[[Yard]]\n\n:: Yard\nFrom <<print previous()>>.\n"), "prev")
	if err != nil {
		t.Fatal(err)
	}
	s := &server{stories: map[string]*story.Story{"prev": st}}
	p := &play{Story: "prev", Vars: story.Vars{}}
	for _, name := range []string{"Start", "Hall", "Hall ~1", "Yard"} {
		if err := s.enterLocked(p, name, nil); err != nil {
			t.Fatal(err)
		}
		if name == "Hall ~1" && !slices.Equal(p.Lines, []string{"Bob left Start."}) { // after its pause, a passage is still the one it was
			t.Errorf("after the pause: %q", p.Lines)
		}
	}
	if !slices.Equal(p.Lines, []string{"From Hall."}) || p.Mark == nil || p.Mark.Previous != "Hall" {
		t.Fatalf("lines %q, mark %+v", p.Lines, p.Mark)
	}
	back := &play{Story: "prev", Vars: story.Vars{}, Previous: p.Mark.Previous} // a rewind, as startLocked makes it
	if err := s.enterLocked(back, p.Mark.Passage, nil); err != nil || !slices.Equal(back.Lines, []string{"From Hall."}) {
		t.Errorf("rewound: %q, %v", back.Lines, err)
	}
}

// TestPlayLines: a line's pace, picture, countdown mark and beat are
// kept with it, and read back; a line with none is kept as it is.
func TestPlayLines(t *testing.T) {
	r := story.Result{Lines: []string{"Alice.", "Bob.", ""}, Pace: []float64{3, 1, 1.0 / 3}, Pictures: map[int]string{2: "res/drawable/a.png"}}
	ls := playLines(r)
	for i, l := range ls {
		text, pace, pic := lineParts(l)
		if text != r.Lines[i] || pace != r.Pace[i] || pic != r.Pictures[i] {
			t.Errorf("%d: %q %v %q", i, text, pace, pic)
		}
	}
	if ls[1] != "Bob." {
		t.Errorf("a plain line %q", ls[1])
	}
	for _, bad := range []string{"0", "-1", "11", "x"} { // a pace out of bounds is 1
		if text, pace, _ := lineParts(paceMark + bad + paceMark + "Bob."); text != "Bob." || pace != 1 {
			t.Errorf("pace %s: %q %v", bad, text, pace)
		}
	}
	r = story.Result{Lines: []string{"Alice.", "Bob."}, Pace: []float64{1, 3}, Beats: []time.Duration{0, 6 * time.Second}, Ticks: []int{1}}
	ls = playLines(r)
	if text, pace, _ := lineParts(ls[1]); text != "Bob." || pace != 3 || ls[0] != "Alice." {
		t.Errorf("with a beat: %q %v, %q", text, pace, ls[0])
	}
	if l, beat := lineBeat(ls[1]); beat != 6*time.Second || !strings.HasPrefix(l, tickMark+paceMark) {
		t.Errorf("beat %v of %q", beat, l)
	}
	for _, bad := range []string{beatMark + "x" + beatMark + "Bob.", beatMark + "-5" + beatMark + "Bob."} {
		if l, beat := lineBeat(bad); l != "Bob." || beat != 0 {
			t.Errorf("%q: %q %v", bad, l, beat)
		}
	}
	if _, beat := lineBeat(beatMark + "99999999999" + beatMark + "Bob."); beat != maxBeat {
		t.Errorf("a long beat %v", beat)
	}
	plain := story.Result{Lines: []string{"Alice."}}
	if got := playLines(plain); &got[0] != &plain.Lines[0] {
		t.Error("lines with no pace or picture copied")
	}
}

func TestIncomingPictureOffer(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "pic", ":: Start\n<<picturerequest parcel>>\n<<beat 2s>>\n<<thought>><i>Could this be for me? </i>\n<<picturerequest parcel>><<offerimg a.png>>First caption.\n<<offerimg b.png>>Second caption.\n<<picturedecision _received>>\n<<if _received is 1>>\nThanks for the picture.\n<<set $opened to 1>>\n<<choice [[Reply|End]]>>\n<<endif>>\nNext question.\n<<choice [[Go|End]]>>\n:: End\nDone.\n")
	r.restart(nil)
	r.s.mu.Lock()
	r.s.stories["pic"].Picture = &story.Picture{Open: func(name string) ([]byte, error) {
		return []byte(pngA), nil
	}}
	r.s.mu.Unlock()

	r.story("pic", aliceDM, alice, true)
	// As soon as the request posts, its intervening thought and decision
	// must already be ready within the same fake-clock tick.
	for range 600 {
		r.clock.advance(100 * time.Millisecond)
		if slices.ContainsFunc(r.c.outbox(r.at).Ops, func(op outboxOp) bool {
			return op.Op == "post" && op.Text == "_[Incoming Picture]_"
		}) {
			break
		}
	}
	for _, op := range r.c.outbox(r.at).Ops {
		if op.Op == "typing" {
			t.Fatal("typing shown for a thought or an incoming picture decision")
		}
	}

	var accept, decline, notice string
	var beforeDecision []string
	for _, op := range r.ops() {
		if op.Op == "post" {
			beforeDecision = append(beforeDecision, op.Text)
		}
		if len(op.Images) > 0 {
			t.Fatal("image shown before acceptance")
		}
		if op.Text == "_[Incoming Picture]_" && len(op.Buttons) == 2 && op.Buttons[0][0].Label == "Accept" {
			if op.Buttons[0][0].Style != "" || op.Buttons[1][0].Style != "" {
				t.Fatalf("expected neutral accept and decline before a press: %+v", op.Buttons)
			}
			accept, notice = op.Buttons[0][0].Data, op.ID
		}
	}
	if accept == "" || !slices.Equal(beforeDecision, []string{"_[Incoming Picture]_", "_[Could this be for me?]_"}) {
		t.Fatalf("request and dialogue out of order: %q", beforeDecision)
	}
	r.press(accept, aliceDM, alice)
	r.clock.advance(time.Minute)

	var revealed, marked bool
	for _, op := range r.ops() {
		if op.Op == "buttons" && op.Post == notice {
			marked = len(op.Buttons) == 1 && op.Buttons[0][0].Style == "success"
		}
		if op.Text == "First caption." && len(op.Images) == 1 && op.Images[0].Name == "a.png" {
			revealed = true
		}
		if op.Text == "_[Incoming Picture]_" && len(op.Buttons) == 2 && op.Buttons[1][0].Label == "Decline" {
			decline = op.Buttons[1][0].Data
		}
	}
	if !revealed || !marked || decline == "" {
		t.Fatal("acceptance failed to reveal the image or show the next offer")
	}
	r.press(decline, aliceDM, alice)
	r.clock.advance(time.Minute)

	var continued bool
	for _, op := range r.ops() {
		if len(op.Images) > 0 || op.Text == "Second caption." || op.Text == "Thanks for the picture." {
			t.Fatal("declined image or caption was delivered")
		}
		if op.Text == "Next question." && len(op.Buttons) == 1 && op.Buttons[0][0].Label == "Go" {
			continued = true
		}
	}
	if !continued {
		t.Fatal("declining did not restore the next story choice")
	}
}

func TestIncomingNoteOffer(t *testing.T) {
	const firstPrompt = "'Alice' has a message for you."
	const secondPrompt = "'Bob' has a reply for you."
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "notes", ":: Start\n"+
		"<<picturerequest first>>"+firstPrompt+"\n"+
		"<i>Who could it be?</i>\n"+
		"<<picturerequest first>><<offertext>>Hello from Alice.\n"+
		"<<picturedecision _first>>\n"+
		"<<if _first is 1>>\nGood to hear from you.\n<<endif>>\n"+
		"<<picturerequest second>>"+secondPrompt+"\n"+
		"<<picturerequest second>><<offertext>>Hello from Bob.\n"+
		"<<picturedecision _second>>\n"+
		"<<if _second is 1>>\nThat was unexpected.\n<<endif>>\n"+
		"Next question.\n<<choice [[Go|End]]>>\n:: End\nDone.\n")
	r.restart(nil)
	r.story("notes", aliceDM, alice, true)

	receive := func(prompt string, choice int, want []string) (button string) {
		t.Helper()
		r.clock.advance(time.Minute)
		var posts []string
		for _, op := range r.ops() {
			if op.Op == "post" {
				posts = append(posts, op.Text)
			}
			if op.Text == prompt && len(op.Buttons) == 2 {
				button = op.Buttons[choice][0].Data
			}
		}
		if !slices.Equal(posts, want) {
			t.Fatalf("posts %q, want %q", posts, want)
		}
		if prompt != "" && button == "" {
			t.Fatal("missing notice with both choices")
		}
		return button
	}
	decline := receive(firstPrompt, 1, []string{firstPrompt, "_Who could it be?_"})
	r.press(decline, aliceDM, alice)
	accept := receive(secondPrompt, 0, []string{secondPrompt})
	r.press(accept, aliceDM, alice)
	r.clock.advance(time.Minute)
	typing := false
	for _, op := range r.c.outbox(r.at).Ops {
		if op.Op == "typing" {
			typing = true
		}
		if op.Op == "post" && op.Text == "Hello from Bob." {
			break
		}
	}
	if !typing {
		t.Fatal("accepted note lost its typing indicator")
	}
	receive("", 0, []string{"Hello from Bob.", "That was unexpected.", "Next question."})
}

// TestUnnamedLine: a line marked <<unnamed>> is posted without the plain
// speaker's name, and the lines around it with it.
func TestUnnamedLine(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "garden", `:: Start
Listen.
<<unnamed>>Is it noon?
<<beat 5s>>
<<unnamed>>Nearly.
Well?
[[Go|End]]
:: End
Done.
`)
	r.restart(nil)
	r.s.mu.Lock()
	r.s.stories["garden"].Plain = "Bob"
	r.s.mu.Unlock()
	r.story("garden", aliceDM, alice, true)
	r.clock.advance(5 * time.Minute)
	want := []string{"**Bob:** Listen.", "Is it noon?", "Nearly.", "**Bob:** Well?"}
	if got := r.posts(); len(got) < 4 || !slices.Equal(got[:3], want[:3]) || !strings.HasPrefix(got[3], want[3]) {
		t.Errorf("posts %q, want %q", got, want)
	}
}

// What an accepted notification holds isn't the plain speaker's: it has
// no name, while the speaker's own lines around it keep theirs.
func TestAcceptedOfferHasNoSpeaker(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "offers", `:: Start
Look at your screen.
<<picturerequest one>>
<<picturerequest one>><<offertext>>A note from nobody.
<<picturedecision _one>>
Did it come?
<<picturerequest two>>
<<picturerequest two>><<offerimg a.png>>[Incoming Picture]
<<picturedecision _two>>
Well?
<<choice [[Go|End]]>>
:: End
Done.
`)
	r.restart(nil)
	r.s.mu.Lock()
	r.s.stories["offers"].Plain = "Bob"
	r.s.stories["offers"].Picture = &story.Picture{Open: func(string) ([]byte, error) { return []byte(pngA), nil }}
	r.s.mu.Unlock()

	r.story("offers", aliceDM, alice, true)
	var got []string
	for range 3 {
		r.clock.advance(time.Minute)
		accept := ""
		for _, op := range r.ops() {
			if op.Op != "post" {
				continue
			}
			if len(op.Buttons) == 2 {
				accept = op.Buttons[0][0].Data
				continue
			}
			got = append(got, strings.Repeat("picture ", len(op.Images))+op.Text)
		}
		if accept != "" {
			r.press(accept, aliceDM, alice)
		}
	}
	want := []string{"**Bob:** Look at your screen.", "A note from nobody.", "**Bob:** Did it come?",
		"picture _[Incoming Picture]_", "**Bob:** Well?"}
	if !slices.Equal(got, want) {
		t.Errorf("posts %q\nwant  %q", got, want)
	}
}

func TestChoicesOnStoryPicture(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "picture", `:: Start
<<picturerequest sample>>
<<picturerequest sample>><<offerimg a.png>>
<<picturedecision _received>>
<<if _received is 1>><<display "Menu">><<endif>>
:: Menu
<<choice [[Keep|End]]>>
<<choice [[Leave|End]]>>
:: End
Done.
`)
	r.restart(nil)
	r.s.mu.Lock()
	r.s.stories["picture"].Picture = &story.Picture{Open: func(string) ([]byte, error) {
		return []byte(pngA), nil
	}}
	r.s.mu.Unlock()

	r.story("picture", aliceDM, alice, true)
	r.clock.advance(time.Minute)
	notice := r.ops()
	if len(notice) != 1 || len(notice[0].Buttons) != 2 || notice[0].Buttons[0][0].Label != "Accept" {
		t.Fatal("picture request should come before the choices")
	}
	r.press(notice[0].Buttons[0][0].Data, aliceDM, alice)
	r.clock.advance(time.Minute)
	var ops []outboxOp
	for _, op := range r.ops() {
		if op.Op == "post" {
			ops = append(ops, op)
		}
	}
	if len(ops) != 1 || ops[0].Op != "post" || ops[0].Text != "" || len(ops[0].Images) != 1 ||
		len(ops[0].Buttons) != 2 || ops[0].Buttons[0][0].Label != "Keep" {
		t.Fatalf("expected choices directly on the picture, got %+v", ops)
	}

	r.press(ops[0].Buttons[0][0].Data, aliceDM, alice)
	r.clock.advance(time.Minute)
	marked, continued := false, false
	for _, op := range r.ops() {
		marked = marked || op.Op == "buttons" && op.Post == ops[0].ID
		continued = continued || op.Op == "post" && op.Text == "Done."
	}
	if !marked || !continued {
		t.Fatal("choosing did not mark the picture and continue the story")
	}
}

func TestPictureCacheEvictsLeastRecentlyUsedAttachment(t *testing.T) {
	reads := map[string]int{}
	payload := make([]byte, maxPicture)
	s := &server{stories: map[string]*story.Story{"garden": {Picture: &story.Picture{Open: func(file string) ([]byte, error) {
		reads[file]++
		return payload, nil
	}}}}}
	for _, name := range []string{"a", "b", "c", "d", "e", "a", "f", "a", "b"} {
		if _, ok := s.pictureLocked("garden", name); !ok {
			t.Fatalf("could not read %s", name)
		}
	}
	if reads["a"] != 1 || reads["b"] != 2 || s.pictureBytes > 16<<20 {
		t.Fatalf("unexpected cache reads or size: %v, %d bytes", reads, s.pictureBytes)
	}
}

// TestCodeOnDemand: an APK's code is read only when asked for, so a
// story from the story cache that uses none of it reads none of it, and
// one that does still runs its macro and shows its pictures from it, as
// one read afresh does. An APK in a zip is inflated once a load, its
// code read with its story files rather than inflating it again.
func TestCodeOnDemand(t *testing.T) {
	inflate := readNestedAPK
	defer func() { readNestedAPK = inflate }()
	inflated := 0
	readNestedAPK = func(apk *zip.File) ([]byte, error) { inflated++; return inflate(apk) }
	for _, tc := range []struct {
		name, game, file string
		rules            bool
	}{
		{"rules", lightGame, "game.zip", true},
		{"none", ":: Start\nAlice waits.\n", "game.zip", false},
		{"rules apk", lightGame, "game.apk", true},
		{"none apk", ":: Start\nAlice waits.\n", "game.apk", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			pkg := filepath.Join(dir, tc.file)
			src, nested := lightAPKOf(t, tc.game), tc.file == "game.zip"
			if nested {
				src = lightPackageOf(t, tc.game)
			}
			writeFiles(t, dir, map[string]string{tc.file: src})
			inflated = 0
			vs, notes := scanPackage(pkg, "light")
			if len(vs) == 1 && vs[0].app != nil {
				vs[0].app.get()
			}
			if want := map[bool]int{true: 1}[nested]; inflated != want {
				t.Errorf("a scan and its code inflated the APK %d times, want %d", inflated, want)
			}
			vs, notes = scanPackage(pkg, "light")
			if len(vs) != 1 || vs[0].app == nil || vs[0].app.dex != nil || vs[0].app.readDex == nil {
				t.Fatalf("scanned %d variants, notes %q: its code is read before it is asked for", len(vs), notes)
			}
			if _, dex, _, err := readPackage(pkg); err != nil || len(dex) != 1 || len(vs[0].app.readDex()) != 1 || string(vs[0].app.readDex()[0]) != string(dex[0]) {
				t.Fatalf("the code read on demand is not readPackage's: %v", err)
			}
			fresh := readVariants(vs)
			key := packageKey(vs, readerCacheRevisions)
			path := filepath.Join(dir, "state", "game.cache")
			if err := saveReads(path, key, fresh); err != nil {
				t.Fatal(err)
			}
			again, _ := scanPackage(pkg, "light")
			if packageKey(again, readerCacheRevisions) != key {
				t.Fatal("a second scan changed the cache key")
			}
			reads := cachedReads(path, key, again)
			if reads == nil {
				t.Fatal("cache miss")
			}
			st, want := reads[0].st, fresh[0].st
			if got := again[0].app.readDex == nil; got != tc.rules {
				t.Errorf("code read from a cache hit = %t, want %t", got, tc.rules)
			}
			if (st.Macros["glow"] != nil) != tc.rules || (st.Picture != nil) != tc.rules || (want.Macros["glow"] != nil) != tc.rules {
				t.Fatalf("cached macros %v, picture %v; fresh macros %v", st.Macros, st.Picture, want.Macros)
			}
			if !tc.rules {
				return
			}
			v := story.Vars{}
			r, err := st.Render(st.Passages["Start"], v, story.Visits{})
			if err != nil || r.Lines[0] != "Alice sees 8." || v["light"] != 8.0 {
				t.Errorf("lines %q, light %#v, %v", r.Lines, v["light"], err)
			}
			r, err = st.Render(st.Passages["Win"], story.Vars{"won": 0.0}, story.Visits{})
			if err != nil || len(r.Pictures) == 0 || r.Pictures[0] != "res/drawable/a.png" {
				t.Errorf("pictures %v, %v", r.Pictures, err)
			}
		})
	}
}
