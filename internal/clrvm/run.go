package clrvm

import (
	"github.com/robdevops/storyengine/internal/clr"
)

// prog is a method's code, read and checked, with its operands resolved.
type prog struct {
	m    *clr.Method
	ins  []clr.Instr
	at   map[int]int // instruction by offset
	strs map[int]string
	mems map[int]*clr.Member
	typs map[int]*clr.Sig
}

// known are the instructions a run knows, by opcode.
var known = func() map[clr.Op]bool {
	k := map[clr.Op]bool{}
	for _, op := range []clr.Op{
		0x00,                         // nop
		0x02, 0x03, 0x04, 0x05, 0x0e, // ldarg.0-3, ldarg.s
		0x06, 0x07, 0x08, 0x09, 0x11, // ldloc.0-3, ldloc.s
		0x0a, 0x0b, 0x0c, 0x0d, 0x13, // stloc.0-3, stloc.s
		0x14,                                                       // ldnull
		0x15, 0x16, 0x17, 0x18, 0x19, 0x1a, 0x1b, 0x1c, 0x1d, 0x1e, // ldc.i4.m1-8
		0x1f, 0x20, 0x22, // ldc.i4.s, ldc.i4, ldc.r4
		0x25, 0x26, // dup, pop
		0x28, 0x6f, 0x73, // call, callvirt, newobj
		0x2a,                         // ret
		0x2b, 0x2c, 0x2d, 0x2e, 0x33, // br.s, brfalse.s, brtrue.s, beq.s, bne.un.s
		0x38, 0x39, 0x3a, 0x3b, 0x40, // br, brfalse, brtrue, beq, bne.un
		0x45,                   // switch
		0x72,                   // ldstr
		0x7b, 0x7d, 0x7e, 0x80, // ldfld, stfld, ldsfld, stsfld
		0x8d, 0xa2, // newarr, stelem.ref
		0xfe01, // ceq
	} {
		k[op] = true
	}
	return k
}()

// load is m's code, read and checked once.
func (vm *VM) load(m *clr.Method) (*prog, error) {
	if p, ok := vm.progs[m]; ok {
		return p, nil
	}
	if err, ok := vm.bad[m]; ok {
		return nil, err
	}
	p, err := vm.read(m)
	if err != nil {
		vm.bad[m] = err
		return nil, err
	}
	vm.progs[m] = p
	return p, nil
}

func (vm *VM) read(m *clr.Method) (*prog, error) {
	if m == nil || m.Sig == nil {
		return nil, runErr("no method")
	}
	ins, err := m.Instructions()
	if err != nil {
		return nil, runErr("%s: unreadable code", m)
	}
	if len(ins) == 0 {
		return nil, runErr("%s has no code", m)
	}
	a := m.Type.Assembly
	p := &prog{m: m, ins: ins, at: map[int]int{}, strs: map[int]string{}, mems: map[int]*clr.Member{}, typs: map[int]*clr.Sig{}}
	for i, in := range ins {
		p.at[in.Offset] = i
	}
	jump := func(in clr.Instr, to int) error {
		if _, ok := p.at[to]; !ok {
			return runErr("%s+%#x: a branch into no instruction", m, in.Offset)
		}
		return nil
	}
	for _, in := range ins {
		if !known[in.Op] {
			return nil, runErr("%s+%#x: an instruction it doesn't know, %s", m, in.Offset, in.Op)
		}
		switch in.Op {
		case 0x2b, 0x2c, 0x2d, 0x2e, 0x33, 0x38, 0x39, 0x3a, 0x3b, 0x40:
			if err := jump(in, int(in.Arg)); err != nil {
				return nil, err
			}
		case 0x45:
			for _, t := range in.Targets {
				if err := jump(in, t); err != nil {
					return nil, err
				}
			}
		case 0x72:
			s, ok := a.UserString(in.Token())
			if !ok {
				return nil, runErr("%s+%#x: a string it can't read", m, in.Offset)
			}
			p.strs[in.Offset] = s
		case 0x8d:
			s, ok := a.TypeOf(in.Token())
			if !ok {
				return nil, runErr("%s+%#x: a type it can't read", m, in.Offset)
			}
			p.typs[in.Offset] = s
		case 0x28, 0x6f, 0x73, 0x7b, 0x7d, 0x7e, 0x80:
			mem, ok := a.Member(in.Token())
			if !ok || mem.Owner == nil {
				return nil, runErr("%s+%#x: a member it can't read", m, in.Offset)
			}
			isField := in.Op >= 0x7b
			if isField != (mem.Field != nil) {
				return nil, runErr("%s+%#x: %s is not a %s", m, in.Offset, mem.Name, map[bool]string{true: "field", false: "method"}[isField])
			}
			if !isField {
				if mem.Method.Generic > 0 && len(mem.Args) == 0 {
					return nil, runErr("%s+%#x: a generic method without its type arguments", m, in.Offset)
				}
				if in.Op == 0x73 && (mem.Name != ".ctor" || !mem.Method.HasThis) {
					return nil, runErr("%s+%#x: newobj of no constructor", m, in.Offset)
				}
				if !vm.knows(mem, in.Op == 0x6f) {
					return nil, runErr("%s+%#x: a call it doesn't know, %s", m, in.Offset, RefOf(mem))
				}
			}
			p.mems[in.Offset] = mem
		}
	}
	return p, nil
}

