package unity

import (
	"fmt"
	"strings"
)

// PPtr is a reference to an object: FileID 0 is the same file, n is the
// file's nth external; PathID 0 is no object.
type PPtr struct {
	FileID int32
	PathID int64
}

// Null reports whether the reference is to no object.
func (p PPtr) Null() bool { return p.PathID == 0 }

// Rect is a rectangle in pixels or units.
type Rect struct{ X, Y, W, H float32 }

// MonoBehaviour is the native header of a script's object; Body is the
// script's own fields, serialized after it.
type MonoBehaviour struct {
	GameObject PPtr
	Enabled    bool
	Script     PPtr // to its MonoScript; null when the script is missing
	Name       string
	Body       []byte
}

// MonoScript names a script's class.
type MonoScript struct {
	Name, Class, Namespace, Assembly string
}

// GameObject is a game object: its components and name.
type GameObject struct {
	Components []PPtr
	Layer      int32
	Name       string
	Tag        uint16
	Active     bool
}

// Transform is where a game object is in its scene's tree: its game
// object, its children's transforms and its parent's, null at the top.
// A RectTransform, a UI object's, starts the same way.
type Transform struct {
	GameObject PPtr
	Children   []PPtr
	Father     PPtr
	Rect       *UIRect
}

// UIRect holds the authored placement of a RectTransform.
type UIRect struct {
	Rotation  [4]float32
	Scale     [3]float32
	AnchorMin [2]float32
	AnchorMax [2]float32
	Position  [2]float32
	Size      [2]float32
	Pivot     [2]float32
}

// TextAsset is a text or binary asset.
type TextAsset struct {
	Name string
	Data []byte
}

// Texture2D is a texture's header and where its pixels are: in Data, or
// in the resource file Stream names.
type Texture2D struct {
	Name                     string
	Width, Height            int32
	Format, Mips             int32
	Data                     []byte
	Stream                   string
	StreamOffset, StreamSize int64
	dataAt                   int64 // where Data starts in the object's data
}

// Sprite is a picture cut from a texture.
type Sprite struct {
	Name        string
	Rect        Rect
	Texture     PPtr
	TextureRect Rect
}

// read reads object o's data and calls fn on a cursor over it; fn's
// reads must use the object's data exactly.
func (f *SFile) read(o Object, class int32, fn func(c *cursor)) error {
	if o.ClassID != class {
		return fmt.Errorf("%w: class %d is not %d", ErrFormat, o.ClassID, class)
	}
	b, err := f.Read(o)
	if err != nil {
		return err
	}
	c := &cursor{b: b, order: f.order}
	fn(c)
	if c.err != nil {
		return c.err
	}
	return nil
}

// whole is an error unless c has read all of its data.
func whole(c *cursor) {
	if c.err == nil && c.p != len(c.b) {
		c.err = fmt.Errorf("%w: %d bytes left over", ErrFormat, len(c.b)-c.p)
	}
}

// MonoBehaviour reads a script object's header.
func (f *SFile) MonoBehaviour(o Object) (MonoBehaviour, error) {
	var m MonoBehaviour
	err := f.read(o, ClassMonoBehaviour, func(c *cursor) {
		m.GameObject = c.pptr()
		m.Enabled = c.u8() != 0
		c.align()
		m.Script = c.pptr()
		m.Name = c.str()
		if c.err == nil {
			m.Body = c.b[c.p:]
		}
	})
	return m, err
}

// MonoScript reads a script.
func (f *SFile) MonoScript(o Object) (MonoScript, error) {
	var s MonoScript
	err := f.read(o, ClassMonoScript, func(c *cursor) {
		s.Name = c.str()
		c.i32()    // execution order
		c.skip(16) // properties hash
		s.Class, s.Namespace, s.Assembly = c.str(), c.str(), c.str()
	})
	return s, err
}

// GameObject reads a game object.
func (f *SFile) GameObject(o Object) (GameObject, error) {
	var g GameObject
	err := f.read(o, ClassGameObject, func(c *cursor) {
		for range c.count(12) {
			g.Components = append(g.Components, c.pptr())
		}
		g.Layer = c.i32()
		g.Name = c.str()
		g.Tag = c.u16()
		g.Active = c.u8() != 0
		c.align()
		whole(c)
	})
	return g, err
}

