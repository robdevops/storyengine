package unitytest

import "math"

// Ref is a reference to an object: File 0 is the same file, n the nth
// external.
type Ref struct {
	File int32
	Path int64
}

// PPtr writes a reference.
func (w *W) PPtr(r Ref) *W { return w.I32(r.File).U64(uint64(r.Path)) }

// MonoBehaviour is a script object's data: its header, then body, the
// script's own fields.
func MonoBehaviour(obj, script Ref, name string, body []byte) []byte {
	var w W
	return w.PPtr(obj).U8(1).Align().PPtr(script).Str(name).Raw(body).Out()
}

// MonoScript is a script's data.
func MonoScript(name, class, namespace, assembly string) []byte {
	var w W
	return w.Str(name).I32(0).Raw(make([]byte, 16)).Str(class).Str(namespace).Str(assembly).U8(0).Out()
}

// GameObject is a game object's data.
func GameObject(name string, components ...Ref) []byte {
	var w W
	w.I32(int32(len(components)))
	for _, c := range components {
		w.PPtr(c)
	}
	return w.I32(5).Str(name).U16(0).U8(1).Align().Out()
}

// TextAsset is a text asset's data.
func TextAsset(name string, data []byte) []byte {
	var w W
	return w.Str(name).Bytes(data).Out()
}

// Font is the data of a font whose file is file, with one character on
// its texture and one kerned pair.
func Font(name string, file []byte) []byte {
	var w W
	w.Str(name).F32(1).PPtr(Ref{}).F32(16).PPtr(Ref{}) // line spacing, material, size, texture
	w.Raw(make([]byte, 4*5))                           // first character, tracking, spacing, padding, case
	w.I32(1).Raw(make([]byte, 44))
	w.I32(1).Raw(make([]byte, 8))
	return w.F32(1).Bytes(file).F32(12).Out() // pixel scale, the file, ascent
}

// BuildSettings is the data of a build's settings, its scenes in order.
func BuildSettings(scenes ...string) []byte {
	var w W
	w.I32(int32(len(scenes)))
	for _, s := range scenes {
		w.Str(s)
	}
	return w.I32(0).Str("version").Out()
}

// AudioClip is the data of a sound clip whose sound is size bytes from
// offset of the file source.
func AudioClip(name, source string, offset, size uint64) []byte {
	var w W
	w.Str(name).I32(0).I32(1).I32(44100).I32(16).F32(1) // load type, channels, rate, bits, length
	w.U8(0).U8(0).Align()                               // tracker, ambisonic
	w.I32(0).U8(1).U8(0).U8(0).Align()                  // subsound; preload, in the background, legacy 3D
	return w.Str(source).U64(offset).U64(size).I32(1).Out()
}

// Texture is a texture of Unity 2019.1, or of the version Unity names,
// one of 2017.4, 2019.1 and 2022.3: its pixels in data, or in the
// resource file stream at offset off.
type Texture struct {
	Name                  string
	Width, Height, Format int32
	Data                  []byte
	Stream                string
	Offset, Size          uint32
	Unity                 string
}

