// Package fsb reads FSB5, the container Unity keeps its sound clips in,
// and puts a Vorbis clip's own packets in an Ogg container, as they are:
// nothing is decoded or encoded again.
package fsb

import (
	"embed"
	"encoding/binary"
	"errors"
	"fmt"
	"time"
)

// ErrFormat is a clip that isn't FSB5 as this package reads it.
var ErrFormat = errors.New("not a sound clip this can read")

// setups holds the setup headers clips leave out, by their CRC-32, all a
// clip says of its own: each is made by libvorbis's encoder (setup/LICENSE),
// for a number of channels, a rate and a quality. web/player.html has the
// same ones.
//
//go:embed setup/*.bin
var setups embed.FS

// The sizes of FSB5's parts, and what is in them.
const (
	headSize   = 60
	modeVorbis = 15
	chunkRate  = 2
	chunkChans = 1
	chunkSetup = 11
)

// rates are the sample rates a clip's header has a number for.
var rates = [...]uint32{0, 8000, 11000, 11025, 16000, 22050, 24000, 32000, 44100, 48000}

// clip is a Vorbis clip's first sound.
type clip struct {
	rate     uint32
	channels byte
	samples  uint64
	setup    uint32 // its setup header's CRC-32
	data     []byte // its packets, each after its length
}

// read reads the first sound of the FSB5 container b.
func read(b []byte) (clip, error) {
	var c clip
	if len(b) < headSize+8 || string(b[:4]) != "FSB5" {
		return c, ErrFormat
	}
	u32 := func(i int) uint32 { return binary.LittleEndian.Uint32(b[i:]) }
	at := headSize
	if u32(4) == 0 {
		at += 4
	}
	if u32(8) == 0 || len(b) < at+8 {
		return c, ErrFormat
	}
	if u32(24) != modeVorbis {
		return c, fmt.Errorf("%w: its sound isn't Vorbis (format %d)", ErrFormat, u32(24))
	}
	data := uint64(at) + uint64(u32(12)) + uint64(u32(16)) // after the sounds' headers and names
	end := data + uint64(u32(20))
	if end > uint64(len(b)) {
		return c, ErrFormat
	}
	head := binary.LittleEndian.Uint64(b[at:])
	at += 8
	if r := head >> 1 & 15; r < uint64(len(rates)) {
		c.rate = rates[r]
	}
	c.channels = 1 + byte(head>>5&1)
	from := data + (head >> 6 & (1<<28 - 1) * 16)
	c.samples = head >> 34
	for more := head&1 != 0; more; {
		if uint64(at)+4 > data {
			return c, ErrFormat
		}
		h := u32(at)
		at += 4
		n := int(h & 0x1ffffff / 2)
		if uint64(at)+uint64(n) > data {
			return c, ErrFormat
		}
		switch kind := h >> 25; {
		case kind == chunkRate && n >= 4:
			c.rate = u32(at)
		case kind == chunkChans && n >= 1:
			c.channels = b[at]
		case kind == chunkSetup && n >= 4:
			c.setup = u32(at)
		}
		more, at = h&1 != 0, at+n
	}
	if from > end || c.rate == 0 || c.channels == 0 {
		return c, ErrFormat
	}
	c.data = b[from:end]
	return c, nil
}

// The block sizes of a Vorbis stream libvorbis makes at 44.1 kHz, as
// powers of two, and what its second mode, whose blocks are the long
// ones, sets in an audio packet's first byte.
const (
	shortBlock, longBlock = 8, 11
	longMode              = 2
)

// Ogg is the first sound of the FSB5 container b as an Ogg Vorbis file:
// its packets as they are, after the headers the container leaves out.
func Ogg(b []byte) ([]byte, error) {
	c, err := read(b)
	if err != nil {
		return nil, err
	}
	setup, err := setups.ReadFile(fmt.Sprintf("setup/%08x.bin", c.setup))
	if err != nil {
		return nil, fmt.Errorf("%w: Vorbis with the setup header %08x", ErrFormat, c.setup)
	}
	id := append([]byte("\x01vorbis"), 0, 0, 0, 0, c.channels)
	id = binary.LittleEndian.AppendUint32(id, c.rate)
	id = append(id, make([]byte, 12)...) // the bitrates, not said
	id = append(id, longBlock<<4|shortBlock, 1)
	w := oggWriter{out: make([]byte, 0, len(c.data)+len(c.data)/64+len(setup)+1024)}
	w.packet(id, 0)
	w.flush()
	w.packet([]byte("\x03vorbis\x00\x00\x00\x00\x00\x00\x00\x00\x01"), 0) // no comments
	w.packet(setup, 0)
	w.flush()

	var at, before uint64 // the samples so far, and the last block's size
	packets := 0
	for d := c.data; len(d) >= 2; {
		n := int(binary.LittleEndian.Uint16(d))
		if n == 0 {
			break
		}
		if n > len(d)-2 {
			return nil, fmt.Errorf("%w: a packet is cut short", ErrFormat)
		}
		d = d[2:]
		p := d[:n]
		d = d[n:]
		size := uint64(1) << shortBlock
		if p[0]&longMode != 0 {
			size = 1 << longBlock
		}
		if packets > 0 {
			at += (before + size) / 4
		}
		before = size
		packets++
		w.packet(p, at)
	}
	if packets == 0 || at == 0 {
		return nil, fmt.Errorf("%w: it has no sound", ErrFormat)
	}
	if c.samples > 0 && c.samples < w.granule { // the last block is only part sound
		w.granule = c.samples
	}
	w.last = true
	w.flush()
	return w.out, nil
}

