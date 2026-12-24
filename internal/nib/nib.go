// Package nib reads a compiled interface file of an iPhone app's, a
// .nib as Xcode writes them, an archive of objects, and draws the views
// it holds: each where the file has it, with its colour, picture or
// text, and what the app's code has set of it since.
package nib

import (
	"encoding/binary"
	"errors"
	"math"
	"slices"
	"strings"
)

// Magic starts a file this package reads.
const Magic = "NIBArchive"

// ErrFormat is a file that isn't such an archive, or is damaged.
var ErrFormat = errors.New("not a NIBArchive, or a damaged one")

// Nib is an archive's objects; each refers to others by their place.
type Nib struct{ objects []object }

type object struct {
	class  string
	values []value
}

type value struct {
	key string
	v   any // int64, float64, bool, []byte, ref or nil
}

type ref uint32

const (
	headerSize = len(Magic) + 10*4
	maxObjects = 1 << 16
)

// The kinds of value.
const (
	kindInt8 = iota
	kindInt16
	kindInt32
	kindInt64
	kindFalse
	kindTrue
	kindFloat
	kindDouble
	kindData
	kindNil
	kindRef
)

type cursor struct {
	b   []byte
	bad bool
}

// next is the next n bytes, nil past the end.
func (c *cursor) next(n uint64) []byte {
	if c.bad || n > uint64(len(c.b)) {
		c.bad = true
		return nil
	}
	b := c.b[:n]
	c.b = c.b[n:]
	return b
}

// count is the next whole number: seven bits a byte, the lowest first,
// the last with its top bit set.
func (c *cursor) count() uint64 {
	var n uint64
	for shift := 0; shift < 35; shift += 7 {
		b := c.next(1)
		if b == nil {
			return 0
		}
		n |= uint64(b[0]&0x7f) << shift
		if b[0]&0x80 != 0 {
			return n
		}
	}
	c.bad = true
	return 0
}

// Read reads the archive b.
func Read(b []byte) (*Nib, error) {
	if len(b) < headerSize || !strings.HasPrefix(string(b[:len(Magic)]), Magic) {
		return nil, ErrFormat
	}
	var head [10]uint32 // two versions, then how many there are and where, of objects, keys, values and classes
	for k := range head {
		head[k] = binary.LittleEndian.Uint32(b[len(Magic)+4*k:])
	}
	part := func(k int) (*cursor, int, bool) {
		n, at := head[k], head[k+1]
		if n > maxObjects || uint64(at) > uint64(len(b)) || uint64(n) > uint64(len(b))-uint64(at) { // each takes a byte or more
			return nil, 0, false
		}
		return &cursor{b: b[at:]}, int(n), true
	}
	objects, nObjects, ok1 := part(2)
	keys, nKeys, ok2 := part(4)
	values, nValues, ok3 := part(6)
	classes, nClasses, ok4 := part(8)
	if !ok1 || !ok2 || !ok3 || !ok4 {
		return nil, ErrFormat
	}
	names := make([]string, nKeys)
	for k := range names {
		names[k] = string(keys.next(keys.count()))
	}
	kinds := make([]string, nClasses)
	for k := range kinds {
		n := classes.count()
		classes.next(4 * classes.count())
		kinds[k] = strings.TrimRight(string(classes.next(n)), "\x00")
	}
	all := make([]value, nValues)
	for k := range all {
		key := values.count()
		if key >= uint64(len(names)) {
			return nil, ErrFormat
		}
		all[k] = value{names[key], values.value()}
	}
	out := &Nib{objects: make([]object, nObjects)}
	for k := range out.objects {
		class, first, n := objects.count(), objects.count(), objects.count()
		if class >= uint64(len(kinds)) || first > uint64(len(all)) || n > uint64(len(all))-first {
			return nil, ErrFormat
		}
		out.objects[k] = object{kinds[class], all[first:][:n]}
	}
	if keys.bad || classes.bad || values.bad || objects.bad {
		return nil, ErrFormat
	}
	return out, nil
}

func (c *cursor) value() any {
	kind := c.next(1)
	if kind == nil {
		return nil
	}
	word := func(n uint64) uint64 {
		var w [8]byte
		copy(w[:], c.next(n))
		return binary.LittleEndian.Uint64(w[:])
	}
	switch kind[0] {
	case kindInt8:
		return int64(int8(word(1)))
	case kindInt16:
		return int64(int16(word(2)))
	case kindInt32:
		return int64(int32(word(4)))
	case kindInt64:
		return int64(word(8))
	case kindFalse, kindTrue:
		return kind[0] == kindTrue
	case kindFloat:
		return float64(math.Float32frombits(uint32(word(4))))
	case kindDouble:
		return math.Float64frombits(word(8))
	case kindData:
		return c.next(c.count())
	case kindRef:
		return ref(word(4))
	case kindNil:
		return nil
	}
	c.bad = true
	return nil
}

