// Package clrvm runs methods of a game's .NET assemblies, as package clr
// reads them: enough of the language for a story told as code, such as
// coroutines that post lines and wait on choices, tested by branches on
// the answers and on saved values. It knows a fixed set of instructions,
// and any other makes the run fail, as does a call that neither its
// host does nor an assembly of its domain defines, or too long a run.
// A run that fails changes nothing of the VM's: objects' and statics'
// values are as they were before it.
//
// The values it holds are int32s (bools, chars and enums too), float32s,
// strings, null, objects of the assemblies' types (their fields by
// field), one-dimensional arrays and handles to what its host made.
// Each defined type's statics are set by its static constructor on the
// type's first use. Every call is first looked up in the host, by its
// type and signature (Ref), which can so stand in for a defined method;
// any other runs the method's own code, a virtual one's override in the
// object's type where it has one.
package clrvm

import (
	"errors"
	"fmt"
	"strings"

	"github.com/robdevops/storyengine/internal/clr"
)

// ErrRun is a run that can't be done: an instruction or call it doesn't
// know, code that would fail in .NET, or too long a run.
var ErrRun = errors.New("the code can't be run")

func runErr(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrRun, fmt.Sprintf(format, args...))
}

const (
	// DefaultSteps is the most instructions a run takes when the VM's
	// MaxSteps is 0.
	DefaultSteps = 1 << 20
	maxDepth     = 64      // calls nested in a run
	maxStack     = 1 << 10 // values on a method's stack
	maxArray     = 1 << 16 // items of an array
	maxLocals    = 1 << 8
)

// VM holds what runs share: the objects they make, which live as long
// as something refers to them, and each defined type's statics.
type VM struct {
	// MaxSteps is the most instructions one run takes, nested calls
	// included; 0 for DefaultSteps.
	MaxSteps int64

	dom     *clr.Domain
	host    Host
	statics map[*clr.Field]Value
	inited  map[*clr.Type]bool
	progs   map[*clr.Method]*prog
	bad     map[*clr.Method]error

	running bool
	steps   int64 // in this run
	total   int64
	depth   int
	undo    []func()
	callers []Caller
}

// Caller is a call site in a method's code: the method and the IL
// offset of its call or callvirt.
type Caller struct {
	Method *clr.Method
	Offset int
}

// Caller is the call site, in code the VM interprets, of the call being
// made now: as from a host's Func, the call or callvirt that called it,
// or that called the defined method that called it. False outside a
// call from interpreted code.
func (vm *VM) Caller() (Caller, bool) {
	if len(vm.callers) == 0 {
		return Caller{}, false
	}
	return vm.callers[len(vm.callers)-1], true
}

// New is a VM over the assemblies of d, calling h for what they don't
// define. With d nil, it reaches only the types of the assemblies its
// methods come from; with h nil, no host.
func New(d *clr.Domain, h Host) *VM {
	if d == nil {
		d = &clr.Domain{}
	}
	if h == nil {
		h = &Table{}
	}
	return &VM{dom: d, host: h, statics: map[*clr.Field]Value{}, inited: map[*clr.Type]bool{},
		progs: map[*clr.Method]*prog{}, bad: map[*clr.Method]error{}}
}

// Steps is how many instructions the VM's runs have taken in all, the
// ones that failed included.
func (vm *VM) Steps() int64 { return vm.total }

// run runs f as a run: alone, with a fresh step count, its changes
// undone if it fails. Inside a run, as from a host's Func, f is part of
// that run.
func (vm *VM) run(f func() (Value, error)) (Value, error) {
	if vm.running {
		return f()
	}
	vm.running, vm.steps, vm.depth, vm.undo, vm.callers = true, 0, 0, vm.undo[:0], vm.callers[:0]
	defer func() { vm.running = false }()
	v, err := f()
	if err != nil {
		for i := len(vm.undo) - 1; i >= 0; i-- {
			vm.undo[i]()
		}
		vm.undo = vm.undo[:0]
		return Null, err
	}
	vm.undo = vm.undo[:0]
	return v, nil
}

