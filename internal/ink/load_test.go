package ink

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"unsafe"
)

func loadFile(t *testing.T, name string) *Program {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	p, err := Load(data)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return p
}

func at(t *testing.T, p *Program, path string) *Object {
	t.Helper()
	o, err := p.At(path)
	if err != nil {
		t.Fatalf("at %q: %v", path, err)
	}
	return o
}

// Every token kind loads into the object the reference runtime makes of
// it, in order.
func TestTokens(t *testing.T) {
	p := loadFile(t, "tokens.json")
	if p.Version != 21 {
		t.Fatalf("version %d", p.Version)
	}
	c := p.Root.Content
	type want struct {
		kind ObjKind
		text string
	}
	var wants []want
	add := func(k ObjKind, texts ...string) {
		for _, s := range texts {
			wants = append(wants, want{k, s})
		}
	}
	add(KText, "Alice = Hello Bob")
	add(KNewline, "\n")
	add(KGlue, "", "", "")
	add(KCmd, "ev", "out", "/ev", "du", "pop", "~ret", "->->", "str", "/str", "nop", "choiceCnt", "turns", "turn", "readc",
		"rnd", "srnd", "visit", "seq", "thread", "done", "end", "listInt", "range", "lrnd", "#", "/#", "void")
	add(KNative, "+", "-", "*", "/", "%", "_", "==", ">", "<", ">=", "<=", "!=", "!", "&&", "||", "MAX", "MIN", "?", "!?", "^",
		"LIST_INVERT", "LIST_ALL", "LIST_MIN", "LIST_MAX", "LIST_COUNT", "LIST_VALUE", "POW", "FLOOR", "CEILING", "INT", "FLOAT")
	n := len(wants)
	if len(c) < n {
		t.Fatalf("%d objects", len(c))
	}
	for i, w := range wants {
		if c[i].Kind != w.kind || c[i].Text != w.text {
			t.Errorf("%d: %v, want %v %q", i, c[i], w.kind, w.text)
		}
	}
	if g := []GlueKind{c[2].Glue, c[3].Glue, c[4].Glue}; !reflect.DeepEqual(g, []GlueKind{GlueBi, GlueLeft, GlueRight}) {
		t.Errorf("glue %v", g)
	}
	rest := c[n:]
	check := func(i int, want Object) {
		t.Helper()
		g := *rest[i]
		g.Parent, g.Index, g.num, g.Body = nil, 0, 0, nil
		if !reflect.DeepEqual(g, want) {
			t.Errorf("%d: got %+v, want %+v", n+i, g, want)
		}
	}
	check(0, Object{Kind: KInt, Int: 7})
	check(1, Object{Kind: KInt, Int: -3})
	check(2, Object{Kind: KFloat, Float: 1.5})
	check(3, Object{Kind: KBool, Int: 1})
	check(4, Object{Kind: KBool, Int: 0})
	check(5, Object{Kind: KDivertTarget, Target: "tail"})
	check(6, Object{Kind: KVarPointer, Text: "mood", Int: 0})
	check(7, Object{Kind: KVarPointer, Text: "mood", Int: -1})
	check(8, Object{Kind: KDivert, Target: "tail"})
	check(9, Object{Kind: KDivert, Text: "$r", Var: true})
	check(10, Object{Kind: KDivert, Target: ".^", Cond: true})
	check(11, Object{Kind: KDivert, Target: "tail", Call: CallFunction})
	check(12, Object{Kind: KDivert, Target: "tail", Call: CallTunnel})
	check(13, Object{Kind: KDivert, Target: "beep", Call: CallExternal, ExArgs: 2})
	check(14, Object{Kind: KChoice, Target: ".^.c", Flags: 18})
	check(15, Object{Kind: KChoice, Target: ".^.c", Flags: ChoiceOnceOnly})
	check(16, Object{Kind: KVarRef, Text: "mood"})
	check(17, Object{Kind: KCountRef, Target: "tail"})
	check(18, Object{Kind: KAssign, Text: "mood", Global: true, NewDecl: true})
	check(19, Object{Kind: KAssign, Text: "mood", Global: true})
	check(20, Object{Kind: KAssign, Text: "x", NewDecl: true})
	check(21, Object{Kind: KAssign, Text: "x"})
	check(22, Object{Kind: KTag, Text: "an invented tag"})
	check(23, Object{Kind: KList})
	if in := rest[24]; in.Kind != KContainer || len(in.Content) != 1 || in.Content[0].Text != "Bob = Inner" || in.Name != "" {
		t.Errorf("inner container %v", in)
	}
	if e := rest[25]; e.Kind != KText || e.Text != "" {
		t.Errorf("empty text %v", e)
	}
	if len(rest) != 26 {
		t.Errorf("%d trailing objects", len(rest))
	}
	for i, o := range c {
		if o.Parent != p.Root || o.Index != i {
			t.Errorf("%d: parent %v, index %d", i, o.Parent, o.Index)
		}
	}
}

