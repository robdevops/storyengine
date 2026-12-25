package nodechat_test

import (
	"errors"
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
