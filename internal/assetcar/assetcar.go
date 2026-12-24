// Package assetcar reads a compiled asset catalog, the Assets.car in
// which Xcode puts an iPhone app's pictures: which pictures it has, by
// the names the app's code calls them, and each one's pixels.
//
// A catalog is a BOM store: numbered blocks, some with a name, some of
// those the root of a tree of keys and values. KEYFORMAT lists the
// attributes a rendition's key has a number for; FACETKEYS gives each
// name's; and RENDITIONS holds each rendition, one picture of a name for
// one kind of device, by its key.
//
// Pictures kept raw, in runs, by LZVN, by LZFSE, in a palette, in Apple's
// deepmap compression, or as a JPEG are read, alone or packed with others
// into one.
package assetcar

import (
	"bytes"
	"cmp"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"maps"
	"slices"
	"strings"
	"sync"
)

// Limits on what is read of a catalog.
const (
	maxBlocks     = 1 << 20
	maxRenditions = 1 << 16
	maxAttributes = 64
	maxSide       = 1 << 14 // a picture's width or height
	maxPixels     = 1 << 25
	maxParts      = 64 // a picture's slices
)

var (
	// ErrCatalog is a file that is no asset catalog, or a damaged one.
	ErrCatalog = errors.New("not an asset catalog that can be read")
	// ErrFormat is a picture kept in a way this package doesn't read.
	ErrFormat = errors.New("a picture in a format that isn't read")
	// ErrDamaged is a picture whose data doesn't hold.
	ErrDamaged = errors.New("a damaged picture")
)

// The attributes of a rendition's key.
const (
	attrElement    = 1
	attrPart       = 2
	attrScale      = 12
	attrIdiom      = 15
	attrIdentifier = 17
)

// Idiom is the kind of device a rendition is for.
type Idiom uint16

const (
	Universal Idiom = iota
	Phone
	Pad
	TV
	Car
	Watch
	Marketing
)

// Compression is how a rendition's pixels are kept.
type Compression int

const (
	Raw        Compression = 0
	RLE        Compression = 1
	LZVN       Compression = 3
	LZFSE      Compression = 4
	Palette    Compression = 8
	Deepmap    Compression = 10
	Deepmap2   Compression = 11
	JPEG       Compression = -1 // a whole JPEG file
	Linked     Compression = -2 // a part of another rendition's picture
	NoPicture  Compression = -3 // no picture: a set of icons' sizes, say
	Unreadable Compression = -4
)

var compressionNames = map[Compression]string{Raw: "raw", RLE: "rle", LZVN: "lzvn", LZFSE: "lzfse", Palette: "palette", Deepmap: "deepmap",
	Deepmap2: "deepmap2", JPEG: "jpeg", Linked: "linked", NoPicture: "no picture", Unreadable: "unreadable"}

func (c Compression) String() string {
	return cmp.Or(compressionNames[c], fmt.Sprintf("compression %d", int(c)))
}

// Layouts of a rendition: what it is, or how its slices lie.
const (
	layoutLink  = 1003 // a part of a packed one
	layoutAtlas = 1004 // many pictures packed in one, of no name
)

// Rendition is one picture of the catalog.
type Rendition struct {
	Name string // the name the app's code calls it; "" for one packed of several
	File string // the name of the file it was made from
	// Width and Height are its pixels, 0 for a JPEG's; Scale how many of
	// them to a point, 1 to 3, 0 if none is said.
	Width, Height, Scale int
	Idiom                Idiom
	Format               string // the pixels' format: "ARGB", "GA8 ", "JPEG"
	Layout               int
	// Slices are the parts of a picture made to be stretched, in its
	// pixels from its top left: one for all of it, three or nine for its
	// edges and its middle.
	Slices      []image.Rectangle
	Compression Compression

	c      *Catalog
	key    string // the numbers of its key
	extra  int    // how many more attributes its key has a number for: 0 for the plain one
	stride int
	data   []byte
	link   image.Rectangle // of a Linked one, its part of the rendition of key to, from the bottom left
	to     string
}

