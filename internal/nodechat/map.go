package nodechat

import (
	"cmp"
	"math"
	"slices"

	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/layout"
)

// The story's map: a scene of the game's own, with what stands in its
// world on canvases laid out as Unity lays them out, seen by its camera
// from above, and a mark for each place opened.

// The classes the map is found by: what names its scene, in the main
// scene, and what holds it there.
const (
	classMapState = "MapState"
	classMap      = "MapManager"
)

// Place is a place of the map: its name and what is said of it, terms,
// and its pictures.
type Place struct {
	Ref, Name, Text string
	Pics            []Pic
	at              [2]float64
}

// Map is the map: the places the story opens, and how to draw it. Its
// units are those of its world, across to the right and up.
type Map struct {
	Places []Place
	Back   [4]float64 // the colour where nothing is
	parts  []part     // what the canvases have, each after what it is on
	mark   []part     // what a mark has, the first the mark itself
	home   int        // the part the marks are put on, after all it has
	marked []change   // a mark of a place looked at
	events map[string][]change
	low    float64 // how near the camera comes, and how far it goes
	high   float64
	near   float64 // how large a mark is then
	far    float64
	view   float64 // how much is seen for each unit of the camera's height
}

// part is a game object of a canvas.
type part struct {
	up    int // -1 for a canvas
	off   bool
	rect  unity.UIRect
	sheet *Sheet
}

// change is a part turned on or off, or, if faded, made so opaque.
type change struct {
	part  int
	on    bool
	faded bool
	alpha float64
}

// Sheet is what a part draws: a picture, a mesh of triangles in the
// pixels of a rectangle, or, with neither, its colour alone.
type Sheet struct {
	Pic   Pic
	Mesh  []unity.MeshPoint
	Color [4]float64
	// Size is the picture's, or the mesh's rectangle's, and Border, left,
	// bottom, right and top, what of it stretching keeps, where the part
	// is sliced; each of its pixels is Unit units then.
	Size   [2]float64
	Border [4]float64
	Unit   float64
	Keep   bool // whether it keeps its shape
	Repeat bool // whether it is tiled, not stretched
}

// Drawn is a sheet in its place: At gives the point (u, v) of its
// rectangle, W by H, from the lower left, as (At[0]u + At[1]v + At[2],
// At[3]u + At[4]v + At[5]) of the map's world.
type Drawn struct {
	*Sheet
	Color [4]float64
	W, H  float64
	At    [6]float64
}

// maxParts bounds what a map's canvases have.
const maxParts = 5000

// places reads the map, whose scene the main scene, f, names, if the
// story opens places on it. Without all it needs there is no map.
func (r *reader) places(f *unity.SFile, files map[string]string) {
	want := map[string]bool{}
	for i := range r.g.Episodes {
		ep := &r.g.Episodes[i]
		for j := range ep.Nodes {
			for _, w := range ep.opens(&ep.Nodes[j]) {
				want[w] = true
			}
		}
	}
	if len(want) == 0 {
		return
	}
	first := func(f *unity.SFile, class string) (*object, layout.Value) {
		for o := range r.objects(f) {
			if o.s.Class == class {
				if v, err := r.decode(o); err == nil {
					return o, v
				}
			}
		}
		return nil, layout.Value{}
	}
	_, v := first(f, classMapState)
	name, ok := files[str(v, "mapSceneToLoad")]
	if !ok {
		return
	}
	g, err := r.b.File(name)
	if err != nil {
		return
	}
	o, v := first(g, classMap)
	list := r.at(g, field(v, "mapSpots").PPtr)
	if o == nil || list == nil {
		return
	}
	m := &Map{home: -1, events: map[string][]change{}}
	lv, _ := r.decode(list)
	for _, it := range field(lv, "dataList").Items {
		x := r.at(list.key.f, it.PPtr)
		if x == nil {
			continue
		}
		p, err := r.decode(x)
		ref := str(p, "reference")
		if err != nil || !want[ref] || slices.ContainsFunc(m.Places, func(q Place) bool { return q.Ref == ref }) {
			continue
		}
		at := field(p, "spotPos")
		q := Place{Ref: ref, Name: str(p, "spotName"), Text: str(p, "detailTextContent"), at: [2]float64{num(at, "x"), num(at, "y")}}
		for _, y := range field(p, "mapPictures").Items {
			if y := pic(x.key.f, field(y, "sprite").PPtr); !y.None() {
				q.Pics = append(q.Pics, y)
			}
		}
		m.Places = append(m.Places, q)
	}
	if len(m.Places) == 0 {
		return
	}
	if !r.world(m, g, o, v) {
		r.note("maps that can't be read")
		return
	}
	r.g.Map = m
}

