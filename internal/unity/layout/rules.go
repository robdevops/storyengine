package layout

import (
	"slices"
	"strconv"
	"strings"

	"github.com/robdevops/storyengine/internal/unity"
)

// Kind is the kind of a Node or a Value.
type Kind uint8

// The kinds of node and value.
const (
	KindBool Kind = iota + 1
	KindInt
	KindUint
	KindFloat
	KindString
	// KindPPtr is a reference to an object, of a class that derives from
	// UnityEngine.Object.
	KindPPtr
	// KindList is an array or a List.
	KindList
	// KindStruct is a saved class or struct, or a script's own fields.
	KindStruct
)

// Node is how a type is saved.
type Node struct {
	Kind Kind
	// Prim is the stored type of a bool or number.
	Prim Prim
	// Type is the full name of the class, struct or enum, where there is
	// one; for a PPtr, of the field's declared class.
	Type string
	// Fields are a struct's saved fields, in order.
	Fields []Member
	// Elem is what a list holds.
	Elem *Node
	min  int // fewest bytes the node's data can take
}

// Member is a saved field of a struct.
type Member struct {
	Name string
	Node *Node
	// Align is whether the data after the field starts at a multiple of 4.
	Align bool
}

// Field is the struct's field called name, or nil.
func (n *Node) Field(name string) *Node {
	for _, m := range n.Fields {
		if m.Name == name {
			return m.Node
		}
	}
	return nil
}

// Layouts works out the layouts of the types of a Source, keeping each.
// It is not safe for use by more than one goroutine at a time.
type Layouts struct {
	src   Source
	unity unity.Version
	nodes int
	types map[typeKey]*Node
	// generics are the generic types given arguments, by the type, its
	// arguments and depth.
	generics map[genericKey]*Node
	// making is the types being worked out, which a struct can't hold
	// at the same depth: a guard against a Source that isn't consistent.
	making   map[typeKey]bool
	builtins map[string]*Node
}

type typeKey struct {
	t     Type
	depth int
}

type genericKey struct {
	t     Type
	args  string
	depth int
}

// New is the layouts of src's types, as Unity 2019.1 saves them.
func New(src Source) *Layouts { return NewFor(src, unity.Unity2019) }

// NewFor is the layouts of src's types, as Unity version v saves them.
func NewFor(src Source, v unity.Version) *Layouts {
	return &Layouts{src: src, unity: v, types: map[typeKey]*Node{}, generics: map[genericKey]*Node{},
		making: map[typeKey]bool{}, builtins: map[string]*Node{}}
}

// Script is the layout of the saved fields of script class name of
// namespace ns in assembly asm, with or without ".dll" as a MonoScript
// gives it: a MonoBehaviour's or ScriptableObject's data after its
// native header.
func (l *Layouts) Script(asm, ns, name string) (*Node, error) {
	if len(asm) > 4 && strings.EqualFold(asm[len(asm)-4:], ".dll") {
		asm = asm[:len(asm)-4]
	}
	t, ok := l.src.Lookup(asm, ns, name)
	if !ok {
		return nil, errorf("class %s not found", fullName(ns, name))
	}
	return l.Of(t)
}

// Of is the layout of the saved fields of t, as a script class or a
// saved struct at the top level.
func (l *Layouts) Of(t Type) (*Node, error) {
	return l.structOf(t, 0)
}

func (l *Layouts) node(n Node) (*Node, error) {
	if l.nodes++; l.nodes > maxNodes {
		return nil, errorf("more than %d layout nodes", maxNodes)
	}
	return &n, nil
}

// structOf is t's fields as a struct whose fields are at depth.
func (l *Layouts) structOf(t Type, depth int) (*Node, error) {
	k := typeKey{t, depth}
	if n, ok := l.types[k]; ok {
		return n, nil
	}
	if l.making[k] {
		return nil, errorf("%s holds itself", typeName(t))
	}
	l.making[k] = true
	defer delete(l.making, k)
	var ms []Member
	if err := l.fields(t, nil, depth, &ms, 0); err != nil {
		return nil, err
	}
	n, err := l.node(Node{Kind: KindStruct, Type: typeName(t), Fields: ms})
	if err != nil {
		return nil, err
	}
	for _, m := range ms {
		n.min += m.Node.min
	}
	l.types[k] = n
	return n, nil
}

func typeName(t Type) string { return fullName(t.Name()) }

