package story

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"
)

// openNothing is a Sound's Open that is never called by Render.
func openNothing(string) ([]byte, error) { return nil, nil }

const audioSrc = `:: StorySpeakers
alice: Alice
bob: Bob

:: Start
Hi.
<alice><<audio "hi.mp3">></alice>
<alice><<audio tune.mp3>>Listen to this.</alice>
<<if $x is 1>><<audio rare.mp3>>Only with x.<<endif>>
<<silently>><<audio quiet.mp3>><<endsilently>>
<bob><<img wave.png>>Look.</bob>
<alice><<audio "hi.mp3">>Again.</alice>
Bye.
`

// TestAudioLines: <<audio NAME>> plays the package's clip NAME on its
// line, the rest of the line its caption, in its speaker's name; a line
// with only the clip is kept, its text empty and unnamed. A picture line
// beside it keeps its own place.
func TestAudioLines(t *testing.T) {
	s := parse(t, audioSrc)
	s.Sound = &Sound{Open: openNothing}
	s.Picture = &Picture{Open: openNothing}
	r := render(t, s, "Start", Vars{})
	want := []string{"Hi.", "", "**Alice:** Listen to this.", "**Bob:** Look.", "**Alice:** Again.", "Bye."}
	if !slices.Equal(r.Lines, want) {
		t.Fatalf("lines %q", r.Lines)
	}
	if wantAudio := map[int]string{1: "hi.mp3", 2: "tune.mp3", 4: "hi.mp3"}; !maps.Equal(r.Audio, wantAudio) {
		t.Errorf("audio %v, want %v", r.Audio, wantAudio)
	}
	if !maps.Equal(r.Pictures, map[int]string{3: "wave.png"}) {
		t.Errorf("pictures %v", r.Pictures)
	}
	if r = render(t, s, "Start", Vars{"x": 1.0}); r.Audio[3] != "rare.mp3" || r.Lines[3] != "Only with x." || r.Pictures[4] != "wave.png" {
		t.Errorf("with $x: lines %q, audio %v, pictures %v", r.Lines, r.Audio, r.Pictures)
	}
}

// TestAudioWithImg: <<img>> and <<audio>> together, on one line.
func TestAudioWithImg(t *testing.T) {
	s := parse(t, ":: Start\n<<img a.png>><<audio b.mp3>>Both.\n")
	s.Sound = &Sound{Open: openNothing}
	s.Picture = &Picture{Open: openNothing}
	r := render(t, s, "Start", Vars{})
	if !slices.Equal(r.Lines, []string{"Both."}) || r.Pictures[0] != "a.png" || r.Audio[0] != "b.mp3" {
		t.Errorf("lines %q, pictures %v, audio %v", r.Lines, r.Pictures, r.Audio)
	}
}

// TestAudioShifted: a marker's picture line with no text and none
// chosen is left out, and the clips after it move up with the lines.
func TestAudioShifted(t *testing.T) {
	s := parse(t, ":: Start\n<<audio a.mp3>>First.\nshowpic\n<<audio b.mp3>>\nLast.\n<<audio c.mp3>>Done.\n")
	s.Sound = &Sound{Open: openNothing}
	s.Picture = &Picture{Marker: "showpic", Open: openNothing}
	r := render(t, s, "Start", Vars{})
	if !slices.Equal(r.Lines, []string{"First.", "", "Last.", "Done."}) {
		t.Fatalf("lines %q", r.Lines)
	}
	if want := map[int]string{0: "a.mp3", 1: "b.mp3", 3: "c.mp3"}; !maps.Equal(r.Audio, want) {
		t.Errorf("audio %v, want %v", r.Audio, want)
	}
}

// TestAudioAtEnding: a passage StoryEndings lists keeps its clips.
func TestAudioAtEnding(t *testing.T) {
	s := parse(t, ":: StoryEndings\n[[Start]]\n\n:: Start\n<<audio bye.mp3>>Bye.\n[[Start]]\n")
	s.Sound = &Sound{Open: openNothing}
	r := render(t, s, "Start", Vars{})
	if !r.End || r.Audio[0] != "bye.mp3" {
		t.Errorf("end %v, audio %v", r.End, r.Audio)
	}
}

