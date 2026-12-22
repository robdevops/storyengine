package chatvm_test

import (
	"testing"

	"github.com/robdevops/storyengine/internal/chatvm"
	"github.com/robdevops/storyengine/internal/chatvm/chatvmtest"
)

// TestProfile: the name is the key of the two the sign-in saves trimmed
// whose getter the chapters call, though it is saved second; the screen
// name's key is a static field's constant; the icon is the enum getter's
// key. A game with no sign-in or icon getter has none.
func TestProfile(t *testing.T) {
	g := chatvmtest.Build(t, chatvmtest.Options{Profile: true}).G
	want := chatvm.Profile{Name: chatvmtest.NameKey, Screen: chatvmtest.ScreenKey, Icon: chatvmtest.IconKey}
	if got := g.Profile(); got != want {
		t.Errorf("profile %+v, want %+v", got, want)
	}
	if got := chatvmtest.Build(t, chatvmtest.Options{}).G.Profile(); got != (chatvm.Profile{}) {
		t.Errorf("no profile: %+v", got)
	}
}

// TestProfileIcon: the icon getter's line plays as the saved icon says.
func TestProfileIcon(t *testing.T) {
	g := chatvmtest.Build(t, chatvmtest.Options{Profile: true}).G
	for _, c := range []struct {
		icon int32
		want bool
	}{{0, false}, {2, true}, {3, false}} {
		prefs := chatvm.Prefs{}
		if c.icon != 0 {
			prefs[chatvmtest.IconKey] = chatvm.Pref{Int: c.icon}
		}
		m, _, err := chatvm.Play(g, chatvm.State{Prefs: prefs, Chapter: 0, Number: 1, Answers: []int{1}})
		if err != nil {
			t.Fatal(err)
		}
		got := false
		for _, ev := range m.Events {
			if len(ev.Fields) > 0 && ev.Fields[0] == "Nice hat" {
				got = true
			}
		}
		if got != c.want {
			t.Errorf("icon %d: the line %v", c.icon, got)
		}
	}
}
