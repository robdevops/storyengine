package font

import (
	_ "embed"
	"sync"
)

// roboto is Roboto Regular, Android's own system font, by Google, under
// the Apache License 2.0: LICENSE-Roboto.txt beside it.
//
//go:embed Roboto-Regular.ttf
var roboto []byte

var (
	systemOnce sync.Once
	system     *Font
)

// System is Android's own system font, Roboto Regular, for text an app
// shows in no font of its own; nil if it can't be read.
func System() *Font {
	systemOnce.Do(func() { system, _ = Parse(roboto) })
	return system
}
