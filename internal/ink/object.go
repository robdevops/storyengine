// Package ink reads compiled ink JSON (the format inklecate writes, ink
// versions 16 to 21) into a tree of runtime objects, and gives the
// program-level facts the compiler, the host model and the oracle runtime
// share: knots, global declarations, the globals read and written, and the
// constructs outside the supported subset.
//
// The object model follows the reference C# runtime closely: every object
// knows its parent container and its index there, and has a path string
// built the same way (Object.cs:28-60), so visit counts keyed by path
// agree with the reference runtime's.
package ink

import (
	"strconv"
)

// ObjKind is the kind of one runtime object.
type ObjKind uint8

// The object kinds, one per runtime class the JSON tokens map to
// (Json.cs:127-305).
const (
	KContainer    ObjKind = iota // an array: Content, Named, Flags (count flags)
	KText                        // "^x": Text
	KNewline                     // "\n"
	KGlue                        // "<>", "G<", "G>": Glue
	KCmd                         // a control command: Text is its name
	KNative                      // a native function: Text is its name ("L^" is "^")
	KInt                         // an integer value: Int
	KFloat                       // a float value: Float
	KBool                        // a boolean value (ink 20 and later): Int is 1 or 0
	KDivertTarget                // {"^->": path}: Target
	KVarPointer                  // {"^var": name, "ci": n}: Text, Int (context index, -1 if absent)
	KDivert                      // {"->"|"f()"|"->t->"|"x()": target}: Target or Text, Var, Cond, Call, ExArgs
	KChoice                      // {"*": path, "flg": n}: Target, Flags (choice flags)
	KVarRef                      // {"VAR?": name}: Text
	KCountRef                    // {"CNT?": path}: Target
	KAssign                      // {"VAR=" | "temp=": name, "re": true}: Text, Global, NewDecl
	KTag                         // {"#": text} (ink before 21): Text
	KList                        // {"list": {...}}: a list value, kept only as a kind
)

var kindNames = [...]string{
	KContainer:    "container",
	KText:         "text",
	KNewline:      "newline",
	KGlue:         "glue",
	KCmd:          "command",
	KNative:       "native",
	KInt:          "int",
	KFloat:        "float",
	KBool:         "bool",
	KDivertTarget: "divert target",
	KVarPointer:   "variable pointer",
	KDivert:       "divert",
	KChoice:       "choice point",
	KVarRef:       "variable reference",
	KCountRef:     "read count",
	KAssign:       "assignment",
	KTag:          "tag",
	KList:         "list",
}

func (k ObjKind) String() string {
	if int(k) < len(kindNames) {
		return kindNames[k]
	}
	return "kind(" + strconv.Itoa(int(k)) + ")"
}

// GlueKind says which way a glue joins.
type GlueKind uint8

// The glue kinds: "<>" is Bi, "G<" Left and "G>" Right.
const (
	GlueBi GlueKind = iota
	GlueLeft
	GlueRight
)

// CallKind is a divert's call kind, by the key that makes it.
type CallKind uint8

// Divert call kinds, in Object.Call, in the order the loader tries
// their keys.
const (
	CallNone     CallKind = iota // "->": a plain divert
	CallFunction                 // "f()": a function call
	CallTunnel                   // "->t->": a tunnel
	CallExternal                 // "x()": an external function
)

// callKeys are the JSON keys of the call kinds, by kind.
var callKeys = [...]string{CallNone: "->", CallFunction: "f()", CallTunnel: "->t->", CallExternal: "x()"}

// String is the kind's key, or "" for a plain divert (as Call was when
// it was the key itself).
func (k CallKind) String() string {
	if k == CallNone || int(k) >= len(callKeys) {
		return ""
	}
	return callKeys[k]
}

// Count flags on a container (Container.cs:88-128).
const (
	CountVisits    = 1
	CountTurns     = 2
	CountStartOnly = 4
)

// Choice point flags (ChoicePoint.cs).
const (
	ChoiceHasCondition     = 1
	ChoiceHasStartContent  = 2
	ChoiceHasChoiceOnly    = 4
	ChoiceInvisibleDefault = 8
	ChoiceOnceOnly         = 16
)

