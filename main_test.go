package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/story"
)

// The chats and people of the tests: Alice's and Bob's DMs with the bot,
// and a group Alice and Bob are in.
const (
	aliceDM = "c_alice"
	bobChat = "c_bob"
	group   = "c_group"
	alice   = "u_alice"
	bob     = "u_bob"
)

// fakeClock is a clock that moves only when a test advances it, firing
// the timers that come due, in order.
type fakeClock struct {
	mu     sync.Mutex
	now    time.Time
	timers []*fakeTimer
}

type fakeTimer struct {
	c    *fakeClock
	at   time.Time
	f    func()
	done bool
}

func (t *fakeTimer) Stop() bool {
	t.c.mu.Lock()
	defer t.c.mu.Unlock()
	was := !t.done
	t.done = true
	return was
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) AfterFunc(d time.Duration, f func()) stopper {
	c.mu.Lock()
	defer c.mu.Unlock()
	t := &fakeTimer{c: c, at: c.now.Add(d), f: f}
	c.timers = append(c.timers, t)
	return t
}

// advance moves the clock on by d, firing each timer as its time comes,
// including those the fired ones set.
func (c *fakeClock) advance(d time.Duration) {
	c.mu.Lock()
	end := c.now.Add(d)
	c.mu.Unlock()
	for {
		c.mu.Lock()
		sort.SliceStable(c.timers, func(i, j int) bool { return c.timers[i].at.Before(c.timers[j].at) })
		var next *fakeTimer
		for _, t := range c.timers {
			if !t.done && !t.at.After(end) {
				next = t
				break
			}
		}
		if next == nil {
			c.now = end
			c.mu.Unlock()
			return
		}
		next.done = true
		if next.at.After(c.now) {
			c.now = next.at
		}
		c.mu.Unlock()
		next.f()
	}
}

// writeStory writes a story file id.twee in dir.
func writeStory(t *testing.T, dir, id, src string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, id+".twee"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
}

// testStory is the tests' story: a choice, a variable, a wait and two
// endings.
const testStory = `:: StoryTitle
Test Run

:: Start
Line one.
Line two.
<<choice [[Go left|Left]]>> | <<choice [[Go right|Right]]>>

:: Left
<<set $seen = 1>>
You went left.
[[delay 10m|After]]

:: Right
You went right.

:: After
<<if $seen is 1>>You remember the left path.<<endif>>
All done.
`

// rig is a server on a fake clock with its stories in a temp dir, and a
// bot client connected to it.
type rig struct {
	t      *testing.T
	clock  *fakeClock
	dir    string
	logs   *syncBuffer
	s      *server
	c      *client
	at     string                     // the outbox cursor read up to
	model  func(prompt string) string // the bot's model, if it offers one
	typing int                        // typing ops read
	// caps is what the bot offers beyond buttons and reply watches: its
	// network ("telegram" if none) and DMs from groups with reports.
	caps addon.Capability
}

func newRig(t *testing.T, vars map[string]string) *rig {
	t.Helper()
	dir := t.TempDir()
	stories := filepath.Join(dir, "stories")
	os.MkdirAll(stories, 0o700)
	writeStory(t, stories, "test", testStory)
	r := &rig{t: t, clock: &fakeClock{now: time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)}, dir: dir, logs: &syncBuffer{}, at: "0"}
	r.start(vars)
	return r
}

// start (re)starts the server on the rig's state dir, and connects.
func (r *rig) start(vars map[string]string) {
	r.t.Helper()
	all := map[string]string{"STORY_STATE_DIR": r.dir}
	for k, v := range vars {
		all[k] = v
	}
	cfg, err := loadConfig(func(k string) string { return all[k] })
	if err != nil {
		r.t.Fatal(err)
	}
	r.s, err = newServer(cfg, r.clock, log.New(r.logs, "", 0))
	if err != nil {
		r.t.Fatal(err)
	}
	caps := r.caps
	caps.Buttons, caps.WatchReplies = true, true
	r.c = connectCaps(r.t, r.s, caps, r.model)
	r.at = "0"
}

// restart stops the server, as a restart does, and starts it again.
func (r *rig) restart(vars map[string]string) {
	r.t.Helper()
	r.c.outbox(r.at) // read past what was read, as the bot does, so it is let go
	r.c.close()
	r.s.stopTimers()
	r.s.save()
	r.start(vars)
}

// ops is the ops queued since the last call, but typing ops, which are
// counted in r.typing.
func (r *rig) ops() []outboxOp {
	r.t.Helper()
	p := r.c.outbox(r.at)
	r.at = p.Cursor
	var out []outboxOp
	for _, o := range p.Ops {
		if o.Op == "typing" {
			r.typing++
			continue
		}
		out = append(out, o)
	}
	return out
}

// posts is the text of the posts queued since the last call.
func (r *rig) posts() []string {
	var out []string
	for _, o := range r.ops() {
		if o.Op == "post" {
			out = append(out, o.Text)
		}
	}
	return out
}

// story is /story args by user in chat, showing buttons where buttons.
func (r *rig) story(args, chat, user string, buttons bool) toolResult {
	r.t.Helper()
	ctx := from(chat, user, r.clock.Now())
	ctx.Buttons = buttons
	return r.c.tool(storyTool, map[string]string{"args": args}, ctx)
}

// pick is /pick args.
func (r *rig) pick(args, chat, user string) string {
	r.t.Helper()
	return words(r.c.tool(pickTool, map[string]string{"args": args}, from(chat, user, r.clock.Now())))
}

// press is a press of data on a button: the text the presser is shown.
func (r *rig) press(data, chat, user string) string {
	r.t.Helper()
	res := r.pressResult(data, chat, user)
	if len(res.Content) > 1 || res.Meta != nil && res.Meta.Toast != "" {
		r.t.Fatalf("a press answered with a toast or more than one text: %+v", res)
	}
	return words(res)
}

// pressResult is a press of data on a button: the whole answer.
func (r *rig) pressResult(data, chat, user string) toolResult {
	r.t.Helper()
	var res toolResult
	pressed := from(chat, user, r.clock.Now())
	pressed.Buttons = true // a press is in a chat that shows buttons
	r.c.result("tools/call", map[string]any{
		"name": pressTool, "arguments": map[string]string{"press": data},
		"_meta": map[string]any{vendor + "context": pressed},
	}, &res)
	return res
}

// TestPlayDM plays the test story in a DM with no buttons: lines in
// order with pauses, the choice with /pick, a wait, a variable, and the
// ending with its count.
func TestPlayDM(t *testing.T) {
	r := newRig(t, nil)
	res := r.story("", aliceDM, alice, false)
	if got := words(res); !strings.Contains(got, "\nTest Run\n") {
		t.Fatalf("list %q", got)
	}
	res = r.story("test", aliceDM, alice, false)
	if words(res) != "Starting 📖 Test Run\nSend /story stop to stop playing." || res.Meta == nil || res.Meta.Watch == nil || res.Meta.Buttons != nil {
		t.Fatalf("start %+v", res)
	}
	if p := r.posts(); len(p) != 0 {
		t.Fatalf("a line before its pause: %q", p)
	}
	r.clock.advance(2 * time.Second)
	if p := r.posts(); len(p) != 1 || p[0] != "Line one." {
		t.Fatalf("first line %q", p)
	}
	r.clock.advance(time.Minute)
	ops := r.ops()
	if len(ops) != 1 || ops[0].Text != "Line two.\n\na. _Go left_\nb. _Go right_" || ops[0].Buttons != nil || ops[0].OnPress != "" {
		t.Fatalf("the question %+v", ops)
	}
	if got := r.pick("3", aliceDM, alice); got != "Pick one of the choices shown above." {
		t.Errorf("a pick out of range: %q", got)
	}
	if got := r.pick("1", aliceDM, alice); got != "" { // the story going on is answer enough
		t.Fatalf("pick %q", got)
	}
	if got := r.pick("1", aliceDM, alice); got != "There's no choice to make right now." {
		t.Errorf("a second pick: %q", got)
	}
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) != 2 || p[0] != "You went left." || p[1] != "_[user is away]_" {
		t.Fatalf("after the pick %q", p)
	}
	r.clock.advance(9 * time.Minute)
	if p := r.posts(); len(p) != 0 {
		t.Fatalf("a line during the wait: %q", p)
	}
	r.clock.advance(2 * time.Minute)
	p := r.posts()
	if len(p) != 3 || p[0] != "You remember the left path." || p[1] != "All done." ||
		p[2] != "— The End —\n1 of 2 endings found.\n/story restart to play again.\n/story fast for fast mode." {
		t.Fatalf("after the wait %q", p)
	}
	if strings.Contains(r.logs.String(), "Line one") || strings.Contains(r.logs.String(), "Go left") {
		t.Errorf("story text reached the log:\n%s", r.logs)
	}
}

// TestSystemLineTyping: a line wholly in square brackets, the app's own,
// shows no "typing…" before it, in italics or not, and comes 2 seconds
// after the line before; the line after it is typed.
func TestSystemLineTyping(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "sys", ":: Start\nHi, Bob.\n[Bob is away]\n_[Alice waits]_\nBack now.\n")
	r.restart(nil)
	r.story("sys", aliceDM, alice, false)
	var posts []string
	var at []int // tenths of a second
	since := 0   // the typing ops as the last line was posted, the next's typing starting at once
	for i := 0; i < 300 && len(posts) < 4; i++ {
		before := r.typing
		r.clock.advance(100 * time.Millisecond)
		p := r.posts()
		for _, x := range p {
			if (x == "_[Bob is away]_" || x == "_[Alice waits]_") && before != since {
				t.Errorf("typing before %q", x)
			}
			at = append(at, i+1)
		}
		if len(p) > 0 {
			since = r.typing
		}
		posts = append(posts, p...)
	}
	if len(at) == 4 && (at[1]-at[0] != 20 || at[2]-at[1] != 20) {
		t.Errorf("system lines not 2 seconds apart: %v", at)
	}
	if !slices.Equal(posts, []string{"Hi, Bob.", "_[Bob is away]_", "_[Alice waits]_", "Back now."}) {
		t.Fatalf("posted %q", posts)
	}
	if r.typing == 0 {
		t.Errorf("no typing at all")
	}
}

// TestReadingPause: a line waits for the line before it to be read,
// whatever its own length; only the wait's last part, as long as the
// line takes to type (its own reading time), shows "typing…": after a
// long line and before a short one, the wait is idle first; before a
// longer one, it is typing throughout. Typing survives a restart.
func TestReadingPause(t *testing.T) {
	r := newRig(t, nil)
	long := "Alice " + strings.Repeat("waits and ", 9) + "goes"                                                                                            // 100 characters: 11s to read
	longer := "Bob " + strings.Repeat("reads and ", 15) + "sleeps"                                                                                         // 160
	writeStory(t, filepath.Join(r.dir, "stories"), "pace", ":: StorySettings\npace: 1s + 100ms a character\n\n:: Start\n"+long+"\nHi, Bob.\n"+longer+"\n") // "Hi, Bob.": 1.8s
	r.restart(nil)
	r.story("pace", aliceDM, alice, false)
	r.clock.advance(2 * time.Second)
	if p := r.posts(); !slices.Equal(p, []string{long}) || r.typing == 0 {
		t.Fatalf("the first line %q, %d typing", p, r.typing)
	}
	// Long then short: 11 seconds, idle for 9.2, then the short line's
	// 1.8 typing, kept across a restart.
	r.typing = 0
	r.restart(nil)
	r.clock.advance(time.Millisecond)
	r.clock.advance(9200*time.Millisecond - 2*time.Millisecond)
	if p := r.posts(); len(p) != 0 || r.typing != 0 {
		t.Fatalf("while the long line is read: %q, %d typing", p, r.typing)
	}
	r.clock.advance(time.Millisecond)
	if p := r.posts(); len(p) != 0 || r.typing != 1 {
		t.Fatalf("typing the short line: %q, %d typing", p, r.typing)
	}
	r.clock.advance(1800*time.Millisecond - time.Millisecond)
	if p := r.posts(); len(p) != 0 {
		t.Fatalf("the short line too soon %q", p)
	}
	r.clock.advance(time.Millisecond)
	if p := r.posts(); !slices.Equal(p, []string{"Hi, Bob."}) || r.typing != 2 {
		t.Fatalf("the short line %q, %d typing", p, r.typing)
	}
	// Short then long: the short line's 1.8 seconds, the long line's
	// length aside, typing throughout.
	r.clock.advance(1800*time.Millisecond - time.Millisecond)
	if p := r.posts(); len(p) != 0 {
		t.Fatalf("the long line too soon %q", p)
	}
	r.clock.advance(time.Millisecond)
	if p := r.posts(); !slices.Equal(p, []string{longer}) {
		t.Fatalf("the long line %q", p)
	}
}

