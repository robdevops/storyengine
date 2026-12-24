package main

import (
	"cmp"
	"regexp"
	"slices"
	"strings"

	"github.com/robdevops/storyengine/internal/axml"
	"github.com/robdevops/storyengine/internal/dex"
	"github.com/robdevops/storyengine/internal/dexvm"
	"github.com/robdevops/storyengine/story"
)

// A waypoints story's app may show a header above the story: a number
// the story's variables set, and a flag some of its entries turn on and
// off, each after its title. statusShapes finds it in the app's code by
// the shapes of the code that shows it, never by a name of the game's,
// and statusOf checks that the app's layouts have the views it fills: a
// story whose app has the code but not the views shows no header. See
// docs/FORMAT.md, "StoryStatus".

// varName is a story variable's name.
var varName = regexp.MustCompile(`^[A-Za-z_]\w*$`)

// statusCode is the header found in the app's code: its rule, the views
// it fills, by resource id, and why none was found, if none was.
type statusCode struct {
	rule  *story.StatusRule
	views []uint32
	why   string
}

// statusShapes is what readAppCode finds of the header's shapes, method
// by method.
type statusShapes struct {
	reader, label, header bool
	rule                  story.StatusRule
	views                 []uint32
	flagCall              string // the method the header method shows the flag with, as "Lpkg/Class;->name"
	flagField             string // the field it passes it, perhaps negated
	negated               bool
	flags                 map[string][]dex.Op // each method taking one boolean and returning nothing, by name
	setters               [][]dex.Op          // each method that sets a boolean field in a switch
	types                 map[string]int64    // the entry types' numbers, by name, as the code's own method gives them
}

// The library calls the shapes are made of.
const (
	jsonGet    = "Lorg/json/JSONObject;->get"
	jsonGetInt = "Lorg/json/JSONObject;->getInt"
	formatCall = "Ljava/lang/String;->format"
	upperCall  = "Ljava/lang/String;->toUpperCase"
	setText    = "Landroid/widget/TextView;->setText"
	findView   = "->findViewById"
	wordSig    = "(Ljava/lang/String;)Ljava/lang/String;"
)

// isConst is whether o loads a number with a const; isIf2 whether it is
// an if-test of two registers.
func isConst(o dex.Op) bool { return o.Op >= 0x12 && o.Op <= 0x14 }
func isIf2(o dex.Op) bool   { return o.Op >= 0x32 && o.Op <= 0x37 }

// read reads method m's ops, of dex file f, for the header's shapes.
func (ss *statusShapes) read(f *dex.File, m dex.Method, ops []dex.Op) {
	if ss.flags == nil {
		ss.flags = map[string][]dex.Op{}
	}
	switch {
	case !ss.reader && ss.readReader(ops):
		ss.reader = true
	case !ss.label && ss.readLabel(ops):
		ss.label = true
	case !ss.header && ss.readHeader(ops):
		ss.header = true
	}
	if m.Sig == "(Z)V" {
		ss.flags[m.Class+"->"+m.Name] = ops
	}
	if slices.ContainsFunc(ops, func(o dex.Op) bool { return o.Op == 0x5c }) && slices.ContainsFunc(ops, func(o dex.Op) bool { return o.Cases != nil }) {
		ss.setters = append(ss.setters, ops)
	}
	if m.Sig == "(Ljava/lang/String;)I" && ss.types == nil {
		ss.readTypes(f, m, ops)
	}
}