// world reads how the map of the scene f, whose holder is o, v, is
// drawn, and reports whether all it needs is there.
func (r *reader) world(m *Map, f *unity.SFile, o *object, v layout.Value) bool {
	x, ok := f.Find(field(v, "mapCamera").PPtr.PathID)
	if !ok {
		return false
	}
	cam, err := f.Camera(x)
	if err != nil {
		return false
	}
	for i, c := range cam.Back {
		m.Back[i] = float64(c)
	}
	m.view = 2 * math.Tan(float64(cam.View)*math.Pi/360)
	if mv := r.at(f, field(v, "movement").PPtr); mv != nil {
		z, _ := r.decode(mv)
		m.low, m.high = num(field(z, "zoomRange"), "min"), num(field(z, "zoomRange"), "max")
	}
	m.near, m.far = num(field(v, "spotScaleRange"), "min"), num(field(v, "spotScaleRange"), "max")
	if !(m.view > 0) || !(m.high > m.low) || !(m.far > 0) {
		return false
	}
	w := &world{side: r.side(f), at: map[int64]int{}, parts: &m.parts}
	var all []unity.Canvas
	for _, x := range f.Objects() {
		if x.ClassID != unity.ClassCanvas {
			continue
		}
		if c, err := f.Canvas(x); err == nil && c.Enabled && c.Mode == unity.CanvasWorld && w.top(c) {
			all = append(all, c)
		}
	}
	slices.SortStableFunc(all, func(a, b unity.Canvas) int { return cmp.Compare(a.Order, b.Order) })
	for _, c := range all {
		w.add(c.GameObject.PathID, -1, 0)
	}
	for _, c := range w.changes(o, field(v, "onRegularUIEnable"), 0) {
		m.parts[c.part].set(c)
	}
	for _, e := range field(v, "additionalReferenceEvents").Items {
		ref := str(e, "reference")
		m.events[ref] = append(m.events[ref], w.changes(o, field(e, "genericEvents", "secondUseableEvent"), 0)...)
	}
	// The mark: one stands in the scene to be copied, beside where its
	// copies go.
	pre := r.at(f, field(v, "spotButtonPool", "prefab").PPtr)
	if pre == nil || pre.key.f != f {
		return false
	}
	at, ok := w.at[pre.mb.GameObject.PathID]
	if !ok {
		return false
	}
	m.home = m.parts[at].up
	c := &world{side: w.side, at: map[int64]int{}, parts: &m.mark}
	c.add(pre.mb.GameObject.PathID, -1, 0)
	if m.home < 0 || len(m.mark) == 0 || m.mark[0].rect.Scale == [3]float32{} {
		return false
	}
	m.mark[0].off = false
	if is := r.at(f, field(c.value(pre), "isNewEvents").PPtr); is != nil {
		for _, x := range c.changes(is, field(c.value(is), "onDisable"), 0) {
			m.mark[x.part].set(x)
		}
	}
	return true
}

func (p *part) set(c change) {
	if !c.faded {
		p.off = !c.on
	} else if p.sheet != nil {
		p.sheet.Color[3] = c.alpha
	}
}

// world gathers the parts of canvases of a scene, by their game objects.
type world struct {
	*side
	at    map[int64]int
	parts *[]part
}

