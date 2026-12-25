package main

import (
	"encoding/base64"
	"errors"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/robdevops/storyengine/story"
)

// fakeMap is a story's map for the server's tests: it shows a marker for
// each of marks's places, "var=value", once unlock, if set, has been
// played. Its picture is its key's bytes, after a PNG's signature, drawn
// once gate, if set, is closed, or never, with fail.
type fakeMap struct {
	vars   []string
	marks  []string
	unlock string
	gate   chan struct{}
	fail   bool

	mu    sync.Mutex
	drawn int
}

func (f *fakeMap) look(vars story.Vars, visits story.Visits) (bool, []string) {
	if f.unlock != "" && visits[f.unlock] == 0 {
		return false, nil
	}
	var out []string
	for _, n := range f.vars {
		if x, ok := vars[n]; ok && slices.Contains(f.marks, n+"="+varText(x)) {
			out = append(out, n+"="+varText(x))
		}
	}
	slices.Sort(out)
	return true, out
}

func (f *fakeMap) key(vars story.Vars) string {
	var parts []string
	for _, n := range f.vars {
		if x, ok := vars[n]; ok {
			parts = append(parts, n+"="+varText(x))
		}
	}
	return strings.Join(parts, ",")
}

func (f *fakeMap) render(vars story.Vars) ([]byte, string, error) {
	if f.gate != nil {
		<-f.gate
	}
	f.mu.Lock()
	f.drawn++
	f.mu.Unlock()
	if f.fail {
		return nil, "", errors.New("no picture")
	}
	return []byte("\x89PNG " + f.key(vars)), "image/png", nil
}

// gardenStory is the maps' test story: the map opens at the gate, and
// Alice and Bob move about the garden; Bob's "path" has no marker.
const gardenStory = `:: StoryTitle
Garden Map

:: StoryCheckpoints
[[Through the Gate|Gate]]

:: Start
<<set $alice = "home">>
Alice wakes up.
<<choice [[Walk out|Garden]]>>

:: Garden
<<set $alice = "garden">><<set $bob = "path">>
Alice is in the garden.
Bob waves.
<<choice [[Open the gate|Gate]]>>

:: Gate
<<set $alice = "gate">>
Alice opens the gate.
Which way?
<<choice [[Shed|Shed]]>> | <<choice [[Pond|Pond]]>>

:: Shed
<<set $alice = "shed">><<set $bob = "shed">>
They meet at the shed.
<<choice [[Pond|Pond]]>> | <<choice [[Bob goes on|Bob]]>>

:: Pond
<<set $alice = "pond">>
Alice sits by the pond.
<<choice [[Shed|Shed]]>> | <<choice [[Home|End]]>>

:: Bob
<<set $bob = "pond">>
Bob walks to the pond.
<<choice [[Home|End]]>>

:: End
Bye.
`

// gardenMarks is gardenStory's places with a marker.
var gardenMarks = []string{"alice=home", "alice=garden", "alice=gate", "alice=shed", "alice=pond", "bob=shed", "bob=pond"}

// mapRig is a rig with gardenStory as "garden", its map f.
func mapRig(t *testing.T, f *fakeMap) *rig {
	r := newRig(t, nil)
	writeStory(t, filepath.Join(r.dir, "stories"), "garden", gardenStory)
	r.restart(nil)
	r.setMap(f)
	return r
}

// setMap makes f garden's map.
func (r *rig) setMap(f *fakeMap) {
	r.s.mu.Lock()
	r.s.stories["garden"].Map = f
	r.s.mu.Unlock()
}

// mapStep picks n, if it isn't 0, lets the map's drawing finish, and
// gives the story a minute: what it posted, each a text or, for a
// picture alone, "🗺 " and its key.
func (r *rig) mapStep(n string) []string {
	r.t.Helper()
	if n != "" {
		if got := r.pick(n, aliceDM, alice); got != "" {
			r.t.Fatalf("pick %s: %q", n, got)
		}
	}
	r.s.mapRenders.Wait()
	r.clock.advance(time.Minute)
	var out []string
	for _, o := range r.ops() {
		switch {
		case o.Op != "post":
		case len(o.Images) == 1 && o.Text == "":
			b := o.Images[0].Data
			out = append(out, "🗺 "+decoded(r.t, b)[len("\x89PNG "):])
		default:
			out = append(out, o.Text)
		}
	}
	return out
}