// readReader reads the method that reads the story's variables from
// the app's save: a JSON object's "story" got, then whole numbers of
// it: one compared with 1, the dead flag, whose level is the negative
// number put in a field after it; and one tested against 0 and against
// a number, the level, clamped to them.
func (ss *statusShapes) readReader(ops []dex.Op) bool {
	if !slices.ContainsFunc(ops, func(o dex.Op) bool { return o.Call == jsonGet && o.Known == 1 && longest(o.Args) == "story" }) {
		return false
	}
	r := story.StatusRule{}
	hiOK := false
	for i, o := range ops {
		if o.Call != jsonGetInt || o.Known != 1 {
			continue
		}
		key := longest(o.Args)
		j := past(ops, i+1)
		if j >= len(ops) {
			continue
		}
		switch t := ops[j]; {
		case (t.Op == 0x32 || t.Op == 0x33) && t.HasLit && t.Lit == 1 && r.Dead == "":
			for k := j + 1; k+1 < len(ops); k++ {
				if isConst(ops[k]) && ops[k].Lit < 0 && ops[k+1].Op == 0x59 {
					r.Dead, r.DeadLevel = key, int(ops[k].Lit)
					break
				}
			}
		case (t.Op == 0x3a || t.Op == 0x3b) && r.Var == "": // if-ltz, if-gez
			for _, h := range ops { // if-gt, if-le, against a number the method loads
				if (h.Op == 0x36 || h.Op == 0x37) && h.A == t.A && !hiOK {
					if c := slices.IndexFunc(ops, func(x dex.Op) bool { return isConst(x) && x.A == h.B && x.Lit > 0 }); c >= 0 {
						r.Var, r.Lo, r.Hi, hiOK = key, 0, int(ops[c].Lit), true
					}
				}
			}
		}
	}
	if !hiOK || !varName.MatchString(r.Var) || r.Dead != "" && !varName.MatchString(r.Dead) {
		return false
	}
	ss.rule.Var, ss.rule.Lo, ss.rule.Hi, ss.rule.Dead, ss.rule.DeadLevel = r.Var, r.Lo, r.Hi, r.Dead, r.DeadLevel
	return true
}

// readLabel reads the method that shows the level: a view found by id,
// a number formatted "%d", made of the level times a literal plus one,
// or, where the level is below 0, the number moved in then.
func (ss *statusShapes) readLabel(ops []dex.Op) bool {
	if !slices.ContainsFunc(ops, func(o dex.Op) bool { return o.Call == formatCall && o.Known == 1 && longest(o.Args) == "%d" }) {
		return false
	}
	mul, add, below := -1, -1, -1
	for i, o := range ops {
		switch {
		case (o.Op == 0xda || o.Op == 0xd2) && o.HasLit && mul < 0: // mul-int/lit8, /lit16
			mul = i
		case (o.Op == 0xd8 || o.Op == 0xd0) && o.HasLit && mul >= 0 && add < 0: // add-int/lit8, /lit16
			add = i
		case (o.Op == 0x3a || o.Op == 0x3b) && i+1 < len(ops) && ops[i+1].HasLit && below < 0:
			below = i + 1
		}
	}
	view, ok := viewAt(ops, slices.IndexFunc(ops, func(o dex.Op) bool { return strings.HasSuffix(o.Call, findView) }))
	if mul < 0 || add < 0 || below < 0 || !ok {
		return false
	}
	ss.rule.Mul, ss.rule.Add, ss.rule.Below = int(ops[mul].Lit), int(ops[add].Lit), int(ops[below].Lit)
	ss.views = append(ss.views, view)
	return true
}

// viewAt is the id of the view ops[i], a findViewById, finds: the number
// loaded just before it.
func viewAt(ops []dex.Op, i int) (uint32, bool) {
	if i < 1 || !isConst(ops[i-1]) || ops[i-1].Lit>>24 == 0 {
		return 0, false
	}
	return uint32(ops[i-1].Lit), true
}

