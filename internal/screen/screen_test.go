package screen

import (
	"testing"

	"github.com/robdevops/storyengine/internal/dex"
	"github.com/robdevops/storyengine/internal/dex/dextest"
)

// asm writes a method's code with labels: emit adds instructions, label
// marks where the next goes, and a branch's target is patched once all
// are written.
type asm struct {
	code   []uint16
	labels map[string]int
	fixes  []fix
}

type fix struct {
	at    int
	label string
}

func (a *asm) emit(ins ...[]uint16) {
	for _, i := range ins {
		a.code = append(a.code, i...)
	}
}

func (a *asm) label(l string) {
	if a.labels == nil {
		a.labels = map[string]int{}
	}
	a.labels[l] = len(a.code)
}

// jump emits branch ins, which goes to label l.
func (a *asm) jump(l string, ins []uint16) {
	a.fixes = append(a.fixes, fix{len(a.code), l})
	a.emit(ins)
}

func (a *asm) done() []uint16 {
	for _, f := range a.fixes {
		off := a.labels[f.label] - f.at
		switch op := byte(a.code[f.at]); {
		case op == 0x28:
			a.code[f.at] = 0x28 | uint16(uint8(int8(off)))<<8
		case op == 0x2b || op == 0x2c:
			a.code[f.at+1], a.code[f.at+2] = uint16(uint32(off)), uint16(uint32(off)>>16)
		default:
			a.code[f.at+1] = uint16(int16(off))
		}
	}
	return a.code
}

// javaHash is String.hashCode, as the tests' switches key on it.
func hashOf(s string) int32 { return int32(javaHash(s)) }

// The test's resources: Alice's and Bob's markers' views, and pictures.
const (
	viewBase  = 0x7f0a0001
	viewAlice = 0x7f0a0002
	viewBob   = 0x7f0a0003
	picBase   = 0x7f020001
	picShed   = 0x7f020002
	picPond   = 0x7f020003
	picAlice  = 0x7f020010
)

