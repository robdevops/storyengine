package clrvm_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/clr/clrtest"
	"github.com/robdevops/storyengine/internal/clrvm"
)

const (
	corlib = "mscorlib"
	engine = "Engine.Core"
)

var (
	sysObject     = &clrtest.Ext{Asm: corlib, Namespace: "System", Name: "Object"}
	sysEnum       = &clrtest.Ext{Asm: corlib, Namespace: "System", Name: "Enum"}
	sysString     = &clrtest.Ext{Asm: corlib, Namespace: "System", Name: "String"}
	sysEnumerator = &clrtest.Ext{Asm: corlib, Namespace: "System.Collections", Name: "IEnumerator"}
	sysList       = &clrtest.Ext{Asm: corlib, Namespace: "System.Collections.Generic", Name: "List`1"}
	sysEnumOf     = &clrtest.Ext{Asm: corlib, Namespace: "System.Collections.Generic", Name: "IEnumerator`1"}
	behaviour     = &clrtest.Ext{Asm: engine, Namespace: "Engine", Name: "Behaviour"}
	wait          = &clrtest.Ext{Asm: engine, Namespace: "Engine", Name: "Wait"}
	colour        = &clrtest.Ext{Asm: engine, Namespace: "Engine", Name: "Colour"}
	clock         = &clrtest.Ext{Asm: engine, Namespace: "Engine", Name: "Clock"}
)

var (
	obj    = clrtest.Class(sysObject)
	str    = clrtest.String
	i4     = clrtest.I4
	void   = clrtest.Void
	ienum  = clrtest.Class(sysEnumerator)
	ldarg0 = uint16(0x02)
	ldarg1 = uint16(0x03)
	ldnull = uint16(0x14)
	dup    = uint16(0x25)
	pop    = uint16(0x26)
	ret    = uint16(0x2a)
	stloc0 = uint16(0x0a)
	ldloc0 = uint16(0x06)
	ceq    = uint16(0xfe01)
)

const (
	opBr     = 0x38
	opBrtrue = 0x3a
	opBeq    = 0x3b
	opBneUn  = 0x40
)

// Method flags.
const (
	public   = 0x0006
	static   = 0x0010
	virtual  = 0x0040 | 0x0080 // virtual, hide-by-sig
	newslot  = 0x0100
	abstract = 0x0400
	ctorFl   = 0x1886
)

// tale is a made-up game's scripts: a chat between Alice and Bob told by
// a coroutine, its iterator written as the Mono compiler writes them; a
// static class of lines set by its static constructor; a teller with an
// override; and methods for each instruction and failure.
type tale struct {
	asm   *clr.Assembly
	types map[string]*clr.Type
}

func (tl *tale) method(typ, name string) *clr.Method {
	return tl.types[typ].Method(name)
}

