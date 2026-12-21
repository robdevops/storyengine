// Package fungus reads what the story engine needs of a Unity game made
// with Fungus, the visual scripting kit: each scene's flowcharts, their
// blocks and commands in order, their variables, the clickable things
// in the scene that send Fungus messages, and the dialog boxes lines are
// said in. What is what follows from each script's class and the Fungus
// classes it derives from, never from a game's own names. The commands
// are kept as their saved fields; what they mean is for the reader of
// the model.
package fungus

import (
	"cmp"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/layout"
)

// ErrFormat is a game too big to read, or whose Fungus objects don't
// fit together.
var ErrFormat = errors.New("Fungus game that can't be read")

// The most blocks and commands a game may have, as for a story.
const (
	MaxBlocks   = 20000
	MaxCommands = 200000
	maxBases    = 32
)

// The Fungus classes things are recognised by.
const (
	ClassFlowchart    = "Fungus.Flowchart"
	ClassBlock        = "Fungus.Block"
	ClassCommand      = "Fungus.Command"
	ClassEventHandler = "Fungus.EventHandler"
	ClassVariable     = "Fungus.Variable"
	classEnabled      = "Fungus.FlowchartEnabled"
	classMessage      = "Fungus.MessageReceived"
	classGameStarted  = "Fungus.GameStarted"
	classCharacter    = "Fungus.Character"
	sendMessage       = "SendFungusMessage"
	broadcastMessage  = "BroadcastFungusMessage"
	callGroup         = "UnityEngine.Events.PersistentCallGroup"
)

// Handler kinds: what starts a block.
const (
	HandlerNone    = ""
	HandlerEnabled = "enabled" // the flowchart starting, or the scene: FlowchartEnabled or GameStarted
	HandlerMessage = "message" // a Fungus message, Handler.Message
)

// Game is a Fungus game: its scenes in build order, with what was left
// out counted.
type Game struct {
	Scenes []*Scene
	// Orphans are commands in no block's list, and variables in no
	// flowchart's, counted by class; they are left out.
	Orphans map[string]int
	// Unread are script objects whose data doesn't fit their class, or
	// whose class is missing, counted by class; they are left out.
	Unread map[string]int
	// UnreadArt are the sprites of UI images that can't be read, as
	// those of a version of Unity whose layout isn't known; their
	// images are never scene art.
	UnreadArt int
}

// Scene is a scene of the build: where it is in the build's order, its
// path in the game's project, the serialized file that holds it, and
// its flowcharts, hotspots and dialog boxes in the order the file has
// them.
type Scene struct {
	Index      int
	Path, File string
	Flowcharts []*Flowchart
	Hotspots   []Hotspot
	Dialogs    []Dialog
	// Clicks are the calls a click sets off of methods of the scene's
	// scripts, given nothing or a string, whatever they do, in the order
	// the file has them.
	Clicks    []Click
	clickTree *tree
	clickText map[int64]string
	// Characters are the names of the scene's Fungus characters, by
	// path id: its name text, else its game object's name, as Fungus
	// shows a stock Say's speaker.
	Characters map[int64]string
	// Owners are the game object each game object of the scene's file
	// is, and each component is on, by path id.
	Owners map[int64]int64
	// UISprites are the serialized sprites of enabled UI Images, by game object.
	UISprites map[int64]unity.PPtr
	// LargeArt marks UI images large enough to illustrate a scene.
	LargeArt map[int64]bool
	// ArtParents records the Unity hierarchy of image objects.
	ArtParents map[int64][]int64
	ArtRects   map[int64]unity.UIRect
	// RevealBackdrops are parents of faded-in art and objects reusing their sprites.
	RevealBackdrops map[int64]bool
	// OpeningArt is the visible full-screen illustration, if unambiguous.
	OpeningArt        unity.PPtr
	openingCandidates []int64

	blocks     map[int64]*Block
	vars       map[int64]*Var
	flowcharts map[int64]*Flowchart
}

// index makes the maps of a scene built by hand, from its flowcharts.
func (s *Scene) index() {
	if s.blocks != nil {
		return
	}
	s.blocks, s.vars, s.flowcharts = map[int64]*Block{}, map[int64]*Var{}, map[int64]*Flowchart{}
	for _, fc := range s.Flowcharts {
		s.flowcharts[fc.ID] = fc
		for _, b := range fc.Blocks {
			s.blocks[b.ID] = b
		}
		for _, v := range fc.Vars {
			s.vars[v.ID] = v
		}
	}
}

