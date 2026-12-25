// Package plist reads the strings at the top of an Apple property list,
// as an iPhone app's Info.plist and InfoPlist.strings are: XML, binary,
// or an old-style list of "key" = "value"; pairs.
package plist

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"io"
	"strings"
	"unicode/utf16"
)

var errFormat = errors.New("not a property list with a dictionary at its top")

const (
	binaryMagic = "bplist00"
	trailerSize = 32
	// objects of a binary list, by their first four bits
	kindASCII = 0x5
	kindUTF16 = 0x6
	kindDict  = 0xd
	kindInt   = 0x1
	// longCount is the count of an object whose own count follows it.
	longCount = 0xf
	// maxText is the most text read of a binary list, whose keys and
	// values can all be one long string.
	maxText = 16 << 20
)

// Strings is each string of the dictionary the property list b
// holds, by its key; its other values are left out.
func Strings(b []byte) (map[string]string, error) {
	switch {
	case bytes.HasPrefix(b, []byte(binaryMagic)):
		return readBinary(b)
	case bytes.HasPrefix(b, []byte{0xff, 0xfe}), bytes.HasPrefix(b, []byte{0xfe, 0xff}):
		b = fromUTF16(b)
	}
	b = bytes.TrimPrefix(b, []byte("\ufeff"))
	if bytes.HasPrefix(bytes.TrimSpace(b), []byte("<")) {
		return readXML(b)
	}
	return readPairs(string(b))
}

// fromUTF16 is b, UTF-16 with a byte order mark, as UTF-8.
func fromUTF16(b []byte) []byte {
	var order binary.ByteOrder = binary.LittleEndian
	if b[0] == 0xfe {
		order = binary.BigEndian
	}
	return []byte(units(b[2:], order))
}

// units is b, UTF-16 in the order given, as a string.
func units(b []byte, order binary.ByteOrder) string {
	u := make([]uint16, len(b)/2)
	for i := range u {
		u[i] = order.Uint16(b[2*i:])
	}
	return string(utf16.Decode(u))
}

// readXML reads an XML property list.
func readXML(b []byte) (map[string]string, error) {
	dec := xml.NewDecoder(bytes.NewReader(b))
	var out map[string]string
	depth, key := 0, "" // depth: of the element being read, the plist itself 1
	var text strings.Builder
	for {
		tok, err := dec.Token()
		if err == io.EOF && out != nil {
			return out, nil
		}
		if err != nil {
			return nil, errFormat
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			text.Reset()
			if depth == 2 && t.Name.Local == "dict" && out == nil {
				out = map[string]string{}
			}
		case xml.CharData:
			text.Write(t)
		case xml.EndElement:
			if depth == 3 && out != nil {
				switch t.Name.Local {
				case "key":
					key = text.String()
				case "string":
					out[key] = text.String()
				}
			}
			depth--
		}
	}
}

// readPairs reads the "key" = "value"; pairs of an old-style list.
func readPairs(s string) (map[string]string, error) {
	out := map[string]string{}
	word := func() (string, bool) { // the next word, in quotes or bare
		for {
			s = strings.TrimLeft(s, " \t\r\n")
			switch {
			case strings.HasPrefix(s, "/*"):
				_, rest, ok := strings.Cut(s, "*/")
				if !ok {
					return "", false
				}
				s = rest
				continue
			case strings.HasPrefix(s, "//"):
				_, s, _ = strings.Cut(s, "\n")
				continue
			}
			break
		}
		if !strings.HasPrefix(s, `"`) {
			i := strings.IndexAny(s, " \t\r\n=;")
			if i <= 0 {
				return "", false
			}
			w := s[:i]
			s = s[i:]
			return w, true
		}
		const quote, escape = 0x22, 0x5c
		var b strings.Builder
		for i := 1; i < len(s); i++ {
			switch c := s[i]; {
			case c == quote:
				s = s[i+1:]
				return b.String(), true
			case c == escape && i+1 < len(s):
				i++
				switch s[i] {
				case 'n':
					b.WriteByte('\n')
				case 't':
					b.WriteByte('\t')
				default:
					b.WriteByte(s[i])
				}
			default:
				b.WriteByte(c)
			}
		}
		return "", false
	}
	sign := func(c string) bool {
		s = strings.TrimLeft(s, " \t\r\n")
		rest, ok := strings.CutPrefix(s, c)
		s = rest
		return ok
	}
	for {
		k, ok := word()
		if !ok {
			break
		}
		if !sign("=") {
			return nil, errFormat
		}
		v, ok := word()
		if !ok || !sign(";") {
			return nil, errFormat
		}
		out[k] = v
	}
	if len(out) == 0 || strings.TrimSpace(s) != "" {
		return nil, errFormat
	}
	return out, nil
}

// list is a binary property list, open: its bytes, and where each of its
// objects is.
type list struct {
	b    []byte
	refs int // the bytes of a reference to an object
	at   []uint64
}

// number is the big-endian number in b.
func number(b []byte) uint64 {
	var n uint64
	for _, c := range b {
		n = n<<8 | uint64(c)
	}
	return n
}

// readBinary reads a binary property list.
func readBinary(b []byte) (map[string]string, error) {
	if len(b) < len(binaryMagic)+trailerSize {
		return nil, errFormat
	}
	end := uint64(len(b) - trailerSize)
	t := b[end:]
	size, refs := uint64(t[6]), int(t[7])
	n, top, table := number(t[8:16]), number(t[16:24]), number(t[24:32])
	if size < 1 || size > 8 || refs < 1 || refs > 8 || n > end || table > end || n*size > end-table || top >= n {
		return nil, errFormat
	}
	l := list{b: b[:end], refs: refs}
	for i := range n {
		l.at = append(l.at, number(b[table+i*size:table+(i+1)*size]))
	}
	kind, count, body, ok := l.object(top)
	if !ok || kind != kindDict || count > uint64(len(body))/uint64(2*refs) {
		return nil, errFormat
	}
	out, total := map[string]string{}, 0
	ref := func(i uint64) uint64 { return number(body[i*uint64(refs) : (i+1)*uint64(refs)]) }
	for i := range count {
		k, ok1 := l.text(ref(i))
		v, ok2 := l.text(ref(count + i))
		if total += len(k) + len(v); total > maxText {
			return nil, errFormat
		}
		if ok1 && ok2 {
			out[k] = v
		}
	}
	return out, nil
}

// object is object i: its kind, its count, and the bytes from its first
// on; false if it isn't there.
func (l list) object(i uint64) (kind byte, count uint64, body []byte, ok bool) {
	if i >= uint64(len(l.at)) || l.at[i] >= uint64(len(l.b)) {
		return 0, 0, nil, false
	}
	b := l.b[l.at[i]:]
	kind, count, b = b[0]>>4, uint64(b[0]&0xf), b[1:]
	if count == longCount { // the count is a number after it
		if len(b) == 0 || b[0]>>4 != kindInt || b[0]&0xf > 3 {
			return 0, 0, nil, false
		}
		n := 1 << (b[0] & 0xf)
		if len(b) < 1+n {
			return 0, 0, nil, false
		}
		count, b = number(b[1:1+n]), b[1+n:]
	}
	return kind, count, b, true
}

// text is object i, a string; false if it is none.
func (l list) text(i uint64) (string, bool) {
	kind, n, b, ok := l.object(i)
	switch {
	case ok && kind == kindASCII && n <= uint64(len(b)):
		return string(b[:n]), true
	case ok && kind == kindUTF16 && n <= uint64(len(b))/2:
		return units(b[:2*n], binary.BigEndian), true
	}
	return "", false
}
