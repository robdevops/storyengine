package story

import (
	"slices"
	"testing"
)

// TestKept: StorySettings' "kept:" names variables, with or without
// their $, a comma or space between two, each once, in order.
func TestKept(t *testing.T) {
	s := parse(t, ":: StorySettings\nKept: $count, seen_gate $count  $won\n\n:: Start\nHi.\n")
	if !slices.Equal(s.Kept, []string{"count", "seen_gate", "won"}) {
		t.Errorf("kept %q", s.Kept)
	}
	if s = parse(t, ":: Start\nHi.\n"); s.Kept != nil {
		t.Errorf("none: %q", s.Kept)
	}
}
