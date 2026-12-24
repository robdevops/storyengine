package assetcar

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/robdevops/storyengine/internal/deepmap"
)

// unDeepmap unpacks rows of deepmap compression, in either form.
func unDeepmap(d []byte, rows, width, size int) ([]byte, error) {
	pix, n, err := deepmap.Decode(d, width, rows, func(b []byte, limit int) ([]byte, error) {
		if bytes.HasPrefix(b, []byte("bvx")) {
			return unLZFSE(b, limit)
		}
		return unLZVN(nil, b, limit)
	})
	switch {
	case errors.Is(err, deepmap.ErrFormat):
		return nil, fmt.Errorf("%w: %v", ErrFormat, err)
	case err != nil:
		return nil, fmt.Errorf("%w: %v", ErrDamaged, err)
	}
	if n != size {
		return nil, ErrFormat
	}
	return pix, nil
}
