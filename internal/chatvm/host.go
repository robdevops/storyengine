package chatvm

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf16"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/clrvm"
)

// recorded is what a stubbed coroutine returns: the method and its
// arguments, played by the host when it is started.
type recorded struct {
	method *clr.Method
	args   []clrvm.Value
}

// waitFor is a WaitForSeconds.
type waitFor struct{ secs float32 }

// list is a List<T>.
type list struct{ items []clrvm.Value }

// Method is the function that does the call r: the host table's, for
// Unity's and .NET's members the chapters call; a stub, for a method of
// a class of the game's that doesn't run as compiled (constructors
// aside, which do); none for the rest, which run as compiled or, if no
// assembly defines them, fail the run.
func (m *Machine) Method(r clrvm.Ref) (clrvm.Func, bool) {
	if f, ok := m.table[r.String()]; ok {
		return f, true
	}
	if _, ok := m.g.platform[r.String()]; ok {
		return m.stub, true
	}
	t := m.g.byName[r.Type]
	if t == nil || m.g.kept[t] || r.Name == ".ctor" || r.Name == ".cctor" {
		return nil, false
	}
	return m.stub, true
}

// Static is the value of a static field of a type no assembly of the
// run defines: String.Empty alone.
func (m *Machine) Static(r clrvm.Ref) (clrvm.Value, bool) {
	if r.String() == "System.String::Empty:string" {
		return clrvm.String(""), true
	}
	return clrvm.Null, false
}

// stub does a call of a stubbed method of the game's: a coroutine
// returns a recorded one; a method of a role records its event; any
// other returns its type's zero value or, for a class of the game's,
// the one object of that class.
func (m *Machine) stub(vm *clrvm.VM, c *clrvm.Call) (clrvm.Value, error) {
	d := c.Method
	if d == nil || d.Sig == nil {
		return clrvm.Null, fmt.Errorf("a stub of no method, %s", c.Ref)
	}
	m.Stubs[d]++
	if m.guarded[d.Type] {
		m.Counts["guard.secrets"]++
	}
	ret := d.Sig.Ret
	if coroutine(ret) {
		return clrvm.Handle(&recorded{method: d, args: append([]clrvm.Value(nil), c.Args...)}), nil
	}
	g := m.g
	switch d {
	case g.Status:
		s, _ := arg(c, 0).AsString()
		m.record(Event{Kind: "status", Fields: []string{s}})
	case g.Remember:
		m.record(Event{Kind: "remember"})
	case g.Buttons:
		m.shown = true
	case g.End:
		show, _ := arg(c, 0).AsBool()
		f := "0"
		if show {
			f = "1"
		}
		m.record(Event{Kind: "end", Fields: []string{itoa(int64(m.number)), f}})
	}
	return m.zero(ret)
}

func arg(c *clrvm.Call, i int) clrvm.Value {
	if i < len(c.Args) {
		return c.Args[i]
	}
	return clrvm.Null
}

// ErrStubResult is a stub whose result type the interpreter can't
// hold: a 64-bit or native number, a double, or a struct. The reference
// driver gives that type's zero; a null in its place could send the
// code another way, so the run stops instead.
var ErrStubResult = errors.New("a stubbed method's result the run can't hold")

// zero is what a stub of result type s returns: its type's zero, or,
// for a class of the game's, the one object of that class.
func (m *Machine) zero(s *clr.Sig) (clrvm.Value, error) {
	switch s.Elem {
	case clr.ElemVoid:
		return clrvm.Null, nil
	case clr.ElemI8, clr.ElemU8, clr.ElemR8, clr.ElemI, clr.ElemU, clr.ElemPtr, clr.ElemFnPtr, clr.ElemTypedByRef:
		return clrvm.Null, ErrStubResult
	case clr.ElemBool, clr.ElemChar, clr.ElemI1, clr.ElemU1, clr.ElemI2, clr.ElemU2, clr.ElemI4, clr.ElemU4:
		return clrvm.Int(0), nil
	case clr.ElemR4:
		return clrvm.Float(0), nil
	case clr.ElemString:
		return clrvm.String(""), nil
	case clr.ElemValueType:
		if t, ok := m.g.dom.Resolve(s.Type); ok && m.g.dom.Derives(t, "System", "Enum") {
			return clrvm.Int(0), nil
		}
		return clrvm.Null, ErrStubResult
	case clr.ElemGenericInst:
		if s.Value {
			return clrvm.Null, ErrStubResult
		}
	case clr.ElemClass:
		if t, ok := m.g.dom.Resolve(s.Type); ok {
			return m.single(t), nil
		}
	}
	return clrvm.Null, nil
}

// single is the one object of the game's class t, made on its first
// use with its fields zero and no constructor run; null for a class
// that can't be made.
func (m *Machine) single(t *clr.Type) clrvm.Value {
	if o, ok := m.singles[t]; ok {
		return clrvm.ObjectValue(o)
	}
	o, err := m.vm.New(t)
	if err != nil {
		return clrvm.Null
	}
	m.singles[t] = o
	return clrvm.ObjectValue(o)
}

