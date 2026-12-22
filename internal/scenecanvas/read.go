package scenecanvas

import (
	"cmp"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/layout"
)

// The script classes the reader knows, all in the global namespace.
const (
	ClassCanvas       = "SceneCanvas"
	classContact      = "ContactItem"
	classItem         = "OptionalItem"
	classItemList     = "OptionalList"
	classPlayer       = "PlayerHandler"
	fieldLeadTo       = "leadTo"
	fieldContentOut   = "outPut" // a ContentNode's, which no other node has
	sharedAssetsStart = "sharedassets"
)

// MaxNodes bounds the windows of all canvases together, matching the
// passage limit of package story.
const MaxNodes = 20000

// ErrNone is a build with no SceneCanvas graphs.
var ErrNone = errors.New("no SceneCanvas graphs in the Unity build")

// kinds are the node classes the reader knows, by script class. A
// ContentNode's class need not be listed: it is told by its fields.
var kinds = map[string]Kind{
	"StartNode":                Start,
	"TextNode":                 Text,
	"DecisionNode":             Decision,
	"DeathNode":                Death,
	"NextChapterNode":          NextChapter,
	"EndNode":                  End,
	"ObtainOptiStoryNode":      Obtain,
	"OptionalStoryNode":        Optional,
	"StatisticAddNode":         StatAdd,
	"StatisticCalculationNode": StatCalc,
	"AddContactNode":           AddContact,
	"SwitchContactNode":        SwitchContact,
}

// Is reports whether b holds a SceneCanvas graph: a script object of
// class SceneCanvas in one of its sharedassets files.
func Is(b *unity.Build) bool {
	scripts := map[scriptKey]unity.MonoScript{}
	for _, name := range b.Files() {
		if !strings.HasPrefix(strings.ToLower(path.Base(name)), sharedAssetsStart) {
			continue
		}
		f, err := b.File(name)
		if err != nil {
			continue
		}
		for _, o := range f.Objects() {
			if o.ClassID != unity.ClassMonoBehaviour {
				continue
			}
			mb, err := f.MonoBehaviour(o)
			if err != nil {
				continue
			}
			s, err := script(b, f, mb, scripts)
			if err == nil && s.Namespace == "" && s.Class == ClassCanvas {
				return true
			}
		}
	}
	return false
}

type scriptKey struct {
	f *unity.SFile
	p unity.PPtr
}

// script is mb's script, as found before if it was.
func script(b *unity.Build, f *unity.SFile, mb unity.MonoBehaviour, seen map[scriptKey]unity.MonoScript) (unity.MonoScript, error) {
	k := scriptKey{f, mb.Script}
	if s, ok := seen[k]; ok {
		return s, nil
	}
	s, err := b.Script(f, mb)
	if err != nil {
		return s, err
	}
	seen[k] = s
	return s, nil
}

// objKey is an object of the build.
type objKey struct {
	f  *unity.SFile
	id int64
}

// object is a script object of the build, in the global namespace.
type object struct {
	key    objKey
	order  int // in file, then path-id order
	mb     unity.MonoBehaviour
	script unity.MonoScript
}

// class is a script class's layout.
type class struct {
	node *layout.Node
	err  error
}

type reader struct {
	b       *unity.Build
	l       *layout.Layouts
	objs    map[objKey]*object
	classes map[unity.MonoScript]*class
	values  map[objKey]layout.Value
	notes   map[string]int
}

