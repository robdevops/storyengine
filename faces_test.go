package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/storyengine/internal/arsc/arsctest"
	"github.com/robdevops/storyengine/internal/dex/dextest"
	"github.com/robdevops/storyengine/story"
)

// The fake app's pictures: Alice's own and her typing one, Bob's, the
// robot's, which has no initials, and a picture's bytes.
const (
	faceTalk  = 0x7f020011
	faceType  = 0x7f020012
	faceBob   = 0x7f020013
	faceRobot = 0x7f020014
	facePNG   = "\x89PNG a face"
)

// facesDex is a fake app's code: a list whose constructor maps each style
// to its picture, the system's to none, and Alice's typing picture as
// "alice_typing", which its row for a line in no style gets; and a
// notification titled with the robot's name, looked up.
func facesDex() []byte {
	var f dextest.File
	const lst, note = "Lgarden/List;", "Lgarden/Note;"
	box := f.MethodSig("Ljava/lang/Integer;", "valueOf", "Ljava/lang/Integer;", "I")
	put := f.MethodSig("Ljava/util/HashMap;", "put", "Ljava/lang/Object;", "Ljava/lang/Object;", "Ljava/lang/Object;")
	get := f.MethodSig("Ljava/util/HashMap;", "get", "Ljava/lang/Object;", "Ljava/lang/Object;")
	var init []uint16
	for _, p := range []struct {
		key string
		id  int32
	}{{"alice", faceTalk}, {"alice_typing", faceType}, {"bob", faceBob}, {"robot", faceRobot}, {"system", -1}} {
		init = dextest.Join(init, dextest.ConstString(1, f.Str(p.key)), dextest.Const(2, p.id),
			dextest.InvokeStatic(box, 2), dextest.MoveResult(2), dextest.Invoke(put, 0, 1, 2))
	}
	f.CodeOf(f.MethodSig(lst, "<init>", "V"), 4, 1, dextest.Join(init, dextest.ReturnVoid())...)
	f.CodeOf(f.MethodSig(lst, "bind", "V"), 4, 1, dextest.Join(
		dextest.ConstString(1, f.Str("alice_typing")), dextest.Invoke(get, 0, 1), dextest.MoveResult(2), dextest.ReturnVoid())...)
	word := f.MethodSig("Lgarden/Engine;", "lookUpWord", "Ljava/lang/String;", "Ljava/lang/String;")
	title := f.MethodSig("Landroid/app/Notification$Builder;", "setContentTitle", "Landroid/app/Notification$Builder;", "Ljava/lang/CharSequence;")
	f.CodeOf(f.MethodSig(note, "show", "V"), 4, 1, dextest.Join(
		dextest.ConstString(1, f.Str("robot")), dextest.Invoke(word, 0, 1), dextest.MoveResult(2),
		dextest.Invoke(title, 0, 2), dextest.ReturnVoid())...)
	return f.Bytes()
}

// facesApp is a waypoints game's package whose app shows each line's
// speaker's picture.
func facesApp(t *testing.T) string {
	table := arsctest.Table(
		arsctest.Entry{ID: faceTalk, Type: "drawable", Path: "res/drawable/ab_talking.png"},
		arsctest.Entry{ID: faceType, Type: "drawable", Path: "res/drawable/ab_typing.png"},
		arsctest.Entry{ID: faceBob, Type: "drawable", Path: "res/drawable/bo.png"},
		arsctest.Entry{ID: faceRobot, Type: "drawable", Path: "res/drawable/robot.png"})
	w := `{"Start": [
	{"type": "text", "js": "\"Alice types.\";"},
	{"type": "dialog", "js": "\"alice\""}, {"type": "text", "js": "\"Alice <i>speaks</i>.\";"},
	{"type": "dialog", "js": "\"bob\""}, {"type": "text", "js": "\"Bob answers.\";"},
	{"type": "dialog", "js": "\"system\""}, {"type": "text", "js": "\"Line lost.\";"},
	{"type": "dialog", "js": "\"robot\""}, {"type": "text", "js": "\"Beep.\";"},
	{"type": "choice", "js": "\"next\""}],
"Bye": [{"type": "text", "js": "\"Bye.\";"}, {"type": "game_over", "js": ""}]}`
	c := `[{"identifier": "next", "actions": [{"identifier": "Bye", "title": "Go", "short": "Go", "full": "Go", "destructive": false},
{"identifier": "Bye", "title": "Leave", "short": "Leave", "full": "Leave", "destructive": false}]}]`
	return zipOf(t, map[string]string{"classes.dex": string(facesDex()), "resources.arsc": string(table), "assets/engine.js": "engine.visited();",
		"assets/styles.json":       `{"alice": {}, "bob": {}, "robot": {}, "system": {}}`,
		"assets/waypoints_en.json": w, "assets/categories_en.json": c, "assets/strings_en.json": `{"alice": "Alice"}`,
		"res/drawable/ab_talking.png": facePNG, "res/drawable/bo.png": facePNG, "res/drawable/robot.png": facePNG})
}

