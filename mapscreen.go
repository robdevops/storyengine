package main

import (
	"errors"
	"fmt"
	"image"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/robdevops/storyengine/internal/arsc"
	"github.com/robdevops/storyengine/internal/axml"
	"github.com/robdevops/storyengine/internal/dex"
	"github.com/robdevops/storyengine/internal/droid"
	"github.com/robdevops/storyengine/internal/font"
	"github.com/robdevops/storyengine/internal/screen"
	"github.com/robdevops/storyengine/story"
)

// A story's map is a screen of its app's own that shows the story's
// places: an activity a button over the story opens, whose code picks
// the pictures it shows by the story's variables. It is found by the
// shape of the code and layouts, never by a name of the game's (see
// docs/bots/pictures-and-maps.md); the chat gets the screen as a picture.

// screenCode is an app's code's buttons that open a screen of its own,
// each with the dex file that has it.
type screenCode struct {
	openers []screenOpener
}

type screenOpener struct {
	screen.Opener
	code *screen.Code
}

// readScreenCode is the buttons that open a screen of the app's own in
// the dex files given; nil if there are none.
func readScreenCode(files [][]byte) *screenCode {
	var out screenCode
	for _, b := range files {
		f, err := dex.Read(b)
		if err != nil {
			continue
		}
		c := screen.Read(f)
		for _, o := range c.Openers() {
			out.openers = append(out.openers, screenOpener{o, c})
		}
	}
	if len(out.openers) == 0 {
		return nil
	}
	return &out
}

// mapScreen is an app's map screen: the screen the button opens, the
// layout it shows, the variables its code reads, and the constants
// (passages' names) by which the story's code hides the button.
type mapScreen struct {
	app    *pkgApp
	scr    *screen.Screen
	layout uint32
	vars   []string
	until  []string
	shown  bool    // the code shows the button again
	others int     // other screens that would do, left
	ios    *ipaMap // an iPhone app's, in place of scr and layout (ipamap.go)
}

// The attributes of a view read: android:onClick, android:visibility.
const (
	attrOnClick    = 0x0101026f
	attrVisibility = 0x010100dc
	attrID         = 0x010100d0
)

// mapScreen is p's map screen, read when first asked for; nil if it has
// none.
func (p *pkgApp) mapScreen() *mapScreen {
	if p.get() != nil && p.iphone {
		return p.mapped
	}
	if p.screenCode() == nil {
		return nil
	}
	p.mOnce.Do(func() { p.mapped = p.readMapScreen() })
	return p.mapped
}

// readMapScreen finds p's map screen: of the buttons that open a screen
// of the app's own, the first in the code whose method a view of a
// layout names as its onClick (that view and its parent not gone), whose
// screen is an activity of the manifest that sets a layout and reads a
// story variable.
func (p *pkgApp) readMapScreen() *mapScreen {
	man, err := p.open("AndroidManifest.xml", maxManifest)
	if err != nil {
		return nil
	}
	acts, pkg, err := axml.Activities(man)
	if err != nil {
		return nil
	}
	declared := map[string]bool{}
	for _, a := range acts {
		switch {
		case strings.HasPrefix(a, "."):
			a = pkg + a
		case !strings.Contains(a, "."):
			a = pkg + "." + a
		}
		declared["L"+strings.ReplaceAll(a, ".", "/")+";"] = true
	}
	var trees []*axml.Element
	for _, b := range p.layouts() {
		if t, err := axml.Tree(b); err == nil {
			trees = append(trees, t)
		}
	}
	var found *mapScreen
	for _, o := range p.screens.openers {
		if !declared[o.Screen] {
			continue
		}
		lid, ok := o.code.ContentView(o.Screen)
		ids := buttonViews(trees, o.Method)
		if !ok || len(ids) == 0 {
			continue
		}
		scr := o.code.Load(o.Screen)
		vars := scr.Reads()
		if len(vars) == 0 {
			continue
		}
		if found != nil {
			found.others++
			continue
		}
		until, shown := o.code.Until(o.Class, ids)
		found = &mapScreen{app: p, scr: scr, layout: lid, vars: vars, until: until, shown: shown}
	}
	return found
}