// Read is the SceneCanvas graphs of b, laid out by l, in chapter order:
// from the canvas the scene's PlayerHandler starts with (currentScene),
// along each canvas's leadToChapter until a canvas comes again; any
// canvas not on that way comes after, in file and path-id order. With
// no PlayerHandler, the way starts at the one canvas no other leads to,
// or else the first. Each canvas's nodes are its windows, in order. The
// contacts are the ContactItems, in file and path-id order, and the
// items those of the OptionalLists, in their order. A canvas, node or
// line that doesn't fit its class is an error; a node class the reader
// doesn't know is passed through by its leadTo, and counted in Notes. A
// window that is null, listed a second time, or of a class that can't be
// read is a node of kind Other with no Class, which plays as no node.
// No title or other name of the graph is read into the Game.
func Read(b *unity.Build, l *layout.Layouts) (*Game, error) {
	r := &reader{b: b, l: l, objs: map[objKey]*object{}, classes: map[unity.MonoScript]*class{},
		values: map[objKey]layout.Value{}, notes: map[string]int{}}
	byClass := r.scan()
	if len(byClass[ClassCanvas]) == 0 {
		return nil, ErrNone
	}
	g := &Game{Notes: r.notes}

	canvases, err := r.order(byClass[ClassCanvas], byClass[classPlayer])
	if err != nil {
		return nil, err
	}
	contacts := map[objKey]int{}
	for _, o := range byClass[classContact] {
		v, err := r.decode(o)
		if err != nil {
			return nil, err
		}
		contacts[o.key] = len(g.Contacts)
		g.Contacts = append(g.Contacts, Contact{Name: str(v, "contactName")})
	}
	items := map[objKey]int{}
	for i, o := range byClass[classItemList] {
		if i > 0 {
			r.note("OptionalLists after the first, their items added after its")
		}
		v, err := r.decode(o)
		if err != nil {
			return nil, err
		}
		list, _ := v.Field("optionalList")
		for _, it := range list.Items {
			k, ok := r.target(o.key.f, it.PPtr)
			if ok && r.isClass(k, classItem) {
				if _, dup := items[k]; !dup {
					items[k] = len(items)
				}
			}
		}
	}
	if len(byClass[classItemList]) == 0 && len(byClass[classItem]) > 0 {
		r.note("no OptionalList: items in the order they are found")
	}

	// Index every window, as GetNodeID does: by its place in its canvas.
	type place struct{ canvas, node int }
	windows := map[objKey]place{}
	lists := make([][]objKey, len(canvases))
	total := 0
	g.Canvases = make([]Canvas, len(canvases))
	for c, cv := range canvases {
		list, _ := cv.v.Field("windows")
		if total += len(list.Items); total > MaxNodes {
			return nil, fmt.Errorf("%w: more than %d SceneCanvas windows", layout.ErrFormat, MaxNodes)
		}
		lists[c] = make([]objKey, len(list.Items))
		for i, w := range list.Items {
			k, ok := r.target(cv.o.key.f, w.PPtr)
			if !ok {
				continue
			}
			lists[c][i] = k
			if _, dup := windows[k]; dup {
				r.note("windows listed twice: the first place is kept")
				continue
			}
			windows[k] = place{c, i}
		}
		g.Canvases[c] = Canvas{Next: cv.next, Nodes: make([]Node, len(list.Items))}
	}

	// ref is the node p, from a node of canvas c in file f.
	ref := func(f *unity.SFile, p unity.PPtr, c int) Ref {
		if p.Null() {
			return Null
		}
		k, ok := r.target(f, p)
		w, win := windows[k]
		switch {
		case !ok || !win:
			r.note("links to an object that is no window, made null")
			return Null
		case w.canvas != c:
			r.note("links into another canvas, made null")
			return Null
		}
		return Ref{Canvas: w.canvas, Node: w.node}
	}
	// item is the index of item p, from file f, adding one not listed.
	item := func(f *unity.SFile, p unity.PPtr) int {
		if p.Null() {
			return -1
		}
		k, ok := r.target(f, p)
		if !ok || !r.isClass(k, classItem) {
			r.note("item links to an object that is no OptionalItem, made null")
			return -1
		}
		i, ok := items[k]
		if !ok {
			r.note("items in no OptionalList, added after the listed ones")
			i = len(items)
			items[k] = i
		}
		return i
	}

	for c := range g.Canvases {
		for i, k := range lists[c] {
			n := &g.Canvases[c].Nodes[i]
			*n = Node{Kind: Other, Next: Null, One: Null, Two: Null, Opti: Null, From: -1, Item: -1}
			o := r.objs[k]
			if o == nil {
				r.note("windows that are null or no script object")
				continue
			}
			if w := windows[k]; w.canvas != c || w.node != i {
				continue // listed twice: the first place is the node
			}
			kind, known := kinds[o.script.Class]
			cl := r.classOf(o.script)
			switch {
			case known:
				n.Kind = kind
			case cl.err != nil:
				r.note("windows of a class that can't be laid out, made null: " + o.script.Class)
				continue
			case cl.node.Field(fieldContentOut) != nil && cl.node.Field(fieldLeadTo) == nil:
				n.Kind, n.Class = Content, o.script.Class
				continue
			}
			v, err := r.decode(o)
			switch {
			case err != nil && known:
				return nil, err
			case err != nil:
				r.note("windows of a node class not known whose data doesn't fit it, made null: " + o.script.Class)
				continue
			case !known:
				r.note("windows of a node class not known, passed through: " + o.script.Class)
			}
			n.Class = o.script.Class
			f := o.key.f
			n.Next = ref(f, pptr(v, "leadTo"), c)
			n.One = ref(f, pptr(v, "leadToOne"), c)
			n.Two = ref(f, pptr(v, "leadToTwo"), c)
			n.Opti = ref(f, pptr(v, "leadToOpti"), c)
			n.Hours, n.Minutes, n.Seconds = num(v, "hours"), num(v, "minutes"), num(v, "seconds")
			n.AddTyping = float32(num(v, "addiTypingTime"))
			if n.Term, err = r.text(f, pptr(v, "content")); err != nil {
				return nil, err
			}
			if n.OptOne, err = r.text(f, pptr(v, "decisionOne")); err != nil {
				return nil, err
			}
			if n.OptTwo, err = r.text(f, pptr(v, "decisionTwo")); err != nil {
				return nil, err
			}
			if p := pptr(v, "textFrom"); !p.Null() {
				k, ok := r.target(f, p)
				if i, is := contacts[k]; ok && is {
					n.From = i
				} else {
					r.note("textFrom links to an object that is no ContactItem, made null")
				}
			}
			if p := pptr(v, "optiItem"); !p.Null() {
				n.Item = item(f, p)
			} else if p := pptr(v, "obtainOptiItem"); !p.Null() {
				n.Item = item(f, p)
			}
			if e, ok := v.Field("endSwitch"); ok {
				n.EndSwitch = e.Bool
			}
		}
	}
	g.Items = len(items)
	return g, nil
}

