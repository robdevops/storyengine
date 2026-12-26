package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/signalbot/addon"
)

// groupRig is a rig whose bot, on network, offers DMs from groups and
// reports.
func groupRig(t *testing.T, network string, vars map[string]string) *rig {
	t.Helper()
	r := newRig(t, vars)
	r.caps = addon.Capability{Network: network, DMFromGroups: true, Reports: true}
	r.restart(vars)
	return r
}

// groupStory is /story args by user in the group, the bot giving dm as
// their DM and link as its DM link.
func (r *rig) groupStory(args, user, dm, link string) toolResult {
	r.t.Helper()
	ctx := from(group, user, r.clock.Now())
	ctx.Buttons, ctx.DM, ctx.DMLink = true, dm, link
	return r.c.tool(storyTool, map[string]string{"args": args}, ctx)
}

// groupPress is a press of data in the group by user, the bot giving dm
// as their DM.
func (r *rig) groupPress(data, user, dm string) toolResult {
	r.t.Helper()
	var res toolResult
	ctx := from(group, user, r.clock.Now())
	ctx.Buttons, ctx.DM, ctx.Ref = true, dm, "r_list"
	r.c.result("tools/call", map[string]any{
		"name": pressTool, "arguments": map[string]string{"press": data},
		"_meta": map[string]any{vendor + "context": ctx},
	}, &res)
	return res
}

// report is the bot's report of post op, in chat.
func (r *rig) report(op, chat string, sent bool, reason string) toolResult {
	r.t.Helper()
	var res toolResult
	r.c.result("tools/call", map[string]any{
		"name": dmTool, "arguments": map[string]any{"op": op, "chat": chat, "sent": sent, "reason": reason},
	}, &res)
	return res
}

// handoff is the one post of ops with a report, failing the test if
// there isn't exactly one.
func handoffOf(t *testing.T, ops []outboxOp) outboxOp {
	t.Helper()
	var out []outboxOp
	for _, o := range ops {
		if o.Report != "" {
			out = append(out, o)
		}
	}
	if len(out) != 1 {
		t.Fatalf("%d posts with a report: %+v", len(out), ops)
	}
	return out[0]
}

// empty reports whether res is an empty answer.
func empty(res toolResult) bool { return len(res.Content) == 0 && res.Meta == nil }

// hasChat reports whether the server keeps state for chat.
func (r *rig) hasChat(chat string) bool {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	return r.s.chats[chat] != nil
}

// TestGroupStoryList: /story in a group sends the list to the sender's
// DM, loud, with a report, and nothing to the group; once the report
// says it went, the command gets 📩.
func TestGroupStoryList(t *testing.T) {
	r := groupRig(t, "discord", nil)
	if res := r.groupStory("", alice, aliceDM, ""); !empty(res) {
		t.Fatalf("the group's answer %+v", res)
	}
	ops := r.ops()
	if len(ops) != 1 {
		t.Fatalf("ops %+v", ops)
	}
	h := ops[0]
	if h.Op != "post" || h.Chat != aliceDM || h.Report != dmTool || h.Silent || h.OnPress != pressTool ||
		len(h.Buttons) != 1 || h.Buttons[0][0].Data != storyPress+"test" || !strings.HasPrefix(h.Text, listText) {
		t.Fatalf("the DM post %+v", h)
	}
	if r.hasChat(group) {
		t.Error("the group has state")
	}
	res := r.report(h.ID, aliceDM, true, "")
	if res.Meta != nil {
		t.Errorf("a list's report asked for %+v", res.Meta)
	}
	ops = r.ops()
	if len(ops) != 1 || ops[0].Op != "react" || ops[0].Ref != "r_1" || ops[0].Emoji != "📩" || ops[0].Chat != group {
		t.Fatalf("after the report %+v", ops)
	}
	if !strings.Contains(r.logs.String(), "story went to a DM (list)") {
		t.Errorf("log:\n%s", r.logs)
	}
}

