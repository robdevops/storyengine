package unity

import (
	"encoding/binary"
	"math"
)

// spriteMesh is a sprite's mesh, as its file has it.
type spriteMesh struct {
	subs, index        []byte
	channels, vertices []byte
	count, sub         int // the vertices, and the bytes of a submesh
	order              binary.ByteOrder
	floats             bool // the vertex formats are numbered as from Unity 2019 on
}

// MeshPoint is a corner of a triangle of a sprite's mesh, in the pixels
// of the sprite's Rect from its lower left, and its colour.
type MeshPoint struct {
	X, Y  float64
	Color [4]float64
}

// The channels of a mesh's vertices read here, and how many bytes a
// number of each format takes.
const (
	channelPosition = 0
	channelColor    = 3
)

var formatSizes = [...]int{
	4, // a float
	2, // a half
	1, // a byte for 0 to 1,
	1, // or for -1 to 1
	2, // the same of two bytes
	2,
	1, // whole numbers: a byte, without a sign and with one,
	1,
	2, // two bytes
	2,
	4, // and four
	4,
}

// maxMeshPoints bounds a mesh read.
const maxMeshPoints = 1 << 16

// Mesh is the triangles of a sprite drawn with no texture, three points
// each: nil if it has a texture, or a mesh that isn't read here.
func (s Sprite) Mesh() []MeshPoint {
	m := s.mesh
	if !s.Texture.Null() || !m.floats || m.sub != subMeshSize+subMeshBaseVertex || m.count <= 0 || m.count > maxMeshPoints {
		return nil
	}
	type channel struct{ stream, offset, format, dim int }
	var ch []channel
	var strides []int
	for i := 0; i+4 <= len(m.channels); i += 4 {
		c := channel{int(m.channels[i]), int(m.channels[i+1]), int(m.channels[i+2]), int(m.channels[i+3] & 15)}
		ch = append(ch, c)
		if c.dim == 0 {
			continue
		}
		if c.format >= len(formatSizes) || c.stream > 7 {
			return nil
		}
		for len(strides) <= c.stream {
			strides = append(strides, 0)
		}
		strides[c.stream] = max(strides[c.stream], c.offset+formatSizes[c.format]*c.dim)
	}
	starts, at := make([]int, len(strides)), 0
	for i, n := range strides {
		strides[i] = (n + 3) &^ 3
		starts[i] = at
		at = (at + strides[i]*m.count + 15) &^ 15
	}
	if len(ch) <= channelPosition || ch[channelPosition].dim < 2 {
		return nil
	}
	bad := false
	num := func(c channel, i, k int) float64 {
		p := starts[c.stream] + i*strides[c.stream] + c.offset + k*formatSizes[c.format]
		if i >= m.count || p+formatSizes[c.format] > len(m.vertices) {
			bad = true
			return 0
		}
		switch b := m.vertices[p:]; c.format {
		case 0:
			return float64(math.Float32frombits(m.order.Uint32(b)))
		case 2:
			return float64(b[0]) / math.MaxUint8
		case 4:
			return float64(m.order.Uint16(b)) / math.MaxUint16
		}
		bad = true
		return 0
	}
	var out []MeshPoint
	for ; len(m.subs) >= m.sub; m.subs = m.subs[m.sub:] {
		from, n, base := int(m.order.Uint32(m.subs)), int(m.order.Uint32(m.subs[4:])), int(m.order.Uint32(m.subs[12:]))
		if from < 0 || n < 0 || n > 3*maxMeshPoints || from+2*n > len(m.index) || len(out)+n > 3*maxMeshPoints {
			return nil
		}
		for i := range n / 3 * 3 {
			v := int(m.order.Uint16(m.index[from+2*i:])) + base
			pos := ch[channelPosition]
			p := MeshPoint{X: num(pos, v, 0)*float64(s.PerUnit) + float64(s.Pivot[0]*s.Rect.W),
				Y: num(pos, v, 1)*float64(s.PerUnit) + float64(s.Pivot[1]*s.Rect.H)}
			for k := range p.Color {
				p.Color[k] = 1
			}
			if len(ch) > channelColor && ch[channelColor].dim > 0 {
				for k := range min(ch[channelColor].dim, 4) {
					p.Color[k] = num(ch[channelColor], v, k)
				}
			}
			if bad {
				return nil
			}
			out = append(out, p)
		}
	}
	return out
}

// Canvas is a canvas of a screen: how it is shown, and its place among
// the others.
type Canvas struct {
	GameObject PPtr
	Enabled    bool
	Mode       int32
	Order      int16
}

// CanvasWorld is the Mode of a canvas that stands in its scene's world.
const CanvasWorld = 2

// Canvas reads a canvas.
func (f *SFile) Canvas(o Object) (Canvas, error) {
	var v Canvas
	err := f.read(o, ClassCanvas, func(c *cursor) {
		v.GameObject = c.pptr()
		v.Enabled = c.u8() != 0
		c.align()
		v.Mode = c.i32()
		// Its order is before the last byte, the display it is on.
		if n := len(c.b); c.err == nil && n-c.p >= 3 {
			v.Order = int16(f.order.Uint16(c.b[n-3:]))
		}
	})
	return v, err
}

// Camera is what a camera shows where nothing is, and its field of view
// from top to bottom, in degrees.
type Camera struct {
	Back [4]float32
	View float32
}

// ClassCamera is a camera's class.
const ClassCamera = 20

// Camera reads a camera.
func (f *SFile) Camera(o Object) (Camera, error) {
	var v Camera
	err := f.read(o, ClassCamera, func(c *cursor) {
		c.pptr()
		c.u8()
		c.align()
		c.i32() // clear flags
		for i := range v.Back {
			v.Back[i] = c.f32()
		}
		c.skip(88) // projection, sensor, gate, rectangle, near and far
		v.View = c.f32()
	})
	return v, err
}
