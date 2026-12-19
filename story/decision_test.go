package story

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestPictureDecisionContinuesWithoutReplaying(t *testing.T) {
	s := parse(t, `:: Start
<<set $visits to $visits + 1; _count to 2>>
<<if _count is 2>>
<<choice [[Leave|End]]>>
<<picturerequest sample>>
_A picture for me?_
<<picturerequest sample>><<offerimg sample.png>>A picture.
<<picturedecision _received>>
<<if _received is 1>>
<<set $opened to _count>>
Thanks for the picture.
<<choice [[Reply|End]]>>
<<endif>>
<<endif>>
:: End
Done.
`)
	s.Picture = &Picture{Open: func(string) ([]byte, error) { return nil, nil }}
	for _, accept := range []bool{false, true} {
		v := Vars{}
		first, err := s.RenderInteractive(s.Passages[s.Start], v, Visits{}, "")
		if err != nil || first.Decision == nil || v["opened"] != nil || len(first.Choices) != 0 {
			t.Fatalf("render ran ahead of the decision: vars %v, %v", v, err)
		}
		// A process restart round trips the suspended branch, temporary
		// variables, and the choices that were already collected.
		encoded, err := json.Marshal(first.Decision)
		if err != nil {
			t.Fatal(err)
		}
		var saved PictureDecision
		if err := json.Unmarshal(encoded, &saved); err != nil {
			t.Fatal(err)
		}
		got, err := s.ResumePicture(s.Passages[s.Start], v, Visits{}, "", &saved, accept)
		if err != nil || Format(v["visits"]) != "1" {
			t.Fatalf("resume reran earlier commands: vars %v, %v", v, err)
		}
		choices := []string{"Leave"}
		var lines []string
		if accept {
			choices = append(choices, "Reply")
			lines = []string{"Thanks for the picture."}
		}
		if !slices.Equal(lines, got.Lines) || len(got.Choices) != len(choices) ||
			accept && Format(v["opened"]) != "2" || !accept && v["opened"] != nil {
			t.Fatalf("accept=%t: result %+v, vars %v", accept, got, v)
		}
		for i, name := range choices {
			if got.Choices[i].Text != name {
				t.Fatalf("choice %d: got %q, want %q", i, got.Choices[i].Text, name)
			}
		}
	}
}