// Catalog is an asset catalog's pictures.
type Catalog struct {
	Renditions []*Rendition // in the catalog's order
	named      map[string][]*Rendition
	byKey      map[string]*Rendition

	mu    sync.Mutex
	atlas *Rendition // the packed one last read, and its picture
	drawn *image.RGBA
}

// store is a BOM store's blocks.
type store struct {
	b      []byte
	blocks []byte // each one's address and length
	names  map[string]uint32
}

func openStore(b []byte) (*store, error) {
	if len(b) < 32 || string(b[:8]) != "BOMStore" {
		return nil, ErrCatalog
	}
	be := binary.BigEndian
	index := part(b, be.Uint32(b[16:]), be.Uint32(b[20:]))
	names := part(b, be.Uint32(b[24:]), be.Uint32(b[28:]))
	if len(index) < 4 || len(names) < 4 {
		return nil, ErrCatalog
	}
	s := &store{b: b, names: map[string]uint32{}}
	n := be.Uint32(index)
	if n > maxBlocks || uint64(n)*8 > uint64(len(index)-4) {
		return nil, ErrCatalog
	}
	s.blocks = index[4:][:n*8]
	count, rest := be.Uint32(names), names[4:]
	for range min(count, 1<<10) {
		if len(rest) < 5 || len(rest) < 5+int(rest[4]) {
			return nil, ErrCatalog
		}
		s.names[string(rest[5:5+int(rest[4])])] = be.Uint32(rest)
		rest = rest[5+int(rest[4]):]
	}
	return s, nil
}

// part is the n bytes at at in b, nil if they aren't all there.
func part(b []byte, at, n uint32) []byte {
	if uint64(at)+uint64(n) > uint64(len(b)) {
		return nil
	}
	return b[at:][:n]
}

func (s *store) block(i uint32) []byte {
	if uint64(i)*8+8 > uint64(len(s.blocks)) {
		return nil
	}
	e := s.blocks[i*8:]
	return part(s.b, binary.BigEndian.Uint32(e), binary.BigEndian.Uint32(e[4:]))
}

// tree gives each key and value of the tree called name, no more than
// maxRenditions.
func (s *store) tree(name string, each func(key, value []byte)) error {
	be := binary.BigEndian
	i, ok := s.names[name]
	root := s.block(i)
	if !ok || len(root) < 12 || string(root[:4]) != "tree" {
		return ErrCatalog
	}
	at := be.Uint32(root[8:])
	leaf := false
	for depth, seen, done := 0, map[uint32]bool{}, 0; ; {
		page := s.block(at)
		if len(page) < 12 || seen[at] {
			return ErrCatalog
		}
		seen[at] = true
		n := int(be.Uint16(page[2:]))
		if len(page) < 12+8*n {
			return ErrCatalog
		}
		if be.Uint16(page) == 0 { // a page of pages: down its first, then along
			if depth++; leaf || depth > 32 || len(page) < 16 {
				return ErrCatalog
			}
			at = be.Uint32(page[12:])
			continue
		}
		leaf = true
		for e := page[12:]; n > 0; n, e = n-1, e[8:] {
			if done++; done > maxRenditions {
				return ErrCatalog
			}
			each(s.block(be.Uint32(e[4:])), s.block(be.Uint32(e)))
		}
		if at = be.Uint32(page[4:]); at == 0 {
			return nil
		}
	}
}

