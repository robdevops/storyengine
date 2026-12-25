package main

import (
	"cmp"
	"errors"
	"image"
	"image/color"
	"math"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/robdevops/signalbot/addon"
	"github.com/robdevops/storyengine/internal/font"
	"github.com/robdevops/storyengine/internal/nodechat"
	"github.com/robdevops/storyengine/internal/resample"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/story"
)

// The map of a chat story of node graphs (unitynodes.go): the build's own
// scene drawn from its own pictures (internal/nodechat's Map), with a
// mark for each place the play has opened, which its engine keeps, and on
// the mark, in storyengine's own plain style, a white disc with a dark
// edge, the place's letter: A for the first opened, and so on.

// placer is a map whose places the play's engine keeps, not its
// variables: optional on a mapper, all of whose methods then take those
// that with or placeVars gives. with is the variables with the places
// that state, of whose last turn left lines are still to be posted, has
// opened: none while the engine isn't built. wait waits till it is.
// places are they, as /story map PLACE has them.
type placer interface {
	with(state []byte, left int) story.Vars
	wait()
	places(vars story.Vars) []nodechat.Opened
}

// placesVar is the variable that holds the places opened, each after a
// NUL: no story's own.
const placesVar = "\x01places"

func placeVars(refs []string) story.Vars {
	if len(refs) == 0 {
		return story.Vars{}
	}
	return story.Vars{placesVar: strings.Join(refs, "\x00")}
}

func placesIn(vars story.Vars) []string {
	s, _ := vars[placesVar].(string)
	if s == "" {
		return nil
	}
	return strings.Split(s, "\x00")
}

// unityMap is the mapper of the build at data played by engine.
type unityMap struct {
	data   string
	engine story.Engine // a *nodechat.Engine, or a lazyEngine of one
}

// nodes is the engine if it is built, or, with wait, once it is; nil if
// building it failed.
func (m *unityMap) nodes(wait bool) *nodechat.Engine {
	e := m.engine
	if l, ok := e.(*lazyEngine); ok {
		if e = l.built(); e == nil && wait {
			e, _ = l.wait()
		}
	}
	n, _ := e.(*nodechat.Engine)
	return n
}

func (m *unityMap) wait() { m.nodes(true) }

func (m *unityMap) with(state []byte, left int) story.Vars {
	e := m.nodes(false)
	if e == nil || state == nil {
		return placeVars(nil)
	}
	var refs []string
	for _, p := range e.Places(state, left) {
		refs = append(refs, p.Ref)
	}
	return placeVars(refs)
}

func (m *unityMap) look(vars story.Vars, _ story.Visits) (bool, []string) {
	refs := placesIn(vars)
	return len(refs) > 0, refs
}

// key is the places in their order, as their letters go by it.
func (m *unityMap) key(vars story.Vars) string { return strings.Join(placesIn(vars), "\x00") }

func (m *unityMap) places(vars story.Vars) []nodechat.Opened {
	e := m.nodes(false)
	if e == nil {
		return nil
	}
	all := e.AllPlaces()
	var out []nodechat.Opened
	for _, ref := range placesIn(vars) {
		if i := slices.IndexFunc(all, func(p nodechat.Opened) bool { return p.Ref == ref }); i >= 0 {
			out = append(out, all[i])
		}
	}
	return out
}

// caption names the places by their letters, as the map itself doesn't.
func (m *unityMap) caption(vars story.Vars) string { return placesText(m.places(vars)) }

// placeLetter is the letter of the place opened i-th, from 0, as the map
// has it: A to Z, then its number.
func placeLetter(i int) string { return strings.ToUpper(choiceLetter(i)) }

// placesHead heads a map's places.
const placesHead = "**Places**"

// placesText lists the places on a map, in the order they were opened,
// each after its letter, and says how to see one.
func placesText(l []nodechat.Opened) string {
	if len(l) == 0 {
		return ""
	}
	out := []string{placesHead}
	for i, p := range l {
		out = append(out, placeLetter(i)+". "+p.Name)
	}
	return strings.Join(append(out, "/story map A shows place A."), "\n")
}

