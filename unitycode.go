package main

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/fungus"
	"github.com/robdevops/storyengine/story"
)

// A Fungus game in a Unity build does some of what its story needs in
// its own commands' C# code: unityRules is what story.ParseFungus is told
// of them, each found by the shape of the code that holds it, never by a
// name of the game's, as appcode.go does for an app's code.

// The engine's and runtime's types and members the rules look for.
const (
	nsUnity       = "UnityEngine"
	nsScenes      = "UnityEngine.SceneManagement"
	prefsType     = "PlayerPrefs"
	fungusCommand = "Fungus.Command"
	fungusSay     = "Fungus.Say"
	fungusLoad    = "Fungus.LoadVariable"
	fungusActive  = "Fungus.SetActive"
)

// Code walked from a command for an achievement: calls this deep.
const achieveDepth = 3

// unityRules is what the code of the game's Fungus commands, in d, says
// they do, as story.ParseFungus takes it, and a line on each kind of
// rule found, with counts only.
func unityRules(d *clr.Domain, g *fungus.Game) (story.FungusOptions, []string) {
	var o story.FungusOptions
	used := map[string]*clr.Type{} // the classes of the commands the game uses
	says := map[string]bool{}
	for _, s := range g.Scenes {
		for _, fc := range s.Flowcharts {
			for _, b := range fc.Blocks {
				for _, cm := range b.Commands {
					if _, ok := used[cm.Class]; ok {
						continue
					}
					used[cm.Class] = commandType(d, cm)
					if cm.Is(fungusSay) {
						says[cm.Class] = true
					}
				}
			}
		}
	}
	var notes []string
	n := map[string]int{}
	for _, name := range slices.Sorted(maps.Keys(used)) {
		t := used[name]
		if t == nil || says[name] {
			continue
		}
		if name == fungusLoad {
			o.LoadHasKey = codeOf(t).has(func(e ilEvent) bool { return e.kind == evHasKey })
		}
		if !d.Derives(t, "Fungus", "Command") {
			continue
		}
		if p, ok := pictureFields(d, t); ok {
			var prompts map[*fungus.Scene]string
			p.Offer, prompts = pictureOfferIn(g, t)
			if p.Offer {
				p.Continues = pictureOfferContinues(t)
				o.PicturePrompts = setIn(o.PicturePrompts, name, prompts)
				n["picture offer"]++
			}
			o.Pictures = setIn(o.Pictures, name, p)
			n["picture"]++
		}
		code := codeOf(t)
		if f := code.sceneLoad(t); f != "" {
			o.SceneLoads = setIn(o.SceneLoads, name, f)
			n["scene"]++
		}
		if keys, ok := code.wipe(); ok {
			o.Wipes = setIn(o.Wipes, name, keys)
			n["wipe"]++
			n["kept"] += len(keys)
		}
		if ch, ok := code.chain(); ok {
			o.Chains = setIn(o.Chains, name, ch)
			n["chain"]++
		}
		if f := achievementField(d, t); f != "" {
			o.Achievements = setIn(o.Achievements, name, f)
			n["achievement"]++
		}
		if name != fungusActive {
			if as := activesOf(d, t); len(as) > 0 {
				o.Actives = setIn(o.Actives, name, as)
				n["active"]++
				if canvasTransition(t, as) {
					o.ViewTransitions = setIn(o.ViewTransitions, name, true)
				}
			}
		}
	}
	// A chain sent once a picture is taken: by the game's own code, not a
	// command's, given the number saved under its key plus one or more.
	var after []story.FungusChain
	var saves []story.FungusSave
	for _, a := range d.Assemblies() {
		if !slices.ContainsFunc(slices.Collect(maps.Values(used)), func(t *clr.Type) bool { return t != nil && t.Assembly == a }) {
			continue
		}
		for _, t := range a.Types {
			if t.Outer != nil || d.Derives(t, "Fungus", "Command") {
				continue
			}
			code := codeOf(t)
			for _, ch := range code.chains() {
				if ch.Add != 0 && !slices.Contains(after, ch) {
					after = append(after, ch)
					saves = append(saves, code.saves(ch)...)
				}
			}
		}
	}
	if len(after) == 1 {
		for _, name := range slices.Sorted(maps.Keys(o.Pictures)) {
			p := o.Pictures[name]
			if _, ok := o.Chains[name]; ok || p.Final == "" {
				continue
			}
			ch := after[0]
			ch.AtEnd, ch.Final = true, p.Final
			o.Chains = setIn(o.Chains, name, ch)
			n["taken"]++
			if len(saves) > 0 {
				o.Takes = setIn(o.Takes, name, saves)
				n["saves"] += len(saves)
			}
		}
	} else if len(after) > 1 {
		notes = append(notes, fmt.Sprintf("derived picture chains: none, as the code sends %d chains a picture could start", len(after)))
	}
	o.Runs = runsOf(d, used)
	if len(o.Runs) > 0 {
		n["run"] = len(o.Runs)
	}
	o.Dialogs, o.NameTexts = dialogsOf(d, g, used, says)
	if len(o.Dialogs) > 0 {
		named := 0
		for _, dl := range o.Dialogs {
			if dl.Named {
				named++
			}
		}
		notes = append(notes, fmt.Sprintf("derived speakers' dialogs: %d of %d Say commands, by their code, %d showing a name",
			len(o.Dialogs), len(says), named))
	}
	var found []string
	for _, k := range []struct{ key, one, many string }{
		{"picture", "picture command", "picture commands"},
		{"picture offer", "picture command with open and dismiss controls", "picture commands with open and dismiss controls"},
		{"scene", "scene load", "scene loads"},
		{"wipe", "save wipe", "save wipes"},
		{"kept", "saved key a wipe keeps, kept across playthroughs", "saved keys a wipe keeps, kept across playthroughs"},
		{"chain", "message chain", "message chains"},
		{"taken", "picture whose taking sends a chain's next message", "pictures whose taking sends a chain's next message"},
		{"saves", "number saved as a taken picture's chain goes on", "numbers saved as a taken picture's chain goes on"},
		{"achievement", "achievement command, each id an ending", "achievement commands, each id an ending"},
		{"active", "command that sets its own fields' game objects active or inactive, played as SetActive", "commands that set their own fields' game objects active or inactive, played as SetActive"},
		{"run", "method that starts a block, played as a Call where InvokeMethod calls it", "methods that start a block, played as a Call where InvokeMethod calls them"},
	} {
		switch n[k.key] {
		case 0:
		case 1:
			found = append(found, "1 "+k.one)
		default:
			found = append(found, fmt.Sprintf("%d %s", n[k.key], k.many))
		}
	}
	if len(found) > 0 {
		notes = append(notes, "derived from its commands' code: "+strings.Join(found, ", "))
	}
	if o.LoadHasKey {
		notes = append(notes, "derived LoadVariable: a key never saved leaves its variable as it is")
	}
	var line string
	if o.Start, line = startOf(d, g); line != "" {
		notes = append(notes, line)
	}
	return o, notes
}

