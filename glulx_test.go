package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func TestGlulxCatalog(t *testing.T) {
	var container bytes.Buffer
	container.WriteString("FORM\x00\x00\x00\x00IFRS")
	chunk := func(kind string, data []byte) {
		container.WriteString(kind)
		binary.Write(&container, binary.BigEndian, uint32(len(data)))
		container.Write(data)
		if len(data)%2 != 0 {
			container.WriteByte(0)
		}
	}
	program := make([]byte, 36)
	copy(program, "Glul")
	chunk("GLUL", program)
	chunk("IFmd", []byte("<ifindex><story><bibliographic><title>Alice and Bob</title></bibliographic></story></ifindex>"))
	data := container.Bytes()
	binary.BigEndian.PutUint32(data[4:8], uint32(len(data)-8))

	r := newRig(t, nil)
	path := filepath.Join(r.s.cfg.StoryDir, "sample.gblorb")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if added, err := r.s.reload(); err != nil || added != 1 {
		t.Fatalf("reload: %d, %v", added, err)
	}
	st := r.s.stories["sample"]
	if st == nil || st.Title != "Alice and Bob" || st.Category != glulxHeading || st.GlulxPath != path {
		t.Fatalf("unexpected story: %#v", st)
	}
}
