// Package crunchtest writes small crunch files of Unity's variant, and
// DXT and ETC blocks, for tests: a plain encoder that keeps every block exact.
package crunchtest

import (
	"encoding/binary"
	"math/bits"
	"slices"
)

// Bits writes bits, most significant first.
type Bits struct {
	b []byte
	n int // bits written
}

// Put writes v's low n bits.
func (w *Bits) Put(v uint32, n int) {
	for i := n - 1; i >= 0; i-- {
		if w.n%8 == 0 {
			w.b = append(w.b, 0)
		}
		w.b[len(w.b)-1] |= byte(v>>i&1) << (7 - w.n%8)
		w.n++
	}
}

// Out is what was written, the last byte padded with zeros.
func (w *Bits) Out() []byte { return w.b }

// Model is a canonical Huffman code over symbols 0 to len(Sizes)-1.
type Model struct {
	Sizes []uint8
	codes []uint32
}

// NewModel is a model in which each symbol used has a code of the same
// length, the least that fits them, at least 1; n is the number of
// symbols, more than the greatest symbol used.
func NewModel(n int, used []int) *Model {
	used = slices.Compact(slices.Sorted(slices.Values(used)))
	size := uint8(max(1, bits.Len(uint(len(used)-1))))
	m := &Model{Sizes: make([]uint8, n)}
	for _, s := range used {
		m.Sizes[s] = size
	}
	m.assign()
	return m
}

func (m *Model) assign() {
	m.codes = make([]uint32, len(m.Sizes))
	code := uint32(0)
	for l := uint8(1); l <= 16; l++ {
		for s, sz := range m.Sizes {
			if sz == l {
				m.codes[s] = code
				code++
			}
		}
		code <<= 1
	}
}

// Code writes symbol s.
func (m *Model) Code(w *Bits, s int) { w.Put(m.codes[s], int(m.Sizes[s])) }

// The code-length code's run symbols.
const (
	smallZeroRun = 17
	largeZeroRun = 18
	smallRepeat  = 19
	largeRepeat  = 20
)

// Send writes the model as crunch sends one: its number of symbols, a
// code for the code lengths (each of its 21 symbols 5 bits long), then
// the lengths, runs of zeros and repeats as runs.
func (m *Model) Send(w *Bits) {
	w.Put(uint32(len(m.Sizes)), 14)
	w.Put(21, 5)
	for range 21 {
		w.Put(5, 3)
	}
	order := []int{smallZeroRun, largeZeroRun, smallRepeat, largeRepeat, 0, 8, 7, 9, 6, 10, 5, 11, 4, 12, 3, 13, 2, 14, 1, 15, 16}
	lm := &Model{Sizes: make([]uint8, 21)}
	for _, s := range order {
		lm.Sizes[s] = 5
	}
	lm.assign()
	sz := m.Sizes
	for i := 0; i < len(sz); {
		run := 1
		for i+run < len(sz) && sz[i+run] == sz[i] {
			run++
		}
		switch {
		case sz[i] == 0 && run >= 11:
			run = min(run, 138)
			lm.Code(w, largeZeroRun)
			w.Put(uint32(run-11), 7)
		case sz[i] == 0 && run >= 3:
			run = min(run, 10)
			lm.Code(w, smallZeroRun)
			w.Put(uint32(run-3), 3)
		case i > 0 && sz[i-1] == sz[i] && sz[i] != 0 && run >= 7:
			run = min(run, 70)
			lm.Code(w, largeRepeat)
			w.Put(uint32(run-7), 6)
		case i > 0 && sz[i-1] == sz[i] && sz[i] != 0 && run >= 3:
			run = min(run, 6)
			lm.Code(w, smallRepeat)
			w.Put(uint32(run-3), 2)
		default:
			run = 1
			lm.Code(w, int(sz[i]))
		}
		i += run
	}
}

// coded is a stream of symbols, each of one of a set of models, written
// once the models are known.
type coded struct {
	n    []int // each model's number of symbols
	syms [][2]int
}

func (c *coded) add(model, sym int) { c.syms = append(c.syms, [2]int{model, sym}) }

// write sends each model, then the symbols.
func (c *coded) write(w *Bits) {
	used := make([][]int, len(c.n))
	for _, s := range c.syms {
		used[s[0]] = append(used[s[0]], s[1])
	}
	ms := make([]*Model, len(c.n))
	for i := range ms {
		if len(used[i]) == 0 {
			used[i] = []int{0}
		}
		ms[i] = NewModel(c.n[i], used[i])
		ms[i].Send(w)
	}
	for _, s := range c.syms {
		ms[s[0]].Code(w, s[1])
	}
}

