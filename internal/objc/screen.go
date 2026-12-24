package objc

import (
	"encoding/binary"
	"math"
	"slices"
	"strings"
)

// A screen of a Swift app's is an object of a class of its own, made
// with initWithCoder: and shown with viewDidLoad. Run one after the
// other on an object nothing is known of but its fields, they give what
// the screen's code puts in its views: which picture, what text.

// Class is a class of the app's.
type Class struct {
	Name    string
	app     *SwiftApp
	methods map[string]uint64 // where each method's code is
	fields  map[string]field
}

// field is one of an object's: where the app keeps how far in the object
// it is, and how far that is.
type field struct{ at, off uint64 }

// Class is the class called name, as the file calls it; nil if there is
// none.
func (a *SwiftApp) Class(name string) *Class {
	if a.f.classes == nil {
		a.f.classes = map[string]uint64{}
		a.f.readClasses()
	}
	ro := a.f.classes[name]
	if ro == 0 {
		return nil
	}
	c := &Class{Name: name, app: a, methods: map[string]uint64{}, fields: map[string]field{}}
	for _, m := range a.f.Methods {
		if m.Class == name && !m.Static {
			c.methods[m.Name] = m.At
		}
	}
	list := a.f.ptr(ro + 48)
	size, n := uint64(a.f.u32(list)), uint64(a.f.u32(list+4))
	if list == 0 || size < 24 || size > 1<<8 {
		return c
	}
	for k := range min(n, maxFields) {
		e := list + 8 + k*size
		at, name := a.f.ptr(e), a.f.cstring(a.f.ptr(e+8))
		if off := a.f.u32(at); at != 0 && name != "" && off < apart {
			c.fields[name] = field{at, uint64(off)}
		}
	}
	return c
}

const maxFields = 1 << 10

// Shown is what a screen's code sets of one of its views: the name of
// its picture, "" for none, if HasPic; its text, if HasText; whether it
// is hidden, if HasHidden.
type Shown struct {
	HasPic, HasText, HasHidden bool
	Pic, Text                  string
	Hidden                     bool
}

// ScreenHost is what a screen's code reads of the app it is in: the
// story's variables, the app's texts by their keys, the language of the
// story's as the app's files are named for it, and whether the app has a
// picture.
type ScreenHost struct {
	Get     func(variable string) (string, bool)
	Text    func(key string) (string, bool)
	Lang    string
	Picture func(name string) bool
}

// showing is a screen being opened.
type showing struct {
	obj    uint64
	views  map[uint64]string // the views, by how far in the object each is kept
	shown  map[string]*Shown
	host   ScreenHost
	langAt uint64 // where the app keeps the language
}

func (r *showing) texts() func(string) (string, bool) {
	if r == nil {
		return nil
	}
	return r.host.Text
}

// language is the language, if lo and hi are the two words of a string
// the app keeps and has not set: the only one there is.
func (r *showing) language(sw *swift, lo, hi uint64) (string, bool) {
	if r == nil || r.host.Lang == "" {
		return "", false
	}
	at := sw.from[lo]
	if at < sw.f.base || at >= heapAt || sw.from[hi] != at+8 || r.langAt != 0 && r.langAt != at {
		return "", false
	}
	r.langAt = at
	return r.host.Lang, true
}

// Show opens a screen of class c, whose views are the fields given, and
// gives what its code sets of each.
func (c *Class) Show(host ScreenHost, views []string) (map[string]*Shown, error) {
	open := c.methods["viewDidLoad"]
	if open == 0 {
		return nil, runErr("a screen without code of its own")
	}
	s := c.app.start(Host{Get: host.Get})
	r := &showing{obj: s.reg[20].n, views: map[uint64]string{}, shown: map[string]*Shown{}, host: host}
	for _, v := range views {
		if f, ok := c.fields[v]; ok {
			r.views[f.off] = v
		}
	}
	s.sw.scr = r
	for _, at := range []uint64{c.methods["initWithCoder:"], open} {
		if at == 0 {
			continue
		}
		s.clear(0, 30)
		s.reg[0], s.reg[2] = value{n: r.obj}, value{n: s.sw.unknown(0)}
		s.reg[30], s.reg[31] = value{n: clearedAt}, value{n: stack}
		if err := s.runSwift(at); err != nil {
			return nil, err
		}
	}
	return r.shown, nil
}

// The things of a screen's code, each at an address the run gives it by
// its kind and what it is.
const (
	viewThing    = "view "
	textThing    = "text "
	pictureThing = "picture "
)