// readHeader reads the method that shows the titles: two or more times,
// a view found by id, a string's id looked up, put in capitals and set
// as the view's text; the first title is the level's, the second the
// flag's. The flag is shown by a call of the class's, passing a boolean
// field, perhaps negated.
func (ss *statusShapes) readHeader(ops []dex.Op) bool {
	var keys []string
	var views []uint32
	view, key, caps := uint32(0), "", false
	for i, o := range ops {
		switch {
		case strings.HasSuffix(o.Call, findView):
			view, _ = viewAt(ops, i)
			key, caps = "", false
		case o.Sig == wordSig && o.Known == 1 && view != 0:
			key = longest(o.Args)
		case o.Call == upperCall && key != "":
			caps = true
		case o.Call == setText && caps:
			keys, views = append(keys, key), append(views, view)
			view, key, caps = 0, "", false
		}
	}
	if len(keys) < 2 {
		return false
	}
	for i, o := range ops {
		if o.Sig != "(Z)V" || i == 0 {
			continue
		}
		for k := i - 1; k >= max(i-5, 0); k-- {
			if ops[k].Op == 0x39 || ops[k].Op == 0x38 {
				ss.negated = ops[k].Op == 0x39 // if-nez: true goes where false is passed
			}
			if ops[k].Op == 0x55 { // iget-boolean
				ss.flagCall, ss.flagField = o.Call, ops[k].Field
				break
			}
		}
		if ss.flagCall != "" {
			break
		}
	}
	if ss.flagCall == "" {
		return false
	}
	ss.rule.NumberTitle, ss.rule.FlagTitle = keys[0], keys[1]
	ss.views = append(ss.views, views[:2]...)
	return true
}

// readTypes reads the method that numbers the entry types, if m is one:
// it takes a type's name and gives its number, by the names it loads,
// three or more; each is run through it.
func (ss *statusShapes) readTypes(f *dex.File, m dex.Method, ops []dex.Op) {
	var names []string
	for _, o := range ops {
		if o.Str != "" && !slices.Contains(names, o.Str) {
			names = append(names, o.Str)
		}
	}
	if len(names) < 3 || !slices.ContainsFunc(ops, func(o dex.Op) bool { return o.Cases != nil }) {
		return
	}
	prog, err := dexvm.Load(f, m)
	if err != nil {
		return
	}
	types := map[string]int64{}
	seen := map[int64]bool{}
	for _, n := range names {
		v, err := prog.Run(dexvm.Host{}, n)
		x, ok := v.(int64)
		if err != nil || !ok || seen[x] {
			return // a name it can't number, or two names of one number: not the types
		}
		types[n], seen[x] = x, true
	}
	ss.types = types
}

// finish is the header found, once every method is read.
func (ss *statusShapes) finish() statusCode {
	switch {
	case !ss.reader:
		return statusCode{why: "the code reads no level of the story's variables from its save"}
	case !ss.label:
		return statusCode{why: "the code shows no level as a number"}
	case !ss.header:
		return statusCode{why: "the code shows no header's titles"}
	}
	r := ss.rule
	fl, ok := ss.flags[ss.flagCall]
	if !ok {
		return statusCode{why: "the code's flag method has no code"}
	}
	var keys []string
	for _, o := range fl {
		if o.Str != "" && !slices.Contains(keys, o.Str) {
			keys = append(keys, o.Str)
		}
	}
	view, vok := viewAt(fl, slices.IndexFunc(fl, func(o dex.Op) bool { return strings.HasSuffix(o.Call, findView) }))
	if len(keys) != 2 || !vok || !slices.ContainsFunc(fl, func(o dex.Op) bool { return o.Call == upperCall }) {
		return statusCode{why: "the code's flag method doesn't show one of two strings"}
	}
	r.On, r.Off = keys[0], keys[1] // passed true: the first, where it doesn't branch
	if ss.negated {
		r.On, r.Off = r.Off, r.On
	}
	if ss.types == nil {
		return statusCode{why: "the code numbers no entry types"}
	}
	byNum := map[int64]string{}
	for n, x := range ss.types {
		byNum[x] = n
	}
	for _, ops := range ss.setters {
		set, clear, ok := flagSetters(ops, ss.flagField, byNum)
		if ok {
			r.Set, r.Clear = set, clear
			break
		}
	}
	if r.Set == nil {
		return statusCode{why: "no entry type turns the flag on in the code"}
	}
	return statusCode{rule: &r, views: append(slices.Clone(ss.views), view)}
}