// stops are the base classes whose fields aren't a script's or a saved
// class's.
var stops = [...][2]string{
	{"UnityEngine", "Object"}, {"UnityEngine", "Component"}, {"UnityEngine", "Behaviour"},
	{"UnityEngine", "MonoBehaviour"}, {"UnityEngine", "ScriptableObject"},
	{"System", "Object"}, {"System", "ValueType"},
}

func stop(e *TypeExpr) bool {
	for _, s := range stops {
		if e.Is(s[0], s[1]) {
			return true
		}
	}
	return false
}

// fields adds t's saved fields to ms, its base types' first, with args
// for t's type parameters.
func (l *Layouts) fields(t Type, args []*TypeExpr, depth int, ms *[]Member, bases int) error {
	if b, ok := t.Base(); ok && !stop(b) {
		if bases >= maxBases {
			return errorf("%s has more than %d base types", typeName(t), maxBases)
		}
		b = subst(b, args, 0)
		bt, ok := l.src.Lookup(b.Asm, b.Namespace, b.Name)
		if !ok || b.Kind != ExprNamed && b.Kind != ExprGeneric {
			return errorf("base %s of %s not found", b, typeName(t))
		}
		if err := l.fields(bt, b.Args, depth, ms, bases+1); err != nil {
			return err
		}
	}
	for _, f := range t.Fields() {
		if f.Static || f.Const || f.ReadOnly || f.NotSerialized || !f.Public && !f.SerializeField {
			continue
		}
		n, err := l.classify(subst(f.Type, args, 0), depth)
		if err != nil {
			return err
		}
		if n != nil {
			// Unity aligns after a field of a small primitive type.
			small := n.Prim != NoPrim && n.Prim.Size() < 4
			*ms = append(*ms, Member{Name: f.Name, Node: n, Align: small})
		}
	}
	return nil
}

// subst is e with each type parameter n replaced by args[n].
func subst(e *TypeExpr, args []*TypeExpr, depth int) *TypeExpr {
	if e == nil || len(args) == 0 || depth > maxBases {
		return e
	}
	switch e.Kind {
	case ExprVar:
		if e.Var >= 0 && e.Var < len(args) && args[e.Var] != nil {
			return args[e.Var]
		}
	case ExprArray:
		c := *e
		c.Elem = subst(e.Elem, args, depth+1)
		return &c
	case ExprGeneric:
		c := *e
		c.Args = make([]*TypeExpr, len(e.Args))
		for i, a := range e.Args {
			c.Args[i] = subst(a, args, depth+1)
		}
		return &c
	}
	return e
}

// classify is how a field of type e at depth is saved; nil if it isn't.
func (l *Layouts) classify(e *TypeExpr, depth int) (*Node, error) {
	if e == nil {
		return nil, nil
	}
	switch e.Kind {
	case ExprPrim:
		return l.prim(e.Prim, "")
	case ExprString:
		return l.node(Node{Kind: KindString, min: 4})
	case ExprArray:
		return l.list(e.Elem, depth)
	case ExprGeneric:
		if e.Is("System.Collections.Generic", "List`1") && len(e.Args) == 1 {
			return l.list(e.Args[0], depth)
		}
		// Before Unity 2020.1, no generic type but List is saved.
		if !l.unity.AtLeast(unity.Unity2020) {
			return nil, nil
		}
		return l.generic(e, depth)
	case ExprNamed:
		return l.named(e, depth)
	}
	return nil, nil
}

func (l *Layouts) prim(p Prim, typ string) (*Node, error) {
	k := KindInt
	switch p {
	case Bool:
		k = KindBool
	case UInt8, UInt16, UInt32, UInt64, Char:
		k = KindUint
	case Float32, Float64:
		k = KindFloat
	case NoPrim:
		return nil, nil
	}
	if p.Size() == 0 {
		return nil, nil
	}
	return l.node(Node{Kind: k, Prim: p, Type: typ, min: p.Size()})
}

// list is an array or List of e; nil if not saved, as arrays of arrays
// aren't.
func (l *Layouts) list(e *TypeExpr, depth int) (*Node, error) {
	if e == nil || e.Kind == ExprArray {
		return nil, nil
	}
	el, err := l.classify(e, depth)
	if el == nil || err != nil || el.Kind == KindList {
		return nil, err
	}
	return l.node(Node{Kind: KindList, Elem: el, min: 4})
}