// knows reports whether a call of mem is one a run can do: one its host
// does or the domain defines, or, for callvirt, one an override can do.
func (vm *VM) knows(mem *clr.Member, virt bool) bool {
	if vm.method(mem) != nil || objectCtor(mem) {
		return true
	}
	if _, ok := vm.host.Method(RefOf(mem)); ok {
		return true
	}
	return virt // an object's type can have its override
}

// frame is a method's run.
type frame struct {
	p      *prog
	args   []Value
	locals []Value
	set    []bool
	stack  []Value
}

func (f *frame) push(v Value) error {
	if len(f.stack) >= maxStack {
		return runErr("%s: too deep a stack", f.p.m)
	}
	f.stack = append(f.stack, v)
	return nil
}

func (f *frame) pop() (Value, error) {
	if len(f.stack) == 0 {
		return Null, runErr("%s: a value taken from an empty stack", f.p.m)
	}
	v := f.stack[len(f.stack)-1]
	f.stack = f.stack[:len(f.stack)-1]
	return v, nil
}

// popN takes n values, the deepest first.
func (f *frame) popN(n int) ([]Value, error) {
	if n > len(f.stack) {
		return nil, runErr("%s: a call with too few values on the stack", f.p.m)
	}
	out := append([]Value(nil), f.stack[len(f.stack)-n:]...)
	f.stack = f.stack[:len(f.stack)-n]
	return out, nil
}

// holdable is v, or an error if it is a struct a run can't hold.
func holdable(v Value, what string) (Value, error) {
	if v.k == kindStruct {
		return Null, runErr("a struct it can't hold, in %s", what)
	}
	return v, nil
}

// truth is v as brtrue tests it.
func truth(v Value) (bool, error) {
	switch v.k {
	case KindInt:
		return v.i != 0, nil
	case KindNull:
		return false, nil
	case KindString, KindObject, KindArray, KindHandle:
		return true, nil
	}
	return false, runErr("a %s tested as true or false", v.k)
}

// equal is whether a and b are equal, as ceq and beq compare them:
// numbers by value, objects, arrays and handles by identity, and
// strings by value, as the literals a compiler interns.
func equal(a, b Value) (bool, error) {
	switch {
	case a.k == KindInt && b.k == KindInt:
		return a.i == b.i, nil
	case a.k == KindFloat && b.k == KindFloat:
		return a.f == b.f, nil
	case a.k == KindInt || b.k == KindInt || a.k == KindFloat || b.k == KindFloat:
		return false, runErr("a %s compared with a %s", a.k, b.k)
	case a.k != b.k:
		return false, nil
	}
	switch a.k {
	case KindNull:
		return true, nil
	case KindString:
		return a.s == b.s, nil
	case KindObject:
		return a.o == b.o, nil
	case KindArray:
		return a.a == b.a, nil
	}
	return sameHandle(a.h, b.h), nil
}

// sameHandle is whether x and y are the same handle; false if they
// can't be compared.
func sameHandle(x, y any) (same bool) {
	defer func() {
		if recover() != nil {
			same = false
		}
	}()
	return x == y
}

