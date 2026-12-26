package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/internal/state"
	"github.com/robdevops/storyengine/story"
)

// asked is a question as it was asked: what a press of one of its choices
// after it has passed needs to play on from it, as the original app's
// "tap any past choice to change your response" does.
type asked struct {
	Run     int          `json:"run"`
	Step    int          `json:"step"`
	At      time.Time    `json:"at"` // when it was first asked
	Story   string       `json:"story"`
	Passage string       `json:"passage"`
	Vars    story.Vars   `json:"vars,omitempty"`    // as they were at the question
	Visits  story.Visits `json:"visits,omitempty"`  // likewise
	Mark    string       `json:"mark,omitempty"`    // the passage of the last checkpoint reached, among Reached
	Reached []mark       `json:"reached,omitempty"` // every checkpoint reached
	Said    []string     `json:"said,omitempty"`
	Choices []story.Link `json:"choices"`
	Ask     string       `json:"ask,omitempty"`
	Post    string       `json:"post,omitempty"`  // the post that last asked it, with its buttons
	Text    string       `json:"text,omitempty"`  // that post's text, sent again when its buttons change; "" for Ask (postText)
	Chose   int          `json:"chose,omitempty"` // the choice its buttons show made, from 1
	// State is, for an engine story, the key of the play's State at the
	// question in its chat's States (keepStateLocked); "" for a story of
	// passages.
	State string `json:"state,omitempty"`
	// Marks is, for an engine story, the key of Reached in its chat's
	// Marks (keepMarksLocked), which it keeps in place of Reached: the
	// questions of a day share it.
	Marks string `json:"marks,omitempty"`

	size int // askedSize's result, or 0
}

// What is kept of the questions asked, as long as signalbot remembers a
// post's buttons: the newest 300 posts with buttons of the addon, in all
// its chats, each for 7 days. Their sizes (askedSize) add up to
// maxAskedBytes at most, half a save's cap: an engine's states can be
// large.
const (
	maxAsked      = 300
	maxAskedBytes = state.MaxBytes / 2
	askedFor      = 7 * 24 * time.Hour
)

// askedSize is about how many bytes a, a question of ch's, takes in a
// save, with the state it names.
func (ch *chat) askedSize(a *asked) int {
	if a.size == 0 {
		b, _ := json.MarshalIndent(a, "        ", "  ") // as deep as a save has it
		a.size = len(b) + base64.StdEncoding.EncodedLen(len(ch.States[a.State]))
	}
	return a.size
}

// pastPress starts a question's button's data: c.<run>.<step>.<n>.
const pastPress = "c"

// choiceData is the data of choice n (from 1) of the question at step of
// run.
func choiceData(run, step, n int) string { return fmt.Sprintf("%s.%d.%d.%d", pastPress, run, step, n) }

// choiceButtons keeps a choice on its own row when possible, packing
// larger sets within Signalbot's five rows of five buttons.
const maxChoiceButtons = 25

func choiceButtons(run, step int, cs []story.Link, chose int) [][]addon.Button {
	labels := choiceLabels(cs)
	var rows [][]addon.Button
	for i, l := range labels {
		b := addon.Button{Label: l, Data: choiceData(run, step, i+1)}
		if i+1 == chose {
			b.Label, b.Highlight = chosenLabel(cs, chose), true
		}
		rows = append(rows, []addon.Button{b})
	}
	if len(rows) > maxChoiceButtons {
		return nil
	}
	if len(rows) > 5 {
		packRows(&rows, 5) // one button per input row and at most 25 buttons
	}
	return rows
}

// chosenLabel is the label of choice n (from 1) once it is chosen: "✓ "
// and its button's label, or its text where the button shows a number.
func chosenLabel(cs []story.Link, n int) string {
	if strings.TrimSpace(cs[n-1].Text) == "" {
		return "✓ " + strconv.Itoa(n)
	}
	return fitLabel("✓ " + choiceLabels(cs)[n-1])
}

