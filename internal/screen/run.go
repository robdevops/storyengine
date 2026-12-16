package screen

import (
	"errors"
	"maps"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
)

// kind is what a register holds.
type kind byte

const (
	unknown kind = iota
	num          // an int, null as 0
	str          // a string
	view         // a view, by id
	img          // a picture, by resource id
	font         // a font, by its asset's path
	sbuf         // a StringBuilder
	hmap         // a HashMap
	obj          // another object, of class cls
	cls          // a class
	this         // the screen itself
)

// value is a register's value, and the variables it depends on.
type value struct {
	k     kind
	n     int64
	s     string // a string, a font's path, an object's or a class's name
	ref   *ref   // a StringBuilder's or a HashMap's contents
	taint uint64
}

// ref is a StringBuilder's parts, or a HashMap's entries.
type ref struct {
	parts []value
	m     map[string]value // by key: a string's "s:", a number's "n:"
	bad   bool             // a key it can't tell was put
	taint uint64
}

func (r *ref) clone() *ref {
	return &ref{parts: append([]value(nil), r.parts...), m: maps.Clone(r.m), bad: r.bad, taint: r.taint}
}

// View is what the code set on a view: its picture (a resource id, 0
// for none) if Img is set, its text if Text is, its font (an asset's
// path) and its visibility (0, 4 or 8) if Vis is; each with the
// variables it depends on, as bits of Input.Vars.
type View struct {
	Img        bool
	Pic        uint32
	PicTaint   uint64
	Text       bool
	Str        string
	TextTaint  uint64
	Font       string
	Vis        bool
	Visibility int
	VisTaint   uint64
	FontTaint  uint64
}

// Effects are what the screen's code set as it opened: each view's, by
// its id, and the views that close it.
type Effects struct {
	Views map[uint32]*View
	Close []uint32
}

func (e *Effects) clone() *Effects {
	out := &Effects{Views: map[uint32]*View{}, Close: append([]uint32(nil), e.Close...)}
	for id, v := range e.Views {
		c := *v
		out.Views[id] = &c
	}
	return out
}

func (e *Effects) view(id uint32) *View {
	if e.Views[id] == nil {
		e.Views[id] = &View{}
	}
	return e.Views[id]
}

// Var is a story variable's value as the app's code reads it: Set is
// false for one not set.
type Var struct {
	Set bool
	Str string
}

// Input is what a run reads: the story's variables, each by name (no
// "$"), the first 64 of them by bit for the taint (Bits), the app's
// strings file by key, and the app's resources by type and name, as
// Resources.getIdentifier finds them.
type Input struct {
	Vars    map[string]Var
	Bits    []string
	Strings map[string]string
	ID      func(typ, name string) uint32
}

// The run's limits: the ways it follows, and the instructions it runs
// in all.
const (
	maxWays  = 64
	maxSteps = 20000
)

// ErrRun is a run that can't be done within its limits, or finds no way
// through the screen's code.
var ErrRun = errors.New("the screen's code can't be run")

// way is one way through a method.
type way struct {
	pc   int
	r    []value
	last value
	fx   *Effects
	path uint64 // the taint of the tests it took
	fld  map[string]value
}

var varName = regexp.MustCompile(`^\$\w+$`)

// javaHash is Java's String.hashCode.
func javaHash(s string) int64 {
	var h int32
	for _, c := range utf16.Encode([]rune(s)) {
		h = 31*h + int32(c)
	}
	return int64(h)
}

// Run runs the screen's onCreate, then its onResume, on in: the first
// way through both, as the app shows the screen.
func (s *Screen) Run(in Input) (*Effects, error) {
	r := &runner{s: s, in: in}
	fx := &Effects{Views: map[uint32]*View{}}
	var fld map[string]value
	for _, m := range []*method{s.create, s.resume} {
		if m == nil {
			continue
		}
		var err error
		if fx, fld, err = r.run(m, fx, fld); err != nil {
			return nil, err
		}
	}
	return fx, nil
}

type runner struct {
	s     *Screen
	in    Input
	steps int
}

// bit is variable name's taint bit; 0 past the first 64.
func (r *runner) bit(name string) uint64 {
	for i, b := range r.in.Bits {
		if b == name && i < 64 {
			return 1 << i
		}
	}
	return 0
}

