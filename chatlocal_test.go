//go:build local

package main

import (
	"os"
	"testing"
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