// Bytes is the texture's data.
func (t Texture) Bytes() []byte {
	var w W
	switch t.Unity {
	case "2017.4":
		w.Str(t.Name).I32(-1).U8(0).Align()
		w.I32(t.Width).I32(t.Height).I32(int32(len(t.Data))).I32(t.Format).I32(1)
		w.U8(0).Align()
		w.I32(1).I32(2)                             // image count, dimension
		w.I32(1).I32(1).F32(0).I32(1).I32(1).I32(0) // filter, aniso, bias, wraps
		w.I32(6).I32(1)                             // lightmap format, color space
		return w.Bytes(t.Data).U32(t.Offset).U32(t.Size).Str(t.Stream).Out()
	case "2022.3":
		w.Str(t.Name).I32(-1).U8(0).U8(1).Align()
		w.I32(t.Width).I32(t.Height).I32(int32(len(t.Data))).I32(0).I32(t.Format).I32(1)
		w.U8(0).U8(0).U8(0).Align().Str("group") // readable, preprocessed, ignore limit
		w.U8(0).Align().I32(0)                   // streaming mipmaps and priority
		w.I32(1).I32(2)
		w.I32(1).I32(1).F32(0).I32(1).I32(1).I32(0)
		w.I32(6).I32(1)
		w.Bytes([]byte{7}) // platform data
		return w.Bytes(t.Data).U64(uint64(t.Offset)).U32(t.Size).Str(t.Stream).Out()
	}
	w.Str(t.Name).I32(-1).U8(0).Align()
	w.I32(t.Width).I32(t.Height).I32(int32(len(t.Data))).I32(t.Format).I32(1)
	w.U8(0).U8(0).Align()
	w.I32(0).I32(1).I32(2) // streaming priority, image count, dimension
	w.I32(1).I32(1).F32(0).I32(1).I32(1).I32(0).I32(6).I32(1)
	return w.Bytes(t.Data).U32(t.Offset).U32(t.Size).Str(t.Stream).Out()
}

// Sprite is a sprite of Unity 2019.1, or of the version Unity names, one
// of 2017.4, 2019.1 and 2022.3, with a little mesh, a bone and a physics
// shape for the reader to skip.
type Sprite struct {
	Name              string
	Rect, TextureRect [4]float32
	Texture           Ref
	Unity             string
	Border            [4]float32 // left, bottom, right and top
	// Mesh is, but in Unity 2017.4, the corners of its triangles, across and
	// up from its middle in units of 100 pixels, for one with no Texture,
	// and Tint their colour.
	Mesh []float32
	Tint [4]uint8
}

// Bytes is the sprite's data.
func (s Sprite) Bytes() []byte {
	var w W
	rect := func(r [4]float32) {
		for _, v := range r {
			w.F32(v)
		}
	}
	old, late := s.Unity == "2017.4", s.Unity == "2022.3"
	w.Str(s.Name)
	rect(s.Rect)
	w.F32(0).F32(0) // offset
	rect(s.Border)
	w.F32(100).F32(0.5).F32(0.5)   // pixels to units, pivot
	w.U32(1).U8(1).Align()         // extrude, polygon
	w.Raw(make([]byte, 16)).U64(7) // render data key
	w.I32(1).Str("tag")            // atlas tags
	w.PPtr(Ref{})                  // atlas
	w.PPtr(s.Texture).PPtr(Ref{})  // texture, alpha texture
	if !old {
		w.I32(1).PPtr(Ref{}).Str("mask") // secondary textures
	}
	if s.Mesh != nil {
		s.mesh(&w)
	} else {
		w.I32(1).Raw(make([]byte, 48))              // submeshes
		w.Bytes([]byte("\x00\x01\x02\x02\x01\x00")) // index buffer
		if old {
			w.U32(3) // current channels
		}
		w.U32(4).I32(2).Raw(make([]byte, 8)) // vertex count, channels
		w.Bytes(make([]byte, 20))
	}
	if !old {
		w.I32(1).Raw(make([]byte, 64)) // bind poses
	}
	rect(s.TextureRect)
	w.F32(0).F32(0).F32(0).F32(0) // texture rect offset, atlas rect offset
	w.U32(0x40)
	rect([4]float32{1, 1, 0, 0}) // uv transform
	w.F32(1)
	w.I32(1).I32(2).Raw(make([]byte, 16)) // physics shape
	switch {
	case late:
		w.I32(1).Str("root").Str("guid").Raw(make([]byte, 28)).F32(1).I32(-1).U32(0xffffffff)
	case !old:
		w.I32(1).Str("root").Raw(make([]byte, 28)).F32(1).I32(-1)
	}
	return w.Out()
}

