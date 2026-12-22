package i2_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/i2"
	"github.com/robdevops/storyengine/internal/i2/i2test"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/layout"
)

var (
	en = i2test.Lang{Name: "English", Code: "en"}
	de = i2test.Lang{Name: "German", Code: "de-DE"}
)

// garden is a source of Alice's and Bob's lines in English and German.
func garden() []i2test.Term {
	return []i2test.Term{
		{Key: "Garden/Hello", Texts: []string{"Hello, Bob.", "Hallo, Bob."}},
		{Key: "Garden/Reply", Texts: []string{"Hi, Alice.", "Hi, Alice!"}},
		{Key: "Porch/Wave", Texts: []string{"Bob waves.", "Bob winkt."}},
	}
}

// find reads the sources of build b with I2's classes in b.Asm.
func find(t *testing.T, b i2test.Build) ([]*i2.Source, []string) {
	t.Helper()
	d, err := i2test.Domain(b.Asm)
	if err != nil {
		t.Fatal(err)
	}
	ub, err := unity.OpenBuild(b.FS())
	if err != nil {
		t.Fatal(err)
	}
	defer ub.Close()
	v, _ := unity.ParseVersion(ub.Unity())
	srcs, notes, err := i2.Find(ub, layout.NewFor(layout.CLR(d), v))
	if err != nil {
		t.Fatal(err)
	}
	return srcs, notes
}

// one is the only source of a build of one asset with body.
func one(t *testing.T, body []byte) *i2.Source {
	t.Helper()
	srcs, notes := find(t, i2test.Build{Sources: []i2test.Source{{Name: i2.GlobalName, Resource: "I2Languages", Body: body}}})
	if len(srcs) != 1 {
		t.Fatalf("got %d sources, notes %q", len(srcs), notes)
	}
	return srcs[0]
}

func text(t *testing.T, s *i2.Source, key string, i int, want string, wantOK bool) {
	t.Helper()
	if got, ok := s.Text(key, i); got != want || ok != wantOK {
		t.Errorf("Text(%q, %d) = %q, %v; want %q, %v", key, i, got, ok, want, wantOK)
	}
}

func TestLookup(t *testing.T) {
	s := one(t, i2test.Asset([]i2test.Lang{en, de}, garden(), i2test.Options{Missing: i2.MissingFallback}))
	if s.Name != i2.GlobalName || !s.Global || !s.Referenced || s.Component || s.Len() != 3 || s.Missing != i2.MissingFallback {
		t.Errorf("source %+v", s)
	}
	if len(s.Notes) != 0 {
		t.Errorf("notes %q", s.Notes)
	}
	ien, ide := s.Lang("en"), s.Lang("DE")
	if ien != 0 || ide != 1 || s.Lang("de_AT") != 1 || s.Lang("de-DE") != 1 || s.Lang("fr") != -1 {
		t.Errorf("languages en %d, de %d, de_AT %d, fr %d", ien, ide, s.Lang("de_AT"), s.Lang("fr"))
	}
	text(t, s, "Garden/Hello", ien, "Hello, Bob.", true)
	text(t, s, "Garden/Hello", ide, "Hallo, Bob.", true)
	text(t, s, "Porch/Wave", ide, "Bob winkt.", true)
	text(t, s, "garden/hello", ien, "", false) // case matters
	text(t, s, "Garden/Gone", ien, "", false)

	s = one(t, i2test.Asset([]i2test.Lang{en, de}, garden(), i2test.Options{CaseInsensitive: true}))
	text(t, s, "garden/HELLO", 1, "Hallo, Bob.", true)
}

func TestLanguages(t *testing.T) {
	langs := []i2test.Lang{en, {Name: "French", Code: "fr", Flags: 1}, {Name: "Spanish", Code: "es", Flags: 4}}
	terms := []i2test.Term{{Key: "Hello", Texts: []string{"Hello, Bob.", "Bonjour, Bob.", ""}}}
	s := one(t, i2test.Asset(langs, terms, i2test.Options{}))
	want := []i2.Language{{Name: "English", Code: "en"}, {Name: "French", Code: "fr", Disabled: true}, {Name: "Spanish", Code: "es", Unloaded: true}}
	if !slices.Equal(s.Languages, want) {
		t.Errorf("languages %+v", s.Languages)
	}
	if s.Lang("fr") != -1 || s.Lang("es") != 2 {
		t.Errorf("fr %d, es %d", s.Lang("fr"), s.Lang("es"))
	}
	if len(s.Notes) != 1 || !strings.Contains(s.Notes[0], "1 of 3 languages not loaded") {
		t.Errorf("notes %q", s.Notes)
	}
}