// rememberLocked keeps p's open question, just asked, in ch, as post
// with text asked it, if post has its buttons: one without can't be
// pressed. Those asked over askedFor ago, and the oldest past maxAsked or
// maxAskedBytes in all chats, are let go (pruneAskedLocked). s.mu is held.
func (s *server) rememberLocked(ch *chat, p *play, post, text string) {
	if s.stories[p.Story].NoRewind || chatStory(s.stories[p.Story]) { // no past choice is open
		return
	}
	if i := ch.askedAt(p.Run, p.Step); i >= 0 { // asked again
		ch.Asked[i].Post, ch.Asked[i].Text = post, askedText(ch.Asked[i].Ask, text)
		return
	}
	if post == "" {
		return
	}
	a := asked{Run: p.Run, Step: p.Step, At: s.clock.Now(), Story: p.Story, Passage: p.Passage, Vars: maps.Clone(p.Vars), Visits: maps.Clone(p.Visits),
		Reached: slices.Clone(reachedOf(p.Reached, p.Mark)), Said: slices.Clone(p.Said),
		Choices: slices.Clone(p.Choices), Ask: p.Ask, Post: post, Text: askedText(p.Ask, text), State: keepStateLocked(ch, p.State)}
	if s.stories[p.Story].Engine != nil {
		a.Marks, a.Reached = keepMarksLocked(ch, a.Reached), nil
	}
	if p.Mark != nil {
		a.Mark = p.Mark.Passage
	}
	ch.Asked = append(ch.Asked, a)
	s.pruneAskedLocked()
}

// askedText is what a question asked as ask keeps of the text of its
// post, text: "" where they are the same, as they mostly are, so a save
// holds it once.
func askedText(ask, text string) string {
	if text == ask {
		return ""
	}
	return text
}

// postText is the text of the post that last asked a.
func (a *asked) postText() string {
	if a.Text == "" {
		return a.Ask
	}
	return a.Text
}

// pruneAskedLocked lets go of the questions kept that signalbot no longer
// has the buttons of: those asked over askedFor ago, and, past maxAsked
// or maxAskedBytes in all chats, the oldest, but for size never the last
// one of a play on. Each chat's are oldest first. The states no
// play, checkpoint or question names any more go too. s.mu is held.
func (s *server) pruneAskedLocked() {
	now := s.clock.Now()
	n, size := 0, 0
	for _, ch := range s.chats {
		ch.Asked = slices.DeleteFunc(ch.Asked, func(a asked) bool { return !now.Before(a.At.Add(askedFor)) })
		if len(ch.Asked) == 0 {
			ch.Asked = nil
		}
		n += len(ch.Asked)
		for i := range ch.Asked {
			size += ch.askedSize(&ch.Asked[i])
		}
	}
	for ; n > maxAsked || size > maxAskedBytes; n-- {
		var oldest *chat
		for _, ch := range s.chats {
			if n <= maxAsked && len(ch.Asked) == 1 && ch.Play != nil && ch.Asked[0].Run == ch.Play.Run {
				continue
			}
			if len(ch.Asked) > 0 && (oldest == nil || ch.Asked[0].At.Before(oldest.Asked[0].At)) {
				oldest = ch
			}
		}
		if oldest == nil {
			break
		}
		size -= oldest.askedSize(&oldest.Asked[0])
		oldest.Asked = slices.Delete(oldest.Asked, 0, 1)
	}
	for _, ch := range s.chats {
		pruneStatesLocked(ch)
	}
}

// askedAt is the index of the question at step of run among those kept,
// or -1.
func (ch *chat) askedAt(run, step int) int {
	return slices.IndexFunc(ch.Asked, func(a asked) bool { return a.Run == run && a.Step == step })
}

