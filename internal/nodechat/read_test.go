package nodechat_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/storyengine/internal/nodechat"
	nct "github.com/robdevops/storyengine/internal/nodechat/nodechattest"
	sct "github.com/robdevops/storyengine/internal/scenecanvas/scenecanvastest"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/layout"
	"github.com/robdevops/storyengine/story"
	"github.com/robdevops/storyengine/story/enginetest"
)

func open(t *testing.T, fs unity.FS) (*unity.Build, *layout.Layouts) {
	t.Helper()
	d, err := nct.Domain()
	if err != nil {
		t.Fatal(err)
	}
	b, err := unity.OpenBuild(fs)
	if err != nil {
		t.Fatal(err)
	}
	v, ok := unity.ParseVersion(sct.Unity)
	if !ok {
		t.Fatal("no version")
	}
	return b, layout.NewFor(layout.CLR(d), v)
}

func texts(lang string) func(string) (string, bool) {
	return func(term string) (string, bool) {
		if i := slices.Index(nct.Keys, term); i >= 0 {
			return nct.Texts[lang][i], true
		}
		return "", false
	}
}

// TestRead: a build's graph is read with its people, media, puzzles and
// chats, and plays to its end.
func TestRead(t *testing.T) {
	b, l := open(t, nct.Sample().FS())
	if !nodechat.Is(b, l) {
		t.Fatal("not seen as such a story")
	}
	g, err := nodechat.Read(b, l)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Notes) > 0 || len(g.Episodes) != 2 || len(g.People) != 2 || len(g.Media) != 2 || g.Media[1].Files[""].Sound.None() || !slices.Equal(g.Marks, []string{"[reader]"}) {
		t.Fatalf("notes %v, %d episodes, people %+v, media %+v, marks %v", g.Notes, len(g.Episodes), g.People, g.Media, g.Marks)
	}
	if g.Times.PerTyping != 0.125 || g.Times.Own != 0.5 || g.Times.Action.Max != 3 {
		t.Errorf("times %+v", g.Times)
	}
	n := g.Episodes[0].Nodes
	if n[1].Path != 0 || n[13].Path != 10 || !n[10].Props.Group || !slices.Equal(n[11].Events[0].Them, []int{1}) {
		t.Errorf("paths or people: %+v", n)
	}
	if c := g.Episodes[0].Contacts["ask"]; !c.Input || !c.Term || c.Answer != "d1/key" {
		t.Errorf("puzzle %+v", c)
	}
	e, err := nodechat.New(g, nodechat.Options{Text: texts("en"), Lang: "en", Now: time.Unix(0, 0)})
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []nodechat.Pack{{}, {Path: "two/own.zip", MB: 2}, {}} {
		if _, p := e.Chapter(i); p != want {
			t.Errorf("chapter %d's zip %+v", i, p)
		}
	}
	enginetest.Conformance(t, e, enginetest.Options{Seeds: 10})

	var lines, asks []string
	var state []byte
	target, vars := story.EngineStart, story.Vars{story.ReaderName: "Bob Smith"}
	answers := []string{"kettle", " tEApot "}
	var delay time.Duration
	for range 50 {
		turn, err := e.Step(state, target, vars)
		if err != nil {
			t.Fatal(err)
		}
		lines = append(lines, turn.Lines...)
		delay += turn.Delay
		if turn.End {
			break
		}
		state, vars, target = turn.State, nil, turn.Next
		switch {
		case turn.Input != nil:
			target = turn.Input.Target
			vars = story.Vars{turn.Input.Var: answers[0]}
			answers = answers[1:]
		case len(turn.Choices) > 0:
			for _, c := range turn.Choices {
				asks = append(asks, c.Text)
			}
			target = turn.Choices[1].Target
		}
	}
	want := []string{"**Alice:** Hi Bob", "Video call: Alice (as text)", "**Alice:** Alice on the phone here", "**Alice:** No, not that",
		"[group chat] Alice added Bob.", "[group chat] **Bob:** Bob likes you", "Mini-game skipped.", "**Alice:** Bye Bob"}
	if !slices.Equal(lines, want) {
		t.Errorf("lines:\n%s", strings.Join(lines, "\n"))
	}
	if !slices.Equal(asks, []string{"Rather not", "Glad to help"}) || delay != 2*time.Minute {
		t.Errorf("asked %q, waited %v", asks, delay)
	}
}

