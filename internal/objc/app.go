package objc

import (
	"maps"
	"slices"
	"strconv"
	"strings"
)

// App is an app's objects as its methods, run one after another, leave
// them: enough to follow what its screens show, from a notification
// posted to the text a label is given. A message to an object of the
// app's own classes runs the method. Of the system's own, an App knows
// notifications, blocks, which it runs at once, numbers, dictionaries
// and the texts of labels; any other object answers with one of which
// nothing is known. A method that can't be run, called by one that can,
// is passed over: it changes nothing.
//
// Each class has one object, called after it, and "+" and its name is
// the class itself.
type App struct {
	f       *File
	methods map[string]map[string]*Method // by class, a "+" before its name for its own, and name
	// Answer, if set, is asked first what a message to an Object gives:
	// nil, an int64, a string or an Object; false for one it doesn't know.
	Answer func(m Message) (any, bool)

	own       map[own]value
	observers []observer
	texts     []Text
	depth     int
	runs      int  // the methods run since Run was called
	steps     *int // the instructions run, by its clones too
}

// Message is a message sent to an Object. Each argument is a string if
// it is text or a number object, an Object, nil, or an int64.
type Message struct {
	To   Object
	Sel  string
	Args []any
}

// Text is a label's text: a string, or the Object the label was given.
type Text struct {
	View Object
	Text any
}

// own is a place in an object's own data.
type own struct {
	of   Object
	at   uint64
	size int
}

type observer struct {
	who       value
	sel, name string
}

type (
	dictionary map[string]value
	notice     struct{ object value }
)

const globals Object = "+globals" // what holds the app's own variables

const (
	maxDepth = 16
	maxRuns  = 4000
	// maxAppSteps limits the instructions an App and its clones run in all.
	maxAppSteps = 4_000_000
)

// App is f's app, before any of it is run.
func (f *File) App() *App {
	a := &App{f: f, methods: map[string]map[string]*Method{}, own: map[own]value{}, steps: new(int)}
	for _, m := range f.Methods {
		c := m.Class
		if m.Static {
			c = "+" + c
		}
		if a.methods[c] == nil {
			a.methods[c] = map[string]*Method{}
		}
		a.methods[c][m.Name] = m
	}
	return a
}

// Clone is a copy of a as it is now, which goes its own way.
func (a *App) Clone() *App {
	b := *a
	b.own, b.observers, b.texts = maps.Clone(a.own), slices.Clone(a.observers), slices.Clone(a.texts)
	return &b
}

func (a *App) restore(b *App) { a.own, a.observers, a.texts = b.own, b.observers, b.texts }

// Texts is the text each label has, in the order they were first given
// one.
func (a *App) Texts() []Text { return slices.Clone(a.texts) }

// Method is the method called name of the object or class called of; nil
// if the app has none.
func (a *App) Method(of Object, name string) *Method { return a.methods[string(of)][name] }

// Observes is whether an object is to be told of the notification name.
func (a *App) Observes(name string) bool {
	return slices.ContainsFunc(a.observers, func(o observer) bool { return o.name == name })
}

// Run runs m with args, each a string, an Object or an int64: what it
// returns, as Method.Run gives it, but for an object of which no more is
// known an Object. An error leaves a as it was.
func (a *App) Run(m *Method, args ...any) (any, error) {
	of := Object(m.Class)
	if m.Static {
		of = "+" + of
	}
	vs := []value{{obj: of}, {n: 1}}
	for _, x := range args {
		vs = append(vs, valueOf(x))
	}
	a.runs = 0
	s := &state{f: a.f, app: a, mem: map[place]value{}, writes: map[string]string{}}
	s.reg[31] = value{n: stack}
	out, err := a.run(s, m, vs)
	if err != nil {
		return nil, err
	}
	switch shape := m.Shape(); {
	case shape == "" || shape[0] == 'v':
		return nil, nil
	case shape[0] == 'd' || shape[0] == 'f':
		return s.result(shape[0])
	}
	return s.known(out), nil
}

func valueOf(x any) value {
	switch x := x.(type) {
	case nil:
		return value{}
	case int64:
		return value{n: uint64(x)}
	}
	return value{obj: x}
}

// known is v as a Message's argument.
func (s *state) known(v value) any {
	if t, ok := s.text(v); ok {
		return t
	}
	switch o := v.obj.(type) {
	case nil:
		if v.n == 0 {
			return nil
		}
		return int64(v.n)
	case Object:
		return o
	}
	return Object("")
}

// run runs m, its registers from 0 on holding args, from where s has
// come to: what it returns.
func (a *App) run(s *state, m *Method, args []value) (value, error) {
	if a.depth >= maxDepth || a.runs >= maxRuns {
		return value{}, runErr("too many methods, one from another")
	}
	a.depth++
	a.runs++
	defer func() { a.depth-- }()
	before := a.Clone()
	in := &state{f: s.f, app: a, mem: s.mem, vec: s.vec, writes: map[string]string{}}
	in.reg[31] = s.reg[31]
	copy(in.reg[:8], args)
	if err := in.run(m); err != nil {
		a.restore(before)
		return value{}, err
	}
	s.vec[0] = in.vec[0]
	return in.reg[0], nil
}