// screenCall does the call of a library's function name, if it is one
// only a screen's code is known to make: false if it isn't.
func (s *state) screenCall(name string) (bool, error) {
	sw := s.sw
	give := func(ns ...uint64) (bool, error) {
		s.clear(0, 17)
		for k, n := range ns {
			s.reg[k] = value{n: n}
		}
		return true, nil
	}
	fail := func(err error) (bool, error) { return true, err }
	switch name {
	case "_swift_once", "_swift_unknownObjectWeakDestroy", "_swift_arrayDestroy", "_swift_setDeallocating":
		return give()
	case "_swift_getWitnessTable":
		return give(sw.library("how a type does what is asked"))
	case "_swift_initStackObject":
		return give(s.reg[1].n)
	case "_swift_getInitializedObjCClass":
		return give(s.reg[0].n)
	case "_objc_msgSendSuper2": // of the object its first word is
		v, err := sw.load(s.reg[0].n, 8)
		if err != nil {
			return fail(err)
		}
		return give(v.n)
	case "_swift_unknownObjectWeakInit", "_swift_unknownObjectWeakAssign":
		return give(s.reg[0].n)
	case "_swift_unknownObjectWeakLoadStrong":
		if v, ok := sw.scr.views[s.reg[0].n-sw.scr.obj]; ok {
			return give(sw.library(viewThing + v))
		}
		return give(0)
	case "_$ss18_DictionaryStorageC8allocate8capacityAByxq_GSi_tFZ": // static _DictionaryStorage.allocate(capacity:)
		if s.reg[0].n > maxScreenTable {
			return fail(runErr("too large a dictionary"))
		}
		return give(sw.dictionary(s.reg[0].n))
	case "_$sSS6appendyySSF": // String.append(_:)
		more, err := s.pair(0)
		if err != nil {
			return fail(err)
		}
		at := s.reg[20].n
		t, err := s.textAt(at)
		if err != nil {
			return fail(err)
		}
		s.clear(0, 17)
		return fail(s.putText(at, t+more))
	case swiftReplace:
		var t [3]string
		for k, r := range []int{20, 0, 1} {
			var err error
			if t[k], err = s.textAt(s.reg[r].n); err != nil {
				return fail(err)
			}
		}
		if t[1] == "" || s.reg[2].n != 0 || s.reg[5].n&1 == 0 {
			return fail(runErr("a string changed in a way it doesn't know"))
		}
		s.clear(0, 17)
		return fail(s.setText(0, strings.ReplaceAll(t[0], t[1], t[2])))
	case "_$ss11_StringGutsV4growyySiF": // _StringGuts.grow(_:)
		return give()
	case "_$sSS10uppercasedSSyF", "_$sSS10lowercasedSSyF":
		t, err := s.pair(0)
		if err != nil {
			return fail(err)
		}
		if t = strings.ToLower(t); name == "_$sSS10uppercasedSSyF" {
			t = strings.ToUpper(t)
		}
		s.clear(0, 17)
		return fail(s.setText(0, t))
	case swiftBridge:
		t, err := s.pair(0)
		if err != nil {
			return fail(err)
		}
		return give(sw.library(textThing + t))
	case "_objc_msgSend":
		return fail(s.screenSend())
	}
	return false, nil
}

const maxScreenTable = 1 << 9

// swiftReplace is StringProtocol.replacingOccurrences(of:with:options:range:).
const swiftReplace = "_$sSy10FoundationE20replacingOccurrences2of4with7options5rangeSSqd___qd_0_So22NSStringCompareOptionsVSnySS5IndexVGSgtSyRd__SyRd_0_r0_lF"

// textAt is the string whose two words are at address at.
func (s *state) textAt(at uint64) (string, error) {
	lo, err := s.sw.load(at, 8)
	if err != nil {
		return "", err
	}
	hi, err := s.sw.load(at+8, 8)
	if err != nil {
		return "", err
	}
	return s.sw.text(lo.n, hi.n)
}

// putText makes the string at address at t.
func (s *state) putText(at uint64, t string) error {
	lo, hi, err := s.sw.words(t)
	if err != nil {
		return err
	}
	if err := s.sw.store(at, 8, lo); err != nil {
		return err
	}
	return s.sw.store(at+8, 8, hi)
}

// dictionary makes an empty dictionary that can hold n strings by
// strings, or by less.
func (sw *swift) dictionary(n uint64) uint64 {
	scale := uint64(1)
	for 3<<scale < n*4 {
		scale++
	}
	places := uint64(1) << scale
	at := sw.make(tableTaken + max(8, places/8))
	sw.put64(at+tableCapacity, places*3/4)
	sw.put(at+tableScale, byte(scale))
	sw.put64(at+tableKeys, sw.make(places*16))
	sw.put64(at+tableValues, sw.make(places*16))
	if places < 64 { // the places past the last are marked, so none looks for one there
		sw.put64(at+tableTaken, math.MaxUint64<<places)
	}
	return at
}

// empty fills in the library's array or dictionary called name, at
// address at, that has nothing in it.
func (sw *swift) empty(at uint64, name string) {
	switch name {
	case "__swiftEmptyArrayStorage":
		sw.put64(at+0x10, 0) // how many it holds
	case "__swiftEmptyDictionarySingleton":
		sw.put64(at+tableCount, 0)
		sw.put64(at+tableCapacity, 0)
		sw.put(at+tableScale, 0)
		sw.put64(at+tableTaken, math.MaxUint64-1)
	}
}

