package chatvm

import (
	"slices"
	"unicode"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/clrvm"
)

// Story is the chapters the game plays as its story, by their index in
// Code.Chapters, in the order it plays them: the chapters that the
// game's loader adds, in the order its code adds them (the method of
// the game's that adds the most chapter classes as Unity components,
// two at least), each of them that calls End where the game has an End;
// failing a loader, every chapter that calls End, in the order the
// assembly defines them; with no End, every chapter.
func (g *Game) Story() []int {
	ends := make([]bool, len(g.Code.Chapters))
	for i, cs := range g.chapterCalls() {
		ends[i] = g.End == nil || slices.Contains(cs, g.End)
	}
	index := map[*clr.Type]int{}
	for i, c := range g.Code.Chapters {
		index[c.Type] = i
	}
	var best []int
	for _, t := range g.Asm.Types {
		for _, m := range t.Methods {
			if order := g.adds(m, index); len(order) > len(best) {
				best = order
			}
		}
	}
	var out []int
	if len(best) >= 2 {
		for _, i := range best {
			if ends[i] {
				out = append(out, i)
			}
		}
	}
	if len(out) == 0 {
		for i, e := range ends {
			if e {
				out = append(out, i)
			}
		}
	}
	return out
}

// adds is the chapters, by index, that m adds as components, in the
// order its code does, each once.
func (g *Game) adds(m *clr.Method, index map[*clr.Type]int) []int {
	if m.RVA == 0 {
		return nil
	}
	ins, err := m.Instructions()
	if err != nil {
		return nil
	}
	var out []int
	for _, in := range ins {
		if in.Op != clr.OpCall && in.Op != clr.OpCallvirt {
			continue
		}
		mem, ok := m.Type.Assembly.Member(in.Token())
		if !ok || mem.Name != "AddComponent" || len(mem.Args) != 1 || mem.Owner == nil || mem.Owner.Type == nil {
			continue
		}
		if ns, _ := mem.Owner.Type.Full(); ns != "UnityEngine" {
			continue
		}
		t, ok := g.dom.Resolve(mem.Args[0].Named())
		if !ok {
			continue
		}
		if i, ok := index[t]; ok && !slices.Contains(out, i) {
			out = append(out, i)
		}
	}
	return out
}

// Sites are the choice points of chapter i, by the index of
// Code.Chapters, in the order its runners' code has them: for each call
// of the base class's Wait, the call that starts it as a coroutine, the
// first StartCoroutine after it. A choice put to the chooser is at the
// site its Wait was started from (Suspended's Site).
func (g *Game) Sites(i int) []clrvm.Caller {
	if i < 0 || i >= len(g.Code.Chapters) {
		return nil
	}
	var out []clrvm.Caller
	for _, n := range g.Code.Chapters[i].Next {
		ins, err := n.Instructions()
		if err != nil {
			continue
		}
		waiting := false
		for _, in := range ins {
			if in.Op != clr.OpCall && in.Op != clr.OpCallvirt {
				continue
			}
			mem, ok := n.Type.Assembly.Member(in.Token())
			if !ok {
				continue
			}
			switch {
			case mem.Def == g.Code.Wait:
				waiting = true
			case waiting && startsCoroutine(mem):
				out = append(out, clrvm.Caller{Method: n, Offset: in.Offset})
				waiting = false
			}
		}
	}
	return out
}

func startsCoroutine(mem *clr.Member) bool {
	return mem.Name == "StartCoroutine" && mem.Owner != nil && mem.Owner.Type != nil && mem.Owner.Type.Is("UnityEngine", "MonoBehaviour")
}

// Titles are the titles the game gives its first n chapters, as its
// code works them out: the results, for chapter indexes 0 to n-1, of
// the one static method of the game's that takes an int and returns a
// string, whose code switches on it, and whose results for those
// indexes are all numbers (as a year is), each another; nil if no such
// method, or more than one.
func (g *Game) Titles(n int) []string {
	if n <= 0 {
		return nil
	}
	var found []string
	count := 0
	for _, t := range g.Asm.Types {
		for _, m := range t.Methods {
			s := m.Sig
			if !m.Static() || m.RVA == 0 || s == nil || s.Ret.Elem != clr.ElemString || len(s.Params) != 1 || s.Params[0].Elem != clr.ElemI4 || !switches(m) {
				continue
			}
			if out := g.numbers(m, n); out != nil {
				found = out
				count++
			}
		}
	}
	if count != 1 {
		return nil
	}
	return found
}

// switches reports whether m's code has a switch.
func switches(m *clr.Method) bool {
	ins, err := m.Instructions()
	if err != nil {
		return false
	}
	return slices.ContainsFunc(ins, func(in clr.Instr) bool { return in.Op == clr.OpSwitch })
}

// numbers are m's results for 0 to n-1, run alone on a VM of the game's
// code with no host, if each is a number of digits alone, and each
// another; nil if not.
func (g *Game) numbers(m *clr.Method, n int) []string {
	vm := clrvm.New(g.dom, nil)
	vm.MaxSteps = 10_000
	var out []string
	for i := range n {
		v, err := vm.Call(m, clrvm.Int(int32(i)))
		if err != nil {
			return nil
		}
		s, ok := v.AsString()
		if !ok || s == "" || len(s) > 8 || slices.Contains(out, s) {
			return nil
		}
		for _, r := range s {
			if !unicode.IsDigit(r) {
				return nil
			}
		}
		out = append(out, s)
	}
	return out
}

// PostsPlayerNote reports whether chapter i, by the index of
// Code.Chapters, posts a line about the player (RolePlayerNote) at a
// site of its code, as a constant message type: an ending where the
// player goes away, told apart from the chapter's other ending.
func (g *Game) PostsPlayerNote(i int) bool {
	if i < 0 || i >= len(g.Code.Chapters) {
		return false
	}
	for _, n := range nestedMoveNexts(g.Asm, g.Code.Chapters[i].Type) {
		for _, v := range g.postsWith(n) {
			if _, role := g.Kind(v); role == RolePlayerNote {
				return true
			}
		}
	}
	return false
}
