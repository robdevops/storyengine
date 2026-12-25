package nodechat

import (
	"slices"
	"testing"

	"github.com/robdevops/storyengine/story"
	"github.com/robdevops/storyengine/story/enginetest"
)

// TestContacts: a play keeps who was met and what they gave, seen once
// its lines are posted; what an event puts on a profile with no line is
// seen once the profile is open; a new status or picture takes the place
// of the first; and a mark goes back to what was held as it was reached.
func TestContacts(t *testing.T) {
	call := func(m string, whom, pack int) Call { return Call{Method: m, Who: -1, Whom: whom, Pack: pack} }
	a := graph{}
	a.add(1, starts("a"), 2)
	a.add(1, says(1, "Hello"), 3)
	a.add(1, Node{Kind: Events, Who: 1, Events: []Event{{Kind: EventMedia, Who: 0, Arg: "gate"}, {Kind: EventMedia, Who: -1, Arg: "mine"},
		{Kind: EventGeneric, Arg: "put"}, {Kind: EventStory, Who: 0, Arg: "mood"}, {Kind: EventStory, Who: 0, Arg: "face"}}}, 4)
	a.add(1, reply("Go on"), 5)
	a.add(1, Node{Kind: Chapter})
	b := graph{}
	b.add(1, starts("a"), 2)
	b.add(1, says(2, "Hi"), 3)
	b.add(1, Node{Kind: Events, Who: 1, Events: []Event{{Kind: EventGeneric, Arg: "open"}, {Kind: EventMedia, Who: 0, Arg: "gate"}, {Kind: EventMedia, Who: 1, Arg: "path"}}}, 4)
	b.add(1, reply("Bye"), 5)
	b.add(1, Node{Kind: Chapter})
	one, two := a.done(), b.done()
	one.Events = map[string][]Call{"put": {call("SetPackageViaContainer", -1, 2), call("SetPackageViaContainer", -1, 5)}}
	two.Events = map[string][]Call{"open": {call("SetCharacterProfilePublic", 0, -1), call("RemovePackageViaContainer", -1, 5)}}
	pic := func(id int64) map[string]File { return map[string]File{"": {Pic: Pic{File: "a", ID: id}}} }
	media := []Media{{Ref: "gate", Title: "The gate", Kind: MediaPicture, Files: pic(1)}, {Ref: "mine", Kind: MediaPicture, Files: pic(2)},
		{Ref: "note", Kind: MediaStory, Head: "A note", Text: "Tea at four"}, {Ref: "mood", Kind: MediaMotto, Text: "Out walking"},
		{Ref: "face", Kind: MediaProfile, Files: pic(3)}, {Ref: "gone", Kind: MediaPicture, Files: pic(4)}, {Ref: "path", Kind: MediaPicture, Who: 1, Files: pic(5)}}
	e, err := New(&Game{Episodes: []Episode{one, two}, Media: media,
		People: []Person{{Ref: "al", Name: "Alice", Status: "At home", Face: Pic{File: "a", ID: 9}}, {Ref: "bo", Name: "Bob", Status: "Busy", Face: Pic{File: "a", ID: 8}}}},
		Options{Text: func(s string) (string, bool) { return s, s != "" }, Picture: func(p Pic) string { return string(rune('0' + p.ID)) }})
	if err != nil {
		t.Fatal(err)
	}
	enginetest.Conformance(t, e, enginetest.Options{Seeds: 4})
	if pics, _ := e.Assets(); !slices.Contains(pics, "9") {
		t.Errorf("no first picture in %q", pics)
	}
	turn, err := e.Step(nil, story.EngineStart, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(turn.Lines) != 5 {
		t.Fatalf("lines %q", turn.Lines)
	}
	if got := e.Contacts(turn.State, 5); len(got) != 0 {
		t.Errorf("before the first line: %+v", got)
	}
	if got := e.Contacts(turn.State, 4); len(got) != 1 || got[0].Status != "At home" || got[0].Picture != "9" || len(got[0].Items) != 0 {
		t.Errorf("after the first line: %+v", got)
	}
	if got := e.Contacts(turn.State, 3); len(got[0].Items) != 1 {
		t.Errorf("after the picture: %+v", got)
	}
	got := e.Contacts(turn.State, 0)
	if len(got) != 1 || got[0].Status != "Out walking" || got[0].Picture != "3" || !slices.Equal(got[0].Items, []story.ContactItem{{N: 1, Kind: "picture", Title: "The gate"}}) {
		t.Errorf("at the choice: %+v", got)
	}
	if r, ok := e.ContactItem(turn.State, 0, 1); !ok || !slices.Equal(r.Lines, []string{"**Alice:**"}) || r.Pictures[0] != "1" {
		t.Errorf("item 1: %+v %v", r, ok)
	}
	if _, ok := e.ContactItem(turn.State, 0, 2); ok {
		t.Error("an item not seen yet")
	}
	if turn, err = e.Step(turn.State, turn.Choices[0].Target, nil); err != nil {
		t.Fatal(err)
	}
	if turn, err = e.Step(turn.State, story.EngineGo, nil); err != nil || turn.Mark == nil {
		t.Fatal(err)
	}
	got = e.Contacts(turn.State, 0)
	if len(got) != 2 || !slices.Equal(got[0].Items, []story.ContactItem{{N: 1, Kind: "picture", Title: "The gate"}, {N: 2, Kind: "post", Title: "A note"}}) ||
		got[1].Status != "Busy" || !slices.Equal(got[1].Items, []story.ContactItem{{N: 3, Kind: "picture"}}) {
		t.Errorf("in the second chapter: %+v", got)
	}
	if r, ok := e.ContactItem(turn.State, 0, 2); !ok || !slices.Equal(r.Lines, []string{"**Alice:** A note\nTea at four"}) {
		t.Errorf("item 2: %+v %v", r, ok)
	}
	if got := e.Contacts(turn.Mark.State, 0); len(got) != 1 || len(got[0].Items) != 1 {
		t.Errorf("at the mark: %+v", got)
	}
	s, err := decode(turn.State)
	if err != nil {
		t.Fatal(err)
	}
	if again := e.start(s); len(again.H) >= len(s.H) || again.H[0].W != "al" || slices.ContainsFunc(again.H, func(h held) bool { return h.W == "bo" }) {
		t.Errorf("the chapter again: %+v of %+v", again.H, s.H)
	}
	if got := e.Contacts([]byte("no"), 0); got != nil {
		t.Errorf("no state: %+v", got)
	}
}
