package il2cpptest

import "encoding/binary"

// WithLiterals is the metadata file meta, which has none, with the
// strings lits as those written in its code.
func WithLiterals(meta []byte, lits ...string) []byte {
	version := int(binary.LittleEndian.Uint32(meta[4:]))
	header := HeaderSizeOf(version)
	var table, data []byte
	for _, s := range lits {
		table = binary.LittleEndian.AppendUint32(table, uint32(len(s)))
		table = binary.LittleEndian.AppendUint32(table, uint32(len(data)))
		data = append(data, s...)
	}
	for len(data)%8 != 0 {
		data = append(data, 0)
	}
	out := append([]byte(nil), meta[:header]...)
	out = append(append(append(out, table...), data...), meta[header:]...)
	for i := range SectionsOf(version) {
		off, size := Section(meta, i)
		SetSection(out, i, off+int32(len(table)+len(data)), size)
	}
	SetSection(out, 0, int32(header), int32(len(table)))
	SetSection(out, 1, int32(header)+int32(len(table)), int32(len(data)))
	return out
}