func setIn[V any](m map[string]V, k string, v V) map[string]V {
	if m == nil {
		m = map[string]V{}
	}
	m[k] = v
	return m
}

// commandType is the class of command cm, from its assembly; nil if it
// isn't loaded.
func commandType(d *clr.Domain, cm *fungus.Cmd) *clr.Type {
	ns, name := "", cm.Class
	if i := strings.LastIndex(name, "."); i >= 0 {
		ns, name = name[:i], name[i+1:]
	}
	asm := strings.TrimSuffix(strings.TrimSuffix(cm.Asm, ".dll"), ".DLL")
	if t, ok := d.Lookup(asm, ns, name); ok {
		return t
	}
	if t, ok := d.Lookup("", ns, name); ok {
		return t
	}
	return nil
}

// runsOf is the methods of the assemblies of the classes used that
// start a block of a flowchart, by "Class::Method": each calls
// ExecuteBlock once, on a flowchart it is given, with a constant or a
// string it is given, perhaps after StopAllBlocks on the same
// flowchart. A name two such methods share is left out.
func runsOf(d *clr.Domain, used map[string]*clr.Type) map[string]story.FungusRun {
	var out map[string]story.FungusRun
	shared := map[string]bool{}
	for _, a := range d.Assemblies() {
		if !slices.ContainsFunc(slices.Collect(maps.Values(used)), func(t *clr.Type) bool { return t != nil && t.Assembly == a }) {
			continue
		}
		for _, t := range a.Types {
			for _, m := range t.Methods {
				run, ok := runOf(m)
				if !ok {
					continue
				}
				ns, name := t.Full()
				key := fullNameOf(ns, name) + "::" + m.Name
				if _, dup := out[key]; dup || shared[key] {
					shared[key] = true
					delete(out, key)
					continue
				}
				out = setIn(out, key, run)
			}
		}
	}
	return out
}

// runOf is what method m does if it starts a block, as runsOf finds it.
func runOf(m *clr.Method) (story.FungusRun, bool) {
	run := story.FungusRun{BlockArg: -1}
	if m.Sig == nil {
		return run, false
	}
	param := func(v ilValue) int { // the parameter v is, or -1
		if v.kind != ilArg {
			return -1
		}
		i := int(v.n)
		if !m.Static() {
			i--
		}
		if i < 0 || i >= len(m.Sig.Params) {
			return -1
		}
		return i
	}
	var exec *ilEvent
	evs := methodEvents(m)
	for i, e := range evs {
		if e.kind != evExecute {
			continue
		}
		if exec != nil {
			return run, false
		}
		exec = &evs[i]
		for _, s := range evs[:i] {
			if s.kind == evStopAll && s.on.kind == ilArg && s.on.n == e.on.n {
				run.Stops = true
			}
		}
	}
	if exec == nil {
		return run, false
	}
	ps := m.Sig.Params
	run.Params = len(ps)
	run.Flowchart = param(exec.on)
	if run.Flowchart < 0 || ps[run.Flowchart].Elem != clr.ElemClass || !ps[run.Flowchart].Type.Is("Fungus", "Flowchart") {
		return run, false
	}
	switch exec.arg.kind {
	case ilString:
		run.Block = exec.arg.s
	case ilArg:
		run.BlockArg = param(exec.arg)
		if run.BlockArg < 0 || ps[run.BlockArg].Elem != clr.ElemString {
			return run, false
		}
	default:
		return run, false
	}
	return run, run.Block != "" || run.BlockArg >= 0
}

// dialogsOf is the dialog box each Say command of says, of the classes
// used, shows its lines in, by speaker key ("" for stock Say), where
// its own code tells it: the code stores a dialog into its
// setSayDialog field from a static property or field of a class whose
// script sits on the dialog box's game object, in one of g's scenes.
// It shows a name if it does so in any scene. With them, the game object
// of the text that shows it, by scene.
func dialogsOf(d *clr.Domain, g *fungus.Game, used map[string]*clr.Type, says map[string]bool) (map[string]story.FungusDialog, map[string]map[int]int64) {
	var out map[string]story.FungusDialog
	var labels map[string]map[int]int64
	for _, name := range slices.Sorted(maps.Keys(says)) {
		holder := dialogHolder(d, used[name])
		if holder == "" {
			continue
		}
		var dl story.FungusDialog
		found := false
		at := map[int]int64{}
		for _, s := range g.Scenes {
			for _, sd := range s.Dialogs {
				if !slices.Contains(sd.Scripts, holder) {
					continue
				}
				found = true
				if sd.Named {
					at[s.Index] = sd.Label
				}
				if sd.Named && !dl.Named || sd.Named && dl.Name == "" {
					dl = story.FungusDialog{Named: true, Name: sd.Name}
				}
			}
		}
		if !found {
			continue
		}
		key := name
		if name == fungusSay {
			key = ""
		}
		out = setIn(out, key, dl)
		if len(at) > 0 {
			labels = setIn(labels, key, at)
		}
	}
	return out, labels
}

// dialogHolder is the full name of the class whose static property or
// field Say command t's own OnEnter stores into Say's setSayDialog; ""
// if its code stores none.
func dialogHolder(d *clr.Domain, t *clr.Type) string {
	if t == nil {
		return ""
	}
	m := t.Method("OnEnter")
	if m == nil || m.Type != t {
		return ""
	}
	ins, err := m.Instructions()
	if err != nil {
		return ""
	}
	a := t.Assembly
	for i := 1; i < len(ins); i++ {
		if ins[i].Op.String() != "stfld" {
			continue
		}
		f, ok := a.Member(ins[i].Token())
		if !ok || f.Name != "setSayDialog" || f.Owner == nil || f.Owner.Type == nil || !f.Owner.Type.Is("Fungus", "Say") {
			continue
		}
		prev := ins[i-1]
		src, ok := a.Member(prev.Token())
		if !ok || src.Owner == nil || src.Owner.Type == nil {
			continue
		}
		switch {
		case prev.Op == clr.OpCall && src.Method != nil && !src.Method.HasThis && len(src.Method.Params) == 0,
			prev.Op.String() == "ldsfld" && src.Field != nil:
			ns, name := src.Owner.Type.Full()
			return fullNameOf(ns, name)
		}
	}
	return ""
}

// canvasTransition recognizes a canvas fade that also hides one object
// and shows another. Activation effects come from the existing IL analysis.
func canvasTransition(t *clr.Type, as []story.FungusActive) bool {
	var hides, shows bool
	for _, a := range as {
		shows = shows || a.On
		hides = hides || !a.On
	}
	return hides && shows && slices.ContainsFunc(methodCalls(t.Method("OnEnter")), func(m *clr.Member) bool {
		return m.Is(nsUnity, "CanvasGroup", "set_alpha")
	})
}