// TestButtons plays with buttons: the question carries the choices as its
// buttons; a press continues and marks the choice, posting nothing more;
// a stale or repeated press is refused.
func TestButtons(t *testing.T) {
	r := newRig(t, nil)
	res := r.story("test", bobChat, alice, true)
	if words(res) != "Starting 📖 Test Run\nSend /story stop to stop playing." || res.Meta == nil || res.Meta.Buttons != nil {
		t.Fatalf("start %+v", res)
	}
	if w := res.Meta.Watch; w == nil || !strings.HasPrefix(w.ID, watchID+".") || !w.Replies || w.Tool != replyTool || w.Pattern != "" {
		t.Fatalf("watch %+v", res.Meta.Watch)
	}
	r.clock.advance(time.Minute)
	ops := r.ops()
	if len(ops) != 2 || ops[0].Text != "Line one." || ops[0].Buttons != nil {
		t.Fatalf("lines %+v", ops)
	}
	q := ops[1]
	if q.Op != "post" || q.Text != "Line two." || q.OnPress != pressTool || len(q.Buttons) != 2 ||
		q.Buttons[0][0] != (addon.Button{Label: "Go left", Data: "c.1.1.1"}) || q.Buttons[1][0] != (addon.Button{Label: "Go right", Data: "c.1.1.2"}) {
		t.Fatalf("the question %+v", q)
	}
	if why := checkButtons(q.Buttons); why != "" {
		t.Errorf("the bot would refuse the buttons: %s", why)
	}
	if got := r.press("p0.1", bobChat, bob); got != "That choice has passed." {
		t.Errorf("an old press: %q", got)
	}
	if got := r.press("c.1.1.2", bobChat, bob); got != "" {
		t.Fatalf("press %q", got)
	}
	ops = r.ops()
	if len(ops) != 1 || ops[0].Op != "buttons" || ops[0].Post != q.ID || ops[0].Chat != bobChat || ops[0].Text != q.Text ||
		len(ops[0].Buttons) != 2 || ops[0].Buttons[0][0] != (addon.Button{Label: "Go left", Data: "c.1.1.1"}) ||
		ops[0].Buttons[1][0] != (addon.Button{Label: "✓ Go right", Data: "c.1.1.2", Highlight: true}) {
		t.Fatalf("after the press %+v", ops)
	}
	if why := checkButtons(ops[0].Buttons); why != "" {
		t.Errorf("the bot would refuse the marked buttons: %s", why)
	}
	if got := r.press("c.1.1.2", bobChat, alice); got != "Already chosen." {
		t.Errorf("the mark pressed: %q", got)
	}
	// Buttons of older versions: "done", and p<step>.<n>.
	if got := r.press("done", bobChat, alice); got != "Already chosen." {
		t.Errorf("an old mark pressed: %q", got)
	}
	if got := r.press("p1.1", bobChat, alice); got != "There's no choice to make right now." {
		t.Errorf("a stale press: %q", got)
	}
	r.clock.advance(time.Minute)
	var ended bool
	for _, o := range r.ops() {
		ended = ended || o.Op == "post" && strings.HasPrefix(o.Text, "— The End —")
	}
	if !ended {
		t.Fatal("no ending")
	}
}

// TestAsk covers how a question is asked: /pick marks the buttons too;
// a choice with no line before it is asked on its own; long choice labels
// are shortened on their buttons; /story asks an open choice again; and
// stopping marks the question.
func TestAsk(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "bare", `:: Start
<<choice [[A choice whose words are far too long for a button|End]]>> <<choice [[Short|End]]>>

:: End
Done.
`)
	r.restart(nil)
	r.story("bare", aliceDM, alice, true)
	r.clock.advance(time.Minute)
	ops := r.ops()
	if len(ops) != 1 || ops[0].Text != statusLine("Choices") ||
		len(ops[0].Buttons) != 2 || ops[0].Buttons[0][0].Label != fitLabel("A choice whose words are far too long for a button") || ops[0].Buttons[1][0].Label != "Short" {
		t.Fatalf("inline choices %+v", ops)
	}
	// Asked again by /story, as a new message with fresh buttons, the
	// earlier one's pointing to it; /pick marks the newest.
	first := ops[0].ID
	r.story("", aliceDM, alice, true)
	ops = r.ops()
	if len(ops) != 2 || ops[0].Op != "buttons" || ops[0].Post != first || ops[0].Buttons[0][0] != (addon.Button{Label: "↓ Asked again below", Data: "again"}) ||
		ops[1].Text != statusLine("Choices") || len(ops[1].Buttons) != 2 {
		t.Fatalf("asked again %+v", ops)
	}
	if got := r.press("again", aliceDM, alice); got != "Answer the question asked below." {
		t.Errorf("an earlier asking's button: %q", got)
	}
	again := ops[1].ID
	if got := r.pick("1", aliceDM, alice); got != "" {
		t.Fatalf("pick %q", got)
	}
	ops = r.ops()
	if len(ops) != 1 || ops[0].Op != "buttons" || ops[0].Post != again || ops[0].Buttons[0][0].Label != "✓ A choice whose words are far too long…" {
		t.Fatalf("marked %+v", ops)
	}

	// Stopping marks an open question.
	r.story("test", aliceDM, alice, true)
	r.clock.advance(time.Minute)
	var q outboxOp
	for _, o := range r.ops() {
		if len(o.Buttons) > 0 {
			q = o
		}
	}
	r.story("stop", aliceDM, alice, true)
	ops = r.ops()
	if len(ops) != 2 || ops[0].Op != "buttons" || ops[0].Post != q.ID || ops[0].Buttons[0][0].Label != "■ Stopped" ||
		ops[1].Op != "unwatch" || !strings.HasPrefix(ops[1].Watch, watchID+".") {
		t.Fatalf("stopped %+v", ops)
	}
}

