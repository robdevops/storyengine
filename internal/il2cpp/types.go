package il2cpp

import (
	"fmt"
	"io"
	"iter"
	"strings"
	"sync"
)

// Elem is an Il2CppType's element tag, ECMA-335's as il2cpp keeps them.
type Elem uint8

// The element tags.
const (
	ElemVoid        Elem = 0x01
	ElemBool        Elem = 0x02
	ElemChar        Elem = 0x03
	ElemI1          Elem = 0x04
	ElemU1          Elem = 0x05
	ElemI2          Elem = 0x06
	ElemU2          Elem = 0x07
	ElemI4          Elem = 0x08
	ElemU4          Elem = 0x09
	ElemI8          Elem = 0x0a
	ElemU8          Elem = 0x0b
	ElemR4          Elem = 0x0c
	ElemR8          Elem = 0x0d
	ElemString      Elem = 0x0e
	ElemPtr         Elem = 0x0f
	ElemByRef       Elem = 0x10
	ElemValueType   Elem = 0x11
	ElemClass       Elem = 0x12
	ElemVar         Elem = 0x13
	ElemArray       Elem = 0x14
	ElemGenericInst Elem = 0x15
	ElemTypedByRef  Elem = 0x16
	ElemI           Elem = 0x18
	ElemU           Elem = 0x19
	ElemFnPtr       Elem = 0x1b
	ElemObject      Elem = 0x1c
	ElemSZArray     Elem = 0x1d
	ElemMVar        Elem = 0x1e
)

const (
	maxArgs  = 32 // type arguments of a generic instance
	maxCache = 1 << 20
)

// TypeRef is a type as a field, base or type argument names it.
//
// Elem says which of the others are set: Def for a class or struct,
// Def and Args for a generic instance, Of for a one-dimensional array and
// Var for a type parameter. Any other tag is left as it is with nothing
// else set; a reader should treat it as a type it can't lay out. TypeRefs
// are shared between the classes that name the same type and must not be
// changed.
type TypeRef struct {
	Elem Elem
	// Attrs are the FieldAttributes of a field's own type: il2cpp keeps
	// them here, not in the field.
	Attrs uint16
	// Def is a typedef index: the class or struct, a generic instance's
	// generic definition, or for ElemObject System.Object itself, which
	// il2cpp tags so even as a class's base; -1 for an ElemObject that
	// names no typedef.
	Def  int
	Args []*TypeRef // a generic instance's type arguments
	Of   *TypeRef   // an array's element type
	Var  int        // a type parameter's position among its owner's
}

// Class is a typedef as a layout needs it.
type Class struct {
	Index int
	// Asm is the name of the class's image without ".dll".
	Asm string
	// Namespace and Name name the class; a nested class is named
	// "Outer/Inner" with the namespace of the outermost.
	Namespace, Name string
	Flags           uint32 // TypeAttributes
	Bits            uint32 // bit 0 a value type, bit 1 an enum
	// Parent is the base type, nil if none. Element is an enum's
	// underlying type, nil for any other class.
	Parent, Element *TypeRef
	Fields          []Field // in declaration order
}

// Field is a field of a class.
type Field struct {
	Name string
	Type *TypeRef
	// Attrs are the field's FieldAttributes, Type.Attrs.
	Attrs uint16
	// SerializeField is whether it has [UnityEngine.SerializeField].
	SerializeField bool
}

// Image is an IL2CPP build's code as layouts read it: the metadata and
// the binary's types table. It is safe for concurrent use.
type Image struct {
	md  *Metadata
	bin *Binary
	reg registration

	imageOf []int32 // typedef: image index, -1 if none

	mu      sync.Mutex
	classes map[int]*Class
	refs    map[uint64]*TypeRef // by Il2CppType address
	names   map[int][2]string   // typedef: namespace, name

	once   sync.Once
	index  map[key]int // exact image: typedef
	unique map[[2]string]int
	images map[string]int // lowercased name without ".dll": image
}

type key struct{ asm, ns, name string }

