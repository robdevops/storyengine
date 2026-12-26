package axml_test

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/robdevops/storyengine/internal/axml"
	"github.com/robdevops/storyengine/internal/axml/axmltest"
)

// TestPackage: the package id is read from a manifest's strings in
// UTF-8 or UTF-16, as the attribute's raw value or its typed one.
func TestPackage(t *testing.T) {
	for _, pkg := range []string{"org.example.alice", "org.example.bob_garden_é"} {
		for _, utf8 := range []bool{true, false} {
			for _, typed := range []bool{true, false} {
				if got, err := axml.Package(axmltest.Manifest(pkg, utf8, typed)); err != nil || got != pkg {
					t.Errorf("%s, utf8 %v, typed %v: %q %v", pkg, utf8, typed, got, err)
				}
			}
		}
	}
}

// TestPackageDamaged: a file that isn't a manifest, or is cut short, has
// no package id.
func TestPackageDamaged(t *testing.T) {
	b := axmltest.Manifest("org.example.alice", false, false)
	for n := range len(b) {
		if got, err := axml.Package(b[:n]); err == nil {
			t.Errorf("cut to %d bytes: %q", n, got)
		}
	}
	if _, err := axml.Package([]byte("<manifest package=\"org.example.alice\"/>")); err != axml.ErrFormat {
		t.Errorf("text XML: %v", err)
	}
}

// FuzzPackage: no input makes Package, ViewIDs or Label panic, or run
// long.
func FuzzPackage(f *testing.F) {
	f.Add(axmltest.Manifest("org.example.alice", true, false))
	f.Add(axmltest.Manifest("org.example.bob", false, true))
	f.Add(axmltest.Tree(axmltest.Element{Name: "application", Attrs: []axmltest.Attr{{Res: 0x01010001, Type: 1, Data: 0x7f080001}}},
		axmltest.Element{Name: "TextView", Attrs: []axmltest.Attr{{Res: 0x010100d0, Type: 1, Data: 0x7f0a0001}}}))
	f.Fuzz(func(t *testing.T, b []byte) {
		axml.Package(b)
		axml.ViewIDs(b)
		axml.Label(b)
	})
}

// TestViewIDs: a layout's views' ids, those not gone themselves; an id
// written as a number isn't one.
func TestViewIDs(t *testing.T) {
	const id, vis, ref, num = 0x010100d0, 0x010100dc, 0x01, 0x10
	b := axmltest.Tree(
		axmltest.Element{Name: "LinearLayout", Attrs: []axmltest.Attr{{Res: id, Type: ref, Data: 0x7f0a0001}}},
		axmltest.Element{Name: "TextView", Attrs: []axmltest.Attr{{Res: vis, Type: num, Data: 1}, {Res: id, Type: ref, Data: 0x7f0a0002}}},
		axmltest.Element{Name: "TextView", Attrs: []axmltest.Attr{{Res: id, Type: ref, Data: 0x7f0a0003}, {Res: vis, Type: num, Data: 2}}},
		axmltest.Element{Name: "TextView", Attrs: []axmltest.Attr{{Res: id, Type: num, Data: 0x7f0a0004}}},
		axmltest.Element{Name: "View"},
	)
	got, err := axml.ViewIDs(b)
	if err != nil || len(got) != 2 || got[0] != 0x7f0a0001 || got[1] != 0x7f0a0002 {
		t.Errorf("%x %v", got, err)
	}
	if _, err := axml.ViewIDs([]byte("<a/>")); err != axml.ErrFormat {
		t.Errorf("text XML: %v", err)
	}
}

// TestLabel: the app's name is its <application>'s android:label, a
// reference; one written as text, or none, is 0.
func TestLabel(t *testing.T) {
	const label, ref, str = 0x01010001, 0x01, 0x03
	for _, c := range []struct {
		es   []axmltest.Element
		want uint32
	}{
		{[]axmltest.Element{{Name: "manifest"}, {Name: "application", Attrs: []axmltest.Attr{{Res: label, Type: ref, Data: 0x7f080001}}}}, 0x7f080001},
		{[]axmltest.Element{{Name: "manifest"}, {Name: "activity", Attrs: []axmltest.Attr{{Res: label, Type: ref, Data: 0x7f080002}}}, {Name: "application"}}, 0},
		{[]axmltest.Element{{Name: "application", Attrs: []axmltest.Attr{{Res: label, Type: str, Data: 0}}}}, 0},
	} {
		if got, err := axml.Label(axmltest.Tree(c.es...)); err != nil || got != c.want {
			t.Errorf("%+v: %x %v", c.es, got, err)
		}
	}
}

