// Package unity reads what the story engine needs of a game built with
// Unity: the UnityFS bundle a build packs its files in, the serialized
// files inside it or beside it with their objects, the few native
// objects a story needs (scripts, game objects, scenes, text, sprites
// and textures), and the references between objects across files. It
// reads lazily: a bundle's blocks are decompressed as they are read, a
// few at a time, and no file is read whole.
package unity

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"
)

// ErrFormat is a file that isn't a Unity bundle or serialized file, or is
// damaged, or one in a form this package doesn't read.
var ErrFormat = errors.New("not a Unity file, or a damaged one")

// ErrMissing is a file or object that isn't there.
var ErrMissing = errors.New("not in the Unity build")

const (
	maxBundle     = 1 << 30 // uncompressed bytes in a bundle
	maxBlock      = 4 << 20 // uncompressed bytes in one block
	maxBlocksInfo = 16 << 20
	cacheBlocks   = 8
)

// Node is a file in a bundle.
type Node struct {
	Path         string
	Offset, Size int64 // in the bundle's uncompressed stream
	Flags        uint32
}

// Serialized reports whether the node is marked as a serialized file
// rather than a resource, like a texture's stream data.
func (n Node) Serialized() bool { return n.Flags&4 != 0 }

type block struct {
	usize, csize uint32
	flags        uint16
	coff, uoff   int64 // where it starts in the file, and in the stream
}

// Bundle is a UnityFS bundle.
type Bundle struct {
	r      io.ReaderAt
	blocks []block
	nodes  []Node
	total  int64

	mu    sync.Mutex
	cache []cached // most recently used first
}

type cached struct {
	block int
	b     []byte
}

// OpenBundle reads the header and file list of the UnityFS bundle r,
// of size bytes.
func OpenBundle(r io.ReaderAt, size int64) (*Bundle, error) {
	if size < 0 {
		return nil, ErrFormat
	}
	head := make([]byte, min(size, 512))
	if _, err := r.ReadAt(head, 0); err != nil && err != io.EOF {
		return nil, err
	}
	c := &cursor{b: head, order: binary.BigEndian}
	if c.cstr() != "UnityFS" {
		return nil, ErrFormat
	}
	format := c.u32()
	c.cstr() // player version
	c.cstr() // engine revision
	c.u64()  // size
	csize, usize, flags := c.u32(), c.u32(), c.u32()
	if c.err != nil {
		return nil, ErrFormat
	}
	if format < 6 || format > 8 {
		return nil, fmt.Errorf("%w: bundle format %d", ErrFormat, format)
	}
	// The flags are the blocks-info's compression (0x3f), whether the
	// file list is combined with it (0x40), whether it comes last (0x80),
	// the old web player's bit (0x100) and the padding before the blocks
	// (0x200). Any other bit, such as the encryption bit some regional
	// builds set, is refused, so such a bundle fails with a clear error
	// instead of decoding nonsense. Bundles that UnityCN encrypts can set
	// 0x200 too, as their own mark; they then fail when their blocks
	// decode.
	if flags&^0x3ff != 0 {
		return nil, fmt.Errorf("%w: bundle flags %#x", ErrFormat, flags)
	}
	pos := int64(c.p)
	if format >= 7 {
		pos = align(pos, 16)
	}
	if int64(csize) > size || usize > maxBlocksInfo {
		return nil, ErrFormat
	}
	infoAt := pos
	if flags&0x80 != 0 {
		infoAt = size - int64(csize)
	} else {
		pos += int64(csize)
	}
	if infoAt < 0 || infoAt+int64(csize) > size {
		return nil, ErrFormat
	}
	raw := make([]byte, csize)
	if err := readFull(r, raw, infoAt); err != nil {
		return nil, ErrFormat
	}
	info, err := decompress(raw, int(usize), uint16(flags))
	if err != nil {
		return nil, err
	}
	if flags&0x200 != 0 {
		pos = align(pos, 16)
	}
	b := &Bundle{r: r}
	c = &cursor{b: info, order: binary.BigEndian}
	c.skip(16) // hash
	n := c.count(10)
	for range n {
		bl := block{usize: c.u32(), csize: c.u32(), flags: c.u16(), coff: pos, uoff: b.total}
		if bl.usize > maxBlock || bl.csize > 2*maxBlock || bl.flags&0x3f == 0 && bl.csize != bl.usize {
			return nil, ErrFormat
		}
		pos += int64(bl.csize)
		b.total += int64(bl.usize)
		if pos > size || b.total > maxBundle {
			return nil, ErrFormat
		}
		b.blocks = append(b.blocks, bl)
	}
	n = c.count(21)
	for range n {
		nd := Node{Offset: int64(c.u64()), Size: int64(c.u64()), Flags: c.u32(), Path: c.cstr()}
		if c.err == nil && (nd.Offset < 0 || nd.Size < 0 || nd.Offset > b.total || nd.Size > b.total-nd.Offset) {
			return nil, ErrFormat
		}
		b.nodes = append(b.nodes, nd)
	}
	if c.err != nil {
		return nil, ErrFormat
	}
	return b, nil
}