// flagSetters is the entry types that set field to true and to false in
// ops, a method that processes entries by type in a switch: in one case
// of it, the type of a number compared with sets it, the others of that
// case clear it.
func flagSetters(ops []dex.Op, field string, byNum map[int64]string) (set, clear []string, ok bool) {
	for i, o := range ops {
		if o.Op != 0x5c || o.Field != field || i == 0 || !ops[i-1].HasLit || ops[i-1].Lit != 1 {
			continue
		}
		k := i - 1
		for k >= 0 && !(isIf2(ops[k]) && ops[k].HasLit) {
			k--
		}
		if k < 0 || !slices.ContainsFunc(ops[max(k-4, 0):k], func(x dex.Op) bool { return strings.HasSuffix(x.Call, "->getType") }) {
			continue
		}
		on := ops[k].Lit
		for _, sw := range ops {
			if sw.Cases == nil {
				continue
			}
			best := uint32(0)
			found := false
			for _, t := range sw.Cases {
				if t <= ops[k].At && (!found || t > best) {
					best, found = t, true
				}
			}
			var keys []int32
			for key, t := range sw.Cases {
				if found && t == best {
					keys = append(keys, key)
				}
			}
			slices.Sort(keys)
			for _, key := range keys {
				n, named := byNum[int64(key)]
				switch {
				case !named:
				case int64(key) == on:
					set = append(set, n)
				default:
					clear = append(clear, n)
				}
			}
			if len(set) == 1 && len(clear) > 0 {
				return set, clear, true
			}
			set, clear = nil, nil
		}
	}
	return nil, nil, false
}

// statusOf is the header of p's app, if its layouts have every view it
// fills; nil, with why, if not.
func (p *pkgApp) statusOf() (*story.StatusRule, string) {
	code := p.get()
	if code == nil {
		return nil, "no app code"
	}
	sc := code.status
	if sc.rule == nil {
		return nil, cmp.Or(sc.why, "the app has no code that can be read")
	}
	if p.iphone { // its screen's own code fills the views, found by running it
		return sc.rule, ""
	}
	ids := map[uint32]bool{}
	for _, b := range p.layouts() {
		vs, _ := axml.ViewIDs(b)
		for _, v := range vs {
			ids[v] = true
		}
	}
	if slices.ContainsFunc(sc.views, func(v uint32) bool { return !ids[v] }) {
		return nil, "the app's layouts lack the views its header code fills"
	}
	return sc.rule, ""
}

// status is p's header, if it has one; nil if p is.
func (p *pkgApp) status() *story.StatusRule {
	if p == nil {
		return nil
	}
	r, _ := p.statusOf()
	return r
}

// label is the app's name in language lang's story, id, as the app's
// manifest names it, in title case; "" if it can't be read.
func (p *pkgApp) label(id string) string {
	if p == nil || p.open == nil {
		return ""
	}
	b, err := p.open(manifestFile, maxManifest)
	if err != nil {
		return p.ipaLabel(id)
	}
	t := p.resources()
	if t == nil {
		return ""
	}
	ref, err := axml.Label(b)
	if err != nil || ref == 0 {
		return ""
	}
	lang, _ := langOf(id)
	s, ok := t.String(ref, lang)
	if s = strings.TrimSpace(s); !ok || s == "" || strings.ContainsAny(s, "\n\r") {
		return ""
	}
	return story.TitleCase(s)
}

// maxLayouts is the most an app's layouts may hold in all.
const maxLayouts = 16 << 20

// layouts is p's layout files, read when first asked for.
func (p *pkgApp) layouts() [][]byte {
	p.lOnce.Do(func() {
		if p.list != nil {
			p.layout = p.list("res/layout", maxLayouts)
		}
	})
	return p.layout
}
