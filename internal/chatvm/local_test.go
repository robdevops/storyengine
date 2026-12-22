//go:build local

package chatvm_test

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/storyengine/internal/chatcode"
	"github.com/robdevops/storyengine/internal/chatvm"
	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/clrvm"
)

// localGame is the chat game of the package STORYENGINE_LOCAL_PACKAGE
// names, a zip of a Unity game, read in memory.
func localGame(t *testing.T) *chatvm.Game {
	t.Helper()
	pkg := os.Getenv("STORYENGINE_LOCAL_PACKAGE")
	if pkg == "" {
		t.Skip("STORYENGINE_LOCAL_PACKAGE not set")
	}
	data, err := os.ReadFile(pkg)
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range z.File {
		if !strings.HasSuffix(f.Name, "Managed/Assembly-CSharp.dll") {
			continue
		}
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			t.Fatal(err)
		}
		a, err := clr.Read(b)
		if err != nil {
			t.Fatal(err)
		}
		var d clr.Domain
		if err := d.Add(a); err != nil {
			t.Fatal(err)
		}
		cg, ok := chatcode.Find(a, &d)
		if !ok {
			t.Skip("no chat game")
		}
		g, err := chatvm.Find(a, cg)
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	t.Skip("no game scripts")
	return nil
}

// TestLocalPlay: every chapter of the local game, bar one, plays to
// its end, choosing 1, 2, 3 in a cycle; any failure is logged. Replays
// that resume after each choice match the full run and are quick.
// Counts and times only.
func TestLocalPlay(t *testing.T) {
	g := localGame(t)
	var slowest time.Duration
	resumes, played := 0, 0
	for i := range g.Code.Chapters {
		m := chatvm.New(g)
		n := 0
		err := m.Run(i, i+1, func([3]string) (int, error) { n++; return 1 + n%3, nil })
		if errors.Is(err, chatvm.ErrBudget) {
			t.Fatalf("chapter %d: %v", i, err)
		}
		if err != nil {
			t.Logf("chapter %d fails after %d events: %v", i, len(m.Events), err)
			continue
		}
		played++
		var answers []int
		for k := 1; k <= n; k++ {
			answers = append(answers, 1+k%3)
		}
		s := chatvm.State{Prefs: chatvm.Prefs{}, Chapter: i, Number: i + 1}
		for {
			start := time.Now()
			r, sp, err := chatvm.Play(g, s)
			if d := time.Since(start); d > slowest {
				slowest = d
			}
			resumes++
			if err != nil {
				t.Fatalf("chapter %d, %d answers: %v", i, len(s.Answers), err)
			}
			if sp == nil {
				if len(r.Events) != len(m.Events) {
					t.Errorf("chapter %d: %d events replayed, %d played", i, len(r.Events), len(m.Events))
				}
				for k := range r.Events {
					if r.Events[k].T != m.Events[k].T || r.Events[k].String() != m.Events[k].String() {
						t.Errorf("chapter %d: event %d differs", i, k)
						break
					}
				}
				break
			}
			if len(s.Answers) >= len(answers) {
				t.Fatalf("chapter %d: asked more on replay", i)
			}
			s.Answers = append(s.Answers, answers[len(s.Answers)])
		}
		t.Logf("chapter %d: %d events, %d choices, %d ms, %d steps", i, len(m.Events), n, m.Now(), m.Steps())
	}
	t.Logf("%d of %d chapters played; %d replays, the slowest %v", played, len(g.Code.Chapters), resumes, slowest)
	if played < len(g.Code.Chapters)-1 {
		t.Errorf("only %d chapters play", played)
	}
	if slowest > time.Second {
		t.Errorf("a replay takes %v", slowest)
	}
}

// TestLocalStory: the local game's story chapters, their titles and
// choice sites, and that each choice played is at one of its chapter's
// sites. Counts only.
func TestLocalStory(t *testing.T) {
	g := localGame(t)
	order := g.Story()
	titles := g.Titles(len(order))
	t.Logf("%d story chapters of %d; %d titles", len(order), len(g.Code.Chapters), len(titles))
	if len(order) == 0 || len(titles) != len(order) {
		t.Fatalf("%d chapters, %d titles", len(order), len(titles))
	}
	for _, i := range order {
		sites := map[clrvm.Caller]bool{}
		for _, s := range g.Sites(i) {
			sites[s] = true
		}
		if len(sites) != g.Code.Chapters[i].Waits {
			t.Errorf("chapter %d: %d sites, %d waits", i, len(sites), g.Code.Chapters[i].Waits)
		}
		m := chatvm.New(g)
		n := 0
		if err := m.Run(i, i+1, func([3]string) (int, error) { n++; return 1 + n%3, nil }); err != nil {
			t.Fatalf("chapter %d: %v", i, err)
		}
		at, off := 0, 0
		for _, e := range m.Events {
			if e.Kind != "choice" {
				continue
			}
			if sites[e.Site] {
				at++
			} else {
				off++
			}
		}
		t.Logf("chapter %d: %d sites; %d choices at one, %d not", i, len(sites), at, off)
		if off > 0 {
			t.Errorf("chapter %d: %d choices at no site", i, off)
		}
	}
}