// scan finds the build's script objects of the global namespace, in
// file and path-id order, keeping them by key and listing them by class.
func (r *reader) scan() map[string][]*object {
	byClass := map[string][]*object{}
	scripts := map[scriptKey]unity.MonoScript{}
	unread := 0
	for _, name := range r.b.Files() {
		f, err := r.b.File(name)
		if err != nil {
			r.note("serialized files that can't be read")
			continue
		}
		objs := f.Objects()
		slices.SortStableFunc(objs, func(a, b unity.Object) int { return cmp.Compare(a.PathID, b.PathID) })
		for _, o := range objs {
			if o.ClassID != unity.ClassMonoBehaviour {
				continue
			}
			mb, err := f.MonoBehaviour(o)
			if err != nil {
				unread++
				continue
			}
			s, err := script(r.b, f, mb, scripts)
			if err != nil {
				if !errors.Is(err, unity.ErrNoScript) {
					unread++
				}
				continue
			}
			if s.Namespace != "" {
				continue
			}
			k := objKey{f, o.PathID}
			if r.objs[k] != nil {
				continue
			}
			obj := &object{key: k, order: len(r.objs), mb: mb, script: s}
			r.objs[k] = obj
			byClass[s.Class] = append(byClass[s.Class], obj)
		}
	}
	if unread > 0 {
		r.notes["script objects whose header or script can't be read"] += unread
	}
	return byClass
}

// canvas is a SceneCanvas, decoded.
type canvas struct {
	o    *object
	v    layout.Value
	to   objKey // leadToChapter
	next int    // leadToChapter's place in the chapter order, -1 for none
}

