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

// FuzzPackage: no input makes Package panic, or run long.
func FuzzPackage(f *testing.F) {
	f.Add(axmltest.Manifest("org.example.alice", true, false))
	f.Add(axmltest.Manifest("org.example.bob", false, true))
	f.Fuzz(func(t *testing.T, b []byte) {
		axml.Package(b)
	})
}