// TestReadNone: a build of another kit's graphs is none.
func TestReadNone(t *testing.T) {
	b, l := open(t, sct.Build{Canvases: []sct.Canvas{{Nodes: []sct.Node{{Class: "StartNode"}}}}}.FS())
	if nodechat.Is(b, l) {
		t.Error("seen as such a story")
	}
	if _, err := nodechat.Read(b, l); !errors.Is(err, nodechat.ErrNone) {
		t.Errorf("read: %v", err)
	}
}

// TestReadBroken: an episode with no scene is left out with a note, and
// a build with no episode at all is none.
func TestReadBroken(t *testing.T) {
	s := nct.Sample()
	s.Episodes[1].Holder = nct.Fields{"sceneRefName": "Elsewhere"}
	b, l := open(t, s.FS())
	g, err := nodechat.Read(b, l)
	if err != nil || len(g.Episodes) != 1 || len(g.Notes) != 1 {
		t.Fatalf("%v, %+v", err, g)
	}
	s.Episodes = s.Episodes[1:]
	b, l = open(t, s.FS())
	if _, err := nodechat.Read(b, l); !errors.Is(err, nodechat.ErrNone) {
		t.Errorf("read: %v", err)
	}
}

// TestOnline: where the app gets its media is read by language, and
// nothing is guessed from code with two strings alike.
func TestOnline(t *testing.T) {
	b, l := open(t, nct.Sample().FS())
	g, err := nodechat.Read(b, l)
	if err != nil {
		t.Fatal(err)
	}
	for lang, want := range map[string][]string{"en": {"/first/", "/second/"}, "de": {"/second/"}} {
		g.Online.Page, g.Online.Word = "", ""
		g.Online.FromCode(slices.Values(append(slices.Clone(nct.Literals), "two.php?key=")))
		e, err := nodechat.New(g, nodechat.Options{Text: texts(lang), Lang: lang, Video: func(f nodechat.File) string { return f.Video }})
		if err != nil {
			t.Fatal(err)
		}
		if _, pages, _, _ := e.Online(); pages != nil {
			t.Errorf("guessed %q", pages)
		}
		g.Online.FromCode(slices.Values(nct.Literals))
		for i := range want {
			want[i] = nct.MediaHost + want[i] + "where.php?key="
		}
		if code, pages, word, base := e.Online(); code != lang || !slices.Equal(pages, want) || word != "askDownloadPlaceOfServer" || base != nct.MediaHost+"/base/" {
			t.Errorf("%s: %q %q %q", lang, pages, word, base)
		}
		if lang == "de" {
			if v, p := e.Chapter(1); !slices.Equal(v, []string{"garten"}) || p != (nodechat.Pack{Path: "two/all_de.zip", MB: 3}) {
				t.Errorf("chapter 2: %q, %+v", v, p)
			}
		}
	}
}