// send runs m, a method of the app's called by one, and sets register 0
// to what it returns.
func (a *App) send(s *state, m *Method, args []value) {
	shape := m.Shape()
	if shape != "" && strings.IndexByte("qQiIlLsS", shape[0]) >= 0 {
		// one that spreads a number at random: the number itself
		if n := strings.IndexAny(shape[1:], "qQiIlLsS"); n >= 0 && m.random() {
			s.after(args[2+n])
			return
		}
	}
	out, err := a.run(s, m, args)
	switch {
	case shape == "" || shape[0] == 'v':
		out = value{}
	case err != nil && len(m.Shape()) == 1 && shape[0] == object:
		out = value{obj: Object(m.Class + "." + m.Name)} // one of its own
	case err != nil:
		out = value{obj: Object("")}
	case shape[0] != object:
		if o, ok := out.obj.(Object); ok && strings.HasPrefix(string(o), m.Class+"+") { // of its own, never set
			out = value{}
		}
		switch shape[0] {
		case 'B':
			out.n &= 1
		case 'c', 'C':
			out.n &= 0xff
		}
	}
	s.after(out)
}

// random is whether m calls for a random number.
func (m *Method) random() bool {
	return slices.ContainsFunc(m.Sends(), func(s Send) bool {
		return s.Func == "_arc4random" || s.Func == "_arc4random_uniform" || s.Func == "_rand" || s.Func == "_random"
	})
}

// block runs the block v with args.
func (a *App) block(s *state, v value, args ...value) error {
	at := s.f.ptr(v.n + 16)
	if v.obj == nil && v.n >= stack/2 {
		f, err := s.load(v, 16, 8)
		if err != nil {
			return err
		}
		at = f.n
	}
	sec, i := s.f.in(at, "__text")
	if v.obj != nil || sec == nil {
		return runErr("a block it doesn't know")
	}
	m := &Method{Name: "block", At: at, f: s.f, code: sec.data[i:min(uint64(len(sec.data)), i+maxCode)]}
	a.run(s, m, append([]value{v}, args...)) // an error passes it over
	return nil
}

// load is what an object of the app's holds in its own data, or a global
// variable; false for any other place.
func (a *App) load(from value, off uint64, size int) (value, bool) {
	o, ok := from.obj.(Object)
	switch at := from.n + off; {
	case from.obj == nil:
		if at >= stack/2 {
			return value{}, false
		}
		if v, ok := a.own[own{globals, at, size}]; ok {
			return v, true
		}
		sec, _ := a.f.in(at, "")
		if sec == nil { // a global the file has no value for
			return value{}, at > a.f.base
		}
		if size != 8 {
			return value{}, false
		}
		switch sec.name {
		case "__objc_classrefs":
			name := ""
			if c := a.f.ptr(at); c != 0 {
				name = a.f.cstring(a.f.ptr(a.f.ptr(c+32)&^7 + 24))
			}
			return value{obj: Object("+" + name)}, true
		case "__got":
			return value{obj: Object("got+" + strconv.FormatUint(at, 16))}, true
		case "__const", "__data":
			if p := a.f.ptr(at); p != 0 {
				if _, ok := a.f.constant(p); ok {
					return value{n: p}, true
				}
			}
		}
		return value{}, false
	case !ok || o == "":
		return value{}, false
	}
	if v, ok := a.own[own{o, off, size}]; ok {
		return v, true
	}
	if size == 8 {
		return value{obj: o + Object("+"+strconv.FormatUint(off, 10))}, true
	}
	return value{}, true
}

func (a *App) store(to value, off uint64, size int, v value) bool {
	o, ok := to.obj.(Object)
	if at := to.n + off; to.obj == nil && at > a.f.base && at < stack/2 {
		o, ok, off = globals, true, at
	}
	if !ok || o == "" || v.obj != nil && size != 8 {
		return false
	}
	a.own[own{o, off, size}] = v
	return true
}

