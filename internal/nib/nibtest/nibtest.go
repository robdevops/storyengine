// Package nibtest writes small compiled interface files for tests, as
// nib.Read reads them.
package nibtest

import (
	"encoding/binary"
	"math"
	"slices"
)

// Object is an object being written, what it has by each key: a whole
// number, a float64, a bool, bytes, text, a Ref to another object, or
// nil.
type Object struct {
	Class  string
	Values []Value
}

// Value is what an object has by a key.
type Value struct {
	Key string
	V   any
}

// Ref is an object's place.
type Ref uint32

var le = binary.LittleEndian

func count(b []byte, n int) []byte {
	for ; n > 0x7f; n >>= 7 {
		b = append(b, byte(n&0x7f))
	}
	return append(b, byte(n)|0x80)
}

// File is the file of objects.
func File(objects ...Object) []byte {
	var kinds, keys []string
	place := func(list *[]string, s string) int {
		if i := slices.Index(*list, s); i >= 0 {
			return i
		}
		*list = append(*list, s)
		return len(*list) - 1
	}
	var os, ks, vs, cs []byte
	n := 0
	for _, o := range objects {
		os = count(count(count(os, place(&kinds, o.Class)), n), len(o.Values))
		n += len(o.Values)
		for _, v := range o.Values {
			vs = count(vs, place(&keys, v.Key))
			switch x := v.V.(type) {
			case nil:
				vs = append(vs, 9)
			case int:
				vs = le.AppendUint32(append(vs, 2), uint32(x))
			case bool:
				vs = append(vs, 4)
				if x {
					vs[len(vs)-1] = 5
				}
			case float64:
				vs = le.AppendUint64(append(vs, 7), math.Float64bits(x))
			case Ref:
				vs = le.AppendUint32(append(vs, 10), uint32(x))
			case []byte:
				vs = append(count(append(vs, 8), len(x)), x...)
			}
		}
	}
	for _, k := range keys {
		ks = append(count(ks, len(k)), k...)
	}
	for _, k := range kinds {
		cs = append(append(count(count(cs, len(k)+1), 0), k...), 0) // none it falls back to
	}
	out := []byte("NIBArchive")
	at := len(out) + 10*4
	head := []int{1, 10}
	for _, p := range []struct {
		n int
		b []byte
	}{{len(objects), os}, {len(keys), ks}, {n, vs}, {len(kinds), cs}} {
		head = append(head, p.n, at)
		at += len(p.b)
	}
	for _, h := range head {
		out = le.AppendUint32(out, uint32(h))
	}
	return slices.Concat(out, os, ks, vs, cs)
}

// Screen is the file of a storyboard's screen: what the app calls it, its
// class, and its views' file.
func Screen(id, class, views string) []byte {
	f := &file{}
	f.add("NSObject")
	swap := f.add("UIClassSwapper", Value{"UIClassName", f.text(class)}, Value{"UINibName", f.text(views)})
	if id != "" {
		f.give(swap, "UIStoryboardIdentifier", f.text(id))
	}
	return File(f.objects...)
}

// View is a view being written: its class, where it is in the one it is
// in, and what else it has.
type View struct {
	Class      string
	X, Y, W, H float64
	Field      string // the field its screen keeps it in; "view" for the whole
	Sends      string // the message it sends its screen
	Picture    string
	Text, Font string
	Named      string     // its class, when the app has made its own of Class
	Shape      float64    // how wide it is for its height, if its layout says so
	Back       [4]float64 // red, green, blue and how much covers what is under
	More       []Value
	Kids       []View
}

type file struct{ objects []Object }

func (f *file) add(class string, vs ...Value) Ref {
	f.objects = append(f.objects, Object{class, vs})
	return Ref(len(f.objects) - 1)
}

func (f *file) give(to Ref, key string, v any) {
	f.objects[to].Values = append(f.objects[to].Values, Value{key, v})
}

func (f *file) text(s string) Ref { return f.add("NSString", Value{"NS.bytes", []byte(s)}) }

func (f *file) list(of []Ref) Ref {
	a := f.add("NSArray")
	for _, r := range of {
		f.give(a, "UINibEncoderEmptyKey", r)
	}
	return a
}

func numbers(ns ...float64) []byte {
	b := []byte{7}
	for _, n := range ns {
		b = le.AppendUint64(b, math.Float64bits(n))
	}
	return b
}

// Views is the file of the views in root, root with them.
func Views(root View) []byte {
	f := &file{}
	top := f.add("NSObject")
	owner := f.add("UIProxyObject")
	var links []Ref
	var view func(v View) Ref
	view = func(v View) Ref {
		class := v.Class
		if class == "" {
			class = "UIView"
		}
		at := f.add(class, Value{"UIBounds", numbers(0, 0, v.W, v.H)}, Value{"UICenter", numbers(v.X+v.W/2, v.H/2+v.Y)})
		if v.Picture != "" {
			f.give(at, "UIImage", f.add("UIImageNibPlaceholder", Value{"UIResourceName", f.text(v.Picture)}))
		}
		if v.Class == "UILabel" {
			f.give(at, "UIText", f.text(v.Text))
			f.give(at, "UIFont", f.add("UIFont", Value{"UIFontName", f.text(v.Font)}, Value{"UIFontPointSize", v.H}))
			f.give(at, "UITextColor", f.add("UIColor", Value{"UIWhite", 1.0}, Value{"UIAlpha", 1.0}))
		}
		if v.Back[3] > 0 {
			f.give(at, "UIBackgroundColor", f.add("UIColor", Value{"UIRed", v.Back[0]}, Value{"UIGreen", v.Back[1]}, Value{"UIBlue", v.Back[2]}, Value{"UIAlpha", v.Back[3]}))
		}
		if v.Class == "UIButton" && v.Text+v.Picture != "" {
			sign := f.add("UIButtonContent", Value{"UITitle", f.text(v.Text)})
			if v.Picture != "" {
				f.give(sign, "UIBackgroundImage", f.add("UIImageNibPlaceholder", Value{"UIResourceName", f.text(v.Picture)}))
			}
			f.give(at, "UIButtonStatefulContent", f.list([]Ref{f.add("NSNumber", Value{"NS.intval", 0}), sign}))
		}
		if v.Named != "" {
			f.give(at, "UIClassName", f.text(v.Named))
		}
		if v.Shape != 0 {
			f.add("NSLayoutConstraint", Value{"NSFirstItem", at}, Value{"NSFirstAttribute", 7}, Value{"NSSecondItem", at}, Value{"NSSecondAttribute", 8}, Value{"NSMultiplier", v.Shape})
		}
		for _, m := range v.More {
			f.give(at, m.Key, m.V)
		}
		var kids []Ref
		for _, k := range v.Kids {
			kids = append(kids, view(k))
		}
		f.give(at, "UISubviews", f.list(kids))
		if v.Field != "" {
			links = append(links, f.add("UIRuntimeOutletConnection", Value{"UILabel", f.text(v.Field)}, Value{"UISource", owner}, Value{"UIDestination", at}))
		}
		if v.Sends != "" {
			links = append(links, f.add("UIRuntimeEventConnection", Value{"UILabel", f.text(v.Sends)}, Value{"UISource", at}, Value{"UIDestination", owner}))
		}
		return at
	}
	view(root)
	f.give(top, "UINibConnectionsKey", f.list(links))
	return File(f.objects...)
}
