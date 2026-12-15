package axml_test

import (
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
