package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/story"
)

// keeping is oneTurn whose characters have profiles, once their lines
// are posted.
type keeping struct{ oneTurn }

func (keeping) Contacts(state []byte, left int) []story.Contact {
	if left > 0 {
		return nil
	}
	return []story.Contact{
		{Name: "Alice Green", Status: "In the garden", Picture: "alice.png",
			Items: []story.ContactItem{{N: 1, Kind: "picture", Title: "The gate"}, {N: 3, Kind: "voice message"}}},
		{Name: "Alice Brown"},
		{Name: "Bob", Items: []story.ContactItem{{N: 2, Kind: "video"}}},
	}
}

func (keeping) ContactItem(state []byte, left, n int) (story.Result, bool) {
	switch n {
	case 1:
		return story.Result{Lines: []string{"**Alice Green:**"}, Pictures: map[int]string{0: "gate.png"}}, true
	case 2:
		return story.Result{Lines: []string{"**Bob:** [video, not shown here]", "**Bob:** Heard"}, Pictures: map[int]string{0: "gate.png"}, Videos: map[int]story.Video{0: {File: "walk", Text: "**Bob:** [video]", Heard: 1}}}, true
	case 3:
		return story.Result{Lines: []string{"**Alice Green:** [voice message, not played here]"}, Audio: map[int]string{0: "hum"},
			Clips: map[int]story.Clip{0: {Text: "**Alice Green:** [voice message]"}}}, true
	case 4:
		r := story.Result{Pictures: map[int]string{}}
		for i := range 10 {
			r.Lines, r.Waits = append(r.Lines, "**Bob:**"), append(r.Waits, []story.Span{{}})
			r.Pictures[i] = "gate.png"
		}
		return r, true
	case 5:
		return story.Result{Lines: []string{"A folder", "**Bob:** One", "**Bob:** Two", "Last"},
			Videos: map[int]story.Video{1: {File: "one", Text: "**Bob:** [one]"}, 2: {File: "two", Text: "**Bob:** [two]"}}}, true
	}
	return story.Result{}, false
}

// TestProfileCommand: /story profile and /story evidence tell what the
// characters are and gave, and post an item again, the play as it was.
func TestProfileCommand(t *testing.T) {
	r := videoRig(t, 1<<20, story.Result{}, nil)
	turn := oneTurn{&chainEngine{version: 1}, story.Result{Lines: []string{"Hi", "Bye"}, Choices: []story.Link{{Text: "Go", Target: story.EngineChoice(0)}}}}
	st := engineStory("Chat", keeping{turn})
	st.Picture = &story.Picture{Open: func(string) ([]byte, error) { return []byte(pngA), nil }, Slow: true}
	st.Videos = &story.Videos{Open: func(string, int64) ([]byte, error) { return madeMP4(time.Second, 1, 0), nil }}
	st.Sound = &story.Sound{Open: func(string) ([]byte, error) { b, _ := mp3Of(time.Second); return b, nil }}
	stories := map[string]*story.Story{"chat": st, "plain": engineStory("Plain", turn)}
	r.restartWith(stories)
	ask := func(args string) toolResult { return r.story(args, aliceDM, alice, false) }

	if got := words(ask("evidence")); got != statusLine(noStoryText) {
		t.Errorf("no story: %q", got)
	}
	ask("chat")
	told := 0
	if got := words(ask("profile")); got != "You have no contacts yet." {
		t.Errorf("before its lines: %q", got)
	}
	r.clock.advance(time.Minute)
	var posts []string
	for _, op := range r.ops() {
		posts = append(posts, op.Text)
		if strings.Contains(op.Text, "command unlocked: ") {
			told++
		}
	}
	if n := len(posts); told != 2 || posts[0] != "**Alice:** Hi" || posts[1] != "**Alice:** Bye" || !strings.HasPrefix(posts[2], "_[") || !strings.HasPrefix(posts[n-1], styled(keepTexts["evidence"])) {
		t.Errorf("unlocked: %q", posts)
	}
	before := *r.chatState(aliceDM).Play

	for args, want := range map[string][]string{
		"profile":             {"**Contacts**", "Alice Green (2)", "Alice Brown\n", "Bob (1)"},
		"profile alice":       {"Which one: Alice Green, Alice Brown?"},
		"profile Carol":       {"You know nobody by that name yet."},
		"Profile alice green": {"**Alice Green**\nIn the garden", "1. picture: The gate", "3. voice message"},
		"evidence":            {"1. picture: The gate (Alice Green)\n2. video (Bob)\n3. voice message (Alice Green)"},
		"evidence 9":          {"There is no evidence with that number."},
		"evidence x":          {"There is no evidence with that number."},
	} {
		res := ask(args)
		for _, w := range want {
			if !strings.Contains(res.Content[0].Text, w) {
				t.Errorf("%s: no %q in %q", args, w, res.Content[0].Text)
			}
		}
		if pic := len(res.Content) == 2 && res.Content[1].Type == "image"; pic != (args == "Profile alice green") {
			t.Errorf("%s: content %+v", args, res.Content)
		}
	}
	if res := ask("evidence 1"); len(res.Content) != 2 || res.Content[0].Text != "**Alice Green:**" || res.Content[1].Data == "" {
		t.Errorf("the picture: %+v", res.Content)
	}
	if ops := r.ops(); len(ops) != 0 {
		t.Errorf("posts %+v", ops)
	}
	ask("evidence 2")
	r.restartWith(stories) // before the bot read it
	if ops := r.ops(); len(ops) != 1 || ops[0].Video != nil || len(ops[0].Images) != 1 || ops[0].Text != "**Bob:** [video, not shown here]\n**Bob:** Heard" {
		t.Errorf("the video after a restart: %+v", ops)
	}
	res := ask("evidence 2")
	if ops := r.ops(); len(res.Content) != 0 || len(ops) != 1 || ops[0].Video == nil || ops[0].Text != "**Bob:** [video]" {
		t.Errorf("the video: %+v, %+v", res, ops)
	}
	res = ask("evidence #3")
	if ops := r.ops(); len(res.Content) != 0 || len(ops) != 1 || ops[0].Audio == nil || ops[0].Text != "**Alice Green:** [voice message]" {
		t.Errorf("the voice message: %+v, %+v", res, ops)
	}
	res = ask("evidence 5")
	again := ask("evidence 5") // the bot hasn't taken the first's videos yet
	ops := r.ops()
	if got := postsOf(ops); words(res) != "A folder" || !slices.Equal(got, []string{"**Bob:** [one]", "**Bob:** [two]", "Last"}) || ops[0].Video == nil || ops[1].Video == nil {
		t.Errorf("two videos: %+v, %q", res, got)
	}
	if len(again.Content) != 2 || again.Content[0].Text != "A folder" || !strings.HasPrefix(again.Content[1].Text, "Busy") {
		t.Errorf("while they wait: %+v", again)
	}
	defer func(n int) { videosStuck = n }(videosStuck)
	videosStuck = 200 // room for one of the two
	r.c.result("resources/read", map[string]any{"uri": addon.OutboxURI + "/" + r.at, "_meta": map[string]any{addon.KeyWaiting: map[string]addon.Waiting{aliceDM: {Down: true}}}}, &readResult{})
	ask("evidence 5")
	if ops := r.ops(); len(ops) != 3 || ops[0].Video == nil || ops[1].Video != nil || ops[1].Text != "**Bob:** Two" {
		t.Errorf("two videos while the chat's network is down: %q", postsOf(ops))
	}
	if after := r.chatState(aliceDM).Play; after.Step != before.Step || after.Run != before.Run || after.Open != before.Open || !slices.Equal(after.State, before.State) {
		t.Errorf("the play changed: %+v", after)
	}
	ask("plain")
	if got := words(ask("evidence")); got != noProfilesText {
		t.Errorf("a story without: %q", got)
	}
}

