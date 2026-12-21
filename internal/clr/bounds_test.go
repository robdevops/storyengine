package clr

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"
	"time"
)

// damaged is an assembly with tables of the given row counts, all zero,
// and a function that sets a cell: row r from 1, column c.
func damaged(t *testing.T, rows map[int]uint32, strs []byte) (*Assembly, func(tb, r, c int, v uint32)) {
	h := make([]byte, 24)
	h[4] = 2
	var valid uint64
	size := 0
	for tb, n := range rows {
		valid |= 1 << tb
		size += int(n) * 4 * len(schema[tb])
	}
	binary.LittleEndian.PutUint64(h[8:], valid)
	for tb := range nTables {
		if valid&(1<<tb) != 0 {
			h = binary.LittleEndian.AppendUint32(h, rows[tb])
		}
	}
	a := &Assembly{strs: strs, budget: 8*int64(len(h)+size+len(strs)) + MaxCode, strMemo: map[uint32]string{},
		usMemo: map[uint32]string{}, specs: map[uint32]*Sig{}, code: map[uint32][]Instr{}, members: map[uint32]*Member{}}
	if err := a.tabs.read(append(h, make([]byte, size)...)); err != nil {
		t.Fatal(err)
	}
	put := func(tb, r, c int, v uint32) {
		x := &a.tabs[tb]
		o := (r-1)*x.size + int(x.off[c])
		if x.wide[c] || schema[tb][c] == fx(4) {
			binary.LittleEndian.PutUint32(x.data[o:], v)
		} else {
			binary.LittleEndian.PutUint16(x.data[o:], uint16(v))
		}
	}
	return a, put
}

func quick(t *testing.T, what string, start time.Time) {
	t.Helper()
	if el := time.Since(start); el > 5*time.Second {
		t.Errorf("%s: took %v", what, el)
	}
}

// TestDeepRefs: references nested in references, far deeper than any
// sound file's, fail without running out of stack; shallow ones resolve.
func TestDeepRefs(t *testing.T) {
	n := 1 << 20
	a, put := damaged(t, map[int]uint32{tTypeRef: uint32(n)}, nil)
	for r := 2; r <= n; r++ {
		put(tTypeRef, r, 0, uint32(r-1)<<2|3) // nested in the one before
	}
	start := time.Now()
	if err := a.build(); err != nil {
		t.Fatal(err)
	}
	if a.typeName(tTypeRef, uint32(n)) != nil {
		t.Errorf("a reference %d deep", n)
	}
	if a.typeName(tTypeRef, maxDepth) == nil {
		t.Errorf("a reference %d deep failed", maxDepth)
	}
	quick(t, "deep references", start)
}

// TestOverlap: type lists that overlap again and again are read as lists
// that follow one another, so the work stays within the tables' size.
func TestOverlap(t *testing.T) {
	nt, nm := 1<<16, 1<<16
	a, put := damaged(t, map[int]uint32{tTypeDef: uint32(nt), tField: uint32(nm), tMethod: uint32(nm), tParam: uint32(nm)}, nil)
	for r := 1; r <= nt; r++ {
		put(tTypeDef, r, 4, uint32(1+(r%2)*(nm-1)))
		put(tTypeDef, r, 5, uint32(1+(r%2)*(nm-1)))
	}
	for r := 1; r <= nm; r++ {
		put(tMethod, r, 5, uint32(1+(r%2)*(nm-1)))
		put(tParam, r, 1, 1)
	}
	start := time.Now()
	a.build() // the signatures are missing: what matters is the time
	quick(t, "overlapping lists", start)
	fields, params := 0, 0
	for _, ty := range a.Types {
		if ty != nil {
			fields += len(ty.Fields)
		}
	}
	for _, m := range a.methods {
		if m != nil {
			params += len(m.Params)
		}
	}
	if fields > nm || params > nm {
		t.Errorf("%d fields, %d parameters", fields, params)
	}
}

// TestLongNames: a name longer than .NET allows is a damaged file, found
// without copying it for every type that has it.
func TestLongNames(t *testing.T) {
	nt := 1 << 16
	strs := append(append([]byte{0}, bytes.Repeat([]byte("Bob"), 1<<20)...), 0)
	a, put := damaged(t, map[int]uint32{tTypeDef: uint32(nt)}, strs)
	for r := 1; r <= nt; r++ {
		put(tTypeDef, r, 1, 1)
	}
	start := time.Now()
	if err := a.build(); !errors.Is(err, ErrFormat) {
		t.Errorf("long names: %v", err)
	}
	quick(t, "long names", start)
}

// TestExtraDataPastEnd: a tables stream that ends where its extra data
// should be is a damaged file, not a crash.
func TestExtraDataPastEnd(t *testing.T) {
	h := make([]byte, 24)
	h[6] = heapExtraData
	var ts tables
	if err := ts.read(h); !errors.Is(err, ErrFormat) {
		t.Errorf("extra data past the end: %v", err)
	}
	if err := ts.read(append(h, make([]byte, extraDataSize)...)); err != nil {
		t.Errorf("extra data at the end: %v", err)
	}
}
