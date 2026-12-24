package machocode

import (
	"slices"
	"testing"

	"github.com/robdevops/storyengine/internal/machocode/machtest"
)

// caseNames are an enum's: short and long names, and one of 15 bytes.
var caseNames = []string{"alice", "bob", "a_basket_of_apples", "fifteen_letters", "bob_and_alice_are_late"}

func find(t *testing.T, fs []Func, at uint64) Func {
	t.Helper()
	i := slices.IndexFunc(fs, func(f Func) bool { return f.At == at })
	if i < 0 {
		t.Fatalf("no function at %x", at)
	}
	return fs[i]
}

// TestRead: a function that gives an enum's names, one that passes its
// argument on to it, a table from strings to cases, and a branch on
// whether two strings are the same.
func TestRead(t *testing.T) {
	var f machtest.File
	enum := f.Enum(caseNames...)
	look := f.Lookup(enum)
	table := f.Func()
	table.Entry(0, "al", 0).Entry(1, "bo", 1).Entry(2, "a_long_word_for_two", 4).Ret()
	same := f.Func()
	same.Str(0, "$late").Keep(0).Str(2, "yes").Call(enum).Unless(4)
	then := same.PC()
	same.Num(0, 4).Call(look).Jump(4)
	other := same.PC()
	same.Num(0, 2).Call(look).Jump(1).Ret()
	fs, err := Read(f.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if got := find(t, fs, enum).Cases; !slices.Equal(got, caseNames) {
		t.Errorf("cases %q", got)
	}
	l := find(t, fs, look)
	if l.Cases != nil || len(l.Ops) != 1 || l.Ops[0].Call != enum || !l.Ops[0].Pass || l.Ops[0].Num != -1 {
		t.Errorf("a look up %+v", l)
	}
	var sets []Op
	for _, o := range find(t, fs, table.At).Ops {
		if o.Set {
			sets = append(sets, Op{Str: o.Str, Num: o.Num})
		}
	}
	if want := []Op{{Str: "al"}, {Str: "bo", Num: 1}, {Str: "a_long_word_for_two", Num: 4}}; !slices.Equal(sets, want) {
		t.Errorf("a table %+v", sets)
	}
	s := find(t, fs, same.At)
	i := slices.IndexFunc(s.Ops, func(o Op) bool { return o.Then != 0 })
	if i < 0 || s.Ops[i].Str != "yes" || s.Ops[i].Then != then || s.Ops[i].Else != other {
		t.Fatalf("a comparison %+v, not to %x and %x", s.Ops, then, other)
	}
	for at, want := range map[uint64]int{then: 4, other: 2} {
		if p := s.Path(at); len(p) != 1 || p[0].Call != look || p[0].Num != want {
			t.Errorf("the path from %x: %+v", at, p)
		}
	}
	if !slices.ContainsFunc(s.Ops, func(o Op) bool { return o.Str == "$late" }) {
		t.Error("a short string stored isn't found")
	}

	f.Encrypted = true
	if fs, err := Read(f.Bytes()); err == nil {
		t.Errorf("encrypted: %d functions", len(fs))
	}
}

// TestBitmask: the numbers an orr holds.
func TestBitmask(t *testing.T) {
	for w, want := range map[uint32]uint64{
		0xb2410000: 1 << 63, 0xb2400000: 1, 0xb27f0000: 2, 0xb2400400: 3,
		0xb200f000: 0x5555555555555555, 0xb2001c00: 0x000000ff000000ff, 0xb201f000: 0xaaaaaaaaaaaaaaaa,
	} {
		if got := bitmask(w); got != want {
			t.Errorf("%x: %x, not %x", w, got, want)
		}
	}
}

// FuzzRead: no executable, however damaged, makes reading it panic.
func FuzzRead(f *testing.F) {
	var x machtest.File
	look := x.Lookup(x.Enum(caseNames...))
	x.Func().Entry(0, "al", 0).Str(2, "yes").Call(look).Unless(2).Ret()
	f.Add(x.Bytes())
	f.Fuzz(func(t *testing.T, b []byte) {
		fs, _ := Read(b)
		for _, fn := range fs {
			for _, o := range fn.Ops {
				fn.Path(o.Then)
			}
		}
	})
}

// TestStoredTwice: strings stored one after another in the same place
// are each found once, and none is made of parts of two.
func TestStoredTwice(t *testing.T) {
	var f machtest.File
	f.Func().Str(0, "Gate").Keep(0).Str(0, "Wood").Keep(0).Str(0, "Hillside").Keep(0).Ret()
	fs, err := Read(f.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, o := range fs[0].Ops {
		got = append(got, o.Str)
	}
	if want := []string{"Gate", "Wood", "Hillside"}; !slices.Equal(got, want) {
		t.Errorf("%q", got)
	}
}

// TestOnly32: a file for 32-bit processors only is told by its header,
// alone or in one of several; one with 64-bit code too, encrypted or
// not, is none, nor is what is no executable or is cut short.
func TestOnly32(t *testing.T) {
	var f machtest.File
	f.Func().Ret()
	arm64 := f.Bytes()
	f.Encrypted = true
	locked := f.Bytes()
	arm := machtest.Only32()
	if _, err := Read(machtest.Fat(arm, arm64)); err != nil {
		t.Errorf("both kinds: not read: %v", err)
	}
	fat64 := append([]byte{0xca, 0xfe, 0xba, 0xbf, 0, 0, 0, 1, 1, 0, 0, 12}, make([]byte, 28)...)
	fat32 := append([]byte{0xca, 0xfe, 0xba, 0xbf, 0, 0, 0, 1, 0, 0, 0, 12}, make([]byte, 28)...)
	for name, c := range map[string]struct {
		b    []byte
		want bool
	}{
		"32-bit":              {arm, true},
		"32-bit, one of one":  {machtest.Fat(arm), true},
		"two of 32 bits":      {machtest.Fat(arm, arm), true},
		"64-bit":              {arm64, false},
		"encrypted":           {locked, false},
		"both":                {machtest.Fat(arm, arm64), false},
		"both, 64-bit first":  {machtest.Fat(arm64, arm), false},
		"both, encrypted":     {machtest.Fat(arm, locked), false},
		"long header, 64-bit": {fat64, false},
		"long header, 32-bit": {fat32, true},
		"none":                {nil, false},
		"text":                {[]byte("Alice and Bob"), false},
		"of none":             {machtest.Fat(), false},
		"cut short":           {machtest.Fat(arm)[:20], false},
	} {
		if got := Only32(c.b[:min(len(c.b), HeadSize)]); got != c.want {
			t.Errorf("%s: %t", name, got)
		}
	}
}
