package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/storyengine/internal/chatcode/chattest"
	"github.com/robdevops/storyengine/internal/chaticon/chaticontest"
	"github.com/robdevops/storyengine/internal/chatstory"
	"github.com/robdevops/storyengine/internal/chatvm/chatvmtest"
	"github.com/robdevops/storyengine/internal/unity/unitytest"
	"github.com/robdevops/storyengine/story"
)

// tinyPNG is a picture of one pixel.
func tinyPNG(t *testing.T) []byte {
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// TestChatProfile: a chat game with a profile asks for the names as a
// typed answer, each cut to what the game's field takes, and shows the
// icons as pictures with a button each and one to keep the icon.
func TestChatProfile(t *testing.T) {
	gm := chatvmtest.Build(t, chatvmtest.Options{Profile: true})
	png := tinyPNG(t)
	e, err := chatstory.New(gm.G, chatstory.Options{Code: gm.Bytes, Profile: gm.G.Profile(), NameLength: 12, Icons: [][]chatstory.Icon{
		{{ID: 1, Picture: "icon/1.png", PNG: png}, {ID: 2, Picture: "icon/2.png", PNG: png}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	st := engineStory("Chat", e)
	st.Picture, st.Drafts = chatPicture(e), true
	r := newRig(t, nil)
	r.caps.Edits, r.caps.Network = true, "signal"
	r.restartWith(map[string]*story.Story{"chat": st})
	r.storyDrafts(true)
	r.clock.advance(time.Minute)
	if p := r.posts(); !slices.Equal(p, []string{"Your name? …\n" + typeHint}) {
		t.Fatalf("asked %q", p)
	}
	r.reply("  Alice Liddell-Smith", bobChat, bob)
	r.clock.advance(time.Minute)
	if p := r.posts(); !slices.Equal(p, []string{"**You**: _Alice Liddel_", "Your screen name? …\n" + typeHint}) {
		t.Fatalf("the name cut to twelve %q", p)
	}
	r.reply("bob99", bobChat, bob)
	r.clock.advance(time.Minute)
	ops := r.ops()
	var got []string
	for _, o := range ops {
		if o.Op == "post" {
			got = append(got, fmt.Sprintf("%s %d", o.Text, len(o.Images)))
		}
	}
	if !slices.Equal(got, []string{"**You**: _bob99_ 0", "_Pick your icon for this chapter._ 0", "_a_ 1", "_b_ 1"}) {
		t.Fatalf("the icons %q", got)
	}
	r.clock.advance(time.Minute)
	ops = r.answer(bobChat, ops, "b")
	ops = append(ops, r.answer(bobChat, ops, "Yes")...)
	r.clock.advance(time.Minute)
	ops = append(ops, r.ops()...)
	var lines []string
	for _, o := range ops {
		if o.Op == "post" || o.Op == draftEditOp {
			lines = append(lines, o.Text)
		}
	}
	if !slices.Contains(lines, "**Alice:** Nice hat") || !slices.Contains(lines, "**Alice:** Alice Liddel waves") ||
		!slices.Contains(lines, "**bob99**: _Yes Alice_") {
		t.Errorf("the chapter %q", lines)
	}
}

// namedRig is a rig playing the invented chat game with a profile, its
// names cut to twelve, on Signal, and the game's story.
func namedRig(t *testing.T) (*rig, *story.Story) {
	t.Helper()
	gm := chatvmtest.Build(t, chatvmtest.Options{Profile: true})
	png := tinyPNG(t)
	e, err := chatstory.New(gm.G, chatstory.Options{Code: gm.Bytes, Profile: gm.G.Profile(), NameLength: 12, Icons: [][]chatstory.Icon{
		{{ID: 1, Picture: "icon/1.png", PNG: png}, {ID: 2, Picture: "icon/2.png", PNG: png}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	st := engineStory("Chat", e)
	st.Picture, st.Drafts = chatPicture(e), true
	r := newRig(t, nil)
	r.caps.Edits, r.caps.Network = true, "signal"
	r.restartWith(map[string]*story.Story{"chat": st})
	return r, st
}

// storyNamed is /story args by bob, his chat network giving name and
// handle (the names add-on permission).
func (r *rig) storyNamed(args, name, handle string) toolResult {
	r.t.Helper()
	in := draftNets["signal"]
	ctx := from(bobChat, bob, r.clock.Now())
	ctx.Buttons, ctx.Name, ctx.Handle = true, name, handle
	ctx.Network, ctx.Edit, ctx.EditLimit, ctx.EditWindow, ctx.Styles = in.Network, in.Edit, in.EditLimit, in.EditWindow, in.Styles
	return r.c.tool(storyTool, map[string]string{"args": args}, ctx)
}

// namesHint is the log's line saying the names permission would give
// the reader's names.
const namesHint = `"names" permission`

// TestChatNamesGiven: where the chat network gives the reader's names,
// the chat game asks none: its display name, cleaned as a typed answer
// is and cut to twelve, is the name, and its username the screen name;
// only the icon is asked. Nothing hints at the permission.
func TestChatNamesGiven(t *testing.T) {
	r, _ := namedRig(t)
	r.storyNamed("chat", "  Alice *Liddell*-Smith ", "bob99")
	r.clock.advance(time.Minute)
	var got []string
	ops := r.ops()
	for _, o := range ops {
		if o.Op == "post" {
			got = append(got, o.Text)
		}
	}
	if len(got) == 0 || got[0] != "_Pick your icon for this chapter._" {
		t.Fatalf("asked %q", got)
	}
	r.clock.advance(time.Minute)
	ops = r.answer(bobChat, ops, "b")
	ops = append(ops, r.answer(bobChat, ops, "Yes")...)
	r.clock.advance(time.Minute)
	ops = append(ops, r.ops()...)
	var lines []string
	for _, o := range ops {
		if o.Op == "post" || o.Op == draftEditOp {
			lines = append(lines, o.Text)
		}
	}
	if !slices.Contains(lines, "**Alice:** Alice Liddel waves") || !slices.Contains(lines, "**bob99**: _Yes Alice_") {
		t.Errorf("the chapter %q", lines)
	}
	if strings.Contains(r.logs.String(), namesHint) {
		t.Errorf("hinted at the permission:\n%s", r.logs)
	}
	if strings.Contains(r.logs.String(), "Liddel") {
		t.Errorf("a name reached the log:\n%s", r.logs)
	}
}

// TestChatNamesNoHandle: with no username, the screen name is the
// display name.
func TestChatNamesNoHandle(t *testing.T) {
	r, _ := namedRig(t)
	r.storyNamed("chat", "Bob", "")
	r.clock.advance(time.Minute)
	ops := r.ops()
	r.clock.advance(time.Minute)
	ops = r.answer(bobChat, ops, "b")
	ops = append(ops, r.answer(bobChat, ops, "Yes")...)
	r.clock.advance(time.Minute)
	ops = append(ops, r.ops()...)
	var lines []string
	for _, o := range ops {
		if o.Op == "post" || o.Op == draftEditOp {
			lines = append(lines, o.Text)
		}
	}
	if !slices.Contains(lines, "**Alice:** Bob waves") || !slices.Contains(lines, "**Bob**: _Yes Alice_") {
		t.Errorf("the chapter %q", lines)
	}
}

// TestChatNamesHint: with no names given, the names are asked, and the
// log says once that the names permission would give them.
func TestChatNamesHint(t *testing.T) {
	r, _ := namedRig(t)
	r.storyDrafts(true)
	r.clock.advance(time.Minute)
	if p := r.posts(); !slices.Equal(p, []string{"Your name? …\n" + typeHint}) {
		t.Fatalf("asked %q", p)
	}
	r.reply("Alice", bobChat, bob)
	r.clock.advance(time.Minute)
	if n := strings.Count(r.logs.String(), namesHint); n != 1 {
		t.Errorf("%d hints:\n%s", n, r.logs)
	}
}

// TestChatNamesResume: a play saved at the name question goes on with
// the names the chat network gives once it does: typed, the name is
// what was typed, and the screen name is not asked.
func TestChatNamesResume(t *testing.T) {
	r, st := namedRig(t)
	r.storyDrafts(true)
	r.clock.advance(time.Minute)
	r.ops()
	r.restartWith(map[string]*story.Story{"chat": st})
	r.storyNamed("", "Alice", "bob99")
	r.clock.advance(time.Minute)
	if p := r.posts(); !slices.Contains(p, "Your name? …\n"+typeHint) {
		t.Fatalf("resumed %q", p)
	}
	in := from(bobChat, bob, r.clock.Now())
	in.Name, in.Handle = "Alice", "bob99"
	r.c.tool(replyTool, map[string]string{"text": "Bob"}, in)
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) < 2 || p[0] != "**You**: _Bob_" || p[1] != "_Pick your icon for this chapter._" {
		t.Errorf("after the name %q", p)
	}
}

// TestChatProfileTyped: on a chat with no buttons, each icon's caption
// is its key on the text menu, the menu lists them in order with the
// choice to keep the icon last, and a number typed is the icon of that
// place.
func TestChatProfileTyped(t *testing.T) {
	gm := chatvmtest.Build(t, chatvmtest.Options{Profile: true})
	png := tinyPNG(t)
	var icons []chatstory.Icon
	for i := range 12 {
		id := int32(100 + i)
		if i == 10 {
			id = 2 // the face the first chapter answers
		}
		icons = append(icons, chatstory.Icon{ID: id, Picture: fmt.Sprintf("icon/%d.png", id), PNG: png})
	}
	e, err := chatstory.New(gm.G, chatstory.Options{Code: gm.Bytes, Profile: gm.G.Profile(), Icons: [][]chatstory.Icon{icons}})
	if err != nil {
		t.Fatal(err)
	}
	st := engineStory("Chat", e)
	st.Picture, st.Drafts = chatPicture(e), true
	r := newRig(t, nil)
	r.caps.Edits, r.caps.Network = true, "signal"
	r.restartWith(map[string]*story.Story{"chat": st})
	r.storyDrafts(false)
	r.clock.advance(time.Minute)
	r.ops()
	r.reply("Alice", bobChat, bob)
	r.clock.advance(time.Minute)
	r.ops()
	r.reply("bob99", bobChat, bob)
	r.clock.advance(time.Minute)
	var captions []string
	menu := ""
	for _, o := range r.ops() {
		if o.Op != "post" {
			continue
		}
		if len(o.Images) == 1 { // the menu after the last picture's caption
			caption, rest, _ := strings.Cut(o.Text, "\n\n")
			captions, menu = append(captions, caption), rest
		}
	}
	var want, wantMenu []string
	for i := range 12 {
		k := string(rune('a' + i))
		want = append(want, "_"+k+"_")
		wantMenu = append(wantMenu, k+". ")
	}
	wantMenu = append(wantMenu, "m. ")
	if !slices.Equal(captions, want) {
		t.Fatalf("captions %q", captions)
	}
	lines := strings.Split(menu, "\n")
	if len(lines) != len(wantMenu) {
		t.Fatalf("menu %q", menu)
	}
	for i, l := range lines {
		if !strings.HasPrefix(l, wantMenu[i]) || (i < 12) != strings.HasSuffix(l, " "+want[i%12]) {
			t.Errorf("menu line %d %q", i, l)
		}
	}
	r.reply("11", bobChat, bob)
	r.clock.advance(time.Minute)
	posts := r.posts()
	r.reply("a", bobChat, bob)
	r.clock.advance(time.Minute)
	if posts = append(posts, r.posts()...); !slices.Contains(posts, "**Alice:** Nice hat") {
		t.Errorf("icon 11 not saved: %q", posts)
	}
}

// TestUnityChatProfile: read from a build, a chat game with a profile
// asks for the names first, and, its build holding no atlas to cut the
// icons from and no input field to say how long a name can be, leaves
// the icons out and takes names of any length, each with a note; from
// the cache too.
func TestUnityChatProfile(t *testing.T) {
	gm := chatvmtest.Build(t, chatvmtest.Options{Profile: true})
	files := chatFiles("Alice_Data", chattest.Options{})
	files["Alice_Data/Managed/"+chattest.Name+".dll"] = gm.Bytes
	root := t.TempDir()
	writeTree(t, root, map[string][]byte{"zipped/game.zip": zipTree(t, "Chat", files, true)})
	var out bytes.Buffer
	if code := playthrough([]string{"-runs", "2", filepath.Join(root, "zipped")}, &out, &out); code != 0 {
		t.Fatalf("playthrough: %d\n%s", code, out.String())
	}
	r := newRig(t, nil)
	for _, cached := range []bool{false, true} {
		vs, _ := scanFolder(filepath.Join(root, "zipped"))
		reads, hit := r.s.packageReads(vs, func() {})
		if hit != cached || len(reads) != 1 || reads[0].err != nil {
			t.Fatalf("cached %v: %v %+v", cached, hit, reads)
		}
		st := reads[0].st
		if !cached && !slices.ContainsFunc(st.Notes, func(n string) bool { return strings.Contains(n, "icon") }) {
			t.Errorf("no note on the icons: %q", st.Notes)
		}
		if st.Picture != nil {
			t.Error("pictures with no icons")
		}
		tu, err := st.Engine.Step(nil, story.EngineStart, story.Vars{})
		// The build's scenes hold no input field to say how long a name
		// can be: any length, with a note.
		if !cached && !slices.ContainsFunc(st.Notes, func(n string) bool { return strings.Contains(n, "typed name") }) {
			t.Errorf("no note on the names' length: %q", st.Notes)
		}
		if err != nil || tu.Input == nil || tu.Input.Max != 0 {
			t.Errorf("cached %v: first turn %+v, %v", cached, tu, err)
		}
	}
}

// iconsPackage is a folder holding a zipped build of the invented chat
// game with a profile and an atlas of icons, played through twice.
func iconsPackage(t *testing.T) string {
	t.Helper()
	gm := chatvmtest.Build(t, chatvmtest.Options{Profile: true})
	files := chatFiles("Alice_Data", chattest.Options{})
	files["Alice_Data/Managed/"+chattest.Name+".dll"] = gm.Bytes
	code := chaticontest.Code{Lists: [][]int32{{2, 1}, {3, 7}}, Name: "Icons"}
	files["Alice_Data/Managed/Icons.dll"] = code.Assembly()
	f := unitytest.File{Version: 17, Unity: "2017.4.40f1"}
	f.Add(1, 141, unitytest.BuildSettings())
	chaticontest.AddAtlas(&f, 2, code, []chaticontest.Sprite{
		{Name: "alice_cat", W: 2, H: 2}, {Name: "bob_dog", X: 2, Y: 1, W: 3, H: 2},
		{Name: "alice_fish", X: 6, Y: 2, W: 2, H: 2}, {Name: "bob_owl", X: 4, W: 1, H: 1},
	})
	files["Alice_Data/globalgamemanagers"] = f.Bytes()
	root := t.TempDir()
	writeTree(t, root, map[string][]byte{"zipped/game.zip": zipTree(t, "Chat", files, true)})
	var out bytes.Buffer
	if code := playthrough([]string{"-runs", "2", filepath.Join(root, "zipped")}, &out, &out); code != 0 {
		t.Fatalf("playthrough: %d\n%s", code, out.String())
	}
	return filepath.Join(root, "zipped")
}

// TestUnityChatIcons: read from a build with an atlas, a chat game with
// a profile offers each chapter's icons as pictures, named by their
// ids and opened through the story's Picture, from the cache too, once
// the engine is built again.
func TestUnityChatIcons(t *testing.T) {
	dir := iconsPackage(t)
	want := []string{"icon/1.png", "icon/2.png", "icon/3.png", "icon/7.png"}
	r := newRig(t, nil)
	for _, cached := range []bool{false, true} {
		vs, _ := scanFolder(dir)
		reads, hit := r.s.packageReads(vs, func() {})
		if hit != cached || len(reads) != 1 || reads[0].err != nil {
			t.Fatalf("cached %v: %v %+v", cached, hit, reads)
		}
		st := reads[0].st
		if slices.ContainsFunc(st.Notes, func(n string) bool { return strings.Contains(n, "icon") }) {
			t.Errorf("cached %v: a note on the icons: %q", cached, st.Notes)
		}
		if st.Picture == nil {
			t.Fatalf("cached %v: no pictures", cached)
		}
		for _, name := range want {
			b, err := st.Picture.Open(name)
			if err != nil {
				t.Fatalf("cached %v: %s: %v", cached, name, err)
			}
			if _, err := png.Decode(bytes.NewReader(b)); err != nil {
				t.Errorf("cached %v: %s: %v", cached, name, err)
			}
		}
		// a lazy engine lists its assets once built, as a picture opened waits for
		if pics, _ := st.Engine.Assets(); !slices.Equal(pics, want) {
			t.Errorf("cached %v: assets %q", cached, pics)
		}
		dog, _ := st.Picture.Open("icon/2.png")
		if m, err := png.Decode(bytes.NewReader(dog)); err != nil || m.Bounds().Dx() != 3 || m.Bounds().Dy() != 2 {
			t.Errorf("cached %v: icon 2 is %v, %v; want the atlas's 3x2", cached, m.Bounds(), err)
		}
		if _, err := st.Picture.Open("icon/9.png"); err == nil {
			t.Errorf("cached %v: an unknown icon opened", cached)
		}
	}
}

// storyDrafts is /story chat by bob in his chat, with or without buttons,
// on a network whose chats can play drafts.
func (r *rig) storyDrafts(buttons bool) toolResult {
	r.t.Helper()
	in := draftNets["signal"]
	ctx := from(bobChat, bob, r.clock.Now())
	ctx.Buttons = buttons
	ctx.Network, ctx.Edit, ctx.EditLimit, ctx.EditWindow, ctx.Styles = in.Network, in.Edit, in.EditLimit, in.EditWindow, in.Styles
	return r.c.tool(storyTool, map[string]string{"args": "chat"}, ctx)
}

// TestUnityChatNamesCached: a chat game read from the story cache, its
// engine built again from the package in the background, takes the
// reader's names from the chat network as one built fresh does: once
// the engine is built, only the icon is asked.
func TestUnityChatNamesCached(t *testing.T) {
	dir := iconsPackage(t)
	r := newRig(t, nil)
	r.caps.Edits, r.caps.Network = true, "signal"
	var st *story.Story
	for range 2 {
		vs, _ := scanFolder(dir)
		reads, hit := r.s.packageReads(vs, func() {})
		if len(reads) != 1 || reads[0].err != nil {
			t.Fatalf("%v %+v", hit, reads)
		}
		st = reads[0].st
	}
	if _, ok := st.Engine.(*lazyEngine); !ok {
		t.Fatalf("engine %T, want the cache's", st.Engine)
	}
	r.restartWith(map[string]*story.Story{"chat": st})
	r.storyNamed("chat", "Alice", "bob99")
	var posts []string
	for range 20 {
		r.clock.advance(time.Minute)
		for _, o := range r.ops() {
			if o.Op == "post" {
				posts = append(posts, o.Text)
			}
		}
		if slices.Contains(posts, "_Pick your icon for this chapter._") {
			break
		}
	}
	for _, p := range posts {
		if p != engineLoading && !strings.HasPrefix(p, "_") {
			t.Errorf("asked %q", posts)
			break
		}
	}
	if !slices.Contains(posts, "_Pick your icon for this chapter._") {
		t.Errorf("no icon asked: %q", posts)
	}
	if strings.Contains(r.logs.String(), namesHint) {
		t.Errorf("hinted at the permission:\n%s", r.logs)
	}
}
