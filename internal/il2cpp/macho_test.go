package il2cpp_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/il2cpp"
	"github.com/robdevops/storyengine/internal/il2cpp/il2cpptest"
)

func machLib() *il2cpptest.ELF {
	e := &il2cpptest.ELF{MachO: true}
	e.Seg(0x4000, il2cpptest.PFR|il2cpptest.PFX, words(7))
	e.Seg(0x8000, il2cpptest.PFR|il2cpptest.PFW, words(0, 5)).Memsz = 32
	e.Pointer(0x8000, 0x4000)
	return e
}

func openMach(b []byte) (*il2cpp.Binary, error) {
	return il2cpp.OpenMachO(bytes.NewReader(b), int64(len(b)))
}

func TestMachO(t *testing.T) {
	e := machLib()
	// An app whose code isn't encrypted says so.
	e.Cmds = []il2cpptest.MachCmd{{Cmd: il2cpptest.LCEncryption64, Data: make([]byte, 16)}}
	b, err := openMach(e.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	wantU64(t, b, 0x4000, 7)
	wantU64(t, b, 0x8000, 0x4000)
	wantU64(t, b, 0x8008, 5)
	if v, ok := b.U64(0x8010); ok && v != 0 {
		t.Errorf("past what the file has: %#x", v)
	}
	if !b.Mapped(0x8000) || b.Mapped(0x6000) {
		t.Error("Mapped is wrong")
	}
}

// TestMachOChained: pointers in chains, over several pages, read as the
// same library's do that has them as they are.
func TestMachOChained(t *testing.T) {
	lib := func(kind uint16) *il2cpp.Binary {
		e := &il2cpptest.ELF{MachO: true, Chained: kind}
		e.Seg(0x4000, il2cpptest.PFR|il2cpptest.PFX, words(7))
		e.Seg(0x8000, il2cpptest.PFR|il2cpptest.PFW, make([]byte, 0xc010))
		for _, va := range []uint64{0x8000, 0x8008, 0xbff8, 0xc004, 0x14008} { // (none in its third page)
			e.Pointer(va, 0x4000+va%0x1000)
		}
		b, err := openMach(e.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	plain, far, near := lib(0), lib(2), lib(6)
	for va := uint64(0x8000); va+8 <= 0x14010; va += 4 {
		want, _ := plain.U64(va)
		wantU64(t, far, va, want)
		wantU64(t, near, va, want)
	}
	wantU64(t, far, 0xc004, 0x4004)
}

// TestMachOChainsBroken: a table of chains that is damaged is an error,
// or harmless, and never a crash.
func TestMachOChainsBroken(t *testing.T) {
	e := machLib()
	e.Chained = 2
	good := e.Bytes()
	from := bytes.LastIndex(good, []byte{0, 0, 0, 0, 32, 0, 0, 0})
	if from < 0 {
		t.Fatal("no table")
	}
	wrong := 0
	for i := from; i < len(good); i++ {
		for _, v := range []byte{1, 0x7f, 0xff} {
			b := bytes.Clone(good)
			b[i] = v
			if _, err := openMach(b); err != nil {
				wrong++
				if !errors.Is(err, il2cpp.ErrFormat) {
					t.Errorf("byte %d as %d: %v", i-from, v, err)
				}
			}
		}
	}
	if wrong < 30 {
		t.Errorf("only %d refused", wrong)
	}
}

// TestMachOAppStore: of a library whose code is encrypted the rest reads
// as ever, and nothing is read of its code.
func TestMachOAppStore(t *testing.T) {
	e := machLib()
	e.AppStore = true
	b, err := openMach(e.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	wantU64(t, b, 0x8000, 0x4000)
	if v, ok := b.U64(0x4000); ok {
		t.Errorf("read %#x of its code", v)
	}
	if !b.Mapped(0x4000) {
		t.Error("its code isn't mapped")
	}
}

func TestMachOErrors(t *testing.T) {
	for want, change := range map[string]func(e *il2cpptest.ELF){
		"processor": func(e *il2cpptest.ELF) { e.Machine = il2cpptest.EMX8664 },
		"chained": func(e *il2cpptest.ELF) {
			e.Cmds = []il2cpptest.MachCmd{{Cmd: il2cpptest.LCChainedFixups, Data: make([]byte, 8)}}
		},
		"of kind 1 are not": func(e *il2cpptest.ELF) { e.Chained = 1 },
		"segment": func(e *il2cpptest.ELF) {
			for range 99 {
				e.Seg(0x8000, il2cpptest.PFR, nil)
			}
		},
		"data is encrypted": func(e *il2cpptest.ELF) {
			e.AppStore = true
			e.Segs[1].Flags |= il2cpptest.PFX
		},
		"overlap": func(e *il2cpptest.ELF) { e.Seg(0x8008, il2cpptest.PFR, words(0)) },
		"memory":  func(e *il2cpptest.ELF) { e.Segs[1].Memsz = 1 << 30 },
	} {
		e := machLib()
		change(e)
		if _, err := openMach(e.Bytes()); !errors.Is(err, il2cpp.ErrFormat) || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
	}
	good := machLib().Bytes()
	mod := func(at int, v uint32) []byte {
		b := bytes.Clone(good)
		binary.LittleEndian.PutUint32(b[at:], v)
		return b
	}
	for name, b := range map[string][]byte{
		"empty":                  nil,
		"cut in its header":      good[:20],
		"cut in its commands":    good[:60],
		"cut in a segment":       good[:len(good)-4],
		"not a library":          mod(0, 0xfeedface),
		"more commands than fit": mod(16, 99),
		"commands past the end":  mod(20, 1<<30),
		"a command of no size":   mod(36, 0),
		"a command too long":     mod(36, 1<<20),
	} {
		if _, err := openMach(b); !errors.Is(err, il2cpp.ErrFormat) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