// TestTree: a layout as a tree, its elements nested, with references,
// strings, and dimensions negative and in sp; and a manifest's
// activities, with its package.
func TestTree(t *testing.T) {
	const id, click, margin, size, width = 0x010100d0, 0x0101026f, 0x010100f6, 0x01010095, 0x010100f4
	b := axmltest.Tree(axmltest.Element{Name: "FrameLayout", Attrs: []axmltest.Attr{{Res: width, Type: 0x10, Data: 0xffffffff}},
		Kids: []axmltest.Element{
			{Name: "ImageView", Attrs: []axmltest.Attr{{Res: id, Type: 0x01, Data: 0x7f0a0001}, {Res: click, Type: 0x03, Str: "openPlan"}}},
			{Name: "LinearLayout", Kids: []axmltest.Element{
				{Name: "TextView", Attrs: []axmltest.Attr{{Res: margin, Type: 0x05, Data: 0xfffff801} /* -8dp */, {Res: size, Type: 0x05, Data: 14<<8 | 2}}},
			}},
		}})
	root, err := axml.Tree(b)
	if err != nil {
		t.Fatal(err)
	}
	if root.Name != "FrameLayout" || len(root.Kids) != 2 || root.Kids[1].Name != "LinearLayout" || len(root.Kids[1].Kids) != 1 {
		t.Fatalf("tree %+v", root)
	}
	if a, ok := root.Attr(width); !ok || int32(a.Data) != -1 {
		t.Errorf("match_parent %+v", a)
	}
	if a, ok := root.Kids[0].Attr(click); !ok || a.Type != axml.TypeString || a.Str != "openPlan" {
		t.Errorf("onClick %+v", a)
	}
	if a, ok := root.Kids[0].Attr(id); !ok || a.Type != axml.TypeReference || a.Data != 0x7f0a0001 {
		t.Errorf("id %+v", a)
	}
	text := root.Kids[1].Kids[0]
	a, _ := text.Attr(margin)
	if v, unit := axml.Dimension(a.Data); v != -8 || unit != 1 {
		t.Errorf("a negative margin %v %d", v, unit)
	}
	a, _ = text.Attr(size)
	if v, unit := axml.Dimension(a.Data); v != 14 || unit != 2 {
		t.Errorf("a text size %v %d", v, unit)
	}
	if _, err := axml.Tree([]byte("<a/>")); err != axml.ErrFormat {
		t.Errorf("text XML: %v", err)
	}
	const name = 0x01010003
	man := axmltest.Tree(axmltest.Element{Name: "manifest", Attrs: []axmltest.Attr{{Name: "package", Type: 0x03, Str: "com.example.garden"}},
		Kids: []axmltest.Element{{Name: "application", Kids: []axmltest.Element{
			{Name: "activity", Attrs: []axmltest.Attr{{Res: name, Type: 0x03, Str: ".Story"}}},
			{Name: "activity", Attrs: []axmltest.Attr{{Res: name, Type: 0x03, Str: "com.example.garden.Plan"}}},
		}}}})
	acts, pkg, err := axml.Activities(man)
	if err != nil || pkg != "com.example.garden" || len(acts) != 2 || acts[0] != ".Story" || acts[1] != "com.example.garden.Plan" {
		t.Errorf("activities %q %q %v", acts, pkg, err)
	}
}

// FuzzTree: no file, however damaged, makes the tree's reader panic.
func FuzzTree(f *testing.F) {
	f.Add(axmltest.Tree(axmltest.Element{Name: "FrameLayout", Kids: []axmltest.Element{{Name: "ImageView", Attrs: []axmltest.Attr{{Res: 0x010100d0, Type: 0x01, Data: 0x7f0a0001}}}}}))
	f.Fuzz(func(t *testing.T, b []byte) {
		axml.Tree(b)
		axml.Activities(b)
	})
}

// TestVersion: a manifest's versionName and versionCode are read; a
// versionName that names a resource, or none, gives "".
func TestVersion(t *testing.T) {
	manifest := func(attrs ...axmltest.Attr) []byte {
		return axmltest.Tree(axmltest.Element{Name: "manifest", Attrs: append([]axmltest.Attr{{Name: "package", Type: axml.TypeString, Str: "org.example.alice"}}, attrs...)})
	}
	name, code, err := axml.Version(manifest(axmltest.Attr{Res: 0x0101021b, Type: axml.TypeIntDec, Data: 12}, axmltest.Attr{Res: 0x0101021c, Type: axml.TypeString, Str: "2.1"}))
	if err != nil || name != "2.1" || code != "12" {
		t.Errorf("both: %q %q %v", name, code, err)
	}
	name, code, err = axml.Version(manifest(axmltest.Attr{Res: 0x0101021c, Type: axml.TypeReference, Data: 0x7f0e0001}))
	if err != nil || name != "" || code != "" {
		t.Errorf("a resource: %q %q %v", name, code, err)
	}
	if _, _, err := axml.Version([]byte("<manifest/>")); err == nil {
		t.Error("text XML read")
	}
}

// TestRepeated: a small file whose every attribute names the same long
// string is read no further than so much text.
func TestRepeated(t *testing.T) {
	const units, attrs = 1 << 20, 1000
	le := binary.LittleEndian
	chunk := func(typ, head uint16, body []byte) []byte {
		b := le.AppendUint16(le.AppendUint16(nil, typ), head)
		return append(le.AppendUint32(b, uint32(8+len(body))), body...)
	}
	ints := func(xs ...uint32) (b []byte) {
		for _, x := range xs {
			b = le.AppendUint32(b, x)
		}
		return b
	}
	pool := ints(1, 0, 0, 32, 0, 0)
	pool = append(le.AppendUint16(le.AppendUint16(pool, 0x8000|units>>16), units&0xffff), bytes.Repeat([]byte{'a', 0}, units)...)
	el := append(ints(1, 0xffffffff, 0xffffffff, 0), ints(20|20<<16, attrs, 0)...)
	el = append(el, bytes.Repeat(ints(0xffffffff, 0, 0, 0x03<<24, 0), attrs)...)
	b := chunk(0x0003, 8, append(chunk(0x0001, 28, pool), chunk(0x0102, 16, el)...))
	root, err := axml.Tree(b)
	if err != nil || len(root.Name) != units || len(root.Attrs) != attrs {
		t.Fatalf("%v", err)
	}
	read := 0
	for _, a := range root.Attrs {
		read += len(a.Name) + len(a.Str)
	}
	if read > 20*units {
		t.Errorf("%d characters read", read)
	}
	if _, err := axml.Package(b); err != axml.ErrFormat {
		t.Errorf("package: %v", err)
	}
}
