package screen

import (
	"slices"
	"strings"

	"github.com/robdevops/storyengine/internal/dex"
)

// Screen is a screen's code, read: its onCreate and onResume, and the
// classes of its click listeners that close it (an inner class of its
// whose onClick calls finish).
type Screen struct {
	Class          string
	create, resume *method
	closers        []string
}

func (s *Screen) closer(c string) bool { return slices.Contains(s.closers, c) }

// Code is the methods of a dex file, by class, read once.
type Code struct {
	f       *dex.File
	methods []dex.Method
}

// Read reads the methods of the dex file f.
func Read(f *dex.File) *Code { return &Code{f: f, methods: f.Methods()} }

// method is class c's method named name with descriptor sig, decoded;
// nil if it has none, or it can't be read.
func (c *Code) method(cls, name, sig string) *method {
	for _, m := range c.methods {
		if m.Class == cls && m.Name == name && m.Sig == sig {
			d, err := decode(c.f, m)
			if err != nil {
				return nil
			}
			return d
		}
	}
	return nil
}

// Has reports whether class cls has a method of its own.
func (c *Code) Has(cls string) bool {
	return slices.ContainsFunc(c.methods, func(m dex.Method) bool { return m.Class == cls })
}

// Opener is a button's method that opens a screen of the app's own:
// Class's Method(View), which starts the activity Screen.
type Opener struct {
	Class, Method, Screen string
}

// viewSig is the descriptor of a button's onClick method.
const viewSig = "(Landroid/view/View;)V"

// Openers is each method of the app's taking a View that makes an Intent
// of a class it names, const-class, and starts it: in the file's order.
func (c *Code) Openers() []Opener {
	var out []Opener
	for _, m := range c.methods {
		if m.Sig != viewSig || strings.HasPrefix(m.Class, "Landroid") || strings.HasPrefix(m.Class, "Landroidx") {
			continue
		}
		d, err := decode(c.f, m)
		if err != nil {
			continue
		}
		consts := map[int]string{}
		intents := map[int]string{}
		target, starts := "", false
		for i, o := range d.ops {
			switch {
			case o.op == 0x1c:
				consts[o.a] = o.ref
			case o.call == "Landroid/content/Intent;-><init>" && o.proto == "(Landroid/content/Context;Ljava/lang/Class;)V" && len(o.regs) == 3:
				if x, ok := consts[o.regs[2]]; ok {
					intents[o.regs[0]] = x
				}
			case name(o.call) == "startActivity" || name(o.call) == "startActivityForResult":
				if len(o.regs) >= 2 {
					if x, ok := intents[o.regs[1]]; ok && target == "" {
						target, starts = x, true
					}
				}
			case o.wr > 0:
				delete(consts, o.wr-1)
			}
			_ = i
		}
		if starts {
			out = append(out, Opener{Class: m.Class, Method: m.Name, Screen: target})
		}
	}
	return out
}

// ContentView is the layout class cls's onCreate sets with
// setContentView of a constant, on a way that neither finishes nor
// starts another screen before it; false if it sets none.
func (c *Code) ContentView(cls string) (uint32, bool) {
	d := c.method(cls, "onCreate", "(Landroid/os/Bundle;)V")
	if d == nil {
		return 0, false
	}
	consts := map[int]int64{}
	for _, o := range d.ops {
		switch {
		case o.op >= 0x12 && o.op <= 0x15:
			consts[o.a] = o.lit
		case name(o.call) == "setContentView" && len(o.regs) == 2:
			if v, ok := consts[o.regs[1]]; ok && uint32(v)>>24 == 0x7f {
				return uint32(v), true
			}
		case o.wr > 0:
			delete(consts, o.wr-1)
		}
	}
	return 0, false
}

// Load reads screen class cls's code.
func (c *Code) Load(cls string) *Screen {
	s := &Screen{Class: cls,
		create: c.method(cls, "onCreate", "(Landroid/os/Bundle;)V"),
		resume: c.method(cls, "onResume", "()V")}
	prefix := strings.TrimSuffix(cls, ";") + "$"
	seen := map[string]bool{}
	for _, m := range c.methods {
		if !strings.HasPrefix(m.Class, prefix) || seen[m.Class] || m.Name != "onClick" || m.Sig != viewSig {
			continue
		}
		seen[m.Class] = true
		if d, err := decode(c.f, m); err == nil && slices.ContainsFunc(d.ops, func(o op) bool { return name(o.call) == "finish" }) {
			s.closers = append(s.closers, m.Class)
		}
	}
	return s
}