// screenSend answers the message of register 1 to the thing in register
// 0: a picture is given by its name, and what a view is given is kept.
// Any other set is let be, and what any other gives isn't to be used.
func (s *state) screenSend() error {
	sw := s.sw
	sel := sw.f.cstring(s.reg[1].n)
	to, arg := s.reg[0].n, s.reg[2].n
	thing := func(n uint64, kind string) (string, bool) { return strings.CutPrefix(sw.names[n], kind) }
	give := func(n uint64) error {
		s.clear(0, 17)
		s.reg[0] = value{n: n}
		return nil
	}
	if to == 0 {
		s.vec[0] = 0
		return give(0)
	}
	if sel == "imageNamed:" {
		name, ok := thing(arg, textThing)
		if !ok {
			return runErr("a picture whose name it doesn't know")
		}
		if sw.scr.host.Picture == nil || !sw.scr.host.Picture(name) {
			return give(0)
		}
		return give(sw.library(pictureThing + name))
	}
	name, ok := thing(to, viewThing)
	if ok && slices.Contains([]string{"setImage:", "setText:", "setHidden:"}, sel) {
		v := sw.scr.shown[name]
		if v == nil {
			v = &Shown{}
			sw.scr.shown[name] = v
		}
		known := arg == 0
		switch sel {
		case "setImage:":
			v.HasPic, v.Pic = true, ""
			if !known {
				v.Pic, known = thing(arg, pictureThing)
			}
		case "setText:":
			v.HasText, v.Text = true, ""
			if !known {
				v.Text, known = thing(arg, textThing)
			}
		default:
			known = !vague(arg)
			v.HasHidden, v.Hidden = true, arg&0xff != 0
		}
		if !known {
			return runErr("%s of what it knows nothing of", sel)
		}
		s.clear(0, 17)
		return nil
	}
	if !strings.HasPrefix(sel, "set") {
		return runErr("a message it doesn't know, %s", sel)
	}
	s.clear(0, 17)
	return nil
}

// Opens is the screens, by the name a storyboard has each by, that the
// app opens when a button sends an object of class c the message sel.
func (c *Class) Opens(sel string) []string {
	var out []string
	for _, t := range c.app.within(c.methods[sel], maxWithin) {
		if slices.ContainsFunc(t.uses, func(u swiftUse) bool { return u.sel == "instantiateViewControllerWithIdentifier:" }) {
			out = append(out, t.strs...)
		}
	}
	return out
}

// Reads is the story's variables the code that shows a screen of class c
// names, with no "$".
func (c *Class) Reads() []string {
	var out []string
	for _, t := range c.app.within(c.methods["viewDidLoad"], maxWithin) {
		for _, s := range t.strs {
			if v, ok := strings.CutPrefix(s, "$"); ok && v != "" && !slices.Contains(out, v) {
				out = append(out, v)
			}
		}
	}
	return out
}

// Hides is the strings of the app's functions that hide or show the view
// c's objects keep as the field called view, and whether there are any.
func (c *Class) Hides(view string) (strs []string, any bool) {
	at := c.fields[view].at
	if at == 0 {
		return nil, false
	}
	for _, f := range c.app.Funcs {
		if !f.loads(at) {
			continue
		}
		if t := f.trace(nil, 0); slices.ContainsFunc(t.uses, func(u swiftUse) bool { return u.sel == "setHidden:" }) {
			strs, any = append(strs, t.strs...), true
		}
	}
	return strs, any
}

// maxWithin is how many calls deep a method's code is looked in.
const maxWithin = 3

// within is the traces of the function at address at and those of the
// app's it calls, no more than depth calls deep, in the order met.
func (a *SwiftApp) within(at uint64, depth int) []swiftTrace {
	var out []swiftTrace
	seen := map[uint64]bool{}
	for next := []uint64{at}; len(next) > 0 && depth >= 0; depth-- {
		var more []uint64
		for _, at := range next {
			f := a.Func(at)
			if f == nil || seen[at] {
				continue
			}
			seen[at] = true
			t := f.trace(nil, 0)
			out = append(out, t)
			for _, u := range t.uses {
				more = append(more, u.to)
			}
		}
		next = more
	}
	return out
}

// loads is whether f's code reads what is at address at.
func (f *Func) loads(at uint64) bool {
	var reg registers
	for i := 0; i+4 <= len(f.code); i += 4 {
		w, pc := binary.LittleEndian.Uint32(f.code[i:]), f.At+uint64(i)
		switch {
		case w&0x3b000000 == 0x18000000: // ldr, of a place near
			if pc+uint64(int64(w>>5&0x7ffff)<<45>>43) == at {
				return true
			}
		case w&0x3bc00000 == 0x39400000 || w&0x3bc00000 == 0x39800000: // ldr, ldrsw
			if b := reg.get(w >> 5 & 31); w>>5&31 != 31 && b.kind == heldNumber && b.n+uint64(w>>10&4095)<<(w>>30) == at {
				return true
			}
		case w&0xfc000000 == 0x94000000, w&0xfffffc1f == 0xd63f0000: // bl, blr
			reg.after(-1)
		}
		reg.step(f.app.f, w, pc)
	}
	return false
}