func fullNameOf(ns, name string) string {
	if ns == "" {
		return name
	}
	return ns + "." + name
}

// savedFields are the fields of t that Unity saves.
func savedFields(t *clr.Type) []*clr.Field {
	var out []*clr.Field
	for _, f := range t.Fields {
		if f.Static() || f.Flags&(clr.FieldLiteral|clr.FieldInitOnly|clr.FieldNotSerialized) != 0 {
			continue
		}
		if f.Public() || f.Has(nsUnity, "SerializeField") {
			out = append(out, f)
		}
	}
	return out
}

// pictureFields are the fields of a command t that shows a picture with
// a line: one that derives from Fungus.Command itself and saves a
// Sprite, a string and, if any, a bool, and nothing else.
func pictureFields(d *clr.Domain, t *clr.Type) (story.FungusPicture, bool) {
	var p story.FungusPicture
	if t.Extends == nil || t.Extends.Type == nil || !t.Extends.Type.Is("Fungus", "Command") {
		return p, false
	}
	for _, f := range savedFields(t) {
		switch s := f.Sig; {
		case s.Elem == clr.ElemString && p.Text == "":
			p.Text = f.Name
		case s.Elem == clr.ElemBool && p.Final == "":
			p.Final = f.Name
		case s.Elem == clr.ElemClass && s.Type.Is(nsUnity, "Sprite") && p.Sprite == "":
			p.Sprite = f.Name
		default:
			return p, false
		}
	}
	return p, p.Sprite != "" && p.Text != ""
}

// achievementField is the field of command t that names an achievement
// its code unlocks, through calls up to achieveDepth deep: its one saved
// whole number or enum field; "" if it unlocks none, or has no one such
// field.
func achievementField(d *clr.Domain, t *clr.Type) string {
	found := false
	seen := map[*clr.Method]bool{}
	var walk func(m *clr.Method, depth int)
	walk = func(m *clr.Method, depth int) {
		if found || depth >= achieveDepth || seen[m] { // depth 0 makes the first call
			return
		}
		seen[m] = true
		ins, err := m.Instructions()
		if err != nil {
			return
		}
		for _, in := range ins {
			if in.Op != clr.OpCall && in.Op != clr.OpCallvirt {
				continue
			}
			mem, ok := m.Type.Assembly.Member(in.Token())
			if !ok || mem.Method == nil {
				continue
			}
			if strings.HasSuffix(mem.Name, "Achievement") && (strings.HasPrefix(mem.Name, "Set") || strings.HasPrefix(mem.Name, "Unlock")) {
				found = true
				return
			}
			if def, ok := mem.Def.(*clr.Method); ok {
				walk(def, depth+1)
			}
		}
	}
	for _, m := range t.Methods {
		if m.Name == "OnEnter" {
			walk(m, 0)
		}
	}
	if !found {
		return ""
	}
	field := ""
	for _, f := range savedFields(t) {
		ok := f.Sig.Elem == clr.ElemI4
		if f.Sig.Elem == clr.ElemValueType {
			if et, found := d.Resolve(f.Sig.Type); found && d.Derives(et, "System", "Enum") {
				ok = true
			}
		}
		if ok {
			if field != "" {
				return ""
			}
			field = f.Name
		}
	}
	return field
}

// The code of a class, its nested classes' with it (lambdas and
// coroutines), as events in each method's order.

type evKind uint8

const (
	evGet       evKind = iota + 1 // PlayerPrefs.Get…(key)
	evSet                         // PlayerPrefs.Set…(key, …)
	evDeleteAll                   // PlayerPrefs.DeleteAll()
	evHasKey                      // PlayerPrefs.HasKey(key)
	evSend                        // Flowchart.SendFungusMessage or BroadcastFungusMessage(arg)
	evLoad                        // SceneManager.LoadScene(arg), by name
	evExecute                     // flowchart.ExecuteBlock(arg)
	evStopAll                     // flowchart.StopAllBlocks()
	evSetActive                   // gameObject.SetActive(arg)
	evContinue                    // Command.Continue(…): the block goes on
	evFunc                        // a delegate of fn made: code run later
	evCall                        // fn, of the same assembly, called
	evStore                       // field set to arg
	evBranch                      // a jump to target; null if on a null test
	evReturn                      // ret
	evDeleteKey                   // PlayerPrefs.DeleteKey(key)
)

type ilEvent struct {
	kind evKind
	key  string
	arg  ilValue
	on   ilValue // the object a method is called on
	at   int     // the instruction's offset
	// fn is the method of an evFunc or evCall; field an evStore's.
	fn     *clr.Method
	field  *clr.Field
	target int  // where an evBranch goes, or -1 for a switch
	null   bool // whether an evBranch tests a reference for null
	// op is an evBranch's opcode, and x and y what it tests: x alone for
	// brtrue and brfalse, none for a jump that tests nothing.
	op   string
	x, y ilValue
	// extra marks an evLoad by build index, or LoadSceneAsync: only
	// startOf reads them, as it does evDeleteKey.
	extra bool
	// keys are the keys an evDeleteKey of an element of an array of them
	// deletes, as a loop over the array does.
	keys []string
	// depth is how many values an evBranch leaves on the stack, as a
	// jump out of one arm of a ?: does: what it jumps to is then not
	// read as that arm has it.
	depth int
}

// ilValue is what is known of a value on IL's stack.
type ilValue struct {
	kind ilKind
	s    string // a string's
	n    int64  // a number's, or what is added to a saved number
	key  string // a saved number's key
	// dflt says a saved number is read with a default other than 0, or
	// one not known: what a player with nothing saved has.
	dflt  bool
	field *clr.Field // a field's
	// own says a field is the method's own object's; via is the field
	// of the method's own object it was read from, if it was.
	own bool
	via *clr.Field
	arr *ilArray // an array's, or the array an element is of
}

// ilArray is what is known of an array the code makes: the strings
// stored in it, in order; bad once a value of another kind is stored.
type ilArray struct {
	s   []string
	bad bool
}

type ilKind uint8

const (
	ilUnknown ilKind = iota
	ilString
	ilInt
	ilSaved  // PlayerPrefs.GetInt(key) + n
	ilJoined // s + (PlayerPrefs.GetInt(key) + n)
	ilField
	ilArg // the method's argument n, 0 the object it is called on if it has one
	ilNull
	ilNullTest // whether a reference is null, or isn't
	ilArr      // an array the code makes
	ilElem     // an element of one
)

// classCode is the events of each method of a class.
type classCode [][]ilEvent

// codeOf is t's code, with its nested classes'.
func codeOf(t *clr.Type) classCode {
	var out classCode
	var add func(t *clr.Type, depth int)
	add = func(t *clr.Type, depth int) {
		for _, m := range t.Methods {
			if evs := methodEvents(m); len(evs) > 0 {
				out = append(out, evs)
			}
		}
		if depth < 4 {
			for _, n := range t.Nested {
				add(n, depth+1)
			}
		}
	}
	add(t, 0)
	return out
}

