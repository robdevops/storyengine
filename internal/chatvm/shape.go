// Package chatvm plays the chapters of a chat game whose story is C#
// code (the shape package chatcode finds) on package clrvm: it runs the
// chapters' own coroutines, as compiled, on a virtual clock, and records
// what they show as events: the partner's lines and the player's typed
// replies, the waits between them, choices, notes, and the saved values
// (PlayerPrefs) the code sets.
//
// Only the chapter classes, their base class, the static class of saved
// values and the type of the pauses they build run as compiled. Every
// other method of the game's assembly is a stub, as the reference driver
// rewrites them: a stub that returns an IEnumerator gives a recorded
// coroutine, which the scheduler plays by its role (the partner's typing
// and idle pauses, a line, the player's reply, a scripted reply); any
// other returns a zero value, or for a class of the game one object of
// that class, never set up. The calls into Unity and .NET that the
// chapters make are done by a fixed host table; any other fails the run.
//
// Everything is found by the shape of the code, never by the names the
// game gives its classes, fields or methods: only .NET's and Unity's own
// names (IEnumerator, MoveNext, MonoBehaviour, PlayerPrefs, Awake) are
// matched.
package chatvm

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/robdevops/storyengine/internal/chatcode"
	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/clrvm"
)

// ErrShape is a game whose code lacks a part the scheduler needs.
var ErrShape = errors.New("the chat game's code lacks a part it needs")

func shapeErr(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrShape, fmt.Sprintf(format, args...))
}

// Game is a chat game's code as the scheduler plays it: the shape
// chatcode found and the parts of it each role is played by.
type Game struct {
	// Code is the shape chatcode found, and Asm the game's assembly.
	Code *chatcode.Game
	Asm  *clr.Assembly

	// Display is the class of the writer, the chat window. Its
	// coroutines, all stubs, are played by role: Sender posts a line
	// (a string, a message type, a delay before it), Scripted types a
	// reply for the player (a string), Waits shows the partner's pauses
	// (a list of Pause). Buttons shows the three choices (three strings,
	// called by the base class's wait); Status (a string) and Remember
	// (no parameters) are notes the chapters show, nil if none.
	Display                   *clr.Type
	Sender, Scripted, Waits   *clr.Method
	Buttons, Status, Remember *clr.Method
	// End is the method, of another class, that the most chapters call
	// with a bool to end the chapter, more than any other such method
	// and by more than half the chapters; nil if none.
	End *clr.Method
	// Press is the base class's abstract method that a button press
	// calls with the answer, 1 to 3.
	Press *clr.Method

	// Values is the static class of saved values: the one whose
	// methods wrap PlayerPrefs that the chapters call most. Guarded
	// are the other such classes; a call into one is counted.
	Values  *clr.Type
	Guarded []*clr.Type

	// Pause is the type of a pause, the items of Waits' list: its kind,
	// an enum, in PauseKind, and its length in seconds in PauseTime.
	// PauseKinds are the kind enum's names, by value.
	Pause                *clr.Type
	PauseKind, PauseTime *clr.Field
	PauseKinds           []string

	// Messages are the names of the message type Sender takes, by
	// value. You is the type the writer posts the player's reply with,
	// and Them the one the chapters post most, the partner's line.
	Messages  []string
	You, Them int32
	kinds     []string
	roles     []Role
	// Partner is the name the game shows the partner's lines by, from
	// its code; "" if the code doesn't say (partner).
	Partner string

	// Entries are the chapters' first coroutines, by the index of
	// Code.Chapters: of a chapter's runners, the first that none of its
	// coroutines starts.
	Entries []*clr.Method

	kept   map[*clr.Type]bool
	byName map[string]*clr.Type
	// platform are the methods of kept types that call into a platform
	// wrapper, by their Ref's String: stubs.
	platform map[string]*clr.Method
	dom      *clr.Domain
}

