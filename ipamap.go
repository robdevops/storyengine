package main

import (
	"bytes"
	"errors"
	"image"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/robdevops/storyengine/internal/assetcar"
	"github.com/robdevops/storyengine/internal/font"
	"github.com/robdevops/storyengine/internal/nib"
	"github.com/robdevops/storyengine/internal/objc"
	"github.com/robdevops/storyengine/internal/resample"
	"github.com/robdevops/storyengine/story"
)

// The map screen of an iPhone app written in Swift is found as an
// Android app's is (mapscreen.go), by the shape of its code and its
// interface files: a button of one screen's sends it a message whose
// code opens another of the storyboard's, whose own code reads the
// story's variables and sets pictures. That code is run by package objc,
// and the screen drawn from its interface file by package nib.

// ipaView puts the interface files of an iPhone app's storyboards in
// ipaNibs, each in its storyboard's folder, and its fonts in ipaFonts.
const (
	ipaNibs       = "nibs/"
	ipaFonts      = "fonts/"
	ipaStoryboard = ".storyboardc"
	ipaNib        = ".nib"
	maxNib        = 4 << 20
	maxNibs       = 32 << 20 // of all an app's
)

// ipaNibName is where ipaView puts the file at rest in an iPhone app's
// folder, if it is an interface file of a storyboard's or a font: "" if
// it is neither. A storyboard is in the folder of a language, "Base" for
// all of them, or in none; one of a language's own is left out.
func ipaNibName(rest string) string {
	dir, base := path.Split(rest)
	if dir == "" && isFont(base) {
		return ipaFonts + base
	}
	board := strings.TrimPrefix(strings.TrimSuffix(dir, zipSep), "Base"+ipaLang+zipSep)
	if strings.HasSuffix(board, ipaStoryboard) && !strings.Contains(board, zipSep) && strings.HasSuffix(base, ipaNib) {
		return ipaNibs + board + zipSep + base
	}
	return ""
}

func isFont(name string) bool {
	switch strings.ToLower(path.Ext(name)) {
	case ".ttf", ".otf":
		return true
	}
	return false
}

// ipaMap is an iPhone app's map screen: its class, and its views.
type ipaMap struct {
	class   *objc.Class
	views   *nib.Nib
	outlets map[string]int    // the views its code sets, by the field each is kept in
	fields  []string          // those fields
	lost    *lostMap          // one kept in lostRules, in place of class and fields; nil if read from the code
	names   map[string]string // lost's names, each by its print
	rooms   map[string]string // the name of each place, by its value, where lost has People
	kept    *ipaAssets        // what its drawings read, for the next; nil keeps none
}

// ipaScreen is a screen of a storyboard's, with its views.
type ipaScreen struct {
	nib.Controller
	views *nib.Nib
}

// readIPAScreens is the screens of p's storyboards, by the path of the
// file each is in, in order.
func (p *pkgApp) readIPAScreens() []ipaScreen {
	if p.files == nil {
		return nil
	}
	files := p.files()
	defer files.Close()
	read := map[string]*nib.Nib{}
	total := uint64(0)
	for _, z := range files.zips {
		for _, f := range z.File {
			if !strings.HasPrefix(f.Name, ipaNibs) || read[f.Name] != nil {
				continue
			}
			if total += f.UncompressedSize64; total > maxNibs {
				break
			}
			b, err := readEntry(f, maxNib)
			if err != nil {
				continue
			}
			if n, err := nib.Read(b); err == nil {
				read[f.Name] = n
			}
		}
	}
	var out []ipaScreen
	for _, f := range slices.Sorted(maps.Keys(read)) {
		c, ok := read[f].Controller()
		if views := read[path.Dir(f)+zipSep+c.Views+ipaNib]; ok && views != nil {
			out = append(out, ipaScreen{c, views})
		}
	}
	return out
}

// readIPAMap finds the map screen of p, an iPhone app whose executable is
// code: of the buttons that open another screen, the first whose screen's
// code can be run, asks for a variable of the story's and has a view to
// set; nil if there is none. The button is one its code never touches,
// open from the start, or hides by a string.
func (p *pkgApp) readIPAMap(code []byte) *mapScreen {
	screens := p.readIPAScreens()
	if len(screens) == 0 {
		return nil
	}
	app, err := objc.ReadSwift(code)
	if err != nil {
		return nil
	}
	var found *mapScreen
	tried := map[string]bool{}
	for _, from := range screens {
		class := app.Class(from.Class)
		if class == nil {
			continue
		}
		outlets, actions := from.views.Outlets()
		for _, a := range actions {
			opens := class.Opens(a.Method)
			for _, to := range screens {
				if to.ID == "" || to.Class == from.Class || tried[to.Class] || !slices.Contains(opens, to.ID) {
					continue
				}
				tried[to.Class] = true
				ms := p.ipaMapOf(app, to)
				if ms == nil {
					continue
				}
				if found != nil {
					found.others++
					continue
				}
				touched := false
				for f, view := range outlets {
					if view == a.View {
						until, hides := class.Hides(f)
						ms.until, touched = append(ms.until, until...), touched || hides
					}
				}
				if ms.shown = true; !touched && from.views.Hidden(a.View) { // never shown
					continue
				}
				if touched && len(ms.until) == 0 { // by nothing it can tell
					continue
				}
				found = ms
			}
		}
	}
	return found
}