// TestAudioWithoutSound: with no Sound, or one that opens nothing, the
// macro is left out and its line is plain text; Check counts such lines.
func TestAudioWithoutSound(t *testing.T) {
	want := []string{"Hi.", "**Alice:** Listen to this.", "**Bob:** Look.", "**Alice:** Again.", "Bye."}
	for _, sound := range []*Sound{nil, {}} {
		s := parse(t, audioSrc)
		s.Sound = sound
		r := render(t, s, "Start", Vars{})
		if !slices.Equal(r.Lines, want) || r.Audio != nil {
			t.Errorf("sound %v: lines %q, audio %v", sound, r.Lines, r.Audio)
		}
		if n := s.MacroUses("audio"); n != 5 {
			t.Errorf("macro uses %d", n)
		}
		if got := strings.Join(Check(s), "\n"); !strings.Contains(got, "5 <<audio>> lines, with no sounds to play") {
			t.Errorf("check: %s", got)
		}
	}
	s := parse(t, audioSrc)
	s.Sound = &Sound{Open: openNothing}
	if got := strings.Join(Check(s), "\n"); strings.Contains(got, "<<audio>>") {
		t.Errorf("check with sounds: %s", got)
	}
	one := parse(t, ":: Start\n<<audio a.mp3>>Hi.\n")
	if got := strings.Join(Check(one), "\n"); !strings.Contains(got, "1 <<audio>> line, with") {
		t.Errorf("check one: %s", got)
	}
}

// TestAudioBadName: an <<audio>> naming no clip is left out and reported.
func TestAudioBadName(t *testing.T) {
	s := parse(t, ":: Start\n<<audio two words>>Hi.\n")
	s.Sound = &Sound{Open: openNothing}
	if r := render(t, s, "Start", Vars{}); r.Audio != nil || !slices.Equal(r.Lines, []string{"Hi."}) {
		t.Errorf("lines %q, audio %v", r.Lines, r.Audio)
	}
	if got := strings.Join(Check(s), "\n"); !strings.Contains(got, "an <<audio>> that names no clip") {
		t.Errorf("check: %s", got)
	}
	if got := s.Sounds(); got != nil {
		t.Errorf("sounds %q", got)
	}
}

// TestSounds: each clip named once, sorted, conditional and silent ones
// too, and no picture.
func TestSounds(t *testing.T) {
	s := parse(t, audioSrc)
	if got := s.Sounds(); !slices.Equal(got, []string{"hi.mp3", "quiet.mp3", "rare.mp3", "tune.mp3"}) {
		t.Errorf("sounds %q", got)
	}
	if got := s.Imgs(); !slices.Equal(got, []string{"wave.png"}) {
		t.Errorf("imgs %q", got)
	}
}

// TestBusySetting: StorySettings' "busy:" takes "every delay" and "own
// only", case and spaces aside; anything else is reported and sets
// neither.
func TestBusySetting(t *testing.T) {
	for v, want := range map[string]struct{ always, own, bad bool }{
		"every delay":  {always: true},
		"Every  Delay": {always: true},
		"own only":     {own: true},
		" OWN   only ": {own: true},
		"":             {},
		"sometimes":    {bad: true},
		"own":          {bad: true},
	} {
		s := parse(t, ":: StorySettings\nbusy: "+v+"\n\n:: Start\nHi.\n")
		if s.BusyAlways != want.always || s.BusyOwn != want.own || (s.BadBusy != "") != want.bad {
			t.Errorf("busy: %q: every delay %v, own only %v, bad %q", v, s.BusyAlways, s.BusyOwn, s.BadBusy)
		}
		reported := strings.Contains(strings.Join(Check(s), "\n"), "busy: ")
		if reported != want.bad {
			t.Errorf("busy: %q: reported %v", v, reported)
		}
	}
	// A later "busy:" line replaces an earlier one.
	s := parse(t, ":: StorySettings\nbusy: every delay\nbusy: own only\n\n:: Start\nHi.\n")
	if s.BusyAlways || !s.BusyOwn {
		t.Errorf("later line: every delay %v, own only %v", s.BusyAlways, s.BusyOwn)
	}
}

