package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// replyStory has one question whose choices are answered with the
// reader's own lines, apart from their listed words, and one whose
// reply is its listed words.
const replyStory = `:: Start
Bob, are you there?
[[Here^Yes, Alice, I'm here.|Next]]
[[Away^Sorry, I was out walking.|Next]]
[[Same^Same|Next]]

:: Next
Good to hear from you.
`

// TestTypedChoicePostsReply: a choice picked by typing (its letter, its
// listed words, or /pick) posts the reader's own line it is answered
// with, so no line of the story is missed, even one that is the
// choice's label, which a press shows on its button; typing that line
// itself posts it once only, as the reader's own message.
func TestTypedChoicePostsReply(t *testing.T) {
	cases := []struct {
		name, typed string
		pick        bool
		want        string // the reader's line posted, "" for none
	}{
		{"letter", "a", false, outboundLine("Yes, Alice, I'm here.")},
		{"capital letter", "B", false, outboundLine("Sorry, I was out walking.")},
		{"listed words", "away", false, outboundLine("Sorry, I was out walking.")},
		{"the line itself", "Yes, Alice, I'm here.", false, ""},
		{"/pick", "2", true, outboundLine("Sorry, I was out walking.")},
		{"its line is its label", "c", false, outboundLine("Same")},
		{"its label typed", "same", false, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newRig(t, nil)
			writeStory(t, filepath.Join(r.dir, "stories"), "reply", replyStory)
			r.restart(nil)
			r.story("reply", aliceDM, alice, false)
			r.clock.advance(time.Minute)
			r.ops()
			if c.pick {
				r.pick(c.typed, aliceDM, alice)
			} else {
				r.reply(c.typed, aliceDM, alice)
			}
			r.clock.advance(time.Minute)
			posts := r.posts()
			var mine []string
			for _, p := range posts {
				if strings.HasPrefix(p, "**You") {
					mine = append(mine, p)
				}
			}
			want := []string{}
			if c.want != "" {
				want = []string{c.want}
			}
			if !slices.Equal(append([]string{}, mine...), want) {
				t.Fatalf("the reader's lines %q, want %q (posts %q)", mine, want, posts)
			}
			if c.want != "" && (len(posts) < 2 || posts[0] != c.want || !strings.Contains(posts[1], "Good to hear from you.")) {
				t.Errorf("posts %q: want the reader's line, then the story's", posts)
			}
		})
	}
}

// namedStory names the speaker of its untagged lines with a
// StorySpeakers line that has no tag.
const namedStory = `:: StorySpeakers
: Alice
bob: Bob

:: Start
Hello, Bob.
<bob>Hi, Alice.</bob>
[[Wave|Next]]

:: Next
Nice to see you.
`

// TestPlainSpeakerNamed: the lines of the speaker StorySpeakers names
// with no tag are shown after that name in bold, as a tagged speaker's
// are, unless the DM shows a Telegram reply keyboard.
func TestPlainSpeakerNamed(t *testing.T) {
	for _, keyboard := range []bool{false, true} {
		var vars map[string]string
		if keyboard {
			vars = map[string]string{"STORY_KEYBOARD": "on"}
		}
		r := newRig(t, vars)
		writeStory(t, filepath.Join(r.dir, "stories"), "named", namedStory)
		r.restart(vars)
		ctx := from(aliceDM, alice, r.clock.Now())
		ctx.Buttons, ctx.Keyboard = keyboard, keyboard
		r.c.tool(storyTool, map[string]string{"args": "named"}, ctx)
		r.clock.advance(time.Minute)
		got := strings.Join(r.posts(), "|")
		hello := "Hello, Bob."
		if !keyboard {
			hello = "**Alice:** Hello, Bob."
		}
		if !strings.HasPrefix(got, hello+"|**Bob:** Hi, Alice.") || strings.Contains(got, "**Alice:** **") {
			t.Errorf("keyboard %v: posts %q", keyboard, got)
		}
	}
}

// pathsStory asks three questions in a row, whose choices are answered
// with a line of the reader's own that differs from the label, one that
// is the label, two lines, and none.
const pathsStory = `:: StorySpeakers
: Alice

:: Start
Bob, are you there?
[[Here^Yes, Alice, I'm here.|Two]]
[[Same^Same|Two]]

:: Two
Which way home?
[[Path^I'll take the path. See you there.|Three]]
[[Road|Three]]

:: Three
<<set $n to 1>>One more thing.
[[Bye^Bye!|End]]
[[Wave|End]]

:: End
Good night, Bob.
`

