package main

import (
	"maps"
	"slices"

	"github.com/robdevops/storyengine/story"
)

// moveSavesLocked moves the saves of a story whose id changed: every
// saved id that no story has now, but that s.formerly gives stories for,
// is changed to that story's id. Those are a folder's Twee file's, by the
// id it would have had in the stories folder itself (moved from there
// into a folder, FILE_XX is now FOLDER_XX); a language's, by the id of
// the file in no language that is an older copy of it (dropOlderCopy);
// and a story's, by each id its StorySettings' "formerly:" names. When
// several stories could take them, as when two games each have a
// StoryData_XX file, it is the one whose story has every passage the
// saves are at, if only one does; else, of those, the one whose
// "formerly:" names the id, if only one does; else the one that also
// has every passage the saves visited or offer as a choice, if only one
// does; else the saves are left as they are. s.mu is held.
func (s *server) moveSavesLocked() {
	used := map[string]map[string]bool{} // the passages saved, by story id
	seen := map[string]map[string]bool{} // the passages visited or offered, by story id
	add := func(in map[string]map[string]bool, id, passage string) {
		if s.stories[id] != nil || len(s.formerly[id]) == 0 {
			return
		}
		if in[id] == nil {
			in[id] = map[string]bool{}
		}
		if passage != "" {
			in[id][passage] = true
		}
	}
	note := func(id, passage string) { add(used, id, passage) }
	hint := func(id string, visits story.Visits, choices []story.Link) {
		for p := range visits {
			add(seen, id, p)
		}
		for _, l := range choices {
			add(seen, id, l.Target)
		}
	}
	marks := func(ms []mark) {
		for _, m := range ms {
			note(m.Story, m.Passage)
			hint(m.Story, m.Visits, nil)
		}
	}
	for _, c := range s.chats {
		for _, p := range c.plays() {
			note(p.Story, p.Passage)
			note(p.Story, p.Next)
			hint(p.Story, p.Visits, p.Choices)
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
		for id := range c.Kept {
			note(id, "")
		}
		if c.Back != nil {
			marks([]mark{*c.Back})
		}
		marks(c.Reached)
		for _, a := range c.Asked {
			note(a.Story, a.Passage)
			hint(a.Story, a.Visits, a.Choices)
			marks(a.Reached)
		}
		for _, ms := range c.Marks {
			marks(ms)
		}
	}
	to := map[string]string{}
	has := func(id string, passages map[string]bool) bool {
		st := s.stories[id]
		for p := range passages {
			if !st.Has(p) {
				return false
			}
		}
		return true
	}
	// narrow is those of ids for which keep is true, if more than one
	// is given and keep is true for any; else ids.
	narrow := func(ids []string, keep func(id string) bool) []string {
		if len(ids) < 2 {
			return ids
		}
		if out := slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return !keep(id) }); len(out) > 0 {
			return out
		}
		return ids
	}
	for _, old := range slices.Sorted(maps.Keys(used)) {
		var fits []string // each once: an id "formerly:" names may be given another way too
		for _, id := range s.formerly[old] {
			if s.stories[id] != nil && !slices.Contains(fits, id) && has(id, used[old]) {
				fits = append(fits, id)
			}
		}
		fits = narrow(fits, func(id string) bool { return s.named[[2]string{old, id}] })
		fits = narrow(fits, func(id string) bool { return has(id, seen[old]) })
		if len(fits) == 1 {
			to[old] = fits[0]
			s.log.Printf("story %s: saves moved from %s, an id it had before", fits[0], old)
		} else {
			s.log.Printf("story id %s: saved, but %d stories could have had it before; saves left as they are", old, len(fits))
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
		for _, p := range c.plays() {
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
			if k, ok := c.Kept[old]; ok { // the new id's own, if any, win
				delete(c.Kept, old)
				if c.Kept[n] == nil {
					c.Kept[n] = story.Vars{}
				}
				for name, x := range k {
					if _, here := c.Kept[n][name]; !here {
						c.Kept[n][name] = x
					}
				}
			}
		}
		if c.Back != nil {
			move(&c.Back.Story)
		}
		if c.After != nil {
			move(&c.After.Story)
		}
		moveMarks(c.Reached)
		for i := range c.Asked {
			move(&c.Asked[i].Story)
			moveMarks(c.Asked[i].Reached)
		}
		for _, ms := range c.Marks {
			moveMarks(ms)
		}
	}
}