// TestSnapshotSound: a snapshot records that the story had a Sound, and
// keeps BusyOwn, through JSON; the Sound's Open itself is not written.
func TestSnapshotSound(t *testing.T) {
	s := parse(t, ":: StorySettings\nbusy: own only\n\n:: Start\n<<audio a.mp3>>Hi.\n")
	s.Sound = &Sound{Open: openNothing}
	b, err := json.Marshal(s.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	var x Snapshot
	if err := json.Unmarshal(b, &x); err != nil {
		t.Fatal(err)
	}
	got := x.Restore()
	if !x.Sound || !got.BusyOwn || got.BusyAlways || got.Sound != nil {
		t.Errorf("sound %v, own only %v, every delay %v, restored sound %v", x.Sound, got.BusyOwn, got.BusyAlways, got.Sound)
	}
	got.Sound = &Sound{Open: openNothing}
	if r := render(t, got, "Start", Vars{}); r.Audio[0] != "a.mp3" {
		t.Errorf("restored audio %v", r.Audio)
	}

	plain := parse(t, ":: Start\nHi.\n")
	b, err = json.Marshal(plain.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	x = Snapshot{}
	if err := json.Unmarshal(b, &x); err != nil {
		t.Fatal(err)
	}
	if x.Sound || x.Restore().BusyOwn {
		t.Errorf("no sound: sound %v, own only %v", x.Sound, x.Story.BusyOwn)
	}
}

// TestAudioOnMarkerLine: a clip on a marker's picture line plays there;
// with no picture chosen and no text the line is kept for its clip.
func TestAudioOnMarkerLine(t *testing.T) {
	s := parse(t, ":: Start\nA\n<<audio a.mp3>>showpic\nB\n<<audio b.mp3>>showpic Look.\n")
	s.Sound = &Sound{Open: openNothing}
	s.Picture = &Picture{Marker: "showpic", Open: openNothing}
	r := render(t, s, "Start", Vars{})
	if !slices.Equal(r.Lines, []string{"A", "", "B", "Look."}) {
		t.Fatalf("lines %q", r.Lines)
	}
	if want := map[int]string{1: "a.mp3", 3: "b.mp3"}; !maps.Equal(r.Audio, want) {
		t.Errorf("audio %v, want %v", r.Audio, want)
	}
	if got := Check(s); slices.ContainsFunc(got, func(l string) bool { return strings.Contains(l, "<<audio>>") }) {
		t.Errorf("check: %q", got)
	}
}

// TestAudioTwoOnLine: of two clips on one line only the last plays;
// Check reports the first, and counts the line once.
func TestAudioTwoOnLine(t *testing.T) {
	src := ":: Start\n<<audio a.mp3>><<audio b.mp3>>Hi.\n<<if $x is 1>><<audio c.mp3>><<else>><<audio d.mp3>><<endif>>There.\n<<audio e.mp3>>One.<<beat 2s>><<audio f.mp3>>Two.\n"
	s := parse(t, src)
	s.Sound = &Sound{Open: openNothing}
	r := render(t, s, "Start", Vars{})
	if r.Audio[0] != "b.mp3" || r.Audio[1] != "d.mp3" || r.Audio[2] != "e.mp3" || r.Audio[3] != "f.mp3" {
		t.Errorf("audio %v", r.Audio)
	}
	var second []string
	for _, l := range Check(s) {
		if strings.Contains(l, "second <<audio>>") {
			second = append(second, l)
		}
	}
	if len(second) != 1 || !strings.Contains(second[0], "line 2 ") {
		t.Errorf("check: %q", second)
	}
	if n := s.AudioLines(); n != 3 {
		t.Errorf("audio lines %d, want 3", n)
	}
	s.Sound = nil
	if got := strings.Join(Check(s), "\n"); !strings.Contains(got, "3 <<audio>> lines, with no sounds to play") {
		t.Errorf("check without sound: %s", got)
	}
}

// TestAudioOnInputLine: a clip on a <<textinput>>'s line is never
// played, and Check says so.
func TestAudioOnInputLine(t *testing.T) {
	s := parse(t, ":: Start\n<<audio a.mp3>>Name? <<textinput $name \"[[OK|Next]]\">> it is.\n\n:: Next\nHi.\n")
	s.Sound = &Sound{Open: openNothing}
	if r := render(t, s, "Start", Vars{}); len(r.Audio) != 0 {
		t.Errorf("audio %v", r.Audio)
	}
	if got := strings.Join(Check(s), "\n"); !strings.Contains(got, "an <<audio>> on a <<textinput>>'s line") {
		t.Errorf("check: %s", got)
	}
}