// pageBody is about how much an Ogg page holds, as libogg makes them.
const pageBody = 4096

// oggWriter writes the one stream of an Ogg file, a page at a time, each
// of whole packets where they fit.
type oggWriter struct {
	out     []byte
	lacing  []byte // the page being filled: its packets' lengths
	body    []byte
	granule uint64 // the samples there are by the page's end
	ends    bool   // a packet ends in the page
	cont    bool   // the page starts inside a packet
	last    bool
	page    uint32
}

// packet adds packet p, by whose end there are granule samples.
func (w *oggWriter) packet(p []byte, granule uint64) {
	if len(w.lacing) > 0 && (len(w.body)+len(p) > pageBody || len(w.lacing)+len(p)/255+1 > 255) && w.page > 1 {
		w.flush()
	}
	for {
		if len(w.lacing) == 255 { // it goes on in the next page
			w.flush()
			w.cont = true
		}
		n := min(len(p), 255)
		w.lacing = append(w.lacing, byte(n))
		w.body = append(w.body, p[:n]...)
		p = p[n:]
		if n < 255 {
			break
		}
	}
	w.granule, w.ends = granule, true
}

// flush writes the page being filled.
func (w *oggWriter) flush() {
	var kind byte
	if w.cont {
		kind |= 1
	}
	if w.page == 0 {
		kind |= 2
	}
	if w.last {
		kind |= 4
	}
	granule := w.granule
	if !w.ends {
		granule = 1<<64 - 1
	}
	start := len(w.out)
	w.out = append(w.out, "OggS\x00"...)
	w.out = append(w.out, kind)
	w.out = binary.LittleEndian.AppendUint64(w.out, granule)
	w.out = binary.LittleEndian.AppendUint32(w.out, 1) // the stream's number
	w.out = binary.LittleEndian.AppendUint32(w.out, w.page)
	w.out = append(w.out, 0, 0, 0, 0, byte(len(w.lacing)))
	w.out = append(w.out, w.lacing...)
	w.out = append(w.out, w.body...)
	binary.LittleEndian.PutUint32(w.out[start+22:], pageSum(w.out[start:]))
	w.page++
	w.lacing, w.body, w.ends, w.cont = w.lacing[:0], w.body[:0], false, false
}

// sums is the table of Ogg's CRC-32: bits run high to low, unlike in
// hash/crc32's.
var sums = func() (t [256]uint32) {
	for i := range t {
		r := uint32(i) << 24
		for range 8 {
			if r&(1<<31) != 0 {
				r = r<<1 ^ 0x04c11db7
			} else {
				r <<= 1
			}
		}
		t[i] = r
	}
	return t
}()

// pageSum is the checksum of the page p, its own field zero.
func pageSum(p []byte) uint32 {
	var c uint32
	for _, b := range p {
		c = c<<8 ^ sums[byte(c>>24)^b]
	}
	return c
}

// IsOgg is whether b is an Ogg Vorbis file's.
func IsOgg(b []byte) bool {
	return len(b) > 35 && string(b[:4]) == "OggS" && b[26] == 1 && string(b[28:35]) == "\x01vorbis"
}

// Duration is how long the Ogg Vorbis file b plays, by the samples its
// last page says there are; 0 if it isn't one, or doesn't say.
func Duration(b []byte) time.Duration {
	if !IsOgg(b) || len(b) < 44 {
		return 0
	}
	rate := binary.LittleEndian.Uint32(b[40:])
	var samples uint64
	for len(b) >= 27 && string(b[:4]) == "OggS" {
		n := 27 + int(b[26])
		if len(b) < n {
			break
		}
		for _, l := range b[27:n] {
			n += int(l)
		}
		if g := binary.LittleEndian.Uint64(b[6:]); g != 1<<64-1 {
			samples = g
		}
		if len(b) < n {
			break
		}
		b = b[n:]
	}
	if rate == 0 || samples/uint64(rate) > uint64(24*time.Hour/time.Second) {
		return 0
	}
	return time.Duration(float64(samples) / float64(rate) * float64(time.Second)).Round(time.Millisecond)
}
