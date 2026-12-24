package inkchat

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/robdevops/storyengine/internal/ink"
)

// Options are what Learn and New read besides the ink. Learn reads Lang,
// Strings, Pictures and Voices; New reads Track, Kept, Conf and Log (and
// the rest when it learns the host itself).
type Options struct {
	// Lang is the variant's language, which names its voice folder.
	Lang string
	// Assets is the language of the package's clips and pictures a
	// translation is played with, "" for Lang.
	Assets string
	// Strings is the variant's strings table (key to text), or nil.
	Strings map[string]string
	// Pictures and Voices index the package's textures and clips.
	Pictures PictureIndex
	Voices   VoiceIndex
	// Title is the story's title, shown with its title screen.
	Title string
	// Dates are the dates and times the app's code holds, in any order:
	// one for each part, they are when each starts.
	Dates []time.Time

	// Track is the place global whose changes make the journey (main's
	// PLACEVAR), "" for none.
	Track string
	// Kept are the globals a play keeps across plays (Turn.Vars).
	Kept []string
	// Conf is a stored Engine.Conf: New takes its findings and skips
	// detection.
	Conf []byte
	// Log, if set, is told the kind of each error end a Step meets
	// ("ranout", "error"), with no story text.
	Log func(kind string)
}

// The learning thresholds (plan2 §3.2-3.3, §6): shape tests with wide
// margins over the measured values.
const (
	prefixedShare = 0.50 // prefixed lines among message lines, for a convention
	speakerShare  = 0.01 // lines a speaker token covers to count
	minUses       = 5    // lines a head starts to be a directive
	shapeShare    = 0.95 // uses that fit one shape
	resolveShare  = 0.90 // picture or voice uses that resolve
	anchorShare   = 0.05 // uses a place holds to anchor the head there
)

// head is a learned directive head.
type head struct {
	Class  Kind  `json:"class"`
	Places Place `json:"places"`
}

// Counts are the learned facts as numbers only: no line text, head word or
// name. Derived formats them.
type Counts struct {
	Convention    bool  `json:"convention"`
	Speakers      int   `json:"speakers"`       // prefix tokens covering ≥ 1% of message lines
	SpeakerLines  []int `json:"speaker_lines"`  // their line counts, most first
	MessageLines  int   `json:"message_lines"`  // static story lines that are not directive candidates
	TexterLines   int   `json:"texter_lines"`   // lines with TEXTER's prefix
	PlayerLines   int   `json:"player_lines"`   // every other message line
	Unprefixed    int   `json:"unprefixed"`     // message lines with no prefix
	UnprefixedCue int   `json:"unprefixed_cue"` // of those, the first line after a choice

	Heads map[string]int `json:"heads"` // class name → heads
	Uses  map[string]int `json:"uses"`  // class name → uses read as that class

	Misfit       int `json:"misfit"`        // uses of a directive head that fit no shape
	OffAnchor    int `json:"off_anchor"`    // uses outside their head's anchoring
	Rejected     int `json:"rejected"`      // heads of ≥ 5 lines with no shape agreement
	RejectedUses int `json:"rejected_uses"` // their uses

	StatusWords int    `json:"status_words"`
	BusySource  string `json:"busy_source"`
	BusySilent  int    `json:"busy_silent"`  // status waits that post no line
	BusyNewline int    `json:"busy_newline"` // status texts dropped for a newline

	PicResolved  int `json:"pic_resolved"`  // distinct picture names resolved
	PicComposite int `json:"pic_composite"` // of those, composites
	PicVariant   int `json:"pic_variant"`   // of those, single-variant picks
	PicAmbiguous int `json:"pic_ambiguous"` // dropped: several variants, no base
	PicDropped   int `json:"pic_dropped"`   // dropped: nothing matches

	VoiceResolved int `json:"voice_resolved"` // distinct voice ids resolved
	VoiceOther    int `json:"voice_other"`    // of those, from another language
	VoiceDropped  int `json:"voice_dropped"`

	Menus         int `json:"menus"`          // choice sets
	UnstableMenus int `json:"unstable_menus"` // where a choice reaches a wait or clock line first
	CutMenus      int `json:"cut_menus"`      // of those, where a choice's walk ran out of budget
}