// Find is the game g, as chatcode found it in assembly a, as the
// scheduler plays it; ErrShape if a part it needs is missing.
func Find(a *clr.Assembly, g *chatcode.Game) (*Game, error) {
	if a == nil || g == nil || g.Writer == nil || g.Base == nil || len(g.Chapters) == 0 {
		return nil, shapeErr("no chat game")
	}
	d := &clr.Domain{}
	if err := d.Add(a); err != nil {
		return nil, shapeErr("its assembly can't be read")
	}
	gm := &Game{Code: g, Asm: a, Display: g.Writer.Type, kept: map[*clr.Type]bool{}, byName: map[string]*clr.Type{}, dom: d}
	for _, t := range a.Types {
		gm.byName[t.String()] = t
	}
	if err := gm.display(); err != nil {
		return nil, err
	}
	if err := gm.base(); err != nil {
		return nil, err
	}
	called := gm.chapterCalls()
	gm.notes(called)
	gm.values(called)
	if err := gm.messages(); err != nil {
		return nil, err
	}
	gm.keep()
	if err := gm.ownState(); err != nil {
		return nil, err
	}
	gm.platformCalls()
	if err := gm.platformOnly(); err != nil {
		return nil, err
	}
	gm.entries()
	gm.Partner = gm.partner()
	return gm, nil
}

// display finds the display class's coroutines and the pause type.
func (g *Game) display() error {
	for _, m := range g.Display.Methods {
		s := m.Sig
		if m.Static() || s == nil || !enumerator(s.Ret) || m == g.Code.Writer {
			continue
		}
		switch {
		case len(s.Params) == 3 && s.Params[0].Elem == clr.ElemString && s.Params[1].Elem == clr.ElemValueType && s.Params[2].Elem == clr.ElemR4:
			g.Sender = first(g.Sender, m)
		case len(s.Params) == 1 && s.Params[0].Elem == clr.ElemString:
			g.Scripted = first(g.Scripted, m)
		case len(s.Params) == 1 && s.Params[0].Elem == clr.ElemGenericInst && len(s.Params[0].Args) == 1:
			if t, ok := g.dom.Resolve(s.Params[0].Args[0].Named()); ok && g.Waits == nil {
				g.Waits, g.Pause = m, t
			}
		}
	}
	if g.Sender == nil || g.Waits == nil {
		return shapeErr("no coroutine that posts a line or shows pauses")
	}
	for _, f := range g.Pause.Fields {
		switch {
		case f.Static():
		case f.Sig.Elem == clr.ElemValueType && g.PauseKind == nil:
			g.PauseKind = f
		case f.Sig.Elem == clr.ElemR4 && g.PauseTime == nil:
			g.PauseTime = f
		}
	}
	if g.PauseKind == nil || g.PauseTime == nil {
		return shapeErr("a pause without a kind and a length")
	}
	k, ok := g.dom.Resolve(g.PauseKind.Sig.Named())
	if !ok {
		return shapeErr("a pause kind of no enum")
	}
	g.PauseKinds = enumNames(k)
	for _, def := range calledBy(g.Code.WaitNext) {
		s := def.Sig
		if def.Type == g.Display && !def.Static() && s.Ret.Elem == clr.ElemVoid && len(s.Params) == 3 &&
			s.Params[0].Elem == clr.ElemString && s.Params[1].Elem == clr.ElemString && s.Params[2].Elem == clr.ElemString {
			g.Buttons = def
			break
		}
	}
	if g.Buttons == nil {
		return shapeErr("a wait that shows no buttons")
	}
	return nil
}

func first(had, m *clr.Method) *clr.Method {
	if had != nil {
		return had
	}
	return m
}

// base finds the base class's method that a button press calls.
func (g *Game) base() error {
	for _, m := range g.Code.Base.Methods {
		s := m.Sig
		if !m.Static() && m.Flags&clr.MethodAbstract != 0 && s != nil && s.Ret.Elem == clr.ElemVoid &&
			len(s.Params) == 1 && s.Params[0].Elem == clr.ElemI4 {
			if g.Press != nil {
				return shapeErr("two methods a button press could call")
			}
			g.Press = m
		}
	}
	if g.Press == nil {
		return shapeErr("no method a button press calls")
	}
	return nil
}