func (c classCode) has(fn func(ilEvent) bool) bool {
	for _, evs := range c {
		if slices.ContainsFunc(evs, fn) {
			return true
		}
	}
	return false
}

// sceneLoad is the string field of t whose value the code loads as a
// scene; "" if none.
func (c classCode) sceneLoad(t *clr.Type) string {
	for _, evs := range c {
		for _, e := range evs {
			if e.kind == evLoad && !e.extra && e.arg.kind == ilField && e.arg.field.Type == t && e.arg.field.Sig.Elem == clr.ElemString {
				return e.arg.field.Name
			}
		}
	}
	return ""
}

// wipe is the saved keys a method that deletes every saved value keeps:
// each it reads before and saves again after; false if none deletes them.
func (c classCode) wipe() ([]string, bool) {
	for _, evs := range c {
		at := slices.IndexFunc(evs, func(e ilEvent) bool { return e.kind == evDeleteAll })
		if at < 0 {
			continue
		}
		keys := []string{}
		for _, e := range evs[at+1:] {
			if e.kind != evSet || e.key == "" || slices.Contains(keys, e.key) {
				continue
			}
			if slices.ContainsFunc(evs[:at], func(g ilEvent) bool { return g.kind == evGet && g.key == e.key }) {
				keys = append(keys, e.key)
			}
		}
		return keys, true
	}
	return nil, false
}

// chains are the messages the code sends that are a prefix and a saved
// number, with what is added to it.
func (c classCode) chains() []story.FungusChain {
	var out []story.FungusChain
	for _, evs := range c {
		for _, e := range evs {
			if e.kind == evSend && e.arg.kind == ilJoined {
				ch := story.FungusChain{Prefix: e.arg.s, Key: e.arg.key, Add: int(e.arg.n)}
				if !slices.Contains(out, ch) {
					out = append(out, ch)
				}
			}
		}
	}
	return out
}

// saves are the numbers a method that sends chain saves, besides the
// chain's own: each a constant, or a number saved under another key,
// plus a constant.
func (c classCode) saves(chain story.FungusChain) []story.FungusSave {
	var out []story.FungusSave
	for _, evs := range c {
		if !slices.ContainsFunc(evs, func(e ilEvent) bool {
			return e.kind == evSend && e.arg.kind == ilJoined && e.arg.s == chain.Prefix && e.arg.key == chain.Key && int(e.arg.n) == chain.Add
		}) {
			continue
		}
		for _, e := range evs {
			if e.kind != evSet || e.key == "" || e.key == chain.Key {
				continue
			}
			var sv story.FungusSave
			switch e.arg.kind {
			case ilInt:
				sv = story.FungusSave{Key: e.key, Add: int(e.arg.n)}
			case ilSaved:
				sv = story.FungusSave{Key: e.key, From: e.arg.key, Add: int(e.arg.n)}
			default:
				continue
			}
			if !slices.Contains(out, sv) {
				out = append(out, sv)
			}
		}
	}
	return out
}

// chain is the one chain a command's own code sends; false if none, or
// more than one.
func (c classCode) chain() (story.FungusChain, bool) {
	chs := c.chains()
	if len(chs) != 1 {
		return story.FungusChain{}, false
	}
	return chs[0], true
}