// TestGroupStoryStart: a story started from a group waits in the DM, with
// nothing sent there, until the report says its post went; then it
// plays there, with its reply watch, and the group gets nothing more.
func TestGroupStoryStart(t *testing.T) {
	r := groupRig(t, "discord", nil)
	if res := r.groupStory("test", alice, aliceDM, ""); !empty(res) {
		t.Fatalf("the group's answer %+v", res)
	}
	h := handoffOf(t, r.ops())
	if h.Text != "Starting 📖 Test Run\nSend /story stop to stop playing." || h.Chat != aliceDM || h.Silent {
		t.Fatalf("the DM post %+v", h)
	}
	r.typing = 0
	r.clock.advance(time.Minute)
	if ops := r.ops(); len(ops) != 0 || r.typing != 0 {
		t.Fatalf("before the report: %+v, %d typing", ops, r.typing)
	}
	res := r.report(h.ID, aliceDM, true, "")
	if res.Meta == nil || res.Meta.Watch == nil || !strings.HasPrefix(res.Meta.Watch.ID, watchID+".") || !res.Meta.Watch.Replies {
		t.Fatalf("the report's result %+v", res)
	}
	if ops := r.ops(); len(ops) != 1 || ops[0].Op != "react" || ops[0].Emoji != "📩" {
		t.Fatalf("the reaction %+v", ops)
	}
	r.clock.advance(2 * time.Second)
	if ops := r.ops(); len(ops) != 1 || ops[0].Chat != aliceDM || ops[0].Text != "Line one." {
		t.Fatalf("the first line %+v", ops)
	}
	r.press("c.1.1.1", aliceDM, alice)
	r.clock.advance(time.Hour)
	for _, o := range r.ops() {
		if o.Chat == group {
			t.Fatalf("the group got %+v", o)
		}
	}
}

// TestGroupStoryTelegram: on Telegram the reaction is 👌; a DM that
// failed gets the group a link that starts the bot, the result says it
// was offered, and the story waits in the DM for /story there.
func TestGroupStoryTelegram(t *testing.T) {
	r := groupRig(t, "telegram", nil)
	r.groupStory("", alice, aliceDM, "https://t.me/bot")
	r.report(handoffOf(t, r.ops()).ID, aliceDM, true, "")
	if ops := r.ops(); len(ops) != 1 || ops[0].Emoji != "👌" {
		t.Fatalf("the reaction %+v", ops)
	}

	r.groupStory("test", alice, aliceDM, "https://t.me/bot")
	h := handoffOf(t, r.ops())
	res := r.report(h.ID, aliceDM, false, addon.ReportFailed)
	if res.Meta == nil || !res.Meta.LinkOffered || res.Meta.Watch != nil {
		t.Fatalf("the report's result %+v", res)
	}
	ops := r.ops()
	if len(ops) != 1 || ops[0].Op != "post" || ops[0].Chat != group ||
		ops[0].Text != "{u_alice}, I can't message you first: open https://t.me/bot?start=story and press Start." {
		t.Fatalf("the group's how-to %+v", ops)
	}
	r.clock.advance(time.Minute)
	if ops := r.ops(); len(ops) != 0 {
		t.Fatalf("the story went on: %+v", ops)
	}
	if got := words(r.story("", aliceDM, alice, true)); got != "Resuming 📖 Test Run" {
		t.Fatalf("/story in the DM %q", got)
	}
	r.clock.advance(2 * time.Second)
	if p := r.posts(); len(p) != 1 || p[0] != "Line one." {
		t.Fatalf("the first line %q", p)
	}
}

// TestGroupStoryFallbacks: the how-to for each kind of DM link, and a
// refused post's, which offers no link; a report of no handoff does
// nothing.
func TestGroupStoryFallbacks(t *testing.T) {
	for _, tc := range []struct {
		network, link, want string
	}{
		{"discord", "https://discord.com/users/1", "{u_bob}, I can't message you first: open https://discord.com/users/1, press Message and send /story."},
		{"signal", "", "{u_bob}, I can't message you first: send me /story in a DM."},
		{"matrix", "https://example.org/bot", "{u_bob}, I can't message you first: open https://example.org/bot and send /story."},
	} {
		r := groupRig(t, tc.network, nil)
		r.groupStory("", bob, bobChat, tc.link)
		res := r.report(handoffOf(t, r.ops()).ID, bobChat, false, addon.ReportFailed)
		if res.Meta == nil || !res.Meta.LinkOffered {
			t.Errorf("%s: result %+v", tc.network, res)
		}
		if p := r.posts(); len(p) != 1 || p[0] != tc.want {
			t.Errorf("%s: how-to %q", tc.network, p)
		}
	}
	r := groupRig(t, "discord", nil)
	r.groupStory("", bob, bobChat, "")
	h := handoffOf(t, r.ops())
	if res := r.report(h.ID, bobChat, false, addon.ReportRefused); res.Meta != nil {
		t.Errorf("a refused post's result %+v", res)
	}
	if p := r.posts(); len(p) != 1 || !strings.HasPrefix(p[0], "{u_bob}, I can't message you first") {
		t.Errorf("a refused post's how-to %q", p)
	}
	if res := r.report(h.ID, bobChat, true, ""); !empty(res) {
		t.Errorf("a second report %+v", res)
	}
	if res := r.report("nosuch.1", bobChat, true, ""); !empty(res) {
		t.Errorf("an unknown report %+v", res)
	}
	if ops := r.ops(); len(ops) != 0 {
		t.Errorf("reports of no handoff did %+v", ops)
	}
}

