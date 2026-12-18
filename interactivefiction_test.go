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
	if st == nil || st.Title != "Alice and Bob" || st.Category != ifHeading || st.IFPath != path {
		t.Fatalf("unexpected story: %#v", st)
	}
}

func TestZCodeCatalog(t *testing.T) {
	r := newRig(t, nil)
	raw := make([]byte, 64)
	raw[0] = 8
	var blorb bytes.Buffer
	blorb.WriteString("FORM\x00\x00\x00LIFRSZCOD\x00\x00\x00@")
	blorb.Write(raw)
	for name, data := range map[string][]byte{"alice.z8": raw, "bob.zblorb": blorb.Bytes()} {
		if err := os.WriteFile(filepath.Join(r.s.cfg.StoryDir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if added, err := r.s.reload(); err != nil || added != 2 {
		t.Fatalf("reload: %d, %v", added, err)
	}
	for _, name := range []string{"alice", "bob"} {
		st := r.s.stories[name]
		if st == nil || !st.IFZCode || st.Category != ifHeading {
			t.Fatalf("unexpected story: %#v", st)
		}
	}
}