// planCode is a map screen's code. onCreate shows the base. onResume
// reads $alice, and shows the picture named "plan_alice_" and her place,
// by getIdentifier, by way of a HashMap; then switches on
// "$bob".hashCode(), checked with equals, for his marker, the switch's
// register used again for a second switch on a constant; and if a call
// it can't tell returns nonzero, it finishes. extra, if set, is code
// before onResume's return.
func planCode(extra func(f *dextest.File, a *asm)) []byte {
	var f dextest.File
	const plan = "Lgarden/Plan;"
	str := "Ljava/lang/String;"
	get := f.MethodSig("Lgarden/Engine;", "get", str, str)
	unknown := f.MethodSig("Lgarden/Engine;", "busy", "I")
	find := f.MethodSig(plan, "findViewById", "Landroid/view/View;", "I")
	setImg := f.MethodSig("Landroid/widget/ImageView;", "setImageResource", "V", "I")
	hash := f.MethodSig(str, "hashCode", "I")
	equals := f.MethodSig(str, "equals", "Z", "Ljava/lang/Object;")
	sbInit := f.MethodSig("Ljava/lang/StringBuilder;", "<init>", "V", str)
	app := f.MethodSig("Ljava/lang/StringBuilder;", "append", "Ljava/lang/StringBuilder;", str)
	toStr := f.MethodSig("Ljava/lang/StringBuilder;", "toString", str)
	res := f.MethodSig(plan, "getResources", "Landroid/content/res/Resources;")
	ident := f.MethodSig("Landroid/content/res/Resources;", "getIdentifier", "I", str, str, str)
	put := f.MethodSig("Ljava/util/HashMap;", "put", "Ljava/lang/Object;", "Ljava/lang/Object;", "Ljava/lang/Object;")
	hget := f.MethodSig("Ljava/util/HashMap;", "get", "Ljava/lang/Object;", "Ljava/lang/Object;")
	finish := f.MethodSig(plan, "finish", "V")
	content := f.MethodSig(plan, "setContentView", "V", "I")

	var c asm // onCreate(Bundle): v0-v3, this v4, the bundle v5
	c.emit(dextest.Const(0, 0x7f030001), dextest.Invoke(content, 4, 0),
		dextest.Const(0, viewBase), dextest.Invoke(find, 4, 0), dextest.MoveResult(0),
		dextest.Const(1, picBase), dextest.Invoke(setImg, 0, 1), dextest.ReturnVoid())
	f.CodeOf(f.MethodSig(plan, "onCreate", "V", "Landroid/os/Bundle;"), 6, 2, c.done()...)

	var a asm // onResume: v0-v7, this v8
	// Alice: a HashMap from her place to its name's end.
	a.emit(dextest.Op2(0x22, 5, f.Type("Ljava/util/HashMap;")))
	for _, kv := range [][2]string{{"shed", "shed"}, {"pond", "pond"}} {
		a.emit(dextest.ConstString(6, f.Str(kv[0])), dextest.ConstString(7, f.Str(kv[1])), dextest.Invoke(put, 5, 6, 7))
	}
	a.emit(dextest.ConstString(0, f.Str("$alice")), dextest.InvokeStatic(get, 0), dextest.MoveResult(0),
		dextest.Invoke(hget, 5, 0), dextest.MoveResult(0),
		dextest.Op2(0x22, 1, f.Type("Ljava/lang/StringBuilder;")), dextest.ConstString(2, f.Str("plan_alice_")),
		dextest.Invoke(sbInit, 1, 2), dextest.Invoke(app, 1, 0), dextest.Invoke(toStr, 1), dextest.MoveResult(1),
		dextest.Invoke(res, 8), dextest.MoveResult(2), dextest.ConstString(3, f.Str("drawable")), dextest.ConstString(4, f.Str("garden")),
		[]uint16{0x6e | 4<<12, ident, 2 | 1<<4 | 3<<8 | 4<<12}, // getIdentifier(v1, v3, v4) on v2
		dextest.MoveResultValue(1), dextest.Const(2, viewAlice), dextest.Invoke(find, 8, 2), dextest.MoveResult(2), dextest.Invoke(setImg, 2, 1))
	// Bob: switch on his place's hash, checked with equals.
	a.emit(dextest.ConstString(0, f.Str("$bob")), dextest.InvokeStatic(get, 0), dextest.MoveResult(0),
		dextest.Invoke(hash, 0), dextest.MoveResultValue(1), dextest.Const4(2, -1))
	a.jump("bobPayload", dextest.Switch(true, 1, 0))
	a.label("bobSwitch")
	a.jump("bobPick", dextest.Goto(0))
	a.label("shed")
	a.emit(dextest.ConstString(3, f.Str("shed")), dextest.Invoke(equals, 0, 3), dextest.MoveResultValue(3))
	a.jump("bobPick", dextest.IfEqz(3, 0))
	a.emit(dextest.Const4(2, 0))
	a.jump("bobPick", dextest.Goto(0))
	a.label("pond")
	a.emit(dextest.ConstString(3, f.Str("pond")), dextest.Invoke(equals, 0, 3), dextest.MoveResultValue(3))
	a.jump("bobPick", dextest.IfEqz(3, 0))
	a.emit(dextest.Const4(2, 1))
	a.label("bobPick")
	// The switch's register, v1, used again: a packed switch on v2.
	a.emit(dextest.Const(3, 0))
	a.emit([]uint16{0x01 | 1<<8 | 2<<12}) // move v1, v2
	a.jump("pickPayload", dextest.Switch(false, 1, 0))
	a.jump("setBob", dextest.Goto(0))
	a.label("pickShed")
	a.emit(dextest.Const(3, picShed))
	a.jump("setBob", dextest.Goto(0))
	a.label("pickPond")
	a.emit(dextest.Const(3, picPond))
	a.label("setBob")
	a.emit(dextest.Const(2, viewBob), dextest.Invoke(find, 8, 2), dextest.MoveResult(2), dextest.Invoke(setImg, 2, 3))
	// A call it can't tell: if it says so, the screen closes.
	a.emit(dextest.InvokeStatic(unknown), dextest.MoveResultValue(0))
	a.jump("end", dextest.IfEqz(0, 0))
	a.emit(dextest.Invoke(finish, 8), dextest.ReturnVoid())
	a.label("end")
	if extra != nil {
		extra(&f, &a)
	}
	a.emit(dextest.ReturnVoid())
	// The payloads, after the code, each from its switch.
	if len(a.code)%2 != 0 {
		a.emit([]uint16{0})
	}
	sw := a.fixes[0].at
	a.label("bobPayload")
	keys := []int32{hashOf("shed"), hashOf("pond")}
	to := []int32{int32(a.labels["shed"] - sw), int32(a.labels["pond"] - sw)}
	if keys[0] > keys[1] {
		keys[0], keys[1], to[0], to[1] = keys[1], keys[0], to[1], to[0]
	}
	a.emit(dextest.SwitchPayload(true, keys, to))
	var sw2 int
	for _, fx := range a.fixes {
		if fx.label == "pickPayload" {
			sw2 = fx.at
		}
	}
	a.label("pickPayload")
	a.emit(dextest.SwitchPayload(false, []int32{0}, []int32{int32(a.labels["pickShed"] - sw2), int32(a.labels["pickPond"] - sw2)}))
	f.CodeOf(f.Method(plan, "onResume"), 9, 1, a.done()...)
	return f.Bytes()
}

// planScreen is the screen of planCode(extra), loaded.
func planScreen(t *testing.T, extra func(f *dextest.File, a *asm)) *Screen {
	t.Helper()
	f, err := dex.Read(planCode(extra))
	if err != nil {
		t.Fatal(err)
	}
	c := Read(f)
	if id, ok := c.ContentView("Lgarden/Plan;"); !ok || id != 0x7f030001 {
		t.Errorf("content view %#x %v", id, ok)
	}
	return c.Load("Lgarden/Plan;")
}

