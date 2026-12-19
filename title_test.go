package main

import "testing"

func TestDisplayTitle(t *testing.T) {
	for input, want := range map[string]string{
		"alice and bob":                "Alice and Bob",
		"night at the gate: a new day": "Night at the Gate: A New Day",
		"alice’s letter to NASA":       "Alice’s Letter to NASA",
		"café and iPhone":              "Café and iPhone",
	} {
		if got := displayTitle(input); got != want {
			t.Errorf("displayTitle(%q) = %q, want %q", input, got, want)
		}
	}
}