// interpret runs m's own code with args.
func (vm *VM) interpret(m *clr.Method, args []Value) (Value, error) {
	p, err := vm.load(m)
	if err != nil {
		return Null, err
	}
	if vm.depth >= maxDepth {
		return Null, runErr("%s: calls nested too deep", m)
	}
	vm.depth++
	defer func() { vm.depth-- }()
	f := &frame{p: p, args: args}
	limit := vm.MaxSteps
	if limit <= 0 {
		limit = DefaultSteps
	}
	for pc := 0; ; {
		if vm.steps >= limit {
			return Null, runErr("more than %d steps", limit)
		}
		vm.steps++
		vm.total++
		if pc < 0 || pc >= len(p.ins) {
			return Null, runErr("%s: a run past the code's end", m)
		}
		in := p.ins[pc]
		next := pc + 1
		var err error
		branch := func(take bool) {
			if take {
				next = p.at[int(in.Arg)]
			}
		}
		switch op := in.Op; {
		case op == 0x00:
		case op >= 0x02 && op <= 0x05 || op == 0x0e:
			i := int(op - 0x02)
			if op == 0x0e {
				i = int(in.Arg)
			}
			if i >= len(f.args) {
				return Null, runErr("%s+%#x: an argument past the method's", m, in.Offset)
			}
			err = f.push(f.args[i])
		case op >= 0x06 && op <= 0x09 || op == 0x11:
			i := int(op - 0x06)
			if op == 0x11 {
				i = int(in.Arg)
			}
			if i >= len(f.locals) || !f.set[i] {
				return Null, runErr("%s+%#x: a local read before it is set", m, in.Offset)
			}
			err = f.push(f.locals[i])
		case op >= 0x0a && op <= 0x0d || op == 0x13:
			i := int(op - 0x0a)
			if op == 0x13 {
				i = int(in.Arg)
			}
			if i >= maxLocals {
				return Null, runErr("%s+%#x: too many locals", m, in.Offset)
			}
			var v Value
			if v, err = f.pop(); err == nil {
				for len(f.locals) <= i {
					f.locals, f.set = append(f.locals, Null), append(f.set, false)
				}
				f.locals[i], f.set[i] = v, true
			}
		case op == 0x14:
			err = f.push(Null)
		case op >= 0x15 && op <= 0x1e || op == 0x1f || op == 0x20:
			n, _ := in.Int()
			err = f.push(Int(n))
		case op == 0x22:
			err = f.push(Float(float32(in.Float)))
		case op == 0x25:
			var v Value
			if v, err = f.pop(); err == nil {
				if err = f.push(v); err == nil {
					err = f.push(v)
				}
			}
		case op == 0x26:
			_, err = f.pop()
		case op == 0x28 || op == 0x6f:
			mem := p.mems[in.Offset]
			n := len(mem.Method.Params) + b2i(mem.Method.HasThis)
			var args []Value
			if args, err = f.popN(n); err != nil {
				break
			}
			var v Value
			vm.callers = append(vm.callers, Caller{m, in.Offset})
			v, err = vm.call(mem, op == 0x6f, args)
			vm.callers = vm.callers[:len(vm.callers)-1]
			if err == nil && mem.Method.Ret.Elem != clr.ElemVoid {
				if v, err = holdable(v, mem.Name); err == nil {
					err = f.push(v)
				}
			}
		case op == 0x73:
			mem := p.mems[in.Offset]
			var args []Value
			if args, err = f.popN(len(mem.Method.Params)); err != nil {
				break
			}
			var v Value
			if v, err = vm.newobj(mem, args); err == nil {
				err = f.push(v)
			}
		case op == 0x2a:
			if m.Sig.Ret.Elem == clr.ElemVoid {
				if len(f.stack) != 0 {
					return Null, runErr("%s+%#x: a return that leaves values on the stack", m, in.Offset)
				}
				return Null, nil
			}
			v, err := f.pop()
			if err == nil && len(f.stack) != 0 {
				err = runErr("%s+%#x: a return that leaves values on the stack", m, in.Offset)
			}
			return v, err
		case op == 0x2b || op == 0x38:
			branch(true)
		case op == 0x2c || op == 0x2d || op == 0x39 || op == 0x3a:
			var v Value
			if v, err = f.pop(); err == nil {
				var t bool
				if t, err = truth(v); err == nil {
					branch(t == (op == 0x2d || op == 0x3a))
				}
			}
		case op == 0x2e || op == 0x33 || op == 0x3b || op == 0x40 || op == 0xfe01:
			var ab []Value
			if ab, err = f.popN(2); err != nil {
				break
			}
			var eq bool
			if eq, err = equal(ab[0], ab[1]); err != nil {
				break
			}
			switch op {
			case 0xfe01:
				err = f.push(Bool(eq))
			case 0x2e, 0x3b:
				branch(eq)
			default:
				branch(!eq)
			}
		case op == 0x45:
			var v Value
			if v, err = f.pop(); err == nil {
				if v.k != KindInt {
					err = runErr("%s+%#x: a switch on a %s", m, in.Offset, v.k)
				} else if i := uint32(v.i); uint64(i) < uint64(len(in.Targets)) {
					next = p.at[in.Targets[i]]
				}
			}
		case op == 0x72:
			err = f.push(String(p.strs[in.Offset]))
		case op == 0x7b || op == 0x7d:
			err = vm.instanceField(f, p.mems[in.Offset], op == 0x7d)
		case op == 0x7e || op == 0x80:
			err = vm.staticField(f, p.mems[in.Offset], op == 0x80)
		case op == 0x8d:
			var v Value
			if v, err = f.pop(); err != nil {
				break
			}
			if v.k != KindInt || v.i < 0 || v.i > maxArray {
				if v.k == KindInt {
					err = runErr("%s+%#x: an array of %d items", m, in.Offset, v.i)
				} else {
					err = runErr("%s+%#x: an array of %s items", m, in.Offset, v.k)
				}
				break
			}
			of := p.typs[in.Offset]
			arr := &Array{Of: of, Items: make([]Value, v.i)}
			for i := range arr.Items {
				arr.Items[i] = vm.zero(of)
			}
			err = f.push(ArrayValue(arr))
		case op == 0xa2:
			var x []Value
			if x, err = f.popN(3); err != nil {
				break
			}
			arr, idx, v := x[0].a, x[1], x[2]
			switch {
			case x[0].k != KindArray:
				err = runErr("%s+%#x: an item stored in a %s", m, in.Offset, x[0].k)
			case idx.k != KindInt || idx.i < 0 || int(idx.i) >= len(arr.Items):
				err = runErr("%s+%#x: an item stored past the array's end", m, in.Offset)
			case v.k == KindInt || v.k == KindFloat || v.k == kindStruct:
				err = runErr("%s+%#x: a %s stored as a reference", m, in.Offset, v.k)
			default:
				i, old := idx.i, arr.Items[idx.i]
				vm.undo = append(vm.undo, func() { arr.Items[i] = old })
				arr.Items[i] = v
			}
		default:
			return Null, runErr("%s+%#x: an instruction it doesn't know, %s", m, in.Offset, op)
		}
		if err != nil {
			return Null, err
		}
		pc = next
	}
}