func TestSpecializations(t *testing.T) {
	terms := []i2test.Term{
		{Key: "Tap", Texts: []string{"Click, Bob.[i2s_Touch]Tap, Bob."}},
		{Key: "Apples", Texts: []string{"Alice has apples.[i2p_One]Alice has an apple."}},
		{Key: "Both", Texts: []string{"Bob sees them.[i2p_One]Bob sees it.[i2s_Touch]Bob taps them."}},
		{Key: "Name", Texts: []string{"Hello, {[NAME]}."}},
	}
	s := one(t, i2test.Asset([]i2test.Lang{en}, terms, i2test.Options{}))
	text(t, s, "Tap", 0, "Click, Bob.", true)
	text(t, s, "Apples", 0, "Alice has apples.", true)
	text(t, s, "Both", 0, "Bob sees them.", true)
	text(t, s, "Name", 0, "Hello, {[NAME]}.", true)
	if len(s.Notes) != 1 || !strings.Contains(s.Notes[0], "1 terms with parameters") {
		t.Errorf("notes %q", s.Notes)
	}
}

func TestMissing(t *testing.T) {
	langs := []i2test.Lang{en, de, {Name: "Russian", Code: "ru"}}
	terms := []i2test.Term{
		{Key: "Hello", Texts: []string{"", "Hallo, Bob.", "Privet, Bob."}},
		{Key: "Short", Texts: []string{"Bye, Alice."}},
		{Key: "None", Texts: []string{"", ""}},
	}
	for _, c := range []struct {
		mode              int32
		hello, short      string
		helloOK, shortOK  bool
		noneOK, setGoesOn bool
	}{
		{mode: i2.MissingEmpty, helloOK: true, shortOK: true, noneOK: true},
		{mode: i2.MissingFallback, hello: "Hallo, Bob.", short: "Bye, Alice.", helloOK: true, shortOK: true, setGoesOn: true},
		{mode: i2.MissingShowWarning},
		{mode: i2.MissingShowTerm},
	} {
		s := one(t, i2test.Asset(langs, terms, i2test.Options{Missing: c.mode}))
		if s.Missing != int(c.mode) {
			t.Errorf("mode %d read as %d", c.mode, s.Missing)
		}
		text(t, s, "Hello", 0, c.hello, c.helloOK)
		text(t, s, "Hello", 2, "Privet, Bob.", true)
		text(t, s, "Short", 1, c.short, c.shortOK)
		text(t, s, "None", 0, "", c.noneOK)
		// A later source is searched only when the first falls back to
		// nothing.
		later := one(t, i2test.Asset([]i2test.Lang{en}, []i2test.Term{{Key: "None", Texts: []string{"Alice is here."}}}, i2test.Options{}))
		got, ok := i2.Set{s, later}.Text("None", "en")
		if wantOK := c.noneOK || c.setGoesOn; ok != wantOK || c.setGoesOn && got != "Alice is here." {
			t.Errorf("mode %d: Set.Text = %q, %v", c.mode, got, ok)
		}
	}
}

func TestFontSkipped(t *testing.T) {
	terms := append(garden(), i2test.Term{Key: "Garden/Font", Type: 1, Texts: []string{"AliceSans", "AliceSans"}})
	s := one(t, i2test.Asset([]i2test.Lang{en, de}, terms, i2test.Options{}))
	if s.Skipped != 1 || s.Len() != 3 {
		t.Errorf("skipped %d, terms %d", s.Skipped, s.Len())
	}
	text(t, s, "Garden/Font", 0, "", false)
}

func TestTruncated(t *testing.T) {
	good := i2test.Asset([]i2test.Lang{en}, garden(), i2test.Options{})
	srcs, notes := find(t, i2test.Build{Sources: []i2test.Source{
		{Name: "Broken", Body: good[:len(good)-6]},
		{Name: "Spare", Body: good},
	}})
	if len(srcs) != 1 || srcs[0].Name != "Spare" {
		t.Fatalf("sources %v", names(srcs))
	}
	if !slices.ContainsFunc(notes, func(n string) bool { return strings.Contains(n, "1 I2 sources whose data doesn't fit") }) {
		t.Errorf("notes %q", notes)
	}
}

