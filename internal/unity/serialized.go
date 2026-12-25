package unity

import (
	"encoding/binary"
	"fmt"
	"io"
)

const (
	maxMetadata = 64 << 20
	maxObject   = 64 << 20
)

// SFile is a serialized file: a table of objects, each a class's data,
// and the other files its objects refer to.
type SFile struct {
	Name      string // its name in the build, if it came from one
	Version   uint32 // of the file format
	Unity     string // the engine's version, as "2019.1.0f2"
	r         io.ReaderAt
	size      int64
	data      int64 // where object data starts
	order     binary.ByteOrder
	objects   []Object
	byID      map[int64]int
	externals []string
	src       source // where it is in the build
}

// source is where a file of a build is: the file of its data folder
// named name, or, if bundled, at bytes into its bundle's uncompressed
// stream.
type source struct {
	name    string
	bundled bool
	at      int64
}

// Object is an object in a serialized file: its id in the file, its
// class, and where its data lies after the file's data offset.
type Object struct {
	PathID      int64
	ClassID     int32
	Start, Size int64
}

// Class ids of the native classes this package reads.
const (
	ClassGameObject     = 1
	ClassTransform      = 4
	ClassTexture2D      = 28
	ClassTextAsset      = 49
	ClassAudioClip      = 83
	ClassMonoBehaviour  = 114
	ClassMonoScript     = 115
	ClassFont           = 128
	ClassPlayerSettings = 129
	ClassBuildSettings  = 141
	ClassSprite         = 213
	ClassCanvas         = 223
	ClassRectTransform  = 224
)

// ReadSerialized reads the header and object table of the serialized file
// r, of size bytes. Versions 17 to 22 of the format are read: Unity 2017
// to 2022.
func ReadSerialized(r io.ReaderAt, size int64) (*SFile, error) {
	if size < 0 {
		return nil, ErrFormat
	}
	head := make([]byte, min(size, 48))
	if _, err := r.ReadAt(head, 0); err != nil && err != io.EOF {
		return nil, ErrFormat
	}
	c := &cursor{b: head, order: binary.BigEndian}
	metaSize, fileSize, version, dataOff := int64(c.u32()), int64(c.u32()), c.u32(), int64(c.u32())
	endian := c.u8()
	c.skip(3)
	if version >= 22 {
		metaSize, fileSize, dataOff = int64(c.u32()), int64(c.u64()), int64(c.u64())
		c.skip(8)
	}
	if c.err != nil || version < 17 || version > 22 {
		return nil, fmt.Errorf("%w: serialized file version %d", ErrFormat, version)
	}
	start := int64(c.p)
	if endian > 1 || metaSize > maxMetadata || fileSize > size || dataOff < start+metaSize || dataOff > fileSize {
		return nil, ErrFormat
	}
	f := &SFile{Version: version, r: r, size: fileSize, data: dataOff, order: binary.LittleEndian, byID: map[int64]int{}}
	if endian == 1 {
		f.order = binary.BigEndian
	}
	b := make([]byte, start+metaSize)
	if err := readFull(r, b, 0); err != nil {
		return nil, err
	}
	c = &cursor{b: b, p: int(start), order: f.order}
	f.Unity = c.cstr()
	c.i32() // platform
	tree := c.u8() != 0
	var classes []int32
	for range c.count(23) {
		classes = append(classes, f.skipType(c, tree, false))
	}
	for range c.count(20) {
		c.align()
		o := Object{PathID: int64(c.u64())}
		if version >= 22 {
			o.Start = int64(c.u64())
		} else {
			o.Start = int64(c.u32())
		}
		o.Size = int64(c.u32())
		t := c.i32()
		if c.err != nil {
			break
		}
		if t < 0 || int(t) >= len(classes) || o.Start < 0 || o.Start > fileSize-dataOff || o.Size > fileSize-dataOff-o.Start {
			return nil, ErrFormat
		}
		o.ClassID = classes[t]
		f.byID[o.PathID] = len(f.objects)
		f.objects = append(f.objects, o)
	}
	for range c.count(12) { // script types
		c.i32()
		c.align()
		c.u64()
	}
	for range c.count(22) {
		c.cstr()
		c.skip(16) // GUID
		c.i32()
		f.externals = append(f.externals, c.cstr())
	}
	if version >= 20 {
		for range c.count(23) {
			f.skipType(c, tree, true)
		}
	}
	c.cstr() // user information
	if c.err != nil {
		return nil, ErrFormat
	}
	return f, nil
}

// skipType reads a type entry and returns its class id, skipping its
// type tree if it has one.
func (f *SFile) skipType(c *cursor, tree, ref bool) int32 {
	class := c.i32()
	c.u8() // stripped
	script := int16(c.u16())
	if class == ClassMonoBehaviour || ref && script >= 0 {
		c.skip(16) // script id
	}
	c.skip(16) // old type hash
	if !tree {
		return class
	}
	nodeSize := 24
	if f.Version >= 19 {
		nodeSize = 32
	}
	nodes := c.count(nodeSize)
	strs := c.count(1)
	c.skip(nodes * nodeSize)
	c.skip(strs)
	if f.Version >= 21 {
		if ref {
			c.cstr() // class
			c.cstr() // namespace
			c.cstr() // assembly
		} else {
			c.skip(4 * c.count(4)) // type dependencies
		}
	}
	return class
}

// Objects lists the file's objects in the order of its table.
func (f *SFile) Objects() []Object { return append([]Object(nil), f.objects...) }

// Find is the object with the path id id.
func (f *SFile) Find(id int64) (Object, bool) {
	i, ok := f.byID[id]
	if !ok {
		return Object{}, false
	}
	return f.objects[i], true
}

// Externals lists the paths of the files the file refers to: a reference
// with file id n is to the nth.
func (f *SFile) Externals() []string { return append([]string(nil), f.externals...) }

// Read reads an object's data.
func (f *SFile) Read(o Object) ([]byte, error) {
	if o.Size > maxObject || o.Start < 0 || o.Size < 0 || o.Start > f.size-f.data || o.Size > f.size-f.data-o.Start {
		return nil, ErrFormat
	}
	b := make([]byte, o.Size)
	if err := readFull(f.r, b, f.data+o.Start); err != nil {
		return nil, err
	}
	return b, nil
}
