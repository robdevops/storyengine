package ink

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
)

// tale is an invented program whose knots are knots, each `"name":[…]`,
// and whose globals are decl's.
func tale(t *testing.T, decl string, knots ...string) *Program {
	t.Helper()
	if decl != "" {
		knots = append(knots, `"global decl":["ev",`+decl+`,"/ev","end",null]`)
	}
	return prog(t, `{"inkVersion":21,"root":[{"->":"gate"},"done",{`+strings.Join(knots, ",")+`}]}`)
}

// TestExchange: which of a program's knots can be another's, by what they
// refer to and what refers to them.
func TestExchange(t *testing.T) {
	const (
		gate   = `"gate":["^Alice waves.","\n",{"->":"shed"},null]`
		shed   = `"shed":["^Bob digs.","\n","end",null]`
		coins  = `1,{"VAR=":"coins"}`
		pay    = `"gate":["ev",{"VAR?":"coins"},1,"-","/ev",{"VAR=":"coins","re":true},{"->":"shed"},null]`
		into   = `"gate":[{"->":"shed.0.pond"},null]`
		pond   = `"shed":[["^Bob digs.",["^A pond.","\n","end",{"#n":"pond"}],null],null]`
		reads  = `"gate":["ev",{"CNT?":"shed"},"/ev",{"->":"shed","c":true},"end",null]`
		count  = `"shed":["^Bob digs.","end",{"#f":1}]`
		stitch = `"shed":["^Bob digs.",{"->":".^.pond"},{"pond":["^A pond.","\n","end",null]}]`
		over   = `"gate":[{"->":"shed.pond"},null]`
		up     = `"gate":[{"->":".^.^.shed"},null]`
	)
	for _, c := range []struct {
		name        string
		decl, other string
		ours, from  []string
		ask         string
		want        string
	}{
		{"plain", "", "", []string{gate, shed}, []string{gate, shed}, "gate shed", "gate shed"},
		{"not in one", "", "", []string{gate, shed}, []string{gate, shed, `"bench":["end",null]`}, "bench lake", ""},
		{"leads nowhere here", "", "", []string{gate, shed}, []string{`"gate":[{"->":"bench"},null]`, shed, `"bench":["end",null]`}, "gate", ""},
		{"leads nowhere there either", "", "", []string{gate, shed}, []string{`"gate":[{"->":"bench"},null]`, shed}, "gate", ""},
		{"lost in itself", "", "", []string{gate, shed}, []string{gate, `"shed":[{"->":".^.pond"},null]`}, "shed", ""},
		{"lost in itself from the root", "", "", []string{gate, shed}, []string{gate, `"shed":["ev",{"^->":"shed.0.$r1"},"/ev",null]`}, "shed", ""},
		{"above the root", "", "", []string{gate, shed}, []string{gate, `"shed":[{"->":".^.^.^.gate"},null]`}, "shed", ""},
		{"relative", "", "", []string{gate, shed}, []string{up, shed}, "gate", "gate"},
		{"into it, not there", "", "", []string{into, pond}, []string{gate, shed}, "shed", ""},
		{"into it, not there, both", "", "", []string{into, pond}, []string{gate, shed}, "gate shed", "gate shed"},
		{"into it, there", "", "", []string{into, pond}, []string{into, pond}, "shed", "shed"},
		{"into another, not there", "", "", []string{gate, shed}, []string{into, pond}, "gate", ""},
		{"into another, taken too", "", "", []string{gate, shed}, []string{into, pond}, "gate shed", "gate shed"},
		{"stitches", "", "", []string{over, stitch}, []string{over, stitch}, "gate shed", "gate shed"},
		{"a stitch lost", "", "", []string{over, stitch}, []string{over, shed}, "shed", ""},
		{"a place with no name", "", "", []string{`"gate":[{"->":"shed.1"},null]`, shed}, []string{gate, shed}, "shed", ""},
		{"read, not counted", "", "", []string{reads, count}, []string{gate, shed}, "shed", ""},
		{"read, counted", "", "", []string{reads, count}, []string{gate, count}, "shed", "shed"},
		{"reads one not counted", "", "", []string{gate, shed}, []string{reads, count}, "gate", ""},
		{"a global's target", `{"^->":"shed.pond"},{"VAR=":"way"}`, `{"^->":"shed.pond"},{"VAR=":"way"}`, []string{gate, stitch}, []string{gate, `"shed":["end",{"pool":["end",null],"pond":["end",null]}]`}, "shed", "shed"},
		{"a global's target lost", `{"^->":"shed.pond"},{"VAR=":"way"}`, `0,{"VAR=":"way"}`, []string{gate, stitch}, []string{gate, shed}, "shed", ""},
		{"a global", coins, coins, []string{pay, shed}, []string{pay, shed}, "gate", "gate"},
		{"no such global", "", coins, []string{gate, shed}, []string{pay, shed}, "gate", ""},
		{"a global of another kind", `"str","^one","/str",{"VAR=":"coins"}`, coins, []string{gate, shed}, []string{pay, shed}, "gate", ""},
		{"a global no longer set", coins, coins, []string{pay, shed}, []string{gate, shed}, "gate", ""},
		{"an odd path", "", "", []string{`"gate":[{"->":"shed.^.shed"},null]`, shed}, []string{gate, shed}, "shed", ""},
		{"not playable", "", "", []string{gate, shed}, []string{gate, `"shed":["ev","turn","/ev","end",null]`}, "shed", ""},
	} {
		got := tale(t, c.decl, c.ours...).Exchange(tale(t, c.other, c.from...), strings.Fields(c.ask))
		if s := strings.Join(slices.Sorted(maps.Keys(got)), " "); s != c.want {
			t.Errorf("%s: %q, want %q", c.name, s, c.want)
		}
	}
	a, b := tale(t, "", gate, shed), tale(t, "", gate, shed)
	if b.Version = 20; len(a.Exchange(b, []string{"gate"})) != 0 {
		t.Error("taken from another version")
	}
}

// TestExchangeChain: a knot refused refuses, in one pass, all that can be
// taken only with it, however long the chain.
func TestExchangeChain(t *testing.T) {
	const n = 20000
	var ours, from, names []string
	for i := range n {
		name := fmt.Sprintf("k%d", i)
		names = append(names, name)
		ours = append(ours, fmt.Sprintf(`"k%d":["end",null]`, i))
		next := fmt.Sprintf("k%d.pond", i+1)
		from = append(from, `"`+name+`":[{"->":"`+next+`"},{"pond":["end",null]}]`)
	}
	last := fmt.Sprintf(`"k%d":["end",{"pond":["end",null]}]`, n)
	p, q := tale(t, "", append(ours, `"gate":["end",null]`, last)...), tale(t, "", append(from, `"gate":["end",null]`, last)...)
	if got := p.Exchange(q, names); len(got) != n {
		t.Errorf("%d taken, want %d", len(got), n)
	}
	p = tale(t, "", append(ours, `"gate":["end",null]`, fmt.Sprintf(`"k%d":["end",null]`, n))...)
	if got := p.Exchange(q, names); len(got) != 0 {
		t.Errorf("%d taken, want none", len(got))
	}
}
