package inkchat

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/robdevops/storyengine/internal/ink"
	"github.com/robdevops/storyengine/story"
	"github.com/robdevops/storyengine/story/enginetest"
)

// screens is an engine of two prologues and the main fixture, in lang,
// whose package has the app's screens and, given dates, starts its parts
// on them.
func screens(t *testing.T, lang string, dates []time.Time) *Engine {
	t.Helper()
	strs := map[string]string{
		"credits":            "Made by Alice and Bob\n\nHelped by the Garden Fund\n",
		"intro-distribution": "handed out by",
	}
	for k, v := range setA.table() {
		strs[k] = v
	}
	for m := 1; m <= 12; m++ {
		strs[fmt.Sprintf("month-%02d", m)] = strings.ToLower(time.Month(m).String())
	}
	x := pictures()
	x.Add("app/front/notice_disclaimer_"+lang+".xnb", 90, 40)
	x.Add("app/front/title_words_"+lang+".xnb", 200, 100)
	x.Add("app/front/title_words_xx.xnb", 200, 100)
	x.Add("app/front/sky.xnb", 256, 256)
	x.Add("app/front/LOGO_Garden.xnb", 48, 32)
	x.Add("app/front/LOGO_Rose.xnb", 48, 32)
	opt := Options{Lang: lang, Strings: strs, Pictures: x, Voices: voices(), Title: "The Garden", Dates: dates}
	var parts []*ink.Program
	for _, tl := range []tale{prologue(setA, "Alice = Once"), prologue(setA, "Bob = Upon"), mainTale(setA)} {
		parts = append(parts, tl.load(t))
	}
	h, err := Learn(parts, opt)
	if err != nil {
		t.Fatal(err)
	}
	e, err := New(parts, h, opt)
	if err != nil {
		t.Fatal(err)
	}
	return withK(e, 3)
}

// partDates are the starts of three parts, in no order, one twice.
var partDates = []time.Time{
	time.Date(2031, 6, 14, 8, 40, 0, 0, time.UTC),
	time.Date(2020, 2, 28, 10, 32, 0, 0, time.UTC),
	time.Date(2020, 3, 1, 11, 7, 0, 0, time.UTC),
	time.Date(2020, 2, 28, 10, 32, 0, 0, time.UTC),
}

// TestCards: the app's screens and each part's date come before its
// first line, as the app's own lines, each after a pause; a new day's
// date before its first.
func TestCards(t *testing.T) {
	e := screens(t, "en", partDates)
	for _, v := range enginetest.Violations(e, enginetest.Options{Reset: func() { e.SetCache(cacheSize) }}) {
		t.Error(v)
	}
	ts := script(t, e, 0)
	first := ts[0]
	want := []string{
		"", "[February 28, 2020, 10:32 AM]", "Once",
		"Made by Alice and Bob", "[March 1, 2020, 11:07 AM]", "Upon",
		"handed out by Rose", "Helped by the Garden Fund", "The Garden", "[June 14, 2031, 8:40 AM]", "Morning Bob",
		"Late here", "[Alice is dozing]",
	}
	// The Rose's and the Garden's logos: credits names the garden only.
	if !slices.Equal(first.Lines, want) {
		t.Fatalf("the opening:\n%q\nwant\n%q", first.Lines, want)
	}
	for i, l := range first.Lines {
		own := i < 10 && l != "Once" && l != "Upon"
		if first.System[i] != own {
			t.Errorf("line %d, %q: the app's own %v", i, l, !own)
		}
		beat := time.Duration(0)
		if own && i > 0 {
			beat = cardBeat
		}
		if first.Beats[i] != beat {
			t.Errorf("line %d, %q: a pause of %v, not %v", i, l, first.Beats[i], beat)
		}
	}
	if first.Pictures[0] != "app/front/notice_disclaimer_en.xnb" || first.Pictures[8] != "app/front/sky.xnb + app/front/title_words_en.xnb" {
		t.Errorf("pictures %v", first.Pictures)
	}
	if first.Speaker == "" {
		t.Error("a screen took the last speaker's name off")
	}
	if day := ts[1]; day.Mark == nil || day.Mark.ID != story.EngineDay(2) || day.Lines[0] != "[June 15, 12:20 AM]" {
		t.Errorf("day 2: %+v", day)
	}
	pics, _ := e.Assets()
	for _, p := range []string{"app/front/notice_disclaimer_en.xnb", "app/front/sky.xnb", "app/front/title_words_en.xnb"} {
		if !slices.Contains(pics, p) || !slices.Contains(e.Consulted(), p) {
			t.Errorf("%s isn't among the story's pictures: %q", p, pics)
		}
	}
	if !slices.Contains(e.Consulted(), "app/front/LOGO_Rose.xnb") || slices.Contains(pics, "app/front/LOGO_Rose.xnb") {
		t.Error("the logo a name is from is a picture shown, or isn't one consulted")
	}

	// Too few dates for its parts, or none: only the days are numbered.
	for _, ds := range [][]time.Time{nil, partDates[:2]} {
		ts := script(t, screens(t, "en", ds))
		if slices.ContainsFunc(ts[0].Lines, func(l string) bool { return strings.HasPrefix(l, "[") && l != "[Alice is dozing]" }) {
			t.Errorf("a date from nowhere: %q", ts[0].Lines)
		}
		if ts[1].Lines[0] != "[Day 2, 00:20]" {
			t.Errorf("day 2: %q", ts[1].Lines)
		}
	}
}

func TestDateLine(t *testing.T) {
	at := time.Date(2020, 3, 1, 15, 4, 0, 0, time.UTC)
	for _, c := range []struct{ lang, year, short string }{
		{"en", "[March 1, 2020, 3:04 PM]", "[March 1, 3:04 PM]"},
		{"fr", "[1er march 2020, 15:04]", "[1er march, 15:04]"},
		{"de", "[1. march 2020, 15:04]", "[1. march, 15:04]"},
		{"es", "[1 de march de 2020, 15:04]", "[1 de march, 15:04]"},
		{"it", "[1 march 2020, 15:04]", "[1 march, 15:04]"},
	} {
		h := screens(t, c.lang, partDates).host
		if y, s := h.dateLine(at, true), h.dateLine(at, false); y != c.year || s != c.short {
			t.Errorf("%s: %q %q", c.lang, y, s)
		}
	}
	strs := map[string]string{}
	for m := 1; m <= 12; m++ {
		strs[fmt.Sprintf("month-%02d", m)] = strings.Map(func(r rune) rune { return r - '0' + fullZero }, fmt.Sprint(m)) + "月"
	}
	h := &Host{d: hostData{Lang: "ja", Months: monthNames(strs)}}
	if got := h.dateLine(at, true); got != "[2020年3月1日 15:04]" {
		t.Errorf("ja: %q", got)
	}
	delete(strs, "month-07")
	if monthNames(strs) != nil {
		t.Error("eleven months taken")
	}
}