// TestSides: a callback that waits for a state of a side scene has what
// the scene holds for it: a recording of a list, the sound a thing of
// that name plays once, and, of a row of views, the one that reports it,
// its video that ends before the one that goes round.
func TestSides(t *testing.T) {
	const object, word, looping, ending = 2, 5, 1, 2 // what a call is made with, and the players
	call := func(to nct.Ref, method string, mode int, arg nct.Fields) nct.Fields {
		return nct.Fields{"m_Target": to, "m_MethodName": method, "m_CallState": 2, "m_Mode": mode, "m_Arguments": arg}
	}
	event := func(calls ...nct.Fields) nct.Fields {
		return nct.Fields{"m_PersistentCalls": nct.Fields{"m_Calls": calls}}
	}
	video := func(name string) nct.Object {
		return nct.Object{Class: "VideoHolder", Fields: nct.Fields{"languageTargets": nct.Fields{"defaultTarget": nct.Fields{"videoUrl": name}}}}
	}
	b := nct.Sample()
	first := len(b.Shared) + 1
	b.Shared = append(b.Shared, video("pond"), video("gate"), video("fox"), video("shed"))
	at := func(n int) nct.Ref { return nct.Ref{Shared: first + n} }
	show := func(player, clip int) nct.Fields {
		return call(nct.Ref{Thing: player, Part: 1}, "SetVideo", object, nct.Fields{"m_ObjectArgument": at(clip)})
	}
	view := func(name string, clip int, more ...nct.Object) nct.Thing {
		calls := []nct.Fields{show(looping, clip)}
		if len(more) > 0 {
			calls = append(calls, call(nct.Ref{Thing: 4, Part: 2}, "CallEvent", 1, nil))
		}
		return nct.Thing{Name: name, Parts: append([]nct.Object{{Class: "GenericOnEnable", Fields: nct.Fields{"onEnable": event(calls...)}}}, more...)}
	}
	found := nct.Object{Class: "GenericOnEnable", Fields: nct.Fields{"onEnable": event(show(ending, 2),
		call(nct.Ref{Thing: 6, Part: 1}, "set_Help", word, nct.Fields{"m_StringArgument": "find"}))}}
	b.Main = []nct.Thing{
		{Name: "watch", Parts: []nct.Object{{Class: "GenericContactSubStateWatcher"}}},
		{Name: "link", Parts: []nct.Object{{Class: "GenericMainSceneLinkHandler", Fields: nct.Fields{"sceneToLoad": "Yard",
			"onEnded": event(call(nct.Ref{Thing: 1, Part: 1}, "TryCallFinalContactDecision", word, nil))}}}},
	}
	b.Sides = []nct.Scene{{Name: "Yard", Things: []nct.Thing{
		{Name: "player", Parts: []nct.Object{{Class: "VideoPlayerModificator"}}},
		{Name: "player once", Parts: []nct.Object{{Class: "VideoPlayerModificator", Fields: nct.Fields{"onEndReached": event(call(nct.Ref{Thing: 1, Part: 1}, "Play", 1, nil))}}}},
		view("left", 0),
		view("middle", 1, found),
		view("right", 3),
		{Name: "views", Parts: []nct.Object{{Class: "ViewsHandler", Fields: nct.Fields{"library": []nct.Ref{{Thing: 3, Part: 1}, {Thing: 4, Part: 1}, {Thing: 5, Part: 1}}}}}},
		{Name: "files", Parts: []nct.Object{{Class: "FilesHandler", Fields: nct.Fields{"files": []nct.Fields{{"name": "other", "target": nct.Ref{Shared: 4}}, {"name": "note", "target": nct.Ref{Shared: 10}}}}}}},
		{Name: "horn", Parts: []nct.Object{{Class: "GenericOnEnable", Fields: nct.Fields{"onEnable": event(
			call(nct.Ref{Thing: 9, Part: 1}, "set_clip", object, nct.Fields{"m_ObjectArgument": nct.Ref{Shared: 9}}))}}}},
		{Name: "source", Parts: []nct.Object{{Class: nct.ClassSource}}},
		{Name: "hum", Parts: []nct.Object{{Class: "GenericOnEnable", Fields: nct.Fields{"onEnable": event(
			call(nct.Ref{Thing: 11, Part: 1}, "set_clip", object, nct.Fields{"m_ObjectArgument": nct.Ref{Shared: 9}}))}}}},
		{Name: "source of a loop", Parts: []nct.Object{{Class: nct.ClassSource, Fields: nct.Fields{"loop": true}}}},
	}}}
	states := []string{"note", "horn", "hum", "find", "nothing"}
	ep := &b.Episodes[1]
	ep.Holder = nct.Fields{"contacts": []nct.Fields{{"reference": "yard", "contactOnStart": nct.Ref{Thing: 1, Part: 1}}}}
	ep.Nodes = ep.Nodes[:1]
	for i, s := range states {
		ep.Nodes = append(ep.Nodes, nct.Node{Object: nct.Object{Class: "CallbackNode", Fields: nct.Fields{"flag": "yard~" + s}}, Under: 1, To: []int{i + 3}})
	}
	ep.Nodes = append(ep.Nodes, nct.Node{Object: nct.Object{Class: "ChapterNode"}, Under: 1})
	g, err := nodechat.Read(open(t, b.FS()))
	if err != nil {
		t.Fatal(err)
	}
	name := func(l []int) string {
		var out []string
		for _, i := range l {
			f := g.Media[i].Files[""]
			if out = append(out, f.Video); !f.Sound.None() {
				out[len(out)-1] = "sound"
			}
		}
		return strings.Join(out, " ")
	}
	for i, want := range []string{"sound", "sound", "", "fox", ""} {
		n := g.Episodes[1].Nodes[i+1]
		views := ""
		if states[i] == "find" {
			views = "pond gate shed"
		}
		if name(n.Shows) != want || name(n.Views) != views || views != "" && n.View != 1 {
			t.Errorf("%s: shows %q, views %q, %d", states[i], name(n.Shows), name(n.Views), n.View)
		}
	}
	e, err := nodechat.New(g, nodechat.Options{Text: texts("en"), Lang: "en", Video: func(f nodechat.File) string { return f.Video }})
	if err != nil {
		t.Fatal(err)
	}
	videos, _ := e.Chapter(1)
	for _, v := range []string{"pond", "gate", "shed", "fox"} {
		if !slices.Contains(videos, v) {
			t.Errorf("the chapter's videos lack %s: %q", v, videos)
		}
	}
}