// decoded is base64 b's bytes, as text.
func decoded(t *testing.T, b string) string {
	t.Helper()
	img, err := base64.StdEncoding.DecodeString(b)
	if err != nil {
		t.Fatal(err)
	}
	return string(img)
}

// mapAnswer is /story map's answer: its text, or "🗺 " and the key of
// its picture.
func (r *rig) mapAnswer() string {
	r.t.Helper()
	res := r.story("map", aliceDM, alice, false)
	if len(res.Content) == 1 && res.Content[0].Type == "image" {
		if res.Content[0].MimeType != "image/png" {
			r.t.Errorf("the map's type %q", res.Content[0].MimeType)
		}
		return "🗺 " + decoded(r.t, res.Content[0].Data)[len("\x89PNG "):]
	}
	return words(res)
}

const unlocked = "_[command unlocked: /story map]_"

// TestMapPosts: a story's map is posted as its unlock passage is played,
// after the line saying /story map is open, before the question; then
// each time Alice or Bob comes to a place not posted yet, never for a
// place with no marker; /story map shows it as it is.
func TestMapPosts(t *testing.T) {
	f := &fakeMap{vars: []string{"alice", "bob"}, marks: gardenMarks, unlock: "Gate"}
	r := mapRig(t, f)
	if got := r.mapAnswer(); got != "_[No story is on. /story lists them.]_" {
		t.Errorf("/story map with no story: %q", got)
	}
	r.story("test", aliceDM, alice, false)
	if got := r.mapAnswer(); got != "This story has no map." {
		t.Errorf("/story map in a story with none: %q", got)
	}
	r.story("garden", aliceDM, alice, false)
	if got := r.mapStep(""); !slices.Equal(got, []string{"Alice wakes up.\n\na. _Walk out_"}) {
		t.Fatalf("start %q", got)
	}
	if got := r.mapAnswer(); got != "The map isn't available yet." {
		t.Errorf("/story map before it opens: %q", got)
	}
	if got := r.mapStep("1"); !slices.Equal(got, []string{"Alice is in the garden.", "Bob waves.\n\na. _Open the gate_"}) {
		t.Fatalf("the garden %q", got)
	}
	steps := []struct {
		pick string
		want []string
	}{
		{"1", []string{"Alice opens the gate.", unlocked, "🗺 alice=gate,bob=path", "Which way?\n\na. _Shed_\nb. _Pond_"}},
		{"1", []string{"🗺 alice=shed,bob=shed", "They meet at the shed.\n\na. _Pond_\nb. _Bob goes on_"}},
		{"1", []string{"🗺 alice=pond,bob=shed", "Alice sits by the pond.\n\na. _Shed_\nb. _Home_"}},
		{"1", []string{"They meet at the shed.\n\na. _Pond_\nb. _Bob goes on_"}}, // both at places posted
		{"2", []string{"🗺 alice=shed,bob=pond", "Bob walks to the pond.\n\na. _Home_"}},
	}
	for i, s := range steps {
		if got := r.mapStep(s.pick); !slices.Equal(got, s.want) {
			t.Fatalf("step %d: %q, want %q", i, got, s.want)
		}
	}
	if got := r.mapAnswer(); got != "🗺 alice=shed,bob=pond" {
		t.Errorf("/story map %q", got)
	}
	r.s.mu.Lock()
	m := *r.s.chats[aliceDM].Map
	r.s.mu.Unlock()
	if want := []string{"alice=gate", "alice=pond", "alice=shed", "bob=pond", "bob=shed"}; m.Story != "garden" || !m.Open || !slices.Equal(m.Seen, want) {
		t.Errorf("the map's state %+v", m)
	}
	if strings.Contains(r.logs.String(), "alice=") {
		t.Errorf("a place reached the log:\n%s", r.logs)
	}
}

