package clr

import "math/bits"

// The metadata tables, by number.
const (
	tModule                 = 0x00
	tTypeRef                = 0x01
	tTypeDef                = 0x02
	tFieldPtr               = 0x03
	tField                  = 0x04
	tMethodPtr              = 0x05
	tMethod                 = 0x06
	tParamPtr               = 0x07
	tParam                  = 0x08
	tInterfaceImpl          = 0x09
	tMemberRef              = 0x0a
	tConstant               = 0x0b
	tCustomAttribute        = 0x0c
	tFieldMarshal           = 0x0d
	tDeclSecurity           = 0x0e
	tClassLayout            = 0x0f
	tFieldLayout            = 0x10
	tStandAloneSig          = 0x11
	tEventMap               = 0x12
	tEventPtr               = 0x13
	tEvent                  = 0x14
	tPropertyMap            = 0x15
	tPropertyPtr            = 0x16
	tProperty               = 0x17
	tMethodSemantics        = 0x18
	tMethodImpl             = 0x19
	tModuleRef              = 0x1a
	tTypeSpec               = 0x1b
	tImplMap                = 0x1c
	tFieldRVA               = 0x1d
	tEncLog                 = 0x1e
	tEncMap                 = 0x1f
	tAssembly               = 0x20
	tAssemblyProcessor      = 0x21
	tAssemblyOS             = 0x22
	tAssemblyRef            = 0x23
	tAssemblyRefProcessor   = 0x24
	tAssemblyRefOS          = 0x25
	tFile                   = 0x26
	tExportedType           = 0x27
	tManifestResource       = 0x28
	tNestedClass            = 0x29
	tGenericParam           = 0x2a
	tMethodSpec             = 0x2b
	tGenericParamConstraint = 0x2c
	nTables                 = 0x2d
	none                    = -1
)

// The coded indexes: each names one of a few tables in its low bits.
const (
	cTypeDefOrRef = iota
	cHasConstant
	cHasCustomAttribute
	cHasFieldMarshal
	cHasDeclSecurity
	cMemberRefParent
	cHasSemantics
	cMethodDefOrRef
	cMemberForwarded
	cImplementation
	cCustomAttributeType
	cResolutionScope
	cTypeOrMethodDef
	nCoded
)

var coded = [nCoded][]int{
	cTypeDefOrRef:        {tTypeDef, tTypeRef, tTypeSpec},
	cHasConstant:         {tField, tParam, tProperty},
	cHasCustomAttribute:  {tMethod, tField, tTypeRef, tTypeDef, tParam, tInterfaceImpl, tMemberRef, tModule, tDeclSecurity, tProperty, tEvent, tStandAloneSig, tModuleRef, tTypeSpec, tAssembly, tAssemblyRef, tFile, tExportedType, tManifestResource, tGenericParam, tGenericParamConstraint, tMethodSpec},
	cHasFieldMarshal:     {tField, tParam},
	cHasDeclSecurity:     {tTypeDef, tMethod, tAssembly},
	cMemberRefParent:     {tTypeDef, tTypeRef, tModuleRef, tMethod, tTypeSpec},
	cHasSemantics:        {tEvent, tProperty},
	cMethodDefOrRef:      {tMethod, tMemberRef},
	cMemberForwarded:     {tField, tMethod},
	cImplementation:      {tFile, tAssemblyRef, tExportedType},
	cCustomAttributeType: {none, none, tMethod, tMemberRef, none},
	cResolutionScope:     {tModule, tModuleRef, tAssemblyRef, tTypeRef},
	cTypeOrMethodDef:     {tTypeDef, tMethod},
}

// A column is a fixed-size number (1 to 4 bytes), a heap index, an index
// of a table's row, or a coded index.
type column struct {
	kind uint8
	arg  uint8 // the size, the table, or the coded index
}

const (
	kFixed = iota
	kStr
	kGuid
	kBlob
	kIndex
	kCoded
)

func fx(n uint8) column { return column{kFixed, n} }
func ix(t uint8) column { return column{kIndex, t} }
func cx(c uint8) column { return column{kCoded, c} }

var (
	str  = column{kStr, 0}
	guid = column{kGuid, 0}
	blob = column{kBlob, 0}
)

