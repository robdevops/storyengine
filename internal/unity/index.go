package unity

import (
	"fmt"
	"io"
	"strings"
)

// Index is where a build's pictures are: each sprite's texture and the
// rectangle it takes of it, and each texture's size, format and where
// its pixels lie. It holds no file and none of the pixels, a few hundred
// bytes a sprite, so it can be kept while the build is closed, and a
// texture's pixels read from the one file of the data folder that holds
// them (Read).
type Index struct {
	files  map[string]*indexFile // by name in lower case
	blocks []block               // of the build's bundle, if it has one
	total  int64                 // the bundle's uncompressed bytes
	fonts  []Font
	build  *Build // for one read as it is used (Build.Lazy)
}

type indexFile struct {
	name      string
	externals []string
	sprites   map[int64]indexSprite
	textures  map[int64]Pixels
}

type indexSprite struct {
	texture PPtr
	rect    Rect
}

// Pixels is a texture's size and format, and where its pixels are: Size
// bytes from At in the file of the data folder named In (by any of its
// Names), or, if Bundled, in the uncompressed stream of the bundle In.
type Pixels struct {
	Width, Height, Format int32
	In                    string
	Bundled               bool
	At, Size              int64
}

// IndexSprite is a sprite as an index has it: its texture's pixels and
// the rectangle of the texture it takes.
type IndexSprite struct {
	Pixels Pixels
	Rect   Rect
}

// maxIndexFiles is the most files an index tries to read.
const maxIndexFiles = 1 << 16

// Index reads the index of the build's sprites and textures: of its
// files and those they refer to. A file or object that can't be read is
// left out of it.
func (b *Build) Index() *Index {
	x := &Index{files: map[string]*indexFile{}}
	if b.bundle != nil {
		x.blocks, x.total = b.bundle.blocks, b.bundle.total
	}
	queue := append(b.Files(), fontsFirst) // which can go unreferenced
	tried := map[string]bool{}
	for len(queue) > 0 && len(tried) < maxIndexFiles {
		name := queue[0]
		queue = queue[1:]
		if tried[strings.ToLower(name)] || x.file(name) != nil {
			continue
		}
		tried[strings.ToLower(name)] = true
		f, err := b.File(name)
		if err != nil {
			continue
		}
		queue = append(queue, f.externals...) // a bundle's files may refer to loose ones
		xf := &indexFile{name: name, externals: f.Externals(), sprites: map[int64]indexSprite{}, textures: map[int64]Pixels{}}
		for _, o := range f.objects {
			switch o.ClassID {
			case ClassSprite:
				if s, err := f.Sprite(o); err == nil {
					xf.sprites[o.PathID] = indexSprite{s.Texture, s.TextureRect}
				}
			case ClassTexture2D:
				if p, ok := b.pixels(f, o); ok {
					xf.textures[o.PathID] = p
				}
			case ClassFont:
				x.fonts = append(x.fonts, f.font(o))
			}
		}
		x.files[strings.ToLower(name)] = xf
	}
	return x
}

// Lazy is an index of the build that reads nothing ahead: each sprite
// asked for is read from the build as it is, opening only the files it
// goes through. It is for while the build is open, and for when what is
// opened matters more than how fast.
func (b *Build) Lazy() *Index {
	x := &Index{build: b}
	if b.bundle != nil {
		x.blocks, x.total = b.bundle.blocks, b.bundle.total
	}
	return x
}

// sprite is the sprite p refers to from the file named file, read from
// the build b.
func (b *Build) sprite(file string, p PPtr) (IndexSprite, error) {
	from, err := b.File(file)
	if err != nil {
		return IndexSprite{}, err
	}
	sf, o, err := b.Resolve(from, p)
	if err != nil {
		return IndexSprite{}, err
	}
	s, err := sf.Sprite(o)
	if err != nil {
		return IndexSprite{}, err
	}
	tf, o, err := b.Resolve(sf, s.Texture)
	if err != nil {
		return IndexSprite{}, err
	}
	px, ok := b.pixels(tf, o)
	if !ok {
		return IndexSprite{}, fmt.Errorf("%w: texture %d in %q", ErrFormat, o.PathID, tf.Name)
	}
	return IndexSprite{px, s.TextureRect}, nil
}