// mesh writes the sprite's Mesh: one submesh, and its vertices' places
// and colours.
func (s Sprite) mesh(w *W) {
	n := len(s.Mesh) / 2
	w.I32(1).U32(0).U32(uint32(n)).Raw(make([]byte, 40))
	var index, vertices W
	for i := range n {
		index.U16(uint16(i))
		vertices.F32(s.Mesh[2*i]).F32(s.Mesh[2*i+1]).F32(0).Raw(s.Tint[:])
	}
	w.Bytes(index.Out())
	w.U32(uint32(n)).I32(4).Raw([]byte{0, 0, 0, 3}).Raw(make([]byte, 8)).Raw([]byte{0, 12, 2, 4})
	w.Bytes(vertices.Out())
}

// Canvas is the data of a canvas that is on, on game object on, of the
// mode and order.
func Canvas(on Ref, mode int32, order int16) []byte {
	var w W
	return w.PPtr(on).U8(1).Align().I32(mode).Raw(make([]byte, 20)).U16(uint16(order)).U8(0).Out()
}

// Camera is the data of a camera on game object on, whose colour where
// nothing is is back, and which sees view degrees.
func Camera(on Ref, back [4]float32, view float32) []byte {
	var w W
	w.PPtr(on).U8(1).Align().I32(2)
	for _, v := range back {
		w.F32(v)
	}
	return w.Raw(make([]byte, 88)).F32(view).Raw(make([]byte, 60)).Out()
}

// Transform is a Transform's data: its game object, its children's
// transforms and its parent's. Rect adds the rest of a RectTransform,
// whose class is 224, with its Anchors, least and most, all in the middle
// if there are none.
type Transform struct {
	GameObject Ref
	Children   []Ref
	Father     Ref
	Rect       bool
	Anchors    []float32
	Turn       float64 // how far it is turned to the left, in degrees
}

// Bytes is the transform's data.
func (t Transform) Bytes() []byte {
	var w W
	half := t.Turn * math.Pi / 360
	w.PPtr(t.GameObject).F32(0).F32(0).F32(float32(math.Sin(half))).F32(float32(math.Cos(half))).F32(0).F32(0).F32(0).F32(1).F32(1).F32(1)
	w.I32(int32(len(t.Children)))
	for _, c := range t.Children {
		w.PPtr(c)
	}
	w.PPtr(t.Father)
	if t.Rect {
		for i := range 10 { // anchors, position, size and pivot
			if i < len(t.Anchors) {
				w.F32(t.Anchors[i])
				continue
			}
			w.F32(0.5)
		}
	}
	return w.Out()
}

// PlayerSettings is a build's player settings, as a player build of
// Unity 2019.1 has them, or of the version Unity names, one of 2017.1,
// 2019.1 and 2022.3 (its last patch releases, which give visionOS and
// tvOS versions of their own, always 1.0 here).
type PlayerSettings struct {
	Unity                     string // "2019.1" if empty
	Company, Product, Version string
	Category                  string // for the Mac App Store; "public.app-category.games" if empty
	Logos                     int    // of the splash screen
}

// Bytes is the object's data.
func (p PlayerSettings) Bytes() []byte {
	before, strs, between, after := 76, false, 52, 104
	switch p.Unity {
	case "2017.1":
		between = 44
	case "2022.3":
		before, strs, between, after = 124, true, 80, 144
	}
	category := p.Category
	if category == "" {
		category = "public.app-category.games"
	}
	var w W
	ints := func(size int) { // numbers and flags, none of them text
		for i := range size / 4 {
			w.I32(int32(i % 3 * 1024))
		}
	}
	ints(36)
	w.Str(p.Company).Str(p.Product)
	ints(104)
	w.I32(int32(p.Logos))
	ints(16 * p.Logos)
	ints(before)
	if strs {
		w.I32(0)
	}
	w.I32(6)
	ints(24)
	ints(between)
	w.Str(category)
	ints(after)
	if p.Unity == "2022.3" {
		w.Str("1.0").Str("1.0")
	}
	w.Str(p.Version).I32(0)
	ints(100)
	return w.Str("").I32(0).Str(p.Product).Str("alice").Out()
}
