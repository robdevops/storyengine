package story

import (
	"reflect"
	"testing"
)

// Text that is wholly a number is compared with a number as one, as in
// Twine; any other pair as before, and + still joins text.
func TestNumberText(t *testing.T) {
	v := Vars{"ten": "10", "five": "5", "name": "Alice", "n": 9.0, "none": ""}
	for cond, want := range map[string]bool{
		"$ten gt 9": true, "$ten gt $n": true, "$n lt $ten": true, "$ten gte 10": true, "$ten lte 10": true, "$ten lt 9": false,
		"$ten is 10": true, "10 == $ten": true, "$ten isnot 10": false, `"10.0" is 10`: true, `" 10 " is 10`: true, `"-1" lt 0`: true, `"1e1" is 10`: true,
		`$ten gt "9"`: false, `$ten gt $five`: false, `"10.0" is $ten`: false, `$ten is "10"`: true, // text and text
		"$name gt 9": true, "$name is 0": false, "$none is 0": false, `"0x10" is 16`: false, `"NaN" is 0`: false, `"Infinity" gt 9`: true, `"10 keys" is 10`: false,
		"[1] is 1": false, "$ten + 1 is 101": true, `$ten + 1 is "101"`: true, "$unset is 0": true,
	} {
		c, err := ParseCond(cond)
		if err != nil {
			t.Fatal(cond, err)
		}
		if got := c.True(v); got != want {
			t.Errorf("%s: %v, want %v", cond, got, want)
		}
	}
}

// Text that names no number a story can hold counts as 0, and so does a
// sum past the largest: JSON, which saves are, has neither.
func TestNumberFinite(t *testing.T) {
	for set, want := range map[string]any{
		`$x = "12" - 7`: 5.0, `$x = "inf" - 7`: -7.0, `$x = "nan" * 7`: 0.0, `$x = "Infinity" - 7`: -7.0, `$x = "1e999" - 7`: -7.0,
		`$x = $big * $big`: 0.0, `$x *= $big`: 0.0, `$x -= 0 - $big`: 2e300, `$x = [$big * $big]`: []any{0.0},
	} {
		s, err := ParseSet(set)
		if err != nil {
			t.Fatal(set, err)
		}
		v := Vars{"big": 1e300, "x": 1e300}
		if s[0].Apply(v); !reflect.DeepEqual(v["x"], want) {
			t.Errorf("%s: %v, want %v", set, v["x"], want)
		}
	}
}
