package ink

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// The generator is .NET's: System.Random's first numbers for some seeds.
func TestNetRandom(t *testing.T) {
	for seed, want := range map[int32]int32{0: 1559595546, 1: 534011718, 42: 1434747710, -42: 1434747710} {
		if got := newNetRandom(seed).next(); got != want {
			t.Errorf("seed %d: %d, want %d", seed, got, want)
		}
	}
	for _, seed := range []int32{-1 << 31, 1<<31 - 1, 161803398, -161803399} {
		r := newNetRandom(seed)
		for range 1000 {
			if n := r.next(); n < 0 {
				t.Fatalf("seed %d: %d", seed, n)
			}
		}
	}
}

// draws plays an ink story of 12 rolls, or 12 turns of a shuffle, saved
// and restored before each line.
func draws(t *testing.T, src string, seed uint64) []string {
	t.Helper()
	p := prog(t, src)
	s, err := New(p)
	if err != nil {
		t.Fatal(err)
	}
	s.SetSeed(seed)
	var out []string
	for s.CanContinue() && len(out) < 12 {
		if s, err = Restore(p, s.State()); err != nil {
			t.Fatal(err)
		}
		line, err := s.Continue()
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, strings.TrimSpace(line))
	}
	return out
}

const inkRolls = `{"inkVersion":21,"root":[[["ev",1,6,"rnd","out","/ev","\n",{"->":".^"},{"#n":"roll"}],null],"done",null],"listDefs":{}}`

// inkShuffle is {~a|b|c|d}, round and round.
func inkShuffle() string {
	var tests, parts strings.Builder
	for n, part := range []string{"a", "b", "c", "d"} {
		fmt.Fprintf(&tests, `"ev","du",%d,"==","/ev",{"->":".^.s%d","c":true},`, n, n)
		fmt.Fprintf(&parts, `"s%d":["pop","^%s","\n",{"->":"0.0"},null],`, n, part)
	}
	return `{"inkVersion":21,"root":[[["^x","ev","visit",4,"seq","/ev",` + tests.String() + `"nop",{` + parts.String() + `"#f":5}],null],"done",null],"listDefs":{}}`
}

// RANDOM gives both its ends, and a shuffle each part once before any
// again; the same seed gives the same, another does not.
func TestRandomRules(t *testing.T) {
	seen := map[string]bool{}
	for seed := range uint64(40) {
		rolls := draws(t, inkRolls, seed)
		if len(rolls) != 12 || !slices.Equal(rolls, draws(t, inkRolls, seed)) {
			t.Fatalf("seed %d: %q", seed, rolls)
		}
		for _, r := range rolls {
			seen[r] = true
		}
		parts := draws(t, inkShuffle(), seed)
		for turn := range slices.Chunk(parts, 4) {
			if turn = slices.Sorted(slices.Values(turn)); !slices.Equal(turn, []string{"xa", "xb", "xc", "xd"}) {
				t.Errorf("seed %d: a turn of the shuffle shows %q", seed, turn)
			}
		}
	}
	if len(seen) != 6 || !seen["1"] || !seen["6"] {
		t.Errorf("rolls %v", seen)
	}
	if slices.Equal(draws(t, inkRolls, 1), draws(t, inkRolls, 2)) || slices.Equal(draws(t, inkShuffle(), 1), draws(t, inkShuffle(), 2)) {
		t.Error("two seeds give the same")
	}
	// SEED_RANDOM sets the same seed.
	set := strings.Replace(inkRolls, `[[["ev"`, `[["ev",5,"srnd","pop","/ev",["ev"`, 1)
	if a, b := draws(t, set, 9), draws(t, inkRolls, 5); !slices.Equal(a, b) {
		t.Errorf("seeded %q, want %q", a, b)
	}
}

// A play with no random numbers is saved as before them, and one saved
// before them is still read.
func TestRandomSaved(t *testing.T) {
	p := prog(t, inkRolls)
	s, err := New(p)
	if err != nil {
		t.Fatal(err)
	}
	old := s.State()
	if bytes.Contains(old, []byte(`"seed"`)) || bytes.Contains(old, []byte(`"random"`)) {
		t.Errorf("saved %s", old)
	}
	if _, err := Restore(p, old); err != nil {
		t.Error(err)
	}
}

func TestRandomErrors(t *testing.T) {
	for _, expr := range []string{`6,1,"rnd"`, `-2147483648,2147483647,"rnd"`, `1.5,2,"rnd"`, `"str","^a","/str","srnd"`, `1,0,"seq"`, `"rnd"`} {
		s, err := New(prog(t, `{"inkVersion":21,"root":["ev",`+expr+`,"out","/ev","done",null],"listDefs":{}}`))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.Continue(); err == nil || s.Ended() != EndError {
			t.Errorf("%s: %v", expr, err)
		}
	}
}