// hostData is everything Learn finds, kept whole so that a host can be
// stored and rebuilt with no relearning.
type hostData struct {
	Convention  bool              `json:"convention"`
	Tag         string            `json:"tag"`
	Tokens      []string          `json:"tokens"` // speaker tokens, most lines first
	Heads       map[string]*head  `json:"heads"`
	Status      []string          `json:"status"`
	Busy        []string          `json:"busy"`
	Lang        string            `json:"lang"`
	Assets      string            `json:"assets,omitempty"` // Options.Assets
	Pictures    PictureIndex      `json:"pictures"`
	Voices      VoiceIndex        `json:"voices"`
	FolderScore map[string]int    `json:"folder_score"`
	Unstable    map[string]bool   `json:"unstable"`
	Counts      Counts            `json:"counts"`
	Rejected    map[string]string `json:"rejected"`             // head → why, for check -vv
	Dates       []time.Time       `json:"dates,omitempty"`      // each part's start, in play order
	Months      []string          `json:"months,omitempty"`     // the month names of the strings table
	Cards       [][]Card          `json:"cards,omitempty"`      // the app's screens before each part
	CardsFrom   []string          `json:"cards_from,omitempty"` // the textures they were chosen from
}

// Host is the learned reading of a variant's lines. It is read-only once
// learned, so it is safe for concurrent use.
type Host struct {
	d        hostData
	variants map[string][]string
}

// staticLine is a "^text" token that starts a line, or a choice's text.
type staticLine struct {
	text        string
	choice      bool // a choice's text
	afterChoice bool // the first line of a choice's body
}

// use is one directive candidate in the static text.
type use struct {
	head, arg string
	place     Place
	texter    bool
}

// Learn reads a variant's ink parts and options into a Host.
func Learn(parts []*ink.Program, opt Options) (*Host, error) {
	if len(parts) == 0 {
		return nil, errors.New("inkchat: no ink parts")
	}
	h := &Host{d: hostData{
		Lang:     opt.Lang,
		Assets:   opt.Assets,
		Pictures: opt.Pictures,
		Voices:   opt.Voices,
		Heads:    map[string]*head{},
		Unstable: map[string]bool{},
		Rejected: map[string]string{},
		Dates:    startDates(opt.Dates, len(parts)),
		Months:   monthNames(opt.Strings),
	}}
	h.d.Cards, h.d.CardsFrom = cardsOf(opt, len(parts))
	if h.d.Pictures == nil {
		h.d.Pictures = PictureIndex{}
	}
	if h.d.Voices == nil {
		h.d.Voices = VoiceIndex{}
	}
	h.prepare()
	var lines []staticLine
	for _, p := range parts {
		if p == nil || p.Root == nil {
			return nil, errors.New("inkchat: an ink part is empty")
		}
		sc := &scanner{}
		sc.container(p.Root, true, false)
		lines = append(lines, sc.lines...)
	}
	h.learnSpeakers(lines)
	uses := h.candidates(lines)
	h.learnHeads(uses)
	h.learnStatus(uses, opt.Strings)
	h.countAssets(uses)
	for i, p := range parts {
		h.learnMenus(i, p)
	}
	return h, nil
}

// prepare builds what is derived from the stored data.
func (h *Host) prepare() { h.variants = variantsOf(h.d.Pictures) }

// MarshalJSON stores everything learned.
func (h *Host) MarshalJSON() ([]byte, error) { return json.Marshal(h.d) }

// UnmarshalJSON rebuilds a stored host.
func (h *Host) UnmarshalJSON(b []byte) error {
	var d hostData
	if err := json.Unmarshal(b, &d); err != nil {
		return err
	}
	if d.Heads == nil || d.Pictures == nil || d.Voices == nil {
		return errors.New("inkchat: stored host is incomplete")
	}
	for k, v := range d.Heads {
		if v == nil {
			return fmt.Errorf("inkchat: stored head %q is empty", k)
		}
	}
	h.d = d
	h.prepare()
	return nil
}

// scanner collects a program's static lines and choice texts.
type scanner struct {
	lines []staticLine
	// nl is set by a newline that started a line, and cleared by anything
	// that goes into the line: a "<>" glue seen while it is set joins the
	// coming text to the line before.
	nl bool
}

