package main

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"maps"
	"math"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/robdevops/storyengine/internal/dexvm"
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
// from, or the words of a line it puts others in the place of; who
// speaks; the checkpoints; and what its code does in the story. Every text is a namePrint's.
type lostRule struct {
	App         string            `json:"app"`         // the app's id
	Name        string            `json:"name"`        // the story variable the header's lines are chosen by, "" if by none
	Value       string            `json:"value"`       // and what it is compared with
	Busy        [2]string         `json:"busy"`        // the busy line's ids: if it is so, and if not
	Waiting     [2]string         `json:"waiting"`     // the reminder's
	Fills       [][2]string       `json:"fills"`       // each "$word" of a string with the id of the one put there (appCode.fills)
	Speakers    [][2]string       `json:"speakers"`    // each speaker's tag with the id of the name, the first the one of a line with none
	Checkpoints [][2]string       `json:"checkpoints"` // each label's id with its passage, "" for the start
	Map         *lostMap          `json:"map"`         // its map screen; nil if none is kept
	Macro       *lostMacro        `json:"macro"`       // the macro its code runs; nil if none
	Picture     *lostRow          `json:"picture"`     // the line it shows as a picture; nil if none
	Faces       bool              `json:"-"`           // whether its list shows the picture a line's style names, by lostStyleFaces, which the web player needs no telling of
	Status      *story.StatusRule `json:"-"`           // the header above a waypoints story, which only the bots show; nil if none is kept
	Dates       []time.Time       `json:"-"`           // the day and time each part of a compiled-ink story starts (appDates), which only the bots can play of such a copy
	Music       [][2]string       `json:"music"`       // each passage a track starts at, with the track's file without its ending, the first of them playing from the start; the web player's alone
}

// lostMacro is a macro <<name n>> that moves a story variable by n of a
// hundred, by less the farther it is from the middle (Run).
type lostMacro struct {
	Name   string `json:"name"`
	Var    string `json:"var"` // without its "$"
	Middle int64  `json:"middle"`
}

// lostRow is the line shown as a picture: the one with Marker, and the
// picture of the first of Of whose test holds.
type lostRow struct {
	Marker string     `json:"marker"`
	Of     []lostTest `json:"of"`
}

// lostTest is whether the story variable Var, or Unset where it holds no
// whole number, is N, or with Least at least N; always, if Var is "".
type lostTest struct {
	Var   string `json:"var"`
	N     int64  `json:"n"`
	Least bool   `json:"least"`
	Unset int64  `json:"unset"`
	Pic   string `json:"pic"`
}

// lostMap is what the code of an app's map screen sets of its views. A picture with a text in it is a file for each
// language, whose name ends in "-EN" and the like, and is named without.
type lostMap struct {
	Class  string      `json:"-"`      // the screen's class; the web player knows the screen by its views
	Var    string      `json:"var"`    // the story variable, without its "$", that says where somebody is
	Title  [2]string   `json:"title"`  // the view of the title, with the id of its text
	Base   [2]string   `json:"base"`   // the view of the whole map's texts, with its picture
	Here   [2]string   `json:"here"`   // the views of the place's picture, and of its text's
	Places [][2]string `json:"places"` // each value of Var with the place's picture, "" for none
	// Of a map that shows where more than one is, in place of Var to
	// Here; it shows nothing until each of them is somewhere. The picture
	// of each is the start of its name, then "-", then Places' part. The
	// places' names are in a list beside the app's code.
	People []lostPerson `json:"people"`
	Both   string       `json:"both"`  // the start of the picture, the first's, of them all in one place
	Until  []string     `json:"until"` // the passages one of which opens the map; none if it is open from the start
}

