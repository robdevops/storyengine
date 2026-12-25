package unity

import "fmt"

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

// Sprite is a picture cut from a texture, or drawn as a mesh of coloured
// triangles, with no texture (mesh.go).
type Sprite struct {
	Name        string
	Rect        Rect
	Border      [4]float32 // left, bottom, right and top: what stretching keeps
	PerUnit     float32    // pixels a unit
	Pivot       [2]float32
	Texture     PPtr
	TextureRect Rect
	mesh        spriteMesh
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

// pictureVersion is the file's Unity version, whose layouts of
// textures and sprites are read here: an error if the file gives none,
// or one before oldest.
func (f *SFile) pictureVersion(oldest Version) (Version, error) {
	v, ok := ParseVersion(f.Unity)
	if !ok || !v.AtLeast(oldest) {
		return v, fmt.Errorf("%w: pictures of Unity %q", ErrFormat, f.Unity)
	}
	return v, nil
}

// pptr reads a reference to an object.
func (c *cursor) pptr() PPtr { return PPtr{FileID: c.i32(), PathID: int64(c.u64())} }

func (c *cursor) rect() Rect { return Rect{c.f32(), c.f32(), c.f32(), c.f32()} }

// Texture2D reads a texture's header, laid out as its file's version of
// Unity has it, from Unity 5.5 on.
func (f *SFile) Texture2D(o Object) (Texture2D, error) {
	var t Texture2D
	v, err := f.pictureVersion(Unity5_5)
	if err != nil {
		return t, err
	}
	since := v.AtLeast
	err = f.read(o, ClassTexture2D, func(c *cursor) {
		t.Name = c.str()
		if since(Unity2017_3) {
			c.i32() // forced fallback format
			c.u8()  // downscale fallback
			if since(Unity2020_2) {
				c.u8() // alpha channel optional
			}
			c.align()
		}
		t.Width, t.Height = c.i32(), c.i32()
		c.i32() // complete image size
		if since(Unity2020) {
			c.i32() // mips stripped
		}
		t.Format, t.Mips = c.i32(), c.i32()
		c.u8() // readable
		if since(Unity2020) {
			c.u8() // preprocessed
		}
		if since(Unity2019_3) {
			c.u8() // ignore the mipmap limit
		}
		if since(Unity2022_2) {
			c.align()
			c.str() // mipmap limit group
		}
		if since(Unity2018_2) {
			c.u8() // streaming mipmaps
		}
		c.align()
		if since(Unity2018_2) {
			c.i32() // streaming priority
		}
		c.skip(4 * 3) // image count, dimension, filter mode
		c.skip(4 * 2) // aniso, mip bias
		if since(Unity2017) {
			c.skip(4 * 3) // wrap u, v and w
		} else {
			c.i32() // wrap mode
		}
		c.skip(4 * 2) // lightmap format, color space
		if since(Unity2020_2) {
			c.bytes() // platform data
		}
		// Data starts after its length.
		t.dataAt = int64(c.p) + 4
		t.Data = c.bytes()
		if since(Unity2020) {
			t.StreamOffset = int64(c.u64())
		} else {
			t.StreamOffset = int64(c.u32())
		}
		t.StreamSize = int64(c.u32())
		t.Stream = c.str()
		whole(c)
	})
	return t, err
}

// Sizes of the parts of a sprite's mesh.
const (
	subMeshSize       = 44 // before Unity 2017.3, without a base vertex
	subMeshBaseVertex = 4
	matrixSize        = 64
	skinWeightSize    = 32 // four weights and four bone indexes
)

// Sprite reads a sprite, laid out as its file's version of Unity has
// it, from Unity 5.6 on.
func (f *SFile) Sprite(o Object) (Sprite, error) {
	var s Sprite
	v, err := f.pictureVersion(Unity5_6)
	if err != nil {
		return s, err
	}
	since := v.AtLeast
	err = f.read(o, ClassSprite, func(c *cursor) {
		s.Name = c.str()
		s.Rect = c.rect()
		c.skip(4 * 2) // offset
		for i := range s.Border {
			s.Border[i] = c.f32()
		}
		s.PerUnit = c.f32()
		s.Pivot = [2]float32{c.f32(), c.f32()}
		c.u32() // extrude
		c.u8()  // polygon
		c.align()
		if since(Unity2017) {
			c.skip(16 + 8) // render data key
			for range c.count(4) {
				c.str() // atlas tags
			}
			c.pptr() // atlas
		}
		s.Texture = c.pptr()
		c.pptr() // alpha texture
		if since(Unity2019) {
			for range c.count(16) {
				c.pptr()
				c.str() // secondary textures
			}
		}
		sub := subMeshSize
		if since(Unity2017_3) {
			sub += subMeshBaseVertex
		}
		s.mesh.subs = c.take(sub * c.count(sub))
		s.mesh.index = c.bytes()
		if !since(Unity2018) {
			c.u32() // current channels
		}
		s.mesh.count = int(c.u32())
		s.mesh.channels = c.take(4 * c.count(4))
		s.mesh.vertices = c.bytes()
		s.mesh.sub, s.mesh.order, s.mesh.floats = sub, c.order, since(Unity2019)
		if since(Unity2018) {
			c.skip(matrixSize * c.count(matrixSize)) // bind poses
			if !since(Unity2018_2) {
				c.skip(skinWeightSize * c.count(skinWeightSize)) // source skin
			}
		}
		s.TextureRect = c.rect()
		c.skip(4 * 2) // texture rect offset
		c.skip(4 * 2) // atlas rect offset
		c.u32()       // settings
		c.skip(4 * 4) // uv transform
		if since(Unity2017) {
			c.f32() // downscale multiplier
			for range c.count(4) {
				c.skip(8 * c.count(8)) // physics shape
			}
		}
		if since(Unity2018) {
			for range c.count(40) { // bones
				c.str()
				if since(Unity2021) {
					c.str() // guid
				}
				c.skip(4 * 3) // position
				c.skip(4 * 4) // rotation
				c.f32()       // length
				c.i32()       // parent
				if since(Unity2021) {
					c.u32() // colour
				}
			}
		}
		whole(c)
	})
	return s, err
}
