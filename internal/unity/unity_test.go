package unity_test

import (
	"bytes"
	"errors"
	"io"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/unitytest"
)

// pattern is n bytes that don't repeat soon, so a misplaced read shows.
func pattern(n int, seed byte) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(i*7+i/251) ^ seed
	}
	return b
}

func open(t *testing.T, b []byte) *unity.Bundle {
	t.Helper()
	bn, err := unity.OpenBundle(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	return bn
}

func readAll(t *testing.T, bn *unity.Bundle, name string) []byte {
	t.Helper()
	r, n, err := bn.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	b := make([]byte, n)
	if _, err := r.ReadAt(b, 0); err != nil {
		t.Fatal(err)
	}
	return b
}

// TestBundle: files read whole and across block boundaries, from stored,
// LZ4 and mixed blocks, in each header layout and format 6 to 8; names
// match regardless of case; LZMA blocks are refused.
func TestBundle(t *testing.T) {
	alice, bob := pattern(5000, 1), append(bytes.Repeat([]byte{9}, 3000), pattern(2000, 2)...)
	for name, b := range map[string]unitytest.Bundle{
		"stored":                        {BlockSize: 1024, Modes: []uint16{0}},
		"lz4":                           {BlockSize: 1024, Modes: []uint16{3}, InfoLZ4: true},
		"mixed":                         {BlockSize: 700, Modes: []uint16{0, 2, 3}},
		"info at end":                   {BlockSize: 1024, InfoAtEnd: true, InfoLZ4: true},
		"padded":                        {BlockSize: 1024, Pad: true},
		"format 7":                      {Format: 7, BlockSize: 1024, InfoLZ4: true},
		"format 8":                      {Format: 8, BlockSize: 1024, InfoLZ4: true},
		"format 8, padded, info at end": {Format: 8, BlockSize: 1024, InfoLZ4: true, Pad: true, InfoAtEnd: true},
		"format 8, all LZ4HC":           {Format: 8, BlockSize: 256, Modes: []uint16{3}, InfoLZ4: true, Pad: true},
		"one block":                     {},
	} {
		b.Add("alice.assets", alice, true)
		b.Add("bob.resS", bob, false)
		bn := open(t, b.Bytes())
		files := bn.Files()
		if len(files) != 2 || files[0].Path != "alice.assets" || !files[0].Serialized() || files[1].Serialized() || files[1].Offset != 5000 {
			t.Fatalf("%s: %+v", name, files)
		}
		if !bytes.Equal(readAll(t, bn, "Alice.Assets"), alice) || !bytes.Equal(readAll(t, bn, "bob.resS"), bob) {
			t.Fatalf("%s: wrong bytes", name)
		}
		r, _, _ := bn.Open("bob.resS")
		p := make([]byte, 100) // across a block boundary, near the end of the file
		if _, err := r.ReadAt(p, 2950); err != nil || !bytes.Equal(p, bob[2950:3050]) {
			t.Fatalf("%s: %v", name, err)
		}
		if n, err := r.ReadAt(p, 4950); n != 50 || err != io.EOF {
			t.Fatalf("%s: read past the end: %d %v", name, n, err)
		}
		if _, _, err := bn.Open("carol.assets"); !errors.Is(err, unity.ErrMissing) {
			t.Fatalf("%s: %v", name, err)
		}
	}
	b := unitytest.Bundle{BlockSize: 1024, Modes: []uint16{0, 1}}
	b.Add("alice.assets", alice, true)
	r, _, _ := open(t, b.Bytes()).Open("alice.assets")
	if _, err := r.ReadAt(make([]byte, 100), 1000); !errors.Is(err, unity.ErrFormat) {
		t.Fatalf("LZMA: %v", err)
	}
}

// TestNotABundle: other files, bundles of a format after 8 or with flags
// this package doesn't know, and bundles whose numbers don't fit, are
// refused.
func TestNotABundle(t *testing.T) {
	var b unitytest.Bundle
	b.Add("alice.assets", pattern(100, 0), true)
	good := b.Bytes()
	flagsAt := len("UnityFS\x00") + 4 + len("5.x.x\x002019.1.0f2\x00") + 8 + 4 + 4
	bad := func(f func(b []byte)) []byte {
		c := bytes.Clone(good)
		f(c)
		return c
	}
	for name, data := range map[string][]byte{
		"empty":      nil,
		"other":      []byte("PK\x03\x04 Alice's letter to Bob"),
		"old format": bad(func(b []byte) { b[11] = 5 }),
		"format 9":   bad(func(b []byte) { b[11] = 9 }),
		"flag 0x400": bad(func(b []byte) { b[flagsAt+2] |= 0x04 }),
		"high flag":  bad(func(b []byte) { b[flagsAt] |= 0x80 }),
		"cut":        good[:len(good)-20],
		"info size":  bad(func(b []byte) { b[len("UnityFS\x00")+4+len("5.x.x\x002019.1.0f2\x00")+8+3] = 0xff }),
	} {
		if _, err := unity.OpenBundle(bytes.NewReader(data), int64(len(data))); !errors.Is(err, unity.ErrFormat) {
			t.Errorf("%s: %v", name, err)
		}
	}
	data := bad(func(b []byte) { b[flagsAt+2] |= 0x04 })
	if _, err := unity.OpenBundle(bytes.NewReader(data), int64(len(data))); err == nil || !strings.Contains(err.Error(), "bundle flags 0x440") {
		t.Errorf("unknown flag: %v", err)
	}
}

// TestSerialized: the object table and externals of each format version
// read, with type trees skipped and either byte order.
func TestSerialized(t *testing.T) {
	for _, f := range []unitytest.File{
		{}, {TypeTree: true}, {Version: 17}, {Version: 20, TypeTree: true}, {Version: 21, TypeTree: true},
		{Version: 22, TypeTree: true}, {Big: true}, {Unity: "2022.3.1f1", Version: 22},
	} {
		f.Externals = []string{"sharedassets0.assets", "library/unity default resources"}
		f.Add(1, 1, []byte("Alice"))
		f.Add(-7, 114, pattern(37, 3))
		f.Add(1<<40, 49, nil)
		b := f.Bytes()
		s, err := unity.ReadSerialized(bytes.NewReader(b), int64(len(b)))
		if err != nil {
			t.Fatalf("%+v: %v", f, err)
		}
		objs := s.Objects()
		if len(objs) != 3 || objs[0].ClassID != 1 || objs[1].PathID != -7 || objs[1].ClassID != 114 || objs[2].PathID != 1<<40 || objs[2].Size != 0 {
			t.Fatalf("%+v: %+v", f, objs)
		}
		if got, err := s.Read(objs[1]); err != nil || !bytes.Equal(got, pattern(37, 3)) {
			t.Fatalf("%+v: %v", f, err)
		}
		if o, ok := s.Find(1); !ok || o != objs[0] {
			t.Fatal("Find")
		}
		if _, ok := s.Find(2); ok {
			t.Fatal("Find of a missing object")
		}
		if ex := s.Externals(); len(ex) != 2 || ex[1] != "library/unity default resources" {
			t.Fatalf("%q", ex)
		}
		want := f.Version
		if want == 0 {
			want = 19
		}
		if s.Version != want || s.Unity == "" {
			t.Fatalf("%d %q", s.Version, s.Unity)
		}
	}
	for _, v := range []uint32{16, 23} {
		f := unitytest.File{Version: v}
		b := f.Bytes()
		if _, err := unity.ReadSerialized(bytes.NewReader(b), int64(len(b))); !errors.Is(err, unity.ErrFormat) {
			t.Fatalf("version %d: %v", v, err)
		}
	}
	f := unitytest.File{}
	f.Add(1, 1, []byte("Alice"))
	b := f.Bytes()
	for _, cut := range []int{0, 10, 30, len(b) - 1} {
		if _, err := unity.ReadSerialized(bytes.NewReader(b[:cut]), int64(cut)); !errors.Is(err, unity.ErrFormat) {
			t.Fatalf("cut at %d: %v", cut, err)
		}
	}
}

// counter counts the bytes read through it.
type counter struct {
	r io.ReaderAt
	n int64
}

func (c *counter) ReadAt(p []byte, off int64) (int, error) {
	n, err := c.r.ReadAt(p, off)
	c.n += int64(n)
	return n, err
}

// TestBounded: reading one object of a large bundle reads and keeps only
// the blocks it needs.
func TestBounded(t *testing.T) {
	var f unitytest.File
	f.Add(1, 49, []byte("Alice"))
	f.Add(2, 49, make([]byte, 32<<20)) // 256 blocks of zeros
	f.Add(3, 49, []byte("Bob"))
	var b unitytest.Bundle
	b.Add("big.assets", f.Bytes(), true)
	data := b.Bytes()
	if len(data) > 1<<20 {
		t.Fatalf("bundle of %d bytes", len(data))
	}
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	c := &counter{r: bytes.NewReader(data)}
	bn, err := unity.OpenBundle(c, int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	r, n, err := bn.Open("big.assets")
	if err != nil {
		t.Fatal(err)
	}
	s, err := unity.ReadSerialized(r, n)
	if err != nil {
		t.Fatal(err)
	}
	o, _ := s.Find(3)
	if got, err := s.Read(o); err != nil || string(got) != "Bob" {
		t.Fatalf("%q %v", got, err)
	}
	runtime.ReadMemStats(&after)
	if c.n > 64<<10 {
		t.Errorf("read %d bytes of the bundle", c.n)
	}
	if grew := after.TotalAlloc - before.TotalAlloc; grew > 2<<20 {
		t.Errorf("allocated %d bytes", grew)
	}
}

func FuzzBundle(f *testing.F) {
	for _, b := range []unitytest.Bundle{{BlockSize: 64, Modes: []uint16{0, 3}}, {InfoLZ4: true, InfoAtEnd: true}, {Format: 7, Pad: true}, {Format: 8, Pad: true, InfoAtEnd: true, InfoLZ4: true}} {
		var s unitytest.File
		s.Add(1, 49, []byte("Alice"))
		b.Add("alice.assets", s.Bytes(), true)
		f.Add(b.Bytes())
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		bn, err := unity.OpenBundle(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return
		}
		for _, n := range bn.Files() {
			r, size, err := bn.Open(n.Path)
			if err != nil {
				t.Fatal(err)
			}
			r.ReadAt(make([]byte, min(size, 4096)), 0)
			if s, err := unity.ReadSerialized(r, size); err == nil {
				for _, o := range s.Objects() {
					s.Read(o)
				}
			}
		}
	})
}

func FuzzSerialized(f *testing.F) {
	for _, s := range []unitytest.File{{TypeTree: true, Externals: []string{"bob.assets"}}, {Version: 22, Big: true}} {
		s.Add(1, 114, []byte("Alice"))
		s.Add(2, 1, []byte("Bob"))
		f.Add(s.Bytes())
	}
	var s unitytest.File
	s.Add(1, 1, unitytest.GameObject("Alice", unitytest.Ref{Path: 2}))
	s.Add(2, 114, unitytest.MonoBehaviour(unitytest.Ref{Path: 1}, unitytest.Ref{Path: 3}, "", []byte("Bob")))
	s.Add(3, 115, unitytest.MonoScript("BobSays", "BobSays", "Garden", "Assembly-CSharp"))
	s.Add(4, 49, unitytest.TextAsset("letter", []byte("Dear Bob")))
	s.Add(5, 141, unitytest.BuildSettings("Assets/Gate.unity"))
	s.Add(6, 28, unitytest.Texture{Name: "gate", Data: []byte{1, 2}}.Bytes())
	s.Add(7, 213, unitytest.Sprite{Name: "gate", Texture: unitytest.Ref{Path: 6}}.Bytes())
	s.Add(8, 224, unitytest.Transform{GameObject: unitytest.Ref{Path: 1}, Children: []unitytest.Ref{{Path: 9}}, Rect: true}.Bytes())
	s.Add(9, 213, unitytest.Sprite{Mesh: []float32{0, 0, 0, 8, 8, 8}}.Bytes())
	s.Add(10, 223, unitytest.Canvas(unitytest.Ref{Path: 1}, unity.CanvasWorld, 1))
	s.Add(11, 20, unitytest.Camera(unitytest.Ref{Path: 1}, [4]float32{0.25, 0.5, 0.75, 1}, 60))
	f.Add(s.Bytes())
	f.Fuzz(func(t *testing.T, data []byte) {
		s, err := unity.ReadSerialized(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return
		}
		for _, o := range s.Objects() {
			if _, err := s.Read(o); err != nil {
				t.Fatalf("object %d: %v", o.PathID, err)
			}
			switch o.ClassID {
			case unity.ClassGameObject:
				s.GameObject(o)
			case unity.ClassMonoBehaviour:
				s.MonoBehaviour(o)
			case unity.ClassMonoScript:
				s.MonoScript(o)
			case unity.ClassTextAsset:
				s.TextAsset(o)
			case unity.ClassBuildSettings:
				s.BuildSettings(o)
			case unity.ClassTexture2D:
				s.Texture2D(o)
			case unity.ClassSprite:
				if sp, err := s.Sprite(o); err == nil {
					sp.Mesh()
				}
			case unity.ClassCanvas:
				s.Canvas(o)
			case unity.ClassCamera:
				s.Camera(o)
			case unity.ClassTransform, unity.ClassRectTransform:
				s.Transform(o)
			}
		}
		s.Externals()
	})
}

// eofReader reports io.EOF along with the last bytes of its data, as
// io.ReaderAt allows.
type eofReader struct{ r *bytes.Reader }

func (e eofReader) ReadAt(p []byte, off int64) (int, error) {
	n, err := e.r.ReadAt(p, off)
	if err == nil && off+int64(n) == e.r.Size() {
		err = io.EOF
	}
	return n, err
}

// TestReaderEOF: a file read to its last byte through a reader that says
// io.EOF there still reads, and a negative size is refused.
func TestReaderEOF(t *testing.T) {
	var f unitytest.File
	f.Add(1, 49, unitytest.TextAsset("letter", []byte("Dear Bob")))
	sb := f.Bytes()
	s, err := unity.ReadSerialized(eofReader{bytes.NewReader(sb)}, int64(len(sb)))
	if err != nil {
		t.Fatal(err)
	}
	if ta, err := s.TextAsset(s.Objects()[0]); err != nil || string(ta.Data) != "Dear Bob" {
		t.Fatalf("%+v %v", ta, err)
	}
	for _, b := range []unitytest.Bundle{{Modes: []uint16{0}}, {Modes: []uint16{3}, InfoAtEnd: true}} {
		b.Add("alice.assets", sb, true)
		data := b.Bytes()
		bn, err := unity.OpenBundle(eofReader{bytes.NewReader(data)}, int64(len(data)))
		if err != nil {
			t.Fatal(err)
		}
		r, n, _ := bn.Open("alice.assets")
		got := make([]byte, n)
		if _, err := r.ReadAt(got, 0); err != nil || !bytes.Equal(got, sb) {
			t.Fatalf("%+v: %v", b, err)
		}
	}
	if _, err := unity.OpenBundle(bytes.NewReader(nil), -1); !errors.Is(err, unity.ErrFormat) {
		t.Fatalf("bundle of size -1: %v", err)
	}
	if _, err := unity.ReadSerialized(bytes.NewReader(nil), -1); !errors.Is(err, unity.ErrFormat) {
		t.Fatalf("serialized file of size -1: %v", err)
	}
}

// TestMesh: a sprite with no texture has its triangles, in its own
// pixels, with their colour; and a canvas and a camera are read.
func TestMesh(t *testing.T) {
	s := &unitytest.File{Unity: "2022.3.1f1"}
	corners := []float32{-0.5, -0.5, -0.5, 0.5, 0.5, 0.5}
	sprite := unitytest.Sprite{Unity: "2022.3", Rect: [4]float32{0, 0, 100, 100}, Mesh: corners, Tint: [4]uint8{255, 0, 51, 255}, Border: [4]float32{1, 2, 3, 4}}
	s.Add(1, 213, sprite.Bytes())
	sprite.Texture = unitytest.Ref{Path: 9}
	s.Add(2, 213, sprite.Bytes())
	s.Add(3, 223, unitytest.Canvas(unitytest.Ref{Path: 5}, unity.CanvasWorld, -3))
	s.Add(4, 20, unitytest.Camera(unitytest.Ref{Path: 5}, [4]float32{0.25, 0.5, 0.75, 1}, 60))
	data := s.Bytes()
	f, err := unity.ReadSerialized(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	at := func(id int64) unity.Object { o, _ := f.Find(id); return o }
	sp, err := f.Sprite(at(1))
	if err != nil {
		t.Fatal(err)
	}
	c := [4]float64{1, 0, 0.2, 1}
	if got, want := sp.Mesh(), []unity.MeshPoint{{X: 0, Y: 0, Color: c}, {X: 0, Y: 100, Color: c}, {X: 100, Y: 100, Color: c}}; !slices.Equal(got, want) {
		t.Errorf("mesh %v, want %v", got, want)
	}
	if sp.Border != [4]float32{1, 2, 3, 4} {
		t.Errorf("border %v", sp.Border)
	}
	if sp, err := f.Sprite(at(2)); err != nil || sp.Mesh() != nil {
		t.Errorf("one with a texture: %v, %v", sp.Mesh(), err)
	}
	if v, err := f.Canvas(at(3)); err != nil || !v.Enabled || v.GameObject.PathID != 5 || v.Mode != unity.CanvasWorld || v.Order != -3 {
		t.Errorf("canvas %+v, %v", v, err)
	}
	if v, err := f.Camera(at(4)); err != nil || v.Back != [4]float32{0.25, 0.5, 0.75, 1} || v.View != 60 {
		t.Errorf("camera %+v, %v", v, err)
	}
}