// index adds v to list if it isn't in it, and is its index.
func index[T comparable](list *[]T, v T) int {
	if i := slices.Index(*list, v); i >= 0 {
		return i
	}
	*list = append(*list, v)
	return len(*list) - 1
}

// linear1 is a DXT1 selector in crunch's linear order.
var linear1 = [4]uint32{0, 3, 1, 2}

// linear5 is a DXT5 alpha selector in crunch's linear order: the first
// alpha, then the six between them, then the second.
func linear5(v uint64) uint64 {
	switch v {
	case 0:
		return 0
	case 1:
		return 7
	}
	return v - 1
}

// Encode is a crunch file of one level, w by h pixels, of the DXT1 or
// DXT5 blocks given, a row of blocks at a time.
func Encode(w, h int, dxt5 bool, blocks []byte) []byte {
	bx, by := (w+3)/4, (h+3)/4
	bs := 8
	if dxt5 {
		bs = 16
	}
	var colors, csels []uint32
	var alphas []uint16
	var asels []uint64
	type blk struct{ color, csel, alpha, asel int }
	bl := make([]blk, bx*by)
	for i := range bl {
		p := blocks[i*bs:]
		if dxt5 {
			bl[i].alpha = index(&alphas, binary.LittleEndian.Uint16(p))
			bl[i].asel = index(&asels, binary.LittleEndian.Uint64(p)>>16)
			p = p[8:]
		}
		bl[i].color = index(&colors, binary.LittleEndian.Uint32(p))
		bl[i].csel = index(&csels, binary.LittleEndian.Uint32(p[4:]))
	}

	// The palettes.
	var colorPal Bits
	{
		c := coded{n: []int{32, 64}}
		var prev [6]uint32
		for _, e := range colors {
			v := [6]uint32{e >> 11 & 31, e >> 5 & 63, e & 31, e >> 27 & 31, e >> 21 & 63, e >> 16 & 31}
			for k, mod := range []uint32{32, 64, 32, 32, 64, 32} {
				m := 0
				if mod == 64 {
					m = 1
				}
				c.add(m, int((v[k]-prev[k])%mod))
			}
			prev = v
		}
		c.write(&colorPal)
	}
	var cselPal Bits
	{
		c := coded{n: []int{16}}
		var prev uint32
		for _, s := range csels {
			var lin uint32
			for i := range 16 {
				lin |= linear1[s>>(2*i)&3] << (2 * i)
			}
			x := lin ^ prev
			prev = lin
			for j := 0; j < 32; j += 4 {
				c.add(0, int(x>>j&15))
			}
		}
		c.write(&cselPal)
	}
	var alphaPal, aselPal Bits
	if dxt5 {
		c := coded{n: []int{256}}
		var a, b uint16
		for _, e := range alphas {
			c.add(0, int((e&255-a)&255))
			c.add(0, int((e>>8-b)&255))
			a, b = e&255, e>>8
		}
		c.write(&alphaPal)
		s := coded{n: []int{64}}
		var prev [2]uint64
		for _, v := range asels {
			var lin uint64
			for i := range 16 {
				lin |= linear5(v>>(3*i)&7) << (3 * i)
			}
			for k := range 2 {
				half := lin >> (24 * k) & 0xFFFFFF
				x := half ^ prev[k]
				prev[k] = half
				for j := 0; j < 24; j += 6 {
					s.add(0, int(x>>j&63))
				}
			}
		}
		s.write(&aselPal)
	}

	// The level: a 2 by 2 group's references, then each block's
	// endpoint steps and selectors.
	ws, hs := (bx+1)&^1, (by+1)&^1
	lv := coded{n: []int{256, max(1, len(colors)), len(csels), max(1, len(alphas)), max(1, len(asels))}}
	at := func(x, y int) (blk, bool) {
		if x >= bx || y >= by {
			return blk{}, false
		}
		return bl[y*bx+x], true
	}
	type cell struct{ color, alpha int }
	buf := make([]cell, ws)
	now, below := make([]int, ws), make([]int, ws)
	cur := blk{}
	for y := range hs {
		for x := range ws {
			if y&1 == 0 && x&1 == 0 {
				// Simulate the two blocks of this row to choose their
				// references, and those of the blocks below them.
				group, sim := 0, cur
				for k := range 2 {
					b, ok := at(x+k, y)
					now[x+k], below[x+k] = 1, 1
					if ok {
						switch {
						case b.color == sim.color && b.alpha == sim.alpha:
						case b.color == buf[x+k].color && b.alpha == buf[x+k].alpha:
							now[x+k] = 2
						default:
							now[x+k] = 0
						}
						sim.color, sim.alpha = b.color, b.alpha
						if bb, ok := at(x+k, y+1); ok {
							below[x+k] = 0
							if bb.color == b.color && bb.alpha == b.alpha {
								below[x+k] = 2
							}
						}
					}
					group |= (now[x+k] | below[x+k]<<2) << (4 * k)
				}
				lv.add(0, group)
			}
			ref := now[x]
			if y&1 == 1 {
				ref = below[x]
			}
			b, ok := at(x, y)
			switch ref {
			case 0:
				lv.add(1, (b.color-cur.color+len(colors))%len(colors))
				if dxt5 {
					lv.add(3, (b.alpha-cur.alpha+len(alphas))%len(alphas))
				}
				cur.color, cur.alpha = b.color, b.alpha
				buf[x] = cell{cur.color, cur.alpha}
			case 1:
				buf[x] = cell{cur.color, cur.alpha}
			default:
				cur.color, cur.alpha = buf[x].color, buf[x].alpha
			}
			if !ok {
				b = blk{}
			}
			lv.add(2, b.csel)
			if dxt5 {
				lv.add(4, b.asel)
			}
		}
	}
	kind := byte(0)
	if dxt5 {
		kind = 2
	}
	return file(w, h, kind, dxt5, []*Bits{&colorPal, &cselPal, &alphaPal, &aselPal}, []int{len(colors), len(csels), len(alphas), len(asels)}, lv)
}

