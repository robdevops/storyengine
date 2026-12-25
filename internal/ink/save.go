package ink

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"sort"
)

// This file saves and restores the whole runtime state, as compact JSON.
// Objects are named by their number in the program's walk order, so a
// saved state is only for the program it was saved from: it carries the
// program's digest, and Restore refuses any other. The encoding is
// deterministic: the same state always gives the same bytes.

// saveFormat is the version of the saved state's format.
const saveFormat = 1

type savedValue struct {
	K  ValueKind `json:"k"`
	N  int       `json:"n,omitempty"` // an int, or a float's IEEE bits
	S  string    `json:"s,omitempty"`
	ID int64     `json:"id,omitempty"`
}

type savedVar struct {
	Name string     `json:"n"`
	V    savedValue `json:"v"`
}

type savedOut struct {
	K outKind    `json:"k"`
	S string     `json:"s,omitempty"`
	G int        `json:"g,omitempty"` // glue: object number + 1
	V savedValue `json:"v,omitzero"`
}

type savedThread struct {
	Cont  int        `json:"c"` // object number, -1 for none
	Idx   int        `json:"i"`
	Expr  bool       `json:"x,omitempty"`
	Temps []savedVar `json:"t,omitempty"`
	Prev  int        `json:"p"`
}

type savedChoice struct {
	CP   int         `json:"cp"`
	Text string      `json:"s"`
	Th   savedThread `json:"th"`
}

type savedState struct {
	Format   int            `json:"format"`
	Program  string         `json:"program"`
	Th       savedThread    `json:"th"`
	Eval     []savedValue   `json:"eval,omitempty"`
	Out      []savedOut     `json:"out,omitempty"`
	Choices  []savedChoice  `json:"choices,omitempty"`
	Visits   map[string]int `json:"visits,omitempty"`
	Turns    map[string]int `json:"turns,omitempty"`
	Turn     int            `json:"turn"`
	Globals  []savedVar     `json:"globals,omitempty"`
	Diverted int            `json:"diverted"`
	Safe     bool           `json:"safe,omitempty"`
	Errs     []string       `json:"errs,omitempty"`
	Stop     EndKind        `json:"stop,omitempty"`
	Serial   int64          `json:"serial,omitempty"`
	Seed     int32          `json:"seed,omitempty"`
	Random   int32          `json:"random,omitempty"`
}

func saveValue(v Value) savedValue {
	sv := savedValue{K: v.Kind, N: v.Int, S: v.Str, ID: v.id}
	if v.Kind == ValFloat {
		sv.N = int(math.Float32bits(v.Float))
	}
	return sv
}