// chapterCalls is, for each chapter by index, the methods its
// coroutines (the MoveNext of every type nested in it) call, each as
// often as it is called.
func (g *Game) chapterCalls() [][]*clr.Method {
	out := make([][]*clr.Method, len(g.Code.Chapters))
	for i, c := range g.Code.Chapters {
		for _, n := range nestedMoveNexts(g.Asm, c.Type) {
			out[i] = append(out[i], calledBy(n)...)
		}
	}
	return out
}

// notes finds the display's notes and the chapters' end.
func (g *Game) notes(called [][]*clr.Method) {
	var status, remember []*clr.Method
	ends := map[*clr.Method]int{}
	for _, cs := range called {
		seen := map[*clr.Method]bool{}
		for _, def := range cs {
			s := def.Sig
			if def.Static() || s.Ret.Elem != clr.ElemVoid {
				continue
			}
			switch {
			case def.Type == g.Display && len(s.Params) == 1 && s.Params[0].Elem == clr.ElemString:
				if !slices.Contains(status, def) {
					status = append(status, def)
				}
			case def.Type == g.Display && len(s.Params) == 0:
				if !slices.Contains(remember, def) {
					remember = append(remember, def)
				}
			case def.Type != g.Display && len(s.Params) == 1 && s.Params[0].Elem == clr.ElemBool && !seen[def]:
				seen[def] = true
				ends[def]++
			}
		}
	}
	if len(status) == 1 {
		g.Status = status[0]
	}
	g.Remember = g.likeStatus(remember)
	var end []*clr.Method
	most := 0
	for m, n := range ends {
		if g.within(m.Type) || 2*n <= len(called) || n < most {
			continue
		}
		if n > most {
			most, end = n, nil
		}
		end = append(end, m)
	}
	if len(end) == 1 {
		g.End = end[0]
	}
}

// likeStatus is the one method of ms that shows a label as the status
// does: it starts a coroutine of the display's whose code is the status
// coroutine's, operands aside. Nil if there is not exactly one, or no
// status.
func (g *Game) likeStatus(ms []*clr.Method) *clr.Method {
	want := opcodes(runnerOf(g.Status))
	if want == "" {
		return nil
	}
	var out []*clr.Method
	for _, m := range ms {
		if opcodes(runnerOf(m)) == want {
			out = append(out, m)
		}
	}
	if len(out) != 1 {
		return nil
	}
	return out[0]
}

// runnerOf is the MoveNext of the one coroutine of its own class with
// no parameters that m calls.
func runnerOf(m *clr.Method) *clr.Method {
	var run *clr.Method
	for _, c := range calledBy(m) {
		if c.Type == m.Type && !c.Static() && len(c.Sig.Params) == 0 && enumerator(c.Sig.Ret) {
			if run != nil && run != c {
				return nil
			}
			run = c
		}
	}
	if run == nil {
		return nil
	}
	ins, err := run.Instructions()
	if err != nil {
		return nil
	}
	for _, in := range ins {
		if in.Op != clr.OpNewobj {
			continue
		}
		if ctor := calledDef(run.Type.Assembly, in); ctor != nil && ctor.Type.Outer == run.Type {
			return moveNextOf(ctor.Type)
		}
	}
	return nil
}

// opcodes is m's code as its opcodes alone; "" for no code.
func opcodes(m *clr.Method) string {
	if m == nil {
		return ""
	}
	ins, err := m.Instructions()
	if err != nil {
		return ""
	}
	var b strings.Builder
	for _, in := range ins {
		b.WriteString(itoa(int64(in.Op)))
		b.WriteByte(' ')
	}
	return b.String()
}

// within reports whether t is the base class, a chapter or a type
// nested in one.
func (g *Game) within(t *clr.Type) bool {
	bns, bname := g.Code.Base.Full()
	for i := 0; t != nil && i < maxDepth; i++ {
		if g.dom.Derives(t, bns, bname) {
			return true
		}
		t = t.Outer
	}
	return false
}

