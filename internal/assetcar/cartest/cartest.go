// Package cartest writes small compiled asset catalogs for tests, as
// assetcar.Read reads them.
package cartest

import (
	"encoding/binary"
	"image"
	"image/color"
	"slices"
)

// Picture is a rendition being written.
type Picture struct {
	Name          string // "" for one packed of several
	Width, Height int
	Scale         int // 1 if 0
	Idiom         uint16
	Look          uint16 // the number of its attribute 7, 0 for the plain one
	Format        string // "ARGB" if ""
	Layout        uint16
	Stride        int // said if not 0
	Kind          uint32
	Data          []byte // its pixels, packed as Kind says
	Whole         []byte // all of its data, in place of Kind and Data
	Slices        []image.Rectangle
	// Part is, for a part of the picture at index Of, its place there,
	// from the bottom left.
	Part *image.Rectangle
	Of   int
}

// attributes are those of each key: element, part, idiom, scale,
// identifier, and one more.
var attributes = []uint32{1, 2, 15, 12, 17, 7}

var le, be = binary.LittleEndian, binary.BigEndian

func scale(p Picture) int { return max(1, p.Scale) }

// key is p's key, identifier its name's number.
func key(p Picture, identifier int) []uint16 {
	element := uint16(85)
	if p.Name == "" {
		element = 9
	}
	return []uint16{element, 181, p.Idiom, uint16(scale(p)), uint16(identifier), p.Look}
}

// info is a tagged piece of a rendition's header.
func info(kind uint32, d []byte) []byte {
	return append(le.AppendUint32(le.AppendUint32(nil, kind), uint32(len(d))), d...)
}

func box(b []byte, r image.Rectangle) []byte {
	for _, n := range []int{r.Min.X, r.Min.Y, r.Dx(), r.Dy()} {
		b = le.AppendUint32(b, uint32(n))
	}
	return b
}

// Catalog is a catalog of ps, in its order.
func Catalog(ps ...Picture) []byte {
	var names []string
	ids := make([]int, len(ps))
	for i, p := range ps {
		if ids[i] = slices.Index(names, p.Name) + 1; ids[i] == 0 {
			names = append(names, p.Name)
			ids[i] = len(names)
		}
		if p.Name == "" {
			ids[i] = 0x7000 + i
		}
	}
	var renditions, facets [][2][]byte
	for i, p := range ps {
		var k, infos []byte
		for _, n := range key(p, ids[i]) {
			k = le.AppendUint16(k, n)
		}
		if len(p.Slices) > 0 {
			d := le.AppendUint32(nil, uint32(len(p.Slices)))
			for _, r := range p.Slices {
				d = box(d, r)
			}
			infos = append(infos, info(1001, d)...)
		}
		if p.Stride != 0 {
			infos = append(infos, info(1007, le.AppendUint32(nil, uint32(p.Stride)))...)
		}
		if p.Part != nil {
			d := box([]byte("KLNI\x00\x00\x00\x00"), *p.Part)
			d = le.AppendUint32(le.AppendUint16(d, 12), 4*uint32(len(attributes)))
			for j, n := range key(ps[p.Of], ids[p.Of]) {
				d = le.AppendUint16(le.AppendUint16(d, uint16(attributes[j])), n)
			}
			infos = append(infos, info(1010, d)...)
		}
		data := p.Whole
		if data == nil && p.Part == nil {
			data = append([]byte("MLEC"), make([]byte, 12)...)
			le.PutUint32(data[8:], p.Kind)
			le.PutUint32(data[12:], uint32(len(p.Data)))
			data = append(data, p.Data...)
		}
		head := make([]byte, 184)
		copy(head, "ISTC")
		le.PutUint32(head[12:], uint32(p.Width))
		le.PutUint32(head[16:], uint32(p.Height))
		le.PutUint32(head[20:], uint32(100*scale(p)))
		form := []byte("ARGB")
		if p.Format != "" {
			form = []byte(p.Format)
		}
		slices.Reverse(form)
		copy(head[24:], form)
		le.PutUint16(head[36:], p.Layout)
		copy(head[40:167], p.Name+".png")
		le.PutUint32(head[168:], uint32(len(infos)))
		renditions = append(renditions, [2][]byte{k, slices.Concat(head, infos, data)})
	}
	for i, n := range names {
		if n == "" {
			continue
		}
		v := le.AppendUint16(make([]byte, 4), 3)
		for _, a := range [][2]uint16{{1, 85}, {2, 181}, {17, uint16(i + 1)}} {
			v = le.AppendUint16(le.AppendUint16(v, a[0]), a[1])
		}
		facets = append(facets, [2][]byte{[]byte(n), v})
	}
	form := append([]byte("tmfk\x00\x00\x00\x00"), le.AppendUint32(nil, uint32(len(attributes)))...)
	for _, a := range attributes {
		form = le.AppendUint32(form, a)
	}
	blocks := [][]byte{nil, form}
	add := func(b []byte) uint32 { blocks = append(blocks, b); return uint32(len(blocks) - 1) }
	tree := func(es [][2][]byte) uint32 { // a page of pages, and two under it
		half := len(es) / 2
		var pages []uint32
		next := uint32(0)
		for _, es := range [][][2][]byte{es[half:], es[:half]} {
			page := be.AppendUint32(be.AppendUint16(be.AppendUint16(nil, 1), uint16(len(es))), next)
			page = be.AppendUint32(page, 0)
			for _, e := range es {
				page = be.AppendUint32(be.AppendUint32(page, add(e[1])), add(e[0]))
			}
			next = add(page)
			pages = append(pages, next)
		}
		top := []byte{0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0}
		for _, p := range []uint32{pages[1], 0, pages[0]} {
			top = be.AppendUint32(top, p)
		}
		root := be.AppendUint32([]byte("tree\x00\x00\x00\x01"), add(top))
		return add(root)
	}
	vars := be.AppendUint32(nil, 3)
	for _, v := range []struct {
		name string
		at   uint32
	}{{"KEYFORMAT", 1}, {"FACETKEYS", tree(facets)}, {"RENDITIONS", tree(renditions)}} {
		vars = append(append(be.AppendUint32(vars, v.at), byte(len(v.name))), v.name...)
	}
	out := append([]byte("BOMStore"), make([]byte, 24)...)
	index := be.AppendUint32(nil, uint32(len(blocks)))
	for _, b := range blocks {
		index = be.AppendUint32(be.AppendUint32(index, uint32(len(out))), uint32(len(b)))
		out = append(out, b...)
	}
	be.PutUint32(out[8:], 1)
	be.PutUint32(out[12:], uint32(len(blocks)))
	be.PutUint32(out[16:], uint32(len(out)))
	be.PutUint32(out[20:], uint32(len(index)))
	be.PutUint32(out[24:], uint32(len(out)+len(index)))
	be.PutUint32(out[28:], uint32(len(vars)))
	return slices.Concat(out, index, vars)
}

// Pixels is m's pixels as a catalog has them: blue, green, red and how
// opaque each is, the colours multiplied by that.
func Pixels(m image.Image) []byte {
	var out []byte
	b := m.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := color.RGBAModel.Convert(m.At(x, y)).(color.RGBA)
			out = append(out, c.B, c.G, c.R, c.A)
		}
	}
	return out
}

// Raw is m as a picture called name, kept raw.
func Raw(name string, m image.Image) Picture {
	return Picture{Name: name, Width: m.Bounds().Dx(), Height: m.Bounds().Dy(), Data: Pixels(m)}
}