// fresh reports whether a named-only child n of c starts a new flow (a
// knot, stitch, choice body, gather or choice start content), rather than
// being a branch reached from inside c.
func fresh(c, n *ink.Object) bool {
	return c.Parent == nil || c.Parent.Parent == nil ||
		strings.HasPrefix(n.Name, "c-") || strings.HasPrefix(n.Name, "g-") ||
		n.Name == "c" || n.Name == "s"
}

// container scans c's content in order. atStart says whether the flow
// entering c is at the start of a line, and first whether the first line
// still to come is the first after a choice. It returns both as they are
// at c's end.
func (sc *scanner) container(c *ink.Object, atStart, first bool) (bool, bool) {
	branch := atStart
	var inStr, inTag, glued, haveBuf bool
	var buf strings.Builder
	for _, o := range c.Content {
		switch o.Kind {
		case ink.KCmd:
			switch o.Text {
			case "ev":
				buf.Reset()
				haveBuf = false
			case "str":
				inStr = true
			case "/str":
				inStr = false
			case "#":
				inTag = true
			case "/#":
				inTag = false
			case "out":
				if !inStr && !inTag {
					atStart, first, glued, sc.nl = false, false, false, false
				}
			case "done", "end":
				atStart, sc.nl = true, false
			}
		case ink.KText:
			switch {
			case inTag:
			case inStr:
				buf.WriteString(o.Text)
				haveBuf = true
			case strings.TrimSpace(o.Text) == "":
			default:
				if atStart {
					sc.lines = append(sc.lines, staticLine{text: Clean(o.Text), afterChoice: first})
				}
				atStart, first, glued, sc.nl = false, false, false, false
			}
		case ink.KNewline:
			if !glued && !inStr {
				atStart, sc.nl = true, true
			}
			glued = false
		case ink.KGlue:
			// A glue joins a line to the next through the newline right
			// after it. A "<>" right after a newline takes that newline
			// back, so the text after it goes on the line before. A right
			// glue before a block at a line's start leaves the start alone
			// (rep-ink: dropping glue changes no line in the measured data).
			if o.Glue == ink.GlueBi && atStart && sc.nl && !inStr && !inTag {
				atStart = false
			}
			glued, sc.nl = true, false
		case ink.KAssign, ink.KNative:
			buf.Reset()
			haveBuf = false
		case ink.KDivert:
			sc.nl = false
			switch {
			case o.Cond:
				branch = atStart
			case o.Var:
				atStart = true
			default:
				t, err := ink.ResolvePath(o, o.Target)
				if err == nil && t.Kind == ink.KContainer && t.Name == "s" {
					if inStr {
						for _, x := range t.Content {
							if x.Kind == ink.KText {
								buf.WriteString(x.Text)
								haveBuf = true
							}
						}
					} else {
						// The choice's start content: its line goes on here.
						atStart, first = false, false
					}
					continue
				}
				atStart = true
			}
		case ink.KChoice:
			if haveBuf {
				if t := Clean(buf.String()); t != "" {
					sc.lines = append(sc.lines, staticLine{text: t, choice: true})
				}
			}
			buf.Reset()
			haveBuf = false
			atStart, sc.nl = true, false
		case ink.KContainer:
			if inStr || inTag {
				continue
			}
			atStart, first = sc.container(o, atStart, first)
		}
	}
	for _, n := range c.NamedOnly {
		if c.Parent == nil && n.Name == ink.GlobalDeclName {
			continue
		}
		sc.nl = false
		if fresh(c, n) {
			body := strings.HasPrefix(n.Name, "c-") || n.Name == "c" || n.Name == "s"
			sc.container(n, true, body)
		} else {
			sc.container(n, branch, false)
		}
	}
	return atStart, first
}

