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
