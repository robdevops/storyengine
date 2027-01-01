package il2cpptest

import (
	"strings"

	"github.com/robdevops/storyengine/internal/clr"
)

// maxSig is how deep FromDomain follows a signature; deeper parts become
// object, as layout's CLR source makes them a type it can't lay out.
const maxSig = 32

// builtin are the corlib types whose own Il2CppType il2cpp tags by their
// element type rather than as a class or struct.
var builtin = map[string]byte{
	"Void": ElemVoid, "Boolean": ElemBool, "Char": ElemChar, "SByte": ElemI1, "Byte": ElemU1,
	"Int16": ElemI2, "UInt16": ElemU2, "Int32": ElemI4, "UInt32": ElemU4, "Int64": ElemI8,
	"UInt64": ElemU8, "Single": ElemR4, "Double": ElemR8, "String": ElemString,
	"TypedReference": 0x16, "IntPtr": ElemI, "UIntPtr": 0x19, "Object": ElemObject,
}

// FromDomain writes the IL2CPP build of a Mono build's assemblies: what
// IL2CPP would make of them, so that a test can read the same classes
// both ways. Each assembly becomes an image of the same name with its
// types in order, nested ones included; each field keeps its flags and
// attributes, each type its flags and base, and an enum its underlying
// type, that of its first instance field of a primitive type.
//
// A reference is resolved as the domain resolves it. A type the domain
// doesn't define, such as a built-in struct a test's core assembly
// leaves out, becomes an empty class of that name, with no base, in the
// image of the assembly the reference names, so the build stays whole as
// a real one is. Unlike the domain, a lookup then finds it. Forwarded
// types aren't carried over, the domain's forwards being its own; a
// test of them builds its model directly.
func FromDomain(d *clr.Domain) (bin, meta []byte) { return fromDomainOf(d).Bytes() }

// FromDomainIPhone is FromDomain for an iPhone app of an older engine: a
// Mach-O library and metadata of version 24.
func FromDomainIPhone(d *clr.Domain) (bin, meta []byte) {
	b := fromDomainOf(d)
	b.Version, b.Lib.MachO = 24, true
	return b.Bytes()
}

// FromDomainAppStore is FromDomain for an iPhone app of a newer engine as
// the App Store sends it: metadata of version 31, the library's pointers
// in chains and its code encrypted.
func FromDomainAppStore(d *clr.Domain) (bin, meta []byte) {
	b := fromDomainOf(d)
	b.Version, b.Lib.MachO, b.Lib.Chained, b.Lib.AppStore = 31, true, 2, true
	return b.Bytes()
}

func fromDomainOf(d *clr.Domain) *Build {
	f := &fromDomain{
		d: d, types: map[*clr.Type]*Type{}, stubs: map[[3]string]*Type{}, modules: map[string]*Module{},
	}
	b := &Build{}
	for _, a := range d.Assemblies() {
		m := &Module{Name: a.Name + ".dll"}
		f.modules[strings.ToLower(a.Name)] = m
		b.Modules = append(b.Modules, m)
		for _, t := range a.Types {
			nt := &Type{Namespace: t.Namespace, Name: t.Name, Flags: t.Flags, Generics: t.Generics}
			f.types[t] = nt
			m.Types = append(m.Types, nt)
		}
	}
	for _, a := range d.Assemblies() {
		for _, t := range a.Types {
			f.fill(t)
		}
	}
	for _, m := range f.extra {
		b.Modules = append(b.Modules, m)
	}
	return b
}

type fromDomain struct {
	d       *clr.Domain
	types   map[*clr.Type]*Type
	stubs   map[[3]string]*Type // lowercased assembly, namespace, name
	modules map[string]*Module  // by lowercased name
	extra   []*Module           // made for stubs, in the order made
}

// fill sets t's model from the domain's type.
func (f *fromDomain) fill(t *clr.Type) {
	nt := f.types[t]
	if t.Outer != nil {
		nt.Outer = f.types[t.Outer]
	}
	if t.Assembly != nil && t.Outer == nil && t.Namespace == "System" && strings.EqualFold(t.Assembly.Name, "mscorlib") {
		nt.Elem = builtin[t.Name]
	}
	if t.Extends != nil {
		nt.Parent = f.ref(t.Extends, nt, 0)
		switch {
		case t.Extends.Type.Is("System", "Enum"):
			nt.Enum = true
			for _, fd := range t.Fields {
				if !fd.Static() && fd.Sig != nil && fd.Sig.Elem >= clr.ElemBool && fd.Sig.Elem <= clr.ElemR8 {
					nt.Underlying = f.ref(fd.Sig, nt, 0)
					break
				}
			}
		case t.Extends.Type.Is("System", "ValueType") && !t.Is("System", "Enum"):
			nt.ValueType = true
		}
	}
	for _, a := range t.Attrs {
		nt.Attrs = append(nt.Attrs, f.named(a.Type))
	}
	for _, fd := range t.Fields {
		m := &Member{Name: fd.Name, Attrs: fd.Flags, Type: Prim(ElemObject)}
		if fd.Sig != nil {
			m.Type = f.ref(fd.Sig, nt, 0)
		}
		for _, a := range fd.Attrs {
			m.Has = append(m.Has, f.named(a.Type))
		}
		nt.Fields = append(nt.Fields, m)
	}
}

// ref is signature s, as it appears in type ctx, as a Ref. A type
// parameter ctx hasn't becomes object.
func (f *fromDomain) ref(s *clr.Sig, ctx *Type, depth int) *Ref {
	if s == nil || depth > maxSig {
		return Prim(ElemObject)
	}
	switch s.Elem {
	case clr.ElemClass, clr.ElemValueType:
		if s.Type == nil {
			return Prim(ElemObject)
		}
		return &Ref{Elem: byte(s.Elem), Type: f.named(s.Type)}
	case clr.ElemGenericInst:
		if s.Type == nil || len(s.Args) == 0 {
			return Prim(ElemObject)
		}
		args := make([]*Ref, len(s.Args))
		for i, a := range s.Args {
			args[i] = f.ref(a, ctx, depth+1)
		}
		return Generic(f.named(s.Type), args...)
	case clr.ElemSZArray:
		return Array(f.ref(s.Of, ctx, depth+1))
	case clr.ElemVar:
		if s.N < 0 || s.N >= len(ctx.Generics) {
			return Prim(ElemObject)
		}
		return Var(s.N)
	}
	// The primitives, string and object, and the types Unity never
	// saves: pointers, arrays of more dimensions, method type parameters.
	return Prim(byte(s.Elem))
}

// named is the type n names, or a stub for one the domain hasn't.
func (f *fromDomain) named(n *clr.TypeName) *Type {
	if t, ok := f.d.Resolve(n); ok {
		if nt, ok := f.types[t]; ok {
			return nt
		}
	}
	asm := ""
	if n != nil {
		asm = n.Assembly
	}
	ns, name := n.Full()
	k := [3]string{strings.ToLower(asm), ns, name}
	if t, ok := f.stubs[k]; ok {
		return t
	}
	m, ok := f.modules[k[0]]
	if !ok {
		m = &Module{Name: asm + ".dll"}
		f.modules[k[0]] = m
		f.extra = append(f.extra, m)
	}
	t := &Type{Namespace: ns, Name: name}
	m.Types = append(m.Types, t)
	f.stubs[k] = t
	return t
}