// lostPerson is one of those a map shows: the story variable that says
// where they are, the id of their name, the views of the place's picture
// and of the text "name: place", and the start of the pictures' names.
type lostPerson struct {
	Var  string `json:"var"`
	Name string `json:"name"`
	Pic  string `json:"pic"`
	Text string `json:"text"`
	Pre  string `json:"pre"`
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
}, {
	App:   "c0226d18f99ba96f",
	Fills: [][2]string{{"30c927237f792abe", "3d4f6b7a58cc8d89"}},
	Speakers: [][2]string{
		{"6e533337bd970a97", "5e77f1314cca3787"},
		{"b1c619553bbff3a2", "3d4f6b7a58cc8d89"},
		{"c44474038d459e40", "640295f0a32e9d83"},
	},
	Checkpoints: [][2]string{
		{"ff36c4157c5b561c", ""},
		{"a2e83c87ec08c2c2", "918fd5a4885cd17b"},
		{"f5f540fef28004a4", "cd08ee8ecc6bcbaf"},
		{"f052c276ef87aa0e", "6fe7cb6076b78dca"},
		{"a65c46212a78f9c3", "a114e34884d647f4"},
		{"a1cea7a972f6dfb4", "760855d4d724a416"},
	},
	Map: &lostMap{
		Class: "efb5109d38c39185",
		People: []lostPerson{
			{"4bf3ce1e57a7d1b6", "3d4f6b7a58cc8d89", "12b5f56edb270752", "e480182d6d4df0af", "b1c619553bbff3a2"},
			{"791ac17e182323dc", "640295f0a32e9d83", "0fb33e5e728a9469", "dcf8da202b3bfa1d", "c44474038d459e40"},
		},
		Both:  "ff7772053abf7d81",
		Until: []string{"683cfeaea8771f3c"},
		Places: [][2]string{
			{"664ed4d600d52fad", "e2920ebee0ff1fc6"},
			{"08d33503ee27d4c1", "08d33503ee27d4c1"},
			{"f23eece213e88448", "fc006dcee34f0fc3"},
			{"49a25f9feefaffec", "02336f00d1712d11"},
			{"6e8e490651b5aa17", "6e8e490651b5aa17"},
			{"e0998e4f80554aca", "a417a05ea77cf9fc"},
			{"dd3458ae5fe653c9", "c0715bad5d488b28"},
			{"9c7cefd14a308941", "9c7cefd14a308941"},
			{"9135dc85a8022b56", "9135dc85a8022b56"},
			{"ba4788b226aa8dc2", "d3698db2beb86b50"},
			{"af6d3fa2b25d4414", "61a9a2818181d30e"},
			{"b24d6d33736ecd56", "baf7fa7ac48e97d1"},
			{"6452979e009ccf78", "e0253e1deb08c4b0"},
			{"eb58b32323bdf309", "eb58b32323bdf309"},
			{"fbc79718210e2cd2", "fbc79718210e2cd2"},
			{"24027c256493e52a", "24027c256493e52a"},
			{"e2920ebee0ff1fc6", "e2920ebee0ff1fc6"},
			{"f593bc9d53045f49", "61a9a2818181d30e"},
			{"74234e98afe7498f", ""},
		},
	},
}, {
	App:   "2e85a9026387435c",
	Faces: true,
}, {
	App:   "dd155f84fef4d806",
	Fills: [][2]string{{"30c927237f792abe", "7f2ba249f9ebac5a"}},
	Checkpoints: [][2]string{
		{"d51b14bf2b306c59", ""},
		{"63f8c197ac3ceb59", "c5220b3c4266890f"},
		{"f773c687c735b8a3", "affc35bd6c6352aa"},
		{"f632747b26d46c1f", "2c70e12b7a0646f9"},
		{"5ff3f4b095be61ec", "306c80736195d3e9"},
	},
	Macro: &lostMacro{"3fb0e9041747f73b", "14272bd361c99906", 50},
	Picture: &lostRow{"9163730e8dd5df52", []lostTest{
		{Var: "ec2cb9846b35aa2a", N: 1, Pic: "168e6c6903894f1d"},
		{Var: "5ddf61f4d52f2559", N: 1, Pic: "5bd2fb5d47e1f810"},
		{Var: "14272bd361c99906", N: 67, Least: true, Unset: 50, Pic: "f4f6ae918e13e9ae"},
		{Var: "14272bd361c99906", N: 34, Least: true, Unset: 50, Pic: "5c7de36dbf399d1a"},
		{Pic: "e2810acf2e87944f"},
	}},
	Music: [][2]string{
		{"37a8eec1ce19687d", "c432b372e0e30267"},
		{"2c70e12b7a0646f9", "0209442e115ad7bc"},
		{"affc35bd6c6352aa", "0209442e115ad7bc"},
		{"c5220b3c4266890f", "0209442e115ad7bc"},
		{"9073267ea7c6fa25", "d4b11c2a2d5c71fb"},
		{"da6780405e099f1a", "dabb053d8433729a"},
		{"2010c948f791a885", "d8bc613b3015b4d7"},
		{"e169ef63918c54be", "2977e64ff7ae9a77"},
		{"f166606da2c166f3", "2977e64ff7ae9a77"},
		{"3037c80f346a83e4", "2977e64ff7ae9a77"},
		{"306c80736195d3e9", "56469d6119aa0054"},
		{"884635ac834022dd", "5e10ecb1de979aea"},
		{"82e35a63ceba37e9", "82e35a63ceba37e9"},
		{"482043a4c50f8def", "82e35a63ceba37e9"},
		{"9b75be5de9e65ce8", "82e35a63ceba37e9"},
	},
}, {
	App: "8f94c10790db242b",
	Status: &story.StatusRule{
		NumberTitle: "1e25949c66dda228", Var: "79631cb1b7b63b6e", Dead: "52c8e02987ccb1b0",
		Hi: 10, DeadLevel: -1, Mul: 14, Add: 60,
		FlagTitle: "bc1f11c63805bc83", On: "3eb405a0f5fceeb7", Off: "8e7f488ba95d69ff",
		Set: []string{"c26da328532fcb88"}, Clear: []string{"51298d9a13698889"},
	},
}, {
	App: "68c39465fe13442a",
	Dates: []time.Time{
		time.Date(2015, 9, 30, 10, 32, 1, 0, time.UTC),
		time.Date(2015, 10, 1, 11, 27, 1, 0, time.UTC),
		time.Date(2016, 3, 4, 9, 25, 0, 0, time.UTC),
	},
}}

