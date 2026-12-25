package main

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"strconv"
	"strings"

	"github.com/robdevops/storyengine/internal/font"
	"github.com/robdevops/storyengine/internal/nodechat"
	"github.com/robdevops/storyengine/internal/resample"
)

// The numbers on a picture with things to look at, in storyengine's own
// plain style: a white disc with a dark edge, and the number in it.

var (
	markDisc = color.RGBA{0xff, 0xff, 0xff, 0xff}
	markInk  = color.RGBA{0x20, 0x20, 0x20, 0xff}
)

const (
	markSide = 15.0 // how many of a number's discs go along the picture's longer side
	markUnit = 1e6  // what a mark's place is in, in a picture's name
	maxMarks = 99
)

var errMarks = errors.New("invalid marks on a Unity picture")

// markedName is the name of picture p with the marks z: its own, then "@",
// the quarter turns, and "+" and a place, across and down, for each.
func markedName(p nodechat.Pic, z nodechat.Marks) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s/%d/%d@%d", p.File, p.Index, p.ID, z.Turn)
	for _, at := range z.At {
		fmt.Fprintf(&b, "+%d-%d", int(math.Round(at[0]*markUnit)), int(math.Round(at[1]*markUnit)))
	}
	return b.String() + ".png"
}

// readMarks is the marks that s, the end of a picture's name after its
// "@", says.
func readMarks(s string) (z nodechat.Marks, err error) {
	turn, rest, some := strings.Cut(s, "+")
	if z.Turn, err = strconv.Atoi(turn); err != nil || z.Turn < 0 || z.Turn > 3 || !some {
		return z, errMarks
	}
	for _, at := range strings.Split(rest, "+") {
		x, y, _ := strings.Cut(at, "-")
		a, err1 := strconv.ParseUint(x, 10, 32)
		b, err2 := strconv.ParseUint(y, 10, 32)
		if err1 != nil || err2 != nil || a > markUnit || b > markUnit || len(z.At) == maxMarks {
			return z, errMarks
		}
		z.At = append(z.At, [2]float64{float64(a) / markUnit, float64(b) / markUnit})
	}
	return z, nil
}

// drawMarks is m turned as z says, with its numbers on it. A disc by the
// edge is moved in to be seen whole.
func drawMarks(m image.Image, z nodechat.Marks) *image.RGBA {
	dst := turnLeft(resample.RGBA(m), z.Turn)
	w, h := float64(dst.Rect.Dx()), float64(dst.Rect.Dy())
	r := max(w, h) / markSide / 2
	in := func(v, side float64) float64 { return min(max(v*side, r+1), max(side-r-1, side/2)) }
	fonts := []*font.Font{font.System()}
	for i, at := range z.At {
		x, y := in(at[0], w), in(at[1], h)
		disc(dst, x, y, r, 0, markInk)
		disc(dst, x, y, r*0.88, 0, markDisc)
		num, px := strconv.Itoa(i+1), r*1.5
		if len(num) > 1 {
			px = r * 1.2
		}
		// The font's digits are 0.71 of its size high. Drawn twice, a
		// little apart, they are bold.
		bold := px / 24
		left, base := x-(font.Width(fonts, num, px)+bold)/2, y+0.71*px/2
		font.Draw(dst, fonts, num, left, base, px, markInk, dst.Rect)
		font.Draw(dst, fonts, num, left+bold, base, px, markInk, dst.Rect)
	}
	return dst
}

// turnLeft is a copy of m turned n quarter turns to the left, from (0, 0).
func turnLeft(m *image.RGBA, n int) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, m.Rect.Dx(), m.Rect.Dy()))
	draw.Draw(out, out.Rect, m, m.Rect.Min, draw.Src)
	for range n {
		m, out = out, image.NewRGBA(image.Rect(0, 0, out.Rect.Dy(), out.Rect.Dx()))
		for y := range out.Rect.Dy() {
			for x := range out.Rect.Dx() {
				out.SetRGBA(x, y, m.RGBAAt(m.Rect.Dx()-1-y, x))
			}
		}
	}
	return out
}