// playGarden plays r's garden from its start to its ending, by way of
// the gate, the shed and the pond; what it posted, from the gate on.
func (r *rig) playGarden() []string {
	r.t.Helper()
	r.story("garden", aliceDM, alice, false)
	r.mapStep("")
	r.mapStep("1")
	var out []string
	for _, n := range []string{"1", "1", "1", "1", "2", "1"} {
		out = append(out, r.mapStep(n)...)
	}
	return out
}

// TestMapRewind: a rewind starts the map afresh, as /story restart and
// another story do: the unlock line and the map are posted again, and
// one to before the map opened shuts /story map again; a line still to
// post when the play is replaced is posted by the new one; the state
// survives a restart of the engine, and one saved before maps loads.
func TestMapRewind(t *testing.T) {
	f := &fakeMap{vars: []string{"alice", "bob"}, marks: gardenMarks, unlock: "Gate"}
	r := mapRig(t, f)
	if got := r.playGarden(); !slices.Contains(got, unlocked) || len(slices.DeleteFunc(slices.Clone(got), func(s string) bool { return !strings.HasPrefix(s, "🗺") })) != 4 {
		t.Fatalf("the first play %q", got)
	}
	// Back to the gate: the unlock line and the map again.
	gate := []string{"Alice opens the gate.", unlocked, "🗺 alice=gate,bob=path", "Which way?\n\na. _Shed_\nb. _Pond_"}
	if got := words(r.story("rewind through the gate", aliceDM, alice, false)); got != "⏪ Through the Gate" {
		t.Fatalf("rewind %q", got)
	}
	if got := r.mapStep(""); !slices.Equal(got, gate) {
		t.Errorf("the gate again %q", got)
	}
	// Back to the start: the map shut, and posted again at the gate.
	if got := words(r.story("rewind start of story", aliceDM, alice, false)); got != "🔄 Garden Map" {
		t.Fatalf("rewind to the start %q", got)
	}
	r.mapStep("")
	if got := r.mapAnswer(); got != "The map isn't available yet." {
		t.Errorf("/story map after a rewind to the start: %q", got)
	}
	r.mapStep("1")
	if got := r.mapStep("1"); !slices.Equal(got, gate) {
		t.Errorf("the gate after a rewind to the start %q", got)
	}
	if got := r.mapAnswer(); got != "🗺 alice=gate,bob=path" {
		t.Errorf("/story map at the gate %q", got)
	}
	// The state, saved and loaded.
	r.restart(nil)
	r.setMap(f)
	r.s.mu.Lock()
	m := r.s.chats[aliceDM].Map
	r.s.mu.Unlock()
	if m == nil || !m.Open || !slices.Equal(m.Seen, []string{"alice=gate"}) {
		t.Fatalf("the map's state after a restart %+v", m)
	}
	// A restart: all again; the unlock line, while still to post, not
	// noted as posted, so the rewind that replaces it posts it too.
	if got := words(r.story("restart", aliceDM, alice, false)); got != "🔄 Garden Map" {
		t.Fatalf("restart %q", got)
	}
	r.mapStep("")
	r.mapStep("1")
	if got := r.pick("1", aliceDM, alice); got != "" {
		t.Fatal(got)
	}
	r.s.mapRenders.Wait()
	r.clock.advance(3 * time.Second) // the gate's first line, no more
	r.s.mu.Lock()
	m = r.s.chats[aliceDM].Map
	r.s.mu.Unlock()
	if m != nil {
		t.Errorf("a fresh start's map, before its lines: %+v", m)
	}
	r.ops()
	r.story("rewind through the gate", aliceDM, alice, false)
	if got := r.mapStep(""); !slices.Equal(got, gate) {
		t.Errorf("the gate after a rewind that dropped its lines %q", got)
	}
	// Another story, then this one: afresh.
	r.story("test", aliceDM, alice, false)
	r.mapStep("")
	r.s.mu.Lock()
	m = r.s.chats[aliceDM].Map
	r.s.mu.Unlock()
	if m != nil {
		t.Errorf("another story's map state %+v", m)
	}
	if got := r.playGarden(); !slices.Contains(got, unlocked) {
		t.Errorf("garden after another story %q", got)
	}
	// A state saved before maps.
	r.s.mu.Lock()
	r.s.chats[aliceDM].Map = nil
	r.s.mu.Unlock()
	r.restart(nil)
	if r.s.chats[aliceDM] == nil || r.s.chats[aliceDM].Map != nil {
		t.Errorf("a state with no map: %+v", r.s.chats[aliceDM])
	}
}

