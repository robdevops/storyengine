package story

import "testing"

// TestJoinSentences: lines join with a period only where a line ends
// in no mark of its own; a comma, colon, semicolon or dash is kept as
// written.
func TestJoinSentences(t *testing.T) {
	for _, c := range []struct {
		lines []string
		want  string
	}{
		{[]string{"Hi Bob", "Ready?"}, "Hi Bob. Ready?"},
		{[]string{"Hi Bob!", "Ready?"}, "Hi Bob! Ready?"},
		{[]string{"Well,", "maybe"}, "Well, maybe"},
		{[]string{"Listen:", "now"}, "Listen: now"},
		{[]string{"Wait;", "no"}, "Wait; no"},
		{[]string{"So -", "fine"}, "So - fine"},
		{[]string{"So —", "fine"}, "So — fine"},
		{[]string{"He said \"hi,\"", "then left"}, "He said \"hi,\" then left"},
	} {
		if got := JoinSentences(c.lines); got != c.want {
			t.Errorf("JoinSentences(%q) = %q, want %q", c.lines, got, c.want)
		}
	}
}