// methodEvents is the events of m's code, read in order, as if it ran
// straight through: what each call is given is known where it is a
// constant, a saved number, a field of the method's class, or made of
// those, else unknown. The stack is forgotten wherever its depth can't be
// told.
func methodEvents(m *clr.Method) []ilEvent {
	ins, err := m.Instructions()
	if err != nil {
		return nil
	}
	a := m.Type.Assembly
	var stack []ilValue
	locals := map[int64]ilValue{}
	stored := map[int64]bool{} // the arguments the code sets: no longer what it was given
	var out []ilEvent
	pop := func() ilValue {
		if len(stack) == 0 {
			return ilValue{}
		}
		v := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		return v
	}
	push := func(v ilValue) { stack = append(stack, v) }
	for _, in := range ins {
		name := in.Op.String()
		switch {
		case in.Op == clr.OpLdstr:
			s, _ := a.UserString(in.Token())
			push(ilValue{kind: ilString, s: s})
		case strings.HasPrefix(name, "ldc.i4"):
			n, _ := in.Int()
			push(ilValue{kind: ilInt, n: int64(n)})
		case strings.HasPrefix(name, "ldloc") && !strings.HasPrefix(name, "ldloca"):
			push(locals[localIndex(name, in)])
		case strings.HasPrefix(name, "stloc"):
			locals[localIndex(name, in)] = pop()
		case strings.HasPrefix(name, "ldarg") && !strings.HasPrefix(name, "ldarga") && !stored[localIndex(name, in)]:
			push(ilValue{kind: ilArg, n: localIndex(name, in)})
		case strings.HasPrefix(name, "starg"):
			stored[localIndex(name, in)] = true
			pop()
		case strings.HasPrefix(name, "ldarg"), strings.HasPrefix(name, "ldloca"), strings.HasPrefix(name, "ldc."),
			name == "ldsfld", name == "ldsflda", name == "ldtoken":
			push(ilValue{})
		case name == "ldnull":
			push(ilValue{kind: ilNull})
		case in.Op == clr.OpLdftn:
			push(ilValue{})
			if mem, ok := a.Member(in.Token()); ok {
				if fn, ok := mem.Def.(*clr.Method); ok {
					out = append(out, ilEvent{kind: evFunc, fn: fn, at: in.Offset})
				}
			}
		case name == "ldfld" || name == "ldflda":
			o := pop()
			v := ilValue{}
			if mem, ok := a.Member(in.Token()); ok {
				if f, ok := mem.Def.(*clr.Field); ok {
					v = ilValue{kind: ilField, field: f}
					switch {
					case o.kind == ilArg && o.n == 0 && !m.Static():
						v.own = true
					case o.kind == ilField && o.own:
						v.via = o.field
					}
				}
			}
			push(v)
		case name == "dup":
			v := pop()
			push(v)
			push(v)
		case name == "pop", name == "stsfld":
			pop()
		case strings.HasPrefix(name, "brtrue"), strings.HasPrefix(name, "brfalse"):
			v := pop()
			null := v.kind == ilNullTest || v.kind == ilField && v.field.Sig != nil && refElem(v.field.Sig.Elem)
			out = append(out, ilEvent{kind: evBranch, at: in.Offset, target: int(in.Arg), null: null, op: name, x: v, depth: len(stack)})
		case name == "switch":
			pop()
			out = append(out, ilEvent{kind: evBranch, at: in.Offset, target: -1})
		case name == "stfld":
			v := pop()
			pop()
			if mem, ok := a.Member(in.Token()); ok {
				if f, ok := mem.Def.(*clr.Field); ok {
					out = append(out, ilEvent{kind: evStore, field: f, arg: v, at: in.Offset})
				}
			}
		case name == "box", name == "castclass", strings.HasPrefix(name, "conv."):
			push(pop())
		case name == "isinst", strings.HasPrefix(name, "unbox"), strings.HasPrefix(name, "ldind"), name == "ldlen", name == "neg", name == "not":
			pop()
			push(ilValue{})
		case name == "newarr":
			pop()
			push(ilValue{kind: ilArr, arr: &ilArray{}})
		case name == "stelem.ref":
			v, i, arr := pop(), pop(), pop()
			if arr.kind == ilArr {
				if v.kind == ilString && i.kind == ilInt && i.n == int64(len(arr.arr.s)) {
					arr.arr.s = append(arr.arr.s, v.s)
				} else {
					arr.arr.bad = true
				}
			}
		case name == "ldelem.ref":
			pop()
			v := ilValue{}
			if arr := pop(); arr.kind == ilArr {
				v = ilValue{kind: ilElem, arr: arr.arr}
			}
			push(v)
		case name == "add":
			b, x := pop(), pop()
			switch {
			case x.kind == ilSaved && b.kind == ilInt:
				x.n += b.n
				push(x)
			case b.kind == ilSaved && x.kind == ilInt:
				b.n += x.n
				push(b)
			default:
				push(ilValue{})
			}
		case slices.Contains([]string{"sub", "mul", "div", "div.un", "rem", "rem.un", "and", "or", "xor", "shl", "shr", "shr.un", "ceq", "cgt", "cgt.un", "clt", "clt.un"}, name):
			pop()
			pop()
			push(ilValue{})
		case strings.HasPrefix(name, "b") && !strings.HasPrefix(name, "br") && name != "box" && name != "break":
			y, x := pop(), pop()
			null := (name == "beq" || name == "beq.s" || name == "bne.un" || name == "bne.un.s") && (x.kind == ilNull || y.kind == ilNull)
			out = append(out, ilEvent{kind: evBranch, at: in.Offset, target: int(in.Arg), null: null, op: name, x: x, y: y, depth: len(stack)})
		case name == "br", name == "br.s", name == "leave", name == "leave.s":
			out = append(out, ilEvent{kind: evBranch, at: in.Offset, target: int(in.Arg), op: name, depth: len(stack)})
			stack = stack[:0]
		case name == "ret":
			stack = stack[:0]
			out = append(out, ilEvent{kind: evReturn, at: in.Offset})
		case in.Op == clr.OpCall || in.Op == clr.OpCallvirt || in.Op == clr.OpNewobj:
			mem, ok := a.Member(in.Token())
			if !ok || mem.Method == nil {
				stack = stack[:0]
				continue
			}
			args := make([]ilValue, len(mem.Method.Params))
			for i := len(args) - 1; i >= 0; i-- {
				args[i] = pop()
			}
			var on ilValue
			if mem.Method.HasThis && in.Op != clr.OpNewobj {
				on = pop()
			}
			r, ev := callResult(mem, args, on)
			ev.on, ev.at = on, in.Offset
			if fn, ok := mem.Def.(*clr.Method); ok && ev.kind == 0 && in.Op != clr.OpNewobj {
				ev.kind, ev.fn = evCall, fn
			}
			if ev.kind != 0 {
				out = append(out, ev)
			}
			if in.Op == clr.OpNewobj || mem.Method.Ret != nil && mem.Method.Ret.Elem != clr.ElemVoid {
				push(r)
			}
		default: // br, leave, ret, throw and the rest: the stack's depth is lost
			stack = stack[:0]
		}
		if len(stack) > 64 {
			stack = stack[len(stack)-64:]
		}
	}
	return out
}

// localIndex is the local an ldloc or stloc instruction names.
func localIndex(name string, in clr.Instr) int64 {
	if i := strings.LastIndex(name, "."); i >= 0 {
		if n, err := strconv.Atoi(name[i+1:]); err == nil {
			return int64(n)
		}
	}
	return in.Arg
}

// refElem reports whether a value of type elem is a reference, which
// may be null.
func refElem(elem clr.Elem) bool {
	return elem == clr.ElemClass || elem == clr.ElemObject || elem == clr.ElemString || elem == clr.ElemGenericInst || elem == clr.ElemSZArray
}

// callResult is what a call of mem with args, on the object on, returns,
// and the event it is, if any.
func callResult(mem *clr.Member, args []ilValue, on ilValue) (ilValue, ilEvent) {
	key := func() string {
		if len(args) > 0 && args[0].kind == ilString {
			return args[0].s
		}
		return ""
	}
	owner := mem.Owner
	if owner == nil || owner.Type == nil {
		return ilValue{}, ilEvent{}
	}
	switch t := owner.Type; {
	case t.Is(nsUnity, prefsType):
		switch {
		case mem.Name == "DeleteAll":
			return ilValue{}, ilEvent{kind: evDeleteAll}
		case mem.Name == "HasKey":
			return ilValue{}, ilEvent{kind: evHasKey, key: key()}
		case mem.Name == "DeleteKey" && len(args) == 1 && args[0].kind == ilElem && !args[0].arr.bad:
			// One of an array's keys, as a loop over them deletes each.
			return ilValue{}, ilEvent{kind: evDeleteKey, keys: args[0].arr.s}
		case mem.Name == "DeleteKey":
			return ilValue{}, ilEvent{kind: evDeleteKey, key: key()}
		case strings.HasPrefix(mem.Name, "Get"):
			v := ilValue{}
			if mem.Name == "GetInt" && key() != "" {
				v = ilValue{kind: ilSaved, key: key()}
				// Read with a default: one other than 0 is what a player
				// with nothing saved has, not the 0 a story starts at.
				v.dflt = len(args) > 1 && (args[1].kind != ilInt || args[1].n != 0)
			}
			return v, ilEvent{kind: evGet, key: key()}
		case strings.HasPrefix(mem.Name, "Set"):
			e := ilEvent{kind: evSet, key: key()}
			if len(args) > 1 {
				e.arg = args[1]
			}
			return ilValue{}, e
		}
	case t.Is("System", "String") && mem.Name == "Concat" && len(args) == 2:
		if args[0].kind == ilString && args[1].kind == ilSaved {
			return ilValue{kind: ilJoined, s: args[0].s, key: args[1].key, n: args[1].n}, ilEvent{}
		}
	case t.Is("Fungus", "Flowchart") && (mem.Name == "SendFungusMessage" || mem.Name == "BroadcastFungusMessage") && len(args) == 1:
		return ilValue{}, ilEvent{kind: evSend, arg: args[0]}
	case t.Is("Fungus", "Flowchart") && mem.Name == "ExecuteBlock" && len(args) == 1 && mem.Method.Params[0].Elem == clr.ElemString:
		return ilValue{}, ilEvent{kind: evExecute, arg: args[0]}
	case t.Is("Fungus", "Flowchart") && mem.Name == "StopAllBlocks" && len(args) == 0:
		return ilValue{}, ilEvent{kind: evStopAll}
	case t.Is(nsScenes, "SceneManager") && mem.Name == "LoadScene" && len(args) >= 1 && mem.Method.Params[0].Elem == clr.ElemString:
		return ilValue{}, ilEvent{kind: evLoad, arg: args[0]}
	case t.Is(nsScenes, "SceneManager") && (mem.Name == "LoadScene" || mem.Name == "LoadSceneAsync") && len(args) >= 1 &&
		(mem.Method.Params[0].Elem == clr.ElemString || mem.Method.Params[0].Elem == clr.ElemI4):
		return ilValue{}, ilEvent{kind: evLoad, arg: args[0], extra: true}
	case t.Is(nsUnity, "GameObject") && mem.Name == "SetActive" && len(args) == 1:
		return ilValue{}, ilEvent{kind: evSetActive, arg: args[0]}
	case t.Is("Fungus", "Command") && mem.Name == "Continue":
		return ilValue{}, ilEvent{kind: evContinue}
	case (t.Is(nsUnity, "Component") || t.Is(nsUnity, "GameObject") || t.Is(nsUnity, "Transform")) &&
		(mem.Name == "get_gameObject" || mem.Name == "get_transform" || mem.Name == "GetComponent" && len(args) == 0):
		// The same game object, or a component of it.
		return on, ilEvent{}
	case t.Is(nsUnity, "Object") && (mem.Name == "op_Equality" || mem.Name == "op_Inequality") && len(args) == 2 &&
		(args[0].kind == ilNull || args[1].kind == ilNull),
		t.Is(nsUnity, "Object") && mem.Name == "op_Implicit" && len(args) == 1:
		return ilValue{kind: ilNullTest}, ilEvent{}
	}
	return ilValue{}, ilEvent{}
}