// buttonViews is the ids of the views of layouts that name method as
// their onClick, and their parents', where neither is gone.
func buttonViews(layouts []*axml.Element, method string) []uint32 {
	var out []uint32
	gone := func(e *axml.Element) bool {
		a, ok := e.Attr(attrVisibility)
		return ok && a.Data == 2
	}
	id := func(e *axml.Element) {
		if a, ok := e.Attr(attrID); ok && a.Type == axml.TypeReference && !slices.Contains(out, a.Data) {
			out = append(out, a.Data)
		}
	}
	var walk func(e, parent *axml.Element)
	walk = func(e, parent *axml.Element) {
		if a, ok := e.Attr(attrOnClick); ok && a.Str == method && !gone(e) && (parent == nil || !gone(parent)) {
			id(e)
			if parent != nil && len(parent.Kids) == 1 {
				id(parent)
			}
		}
		for _, k := range e.Kids {
			walk(k, e)
		}
	}
	for _, l := range layouts {
		walk(l, nil)
	}
	return out
}

// storyMap is a story's map: its app's map screen, the passages that
// open it, and what its code reads in the story's language.
type storyMap struct {
	ms      *mapScreen
	unlock  []string // the passages that open it; none: open from the start
	never   bool     // the code hides it by constants that are no passages: never open
	lang    string
	strings map[string]string // the app's strings file in the story's language
	tables  func() *arsc.Table
	ipaLang string // the language as an iPhone app's files have it
}

// mapFor is story st's map, as variant v of the package reads it; nil
// if it has none: its app has no map screen, its button is only ever
// hidden, or none of the values the story's <<set>>s give the screen's
// variables shows a marker.
func mapFor(v variant, st *story.Story) *storyMap {
	if v.app.mapScreen() == nil {
		return nil
	}
	var strs map[string]string
	if v.strs != "" {
		if f, err := v.open(v.strs); err == nil {
			strs, _ = story.ReadStrings(v.strs, f)
			f.Close()
		}
	}
	m := mapWith(v, st, strs)
	if m == nil {
		return nil
	}
	ms := m.ms
	if ms.ios != nil && ms.ios.lost != nil && ms.ios.lost.People != nil { // its variables and places are known to be the map's
		return m
	}
	// a marker, for one of the values the story's <<set>>s give
	values := map[string][]any{}
	for _, n := range ms.vars {
		values[n] = st.SetValues(n)
	}
	runs := 0
	for _, n := range ms.vars {
		for _, x := range values[n] {
			if runs++; runs > maxProbes {
				return nil
			}
			vars := story.Vars{}
			for _, o := range ms.vars {
				if vs := values[o]; len(vs) > 0 {
					vars[o] = vs[0]
				}
			}
			vars[n] = x
			if len(m.places(vars)) > 0 {
				return m
			}
		}
	}
	return nil
}

// mapWith is mapFor given strs, the app's strings file in the story's
// language, for a story whose map is known to show a marker, as one in
// the story cache is: it reads none of the package's text, which would
// apply all of a fix file's fixes.
func mapWith(v variant, st *story.Story, strs map[string]string) *storyMap {
	ms := v.app.mapScreen()
	if ms != nil {
		ms = ms.withLostVar(st)
	}
	if ms == nil {
		return nil
	}
	lang, _ := langOf(v.id)
	m := &storyMap{ms: ms, lang: lang, strings: strs, tables: v.app.mapTable, ipaLang: ipaLanguage(v.strs)}
	for _, c := range ms.until {
		if st.Passages[c] != nil {
			m.unlock = append(m.unlock, c)
		}
	}
	if len(ms.until) > 0 && !ms.shown { // its button only ever hidden: no map
		return nil
	}
	m.never = len(ms.until) > 0 && len(m.unlock) == 0
	return m
}

// maxProbes is the most runs mapFor makes to find a marker.
const maxProbes = 512

// summary is the derived line for st's map, for storyengine check -v:
// counts only, never names.
func (m *storyMap) summary() string {
	how := "open from the start"
	switch {
	case m.never:
		how = "never open: the passages its code waits for are no passages of the story"
	case len(m.unlock) > 0:
		how = fmt.Sprintf("open once %d passage(s) its code waits for has been played", len(m.unlock))
	}
	rules := "its code"
	if m.ms.ios != nil && m.ms.ios.lost != nil {
		rules = "the rules kept for its encrypted code"
	}
	s := fmt.Sprintf("derived map: the app's map screen, %s reading %d variable(s), %s", rules, len(m.ms.vars), how)
	if m.ms.others > 0 {
		s += fmt.Sprintf("; %d other screen(s) that would do left out", m.ms.others)
	}
	return s
}