// TestLongWaitPauses: a wait that ends past the posting window says so,
// pauses, and /story carries on with what was due.
func TestLongWaitPauses(t *testing.T) {
	r := newRig(t, nil)
	dir := filepath.Join(r.dir, "stories")
	writeStory(t, dir, "long", ":: Start\nBefore.\n[[delay 2d|Later]]\n:: Later\nAfter two days.\n")
	r.restart(nil)
	r.story("long", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	p := r.posts()
	if len(p) != 3 || p[0] != "Before." || p[1] != "_[user is away]_" || !strings.Contains(p[2], "goes on in 2 days") || !strings.Contains(p[2], "/story") {
		t.Fatalf("before the wait %q", p)
	}
	r.clock.advance(3 * 24 * time.Hour)
	if p := r.posts(); len(p) != 0 {
		t.Fatalf("a post past the window: %q", p)
	}
	if !strings.Contains(r.logs.String(), "paused") {
		t.Errorf("no pause in the log")
	}
	r.story("continue", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) < 1 || p[0] != "After two days." {
		t.Fatalf("after /story continue %q", p)
	}
}

// TestRestart: a playthrough mid-wait survives a restart, and goes on at
// its time.
func TestRestart(t *testing.T) {
	r := newRig(t, nil)
	r.story("test", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	r.pick("1", aliceDM, alice)
	r.clock.advance(time.Minute)
	r.posts()
	r.restart(nil)
	r.clock.advance(5 * time.Minute)
	if p := r.posts(); len(p) != 0 {
		t.Fatalf("early after a restart: %q", p)
	}
	r.clock.advance(5 * time.Minute)
	if p := r.posts(); len(p) != 3 || p[0] != "You remember the left path." {
		t.Fatalf("after a restart %q", p)
	}
}

// TestStopRestart: /story stop ends it; /story restart begins again.
func TestStopRestart(t *testing.T) {
	r := newRig(t, nil)
	r.story("test", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	if got := words(r.story("stop", aliceDM, alice, false)); got != "_[The story is stopped. /story lists them.]_" {
		t.Errorf("stop %q", got)
	}
	r.story("test", aliceDM, alice, false)
	if got := words(r.story("Cancel", aliceDM, alice, false)); got != "_[The story is stopped. /story lists them.]_" {
		t.Errorf("cancel %q", got)
	}
	r.posts()
	r.clock.advance(time.Hour)
	if p := r.posts(); len(p) != 0 {
		t.Fatalf("a post after stop: %q", p)
	}
	if got := words(r.story("restart", aliceDM, alice, false)); got != "_[No story is on. /story lists them.]_" {
		t.Errorf("restart with none %q", got)
	}
	r.story("test", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	r.pick("2", aliceDM, alice)
	r.posts()
	if got := words(r.story("restart", aliceDM, alice, false)); got != "🔄 Test Run" {
		t.Errorf("restart %q", got)
	}
	r.clock.advance(5 * time.Second)
	if p := r.posts(); len(p) == 0 || p[0] != "Line one." {
		t.Fatalf("after restart %q", p)
	}
	if got := words(r.story("nope", aliceDM, alice, false)); !strings.HasPrefix(got, "There's no story called nope.") {
		t.Errorf("unknown story %q", got)
	}
}

// TestCheckCommand checks the sample, and a file with problems.
func TestCheckCommand(t *testing.T) {
	var out bytes.Buffer
	if code := checkFiles([]string{"-v", "stories/relay.twee"}, &out); code != 0 || !strings.Contains(out.String(), "ok, 12 passages, 2 endings") {
		t.Errorf("sample: %d %s", code, out.String())
	}
	bad := filepath.Join(t.TempDir(), "bad.twee")
	os.WriteFile(bad, []byte(":: Start\n[[Nowhere]]\n"), 0o600)
	out.Reset()
	if code := checkFiles([]string{"-v", bad}, &out); code != 0 || !strings.Contains(out.String(), "isn't a passage") {
		t.Errorf("bad: %d %s", code, out.String())
	}
	// Passages no path reaches: a line for the block, or, with -vv, each.
	lost := filepath.Join(t.TempDir(), "lost.twee")
	os.WriteFile(lost, []byte(":: Start\nHi, Alice.\n:: Bob\n[[Carol]]\n:: Carol\nBye.\n"), 0o600)
	out.Reset()
	if code := checkFiles([]string{"-v", lost}, &out); code != 0 || strings.Count(out.String(), "\n") != 1 || !strings.Contains(out.String(), `"Bob": no path from Start reaches it, nor the 1 other passage linked with it`) {
		t.Errorf("block: %d %s", code, out.String())
	}
	out.Reset()
	if code := checkFiles([]string{"-vv", lost}, &out); code != 0 || strings.Count(out.String(), "no path from Start reaches it\n") != 2 {
		t.Errorf("-v: %d %s", code, out.String())
	}
	out.Reset()
	if code := checkFiles([]string{"-v", lost, "-vv"}, &out); code != 0 || strings.Count(out.String(), "no path from Start reaches it\n") != 2 {
		t.Errorf("-v last: %d %s", code, out.String())
	}
	out.Reset()
	t.Chdir(filepath.Dir(lost)) // with no file, the current folder
	if code := checkFiles([]string{"-vv"}, &out); code != 0 || !strings.Contains(out.String(), "lost.twee: ") {
		t.Errorf("-vv alone: %d %s", code, out.String())
	}
	// With no flag: only what can't be played, then a count; --verbose is -v.
	out.Reset()
	if code := checkFiles([]string{lost}, &out); code != 0 || out.String() != "lost — 1 language, 1 note\n1 story checked; all can be played. storyengine check -v shows the notes.\n" {
		t.Errorf("quiet: %d %q", code, out.String())
	}
	out.Reset()
	if code := checkFiles([]string{lost, "--verbose"}, &out); code != 0 || !strings.Contains(out.String(), `"Bob": no path from Start reaches it`) {
		t.Errorf("--verbose: %d %s", code, out.String())
	}
	gone := filepath.Join(t.TempDir(), "gone.twee")
	out.Reset()
	if code := checkFiles([]string{gone, lost}, &out); code != 1 || !strings.HasPrefix(out.String(), gone+": ") || !strings.HasSuffix(out.String(), "\ngone — 1 error above\nlost — 1 language, 1 note\n2 stories checked; 1 with errors. storyengine check -v shows the notes.\n") {
		t.Errorf("quiet, an error: %d %q", code, out.String())
	}
	// The stories folder itself: each story in it on its own.
	t.Setenv("STORY_DIR", "")
	dir := filepath.Join(t.TempDir(), "stories")
	os.Mkdir(dir, 0o700)
	os.WriteFile(filepath.Join(dir, "alice.twee"), []byte(":: Start\nHi, Bob.\n"), 0o600)
	os.WriteFile(filepath.Join(dir, "bob.twee"), []byte(":: Start\nHi, Alice.\n"), 0o600)
	out.Reset()
	if code := checkFiles([]string{"-v", dir}, &out); code != 0 || strings.Count(out.String(), ": ok, ") != 2 {
		t.Errorf("stories folder: %d %s", code, out.String())
	}
}

// checkButtons is why the bot would refuse a buttons grid, or "".
func checkButtons(rows [][]addon.Button) string {
	if len(rows) == 0 || len(rows) > 25 {
		return "rows"
	}
	seen := map[string]bool{}
	for _, row := range rows {
		if len(seen)+len(row) > 25 {
			return "too many buttons"
		}
		if len(row) == 0 || len(row) > 5 {
			return "columns"
		}
		for _, b := range row {
			if b.Label == "" || strings.TrimSpace(b.Label) != b.Label || utf8.RuneCountInString(b.Label) > maxLabel || b.Data == "" || len(b.Data) > 64 || seen[b.Data] {
				return "a button"
			}
			seen[b.Data] = true
		}
	}
	return ""
}

// --- the bot's side of the protocol, as the tests play it ---

// syncBuffer is a log a test can read while the server may write it.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// client drives a server over pipes, as signalbot would, and checks that
// every line the server writes is a valid JSON-RPC message.
type client struct {
	t      *testing.T
	s      *server
	in     *io.PipeWriter
	served chan error
	done   sync.WaitGroup
	stop   context.CancelFunc

	mu      sync.Mutex
	id      int
	waiting map[string]chan response
	model   func(prompt string) string // answers sampling requests; nil: none offered
	asked   []string                   // the prompts the model was given
	effort  []string                   // the reasoning each asked for, "" for the bot's
	wmu     sync.Mutex                 // one write to the server at a time
}

// modelFails, as the test model's answer, makes the sampling request fail.
const modelFails = "\x00fails"

// rpcIn is a message as the client reads it.
type rpcIn struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Result  json.RawMessage `json:"result"`
	Error   *rpcError       `json:"error"`
}

// connect serves s over pipes, and initializes the session as a bot that
// shows buttons if buttons.
func connect(t *testing.T, s *server, buttons bool, model func(string) string) *client {
	t.Helper()
	return connectCaps(t, s, addon.Capability{Buttons: buttons, WatchReplies: true}, model)
}

// connectCaps is connect, as a bot that offers caps, on Telegram if they
// name no network.
func connectCaps(t *testing.T, s *server, caps addon.Capability, model func(string) string) *client {
	t.Helper()
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	ctx, cancel := context.WithCancel(context.Background())
	c := &client{t: t, s: s, in: inW, served: make(chan error, 1), stop: cancel, waiting: map[string]chan response{}, model: model}
	go func() {
		err := s.srv.Run(ctx, inR, outW)
		outW.Close()
		c.served <- err
	}()
	c.done.Add(1)
	go func() {
		defer c.done.Done()
		c.read(outR)
	}()
	t.Cleanup(c.close)
	caps.Version = addon.Version
	if caps.Network == "" {
		caps.Network = "telegram"
	}
	all := map[string]any{"experimental": map[string]any{addon.KeyAddon: caps}}
	if model != nil {
		all["sampling"] = map[string]any{}
	}
	var r initializeResult
	c.result("initialize", map[string]any{
		"protocolVersion": protocolVersion,
		"capabilities":    all,
	}, &r)
	if r.ProtocolVersion != protocolVersion || r.ServerInfo.Name != "storyengine" {
		t.Fatalf("initialize: %+v", r)
	}
	return c
}

// read checks and dispatches each line the server writes.
func (c *client) read(r io.Reader) {
	sc := bufio.NewScanner(r)
	sc.Buffer(nil, 8<<20)
	for sc.Scan() {
		var m rpcIn
		dec := json.NewDecoder(bytes.NewReader(sc.Bytes()))
		if err := dec.Decode(&m); err != nil || dec.More() || m.JSONRPC != "2.0" {
			c.t.Errorf("stdout has a line that isn't one JSON-RPC message: %.200s", sc.Bytes())
			continue
		}
		if len(m.ID) > 0 && m.Method == "sampling/createMessage" {
			var req struct {
				Params addon.SampleRequest `json:"params"`
			}
			json.Unmarshal(sc.Bytes(), &req)
			prompt := req.Params.Messages[0].Content.Text
			c.mu.Lock()
			c.asked = append(c.asked, prompt)
			c.effort = append(c.effort, req.Params.Meta.Reasoning)
			model := c.model
			c.mu.Unlock()
			answer := model(prompt)
			if answer == modelFails {
				c.send(map[string]any{"jsonrpc": "2.0", "id": m.ID, "error": map[string]any{"code": -32603, "message": "no model"}})
				continue
			}
			res := addon.SampleResult{Role: "assistant", Content: addon.Content{Type: "text", Text: answer}, Model: "fake"}
			c.send(map[string]any{"jsonrpc": "2.0", "id": m.ID, "result": res})
			continue
		}
		if len(m.ID) > 0 && m.Method == "" {
			c.mu.Lock()
			ch := c.waiting[string(m.ID)]
			delete(c.waiting, string(m.ID))
			c.mu.Unlock()
			if ch != nil {
				ch <- response{ID: m.ID, Result: m.Result, Error: m.Error}
			}
		}
	}
}

// close ends the session as signalbot does, by closing stdin, and waits
// for the server to finish.
func (c *client) close() {
	if c.in == nil {
		return
	}
	c.wmu.Lock()
	c.in.Close()
	c.in = nil
	c.wmu.Unlock()
	select {
	case err := <-c.served:
		if err != nil {
			c.t.Errorf("serve: %v", err)
		}
	case <-time.After(5 * time.Second):
		c.t.Error("the server didn't stop")
	}
	c.stop()
	c.done.Wait()
}

// request sends a request and waits for its response.
func (c *client) request(method string, params any) response {
	c.t.Helper()
	c.mu.Lock()
	c.id++
	id := strconv.Itoa(c.id)
	ch := make(chan response, 1)
	c.waiting[id] = ch
	c.mu.Unlock()
	c.send(map[string]any{"jsonrpc": "2.0", "id": c.id, "method": method, "params": params})
	select {
	case r := <-ch:
		return r
	case <-time.After(time.Minute): // (a map drawn under the race detector on a busy machine takes over 15 s)
		c.t.Fatalf("no answer to %s", method)
	}
	return response{}
}

// send writes one message to the server.
func (c *client) send(m any) {
	data, err := json.Marshal(m)
	if err != nil {
		c.t.Error(err)
		return
	}
	c.wmu.Lock()
	defer c.wmu.Unlock()
	if c.in == nil {
		return
	}
	if _, err := c.in.Write(append(data, '\n')); err != nil {
		c.t.Error(err)
	}
}

// result is a request's result, which must not be an error.
func (c *client) result(method string, params any, v any) {
	c.t.Helper()
	r := c.request(method, params)
	if r.Error != nil {
		c.t.Fatalf("%s: error %d %s", method, r.Error.Code, r.Error.Message)
	}
	if err := json.Unmarshal(r.Result.(json.RawMessage), v); err != nil {
		c.t.Fatalf("%s: %v", method, err)
	}
}

// from is the context of a message sent at now by user in chat.
func from(chat, user string, now time.Time) callContext {
	return callContext{Chat: chat, Sender: user, Ref: "r_1", Addressed: true, Group: strings.HasPrefix(chat, "c_group"), Sent: now.Unix(),
		Deadline: time.Now().Add(15 * time.Second).Unix()}
}

// tool calls a tool as the bot does, with the message's context in _meta.
func (c *client) tool(name string, args map[string]string, ctx callContext) toolResult {
	c.t.Helper()
	var r toolResult
	c.result("tools/call", map[string]any{
		"name": name, "arguments": args,
		"_meta": map[string]any{vendor + "context": ctx},
	}, &r)
	return r
}

// outbox is the outbox page after cursor.
func (c *client) outbox(cursor string) outboxPage {
	c.t.Helper()
	var r readResult
	c.result("resources/read", uriParams{outboxURI + "/" + cursor}, &r)
	if len(r.Contents) != 1 {
		c.t.Fatalf("read %+v", r)
	}
	var p outboxPage
	if err := json.Unmarshal([]byte(r.Contents[0].Text), &p); err != nil {
		c.t.Fatal(err)
	}
	return p
}

// words is a tool result's text.
func words(r toolResult) string {
	var parts []string
	for _, c := range r.Content {
		if c.Type == "text" {
			parts = append(parts, c.Text)
		}
	}
	return strings.Join(parts, "\n")
}

// reply is a typed answer by user in chat, as the watch passes it.
func (r *rig) reply(text, chat, user string) toolResult {
	r.t.Helper()
	return r.c.tool(replyTool, map[string]string{"text": text}, from(chat, user, r.clock.Now()))
}

// waitPassage waits for chat's playthrough to reach passage, as a typed
// answer the model reads picks a choice without a word in the chat.
func (r *rig) waitPassage(chat, passage string) {
	r.t.Helper()
	for range 200 {
		r.s.mu.Lock()
		p := r.s.chats[chat].Play
		at := p != nil && p.Passage == passage
		r.s.mu.Unlock()
		if at {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	r.t.Fatalf("never reached %q", passage)
}

// waitPosts gathers posts until one is want, or fails after a while.
func (r *rig) waitPosts(want string) []string {
	r.t.Helper()
	var got []string
	for range 200 {
		got = append(got, r.posts()...)
		for _, p := range got {
			if p == want {
				return got
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	r.t.Fatalf("no post %q in %q", want, got)
	return nil
}

// TestTyped: a typed answer picks a choice by its number or words, or by
// what the model reads in it; one that picks none points to the question;
// one while no choice is open is told the story is going on; and each
// renews the watch, which ends with the story.
func TestTyped(t *testing.T) {
	r := newRig(t, nil)
	r.model = func(prompt string) string {
		if !strings.Contains(prompt, "before the question:\nLine one.\n") {
			return "no context"
		}
		if strings.Contains(prompt, "the other way") {
			return "2"
		}
		return "0"
	}
	r.restart(nil)
	const question = "Line two.\n\na. _Go left_\nb. _Go right_"

	r.story("test", aliceDM, alice, false)
	r.clock.advance(2 * time.Second)
	r.posts()
	res := r.reply("hello?", aliceDM, alice)
	if res.Meta == nil || res.Meta.Watch == nil || !strings.HasPrefix(res.Meta.Watch.ID, watchID+".") {
		t.Fatalf("no watch renewed: %+v", res.Meta)
	}
	if p := r.posts(); len(p) != 0 {
		t.Fatalf("an answer before the choice %q", p)
	}
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) != 1 || p[0] != question {
		t.Fatalf("the question %q", p)
	}

	// Words the model reads as no choice: a pointer to the question.
	r.reply("hmm, what now", aliceDM, alice)
	r.waitPosts("↑ Type a choice's letter, or what you'd do.")
	// Words it reads as choice 2.
	r.reply("I'll go the other way", aliceDM, alice)
	r.waitPassage(aliceDM, "Right")
	r.c.mu.Lock()
	asked := slices.Clone(r.c.asked)
	r.c.mu.Unlock()
	if len(asked) != 2 || !strings.Contains(asked[1], "Line two.") || !strings.Contains(asked[1], "2. Go right") || !strings.Contains(asked[1], "I'll go the other way") {
		t.Fatalf("the model was asked %q", asked)
	}
	r.clock.advance(time.Minute)
	var ended, unwatched bool
	for _, o := range r.ops() {
		ended = ended || strings.HasPrefix(o.Text, "— The End —")
		unwatched = unwatched || o.Op == "unwatch" && strings.HasPrefix(o.Watch, watchID+".")
	}
	if !ended || !unwatched {
		t.Fatal("no ending, or the watch not ended")
	}

	// A choice's words or number: no model needed, and nothing posted:
	// the player's message says what they chose.
	r.story("test", bobChat, bob, false)
	r.clock.advance(time.Minute)
	r.posts()
	r.reply("go LEFT!", bobChat, bob)
	if p := r.posts(); len(p) != 0 || r.chatState(bobChat).Play.Passage != "Left" {
		t.Fatalf("by words %q", p)
	}
	r.clock.advance(time.Minute)
	r.posts()
	r.reply("ok", bobChat, bob)
	if p := r.posts(); len(p) != 0 {
		t.Fatalf("an answer during a wait %q", p)
	}
	r.c.mu.Lock()
	n := len(r.c.asked)
	r.c.mu.Unlock()
	if n != 2 {
		t.Errorf("the model was asked %d times", n)
	}
	if strings.Contains(r.logs.String(), "other way") {
		t.Errorf("a typed answer reached the log:\n%s", r.logs)
	}
}

// TestTypedNoModel: where the bot offers no model, words that aren't part
// of one choice point to the question at once, even where they share a
// word with one (they may say no to it); a word of one choice picks it.
func TestTypedNoModel(t *testing.T) {
	r := newRig(t, nil)
	r.story("test", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	r.posts()
	r.reply("no idea, honestly", aliceDM, alice)
	if p := r.posts(); len(p) != 1 || p[0] != "↑ Type a choice's letter, or what you'd do." {
		t.Fatalf("a pointer to the question %q", p)
	}
	r.reply("not left, I think", aliceDM, alice) // shares a word with one choice, but says no
	if p := r.posts(); len(p) != 1 || p[0] != "↑ Type a choice's letter, or what you'd do." {
		t.Fatalf("a no to a choice %q", p)
	}
	r.reply("left", aliceDM, alice) // a word of one choice only
	r.waitPassage(aliceDM, "Left")
	if p := r.posts(); len(p) != 0 { // the player's own words say what they chose
		t.Fatalf("by its words %q", p)
	}
}

// TestStoryBusy: a story's StoryBusy is posted, in italics, as each delay
// of 30 seconds or more starts, with its variables, which it can't change;
// a message meanwhile gets no answer.
func TestStoryBusy(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "busy", `:: StoryInit
<<set $name = "Alice">>

:: StoryBusy
<<if $name is "Alice">>[$name is busy]<<else>>[someone is busy]<<endif>>
<<set $name = "Bob">>

:: Start
Hello.
[[delay 1h|Later]]

:: Later
Bye.
`)
	r.restart(nil)
	r.story("busy", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) != 2 || p[0] != "Hello." || p[1] != "_[Alice is busy]_" {
		t.Fatalf("at the delay %q", p)
	}
	for range 2 {
		r.reply("are you there?", aliceDM, alice)
		if p := r.posts(); len(p) != 0 {
			t.Fatalf("an answer during the delay %q", p)
		}
	}
}

// TestNamedEnding: an ending StoryEndings names says its name, and the
// passage after it isn't played.
func TestNamedEnding(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "named", ":: StoryEndings\n[[Rescued|Saved]]\n:: Start\nHello.\n[[Saved]]\n:: Saved\nSafe.\n[[delay 2s|Over]]\n:: Over\nover\n")
	r.restart(nil)
	r.story("named", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) != 3 || p[1] != "Safe." || !strings.HasPrefix(p[2], "— The End: Rescued —\n1 of 1 endings found.") {
		t.Fatalf("posts %q", p)
	}
}

// TestShortDelay: a delay under 30 seconds, judged before STORY_SPEED,
// waits silently, as in the original app; one of 30 seconds posts the busy
// line, even when STORY_SPEED makes it shorter.
func TestShortDelay(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "beat", ":: Start\nHello.\n[[delay 29s|Later]]\n:: Later\nBye.\n[[delay 30s|Last]]\n:: Last\nLast.\n")
	r.restart(map[string]string{"STORY_SPEED": "0.5"})
	r.story("beat", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) != 5 || p[0] != "Hello." || p[1] != "Bye." || p[2] != "_[user is away]_" || p[3] != "Last." {
		t.Fatalf("across short delays %q", p)
	}
}

// rewindStory has checkpoints at Day2 and Day3, a variable set before
// Day2 and one set after, and a death on days 2 and 3.
const rewindStory = `:: StoryCheckpoints
[[Start of Day 2|Day2]]
[[Start of Day 3|Day3]]

:: Start
<<set $before = 1>>
Day one.
[[delay 1h|Day2]]

:: Day2
<<if $after is 1>>Again?<<endif>>
<<set $after = 1>>
Day two, before: $before.
<<choice [[Jump|Dead]]>> | <<choice [[Wait|Day3]]>>

:: Day3
Day three, after: $after.
<<choice [[Run|Dead]]>> | <<choice [[Stay|Safe]]>>

:: Dead
[signal lost]
<green>Bob</green> is gone.

:: Safe
Safe.

:: Orphan
Never reached.
`

// endOf is the last ending posted among ops.
func endOf(ops []outboxOp) outboxOp {
	var end outboxOp
	for _, o := range ops {
		if strings.HasPrefix(o.Text, "— The End") {
			end = o
		}
	}
	return end
}

// TestRewind: typing before each line and after a delay; a death with a
// restart button and a rewind button for the checkpoint reached; a rewind
// to it with its variables as they were there; the same by command where
// the chat shows no buttons; italics and bold; and an orphan ending not
// counted.
func TestRewind(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "days", rewindStory)
	r.restart(nil)
	r.story("days", bobChat, alice, true)
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) != 2 || p[0] != "Day one." || p[1] != "_[user is away]_" {
		t.Fatalf("day one %q", p)
	}
	if r.typing != 1 {
		t.Errorf("%d typing ops before the first line", r.typing)
	}
	r.typing = 0
	r.clock.advance(time.Hour)
	var q outboxOp
	for _, o := range r.ops() {
		q = o
	}
	if q.Text != "Day two, before: 1." || len(q.Buttons) != 2 || r.typing != 2 { // in the delay's last 15 s, shown again after 9
		t.Fatalf("day two %+v, %d typing", q, r.typing)
	}
	if got := r.press("p1.1", bobChat, bob); got != "" {
		t.Fatalf("press %q", got)
	}
	r.clock.advance(time.Minute)
	ops := r.ops()
	var texts []string
	for _, o := range ops {
		texts = append(texts, o.Text)
	}
	if !slices.Contains(texts, "_[signal lost]_") || !slices.Contains(texts, "**Bob** is gone.") {
		t.Errorf("no italics or bold: %q", texts)
	}
	end := endOf(ops)
	if end.Text != "— The End —\n1 of 2 endings found." || end.OnPress != pressTool || len(end.Buttons) != 1 || len(end.Buttons[0]) != 3 ||
		end.Buttons[0][2] != (addon.Button{Label: "📚 Library", Data: "library"}) || end.Buttons[0][0] != (addon.Button{Label: "⏩ Fast mode", Data: "fast.1"}) ||
		end.Buttons[0][1] != (addon.Button{Label: "⏪ Start of Day 2", Data: "back.1.1"}) {
		t.Fatalf("the ending %+v", end)
	}
	if why := checkButtons(end.Buttons); why != "" {
		t.Errorf("the bot would refuse the buttons: %s", why)
	}

	// Rewound: day two again, $before kept, $after as it was at dawn.
	if got := r.press("back.1.1", bobChat, bob); got != "" {
		t.Fatalf("rewind %q", got)
	}
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) != 1 || p[0] != "Day two, before: 1." {
		t.Fatalf("after the rewind %q", p)
	}
	if got := r.press("back.1.1", bobChat, bob); got != "That button is out of date." {
		t.Errorf("a second rewind %q", got)
	}

	// Where the chat shows no buttons: commands, and /story rewind.
	r.pick("1", bobChat, alice)
	r.story("", bobChat, alice, false) // the chat's buttons, as /story sees them
	r.clock.advance(time.Minute)
	var p []string
	for _, o := range r.ops() {
		if o.Op == "post" {
			p = append(p, o.Text)
		}
	}
	if len(p) == 0 || p[len(p)-1] != "— The End —\n1 of 2 endings found.\n/story restart\n/story rewind Start of Day 2\n/story fast for fast mode." {
		t.Fatalf("the ending without buttons %q", p)
	}
	if got := words(r.story("rewind", bobChat, alice, false)); got != "⏪ Start of Day 2" {
		t.Fatalf("/story rewind %q", got)
	}
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) != 1 || !strings.HasPrefix(p[0], "Day two, before: 1.") {
		t.Fatalf("after /story rewind %q", p)
	}
	// Restart: from the start, its variables afresh.
	if got := words(r.story("restart", bobChat, alice, false)); got != "🔄 Days" && got != "🔄 days" {
		t.Fatalf("/story restart %q", got)
	}
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) != 2 || p[0] != "Day one." {
		t.Fatalf("after the restart %q", p)
	}
}

