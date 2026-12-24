package main

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/robdevops/storyengine/internal/objc"
	"github.com/robdevops/storyengine/story"
)

// The header above the story of an iPhone app written in Objective-C is
// found by what the app's code does, run by package objc: its screen is
// loaded, the method that reads the save is given values of the story's
// variables, and the one that takes the story's entries is given one of
// each type; how the texts of the screen's labels change is the rule. No
// name of the game's is used. See docs/FORMAT.md, "StoryStatus".

// The values of a variable tried, wide of any a header's level has.
const (
	levelLeast = -64
	levelMost  = 256
)

// What the objects given to the code are called.
const (
	theSave  objc.Object = "+save"
	theVars  objc.Object = "+save's story"
	theEntry objc.Object = "+entry"
	aWord                = "+word "         // and its id in the strings file
	aCapital             = "+capital word " // the same
)

// header is an iPhone app's screen under way.
type header struct {
	app    *objc.App
	reader *objc.Method      // of the save
	vars   map[string]string // the story's variables
	asked  map[string]bool   // the names of those read
	typeOf string            // the message an entry gives its type's number for
	kind   int64
	words  map[string]bool // the messages that turn an id into a text
}

// answer is what the objects given to the code answer.
func (h *header) answer(m objc.Message) (any, bool) {
	key := ""
	if len(m.Args) > 0 {
		key, _ = m.Args[0].(string)
	}
	get := m.Sel == "objectForKeyedSubscript:" || m.Sel == "objectForKey:" || m.Sel == "valueForKey:"
	switch {
	case m.To == theVars && get && key != "":
		h.asked[key] = true
		if v, ok := h.vars[key]; ok {
			return v, true
		}
		return nil, true
	case get && key == "story":
		return theVars, true
	case m.To == theEntry && m.Sel == h.typeOf:
		return h.kind, true
	case h.words[m.Sel] && key != "":
		return objc.Object(aWord + key), true
	case m.Sel == "uppercaseString" && strings.HasPrefix(string(m.To), aWord):
		return objc.Object(aCapital + strings.TrimPrefix(string(m.To), aWord)), true
	}
	return nil, false
}

// from is h with its app as it was in app.
func (h *header) from(app *objc.App) { h.app = app.Clone() }

// read has the app read a save with vars; false if it can't.
func (h *header) read(vars map[string]string) bool {
	h.vars = vars
	_, err := h.app.Run(h.reader, theSave)
	return err == nil
}

// text is the text of label view, "" if it isn't one of its own.
func (h *header) text(view objc.Object) string {
	for _, t := range h.app.Texts() {
		if t.View == view {
			s, _ := t.Text.(string)
			return s
		}
	}
	return ""
}

// word is the id of the text in capitals of label view, "" if none.
func (h *header) word(view objc.Object) string {
	for _, t := range h.app.Texts() {
		if w, ok := t.Text.(objc.Object); ok && t.View == view {
			if id, ok := strings.CutPrefix(string(w), aCapital); ok {
				return id
			}
		}
	}
	return ""
}

// objcStatus is the header of the app whose code f is.
func objcStatus(f *objc.File) statusCode {
	var readers, screens []*objc.Method
	h := header{words: map[string]bool{"localizedStringForKey:value:table:": true}}
	titled := map[string]bool{} // the classes that give a label a text in capitals
	for _, m := range f.Methods {
		shape := m.Shape()
		if strings.HasPrefix(shape, "@@") {
			h.words[m.Name] = true
		}
		if m.Name == "viewDidLoad" && !m.Static {
			screens = append(screens, m)
		}
		if !m.Static && !(shape == "v@" || shape == "@@") && shape != "v" {
			continue
		}
		strs, sels := m.Refs()
		if slices.Contains(sels, "uppercaseString") && slices.Contains(sels, "setText:") {
			titled[m.Class] = true
		}
		if len(shape) == 2 && slices.Contains(strs, "story") && slices.Contains(sels, "integerValue") {
			readers = append(readers, m)
		}
	}
	if len(readers) == 0 {
		return statusCode{why: "the code reads no level of the story's variables from its save"}
	}
	screens = slices.DeleteFunc(screens, func(m *objc.Method) bool { return !titled[m.Class] })
	if len(screens) == 0 {
		return statusCode{why: "the code shows no header's titles"}
	}
	app := f.App()
	types := objcTypes(f, app, &h)
	if types == nil {
		return statusCode{why: "the code numbers no entry types"}
	}
	reason := ""
	for _, screen := range screens {
		for _, reader := range readers {
			h.reader = reader
			r, w := h.rule(f, app, screen, types)
			if r != nil {
				return statusCode{rule: r}
			}
			reason = cmp.Or(reason, w)
		}
	}
	return statusCode{why: reason}
}