// Open reads an IL2CPP build's code: binSize bytes of its library, from
// bin (Android's libil2cpp.so, or an iPhone app's UnityFramework), and
// global-metadata.dat in meta, a slice it keeps and that must not be
// changed afterwards. It finds the binary's types table without running
// or disassembling anything (see findRegistration), so it needs no
// symbols and nothing that varies per game. A file that isn't such a
// build's, or doesn't match the other, is ErrFormat; a metadata version
// it doesn't read is ErrVersion.
func Open(bin io.ReaderAt, binSize int64, meta []byte) (*Image, error) {
	md, err := ReadMetadata(meta)
	if err != nil {
		return nil, err
	}
	b, err := openLibrary(bin, binSize)
	if err != nil {
		return nil, err
	}
	reg, err := findRegistration(b, md)
	if err != nil {
		if b.shut {
			err = fmt.Errorf("%w (its code is encrypted)", err)
		}
		return nil, err
	}
	im := &Image{
		md: md, bin: b, reg: reg,
		imageOf: make([]int32, md.TypeDefs()),
		classes: map[int]*Class{},
		refs:    map[uint64]*TypeRef{},
		names:   map[int][2]string{},
	}
	// Each field belongs to one typedef, so the typedefs' field counts
	// can't add up to more than the table holds; a file in which they do
	// would have Class read fields over and over.
	var fields int
	for i := range im.imageOf {
		im.imageOf[i] = -1
		td, _ := md.TypeDef(i)
		fields += int(td.FieldCount)
	}
	if fields > md.Fields() {
		return nil, fmt.Errorf("%w: typedefs with %d fields in a table of %d", ErrFormat, fields, md.Fields())
	}
	for k := range md.Images() {
		d, _ := md.Image(k)
		if d.TypeStart < 0 || d.TypeCount < 0 || int64(d.TypeStart)+int64(d.TypeCount) > int64(len(im.imageOf)) {
			return nil, fmt.Errorf("%w: image %d's typedefs outside the table", ErrFormat, k)
		}
		for i := d.TypeStart; i < d.TypeStart+d.TypeCount; i++ {
			if im.imageOf[i] >= 0 {
				return nil, fmt.Errorf("%w: typedef %d in two images", ErrFormat, i)
			}
			im.imageOf[i] = int32(k)
		}
	}
	return im, nil
}

// Literals are the strings written in the build's code.
func (im *Image) Literals() iter.Seq[string] { return im.md.Literals() }

// Version is the metadata version, 24, 29 or 31.
func (im *Image) Version() int { return im.md.Version }

// Classes is the number of typedefs; Class takes an index below it.
func (im *Image) Classes() int { return im.md.TypeDefs() }

// Types is the number of entries in the binary's types table.
func (im *Image) Types() int { return im.reg.nTypes }

// Class is typedef i, read on first use. An error means the files are
// damaged where the class is described.
func (im *Image) Class(i int) (*Class, error) {
	im.mu.Lock()
	defer im.mu.Unlock()
	if c, ok := im.classes[i]; ok {
		return c, nil
	}
	c, err := im.class(i)
	if err != nil {
		return nil, fmt.Errorf("class %d: %w", i, err)
	}
	im.classes[i] = c
	return c, nil
}

func (im *Image) class(i int) (*Class, error) {
	td, ok := im.md.TypeDef(i)
	if !ok {
		return nil, fmt.Errorf("%w: no such typedef", ErrFormat)
	}
	ns, name, err := im.name(i)
	if err != nil {
		return nil, err
	}
	c := &Class{Index: i, Namespace: ns, Name: name, Flags: td.Flags, Bits: td.Bits}
	image := int(im.imageOf[i])
	if d, ok := im.md.Image(image); ok {
		c.Asm = trimDLL(im.md.String(d.Name))
	}
	if td.Parent >= 0 {
		if c.Parent, err = im.typeIndex(td.Parent); err != nil {
			return nil, err
		}
	}
	if td.Bits&2 != 0 && td.Element >= 0 {
		if c.Element, err = im.typeIndex(td.Element); err != nil {
			return nil, err
		}
	}
	if td.FieldCount > 0 && (td.FieldStart < 0 || int(td.FieldStart)+int(td.FieldCount) > im.md.Fields()) {
		return nil, fmt.Errorf("%w: fields outside the table", ErrFormat)
	}
	for k := range int(td.FieldCount) {
		fd, _ := im.md.Field(int(td.FieldStart) + k)
		t, err := im.typeIndex(fd.Type)
		if err != nil {
			return nil, fmt.Errorf("field %d: %w", k, err)
		}
		c.Fields = append(c.Fields, Field{
			Name:           im.md.String(fd.Name),
			Type:           t,
			Attrs:          t.Attrs,
			SerializeField: im.has(image, fd.Token, "UnityEngine", "SerializeField"),
		})
	}
	return c, nil
}

