package chatvm

import (
	"container/heap"
	"errors"
	"fmt"
	"math"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/clrvm"
	"github.com/robdevops/storyengine/internal/typedtext"
)

// ErrBudget is a chapter that takes more scheduler steps than the
// Machine's Budget.
var ErrBudget = errors.New("the chapter's coroutines run too long")

// DefaultBudget is the most scheduler steps a Machine takes in all when
// its Budget is 0: as many as the reference driver takes in a run.
const DefaultBudget = 2_000_000

// Chooser picks the answer, 1 to 3, to a choice of the three labels:
// the strings the chapter passes its wait for an answer, before the game
// numbers them. An error stops the run with that error.
type Chooser func(labels [3]string) (int, error)

// Machine plays a game's chapters, one after another, sharing the saved
// values, as one run of the game does. It is not safe for concurrent
// use. After any error from Run it can only be thrown away.
type Machine struct {
	// Budget is the most scheduler steps (a coroutine run to its next
	// yield is one) the Machine takes in all; 0 for DefaultBudget.
	Budget int64
	// Prefs are the saved values; set before a run, they make no event.
	Prefs Prefs
	// Events are the events recorded so far, in order.
	Events []Event
	// Counts are how many events of each kind there were, and how many
	// of these, which make no event: "co.other", a stubbed coroutine of
	// no role; "them.empty", an empty line of the partner's, skipped;
	// "guard.secrets", a call into a guarded class; "guard.random", a
	// random number, given as its low bound.
	Counts map[string]int
	// Stubs counts the calls of each stubbed method.
	Stubs map[*clr.Method]int

	g       *Game
	vm      *clrvm.VM
	table   map[string]clrvm.Func
	singles map[*clr.Type]*clrvm.Object
	guarded map[*clr.Type]bool

	now     int64
	seq     int64
	queue   timers
	steps   int64
	shown   bool // buttons shown, not yet answered
	chapter *clrvm.Object
	number  int
	choose  Chooser
	iters   map[*clr.Type]*iterator
	broken  error
	site    clrvm.Caller // of the choice put last
}

// New is a Machine for g, with no saved values.
func New(g *Game) *Machine {
	m := &Machine{g: g, Prefs: Prefs{}, Counts: map[string]int{}, Stubs: map[*clr.Method]int{},
		singles: map[*clr.Type]*clrvm.Object{}, guarded: map[*clr.Type]bool{}, iters: map[*clr.Type]*iterator{}}
	for _, t := range g.Guarded {
		m.guarded[t] = true
	}
	m.table = m.hostTable()
	m.vm = clrvm.New(g.dom, m)
	return m
}

// VM is the machine's interpreter.
func (m *Machine) VM() *clrvm.VM { return m.vm }

// Steps is how many scheduler steps the machine has taken.
func (m *Machine) Steps() int64 { return m.steps }

// Now is the time, in ms, on the chapter's clock.
func (m *Machine) Now() int64 { return m.now }

// NewChapter starts a chapter's clock at 0, as each chapter is a new
// scene; an error if a coroutine of the last is still waiting.
func (m *Machine) NewChapter() error {
	if m.broken != nil {
		return m.broken
	}
	if len(m.queue) != 0 {
		return errors.New("coroutines left from the last chapter")
	}
	m.now, m.shown = 0, false
	return nil
}

// Note records an event of the caller's at the clock's time.
func (m *Machine) Note(kind string, fields ...string) {
	m.record(Event{Kind: kind, Fields: fields})
}

func (m *Machine) record(e Event) {
	e.T = m.now
	m.Events = append(m.Events, e)
	m.Counts[e.Kind]++
}

// Run plays chapter i, by the index of the game's Code.Chapters, as
// chapter number n (in its end event), until no coroutine is left:
// a new object of the chapter's class, never set up, is woken (Unity's
// Awake) and its first coroutine started. Each choice is put to choose.
// The clock goes on from where it is: call NewChapter first for a new
// scene.
func (m *Machine) Run(i, n int, choose Chooser) error {
	if m.broken != nil {
		return m.broken
	}
	err := m.run(i, n, choose)
	if err != nil {
		m.broken = err
	}
	return err
}

