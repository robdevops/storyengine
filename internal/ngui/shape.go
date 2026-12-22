package ngui

import (
	"fmt"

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
	if isLabel(d, f) && textSet(t)[f] {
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

// textSet are the label fields of t whose text t's code, or its nested
// types', sets: each label text setter is taken to set the label last
// loaded from a field of t before it.
func textSet(t *clr.Type) map[*clr.Field]bool {
	set := map[*clr.Field]bool{}
	for _, m := range methodsOf(t) {
		ins, err := m.Instructions()
		if err != nil {
			continue
		}
		var last *clr.Field
		for _, in := range ins {
			switch in.Op {
			case clr.OpLdfld, clr.OpLdflda:
				if mem, ok := m.Type.Assembly.Member(in.Token()); ok {
					if f, ok := mem.Def.(*clr.Field); ok && f.Type == t {
						last = f
					}
				}
			case clr.OpCall, clr.OpCallvirt:
				if mem, ok := m.Type.Assembly.Member(in.Token()); ok && last != nil &&
					mem.Name == textSetter && mem.Owner != nil && mem.Owner.Type != nil && mem.Owner.Type.Is("", labelClass) {
					set[last] = true
				}
			}
		}
	}
	return set
}