// TestMapOpenRewind: with a map open from the start, a rewind posts the
// map again but not the unlock line, as the map was open where it goes
// back to; a rewind to the start, where the map opens, posts both.
func TestMapOpenRewind(t *testing.T) {
	f := &fakeMap{vars: []string{"alice", "bob"}, marks: gardenMarks}
	r := mapRig(t, f)
	if got := r.playGarden(); !slices.Contains(got, "Bye.") {
		t.Fatalf("the first play %q", got)
	}
	if got := words(r.story("rewind through the gate", aliceDM, alice, false)); got != "⏪ Through the Gate" {
		t.Fatalf("rewind %q", got)
	}
	if got := r.mapStep(""); !slices.Equal(got, []string{"Alice opens the gate.", "🗺 alice=gate,bob=path", "Which way?\n\na. _Shed_\nb. _Pond_"}) {
		t.Errorf("the gate again %q", got)
	}
	if got := words(r.story("rewind start of story", aliceDM, alice, false)); got != "🔄 Garden Map" {
		t.Fatalf("rewind to the start %q", got)
	}
	if got := r.mapStep(""); !slices.Contains(got, unlocked) || !slices.ContainsFunc(got, func(s string) bool { return strings.HasPrefix(s, "🗺") }) {
		t.Errorf("the start again %q", got)
	}
}

// TestMapPastChoice: changing a past choice starts the map afresh, as a
// rewind does: the map is posted again with the passage chosen, but not
// the unlock line, as the map was open there already.
func TestMapPastChoice(t *testing.T) {
	f := &fakeMap{vars: []string{"alice", "bob"}, marks: gardenMarks}
	r := mapRig(t, f)
	r.story("garden", aliceDM, alice, true) // a past choice is a button's
	for _, n := range []string{"", "1", "1", "1", "1", "1", "2", "1"} {
		r.mapStep(n)
	}
	r.s.mu.Lock()
	ch := r.s.chats[aliceDM]
	i := slices.IndexFunc(ch.Asked, func(a asked) bool { return a.Passage == "Gate" })
	a := ch.Asked[i]
	r.s.mu.Unlock()
	if got := r.press(choiceData(a.Run, a.Step, 2), aliceDM, alice); got != "" {
		t.Fatalf("a past choice %q", got)
	}
	if got := r.mapStep(""); !slices.Equal(got, []string{"⏪ _Back to here:_ ✓ Pond", "🗺 alice=pond,bob=path", "Alice sits by the pond."}) {
		t.Errorf("after a past choice %q", got)
	}
}