// named is how a field of class, struct or enum e is saved.
func (l *Layouts) named(e *TypeExpr, depth int) (*Node, error) {
	if e.Namespace == "UnityEngine" {
		if b, ok := builtins[e.Name]; ok {
			return l.builtin(e.Name, b)
		}
		if e.Name == "GUIStyle" {
			return nil, errorf("%s is not read", e)
		}
	}
	t, ok := l.src.Lookup(e.Asm, e.Namespace, e.Name)
	if !ok {
		return nil, errorf("%s not found", e)
	}
	obj, err := l.derives(t, "UnityEngine", "Object")
	if err != nil {
		return nil, err
	}
	if obj {
		return l.node(Node{Kind: KindPPtr, Type: typeName(t), min: 12})
	}
	if p, ok := t.Enum(); ok {
		return l.prim(p, typeName(t))
	}
	if ok, err := l.saved(t, depth); !ok || err != nil {
		return nil, err
	}
	return l.structOf(t, depth+1)
}

// generic is how a field of generic type e, given its arguments, is
// saved, from Unity 2020.1 on: as a named type is, its type parameters
// given by e.
func (l *Layouts) generic(e *TypeExpr, depth int) (*Node, error) {
	if e.Namespace == "System" || strings.HasPrefix(e.Namespace, "System.") {
		return nil, nil // the runtime's own, as Dictionary, are never saved
	}
	t, ok := l.src.Lookup(e.Asm, e.Namespace, e.Name)
	if !ok {
		return nil, errorf("%s not found", e)
	}
	obj, err := l.derives(t, "UnityEngine", "Object")
	if err != nil {
		return nil, err
	}
	if obj {
		return l.node(Node{Kind: KindPPtr, Type: typeName(t), min: 12})
	}
	if ok, err := l.saved(t, depth); !ok || err != nil {
		return nil, err
	}
	k := genericKey{t, e.String(), depth + 1}
	if n, ok := l.generics[k]; ok {
		return n, nil
	}
	tk := typeKey{t, depth + 1}
	if l.making[tk] {
		return nil, errorf("%s holds itself", e)
	}
	l.making[tk] = true
	defer delete(l.making, tk)
	var ms []Member
	if err := l.fields(t, e.Args, depth+1, &ms, 0); err != nil {
		return nil, err
	}
	n, err := l.node(Node{Kind: KindStruct, Type: e.String(), Fields: ms})
	if err != nil {
		return nil, err
	}
	for _, m := range ms {
		n.min += m.Node.min
	}
	l.generics[k] = n
	return n, nil
}

// saved reports whether a class or struct t, not an object's, held at
// depth, is saved: not a delegate, nor abstract, an interface, the
// runtime's own, nor one too deep.
func (l *Layouts) saved(t Type, depth int) (bool, error) {
	ns, _ := t.Name()
	del, err := l.derives(t, "System", "Delegate")
	switch {
	case err != nil:
		return false, err
	case del, !t.Serializable(), t.Abstract(), t.Interface(),
		ns == "System", len(ns) > 7 && ns[:7] == "System.", depth >= MaxDepth:
		return false, nil
	}
	return true, nil
}

// derives reports whether t is or derives from type name of namespace
// ns. A base that names it counts even if the Source hasn't it; any
// other base the Source hasn't is ErrFormat, but for the runtime's own.
func (l *Layouts) derives(t Type, ns, name string) (bool, error) {
	for range maxBases {
		if a, b := t.Name(); a == ns && b == name {
			return true, nil
		}
		e, ok := t.Base()
		if !ok {
			return false, nil
		}
		if e.Is(ns, name) {
			return true, nil
		}
		next, ok := l.src.Lookup(e.Asm, e.Namespace, e.Name)
		if !ok {
			if e.Namespace == "System" {
				return false, nil
			}
			return false, errorf("base %s of %s not found", e, typeName(t))
		}
		t = next
	}
	return false, errorf("%s has more than %d base types", typeName(t), maxBases)
}

// field is a builtin's field: its name and stored type, a nested
// builtin, a list of one or neither.
type field struct {
	name    string
	prim    Prim
	builtin string
	list    bool
	align   bool
}

func floats(names ...string) []field {
	fs := make([]field, len(names))
	for i, n := range names {
		fs[i] = field{name: n, prim: Float32}
	}
	return fs
}

func ints(names ...string) []field {
	fs := make([]field, len(names))
	for i, n := range names {
		fs[i] = field{name: n, prim: Int32}
	}
	return fs
}

