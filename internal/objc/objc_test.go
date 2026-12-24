package objc_test

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/objc"
	"github.com/robdevops/storyengine/internal/objc/objctest"
)

// lamp is an app with one class, whose methods are those the tests run.
func lamp() *objctest.File {
	var f objctest.File
	// light becomes light + the number given, as a number
	f.Method("Lamp", "glow:", "v24@0:8q16").Move(19, 2).Send("vars").Call("_objc_retainAutoreleasedReturnValue").Move(20, 0).
		Str(2, "$light").Send("objectForKey:").Send("integerValue").Op(0x8b130002). // add x2, x0, x19
		Move(0, 20).Send("numberWithInteger:").Move(2, 0).Str(3, "$light").Move(0, 20).Send("setObject:forKeyedSubscript:").Ret()
	f.Method("Lamp", "face", "@16@0:8").Send("vars").Str(2, "$won").Send("objectForKey:").Str(2, "1").Send("isEqual:").
		Zero(0, 3).Str(0, "a.png").Ret().Str(0, "b.png").Ret()
	f.Method("Lamp", "wave", "v16@0:8").Send("waveTo:").Ret()
	f.Method("Lamp", "own", "@16@0:8").Send("vars").Ret()
	return &f
}

// method is the method name of f.
func method(t testing.TB, f *objctest.File, name string) *objc.Method {
	t.Helper()
	got, err := objc.Read(f.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(got.Methods, func(m *objc.Method) bool { return m.Name == name })
	if i < 0 {
		t.Fatalf("no method %s", name)
	}
	return got.Methods[i]
}

func hostOf(vars map[string]string) objc.Host {
	return objc.Host{
		Get: func(k string) (string, bool) { v, ok := vars[k]; return v, ok },
		Set: func(k, v string) { vars[k] = v },
	}
}

// TestRun: a method that changes a variable changes it, one that
// chooses by a variable gives its choice, and one that sends a message
// not known fails and changes nothing.
func TestRun(t *testing.T) {
	f := lamp()
	vars := map[string]string{"$light": "5"}
	glow := method(t, f, "glow:")
	if s := glow.Shape(); s != "vq" || glow.Class != "Lamp" {
		t.Errorf("%s of shape %q", glow.Class, s)
	}
	for _, n := range []int64{3, -10} {
		if r, err := glow.Run(hostOf(vars), n); r != nil || err != nil {
			t.Fatal(r, err)
		}
	}
	if vars["$light"] != "-2" {
		t.Errorf("light %s", vars["$light"])
	}
	if _, err := glow.Run(hostOf(vars)); !errors.Is(err, objc.ErrRun) {
		t.Errorf("run without its number: %v", err)
	}
	face := method(t, f, "face")
	for won, want := range map[string]string{"1": "a.png", "0": "b.png", "": "b.png"} {
		vars := map[string]string{"$won": won}
		if won == "" {
			vars = nil
		}
		if r, err := face.Run(hostOf(vars)); r != want || err != nil {
			t.Errorf("won %q: %v, %v, want %s", won, r, err, want)
		}
	}
	strs, sels := face.Refs()
	if !slices.Equal(strs, []string{"$won", "1", "a.png", "b.png"}) || !slices.Equal(sels, []string{"vars", "objectForKey:", "isEqual:"}) {
		t.Errorf("refs %q %q", strs, sels)
	}
	if err := face.Check(); err != nil {
		t.Error(err)
	}
	wave := method(t, f, "wave")
	if err := wave.Check(); !errors.Is(err, objc.ErrRun) {
		t.Errorf("check of a message not known: %v", err)
	}
	if _, err := wave.Run(hostOf(nil)); !errors.Is(err, objc.ErrRun) {
		t.Errorf("run of a message not known: %v", err)
	}
	if r, err := method(t, f, "own").Run(hostOf(nil)); r != nil || err == nil {
		t.Errorf("an object it knows nothing of given as %v", r)
	}
}

// TestSums: the instructions of arithmetic, of whole numbers and
// fractions, and of choosing by a comparison, each run on 20 and 6, in
// registers 2 and 3.
func TestSums(t *testing.T) {
	for _, c := range []struct {
		name string
		want int64
		ops  []uint32
	}{
		{"mul", 400, []uint32{0x9b027c40}},
		{"madd", 126, []uint32{0xaa0303f3, 0x9b024c60}},               // 6*20 + 6
		{"sdiv, msub", 2, []uint32{0x9ac30c40, 0x9b038800}},           // 20 % 6
		{"and", 4, []uint32{0x92400840}},                              // 20 & 7
		{"orr", 28, []uint32{0xb27d0040}},                             // 20 | 8
		{"eor", 18, []uint32{0xca030040}},                             // 20 ^ 6
		{"lsl", 160, []uint32{0xd37df040}},                            // 20 << 3
		{"lsr", 10, []uint32{0xd341fc40}},                             // 20 >> 1
		{"asr", -10, []uint32{0xcb0203e2, 0x9341fc40}},                // -20 >> 1
		{"sub", 14, []uint32{0xcb030040}},                             // 20 - 6
		{"stp, ldp", 6, []uint32{0xa93f0fe2, 0xa97f0be3, 0xaa0203e0}}, // the two swapped
		{"str, ldr", 20, []uint32{0xf90007e2, 0xf94007e0}},
		{"movn", -1, []uint32{0x92800000}},
		{"cset gt", 1, []uint32{0xf100145f, 0x9a9fd7e0}},                                               // 20 > 5
		{"cneg le", 20, []uint32{0xf100005f, 0xda82c440}},                                              // 20 > 0
		{"csel lt", 6, []uint32{0xf100145f, 0x9a83b040}},                                               // 20 not < 5
		{"csinc lt", 7, []uint32{0xf100145f, 0x9a83b440}},                                              // so 6 + 1
		{"floor", 9, []uint32{0x9e620040, 0x1e6c1002, 0x1e620800, 0x1e623800, 0x1e654000, 0x9e780000}}, // 20 * 0.5 - 0.5
		{"ceil", 10, []uint32{0x9e620040, 0x1e6c1002, 0x1e620800, 0x1e623800, 0x1e64c000, 0x9e780000}},
		{"fdiv, fneg, fabs", 40, []uint32{0x9e620040, 0x1e6c1002, 0x1e621800, 0x1e614000, 0x1e60c000, 0x9e780000}}, // |-(20 / 0.5)|
	} {
		var f objctest.File
		f.Method("Sum", "of:and:", "q32@0:8q16q24").Op(c.ops...).Ret()
		if r, err := method(t, &f, "of:and:").Run(objc.Host{}, 20, 6); r != c.want || err != nil {
			t.Errorf("%s: %v, %v, want %d", c.name, r, err, c.want)
		}
	}
}

// TestSends: the messages a method sends, what each is sent to and
// given.
func TestSends(t *testing.T) {
	var f objctest.File
	f.Method("Row", "show:", "v24@0:8@16").Move(19, 0).Move(0, 2).Str(2, "showpic").Send("isEqualToString:").Move(0, 19).Send("face").Move(2, 0).
		Move(0, 21).Send("imageNamed:").Call("_objc_retain").Move(2, 0).Move(0, 19).Send("setImage:").Ret()
	var got []string
	for _, s := range method(t, &f, "show:").Sends() {
		got = append(got, strings.Join([]string{s.Sel + s.Func, fmt.Sprint(s.Own), fmt.Sprint(s.From), fmt.Sprint(s.Arg), s.Str[0]}, " "))
	}
	want := []string{"isEqualToString: false -1 -1 showpic", "face true -1 -1 ", "imageNamed: false -1 1 ", "setImage: true -1 2 "}
	if !slices.Equal(got, want) {
		t.Errorf("got %q\nwant %q", got, want)
	}
}

// TestRunText: a method given strings gives one it makes of them; one
// that takes a number, or another count of them, isn't run.
func TestRunText(t *testing.T) {
	var f objctest.File
	f.Method("Names", "nameOf:in:", "@32@0:8@16@24").Move(19, 2).Move(20, 3).Move(0, 19).Str(2, "me").Send("isEqualToString:").
		Zero(0, 3).Move(0, 20).Ret().Move(0, 19).Ret()
	m := method(t, &f, "nameOf:in:")
	for in, want := range map[string]string{"bob": "bob", "me": "en"} {
		if r, err := m.RunText(objc.Host{}, in, "en"); r != want || err != nil {
			t.Errorf("%s: %v, %v, want %s", in, r, err, want)
		}
	}
	if _, err := m.RunText(objc.Host{}, "bob"); !errors.Is(err, objc.ErrRun) {
		t.Errorf("run without the second: %v", err)
	}
	if _, err := m.Run(objc.Host{}, 1, 2); !errors.Is(err, objc.ErrRun) {
		t.Errorf("run with numbers: %v", err)
	}
	if _, err := method(t, lamp(), "glow:").RunText(objc.Host{}, "3"); !errors.Is(err, objc.ErrRun) {
		t.Errorf("a string for a number: %v", err)
	}
}

// TestBlocks: a function of no class whose address a method takes is
// one of the blocks, once, and the messages it sends are read.
func TestBlocks(t *testing.T) {
	f := lamp()
	c, at := f.Block()
	c.Str(2, "sound").Send("objectForKey:").Send("boolValue").Ret()
	unused, _ := f.Block()
	unused.Ret()
	f.Method("Lamp", "start", "v16@0:8").Address(9, at).Send("each:").Address(10, at).Send("each:").Ret()
	got, err := objc.Read(f.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	bs := got.Blocks()
	if len(bs) != 1 || bs[0].At != at {
		t.Fatalf("blocks %+v", bs)
	}
	if s := bs[0].Sends(); len(s) != 2 || s[0].Str[0] != "sound" || s[1].Sel != "boolValue" || s[1].From != 0 {
		t.Errorf("sends %+v", s)
	}
}

// TestReadNone: a file encrypted, or no executable, has no classes.
func TestReadNone(t *testing.T) {
	f := lamp()
	f.Encrypted = true
	for name, b := range map[string][]byte{"encrypted": f.Bytes(), "text": []byte("Alice"), "none": nil} {
		if _, err := objc.Read(b); err == nil {
			t.Errorf("%s: read", name)
		}
	}
}

// FuzzRead: no executable, however damaged, makes reading it, or running
// its methods, panic.
func FuzzRead(f *testing.F) {
	f.Add(lamp().Bytes())
	f.Fuzz(func(t *testing.T, b []byte) {
		got, err := objc.Read(b)
		if err != nil {
			return
		}
		for _, m := range got.Blocks()[:min(len(got.Blocks()), 20)] {
			m.Sends()
		}
		for _, m := range got.Methods[:min(len(got.Methods), 20)] {
			m.Sends()
			m.Refs()
			vars := map[string]string{"$light": "1", "$won": "1"}
			was := maps.Clone(vars)
			var args []int64
			for range max(0, len(strings.TrimSuffix(m.Shape(), "?"))-1) {
				args = append(args, 3)
			}
			if _, err := m.Run(hostOf(vars), args...); err != nil && !maps.Equal(vars, was) {
				t.Error("a run that failed changed a variable")
			}
		}
	})
}