// hostTable is the Unity and .NET members the chapters call.
func (m *Machine) hostTable() map[string]clrvm.Func {
	none := func(*clrvm.VM, *clrvm.Call) (clrvm.Value, error) { return clrvm.Null, nil }
	t := map[string]clrvm.Func{
		"System.Object::.ctor()void":             none,
		"UnityEngine.MonoBehaviour::.ctor()void": none,
		"UnityEngine.WaitForSeconds::.ctor(float)void": func(_ *clrvm.VM, c *clrvm.Call) (clrvm.Value, error) {
			f, ok := arg(c, 0).AsFloat()
			if !ok {
				return clrvm.Null, errors.New("a wait of no float")
			}
			return clrvm.Handle(&waitFor{f}), nil
		},
		"UnityEngine.MonoBehaviour::StartCoroutine(System.Collections.IEnumerator)UnityEngine.Coroutine": func(vm *clrvm.VM, c *clrvm.Call) (clrvm.Value, error) {
			site, _ := vm.Caller()
			t, err := m.startAt(arg(c, 0), site)
			if err != nil {
				return clrvm.Null, err
			}
			return clrvm.Handle(t), nil
		},
		"UnityEngine.Object::FindObjectOfType()!!0": func(_ *clrvm.VM, c *clrvm.Call) (clrvm.Value, error) {
			if c.Member == nil || len(c.Member.Args) != 1 {
				return clrvm.Null, errors.New("FindObjectOfType of no type")
			}
			t, ok := m.g.dom.Resolve(c.Member.Args[0].Named())
			if !ok {
				return clrvm.Null, nil
			}
			return m.single(t), nil
		},
		"UnityEngine.Random::Range(int,int)int": func(_ *clrvm.VM, c *clrvm.Call) (clrvm.Value, error) {
			m.Counts["guard.random"]++
			lo, _ := arg(c, 0).AsInt()
			return clrvm.Int(lo), nil
		},
		"System.Collections.Generic.List`1::.ctor()void": func(*clrvm.VM, *clrvm.Call) (clrvm.Value, error) {
			return clrvm.Handle(&list{}), nil
		},
		"System.Collections.Generic.List`1::Add(!0)void": func(_ *clrvm.VM, c *clrvm.Call) (clrvm.Value, error) {
			l, err := listOf(c)
			if err != nil {
				return clrvm.Null, err
			}
			if len(l.items) >= 1<<16 {
				return clrvm.Null, errors.New("too long a list")
			}
			l.items = append(l.items, arg(c, 0))
			return clrvm.Null, nil
		},
		"System.Collections.Generic.List`1::get_Count()int": func(_ *clrvm.VM, c *clrvm.Call) (clrvm.Value, error) {
			l, err := listOf(c)
			if err != nil {
				return clrvm.Null, err
			}
			return clrvm.Int(int32(len(l.items))), nil
		},
		"System.Collections.Generic.List`1::get_Item(int)!0": func(_ *clrvm.VM, c *clrvm.Call) (clrvm.Value, error) {
			l, err := listOf(c)
			if err != nil {
				return clrvm.Null, err
			}
			i, ok := arg(c, 0).AsInt()
			if !ok || i < 0 || int(i) >= len(l.items) {
				return clrvm.Null, errors.New("an item past a list's end")
			}
			return l.items[i], nil
		},
	}
	for _, sig := range []string{"(string,string)string", "(string,string,string)string", "(string,string,string,string)string"} {
		t["System.String::Concat"+sig] = func(_ *clrvm.VM, c *clrvm.Call) (clrvm.Value, error) {
			return concat(c.Args)
		}
	}
	t["System.String::Concat(string[])string"] = func(_ *clrvm.VM, c *clrvm.Call) (clrvm.Value, error) {
		a := arg(c, 0).AsArray()
		if a == nil {
			return clrvm.Null, errors.New("a concat of no array")
		}
		return concat(a.Items)
	}
	str := func(f func(s string) clrvm.Value) clrvm.Func {
		return func(_ *clrvm.VM, c *clrvm.Call) (clrvm.Value, error) {
			s, ok := c.This.AsString()
			if !ok {
				return clrvm.Null, errors.New("a string member of no string")
			}
			return f(s), nil
		}
	}
	t["System.String::ToLower()string"] = str(func(s string) clrvm.Value { return clrvm.String(lower(s)) })
	t["System.String::ToLowerInvariant()string"] = t["System.String::ToLower()string"]
	t["System.String::ToUpper()string"] = str(func(s string) clrvm.Value { return clrvm.String(upper(s)) })
	t["System.String::ToUpperInvariant()string"] = t["System.String::ToUpper()string"]
	t["System.String::Trim()string"] = str(func(s string) clrvm.Value { return clrvm.String(trim(s)) })
	t["System.String::get_Length()int"] = str(func(s string) clrvm.Value { return clrvm.Int(int32(len(utf16.Encode([]rune(s))))) })
	t["System.String::IsNullOrEmpty(string)bool"] = func(_ *clrvm.VM, c *clrvm.Call) (clrvm.Value, error) {
		s, _ := arg(c, 0).AsString()
		return clrvm.Bool(s == ""), nil
	}
	eq := func(c *clrvm.Call, a, b clrvm.Value) (bool, error) {
		x, xok := a.AsString()
		y, yok := b.AsString()
		if !xok && !a.IsNull() || !yok && !b.IsNull() {
			return false, errors.New("strings compared with no string")
		}
		return xok == yok && x == y, nil
	}
	t["System.String::op_Equality(string,string)bool"] = func(_ *clrvm.VM, c *clrvm.Call) (clrvm.Value, error) {
		e, err := eq(c, arg(c, 0), arg(c, 1))
		return clrvm.Bool(e), err
	}
	t["System.String::op_Inequality(string,string)bool"] = func(_ *clrvm.VM, c *clrvm.Call) (clrvm.Value, error) {
		e, err := eq(c, arg(c, 0), arg(c, 1))
		return clrvm.Bool(!e), err
	}
	t["System.String::Equals(string,string)bool"] = t["System.String::op_Equality(string,string)bool"]
	t["System.String::Equals(string)bool"] = func(_ *clrvm.VM, c *clrvm.Call) (clrvm.Value, error) {
		e, err := eq(c, c.This, arg(c, 0))
		return clrvm.Bool(e), err
	}
	m.prefsTable(t)
	return t
}

