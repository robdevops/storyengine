package ngui

// This file reads the atlases of a Unity build made with NGUI, a
// third-party UI kit whose classes are compiled into the game's own
// code: each a list of named sprites in one texture, as a UIAtlas saves
// them, and the sprites' pictures.

import (
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"sync"

	"github.com/robdevops/storyengine/internal/crunch"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/layout"
)

// ErrAtlas is an atlas, material, texture or sprite that can't be read.
var ErrAtlas = errors.New("ngui: a damaged or unknown atlas")

// classMaterial is a Material's class id.
const classMaterial = 21

// maxTexture is the most bytes of pixels an atlas's texture is read
// with.
const maxTexture = 1 << 28

// maxSprites is the most sprites an atlas is read with.
const maxSprites = 1 << 16

// maxSide is the most pixels a sprite's picture, with its padding, is
// wide or high.
const maxSide = 1 << 13

// Sprite is a sprite of an atlas: its name, where it is in the texture,
// in pixels from the texture's top left corner as NGUI counts them, and
// the transparent border NGUI trimmed off it, which its picture gets
// back.
type Sprite struct {
	Name                                 string
	X, Y, W, H                           int
	PadLeft, PadRight, PadTop, PadBottom int
}

// Atlas is an atlas of a build: where it is, its sprites, and its
// texture, read when first asked for.
type Atlas struct {
	File    string // the file of the build it is in
	PathID  int64
	Sprites []Sprite

	b       *unity.Build
	tex     *unity.SFile // the texture's file and object
	texObj  unity.Object
	byName  map[string]int
	once    sync.Once
	picture *image.NRGBA
	err     error
}

// Atlases are the build's atlases: every script object, in every file of
// the build, whose class saves an atlas's fields, NGUI's sprite list
// (mSprites, each with a name, x, y, width and height) and its material,
// which names the texture. src describes the build's script classes, as
// for layout. An atlas whose material or texture can't be found is left
// out.
func Atlases(b *unity.Build, src layout.Source) ([]*Atlas, error) {
	v, ok := unity.ParseVersion(b.Unity())
	if !ok {
		v = unity.Unity2019
	}
	l := layout.NewFor(src, v)
	nodes := map[unity.MonoScript]*layout.Node{}
	var out []*Atlas
	for _, name := range b.Files() {
		f, err := b.File(name)
		if err != nil {
			continue
		}
		for _, o := range f.Objects() {
			if o.ClassID != unity.ClassMonoBehaviour {
				continue
			}
			mb, err := f.MonoBehaviour(o)
			if err != nil {
				continue
			}
			sc, err := b.Script(f, mb)
			if err != nil {
				continue
			}
			n, seen := nodes[sc]
			if !seen {
				if n, err = l.Script(sc.Assembly, sc.Namespace, sc.Class); err != nil || !atlasNode(n) {
					n = nil
				}
				nodes[sc] = n
			}
			if n == nil {
				continue
			}
			val, err := layout.Decode(n, mb.Body)
			if err != nil {
				continue
			}
			a, err := atlasOf(b, f, o, val)
			if err != nil {
				continue
			}
			out = append(out, a)
		}
	}
	return out, nil
}

// atlasNode reports whether a script class's layout n is an atlas's.
func atlasNode(n *layout.Node) bool {
	sp := n.Field("mSprites")
	if sp == nil || sp.Kind != layout.KindList || sp.Elem == nil || materialField(n) == "" {
		return false
	}
	for _, f := range []string{"name", "x", "y", "width", "height"} {
		if sp.Elem.Field(f) == nil {
			return false
		}
	}
	return true
}

// materialField is the name of an atlas layout's material field.
func materialField(n *layout.Node) string {
	for _, f := range []string{"material", "mMaterial"} {
		if m := n.Field(f); m != nil && m.Kind == layout.KindPPtr {
			return f
		}
	}
	return ""
}

// atlasOf is the atlas object o of file f saves as val.
func atlasOf(b *unity.Build, f *unity.SFile, o unity.Object, val layout.Value) (*Atlas, error) {
	a := &Atlas{File: f.Name, PathID: o.PathID, b: b, byName: map[string]int{}}
	sp, _ := val.Field("mSprites")
	if len(sp.Items) > maxSprites {
		return nil, ErrAtlas
	}
	for _, it := range sp.Items {
		s := Sprite{Name: str(it, "name"), X: num(it, "x"), Y: num(it, "y"), W: num(it, "width"), H: num(it, "height"),
			PadLeft: num(it, "paddingLeft"), PadRight: num(it, "paddingRight"),
			PadTop: num(it, "paddingTop"), PadBottom: num(it, "paddingBottom")}
		if s.W <= 0 || s.H <= 0 || s.X < 0 || s.Y < 0 || min(s.PadLeft, s.PadRight, s.PadTop, s.PadBottom) < 0 {
			continue
		}
		if _, dup := a.byName[s.Name]; !dup {
			a.byName[s.Name] = len(a.Sprites)
		}
		a.Sprites = append(a.Sprites, s)
	}
	if len(a.Sprites) == 0 {
		return nil, fmt.Errorf("%w: no sprites", ErrAtlas)
	}
	var mat unity.PPtr
	for _, name := range []string{"material", "mMaterial"} {
		if m, ok := val.Field(name); ok && m.Kind == layout.KindPPtr && !m.PPtr.Null() {
			mat = m.PPtr
			break
		}
	}
	mf, mo, err := b.Resolve(f, mat)
	if err != nil {
		return nil, err
	}
	tex, err := mainTexture(mf, mo)
	if err != nil {
		return nil, err
	}
	if a.tex, a.texObj, err = b.Resolve(mf, tex); err != nil {
		return nil, err
	}
	if a.texObj.ClassID != unity.ClassTexture2D {
		return nil, fmt.Errorf("%w: the material's texture is no texture", ErrAtlas)
	}
	return a, nil
}

