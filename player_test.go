package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/storyengine/story"
)

// TestPlayerLines: a line of StorySettings' player speaker is posted as
// the reader's own, "**You**: " and plain, with no "typing…" before it,
// once the line before has been read, as any line; the line after it waits only the
// pace's First, as after a pick. One just before a choice is posted on its own, not as the
// question.
func TestPlayerLines(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "you", `:: StorySettings
player speaker: me

:: StorySpeakers
bob: Bob

:: Start
<bob>Hi. I have been waiting at the gate since the rain began.</bob>
<me>Hello, Bob.</me>
<bob>Ready?</bob>
<me>Nearly.</me>
[[Go|End]]
[[Wait|End]]

:: End
Done.
`)
	r.restart(nil)
	r.story("you", aliceDM, alice, false)
	var posts []string
	var at []int // tenths of a second
	since := 0   // typing ops since the tick of the last post, which may type the line after it
	for i := 0; i < 600 && len(posts) < 5; i++ {
		before := r.typing
		r.clock.advance(100 * time.Millisecond)
		p := r.posts()
		if len(p) == 0 {
			since += r.typing - before
		}
		for _, x := range p {
			if (x == "**You**: Hello, Bob." || x == "**You**: Nearly.") && since != 0 {
				t.Errorf("typing before %q", x)
			}
			at = append(at, i+1)
		}
		if len(p) > 0 {
			since = 0
		}
		posts = append(posts, p...)
	}
	if len(posts) < 5 || !slices.Equal(posts[:4], []string{"**Bob:** Hi. I have been waiting at the gate since the rain began.", "**You**: Hello, Bob.", "**Bob:** Ready?", "**You**: Nearly."}) {
		t.Fatalf("posted %q", posts)
	}
	for _, i := range []int{1, 3} {
		read := r.s.pause(story.DefaultTiming, posts[i-1])
		if got := time.Duration(at[i]-at[i-1]) * 100 * time.Millisecond; got < read || got > read+100*time.Millisecond {
			t.Errorf("player line %q %v after the line before, which takes %v to read", posts[i], got, read)
		}
	}
	// "**Bob:** Ready?" after the reader's line: the pace's First, as
	// after a pick.
	if want := int(story.DefaultTiming.First / (100 * time.Millisecond)); at[2]-at[1] > want+1 {
		t.Errorf("the line after a player line waits %d tenths, want at most %d", at[2]-at[1], want+1)
	}
	if posts[4] != "a. _Go_\nb. _Wait_" {
		t.Errorf("question %q", posts[4])
	}
}

func TestTelegramOutgoingPictureCaption(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "picture", `:: StorySettings
player speaker: me

:: Start
<<img a.png>><me>Here is the garden.</me>
`)
	r.restart(nil)
	r.s.mu.Lock()
	r.s.stories["picture"].Picture = &story.Picture{Open: func(string) ([]byte, error) {
		return []byte(pngA), nil
	}}
	r.s.mu.Unlock()
	ctx := from(aliceDM, alice, r.clock.Now())
	ctx.Network, ctx.Buttons, ctx.Keyboard = "telegram", true, true
	r.c.tool(storyTool, map[string]string{"args": "picture"}, ctx)
	r.clock.advance(time.Minute)
	ops := r.ops()
	if !slices.ContainsFunc(ops, func(op outboxOp) bool {
		return len(op.Images) == 1 && len(op.Keyboard) == 0 && op.Text == "**You**: Here is the garden."
	}) {
		t.Fatal("outgoing picture missing its You caption")
	}
}

