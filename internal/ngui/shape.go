package ngui

import (
	"fmt"
	"strings"

	"github.com/robdevops/storyengine/internal/clr"
)

// NGUI's classes the shapes below go by: its base widget, its label and
// the label's text setter.
const (
	widgetClass = "UIWidget"
	labelClass  = "UILabel"
	textSetter  = "set_text"
	methodAcc   = 0x7 // a method's access, in its flags
	methodPub   = 0x6
	maxMethods  = 4096 // bounds the methods one reach visits
)

// ResourcePath is the one path t's code, or its nested types', loads by
// Resources.Load with a constant string; false if none or more than one.
func ResourcePath(t *clr.Type) (string, bool) {
	paths := map[string]bool{}
	var last string
	for _, m := range methodsOf(t) {
		ins, err := m.Instructions()
		if err != nil {
			continue
		}
		for i, in := range ins {
			if in.Op != clr.OpCall || i == 0 || ins[i-1].Op != clr.OpLdstr {
				continue
			}
			mem, ok := m.Type.Assembly.Member(in.Token())
			if !ok || !mem.Is("UnityEngine", "Resources", "Load") {
				continue
			}
			if s, ok := m.Type.Assembly.UserString(ins[i-1].Token()); ok {
				paths[s], last = true, s
			}
		}
	}
	return last, len(paths) == 1
}

// methodsOf are t's methods and its nested types', outermost first.
func methodsOf(t *clr.Type) []*clr.Method {
	var out []*clr.Method
	var add func(t *clr.Type, depth int)
	add = func(t *clr.Type, depth int) {
		if depth > maxDepth {
			return
		}
		out = append(out, t.Methods...)
		for _, n := range t.Nested {
			add(n, depth+1)
		}
	}
	add(t, 0)
	return out
}

// within reports whether t is u or nested in it.
func within(t, u *clr.Type) bool {
	for range maxDepth {
		if t == nil {
			return false
		}
		if t == u {
			return true
		}
		t = t.Outer
	}
	return false
}

// OwnWidget is the widget field that method m alone of its class shows:
// of the fields of m's class that hold an NGUI widget, the one that the
// code m reaches loads, and that the code no other public method of the
// class reaches does. The code m reaches is m's, the methods of its
// class it calls, and the iterators (types nested in the class) it
// makes, in turn. A label's field qualifies only if no code of the class
// sets the label's text, so that what it shows is what its scene saves.
func OwnWidget(d *clr.Domain, m *clr.Method) (*clr.Field, error) {
	t := m.Type
	if t.Outer != nil {
		return nil, fmt.Errorf("%w: the method is of a nested type", ErrFormat)
	}
	mine := widgetsReached(d, t, m)
	for _, o := range t.Methods {
		if o == m || o.Flags&methodAcc != methodPub {
			continue
		}
		for f := range widgetsReached(d, t, o) {
			delete(mine, f)
		}
	}
	if len(mine) != 1 {
		return nil, fmt.Errorf("%w: %d widgets the method alone shows", ErrFormat, len(mine))
	}
	var f *clr.Field
	for f = range mine {
	}
	if isLabel(d, f) && textSet(d, t)[f] {
		return nil, fmt.Errorf("%w: the code sets the label's text", ErrFormat)
	}
	return f, nil
}

// widgetsReached are the widget fields of t that the code m reaches
// loads.
func widgetsReached(d *clr.Domain, t *clr.Type, m *clr.Method) map[*clr.Field]bool {
	fields := map[*clr.Field]bool{}
	seen := map[*clr.Method]bool{m: true}
	queue := []*clr.Method{m}
	for len(queue) > 0 && len(seen) <= maxMethods {
		m := queue[0]
		queue = queue[1:]
		ins, err := m.Instructions()
		if err != nil {
			continue
		}
		visit := func(n *clr.Method) {
			if n != nil && !seen[n] && within(n.Type, t) {
				seen[n] = true
				queue = append(queue, n)
			}
		}
		for _, in := range ins {
			switch in.Op {
			case clr.OpCall, clr.OpCallvirt, clr.OpNewobj, clr.OpLdftn, clr.OpLdfld, clr.OpLdflda:
			default:
				continue
			}
			mem, ok := m.Type.Assembly.Member(in.Token())
			if !ok {
				continue
			}
			switch def := mem.Def.(type) {
			case *clr.Field:
				if def.Type == t && !def.Static() && isWidget(d, def) {
					fields[def] = true
				}
			case *clr.Method:
				visit(def)
				if in.Op == clr.OpNewobj && def.Type != t && within(def.Type, t) {
					for _, n := range def.Type.Methods {
						visit(n)
					}
				}
			}
		}
	}
	return fields
}

