package story

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
)

// TestImgLines: <<img NAME>> shows the package's picture NAME on its
// line, the rest of the line its caption, in its speaker's name; a line
// with only the picture is kept, its text empty. With no picture rule
// that opens files, the macro is dropped and its line is plain text.
func TestImgLines(t *testing.T) {
	src := `:: StorySpeakers
alice: Alice

:: Start
Hi.
<alice><<img gate.png>>The gate is open.</alice>
<<img "far field.png">>
<<if $x is 1>><<img hidden.png>>Never.<<endif>>
Bye.
`
	s := parse(t, src)
	if got := s.Imgs(); !slices.Equal(got, []string{"far field.png", "gate.png", "hidden.png"}) {
		t.Errorf("imgs %q", got)
	}
	open := func(name string) ([]byte, error) { return nil, errors.New("not read here") }
	s.Picture = &Picture{Open: open}
	r := render(t, s, "Start", Vars{})
	want := []string{"Hi.", "**Alice:** The gate is open.", "", "Bye."}
	if !slices.Equal(r.Lines, want) || len(r.Pictures) != 2 || r.Pictures[1] != "gate.png" || r.Pictures[2] != "far field.png" {
		t.Errorf("lines %q, pictures %v", r.Lines, r.Pictures)
	}
	if r.Speaker != "" {
		t.Errorf("speaker %q", r.Speaker)
	}

	plain := parse(t, src)
	r = render(t, plain, "Start", Vars{})
	if !slices.Equal(r.Lines, []string{"Hi.", "**Alice:** The gate is open.", "Bye."}) || r.Pictures != nil {
		t.Errorf("no package: lines %q, pictures %v", r.Lines, r.Pictures)
	}
	plain.Picture = &Picture{Marker: "showpic"} // a picture rule that opens nothing
	if r = render(t, plain, "Start", Vars{}); r.Pictures != nil || len(r.Lines) != 3 {
		t.Errorf("no Open: lines %q, pictures %v", r.Lines, r.Pictures)
	}
}

// TestImgWithMarker: <<img>> pictures keep their lines' places when a
// marker's picture line with no text, none chosen, is left out.
func TestImgWithMarker(t *testing.T) {
	s := parse(t, ":: Start\nshowpic\nHi.\n<<img a.png>>Look.\n")
	s.Picture = &Picture{Marker: "showpic", Open: func(string) ([]byte, error) { return nil, nil }}
	r := render(t, s, "Start", Vars{})
	if !slices.Equal(r.Lines, []string{"Hi.", "Look."}) || len(r.Pictures) != 1 || r.Pictures[1] != "a.png" {
		t.Errorf("lines %q, pictures %v", r.Lines, r.Pictures)
	}
}

// TestImgName: a name with no space, or any in double quotes.
func TestImgName(t *testing.T) {
	for arg, want := range map[string]string{
		" a.png ":          "a.png",
		`"two words.png"`:  "two words.png",
		"two words.png":    "",
		`"unclosed.png`:    "",
		"":                 "",
		"sprite:level1:42": "sprite:level1:42",
	} {
		if got := imgName(arg); got != want {
			t.Errorf("imgName(%q) = %q, want %q", arg, got, want)
		}
	}
	s := parse(t, ":: Start\n<<img two words>>Hi.\n")
	if got := strings.Join(Check(s), "\n"); !strings.Contains(got, "an <<img>> that names no picture") {
		t.Errorf("check: %s", got)
	}
}

// TestMarkerShift: a marker's picture line left out moves the voices
// and countdown ticks after it up with their lines.
func TestMarkerShift(t *testing.T) {
	s := parse(t, ":: Start\nshowpic\n<<countdown 1000>>\n<<d bob>>Hello.<<endd>>\n")
	s.Voices = &Voices{}
	s.Picture = &Picture{Marker: "showpic"}
	r := render(t, s, "Start", Vars{})
	if n := len(r.Lines); n == 0 || !slices.Equal(r.Ticks, seq(n-1)) || !maps.Equal(r.Voices, map[int]string{n - 1: "bob"}) {
		t.Errorf("lines %q, ticks %v, voices %v", r.Lines, r.Ticks, r.Voices)
	}
}

// seq is 0 to n-1.
func seq(n int) []int {
	var out []int
	for k := range n {
		out = append(out, k)
	}
	return out
}