// TestSentLineCaptionsPicture: a picture of the reader's own right after a
// line they sent themselves has that line as its caption, "**You**:"
// before it; any other of theirs with no words has "**You**:" alone.
func TestSentLineCaptionsPicture(t *testing.T) {
	for _, c := range []struct {
		name, body string
		send       []string
		keyboard   bool
		want       string
	}{
		{"sent", "Where?\n<me>By the kiosk.</me>\n<me><<img a.png>></me>", []string{"By the kiosk."}, true, "**You**: By the kiosk."},
		{"a line between", "Where?\n<me>By the kiosk.</me>\nIs the gate shut?\n<me><<img a.png>></me>", []string{"By the kiosk."}, true, "**You**:"},
		{"a wait between", "Where?\n<me>By the kiosk.</me>\n[[delay 130s|Later]]\n\n:: Later\n<me><<img a.png>></me>", []string{"By the kiosk."}, true, "**You**:"},
		{"posted for them", "Where?\n<me>By the kiosk.</me>\n<me><<img a.png>></me>", nil, false, "**You**:"},
		{"only the first", "Where?\n<me>By the kiosk.</me>\n<me><<img a.png>></me>\n<me><<img a.png>></me>", []string{"By the kiosk."}, true, "**You**: By the kiosk.|**You**:"},
		{"a typed answer between", "Where?\n<me>By the kiosk.</me>\n<<textinput $name \"[[Go on|Two]]\">>\n\n:: Two\n<me><<img a.png>></me>\nBye.", []string{"By the kiosk.", "Alice"}, true, "**You**:"},
		{"a picture picked", "Where?\n<me>By the kiosk.</me>\n[[📷|Show]]\n[[Leave|Go]]\n\n:: Go\nBye.\n\n:: Show\n<me><<img a.png>></me>", []string{"By the kiosk.", "📷"}, true, "**You**: By the kiosk."},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := newRig(t, nil)
			writeStory(t, filepath.Join(r.dir, "stories"), "kiosk", ":: StorySettings\nplayer speaker: me\n\n:: Start\n"+c.body+"\n")
			r.restart(nil)
			r.s.mu.Lock()
			r.s.stories["kiosk"].Picture = &story.Picture{Open: func(string) ([]byte, error) { return []byte(pngA), nil }}
			r.s.mu.Unlock()
			tell := func(tool string, args map[string]string) {
				x := from(aliceDM, alice, r.clock.Now())
				x.Network, x.Keyboard, x.Buttons, x.KeyboardMax = "telegram", c.keyboard, true, 128
				r.c.tool(tool, args, x)
			}
			tell(storyTool, map[string]string{"args": "kiosk"})
			r.clock.advance(time.Minute)
			ops := r.ops()
			for _, text := range c.send {
				tell(replyTool, map[string]string{"text": text})
				r.clock.advance(5 * time.Minute)
				ops = append(ops, r.ops()...)
			}
			var got []string
			for _, op := range ops {
				if len(op.Images) > 0 {
					got = append(got, op.Text)
				}
			}
			if strings.Join(got, "|") != c.want {
				t.Errorf("captions %q, want %q", got, c.want)
			}
		})
	}
}

func TestTelegramWaitsForStandaloneOutgoingLine(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "send", ":: StorySettings\nplayer speaker: me\n\n:: Start\n<i>Tell me what happened.</i>\n<me>I found the missing key beside the old wooden gate</me>\n<me>Ready?</me>\nWell done.\n<<beat 3s>>\n<me>Should we check the rest of the garden before heading back to the house?</me>\n")
	r.restart(nil)
	ctx := from(aliceDM, alice, r.clock.Now())
	ctx.Network, ctx.Keyboard, ctx.Buttons, ctx.KeyboardMax = "telegram", true, true, 128
	r.c.tool(storyTool, map[string]string{"args": "send"}, ctx)
	r.clock.advance(time.Minute)
	ops := r.ops()
	if len(ops) != 1 || ops[0].Text != "_Tell me what happened._" || !slices.Equal(ops[0].Keyboard, []string{"I found the missing key beside the old wooden gate. Ready?"}) {
		t.Fatalf("expected a single reply key, got %+v", ops)
	}
	r.restart(nil)
	ctx = from(aliceDM, alice, r.clock.Now())
	ctx.Network, ctx.Keyboard, ctx.Buttons, ctx.KeyboardMax = "telegram", true, true, 128
	r.c.tool(replyTool, map[string]string{"text": "I found the missing key beside the old wooden gate.  Ready?"}, ctx)
	r.clock.advance(time.Minute)
	ops = r.ops()
	if len(ops) < 1 || ops[0].Text != "Well done." || !slices.Equal(ops[0].Keyboard, []string{blankReplyKey}) {
		t.Fatalf("expected the story to continue and clear the reply key, got %+v", ops)
	}
	if !slices.ContainsFunc(ops, func(op outboxOp) bool {
		return op.Text == "_[Choose your dialogue]_" &&
			slices.Equal(op.Keyboard, []string{"Should we check the rest of the garden before heading back to the house?"})
	}) {
		t.Fatalf("expected the full outgoing line on the keyboard, got %+v", ops)
	}
}