// learnSpeakers finds the speaker convention (plan2 §3.2).
func (h *Host) learnSpeakers(lines []staticLine) {
	tokens := map[string]int{}
	msgs, prefixed := 0, 0
	for _, l := range lines {
		if l.choice || headRe.MatchString(l.text) {
			continue
		}
		msgs++
		if m := prefixRe.FindStringSubmatch(l.text); m != nil {
			prefixed++
			tokens[m[1]]++
		}
	}
	c := &h.d.Counts
	c.MessageLines = msgs
	var big []string
	for t, n := range tokens {
		if float64(n) >= speakerShare*float64(msgs) {
			big = append(big, t)
		}
	}
	sort.Slice(big, func(i, j int) bool {
		if tokens[big[i]] != tokens[big[j]] {
			return tokens[big[i]] > tokens[big[j]]
		}
		return big[i] < big[j]
	})
	c.Speakers = len(big)
	c.SpeakerLines = nil
	for _, t := range big {
		c.SpeakerLines = append(c.SpeakerLines, tokens[t])
	}
	h.d.Tokens = big
	if msgs == 0 || float64(prefixed) < prefixedShare*float64(msgs) ||
		len(big) < 2 || len(big) > 3 || tokens[big[0]] == tokens[big[1]] {
		return
	}
	h.d.Convention, c.Convention = true, true
	h.d.Tag = big[0]
	for _, l := range lines {
		if l.choice || headRe.MatchString(l.text) {
			continue
		}
		tok, _ := h.split(l.text)
		switch {
		case tok == h.d.Tag:
			c.TexterLines++
		default:
			c.PlayerLines++
		}
		if tok == "" {
			c.Unprefixed++
			if l.afterChoice {
				c.UnprefixedCue++
			}
		}
	}
}

// candidates lists the directive candidates of the static text, in order.
func (h *Host) candidates(lines []staticLine) []use {
	var us []use
	for _, l := range lines {
		body, place, texter := l.text, InChoice, false
		if !l.choice {
			var tok string
			tok, body = h.split(l.text)
			place, texter = Raw, false
			if tok != "" {
				place, texter = Prefixed, tok == h.d.Tag
			}
		}
		if m := headRe.FindStringSubmatch(body); m != nil {
			us = append(us, use{head: m[1], arg: m[2], place: place, texter: texter})
		}
	}
	return us
}

// shapes are the directive classes in the order they are tried.
var shapes = []Kind{KindWait, KindClock, KindPicture, KindAudio, KindTyping, KindCue}

// fits reports whether arg has the argument shape of class k (resolution
// aside).
func fits(k Kind, arg string) bool {
	switch k {
	case KindWait:
		_, _, ok := parseWait(arg)
		return ok
	case KindClock:
		_, ok := parseClock(arg)
		return ok
	case KindPicture, KindAudio:
		return tokenRe.MatchString(arg)
	case KindTyping:
		return intRe.MatchString(arg)
	case KindCue:
		return cueRe.MatchString(arg)
	}
	return false
}

// learnHeads decides each head's class and anchoring (plan2 §3.3).
func (h *Host) learnHeads(uses []use) {
	byHead := map[string][]use{}
	var order []string
	for _, u := range uses {
		if byHead[u.head] == nil {
			order = append(order, u.head)
		}
		byHead[u.head] = append(byHead[u.head], u)
	}
	c := &h.d.Counts
	c.Heads, c.Uses = map[string]int{}, map[string]int{}
	for _, name := range order {
		us := byHead[name]
		if len(us) < minUses {
			continue
		}
		k, ok := h.shapeOf(us)
		if !ok {
			c.Rejected++
			c.RejectedUses += len(us)
			h.d.Rejected[name] = "no shape"
			continue
		}
		at := map[Place]int{}
		for _, u := range us {
			at[u.place]++
		}
		var places Place
		for p, n := range at {
			if float64(n) >= anchorShare*float64(len(us)) {
				places |= p
			}
		}
		h.d.Heads[name] = &head{Class: k, Places: places}
		c.Heads[k.String()]++
		for _, u := range us {
			switch {
			case !fits(k, u.arg):
				c.Misfit++
			case places&u.place == 0:
				c.OffAnchor++
			default:
				c.Uses[k.String()]++
			}
		}
	}
}