// top reports whether canvas c is on no other.
func (w *world) top(c unity.Canvas) bool {
	o, ok := w.f.Find(c.GameObject.PathID)
	if !ok {
		return false
	}
	g, err := w.f.GameObject(o)
	if err != nil || !g.Active {
		return false
	}
	t, _ := w.transform(g)
	for range maxDeep {
		if t.Father.Null() {
			return true
		}
		o, _ := w.f.Find(t.Father.PathID)
		if t, err = w.f.Transform(o); err != nil {
			return false
		}
		o, _ = w.f.Find(t.GameObject.PathID)
		if g, err = w.f.GameObject(o); err != nil || !g.Active {
			return false
		}
		for _, p := range g.Components {
			if o, ok := w.f.Find(p.PathID); ok && o.ClassID == unity.ClassCanvas {
				return false
			}
		}
	}
	return false
}

// add adds game object id, on part up, and all below it.
func (w *world) add(id int64, up, deep int) {
	o, ok := w.f.Find(id)
	if !ok || deep > maxDeep || len(*w.parts) >= maxParts {
		return
	}
	g, err := w.f.GameObject(o)
	if err != nil {
		return
	}
	t, _ := w.transform(g)
	if t.Rect == nil {
		return
	}
	p := part{up: up, off: !g.Active, rect: *t.Rect}
	for _, o := range w.on[key{w.f, id}] {
		if p.sheet == nil && o.mb.Enabled {
			p.sheet = w.sheet(o)
		}
	}
	i := len(*w.parts)
	w.at[id] = i
	*w.parts = append(*w.parts, p)
	for _, c := range t.Children {
		if o, ok := w.f.Find(c.PathID); ok {
			if t, err := w.f.Transform(o); err == nil {
				w.add(t.GameObject.PathID, i, deep+1)
			}
		}
	}
}

// How an Image shows its sprite.
const (
	imageSliced = 1
	imageTiled  = 2
	imageFilled = 3
)

// canvasUnit is how many of a sprite's pixels are to a canvas's unit as
// a canvas has it: Unity's default.
const canvasUnit = 100

// sheet is what script object o draws, nil for nothing.
func (w *world) sheet(o *object) *Sheet {
	if o.s.Class != "Image" && o.s.Class != "SVGImageCustom" {
		return nil
	}
	v := w.value(o)
	c := field(v, "m_Color")
	s := &Sheet{Color: [4]float64{num(c, "r"), num(c, "g"), num(c, "b"), num(c, "a")}}
	how := num(v, "m_Type")
	if how == imageFilled && num(v, "m_FillAmount") < 1 {
		return nil
	}
	p := field(v, "m_Sprite").PPtr
	if p.Null() {
		if o.s.Class != "Image" {
			return nil
		}
		return s
	}
	g, x, err := w.r.b.Resolve(w.f, p)
	if err != nil {
		return nil
	}
	sp, err := g.Sprite(x)
	if err != nil {
		return nil
	}
	s.Size = [2]float64{float64(sp.Rect.W), float64(sp.Rect.H)}
	s.Keep = field(v, "m_PreserveAspect").Bool
	if s.Mesh = sp.Mesh(); s.Mesh == nil {
		if sp.Texture.Null() {
			return nil
		}
		s.Pic = pic(w.f, p)
	}
	s.Unit = canvasUnit / float64(cmp.Or(sp.PerUnit, canvasUnit)) / cmp.Or(num(v, "m_PixelsPerUnitMultiplier"), 1)
	switch how {
	case imageSliced:
		s.Keep = false
		for i, b := range sp.Border {
			s.Border[i] = float64(b)
		}
	case imageTiled:
		s.Keep, s.Repeat = false, true
	}
	return s
}

