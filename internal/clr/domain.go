package clr

import "strings"

// Member is a field or method a token names, defined in the assembly or
// referred to in another.
type Member struct {
	// Owner is the type that declares it: a Class, or a GenericInst for a
	// member of a generic type's instance; an array type for an array's
	// methods.
	Owner *Sig
	Name  string
	// Field is a field's type; nil for a method.
	Field *Sig
	// Method is a method's signature; nil for a field.
	Method *MethodSig
	// Args are a generic method's type arguments, given by a MethodSpec.
	Args []*Sig
	// Def is the method or field itself, when the assembly defines it.
	Def any
}

// Is reports whether m is member name of type typ of namespace ns.
func (m *Member) Is(ns, typ, name string) bool {
	return m.Name == name && m.Owner != nil && m.Owner.Type != nil && m.Owner.Type.Is(ns, typ)
}

// Member is the field or method token tok names: a Field, MethodDef,
// MemberRef or MethodSpec token, as call's or ldfld's operand.
func (a *Assembly) Member(tok uint32) (*Member, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if m, ok := a.members[tok]; ok {
		return m, m != nil
	}
	m := a.member(tok, 0)
	a.members[tok] = m
	return m, m != nil
}

func (a *Assembly) member(tok uint32, depth int) *Member {
	row := tok & 0xffffff
	ts := &a.tabs
	switch tok >> 24 {
	case tField:
		if f := a.field(row); f != nil {
			return &Member{Owner: &Sig{Elem: ElemClass, Type: f.Type.Ref}, Name: f.Name, Field: f.Sig, Def: f}
		}
	case tMethod:
		if m := a.method(row); m != nil {
			return &Member{Owner: &Sig{Elem: ElemClass, Type: m.Type.Ref}, Name: m.Name, Method: m.Sig, Def: m}
		}
	case tMemberRef:
		if row == 0 || row > a.rows(tMemberRef) {
			return nil
		}
		m := &Member{Name: a.str(ts.cell(tMemberRef, row, 1))}
		switch t, r := decode(cMemberRefParent, ts.cell(tMemberRef, row, 0)); t {
		case tTypeDef, tTypeRef:
			if n := a.typeName(t, r); n != nil {
				m.Owner = &Sig{Elem: ElemClass, Type: n}
			}
		case tTypeSpec:
			m.Owner, _ = a.typeSpec(r)
		case tMethod:
			if d := a.method(r); d != nil {
				m.Owner = &Sig{Elem: ElemClass, Type: d.Type.Ref}
			}
		}
		b, ok := heapBlob(a.blob, ts.cell(tMemberRef, row, 2))
		if !ok || len(b) == 0 {
			return nil
		}
		if b[0] == 0x06 {
			m.Field, ok = a.fieldSig(b)
		} else {
			m.Method, ok = a.methodSig(b)
		}
		if !ok {
			return nil
		}
		return m
	case tMethodSpec:
		if row == 0 || row > a.rows(tMethodSpec) || depth > 0 {
			return nil
		}
		t, r := decode(cMethodDefOrRef, ts.cell(tMethodSpec, row, 0))
		if t == none {
			return nil
		}
		base := a.member(uint32(t)<<24|r, depth+1)
		b, ok := heapBlob(a.blob, ts.cell(tMethodSpec, row, 1))
		if base == nil || !ok || !a.spend(len(b)) {
			return nil
		}
		sr := sigReader{a: a, b: b}
		if sr.byte() != 0x0a {
			return nil
		}
		n := sr.num()
		if int64(n) > int64(len(b)) {
			return nil
		}
		m := *base
		m.Args = nil
		for i := uint32(0); i < n && !sr.bad; i++ {
			m.Args = append(m.Args, sr.typ())
		}
		if sr.bad {
			return nil
		}
		return &m
	}
	return nil
}

// TypeOf is the type a type token names: a TypeDef, TypeRef or TypeSpec
// token, as newarr's or box's operand.
func (a *Assembly) TypeOf(tok uint32) (*Sig, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	row := tok & 0xffffff
	switch tok >> 24 {
	case tTypeDef, tTypeRef:
		if n := a.typeName(int(tok>>24), row); n != nil {
			return &Sig{Elem: ElemClass, Type: n}, true
		}
	case tTypeSpec:
		return a.typeSpec(row)
	}
	return nil, false
}

// Domain is a game's assemblies, which refer to each other's types.
type Domain struct {
	asms   []*Assembly
	byName map[string]*Assembly // by lower-case name
}

// Add adds an assembly; an assembly with the same name as one already
// added is left out. ErrFormat if the domain is full.
func (d *Domain) Add(a *Assembly) error {
	if d.byName == nil {
		d.byName = map[string]*Assembly{}
	}
	k := strings.ToLower(a.Name)
	if _, ok := d.byName[k]; ok {
		return nil
	}
	if len(d.asms) >= MaxAssemblies {
		return ErrFormat
	}
	d.asms = append(d.asms, a)
	d.byName[k] = a
	return nil
}

// Assemblies are the domain's assemblies, in the order they were added.
func (d *Domain) Assemblies() []*Assembly { return d.asms }

// Assembly is the assembly called name, the case aside.
func (d *Domain) Assembly(name string) (*Assembly, bool) {
	a, ok := d.byName[strings.ToLower(name)]
	return a, ok
}

// Lookup is the type name of namespace ns in assembly asm, nested types
// written "Outer/Inner"; with asm "", the first assembly's that has it.
func (d *Domain) Lookup(asm, ns, name string) (*Type, bool) {
	if asm != "" {
		a, ok := d.Assembly(asm)
		if !ok {
			return nil, false
		}
		return a.Lookup(ns, name)
	}
	for _, a := range d.asms {
		if t, ok := a.Lookup(ns, name); ok {
			return t, true
		}
	}
	return nil, false
}

// Resolve is the type n names. It looks in the assembly n names first,
// following types forwarded to another assembly, then in every assembly.
func (d *Domain) Resolve(n *TypeName) (*Type, bool) {
	if n == nil {
		return nil, false
	}
	if n.def != nil {
		return n.def, true
	}
	ns, name := n.Full()
	asm := n.Assembly
	for range 8 {
		a, ok := d.Assembly(asm)
		if !ok {
			break
		}
		if t, ok := a.Lookup(ns, name); ok {
			return t, true
		}
		top, _, _ := strings.Cut(name, "/")
		if asm, ok = a.forwards[key(ns, top)]; !ok {
			break
		}
	}
	return d.Lookup("", ns, name)
}

// Base is t's base type, and the type arguments it gives it if generic;
// false if it has none, or it isn't in the domain.
func (d *Domain) Base(t *Type) (*Type, []*Sig, bool) {
	if t == nil || t.Extends == nil {
		return nil, nil, false
	}
	b, ok := d.Resolve(t.Extends.Type)
	return b, t.Extends.Args, ok
}

// Derives reports whether t is, or derives from, type name of namespace
// ns, through generic bases too.
func (d *Domain) Derives(t *Type, ns, name string) bool {
	for range maxDepth {
		if t == nil {
			return false
		}
		if t.Is(ns, name) {
			return true
		}
		if t.Extends != nil && t.Extends.Type.Is(ns, name) {
			return true // even if not loaded
		}
		t, _, _ = d.Base(t)
	}
	return false
}