// shapeOf finds the first class whose shape ≥ 95% of a head's uses fit,
// with the extra test some classes have.
func (h *Host) shapeOf(us []use) (Kind, bool) {
	n := float64(len(us))
	for _, k := range shapes {
		var fit []use
		for _, u := range us {
			if fits(k, u.arg) {
				fit = append(fit, u)
			}
		}
		if float64(len(fit)) < shapeShare*n {
			continue
		}
		switch k {
		case KindPicture, KindAudio:
			ok := 0
			for _, u := range fit {
				if k == KindPicture && h.resolvePicture(u.arg).asset != "" {
					ok++
				} else if k == KindAudio {
					if _, _, r := h.resolveVoice(u.arg); r {
						ok++
					}
				}
			}
			if float64(ok) < resolveShare*float64(len(fit)) {
				continue
			}
		case KindTyping:
			t := 0
			for _, u := range us {
				if u.place == Prefixed && u.texter {
					t++
				}
			}
			if float64(t) < shapeShare*n {
				continue
			}
		}
		return k, true
	}
	return 0, false
}

// live lists the uses read as directives: their head is one, they fit its
// shape and stand in an anchored place.
func (h *Host) live(uses []use, k Kind) []use {
	var out []use
	for _, u := range uses {
		if hd := h.d.Heads[u.head]; hd != nil && hd.Class == k && hd.Places&u.place != 0 && fits(k, u.arg) {
			out = append(out, u)
		}
	}
	return out
}

// learnStatus indexes the status words in order of first use and finds
// their busy text.
func (h *Host) learnStatus(uses []use, strs map[string]string) {
	seen := map[string]bool{}
	waits := h.live(uses, KindWait)
	for _, u := range waits {
		if _, w, _ := parseWait(u.arg); w != "" && !seen[w] {
			seen[w] = true
			h.d.Status = append(h.d.Status, w)
		}
	}
	c := &h.d.Counts
	c.StatusWords = len(h.d.Status)
	h.d.Busy, c.BusySource, c.BusyNewline = busyTexts(strs, h.d.Status)
	for _, u := range waits {
		if _, w, _ := parseWait(u.arg); w != "" {
			for i, s := range h.d.Status {
				if s == w && h.d.Busy[i] == "" {
					c.BusySilent++
				}
			}
		}
	}
}

// countAssets sets the majority folders and counts how the distinct
// picture and voice names resolve.
func (h *Host) countAssets(uses []use) {
	pics := map[string]bool{}
	for _, u := range h.live(uses, KindPicture) {
		pics[pictureKey(u.arg)] = true
	}
	// The majority folder (plan2 §3.7): first every folder holding a
	// name's exact base, then, by those scores, the folders that names
	// resolved as variants or composites come from.
	score := map[string]int{}
	credit := func(es []PictureEntry, to map[string]int) {
		folders := map[string]bool{}
		for _, e := range es {
			folders[e.Folder] = true
		}
		for f := range folders {
			to[f]++
		}
	}
	for name := range pics {
		credit(h.d.Pictures[name], score)
	}
	h.d.FolderScore = score
	more := map[string]int{}
	for name := range pics {
		if len(h.d.Pictures[name]) > 0 {
			continue
		}
		for _, f := range h.resolvePicture(name).folders {
			more[f]++
		}
	}
	for f, n := range more {
		score[f] += n
	}
	c := &h.d.Counts
	for name := range pics {
		switch h.resolvePicture(name).how {
		case resExact:
			c.PicResolved++
		case resComposite:
			c.PicResolved++
			c.PicComposite++
		case resVariant:
			c.PicResolved++
			c.PicVariant++
		case resAmbiguous:
			c.PicAmbiguous++
		default:
			c.PicDropped++
		}
	}
	voices := map[string]bool{}
	for _, u := range h.live(uses, KindAudio) {
		voices[strings.ToLower(u.arg)] = true
	}
	for id := range voices {
		_, other, ok := h.resolveVoice(id)
		switch {
		case !ok:
			c.VoiceDropped++
		case other:
			c.VoiceResolved++
			c.VoiceOther++
		default:
			c.VoiceResolved++
		}
	}
}

