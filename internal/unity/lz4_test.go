package unity

import (
	"bytes"
	"errors"
	"testing"

	"github.com/robdevops/storyengine/internal/unity/unitytest"
)

// TestLZ4: literals alone, a match that overlaps what it copies, long
// lengths, and blocks that are damaged or don't fill their output.
func TestLZ4(t *testing.T) {
	long := append(bytes.Repeat([]byte("ab"), 20), bytes.Repeat([]byte{7}, 600)...)
	long = append(long, "Alice and Bob"...)
	for _, src := range [][]byte{nil, []byte("Alice"), []byte("Bob waits by the gate"), long, bytes.Repeat([]byte{0}, 100000)} {
		enc := unitytest.LZ4(src)
		got := make([]byte, len(src))
		if err := decodeLZ4Block(got, enc); err != nil || !bytes.Equal(got, src) {
			t.Fatalf("%d bytes: %v", len(src), err)
		}
	}
	if len(unitytest.LZ4(long)) > 80 {
		t.Fatal("the run was not compressed")
	}
	// A hand-made block: two literals, then a match of 6 at offset 2,
	// then one literal.
	ok := []byte("\x22ab\x02\x00\x10!")
	got := make([]byte, 9)
	if err := decodeLZ4Block(got, ok); err != nil || string(got) != "abababab!" {
		t.Fatalf("%q %v", got, err)
	}
	for name, c := range map[string]struct {
		src []byte
		n   int
	}{
		"offset 0":         {[]byte("\x22ab\x00\x00\x10!"), 9},
		"offset too far":   {[]byte("\x22ab\x03\x00\x10!"), 9},
		"output too short": {ok, 8},
		"output too long":  {ok, 10},
		"literals cut":     {[]byte("\x50ab"), 5},
		"offset cut":       {[]byte("\x22ab\x02"), 9},
		"length cut":       {[]byte{0xf0, 255}, 300},
	} {
		if err := decodeLZ4Block(make([]byte, c.n), c.src); !errors.Is(err, ErrFormat) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