// builtins are the UnityEngine structs Unity saves in its own way, by
// their names in that namespace.
var builtins = map[string][]field{
	"Vector2":    floats("x", "y"),
	"Vector3":    floats("x", "y", "z"),
	"Vector4":    floats("x", "y", "z", "w"),
	"Quaternion": floats("x", "y", "z", "w"),
	"Color":      floats("r", "g", "b", "a"),
	"Rect":       floats("x", "y", "width", "height"),
	"Bounds":     {{name: "m_Center", builtin: "Vector3"}, {name: "m_Extent", builtin: "Vector3"}},
	"Matrix4x4":  matrix(),
	"Vector2Int": ints("x", "y"),
	"Vector3Int": ints("x", "y", "z"),
	"RectInt":    ints("x", "y", "width", "height"),
	"BoundsInt":  {{name: "m_Position", builtin: "Vector3Int"}, {name: "m_Size", builtin: "Vector3Int"}},
	"RectOffset": ints("m_Left", "m_Right", "m_Top", "m_Bottom"),
	"LayerMask":  {{name: "m_Bits", prim: UInt32}},
	// Color32 is a single 32-bit number holding its four channels.
	"Color32": {{name: "rgba", prim: UInt32}},
	"AnimationCurve": {
		{name: "m_Curve", builtin: "Keyframe", list: true},
		{name: "m_PreInfinity", prim: Int32}, {name: "m_PostInfinity", prim: Int32},
		{name: "m_RotationOrder", prim: Int32},
	},
	"Keyframe": append(floats("time", "value", "inSlope", "outSlope"),
		field{name: "weightedMode", prim: Int32}, field{name: "inWeight", prim: Float32},
		field{name: "outWeight", prim: Float32}),
	"Gradient": gradient(),
}

func matrix() []field {
	var names []string
	for r := range 4 {
		for c := range 4 {
			names = append(names, "e"+strconv.Itoa(r)+strconv.Itoa(c))
		}
	}
	return floats(names...)
}

// gradient is a Gradient's fields: eight colours, their times and their
// alphas' times out of 65535, a mode and how many of each are used.
func gradient() []field {
	var fs []field
	for i := range 8 {
		fs = append(fs, field{name: "key" + strconv.Itoa(i), builtin: "Color"})
	}
	for _, p := range []string{"ctime", "atime"} {
		for i := range 8 {
			fs = append(fs, field{name: p + strconv.Itoa(i), prim: UInt16})
		}
	}
	return append(fs, field{name: "m_Mode", prim: Int32}, field{name: "m_NumColorKeys", prim: UInt8},
		field{name: "m_NumAlphaKeys", prim: UInt8, align: true})
}

// Fields of builtins that versions of Unity before some save otherwise.
const (
	keyframeUnweighted = 4  // a Keyframe's fields before Unity 2018.1: no weights
	gradientKeys       = 8  // a Gradient's colours, Color32s before Unity 5.6
	gradientMode       = 24 // a Gradient's mode, from Unity 5.5 on, after its keys and times
)

// versioned is builtin name's fields fs as the layouts' version of
// Unity saves them.
func (l *Layouts) versioned(name string, fs []field) []field {
	switch {
	case name == "Keyframe" && !l.unity.AtLeast(unity.Unity2018):
		return fs[:keyframeUnweighted]
	case name == "Gradient" && !l.unity.AtLeast(unity.Unity5_6):
		out := slices.Clone(fs)
		for i := range gradientKeys {
			out[i].builtin = "Color32"
		}
		if !l.unity.AtLeast(unity.Unity5_5) {
			out = slices.Delete(out, gradientMode, gradientMode+1)
		}
		return out
	}
	return fs
}

// builtin is the layout of builtin struct name.
func (l *Layouts) builtin(name string, fs []field) (*Node, error) {
	if n, ok := l.builtins[name]; ok {
		return n, nil
	}
	n, err := l.node(Node{Kind: KindStruct, Type: "UnityEngine." + name})
	if err != nil {
		return nil, err
	}
	defer func() {
		if err == nil {
			l.builtins[name] = n
		}
	}()
	for _, f := range l.versioned(name, fs) {
		var m *Node
		switch {
		case f.builtin != "":
			m, err = l.builtin(f.builtin, builtins[f.builtin])
		default:
			m, err = l.prim(f.prim, "")
		}
		if err == nil && f.list {
			m, err = l.node(Node{Kind: KindList, Elem: m, min: 4})
		}
		if err != nil {
			return nil, err
		}
		n.Fields = append(n.Fields, Member{Name: f.name, Node: m, Align: f.align})
		n.min += m.min
	}
	return n, nil
}
