package clr

import "strings"

// TypeName names a type, as a signature or a reference gives it: defined
// in the same assembly or in another.
type TypeName struct {
	// Assembly is the defining assembly's name, as the reference gives it.
	Assembly string
	// Namespace and Name are the type's own; a nested type has Outer, and
	// usually no namespace.
	Namespace, Name string
	Outer           *TypeName

	def      *Type // when defined in the assembly that refers to it
	ns, path string
	fixed    bool // ns and path are Full's
}

// Full is the namespace of the outermost type, and the names from it in,
// joined by slashes: how Lookup finds a type.
func (n *TypeName) Full() (ns, name string) {
	if n == nil {
		return "", ""
	}
	if n.fixed {
		return n.ns, n.path
	}
	ns, name, _ = n.full()
	return ns, name
}

// full is Full, and false if the name is longer than maxName.
func (n *TypeName) full() (ns, path string, ok bool) {
	if n.Outer == nil {
		return n.Namespace, n.Name, len(n.Namespace)+len(n.Name) <= maxName
	}
	if o := n.Outer; o.fixed {
		ok = len(o.ns)+len(o.path)+1+len(n.Name) <= maxName
		if !ok {
			return o.ns, n.Name, false
		}
		return o.ns, o.path + "/" + n.Name, true
	}
	path = n.Name
	o := n
	for i := 0; o.Outer != nil && i < maxDepth; i++ {
		o = o.Outer
		if len(o.Name)+len(path) >= maxName {
			return o.Namespace, path, false
		}
		path = o.Name + "/" + path
	}
	return o.Namespace, path, len(o.Namespace)+len(path) <= maxName
}

// fix keeps n's full name, once its outer types are known, so that it is
// worked out only once; false if it is too long.
func (n *TypeName) fix() bool {
	n.fixed = false
	ns, path, ok := n.full()
	if !ok {
		return false
	}
	n.ns, n.path, n.fixed = ns, path, true
	return true
}

// Is reports whether n is type name of namespace ns, nested ones written
// "Outer/Inner".
func (n *TypeName) Is(ns, name string) bool {
	a, b := n.Full()
	return a == ns && b == name
}

// String is n's full name, "Namespace.Outer/Inner".
func (n *TypeName) String() string {
	ns, name := n.Full()
	if ns == "" {
		return name
	}
	return ns + "." + name
}

// Type flags.
const (
	TypeInterface    = 0x20
	TypeAbstract     = 0x80
	TypeSealed       = 0x100
	TypeSerializable = 0x2000
)

// Type is a type an assembly defines.
type Type struct {
	Assembly *Assembly
	// Namespace and Name are its own; a nested type has Outer, and usually
	// no namespace.
	Namespace, Name string
	Flags           uint32
	Outer           *Type
	Nested          []*Type
	// Extends is its base type; nil for none, as for interfaces and
	// System.Object.
	Extends *Sig
	Fields  []*Field
	Methods []*Method
	// Generics are its type parameters' names.
	Generics []string
	Attrs    []Attr
	// Ref is the type's name, as its own assembly's signatures refer to it.
	Ref *TypeName
}

// Full is the type's namespace and name, as TypeName.Full.
func (t *Type) Full() (ns, name string) { return t.Ref.Full() }

// Is reports whether t is type name of namespace ns.
func (t *Type) Is(ns, name string) bool { return t.Ref.Is(ns, name) }

func (t *Type) String() string { return t.Ref.String() }

// Interface reports whether t is an interface.
func (t *Type) Interface() bool { return t.Flags&TypeInterface != 0 }

// Abstract reports whether t is abstract.
func (t *Type) Abstract() bool { return t.Flags&TypeAbstract != 0 }

// Serializable reports whether t is marked [Serializable].
func (t *Type) Serializable() bool { return t.Flags&TypeSerializable != 0 }

// Has reports whether t has an attribute of type name of namespace ns.
func (t *Type) Has(ns, name string) bool { return hasAttr(t.Attrs, ns, name) }

// Method is t's method called name, the first if more; nil if none.
func (t *Type) Method(name string) *Method {
	for _, m := range t.Methods {
		if m.Name == name {
			return m
		}
	}
	return nil
}

// Field is t's field called name; nil if none.
func (t *Type) Field(name string) *Field {
	for _, f := range t.Fields {
		if f.Name == name {
			return f
		}
	}
	return nil
}

// Attr is a custom attribute.
type Attr struct {
	// Type is the attribute's type: its constructor's.
	Type *TypeName
	// Value is the attribute's arguments, as stored.
	Value []byte
}

func hasAttr(as []Attr, ns, name string) bool {
	for _, a := range as {
		if a.Type.Is(ns, name) {
			return true
		}
	}
	return false
}

