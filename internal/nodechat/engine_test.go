package nodechat

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/storyengine/story"
	"github.com/robdevops/storyengine/story/enginetest"
)

// graph makes an episode: each node's links are given by to, one below
// 0 the other way, counted from 1, and path is its Progress node's.
type graph struct{ ep Episode }

func (g *graph) add(path int, n Node, to ...int) {
	n.Path, n.Who = path-1, n.Who-1
	for _, t := range to {
		n.Links = append(n.Links, Link{max(t, -t) - 1, t < 0})
	}
	for i := range n.Group {
		n.Group[i]--
	}
	n.ID = "n" + string(rune('a'+len(g.ep.Nodes)))
	g.ep.Nodes = append(g.ep.Nodes, n)
}

func (g *graph) done() Episode {
	for i, n := range g.ep.Nodes {
		for _, l := range n.Links {
			g.ep.Nodes[l.To].From = append(g.ep.Nodes[l.To].From, i)
		}
	}
	return g.ep
}

func starts(flag string) Node     { return Node{Kind: Progress, Flag: flag} }
func says(who int, s string) Node { return Node{Kind: Chat, Who: who, Term: s} }
func reply(s string) Node         { return Node{Kind: Reply, Term: s} }

// made is an engine of episodes, whose terms are their texts.
func made(t *testing.T, eps ...Episode) *Engine {
	t.Helper()
	e, err := New(&Game{Episodes: eps, Marks: []string{"[reader]"}, Dates: map[string]int{"[date]": -1, "[date]2": 1},
		People: []Person{{Ref: "al", Name: "Alice"}, {Ref: "bo", Name: "Bob"}}},
		Options{Text: func(s string) (string, bool) { return s, s != "" && !strings.HasPrefix(s, "Scripted/") }, Lang: "en", Now: func() time.Time { return time.Date(2020, 3, 31, 0, 0, 0, 0, time.UTC) }})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// TestSubtitleNames: a subtitle's name is shown where the texts have it,
// and not where it is only the makers' label for the line.
func TestSubtitleNames(t *testing.T) {
	g := graph{}
	g.add(1, starts("a"), 2)
	g.add(1, Node{Kind: Events, Who: 1, Events: []Event{{Kind: EventMedia, Arg: "walk"}}})
	media := []Media{{Ref: "walk", Kind: MediaVideo, Files: map[string]File{"": {Video: "walk", Said: []Said{{Name: "Names/Bob", Term: "Hello there"}, {Name: "12", Term: "Come along"}}}}}}
	texts := map[string]string{"Alice": "Alice", "Names/Bob": "Bob", "Hello there": "Hello there", "Come along": "Come along"}
	e, err := New(&Game{Episodes: []Episode{g.done()}, Media: media, People: []Person{{Ref: "al", Name: "Alice"}}},
		Options{Text: func(s string) (string, bool) { t, ok := texts[s]; return t, ok }})
	if err != nil {
		t.Fatal(err)
	}
	r, err := e.Step(nil, story.EngineStart, nil)
	if want := []string{"**Alice:** [video, not shown here]", "**Bob:** Hello there", "Come along"}; err != nil || !slices.Equal(r.Lines, want) {
		t.Errorf("%q, %v; want %q", r.Lines, err, want)
	}
}

// TestVideos: a video says what it is posted as where it can be shown,
// and that the lines after it are heard in it, unless its language isn't
// the story's.
func TestVideos(t *testing.T) {
	said := []Said{{Name: "Alice", Term: "Hello there", At: 1, To: 2}}
	g := graph{}
	g.add(1, starts("a"), 2)
	g.add(1, Node{Kind: Events, Who: 1, Events: []Event{{Kind: EventMedia, Who: 0, Arg: "walk"}, {Kind: EventMedia, Who: 0, Arg: "both"}, {Kind: EventStory, Who: 0, Arg: "quiet"}}})
	media := []Media{
		{Ref: "walk", Kind: MediaVideo, Files: map[string]File{"en": {Video: "en"}, "de": {Video: "de"}, "": {Video: "en", Said: said}}},
		{Ref: "both", Kind: MediaVideo, Files: map[string]File{"en": {Video: "all"}, "de": {Video: "all"}, "": {Video: "all", Said: said}}},
		{Ref: "quiet", Kind: MediaVideo, Files: map[string]File{"": {Video: "quiet", Packed: true}}},
	}
	for lang, want := range map[string]map[int]story.Video{
		"en": {0: {File: "en", Text: "**Alice:** [video]", Heard: 1}, 2: {File: "all", Text: "**Alice:** [video]", Along: true}, 4: {File: "quiet", Text: "Alice added a video to their profile."}},
		"de": {0: {File: "de", Text: "**Alice:** [video]", Heard: 1}, 2: {File: "all", Text: "**Alice:** [video]", Along: true}, 4: {File: "quiet", Text: "Alice added a video to their profile."}},
		"fr": {0: {File: "en", Text: "**Alice:** [video]", Along: true}, 2: {File: "all", Text: "**Alice:** [video]", Along: true}, 4: {File: "quiet", Text: "Alice added a video to their profile."}},
	} {
		e, err := New(&Game{Episodes: []Episode{g.done()}, Media: media, People: []Person{{Ref: "al", Name: "Alice"}}},
			Options{Text: func(s string) (string, bool) { return s, true }, Lang: lang, Video: func(f File) string { return f.Video }})
		if err != nil {
			t.Fatal(err)
		}
		r, err := e.Step(nil, story.EngineStart, nil)
		if err != nil || !maps.Equal(r.Videos, want) || len(r.Lines) != 5 || r.Lines[0] != "**Alice:** [video, not shown here]" {
			t.Errorf("%s: %q, videos %+v, %v", lang, r.Lines, r.Videos, err)
		}
		if got := e.Videos(); len(got) != 3 || !slices.Contains(got, want[0].File) {
			t.Errorf("%s: its videos %q", lang, got)
		}
	}
}

// TestSounds: a voice message, and a call that is only sound, says what
// it is posted as where its clip can be played, its subtitles read along
// with it; without a reader of clips it is as it was.
func TestSounds(t *testing.T) {
	said := []Said{{Name: "Alice", Term: "Hello there", At: 1, To: 2}}
	g := graph{}
	g.add(1, starts("a"), 2)
	g.add(1, Node{Kind: Events, Who: 1, Events: []Event{{Kind: EventMedia, Who: 0, Arg: "hum"}, {Kind: EventMedia, Who: 0, Arg: "words"}}}, 3)
	g.add(1, Node{Kind: Callback, Flag: "ring"})
	ep := g.done()
	ep.Contacts = map[string]Contact{"ring": {Start: []Call{{Method: "ActivatePhoneCall", Text: "ring"}}}}
	media := []Media{
		{Ref: "hum", Kind: MediaAudio, Files: map[string]File{"": {Sound: Pic{File: "a", ID: 1}}}},
		{Ref: "words", Kind: MediaAudio, Files: map[string]File{"": {Sound: Pic{File: "a", ID: 2}, Said: said}}},
		{Ref: "ring", Kind: MediaAudio, Who: 0, Files: map[string]File{"": {Sound: Pic{File: "a", ID: 3}, Said: said}}},
	}
	for _, plays := range []bool{false, true} {
		o := Options{Text: func(s string) (string, bool) { return s, true }, Lang: "en"}
		var audio map[int]string
		var clips map[int]story.Clip
		var all []string
		if plays {
			o.Sound = func(p Pic) string { return fmt.Sprintf("clip%d", p.ID) }
			audio = map[int]string{0: "clip1", 1: "clip2", 3: "clip3"}
			clips = map[int]story.Clip{0: {Text: "**Alice:** [voice message]"}, 1: {Text: "**Alice:** [voice message]", Along: true}, 3: {Text: "Phone call: Alice", Along: true}}
			all = []string{"clip1", "clip2", "clip3"}
		}
		e, err := New(&Game{Episodes: []Episode{ep}, Media: media, People: []Person{{Ref: "al", Name: "Alice"}}}, o)
		if err != nil {
			t.Fatal(err)
		}
		r, err := e.Step(nil, story.EngineStart, nil)
		want := []string{"**Alice:** [voice message, not played here]", "**Alice:** [voice message, not played here]", "**Alice:** Hello there", "Phone call: Alice (as text)", "**Alice:** Hello there"}
		if err != nil || len(r.Lines) < len(want) || !slices.Equal(r.Lines[:len(want)], want) || !maps.Equal(r.Audio, audio) || !maps.Equal(r.Clips, clips) {
			t.Errorf("plays %t: %q, audio %v, clips %+v, %v", plays, r.Lines, r.Audio, r.Clips, err)
		}
		if _, got := e.Assets(); !slices.Equal(got, all) {
			t.Errorf("plays %t: its sounds %q", plays, got)
		}
	}
}

// played is a play by a script of what is chosen or typed: every line,
// each set of choices as "? a / b", and "! ask".
func played(t *testing.T, e *Engine, script ...string) string {
	t.Helper()
	var out []string
	var b []byte
	target, vars := story.EngineStart, story.Vars{story.ReaderName: "Bob"}
	for range 200 {
		r, err := e.Step(b, target, vars)
		if err != nil {
			t.Fatalf("%v after:\n%s", err, strings.Join(out, "\n"))
		}
		out = append(out, r.Lines...)
		if r.End {
			if r.Place != Ending {
				out = append(out, "ran out")
			}
			break
		}
		b, vars, target = r.State, nil, r.Next
		next := func() string {
			if len(script) == 0 {
				t.Fatalf("no more script after:\n%s", strings.Join(out, "\n"))
			}
			s := script[0]
			script = script[1:]
			return s
		}
		if r.Input != nil {
			out = append(out, "! "+r.Input.Ask)
			target, vars = r.Input.Target, story.Vars{r.Input.Var: next()}
		} else if len(r.Choices) > 0 {
			var l []string
			for _, c := range r.Choices {
				l = append(l, c.Text)
			}
			out = append(out, "? "+strings.Join(l, " / "))
			s := next()
			i := slices.Index(l, s)
			if i < 0 {
				t.Fatalf("no choice %q after:\n%s", s, strings.Join(out, "\n"))
			}
			target = r.Choices[i].Target
		}
	}
	if len(script) > 0 {
		out = append(out, "left: "+strings.Join(script, ", "))
	}
	return strings.Join(out, "\n")
}

func same(t *testing.T, got string, want ...string) {
	t.Helper()
	if w := strings.Join(want, "\n"); got != w {
		t.Errorf("got:\n%s\nwant:\n%s", got, w)
	}
}

// TestLoop: a loop's answers are each offered once, and its other way is
// taken when none is left.
func TestLoop(t *testing.T) {
	var g graph
	g.add(1, starts("a"), 2)
	g.add(1, Node{Kind: Loop, Op: loopStart, Flag: "ask", Group: []int{3, 4}}, -11)
	g.add(1, Node{Kind: Loop, Op: loopBranch, Flag: "", Group: []int{2}}, 5)
	g.add(1, Node{Kind: Loop, Op: loopBranch, Flag: "", Group: []int{2}}, 6)
	g.add(1, reply("Tea?"), 7)
	g.add(1, reply("Cake?"), 8)
	g.add(1, says(1, "Yes, tea."), 9)
	g.add(1, says(1, "No cake."), 10)
	g.add(1, Node{Kind: Loop, Op: loopRewind, Flag: "ask", Group: []int{3}})
	g.add(1, Node{Kind: Loop, Op: loopRewind, Flag: "ask", Group: []int{4}})
	g.add(1, says(1, "That's all."), 12)
	g.add(1, Node{Kind: Chapter})
	e := made(t, g.done())
	same(t, played(t, e, "Cake?", "Tea?"), "? Tea? / Cake?", "**Alice:** No cake.", "? Tea?", "**Alice:** Yes, tea.", "**Alice:** That's all.")
	enginetest.Conformance(t, e, enginetest.Options{Seeds: 5})
}

// TestTyped: a puzzle the story answers wrongly typed words to asks
// again, and can be skipped after a few; one it has no answer to says so
// and can be skipped at once.
func TestTyped(t *testing.T) {
	var g graph
	g.ep.Contacts = map[string]Contact{
		"word": {Class: "Asker", Input: true, Answer: "Teapot", Start: []Call{{Method: "EnableGenericInputContacter"}}},
		"dial": {Start: []Call{{Method: "SetCallTrigger", Text: "555-0100"}}},
		"name": {Start: []Call{{Method: "EnableNameEntering"}}},
	}
	g.add(1, starts("a"), 2)
	g.add(1, Node{Kind: Callback, Flag: "name"}, 3)
	g.add(1, says(1, "Hi [reader]"), 4)
	g.add(1, Node{Kind: Callback, Flag: "word"}, 6, -5)
	g.add(1, says(1, "No."), 4)
	g.add(1, says(1, "Now ring Bob."), 7)
	g.add(1, Node{Kind: Callback, Flag: "dial"}, 8)
	g.add(1, Node{Kind: Chapter})
	e := made(t, g.done())
	same(t, played(t, e, "teapot", "5550199", againText, "555 0100"),
		"**Alice:** Hi Bob", "! "+askAnyText, "**Alice:** Now ring Bob.", "! "+askDialText, wrongText, "? "+againText+" / "+skipText, "! "+askDialText)
	same(t, played(t, e, "a", "b", "c", skipText, "no digits", skipText),
		"**Alice:** Hi Bob", "! "+askAnyText, "**Alice:** No.", "! "+askAnyText, "**Alice:** No.", "! "+askAnyText, "**Alice:** No.",
		"? "+againText+" / "+skipText, "**Alice:** Now ring Bob.", "! "+askDialText, wrongText, "? "+againText+" / "+skipText)
	enginetest.Conformance(t, e, enginetest.Options{Seeds: 5})

	// With no name from the chat program, the story's question is asked.
	r, err := e.Step(nil, story.EngineStart, nil)
	if err != nil || r.Input == nil || e.NameAsked(r.State) != story.AsksName {
		t.Fatalf("%v: %+v", err, r)
	}
	if r, err = e.Step(r.State, r.Input.Target, story.Vars{AnswerVar: " Carol   Ann "}); err != nil || r.Lines[0] != "**Alice:** Hi Carol Ann" {
		t.Errorf("%v: %q", err, r.Lines)
	}
}

// TestPuzzles: a puzzle that can't be played is passed with a line once
// nothing else is left to do; one of things to look at offers each, and
// going on once its count is met.
func TestPuzzles(t *testing.T) {
	var g graph
	g.ep.Contacts = map[string]Contact{"draw": {Class: "GenericContactWatcher", Ref: "x"}, "desk": {Class: "GenericContactSubStateWatcher"}}
	g.add(1, starts("a"), 2)
	g.add(1, Node{Kind: Callback, Flag: "draw"}, 3)
	g.add(1, Node{Kind: Callback, Flag: "desk"}, 4, 5, -8)
	g.add(1, says(1, "A lamp."), 6)
	g.add(1, says(1, "A key."), 7)
	g.add(1, Node{Kind: Condition, Op: condComplexRemember, Flag: "seen", Arg: "+_1"}, 3)
	g.add(1, Node{Kind: Condition, Op: condComplexRemember, Flag: "seen", Arg: "+_1"}, 3)
	g.add(1, Node{Kind: Void, Arg: "seen>0"}, 9)
	g.add(1, Node{Kind: Chapter})
	e := made(t, g.done())
	same(t, played(t, e, lookText+"2", leaveText), puzzleText, "? "+lookText+"1 / "+lookText+"2", "**Alice:** A key.", "? "+lookText+"1 / "+leaveText)
	enginetest.Conformance(t, e, enginetest.Options{Seeds: 5})
}

// TestSoundWords: each of storyengine's own words for a scene's sounds is
// there in every language, with what is put into it.
func TestSoundWords(t *testing.T) {
	all := map[string][]string{"any": anySound, "tape": tapeWords, "quote": quoteWords, "code": codeWords}
	maps.Copy(all, soundWords)
	for k, l := range all {
		if len(l) != len(spotLangs) || slices.Contains(l, "") {
			t.Errorf("%s: %q", k, l)
		}
		for _, w := range l {
			for _, part := range map[string][]string{"tape": {"{0}", "{1}"}, "quote": {"%s"}}[k] {
				if strings.Count(w, part) != 1 {
					t.Errorf("%s: %q", k, w)
				}
			}
		}
	}
}

// TestShows: what a side scene shows is posted in its place: a tape with
// its sound and words, a sound without words as a description. Of several
// views to look at each shows its video as often as asked, the one that
// counts goes on, and so does going on, with all that was left to find.
func TestShows(t *testing.T) {
	var g graph
	g.ep.Contacts = map[string]Contact{"yard": {Class: "GenericContactSubStateWatcher"}}
	views := []int{1, 2, 3}
	g.add(1, starts("a"), 2)
	g.add(1, Node{Kind: Callback, Flag: "yard", Arg: "note", Shows: []int{0, 6, 7, 8}}, 3)
	g.add(1, Node{Kind: Callback, Flag: "yard", Arg: "find", Shows: []int{4}, Views: views, View: 1}, 4)
	g.add(1, Node{Kind: Callback, Flag: "yard", Arg: "more", Shows: []int{5}, Views: views, View: 2}, 5)
	g.add(1, says(1, "Seen it."), 6)
	g.add(1, Node{Kind: Chapter})
	media := []Media{{Kind: MediaAudio, Files: map[string]File{"": {Sound: Pic{File: "a", ID: 1}, Said: []Said{{Name: "Bob", Term: "Hello", To: 1}, {Term: "A door shuts", At: 1, To: 2}}}}}}
	for _, v := range []string{"pond", "gate", "shed", "fox", "owl"} {
		media = append(media, Media{Kind: MediaVideo, Files: map[string]File{"": {Video: v}}})
	}
	known := slices.Sorted(maps.Keys(soundWords))[0]
	media = append(media, Media{Kind: MediaAudio, Clip: known, Files: map[string]File{"": {Sound: Pic{File: "a", ID: 2}}}},
		Media{Kind: MediaAudio, Clip: "unknown", Files: map[string]File{"": {Sound: Pic{File: "a", ID: 3}}}},
		Media{Kind: MediaAudio, Files: map[string]File{"": {Sound: Pic{File: "a", ID: 4}, Said: []Said{{Term: "Good night", To: 1}}}}})
	lines := []string{"[Playing tape 1 of 2]\n[Bob: “Hello”]\n[“A door shuts”]", "[" + soundWords[known][0] + "]", "[A sound]", "[Playing tape 2 of 2]\n[“Good night”]"}
	e, err := New(&Game{Episodes: []Episode{g.done()}, Media: media, People: []Person{{Ref: "al", Name: "Alice"}}},
		Options{Text: func(s string) (string, bool) { return s, true }, Lang: "en", Video: func(f File) string { return f.Video }, Sound: func(Pic) string { return "clip.ogg" }})
	if err != nil {
		t.Fatal(err)
	}
	enginetest.Conformance(t, e, enginetest.Options{Seeds: 5})
	for _, x := range []struct{ picks, want string }{
		{"0 0 1 0 2", "pond | pond | fox | pond | owl"},
		{"3", "fox owl"},
		{"1 3", "fox | owl"},
	} {
		r, err := e.Step(nil, story.EngineStart, nil)
		var got []string
		tell := func() {
			var l []string
			for _, i := range slices.Sorted(maps.Keys(r.Videos)) {
				l = append(l, r.Videos[i].File)
			}
			got = append(got, strings.Join(l, " "))
		}
		if err != nil || !slices.Equal(r.Lines, lines) || len(r.Videos) > 0 || !maps.Equal(r.Audio, map[int]string{0: "clip.ogg", 3: "clip.ogg"}) || len(r.System) != len(lines) {
			t.Fatalf("%q, videos %v, sounds %v, %v", r.Lines, r.Videos, r.Audio, err)
		}
		for _, p := range strings.Fields(x.picks) {
			if v := r.Views; v == nil || len(v.Clips) != 3 || v.Clips[1] != (story.Video{File: "gate", Text: viewText + "2"}) || v.Counts != 1 && v.Counts != 2 {
				t.Fatalf("%s: views %+v", x.picks, v)
			}
			if len(r.Choices) != 4 || r.Choices[1].Text != viewText+"2" || r.Choices[3].Text != leaveText {
				t.Fatalf("%s: choices %+v", x.picks, r.Choices)
			}
			if r, err = e.Step(r.State, r.Choices[p[0]-'0'].Target, nil); err != nil {
				t.Fatal(err)
			}
			tell()
		}
		if strings.Join(got, " | ") != x.want || r.Lines[len(r.Lines)-1] != "**Alice:** Seen it." {
			t.Errorf("%s: %q, then %q", x.picks, got, r.Lines)
		}
	}
}

// TestPick: where one of several things is to be sent, each is a choice by
// its name, a wrong one is answered and isn't offered again, and only the
// right one goes on; after a few wrong ones it can be skipped.
func TestPick(t *testing.T) {
	var g graph
	g.ep.Contacts = map[string]Contact{"desk": {Class: "GenericContactSubStateWatcher"}}
	z := &Pick{Things: []Thing{{Term: "Pond"}, {Term: "Barn", Media: 1}, {Term: "Lane", Media: 2}, {Term: "Gate", Media: 3}, {Term: "Attic", Media: 4}}, Right: 2, Chat: "a"}
	g.add(1, starts("a"), 2)
	g.add(1, Node{Kind: Callback, Flag: "desk", Pick: z}, 3, -4)
	g.add(1, says(1, "That is it."), 5)
	g.add(1, says(1, "Not that one."), 2)
	g.add(1, Node{Kind: Chapter})
	var media []Media
	for i := range 5 {
		media = append(media, Media{Kind: MediaPicture, Who: -1, Files: map[string]File{"": {Pic: Pic{ID: int64(i + 1)}}}})
	}
	media[4] = Media{Kind: MediaStory, Who: -1, Text: "!drawn"} // one the game draws itself
	e, err := New(&Game{Episodes: []Episode{g.done()}, Media: media, People: []Person{{Ref: "al", Name: "Alice"}}},
		Options{Text: func(s string) (string, bool) { return s, len(s) > 0 && !strings.HasPrefix(s, "!") }, Lang: "en", Picture: func(p Pic) string { return fmt.Sprint("p", p.ID) }})
	if err != nil {
		t.Fatal(err)
	}
	enginetest.Conformance(t, e, enginetest.Options{Seeds: 8})
	play := func(picks ...string) (got []string) {
		r, err := e.Step(nil, story.EngineStart, nil)
		for _, p := range picks {
			var names []string
			next := ""
			for _, c := range r.Choices {
				if names = append(names, c.Text); c.Text == p {
					next = c.Target
				}
			}
			if got = append(got, strings.Join(names, " ")); err != nil || next == "" {
				t.Fatalf("%s: %q, %v", p, got, err)
			}
			r, err = e.Step(r.State, next, nil)
			for i, l := range r.Lines {
				if r.Player[i] {
					l = "> " + l
				}
				if p := r.Pictures[i]; p != "" {
					l += "(" + p + ")"
				}
				got = append(got, l)
			}
		}
		return got
	}
	same(t, strings.Join(play("Pond", "Lane"), "\n"), "Attic Barn Gate Lane Pond", "> (p1)", "**Alice:** Not that one.", "Attic Barn Gate Lane", "> (p3)", "**Alice:** That is it.")
	same(t, strings.Join(play("Attic", "Barn", "Gate", skipText), "\n"), "Attic Barn Gate Lane Pond", "> Attic", "**Alice:** Not that one.", "Barn Gate Lane Pond", "> (p2)", "**Alice:** Not that one.",
		"Gate Lane Pond", "> (p4)", "**Alice:** Not that one.", "Lane Pond "+skipText, "> (p3)", "**Alice:** That is it.")
}

// TestScenePictures: a picture that a side scene shows is posted once, as
// the partner's, with what the partner says next as its caption where that
// comes by itself, and apart from it where it is too long for one.
func TestScenePictures(t *testing.T) {
	long := strings.Repeat("so long ", 130) + "a line"
	media := []Media{}
	for i := range 4 {
		media = append(media, Media{Kind: MediaPicture, Who: -1, Files: map[string]File{"": {Pic: Pic{ID: int64(i + 1)}}}})
	}
	var g graph
	g.ep.Contacts = map[string]Contact{"desk": {Class: "GenericContactSubStateWatcher"}}
	at := func(n int) Node { return Node{Kind: Callback, Flag: "desk", Shows: []int{n}} }
	p := starts("a")
	g.add(1, p, 2)
	g.add(1, at(0), 3)
	g.add(1, Node{Kind: Wait}, 4)
	g.add(1, says(1, "The pond."), 5)
	g.add(1, at(1), 6)
	g.add(1, says(1, long), 7)
	g.add(1, at(0), 8) // the first again
	g.add(1, says(1, "As I said."), 9)
	g.add(1, at(2), 10, 15, -16) // two spots to look at, which lead back
	g.add(1, says(1, "It is a barn."), 9)
	g.add(1, says(1, "And that is all."), 12)
	g.add(1, at(3), 13)
	g.add(1, says(2, "Hello from me."), 14)
	g.add(1, Node{Kind: Chapter})
	g.add(1, says(1, "It is an owl."), 9)
	g.add(1, Node{Kind: Void}, 11)
	e, err := New(&Game{Episodes: []Episode{g.done()}, Media: media, People: []Person{{Ref: "al", Name: "Alice"}, {Ref: "bo", Name: "Bob"}}},
		Options{Text: func(s string) (string, bool) { return s, s != "" }, Lang: "en", Picture: func(p Pic) string { return fmt.Sprint("p", p.ID) }})
	if err != nil {
		t.Fatal(err)
	}
	enginetest.Conformance(t, e, enginetest.Options{Seeds: 5})
	var got []string
	r, err := e.Step(nil, story.EngineStart, nil)
	for range 30 {
		if err != nil {
			t.Fatal(err)
		}
		for i, l := range r.Lines {
			if l == "**Alice:** "+long {
				l = "long"
			}
			if p := r.Pictures[i]; p != "" {
				l += "(" + p + ")"
			}
			got = append(got, l)
		}
		if r.End {
			break
		}
		next := r.Next
		if len(r.Choices) > 0 {
			next = r.Choices[0].Target // each spot, then on
		}
		r, err = e.Step(r.State, next, nil)
	}
	same(t, strings.Join(got, "\n"), "**Alice:** The pond.(p1)", "**Alice:**(p2)", "long", "**Alice:** As I said.", "**Alice:**(p3)", "**Alice:** It is a barn.", "**Alice:** It is an owl.", "**Alice:** And that is all.", "**Alice:**(p4)", "**Bob:** Hello from me.")
}

// TestPage: a link that opens a page is posted with the words on it.
func TestPage(t *testing.T) {
	var g graph
	g.add(1, starts("a"), 2)
	g.add(1, Node{Kind: Events, Who: 1, Events: []Event{{Kind: EventMedia, Arg: "page"}}}, 3)
	g.add(1, Node{Kind: Chapter})
	media := []Media{{Ref: "page", Kind: MediaLink, Title: "Garden", Text: "!event_page", Page: []string{"Bob's garden.", "", "Come and see."}}}
	e, err := New(&Game{Episodes: []Episode{g.done()}, Media: media, People: []Person{{Ref: "al", Name: "Alice"}}},
		Options{Text: func(s string) (string, bool) { return s, s != "" }})
	if err != nil {
		t.Fatal(err)
	}
	r, err := e.Step(nil, story.EngineStart, nil)
	if err != nil || len(r.Lines) != 2 || r.Lines[1] != pageText+"Bob's garden. Come and see." {
		t.Errorf("%q, %v", r.Lines, err)
	}
}

// TestChats: chats opened together each wait for an answer, told apart
// by who they are with; the one taken up closes the others.
func TestChats(t *testing.T) {
	var g graph
	g.add(1, starts("al"), 2)
	g.add(1, Node{Kind: Pearl, Op: pearlOpen, Flag: "p", Group: []int{3, 4}})
	g.add(1, Node{Kind: Pearl, Op: pearlBranch, Flag: "p", Group: []int{2}}, 5)
	g.add(1, Node{Kind: Pearl, Op: pearlBranch, Flag: "p", Group: []int{2}}, 9)
	alice, bob := starts("one"), starts("two")
	alice.Props.Partners, bob.Props.Partners = []int{0}, []int{1}
	g.add(5, alice, 6)
	g.add(5, reply("Hello"), 7)
	g.add(5, Node{Kind: Pearl, Op: pearlOccupy, Flag: "p", Group: []int{3}}, 8)
	g.add(5, says(1, "Hello yourself."), 13)
	g.add(9, bob, 10)
	g.add(9, reply("(Wave)"), 11)
	g.add(9, Node{Kind: Pearl, Op: pearlOccupy, Flag: "p", Group: []int{4}}, 12)
	g.add(9, says(2, "I see you."), 13)
	g.add(5, Node{Kind: Chapter})
	e := made(t, g.done())
	same(t, played(t, e, "Bob: (Wave)"), "? Alice: Hello / Bob: (Wave)", "**Bob:** I see you.")
	r, err := e.Step(nil, story.EngineStart, nil)
	if err != nil || r.Choices[0].Reply != "Hello" || r.Choices[1].Reply != "" {
		t.Errorf("%v: %+v", err, r.Choices)
	}
	enginetest.Conformance(t, e, enginetest.Options{Seeds: 5})
}

// TestMarks: what is remembered decides an answer and a branch, a
// renamed character keeps the name in the next episode, and so does the
// reader's.
func TestMarks(t *testing.T) {
	var g graph
	g.ep.Events = map[string][]Call{"unmask": {{Method: "ChangeIngameCharName", Text: "Carol", Who: 0}}}
	g.add(1, starts("a"), 2)
	g.add(1, Node{Kind: Decision}, 3, 4, 5)
	g.add(1, reply("Yes"), 6)
	g.add(1, reply("No"), 7)
	hid := reply("Never seen")
	hid.Props.Ask = &Ask{Op: askIf, Flag: "nothing"}
	g.add(1, hid, 7)
	g.add(1, Node{Kind: Condition, Op: condRemember, Flag: womanFlag}, 7)
	g.add(1, Node{Kind: Events, Events: []Event{{Kind: EventGeneric, Arg: "unmask", Who: -1, Path: -1}}}, 8)
	g.add(1, Node{Kind: Chapter})
	var h graph
	h.add(1, starts("a"), 2)
	h.add(1, Node{Kind: Condition, Op: condIf, Flag: womanFlag}, 3, -4)
	h.add(1, says(1, "{♂}He is [reader]{♀}She is [reader]"), 5)
	h.add(1, says(1, "Neither, [reader]"), 5)
	h.add(1, Node{Kind: Chapter})
	e := made(t, g.done(), h.done())
	same(t, played(t, e, "Yes"), "? Yes / No", "**Carol:** She is Bob")
	same(t, played(t, e, "No"), "? Yes / No", "**Carol:** Neither, Bob")
	enginetest.Conformance(t, e, enginetest.Options{Seeds: 5})
}

// TestCarry: a play goes on exactly between episodes on a changed graph,
// and within one starts the episode again.
func TestCarry(t *testing.T) {
	ep := func(s string) Episode {
		var g graph
		g.add(1, starts("a"), 2)
		g.add(1, reply(s), 3)
		g.add(1, Node{Kind: Chapter})
		return g.done()
	}
	e, f := made(t, ep("Hi"), ep("Bye")), made(t, ep("Hello"), ep("Goodbye"))
	r, err := e.Step(nil, story.EngineStart, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, exact, at, err := f.Carry(r.State); exact || at == nil || at.ID != story.EngineDay(1) || err != nil {
		t.Errorf("mid-episode: %v %+v %v", exact, at, err)
	}
	if _, err := f.Step(r.State, r.Choices[0].Target, nil); !errors.Is(err, story.ErrChanged) {
		t.Errorf("step: %v", err)
	}
	if r, err = e.Step(r.State, r.Choices[0].Target, nil); err != nil {
		t.Fatal(err)
	}
	now, exact, _, err := f.Carry(r.State)
	if !exact || err != nil {
		t.Fatalf("between episodes: %v %v", exact, err)
	}
	if r, err = f.Step(now, story.EngineGo, nil); err != nil || r.Choices[0].Text != "Goodbye" {
		t.Errorf("%v: %+v", err, r)
	}
	// A state that names nodes the graph hasn't is refused.
	var s map[string]any
	if err := json.Unmarshal(r.State, &s); err != nil {
		t.Fatal(err)
	}
	s["l"] = map[string][]int{"x": {99}}
	b, _ := json.Marshal(s)
	if _, err := f.Step(b, r.Choices[0].Target, nil); err == nil {
		t.Error("a broken state is played")
	}
}

// TestClean: a text's emoji, styles, breaks, names and dates.
func TestClean(t *testing.T) {
	m := &machine{e: made(t, func() Episode { var g graph; g.add(1, starts("a")); return g.done() }()), s: &state{N: "Bob"}}
	for in, want := range map[string]string{
		`Hi <b>[reader]</b><br> there`:                   "Hi Bob\nthere",
		`<sprite name="1F600">`:                          "😀",
		`<sprite name="1F600.png"> <sprite name="FE0F">`: "😀 ☹️",
		`<sprite name="zz">Tea`:                          "Tea",
		`Since [date], till [date]2`:                     "Since 02/2020, till 04/2020",
		`<#ff8800>Tea</color> <#1>`:                      "Tea <#1>",
		`Meet <Alice>`:                                   "Meet <Alice>",
	} {
		if got := m.clean(in); got != want {
			t.Errorf("%q: %q, not %q", in, got, want)
		}
	}
	m.e.o.Now = func() time.Time { return time.Date(2020, 4, 1, 0, 0, 0, 0, time.UTC) }
	if got := m.clean("Till [date]2"); got != "Till 05/2020" {
		t.Errorf("a month later: %q", got)
	}
}

// TestCheck: texts and media that are missing, and a chat that stops,
// are told.
func TestCheck(t *testing.T) {
	var g graph
	g.add(1, starts("a"), 2)
	g.add(1, says(1, ""), 3)
	g.add(1, Node{Kind: Events, Events: []Event{{Kind: EventMedia, Arg: "none", Who: 0, Path: -1}}})
	e := made(t, g.done())
	want := []string{"1 messages with no text", "1 events of media that isn't there", "3 of 3 sample plays stop before the end"}
	if got := e.Check(false); !slices.Equal(got, want) {
		t.Errorf("%q", got)
	}
	if _, err := New(&Game{}, Options{}); !errors.Is(err, ErrNoStory) {
		t.Errorf("no episodes: %v", err)
	}
}

// TestRunState: Run keeps its state decoded between steps, so a large
// state costs it far fewer allocations than Step.
func TestRunState(t *testing.T) {
	const flags, waits = 200, 50
	var g graph
	g.add(1, starts("a"), 2)
	for i := range flags {
		n := Node{Kind: Condition, Op: condRemember, Flag: fmt.Sprint(i)}
		g.add(1, n, i+3)
	}
	for i := range waits {
		g.add(1, Node{Kind: Wait, Secs: 60}, flags+i+3)
	}
	g.add(1, Node{Kind: Chapter})
	e := made(t, g.done())
	run := testing.AllocsPerRun(1, func() {
		if r := e.Run(rand.New(rand.NewPCG(1, 0)), checkSteps, nil); r.End != Ending {
			t.Errorf("ends at %q, %v", r.End, r.Err)
		}
	})
	if step := testing.AllocsPerRun(1, func() { played(t, e) }); run*10 > step {
		t.Errorf("%v allocations, %v by Step", run, step)
	}
}

// TestAlbum: the photos of a side scene's pages come at once, the words on
// the pages with the first; one that can't be shown is left out, and with
// no words the photos come alone.
func TestAlbum(t *testing.T) {
	var media []Media
	for i := range 4 {
		media = append(media, Media{Kind: MediaPicture, Who: -1, Files: map[string]File{"": {Pic: Pic{ID: int64(i + 1)}}}})
	}
	var g graph
	g.ep.Contacts = map[string]Contact{"attic": {Class: "GenericContactSubStateWatcher"}}
	g.add(1, starts("a"), 2)
	g.add(1, says(1, "Have a look."), 3)
	g.add(1, Node{Kind: Callback, Flag: "attic", Album: &Album{Photos: []int{0, 1, 2}, Words: []string{"A pond.", "", "A gate."}}}, 4)
	g.add(1, says(1, "And these."), 5)
	g.add(1, Node{Kind: Callback, Flag: "attic", Album: &Album{Photos: []int{2, 3}}}, 6)
	g.add(1, says(1, "Well?"), 7)
	g.add(1, Node{Kind: Chapter})
	e, err := New(&Game{Episodes: []Episode{g.done()}, Media: media, People: []Person{{Ref: "al", Name: "Alice"}}},
		Options{Text: func(s string) (string, bool) { return s, s != "" }, Picture: func(p Pic) string {
			if p.ID == 2 {
				return ""
			}
			return fmt.Sprint("p", p.ID)
		}})
	if err != nil {
		t.Fatal(err)
	}
	enginetest.Conformance(t, e, enginetest.Options{Seeds: 3})
	r, err := e.Step(nil, story.EngineStart, nil)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for i, l := range r.Lines {
		if w, _ := story.SpansWait(r.Waits[i]); r.Pictures[i] != "" {
			l += fmt.Sprint("(", r.Pictures[i], ", ", w, ", ", r.System[i], ")")
		}
		got = append(got, l)
	}
	same(t, strings.Join(got, "\n"), "**Alice:** Have a look.", "A pond.\nA gate.(p1, 0s, true)", "(p3, 0s, false)",
		"**Alice:** And these.", "(p3, 0s, false)", "(p4, 0s, false)", "**Alice:** Well?")
}
