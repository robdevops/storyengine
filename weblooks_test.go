package main

import (
	"math"
	"os"
	"slices"
	"strings"
	"testing"
)

// TestWebLooks checks each of the chat player's own looks: it has every
// colour the first has, light and dark, words that can be read on what is
// behind them, and its name in the docs.
func TestWebLooks(t *testing.T) {
	type look struct {
		Name string `json:"name"`

		L map[string]string `json:"light"`
		D map[string]string `json:"dark"`
	}
	var got map[string]look
	webParts(t, []string{"const LOOKS = "}, `console.log(JSON.stringify(LOOKS));`, &got)
	doc, err := os.ReadFile("docs/FORMAT.md")
	if err != nil {
		t.Fatal(err)
	}
	_, row, _ := strings.Cut(string(doc), "| `look` |")
	row, _, _ = strings.Cut(row, "\n")
	lum := func(c string) float64 {
		var v [3]float64
		for i := range v {
			n := 0
			for _, r := range c[1+2*i : 3+2*i] {
				n = n*16 + strings.IndexRune("0123456789abcdef", r)
			}
			if v[i] = float64(n) / 255; v[i] <= 0.03928 {
				v[i] /= 12.92
			} else {
				v[i] = math.Pow((v[i]+0.055)/1.055, 2.4)
			}
		}
		return 0.2126*v[0] + 0.7152*v[1] + 0.0722*v[2]
	}
	pairs := [][2]string{{"text", "background"}, {"text", "panel"}, {"text", "button"}, {"muted", "background"}, {"muted", "panel"}, {"bubbleText", "bubble"}, {"mineText", "mine"}, {"accentText", "accent"}, {"active", "panel"}, {"active", "button"}, {"waitText", "wait"}}
	def := got["default"]
	if len(got) < 2 || len(def.L) == 0 {
		t.Fatalf("%d looks", len(got))
	}
	for id, l := range got {
		if !strings.Contains(row, "`"+id+"`") {
			t.Errorf("%s isn't in the docs' list of looks", id)
		}
		for mode, c := range map[string]map[string]string{"light": l.L, "dark": l.D} {
			var miss []string
			for k := range def.L {
				if len(c[k]) != 7 {
					miss = append(miss, k)
				}
			}
			if slices.Sort(miss); len(miss) > 0 {
				t.Errorf("%s %s: no colour for %v", id, mode, miss)
				continue
			}
			for _, p := range pairs {
				a, b := lum(c[p[0]]), lum(c[p[1]])
				if r := (max(a, b) + 0.05) / (min(a, b) + 0.05); r < 4.5 {
					t.Errorf("%s %s: %s on %s has a contrast of %.2f, less than 4.5", id, mode, p[0], p[1], r)
				}
			}
		}
	}
}
