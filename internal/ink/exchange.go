package ink

// Exchange is which of the knots called names can be taken from from, in
// place of p's own of those names, all of them at once: two programs of
// one story, in two languages. A knot can't be if afterwards something
// that is referred to by its path would not be there, or not be the same
// container, counted as it was: what the knot from from refers to outside
// it, or what the rest of p refers to inside it. Nor can it if a variable
// it names is a global in only one of the two, or one of another kind, or
// if it leaves out setting a global p's sets. A knot that can be only
// with another is taken only if the other is. The work is in line with
// the size of the two.
func (p *Program) Exchange(from *Program, names []string) map[string]bool {
	ok := map[string]bool{}
	if p.Version != from.Version || p.runtime().refuse != nil || from.runtime().refuse != nil {
		return ok
	}
	for _, n := range names {
		if n != "" && p.Knot(n) != nil && from.Knot(n) != nil {
			ok[n] = true
		}
	}
	var out []string              // knots refused, whose dependants are still to be
	deps := map[string][]string{} // by knot, those that can be taken only if it is
	refuse := func(n string) {
		if ok[n] {
			delete(ok, n)
			out = append(out, n)
		}
	}
	// needs says knot n can be taken only if m is.
	needs := func(n, m string) {
		if ok[m] {
			deps[m] = append(deps[m], n)
		} else {
			refuse(n)
		}
	}
	ours, theirs := p.declKinds(), from.declKinds()
	for _, n := range names {
		if !ok[n] {
			continue
		}
		sets := map[string]bool{}
		from.Knot(n).Walk(func(o *Object) bool {
			if name := o.variable(); name != "" && ours[name] != theirs[name] {
				refuse(n)
			}
			if o.Kind == KAssign {
				sets[o.Text] = true
			}
			switch comps, where := o.refersTo(from.Root, n); where {
			case refLost, refOdd:
				refuse(n)
			case refOut:
				is, err := ContentAtPath(from.Root, comps)
				if err != nil || len(comps) == 0 {
					refuse(n)
				} else if !stands(o, is, p.Root, comps) {
					needs(n, comps[0].Name)
				}
			}
			return true
		})
		p.Knot(n).Walk(func(o *Object) bool {
			if o.Kind == KAssign && ours[o.Text] != 0 && !sets[o.Text] {
				refuse(n)
			}
			return true
		})
	}
	odd := false
	rest := func(top *Object, owner string) {
		top.Walk(func(o *Object) bool {
			if owner == "" && o.Parent == p.Root && o.Index < 0 {
				return false // a knot, walked by itself
			}
			switch comps, where := o.refersTo(p.Root, owner); {
			case where == refOdd:
				odd = true
			case where == refOut && len(comps) > 0 && ok[comps[0].Name]:
				if is, err := ContentAtPath(p.Root, comps); err == nil && !stands(o, is, from.Root, comps) {
					needs(comps[0].Name, owner)
				}
			}
			return !odd
		})
	}
	rest(p.Root, "")
	for _, k := range p.Root.NamedOnly {
		rest(k, k.Name)
	}
	if odd {
		return map[string]bool{}
	}
	for len(out) > 0 {
		n := out[len(out)-1]
		out = out[:len(out)-1]
		for _, d := range deps[n] {
			refuse(d)
		}
		delete(deps, n)
	}
	return ok
}

// declKinds is the kind of each declared global, plus one, so that 0 is
// no global's.
func (p *Program) declKinds() map[string]int {
	out := make(map[string]int, len(p.decls))
	for _, d := range p.decls {
		out[d.Name] = int(d.Kind) + 1
	}
	return out
}

// variable names the variable that o reads, assigns or points to; "" if
// none.
func (o *Object) variable() string {
	if o.Kind == KVarRef || o.Kind == KVarPointer || o.Kind == KAssign || o.Kind == KDivert && o.Var {
		return o.Text
	}
	return ""
}

// Where a reference leads.
const (
	refNone = iota // nowhere by a path, or to a place in its own knot
	refOut         // out of its knot
	refLost        // to a place that isn't in its own knot, or by no path at all
	refOdd         // by a path no compiler writes, so not followed
)

// refersTo says where the path o holds leads, o being in the knot called
// owner, or in root outside every knot for "", and, if out of there, by
// what steps from root.
func (o *Object) refersTo(root *Object, owner string) ([]Component, int) {
	switch {
	case o.Kind == KDivert && !o.Var, o.Kind == KChoice, o.Kind == KCountRef, o.Kind == KDivertTarget:
	default:
		return nil, refNone
	}
	path, err := ParsePath(o.Target)
	if err != nil {
		return nil, refLost
	}
	comps, start := path.Components, root
	if path.Relative && o.Kind != KDivertTarget { // a divert target value's is from the root
		start = o
		for len(comps) > 0 && comps[0].IsParent() && start.Parent != nil {
			start, comps = start.Parent, comps[1:]
		}
		if start == o {
			return nil, refLost
		}
	}
	for _, c := range comps {
		if c.IsParent() {
			return nil, refOdd
		}
	}
	if start == root && (owner == "" || len(comps) == 0 || comps[0].Name != owner) {
		return comps, refOut
	}
	if _, err := ContentAtPath(start, comps); err != nil {
		return nil, refLost
	}
	return nil, refNone
}

// stands reports whether o's reference to is, by comps from the root of
// its own program, leads to the same named container from root, another's,
// and one counted as is is, if o is there to read its counts.
func stands(o, is, root *Object, comps []Component) bool {
	to, err := ContentAtPath(root, comps)
	if err != nil || is.Kind != KContainer || to.Kind != KContainer || is.Name == "" || is.Name != to.Name {
		return false
	}
	if o.Kind != KCountRef && o.Kind != KDivertTarget {
		return true
	}
	counts := is.Flags & (CountVisits | CountTurns)
	return to.Flags&counts == counts && (counts == 0 || (is.Flags^to.Flags)&CountStartOnly == 0)
}
