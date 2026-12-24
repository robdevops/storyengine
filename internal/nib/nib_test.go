package nib

import (
	"image"
	"image/color"
	"image/draw"
	"slices"
	"testing"

	"github.com/robdevops/storyengine/internal/font"
	"github.com/robdevops/storyengine/internal/nib/nibtest"
)

// plan is a screen of Alice's: a picture that fits its view, one hidden,
// a button with a picture, a label, and a bar with a half seen colour.
func plan() []byte {
	mode := func(n int) nibtest.Value { return nibtest.Value{Key: "UIContentMode", V: n} }
	return nibtest.Views(nibtest.View{W: 100, H: 200, Field: "view", Kids: []nibtest.View{
		{Class: "UIImageView", X: 20, Y: 20, W: 60, H: 100, Field: "aliceView", Picture: "red", More: []nibtest.Value{mode(modeFit)}},
		{Class: "UIImageView", X: 20, Y: 20, W: 60, H: 100, Field: "bobView", Picture: "red", More: []nibtest.Value{{Key: "UIHidden", V: true}}},
		{X: 20, Y: 120, W: 60, H: 20, Back: [4]float64{0, 0, 1, 1}, More: []nibtest.Value{{Key: "UIAlpha", V: 0.5}},
			Kids: []nibtest.View{{Class: "UIButton", X: 10, Y: 0, W: 10, H: 10, Sends: "close:"}}},
		{Class: "UILabel", X: 20, Y: 150, W: 60, H: 20, Field: "titleView", Text: "Bob's plan of the garden"},
	}})
}

type assets struct{}

func (assets) Picture(name string) (*image.RGBA, float64) {
	if name != "red" {
		return nil, 0
	}
	m := image.NewRGBA(image.Rect(0, 0, 40, 40))
	draw.Draw(m, m.Rect, image.NewUniform(color.RGBA{255, 0, 0, 255}), image.Point{}, draw.Src)
	return m, 2
}

func (assets) Fonts(string) []*font.Font { return []*font.Font{font.System()} }

// TestScreen: a storyboard's screen has a name, a class and its views'
// file; its views are in the fields it keeps them in, and send it their
// messages.
func TestScreen(t *testing.T) {
	n, err := Read(nibtest.Screen("plan", "Plan", "p-view-q"))
	if err != nil {
		t.Fatal(err)
	}
	if c, ok := n.Controller(); !ok || c != (Controller{"plan", "Plan", "p-view-q"}) {
		t.Errorf("%+v %v", c, ok)
	}
	if n.View() != nil {
		t.Error("views of a file with none")
	}
	if n, err = Read(plan()); err != nil {
		t.Fatal(err)
	}
	if _, ok := n.Controller(); ok {
		t.Error("a screen of a file of views")
	}
	outlets, actions := n.Outlets()
	if len(outlets) != 4 || len(actions) != 1 || actions[0].Method != "close:" || n.class(actions[0].View) != "UIButton" {
		t.Errorf("%v %v", outlets, actions)
	}
	if n.Hidden(outlets["aliceView"]) || !n.Hidden(outlets["bobView"]) {
		t.Error("the wrong one hidden")
	}
	if got := n.Pictures(); !slices.Equal(got, []string{"red"}) {
		t.Errorf("pictures %q", got)
	}
	for _, b := range [][]byte{nil, []byte("NIBArchive"), plan()[:300], append([]byte("bplist00"), plan()[8:]...)} {
		if _, err := Read(b); err == nil {
			t.Errorf("%d bytes read", len(b))
		}
	}
}

// TestDraw: the views are drawn where the file has them, cut to where
// there are any: a picture fit to its view, a view with half its colour,
// text cut short in its own.
func TestDraw(t *testing.T) {
	n, err := Read(plan())
	if err != nil {
		t.Fatal(err)
	}
	m := Draw(n.View(), 120, assets{}) // two pixels a point, from (20, 20)
	if m.Rect != image.Rect(0, 0, 120, 300) {
		t.Fatalf("%v", m.Rect)
	}
	black, red := color.RGBA{0, 0, 0, 255}, color.RGBA{255, 0, 0, 255}
	for _, c := range []struct {
		x, y int
		want color.RGBA
	}{{60, 100, red}, {2, 42, red}, {60, 30, black}, {60, 170, black}, {60, 230, color.RGBA{0, 0, 128, 255}}, {60, 250, black}} {
		if got := m.RGBAAt(c.x, c.y); got != c.want {
			t.Errorf("(%d, %d): %v, not %v", c.x, c.y, got, c.want)
		}
	}
	ink := 0
	for y := 260; y < 300; y++ {
		for x := range 120 {
			if m.RGBAAt(x, y).R > 128 {
				ink++
			}
		}
	}
	if ink < 100 {
		t.Errorf("the text: %d pixels", ink)
	}
}

func FuzzRead(f *testing.F) {
	f.Add(plan())
	f.Add(nibtest.Screen("plan", "Plan", "p-view-q"))
	f.Fuzz(func(t *testing.T, b []byte) {
		n, err := Read(b)
		if err != nil {
			return
		}
		n.Controller()
		n.Pictures()
		if v := n.View(); v != nil {
			Draw(v, 40, assets{})
		}
	})
}
