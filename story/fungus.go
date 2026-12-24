package story

import (
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/robdevops/storyengine/internal/fungus"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/layout"
)

// FungusOptions say how the commands of a Fungus game are played: who
// says each line, and what the game's own commands do, which only its
// code tells, so the caller works them out.
type FungusOptions struct {
	// Player is the tag of the reader's own lines, "" for none: its
	// lines are posted as the reader's, and a choice whose block starts
	// with one of them has it as its reply.
	Player string
	// Speakers are the tag and name of each speaker, by key: the full
	// class name of a command that derives from Fungus.Say or is a
	// picture command, "" for Fungus.Say itself, and "Fungus.Character "
	// and the character's name for a Fungus.Say of a character. A line
	// of a speaker with no tag, or of a key not here, is plain. With
	// none, they are worked out from the story: the reader's own, tagged
	// Player or "me", is the key whose lines start more than half of the
	// blocks a choice leads to that start with a line, else stock Say,
	// if another key has lines too; of the others, the one with the most
	// lines is plain; and any other has a tag of its own, named by its
	// character, else by its dialog (Dialogs), else after its class. A
	// picture with a Final field is plain, and one without it the
	// reader's own.
	Speakers map[string]FungusSpeaker
	// Dialogs are the dialog boxes the lines of each speaker key are
	// shown in, where the game's code tells them.
	Dialogs map[string]FungusDialog
	// NameTexts are the game objects of the texts that show each speaker
	// key's name, by path id, by scene: a SetText of one renames the
	// speaker from there on in that scene.
	NameTexts map[string]map[int]int64
	// Pictures are the game's commands that show a picture and a line,
	// by full class name.
	Pictures map[string]FungusPicture
	// PicturePrompts holds the package-authored notification for each command and scene.
	PicturePrompts map[string]map[*fungus.Scene]string
	// SceneLoads are the game's commands that load a scene, by full
	// class name: the string field that names the scene.
	SceneLoads map[string]string
	// Wipes are the game's commands that delete the saved values, by
	// full class name: the keys they keep.
	Wipes map[string][]string
	// Chains are the game's commands that send the message a prefix and
	// a saved number name, by full class name.
	Chains map[string]FungusChain
	// Takes are what the game's code saves once a picture command's
	// picture is taken, by full class name, as its chain's next message
	// is sent: nothing if the command's Final field is set.
	Takes map[string][]FungusSave
	// Achievements are the game's commands that unlock an achievement,
	// by full class name: the field of its id. The id names the ending
	// a later return to the title scene is.
	Achievements map[string]string
	// Runs are the game's methods that start a block of a flowchart, by
	// the full class name of the script that has them and their name,
	// "Class::Method": an InvokeMethod command that calls one is played
	// as a Call of that block.
	Runs map[string]FungusRun
	// Actives are the game's commands whose own code sets game objects
	// active or inactive before it lets its block go on, by full class
	// name: each field whose game object it sets, in the order it does,
	// played as a SetActive of that game object would be.
	Actives map[string][]FungusActive
	// ViewTransitions are commands that fade a canvas and switch active views.
	ViewTransitions map[string]bool
	// Start is how the game's title starts a new game, where the game's
	// code tells it: nil starts the first scene with a flowchart, as it
	// does too if Start tests a key the story's own commands don't save
	// or load, saves one they do, or starts a scene with no flowchart.
	Start *FungusStart
	// LoadHasKey is whether LoadVariable leaves its variable as it is
	// when nothing is saved under its key, as stock Fungus does; without
	// it, an unsaved key loads 0.
	LoadHasKey bool
	// PictureName names the picture an object reference of scene s
	// shows, for <<img>>; nil names it "sprite:FILE:FILEID:PATHID".
	PictureName func(s *fungus.Scene, p unity.PPtr) string
	// ViewPictureName optionally names a composited scene illustration.
	ViewPictureName func(s *fungus.Scene, object int64) string
}

// FungusSpeaker is a speaker's tag and the name StorySpeakers gives it,
// "" for none.
type FungusSpeaker struct {
	Tag, Name string
	Italic    bool
}

// FungusDialog is a dialog box lines are shown in: whether it shows a
// name beside them, and the name, if it can be read. Lines in one that
// shows none are a voice with no name, as thoughts are. They are posted
// in italics.
type FungusDialog struct {
	Named bool
	Name  string
}

// FungusPicture is a picture command's fields: the picture, the line,
// and, if any, the bool that, set, ends its chain.
type FungusPicture struct {
	Sprite, Text, Final string
	Offer               bool // the package lets the player open or dismiss the picture
	Continues           bool // the command continues its block while the offer is open
}

// FungusChain is a message a command sends: Prefix and the number saved
// under Key, plus Add. AtEnd sends it once the command's block ends, as
// a picture command does once its picture is taken; else it is sent
// where the command is. Final, if set, is the command's bool field that
// stops it.
type FungusChain struct {
	Prefix, Key string
	Add         int
	AtEnd       bool
	Final       string
}

// FungusRun is a method that starts a block: with Params parameters,
// it starts the block named Block, or by its string parameter BlockArg
// if Block is "", of the flowchart its parameter Flowchart gives,
// counted from 0. Stops says it stops every block of that flowchart
// first, as a Call that stops its own block does.
type FungusRun struct {
	Params, Flowchart, BlockArg int
	Block                       string
	Stops                       bool
}

// FungusActive is a game object a command's code sets active, On, or
// inactive: the one its field Field names, or the one the component it
// names is on.
type FungusActive struct {
	Field string
	On    bool
}

// FungusStart is what the title's New Game does: it deletes the saved
// keys Resets, saves under the keys Saves, and starts the scene Routes
// give, the first whose test holds, else the scene Scene; each a scene's
// index in the build.
type FungusStart struct {
	Scene  int
	Routes []FungusRoute
	Resets []string
	Saves  []string
}

// FungusRoute is a scene New Game starts if the number saved under Key
// compares with Value by Cmp, as Fungus's CompareOperator numbers its
// comparisons: 0 equal, 1 not equal, 2 less, 3 greater, 4 less or
// equal, 5 greater or equal.
type FungusRoute struct {
	Key   string
	Cmp   int
	Value int64
	Scene int
}

// FungusSave is a number the game's code saves under Key: the one saved
// under From, plus Add; Add alone if From is "".
type FungusSave struct {
	Key, From string
	Add       int
}

// The Fungus classes the converter plays.
const (
	fcSay          = "Fungus.Say"
	fcMenu         = "Fungus.Menu"
	fcSetText      = "Fungus.SetText"
	fcClearMenu    = "Fungus.ClearMenu"
	fcWait         = "Fungus.Wait"
	fcWaitFrames   = "Fungus.WaitFrames"
	fcSetVariable  = "Fungus.SetVariable"
	fcIf           = "Fungus.If"
	fcElseIf       = "Fungus.ElseIf"
	fcElse         = "Fungus.Else"
	fcEnd          = "Fungus.End"
	fcCall         = "Fungus.Call"
	fcStop         = "Fungus.Stop"
	fcStopFlow     = "Fungus.StopFlowchart"
	fcRandomInt    = "Fungus.RandomInteger"
	fcSaveVariable = "Fungus.SaveVariable"
	fcLoadVariable = "Fungus.LoadVariable"
	fcSendMessage  = "Fungus.SendMessage"
	fcComment      = "Fungus.Comment"
	fcLabel        = "Fungus.Label"
	fcInvoke       = "Fungus.InvokeMethod"
	fcSetActive    = "Fungus.SetActive"
)

// Fungus's CallMode, SetOperator and CompareOperator, as it numbers them.
const (
	callStop         = 0
	callContinue     = 1
	callWait         = 2
	callStopThenCall = 3

	setAssign   = 0
	setNegate   = 1
	setAdd      = 2
	setSubtract = 3
	setMultiply = 4
	setDivide   = 5
)

var compareOps = []string{"is", "is not", "lt", "gt", "lte", "gte"}

// The temporary variables a converted story keeps its state in while a
// passage is played.
const (
	tmpMenu  = "_menu"  // a choice is offered
	tmpGo    = "_go"    // a link to go on by is taken
	tmpGone  = "_gone"  // the game has gone on elsewhere: nothing more is played
	tmpDepth = "_depth" // how many blocks are being played, one inside another
	minWait  = 1.0      // the shortest Wait or {w} kept as a beat, in seconds
	maxDepth = 7        // the deepest a block is shown before it is reached by a link
	endVar   = "$end_id"
	noMark   = "ending" // the title loaded with no ending marked
	plainKey = "me"     // the reader's tag when the caller gives none

	underscore  = 0x5f   // the one mark a variable's name may have
	singleQuote = "\x27" // quotes a Twee string that has a double quote
)

// Placeholders in a passage being written, for what is decided once all
// are: a site written as a display or a link, and the guards after it.
const (
	phMark  = "\x01"
	phSite  = "D"
	phGuard = "G"
	phClose = "E"
	phLink  = "L"
)

// fSite is where a passage shows another: Fungus calling a block, or a
// message reaching one.
type fSite struct {
	id    int
	from  *fPass
	to    string
	tail  bool   // nothing more of the block is played after it
	menu  bool   // a choice may be offered before it in its passage
	leave bool   // as a link, it leaves the passage: nothing more is played
	link  bool   // decided: a link, not a display
	drop  bool   // decided: left out, as it would show a block inside itself
	guard bool   // the rest of its path is played only if the game hasn't gone on
	waits bool   // more of its block is played after it, if the game hasn't gone on
	self  bool   // a block's call of itself: a link back to its start, or left out
	stop  string // written where phLink marks it, if it is a link
}

// fPass is a passage being written.
type fPass struct {
	name    string
	body    strings.Builder
	scene   int
	menus   int  // how many choices it offers so far
	pending bool // it may be shown with a choice offered
	goes    bool // it may go on by a link and leave
	sites   []*fSite
}

// fState is what is known along a path of a block as it is written.
type fState struct {
	ach      int64 // the achievement set, if known
	achKnown bool
	achSet   bool // an achievement is set on every path
	vals     map[*fungus.Var]int64
	saved    map[string]int64
	wiped    bool
	beat     float64 // a beat owed before the next line
}

func (st fState) clone() fState {
	st.vals = maps.Clone(st.vals)
	st.saved = maps.Clone(st.saved)
	return st
}

// forgetAll forgets what is known of the variables, saved values and
// achievement, as after a message whose blocks can't be told.
func (st *fState) forgetAll() {
	st.vals, st.saved, st.achKnown = map[*fungus.Var]int64{}, map[string]int64{}, false
}

// meet is what is known after two paths join.
func (st fState) meet(o fState) fState {
	r := st.clone()
	if !(st.achKnown && o.achKnown && st.ach == o.ach) {
		r.achKnown = false
	}
	r.achSet = st.achSet && o.achSet
	for v, n := range st.vals {
		if m, ok := o.vals[v]; !ok || m != n {
			delete(r.vals, v)
		}
	}
	for k, n := range st.saved {
		if m, ok := o.saved[k]; !ok || m != n {
			delete(r.saved, k)
		}
	}
	r.wiped = st.wiped || o.wiped
	r.beat = max(st.beat, o.beat)
	return r
}

// fNode is a command, or an If and its branches.
type fNode struct {
	cmd      *fungus.Cmd
	branches []fBranch
}

type fBranch struct {
	cond *fungus.Cmd // nil for Else
	body []fNode
}

type fBlock struct {
	b        *fungus.Block
	fc       *fungus.Flowchart
	scene    *fungus.Scene
	k        int // its scene's index
	n        int // its number in the story, for its temporary variables
	si       int // its index in the scene
	name     string
	cmds     []*fungus.Cmd // its commands that are on
	tree     []fNode
	scripted map[int64]bool
	seen     bool // a choice to it is hidden once it has been played
}

type fConv struct {
	g        *fungus.Game
	o        FungusOptions
	blocks   map[*fungus.Block]*fBlock
	order    []*fBlock
	names    map[string]bool
	passes   []*fPass
	byName   map[string]*fPass
	sites    []*fSite
	vars     map[*fungus.Var]string
	prefs    map[string]string
	prefKeys []string
	tags     map[string]FungusSpeaker
	renamed  map[*fungus.Cmd]string // the tag of each line said under a name a SetText gave
	renames  map[*fungus.Cmd]bool   // the SetTexts that give one
	chars    map[*fungus.Cmd]string // the character of each stock Say that names one
	kept     []string
	achs     []int64
	endings  map[string]bool
	hasHot   map[int]bool
	gates    map[int]map[unity.PPtr]int // the game objects above a scene's hotspots that a SetActive switches, numbered
	upStart  map[int][]bool             // whether each starts active
	marks    map[int]bool               // scenes with a block that closes, below
	closes   map[*fBlock]bool           // blocks that unlock an achievement, then set a hotspot active
	msgs     map[string]string          // a message's passage, by scene and message
	globals  map[string]string          // the global variables, by key
	first    int
	skipped  map[string]int
	notes    map[string]int
	linked   map[string]bool // passages a link written leads to
	said     map[*fBlock]string
	saidTodo []*fBlock
	has      map[string]string
	writes   map[*fBlock]*fWrites
	// restart is New Game's passage body, made of links, where the
	// title's code is followed: the title loaded with no ending marked
	// plays it, once endings are marked by achievement.
	restart  string
	started  bool   // Start is written as c.o.Start has it
	startWhy string // why not, if it isn't
	// closed says the title loaded with no ending marked is played as
	// New Game, c.restart, and not listed as an ending: no play reaches
	// it but through hotspots offered only once an ending is marked.
	closed bool
	// early are the variables of hotspots and of the game objects above
	// them that may be set to 1 before an ending is marked; byVar the
	// scenes where a SetActive of a variable's may set any active.
	early map[string]bool
	byVar map[int]bool
	// acts are the scenes' actions: each line offering a hotspot's
	// message, and the hotspots that send it.
	acts []fAct
}

// fAct is a line of scene k's actions, offering a message the hotspots
// hots send.
type fAct struct {
	k    int
	line string
	hots []int
}

// fWrites are the variables and saved keys a block may set, with the
// blocks it calls; all if it may set any.
type fWrites struct {
	vars map[*fungus.Var]bool
	keys map[string]bool
	all  bool
	ach  bool // it may set an achievement
}

// unrunHandlers notes the blocks started by an event handler of a kind
// that isn't played, by its class: they are played only where a Call or
// a message starts them.
func (c *fConv) unrunHandlers() {
	for _, s := range c.g.Scenes {
		for _, fc := range s.Flowcharts {
			for _, b := range fc.Blocks {
				switch k := b.Handler.Kind; k {
				case fungus.HandlerNone, fungus.HandlerEnabled, fungus.HandlerMessage:
				default:
					c.notes["blocks started by "+k+", which isn't played"]++
				}
			}
		}
	}
}