// TestTypedMatchesPressed: whichever choices are made, a chat that
// answers by typing letters is shown every line a chat that presses
// buttons is, a label the press marks ✓ included, in the same order.
func TestTypedMatchesPressed(t *testing.T) {
	spoken := func(posts []string) []string {
		var out []string
		for _, p := range posts {
			if line, _, ok := strings.Cut(p, "\n\n"); ok {
				p = line // the question, without its lettered choices
			}
			out = append(out, p)
		}
		return out
	}
	for mask := range 8 {
		run := func(press bool) []string {
			r := newRig(t, nil)
			writeStory(t, filepath.Join(r.dir, "stories"), "paths", pathsStory)
			r.restart(nil)
			r.story("paths", aliceDM, alice, press)
			var out []string
			var buttons []string
			for q := range 3 {
				r.clock.advance(time.Minute)
				for _, o := range r.ops() {
					if o.Op != "post" {
						continue
					}
					out = append(out, spoken([]string{o.Text})...)
					buttons = buttons[:0]
					for _, row := range o.Buttons {
						for _, b := range row {
							buttons = append(buttons, b.Data)
						}
					}
				}
				p := r.chatState(aliceDM).Play
				if p == nil || len(p.Choices) != 2 {
					t.Fatalf("mask %d question %d: no question (posts %q)", mask, q, out)
				}
				n := mask >> q & 1
				ch := p.Choices[n]
				if !press {
					r.reply(choiceLetter(n), aliceDM, alice)
					continue
				}
				if len(buttons) != 2 {
					t.Fatalf("mask %d question %d: buttons %q", mask, q, buttons)
				}
				r.press(buttons[n], aliceDM, alice)
				if ch.Reply != "" && fold(ch.Reply) == fold(ch.Text) {
					out = append(out, outboundLine(ch.Reply)) // the ✓ button shows it
				}
			}
			r.clock.advance(time.Hour)
			out = append(out, spoken(r.posts())...)
			return out
		}
		typed, pressed := run(false), run(true)
		end := func(s []string) []string { // the ending's notice differs with buttons
			if len(s) > 0 && strings.HasPrefix(s[len(s)-1], "— The End —") {
				return s[:len(s)-1]
			}
			return s
		}
		if !slices.Equal(end(typed), end(pressed)) {
			t.Errorf("mask %d:\n typed   %q\n pressed %q", mask, typed, pressed)
		}
	}
}

// TestInkOwnWordsStandForReply: in a compiled-ink story, a choice picked
// by its words, or by a message the model matches to it, posts no line
// of the reader's own where the reply is only the choice's text; one
// that says more is posted, as is any picked by a letter, a number or
// /pick. It holds after a restart from the cache too.
func TestInkOwnWordsStandForReply(t *testing.T) {
	coffee, tea := outboundLine("Coffee, please"), outboundLine("Tea!")
	cases := []struct {
		name, typed string
		pick        bool
		want        string // the reader's line posted, "" for none
	}{
		{"letter", "b", false, tea},
		{"letter in brackets", "(B)", false, tea},
		{"number", "2", false, tea},
		{"/pick", "b", true, tea},
		{"exact text", "tea", false, ""},
		{"the model's match", "something with leaves in it", false, ""},
		{"a fuller reply, letter", "a", false, coffee},
		{"a fuller reply, exact text", "coffee", false, coffee},
		{"a fuller reply, part of the text", "coff", false, coffee},
		{"a fuller reply, the model's match", "something with beans in it", false, coffee},
		{"a fuller reply, typed itself", "Coffee, please!", false, ""},
	}
	for _, cached := range []bool{false, true} {
		for _, c := range cases {
			t.Run(fmt.Sprintf("%s, cached %v", c.name, cached), func(t *testing.T) {
				r := newRig(t, nil)
				r.model = func(prompt string) string {
					if strings.Contains(prompt, "leaves") || strings.Contains(prompt, "(B)") {
						return `{"choice": 2}`
					}
					return `{"choice": 1}`
				}
				files := inkAPKFiles()
				files["assets/x/ink/talk-en.json"] = strings.ReplaceAll(files["assets/x/ink/talk-en.json"], "Tea, please", "Tea!")
				writeFiles(t, filepath.Join(r.dir, "stories", "garden"), map[string]string{"garden.apks": splitPackage(t, files, false)})
				r.restart(nil)
				if cached {
					r.restart(nil)
				}
				r.story("garden_en", aliceDM, alice, false)
				l, ok := r.s.stories["garden_en"].Engine.(*lazyEngine)
				if !ok {
					t.Fatal("no lazy engine")
				}
				if _, err := l.wait(); err != nil {
					t.Fatal(err)
				}
				open := func() bool {
					r.s.mu.Lock()
					defer r.s.mu.Unlock()
					p := r.s.chats[aliceDM].Play
					return p != nil && p.Open && len(p.Choices) == 2
				}
				for n := 0; !open(); n++ {
					if n > 60 {
						t.Fatal("no question")
					}
					r.clock.advance(time.Minute)
				}
				r.posts()
				if c.pick {
					r.pick(c.typed, aliceDM, alice)
				} else {
					r.reply(c.typed, aliceDM, alice)
				}
				r.waitAsked(aliceDM)
				r.clock.advance(time.Minute)
				posts := r.posts()
				got := ""
				for _, p := range posts {
					if strings.HasPrefix(p, "**You") {
						got += p
					}
				}
				if got != c.want {
					t.Errorf("the reader's line %q, want %q (posts %q)", got, c.want, posts)
				}
				if open() || len(posts) == 0 || got != "" && len(posts) < 2 {
					t.Errorf("the story didn't go on: %q", posts)
				}
			})
		}
	}
}