func (r *runner) run(m *method, fx *Effects, fld map[string]value) (*Effects, map[string]value, error) {
	r0 := make([]value, m.regs)
	if m.ins > 0 && m.regs-m.ins >= 0 {
		r0[m.regs-m.ins] = value{k: this}
	}
	stack := []*way{{r: r0, fx: fx, fld: maps.Clone(fld)}}
	ways := 1
	for len(stack) > 0 {
		w := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		fork := func(to int) error {
			if ways++; ways > maxWays {
				return ErrRun
			}
			i, ok := m.at[to]
			if !ok {
				return nil
			}
			c := w.clone()
			c.pc = i
			stack = append(stack, c)
			return nil
		}
		jump := func(to int) bool {
			i, ok := m.at[to]
			w.pc = i
			return ok
		}
		done, err := r.way(m, w, fork, jump)
		if err != nil {
			return nil, nil, err
		}
		if done {
			return w.fx, w.fld, nil
		}
	}
	return nil, nil, ErrRun
}

// clone is a copy of w to follow apart: its StringBuilders and maps too,
// each once.
func (w *way) clone() *way {
	seen := map[*ref]*ref{}
	cv := func(v value) value {
		if v.ref != nil {
			if c, ok := seen[v.ref]; ok {
				v.ref = c
			} else {
				c := v.ref.clone()
				seen[v.ref] = c
				v.ref = c
			}
		}
		return v
	}
	c := &way{pc: w.pc, r: make([]value, len(w.r)), fx: w.fx.clone(), path: w.path, last: cv(w.last), fld: map[string]value{}}
	for i, v := range w.r {
		c.r[i] = cv(v)
	}
	for k, v := range w.fld {
		c.fld[k] = cv(v)
	}
	return c
}

// strOf is v as StringBuilder.append of type t makes it text; false if
// it can't be told.
func strOf(v value, t string) (string, bool) {
	switch {
	case v.k == str:
		return v.s, true
	case v.k == num && v.n == 0 && strings.HasPrefix(t, "L"):
		return "null", true
	case v.k == num && t == "C":
		return string(rune(v.n)), true
	case v.k == num && t == "Z":
		return strconv.FormatBool(v.n != 0), true
	case v.k == num:
		return strconv.FormatInt(v.n, 10), true
	}
	return "", false
}

// way runs w till it ends: true if it returned, false if it was left (a
// finish, startActivity or throw).
func (r *runner) way(m *method, w *way, fork func(int) error, jump func(int) bool) (bool, error) {
	for {
		if r.steps++; r.steps > maxSteps {
			return false, ErrRun
		}
		if w.pc < 0 || w.pc >= len(m.ops) {
			return false, nil
		}
		o := &m.ops[w.pc]
		w.pc++
		reg := func(i int) value {
			if i >= 0 && i < len(w.r) {
				return w.r[i]
			}
			return value{}
		}
		set := func(i int, v value) {
			if i >= 0 && i < len(w.r) {
				w.r[i] = v
			}
		}
		last := w.last
		w.last = value{}
		switch op := o.op; {
		case op == 0x00 || op == 0x1f:
		case op == 0x01 || op == 0x02 || op == 0x03 || op == 0x07 || op == 0x08 || op == 0x09:
			set(o.a, reg(o.b))
		case op >= 0x04 && op <= 0x06:
			set(o.a, reg(o.b))
			set(o.a+1, reg(o.b+1))
		case op >= 0x0a && op <= 0x0c:
			set(o.a, last)
		case op >= 0x0e && op <= 0x11:
			return true, nil
		case op == 0x27:
			return false, nil
		case op >= 0x12 && op <= 0x15:
			set(o.a, value{k: num, n: o.lit})
		case op >= 0x16 && op <= 0x19:
			set(o.a, value{})
			set(o.a+1, value{})
		case op == 0x1a || op == 0x1b:
			set(o.a, value{k: str, s: o.ref})
		case op == 0x1c:
			set(o.a, value{k: cls, s: o.ref})
		case op == 0x22:
			switch {
			case strings.HasSuffix(o.ref, "StringBuilder;"):
				set(o.a, value{k: sbuf, ref: &ref{}})
			case strings.HasSuffix(o.ref, "Map;"):
				set(o.a, value{k: hmap, ref: &ref{m: map[string]value{}}})
			default:
				set(o.a, value{k: obj, s: o.ref})
			}
		case op >= 0x28 && op <= 0x2a:
			if !jump(o.to) {
				return false, nil
			}
		case op == 0x2b || op == 0x2c:
			v := reg(o.a)
			w.path |= v.taint
			switch v.k {
			case num:
				for _, c := range o.cases {
					if int64(int32(v.n)) == c[0] {
						if !jump(int(c[1])) {
							return false, nil
						}
						break
					}
				}
			case unknown:
				for _, c := range o.cases {
					if err := fork(int(c[1])); err != nil {
						return false, err
					}
				}
			}
		case op >= 0x32 && op <= 0x3d:
			x, y := reg(o.a), value{k: num}
			if op <= 0x37 {
				y = reg(o.b)
			}
			w.path |= x.taint | y.taint
			k := (op - 0x32) % 6
			res, known := test(x, y, k)
			switch {
			case !known:
				if err := fork(o.to); err != nil {
					return false, err
				}
			case res:
				if !jump(o.to) {
					return false, nil
				}
			}
		case op >= 0x52 && op <= 0x58 || op >= 0x60 && op <= 0x66:
			v := value{}
			if op >= 0x52 && op <= 0x58 && reg(o.b).k == this {
				if f, ok := w.fld[o.ref]; ok {
					v = f
				}
			}
			set(o.a, v)
			if op == 0x53 || op == 0x61 {
				set(o.a+1, value{})
			}
		case op >= 0x59 && op <= 0x5f:
			if reg(o.b).k == this {
				if w.fld == nil {
					w.fld = map[string]value{}
				}
				w.fld[o.ref] = reg(o.a)
			}
		case op >= 0x6e && op <= 0x72 || op >= 0x74 && op <= 0x78:
			goOn, err := r.call(w, o, reg)
			if err != nil || !goOn {
				return false, err
			}
		default:
			if o.wr > 0 {
				set(o.wr-1, value{})
				if o.wide > 0 {
					set(o.wr, value{})
				}
			}
		}
	}
}

