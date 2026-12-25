package unity

import "fmt"

// AudioClip is a sound clip's name and where its data is, in the build's
// own container (FSB5): Size bytes from Offset in the file Source.
type AudioClip struct {
	Name         string
	Source       string
	Offset, Size int64
}

// AudioClip reads a sound clip, laid out as Unity has it from 2017 on.
func (f *SFile) AudioClip(o Object) (AudioClip, error) {
	var a AudioClip
	if _, err := f.pictureVersion(Unity2017); err != nil {
		return a, err
	}
	err := f.read(o, ClassAudioClip, func(c *cursor) {
		a.Name = c.str()
		c.skip(4 * 5) // load type, channels, frequency, bits a sample, length
		c.u8()        // tracker format
		c.u8()        // ambisonic
		c.align()
		c.i32() // subsound
		c.u8()  // preload
		c.u8()  // load in the background
		c.u8()  // legacy 3D
		c.align()
		a.Source = c.str()
		c.align()
		a.Offset, a.Size = int64(c.u64()), int64(c.u64())
		c.i32() // compression
		whole(c)
	})
	return a, err
}

// Clip is where the data of the sound clip p refers to from the file
// named file is, read from the build itself, for an index's Read.
func (x *Index) Clip(file string, p PPtr) (Pixels, error) {
	b := x.build
	if b == nil {
		return Pixels{}, fmt.Errorf("%w: a sound clip of an index read ahead", ErrMissing)
	}
	from, err := b.File(file)
	if err != nil {
		return Pixels{}, err
	}
	f, o, err := b.Resolve(from, p)
	if err != nil {
		return Pixels{}, err
	}
	a, err := f.AudioClip(o)
	if err != nil {
		return Pixels{}, err
	}
	at, ok := b.streamed(a.Source, a.Offset, a.Size)
	if !ok {
		return Pixels{}, fmt.Errorf("%w: sound clip %d in %q", ErrFormat, o.PathID, f.Name)
	}
	return at, nil
}