// ipaMapOf is the screen to as a map screen, nil if it doesn't do as one.
func (p *pkgApp) ipaMapOf(app *objc.SwiftApp, to ipaScreen) *mapScreen {
	class := app.Class(to.Class)
	if class == nil || to.views.View() == nil {
		return nil
	}
	m := &ipaMap{class: class, views: to.views}
	m.outlets, _ = to.views.Outlets()
	m.fields = slices.Sorted(maps.Keys(m.outlets))
	ms := &mapScreen{app: p, ios: m}
	names := class.Reads()
	if len(names) == 0 {
		return nil
	}
	// those its code asks for, with none set and with each set
	for _, set := range []bool{false, true} {
		h := objc.ScreenHost{Lang: "en", Picture: func(string) bool { return true }, Text: func(k string) (string, bool) { return k, true },
			Get: func(k string) (string, bool) {
				if n := strings.TrimPrefix(k, "$"); slices.Contains(names, n) && !slices.Contains(ms.vars, n) {
					ms.vars = append(ms.vars, n)
				}
				return "1", set
			}}
		if _, err := class.Show(h, m.fields); err != nil {
			return nil
		}
	}
	if len(ms.vars) == 0 {
		return nil
	}
	return ms
}

// ipaLanguage is the language of the strings file strs, as the iPhone
// app's own files have it: the end of its name, Android's code for
// Japanese its own again (ipaView).
func ipaLanguage(strs string) string {
	s := strings.TrimSuffix(path.Base(strs), path.Ext(strs))
	at := strings.LastIndex(s, "_")
	if at < 0 {
		return ""
	}
	if s[at:] == androidJapan {
		return ipaJapanese[1:]
	}
	return s[at+1:]
}

// showIPA is what the code of an iPhone app's map screen sets of its
// views on vars; nil if it finds no way through.
func (m *storyMap) showIPA(vars story.Vars) map[string]*objc.Shown {
	if m.ms.ios.lost != nil {
		return m.showLost(vars)
	}
	h := objc.ScreenHost{Get: host(vars).Get, Lang: m.ipaLang,
		Text:    func(k string) (string, bool) { s, ok := m.strings[k]; return s, ok },
		Picture: func(name string) bool { return m.ms.app.pictureNamed(name) != "" }}
	out, err := m.ms.ios.class.Show(h, m.ms.ios.fields)
	if err != nil {
		return nil
	}
	return out
}

// seenIPA is seen for an iPhone app: a picture the code sets depends on a
// variable if it is another, or none, with that one not set.
func (m *storyMap) seenIPA(vars story.Vars) (places []string, pictured bool) {
	now := m.showIPA(vars)
	for _, v := range now {
		pictured = pictured || v.Pic != ""
	}
	if !pictured {
		return nil, false
	}
	for _, n := range m.ms.vars {
		x, ok := vars[n]
		if !ok {
			continue
		}
		without := maps.Clone(vars)
		delete(without, n)
		then := m.showIPA(without)
		for k, v := range now {
			if v.Pic != "" && (then[k] == nil || then[k].Pic != v.Pic) {
				places = addPlace(places, n+"="+m.text(x))
				break
			}
		}
	}
	slices.Sort(places)
	return places, true
}

// drawIPA is the map screen of an iPhone app on vars, to be drawn so
// many pixels across before done is called.
func (m *storyMap) drawIPA(vars story.Vars) (func(int) *image.RGBA, func(), error) {
	shown := m.showIPA(vars)
	if shown == nil || m.ms.app.files == nil {
		return nil, nil, errScreen
	}
	root := m.ms.ios.views.View()
	set := map[int]*objc.Shown{}
	for f, s := range shown {
		set[m.ms.ios.outlets[f]] = s
	}
	var walk func(v *nib.View)
	walk = func(v *nib.View) {
		if s := set[v.ID]; s != nil {
			if s.HasPic {
				v.Picture = s.Pic
			}
			if s.HasText {
				v.Text = s.Text
			}
			if s.HasHidden {
				v.Hidden = s.Hidden
			}
		}
		for _, k := range v.Kids {
			walk(k)
		}
	}
	walk(root)
	f := m.ms.app.files()
	a := m.ms.ios.kept
	if a == nil {
		a = m.ms.app.assets()
	}
	a.files = f
	return func(w int) *image.RGBA { return nib.Draw(root, w, a) }, func() { f.Close() }, nil
}

