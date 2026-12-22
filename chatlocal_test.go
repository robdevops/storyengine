//go:build local

package main

import (
	"math/rand/v2"
	"os"
	"testing"

	"github.com/robdevops/storyengine/story"
)

// TestUnityChatLocal opens the Unity build of STORYENGINE_LOCAL_PACKAGE,
// a zip or folder, as a chat game, and logs the counts of the shape
// found: chapters, their runners and waits, and the build's files. It
// prints no names or text from the game. It skips unless that is set:
//
//	STORYENGINE_LOCAL_PACKAGE=PKG go test -tags local -run TestUnityChatLocal -count=1 -v .
func TestUnityChatLocal(t *testing.T) {
	pkg := os.Getenv("STORYENGINE_LOCAL_PACKAGE")
	if pkg == "" {
		t.Skip("set STORYENGINE_LOCAL_PACKAGE")
	}
	data := unityZipData(pkg)
	if data != "" {
		data = pkg + "!" + data
	} else if data = unityDir(pkg); data == "" {
		t.Fatal("no Unity build in it")
	}
	c, err := openUnityChat(data)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	g := c.Game
	runners, waits := 0, 0
	for _, ch := range g.Chapters {
		runners += len(ch.Runners)
		waits += ch.Waits
		t.Logf("chapter: %d runners, %d waits", len(ch.Runners), ch.Waits)
	}
	t.Logf("assembly %d bytes, %d types; base %d fields, %d methods; wait takes %d strings; %d chapters, %d runners, %d waits; Unity %s",
		len(c.Code), len(c.Asm.Types), len(g.Base.Fields), len(g.Base.Methods), len(g.Wait.Sig.Params), len(g.Chapters), runners, waits, c.Build.Unity())
}

// TestUnityChatPlaysLocal reads STORYENGINE_LOCAL_PACKAGE's chat game
// as a story and plays it: it logs counts only, of chapters, choice
// points, notes, problems and of what runs reach.
//
//	STORYENGINE_LOCAL_PACKAGE=PKG go test -tags local -run TestUnityChatPlaysLocal -count=1 -v .
func TestUnityChatPlaysLocal(t *testing.T) {
	pkg := os.Getenv("STORYENGINE_LOCAL_PACKAGE")
	if pkg == "" {
		t.Skip("set STORYENGINE_LOCAL_PACKAGE")
	}
	data := unityZipData(pkg)
	if data != "" {
		data = pkg + "!" + data
	} else if data = unityDir(pkg); data == "" {
		t.Fatal("no Unity build in it")
	}
	c, err := openUnityChat(data)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	e, notes, err := chatEngine(c)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d chapters of %d classes, titled %v; %d sites; %d notes; %d problems", e.Chapters(), e.Classes(), e.Titled(), len(e.Sites()), len(notes), len(e.Check(true)))
	ends, errs, stuck := 0, 0, 0
	offered := map[string]bool{}
	counts := map[string]int{}
	kept := story.Vars{}
	for seed := range uint64(20) {
		r := e.Run(rand.New(rand.NewPCG(seed, 0)), 10000, kept)
		kept = r.Kept
		switch {
		case r.Err != nil:
			errs++
		case r.Stuck:
			stuck++
		case r.End != "":
			ends++
		}
		for _, o := range r.Offered {
			offered[o] = true
		}
		for k, n := range r.Counts {
			counts[k] += n
		}
	}
	t.Logf("20 runs: %d ended, %d errors, %d stuck; %d of %d sites offered; counts %v", ends, errs, stuck, len(offered), len(e.Sites()), counts)
	tu, err := e.Step(nil, story.EngineStart, story.Vars{})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("first turn: %d lines, %d waits, %d system, %d choices", len(tu.Lines), len(tu.Waits), len(tu.System), len(tu.Choices))
}