// Block is the block a reference in the scene's file names, or nil.
func (s *Scene) Block(p unity.PPtr) *Block {
	if p.FileID != 0 {
		return nil
	}
	s.index()
	return s.blocks[p.PathID]
}

// Character is the name of the Fungus character a reference in the
// scene's file names; false if it names none.
func (s *Scene) Character(p unity.PPtr) (string, bool) {
	if p.FileID != 0 || p.Null() {
		return "", false
	}
	name, ok := s.Characters[p.PathID]
	return name, ok
}

// GameObject is the game object a reference in the scene's file names,
// or the one the component it names is on; false if neither.
func (s *Scene) GameObject(p unity.PPtr) (unity.PPtr, bool) {
	if p.FileID != 0 || p.Null() {
		return unity.PPtr{}, false
	}
	g, ok := s.Owners[p.PathID]
	return unity.PPtr{PathID: g}, ok
}

// Var is the variable a reference in the scene's file names, or nil.
func (s *Scene) Var(p unity.PPtr) *Var {
	if p.FileID != 0 {
		return nil
	}
	s.index()
	return s.vars[p.PathID]
}

// Flowchart is the flowchart a reference in the scene's file names, or
// nil.
func (s *Scene) Flowchart(p unity.PPtr) *Flowchart {
	if p.FileID != 0 {
		return nil
	}
	s.index()
	return s.flowcharts[p.PathID]
}

// Flowchart is a flowchart: its blocks, in the order its game object
// holds them, and its variables, in its own order. ID is its path id in
// the scene's file; Enabled is whether it and its game object start
// active.
type Flowchart struct {
	ID      int64
	Name    string // its game object's
	Enabled bool
	Blocks  []*Block
	Vars    []*Var
}

// Block is a block of commands.
type Block struct {
	ID       int64
	Index    int // in its flowchart's Blocks
	Name     string
	Handler  Handler
	Commands []*Cmd
}

// Handler is what starts a block: Kind is one of the Handler kinds, or
// the class of a handler of another kind.
type Handler struct {
	Kind    string
	Message string
}

// Cmd is a command: its class and the classes it derives from, nearest
// first, as full names ("Fungus.Say"); the assembly that defines it; its
// indent in its block; its saved fields; and whether it is turned off,
// so that the game skips it.
type Cmd struct {
	ID     int64
	Class  string
	Base   []string
	Asm    string
	Indent int
	F      layout.Value
	Off    bool
}

// Is reports whether the command is of class name, or derives from it.
func (c *Cmd) Is(name string) bool {
	return c.Class == name || contains(c.Base, name)
}

// Var is a flowchart's variable: its key, its kind (Integer, Boolean,
// Float, String and so on, from the Fungus class it is), its saved value
// as an int64, bool, float64 or string (nil for any other), and its
// scope: 0 private, 1 public, 2 global.
type Var struct {
	ID    int64
	Key   string
	Kind  string
	Class string
	Init  any
	Scope int
}

// Hotspot is something in a scene that sends a Fungus message when
// clicked: the message, a label for it (the caption its button shows,
// else the message), the flowchart it goes to (nil for every
// flowchart), its game object, whether that and its component start
// active, and the game objects above it, nearest first: it can be
// clicked only while they are all active too.
type Hotspot struct {
	Message, Label string
	Flowchart      *Flowchart
	GameObject     unity.PPtr
	Active         bool
	Parents        []Parent
}

// Click is a persistent call a click sets off: of method Method of a
// script's class, Class, a full name, of assembly Asm, given Arg if
// String, else nothing.
type Click struct {
	Class, Asm, Method string
	String             bool
	Arg                string
	Source, Target     int64 // scene-local game object and target component
}

// Parent is a game object above a hotspot's, and whether it starts
// active.
type Parent struct {
	GameObject unity.PPtr
	Active     bool
}

// object is a script object of a scene file.
type object struct {
	id     int64
	mb     unity.MonoBehaviour
	script unity.MonoScript
	class  *class
	// Its saved fields, once decoded: read is 1 if they were, -1 if
	// they can't be.
	val  layout.Value
	read int8
}

