package clrvm_test

import (
	"encoding/binary"
	"math"

	"github.com/robdevops/storyengine/internal/clr/clrtest"
)

// code writes IL with labels: branches and switches name the label they
// go to, and are given their offsets once the code is written.
type code struct {
	items []item
}

type item struct {
	ins      clrtest.Ins
	size     int
	label    string   // a label here, for a zero-size item
	op       byte     // a long branch's opcode
	to       []string // a branch's or switch's labels
	isSwitch bool
}

// in adds an instruction of size bytes.
func (c *code) in(in clrtest.Ins, size int) *code {
	c.items = append(c.items, item{ins: in, size: size})
	return c
}

// op adds a one-byte instruction with no operand.
func (c *code) op(op uint16) *code {
	if op > 0xff {
		return c.in(clrtest.Op(op), 2)
	}
	return c.in(clrtest.Op(op), 1)
}

// tok adds an instruction with a 4-byte operand, as a call or ldstr.
func (c *code) tok(in clrtest.Ins) *code { return c.in(in, 5) }

func (c *code) ldc(n int32) *code {
	switch {
	case n >= -1 && n <= 8:
		return c.in(clrtest.LdcI4(n), 1)
	case n >= -128 && n <= 127:
		return c.in(clrtest.LdcI4(n), 2)
	}
	return c.in(clrtest.LdcI4(n), 5)
}

func (c *code) ldcR4(f float32) *code {
	return c.in(clrtest.Op(0x22, binary.LittleEndian.AppendUint32(nil, math.Float32bits(f))...), 5)
}

// typeDef adds an instruction whose operand is the token of the
// assembly's defined type at index i of its Types, as newarr's.
func (c *code) typeDef(op uint16, i int) *code {
	return c.in(clrtest.Op(op, binary.LittleEndian.AppendUint32(nil, 0x02000000|uint32(i+2))...), 5)
}

func (c *code) label(l string) *code {
	c.items = append(c.items, item{label: l})
	return c
}

// br adds a long branch of opcode op (br, brtrue, beq...) to label l.
func (c *code) br(op byte, l string) *code {
	c.items = append(c.items, item{op: op, to: []string{l}, size: 5})
	return c
}

func (c *code) sw(ls ...string) *code {
	c.items = append(c.items, item{to: ls, isSwitch: true, size: 5 + 4*len(ls)})
	return c
}

// done is the code's instructions.
func (c *code) done() []clrtest.Ins {
	at := map[string]int{}
	off := 0
	for _, it := range c.items {
		if it.label != "" {
			at[it.label] = off
		}
		off += it.size
	}
	var out []clrtest.Ins
	off = 0
	for _, it := range c.items {
		end := off + it.size
		switch {
		case it.label != "":
		case it.isSwitch:
			var ts []int32
			for _, l := range it.to {
				ts = append(ts, int32(at[l]-end))
			}
			out = append(out, clrtest.Switch(ts...))
		case it.to != nil:
			out = append(out, clrtest.Op(uint16(it.op), binary.LittleEndian.AppendUint32(nil, uint32(int32(at[it.to[0]]-end)))...))
		default:
			out = append(out, it.ins)
		}
		off = end
	}
	return out
}

func newCode() *code { return &code{} }