func TestTelegramUsesOneInlineMenuWhenReplyCannotFit(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "mixed", `:: Start
Which path?
<<choice [[Garden^Let's go to the garden and see if the gate is open.|End]]>>
<<choice [[House^I wonder whether we should head to the house and look through all the windows before choosing which door to try first, or just come back in the morning.|End]]>>

:: End
All right.
`)
	r.restart(nil)
	ctx := from(aliceDM, alice, r.clock.Now())
	ctx.Network, ctx.Keyboard, ctx.Buttons, ctx.KeyboardMax = "telegram", true, true, 128
	r.c.tool(storyTool, map[string]string{"args": "mixed"}, ctx)
	r.clock.advance(time.Minute)
	ops := r.ops()
	reply := "Let's go to the garden and see if the gate is open."
	if len(ops) != 1 || len(ops[0].Keyboard) != 0 || len(ops[0].Buttons) != 2 {
		t.Fatalf("expected one inline menu: %+v", ops)
	}
	r.c.tool(pressTool, map[string]string{"press": ops[0].Buttons[0][0].Data}, ctx)
	r.clock.advance(time.Minute)
	ops = r.ops()
	if !slices.ContainsFunc(ops, func(op outboxOp) bool {
		return slices.Equal(op.Keyboard, []string{reply})
	}) {
		t.Fatalf("expected the spoken key after selection: %+v", ops)
	}
	r.c.tool(replyTool, map[string]string{"text": reply}, ctx)
	r.clock.advance(time.Minute)
	ops = r.ops()
	if !slices.ContainsFunc(ops, func(op outboxOp) bool { return op.Op == "post" && op.Text == "All right." }) || slices.ContainsFunc(ops, func(op outboxOp) bool {
		return strings.HasPrefix(op.Text, "**You**:")
	}) {
		t.Fatalf("expected to continue without repeating the reply: %+v", ops)
	}
}

func TestTelegramKeepsKeyboardAfterSendingReply(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "reply", `:: Start
Ready?
<<choice [[I am ready.^I am ready.|Next]]>>
:: Next
<<choice [[Stay|End]]>>
<<choice [[Go|End]]>>
:: End
Done.
`)
	r.restart(nil)
	ctx := from(aliceDM, alice, r.clock.Now())
	ctx.Network, ctx.Keyboard, ctx.Buttons = "telegram", true, true
	r.c.tool(storyTool, map[string]string{"args": "reply"}, ctx)
	r.clock.advance(time.Minute)
	ops := r.ops()
	if len(ops) != 1 || !slices.Equal(ops[0].Keyboard, []string{"I am ready."}) {
		t.Fatalf("initial reply keyboard %+v", ops)
	}

	// A restored play can have older capability flags than the reply context.
	r.s.mu.Lock()
	r.s.chats[aliceDM].Play.Buttons = false
	r.s.mu.Unlock()

	ctx = from(aliceDM, alice, r.clock.Now())
	ctx.Network, ctx.Keyboard, ctx.Buttons = "telegram", true, true
	r.c.tool(replyTool, map[string]string{"text": "I am ready."}, ctx)
	r.clock.advance(time.Minute)
	ops = r.ops()
	if len(ops) != 2 || !slices.Equal(ops[0].Keyboard, []string{blankReplyKey}) || ops[0].NoKeyboard ||
		len(ops[1].Buttons) != 2 || ops[1].Buttons[1][0].Label != "Go" {
		t.Fatalf("expected an inert keyboard and inline choices, got %+v", ops)
	}

	r.c.tool(pressTool, map[string]string{"press": ops[1].Buttons[1][0].Data}, ctx)
	r.clock.advance(time.Minute)
	if !slices.Contains(r.posts(), "Done.") {
		t.Fatal("inline choice did not advance the story")
	}
}