// Read reads the catalog b, which it keeps: its pictures' pixels are
// read from it only when they are asked for.
func Read(b []byte) (*Catalog, error) {
	s, err := openStore(b)
	if err != nil {
		return nil, err
	}
	le := binary.LittleEndian
	form := s.block(s.names["KEYFORMAT"])
	if len(form) < 12 || string(form[:4]) != "tmfk" {
		return nil, ErrCatalog
	}
	n := le.Uint32(form[8:])
	if n > maxAttributes || uint64(len(form)) < 12+4*uint64(n) {
		return nil, ErrCatalog
	}
	attrs := make([]uint32, n)
	for i := range attrs {
		attrs[i] = le.Uint32(form[12+4*i:])
	}
	type facet struct{ identifier, element, part uint16 }
	names := map[facet]string{}
	err = s.tree("FACETKEYS", func(k, v []byte) {
		if len(v) < 6 {
			return
		}
		var f facet
		for n, v := le.Uint16(v[4:]), v[6:]; n > 0 && len(v) >= 4; n, v = n-1, v[4:] {
			switch x := le.Uint16(v[2:]); le.Uint16(v) {
			case attrIdentifier:
				f.identifier = x
			case attrElement:
				f.element = x
			case attrPart:
				f.part = x
			}
		}
		names[f] = string(k)
	})
	if err != nil {
		return nil, err
	}
	c := &Catalog{named: map[string][]*Rendition{}, byKey: map[string]*Rendition{}}
	err = s.tree("RENDITIONS", func(k, v []byte) {
		if len(k) < 2*len(attrs) {
			return
		}
		r := &Rendition{c: c, key: string(k[:2*len(attrs)])}
		var f facet
		for i, a := range attrs {
			switch x := le.Uint16(k[2*i:]); a {
			case attrIdentifier:
				f.identifier = x
			case attrElement:
				f.element = x
			case attrPart:
				f.part = x
			case attrIdiom:
				r.Idiom = Idiom(x)
			case attrScale:
			default:
				if x != 0 {
					r.extra++
				}
			}
		}
		if !r.read(v, attrs) {
			return
		}
		if f.identifier != 0 {
			r.Name = names[f]
		}
		c.Renditions = append(c.Renditions, r)
		c.byKey[r.key] = r
		if r.Name != "" {
			c.named[r.Name] = append(c.named[r.Name], r)
		}
	})
	if err != nil {
		return nil, err
	}
	for _, rs := range c.named {
		slices.SortStableFunc(rs, func(a, b *Rendition) int {
			return cmp.Or(cmp.Compare(a.rank(), b.rank()), cmp.Compare(b.Scale, a.Scale), cmp.Compare(a.extra, b.extra))
		})
	}
	return c, nil
}

// rank is how far r's device is from a phone.
func (r *Rendition) rank() int {
	switch r.Idiom {
	case Universal, Phone:
		return 0
	case Pad:
		return 1
	}
	return 2
}

const headSize = 184 // a rendition's header

// read reads r's header, v, and false if it is none.
func (r *Rendition) read(v []byte, attrs []uint32) bool {
	le := binary.LittleEndian
	if len(v) < headSize || string(v[:4]) != "ISTC" {
		return false
	}
	w, h := le.Uint32(v[12:]), le.Uint32(v[16:])
	r.Scale = int(le.Uint32(v[20:]) / 100)
	form := slices.Clone(v[24:28])
	slices.Reverse(form)
	r.Format, r.Layout = string(form), int(le.Uint16(v[36:]))
	file, _, _ := bytes.Cut(v[40:168], []byte{0})
	r.File = strings.ToValidUTF8(string(file), "?")
	r.Compression = Unreadable
	info := le.Uint32(v[168:])
	if w > maxSide || h > maxSide || w*h > maxPixels || uint64(info) > uint64(len(v)-headSize) {
		return true
	}
	r.Width, r.Height, r.Compression = int(w), int(h), NoPicture
	const slicesInfo, strideInfo, linkInfo = 1001, 1007, 1010
	for t := v[headSize:][:info]; len(t) >= 8; {
		kind, n := le.Uint32(t), le.Uint32(t[4:])
		if t = t[8:]; uint64(n) > uint64(len(t)) {
			break
		}
		d := t[:n]
		t = t[n:]
		switch {
		case kind == slicesInfo && n >= 4:
			for k, d := le.Uint32(d), d[4:]; k > 0 && len(d) >= 16 && len(r.Slices) < maxParts; k, d = k-1, d[16:] {
				if s := flipped(box(d), r.Height); !s.Empty() && s.In(image.Rect(0, 0, r.Width, r.Height)) {
					r.Slices = append(r.Slices, s)
				}
			}
		case kind == strideInfo && n >= 4:
			r.stride = int(min(le.Uint32(d), 1<<20))
		case kind == linkInfo && n >= 30 && string(d[:4]) == "KLNI":
			r.link = box(d[8:])
			key := map[uint32]uint16{}
			for d := d[30:]; len(d) >= 4; d = d[4:] {
				key[uint32(le.Uint16(d))] = le.Uint16(d[2:])
			}
			var to []byte
			for _, a := range attrs {
				to = le.AppendUint16(to, key[a])
			}
			r.to = string(to)
		}
	}
	d := v[headSize+info:]
	switch {
	case r.Layout == layoutLink && r.to != "":
		r.Compression = Linked
	case len(d) >= 16 && string(d[:4]) == "MLEC":
		r.Compression, r.data = Compression(le.Uint32(d[8:])&0xffff), d
	case len(d) >= 12 && string(d[:4]) == "DWAR" && r.Format == "JPEG":
		r.Compression, r.data = JPEG, d[12:]
	}
	return true
}

