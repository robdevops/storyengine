package main

import (
	"bytes"
	"encoding/json"
	"image/png"
	"maps"
	"slices"
	"strings"

	"github.com/robdevops/storyengine/internal/assetcar"
	"github.com/robdevops/storyengine/internal/objc"
	"github.com/robdevops/storyengine/story"
)

// An iPhone app shows a picture beside a line by the line's style, as an
// Android app does (faces.go), but its styles file names each style's,
// and its code says under which key: its list looks that key up in the
// style and puts up the image of the name it finds, or of the name a
// method of its own makes of that one and the language. The names are
// pictures of its asset catalog (package assetcar).

const (
	ipaCatalog = "Assets.car" // an iPhone app's asset catalog, at its folder's top
	// ipaCatalogFile is where ipaView puts it. Each picture of it is
	// known as a file in it, NAME.png, which ipaOpener makes.
	ipaCatalogFile    = ipaPictures + ipaCatalog
	catalogPictureExt = ".png"
	maxCatalog        = 64 << 20
)

// styleFace is a rule by which an iPhone app's list shows a picture
// beside a line: the one its style names under key, or, if name isn't
// nil, that name makes of it and the language.
type styleFace struct {
	key  string
	name *objc.Method
	// standard lists each key that perhaps marks the default style.
	standard []string
	lost     bool // the code can't be read: this is lostStyleFaces
}

// lostStyleFaces is the rule of the apps lostRules says have it (Faces),
// for when their code can't be read; the web player always shows by it.
var lostStyleFaces = []styleFace{{key: "avatar", standard: []string{"default"}, lost: true}}

// objcLookups are the messages that look a key up in a map.
var objcLookups = []string{"objectForKey:", "objectForKeyedSubscript:", "valueForKey:"}

// objcStyleFaces is the rules f's methods show pictures by, by a line's
// style: an image put up that is the one named by what a map has under a
// constant key, or by what a method of the app's makes of that. Only
// with one is the default style's keys looked for, in the app's blocks
// too: one under which a style has a true value, after which the code
// sets an object, by a method of the app's, that a method with such a
// rule gets.
func objcStyleFaces(f *objc.File, byName map[string][]*objc.Method) []styleFace {
	var out []styleFace
	gets := map[string]bool{} // the messages with no argument that the methods with a rule send
	for _, m := range f.Methods {
		sends := m.Sends()
		found := false
		for _, s := range sends {
			if s.Sel != "setImage:" || s.Arg < 0 || sends[s.Arg].Sel != "imageNamed:" || sends[s.Arg].Arg < 0 {
				continue
			}
			from, r := sends[sends[s.Arg].Arg], styleFace{}
			if !slices.Contains(objcLookups, from.Sel) {
				ms := byName[from.Sel]
				if len(ms) != 1 || ms[0].Shape() != "@@@" || from.Arg < 0 {
					continue
				}
				from, r.name = sends[from.Arg], ms[0]
			}
			if r.key = from.Str[0]; r.key == "" || !slices.Contains(objcLookups, from.Sel) {
				continue
			}
			if found = true; !slices.ContainsFunc(out, func(q styleFace) bool { return q.key == r.key && q.name == r.name }) {
				out = append(out, r)
			}
		}
		if found {
			for _, s := range sends {
				gets[s.Sel] = true
			}
		}
	}
	if len(out) == 0 {
		return nil
	}
	var standard []string
	for _, m := range slices.Concat(f.Methods, f.Blocks()) {
		sends := m.Sends()
		key := ""
		for _, s := range sends {
			switch set, ok := strings.CutPrefix(s.Sel, "set"); {
			case s.Sel == "boolValue" && s.From >= 0 && slices.Contains(objcLookups, sends[s.From].Sel):
				key = sends[s.From].Str[0]
			case ok && len(set) > 1 && key != "":
				own := slices.ContainsFunc(byName[s.Sel], func(m *objc.Method) bool { return m.Shape() == "v@" })
				if get := strings.TrimSuffix(set, ":"); own && gets[strings.ToLower(get[:1])+get[1:]] {
					standard = append(standard, key)
				}
				key = ""
			}
		}
	}
	for i := range out {
		out[i].standard = standard
	}
	return out
}

