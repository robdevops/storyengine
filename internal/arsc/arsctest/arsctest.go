// Package arsctest writes small resource tables for tests, as arsc.Read
// reads them: one package, its resources each a file.
package arsctest

import (
	"encoding/binary"
	"slices"
)

// Entry is a resource: its id, 0xPPTTEEEE, its type's name, and, in one
// configuration, the file it is: for a density, 0 for any, and a
// language, "" for any. Name is its name, if it has one; a value of
// another type than a string is Value's, if it is set, with its Data.
type Entry struct {
	ID      uint32
	Type    string
	Path    string
	Density uint16
	Lang    string
	Name    string
	Value   byte
	Data    uint32
}

var le = binary.LittleEndian

// chunk is a chunk of type typ, its header hdr, then body.
func chunk(typ uint16, hdr, body []byte) []byte {
	b := le.AppendUint16(nil, typ)
	b = le.AppendUint16(b, uint16(8+len(hdr)))
	b = le.AppendUint32(b, uint32(8+len(hdr)+len(body)))
	return append(append(b, hdr...), body...)
}

// pool is a string pool of strs, in UTF-8.
func pool(strs []string) []byte {
	var offs, data []byte
	for _, s := range strs {
		offs = le.AppendUint32(offs, uint32(len(data)))
		data = append(data, byte(len(s)), byte(len(s)))
		data = append(append(data, s...), 0)
	}
	for len(data)%4 != 0 {
		data = append(data, 0)
	}
	hdr := le.AppendUint32(nil, uint32(len(strs)))
	hdr = le.AppendUint32(hdr, 0)
	hdr = le.AppendUint32(hdr, 0x100) // UTF-8
	hdr = le.AppendUint32(hdr, uint32(28+len(offs)))
	hdr = le.AppendUint32(hdr, 0)
	return chunk(0x0001, hdr, append(offs, data...))
}

// Table is a resource table of entries, all of one package, the first's.
func Table(entries ...Entry) []byte {
	var paths, types, names []string
	for _, e := range entries {
		if e.Name != "" && !slices.Contains(names, e.Name) {
			names = append(names, e.Name)
		}
		paths = append(paths, e.Path)
		if t := int(e.ID >> 16 & 0xff); len(types) < t {
			types = append(types, make([]string, t-len(types))...)
		}
		types[e.ID>>16&0xff-1] = e.Type
	}
	var body []byte
	type cfg struct {
		typ     uint32
		density uint16
		lang    string
	}
	var cfgs []cfg
	for _, e := range entries {
		c := cfg{e.ID >> 16 & 0xff, e.Density, e.Lang}
		if !slices.Contains(cfgs, c) {
			cfgs = append(cfgs, c)
		}
	}
	for _, c := range cfgs {
		n := 0
		for _, e := range entries {
			if e.ID>>16&0xff == c.typ {
				n = max(n, int(e.ID&0xffff)+1)
			}
		}
		config := make([]byte, 64)
		le.PutUint32(config, 64)
		copy(config[8:10], c.lang)
		le.PutUint16(config[14:], c.density)
		offs, data := make([]byte, 4*n), []byte{}
		for k := range n {
			le.PutUint32(offs[4*k:], 0xffffffff)
		}
		for i, e := range entries {
			if e.ID>>16&0xff == c.typ && e.Density == c.density && e.Lang == c.lang {
				k := int(e.ID & 0xffff)
				le.PutUint32(offs[4*k:], uint32(len(data)))
				data = le.AppendUint16(data, 8)
				data = le.AppendUint16(data, 0)
				data = le.AppendUint32(data, uint32(max(slices.Index(names, e.Name), 0)))
				data = le.AppendUint16(data, 8)
				if e.Value != 0 {
					data = append(data, 0, e.Value)
					data = le.AppendUint32(data, e.Data)
				} else {
					data = append(data, 0, 0x03)
					data = le.AppendUint32(data, uint32(i))
				}
			}
		}
		hdr := []byte{byte(c.typ), 0, 0, 0}
		hdr = le.AppendUint32(hdr, uint32(n))
		hdr = le.AppendUint32(hdr, uint32(8+12+64+len(offs)))
		hdr = append(hdr, config...)
		body = append(body, chunk(0x0201, hdr, append(offs, data...))...)
	}
	typePool := pool(types)
	pkgHdr := make([]byte, 280)
	le.PutUint32(pkgHdr, entries[0].ID>>24)
	le.PutUint32(pkgHdr[260:], 288) // the type strings, after the header
	le.PutUint32(pkgHdr[268:], uint32(288+len(typePool)))
	pkg := chunk(0x0200, pkgHdr, append(append(typePool, pool(names)...), body...))
	return chunk(0x0002, le.AppendUint32(nil, 1), append(pool(paths), pkg...))
}