// box is the rectangle whose place and size d starts with, empty if past
// any picture's.
func box(d []byte) image.Rectangle {
	var n [4]int
	for i := range n {
		v := binary.LittleEndian.Uint32(d[4*i:])
		if v > maxSide {
			return image.Rectangle{}
		}
		n[i] = int(v)
	}
	return image.Rect(n[0], n[1], n[0]+n[2], n[1]+n[3])
}

// flipped is r, measured from the bottom of a picture of height h, as
// measured from its top.
func flipped(r image.Rectangle, h int) image.Rectangle {
	return image.Rect(r.Min.X, h-r.Max.Y, r.Max.X, h-r.Min.Y)
}

// Names is each name the catalog has a picture of, in order.
func (c *Catalog) Names() []string {
	return slices.Sorted(maps.Keys(c.named))
}

// Named is the renditions of name, the best first: a phone's or any
// device's before another's, then the one of the largest scale.
func (c *Catalog) Named(name string) []*Rendition {
	return slices.Clone(c.named[name])
}

// CanRead is whether a rendition of name is kept in a way this package
// reads, as far as can be told without reading its pixels.
func (c *Catalog) CanRead(name string) bool {
	return slices.ContainsFunc(c.named[name], func(r *Rendition) bool {
		if r.Compression == Linked {
			to := c.byKey[r.to]
			return to != nil && to.Compression != Linked && to.Compression != JPEG && to.canRead()
		}
		return r.canRead()
	})
}

// canRead is CanRead of r's own picture.
func (r *Rendition) canRead() bool {
	switch r.Compression {
	case JPEG:
		return true
	case Raw, RLE, LZVN, LZFSE, Deepmap, Deepmap2:
		return pixelSize[r.Format] != 0
	case Palette:
		return pixelSize[r.Format] == 4
	}
	return false
}

// pixelSize is the bytes of a pixel of each format that is read.
var pixelSize = map[string]int{"ARGB": 4, "GA8 ": 2}

// Image is the picture called name, the best rendition of it that can be
// read. The error is the best one's, if none can.
func (c *Catalog) Image(name string) (image.Image, error) {
	var first error
	for _, r := range c.named[name] {
		m, err := r.Image()
		if err == nil {
			return m, nil
		}
		if first == nil {
			first = err
		}
	}
	return nil, cmp.Or(first, fmt.Errorf("%w: no such name", ErrFormat))
}

// Image is r's picture.
func (r *Rendition) Image() (image.Image, error) {
	switch r.Compression {
	case JPEG:
		conf, err := jpeg.DecodeConfig(bytes.NewReader(r.data))
		if err != nil || conf.Width > maxSide || conf.Height > maxSide || conf.Width*conf.Height > maxPixels {
			return nil, ErrDamaged
		}
		m, err := jpeg.Decode(bytes.NewReader(r.data))
		if err != nil {
			return nil, ErrDamaged
		}
		return m, nil
	case Linked:
		to := r.c.byKey[r.to]
		if to == nil || to.Compression == Linked {
			return nil, ErrDamaged
		}
		return r.c.cut(to, r.link)
	}
	m, err := r.pixels()
	if err != nil {
		return nil, err // no picture, not a nil one
	}
	return m, nil
}