func saveVars(m vars) []savedVar {
	out := make([]savedVar, 0, len(m))
	for k, v := range m {
		out = append(out, savedVar{k, saveValue(v)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (s *State) objNum(o *Object) int {
	if o == nil {
		return -1
	}
	return int(o.num)
}

func (s *State) saveThread(th thread) savedThread {
	return savedThread{Cont: s.objNum(th.cont), Idx: th.idx, Expr: th.inExpr, Temps: saveVars(th.temps), Prev: s.objNum(th.prev)}
}

// State returns the whole runtime state, to give to Restore: the
// pointer, the previous object, evaluation mode and temps, the
// evaluation stack, the output, the pending choices with the callstack
// each keeps, the globals, visit counts and turn indices, the turn index
// and any errors.
func (s *State) State() []byte {
	c := s.c
	st := savedState{
		Format:   saveFormat,
		Program:  s.p.Digest(),
		Th:       s.saveThread(thread{cont: c.cont, idx: c.idx, inExpr: c.inExpr, temps: c.temps, prev: c.prev}),
		Turn:     c.turn,
		Globals:  saveVars(c.globals),
		Diverted: s.objNum(c.diverted),
		Safe:     c.safeExit,
		Errs:     c.errs,
		Stop:     c.stop,
		Serial:   c.serial,
		Seed:     c.seed,
		Random:   c.random,
	}
	for _, v := range c.eval {
		st.Eval = append(st.Eval, saveValue(v))
	}
	for _, it := range c.out {
		so := savedOut{K: it.kind, S: it.text}
		if it.glue != nil {
			so.G = s.objNum(it.glue) + 1
		}
		if it.kind == outValue {
			so.V = saveValue(it.val)
		}
		st.Out = append(st.Out, so)
	}
	for _, ch := range c.choices {
		st.Choices = append(st.Choices, savedChoice{CP: s.objNum(ch.cp), Text: ch.text, Th: s.saveThread(ch.th)})
	}
	if len(c.visits) > 0 {
		st.Visits = c.visits
	}
	if len(c.turns) > 0 {
		st.Turns = c.turns
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(st); err != nil {
		panic(err) // every field encodes
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n"))
}

// Restore makes a play of p from a state State returned for p.
func Restore(p *Program, data []byte) (*State, error) {
	info := p.runtime()
	if info.refuse != nil {
		return nil, info.refuse
	}
	var st savedState
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&st); err != nil {
		return nil, fmt.Errorf("ink: saved state: %w", err)
	}
	if st.Format != saveFormat {
		return nil, fmt.Errorf("ink: saved state format %d, want %d", st.Format, saveFormat)
	}
	if st.Program != p.Digest() {
		return nil, fmt.Errorf("ink: the saved state is for another program")
	}
	s := &State{p: p, info: info}
	r := restorer{s: s}
	c := &core{
		turn: st.Turn, safeExit: st.Safe, stop: st.Stop, serial: st.Serial, seed: st.Seed, random: st.Random,
		errs:    append([]string(nil), st.Errs...),
		visits:  cloneMap(st.Visits),
		turns:   cloneMap(st.Turns),
		globals: r.vars(st.Globals),
		shared:  &cowFlags{},
	}
	th := r.thread(st.Th)
	c.cont, c.idx, c.inExpr, c.temps, c.prev = th.cont, th.idx, th.inExpr, th.temps, th.prev
	c.diverted = r.obj(st.Diverted, anyKind)
	for _, v := range st.Eval {
		c.eval = append(c.eval, r.value(v))
	}
	for _, so := range st.Out {
		it := outItem{kind: so.K, text: so.S}
		switch so.K {
		case outText, outBegin:
		case outGlue:
			it.glue = r.obj(so.G-1, KGlue)
			if it.glue == nil {
				r.bad("a glue item names no glue")
			}
		case outValue:
			it.val = r.value(so.V)
		default:
			r.bad("unknown output item kind %d", so.K)
		}
		c.out = append(c.out, it)
	}
	for _, sc := range st.Choices {
		cp := r.obj(sc.CP, KChoice)
		if cp == nil {
			r.bad("a pending choice names no choice point")
		}
		c.choices = append(c.choices, pending{cp: cp, text: sc.Text, th: r.thread(sc.Th)})
	}
	if c.turn < -1 {
		r.bad("turn index %d", c.turn)
	}
	for _, n := range c.visits {
		if n < 0 {
			r.bad("negative visit count %d", n)
		}
	}
	for _, n := range c.turns {
		if n < -1 {
			r.bad("turn index %d", n)
		}
	}
	if c.stop < EndNone || c.stop > EndError {
		r.bad("unknown end kind %d", c.stop)
	}
	if r.err != nil {
		return nil, r.err
	}
	s.c = c
	return s, nil
}

// restorer checks a saved state's references as it rebuilds them.
type restorer struct {
	s   *State
	err error
}

func (r *restorer) bad(format string, args ...any) {
	if r.err == nil {
		r.err = fmt.Errorf("ink: saved state: "+format, args...)
	}
}

// anyKind, given to obj, takes an object of any kind.
const anyKind ObjKind = 255

// Compile-time guard: every real kind stays below anyKind.
var _ = [int(anyKind) - len(kindNames)]struct{}{}

// obj returns object number n, which must be of kind k (anyKind for
// any), or nil for -1.
func (r *restorer) obj(n int, k ObjKind) *Object {
	if n == -1 {
		return nil
	}
	if n < 0 || n >= len(r.s.info.objs) {
		r.bad("object %d out of range", n)
		return nil
	}
	o := r.s.info.objs[n]
	if k != anyKind && o.Kind != k {
		r.bad("object %d is a %v, not a %v", n, o.Kind, k)
		return nil
	}
	return o
}

func (r *restorer) value(sv savedValue) Value {
	if sv.K > ValVoid {
		r.bad("unknown value kind %d", sv.K)
	}
	v := Value{Kind: sv.K, Int: sv.N, Str: sv.S, id: sv.ID}
	if sv.K == ValInt && int(int32(sv.N)) != sv.N {
		r.bad("int %d out of the 32-bit range", sv.N)
	}
	if sv.K == ValFloat {
		if sv.N < 0 || sv.N > math.MaxUint32 {
			r.bad("float bits %d out of range", sv.N)
		}
		v.Int, v.Float = 0, math.Float32frombits(uint32(sv.N))
	}
	return v
}

func (r *restorer) vars(list []savedVar) vars {
	m := vars{}
	for _, v := range list {
		m[v.Name] = r.value(v.V)
	}
	return m
}

func (r *restorer) thread(st savedThread) thread {
	th := thread{idx: st.Idx, inExpr: st.Expr, temps: r.vars(st.Temps), prev: r.obj(st.Prev, anyKind)}
	th.cont = r.obj(st.Cont, KContainer)
	if th.idx < 0 {
		r.bad("negative content index %d", th.idx)
	}
	if th.cont != nil && th.idx > len(th.cont.Content) {
		r.bad("content index %d past the end of a container of %d", th.idx, len(th.cont.Content))
	}
	return th
}
