package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Every text of the site, the editor and the library is there in every
// language, and so is every guide, with the same code blocks.
func TestSiteWords(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	if out, err := exec.Command(node, "scripts/words.js").CombinedOutput(); err != nil {
		t.Errorf("node scripts/words.js: %v\n%s", err, out)
	}
	langs, _ := filepath.Glob("site/words/*.json")
	guides, _ := filepath.Glob("docs/campfire/*.md")
	if len(langs) != 7 || len(guides) == 0 {
		t.Fatalf("%d languages, %d guides", len(langs), len(guides))
	}
	for _, l := range langs {
		dir := "docs/campfire/" + strings.TrimSuffix(filepath.Base(l), ".json") + "/"
		for _, g := range guides {
			en, err := os.ReadFile(g)
			if err != nil {
				t.Fatal(err)
			}
			b, err := os.ReadFile(dir + filepath.Base(g))
			if err != nil {
				t.Error(err)
				continue
			}
			if a, z := len(docFence.FindAll(en, -1)), len(docFence.FindAll(b, -1)); a != z {
				t.Errorf("%s%s has %d code blocks, the English %d", dir, filepath.Base(g), z, a)
			}
		}
	}
}