// pixels is where the pixels of texture o of file f are.
func (b *Build) pixels(f *SFile, o Object) (Pixels, bool) {
	t, err := f.Texture2D(o)
	if err != nil {
		return Pixels{}, false
	}
	p := Pixels{Width: t.Width, Height: t.Height, Format: t.Format}
	if t.Stream == "" || t.StreamSize <= 0 { // in the texture itself
		p.In, p.Bundled = f.src.name, f.src.bundled
		p.At, p.Size = f.src.at+f.data+o.Start+t.dataAt, int64(len(t.Data))
		return p, true
	}
	at, ok := b.streamed(t.Stream, t.StreamOffset, t.StreamSize)
	p.In, p.Bundled, p.At, p.Size = at.In, at.Bundled, at.At, at.Size
	return p, ok
}

// streamed is where size bytes from offset of the file named name are:
// one of the data folder, not opened till read, or one in the bundle.
func (b *Build) streamed(name string, offset, size int64) (Pixels, bool) {
	p := Pixels{In: name, At: offset, Size: size}
	if b.bundle != nil {
		for _, c := range candidates(name) {
			if nd, ok := b.bundle.node(c); ok {
				if offset < 0 || offset > nd.Size || size > nd.Size-offset {
					return Pixels{}, false
				}
				p.In, p.Bundled, p.At = bundleName, true, nd.Offset+offset
				break
			}
		}
	}
	return p, true
}

// Names is the names a file of the data folder named name may have, as
// a texture's or a file's reference to it gives it, in the order they
// are tried.
func Names(name string) []string { return candidates(name) }

// file is the file of the index a reference names name, as Build.File
// finds it.
func (x *Index) file(name string) *indexFile {
	if f := x.files[strings.ToLower(name)]; f != nil {
		return f
	}
	for _, c := range candidates(name) {
		if f := x.files[strings.ToLower(c)]; f != nil {
			return f
		}
	}
	return nil
}

// resolve is the file and path id p refers to from the file from.
func (x *Index) resolve(from *indexFile, p PPtr) (*indexFile, int64, error) {
	if p.Null() {
		return nil, 0, fmt.Errorf("%w: a null reference", ErrMissing)
	}
	if p.FileID == 0 {
		return from, p.PathID, nil
	}
	if p.FileID < 0 || int(p.FileID) > len(from.externals) {
		return nil, 0, fmt.Errorf("%w: file %d of %q", ErrFormat, p.FileID, from.name)
	}
	f := x.file(from.externals[p.FileID-1])
	if f == nil {
		return nil, 0, fmt.Errorf("%w: %q", ErrMissing, from.externals[p.FileID-1])
	}
	return f, p.PathID, nil
}

// Sprite is the sprite p refers to from the file named file.
func (x *Index) Sprite(file string, p PPtr) (IndexSprite, error) {
	if x.build != nil {
		return x.build.sprite(file, p)
	}
	from := x.file(file)
	if from == nil {
		return IndexSprite{}, fmt.Errorf("%w: %q", ErrMissing, file)
	}
	sf, id, err := x.resolve(from, p)
	if err != nil {
		return IndexSprite{}, err
	}
	s, ok := sf.sprites[id]
	if !ok {
		return IndexSprite{}, fmt.Errorf("%w: sprite %d in %q", ErrMissing, id, sf.name)
	}
	tf, id, err := x.resolve(sf, s.texture)
	if err != nil {
		return IndexSprite{}, err
	}
	t, ok := tf.textures[id]
	if !ok {
		return IndexSprite{}, fmt.Errorf("%w: texture %d in %q", ErrMissing, id, tf.name)
	}
	return IndexSprite{t, s.rect}, nil
}

// Read reads a texture's pixels, p, from r, the file of the data folder
// p.In names, of n bytes: an error if they run past its end, or are over
// limit bytes. A bundle's blocks are read in order, so r may be one that
// reads forward best.
func (x *Index) Read(r io.ReaderAt, n int64, p Pixels, limit int64) ([]byte, error) {
	end := n
	if p.Bundled {
		end = x.total
	}
	if p.At < 0 || p.Size < 0 || p.At > end || p.Size > end-p.At || p.Size > limit {
		return nil, fmt.Errorf("%w: a texture past the end of %q", ErrFormat, p.In)
	}
	b := make([]byte, p.Size)
	var from io.ReaderAt = r
	if p.Bundled {
		from = stream{&Bundle{r: r, blocks: x.blocks, total: x.total}}
	}
	if err := readFull(from, b, p.At); err != nil {
		return nil, err
	}
	return b, nil
}
