package nodechat

import (
	"cmp"
	"math"
	"slices"
	"strconv"

	"github.com/robdevops/storyengine/internal/unity"
)

// Where the things to look at are on a side scene's pictures.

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

// Label is what a thing on a picture is called, and how far from the left
// and the top of the turned picture it is, as parts of its size.
type Label struct {
	Text string
	X, Y float64
}

// spotted is a thing to look at on a picture, and its place among those of
// its callback, from 1, which it goes by if it has no name.
type spotted struct {
	Spot
	n int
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

// place finds the things to look at on each picture: those of every callback
// that shows it, as it is posted once. One that a callback shows with a thing
// whose place isn't known, or which goes by two numbers, has none.
func (e *Engine) place() {
	e.on = map[*Media][]spotted{}
	unsure := map[*Media]bool{}
	for i := range e.eps {
		ep := &e.eps[i]
		for j := range ep.Nodes {
			n := &ep.Nodes[j]
			if n.Kind != Callback || ep.puzzle(n).kind != asksHub {
				continue
			}
			for q, t := range n.normal() {
				k := slices.IndexFunc(n.Spots, func(s Spot) bool { return s.Word == ep.Nodes[t].Arg })
				if k < 0 {
					for _, x := range n.Shows {
						unsure[&e.g.Media[x]] = true
					}
					continue
				}
				s := n.Spots[k]
				x := &e.g.Media[s.Media]
				at := slices.IndexFunc(e.on[x], func(o spotted) bool { return o.Spot == s })
				if at < 0 {
					e.on[x] = append(e.on[x], spotted{s, q + 1})
				}
				if s.Turn != e.fileOf(x).Pic.Turn || at >= 0 && e.on[x][at].n != q+1 && (&machine{e: e, s: &state{}}).spotName(s.Word) == "" {
					unsure[x] = true
				}
			}
		}
	}
	for x := range unsure {
		delete(e.on, x)
	}
}

// shot names media x's picture, with what the things to look at on it are
// called now, as their choices have it.
func (m *machine) shot(x *Media) string {
	p, on := m.e.fileOf(x).Pic, m.e.on[x]
	if len(on) == 0 || x.Kind != MediaPicture || p.None() || m.e.o.Labelled == nil {
		return m.e.picture(p)
	}
	var l []Label
	for _, s := range on {
		l = append(l, Label{cmp.Or(m.spotName(s.Word), strconv.Itoa(s.n)), s.X, s.Y})
	}
	return m.e.o.Labelled(p, l)
}