// class is a script class: its full name, assembly and ancestry, and
// its layout.
type class struct {
	name, asm string
	base      []string
	node      *layout.Node
	err       error
	events    bool // whether its layout holds persistent calls
}

func (c *class) is(name string) bool { return c.name == name || contains(c.base, name) }

type reader struct {
	b       *unity.Build
	src     layout.Source
	code    *clr.Domain
	l       *layout.Layouts
	classes map[unity.MonoScript]*class
	g       *Game
	blocks  int
	cmds    int
}

// Read reads the Fungus game in build b, whose script classes src
// describes. code, which may be nil, is the game's .NET code: with it,
// hotspots that send their message through a method of the game's own
// are found too.
func Read(b *unity.Build, src layout.Source, code *clr.Domain) (*Game, error) {
	v, ok := unity.ParseVersion(b.Unity())
	if !ok {
		v = unity.Unity2019 // a build that doesn't say is read as the first one supported was
	}
	r := &reader{b: b, src: src, code: code, l: layout.NewFor(src, v), classes: map[unity.MonoScript]*class{},
		g: &Game{Orphans: map[string]int{}, Unread: map[string]int{}}}
	scenes, err := b.Scenes()
	if err != nil {
		return nil, err
	}
	for i, sc := range scenes {
		s, err := r.scene(i, sc)
		if err != nil {
			return nil, err
		}
		r.g.Scenes = append(r.g.Scenes, s)
	}
	classifyBackdrops(r.g.Scenes, func(s *Scene, sprite unity.PPtr) spriteAsset {
		f, err := b.File(s.File)
		if err != nil {
			return spriteAsset{}
		}
		sf, obj, err := b.Resolve(f, sprite)
		if err != nil {
			return spriteAsset{}
		}
		file := strings.ToLower(sf.Name)
		if name, ok := strings.CutPrefix(file, "archive:/"); ok {
			file = path.Base(name)
		}
		return spriteAsset{file: file, pathID: obj.PathID}
	})
	return r.g, nil
}

type spriteAsset struct {
	file   string
	pathID int64
}

// classifyBackdrops follows shared sprite references across the build. A
// PPtr's file index is local to its scene and cannot identify a shared asset.
func classifyBackdrops(scenes []*Scene, resolve func(*Scene, unity.PPtr) spriteAsset) {
	backdrops := make(map[spriteAsset]bool)
	for _, s := range scenes {
		for id := range s.RevealBackdrops {
			if sprite := s.UISprites[id]; !sprite.Null() {
				if asset := resolve(s, sprite); asset.file != "" {
					backdrops[asset] = true
				}
			}
		}
	}
	for _, s := range scenes {
		if len(backdrops) > 0 {
			for id, sprite := range s.UISprites {
				if backdrops[resolve(s, sprite)] {
					s.RevealBackdrops[id] = true
				}
			}
		}
		// Select opening art after excluding backdrop layers. The remaining
		// visible full-screen descendants cover their parents.
		covered := map[int64]bool{}
		for _, id := range s.openingCandidates {
			if s.RevealBackdrops[id] {
				continue
			}
			for _, parent := range s.ArtParents[id] {
				covered[parent] = true
			}
		}
		for _, id := range s.openingCandidates {
			sprite := s.UISprites[id]
			if s.RevealBackdrops[id] || covered[id] || s.OpeningArt == sprite {
				continue
			}
			if !s.OpeningArt.Null() {
				s.OpeningArt = unity.PPtr{}
				break
			}
			s.OpeningArt = sprite
		}
		s.openingCandidates = nil
	}
}

func contains(s []string, v string) bool { return slices.Contains(s, v) }

func trimDLL(asm string) string {
	if len(asm) > 4 && strings.EqualFold(asm[len(asm)-4:], ".dll") {
		return asm[:len(asm)-4]
	}
	return asm
}

func fullName(ns, name string) string {
	if ns == "" {
		return name
	}
	return ns + "." + name
}