// TestMapDrawing: the map's line waits for a slow drawing, the question
// after it; a drawing that fails, or takes too long, posts nothing and
// is logged, and the story goes on. Fast mode posts maps too.
func TestMapDrawing(t *testing.T) {
	f := &fakeMap{vars: []string{"alice", "bob"}, marks: gardenMarks, gate: make(chan struct{})}
	r := mapRig(t, f)
	r.story("garden", aliceDM, alice, false)
	r.clock.advance(5 * time.Second)
	if got := r.posts(); !slices.Equal(got, []string{unlocked}) {
		t.Fatalf("posts before the map is drawn: %q", got)
	}
	close(f.gate)
	if got := r.mapStep(""); !slices.Equal(got, []string{"🗺 alice=home", "Alice wakes up.\n\na. _Walk out_"}) {
		t.Fatalf("a slow map %q", got)
	}
	// Too long: the story goes on without it.
	f.gate = make(chan struct{})
	r.pick("1", aliceDM, alice)
	r.clock.advance(time.Minute)
	if got := r.posts(); !slices.Equal(got, []string{"Alice is in the garden.", "Bob waves.\n\na. _Open the gate_"}) {
		t.Errorf("a map that takes too long %q", got)
	}
	close(f.gate)
	r.s.mapRenders.Wait()
	if !strings.Contains(r.logs.String(), "story garden: its map took too long to draw") {
		t.Errorf("no log of the map too slow:\n%s", r.logs)
	}
	// Failing.
	f.gate, f.fail = nil, true
	if got := r.mapStep("1"); !slices.Equal(got, []string{"Alice opens the gate.", "Which way?\n\na. _Shed_\nb. _Pond_"}) {
		t.Errorf("a map that can't be drawn %q", got)
	}
	if got := r.mapAnswer(); got != "The map can't be drawn right now." {
		t.Errorf("/story map that can't be drawn %q", got)
	}
	if !strings.Contains(r.logs.String(), "story garden: its map can't be drawn") {
		t.Errorf("no log of the failed map:\n%s", r.logs)
	}
	// Fast mode, once an ending is reached.
	f.fail = false
	for _, n := range []string{"2", "2"} {
		r.mapStep(n)
	}
	r.story("fast", aliceDM, alice, false)
	r.story("restart", aliceDM, alice, false)
	if got := r.mapStep(""); !slices.Equal(got, []string{unlocked, "🗺 alice=home", "Alice wakes up.\n\na. _Walk out_"}) {
		t.Errorf("fast mode %q", got)
	}
}

// TestMapUnlockFirst: the unlock line, when it opens a passage, shows no
// "typing…" before it, as anywhere else.
func TestMapUnlockFirst(t *testing.T) {
	r := mapRig(t, &fakeMap{vars: []string{"alice", "bob"}, marks: gardenMarks})
	r.story("garden", aliceDM, alice, false)
	r.s.mapRenders.Wait()
	var posts []string
	for i := 0; i < 600 && !slices.Contains(posts, unlocked); i++ {
		r.clock.advance(100 * time.Millisecond)
		for _, o := range r.ops() {
			if o.Op == "post" && o.Text != "" {
				posts = append(posts, o.Text)
			}
		}
		if !slices.Contains(posts, unlocked) && r.typing > 0 {
			t.Fatalf("typing before the unlock line, after %q", posts)
		}
	}
	if !slices.Equal(posts, []string{unlocked}) {
		t.Fatalf("posted %q", posts)
	}
	if got := r.mapStep(""); !slices.Equal(got, []string{"🗺 alice=home", "Alice wakes up.\n\na. _Walk out_"}) {
		t.Errorf("then %q", got)
	}
}

// TestMapFull: once maxSeen places are kept, the map is posted no more,
// rather than after every passage.
func TestMapFull(t *testing.T) {
	r := mapRig(t, &fakeMap{vars: []string{"alice", "bob"}, marks: gardenMarks})
	m := &mapState{Story: "garden", Open: true}
	for i := range maxSeen {
		m.Seen = append(m.Seen, "alice=z"+strconv.Itoa(1000+i))
	}
	p := &play{Story: "garden", Vars: story.Vars{"alice": "pond"}, Lines: []string{"Alice sits by the pond."}}
	r.s.mu.Lock()
	full := r.s.mapLinesLocked(r.s.stories["garden"], p, m)
	m.Seen = m.Seen[1:]
	room := r.s.mapLinesLocked(r.s.stories["garden"], p, m)
	r.s.mu.Unlock()
	r.s.mapRenders.Wait()
	if !slices.Equal(full, p.Lines) {
		t.Errorf("full: %q", full)
	}
	if !slices.Equal(room, []string{p.Lines[0], mapLine([]string{"alice=pond"})}) {
		t.Errorf("with room: %q", room)
	}
}

