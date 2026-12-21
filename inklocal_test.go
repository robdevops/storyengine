//go:build local

package main

import (
	"os"
	"testing"
)

// TestInkLocalDifferential is the local-only differential of plan2 §8.4
// item 2, never run in CI (build tag local): it replays the choice
// indices of STORYENGINE_LOCAL_CHOICES through Engine.Step on each
// compiled-ink variant of STORYENGINE_LOCAL_PACKAGE and writes the
// hashes of every run (inkdiff_test.go) to STORYENGINE_LOCAL_OUT, which
// must lie outside the repo. STORYENGINE_LOCAL_TRACK, if set, names the
// place global to follow for the journey when the package's own
// configuration follows none; STORYENGINE_LOCAL_ITEMS, if set, adds each
// item's hash to the records, to find where runs part. It reads nothing about the package from
// the repo and writes no story text. It skips unless the three are set:
//
//	STORYENGINE_LOCAL_PACKAGE=PKG STORYENGINE_LOCAL_CHOICES=CHOICES.json \
//	STORYENGINE_LOCAL_OUT=OUT.jsonl go test -tags local -run TestInkLocalDifferential -count=1 .
func TestInkLocalDifferential(t *testing.T) {
	pkg, choices, out := os.Getenv("STORYENGINE_LOCAL_PACKAGE"), os.Getenv("STORYENGINE_LOCAL_CHOICES"), os.Getenv("STORYENGINE_LOCAL_OUT")
	if pkg == "" || choices == "" || out == "" {
		t.Skip("set STORYENGINE_LOCAL_PACKAGE, STORYENGINE_LOCAL_CHOICES and STORYENGINE_LOCAL_OUT")
	}
	abs, err := inkDiffOutside(".", out)
	if err != nil {
		t.Fatal(err)
	}
	setAPKDir(t.TempDir())
	defer setAPKDir("")
	runs, err := inkDiffPackage(pkg, choices, abs, os.Getenv("STORYENGINE_LOCAL_TRACK"), os.Getenv("STORYENGINE_LOCAL_ITEMS") != "")
	if err != nil {
		t.Fatal(err)
	}
	for lang, rs := range runs {
		ends := map[string]int{}
		for _, r := range rs {
			ends[r.End]++
		}
		t.Logf("%s: %d runs, ends %v", lang, len(rs), ends)
	}
}