// values finds the class of saved values: of the static classes whose
// methods call PlayerPrefs, the one the chapters call most.
func (g *Game) values(called [][]*clr.Method) {
	var cands []*clr.Type
	for _, t := range g.Asm.Types {
		if t.Abstract() && t.Flags&clr.TypeSealed != 0 && !t.Interface() && callsPrefs(t) {
			cands = append(cands, t)
		}
	}
	calls := map[*clr.Type]int{}
	for _, cs := range called {
		for _, def := range cs {
			calls[def.Type]++
		}
	}
	for _, t := range cands {
		if g.Values == nil || calls[t] > calls[g.Values] {
			g.Values = t
		}
	}
	for _, t := range cands {
		if t != g.Values {
			g.Guarded = append(g.Guarded, t)
		}
	}
}

// callsPrefs reports whether a method of t calls PlayerPrefs.
func callsPrefs(t *clr.Type) bool {
	for _, m := range t.Methods {
		ins, err := m.Instructions()
		if err != nil {
			continue
		}
		for _, in := range ins {
			if in.Op != clr.OpCall && in.Op != clr.OpCallvirt {
				continue
			}
			if mem, ok := t.Assembly.Member(in.Token()); ok && mem.Owner != nil && mem.Owner.Named().Is("UnityEngine", "PlayerPrefs") {
				return true
			}
		}
	}
	return false
}

// messages finds the message types' roles: the writer's own, the
// chapters' most used, and the others' by their names' words.
func (g *Game) messages() error {
	t, ok := g.dom.Resolve(g.Sender.Sig.Params[1].Named())
	if !ok {
		return shapeErr("lines of no message type")
	}
	g.Messages = enumNames(t)
	g.You, g.Them = -1, -1
	for _, n := range nestedMoveNexts(g.Asm, g.Display) {
		if v := g.postsWith(n); len(v) > 0 && g.You < 0 {
			g.You = v[0]
		}
	}
	counts := map[int32]int{}
	for _, c := range g.Code.Chapters {
		for _, n := range nestedMoveNexts(g.Asm, c.Type) {
			for _, v := range g.postsWith(n) {
				counts[v]++
			}
		}
	}
	for v, n := range counts {
		if v != g.You && (g.Them < 0 || n > counts[g.Them] || n == counts[g.Them] && v < g.Them) {
			g.Them = v
		}
	}
	g.kinds, g.roles = messageKinds(g.Messages, g.You, g.Them)
	return nil
}

// postsWith is the message types, as constants, that next posts lines
// with, a call of Sender each.
func (g *Game) postsWith(next *clr.Method) []int32 {
	ins, err := next.Instructions()
	if err != nil {
		return nil
	}
	var out []int32
	for i, in := range ins {
		if i < 2 || in.Op != clr.OpCall && in.Op != clr.OpCallvirt || calledDef(next.Type.Assembly, in) != g.Sender {
			continue
		}
		if ins[i-1].Op != opLdcR4 {
			continue
		}
		if v, ok := ins[i-2].Int(); ok {
			out = append(out, v)
		}
	}
	return out
}

const opLdcR4 clr.Op = 0x22

// keep marks the types that run as compiled: the base class, the
// classes deriving from it, the class of saved values, the pause type,
// and the types nested in those.
func (g *Game) keep() {
	roots := map[*clr.Type]bool{g.Code.Base: true, g.Pause: true}
	if g.Values != nil {
		roots[g.Values] = true
	}
	bn, bname := g.Code.Base.Full()
	for _, t := range g.Asm.Types {
		if g.dom.Derives(t, bn, bname) {
			roots[t] = true
		}
	}
	for _, t := range g.Asm.Types {
		for o, i := t, 0; o != nil && i < maxDepth; o, i = o.Outer, i+1 {
			if roots[o] {
				g.kept[t] = true
				break
			}
		}
	}
}