// objcTypes is the numbers of the entry types by name: one method
// of the entries' class numbers a type by its name, and
// another, which sends it, gives an entry's; h is given its name. nil if
// there is none.
func objcTypes(f *objc.File, app *objc.App, h *header) map[string]int64 {
	for _, m := range f.Methods {
		if m.Shape() != "q@" && m.Shape() != "i@" {
			continue
		}
		names, _ := m.Refs()
		if len(names) < 3 {
			continue
		}
		getter := slices.IndexFunc(f.Methods, func(g *objc.Method) bool {
			if g.Class != m.Class || g.Static || g.Shape() != m.Shape()[:1] {
				return false
			}
			_, sels := g.Refs()
			return slices.Contains(sels, m.Name)
		})
		if getter < 0 {
			continue
		}
		types := map[string]int64{}
		seen := map[int64]bool{}
		for _, n := range names {
			v, err := app.Clone().Run(m, n)
			x, _ := v.(int64)
			if err != nil || seen[x] {
				types = nil
				break
			}
			if x > 0 { // else no type's name
				types[n], seen[x] = x, true
			}
		}
		if len(types) >= 3 {
			h.typeOf = f.Methods[getter].Name
			return types
		}
	}
	return nil
}

// rule is the header on the screen that the method screen loads; nil,
// with why, if it has none.
func (h *header) rule(f *objc.File, app *objc.App, screen *objc.Method, types map[string]int64) (*story.StatusRule, string) {
	h.app, h.vars, h.asked = app.Clone(), nil, map[string]bool{}
	h.app.Answer = h.answer
	if _, err := h.app.Run(screen); err != nil {
		return nil, "its screen's code can't be run: " + err.Error()
	}
	loaded := h.app
	if !h.read(nil) {
		return nil, "the code that reads its save can't be run"
	}
	r := &story.StatusRule{}
	if !h.level(loaded, r) {
		return nil, "the code shows no level of the story's variables as a number"
	}
	if why := h.flag(f, loaded, r, types); why != "" {
		return nil, why
	}
	return r, ""
}

// level finds the label that shows a story variable as a number, and
// puts how in r; false if there is none, or it is shown another way.
func (h *header) level(loaded *objc.App, r *story.StatusRule) bool {
	var names []string
	for n := range h.asked {
		if varName.MatchString(n) {
			names = append(names, n)
		}
	}
	slices.Sort(names)
	var view objc.Object
	for _, n := range names {
		if v, ok := h.levelOf(loaded, r, n); ok {
			if view != "" {
				return false // two of them
			}
			view = v
		}
	}
	if view == "" {
		return false
	}
	for _, n := range names { // one that, at 1, has another number shown, whatever the level
		if n == r.Var {
			continue
		}
		dead, same := "", true
		for v := r.Lo; v <= r.Hi && same; v++ {
			h.from(loaded)
			if !h.read(map[string]string{r.Var: strconv.Itoa(v), n: "0"}) || h.text(view) != strconv.Itoa(v*r.Mul+r.Add) {
				return false
			}
			h.from(loaded)
			if !h.read(map[string]string{r.Var: strconv.Itoa(v), n: "1"}) {
				return false
			}
			same = v == r.Lo || h.text(view) == dead
			dead = h.text(view)
		}
		below, err := strconv.Atoi(dead)
		if !same || err != nil {
			continue
		}
		if r.Dead != "" {
			return false
		}
		r.Dead, r.DeadLevel, r.Below = n, -1, below
	}
	return true
}

