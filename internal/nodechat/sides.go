package nodechat

import (
	"math"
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
	classReact = "GenericMediaReactionHandler" // what each media package it has does
	classSend  = "EvidenceSendingMainHandler"  // where a thing is picked to be sent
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
	main := &side{r: r, f: f, values: map[key]layout.Value{}}
	r.pages(main, files)
	if len(want) == 0 {
		return
	}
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

// linkEvent is what the text of a link starts with that opens a scene.
const linkEvent = "!event_"

// pages gives the links that open a page, a side scene, the words on it:
// the main scene has an event for each such link, which says by a number
// how the page then stands. A scene that the story waits for is shown as
// it comes to it instead.
func (r *reader) pages(main *side, files map[string]string) {
	open := map[string]*side{}
	for o := range r.objects(main.f) {
		if o.s.Class != classReact {
			continue
		}
		for _, q := range field(main.value(o), "charPackageReactions").Items {
			i := r.pack(r.at(o.key.f, field(q, "reference").PPtr))
			if i < 0 || !strings.HasPrefix(r.g.Media[i].Text, linkEvent) {
				continue
			}
			state, scene := -1.0, ""
			for _, ev := range events(q) {
				for _, q := range ev {
					if num(q, "m_Mode") == modeInt {
						state = num(field(q, "m_Arguments"), "m_IntArgument")
					}
					if x := r.at(o.key.f, field(q, "m_Target").PPtr); x != nil && x.s.Class == classLink && len(main.reach(x)) == 0 {
						scene = str(main.value(x), "sceneToLoad")
					}
				}
			}
			s := open[scene]
			if s == nil {
				g, err := r.b.File(files[scene])
				if err != nil {
					continue // not in the package
				}
				s = r.side(g)
				open[scene] = s
			}
			r.g.Media[i].Page = s.words(state)
		}
	}
}

// words are the terms of the texts on page s as it stands in state n:
// those with nothing off above them but the page itself, which waits to
// be shown, and not a button's.
func (s *side) words(n float64) []string {
	on := map[int64]bool{} // the game objects the state turns on or off
	some := false
	for _, o := range s.all {
		for _, q := range field(s.value(o), "targetEvents").Items {
			if _, ok := q.Field("genericEvent"); !ok || num(q, "reference") != n {
				continue
			}
			some = true
			for _, ev := range events(q) {
				for _, q := range ev {
					if str(q, "m_MethodName") == "SetActive" && num(q, "m_Mode") == modeBool {
						on[field(q, "m_Target").PPtr.PathID] = field(q, "m_Arguments", "m_BoolArgument").Bool
					}
				}
			}
		}
	}
	if !some {
		return nil
	}
	var out []string
	for _, o := range s.all {
		if term := str(s.value(o), "mTerm"); o.s.Class == "Localize" && term != "" && s.off(o.mb.GameObject.PathID, on) <= 1 {
			out = append(out, term)
		}
	}
	return out
}

// off is how many of game object id and those above it are off, where on
// says for some what they are; maxDeep for what is on a button.
func (s *side) off(id int64, on map[int64]bool) int {
	n := 0
	for range maxDeep {
		x, ok := s.f.Find(id)
		if !ok {
			break
		}
		g, err := s.f.GameObject(x)
		if err != nil {
			break
		}
		if slices.ContainsFunc(s.on[key{s.f, id}], func(o *object) bool { return o.s.Class == "Button" }) {
			return maxDeep
		}
		is, said := on[id]
		if said && !is || !said && !g.Active {
			n++
		}
		t, ok := s.transform(g)
		if !ok {
			break
		}
		o, _ := s.f.Find(t.Father.PathID)
		up, err := s.f.Transform(o)
		if err != nil {
			break
		}
		id = up.GameObject.PathID
	}
	return n
}

// transform is where game object g is in the scene's tree.
func (s *side) transform(g unity.GameObject) (unity.Transform, bool) {
	for _, p := range g.Components {
		if o, ok := s.f.Find(p.PathID); ok && (o.ClassID == unity.ClassTransform || o.ClassID == unity.ClassRectTransform) {
			t, err := s.f.Transform(o)
			return t, err == nil
		}
	}
	return unity.Transform{}, false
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
	modeInt    = 3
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
			if f, x, err := s.r.b.Resolve(o.key.f, to); err == nil && x.ClassID == classGameObject && f == s.f {
				g.pictures(x, 0)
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

// maxDeep is how far down a scene's game objects are looked through.
const maxDeep = 16

// below are the game objects right below x that are on, and where they
// are in it.
func (s *side) below(x unity.Object) (out []unity.Object, at []*unity.UIRect) {
	it, err := s.f.GameObject(x)
	if err != nil {
		return nil, nil
	}
	t, _ := s.transform(it)
	for _, k := range t.Children {
		o, _ := s.f.Find(k.PathID)
		c, err := s.f.Transform(o)
		if err != nil {
			continue
		}
		if y, ok := s.f.Find(c.GameObject.PathID); ok {
			if g, err := s.f.GameObject(y); err == nil && g.Active {
				out, at = append(out, y), append(at, c.Rect)
			}
		}
	}
	return out, at
}

// image is the picture that game object x draws, and whether it keeps
// its own shape, as pictures to look at do and the parts of a screen
// don't; -1 for none.
func (s *side) image(x unity.Object) (i int, shaped bool) {
	i = -1
	for _, o := range s.on[key{s.f, x.PathID}] {
		switch {
		case !o.mb.Enabled:
		case o.s.Class == "Image":
			i = s.picture(s.f, field(s.value(o), "m_Sprite").PPtr)
		case o.s.Class == "AspectRatioFitter":
			shaped = true
		}
	}
	return i, shaped
}

// pictures adds the pictures to look at that game object x shows as it
// is turned on. One that lies over such a picture and past its edges is
// what is seen of the two.
func (g *shown) pictures(x unity.Object, deep int) {
	if deep > maxDeep {
		return
	}
	i, shaped := g.s.image(x)
	under, at := g.s.below(x)
	if i >= 0 && shaped {
		for k, y := range under {
			r := at[k]
			past := func(axis int) bool { return r.AnchorMin[axis] < 0 && r.AnchorMax[axis] > 1 }
			if r == nil || !past(0) && !past(1) {
				continue
			}
			if over, _ := g.s.image(y); over >= 0 {
				i = over
				g.s.turned(i, r)
			}
		}
		g.add(i, false)
	}
	for _, y := range under {
		g.pictures(y, deep+1)
	}
}

// turned keeps that media i is a picture that r shows turned.
func (s *side) turned(i int, r *unity.UIRect) {
	files := s.r.g.Media[i].Files
	f := files[""]
	turns := math.Atan2(float64(r.Rotation[2]), float64(r.Rotation[3])) * 4 / math.Pi
	f.Pic.Turn = (int(math.Round(turns)) + 4) % 4
	files[""] = f
}

// list is all of it. A picture beside a video or sound is only what that
// starts from.
func (g *shown) list() []int {
	l := append(slices.Clone(g.out), g.loops...)
	still := func(i int) bool { return g.s.r.g.Media[i].Kind == MediaPicture }
	if !slices.ContainsFunc(l, func(i int) bool { return !still(i) }) {
		return l
	}
	return slices.DeleteFunc(l, still)
}

// shows gives callback n what its state shows: what an entry of a list
// with the state's name holds, and what the events play that report it or
// are those of the game object named so, videos that go round after those
// that end. Where the scene is a row of views, one of which reports the
// state, n has them too.
func (s *side) shows(n *Node) {
	if n.Pick = s.pick(n.Arg); n.Pick != nil {
		return
	}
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
	n.Shows = g.list()
	if n.Album = s.album(home); n.Album != nil {
		return
	}
	for _, o := range home {
		if n.Views, n.View = s.views(o.mb.GameObject.PathID); len(n.Views) > 0 {
			return
		}
	}
}

// album is what is on the pages beside each other that the player goes
// through, where coming to the last of them raises one of home, what
// reports the state; nil for none.
func (s *side) album(home []*object) *Album {
	if len(home) == 0 {
		return nil
	}
	for _, o := range s.all {
		pages := s.pages(o)
		if len(pages) < 2 {
			continue
		}
		for _, ev := range events(s.value(o)) {
			for _, q := range ev {
				// It tells another component that it was turned.
				x, by := s.r.at(s.f, field(q, "m_Target").PPtr), s.r.at(s.f, field(q, "m_Arguments", "m_ObjectArgument").PPtr)
				if x != nil && by != nil && by.key == o.key && s.waits(x, len(pages)-1, home) {
					out := &Album{}
					for _, y := range pages {
						s.leaf(out, y, 0)
					}
					if len(out.Photos) > 0 {
						return out
					}
				}
			}
		}
	}
	return nil
}

// pages are the game objects beside each other that o, on the same one as
// what scrolls them, shows one at a time.
func (s *side) pages(o *object) []unity.Object {
	for _, x := range s.on[key{s.f, o.mb.GameObject.PathID}] {
		p := field(s.value(x), "m_Content").PPtr
		if x.key == o.key || p.Null() {
			continue
		}
		t, ok := s.f.Find(p.PathID)
		if c, err := s.f.Transform(t); ok && err == nil {
			if y, ok := s.f.Find(c.GameObject.PathID); ok {
				out, _ := s.below(y)
				return out
			}
		}
	}
	return nil
}

// waits is whether one of home is raised as x hands number n on to a
// component of its that reacts to numbers.
func (s *side) waits(x *object, n int, home []*object) bool {
	for _, e := range s.value(x).Fields {
		if e.Value.Kind != layout.KindPPtr {
			continue
		}
		y := s.r.at(s.f, e.Value.PPtr)
		if y == nil || y.key.f != s.f {
			continue
		}
		for _, q := range field(s.value(y), "targetEvents").Items {
			if num(q, "reference") != float64(n) {
				continue
			}
			g := &shown{s: s, seen: map[key]bool{}}
			for _, ev := range events(q) {
				g.play(y, ev)
			}
			if slices.ContainsFunc(home, func(o *object) bool { return g.seen[o.key] }) {
				return true
			}
		}
	}
	return false
}

// leaf adds a page's photos and words, from game object x down. A photo
// is the first picture inside a mask; others there are decoration.
func (s *side) leaf(to *Album, x unity.Object, deep int) {
	if deep > maxDeep {
		return
	}
	under, _ := s.below(x)
	for _, o := range s.on[key{s.f, x.PathID}] {
		v := s.value(o)
		switch {
		case !o.mb.Enabled:
		case o.s.Class == "Mask":
			for _, y := range under {
				if i, _ := s.image(y); i >= 0 {
					if !slices.Contains(to.Photos, i) {
						to.Photos = append(to.Photos, i)
					}
					break
				}
			}
		case str(v, "mTerm") != "":
			to.Words = append(to.Words, str(v, "mTerm"))
		case str(v, "locaReference") != "" && field(v, "useTranslation").Bool:
			to.Words = append(to.Words, str(v, "locaReference"))
		}
	}
	for _, y := range under {
		s.leaf(to, y, deep+1)
	}
}

// pick is what is there to be sent in the state, nil for nothing.
func (s *side) pick(state string) *Pick {
	for _, o := range s.all {
		if o.s.Class != classSend {
			continue
		}
		v := s.value(o)
		for _, h := range field(v, "possibleSetups").Items {
			x := s.r.at(o.key.f, h.PPtr)
			if x == nil || str(s.value(x), "collectionTrigger") != state {
				continue
			}
			h := s.value(x)
			out := &Pick{Right: int(num(h, "rightContainerToSendId")), Chat: str(v, "useableSendingPath")}
			for _, c := range field(h, "containerToDisplay").Items {
				y := s.r.at(x.key.f, c.PPtr)
				if y == nil {
					return nil
				}
				c := s.value(y)
				i := s.r.pack(s.r.at(y.key.f, field(c, "content").PPtr))
				if i < 0 {
					return nil
				}
				out.Things = append(out.Things, Thing{str(c, "fakeFileName"), i})
			}
			if out.Right < 0 || out.Right >= len(out.Things) {
				return nil
			}
			return out
		}
	}
	return nil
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
				l := append(g.loops, slices.DeleteFunc(g.out, func(i int) bool { return s.r.g.Media[i].Kind == MediaPicture })...)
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

// picture is the index of the picture p of f, a piece of media of its
// own.
func (s *side) picture(f *unity.SFile, p unity.PPtr) int {
	g, o, err := s.r.b.Resolve(f, p)
	if p.Null() || err != nil {
		return -1
	}
	if i, ok := s.r.media[key{g, o.PathID}]; ok {
		return i
	}
	return s.keep(key{g, o.PathID}, Media{Who: -1, Kind: MediaPicture, Files: map[string]File{"": {Pic: pic(f, p)}}})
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