// file is a crunch file of a kind of block: its palettes, each with how
// many it has, and its level, whose tables are its models, sent alone
// before its symbols' own stream.
func file(w, h int, kind byte, alpha bool, pals []*Bits, nums []int, lv coded) []byte {
	var tables, level Bits
	ms := make([]*Model, 5)
	used := make([][]int, 5)
	for _, s := range lv.syms {
		used[s[0]] = append(used[s[0]], s[1])
	}
	order := []int{0, 1, 2}
	if alpha {
		order = append(order, 3, 4)
	}
	for _, i := range order {
		if len(used[i]) == 0 {
			used[i] = []int{0}
		}
		ms[i] = NewModel(lv.n[i], used[i])
		ms[i].Send(&tables)
	}
	for _, s := range lv.syms {
		ms[s[0]].Code(&level, s[1])
	}

	// The file.
	const head = 74
	parts := [][]byte{pals[0].Out(), pals[1].Out(), pals[2].Out(), pals[3].Out(), tables.Out(), level.Out()}
	ofs := make([]int, len(parts))
	n := head
	for i, p := range parts {
		ofs[i] = n
		n += len(p)
	}
	out := make([]byte, head, n)
	binary.BigEndian.PutUint16(out, 0x4878)
	binary.BigEndian.PutUint16(out[2:], head)
	binary.BigEndian.PutUint32(out[6:], uint32(n))
	binary.BigEndian.PutUint16(out[12:], uint16(w))
	binary.BigEndian.PutUint16(out[14:], uint16(h))
	out[16], out[17], out[18] = 1, 0x1, kind
	u24 := func(at, v int) { out[at], out[at+1], out[at+2] = byte(v>>16), byte(v>>8), byte(v) }
	for i := range 4 {
		u24(33+8*i, ofs[i])
		u24(36+8*i, len(parts[i]))
		binary.BigEndian.PutUint16(out[39+8*i:], uint16(nums[i]))
	}
	binary.BigEndian.PutUint16(out[65:], uint16(len(parts[4])))
	u24(67, ofs[4])
	binary.BigEndian.PutUint32(out[70:], uint32(ofs[5]))
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

// DXT1 is a DXT1 block: two 565 colors and 16 selectors, the top left
// pixel's first.
func DXT1(c0, c1 uint16, sel [16]uint8) []byte {
	var s uint32
	for i, v := range sel {
		s |= uint32(v&3) << (2 * i)
	}
	b := binary.LittleEndian.AppendUint16(nil, c0)
	b = binary.LittleEndian.AppendUint16(b, c1)
	return binary.LittleEndian.AppendUint32(b, s)
}

// DXT5 is a DXT5 block: two alphas and 16 alpha selectors, then a color
// block.
func DXT5(a0, a1 uint8, sel [16]uint8, color []byte) []byte {
	var s uint64
	for i, v := range sel {
		s |= uint64(v&7) << (3 * i)
	}
	b := []byte{a0, a1}
	for i := range 6 {
		b = append(b, byte(s>>(8*i)))
	}
	return append(b, color...)
}
