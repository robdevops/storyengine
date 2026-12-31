package main

import (
	"crypto/sha256"
	"encoding/hex"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/robdevops/storyengine/internal/objc"
	"github.com/robdevops/storyengine/story"
)

// The compiled code of an iPhone app from the App Store is encrypted, so
// the rules an Android app's code gives (appcode.go) can't be read from
// it. For the apps of lostRules they are kept here instead, each name by
// its print alone, and matched with the names the package's story and
// strings file use. The web player has the same list (LOST).

// lostRule is the rules of one app's code: that a choice is only of
// links joined by "|"; the two strings a line of the header is chosen
// from, or the words of a line it puts others in the place of; and the
// checkpoints. Every text is a namePrint's.
type lostRule struct {
	App         string      `json:"app"`         // the app's id
	Name        string      `json:"name"`        // the story variable the header's lines are chosen by, "" if by none
	Value       string      `json:"value"`       // and what it is compared with
	Busy        [2]string   `json:"busy"`        // the busy line's ids: if it is so, and if not
	Waiting     [2]string   `json:"waiting"`     // the reminder's
	Fills       [][2]string `json:"fills"`       // each "$word" of a string with the id of the one put there (appCode.fills)
	Checkpoints [][2]string `json:"checkpoints"` // each label's id with its passage, "" for the start
	Map         *lostMap    `json:"map"`         // its map screen; nil if none is kept
}

// lostMap is what the code of an app's map screen, open from the start,
// sets of its views. A picture with a text in it is a file for each
// language, whose name ends in "-EN" and the like, and is named without.
type lostMap struct {
	Class  string      `json:"-"`      // the screen's class; the web player knows the screen by its views
	Var    string      `json:"var"`    // the story variable, without its "$", that says where somebody is
	Title  [2]string   `json:"title"`  // the view of the title, with the id of its text
	Base   [2]string   `json:"base"`   // the view of the whole map's texts, with its picture
	Here   [2]string   `json:"here"`   // the views of the place's picture, and of its text's
	Places [][2]string `json:"places"` // each value of Var with the place's picture, "" for none
}

var lostRules = []lostRule{{
	App:     "cf62aa4c4783956f",
	Name:    "210741c1f91cadf4",
	Value:   "b5bea41b6c623f7c",
	Busy:    [2]string{"95b8cd6ff090526b", "4f5db6245819c325"},
	Waiting: [2]string{"b2f3ca04e1f02098", "ec02a52a72db518f"},
	Checkpoints: [][2]string{
		{"d51b14bf2b306c59", ""},
		{"63f8c197ac3ceb59", "d443849c2eae5811"},
		{"f773c687c735b8a3", "3f07717a8cb7effe"},
		{"b7067b07bf8d4125", "17223c3366de3cf8"},
	},
}, {
	App:   "af2cf501cd0a6d55",
	Fills: [][2]string{{"30c927237f792abe", "3d4f6b7a58cc8d89"}},
	Checkpoints: [][2]string{
		{"1edd50b60e4372cc", ""},
		{"2587275785fb3463", "270035985fcd7894"},
		{"5561cd07fcb0f9b1", "dbbd379bb430713f"},
		{"0bbcbd95f670d1b6", "27a6a5ac3c184df9"},
		{"c2d8cc0ba0170eeb", "fc16edadfc0793bb"},
	},
	Map: &lostMap{
		Class: "72191f0415fa9ac5",
		Var:   "74fbb2da76064b53",
		Title: [2]string{"42fb2add44fb8a7b", "bd3777bd87e4d2d3"},
		Base:  [2]string{"943ce5240cd15326", "2a2f18f0210cfa7e"},
		Here:  [2]string{"2da5fae3146bf995", "c62106e0d648a65d"},
		Places: [][2]string{
			{"de7a01436fab2d1a", "c0f90b83ce2b6922"},
			{"1f4f4954cb64b172", "58e80364d51ae291"},
			{"66c440a57ab28f76", "805cbb05d24e609d"},
			{"b76419d9ad059fdf", "f03df23c0fa98ef4"},
			{"dd3458ae5fe653c9", "41346b2141721737"},
			{"c7e11cd6357f4179", "c39fb8db36a46ea3"},
			{"049c287ed3e2d554", "25dafe3204912959"},
			{"b24d6d33736ecd56", "ac6a845f4ab53ef9"},
			{"3cbaeb57c64020ee", ""},
		},
	},
}}

// namePrint stands for a name: the first 16 hex digits of its SHA-256.
func namePrint(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:8])
}

// setWordRE is a <<set>> of a story variable to one word.
var setWordRE = regexp.MustCompile(`<<\s*set\s+(\$[A-Za-z_]\w*)\s*(?:=|to\s)\s*["']?(\w+)["']?\s*>>`)

// unread is whether none of c's rules of the story was found.
func (c *appCode) unread() bool {
	return !c.joined && len(c.choices)+len(c.rewinds)+len(c.named) == 0
}

