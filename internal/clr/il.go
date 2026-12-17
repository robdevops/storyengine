package clr

import (
	"encoding/binary"
	"fmt"
	"math"
)

// Op is an IL opcode; two-byte ones are 0xFE00 and their second byte.
type Op uint16

// Some opcodes.
const (
	OpNop      Op = 0x00
	OpLdarg0   Op = 0x02
	OpLdarg1   Op = 0x03
	OpLdarg2   Op = 0x04
	OpLdarg3   Op = 0x05
	OpLdloc0   Op = 0x06
	OpStloc0   Op = 0x0a
	OpLdargS   Op = 0x0e
	OpLdlocS   Op = 0x11
	OpStlocS   Op = 0x13
	OpLdnull   Op = 0x14
	OpLdcI4M1  Op = 0x15
	OpLdcI40   Op = 0x16
	OpLdcI48   Op = 0x1e
	OpLdcI4S   Op = 0x1f
	OpLdcI4    Op = 0x20
	OpLdcI8    Op = 0x21
	OpLdcR4    Op = 0x22
	OpLdcR8    Op = 0x23
	OpDup      Op = 0x25
	OpPop      Op = 0x26
	OpCall     Op = 0x28
	OpRet      Op = 0x2a
	OpBrS      Op = 0x2b
	OpBrfalseS Op = 0x2c
	OpBrtrueS  Op = 0x2d
	OpBr       Op = 0x38
	OpBrfalse  Op = 0x39
	OpBrtrue   Op = 0x3a
	OpSwitch   Op = 0x45
	OpAdd      Op = 0x58
	OpSub      Op = 0x59
	OpCallvirt Op = 0x6f
	OpLdstr    Op = 0x72
	OpNewobj   Op = 0x73
	OpLdfld    Op = 0x7b
	OpLdflda   Op = 0x7c
	OpStfld    Op = 0x7d
	OpLdsfld   Op = 0x7e
	OpStsfld   Op = 0x80
	OpBox      Op = 0x8c
	OpNewarr   Op = 0x8d
	OpLdtoken  Op = 0xd0
	OpLeave    Op = 0xdd
	OpLeaveS   Op = 0xde
	OpCeq      Op = 0xfe01
	OpLdftn    Op = 0xfe06
	OpLdarg    Op = 0xfe09
)

// What follows an opcode.
const (
	argNone   = iota + 1
	argI1     // a signed byte
	argU1     // an unsigned byte: a local or argument
	argU2     // a local or argument
	argI4     // a 32-bit number
	argI8     // a 64-bit number
	argR4     // a float
	argR8     // a double
	argBr1    // a short branch
	argBr4    // a branch
	argToken  // a metadata token
	argSwitch // a count and that many branches
)

var argSize = [...]int{argI1: 1, argU1: 1, argBr1: 1, argU2: 2, argI4: 4, argR4: 4, argBr4: 4,
	argToken: 4, argSwitch: 4, argI8: 8, argR8: 8}

type opInfo struct {
	name string
	arg  uint8
}

var ops1, ops2 [256]opInfo

