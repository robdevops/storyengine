package story

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

// TestTypingWaits: a <<typing>> gives the line after it its own wait,
// idle then typing, a zero span left out; lines without one have none.
func TestTypingWaits(t *testing.T) {
	s := parse(t, ":: Start\n<<typing 1.5s>>Hi, Bob.\nHow are you?\n<<typing 2s after 3.5s>>\nAlice waves.\n<<typing 0s after 2s>>Bob waves back.\n<<typing 0s>>Bye.\n<<typing 1s>>\n")
	r := render(t, s, "Start", Vars{})
	want := [][]Span{
		{{D: 1500 * time.Millisecond, Typing: true}},
		nil,
		{{D: 3500 * time.Millisecond}, {D: 2 * time.Second, Typing: true}},
		{{D: 2 * time.Second}},
		{},
	}
	if len(r.Lines) != 5 || !reflect.DeepEqual(r.Waits, want) {
		t.Fatalf("lines %q, waits %v", r.Lines, r.Waits)
	}
	if r.Waits[4] == nil {
		t.Error("<<typing 0s>> is no wait of its own")
	}
	if got := render(t, parse(t, ":: Start\nHi, Bob.\n"), "Start", Vars{}); got.Waits != nil {
		t.Errorf("waits with no <<typing>>: %v", got.Waits)
	}
}

// TestTypingReplacesBeat: a line's <<typing>> takes the place of its
// <<beat>>; the next line's beat is its own.
func TestTypingReplacesBeat(t *testing.T) {
	r := render(t, parse(t, ":: Start\n<<beat 6s>>\n<<typing 1s>>Hi, Bob.\n<<beat 4s>>\nBye.\n"), "Start", Vars{})
	if len(r.Beats) != 2 || r.Beats[0] != 0 || r.Beats[1] != 4*time.Second {
		t.Errorf("beats %v", r.Beats)
	}
	if len(r.Waits) != 2 || r.Waits[1] != nil {
		t.Errorf("waits %v", r.Waits)
	}
}

// TestTypingBranches: one in a branch not taken, or in <<silently>>,
// does nothing; one in the branch taken counts.
func TestTypingBranches(t *testing.T) {
	s := parse(t, ":: Start\n<<if $met>><<typing 2s>>Hi again, Bob.<<else>><<typing 4s>>Hi, Bob.<<endif>>\n<<silently>><<typing 9s>><<endsilently>>Bye.\n")
	for _, met := range []bool{true, false} {
		r := render(t, s, "Start", Vars{"met": map[bool]float64{true: 1, false: 0}[met]})
		d := 4 * time.Second
		if met {
			d = 2 * time.Second
		}
		want := [][]Span{{{D: d, Typing: true}}, nil}
		if len(r.Lines) != 2 || !reflect.DeepEqual(r.Waits, want) {
			t.Errorf("met %v: lines %q, waits %v", met, r.Lines, r.Waits)
		}
	}
}

// TestTypingPadded: Waits has one entry for each line, the delay's own
// busy line and an ending's lines too.
func TestTypingPadded(t *testing.T) {
	s := parse(t, ":: StoryEndings\nEnd\n\n:: Start\n<<typing 1s>>Hi, Bob.\nBye.\n[[delay 2m^Alice is busy|End]]\n\n:: End\n<<typing 1s>>The end.\nAlice leaves.\n")
	r := render(t, s, "Start", Vars{})
	if len(r.Waits) != len(r.Lines) || len(r.Lines) != 3 || r.Waits[0] == nil || r.Waits[2] != nil || !r.OwnBusy {
		t.Errorf("delay: lines %q, waits %v", r.Lines, r.Waits)
	}
	r = render(t, s, "End", Vars{})
	if !r.End || len(r.Waits) != 2 || r.Waits[0] == nil {
		t.Errorf("ending: lines %q, waits %v", r.Lines, r.Waits)
	}
}

// TestTypingBadLengths: a <<typing>> that isn't 0s to an hour, perhaps
// with "after" and another, is left out, and check reports it.
func TestTypingBadLengths(t *testing.T) {
	for _, arg := range []string{"", "2h", "1s after 2h", "soon", "1s after", "after 2s", "-1s"} {
		s := parse(t, ":: Start\n<<typing "+arg+">>Hi, Bob.\n")
		if r := render(t, s, "Start", Vars{}); r.Waits != nil || len(r.Lines) != 1 {
			t.Errorf("%q: lines %q, waits %v", arg, r.Lines, r.Waits)
		}
		if got := strings.Join(Check(s), "\n"); !strings.Contains(got, "a <<typing>> that isn't") {
			t.Errorf("%q: not reported: %s", arg, got)
		}
	}
	for _, arg := range []string{"0s", "1h", "1.25s after 0.2s", "0.065s", "1m after 1h"} {
		s := parse(t, ":: Start\n<<typing "+arg+">>Hi, Bob.\n")
		if r := render(t, s, "Start", Vars{}); r.Waits == nil {
			t.Errorf("%q: no wait", arg)
		}
		if got := strings.Join(Check(s), "\n"); strings.Contains(got, "<<typing>>") {
			t.Errorf("%q: reported: %s", arg, got)
		}
	}
	if spans, _ := typingOf("0.065s"); len(spans) != 1 || spans[0].D != 65*time.Millisecond {
		t.Errorf("0.065s: %v", spans)
	}
}

// TestTypingPicture: a picture line with no text, left out, gives its
// wait to the line after it.
func TestTypingPicture(t *testing.T) {
	s := parse(t, ":: Start\n<<typing 2s>>showpic\nHi, Bob.\n")
	s.Picture = &Picture{Marker: "showpic"}
	r := render(t, s, "Start", Vars{})
	if len(r.Lines) != 1 || !reflect.DeepEqual(r.Waits, [][]Span{{{D: 2 * time.Second, Typing: true}}}) {
		t.Errorf("lines %q, waits %v", r.Lines, r.Waits)
	}
}

// TestTypingPictureDecision: a <<typing>> before a picture decision is
// kept, through a restart, for the line after it.
func TestTypingPictureDecision(t *testing.T) {
	s := parse(t, ":: Start\n<<offerimg a.png>>A picture.\n<<typing 3s>><<picturedecision _got>>Thanks, Bob.\n")
	s.Picture = &Picture{Open: func(string) ([]byte, error) { return nil, nil }}
	first, err := s.RenderInteractive(s.Passages["Start"], Vars{}, Visits{}, "")
	if err != nil || first.Decision == nil {
		t.Fatalf("no decision: %v", err)
	}
	b, err := json.Marshal(first.Decision)
	if err != nil {
		t.Fatal(err)
	}
	var saved PictureDecision
	if err := json.Unmarshal(b, &saved); err != nil {
		t.Fatal(err)
	}
	got, err := s.ResumePicture(s.Passages["Start"], Vars{}, Visits{}, "", &saved, true)
	if err != nil || len(got.Lines) != 1 || !reflect.DeepEqual(got.Waits, [][]Span{{{D: 3 * time.Second, Typing: true}}}) {
		t.Errorf("lines %q, waits %v, %v", got.Lines, got.Waits, err)
	}
}