// placePress starts the data of a place's button under a map (pressData).
const placePress = "place"

// The start of the label of a place's button, and the button from a
// place back to the map.
const (
	placePin = "📍 "
	mapGlobe = "🌍"
)

// placesUnder is the text and the buttons for the map of story id under
// which go l, its places, in c's chat, on network: a button for each with
// its letter and name, a name too long for a button cut short, and the
// names not said again. The rows are nil if so many buttons don't fit.
func placesUnder(c *addon.Context, network, id string, l []nodechat.Opened) (text string, rows [][]addon.Button) {
	most, maxRows := buttonLimits(c, network)
	if len(l) == 0 || len(l) > most {
		return "", nil
	}
	bs := make([]addon.Button, len(l))
	for i, p := range l {
		bs[i] = addon.Button{Label: fitLabel(placePin + placeLetter(i) + ". " + p.Name), Data: pressData(placePress, id, p.Ref)}
	}
	if rows = buttonRows(bs, maxRows); rows == nil {
		return "", nil
	}
	return placesHead, rows
}

// mapView is what swap post tag, in c's chat, of the map mp of story id,
// st, on vars, shows for a button's data and n: a place's picture n, over
// turnRow's buttons; for a place without pictures, the map, its text and
// its button highlighted; for any other data, the plain map.
func (s *server) mapView(c *addon.Context, id string, st *story.Story, mp placer, vars story.Vars, data string, tag, n int) addon.Op {
	l := mp.places(vars)
	i := slices.IndexFunc(l, func(x nodechat.Opened) bool { return pressData(placePress, id, x.Ref) == data })
	if i >= 0 && len(l[i].Pictures) > 0 {
		p := l[i]
		n = min(n, len(p.Pictures)-1)
		op := addon.Op{Text: placeCaption(p), Buttons: [][]addon.Button{
			turnRow(addon.Button{Label: mapGlobe, Data: homeData(placePress, id)}, data, tag, n, len(p.Pictures))}}
		img, ok := s.pictureNow(id, st, p.Pictures[n])
		if !ok { // the map in its place, as the post must have one
			img = s.mapImage(id, mp.(mapper), vars)
		}
		op.Images = withData(img)
		return op
	}
	text, rows := placesUnder(c, cmp.Or(c.Network, s.srv.Network()), id, l)
	op := addon.Op{Text: text, Buttons: swapRows(rows, tag, data), Images: withData(s.mapImage(id, mp.(mapper), vars))}
	switch {
	case i >= 0:
		op.Text = placeCaption(l[i])
	case rows == nil: // more have opened than there is room for
		op.Text = placesText(l)
	}
	return op
}

// withData is img as an op's, none if there is none.
func withData(img addon.Image) []addon.Image {
	if img.Data == "" {
		return nil
	}
	return []addon.Image{img}
}

// placeCaption is what is said of p under a picture, cut to fit there.
func placeCaption(p nodechat.Opened) string { return clamp(styled(p.Caption()), maxViewText) }

// placeWait is how long a press of a place's button waits for a story's
// engine still being built: a press has 5 seconds in all.
const placeWait = 3 * time.Second

