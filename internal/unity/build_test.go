package unity_test

import (
	"archive/zip"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/unitytest"
)

func readFile(t *testing.T, b []byte) *unity.SFile {
	t.Helper()
	s, err := unity.ReadSerialized(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func find(t *testing.T, s *unity.SFile, id int64) unity.Object {
	t.Helper()
	o, ok := s.Find(id)
	if !ok {
		t.Fatalf("no object %d", id)
	}
	return o
}

// TestNative: each native class read from data written as Unity 2019.1
// writes it.
func TestNative(t *testing.T) {
	var f unitytest.File
	f.Add(1, 1, unitytest.GameObject("Alice", unitytest.Ref{Path: 2}, unitytest.Ref{File: 1, Path: 9}))
	f.Add(2, 114, unitytest.MonoBehaviour(unitytest.Ref{Path: 1}, unitytest.Ref{Path: 3}, "", []byte{1, 2, 3}))
	f.Add(3, 115, unitytest.MonoScript("BobSays", "BobSays", "Garden", "Assembly-CSharp"))
	f.Add(4, 49, unitytest.TextAsset("letter", []byte("Dear Bob")))
	f.Add(5, 141, unitytest.BuildSettings("Assets/Gate.unity", "Assets/Garden.unity"))
	f.Add(6, 28, unitytest.Texture{Name: "gate", Width: 64, Height: 32, Format: 4, Data: []byte{9, 8, 7}}.Bytes())
	f.Add(7, 28, unitytest.Texture{Name: "garden", Width: 8, Height: 8, Format: 28, Stream: "sharedassets0.assets.resS", Offset: 16, Size: 32}.Bytes())
	f.Add(8, 213, unitytest.Sprite{Name: "gate", Rect: [4]float32{0, 0, 64, 32}, TextureRect: [4]float32{1, 2, 3, 4}, Texture: unitytest.Ref{Path: 6}}.Bytes())
	f.Add(9, 4, unitytest.Transform{GameObject: unitytest.Ref{Path: 1}, Children: []unitytest.Ref{{Path: 10}}}.Bytes())
	f.Add(10, 224, unitytest.Transform{GameObject: unitytest.Ref{Path: 11}, Father: unitytest.Ref{Path: 9}, Rect: true}.Bytes())
	s := readFile(t, f.Bytes())

	g, err := s.GameObject(find(t, s, 1))
	if err != nil || g.Name != "Alice" || !g.Active || g.Layer != 5 || len(g.Components) != 2 || g.Components[1] != (unity.PPtr{FileID: 1, PathID: 9}) {
		t.Fatalf("%+v %v", g, err)
	}
	m, err := s.MonoBehaviour(find(t, s, 2))
	if err != nil || m.GameObject.PathID != 1 || !m.Enabled || m.Script.PathID != 3 || m.Name != "" || !bytes.Equal(m.Body, []byte{1, 2, 3}) {
		t.Fatalf("%+v %v", m, err)
	}
	sc, err := s.MonoScript(find(t, s, 3))
	if err != nil || sc != (unity.MonoScript{Name: "BobSays", Class: "BobSays", Namespace: "Garden", Assembly: "Assembly-CSharp"}) {
		t.Fatalf("%+v %v", sc, err)
	}
	ta, err := s.TextAsset(find(t, s, 4))
	if err != nil || ta.Name != "letter" || string(ta.Data) != "Dear Bob" {
		t.Fatalf("%+v %v", ta, err)
	}
	scenes, err := s.BuildSettings(find(t, s, 5))
	if err != nil || !slices.Equal(scenes, []string{"Assets/Gate.unity", "Assets/Garden.unity"}) {
		t.Fatalf("%q %v", scenes, err)
	}
	tx, err := s.Texture2D(find(t, s, 6))
	if err != nil || tx.Name != "gate" || tx.Width != 64 || tx.Height != 32 || tx.Format != 4 || tx.Mips != 1 || !bytes.Equal(tx.Data, []byte{9, 8, 7}) || tx.Stream != "" {
		t.Fatalf("%+v %v", tx, err)
	}
	tx, err = s.Texture2D(find(t, s, 7))
	if err != nil || len(tx.Data) != 0 || tx.Stream != "sharedassets0.assets.resS" || tx.StreamOffset != 16 || tx.StreamSize != 32 {
		t.Fatalf("%+v %v", tx, err)
	}
	sp, err := s.Sprite(find(t, s, 8))
	if err != nil || sp.Name != "gate" || sp.Rect != (unity.Rect{0, 0, 64, 32}) || sp.TextureRect != (unity.Rect{1, 2, 3, 4}) || sp.Texture != (unity.PPtr{PathID: 6}) {
		t.Fatalf("%+v %v", sp, err)
	}

	tr, err := s.Transform(find(t, s, 9))
	if err != nil || tr.GameObject.PathID != 1 || !slices.Equal(tr.Children, []unity.PPtr{{PathID: 10}}) || !tr.Father.Null() {
		t.Fatalf("%+v %v", tr, err)
	}
	tr, err = s.Transform(find(t, s, 10))
	if err != nil || tr.GameObject.PathID != 11 || len(tr.Children) != 0 || tr.Father.PathID != 9 {
		t.Fatalf("rect: %+v %v", tr, err)
	}

	// The wrong class, data left over, and textures of another version.
	if _, err := s.Sprite(find(t, s, 6)); !errors.Is(err, unity.ErrFormat) {
		t.Fatalf("a texture read as a sprite: %v", err)
	}
	var bad unitytest.File
	bad.Add(1, 1, append(unitytest.GameObject("Bob"), 0, 0, 0, 0, 0))
	bad.Add(2, 28, unitytest.Texture{Name: "gate"}.Bytes()[:20])
	b := readFile(t, bad.Bytes())
	if _, err := b.GameObject(find(t, b, 1)); !errors.Is(err, unity.ErrFormat) {
		t.Fatalf("data left over: %v", err)
	}
	if _, err := b.Texture2D(find(t, b, 2)); !errors.Is(err, unity.ErrFormat) {
		t.Fatalf("data cut short: %v", err)
	}
	for _, v := range []string{"0.0.0", "5.4.6f3", "Bob"} {
		other := unitytest.File{Unity: v}
		other.Add(1, 28, unitytest.Texture{Name: "gate"}.Bytes())
		o := readFile(t, other.Bytes())
		if _, err := o.Texture2D(find(t, o, 1)); !errors.Is(err, unity.ErrFormat) {
			t.Fatalf("version %q: %v", v, err)
		}
	}
}

// TestPictureVersions: textures and sprites are read as each version of
// Unity lays them out, before 2019.1 and after it, and data laid out for
// one version is not read as another's.
func TestPictureVersions(t *testing.T) {
	versions := map[string]string{"2017.4": "2017.4.40f1", "2019.1": "2019.1.0f2", "2022.3": "2022.3.10f1"}
	for layout, v := range versions {
		f := unitytest.File{Unity: v}
		f.Add(1, 28, unitytest.Texture{Name: "gate", Width: 64, Height: 32, Format: 4, Data: []byte{9, 8, 7}, Unity: layout}.Bytes())
		f.Add(2, 28, unitytest.Texture{Name: "garden", Width: 8, Height: 8, Format: 28, Stream: "sharedassets0.assets.resS", Offset: 16, Size: 32, Unity: layout}.Bytes())
		f.Add(3, 213, unitytest.Sprite{Name: "gate", Rect: [4]float32{0, 0, 64, 32}, TextureRect: [4]float32{1, 2, 3, 4}, Texture: unitytest.Ref{Path: 1}, Unity: layout}.Bytes())
		s := readFile(t, f.Bytes())
		tx, err := s.Texture2D(find(t, s, 1))
		if err != nil || tx.Name != "gate" || tx.Width != 64 || tx.Height != 32 || tx.Format != 4 || tx.Mips != 1 || !bytes.Equal(tx.Data, []byte{9, 8, 7}) {
			t.Errorf("%s: %+v %v", v, tx, err)
		}
		tx, err = s.Texture2D(find(t, s, 2))
		if err != nil || tx.Stream != "sharedassets0.assets.resS" || tx.StreamOffset != 16 || tx.StreamSize != 32 {
			t.Errorf("%s streamed: %+v %v", v, tx, err)
		}
		sp, err := s.Sprite(find(t, s, 3))
		if err != nil || sp.Rect != (unity.Rect{0, 0, 64, 32}) || sp.TextureRect != (unity.Rect{1, 2, 3, 4}) || sp.Texture != (unity.PPtr{PathID: 1}) {
			t.Errorf("%s sprite: %+v %v", v, sp, err)
		}
		for other := range versions {
			if other == layout {
				continue
			}
			g := unitytest.File{Unity: v}
			g.Add(1, 28, unitytest.Texture{Name: "gate", Width: 64, Height: 32, Data: []byte{9}, Unity: other}.Bytes())
			g.Add(2, 213, unitytest.Sprite{Name: "gate", Unity: other}.Bytes())
			o := readFile(t, g.Bytes())
			if _, err := o.Texture2D(find(t, o, 1)); err == nil {
				t.Errorf("a %s texture read as %s's", other, v)
			}
			if _, err := o.Sprite(find(t, o, 2)); err == nil {
				t.Errorf("a %s sprite read as %s's", other, v)
			}
		}
	}
	for s, want := range map[string]unity.Version{"2019.1.0f2": {Major: 2019, Minor: 1}, "5.6.7p1": {Major: 5, Minor: 6}, "2022.3": {Major: 2022, Minor: 3}} {
		if v, ok := unity.ParseVersion(s); !ok || v != want {
			t.Errorf("version %q: %v %v", s, v, ok)
		}
	}
	for _, s := range []string{"", "0.0.0", "Bob", "2019", "-1.2.3"} {
		if v, ok := unity.ParseVersion(s); ok {
			t.Errorf("version %q: %v", s, v)
		}
	}
}

// game is a small build: globalgamemanagers with the scenes, two levels,
// shared assets, and a built-in resource file in Resources.
func game() map[string][]byte {
	var gm, l0, l1, shared, builtin unitytest.File
	gm.Add(1, 141, unitytest.BuildSettings("Assets/Gate.unity", "Assets/Garden.unity"))
	gm.Add(2, 115, unitytest.MonoScript("AliceSays", "AliceSays", "Garden", "Assembly-CSharp"))
	l0.Externals = []string{"globalgamemanagers", "sharedassets0.assets", "library/unity default resources"}
	l0.Add(1, 1, unitytest.GameObject("Alice", unitytest.Ref{Path: 2}, unitytest.Ref{Path: 3}))
	l0.Add(2, 114, unitytest.MonoBehaviour(unitytest.Ref{Path: 1}, unitytest.Ref{File: 1, Path: 2}, "", []byte("hi")))
	l0.Add(3, 114, unitytest.MonoBehaviour(unitytest.Ref{Path: 1}, unitytest.Ref{}, "", nil)) // its script is missing
	l0.Add(4, 114, unitytest.MonoBehaviour(unitytest.Ref{Path: 1}, unitytest.Ref{File: 2, Path: 5}, "", nil))
	l0.Add(5, 213, unitytest.Sprite{Name: "font", Texture: unitytest.Ref{File: 3, Path: 10}}.Bytes())
	l0.Add(6, 213, unitytest.Sprite{Name: "gate", TextureRect: [4]float32{0, 0, 2, 2}, Texture: unitytest.Ref{File: 2, Path: 5}}.Bytes())
	l1.Externals = []string{"sharedassets1.assets"} // not in the build
	shared.Add(5, 28, unitytest.Texture{Name: "gate", Stream: "sharedassets0.assets.resS", Size: 4}.Bytes())
	builtin.Add(10, 28, unitytest.Texture{Name: "font"}.Bytes())
	return map[string][]byte{
		"globalgamemanagers":                gm.Bytes(),
		"level0":                            l0.Bytes(),
		"level1":                            l1.Bytes(),
		"sharedassets0.assets":              shared.Bytes(),
		"sharedassets0.assets.resS":         []byte("Bob!"),
		"Resources/unity default resources": builtin.Bytes(),
	}
}

// bundled is the same build with all but the built-in resources packed
// in data.unity3d, as a player build does.
func bundled() unitytest.FS {
	files := game()
	var b unitytest.Bundle
	b.BlockSize = 256
	b.Modes = []uint16{3, 0}
	for _, name := range []string{"globalgamemanagers", "level0", "level1", "sharedassets0.assets", "sharedassets0.assets.resS"} {
		b.Add(name, files[name], name != "sharedassets0.assets.resS")
		delete(files, name)
	}
	files["data.unity3d"] = b.Bytes()
	return unitytest.FS(files)
}

// TestBuild: a build loose in a folder, packed in a bundle, on disk and
// in a zip: its scenes, its files, references between them, scripts and
// streamed resources.
func TestBuild(t *testing.T) {
	dir := t.TempDir()
	for name, b := range game() {
		p := filepath.Join(dir, "Garden_Data", filepath.FromSlash(name))
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var zb bytes.Buffer
	zw := zip.NewWriter(&zb)
	for name, b := range bundled() {
		w, _ := zw.Create("Garden/Garden_Data/" + name)
		w.Write(b)
	}
	zw.Close()
	zr, err := zip.NewReader(bytes.NewReader(zb.Bytes()), int64(zb.Len()))
	if err != nil {
		t.Fatal(err)
	}
	for name, fsys := range map[string]unity.FS{
		"loose":  unitytest.FS(game()),
		"bundle": bundled(),
		"folder": unity.DirFS(filepath.Join(dir, "Garden_Data")),
		"zip":    unity.ZipFS(zr, "Garden/Garden_Data/"),
	} {
		b, err := unity.OpenBuild(fsys)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		scenes, err := b.Scenes()
		if err != nil || len(scenes) != 2 || scenes[1] != (unity.Scene{Path: "Assets/Garden.unity", File: "level1"}) {
			t.Fatalf("%s: %+v %v", name, scenes, err)
		}
		files := b.Files()
		slices.Sort(files)
		want := []string{"globalgamemanagers", "level0", "level1", "sharedassets0.assets"}
		if name != "bundle" && name != "zip" {
			want = []string{"globalgamemanagers", "level0", "level1", "library/unity default resources", "sharedassets0.assets"}
		}
		if !slices.Equal(files, want) {
			t.Fatalf("%s: files %q", name, files)
		}
		l0, err := b.File("LEVEL0")
		if err != nil {
			t.Fatal(err)
		}
		var scripts, missing int
		for _, o := range l0.Objects() {
			if o.ClassID != unity.ClassMonoBehaviour {
				continue
			}
			m, err := l0.MonoBehaviour(o)
			if err != nil {
				t.Fatal(err)
			}
			s, err := b.Script(l0, m)
			switch {
			case errors.Is(err, unity.ErrNoScript):
				missing++
			case err == nil && s.Class == "AliceSays":
				scripts++
			default: // a reference to a texture, not a script
				if !errors.Is(err, unity.ErrFormat) {
					t.Fatalf("%s: %v", name, err)
				}
			}
		}
		if scripts != 1 || missing != 1 {
			t.Fatalf("%s: %d scripts, %d missing", name, scripts, missing)
		}
		f, o, err := b.Resolve(l0, unity.PPtr{FileID: 2, PathID: 5})
		if err != nil || f.Name != "sharedassets0.assets" || o.ClassID != unity.ClassTexture2D {
			t.Fatalf("%s: %v", name, err)
		}
		tx, _ := f.Texture2D(o)
		r, n, err := b.Resource(tx.Stream)
		got := make([]byte, n)
		if err == nil {
			_, err = r.ReadAt(got, 0)
		}
		if err != nil || string(got) != "Bob!" {
			t.Fatalf("%s: stream %q %v", name, got, err)
		}
		sp, err := l0.Sprite(find(t, l0, 5))
		if err != nil {
			t.Fatal(err)
		}
		if f, _, err := b.Resolve(l0, sp.Texture); err != nil || f.Name != "library/unity default resources" {
			t.Fatalf("%s: built-in resources: %v", name, err)
		}
		for _, p := range []unity.PPtr{{}, {PathID: 99}, {FileID: 2, PathID: 99}} {
			if _, _, err := b.Resolve(l0, p); !errors.Is(err, unity.ErrMissing) {
				t.Fatalf("%s: %+v: %v", name, p, err)
			}
		}
		if _, _, err := b.Resolve(l0, unity.PPtr{FileID: 4, PathID: 1}); !errors.Is(err, unity.ErrFormat) {
			t.Fatalf("%s: file out of range: %v", name, err)
		}
		l1, _ := b.File("level1")
		if _, _, err := b.Resolve(l1, unity.PPtr{FileID: 1, PathID: 1}); !errors.Is(err, unity.ErrMissing) {
			t.Fatalf("%s: missing file: %v", name, err)
		}
		if _, _, err := b.Object("level0", 1); err != nil {
			t.Fatal(err)
		}
		if err := b.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := unity.OpenBuild(unitytest.FS{"level0": game()["level0"]}); !errors.Is(err, unity.ErrMissing) {
		t.Fatalf("no globalgamemanagers: %v", err)
	}
	if _, err := unity.OpenBuild(unitytest.FS{"data.unity3d": []byte("Alice")}); !errors.Is(err, unity.ErrFormat) {
		t.Fatalf("a damaged bundle: %v", err)
	}
}

// TestIndex: a build's index has each sprite's texture, across files,
// and where its pixels are, which are read from that one file alone: a
// file of the data folder, or the bundle's stream. A lazy index finds
// the same, read as it is asked.
func TestIndex(t *testing.T) {
	for _, lazy := range []bool{false, true} {
		for form, fsys := range map[string]unitytest.FS{"loose": game(), "bundle": bundled()} {
			name := form
			if lazy {
				name += ", lazy"
			}
			b, err := unity.OpenBuild(fsys)
			if err != nil {
				t.Fatal(err)
			}
			x := b.Index()
			if lazy {
				x = b.Lazy()
			}
			indexChecks(t, name, form, fsys, x)
			b.Close()
		}
	}
}

// indexChecks checks the index x of a build of form, as game or bundled
// makes it.
func indexChecks(t *testing.T, name, form string, fsys unitytest.FS, x *unity.Index) {
	gate, err := x.Sprite("LEVEL0", unity.PPtr{PathID: 6})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	in, bundled := "sharedassets0.assets.resS", false
	if form == "bundle" {
		in, bundled = "data.unity3d", true
	}
	if gate.Rect != (unity.Rect{W: 2, H: 2}) || gate.Pixels.In != in || gate.Pixels.Bundled != bundled || gate.Pixels.Size != 4 {
		t.Fatalf("%s: %+v", name, gate)
	}
	r, n, err := fsys.Open(gate.Pixels.In)
	if err != nil {
		t.Fatal(err)
	}
	if pix, err := x.Read(r, n, gate.Pixels, 4); err != nil || string(pix) != "Bob!" {
		t.Fatalf("%s: %q %v", name, pix, err)
	}
	if _, err := x.Read(r, n, gate.Pixels, 3); err == nil {
		t.Fatalf("%s: over the limit read", name)
	}
	font, err := x.Sprite("level0", unity.PPtr{PathID: 5})
	if err != nil || font.Pixels.In != "Resources/unity default resources" || font.Pixels.Bundled {
		t.Fatalf("%s: %+v %v", name, font, err)
	}
	for _, p := range []unity.PPtr{{PathID: 1}, {PathID: 99}, {FileID: 9, PathID: 5}, {}} {
		if _, err := x.Sprite("level0", p); err == nil {
			t.Errorf("%s: %+v: no error", name, p)
		}
	}
	if _, err := x.Sprite("level7", unity.PPtr{PathID: 6}); err == nil {
		t.Errorf("%s: a file not in the build", name)
	}
}

// TestFonts: a build's fonts are found, those of its resources first, and
// the file in each is read from the file of the build it is in; one that
// has none is empty, and one cut short an error.
func TestFonts(t *testing.T) {
	fsys := unitytest.FS(game())
	var res, other unitytest.File
	res.Add(1, unity.ClassFont, unitytest.Font("Alice", []byte("Alice's")))
	res.Add(2, unity.ClassFont, unitytest.Font("system", nil))
	other.Add(1, unity.ClassFont, unitytest.Font("Bob", []byte("Bob's")))
	other.Add(2, unity.ClassFont, unitytest.Font("cut", []byte("Bob's"))[:40])
	fsys["resources.assets"], fsys["level1"] = res.Bytes(), other.Bytes()
	b, err := unity.OpenBuild(fsys)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	for name, x := range map[string]*unity.Index{"index": b.Index(), "lazy": b.Lazy()} {
		var got []string
		for f := range x.Fonts() {
			r, n, err := fsys.Open(f.In())
			if err != nil {
				t.Fatal(err)
			}
			file, err := x.ReadFont(r, n, f, 1<<20)
			if err != nil {
				file = []byte("an error")
			}
			got = append(got, string(file))
		}
		if want := []string{"Alice's", "", "Bob's", "an error"}; !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
		for range x.Fonts() {
			break // stops there
		}
	}
}
