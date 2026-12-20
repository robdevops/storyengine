package main

import (
	"maps"
	"slices"
	"strings"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/story"
)

// speechKey keeps the route that was shown, so the same key works after
// a restart. Route is empty for a reply authored directly on the menu.
type speechKey struct {
	Text    string
	Root    int
	Route   []string `json:",omitempty"`
	Skip    int      `json:",omitempty"`
	Partial bool     `json:",omitempty"`
}

func (s *server) speechOptions(p *play) []speechKey {
	if !s.cfg.Keyboard || !p.Keyboard || p.PictureOffer != nil || p.Input != nil ||
		p.Outgoing != "" || !s.hasOutgoingMenu(p) {
		return nil
	}
	st := s.stories[p.Story]
	budget := 64
	var keys []speechKey
	unresolved := 0
	for i, choice := range p.Choices {
		options := p.walkSpeech(st, choice, p.Passage, p.Previous, p.Vars, p.Visits, nil, &budget)
		if len(options) == 0 || options[0].Partial {
			unresolved++
			if !p.Buttons || unresolved > maxChoiceButtons {
				return nil
			}
		}
		for _, option := range options {
			if len(keys) == maxKeys || slices.ContainsFunc(keys, func(k speechKey) bool { return k.Text == option.Text }) {
				return nil
			}
			option.Root = i + 1
			keys = append(keys, option)
		}
	}
	return keys
}

func (p *play) walkSpeech(st *story.Story, choice story.Link, from, prev string, vars story.Vars, visits story.Visits, route []string, budget *int) []speechKey {
	if choice.Reply != "" {
		key := strings.TrimSpace(choice.KeyboardReply)
		skip := choice.KeyboardLines
		if !p.validReplyKey(key) {
			key, skip = strings.TrimSpace(choice.Reply), 0
		}
		if !p.validReplyKey(key) {
			return nil
		}
		if len(route) != 0 {
			route = append(slices.Clone(route), choice.Target)
		}
		return []speechKey{{Text: key, Route: route, Skip: skip}}
	}
	if st == nil || st.IFPath != "" || st.Map != nil || *budget == 0 || len(route) >= 12 || slices.Contains(route, choice.Target) {
		return nil
	}
	pass := st.Passages[choice.Target]
	if pass == nil {
		return nil
	}
	if _, checkpoint := st.Checkpoint(choice.Target); checkpoint {
		return nil
	}
	*budget = *budget - 1
	vars, visits = maps.Clone(vars), maps.Clone(visits)
	if vars == nil {
		vars = story.Vars{}
	}
	if visits == nil {
		visits = story.Visits{}
	}
	visits[choice.Target]++
	if !st.Continues(from, choice.Target) {
		prev = st.Origin(from)
	}
	r, ok := st.PreviewInteractive(pass, vars, visits, prev)
	if !ok || r.Decision != nil || len(r.PictureOffers) != 0 || len(r.PictureRequests) != 0 {
		return nil
	}
	route = append(slices.Clone(route), choice.Target)
	if len(r.Lines) != 0 {
		key := strings.TrimSpace(r.Lines[0])
		if !r.Player[0] || r.Pictures[0] != "" || len(r.Beats) > 0 && r.Beats[0] > 0 || !p.validReplyKey(key) {
			return nil
		}
		return []speechKey{{Text: key, Route: route, Skip: 1}}
	}
	if r.Input != nil || r.Delay > 0 || r.End {
		return nil
	}
	if r.Next != "" {
		return p.walkSpeech(st, story.Link{Target: r.Next}, choice.Target, prev, vars, visits, route, budget)
	}
	var keys []speechKey
	partial := false
	for _, nested := range r.Choices {
		options := p.walkSpeech(st, nested, choice.Target, prev, vars, visits, route, budget)
		partial = partial || len(options) == 0 || options[0].Partial
		keys = append(keys, options...)
	}
	if partial {
		for i := range keys {
			keys[i].Partial = true
		}
	}
	return keys
}

func (p *play) menuButtons(chosen int) [][]addon.Button {
	if len(p.SpeechKeys) == 0 {
		return choiceButtons(p.Run, p.Step, p.Choices, chosen)
	}
	labels := choiceLabels(p.Choices)
	var rows [][]addon.Button
	for i, label := range labels {
		n := i + 1
		if slices.ContainsFunc(p.SpeechKeys, func(k speechKey) bool { return k.Root == n && !k.Partial }) {
			continue
		}
		button := addon.Button{Label: label, Data: choiceData(p.Run, p.Step, n)}
		if n == chosen {
			button.Label, button.Highlight = chosenLabel(p.Choices, n), true
		}
		rows = append(rows, []addon.Button{button})
	}
	if len(rows) > maxChoiceButtons {
		return nil
	}
	if len(rows) > 5 {
		packRows(&rows)
	}
	return rows
}

func (s *server) takeSpeechKeyLocked(c *addon.Context, ch *chat, p *play, key speechKey) {
	if len(key.Route) == 0 {
		s.typedLocked(c, p.Step, key.Root, key.Skip > 0)
		return
	}
	s.chosenLocked(c.Chat, p, key.Root)
	p.Said = append(p.Said, key.Text)[max(len(p.Said)+1-maxSaid, 0):]
	for _, target := range key.Route {
		if err := s.enterLocked(p, target, ch.mapOfChat(p.Story)); err != nil {
			s.log.Printf("story %s stopped: %s", p.Story, errKind(err))
			ch.Play = nil
			s.unwatchLocked(c.Chat, p)
			return
		}
	}
	p.Lines = p.Lines[min(key.Skip, len(p.Lines)):]
	keep(ch, s.stories[p.Story], p)
	s.dueFirst(p, s.fastLocked(c.Chat, p), s.clock.Now(), "")
	s.armLocked(c.Chat, p)
}
