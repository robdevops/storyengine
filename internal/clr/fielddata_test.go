package clr_test

import (
	"bytes"
	"testing"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/clr/clrtest"
)

func TestFieldData(t *testing.T) {
	data := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
	typ := &clrtest.Type{Name: "Alice", Fields: []*clrtest.Field{
		{Name: "plain", Flags: clr.FieldStatic, Type: clrtest.I4},
		{Name: "held", Flags: clr.FieldStatic, Type: clrtest.I8, Data: data},
	}}
	asm := clrtest.Asm{Name: "Bob", Types: []*clrtest.Type{typ}}
	a, err := clr.Read(asm.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	const plain, held = 0x04000001, 0x04000002
	if b, ok := a.FieldData(held, len(data)); !ok || !bytes.Equal(b, data) {
		t.Errorf("held: %v %v, want %v", b, ok, data)
	}
	if b, ok := a.FieldData(held, 4); !ok || !bytes.Equal(b, data[:4]) {
		t.Errorf("held's first 4 bytes: %v %v", b, ok)
	}
	for _, c := range []struct {
		name string
		tok  uint32
		n    int
	}{
		{"no data", plain, 4},
		{"no such field", 0x04000009, 4},
		{"not a field", 0x06000001, 4},
		{"negative", held, -1},
		{"past the file", held, 1 << 30},
	} {
		if _, ok := a.FieldData(c.tok, c.n); ok {
			t.Errorf("%s: data", c.name)
		}
	}
}