// instanceField does ldfld, or stfld if store is set.
func (vm *VM) instanceField(f *frame, mem *clr.Member, store bool) error {
	fd := vm.field(mem)
	if fd == nil || fd.Static() {
		return runErr("%s: an instance field it doesn't know, %s", f.p.m, RefOf(mem))
	}
	var v Value
	if store {
		var err error
		if v, err = f.pop(); err != nil {
			return err
		}
	}
	obj, err := f.pop()
	if err != nil {
		return err
	}
	if obj.k != KindObject {
		return runErr("%s: field %s of a %s", f.p.m, fd.Name, obj.k)
	}
	o := obj.o
	old, ok := o.fields[fd]
	if !ok {
		return runErr("%s: field %s of an object of %s, which has none", f.p.m, fd.Name, o.t)
	}
	if !store {
		if v, err = holdable(old, fd.Name); err != nil {
			return err
		}
		return f.push(v)
	}
	if v.k == kindStruct {
		return runErr("%s: a struct it can't hold, stored in %s", f.p.m, fd.Name)
	}
	vm.undo = append(vm.undo, func() { o.fields[fd] = old })
	o.fields[fd] = v
	return nil
}

// staticField does ldsfld, or stsfld if store is set.
func (vm *VM) staticField(f *frame, mem *clr.Member, store bool) error {
	fd := vm.field(mem)
	if fd == nil {
		if store {
			return runErr("%s: a static field it doesn't know, %s", f.p.m, RefOf(mem))
		}
		v, ok := vm.host.Static(RefOf(mem))
		if !ok {
			return runErr("%s: a static field it doesn't know, %s", f.p.m, RefOf(mem))
		}
		v, err := holdable(v, mem.Name)
		if err != nil {
			return err
		}
		return f.push(v)
	}
	if !fd.Static() || fd.Flags&clr.FieldLiteral != 0 {
		return runErr("%s: %s is not a static field it can reach", f.p.m, fd.Name)
	}
	if err := vm.init(fd.Type); err != nil {
		return err
	}
	if !store {
		v, err := holdable(vm.static(fd), fd.Name)
		if err != nil {
			return err
		}
		return f.push(v)
	}
	v, err := f.pop()
	if err != nil {
		return err
	}
	if v.k == kindStruct {
		return runErr("%s: a struct it can't hold, stored in %s", f.p.m, fd.Name)
	}
	vm.setStatic(fd, v)
	return nil
}