// Transform reads a Transform's or a RectTransform's place in the tree;
// a RectTransform's authored rectangle is read when present.
func (f *SFile) Transform(o Object) (Transform, error) {
	class := int32(ClassTransform)
	if o.ClassID == ClassRectTransform {
		class = ClassRectTransform
	}
	var t Transform
	err := f.read(o, class, func(c *cursor) {
		t.GameObject = c.pptr()
		var rect UIRect
		for i := range rect.Rotation {
			rect.Rotation[i] = c.f32()
		}
		c.skip(12) // local position; the anchored position follows the hierarchy
		for i := range rect.Scale {
			rect.Scale[i] = c.f32()
		}
		for range c.count(12) {
			t.Children = append(t.Children, c.pptr())
		}
		t.Father = c.pptr()
		if class == ClassTransform {
			whole(c)
		} else if len(c.b)-c.p >= 40 {
			for _, pair := range []*[2]float32{&rect.AnchorMin, &rect.AnchorMax, &rect.Position, &rect.Size, &rect.Pivot} {
				pair[0], pair[1] = c.f32(), c.f32()
			}
			t.Rect = &rect
		}
	})
	return t, err
}

// TextAsset reads a text asset.
func (f *SFile) TextAsset(o Object) (TextAsset, error) {
	var t TextAsset
	err := f.read(o, ClassTextAsset, func(c *cursor) {
		t.Name = c.str()
		t.Data = c.bytes()
		whole(c)
	})
	return t, err
}

// BuildSettings reads the scene paths of a build, in build order: scene
// n is the file "leveln".
func (f *SFile) BuildSettings(o Object) ([]string, error) {
	var scenes []string
	err := f.read(o, ClassBuildSettings, func(c *cursor) {
		for range c.count(4) {
			scenes = append(scenes, c.str())
		}
	})
	return scenes, err
}

// unity2019_1 is an error unless the file is from Unity 2019.1, whose
// layouts of textures and sprites are the ones read here.
func (f *SFile) unity2019_1() error {
	if !strings.HasPrefix(f.Unity, "2019.1.") {
		return fmt.Errorf("%w: textures of Unity %q", ErrFormat, f.Unity)
	}
	return nil
}

// pptr reads a reference to an object.
func (c *cursor) pptr() PPtr { return PPtr{FileID: c.i32(), PathID: int64(c.u64())} }

func (c *cursor) rect() Rect { return Rect{c.f32(), c.f32(), c.f32(), c.f32()} }

// Texture2D reads a texture's header.
func (f *SFile) Texture2D(o Object) (Texture2D, error) {
	var t Texture2D
	if err := f.unity2019_1(); err != nil {
		return t, err
	}
	err := f.read(o, ClassTexture2D, func(c *cursor) {
		t.Name = c.str()
		c.i32() // forced fallback format
		c.u8()  // downscale fallback
		c.align()
		t.Width, t.Height = c.i32(), c.i32()
		c.i32() // complete image size
		t.Format, t.Mips = c.i32(), c.i32()
		c.u8() // readable
		c.u8() // streaming mipmaps
		c.align()
		c.skip(4 * 4) // streaming priority, image count, dimension, filter mode
		c.skip(4 * 7) // aniso, mip bias, wrap u, v and w, lightmap format, color space
		// Data starts after its length.
		t.dataAt = int64(c.p) + 4
		t.Data = c.bytes()
		t.StreamOffset, t.StreamSize = int64(c.u32()), int64(c.u32())
		t.Stream = c.str()
		whole(c)
	})
	return t, err
}

// Sprite reads a sprite.
func (f *SFile) Sprite(o Object) (Sprite, error) {
	var s Sprite
	if err := f.unity2019_1(); err != nil {
		return s, err
	}
	err := f.read(o, ClassSprite, func(c *cursor) {
		s.Name = c.str()
		s.Rect = c.rect()
		c.skip(4 * 2) // offset
		c.skip(4 * 4) // border
		c.skip(4 * 3) // pixels to units, pivot
		c.u32()       // extrude
		c.u8()        // polygon
		c.align()
		c.skip(16 + 8) // render data key
		for range c.count(4) {
			c.str() // atlas tags
		}
		c.pptr() // atlas
		s.Texture = c.pptr()
		c.pptr() // alpha texture
		for range c.count(16) {
			c.pptr()
			c.str() // secondary textures
		}
		c.skip(48 * c.count(48)) // submeshes
		c.bytes()                // index buffer
		c.u32()                  // vertex count
		c.skip(4 * c.count(4))   // channels
		c.bytes()                // vertex data
		c.skip(64 * c.count(64)) // bind poses
		s.TextureRect = c.rect()
		c.skip(4 * 2) // texture rect offset
		c.skip(4 * 2) // atlas rect offset
		c.u32()       // settings
		c.skip(4 * 4) // uv transform
		c.f32()       // downscale multiplier
		for range c.count(4) {
			c.skip(8 * c.count(8)) // physics shape
		}
		for range c.count(40) { // bones
			c.str()
			c.skip(4 * 3) // position
			c.skip(4 * 4) // rotation
			c.f32()       // length
			c.i32()       // parent
		}
		whole(c)
	})
	return s, err
}
