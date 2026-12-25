package nodechat

import (
	"slices"
	"strings"

	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/layout"
)

// What a side scene of the game's shows as the story comes to each of its
// states: the recordings, videos and sounds that a chat can post in its
// place.

// The classes a side scene is found by: what opens it in the main scene,
// and what waits for a state of it.
const (
	classLink  = "GenericMainSceneLinkHandler"
	classState = "GenericContactSubStateWatcher"
)

const (
	classGameObject  = 1
	classAudioSource = 82
	audioLoops       = 52 // where an AudioSource keeps whether it goes round
)

// side is a side scene: its script objects by their own key and by their
// game object's, their values, and the game objects of each name.
type side struct {
	r      *reader
	f      *unity.SFile
	all    []*object
	on     map[key][]*object
	named  map[string][]key
	values map[key]layout.Value
}

// sides gives the contacts of the episodes, whose main scene is f, what
// the side scenes they wait for show.
func (r *reader) sides(f *unity.SFile, files map[string]string) {
	want := map[string][]*Node{} // the callbacks of each watcher
	for i := range r.g.Episodes {
		ep := &r.g.Episodes[i]
		for j := range ep.Nodes {
			n := &ep.Nodes[j]
			if c := ep.Contacts[n.Flag]; n.Kind == Callback && n.Arg != "" && c.Class == classState {
				want[c.Ref] = append(want[c.Ref], n)
			}
		}
	}
	if len(want) == 0 {
		return
	}
	main := &side{r: r, f: f, values: map[key]layout.Value{}}
	for o := range r.objects(f) {
		if o.s.Class != classLink {
			continue
		}
		g, err := r.b.File(files[str(main.value(o), "sceneToLoad")])
		if err != nil {
			continue // not in the package
		}
		var s *side
		for _, ref := range main.reach(o) {
			for _, n := range want[ref] {
				if s == nil {
					s = r.side(g)
				}
				s.shows(n)
			}
			delete(want, ref)
		}
	}
}

func (r *reader) side(f *unity.SFile) *side {
	s := &side{r: r, f: f, on: map[key][]*object{}, named: map[string][]key{}, values: map[key]layout.Value{}}
	for o := range r.objects(f) {
		s.all = append(s.all, o)
		at := key{f, o.mb.GameObject.PathID}
		if s.on[at] == nil {
			if x, ok := f.Find(at.id); ok {
				if g, err := f.GameObject(x); err == nil {
					s.named[g.Name] = append(s.named[g.Name], at)
				}
			}
		}
		s.on[at] = append(s.on[at], o)
	}
	return s
}

// value is o decoded, once.
func (s *side) value(o *object) layout.Value {
	v, ok := s.values[o.key]
	if !ok {
		v, _ = s.r.decode(o)
		s.values[o.key] = v
	}
	return v
}

// within calls fn with v and the values in it, for as long as it asks.
func within(v layout.Value, deep int, fn func(layout.Value) bool) {
	if deep == 0 || !fn(v) {
		return
	}
	for _, x := range v.Fields {
		within(x.Value, deep-1, fn)
	}
	for _, x := range v.Items {
		within(x, deep-1, fn)
	}
}

// events are the saved calls of each event of v.
func events(v layout.Value) [][]layout.Value {
	var out [][]layout.Value
	within(v, 8, func(x layout.Value) bool {
		c, ok := x.Field("m_PersistentCalls")
		if ok {
			out = append(out, slices.DeleteFunc(slices.Clone(field(c, "m_Calls").Items), func(q layout.Value) bool { return num(q, "m_CallState") == 0 }))
		}
		return !ok
	})
	return out
}

// The argument a saved call is made with, as Unity numbers them.
const (
	modeObject = 2
	modeString = 5
	modeBool   = 6
)

// reach are the components whose wait the events that follow from o's end.
func (s *side) reach(o *object) []string {
	var out []string
	seen, todo := map[key]bool{o.key: true}, []*object{o}
	for len(todo) > 0 {
		o, todo = todo[0], todo[1:]
		add := func(p unity.PPtr) *object {
			x := s.r.at(o.key.f, p)
			if x != nil && x.key.f == s.f && !seen[x.key] {
				seen[x.key] = true
				todo = append(todo, x)
			}
			return x
		}
		for _, ev := range events(s.value(o)) {
			for _, q := range ev {
				x := add(field(q, "m_Target").PPtr)
				if x != nil && strings.HasSuffix(str(q, "m_MethodName"), "CallFinalContactDecision") && !slices.Contains(out, x.ref()) {
					out = append(out, x.ref())
				}
				if num(q, "m_Mode") == modeObject {
					add(field(q, "m_Arguments", "m_ObjectArgument").PPtr)
				}
			}
		}
	}
	return out
}

// shown gathers media that things of a side scene show, each once: those
// that end, and those that go round.
type shown struct {
	s          *side
	out, loops []int
	seen       map[key]bool
}

func (g *shown) add(i int, loop bool) {
	switch {
	case i < 0 || slices.Contains(g.out, i) || slices.Contains(g.loops, i):
	case loop:
		g.loops = append(g.loops, i)
	default:
		g.out = append(g.out, i)
	}
}

// raise is what the events of o show.
func (g *shown) raise(o *object) {
	if o == nil || o.key.f != g.s.f || g.seen[o.key] {
		return
	}
	g.seen[o.key] = true
	for _, ev := range events(g.s.value(o)) {
		g.play(o, ev)
	}
}