var schema = [nTables][]column{
	tModule:                 {fx(2), str, guid, guid, guid},
	tTypeRef:                {cx(cResolutionScope), str, str},
	tTypeDef:                {fx(4), str, str, cx(cTypeDefOrRef), ix(tField), ix(tMethod)},
	tFieldPtr:               {ix(tField)},
	tField:                  {fx(2), str, blob},
	tMethodPtr:              {ix(tMethod)},
	tMethod:                 {fx(4), fx(2), fx(2), str, blob, ix(tParam)},
	tParamPtr:               {ix(tParam)},
	tParam:                  {fx(2), fx(2), str},
	tInterfaceImpl:          {ix(tTypeDef), cx(cTypeDefOrRef)},
	tMemberRef:              {cx(cMemberRefParent), str, blob},
	tConstant:               {fx(2), cx(cHasConstant), blob},
	tCustomAttribute:        {cx(cHasCustomAttribute), cx(cCustomAttributeType), blob},
	tFieldMarshal:           {cx(cHasFieldMarshal), blob},
	tDeclSecurity:           {fx(2), cx(cHasDeclSecurity), blob},
	tClassLayout:            {fx(2), fx(4), ix(tTypeDef)},
	tFieldLayout:            {fx(4), ix(tField)},
	tStandAloneSig:          {blob},
	tEventMap:               {ix(tTypeDef), ix(tEvent)},
	tEventPtr:               {ix(tEvent)},
	tEvent:                  {fx(2), str, cx(cTypeDefOrRef)},
	tPropertyMap:            {ix(tTypeDef), ix(tProperty)},
	tPropertyPtr:            {ix(tProperty)},
	tProperty:               {fx(2), str, blob},
	tMethodSemantics:        {fx(2), ix(tMethod), cx(cHasSemantics)},
	tMethodImpl:             {ix(tTypeDef), cx(cMethodDefOrRef), cx(cMethodDefOrRef)},
	tModuleRef:              {str},
	tTypeSpec:               {blob},
	tImplMap:                {fx(2), cx(cMemberForwarded), str, ix(tModuleRef)},
	tFieldRVA:               {fx(4), ix(tField)},
	tEncLog:                 {fx(4), fx(4)},
	tEncMap:                 {fx(4)},
	tAssembly:               {fx(4), fx(2), fx(2), fx(2), fx(2), fx(4), blob, str, str},
	tAssemblyProcessor:      {fx(4)},
	tAssemblyOS:             {fx(4), fx(4), fx(4)},
	tAssemblyRef:            {fx(2), fx(2), fx(2), fx(2), fx(4), blob, str, str, blob},
	tAssemblyRefProcessor:   {fx(4), ix(tAssemblyRef)},
	tAssemblyRefOS:          {fx(4), fx(4), fx(4), ix(tAssemblyRef)},
	tFile:                   {fx(4), str, blob},
	tExportedType:           {fx(4), fx(4), str, str, cx(cImplementation)},
	tManifestResource:       {fx(4), fx(4), str, cx(cImplementation)},
	tNestedClass:            {ix(tTypeDef), ix(tTypeDef)},
	tGenericParam:           {fx(2), fx(2), cx(cTypeOrMethodDef), str},
	tMethodSpec:             {cx(cMethodDefOrRef), blob},
	tGenericParamConstraint: {ix(tGenericParam), cx(cTypeDefOrRef)},
}

type table struct {
	rows uint32
	data []byte  // rows × size bytes
	size int     // of a row
	off  []uint8 // of each column in a row
	wide []bool  // whether each column is 4 bytes, else 2 (fixed ones aside)
}

type tables [nTables]table

// A tables stream whose heap flags have heapExtraData has extraDataSize
// bytes more after its row counts.
const (
	heapExtraData = 0x40
	extraDataSize = 4
)

// read reads the tables stream's header and finds each table's rows.
func (ts *tables) read(s []byte) error {
	if len(s) < 24 {
		return ErrFormat
	}
	heaps := s[6]
	valid := uint64(u32(s, 8)) | uint64(u32(s, 12))<<32
	if valid>>nTables != 0 {
		return ErrFormat // tables this package can't size
	}
	p := uint64(24)
	for t := range nTables {
		if valid&(1<<t) != 0 {
			if p+4 > uint64(len(s)) {
				return ErrFormat
			}
			ts[t].rows = u32(s, p)
			p += 4
		}
	}
	if heaps&heapExtraData != 0 {
		p += extraDataSize
	}
	if p > uint64(len(s)) {
		return ErrFormat
	}
	codedWide := func(c int) bool {
		var most uint32
		for _, t := range coded[c] {
			if t != none {
				most = max(most, ts[t].rows)
			}
		}
		return most >= 1<<(16-bits.Len(uint(len(coded[c])-1)))
	}
	for t := range nTables {
		tb := &ts[t]
		for _, c := range schema[t] {
			tb.off = append(tb.off, uint8(tb.size))
			var n int
			w := false
			switch c.kind {
			case kFixed:
				n = int(c.arg)
			case kStr:
				w = heaps&1 != 0
			case kGuid:
				w = heaps&2 != 0
			case kBlob:
				w = heaps&4 != 0
			case kIndex:
				w = ts[c.arg].rows >= 1<<16
			case kCoded:
				w = codedWide(int(c.arg))
			}
			if c.kind != kFixed {
				n = 2
				if w {
					n = 4
				}
			}
			tb.wide = append(tb.wide, w)
			tb.size += n
		}
		n := uint64(tb.rows) * uint64(tb.size)
		if n > uint64(len(s))-min(p, uint64(len(s))) {
			return ErrFormat
		}
		tb.data = s[p : p+n]
		p += n
	}
	return nil
}

// cell is column c of row r, from 1, of table t; 0 if there's no such row.
func (ts *tables) cell(t int, r uint32, c int) uint32 {
	tb := &ts[t]
	if r == 0 || r > tb.rows {
		return 0
	}
	o := uint64(r-1)*uint64(tb.size) + uint64(tb.off[c])
	col := schema[t][c]
	if col.kind == kFixed {
		switch col.arg {
		case 2:
			return u16(tb.data, o)
		case 4:
			return u32(tb.data, o)
		}
		return 0
	}
	if tb.wide[c] {
		return u32(tb.data, o)
	}
	return u16(tb.data, o)
}

// decode splits coded index v of kind c into a table and a row; table
// none if the tag names no table.
func decode(c int, v uint32) (int, uint32) {
	n := bits.Len(uint(len(coded[c]) - 1))
	tag := v & (1<<n - 1)
	if int(tag) >= len(coded[c]) {
		return none, 0
	}
	return coded[c][tag], v >> n
}
