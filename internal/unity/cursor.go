package unity

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"
)

// cursor reads numbers and strings from b in order. A read past the end
// gives zero and sets err, which stays set.
type cursor struct {
	b     []byte
	p     int
	order binary.ByteOrder
	err   error
}

func (c *cursor) take(n int) []byte {
	if c.err != nil || n < 0 || n > len(c.b)-c.p {
		c.err = ErrFormat
		return nil
	}
	c.p += n
	return c.b[c.p-n : c.p]
}

func (c *cursor) skip(n int) { c.take(n) }

func (c *cursor) u8() uint8 {
	if b := c.take(1); b != nil {
		return b[0]
	}
	return 0
}

func (c *cursor) u16() uint16 {
	if b := c.take(2); b != nil {
		return c.order.Uint16(b)
	}
	return 0
}

func (c *cursor) u32() uint32 {
	if b := c.take(4); b != nil {
		return c.order.Uint32(b)
	}
	return 0
}

func (c *cursor) u64() uint64 {
	if b := c.take(8); b != nil {
		return c.order.Uint64(b)
	}
	return 0
}

func (c *cursor) i32() int32   { return int32(c.u32()) }
func (c *cursor) f32() float32 { return math.Float32frombits(c.u32()) }

// align moves to the next multiple of 4 from the start of b, or to the
// end of b: Unity leaves out the padding at the end of an object.
func (c *cursor) align() {
	if r := c.p % 4; r != 0 && c.err == nil {
		c.p = min(c.p+4-r, len(c.b))
	}
}

// cstr reads a string ended by a zero byte.
func (c *cursor) cstr() string {
	if c.err != nil {
		return ""
	}
	i := bytes.IndexByte(c.b[c.p:], 0)
	if i < 0 {
		c.err = ErrFormat
		return ""
	}
	s := string(c.b[c.p : c.p+i])
	c.p += i + 1
	return s
}

// count reads a count of items of at least each bytes, so that the count
// can't promise more than the rest of b holds.
func (c *cursor) count(each int) int {
	n := c.i32()
	if n < 0 || each > 0 && int64(n) > int64(len(c.b)-c.p)/int64(each) {
		c.err = ErrFormat
		return 0
	}
	return int(n)
}

// bytes reads a 32-bit length and that many bytes, then aligns: Unity's
// strings and byte arrays.
func (c *cursor) bytes() []byte {
	b := c.take(c.count(1))
	c.align()
	return b
}

func (c *cursor) str() string { return string(c.bytes()) }

// readFull fills p from r at off. A reader may report io.EOF along with
// the last bytes it was asked for, and that is no error.
func readFull(r io.ReaderAt, p []byte, off int64) error {
	if n, _ := r.ReadAt(p, off); n != len(p) {
		return ErrFormat
	}
	return nil
}