// withLost is app, the code of the iPhone app id, or, if nothing was
// found in it and lostRules has the app, a copy with its rules; only if
// every name of them is one of st's or of strs'. A word to fill that no
// text of strs has is left out: some languages do without it.
func withLost(app *appCode, id string, st *story.Story, strs map[string]string) *appCode {
	if !app.unread() {
		return app
	}
	for _, r := range lostRules {
		if r.App != namePrint(strings.ToLower(id)) {
			continue
		}
		names := map[string]string{}
		for n := range st.Passages {
			names[namePrint(n)] = n
		}
		for n, text := range strs {
			names[namePrint(n)] = n
			if len(r.Fills) > 0 {
				for _, w := range fillRE.FindAllString(text, -1) {
					names[namePrint(w)] = w
				}
			}
		}
		for _, p := range st.Passages {
			for _, m := range setWordRE.FindAllStringSubmatch(p.Body, -1) {
				if namePrint(m[1]) == r.Name && namePrint(m[2]) == r.Value {
					names[r.Name], names[r.Value] = m[1], m[2]
				}
			}
		}
		all := true
		name := func(print string) string {
			all = all && names[print] != ""
			return names[print]
		}
		out := *app
		out.joined = true
		if r.Name != "" {
			for _, ids := range [][2]string{r.Busy, r.Waiting} {
				out.choices = append(out.choices, varChoice{name(r.Name), name(r.Value), name(ids[0]), name(ids[1])})
			}
		}
		for _, f := range r.Fills {
			if names[f[0]] != "" {
				out.fills = append(out.fills, [2]string{names[f[0]], name(f[1])})
			}
		}
		var rw rewindCode
		for _, c := range r.Checkpoints {
			label := name(c[0])
			rw.keys = append(rw.keys, label)
			if c[1] != "" {
				rw.pairs = append(rw.pairs, [2]string{label, name(c[1])})
			}
		}
		out.rewinds = []rewindCode{rw}
		if all {
			return &out
		}
	}
	return app
}

// pictureLangRE is the language at the end of a picture's name.
var pictureLangRE = regexp.MustCompile(`-[A-Z]{2}$`)

// lostMapScreen is the map screen lostRules keeps of p, an iPhone app
// whose code can't be read, with what its own files have of it; nil if it
// keeps none, or a view or picture of it isn't in them. The variable is
// the story's to find (lostMapVar).
func (p *pkgApp) lostMapScreen() *mapScreen {
	for _, r := range lostRules {
		if r.Map == nil || r.App != namePrint(strings.ToLower(p.id)) {
			continue
		}
		for _, to := range p.readIPAScreens() {
			if namePrint(to.Class) != r.Map.Class || to.views.View() == nil {
				continue
			}
			m := &ipaMap{views: to.views, lost: r.Map, names: map[string]string{}}
			m.outlets, _ = to.views.Outlets()
			for f := range m.outlets {
				m.names[namePrint(f)] = f
			}
			p.pictureNamed("a") // reads both lists of names
			for _, names := range []map[string]bool{p.pics, p.named} {
				for n := range names {
					n = strings.TrimPrefix(n, ipaPictures)
					if isIPAPicture(n) {
						n = strings.TrimSuffix(strings.TrimSuffix(strings.TrimSuffix(n, path.Ext(n)), "@2x"), "@3x")
					}
					n = pictureLangRE.ReplaceAllString(n, "")
					m.names[namePrint(n)] = n
				}
			}
			need := []string{r.Map.Title[0], r.Map.Base[0], r.Map.Base[1], r.Map.Here[0], r.Map.Here[1]}
			for _, x := range r.Map.Places {
				if x[1] != "" {
					need = append(need, x[1])
				}
			}
			if slices.ContainsFunc(need, func(x string) bool { return m.names[x] == "" }) {
				return nil
			}
			return &mapScreen{app: p, ios: m, shown: true}
		}
	}
	return nil
}

// withLostVar is ms, or, if it is one lostRules keeps, a copy with its
// variable, as st names it; nil if st sets none.
func (ms *mapScreen) withLostVar(st *story.Story) *mapScreen {
	if ms.ios == nil || ms.ios.lost == nil {
		return ms
	}
	for _, p := range st.Passages {
		for _, m := range setWordRE.FindAllStringSubmatch(p.Body, -1) {
			if n := strings.TrimPrefix(m[1], "$"); namePrint(n) == ms.ios.lost.Var {
				out := *ms
				out.vars = []string{n}
				return &out
			}
		}
	}
	return nil
}

// showLost is showIPA for a map lostRules keeps.
func (m *storyMap) showLost(vars story.Vars) map[string]*objc.Shown {
	ios, r := m.ms.ios, m.ms.ios.lost
	picture := func(print string, texts bool) *objc.Shown {
		n := ios.names[print]
		if texts {
			n += "-" + strings.ToUpper(m.ipaLang)
		}
		if m.ms.app.pictureNamed(n) == "" {
			n = ""
		}
		return &objc.Shown{HasPic: true, Pic: n}
	}
	out := map[string]*objc.Shown{ios.names[r.Base[0]]: picture(r.Base[1], true)}
	for id, text := range m.strings {
		if namePrint(id) == r.Title[1] {
			out[ios.names[r.Title[0]]] = &objc.Shown{HasText: true, Text: text}
		}
	}
	value, _ := host(vars).Get("$" + m.ms.vars[0])
	for _, x := range r.Places {
		if value == "" || namePrint(value) != x[0] {
			continue
		}
		for i, view := range r.Here {
			s := &objc.Shown{}
			if x[1] != "" {
				s = picture(x[1], i == 1)
			}
			s.HasHidden, s.Hidden = true, x[1] == ""
			out[ios.names[view]] = s
		}
	}
	return out
}