// levelOf finds the label showing variable name as a number: a linear
// function of its value, over a range, independent of the previous one.
// Outside that range the text is clamped or left unchanged.
func (h *header) levelOf(loaded *objc.App, r *story.StatusRule, name string) (objc.Object, bool) {
	after := func(vs ...int) bool {
		h.from(loaded)
		for _, v := range vs {
			if !h.read(map[string]string{name: strconv.Itoa(v)}) {
				return false
			}
		}
		return true
	}
	if !after(1) {
		return "", false
	}
	for _, t := range h.app.Texts() {
		one, err := strconv.Atoi(h.text(t.View))
		if err != nil || !after(2) {
			continue
		}
		two, err := strconv.Atoi(h.text(t.View))
		if err != nil || two == one {
			continue
		}
		mul, add := two-one, one-(two-one)
		from := [2][]string{}
		for i, first := range []int{1, 2} {
			for v := levelLeast; v <= levelMost; v++ {
				if !after(first, v) {
					return "", false
				}
				from[i] = append(from[i], h.text(t.View))
			}
		}
		in := func(v int) bool {
			i := v - levelLeast
			want := strconv.Itoa(v*mul + add)
			return from[0][i] == want && from[1][i] == want
		}
		lo, hi := 1, 2
		for lo > levelLeast && in(lo-1) {
			lo--
		}
		for hi < levelMost && in(hi+1) {
			hi++
		}
		if !in(1) || !in(2) || lo == levelLeast || hi == levelMost || lo < 0 {
			continue
		}
		fits := true
		for v := levelLeast; v <= levelMost && fits; v++ {
			if v >= lo && v <= hi {
				continue
			}
			near := strconv.Itoa(min(max(v, lo), hi)*mul + add)
			a, b := from[0][v-levelLeast], from[1][v-levelLeast]
			fits = a == near && b == near || a == strconv.Itoa(one) && b == strconv.Itoa(two)
		}
		if fits {
			r.Var, r.Lo, r.Hi, r.Mul, r.Add = name, lo, hi, mul, add
			return t.View, true
		}
	}
	return "", false
}

// flag finds the label that entries of some types change, and fills r's
// flag and titles; it returns the reason if there is none.
func (h *header) flag(f *objc.File, loaded *objc.App, r *story.StatusRule, types map[string]int64) string {
	var names []string
	for n := range types {
		names = append(names, n)
	}
	slices.SortFunc(names, func(a, b string) int { return cmp.Compare(types[a], types[b]) })
	why := "no entry type turns the flag on in the code"
	for _, take := range objcTakers(f, loaded, h.typeOf) {
		play := func(ns ...string) bool {
			h.from(loaded)
			for _, n := range ns {
				h.kind = types[n]
				if _, err := h.app.Run(take, theEntry); err != nil {
					return false
				}
			}
			return true
		}
		for _, t := range loaded.Texts() {
			h.from(loaded)
			off := h.word(t.View)
			on := ""
			var set, clear []string
			ok := off != ""
			for _, n := range names {
				if ok = ok && play(n); !ok {
					break
				}
				if w := h.word(t.View); w != off {
					ok = w != "" && (on == "" || on == w)
					on = w
					set = append(set, n)
				}
			}
			if !ok || len(set) == 0 {
				continue
			}
			for _, n := range names {
				if ok = ok && play(set[0], n); ok && h.word(t.View) == off {
					clear = append(clear, n)
				}
			}
			if !ok || len(clear) == 0 || len(set)+len(clear) == len(names) {
				continue
			}
			var titles []string
			h.from(loaded)
			for _, x := range loaded.Texts() {
				if w := h.word(x.View); w != "" && x.View != t.View {
					titles = append(titles, w)
				}
			}
			if len(titles) != 2 {
				why = "the code shows no header's titles"
				continue
			}
			r.NumberTitle, r.FlagTitle = titles[0], titles[1]
			r.On, r.Off, r.Set, r.Clear = on, off, set, clear
			return ""
		}
	}
	return why
}

// objcTakers lists methods that could receive a story's played entries,
// likelier first: those that take one object and post, by its
// type, a notification the loaded app observes, after those that send
// them.
func objcTakers(f *objc.File, loaded *objc.App, typeOf string) []*objc.Method {
	one := func(m *objc.Method) bool { return m.Shape() == "v@" || m.Shape() == "@@" }
	var posts, senders []*objc.Method
	for _, m := range f.Methods {
		if !one(m) {
			continue
		}
		strs, sels := m.Refs()
		if slices.Contains(sels, typeOf) && slices.ContainsFunc(strs, loaded.Observes) {
			posts = append(posts, m)
		}
	}
	for _, m := range f.Methods {
		if !one(m) || len(posts) == 0 {
			continue
		}
		_, sels := m.Refs()
		if slices.ContainsFunc(posts, func(p *objc.Method) bool { return p.Class == m.Class && slices.Contains(sels, p.Name) }) {
			senders = append(senders, m)
		}
	}
	return append(senders, posts...)
}