// Field flags.
const (
	FieldAccess        = 0x7
	FieldPublic        = 0x6
	FieldStatic        = 0x10
	FieldInitOnly      = 0x20
	FieldLiteral       = 0x40
	FieldNotSerialized = 0x80
)

// Field is a field of a type.
type Field struct {
	Type  *Type // that declares it
	Name  string
	Flags uint16
	Sig   *Sig
	Attrs []Attr
}

// Public reports whether f is public.
func (f *Field) Public() bool { return f.Flags&FieldAccess == FieldPublic }

// Static reports whether f is static.
func (f *Field) Static() bool { return f.Flags&FieldStatic != 0 }

// Has reports whether f has an attribute of type name of namespace ns.
func (f *Field) Has(ns, name string) bool { return hasAttr(f.Attrs, ns, name) }

// Method flags.
const (
	MethodStatic   = 0x10
	MethodVirtual  = 0x40
	MethodAbstract = 0x400
)

// Method is a method of a type.
type Method struct {
	Type      *Type // that declares it
	Name      string
	Flags     uint16
	ImplFlags uint16
	RVA       uint32
	Sig       *MethodSig
	// Params are its parameters' names, in order; "" where not named.
	Params   []string
	Generics []string
	Attrs    []Attr
}

// Static reports whether m is static.
func (m *Method) Static() bool { return m.Flags&MethodStatic != 0 }

// Has reports whether m has an attribute of type name of namespace ns.
func (m *Method) Has(ns, name string) bool { return hasAttr(m.Attrs, ns, name) }

func (m *Method) String() string { return m.Type.String() + "::" + m.Name }

// key is the lookup key of a type.
func key(ns, name string) string { return ns + "\x00" + name }

// rows is the number of rows of table t.
func (a *Assembly) rows(t int) uint32 { return a.tabs[t].rows }

// list maps a row of a table that a Ptr table may stand in front of.
func (a *Assembly) list(ptr, t int, i uint32) uint32 {
	if a.rows(ptr) == 0 {
		return i
	}
	return a.tabs.cell(ptr, i, 0)
}

// ranges gives, for row r of table owner, the range of rows of a list
// column c: from its value to the next row's, or the end of the table.
// The lists of a sound file follow one another; next is where the last
// one ended, and no range starts before it, so that a damaged file's
// lists can't overlap and the work stays within the table's size.
func (a *Assembly) ranges(owner int, r uint32, c int, t int, next *uint32) (from, to uint32) {
	n := a.rows(t)
	from = a.tabs.cell(owner, r, c)
	to = n + 1
	if r < a.rows(owner) {
		to = a.tabs.cell(owner, r+1, c)
	}
	from = max(from, 1, *next)
	to = min(to, n+1)
	if to < from {
		to = from
	}
	*next = max(*next, to)
	return from, to
}