func TestRewindButtonLabel(t *testing.T) {
	for _, tc := range []struct{ label, want string }{
		{"Part 2", "⏪ Pt. 2"},
		{"Start of Part 3", "⏪ Start of Pt. 3"},
		{"Party at the Park", "⏪ Party at the Park"},
	} {
		if got := rewindButtonLabel(tc.label); got != tc.want {
			t.Errorf("rewindButtonLabel(%q) = %q, want %q", tc.label, got, tc.want)
		}
	}
}

// TestRewindMenu: an ending offers a restart and each checkpoint reached,
// in story order; a rewind to one keeps those reached before it; /story
// rewind takes a checkpoint's label, case aside, or the start of one.
func TestRewindMenu(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "days", strings.ReplaceAll(rewindStory, "Start of Day 3", "Start of Part 3"))
	r.restart(nil)
	r.story("days", bobChat, alice, true)
	r.clock.advance(time.Hour + time.Minute)
	r.pick("2", bobChat, alice) // on to day three
	r.clock.advance(time.Minute)
	r.pick("1", bobChat, alice) // and dead
	r.clock.advance(time.Minute)
	want := [][]addon.Button{{{Label: "⏩ Fast mode", Data: "fast.1"}, {Label: "⏪ Start of Day 2", Data: "back.1.1"}, {Label: "⏪ Start of Pt. 3", Data: "back.1.2"}, {Label: "📚 Library", Data: "library"}}}
	if end := endOf(r.ops()); !reflect.DeepEqual(end.Buttons, want) {
		t.Fatalf("the ending %+v", end.Buttons)
	}
	// Back to day three, with $after as it was there.
	if got := r.press("back.1.2", bobChat, bob); got != "" {
		t.Fatalf("rewind %q", got)
	}
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) != 1 || p[0] != "Day three, after: 1." {
		t.Fatalf("day three again %q", p)
	}
	r.pick("1", bobChat, alice)
	r.clock.advance(time.Minute)
	want = [][]addon.Button{{{Label: "⏩ Fast mode", Data: "fast.2"}, {Label: "⏪ Start of Day 2", Data: "back.2.1"}, {Label: "⏪ Start of Pt. 3", Data: "back.2.2"}, {Label: "📚 Library", Data: "library"}}}
	if end := endOf(r.ops()); !reflect.DeepEqual(end.Buttons, want) {
		t.Fatalf("the ending after a rewind %+v", end.Buttons)
	}
	// By label.
	if got := words(r.story("rewind start", bobChat, alice, true)); got != "Which checkpoint? Reached: Start of Story, Start of Day 2, Start of Part 3." {
		t.Errorf("an ambiguous label %q", got)
	}
	if got := words(r.story("rewind Bob", bobChat, alice, true)); !strings.HasPrefix(got, "No checkpoint reached is called bob.") {
		t.Errorf("an unknown label %q", got)
	}
	if got := words(r.story("rewind START OF PART 3", bobChat, alice, true)); got != "⏪ Start of Part 3" {
		t.Fatalf("/story rewind by label %q", got)
	}
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) != 1 || p[0] != "Day three, after: 1." {
		t.Fatalf("after /story rewind by label %q", p)
	}
	if got := words(r.story("rewind start of day 2", bobChat, alice, true)); got != "⏪ Start of Day 2" {
		t.Fatalf("/story rewind by an earlier label %q", got)
	}
	if got := words(r.story("rewind start of s", bobChat, alice, true)); got != "🔄 Days" && got != "🔄 days" {
		t.Fatalf("/story rewind to the start %q", got)
	}
}

// TestRewindLocked: as in the apps, a rewind to a checkpoint opens once
// the chat has reached an ending of the story, and stays open, in later
// playthroughs and across a restart of the engine; before, it is refused
// with why, naming no checkpoint, and the story carries on. A restart is
// always open.
func TestRewindLocked(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "days", rewindStory)
	r.restart(nil)
	r.story("days", bobChat, alice, true)
	r.clock.advance(time.Hour + time.Minute)
	r.ops()
	const locked = "Rewind opens once the story reaches an ending."
	for _, args := range []string{"rewind", "rewind start of day 2", "rewind Bob", "rewind start", "rewind start of s"} {
		if got := words(r.story(args, bobChat, alice, true)); got != locked {
			t.Errorf("/story %s before an ending %q", args, got)
		}
	}
	for _, data := range []string{"rewind", "rewind.1", "back.1.0"} {
		if got := r.press(data, bobChat, bob); got != locked {
			t.Errorf("a %s press before an ending %q", data, got)
		}
	}
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) != 0 {
		t.Fatalf("the refusals played %q", p)
	}
	// The story carries on.
	r.pick("1", bobChat, alice)
	r.clock.advance(time.Minute)
	if end := endOf(r.ops()); !strings.HasPrefix(end.Text, "— The End —\n1 of 2 endings found.") {
		t.Fatalf("the ending %+v", end)
	}

	// Another playthrough, after the engine restarts: open from the start.
	r.restart(nil)
	if got := words(r.story("restart", bobChat, alice, true)); got != "🔄 Days" && got != "🔄 days" {
		t.Fatalf("/story restart %q", got)
	}
	r.clock.advance(time.Hour + time.Minute)
	r.ops()
	if got := words(r.story("rewind Bob", bobChat, alice, true)); got != "No checkpoint reached is called bob. Reached: Start of Story, Start of Day 2." {
		t.Errorf("an unknown label after an ending %q", got)
	}
	if got := words(r.story("rewind", bobChat, alice, true)); got != "⏪ Start of Day 2" {
		t.Fatalf("/story rewind after an ending %q", got)
	}
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) != 1 || !strings.HasPrefix(p[0], "Day two, before: 1.") {
		t.Fatalf("after /story rewind %q", p)
	}

	// Another story's ending opens no rewind in this one, nor in another chat.
	writeStory(t, filepath.Join(r.dir, "stories"), "nights", rewindStory)
	r.restart(nil)
	r.story("nights", bobChat, alice, true)
	r.clock.advance(time.Hour + time.Minute)
	if got := words(r.story("rewind", bobChat, alice, true)); got != locked {
		t.Errorf("/story rewind in another story %q", got)
	}
	r.story("days", aliceDM, alice, true)
	r.clock.advance(time.Hour + time.Minute)
	if got := words(r.story("rewind", aliceDM, alice, true)); got != locked {
		t.Errorf("/story rewind in another chat %q", got)
	}
	// A restart is open before an ending.
	if got := words(r.story("restart", aliceDM, alice, true)); got != "🔄 Days" && got != "🔄 days" {
		t.Errorf("/story restart before an ending %q", got)
	}
}