// inkMapRig is a rig whose stories folder holds inkMapGame: garden_en
// is a compiled-ink story with a journey map.
func inkMapRig(t *testing.T) *rig {
	t.Helper()
	r := newRig(t, nil)
	inkMapGame(t, filepath.Join(r.dir, "stories"))
	r.restart(nil)
	if _, ok := r.s.stories["garden_en"].Map.(*inkMap); !ok {
		t.Fatalf("no map\n%s", r.logs)
	}
	return r
}

// inkMapPost is a post of a journey map: its caption, and its
// picture's bytes.
type inkMapPost struct {
	caption string
	data    string
}

// inkMapPlay lets the rig's play go on for minutes, a second at a time,
// each map's drawing let finish first, as the clock is the rig's own:
// what it posted, each a text or, for a map, "🗺 " and its caption; and
// the maps.
func (r *rig) inkMapPlay(minutes int) ([]string, []inkMapPost) {
	r.t.Helper()
	var out []string
	var posts []inkMapPost
	for range minutes * 60 {
		r.s.mapRenders.Wait()
		r.clock.advance(time.Second)
		for _, o := range r.ops() {
			switch {
			case o.Op != "post":
			case len(o.Images) == 1 && strings.HasPrefix(o.Images[0].Name, "map."):
				out = append(out, "🗺 "+o.Text)
				posts = append(posts, inkMapPost{o.Text, o.Images[0].Data})
			default:
				out = append(out, o.Text)
			}
		}
	}
	return out, posts
}

// inkMapToMenu starts garden_en and plays it to its menu: what it
// posted, and its maps.
func (r *rig) inkMapToMenu() ([]string, []inkMapPost) {
	r.t.Helper()
	r.story("garden_en", aliceDM, alice, false)
	return r.inkMapPlay(30)
}

// mapsIn is the map posts among posted, as inkMapPlay gives them.
func mapsIn(posted []string) []string {
	return slices.DeleteFunc(slices.Clone(posted), func(s string) bool { return !strings.HasPrefix(s, "🗺") && s != unlocked })
}

// TestInkMapPosts: a compiled-ink story's journey map opens on the
// first move, with the line saying /story map is open, and is posted,
// captioned with the place's name, after that move's turn's lines and
// on the next move, the next day, before the question; at the end it is
// posted in full, with no caption, before the ending; and /story map
// shows it as it is meanwhile.
func TestInkMapPosts(t *testing.T) {
	r := inkMapRig(t)
	r.story("garden_en", aliceDM, alice, false)
	posted, first := r.inkMapPlay(1)
	if !slices.Equal(mapsIn(posted), []string{unlocked, "🗺 Place 4"}) {
		t.Fatalf("the first move: %q", posted)
	}
	if i, j := slices.Index(posted, unlocked), slices.IndexFunc(posted, func(s string) bool { return strings.Contains(s, "Late here") }); j < 0 || i < j {
		t.Errorf("the map posted before the turn's lines: %q", posted)
	}
	if got := r.mapAnswer(); !strings.HasPrefix(got, "🗺 ") {
		t.Errorf("/story map after the first move: %q", got)
	}
	more, second := r.inkMapPlay(30)
	if !slices.Equal(mapsIn(more), []string{"🗺 Place 7"}) {
		t.Fatalf("the second move: %q", more)
	}
	if last := more[len(more)-1]; !strings.Contains(last, "Coffee or tea?") || more[len(more)-2] != "🗺 Place 7" {
		t.Errorf("the map not just before the question: %q", more)
	}
	if len(first) != 1 || len(second) != 1 || first[0].data == second[0].data {
		t.Fatal("the second move's map is the first's")
	}
	res := r.story("map", aliceDM, alice, false)
	if len(res.Content) != 1 || res.Content[0].Data != second[0].data {
		t.Errorf("/story map mid-story is not the latest map: %+v", res)
	}
	if got := r.pick("1", aliceDM, alice); got != "" {
		t.Fatalf("pick: %q", got)
	}
	end, full := r.inkMapPlay(30)
	// Coffee moves Bob twice on the way to the end, in the ending's
	// turn: the map is posted once, in full.
	if !slices.Equal(mapsIn(end), []string{"🗺 "}) {
		t.Fatalf("to the end: %q", end)
	}
	if i := slices.Index(end, "🗺 "); i < 0 || !slices.ContainsFunc(end[i+1:], func(s string) bool { return strings.Contains(s, "The End") }) {
		t.Errorf("the full map not before the ending: %q", end)
	}
	if len(full) != 1 || full[0].data == second[0].data {
		t.Error("the full map is the last move's")
	}
	if strings.Contains(r.logs.String(), "Place") || strings.Contains(r.logs.String(), "can't be drawn") {
		t.Errorf("the log:\n%s", r.logs)
	}
}

