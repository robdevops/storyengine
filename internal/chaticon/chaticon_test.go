package chaticon_test

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"slices"
	"testing"

	"github.com/robdevops/storyengine/internal/chaticon"
	"github.com/robdevops/storyengine/internal/chaticon/chaticontest"
	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/ngui"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/unitytest"
)

type sprite = chaticontest.Sprite

const texW, texH = chaticontest.TexW, chaticontest.TexH

func domain(t *testing.T, c chaticontest.Code) *clr.Domain {
	var d clr.Domain
	for _, b := range [][]byte{chaticontest.CorlibAsm(), chaticontest.CoreAsm(), c.Assembly()} {
		a, err := clr.Read(b)
		if err != nil {
			t.Fatal(err)
		}
		if err := d.Add(a); err != nil {
			t.Fatal(err)
		}
	}
	return &d
}

var standard = chaticontest.Code{Lists: [][]int32{{2, 1, 3}, {7, 2}, {3, 9}}, Data: []int32{2, 1, 3}}

func TestScan(t *testing.T) {
	l, err := chaticon.Scan(domain(t, standard))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.EqualFunc(l.Chapters, standard.Lists, slices.Equal) {
		t.Errorf("chapters %v, want %v", l.Chapters, standard.Lists)
	}
	want := map[int32]string{1: "alice_cat", 2: "bob_dog", 3: "alice_fish", 7: "bob_owl", 9: ""}
	if len(l.Names) != len(want) {
		t.Errorf("names %v, want %v", l.Names, want)
	}
	for id, n := range want {
		if l.Names[id] != n {
			t.Errorf("icon %d named %q, want %q", id, l.Names[id], n)
		}
	}
}

func TestScanByteEnum(t *testing.T) {
	c := chaticontest.Code{Lists: [][]int32{{200, 1}, {200, 3}}, Data: []int32{200, 1}, ByteEnum: true, Beq: 200}
	l, err := chaticon.Scan(domain(t, c))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.EqualFunc(l.Chapters, c.Lists, slices.Equal) {
		t.Errorf("chapters %v, want %v", l.Chapters, c.Lists)
	}
	if l.Names[200] != "bob_owl" {
		t.Errorf("icon 200 named %q, want bob_owl", l.Names[200])
	}
}

func TestScanStelemOnly(t *testing.T) {
	c := chaticontest.Code{Lists: [][]int32{{1}, {2, 3}}}
	l, err := chaticon.Scan(domain(t, c))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.EqualFunc(l.Chapters, c.Lists, slices.Equal) {
		t.Errorf("chapters %v, want %v", l.Chapters, c.Lists)
	}
}

func TestScanNone(t *testing.T) {
	var d clr.Domain
	for _, b := range [][]byte{chaticontest.CorlibAsm(), chaticontest.CoreAsm()} {
		a, _ := clr.Read(b)
		d.Add(a)
	}
	if _, err := chaticon.Scan(&d); !errors.Is(err, chaticon.ErrNone) {
		t.Errorf("Scan of code with no lists: %v, want ErrNone", err)
	}
}

func build(t *testing.T, sprites []sprite) *unity.Build {
	f := unitytest.File{Version: 17, Unity: "2017.4.40f1"}
	chaticontest.AddAtlas(&f, 1, standard, sprites)
	b, err := unity.OpenBuild(unitytest.FS{"globalgamemanagers": f.Bytes()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { b.Close() })
	return b
}

func decode(t *testing.T, p []byte) *image.NRGBA {
	m, err := png.Decode(bytes.NewReader(p))
	if err != nil {
		t.Fatal(err)
	}
	n, ok := m.(*image.NRGBA)
	if !ok {
		t.Fatalf("a %T, want NRGBA", m)
	}
	return n
}

func TestRead(t *testing.T) {
	b := build(t, []sprite{
		{Name: "alice_cat", X: 0, Y: 0, W: 2, H: 2},
		{Name: "bob_dog", X: 2, Y: 1, W: 3, H: 2, PadL: 1, PadT: 1},
		{Name: "alice_fish", X: 6, Y: 2, W: 2, H: 2},
		{Name: "bob_owl", X: 4, Y: 0, W: 1, H: 1, PadR: 2},
	})
	s, err := chaticon.Read(b, domain(t, standard))
	if err != nil {
		t.Fatal(err)
	}
	if s.Chapters() != 3 || s.Missing != 1 {
		t.Fatalf("%d chapters and %d missing, want 3 and 1", s.Chapters(), s.Missing)
	}
	var got [][]int32
	for n := 1; n <= s.Chapters(); n++ {
		var ids []int32
		for _, ic := range s.Chapter(n) {
			ids = append(ids, ic.ID)
		}
		got = append(got, ids)
	}
	if want := [][]int32{{2, 1, 3}, {7, 2}, {3}}; !slices.EqualFunc(got, want, slices.Equal) {
		t.Errorf("chapters %v, want %v", got, want)
	}
	if s.Chapter(0) != nil || s.Chapter(4) != nil {
		t.Error("a chapter out of range has icons")
	}
	dog, ok := s.Icon(2)
	if !ok {
		t.Fatal("no icon 2")
	}
	m := decode(t, dog.PNG)
	if dog.Width != 4 || dog.Height != 3 || m.Rect.Dx() != 4 || m.Rect.Dy() != 3 {
		t.Fatalf("icon 2 is %dx%d (%v), want 4x3", dog.Width, dog.Height, m.Rect)
	}
	for y := range 3 {
		for x := range 4 {
			c := m.NRGBAAt(x, y)
			if x == 0 || y == 0 {
				if c.A != 0 {
					t.Errorf("padding at %d,%d is %v", x, y, c)
				}
				continue
			}
			if want := (image.Point{2 + x - 1, 1 + y - 1}); int(c.R) != want.X || int(c.G) != want.Y || c.A != 255 {
				t.Errorf("pixel %d,%d is %v, want the texture's %v", x, y, c, want)
			}
		}
	}
	owl, _ := s.Icon(7)
	if owl.Width != 3 || owl.Height != 1 {
		t.Errorf("icon 7 is %dx%d, want 3x1", owl.Width, owl.Height)
	}
	if c := decode(t, owl.PNG).NRGBAAt(0, 0); c.R != 4 || c.G != 0 {
		t.Errorf("icon 7's pixel is %v, want the texture's 4,0", c)
	}
	if _, ok := s.Icon(9); ok {
		t.Error("an icon with no sprite has a picture")
	}
}

func TestReadOutsideTexture(t *testing.T) {
	for _, bad := range []sprite{
		{Name: "bob_dog", X: 2, Y: 1, W: 50000, H: 50000},
		{Name: "bob_dog", X: 2, Y: 1, W: 3, H: 2, PadL: 1 << 30},
		{Name: "bob_dog", X: 7, Y: 3, W: 2, H: 1},
	} {
		b := build(t, []sprite{{Name: "alice_cat", X: 0, Y: 0, W: 2, H: 2}, bad})
		if _, err := chaticon.Read(b, domain(t, standard)); !errors.Is(err, ngui.ErrAtlas) {
			t.Errorf("%+v: %v, want ErrAtlas", bad, err)
		}
	}
}

func TestReadNoAtlas(t *testing.T) {
	f := unitytest.File{Version: 17, Unity: "2017.4.40f1"}
	b, err := unity.OpenBuild(unitytest.FS{"globalgamemanagers": f.Bytes()})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if _, err := chaticon.Read(b, domain(t, standard)); err == nil {
		t.Error("icons read from a build with no atlas")
	}
}