// call does the call of the library's function name; false for one that
// is done as in a run of one method.
func (a *App) call(s *state, name string) (bool, error) {
	switch name {
	case "_objc_msgSend":
		return a.message(s)
	case "_objc_msgSendSuper2":
		s.after(value{obj: Object("")})
	case "_dispatch_after":
		b := s.reg[2]
		s.after(value{})
		return true, a.block(s, b)
	case "_dispatch_async", "_dispatch_sync":
		b := s.reg[1]
		s.after(value{})
		return true, a.block(s, b)
	case "_dispatch_time", "_NSLog", "_objc_destroyWeak", "__Block_object_dispose", "_objc_enumerationMutation":
		s.after(value{})
	case "_objc_initWeak", "_objc_storeWeak":
		v := s.reg[1]
		err := s.store(s.reg[0], 0, 8, v)
		s.after(v)
		return true, err
	case "_objc_copyWeak":
		v, err := s.load(s.reg[1], 0, 8)
		if err == nil {
			err = s.store(s.reg[0], 0, 8, v)
		}
		s.after(value{})
		return true, err
	case "_objc_loadWeakRetained":
		v, err := s.load(s.reg[0], 0, 8)
		s.after(v)
		return true, err
	default:
		return false, nil
	}
	return true, nil
}

// message answers the message of register 1; false for one answered as
// in a run of one method.
func (a *App) message(s *state) (bool, error) {
	to := s.reg[0]
	if s.reg[1].obj != nil || to.obj == nil && to.n == 0 {
		return false, nil
	}
	sel := s.f.cstring(s.reg[1].n)
	n := strings.Count(sel, ":")
	if sel == "" || sel == "stringWithFormat:" || n > 6 {
		return false, nil
	}
	args := slices.Clone(s.reg[:2+n])
	arg := func(i int) value { return args[2+i] }
	who, isObject := to.obj.(Object)
	if isObject && a.Answer != nil {
		msg := Message{To: who, Sel: sel}
		for i := range n {
			msg.Args = append(msg.Args, s.known(arg(i)))
		}
		if out, ok := a.Answer(msg); ok {
			s.after(valueOf(out))
			return true, nil
		}
	}
	give := func(v value) (bool, error) { s.after(v); return true, nil }
	if isObject {
		if m := a.methods[string(who)][sel]; m != nil {
			if m.Static && m.Shape() == "@" { // a class's one object
				return give(value{obj: Object(m.Class)})
			}
			a.send(s, m, args)
			return true, nil
		}
	}
	switch o := to.obj.(type) {
	case dictionary:
		if k, ok := s.known(argOr(args)).(string); ok && (sel == "objectForKeyedSubscript:" || sel == "objectForKey:") {
			return give(o[k])
		}
	case notice:
		if sel == "object" {
			return give(o.object)
		}
	}
	switch sel {
	case "isKindOfClass:", "respondsToSelector:":
		return give(value{n: 1})
	case "boolValue":
		if t, ok := s.text(to); ok {
			if whole64(t) != 0 {
				return give(value{n: 1})
			}
			return give(value{})
		}
	case "numberWithBool:":
		if arg(0).obj == nil {
			return give(value{obj: number{strconv.FormatUint(arg(0).n&1, 10)}})
		}
	case "setText:":
		if isObject && who != "" {
			t := Text{who, s.known(arg(0))}
			if i := slices.IndexFunc(a.texts, func(x Text) bool { return x.View == who }); i >= 0 {
				a.texts[i] = t
			} else {
				a.texts = append(a.texts, t)
			}
		}
		return give(value{})
	case "addObserver:selector:name:object:":
		if name, ok := s.known(arg(2)).(string); ok && arg(1).obj == nil {
			a.observers = append(a.observers, observer{arg(0), s.f.cstring(arg(1).n), name})
		}
		return give(value{})
	case "postNotificationName:object:", "postNotificationName:object:userInfo:":
		name, ok := s.known(arg(0)).(string)
		if !ok {
			return true, runErr("a notification it can't tell")
		}
		for _, o := range slices.Clone(a.observers) {
			who, _ := o.who.obj.(Object)
			if m := a.methods[string(who)][o.sel]; o.name == name && m != nil {
				a.send(s, m, []value{o.who, {n: 1}, {obj: notice{arg(1)}}})
			}
		}
		return give(value{})
	case "enumerateObjectsUsingBlock:": // an object nothing is known of holds itself alone
		if isObject {
			b := arg(0)
			s.after(value{})
			return true, a.block(s, b, to, value{}, value{})
		}
	case "dictionaryWithObjects:forKeys:count:":
		d := dictionary{}
		for i := uint64(0); i < arg(2).n && i < 256; i++ {
			k, err := s.load(arg(1), 8*i, 8)
			if err != nil {
				return true, err
			}
			v, err := s.load(arg(0), 8*i, 8)
			if err != nil {
				return true, err
			}
			t, ok := s.known(k).(string)
			if !ok {
				return true, runErr("a dictionary's key it can't tell")
			}
			d[t] = v
		}
		return give(value{obj: d})
	}
	if isObject && !strings.HasPrefix(sel, "numberWith") && !strings.HasPrefix(sel, "stringWith") {
		s.vec[0] = 0
		return give(value{obj: Object("")})
	}
	return false, nil
}

// argOr is the first of a message's arguments, nil if it has none.
func argOr(args []value) value {
	if len(args) > 2 {
		return args[2]
	}
	return value{}
}