// placePressed is a press of the button data under a map, if the story on
// is the map's and the place is open now. In a swap post
// (swap.go) what the post shows changes (mapView); a place shown under
// the map, pressed again, goes back to the map alone. Else, or in a post
// too old to be known, the place's pictures, as /story map PLACE has
// them, or the map, are posted. It changes nothing in the play.
func (s *server) placePressed(c *addon.Context, data string) addon.Result {
	data, tag, n, ok := swapOf(data)
	s.mu.Lock()
	ch := s.chats[c.Chat]
	if !ok || ch == nil || ch.Play == nil {
		s.mu.Unlock()
		return addon.Text(outOfDate)
	}
	id := ch.Play.Story
	st := s.stories[id]
	s.mu.Unlock()
	mp, ok := mapOf(st).(placer)
	if !ok {
		return addon.Text(outOfDate)
	}
	built := make(chan struct{})
	go func() {
		mp.wait()
		close(built)
	}()
	select {
	case <-built:
	case <-time.After(placeWait):
		return addon.Text("The story is still loading. Press again in a moment.")
	}
	s.mu.Lock()
	ch = s.chats[c.Chat]
	var l []nodechat.Opened
	var vars story.Vars
	if ch != nil && ch.Play != nil && ch.Play.Story == id {
		vars = mp.with(ch.Play.State, ch.Play.linesLeft())
		l = mp.places(vars)
	}
	watch := s.watchLocked(c.Chat)
	home := data == homeData(placePress, id)
	i := slices.IndexFunc(l, func(x nodechat.Opened) bool { return pressData(placePress, id, x.Ref) == data })
	if len(l) == 0 || i < 0 && !home {
		s.mu.Unlock()
		return addon.Text(outOfDate)
	}
	if x := ch.swapLocked(tag); x != nil && s.swaps(c.Buttons, c.EditImages) {
		if home || x.What == data && len(l[i].Pictures) == 0 {
			data = ""
		}
		s.swapTo(c.Chat, x, data, n, func() addon.Op {
			return s.mapView(c, id, st, mp, vars, data, tag, n)
		})
		return s.renew(watch, addon.Result{})
	}
	if home {
		return s.mapCommand(c, ch)
	}
	s.mapRenders.Add(1)
	s.mu.Unlock()
	go func() { // its pictures can take a while to read
		defer s.mapRenders.Done()
		if why := s.itemOps(c, id, st, l[i].Look(), func(op addon.Op) {
			s.mu.Lock()
			defer s.mu.Unlock()
			s.galleryLocked(c.MaxImages, op)
		}); why != "" {
			s.mu.Lock()
			s.queue(addon.Op{Op: "post", Chat: c.Chat, Text: why})
			s.mu.Unlock()
		}
		s.save()
	}()
	return s.renew(watch, addon.Result{})
}

// mapVars are the variables p's map mp is looked at with, left of its
// last turn's lines still to be posted.
func mapVars(mp mapper, p *play, left int) story.Vars {
	if x, ok := mp.(placer); ok {
		return x.with(p.State, left)
	}
	return p.Vars
}

// placedAt is where in lines, a turn's, its map mp goes that shows vars
// at their end: once the last of its places is opened, but not between
// the lines of a gallery or a video's subtitles, nor right after a line
// of the reader's, which can still wait for them to type it (keepsUnlockedLocked).
// It is -1 if they were all opened before.
func placedAt(mp placer, state []byte, lines []string, vars story.Vars) int {
	all := len(placesIn(vars))
	open := func(at int) bool { return len(placesIn(mp.with(state, len(lines)-at))) >= all }
	if open(0) {
		return -1
	}
	from := sort.Search(len(lines), open)
	for at := 0; at < len(lines); {
		n := max(len(galleryOf(lines[at:])), 1)
		if _, _, _, _, v := lineSplit(lines[at]); v != nil {
			n = max(n, 1+v.Heard)
		}
		at += n
		if at >= from && at <= len(lines) && !playerLine(lines[at-1]) {
			return at
		}
	}
	return len(lines)
}

// placeWord is the place that name, the text of /story, asks for with
// "map PLACE"; "" if it doesn't.
func placeWord(name string) string {
	word, rest, _ := strings.Cut(name, " ")
	if !strings.EqualFold(word, "map") {
		return ""
	}
	return strings.TrimSpace(rest)
}

// placeAskedLocked reports whether /story's text name asks for a place
// of the map of ch's story, and isn't a story's title. s.mu is held.
func (s *server) placeAskedLocked(ch *chat, name string) bool {
	if placeWord(name) == "" || ch.Play == nil {
		return false
	}
	if _, ok := mapOf(s.stories[ch.Play.Story]).(placer); !ok {
		return false
	}
	id, _, _ := s.resolveLocked(ch, name)
	return id == ""
}

