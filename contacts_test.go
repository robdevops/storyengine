package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/story"
)

// knowing is keeping with the contacts people.
type knowing struct {
	keeping
	people *[]story.Contact
}

func (k knowing) Contacts([]byte, int) []story.Contact { return *k.people }

// widePNG is a picture all of c, wider than high.
func widePNG(c color.Color) []byte {
	m := image.NewRGBA(image.Rect(0, 0, 9, 6))
	for i := range 54 {
		m.Set(i%9, i/9, c)
	}
	var b bytes.Buffer
	png.Encode(&b, m)
	return b.Bytes()
}

// TestContactsSwap: where the chat can swap a post's picture, /story
// profile is one post, of all the contacts or, by its buttons, one: each
// page of a long profile, whose every line is there. Its buttons are of
// the contact, whatever their place or name is by then.
func TestContactsSwap(t *testing.T) {
	r := &swapRig{rig: newRig(t, nil)}
	r.caps = addon.Capability{EditImages: true}
	people := []story.Contact{{Ref: "a", Name: "Alice", Status: "In the garden", Picture: "red.png"}, {Name: "Bob", Picture: "blue.png"}, {Name: "Alice Brown"}}
	for i := range 80 {
		people[1].Items = append(people[1].Items, story.ContactItem{N: i + 1, Kind: "link", Title: fmt.Sprintf("Page %02d of the diary", i)})
	}
	turn := oneTurn{&chainEngine{version: 1}, story.Result{Lines: []string{"Hi"}, Choices: []story.Link{{Text: "Go", Target: story.EngineChoice(0)}}}}
	st := engineStory("Chat", knowing{keeping{turn}, &people})
	st.Picture = &story.Picture{Open: func(name string) ([]byte, error) {
		return widePNG(map[string]color.Color{"red.png": color.RGBA{250, 0, 0, 255}, "blue.png": color.RGBA{0, 0, 250, 255}}[name]), nil
	}, Slow: true}
	r.restartWith(map[string]*story.Story{"chat": st})
	r.story("chat", aliceDM, alice, true)
	r.clock.advance(time.Minute)
	r.ops()
	before := *r.playOf(aliceDM)
	ask := func(args string) outboxOp {
		t.Helper()
		res := r.c.tool(storyTool, map[string]string{"args": args}, r.context(true))
		r.clock.advance(time.Minute)
		ops := r.ops()
		if len(res.Content) != 0 || len(ops) != 1 || ops[0].Op != "post" || len(ops[0].Images) != 1 {
			t.Fatalf("%s: %+v, %d ops", args, res.Content, len(ops))
		}
		return ops[0]
	}
	const all, foot = "Alice, Bob, Alice Brown", ", Contacts"
	list := ask("profile")
	if list.Text != "**Contacts**" || labelsOf(list) != all {
		t.Errorf("the list: %q, %q", list.Text, labelsOf(list))
	}
	b, _ := base64.StdEncoding.DecodeString(list.Images[0].Data)
	m, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if a, _, _, _ := m.At(faceGap+faceSide/2, faceGap+faceSide/2).RGBA(); a < 0xe000 {
		t.Error("the first face isn't Alice's")
	}
	if _, _, a, _ := m.At(2*faceGap+faceSide*3/2, faceGap+faceSide/2).RGBA(); a < 0xe000 {
		t.Error("the second face isn't Bob's")
	}
	one := r.tap(list, "Alice")
	if one.Post != list.ID || one.Text != "**Alice**\nIn the garden" || labelsOf(one) != "*Alice, Bob, Alice Brown"+foot || one.Images[0].Data == list.Images[0].Data {
		t.Errorf("Alice: %q, %q", one.Text, labelsOf(one))
	}
	if ops, _ := r.tapData(r.data(one, "Alice"), true); len(ops) != 0 {
		t.Errorf("the one shown: %d ops", len(ops))
	}
	if o := r.tap(one, "Alice Brown"); o.Text != "**Alice Brown**" || o.Images[0].Data != list.Images[0].Data {
		t.Errorf("no picture: %q", o.Text)
	}
	var read []string
	o := r.tap(one, "Bob")
	for page := 0; ; page++ {
		seen := map[string]bool{}
		for _, row := range o.Buttons {
			for _, b := range row {
				if seen[b.Data] || len(b.Data) > 64 {
					t.Errorf("page %d: the data %q", page, b.Data)
				}
				seen[b.Data] = true
			}
		}
		if n := captionLen(o.Text); n > maxViewText {
			t.Errorf("page %d is %d long", page, n)
		}
		if ops, _ := r.tapData(r.data(o, "Bob"), true); len(ops) != 0 {
			t.Errorf("page %d, Bob again: %d ops", page, len(ops))
		}
		read = append(read, o.Text)
		if !strings.Contains(labelsOf(o), nextArrow) {
			break
		}
		o = r.tap(o, nextArrow)
	}
	if got := strings.Join(read, "\n"); len(read) != 3 || strings.ReplaceAll(got, "\n", "") != strings.ReplaceAll(profileText(people[1]), "\n", "") || !strings.Contains(labelsOf(o), backArrow) {
		t.Errorf("Bob's %d pages: %q", len(read), got)
	}
	if o = r.tap(o, "Contacts"); o.Text != list.Text || labelsOf(o) != all {
		t.Errorf("back: %q, %q", o.Text, labelsOf(o))
	}

	// Another is met, Alice renamed, and the chat's swap posts dropped.
	people = append([]story.Contact{{Name: "Bob White"}}, people...)
	people[1].Name = "Alice Green"
	if o := r.tap(list, "Alice"); !strings.HasPrefix(o.Text, "**Alice Green**") || labelsOf(o) != "Bob White, *Alice Green, Bob, Alice Brown"+foot {
		t.Errorf("after another: %q, %q", o.Text, labelsOf(o))
	}
	if o := ask("profile bob"); o.Text != read[0] || !strings.Contains(labelsOf(o), "*Bob") {
		t.Errorf("by name: %q, %q", o.Text, labelsOf(o))
	}
	r.s.mu.Lock()
	r.s.chats[aliceDM].Swaps = nil
	r.s.mu.Unlock()
	if ops, said := r.tapData(r.data(list, "Bob"), true); said != "" || len(ops) != 1 || ops[0].Op != "post" || ops[0].Text != read[0] {
		t.Errorf("a post not known: %q, %d ops", said, len(ops))
	}
	people = people[:1]
	if _, said := r.tapData(r.data(list, "Bob"), true); said != outOfDate {
		t.Errorf("not met: %q", said)
	}
	if after := r.playOf(aliceDM); after.Step != before.Step || after.Open != before.Open || after.AskPost != before.AskPost {
		t.Error("the play changed")
	}

	// As before: nobody has a picture, too many for the chat's buttons,
	// or a chat that can't swap.
	typed := func(why string, c callContext) {
		t.Helper()
		res := r.c.tool(storyTool, map[string]string{"args": "profile"}, c)
		if ops := r.ops(); len(ops) != 0 || !strings.Contains(words(res), "/story profile NAME shows one.") {
			t.Errorf("%s: %q, %d ops", why, words(res), len(ops))
		}
	}
	typed("no picture", r.context(true))
	people[0].Picture = "red.png"
	typed("no swap", r.context(false))
	for i := range 25 {
		people = append(people, story.Contact{Name: fmt.Sprint("Bob ", i)})
	}
	c := r.context(true)
	c.MaxButtons, c.ButtonRows = 25, 5
	typed("too many", c)
}

// TestCaptionPages: a line too long for a page goes on in the next.
func TestCaptionPages(t *testing.T) {
	text := "**Bob**\n" + strings.Repeat("é🌾", 700) + "\nEnd"
	pages := captionPages(text)
	for _, p := range pages {
		if n := captionLen(p); n > maxViewText {
			t.Errorf("a page is %d long", n)
		}
	}
	if got := strings.ReplaceAll(strings.Join(pages, ""), "\n", ""); got != strings.ReplaceAll(text, "\n", "") {
		t.Errorf("%d pages lose text", len(pages))
	}
	if got := captionPages("**Bob**"); len(got) != 1 || got[0] != "**Bob**" {
		t.Errorf("%q", got)
	}
}
