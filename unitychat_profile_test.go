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
	if p := r.posts(); !slices.Equal(p, []string{"**You**: Alice Liddel", "Your screen name? …\n" + typeHint}) {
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
	if !slices.Equal(got, []string{"**You**: bob99 0", "_Pick your icon for this chapter._ 0", "_a_ 1", "_b_ 1"}) {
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
		!slices.Contains(lines, "**bob99**: Yes Alice") {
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

// storyNamed is /story args by bob, on a chat with buttons, his chat
// network giving name and handle (the names and handles add-on
// permissions).
func (r *rig) storyNamed(args, name, handle string) toolResult {
	r.t.Helper()
	return r.storyNamedHow(args, name, handle, true)
}

// storyNamedHow is storyNamed, with buttons or not.
func (r *rig) storyNamedHow(args, name, handle string, buttons bool) toolResult {
	r.t.Helper()
	in := draftNets["signal"]
	ctx := from(bobChat, bob, r.clock.Now())
	ctx.Buttons, ctx.Name, ctx.Handle = buttons, name, handle
	ctx.Network, ctx.Edit, ctx.EditLimit, ctx.EditWindow, ctx.Styles = in.Network, in.Edit, in.EditLimit, in.EditWindow, in.Styles
	return r.c.tool(storyTool, map[string]string{"args": args}, ctx)
}

// replyNamed is text typed by bob, his chat network giving name and
// handle.
func (r *rig) replyNamed(text, name, handle string) {
	r.t.Helper()
	in := from(bobChat, bob, r.clock.Now())
	in.Name, in.Handle = name, handle
	r.c.tool(replyTool, map[string]string{"text": text}, in)
}

// namesHint and handlesHint are in the log's line saying the names
// permission would give the reader's display name, and the handles
// permission their username.
const (
	namesHint   = `"names" permission`
	handlesHint = `"handles" permission`
)

// The name questions as posted: with nothing to offer, and offering an
// answer by its button.
const (
	askedName   = "Your name? …\n" + typeHint
	offeredName = "Your name? …\n" + offerHint
)

// chapterLines plays the first chapter on from ops, at its icon
// question, picking the second icon and then "Yes": its posts and
// edits.
func (r *rig) chapterLines(ops []outboxOp) []string {
	r.t.Helper()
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
	return lines
}

// marked reports whether ops mark a question's buttons with label alone.
func marked(ops []outboxOp, label string) bool {
	return slices.ContainsFunc(ops, func(o outboxOp) bool {
		return o.Op == "buttons" && len(o.Buttons) == 1 && len(o.Buttons[0]) == 1 && o.Buttons[0][0].Label == label
	})
}

// TestChatNamesGiven: where the chat network gives the reader's names,
// the chat game still asks the name, offering as a button the first
// word of the display name, cleaned as a typed answer is; the username
// is the screen name, its underscores kept but at its ends, and not
// asked. Pressed, the button answers, and is marked so. Nothing hints at
// the permission, and no name reaches the log.
func TestChatNamesGiven(t *testing.T) {
	r, _ := namedRig(t)
	r.storyNamed("chat", "  *Alice* Liddell-Smith ", "_bob_99_")
	r.clock.advance(time.Minute)
	ops := r.ops()
	if got := postsOf(ops); !slices.Equal(got, []string{offeredName}) {
		t.Fatalf("asked %q", got)
	}
	r.clock.advance(time.Minute)
	ops = r.answer(bobChat, ops, "Alice")
	if got := postsOf(ops); len(got) < 2 || got[0] != "**You**: Alice" || got[1] != "_Pick your icon for this chapter._" {
		t.Fatalf("after the name %q", got)
	}
	if !marked(ops, "✓ Alice") {
		t.Errorf("the name's button not marked: %+v", ops)
	}
	lines := r.chapterLines(ops)
	if !slices.Contains(lines, "**Alice:** Alice waves") || !slices.Contains(lines, "**bob_99**: Yes Alice") {
		t.Errorf("the chapter %q", lines)
	}
	if l := r.logs.String(); strings.Contains(l, namesHint) || strings.Contains(l, handlesHint) {
		t.Errorf("hinted at a permission:\n%s", r.logs)
	}
	if strings.Contains(r.logs.String(), "Liddell") || strings.Contains(r.logs.String(), "bob_99") {
		t.Errorf("a name reached the log:\n%s", r.logs)
	}
}

// TestChatNamesTypedOver: a name typed over the button offered is the
// name, and the button shows it was answered, the button of an earlier
// asking pointing to the latest; with no username, the
// screen name is the display name's first word, cut to twelve.
func TestChatNamesTypedOver(t *testing.T) {
	r, _ := namedRig(t)
	r.storyNamed("chat", "Bobbington-Smythe Jones", "")
	r.clock.advance(time.Minute)
	ops := r.ops()
	pressing(t, ops, "Bobbington-S")
	// Asked again, the earlier asking's button points to the new one.
	r.storyNamed("", "Bobbington-Smythe Jones", "")
	r.clock.advance(time.Minute)
	if ops = r.ops(); !marked(ops, "↓ Asked again below") || !slices.Contains(postsOf(ops), "Your name? …\n"+offerHint) {
		t.Errorf("asked again %+v", ops)
	}
	r.replyNamed("Alice", "Bobbington-Smythe Jones", "")
	r.clock.advance(time.Minute)
	ops = r.ops()
	if got := postsOf(ops); len(got) < 2 || got[0] != "**You**: Alice" || got[1] != "_Pick your icon for this chapter._" {
		t.Fatalf("after the name %q", got)
	}
	if !marked(ops, "✓ Alice") {
		t.Errorf("the name's button not marked: %+v", ops)
	}
	lines := r.chapterLines(ops)
	if !slices.Contains(lines, "**Alice:** Alice waves") || !slices.Contains(lines, "**Bobbington-S**: Yes Alice") {
		t.Errorf("the chapter %q", lines)
	}
}

// TestChatNamesLetter: on a chat with no buttons, the name offered is a
// text menu's one choice, a, which typed answers with it; anything else
// typed is the name.
func TestChatNamesLetter(t *testing.T) {
	for _, c := range []struct{ typed, want string }{{"A", "Bob"}, {" a ", "Bob"}, {"Alice", "Alice"}} {
		r, _ := namedRig(t)
		r.storyNamedHow("chat", "Bob Jones", "", false)
		r.clock.advance(time.Minute)
		if got := r.posts(); !slices.Equal(got, []string{"Your name? …\n\na. Bob\n" + offerLetterHint}) {
			t.Fatalf("asked %q", got)
		}
		r.replyNamed(c.typed, "Bob Jones", "")
		r.clock.advance(time.Minute)
		if got := r.posts(); len(got) < 2 || got[0] != "**You**: "+c.want || got[1] != "_Pick your icon for this chapter._" {
			t.Errorf("%q: after the name %q", c.typed, got)
		}
		kept, _ := r.playOf(bobChat).Vars[chatstory.Kept].(string)
		if !strings.Contains(kept, `"s:`+c.want+`"`) || !strings.Contains(kept, `"s:Bob"`) {
			t.Errorf("%q: saved %s", c.typed, kept)
		}
	}
}

// TestChatNamesHint: with no names given, the names are asked as
// before, offering none, and the log says once, in one line, that the
// names and handles permissions would give them.
func TestChatNamesHint(t *testing.T) {
	r, _ := namedRig(t)
	r.storyDrafts(true)
	r.clock.advance(time.Minute)
	if p := r.posts(); !slices.Equal(p, []string{askedName}) {
		t.Fatalf("asked %q", p)
	}
	r.reply("Alice", bobChat, bob)
	r.clock.advance(time.Minute)
	if p := r.posts(); !slices.Equal(p, []string{"**You**: Alice", "Your screen name? …\n" + typeHint}) {
		t.Fatalf("after the name %q", p)
	}
	r.reply("bob99", bobChat, bob)
	r.clock.advance(time.Minute)
	l := r.logs.String()
	if n, h := strings.Count(l, namesHint), strings.Count(l, handlesHint); n != 1 || h != 1 || hintLines(l) != 1 {
		t.Errorf("%d names hints, %d handles hints:\n%s", n, h, r.logs)
	}
}

// hintLines counts the log's lines naming either permission.
func hintLines(log string) int {
	return len(slices.DeleteFunc(strings.Split(log, "\n"), func(l string) bool {
		return !strings.Contains(l, namesHint) && !strings.Contains(l, handlesHint)
	}))
}

// TestChatNamesHintEach: the log's one line names only the permission
// whose name is missing: handles, with a display name but no username,
// the screen name then that name's first word; names, with a username
// but no display name, the name then asked with none to offer. Neither
// line names the reader.
func TestChatNamesHintEach(t *testing.T) {
	for _, c := range []struct {
		name, handle, want, not, asked string
	}{
		{"Alice Liddell", "", handlesHint, namesHint, offeredName},
		{"", "bob99", namesHint, handlesHint, askedName},
	} {
		r, _ := namedRig(t)
		r.storyNamed("chat", c.name, c.handle)
		r.clock.advance(time.Minute)
		if got := postsOf(r.ops()); !slices.Equal(got, []string{c.asked}) {
			t.Fatalf("%q %q: asked %q", c.name, c.handle, got)
		}
		r.storyNamed("", c.name, c.handle)
		r.clock.advance(time.Minute)
		r.ops()
		l := r.logs.String()
		if strings.Count(l, c.want) != 1 || strings.Contains(l, c.not) || hintLines(l) != 1 {
			t.Errorf("%q %q: hints\n%s", c.name, c.handle, l)
		}
		if strings.Contains(l, "Liddell") || strings.Contains(l, "bob99") {
			t.Errorf("a name reached the log:\n%s", l)
		}
	}
}

// TestChatNamesHintHandlesFirst: a missing username, logged first,
// doesn't use up the names line: a later reader with no display name
// still gets it, and each line is logged once.
func TestChatNamesHintHandlesFirst(t *testing.T) {
	r, _ := namedRig(t)
	r.storyNamed("chat", "Alice Liddell", "")
	r.clock.advance(time.Minute)
	r.storyNamed("", "Alice Liddell", "")
	r.clock.advance(time.Minute)
	r.ops()
	if l := r.logs.String(); strings.Count(l, handlesHint) != 1 || strings.Contains(l, namesHint) {
		t.Fatalf("after a display name with no username:\n%s", l)
	}
	in := draftNets["signal"]
	ctx := from(aliceDM, alice, r.clock.Now())
	ctx.Buttons, ctx.Handle = true, "alice99"
	ctx.Network, ctx.Edit, ctx.EditLimit, ctx.EditWindow, ctx.Styles = in.Network, in.Edit, in.EditLimit, in.EditWindow, in.Styles
	r.c.tool(storyTool, map[string]string{"args": "chat"}, ctx)
	r.clock.advance(time.Minute)
	r.ops()
	l := r.logs.String()
	if n, h := strings.Count(l, namesHint), strings.Count(l, handlesHint); n != 1 || h != 1 || hintLines(l) != 2 {
		t.Errorf("%d names hints, %d handles hints:\n%s", n, h, l)
	}
}

// TestChatNamesResume: a play saved at either name question, asked
// with nothing to offer, asks it again once resumed by a reader whose
// chat network gives names, offering the answer: at the name, the
// display name's first word, the username then the screen name; at the
// screen name, the username, else that word.
func TestChatNamesResume(t *testing.T) {
	r, st := namedRig(t)
	r.storyDrafts(true)
	r.clock.advance(time.Minute)
	r.ops()
	r.restartWith(map[string]*story.Story{"chat": st})
	r.storyNamed("", "Alice Liddell", "bob99")
	r.clock.advance(time.Minute)
	ops := r.ops()
	if p := postsOf(ops); !slices.Contains(p, offeredName) {
		t.Fatalf("resumed %q", p)
	}
	ops = r.answer(bobChat, ops, "Alice")
	if p := postsOf(ops); len(p) < 2 || p[0] != "**You**: Alice" || p[1] != "_Pick your icon for this chapter._" {
		t.Errorf("after the name %q", p)
	}
	if lines := r.chapterLines(ops); !slices.Contains(lines, "**bob99**: Yes Alice") {
		t.Errorf("the chapter %q", lines)
	}

	r, st = namedRig(t)
	r.storyDrafts(true)
	r.clock.advance(time.Minute)
	r.reply("Bob", bobChat, bob)
	r.clock.advance(time.Minute)
	r.ops()
	r.restartWith(map[string]*story.Story{"chat": st})
	r.storyNamed("", "Alice Liddell", "")
	r.clock.advance(time.Minute)
	ops = r.ops()
	if p := postsOf(ops); !slices.Contains(p, "Your screen name? …\n"+offerHint) {
		t.Fatalf("resumed at the screen name %q", p)
	}
	ops = r.answer(bobChat, ops, "Alice")
	if lines := r.chapterLines(ops); !slices.Contains(lines, "**Alice:** Bob waves") || !slices.Contains(lines, "**Alice**: Yes Alice") {
		t.Errorf("the chapter %q", lines)
	}
}

// TestChatNamesOfferRestart: the answer a name question offers is kept
// with the play, so that after a restart, before the reader's chat
// network gives their names again, its button still answers with it,
// and so does a typed a on a chat with no buttons.
func TestChatNamesOfferRestart(t *testing.T) {
	r, st := namedRig(t)
	r.storyNamed("chat", "Bob Jones", "")
	r.clock.advance(time.Minute)
	ops := r.ops()
	if got := postsOf(ops); !slices.Equal(got, []string{offeredName}) {
		t.Fatalf("asked %q", got)
	}
	r.restartWith(map[string]*story.Story{"chat": st})
	ops = r.answer(bobChat, ops, "Bob")
	if got := postsOf(ops); len(got) < 1 || got[0] != "**You**: Bob" {
		t.Errorf("pressed after a restart %q", got)
	}

	r, st = namedRig(t)
	r.storyNamedHow("chat", "Bob Jones", "", false)
	r.clock.advance(time.Minute)
	if got := r.posts(); !slices.Equal(got, []string{"Your name? …\n\na. Bob\n" + offerLetterHint}) {
		t.Fatalf("asked %q", got)
	}
	r.restartWith(map[string]*story.Story{"chat": st})
	in := from(bobChat, bob, r.clock.Now()) // a reply the chat network gives no names with
	r.c.tool(replyTool, map[string]string{"text": "a"}, in)
	r.clock.advance(time.Minute)
	if got := r.posts(); len(got) < 1 || got[0] != "**You**: Bob" {
		t.Errorf("typed a after a restart %q", got)
	}
}

// TestChatNamesHandleCut: a username cut to the game's name length
// keeps no "_" at its end, as the screen name taken unasked and as
// the one offered when a play saved at the screen name is resumed.
func TestChatNamesHandleCut(t *testing.T) {
	r, _ := namedRig(t)
	r.storyNamed("chat", "Alice", "abcdefghijk_lm")
	r.clock.advance(time.Minute)
	ops := r.answer(bobChat, r.ops(), "Alice")
	if lines := r.chapterLines(ops); !slices.Contains(lines, "**abcdefghijk**: Yes Alice") {
		t.Errorf("the chapter %q", lines)
	}

	r, st := namedRig(t)
	r.storyDrafts(true)
	r.clock.advance(time.Minute)
	r.reply("Bob", bobChat, bob)
	r.clock.advance(time.Minute)
	r.ops()
	r.restartWith(map[string]*story.Story{"chat": st})
	r.storyNamed("", "Alice", "abcdefghijk_lm")
	r.clock.advance(time.Minute)
	ops = r.ops()
	if p := postsOf(ops); !slices.Contains(p, "Your screen name? …\n"+offerHint) {
		t.Fatalf("resumed at the screen name %q", p)
	}
	ops = r.answer(bobChat, ops, "abcdefghijk")
	if got := postsOf(ops); len(got) < 1 || got[0] != "**You**: abcdefghijk" {
		t.Errorf("after the screen name %q", got)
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
// the engine is built, the name is asked, offering the display name's
// first word, and then the icon, the screen name not asked.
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
	r.storyNamed("chat", "Alice Liddell", "bob99")
	var ops []outboxOp
	for range 20 {
		r.clock.advance(time.Minute)
		ops = append(ops, r.ops()...)
		if slices.Contains(postsOf(ops), offeredName) {
			break
		}
	}
	if got := slices.DeleteFunc(postsOf(ops), func(p string) bool { return p == "_"+engineLoading+"_" }); !slices.Equal(got, []string{offeredName}) {
		t.Fatalf("asked %q", got)
	}
	ops = r.answer(bobChat, ops, "Alice")
	if got := postsOf(ops); len(got) < 2 || got[0] != "**You**: Alice" || got[1] != "_Pick your icon for this chapter._" {
		t.Errorf("after the name %q", got)
	}
	if l := r.logs.String(); strings.Contains(l, namesHint) || strings.Contains(l, handlesHint) {
		t.Errorf("hinted at a permission:\n%s", r.logs)
	}
}

// TestChatNamedByKeyboard: with Telegram's reply keyboard in use, where
// other stories' lines have no name, a chat game's partner is still
// named, as the bot posts the player's lines too; the questions before
// a chapter are nobody's.
func TestChatNamedByKeyboard(t *testing.T) {
	r, _ := namedRig(t)
	r.s.cfg.Keyboard = true
	ctx := func() callContext {
		in := draftNets["signal"]
		c := from(bobChat, bob, r.clock.Now())
		c.Buttons, c.Keyboard, c.Name, c.Handle = true, true, "Bob", "bob99"
		c.Network, c.Edit, c.EditLimit, c.EditWindow, c.Styles = in.Network, in.Edit, in.EditLimit, in.EditWindow, in.Styles
		return c
	}
	r.c.tool(storyTool, map[string]string{"args": "chat"}, ctx())
	r.clock.advance(time.Minute)
	ops := r.ops()
	if got := postsOf(ops); len(got) != 1 || !strings.HasPrefix(got[0], "Your name?") {
		t.Fatalf("asked %q", got)
	}
	r.c.tool(replyTool, map[string]string{"text": "Bob"}, ctx())
	r.clock.advance(time.Minute)
	r.c.tool(replyTool, map[string]string{"text": "b"}, ctx())
	r.clock.advance(time.Minute)
	if p := r.playOf(bobChat); p == nil || !p.Keyboard {
		t.Fatalf("no keyboard in the play %+v", p)
	}
	if got := postsOf(r.ops()); !slices.Contains(got, "**Alice:** Hi Alice") {
		t.Errorf("the chapter %q", got)
	}
}