func names(srcs []*i2.Source) []string {
	var out []string
	for _, s := range srcs {
		out = append(out, s.Name)
	}
	return out
}

func TestOrder(t *testing.T) {
	body := i2test.Asset([]i2test.Lang{en}, garden(), i2test.Options{})
	comp := i2test.Component([]i2test.Lang{en}, garden(), i2test.Options{})
	srcs, notes := find(t, i2test.Build{Sources: []i2test.Source{
		{Name: "Spare", Body: body},
		{Name: "Scene", Component: true, Body: comp},
		{Name: "Strings", Resource: "Other", Body: body},
		{Name: "Main", Resource: "i2languages", Body: body},
	}})
	if got := names(srcs); !slices.Equal(got, []string{"Main", "Scene", "Spare", "Strings"}) {
		t.Fatalf("order %q", got)
	}
	if !srcs[0].Global || !srcs[1].Component || !srcs[1].Referenced || srcs[2].Referenced || srcs[3].Referenced {
		t.Errorf("sources %+v", srcs)
	}
	if !slices.ContainsFunc(notes, func(n string) bool { return strings.Contains(n, "2 I2 sources neither global nor in a scene") }) {
		t.Errorf("notes %q", notes)
	}
	if srcs[1].File != "level0" || srcs[0].File != "resources.assets" {
		t.Errorf("files %q, %q", srcs[0].File, srcs[1].File)
	}

	// With no ResourceManager, the global source is the asset named so.
	srcs, _ = find(t, i2test.Build{NoResources: true, Sources: []i2test.Source{
		{Name: "Spare", Body: body},
		{Name: "Scene", Component: true, Body: comp},
		{Name: i2.GlobalName, Body: body},
	}})
	if got := names(srcs); !slices.Equal(got, []string{i2.GlobalName, "Scene", "Spare"}) || !srcs[0].Global || srcs[2].Referenced {
		t.Errorf("order %q", got)
	}
}

func TestOldComponent(t *testing.T) {
	srcs, _ := find(t, i2test.Build{Sources: []i2test.Source{
		{Name: "Old", Component: true, Body: i2test.OldComponent([]i2test.Lang{en, de}, garden(), i2test.Options{CaseInsensitive: true})},
	}})
	if len(srcs) != 1 {
		t.Fatalf("%d sources", len(srcs))
	}
	s := srcs[0]
	text(t, s, "GARDEN/REPLY", s.Lang("de"), "Hi, Alice!", true)
	if len(s.Notes) != 1 || !strings.Contains(s.Notes[0], "an old I2 source") {
		t.Errorf("notes %q", s.Notes)
	}
	// A component with its data in mSource reads the same, with no note.
	srcs, _ = find(t, i2test.Build{Sources: []i2test.Source{
		{Name: "New", Component: true, Body: i2test.Component([]i2test.Lang{en, de}, garden(), i2test.Options{})},
	}})
	if len(srcs) != 1 || len(srcs[0].Notes) != 0 || srcs[0].Len() != 3 {
		t.Fatalf("sources %+v", srcs)
	}
}

func TestAssembly(t *testing.T) {
	for _, asm := range []string{"", "Assembly-CSharp", "Elsewhere.Localization"} {
		srcs, notes := find(t, i2test.Build{Asm: asm, Sources: []i2test.Source{
			{Name: i2.GlobalName, Resource: "I2Languages", Body: i2test.Asset([]i2test.Lang{en}, garden(), i2test.Options{})},
		}})
		if len(srcs) != 1 || srcs[0].Len() != 3 {
			t.Errorf("%q: %d sources, notes %q", asm, len(srcs), notes)
		}
	}
}

