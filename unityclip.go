package main

import (
	"fmt"
	"io"

	"github.com/robdevops/storyengine/internal/unity"
)

// unityClip is the data of the sound clip ref of the file file of the
// build whose data folder is data, as the build has it, of at most most
// bytes.
func unityClip(data, file string, ref unity.PPtr, most int64) ([]byte, error) {
	x, done, err := lazyUnityIndex(data)
	if err != nil {
		return nil, err
	}
	defer done()
	at, err := x.Clip(file, ref)
	if err != nil {
		return nil, err
	}
	var r io.ReaderAt
	var n int64
	var c io.Closer
	err = fmt.Errorf("%w: %q", unity.ErrMissing, at.In)
	for _, name := range unity.Names(at.In) {
		if r, n, c, err = openUnityFile(data, name); err == nil {
			break
		}
	}
	if err != nil {
		return nil, err
	}
	defer c.Close()
	return x.Read(r, n, at, most)
}