// lostDates is the dates lostRules keeps of p, an iPhone app whose code
// holds none that can be read.
func (p *pkgApp) lostDates() []time.Time {
	if p == nil || !p.iphone {
		return nil
	}
	for _, r := range lostRules {
		if r.Dates != nil && r.App == namePrint(strings.ToLower(p.id)) {
			return r.Dates
		}
	}
	return nil
}

// namePrint stands for a name: the first 16 hex digits of its SHA-256.
func namePrint(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:8])
}

// setWordRE is a <<set>> of a story variable to one word.
var setWordRE = regexp.MustCompile(`<<\s*set\s+(\$[A-Za-z_]\w*)\s*(?:=|to\s)\s*["']?(\w+)["']?\s*>>`)

// spokenRE is a tag of a speaker: <<d alice>> or <alice>.
var spokenRE = regexp.MustCompile(`<<\s*d\s+(\w+)\s*>>|<(\w+)>`)

// unread is whether none of c's rules of the story was found.
func (c *appCode) unread() bool {
	return !c.joined && len(c.choices)+len(c.rewinds)+len(c.named) == 0
}

// withLost is app, the code of the iPhone app id, or, if nothing was
// found in it and lostRules has the app, a copy with its rules; only if
// every name of them is one of st's or of strs'. The tag of a speaker the
// story never names is the end of the name's id. A word to fill that no
// text of strs has is left out: some languages do without it.
func withLost(app *appCode, id string, st *story.Story, strs map[string]string) *appCode {
	if !app.unread() {
		return app
	}
	for _, r := range lostRules {
		if r.App != namePrint(strings.ToLower(id)) || r.Checkpoints == nil {
			continue
		}
		names := map[string]string{}
		for n := range st.Passages {
			names[namePrint(n)] = n
		}
		for n, text := range strs {
			names[namePrint(n)] = n
			if at := strings.LastIndex(n, "_"); len(r.Speakers) > 0 && names[namePrint(n[at+1:])] == "" {
				names[namePrint(n[at+1:])] = n[at+1:]
			}
			if len(r.Fills) > 0 {
				for _, w := range fillRE.FindAllString(text, -1) {
					names[namePrint(w)] = w
				}
			}
		}
		for _, p := range st.Passages {
			if len(r.Speakers) > 0 {
				for _, m := range spokenRE.FindAllStringSubmatch(p.Body, -1) {
					tag := strings.ToLower(m[1] + m[2])
					names[namePrint(tag)] = tag
				}
			}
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
		var sp [][2]string
		for _, s := range r.Speakers {
			sp = append(sp, [2]string{name(s[0]), name(s[1])})
		}
		if sp != nil {
			out.named, out.untold = [][][2]string{sp}, sp[0][0]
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

// lostStatus is the header lostRules keeps of the app of v, a waypoints
// story whose code can't be read, each name one the story, its engine or
// its strings file has; nil if there is none.
func (v variant) lostStatus() *story.StatusRule {
	if !v.app.iphone || v.app.get().status.rule != nil {
		return nil
	}
	for _, r := range lostRules {
		if r.Status == nil || r.App != namePrint(strings.ToLower(v.app.id)) {
			continue
		}
		names := map[string]string{}
		for _, b := range [][]byte{v.small(v.waypoints), v.small(v.engine), v.small(v.strs)} {
			for _, w := range wordRE.FindAll(b, -1) {
				names[string(w)] = ""
			}
		}
		for _, w := range slices.Collect(maps.Keys(names)) {
			names[namePrint(w)] = w
		}
		s, all := *r.Status, true
		name := func(print string) string {
			all = all && names[print] != ""
			return names[print]
		}
		for _, p := range []*string{&s.NumberTitle, &s.Var, &s.Dead, &s.FlagTitle, &s.On, &s.Off} {
			*p = name(*p)
		}
		s.Set, s.Clear = slices.Clone(s.Set), slices.Clone(s.Clear)
		for _, l := range [][]string{s.Set, s.Clear} {
			for i := range l {
				l[i] = name(l[i])
			}
		}
		if all {
			return &s
		}
	}
	return nil
}

// wordRE is a word that can be a name of a story's.
var wordRE = regexp.MustCompile(`[A-Za-z_]\w*`)

// wholeVar is the whole number the story variable name holds, if it does.
func wholeVar(h dexvm.Host, name string) (int64, bool) {
	s, _ := h.Get("$" + name)
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, false
	}
	return n, true
}

// Run moves the variable by the macro's number. The part of it that
// counts is all in the middle, none 0 or twice the middle away; away from
// the middle what is moved is rounded down, back to it up and one more.
// The numbers are 32-bit, as the app's: what they round to tells.
func (m lostMacro) Run(h dexvm.Host, args ...any) (any, error) {
	n, ok := args[0].(int)
	at, _ := wholeVar(h, m.Var)
	was := at
	if far := at - m.Middle; ok && max(at, -at) < 1<<31 && max(n, -n) < 1<<31 {
		share := 1 - float32(math.Abs(float64(float32(float32(far)*2)/float32(2*m.Middle))))
		by := float64(float32(share * float32(n)))
		switch {
		case int64(n)*far > 0:
			at += int64(math.Floor(by))
		case n > 0:
			at += int64(math.Ceil(by)) + 1
		default:
			at += int64(math.Ceil(by)) - 1
		}
		if at != was { // (one the story hasn't set stays so)
			h.Set("$"+m.Var, strconv.FormatInt(at, 10))
		}
		return nil, nil
	}
	return nil, errors.New("the number is out of range")
}

// Run gives the name of the picture the row shows.
func (r lostRow) Run(h dexvm.Host, _ ...any) (any, error) {
	for _, t := range r.Of {
		n, ok := wholeVar(h, t.Var)
		if !ok {
			n = t.Unset
		}
		if t.Var == "" || n == t.N || t.Least && n > t.N {
			return t.Pic, nil
		}
	}
	return "", nil
}

// lostCode is code, that of the app p, or, if it has neither a macro nor a
// picture row and lostRules has some for p, a copy with those whose every
// name is one of st's or a picture of p's.
func lostCode(code *appCode, p *pkgApp, st *story.Story) *appCode {
	if p == nil || !p.iphone || code != nil && len(code.macros)+len(code.pics) > 0 {
		return code
	}
	for _, r := range lostRules {
		if r.App != namePrint(strings.ToLower(p.id)) || r.Macro == nil && r.Picture == nil {
			continue
		}
		vars, macros, lines, pics := map[string]string{}, map[string]string{}, map[string]string{}, p.pictureNames()
		for _, x := range st.Passages {
			for _, m := range storyVarRE.FindAllStringSubmatch(x.Body, -1) {
				vars[m[1]] = ""
			}
			for _, m := range macroNumberRE.FindAllStringSubmatch(x.Body, -1) {
				macros[m[1]] = ""
			}
			for line := range strings.SplitSeq(x.Body, "\n") {
				if line = strings.TrimSpace(line); len(line) < 100 {
					lines[line] = ""
				}
			}
		}
		for _, m := range []map[string]string{vars, macros, lines} {
			for _, n := range slices.Collect(maps.Keys(m)) {
				m[namePrint(n)] = n
			}
		}
		out := appCode{}
		if code != nil {
			out = *code
		}
		if m := r.Macro; m != nil && macros[m.Name] != "" && vars[m.Var] != "" {
			out.macros = []codeMacro{{name: strings.ToLower(macros[m.Name]), prog: lostMacro{Var: vars[m.Var], Middle: m.Middle}}}
		}
		if x := r.Picture; x != nil && lines[x.Marker] != "" {
			row, all := lostRow{}, true
			cp := codePicture{marker: lines[x.Marker]}
			for _, t := range x.Of {
				all = all && pics[t.Pic] != "" && (t.Var == "" || vars[t.Var] != "")
				t.Var, t.Pic = vars[t.Var], pics[t.Pic]
				row.Of, cp.names = append(row.Of, t), append(cp.names, t.Pic)
			}
			if cp.prog = row; all {
				out.pics = []codePicture{cp}
			}
		}
		return &out
	}
	return code
}

// storyVarRE is a story variable; macroNumberRE a macro of one number.
var (
	storyVarRE    = regexp.MustCompile(`\$([A-Za-z_]\w*)`)
	macroNumberRE = regexp.MustCompile(`<<\s*(\w+)\s+[+-]?\d+\s*>>`)
)

// pictureNames is the name of each of p's pictures, without its ending,
// by its print.
func (p *pkgApp) pictureNames() map[string]string {
	out := map[string]string{}
	p.pictureNamed("a")   // reads the names of the files
	p.catalogPicture("a") // and of the catalog
	for _, names := range []map[string]bool{p.pics, p.named} {
		for n := range names {
			n = strings.TrimPrefix(n, ipaPictures)
			if isIPAPicture(n) {
				n = strings.TrimSuffix(strings.TrimSuffix(strings.TrimSuffix(n, path.Ext(n)), "@2x"), "@3x")
			}
			out[namePrint(n)] = n
		}
	}
	return out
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
			for _, n := range p.pictureNames() {
				if r.Map.People != nil {
					pre, place, _ := strings.Cut(n, "-")
					m.names[namePrint(pre)], m.names[namePrint(place)] = pre, place
					continue
				}
				n = pictureLangRE.ReplaceAllString(n, "")
				m.names[namePrint(n)] = n
			}
			need := []string{r.Map.Title[0], r.Map.Base[0], r.Map.Base[1], r.Map.Here[0], r.Map.Here[1]}
			if r.Map.People != nil {
				need = []string{r.Map.Both}
			}
			for _, x := range r.Map.People {
				need = append(need, x.Pic, x.Text, x.Pre)
			}
			for _, x := range r.Map.Places {
				if x[1] != "" {
					need = append(need, x[1])
				}
			}
			if slices.ContainsFunc(need, func(x string) bool { return m.names[x] == "" }) {
				return nil
			}
			if r.Map.People != nil {
				if m.rooms = roomsOf(r.Map, p.pairs); m.rooms == nil {
					return nil
				}
			}
			return &mapScreen{app: p, ios: m, shown: true, until: r.Map.Until}
		}
	}
	return nil
}

// roomsOf is the name of each value of r's places, from the first of
// lists that has them all; nil if none does.
func roomsOf(r *lostMap, lists [][][2]string) map[string]string {
	for _, list := range lists {
		rooms, prints := map[string]string{}, map[string]bool{}
		for _, x := range list {
			rooms[x[0]], prints[namePrint(x[0])] = x[1], true
		}
		if !slices.ContainsFunc(r.Places, func(x [2]string) bool { return !prints[x[0]] }) {
			return rooms
		}
	}
	return nil
}

// withLostVar is ms, or, if it is one lostRules keeps, a copy with its
// variables, and the passages it waits for, as st names them; nil if st
// doesn't set them all.
func (ms *mapScreen) withLostVar(st *story.Story) *mapScreen {
	if ms.ios == nil || ms.ios.lost == nil {
		return ms
	}
	vars := []string{ms.ios.lost.Var}
	if ms.ios.lost.People != nil {
		vars = nil
	}
	for _, x := range ms.ios.lost.People {
		vars = append(vars, x.Var)
	}
	names := map[string]string{}
	for _, p := range st.Passages {
		names[namePrint(p.Name)] = p.Name
	}
	out := *ms
	out.until = slices.Clone(ms.until)
	for i, x := range out.until {
		out.until[i] = cmp.Or(names[x], x) // (one that is no passage never opens it)
	}
	clear(names)
	for _, p := range st.Passages {
		for _, m := range setWordRE.FindAllStringSubmatch(p.Body, -1) {
			n := strings.TrimPrefix(m[1], "$")
			names[namePrint(n)] = n
		}
	}
	out.vars = make([]string, len(vars))
	for i, x := range vars {
		if out.vars[i] = names[x]; out.vars[i] == "" {
			return nil
		}
	}
	return &out
}

// showLost is showIPA for a map lostRules keeps.
func (m *storyMap) showLost(vars story.Vars) map[string]*objc.Shown {
	ios, r := m.ms.ios, m.ms.ios.lost
	if r.People != nil {
		return m.showPeople(vars)
	}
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

// showPeople is showLost for a map of more than one person: nothing set if
// one of them is nowhere it knows.
func (m *storyMap) showPeople(vars story.Vars) map[string]*objc.Shown {
	ios, r := m.ms.ios, m.ms.ios.lost
	out := map[string]*objc.Shown{}
	name := func(print string) string {
		for id, text := range m.strings {
			if namePrint(id) == print {
				return text
			}
		}
		return ""
	}
	pics, together := make([]string, len(r.People)), true
	for i, x := range r.People {
		value, _ := host(vars).Get("$" + m.ms.vars[i])
		at := slices.IndexFunc(r.Places, func(p [2]string) bool { return value != "" && p[0] == namePrint(value) })
		if at < 0 {
			return map[string]*objc.Shown{}
		}
		pics[i] = r.Places[at][1]
		together = together && pics[i] == pics[0]
		out[ios.names[x.Text]] = &objc.Shown{HasText: true, Text: name(x.Name) + ": " + ios.rooms[value]}
	}
	for i, x := range r.People {
		s := &objc.Shown{HasHidden: i > 0, Hidden: i > 0 && together}
		if !s.Hidden {
			pre := x.Pre
			if together {
				pre = r.Both
			}
			if n := ios.names[pre] + "-" + ios.names[pics[i]]; m.ms.app.pictureNamed(n) != "" {
				s.Pic = n
			}
			s.HasPic = true
		}
		out[ios.names[x.Pic]] = s
	}
	return out
}