func (m *Machine) run(i, n int, choose Chooser) error {
	if i < 0 || i >= len(m.g.Code.Chapters) {
		return fmt.Errorf("no chapter %d", i)
	}
	t := m.g.Code.Chapters[i].Type
	obj, err := m.vm.New(t)
	if err != nil {
		return err
	}
	m.chapter, m.number, m.choose = obj, n, choose
	if awake := m.awake(t); awake != nil {
		if _, err := m.vm.Call(awake, clrvm.ObjectValue(obj)); err != nil {
			return err
		}
	}
	it, err := m.vm.Call(m.g.Entries[i], clrvm.ObjectValue(obj))
	if err != nil {
		return err
	}
	if _, err := m.start(it); err != nil {
		return err
	}
	for len(m.queue) > 0 {
		tm := heap.Pop(&m.queue).(timer)
		m.now = tm.at
		if err := m.step(tm.t); err != nil {
			return err
		}
	}
	return nil
}

// awake is the Awake() of t or of its nearest base class that has one.
func (m *Machine) awake(t *clr.Type) *clr.Method {
	for c, i := t, 0; c != nil && i < maxDepth; i++ {
		for _, mt := range c.Methods {
			if mt.Name == "Awake" && !mt.Static() && mt.Sig != nil && len(mt.Sig.Params) == 0 && mt.Sig.Ret.Elem == clr.ElemVoid && mt.RVA != 0 {
				return mt
			}
		}
		c, _, _ = m.g.dom.Base(c)
	}
	return nil
}

// A task is a running coroutine: a game iterator, or a recorded one of
// a stub, played by the host.
type task struct {
	// site is where it was started as a coroutine from the game's code;
	// zero if not known.
	site    clrvm.Caller
	it      *clrvm.Object
	host    *hostCo
	done    bool
	waiters []*task
}

// hostCo is a recorded coroutine as the host plays it: its steps, each
// a wait or something done.
type hostCo struct {
	ops []hostOp
	i   int
}

type hostOp struct {
	wait int64 // with do nil, a wait of this many ms
	do   func() error
}

type timer struct {
	at, seq int64
	t       *task
}

// timers is a queue by time, then first in first out.
type timers []timer

func (q timers) Len() int { return len(q) }
func (q timers) Less(i, j int) bool {
	return q[i].at < q[j].at || q[i].at == q[j].at && q[i].seq < q[j].seq
}
func (q timers) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *timers) Push(x any)   { *q = append(*q, x.(timer)) }
func (q *timers) Pop() any {
	old := *q
	x := old[len(old)-1]
	*q = old[:len(old)-1]
	return x
}

func (m *Machine) at(t *task, when int64) {
	heap.Push(&m.queue, timer{at: when, seq: m.seq, t: t})
	m.seq++
}

// start makes a task of coroutine e and steps it at once, up to its
// first yield, as Unity does.
func (m *Machine) start(e clrvm.Value) (*task, error) {
	return m.startAt(e, clrvm.Caller{})
}

// startAt is start, of a coroutine started from site.
func (m *Machine) startAt(e clrvm.Value, site clrvm.Caller) (*task, error) {
	t := &task{site: site}
	switch {
	case e.AsObject() != nil:
		t.it = e.AsObject()
	case e.AsHandle() != nil:
		r, ok := e.AsHandle().(*recorded)
		if !ok {
			return nil, errors.New("a coroutine started of no iterator")
		}
		h, err := m.hostCoroutine(r)
		if err != nil {
			return nil, err
		}
		t.host = h
	default:
		return nil, errors.New("a coroutine started of null")
	}
	return t, m.step(t)
}