// TestRewindLockedOldSave: a chat saved mid-play, with an ending of the
// story already found, rewinds during the story with no migration; one
// saved with none found is refused.
func TestRewindLockedOldSave(t *testing.T) {
	for _, tc := range []struct {
		found, want string
	}{
		{`,"found":{"days":["Safe"]}`, "⏪ Start of Day 2"},
		{``, "Rewind opens once the story reaches an ending."},
	} {
		r := newRig(t, nil)
		writeStory(t, filepath.Join(r.dir, "stories"), "days", rewindStory)
		r.restart(nil)
		r.c.close()
		r.s.stopTimers()
		old := `{"chats":{"c_bob":{"play":{"story":"days","passage":"Day3","vars":{"before":1,"after":1},"lines":["Later."],"due":"2026-12-13T10:00:00Z","step":0,"active":"2026-12-13T09:00:00Z","buttons":true,"mark":{"story":"days","passage":"Day2","label":"Start of Day 2","vars":{"before":1}}}` + tc.found + `}},"outbox":[]}`
		if err := os.WriteFile(filepath.Join(r.dir, "story.json"), []byte(old), 0o600); err != nil {
			t.Fatal(err)
		}
		r.start(nil)
		if got := words(r.story("rewind", bobChat, alice, true)); got != tc.want {
			t.Errorf("found %q: /story rewind %q", tc.found, got)
		}
	}
}

// TestBackLabels: an ending's labels fit the bot's rule, 1 to maxLabel
// characters with no space at either end, and many checkpoints take at
// most 5 rows of 5 buttons: the start, the pace and the latest.
func TestBackLabels(t *testing.T) {
	r := newRig(t, nil)
	var b strings.Builder
	b.WriteString(":: StoryCheckpoints\n[[A day Alice and Bob will remember for a long time|C0]]\n")
	for i := 1; i < 30; i++ {
		fmt.Fprintf(&b, "[[Day %d|C%d]]\n", i, i)
	}
	b.WriteString(":: Start\nHi.\n[[C0]]\n")
	for i := range 30 {
		fmt.Fprintf(&b, ":: C%d\nStep.\n[[C%d]]\n", i, i+1)
	}
	b.WriteString(":: C30\nBye.\n")
	writeStory(t, filepath.Join(r.dir, "stories"), "many", b.String())
	r.restart(map[string]string{"STORY_SPEED": "0.01"})
	r.story("many", aliceDM, alice, true)
	r.clock.advance(time.Hour)
	end := endOf(r.ops())
	if why := checkButtons(end.Buttons); why != "" {
		t.Fatalf("the bot would refuse the buttons: %s %+v", why, end.Buttons)
	}
	if len(end.Buttons) != 5 || end.Buttons[0][0].Label != "⏪ Day 6" ||
		end.Buttons[4][3].Label != "⏪ Day 29" || end.Buttons[4][4].Data != libraryPress {
		t.Errorf("the ending %+v", end.Buttons)
	}
	if got, want := fitLabel("⏪ "+strings.Repeat("Bob ", 10)), "⏪ Bob Bob Bob Bob Bob Bob Bob Bob Bob B…"; got != want || utf8.RuneCountInString(got) != maxLabel {
		t.Errorf("fitLabel %q, want %q", got, want)
	}
	if got := fitLabel(" Alice "); got != "Alice" {
		t.Errorf("fitLabel %q", got)
	}
}

// TestChoiceLabels: a choice's text is its button's label up to maxLabel
// characters; longer labels are shortened individually.
func TestChoiceLabels(t *testing.T) {
	fits := strings.Repeat("a", maxLabel)
	if got := choiceLabels([]story.Link{{Text: "Alice waits."}, {Text: fits}}); got[1] != fits {
		t.Errorf("%d characters: %q", maxLabel, got)
	}
	if got := choiceLabels([]story.Link{{Text: "Alice waits."}, {Text: fits + "a"}}); got[0] != "Alice waits." || got[1] != fitLabel(fits+"a") {
		t.Errorf("%d characters: %q", maxLabel+1, got)
	}
}

// TestOldMark: a playthrough saved with only its last checkpoint, before
// every one reached was kept, ends with a rewind to it, and an ending's
// rewind button from then still works.
func TestOldMark(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "days", rewindStory)
	r.restart(nil)
	r.c.close()
	r.s.stopTimers()
	old := `{"chats":{"c_bob":{"play":{"story":"days","passage":"Dead","vars":{"before":1,"after":1},"lines":["Gone."],"due":"2026-12-13T09:00:01Z","step":1,"active":"2026-12-13T09:00:00Z","buttons":true,"mark":{"story":"days","passage":"Day2","label":"Start of Day 2","vars":{"before":1}}}}},"outbox":[]}`
	if err := os.WriteFile(filepath.Join(r.dir, "story.json"), []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	r.start(nil)
	r.clock.advance(time.Minute)
	want := [][]addon.Button{{{Label: "⏩ Fast mode", Data: "fast.0"}, {Label: "⏪ Start of Day 2", Data: "back.0.0"}, {Label: "📚 Library", Data: "library"}}}
	if end := endOf(r.ops()); !reflect.DeepEqual(end.Buttons, want) {
		t.Fatalf("the old play's ending %+v", end.Buttons)
	}
	if got := r.press("rewind.0", bobChat, bob); got != "" {
		t.Fatalf("an old rewind button %q", got)
	}
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) != 1 || p[0] != "Day two, before: 1." {
		t.Fatalf("after the rewind %q", p)
	}
}

// TestRewindNoCheckpoint: with no checkpoint past the start, a rewind is a
// restart, and the ending offers only a restart.
func TestRewindNoCheckpoint(t *testing.T) {
	r := newRig(t, nil)
	r.story("test", bobChat, alice, true)
	r.clock.advance(time.Minute)
	r.press("p1.2", bobChat, bob)
	r.clock.advance(time.Minute)
	var end outboxOp
	for _, o := range r.ops() {
		if strings.HasPrefix(o.Text, "— The End") {
			end = o
		}
	}
	if len(end.Buttons) != 1 || len(end.Buttons[0]) != 2 || end.Buttons[0][0].Data != "fast.1" || end.Buttons[0][1].Data != "library" {
		t.Fatalf("the ending %+v", end)
	}
	if got := r.press("library", bobChat, bob); !strings.HasPrefix(got, listText) {
		t.Errorf("the library button %q", got)
	}
	if got := r.press("rewind", bobChat, bob); got != "" {
		t.Fatalf("rewind %q", got)
	}
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) == 0 || p[0] != "Line one." {
		t.Fatalf("after the rewind %q", p)
	}
}

// TestListButtons: where the chat shows buttons, /story lists the stories
// as buttons, and a press starts one.
func TestListButtons(t *testing.T) {
	r := newRig(t, nil)
	res := r.story("", aliceDM, alice, true)
	if words(res) != "📚 Pick a story:" || res.Meta == nil || res.Meta.OnPress != pressTool || len(res.Meta.Buttons) != 1 ||
		res.Meta.Buttons[0][0] != (addon.Button{Label: "Test Run", Data: "s:test"}) {
		t.Fatalf("list %+v", res)
	}
	if why := checkButtons(res.Meta.Buttons); why != "" {
		t.Fatalf("buttons: %s", why)
	}
	if got := r.press("s:test", aliceDM, alice); got != "" {
		t.Fatalf("press %q", got)
	}
	r.clock.advance(time.Minute)
	if len(r.posts()) == 0 {
		t.Fatal("the story didn't start")
	}
	if got := r.press("s:gone", aliceDM, alice); !strings.Contains(got, "gone") {
		t.Errorf("a gone story %q", got)
	}
	// Telegram keeps a separate row for each title.
	for i := range 12 {
		writeStory(t, filepath.Join(r.dir, "stories"), "more"+strconv.Itoa(i+10), ":: Start\nHi.\n")
	}
	r.restart(nil)
	res = r.story("list", bobChat, bob, true)
	if res.Meta == nil || len(res.Meta.Buttons) != 13 || checkButtons(res.Meta.Buttons) != "" {
		t.Fatalf("13 stories %+v", res.Meta)
	}
}

// TestPlainPick: a number, the words, their start, or words within one
// pick it at once; several, too little, or the choice's words with more
// (which may say no to it), leave it to the model.
func TestPlainPick(t *testing.T) {
	cs := []story.Link{{Text: "Open the hatch. Carefully."}, {Text: `"Which hatch"?`}, {Text: "Open, what?"}}
	for text, want := range map[string]int{
		"2": 2, "which hatch": 2, "Open the hatch": 1, "the hatch carefully": 1, "carefully": 1,
		"I said which hatch": 0, "not the hatch carefully": 0, "open what": 3, "Open": 0, "op": 0, "hatch": 0, "carefull": 0, "the": 0, "nothing like it": 0, "4": 0,
	} {
		if got := plainPick(text, cs, nil); got != want {
			t.Errorf("%q: %d, want %d", text, got, want)
		}
	}
	// A choice's reply, the words said on picking it, picks it too.
	rs := []story.Link{{Text: "Wave", Reply: "Hello, Bob!"}, {Text: "Leave", Reply: "Bye, Alice."}}
	for text, want := range map[string]int{"hello bob": 1, "Bye, Alice": 2, "leave": 2, "bob": 0} {
		if got := plainPick(text, rs, nil); got != want {
			t.Errorf("reply %q: %d, want %d", text, got, want)
		}
	}
	// A choice's exact text comes before a letter or number, unless two share it.
	for choices, picks := range map[string]map[string]int{
		"3 cats 2":  {"3": 1, " 2 ": 3, "a": 1},
		"B A":       {"A": 2, "B": 1, "b": 2},
		"2 owl owl": {"2": 1, "owl": 2, "b": 2},
		"👍 ❤️":      {"👍": 1, "❤": 2, "😀": 0},
		"👍 👍":       {"👍": 0},
	} {
		var cs []story.Link
		for _, x := range strings.Fields(choices) {
			cs = append(cs, story.Link{Text: x})
		}
		for text, want := range picks {
			if got := plainPick(text, cs, nil); got != want {
				t.Errorf("%q of %q: %d, want %d", text, choices, got, want)
			}
		}
	}
	// An emoji typed that isn't what the choice says is told apart from it.
	c := story.Link{Text: "👍", Reply: "🎉"}
	if saysText(c) || typedReply(c, "👍") != "🎉" || typedReply(c, "🎉") != "" {
		t.Error("an emoji reply isn't told from the emoji typed")
	}
}

// TestTypedButtons: where the question has buttons, a typed answer marks
// the one chosen, and posts nothing.
func TestTypedButtons(t *testing.T) {
	r := newRig(t, nil)
	r.story("test", aliceDM, alice, true)
	r.clock.advance(time.Minute)
	var q outboxOp
	for _, o := range r.ops() {
		if len(o.Buttons) == 2 {
			q = o
		}
	}
	r.reply("go right", aliceDM, alice)
	ops := r.ops()
	if len(ops) == 0 || ops[0].Op != "buttons" || ops[0].Post != q.ID || len(ops[0].Buttons) != 2 ||
		ops[0].Buttons[0][0] != (addon.Button{Label: "Go left", Data: "c.1.1.1"}) ||
		ops[0].Buttons[1][0] != (addon.Button{Label: "✓ Go right", Data: "c.1.1.2", Highlight: true}) {
		t.Fatalf("marked %+v", ops)
	}
	for _, o := range ops {
		if strings.HasPrefix(o.Text, "**You**:") {
			t.Errorf("the choice said in the chat %+v", o)
		}
	}
}

// TestSilent: story posts are silent, but the first after a wait, a line
// or a question alone, notifies.
func TestSilent(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "quiet", `:: Start
Hello.
Still here.
[[delay 1h|Later]]

:: Later
Back.
Again.
[[delay 1h|Ask]]

:: Ask
<<choice [[Stay|End]]>> <<choice [[Go|End]]>>

:: End
Bye.
`)
	r.restart(nil)
	r.story("quiet", aliceDM, alice, true)
	loud := func(want ...string) {
		t.Helper()
		var got []string
		for _, o := range r.ops() {
			if o.Op == "post" && !o.Silent {
				got = append(got, o.Text)
			}
		}
		if !slices.Equal(got, want) {
			t.Fatalf("loud %q, want %q", got, want)
		}
	}
	r.clock.advance(time.Minute)
	loud() // Hello., Still here., the busy line
	r.clock.advance(time.Hour + time.Minute)
	loud("Back.") // not Again., nor the busy line
	r.clock.advance(time.Hour + time.Minute)
	loud("_[Choices]_") // a question alone after a wait
	r.press("p1.1", aliceDM, alice)
	r.clock.advance(time.Minute)
	loud() // Bye. and the ending
}

// endOf plays the test story in Bob's DM to its ending, by Bob's press of
// choice 2: the ending's post.
func (r *rig) endOf() outboxOp {
	r.t.Helper()
	r.clock.advance(time.Minute)
	r.press("p1.2", bobChat, bob)
	r.clock.advance(time.Minute)
	var end outboxOp
	for _, o := range r.ops() {
		if strings.HasPrefix(o.Text, "— The End") {
			end = o
		}
	}
	if len(end.Buttons) != 1 {
		r.t.Fatalf("the ending %+v", end)
	}
	return end
}

