package unity

import (
	"encoding/binary"
	"io"
	"iter"
	"strings"
)

// Font is where a font of the build is: Unity's own data of it, which has
// the font's file in it.
type Font struct {
	name  string // its file's
	at    Pixels
	order binary.ByteOrder
}

// In is the file of the data folder that holds the font, by any of its
// Names.
func (t Font) In() string { return t.at.In }

func (f *SFile) font(o Object) Font {
	return Font{f.Name, Pixels{In: f.src.name, Bundled: f.src.bundled, At: f.src.at + f.data + o.Start, Size: o.Size}, f.order}
}

// fontsFirst is the file a build keeps what its code loads by name in: the
// fonts for the letters its others don't have are there.
const fontsFirst = "resources.assets"

// Fonts are the fonts of the build, those of fontsFirst first.
func (x *Index) Fonts() iter.Seq[Font] {
	first := func(name string) bool { return strings.EqualFold(name, fontsFirst) }
	return func(yield func(Font) bool) {
		if x.build == nil {
			for _, want := range []bool{true, false} {
				for _, t := range x.fonts {
					if first(t.name) == want && !yield(t) {
						return
					}
				}
			}
			return
		}
		each := func(name string) bool {
			f, err := x.build.File(name)
			if err != nil {
				return true
			}
			for _, o := range f.objects {
				if o.ClassID == ClassFont && !yield(f.font(o)) {
					return false
				}
			}
			return true
		}
		if !each(fontsFirst) {
			return
		}
		for _, name := range x.build.Files() {
			if !first(name) && !each(name) {
				return
			}
		}
	}
}

// ReadFont reads the file of font t, as Read reads a texture's pixels:
// laid out as Unity has it from 5.5 on; none if it isn't in the build, as
// that of a font of the system isn't.
func (x *Index) ReadFont(r io.ReaderAt, n int64, t Font, limit int64) ([]byte, error) {
	b, err := x.Read(r, n, t.at, limit)
	if err != nil {
		return nil, err
	}
	c := &cursor{b: b, order: t.order}
	c.str()                  // name
	c.f32()                  // line spacing
	c.pptr()                 // material
	c.f32()                  // size
	c.pptr()                 // texture
	c.skip(4 * 5)            // first character, tracking, spacing, padding, case
	c.skip(44 * c.count(44)) // where each character is on the texture
	c.skip(8 * c.count(8))   // kerning
	c.f32()                  // pixel scale
	out := c.bytes()
	return out, c.err
}