func init() {
	set := func(t *[256]opInfo, from int, arg uint8, names ...string) {
		for i, n := range names {
			t[from+i] = opInfo{n, arg}
		}
	}
	set(&ops1, 0x00, argNone, "nop", "break", "ldarg.0", "ldarg.1", "ldarg.2", "ldarg.3", "ldloc.0", "ldloc.1",
		"ldloc.2", "ldloc.3", "stloc.0", "stloc.1", "stloc.2", "stloc.3")
	set(&ops1, 0x0e, argU1, "ldarg.s", "ldarga.s", "starg.s", "ldloc.s", "ldloca.s", "stloc.s")
	set(&ops1, 0x14, argNone, "ldnull", "ldc.i4.m1", "ldc.i4.0", "ldc.i4.1", "ldc.i4.2", "ldc.i4.3", "ldc.i4.4",
		"ldc.i4.5", "ldc.i4.6", "ldc.i4.7", "ldc.i4.8")
	set(&ops1, 0x1f, argI1, "ldc.i4.s")
	set(&ops1, 0x20, argI4, "ldc.i4")
	set(&ops1, 0x21, argI8, "ldc.i8")
	set(&ops1, 0x22, argR4, "ldc.r4")
	set(&ops1, 0x23, argR8, "ldc.r8")
	set(&ops1, 0x25, argNone, "dup", "pop")
	set(&ops1, 0x27, argToken, "jmp", "call", "calli")
	set(&ops1, 0x2a, argNone, "ret")
	set(&ops1, 0x2b, argBr1, "br.s", "brfalse.s", "brtrue.s", "beq.s", "bge.s", "bgt.s", "ble.s", "blt.s",
		"bne.un.s", "bge.un.s", "bgt.un.s", "ble.un.s", "blt.un.s")
	set(&ops1, 0x38, argBr4, "br", "brfalse", "brtrue", "beq", "bge", "bgt", "ble", "blt", "bne.un", "bge.un",
		"bgt.un", "ble.un", "blt.un")
	set(&ops1, 0x45, argSwitch, "switch")
	set(&ops1, 0x46, argNone, "ldind.i1", "ldind.u1", "ldind.i2", "ldind.u2", "ldind.i4", "ldind.u4", "ldind.i8",
		"ldind.i", "ldind.r4", "ldind.r8", "ldind.ref", "stind.ref", "stind.i1", "stind.i2", "stind.i4", "stind.i8",
		"stind.r4", "stind.r8", "add", "sub", "mul", "div", "div.un", "rem", "rem.un", "and", "or", "xor", "shl",
		"shr", "shr.un", "neg", "not", "conv.i1", "conv.i2", "conv.i4", "conv.i8", "conv.r4", "conv.r8", "conv.u4",
		"conv.u8")
	set(&ops1, 0x6f, argToken, "callvirt", "cpobj", "ldobj", "ldstr", "newobj", "castclass", "isinst")
	set(&ops1, 0x76, argNone, "conv.r.un")
	set(&ops1, 0x79, argToken, "unbox")
	set(&ops1, 0x7a, argNone, "throw")
	set(&ops1, 0x7b, argToken, "ldfld", "ldflda", "stfld", "ldsfld", "ldsflda", "stsfld", "stobj")
	set(&ops1, 0x82, argNone, "conv.ovf.i1.un", "conv.ovf.i2.un", "conv.ovf.i4.un", "conv.ovf.i8.un",
		"conv.ovf.u1.un", "conv.ovf.u2.un", "conv.ovf.u4.un", "conv.ovf.u8.un", "conv.ovf.i.un", "conv.ovf.u.un")
	set(&ops1, 0x8c, argToken, "box", "newarr")
	set(&ops1, 0x8e, argNone, "ldlen")
	set(&ops1, 0x8f, argToken, "ldelema")
	set(&ops1, 0x90, argNone, "ldelem.i1", "ldelem.u1", "ldelem.i2", "ldelem.u2", "ldelem.i4", "ldelem.u4",
		"ldelem.i8", "ldelem.i", "ldelem.r4", "ldelem.r8", "ldelem.ref", "stelem.i", "stelem.i1", "stelem.i2",
		"stelem.i4", "stelem.i8", "stelem.r4", "stelem.r8", "stelem.ref")
	set(&ops1, 0xa3, argToken, "ldelem", "stelem", "unbox.any")
	set(&ops1, 0xb3, argNone, "conv.ovf.i1", "conv.ovf.u1", "conv.ovf.i2", "conv.ovf.u2", "conv.ovf.i4",
		"conv.ovf.u4", "conv.ovf.i8", "conv.ovf.u8")
	set(&ops1, 0xc2, argToken, "refanyval")
	set(&ops1, 0xc3, argNone, "ckfinite")
	set(&ops1, 0xc6, argToken, "mkrefany")
	set(&ops1, 0xd0, argToken, "ldtoken")
	set(&ops1, 0xd1, argNone, "conv.u2", "conv.u1", "conv.i", "conv.ovf.i", "conv.ovf.u", "add.ovf", "add.ovf.un",
		"mul.ovf", "mul.ovf.un", "sub.ovf", "sub.ovf.un", "endfinally")
	set(&ops1, 0xdd, argBr4, "leave")
	set(&ops1, 0xde, argBr1, "leave.s")
	set(&ops1, 0xdf, argNone, "stind.i", "conv.u")
	set(&ops2, 0x00, argNone, "arglist", "ceq", "cgt", "cgt.un", "clt", "clt.un")
	set(&ops2, 0x06, argToken, "ldftn", "ldvirtftn")
	set(&ops2, 0x09, argU2, "ldarg", "ldarga", "starg", "ldloc", "ldloca", "stloc")
	set(&ops2, 0x0f, argNone, "localloc")
	set(&ops2, 0x11, argNone, "endfilter")
	set(&ops2, 0x12, argU1, "unaligned.")
	set(&ops2, 0x13, argNone, "volatile.", "tail.")
	set(&ops2, 0x15, argToken, "initobj", "constrained.")
	set(&ops2, 0x17, argNone, "cpblk", "initblk")
	set(&ops2, 0x19, argU1, "no.")
	set(&ops2, 0x1a, argNone, "rethrow")
	set(&ops2, 0x1c, argToken, "sizeof")
	set(&ops2, 0x1d, argNone, "refanytype", "readonly.")
}