// changes are what the event ev of o does at once to the parts.
func (w *world) changes(o *object, ev layout.Value, deep int) []change {
	if deep > maxDeep {
		return nil
	}
	var out []change
	for _, q := range field(ev, "m_PersistentCalls", "m_Calls").Items {
		if num(q, "m_CallState") == 0 {
			continue
		}
		to, a := field(q, "m_Target").PPtr, field(q, "m_Arguments")
		switch method := str(q, "m_MethodName"); method {
		case "SetActive":
			if i, ok := w.at[to.PathID]; ok && to.FileID == 0 {
				out = append(out, change{part: i, on: field(a, "m_BoolArgument").Bool})
			}
		case "CallEvent":
			if x := w.r.at(o.key.f, to); x != nil {
				name := "onDisable"
				if field(a, "m_BoolArgument").Bool {
					name = "onEnable"
				}
				out = append(out, w.changes(x, field(w.value(x), name), deep+1)...)
			}
		case "SetAlpha":
			x := w.r.at(o.key.f, to)
			if x == nil {
				continue
			}
			if y := w.r.at(x.key.f, field(w.value(x), "targetRenderer").PPtr); y != nil {
				if i, ok := w.at[y.mb.GameObject.PathID]; ok {
					out = append(out, change{part: i, faded: true, alpha: num(a, "m_FloatArgument")})
				}
			}
		}
	}
	return out
}

// placed is where a part is: what of its own rectangle, from the lower
// left, is where in the world, and its size.
type placed struct {
	at   [6]float64
	w, h float64
	off  bool
}

// times is what is done by b, and then by a.
func times(a, b [6]float64) [6]float64 {
	return [6]float64{
		a[0]*b[0] + a[1]*b[3], a[0]*b[1] + a[1]*b[4], a[0]*b[2] + a[1]*b[5] + a[2],
		a[3]*b[0] + a[4]*b[3], a[3]*b[1] + a[4]*b[4], a[3]*b[2] + a[4]*b[5] + a[5],
	}
}

// place is where rectangle r is on what is at up, as Unity has it.
func place(r unity.UIRect, up placed) placed {
	var size, spot, scale, pivot [2]float64
	for i, whole := range [2]float64{up.w, up.h} {
		lo, hi := float64(r.AnchorMin[i]), float64(r.AnchorMax[i])
		pivot[i], scale[i] = float64(r.Pivot[i]), float64(r.Scale[i])
		size[i] = (hi-lo)*whole + float64(r.Size[i])
		spot[i] = (lo+(hi-lo)*pivot[i])*whole + float64(r.Position[i])
	}
	sin, cos := math.Sincos(2 * math.Atan2(float64(r.Rotation[2]), float64(r.Rotation[3])))
	at := times([6]float64{cos * scale[0], -sin * scale[1], spot[0], sin * scale[0], cos * scale[1], spot[1]},
		[6]float64{1, 0, -pivot[0] * size[0], 0, 1, -pivot[1] * size[1]})
	return placed{times(up.at, at), size[0], size[1], up.off}
}

// lay lays out parts, each after what it is on, the first ones on from.
func lay(parts []part, from placed) []placed {
	out := make([]placed, len(parts))
	for i, p := range parts {
		on := from
		if p.up >= 0 {
			on = out[p.up]
		}
		out[i] = place(p.rect, on)
		out[i].off = out[i].off || p.off
	}
	return out
}

// margin is how much of the map is shown past the marks, for its size.
const margin = 1.0 / 16

// Frame is the part of the world to show: that with the marks of all the
// places, whichever are open, so that the picture stays the same as they
// open. Its corners are the lower left and the upper right.
func (m *Map) Frame() (x0, y0, x1, y1 float64) {
	x0, y0, x1, y1 = math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, p := range m.Places {
		for _, d := range m.marks([]Place{p}, m.far) {
			for _, c := range d.corners() {
				x0, y0, x1, y1 = min(x0, c[0]), min(y0, c[1]), max(x1, c[0]), max(y1, c[1])
			}
		}
	}
	by := margin * max(x1-x0, y1-y0)
	return x0 - by, y0 - by, x1 + by, y1 + by
}

// root is where a canvas that stands in the world is laid out.
var root = placed{at: [6]float64{1, 0, 0, 0, 1, 0}}