// test is if-test k (eq, ne, lt, ge, gt, le) of x and y; false if it
// can't be told.
func test(x, y value, k byte) (res, known bool) {
	if x.k == unknown || y.k == unknown {
		return false, false
	}
	if x.k == num && y.k == num {
		a, b := int32(x.n), int32(y.n)
		return [6]bool{a == b, a != b, a < b, a >= b, a > b, a <= b}[k], true
	}
	if k > 1 {
		return false, false
	}
	same := x.k == y.k && (x.k == str && x.s == y.s || x.k != str && x.ref == y.ref && x.ref != nil) ||
		x.k == this && y.k == this
	return same == (k == 0), true
}

// call runs call o; false if its way is left there.
func (r *runner) call(w *way, o *op, reg func(int) value) (bool, error) {
	n, rt, pt := name(o.call), ret(o.proto), params(o.proto)
	static := o.op == 0x71 || o.op == 0x77
	args := make([]value, len(o.regs))
	for i, x := range o.regs {
		args[i] = reg(x)
	}
	var self value
	A := args
	if !static && len(args) > 0 {
		self, A = args[0], args[1:]
	}
	var taint uint64
	for _, a := range args {
		taint |= a.taint
	}
	out := value{}
	switch {
	case n == "finish" || n == "startActivity" || n == "startActivityForResult":
		return false, nil
	case len(A) == 1 && A[0].k == str && varName.MatchString(A[0].s) && rt != "V":
		name := A[0].s[1:]
		v := r.in.Vars[name]
		out = value{k: num, taint: r.bit(name)}
		if v.Set {
			out = value{k: str, s: v.Str, taint: r.bit(name)}
		}
	case n == "hashCode" && self.k == str:
		out = value{k: num, n: javaHash(self.s), taint: self.taint}
	case n == "hashCode" && self.k == num && self.n == 0:
		return false, nil // a NullPointerException
	case (n == "equals" || n == "equalsIgnoreCase") && self.k == str:
		y := A0(A)
		switch {
		case y.k == str:
			eq := self.s == y.s
			if n == "equalsIgnoreCase" {
				eq = strings.EqualFold(self.s, y.s)
			}
			out = value{k: num, n: int64(b2i(eq)), taint: taint}
		case y.k == num && y.n == 0:
			out = value{k: num, taint: taint}
		}
	case (n == "equals" || n == "equalsIgnoreCase") && self.k == num && self.n == 0:
		return false, nil
	case self.k == hmap:
		key := A0(A)
		k, ok := mapKey(key)
		switch n {
		case "put":
			out = value{k: num}
			if ok {
				if old, had := self.ref.m[k]; had {
					out = old
				}
				if len(A) > 1 {
					self.ref.m[k] = A[1]
				}
			} else {
				self.ref.bad = true
			}
			self.ref.taint |= key.taint
		case "get":
			if ok && !self.ref.bad {
				out = value{k: num}
				if v, had := self.ref.m[k]; had {
					out = v
				}
				out.taint |= key.taint | self.ref.taint | self.taint
			}
		}
	case self.k == sbuf:
		switch n {
		case "<init>", "append":
			if len(A) > 0 {
				t := ""
				if len(pt) > 0 {
					t = pt[0]
				}
				s, ok := strOf(A[0], t)
				if !ok {
					self.ref.bad = true
				}
				self.ref.parts = append(self.ref.parts, value{k: str, s: s})
				self.ref.taint |= A[0].taint
			}
			out = self
		case "toString":
			if !self.ref.bad {
				var b strings.Builder
				for _, p := range self.ref.parts {
					b.WriteString(p.s)
				}
				out = value{k: str, s: b.String(), taint: self.ref.taint | self.taint}
			}
		}
	case n == "findViewById" && A0(A).k == num:
		out = value{k: view, n: int64(uint32(A0(A).n)), taint: A0(A).taint}
	case n == "getIdentifier" && len(A) >= 2 && A[0].k == str && A[1].k == str:
		id := uint32(0)
		if r.in.ID != nil {
			id = r.in.ID(A[1].s, A[0].s)
		}
		out = value{k: num, n: int64(id), taint: A[0].taint | A[1].taint}
	case (rt == "Landroid/graphics/Bitmap;" || rt == "Landroid/graphics/drawable/Drawable;") && resArg(A) != nil:
		a := resArg(A)
		out = value{k: img, n: int64(uint32(a.n)), taint: a.taint}
	case n == "createFromAsset" && len(A) >= 2 && A[1].k == str:
		out = value{k: font, s: A[1].s, taint: A[1].taint}
	case self.k == view && len(A) == 1:
		id := uint32(self.n)
		v := A[0]
		t := v.taint | w.path | self.taint
		switch {
		case n == "setImageResource" && v.k == num:
			x := w.fx.view(id)
			x.Img, x.Pic, x.PicTaint = true, 0, t
			if uint32(v.n)>>24 == 0x7f {
				x.Pic = uint32(v.n)
			}
		case (n == "setImageBitmap" || n == "setImageDrawable") && (v.k == num && v.n == 0 || v.k == img):
			x := w.fx.view(id)
			x.Img, x.Pic, x.PicTaint = true, 0, t
			if v.k == img && uint32(v.n)>>24 == 0x7f {
				x.Pic = uint32(v.n)
			}
		case n == "setText" && v.k == str:
			x := w.fx.view(id)
			x.Text, x.Str, x.TextTaint = true, v.s, t
		case n == "setTypeface" && v.k == font:
			x := w.fx.view(id)
			x.Font, x.FontTaint = v.s, t
		case n == "setVisibility" && v.k == num:
			x := w.fx.view(id)
			x.Vis, x.Visibility, x.VisTaint = true, int(v.n), t
		case n == "setOnClickListener" && v.k == obj && r.s.closer(v.s):
			if !containsID(w.fx.Close, id) {
				w.fx.Close = append(w.fx.Close, id)
			}
		}
	case rt == "Ljava/lang/String;" && len(A) == 1 && A[0].k == str:
		if s, ok := r.in.Strings[A[0].s]; ok {
			out = value{k: str, s: s, taint: A[0].taint}
		}
	}
	w.last = out
	return true, nil
}

// A0 is the first of A, or nothing.
func A0(A []value) value {
	if len(A) > 0 {
		return A[0]
	}
	return value{}
}

// mapKey is v as a map's key; false if it can't be one.
func mapKey(v value) (string, bool) {
	switch v.k {
	case str:
		return "s:" + v.s, true
	case num:
		return "n:" + strconv.FormatInt(v.n, 10), true
	}
	return "", false
}

// resArg is the first of A that is an app's resource id, 0x7f…; nil if
// none is.
func resArg(A []value) *value {
	for i := range A {
		if A[i].k == num && uint32(A[i].n)>>24 == 0x7f {
			return &A[i]
		}
	}
	return nil
}

func containsID(ids []uint32, id uint32) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}
