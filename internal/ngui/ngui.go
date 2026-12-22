// Package ngui reads text that a Unity game built with NGUI keeps in its
// scenes and prefabs rather than in its code: the text of a label a
// script's field points at, and the lines of a widget whose labels the
// game shows as they were authored. It reads the owner's copy when the
// game is played; nothing it reads is kept.
//
// NGUI widgets are recognised by shape: a label is a script object whose
// saved fields hold a string mText, and a picture one whose fields hold a
// sprite, a sprite name or a texture.
package ngui

import (
	"errors"
	"fmt"
	"strings"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/layout"
)

var (
	// ErrFormat is returned when the game's objects aren't of the shape
	// expected: no object, or more than one, or a field that isn't there.
	ErrFormat = errors.New("ngui: not of the shape expected")
	// ErrPicture is returned when a widget read for its text shows a
	// picture.
	ErrPicture = errors.New("ngui: a picture, not text")
)

const (
	textField = "mText" // a label's text, as NGUI saves it
	// limitField is the most characters an input field takes, as NGUI
	// saves it: 0 or less for no limit.
	limitField = "characterLimit"
	// Bounds on a widget tree: its objects in all, and its depth.
	maxObjects = 4096
	maxDepth   = 64
	// classResourceManager is the native class of a build's table of
	// the objects Resources.Load can load, by path.
	classResourceManager = 147
)

// pictureFields are the saved fields of NGUI's widgets that draw a
// picture: a sprite of an atlas by name, a Unity sprite, or a texture.
var pictureFields = []string{"mSpriteName", "mSprite", "mTexture"}

// Reader reads widgets' text from a build whose script classes d holds.
type Reader struct {
	b *unity.Build
	d *clr.Domain
	l *layout.Layouts
}

// New is a reader of build b, with its code d.
func New(b *unity.Build, d *clr.Domain) *Reader {
	v, ok := unity.ParseVersion(b.Unity())
	if !ok {
		v = unity.Unity2019 // a build that doesn't say is read as the first one supported was
	}
	return &Reader{b: b, d: d, l: layout.NewFor(layout.CLR(d), v)}
}

// script is a script object of the build, read.
type script struct {
	f   *unity.SFile
	o   unity.Object
	mb  unity.MonoBehaviour
	ms  unity.MonoScript
	val layout.Value
}

// read reads script object o of f; false if it isn't one, or its class
// or fields can't be read.
func (r *Reader) read(f *unity.SFile, o unity.Object) (script, bool) {
	if o.ClassID != unity.ClassMonoBehaviour {
		return script{}, false
	}
	mb, err := f.MonoBehaviour(o)
	if err != nil {
		return script{}, false
	}
	ms, err := r.b.Script(f, mb)
	if err != nil {
		return script{}, false
	}
	n, err := r.l.Script(trimDLL(ms.Assembly), ms.Namespace, ms.Class)
	if err != nil {
		return script{}, false
	}
	v, err := layout.Decode(n, mb.Body)
	if err != nil {
		return script{}, false
	}
	return script{f: f, o: o, mb: mb, ms: ms, val: v}, true
}

// of reports whether script s is of class t.
func (s script) of(t *clr.Type) bool {
	ns, name := t.Full()
	return s.ms.Class == name && s.ms.Namespace == ns &&
		strings.EqualFold(trimDLL(s.ms.Assembly), t.Assembly.Name)
}

func trimDLL(asm string) string {
	if len(asm) > 4 && strings.EqualFold(asm[len(asm)-4:], ".dll") {
		return asm[:len(asm)-4]
	}
	return asm
}

// SceneLabel is the text of the label that field of the one object of
// its class in the build's scenes points at, as the scene saves it.
func (r *Reader) SceneLabel(field *clr.Field) (string, error) {
	scenes, err := r.b.Scenes()
	if err != nil {
		return "", err
	}
	var found []script
	for _, sc := range scenes {
		f, err := r.b.File(sc.File)
		if err != nil {
			return "", err
		}
		for _, o := range f.Objects() {
			if s, ok := r.read(f, o); ok && s.of(field.Type) {
				found = append(found, s)
			}
		}
	}
	if len(found) != 1 {
		return "", fmt.Errorf("%w: %d objects of the label's holder in the scenes", ErrFormat, len(found))
	}
	target, err := r.follow(found[0], field.Name)
	if err != nil {
		return "", err
	}
	text, kind := classify(target)
	switch kind {
	case label:
		return text, nil
	case picture:
		return "", ErrPicture
	}
	return "", fmt.Errorf("%w: the field doesn't point at a label", ErrFormat)
}