// fieldType is the type field f holds, if a class the domain has.
func fieldType(d *clr.Domain, f *clr.Field) (*clr.Type, bool) {
	if f.Sig == nil || f.Sig.Elem != clr.ElemClass {
		return nil, false
	}
	return d.Resolve(f.Sig.Type)
}

func isWidget(d *clr.Domain, f *clr.Field) bool {
	t, ok := fieldType(d, f)
	return ok && d.Derives(t, "", widgetClass)
}

func isLabel(d *clr.Domain, f *clr.Field) bool {
	t, ok := fieldType(d, f)
	return ok && d.Derives(t, "", labelClass)
}

// textSet are the label fields of t whose text code sets: t's code or
// any other class's in the domain, through t's field. Only t's assembly
// and those that refer to it can name t's fields, so only their code is
// read, not the runtime's and the engine's. A label text
// setter is taken to set each label of t's fields loaded since the
// statement before it ended, and the label last loaded in the method
// too, so that what is only read alongside is refused as well rather
// than a set label let through. A statement is taken to end at a store,
// a pop, a return, a throw, a leave, or a call that returns nothing;
// not at a branch, which a conditional expression's statement holds.
func textSet(d *clr.Domain, t *clr.Type) map[*clr.Field]bool {
	set := map[*clr.Field]bool{}
	for _, a := range d.Assemblies() {
		if !refersTo(a, t.Assembly) {
			continue
		}
		for _, u := range a.Types {
			for _, m := range u.Methods {
				textSetIn(d, t, m, set)
			}
		}
	}
	return set
}

// refersTo reports whether a is b or refers to it, its name's case
// aside, as the domain finds assemblies.
func refersTo(a, b *clr.Assembly) bool {
	if a == b {
		return true
	}
	for _, r := range a.Refs {
		if strings.EqualFold(r, b.Name) {
			return true
		}
	}
	return false
}

// textSetIn adds to set the label fields of t whose text method m sets.
func textSetIn(d *clr.Domain, t *clr.Type, m *clr.Method, set map[*clr.Field]bool) {
	ins, err := m.Instructions()
	if err != nil {
		return
	}
	a := m.Type.Assembly
	var last *clr.Field
	var pending []*clr.Field
	for _, in := range ins {
		switch {
		case in.Op == clr.OpLdfld || in.Op == clr.OpLdflda:
			if mem, ok := a.Member(in.Token()); ok {
				if f := fieldOf(d, t, mem); f != nil && isLabel(d, f) {
					last = f
					pending = append(pending, f)
				}
			}
		case in.Op == clr.OpCall || in.Op == clr.OpCallvirt:
			mem, ok := a.Member(in.Token())
			if !ok {
				pending = pending[:0]
				continue
			}
			if mem.Name == textSetter && mem.Owner != nil && mem.Owner.Type != nil && mem.Owner.Type.Is("", labelClass) {
				for _, f := range pending {
					set[f] = true
				}
				if last != nil {
					set[last] = true
				}
				pending = pending[:0]
			} else if mem.Method == nil || mem.Method.Ret == nil || mem.Method.Ret.Elem == clr.ElemVoid {
				pending = pending[:0]
			}
		case ends(in.Op):
			pending = pending[:0]
		}
	}
}

// fieldOf is the field of t that mem names, if it names one.
func fieldOf(d *clr.Domain, t *clr.Type, mem *clr.Member) *clr.Field {
	if f, ok := mem.Def.(*clr.Field); ok {
		if f.Type == t {
			return f
		}
		return nil
	}
	if mem.Field == nil || mem.Owner == nil || mem.Owner.Type == nil {
		return nil
	}
	if u, ok := d.Resolve(mem.Owner.Type); ok && u == t {
		return t.Field(mem.Name)
	}
	return nil
}

// ends reports whether op ends a statement: a store to a local, a
// field, an array's element or through a pointer, a pop, a return, a
// throw or a leave.
func ends(op clr.Op) bool {
	switch {
	case op >= 0x0a && op <= 0x0d, op == clr.OpStlocS, op == 0xfe0e, // stloc
		op == clr.OpStfld, op == clr.OpStsfld, op == 0x81, // stobj
		op >= 0x51 && op <= 0x57, op == 0xdf, // stind
		op >= 0x9b && op <= 0xa2, op == 0xa4, // stelem
		op == clr.OpPop, op == clr.OpRet, op == 0x7a, // throw
		op == clr.OpLeave, op == clr.OpLeaveS:
		return true
	}
	return false
}