func TestTelegramRestoresMixedMenuAsInline(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "category", `:: StorySettings
player speaker: me

:: Start
Which direction?
<<choice [[Take the path^Let's follow the path.|End]]>>
<<choice [[Stay here|End]]>>

:: End
Bob waits.
`)
	r.restart(nil)
	ctx := from(aliceDM, alice, r.clock.Now())
	ctx.Network, ctx.Keyboard, ctx.Buttons, ctx.KeyboardMax = "telegram", true, true, 128
	r.c.tool(storyTool, map[string]string{"args": "category"}, ctx)
	r.clock.advance(time.Minute)
	r.ops()
	r.s.mu.Lock()
	p := r.s.chats[aliceDM].Play
	p.Keys = []string{"Let's follow the path."}
	p.SpeechKeys = []speechKey{{Text: p.Keys[0], Root: 1}}
	p.UsedKeys = true
	r.s.mu.Unlock()

	r.restart(nil)
	r.clock.advance(time.Minute)
	var menu outboxOp
	cleared := false
	for _, op := range r.ops() {
		cleared = cleared || slices.Equal(op.Keyboard, []string{blankReplyKey})
		if op.Op == "post" && len(op.Buttons) == 2 {
			menu = op
		}
		if slices.Contains(op.Keyboard, "Let's follow the path.") {
			t.Fatal("restored the old mixed keyboard")
		}
	}
	if !cleared || len(menu.Buttons) != 2 || len(menu.Keyboard) != 0 {
		t.Fatalf("expected an inert keyboard and one inline menu, got %+v", menu)
	}
}

func TestTelegramOffersFirstLineWhenCombinedReplyIsTooLong(t *testing.T) {
	const first = "Let's head out."
	const next = "Please bring the key."
	const long = "Please leave the spare key on the table beside the front door."
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "partial", ":: StorySettings\nplayer speaker: me\n\n:: Start\nReady?\n"+
		"<<choice [[Leave^"+first+"|Leave]]>>\n"+
		"<<choice [[Stay^I'll stay here.|Stay]]>>\n"+
		"\n:: Leave\n<me>"+next+"</me>\n<me>"+long+"</me>\nAll right.\n\n:: Stay\nSee you later.\n")
	r.restart(nil)
	ctx := from(aliceDM, alice, r.clock.Now())
	ctx.Keyboard, ctx.Buttons, ctx.KeyboardMax = true, true, 25
	r.c.tool(storyTool, map[string]string{"args": "partial"}, ctx)
	r.clock.advance(time.Minute)
	if ops := r.ops(); len(ops) != 1 || !slices.Equal(ops[0].Keyboard, []string{first, "I'll stay here."}) {
		t.Fatalf("expected complete first lines as choices: %+v", ops)
	}
	r.c.tool(replyTool, map[string]string{"text": first}, ctx)
	r.clock.advance(time.Minute)
	if ops := r.ops(); len(ops) != 1 || !slices.Equal(ops[0].Keyboard, []string{next}) {
		t.Fatalf("expected the remaining spoken line: %+v", ops)
	}
	r.c.tool(replyTool, map[string]string{"text": next}, ctx)
	r.clock.advance(time.Minute)
	if got := r.posts(); len(got) < 2 || !slices.Equal(got[:2], []string{"**You**: " + long, "All right."}) {
		t.Fatalf("expected the long line to be attributed to the player: %q", got)
	}
}

