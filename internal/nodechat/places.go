package nodechat

import (
	"slices"
	"strings"

	"github.com/robdevops/storyengine/story"
)

// The places of the story's map: which of them a play has opened.

// heldPlace is the O of a place opened on the map, its W the place. One
// with no W says that the play has kept them from its start.
const heldPlace = "l"

// places are the calls that open a place, their text.
var places = map[string]bool{"AddAndShowMapUpdateOverlay": true, "OnlyAddMapUpdate": true, "AddMapSpot": true}

// opens are the places node n opens as it runs.
func (ep *Episode) opens(n *Node) []string {
	var out []string
	add := func(calls []Call) {
		for _, c := range calls {
			if places[c.Method] && c.Text != "" {
				out = append(out, c.Text)
			}
		}
	}
	if n.Kind == Callback {
		add(ep.Contacts[n.Flag].Start)
	}
	for i := range n.Events {
		if n.Events[i].Kind == EventGeneric {
			add(ep.Events[n.Events[i].Arg])
		}
	}
	return out
}

// place keeps that calls open places on the map, once the turn's lines
// so far are posted.
func (m *machine) place(calls []Call) {
	for _, c := range calls {
		if places[c.Method] {
			m.hold(held{O: heldPlace, W: c.Text}, len(m.r.Lines))
		}
	}
}

// keepsPlaces has s keep the places opened on the map: one of before
// they were kept is taken to have passed all that opens one, but for
// what is still ahead in its chapter.
func (e *Engine) keepsPlaces(s *state) {
	if e.g.Map == nil || slices.Contains(s.H, held{O: heldPlace}) {
		return
	}
	was := []held{{O: heldPlace}}
	have := func(h held) bool {
		return slices.Contains(was, h) || slices.ContainsFunc(s.H, func(x held) bool { return x.O == h.O && x.W == h.W })
	}
	add := func(ep *Episode, n *Node) (out []held) {
		for _, w := range ep.opens(n) {
			if h := (held{O: heldPlace, W: w}); !have(h) {
				out = append(out, h)
			}
		}
		return out
	}
	for i := range e.eps[:s.E] {
		ep := e.eps[i].Episode
		for j := range ep.Nodes {
			was = append(was, add(ep, &ep.Nodes[j])...)
		}
	}
	s.H = append(slices.Clone(was), s.H...)
	s.K += len(was)
	if !s.S {
		return
	}
	ep := e.eps[s.E].Episode
	ahead := ep.ahead(s)
	for j := range ep.Nodes {
		if !ahead[j] {
			s.H = append(s.H, add(ep, &ep.Nodes[j])...)
		}
	}
}

// ahead are the nodes of its chapter that play s can still reach.
func (ep *Episode) ahead(s *state) map[int]bool {
	out := map[int]bool{}
	var todo []int
	add := func(i int) {
		if i >= 0 && i < len(ep.Nodes) && !out[i] {
			out[i] = true
			todo = append(todo, i)
		}
	}
	for _, p := range s.P {
		for _, x := range p.Q {
			add(x.N)
		}
		if p.A != nil {
			add(p.A.N)
		}
		add(p.W - 1)
	}
	ports := map[string][]int{}
	for i, n := range ep.Nodes {
		if n.Kind == Port {
			ports[n.Flag] = append(ports[n.Flag], i)
		}
	}
	for len(todo) > 0 {
		n := &ep.Nodes[todo[0]]
		todo = todo[1:]
		for _, l := range n.Links {
			add(l.To)
		}
		for _, i := range n.Group {
			add(i)
		}
		if n.Kind == Port {
			for _, i := range ports[n.Flag] {
				add(i)
			}
		}
	}
	return out
}

// Opened is a place opened on the map: what the story calls it, and what
// the map says and shows of it.
type Opened struct {
	Ref, Name, Text string
	Pictures        []string
	head            string // Caption's heading
}

// Places are the places of the map opened by state b, of whose last turn
// left lines are still to be posted, in the order they were opened.
func (e *Engine) Places(b []byte, left int) []Opened {
	s, err := decode(b)
	if err != nil || s.E >= len(e.eps) || e.g.Map == nil {
		return nil
	}
	if s.V == e.digest && !e.fits(s) {
		return nil
	}
	if s.V != e.digest {
		s.S = false // where it is in its chapter isn't known here
	}
	e.keepsPlaces(s)
	var refs []string
	for _, h := range s.H {
		if h.O == heldPlace && h.W != "" && (h.B == 0 || left < h.B) {
			refs = append(refs, h.W)
		}
	}
	return e.opened(refs, s)
}

// AllPlaces are the places of the map, in the order of its own list.
func (e *Engine) AllPlaces() []Opened {
	if e.g.Map == nil {
		return nil
	}
	var refs []string
	for _, p := range e.g.Map.Places {
		refs = append(refs, p.Ref)
	}
	return e.opened(refs, &state{})
}

func (e *Engine) opened(refs []string, s *state) []Opened {
	m := &machine{e: e, ep: &e.eps[s.E], s: s}
	var out []Opened
	for _, ref := range refs {
		i := slices.IndexFunc(e.g.Map.Places, func(p Place) bool { return p.Ref == ref })
		if i < 0 {
			continue
		}
		p := &e.g.Map.Places[i]
		o := Opened{Ref: p.Ref, Name: m.text(p.Name), Text: m.text(p.Text), head: locationHead(e.o.Lang)}
		for _, x := range p.Pics {
			if s := e.picture(x); s != "" {
				o.Pictures = append(o.Pictures, s)
			}
		}
		out = append(out, o)
	}
	return out
}

// Map is the story's map, nil if it has none.
func (e *Engine) Map() *Map { return e.g.Map }

// Look is place o posted: its name, what the map says of it, and its
// pictures, one gallery.
func (o Opened) Look() story.Result {
	text := "**" + o.Name + "**"
	if o.Text != "" {
		text += "\n" + o.Text
	}
	r := story.Result{Lines: []string{text}, System: map[int]bool{0: true}, Pictures: map[int]string{}, Waits: [][]story.Span{{{}}}}
	for i, p := range o.Pictures {
		if i > 0 {
			r.Lines, r.Waits = append(r.Lines, ""), append(r.Waits, []story.Span{{}})
		}
		r.Pictures[i] = p
	}
	return r
}

// Caption is place o as told under one of its pictures, or the map: its
// name after a heading, and what the map says of it.
func (o Opened) Caption() string {
	text := o.head + " " + unmarked.Replace(o.Name)
	if o.Text != "" {
		text += "\n" + o.Text
	}
	return text
}

// unmarked puts look-alikes for the characters a chat's Markdown could
// read as marks in a name, as it has no escape for them.
var unmarked = strings.NewReplacer("*", "∗", "_", "ˍ", "~", "∼", "`", "ˋ", "|", "∣", "[", "［", "]", "］")