// mapTable is p's resource table with those of its split APKs, read when
// first asked for; nil if it has none.
func (p *pkgApp) mapTable() *arsc.Table {
	p.rOnce.Do(func() {
		if p.files == nil {
			return
		}
		a := p.files()
		defer a.Close()
		for _, b := range a.tables() {
			t, err := arsc.Read(b)
			if err != nil {
				continue
			}
			if p.rTable == nil {
				p.rTable = t
			} else {
				p.rTable.Merge(t)
			}
		}
	})
	return p.rTable
}

// varText is a story variable's value as the app's code reads it: a
// string as it is, true as "1", false, 0 and the bare null as "null",
// any other number as its decimal text.
func varText(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case bool:
		if x {
			return "1"
		}
		return "null"
	case nil:
		return "null"
	case float64:
		if x == 0 {
			return "null"
		}
		return strconv.FormatFloat(x, 'f', -1, 64)
	case int:
		if x == 0 {
			return "null"
		}
		return strconv.Itoa(x)
	case int64:
		if x == 0 {
			return "null"
		}
		return strconv.FormatInt(x, 10)
	}
	return fmt.Sprint(v)
}

// run runs the screen's code on vars; nil if it finds no way through.
func (m *storyMap) run(vars story.Vars) *screen.Effects {
	in := screen.Input{Vars: map[string]screen.Var{}, Bits: m.ms.vars, Strings: m.strings}
	for _, n := range m.ms.vars {
		if x, ok := vars[n]; ok {
			in.Vars[n] = screen.Var{Set: true, Str: varText(x)}
		}
	}
	if t := m.tables(); t != nil {
		in.ID = t.ID
	}
	fx, err := m.ms.scr.Run(in)
	if err != nil {
		return nil
	}
	return fx
}

// places is the places vars show on the map: "var=value" for each
// variable that is set and that a marker the screen shows depends on,
// sorted; none if the screen can't be run.
func (m *storyMap) places(vars story.Vars) []string {
	places, _ := m.seen(vars)
	return places
}

// seen is places, and whether the screen's code runs and sets a picture
// (setsPicture).
func (m *storyMap) seen(vars story.Vars) (places []string, pictured bool) {
	if m.ms.ios != nil {
		return m.seenIPA(vars)
	}
	fx := m.run(vars)
	return m.placesOf(fx, vars), setsPicture(fx)
}

// text is a variable's value as the app's code reads it.
func (m *storyMap) text(v any) string {
	if m.ms.ios != nil {
		return story.Format(v)
	}
	return varText(v)
}

// placesOf is places, from fx, the screen's run on vars. A value too
// long, or with a control character, which a play's line can't carry, is
// no place.
func (m *storyMap) placesOf(fx *screen.Effects, vars story.Vars) []string {
	if fx == nil {
		return nil
	}
	var taint uint64
	for _, v := range fx.Views {
		if v.Img && v.Pic != 0 && v.PicTaint != 0 {
			taint |= v.PicTaint
		}
	}
	var out []string
	for i, n := range m.ms.vars {
		x, ok := vars[n]
		if !ok || i >= 64 || taint&(1<<i) == 0 {
			continue
		}
		out = addPlace(out, n+"="+varText(x))
	}
	slices.Sort(out)
	return out
}

// addPlace adds the place p to places, if it is one a play's line can
// carry.
func addPlace(places []string, p string) []string {
	if len(p) > maxPlace || strings.ContainsFunc(p, unicode.IsControl) {
		return places
	}
	return append(places, p)
}

// maxPlace is the longest place, "var=value", in bytes.
const maxPlace = 200

// look is whether the map is available to a playthrough that has
// visited passages and set variables so: open, and its screen's code
// runs and sets a picture (setsPicture); and the places it shows.
func (m *storyMap) look(vars story.Vars, visits story.Visits) (bool, []string) {
	if !m.open(visits) {
		return false, nil
	}
	places, ok := m.seen(vars)
	if !ok {
		return false, nil
	}
	return true, places
}