// learnMenus checks each choice set of a part for a stable day: no choice
// reaches a wait or clock line before its first posting line.
func (h *Host) learnMenus(part int, p *ink.Program) {
	menus := map[*ink.Object]bool{}
	cut := map[*ink.Object]bool{}
	p.Root.Walk(func(o *ink.Object) bool {
		if o.Kind != ink.KChoice {
			return true
		}
		bad, short := h.reachesTimed(o)
		if bad {
			h.d.Unstable[strconv.Itoa(part)+":"+o.Path()] = true
		}
		menus[o.Parent] = menus[o.Parent] || bad
		cut[o.Parent] = cut[o.Parent] || short
		return true
	})
	c := &h.d.Counts
	for m, bad := range menus {
		c.Menus++
		if bad {
			c.UnstableMenus++
		}
		if cut[m] {
			c.CutMenus++
		}
	}
}

// flowBudget bounds the static walk from one choice: an engineering limit
// on objects visited, far above any choice body's length. It is a
// variable so that a test can lower it.
var flowBudget = 100000

// reachesTimed follows every static path from a choice point's target
// until its first posting line, and reports whether one meets a wait or
// clock line first. Diverts are followed (a variable divert through the
// divert target last assigned to it on that path); conditionals and calls
// fork; a choice point, end, done or loop ends a path. A walk that runs
// out of budget reports the choice as reaching one (cut is set): a mark
// kept on the turn after the choice is the safe side.
func (h *Host) reachesTimed(cp *ink.Object) (timed, cut bool) {
	t, err := ink.ResolvePath(cp, cp.Target)
	if err != nil {
		return false, false
	}
	budget := flowBudget
	seen := map[*ink.Object]bool{}
	type pos struct {
		c    *ink.Object
		i    int
		vars map[string]string
	}
	enter := func(o *ink.Object, vars map[string]string) (pos, bool) {
		if o == nil || seen[o] {
			return pos{}, false
		}
		seen[o] = true
		if o.Kind == ink.KContainer {
			return pos{o, 0, vars}, true
		}
		if o.Parent == nil || o.Index < 0 {
			return pos{}, false
		}
		return pos{o.Parent, o.Index, vars}, true
	}
	start, ok := enter(t, map[string]string{})
	if !ok {
		return false, false
	}
	stack := []pos{start}
	for len(stack) > 0 && budget > 0 {
		at := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		c, i, vars := at.c, at.i, at.vars
		var inStr, inTag bool
		var lastTarget string
	path:
		for budget > 0 {
			budget--
			if i >= len(c.Content) {
				if c.Parent == nil || c.Index < 0 {
					break
				}
				c, i = c.Parent, c.Index+1
				inStr, inTag = false, false
				continue
			}
			o := c.Content[i]
			i++
			switch o.Kind {
			case ink.KContainer:
				if !inStr && !inTag {
					c, i = o, 0
				}
			case ink.KCmd:
				switch o.Text {
				case "str":
					inStr = true
				case "/str":
					inStr = false
				case "#":
					inTag = true
				case "/#":
					inTag = false
				case "out":
					if !inStr && !inTag {
						break path // dynamic text: a posting line
					}
				case "done", "end":
					break path
				}
			case ink.KText:
				if inStr || inTag || strings.TrimSpace(o.Text) == "" {
					continue
				}
				switch cl := h.Classify(o.Text, Raw, true); {
				case cl.Kind == KindWait || cl.Kind == KindClock:
					return true, false
				case cl.Posting():
					break path
				}
			case ink.KDivertTarget:
				lastTarget = o.Target
			case ink.KAssign:
				if lastTarget != "" {
					nv := make(map[string]string, len(vars)+1)
					for k, v := range vars {
						nv[k] = v
					}
					nv[o.Text] = lastTarget
					vars, lastTarget = nv, ""
				}
			case ink.KChoice:
				break path
			case ink.KDivert:
				var to *ink.Object
				if o.Var {
					if p, ok := vars[o.Text]; ok {
						to, _ = ink.ResolvePath(o, p)
					}
				} else {
					to, _ = ink.ResolvePath(o, o.Target)
				}
				next, ok := enter(to, vars)
				if o.Cond || o.Call != ink.CallNone {
					if ok {
						stack = append(stack, next)
					}
					continue
				}
				if !ok {
					break path
				}
				c, i, vars = next.c, next.i, next.vars
				inStr, inTag = false, false
			}
		}
		if budget <= 0 {
			return true, true
		}
	}
	return false, false
}