// classOf is script s's class, worked out once.
func (r *reader) classOf(s unity.MonoScript) *class {
	if c, ok := r.classes[s]; ok {
		return c
	}
	c := &class{name: fullName(s.Namespace, s.Class), asm: trimDLL(s.Assembly)}
	r.classes[s] = c
	t, ok := r.src.Lookup(c.asm, s.Namespace, s.Class)
	if !ok {
		c.err = fmt.Errorf("%w: class %s not found", ErrFormat, c.name)
		return c
	}
	for range maxBases {
		e, ok := t.Base()
		if !ok {
			break
		}
		c.base = append(c.base, fullName(e.Namespace, e.Name))
		if t, ok = r.src.Lookup(e.Asm, e.Namespace, e.Name); !ok {
			break
		}
	}
	c.node, c.err = r.l.Script(c.asm, s.Namespace, s.Class)
	if c.err == nil {
		c.events = holdsCalls(c.node, map[*layout.Node]bool{})
	}
	return c
}

// holdsCalls reports whether data laid out by n can hold persistent
// calls.
func holdsCalls(n *layout.Node, seen map[*layout.Node]bool) bool {
	if n == nil || seen[n] {
		return false
	}
	seen[n] = true
	if n.Kind == layout.KindStruct && n.Type == callGroup {
		return true
	}
	if holdsCalls(n.Elem, seen) {
		return true
	}
	for _, m := range n.Fields {
		if holdsCalls(m.Node, seen) {
			return true
		}
	}
	return false
}

// decode is o's saved fields; false if they can't be read, counting o
// as unread, once, if its class has a layout.
func (r *reader) decode(o *object) (layout.Value, bool) {
	if o.read == 0 {
		o.read = -1
		if o.class.err == nil {
			v, err := layout.Decode(o.class.node, o.mb.Body)
			if err != nil {
				r.g.Unread[o.class.name]++
			} else {
				o.val, o.read = v, 1
			}
		}
	}
	return o.val, o.read > 0
}

// fungusObject reports whether c is one of the Fungus classes a
// flowchart runs or holds, rather than something of the scene.
func (c *class) fungusObject() bool {
	return c.is(ClassFlowchart) || c.is(ClassBlock) || c.is(ClassCommand) ||
		c.is(ClassEventHandler) || c.is(ClassVariable)
}

func str(v layout.Value, name string) string {
	f, _ := v.Field(name)
	return f.String
}

func num(v layout.Value, name string) int64 {
	f, _ := v.Field(name)
	if f.Kind == layout.KindUint {
		return int64(f.Uint)
	}
	return f.Int
}

func ref(v layout.Value, name string) unity.PPtr {
	f, _ := v.Field(name)
	return f.PPtr
}