// How deep activesOf follows the code a command's OnEnter calls or
// leaves to run later.
const activeDepth = 6

// activesOf is the game objects command t's own code sets active or
// inactive before it lets its block go on, each named by a saved field
// of t's that holds the game object or a component on it, as
// GameObject.SetActive with a constant is called on it, in order.
//
// The code is read from OnEnter: what it calls of its own class, and the
// delegates it makes, a lambda's or a closure's, which run later, as a
// tween's end does; a closure's copy of a field, and its reference to
// the command, are followed back to the field, unless the command's
// code sets that field itself. Only what happens before the block can
// go on is counted: before OnEnter, or code it calls, calls Continue,
// and in a delegate only if the block goes on from that delegate alone,
// after what it sets: not from other code of the method that makes it,
// nor from its callers' after the call. A Continue just before a return
// is taken as an early exit only when a null test alone jumps past it,
// to code beyond the return. A SetActive skipped by a jump, as in an if
// or a loop, is not counted, unless the jump only tests a reference for
// null; nor is one in a coroutine, nor in a delegate that never lets the
// block go on, which runs at a time that can't be told.
func activesOf(d *clr.Domain, t *clr.Type) []story.FungusActive {
	cmd := t
	enter := t.Method("OnEnter")
	for enter == nil {
		b, _, ok := d.Base(cmd)
		if !ok || b.Is("Fungus", "Command") || b.Assembly != t.Assembly {
			return nil
		}
		cmd, enter = b, b.Method("OnEnter")
	}
	inCmd := func(x *clr.Type) bool { // cmd or a class nested in it
		for i := 0; x != nil && i < 8; i++ {
			if x == cmd {
				return true
			}
			x = x.Outer
		}
		return false
	}
	events := map[*clr.Method][]ilEvent{}
	evs := func(m *clr.Method) []ilEvent {
		if e, ok := events[m]; ok {
			return e
		}
		// What only startOf reads leaves the rest as it was.
		e := slices.DeleteFunc(methodEvents(m), func(e ilEvent) bool { return e.extra || e.kind == evDeleteKey })
		events[m] = e
		return e
	}
	saved := map[*clr.Field]bool{}
	for x := t; x != nil && x.Assembly == t.Assembly; {
		for _, f := range savedFields(x) {
			if f.Sig == nil || f.Sig.Elem != clr.ElemClass {
				continue
			}
			if ft, ok := d.Resolve(f.Sig.Type); ok && (ft.Is(nsUnity, "GameObject") || d.Derives(ft, nsUnity, "Component")) {
				saved[f] = true
			}
		}
		if x == cmd {
			break
		}
		b, _, ok := d.Base(x)
		if !ok {
			break
		}
		x = b
	}
	// A closure's copies of the command's fields.
	copies := map[*clr.Field]*clr.Field{}
	var field func(v ilValue, m *clr.Method) *clr.Field
	field = func(v ilValue, m *clr.Method) *clr.Field {
		if v.kind != ilField {
			return nil
		}
		switch {
		case v.own && m.Type == cmd:
			if saved[v.field] {
				return v.field
			}
		case v.own && inCmd(m.Type):
			return copies[v.field]
		case v.via != nil && inCmd(m.Type) && v.via.Type == m.Type && v.via.Sig != nil && v.via.Sig.Type != nil:
			if ns, name := cmd.Full(); v.via.Sig.Type.Is(ns, name) && saved[v.field] {
				return v.field
			}
		}
		return nil
	}
	var all []*clr.Method
	var gather func(x *clr.Type, depth int)
	gather = func(x *clr.Type, depth int) {
		all = append(all, x.Methods...)
		if depth < 4 {
			for _, n := range x.Nested {
				gather(n, depth+1)
			}
		}
	}
	gather(cmd, 0)
	// A field the code sets itself no longer holds what the scene saved.
	for _, m := range all {
		for _, e := range evs(m) {
			if e.kind == evStore && m.Name != ".ctor" {
				delete(saved, e.field)
			}
		}
	}
	for _, m := range all {
		for _, e := range evs(m) {
			if e.kind == evStore && e.field.Type != cmd && inCmd(e.field.Type) {
				if f := field(e.arg, m); f != nil {
					copies[e.field] = f
				}
			}
		}
	}
	isContinue := func(fn *clr.Method) bool { return fn.Name == "Continue" && fn.Type.Is("Fungus", "Command") }
	ours := func(fn *clr.Method) bool { return fn != nil && inCmd(fn.Type) && fn.Name != ".ctor" }
	// goesOn reports whether m lets the block go on, itself or by code
	// it calls or leaves to run.
	var goesOn func(m *clr.Method, depth int, seen map[*clr.Method]bool) bool
	goesOn = func(m *clr.Method, depth int, seen map[*clr.Method]bool) bool {
		if depth > activeDepth || seen[m] {
			return false
		}
		seen[m] = true
		defer delete(seen, m)
		for _, e := range evs(m) {
			switch {
			case e.kind == evContinue:
				return true
			case (e.kind == evFunc || e.kind == evCall) && isContinue(e.fn):
				return true
			case (e.kind == evFunc || e.kind == evCall) && ours(e.fn) && goesOn(e.fn, depth+1, seen):
				return true
			}
		}
		return false
	}
	// lets reports whether event e of m lets the block go on, and so
	// leaves the rest to run after the next command may have.
	lets := func(m *clr.Method, i int, depth int) bool {
		es := evs(m)
		e := es[i]
		switch {
		case e.kind == evContinue, (e.kind == evFunc || e.kind == evCall) && isContinue(e.fn):
		case (e.kind == evFunc || e.kind == evCall) && ours(e.fn) && goesOn(e.fn, depth+1, map[*clr.Method]bool{m: true}):
		default:
			return false
		}
		if e.kind == evFunc || i+1 >= len(es) || es[i+1].kind != evReturn {
			return true
		}
		// One just before a return ends its own path, when only a null
		// test jumps past it, to code beyond the return: that code is
		// reached another way. Skipped by any other jump, as a bool's
		// "if (!wait) Continue();" is, it lets the block go on.
		guarded := false
		for _, b := range es {
			switch {
			case b.kind != evBranch:
			case b.target < 0 && b.at < e.at, b.at > e.at && b.target <= e.at:
				return true
			case b.at < e.at && b.target > e.at:
				if !b.null || b.target <= es[i+1].at {
					return true
				}
				guarded = true
			}
		}
		return !guarded
	}
	skipped := func(es []ilEvent, at int) bool { // jumped over, other than by a null test
		for _, b := range es {
			if b.kind != evBranch {
				continue
			}
			if b.target < 0 && b.at < at || b.target > at && b.at < at && !b.null || b.target <= at && at < b.at {
				return true
			}
		}
		return false
	}
	var out []story.FungusActive
	// later says the code that called m, once m returns, may let the
	// block go on.
	var visit func(m *clr.Method, ok, cond, later bool, depth int, seen map[*clr.Method]bool) bool
	visit = func(m *clr.Method, ok, cond, later bool, depth int, seen map[*clr.Method]bool) bool {
		if depth > activeDepth || seen[m] {
			return false
		}
		seen[m] = true
		defer delete(seen, m)
		es := evs(m)
		for i, e := range es {
			c := cond || skipped(es, e.at)
			switch {
			case e.kind == evSetActive:
				if f := field(e.on, m); ok && !c && f != nil && e.arg.kind == ilInt {
					a := story.FungusActive{Field: f.Name, On: e.arg.n != 0}
					if len(out) == 0 || out[len(out)-1] != a {
						out = append(out, a)
					}
				}
			case e.kind == evCall && ours(e.fn):
				goes := later
				for j := i + 1; j < len(es) && !goes; j++ {
					goes = lets(m, j, depth)
				}
				after := visit(e.fn, ok, c, goes, depth+1, seen)
				ok = ok && after
			case e.kind == evFunc && ours(e.fn):
				// Run later: counted only if the block goes on from it
				// alone: not by m's other code, nor its callers'.
				alone := ok && !later && goesOn(e.fn, depth+1, map[*clr.Method]bool{})
				for j := range es {
					if j != i && alone && lets(m, j, depth) {
						alone = false
					}
				}
				visit(e.fn, alone, c, false, depth+1, seen)
			}
			if lets(m, i, depth) {
				ok = false
			}
		}
		return ok
	}
	visit(enter, true, false, false, 0, map[*clr.Method]bool{})
	return out
}

