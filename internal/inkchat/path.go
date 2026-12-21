package inkchat

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"sort"
	"strconv"
)

// A play's state is a path, not an ink snapshot (plan2 §2): the choices
// taken from the start and how many Continues the host made since the
// last one. The program is deterministic, so replaying the path gives the
// play back, and a path saved by another build replays onto this one.
//
// The binary form:
//
//	a version byte: pathPlain, or pathKept when kept values follow,
//	with the pathStop bit set for a play stopped at a menu or the end;
//	the first 8 bytes of the build's digest;
//	pathKept only: uvarint length, then the kept start values as JSON;
//	uvarint n, the Continues since the last choice, 0 with pathStop (the
//	play goes on to the stop, however many Continues that is on the
//	build it is replayed on, so a line inserted before a menu leaves a
//	play at the menu);
//	per choice: uvarint i, the visible choice's index, and a big-endian
//	uint16 h, its hash (choiceHash).
const (
	pathPlain byte = 1
	pathKept  byte = 2
	pathStop  byte = 0x10
)

// digestLen is how many bytes of the build's digest a path keeps.
const digestLen = 8

// maxCount bounds a decoded count: an engineering limit far above any
// story's Continues between two choices, so that a state that is no
// engine's cannot ask for an endless replay.
const maxCount = 1 << 24

// errNotState is the error for bytes that are no state of an engine.
var errNotState = errors.New("inkchat: not a play state of this engine")

// taken is one choice taken: its index among the visible choices and its
// hash.
type taken struct {
	i int
	h uint16
}

// playPath is a decoded state.
type playPath struct {
	digest [digestLen]byte
	kept   []byte // canonical JSON of the kept start values, nil for none
	stop   bool   // at the stop (a menu or the end) after the last choice
	n      int    // else the Continues since the last choice
	log    []taken
}

// encode writes p in the binary form.
func (p playPath) encode() []byte {
	b := make([]byte, 0, 1+digestLen+4+3*len(p.log)+len(p.kept))
	ver := pathPlain
	if len(p.kept) > 0 {
		ver = pathKept
	}
	n := p.n
	if p.stop {
		ver |= pathStop
		n = 0
	}
	b = append(b, ver)
	b = append(b, p.digest[:]...)
	if len(p.kept) > 0 {
		b = binary.AppendUvarint(b, uint64(len(p.kept)))
		b = append(b, p.kept...)
	}
	b = binary.AppendUvarint(b, uint64(n))
	for _, c := range p.log {
		b = binary.AppendUvarint(b, uint64(c.i))
		b = binary.BigEndian.AppendUint16(b, c.h)
	}
	return b
}

// decodePath reads a state written by encode.
func decodePath(b []byte) (playPath, error) {
	var p playPath
	if len(b) < 1+digestLen {
		return p, errNotState
	}
	ver := b[0] &^ pathStop
	if ver != pathPlain && ver != pathKept {
		return p, errNotState
	}
	p.stop = b[0]&pathStop != 0
	kept := ver == pathKept
	copy(p.digest[:], b[1:1+digestLen])
	b = b[1+digestLen:]
	count := func() (int, bool) {
		v, n := binary.Uvarint(b)
		if n <= 0 || v > maxCount {
			return 0, false
		}
		b = b[n:]
		return int(v), true
	}
	if kept {
		l, ok := count()
		if !ok || l == 0 || l > len(b) {
			return p, errNotState
		}
		p.kept = append([]byte(nil), b[:l]...)
		b = b[l:]
		if _, err := decodeKept(p.kept); err != nil {
			return p, errNotState
		}
	}
	n, ok := count()
	if !ok || p.stop && n != 0 {
		return p, errNotState
	}
	p.n = n
	for len(b) > 0 {
		i, ok := count()
		if !ok || len(b) < 2 {
			return p, errNotState
		}
		p.log = append(p.log, taken{i: i, h: binary.BigEndian.Uint16(b)})
		b = b[2:]
	}
	return p, nil
}

// buildDigest is the SHA-256 of the parts' digests, in play order, and
// Rev: a path made on one build is replayed as it is only on a build with
// the same parts and host rules.
func buildDigest(parts []string) [sha256.Size]byte {
	h := sha256.New()
	for _, d := range parts {
		h.Write([]byte(d))
		h.Write([]byte{0})
	}
	h.Write([]byte("inkchat rev " + strconv.Itoa(Rev)))
	var out [sha256.Size]byte
	copy(out[:], h.Sum(nil))
	return out
}

// choiceHash is a choice's h: the first 2 bytes of SHA-256 over its
// static text and its named container (knot or stitch name, no indices),
// so a line inserted elsewhere shifts no hash.
func choiceHash(text, named string) uint16 {
	s := sha256.Sum256([]byte(text + "\x00" + named))
	return binary.BigEndian.Uint16(s[:2])
}

// encodeKept writes kept start values canonically: JSON with sorted keys,
// numbers as written by encoding/json. Nil for none.
func encodeKept(kept map[string]any) []byte {
	if len(kept) == 0 {
		return nil
	}
	b, err := json.Marshal(kept)
	if err != nil {
		return nil
	}
	return b
}

// decodeKept reads what encodeKept wrote: numbers as float64, strings as
// strings.
func decodeKept(b []byte) (map[string]any, error) {
	if len(b) == 0 {
		return nil, nil
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	for k, v := range m {
		switch v.(type) {
		case float64, string:
		default:
			return nil, errors.New("inkchat: a kept value of another kind: " + strconv.Quote(k))
		}
	}
	if !bytes.Equal(encodeKept(m), b) {
		return nil, errors.New("inkchat: kept values not in canonical form")
	}
	return m, nil
}

// sortedNames returns m's keys in order.
func sortedNames[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