func TestTelegramReadsThroughSilentChoiceTree(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "tree", `:: StorySettings
player speaker: me

:: Start
Which route?
<<choice [[Discuss|Topics]]>>
<<choice [[Look around^Can you see outside?|Look]]>>

:: Topics
<<set $opened to 1>>
<<choice [[Ask|Ask]]>>
<<choice [[Offer^Can I help?|Offer]]>>

:: Ask
<me>When should we leave?</me>
Bob answers at noon.
<<if $opened is 1>>Alice remembers the plan.<<endif>>

:: Offer
Bob accepts.

:: Look
Bob opens the window.
`)
	r.restart(nil)
	ctx := from(aliceDM, alice, r.clock.Now())
	ctx.Keyboard, ctx.Buttons, ctx.KeyboardMax = true, true, 128
	r.c.tool(storyTool, map[string]string{"args": "tree"}, ctx)
	r.clock.advance(time.Minute)
	ops := r.ops()
	if len(ops) != 1 || len(ops[0].Buttons) != 0 ||
		!slices.Equal(ops[0].Keyboard, []string{"When should we leave?", "Can I help?", "Can you see outside?"}) {
		t.Fatalf("expected one keyboard with all spoken descendants: %+v", ops)
	}
	if _, set := r.s.chats[aliceDM].Play.Vars["opened"]; set {
		t.Fatal("preview changed story state")
	}
	r.restart(nil)
	r.clock.advance(time.Minute)
	r.ops()
	r.c.tool(replyTool, map[string]string{"text": "When should we leave?"}, ctx)
	r.clock.advance(time.Minute)
	got := r.posts()
	if !slices.Contains(got, "Bob answers at noon.") || !slices.Contains(got, "Alice remembers the plan.") ||
		slices.ContainsFunc(got, func(line string) bool { return strings.Contains(line, "When should we leave?") }) {
		t.Fatalf("expected the selected path without replaying the spoken reply: %q", got)
	}
}

// TestStaleKeysPickNothing: a reply key left on screen from an earlier
// story picks nothing in the next one by its place on the keyboard.
func TestStaleKeysPickNothing(t *testing.T) {
	r := newRig(t, nil)
	dir := filepath.Join(r.dir, "stories")
	writeStory(t, dir, "first", `:: Start
Which way?
<<choice [[North|End]]>>
<<choice [[South|End]]>>
:: End
Done.
`)
	writeStory(t, dir, "second", `:: Start
Tea or coffee?
<<choice [[Tea|Tea]]>>
<<choice [[Coffee|Coffee]]>>
:: Tea
Alice picked tea.
:: Coffee
Alice picked coffee.
`)
	r.restart(map[string]string{"STORY_KEYBOARD": "on"})
	keyed := from(aliceDM, alice, r.clock.Now())
	keyed.Network, keyed.Keyboard, keyed.Buttons = "telegram", true, true
	r.c.tool(storyTool, map[string]string{"args": "first"}, keyed)
	r.clock.advance(time.Minute)
	if !slices.ContainsFunc(r.ops(), func(op outboxOp) bool { return slices.Equal(op.Keyboard, []string{"North", "South"}) }) {
		t.Fatal("expected the first story's reply keys")
	}
	plain := from(aliceDM, alice, r.clock.Now())
	plain.Network, plain.Buttons = "telegram", true
	r.c.tool(storyTool, map[string]string{"args": "second"}, plain)
	r.clock.advance(time.Minute)
	r.ops()
	keyed = from(aliceDM, alice, r.clock.Now())
	keyed.Network, keyed.Keyboard, keyed.Buttons = "telegram", true, true
	r.c.tool(replyTool, map[string]string{"text": "South"}, keyed)
	r.clock.advance(time.Minute)
	for _, text := range r.posts() {
		if strings.Contains(text, "Alice picked") {
			t.Fatalf("an old key picked a choice: %q", text)
		}
	}
}