// ownState is ErrShape if kept code keeps state that a chapter's run
// would share with the next: a static field written outside a static
// constructor, or a field written on an object of a stubbed class (the
// one object a stub gives, which lives as long as the Machine). A run
// is resumed by playing its chapter again on a new Machine (see State),
// so such state would be lost; the reference driver refuses static
// writes the same way.
func (g *Game) ownState() error {
	for _, t := range g.Asm.Types {
		if !g.kept[t] {
			continue
		}
		for _, m := range t.Methods {
			if m.Name == ".cctor" && m.Static() {
				continue
			}
			ins, err := m.Instructions()
			if err != nil {
				continue
			}
			for _, in := range ins {
				if in.Op != clr.OpStsfld && in.Op != clr.OpStfld {
					continue
				}
				if in.Op == clr.OpStsfld {
					return shapeErr("kept code writes a static field outside a static constructor")
				}
				mem, ok := t.Assembly.Member(in.Token())
				if !ok {
					continue
				}
				if f, ok := mem.Def.(*clr.Field); ok && f.Type != nil && f.Type.Assembly == g.Asm && !g.kept[f.Type] {
					return shapeErr("kept code writes a field of a stubbed class")
				}
			}
		}
	}
	return nil
}

// platformCalls finds the methods of kept types that call into an
// assembly other than the game's own, .NET's and Unity's: a platform's
// wrapper, such as a store's achievements. They are stubbed, as the
// platform is never there: the reference driver runs them as compiled,
// on a platform check that is false, and they do nothing.
func (g *Game) platformCalls() {
	g.platform = map[string]*clr.Method{}
	for _, t := range g.Asm.Types {
		if !g.kept[t] {
			continue
		}
		for _, m := range t.Methods {
			if m.Name != ".ctor" && m.Name != ".cctor" && g.callsPlatform(m) {
				g.platform[clrvm.MethodRef(m).String()] = m
			}
		}
	}
}

// platformOnly is ErrShape if a method stubbed for its platform calls
// also do something the reference driver, which runs the method, would
// record or keep: set a saved value, write a field, start a coroutine,
// call a method of a role, or run kept code that isn't itself stubbed
// so. A stub would drop it.
func (g *Game) platformOnly() error {
	roles := map[*clr.Method]bool{}
	for _, r := range []*clr.Method{g.Code.Writer, g.Sender, g.Scripted, g.Waits, g.Buttons, g.Status, g.Remember, g.End} {
		if r != nil {
			roles[r] = true
		}
	}
	for _, m := range g.platform {
		ins, err := m.Instructions()
		if err != nil {
			continue
		}
		for _, in := range ins {
			switch in.Op {
			case clr.OpStfld, clr.OpStsfld, clr.OpCall, clr.OpCallvirt, clr.OpNewobj:
			default:
				continue
			}
			mem, ok := m.Type.Assembly.Member(in.Token())
			if !ok || mem.Owner == nil {
				continue
			}
			if in.Op == clr.OpStfld || in.Op == clr.OpStsfld {
				// A closure's own fields, set as it is made, are the
				// method's locals; any other field outlives the call.
				if f, ok := mem.Def.(*clr.Field); !ok || in.Op == clr.OpStsfld || !closureOf(f.Type, m.Type) {
					return shapeErr("a method stubbed for its platform calls writes a field")
				}
				continue
			}
			if o := mem.Owner.Named(); o.Is("UnityEngine", "PlayerPrefs") || o.Is("UnityEngine", "MonoBehaviour") && mem.Name == "StartCoroutine" {
				return shapeErr("a method stubbed for its platform calls saves a value or starts a coroutine")
			}
			def, _ := mem.Def.(*clr.Method)
			if def == nil || def.Name == ".ctor" {
				continue
			}
			if roles[def] {
				return shapeErr("a method stubbed for its platform calls shows something")
			}
			if g.kept[def.Type] {
				if _, stubbed := g.platform[clrvm.MethodRef(def).String()]; !stubbed {
					return shapeErr("a method stubbed for its platform calls runs other kept code")
				}
			}
		}
	}
	return nil
}