func (op Op) info() opInfo {
	if op>>8 == 0xfe {
		return ops2[op&0xff]
	}
	if op > 0xff {
		return opInfo{}
	}
	return ops1[op]
}

func (op Op) String() string {
	if n := op.info().name; n != "" {
		return n
	}
	return fmt.Sprintf("op%#x", uint16(op))
}

// Instr is an IL instruction.
type Instr struct {
	Offset int
	Op     Op
	// Arg is the operand: a number, a local's or argument's index, a
	// token, or where a branch goes, from the start of the code.
	Arg int64
	// Float is ldc.r4's or ldc.r8's operand.
	Float float64
	// Targets are where a switch goes, from the start of the code.
	Targets []int
}

// Token is the instruction's operand as a metadata token.
func (in Instr) Token() uint32 { return uint32(in.Arg) }

// Int is the number an ldc.i4 instruction of any form loads.
func (in Instr) Int() (int32, bool) {
	switch {
	case in.Op >= OpLdcI4M1 && in.Op <= OpLdcI48:
		return int32(in.Op) - int32(OpLdcI40), true
	case in.Op == OpLdcI4S || in.Op == OpLdcI4:
		return int32(in.Arg), true
	}
	return 0, false
}

// Body is m's code; nil if it has none, as an abstract or external
// method.
func (m *Method) Body() ([]byte, error) {
	if m.RVA == 0 {
		return nil, nil
	}
	b := m.Type.Assembly.rest(m.RVA)
	if len(b) == 0 {
		return nil, ErrFormat
	}
	var off, size uint64
	switch b[0] & 3 {
	case 2: // tiny
		off, size = 1, uint64(b[0]>>2)
	case 3: // fat
		off, size = uint64(u16(b, 0)>>12)*4, uint64(u32(b, 4))
		if off < 12 {
			return nil, ErrFormat
		}
	default:
		return nil, ErrFormat
	}
	if size > MaxCode || off+size > uint64(len(b)) {
		return nil, ErrFormat
	}
	return b[off : off+size], nil
}

// Instructions are m's code, decoded; none if it has none. The result is
// shared, and not to be changed.
func (m *Method) Instructions() ([]Instr, error) {
	b, err := m.Body()
	if err != nil || b == nil {
		return nil, err
	}
	a := m.Type.Assembly
	a.mu.Lock()
	defer a.mu.Unlock()
	if ins, ok := a.code[m.RVA]; ok {
		return ins, nil
	}
	if !a.spend(len(b)) {
		return nil, ErrFormat
	}
	ins, err := Decode(b)
	if err != nil {
		return nil, err
	}
	a.code[m.RVA] = ins
	return ins, nil
}

// Decode decodes IL code.
func Decode(b []byte) ([]Instr, error) {
	if len(b) > MaxCode {
		return nil, ErrFormat
	}
	var out []Instr
	for p := 0; p < len(b); {
		in := Instr{Offset: p, Op: Op(b[p])}
		p++
		if in.Op == 0xfe {
			if p >= len(b) {
				return nil, ErrFormat
			}
			in.Op = 0xfe00 | Op(b[p])
			p++
		}
		kind := in.Op.info().arg
		n := argSize[kind]
		if kind == 0 || n > len(b)-p {
			return nil, ErrFormat
		}
		x := b[p : p+n]
		p += n
		switch kind {
		case argI1:
			in.Arg = int64(int8(x[0]))
		case argU1:
			in.Arg = int64(x[0])
		case argU2:
			in.Arg = int64(binary.LittleEndian.Uint16(x))
		case argI4:
			in.Arg = int64(int32(binary.LittleEndian.Uint32(x)))
		case argToken:
			in.Arg = int64(binary.LittleEndian.Uint32(x))
		case argI8:
			in.Arg = int64(binary.LittleEndian.Uint64(x))
		case argR4:
			in.Float = float64(math.Float32frombits(binary.LittleEndian.Uint32(x)))
		case argR8:
			in.Float = math.Float64frombits(binary.LittleEndian.Uint64(x))
		case argBr1:
			in.Arg = int64(p) + int64(int8(x[0]))
		case argBr4:
			in.Arg = int64(p) + int64(int32(binary.LittleEndian.Uint32(x)))
		case argSwitch:
			c := uint64(binary.LittleEndian.Uint32(x))
			if c > uint64(len(b)-p)/4 {
				return nil, ErrFormat
			}
			end := p + int(c)*4
			for i := range int(c) {
				in.Targets = append(in.Targets, end+int(int32(binary.LittleEndian.Uint32(b[p+4*i:]))))
			}
			p = end
		}
		out = append(out, in)
	}
	return out, nil
}