// ParseFungus reads a Fungus game as a story: each block a passage,
// each scene's start a passage and a checkpoint, and returns to the
// title scene endings. name is its title.
func ParseFungus(g *fungus.Game, name string, o FungusOptions) (*Story, error) {
	c := &fConv{g: g, o: o, blocks: map[*fungus.Block]*fBlock{}, names: map[string]bool{}, byName: map[string]*fPass{},
		vars: map[*fungus.Var]string{}, prefs: map[string]string{}, endings: map[string]bool{}, hasHot: map[int]bool{}, gates: map[int]map[unity.PPtr]int{}, upStart: map[int][]bool{}, marks: map[int]bool{}, closes: map[*fBlock]bool{},
		msgs: map[string]string{}, linked: map[string]bool{}, early: map[string]bool{}, byVar: map[int]bool{}, said: map[*fBlock]string{}, has: map[string]string{}, writes: map[*fBlock]*fWrites{}, globals: map[string]string{}, skipped: map[string]int{}, notes: map[string]int{}, first: -1}
	if err := c.plan(); err != nil {
		return nil, err
	}
	c.unrunHandlers()
	c.characters()
	c.speakers()
	c.findScriptedSpeech()
	c.findRenames()
	c.writeAll()
	c.decide()
	src := c.source()
	if c.restart != "" && c.endings[noMark] && c.unmarkedClosed(src, name) {
		c.closed = true
		src = c.source()
	}
	s, err := Parse(strings.NewReader(src), name)
	if err != nil {
		return nil, err
	}
	// A room can be entered again much later. Its opening checkpoint
	// should run the title's New Game logic, including its saved-key
	// resets and alternate entry routes.
	s.AuthoredNewGame = c.started
	opening := c.first
	if c.started {
		opening = c.o.Start.Scene
	}
	if scene := fmt.Sprintf("s%d", opening); s.Passages[scene] != nil {
		s.OpeningScene = scene
	}
	s.Skipped = append(s.Skipped, counts("skipped", c.skipped)...)
	s.Notes = append(s.Notes, counts("left out", c.notes)...)
	if line := c.startLine(); line != "" {
		s.Derived = append(s.Derived, line)
	}
	s.BusyAlways = false
	if s.Player == "" {
		s.Player = strings.ToLower(c.o.Player)
	}
	for _, sp := range slices.Sorted(maps.Keys(c.tags)) {
		t := c.tags[sp]
		if t.Tag == "" && !t.Italic && t.Name != "" && s.Plain == "" {
			s.Plain = t.Name
		}
		if t.Tag == "" || t.Italic || t.Name == "" {
			continue
		}
		if s.Speakers == nil {
			s.Speakers = map[string]string{}
		}
		if _, ok := s.Speakers[strings.ToLower(t.Tag)]; !ok {
			s.Speakers[strings.ToLower(t.Tag)] = t.Name
		}
	}
	for _, k := range c.kept {
		if !slices.Contains(s.Kept, k) {
			s.Kept = append(s.Kept, k)
		}
	}
	return s, nil
}

// fungusUnsafe is what a block's name can't have as a passage's.
var fungusUnsafe = regexp.MustCompile(`[\[\]|{}<>"\x00-\x1f^$]+`)

// unique is name, or name with " (2)" and so on if it is taken.
func (c *fConv) unique(name string) string {
	n := name
	for i := 2; c.names[n] || special[n] || n == "Start"; i++ {
		n = fmt.Sprintf("%s (%d)", name, i)
	}
	c.names[n] = true
	return n
}

// plan names the blocks, variables and saved keys, and reads each
// block's commands into a tree.
func (c *fConv) plan() error {
	c.names["Start"] = true
	n := 0
	for _, s := range c.g.Scenes {
		if len(s.Flowcharts) > 0 && c.first < 0 {
			c.first = s.Index
		}
		c.names[fmt.Sprintf("s%d", s.Index)] = true
		c.names[fmt.Sprintf("s%d ~actions", s.Index)] = true
	}
	if c.first < 0 {
		return fmt.Errorf("not a Fungus game, so storyengine can't read its story")
	}
	for _, s := range c.g.Scenes {
		si := 0
		for fi, fc := range s.Flowcharts {
			for _, v := range fc.Vars {
				if v.Scope == 2 { // one for the whole game
					if _, ok := c.globals[v.Key]; !ok {
						c.globals[v.Key] = c.varName("g_" + v.Key)
					}
					c.vars[v] = c.globals[v.Key]
					continue
				}
				pre := fmt.Sprintf("s%d", s.Index)
				if fi > 0 {
					pre += fmt.Sprintf("f%d", fi)
				}
				c.vars[v] = c.varName(pre + "_" + v.Key)
			}
			for _, b := range fc.Blocks {
				name := strings.TrimSpace(fungusUnsafe.ReplaceAllString(b.Name, "_"))
				if name == "" {
					name = "block"
				}
				fb := &fBlock{b: b, fc: fc, scene: s, k: s.Index, n: n, si: si,
					name: c.unique(fmt.Sprintf("s%d %s", s.Index, name))}
				n++
				si++
				for _, cm := range b.Commands {
					if !cm.Off { // Fungus skips a command turned off
						fb.cmds = append(fb.cmds, cm)
					}
				}
				fb.tree = c.tree(fb, mergeExtends(fb.cmds))
				c.blocks[b] = fb
				c.order = append(c.order, fb)
			}
		}
		if len(c.order) > maxPassages/4 {
			return fmt.Errorf("more than %d blocks", maxPassages/4)
		}
	}
	// The blocks a choice to is hidden once played, and the saved keys.
	for _, fb := range c.order {
		for _, cm := range fb.cmds {
			switch {
			case cm.Class == fcMenu:
				if fBool(cm.F, "hideIfVisited") {
					if t := c.blocks[fb.scene.Block(fRef(cm.F, "targetBlock"))]; t != nil {
						t.seen = true
					}
				}
			case cm.Class == fcSaveVariable || cm.Class == fcLoadVariable:
				c.pref(fStr(cm.F, "key"))
			}
			if ch, ok := c.o.Chains[cm.Class]; ok {
				c.pref(ch.Key)
			}
			for _, sv := range c.o.Takes[cm.Class] {
				c.pref(sv.Key)
				if sv.From != "" {
					c.pref(sv.From)
				}
			}
			if keys, ok := c.o.Wipes[cm.Class]; ok {
				for _, k := range keys {
					c.keep(k) // what a reset of the saves keeps, a new playthrough does
				}
			}
			if f, ok := c.o.Achievements[cm.Class]; ok {
				if id := fInt(cm.F, f); !slices.Contains(c.achs, id) {
					c.achs = append(c.achs, id)
				}
			}
		}
	}
	slices.Sort(c.achs)
	for _, s := range c.g.Scenes {
		for _, h := range s.Hotspots {
			if len(c.listeners(s, h.Flowchart, h.Message, -1)) > 0 {
				c.hasHot[s.Index] = true
			}
		}
	}
	// A block that unlocks an achievement and then sets a hotspot active,
	// or a game object above one, shows an end card over the scene. One
	// that sets none active, an achievement won along the way, hides
	// nothing.
	for _, fb := range c.order {
		marked := false
		for _, cm := range fb.cmds {
			if _, ok := c.o.Achievements[cm.Class]; ok {
				marked = true
			} else if marked && slices.ContainsFunc(c.actives(fb.scene, cm), func(a fActive) bool { return a.on && underHot(fb.scene, a.g) }) {
				c.closes[fb] = true
				c.marks[fb.k] = true
				break
			}
		}
	}
	// The game objects above a hotspot that start inactive, or that a
	// SetActive of its scene switches, the game's own or one its code
	// does: each starts as it is in the scene, as in Unity. One that
	// starts inactive and that nothing played switches keeps the
	// hotspots below it hidden, unless a SetActive of a variable's
	// object or state may turn it on: that one is taken as active.
	switched := map[int]map[unity.PPtr]bool{}
	byVar := map[int]map[unity.PPtr]bool{} // the objects a SetActive of a variable's state switches
	anyVar := map[int]bool{}               // scenes with a SetActive of a variable's object
	for _, fb := range c.order {
		for _, cm := range fb.cmds {
			if cm.Class == fcSetActive && c.actives(fb.scene, cm) == nil {
				if g := fRef(cm.F, "_targetGameObject", "gameObjectVal"); g.FileID == 0 && !g.Null() &&
					fRef(cm.F, "_targetGameObject", "gameObjectRef").Null() {
					if byVar[fb.k] == nil {
						byVar[fb.k] = map[unity.PPtr]bool{}
					}
					byVar[fb.k][g] = true
				} else if !fRef(cm.F, "_targetGameObject", "gameObjectRef").Null() {
					anyVar[fb.k] = true
				}
			}
			for _, a := range c.actives(fb.scene, cm) {
				if switched[fb.k] == nil {
					switched[fb.k] = map[unity.PPtr]bool{}
				}
				switched[fb.k][a.g] = true
			}
		}
	}
	for k := range anyVar {
		c.byVar[k] = true
	}
	for k := range byVar {
		c.byVar[k] = true
	}
	for _, s := range c.g.Scenes {
		k := s.Index
		taken := map[unity.PPtr]bool{}
		for _, h := range s.Hotspots {
			hidden := false
			for _, up := range h.Parents {
				if !switched[k][up.GameObject] && up.Active {
					continue
				}
				if !switched[k][up.GameObject] {
					if anyVar[k] || byVar[k][up.GameObject] {
						taken[up.GameObject] = true
						continue
					}
					hidden = true
				}
				if c.gates[k] == nil {
					c.gates[k] = map[unity.PPtr]int{}
				}
				if _, ok := c.gates[k][up.GameObject]; !ok {
					c.gates[k][up.GameObject] = len(c.gates[k])
					c.upStart[k] = append(c.upStart[k], up.Active)
				}
			}
			if hidden {
				c.notes["hotspots under a game object that starts inactive and that nothing played turns on, never offered"]++
			}
		}
		if len(taken) > 0 {
			c.notes["game objects above a hotspot that start inactive, taken as active, as a SetActive of a variable's may turn them on"] += len(taken)
		}
	}
	return nil
}

// underHot reports whether game object g is a hotspot's of scene s, or
// one above a hotspot's.
func underHot(s *fungus.Scene, g unity.PPtr) bool {
	return slices.ContainsFunc(s.Hotspots, func(h fungus.Hotspot) bool {
		return h.GameObject == g || slices.ContainsFunc(h.Parents, func(p fungus.Parent) bool { return p.GameObject == g })
	})
}

// fActive is a game object a command sets active, on, or inactive.
type fActive struct {
	g  unity.PPtr
	on bool
}

// actives are the game objects command cm of scene s sets active or
// inactive, in order: a SetActive's, unless its object or state is a
// variable's, or those its code sets (FungusOptions.Actives).
func (c *fConv) actives(s *fungus.Scene, cm *fungus.Cmd) []fActive {
	if cm.Class == fcSetActive {
		g := fRef(cm.F, "_targetGameObject", "gameObjectVal")
		if g.Null() || g.FileID != 0 || !fRef(cm.F, "_targetGameObject", "gameObjectRef").Null() ||
			!fRef(cm.F, "activeState", "booleanRef").Null() {
			return nil
		}
		return []fActive{{g, fBool(cm.F, "activeState", "booleanVal")}}
	}
	var out []fActive
	for _, a := range c.o.Actives[cm.Class] {
		if g, ok := s.GameObject(fRef(cm.F, a.Field)); ok {
			out = append(out, fActive{g, a.On})
		}
	}
	return out
}

// varName is a variable's name, made of letters, digits and "_", and
// not another's.
func (c *fConv) varName(n string) string {
	n = strings.Map(func(r rune) rune {
		if r < 128 && (r == underscore || unicode.IsLetter(r) || unicode.IsDigit(r)) {
			return r
		}
		return underscore
	}, n)
	v := "$" + n
	for i := 2; c.names["$"+strings.ToLower(v[1:])]; i++ {
		v = fmt.Sprintf("$%s_%d", n, i)
	}
	c.names["$"+strings.ToLower(v[1:])] = true
	return v
}

// pref is the variable a saved key is kept in.
func (c *fConv) pref(key string) string {
	if v, ok := c.prefs[key]; ok {
		return v
	}
	v := c.varName("pp_" + key)
	c.prefs[key] = v
	c.prefKeys = append(c.prefKeys, key)
	return v
}

// keep makes the variables of saved key kept across playthroughs.
func (c *fConv) keep(key string) {
	vs := []string{c.pref(key)}
	if c.o.LoadHasKey {
		vs = append(vs, c.hasVar(key))
	}
	for _, v := range vs {
		if !slices.Contains(c.kept, v[1:]) {
			c.kept = append(c.kept, v[1:])
		}
	}
}

// mergeExtends joins a Say that extends the one before it, its previous
// command, to it, as one line.
func mergeExtends(cmds []*fungus.Cmd) []*fungus.Cmd {
	var out []*fungus.Cmd
	for _, cm := range cmds {
		if cm.Is(fcSay) && fBool(cm.F, "extendPrevious") && len(out) > 0 {
			if at := extended(out, cm); at >= 0 {
				m := *out[at]
				before, after := fStr(m.F, "storyText"), fStr(cm.F, "storyText")
				switch {
				case strings.TrimSpace(after) == "": // a pause, while another box is written in
				case strings.TrimSpace(before) == "":
					m.F = withField(m.F, "storyText", after)
				default:
					m.F = withField(m.F, "storyText", strings.TrimRight(before, " ")+" "+strings.TrimLeft(after, " "))
				}
				out[at] = &m
				continue
			}
		}
		out = append(out, cm)
	}
	return out
}

// extended is the place in cmds of the line that cm, a Say that extends
// the one before it, goes on from: the last of its own class and
// character, if only empty lines of others come between, for each has a
// dialog box of its own; else the command just before, if it is a line;
// -1 for none.
func extended(cmds []*fungus.Cmd, cm *fungus.Cmd) int {
	last := len(cmds) - 1
	for i := last; i >= 0; i-- {
		p := cmds[i]
		if !p.Is(fcSay) || p.Indent != cm.Indent {
			break
		}
		if p.Class == cm.Class && fRef(p.F, "character") == fRef(cm.F, "character") {
			return i
		}
		if strings.TrimSpace(fStr(p.F, "storyText")) != "" {
			break
		}
	}
	if p := cmds[last]; p.Is(fcSay) && p.Indent == cm.Indent {
		return last
	}
	return -1
}