// TestSideThings: a side scene where something is picked to be sent has
// the things to pick from in each state, one that turns pictures on has
// each picture that keeps its shape, or the one that covers it, and a
// link that opens a page has the words on it as the link finds it.
func TestSideThings(t *testing.T) {
	call := func(to nct.Ref, method string, mode int, arg nct.Fields) nct.Fields {
		return nct.Fields{"m_Target": to, "m_MethodName": method, "m_CallState": 2, "m_Mode": mode, "m_Arguments": arg}
	}
	event := func(calls ...nct.Fields) nct.Fields {
		return nct.Fields{"m_PersistentCalls": nct.Fields{"m_Calls": calls}}
	}
	set := func(thing int, on bool) nct.Fields {
		return call(nct.Ref{Thing: thing}, "SetActive", 6, nct.Fields{"m_BoolArgument": on})
	}
	part := func(class string, f nct.Fields) nct.Object { return nct.Object{Class: class, Fields: f} }
	b := nct.Sample()
	first := len(b.Shared) + 1
	at := func(n int) nct.Ref { return nct.Ref{Shared: first + n} }
	b.Shared = append(b.Shared, part(nct.ClassSprite, nil), part(nct.ClassSprite, nil), part(nct.ClassSprite, nil),
		part("CharacterLinkContainer", nct.Fields{"link": "!event_page"}),
		part("CharacterRelatedPackageContainer", nct.Fields{"yedName": "page one", "mediaType": 5, "mediaTarget": at(3)}),
		part("CharacterRelatedPackageContainer", nct.Fields{"yedName": "page two", "mediaType": 5, "mediaTarget": at(3)}))
	image := func(n int) nct.Object { return part("Image", nct.Fields{"m_Sprite": at(n)}) }
	shaped := part("AspectRatioFitter", nil)
	b.Main = []nct.Thing{
		{Name: "watch", Parts: []nct.Object{part("GenericContactSubStateWatcher", nil)}},
		{Name: "link", Parts: []nct.Object{part("GenericMainSceneLinkHandler", nct.Fields{"sceneToLoad": "Yard",
			"onEnded": event(call(nct.Ref{Thing: 1, Part: 1}, "TryCallFinalContactDecision", 5, nil))})}},
		{Name: "to page", Parts: []nct.Object{part("GenericMainSceneLinkHandler", nct.Fields{"sceneToLoad": "Page"})}},
		{Name: "reacts", Parts: []nct.Object{part("GenericMediaReactionHandler", nct.Fields{"charPackageReactions": []nct.Fields{
			{"reference": at(4), "genericEvent": event(call(nct.Ref{Thing: 3, Part: 1}, "set_Help", 3, nct.Fields{"m_IntArgument": 1}))},
			{"reference": at(5), "genericEvent": event(call(nct.Ref{Thing: 3, Part: 1}, "set_Help", 3, nct.Fields{"m_IntArgument": 2}))},
		}})}},
	}
	item := func(name string, media int) nct.Object {
		return part("SendingItem", nct.Fields{"content": nct.Ref{Shared: media}, "fakeFileName": name})
	}
	b.Sides = []nct.Scene{{Name: "Yard", Things: []nct.Thing{
		{Name: "sender", Parts: []nct.Object{part("EvidenceSendingMainHandler", nct.Fields{"possibleSetups": []nct.Ref{{Thing: 2, Part: 1}, {Thing: 2, Part: 2}}, "useableSendingPath": "one"})}},
		{Name: "setups", Parts: []nct.Object{
			part("SendingSetup", nct.Fields{"collectionTrigger": "send", "rightContainerToSendId": 1, "containerToDisplay": []nct.Ref{{Thing: 2, Part: 3}, {Thing: 2, Part: 4}}}),
			part("SendingSetup", nct.Fields{"collectionTrigger": "none", "rightContainerToSendId": 2, "containerToDisplay": []nct.Ref{{Thing: 2, Part: 3}}}),
			item("files/hum", 11), item("files/garden", 5)}},
		{Name: "photos", Parts: []nct.Object{part("GenericOnEnable", nct.Fields{"onEnable": event(set(4, true))})}},
		{Name: "window", Parts: []nct.Object{image(2)}, Off: true}, // a part of the screen, with no shape of its own
		{Name: "photo", In: 4, Parts: []nct.Object{image(0), shaped}},
		{Name: "frame", In: 4, Parts: []nct.Object{image(0), shaped}},
		{Name: "note", In: 6, Parts: []nct.Object{image(2)}},
		{Name: "whole", In: 6, Over: true, Parts: []nct.Object{image(1)}},
		{Name: "hidden", In: 4, Off: true, Parts: []nct.Object{image(2), shaped}},
	}}, {Name: "Page", Things: []nct.Thing{
		{Name: "stands", Parts: []nct.Object{part("NumberReceiver", nct.Fields{"targetEvents": []nct.Fields{
			{"reference": 1, "genericEvent": event(set(3, true))},
			{"reference": 2, "genericEvent": event(set(3, false), set(4, true), set(5, true))}}})}},
		{Name: "page", Off: true, Parts: []nct.Object{part("Localize", nct.Fields{"mTerm": "page/title"})}},
		{Name: "waits", In: 2, Off: true, Parts: []nct.Object{part("Localize", nct.Fields{"mTerm": "page/waits"})}},
		{Name: "ready", In: 2, Off: true, Parts: []nct.Object{part("Localize", nct.Fields{"mTerm": "page/ready"})}},
		{Name: "button", In: 2, Off: true, Parts: []nct.Object{part("Button", nil)}},
		{Name: "label", In: 5, Parts: []nct.Object{part("Localize", nct.Fields{"mTerm": "page/open"})}},
		{Name: "later", In: 2, Off: true, Parts: []nct.Object{part("Localize", nct.Fields{"mTerm": "page/later"})}},
	}}}
	ep := &b.Episodes[1]
	ep.Holder = nct.Fields{"contacts": []nct.Fields{{"reference": "yard", "contactOnStart": nct.Ref{Thing: 1, Part: 1}}}}
	ep.Nodes = ep.Nodes[:1]
	states := []string{"send", "none", "photos"}
	for i, s := range states {
		ep.Nodes = append(ep.Nodes, nct.Node{Object: part("CallbackNode", nct.Fields{"flag": "yard~" + s}), Under: 1, To: []int{i + 3}})
	}
	ep.Nodes = append(ep.Nodes, nct.Node{Object: part("ChapterNode", nil), Under: 1})
	g, err := nodechat.Read(open(t, b.FS()))
	if err != nil {
		t.Fatal(err)
	}
	n := g.Episodes[1].Nodes
	z := n[1].Pick
	if z == nil || z.Right != 1 || z.Chat != "one" || len(z.Things) != 2 || z.Things[0].Term != "files/hum" || g.Media[z.Things[1].Media].Ref != "garden" {
		t.Errorf("to send: %+v", z)
	}
	if n[2].Pick != nil || n[3].Pick != nil {
		t.Errorf("a setup whose right thing isn't there: %+v; pictures: %+v", n[2].Pick, n[3].Pick)
	}
	var pics []int64
	for _, i := range n[3].Shows {
		pics = append(pics, g.Media[i].Files[""].Pic.ID)
	}
	if !slices.Equal(pics, []int64{int64(first), int64(first + 1)}) {
		t.Errorf("pictures %v, want %d and the next", pics, first)
	}
	var pages []string
	for _, m := range g.Media {
		if m.Text == "!event_page" {
			pages = append(pages, m.Ref+": "+strings.Join(m.Page, " "))
		}
	}
	if want := []string{"page one: page/title page/waits", "page two: page/title page/ready"}; !slices.Equal(pages, want) {
		t.Errorf("pages %q, want %q", pages, want)
	}
}

