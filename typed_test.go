package main

import (
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/robdevops/signalbot/addon"
)

// TestReadReply: the model's reply is read by its last {"choice": N}
// object, else its last standalone integer in range; out of range, or
// nothing to read, is no answer.
func TestReadReply(t *testing.T) {
	for _, c := range []struct {
		reply    string
		cut      bool // cut off at max_tokens
		choice   int
		readable bool
		json     bool
		ints     int
	}{
		{`{"choice": 2}`, false, 2, true, true, 1},
		{"```json\n{\"choice\": 1}\n```\n", false, 1, true, true, 1},
		{`  {"choice":0}  `, false, 0, true, true, 1},
		{`{"choice": 1} no, wait: {"choice": 2}`, false, 2, true, true, 2},
		{`{"answer": {"choice": 2}}`, false, 2, true, true, 1},
		{`{"choice": 2, "alt": {"choice": 1}}`, false, 2, true, true, 2}, // not the inner one
		{`{"choice": 2, "why": "Alice waits"}`, false, 2, true, true, 1},
		{`{"Choice": 2}`, false, 2, true, true, 1},
		{`{"choice": "2"}`, false, 2, true, true, 1},
		{`{"choice": 2.0}`, false, 2, true, true, 0},
		{`{"choice": 3}`, false, 0, false, true, 1},    // out of range: no answer
		{`{"choice": -1} 2`, false, 0, false, true, 2}, // the JSON decides, not the integers
		{`{"choice": 1.5}`, false, 0, false, true, 0},  // not a whole number
		{`{"choice": null}`, false, 0, false, true, 0},
		{`{"choice": true}`, false, 0, false, true, 0},
		{`{"choice": 2}`, true, 2, true, true, 1},   // whole JSON, though cut off after
		{`{"answer": 2}`, false, 2, true, false, 1}, // no "choice": its integers count
		{`{"note": "Bob picks 2"}`, false, 2, true, false, 1},
		{"Option 1 asks Bob now, option 2 waits. So 2.", false, 2, true, false, 3},
		{"Not 1, it's 2", false, 2, true, false, 2},
		{"2, or rather 0", false, 0, true, false, 2},
		{"Alice means 2 in 2026", false, 2, true, false, 2}, // 2026 is out of range: the last in range
		{"-1", false, 0, false, false, 1},                   // negative: out of range
		{"choice -1", false, 0, false, false, 1},
		{"choice: −2", false, 0, false, false, 1},
		{"options 1-2: 1", false, 1, true, false, 3},                                  // a hyphen, not a minus
		{"I pick 1.\n\n1. Call Bob now.\n2. Wait.", false, 1, true, false, 3},         // the options repeated
		{"2. Leave it for now.", false, 2, true, false, 1},                            // one option quoted: the answer
		{"Option 1 calls now. Option 2 waits. The message", true, 0, false, false, 2}, // cut off: no answer
		{"2", true, 0, false, false, 1},                                               // cut off: no JSON, no answer
		{"the 2nd one", false, 0, false, false, 0},
		{"maybe 1.5", false, 0, false, false, 0},
		{"I can't tell", false, 0, false, false, 0},
		{"", false, 0, false, false, 0},
		{`{"choice": }`, false, 0, false, false, 0},
	} {
		got := readReply(c.reply, 2, c.cut)
		if got.Choice != c.choice || got.Readable != c.readable || got.JSON != c.json || got.Ints != c.ints {
			t.Errorf("%q (cut %v): %+v, want choice %d readable %v JSON %v ints %d", c.reply, c.cut, got, c.choice, c.readable, c.json, c.ints)
		}
	}
}

// TestAskPrompt: the model is asked for JSON, told to read the whole
// message, refusals and deferrals included, and to answer 0 where the
// message could mean more than one option.
func TestAskPrompt(t *testing.T) {
	for _, want := range []string{`{"choice": N}`, "whole message's meaning", "not now", "tomorrow", "more than one option", "exactly one option", "Alice"} {
		if !strings.Contains(askPrompt, want) {
			t.Errorf("the prompt has no %q", want)
		}
	}
}

// askRig is a rig whose model answers answer, at the test story's choice
// in Alice's DM, without buttons.
func askRig(t *testing.T, answer string) *rig {
	t.Helper()
	return askRigFunc(t, func(string) string { return answer })
}