var errScreen = errors.New("the screen's code can't be run")

type ipaPicture struct {
	m   *image.RGBA
	per float64
}

// ipaAssets is an iPhone app's pictures and fonts, read from files as
// they are drawn with.
type ipaAssets struct {
	app     *pkgApp
	files   *appFiles
	pics    map[string]ipaPicture
	catalog *assetcar.Catalog
	fonts   map[string]*font.Font // by the name each goes by; nil until read
}

func (p *pkgApp) assets() *ipaAssets { return &ipaAssets{app: p, pics: map[string]ipaPicture{}} }

// Picture is the app's picture called name and how many of its pixels are
// a point: of a file, by the end of its name, "@2x".
func (a *ipaAssets) Picture(name string) (*image.RGBA, float64) {
	if p, ok := a.pics[name]; ok {
		return p.m, p.per
	}
	m, per := a.picture(name)
	a.pics[name] = ipaPicture{m, per}
	return m, per
}

func (a *ipaAssets) picture(name string) (*image.RGBA, float64) {
	file := a.app.pictureNamed(name)
	if file == "" {
		return nil, 0
	}
	if !strings.HasPrefix(file, ipaCatalogFile+zipSep) {
		b, err := a.files.read(file, maxPicture)
		if err != nil {
			return nil, 0
		}
		if b, err = plainPNG(b); err != nil {
			return nil, 0
		}
		conf, _, err := image.DecodeConfig(bytes.NewReader(b))
		if err != nil || conf.Width*conf.Height > maxPixels {
			return nil, 0
		}
		m, _, err := image.Decode(bytes.NewReader(b))
		if err != nil {
			return nil, 0
		}
		per := 1.0
		for k, end := range []string{"@2x", "@3x"} {
			if strings.HasSuffix(strings.TrimSuffix(file, path.Ext(file)), end) {
				per = float64(k + 2)
			}
		}
		return resample.RGBA(m), per
	}
	if a.catalog == nil {
		b, err := a.files.read(ipaCatalogFile, maxCatalog)
		if err != nil {
			return nil, 0
		}
		if a.catalog, err = assetcar.Read(b); err != nil {
			return nil, 0
		}
	}
	for _, r := range a.catalog.Named(name) {
		if m, err := r.Image(); err == nil {
			return resample.RGBA(m), float64(max(1, r.Scale))
		}
	}
	return nil, 0
}

// Fonts is the font of the app's that goes by name, if it has it,
// then the system's.
func (a *ipaAssets) Fonts(name string) []*font.Font {
	if a.fonts == nil {
		a.fonts = map[string]*font.Font{}
		for _, z := range a.files.zips {
			for _, f := range z.File {
				if !strings.HasPrefix(f.Name, ipaFonts) {
					continue
				}
				b, err := readEntry(f, maxEntry)
				if err != nil {
					continue
				}
				if x, err := font.Parse(b); err == nil && x.Name() != "" {
					a.fonts[x.Name()] = x
				}
			}
		}
	}
	var out []*font.Font
	if f := a.fonts[name]; f != nil {
		out = append(out, f)
	}
	if f := font.System(); f != nil {
		out = append(out, f)
	}
	return out
}

// ipaMapFiles is the files of an iPhone app its map screen is drawn with:
// its fonts, and each picture its views have, or its code sets on any of
// probes. Unless probes are all the values the story gives, it is every
// picture there is.
func (m *storyMap) ipaMapFiles(probes []story.Vars, all bool) map[string]bool {
	out := map[string]bool{}
	add := func(name string) {
		if f := m.ms.app.pictureNamed(name); strings.HasPrefix(f, ipaCatalogFile+zipSep) {
			out[ipaCatalogFile] = true
		} else if f != "" {
			out[f] = true
		}
	}
	for _, n := range m.ms.ios.views.Pictures() {
		add(n)
	}
	for _, vars := range probes {
		for _, v := range m.showIPA(vars) {
			add(v.Pic)
		}
	}
	files := m.ms.app.files()
	defer files.Close()
	for _, z := range files.zips {
		for _, f := range z.File {
			if strings.HasPrefix(f.Name, ipaFonts) || !all && strings.HasPrefix(f.Name, ipaPictures) {
				out[f.Name] = true
			}
		}
	}
	return out
}
