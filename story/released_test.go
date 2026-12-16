package story

import (
	"strings"
	"testing"
	"time"
)

// TestReleased: StorySettings' "released:" takes a date in ISO form, with
// the month's name before or after the day, or a year and month or a
// year alone; one it can't read, or the zero time, leaves the story
// undated, and Check reports it, unless it is empty. An extra story has its story's date.
func TestReleased(t *testing.T) {
	for v, want := range map[string]string{
		"2019-03-07":      "2019-03-07",
		"7 March 2019":    "2019-03-07",
		"7 mar 2019":      "2019-03-07",
		"March 7, 2019":   "2019-03-07",
		"  March  7 2019": "2019-03-07",
		"Mar 7, 2019":     "2019-03-07",
		"0001-01-01":      "",
		"0000":            "",
		"2019-03":         "2019-03-01",
		"March 2019":      "2019-03-01",
		"2019":            "2019-01-01",
		"next spring":     "",
		"2019-13-01":      "",
		"07/03/2019":      "",
		"":                "",
	} {
		src := ":: Start\nAlice waves.\n[[Bob]]\n\n:: Bob\nBob waves back.\n\n:: StorySettings\nchoices: joined\nreleased: " + v + "\n\n" +
			":: StoryExtras\n[[Bob's Day|Bob]]\n"
		s, err := Parse(strings.NewReader(src), "walk")
		if err != nil {
			t.Fatal(err)
		}
		got := ""
		if !s.Released.IsZero() {
			got = s.Released.Format(time.DateOnly)
		}
		problem := strings.Join(Check(s), "\n")
		if got != want || !s.Joined || (want == "" && v != "") != strings.Contains(problem, "released: "+`"`) {
			t.Errorf("released: %q: %q, joined %v, check %q", v, got, s.Joined, problem)
		}
		if x := s.Extra(0); !x.Released.Equal(s.Released) {
			t.Errorf("released: %q: the extra story's %v", v, x.Released)
		}
	}
}

// TestCategory: StorySettings' "category:" is the heading as written, its
// spaces made single, the last one kept; an extra story has its story's.
func TestCategory(t *testing.T) {
	src := ":: Start\nAlice waves.\n[[Bob]]\n\n:: Bob\nBob waves back.\n\n:: StorySettings\ncategory: Old\nCategory :  Garden   Tales \n\n" +
		":: StoryExtras\n[[Bob's Day|Bob]]\n"
	s, err := Parse(strings.NewReader(src), "walk")
	if err != nil {
		t.Fatal(err)
	}
	if s.Category != "Garden Tales" || s.Extra(0).Category != "Garden Tales" {
		t.Errorf("category %q, the extra story's %q", s.Category, s.Extra(0).Category)
	}
}