// scene reads scene i, sc.
func (r *reader) scene(i int, sc unity.Scene) (*Scene, error) {
	s := &Scene{Index: i, Path: sc.Path, File: sc.File, blocks: map[int64]*Block{},
		vars: map[int64]*Var{}, flowcharts: map[int64]*Flowchart{}}
	f, err := r.b.File(sc.File)
	if err != nil {
		return nil, err
	}
	var objs []*object
	byID := map[int64]*object{}
	for _, o := range f.Objects() {
		if o.ClassID != unity.ClassMonoBehaviour {
			continue
		}
		mb, err := f.MonoBehaviour(o)
		if err != nil {
			r.g.Unread["MonoBehaviour"]++
			continue
		}
		script, err := r.b.Script(f, mb)
		if err != nil {
			if !errors.Is(err, unity.ErrNoScript) {
				r.g.Unread["MonoBehaviour"]++
			}
			continue
		}
		ob := &object{id: o.PathID, mb: mb, script: script, class: r.classOf(script)}
		if ob.class.err != nil {
			r.g.Unread[ob.class.name]++
		}
		objs = append(objs, ob)
		byID[o.PathID] = ob
	}
	gos := map[int64]unity.GameObject{}
	gameObject := func(p unity.PPtr) (unity.GameObject, bool) {
		if p.FileID != 0 {
			return unity.GameObject{}, false
		}
		if g, ok := gos[p.PathID]; ok {
			return g, true
		}
		o, ok := f.Find(p.PathID)
		if !ok {
			return unity.GameObject{}, false
		}
		g, err := f.GameObject(o)
		if err != nil {
			return unity.GameObject{}, false
		}
		gos[p.PathID] = g
		return g, true
	}

	// The flowcharts, and what each game object holds.
	cmds := map[int64]*Cmd{}
	handlers := map[int64]Handler{}
	used := map[int64]bool{}
	for _, o := range objs {
		c := o.class
		switch {
		case c.is(ClassFlowchart):
			v, ok := r.decode(o)
			if !ok {
				continue
			}
			g, _ := gameObject(o.mb.GameObject)
			fc := &Flowchart{ID: o.id, Name: g.Name, Enabled: o.mb.Enabled && g.Active}
			s.Flowcharts = append(s.Flowcharts, fc)
			s.flowcharts[o.id] = fc
			if vs, ok := v.Field("variables"); ok {
				for _, item := range vs.Items {
					if vo := byID[item.PPtr.PathID]; item.PPtr.FileID == 0 && vo != nil && vo.class.is(ClassVariable) && !used[vo.id] {
						if vr, ok := r.variable(vo); ok {
							used[vo.id] = true
							fc.Vars = append(fc.Vars, vr)
							s.vars[vo.id] = vr
						}
					}
				}
			}
		case c.is(ClassCommand):
			v, ok := r.decode(o)
			if !ok {
				continue
			}
			if r.cmds++; r.cmds > MaxCommands {
				return nil, fmt.Errorf("%w: more than %d commands", ErrFormat, MaxCommands)
			}
			cmds[o.id] = &Cmd{ID: o.id, Class: c.name, Base: c.base, Asm: c.asm, Indent: int(num(v, "indentLevel")), F: v, Off: !o.mb.Enabled}
		case c.is(classCharacter):
			v, ok := r.decode(o)
			if !ok {
				continue
			}
			name := strings.TrimSpace(str(v, "nameText"))
			if name == "" {
				g, _ := gameObject(o.mb.GameObject)
				name = strings.TrimSpace(g.Name)
			}
			if name != "" {
				if s.Characters == nil {
					s.Characters = map[int64]string{}
				}
				s.Characters[o.id] = name
			}
		case c.is(ClassEventHandler):
			v, ok := r.decode(o)
			if !ok {
				continue
			}
			h := Handler{Kind: c.name}
			switch {
			case c.is(classEnabled), c.is(classGameStarted): // the game starting is its first scene's starting
				h.Kind = HandlerEnabled
			case c.is(classMessage):
				h = Handler{Kind: HandlerMessage, Message: str(v, "message")}
			}
			handlers[o.id] = h
		}
	}

	// The blocks, each in its game object's flowchart, in the order
	// the game object holds them.
	fcByGO := map[int64]*Flowchart{}
	for _, o := range objs {
		if fc := s.flowcharts[o.id]; fc != nil && o.mb.GameObject.FileID == 0 {
			if _, ok := fcByGO[o.mb.GameObject.PathID]; !ok {
				fcByGO[o.mb.GameObject.PathID] = fc
			}
		}
	}
	type pending struct {
		o *object
		v layout.Value
	}
	var blocks []pending
	for _, o := range objs {
		if !o.class.is(ClassBlock) {
			continue
		}
		if v, ok := r.decode(o); ok {
			blocks = append(blocks, pending{o, v})
		}
	}
	order := map[int64]int{}
	done := map[int64]bool{}
	for _, p := range blocks {
		gp := p.o.mb.GameObject
		if done[gp.PathID] || gp.FileID != 0 {
			continue
		}
		done[gp.PathID] = true
		if g, ok := gameObject(gp); ok {
			for i, c := range g.Components {
				if c.FileID == 0 {
					if _, dup := order[c.PathID]; !dup {
						order[c.PathID] = i
					}
				}
			}
		}
	}
	group := map[int64]int{}
	for _, p := range blocks {
		if _, ok := group[p.o.mb.GameObject.PathID]; !ok {
			group[p.o.mb.GameObject.PathID] = len(group)
		}
	}
	slices.SortStableFunc(blocks, func(a, b pending) int {
		if c := cmp.Compare(group[a.o.mb.GameObject.PathID], group[b.o.mb.GameObject.PathID]); c != 0 {
			return c
		}
		return cmp.Compare(order[a.o.id], order[b.o.id])
	})
	usedCmd := map[int64]bool{}
	usedHandler := map[int64]bool{}
	for _, p := range blocks {
		fc := fcByGO[p.o.mb.GameObject.PathID]
		if p.o.mb.GameObject.FileID != 0 || fc == nil {
			r.g.Orphans[p.o.class.name]++
			continue
		}
		if r.blocks++; r.blocks > MaxBlocks {
			return nil, fmt.Errorf("%w: more than %d blocks", ErrFormat, MaxBlocks)
		}
		bl := &Block{ID: p.o.id, Index: len(fc.Blocks), Name: str(p.v, "blockName")}
		if hp := ref(p.v, "eventHandler"); hp.FileID == 0 {
			if h, ok := handlers[hp.PathID]; ok {
				bl.Handler = h
				usedHandler[hp.PathID] = true
			}
		}
		if list, ok := p.v.Field("commandList"); ok {
			for _, item := range list.Items {
				if c := cmds[item.PPtr.PathID]; item.PPtr.FileID == 0 && c != nil && !usedCmd[c.ID] {
					usedCmd[c.ID] = true
					bl.Commands = append(bl.Commands, c)
				}
			}
		}
		fc.Blocks = append(fc.Blocks, bl)
		s.blocks[bl.ID] = bl
	}
	for _, o := range objs {
		switch c := o.class; {
		case c.is(ClassCommand) && cmds[o.id] != nil && !usedCmd[o.id],
			c.is(ClassVariable) && !used[o.id] && r.decoded(o),
			c.is(ClassEventHandler) && handlers[o.id].Kind != "" && !usedHandler[o.id]:
			r.g.Orphans[c.name]++
		}
	}
	s.Owners = map[int64]int64{}
	for _, o := range f.Objects() {
		if o.ClassID != unity.ClassGameObject {
			continue
		}
		g, ok := gameObject(unity.PPtr{PathID: o.PathID})
		if !ok {
			continue
		}
		s.Owners[o.PathID] = o.PathID
		for _, c := range g.Components {
			if c.FileID == 0 && !c.Null() {
				s.Owners[c.PathID] = o.PathID
			}
		}
	}
	tr := readTree(f)
	canvases := r.canvases(objs)
	roots := map[int64]bool{} // game objects with a canvas
	for _, o := range f.Objects() {
		if g, ok := s.Owners[o.PathID]; ok && o.ClassID == unity.ClassCanvas {
			roots[g] = true
		}
	}
	for _, o := range objs {
		if o.mb.GameObject.FileID != 0 || !o.mb.Enabled || !o.class.is("UnityEngine.UI.Image") {
			continue
		}
		if v, ok := r.decode(o); ok {
			if sprite := ref(v, "m_Sprite"); !sprite.Null() {
				if s.UISprites == nil {
					s.UISprites = map[int64]unity.PPtr{}
					s.ArtParents = map[int64][]int64{}
					s.ArtRects = map[int64]unity.UIRect{}
				}
				id := o.mb.GameObject.PathID
				s.UISprites[id] = sprite
				s.ArtParents[id] = tr.parents(id)
				if rect := tr.trees[tr.trOf[id]].Rect; rect != nil {
					s.ArtRects[id] = *rect
				}
				sf, obj, err := r.b.Resolve(f, sprite)
				if err != nil {
					continue
				}
				art, err := sf.Sprite(obj)
				if err != nil {
					r.g.UnreadArt++
					continue
				}
				canvas := canvasOf(canvases, roots, id, s.ArtParents[id])
				if !share(art.Rect.W, canvas[0], largeArtWidth) || !share(art.Rect.H, canvas[1], largeArtHeight) {
					continue
				}
				if s.LargeArt == nil {
					s.LargeArt = map[int64]bool{}
				}
				s.LargeArt[id] = true
				if share(art.Rect.W, canvas[0], fullArt) && share(art.Rect.H, canvas[1], fullArt) {
					visible := func(g int64) bool {
						goj, ok := gameObject(unity.PPtr{PathID: g})
						return ok && goj.Active
					}
					if visible(id) && !slices.ContainsFunc(tr.parents(id), func(g int64) bool { return !visible(g) }) {
						s.openingCandidates = append(s.openingCandidates, id)
					}
				}
			}
		}
	}
	s.RevealBackdrops = make(map[int64]bool)
	for _, fc := range s.Flowcharts {
		for _, block := range fc.Blocks {
			for _, cm := range block.Commands {
				if cm.Off || cm.Class != "Fungus.FadeUI" {
					continue
				}
				alpha, _ := cm.F.Get("targetAlpha", "floatVal")
				alphaRef, _ := cm.F.Get("targetAlpha", "floatRef")
				targets, _ := cm.F.Field("targetObjects")
				if alpha.Float <= 0 || !alphaRef.PPtr.Null() || len(targets.Items) != 1 {
					continue
				}
				target := targets.Items[0].PPtr
				if target.FileID == 0 && s.LargeArt[target.PathID] {
					for _, parent := range tr.parents(target.PathID) {
						s.RevealBackdrops[parent] = true
					}
				}
			}
		}
	}
	r.hotspots(s, tr, objs, byID, gameObject)
	if len(s.Clicks) > 0 {
		r.readClickText(s, tr, objs)
	}
	s.hotspotLabels()
	r.dialogs(s, tr, objs, byID)
	return s, nil
}

