package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/robdevops/storyengine/internal/font"
	"github.com/robdevops/storyengine/internal/nodechat"
	"github.com/robdevops/storyengine/internal/unity"
)

// The names of the things to look at on a picture, in storyengine's own
// plain style: a small circle at each thing, and its name beside that in a
// small dark label.

const (
	labelUnit  = 1e6 // what a label's place is in, in a picture's name
	maxLabels  = 99
	labelSide  = 26.0 // how many of its letters' size go along the picture's longer side
	labelLeast = 0.55 // the smallest they get, as a part of that, where there is no room
)

var errLabels = errors.New("invalid labels on a Unity picture")

// labelledName is the name of picture p with labels l: its own with "@" and
// its quarter turns, and for each label "+", its place across and down, and
// its text. So a picture still to be posted by a saved play, or posted
// again, has the names it had then.
func labelledName(p nodechat.Pic, l []nodechat.Label) string {
	turn := p.Turn
	p.Turn = 0
	var b strings.Builder
	fmt.Fprintf(&b, "%s@%d", strings.TrimSuffix(nodesPictureName(p), ".png"), turn)
	for _, x := range l {
		fmt.Fprintf(&b, "+%d-%d-%s", int(math.Round(x.X*labelUnit)), int(math.Round(x.Y*labelUnit)),
			base64.RawURLEncoding.EncodeToString([]byte(x.Text)))
	}
	return b.String() + ".png"
}

// readLabels is the quarter turns and the labels that s, the end of a
// picture's name after its "@", says.
func readLabels(s string) (turn int, l []nodechat.Label, err error) {
	turns, rest, some := strings.Cut(s, "+")
	turn, err = strconv.Atoi(turns)
	if err != nil || turn < 0 || turn > 3 || turn == 0 && !some {
		return 0, nil, errLabels
	}
	if !some {
		return turn, nil, nil
	}
	for _, at := range strings.Split(rest, "+") {
		part := strings.SplitN(at, "-", 3)
		if len(part) < 3 || len(l) == maxLabels {
			return 0, nil, errLabels
		}
		across, err1 := strconv.Atoi(part[0])
		down, err2 := strconv.Atoi(part[1])
		text, err3 := base64.RawURLEncoding.DecodeString(part[2])
		if err1 != nil || err2 != nil || err3 != nil || across < 0 || down < 0 || across > labelUnit || down > labelUnit || len(text) == 0 || !utf8.Valid(text) {
			return 0, nil, errLabels
		}
		l = append(l, nodechat.Label{Text: string(text), X: float64(across) / labelUnit, Y: float64(down) / labelUnit})
	}
	return turn, l, nil
}

// labelFonts are what l can be written with, all of it: storyengine's own
// font, and for letters it doesn't have the first font of the build at data,
// whose index is x, that has them; nil if none has.
func labelFonts(data string, x *unity.Index, l []nodechat.Label) []*font.Font {
	own := font.System()
	var more []rune
	for _, a := range l {
		for _, r := range a.Text {
			if !own.Has(r) {
				more = append(more, r)
			}
		}
	}
	if len(more) == 0 {
		return []*font.Font{own}
	}
next:
	for at := range x.Fonts() {
		f := unityFont(data, x, at)
		if f == nil {
			continue
		}
		for _, r := range more {
			if !f.Has(r) {
				continue next
			}
		}
		return []*font.Font{own, f}
	}
	return nil
}

// unityFont reads font at of the build at data; nil if unreadable.
func unityFont(data string, x *unity.Index, at unity.Font) *font.Font {
	for _, name := range unity.Names(at.In()) {
		r, n, closer, err := openUnityFile(data, name)
		if err != nil {
			continue
		}
		b, err := x.ReadFont(r, n, at, int64(maxEntry))
		closer.Close()
		if err != nil {
			return nil
		}
		f, err := font.Parse(b)
		if err != nil {
			return nil
		}
		return f
	}
	return nil
}

// box is a rectangle of a picture, in its pixels.
type box struct{ x0, y0, x1, y1 float64 }

func (a box) meets(b box) bool { return a.x0 < b.x1 && b.x0 < a.x1 && a.y0 < b.y1 && b.y0 < a.y1 }

// drawLabels draws labels l on m, whose corner is (0, 0), with fonts; all of
// them, or none where they lack room.
func drawLabels(m *image.RGBA, l []nodechat.Label, fonts []*font.Font) {
	w, h := float64(m.Rect.Dx()), float64(m.Rect.Dy())
	for part := 1.0; part >= labelLeast; part -= 0.05 {
		px := max(w, h) / labelSide * part
		if places := placeLabels(w, h, px, l, fonts); places != nil {
			for i, x := range l {
				drawSpot(m, spotAt(x, w, h, px), px)
				drawLabel(m, places[i], x.Text, px, fonts)
			}
			return
		}
	}
}

