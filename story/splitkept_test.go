package story

import (
	"fmt"
	"slices"
	"sync"
	"testing"
)

// splitBodies are bodies of every shape split knows: macros, links,
// a <<choice>> around a link, a broken link, a stray ">>", verbatim text.
var splitBodies = []string{
	"",
	"Alice waits.",
	"Hi, Bob.\n<<set $a to 1>>[[Go|Next]] | [[Stay]]\n",
	"<<choice [[Run|Away]]>> | <<choice [[Hide|Here]]>>",
	"[[Yes|A]]>> after\n<<choice [[No|B]]",
	"[[[[Go|A]] and [[Go|[[B]]",
	"\x02<<not a macro>> [[nor a link]]\x03 then [[C]]",
	"<<if $a is 1>>Alice.<<else>>Bob.<<endif>>",
}

// The pieces split keeps are the pieces it finds afresh, every time;
// a caller that changes its pieces changes no other caller's.
func TestSplitKeptCopies(t *testing.T) {
	for _, body := range splitBodies {
		want := splitBody(body)
		got := split(body)
		if !slices.Equal(got, want) {
			t.Fatalf("%q: %+v, want %+v", body, got, want)
		}
		for i := range got {
			got[i].text, got[i].kind = "changed", "text"
		}
		_ = append(got[:0], piece{kind: "macro", text: "changed"})
		if again := split(body); !slices.Equal(again, want) {
			t.Errorf("%q after a change: %+v, want %+v", body, again, want)
		}
		if shared := splitShared(body); !slices.Equal(shared, want) {
			t.Errorf("%q shared after a change: %+v, want %+v", body, shared, want)
		}
	}
}

// Many readers at once see the same pieces (run with -race).
func TestSplitKeptConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			for i := range 200 {
				body := splitBodies[(g+i)%len(splitBodies)] + fmt.Sprintf(" [[P%d]]", i%17)
				if got, want := split(body), splitBody(body); !slices.Equal(got, want) {
					t.Errorf("%q: %+v, want %+v", body, got, want)
					return
				}
			}
		})
	}
	wg.Wait()
}

// Once full, split starts again, and its pieces are still right.
func TestSplitKeptFull(t *testing.T) {
	m := splitMemo.Load()
	m.bytes.Add(splitMemoBytes)
	body := "Bob is full. [[Next]]"
	if got, want := split(body), splitBody(body); !slices.Equal(got, want) {
		t.Errorf("full: %+v, want %+v", got, want)
	}
	if splitMemo.Load() == m {
		t.Error("a full memo was kept")
	}
	if got, want := split(body), splitBody(body); !slices.Equal(got, want) {
		t.Errorf("after: %+v, want %+v", got, want)
	}
}

// A passage edited after its body was split, as a fix edits one, has the
// links of its new body.
func TestSplitKeptEditedBody(t *testing.T) {
	s := parse(t, ":: Start\nAlice.\n[[Go|Bob]]\n\n:: Bob\nBob.\n[[Start]]\n\n:: Carol\nCarol.\n")
	if e := s.Endings(); len(e) != 0 {
		t.Fatalf("endings %q", e)
	}
	s.Passages["Bob"].Body = "Bob.\n[[Carol]]\n"
	if e := s.Endings(); !slices.Equal(e, []string{"Carol"}) {
		t.Errorf("after the edit: endings %q", e)
	}
}

// Endings from one walk is what it was when it worked out each passage's
// links again: with an end marker, joined choices, an ending StoryEndings
// lists and a passage only shown with <<display>>.
func TestEndingsFromWalk(t *testing.T) {
	for _, src := range []string{
		":: StoryEndings\n[[Gone]]\n\n:: Start\n[[A]] | [[Gone]]\n\n:: A\nAlice.\n<<display \"Shown\">>\n\n:: Shown\n[[B]]\n\n:: B\nBob.\n\n:: Gone\n[[Start]]\n",
		":: StoryEndMarker\nTHE END\n\n:: Start\n[[A]]\n\n:: A\nAlice.\nTHE END\n[[Start]]\n\n:: B\nBob.\n",
		":: StorySettings\nchoices: joined\n\n:: Start\n[[A]] | [[B]]\nmore [[C]]\n\n:: A\nAlice.\n\n:: B\n[[Start]]\n\n:: C\nCarol.\n",
	} {
		s := parse(t, src)
		reach, _ := s.reach()
		var want []string
		for _, name := range s.Order {
			if special[name] || !reach[name] {
				continue
			}
			if _, end := s.Ending(name); end || s.ends(s.Passages[name].Body) {
				want = append(want, name)
			}
		}
		if got := s.Endings(); !slices.Equal(got, want) {
			t.Errorf("%q: endings %q, want %q", src, got, want)
		}
		w := s.walk()
		if got := s.endingsIn(w); !slices.Equal(got, want) {
			t.Errorf("%q: endingsIn %q, want %q", src, got, want)
		}
	}
}
