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
	"github.com/robdevops/storyengine/internal/chatstory"
	"github.com/robdevops/storyengine/internal/chatvm/chatvmtest"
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
	e, err := chatstory.New(gm.G, chatstory.Options{Code: gm.Bytes, Profile: gm.G.Profile(), Icons: [][]chatstory.Icon{
		{{ID: 1, Picture: "icon/1.png", PNG: png}, {ID: 2, Picture: "icon/2.png", PNG: png}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	st := engineStory("Chat", e)
	st.Picture, st.Drafts = chatPicture(e), true
	r := newRig(t, nil)
	r.restartWith(map[string]*story.Story{"chat": st})
	r.s.mu.Lock()
	r.s.draftCaps = func(string) bool { return true }
	r.s.mu.Unlock()
	r.story("chat", bobChat, bob, true)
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
	if !slices.Equal(got, []string{"**You**: _bob99_ 0", "_Pick your icon for this chapter._ 0", "_1_ 1", "_2_ 1"}) {
		t.Fatalf("the icons %q", got)
	}
	r.clock.advance(time.Minute)
	ops = r.answer(bobChat, ops, "2")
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

// TestUnityChatProfile: read from a build, a chat game with a profile
// asks for the names first, and, its build holding no atlas to cut the
// icons from, leaves the icons out with a note; from the cache too.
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
		reads, hit := r.s.packageReads(vs)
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
		if err != nil || tu.Input == nil || tu.Input.Max != chatstory.NameLength {
			t.Errorf("cached %v: first turn %+v, %v", cached, tu, err)
		}
	}
}
