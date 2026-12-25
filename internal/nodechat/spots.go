package nodechat

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/robdevops/storyengine/internal/unity"
)

// Where the things to look at are on a side scene's pictures, their
// numbers there, and what they are called.

// Spot is where a thing to look at is: the word its node has for it, the
// media that is its picture, how many quarter turns to the left the scene
// turns that, and how far from the left and the top of the turned picture
// the thing is, as parts of its size.
type Spot struct {
	Word  string
	Media int
	Turn  int
	X, Y  float64
}

// Marks are the numbers to draw on a picture, from 1 for the first of At,
// once it is turned Turn quarter turns to the left. At is how far from the
// left and the top of the turned picture each is, as parts of its size.
type Marks struct {
	Turn int
	At   [][2]float64
}

const (
	classShape = "AspectRatioFitter" // what keeps a picture's shape
	spotSlack  = 0.5                 // the most length, in scene units, beside a part of the picture
	turnSlack  = 0.01                // the most radians off a quarter turn
)

// spots are where the things to look at in callback n's state are on the
// pictures it shows, as far as the scene says.
func (s *side) spots(n *Node) []Spot {
	for _, o := range s.all {
		v := s.value(o)
		hooks := field(v, "possibleCallbackHooks").Items
		if len(hooks) == 0 || str(v, "contactTriggerContent") != n.Arg {
			continue
		}
		var out []Spot
		for _, h := range hooks {
			if p, ok := s.spot(field(h, "uiTargetPosRef").PPtr, n.Shows); ok {
				p.Word = str(h, "reference")
				out = append(out, p)
			}
		}
		return out
	}
	return nil
}

// along is a place on one axis of a picture's frame, whose size isn't
// known: a part of that and a length more.
type along struct{ part, more float64 }

// spot is where the transform p points at is on the one of shows that its
// scene has it on.
func (s *side) spot(p unity.PPtr, shows []int) (Spot, bool) {
	o, _ := s.f.Find(p.PathID)
	t, err := s.f.Transform(o)
	if err != nil || p.FileID != 0 {
		return Spot{}, false
	}
	var way []*unity.UIRect // from the spot up to the picture's frame
	for range maxDeep {
		x, _ := s.f.Find(t.GameObject.PathID)
		if ratio, ok := s.shape(x); ok {
			return s.inFrame(x, ratio, way, shows)
		}
		if turn, ok := quarter(t.Rect); !ok || turn != 0 {
			break
		}
		way = append(way, t.Rect)
		up, _ := s.f.Find(t.Father.PathID)
		if t, err = s.f.Transform(up); err != nil {
			break
		}
	}
	return Spot{}, false
}

// shape is whether game object x keeps its shape, and the width of that
// for its height.
func (s *side) shape(x unity.Object) (ratio float64, ok bool) {
	for _, o := range s.on[key{s.f, x.PathID}] {
		if o.mb.Enabled && o.s.Class == classShape {
			return num(s.value(o), "m_AspectRatio"), true
		}
	}
	return 0, false
}

// inFrame gives the last rectangle on the way down from frame x its place
// on the picture seen there. The frame's width is ratio times its height.
func (s *side) inFrame(x unity.Object, ratio float64, way []*unity.UIRect, shows []int) (Spot, bool) {
	var at [2]float64
	for axis := range at {
		start, size := along{}, along{part: 1}
		for _, r := range slices.Backward(way) {
			start, size = inside(r, axis, start, size)
		}
		mid := along{start.part + size.part/2, start.more + size.more/2}
		if math.Abs(mid.more) > spotSlack {
			return Spot{}, false
		}
		at[axis] = mid.part
	}
	i, _ := s.image(x)
	out := Spot{Media: i, X: at[0], Y: 1 - at[1]}
	under, rects := s.below(x)
	for k, y := range under {
		r := rects[k]
		if !covers(r) {
			continue
		}
		over, _ := s.image(y)
		if over < 0 {
			continue
		}
		turn, ok := quarter(r)
		w, h := float64(r.AnchorMax[0]-r.AnchorMin[0]), float64(r.AnchorMax[1]-r.AnchorMin[1])
		if !ok || r.Position != [2]float32{} || r.Size != [2]float32{} || w <= 0 || h <= 0 || turn != 0 && ratio <= 0 {
			return Spot{}, false
		}
		// How far the spot is from the point the picture turns about, and
		// from there to its middle, in frame heights where it is turned.
		if turn == 0 {
			ratio = 1
		}
		w *= ratio
		px, py := float64(r.Pivot[0]), float64(r.Pivot[1])
		dx := (at[0]-float64(r.AnchorMin[0]))*ratio - w*px
		dy := at[1] - float64(r.AnchorMin[1]) - h*py
		mx, my := (0.5-px)*w, (0.5-py)*h
		for range turn {
			mx, my, w, h = -my, mx, h, w
		}
		out = Spot{Media: over, Turn: turn, X: 0.5 + (dx-mx)/w, Y: 0.5 - (dy-my)/h}
	}
	on := func(v float64) bool { return v >= 0 && v <= 1 }
	return out, slices.Contains(shows, out.Media) && on(out.X) && on(out.Y)
}

