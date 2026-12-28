package story

import "testing"

// Each text, then as a button has it and as a line posted in
// italics as a whole does.
func TestChatStyles(t *testing.T) {
	for _, c := range [][3]string{
		{"**Run** *now*, _Bob_, ~~wait~~", "Run now, Bob, wait", "**Run** now, Bob, ~~wait~~"},
		{"__Run__ ***now***", "Run now", "__Run__ **now**"},
		{"2*3*4, snake_case_name, ~5 and ~6, * a *", "2*3*4, snake_case_name, ~5 and ~6, * a *", "2*3*4, snake_case_name, ~5 and ~6, * a *"},
		{"**open", "**open", "**open"},
		{"_a **b** c_", "a b c", "a **b** c"},
	} {
		if got := bare(c[0]); got != c[1] {
			t.Errorf("bare %q: %q, want %q", c[0], got, c[1])
		}
		if got := upright(c[0]); got != c[2] {
			t.Errorf("upright %q: %q, want %q", c[0], got, c[2])
		}
	}
}