// TestGroupStoryNoDM: where the bot doesn't offer DMs from groups, or
// gives the sender no DM, the group is told so, and nothing is kept.
func TestGroupStoryNoDM(t *testing.T) {
	r := newRig(t, nil) // DMs from groups not offered
	if got := words(r.groupStory("test", alice, aliceDM, "")); got != noDMText {
		t.Errorf("no DMs from groups: %q", got)
	}
	if got := words(r.groupPress("s:test", alice, aliceDM)); got != noDMText {
		t.Errorf("a press with no DMs from groups: %q", got)
	}
	r = groupRig(t, "telegram", nil)
	if got := words(r.groupStory("test", alice, "", "https://t.me/bot")); got != cantDMText {
		t.Errorf("no DM: %q", got)
	}
	if got := words(r.groupPress("s:test", alice, "")); got != cantDMText {
		t.Errorf("a press with no DM: %q", got)
	}
	if ops := r.ops(); len(ops) != 0 || r.hasChat(group) || r.hasChat(aliceDM) {
		t.Errorf("ops %+v, or state kept", ops)
	}
}

// TestGroupOtherCommands: the other story commands in a group get no
// answer and change nothing, the story in the DM going on as it was.
func TestGroupOtherCommands(t *testing.T) {
	r := groupRig(t, "discord", nil)
	r.story("test", aliceDM, alice, true)
	r.clock.advance(time.Minute)
	r.ops()
	before := r.chatState(aliceDM).Play
	for _, args := range []string{"stop", "cancel", "quit", "end", "restart", "rewind", "rewind Day 2", "fast", "normal", "slow", "map", "profile", "evidence", "evidence 3", "status", "start stop"} {
		if res := r.groupStory(args, alice, aliceDM, ""); !empty(res) {
			t.Errorf("/story %s: %+v", args, res)
		}
	}
	if got := r.pick("1", group, alice); got != "" {
		t.Errorf("/pick %q", got)
	}
	if res := r.reply("1", group, alice); !empty(res) {
		t.Errorf("a reply %+v", res)
	}
	if ops := r.ops(); len(ops) != 0 || r.hasChat(group) {
		t.Errorf("ops %+v, or the group has state", ops)
	}
	if after := r.chatState(aliceDM).Play; after == nil || after.Step != before.Step || after.Run != before.Run || !after.Open {
		t.Errorf("the DM's play %+v", after)
	}
}

// TestGroupPress: an old group list's story button goes on in the
// presser's DM, with no reaction; any other button there is out of date.
func TestGroupPress(t *testing.T) {
	r := groupRig(t, "discord", nil)
	if res := r.groupPress("s:test", alice, aliceDM); !empty(res) {
		t.Fatalf("the press's answer %+v", res)
	}
	h := handoffOf(t, r.ops())
	if h.Text != "Starting 📖 Test Run\nSend /story stop to stop playing." {
		t.Fatalf("the DM post %+v", h)
	}
	res := r.report(h.ID, aliceDM, true, "")
	if res.Meta == nil || res.Meta.Watch == nil {
		t.Errorf("no watch %+v", res)
	}
	for _, o := range r.ops() {
		if o.Op == "react" {
			t.Errorf("a press reacted to %+v", o)
		}
	}
	for _, data := range []string{"c.1.1.1", "restart.1", "lf.1.x", "ll.1.de", "p1.1", "done", "x.1.test"} {
		if got := words(r.groupPress(data, alice, aliceDM)); got != "That button is out of date." {
			t.Errorf("%s: %q", data, got)
		}
	}
}

