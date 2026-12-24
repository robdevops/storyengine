package assetcar

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

// TestLZVN: each kind of code does what it should.
func TestLZVN(t *testing.T) {
	const start = "\xe8abcdefgh" // eight bytes of its own
	for name, x := range map[string]struct{ codes, want string }{
		"own":            {start + "\xe0\x00ABCDEFGHIJKLMNOP", "abcdefghABCDEFGHIJKLMNOP"},
		"short distance": {start + "\x48\x08X", "abcdefghXbcde"},
		"middling":       {start + "\xa8\x23\x00Z", "abcdefghZbcdefg"},
		"long":           {start + "\x47\x05\x00Q", "abcdefghQefg"},
		"as before":      {start + "\x07\x08\x00" + "\x46-", "abcdefghabc-efg"},
		"again":          {start + "\x07\x08\x00" + "\xf2", "abcdefghabcde"},
		"again, long":    {start + "\x07\x01\x00" + "\xf0\x04", "abcdefgh" + strings.Repeat("h", 23)},
		"nothing":        {start + "\x0e\x16\x0e", "abcdefgh"},
	} {
		got, err := unLZVN(nil, []byte(x.codes+"\x06"), 100)
		if err != nil || string(got) != x.want {
			t.Errorf("%s: %q, %v, want %q", name, got, err, x.want)
		}
	}
	if got, err := unLZVN(nil, []byte(start+"\x07\x01\x00\xf0\xff\x06"), 20); err != nil || len(got) != 20 {
		t.Errorf("past the limit: %q, %v", got, err)
	}
	for name, codes := range map[string]string{"no end": start, "too far": start + "\x07\x09\x00\x06", "unknown": "\x70\x06", "cut": "\xe9ab", "no distance": start + "\xf4\x06", "empty": "\x1e\x06"} {
		if got, err := unLZVN(nil, []byte(codes), 100); !errors.Is(err, ErrDamaged) {
			t.Errorf("%s: %q, %v", name, got, err)
		}
	}
}

// bitsOut is bits as they are read back: the last put is read first.
type bitsOut struct {
	b []byte
	n int
}

func (w *bitsOut) put(v uint32, n int) {
	for i := range n {
		if w.n%8 == 0 {
			w.b = append(w.b, 0)
		}
		w.b[w.n/8] |= byte(v>>i&1) << (w.n % 8)
		w.n++
	}
}

// coded is what a decoder of table reads to give each of vs, the last
// first: the bits of its number and of the state after; and the state
// it starts in.
func coded(t *testing.T, table []state, vs []int) (reads [][4]uint32, start uint16) {
	reads = make([][4]uint32, len(vs))
	after := 0
next:
	for i := len(vs) - 1; i >= 0; i-- {
		for s, e := range table {
			if v := vs[i] - int(e.base); v >= 0 && v < 1<<e.extra && after >= int(e.delta) && after < int(e.delta)+1<<e.shift {
				reads[i] = [4]uint32{uint32(after) - uint32(e.delta), uint32(e.shift), uint32(v), uint32(e.extra)}
				after = s
				continue next
			}
		}
		t.Fatalf("no state gives %d", vs[i])
	}
	return reads, uint16(after)
}

// shares is n states shared among the symbols of vs, numbers whose
// symbols have extra bits after them.
func shares(n int, extra []uint8, symbols int, vs []int) []uint16 {
	out := make([]uint16, symbols)
	var used []int
	base := 0
	for sym := range symbols {
		x := 0
		if extra != nil {
			x = int(extra[sym])
		}
		for _, v := range vs {
			if v >= base && v < base+1<<x && out[sym] == 0 {
				out[sym] = 1
				used = append(used, sym)
			}
		}
		base += 1 << x
	}
	for left := n - len(used); left > 0; left-- {
		out[used[left*left%len(used)]]++
	}
	return out
}