func build(t *testing.T) *tale {
	t.Helper()
	mood := &clrtest.Type{Namespace: "Tale", Name: "Mood", Flags: clr.TypeSealed | 1, Base: clrtest.Ptr(clrtest.Class(sysEnum)),
		Fields: []*clrtest.Field{{Name: "value__", Flags: 0x606, Type: i4}}}
	chat := &clrtest.Type{Namespace: "Tale", Name: "Chat", Flags: 1, Base: clrtest.Ptr(clrtest.Class(behaviour))}
	iter := &clrtest.Type{Name: "<Script>c__Iterator0", Flags: 0x100103, Outer: chat, Base: clrtest.Ptr(obj)}
	lines := &clrtest.Type{Namespace: "Tale", Name: "Lines", Flags: 0x181, Base: clrtest.Ptr(obj)}
	teller := &clrtest.Type{Namespace: "Tale", Name: "Teller", Flags: clr.TypeAbstract | 1, Base: clrtest.Ptr(obj)}
	bob := &clrtest.Type{Namespace: "Tale", Name: "BobTeller", Flags: 1, Base: clrtest.Ptr(clrtest.Class(teller))}
	alice := &clrtest.Type{Namespace: "Tale", Name: "AliceChat", Flags: 1, Base: clrtest.Ptr(clrtest.Class(chat))}
	tests := &clrtest.Type{Namespace: "Tale", Name: "Tests", Flags: 0x181, Base: clrtest.Ptr(obj)}

	chatT, iterT, linesT, tellerT := clrtest.Class(chat), clrtest.Class(iter), clrtest.Class(lines), clrtest.Class(teller)
	chat.Fields = []*clrtest.Field{
		{Name: "answer", Flags: 4, Type: i4},
		{Name: "mood", Flags: 1, Type: clrtest.ValueType(mood)},
		{Name: "tint", Flags: 1, Type: clrtest.ValueType(colour)},
	}
	say := clrtest.Call(chatT, "Say", false, void, str)
	chat.Methods = []*clrtest.Method{
		{Name: "Say", Flags: public, Ret: void, Args: []clrtest.T{str}, Code: []clrtest.Ins{clrtest.Ret}},
		{Name: "Script", Flags: 1, Ret: ienum, Code: newCode().
			tok(clrtest.Newobj(iterT)).op(dup).op(ldarg0).tok(clrtest.Stfld(iterT, "$this", chatT)).op(ret).done()},
		{Name: "Pick", Flags: public | virtual | newslot, Ret: void, Args: []clrtest.T{i4}, Code: newCode().
			op(ldarg0).ldc(1).tok(clrtest.Stfld(chatT, "answer", i4)).op(ret).done()},
		{Name: ".ctor", Flags: ctorFl, Ret: void, Code: newCode().
			op(ldarg0).tok(clrtest.Call(clrtest.Class(behaviour), ".ctor", false, void)).op(ret).done()},
	}
	alice.Methods = []*clrtest.Method{
		{Name: "Pick", Flags: public | virtual, Ret: void, Args: []clrtest.T{i4}, Code: newCode().
			op(ldarg0).op(ldarg1).tok(clrtest.Stfld(chatT, "answer", i4)).op(ret).done()},
		{Name: ".ctor", Flags: ctorFl, Ret: void, Code: newCode().op(ldarg0).tok(clrtest.Call(chatT, ".ctor", false, void)).op(ret).done()},
	}
	// MoveNext: say a line and yield; then, on Alice's answer, Bob's
	// reply, and yield a wait; then end.
	this := func(c *code) *code { return c.op(ldarg0).tok(clrtest.Ldfld(iterT, "$this", chatT)) }
	mn := newCode().
		op(ldarg0).tok(clrtest.Ldfld(iterT, "$PC", i4)).op(stloc0).
		op(ldarg0).ldc(-1).tok(clrtest.Stfld(iterT, "$PC", i4)).
		op(ldloc0).sw("start", "answered", "end").br(opBr, "end").
		label("start")
	this(mn).tok(clrtest.Ldstr("Hello, Bob")).tok(say).
		op(ldarg0).op(ldnull).tok(clrtest.Stfld(iterT, "$current", obj)).
		op(ldarg0).ldc(1).tok(clrtest.Stfld(iterT, "$PC", i4)).ldc(1).op(ret).
		label("answered")
	this(mn).tok(clrtest.Ldfld(chatT, "answer", i4)).ldc(2).br(opBneUn, "other")
	this(mn).tok(clrtest.Ldstr("Bob waves")).tok(say).br(opBr, "after").label("other")
	this(mn).tok(clrtest.Ldstr("Bob nods")).tok(say).label("after").
		op(ldarg0).ldcR4(1.5).tok(clrtest.Newobj(clrtest.Class(wait), clrtest.R4)).tok(clrtest.Stfld(iterT, "$current", obj)).
		op(ldarg0).ldc(2).tok(clrtest.Stfld(iterT, "$PC", i4)).ldc(1).op(ret).
		label("end").ldc(0).op(ret)
	iter.Fields = []*clrtest.Field{
		{Name: "$this", Flags: 3, Type: chatT},
		{Name: "$current", Flags: 3, Type: obj},
		{Name: "$PC", Flags: 3, Type: i4},
	}
	iter.Methods = []*clrtest.Method{
		{Name: ".ctor", Flags: ctorFl, Ret: void, Code: newCode().
			op(ldarg0).tok(clrtest.Call(obj, ".ctor", false, void)).op(ret).done()},
		{Name: "MoveNext", Flags: public | virtual | newslot | 0x20, Ret: clrtest.Bool, Fat: true, Code: mn.done()},
		// The generic interface's Current gives the chat, not $current,
		// so that a test can tell which of the two a call ran.
		{Name: "System.Collections.Generic.IEnumerator<object>.get_Current", Flags: 1 | virtual | newslot | 0x20, Ret: obj, Code: newCode().
			op(ldarg0).tok(clrtest.Ldfld(iterT, "$this", chatT)).op(ret).done()},
		{Name: "System.Collections.IEnumerator.get_Current", Flags: 1 | virtual | newslot | 0x20, Ret: obj, Code: newCode().
			op(ldarg0).tok(clrtest.Ldfld(iterT, "$current", obj)).op(ret).done()},
	}
	lines.Fields = []*clrtest.Field{{Name: "Greeting", Flags: public | 0x10, Type: str}, {Name: "Count", Flags: public | 0x10, Type: i4}}
	lines.Methods = []*clrtest.Method{
		{Name: ".cctor", Flags: 0x1891, Ret: void, Code: newCode().
			tok(clrtest.Ldstr("Hi, Alice")).tok(clrtest.Stsfld(linesT, "Greeting", str)).
			tok(clrtest.Call(clrtest.Class(clock), "Tick", true, void)).op(ret).done()},
		{Name: "Get", Flags: public | static, Ret: str, Code: newCode().
			tok(clrtest.Ldsfld(linesT, "Greeting", str)).op(ret).done()},
	}
	teller.Methods = []*clrtest.Method{
		{Name: "Tell", Flags: public | virtual | newslot | abstract, Ret: str},
		{Name: ".ctor", Flags: ctorFl, Ret: void, Code: newCode().op(ldarg0).tok(clrtest.Call(obj, ".ctor", false, void)).op(ret).done()},
	}
	bob.Methods = []*clrtest.Method{
		{Name: "Tell", Flags: public | virtual, Ret: str, Code: newCode().tok(clrtest.Ldstr("Bob tells a tale")).op(ret).done()},
		{Name: ".ctor", Flags: ctorFl, Ret: void, Code: newCode().op(ldarg0).tok(clrtest.Call(tellerT, ".ctor", false, void)).op(ret).done()},
	}
	m := func(name string, ret clrtest.T, args []clrtest.T, c *code) *clrtest.Method {
		return &clrtest.Method{Name: name, Flags: public | static, Ret: ret, Args: args, Fat: true, Code: c.done()}
	}
	listT := clrtest.Generic(sysList, chatT)
	ienumOf := clrtest.Generic(sysEnumOf, obj)
	tests.Methods = []*clrtest.Method{
		m("Choose", void, []clrtest.T{chatT, i4}, newCode().op(ldarg0).op(ldarg1).tok(clrtest.Callvirt(chatT, "Pick", void, i4)).op(ret)),
		m("Tell", str, []clrtest.T{tellerT}, newCode().op(ldarg0).tok(clrtest.Callvirt(tellerT, "Tell", str)).op(ret)),
		m("Drive", obj, []clrtest.T{ienum}, newCode().
			op(ldarg0).tok(clrtest.Callvirt(ienum, "MoveNext", clrtest.Bool)).op(pop).
			op(ldarg0).tok(clrtest.Callvirt(ienum, "get_Current", obj)).op(ret)),
		m("DriveOf", obj, []clrtest.T{ienumOf}, newCode().
			op(ldarg0).tok(clrtest.Callvirt(ienumOf, "get_Current", clrtest.Var(0))).op(ret)),
		m("Huge", void, nil, newCode().tok(clrtest.Ldstr("Hello, Bob")).typeDef(0x8d, 3).op(pop).op(ret)),
		m("Join", str, nil, newCode().ldc(3).typeDef(0x8d, 3).
			op(dup).ldc(0).tok(clrtest.Ldstr("Alice")).op(0xa2).
			op(dup).ldc(1).tok(clrtest.Ldstr(" and ")).op(0xa2).
			op(dup).ldc(2).tok(clrtest.Ldstr("Bob")).op(0xa2).
			tok(clrtest.Call(clrtest.Class(sysString), "Concat", true, str, clrtest.Array(str))).op(ret)),
		m("IsEmpty", clrtest.Bool, []clrtest.T{str}, newCode().
			op(ldarg0).tok(clrtest.Ldsfld(clrtest.Class(sysString), "Empty", str)).op(ceq).op(ret)),
		m("Which", str, []clrtest.T{i4}, newCode().op(ldarg1-1).sw("a", "b").
			tok(clrtest.Ldstr("neither")).op(ret).
			label("a").tok(clrtest.Ldstr("Alice")).op(ret).
			label("b").tok(clrtest.Ldstr("Bob")).op(ret)),
		m("Known", clrtest.Bool, []clrtest.T{obj}, newCode().op(ldarg0).br(opBrtrue, "yes").ldc(0).op(ret).label("yes").ldc(1).op(ret)),
		m("Same", clrtest.Bool, []clrtest.T{i4, i4}, newCode().op(ldarg0).op(ldarg1).br(opBeq, "yes").ldc(0).op(ret).label("yes").ldc(1).op(ret)),
		m("Gather", obj, nil, newCode().tok(clrtest.Newobj(listT)).
			op(dup).op(ldnull).tok(clrtest.Callvirt(listT, "Add", void, clrtest.Var(0))).
			op(dup).tok(clrtest.Newobj(clrtest.Class(alice))).tok(clrtest.Callvirt(listT, "Add", void, clrtest.Var(0))).op(ret)),
		m("Spoil", void, []clrtest.T{chatT}, newCode().
			op(ldarg0).ldc(7).tok(clrtest.Stfld(chatT, "answer", i4)).
			ldc(5).tok(clrtest.Stsfld(linesT, "Count", i4)).
			op(ldarg0).tok(clrtest.Callvirt(chatT, "Vanish", void)).op(ret)),
		m("Mood", i4, []clrtest.T{chatT}, newCode().op(ldarg0).tok(clrtest.Ldfld(chatT, "mood", clrtest.ValueType(mood))).op(ret)),
		m("Tint", obj, []clrtest.T{chatT}, newCode().op(ldarg0).tok(clrtest.Ldfld(chatT, "tint", clrtest.ValueType(colour))).op(ret)),
		m("Loop", void, nil, newCode().label("top").br(opBr, "top")),
		m("Unset", i4, nil, newCode().op(ldloc0).op(ret)),
		m("SayNull", void, nil, newCode().op(ldnull).tok(clrtest.Ldstr("Hi")).tok(say).op(ret)),
		m("Adds", i4, nil, newCode().ldc(1).ldc(2).op(0x58).op(ret)),
		m("Calls", void, nil, newCode().tok(clrtest.Call(clrtest.Class(clock), "Stop", true, void)).op(ret)),
		m("Count", i4, nil, newCode().tok(clrtest.Ldsfld(linesT, "Count", i4)).op(ret)),
		m("Inside", void, nil, newCode().in(clrtest.Op(0x38, 1, 0, 0, 0), 5).ldc(1000).op(pop).op(ret)),
		m("Float", void, nil, newCode().ldcR4(0.25).tok(clrtest.Call(clrtest.Class(clock), "Set", true, void, clrtest.R4)).op(ret)),
	}
	a := clrtest.Asm{Name: "Tale", Types: []*clrtest.Type{mood, chat, iter, lines, teller, bob, alice, tests}}
	asm, err := clr.Read(a.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	tl := &tale{asm: asm, types: map[string]*clr.Type{}}
	for _, ty := range asm.Types {
		tl.types[ty.Name] = ty
	}
	return tl
}

// host is a test host: it keeps the lines said, the clock's ticks and
// lists, and does String's members.
type host struct {
	lines []string
	ticks int
	set   []float32
	lists [][]clrvm.Value
	types [][]*clr.Sig
}

type waitFor struct{ secs float32 }

type list struct{ items []clrvm.Value }

func (h *host) table() *clrvm.Table {
	return &clrvm.Table{
		Methods: map[string]clrvm.Func{
			"Tale.Chat::Say(string)void": func(vm *clrvm.VM, c *clrvm.Call) (clrvm.Value, error) {
				s, _ := c.Args[0].AsString()
				h.lines = append(h.lines, s)
				return clrvm.Null, nil
			},
			"Engine.Behaviour::.ctor()void": func(*clrvm.VM, *clrvm.Call) (clrvm.Value, error) { return clrvm.Null, nil },
			"Engine.Wait::.ctor(float)void": func(vm *clrvm.VM, c *clrvm.Call) (clrvm.Value, error) {
				f, _ := c.Args[0].AsFloat()
				return clrvm.Handle(&waitFor{f}), nil
			},
			"Engine.Clock::Tick()void": func(*clrvm.VM, *clrvm.Call) (clrvm.Value, error) {
				h.ticks++
				return clrvm.Null, nil
			},
			"Engine.Clock::Set(float)void": func(vm *clrvm.VM, c *clrvm.Call) (clrvm.Value, error) {
				f, _ := c.Args[0].AsFloat()
				h.set = append(h.set, f)
				return clrvm.Null, nil
			},
			"Tale.Chat::Vanish()void": func(*clrvm.VM, *clrvm.Call) (clrvm.Value, error) {
				return clrvm.Null, errors.New("Bob is gone")
			},
			"System.String::Concat(string[])string": func(vm *clrvm.VM, c *clrvm.Call) (clrvm.Value, error) {
				var b strings.Builder
				for _, v := range c.Args[0].AsArray().Items {
					s, _ := v.AsString()
					b.WriteString(s)
				}
				return clrvm.String(b.String()), nil
			},
			"System.Collections.Generic.List`1::.ctor()void": func(vm *clrvm.VM, c *clrvm.Call) (clrvm.Value, error) {
				h.types = append(h.types, c.Member.Owner.Args)
				return clrvm.Handle(&list{}), nil
			},
			"System.Collections.Generic.List`1::Add(!0)void": func(vm *clrvm.VM, c *clrvm.Call) (clrvm.Value, error) {
				l := c.This.AsHandle().(*list)
				l.items = append(l.items, c.Args[0])
				return clrvm.Null, nil
			},
		},
		Statics: map[string]clrvm.Value{"System.String::Empty:string": clrvm.String("")},
	}
}

func TestCoroutine(t *testing.T) {
	tl := build(t)
	h := &host{}
	vm := clrvm.New(nil, h.table())
	for _, ty := range tl.asm.Types {
		for _, m := range ty.Methods {
			if m.RVA == 0 || ty.Name == "Tests" {
				continue
			}
			if err := vm.Check(m); err != nil {
				t.Errorf("%s: %v", m, err)
			}
		}
	}
	for _, answer := range []int32{2, 3} {
		h.lines = nil
		chat, err := vm.NewObj(tl.method("Chat", ".ctor"))
		if err != nil {
			t.Fatal(err)
		}
		it, err := vm.Call(tl.method("Chat", "Script"), chat)
		if err != nil {
			t.Fatal(err)
		}
		if self, _ := it.AsObject().Field("$this"); self.AsObject() != chat.AsObject() {
			t.Fatal("the iterator's $this is not the chat")
		}
		mn := it.AsObject().Type().Method("MoveNext")
		var currents []clrvm.Value
		var more []bool
		for range 3 {
			v, err := vm.CallVirt(mn, it)
			if err != nil {
				t.Fatal(err)
			}
			b, ok := v.AsBool()
			if !ok {
				t.Fatalf("MoveNext gave %v", v)
			}
			more = append(more, b)
			cur, _ := it.AsObject().Field("$current")
			currents = append(currents, cur)
			chat.AsObject().SetField("answer", clrvm.Int(answer))
		}
		reply := map[int32]string{2: "Bob waves", 3: "Bob nods"}[answer]
		if want := []string{"Hello, Bob", reply}; !slices.Equal(h.lines, want) {
			t.Errorf("answer %d: lines %q, want %q", answer, h.lines, want)
		}
		if !slices.Equal(more, []bool{true, true, false}) {
			t.Errorf("MoveNext gave %v", more)
		}
		if !currents[0].IsNull() {
			t.Errorf("first yield %v, want null", currents[0])
		}
		if w, ok := currents[1].AsHandle().(*waitFor); !ok || w.secs != 1.5 {
			t.Errorf("second yield %v, want a wait of 1.5", currents[1])
		}
	}
}

func TestInterfaceDispatch(t *testing.T) {
	tl := build(t)
	h := &host{}
	vm := clrvm.New(nil, h.table())
	chat, err := vm.NewObj(tl.method("Chat", ".ctor"))
	if err != nil {
		t.Fatal(err)
	}
	it, err := vm.Call(tl.method("Chat", "Script"), chat)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := vm.Call(tl.method("Tests", "Drive"), it); err != nil {
		t.Fatal(err)
	}
	cur, err := vm.Call(tl.method("Tests", "Drive"), it)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := cur.AsHandle().(*waitFor); !ok {
		t.Errorf("Current through the interface: %v", cur)
	}
	// Through IEnumerator`1<object>, whose get_Current gives !0: the
	// generic interface's explicit implementation, not the other one.
	cur, err = vm.Call(tl.method("Tests", "DriveOf"), it)
	if self, _ := it.AsObject().Field("$this"); err != nil || cur.AsObject() == nil || cur.AsObject() != self.AsObject() {
		t.Errorf("Current through the generic interface: %v, %v", cur, err)
	}
	if want := []string{"Hello, Bob", "Bob nods"}; !slices.Equal(h.lines, want) {
		t.Errorf("lines %q, want %q", h.lines, want)
	}
}

func TestVirtual(t *testing.T) {
	tl := build(t)
	vm := clrvm.New(nil, (&host{}).table())
	for _, c := range []struct {
		typ  string
		pick int32
		want int32
	}{{"Chat", 3, 1}, {"AliceChat", 3, 3}} {
		o, err := vm.New(tl.types[c.typ])
		if err != nil {
			t.Fatal(err)
		}
		if _, err := vm.Call(tl.method("Tests", "Choose"), clrvm.ObjectValue(o), clrvm.Int(c.pick)); err != nil {
			t.Fatal(err)
		}
		if v, _ := o.Field("answer"); v != clrvm.Int(c.want) {
			t.Errorf("%s: answer %v, want %d", c.typ, v, c.want)
		}
	}
	bob, err := vm.NewObj(tl.method("BobTeller", ".ctor"))
	if err != nil {
		t.Fatal(err)
	}
	if v, err := vm.Call(tl.method("Tests", "Tell"), bob); err != nil || v != clrvm.String("Bob tells a tale") {
		t.Errorf("Tell: %v, %v", v, err)
	}
	if v, err := vm.CallVirt(tl.method("Teller", "Tell"), bob); err != nil || v != clrvm.String("Bob tells a tale") {
		t.Errorf("CallVirt Tell: %v, %v", v, err)
	}
	if _, err := vm.Call(tl.method("Teller", "Tell"), bob); !errors.Is(err, clrvm.ErrRun) {
		t.Errorf("an abstract method called: %v", err)
	}
	if _, err := vm.New(tl.types["Teller"]); err == nil {
		t.Error("an abstract type made")
	}
	if _, err := vm.New(tl.types["Mood"]); err == nil {
		t.Error("an enum made as an object")
	}
}

func TestStatics(t *testing.T) {
	tl := build(t)
	h := &host{}
	vm := clrvm.New(nil, h.table())
	for range 2 {
		v, err := vm.Call(tl.method("Lines", "Get"))
		if err != nil || v != clrvm.String("Hi, Alice") {
			t.Fatalf("Get: %v, %v", v, err)
		}
	}
	if v, err := vm.Static(tl.types["Lines"].Field("Greeting")); err != nil || v != clrvm.String("Hi, Alice") {
		t.Errorf("Static: %v, %v", v, err)
	}
	if h.ticks != 1 {
		t.Errorf("the static constructor ran %d times, want 1", h.ticks)
	}
}

func TestNoPartialEffects(t *testing.T) {
	tl := build(t)
	h := &host{}
	vm := clrvm.New(nil, h.table())
	chat, err := vm.New(tl.types["Chat"])
	if err != nil {
		t.Fatal(err)
	}
	chat.SetField("answer", clrvm.Int(2))
	_, err = vm.Call(tl.method("Tests", "Spoil"), clrvm.ObjectValue(chat))
	if !strings.Contains(fmtErr(err), "Bob is gone") {
		t.Fatalf("Spoil: %v", err)
	}
	if v, _ := chat.Field("answer"); v != clrvm.Int(2) {
		t.Errorf("answer %v after a failed run, want 2", v)
	}
	if h.ticks != 1 {
		t.Errorf("%d ticks, want 1", h.ticks)
	}
	v, err := vm.Call(tl.method("Tests", "Count"))
	if err != nil || v != clrvm.Int(0) {
		t.Errorf("Count %v, %v after a failed run, want 0", v, err)
	}
	if h.ticks != 2 {
		t.Errorf("the static constructor ran %d times, want again after the failed run", h.ticks)
	}
}

func fmtErr(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func TestInstructions(t *testing.T) {
	tl := build(t)
	h := &host{}
	vm := clrvm.New(nil, h.table())
	call := func(name string, args ...clrvm.Value) clrvm.Value {
		t.Helper()
		v, err := vm.Call(tl.method("Tests", name), args...)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return v
	}
	if v := call("Join"); v != clrvm.String("Alice and Bob") {
		t.Errorf("Join: %v", v)
	}
	if v := call("IsEmpty", clrvm.String("")); v != clrvm.Int(1) {
		t.Errorf("IsEmpty of empty: %v", v)
	}
	if v := call("IsEmpty", clrvm.String("Bob")); v != clrvm.Int(0) {
		t.Errorf("IsEmpty of Bob: %v", v)
	}
	for n, want := range map[int32]string{0: "Alice", 1: "Bob", 2: "neither", -1: "neither"} {
		if v := call("Which", clrvm.Int(n)); v != clrvm.String(want) {
			t.Errorf("Which(%d): %v, want %s", n, v, want)
		}
	}
	for _, c := range []struct {
		v    clrvm.Value
		want int32
	}{{clrvm.Null, 0}, {clrvm.String(""), 1}, {clrvm.Int(0), 0}, {clrvm.Int(4), 1}, {clrvm.Handle(&list{}), 1}} {
		if v := call("Known", c.v); v != clrvm.Int(c.want) {
			t.Errorf("Known(%v): %v", c.v, v)
		}
	}
	if v := call("Same", clrvm.Int(3), clrvm.Int(3)); v != clrvm.Int(1) {
		t.Errorf("Same(3, 3): %v", v)
	}
	if v := call("Same", clrvm.Int(3), clrvm.Int(4)); v != clrvm.Int(0) {
		t.Errorf("Same(3, 4): %v", v)
	}
	l := call("Gather").AsHandle().(*list)
	if len(l.items) != 2 || !l.items[0].IsNull() || l.items[1].AsObject().Type().Name != "AliceChat" {
		t.Errorf("Gather: %v", l.items)
	}
	if len(h.types) != 1 || len(h.types[0]) != 1 || h.types[0][0].String() != "Tale.Chat" {
		t.Errorf("the list's type arguments: %v", h.types)
	}
	call("Float")
	if !slices.Equal(h.set, []float32{0.25}) {
		t.Errorf("Float: %v", h.set)
	}
	chat, _ := vm.New(tl.types["Chat"])
	if v := call("Mood", clrvm.ObjectValue(chat)); v != clrvm.Int(0) {
		t.Errorf("an enum field's zero value: %v", v)
	}
	if steps := vm.Steps(); steps == 0 {
		t.Error("no steps counted")
	}
}

func TestFailures(t *testing.T) {
	tl := build(t)
	vm := clrvm.New(nil, (&host{}).table())
	vm.MaxSteps = 100
	chat, _ := vm.New(tl.types["Chat"])
	for _, c := range []struct {
		name  string
		args  []clrvm.Value
		check bool // fails Check too
		want  string
	}{
		{"Adds", nil, true, "instruction it doesn't know, add"},
		{"Calls", nil, true, "call it doesn't know, Engine.Clock::Stop()void"},
		{"Inside", nil, true, "branch into no instruction"},
		{"Loop", nil, false, "more than 100 steps"},
		{"Unset", nil, false, "local read before it is set"},
		{"SayNull", nil, false, "on null"},
		{"Tint", []clrvm.Value{clrvm.ObjectValue(chat)}, false, "struct it can't hold"},
		{"Choose", []clrvm.Value{clrvm.Null, clrvm.Int(1)}, false, "on null"},
		{"Choose", []clrvm.Value{clrvm.Int(1)}, false, "arguments"},
		{"Same", []clrvm.Value{clrvm.Int(1), clrvm.String("Bob")}, false, "compared"},
		{"Huge", nil, false, "an array of string items"},
	} {
		m := tl.method("Tests", c.name)
		if err := vm.Check(m); (err != nil) != c.check {
			t.Errorf("%s: Check gave %v", c.name, err)
		}
		_, err := vm.Call(m, c.args...)
		if !errors.Is(err, clrvm.ErrRun) || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want an error with %q", c.name, err, c.want)
		}
	}
	// An instance method called on null fails at once, by Call or
	// CallVirt, even if its body never reads this.
	for _, call := range []func(*clr.Method, ...clrvm.Value) (clrvm.Value, error){vm.Call, vm.CallVirt} {
		if _, err := call(tl.method("Chat", "Say"), clrvm.Null, clrvm.String("Hi")); !errors.Is(err, clrvm.ErrRun) || !strings.Contains(err.Error(), "on null") {
			t.Errorf("Say on null: %v", err)
		}
	}
	// A virtual call with no override and no host fails at run time.
	h := (&host{}).table()
	delete(h.Methods, "Tale.Chat::Vanish()void")
	vm = clrvm.New(nil, h)
	if _, err := vm.Call(tl.method("Tests", "Spoil"), clrvm.ObjectValue(chat)); !errors.Is(err, clrvm.ErrRun) || !strings.Contains(err.Error(), "Vanish") {
		t.Errorf("Spoil with no host: %v", err)
	}
}

func TestRef(t *testing.T) {
	tl := build(t)
	for _, c := range []struct {
		got  clrvm.Ref
		want string
	}{
		{clrvm.MethodRef(tl.method("Chat", "Say")), "Tale.Chat::Say(string)void"},
		{clrvm.MethodRef(tl.method("<Script>c__Iterator0", "MoveNext")), "Tale.Chat/<Script>c__Iterator0::MoveNext()bool"},
		{clrvm.FieldRef(tl.types["Chat"].Field("mood")), "Tale.Chat::mood:Tale.Mood"},
		{clrvm.MethodRef(tl.method("Tests", "Join")), "Tale.Tests::Join()string"},
	} {
		if s := c.got.String(); s != c.want {
			t.Errorf("%s, want %s", s, c.want)
		}
	}
}

func TestEqual(t *testing.T) {
	tl := build(t)
	vm := clrvm.New(nil, (&host{}).table())
	a, _ := vm.New(tl.types["Chat"])
	b, _ := vm.New(tl.types["Chat"])
	w := &waitFor{1}
	for _, c := range []struct {
		x, y clrvm.Value
		want bool
	}{
		{clrvm.Float(0.5), clrvm.Float(0.5), true},
		{clrvm.Float(0.5), clrvm.Float(1), false},
		{clrvm.String("Bob"), clrvm.String("Bob"), true},
		{clrvm.String("Bob"), clrvm.String("Alice"), false},
		{clrvm.String("Bob"), clrvm.Null, false},
		{clrvm.Null, clrvm.Null, true},
		{clrvm.ObjectValue(a), clrvm.ObjectValue(a), true},
		{clrvm.ObjectValue(a), clrvm.ObjectValue(b), false},
		{clrvm.Handle(w), clrvm.Handle(w), true},
		{clrvm.Handle(w), clrvm.Handle(&waitFor{1}), false},
		{clrvm.Handle([]int{1}), clrvm.Handle([]int{1}), false},
		{clrvm.ArrayValue(&clrvm.Array{}), clrvm.ArrayValue(&clrvm.Array{}), false},
	} {
		v, err := vm.Call(tl.method("Tests", "Same"), c.x, c.y)
		if err != nil || v != clrvm.Bool(c.want) {
			t.Errorf("Same(%v, %v): %v, %v; want %v", c.x, c.y, v, err, c.want)
		}
	}
	if _, err := vm.Call(tl.method("Tests", "Same"), clrvm.Int(1), clrvm.Float(1)); !errors.Is(err, clrvm.ErrRun) {
		t.Errorf("an int compared with a float: %v", err)
	}
	for v, want := range map[clrvm.Value]string{
		clrvm.Int(-3): "-3", clrvm.Float(1.5): "1.5", clrvm.String("Bob"): "string of 3 chars", clrvm.Null: "null",
		clrvm.ObjectValue(a): "object Tale.Chat", clrvm.Handle(w): "handle *clrvm_test.waitFor",
	} {
		if s := v.String(); s != want {
			t.Errorf("%s, want %s", s, want)
		}
	}
	if n, ok := clrvm.Int(7).AsInt(); !ok || n != 7 || clrvm.Int(7).Kind() != clrvm.KindInt {
		t.Error("AsInt")
	}
}