// Check reads method m's code, checking that each instruction is one
// the VM knows, that each branch lands on an instruction, and that each
// method it calls is one its host does or the domain defines; any other
// makes it fail.
func (vm *VM) Check(m *clr.Method) error {
	_, err := vm.load(m)
	return err
}

// Call runs method m with args, its "this" first for an instance method,
// and is its result: null for none. The host stands in for m if it does
// m.
func (vm *VM) Call(m *clr.Method, args ...Value) (Value, error) {
	return vm.run(func() (Value, error) {
		if m == nil || m.Sig == nil {
			return Null, runErr("no method")
		}
		if m.Sig.HasThis && len(args) > 0 && args[0].k == KindNull {
			return Null, runErr("a call of %s on null", m.Name)
		}
		return vm.callDef(m, nil, args)
	})
}

// CallVirt runs method m, as callvirt does: m's override in the type of
// args[0], the object it is called on, if that type has one.
func (vm *VM) CallVirt(m *clr.Method, args ...Value) (Value, error) {
	return vm.run(func() (Value, error) {
		if m == nil || m.Sig == nil || !m.Sig.HasThis || len(args) == 0 {
			return Null, runErr("no instance method")
		}
		if args[0].k == KindNull {
			return Null, runErr("a call of %s on null", m.Name)
		}
		if o := args[0].o; o != nil {
			if impl := vm.override(o.t, m.Name, methodSig(m.Sig), "", ""); impl != nil {
				m = impl
			}
		}
		return vm.callDef(m, nil, args)
	})
}

// New is a new object of type t, its fields their types' zero values,
// with no constructor run: as the game's engine, not its code, makes a
// component.
func (vm *VM) New(t *clr.Type) (*Object, error) {
	if t == nil || t.Interface() || t.Abstract() {
		return nil, runErr("an object of no type, an interface or an abstract one")
	}
	if vm.valueType(t) {
		return nil, runErr("an object of value type %s", t)
	}
	return vm.newObject(t), nil
}

// NewObj makes an object by constructor ctor with args, as newobj does,
// and is the object.
func (vm *VM) NewObj(ctor *clr.Method, args ...Value) (Value, error) {
	return vm.run(func() (Value, error) {
		if ctor == nil || ctor.Sig == nil || ctor.Name != ".ctor" {
			return Null, runErr("no constructor")
		}
		return vm.newobj(&clr.Member{Owner: &clr.Sig{Elem: clr.ElemClass, Type: ctor.Type.Ref}, Name: ctor.Name, Method: ctor.Sig, Def: ctor}, args)
	})
}

// Static is the value of static field f, its type's static constructor
// run first if not yet.
func (vm *VM) Static(f *clr.Field) (Value, error) {
	return vm.run(func() (Value, error) {
		if f == nil || !f.Static() || f.Flags&clr.FieldLiteral != 0 {
			return Null, runErr("not a static field")
		}
		if err := vm.init(f.Type); err != nil {
			return Null, err
		}
		v := vm.static(f)
		if v.k == kindStruct {
			return Null, runErr("a struct it can't hold, in %s", f.Name)
		}
		return v, nil
	})
}

// static is f's value, its type's zero value if not yet set.
func (vm *VM) static(f *clr.Field) Value {
	if v, ok := vm.statics[f]; ok {
		return v
	}
	return vm.zero(f.Sig)
}

func (vm *VM) setStatic(f *clr.Field, v Value) {
	old, had := vm.statics[f]
	vm.undo = append(vm.undo, func() {
		if had {
			vm.statics[f] = old
		} else {
			delete(vm.statics, f)
		}
	})
	vm.statics[f] = v
}

// init runs t's static constructor, if it has one, on its first use.
func (vm *VM) init(t *clr.Type) error {
	if vm.inited[t] {
		return nil
	}
	vm.inited[t] = true
	vm.undo = append(vm.undo, func() { delete(vm.inited, t) })
	for _, m := range t.Methods {
		if m.Name == ".cctor" && m.Static() {
			_, err := vm.callDef(m, nil, nil)
			return err
		}
	}
	return nil
}

// valueType reports whether t is a struct or an enum.
func (vm *VM) valueType(t *clr.Type) bool {
	return vm.dom.Derives(t, "System", "ValueType") || vm.dom.Derives(t, "System", "Enum")
}