func str(v layout.Value, name string) string {
	f, _ := v.Field(name)
	return f.String
}

func num(v layout.Value, name string) int {
	f, _ := v.Field(name)
	if f.Kind == layout.KindUint {
		return int(min(f.Uint, 1<<31-1))
	}
	return int(max(min(f.Int, 1<<31-1), -1<<31))
}

// mainTexture is the texture material o of file f draws with, its
// _MainTex, as every NGUI atlas shader names it. The saved properties
// come after fields whose layout changes with Unity's version, so the
// texture is found by its property's name, a length-prefixed string at
// a multiple of 4 followed by the texture's reference.
func mainTexture(f *unity.SFile, o unity.Object) (unity.PPtr, error) {
	if o.ClassID != classMaterial {
		return unity.PPtr{}, fmt.Errorf("%w: the atlas's material is no material", ErrAtlas)
	}
	b, err := f.Read(o)
	if err != nil {
		return unity.PPtr{}, err
	}
	const key = "_MainTex"
	for p := 0; p+4+len(key)+12 <= len(b); p += 4 {
		if binary.LittleEndian.Uint32(b[p:]) != uint32(len(key)) || string(b[p+4:p+4+len(key)]) != key {
			continue
		}
		q := (p + 4 + len(key) + 3) &^ 3
		if q+12 > len(b) {
			break
		}
		t := unity.PPtr{FileID: int32(binary.LittleEndian.Uint32(b[q:])), PathID: int64(binary.LittleEndian.Uint64(b[q+4:]))}
		if !t.Null() {
			return t, nil
		}
	}
	return unity.PPtr{}, fmt.Errorf("%w: the material has no main texture", ErrAtlas)
}

// Sprite is the atlas's sprite called name, the first if more.
func (a *Atlas) Sprite(name string) (Sprite, bool) {
	i, ok := a.byName[name]
	if !ok {
		return Sprite{}, false
	}
	return a.Sprites[i], true
}

// Texture is the atlas's texture, upright, read and decoded once.
func (a *Atlas) Texture() (*image.NRGBA, error) {
	a.once.Do(func() { a.picture, a.err = readTexture(a.b, a.tex, a.texObj) })
	return a.picture, a.err
}

// readTexture reads and decodes texture o of file f of build b.
func readTexture(b *unity.Build, f *unity.SFile, o unity.Object) (*image.NRGBA, error) {
	t, err := f.Texture2D(o)
	if err != nil {
		return nil, err
	}
	data := t.Data
	if t.Stream != "" && t.StreamSize > 0 {
		r, n, err := b.Resource(t.Stream)
		if err != nil {
			return nil, err
		}
		if t.StreamOffset < 0 || t.StreamSize > maxTexture || t.StreamOffset > n || t.StreamSize > n-t.StreamOffset {
			return nil, fmt.Errorf("%w: a texture past the end of %q", ErrAtlas, t.Stream)
		}
		data = make([]byte, t.StreamSize)
		if _, err := r.ReadAt(data, t.StreamOffset); err != nil {
			return nil, err
		}
	}
	return crunch.Texture(int(t.Format), int(t.Width), int(t.Height), data)
}

// Picture is sprite s's picture: its part of the atlas's texture, with
// its trimmed border back as transparent pixels. A sprite whose
// rectangle isn't inside the texture, or whose padding is wider or
// higher than the texture, is ErrAtlas.
func (a *Atlas) Picture(s Sprite) (*image.NRGBA, error) {
	m, err := a.Texture()
	if err != nil {
		return nil, err
	}
	w, h := m.Rect.Dx(), m.Rect.Dy()
	if s.X < 0 || s.Y < 0 || s.W > w-s.X || s.H > h-s.Y ||
		max(s.PadLeft, s.PadRight) > w || max(s.PadTop, s.PadBottom) > h {
		return nil, fmt.Errorf("%w: a sprite outside its %dx%d texture", ErrAtlas, w, h)
	}
	return Cut(m, s)
}

// Cut is sprite s's picture from upright texture m, as Atlas.Picture: the
// part of its rectangle that is in m, at its place in a picture of the
// sprite's size with its padding. A sprite with a negative size or
// padding, or whose picture would be over maxSide pixels wide or high,
// is ErrAtlas.
func Cut(m *image.NRGBA, s Sprite) (*image.NRGBA, error) {
	if min(s.W, s.H, s.PadLeft, s.PadRight, s.PadTop, s.PadBottom) < 0 ||
		s.W > maxSide || s.H > maxSide || s.PadLeft > maxSide-s.W || s.PadRight > maxSide-s.W-s.PadLeft ||
		s.PadTop > maxSide-s.H || s.PadBottom > maxSide-s.H-s.PadTop {
		return nil, fmt.Errorf("%w: a sprite of %dx%d with padding %d,%d,%d,%d", ErrAtlas,
			s.W, s.H, s.PadLeft, s.PadRight, s.PadTop, s.PadBottom)
	}
	out := image.NewNRGBA(image.Rect(0, 0, s.PadLeft+s.W+s.PadRight, s.PadTop+s.H+s.PadBottom))
	src := image.Rect(s.X, s.Y, s.X+s.W, s.Y+s.H).Intersect(m.Rect)
	for y := src.Min.Y; y < src.Max.Y; y++ {
		from := m.Pix[(y-m.Rect.Min.Y)*m.Stride+4*(src.Min.X-m.Rect.Min.X):][:4*src.Dx()]
		to := out.Pix[(s.PadTop+y-s.Y)*out.Stride+4*(s.PadLeft+src.Min.X-s.X):]
		copy(to, from)
	}
	return out, nil
}
