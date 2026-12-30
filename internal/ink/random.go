package ink

import (
	"slices"
	"unicode/utf16"
)

// This file is ink's random numbers: RANDOM, SEED_RANDOM and the order of
// a shuffle (Story.cs, CommandType.Random, SeedRandom and
// NextSequenceShuffleIndex). Each is worked out from the play's seed, so
// that a play saved, or played again with the same seed, goes the same
// way. Sums wrap at 32 bits, as C#'s do.

// SetSeed sets the seed the play's random picks follow, its low 32 bits,
// as SEED_RANDOM does. New's is 0.
func (s *State) SetSeed(seed uint64) { s.c.seed, s.c.random = int32(uint32(seed)), 0 }

// popInt pops a whole number; what says what it is for.
func (s *State) popInt(what string) int32 {
	v := s.pop()
	if v.Kind != ValInt {
		fail("%s is a %v, not a whole number", what, v.Kind)
	}
	return int32(v.Int)
}

// randomIn is RANDOM(least, most), both on the stack: either end can come.
func (s *State) randomIn() int {
	most, least := s.popInt("RANDOM's maximum"), s.popInt("RANDOM's minimum")
	n := int64(most) - int64(least) + 1
	if n <= 0 || n > 1<<31-1 {
		fail("RANDOM from %d to %d: the maximum must be larger, and the range smaller than 2147483648", least, most)
	}
	c := s.c
	c.random = newNetRandom(c.seed + c.random).next()
	return int(int64(c.random)%n + int64(least))
}

// shuffled is which part of the shuffle being played to show, of the two
// numbers on the stack: how often it was shown before, and its number of
// parts. Each part comes once before any comes again.
func (s *State) shuffled() int {
	n, count := s.popInt("a shuffle's length"), s.popInt("a shuffle's count")
	if n <= 0 || n > 10000 || count < 0 || s.c.cont == nil {
		fail("a shuffle of %d parts, shown %d times", n, count)
	}
	hash := count/n + s.c.seed
	for _, r := range utf16.Encode([]rune(s.c.cont.Path())) {
		hash += int32(r)
	}
	rng := newNetRandom(hash)
	left := make([]int, n)
	for part := range left {
		left[part] = part
	}
	for range count % n {
		at := int(rng.next()) % len(left)
		left = slices.Delete(left, at, at+1)
	}
	return left[int(rng.next())%len(left)]
}

// netRandom is .NET's System.Random made with a seed, which the ink
// runtime draws from: Knuth's subtractive generator.
type netRandom struct {
	a     [56]int32
	i, i2 int
}

const netRandomMax = 1<<31 - 1

func newNetRandom(seed int32) *netRandom {
	if seed == -1<<31 {
		seed = netRandomMax
	} else if seed < 0 {
		seed = -seed
	}
	r := &netRandom{i2: 21}
	last, next := 161803398-seed, int32(1)
	r.a[55] = last
	for i := 1; i < 55; i++ {
		at := 21 * i % 55
		r.a[at] = next
		if next = last - next; next < 0 {
			next += netRandomMax
		}
		last = r.a[at]
	}
	for range 4 {
		for i := 1; i < 56; i++ {
			if r.a[i] -= r.a[1+(i+30)%55]; r.a[i] < 0 {
				r.a[i] += netRandomMax
			}
		}
	}
	return r
}

// next is Next(): from 0 to 2147483646.
func (r *netRandom) next() int32 {
	r.i, r.i2 = r.i%55+1, r.i2%55+1
	n := r.a[r.i] - r.a[r.i2]
	if n == netRandomMax {
		n--
	}
	if n < 0 {
		n += netRandomMax
	}
	r.a[r.i] = n
	return n
}
