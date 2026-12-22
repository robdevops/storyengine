package chatvm

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// TestReplySteps: a typed reply's events, as the reference driver makes
// them: a run of '<' that leaves text closes the run before it; a run
// into the first word wipes the draft, or strikes it if it is one word;
// an edit that strikes no word is no strike.
func TestReplySteps(t *testing.T) {
	for text, want := range map[string][]string{
		"Hi Bob~":                {"you|Hi Bob"},
		"Hi Bob~ never typed":    {"you|Hi Bob"},
		"Hi Bob<<<Alice~":        {"draft|Hi Bob", "strike|Hi|Bob|Alice|", "you|Hi Alice"},
		"  Hello<<<y~":           {"draft|  Hello", "strike|  |Hello||", "you|  Hey"},
		"Hello <<<p~":            {"draft|Hello ", "strike||Hello ||", "you|Help"},
		"Hi<<Hello~":             {"draft|Hi", "wipe|Hi", "you|Hello"},
		"Hello Bob<<<<<<<Yo~":    {"draft|Hello Bob", "wipe|Hello Bob", "you|HeYo"},
		"Hi Bob<<<Bob~":          {"draft|Hi Bob", "you|Hi Bob"},
		"A Bob B<<<<<X B~":       {"draft|A Bob B", "strike|A|Bob|X|B", "you|A X B"},
		"Hi Bob<<<Al<<Alice~":    {"draft|Hi Bob", "strike|Hi|Bob|Al|", "draft|Hi Al", "strike|Hi|Al|Alice|", "you|Hi Alice"},
		"Hi Bob<<<Al<<<<<Yo~":    {"draft|Hi Bob", "strike|Hi|Bob|Al|", "draft|Hi Al", "wipe|Hi Al", "you|Yo"},
		"Hé Bob<<<Ålice~":        {"draft|Hé Bob", "strike|Hé|Bob|Ålice|", "you|Hé Ålice"},
		"  Hi Bob<<<<<<<<Yo~":    {"draft|  Hi Bob", "wipe|  Hi Bob", "you|Yo"},
		"Hi  Bob<<<<Alice~":      {"draft|Hi  Bob", "strike|Hi| Bob|Alice|", "you|Hi Alice"},
		"Hi Bob <<<<Alice Bob ~": {"draft|Hi Bob ", "you|Hi Alice Bob "},
	} {
		steps, err := replySteps(text)
		if err != nil {
			t.Errorf("%q: %v", text, err)
			continue
		}
		var got []string
		for _, s := range steps {
			got = append(got, strings.Join(s, "|"))
		}
		if !slices.Equal(got, want) {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
	}
	for _, text := range []string{"Hi Bob", "<Hi~", "Hi<<<~", ""} {
		if _, err := replySteps(text); !errors.Is(err, ErrTyped) {
			t.Errorf("%q: %v", text, err)
		}
	}
}

// TestCheckScripted: a scripted reply the game's loop would fail on.
func TestCheckScripted(t *testing.T) {
	for text, ok := range map[string]bool{
		"Hi#2 Bob~":  true,
		"Hi<~Bob~":   true,
		"":           true,
		"Hi#":        false,
		"Hi#x~":      false,
		"Hi~<":       false,
		"<Hi~":       false,
		"Hi#9<<~":    true,
		"Hi#9<<<~":   false,
		"Hé<~Bob#0~": true,
	} {
		if err := checkScripted(text); (err == nil) != ok || err != nil && !errors.Is(err, ErrTyped) {
			t.Errorf("%q: %v", text, err)
		}
	}
}

// TestMessageKinds: message types are named by their words: the
// player's and partner's lines end in the same words; the partner's
// other types start with the partner's words, the player's with the
// player's.
func TestMessageKinds(t *testing.T) {
	names := []string{"AliceText", "BobText", "BobSignIn", "AliceSignOut", "System", "BobGoesAway"}
	kinds, roles := messageKinds(names, 0, 1)
	if want := []string{"you", "them", "signin", "alicesignout", "msg.system", "goesaway"}; !slices.Equal(kinds, want) {
		t.Errorf("kinds %q, want %q", kinds, want)
	}
	if want := []Role{RolePlayer, RolePartner, RolePartnerNote, RolePlayerNote, RoleOther, RolePartnerNote}; !slices.Equal(roles, want) {
		t.Errorf("roles %v", roles)
	}
	// Names with no words in common give no notes.
	kinds, _ = messageKinds([]string{"Mine", "Theirs", "TheirsAway"}, 0, 1)
	if want := []string{"you", "them", "msg.theirsaway"}; !slices.Equal(kinds, want) {
		t.Errorf("kinds %q, want %q", kinds, want)
	}
	if got := camelWords("BobURLSignIn2Go"); !slices.Equal(got, []string{"Bob", "URLSign", "In2", "Go"}) {
		t.Errorf("words %q", got)
	}
}

// TestMs: a wait in seconds is rounded to ms half away from zero, as
// the reference rounds a float32 widened to a double.
func TestMs(t *testing.T) {
	for s, want := range map[float32]int64{0: 0, 0.5: 500, 1.5: 1500, 0.0015: 2, 0.1: 100, 0.0625: 63, -0.0625: -63} {
		if got := msOf(s); got != want {
			t.Errorf("%v: %d, want %d", s, got, want)
		}
	}
}

// TestTypedOf: the player's line as shown (Event.Typed) follows the
// same rule as its events: a state per draft, strike and wipe, in
// order, a wipe's state alone left behind, and struck text shown as the
// reference driver renders it.
func TestTypedOf(t *testing.T) {
	mark := func(s string) string { return "[" + s + "]" }
	for text, want := range map[string][]string{
		// a run into the first word of more words: left behind, and a
		// new message starts
		"cat dog<<<<<<x~":                    {"cat dog", "[cat dog] left", "cx"},
		"cat<<x dog~":                        {"cat", "[cat]", "cx dog"},
		"Hi Bob<<<Alice~":                    {"Hi Bob", "Hi [Bob] Alice", "Hi Alice"},
		"I would live that<<<<<<<<ove that~": {"I would live that", "I would [live] love that", "I would love that"},
		"a cat<<<<~":                         {"a cat", "a [cat]", "a"},
		"Hi Bob <<<<Alice~":                  {"Hi Bob ", "Hi [Bob]  Alice", "Hi Alice"},
		"hey  Bob<<<Alice~":                  {"hey  Bob", "hey  [Bob] Alice", "hey  Alice"},
		"Hi Hellp<o~":                        {"Hi Hellp", "Hi [Hellp] Hello", "Hi Hello"},
		"  Hello<<<y~":                       {"  Hello", "   [Hello]", "  Hey"},
		"Hello <<<p~":                        {"Hello ", "[Hello] ", "Help"},
		"  Hi Bob<<<<<<<<Yo~":                {"  Hi Bob", "  [Hi Bob] left", "Yo"},
		"Hi Bob<<<Bob~":                      {"Hi Bob", "Hi Bob"},
		"ok Bob<<<<<<sure<<<<fine~":          {"ok Bob", "[ok Bob] left", "sure", "[sure] left", "fine"},
		"Bob<<<~":                            {"Bob", "[Bob] left", ""},
	} {
		steps, err := replySteps(text)
		if err != nil {
			t.Fatalf("%q: %v", text, err)
		}
		ty := typedOf(steps)
		var got []string
		for _, st := range ty.States {
			s := st.Text(mark)
			if st.LeftBehind {
				s += " left"
			}
			got = append(got, s)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
		// One state per event, in order; left behind just for a wipe.
		if len(ty.States) != len(steps) || !ty.Sent || ty.Final != steps[len(steps)-1][1] {
			t.Errorf("%q: %d states of %d events, final %q", text, len(ty.States), len(steps), ty.Final)
			continue
		}
		for i, s := range steps {
			if ty.States[i].LeftBehind != (s[0] == "wipe") || ty.States[i].Struck() != (s[0] == "wipe" || s[0] == "strike") {
				t.Errorf("%q: state %d %+v for %q", text, i, ty.States[i], s)
			}
		}
	}
}