// inkMapToEnd plays garden_en from its start to its ending, by coffee:
// what it posted, and its maps.
func (r *rig) inkMapToEnd() ([]string, []inkMapPost) {
	r.t.Helper()
	posted, posts := r.inkMapToMenu()
	if got := r.pick("1", aliceDM, alice); got != "" {
		r.t.Fatalf("pick: %q", got)
	}
	more, morePosts := r.inkMapPlay(30)
	return append(posted, more...), append(posts, morePosts...)
}

// TestInkMapRewind: a rewind to a day shows the journey as it was there:
// the map is posted again as it was the first time on that day, with
// no new line saying /story map is open, as it was open there.
func TestInkMapRewind(t *testing.T) {
	r := inkMapRig(t)
	posted, posts := r.inkMapToEnd()
	if len(posts) != 3 || !slices.Contains(posted, unlocked) {
		t.Fatalf("the first play: %q", posted)
	}
	if got := words(r.story("rewind day 2", aliceDM, alice, false)); got != "⏪ Day 2" {
		t.Fatalf("/story rewind day 2: %q", got)
	}
	again, maps := r.inkMapPlay(30)
	if !slices.Equal(mapsIn(again), []string{"🗺 Place 7"}) {
		t.Fatalf("after the rewind: %q", again)
	}
	if maps[0] != posts[1] {
		t.Error("the day's map is not as it was")
	}
	if res := r.story("map", aliceDM, alice, false); len(res.Content) != 1 || res.Content[0].Data != posts[1].data {
		t.Errorf("/story map after the rewind is not the day's map: %q", words(res))
	}
	if got := r.pick("2", aliceDM, alice); got != "" {
		t.Fatalf("pick: %q", got)
	}
	tea, teaMaps := r.inkMapPlay(30)
	if !slices.Equal(mapsIn(tea), []string{"🗺 "}) || teaMaps[0] == posts[2] {
		t.Errorf("by tea, the full map is coffee's: %q", tea)
	}

	// Restarted: the map opens again on the first move.
	r.story("restart", aliceDM, alice, false)
	start, _ := r.inkMapPlay(1)
	if !slices.Equal(mapsIn(start), []string{unlocked, "🗺 Place 4"}) {
		t.Errorf("after a restart: %q", start)
	}
}