// order is the canvases in chapter order.
func (r *reader) order(objs, players []*object) ([]*canvas, error) {
	all := make([]*canvas, len(objs))
	at := map[objKey]int{}
	for i, o := range objs {
		v, err := r.decode(o)
		if err != nil {
			return nil, err
		}
		all[i] = &canvas{o: o, v: v, next: -1}
		at[o.key] = i
	}
	led := map[int]bool{}
	for _, cv := range all {
		if p := pptr(cv.v, "leadToChapter"); !p.Null() {
			if k, ok := r.target(cv.o.key.f, p); ok {
				if _, is := at[k]; is {
					cv.to = k
					led[at[k]] = true
					continue
				}
			}
			r.note("leadToChapter links to an object that is no canvas, made null")
		}
	}

	first := -1
	if p := r.player(players); p != nil {
		// The PlayerHandler is a large component of the game's UI, read
		// for one field: one whose data doesn't fit its class costs only
		// the guess below.
		v, err := r.decode(p)
		k, ok := r.target(p.key.f, pptr(v, "currentScene"))
		switch i, is := at[k]; {
		case err != nil:
			r.note("PlayerHandler whose data doesn't fit its class: the first chapter is guessed")
		case ok && is:
			first = i
		default:
			r.note("PlayerHandler's currentScene is no canvas: the first chapter is guessed")
		}
	} else {
		r.note("no PlayerHandler: the first chapter is guessed")
	}
	if first < 0 {
		var starts []int
		for i := range all {
			if !led[i] {
				starts = append(starts, i)
			}
		}
		first = 0
		if len(starts) == 1 {
			first = starts[0]
		}
	}

	var out []*canvas
	done := map[int]bool{}
	for i := first; i >= 0 && !done[i]; {
		done[i] = true
		out = append(out, all[i])
		next, ok := at[all[i].to]
		if !ok {
			break
		}
		i = next
	}
	for i, cv := range all {
		if !done[i] {
			r.note("canvases on no chapter's way, put after")
			out = append(out, cv)
		}
	}
	place := map[objKey]int{}
	for i, cv := range out {
		place[cv.o.key] = i
	}
	for _, cv := range out {
		if i, ok := place[cv.to]; ok {
			cv.next = i
		}
	}
	return out, nil
}

// player is the PlayerHandler to start from: the first in the build's
// first scene, else the first found; nil if there is none.
func (r *reader) player(players []*object) *object {
	if len(players) == 0 {
		return nil
	}
	if len(players) > 1 {
		r.note("PlayerHandlers after the first, not used")
	}
	if scenes, err := r.b.Scenes(); err == nil && len(scenes) > 0 {
		for _, p := range players {
			if strings.EqualFold(p.key.f.Name, scenes[0].File) {
				return p
			}
		}
	}
	return players[0]
}

// target is the key of the object p refers to from file f; false if p
// is null or refers to no object of the build.
func (r *reader) target(f *unity.SFile, p unity.PPtr) (objKey, bool) {
	if p.Null() {
		return objKey{}, false
	}
	tf, o, err := r.b.Resolve(f, p)
	if err != nil {
		return objKey{}, false
	}
	return objKey{tf, o.PathID}, true
}

// isClass reports whether the object k is a script object of class name.
func (r *reader) isClass(k objKey, name string) bool {
	o := r.objs[k]
	return o != nil && o.script.Class == name
}

// text is the c_Text of the content node p, from file f: "" for none,
// or for content that is no text, such as a picture.
func (r *reader) text(f *unity.SFile, p unity.PPtr) (string, error) {
	if p.Null() {
		return "", nil
	}
	k, ok := r.target(f, p)
	o := r.objs[k]
	if !ok || o == nil {
		r.note("content links to an object that is no script object, made null")
		return "", nil
	}
	v, err := r.decode(o)
	if err != nil {
		return "", err
	}
	t, ok := v.Field("c_Text")
	if !ok {
		r.note("content that is no text, left out: " + o.script.Class)
		return "", nil
	}
	return t.String, nil
}

// classOf is the layout of script s.
func (r *reader) classOf(s unity.MonoScript) *class {
	c, ok := r.classes[s]
	if !ok {
		c = &class{}
		c.node, c.err = r.l.Script(s.Assembly, s.Namespace, s.Class)
		r.classes[s] = c
	}
	return c
}

// decode is o's fields, decoded once.
func (r *reader) decode(o *object) (layout.Value, error) {
	if v, ok := r.values[o.key]; ok {
		return v, nil
	}
	c := r.classOf(o.script)
	if c.err != nil {
		return layout.Value{}, fmt.Errorf("class %s: %w", o.script.Class, c.err)
	}
	v, err := layout.Decode(c.node, o.mb.Body)
	if err != nil {
		return layout.Value{}, fmt.Errorf("%s %d of class %s: %w", o.key.f.Name, o.key.id, o.script.Class, err)
	}
	r.values[o.key] = v
	return v, nil
}

func (r *reader) note(n string) { r.notes[n]++ }

func str(v layout.Value, name string) string {
	f, _ := v.Field(name)
	return f.String
}

func num(v layout.Value, name string) float64 {
	f, _ := v.Field(name)
	return f.Float
}

func pptr(v layout.Value, name string) unity.PPtr {
	f, _ := v.Field(name)
	return f.PPtr
}