// Draw is the map with open the places opened on it, in the order it is
// drawn.
func (m *Map) Draw(open []string) []Drawn {
	parts := slices.Clone(m.parts)
	for _, ref := range open {
		for _, c := range m.events[ref] {
			if s := parts[c.part].sheet; s != nil && c.faded {
				s := *s // the map's own stays as it was
				parts[c.part].sheet = &s
			}
			parts[c.part].set(c)
		}
	}
	var on []Place
	for _, p := range m.Places {
		if slices.Contains(open, p.Ref) {
			on = append(on, p)
		}
	}
	marks := m.marks(on, m.size())
	var out []Drawn
	put := false
	at := lay(parts, root)
	for i, p := range parts {
		if !put && i > m.home && !below(parts, i, m.home) {
			out, put = append(out, marks...), true
		}
		if d, ok := p.drawn(at[i]); ok {
			out = append(out, d)
		}
	}
	if !put {
		out = append(out, marks...)
	}
	return out
}

// size is how large the marks are, as the camera would see the frame.
func (m *Map) size() float64 {
	_, y0, _, y1 := m.Frame()
	t := min(max(((y1-y0)/m.view-m.low)/(m.high-m.low), 0), 1)
	return m.near + (m.far-m.near)*t
}

// Heads are the middle of the top edge of each place's mark, as Draw
// has it once the place is open, by Ref; none if the marks don't show.
func (m *Map) Heads() map[string][2]float64 {
	out := map[string][2]float64{}
	size := m.size()
	for _, p := range m.Places {
		x0, x1, top := math.Inf(1), math.Inf(-1), math.Inf(-1)
		for _, d := range m.marks([]Place{p}, size) {
			for _, c := range d.corners() {
				x0, x1, top = min(x0, c[0]), max(x1, c[0]), max(top, c[1])
			}
		}
		if x0 <= x1 {
			out[p.Ref] = [2]float64{(x0 + x1) / 2, top}
		}
	}
	return out
}

// corners are where the corners of d's rectangle are in the map's world.
func (d *Drawn) corners() (out [4][2]float64) {
	for i, c := range [4][2]float64{{0, 0}, {d.W, 0}, {0, d.H}, {d.W, d.H}} {
		out[i] = [2]float64{d.At[0]*c[0] + d.At[1]*c[1] + d.At[2], d.At[3]*c[0] + d.At[4]*c[1] + d.At[5]}
	}
	return out
}

// below reports whether part i is on part up, or on one that is.
func below(parts []part, i, up int) bool {
	for ; i >= 0; i = parts[i].up {
		if i == up {
			return true
		}
	}
	return false
}

// marks are the marks of l, so large, the farther up first.
func (m *Map) marks(l []Place, size float64) []Drawn {
	home := lay(m.parts, root)[m.home]
	if home.off {
		return nil
	}
	l = slices.Clone(l)
	slices.SortStableFunc(l, func(a, b Place) int { return cmp.Compare(b.at[1], a.at[1]) })
	var out []Drawn
	for _, p := range l {
		parts := slices.Clone(m.mark)
		r := &parts[0].rect
		r.Position = [2]float32{float32(p.at[0]), float32(p.at[1])}
		r.Scale[0], r.Scale[1] = float32(size), float32(size)
		for i, at := range lay(parts, home) {
			if d, ok := parts[i].drawn(at); ok {
				out = append(out, d)
			}
		}
	}
	return out
}

// drawn is the sheet of p laid out at, if it shows one.
func (p *part) drawn(at placed) (Drawn, bool) {
	s := p.sheet
	if at.off || s == nil || s.Color[3] <= 0 || at.w <= 0 || at.h <= 0 {
		return Drawn{}, false
	}
	d := Drawn{Sheet: s, Color: s.Color, W: at.w, H: at.h, At: at.at}
	if s.Keep && s.Size[0] > 0 && s.Size[1] > 0 {
		k := min(at.w/s.Size[0], at.h/s.Size[1])
		d.W, d.H = s.Size[0]*k, s.Size[1]*k
		d.At = times(at.at, [6]float64{1, 0, (at.w - d.W) / 2, 0, 1, (at.h - d.H) / 2})
	}
	return d, true
}
