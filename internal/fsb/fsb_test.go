package fsb_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/robdevops/storyengine/internal/fsb"
	"github.com/robdevops/storyengine/internal/fsb/fsbtest"
)

// page is a page of an Ogg file.
type page struct {
	kind    byte
	granule uint64
}

// sum is Ogg's checksum, a bit at a time.
func sum(b []byte) uint32 {
	var c uint32
	for _, x := range b {
		c ^= uint32(x) << 24
		for range 8 {
			top := c >> 31
			c <<= 1
			if top == 1 {
				c ^= 0x04c11db7
			}
		}
	}
	return c
}

// packetsOf is the packets and pages of the Ogg file b, each page's
// number and checksum checked.
func packetsOf(t *testing.T, b []byte) (packets [][]byte, pages []page) {
	t.Helper()
	var part []byte
	open := false
	for len(b) > 0 {
		if len(b) < 27 || string(b[:5]) != "OggS\x00" {
			t.Fatalf("page %d doesn't start as one", len(pages))
		}
		n := 27 + int(b[26])
		at := n
		for _, l := range b[27:n] {
			at += int(l)
		}
		p := bytes.Clone(b[:at])
		clear(p[22:26])
		if got := binary.LittleEndian.Uint32(b[22:]); got != sum(p) {
			t.Fatalf("page %d: checksum %08x", len(pages), got)
		}
		if got := binary.LittleEndian.Uint32(b[18:]); got != uint32(len(pages)) {
			t.Fatalf("page %d is numbered %d", len(pages), got)
		}
		if goesOn := b[5]&1 != 0; goesOn != open {
			t.Fatalf("page %d: goes on: %t, want %t", len(pages), goesOn, open)
		}
		pages = append(pages, page{b[5], binary.LittleEndian.Uint64(b[6:])})
		body := b[n:at]
		for _, l := range b[27:n] {
			part = append(part, body[:l]...)
			body = body[l:]
			if open = l == 255; !open {
				packets, part = append(packets, part), nil
			}
		}
		b = b[at:]
	}
	if open {
		t.Fatal("the last packet has no end")
	}
	return packets, pages
}

// TestOgg: a clip's packets come out as they went in, after the three
// headers, on pages that say how many samples there are by their end.
func TestOgg(t *testing.T) {
	short := []byte{0, 1, 2}
	for name, c := range map[string]struct {
		packets [][]byte
		samples int
		want    uint64 // samples by the end
	}{
		"small packets":         {fsbtest.Packets(300, 60), 299 * 1024, 299 * 1024},
		"of a whole lace":       {fsbtest.Packets(9, 510), 8 * 1024, 8 * 1024},
		"longer than a page":    {fsbtest.Packets(4, 65500), 3 * 1024, 3 * 1024},
		"short and long blocks": {append(fsbtest.Packets(2, 9), short, short), 5000, 1024 + 576 + 128},
		"a last part block":     {fsbtest.Packets(3, 9), 1500, 1500},
	} {
		got, err := fsb.Ogg(fsbtest.Clip(fsbtest.Setup, c.samples, c.packets...))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		packets, pages := packetsOf(t, got)
		if len(packets) != len(c.packets)+3 || !slices.EqualFunc(packets[3:], c.packets, bytes.Equal) {
			t.Fatalf("%s: %d packets, or not those given", name, len(packets))
		}
		for i, kind := range []byte{1, 3, 5} {
			if string(packets[i][:7]) != string(kind)+"vorbis" {
				t.Errorf("%s: header %d is %q", name, i, packets[i][:7])
			}
		}
		if id := packets[0]; len(id) != 30 || id[11] != 1 || binary.LittleEndian.Uint32(id[12:]) != 44100 {
			t.Errorf("%s: its first header % x", name, id)
		}
		last := len(pages) - 1
		for i, p := range pages {
			if p.kind&2 != 0 != (i == 0) || p.kind&4 != 0 != (i == last) {
				t.Errorf("%s: page %d of %d is of kind %d", name, i, len(pages), p.kind)
			}
		}
		if pages[last].granule != c.want {
			t.Errorf("%s: %d samples, want %d", name, pages[last].granule, c.want)
		}
		if want := time.Duration(float64(c.want) / 44100 * 1e9).Round(time.Millisecond); !fsb.IsOgg(got) || fsb.Duration(got) != want {
			t.Errorf("%s: plays for %v, want %v", name, fsb.Duration(got), want)
		}
	}
}

// TestSetups: each setup header is named by its own checksum.
func TestSetups(t *testing.T) {
	files, _ := filepath.Glob("setup/*.bin")
	if len(files) == 0 {
		t.Fatal("none")
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if got := fmt.Sprintf("%08x.bin", crc32.ChecksumIEEE(b)); got != filepath.Base(f) {
			t.Errorf("%s is of %s", f, got)
		}
	}
}

// TestNotOgg: what isn't such a clip, or is cut short anywhere, is an
// error, never a panic.
func TestNotOgg(t *testing.T) {
	good := fsbtest.Clip(fsbtest.Setup, 4096, fsbtest.Packets(5, 40)...)
	pcm := bytes.Clone(good)
	pcm[24] = 2
	bad := map[string][]byte{
		"nothing":            nil,
		"text":               bytes.Repeat([]byte("Alice and Bob "), 20),
		"not Vorbis":         pcm,
		"an unknown setup":   fsbtest.Clip(1, 4096, fsbtest.Packets(5, 40)...),
		"no packets":         fsbtest.Clip(fsbtest.Setup, 4096),
		"a packet cut short": fsbtest.Clip(fsbtest.Setup, 4096, fsbtest.Packets(5, 40)...),
	}
	binary.LittleEndian.PutUint16(bad["a packet cut short"][len(good)-2-42:], 60000)
	for i := range good {
		bad[fmt.Sprintf("cut at %d", i)] = good[:i]
	}
	for name, b := range bad {
		if _, err := fsb.Ogg(b); !errors.Is(err, fsb.ErrFormat) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for i := range good { // any byte wrong: no panic
		b := bytes.Clone(good)
		b[i] ^= 0xff
		fsb.Ogg(b)
	}
	if fsb.IsOgg(good) || fsb.Duration(good) != 0 || fsb.Duration(nil) != 0 {
		t.Error("the container itself is taken for Ogg")
	}
}

// TestDurationCut: an Ogg file cut short plays for no longer.
func TestDurationCut(t *testing.T) {
	b, err := fsb.Ogg(fsbtest.Clip(fsbtest.Setup, 99*1024, fsbtest.Packets(100, 200)...))
	if err != nil {
		t.Fatal(err)
	}
	whole := fsb.Duration(b)
	for i := range b {
		if d := fsb.Duration(b[:i]); d > whole {
			t.Fatalf("cut at %d: %v", i, d)
		}
	}
}