// TestUnlockedOnce: a rewind made as the engine loads doesn't tell again
// of the commands unlocked before its checkpoint, even if it is built as
// the line that says so is still to be posted.
func TestUnlockedOnce(t *testing.T) {
	e := struct {
		*chainEngine
		story.Keeper
	}{&chainEngine{questions: 4, days: 2, version: 1}, keeping{}}
	r := newEngineRig(t, e)
	r.story("chat", bobChat, bob, true)
	r.clock.advance(time.Minute)
	ops := r.ops()
	if got := strings.Join(postsOf(ops), "\n"); strings.Count(got, "command unlocked: ") != 2 {
		t.Fatalf("the first time: %q", got)
	}
	for range e.questions {
		ops = r.answer(bobChat, ops, "Yes.")
	}
	hold := make(chan struct{})
	r.restartWith(map[string]*story.Story{"chat": engineStory("Chat", &lazyEngine{ready: make(chan struct{}),
		build: func() (story.Engine, error) { <-hold; return e, nil }})})
	r.story("rewind day 2", bobChat, bob, false)
	for range 100 {
		if len(r.chatState(bobChat).Play.Lines) > 0 {
			break
		}
		r.clock.advance(100 * time.Millisecond)
	}
	close(hold)
	r.s.stories["chat"].Engine.(*lazyEngine).wait()
	r.clock.advance(time.Minute)
	got := postsOf(r.ops())
	if len(got) != 2 || got[0] != "_[The story is loading.]_" || !strings.HasPrefix(got[1], "**Alice:** Question 3?\n") {
		t.Errorf("after the rewind: %q", got)
	}
}

// TestEvidenceLatest: a long list shows its latest, all of it on asking.
func TestEvidenceLatest(t *testing.T) {
	var x story.Contact
	x.Name = "Bob"
	for i := range evidenceShown + 5 {
		x.Items = append(x.Items, story.ContactItem{N: i + 1, Kind: "link", Title: fmt.Sprint("Page ", i+1)})
	}
	short, all := evidenceText([]story.Contact{x}, evidenceShown), evidenceText([]story.Contact{x}, 0)
	if strings.Contains(short, "Page 5 ") || !strings.Contains(short, "6. link: Page 6 (Bob)") || !strings.Contains(short, "lists 5 more") || !strings.Contains(all, "1. link: Page 1 (Bob)") {
		t.Errorf("%s\n\n%s", short, all)
	}
}
