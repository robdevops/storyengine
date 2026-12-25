package nodechat

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"

	"github.com/robdevops/storyengine/story"
)

// Run plays once with random choices, as Step does, its state never
// encoded.
func (e *Engine) Run(rng *rand.Rand, limit int, kept story.Vars) story.RunResult {
	res := story.RunResult{Kept: story.Vars{}, Counts: map[string]int{}}
	s := &state{V: e.digest}
	target, vars := story.EngineStart, story.Vars{}
	for n := 0; ; n++ {
		if n == limit {
			res.Stuck = true
			return res
		}
		t, now, sites, err := e.step(s, target, vars)
		if err != nil {
			res.Err = err
			return res
		}
		if t.Mark != nil {
			res.Counts["episodes"]++
		}
		res.Offered = append(res.Offered, sites...)
		switch {
		case t.End && t.Place == story.EngineRanOut:
			res.Err = errors.New("the play ran out")
			return res
		case t.End:
			res.End = t.Place
			return res
		case t.Input != nil:
			res.Counts["inputs"]++
			target = t.Input.Target
		case len(t.Choices) > 0:
			res.Counts["choices"]++
			target = t.Choices[rng.IntN(len(t.Choices))].Target
		default:
			target = story.EngineGo
		}
		s, vars = now, story.Answered(t)
	}
}

// checkRuns and checkSteps bound the plays Check takes.
const (
	checkRuns  = 3
	checkSteps = 20_000
)

// Check is the story's problems: texts it lacks, media named that no
// package holds, and sample plays that stop before the end. Counts only.
func (e *Engine) Check(each bool) []string {
	var out []string
	texts, media := make([]int, len(e.eps)), make([]int, len(e.eps))
	for i := range e.eps {
		for j := range e.eps[i].Nodes {
			n := &e.eps[i].Nodes[j]
			if n.Kind == Chat || n.Kind == Reply {
				if _, ok := e.o.Text(n.Term); !ok {
					texts[i]++
				}
			}
			for _, ev := range n.Events {
				if ev.Kind == EventMedia || ev.Kind == EventStory {
					if _, ok := e.media[ev.Arg]; !ok {
						media[i]++
					}
				}
			}
		}
	}
	tell := func(l []int, what string) {
		sum := 0
		for i, n := range l {
			if sum += n; each && n > 0 {
				out = append(out, fmt.Sprintf("episode %d: %d %s", i+1, n, what))
			}
		}
		if sum > 0 && !each {
			out = append(out, fmt.Sprintf("%d %s", sum, what))
		}
	}
	tell(texts, "messages with no text")
	tell(media, "events of media that isn't there")
	bad := 0
	for seed := range uint64(checkRuns) {
		if r := e.Run(rand.New(rand.NewPCG(seed+1, 0)), checkSteps, nil); r.End == "" {
			bad++
		}
	}
	if bad > 0 {
		out = append(out, fmt.Sprintf("%d of %d sample plays stop before the end", bad, checkRuns))
	}
	return slices.Clip(out)
}

// Counts is how many nodes of each kind the graph has, and how many
// chats, group chats and callbacks of each class, for notes.
func (e *Engine) Counts() map[string]int {
	out := map[string]int{}
	for i := range e.eps {
		ep := &e.eps[i]
		for _, c := range ep.chats {
			switch {
			case c.hidden:
				out["chats of others"]++
			case c.group:
				out["group chats"]++
			default:
				out["chats"]++
			}
		}
		for j := range ep.Nodes {
			n := &ep.Nodes[j]
			out[n.Kind.String()]++
			if n.Kind != Callback {
				continue
			}
			switch z := ep.puzzle(n); {
			case z.media != "" && z.kind != asksDial:
				out["calls"]++
			case z.skip:
				out["puzzles skipped"]++
			case z.kind == asksHub, z.kind == asksView, z.kind == asksPick:
				out["puzzles as choices"]++
			case z.kind == asksDial, z.kind == asksAdd, z.kind == asksText:
				out["typed answers"]++
			}
		}
	}
	return out
}

// Terms tells each of the terms of the story's messages, answers and
// media.
func (e *Engine) Terms(each func(term string)) {
	tell := func(terms ...string) {
		for _, t := range terms {
			if t != "" {
				each(t)
			}
		}
	}
	for _, p := range e.g.People {
		tell(p.Name)
	}
	for i := range e.g.Media {
		m := &e.g.Media[i]
		tell(m.Head, m.Text)
		tell(m.Page...)
		for _, s := range e.fileOf(m).Said {
			tell(s.Name, s.Term)
		}
	}
	if e.g.Map != nil {
		for _, p := range e.g.Map.Places {
			tell(p.Name, p.Text)
		}
	}
	for _, ep := range e.eps {
		for _, n := range ep.Nodes {
			if n.Kind == Chat || n.Kind == Reply {
				tell(n.Term)
			}
			if n.Album != nil {
				tell(n.Album.Words...)
			}
			if n.Pick != nil {
				for _, t := range n.Pick.Things {
					tell(t.Term)
				}
			}
		}
		for _, t := range ep.Names {
			tell(t)
		}
	}
}