// placeCommand is /story map PLACE in c's chat, ch: what the map says of
// the place, and its pictures. s.mu is held, and let go.
func (s *server) placeCommand(c *addon.Context, ch *chat, name string) addon.Result {
	p := ch.Play
	id, st, state, left := p.Story, s.stories[p.Story], slices.Clone(p.State), p.linesLeft()
	watch := s.watchLocked(c.Chat)
	s.mu.Unlock()
	mp := mapOf(st).(placer)
	mp.wait()
	l := mp.places(mp.with(state, left))
	if len(l) == 0 {
		return s.renew(watch, addon.Text(noMapYet))
	}
	i, some := placeNamed(l, placeWord(name))
	switch {
	case i >= 0:
		return s.renew(watch, s.itemResult(c, id, st, l[i].Look()))
	case len(some) > 0:
		return s.renew(watch, addon.Text("Which one: "+strings.Join(some, ", ")+"? Its letter will do."))
	}
	return s.renew(watch, addon.Text("There is no such place on the map. /story map shows it, with each place's letter."))
}

// placeNamed is the place in l that name asks for: by its letter, in
// either case, else by its name (oneNamed); -1 if there is no one such,
// with all that fit, each after its letter.
func placeNamed(l []nodechat.Opened, name string) (int, []string) {
	letter := unquote(name)
	names := make([]string, len(l))
	for i, x := range l {
		if strings.EqualFold(letter, placeLetter(i)) {
			return i, nil
		}
		names[i] = x.Name
	}
	i, some := oneNamed(names, name)
	at := 0
	for j, n := range some { // in the order of names, and two can be the same
		at += slices.Index(names[at:], n) + 1
		some[j] = placeLetter(at-1) + ". " + n
	}
	return i, some
}

// unityMapSide is the longer side of the map's picture, in pixels.
const unityMapSide = 1600

func (m *unityMap) render(vars story.Vars) ([]byte, string, error) {
	img, err := m.picture(placesIn(vars))
	if err != nil {
		return nil, "", err
	}
	b, err := fitPicture(img, maxPicture)
	mime := "image/jpeg"
	if len(b) > 0 && b[0] != 0xff {
		mime = "image/png"
	}
	return b, mime, err
}

var errNoMap = errors.New("no map")

// How large the discs of the letters are: so many go along the picture's
// longer side, but no two touch, whichever places are open, down to
// a size still seen.
const (
	letterSide  = 20.0
	letterLeast = 60.0
)

// picture draws the map with refs, its places, opened, in that order.
func (m *unityMap) picture(refs []string) (*image.RGBA, error) {
	e := m.nodes(true)
	if e == nil || e.Map() == nil {
		return nil, errNoMap
	}
	x, done, err := unityIndexOf(m.data)
	if err != nil {
		return nil, err
	}
	defer done()
	g := e.Map()
	x0, y0, x1, y1 := g.Frame()
	k := unityMapSide / max(x1-x0, y1-y0) // pixels to a unit
	if !(k > 0) || math.IsInf(k, 0) {
		return nil, errNoMap
	}
	out := image.NewRGBA(image.Rect(0, 0, max(int(math.Round((x1-x0)*k)), 1), max(int(math.Round((y1-y0)*k)), 1)))
	back := color.NRGBA{A: 255}
	for i, p := range []*uint8{&back.R, &back.G, &back.B} {
		*p = uint8(min(max(g.Back[i], 0), 1)*255 + 0.5)
	}
	for i := range out.Pix {
		out.Pix[i] = [4]uint8{back.R, back.G, back.B, 255}[i&3]
	}
	pics := map[nodechat.Pic]*image.RGBA{}
	for _, d := range g.Draw(refs) {
		var src *image.RGBA
		if !d.Pic.None() {
			src = pics[d.Pic]
			if src == nil {
				img, err := unitySprite(m.data, x, d.Pic.File, unity.PPtr{FileID: d.Pic.Index, PathID: d.Pic.ID})
				if err != nil {
					return nil, err
				}
				src = resample.RGBA(img)
				pics[d.Pic] = src
			}
		}
		// To the picture's pixels, down from its top.
		at := [6]float64{d.At[0] * k, d.At[1] * k, (d.At[2] - x0) * k, -d.At[3] * k, -d.At[4] * k, (y1 - d.At[5]) * k}
		drawSheet(out, d, at, src)
	}
	// Each letter's disc is on the top of its mark, whose tip still shows
	// where the place is.
	heads := g.Heads()
	for ref, p := range heads {
		heads[ref] = [2]float64{(p[0] - x0) * k, (y1 - p[1]) * k}
	}
	r := unityMapSide / letterSide / 2
	for a, p := range heads {
		for b, q := range heads {
			if a != b {
				r = min(r, math.Hypot(p[0]-q[0], p[1]-q[1])/2-1)
			}
		}
	}
	r = max(r, unityMapSide/letterLeast/2)
	open := m.places(placeVars(refs)) // as the caption lists them
	for i, x := range open {
		if p, ok := heads[x.Ref]; ok {
			drawMark(out, p[0], p[1], r, placeLetter(i))
		}
	}
	return out, nil
}

