package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/crunch"
	"github.com/robdevops/storyengine/internal/font"
	"github.com/robdevops/storyengine/internal/font/fonttest"
	"github.com/robdevops/storyengine/internal/fungus/fungustest"
	"github.com/robdevops/storyengine/internal/nodechat"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/unitytest"
)

// TestLabelledName: a picture's name says its turn and each label, and is
// read back so; one that says them wrongly isn't read.
func TestLabelledName(t *testing.T) {
	want := []nodechat.Label{{Text: "Alice's + 1-2/@", X: 0.25, Y: 1}, {Text: "Боб", X: 0, Y: 0.123456}}
	for turn := range 4 {
		name := labelledName(nodechat.Pic{File: "level0", ID: 7, Turn: turn}, want)
		plain := strings.TrimSuffix(nodesPictureName(nodechat.Pic{File: "level0", ID: 7}), ".png")
		rest, ok := strings.CutPrefix(strings.TrimSuffix(name, ".png"), plain+"@")
		if !ok || strings.Contains(rest, "/") {
			t.Fatalf("name %q", name)
		}
		if n, got, err := readLabels(rest); err != nil || n != turn || !slices.Equal(got, want) {
			t.Errorf("%q: %d %v %v", rest, n, got, err)
		}
	}
	bob := base64.RawURLEncoding.EncodeToString([]byte("Bob"))
	for _, bad := range []string{"", "0", "4", "x", "-1", "0+", "0+1-2", "0+1-2-", "0+x-2-" + bob, "0+1-x-" + bob, "0+1-2-" + bob + "=",
		"0+1000001-2-" + bob, "0+1-1000001-" + bob, "4+1-2-" + bob, "0+1-2-_w", "0" + strings.Repeat("+1-2-"+bob, maxLabels+1)} {
		if _, _, err := readLabels(bad); err == nil {
			t.Errorf("%.40q: no error", bad)
		}
	}
}

// TestPlaceLabels: a label is below its circle if there is room, else
// above, right or left of it, else moved along; always whole, on the
// picture and clear of every circle and other label. Where there is no
// room for them all, none is placed.
func TestPlaceLabels(t *testing.T) {
	fonts := []*font.Font{font.System()}
	const w, h, px = 1000, 800, 40
	at := func(x, y float64) nodechat.Label { return nodechat.Label{Text: "Alice", X: x, Y: y} }
	for what, x := range map[string]struct {
		l     []nodechat.Label
		sides string
	}{
		"alone":            {[]nodechat.Label{at(0.5, 0.5)}, "below"},
		"at the bottom":    {[]nodechat.Label{at(0.5, 1)}, "above"},
		"one below":        {[]nodechat.Label{at(0.5, 0.5), at(0.5, 0.57)}, "above below"},
		"at the left":      {[]nodechat.Label{at(0, 0.5)}, "right"},
		"at the right":     {[]nodechat.Label{at(1, 0.5)}, "left"},
		"near the left":    {[]nodechat.Label{at(0.05, 0.5), at(0.12, 0.5)}, "below above"},
		"all four corners": {[]nodechat.Label{at(0, 0), at(1, 0), at(0, 0.99), at(1, 0.99)}, "right left right left"},
		"a row of circles": {[]nodechat.Label{at(0.4, 0.5), at(0.45, 0.5), at(0.5, 0.5), at(0.55, 0.5)}, ""},
	} {
		places := placeLabels(w, h, px, x.l, fonts)
		if len(places) != len(x.l) {
			if x.sides != "" {
				t.Errorf("%s: %d places", what, len(places))
			}
			continue
		}
		var sides []string
		for i, b := range places {
			if b.x0 < 0 || b.y0 < 0 || b.x1 > w || b.y1 > h || b.x1-b.x0 < font.Width(fonts, "Alice", px) {
				t.Errorf("%s: label %d is at %v", what, i, b)
			}
			for k, y := range x.l {
				c, r := spotAt(y, w, h, px), (spotRadius+spotEdge)*px
				if c[0] < r || c[1] < r || c[0] > w-r || c[1] > h-r {
					t.Errorf("%s: circle %d is at %v", what, k, c)
				}
				if b.meets(box{c[0] - r, c[1] - r, c[0] + r, c[1] + r}) || k != i && b.meets(places[k]) {
					t.Errorf("%s: label %d is over another", what, i)
				}
			}
			c := spotAt(x.l[i], w, h, px)
			switch {
			case b.y0 > c[1]:
				sides = append(sides, "below")
			case b.y1 < c[1]:
				sides = append(sides, "above")
			case b.x0 > c[0]:
				sides = append(sides, "right")
			default:
				sides = append(sides, "left")
			}
		}
		if got := strings.Join(sides, " "); x.sides != "" && got != x.sides {
			t.Errorf("%s: %s, want %s", what, got, x.sides)
		}
	}
	var crowd []nodechat.Label
	for i := range 60 {
		crowd = append(crowd, at(float64(i%10)/10, float64(i/10)/6))
	}
	if placeLabels(w, h, px, crowd, fonts) != nil {
		t.Error("too many labels were placed")
	}
}