// Scene art is told by its size on the canvas it is drawn on: the
// reference resolution of the canvas's scaler, when it scales with the
// screen, else defaultCanvas. The shares are those of the first game's
// 1080p art.
var (
	defaultCanvas  = [2]float32{1920, 1080}
	largeArtWidth  = fraction{5, 12}  // 800 of 1920
	largeArtHeight = fraction{10, 27} // 400 of 1080
	fullArt        = fraction{5, 6}   // 1600 of 1920, 900 of 1080
)

const (
	// scaleWithScreenSize is CanvasScaler's ScaleMode that sizes the
	// canvas from its reference resolution.
	scaleWithScreenSize = 1
	// maxCanvasAspect is the widest or tallest reference resolution
	// taken as real; past it, a scaler is taken to be a typo.
	maxCanvasAspect = 4
)

// fraction is a share of a canvas side, kept exact.
type fraction struct{ num, den float64 }

// share reports whether size is at least f of side.
func share(size, side float32, f fraction) bool {
	return float64(size)*f.den >= float64(side)*f.num
}

// canvases are the reference resolutions of the scene's enabled canvas
// scalers, by game object. A scaler that doesn't scale with the screen,
// or whose resolution is implausible, has defaultCanvas.
func (r *reader) canvases(objs []*object) map[int64][2]float32 {
	out := map[int64][2]float32{}
	for _, o := range objs {
		if o.mb.GameObject.FileID != 0 || !o.mb.Enabled || !o.class.is("UnityEngine.UI.CanvasScaler") {
			continue
		}
		size := defaultCanvas
		if v, ok := r.decode(o); ok && num(v, "m_UiScaleMode") == scaleWithScreenSize {
			x, _ := v.Get("m_ReferenceResolution", "x")
			y, _ := v.Get("m_ReferenceResolution", "y")
			if w, h := x.Float, y.Float; w > 0 && h > 0 && w <= h*maxCanvasAspect && h <= w*maxCanvasAspect {
				size = [2]float32{float32(w), float32(h)}
			}
		}
		out[o.mb.GameObject.PathID] = size
	}
	return out
}

