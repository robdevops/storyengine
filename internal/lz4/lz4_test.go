package lz4

import (
	"bytes"
	"errors"
	"testing"

	"github.com/robdevops/storyengine/internal/unity/unitytest"
)

// literals is src as one block of literals only.
func literals(src []byte) []byte {
	n := len(src)
	tok := byte(min(n, 15)) << 4
	out := []byte{tok}
	if n >= 15 {
		for n -= 15; n >= 255; n -= 255 {
			out = append(out, 255)
		}
		out = append(out, byte(n))
	}
	return append(out, src...)
}

// TestDecodeBlock: literals alone, a match that overlaps what it
// copies, long lengths, and blocks that are damaged or don't fill their
// output.
func TestDecodeBlock(t *testing.T) {
	long := append(bytes.Repeat([]byte("ab"), 20), bytes.Repeat([]byte{7}, 600)...)
	long = append(long, "Alice and Bob"...)
	for _, src := range [][]byte{nil, []byte("Alice"), []byte("Bob waits by the gate"), long, bytes.Repeat([]byte{0}, 100000)} {
		for _, enc := range [][]byte{unitytest.LZ4(src), literals(src)} {
			got, err := DecodeBlock(enc, len(src))
			if err != nil || !bytes.Equal(got, src) {
				t.Fatalf("%d bytes: %v", len(src), err)
			}
		}
	}
	if len(unitytest.LZ4(long)) > 80 {
		t.Fatal("the run was not compressed")
	}
	// A hand-made block: two literals, then a match of 6 at offset 2,
	// then one literal.
	ok := []byte("\x22ab\x02\x00\x10!")
	if got, err := DecodeBlock(ok, 9); err != nil || string(got) != "abababab!" {
		t.Fatalf("%q %v", got, err)
	}
	got := make([]byte, 9)
	if err := DecodeInto(got, ok); err != nil || string(got) != "abababab!" {
		t.Fatalf("into: %q %v", got, err)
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
		"negative size":    {ok, -1},
	} {
		if _, err := DecodeBlock(c.src, c.n); !errors.Is(err, ErrFormat) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// TestDecodePrefix: the first bytes of a block, cut within literals or
// within a match, and a block too short or damaged before them.
func TestDecodePrefix(t *testing.T) {
	ok := []byte("\x22ab\x02\x00\x10!")
	for n := 0; n <= 9; n++ {
		got, err := DecodePrefix(ok, n)
		if err != nil || string(got) != "abababab!"[:n] {
			t.Errorf("%d: %q %v", n, got, err)
		}
	}
	long := bytes.Repeat([]byte("Alice and Bob "), 50)
	got, err := DecodePrefix(unitytest.LZ4(long), 100)
	if err != nil || !bytes.Equal(got, long[:100]) {
		t.Fatalf("long: %v", err)
	}
	for name, c := range map[string]struct {
		src []byte
		n   int
	}{
		"block too short": {ok, 10},
		"offset 0":        {[]byte("\x22ab\x00\x00\x10!"), 4},
		"literals cut":    {[]byte("\x50ab"), 2},
		"negative":        {ok, -1},
	} {
		if _, err := DecodePrefix(c.src, c.n); !errors.Is(err, ErrFormat) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