// closureOf reports whether t is a compiler's class nested in owner:
// a closure or an iterator, whose name the compiler makes with '<'.
func closureOf(t, owner *clr.Type) bool {
	return t != nil && t.Outer == owner && strings.ContainsAny(t.Name, "<")
}

func (g *Game) callsPlatform(m *clr.Method) bool {
	ins, err := m.Instructions()
	if err != nil {
		return false
	}
	for _, in := range ins {
		if in.Op != clr.OpCall && in.Op != clr.OpCallvirt && in.Op != clr.OpNewobj {
			continue
		}
		mem, ok := m.Type.Assembly.Member(in.Token())
		if !ok || mem.Owner == nil || mem.Owner.Type == nil {
			continue
		}
		if a := mem.Owner.Type.Assembly; a != "" && !strings.EqualFold(a, g.Asm.Name) && !systemAssembly(a) {
			return true
		}
	}
	return false
}

// systemAssembly reports whether the assembly called name is .NET's or
// Unity's.
func systemAssembly(name string) bool {
	n := strings.ToLower(name)
	for _, p := range []string{"mscorlib", "netstandard", "system", "mono.", "unityengine", "unity."} {
		if n == p || strings.HasPrefix(n, p) {
			return true
		}
	}
	return false
}

// entries finds each chapter's first coroutine.
func (g *Game) entries() {
	for _, c := range g.Code.Chapters {
		started := map[*clr.Method]bool{}
		for _, n := range nestedMoveNexts(g.Asm, c.Type) {
			for _, def := range calledBy(n) {
				started[def] = true
			}
		}
		var e *clr.Method
		for _, r := range c.Runners {
			if !started[r] {
				e = r
				break
			}
		}
		if e == nil {
			e = c.Runners[0]
		}
		g.Entries = append(g.Entries, e)
	}
}

// Kept reports whether t runs as compiled, not stubbed.
func (g *Game) Kept(t *clr.Type) bool { return g.kept[t] }

const maxDepth = 8

// enumerator reports whether s is System.Collections.IEnumerator.
func enumerator(s *clr.Sig) bool {
	return s != nil && s.Elem == clr.ElemClass && s.Type != nil && s.Type.Is("System.Collections", "IEnumerator")
}

// coroutine reports whether s is IEnumerator or IEnumerator<T>, the
// results that make a stub a recorded coroutine.
func coroutine(s *clr.Sig) bool {
	return enumerator(s) || s != nil && s.Elem == clr.ElemGenericInst && s.Type != nil && s.Type.Is("System.Collections.Generic", "IEnumerator`1")
}

// enumNames are the names of enum t's values, in the order it declares
// them, which are their values: 0, 1 and on.
func enumNames(t *clr.Type) []string {
	var out []string
	for _, f := range t.Fields {
		if f.Static() && f.Flags&clr.FieldLiteral != 0 {
			out = append(out, f.Name)
		}
	}
	return out
}

// nestedMoveNexts are the MoveNext methods of the types nested in t, at
// any depth, in the order the assembly defines them.
func nestedMoveNexts(a *clr.Assembly, t *clr.Type) []*clr.Method {
	var out []*clr.Method
	for _, n := range a.Types {
		in := false
		for o, i := n.Outer, 0; o != nil && i < maxDepth; o, i = o.Outer, i+1 {
			if o == t {
				in = true
				break
			}
		}
		if !in {
			continue
		}
		if m := moveNextOf(n); m != nil {
			out = append(out, m)
		}
	}
	return out
}

// moveNextOf is t's MoveNext() bool; nil if none.
func moveNextOf(t *clr.Type) *clr.Method {
	for _, m := range t.Methods {
		if m.Name == "MoveNext" && !m.Static() && m.Sig != nil && len(m.Sig.Params) == 0 && m.Sig.Ret.Elem == clr.ElemBool {
			return m
		}
	}
	return nil
}