// labelsBlank is a clear picture of w by h.
func labelsBlank(w, h int) *image.RGBA {
	return image.NewRGBA(image.Rect(0, 0, w, h))
}

// TestDrawLabels: labels are drawn at their places, smaller where they
// would not fit, and not at all where they don't even then.
func TestDrawLabels(t *testing.T) {
	fonts := []*font.Font{font.System()}
	m := labelsBlank(520, 400)
	drawLabels(m, []nodechat.Label{{Text: "Bob", X: 0.5, Y: 0.5}}, fonts)
	px := 20.0
	b := placeLabels(520, 400, px, []nodechat.Label{{Text: "Bob", X: 0.5, Y: 0.5}}, fonts)[0]
	light := func(in box) (n int) {
		for y := int(in.y0); y < int(in.y1); y++ {
			for x := int(in.x0); x < int(in.x1); x++ {
				if m.RGBAAt(x, y) == markDisc {
					n++
				}
			}
		}
		return n
	}
	if r := spotRadius * px; light(box{260 - r, 200 - r, 260 + r, 200 + r}) == 0 || m.RGBAAt(260, 200) != (color.RGBA{}) {
		t.Error("no circle, open in the middle")
	}
	if light(b) == 0 || m.RGBAAt(int(b.x0)+2, int(b.y0+b.y1)/2) != markInk {
		t.Error("no label")
	}

	for text, drawn := range map[string]bool{strings.Repeat("A", 50): true, strings.Repeat("A", 100): false} {
		m := labelsBlank(520, 400)
		l := []nodechat.Label{{Text: text, X: 0.5, Y: 0.5}}
		if placeLabels(520, 400, px, l, fonts) != nil {
			t.Fatalf("%d letters fit at once", len(text))
		}
		drawLabels(m, l, fonts)
		if got := !bytes.Equal(m.Pix, labelsBlank(520, 400).Pix); got != drawn {
			t.Errorf("%d letters: drawn %v", len(text), got)
		}
	}
}

// TestUnityPictureLabels: a picture has the labels its name says, written
// with a font of the build where storyengine's own hasn't the letters; one
// no font can write leaves the picture as it is.
func TestUnityPictureLabels(t *testing.T) {
	const w, h = 260, 200
	s := &fungustest.Scene{Path: "Assets/Pictures.unity"}
	tex := s.Raw(unity.ClassTexture2D, unitytest.Texture{Name: "a", Width: w, Height: h, Format: crunch.RGBA32,
		Data: bytes.Repeat([]byte{0, 0, 255, 255}, w*h)}.Bytes())
	r := [4]float32{0, 0, w, h}
	id := s.Raw(unity.ClassSprite, unitytest.Sprite{Name: "s", Rect: r, TextureRect: r, Texture: fungustest.Ref(tex)}.Bytes())
	files := map[string][]byte{}
	for name, b := range fungustest.Build(s) {
		files[name] = b
	}
	var res unitytest.File
	res.Add(1, unity.ClassFont, unitytest.Font("system", nil))
	res.Add(2, unity.ClassFont, unitytest.Font("han", fonttest.Square(0x5b57)))
	res.Add(3, unity.ClassFont, unitytest.Font("hangul", fonttest.Square(0xbc25)))
	files["resources.assets"] = res.Bytes()
	dir := t.TempDir()
	writeTree(t, dir, files)
	for text, drawn := range map[string]bool{"Bob": true, "Bob 밥": true, "字": true, "밥字": false, "Bob 餅": false} {
		for turn := range 2 {
			name := labelledName(nodechat.Pic{File: "level0", ID: id, Turn: turn}, []nodechat.Label{{Text: text, X: 0.5, Y: 0.5}})
			b, err := unityPicture(dir, name)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			m, _ := pictureOfBytes(t, b)
			size := image.Pt(w, h)
			if turn == 1 {
				size = image.Pt(h, w)
			}
			if m.Bounds().Size() != size {
				t.Errorf("%q: %v", text, m.Bounds())
			}
			if got := !solid(m, size.X, size.Y, color.NRGBA{B: 255, A: 255}); got != drawn {
				t.Errorf("%q, turned %d: drawn %v", text, turn, got)
			}
		}
	}
	if _, err := unityPicture(dir, fmt.Sprintf("level0/0/%d@0.png", id)); err == nil {
		t.Error("no turn and no labels: no error")
	}
}