// step runs task t to its next yield, and queues it by what it yields.
func (m *Machine) step(t *task) error {
	budget := m.Budget
	if budget <= 0 {
		budget = DefaultBudget
	}
	if m.steps++; m.steps > budget {
		return ErrBudget
	}
	if h := t.host; h != nil {
		for ; h.i < len(h.ops); h.i++ {
			op := h.ops[h.i]
			if op.do == nil {
				h.i++
				m.at(t, m.now+op.wait)
				return nil
			}
			if err := op.do(); err != nil {
				return err
			}
		}
		m.finish(t)
		return nil
	}
	it, err := m.iterator(t.it.Type())
	if err != nil {
		return err
	}
	this := clrvm.ObjectValue(t.it)
	v, err := m.vm.CallVirt(it.next, this)
	if err != nil {
		return err
	}
	if more, ok := v.AsBool(); !ok || !more {
		m.finish(t)
		return nil
	}
	y, err := m.vm.CallVirt(it.current, this)
	if err != nil {
		return err
	}
	switch h := y.AsHandle().(type) {
	case nil:
		if y.Kind() != clrvm.KindNull {
			return fmt.Errorf("a coroutine yields a %s", y.Kind())
		}
		if err := m.maybeChoose(t); err != nil {
			return err
		}
		m.at(t, m.now)
	case *task:
		if h.done {
			m.at(t, m.now)
		} else {
			h.waiters = append(h.waiters, t)
		}
	case *waitFor:
		ms := msOf(h.secs)
		if ms > 0 {
			m.record(Event{Kind: "pause", Fields: []string{itoa(ms)}})
		}
		m.at(t, m.now+ms)
	default:
		return fmt.Errorf("a coroutine yields a %T", h)
	}
	return nil
}

func (m *Machine) finish(t *task) {
	t.done = true
	for _, w := range t.waiters {
		m.at(w, m.now)
	}
	t.waiters = nil
}

// maybeChoose puts a choice to the chooser, if task t yields while the
// buttons are shown and the chapter's answer is not yet set: the labels
// are the three strings t's iterator holds of its parameters.
func (m *Machine) maybeChoose(t *task) error {
	if !m.shown || m.chapter == nil {
		return nil
	}
	a, ok := m.chapter.Field(m.g.Code.Answer.Name)
	if n, isInt := a.AsInt(); !ok || !isInt || n != 0 {
		return nil
	}
	m.shown = false
	var labels []string
	for _, f := range t.it.Type().Fields {
		if f.Static() || f.Sig.Elem != clr.ElemString || containsAny(f.Name, "<$") {
			continue
		}
		v, _ := t.it.Field(f.Name)
		s, _ := v.AsString()
		labels = append(labels, s)
	}
	if len(labels) != 3 {
		return fmt.Errorf("a choice of %d labels", len(labels))
	}
	ls := [3]string{labels[0], labels[1], labels[2]}
	m.site = t.site
	if m.choose == nil {
		return errors.New("a choice with no chooser")
	}
	c, err := m.choose(ls)
	if err != nil {
		return err
	}
	if c < 1 || c > 3 {
		return fmt.Errorf("answer %d of 3", c)
	}
	m.record(Event{Kind: "choice", Fields: []string{ls[0], ls[1], ls[2], itoa(int64(c))}, Site: t.site})
	_, err = m.vm.CallVirt(m.g.Press, clrvm.ObjectValue(m.chapter), clrvm.Int(int32(c)))
	return err
}

func containsAny(s, chars string) bool {
	for _, r := range s {
		for _, c := range chars {
			if r == c {
				return true
			}
		}
	}
	return false
}

// msOf is a wait of s seconds in ms, as the reference rounds it: half
// away from zero.
func msOf(s float32) int64 { return int64(math.Round(float64(s) * 1000)) }

// iterator is an iterator type's MoveNext and Current.
type iterator struct{ next, current *clr.Method }

func (m *Machine) iterator(t *clr.Type) (*iterator, error) {
	if it, ok := m.iters[t]; ok {
		return it, nil
	}
	it := &iterator{next: moveNextOf(t)}
	for _, name := range []string{"System.Collections.IEnumerator.get_Current", "get_Current"} {
		for _, mt := range t.Methods {
			if it.current == nil && mt.Name == name && !mt.Static() && mt.Sig != nil && len(mt.Sig.Params) == 0 && mt.Sig.Ret.Elem == clr.ElemObject {
				it.current = mt
			}
		}
	}
	if it.next == nil || it.current == nil {
		return nil, fmt.Errorf("a coroutine of %s, which is no iterator", t)
	}
	m.iters[t] = it
	return it, nil
}

