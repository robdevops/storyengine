package ink

import (
	"crypto/sha256"
	"encoding/hex"
	"iter"
	"slices"
)

// A choice's branch that its compiler named (".^.c-0") is outside its
// container's content, so play that reaches its end goes nowhere: the
// runtime runs out of content. In a story written once per language, one
// language's file can lack the link its other languages' have there.

// branch is the container choice point ch leads to, nil if it is not one
// that stands outside its parent's content.
func branch(ch *Object) *Object {
	c, err := ResolvePath(ch, ch.Target)
	if err != nil || c.Kind != KContainer || c.Index >= 0 {
		return nil
	}
	return c
}

// last is the last object of c's content, nil if it has none.
func last(c *Object) *Object {
	if c == nil || len(c.Content) == 0 {
		return nil
	}
	return c.Content[len(c.Content)-1]
}

// deadEnd reports whether branch c ends in text, a new line or nothing,
// so that play stops there with nowhere to go.
func deadEnd(c *Object) bool {
	if c == nil {
		return false
	}
	o := last(c)
	return o == nil || o.Kind == KText || o.Kind == KNewline
}

// onward is the target of the unconditional divert branch c ends in, if
// its path is absolute and has only names; "" for any other branch.
func onward(c *Object) string {
	o := last(c)
	if o == nil || o.Kind != KDivert || o.Var || o.Cond || o.Call != CallNone {
		return ""
	}
	path, err := ParsePath(o.Target)
	if err != nil || path.Relative || len(path.Components) == 0 {
		return ""
	}
	for _, s := range path.Components {
		if s.Name == "" {
			return ""
		}
	}
	return o.Target
}

// choicesByKnot is p's choice points in file order, by the name of the
// knot they are in, "" for those in none.
func (p *Program) choicesByKnot() map[string][]*Object {
	out := map[string][]*Object{}
	p.Root.Walk(func(o *Object) bool {
		if o.Kind == KChoice {
			knot := ""
			if k := o.Knot(); k != nil {
				knot = k.Name
			}
			out[knot] = append(out[knot], o)
		}
		return true
	})
	return out
}

// Mend gives each of p's choices that leads to a dead end the link that
// the same choice has in others, the same file in the story's other
// languages, and says how many it gave one and how many dead ends are
// left. A choice's counterpart is the one at its place in the knot of
// the same name, and is taken only if the two knots have the same number
// of choices, of the same flags, and all that go on in both go on to the
// same places. The link must be to a place p has, and every counterpart
// that goes on must agree on it. A mended Program has another Digest.
//
// others is ranged over only if p has a dead end, and nothing of it is
// kept. Mend is to be called on a Program fresh from Load, before New.
func (p *Program) Mend(others iter.Seq[*Program]) (mended, left int) {
	ours := p.choicesByKnot()
	links := map[*Object]string{} // by branch: its link, "" for none yet or no agreed one
	var dead []*Object            // the keys of links, in file order
	var knots []string            // with a dead end
	p.Root.Walk(func(o *Object) bool {
		if o.Kind != KChoice {
			return true
		}
		if c := branch(o); deadEnd(c) && !slices.Contains(dead, c) {
			dead = append(dead, c)
			links[c] = ""
			knot := ""
			if k := o.Knot(); k != nil {
				knot = k.Name
			}
			if !slices.Contains(knots, knot) {
				knots = append(knots, knot)
			}
		}
		return true
	})
	if len(dead) == 0 {
		return 0, 0
	}
	odd := map[*Object]bool{} // branches whose counterparts disagree
	for other := range others {
		theirs := other.choicesByKnot()
		for _, knot := range knots {
			a, b := ours[knot], theirs[knot]
			if !alike(a, b) {
				continue
			}
			for i, ch := range a {
				c := branch(ch)
				if !deadEnd(c) {
					continue
				}
				switch to := onward(branch(b[i])); {
				case to == "":
				case links[c] == "":
					links[c] = to
				case links[c] != to:
					odd[c] = true
				}
			}
		}
	}
	sum := p.digest
	for _, c := range dead {
		to := links[c]
		if to == "" || odd[c] {
			continue
		}
		if at, err := p.At(to); err != nil || at.Kind != KContainer {
			continue
		}
		c.Content = append(c.Content, &Object{Kind: KDivert, Target: to, body: noBody})
		sum += "\n" + c.Path() + " " + to
		mended++
	}
	if mended > 0 {
		var n int32
		link(p.Root, nil, -1, &n)
		p.count = int(n)
		h := sha256.Sum256([]byte(sum))
		p.digest = hex.EncodeToString(h[:])
	}
	return mended, len(dead) - mended
}

// alike reports whether a and b, the choices of one knot in two
// languages, are each other's: as many, of the same flags, those that go
// on in both going on to the same places.
func alike(a, b []*Object) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Flags != b[i].Flags {
			return false
		}
		x, y := onward(branch(a[i])), onward(branch(b[i]))
		if x != "" && y != "" && x != y {
			return false
		}
	}
	return true
}
