package main

import (
	"fmt"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/signalbot/addon"
)

// botBucket is signalbot's count of a chat's posts, as its limiter keeps
// it: per minute, at most burst, a token taken as a post is read.
type botBucket struct {
	every   time.Duration
	burst   float64
	tokens  float64
	at      time.Time
	started bool
}

// allow takes a token at now, if there is one.
func (b *botBucket) allow(now time.Time) bool {
	if !b.started {
		b.tokens, b.at, b.started = b.burst, now, true
	}
	b.tokens = min(b.burst, b.tokens+float64(now.Sub(b.at))/float64(b.every))
	b.at = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// paceStory is a story of n steps, each of lines lines, the last a
// question whose choices have replies, then an ending.
func paceStory(n, lines int) string {
	var b strings.Builder
	for i := range n {
		name := fmt.Sprintf("Step%d", i)
		if i == 0 {
			name = "Start"
		}
		next := fmt.Sprintf("Step%d", i+1)
		if i == n-1 {
			next = "End"
		}
		fmt.Fprintf(&b, ":: %s\n", name)
		for j := range lines {
			fmt.Fprintf(&b, "Alice says line %03d.\n", i*lines+j)
		}
		fmt.Fprintf(&b, "<<choice [[Go^Bob goes on, %d|%s]]>> | <<choice [[Stay^Bob stays, %d|%s]]>>\n\n", i, next, i, next)
	}
	b.WriteString(":: End\nBob waves.\n")
	return b.String()
}

// paced is what a run against signalbot's limiter saw: the posts read,
// in order, with the times they were read; those dropped; and the time
// the ending came.
type paced struct {
	posts   []string
	at      []time.Time
	dropped []string
	ended   time.Time
}

// drive reads chat's outbox every step until the story ends or limit
// passes, as a bot does, each post through b; with press, it presses a
// question's first choice as soon as it is read.
func (r *rig) drive(chat, user string, b *botBucket, step, limit time.Duration, press bool, got *paced) {
	r.t.Helper()
	r.driveBy(chat, user, b, func() time.Duration { return step }, limit, press, got)
}

// driveBy is drive, reading the outbox each next() apart.
func (r *rig) driveBy(chat, user string, b *botBucket, next func() time.Duration, limit time.Duration, press bool, got *paced) {
	r.t.Helper()
	for end := r.clock.Now().Add(limit); r.clock.Now().Before(end); {
		r.clock.advance(next())
		for _, o := range r.ops() {
			if o.Op != "post" || o.Chat != chat {
				continue
			}
			now := r.clock.Now()
			if !b.allow(now) {
				got.dropped = append(got.dropped, o.Text)
				continue
			}
			got.posts, got.at = append(got.posts, o.Text), append(got.at, now)
			if strings.HasPrefix(o.Text, "— The End") {
				got.ended = now
				return
			}
			if press && len(o.Buttons) > 0 && o.OnPress == pressTool && !strings.HasPrefix(o.Text, "— The End") {
				r.press(o.Buttons[0][0].Data, chat, user)
			}
		}
	}
}

// checkOrder fails unless got has every line of a paceStory of total
// lines once, in order, and no post was dropped.
func checkOrder(t *testing.T, got *paced, total int) {
	t.Helper()
	if len(got.dropped) > 0 {
		t.Fatalf("%d posts dropped, the first %q", len(got.dropped), got.dropped[0])
	}
	n := 0
	for _, p := range got.posts {
		if i := strings.Index(p, "line "); i >= 0 {
			if want := fmt.Sprintf("line %03d.", n); !strings.HasPrefix(p[i:], want) {
				t.Fatalf("post %q, want %q", p, want)
			}
			n++
		}
	}
	if n != total || got.ended.IsZero() {
		t.Fatalf("%d of %d lines, ended %v", n, total, got.ended)
	}
}

// paceRig is a rig with story pace, its ending found in chat id and fast
// mode on there if fast.
func paceRig(t *testing.T, vars map[string]string, id string, steps, lines int, fast bool) *rig {
	r := newRig(t, vars)
	writeStory(t, filepath.Join(r.dir, "stories"), "pace", paceStory(steps, lines))
	r.restart(vars)
	r.s.mu.Lock()
	r.s.chats[id] = &chat{Fast: fast, Found: map[string][]string{"pace": {"End"}}}
	r.s.mu.Unlock()
	return r
}

// TestRateFastPicks: in a DM in fast mode, with every choice pressed
// the moment it is asked, the story keeps under signalbot's rate, at
// its defaults and at 20 a minute: no post dropped, every line in order.
func TestRateFastPicks(t *testing.T) {
	for _, rate := range []int{40, 20} {
		vars := map[string]string{"STORY_RATE": fmt.Sprint(rate)}
		r := paceRig(t, vars, bobChat, 12, 3, true)
		r.story("pace", bobChat, alice, true)
		b := &botBucket{every: time.Minute / time.Duration(rate), burst: 10}
		var got paced
		r.drive(bobChat, bob, b, 100*time.Millisecond, time.Hour, true, &got)
		checkOrder(t, &got, 36)
		// 12 questions answered, so 12 said posts, the last line and the
		// ending.
		if n := len(got.posts); n != 36+12+2 {
			t.Errorf("rate %d: %d posts %q", rate, n, got.posts)
		}
		// Kept to the rate: 50 posts in no less than 40 tokens' time.
		if d := got.at[len(got.at)-1].Sub(got.at[0]); d < 39*time.Minute/time.Duration(rate) {
			t.Errorf("rate %d: all posts in %s", rate, d)
		}
	}
	// The same, with the engine told a rate far over the bot's: posts
	// are dropped.
	r := paceRig(t, map[string]string{"STORY_RATE": "6000"}, bobChat, 12, 3, true)
	r.story("pace", bobChat, alice, true)
	var got paced
	r.drive(bobChat, bob, &botBucket{every: 1500 * time.Millisecond, burst: 10}, 100*time.Millisecond, 5*time.Minute, true, &got)
	if len(got.dropped) == 0 {
		t.Errorf("no post dropped over the rate")
	}
}

// TestRateSpeed: STORY_SPEED 0.5 in fast mode, in a DM, posts lines
// faster than signalbot takes them: they wait, and none is dropped.
func TestRateSpeed(t *testing.T) {
	vars := map[string]string{"STORY_SPEED": "0.5"}
	r := paceRig(t, vars, aliceDM, 10, 6, true)
	r.story("pace", aliceDM, alice, true)
	b := &botBucket{every: 1500 * time.Millisecond, burst: 10}
	var got paced
	r.drive(aliceDM, alice, b, 100*time.Millisecond, time.Hour, true, &got)
	checkOrder(t, &got, 60)
}

// TestRateBurst: a passage of many lines at a high STORY_SPEED posts the
// first burst at its pace, then one a token; a restart while it waits
// keeps the count, so none is dropped after it either.
func TestRateBurst(t *testing.T) {
	vars := map[string]string{"STORY_SPEED": "0.01"}
	for _, restart := range []bool{false, true} {
		r := paceRig(t, vars, aliceDM, 1, 40, false)
		r.story("pace", aliceDM, alice, true)
		b := &botBucket{every: 1500 * time.Millisecond, burst: 10}
		var got paced
		r.drive(aliceDM, alice, b, 100*time.Millisecond, 3*time.Second, true, &got)
		if n := len(got.posts); n < 9 || n > 11 {
			t.Fatalf("restart %v: %d posts in the first 3 seconds", restart, n)
		}
		if restart {
			r.drive(aliceDM, alice, b, 100*time.Millisecond, 10*time.Second, true, &got)
			r.restart(vars)
		}
		r.drive(aliceDM, alice, b, 100*time.Millisecond, time.Hour, true, &got)
		checkOrder(t, &got, 40)
		if d := got.ended.Sub(got.at[0]); d < 30*1500*time.Millisecond {
			t.Errorf("restart %v: 41 posts in %s", restart, d)
		}
	}
}

// TestRateHeld: pointers to the question go only while the chat has a
// token to spare, so a pile of replies never holds the story back; the
// question asked again and again while the chat has no token waits in
// order, each one's ID passed on, so a press marks the choice on the
// last.
func TestRateHeld(t *testing.T) {
	r := paceRig(t, nil, bobChat, 2, 2, false)
	r.story("pace", bobChat, alice, true)
	b := &botBucket{every: 1500 * time.Millisecond, burst: 10}
	var got paced
	r.drive(bobChat, bob, b, 100*time.Millisecond, time.Minute, false, &got)
	if len(got.posts) != 2 || len(got.dropped) > 0 {
		t.Fatalf("before the question %q", got.posts)
	}
	for range 14 {
		r.reply("hmm", bobChat, bob)
	}
	r.drive(bobChat, bob, b, 100*time.Millisecond, 100*time.Millisecond, false, &got)
	pointers := len(got.posts) - 2
	if pointers < 1 || pointers > 8 || len(got.dropped) > 0 {
		t.Fatalf("pointers %d of 14, dropped %q", pointers, got.dropped)
	}
	for range 8 {
		r.story("", bobChat, alice, true) // asked again
	}
	if n := heldCount(r, bobChat); n < 5 {
		t.Fatalf("%d held", n)
	}
	var question addon.Op
	asked := 0
	for end := r.clock.Now().Add(time.Minute); r.clock.Now().Before(end); r.clock.advance(100 * time.Millisecond) {
		for _, o := range r.ops() {
			if o.Op != "post" {
				continue
			}
			if !b.allow(r.clock.Now()) {
				t.Fatalf("dropped %q", o.Text)
			}
			if len(o.Buttons) > 0 {
				question = o
				asked++
			}
		}
	}
	if asked != 8 || question.ID == "" || question.ID != askPost(r, bobChat) {
		t.Fatalf("asked %d, question %+v, ask %s", asked, question, askPost(r, bobChat))
	}
	r.press(question.Buttons[0][0].Data, bobChat, bob)
	ops := r.ops()
	if len(ops) == 0 || ops[0].Op != "buttons" || ops[0].Post != question.ID {
		t.Fatalf("the press marked %+v, want post %s", ops, question.ID)
	}
	r.s.mu.Lock()
	ch := r.s.chats[bobChat]
	held, ask := len(ch.Held), ch.Play.AskPost
	r.s.mu.Unlock()
	if held != 0 || strings.HasPrefix(ask, heldPrefix) {
		t.Errorf("still held %d, ask %q", held, ask)
	}
}

// heldCount is how many ops chat holds.
func heldCount(r *rig, chat string) int {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	return len(r.s.chats[chat].Held)
}

// askPost is the ID the engine keeps for chat's open question's post.
func askPost(r *rig, chat string) string {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	return r.s.chats[chat].Play.AskPost
}

// TestRateNormal: at the normal pace a DM never waits for a token: the
// count never runs short.
func TestRateNormal(t *testing.T) {
	r := paceRig(t, nil, aliceDM, 6, 8, false)
	r.story("pace", aliceDM, alice, true)
	b := &botBucket{every: 1500 * time.Millisecond, burst: 10}
	var got paced
	r.drive(aliceDM, alice, b, 100*time.Millisecond, time.Hour, true, &got)
	checkOrder(t, &got, 48)
	r.s.mu.Lock()
	tokens := r.s.chats[aliceDM].Bucket.Tokens
	r.s.mu.Unlock()
	if tokens < 5 {
		t.Errorf("%.2f tokens left at the normal pace", tokens)
	}
}

// TestRateConfig: STORY_RATE and STORY_BURST, by default signalbot's.
func TestRateConfig(t *testing.T) {
	get := func(vars map[string]string) func(string) string {
		return func(k string) string {
			if k == "STORY_STATE_DIR" {
				return "/tmp/x"
			}
			return vars[k]
		}
	}
	c, err := loadConfig(get(nil))
	if err != nil || c.Rate != 40 || c.Burst != 10 {
		t.Fatalf("defaults %d/%d %v", c.Rate, c.Burst, err)
	}
	c, err = loadConfig(get(map[string]string{"STORY_RATE": "20", "STORY_BURST": "5"}))
	if err != nil || c.Rate != 20 || c.Burst != 5 {
		t.Fatalf("set %d/%d %v", c.Rate, c.Burst, err)
	}
	for _, bad := range []string{"0", "-1", "x", "1.5"} {
		if _, err := loadConfig(get(map[string]string{"STORY_BURST": bad})); err == nil || !strings.Contains(err.Error(), "STORY_BURST") {
			t.Errorf("STORY_BURST %q: %v", bad, err)
		}
	}
}

// TestRateHeldRestart: posts held over a restart go out after it, in
// order, at the rate; held over a day, as the outbox would drop them
// unread, they are dropped.
func TestRateHeldRestart(t *testing.T) {
	const q = "Alice says line 001." // the question
	for _, down := range []time.Duration{10 * time.Second, 2 * time.Hour, 25 * time.Hour} {
		r := paceRig(t, nil, bobChat, 2, 2, false)
		r.story("pace", bobChat, alice, true)
		b := &botBucket{every: 1500 * time.Millisecond, burst: 10}
		var got paced
		r.drive(bobChat, bob, b, 100*time.Millisecond, time.Minute, false, &got)
		for range 12 {
			r.story("", bobChat, alice, true) // asked again
		}
		r.drive(bobChat, bob, b, 100*time.Millisecond, time.Second, false, &got)
		sent := slices.Index(got.posts, q)
		sent = len(got.posts) - sent - 1 // asked again before the restart
		if sent >= 12 || heldCount(r, bobChat) == 0 {
			t.Fatalf("down %s: none held", down)
		}
		r.c.outbox(r.at) // down for a while, as a restart is
		r.c.close()
		r.s.stopTimers()
		r.s.save()
		r.clock.advance(down)
		r.start(nil)
		r.drive(bobChat, bob, b, 100*time.Millisecond, time.Minute, false, &got)
		asked := -1 // the first
		for _, p := range got.posts {
			if p == q {
				asked++
			}
		}
		want := 12
		if down > holdFor {
			want = sent // those sent before the restart
		}
		if len(got.dropped) > 0 || asked != want {
			t.Errorf("down %s: asked %d again, want %d, dropped %q", down, asked, want, got.dropped)
		}
		if down > holdFor && !strings.Contains(r.logs.String(), "held posts dropped") {
			t.Errorf("down %s: no log of the posts dropped", down)
		}
	}
}

// TestRateSmallBurst: with a burst smaller than a token and readSlack's
// worth, the rest of the margin is time; the bot reading each post up to
// readSlack late, at random, drops none.
func TestRateSmallBurst(t *testing.T) {
	for _, c := range []struct{ rate, burst int }{{40, 1}, {40, 2}, {20, 1}, {600, 3}} {
		vars := map[string]string{"STORY_RATE": fmt.Sprint(c.rate), "STORY_BURST": fmt.Sprint(c.burst)}
		r := paceRig(t, vars, bobChat, 6, 3, true)
		r.story("pace", bobChat, alice, true)
		b := &botBucket{every: time.Minute / time.Duration(c.rate), burst: float64(c.burst)}
		rnd := rand.New(rand.NewPCG(1, uint64(c.rate*100+c.burst)))
		late := func() time.Duration { return time.Millisecond + rnd.N(readSlack) }
		var got paced
		r.driveBy(bobChat, bob, b, late, 2*time.Hour, true, &got)
		checkOrder(t, &got, 18)
	}
}

// TestRateChatter: replies that answer nothing, a pile of them, don't
// hold the story back: pointers go only with a token to spare, and the
// line after a press comes at once.
func TestRateChatter(t *testing.T) {
	r := paceRig(t, nil, bobChat, 2, 2, true)
	r.story("pace", bobChat, alice, true)
	b := &botBucket{every: 1500 * time.Millisecond, burst: 10}
	var got paced
	r.drive(bobChat, bob, b, 100*time.Millisecond, time.Minute, false, &got)
	for range 300 {
		r.reply("hmm", bobChat, bob)
		r.drive(bobChat, bob, b, 100*time.Millisecond, 100*time.Millisecond, false, &got)
	}
	pointers := len(got.posts) - 2
	r.press(choiceButtons(r.s.chats[bobChat].Play.Run, 1, r.s.chats[bobChat].Play.Choices, 0)[0][0].Data, bobChat, bob)
	pressed := r.clock.Now()
	n := len(got.posts)
	r.drive(bobChat, bob, b, 100*time.Millisecond, time.Hour, true, &got)
	checkOrder(t, &got, 4)
	// After the press: its reply, then the next line, soon.
	i := slices.IndexFunc(got.posts[n:], func(p string) bool { return strings.HasPrefix(p, "Alice says line 002.") })
	if i < 0 || got.at[n+i].Sub(pressed) > 5*time.Second {
		t.Errorf("%d pointers; the line after the press %d posts on", pointers, i)
	}
}

// TestRateStopHeld: the question asked again while the chat has no
// token, then the story restarted or stopped: what the old play held is
// dropped, so it never comes after the restart or the stop.
func TestRateStopHeld(t *testing.T) {
	const q = "Alice says line 001." // the question
	for _, cmd := range []string{"restart", "stop"} {
		r := paceRig(t, nil, bobChat, 2, 2, false)
		r.story("pace", bobChat, alice, true)
		b := &botBucket{every: 1500 * time.Millisecond, burst: 10}
		var got paced
		r.drive(bobChat, bob, b, 100*time.Millisecond, time.Minute, false, &got)
		for range 12 {
			r.story("", bobChat, alice, true) // asked again
		}
		r.drive(bobChat, bob, b, 100*time.Millisecond, 100*time.Millisecond, false, &got)
		if heldCount(r, bobChat) == 0 {
			t.Fatalf("%s: none held", cmd)
		}
		r.story(cmd, bobChat, alice, true)
		if n := heldCount(r, bobChat); n != 0 {
			t.Errorf("%s: %d still held", cmd, n)
		}
		n := len(got.posts)
		r.drive(bobChat, bob, b, 100*time.Millisecond, time.Minute, false, &got)
		after := got.posts[n:]
		if len(got.dropped) > 0 {
			t.Errorf("%s: dropped %q", cmd, got.dropped)
		}
		switch {
		case cmd == "stop" && len(after) > 0:
			t.Errorf("stop: then %q", after)
		case cmd == "restart" && (len(after) < 2 || after[0] != "Alice says line 000." || after[1] != q):
			t.Errorf("restart: then %q", after)
		}
	}
}