// ids is the app's pictures by name.
func ids(typ, name string) uint32 {
	if typ != "drawable" {
		return 0
	}
	return map[string]uint32{"plan_alice_shed": picAlice, "plan_alice_pond": picAlice + 1}[name]
}

// TestRun: the screen's run on the story's variables: the base, from no
// variable; Alice's marker by her place, through a HashMap, a
// StringBuilder and getIdentifier; Bob's by a switch on his place's
// hash and equals, then a second switch on the same register; a place
// with no picture none; the way that closes the screen dropped.
func TestRun(t *testing.T) {
	s := planScreen(t, nil)
	if got := s.Reads(); len(got) != 2 || got[0] != "alice" || got[1] != "bob" {
		t.Fatalf("reads %q", got)
	}
	bits := []string{"alice", "bob"}
	for _, c := range []struct {
		alice, bob       string
		alicePic, bobPic uint32
	}{
		{"shed", "pond", picAlice, picPond},
		{"pond", "shed", picAlice + 1, picShed},
		{"gate", "gate", 0, 0},
		{"", "", 0, 0},
	} {
		vars := map[string]Var{}
		if c.alice != "" {
			vars["alice"] = Var{Set: true, Str: c.alice}
		}
		if c.bob != "" {
			vars["bob"] = Var{Set: true, Str: c.bob}
		}
		fx, err := s.Run(Input{Vars: vars, Bits: bits, ID: ids})
		if c.bob == "" { // Bob not set: null.hashCode() ends the way, and the run
			if err != ErrRun {
				t.Errorf("Bob null: %v", err)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%+v: %v", c, err)
		}
		base, al, bo := fx.Views[viewBase], fx.Views[viewAlice], fx.Views[viewBob]
		if base == nil || base.Pic != picBase || base.PicTaint != 0 {
			t.Errorf("%+v: the base %+v", c, base)
		}
		if al == nil || !al.Img || al.Pic != c.alicePic || al.PicTaint != 1 {
			t.Errorf("%+v: Alice %+v", c, al)
		}
		if bo == nil || !bo.Img || bo.Pic != c.bobPic || bo.PicTaint&2 == 0 || bo.PicTaint&1 != 0 {
			t.Errorf("%+v: Bob %+v", c, bo)
		}
	}
}

// TestRunLimits: a loop past the steps allowed, and more ways than
// allowed, end the run.
func TestRunLimits(t *testing.T) {
	loop := planScreen(t, func(_ *dextest.File, a *asm) {
		a.label("loop")
		a.jump("loop", dextest.Goto(0))
	})
	vars := map[string]Var{"alice": {Set: true, Str: "shed"}, "bob": {Set: true, Str: "shed"}}
	if _, err := loop.Run(Input{Vars: vars, Bits: []string{"alice", "bob"}}); err != ErrRun {
		t.Errorf("a loop: %v", err)
	}
	ways := planScreen(t, func(f *dextest.File, a *asm) {
		unknown := f.MethodSig("Lgarden/Engine;", "busy", "I")
		for i := range 8 { // 2 to the 8th ways
			a.emit(dextest.InvokeStatic(unknown), dextest.MoveResultValue(0))
			l := string(rune('a' + i))
			a.jump(l, dextest.IfEqz(0, 0))
			a.label(l)
		}
		a.emit(dextest.InvokeStatic(unknown), dextest.MoveResultValue(0))
		a.jump("never", dextest.IfEqz(0, 0))
		a.emit(dextest.Op(0x27, 0)) // throw
		a.label("never")
		a.emit(dextest.Op(0x27, 0))
	})
	if _, err := ways.Run(Input{Vars: vars, Bits: []string{"alice", "bob"}}); err != ErrRun {
		t.Errorf("too many ways: %v", err)
	}
}

// FuzzRun: no code, however damaged, makes the screen's reader or run
// panic.
func FuzzRun(f *testing.F) {
	f.Add(planCode(nil))
	f.Fuzz(func(t *testing.T, b []byte) {
		df, err := dex.Read(b)
		if err != nil {
			return
		}
		c := Read(df)
		c.Openers()
		c.ContentView("Lgarden/Plan;")
		c.Until("Lgarden/Plan;", []uint32{viewBob})
		s := c.Load("Lgarden/Plan;")
		s.Reads()
		s.Run(Input{Vars: map[string]Var{"alice": {Set: true, Str: "shed"}}, Bits: []string{"alice", "bob"}, ID: ids})
	})
}

// TestParams: a descriptor's parameters, a damaged one's as far as they
// go.
func TestParams(t *testing.T) {
	for proto, want := range map[string]int{"(I[[Ljava/lang/String;J)V": 3, "([": 0, "(Lgarden": 0, "()V": 0} {
		if got := params(proto); len(got) != want {
			t.Errorf("%q: %q", proto, got)
		}
	}
}