// withField is v with field name's string set to s.
func withField(v layout.Value, name, s string) layout.Value {
	fs := slices.Clone(v.Fields)
	for i := range fs {
		if fs[i].Name == name {
			fs[i].Value.String = s
		}
	}
	v.Fields = fs
	return v
}

// tree nests a block's commands: an If, its ElseIfs and Else, to its
// End, become one node. One left open at the block's end is closed
// there; an ElseIf, Else or End with no If open is left out.
func (c *fConv) tree(fb *fBlock, cmds []*fungus.Cmd) []fNode {
	type open struct {
		n      *fNode
		indent int
		parent *[]fNode
		closed bool
	}
	var root []fNode
	cur := &root
	var stack []*open
	closeTo := func(indent int) *open {
		for len(stack) > 0 {
			top := stack[len(stack)-1]
			if top.indent <= indent {
				return top
			}
			c.notes["Ifs left open"]++
			stack = stack[:len(stack)-1]
			*top.parent = append(*top.parent, *top.n)
			cur = top.parent
		}
		return nil
	}
	for _, cm := range cmds {
		switch cm.Class {
		case fcIf:
			closeTo(cm.Indent)
			n := &fNode{branches: []fBranch{{cond: cm}}}
			stack = append(stack, &open{n: n, indent: cm.Indent, parent: cur})
			cur = &n.branches[0].body
		case fcElseIf, fcElse, fcEnd:
			top := closeTo(cm.Indent)
			if top == nil || top.indent != cm.Indent {
				c.skipped["Else, ElseIf or End commands with no If"]++
				continue
			}
			last := top.n.branches[len(top.n.branches)-1]
			if last.cond == nil && cm.Class != fcEnd { // after an Else
				c.skipped["Else or ElseIf commands after an Else"]++
				continue
			}
			if cm.Class == fcEnd {
				stack = stack[:len(stack)-1]
				*top.parent = append(*top.parent, *top.n)
				cur = top.parent
				continue
			}
			var cond *fungus.Cmd
			if cm.Class == fcElseIf {
				cond = cm
			}
			top.n.branches = append(top.n.branches, fBranch{cond: cond})
			cur = &top.n.branches[len(top.n.branches)-1].body
		default:
			if top := closeTo(cm.Indent); top != nil && cm.Indent <= top.indent {
				// A command back at the If's own indent ends it.
				c.notes["Ifs left open"]++
				stack = stack[:len(stack)-1]
				*top.parent = append(*top.parent, *top.n)
				cur = top.parent
			}
			*cur = append(*cur, fNode{cmd: cm})
		}
	}
	for len(stack) > 0 {
		top := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		c.notes["Ifs left open"]++
		*top.parent = append(*top.parent, *top.n)
	}
	return root
}

func fField(v layout.Value, path ...string) layout.Value {
	f, _ := v.Get(path...)
	return f
}

func fStr(v layout.Value, path ...string) string { return fField(v, path...).String }

func fBool(v layout.Value, path ...string) bool { return fField(v, path...).Bool }

func fRef(v layout.Value, path ...string) unity.PPtr { return fField(v, path...).PPtr }

func fInt(v layout.Value, path ...string) int64 {
	f := fField(v, path...)
	if f.Kind == layout.KindUint {
		return int64(f.Uint)
	}
	return f.Int
}

// speakers works out each speaker key's tag.
func (c *fConv) speakers() {
	if c.o.Speakers != nil {
		c.tags = c.o.Speakers
		return
	}
	c.tags = map[string]FungusSpeaker{}
	lines := map[string]int{}
	var keys []string
	for _, fb := range c.order {
		for _, cm := range fb.cmds {
			if _, pic := c.o.Pictures[cm.Class]; pic || !cm.Is(fcSay) {
				continue
			}
			k := c.key(cm)
			if _, ok := lines[k]; !ok {
				keys = append(keys, k)
			}
			lines[k]++
		}
	}
	reader, hasReader := c.reader()
	if !hasReader {
		_, hasReader = lines[""]
	}
	// The reader talks with someone: a story with lines of one key only
	// has them plain.
	if hasReader && !slices.ContainsFunc(keys, func(k string) bool { return k != reader }) {
		hasReader = false
	}
	if hasReader && c.o.Player == "" {
		c.o.Player = plainKey
	}
	most := ""
	first := true
	for _, k := range keys {
		if !(hasReader && k == reader) && (first || lines[k] > lines[most]) {
			most, first = k, false
		}
	}
	for i, k := range keys {
		switch d, ok := c.o.Dialogs[k]; {
		case hasReader && k == reader:
			c.tags[k] = FungusSpeaker{Tag: c.o.Player}
		case k == most: // plain, named by its character, else by its dialog if it shows a name
			c.tags[k] = FungusSpeaker{}
			if strings.HasPrefix(k, charKey) {
				c.tags[k] = FungusSpeaker{Name: strings.TrimPrefix(k, charKey)}
			} else if ok && d.Named {
				c.tags[k] = FungusSpeaker{Name: d.Name}
			}
		case ok && !d.Named:
			c.tags[k] = FungusSpeaker{Italic: true}
		default:
			name := k[strings.LastIndex(k, ".")+1:]
			switch {
			case strings.HasPrefix(k, charKey):
				name = strings.TrimPrefix(k, charKey)
			case ok && d.Name != "":
				name = d.Name
			case k == "":
				name = "Say"
			}
			c.tags[k] = FungusSpeaker{Tag: "k" + strconv.Itoa(i+1), Name: name}
		}
	}
	for name, p := range c.o.Pictures {
		if p.Final == "" && hasReader {
			c.tags[name] = FungusSpeaker{Tag: c.o.Player}
		} else {
			c.tags[name] = FungusSpeaker{}
		}
	}
}

// findScriptedSpeech finds consecutive dialogue played as one exchange.
// Auto-advancing fragments from both speakers indicate the exchange is
// authored independently of the player, even if it reuses the same panels.
func (c *fConv) findScriptedSpeech() {
	if c.o.Player == "" || c.o.Speakers != nil {
		return
	}
	for _, fb := range c.order {
		var run []*fungus.Cmd
		var playerAuto, otherAuto bool
		finish := func() {
			if playerAuto && otherAuto {
				if fb.scripted == nil {
					fb.scripted = make(map[int64]bool)
				}
				for _, cm := range run {
					fb.scripted[cm.ID] = true
				}
			}
			run = nil
			playerAuto, otherAuto = false, false
		}
		for _, cm := range fb.cmds {
			if _, picture := c.o.Pictures[cm.Class]; !cm.Is(fcSay) || picture || c.tags[c.key(cm)].Italic {
				finish()
				continue
			}
			run = append(run, cm)
			wait := fField(cm.F, "waitForClick")
			if wait.Kind == layout.KindBool && !wait.Bool {
				if strings.EqualFold(c.tags[c.key(cm)].Tag, c.o.Player) {
					playerAuto = true
				} else {
					otherAuto = true
				}
			}
		}
		finish()
	}
}

// reader is the key of the reader's own lines, as the choices show it:
// the one whose lines start more than half of the blocks a choice leads
// to that start with a line; false if none does.
func (c *fConv) reader() (string, bool) {
	opens := map[string]int{}
	total := 0
	done := map[*fBlock]bool{}
	for _, fb := range c.order {
		for _, cm := range fb.cmds {
			if cm.Class != fcMenu {
				continue
			}
			t := c.blocks[fb.scene.Block(fRef(cm.F, "targetBlock"))]
			if t == nil || done[t] {
				continue
			}
			done[t] = true
			for _, first := range t.cmds {
				if _, pic := c.o.Pictures[first.Class]; pic || first.Class == fcMenu {
					break
				}
				if first.Is(fcSay) {
					opens[c.key(first)]++
					total++
					break
				}
			}
		}
	}
	for k, n := range opens {
		if 2*n > total {
			return k, true
		}
	}
	return "", false
}

// charKey starts the speaker key of a stock Say's character, before
// its name: no class's name has a space.
const charKey = "Fungus.Character "

// characters finds the character each stock Say of the story names.
func (c *fConv) characters() {
	c.chars = map[*fungus.Cmd]string{}
	for _, fb := range c.order {
		for _, cm := range fb.cmds {
			if cm.Class != fcSay {
				continue
			}
			if name, ok := fb.scene.Character(fRef(cm.F, "character")); ok {
				c.chars[cm] = name
			}
		}
	}
}

// key is a line's speaker key: its class if it isn't stock Say, else
// its character's, if it names one.
func (c *fConv) key(cm *fungus.Cmd) string {
	if cm.Class == fcSay {
		if name, ok := c.chars[cm]; ok {
			return charKey + name
		}
		return ""
	}
	return cm.Class
}

// unnamedTag stands for no speaker at all, not even the plain one.
const unnamedTag = "<<unnamed>>"

// tagOf is the tag of a command's lines, "" for plain. Those of an
// exchange that borrows the speakers' boxes (findScriptedSpeech) are
// nobody's, unless they are a character's.
func (c *fConv) tagOf(fb *fBlock, cm *fungus.Cmd) string {
	if tag, ok := c.renamed[cm]; ok {
		return tag
	}
	tag := c.tags[c.key(cm)].Tag
	if fb.scripted[cm.ID] && !strings.HasPrefix(c.key(cm), charKey) {
		return unnamedTag
	}
	return tag
}

// newPass starts a passage.
func (c *fConv) newPass(name string, scene int) *fPass {
	p := &fPass{name: name, scene: scene}
	c.passes = append(c.passes, p)
	c.byName[name] = p
	return p
}

func (p *fPass) w(s string) { p.body.WriteString(s) }

func (p *fPass) line(s string) { p.body.WriteString(s + "\n") }

// site adds a site to passage p, to passage to, and writes its
// placeholder.
func (c *fConv) site(p *fPass, to string, tail, leave bool) *fSite {
	s := c.siteAt(p, to, tail, leave)
	p.w("\n")
	return s
}

// siteAt is site, with no line ended after it.
func (c *fConv) siteAt(p *fPass, to string, tail, leave bool) *fSite {
	s := &fSite{id: len(c.sites), from: p, to: to, tail: tail, leave: leave, menu: p.menus > 0}
	c.sites = append(c.sites, s)
	p.sites = append(p.sites, s)
	p.w(phMark + phSite + strconv.Itoa(s.id) + phMark)
	return s
}

// writeAll writes every passage.
func (c *fConv) writeAll() {
	start := c.newPass("Start", c.first)
	if c.started = c.newGame(start); !c.started {
		c.site(start, fmt.Sprintf("s%d", c.first), false, false)
	}
	for _, s := range c.g.Scenes {
		if len(s.Flowcharts) == 0 {
			continue
		}
		c.writeScene(s)
	}
	for _, fb := range c.order {
		c.writeBlock(fb, false)
	}
	for len(c.saidTodo) > 0 {
		fb := c.saidTodo[0]
		c.saidTodo = c.saidTodo[1:]
		c.writeBlock(fb, true)
	}
	// A block only ever reached by a choice that says its first line is
	// left out whole: only its passage without that line is played.
	for changed := true; changed; {
		changed = false
		used := maps.Clone(c.linked)
		for _, s := range c.sites {
			if !s.drop {
				used[s.to] = true
			}
		}
		for fb := range c.said {
			p := c.byName[fb.name]
			if p == nil || used[fb.name] {
				continue
			}
			for _, s := range p.sites {
				s.drop = true
			}
			delete(c.byName, fb.name)
			c.passes = slices.DeleteFunc(c.passes, func(q *fPass) bool { return q == p })
			changed = true
		}
	}
}

// newGame writes Start as the title's New Game starts a game, as
// c.o.Start has it, and reports whether it did: the saved keys it
// deletes that are the story's set to 0, then the scene of the first
// route whose test holds, else its own scene's start shown. Once
// endings are marked by achievement, c.restart is the same with links:
// the title loaded with no ending marked plays it, if no play reaches
// it before an ending is marked (c.closed). If it doesn't write Start,
// c.startWhy says why.
func (c *fConv) newGame(start *fPass) bool {
	n := c.o.Start
	if n == nil {
		return false
	}
	flow := func(k int) bool {
		for _, s := range c.g.Scenes {
			if s.Index == k {
				return len(s.Flowcharts) > 0
			}
		}
		return false
	}
	if !flow(n.Scene) {
		c.startWhy = "the title's code starts a scene with no flowchart"
		return false
	}
	for _, k := range n.Saves {
		if _, ok := c.prefs[k]; ok {
			c.startWhy = "the title's code saves a key the story saves or loads too"
			return false
		}
	}
	for _, r := range n.Routes {
		_, ok := c.prefs[r.Key]
		switch {
		case !ok:
			c.startWhy = "the title's code tests a key the story doesn't save or load"
		case r.Cmp < 0 || r.Cmp >= len(compareOps):
			c.startWhy = "the title's code makes a comparison Fungus has none for"
		case !flow(r.Scene):
			c.startWhy = "the title's code starts a scene with no flowchart"
		default:
			continue
		}
		return false
	}
	var sets []string
	for _, k := range n.Resets {
		if _, ok := c.prefs[k]; ok {
			sets = append(sets, c.prefs[k]+" to 0")
			if c.o.LoadHasKey {
				sets = append(sets, c.hasVar(k)+" to 0")
			}
		}
	}
	var head strings.Builder
	for chunk := range slices.Chunk(sets, 16) {
		head.WriteString("<<set " + strings.Join(chunk, "; ") + ">>\n")
	}
	for i, r := range n.Routes {
		if i == 0 {
			head.WriteString("<<if ")
		} else {
			head.WriteString("<<elseif ")
		}
		dst := fmt.Sprintf("s%d", r.Scene)
		c.linked[dst] = true
		fmt.Fprintf(&head, "%s %s %d>>[[%s]]", c.prefs[r.Key], compareOps[r.Cmp], r.Value, dst)
	}
	if len(n.Routes) > 0 {
		head.WriteString("<<else>>")
	}
	tail := ""
	if len(n.Routes) > 0 {
		tail = "<<endif>>"
	}
	dst := fmt.Sprintf("s%d", n.Scene)
	start.w(head.String())
	c.siteAt(start, dst, false, false)
	start.line(tail)
	if len(c.achs) > 0 {
		c.linked[dst] = true
		c.restart = head.String() + "[[" + dst + "]]" + tail + "\n"
	}
	return true
}