// TestEndingRun: an ending's buttons carry the chat's run, counted across
// plays and restarts; a press of one marks them used, and a press of an
// older run's is out of date.
func TestEndingRun(t *testing.T) {
	r := newRig(t, nil)
	r.story("test", bobChat, alice, true)
	end := r.endOf()
	if end.Buttons[0][len(end.Buttons[0])-1].Data != "library" {
		t.Fatalf("run 1's ending %+v", end.Buttons)
	}
	if got := r.press("restart.1", bobChat, bob); got != "" {
		t.Fatalf("restart %q", got)
	}
	ops := r.ops()
	if len(ops) == 0 || ops[0].Op != "buttons" || ops[0].Post != end.ID || ops[0].Text != end.Text ||
		ops[0].Buttons[0][0] != (addon.Button{Label: "🔄 Restarted", Data: "done", Highlight: true}) {
		t.Fatalf("the ending not marked %+v", ops)
	}
	if got := r.press("restart.1", bobChat, bob); got != "That button is out of date." {
		t.Errorf("run 1's button again: %q", got)
	}
	r.restart(nil)
	r.ops()
	end = r.endOf()
	if end.Buttons[0][len(end.Buttons[0])-1].Data != "library" {
		t.Fatalf("run 2's ending, after a restart %+v", end.Buttons)
	}
	if got := r.press("restart.1", bobChat, alice); got != "That button is out of date." {
		t.Errorf("run 1's button: %q", got)
	}
	// One from before runs were counted acts on the latest.
	if got := r.press("restart", bobChat, alice); got != "" {
		t.Fatalf("a button with no run %q", got)
	}
	r.s.mu.Lock()
	run := r.s.chats[bobChat].Play.Run
	r.s.mu.Unlock()
	if run != 3 {
		t.Errorf("run %d, want 3", run)
	}
}

// TestOldState: a state saved before runs were counted loads, and its
// ending's buttons work.
func TestOldState(t *testing.T) {
	r := newRig(t, nil)
	r.c.close()
	r.s.stopTimers()
	old := `{"chats":{"c_bob":{"play":{"story":"test","passage":"Right","vars":{},"due":"2026-12-13T09:00:01Z","step":1,"active":"2026-12-13T09:00:00Z","buttons":true,"mark":{"story":"test","passage":"Start","label":"Start of Story","vars":{}}},"filler":"x.2","spent":[{"post":"x.1","since":3}]}},"outbox":[]}`
	if err := os.WriteFile(filepath.Join(r.dir, "story.json"), []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	r.start(nil)
	r.clock.advance(time.Minute)
	var end outboxOp
	for _, o := range r.ops() {
		if strings.HasPrefix(o.Text, "— The End") {
			end = o
		}
	}
	if len(end.Buttons) != 1 || end.Buttons[0][len(end.Buttons[0])-1].Data != "library" {
		t.Fatalf("the old play's ending %+v", end)
	}
	if got := r.press("restart.0", bobChat, bob); got != "" {
		t.Fatalf("restart %q", got)
	}
}

// TestAskStaleRun: the model's reading of a typed answer is dropped if the
// play was restarted meanwhile, even at the same step.
func TestAskStaleRun(t *testing.T) {
	r := newRig(t, nil)
	r.model = func(string) string {
		// Meanwhile, Alice restarts, and the new play asks at step 1 too.
		r.s.mu.Lock()
		ch := r.s.chats[aliceDM]
		r.s.againLocked(&addon.Context{Chat: aliceDM, Sender: alice}, ch, againStart)
		ch.Play.Lines = nil
		r.s.offerLocked(aliceDM, ch.Play, "Again?")
		r.s.mu.Unlock()
		return "2"
	}
	r.restart(nil)
	r.story("test", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	r.posts()
	r.reply("I'll take the second way", aliceDM, alice)
	for i := 0; ; i++ {
		r.s.mu.Lock()
		asking := r.s.asking[aliceDM]
		r.s.mu.Unlock()
		if !asking {
			break
		}
		if i == 500 {
			t.Fatal("the model's answer never came")
		}
		time.Sleep(10 * time.Millisecond)
	}
	r.s.mu.Lock()
	p := r.s.chats[aliceDM].Play
	open, step, run := p.Open, p.Step, p.Run
	r.s.mu.Unlock()
	if !open || step != 1 || run != 2 {
		t.Fatalf("the new play: open %v, step %d, run %d", open, step, run)
	}
	for _, t2 := range r.posts() {
		if strings.HasPrefix(t2, "**You**:") {
			t.Errorf("the old answer picked in the new play: %q", t2)
		}
	}
}

// brokenStory can't start: its first passage has a mistake.
const brokenStory = ":: Start\nHello, Bob.\n<<endif>>\n"

// TestStartFails: a story that can't start leaves the one on as it was,
// its question still open with its buttons, by a list press or a restart.
func TestStartFails(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "broken", brokenStory)
	r.restart(nil)
	r.story("test", aliceDM, alice, true)
	r.clock.advance(time.Minute)
	r.ops()
	if got := r.press("s:broken", aliceDM, alice); got != "That story can't be played: its file has a mistake." {
		t.Fatalf("press %q", got)
	}
	if ops := r.ops(); len(ops) != 0 {
		t.Fatalf("ops after a failed start %+v", ops)
	}
	// The story file changed under it: a restart fails too.
	bad, err := story.Parse(strings.NewReader(brokenStory), "test")
	if err != nil {
		t.Fatal(err)
	}
	r.s.mu.Lock()
	good := r.s.stories["test"]
	r.s.stories["test"] = bad
	r.s.mu.Unlock()
	if got := words(r.story("restart", aliceDM, alice, true)); got != "That story can't be played: its file has a mistake." {
		t.Fatalf("restart %q", got)
	}
	if ops := r.ops(); len(ops) != 0 {
		t.Fatalf("ops after a failed restart %+v", ops)
	}
	r.s.mu.Lock()
	r.s.stories["test"] = good
	r.s.mu.Unlock()
	if got := r.press("p1.1", aliceDM, alice); got != "" {
		t.Fatalf("the old question's press %q", got)
	}
}

// TestCheckpointGone: a rewind to a checkpoint whose passage is gone
// restarts, and says so.
func TestCheckpointGone(t *testing.T) {
	r := newRig(t, nil)
	dir := filepath.Join(r.dir, "stories")
	writeStory(t, dir, "days", rewindStory)
	r.restart(nil)
	r.story("days", bobChat, alice, false)
	r.clock.advance(2 * time.Hour)
	r.pick("1", bobChat, alice)
	r.clock.advance(time.Minute)
	r.posts()
	writeStory(t, dir, "days", strings.Replace(rewindStory, ":: Day2", ":: Morning", 1))
	r.restart(nil)
	if got := words(r.story("rewind", bobChat, alice, false)); got != "That checkpoint is gone; restarted from the start." {
		t.Fatalf("rewind %q", got)
	}
	r.clock.advance(time.Minute)
	if p := r.posts(); len(p) == 0 || p[0] != "Day one." {
		t.Fatalf("after the rewind %q", p)
	}
	for _, l := range strings.Split(r.logs.String(), "\n") {
		if strings.Contains(l, "checkpoint is gone") && (strings.Contains(l, "Day 2") || strings.Contains(l, "Day2")) {
			t.Errorf("the checkpoint reached the log: %s", l)
		}
	}
	if !strings.Contains(r.logs.String(), "checkpoint is gone") {
		t.Errorf("no log of the gone checkpoint:\n%s", r.logs)
	}
}

// TestRenewWatch: a press's answer carries the watch as the press left
// it; renew itself reads no state.
func TestRenewWatch(t *testing.T) {
	r := newRig(t, nil)
	res := r.pressResult("s:test", aliceDM, alice)
	r.s.mu.Lock()
	want := r.s.chats[aliceDM].Play.Watch
	r.s.mu.Unlock()
	if res.Meta == nil || res.Meta.Watch == nil || res.Meta.Watch.ID != want {
		t.Fatalf("the press's watch %+v, want %s", res.Meta, want)
	}
	if got := r.s.renew("", addon.Result{}); got.Meta != nil {
		t.Errorf("a watch with no story on: %+v", got.Meta)
	}
}

// TestDroppedUnwatched: a play whose story file is gone is dropped at
// start, and its watch ended.
func TestDroppedUnwatched(t *testing.T) {
	r := newRig(t, nil)
	r.story("test", aliceDM, alice, false)
	r.s.mu.Lock()
	watch := r.s.chats[aliceDM].Play.Watch
	r.s.mu.Unlock()
	if err := os.Remove(filepath.Join(r.dir, "stories", "test.twee")); err != nil {
		t.Fatal(err)
	}
	r.restart(nil)
	var unwatched bool
	for _, o := range r.ops() {
		unwatched = unwatched || o.Op == "unwatch" && o.Chat == aliceDM && o.Watch == watch
	}
	if !unwatched {
		t.Error("the dropped play's watch not ended")
	}
}

// TestLabels: a list button with no title shows the story's ID, and a
// choice with no text shows its passage's name.
func TestLabels(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "blank", ":: Start\nAlice waits.\n<<choice [[ |End]]>> <<choice [[Wave|End]]>>\n:: End\nBob waves back.\n")
	r.restart(nil)
	r.s.mu.Lock()
	r.s.stories["test"].Title = ""
	r.s.mu.Unlock()
	res := r.story("", aliceDM, alice, true)
	if res.Meta == nil || len(res.Meta.Buttons) != 2 || res.Meta.Buttons[1][0].Label != "test" {
		t.Fatalf("list %+v", res.Meta)
	}
	r.story("blank", aliceDM, alice, true)
	r.clock.advance(time.Minute)
	r.ops()
	r.press("p1.1", aliceDM, alice)
	ops := r.ops()
	if len(ops) == 0 || ops[0].Op != "buttons" || ops[0].Buttons[0][0].Label != "✓ End" {
		t.Fatalf("marked %+v", ops)
	}
}