// calledBy is the methods of its own assembly that m calls, in order,
// each as often as it is called.
func calledBy(m *clr.Method) []*clr.Method {
	if m == nil {
		return nil
	}
	ins, err := m.Instructions()
	if err != nil {
		return nil
	}
	var out []*clr.Method
	for _, in := range ins {
		if in.Op != clr.OpCall && in.Op != clr.OpCallvirt {
			continue
		}
		if def := calledDef(m.Type.Assembly, in); def != nil && def.Sig != nil {
			out = append(out, def)
		}
	}
	return out
}

// calledDef is the method the call in calls, if a defines it.
func calledDef(a *clr.Assembly, in clr.Instr) *clr.Method {
	mem, ok := a.Member(in.Token())
	if !ok {
		return nil
	}
	m, _ := mem.Def.(*clr.Method)
	return m
}

// Role is whose a line is.
type Role uint8

// The roles of a line.
const (
	// RoleNone is an event that is no line.
	RoleNone Role = iota
	// RolePlayer is the player's line.
	RolePlayer
	// RolePartner is the partner's line.
	RolePartner
	// RolePartnerNote is a line about the partner, such as their
	// signing in or going away: a message type whose name starts as
	// the partner's line's does, and ends otherwise.
	RolePartnerNote
	// RolePlayerNote is such a line about the player.
	RolePlayerNote
	// RoleOther is a line of any other message type.
	RoleOther
)

// messageKinds are each message type's event kind and role. The names
// of the player's and the partner's line types end in the same words
// (the "message" words), and start with the player's and the partner's
// words. A line of the player's is "you", of the partner's "them"; of
// another type whose name starts with the partner's words, the rest of
// its name; with the player's, its whole name; and any other,
// "msg." and its name; each lowercased.
func messageKinds(names []string, you, them int32) ([]string, []Role) {
	kinds, roles := make([]string, len(names)), make([]Role, len(names))
	var player, partner []string
	if you >= 0 && them >= 0 && int(you) < len(names) && int(them) < len(names) {
		a, b := camelWords(names[you]), camelWords(names[them])
		k := 0
		for k < len(a)-1 && k < len(b)-1 && a[len(a)-1-k] == b[len(b)-1-k] {
			k++
		}
		if k > 0 {
			player, partner = a[:len(a)-k], b[:len(b)-k]
		}
	}
	for v, n := range names {
		w := camelWords(n)
		switch {
		case int32(v) == you:
			kinds[v], roles[v] = "you", RolePlayer
		case int32(v) == them:
			kinds[v], roles[v] = "them", RolePartner
		case len(partner) > 0 && len(w) > len(partner) && slices.Equal(w[:len(partner)], partner):
			kinds[v], roles[v] = strings.ToLower(strings.Join(w[len(partner):], "")), RolePartnerNote
		case len(player) > 0 && len(w) > len(player) && slices.Equal(w[:len(player)], player):
			kinds[v], roles[v] = strings.ToLower(n), RolePlayerNote
		default:
			kinds[v], roles[v] = "msg."+strings.ToLower(n), RoleOther
		}
	}
	return kinds, roles
}

// camelWords splits a name before each capital that follows a small
// letter or a digit.
func camelWords(s string) []string {
	var out []string
	rs := []rune(s)
	start := 0
	for i := 1; i < len(rs); i++ {
		if unicode.IsUpper(rs[i]) && (unicode.IsLower(rs[i-1]) || unicode.IsDigit(rs[i-1])) {
			out = append(out, string(rs[start:i]))
			start = i
		}
	}
	if len(rs) > 0 {
		out = append(out, string(rs[start:]))
	}
	return out
}

// Kind is the event kind of a line of message type v, and its role.
func (g *Game) Kind(v int32) (string, Role) {
	if v < 0 || int(v) >= len(g.kinds) {
		return fmt.Sprintf("msg.%d", v), RoleOther
	}
	return g.kinds[v], g.roles[v]
}
