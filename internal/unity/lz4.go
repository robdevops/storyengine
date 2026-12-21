package unity

import "github.com/robdevops/storyengine/internal/lz4"

// decodeLZ4Block decodes src, one block in the LZ4 block format (which
// LZ4HC writes too), into dst, which it must fill exactly.
func decodeLZ4Block(dst, src []byte) error {
	if lz4.DecodeInto(dst, src) != nil {
		return ErrFormat
	}
	return nil
}