// has says whether the member with the given token in an image has an
// attribute of type ns.name.
func (im *Image) has(image int, token uint32, ns, name string) bool {
	is := func(def int) bool {
		td, ok := im.md.TypeDef(def)
		return ok && im.md.String(td.Name) == name && im.md.String(td.Namespace) == ns
	}
	for _, t := range im.md.AttributeTypes(image, token) {
		if data, bits, ok := im.reg.raw(im.bin, int(t)); ok && Elem(bits>>16) == ElemClass && data < uint64(im.md.TypeDefs()) && is(int(data)) {
			return true
		}
	}
	for _, ctor := range im.md.Attributes(image, token) {
		if owner, ok := im.md.MethodOwner(ctor); ok && is(int(owner)) {
			return true
		}
	}
	return false
}

// name is typedef i's namespace and name, a nested one's built by walking
// out to the outermost through each type's declaring type.
func (im *Image) name(i int) (ns, name string, err error) {
	if n, ok := im.names[i]; ok {
		return n[0], n[1], nil
	}
	var parts []string
	at := i
	for depth := 0; ; depth++ {
		if depth > maxDepth {
			return "", "", fmt.Errorf("%w: nested over %d deep", ErrFormat, maxDepth)
		}
		td, ok := im.md.TypeDef(at)
		if !ok {
			return "", "", fmt.Errorf("%w: no typedef %d", ErrFormat, at)
		}
		parts = append(parts, im.md.String(td.Name))
		if td.Declaring < 0 {
			ns = im.md.String(td.Namespace)
			break
		}
		// The declaring type is the outer typedef's own type, which a
		// built-in type such as System.String tags by its element type.
		data, bits, ok := im.reg.raw(im.bin, int(td.Declaring))
		if !ok || !byValTag(Elem(bits>>16)) || data >= uint64(im.md.TypeDefs()) {
			return "", "", fmt.Errorf("%w: typedef %d's declaring type", ErrFormat, at)
		}
		at = int(data)
	}
	for l, r := 0, len(parts)-1; l < r; l, r = l+1, r-1 {
		parts[l], parts[r] = parts[r], parts[l]
	}
	name = strings.Join(parts, "/")
	if len(im.names) < maxCache {
		im.names[i] = [2]string{ns, name}
	}
	return ns, name, nil
}

// typeIndex is entry i of the types table.
func (im *Image) typeIndex(i int32) (*TypeRef, error) {
	p, ok := im.reg.ptr(im.bin, int(i))
	if !ok {
		return nil, fmt.Errorf("%w: no type %d", ErrFormat, i)
	}
	return im.typeAt(p, 0)
}

// typeAt decodes the Il2CppType at va. A chain of types deeper than
// maxDepth, which only a damaged or hostile file has, is ErrFormat.
func (im *Image) typeAt(va uint64, depth int) (*TypeRef, error) {
	if depth > maxDepth {
		return nil, fmt.Errorf("%w: types nested over %d deep", ErrFormat, maxDepth)
	}
	if t, ok := im.refs[va]; ok {
		return t, nil
	}
	data, bits, ok := rawType(im.bin, va)
	if !ok {
		return nil, fmt.Errorf("%w: type at %#x outside the binary", ErrFormat, va)
	}
	t := &TypeRef{Elem: Elem(bits >> 16), Attrs: uint16(bits)}
	switch t.Elem {
	case ElemClass, ElemValueType:
		if data >= uint64(im.md.TypeDefs()) {
			return nil, fmt.Errorf("%w: type at %#x names typedef %d", ErrFormat, va, data)
		}
		t.Def = int(data)
	case ElemObject:
		t.Def = -1
		if data < uint64(im.md.TypeDefs()) {
			t.Def = int(data)
		}
	case ElemSZArray:
		of, err := im.typeAt(data, depth+1)
		if err != nil {
			return nil, err
		}
		t.Of = of
	case ElemVar:
		if data > uint64(maxMembers) {
			return nil, fmt.Errorf("%w: type parameter %d", ErrFormat, data)
		}
		n, ok := im.md.GenericParamNum(int32(data))
		if !ok {
			return nil, fmt.Errorf("%w: type parameter %d", ErrFormat, data)
		}
		t.Var = n
	case ElemGenericInst:
		if err := im.generic(t, data, depth); err != nil {
			return nil, err
		}
	}
	if len(im.refs) < maxCache {
		im.refs[va] = t
	}
	return t, nil
}

