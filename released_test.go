package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

// walkStory is a short story titled title, with settings, and a passage,
// Night, nothing leads to, for an extra story to start at.
func walkStory(title, settings string) string {
	return ":: StoryTitle\n" + title + "\n\n:: Start\nAlice waves.\n[[Bye]]\n\n:: Bye\nBob waves back.\n\n" +
		":: Night\nBob is out late.\n\n:: StorySettings\n" + settings + "\n"
}

// writeReleased writes stories with release dates in dir: The Porch, a
// game in English and German whose add-ons date it and name an extra
// story, Bob's Night; Bob's Zoo, whose languages' dates differ, with
// an extra story in both, Bob's Nap, and one in its later only, Alice's
// Bye, so dated after Alice's Ark, but listed with its story; Alice's
// Ark, dated by its month's name; Midway, whose date isn't one; and the
// rig's Test Run, with none.
func writeReleased(t *testing.T, dir string) {
	t.Helper()
	writeFiles(t, filepath.Join(dir, "porch"), map[string]string{
		"Story_en.txt":      walkStory("The Porch", "choices: joined"),
		"Story_de.txt":      walkStory("The Porch", "choices: joined"),
		"Story_en.add.twee": ":: StoryExtras\n[[Bob's Night|Night]]\n\n:: StorySettings\nchoices: joined\nreleased: 2019\n",
		"Story_de.add.twee": ":: StoryExtras\n[[Bob's Night|Night]]\n\n:: StorySettings\nchoices: joined\nreleased: 2019\n",
	})
	writeFiles(t, filepath.Join(dir, "zoo"), map[string]string{
		"Story_en.txt":      walkStory("Bob's Zoo", "released: 2021-03-04"),
		"Story_de.txt":      walkStory("Bob's Zoo", "released: 2020-01-02"),
		"Story_en.add.twee": ":: StoryExtras\n[[Bob's Nap|Night]]\n[[Alice's Bye|Bye]]\n",
		"Story_de.add.twee": ":: StoryExtras\n[[Bob's Nap|Night]]\n",
	})
	writeStory(t, dir, "ark", walkStory("Alice's Ark", "released: May 5, 2020"))
	writeStory(t, dir, "mid", walkStory("Midway", "released: next spring"))
}

// TestListByRelease: the story list, as text and as buttons, is in order
// of release, oldest first, the stories with no date, or one that isn't
// a date, after, by id; a story's languages are dated by the earliest,
// and the log says their dates differ, once, not again for its extra
// stories; an extra story stays just after its story, even one dated
// later. check says what is wrong with a date.
func TestListByRelease(t *testing.T) {
	r := newRig(t, nil)
	stories := filepath.Join(r.dir, "stories")
	writeReleased(t, stories)
	r.restart(nil)
	want := "\nThe Porch (de, en)\nBob's Night (de, en)\nBob's Zoo (de, en)\nBob's Nap (de, en)\nAlice's Bye (en)\nAlice's Ark\nMidway\nTest Run\n"
	if got := words(r.story("list", aliceDM, alice, false)); !strings.Contains(got, want) {
		t.Fatalf("the list %q", got)
	}
	var labels []string
	for _, row := range r.listPost(aliceDM, alice).Buttons {
		for _, b := range row {
			if !strings.HasPrefix(b.Data, flagPress) {
				labels = append(labels, b.Label)
			}
		}
	}
	if got := strings.Join(labels, "|"); got != "The Porch|Bob's Night|Bob's Zoo|Bob's Nap|Alice's Bye|Alice's Ark|Midway|Test Run" {
		t.Fatalf("the buttons %q", got)
	}
	if logs := r.logs.String(); !strings.Contains(logs, "story zoo_de: its languages' release dates differ (2020-01-02, 2021-03-04): listed by the earliest") ||
		strings.Contains(logs, "porch_de: its languages") || strings.Contains(logs, "zoo.extra") {
		t.Fatalf("the log %s", logs)
	}

	var out bytes.Buffer
	if code := checkFiles([]string{filepath.Join(stories, "mid.twee")}, &out); code != 1 || !strings.Contains(out.String(), `released: "next spring" isn't a date`) {
		t.Errorf("check mid: %d %s", code, out.String())
	}
	out.Reset()
	if checkFiles([]string{filepath.Join(stories, "zoo")}, &out); !strings.Contains(out.String(), "zoo: its languages' release dates differ (2020-01-02, 2021-03-04): it is listed by the earliest") {
		t.Errorf("check zoo: %s", out.String())
	}
	out.Reset()
	if checkFiles([]string{filepath.Join(stories, "porch")}, &out); strings.Contains(out.String(), "release dates differ") {
		t.Errorf("check porch: %s", out.String())
	}
}
