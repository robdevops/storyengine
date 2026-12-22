package il2cpp

import "fmt"

// Il2CppMetadataRegistration is 16 eight-byte words: counts, each followed
// by its table's address. The words this reader uses, by index:
const (
	regTypesCount       = 6
	regTypes            = 7
	regFieldOffsetCount = 10 // equals the typedef count
	regTypeSizesCount   = 12 // equals it too

	maxTypes = 1 << 22 // entries of the types table
)

// byValTag reports whether e is allowed as the tag of a typedef's own
// (by-value) type: CLASS or VALUETYPE, or the tag of a built-in type that
// il2cpp marks by its element type: VOID, the primitives, STRING,
// TYPEDBYREF, I, U and OBJECT.
func byValTag(e Elem) bool {
	switch {
	case e == ElemClass, e == ElemValueType:
		return true
	case e >= ElemVoid && e <= ElemString:
		return true
	case e == ElemTypedByRef, e == ElemI, e == ElemU, e == ElemObject:
		return true
	}
	return false
}

// registration is where the binary keeps the types table: its address and
// its length.
type registration struct {
	types  uint64
	nTypes int
}

// findRegistration finds Il2CppMetadataRegistration without running or
// disassembling anything. Its fieldOffsetsCount and
// typeDefinitionsSizesCount both equal the metadata's typedef count, and
// each is followed by a pointer, so the writable segments are searched for
// that pattern of four words. A candidate counts only if its types table
// lies in the binary, every typedef's own type names that typedef with an
// allowed tag (byValTag), and every field's type is in the table; exactly
// one candidate must pass.
func findRegistration(bin *Binary, md *Metadata) (registration, error) {
	n := uint64(md.TypeDefs())
	if n == 0 {
		return registration{}, fmt.Errorf("%w: metadata with no typedefs", ErrFormat)
	}
	var found []registration
	var tried int
	bin.DataWords(func(va uint64, at func(int) uint64) bool {
		if at(0) != n || at(2) != n || !bin.Mapped(at(1)) || !bin.Mapped(at(3)) {
			return true
		}
		if tried++; tried > maxCandidates {
			return false
		}
		if r, ok := checkRegistration(bin, md, va-regFieldOffsetCount*8); ok {
			found = append(found, r)
		}
		return len(found) < 2
	})
	switch {
	case tried > maxCandidates:
		return registration{}, fmt.Errorf("%w: MetadataRegistration: over %d candidates", ErrFormat, maxCandidates)
	case len(found) == 0:
		return registration{}, fmt.Errorf("%w: MetadataRegistration not found", ErrFormat)
	case len(found) > 1:
		return registration{}, fmt.Errorf("%w: MetadataRegistration is ambiguous", ErrFormat)
	}
	return found[0], nil
}

// maxCandidates bounds the search's work on a hostile file: each candidate
// costs a read of every typedef's type.
const maxCandidates = 64

// checkRegistration validates a candidate registration at va.
func checkRegistration(bin *Binary, md *Metadata, va uint64) (registration, bool) {
	count, ok1 := bin.U64(va + regTypesCount*8)
	types, ok2 := bin.U64(va + regTypes*8)
	if !ok1 || !ok2 || count <= uint64(md.TypeDefs()) || count > maxTypes {
		return registration{}, false
	}
	// The table must be readable to its end, and in one segment: a table
	// that runs off its segment fails on the last word.
	if types%8 != 0 || types > ^uint64(0)-count*8 {
		return registration{}, false
	}
	first, ok1 := bin.U64(types)
	if _, ok2 := bin.U64(types + (count-1)*8); !ok1 || !ok2 || !bin.Mapped(first) {
		return registration{}, false
	}
	for a := types + 0x1000; a < types+count*8; a += 0x1000 {
		if !bin.Mapped(a) {
			return registration{}, false
		}
	}
	r := registration{types: types, nTypes: int(count)}
	for i := range md.TypeDefs() {
		td, _ := md.TypeDef(i)
		if td.ByVal < 0 || int(td.ByVal) >= r.nTypes {
			return registration{}, false
		}
		data, bits, ok := r.raw(bin, int(td.ByVal))
		if !ok || data != uint64(i) || !byValTag(Elem(bits>>16)) {
			return registration{}, false
		}
	}
	for i := range md.Fields() {
		f, _ := md.Field(i)
		if f.Type < 0 || int(f.Type) >= r.nTypes {
			return registration{}, false
		}
	}
	return r, true
}

// ptr is the address of type i's Il2CppType.
func (r registration) ptr(bin *Binary, i int) (uint64, bool) {
	if i < 0 || i >= r.nTypes {
		return 0, false
	}
	return bin.U64(r.types + uint64(i)*8)
}

// raw is type i's Il2CppType: its data word and its bits.
func (r registration) raw(bin *Binary, i int) (data uint64, bits uint32, ok bool) {
	p, ok := r.ptr(bin, i)
	if !ok {
		return 0, 0, false
	}
	return rawType(bin, p)
}

// rawType is the Il2CppType at va: 8 bytes of data, then a uint32 with the
// attributes in bits 0-15 and the element tag in bits 16-23.
func rawType(bin *Binary, va uint64) (data uint64, bits uint32, ok bool) {
	data, ok1 := bin.U64(va)
	bits, ok2 := bin.U32(va + 8)
	return data, bits, ok1 && ok2
}
