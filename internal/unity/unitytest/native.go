package unitytest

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

// BuildSettings is the data of a build's settings, its scenes in order.
func BuildSettings(scenes ...string) []byte {
	var w W
	w.I32(int32(len(scenes)))
	for _, s := range scenes {
		w.Str(s)
	}
	return w.I32(0).Str("version").Out()
}

// Texture is a texture of Unity 2019.1: its pixels in data, or in the
// resource file stream at offset off.
type Texture struct {
	Name                  string
	Width, Height, Format int32
	Data                  []byte
	Stream                string
	Offset, Size          uint32
}

// Bytes is the texture's data.
func (t Texture) Bytes() []byte {
	var w W
	w.Str(t.Name).I32(-1).U8(0).Align()
	w.I32(t.Width).I32(t.Height).I32(int32(len(t.Data))).I32(t.Format).I32(1)
	w.U8(0).U8(0).Align()
	w.I32(0).I32(1).I32(2) // streaming priority, image count, dimension
	w.I32(1).I32(1).F32(0).I32(1).I32(1).I32(0).I32(6).I32(1)
	return w.Bytes(t.Data).U32(t.Offset).U32(t.Size).Str(t.Stream).Out()
}

// Sprite is a sprite of Unity 2019.1, with a little mesh, a bone and a
// physics shape for the reader to skip.
type Sprite struct {
	Name              string
	Rect, TextureRect [4]float32
	Texture           Ref
}

// Bytes is the sprite's data.
func (s Sprite) Bytes() []byte {
	var w W
	rect := func(r [4]float32) {
		for _, v := range r {
			w.F32(v)
		}
	}
	w.Str(s.Name)
	rect(s.Rect)
	w.F32(0).F32(0)                      // offset
	rect([4]float32{})                   // border
	w.F32(100).F32(0.5).F32(0.5)         // pixels to units, pivot
	w.U32(1).U8(1).Align()               // extrude, polygon
	w.Raw(make([]byte, 16)).U64(7)       // render data key
	w.I32(1).Str("tag")                  // atlas tags
	w.PPtr(Ref{})                        // atlas
	w.PPtr(s.Texture).PPtr(Ref{})        // texture, alpha texture
	w.I32(1).PPtr(Ref{}).Str("mask")     // secondary textures
	w.I32(1).Raw(make([]byte, 48))       // submeshes
	w.Bytes([]byte{0, 1, 2, 2, 1, 0})    // index buffer
	w.U32(4).I32(2).Raw(make([]byte, 8)) // vertex count, channels
	w.Bytes(make([]byte, 20))
	w.I32(1).Raw(make([]byte, 64)) // bind poses
	rect(s.TextureRect)
	w.F32(0).F32(0).F32(0).F32(0) // texture rect offset, atlas rect offset
	w.U32(0x40)
	rect([4]float32{1, 1, 0, 0}) // uv transform
	w.F32(1)
	w.I32(1).I32(2).Raw(make([]byte, 16)) // physics shape
	w.I32(1).Str("root").Raw(make([]byte, 28)).F32(1).I32(-1)
	return w.Out()
}

// Transform is a Transform's data: its game object, its children's
// transforms and its parent's. Rect adds the rest of a RectTransform,
// whose class is 224.
type Transform struct {
	GameObject Ref
	Children   []Ref
	Father     Ref
	Rect       bool
}

// Bytes is the transform's data.
func (t Transform) Bytes() []byte {
	var w W
	w.PPtr(t.GameObject).F32(0).F32(0).F32(0).F32(1).F32(0).F32(0).F32(0).F32(1).F32(1).F32(1)
	w.I32(int32(len(t.Children)))
	for _, c := range t.Children {
		w.PPtr(c)
	}
	w.PPtr(t.Father)
	if t.Rect {
		for range 10 { // anchors, position, size and pivot
			w.F32(0.5)
		}
	}
	return w.Out()
}