// TestStartAlias: /story start <name> is /story <name>, in a DM and in a
// group, and /story start alone is /story; a title that starts with
// Start still names its story.
func TestStartAlias(t *testing.T) {
	r := groupRig(t, "discord", nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "here", ":: StoryTitle\nStart Here\n\n:: Start\nHi.\n")
	r.restart(nil)
	if got := words(r.story(`start "Test Run"`, aliceDM, alice, false)); got != "Starting 📖 Test Run\nSend /story stop to stop playing." {
		t.Errorf(`/story start "Test Run": %q`, got)
	}
	if got := words(r.story("START", aliceDM, alice, false)); got != "Resuming 📖 Test Run" {
		t.Errorf("/story start: %q", got)
	}
	if got := words(r.story("Start Here", aliceDM, alice, false)); got != "Starting 📖 Start Here\nSend /story stop to stop playing." {
		t.Errorf("/story Start Here: %q", got)
	}
	if got := words(r.story("start start here", aliceDM, alice, false)); got != "Resuming 📖 Start Here" {
		t.Errorf("/story start start here: %q", got)
	}
	r.groupStory(`start "Test Run"`, bob, bobChat, "")
	if h := handoffOf(t, r.ops()); h.Text != "Starting 📖 Test Run\nSend /story stop to stop playing." {
		t.Errorf("in a group %+v", h)
	}
	r.groupStory("start", alice, aliceDM, "")
	if h := handoffOf(t, r.ops()); h.Text != "Resuming 📖 Start Here" {
		t.Errorf("/story start in a group %+v", h)
	}
}

// TestGroupStoryLanguage: a story started from a group in a language
// sets the DM's language, not the group's; one named without a language
// starts in English.
func TestGroupStoryLanguage(t *testing.T) {
	r := groupRig(t, "discord", nil)
	r.writeTales("tale_en", "tale_de")
	r.groupStory(`"Alice and Bob" DE`, alice, aliceDM, "")
	if h := handoffOf(t, r.ops()); h.Text != "Starting 📖 Alice and Bob\nSend /story stop to stop playing." || h.Chat != aliceDM {
		t.Fatalf("the DM post %+v", h)
	}
	if st := r.chatState(aliceDM); st.Lang != "de" || st.Play == nil || st.Play.Story != "tale_de" || !st.Play.Paused {
		t.Errorf("the DM's state %+v", st)
	}
	if r.hasChat(group) {
		t.Error("the group has state")
	}
	// The list, with its language flags, as the DM's.
	r.groupStory("list", bob, bobChat, "")
	h := handoffOf(t, r.ops())
	if st := r.chatState(bobChat); st.ListPost != h.ID || st.Lists != 1 || len(h.Buttons) == 0 {
		t.Errorf("the DM's list %+v, post %+v", st, h)
	}
	// A failed one leaves nothing there.
	r.report(h.ID, bobChat, false, addon.ReportFailed)
	if r.hasChat(bobChat) {
		t.Error("a failed list left Bob's DM state")
	} // Named without a language, one not on there starts in English.
	r.story("stop", aliceDM, alice, false)
	r.groupStory("alice and bob", alice, aliceDM, "")
	if st := r.chatState(aliceDM); st.Play == nil || st.Play.Story != "tale_en" {
		t.Errorf("without a language %+v", st.Play)
	}
}

// TestGroupUnknownName: a name that is no story's, or more than one's,
// sends the DM the list, led by why.
func TestGroupUnknownName(t *testing.T) {
	r := groupRig(t, "discord", nil)
	r.groupStory("nosuch", alice, aliceDM, "")
	if h := handoffOf(t, r.ops()); !strings.HasPrefix(h.Text, "There's no story called nosuch. "+listText) {
		t.Errorf("the DM post %+v", h)
	}
	r.writeTales("tale", "tale_en")
	r.groupStory(`"Alice and Bob"`, bob, bobChat, "")
	if h := handoffOf(t, r.ops()); !strings.HasPrefix(h.Text, "2 stories have that title: /story tale · /story tale_en "+listText) {
		t.Errorf("the DM post %+v", h)
	}
}

