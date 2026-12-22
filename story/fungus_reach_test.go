package story

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

// perStartReaches is anyStartReaches as it was: a whole Reachable walk
// from Start, then from each checkpoint, then from each extra.
func perStartReaches(s *Story, target string) bool {
	x := *s
	for _, r := range append([]string{s.Start}, checkpointTargets(s)...) {
		x.Start = r
		if x.Reachable()[target] {
			return true
		}
	}
	for i := range s.Extras {
		if x.Extra(i).Reachable()[target] {
			return true
		}
	}
	return false
}

func checkpointTargets(s *Story) []string {
	var out []string
	for _, cp := range s.Checkpoints {
		out = append(out, cp.Target)
	}
	return out
}

// TestAnyStartReaches: one walk from every start gives the answer a
// walk from each would, on stories made to reach the target, or not,
// each way a walk can.
func TestAnyStartReaches(t *testing.T) {
	for _, c := range []struct {
		name, src string
		want      bool
	}{
		{"from start", ":: Start\nAlice waves.\n[[Out|ending]]\n\n:: ending\nBye.\n", true},
		{"nowhere", ":: Start\nAlice waves.\n[[Bob]]\n\n:: Bob\nBob waves.\n\n:: ending\nBye.\n", false},
		{"from a checkpoint", ":: Start\nAlice waves.\n\n:: Later\nBob is back.\n[[ending]]\n\n:: ending\nBye.\n\n:: StoryCheckpoints\n[[Later]]\n", true},
		{"from an extra", ":: Start\nAlice waves.\n\n:: Night\nBob is out.\n[[Home|ending]]\n\n:: ending\nBye.\n\n:: StoryExtras\n[[Bob's night|Night]]\n", true},
		{"shown", ":: Start\nAlice waves.\n<<display \"Note\">>\n\n:: Note\nA note.\n<<display ending>>\n\n:: ending\nBye.\n", true},
		{"past a listed ending", ":: Start\nAlice waves.\n[[Done]]\n\n:: Done\nThe end.\n[[ending]]\n\n:: ending\nBye.\n\n:: StoryEndings\n[[Done]]\n", false},
		{"only from StoryInit", ":: StoryInit\n[[ending]]\n\n:: Start\nAlice waves.\n\n:: ending\nBye.\n", false},
		{"through StoryInit", ":: StoryInit\n<<set $x to 1>>\n[[ending]]\n\n:: Start\nAlice waves.\n[[StoryInit]]\n\n:: ending\nBye.\n", false},
		{"by choice", ":: Start\nAlice waves.\n<<choice [[Go|ending]]>>\n\n:: ending\nBye.\n", true},
		{"after a pause", ":: Start\nAlice waves.\n[[delay 1m]]\nAnd again.\n[[ending]]\n\n:: ending\nBye.\n", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := parse(t, c.src)
			if got, old := anyStartReaches(s, noMark), perStartReaches(s, noMark); got != c.want || old != c.want {
				t.Errorf("one walk %v, walk per start %v, want %v", got, old, c.want)
			}
		})
	}
}

// TestAnyStartReachesRandom: on many made-up stories of links, choices,
// displays, endings, checkpoints, extras and a StoryInit, one walk and
// a walk per start agree for every passage as the target.
func TestAnyStartReachesRandom(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	counts := map[bool]int{}
	for n := range 400 {
		src := randomStory(rng, 3+rng.Intn(10))
		s := parse(t, src)
		for _, target := range append(s.Order, "missing") {
			got, want := anyStartReaches(s, target), perStartReaches(s, target)
			counts[want]++
			if got != want {
				t.Fatalf("story %d, target %q: one walk %v, walk per start %v\n%s", n, target, got, want, src)
			}
		}
	}
	if counts[true] == 0 || counts[false] == 0 {
		t.Fatalf("stories too alike: %v", counts)
	}
}

// randomStory is a story of n passages, P0 to P(n-1), with random
// links between them and random special passages.
func randomStory(rng *rand.Rand, n int) string {
	name := func() string { return fmt.Sprintf("P%d", rng.Intn(n+1)) } // P(n) is missing
	var b strings.Builder
	for i := range n {
		fmt.Fprintf(&b, ":: P%d\nAlice says %d.\n", i, i)
		for range rng.Intn(3) {
			switch rng.Intn(5) {
			case 0:
				fmt.Fprintf(&b, "[[%s]]\n", name())
			case 1:
				fmt.Fprintf(&b, "[[Go on|%s]]\n", name())
			case 2:
				fmt.Fprintf(&b, "<<choice [[Bob nods|%s]]>>\n", name())
			case 3:
				fmt.Fprintf(&b, "<<display \"%s\">>\n", name())
			case 4:
				fmt.Fprintf(&b, "<<if $x>>[[%s]]<</if>>\n", name())
			}
		}
		b.WriteString("\n")
	}
	special := func(title string, line func() string) {
		if rng.Intn(2) == 0 {
			return
		}
		fmt.Fprintf(&b, ":: %s\n", title)
		for range 1 + rng.Intn(3) {
			b.WriteString(line() + "\n")
		}
		b.WriteString("\n")
	}
	special("StoryInit", func() string {
		if rng.Intn(2) == 0 {
			return "<<set $x to 1>>"
		}
		return fmt.Sprintf("[[%s]]", name())
	})
	special("StoryEndings", func() string { return fmt.Sprintf("[[The end|%s]]", name()) })
	special("StoryCheckpoints", func() string { return fmt.Sprintf("[[Later|%s]]", name()) })
	special("StoryExtras", func() string { return fmt.Sprintf("[[Bob's day|%s]]", name()) })
	return b.String()
}
