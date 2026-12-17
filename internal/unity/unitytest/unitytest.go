// Package unitytest writes small Unity files for tests: serialized files
// of objects given as bytes, UnityFS bundles around them with stored and
// LZ4 blocks, and objects' data, as package unity reads them.
package unitytest

import (
	"encoding/binary"
	"errors"
	"io"
	"math"
	"strings"
)

// W writes an object's data, little-endian unless Big is set. Align pads
// to a multiple of 4 only once more is written, since Unity leaves out
// the padding at the end of an object.
type W struct {
	Big bool
	b   []byte
	pad bool
}

func (w *W) order() binary.AppendByteOrder {
	if w.Big {
		return binary.BigEndian
	}
	return binary.LittleEndian
}

func (w *W) put(p []byte) {
	if w.pad {
		for len(w.b)%4 != 0 {
			w.b = append(w.b, 0)
		}
		w.pad = false
	}
	w.b = append(w.b, p...)
}

// Raw writes p as it is.
func (w *W) Raw(p []byte) *W { w.put(p); return w }

// U8 writes a byte.
func (w *W) U8(v uint8) *W { w.put([]byte{v}); return w }

// U16 writes a 16-bit number.
func (w *W) U16(v uint16) *W { w.put(w.order().AppendUint16(nil, v)); return w }

// U32 writes a 32-bit number.
func (w *W) U32(v uint32) *W { w.put(w.order().AppendUint32(nil, v)); return w }

// I32 writes a signed 32-bit number.
func (w *W) I32(v int32) *W { return w.U32(uint32(v)) }

// U64 writes a 64-bit number.
func (w *W) U64(v uint64) *W { w.put(w.order().AppendUint64(nil, v)); return w }

// F32 writes a float.
func (w *W) F32(v float32) *W { return w.U32(math.Float32bits(v)) }

// Align pads to a multiple of 4, if more is written.
func (w *W) Align() *W { w.pad = len(w.b)%4 != 0 || w.pad; return w }

// Bytes writes a length, p, and aligns: a byte array.
func (w *W) Bytes(p []byte) *W { return w.I32(int32(len(p))).Raw(p).Align() }

// Str writes a string as Unity does.
func (w *W) Str(s string) *W { return w.Bytes([]byte(s)) }

// CStr writes a string ended by a zero byte.
func (w *W) CStr(s string) *W { return w.Raw(append([]byte(s), 0)) }

// Out is what was written.
func (w *W) Out() []byte { return w.b }

// Len is how many bytes were written, padding owed included.
func (w *W) Len() int {
	if w.pad {
		return (len(w.b) + 3) / 4 * 4
	}
	return len(w.b)
}

// LZ4 compresses src in the LZ4 block format, simply: literals, then the
// longest run of one byte as a single match, then literals again.
func LZ4(src []byte) []byte {
	best, at := 0, 0
	for start := 0; start < len(src); {
		end := start + 1
		for end < len(src)-5 && src[end] == src[start] {
			end++
		}
		if end-start > best {
			best, at = end-start, start
		}
		start = end
	}
	var out []byte
	if best-1 < 4 {
		return seq(out, src, 0, 0, true)
	}
	out = seq(out, src[:at+1], 1, best-1, false)
	return seq(out, src[at+best:], 0, 0, true)
}

// seq appends a sequence: literals lit, then unless last a match of
// length n at offset off.
func seq(out, lit []byte, off, n int, last bool) []byte {
	tok := byte(min(len(lit), 15)) << 4
	if !last {
		tok |= byte(min(n-4, 15))
	}
	out = append(out, tok)
	out = length(out, len(lit))
	out = append(out, lit...)
	if last {
		return out
	}
	out = append(out, byte(off), byte(off>>8))
	return length(out, n-4)
}

func length(out []byte, n int) []byte {
	if n < 15 {
		return out
	}
	n -= 15
	for n >= 255 {
		out = append(out, 255)
		n -= 255
	}
	return append(out, byte(n))
}

// File is a serialized file being written.
type File struct {
	Version   uint32 // of the format; 19 if zero
	Unity     string // the engine's version; "2019.1.0f2" if empty
	Big       bool   // big-endian
	TypeTree  bool   // write a small type tree for each type, to be skipped
	Externals []string
	objects   []object
}

type object struct {
	id    int64
	class int32
	data  []byte
}

// Add adds an object with path id id, of class class.
func (f *File) Add(id int64, class int32, data []byte) {
	f.objects = append(f.objects, object{id, class, data})
}

