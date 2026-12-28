package story

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	"image/draw"
	"image/png"
)

// pictureMarks are built-in marks for speakers whose picture has no
// initials, as a chat with no pictures can't show it: an emoji like the
// picture, by the SHA-256 of the picture's file, as the package holds it,
// or, of one read out of an iPhone app's asset catalog, which holds no
// file of it, of its pixels (pixelSum).
// GAMES-CAVEATS.md lists all game-specific data in the code; keep it in step.
var pictureMarks = map[string]string{
	"4102ac723a07e5bc7d5842389e94c24ae873f01a2819db7797ae0acec110db6d": "🐦", // a bird
	"a4ccd2e67d90fe675e9f23c3ace380fb69b1bd5edc4631116731fe248240ef77": "🤖", // a robot
	"6986d17f456c5108abd1c75896afaa30ce77055326bccfa3b22b1dde55235e23": "👤", // a green silhouette
	"f4187a170a7db701d1842d3e2d4a464aa749956ab952d422c6fd1c1e42637939": "❓", // a blue silhouette

	// The same pictures' pixels in the iPhone app's catalog.
	"d557e2340ba14394a7158fe6d075e2114eccc0d7a2af392bae6631739b2858a2": "🐦",
	"07605a49136d6e2a309a55ee84f0618fa33a455d3ffefbacb095f740cf692955": serviceMark,
	"53b8cd5348450deb8a3f58451c187efc0deca23de116c0bca890b5a6eb2a0b32": "👤",
	"c7ecc39e24de0a5f163e9f4ff9d0721e52b18132572de082cfdd1a955606b00b": "❓",
}

// serviceMark is the built-in mark of the one speaker who is an app's own
// service, as its notifications' title says in an Android app; an iPhone
// app's code says nothing of it.
const serviceMark = "🤖"

// pictureMark is the built-in mark for picture file, read with open; ""
// if it has none.
func pictureMark(file string, open func(string) ([]byte, error)) string {
	if file == "" || open == nil {
		return ""
	}
	b, err := open(file)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(b)
	if m := pictureMarks[hex.EncodeToString(sum[:])]; m != "" {
		return m
	}
	return pictureMarks[pixelSum(b)]
}

// maxMarkPixels limits the size of a picture pixelSum reads.
const maxMarkPixels = 1 << 20

// pixelSum is the SHA-256 of the size and pixels of the PNG picture b,
// the same however they are packed; "" if it is none, or a large one.
func pixelSum(b []byte) string {
	c, err := png.DecodeConfig(bytes.NewReader(b))
	if err != nil || c.Width > maxMarkPixels || c.Height > maxMarkPixels || c.Width*c.Height > maxMarkPixels {
		return ""
	}
	m, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return ""
	}
	p := image.NewRGBA(image.Rect(0, 0, c.Width, c.Height))
	draw.Draw(p, p.Rect, m, m.Bounds().Min, draw.Src)
	h := sha256.New()
	fmt.Fprintf(h, "%dx%d ", c.Width, c.Height)
	h.Write(p.Pix)
	return hex.EncodeToString(h.Sum(nil))
}