func TestDuplicates(t *testing.T) {
	terms := append(garden(), i2test.Term{Key: "Garden/Hello", Texts: []string{"Goodbye, Bob.", "Tschuess, Bob."}})
	s := one(t, i2test.Asset([]i2test.Lang{en, de}, terms, i2test.Options{}))
	text(t, s, "Garden/Hello", 0, "Hello, Bob.", true)
	if len(s.Notes) != 1 || !strings.Contains(s.Notes[0], "1 duplicate keys") {
		t.Errorf("notes %q", s.Notes)
	}
	// Across sources, the first source that has a key wins.
	later := one(t, i2test.Asset([]i2test.Lang{en, {Name: "Russian", Code: "ru"}},
		[]i2test.Term{{Key: "Garden/Hello", Texts: []string{"Hey, Bob.", "Privet, Bob."}}, {Key: "Garden/Late", Texts: []string{"Late, Alice.", ""}}},
		i2test.Options{}))
	set := i2.Set{s, later}
	if got, ok := set.Text("Garden/Hello", "en"); got != "Hello, Bob." || !ok {
		t.Errorf("Set.Text = %q, %v", got, ok)
	}
	if got, ok := set.Text("Garden/Late", "en"); got != "Late, Alice." || !ok {
		t.Errorf("Set.Text = %q, %v", got, ok)
	}
	// A source without the language is passed over, not fallen back
	// through to its English, even when it has the key.
	if got, ok := set.Text("Garden/Hello", "ru"); got != "Privet, Bob." || !ok {
		t.Errorf("Set.Text in a language the first source lacks = %q, %v", got, ok)
	}
	if got, ok := (i2.Set{s}).Text("Garden/Hello", "ru"); got != "" || ok {
		t.Errorf("Set.Text in a language no source has = %q, %v", got, ok)
	}
	var codes []string
	for _, l := range set.Languages() {
		codes = append(codes, l.Code)
	}
	if !slices.Equal(codes, []string{"en", "de-DE", "ru"}) {
		t.Errorf("languages %q", codes)
	}
}

// TestDescription shows that TermData's NotSerialized Description isn't
// read: a layout that kept it would find the data too short.
func TestDescription(t *testing.T) {
	d, err := i2test.Domain("")
	if err != nil {
		t.Fatal(err)
	}
	n, err := layout.NewFor(layout.CLR(d), unity.Unity2020).Script(i2test.I2, i2.Namespace, "TermData")
	if err != nil {
		t.Fatal(err)
	}
	var fields []string
	for _, m := range n.Fields {
		fields = append(fields, m.Name)
	}
	if !slices.Equal(fields, []string{"Term", "TermType", "Languages", "Flags", "Languages_Touch"}) {
		t.Errorf("TermData fields %q", fields)
	}
	s := one(t, i2test.Asset([]i2test.Lang{en}, garden(), i2test.Options{}))
	text(t, s, "Porch/Wave", 0, "Bob waves.", true)
}

func TestKeys(t *testing.T) {
	terms := []i2test.Term{
		{Key: "Porch/Wave", Texts: []string{"Bob waves."}},
		{Key: "Garden/Reply", Texts: []string{"Hi, Alice."}},
		{Key: "Gardens/Bench", Texts: []string{"A bench."}},
		{Key: "Garden/Hello/Again", Texts: []string{"Hello again, Bob."}},
		{Key: "Loose", Texts: []string{"Alice is loose."}},
	}
	a := one(t, i2test.Asset([]i2test.Lang{en}, terms, i2test.Options{}))
	b := one(t, i2test.Asset([]i2test.Lang{en}, []i2test.Term{
		{Key: "Garden/Gate", Texts: []string{"The gate."}},
		{Key: "Garden/Reply", Texts: []string{"Hey, Alice."}},
	}, i2test.Options{}))
	set := i2.Set{a, b}
	if got := set.Keys("Garden"); !slices.Equal(got, []string{"Garden/Reply", "Garden/Hello/Again", "Garden/Gate"}) {
		t.Errorf("Garden keys %q", got)
	}
	if got := set.Keys("Shed"); len(got) != 0 {
		t.Errorf("Shed keys %q", got)
	}
	if got := set.Keys(""); !slices.Equal(got, []string{"Loose"}) {
		t.Errorf("keys with no category %q", got)
	}
}

func TestGoogle(t *testing.T) {
	s := one(t, i2test.Asset([]i2test.Lang{en}, garden(), i2test.Options{Google: 2}))
	if len(s.Notes) != 1 || !strings.Contains(s.Notes[0], "never contacted") {
		t.Errorf("notes %q", s.Notes)
	}
}

func TestReadNoData(t *testing.T) {
	if _, err := i2.Read("Empty", layout.Value{Kind: layout.KindStruct}); err == nil {
		t.Error("a source with no data read")
	}
}
