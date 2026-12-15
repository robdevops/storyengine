package dex_test

import (
	"encoding/binary"
	"runtime"
	"slices"
	"testing"

	"github.com/robdevops/storyengine/internal/dex"
	"github.com/robdevops/storyengine/internal/dex/dextest"
)

// sample is a dex file of one class: a method that greets Alice, fills
// a String[] of two names, and branches forward and back.
func sample() []byte {
	var f dextest.File
	arr := f.Type("[Ljava/lang/String;")
	greet := f.Method("Lgarden/Talk;", "greet")
	f.Code("Lgarden/Talk;", "run", dextest.Join(
		dextest.ConstString(1, f.Str("Alice")),
		dextest.ConstString(2, f.Str("héllo ☕")),
		dextest.Invoke(greet, 0, 1, 2),
		dextest.Const4(3, 2),
		dextest.NewArray(4, 3, arr),
		dextest.Const4(5, 1),
		dextest.ConstString(1, f.Str("Bob")),
		dextest.AputObject(1, 4, 5),
		dextest.Const4(5, 0),
		dextest.ConstString(1, f.Str("Alice")),
		dextest.AputObject(1, 4, 5),
		dextest.MoveResult(2),
		dextest.Invoke(greet, 0, 1, 2),
		dextest.IfEqz(1, 3),
		dextest.IfNez(2, -2),
		[]uint16{0x32 | 0x21<<8, 0xfffc}, // if-eq v1, v2, back 4
		dextest.ReturnVoid(),
	)...)
	return f.Bytes()
}

// TestCode: a method's constants, the strings passed to each call, the
// String[] arrays it fills, a packed-switch's cases, and where each
// if-test branches to are read.
func TestCode(t *testing.T) {
	f, err := dex.Read(sample())
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(f.Strings(), "héllo ☕") {
		t.Errorf("strings %q", f.Strings())
	}
	ms := f.Methods()
	if len(ms) != 1 || ms[0].Class != "Lgarden/Talk;" || ms[0].Name != "run" {
		t.Fatalf("methods %+v", ms)
	}
	c, err := f.Code(ms[0])
	if err != nil {
		t.Fatal(err)
	}
	var calls [][]string
	var to [][2]uint32
	for _, o := range c.Ops {
		if o.Op >= 0x32 && o.Op <= 0x3d {
			to = append(to, [2]uint32{o.At, o.To})
		}
		if o.Call != "" {
			if o.Call != "Lgarden/Talk;->greet" {
				t.Errorf("call %q", o.Call)
			}
			calls = append(calls, o.Args)
		}
	}
	if len(calls) != 2 || !slices.Equal(calls[0], []string{"", "Alice", "héllo ☕"}) || !slices.Equal(calls[1], []string{"", "Alice", ""}) {
		t.Errorf("calls %q", calls)
	}
	if len(c.Arrays) != 1 || !slices.Equal(c.Arrays[0], []string{"Alice", "Bob"}) {
		t.Errorf("arrays %q", c.Arrays)
	}
	if len(to) != 3 || to[0][1] != to[0][0]+3 || to[1][1] != to[0][0] || to[2][1] != to[2][0]-4 {
		t.Errorf("branches %v", to)
	}
}

// TestBounded: what the reader makes of a file is bounded by its size:
// classes that share one class's list of methods add no more methods
// than the file names, and arrays no more places than the code can fill.
func TestBounded(t *testing.T) {
	var f dextest.File
	f.Code("Lgarden/Talk;", "run", dextest.ReturnVoid()...)
	b := f.Bytes()
	data := len(b) // a list of 1000 methods, each said to have code
	b = append(b, 0, 0, 0xe8, 0x07, 0)
	for range 1000 {
		b = append(b, 0, 1, 0x70)
	}
	for len(b)%4 != 0 {
		b = append(b, 0)
	}
	binary.LittleEndian.PutUint32(b[0x60:], 1000) // 1000 classes, each with that list
	binary.LittleEndian.PutUint32(b[0x64:], uint32(len(b)))
	for range 1000 {
		def := make([]byte, 32)
		binary.LittleEndian.PutUint32(def[24:], uint32(data))
		b = append(b, def...)
	}
	d, err := dex.Read(b)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(d.Methods()); n > 1 {
		t.Errorf("%d methods", n)
	}

	f = dextest.File{}
	arr := f.Type("[Ljava/lang/String;")
	code := dextest.Const16(0, 4096)
	for len(code) < 10000 {
		code = append(code, dextest.NewArray(1, 0, arr)...)
	}
	f.Code("Lgarden/Talk;", "run", code...)
	d, _ = dex.Read(f.Bytes())
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	d.Code(d.Methods()[0])
	runtime.ReadMemStats(&after)
	if n := after.TotalAlloc - before.TotalAlloc; n > 16<<20 {
		t.Errorf("%d MB allocated", n>>20)
	}
}

// FuzzDex: no file, however damaged, makes the reader panic.
func FuzzDex(f *testing.F) {
	f.Add(sample())
	f.Add([]byte("dex\n035\x00"))
	var g dextest.File // branches only, to anywhere
	g.Code("Lgarden/Talk;", "run", dextest.Join(dextest.IfEqz(0, -32768), dextest.IfNez(1, 32767), dextest.Goto(-1))...)
	f.Add(g.Bytes())
	f.Fuzz(func(t *testing.T, b []byte) {
		d, err := dex.Read(b)
		if err != nil {
			return
		}
		d.Strings()
		for _, m := range d.Methods() {
			d.Code(m)
		}
	})
}
