package dexvm_test

import (
	"errors"
	"math"
	"strconv"
	"testing"

	"github.com/robdevops/storyengine/internal/dex"
	"github.com/robdevops/storyengine/internal/dex/dextest"
	"github.com/robdevops/storyengine/internal/dexvm"
)

const glow = "Lgarden/Glow;"

// dim is a fake app's method dim(int n): it reads $glow, a whole number,
// moves it by n, less the further it is from 40, and writes it back:
// x = glow-40, f = 1-|x*2/80|; glow += floor(n*f) if n*x > 0, else
// ceil(n*f).
func dim(f *dextest.File) uint16 {
	vars := f.MethodSig(glow, "getVariables", "Ljava/util/HashMap;")
	get := f.MethodSig("Ljava/util/Map;", "get", "Ljava/lang/Object;", "Ljava/lang/Object;")
	put := f.MethodSig("Ljava/util/HashMap;", "put", "Ljava/lang/Object;", "Ljava/lang/Object;", "Ljava/lang/Object;")
	parse := f.MethodSig("Ljava/lang/Integer;", "parseInt", "I", "Ljava/lang/String;")
	abs := f.MethodSig("Ljava/lang/Math;", "abs", "D", "D")
	floor := f.MethodSig("Ljava/lang/Math;", "floor", "D", "D")
	ceil := f.MethodSig("Ljava/lang/Math;", "ceil", "D", "D")
	str := f.MethodSig("Ljava/lang/String;", "valueOf", "Ljava/lang/String;", "I")
	high := func(x float64) uint16 { return uint16(math.Float64bits(x) >> 48) }
	m := f.MethodSig(glow, "dim", "V", "I")
	head := dextest.Join(
		dextest.Invoke(vars, 10), dextest.MoveResult(0),
		dextest.ConstString(1, f.Str("$glow")),
		dextest.Invoke(get, 0, 1), dextest.MoveResult(2),
		dextest.Op2(0x1f, 2, f.Type("Ljava/lang/String;")),
		dextest.InvokeStatic(parse, 2), dextest.MoveResultValue(2),
		dextest.Op2(0xd8, 3, 2|uint16(uint8(0xd8))<<8),          // add-int/lit8 v3, v2, -40
		dextest.Op(0x83, 4|3<<4),                                // int-to-double v4, v3
		dextest.Op2(0x19, 6, high(2)), dextest.Op(0xcd, 4|6<<4), // * 2.0
		dextest.Op2(0x19, 6, high(80)), dextest.Op(0xce, 4|6<<4), // / 80.0
		dextest.InvokeStatic(abs, 4, 5), dextest.Op(0x0b, 4),
		dextest.Op2(0x19, 6, high(1)), dextest.Op(0xcc, 6|4<<4), // f = 1.0 - it
		dextest.Binop(0x92, 8, 11, 3),                       // n*x
		dextest.Op(0x83, 4|11<<4), dextest.Op(0xcd, 4|6<<4), // n*f
	)
	down := dextest.Join(dextest.InvokeStatic(floor, 4, 5), dextest.Op(0x0b, 4))
	up := dextest.Join(dextest.InvokeStatic(ceil, 4, 5), dextest.Op(0x0b, 4))
	tail := dextest.Join(
		dextest.Op(0x8a, 4|4<<4), dextest.Op(0xb0, 2|4<<4), // glow += (int) it
		dextest.InvokeStatic(str, 2), dextest.MoveResult(3),
		dextest.Invoke(put, 0, 1, 3),
		dextest.ReturnVoid(),
	)
	code := dextest.Join(head,
		dextest.Op2(0x3d, 8, uint16(2+len(down)+1)), // if-lez: to up
		down, dextest.Goto(int8(1+len(up))), up, tail)
	f.CodeOf(m, 12, 2, code...)
	return m
}

// want is dim's rule in Go.
func want(g, n int) int {
	x := g - 40
	fr := 1 - math.Abs(float64(x)*2/80)
	if n*x > 0 {
		return g + int(math.Floor(float64(n)*fr))
	}
	return g + int(math.Ceil(float64(n)*fr))
}

