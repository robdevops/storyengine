package story

import (
	"slices"
	"strings"
	"testing"
)

// extrasStory is a story whose StoryExtras names a bonus story that
// starts at a passage no path from Start reaches, with a line to offer
// it, and lists a passage that isn't there and a special one, both left
// out.
const extrasStory = `:: Start
Alice is home.
[[Bye]]

:: Bye
Bye, Bob.

:: StoryExtras
[[Bob's Night^Bob has a story of his own.|Night]]
[[Nowhere|Missing]]
[[Checkpoints|StoryCheckpoints]]
[[Again|Night]]

:: StoryCheckpoints
[[Later that night|Night two]]

:: Night
Bob is out late.
<<choice [[Walk on|Night two]]>> | <<choice [[Go home|Home]]>>

:: Night two
Bob sees Alice's light.

:: Home
Bob is home.
`

// TestExtras: StoryExtras's links name extra stories, each its own story
// from its passage, with the checkpoints it can reach; their passages
// aren't reported as unreachable, nor counted as the story's endings.
func TestExtras(t *testing.T) {
	s := parse(t, extrasStory)
	want := []ExtraStory{{Link{Text: "Bob's Night", Target: "Night", Reply: "Bob has a story of his own."}, 1}}
	if !slices.Equal(s.Extras, want) {
		t.Fatalf("extras %+v", s.Extras)
	}
	if got := s.Endings(); !slices.Equal(got, []string{"Bye"}) {
		t.Errorf("the story's endings %q", got)
	}
	x := s.Extra(0)
	if x.Title != "Bob's Night" || x.Start != "Night" || x.Extras != nil || s.Start != "Start" || s.Title != "test" {
		t.Fatalf("the extra %q from %q, extras %v; the story %q from %q", x.Title, x.Start, x.Extras, s.Title, s.Start)
	}
	if !slices.Equal(x.Checkpoints, []Link{{Text: "Start of Story", Target: "Night"}, {Text: "Later that night", Target: "Night two"}}) {
		t.Errorf("the extra's checkpoints %+v", x.Checkpoints)
	}
	if got := x.Endings(); !slices.Equal(got, []string{"Night two", "Home"}) {
		t.Errorf("the extra's endings %q", got)
	}
	for _, p := range Check(s) {
		if strings.Contains(p, "no path") {
			t.Errorf("reported: %s", p)
		}
	}
	if got := Check(s); len(got) != 3 || !strings.Contains(got[0], `a link to "Missing", which isn't a passage`) ||
		!strings.Contains(got[1], `"StoryCheckpoints", a special passage: no extra story`) || !strings.Contains(got[2], `a second link to "Night"`) {
		t.Errorf("check %q", got)
	}
	// A link with no title, or with its story's own, is reported as
	// such, not as a choice.
	s = parse(t, ":: Start\nHi.\n\n:: Home\nBob is home.\n\n:: StoryExtras\n[[|Home]]\n[[test|Home]]\n")
	if got := Check(s); len(got) != 2 || !strings.Contains(got[0], "a link with no title: no extra story") ||
		!strings.Contains(got[1], `the extra story "test" has its story's title`) {
		t.Errorf("check %q", got)
	}
	if len(s.Extras) != 1 || s.Extras[0].Place != 2 {
		t.Errorf("extras %+v", s.Extras)
	}
	// Without StoryExtras, its passages are unreachable.
	before, after, _ := strings.Cut(extrasStory, ":: StoryExtras")
	_, after, _ = strings.Cut(after, "\n\n")
	s = parse(t, before+after)
	if got := strings.Join(Check(s), "\n"); !strings.Contains(got, `"Night": no path from Start reaches it`) {
		t.Errorf("without extras %q", got)
	}
}