// The colours of a mark's disc, and of its edge and letter.
var (
	markDisc = color.RGBA{0xff, 0xff, 0xff, 0xff}
	markInk  = color.RGBA{0x20, 0x20, 0x20, 0xff}
)

// drawMark draws a disc of radius r at (x, y) of dst, from (0, 0), with
// text, a letter or a number, in it. One by the edge is moved in to be
// seen whole.
func drawMark(dst *image.RGBA, x, y, r float64, text string) {
	in := func(v, side float64) float64 { return min(max(v, r+1), max(side-r-1, side/2)) }
	x, y = in(x, float64(dst.Rect.Dx())), in(y, float64(dst.Rect.Dy()))
	disc(dst, x, y, r, 0, markInk)
	disc(dst, x, y, r*0.88, 0, markDisc)
	fonts, px := []*font.Font{font.System()}, r*1.5
	if len(text) > 1 {
		px = r * 1.2
	}
	// The font's digits and capitals are 0.71 of its size high. Drawn
	// twice, a little apart, they are bold.
	bold := px / 24
	left, base := x-(font.Width(fonts, text, px)+bold)/2, y+0.71*px/2
	font.Draw(dst, fonts, text, left, base, px, markInk, dst.Rect)
	font.Draw(dst, fonts, text, left+bold, base, px, markInk, dst.Rect)
}

// maxSheet bounds a side of a sheet as it is drawn, in pixels.
const maxSheet = 4096

// drawSheet draws d onto dst, its rectangle's point (u, v), from the
// lower left, going to (at[0]u + at[1]v + at[2], at[3]u + at[4]v + at[5]);
// src is its picture, if it has one.
func drawSheet(dst *image.RGBA, d nodechat.Drawn, at [6]float64, src *image.RGBA) {
	w := min(max(int(math.Round(d.W*math.Hypot(at[0], at[3]))), 1), maxSheet)
	h := min(max(int(math.Round(d.H*math.Hypot(at[1], at[4]))), 1), maxSheet)
	// From the sheet's pixels, down from its top.
	sx, sy := d.W/float64(w), d.H/float64(h)
	to := [6]float64{at[0] * sx, -at[1] * sy, at[1]*d.H + at[2], at[3] * sx, -at[4] * sy, at[4]*d.H + at[5]}
	if !onto(dst.Rect, to, w, h) {
		return
	}
	sheet := image.NewRGBA(image.Rect(0, 0, w, h))
	switch {
	case d.Mesh != nil:
		drawMesh(sheet, d.Mesh, d.Size)
	case src != nil:
		stretch(sheet, src, d)
	default:
		for i := range sheet.Pix {
			sheet.Pix[i] = 255
		}
	}
	blend(dst, sheet, to, d.Color)
}