// inside gives rectangle r's start and size on an axis, from those of its
// parent.
func inside(r *unity.UIRect, axis int, start, size along) (along, along) {
	lo, hi := float64(r.AnchorMin[axis]), float64(r.AnchorMax[axis])
	pivot := float64(r.Pivot[axis])
	long := along{size.part * (hi - lo), size.more*(hi-lo) + float64(r.Size[axis])}
	at := lo + (hi-lo)*pivot
	return along{
		start.part + size.part*at - pivot*long.part,
		start.more + size.more*at + float64(r.Position[axis]) - pivot*long.more,
	}, long
}

// quarter is how many quarter turns to the left r is turned, if it is
// neither turned otherwise nor scaled.
func quarter(r *unity.UIRect) (int, bool) {
	if r == nil || slices.ContainsFunc(r.Scale[:], func(v float32) bool { return v != 1 }) {
		return 0, false
	}
	q := r.Rotation
	turns := 2 * math.Atan2(float64(q[2]), float64(q[3])) / (math.Pi / 2)
	near := math.Round(turns)
	flat := math.Abs(float64(q[0])) < turnSlack && math.Abs(float64(q[1])) < turnSlack
	return (int(near)%4 + 4) % 4, flat && math.Abs(turns-near)*math.Pi/2 < turnSlack
}

// covers is whether r reaches past both edges of what it is in, on either
// axis: a picture so laid over another is the one that is seen.
func covers(r *unity.UIRect) bool {
	past := func(axis int) bool { return r.AnchorMin[axis] < 0 && r.AnchorMax[axis] > 1 }
	return r != nil && (past(0) || past(1))
}

// number numbers the things to look at. Callbacks that share a picture share
// its numbers, so that they hold for a picture that isn't posted again; a
// callback with a thing whose place isn't known has its links' own.
func (e *Engine) number() {
	e.marks, e.spots = map[*Media]*Marks{}, map[*Node][]int{}
	if e.o.Marked == nil {
		return
	}
	known := map[*Media][]Spot{}
	for i := range e.eps {
		ep := &e.eps[i]
		for j := range ep.Nodes {
			n := &ep.Nodes[j]
			if n.Kind != Callback || len(n.Spots) == 0 || ep.puzzle(n).kind != asksHub {
				continue
			}
			var at []Spot
			for _, t := range n.normal() {
				k := slices.IndexFunc(n.Spots, func(s Spot) bool { return s.Word == ep.Nodes[t].Arg })
				if k < 0 || len(at) > 0 && (n.Spots[k].Media != at[0].Media || n.Spots[k].Turn != at[0].Turn) {
					at = nil
					break
				}
				at = append(at, n.Spots[k])
			}
			if len(at) == 0 {
				continue
			}
			x := &e.g.Media[at[0].Media]
			if x.Kind != MediaPicture || len(known[x]) > 0 && known[x][0].Turn != at[0].Turn {
				continue
			}
			for _, s := range at {
				k := slices.Index(known[x], s)
				if k < 0 {
					k = len(known[x])
					known[x] = append(known[x], s)
				}
				e.spots[n] = append(e.spots[n], k+1)
			}
		}
	}
	for x, l := range known {
		z := &Marks{Turn: l[0].Turn}
		for _, s := range l {
			z.At = append(z.At, [2]float64{s.X, s.Y})
		}
		e.marks[x] = z
	}
}

// shot names media x's picture, with the numbers of the things to look at
// on it.
func (e *Engine) shot(x *Media) string {
	p := e.fileOf(x).Pic
	if z := e.marks[x]; z != nil && x.Kind == MediaPicture && !p.None() {
		return e.o.Marked(p, *z)
	}
	return e.picture(p)
}

// spot is the choice to look at thing t from callback i: its number, and
// its name if there is one.
func (m *machine) spot(i, t int) string {
	n := &m.ep.Nodes[i]
	k := slices.Index(n.normal(), t)
	num := strconv.Itoa(k + 1)
	if l := m.e.spots[n]; k >= 0 && k < len(l) {
		num = strconv.Itoa(l[k])
	}
	if name := m.spotName(m.ep.Nodes[t].Arg); name != "" {
		return num + ". " + name
	}
	return lookText + num
}

// spotName is what a thing to look at is called that the graph calls word:
// a character of that name as the story calls them now, else what
// spotWords has for it; "" for neither.
func (m *machine) spotName(word string) string {
	if word == "" {
		return ""
	}
	for i, p := range m.e.g.People {
		if strings.EqualFold(p.Ref, word) {
			return m.name(i)
		}
	}
	l, at := spotWords[strings.ToLower(word)], slices.Index(spotLangs, m.e.o.Lang)
	if at < 0 || at >= len(l) {
		return ""
	}
	return l[at]
}