// askRigFunc is askRig with model answering each reading.
func askRigFunc(t *testing.T, model func(string) string) *rig {
	t.Helper()
	r := newRig(t, nil)
	r.model = model
	r.restart(nil)
	r.story("test", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	r.posts()
	return r
}

// waitAsked waits for the model's reading of a typed answer in chat to end,
// its save included.
func (r *rig) waitAsked(chat string) {
	r.t.Helper()
	done := make(chan struct{})
	go func() {
		r.s.asks.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		r.t.Fatal("the model's answer never came")
	}
	r.s.mu.Lock()
	asking := r.s.asking[chat]
	r.s.mu.Unlock()
	if asking {
		r.t.Fatal("the model's reading ended, but the chat is still marked as asking")
	}
}

// TestAskJSON: a {"choice": N} answer, in a code fence, picks N.
// It asks for no reasoning.
func TestAskJSON(t *testing.T) {
	r := askRig(t, "```json\n{\"choice\": 2}\n```")
	r.reply("whichever Bob took", aliceDM, alice)
	r.waitPassage(aliceDM, "Right")
	r.waitAsked(aliceDM)
	r.c.mu.Lock()
	effort := slices.Clone(r.c.effort)
	r.c.mu.Unlock()
	if len(effort) != 1 || effort[0] != addon.ReasoningNone {
		t.Errorf("the model was asked for reasoning %q, want %q", effort, addon.ReasoningNone)
	}
}

// TestAskProse: a reply in words with several numbers picks the last,
// not the first, nor the choice sharing the message's words.
func TestAskProse(t *testing.T) {
	r := askRig(t, "Option 1 goes left now; option 2 doesn't. Bob would wait, so: 2")
	r.reply("left? nah, maybe tomorrow", aliceDM, alice) // shares "left" with choice 1
	r.waitPassage(aliceDM, "Right")
	r.waitAsked(aliceDM)
}

// TestAskZero: where the model means no choice, the reader is pointed to
// the question, though the message shares words with one.
func TestAskZero(t *testing.T) {
	r := askRig(t, `{"choice": 0}`)
	r.reply("left? hmm", aliceDM, alice) // shares "left" with choice 1
	r.waitAsked(aliceDM)
	r.waitPosts("↑ Type a choice's letter, or what you'd do.")
	r.s.mu.Lock()
	p := r.s.chats[aliceDM].Play
	passage, open := p.Passage, p.Open
	r.s.mu.Unlock()
	if passage != "Start" || !open {
		t.Fatalf("at %q, open %v: a choice was picked", passage, open)
	}
}

// TestAskFails: where the model can't say, by an error or a reply with
// nothing to read, it is asked once more, then the reader is pointed to
// the question, even where the message shares words with a choice.
func TestAskFails(t *testing.T) {
	for name, answer := range map[string]string{"error": modelFails, "no number": "Alice can't tell", "out of range": `{"choice": 7}`} {
		t.Run(name, func(t *testing.T) {
			var mu sync.Mutex
			asked := 0
			r := askRigFunc(t, func(string) string {
				mu.Lock()
				defer mu.Unlock()
				asked++
				return answer
			})
			r.reply("left? hmm", aliceDM, alice)
			r.waitAsked(aliceDM)
			r.waitPosts("↑ Type a choice's letter, or what you'd do.")
			mu.Lock()
			n := asked
			mu.Unlock()
			if n != askTries {
				t.Errorf("the model was asked %d times, want %d", n, askTries)
			}
			r.s.mu.Lock()
			p := r.s.chats[aliceDM].Play
			passage, open := p.Passage, p.Open
			r.s.mu.Unlock()
			if passage != "Start" || !open {
				t.Fatalf("at %q, open %v: a choice was picked", passage, open)
			}
		})
	}
}

// TestAskAgain: a reply the engine can't read is asked for again, and the
// second answer picks.
func TestAskAgain(t *testing.T) {
	var mu sync.Mutex
	asked := 0
	r := askRigFunc(t, func(string) string {
		mu.Lock()
		defer mu.Unlock()
		if asked++; asked == 1 {
			return modelFails
		}
		return `{"choice": 2}`
	})
	r.reply("whichever Bob would take", aliceDM, alice)
	r.waitPassage(aliceDM, "Right")
	r.waitAsked(aliceDM)
}

// TestAskLog: the log says how the model's reply was read, in counts,
// never the reply's text or the typed answer, whatever the outcome.
func TestAskLog(t *testing.T) {
	for _, c := range []struct {
		name, answer, typed, line string
	}{
		{"picked", "Bob would wait for Alice, I think. {\"choice\": 2}", "not today, Alice says",
			"the model read a typed answer (try 1): characters 48, integers 1, JSON true, cut off false: picked"},
		{"none", "Alice and Bob are both unclear. {\"choice\": 0}", "what about Bob",
			"the model read a typed answer (try 1): characters 45, integers 1, JSON true, cut off false: none"},
		{"unreadable", "Bob would ask Alice again", "hmm, Alice wonders",
			"the model read a typed answer (try 2): characters 25, integers 0, JSON false, cut off false: unreadable"},
		{"error", modelFails, "hmm, Alice wonders",
			"the model read a typed answer (try 2): no reply: unreadable"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := askRig(t, c.answer)
			r.reply(c.typed, aliceDM, alice)
			r.waitAsked(aliceDM)
			logs := r.logs.String()
			if !strings.Contains(logs, c.line) {
				t.Errorf("no %q in the log:\n%s", c.line, logs)
			}
			for _, text := range append(strings.Fields(c.answer), c.typed, "choice") {
				if len(text) > 3 && strings.Contains(logs, text) {
					t.Errorf("%q reached the log:\n%s", text, logs)
				}
			}
		})
	}
}