// get is what object k has by key; nil for none.
func (n *Nib) get(k int, key string) any {
	if k < 0 || k >= len(n.objects) {
		return nil
	}
	for _, v := range n.objects[k].values {
		if v.key == key {
			return v.v
		}
	}
	return nil
}

// to is the place of the object that object k has by key; -1 for none.
func (n *Nib) to(k int, key string) int {
	if r, ok := n.get(k, key).(ref); ok && int64(r) < int64(len(n.objects)) {
		return int(r)
	}
	return -1
}

func (n *Nib) class(k int) string {
	if k < 0 || k >= len(n.objects) {
		return ""
	}
	return n.objects[k].class
}

// text is the string object k has by key; "" for none.
func (n *Nib) text(k int, key string) string {
	b, _ := n.get(n.to(k, key), "NS.bytes").([]byte)
	return string(b)
}

func (n *Nib) number(k int, key string) float64 {
	switch v := n.get(k, key).(type) {
	case int64:
		return float64(v)
	case float64:
		return v
	}
	return 0
}

func (n *Nib) whether(k int, key string) bool {
	switch v := n.get(k, key).(type) {
	case bool:
		return v
	case int64:
		return v != 0
	}
	return false
}

// list is the places of the objects that the array, or the keys and
// values of the dictionary, at object k's key holds.
func (n *Nib) list(k int, key string) []int {
	at := n.to(k, key)
	if at < 0 {
		return nil
	}
	var out []int
	for _, v := range n.objects[at].values {
		if r, ok := v.v.(ref); ok && v.key == "UINibEncoderEmptyKey" && int64(r) < int64(len(n.objects)) {
			out = append(out, int(r))
		}
	}
	return out
}

// numbers is the size numbers object k has by key, each finite; nil for
// none.
func (n *Nib) numbers(k int, key string, size int) []float64 {
	b, _ := n.get(k, key).([]byte)
	const doubles = 7
	if len(b) != 1+8*size || b[0] != doubles {
		return nil
	}
	out := make([]float64, size)
	for i := range out {
		out[i] = math.Float64frombits(binary.LittleEndian.Uint64(b[1+8*i:]))
		if math.IsNaN(out[i]) || math.Abs(out[i]) > maxPlace {
			return nil
		}
	}
	return out
}

const maxPlace = 1 << 16 // the furthest a view is from another, in points

// Controller is a screen of a storyboard's: what the app calls it, its
// class, and its views' file.
type Controller struct{ ID, Class, Views string }

// Controller is the screen n holds, if it holds one.
func (n *Nib) Controller() (Controller, bool) {
	for k, o := range n.objects {
		if o.class != "UIClassSwapper" {
			continue
		}
		c := Controller{ID: n.text(k, "UIStoryboardIdentifier"), Class: n.text(k, "UIClassName"), Views: n.text(k, "UINibName")}
		if c.Class != "" && c.Views != "" {
			return c, true
		}
	}
	return Controller{}, false
}

// Action is a message a view, or button, sends its screen when it is
// used.
type Action struct {
	View   int
	Method string
}

// Outlets is the views n's screen keeps, by the field it keeps each in,
// and Actions the messages they send it.
func (n *Nib) Outlets() (map[string]int, []Action) {
	outlets, actions := map[string]int{}, []Action{}
	for _, k := range n.list(0, "UINibConnectionsKey") {
		label, from, to := n.text(k, "UILabel"), n.to(k, "UISource"), n.to(k, "UIDestination")
		switch {
		case label == "" || from < 0 || to < 0:
		case n.class(k) == "UIRuntimeOutletConnection" && n.class(from) == proxy:
			outlets[label] = to
		case n.class(k) == "UIRuntimeEventConnection" && n.class(to) == proxy:
			actions = append(actions, Action{from, label})
		}
	}
	return outlets, actions
}

// proxy is the class of what stands in a file for an object outside it.
const proxy = "UIProxyObject"

// Hidden is whether the view, or one it is in, is hidden as the file has
// it.
func (n *Nib) Hidden(view int) bool {
	hidden := false
	var walk func(v *View, in bool)
	walk = func(v *View, in bool) {
		in = in || v.Hidden
		if v.ID == view {
			hidden = in
		}
		for _, k := range v.Kids {
			walk(k, in)
		}
	}
	if v := n.View(); v != nil {
		walk(v, false)
	}
	return hidden
}

// Pictures is the names of the pictures n's views show.
func (n *Nib) Pictures() []string {
	var out []string
	for k, o := range n.objects {
		if o.class == "UIImageNibPlaceholder" {
			if name := n.text(k, "UIResourceName"); name != "" && !slices.Contains(out, name) {
				out = append(out, name)
			}
		}
	}
	return out
}