// Tokens the runtime has no reading for are refused, with where they are.
func TestBadTokens(t *testing.T) {
	for _, tc := range []struct{ root, want string }{
		{`["hello",null]`, `unknown token "hello" at root/0`},
		{`["",null]`, "empty string token"},
		{`[{"what":1},null]`, "unknown object token at root/0"},
		{`[null,null]`, "null content"},
		{`[]`, "is empty"},
		{`["done",{"knot":"^text"}]`, `named-only child "knot"`},
		{`["done",7]`, "neither null nor an object"},
		{`[4294967296,null]`, "out of range"},
		{`[{"*":".^.c","flg":"x"},null]`, "flg"},
		{`[["done",{"#n":3}],null]`, "#n"},
	} {
		_, err := Load([]byte(`{"inkVersion":21,"root":` + tc.root + `}`))
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v, want %q", tc.root, err, tc.want)
		}
	}
}

// The version must be an integer from 16 to 21, and there must be a root
// array; a byte order mark is skipped.
func TestHeader(t *testing.T) {
	root := `"root":["done",null]`
	for _, tc := range []struct{ doc, want string }{
		{`{"inkVersion":15,` + root + `}`, "inkVersion 15 is not supported"},
		{`{"inkVersion":22,` + root + `}`, "inkVersion 22 is not supported"},
		{`{"inkVersion":"21",` + root + `}`, "not an integer"},
		{`{"inkVersion":20.5,` + root + `}`, "not an integer"},
		{`{` + root + `}`, "no inkVersion"},
		{`{"inkVersion":21}`, "no root array"},
		{`{"inkVersion":21,"root":{}}`, "no root array"},
		{`[1]`, "not a JSON object"},
		{`{"inkVersion":21,` + root + `} x`, "after the JSON value"},
		{`{"inkVersion":21,` + root, "unexpected end"},
		{`{"inkVersion":21,"listDefs":[],` + root + `}`, "listDefs"},
	} {
		_, err := Load([]byte(tc.doc))
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v, want %q", tc.doc, err, tc.want)
		}
	}
	for v := MinVersion; v <= MaxVersion; v++ {
		doc := []byte(`{"inkVersion":` + string(rune('0'+v/10)) + string(rune('0'+v%10)) + `,` + root + `}`)
		if p, err := Load(doc); err != nil || p.Version != v {
			t.Errorf("version %d: %v", v, err)
		}
	}

	data, err := os.ReadFile(filepath.Join("testdata", "prologue.json"))
	if err != nil {
		t.Fatal(err)
	}
	plain, err := Load(data)
	if err != nil {
		t.Fatal(err)
	}
	withBOM, err := Load(append([]byte("\xef\xbb\xbf"), data...))
	if err != nil {
		t.Fatalf("with a BOM: %v", err)
	}
	if withBOM.Version != 16 || len(withBOM.Root.Content) != len(plain.Root.Content) {
		t.Errorf("with a BOM: version %d, %d objects", withBOM.Version, len(withBOM.Root.Content))
	}
	// The digest is of the bytes as given, so the BOM changes it.
	if plain.Digest() == withBOM.Digest() || len(plain.Digest()) != 64 {
		t.Errorf("digests %s, %s", plain.Digest(), withBOM.Digest())
	}
	again, _ := Load(data)
	if again.Digest() != plain.Digest() {
		t.Error("digest is not stable")
	}
	// A BOM only counts at the very start.
	if _, err := Load(append([]byte(" \xef\xbb\xbf"), data...)); err == nil {
		t.Error("a BOM after a space loaded")
	}
}