// build reads the types and everything about them.
func (a *Assembly) build() error {
	ts := &a.tabs
	if a.rows(tAssembly) > 0 {
		a.Name = a.str(ts.cell(tAssembly, 1, 7))
	} else {
		a.Name = strings.TrimSuffix(a.str(ts.cell(tModule, 1, 1)), ".dll")
	}
	for r := uint32(1); r <= a.rows(tAssemblyRef); r++ {
		a.Refs = append(a.Refs, a.str(ts.cell(tAssemblyRef, r, 6)))
	}
	nt := a.rows(tTypeDef)
	a.typeRefs = make([]*TypeName, a.rows(tTypeRef))
	a.making = make([]bool, a.rows(tTypeRef))
	a.fields = make([]*Field, a.rows(tField))
	a.methods = make([]*Method, a.rows(tMethod))
	a.Types = make([]*Type, nt)
	// Each method's parameters, by method row.
	params := make([][2]uint32, a.rows(tMethod))
	next := uint32(1)
	for r := range params {
		params[r][0], params[r][1] = a.ranges(tMethod, uint32(r+1), 5, tParam, &next)
	}
	nextField, nextMethod := uint32(1), uint32(1)
	for r := uint32(1); r <= nt; r++ {
		t := &Type{Assembly: a, Flags: ts.cell(tTypeDef, r, 0), Name: a.str(ts.cell(tTypeDef, r, 1)), Namespace: a.str(ts.cell(tTypeDef, r, 2))}
		t.Ref = &TypeName{Assembly: a.Name, Namespace: t.Namespace, Name: t.Name, def: t}
		a.Types[r-1] = t
		from, to := a.ranges(tTypeDef, r, 4, tField, &nextField)
		for i := from; i < to; i++ {
			row := a.list(tFieldPtr, tField, i)
			if row == 0 || row > a.rows(tField) || a.fields[row-1] != nil {
				continue
			}
			f := &Field{Type: t, Flags: uint16(ts.cell(tField, row, 0)), Name: a.str(ts.cell(tField, row, 1))}
			a.fields[row-1] = f
			t.Fields = append(t.Fields, f)
		}
		from, to = a.ranges(tTypeDef, r, 5, tMethod, &nextMethod)
		for i := from; i < to; i++ {
			row := a.list(tMethodPtr, tMethod, i)
			if row == 0 || row > a.rows(tMethod) || a.methods[row-1] != nil {
				continue
			}
			m := &Method{Type: t, RVA: ts.cell(tMethod, row, 0), ImplFlags: uint16(ts.cell(tMethod, row, 1)),
				Flags: uint16(ts.cell(tMethod, row, 2)), Name: a.str(ts.cell(tMethod, row, 3))}
			a.methods[row-1] = m
			t.Methods = append(t.Methods, m)
			pf, pt := params[row-1][0], params[row-1][1]
			for j := pf; j < pt; j++ {
				p := a.list(tParamPtr, tParam, j)
				if seq := ts.cell(tParam, p, 1); seq > 0 && seq <= 1<<16 && p != 0 {
					for uint32(len(m.Params)) < seq && len(m.Params) < int(pt-pf) {
						m.Params = append(m.Params, "")
					}
					if int(seq) <= len(m.Params) {
						m.Params[seq-1] = a.str(ts.cell(tParam, p, 2))
					}
				}
			}
		}
	}
	// Nesting: a type's outer must be set before its name is used, and a
	// damaged file may nest in circles.
	for r := uint32(1); r <= a.rows(tNestedClass); r++ {
		in, out := ts.cell(tNestedClass, r, 0), ts.cell(tNestedClass, r, 1)
		if in == 0 || in > nt || out == 0 || out > nt || in == out {
			continue
		}
		ti, to := a.Types[in-1], a.Types[out-1]
		if ti.Outer != nil {
			continue
		}
		depth := 0
		for o := to; o != nil && depth <= maxDepth; o = o.Outer {
			if o == ti {
				depth = maxDepth + 1
			}
			depth++
		}
		if depth > maxDepth {
			continue
		}
		ti.Outer = to
		ti.Ref.Outer = to.Ref
		to.Nested = append(to.Nested, ti)
	}
	a.byName = map[string]*Type{}
	for _, t := range a.Types {
		if !t.Ref.fix() {
			return ErrFormat // a name longer than .NET allows
		}
		k := key(t.Full())
		if _, ok := a.byName[k]; !ok {
			a.byName[k] = t
		}
	}
	// Signatures, now that every type has its name.
	for r := uint32(1); r <= nt; r++ {
		t := a.Types[r-1]
		if v := ts.cell(tTypeDef, r, 3); v != 0 {
			tt, row := decode(cTypeDefOrRef, v)
			if row != 0 {
				if tt == tTypeSpec {
					s, ok := a.typeSpec(row)
					if !ok {
						return ErrFormat
					}
					t.Extends = s
				} else if n := a.typeName(tt, row); n != nil {
					t.Extends = &Sig{Elem: ElemClass, Type: n}
				} else {
					return ErrFormat
				}
			}
		}
	}
	for row, f := range a.fields {
		if f == nil {
			continue
		}
		b, ok := heapBlob(a.blob, ts.cell(tField, uint32(row+1), 2))
		if !ok {
			return ErrFormat
		}
		if f.Sig, ok = a.fieldSig(b); !ok {
			return ErrFormat
		}
	}
	for row, m := range a.methods {
		if m == nil {
			continue
		}
		b, ok := heapBlob(a.blob, ts.cell(tMethod, uint32(row+1), 4))
		if !ok {
			return ErrFormat
		}
		if m.Sig, ok = a.methodSig(b); !ok {
			return ErrFormat
		}
	}
	for r := uint32(1); r <= a.rows(tGenericParam); r++ {
		n := a.str(ts.cell(tGenericParam, r, 3))
		switch t, row := decode(cTypeOrMethodDef, ts.cell(tGenericParam, r, 2)); t {
		case tTypeDef:
			if row != 0 && row <= nt {
				a.Types[row-1].Generics = append(a.Types[row-1].Generics, n)
			}
		case tMethod:
			if m := a.method(row); m != nil {
				m.Generics = append(m.Generics, n)
			}
		}
	}
	for r := uint32(1); r <= a.rows(tCustomAttribute); r++ {
		at := a.attrType(ts.cell(tCustomAttribute, r, 1))
		if at == nil {
			continue
		}
		v, _ := heapBlob(a.blob, ts.cell(tCustomAttribute, r, 2))
		attr := Attr{Type: at, Value: v}
		switch t, row := decode(cHasCustomAttribute, ts.cell(tCustomAttribute, r, 0)); t {
		case tTypeDef:
			if row != 0 && row <= nt {
				a.Types[row-1].Attrs = append(a.Types[row-1].Attrs, attr)
			}
		case tField:
			if f := a.field(row); f != nil {
				f.Attrs = append(f.Attrs, attr)
			}
		case tMethod:
			if m := a.method(row); m != nil {
				m.Attrs = append(m.Attrs, attr)
			}
		}
	}
	a.forwards = map[string]string{}
	for r := uint32(1); r <= a.rows(tExportedType); r++ {
		t, row := decode(cImplementation, ts.cell(tExportedType, r, 4))
		ns, name := a.str(ts.cell(tExportedType, r, 3)), a.str(ts.cell(tExportedType, r, 2))
		if t == tAssemblyRef && row != 0 && row <= a.rows(tAssemblyRef) && len(ns)+len(name) <= maxName {
			a.forwards[key(ns, name)] = a.Refs[row-1]
		}
	}
	return nil
}