// decompress decodes a block compressed as flags say.
func decompress(src []byte, usize int, flags uint16) ([]byte, error) {
	switch flags & 0x3f {
	case 0:
		if len(src) != usize {
			return nil, ErrFormat
		}
		return src, nil
	case 1:
		return nil, fmt.Errorf("%w: LZMA blocks", ErrFormat)
	case 2, 3:
		dst := make([]byte, usize)
		if err := decodeLZ4Block(dst, src); err != nil {
			return nil, err
		}
		return dst, nil
	}
	return nil, fmt.Errorf("%w: compression %d", ErrFormat, flags&0x3f)
}

// Files lists the files in the bundle.
func (b *Bundle) Files() []Node { return append([]Node(nil), b.nodes...) }

// Open opens the file in the bundle named name, regardless of case.
func (b *Bundle) Open(name string) (io.ReaderAt, int64, error) {
	if n, ok := b.node(name); ok {
		return io.NewSectionReader(stream{b}, n.Offset, n.Size), n.Size, nil
	}
	return nil, 0, fmt.Errorf("%w: %q", ErrMissing, name)
}

// node is the file in the bundle named name, regardless of case.
func (b *Bundle) node(name string) (Node, bool) {
	for _, n := range b.nodes {
		if strings.EqualFold(n.Path, name) {
			return n, true
		}
	}
	return Node{}, false
}

// stream reads the bundle's uncompressed stream.
type stream struct{ b *Bundle }

func (s stream) ReadAt(p []byte, off int64) (int, error) {
	b := s.b
	if off < 0 {
		return 0, ErrFormat
	}
	n := 0
	for n < len(p) {
		at := off + int64(n)
		if at >= b.total {
			return n, io.EOF
		}
		i := sort.Search(len(b.blocks), func(i int) bool { return b.blocks[i].uoff+int64(b.blocks[i].usize) > at })
		bl := b.blocks[i]
		in := at - bl.uoff
		want := min(int64(len(p)-n), int64(bl.usize)-in)
		if bl.flags&0x3f == 0 { // stored: read it in place
			if err := readFull(b.r, p[n:n+int(want)], bl.coff+in); err != nil {
				return n, err
			}
		} else {
			data, err := b.block(i)
			if err != nil {
				return n, err
			}
			copy(p[n:], data[in:in+want])
		}
		n += int(want)
	}
	return n, nil
}

// block is block i decompressed, from the cache if it's there.
func (b *Bundle) block(i int) ([]byte, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for k, c := range b.cache {
		if c.block == i {
			copy(b.cache[1:k+1], b.cache[:k])
			b.cache[0] = c
			return c.b, nil
		}
	}
	bl := b.blocks[i]
	raw := make([]byte, bl.csize)
	if err := readFull(b.r, raw, bl.coff); err != nil {
		return nil, err
	}
	data, err := decompress(raw, int(bl.usize), bl.flags)
	if err != nil {
		return nil, err
	}
	if len(b.cache) < cacheBlocks {
		b.cache = append(b.cache, cached{})
	}
	copy(b.cache[1:], b.cache)
	b.cache[0] = cached{i, data}
	return data, nil
}

func align(n, to int64) int64 { return (n + to - 1) / to * to }