// load is the program of the method of class cls named name in b.
func load(t *testing.T, b []byte, name string) (*dexvm.Program, error) {
	t.Helper()
	d, err := dex.Read(b)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range d.Methods() {
		if m.Name == name {
			return dexvm.Load(d, m)
		}
	}
	t.Fatalf("no method %s", name)
	return nil, nil
}

// TestRun: a method's arithmetic on a story variable, with its branches,
// floating point and library calls, gives what the same rule in Go
// does, and writes the variable back once it ends.
func TestRun(t *testing.T) {
	var f dextest.File
	dim(&f)
	p, err := load(t, f.Bytes(), "dim")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range [][2]int{{40, 10}, {40, -10}, {51, 10}, {61, -10}, {12, -30}, {90, 20}, {0, 0}, {75, -100}} {
		vars := map[string]string{"$glow": strconv.Itoa(c[0])}
		_, err := p.Run(dexvm.Host{
			Get: func(k string) (string, bool) { v, ok := vars[k]; return v, ok },
			Set: func(k, v string) { vars[k] = v },
		}, c[1])
		if err != nil {
			t.Fatalf("%v: %v", c, err)
		}
		if got := vars["$glow"]; got != strconv.Itoa(want(c[0], c[1])) {
			t.Errorf("glow %d, n %d: %s, want %d", c[0], c[1], got, want(c[0], c[1]))
		}
	}
	// $glow not set: the app's code would throw; the run fails and
	// writes nothing.
	wrote := false
	if _, err := p.Run(dexvm.Host{Get: func(string) (string, bool) { return "", false }, Set: func(string, string) { wrote = true }}, 5); !errors.Is(err, dexvm.ErrRun) || wrote {
		t.Errorf("unset: %v, wrote %v", err, wrote)
	}
}

// TestRefused: a method that calls one of the app's own, or does what a
// run doesn't know, isn't loaded; one that fails partway, after a
// write, writes nothing; one that loops forever stops.
func TestRefused(t *testing.T) {
	var f dextest.File
	wave := f.MethodSig(glow, "wave", "V")
	f.CodeOf(f.MethodSig(glow, "calls", "V"), 2, 1, dextest.Join(dextest.Invoke(wave, 1), dextest.ReturnVoid())...)
	f.CodeOf(f.MethodSig(glow, "makes", "V"), 2, 1, dextest.Join(dextest.Op2(0x22, 0, f.Type(glow)), dextest.ReturnVoid())...)
	vars := f.MethodSig(glow, "getVariables", "Ljava/util/Map;")
	put := f.MethodSig("Ljava/util/Map;", "put", "Ljava/lang/Object;", "Ljava/lang/Object;", "Ljava/lang/Object;")
	f.CodeOf(f.MethodSig(glow, "halves", "V", "I"), 6, 2, dextest.Join(
		dextest.Invoke(vars, 4), dextest.MoveResult(0),
		dextest.ConstString(1, f.Str("$glow")), dextest.ConstString(2, f.Str("7")),
		dextest.Invoke(put, 0, 1, 2),
		dextest.Const4(3, 0),
		dextest.Binop(0x93, 3, 5, 3), // div-int by 0
		dextest.ReturnVoid())...)
	f.CodeOf(f.MethodSig(glow, "spins", "V"), 1, 1, dextest.Goto(0)...)
	b := f.Bytes()
	for _, name := range []string{"calls", "makes"} {
		if _, err := load(t, b, name); !errors.Is(err, dexvm.ErrRun) {
			t.Errorf("%s: %v", name, err)
		}
	}
	p, err := load(t, b, "halves")
	if err != nil {
		t.Fatal(err)
	}
	wrote := false
	if _, err := p.Run(dexvm.Host{Set: func(string, string) { wrote = true }}, 4); !errors.Is(err, dexvm.ErrRun) || wrote {
		t.Errorf("halves: %v, wrote %v", err, wrote)
	}
	p, err = load(t, b, "spins")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Run(dexvm.Host{}); !errors.Is(err, dexvm.ErrRun) {
		t.Errorf("spins: %v", err)
	}
}