// zero is the zero value of a field or array item of type s.
func (vm *VM) zero(s *clr.Sig) Value {
	if s == nil {
		return Value{k: kindStruct}
	}
	switch s.Elem {
	case clr.ElemBool, clr.ElemChar, clr.ElemI1, clr.ElemU1, clr.ElemI2, clr.ElemU2, clr.ElemI4, clr.ElemU4:
		return Int(0)
	case clr.ElemR4:
		return Float(0)
	case clr.ElemString, clr.ElemClass, clr.ElemObject, clr.ElemSZArray, clr.ElemArray, clr.ElemVar, clr.ElemMVar:
		return Null
	case clr.ElemGenericInst:
		if !s.Value {
			return Null
		}
	case clr.ElemValueType:
		if t, ok := vm.dom.Resolve(s.Type); ok && vm.dom.Derives(t, "System", "Enum") {
			return Int(0)
		}
	}
	return Value{k: kindStruct}
}

// newObject is a new object of t, its fields zero.
func (vm *VM) newObject(t *clr.Type) *Object {
	o := &Object{t: t, fields: map[*clr.Field]Value{}}
	for c, i := t, 0; c != nil && i < maxDepth; i++ {
		for _, f := range c.Fields {
			if !f.Static() {
				o.fields[f] = vm.zero(f.Sig)
				o.order = append(o.order, f)
			}
		}
		c, _, _ = vm.dom.Base(c)
	}
	return o
}

// method is the method a token names, if the domain defines it.
func (vm *VM) method(mem *clr.Member) *clr.Method {
	if m, ok := mem.Def.(*clr.Method); ok {
		return m
	}
	if mem.Method == nil || mem.Owner == nil || mem.Owner.Type == nil || mem.Owner.Elem == clr.ElemSZArray {
		return nil
	}
	t, ok := vm.dom.Resolve(mem.Owner.Type)
	if !ok {
		return nil
	}
	want := methodSig(mem.Method)
	for _, m := range t.Methods {
		if m.Name == mem.Name && m.Sig != nil && m.Sig.HasThis == mem.Method.HasThis && methodSig(m.Sig) == want {
			return m
		}
	}
	return nil
}

// field is the field a token names, if the domain defines it.
func (vm *VM) field(mem *clr.Member) *clr.Field {
	if f, ok := mem.Def.(*clr.Field); ok {
		return f
	}
	if mem.Field == nil || mem.Owner == nil || mem.Owner.Type == nil {
		return nil
	}
	t, ok := vm.dom.Resolve(mem.Owner.Type)
	if !ok {
		return nil
	}
	return t.Field(mem.Name)
}

// override is the method of t, or of its nearest base type that has one,
// that a virtual call of method name runs: one whose signature is want
// or, if alt is not "", alt, the call's signature with the generic
// owner's type arguments put in. iface, if not "", is the interface
// that declares it, whose methods a type can implement under the
// interface's name, "Ns.IFace.Name" or, for a generic one,
// "Ns.IFace<args>.Name". Nil if none.
func (vm *VM) override(t *clr.Type, name, want, alt, iface string) *clr.Method {
	if i := strings.IndexByte(iface, '`'); i >= 0 {
		iface = iface[:i]
	}
	for c, i := t, 0; c != nil && i < maxDepth; i++ {
		for _, m := range c.Methods {
			if m.Static() || m.Flags&clr.MethodVirtual == 0 || m.Flags&clr.MethodAbstract != 0 || m.Sig == nil {
				continue
			}
			if m.Name != name && !explicitImpl(m.Name, iface, name) {
				continue
			}
			if s := methodSig(m.Sig); s == want || alt != "" && s == alt {
				return m
			}
		}
		c, _, _ = vm.dom.Base(c)
	}
	return nil
}

// explicitImpl reports whether a method called mname implements method
// name of interface iface explicitly, under the interface's name.
func explicitImpl(mname, iface, name string) bool {
	if iface == "" || !strings.HasPrefix(mname, iface) || !strings.HasSuffix(mname, "."+name) {
		return false
	}
	rest := mname[len(iface) : len(mname)-len(name)-1]
	return rest == "" || len(rest) > 1 && rest[0] == '<' && rest[len(rest)-1] == '>'
}