// TestLoadFiles: a second file with the same story id (in name order) is
// left out, a file is read whatever its name's case, and the log has
// only counts and kinds, never a passage's name or a macro.
func TestLoadFiles(t *testing.T) {
	r := newRig(t, nil)
	dir := filepath.Join(r.dir, "stories")
	os.WriteFile(filepath.Join(dir, "twin.twee"), []byte(":: StoryTitle\nAlice's twin\n:: Start\nHi.\n"), 0o600)
	os.WriteFile(filepath.Join(dir, "twin.txt"), []byte(":: StoryTitle\nBob's twin\n:: Start\nHi.\n"), 0o600)
	os.WriteFile(filepath.Join(dir, "Cased.twee"), []byte(":: Start\nHello.\n[[Bob's lamp]]\n:: Bob's lamp\nlit\n"), 0o600)
	writeStory(t, dir, "faulty", ":: Start\nHello.\n[[Alice's door]]\n<<set $q = >>\n")
	writeStory(t, dir, "trips", ":: Start\nHello.\n[[Bob's hall]]\n:: Bob's hall\n<<if $x ++>>a<<endif>>\n")
	r.restart(nil)
	if st := r.s.stories["twin"]; st == nil || st.Title != "Alice's twin" {
		t.Errorf("twin: %+v", st)
	}
	if st := r.s.stories["cased"]; st == nil || st.Passages["Bob's lamp"] == nil {
		t.Errorf("cased: %+v", st)
	}
	r.story("trips", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	logs := r.logs.String()
	for _, want := range []string{`story file "twin.txt" left out: "twin.twee" has the same story id`, "story faulty: 3 problems; run storyengine check", "story trips stopped: a bad expression"} {
		if !strings.Contains(logs, want) {
			t.Errorf("no %q in the log:\n%s", want, logs)
		}
	}
	for _, private := range []string{"Alice's door", "Bob's hall", "$q", "$x", "Bob's lamp"} {
		if strings.Contains(logs, private) {
			t.Errorf("%q reached the log:\n%s", private, logs)
		}
	}
}

// TestPause: a line is read in the default pace's 2s and a thirtieth of
// a second a character, with no most, by STORY_SPEED; a story's own pace
// counts each character one.
func TestPause(t *testing.T) {
	s := &server{cfg: config{Speed: 1}}
	for _, c := range []struct {
		n    int
		want time.Duration
	}{{0, 2 * time.Second}, {20, 2667 * time.Millisecond}, {60, 4 * time.Second}, {500, 18667 * time.Millisecond}} {
		if got := s.pause(story.DefaultTiming, strings.Repeat("a", c.n)); got != c.want {
			t.Errorf("pause of %d characters: %v, want %v", c.n, got, c.want)
		}
	}
	own := story.Timing{Read: time.Second, PerChar: 50 * time.Millisecond}
	if got := s.pause(own, strings.Repeat("鲍", 400)); got != 21*time.Second {
		t.Errorf("pause in the story's own pace: %v", got)
	}
	s.cfg.Speed = 0.5
	if got := s.pause(story.DefaultTiming, strings.Repeat("a", 60)); got != 2*time.Second {
		t.Errorf("pause at speed 0.5: %v", got)
	}
}

// TestLinePause: the wait before a line is the time to read the line
// before it, whatever its own length, its last part, as long as the
// line takes to type, "typing…"; with none
// before it, or after the reader's own, the pace's First; after a delay,
// none.
func TestLinePause(t *testing.T) {
	s := &server{cfg: config{Speed: 1}, stories: map[string]*story.Story{
		"own": {Timing: &story.Timing{Read: time.Second, PerChar: 100 * time.Millisecond, First: 3 * time.Second}},
	}}
	short, long := "Hi.", strings.Repeat("a", 50)
	for _, c := range []struct {
		id, prev, line string
		want           time.Duration
	}{
		{"", short, long, 2100 * time.Millisecond},
		{"", long, short, 3667 * time.Millisecond},
		{"", "", long, 2 * time.Second},
		{"", playerMark + long, long, 2 * time.Second},
		{"own", short, long, 1300 * time.Millisecond},
		{"own", long, short, 6 * time.Second},
		{"own", "", short, 3 * time.Second},
		{"own", afterDelay, long, 0},
	} {
		wait, typing := s.linePause(c.id, false, c.prev, c.line)
		if wait != c.want || typing != min(wait, s.pause(s.timingOf(c.id), c.line)) {
			t.Errorf("%s: after %d characters, before %d: wait %v, typing %v, want %v", c.id, len(c.prev), len(c.line), wait, typing, c.want)
		}
	}
	if wait, typing := s.linePause("", true, long, short); wait != fastLine || typing != fastLine {
		t.Errorf("fast: %v, %v", wait, typing)
	}
}

// TestReadLength: readLength counts Chinese and Japanese characters
// apart, for the default pace's 100ms each; Hangul counts double; Latin,
// Cyrillic and punctuation count single.
func TestReadLength(t *testing.T) {
	for in, want := range map[string][2]int{
		"Bob":     {3, 0},
		"Боб":     {3, 0},
		"鲍勃":      {0, 2},
		"ボブです。":   {1, 4},
		"밥입니다.":   {9, 0},
		"Hi, 鲍勃!": {5, 2},
	} {
		if n, wide := readLength(in); n != want[0] || wide != want[1] {
			t.Errorf("readLength(%q) = %d, %d, want %v", in, n, wide, want)
		}
	}
	s := &server{cfg: config{Speed: 1}}
	for in, want := range map[string]time.Duration{"鲍勃": 2200 * time.Millisecond, "Hi, 鲍勃!": 2367 * time.Millisecond} {
		if got := s.pause(story.DefaultTiming, in); got != want {
			t.Errorf("pause of %q: %v, want %v", in, got, want)
		}
	}
}

// TestAsReply: a listed choice is in italics, as the player's own reply,
// unless it is empty or has a mark of its own.
func TestAsReply(t *testing.T) {
	for in, want := range map[string]string{
		"Go left":        "_Go left_",
		" Ask Bob ":      "_Ask Bob_",
		"":               "",
		"Take the_key":   "Take the_key",
		"Shout *loudly*": "Shout *loudly*",
	} {
		if got := asReply(in); got != want {
			t.Errorf("asReply(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestStyled: a line wholly in square brackets is posted in italics, once;
// the model reading a typed answer gets lines without the bold of tags.
func TestStyled(t *testing.T) {
	for in, want := range map[string]string{
		"[Bob is busy]":           "_[Bob is busy]_",
		"  [Alice waves] ":        "_[Alice waves]_",
		"[**Bob** waves]":         "_[**Bob** waves]_",
		"_[Bob is busy]_":         "_[Bob is busy]_",
		"[[Alice]]":               "[[Alice]]",
		"Alice [waves]":           "Alice [waves]",
		"[]":                      "[]",
		"[Alice is away]\nHello.": "_[Alice is away]_\nHello.",
		"[Alice] and [Bob]":       "[Alice] and [Bob]",
		"[Bob [waves]]":           "_[Bob [waves]]_",
		"[Bob waves":              "[Bob waves",
		"Bob waves]":              "Bob waves]",
	} {
		if got := styled(in); got != want {
			t.Errorf("styled(%q) = %q, want %q", in, got, want)
		}
	}
	if got := plain("**Bob** waves at **Alice**."); got != "Bob waves at Alice." {
		t.Errorf("plain %q", got)
	}
}

// TestAppRules plays a story that names speakers and an end marker and
// joins its choices: a speaker's lines carry the name, a
// choice's reply is posted on a press in a DM, a lone link goes straight
// on, and the marker ends the story without being posted.
func TestAppRules(t *testing.T) {
	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	writeStory(t, stories, "app", `:: Start
<alice>Bob, are you there?</alice>
[[Yes^Loud and <i>clear</i>, Alice|Yard]] | [[No|Yard]]

:: Yard
<<if $x is 0>>[[Gate]]<<endif>>
[[Yard]]

:: Gate
<bob>I'm at the gate.</bob>
fin

:: StorySpeakers
alice: Alice
bob: Bob

:: StoryEndMarker
FIN

:: StorySettings
choices: joined
`)
	r.restart(nil)
	r.story("app", aliceDM, alice, true)
	r.clock.advance(time.Minute)
	ops := r.ops()
	if len(ops) != 1 || ops[0].Text != "**Alice:** Bob, are you there?" || len(ops[0].Buttons) != 2 || ops[0].Buttons[0][0].Label != "Yes" {
		t.Fatalf("question %+v", ops)
	}
	if got := r.press("c.1.1.1", aliceDM, alice); got != "" {
		t.Fatalf("press %q", got)
	}
	if ops := r.ops(); len(ops) != 2 || ops[0].Op != "buttons" || ops[1].Text != "**You**: Loud and _clear_, Alice" {
		t.Fatalf("after the press %+v", ops)
	}
	r.clock.advance(time.Minute)
	posts := r.posts()
	if len(posts) != 2 || posts[0] != "**Bob:** I'm at the gate." || !strings.HasPrefix(posts[1], "— The End —\n1 of 1 endings found.") {
		t.Fatalf("the end %q", posts)
	}
}

// TestEndingFoundInPlay: a passage whose links are all in branches, which
// ends the story only where none is taken, counts once a chat ends there.
func TestEndingFoundInPlay(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "branch", ":: Start\nHi, Alice.\n<<if $met is 1>>[[Bob]]<<endif>>\n\n:: Bob\nHi, Bob.\n")
	r.restart(nil)
	r.story("branch", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	posts := r.posts()
	if len(posts) != 2 || posts[0] != "Hi, Alice." || !strings.HasPrefix(posts[1], "— The End —\n1 of 2 endings found.") {
		t.Fatalf("posts %q", posts)
	}
	// A newer story gives Start a link: the ending found there no longer
	// counts.
	writeStory(t, filepath.Join(r.dir, "stories"), "branch", ":: Start\nHi, Alice.\n[[Bob]]\n\n:: Bob\nHi, Bob.\n")
	r.restart(nil)
	r.story("branch", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	posts = r.posts()
	if len(posts) != 3 || !strings.HasPrefix(posts[2], "— The End —\n1 of 1 endings found.") {
		t.Fatalf("newer story %q", posts)
	}
}

// TestLoading: before the stories are read, a command says so, and
// nothing is saved over the saves not yet restored.
func TestLoading(t *testing.T) {
	dir := t.TempDir()
	cfg, err := loadConfig(func(k string) string { return map[string]string{"STORY_STATE_DIR": dir}[k] })
	if err != nil {
		t.Fatal(err)
	}
	s, st, err := openServer(cfg, realClock{}, log.New(io.Discard, "", 0))
	if err != nil {
		t.Fatal(err)
	}
	res, err := s.tools()[0].Call(context.Background(), nil, json.RawMessage(`{}`))
	if err != nil || words(res) != "_[The stories are still loading; try again in a minute.]_" {
		t.Errorf("before: %v %v", res, err)
	}
	s.saveLoaded()
	if _, err := os.Stat(filepath.Join(dir, "story.json")); err == nil {
		t.Error("saved before loading")
	}
	s.finish(st)
	if !s.isLoaded() {
		t.Error("not loaded")
	}
}

// TestChoiceOf: a letter, upper or lower case, or a number picks a
// choice; other text picks nothing.
func TestChoiceOf(t *testing.T) {
	for text, want := range map[string]int{"a": 1, " B ": 2, "c": 3, "2": 2, "d": 0, "4": 0, "ab": 0, "": 0} {
		if got := choiceOf(text, 3, nil); got != want {
			t.Errorf("%q: %d, want %d", text, got, want)
		}
	}
	if choiceLetter(25) != "z" || choiceLetter(26) != "27" {
		t.Errorf("past z: %q %q", choiceLetter(25), choiceLetter(26))
	}
	// A play saved while its menu showed keyed shortcuts (ChoiceKeys) is
	// resolved by them: s, g listed g first, so "1" is the second choice
	// in story order.
	for text, want := range map[string]int{"s": 1, "g": 2, "1": 2, "2": 1, "3": 0} {
		if got := choiceOf(text, 2, []string{"s", "g"}); got != want {
			t.Errorf("menu %q: %d, want %d", text, got, want)
		}
	}
}

func TestTelegramInlineChoices(t *testing.T) {
	for _, setting := range []string{"", "off"} {
		r := newRig(t, map[string]string{"STORY_KEYBOARD": setting})
		ctx := from(aliceDM, alice, r.clock.Now())
		ctx.Network, ctx.Buttons, ctx.Keyboard = "telegram", true, true
		r.c.tool(storyTool, map[string]string{"args": "test"}, ctx)
		r.clock.advance(time.Minute)
		ops := r.ops()
		if len(ops) != 2 || ops[1].Keyboard != nil || len(ops[1].Buttons) == 0 || ops[1].OnPress != pressTool {
			t.Fatalf("setting %q: %+v", setting, ops)
		}
	}
}

// TestKeyboard: in a DM with a reply keyboard, story lines before the
// question show no choices. The question carries the keys; a typed
// label picks the choice; the next post blanks the keys while the story is still playing.
func TestKeyboard(t *testing.T) {
	r := newRig(t, map[string]string{"STORY_KEYBOARD": "on"})
	ctx := from(aliceDM, alice, r.clock.Now())
	ctx.Buttons, ctx.Keyboard = true, true
	r.c.tool(storyTool, map[string]string{"args": "test"}, ctx)
	r.clock.advance(time.Minute)
	ops := r.ops()
	if len(ops) != 2 || ops[0].Keyboard != nil || ops[0].NoKeyboard ||
		!slices.Equal(ops[1].Keyboard, []string{"Go left", "Go right"}) || ops[1].Buttons != nil ||
		ops[1].Text != "Line two." {
		t.Fatalf("lines %+v", ops)
	}
	kctx := from(aliceDM, alice, r.clock.Now())
	kctx.Keyboard = true
	r.c.tool(replyTool, map[string]string{"text": "Go right"}, kctx)
	r.clock.advance(time.Minute)
	var blanked, down bool
	for _, o := range r.ops() {
		blanked = blanked || o.Text == "You went right." && slices.Equal(o.Keyboard, blankKeys(2)) && !o.NoKeyboard
		down = down || o.NoKeyboard
	}
	if !blanked || !down {
		t.Fatal("expected the keyboard to go blank during play and close at the ending")
	}
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	if p := r.s.chats[aliceDM].Play; p != nil && p.Keys != nil {
		t.Errorf("keys %q", p.Keys)
	}
}

// TestKeyboardAsk: a question with no line before it carries the keys
// itself, with a neutral prompt.
func TestKeyboardAsk(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "bare", `:: Start
<<choice [[Stay|End]]>> <<choice [[Go|End]]>>

:: End
Done.
`)
	r.restart(map[string]string{"STORY_KEYBOARD": "on"})
	ctx := from(aliceDM, alice, r.clock.Now())
	ctx.Buttons, ctx.Keyboard = true, true
	r.c.tool(storyTool, map[string]string{"args": "bare"}, ctx)
	r.clock.advance(time.Minute)
	var q outboxOp
	for _, o := range r.ops() {
		if o.Op == "post" {
			q = o
		}
	}
	if !slices.Equal(q.Keyboard, []string{"Stay", "Go"}) || q.Buttons != nil || q.Text != statusLine("Choices") {
		t.Fatalf("the question %+v", q)
	}
}

// TestKeyboardNextChoice: answering one question blanks its keyboard on
// the next story line, without revealing the next question's choices.
func TestKeyboardNextChoice(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "chain", `:: Start
Ready?
<<choice [[Go|Next]]>> <<choice [[Stay|Next]]>>

:: Next
Alice is looking around.
Which way?
<<choice [[Left|End]]>> <<choice [[Right|End]]>>

:: End
Done.
`)
	r.restart(map[string]string{"STORY_KEYBOARD": "on"})
	ctx := from(aliceDM, alice, r.clock.Now())
	ctx.Buttons, ctx.Keyboard = true, true
	r.c.tool(storyTool, map[string]string{"args": "chain"}, ctx)
	r.clock.advance(time.Minute)
	r.ops()
	ctx = from(aliceDM, alice, r.clock.Now())
	ctx.Buttons, ctx.Keyboard = true, true
	r.c.tool(replyTool, map[string]string{"text": "Go"}, ctx)
	r.clock.advance(time.Minute)
	var posts []outboxOp
	for _, o := range r.ops() {
		if o.Op == "post" {
			posts = append(posts, o)
		}
	}
	if len(posts) != 2 || !slices.Equal(posts[0].Keyboard, blankKeys(2)) || posts[0].NoKeyboard ||
		!slices.Equal(posts[1].Keyboard, []string{"Left", "Right"}) || posts[1].NoKeyboard ||
		!strings.Contains(posts[1].Text, "Which way?") {
		t.Fatalf("next passage %+v", posts)
	}
}

// An ending needs a separate, sendable message to remove the reply
// keyboard before showing its inline controls.
func TestKeyboardClearAtEnding(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "short", `:: Start
<<choice [[Finish|End]]>>

:: End
`)
	r.restart(map[string]string{"STORY_KEYBOARD": "on"})
	ctx := from(aliceDM, alice, r.clock.Now())
	ctx.Buttons, ctx.Keyboard = true, true
	r.c.tool(storyTool, map[string]string{"args": "short"}, ctx)
	r.clock.advance(time.Minute)
	r.ops()

	ctx = from(aliceDM, alice, r.clock.Now())
	ctx.Buttons, ctx.Keyboard = true, true
	r.c.tool(replyTool, map[string]string{"text": "Finish"}, ctx)
	r.clock.advance(time.Minute)
	var posts []outboxOp
	for _, op := range r.ops() {
		if op.Op == "post" {
			posts = append(posts, op)
		}
	}
	if len(posts) != 2 || posts[0].Text != statusLine("Reply keyboard updated.") ||
		!posts[0].NoKeyboard || len(posts[0].Buttons) != 0 || len(posts[1].Buttons) == 0 {
		t.Fatalf("ending posts %+v", posts)
	}
}

func TestReloadAndEnd(t *testing.T) {
	r := newRig(t, nil)
	listener, err := r.s.listenReload()
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	r.story("test", aliceDM, alice, false)
	original := r.s.stories["test"]
	writeStory(t, r.s.cfg.StoryDir, "another", ":: StoryTitle\nAnother\n\n:: Start\nHello.\n")
	for _, want := range []string{"Added 1 story", "Added 0 stories"} {
		if got, err := requestReload(r.dir); err != nil || got != want {
			t.Fatalf("reload %q: %v", got, err)
		}
	}
	r.s.mu.Lock()
	kept := r.s.stories["test"] == original && r.s.stories["another"] != nil
	r.s.mu.Unlock()
	if !kept {
		t.Fatal("reload lost or replaced a story")
	}
	if got := words(r.story("end", aliceDM, alice, false)); got != "_[The story is stopped. /story lists them.]_" {
		t.Fatalf("end after reload: %q", got)
	}
	if got := words(r.story("list", aliceDM, alice, false)); !strings.Contains(got, "Another") {
		t.Fatalf("list: %q", got)
	}
}

func TestReloadDiscovery(t *testing.T) {
	r := newRig(t, nil)
	listener, err := r.s.listenReload()
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	t.Chdir(r.s.cfg.StoryDir)
	writeStory(t, ".", "added", testStory)
	if _, err := requestReload(t.TempDir()); err == nil {
		t.Fatal("ignored explicit state directory")
	}
	if got, err := requestReload(""); err != nil || got != "Added 1 story" {
		t.Fatalf("from stories: %q %v", got, err)
	}
	t.Chdir(r.dir)
	if got, err := requestReload(""); err != nil || got != "Added 0 stories" {
		t.Fatalf("from state: %q %v", got, err)
	}
	t.Chdir(t.TempDir())
	if _, err := requestReload(""); err == nil || !strings.Contains(err.Error(), "STORY_STATE_DIR") {
		t.Fatalf("missing socket: %v", err)
	}
}

func TestTelegramSendsOutgoingChoiceAsPlayerMessage(t *testing.T) {
	const message = "Meet me. Bring the key."
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "reply", ":: StorySettings\nplayer speaker: me\n\n:: Start\nReady?\n"+
		"<<choice [[Wait outside^I’ll wait outside.|Wait]]>>\n"+
		"<<choice [[Send a note^"+message+"|Send]]>>\n"+
		":: Wait\nAlice waits outside.\n"+
		":: Send\nSee you there.\n")
	r.restart(map[string]string{"STORY_KEYBOARD": "outgoing"})
	ctx := from(aliceDM, alice, r.clock.Now())
	ctx.Network, ctx.Buttons, ctx.Keyboard = "telegram", true, true
	r.c.tool(storyTool, map[string]string{"args": "reply"}, ctx)
	r.clock.advance(time.Minute)
	ops := r.ops()
	if len(ops) != 1 || !slices.Equal(ops[0].Keyboard, []string{"I’ll wait outside.", message}) ||
		ops[0].Text != "Ready?" || len(ops[0].Buttons) != 0 {
		t.Fatalf("expected both spoken replies on one keyboard: %+v", ops)
	}

	ctx = from(aliceDM, alice, r.clock.Now())
	ctx.Network, ctx.Buttons, ctx.Keyboard = "telegram", true, true
	r.c.tool(replyTool, map[string]string{"text": message}, ctx)
	r.clock.advance(time.Minute)
	var continued bool
	for _, op := range r.ops() {
		if op.Op == "post" && (strings.HasPrefix(op.Text, "**You**:") || op.Text == "Alice waits outside.") {
			t.Fatalf("duplicate reply or wrong branch: %q", op.Text)
		}
		continued = continued || op.Op == "post" && op.Text == "See you there." && slices.Equal(op.Keyboard, blankKeys(2))
	}
	if !continued {
		t.Fatal("typed reply did not continue and clear the keys")
	}
}

// TestSlashReplyKeys: a reply that starts with a slash is a key too, with an
// unseen mark before it, so that sending it is no command. It counts with the
// mark, or without it if the network drops it.
func TestSlashReplyKeys(t *testing.T) {
	for _, tc := range []struct{ name, story, key, next string }{
		{"a line of the reader's", ":: Start\nHush.\n<me>/shrug</me>\nFine.\n", "/shrug", "Fine."},
		{"a choice", ":: Start\nReady?\n<<choice [[Sulk^/shrug|Sulk]]>>\n<<choice [[Go^Off we go.|Go]]>>\n:: Sulk\nFine.\n:: Go\nGood.\n", "/shrug", "Fine."},
	} {
		for _, sent := range []string{slashMark + tc.key, tc.key} {
			t.Run(tc.name, func(t *testing.T) {
				r := newRig(t, nil)
				writeStory(t, filepath.Join(r.dir, "stories"), "reply", ":: StorySettings\nplayer speaker: me\n\n"+tc.story)
				r.restart(map[string]string{"STORY_KEYBOARD": "outgoing"})
				tool := func(name string, args map[string]string) (ops []addon.Op) {
					ctx := from(aliceDM, alice, r.clock.Now())
					ctx.Network, ctx.Buttons, ctx.Keyboard = "telegram", true, true
					r.c.tool(name, args, ctx)
					r.clock.advance(time.Minute)
					return r.ops()
				}
				ops := tool(storyTool, map[string]string{"args": "reply"})
				if len(ops) == 0 || !slices.Contains(ops[len(ops)-1].Keyboard, slashMark+tc.key) {
					t.Fatalf("no key for %q: %+v", tc.key, ops)
				}
				ops = tool(replyTool, map[string]string{"text": sent})
				if !slices.ContainsFunc(ops, func(op addon.Op) bool { return op.Text == tc.next }) {
					t.Fatalf("%q did not carry on: %+v", sent, ops)
				}
				if slices.ContainsFunc(ops, func(op addon.Op) bool { return strings.Contains(op.Text, tc.key) }) {
					t.Fatalf("the bot posted the reader's line too: %+v", ops)
				}
			})
		}
	}
}

func TestOutgoingReplyKeysKeepMessagesIntact(t *testing.T) {
	s := &server{cfg: config{Keyboard: true}}
	p := &play{Open: true, Keyboard: true, Choices: []story.Link{
		{Text: "Confirm", Reply: "I’m ready."},
		{Text: "Decline"},
		{Text: "More", Reply: strings.Repeat("x", maxLabel+1)},
		{Text: "Another note", Reply: "Decline"},
		{Text: "Command", Reply: "/story stop"},
	}}
	if got := s.wantKeys(p); len(got) != 0 {
		t.Fatalf("outgoing keys %q", got)
	}
	p.Buttons, p.UsedKeys = true, true
	p.SpeechKeys = s.speechOptions(p)
	if got := s.wantKeys(p); len(got) != 0 {
		t.Fatalf("valid spoken keys %q", got)
	}
	p.Choices = []story.Link{{Text: "I’m ready.", Reply: "I’m ready."}}
	p.SpeechKeys = s.speechOptions(p)
	if got := s.wantKeys(p); !slices.Equal(got, []string{"I’m ready."}) {
		t.Fatalf("spoken menu keys %q", got)
	}
}

// TestTextMenuLettersInStoryOrder: a text menu lists its choices in
// the story's order, lettered a, b, c. A play saved while its menu
// showed each choice's initial still takes those, typed or with /pick,
// until its next menu, which is lettered a, b, c again.
func TestTextMenuLettersInStoryOrder(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "shortcuts", `:: Start
Which way?
[[Barn|Barn]]
[[Bridge|Bridge]]
[[Creek|Creek]]
[[Field|Field]]

:: Barn
Alice reaches the barn.

:: Bridge
Alice reaches the bridge.

:: Creek
Alice reaches the creek.

:: Field
Alice reaches the field.
`)
	const menu = "Which way?\n\na. _Barn_\nb. _Bridge_\nc. _Creek_\nd. _Field_"
	r.restart(nil)
	r.story("shortcuts", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	if got := r.posts(); !slices.Contains(got, menu) {
		t.Fatalf("menu %q, want %q", got, menu)
	}
	if keys := r.chatState(aliceDM).Play.ChoiceKeys; keys != nil {
		t.Errorf("a new menu saved keys %q", keys)
	}
	r.reply("d", aliceDM, alice)
	r.clock.advance(time.Minute)
	if got := r.posts(); !slices.Contains(got, "Alice reaches the field.") {
		t.Fatalf("d did not pick the fourth choice: %q", got)
	}

	// A play saved while its menu read b. Barn, c. Creek, d. Bridge,
	// f. Field.
	saved := func() {
		t.Helper()
		r.story("restart", aliceDM, alice, false)
		r.clock.advance(time.Minute)
		r.posts()
		r.s.mu.Lock()
		r.s.chats[aliceDM].Play.ChoiceKeys = []string{"b", "d", "c", "f"}
		r.s.mu.Unlock()
		r.restart(nil)
	}
	for _, c := range []struct {
		typed string
		pick  bool
		want  string
	}{
		{"D", false, "Alice reaches the bridge."},
		{"2", false, "Alice reaches the creek."}, // the second line as it was listed
		{"f", true, "Alice reaches the field."},
		{"b", true, "Alice reaches the barn."},
	} {
		saved()
		if c.pick {
			r.pick(c.typed, aliceDM, alice)
		} else {
			r.reply(c.typed, aliceDM, alice)
		}
		r.clock.advance(time.Minute)
		if got := r.posts(); !slices.Contains(got, c.want) {
			t.Fatalf("%q (pick %v) on a saved menu: %q, want %q", c.typed, c.pick, got, c.want)
		}
	}

	// The next menu is lettered a, b, c again, and picks by them.
	saved()
	r.story("restart", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	if got := r.posts(); !slices.Contains(got, menu) {
		t.Fatalf("the next menu %q, want %q", got, menu)
	}
	if keys := r.chatState(aliceDM).Play.ChoiceKeys; keys != nil {
		t.Errorf("the next menu kept keys %q", keys)
	}
	r.pick("d", aliceDM, alice) // d. Bridge on the saved menu
	r.clock.advance(time.Minute)
	if got := r.posts(); !slices.Contains(got, "Alice reaches the field.") {
		t.Fatalf("/pick d on the next menu: %q", got)
	}
}

// TestTypedNumberFollowsMenu: on a text menu, a typed number picks the
// line listed at that place, which is the choice's place in the story.
func TestTypedNumberFollowsMenu(t *testing.T) {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "order", ":: Start\nWhich?\n<<choice [[Stay|Stay]]>>\n<<choice [[Go|Go]]>>\n:: Stay\nAlice stays.\n:: Go\nAlice goes.\n")
	r.restart(nil)
	r.story("order", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	posts := r.posts()
	if !slices.ContainsFunc(posts, func(p string) bool { return strings.Contains(p, "a. _Stay_\nb. _Go_") }) {
		t.Fatalf("menu not in story order: %q", posts)
	}
	r.c.tool(replyTool, map[string]string{"text": "2"}, from(aliceDM, alice, r.clock.Now()))
	r.clock.advance(time.Minute)
	if posts := r.posts(); !slices.Contains(posts, "Alice goes.") {
		t.Fatalf("2 didn't pick the second line listed: %q", posts)
	}
}

// TestSaveOneBad: a chat that can't be written is kept as last saved, and
// the others are saved.
func TestSaveOneBad(t *testing.T) {
	r := newRig(t, nil)
	r.story("test", aliceDM, alice, false)
	r.s.mu.Lock()
	r.s.chats[aliceDM].Play.Vars["bad"] = math.Inf(1)
	r.s.mu.Unlock()
	r.story("test", bobChat, bob, true)
	if !strings.Contains(r.logs.String(), "saving failed") {
		t.Fatal("saved an infinity")
	}
	r.restart(nil)
	if r.playOf(aliceDM) == nil || r.playOf(bobChat) == nil {
		t.Error("a play is gone")
	}
}