// TestGroupStoryDedupe: the same asked twice within a minute is one DM
// post; something else asked is another.
func TestGroupStoryDedupe(t *testing.T) {
	r := groupRig(t, "discord", nil)
	r.groupStory("", alice, aliceDM, "")
	r.groupStory("", alice, aliceDM, "")
	handoffOf(t, r.ops())
	r.groupStory("test", alice, aliceDM, "")
	if h := handoffOf(t, r.ops()); h.Text != "Starting 📖 Test Run\nSend /story stop to stop playing." {
		t.Errorf("the second ask %+v", h)
	}
	r.clock.advance(time.Minute)
	r.groupStory("", alice, aliceDM, "")
	if h := handoffOf(t, r.ops()); h.Text != "Resuming 📖 Test Run" {
		t.Errorf("a minute on %+v", h)
	}
}

// TestGroupStoryRestart: a report after a restart finds no handoff: no
// reaction, and the story waits in the DM for /story.
func TestGroupStoryRestart(t *testing.T) {
	r := groupRig(t, "discord", nil)
	r.groupStory("test", alice, aliceDM, "")
	h := handoffOf(t, r.ops())
	r.restart(nil)
	r.ops()
	if res := r.report(h.ID, aliceDM, true, ""); !empty(res) {
		t.Errorf("the report %+v", res)
	}
	r.clock.advance(time.Minute)
	if ops := r.ops(); len(ops) != 0 {
		t.Fatalf("ops %+v", ops)
	}
	if got := words(r.story("", aliceDM, alice, false)); got != "Resuming 📖 Test Run" {
		t.Errorf("/story %q", got)
	}
}

// TestGroupResume: /story in a group with a story on in the DM resumes
// it there, the story going on meanwhile; once the post went, an open
// question is asked again.
func TestGroupResume(t *testing.T) {
	r := groupRig(t, "discord", nil)
	r.story("test", aliceDM, alice, true)
	r.clock.advance(time.Minute)
	r.ops()
	r.groupStory("", alice, aliceDM, "")
	h := handoffOf(t, r.ops())
	if h.Text != "Resuming 📖 Test Run" || r.chatState(aliceDM).Play.Paused {
		t.Fatalf("the DM post %+v", h)
	}
	p := r.playOf(aliceDM)
	p.MaxImages, p.EditVideo, p.EditImages = 4, true, true
	res := r.report(h.ID, aliceDM, true, "")
	if res.Meta == nil || res.Meta.Watch == nil {
		t.Errorf("no watch %+v", res)
	}
	if p.MaxImages != 4 || !p.EditVideo || !p.EditImages {
		t.Error("the report lost what the DM can do")
	}
	ops := r.ops()
	if len(ops) != 3 || ops[0].Op != "react" || ops[2].Op != "post" || ops[2].Chat != aliceDM || len(ops[2].Buttons) != 2 {
		t.Errorf("after the report %+v", ops)
	}
}

// TestHeldHandoff: a handoff post held for the DM's rate is found by its
// outbox ID once it goes.
func TestHeldHandoff(t *testing.T) {
	r := groupRig(t, "discord", map[string]string{"STORY_RATE": "1", "STORY_BURST": "1"})
	r.story("test", aliceDM, alice, false)
	r.clock.advance(2 * time.Second)
	r.ops() // Line one. took the token
	r.groupStory("", alice, aliceDM, "")
	r.s.mu.Lock()
	held := 0
	for k := range r.s.handoffs {
		if strings.HasPrefix(k, aliceDM+" "+heldPrefix) {
			held++
		}
	}
	r.s.mu.Unlock()
	if held != 1 {
		t.Fatalf("%d handoffs held", held)
	}
	r.clock.advance(2 * time.Minute)
	h := handoffOf(t, r.ops())
	r.report(h.ID, aliceDM, true, "")
	var reacted bool
	for _, o := range r.ops() {
		reacted = reacted || o.Op == "react"
	}
	if !reacted {
		t.Error("no reaction for a held handoff")
	}
}