// TestInkMapCached: a cache hit keeps the story's map, with its pictures,
// drawn from the layout stored, with no learning or seam scoring, and it
// plays the same; an entry stored by the build before is a miss.
func TestInkMapCached(t *testing.T) {
	r := inkMapRig(t)
	_, fresh := r.inkMapToEnd()
	learned := inkLearned.Load()
	r.restart(nil)
	if !strings.Contains(r.logs.String(), "(cached)") {
		t.Fatalf("no hit:\n%s", r.logs)
	}
	st := r.s.stories["garden_en"]
	if _, ok := st.Engine.(*lazyEngine); !ok || st.Picture == nil || st.Sound == nil {
		t.Fatalf("the hit's story %+v", st)
	}
	m, ok := st.Map.(*inkMap)
	if !ok || m.variable() != "spot" || m.layout().Cols != 2 {
		t.Fatalf("the hit's map %T", st.Map)
	}
	if r.s.stories["garden_fr"].Map != nil {
		t.Error("a map for the French story")
	}
	r.story("restart", aliceDM, alice, false)
	_, again := r.inkMapPlay(30)
	if got := r.pick("1", aliceDM, alice); got != "" {
		t.Fatalf("pick: %q", got)
	}
	_, end := r.inkMapPlay(30)
	if !slices.Equal(append(again, end...), fresh) {
		t.Errorf("the hit's maps differ: %d, want %d", len(again)+len(end), len(fresh))
	}
	if n := inkLearned.Load() - learned; n != 0 {
		t.Errorf("the hit learned %d times", n)
	}

	// Stored by the build before: its key is another, and an entry of
	// its shape, the engine's configuration alone, is a miss anyway.
	vs, _ := scanFolder(filepath.Join(r.dir, "stories", "garden"))
	old := readerCacheRevisions
	old.ink--
	if packageKey(vs, old) == packageKey(vs, readerCacheRevisions) {
		t.Error("the build before's entries hit")
	}
	key := packageKey(vs, readerCacheRevisions)
	path := filepath.Join(r.dir, "story-cache", sha256Hex([]byte(vs[0].archive))+".cache")
	rs := readVariants(vs)
	for _, rd := range rs {
		conf, _, ok := storedInk(rd.st.EngineConf)
		if !ok {
			t.Fatal("no stored configuration")
		}
		rd.st.EngineConf = conf
	}
	if err := saveReads(path, key, rs); err != nil {
		t.Fatal(err)
	}
	if cachedReads(path, key, vs) != nil {
		t.Error("an entry of the engine's configuration alone hit")
	}
	// One that records a map but keeps no layout is a miss too.
	rs = readVariants(vs)
	for _, rd := range rs {
		conf, _, _ := storedInk(rd.st.EngineConf)
		rd.st.EngineConf = storeInk(conf, nil)
	}
	if err := saveReads(path, key, rs); err != nil {
		t.Fatal(err)
	}
	if cachedReads(path, key, vs) != nil {
		t.Error("a map with no layout hit")
	}
}

// captionedMap is a fakeMap whose pictures have a caption: Alice's place.
type captionedMap struct{ *fakeMap }

func (c captionedMap) caption(vars story.Vars) string {
	if x, ok := vars["alice"]; ok {
		return "Alice at the " + varText(x)
	}
	return ""
}

// TestMapCaption: a map with a caption posts it with its picture, as it
// is where the map is posted; a map with none, an app's, posts its
// picture alone (TestMapPosts).
func TestMapCaption(t *testing.T) {
	f := &fakeMap{vars: []string{"alice", "bob"}, marks: gardenMarks, unlock: "Gate"}
	r := mapRig(t, f)
	r.s.mu.Lock()
	r.s.stories["garden"].Map = captionedMap{f}
	r.s.mu.Unlock()
	r.story("garden", aliceDM, alice, false)
	r.mapStep("")
	r.mapStep("1")
	var got []string
	for _, n := range []string{"1", "1"} {
		got = append(got, r.mapStep(n)...)
	}
	want := []string{"Alice opens the gate.", unlocked, "Alice at the gate", "Which way?\n\na. _Shed_\nb. _Pond_",
		"Alice at the shed", "They meet at the shed.\n\na. _Pond_\nb. _Bob goes on_"}
	if !slices.Equal(got, want) {
		t.Errorf("posted %q, want %q", got, want)
	}
}

// TestMapReloaded: a map drawn while a reload replaces it isn't kept.
func TestMapReloaded(t *testing.T) {
	old := &fakeMap{vars: []string{"alice", "bob"}, marks: gardenMarks, gate: make(chan struct{})}
	r := mapRig(t, old)
	r.story("garden", aliceDM, alice, false)
	r.clock.advance(5 * time.Second) // it is being drawn
	r.setMap(&fakeMap{vars: old.vars, marks: old.marks})
	close(old.gate)
	r.s.mapRenders.Wait()
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	if n := len(r.s.mapImages.imgs); n != 0 {
		t.Errorf("%d old maps kept", n)
	}
}
