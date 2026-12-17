package story

import (
	"maps"
	"slices"
	"testing"
)

// TestPlayerSpeaker: StorySettings' "player speaker:" marks its lines,
// by tag, <<d>> or default speaker, as the reader's own, shown without a
// name even where StorySpeakers names the tag; other lines are as ever.
func TestPlayerSpeaker(t *testing.T) {
	s := parse(t, `:: StorySettings
Player Speaker: Me
default speaker: me

:: StorySpeakers
bob: Bob
me: Alice

:: Start
<bob>Hi.</bob>
<me>Hello, Bob.</me>
Plain words.
[The door creaks]
<<d bob>>Bye.<<endd>>
`)
	if s.Player != "me" {
		t.Fatalf("player %q", s.Player)
	}
	r := render(t, s, "Start", Vars{})
	want := []string{"**Bob:** Hi.", "Hello, Bob.", "Plain words.", "[The door creaks]", "**Bob:** Bye."}
	if !slices.Equal(r.Lines, want) || !maps.Equal(r.Player, map[int]bool{1: true, 2: true}) || r.Speaker != "bob" {
		t.Errorf("lines %q, player %v, speaker %q", r.Lines, r.Player, r.Speaker)
	}
	// A tag StorySpeakers doesn't name is still the player's, not bold.
	s = parse(t, ":: StorySettings\nplayer speaker: me\n\n:: Start\n<me>Hi.</me>\nAfter.\n")
	if r := render(t, s, "Start", Vars{}); !slices.Equal(r.Lines, []string{"Hi.", "After."}) || !maps.Equal(r.Player, map[int]bool{0: true}) {
		t.Errorf("unnamed tag: lines %q, player %v", r.Lines, r.Player)
	}
	// Without the setting, the tag is bold, as any other.
	s = parse(t, ":: Start\n<me>Hi.</me>\n")
	if r := render(t, s, "Start", Vars{}); !slices.Equal(r.Lines, []string{"**Hi.**"}) || r.Player != nil {
		t.Errorf("no setting: lines %q, player %v", r.Lines, r.Player)
	}
}

// TestPlayerVoiced: in a story whose chat names each line's speaker
// (Voices), <<d>> naming the player speaker still makes the line the
// reader's own, not a voice's.
func TestPlayerVoiced(t *testing.T) {
	s := parse(t, ":: StorySettings\nplayer speaker: me\n\n:: Start\n<<d me>>Hi.<<endd>>\n<<d bob>>Hello.<<endd>>\n")
	s.Voices = &Voices{}
	r := render(t, s, "Start", Vars{})
	if !slices.Equal(r.Lines, []string{"Hi.", "Hello."}) || !maps.Equal(r.Player, map[int]bool{0: true}) || !maps.Equal(r.Voices, map[int]string{1: "bob"}) {
		t.Errorf("lines %q, player %v, voices %v", r.Lines, r.Player, r.Voices)
	}
}
