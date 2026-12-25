package main

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/nodechat"
)

// TestMarkedPicture: a picture's name says where its numbers go, and it is
// drawn turned, with a disc at each place, one by the edge moved in, and
// the rest of it as it was.
func TestMarkedPicture(t *testing.T) {
	z := nodechat.Marks{Turn: 1, At: make([][2]float64, 2)}
	z.At[0] = [2]float64{0.5, 0.25}
	for axis := range z.At[1] { // the other in the corner
		z.At[1][axis] = 1
	}
	name := markedName(nodechat.Pic{File: "level0", Index: 2, ID: -7}, z)
	if name != "level0/2/-7@1+500000-250000+1000000-1000000.png" {
		t.Errorf("name %q", name)
	}
	_, marks, _ := strings.Cut(strings.TrimSuffix(name, ".png"), "@")
	if got, err := readMarks(marks); err != nil || got.Turn != 1 || len(got.At) != 2 || got.At[0] != z.At[0] || got.At[1] != z.At[1] {
		t.Errorf("read back %+v, %v", got, err)
	}
	for _, bad := range []string{
		"", "2", "4+7-7", "-3+7-7", // no turn, or no marks
		"0+", "0+7", "0+7-7+",
		"0+7--7", "0+1000001-7", "x+7-7",
		"0" + strings.Repeat("+7-7", maxMarks+1),
	} {
		if _, err := readMarks(bad); err == nil {
			t.Errorf("marks %q are read", bad)
		}
	}

	// 150 wide and 300 high, red at its right.
	red, blue := color.RGBA{255, 0, 0, 255}, color.RGBA{0, 0, 255, 255}
	m := image.NewRGBA(image.Rect(0, 0, 150, 300))
	for y := range 300 {
		for x := range 150 {
			m.SetRGBA(x, y, blue)
			if x >= 100 {
				m.SetRGBA(x, y, red)
			}
		}
	}
	got := drawMarks(m, z)
	if got.Rect != image.Rect(0, 0, 300, 150) {
		t.Fatalf("%v", got.Rect)
	}
	ink := 0
	for y := 30; y < 45; y++ {
		for x := 143; x < 158; x++ {
			if got.RGBAAt(x, y).R < 0x60 {
				ink++
			}
		}
	}
	if ink < 10 || ink > 100 {
		t.Errorf("%d dark pixels in the first number", ink)
	}
	for _, x := range []struct {
		x, y int
		want color.RGBA
	}{
		{150, 10, red}, {10, 49, red}, {10, 51, blue}, {150, 100, blue}, // turned to the left, its right is its top
		{143, 32, markDisc}, {150, 25, red}, // the first disc, and past it
		{299, 149, blue}, {282, 137, markDisc}, // the second, inside the corner
	} {
		if c := got.RGBAAt(x.x, x.y); c != x.want {
			t.Errorf("(%d, %d) is %v, want %v", x.x, x.y, c, x.want)
		}
	}
	if m.RGBAAt(75, 150) != blue {
		t.Error("the picture itself was drawn on")
	}
}