// TestFaces: a waypoints game whose app's code maps its styles to
// pictures gets Voices: a line in no style is the default speaker's,
// plain; the system's in square brackets and italics; any other's named
// by a <<d>>, its marks by the strings file, the picture's initials, the
// add-on or the id. A game without such code gets none.
func TestFaces(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, filepath.Join(root, "faces"), map[string]string{"g.apk": facesApp(t)})
	writeFiles(t, filepath.Join(root, "named"), map[string]string{"g.apk": facesApp(t), "named_en.add.twee": ":: StorySpeakers\nrobot: 🤖\n"})
	st := readOnly(t, filepath.Join(root, "faces"))
	v := st.Voices
	if v == nil {
		t.Fatalf("no voices: %q", st.Derived)
	}
	if v.Default != "alice" || v.Service != "robot" || v.Call != "res/drawable/ab_talking.png" {
		t.Errorf("voices %+v", v)
	}
	want := map[string]story.Voice{
		"alice": {Mark: "**Alice:**"},
		"bob":   {Mark: "**BO:**", Picture: "res/drawable/bo.png", Caption: "BO"},
		"robot": {Mark: "**Robot:**", Picture: "res/drawable/robot.png", Caption: "Robot"},
	}
	if len(v.Speakers) != len(want) {
		t.Errorf("speakers %+v", v.Speakers)
	}
	for id, w := range want {
		if v.Speakers[id] != w {
			t.Errorf("%s: %+v, want %+v", id, v.Speakers[id], w)
		}
	}
	if b, err := v.Open(v.Call); err != nil || string(b) != facePNG {
		t.Errorf("the call's picture %q %v", b, err)
	}
	r, err := st.Render(st.Passages["Start"], story.Vars{}, story.Visits{})
	if wantLines := []string{"Alice types.", "Alice speaks.", "Bob answers.", "_[Line lost.]_", "Beep."}; err != nil || !slices.Equal(r.Lines, wantLines) {
		t.Fatalf("lines %q, %v", r.Lines, err)
	}
	if wantV := map[int]string{1: "alice", 2: "bob", 4: "robot"}; len(r.Voices) != 3 || r.Voices[1] != wantV[1] || r.Voices[2] != wantV[2] || r.Voices[4] != wantV[4] {
		t.Errorf("voices %v", r.Voices)
	}
	if !slices.ContainsFunc(st.Derived, func(d string) bool { return strings.HasPrefix(d, "derived speakers' pictures: 4 styles'") }) {
		t.Errorf("derived %q", st.Derived)
	}
	if n := readOnly(t, filepath.Join(root, "named")); n.Voices == nil || n.Voices.Speakers["robot"].Mark != "🤖" || n.Voices.Speakers["robot"].Caption != "🤖" {
		t.Errorf("named: %+v", n.Voices)
	}
	plain := filepath.Join(root, "plain")
	writeFiles(t, plain, map[string]string{"g.apk": headerApp(t, headerDex(true), headerLayout())})
	vs, _ := scanFolder(plain)
	for _, v := range vs {
		if st, err := readVariant(v); err != nil || st.Voices != nil {
			t.Errorf("a game with no faces: %+v %v", st.Voices, err)
		}
	}
}