// TestOutgoingLineWithoutItsKey: a player line staged on the keyboard
// is posted as the bot's own and the story goes on once no keyboard
// can show it, whether the reader types, sends /story or /pick.
func TestOutgoingLineWithoutItsKey(t *testing.T) {
	for _, way := range []string{"typed", "story", "pick"} {
		t.Run(way, func(t *testing.T) {
			r := newRig(t, nil)
			writeStory(t, filepath.Join(r.dir, "stories"), "send", ":: StorySettings\nplayer speaker: me\n\n:: Start\n<i>Bob waits.</i>\n<me>I am here.</me>\nBob nods.\n")
			r.restart(nil)
			ctx := from(aliceDM, alice, r.clock.Now())
			ctx.Network, ctx.Keyboard, ctx.Buttons, ctx.KeyboardMax = "telegram", true, true, 128
			r.c.tool(storyTool, map[string]string{"args": "send"}, ctx)
			r.clock.advance(time.Minute)
			if ops := r.ops(); len(ops) != 1 || !slices.Equal(ops[0].Keyboard, []string{"I am here."}) {
				t.Fatalf("expected the line on a reply key, got %+v", ops)
			}
			r.restart(map[string]string{"STORY_KEYBOARD": "off"})
			ctx = from(aliceDM, alice, r.clock.Now())
			ctx.Network, ctx.Keyboard, ctx.Buttons, ctx.KeyboardMax = "telegram", true, true, 128
			switch way {
			case "typed":
				r.c.tool(replyTool, map[string]string{"text": "a"}, ctx)
			case "story":
				r.c.tool(storyTool, map[string]string{"args": ""}, ctx)
			case "pick":
				r.c.tool(pickTool, map[string]string{"args": "a"}, ctx)
			}
			r.clock.advance(time.Minute)
			posts := r.posts()
			if !slices.Contains(posts, "**You**: I am here.") || !slices.Contains(posts, "Bob nods.") {
				t.Fatalf("expected the line posted and the story to go on, got %q", posts)
			}
		})
	}
}

// TestOutgoingLineOldPress: a press from an earlier question, while a
// staged line's key can't be shown, says the choice has passed and
// leaves the line staged.
func TestOutgoingLineOldPress(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "send", ":: StorySettings\nplayer speaker: me\n\n:: Start\n<i>Bob waits.</i>\n<me>I am here.</me>\nBob nods.\n")
	r.restart(nil)
	ctx := from(aliceDM, alice, r.clock.Now())
	ctx.Network, ctx.Keyboard, ctx.Buttons, ctx.KeyboardMax = "telegram", true, true, 128
	r.c.tool(storyTool, map[string]string{"args": "send"}, ctx)
	r.clock.advance(time.Minute)
	r.ops()
	r.restart(map[string]string{"STORY_KEYBOARD": "off"})
	r.s.mu.Lock()
	old := r.s.chats[aliceDM].Play.Step + 1
	r.s.mu.Unlock()
	if got := r.press(fmt.Sprintf("p%d.1", old), aliceDM, alice); got != "That choice has passed." {
		t.Fatalf("an old press: %q", got)
	}
	r.clock.advance(time.Minute)
	if posts := r.posts(); slices.Contains(posts, "**You**: I am here.") {
		t.Fatalf("an old press posted the staged line: %q", posts)
	}
}

// TestOldSaveKeysStillPick: a play saved before reply keys were tied to
// a question has no keysRun or keysStep. Its keys were the current ones
// then, so the first key tapped after the upgrade still picks.
func TestOldSaveKeysStillPick(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "tree", `:: StorySettings
player speaker: me

:: Start
Which route?
<<choice [[Discuss|Topics]]>>
<<choice [[Look around^Can you see outside?|Look]]>>

:: Topics
<<choice [[Ask|Ask]]>>
<<choice [[Offer^Can I help?|Offer]]>>

:: Ask
<me>When should we leave?</me>
Bob answers at noon.

:: Offer
Bob accepts.

:: Look
Bob opens the window.
`)
	r.restart(nil)
	ctx := from(aliceDM, alice, r.clock.Now())
	ctx.Keyboard, ctx.Buttons, ctx.KeyboardMax = true, true, 128
	r.c.tool(storyTool, map[string]string{"args": "tree"}, ctx)
	r.clock.advance(time.Minute)
	r.ops()
	r.s.mu.Lock()
	p := r.s.chats[aliceDM].Play
	if len(p.Keys) == 0 {
		r.s.mu.Unlock()
		t.Fatal("no reply keys shown")
	}
	p.KeysRun, p.KeysStep = 0, 0 // saved as an old save was: no keysRun, no keysStep
	r.s.mu.Unlock()
	r.restart(nil)
	r.clock.advance(time.Minute)
	r.ops()
	r.c.tool(replyTool, map[string]string{"text": "When should we leave?"}, ctx)
	r.clock.advance(time.Minute)
	if got := r.posts(); !slices.Contains(got, "Bob answers at noon.") {
		t.Errorf("the key from an old save picked nothing: %q", got)
	}
}