// Object is one runtime object. Which fields are set depends on Kind; the
// comment on each kind says which. The container fields (Name, Content,
// Named, NamedOnly) of an object that is not a container are shared by
// every loaded Program and must never be written.
type Object struct {
	// The small fields come first, packed into the first 16 bytes.
	Kind   ObjKind
	Glue   GlueKind // a glue's kind
	Var    bool     // a divert whose target is the variable named in Text
	Cond   bool     // a conditional divert
	Call   CallKind // a divert's call kind: CallNone, CallFunction, ...
	Global bool     // an assignment by "VAR=" rather than "temp="
	// NewDecl is set when the assignment has no "re" key (Json.cs:276): a
	// "temp=" that declares the temp, or a "VAR=" that declares the global
	// (as in "global decl"). A "VAR=" with "re" is a reassignment.
	NewDecl bool
	// num is the object's place in the depth-first walk from the root
	// (Walk's order), set by the loader: the number saved states and
	// value identities use.
	num    int32
	ExArgs int32 // an external call's argument count

	// Parent is the container holding this object, in its Content or as a
	// named-only child; nil for the root.
	Parent *Object
	// Index is the object's index in Parent.Content, or -1 for a
	// named-only child and for the root.
	Index int

	// Flags holds a container's count flags or a choice point's flags.
	Flags int

	Text   string  // text, command or native name, variable name, tag text
	Target string  // a path: divert, divert target, choice point, read count
	Int    int     // an int or bool value; a variable pointer's context index
	Float  float64 // a float value

	// body holds the fields only containers use (a choice point uses its
	// path). The loader gives all other objects the shared noBody, which
	// reads as empty and must stay so.
	*body // Name, Content, Named, NamedOnly and the path
}

// body is the part of an Object only containers use.
type body struct {
	// Name is a container's name: its "#n", or its key as a named-only
	// child. Empty for unnamed containers and other kinds.
	Name string
	// Content is a container's content, in order.
	Content []*Object
	// Named maps a container's names to its children: the named-only ones
	// and the content children carrying "#n" (Container.cs:136-144). It
	// is nil for a container with no names.
	Named map[string]*Object
	// NamedOnly is a container's named-only children, in file order.
	NamedOnly []*Object

	// path is a container's or choice point's path (Path); empty for others.
	path string
}

// noBody is the body of every loaded object but containers and choice
// points. It is never written.
var noBody = &body{}

// IsContainer reports whether o is a container.
func (o *Object) IsContainer() bool { return o != nil && o.Kind == KContainer }

// Path is the object's path string, built as in Object.cs:28-60: from the
// root down, each container's name if it has one, else the index in its
// parent's content, joined with dots. The root's path is "". The loader
// keeps the paths of containers and choice points, the ones play looks
// up; the others are built here from the parent's. This getter never
// writes, which keeps a loaded Program safe for concurrent readers.
func (o *Object) Path() string {
	if o.Kind == KContainer || o.Kind == KChoice || o.Parent == nil {
		return o.path
	}
	if o.Parent.Parent == nil {
		return o.pathPart()
	}
	return o.Parent.path + "." + o.pathPart()
}

// pathPart is o's own step in its path: a container's name if it has one,
// else its index in its parent's content.
func (o *Object) pathPart() string {
	if o.Kind == KContainer && o.Name != "" {
		return o.Name
	}
	return strconv.Itoa(o.Index)
}

// Root is the top container of the tree o is in.
func (o *Object) Root() *Object {
	for o.Parent != nil {
		o = o.Parent
	}
	return o
}

// Knot is the root's named-only child that o is in (o itself for a knot),
// or nil for objects directly in the root.
func (o *Object) Knot() *Object {
	for ; o != nil && o.Parent != nil; o = o.Parent {
		if o.Parent.Parent == nil && o.Index < 0 {
			return o
		}
	}
	return nil
}

// Walk calls fn for o and every object below it, depth first: a
// container's content in order, then its named-only children in file
// order. When fn returns false the children of that object are skipped.
func (o *Object) Walk(fn func(*Object) bool) {
	if !fn(o) || o.Kind != KContainer {
		return
	}
	for _, c := range o.Content {
		c.Walk(fn)
	}
	for _, c := range o.NamedOnly {
		c.Walk(fn)
	}
}

func (o *Object) String() string {
	if o == nil {
		return "<nil>"
	}
	s := o.Kind.String()
	switch o.Kind {
	case KText, KCmd, KNative, KVarRef, KAssign, KTag, KVarPointer:
		s += " " + strconv.Quote(o.Text)
	case KDivert:
		if o.Var {
			s += " to variable " + o.Text
		} else {
			s += " to " + o.Target
		}
	case KDivertTarget, KChoice, KCountRef:
		s += " " + o.Target
	case KInt, KBool:
		s += " " + strconv.Itoa(o.Int)
	case KFloat:
		s += " " + strconv.FormatFloat(o.Float, 'g', -1, 64)
	}
	return s + " at " + strconv.Quote(o.Path())
}