// TestChooser: a method that picks one of two Integers by a variable,
// with "1" in any case, returns it, and Consts lists both.
func TestChooser(t *testing.T) {
	var f dextest.File
	getVar := f.MethodSig("Lgarden/Story;", "getVariable", "Ljava/lang/Object;", "Ljava/lang/String;")
	inst := f.MethodSig("Lgarden/Story;", "getInstance", "Lgarden/Story;")
	eq := f.MethodSig("Ljava/lang/String;", "equalsIgnoreCase", "Z", "Ljava/lang/String;")
	box := f.MethodSig("Ljava/lang/Integer;", "valueOf", "Ljava/lang/Integer;", "I")
	pick := f.MethodSig(glow, "pick", "Ljava/lang/Integer;")
	f.CodeOf(pick, 4, 1, dextest.Join(
		dextest.InvokeStatic(inst), dextest.MoveResult(0),
		dextest.ConstString(1, f.Str("$won")),
		dextest.Invoke(getVar, 0, 1), dextest.MoveResult(1),
		dextest.ConstString(2, f.Str("1")),
		dextest.Invoke(eq, 1, 2), dextest.MoveResultValue(2),
		dextest.IfEqz(2, 10),
		[]uint16{0x14 | 2<<8, 0x0001, 0x7f02}, // const v2, 0x7f020001
		dextest.InvokeStatic(box, 2), dextest.MoveResult(2), dextest.ReturnObject(2),
		[]uint16{0x14 | 2<<8, 0x0002, 0x7f02},
		dextest.InvokeStatic(box, 2), dextest.MoveResult(2), dextest.ReturnObject(2),
	)...)
	p, err := load(t, f.Bytes(), "pick")
	if err != nil {
		t.Fatal(err)
	}
	for won, id := range map[string]int64{"1": 0x7f020001, "0": 0x7f020002} {
		got, err := p.Run(dexvm.Host{Get: func(k string) (string, bool) { return won, k == "$won" }})
		if err != nil || got != id {
			t.Errorf("won %s: %v, %v", won, got, err)
		}
	}
	if c := p.Consts(); len(c) != 2 || c[0] != 0x7f020001 || c[1] != 0x7f020002 {
		t.Errorf("consts %x", c)
	}
}

// FuzzRun: no code, however damaged, makes loading or running it panic.
func FuzzRun(f *testing.F) {
	var g dextest.File
	dim(&g)
	f.Add(g.Bytes())
	f.Fuzz(func(t *testing.T, b []byte) {
		d, err := dex.Read(b)
		if err != nil {
			return
		}
		for _, m := range d.Methods() {
			if p, err := dexvm.Load(d, m); err == nil {
				p.Run(dexvm.Host{Get: func(string) (string, bool) { return "7", true }, Set: func(string, string) {}}, 3)
				p.Consts()
			}
		}
	})
}

// TestStaticHash: a static method, whose arguments have no "this" before
// them, runs with them; String.hashCode is Java's.
func TestStaticHash(t *testing.T) {
	var f dextest.File
	hash := f.MethodSig("Ljava/lang/String;", "hashCode", "I")
	m := f.MethodSig(glow, "number", "I", "Ljava/lang/String;")
	f.CodeOf(m, 2, 1, dextest.Join(dextest.Invoke(hash, 1), dextest.MoveResultValue(0), dextest.Op(0x0f, 0))...)
	p, err := load(t, f.Bytes(), "number")
	if err != nil {
		t.Fatal(err)
	}
	for s, want := range map[string]int64{"Bob": 66965, "": 0, "é": 233, "Alice and Bob walk in the garden": javaHash("Alice and Bob walk in the garden")} {
		got, err := p.Run(dexvm.Host{}, s)
		if err != nil || got != want {
			t.Errorf("%q: %v %v, want %d", s, got, err, want)
		}
	}
}

// javaHash is Java's String.hashCode of an ASCII s.
func javaHash(s string) int64 {
	h := int32(0)
	for _, c := range []byte(s) {
		h = 31*h + int32(c)
	}
	return int64(h)
}