// generic fills t from the Il2CppGenericClass at va: from metadata v27
// on, the generic definition's type, then the class context's
// Il2CppGenericInst, a count and the address of that many type addresses.
// Before it, the generic definition is its typedef's index.
func (im *Image) generic(t *TypeRef, va uint64, depth int) error {
	defType, ok1 := im.bin.U64(va)
	inst, ok2 := im.bin.U64(va + 8)
	if !ok1 || !ok2 {
		return fmt.Errorf("%w: generic class at %#x outside the binary", ErrFormat, va)
	}
	if im.md.Version == 24 {
		if t.Def = int(uint32(defType)); t.Def >= im.md.TypeDefs() {
			return fmt.Errorf("%w: generic class at %#x of typedef %d", ErrFormat, va, t.Def)
		}
	} else {
		def, err := im.typeAt(defType, depth+1)
		if err != nil {
			return err
		}
		if def.Elem != ElemClass && def.Elem != ElemValueType {
			return fmt.Errorf("%w: generic class at %#x of a %#x", ErrFormat, va, def.Elem)
		}
		t.Def = def.Def
	}
	argc, ok1 := im.bin.U32(inst)
	argv, ok2 := im.bin.U64(inst + 8)
	if !ok1 || !ok2 || argc == 0 || argc > maxArgs {
		return fmt.Errorf("%w: generic instance at %#x", ErrFormat, inst)
	}
	t.Args = make([]*TypeRef, argc)
	for k := range t.Args {
		p, ok := im.bin.U64(argv + uint64(k)*8)
		if !ok {
			return fmt.Errorf("%w: generic instance at %#x", ErrFormat, inst)
		}
		arg, err := im.typeAt(p, depth+1)
		if err != nil {
			return err
		}
		t.Args[k] = arg
	}
	return nil
}

// Lookup finds the typedef named ns and name in assembly asm, with or
// without ".dll"; a nested name is "Outer/Inner". It tries asm's own
// types, then the types asm forwards to other images. Only when asm is ""
// or names no image does it take a class of that name from any image, and
// then only if exactly one image has one. That is stricter than a Mono
// build's lookup, which falls back to the first assembly with the name:
// Lookup never picks a type of the right name from the wrong image.
func (im *Image) Lookup(asm, ns, name string) (int, bool) {
	im.once.Do(im.buildIndex)
	asm = strings.ToLower(trimDLL(asm))
	image, known := im.images[asm]
	if !known || asm == "" {
		i, ok := im.unique[[2]string{ns, name}]
		return i, ok && i >= 0
	}
	top, _, _ := strings.Cut(name, "/")
	for range maxDepth {
		if i, ok := im.index[key{asm, ns, name}]; ok {
			return i, true
		}
		d, _ := im.md.Image(image)
		next := -1
		for k := d.ExportStart; k >= 0 && k < d.ExportStart+d.ExportCount; k++ {
			e, ok := im.md.Exported(k)
			if !ok || e < 0 || int(e) >= len(im.imageOf) {
				continue
			}
			if td, ok := im.md.TypeDef(int(e)); ok && td.Declaring < 0 &&
				im.md.String(td.Namespace) == ns && im.md.String(td.Name) == top {
				next = int(im.imageOf[e])
				break
			}
		}
		nd, ok := im.md.Image(next)
		if !ok || next == image {
			return 0, false
		}
		image, asm = next, strings.ToLower(trimDLL(im.md.String(nd.Name)))
	}
	return 0, false
}

// buildIndex indexes every typedef by image and name, skipping any whose
// name can't be read.
func (im *Image) buildIndex() {
	im.index = map[key]int{}
	im.unique = map[[2]string]int{}
	im.images = map[string]int{}
	for k := range im.md.Images() {
		d, _ := im.md.Image(k)
		n := strings.ToLower(trimDLL(im.md.String(d.Name)))
		if _, ok := im.images[n]; !ok {
			im.images[n] = k
		}
	}
	im.mu.Lock()
	defer im.mu.Unlock()
	for i := range im.md.TypeDefs() {
		ns, name, err := im.name(i)
		d, ok := im.md.Image(int(im.imageOf[i]))
		if err != nil || !ok {
			continue
		}
		k := key{strings.ToLower(trimDLL(im.md.String(d.Name))), ns, name}
		if _, ok := im.index[k]; !ok {
			im.index[k] = i
		}
		u := [2]string{ns, name}
		if _, ok := im.unique[u]; ok {
			im.unique[u] = -1
		} else {
			im.unique[u] = i
		}
	}
}

// trimDLL is an assembly name without ".dll", in any case.
func trimDLL(s string) string {
	if len(s) > 4 && strings.EqualFold(s[len(s)-4:], ".dll") {
		return s[:len(s)-4]
	}
	return s
}