// closedSig is the signature of method sig, a member of owner, with
// owner's type arguments in place of its type parameters; "" if owner is
// not a generic instance.
func closedSig(owner *clr.Sig, sig *clr.MethodSig) string {
	if owner == nil || owner.Elem != clr.ElemGenericInst || len(owner.Args) == 0 {
		return ""
	}
	c := &clr.MethodSig{HasThis: sig.HasThis, Generic: sig.Generic, Ret: clr.Subst(sig.Ret, owner.Args)}
	for _, p := range sig.Params {
		c.Params = append(c.Params, clr.Subst(p, owner.Args))
	}
	return methodSig(c)
}

// callDef calls defined method m, or the host's stand-in for it.
func (vm *VM) callDef(m *clr.Method, mem *clr.Member, args []Value) (Value, error) {
	if n := len(m.Sig.Params) + b2i(m.Sig.HasThis); len(args) != n {
		return Null, runErr("%s called with %d arguments, not %d", m, len(args), n)
	}
	c := &Call{Ref: MethodRef(m), Member: mem, Method: m, Args: args}
	if m.Sig.HasThis {
		c.This, c.Args = args[0], args[1:]
	}
	if f, ok := vm.host.Method(c.Ref); ok {
		return f(vm, c)
	}
	if m.Static() && m.Name != ".cctor" {
		if err := vm.init(m.Type); err != nil {
			return Null, err
		}
	}
	return vm.interpret(m, args)
}

// call does a call or callvirt of the method a token names, with args,
// its "this" first for an instance method.
func (vm *VM) call(mem *clr.Member, virt bool, args []Value) (Value, error) {
	def := vm.method(mem)
	if mem.Method.HasThis {
		this := args[0]
		if this.k == KindNull {
			return Null, runErr("a call of %s on null", mem.Name)
		}
		if virt && this.k == KindObject && (def == nil || def.Flags&clr.MethodVirtual != 0) {
			iface := ""
			if t, ok := vm.dom.Resolve(mem.Owner.Named()); !ok || t.Interface() {
				iface = ownerName(mem.Owner)
			}
			if impl := vm.override(this.o.t, mem.Name, methodSig(mem.Method), closedSig(mem.Owner, mem.Method), iface); impl != nil {
				if impl != def {
					return vm.callDef(impl, nil, args)
				}
			}
		}
	}
	if def != nil {
		return vm.callDef(def, mem, args)
	}
	c := &Call{Ref: RefOf(mem), Member: mem, Args: args}
	if mem.Method.HasThis {
		c.This, c.Args = args[0], args[1:]
	}
	if f, ok := vm.host.Method(c.Ref); ok {
		return f(vm, c)
	}
	if objectCtor(mem) {
		return Null, nil
	}
	return Null, runErr("a call it doesn't know, %s", c.Ref)
}

// objectCtor reports whether mem is System.Object's constructor, which
// every constructor calls and which does nothing.
func objectCtor(mem *clr.Member) bool {
	return mem.Is("System", "Object", ".ctor") && mem.Method != nil && mem.Method.HasThis && len(mem.Method.Params) == 0
}

// newobj makes an object by the constructor a token names, with args.
func (vm *VM) newobj(mem *clr.Member, args []Value) (Value, error) {
	def := vm.method(mem)
	c := &Call{Ref: RefOf(mem), Member: mem, Method: def, New: true, Args: args}
	if def != nil {
		c.Ref = MethodRef(def)
	}
	if f, ok := vm.host.Method(c.Ref); ok {
		return f(vm, c)
	}
	if def == nil || def.Name != ".ctor" || !def.Sig.HasThis {
		return Null, runErr("a constructor it doesn't know, %s", c.Ref)
	}
	t := def.Type
	if t.Abstract() || t.Interface() || vm.valueType(t) {
		return Null, runErr("an object of %s, which can't be made", t)
	}
	if err := vm.init(t); err != nil {
		return Null, err
	}
	o := ObjectValue(vm.newObject(t))
	if _, err := vm.interpret(def, append([]Value{o}, args...)); err != nil {
		return Null, err
	}
	return o, nil
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
