package nodechat_test

import (
	"testing"

	"github.com/robdevops/storyengine/internal/nodechat"
	nct "github.com/robdevops/storyengine/internal/nodechat/nodechattest"
)

// TestCodeRead: how the game makes its code is read with the story, and
// one that can't make any is none.
func TestCodeRead(t *testing.T) {
	read := func(change func(facts, letters, code nct.Fields)) *nodechat.Code {
		t.Helper()
		s := nct.WithCode()
		l := s.Shared[len(s.Shared)-3:]
		change(l[0].Fields, l[1].Fields, l[2].Fields)
		b, lay := open(t, s.FS())
		g, err := nodechat.Read(b, lay)
		if err != nil {
			t.Fatal(err)
		}
		return g.Code
	}
	c := read(func(_, _, _ nct.Fields) {})
	if c == nil || c.Size != 3 || len(c.Facts) != 9 || c.Format != "zz-{0}" || len(c.Letters) != 2 || c.Letters["110"] != "K" {
		t.Fatalf("%+v", c)
	}
	for name, change := range map[string]func(facts, letters, code nct.Fields){
		"no size":      func(_, l, _ nct.Fields) { l["possibilitiesToCover"] = 0 },
		"a part left":  func(_, l, _ nct.Fields) { l["possibilitiesToCover"] = 4 },
		"no facts":     func(f, _, _ nct.Fields) { f["toRemember"] = nil },
		"no letters":   func(_, _, c nct.Fields) { c["serialStringMngr"] = nct.Ref{} },
		"no place":     func(_, _, c nct.Fields) { c["serializationFormat"] = "zz" },
		"another kind": func(_, _, c nct.Fields) { c["mainRemembers"] = nct.Ref{Shared: 1} },
	} {
		if c := read(change); c != nil {
			t.Errorf("%s: %+v", name, c)
		}
	}
}