// pastLocked is a press of choice n of a question that has passed, at
// step of run: once the chat has reached an ending of its story, the play
// goes back to that question and takes the choice, as a new run, in place
// of the play on; before, it is refused, as is the choice the play on
// took there. It is why it can't be, or "".
// s.mu is held.
func (s *server) pastLocked(c *addon.Context, ch *chat, run, step, n int) string {
	const gone = "That choice is too old to go back to."
	i := ch.askedAt(run, step)
	if id, _, _, _ := playedLocked(ch); i < 0 && chatStory(s.stories[id]) {
		return "That choice has passed."
	}
	if i < 0 {
		return gone
	}
	a := &ch.Asked[i]
	st := s.stories[a.Story]
	now := s.clock.Now()
	switch {
	case !now.Before(a.At.Add(askedFor)) || st == nil || !st.Has(a.Passage):
		return gone
	case st.NoRewind:
		return noRewindText
	case n < 1 || n > len(a.Choices):
		return "That button is out of date."
	case n == a.Chose && (!s.foundLocked(ch, a.Story) || ch.Play != nil && ch.Play.Run == run):
		// The play on took it: a second tap of a choice just made, say,
		// would go back and play its path again.
		return "Already chosen."
	case !s.foundLocked(ch, a.Story):
		return "You can change a past choice once you've reached an ending."
	case !st.Has(a.Choices[n-1].Target):
		return gone
	}
	p := &play{Story: a.Story, Passage: a.Passage, Vars: maps.Clone(a.Vars), Visits: maps.Clone(a.Visits), Choices: slices.Clone(a.Choices),
		Open: true, Ask: a.Ask, Said: slices.Clone(a.Said), Step: a.Step, Buttons: c.Buttons,
		Keyboard: c.Keyboard, KeyMax: c.KeyboardMax, MaxImages: c.MaxImages, EditVideo: c.EditVideo, EditImages: c.EditImages,
		Reached: reachedAt(ch, a), Watch: watchID + "." + strconv.FormatInt(now.UnixNano(), 36), Active: now,
		State: stateOfLocked(ch, a.State), ch: ch}
	if p.Vars == nil {
		p.Vars = story.Vars{}
	}
	keptInto(ch, st, a.Story, p.Vars)
	if k := slices.IndexFunc(p.Reached, func(m mark) bool { return m.Passage == a.Mark }); a.Mark != "" && k >= 0 {
		m := p.Reached[k]
		p.Mark = &m
	}
	choice := p.Choices[n-1]
	m := s.mapFromLocked(st, p, choice.Target)
	if err := s.enterLocked(p, choice.Target, m); err != nil { // its map afresh, as a rewind's
		s.log.Printf("story %s can't go back to a past choice: %s", a.Story, errKind(err))
		if errChanged(err) { // an engine story's, saved by a build it no longer fits
			return gone
		}
		return "That story has a mistake in it."
	}
	keep(ch, st, p)
	if old := ch.Play; old != nil {
		p.Keys = old.Keys
		s.dropRunLocked(c.Chat, old.Run)
		s.markLocked(c.Chat, old, "■ Rewound")
		s.unwatchLocked(c.Chat, old)
	}
	ch.Run++
	p.Run = ch.Run
	ch.Map = m
	ch.Play, ch.Back, ch.Reached, ch.EndPost, ch.EndText, ch.EndButtons = p, nil, nil, "", "", nil
	ch.After = nil // playing again: no more posts after the last ending, as in the app
	// The question pressed shows the choice now made.
	if a.Post != "" && len(a.Choices) <= maxChoiceButtons {
		a.Chose = n
		s.queue(addon.Op{Op: "buttons", Chat: c.Chat, Post: a.Post, Text: a.postText(), Buttons: choiceButtons(a.Run, a.Step, a.Choices, n)})
	}
	// "Back to here", as a reply to the question, so the chat app can jump
	// to it. A question signalbot no longer remembers gets an ordinary
	// post, which the choice in it still explains.
	back := "⏪ _Back to here:_ " + chosenLabel(a.Choices, n)
	s.queue(addon.Op{Op: "post", Chat: c.Chat, Text: back, ReplyTo: a.Post})
	s.dueFirst(p, s.fastLocked(c.Chat, p), now, "")
	s.armLocked(c.Chat, p)
	s.log.Printf("story %s went back to a past choice", a.Story)
	return ""
}