// startLine is the line on New Game for storyengine check -v: how
// Start is written, or why not as c.o.Start has it; "" without one.
func (c *fConv) startLine() string {
	n := c.o.Start
	switch {
	case n == nil:
		return ""
	case !c.started:
		return "derived New Game: none, as " + c.startWhy
	}
	line := fmt.Sprintf("derived New Game: the title's code starts part %d", n.Scene)
	for _, r := range n.Routes {
		line += fmt.Sprintf(", or part %d where a saved number %s %d", r.Scene, compareOps[r.Cmp], r.Value)
	}
	if k := len(slices.DeleteFunc(slices.Clone(n.Resets), func(k string) bool { _, ok := c.prefs[k]; return !ok })); k > 0 {
		line += fmt.Sprintf(", %d saved keys of the story's deleted first", k)
	}
	switch {
	case c.closed:
		line += "; the title shown with no ending marked is played as New Game, not listed as an ending"
	case c.restart != "" && c.endings[noMark]:
		line += "; the title shown with no ending marked stays an ending, as play may reach it before an ending is marked"
	}
	return line
}

// markedNext reports whether every way on from command cm of block fb
// marks an ending before the reader can act: past only SetActives,
// commands whose code sets game objects active, SetVariables and Ifs,
// to an achievement, in cm's own branch or after it, an If counted as
// marking one only if every branch of it does, an Else among them.
func (c *fConv) markedNext(fb *fBlock, cm *fungus.Cmd) bool {
	const (
		fail = iota // the reader may act first
		fall        // the end reached, no ending marked on some way
		mark
	)
	var marks func(ns []fNode) int
	marks = func(ns []fNode) int {
		for _, n := range ns {
			switch {
			case n.cmd == nil:
				all := n.branches[len(n.branches)-1].cond == nil // an Else
				for _, b := range n.branches {
					switch marks(b.body) {
					case fail:
						return fail
					case fall:
						all = false
					}
				}
				if all {
					return mark
				}
			case c.achieves(n.cmd):
				return mark
			case n.cmd.Class != fcSetActive && n.cmd.Class != fcSetVariable && c.o.Actives[n.cmd.Class] == nil:
				return fail
			}
		}
		return fall
	}
	var find func(ns []fNode) (bool, int)
	find = func(ns []fNode) (bool, int) {
		for i, n := range ns {
			if n.cmd == cm {
				return true, marks(ns[i+1:])
			}
			for _, b := range n.branches {
				if ok, r := find(b.body); ok {
					if r == fall {
						r = marks(ns[i+1:])
					}
					return true, r
				}
			}
		}
		return false, fail
	}
	_, r := find(fb.tree)
	return r == mark
}

// achieves reports whether cm unlocks an achievement.
func (c *fConv) achieves(cm *fungus.Cmd) bool {
	_, ok := c.o.Achievements[cm.Class]
	return ok
}

// unmarkedClosed reports whether no play of src, the story as written,
// named name, reaches the title loaded with no ending marked, from
// Start or a checkpoint, but by choosing a hotspot that is offered only
// once an ending is marked. Such a hotspot is under a game object, or
// is one, that starts inactive and that only a block sets active, after
// it marks an ending on every way there, or just before, with nothing
// the reader can act on between (markedNext), and that no SetActive of
// a variable's may set active. Once marked, an ending's mark stays.
func (c *fConv) unmarkedClosed(src, name string) bool {
	if len(c.achs) == 0 || c.achs[0] < 0 { // a mark of -1 is no mark
		return false
	}
	late := func(v string, on bool) bool { return !on && !c.early[v] }
	gated := func(k, i int) bool {
		s := c.g.Scenes[slices.IndexFunc(c.g.Scenes, func(s *fungus.Scene) bool { return s.Index == k })]
		if c.byVar[k] {
			return false
		}
		h := s.Hotspots[i]
		if late(hotVar(k, i), h.Active) {
			return true
		}
		for _, up := range h.Parents {
			if n, ok := c.gates[k][up.GameObject]; ok && late(upVar(k, n), c.upStart[k][n]) {
				return true
			}
		}
		return false
	}
	for _, a := range c.acts {
		if !slices.ContainsFunc(a.hots, func(i int) bool { return !gated(a.k, i) }) {
			src = strings.ReplaceAll(src, a.line+"\n", "")
		}
	}
	s, err := Parse(strings.NewReader(src), name)
	if err != nil {
		return false
	}
	return !anyStartReaches(s, noMark)
}

// anyStartReaches reports whether target is Reachable from Start, a
// checkpoint, or an extra's start, in one walk from them all: a passage
// reached from one of them is reached from the set, and a walk from the
// set reaches nothing none of them does. An extra's Reachable is a walk
// from its start through the same passages, so its start is just one
// more root.
func anyStartReaches(s *Story, target string) bool {
	roots := []string{s.Start}
	for _, cp := range s.Checkpoints {
		roots = append(roots, cp.Target)
	}
	for _, x := range s.Extras {
		roots = append(roots, x.Target)
	}
	return reachesAny(s, roots, target)
}

// reachesAny reports whether target is in s.Reachable() with Start set
// to one of roots, as Reachable walks: StoryInit in but not followed,
// a listed ending's links not followed, and a reached passage's
// <<display>>s in.
func reachesAny(s *Story, roots []string, target string) bool {
	if len(roots) == 0 {
		return false
	}
	linked := map[string]bool{}
	var todo []string
	for _, r := range roots {
		if !linked[r] {
			linked[r] = true
			todo = append(todo, r)
		}
	}
	if s.Init != nil { // in, but only run: its links are not followed
		linked[s.Init.Name] = true
	}
	if linked[target] {
		return true
	}
	for len(todo) > 0 {
		name := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		p := s.Passages[name]
		if _, end := s.Ending(name); p == nil || end {
			continue
		}
		if slices.Contains(s.displayed(p.Body, 0), target) {
			return true
		}
		for _, l := range s.links(p.Body) {
			if l.Target == target {
				return true
			}
			if !linked[l.Target] {
				linked[l.Target] = true
				todo = append(todo, l.Target)
			}
		}
	}
	return false
}

// writeScene writes a scene's start: its variables as saved, its blocks
// unplayed, and the blocks that start with its flowcharts; and the
// actions its hotspots offer.
func (c *fConv) writeScene(s *fungus.Scene) {
	k := s.Index
	p := c.newPass(fmt.Sprintf("s%d", k), k)
	p.line(fmt.Sprintf("<<set %s to %s + 1>>", tmpDepth, tmpDepth))
	if c.o.PictureName != nil && !s.OpeningArt.Null() {
		p.line(viewImage(c.o.PictureName(s, s.OpeningArt)))
	}
	var sets []string
	for _, fc := range s.Flowcharts {
		for _, v := range fc.Vars {
			if v.Scope == 2 {
				continue
			}
			sets = append(sets, fmt.Sprintf("%s to %s", c.vars[v], c.literal(v.Kind, v.Init)))
		}
		for _, b := range fc.Blocks {
			if fb := c.blocks[b]; fb.seen {
				sets = append(sets, fmt.Sprintf("%s to 0", c.seenVar(fb)))
			}
		}
	}
	for i, h := range s.Hotspots {
		sets = append(sets, fmt.Sprintf("%s to %d", hotVar(k, i), b2i(h.Active)))
		if c.marks[k] {
			sets = append(sets, fmt.Sprintf("%s to 1", openVar(k, i)))
		}
	}
	for n, on := range c.upStart[k] {
		sets = append(sets, fmt.Sprintf("%s to %d", upVar(k, n), b2i(on)))
	}
	for chunk := range slices.Chunk(sets, 16) {
		p.line("<<set " + strings.Join(chunk, "; ") + ">>")
	}
	for _, fc := range s.Flowcharts {
		if !fc.Enabled {
			continue
		}
		for _, b := range fc.Blocks {
			if b.Handler.Kind == fungus.HandlerEnabled {
				c.site(p, c.blocks[b].name, false, false)
			}
		}
	}
	c.epilogue(p, k)
	if c.hasHot[k] {
		a := c.newPass(fmt.Sprintf("s%d ~actions", k), k)
		// A message any of several hotspots sends is offered once, while
		// any of them can be clicked.
		type action struct {
			condition, label, target string
			hotspots                 []int
			navigation               bool
		}
		var actions []*action
		byMessage := map[string]*action{}
		for i, h := range s.Hotspots {
			key := fmt.Sprintf("%p\x00%s", h.Flowchart, h.Message)
			act := byMessage[key]
			if act == nil {
				to := c.messagePass(s, h.Flowchart, h.Message, -1)
				if to == "" {
					continue
				}
				label := linkText(h.Label)
				if label == "" {
					label = linkText(h.Message)
				}
				act = &action{label: label, target: to, navigation: true}
				byMessage[key] = act
				actions = append(actions, act)
			}
			cond := c.hotCond(s, i)
			if act.condition == "" {
				act.condition = cond
			} else {
				act.condition += " or " + cond
			}
			act.hotspots = append(act.hotspots, i)
			act.navigation = act.navigation && c.viewNavigation(s, h)
		}
		// Count the available actions before deciding whether a view
		// transition is the only one the player can take.
		const count = "_hotcount"
		if slices.ContainsFunc(actions, func(a *action) bool { return a.navigation }) {
			a.line("<<set " + count + " to 0>>")
			for _, act := range actions {
				a.line(fmt.Sprintf("<<if %s>><<set %s to %s + 1>><<endif>>", act.condition, count, count))
			}
		}
		for _, act := range actions {
			label := act.label
			if act.navigation && label == linkText(s.Hotspots[act.hotspots[0]].Message) {
				label = "Leave this view"
			}
			choice := fmt.Sprintf("<<choice [[%s|%s]]>>", label, act.target)
			if act.navigation {
				choice = fmt.Sprintf("<<if %s is 1 and %s is 0>>[[%s]]<<else>>%s<<endif>>", count, tmpMenu, act.target, choice)
				c.notes["view transitions followed when they are the only action"]++
			} else {
				choice = fmt.Sprintf("<<if %s is 0>>%s<<endif>>", tmpMenu, choice)
			}
			line := fmt.Sprintf("<<if %s>>%s<<endif>>", act.condition, choice)
			a.line(line)
			c.acts = append(c.acts, fAct{k, line, act.hotspots})
			c.linked[act.target] = true
		}
	}
}

// viewNavigation recognizes a hotspot that hands control to a block that
// switches views and deactivates the hotspot or one of its parents.
func (c *fConv) viewNavigation(s *fungus.Scene, h fungus.Hotspot) bool {
	listeners := c.listeners(s, h.Flowchart, h.Message, -1)
	if len(listeners) != 1 || len(listeners[0].cmds) != 1 || listeners[0].cmds[0].Class != fcInvoke {
		return false
	}
	target, run, _ := c.runOf(listeners[0], listeners[0].cmds[0])
	if !run.Stops || target == nil || target == listeners[0] || target.fc != listeners[0].fc {
		return false
	}
	var switches, hides bool
	for _, node := range target.tree {
		if node.cmd == nil {
			return false
		}
		switches = switches || c.o.ViewTransitions[node.cmd.Class]
		for _, a := range c.actives(s, node.cmd) {
			if a.g == h.GameObject || slices.ContainsFunc(h.Parents, func(p fungus.Parent) bool { return p.GameObject == a.g }) {
				hides = !a.on
			}
		}
	}
	return switches && hides
}

func hotVar(k, i int) string { return fmt.Sprintf("$hot_s%d_%d", k, i) }

// upVar is whether the nth game object above scene k's hotspots that
// starts inactive, or that a SetActive switches, is active.
func upVar(k, n int) string { return fmt.Sprintf("$up_s%d_%d", k, n) }

// openVar is whether hotspot i of scene k may be offered after a block
// of the scene that shows an end card marks an ending: 1 until one does,
// then only once it is set active again, or one above it is.
func openVar(k, i int) string { return fmt.Sprintf("$open_s%d_%d", k, i) }

