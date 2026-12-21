package story

import (
	"crypto/sha256"
	"encoding/hex"
)

// pictureMarks are built-in marks for speakers whose picture has no
// initials, as a chat with no pictures can't show it: an emoji like the
// picture, by the SHA-256 of the picture's file, as the package holds it.
// GAMES.md lists all game-specific data in the code; keep it in step.
var pictureMarks = map[string]string{
	"4102ac723a07e5bc7d5842389e94c24ae873f01a2819db7797ae0acec110db6d": "🐦", // a bird
	"a4ccd2e67d90fe675e9f23c3ace380fb69b1bd5edc4631116731fe248240ef77": "🤖", // a robot
	"6986d17f456c5108abd1c75896afaa30ce77055326bccfa3b22b1dde55235e23": "👤", // a green silhouette
	"f4187a170a7db701d1842d3e2d4a464aa749956ab952d422c6fd1c1e42637939": "❓", // a blue silhouette
}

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
	return pictureMarks[hex.EncodeToString(sum[:])]
}