// Bytes is the file.
func (f *File) Bytes() []byte {
	v := f.Version
	if v == 0 {
		v = 19
	}
	unity := f.Unity
	if unity == "" {
		unity = "2019.1.0f2"
	}
	m := &W{Big: f.Big}
	m.CStr(unity).I32(2).U8(b2u(f.TypeTree))
	var classes []int32
	for _, o := range f.objects {
		if !contains(classes, o.class) {
			classes = append(classes, o.class)
		}
	}
	m.I32(int32(len(classes)))
	for _, c := range classes {
		m.I32(c).U8(0).U16(0xffff)
		if c == 114 {
			m.Raw(make([]byte, 16))
		}
		m.Raw(make([]byte, 16))
		if f.TypeTree {
			size := 24
			if v >= 19 {
				size = 32
			}
			m.I32(2).I32(5).Raw(make([]byte, 2*size)).Raw([]byte("Base\x00"))
			if v >= 21 {
				m.I32(1).I32(0)
			}
		}
	}
	head := 20
	if v >= 22 {
		head = 48
	}
	m.I32(int32(len(f.objects)))
	var data []byte
	starts := make([]int, len(f.objects))
	for i, o := range f.objects {
		for len(data)%8 != 0 {
			data = append(data, 0)
		}
		starts[i] = len(data)
		data = append(data, o.data...)
	}
	for i, o := range f.objects {
		for (head+m.Len())%4 != 0 {
			m.U8(0)
		}
		m.U64(uint64(o.id))
		if v >= 22 {
			m.U64(uint64(starts[i]))
		} else {
			m.U32(uint32(starts[i]))
		}
		m.U32(uint32(len(o.data))).I32(int32(index(classes, o.class)))
	}
	m.I32(0) // script types
	m.I32(int32(len(f.Externals)))
	for _, e := range f.Externals {
		m.CStr("").Raw(make([]byte, 16)).I32(0).CStr(e)
	}
	if v >= 20 {
		m.I32(0) // ref types
	}
	m.CStr("")
	meta := m.Out()
	off := (head + len(meta) + 15) / 16 * 16
	size := off + len(data)
	h := &W{Big: true}
	if v >= 22 {
		h.U32(0).U32(0).U32(v).U32(0).U8(b2u(f.Big)).Raw(make([]byte, 3))
		h.U32(uint32(len(meta))).U64(uint64(size)).U64(uint64(off)).U64(0)
	} else {
		h.U32(uint32(len(meta))).U32(uint32(size)).U32(v).U32(uint32(off)).U8(b2u(f.Big)).Raw(make([]byte, 3))
	}
	out := append(h.Out(), meta...)
	out = append(out, make([]byte, off-len(out))...)
	return append(out, data...)
}

func b2u(b bool) uint8 {
	if b {
		return 1
	}
	return 0
}

func contains(s []int32, v int32) bool { return index(s, v) >= 0 }

func index(s []int32, v int32) int {
	for i, x := range s {
		if x == v {
			return i
		}
	}
	return -1
}

// Bundle is a UnityFS bundle being written.
type Bundle struct {
	Format    uint32   // 6 if zero
	BlockSize int      // uncompressed bytes per block; 128 KiB if zero
	Modes     []uint16 // each block's compression in turn: 0 stored, 1 LZMA, 2 or 3 LZ4; LZ4 if empty
	InfoLZ4   bool     // compress the blocks-info with LZ4
	InfoAtEnd bool     // put the blocks-info last in the file
	Pad       bool     // align the blocks to 16, flagged
	files     []node
}

type node struct {
	name       string
	data       []byte
	serialized bool
}

// Add adds a file; serialized marks it as a serialized file.
func (b *Bundle) Add(name string, data []byte, serialized bool) {
	b.files = append(b.files, node{name, data, serialized})
}

// Bytes is the bundle.
func (b *Bundle) Bytes() []byte {
	format := b.Format
	if format == 0 {
		format = 6
	}
	size := b.BlockSize
	if size == 0 {
		size = 128 << 10
	}
	var stream []byte
	info := &W{Big: true}
	info.Raw(make([]byte, 16))
	var offs []int
	for _, f := range b.files {
		offs = append(offs, len(stream))
		stream = append(stream, f.data...)
	}
	var blocks []byte
	n := (len(stream) + size - 1) / size
	info.I32(int32(n))
	for i := range n {
		chunk := stream[i*size : min(len(stream), (i+1)*size)]
		mode := uint16(3)
		if len(b.Modes) > 0 {
			mode = b.Modes[i%len(b.Modes)]
		}
		c := chunk
		if mode == 2 || mode == 3 {
			c = LZ4(chunk)
		}
		info.U32(uint32(len(chunk))).U32(uint32(len(c))).U16(mode)
		blocks = append(blocks, c...)
	}
	info.I32(int32(len(b.files)))
	for i, f := range b.files {
		flags := uint32(0)
		if f.serialized {
			flags = 4
		}
		info.U64(uint64(offs[i])).U64(uint64(len(f.data))).U32(flags).CStr(f.name)
	}
	raw := info.Out()
	cinfo := raw
	flags := uint32(0x40)
	if b.InfoLZ4 {
		cinfo = LZ4(raw)
		flags |= 3
	}
	if b.InfoAtEnd {
		flags |= 0x80
	}
	if b.Pad {
		flags |= 0x200
	}
	h := &W{Big: true}
	h.CStr("UnityFS").U32(format).CStr("5.x.x").CStr("2019.1.0f2")
	sizeAt := h.Len()
	h.U64(0).U32(uint32(len(cinfo))).U32(uint32(len(raw))).U32(flags)
	out := h.Out()
	if format >= 7 {
		out = pad16(out)
	}
	if !b.InfoAtEnd {
		out = append(out, cinfo...)
	}
	if b.Pad {
		out = pad16(out)
	}
	out = append(out, blocks...)
	if b.InfoAtEnd {
		out = append(out, cinfo...)
	}
	binary.BigEndian.PutUint64(out[sizeAt:], uint64(len(out)))
	return out
}

func pad16(b []byte) []byte {
	for len(b)%16 != 0 {
		b = append(b, 0)
	}
	return b
}

// FS is a build's data folder in memory, by file name; a name matches
// regardless of case.
type FS map[string][]byte

var errMissing = errors.New("no such file")

// Open opens a file.
func (fs FS) Open(name string) (io.ReaderAt, int64, error) {
	for k, v := range fs {
		if strings.EqualFold(k, name) {
			return strings.NewReader(string(v)), int64(len(v)), nil
		}
	}
	return nil, 0, errMissing
}