// hotCond is when hotspot i of scene s can be clicked: while it and
// every game object above it are active, as in Unity. Once a block of the scene that shows an end card marks an
// ending, it is offered only if set active after that.
func (c *fConv) hotCond(s *fungus.Scene, i int) string {
	k := s.Index
	terms := []string{hotVar(k, i) + " is 1"}
	if c.marks[k] {
		terms = append(terms, openVar(k, i)+" is 1")
	}
	for _, up := range s.Hotspots[i].Parents {
		if n, ok := c.gates[k][up.GameObject]; ok {
			terms = append(terms, upVar(k, n)+" is 1")
		}
	}
	return strings.Join(terms, " and ")
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// epilogue ends a passage that starts with tmpDepth going up: it goes
// down, and if the scene is still active, offers its available actions.
// Only view navigation can appear alongside an authored menu.
func (c *fConv) epilogue(p *fPass, k int) {
	p.line(fmt.Sprintf("<<set %s to %s - 1>>", tmpDepth, tmpDepth))
	if c.hasHot[k] {
		p.line(fmt.Sprintf("<<if %s is 0 and %s is 0>><<display \"s%d ~actions\">><<endif>>",
			tmpDepth, tmpGo, k))
	}
}

func (c *fConv) seenVar(fb *fBlock) string { return fmt.Sprintf("$seen_s%d_%d", fb.k, fb.si) }

// literal is a variable's saved value as Twee: a bool 1 or 0, a string
// quoted.
func (c *fConv) literal(kind string, v any) string {
	switch x := v.(type) {
	case bool:
		return strconv.Itoa(b2i(x))
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case string:
		return quote(x)
	}
	if kind == "String" {
		return `""`
	}
	return "0"
}

// quote is s as a Twee string.
func quote(s string) string {
	if !strings.Contains(s, `"`) {
		return `"` + noControls(s) + `"`
	}
	return singleQuote + strings.ReplaceAll(noControls(s), singleQuote, "\u2019") + singleQuote
}

// listeners are the blocks of scene s that a message reaches: those of
// flowchart fc, or of every flowchart if it is nil, that start on it.
// Of several, the one whose first SetVariable sets the number expect,
// if one does, is taken.
func (c *fConv) listeners(s *fungus.Scene, fc *fungus.Flowchart, msg string, expect int64) []*fBlock {
	var out []*fBlock
	for _, f := range s.Flowcharts {
		if fc != nil && f != fc {
			continue
		}
		for _, b := range f.Blocks {
			if b.Handler.Kind == fungus.HandlerMessage && b.Handler.Message == msg {
				out = append(out, c.blocks[b])
			}
		}
	}
	if len(out) > 1 && expect >= 0 {
		var pick []*fBlock
		for _, fb := range out {
			for _, cm := range fb.cmds {
				if cm.Class == fcSetVariable {
					if fInt(cm.F, "setOperator") == setAssign && fInt(cm.F, "integerData", "integerVal") == expect &&
						fRef(cm.F, "integerData", "integerRef").Null() {
						pick = append(pick, fb)
					}
					break
				}
			}
		}
		if len(pick) == 1 {
			return pick
		}
	}
	return out
}

// messagePass is the passage a message plays: its one block's, or one
// that shows each of its blocks; "" if it reaches none.
func (c *fConv) messagePass(s *fungus.Scene, fc *fungus.Flowchart, msg string, expect int64) string {
	ls := c.listeners(s, fc, msg, expect)
	switch len(ls) {
	case 0:
		return ""
	case 1:
		return ls[0].name
	}
	key := fmt.Sprintf("%d\x00%p\x00%s\x00%d", s.Index, fc, msg, expect)
	if n, ok := c.msgs[key]; ok {
		return n
	}
	c.notes["messages more than one block starts on"]++
	n := c.unique(fmt.Sprintf("s%d ~message %d", s.Index, len(c.msgs)+1))
	c.msgs[key] = n
	p := c.newPass(n, s.Index)
	for _, fb := range ls {
		c.site(p, fb.name, false, false)
	}
	return n
}

// saidName is the passage of a block played from a choice that has its
// first line as its reply: the block without that line.
func (c *fConv) saidName(fb *fBlock) string {
	if n, ok := c.said[fb]; ok {
		return n
	}
	n := c.unique(fb.name + " ~said")
	c.said[fb] = n
	c.saidTodo = append(c.saidTodo, fb)
	return n
}

// writeBlock writes a block's passage, or, if said, the one without its
// first line.
func (c *fConv) writeBlock(fb *fBlock, said bool) {
	name := fb.name
	if said {
		name = c.said[fb]
	}
	p := c.newPass(name, fb.k)
	p.line(fmt.Sprintf("<<set %s to %s + 1>>", tmpDepth, tmpDepth))
	if fb.seen {
		p.line(fmt.Sprintf("<<set %s to 1>>", c.seenVar(fb)))
	}
	p.line(fmt.Sprintf("<<set %s to 0; %s to 0>>", c.stopVar(fb, said), c.chainVar(fb, said)))
	st := fState{vals: map[*fungus.Var]int64{}, saved: map[string]int64{}}
	w := &fWriter{c: c, p: p, fb: fb, said: said}
	if said {
		w.skip = 1
	}
	w.seq(fb.tree, &st)
	// Non-blocking notifications are posted where their command runs.
	// Wait on the same notification before starting its follow-up.
	for _, offer := range w.offers {
		w.resolveOffer(offer, &st)
	}
	for i, d := range w.dispatches {
		p.line(fmt.Sprintf("<<if %s is %d and %s is 0>>", c.chainVar(fb, said), i+1, tmpGone))
		c.dispatch(p, fb.scene, d.ch, d.at, false)
		p.line("<<endif>>")
	}
	c.epilogue(p, fb.k)
	if len(w.offers) > 0 {
		// A repeated display of this block starts with no pending offers.
		body := p.body.String()
		p.body.Reset()
		for chunk := range slices.Chunk(w.offers, 16) {
			sets := make([]string, 0, len(chunk))
			for _, offer := range chunk {
				sets = append(sets, offer.pending+" to 0")
			}
			p.line("<<set " + strings.Join(sets, "; ") + ">>")
		}
		p.body.WriteString(body)
	}
}

// resolveOffer waits on an already announced offer once. An accepted
// offer advances to 2 and a declined offer to -1, so a later dispatch
// can distinguish either outcome from a branch that never made the offer.
func (w *fWriter) resolveOffer(offer fPictureOffer, st *fState) {
	p := w.p
	p.line(fmt.Sprintf("<<if %s is 1 and %s is 0>>", offer.pending, tmpGone))
	p.line(fmt.Sprintf("<<set %s to 0>>", offer.pending))
	first := offer.bubbles[0]
	first.text = "<<picturerequest " + offer.pending + ">>" + first.text
	w.say(offer.tag, []fBubble{first}, st)
	p.line("<<picturedecision " + offer.pending + ">>")
	p.line(fmt.Sprintf("<<if %s is 1>>", offer.pending))
	p.line(fmt.Sprintf("<<set %s to 2>>", offer.pending))
	w.say(offer.tag, offer.bubbles[1:], st)
	w.pictureAccepted(offer.command, w.c.o.Pictures[offer.command.Class], st)
	p.line("<<else>>")
	p.line(fmt.Sprintf("<<set %s to -1>>", offer.pending))
	p.line("<<endif>>")
	p.line("<<endif>>")
}

// stopVar and chainVar are the temporary variables of a block's
// passage, or of its passage without its first line, which may show the
// other: whether its path has stopped, and which chain it sends at its
// end.
func (c *fConv) stopVar(fb *fBlock, said bool) string {
	return fmt.Sprintf("_stop%d%s", fb.n, saidMark(said))
}
func (c *fConv) chainVar(fb *fBlock, said bool) string {
	return fmt.Sprintf("_chain%d%s", fb.n, saidMark(said))
}

func saidMark(said bool) string {
	if said {
		return "s"
	}
	return ""
}

// numbered are the numbers n for which a message prefix+n reaches a
// block of scene s, in order.
func (c *fConv) numbered(s *fungus.Scene, prefix string) []int64 {
	var out []int64
	for _, fc := range s.Flowcharts {
		for _, b := range fc.Blocks {
			if b.Handler.Kind != fungus.HandlerMessage {
				continue
			}
			rest, ok := strings.CutPrefix(b.Handler.Message, prefix)
			if !ok {
				continue
			}
			if n, err := strconv.ParseInt(rest, 10, 32); err == nil && strconv.FormatInt(n, 10) == rest && !slices.Contains(out, n) {
				out = append(out, n)
			}
		}
	}
	slices.Sort(out)
	return out
}

// dispatch writes the sending of a chain's message: at, the number
// saved under its key, if known, else -1. inline is a message sent
// where its command is, played then; else it is sent once the block
// ends, and may be reached by a link.
func (c *fConv) dispatch(p *fPass, s *fungus.Scene, ch FungusChain, at int64, inline bool) {
	send := func(n int64) {
		to := c.messagePass(s, nil, ch.Prefix+strconv.FormatInt(n, 10), n)
		if to == "" {
			c.notes["chain messages no block starts on"]++
			return
		}
		c.site(p, to, !inline, false)
	}
	if at >= 0 {
		send(at + int64(ch.Add))
		return
	}
	ns := c.numbered(s, ch.Prefix)
	if len(ns) == 0 {
		c.notes["chain messages no block starts on"]++
		return
	}
	v := c.pref(ch.Key)
	for i, n := range ns {
		if i == 0 {
			p.line(fmt.Sprintf("<<if %s is %d>>", v, n-int64(ch.Add)))
		} else {
			p.line(fmt.Sprintf("<<elseif %s is %d>>", v, n-int64(ch.Add)))
		}
		send(n)
	}
	p.line("<<endif>>")
}

// fWriter writes a block's commands into its passage.
type fWriter struct {
	c          *fConv
	p          *fPass
	fb         *fBlock
	skip       int  // leading lines already included in the choice reply
	said       bool // the passage is the block without its first line
	dispatches []fDispatch
	offers     []fPictureOffer
}

type fPictureOffer struct {
	pending, tag string
	bubbles      []fBubble
	command      *fungus.Cmd
}

type fDispatch struct {
	ch FungusChain
	at int64
}

// seq writes nodes; it reports whether a path through them may end the
// block, and whether every one does.
func (w *fWriter) seq(nodes []fNode, st *fState) (may, all bool) {
	var closers []string
	defer func() {
		for _, cl := range slices.Backward(closers) {
			w.p.line(cl)
		}
	}()
	for i, n := range nodes {
		if n.cmd != nil {
			view := w.viewArt(nodes, i)
			if n.cmd.Class == "Fungus.FadeUI" && (view != 0 || w.fadeBackdrop(n.cmd, nodes[i+1:])) {
				if duration := viewFadeDuration(n.cmd); duration > 0 {
					st.beat += duration
					w.writeBeat(st, 0.1)
				}
			}
			w.showView(view, st)
			m, a, closer := w.cmd(n.cmd, nodes[i+1:], st)
			if closer != "" {
				closers = append(closers, closer)
			}
			may = may || m
			if a {
				if i < len(nodes)-1 {
					w.c.notes["commands after a block stops"] += len(nodes) - 1 - i
				}
				return true, true
			}
			continue
		}
		hasElse := false
		var after *fState
		bAll := true
		bMay := false
		for j, br := range n.branches {
			switch {
			case br.cond == nil:
				hasElse = true
				w.p.line("<<else>>")
			case j == 0:
				w.p.line("<<if " + w.cond(br.cond) + ">>")
			default:
				w.p.line("<<elseif " + w.cond(br.cond) + ">>")
			}
			bs := st.clone()
			m, a := w.seq(br.body, &bs)
			bMay = bMay || m
			bAll = bAll && a
			if !a {
				if after == nil {
					after = &bs
				} else {
					m := after.meet(bs)
					after = &m
				}
			}
		}
		w.p.line("<<endif>>")
		if !hasElse {
			bAll = false
			if after == nil {
				after = st
			} else {
				m := after.meet(*st)
				after = &m
			}
		}
		may = may || bMay
		if bAll {
			if i < len(nodes)-1 {
				w.c.notes["commands after a block stops"] += len(nodes) - 1 - i
			}
			return true, true
		}
		*st = *after
		if bMay && i < len(nodes)-1 {
			w.p.line(fmt.Sprintf("<<if %s is 0>>", w.c.stopVar(w.fb, w.said)))
			closers = append(closers, "<<endif>>")
		}
	}
	return may, false
}

// stop writes the end of the block's path.
func (w *fWriter) stop() {
	w.p.line(fmt.Sprintf("<<set %s to 1>>", w.c.stopVar(w.fb, w.said)))
}

// varOf is the Twee variable a reference names, "" if none.
func (w *fWriter) varOf(p unity.PPtr) (string, *fungus.Var) {
	v := w.fb.scene.Var(p)
	if v == nil {
		return "", nil
	}
	return w.c.vars[v], v
}

// dataKind is the field prefix of a variable kind's data, as
// integerData, and whether the converter reads it.
func dataKind(kind string) (string, bool) {
	switch kind {
	case "Integer", "Boolean", "Float", "String":
		return strings.ToLower(kind[:1]) + kind[1:], true
	}
	return "", false
}

// operand is a command's data of a kind as Twee: a variable or a value.
func (w *fWriter) operand(f layout.Value, field, kind string) string {
	pre, _ := dataKind(kind)
	if field == "" {
		field = pre + "Data"
	}
	if r := fRef(f, field, pre+"Ref"); !r.Null() {
		if n, _ := w.varOf(r); n != "" {
			return n
		}
		w.c.skipped["references to a variable that isn't there"]++
		return "0"
	}
	v := fField(f, field, pre+"Val")
	switch v.Kind {
	case layout.KindBool:
		return strconv.Itoa(b2i(v.Bool))
	case layout.KindInt:
		return strconv.FormatInt(v.Int, 10)
	case layout.KindUint:
		return strconv.FormatUint(v.Uint, 10)
	case layout.KindFloat:
		return strconv.FormatFloat(v.Float, 'f', -1, 64)
	case layout.KindString:
		return quote(v.String)
	}
	return "0"
}

// newerFungus reports whether a command's variable is given only in the
// form Fungus 3.13 and later save it, which isn't read: an anyVar's
// variable, or a list of conditions, in place of its own variable.
func newerFungus(f layout.Value) bool {
	if !fRef(f, "variable").Null() {
		return false
	}
	return !fRef(f, "anyVar", "variable").Null() || len(fField(f, "conditions").Items) > 0
}

// cond is an If's or ElseIf's condition.
func (w *fWriter) cond(cm *fungus.Cmd) string {
	if newerFungus(cm.F) {
		w.c.notes["If and ElseIf commands in the form newer Fungus saves, which isn't read, taken as false"]++
		return "0 is 1"
	}
	n, v := w.varOf(fRef(cm.F, "variable"))
	op := fInt(cm.F, "compareOperator")
	_, ok := dataKind(kindOf2(v))
	if n == "" || !ok || op < 0 || int(op) >= len(compareOps) {
		w.c.skipped["conditions that can't be read, taken as false"]++
		return "0 is 1"
	}
	return fmt.Sprintf("%s %s %s", n, compareOps[op], w.operand(cm.F, "", v.Kind))
}

func kindOf2(v *fungus.Var) string {
	if v == nil {
		return ""
	}
	return v.Kind
}

// owed writes the beat owed before a line.
func (w *fWriter) owed(st *fState) {
	w.writeBeat(st, minWait)
}

func (w *fWriter) writeBeat(st *fState, minimum float64) {
	if st.beat >= minimum {
		w.p.line(fmt.Sprintf("<<beat %ss>>", strconv.FormatFloat(math.Round(min(st.beat, 3600)*10)/10, 'f', -1, 64)))
	}
	st.beat = 0
}

// say writes lines in tag.
func (w *fWriter) say(tag string, bubbles []fBubble, st *fState) {
	for _, b := range bubbles {
		st.beat += b.beat
		if b.text == "" {
			continue
		}
		if w.skip > 0 {
			w.skip--
			continue
		}
		if b.fade > 0 {
			st.beat += b.fade
			w.writeBeat(st, 0.1)
		} else {
			w.owed(st)
		}
		if tag == unnamedTag {
			w.p.line(tag + b.text)
		} else if tag != "" {
			w.p.line("<" + tag + ">" + b.text + "</" + tag + ">")
		} else {
			w.p.line(b.text)
		}
	}
}

// pictureAccepted writes the saves and dispatch performed when a picture opens.
func (w *fWriter) pictureAccepted(cm *fungus.Cmd, pic FungusPicture, st *fState) {
	c, p, f := w.c, w.p, cm.F
	if !(pic.Final != "" && fBool(f, pic.Final)) {
		for _, sv := range c.o.Takes[cm.Class] {
			v := strconv.Itoa(sv.Add)
			if sv.From != "" {
				v = c.pref(sv.From)
				switch {
				case sv.Add > 0:
					v += fmt.Sprintf(" + %d", sv.Add)
				case sv.Add < 0:
					v += fmt.Sprintf(" - %d", -sv.Add)
				}
			}
			p.line(fmt.Sprintf("<<set %s to %s>>", c.pref(sv.Key), v))
			delete(st.saved, sv.Key)
		}
	}
	if ch, ok := c.o.Chains[cm.Class]; ok && ch.AtEnd && !(pic.Final != "" && fBool(f, pic.Final)) && !(ch.Final != "" && fBool(f, ch.Final)) {
		at := int64(-1)
		if n, ok := st.saved[ch.Key]; ok {
			at = n
		}
		w.dispatches = append(w.dispatches, fDispatch{ch, at})
		p.line(fmt.Sprintf("<<set %s to %d>>", c.chainVar(w.fb, w.said), len(w.dispatches)))
	}
}

// revealedView recognizes narration immediately followed by activating
// and fading in one UI image. Other sprite swaps are presentation only.
func (w *fWriter) revealedView(following []fNode) int64 {
	if w.c.o.PictureName == nil || len(following) < 2 {
		return 0
	}
	activate, fade := following[0].cmd, following[1].cmd
	if activate == nil || activate.Class != fcSetActive || fade == nil || fade.Class != "Fungus.FadeUI" {
		return 0
	}
	scene := w.fb.scene
	active := w.c.actives(scene, activate)
	targets, _ := fade.F.Field("targetObjects")
	alpha := fField(fade.F, "targetAlpha", "floatVal").Float
	if len(active) != 1 || !active[0].on || len(targets.Items) != 1 ||
		targets.Items[0].PPtr != active[0].g || alpha <= 0 || !fRef(fade.F, "targetAlpha", "floatRef").Null() {
		return 0
	}
	if w.fadeBackdrop(fade, following[2:]) {
		return 0
	}
	id := active[0].g.PathID
	if scene.UISprites[id].Null() {
		return 0
	}
	return id
}

// transitionTarget is the one view a transition activates.
func (w *fWriter) transitionTarget(cm *fungus.Cmd) unity.PPtr {
	var target unity.PPtr
	for _, a := range w.c.actives(w.fb.scene, cm) {
		if a.on {
			if !target.Null() {
				return unity.PPtr{}
			}
			target = a.g
		}
	}
	return target
}

// preparedViewArt is a large child enabled just before its enclosing
// view is shown. The transition reveals the child and its backdrop together.
func (w *fWriter) preparedViewArt(prepare, transition *fungus.Cmd) int64 {
	if prepare == nil || prepare.Class != fcSetActive || transition == nil || !w.c.o.ViewTransitions[transition.Class] {
		return 0
	}
	scene := w.fb.scene
	active := w.c.actives(scene, prepare)
	if len(active) != 1 || !active[0].on {
		return 0
	}
	child := active[0].g.PathID
	parent := w.transitionTarget(transition)
	if parent.Null() || !scene.LargeArt[child] || scene.RevealBackdrops[child] ||
		!slices.Contains(scene.ArtParents[child], parent.PathID) {
		return 0
	}
	return child
}

// viewArt follows authored reveals, scene transitions and large panels
// toggled on directly. A thought can carry the image for an adjacent fade.
func (w *fWriter) viewArt(nodes []fNode, i int) int64 {
	cm := nodes[i].cmd
	scene := w.fb.scene
	if w.c.o.ViewTransitions[cm.Class] {
		if i > 0 {
			if child := w.preparedViewArt(nodes[i-1].cmd, cm); child != 0 {
				return child
			}
		}
		target := w.transitionTarget(cm).PathID
		if scene.LargeArt[target] && !scene.RevealBackdrops[target] {
			return target
		}
		return 0
	}
	if cm.Class == "Fungus.FadeUI" {
		if w.fadeBackdrop(cm, nodes[i+1:]) {
			return 0
		}
		if i >= 2 {
			before := nodes[i-2].cmd
			if before != nil && before.Is(fcSay) && w.c.tags[w.c.key(before)].Italic &&
				w.revealedView(nodes[i-1:]) != 0 {
				return 0
			}
		}
		return fadeArt(scene, cm)
	}
	if cm.Class == fcSetActive {
		if i+1 < len(nodes) && w.preparedViewArt(cm, nodes[i+1].cmd) != 0 {
			return 0
		}
		active := w.c.actives(scene, cm)
		if len(active) == 1 && active[0].on && scene.LargeArt[active[0].g.PathID] &&
			!scene.RevealBackdrops[active[0].g.PathID] {
			id := active[0].g.PathID
			for _, n := range nodes[i+1:] {
				if n.cmd == nil || n.cmd.Is(fcSay) || n.cmd.Class == fcMenu ||
					n.cmd.Class == fcCall || n.cmd.Class == fcInvoke {
					break
				}
				if fadeArt(scene, n.cmd) == id {
					return 0
				}
			}
			return id
		}
	}
	return 0
}

// fadeBackdrop identifies a known backdrop or one followed immediately
// by activation of the artwork it contains.
func (w *fWriter) fadeBackdrop(cm *fungus.Cmd, following []fNode) bool {
	scene := w.fb.scene
	parent := fadeArt(scene, cm)
	if parent == 0 {
		return false
	}
	if scene.RevealBackdrops[parent] {
		return true
	}
	for _, n := range following {
		if n.cmd == nil || n.cmd.Class != fcSetActive {
			break
		}
		for _, a := range w.c.actives(scene, n.cmd) {
			if a.on && scene.LargeArt[a.g.PathID] && slices.Contains(scene.ArtParents[a.g.PathID], parent) {
				return true
			}
		}
	}
	return false
}

func viewFadeDuration(cm *fungus.Cmd) float64 {
	if !fRef(cm.F, "duration", "floatRef").Null() {
		return 0
	}
	return max(0, fField(cm.F, "duration", "floatVal").Float)
}

func fadeArt(scene *fungus.Scene, cm *fungus.Cmd) int64 {
	if cm.Class != "Fungus.FadeUI" || fField(cm.F, "targetAlpha", "floatVal").Float <= 0 ||
		!fRef(cm.F, "targetAlpha", "floatRef").Null() {
		return 0
	}
	targets, _ := cm.F.Field("targetObjects")
	if len(targets.Items) != 1 {
		return 0
	}
	target := targets.Items[0].PPtr
	if target.FileID != 0 || !scene.LargeArt[target.PathID] {
		return 0
	}
	return target.PathID
}

func (w *fWriter) showView(id int64, st *fState) {
	if id == 0 || w.fb.scene.UISprites[id].Null() || w.c.o.PictureName == nil {
		return
	}
	w.owed(st)
	w.p.line(viewImage(w.viewPictureName(id)))
}

func (w *fWriter) viewPictureName(id int64) string {
	if name := w.c.o.ViewPictureName; name != nil {
		return name(w.fb.scene, id)
	}
	return w.c.o.PictureName(w.fb.scene, w.fb.scene.UISprites[id])
}

func viewImage(name string) string {
	return "<<img " + strconv.Quote(name) + ">>"
}

// cmd writes a command. It reports whether it may end the block's path,
// and whether it does, and a line that must close the rest of the path.
func (w *fWriter) cmd(cm *fungus.Cmd, following []fNode, st *fState) (may, all bool, closer string) {
	c := w.c
	p := w.p
	f := cm.F
	if pic, ok := c.o.Pictures[cm.Class]; ok {
		w.skip = 0
		text := w.text(fStr(f, pic.Text), false)
		img := ""
		if r := fRef(f, pic.Sprite); !r.Null() {
			name := ""
			if c.o.PictureName != nil {
				name = c.o.PictureName(w.fb.scene, r)
			} else {
				name = fmt.Sprintf("sprite:%s:%d:%d", w.fb.scene.File, r.FileID, r.PathID)
			}
			if strings.ContainsAny(name, " \t") {
				name = `"` + strings.ReplaceAll(name, `"`, "") + `"`
			}
			macro := "img"
			if pic.Offer {
				macro = "offerimg"
			}
			img = "<<" + macro + " " + name + ">>"
		}
		var bs []fBubble
		for i, b := range text {
			if i == 0 {
				b.text = img + b.text
			}
			bs = append(bs, b)
		}
		if len(bs) == 0 && img != "" {
			caption := ""
			if pic.Offer {
				caption = "[" + IncomingPicturePrompt + "]"
			}
			bs = []fBubble{{text: img + caption}}
		}
		if pic.Offer && pic.Continues && len(bs) > 0 {
			if img == "" {
				bs[0].text = "<<offertext>>" + bs[0].text
			}
			pending := fmt.Sprintf("_offer%d%s_%d", w.fb.n, saidMark(w.said), len(w.offers)+1)
			w.offers = append(w.offers, fPictureOffer{pending, c.tagOf(w.fb, cm), bs, cm})
			w.owed(st)
			prompt := c.o.PicturePrompts[cm.Class][w.fb.scene]
			if prompt == "" && img == "" {
				prompt = "Incoming Note"
			}
			if prompt != "" {
				prompt = verbatimMarks[:1] + prompt + verbatimMarks[1:]
			}
			p.line("<<picturerequest " + pending + ">>" + prompt)
			p.line(fmt.Sprintf("<<set %s to 1>>", pending))

			for _, sv := range c.o.Takes[cm.Class] {
				delete(st.saved, sv.Key)
			}
			return
		}
		w.say(c.tagOf(w.fb, cm), bs, st)
		w.pictureAccepted(cm, pic, st)
		return
	}
	if cm.Is(fcSay) {
		speaker := c.tags[c.key(cm)]
		bs := w.text(fStr(f, "storyText"), speaker.Italic)
		if speaker.Italic && len(bs) > 0 {
			if id := w.revealedView(following); id != 0 {
				name := w.viewPictureName(id)
				last := &bs[len(bs)-1]
				last.text = viewImage(name) + last.text
				last.fade = viewFadeDuration(following[1].cmd)
			}
		}
		w.say(c.tagOf(w.fb, cm), bs, st)
		return
	}
	w.skip = 0
	if field, ok := c.o.SceneLoads[cm.Class]; ok {
		return w.load(fStr(f, field), st)
	}
	if keys, ok := c.o.Wipes[cm.Class]; ok {
		var sets []string
		for _, k := range c.prefKeys {
			if !slices.Contains(keys, k) {
				sets = append(sets, c.prefs[k]+" to 0")
				if c.o.LoadHasKey {
					sets = append(sets, c.hasVar(k)+" to 0")
				}
				delete(st.saved, k)
			}
		}
		for chunk := range slices.Chunk(sets, 16) {
			p.line("<<set " + strings.Join(chunk, "; ") + ">>")
		}
		st.wiped = true
		return
	}
	if ch, ok := c.o.Chains[cm.Class]; ok {
		if ch.Final != "" && fBool(f, ch.Final) {
			return
		}
		at := int64(-1)
		if n, ok := st.saved[ch.Key]; ok {
			at = n
		}
		if ch.AtEnd {
			w.dispatches = append(w.dispatches, fDispatch{ch, at})
			p.line(fmt.Sprintf("<<set %s to %d>>", c.chainVar(w.fb, w.said), len(w.dispatches)))
			return
		}
		var guards []string
		for _, offer := range w.offers {
			if chain, ok := c.o.Chains[offer.command.Class]; ok && chain.Key == ch.Key && chain.Prefix == ch.Prefix {
				w.resolveOffer(offer, st)
				guards = append(guards, offer.pending+" is not -1")
			}
		}
		if len(guards) > 0 {
			p.line("<<if " + strings.Join(guards, " and ") + ">>")
		}
		c.dispatch(p, w.fb.scene, ch, at, true)
		if len(guards) > 0 {
			p.line("<<endif>>")
		}
		st.forgetAll()
		// The rest is played only if the block reached hasn't gone on.
		p.line(fmt.Sprintf("<<if %s is 0>>", tmpGone))
		return false, false, "<<endif>>"
	}
	if field, ok := c.o.Achievements[cm.Class]; ok {
		id := fInt(f, field)
		p.line(fmt.Sprintf("<<set %s to %d>>", endVar, id+1))
		st.ach, st.achKnown, st.achSet = id, true, true
		// Once a block that shows an end card marks an ending, the
		// scene's hotspots are offered only as they are set active
		// again: the card covers the rest.
		var sets []string
		for i := range w.fb.scene.Hotspots {
			if c.closes[w.fb] {
				sets = append(sets, openVar(w.fb.k, i)+" to 0")
			}
		}
		for chunk := range slices.Chunk(sets, 16) {
			p.line("<<set " + strings.Join(chunk, "; ") + ">>")
		}
		return
	}
	switch cm.Class {
	case fcMenu:
		w.menu(cm, st)
	case fcClearMenu:
		p.line(fmt.Sprintf("<<set %s to 0>>", tmpMenu))
		c.notes["ClearMenu commands, which can't take back a choice already offered"]++
	case fcWait:
		d := fField(f, "_duration", "floatVal").Float
		if r := fRef(f, "_duration", "floatRef"); !r.Null() {
			c.notes["Waits of a variable's length"]++
			return
		}
		if d < minWait {
			c.notes["Waits under a second"]++
			return
		}
		c.notes["Waits of a second or more, played as beats"]++
		st.beat += d
	case fcWaitFrames, fcComment, fcLabel:
	case fcSetVariable:
		w.set(cm, st)
	case fcRandomInt:
		n, v := w.varOf(fRef(f, "variable"))
		if n == "" {
			c.skipped["RandomInteger commands with no variable"]++
			return
		}
		delete(st.vals, v)
		p.line(fmt.Sprintf("<<set %s to random(%s, %s - 1)>>", n,
			w.operand(f, "minValue", "Integer"), w.operand(f, "maxValue", "Integer")))
	case fcSaveVariable:
		n, v := w.varOf(fRef(f, "variable"))
		key := fStr(f, "key")
		if n == "" || key == "" {
			c.skipped["SaveVariable commands with no variable or key"]++
			return
		}
		pv := c.pref(key)
		p.line(fmt.Sprintf("<<set %s to %s>>", pv, n))
		if c.o.LoadHasKey {
			p.line(fmt.Sprintf("<<set %s to 1>>", c.hasVar(key)))
		}
		if x, ok := st.vals[v]; ok {
			st.saved[key] = x
		} else {
			delete(st.saved, key)
		}
		if st.wiped {
			c.keep(key)
		}
	case fcLoadVariable:
		n, v := w.varOf(fRef(f, "variable"))
		key := fStr(f, "key")
		if n == "" || key == "" {
			c.skipped["LoadVariable commands with no variable or key"]++
			return
		}
		pv := c.pref(key)
		set := fmt.Sprintf("<<set %s to %s>>", n, pv)
		if v.Kind == "Boolean" {
			set = fmt.Sprintf("<<if %s is 1>><<set %s to 1>><<else>><<set %s to 0>><<endif>>", pv, n, n)
		}
		if c.o.LoadHasKey {
			set = fmt.Sprintf("<<if %s is 1>>%s<<endif>>", c.hasVar(key), set)
		}
		p.line(set)
		if x, ok := st.saved[key]; ok {
			st.vals[v] = x
		} else {
			delete(st.vals, v)
		}
	case fcCall:
		return w.call(cm, st)
	case fcInvoke:
		t, run, ok := c.runOf(w.fb, cm)
		if !ok {
			c.notes[cm.Class+" commands"]++
			return
		}
		if t == nil {
			c.skipped["InvokeMethods that start no block"]++
			return
		}
		c.forget(st, t)
		if run.Stops && t.fc == w.fb.fc {
			c.site(w.p, t.name, true, true)
			w.stop()
			return true, true, ""
		}
		c.notes["InvokeMethods that start a block at once, played in turn"]++
		site := c.site(w.p, t.name, false, false)
		site.waits = true
		w.p.line(phMark + phGuard + strconv.Itoa(site.id) + phMark)
		return false, false, phMark + phClose + strconv.Itoa(site.id) + phMark
	case fcStop, fcStopFlow:
		w.stop()
		return true, true, ""
	case fcSendMessage:
		var fc *fungus.Flowchart
		if fInt(f, "messageTarget") == 0 {
			fc = w.fb.fc
		}
		to := c.messagePass(w.fb.scene, fc, fStr(f, "_message", "stringVal"), -1)
		if to == "" {
			c.notes["SendMessage commands no block starts on"]++
			return
		}
		s := c.site(p, to, false, false)
		st.forgetAll()
		s.waits = true
		p.line(phMark + phGuard + strconv.Itoa(s.id) + phMark)
		return false, false, phMark + phClose + strconv.Itoa(s.id) + phMark
	case fcSetText:
		if !c.renames[cm] {
			c.notes[cm.Class+" commands"]++
		}
	default:
		if (cm.Class == fcSetActive || c.o.Actives[cm.Class] != nil) && w.hotspot(cm, st) {
			return
		}
		c.notes[cm.Class+" commands"]++
	}
	return
}

// hotspot writes the SetActives of a command, a SetActive or one whose
// code sets game objects active, of hotspots' game objects or of ones
// above them; false if it sets none. One set active with no ending
// marked on every way there, by st, nor on every way on before the
// reader can act, is noted in c.early.
func (w *fWriter) hotspot(cm *fungus.Cmd, st *fState) bool {
	k := w.fb.k
	var sets []string
	for _, a := range w.c.actives(w.fb.scene, cm) {
		g, on := a.g, a.on
		for i, h := range w.fb.scene.Hotspots {
			if h.GameObject == g {
				sets = append(sets, fmt.Sprintf("%s to %d", hotVar(k, i), b2i(on)))
				if on && !st.achSet && !w.c.markedNext(w.fb, cm) {
					w.c.early[hotVar(k, i)] = true
				}
			}
		}
		if n, ok := w.c.gates[k][g]; ok {
			sets = append(sets, fmt.Sprintf("%s to %d", upVar(k, n), b2i(on)))
			if on && !st.achSet && !w.c.markedNext(w.fb, cm) {
				w.c.early[upVar(k, n)] = true
			}
		}
		if on && w.c.marks[k] {
			for i, h := range w.fb.scene.Hotspots {
				if h.GameObject == g || slices.ContainsFunc(h.Parents, func(p fungus.Parent) bool { return p.GameObject == g }) {
					sets = append(sets, openVar(k, i)+" to 1")
				}
			}
		}
	}
	if len(sets) == 0 {
		return false
	}
	w.p.line("<<set " + strings.Join(sets, "; ") + ">>")
	return true
}

func (c *fConv) hasVar(key string) string {
	if v, ok := c.has[key]; ok {
		return v
	}
	v := c.varName("pph_" + key)
	c.has[key] = v
	return v
}

// set writes a SetVariable.
func (w *fWriter) set(cm *fungus.Cmd, st *fState) {
	if newerFungus(cm.F) {
		w.c.notes["SetVariable commands in the form newer Fungus saves, which isn't read"]++
		return
	}
	n, v := w.varOf(fRef(cm.F, "variable"))
	_, ok := dataKind(kindOf2(v))
	if n == "" || !ok {
		w.c.skipped["SetVariable commands with no variable that can be set"]++
		return
	}
	x := w.operand(cm.F, "", v.Kind)
	op := fInt(cm.F, "setOperator")
	delete(st.vals, v)
	var e string
	switch op {
	case setAssign:
		e = x
		if k, err := strconv.ParseInt(x, 10, 64); err == nil {
			st.vals[v] = k
		}
	case setNegate:
		if v.Kind == "Boolean" {
			e = "1 - " + x
		} else {
			e = "0 - " + x
		}
	case setAdd:
		e = n + " + " + x
	case setSubtract:
		e = n + " - " + x
	case setMultiply:
		e = n + " * " + x
	case setDivide:
		if v.Kind == "Integer" {
			e = fmt.Sprintf("(%s - %s %% %s) / %s", n, n, x, x)
		} else {
			e = n + " / " + x
		}
	default:
		w.c.skipped["SetVariable commands of an unknown operator"]++
		return
	}
	w.p.line(fmt.Sprintf("<<set %s to %s>>", n, e))
}

// call writes a Call.
func (w *fWriter) call(cm *fungus.Cmd, st *fState) (may, all bool, closer string) {
	c := w.c
	s := w.fb.scene
	mode := fInt(cm.F, "callMode")
	t := c.blocks[s.Block(fRef(cm.F, "targetBlock"))]
	stops := mode == callStop || mode == callStopThenCall
	if t == nil {
		c.skipped["Calls to no block"]++
		if stops {
			w.stop()
			return true, true, ""
		}
		return
	}
	if fInt(cm.F, "startIndex") != 0 {
		c.notes["Calls that start part way into a block, played from its start"]++
	}
	if t == w.fb && !stops {
		// Fungus plays a block's call of itself, in any mode, as a jump
		// back to its first command: nothing after it is played. One
		// that waits or goes on is a link back to the block's start if
		// it may be one; if not, it is left out and what follows it is
		// played.
		c.forget(st, t)
		site := c.site(w.p, t.name, true, true)
		site.self = true
		site.stop = fmt.Sprintf("<<set %s to 1>>", c.stopVar(w.fb, w.said))
		w.p.line(phMark + phLink + strconv.Itoa(site.id) + phMark)
		w.p.line(fmt.Sprintf("<<if %s is 0>>", c.stopVar(w.fb, w.said)))
		return true, false, "<<endif>>"
	}
	if mode == callContinue {
		c.notes["Calls that go on at once, played in turn"]++
	}
	c.forget(st, t)
	if stops {
		c.site(w.p, t.name, true, true)
		w.stop()
		return true, true, ""
	}
	site := c.site(w.p, t.name, false, false)
	site.waits = true
	w.p.line(phMark + phGuard + strconv.Itoa(site.id) + phMark)
	return false, false, phMark + phClose + strconv.Itoa(site.id) + phMark
}

// runOf is the block an InvokeMethod command of block fb starts, by a
// method of Runs, and the method; nil if it names a block that isn't
// there, and false if the method isn't one of Runs.
func (c *fConv) runOf(fb *fBlock, cm *fungus.Cmd) (*fBlock, FungusRun, bool) {
	// Its class is named first in its assembly-qualified name, "Class,
	// Assembly, Version=…".
	class, _, _ := strings.Cut(fStr(cm.F, "targetComponentAssemblyName"), ",")
	run, ok := c.o.Runs[strings.TrimSpace(class)+"::"+fStr(cm.F, "targetMethod")]
	params, _ := cm.F.Field("methodParameters")
	if !ok || len(params.Items) != run.Params || run.Flowchart < 0 || run.Flowchart >= run.Params {
		return nil, run, false
	}
	name := run.Block
	if name == "" {
		if run.BlockArg < 0 || run.BlockArg >= run.Params {
			return nil, run, false
		}
		name = fStr(params.Items[run.BlockArg], "objValue", "stringValue")
	}
	fc := fb.scene.Flowchart(fRef(params.Items[run.Flowchart], "objValue", "objectValue"))
	if fc == nil {
		return nil, run, true
	}
	for _, b := range fc.Blocks {
		if b.Name == name {
			return c.blocks[b], run, true
		}
	}
	return nil, run, true
}

// load writes the loading of scene name: its start, or, for a scene
// with no flowchart, as the title is, an ending.
func (w *fWriter) load(name string, st *fState) (may, all bool, closer string) {
	c := w.c
	var to *fungus.Scene
	for _, s := range c.g.Scenes {
		base := s.Path[strings.LastIndexAny(s.Path, "/\\")+1:]
		if strings.EqualFold(s.Path, name) || strings.EqualFold(strings.TrimSuffix(base, ".unity"), name) {
			to = s
			break
		}
	}
	if to == nil {
		c.skipped["scene loads of a scene that isn't there"]++
		w.stop()
		return true, true, ""
	}
	w.p.goes = true
	if w.p.menus > 0 {
		c.notes["scene loads after a choice is offered"]++
	}
	set := fmt.Sprintf("<<set %s to 1; %s to 1>>", tmpGo, tmpGone)
	if len(to.Flowcharts) > 0 {
		dst := fmt.Sprintf("s%d", to.Index)
		c.linked[dst] = true
		w.p.line(set + "[[" + dst + "]]")
		w.stop()
		return true, true, ""
	}
	end := func(id int64, known bool) string {
		n := noMark
		if known {
			n = "ending " + strconv.FormatInt(id, 10)
		}
		c.endings[n] = true
		return set + "[[" + n + "]]"
	}
	switch {
	case st.achKnown:
		w.p.line(end(st.ach, true))
	case len(c.achs) == 0:
		w.p.line(end(0, false))
	default:
		ids := c.achs
		if st.achSet {
			ids = ids[:len(ids)-1]
		}
		for i, id := range ids {
			if i == 0 {
				w.p.line(fmt.Sprintf("<<if %s is %d>>", endVar, id+1))
			} else {
				w.p.line(fmt.Sprintf("<<elseif %s is %d>>", endVar, id+1))
			}
			w.p.line(end(id, true))
		}
		if st.achSet { // one of them is set: the last needs no test
			w.p.line("<<else>>")
			w.p.line(end(c.achs[len(c.achs)-1], true))
		} else {
			w.p.line("<<else>>")
			w.p.line(end(0, false))
		}
		w.p.line("<<endif>>")
	}
	w.stop()
	return true, true, ""
}

// menu writes a Menu: a choice, offered once the game is idle.
func (w *fWriter) menu(cm *fungus.Cmd, st *fState) {
	c := w.c
	f := cm.F
	t := c.blocks[w.fb.scene.Block(fRef(f, "targetBlock"))]
	label := linkText(plainOf(fStr(f, "text")))
	if t == nil || label == "" {
		c.skipped["Menu options with no block or no text"]++
		return
	}
	var conds []string
	if fBool(f, "hideIfVisited") {
		conds = append(conds, c.seenVar(t)+" is 0")
	}
	for _, o := range []struct {
		field string
		show  bool
	}{{"interactable", true}, {"hideThisOption", false}} {
		if _, ok := f.Field(o.field); !ok { // an older Fungus's Menu has neither
			continue
		}
		if r := fRef(f, o.field, "booleanRef"); !r.Null() {
			n, _ := w.varOf(r)
			if n == "" {
				continue
			}
			conds = append(conds, fmt.Sprintf("%s is %d", n, b2i(o.show)))
		} else if fBool(f, o.field, "booleanVal") != o.show {
			c.notes["Menu options never shown"]++
			return
		}
	}
	to, reply := t.name, ""
	if replies := c.reply(t); len(replies) > 0 {
		to = c.saidName(t)
		reply = "^" + replies[0]
		if len(replies) > 1 {
			reply += replyKeySeparator + strconv.Itoa(len(replies)-1) + replyKeySeparator + JoinSentences(replies)
		}
	}
	c.linked[to] = true
	w.p.menus++
	l := fmt.Sprintf("<<choice [[%s%s|%s]]>><<set %s to 1>>", label, reply, to, tmpMenu)
	if len(conds) > 0 {
		l = "<<if " + strings.Join(conds, " and ") + ">>" + l + "<<endif>>"
	}
	w.owed(st)
	w.p.line(l)
}

// reply collects the contiguous opening lines that can be sent as a
// choice reply. Stop at another speaker, a timed beat or a variable.
func (c *fConv) reply(t *fBlock) []string {
	var lines []string
	if c.o.Player == "" {
		return nil
	}
	for _, node := range t.tree {
		cm := node.cmd
		if cm == nil || !cm.Is(fcSay) || !strings.EqualFold(c.tagOf(t, cm), c.o.Player) {
			break
		}
		for _, b := range bubbles(fStr(cm.F, "storyText"), func(string) string { return "x" }, map[string]int{}, false) {
			line := linkText(b.plain)
			if line == "" || b.vars || b.beat > 0 || b.text == "" {
				return lines
			}
			lines = append(lines, line)
		}
	}
	return lines
}

// sentenceGaps are the marks a line can end in that already part it
// from the next: a sentence's end, or a comma, colon, semicolon or dash.
const sentenceGaps = ".?!…,:;-–—"

// JoinSentences joins consecutive outgoing lines, preserving authored
// punctuation and adding a period between lines when a line ends in none.
func JoinSentences(lines []string) string {
	var text strings.Builder
	for i, line := range lines {
		if i > 0 {
			prev := strings.TrimRight(lines[i-1], "\"'”’)] \t")
			if r, _ := utf8.DecodeLastRuneInString(prev); !strings.ContainsRune(sentenceGaps, r) {
				text.WriteByte('.')
			}
			text.WriteByte(' ')
		}
		text.WriteString(line)
	}
	return text.String()
}

// fBubble is a line of a Say: its text as Twee, as plain text, whether
// it shows a variable, and the beat owed before it.
type fBubble struct {
	text, plain string
	vars        bool
	beat        float64
	fade        float64
}

// fungusTag is a Fungus text tag, {name}, {name=value} or {/name}, or a
// Unity rich text tag.
var fungusTag = regexp.MustCompile(`\{(/?)([^{}=]*)(?:=([^{}]*))?\}|</?(?i:b|i|color|size)(?:=[^<>]*)?>|\r?\n`)

// FungusTags are the tags and line breaks of a Fungus line, which its
// translation keeps, in order.
func FungusTags(text string) []string { return fungusTag.FindAllString(text, -1) }

// The Fungus text tags by what the converter does with them.
var (
	fungusSplits  = map[string]bool{"wc": true, "wi": true, "wp": true, "c": true, "x": true}
	fungusDropped = map[string]bool{"s": true, "color": true, "size": true, "vpunch": true, "hpunch": true, "punch": true,
		"flash": true, "audio": true, "audioloop": true, "audiopause": true, "audiostop": true, "m": true, "wvo": true,
		"shake": true}
)

// bubbles splits a Say's text into its lines; varOf names a variable
// {$Key} shows, "" if there is none.
func bubbles(text string, varOf func(string) string, notes map[string]int, forceItalic bool) []fBubble {
	var out []fBubble
	var b strings.Builder     // the line as Twee
	var plain strings.Builder // and as plain text
	vars := false
	beat := 0.0
	italic, bold := forceItalic, false
	open := func() {
		if bold {
			b.WriteString("**")
		}
		if italic {
			b.WriteString("_")
		}
	}
	flush := func() {
		pt := strings.Join(strings.Fields(plain.String()), " ")
		if pt != "" || vars {
			if italic {
				b.WriteString("_")
			}
			if bold {
				b.WriteString("**")
			}
			out = append(out, fBubble{text: strings.TrimSpace(b.String()), plain: pt, vars: vars, beat: beat})
			beat = 0
		}
		b.Reset()
		plain.Reset()
		vars = false
		open()
	}
	lit := func(t string) {
		t = noControls(t)
		if b.Len() == 0 || strings.TrimSpace(plain.String()) == "" {
			t = strings.TrimLeft(t, " \t")
		}
		if t == "" {
			return
		}
		plain.WriteString(t)
		if needsVerbatim(t) || strings.ContainsAny(t, "&") {
			t = verbatimMarks[:1] + t + verbatimMarks[1:]
		}
		b.WriteString(t)
	}
	open()
	last := 0
	for _, m := range fungusTag.FindAllStringSubmatchIndex(text, -1) {
		lit(text[last:m[0]])
		last = m[1]
		whole := text[m[0]:m[1]]
		if strings.HasPrefix(whole, "<") { // Unity rich text
			name := strings.ToLower(strings.Trim(strings.SplitN(whole, "=", 2)[0], "</>"))
			switch name {
			case "b":
				b.WriteString("**")
				bold = !strings.HasPrefix(whole, "</")
			case "i":
				if !forceItalic {
					b.WriteString("_")
					italic = !strings.HasPrefix(whole, "</")
				}
			default:
				notes["text tags"]++
			}
			continue
		}
		if whole == "\n" || whole == "\r\n" {
			if forceItalic {
				flush()
			} else {
				b.WriteString("<br>")
				plain.WriteString(" ")
			}
			continue
		}
		closing := m[2] < m[3]
		name := strings.TrimSpace(text[m[4]:m[5]])
		val := ""
		if m[6] >= 0 {
			val = text[m[6]:m[7]]
		}
		switch {
		case strings.HasPrefix(name, "$"):
			if v := varOf(name[1:]); v != "" {
				b.WriteString("<<print " + v + ">>")
				vars = true
			} else {
				notes["text tags of a variable that isn't there, shown as written"]++
				lit(whole)
			}
		case name == "i":
			if !forceItalic {
				b.WriteString("_")
				italic = !closing
			}
		case name == "b":
			b.WriteString("**")
			bold = !closing
		case fungusSplits[name]:
			flush()
		case name == "w":
			d := 1.0
			if val != "" {
				if f, err := strconv.ParseFloat(strings.TrimSpace(val), 64); err == nil {
					d = f
				}
			}
			if d >= minWait {
				flush()
				beat += d
			} else {
				notes["text waits under a second"]++
			}
		case fungusDropped[name]:
			notes["text tags"]++
		default:
			notes["unknown text tags, shown as written"]++
			lit(whole)
		}
	}
	lit(text[last:])
	flush()
	if beat > 0 && len(out) > 0 {
		// A wait at the end is owed before what follows.
		out = append(out, fBubble{beat: beat})
	}
	return out
}

// text is a Say's lines.
func (w *fWriter) text(t string, forceItalic bool) []fBubble {
	bs := bubbles(t, func(key string) string {
		for _, v := range w.fb.fc.Vars {
			if v.Key == key {
				return w.c.vars[v]
			}
		}
		return ""
	}, w.c.notes, forceItalic)
	if forceItalic {
		for i := range bs {
			bs[i].text = "<<thought>>" + bs[i].text
		}
	}
	if len(bs) == 0 && strings.TrimSpace(t) == "" {
		w.c.notes["empty lines"]++
	}
	return bs
}

// plainOf is a text's words, without its tags.
func plainOf(t string) string {
	var out []string
	for _, b := range bubbles(t, func(string) string { return "" }, map[string]int{}, false) {
		out = append(out, b.plain)
	}
	return strings.Join(out, " ")
}

// maxShown is how much text a passage may show, with the passages it
// displays, before the converter reaches what it can by links.
const maxShown = 256 << 10

// decide works out which sites are links: those that would show a
// passage inside itself or too deep, where nothing more of their block
// is played and no choice can be offered before them. One that can't
// be a link is left out if it would show a passage inside itself.
func (c *fConv) decide() {
	active := func(s *fSite) bool { return !s.link && !s.drop }
	in := map[*fPass][]*fSite{}
	for _, s := range c.sites {
		if t := c.byName[s.to]; t != nil {
			in[t] = append(in[t], s)
		} else {
			s.drop = true
		}
	}
	convertible := func(s *fSite) bool { return s.tail && !s.menu && !s.from.pending }
	roots := func() []*fPass {
		var out []*fPass
		for _, p := range c.passes {
			if p.name == "Start" || c.linked[p.name] {
				out = append(out, p)
			}
		}
		for _, s := range c.sites {
			if s.link {
				out = append(out, c.byName[s.to])
			}
		}
		return append(out, c.passes...)
	}
	var order []*fPass
	for range len(c.sites) + 1 {
		// Which passages may be shown with a choice offered.
		for _, p := range c.passes {
			p.pending = false
		}
		for changed := true; changed; {
			changed = false
			for _, p := range c.passes {
				if p.pending {
					continue
				}
				for _, s := range in[p] {
					if active(s) && (s.menu || s.from.pending) {
						p.pending, changed = true, true
						break
					}
				}
			}
		}
		changed := false
		// A site that would show a passage inside itself.
		color := map[*fPass]int{}
		order = order[:0]
		var visit func(p *fPass)
		visit = func(p *fPass) {
			color[p] = 1
			for _, s := range p.sites {
				if !active(s) {
					continue
				}
				t := c.byName[s.to]
				switch color[t] {
				case 0:
					visit(t)
				case 1:
					if convertible(s) {
						s.link = true
					} else {
						s.drop = true
						c.skipped["calls of a block from inside itself, left out"]++
					}
					changed = true
				}
			}
			color[p] = 2
			order = append(order, p)
		}
		for _, p := range roots() {
			if color[p] == 0 {
				visit(p)
			}
		}
		// A block's call of itself is a link only if no block that shows
		// it, directly or through others, has more to play after it: as
		// a link, it leaves the passage, and they would play no more.
		for _, s := range c.sites {
			if s.self && s.link && c.waitedFor(s.from, in, active) {
				s.link, s.drop, changed = false, true, true
				c.skipped["calls of a block from inside itself, in a block another waits for, left out"]++
			}
		}
		// How deep each passage is shown, and how much it shows.
		depth := map[*fPass]int{}
		for _, p := range slices.Backward(order) {
			for _, s := range p.sites {
				if active(s) {
					t := c.byName[s.to]
					depth[t] = max(depth[t], depth[p]+1)
				}
			}
		}
		size := map[*fPass]int{}
		for _, p := range order {
			n := p.body.Len()
			for _, s := range p.sites {
				if active(s) {
					n += size[c.byName[s.to]]
				}
			}
			size[p] = min(n, 1<<30)
		}
		for _, s := range c.sites {
			if active(s) && convertible(s) && (depth[s.from] >= maxDepth || size[s.from] > maxShown && size[c.byName[s.to]] > maxShown/16) {
				s.link, changed = true, true
			}
		}
		if !changed {
			for _, s := range c.sites {
				if active(s) && depth[s.from] >= maxDisplay {
					c.skipped["calls too deep to be shown"]++
				}
			}
			for _, p := range order {
				if size[p] > maxShown {
					c.notes[fmt.Sprintf("passages showing over %d KB", maxShown>>10)]++
				}
			}
			break
		}
	}
	// Which passages may go on by a link, and leave.
	for _, s := range c.sites {
		if s.link && s.leave {
			s.from.goes = true
		}
	}
	for _, p := range order {
		for _, s := range p.sites {
			if active(s) && c.byName[s.to].goes {
				p.goes = true
			}
		}
	}
	for _, s := range c.sites {
		s.guard = active(s) && c.byName[s.to].goes
		if s.link {
			c.notes["calls reached by a link"]++
		}
	}
}

// waitedFor is whether passage p is shown, directly or through others,
// by a site that waits for it, with more of its block played after it.
// in is the sites that show each passage, and active those that are
// still displays.
func (c *fConv) waitedFor(p *fPass, in map[*fPass][]*fSite, active func(*fSite) bool) bool {
	seen := map[*fPass]bool{p: true}
	todo := []*fPass{p}
	for len(todo) > 0 {
		q := todo[0]
		todo = todo[1:]
		for _, s := range in[q] {
			if !active(s) {
				continue
			}
			if s.waits {
				return true
			}
			if !seen[s.from] {
				seen[s.from] = true
				todo = append(todo, s.from)
			}
		}
	}
	return false
}

// placeholder is a placeholder in a passage being written.
var placeholder = regexp.MustCompile(phMark + `([` + phSite + phGuard + phClose + phLink + `])(\d+)` + phMark)

// source is the story as Twee.
func (c *fConv) source() string {
	var b strings.Builder
	for _, p := range c.passes {
		b.WriteString(":: " + p.name + "\n")
		b.WriteString(placeholder.ReplaceAllStringFunc(p.body.String(), func(m string) string {
			sm := placeholder.FindStringSubmatch(m)
			id, _ := strconv.Atoi(sm[2])
			s := c.sites[id]
			switch sm[1] {
			case phGuard:
				if s.guard {
					return fmt.Sprintf("<<if %s is 0>>", tmpGone)
				}
				return ""
			case phClose:
				if s.guard {
					return "<<endif>>"
				}
				return ""
			case phLink:
				if s.link {
					return s.stop
				}
				return ""
			}
			switch {
			case s.drop:
				return ""
			case s.link:
				set := fmt.Sprintf("<<set %s to 1>>", tmpGo)
				if s.leave {
					set = fmt.Sprintf("<<set %s to 1; %s to 1>>", tmpGo, tmpGone)
				}
				return set + "[[" + s.to + "]]"
			}
			return `<<display "` + s.to + `">>`
		}))
		b.WriteString("\n")
	}
	var inits []string
	for _, s := range c.g.Scenes {
		for _, fc := range s.Flowcharts {
			for _, v := range fc.Vars {
				if v.Scope == 2 {
					inits = append(inits, fmt.Sprintf("%s to %s", c.vars[v], c.literal(v.Kind, v.Init)))
				}
			}
		}
	}
	if len(inits) > 0 {
		b.WriteString(":: StoryInit\n")
		for chunk := range slices.Chunk(inits, 16) {
			b.WriteString("<<set " + strings.Join(chunk, "; ") + ">>\n")
		}
		b.WriteString("\n")
	}
	b.WriteString(":: StoryCheckpoints\n")
	for _, s := range c.g.Scenes {
		if len(s.Flowcharts) > 0 {
			fmt.Fprintf(&b, "[[Part %d|s%d]]\n", s.Index, s.Index)
		}
	}
	b.WriteString("\n")
	if len(c.endings) > 0 {
		ends := slices.Sorted(maps.Keys(c.endings))
		listed := ends
		if c.closed { // the title with no ending marked: New Game
			listed = slices.DeleteFunc(slices.Clone(ends), func(e string) bool { return e == noMark })
		}
		if len(listed) > 0 {
			b.WriteString(":: StoryEndings\n")
			for _, e := range listed {
				b.WriteString("[[" + e + "]]\n")
			}
			b.WriteString("\n")
		}
		for _, e := range ends {
			body := ""
			if e == noMark && c.closed {
				body = c.restart
			}
			b.WriteString(":: " + e + "\n" + body + "\n")
		}
	}
	return b.String()
}

// writesOf is what block fb may set, with the blocks it calls.
func (c *fConv) writesOf(fb *fBlock) *fWrites {
	if w, ok := c.writes[fb]; ok {
		return w
	}
	w := &fWrites{vars: map[*fungus.Var]bool{}, keys: map[string]bool{}, all: true} // till worked out, as for a call back into it
	c.writes[fb] = w
	out := &fWrites{vars: map[*fungus.Var]bool{}, keys: map[string]bool{}}
	for _, cm := range fb.cmds {
		if _, ok := c.o.Wipes[cm.Class]; ok {
			for _, k := range c.prefKeys {
				out.keys[k] = true
			}
		}
		if ch, ok := c.o.Chains[cm.Class]; ok && !ch.AtEnd {
			out.all = true
		}
		for _, sv := range c.o.Takes[cm.Class] {
			out.keys[sv.Key] = true
		}
		if _, ok := c.o.Achievements[cm.Class]; ok {
			out.ach = true
		}
		switch cm.Class {
		case fcSetVariable, fcRandomInt, fcLoadVariable:
			if v := fb.scene.Var(fRef(cm.F, "variable")); v != nil {
				out.vars[v] = true
			}
		case fcSaveVariable:
			out.keys[fStr(cm.F, "key")] = true
		case fcSendMessage:
			out.all = true
		case fcCall, fcInvoke:
			t := c.blocks[fb.scene.Block(fRef(cm.F, "targetBlock"))]
			if cm.Class == fcInvoke {
				t, _, _ = c.runOf(fb, cm)
			}
			if t != nil {
				tw := c.writesOf(t)
				out.all = out.all || tw.all
				out.ach = out.ach || tw.ach
				maps.Copy(out.vars, tw.vars)
				maps.Copy(out.keys, tw.keys)
			}
		}
	}
	*w = *out
	return w
}

// forget leaves out of st what block fb may set.
func (c *fConv) forget(st *fState, fb *fBlock) {
	w := c.writesOf(fb)
	if w.ach || w.all {
		st.achKnown = false
	}
	if w.all {
		st.forgetAll()
		return
	}
	for v := range w.vars {
		delete(st.vals, v)
	}
	for k := range w.keys {
		delete(st.saved, k)
	}
}
