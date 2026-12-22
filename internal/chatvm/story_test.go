package chatvm_test

import (
	"slices"
	"testing"

	"github.com/robdevops/storyengine/internal/chatvm"
	"github.com/robdevops/storyengine/internal/chatvm/chatvmtest"
	"github.com/robdevops/storyengine/internal/clrvm"
)

// TestStory: the story's chapters are the ones the loader adds, in its
// order, that end; with no loader, every chapter that ends.
func TestStory(t *testing.T) {
	g := chatvmtest.Build(t, chatvmtest.Options{Loader: true}).G
	if len(g.Code.Chapters) != 3 {
		t.Fatalf("%d chapters", len(g.Code.Chapters))
	}
	if got := g.Story(); !slices.Equal(got, []int{1, 0}) {
		t.Errorf("story %v", got)
	}
	if got := chatvmtest.Build(t, chatvmtest.Options{}).G.Story(); !slices.Equal(got, []int{0, 1}) {
		t.Errorf("story with no loader %v", got)
	}
}

// TestTitles: the titles are the one int-to-string switch's results
// that are all numbers.
func TestTitles(t *testing.T) {
	g := chatvmtest.Build(t, chatvmtest.Options{Years: true}).G
	if got := g.Titles(2); !slices.Equal(got, []string{"2001", "2002"}) {
		t.Errorf("titles %q", got)
	}
	if got := g.Titles(4); got != nil {
		t.Errorf("titles past the switch %q", got)
	}
	if got := chatvmtest.Build(t, chatvmtest.Options{}).G.Titles(2); got != nil {
		t.Errorf("titles with no years %q", got)
	}
}

// TestSites: each choice, played or suspended, is at one of its
// chapter's sites, and each site is another place.
func TestSites(t *testing.T) {
	g := chatvmtest.Build(t, chatvmtest.Options{}).G
	for i := range g.Code.Chapters {
		sites := g.Sites(i)
		if len(sites) != g.Code.Chapters[i].Waits || len(sites) == 0 {
			t.Errorf("chapter %d: %d sites, %d waits", i, len(sites), g.Code.Chapters[i].Waits)
		}
		m := chatvm.New(g)
		if err := m.Run(i, i+1, chatvm.Replay([]int{1})); err != nil {
			t.Fatal(err)
		}
		for _, e := range m.Events {
			if e.Kind == "choice" && !slices.Contains(sites, e.Site) {
				t.Errorf("chapter %d: a choice at no site", i)
			}
		}
		_, sp, err := chatvm.Play(g, chatvm.State{Prefs: chatvm.Prefs{}, Chapter: i, Number: i + 1})
		if err != nil || sp == nil || !slices.Contains(sites, sp.Site) || sp.Site == (clrvm.Caller{}) {
			t.Errorf("chapter %d: suspended %v at no site (%v)", i, sp, err)
		}
	}
}