// cut is the part at, measured up from the bottom left, of r, a picture
// packed of several. r's pixels are kept for the next part cut.
func (c *Catalog) cut(r *Rendition, at image.Rectangle) (image.Image, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.atlas != r {
		m, err := r.pixels()
		if err != nil {
			return nil, err
		}
		c.atlas, c.drawn = r, m
	}
	at = flipped(at, r.Height)
	if at.Empty() || !at.In(c.drawn.Rect) {
		return nil, ErrDamaged
	}
	out := image.NewRGBA(image.Rect(0, 0, at.Dx(), at.Dy()))
	for y := range at.Dy() {
		copy(out.Pix[y*out.Stride:][:out.Stride], c.drawn.Pix[c.drawn.PixOffset(at.Min.X, at.Min.Y+y):])
	}
	return out, nil
}

// pixels is r's own picture, from its pixels, whose colours are
// multiplied by how opaque each is, as an image.RGBA's are.
func (r *Rendition) pixels() (*image.RGBA, error) {
	size := pixelSize[r.Format]
	switch r.Compression {
	case Raw, RLE, LZVN, LZFSE, Palette, Deepmap, Deepmap2:
	case Unreadable:
		return nil, ErrDamaged
	default:
		return nil, fmt.Errorf("%w: %v", ErrFormat, r.Compression)
	}
	if size == 0 {
		return nil, fmt.Errorf("%w: pixels of %q", ErrFormat, r.Format)
	}
	if r.Width == 0 || r.Height == 0 {
		return nil, ErrDamaged
	}
	row := r.Width * size
	stride := cmp.Or(r.stride, row)
	if r.Compression == Deepmap || r.Compression == Deepmap2 {
		stride = row // a deepmap's rows are always one after another
	}
	if stride < row || stride > row+1<<12 {
		return nil, ErrDamaged
	}
	b, err := r.unpack(size, stride)
	if err != nil {
		return nil, err
	}
	if len(b) < stride*(r.Height-1)+row {
		return nil, ErrDamaged
	}
	m := image.NewRGBA(image.Rect(0, 0, r.Width, r.Height))
	for y := range r.Height {
		from, to := b[y*stride:][:row], m.Pix[y*m.Stride:]
		for x := range r.Width {
			p, q := from[x*size:][:size], to[x*4:][:4]
			a := p[size-1]
			if size == 4 {
				q[0], q[1], q[2], q[3] = min(p[2], a), min(p[1], a), min(p[0], a), a
			} else {
				g := min(p[0], a)
				q[0], q[1], q[2], q[3] = g, g, g, a
			}
		}
	}
	return m, nil
}

// unpack is r's rows of pixels of size bytes, each row stride bytes. A
// large picture's are in several blocks, some rows in each.
func (r *Rendition) unpack(size, stride int) ([]byte, error) {
	le := binary.LittleEndian
	d := r.data[16:]
	if !bytes.HasPrefix(d, []byte("KCBC")) {
		if n := le.Uint32(r.data[12:]); uint64(n) <= uint64(len(d)) {
			d = d[:n]
		}
		return r.unpackRows(d, r.Height, size, stride)
	}
	var out []byte
	for left := r.Height; left > 0; {
		if len(d) < 20 || string(d[:4]) != "KCBC" {
			return nil, ErrDamaged
		}
		rows, n := le.Uint32(d[12:]), le.Uint32(d[16:])
		if d = d[20:]; rows == 0 || uint64(rows) > uint64(left) || uint64(n) > uint64(len(d)) {
			return nil, ErrDamaged
		}
		b, err := r.unpackRows(d[:n], int(rows), size, stride)
		if err != nil {
			return nil, err
		}
		if left -= int(rows); left > 0 && len(b) != stride*int(rows) {
			return nil, ErrDamaged
		}
		out, d = append(out, b...), d[n:]
	}
	return out, nil
}

// unpackRows is rows rows of r's pixels, as unpack gives them, from one
// block, d.
func (r *Rendition) unpackRows(d []byte, rows, size, stride int) ([]byte, error) {
	switch r.Compression {
	case Raw:
		return d[:min(len(d), rows*stride)], nil
	case RLE:
		return unRLE(d, rows, r.Width, size, stride)
	case LZVN:
		return unLZVN(nil, d, rows*stride)
	case LZFSE:
		return unLZFSE(d, rows*stride)
	case Palette:
		return unPalette(d, rows, r.Width, size, stride)
	case Deepmap, Deepmap2:
		return unDeepmap(d, rows, r.Width, size)
	}
	return nil, ErrFormat
}