// Counts returns the learned facts as numbers.
func (h *Host) Counts() Counts {
	c := h.d.Counts
	c.Heads, c.Uses = cloneCounts(c.Heads), cloneCounts(c.Uses)
	c.SpeakerLines = append([]int(nil), c.SpeakerLines...)
	return c
}

func cloneCounts(m map[string]int) map[string]int {
	out := make(map[string]int, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// Derived is the learned facts as lines of counts, for Story.Derived and
// check. They hold no line text, head word or name: Words has those.
func (h *Host) Derived() []string {
	c := h.d.Counts
	var out []string
	if c.Convention {
		out = append(out, fmt.Sprintf("speakers: %d (%s lines), texter %d lines, player %d lines (%d unprefixed, %d of them first after a choice), of %d message lines",
			c.Speakers, joinInts(c.SpeakerLines), c.TexterLines, c.PlayerLines, c.Unprefixed, c.UnprefixedCue, c.MessageLines))
	} else {
		out = append(out, fmt.Sprintf("speakers: no convention (%d prefix tokens over 1%% (%s lines), of %d message lines); every line is narration",
			c.Speakers, joinInts(c.SpeakerLines), c.MessageLines))
	}
	var cls []string
	for _, k := range shapes {
		cls = append(cls, fmt.Sprintf("%s %d heads %d uses", k, c.Heads[k.String()], c.Uses[k.String()]))
	}
	out = append(out, "directives: "+strings.Join(cls, ", "))
	out = append(out, fmt.Sprintf("directive uses left as text: %d not fitting the shape, %d outside their anchoring; %d heads with no agreed shape (%d uses)",
		c.Misfit, c.OffAnchor, c.Rejected, c.RejectedUses))
	out = append(out, fmt.Sprintf("status words: %d, busy text: %s, %d status waits post no line, %d texts dropped for a newline",
		c.StatusWords, c.BusySource, c.BusySilent, c.BusyNewline))
	out = append(out, fmt.Sprintf("pictures: %d resolved (%d composite, %d variant picked), %d dropped (%d with several variants, %d unresolved)",
		c.PicResolved, c.PicComposite, c.PicVariant, c.PicAmbiguous+c.PicDropped, c.PicAmbiguous, c.PicDropped))
	out = append(out, fmt.Sprintf("voices: %d resolved, %d from another language, %d unresolved",
		c.VoiceResolved, c.VoiceOther, c.VoiceDropped))
	out = append(out, fmt.Sprintf("menus: %d, %d where the day is not stable", c.Menus, c.UnstableMenus))
	out = append(out, fmt.Sprintf("menus walk cut short: %d", c.CutMenus))
	return out
}

// joinInts formats counts as "40, 12, 5" ("none" for no counts).
func joinInts(ns []int) string {
	if len(ns) == 0 {
		return "none"
	}
	s := make([]string, len(ns))
	for i, n := range ns {
		s[i] = strconv.Itoa(n)
	}
	return strings.Join(s, ", ")
}

// Words lists the head words by class, the speaker tokens and the status
// words, for check -vv only. Its output is the package's own text: it
// stays local and is never quoted in notes or commits.
func (h *Host) Words() []string {
	var out []string
	if len(h.d.Tokens) > 0 {
		out = append(out, "speaker tokens: "+strings.Join(h.d.Tokens, " "))
	}
	for _, k := range shapes {
		var ws []string
		for w, hd := range h.d.Heads {
			if hd.Class == k {
				ws = append(ws, w+" ("+hd.Places.String()+")")
			}
		}
		if len(ws) > 0 {
			sort.Strings(ws)
			out = append(out, k.String()+" heads: "+strings.Join(ws, " "))
		}
	}
	if len(h.d.Rejected) > 0 {
		var ws []string
		for w := range h.d.Rejected {
			ws = append(ws, w)
		}
		sort.Strings(ws)
		out = append(out, "heads with no agreed shape: "+strings.Join(ws, " "))
	}
	if len(h.d.Status) > 0 {
		out = append(out, "status words: "+strings.Join(h.d.Status, " "))
	}
	return out
}