// setsPicture is whether fx, a screen's run, sets a picture: not 0.
func setsPicture(fx *screen.Effects) bool {
	if fx == nil {
		return false
	}
	for _, v := range fx.Views {
		if v.Img && v.Pic != 0 {
			return true
		}
	}
	return false
}

// key is what the map's picture on vars depends on, besides the story:
// the values of the variables its screen reads.
func (m *storyMap) key(vars story.Vars) string {
	var b strings.Builder
	for _, n := range m.ms.vars {
		b.WriteString(n)
		if x, ok := vars[n]; ok {
			b.WriteString("=" + m.text(x))
		}
		b.WriteByte(0)
	}
	return b.String()
}

// open reports whether the map is open in a playthrough that has
// visited passages so: by no passage, or one of its passages played.
func (m *storyMap) open(visits story.Visits) bool {
	if m.never {
		return false
	}
	if len(m.unlock) == 0 {
		return true
	}
	return slices.ContainsFunc(m.unlock, func(p string) bool { return visits[p] > 0 })
}

// The picture of a map posted: as a phone's screen mapWidth pixels
// across, smaller if it would be over the bot's cap, down to
// mapMinWidth.
const (
	mapWidth    = 1080
	mapMinWidth = 540
)

// mapRes is a map screen's resources in a story's language, for one
// drawing.
type mapRes struct {
	t    *arsc.Table
	lang string
	f    *appFiles
}

func (r mapRes) Pick(id uint32) (arsc.Value, int, bool) { return r.t.Pick(id, r.lang) }

func (r mapRes) Open(path string) ([]byte, error) { return r.f.read(path, maxEntry) }

// render draws the map screen as the app shows it on vars: the file and
// its MIME type.
func (m *storyMap) render(vars story.Vars) ([]byte, string, error) {
	draw, done, err := m.draw(vars)
	if err != nil {
		return nil, "", err
	}
	defer done()
	png, mime, ok := droid.Fit(draw, mapWidth, mapMinWidth, maxPicture)
	if !ok {
		return nil, "", fmt.Errorf("its picture is over %d MB even at %d pixels across", maxPicture>>20, mapMinWidth)
	}
	return png, mime, nil
}

// draw is the map screen as the app shows it on vars, to be drawn so many
// pixels across before done is called.
func (m *storyMap) draw(vars story.Vars) (draw func(width int) *image.RGBA, done func(), err error) {
	if m.ms.ios != nil {
		return m.drawIPA(vars)
	}
	scr, done, err := m.screen(vars)
	return func(w int) *image.RGBA { return droid.Draw(scr, w) }, done, err
}

// screen is the map screen as the app shows it on vars, to be drawn
// before done is called.
func (m *storyMap) screen(vars story.Vars) (droid.Screen, func(), error) {
	fx := m.run(vars)
	t := m.tables()
	if fx == nil || t == nil || m.ms.app.files == nil {
		return droid.Screen{}, nil, errScreen
	}
	f := m.ms.app.files()
	res := mapRes{t: t, lang: m.lang, f: f}
	lv, _, ok := res.Pick(m.ms.layout)
	if !ok {
		f.Close()
		return droid.Screen{}, nil, errors.New("the screen's layout isn't in its resources")
	}
	b, err := res.Open(lv.Str)
	if err != nil {
		f.Close()
		return droid.Screen{}, nil, err
	}
	layout, err := axml.Tree(b)
	if err != nil {
		f.Close()
		return droid.Screen{}, nil, err
	}
	set := map[uint32]droid.Set{}
	for id, v := range fx.Views {
		set[id] = droid.Set{HasImg: v.Img, Img: v.Pic, HasText: v.Text, Text: v.Str, Font: v.Font, HasVis: v.Vis, Vis: v.Visibility}
	}
	fonts := map[string]*font.Font{}
	scr := droid.Screen{Layout: layout, Res: res, Set: set, System: font.System(),
		Font: func(path string) *font.Font {
			if f, ok := fonts[path]; ok {
				return f
			}
			var out *font.Font
			if b, err := res.Open("assets/" + strings.TrimPrefix(path, "/")); err == nil {
				out, _ = font.Parse(b)
			}
			fonts[path] = out
			return out
		}}
	return scr, f.Close, nil
}