// corners are the least and the most of a w by h rectangle as at puts it.
func corners(at [6]float64, w, h int) (x0, y0, x1, y1 float64) {
	x0, y0, x1, y1 = math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for i := range 4 {
		u, v := float64(i&1*w), float64(i>>1*h)
		x, y := at[0]*u+at[1]*v+at[2], at[3]*u+at[4]*v+at[5]
		x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
	}
	return x0, y0, x1, y1
}

// onto reports whether any of a w by h rectangle is in r as at puts it.
func onto(r image.Rectangle, at [6]float64, w, h int) bool {
	x0, y0, x1, y1 := corners(at, w, h)
	return x1 > float64(r.Min.X) && y1 > float64(r.Min.Y) && x0 < float64(r.Max.X) && y0 < float64(r.Max.Y)
}

// stretch fills dst with src as d has it: whole, tiled, or, with a
// border, its corners as they are and only the rest stretched.
func stretch(dst, src *image.RGBA, d nodechat.Drawn) {
	W, H := float64(dst.Rect.Dx()), float64(dst.Rect.Dy())
	px, py := W/d.W, H/d.H
	if d.Repeat && d.Unit > 0 && d.Size[0] > 0 && d.Size[1] > 0 {
		w, h := d.Size[0]*d.Unit*px, d.Size[1]*d.Unit*py
		if w >= 1 && h >= 1 {
			for y := H - h; y > -h; y -= h { // from the lower left
				for x := 0.0; x < W; x += w {
					resample.Draw(dst, src, src.Rect, x, y, w, h, dst.Rect)
				}
			}
			return
		}
	}
	// The cuts in dst and in src, across and down.
	cuts := func(size, scale, lo, hi float64, n int) (to [4]float64, from [4]int) {
		a, b := lo*d.Unit*scale, hi*d.Unit*scale
		if a+b > size { // as Unity shrinks both to fit
			a, b = a*size/(a+b), b*size/(a+b)
		}
		return [4]float64{0, a, size - b, size}, [4]int{0, min(int(lo), n), max(n-int(hi), 0), n}
	}
	tx, fx := cuts(W, px, d.Border[0], d.Border[2], src.Rect.Dx())
	ty, fy := cuts(H, py, d.Border[3], d.Border[1], src.Rect.Dy())
	for j := range 3 {
		for i := range 3 {
			from := image.Rectangle{Min: image.Pt(fx[i], fy[j]), Max: image.Pt(fx[i+1], fy[j+1])}
			resample.Draw(dst, src, from, tx[i], ty[j], tx[i+1]-tx[i], ty[j+1]-ty[j], dst.Rect)
		}
	}
}

// meshFine is how many times finer than dst a mesh is drawn, for its
// edges.
const meshFine = 3

// drawMesh fills dst with the triangles mesh, in a rectangle of size.
func drawMesh(dst *image.RGBA, mesh []unity.MeshPoint, size [2]float64) {
	if size[0] <= 0 || size[1] <= 0 {
		return
	}
	w, h := dst.Rect.Dx()*meshFine, dst.Rect.Dy()*meshFine
	if w > maxSheet || h > maxSheet {
		w, h = min(w, maxSheet), min(h, maxSheet)
	}
	fine := image.NewRGBA(image.Rect(0, 0, w, h))
	for ; len(mesh) >= 3; mesh = mesh[3:] {
		var x, y [3]float64
		var c [3][4]float64
		for i, p := range mesh[:3] {
			x[i], y[i] = float64(p.X)/size[0]*float64(w), float64(h)-float64(p.Y)/size[1]*float64(h)
			for j, v := range p.Color {
				c[i][j] = float64(v)
			}
		}
		// Half planes, each edge belonging to one of the two triangles
		// that share it.
		area := (x[1]-x[0])*(y[2]-y[0]) - (x[2]-x[0])*(y[1]-y[0])
		if area < 0 {
			x[1], x[2], y[1], y[2], c[1], c[2], area = x[2], x[1], y[2], y[1], c[2], c[1], -area
		}
		if !(area > 0) || math.IsInf(area, 0) {
			continue
		}
		at := func(f func(...float64) float64, v [3]float64, most int) int {
			return int(min(max(f(v[:]...), 0), float64(most)))
		}
		for py := at(minOf, y, h); py < min(at(maxOf, y, h)+1, h); py++ {
			for px := at(minOf, x, w); px < min(at(maxOf, x, w)+1, w); px++ {
				var by [3]float64
				in := true
				for i := range 3 {
					a, b := (i+1)%3, (i+2)%3
					dx, dy := x[b]-x[a], y[b]-y[a]
					e := dx*(float64(py)+0.5-y[a]) - dy*(float64(px)+0.5-x[a])
					if e < 0 || e == 0 && !(dy < 0 || dy == 0 && dx > 0) {
						in = false
						break
					}
					by[i] = e / area
				}
				if !in {
					continue
				}
				var col [4]float64
				for j := range col {
					col[j] = by[0]*c[0][j] + by[1]*c[1][j] + by[2]*c[2][j]
				}
				p := fine.Pix[fine.PixOffset(px, py):][:4:4]
				over(p, [4]float64{col[0] * col[3] * 255, col[1] * col[3] * 255, col[2] * col[3] * 255, col[3] * 255})
			}
		}
	}
	resample.Draw(dst, fine, fine.Rect, 0, 0, float64(dst.Rect.Dx()), float64(dst.Rect.Dy()), dst.Rect)
}

