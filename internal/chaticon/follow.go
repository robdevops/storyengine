package chaticon

import (
	"errors"
	"fmt"

	"github.com/robdevops/storyengine/internal/clr"
)

// value is a value on the name method's stack: a number, a string, or
// null.
type value struct {
	str  bool
	null bool
	n    int64
	s    string
}

// follow is the string static method m returns for argument id, by
// following its code: arguments and locals, number and string
// constants, String.Empty, adding and subtracting, comparing, the
// branches and switch. Any other instruction is an error, so a method
// that does more than pick a constant is not read wrong.
func follow(m *clr.Method, id int32) (string, error) {
	ins, err := m.Instructions()
	if err != nil {
		return "", err
	}
	at := make(map[int]int, len(ins))
	for i, in := range ins {
		at[in.Offset] = i
	}
	a := m.Type.Assembly
	locals := map[int64]value{}
	var st []value
	bad := errors.New("the stack runs out")
	pop := func() (value, error) {
		if len(st) == 0 {
			return value{}, bad
		}
		v := st[len(st)-1]
		st = st[:len(st)-1]
		return v, nil
	}
	pop2 := func() (x, y value, err error) {
		if y, err = pop(); err == nil {
			x, err = pop()
		}
		return
	}
	jump := func(to int) (int, error) {
		i, ok := at[to]
		if !ok {
			return 0, fmt.Errorf("a branch to %#x, no instruction", to)
		}
		return i, nil
	}
	for i, steps := 0, 0; ; steps++ {
		if steps > maxSteps {
			return "", errors.New("it runs too long")
		}
		if i < 0 || i >= len(ins) {
			return "", errors.New("it runs off its end")
		}
		in := ins[i]
		i++
		if n, ok := in.Int(); ok {
			st = append(st, value{n: int64(n)})
			continue
		}
		op := in.Op
		switch {
		case op == clr.OpNop, op == opConvI4, op == opConvU4:
		case op >= clr.OpLdarg0 && op <= opLdarg3 || op == clr.OpLdargS || op == clr.OpLdarg:
			n := int64(op - clr.OpLdarg0)
			if op == clr.OpLdargS || op == clr.OpLdarg {
				n = in.Arg
			}
			if n != 0 {
				return "", fmt.Errorf("argument %d", n)
			}
			st = append(st, value{n: int64(id)})
		case op >= opLdloc0 && op <= opLdloc3 || op == clr.OpLdlocS || op == opLdloc:
			n := int64(op - opLdloc0)
			if op == clr.OpLdlocS || op == opLdloc {
				n = in.Arg
			}
			st = append(st, locals[n])
		case op >= opStloc0 && op <= opStloc3 || op == opStlocS || op == opStloc:
			n := int64(op - opStloc0)
			if op == opStlocS || op == opStloc {
				n = in.Arg
			}
			v, err := pop()
			if err != nil {
				return "", err
			}
			locals[n] = v
		case op == clr.OpLdnull:
			st = append(st, value{null: true})
		case op == clr.OpLdstr:
			s, ok := a.UserString(in.Token())
			if !ok {
				return "", errors.New("a string it can't read")
			}
			st = append(st, value{str: true, s: s})
		case op == clr.OpLdsfld:
			mem, ok := a.Member(in.Token())
			if !ok || !mem.Is("System", "String", "Empty") {
				return "", errors.New("a static field other than String.Empty")
			}
			st = append(st, value{str: true})
		case op == clr.OpDup:
			v, err := pop()
			if err != nil {
				return "", err
			}
			st = append(st, v, v)
		case op == clr.OpPop:
			if _, err := pop(); err != nil {
				return "", err
			}
		case op == clr.OpAdd, op == clr.OpSub:
			x, y, err := pop2()
			if err != nil {
				return "", err
			}
			if x.str || y.str || x.null || y.null {
				return "", errors.New("arithmetic on a string")
			}
			r := int32(x.n) + int32(y.n)
			if op == clr.OpSub {
				r = int32(x.n) - int32(y.n)
			}
			st = append(st, value{n: int64(r)})
		case op == clr.OpCeq, op >= opCgt && op <= opCltUn:
			x, y, err := pop2()
			if err != nil {
				return "", err
			}
			c, err := compare(op, x, y)
			if err != nil {
				return "", err
			}
			st = append(st, value{n: b2i(c)})
		case op == clr.OpBr || op == clr.OpBrS:
			if i, err = jump(int(in.Arg)); err != nil {
				return "", err
			}
		case op == clr.OpBrtrue, op == clr.OpBrtrueS, op == clr.OpBrfalse, op == clr.OpBrfalseS:
			v, err := pop()
			if err != nil {
				return "", err
			}
			truth := !v.null && (v.str || v.n != 0)
			if truth == (op == clr.OpBrtrue || op == clr.OpBrtrueS) {
				if i, err = jump(int(in.Arg)); err != nil {
					return "", err
				}
			}
		case op >= opBeqS && op <= opBltUnS, op >= opBeq && op <= opBltUn:
			x, y, err := pop2()
			if err != nil {
				return "", err
			}
			k := op - opBeqS
			if op >= opBeq {
				k = op - opBeq
			}
			// beq bge bgt ble blt bne.un bge.un bgt.un ble.un blt.un: each a
			// comparison, or the negation of one.
			by := [...]struct {
				op  clr.Op
				not bool
			}{{clr.OpCeq, false}, {opClt, true}, {opCgt, false}, {opCgt, true}, {opClt, false},
				{clr.OpCeq, true}, {opCltUn, true}, {opCgtUn, false}, {opCgtUn, true}, {opCltUn, false}}[k]
			c, err := compare(by.op, x, y)
			c = c != by.not
			if err != nil {
				return "", err
			}
			if c {
				if i, err = jump(int(in.Arg)); err != nil {
					return "", err
				}
			}
		case op == clr.OpSwitch:
			v, err := pop()
			if err != nil {
				return "", err
			}
			if v.str || v.null {
				return "", errors.New("a switch on a string")
			}
			if u := uint32(v.n); uint64(u) < uint64(len(in.Targets)) {
				if i, err = jump(in.Targets[u]); err != nil {
					return "", err
				}
			}
		case op == clr.OpRet:
			v, err := pop()
			if err != nil {
				return "", err
			}
			if v.null {
				return "", nil
			}
			if !v.str {
				return "", errors.New("it returns a number")
			}
			return v.s, nil
		default:
			return "", fmt.Errorf("an instruction it doesn't follow, %s", op)
		}
	}
}

// compare is comparison op (ceq, cgt, cgt.un, clt or clt.un) of x and
// y, numbers.
func compare(op clr.Op, x, y value) (bool, error) {
	if x.str || y.str {
		return false, errors.New("a comparison of strings")
	}
	if x.null || y.null {
		return x.null == y.null && op == clr.OpCeq, nil
	}
	sx, sy, ux, uy := int32(x.n), int32(y.n), uint32(x.n), uint32(y.n)
	switch op {
	case clr.OpCeq:
		return sx == sy, nil
	case opCgt:
		return sx > sy, nil
	case opCgtUn:
		return ux > uy, nil
	case opClt:
		return sx < sy, nil
	case opCltUn:
		return ux < uy, nil
	}
	return false, fmt.Errorf("a comparison it doesn't know, %s", op)
}

func b2i(b bool) int64 {
	if b {
		return 1
	}
	return 0
}
