package il2cpptest

import "encoding/binary"

// WithLiterals is the metadata file meta, which has none, with the
// strings lits as those written in its code.
func WithLiterals(meta []byte, lits ...string) []byte {
	var table, data []byte
	for _, s := range lits {
		table = binary.LittleEndian.AppendUint32(table, uint32(len(s)))
		table = binary.LittleEndian.AppendUint32(table, uint32(len(data)))
		data = append(data, s...)
	}
	for len(data)%8 != 0 {
		data = append(data, 0)
	}
	out := append([]byte(nil), meta[:HeaderSize]...)
	out = append(append(append(out, table...), data...), meta[HeaderSize:]...)
	for i := range Sections {
		off, size := Section(meta, i)
		SetSection(out, i, off+int32(len(table)+len(data)), size)
	}
	SetSection(out, 0, HeaderSize, int32(len(table)))
	SetSection(out, 1, HeaderSize+int32(len(table)), int32(len(data)))
	return out
}
