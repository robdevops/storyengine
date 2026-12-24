package ink

import (
	"slices"
	"strings"
	"testing"
)

// forks is a knot called name of one menu, a choice leading to each of
// ends, the raw tokens after its line.
func forks(name string, ends ...string) string {
	var menu, named []string
	for i, end := range ends {
		c := "c-" + string(rune('0'+i))
		menu = append(menu, `{"*":".^.`+c+`","flg":0}`) // a choice of no text
		named = append(named, `"`+c+`":["^Bob = Digging.","\n"`+end+`,{"#f":5}]`)
	}
	return `"` + name + `":["^Alice = Garden?","\n",[` + strings.Join(menu, ",") + `,{` + strings.Join(named, ",") + `}],null]`
}

// TestMend: a choice that leads nowhere is given the link its counterpart
// has in the other languages, and only then.
func TestMend(t *testing.T) {
	const (
		shed = `"shed":["^Alice digs.","\n","end",null]`
		pond = `"pond":["^Alice swims.","\n","end",null]`
		to   = `,{"->":"shed"}`
		swim = `,{"->":"pond"}`
	)
	whole := []string{forks("gate", to, swim), shed, pond}
	broken := []string{forks("gate", to, ""), shed, pond}
	for _, c := range []struct {
		name         string
		ours         []string
		others       [][]string
		mended, left int
	}{
		{"whole", whole, [][]string{whole}, 0, 0},
		{"one language agrees", broken, [][]string{whole}, 1, 0},
		{"two agree, one broken too", broken, [][]string{whole, broken, whole}, 1, 0},
		{"both choices", []string{forks("gate", "", ""), shed, pond}, [][]string{whole}, 2, 0},
		{"no other language", broken, nil, 0, 1},
		{"broken in all", broken, [][]string{broken}, 0, 1},
		{"links that differ", broken, [][]string{whole, {forks("gate", to, to), shed, pond}, whole}, 0, 1},
		{"target absent", []string{forks("gate", to, ""), shed}, [][]string{whole}, 0, 1},
		{"another number of choices", broken, [][]string{{forks("gate", to, swim, to), shed, pond}}, 0, 1},
		{"unlike siblings", broken, [][]string{{forks("gate", swim, swim), shed, pond}}, 0, 1},
		{"no such knot there", broken, [][]string{{`"gate":["end",null]`, shed, pond}}, 0, 1},
		{"conditional there", broken, [][]string{{forks("gate", to, `,"ev",1,"/ev",{"->":"pond","c":true}`), shed, pond}}, 0, 1},
		{"a place without a name", broken, [][]string{{forks("gate", to, `,{"->":"pond.0"}`), shed, pond}}, 0, 1},
		{"an ending here", []string{forks("gate", to, `,"end"`), shed, pond}, [][]string{whole}, 0, 0},
	} {
		p := tale(t, "", c.ours...)
		was := p.Digest()
		var others []*Program
		for _, o := range c.others {
			others = append(others, tale(t, "", o...))
		}
		mended, left := p.Mend(slices.Values(others))
		if mended != c.mended || left != c.left {
			t.Errorf("%s: %d mended, %d left, want %d, %d", c.name, mended, left, c.mended, c.left)
		}
		if (p.Digest() != was) != (mended > 0) {
			t.Errorf("%s: digest changed %t", c.name, p.Digest() != was)
		}
	}

	// Mended, it is numbered as the whole one is, and has no dead end.
	p, q := tale(t, "", broken...), tale(t, "", whole...)
	p.Mend(slices.Values([]*Program{q}))
	if p.count != q.count {
		t.Errorf("%d objects, want %d", p.count, q.count)
	}
	if n, left := p.Mend(nil); n != 0 || left != 0 {
		t.Errorf("mended again: %d, %d left", n, left)
	}
	d, err := p.At("gate.2.c-1.2")
	if err != nil || d.Kind != KDivert || d.Target != "pond" {
		t.Errorf("the link: %v, %v", d, err)
	}
	st, err := New(p)
	if err != nil {
		t.Fatal(err)
	}
	var out string
	for step := range 2 {
		for st.CanContinue() {
			s, err := st.Continue()
			if err != nil {
				t.Fatal(err)
			}
			out += s
		}
		if step == 0 {
			if err := st.Choose(1); err != nil {
				t.Fatal(err)
			}
		}
	}
	if !strings.HasSuffix(out, "Alice swims.\n") {
		t.Errorf("played %q", out)
	}
}