// How deep startOf follows the code a title click calls or leaves to
// run.
const startDepth = 6

// startOf is how the game's title, its first scene, with no flowchart,
// starts a new game, where its code tells it, and a line on it for
// storyengine check -v; nil, and "" if the game has no such title.
//
// Of the calls the title's clicks set off, exactly one may load a scene
// with a flowchart, by code of the click's own class: the method called,
// what it calls of its class, and the delegates it makes, a lambda's or
// a closure's, followed startDepth deep. One method of those may load
// scenes: by name or build index, with each way through it loading one
// scene, chosen by at most one test of a saved number against a
// constant. The saved keys the code deletes are reset, and those it
// saves are named, so that a story that saves one of them plays its
// first scene instead. Code of any other shape leaves Start as it was.
func startOf(d *clr.Domain, g *fungus.Game) (*story.FungusStart, string) {
	if len(g.Scenes) < 2 || len(g.Scenes[0].Flowcharts) > 0 || len(g.Scenes[0].Clicks) == 0 {
		return nil, ""
	}
	none := func(why string) (*story.FungusStart, string) { return nil, "derived New Game: none, as " + why }
	var found []*clr.Method
	var start *story.FungusStart
	seen := map[*clr.Method]bool{}
	for _, ck := range g.Scenes[0].Clicks {
		m := clickMethod(d, ck)
		if m == nil || seen[m] {
			continue
		}
		seen[m] = true
		ms := reached(m)
		loads := 0
		for _, rm := range ms {
			for _, e := range methodEvents(rm) {
				if e.kind != evLoad {
					continue
				}
				s := loadedScene(g, e.arg)
				switch {
				case s == nil && e.arg.kind != ilString && e.arg.kind != ilInt:
					return none("a title click loads a scene its code doesn't name")
				case s != nil && len(s.Flowcharts) > 0:
					loads++
				}
			}
		}
		if loads == 0 {
			continue
		}
		found = append(found, m)
		if len(found) > 1 {
			return none(fmt.Sprintf("%d of the title's clicks load a scene with a flowchart", len(found)))
		}
		st, why := newGameOf(g, ms)
		if st == nil {
			return none(why)
		}
		start = st
	}
	if start == nil {
		return none("no title click loads a scene with a flowchart")
	}
	return start, ""
}

// clickMethod is the method a title click calls: of its class, or the
// nearest it derives from that has one, taking nothing, or a string as
// the click gives one; nil if there is none.
func clickMethod(d *clr.Domain, ck fungus.Click) *clr.Method {
	ns, name := "", ck.Class
	if i := strings.LastIndex(name, "."); i >= 0 {
		ns, name = name[:i], name[i+1:]
	}
	t, ok := d.Lookup(ck.Asm, ns, name)
	for i := 0; ok && i < 32; i++ {
		for _, m := range t.Methods {
			if m.Name != ck.Method || m.Sig == nil {
				continue
			}
			if p := m.Sig.Params; !ck.String && len(p) == 0 || ck.String && len(p) == 1 && p[0].Elem == clr.ElemString {
				return m
			}
		}
		t, _, ok = d.Base(t)
	}
	return nil
}

