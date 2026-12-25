package main

import (
	"errors"
	"fmt"
	"image"
	"image/draw"
	"math"
	"strconv"
	"strings"

	"github.com/robdevops/storyengine/internal/nodechat"
	"github.com/robdevops/storyengine/internal/resample"
)

// The numbers on a picture with things to look at, each in a disc as a
// map's letters are (drawMark).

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

// drawMarks is m turned as z says, with its numbers on it.
func drawMarks(m image.Image, z nodechat.Marks) *image.RGBA {
	dst := turnLeft(resample.RGBA(m), z.Turn)
	w, h := float64(dst.Rect.Dx()), float64(dst.Rect.Dy())
	r := max(w, h) / markSide / 2
	for i, at := range z.At {
		drawMark(dst, at[0]*w, at[1]*h, r, strconv.Itoa(i+1))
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