// callStory is a story whose lines name their speakers, for Voices.
const callStory = `:: Start
Alice types.
<<d alice>>Alice on the speaker.
<<d bob>>Bob answers.
Alice, aside.
<<d robot>>Beep.
[[delay 45s|Later]]

:: Later
<<d bob>>Bob again.
<<d robot>>Beep again.
<<d bob>>Bob once more.
Bye.
`

// TestVoicedPlay: in a story with Voices, a line in no voice is plain; a
// speaker's line starts a call, whose picture is posted first, captioned
// "incoming call", and comes after 🔊 and their mark, in italics; the
// call lasts till the next wait. The service is never on a call: its
// picture is posted the first time it speaks, captioned, and not again.
func TestVoicedPlay(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "calls", callStory)
	r.restart(nil)
	r.s.mu.Lock()
	r.s.stories["calls"].Voices = &story.Voices{Default: "alice", Service: "robot", Call: "call.png",
		Speakers: map[string]story.Voice{"alice": {Mark: "**Alice:**"}, "bob": {Mark: "**BO:**", Picture: "bo.png", Caption: "BO"},
			"robot": {Mark: "🤖", Picture: "robot.png", Caption: "🤖"}},
		Open: func(name string) ([]byte, error) { return []byte("\x89PNG " + name), nil }}
	r.s.mu.Unlock()
	r.story("calls", aliceDM, alice, false)
	var got []string
	for range 40 {
		r.clock.advance(20 * time.Second)
		for _, o := range r.ops() {
			if o.Op != "post" || strings.Contains(o.Text, "busy") {
				continue
			}
			s := o.Text
			for _, img := range o.Images {
				s = "[" + img.Name + "] " + s
			}
			got = append(got, s)
		}
	}
	want := []string{
		"Alice types.",
		"[call.png] incoming call",
		"🔊 **Alice:** _Alice on the speaker._",
		"🔊 **BO:** _Bob answers._",
		"Alice, aside.",
		"[robot.png] 🤖",
		"🤖 _Beep._",
		"[call.png] incoming call",
		"🔊 **BO:** _Bob again._",
		"🤖 _Beep again._",
		"🔊 **BO:** _Bob once more._",
		"Bye.",
	}
	got = slices.DeleteFunc(got, func(s string) bool { return strings.HasPrefix(s, "— The End") || strings.HasPrefix(s, "_[") })
	if !slices.Equal(got, want) {
		t.Fatalf("posts:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestCallTyping: nobody types on a call: no "typing…" shows before the
// line that starts one or any line while it lasts, though each keeps its
// wait; the line before the first call is typed.
func TestCallTyping(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "calls", callStory)
	r.restart(nil)
	r.s.mu.Lock()
	r.s.stories["calls"].Voices = &story.Voices{Default: "alice", Service: "robot", Call: "call.png",
		Speakers: map[string]story.Voice{"alice": {Mark: "**Alice:**"}, "bob": {Mark: "**BO:**"}, "robot": {Mark: "🤖"}},
		Open:     func(name string) ([]byte, error) { return []byte("\x89PNG " + name), nil }}
	r.s.mu.Unlock()
	r.story("calls", aliceDM, alice, false)
	typed := -1 // typing ops seen once the first line is posted
	var gaps []time.Duration
	last := time.Duration(0)
	for i := range 20000 {
		r.clock.advance(100 * time.Millisecond)
		for _, o := range r.ops() {
			if o.Op != "post" || o.Text == "" || o.Images != nil || strings.Contains(o.Text, "busy") || strings.HasPrefix(o.Text, "— The End") {
				continue
			}
			now := time.Duration(i+1) * 100 * time.Millisecond
			if o.Text == "Alice types." {
				typed = r.typing
			} else if strings.HasPrefix(o.Text, "🔊") || strings.HasPrefix(o.Text, "🤖") {
				gaps = append(gaps, now-last)
			}
			last = now
		}
	}
	if typed <= 0 {
		t.Fatalf("no typing before the first line: %d", typed)
	}
	if r.typing != typed {
		t.Errorf("typing on a call: %d after the first line, %d at the end", typed, r.typing)
	}
	if len(gaps) < 5 || slices.Contains(gaps, 0) {
		t.Errorf("call lines' waits %v", gaps)
	}
}