// Reads is the story variables screen s's code reads: each "$name" a
// call is given alone, returning a value, in order, once each.
func (s *Screen) Reads() []string {
	var out []string
	for _, m := range []*method{s.create, s.resume} {
		if m == nil {
			continue
		}
		strs := map[int]string{}
		for _, o := range m.ops {
			switch {
			case o.op == 0x1a || o.op == 0x1b:
				strs[o.a] = o.ref
			case o.call != "":
				p := params(o.proto)
				static := o.op == 0x71 || o.op == 0x77
				regs := o.regs
				if !static && len(regs) > 0 {
					regs = regs[1:]
				}
				if len(p) == 1 && len(regs) == 1 && ret(o.proto) != "V" {
					if v, ok := strs[regs[0]]; ok && varName.MatchString(v) && !slices.Contains(out, v[1:]) {
						out = append(out, v[1:])
					}
				}
			case o.wr > 0:
				delete(strs, o.wr-1)
			}
		}
	}
	return out
}

// untilWindow is the most instructions before a call hiding the button
// that the constant it is hidden by may be loaded.
const untilWindow = 12

// Until is what hides the button of view ids, in class cls's methods: a
// constant string loaded at most untilWindow instructions before a call
// hiding it (setVisibility(8)) on the view, or on a field findViewById of
// it was stored in, with no setVisibility of another view between; each
// once, in order.
// shown says whether the class ever shows it again (setVisibility(0)).
func (c *Code) Until(cls string, ids []uint32) (consts []string, shown bool) {
	fields := map[string]bool{}
	var ms []*method
	for _, m := range c.methods {
		if m.Class != cls {
			continue
		}
		if d, err := decode(c.f, m); err == nil {
			ms = append(ms, d)
		}
	}
	// what a register holds: the button, by its id or a field it was put in
	type held struct{ button bool }
	scan := func(d *method, each func(i int, o op, r map[int]held, nums map[int]int64)) {
		r := map[int]held{}
		nums := map[int]int64{}
		var last held
		for i, o := range d.ops {
			res := last
			last = held{}
			switch {
			case o.op >= 0x12 && o.op <= 0x15:
				nums[o.a] = o.lit
				delete(r, o.a)
			case o.op >= 0x0a && o.op <= 0x0c:
				r[o.a] = res
				delete(nums, o.a)
			case o.op == 0x07 || o.op == 0x08:
				r[o.a] = r[o.b]
			case o.op == 0x54 || o.op == 0x62: // iget-object, sget-object
				r[o.a] = held{button: fields[o.ref]}
			case name(o.call) == "findViewById" && len(o.regs) >= 2:
				if v, ok := nums[o.regs[len(o.regs)-1]]; ok && slices.Contains(ids, uint32(v)) {
					last = held{button: true}
				}
			case o.wr > 0:
				delete(r, o.wr-1)
				delete(nums, o.wr-1)
			}
			each(i, o, r, nums)
		}
	}
	for range 2 { // the fields first, then what hides
		for _, d := range ms {
			scan(d, func(_ int, o op, r map[int]held, _ map[int]int64) {
				if (o.op == 0x5b || o.op == 0x69) && r[o.a].button { // iput-object, sput-object
					fields[o.ref] = true
				}
			})
		}
	}
	for _, d := range ms {
		scan(d, func(i int, o op, r map[int]held, nums map[int]int64) {
			if name(o.call) != "setVisibility" || len(o.regs) != 2 || !r[o.regs[0]].button {
				return
			}
			v, ok := nums[o.regs[1]]
			switch {
			case !ok:
			case v == 0:
				shown = true
			case v == 8:
				for j := i - 1; j >= 0 && j >= i-untilWindow; j-- {
					p := d.ops[j]
					if name(p.call) == "setVisibility" && !(len(p.regs) == 2 && p.regs[0] == o.regs[0]) {
						break
					}
					if p.op == 0x1a || p.op == 0x1b {
						if !slices.Contains(consts, p.ref) {
							consts = append(consts, p.ref)
						}
						break
					}
				}
			}
		})
	}
	return consts, shown
}

// resPackage is the top byte of an app's own resource ids.
const resPackage = 0x7f

// Resources is each resource id of the app's own that screen s's code
// loads as a constant, in onCreate and onResume, once each, in order;
// and whether it looks a resource up by its name (getIdentifier), so
// that it may show one it names nowhere as a number.
func (s *Screen) Resources() (ids []uint32, byName bool) {
	for _, m := range []*method{s.create, s.resume} {
		if m == nil {
			continue
		}
		for _, o := range m.ops {
			switch {
			case o.op == 0x14 || o.op == 0x15:
				if id := uint32(o.lit); id>>24 == resPackage && !slices.Contains(ids, id) {
					ids = append(ids, id)
				}
			case name(o.call) == "getIdentifier":
				byName = true
			}
		}
	}
	return ids, byName
}