// InputLimit is the most characters the input fields in the build's
// scenes take, in UTF-16 code units, as NGUI saves it: 0 for no limit.
// An input field is a script object whose saved fields hold an int
// characterLimit. ErrFormat if the scenes have none, or not all take
// the same.
func (r *Reader) InputLimit() (int, error) {
	scenes, err := r.b.Scenes()
	if err != nil {
		return 0, err
	}
	limit, n := 0, 0
	for _, sc := range scenes {
		f, err := r.b.File(sc.File)
		if err != nil {
			return 0, err
		}
		for _, o := range f.Objects() {
			s, ok := r.read(f, o)
			if !ok {
				continue
			}
			v, ok := s.val.Field(limitField)
			if !ok || v.Kind != layout.KindInt {
				continue
			}
			l := int(max(v.Int, 0))
			if n > 0 && l != limit {
				return 0, fmt.Errorf("%w: input fields that take %d and %d characters", ErrFormat, limit, l)
			}
			limit, n = l, n+1
		}
	}
	if n == 0 {
		return 0, fmt.Errorf("%w: no input field in the scenes", ErrFormat)
	}
	return limit, nil
}

// PrefabTexts are the lines a widget shows: the text of each enabled
// label in the tree of the widget that field points at, in the tree's
// order, the empty ones left out. The field's object is the one of its
// class in the prefab that its class's code loads by Resources.Load.
// The widget's own game object is read whether or not it is saved
// active, as code turns such a widget on to show it; its descendants
// only if active. ErrPicture if the tree shows a picture, enabled;
// ErrFormat if code sets the text of one of its labels through a field
// of the holder.
func (r *Reader) PrefabTexts(field *clr.Field) ([]string, error) {
	p, ok := ResourcePath(field.Type)
	if !ok {
		return nil, fmt.Errorf("%w: no one resource the class loads", ErrFormat)
	}
	f, root, err := r.resource(p)
	if err != nil {
		return nil, err
	}
	var found []script
	if err := r.walk(f, root, false, func(s script) error {
		if s.of(field.Type) {
			found = append(found, s)
		}
		return nil
	}); err != nil {
		return nil, err
	}
	if len(found) != 1 {
		return nil, fmt.Errorf("%w: %d objects of the widget's holder in the prefab", ErrFormat, len(found))
	}
	target, err := r.follow(found[0], field.Name)
	if err != nil {
		return nil, err
	}
	type key struct {
		f  *unity.SFile
		id int64
	}
	var lines []string
	shown := map[key]bool{}
	err = r.walk(target.f, target.mb.GameObject, true, func(s script) error {
		text, kind := classify(s)
		switch {
		case !s.mb.Enabled:
		case kind == picture:
			return ErrPicture
		case kind == label && text != "":
			lines = append(lines, text)
			shown[key{s.f, s.o.PathID}] = true
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	// A label of the tree whose text code sets through a field of the
	// holder doesn't show what the prefab saves.
	for f := range textSet(r.d, field.Type) {
		if l, err := r.follow(found[0], f.Name); err == nil && shown[key{l.f, l.o.PathID}] {
			return nil, fmt.Errorf("%w: the code sets the text of a label of the widget", ErrFormat)
		}
	}
	if len(lines) == 0 {
		return nil, fmt.Errorf("%w: the widget holds no text", ErrFormat)
	}
	return lines, nil
}

// follow is the script object that field name of s points at.
func (r *Reader) follow(s script, name string) (script, error) {
	v, ok := s.val.Field(name)
	if !ok || v.Kind != layout.KindPPtr || v.PPtr.Null() {
		return script{}, fmt.Errorf("%w: no reference in the holder's field", ErrFormat)
	}
	f, o, err := r.b.Resolve(s.f, v.PPtr)
	if err != nil {
		return script{}, err
	}
	t, ok := r.read(f, o)
	if !ok {
		return script{}, fmt.Errorf("%w: the field's object can't be read", ErrFormat)
	}
	return t, nil
}

type kind uint8

const (
	other kind = iota
	label
	picture
)

// classify is what widget s is, and a label's text.
func classify(s script) (string, kind) {
	if v, ok := s.val.Field(textField); ok && v.Kind == layout.KindString {
		return v.String, label
	}
	for _, name := range pictureFields {
		if _, ok := s.val.Field(name); ok {
			return "", picture
		}
	}
	return "", other
}

// walk calls fn on each script object of the tree of game object g of
// f, depth first in the tree's order; with active, only on those of
// active game objects, g itself aside.
func (r *Reader) walk(f *unity.SFile, g unity.PPtr, active bool, fn func(script) error) error {
	seen := 0
	var visit func(f *unity.SFile, g unity.PPtr, depth int) error
	visit = func(f *unity.SFile, g unity.PPtr, depth int) error {
		if seen++; seen > maxObjects || depth > maxDepth {
			return fmt.Errorf("%w: the tree is too big", ErrFormat)
		}
		gf, gobj, err := r.b.Resolve(f, g)
		if err != nil {
			return err
		}
		obj, err := gf.GameObject(gobj)
		if err != nil {
			return err
		}
		if active && depth > 0 && !obj.Active {
			return nil
		}
		var children []unity.PPtr
		var from *unity.SFile
		for _, c := range obj.Components {
			cf, co, err := r.b.Resolve(gf, c)
			if err != nil {
				continue
			}
			switch co.ClassID {
			case unity.ClassTransform, unity.ClassRectTransform:
				t, err := cf.Transform(co)
				if err != nil {
					return err
				}
				children, from = t.Children, cf
			case unity.ClassMonoBehaviour:
				if s, ok := r.read(cf, co); ok {
					if err := fn(s); err != nil {
						return err
					}
				}
			}
		}
		for _, c := range children {
			tf, to, err := r.b.Resolve(from, c)
			if err != nil {
				return err
			}
			t, err := tf.Transform(to)
			if err != nil {
				return err
			}
			if err := visit(tf, t.GameObject, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	return visit(f, g, 0)
}

// resource is the game object that Resources.Load loads by path p, the
// case aside, as the build's resource table lists it.
func (r *Reader) resource(p string) (*unity.SFile, unity.PPtr, error) {
	gm, err := r.b.File("globalgamemanagers")
	if err != nil {
		return nil, unity.PPtr{}, err
	}
	var found []unity.PPtr
	for _, o := range gm.Objects() {
		if o.ClassID != classResourceManager {
			continue
		}
		raw, err := gm.Read(o)
		if err != nil {
			return nil, unity.PPtr{}, err
		}
		entries, err := container(raw)
		if err != nil {
			return nil, unity.PPtr{}, err
		}
		for _, e := range entries {
			if strings.EqualFold(e.path, p) {
				found = append(found, e.ref)
			}
		}
	}
	if len(found) != 1 {
		return nil, unity.PPtr{}, fmt.Errorf("%w: %d resources at the class's path", ErrFormat, len(found))
	}
	f, o, err := r.b.Resolve(gm, found[0])
	if err != nil {
		return nil, unity.PPtr{}, err
	}
	if o.ClassID != unity.ClassGameObject {
		return nil, unity.PPtr{}, fmt.Errorf("%w: the resource isn't a game object", ErrFormat)
	}
	return f, unity.PPtr{PathID: o.PathID}, nil
}

type entry struct {
	path string
	ref  unity.PPtr
}

// maxEntries bounds the entries of a resource table.
const maxEntries = 1 << 20

// container reads the resource table's first field, its paths and the
// objects they load. What follows it isn't needed.
func container(b []byte) ([]entry, error) {
	p := 0
	u32 := func() (uint32, bool) {
		if p+4 > len(b) {
			return 0, false
		}
		v := uint32(b[p]) | uint32(b[p+1])<<8 | uint32(b[p+2])<<16 | uint32(b[p+3])<<24
		p += 4
		return v, true
	}
	bad := fmt.Errorf("%w: the resource table is cut short", ErrFormat)
	n, ok := u32()
	if !ok || n > maxEntries || int(n) > len(b)/16 {
		return nil, bad
	}
	out := make([]entry, 0, n)
	for range n {
		l, ok := u32()
		if !ok || int(l) > len(b)-p {
			return nil, bad
		}
		path := string(b[p : p+int(l)])
		p = (p + int(l) + 3) &^ 3
		file, ok1 := u32()
		lo, ok2 := u32()
		hi, ok3 := u32()
		if !ok1 || !ok2 || !ok3 {
			return nil, bad
		}
		out = append(out, entry{path, unity.PPtr{FileID: int32(file), PathID: int64(uint64(hi)<<32 | uint64(lo))}})
	}
	return out, nil
}
