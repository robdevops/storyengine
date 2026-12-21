package story

import "testing"

func TestPlaythrough(t *testing.T) {
	s := parse(t, `:: StoryInit
<<set $a = 1>>
:: Start
[[delay 2h|Ask]]
:: Ask
<<textinput $name "[[Next|Options]]">>
:: Options
<<if $a is 1 and $name is "Alice">>
<<choice [[Left|A]] [[Right|B]]>>
<<endif>>
<<if $a is 2>><<choice [[Hidden|B]]>><<endif>>
:: A
Done.
:: B
Done.
`)
	if got := s.Playthrough(1, 100, 4); got != (Counts{Runs: 100, Reached: 2, Listed: 2, NeverOffered: 1}) {
		t.Fatal(got)
	}
	if got := s.Playthrough(1, 1, 4); got.NeverOffered != 1 || got.Reached != 1 {
		t.Fatal(got)
	}
	if got := s.Playthrough(1, 2, 2); got.Stuck != 2 || got.NeverOffered != 3 {
		t.Fatal(got)
	}
}

func TestPlaythroughSeed(t *testing.T) {
	s := parse(t, `:: Start
<<if random(1,2) is 1 and either(1,2) is 1>>[[Missing]]<<else>>[[either(A,B)]]<<endif>>
:: A
[[Left|Missing]] [[Right|B]]
:: B
[[B]]
`)
	got := s.Playthrough(3, 100, 8)
	if got.Errors == 0 || got.Stuck == 0 || got.Errors+got.Stuck != 100 || got != s.Playthrough(3, 100, 8) {
		t.Fatal(got)
	}
	if got == s.Playthrough(4, 100, 8) {
		t.Fatal("seed ignored")
	}
}

func TestPlaythroughAutomaticBranches(t *testing.T) {
	s := parse(t, `:: Start
<<if $a is 1>>[[A]]<<else>>[[B]]<<endif>>
:: A
Done.
:: B
Done.`)
	if got := s.Playthrough(1, 1, 2); got.NeverOffered != 0 || got.Reached != 1 {
		t.Fatal(got)
	}
}

// TestPlaythroughKept: a kept variable carries from one game into the
// next, over what StoryInit sets, so an ending that needs an earlier
// playthrough is reached; other variables start afresh each game, or
// the broken link after Gift would count an error.
func TestPlaythroughKept(t *testing.T) {
	const tale = `:: StorySettings
kept: $met
:: StoryInit
<<set $met to 0>><<set $gift to 0>>
:: Start
<<if $gift is 1>>[[Gift]]<<elseif $met is 1>>[[Again]]<<else>>[[First]]<<endif>>
:: First
<<set $met to 1>><<set $gift to 1>>[[Alice waves|Hello]]
:: Hello
Bob waves back.
:: Again
Alice remembers Bob.
:: Gift
[[Missing]]
`
	s := parse(t, tale)
	if got := s.Playthrough(1, 2, 8); got.Reached != 2 || got.Listed != 2 || got.Errors+got.Stuck != 0 {
		t.Fatal(got)
	}
	if got := s.Playthrough(1, 1, 8); got.Reached != 1 {
		t.Fatal("one game:", got)
	}
	s = parse(t, tale[len(":: StorySettings\nkept: $met\n"):])
	if got := s.Playthrough(1, 5, 8); got.Reached != 1 {
		t.Fatal("not kept:", got)
	}
}

// TestPlaythroughSharedPassage: the choices of a passage two others show
// with <<display>> are counted once, where they are written, so one
// that is never offered counts one, and one offered from either host
// counts as offered.
func TestPlaythroughSharedPassage(t *testing.T) {
	s := parse(t, `:: Start
<<choice [[Park|Park]]>><<choice [[Shop|Shop]]>>
:: Park
Alice is at the park.
<<display "Ways">>
:: Shop
Alice is at the shop.
<<display "Ways">>
:: Ways
<<if $never is 1>><<choice [[Hidden|End]]>><<endif>><<choice [[Home|End]]>><<choice [[Away|End]]>>
:: End
Done.
`)
	for _, runs := range []int{1, 100} {
		if got := s.Playthrough(1, runs, 8); got.NeverOffered != 1 || got.Errors+got.Stuck != 0 {
			t.Errorf("%d runs: %+v", runs, got)
		}
	}
}

// TestSiteFallbackKeys: a passage whose pieces can't be traced counts
// its sites by its own pieces, and those never share a key with the
// same numbers counted where a passage is written.
func TestSiteFallbackKeys(t *testing.T) {
	s := &Story{}
	host := &Passage{Name: "Alice"}
	origins := siteOrigins{
		"Alice": nil,
		"Bob":   {{passage: "Alice", piece: 0}},
	}
	fallback := origins.site(s, host, 0, 0)
	traced := origins.site(s, &Passage{Name: "Bob"}, 0, 0)
	if fallback.passage != traced.passage || fallback.piece != traced.piece || fallback.link != traced.link {
		t.Fatalf("expected the same numbers, got %+v and %+v", fallback, traced)
	}
	if fallback == traced {
		t.Fatal("a fallback site shares a key with a traced one")
	}
}