func minOf(v ...float64) float64 { return slices.Min(v) }
func maxOf(v ...float64) float64 { return slices.Max(v) }

// over puts the premultiplied colour c, of 255, over the pixel p.
func over(p []uint8, c [4]float64) {
	rest := 1 - c[3]/255
	for i := range p {
		p[i] = uint8(min(max(c[i]+float64(p[i])*rest, 0), 255) + 0.5)
	}
}

// blend draws src over dst, tinted, its point (x, y) going to (at[0]x +
// at[1]y + at[2], at[3]x + at[4]y + at[5]); its pixels are about as large
// as dst's.
func blend(dst, src *image.RGBA, at [6]float64, tint [4]float64) {
	det := at[0]*at[4] - at[1]*at[3]
	if det == 0 || math.IsNaN(det) || math.IsInf(det, 0) {
		return
	}
	w, h := src.Rect.Dx(), src.Rect.Dy()
	x0, y0, x1, y1 := corners(at, w, h)
	r := image.Rect(int(max(math.Floor(x0), 0)), int(max(math.Floor(y0), 0)),
		int(min(math.Ceil(x1), float64(dst.Rect.Max.X))), int(min(math.Ceil(y1), float64(dst.Rect.Max.Y)))).Intersect(dst.Rect)
	for i := range tint {
		tint[i] = min(max(tint[i], 0), 1)
	}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			dx, dy := float64(x)+0.5-at[2], float64(y)+0.5-at[5]
			u, v := (at[4]*dx-at[1]*dy)/det, (at[0]*dy-at[3]*dx)/det
			// A pixel is the rectangle's whose middle it has, as in Unity:
			// ones side by side show no seam.
			if u < 0 || v < 0 || u >= float64(w) || v >= float64(h) {
				continue
			}
			u, v = u-0.5, v-0.5
			fu, fv := math.Floor(u), math.Floor(v)
			a, b := u-fu, v-fv
			var c [4]float64
			for i := range 4 {
				wt := (1 - a)
				if i&1 != 0 {
					wt = a
				}
				if i&2 != 0 {
					wt *= b
				} else {
					wt *= 1 - b
				}
				if wt == 0 {
					continue
				}
				sx, sy := min(max(int(fu)+i&1, 0), w-1), min(max(int(fv)+i>>1, 0), h-1)
				p := src.Pix[src.PixOffset(sx, sy):][:4:4]
				for j := range c {
					c[j] += float64(p[j]) * wt
				}
			}
			for j := range 3 {
				c[j] *= tint[j] * tint[3]
			}
			c[3] *= tint[3]
			over(dst.Pix[dst.PixOffset(x, y):][:4:4], c)
		}
	}
}