// The sizes of a label and its circle, as parts of its letters' size.
const (
	spotRadius = 0.42
	spotLine   = 0.13 // the width of the circle's line
	spotEdge   = 0.05 // of the dark edge on both its sides
	labelHigh  = 1.5
	labelPad   = 0.45 // left and right of its text
	labelGap   = 0.2  // between it and anything else
)

func labelBold(px float64) float64 { return px / 24 }

// spotAt is the middle of label x's circle on a picture w wide and h high:
// one by the edge is moved in to be seen whole.
func spotAt(x nodechat.Label, w, h, px float64) [2]float64 {
	r := (spotRadius+spotEdge)*px + 1
	in := func(v, side float64) float64 { return min(max(v*side, r), max(side-r, side/2)) }
	return [2]float64{in(x.X, w), in(x.Y, h)}
}

// placeLabels is where each of l goes on a picture w wide and h high, its
// letters px high: below its circle, else above, right or left of it, else
// there but moved along as little as it takes. Each is inside the picture
// and clear of the circles and the other labels; nil if they can't all be.
func placeLabels(w, h, px float64, l []nodechat.Label, fonts []*font.Font) []box {
	gap, r := labelGap*px, (spotRadius+spotEdge)*px
	var circles, out []box
	for _, x := range l {
		c := spotAt(x, w, h, px)
		circles = append(circles, box{c[0] - r, c[1] - r, c[0] + r, c[1] + r})
	}
	photo := box{gap, gap, w - gap, h - gap}
	free := func(b box) bool {
		if b.x0 < photo.x0 || b.y0 < photo.y0 || b.x1 > photo.x1 || b.y1 > photo.y1 {
			return false
		}
		b = box{b.x0 - gap/2, b.y0 - gap/2, b.x1 + gap/2, b.y1 + gap/2}
		for _, o := range circles {
			if b.meets(o) {
				return false
			}
		}
		for _, o := range out {
			if b.meets(o) {
				return false
			}
		}
		return true
	}
next:
	for _, x := range l {
		c := spotAt(x, w, h, px)
		hw, hh := (font.Width(fonts, x.Text, px)+labelBold(px))/2+labelPad*px, labelHigh*px/2
		far := r + gap
		for by, most := 0.0, max(hw, hh); by <= most; by += px / 8 {
			for _, along := range [2]float64{by, -by} {
				for side, at := range [][2]float64{{along, far + hh}, {along, -far - hh}, {far + hw, along}, {-far - hw, along}} {
					if by > []float64{hw, hw, hh, hh}[side] {
						continue // no longer beside its circle
					}
					b := box{c[0] + at[0] - hw, c[1] + at[1] - hh, c[0] + at[0] + hw, c[1] + at[1] + hh}
					if free(b) {
						out = append(out, b)
						continue next
					}
				}
			}
		}
		return nil
	}
	return out
}

// drawSpot draws the circle at c on dst.
func drawSpot(dst *image.RGBA, c [2]float64, px float64) {
	outer, inner := spotRadius*px, (spotRadius-spotLine)*px
	disc(dst, c[0], c[1], outer+spotEdge*px, inner-spotEdge*px, markInk)
	disc(dst, c[0], c[1], outer, inner, markDisc)
}

// drawLabel draws the label of text in b on dst.
func drawLabel(dst *image.RGBA, b box, text string, px float64, fonts []*font.Font) {
	roundBox(dst, b, 0.35*px, markInk)
	// The font's capitals are 0.71 of its size high. Drawn twice, a little
	// apart, they are bold.
	left, base := b.x0+labelPad*px, (b.y0+b.y1)/2+0.71*px/2
	font.Draw(dst, fonts, text, left, base, px, markDisc, dst.Rect)
	font.Draw(dst, fonts, text, left+labelBold(px), base, px, markDisc, dst.Rect)
}

// roundBox fills b on dst with the opaque colour c, its corners round by
// radius r and its edges smoothed.
func roundBox(dst *image.RGBA, b box, r float64, c color.RGBA) {
	in := image.Rect(int(b.x0-1), int(b.y0-1), int(b.x1+2), int(b.y1+2)).Intersect(dst.Rect)
	for y := in.Min.Y; y < in.Max.Y; y++ {
		for x := in.Min.X; x < in.Max.X; x++ {
			fx, fy := float64(x)+0.5, float64(y)+0.5
			dx := max(b.x0+r-fx, fx-b.x1+r, 0)
			dy := max(b.y0+r-fy, fy-b.y1+r, 0)
			a := min(max(r+0.5-math.Hypot(dx, dy), 0), 1)
			o := dst.PixOffset(x, y)
			for i, v := range [4]uint8{c.R, c.G, c.B, 255} {
				dst.Pix[o+i] = uint8(math.Round(float64(v)*a + float64(dst.Pix[o+i])*(1-a)))
			}
		}
	}
}
