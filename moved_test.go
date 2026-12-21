package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// TestMovedSavesTie: when two games' files had the same id, the saves
// go to the one whose "formerly:" names it, if both have every passage
// they name, even though it could take them anyway; and a play at a
// passage both have goes to the one with the choices it offers.
func TestMovedSavesTie(t *testing.T) {
	// played: a save under story_en, an ending found and a play at Gate,
	// with Story_en.txt in the stories folder itself.
	played := func(t *testing.T) *rig {
		r := newRig(t, nil)
		stories := filepath.Join(r.dir, "stories")
		writeFiles(t, stories, map[string]string{"Story_en.txt": gameStory("The Orchard", "Hello from the orchard, Alice here.")})
		r.restart(nil)
		r.story("story_en", aliceDM, alice, false)
		r.clock.advance(time.Minute)
		r.pick("2", aliceDM, alice)
		r.clock.advance(time.Minute)
		r.story("story_en", aliceDM, alice, false)
		r.clock.advance(time.Minute)
		r.pick("1", aliceDM, alice) // at the gate
		r.clock.advance(time.Minute)
		r.posts()
		os.Remove(filepath.Join(stories, "Story_en.txt"))
		return r
	}

	// Both games have the same passages: the orchard's formerly: decides.
	r := played(t)
	stories := filepath.Join(r.dir, "stories")
	writeFiles(t, filepath.Join(stories, "orchard"), map[string]string{
		"Story_en.txt": gameStory("The Orchard", "Hello from the orchard, Alice here.") + "\n:: StorySettings\nformerly: story_en\n",
	})
	writeFiles(t, filepath.Join(stories, "harbour"), map[string]string{"Story_en.txt": gameStory("The Harbour", "Hello from the harbour, Bob here.")})
	r.restart(nil)
	c := r.chatState(aliceDM)
	if c.Play == nil || c.Play.Story != "orchard_en" || c.Play.Passage != "Gate" || !slices.Equal(c.Found["orchard_en"], []string{"Bye"}) || c.Found["story_en"] != nil {
		t.Fatalf("named: %+v\n%s", c, r.logs)
	}

	// A play just started, at Start, which both have: the choices it
	// offers are the orchard's.
	r = newRig(t, nil)
	stories = filepath.Join(r.dir, "stories")
	writeFiles(t, stories, map[string]string{"Story_en.txt": gameStory("The Orchard", "Hello from the orchard, Alice here.")})
	r.restart(nil)
	r.story("story_en", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	r.posts()
	if p := r.chatState(aliceDM).Play; p == nil || p.Passage != "Start" || !p.Open {
		t.Fatalf("before: %+v", p)
	}
	os.Remove(filepath.Join(stories, "Story_en.txt"))
	writeFiles(t, filepath.Join(stories, "orchard"), map[string]string{"Story_en.txt": gameStory("The Orchard", "Hello from the orchard, Alice here.")})
	writeFiles(t, filepath.Join(stories, "harbour"), map[string]string{"Story_en.txt": ":: StoryTitle\nThe Harbour\n\n:: Start\nBob waves.\n<<choice [[Wave back|Pier]]>>\n\n:: Pier\nBye from Bob.\n"})
	r.restart(nil)
	if p := r.chatState(aliceDM).Play; p == nil || p.Story != "orchard_en" || p.Passage != "Start" {
		t.Fatalf("at the start: %+v\n%s", p, r.logs)
	}
}

// TestFormerlyExtras: a story's extra stories' saves move with it to the
// story whose "formerly:" names its old id, and count as named there.
func TestFormerlyExtras(t *testing.T) {
	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	writeStory(t, stories, "old", porchCopy())
	r.restart(nil)
	r.story("old.extra1", aliceDM, alice, false)
	r.clock.advance(time.Minute)
	r.posts()
	if p := r.chatState(aliceDM).Play; p == nil || p.Story != "old.extra1" {
		t.Fatalf("before: %+v\n%s", p, r.logs)
	}

	os.Remove(filepath.Join(stories, "old.twee"))
	writeStory(t, stories, "new", porchCopy()+"\n:: StorySettings\nformerly: old\n")
	r.restart(nil)
	if p := r.chatState(aliceDM).Play; p == nil || p.Story != "new.extra1" {
		t.Errorf("after: %+v\n%s", p, r.logs)
	}
	if !r.s.named[[2]string{"old.extra1", "new.extra1"}] {
		t.Errorf("old.extra1 is not named for new.extra1: %v", r.s.named)
	}
}