// reached is m and the methods its code calls of its own class, or a
// class nested in it, and the delegates it makes of them, startDepth
// deep, each once, in the order they are reached.
func reached(m *clr.Method) []*clr.Method {
	own := func(x *clr.Type) bool {
		for i := 0; x != nil && i < 8; i++ {
			if x == m.Type {
				return true
			}
			x = x.Outer
		}
		return false
	}
	var out []*clr.Method
	seen := map[*clr.Method]bool{}
	var walk func(fn *clr.Method, depth int)
	walk = func(fn *clr.Method, depth int) {
		if depth > startDepth || seen[fn] {
			return
		}
		seen[fn] = true
		out = append(out, fn)
		for _, e := range methodEvents(fn) {
			if (e.kind == evCall || e.kind == evFunc) && e.fn != nil && own(e.fn.Type) && e.fn.Name != ".ctor" {
				walk(e.fn, depth+1)
			}
		}
	}
	walk(m, 0)
	return out
}

// loadedScene is the scene a load of v loads, by its path or name, or
// its index in the build; nil if v names none.
func loadedScene(g *fungus.Game, v ilValue) *fungus.Scene {
	for _, s := range g.Scenes {
		switch v.kind {
		case ilInt:
			if int64(s.Index) == v.n {
				return s
			}
		case ilString:
			base := s.Path[strings.LastIndexAny(s.Path, "/\\")+1:]
			if strings.EqualFold(s.Path, v.s) || strings.EqualFold(strings.TrimSuffix(base, ".unity"), v.s) {
				return s
			}
		}
	}
	return nil
}

// The comparisons a jump makes, as Fungus's CompareOperator numbers
// them, by the opcode, short or long; and the opposite of each.
var (
	jumpCmp = map[string]int{"beq": 0, "bne.un": 1, "blt": 2, "bgt": 3, "ble": 4, "bge": 5}
	notCmp  = []int{1, 0, 5, 4, 3, 2}
	swapCmp = []int{0, 1, 3, 2, 5, 4} // the comparison with its sides swapped
)

// newGameOf is what the title's New Game does, by the methods ms its
// click reaches; nil, and why, if its code is not of the shape startOf
// takes.
func newGameOf(g *fungus.Game, ms []*clr.Method) (*story.FungusStart, string) {
	var st story.FungusStart
	var rm *clr.Method
	for _, m := range ms {
		for _, e := range methodEvents(m) {
			switch e.kind {
			case evDeleteAll:
				return nil, "New Game deletes every saved value"
			case evDeleteKey, evSet:
				keys := e.keys
				if e.key != "" {
					keys = []string{e.key}
				}
				if len(keys) == 0 {
					return nil, "New Game saves or deletes a key its code doesn't name"
				}
				for _, k := range keys {
					if e.kind == evDeleteKey && !slices.Contains(st.Resets, k) {
						st.Resets = append(st.Resets, k)
					}
				}
				if e.kind == evSet && !slices.Contains(st.Saves, e.key) {
					st.Saves = append(st.Saves, e.key)
				}
			case evLoad:
				if rm != nil && rm != m {
					return nil, "New Game loads scenes in more than one method"
				}
				rm = m
			}
		}
	}
	evs := methodEvents(rm)
	at := func(off int) int { // the first event at or after offset off
		return slices.IndexFunc(evs, func(e ilEvent) bool { return e.at >= off })
	}
	type end struct {
		taken int // -1 on no test, 0 if the test fails, 1 if it holds
		scene *fungus.Scene
		load  int // the load's event
	}
	var ends []end
	var test *ilEvent
	var walk func(i, taken int) bool
	walk = func(i, taken int) bool {
		load := -1
		for ; i >= 0 && i < len(evs); i++ {
			e := &evs[i]
			if e.kind == evBranch && e.depth > 0 { // a value carried over the jump, as from a ?:'s arm
				return false
			}
			switch {
			case e.kind == evGet:
			case e.kind == evDeleteKey || e.kind == evSet:
				if taken >= 0 { // only on one way through
					return false
				}
			case e.kind == evLoad:
				if load >= 0 {
					return false
				}
				load = i
			case e.kind == evReturn:
				if load < 0 {
					return false
				}
				s := loadedScene(g, evs[load].arg)
				if s == nil || len(s.Flowcharts) == 0 {
					return false
				}
				ends = append(ends, end{taken, s, load})
				return true
			case e.kind == evBranch && slices.Contains([]string{"br", "br.s", "leave", "leave.s"}, e.op):
				j := at(e.target)
				if j <= i { // only forward: no loop
					return false
				}
				i = j - 1
			case e.kind == evBranch:
				if test != nil || taken >= 0 || e.target < 0 {
					return false
				}
				test = e
				return walk(at(e.target), 1) && walk(i+1, 0)
			default:
				return false
			}
		}
		return false
	}
	if !walk(0, -1) {
		return nil, "New Game's scene loads are not each chosen by one test of a saved number"
	}
	if test == nil {
		st.Scene = ends[0].scene.Index
		return &st, ""
	}
	r, ok := routeTest(test)
	if !ok {
		return nil, "New Game tests something other than a saved number against a constant"
	}
	// One load both ways reach is a load of what the two ways leave, as
	// a ?: does, which the events, read in order, have only one of.
	if ends[0].load == ends[1].load {
		return nil, "New Game's scene loads are not each chosen by one test of a saved number"
	}
	var held, failed *fungus.Scene
	for _, e := range ends {
		if e.taken == 1 {
			held = e.scene
		} else {
			failed = e.scene
		}
	}
	first := 0
	for _, s := range g.Scenes {
		if len(s.Flowcharts) > 0 {
			first = s.Index
			break
		}
	}
	// The scene played when the test fails stays the plain start, the
	// first with a flowchart where it can be.
	if held.Index == first && failed.Index != first {
		held, failed = failed, held
		r.Cmp = notCmp[r.Cmp]
	}
	st.Scene = failed.Index
	if held != failed {
		r.Scene = held.Index
		st.Routes = []story.FungusRoute{r}
	}
	return &st, ""
}

// routeTest is the test a conditional jump makes, as a route taken
// where the jump is: a number saved under a key compared with a
// constant; false for any other.
func routeTest(e *ilEvent) (story.FungusRoute, bool) {
	op := strings.TrimSuffix(e.op, ".s")
	if op == "brtrue" || op == "brfalse" {
		cmp := 1 // not 0
		if op == "brfalse" {
			cmp = 0
		}
		if e.x.kind != ilSaved || e.x.n != 0 || e.x.key == "" || e.x.dflt {
			return story.FungusRoute{}, false
		}
		return story.FungusRoute{Key: e.x.key, Cmp: cmp}, true
	}
	cmp, ok := jumpCmp[op]
	if !ok {
		return story.FungusRoute{}, false
	}
	x, y := e.x, e.y
	if x.kind == ilInt && y.kind == ilSaved {
		x, y = y, x
		cmp = swapCmp[cmp]
	}
	if x.kind != ilSaved || x.n != 0 || x.key == "" || x.dflt || y.kind != ilInt {
		return story.FungusRoute{}, false
	}
	return story.FungusRoute{Key: x.key, Cmp: cmp, Value: y.n}, true
}