// canvasOf is the canvas size art id is drawn on: that of the scaler
// on its root canvas, the topmost canvas at or above it, as Unity
// scales only a root canvas.
func canvasOf(canvases map[int64][2]float32, roots map[int64]bool, id int64, parents []int64) [2]float32 {
	root, found := id, roots[id]
	for _, g := range parents {
		if roots[g] {
			root, found = g, true
		}
	}
	if c, ok := canvases[root]; ok && found {
		return c
	}
	return defaultCanvas
}

// decoded reports whether o's saved fields can be read.
func (r *reader) decoded(o *object) bool {
	_, ok := r.decode(o)
	return ok
}

// variable reads a variable.
func (r *reader) variable(o *object) (*Var, bool) {
	v, ok := r.decode(o)
	if !ok {
		return nil, false
	}
	vr := &Var{ID: o.id, Key: str(v, "key"), Class: o.class.name, Scope: int(num(v, "scope"))}
	// Its kind is named by the nearest Fungus class it is.
	for _, n := range append([]string{o.class.name}, o.class.base...) {
		if k, ok := strings.CutPrefix(n, "Fungus."); ok && strings.HasSuffix(k, "Variable") && k != "Variable" && !strings.Contains(k, "`") {
			vr.Kind = strings.TrimSuffix(k, "Variable")
			break
		}
	}
	if val, ok := v.Field("value"); ok {
		switch val.Kind {
		case layout.KindInt:
			vr.Init = val.Int
		case layout.KindUint:
			vr.Init = int64(val.Uint)
		case layout.KindBool:
			vr.Init = val.Bool
		case layout.KindFloat:
			vr.Init = val.Float
		case layout.KindString:
			vr.Init = val.String
		}
	}
	return vr, true
}
