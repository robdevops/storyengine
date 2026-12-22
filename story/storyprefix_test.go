package story

import (
	"regexp"
	"regexp/syntax"
	"slices"
	"strings"
	"testing"
)

// holdsLiteral is whether every match of re holds lit: re is a concat
// with lit among its literals, or an alternation of such.
func holdsLiteral(re *syntax.Regexp, lit string) bool {
	switch re.Op {
	case syntax.OpAlternate:
		for _, s := range re.Sub {
			if !holdsLiteral(s, lit) {
				return false
			}
		}
		return true
	case syntax.OpCapture:
		return holdsLiteral(re.Sub[0], lit)
	case syntax.OpLiteral:
		return strings.Contains(string(re.Rune), lit)
	case syntax.OpConcat:
		return slices.ContainsFunc(re.Sub, func(s *syntax.Regexp) bool { return holdsLiteral(s, lit) })
	}
	return false
}

// TestStoryPrefixExact pins that the strings.Contains test before
// storyVar and storyWrite skips only js neither could match.
func TestStoryPrefixExact(t *testing.T) {
	for name, re := range map[string]*regexp.Regexp{"storyVar": storyVar, "storyWrite": storyWrite} {
		p, err := syntax.Parse(re.String(), syntax.Perl)
		if err != nil {
			t.Fatal(err)
		}
		if !holdsLiteral(p, storyPrefix) {
			t.Errorf("%s can match without %q", name, storyPrefix)
		}
	}
	for _, re := range []string{`gameData\.story\.\w+|alice`, `(?:gameData\.story\.)?bob`, `gameData\.stor`} {
		if p, _ := syntax.Parse(re, syntax.Perl); holdsLiteral(p, storyPrefix) {
			t.Errorf("holdsLiteral(%s) = true", re)
		}
	}
}

// TestJSWrites pins jsWrites against the regex it runs, with and
// without the literal it tests for first.
func TestJSWrites(t *testing.T) {
	for _, js := range []string{
		"", `"Alice";`, "gameData.alice = 1;", "gameData.story = 1;", "gameData.story.;",
		"gameData.story.alice = 1;", "gameData.story.alice == 1", "gameData.story.alice++;",
		"--gameData.story.bob; delete gameData.story.alice;", "gameData.story.bob += 2",
		"gameData.story.alice ??= gameData.story.bob", "gameData.story.alice =", "if (gameData.story.bob) {}",
	} {
		var want []string
		for _, m := range storyWrite.FindAllStringSubmatch(js, -1) {
			want = append(want, m[1]+m[2])
		}
		if got := jsWrites(js); !slices.Equal(got, want) {
			t.Errorf("jsWrites(%q) = %q, want %q", js, got, want)
		}
	}
	if got := jsWrites("gameData.story.alice = 1; gameData.story.bob++; gameData.story.alice -= 1"); !slices.Equal(got, []string{"alice", "bob", "alice"}) {
		t.Errorf("jsWrites in order = %q", got)
	}
}
