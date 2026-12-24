package objc

import (
	"slices"
	"testing"

	"github.com/robdevops/storyengine/internal/objc/objctest"
)

func screenOf(t *testing.T, f *objctest.File, name string) *Class {
	t.Helper()
	a, err := ReadSwift(f.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	c := a.Class(name)
	if c == nil {
		t.Fatalf("no class %s", name)
	}
	return c
}

var planViews = []string{"aliceView", "bobView", "titleView"}

// TestScreenShow: a screen's code, run, gives its views the pictures and
// the text it chooses by the story's variables: none for a picture the
// app hasn't got, and nothing for a variable not set.
func TestScreenShow(t *testing.T) {
	c := screenOf(t, objctest.Plan("Gate", false), "Plan")
	if got := c.Reads(); !slices.Equal(got, []string{"alice", "bob"}) {
		t.Errorf("reads %q", got)
	}
	for _, x := range []struct {
		alice, bob string
		want       map[string]Shown
	}{
		{"pond", "", map[string]Shown{"aliceView": {HasPic: true, Pic: "plan_alice_pond"}}},
		{"far", "the longest place", map[string]Shown{"aliceView": {HasPic: true}, "bobView": {HasPic: true, Pic: "plan_bob_the longest place"}}},
		{"", "", map[string]Shown{}},
	} {
		vars := map[string]string{"$alice": x.alice, "$bob": x.bob}
		got, err := c.Show(ScreenHost{Lang: "en",
			Get:     func(k string) (string, bool) { return vars[k], vars[k] != "" },
			Text:    func(k string) (string, bool) { return "Alice's plan", k == "plan_title" },
			Picture: func(n string) bool { return n != "plan_alice_far" }}, planViews)
		if err != nil {
			t.Fatal(err)
		}
		x.want["titleView"] = Shown{HasText: true, Text: "Alice's plan"}
		if len(got) != len(x.want) {
			t.Errorf("%q %q: %d views set", x.alice, x.bob, len(got))
		}
		for k, w := range x.want {
			if got[k] == nil || *got[k] != w {
				t.Errorf("%q %q: %s %+v; want %+v", x.alice, x.bob, k, got[k], w)
			}
		}
	}
	if _, err := screenOf(t, objctest.Plan("", true), "Plan").Show(ScreenHost{}, planViews); err == nil {
		t.Error("code that calls what the run doesn't know was run")
	}
	if _, err := screenOf(t, objctest.Plan("", false), "Home").Show(ScreenHost{}, nil); err == nil {
		t.Error("a screen without code of its own was shown")
	}
}

// TestScreenOpens: a button's message opens a screen by its name, and the
// button is hidden by a passage's.
func TestScreenOpens(t *testing.T) {
	c := screenOf(t, objctest.Plan("Gate", false), "Home")
	if got := c.Opens("openPlan:"); !slices.Equal(got, []string{"plan"}) {
		t.Errorf("opens %q", got)
	}
	if got := c.Opens("close:"); got != nil {
		t.Errorf("a message it hasn't got opens %q", got)
	}
	if got, any := c.Hides("planButton"); !any || !slices.Equal(got, []string{"Gate"}) {
		t.Errorf("hidden by %q, %v", got, any)
	}
	if got, any := screenOf(t, objctest.Plan("", false), "Home").Hides("planButton"); any || got != nil {
		t.Errorf("never hidden, yet by %q", got)
	}
}

func FuzzScreen(f *testing.F) {
	f.Add(objctest.Plan("Gate", false).Bytes(), "pond")
	f.Add(objctest.Plan("", true).Bytes(), "")
	f.Fuzz(func(t *testing.T, b []byte, place string) {
		a, err := ReadSwift(b)
		if err != nil {
			return
		}
		for _, name := range []string{"Home", "Plan"} {
			c := a.Class(name)
			if c == nil {
				continue
			}
			c.Reads()
			c.Opens("openPlan:")
			c.Hides("planButton")
			c.Show(ScreenHost{Lang: "en", Get: func(string) (string, bool) { return place, place != "" },
				Text: func(k string) (string, bool) { return k, true }, Picture: func(string) bool { return true }}, planViews)
		}
	})
}