// prefsTable adds PlayerPrefs to t, held in the machine's Prefs. A
// value set records a flag event.
func (m *Machine) prefsTable(t map[string]clrvm.Func) {
	key := func(c *clrvm.Call) (string, error) {
		k, ok := arg(c, 0).AsString()
		if !ok {
			return "", errors.New("a saved value of no key")
		}
		return k, nil
	}
	getInt := func(_ *clrvm.VM, c *clrvm.Call) (clrvm.Value, error) {
		k, err := key(c)
		if err != nil {
			return clrvm.Null, err
		}
		d, _ := arg(c, 1).AsInt()
		if p, ok := m.Prefs[k]; ok && !p.IsString {
			return clrvm.Int(p.Int), nil
		}
		return clrvm.Int(d), nil
	}
	getString := func(_ *clrvm.VM, c *clrvm.Call) (clrvm.Value, error) {
		k, err := key(c)
		if err != nil {
			return clrvm.Null, err
		}
		d, _ := arg(c, 1).AsString()
		if p, ok := m.Prefs[k]; ok && p.IsString {
			return clrvm.String(p.String), nil
		}
		return clrvm.String(d), nil
	}
	set := func(str bool) clrvm.Func {
		return func(_ *clrvm.VM, c *clrvm.Call) (clrvm.Value, error) {
			k, err := key(c)
			if err != nil {
				return clrvm.Null, err
			}
			var p Pref
			if str {
				s, ok := arg(c, 1).AsString()
				if !ok && !arg(c, 1).IsNull() {
					return clrvm.Null, errors.New("a string saved of no string")
				}
				p = Pref{String: s, IsString: true}
			} else {
				n, ok := arg(c, 1).AsInt()
				if !ok {
					return clrvm.Null, errors.New("an int saved of no int")
				}
				p = Pref{Int: n}
			}
			m.Prefs[k] = p
			m.record(Event{Kind: "flag", Fields: []string{k, p.Text()}})
			return clrvm.Null, nil
		}
	}
	const pp = "UnityEngine.PlayerPrefs::"
	t[pp+"GetInt(string,int)int"] = getInt
	t[pp+"GetInt(string)int"] = getInt
	t[pp+"GetString(string,string)string"] = getString
	t[pp+"GetString(string)string"] = getString
	t[pp+"SetInt(string,int)void"] = set(false)
	t[pp+"SetString(string,string)void"] = set(true)
	t[pp+"HasKey(string)bool"] = func(_ *clrvm.VM, c *clrvm.Call) (clrvm.Value, error) {
		k, err := key(c)
		if err != nil {
			return clrvm.Null, err
		}
		_, ok := m.Prefs[k]
		return clrvm.Bool(ok), nil
	}
}

func listOf(c *clrvm.Call) (*list, error) {
	l, ok := c.This.AsHandle().(*list)
	if !ok {
		return nil, errors.New("a list member of no list")
	}
	return l, nil
}

// concat joins strings, a null one as empty.
func concat(vs []clrvm.Value) (clrvm.Value, error) {
	var b strings.Builder
	for _, v := range vs {
		s, ok := v.AsString()
		if !ok && !v.IsNull() {
			return clrvm.Null, errors.New("a concat of no string")
		}
		b.WriteString(s)
		if b.Len() > 1<<20 {
			return clrvm.Null, errors.New("too long a string")
		}
	}
	return clrvm.String(b.String()), nil
}

// lower is s lowercased as .NET's invariant culture does: each
// character by its own simple mapping.
func lower(s string) string { return strings.Map(unicode.ToLower, s) }

// upper is s uppercased the same way.
func upper(s string) string { return strings.Map(unicode.ToUpper, s) }

// trim is s without the white space at its ends, as String.Trim() takes
// it off.
func trim(s string) string { return strings.TrimFunc(s, unicode.IsSpace) }