// The last element of a container is its meta: count flags, its name and
// its named-only children, which are also reachable by name, as are the
// content children that carry "#n".
func TestMeta(t *testing.T) {
	p := loadFile(t, "nested.json")
	if p.Root.Flags != 3 || p.Root.Name != "" {
		t.Errorf("root flags %d, name %q", p.Root.Flags, p.Root.Name)
	}
	var names []string
	for _, k := range p.Root.NamedOnly {
		names = append(names, k.Name)
	}
	if !reflect.DeepEqual(names, []string{"garden", "porch", GlobalDeclName}) {
		t.Errorf("named-only %v", names)
	}
	var knots []string
	for _, k := range p.Knots() {
		knots = append(knots, k.Name)
		if k.Parent != p.Root || k.Index != -1 {
			t.Errorf("knot %s: parent %v, index %d", k.Name, k.Parent, k.Index)
		}
	}
	if !reflect.DeepEqual(knots, []string{"garden", "porch"}) {
		t.Errorf("knots %v", knots)
	}
	if p.Knot("garden") == nil || p.Knot(GlobalDeclName) != nil || p.Knot("nowhere") != nil {
		t.Error("Knot lookup")
	}
	garden := p.Knot("garden")
	if garden.Flags != 3 {
		t.Errorf("garden flags %d", garden.Flags)
	}
	blk := garden.Content[2]
	if blk.Name != "blk" || garden.Named["blk"] != blk || blk.Index != 2 {
		t.Errorf("a content child with #n: %v", blk)
	}
	if blk.Knot() != garden || garden.Knot() != garden || p.Root.Content[0].Knot() != nil {
		t.Error("Knot()")
	}
	w := blk.Content[6]
	if len(w.NamedOnly) != 2 || w.Named["b"] == nil || w.Named["s"] == nil || w.Named["b"].Name != "b" {
		t.Errorf("branch wrapper %v", w.NamedOnly)
	}
	c := at(t, p, "porch.0.c")
	if c.Flags != 7 || c.Name != "c" {
		t.Errorf("c: flags %d, name %q", c.Flags, c.Name)
	}
	if r1 := at(t, p, "porch.0.$r1"); r1.Kind != KContainer || r1.Index != 5 || len(r1.Content) != 0 {
		t.Errorf("$r1 %v", r1)
	}
	// A named-only child's key is its name, whatever its own #n says.
	q, err := Load([]byte(`{"inkVersion":21,"root":["done",{"k":["done",{"#n":"other"}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if q.Root.Named["k"] == nil || q.Root.Named["k"].Name != "k" || q.Root.Named["other"] != nil {
		t.Errorf("named-only key %v", q.Root.Named)
	}
}

// Path strings join names, or indices for unnamed objects, from the root
// down.
func TestPathStrings(t *testing.T) {
	p := loadFile(t, "nested.json")
	garden := p.Knot("garden")
	blk := garden.Content[2]
	b := blk.Content[6].Named["b"]
	for _, tc := range []struct {
		o    *Object
		want string
	}{
		{p.Root, ""},
		{p.Root.Content[0], "0"},
		{p.Root.Content[1], "1"},
		{garden, "garden"},
		{garden.Content[0], "garden.0"},
		{blk, "garden.blk"},
		{blk.Content[2], "garden.blk.2"},
		{blk.Content[6], "garden.blk.6"},
		{b, "garden.blk.6.b"},
		{b.Content[2], "garden.blk.6.b.2"},
		{blk.Content[6].Named["s"], "garden.blk.6.s"},
		{blk.Content[8], "garden.blk.8"},
		{p.Knot("porch").Content[0].Named["c"], "porch.0.c"},
		{p.Knot("porch").Content[0].Content[5], "porch.0.$r1"},
		{p.Root.Named[GlobalDeclName], GlobalDeclName},
	} {
		if got := tc.o.Path(); got != tc.want {
			t.Errorf("%v: path %q, want %q", tc.o.Kind, got, tc.want)
		}
		if tc.o != p.Root {
			if back, err := p.At(tc.want); err != nil || back != tc.o {
				t.Errorf("At(%q) = %v, %v", tc.want, back, err)
			}
		}
	}
}

// Relative paths: from a non-container they start at its parent with the
// leading "^" dropped; from a container, at the container.
func TestResolvePath(t *testing.T) {
	p := loadFile(t, "nested.json")
	blk := p.Knot("garden").Content[2]
	wrap := blk.Content[6]
	b := wrap.Named["b"]
	nop := blk.Content[8]
	rejoin, toS := b.Content[2], b.Content[3]
	if rejoin.Target != ".^.^.^.8" || toS.Target != ".^.^.s" {
		t.Fatalf("fixture: %v, %v", rejoin, toS)
	}
	for _, tc := range []struct {
		from *Object
		path string
		want *Object
	}{
		{rejoin, rejoin.Target, nop},
		{toS, toS.Target, wrap.Named["s"]},
		{rejoin, ".^", b},
		{rejoin, ".^.0", b.Content[0]},
		{rejoin, ".^.^", wrap},
		// From a container, the same strings start one level lower.
		{b, ".^.s", wrap.Named["s"]},
		{b, ".^.^.8", nop},
		{b, ".^.^.^.8", p.Knot("garden").Content[8]},
		{b, ".^.^.^.^.^", nil},
		{b, ".2", rejoin},
		{b, ".", b},
		{b, "", p.Root},
		{rejoin, "garden.blk.8", nop},
		{rejoin, "porch", p.Knot("porch")},
		// The choice point's own path, and the parts of the $r trick.
		{at(t, p, "porch.0.8"), ".^.c", at(t, p, "porch.0.c")},
		{at(t, p, "porch.0.4"), ".^.s", at(t, p, "porch.0.s")},
		{at(t, p, "porch.0.c.4"), ".^.^.s", at(t, p, "porch.0.s")},
	} {
		got, err := ResolvePath(tc.from, tc.path)
		if tc.want == nil {
			if err == nil {
				t.Errorf("%q from %q: %v, want an error", tc.path, tc.from.Path(), got)
			}
			continue
		}
		if err != nil || got != tc.want {
			t.Errorf("%q from %q: %v, %v; want %v", tc.path, tc.from.Path(), got, err, tc.want)
		}
	}
	for _, tc := range []struct {
		from *Object
		path string
		want string
	}{
		{rejoin, ".^.9", "no content at index 9"},
		{rejoin, ".^.nowhere", `content "nowhere" not found`},
		{rejoin, ".0", "does not start with ^"},
		{rejoin, ".^.0.1", "not a container"},
		{p.Root, ".^", "above the root"},
		{rejoin, "a..b", "empty component"},
		{rejoin, ".^.-1", "negative index"},
		{nil, "x", "no object"},
	} {
		_, err := ResolvePath(tc.from, tc.path)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%q: %v, want %q", tc.path, err, tc.want)
		}
	}
}

func TestParsePath(t *testing.T) {
	for _, s := range []string{"", ".^", ".^.^.s", ".^.^.^.6", "knot.3.c.$r2", "knot", ".2"} {
		p, err := ParsePath(s)
		if err != nil || p.String() != s {
			t.Errorf("%q: %v, %v", s, p, err)
		}
	}
	p, _ := ParsePath(".^.^.^.6")
	if !p.Relative || len(p.Components) != 4 || !p.Components[0].IsParent() || !p.Components[3].IsIndex() || p.Components[3].Index != 6 {
		t.Errorf("components %+v", p)
	}
	q, _ := ParsePath("a.b")
	if q.Relative || q.Components[1].Name != "b" || q.Components[1].IsIndex() || q.Components[1].IsParent() {
		t.Errorf("names %+v", q)
	}
}

func TestGlobalDecl(t *testing.T) {
	p := loadFile(t, "nested.json")
	want := []Decl{
		{Name: "roses", Kind: KInt, Int: 3},
		{Name: "mood", Kind: KInt, Int: 0},
		{Name: "met", Kind: KBool, Int: 0},
		{Name: "name", Kind: KText, Str: "Bob"},
		{Name: "note", Kind: KText, Str: ""},
		{Name: "next", Kind: KDivertTarget, Str: "garden"},
	}
	if got := p.GlobalDecl(); !reflect.DeepEqual(got, want) {
		t.Errorf("decls\n got %+v\nwant %+v", got, want)
	}
	if !p.IsGlobal("roses") || p.IsGlobal("p") {
		t.Error("IsGlobal")
	}
	if d := loadFile(t, "choice.json").GlobalDecl(); len(d) != 0 {
		t.Errorf("no decls: %v", d)
	}
	for _, tc := range []struct{ decl, want string }{
		{`[1,{"VAR=":"a"},"/ev","end",null]`, "does not start with ev"},
		{`["ev",1,"/ev","end",null]`, "not followed by VAR="},
		{`["ev","str","^x",{"VAR=":"a"},"/ev",null]`, "no /str"},
		{`["ev",{"VAR?":"b"},{"VAR=":"a"},"/ev",null]`, "unexpected variable reference"},
		{`["ev",1,{"VAR=":"a"},"/ev","^stray",null]`, "after /ev"},
	} {
		_, err := Load([]byte(`{"inkVersion":21,"root":["done",{"global decl":` + tc.decl + `}]}`))
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v, want %q", tc.decl, err, tc.want)
		}
	}
}

// Reads are the globals some VAR? names; writes the globals assigned
// outside their declaration, by VAR= or by temp= with re. A temp, even one
// that shadows a global by name, is neither.
func TestReadsWrites(t *testing.T) {
	p := loadFile(t, "nested.json")
	if got := p.Reads(); !reflect.DeepEqual(got, []string{"met", "roses"}) {
		t.Errorf("reads %v", got)
	}
	if got := p.Writes(); !reflect.DeepEqual(got, []string{"met", "mood"}) {
		t.Errorf("writes %v", got)
	}
	u := loadFile(t, "choice.json")
	if len(u.Reads()) != 0 || len(u.Writes()) != 0 {
		t.Errorf("none: %v %v", u.Reads(), u.Writes())
	}
	// A divert to a global divert-target variable reads that global; one to
	// a variable that is not a global does not.
	v, err := Load([]byte(`{"inkVersion":21,"root":[{"->":"next","var":true},{"->":"$r","var":true},"done",` +
		`{"k":["^Alice = Hi","end",null],"global decl":["ev",{"^->":"k"},{"VAR=":"next"},"/ev","end",null]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := v.Reads(); !reflect.DeepEqual(got, []string{"next"}) {
		t.Errorf("variable divert reads %v", got)
	}
}

// pathOf works a path out from the parents, apart from Load's own.
func pathOf(o *Object) string {
	var parts []string
	for ; o.Parent != nil; o = o.Parent {
		if o.Kind == KContainer && o.Name != "" {
			parts = append([]string{o.Name}, parts...)
		} else {
			parts = append([]string{strconv.Itoa(o.Index)}, parts...)
		}
	}
	return strings.Join(parts, ".")
}

// Every path is right, whether Load kept it (containers and choice
// points) or Path builds it, and Path only reads, so a Program can be
// read from many goroutines at once (go test -race checks this one).
func TestPathsSetOnLoad(t *testing.T) {
	p := loadFile(t, "nested.json")
	n := 0
	p.Root.Walk(func(o *Object) bool {
		n++
		if got, want := o.Path(), pathOf(o); got != want {
			t.Errorf("%v: path %q, want %q", o.Kind, got, want)
		}
		if kept := o.Kind == KContainer || o.Kind == KChoice; !kept && o.path != "" {
			t.Errorf("%v keeps its path", o)
		}
		return true
	})
	if n < 10 {
		t.Fatalf("only %d objects", n)
	}
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p.Root.Walk(func(o *Object) bool {
				_ = o.String()
				_ = o.Path()
				return true
			})
		}()
	}
	wg.Wait()
}

func TestLinear(t *testing.T) {
	pro := loadFile(t, "prologue.json")
	if !pro.IsLinear() || pro.HasChoices() {
		t.Errorf("prologue: linear %v, choices %v", pro.IsLinear(), pro.HasChoices())
	}
	ch := loadFile(t, "choice.json")
	if ch.IsLinear() || !ch.HasChoices() {
		t.Errorf("choice: linear %v, choices %v", ch.IsLinear(), ch.HasChoices())
	}
	n := loadFile(t, "nested.json")
	if n.IsLinear() || !n.HasChoices() {
		t.Errorf("nested: linear %v, choices %v", n.IsLinear(), n.HasChoices())
	}
	for _, root := range []string{`["^Alice = Hi","G>",null]`, `["^Alice = Hi","ev","/ev",null]`, `["^Hi",{"->":"k"},{"k":["end",null]}]`} {
		p, err := Load([]byte(`{"inkVersion":21,"root":` + root + `}`))
		if err != nil {
			t.Fatal(err)
		}
		if p.IsLinear() || p.HasChoices() {
			t.Errorf("%s: linear %v, choices %v", root, p.IsLinear(), p.HasChoices())
		}
	}
}

func TestUnsupported(t *testing.T) {
	p := loadFile(t, "unsupported.json")
	want := map[string]int{
		UnsupFunction:        3, // f(), the ^var pointer, ~ret
		UnsupTunnel:          2, // ->t->, ->->
		UnsupExternal:        1,
		UnsupThread:          1,
		UnsupRandom:          2, // rnd, srnd
		UnsupSequenceShuffle: 1,
		UnsupTurns:           2, // turns, turn
		UnsupReadCount:       1,
		UnsupChoiceCount:     1,
		UnsupTag:             3, // #, /#, and an older tag object
		UnsupFloat:           3, // 1.5, POW, FLOOR
		UnsupList:            6, // a list value, LIST_COUNT, listInt, range, lrnd, one definition
	}
	if got := p.Unsupported(); !reflect.DeepEqual(got, want) {
		t.Errorf("unsupported\n got %v\nwant %v", got, want)
	}
	if got := p.UnsupportedIn("calls"); !reflect.DeepEqual(got, map[string]int{UnsupFunction: 2, UnsupTunnel: 1, UnsupExternal: 1, UnsupThread: 1}) {
		t.Errorf("in calls: %v", got)
	}
	if got := p.UnsupportedIn("chance"); !reflect.DeepEqual(got, map[string]int{UnsupRandom: 2, UnsupSequenceShuffle: 1}) {
		t.Errorf("in chance: %v", got)
	}
	if got := p.UnsupportedIn(""); len(got) != 0 {
		t.Errorf("in the root: %v", got)
	}
	for _, f := range []string{"nested.json", "choice.json", "prologue.json"} {
		if got := loadFile(t, f).Unsupported(); len(got) != 0 {
			t.Errorf("%s: %v", f, got)
		}
	}
	// The kinds the oracle does support are not counted.
	q, err := Load([]byte(`{"inkVersion":21,"root":["ev","visit",1,"MIN","du","pop","void","/ev",{"*":".^.c","flg":8},{"c":["done",null]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := q.Unsupported(); len(got) != 0 {
		t.Errorf("supported kinds counted: %v", got)
	}
}

func TestKinds(t *testing.T) {
	if KList.String() != "list" || ObjKind(99).String() != "kind(99)" {
		t.Error("String")
	}
}

// Walk visits content in order, then named-only children; returning false
// skips a subtree.
func TestWalk(t *testing.T) {
	p := loadFile(t, "nested.json")
	var paths []string
	p.Root.Walk(func(o *Object) bool {
		paths = append(paths, o.Path())
		return o.Name != "garden"
	})
	want := []string{"", "0", "1", "garden", "porch"}
	if len(paths) < len(want) || !reflect.DeepEqual(paths[:len(want)], want) {
		t.Errorf("walk starts %v", paths)
	}
	for _, s := range paths {
		if strings.HasPrefix(s, "garden.") {
			t.Errorf("visited %s inside a skipped knot", s)
		}
	}
	if paths[len(paths)-1] != GlobalDeclName+".17" {
		t.Errorf("walk ends %v", paths[len(paths)-1])
	}
}

// Every object of a larger file knows its parent and index, and its path
// resolves back to it.
func TestPathsRoundTrip(t *testing.T) {
	for _, f := range []string{"tokens.json", "nested.json", "unsupported.json", "prologue.json", "choice.json"} {
		p := loadFile(t, f)
		p.Root.Walk(func(o *Object) bool {
			if o == p.Root {
				return true
			}
			if o.Index >= 0 && o.Parent.Content[o.Index] != o {
				t.Errorf("%s: %v is not at its index", f, o)
			}
			if o.Index < 0 && o.Parent.Named[o.Name] != o {
				t.Errorf("%s: %v is not named in its parent", f, o)
			}
			if back, err := p.At(o.Path()); err != nil || back != o {
				t.Errorf("%s: %q resolves to %v, %v", f, o.Path(), back, err)
			}
			return true
		})
	}
}

func TestDeepNesting(t *testing.T) {
	doc := `{"inkVersion":21,"root":` + strings.Repeat("[", maxDepth+5) + strings.Repeat("]", maxDepth+5) + `}`
	if _, err := Load([]byte(doc)); err == nil || !strings.Contains(err.Error(), "nested too deeply") {
		t.Errorf("deep: %v", err)
	}
}

// A repeated key keeps its last value, as the reference reader's
// dictionary does.
func TestRepeatedKey(t *testing.T) {
	p, err := Load([]byte(`{"inkVersion":15,"root":["done",null],"inkVersion":20}`))
	if err != nil || p.Version != 20 {
		t.Fatalf("%v, %v", p, err)
	}
}

func TestObjectString(t *testing.T) {
	p := loadFile(t, "nested.json")
	for path, want := range map[string]string{
		"0":                   `divert to garden at "0"`,
		"garden.0":            `text "Alice = Look at the roses" at "garden.0"`,
		"garden.blk.3":        `int 3 at "garden.blk.3"`,
		"porch.0.s.1":         `divert to variable $r at "porch.0.s.1"`,
		"porch.0.8":           `choice point .^.c at "porch.0.8"`,
		"garden.blk":          `container at "garden.blk"`,
		GlobalDeclName + ".1": `int 3 at "global decl.1"`,
	} {
		if got := at(t, p, path).String(); got != want {
			t.Errorf("%s: %q, want %q", path, got, want)
		}
	}
	if (*Object)(nil).String() != "<nil>" || !p.Root.IsContainer() || at(t, p, "0").IsContainer() {
		t.Error("nil, IsContainer")
	}
}

// Load numbers every object in Walk's order, from 0, so the runtime's
// object table and saved states use the same numbers as before.
func TestObjectNumbers(t *testing.T) {
	for _, f := range []string{"tokens.json", "nested.json", "unsupported.json", "prologue.json", "choice.json"} {
		p := loadFile(t, f)
		n := 0
		p.Root.Walk(func(o *Object) bool {
			if int(o.num) != n {
				t.Errorf("%s: %v is number %d, want %d", f, o, o.num, n)
			}
			n++
			return true
		})
		if p.count != n {
			t.Errorf("%s: count %d, want %d", f, p.count, n)
		}
		info := p.runtime()
		if len(info.objs) != n {
			t.Fatalf("%s: %d numbered objects, want %d", f, len(info.objs), n)
		}
		for i, o := range info.objs {
			if int(o.num) != i {
				t.Errorf("%s: objs[%d] is number %d", f, i, o.num)
			}
		}
	}
}

// A container with no names has no Named map, and finding a name in it
// fails as in one with names; a name in content and the named-only
// children all land in Named; Content holds exactly its elements; and
// command and native names are shared copies of the loader's own.
func TestNamedAndContent(t *testing.T) {
	p, err := Load([]byte(`{"inkVersion":21,"root":[
["^Alice = Hi","\n",["^Bob = Hello",{"#n":"hello"}],"ev",1,2,"+","/ev","end",null],
"done",
{"meet":["^Alice = Bob?","\n",{"->":".^.wave"},{"wave":["^Bob = Bye","\n","end",null]}],
 "plain":["^Bob = Plain",null]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	top := p.Root.Content[0]
	if top.Named == nil || len(top.Named) != 1 || top.Named["hello"] != top.Content[2] {
		t.Errorf("content name: %v", top.Named)
	}
	if len(top.Content) != 9 || cap(top.Content) != 9 {
		t.Errorf("content len %d cap %d, want 9", len(top.Content), cap(top.Content))
	}
	if hello := top.Content[2]; hello.Named != nil || len(hello.Content) != 1 {
		t.Errorf("hello: named %v, content %v", hello.Named, hello.Content)
	}
	plain := p.Knot("plain")
	if plain == nil || plain.Named != nil {
		t.Fatalf("plain knot %v", plain)
	}
	if _, err := ResolvePath(plain.Content[0], ".^.nowhere"); err == nil || !strings.Contains(err.Error(), `content "nowhere" not found`) {
		t.Errorf("name in a container with no names: %v", err)
	}
	if _, err := p.At("plain.nowhere"); err == nil {
		t.Error("plain.nowhere resolved")
	}
	meet := p.Knot("meet")
	if meet.Named["wave"] == nil || meet.Named["wave"].Name != "wave" || len(meet.NamedOnly) != 1 {
		t.Errorf("meet: named %v, named-only %v", meet.Named, meet.NamedOnly)
	}
	if got, err := ResolvePath(meet.Content[2], meet.Content[2].Target); err != nil || got != meet.Named["wave"] {
		t.Errorf("divert to wave: %v, %v", got, err)
	}
	if p.Knot("nowhere") != nil || p.Root.Named["meet"] != meet {
		t.Error("root names")
	}
	if empty, err := Load([]byte(`{"inkVersion":21,"root":[null]}`)); err != nil || empty.Root.Content != nil || empty.Root.Named != nil {
		t.Errorf("empty root: %v, %v", empty, err)
	}
	s, err := New(p)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for s.CanContinue() {
		line, err := s.Continue()
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, line)
	}
	if want := []string{"Alice = Hi\n", "Bob = Hello"}; !reflect.DeepEqual(out, want) {
		t.Errorf("play %q, want %q", out, want)
	}
	for _, o := range []*Object{top.Content[3], top.Content[8]} {
		if o.Kind != KCmd || o.Text != commandNames[o.Text] || unsafe.StringData(o.Text) != unsafe.StringData(commandNames[o.Text]) {
			t.Errorf("%v does not share the command name", o)
		}
	}
	if add := top.Content[6]; add.Kind != KNative || unsafe.StringData(add.Text) != unsafe.StringData(nativeNames["+"]) {
		t.Errorf("%v does not share the native name", add)
	}
}

// Each call key loads as its own kind, tried in the order "->", "f()",
// "->t->", "x()"; the kinds print as their keys, and the small fields
// fit in the first 16 bytes of an Object.
func TestCallKinds(t *testing.T) {
	for _, tc := range []struct {
		tok  string
		call CallKind
		ex   int32
	}{
		{`{"->":"k"}`, CallNone, 0},
		{`{"f()":"k"}`, CallFunction, 0},
		{`{"->t->":"k"}`, CallTunnel, 0},
		{`{"x()":"alice_waves","exArgs":3}`, CallExternal, 3},
		{`{"x()":"bob_waves","exArgs":-2}`, CallExternal, -2},
		{`{"f()":"k","->":"k"}`, CallNone, 0},
	} {
		p, err := Load([]byte(`{"inkVersion":21,"root":[` + tc.tok + `,"done",{"k":["^Alice = Hi","\n","done",null]}]}`))
		if err != nil {
			t.Fatalf("%s: %v", tc.tok, err)
		}
		if o := p.Root.Content[0]; o.Kind != KDivert || o.Call != tc.call || o.ExArgs != tc.ex {
			t.Errorf("%s: call %v, exArgs %d; want %v, %d", tc.tok, o.Call, o.ExArgs, tc.call, tc.ex)
		}
	}
	if _, err := Load([]byte(`{"inkVersion":21,"root":[{"x()":"f","exArgs":4294967296},null]}`)); err == nil {
		t.Error("exArgs past 32 bits loaded")
	}
	for k, want := range map[CallKind]string{CallNone: "", CallFunction: "f()", CallTunnel: "->t->", CallExternal: "x()", 9: ""} {
		if got := k.String(); got != want {
			t.Errorf("CallKind(%d) = %q, want %q", k, got, want)
		}
	}
	if off := unsafe.Offsetof(Object{}.Parent); off != 16 {
		t.Errorf("the small fields take %d bytes", off)
	}
}

// Containers and choice points have a Body of their own; every other
// object shares noBody, reads its container fields as empty, and nothing
// loading, walking or playing writes it.
func TestBodies(t *testing.T) {
	for _, f := range []string{"tokens.json", "nested.json", "unsupported.json", "prologue.json", "choice.json"} {
		p := loadFile(t, f)
		bodies := map[*Body]bool{}
		p.Root.Walk(func(o *Object) bool {
			switch {
			case o.Body == nil:
				t.Fatalf("%s: %v has no body", f, o)
			case o.Kind == KContainer || o.Kind == KChoice:
				if o.Body == noBody || bodies[o.Body] {
					t.Errorf("%s: %v shares a body", f, o)
				}
				bodies[o.Body] = true
			case o.Body != noBody:
				t.Errorf("%s: %v has a body of its own", f, o)
			case o.Name != "" || o.Content != nil || o.Named != nil || o.NamedOnly != nil:
				t.Errorf("%s: %v has container fields", f, o)
			}
			return true
		})
		if s, err := New(p); err == nil {
			for range 50 {
				for s.CanContinue() {
					s.Continue()
				}
				if len(s.Choices()) == 0 {
					break
				}
				s.Choose(0)
			}
		}
	}
	if !reflect.DeepEqual(*noBody, Body{}) {
		t.Errorf("noBody was written: %+v", *noBody)
	}
}

// A part is an index exactly when strconv.Atoi takes it, whatever its
// first character.
func TestParsePathParts(t *testing.T) {
	for _, part := range []string{"0", "7", "007", "+3", "-x", "+", "-", "1a", "alice", "bob2", "99999999999999999999", "$r1", "^"} {
		p, err := ParsePath("knot." + part)
		n, aerr := strconv.Atoi(part)
		switch {
		case aerr == nil && n < 0:
			if err == nil {
				t.Errorf("%q: no error", part)
			}
		case err != nil:
			t.Errorf("%q: %v", part, err)
		case aerr == nil:
			if c := p.Components[1]; !c.IsIndex() || c.Index != n {
				t.Errorf("%q: %+v, want index %d", part, c, n)
			}
		case part == "^":
			if !p.Components[1].IsParent() {
				t.Errorf("%q: %+v", part, p.Components[1])
			}
		default:
			if c := p.Components[1]; c.IsIndex() || c.Name != part {
				t.Errorf("%q: %+v, want a name", part, c)
			}
		}
	}
	if _, err := ParsePath("knot.-2"); err == nil || !strings.Contains(err.Error(), "negative index") {
		t.Errorf("-2: %v", err)
	}
}

// Objects small and large keep each key's first place and last value,
// and find every key; the large ones switch to a map part way through.
func TestJSONObjectKeys(t *testing.T) {
	for _, n := range []int{1, 2, mapKeys - 1, mapKeys, mapKeys + 1, 3 * mapKeys} {
		var b strings.Builder
		b.WriteString("{")
		for i := range n {
			fmt.Fprintf(&b, `"alice%d":%d,`, i, i)
		}
		// Repeat the first and the last key with new values.
		fmt.Fprintf(&b, `"alice0":"first","alice%d":"last"}`, n-1)
		v, err := decodeJSON([]byte(b.String()))
		if err != nil {
			t.Fatalf("%d keys: %v", n, err)
		}
		o := v.(*jsonObject)
		if len(o.keys) != n || len(o.vals) != n {
			t.Fatalf("%d keys: %d keys, %d values", n, len(o.keys), len(o.vals))
		}
		if (o.idx != nil) != (n >= mapKeys) {
			t.Errorf("%d keys: map %v", n, o.idx != nil)
		}
		for i := range n {
			k := "alice" + strconv.Itoa(i)
			got, ok := o.get(k)
			var want any = json.Number(strconv.Itoa(i))
			switch i {
			case n - 1:
				want = "last"
			case 0:
				want = "first"
			}
			if !ok || got != want || o.keys[i] != k {
				t.Errorf("%d keys: %s = %v, %v (key %q), want %v", n, k, got, ok, o.keys[i], want)
			}
		}
		if o.has("bob") || o.find("bob") != -1 {
			t.Errorf("%d keys: found bob", n)
		}
	}
}