// TestSpots: the things to look at in a state have their places on the
// picture it shows, by the anchors of what they are in; on a picture laid
// over the frame, turned, on that as it is seen. One that is off the
// picture, shifted by a length or in a frame with no such picture has
// none.
func TestSpots(t *testing.T) {
	b := nct.Sample()
	first := len(b.Shared) + 1
	part := func(class string, f nct.Fields) nct.Object { return nct.Object{Class: class, Fields: f} }
	b.Shared = append(b.Shared, part(nct.ClassSprite, nil), part(nct.ClassSprite, nil), part(nct.ClassSprite, nil))
	image := func(n int) nct.Object {
		return part("Image", nct.Fields{"m_Sprite": nct.Ref{Shared: first + n}})
	}
	shaped := part("AspectRatioFitter", nct.Fields{"m_AspectRatio": 2.0})
	event := func(calls ...nct.Fields) nct.Fields {
		return nct.Fields{"m_PersistentCalls": nct.Fields{"m_Calls": calls}}
	}
	desk := func(state string, things ...int) nct.Object {
		var l []nct.Fields
		for i, x := range things {
			l = append(l, nct.Fields{"reference": fmt.Sprint("thing", i+1), "uiTargetPosRef": nct.Ref{Thing: x, Part: nct.PartRect}})
		}
		return part("DeskWindow", nct.Fields{"contactTriggerContent": state, "possibleCallbackHooks": l})
	}
	shows := func(state string, thing int) nct.Thing {
		return nct.Thing{Name: state, Parts: []nct.Object{part("GenericOnEnable", nct.Fields{"onEnable": event(nct.Fields{
			"m_Target": nct.Ref{Thing: thing}, "m_MethodName": "SetActive", "m_CallState": 2, "m_Mode": 6, "m_Arguments": nct.Fields{"m_BoolArgument": true}})})}}
	}
	at := func(x, y float32) []float32 { return []float32{x, y, x, y, 0, 0, 30, 30} }
	from := func(low float32) []float32 {
		return append([]float32{0, low}, slices.Concat(slices.Repeat([]float32{1}, 2), make([]float32, 4))...)
	}
	whole := from(0)
	b.Main = []nct.Thing{
		{Name: "watch", Parts: []nct.Object{part("GenericContactSubStateWatcher", nil)}},
		{Name: "link", Parts: []nct.Object{part("GenericMainSceneLinkHandler", nct.Fields{"sceneToLoad": "Yard",
			"onEnded": event(nct.Fields{"m_Target": nct.Ref{Thing: 1, Part: 1}, "m_MethodName": "TryCallFinalContactDecision", "m_CallState": 2, "m_Mode": 5})})}},
	}
	b.Sides = []nct.Scene{{Name: "Yard", Things: []nct.Thing{
		{Name: "desk", Parts: []nct.Object{desk("plain", 5, 6, 7, 8, 13), desk("turned", 12)}},
		shows("plain", 3),
		{Name: "photo", At: whole, Parts: []nct.Object{image(0), shaped}},
		{Name: "half", In: 3, At: from(0.5)},
		{Name: "pond", In: 4, At: at(0.25, 0.5)},
		{Name: "gate", In: 3, At: at(1, 0)},
		{Name: "off it", In: 3, At: at(1.5, 0.5)},
		{Name: "shifted", In: 3, At: []float32{0.5, 0.5, 0.5, 0.5, 40, 0, 30, 30}},
		shows("turned", 10),
		{Name: "frame", At: whole, Parts: []nct.Object{image(1), shaped}},
		// 1.2 frame heights wide and 2 high, turned a quarter to the left,
		// about its middle, it is 2 wide and 1.2 high.
		{Name: "over", In: 10, At: []float32{0.2, -0.5, 0.8, 1.5, 0, 0, 0, 0}, Turn: 90, Parts: []nct.Object{image(2)}},
		{Name: "shed", In: 10, At: at(0.75, 0.8)},
		{Name: "elsewhere", At: at(0.5, 0.5)},
	}}}
	ep := &b.Episodes[1]
	ep.Holder = nct.Fields{"contacts": []nct.Fields{{"reference": "yard", "contactOnStart": nct.Ref{Thing: 1, Part: 1}}}}
	ep.Nodes = ep.Nodes[:1]
	for i, s := range []string{"plain", "turned"} {
		ep.Nodes = append(ep.Nodes, nct.Node{Object: part("CallbackNode", nct.Fields{"flag": "yard~" + s}), Under: 1, To: []int{i + 3}})
	}
	ep.Nodes = append(ep.Nodes, nct.Node{Object: part("ChapterNode", nil), Under: 1})
	g, err := nodechat.Read(open(t, b.FS()))
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{
		fmt.Sprintf("thing1 %d 0 0.25 0.25, thing2 %d 0 1.00 1.00", first, first),
		fmt.Sprintf("thing1 %d 1 0.75 0.25", first+2),
	} {
		var got []string
		for _, s := range g.Episodes[1].Nodes[i+1].Spots {
			got = append(got, fmt.Sprintf("%s %d %d %.2f %.2f", s.Word, g.Media[s.Media].Files[""].Pic.ID, s.Turn, s.X, s.Y))
		}
		if strings.Join(got, ", ") != want {
			t.Errorf("state %d: %q, want %q", i, got, want)
		}
	}
}