// TestUpgradeStopsGroupPlay: a group's playthrough saved before stories
// left groups is stopped at start, its posts still in the outbox left
// out; a DM's goes on.
func TestUpgradeStopsGroupPlay(t *testing.T) {
	r := newRig(t, nil)
	r.c.close()
	r.s.stopTimers()
	now := r.clock.Now().Format(time.RFC3339)
	old := `{"chats":{"c_group":{"play":{"story":"test","passage":"Start","vars":{},"choices":[{"text":"Go left","target":"Left"},{"text":"Go right","target":"Right"}],` +
		`"open":true,"askPost":"x.4","askText":"Line two.","due":"0001-01-01T00:00:00Z","step":1,"group":true,"active":"` + now + `","buttons":true,"watch":"story.old"}},` +
		`"c_alice":{"play":{"story":"test","passage":"Right","vars":{},"due":"` + now + `","step":1,"active":"` + now + `"}}},` +
		`"outbox":[{"op":{"id":"x.5","op":"post","chat":"c_group","text":"Hi, group."},"queued":"` + now + `"},` +
		`{"op":{"id":"x.6","op":"post","chat":"c_alice","text":"Hi, Alice."},"queued":"` + now + `"}]}`
	if err := os.WriteFile(filepath.Join(r.dir, "story.json"), []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	r.start(nil)
	ops := r.ops()
	var texts []string
	var stopped, unwatched bool
	for _, o := range ops {
		texts = append(texts, o.Text)
		stopped = stopped || o.Op == "buttons" && o.Chat == group && o.Post == "x.4" && o.Buttons[0][0].Label == "■ Stopped"
		unwatched = unwatched || o.Op == "unwatch" && o.Chat == group && o.Watch == "story.old"
		if o.Op == "post" && o.Chat == group {
			t.Errorf("a post to the group %+v", o)
		}
	}
	if !stopped || !unwatched || !slices.Contains(texts, "Hi, Alice.") {
		t.Errorf("ops %+v", ops)
	}
	if r.hasChat(group) {
		t.Error("the group's chat kept")
	}
	if !strings.Contains(r.logs.String(), "1 group playthroughs stopped: stories play in DMs now") || !strings.Contains(r.logs.String(), ", 1 ops held") {
		t.Errorf("log:\n%s", r.logs)
	}
	r.s.save()
	data, _ := os.ReadFile(filepath.Join(r.dir, "story.json"))
	var st saved
	if err := json.Unmarshal(data, &st); err != nil || st.Chats[group] != nil || st.Chats[aliceDM] == nil {
		t.Errorf("saved %s (%v)", data, err)
	}
	r.clock.advance(time.Minute)
	if p := r.posts(); !slices.ContainsFunc(p, func(s string) bool { return strings.HasPrefix(s, "— The End") }) {
		t.Errorf("Alice's story didn't go on: %q", p)
	}
}

// TestStopWords: /story cancel, quit and end stop the story, as /story
// stop does.
func TestStopWords(t *testing.T) {
	r := newRig(t, nil)
	for _, w := range []string{"stop", "cancel", "quit", "end"} {
		r.story("test", aliceDM, alice, false)
		if got := words(r.story(w, aliceDM, alice, false)); got != "_[The story is stopped. /story lists them.]_" {
			t.Errorf("/story %s: %q", w, got)
		}
		if r.chatState(aliceDM).Play != nil {
			t.Errorf("/story %s left the play on", w)
		}
	}
}

// TestGroupHandoffEdges: a report from another chat is ignored, the
// handoff kept; a failed list leaves no list post in a DM with state; and
// a story picked up in the DM before its report isn't started twice.
func TestGroupHandoffEdges(t *testing.T) {
	r := groupRig(t, "discord", nil)
	r.writeTales("tale_en", "tale_de")
	r.story("stop", aliceDM, alice, false) // Alice's DM has state
	r.groupStory("", alice, aliceDM, "")
	h := handoffOf(t, r.ops())
	if res := r.report(h.ID, bobChat, true, ""); !empty(res) {
		t.Errorf("another chat's report %+v", res)
	}
	if ops := r.ops(); len(ops) != 0 {
		t.Errorf("another chat's report did %+v", ops)
	}
	if st := r.chatState(aliceDM); st.ListPost != h.ID {
		t.Fatalf("the list post %q", st.ListPost)
	}
	r.report(h.ID, aliceDM, false, addon.ReportFailed)
	if st := r.chatState(aliceDM); !r.hasChat(aliceDM) || st.ListPost != "" {
		t.Errorf("after a failed list: kept %v, list post %q", r.hasChat(aliceDM), st.ListPost)
	}
	r.ops()

	r.groupStory("test", alice, aliceDM, "")
	h = handoffOf(t, r.ops())
	if got := words(r.story("", aliceDM, alice, false)); got != "Resuming 📖 Test Run" {
		t.Fatalf("/story in the DM %q", got)
	}
	r.report(h.ID, aliceDM, true, "")
	r.clock.advance(2 * time.Second)
	if p := r.posts(); len(p) != 1 || p[0] != "Line one." {
		t.Errorf("the first line %q", p)
	}
	r.clock.advance(time.Minute)
	n := 0
	for _, p := range r.posts() {
		if p == "Line one." {
			n++
		}
	}
	if n != 0 {
		t.Errorf("the first line again, %d times", n)
	}
}

// otherStory writes a second story, other, in the rig's stories, and
// restarts it with vars.
func (r *rig) otherStory(vars map[string]string) {
	r.t.Helper()
	writeStory(r.t, filepath.Join(r.dir, "stories"), "other", ":: StoryTitle\nAlice and Bob\n\n:: Start\nBob waves.\n")
	r.restart(vars)
}

// TestGroupStoryRefused: a group's /story whose DM post the outbox
// refuses leaves the story on in the DM as it was, nothing sent there.
func TestGroupStoryRefused(t *testing.T) {
	r := groupRig(t, "discord", nil)
	r.otherStory(nil)
	r.story("test", aliceDM, alice, true)
	r.clock.advance(time.Minute)
	r.ops()
	before := r.chatState(aliceDM)
	r.s.mu.Lock()
	r.s.stories["other"].Title = strings.Repeat("A", 3<<20) // too big to post
	r.s.mu.Unlock()
	if got := words(r.groupStory("other", alice, aliceDM, "")); got != "_[That couldn't be sent. Try again later.]_" {
		t.Fatalf("the group's answer %q", got)
	}
	for _, o := range r.ops() {
		if o.Chat == aliceDM {
			t.Errorf("the DM got %+v", o)
		}
	}
	after := r.chatState(aliceDM)
	if after.Play == nil || after.Play.Story != "test" || after.Play.Run != before.Play.Run || after.Run != before.Run || after.Play.Paused {
		t.Errorf("the DM's play %+v, was %+v", after.Play, before.Play)
	}
	r.s.mu.Lock()
	n := len(r.s.handoffs)
	r.s.mu.Unlock()
	if n != 0 {
		t.Errorf("%d handoffs kept", n)
	}
}

// TestHeldHandoffStart: a story started from a group, its DM post held
// for the DM's rate, keeps that post as the story it replaces stops, and
// plays once the post went.
func TestHeldHandoffStart(t *testing.T) {
	vars := map[string]string{"STORY_RATE": "1", "STORY_BURST": "1"}
	r := groupRig(t, "discord", vars)
	r.otherStory(vars)
	r.story("test", aliceDM, alice, false)
	r.clock.advance(2 * time.Second)
	r.ops() // Line one. took the token
	r.groupStory("other", alice, aliceDM, "")
	if p := r.chatState(aliceDM).Play; p == nil || p.Story != "other" || !p.Paused || len(r.chatState(aliceDM).Held) == 0 {
		t.Fatalf("the DM's play %+v, not held", p)
	}
	r.clock.advance(2 * time.Minute)
	h := handoffOf(t, r.ops())
	if h.Text != "Starting 📖 Alice and Bob\nSend /story stop to stop playing." {
		t.Fatalf("the DM post %+v", h)
	}
	r.report(h.ID, aliceDM, true, "")
	r.clock.advance(2 * time.Minute)
	if p := r.posts(); !slices.Contains(p, "Bob waves.") {
		t.Errorf("the story didn't play: %q", p)
	}
}

// TestHeldHandoffDropped: a story started from a group whose held DM post
// is dropped, as the story is stopped in the DM first, leaves no handoff
// and says so in the log.
func TestHeldHandoffDropped(t *testing.T) {
	vars := map[string]string{"STORY_RATE": "1", "STORY_BURST": "1"}
	r := groupRig(t, "discord", vars)
	r.otherStory(vars)
	r.story("test", aliceDM, alice, false)
	r.clock.advance(2 * time.Second)
	r.ops()
	r.groupStory("other", alice, aliceDM, "")
	r.story("stop", aliceDM, alice, false)
	r.s.mu.Lock()
	n := len(r.s.handoffs)
	r.s.mu.Unlock()
	if n != 0 {
		t.Errorf("%d handoffs kept", n)
	}
	r.clock.advance(5 * time.Minute)
	for _, o := range r.ops() {
		if o.Report != "" || o.Chat == group {
			t.Errorf("after the stop %+v", o)
		}
	}
	if !strings.Contains(r.logs.String(), "a story's DM post was dropped before it went") {
		t.Errorf("log:\n%s", r.logs)
	}
}
