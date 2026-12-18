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