// bvx2 is a block of literals and triples of numbers.
func bvx2(t *testing.T, text string, triples [][3]int, size int) []byte {
	var ls, ms, ds, us []int
	for _, x := range triples {
		ls, ms, ds = append(ls, x[0]), append(ms, x[1]), append(ds, x[2])
	}
	for _, c := range []byte(text) {
		us = append(us, int(c))
	}
	fl, fm := shares(statesL, extraL[:], symsL, ls), shares(statesM, extraM[:], symsM, ms)
	fd, fu := shares(statesD, extraD[:], symsD, ds), shares(statesLiteral, nil, symsLiteral, us)
	var head bitsOut
	for _, fs := range [][]uint16{fl, fm, fd, fu} {
		for _, f := range fs {
			// each range's first number, mark and how many bits take both
			for _, r := range [][4]uint32{{24, 15, 4, 14}, {8, 7, 4, 8}, {4, 3, 3, 5}, {2, 1, 2, 3}, {0, 0, 1, 2}} {
				if v := uint32(f); v >= r[0] {
					head.put((v-r[0])<<r[2]|r[1], int(r[3]))
					break
				}
			}
		}
	}
	var lit, mat bitsOut
	var four [4][][4]uint32
	var starts [4]uint16
	tu := states(statesLiteral, fu, nil)
	for k := range four {
		var vs []int
		for i := k; i < len(us); i += 4 {
			vs = append(vs, us[i])
		}
		four[k], starts[k] = coded(t, tu, vs)
	}
	for i := len(us) - 1; i >= 0; i-- {
		r := four[i%4][i/4]
		lit.put(r[0], int(r[1]))
	}
	rl, sl := coded(t, states(statesL, fl, extraL[:]), ls)
	rm, sm := coded(t, states(statesM, fm, extraM[:]), ms)
	rd, sd := coded(t, states(statesD, fd, extraD[:]), ds)
	for i := len(triples) - 1; i >= 0; i-- {
		for _, r := range [][4]uint32{rd[i], rm[i], rl[i]} {
			mat.put(r[2], int(r[3]))
			mat.put(r[0], int(r[1]))
		}
	}
	bitsLeft := func(w bitsOut) uint64 { return uint64(w.n-8*len(w.b)+7) << 60 }
	v0 := uint64(len(us)) | uint64(len(lit.b))<<20 | uint64(len(triples))<<40 | bitsLeft(lit)
	v1 := uint64(len(mat.b))<<40 | bitsLeft(mat)
	for i, s := range starts {
		v1 |= uint64(s) << (10 * i)
	}
	v2 := uint64(32+len(head.b)) | uint64(sl)<<32 | uint64(sm)<<42 | uint64(sd)<<52
	out := le.AppendUint32([]byte("bvx2"), uint32(size))
	for _, v := range []uint64{v0, v1, v2} {
		out = le.AppendUint64(out, v)
	}
	return bytes.Join([][]byte{out, head.b, lit.b, mat.b}, nil)
}

// TestLZFSE: a block coded by finite state entropy is read, its numbers
// of every size, after another block it goes back into; one that is
// damaged, or of a kind that isn't read, is refused.
func TestLZFSE(t *testing.T) {
	text := "Alice waves to Bob, who is on the far side of the pond, and waits there."
	triples := [][3]int{{5, 6, 5}, {20, 3, 0}, {0, 40, 1}, {47, 300, 60}}
	want := "Bob: hello"
	first := append(le.AppendUint32([]byte("bvx-"), uint32(len(want))), want...)
	dist, left := 0, text
	for _, x := range triples {
		want, left = want+left[:x[0]], left[x[0]:]
		if x[2] != 0 {
			dist = x[2]
		}
		for range x[1] {
			want += want[len(want)-dist:][:1]
		}
	}
	if left != "" {
		t.Fatalf("%d letters left", len(left))
	}
	block := bvx2(t, text, triples, len(want)-10)
	b := append(append(first, block...), "bvx$"...)
	got, err := unLZFSE(b, 1<<16)
	if err != nil || string(got) != want {
		t.Fatalf("%q, %v, want %q", got, err, want)
	}
	if got, err := unLZFSE(b, 90); err != nil || string(got) != want[:90] {
		t.Errorf("a part: %q, %v", got, err)
	}
	for n := range len(b) - 4 {
		if got, err := unLZFSE(b[:n], 1<<16); err == nil {
			t.Fatalf("cut to %d: %q", n, got)
		}
	}
	if _, err := unLZFSE([]byte("bvx1aaaabbbbcccc"), 9); !errors.Is(err, ErrDamaged) {
		t.Error(err)
	}
}

// FuzzUnpack: no data makes unpacking it panic, hang or go past its
// limit.
func FuzzUnpack(f *testing.F) {
	f.Add([]byte("\xe8abcdefgh\x07\x08\x00\xf2\x06"))
	f.Add(stored([]byte("Alice waves to Bob, and Bob waves back.")))
	f.Fuzz(func(t *testing.T, b []byte) {
		const limit = 1 << 12
		for _, un := range []func() ([]byte, error){
			func() ([]byte, error) { return unLZVN(nil, b, limit) },
			func() ([]byte, error) { return unLZFSE(b, limit) },
			func() ([]byte, error) { return unPalette(b, 8, 16, 4, 64) },
			func() ([]byte, error) { return unRLE(b, 8, 16, 4, 64) },
		} {
			if out, err := un(); err == nil && len(out) > limit {
				t.Fatalf("%d bytes", len(out))
			}
		}
	})
}
