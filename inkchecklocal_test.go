//go:build local

package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/robdevops/storyengine/internal/ink"
)

// TestInkCheckLocal is the plain-ink conformance check (inkcheck_test.go)
// on a story given at run time, never run in CI (build tag local). It
// plays each compiled ink story with internal/ink alone and writes one
// record a run to STORYENGINE_INKCHECK_OUT, which must lie outside the
// repo. The story is either
//
//   - STORYENGINE_INKCHECK_SOURCE: one compiled ink JSON, a file or a file
//     followed by "!entry" per zip level (PKG.zip!base.apk!assets/x.json),
//     read in memory; its records' part is STORYENGINE_INKCHECK_LABEL,
//     else the source; or
//   - STORYENGINE_INKCHECK_PACKAGE: every ink part of every compiled-ink
//     variant of a package, as the package code finds them; each part's
//     records are labelled LANG:ENTRY, its entry in its archive.
//
// STORYENGINE_INKCHECK_SEEDS is FIRST-LAST (default 1-300),
// STORYENGINE_INKCHECK_MAX the step bound (default 100000), and
// STORYENGINE_INKCHECK_ITEMS, if set, adds the step-wise hashes. It
// reads nothing about the story from the repo and writes no story text:
//
//	STORYENGINE_INKCHECK_PACKAGE=PKG STORYENGINE_INKCHECK_OUT=OUT.jsonl \
//	go test -tags local -run TestInkCheckLocal -count=1 .
func TestInkCheckLocal(t *testing.T) {
	src, pkg, out := os.Getenv("STORYENGINE_INKCHECK_SOURCE"), os.Getenv("STORYENGINE_INKCHECK_PACKAGE"), os.Getenv("STORYENGINE_INKCHECK_OUT")
	if (src == "") == (pkg == "") || out == "" {
		t.Skip("set STORYENGINE_INKCHECK_OUT and one of STORYENGINE_INKCHECK_SOURCE or STORYENGINE_INKCHECK_PACKAGE")
	}
	abs, err := inkDiffOutside(".", out)
	if err != nil {
		t.Fatal(err)
	}
	seeds := os.Getenv("STORYENGINE_INKCHECK_SEEDS")
	if seeds == "" {
		seeds = "1-300"
	}
	first, last, err := inkCheckSeeds(seeds)
	if err != nil {
		t.Fatal(err)
	}
	max := 100000
	if m := os.Getenv("STORYENGINE_INKCHECK_MAX"); m != "" {
		if max, err = strconv.Atoi(m); err != nil || max < 0 {
			t.Fatalf("STORYENGINE_INKCHECK_MAX %q", m)
		}
	}
	items := os.Getenv("STORYENGINE_INKCHECK_ITEMS") != ""

	type part struct {
		label string
		data  []byte
	}
	var parts []part
	if src != "" {
		data, err := inkCheckSource(src)
		if err != nil {
			t.Fatal(err)
		}
		label := os.Getenv("STORYENGINE_INKCHECK_LABEL")
		if label == "" {
			label = src
		}
		parts = append(parts, part{label, data})
	} else {
		setAPKDir(t.TempDir())
		defer setAPKDir("")
		vs, err := inkDiffVariants(pkg)
		if err != nil {
			t.Fatal(err)
		}
		for _, lang := range slices.Sorted(maps.Keys(vs)) {
			v := vs[lang]
			files, err := sharedFiles(v.archive)
			if err != nil {
				t.Fatal(err)
			}
			for _, file := range v.ink {
				entry := inkEntry(v, file)
				data, err := files.read(entry, maxEntry)
				if err != nil {
					files.release()
					t.Fatal(err)
				}
				parts = append(parts, part{lang + ":" + entry, data})
			}
			files.release()
		}
	}

	f, err := os.Create(abs)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for _, pt := range parts {
		start := time.Now()
		p, err := ink.Load(pt.data)
		if err != nil {
			t.Fatalf("%s: %v", pt.label, err)
		}
		loaded := time.Since(start)
		if err := inkCheckWrite(f, p, pt.label, first, last, max, items); err != nil {
			t.Fatal(err)
		}
		t.Logf("%s: %d runs, load %v, play %v", pt.label, last-first+1, loaded.Round(time.Millisecond), (time.Since(start) - loaded).Round(time.Millisecond))
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	fmt.Fprintf(os.Stderr, "inkcheck-go: %d parts written to %s\n", len(parts), filepath.Base(abs))
}
