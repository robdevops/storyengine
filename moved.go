package main

import (
	"maps"
	"slices"
)

// moveSavesLocked moves the saves of a story whose file was moved from
// the stories folder into a folder of its own, so its id changed (from
// FILE_XX to FOLDER_XX): every saved id that no story has now, but a
// folder's Twee file would have had in the stories folder itself, is
// changed to that file's id. When files of several folders would have
// had it, as when two games each have a StoryData_XX file, it is the one
// whose story has every passage the saves name, if only one does; else
// the saves are left as they are. s.mu is held.
func (s *server) moveSavesLocked() {
	used := map[string]map[string]bool{} // the passages saved, by story id
	note := func(id, passage string) {
		if s.stories[id] != nil || len(s.formerly[id]) == 0 {
			return
		}
		if used[id] == nil {
			used[id] = map[string]bool{}
		}
		if passage != "" {
			used[id][passage] = true
		}
	}
	marks := func(ms []mark) {
		for _, m := range ms {
			note(m.Story, m.Passage)
		}
	}
	for _, c := range s.chats {
		if p := c.Play; p != nil {
			note(p.Story, p.Passage)
			note(p.Story, p.Next)
			if p.Mark != nil {
				marks([]mark{*p.Mark})
			}
			marks(p.Reached)
		}
		for id, ends := range c.Found {
			note(id, "")
			for _, e := range ends {
				note(id, e)
			}
		}
		if c.Back != nil {
			marks([]mark{*c.Back})
		}
		marks(c.Reached)
		for _, a := range c.Asked {
			note(a.Story, a.Passage)
			marks(a.Reached)
		}
	}
	to := map[string]string{}
	for _, old := range slices.Sorted(maps.Keys(used)) {
		var fits []string
		for _, id := range s.formerly[old] {
			st := s.stories[id]
			fit := st != nil
			for p := range used[old] {
				fit = fit && st.Passages[p] != nil
			}
			if fit {
				fits = append(fits, id)
			}
		}
		if len(fits) == 1 {
			to[old] = fits[0]
			s.log.Printf("story %s: saves moved from %s, its id before it was in a folder", fits[0], old)
		} else {
			s.log.Printf("story id %s: saved, but %d stories in folders had it before; saves left as they are", old, len(fits))
		}
	}
	if len(to) == 0 {
		return
	}
	move := func(id *string) {
		if n, ok := to[*id]; ok {
			*id = n
		}
	}
	moveMarks := func(ms []mark) {
		for i := range ms {
			move(&ms[i].Story)
		}
	}
	for _, c := range s.chats {
		if p := c.Play; p != nil {
			move(&p.Story)
			if p.Mark != nil {
				move(&p.Mark.Story)
			}
			moveMarks(p.Reached)
		}
		for old, n := range to {
			if ends, ok := c.Found[old]; ok {
				delete(c.Found, old)
				for _, e := range ends {
					if !slices.Contains(c.Found[n], e) {
						c.Found[n] = append(c.Found[n], e)
					}
				}
			}
		}
		if c.Back != nil {
			move(&c.Back.Story)
		}
		moveMarks(c.Reached)
		for i := range c.Asked {
			move(&c.Asked[i].Story)
			moveMarks(c.Asked[i].Reached)
		}
	}
}