// hostCoroutine is the recorded coroutine r as the host plays it, by
// its role, as the reference driver does.
func (m *Machine) hostCoroutine(r *recorded) (*hostCo, error) {
	g := m.g
	str := func(i int) string {
		if i < len(r.args) {
			s, _ := r.args[i].AsString()
			return s
		}
		return ""
	}
	h := &hostCo{}
	wait := func(ms int64) { h.ops = append(h.ops, hostOp{wait: ms}) }
	do := func(f func() error) { h.ops = append(h.ops, hostOp{do: f}) }
	switch r.method {
	case g.Waits:
		do(func() error { return m.showWaits(h, r.args[0]) })
	case g.Sender:
		text := str(0)
		typ, _ := r.args[1].AsInt()
		before, _ := r.args[2].AsFloat()
		ms := msOf(before)
		do(func() error {
			if ms > 0 {
				m.record(Event{Kind: "pause", Fields: []string{itoa(ms)}})
			}
			return nil
		})
		wait(ms)
		do(func() error { m.post(typ, text); return nil })
	case g.Code.Writer:
		text := str(0)
		wait(0)
		do(func() error {
			steps, err := replySteps(text)
			if err != nil {
				return err
			}
			typed := typedOf(steps)
			for _, s := range steps {
				e := Event{Kind: s[0], Fields: s[1:]}
				if s[0] == "you" {
					e.Role, e.Typed = RolePlayer, &typed
				}
				m.record(e)
			}
			return nil
		})
		wait(0)
	case g.Scripted:
		text := str(0)
		if err := checkScripted(text); err != nil {
			return nil, err
		}
		wait(0)
		for _, s := range typedtext.Scripted(text) {
			for _, w := range s.Waits {
				wait(w.Milliseconds())
			}
			if s.Sent {
				final := s.Final
				wait(0)
				do(func() error {
					m.record(Event{Kind: "you", Fields: []string{final}, Role: RolePlayer})
					return nil
				})
			}
		}
	default:
		do(func() error { m.Counts["co.other"]++; return nil })
	}
	return h, nil
}

// showWaits records the partner's pauses of list l and adds a wait for
// each to h, after the op that runs it.
func (m *Machine) showWaits(h *hostCo, l clrvm.Value) error {
	ls, ok := l.AsHandle().(*list)
	if !ok {
		return errors.New("pauses of no list")
	}
	var spans []Span
	text := ""
	for i, v := range ls.items {
		o := v.AsObject()
		if o == nil || o.Type() != m.g.Pause {
			return errors.New("a pause of no pause type")
		}
		k, _ := o.Field(m.g.PauseKind.Name)
		d, _ := o.Field(m.g.PauseTime.Name)
		kind, _ := k.AsInt()
		secs, _ := d.AsFloat()
		name := fmt.Sprint(kind)
		if kind >= 0 && int(kind) < len(m.g.PauseKinds) {
			name = lower(m.g.PauseKinds[kind])
		}
		sp := Span{Kind: kind, Name: name, Ms: msOf(secs)}
		spans = append(spans, sp)
		if i > 0 {
			text += ","
		}
		text += sp.Name + ":" + itoa(sp.Ms)
	}
	m.record(Event{Kind: "waits", Fields: []string{text}, Spans: spans})
	var waits []hostOp
	for _, sp := range spans {
		waits = append(waits, hostOp{wait: sp.Ms})
	}
	h.ops = append(h.ops[:h.i+1], waits...)
	return nil
}

// post records a line of message type typ.
func (m *Machine) post(typ int32, text string) {
	kind, role := m.g.Kind(typ)
	if role == RolePartner && text == "" {
		m.Counts["them.empty"]++
		return
	}
	m.record(Event{Kind: kind, Fields: []string{text}, Role: role})
}