// play is what the saved calls ev of o show. Sounds that go round are
// left out.
func (g *shown) play(o *object, ev []layout.Value) {
	s := g.s
	for _, q := range ev {
		to, a := field(q, "m_Target").PPtr, field(q, "m_Arguments")
		mode, arg := num(q, "m_Mode"), field(a, "m_ObjectArgument").PPtr
		x := s.r.at(o.key.f, to)
		loop := x != nil && !slices.ContainsFunc(events(field(s.value(x), "onEndReached")), func(ev []layout.Value) bool { return len(ev) > 0 })
		if mode == modeObject {
			g.add(s.media(s.r.at(o.key.f, arg)), loop)
		}
		switch method := str(q, "m_MethodName"); {
		case method == "CallEvent" || method == "StartCooldown":
			g.raise(x)
		case method == "SetActive" && mode == modeBool && field(a, "m_BoolArgument").Bool:
			if f, x, err := s.r.b.Resolve(o.key.f, to); err == nil && x.ClassID == classGameObject {
				for _, x := range s.on[key{f, x.PathID}] {
					g.raise(x)
				}
			}
		case method == "set_clip" && mode == modeObject && s.once(o.key.f, to):
			g.add(s.clip(o.key.f, arg), false)
		case method == "SetDownloadedVideoViaShortRef" && mode == modeString:
			g.add(s.film(str(a, "m_StringArgument")), loop)
		}
	}
}

// shows gives callback n what its state shows: what an entry of a list
// with the state's name holds, and what the events play that report it or
// are those of the game object named so, videos that go round after those
// that end. Where the scene is a row of views, one of which reports the
// state, n has them too.
func (s *side) shows(n *Node) {
	g := &shown{s: s, seen: map[key]bool{}}
	var home []*object // what reports it
	for _, o := range s.all {
		v := s.value(o)
		within(v, 8, func(x layout.Value) bool {
			if slices.ContainsFunc(x.Fields, func(e layout.Entry) bool { return e.Value.Kind == layout.KindString && e.Value.String == n.Arg }) {
				for _, e := range x.Fields {
					if e.Value.Kind == layout.KindPPtr {
						g.add(s.media(s.r.at(o.key.f, e.Value.PPtr)), false)
					}
				}
			}
			return true
		})
		for _, ev := range events(v) {
			if slices.ContainsFunc(ev, func(q layout.Value) bool {
				return num(q, "m_Mode") == modeString && str(field(q, "m_Arguments"), "m_StringArgument") == n.Arg
			}) {
				g.play(o, ev)
				home = append(home, o)
			}
		}
	}
	for _, at := range s.named[n.Arg] {
		for _, o := range s.on[at] {
			g.raise(o)
		}
	}
	n.Shows = append(g.out, g.loops...)
	for _, o := range home {
		if n.Views, n.View = s.views(o.mb.GameObject.PathID); len(n.Views) > 0 {
			return
		}
	}
}

// views are what each view of the row shows that game object at is one
// of, and which one that is; none if it is in no such row.
func (s *side) views(at int64) (out []int, view int) {
	for _, o := range s.all {
		for _, e := range s.value(o).Fields {
			out, view = nil, -1
			for i, it := range e.Value.Items {
				x := s.r.at(o.key.f, it.PPtr)
				if it.Kind != layout.KindPPtr || x == nil || x.key.f != s.f {
					break
				}
				g := &shown{s: s, seen: map[key]bool{}}
				g.raise(x)
				l := append(g.loops, g.out...)
				if len(l) == 0 {
					break
				}
				if x.mb.GameObject.PathID == at {
					view = i
				}
				out = append(out, l[0])
			}
			if view >= 0 && len(out) > 1 && len(out) == len(e.Value.Items) {
				return out, view
			}
		}
	}
	return nil, 0
}

// media is the index of the video or recording that o holds, -1 for none.
func (s *side) media(o *object) int {
	if o == nil {
		return -1
	}
	if i, ok := s.r.media[o.key]; ok {
		return i
	}
	if o.s.Class == "CharacterRelatedPackageContainer" {
		return -1
	}
	m := Media{Who: -1, Kind: MediaAudio, Files: map[string]File{}}
	s.r.langs(&m, o.key.f, field(s.value(o), "languageTargets"))
	some := false
	for _, f := range m.Files {
		some = some || f.Video != "" || !f.Sound.None()
		if f.Video != "" {
			m.Kind = MediaVideo
		}
	}
	if !some {
		return -1
	}
	return s.keep(o.key, m)
}

func (s *side) keep(at key, m Media) int {
	i := len(s.r.g.Media)
	s.r.media[at] = i
	s.r.g.Media = append(s.r.g.Media, m)
	return i
}

// film is the index of the video at name, in every language, -1 for none.
func (s *side) film(name string) int {
	if name == "" {
		return -1
	}
	g := s.r.g
	if i := slices.IndexFunc(g.Media, func(m Media) bool { return len(m.Files) == 1 && m.Files[""].Video == name }); i >= 0 {
		return i
	}
	g.Media = append(g.Media, Media{Who: -1, Kind: MediaVideo, Files: map[string]File{"": {Video: name}}})
	return len(g.Media) - 1
}

// clip is the index of the sound clip p of f, a piece of media of its own.
func (s *side) clip(f *unity.SFile, p unity.PPtr) int {
	g, o, err := s.r.b.Resolve(f, p)
	if err != nil {
		return -1
	}
	if i, ok := s.r.media[key{g, o.PathID}]; ok {
		return i
	}
	return s.keep(key{g, o.PathID}, Media{Who: -1, Kind: MediaAudio, Files: map[string]File{"": {Sound: pic(f, p)}}})
}

// once is whether the audio source p of f plays a sound to its end, and
// not round and round.
func (s *side) once(f *unity.SFile, p unity.PPtr) bool {
	g, o, err := s.r.b.Resolve(f, p)
	if err != nil || o.ClassID != classAudioSource {
		return false
	}
	b, err := g.Read(o)
	return err == nil && len(b) > audioLoops && b[audioLoops] == 0
}
