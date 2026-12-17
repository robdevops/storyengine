package dex_test

import (
	"encoding/binary"
	"math"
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

// TestRefs: a method's descriptor, an invoke's, the field an op reads,
// and a method's code as it is, its registers and arguments with it.
func TestRefs(t *testing.T) {
	var f dextest.File
	x := f.Field("Lgarden/Talk;", "name", "Ljava/lang/String;")
	say := f.MethodSig("Lgarden/Talk;", "say", "V", "I", "Ljava/lang/String;")
	m := f.MethodSig("Lgarden/Talk;", "run", "Z", "I")
	code := dextest.Join(dextest.IgetObject(0, 2, x), dextest.Invoke(say, 2, 3, 0), dextest.ReturnVoid())
	f.CodeOf(m, 4, 2, code...)
	d, err := dex.Read(f.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	ms := d.Methods()
	if len(ms) != 1 || ms[0].Sig != "(I)Z" {
		t.Fatalf("methods %+v", ms)
	}
	c, err := d.Code(ms[0])
	if err != nil || c.Ops[0].Field != "Lgarden/Talk;->name:Ljava/lang/String;" || c.Ops[1].Call != "Lgarden/Talk;->say" || c.Ops[1].Sig != "(ILjava/lang/String;)V" {
		t.Errorf("ops %+v, %v", c.Ops, err)
	}
	regs, ins, units, err := d.Units(ms[0])
	if err != nil || regs != 4 || ins != 2 || !slices.Equal(units, code) {
		t.Errorf("units %d %d %x, %v", regs, ins, units, err)
	}
	if name, sig := d.MethodRef(uint32(say)); name != "Lgarden/Talk;->say" || sig != "(ILjava/lang/String;)V" {
		t.Errorf("ref %q %q", name, sig)
	}
	if d.FieldRef(99) != "" || d.Type(99) != "" {
		t.Error("a reference past the file's")
	}
}

// TestNumbers: the numbers consts load and moves move, a /lit8 or
// /lit16 op's literal, the number an if-test compares with, and a
// packed and a sparse switch's cases are read.
func TestNumbers(t *testing.T) {
	var f dextest.File
	f.Code("Lgarden/Count;", "run", dextest.Join(
		dextest.Const16(1, 300),                  // 0
		dextest.Const4(2, -2),                    // 2
		[]uint16{0x01 | 0x23<<8},                 // 3: move v3, v2
		[]uint16{0xda | 4<<8, 1 | 14<<8},         // 4: mul-int/lit8 v4, v1, 14
		[]uint16{0xd0 | 0x15<<8, 60},             // 6: add-int/lit16 v5, v1, 60
		[]uint16{0x32 | 0x15<<8, 4},              // 8: if-eq v5, v1, +4
		[]uint16{0x2b | 1<<8, 7, 0},              // 10: packed-switch v1, +7
		[]uint16{0x2c | 2<<8, 12, 0},             // 13: sparse-switch v2, +12
		dextest.ReturnVoid(),                     // 16
		[]uint16{0x100, 2, 7, 0, 2, 0, 5, 0},     // 17: packed: 7 → 12, 8 → 15
		[]uint16{0x200, 1, 0xffff, 0xffff, 2, 0}, // 25: sparse: -1 → 15
	)...)
	file, err := dex.Read(f.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	c, err := file.Code(file.Methods()[0])
	if err != nil {
		t.Fatal(err)
	}
	var lits []int64
	for _, o := range c.Ops {
		if o.HasLit {
			lits = append(lits, o.Lit)
		}
	}
	if want := []int64{300, -2, -2, 14, 60, 300}; !slices.Equal(lits, want) {
		t.Errorf("numbers %v, want %v", lits, want)
	}
	byAt := map[uint32]dex.Op{}
	for _, o := range c.Ops {
		byAt[o.At] = o
	}
	if o := byAt[8]; o.A != 5 || o.To != 12 {
		t.Errorf("if-eq: A %d, to %d", o.A, o.To)
	}
	if o := byAt[10]; o.A != 1 || o.Cases[7] != 12 || o.Cases[8] != 15 || len(o.Cases) != 2 {
		t.Errorf("packed-switch: A %d, cases %v", o.A, o.Cases)
	}
	if o := byAt[13]; o.A != 2 || o.Cases[-1] != 15 || len(o.Cases) != 1 {
		t.Errorf("sparse-switch: A %d, cases %v", o.A, o.Cases)
	}
}

// TestBoxed: an invoke's arguments carry the numbers they hold, a
// const's and an Integer.valueOf's of one, as a map's put is given them.
func TestBoxed(t *testing.T) {
	var f dextest.File
	valueOf := f.MethodSig("Ljava/lang/Integer;", "valueOf", "Ljava/lang/Integer;", "I")
	put := f.MethodSig("Ljava/util/HashMap;", "put", "Ljava/lang/Object;", "Ljava/lang/Object;", "Ljava/lang/Object;")
	f.Code("Lgarden/Faces;", "<init>", dextest.Join(
		dextest.ConstString(1, f.Str("alice")),
		dextest.Const(2, 0x7f020001),
		dextest.InvokeStatic(valueOf, 2),
		dextest.MoveResult(3),
		dextest.Invoke(put, 0, 1, 3),
		dextest.Const4(4, -1),
		dextest.Invoke(put, 0, 1, 4),
		[]uint16{0x15 | 5<<8, 0x7f03}, // const/high16 v5, 0x7f030000
		dextest.InvokeStatic(valueOf, 5),
		dextest.MoveResult(6),
		dextest.Invoke(put, 0, 1, 6),
		dextest.ReturnVoid(),
	)...)
	file, err := dex.Read(f.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	c, err := file.Code(file.Methods()[0])
	if err != nil {
		t.Fatal(err)
	}
	var got [][3]any
	for _, o := range c.Ops {
		if o.Call == "Ljava/util/HashMap;->put" {
			got = append(got, [3]any{o.Args[1], o.Nums[2], o.HasNum[2]})
		}
	}
	if want := [][3]any{{"alice", int64(0x7f020001), true}, {"alice", int64(-1), true}, {"alice", int64(0x7f030000), true}}; !slices.Equal(got, want) {
		t.Errorf("puts %v, want %v", got, want)
	}
}

// TestWideAndArith: a const-wide's 64 bits are read, as a double's, and
// the registers of a move, a conversion and an arithmetic op, and a
// goto's target.
func TestWideAndArith(t *testing.T) {
	var f dextest.File
	f.Code("LA;", "m", dextest.Join(
		dextest.ConstWide(2, 1.5),              // 0
		[]uint16{0x18 | 4<<8, 0, 0, 0, 0x4010}, // 2: const-wide v4, 4.0
		dextest.Op12(0x83, 6, 1),               // 7: int-to-double v6, v1
		dextest.Op12(0xcb, 6, 2),               // 8: add-double/2addr v6, v2
		dextest.Binop(0xad, 8, 6, 4),           // 9: mul-double v8, v6, v4
		[]uint16{0x05 | 10<<8, 8},              // 11: move-wide/from16 v10, v8
		dextest.Goto(2),                        // 13: goto 15
		dextest.ReturnVoid(),                   // 14
		dextest.ReturnVoid(),                   // 15
	)...)
	file, err := dex.Read(f.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	c, err := file.Code(file.Methods()[0])
	if err != nil {
		t.Fatal(err)
	}
	byAt := map[uint32]dex.Op{}
	for _, o := range c.Ops {
		byAt[o.At] = o
	}
	if o := byAt[0]; !o.HasWide || math.Float64frombits(o.Wide) != 1.5 || o.A != 2 {
		t.Errorf("const-wide/high16: %+v", o)
	}
	if o := byAt[2]; !o.HasWide || math.Float64frombits(o.Wide) != 4 || o.A != 4 {
		t.Errorf("const-wide: %+v", o)
	}
	for at, want := range map[uint32][3]uint32{7: {6, 1, 0}, 8: {6, 2, 0}, 9: {8, 6, 4}, 11: {10, 8, 0}} {
		if o := byAt[at]; [3]uint32{o.A, o.B, o.C} != want {
			t.Errorf("at %d: %d %d %d, want %v", at, o.A, o.B, o.C, want)
		}
	}
	if o := byAt[13]; o.To != 15 {
		t.Errorf("goto to %d", o.To)
	}
}
