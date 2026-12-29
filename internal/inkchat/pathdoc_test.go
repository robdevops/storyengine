package inkchat

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// TestPathLayoutAsDocumented checks the state layout docs/bots/internals.md
// gives ("States are paths"): a version byte that also says whether the
// play stopped, the build's 8 bytes, the kept start values as JSON if
// any, the lines on from the last choice (0 when stopped), then about 3
// bytes a choice.
func TestPathLayoutAsDocumented(t *testing.T) {
	kept := encodeKept(map[string]any{"mood": float64(2), "name": "Bob"})
	var digest [digestLen]byte
	copy(digest[:], "8bytes!!")
	log := []taken{{i: 0, h: 0x0102}, {i: 2, h: 0x0304}}

	p := playPath{digest: digest, kept: kept, stop: true, log: log}
	b := p.encode()
	if b[0] != pathKept|pathStop {
		t.Fatalf("version byte %#x, want kept and stop", b[0])
	}
	if !bytes.Equal(b[1:1+digestLen], digest[:]) {
		t.Fatalf("digest bytes %q", b[1:1+digestLen])
	}
	rest := b[1+digestLen:]
	l, n := binary.Uvarint(rest)
	if n <= 0 || int(l) != len(kept) || !bytes.Equal(rest[n:n+int(l)], kept) {
		t.Fatalf("kept values not after the digest: %q", rest)
	}
	rest = rest[n+int(l):]
	if rest[0] != 0 {
		t.Fatalf("lines on from the last choice %d, want 0 at a stop", rest[0])
	}
	if want := []byte{0, 0x01, 0x02, 2, 0x03, 0x04}; !bytes.Equal(rest[1:], want) {
		t.Fatalf("choices %x, want %x", rest[1:], want)
	}
	back, err := decodePath(b)
	if err != nil || !back.stop || !bytes.Equal(back.kept, kept) || len(back.log) != 2 {
		t.Fatalf("decode: %+v %v", back, err)
	}

	// With no kept values: a plain version byte, and 3 bytes a choice.
	plain := playPath{digest: digest, n: 4, log: log}.encode()
	if plain[0] != pathPlain {
		t.Fatalf("plain version byte %#x", plain[0])
	}
	if want := 1 + digestLen + 1 + 3*len(log); len(plain) != want {
		t.Fatalf("plain path %d bytes, want %d", len(plain), want)
	}
}