// styleFaces is facesOf for an iPhone app: each style's picture, as the
// one rule of its code's that fits its styles shows it, one it names
// "" having none, and one whose name the code makes in a way that can't
// be run left out. The default is the style its key marks, or, of
// one "<id>_typing", as it is while a line is being typed, id.
func (p *pkgApp) styleFaces(styles []byte, id string) (*story.Faces, string) {
	var ids map[string]json.RawMessage
	if json.Unmarshal(story.NoLastCommas(styles), &ids) != nil || len(ids) == 0 {
		return nil, "the app has no styles"
	}
	code := p.get()
	if code == nil || p.open == nil {
		return nil, "its code can't be read"
	}
	lang, _ := langOf(id)
	open := p.open // retain only the file opener, not the app
	// The Pictures are the names the styles give till all else fits: a
	// slim copy, which has no picture that isn't used, must say the same.
	var f *story.Faces
	styled := code.styled
	if len(styled) == 0 && slices.ContainsFunc(lostRules, func(r lostRule) bool { return r.Faces && r.App == namePrint(strings.ToLower(p.id)) }) {
		styled = lostStyleFaces
	}
	for _, r := range styled {
		names := map[string]string{}
		for id, b := range ids {
			var style map[string]any
			if json.Unmarshal(b, &style) != nil {
				continue
			}
			if s, ok := style[r.key].(string); ok {
				names[id] = strings.TrimSpace(s)
			}
		}
		if len(names) < 2 {
			continue
		}
		if f != nil {
			return nil, "the code shows a style's picture in two ways"
		}
		f = &story.Faces{Pictures: map[string]string{}, Open: func(name string) ([]byte, error) { return open(name, maxPicture) }}
		for _, id := range slices.Sorted(maps.Keys(names)) {
			name := names[id]
			if name != "" && r.name != nil {
				made, err := r.name.RunText(objc.Host{}, name, lang)
				s, ok := made.(string)
				if err != nil || !ok {
					continue
				}
				name = s
			}
			if r.lost && p.eachLanguage(name) {
				continue
			}
			f.Pictures[id] = name
		}
		for _, id := range slices.Sorted(maps.Keys(ids)) {
			if !slices.ContainsFunc(r.standard, func(key string) bool { return isOn(ids[id], key) }) {
				continue
			}
			if s, ok := strings.CutSuffix(id, typingSuffix); ok && f.Pictures[s] != "" {
				id = s
			}
			if f.Default != "" && f.Default != id {
				return nil, "the styles mark two as the one of a line in no style"
			}
			f.Default = id
		}
		if f.Pictures[f.Default] == "" {
			return nil, "the code tells of no style with a picture for a line in none"
		}
	}
	if f == nil {
		return nil, "the code maps no styles to pictures"
	}
	for id, name := range f.Pictures {
		if name == "" {
			continue
		}
		if f.Pictures[id] = p.pictureNamed(name); f.Pictures[id] == "" { // unnamed: a slim copy can lack more of them
			return nil, "the picture of a style is not in the package"
		}
	}
	return f, ""
}

// eachLanguage is whether the asset catalog has versions of the picture
// called name for languages, NAME_XX: the reader's own, with words in it,
// which the code picks from in a way that can't be run (styleFaces).
func (p *pkgApp) eachLanguage(name string) bool {
	p.catalogPicture(name) // reads the catalog
	for n := range p.named {
		if l, ok := strings.CutPrefix(n, name+"_"); ok && len(l) == 2 {
			return true
		}
	}
	return false
}

// isOn is whether the style b has true, or a number but 0, under key.
func isOn(b json.RawMessage, key string) bool {
	var style map[string]any
	if json.Unmarshal(b, &style) != nil {
		return false
	}
	switch v := style[key].(type) {
	case bool:
		return v
	case float64:
		return v != 0
	}
	return false
}

// catalogPicture is the picture called name in the app's asset catalog,
// as a file in it; "" if it has none that can be read.
func (p *pkgApp) catalogPicture(name string) string {
	p.cOnce.Do(func() {
		if p.open == nil {
			return
		}
		b, err := p.open(ipaCatalogFile, maxCatalog)
		if err != nil {
			return
		}
		c, err := assetcar.Read(b)
		if err != nil {
			return
		}
		p.named = map[string]bool{}
		for _, n := range c.Names() {
			p.named[n] = !strings.Contains(n, zipSep) && c.CanRead(n)
		}
	})
	if !p.named[name] {
		return ""
	}
	return ipaCatalogFile + zipSep + name + catalogPictureExt
}

// openCatalogPicture is the picture called name in the asset catalog
// open reads, as a PNG of at most limit bytes.
func openCatalogPicture(open func(string, uint64) ([]byte, error), name string, limit uint64) ([]byte, error) {
	b, err := open(ipaCatalogFile, maxCatalog)
	if err != nil {
		return nil, err
	}
	c, err := assetcar.Read(b)
	if err != nil {
		return nil, err
	}
	m, err := c.Image(name)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := png.Encode(&out, m); err != nil {
		return nil, err
	}
	if uint64(out.Len()) > limit {
		return nil, errPNG
	}
	return out.Bytes(), nil
}