func (a *Assembly) field(row uint32) *Field {
	if row == 0 || row > uint32(len(a.fields)) {
		return nil
	}
	return a.fields[row-1]
}

func (a *Assembly) method(row uint32) *Method {
	if row == 0 || row > uint32(len(a.methods)) {
		return nil
	}
	return a.methods[row-1]
}

// attrType is the type of an attribute, from its constructor.
func (a *Assembly) attrType(v uint32) *TypeName {
	switch t, row := decode(cCustomAttributeType, v); t {
	case tMethod:
		if m := a.method(row); m != nil {
			return m.Type.Ref
		}
	case tMemberRef:
		return a.parentName(a.tabs.cell(tMemberRef, row, 0))
	}
	return nil
}

// parentName is the type a MemberRef's parent names.
func (a *Assembly) parentName(v uint32) *TypeName {
	switch t, row := decode(cMemberRefParent, v); t {
	case tTypeDef, tTypeRef:
		return a.typeName(t, row)
	case tTypeSpec:
		if s, ok := a.typeSpec(row); ok {
			return s.Type
		}
	case tMethod:
		if m := a.method(row); m != nil {
			return m.Type.Ref
		}
	}
	return nil
}

// typeName is the name of TypeDef or TypeRef row; nil if none.
func (a *Assembly) typeName(t int, row uint32) *TypeName {
	switch t {
	case tTypeDef:
		if row != 0 && row <= uint32(len(a.Types)) {
			return a.Types[row-1].Ref
		}
	case tTypeRef:
		return a.typeRef(row, 0)
	}
	return nil
}

// typeRef is the name of TypeRef row, depth references in from the first
// one asked for; nil if none, or nested too deep or in itself. Names that
// fail are not kept, as a row may fail at a depth only.
func (a *Assembly) typeRef(row uint32, depth int) *TypeName {
	if row == 0 || row > uint32(len(a.typeRefs)) {
		return nil
	}
	if n := a.typeRefs[row-1]; n != nil {
		return n
	}
	if a.making[row-1] || depth > maxDepth { // a reference nested in itself
		return nil
	}
	a.making[row-1] = true
	defer func() { a.making[row-1] = false }()
	ts := &a.tabs
	n := &TypeName{Name: a.str(ts.cell(tTypeRef, row, 1)), Namespace: a.str(ts.cell(tTypeRef, row, 2))}
	switch st, sr := decode(cResolutionScope, ts.cell(tTypeRef, row, 0)); st {
	case tAssemblyRef:
		if sr == 0 || sr > uint32(len(a.Refs)) {
			return nil
		}
		n.Assembly = a.Refs[sr-1]
	case tTypeRef:
		if n.Outer = a.typeRef(sr, depth+1); n.Outer == nil {
			return nil
		}
		n.Assembly = n.Outer.Assembly
	default: // this module, or another of this assembly
		n.Assembly = a.Name
	}
	if !n.fix() {
		return nil
	}
	if n.Outer == nil && n.Assembly == a.Name || n.Outer != nil && n.Outer.def != nil {
		if d, ok := a.byName[key(n.Full())]; ok && (n.Outer == nil || d.Outer == n.Outer.def) {
			n.def = d
		}
	}
	a.typeRefs[row-1] = n
	return n
}

// Lookup is the type name of namespace ns, nested ones written
// "Outer/Inner".
func (a *Assembly) Lookup(ns, name string) (*Type, bool) {
	t, ok := a.byName[key(ns, name)]
	return t, ok
}
