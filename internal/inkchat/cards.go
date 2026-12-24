package inkchat

import (
	"cmp"
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"
)

// cardBeat is the pause before a card of the app's, before the date line
// after it, and before the date line of a new day: the engine's own
// choice, long enough to be seen as a break in the chat.
const cardBeat = 7 * time.Second

// Card is one screen the app shows between its parts, as the chat posts
// it: its text, its picture (an entry, or a composite), or both.
type Card struct {
	Text    string `json:"text,omitempty"`
	Picture string `json:"picture,omitempty"`
}

// The words a strings table's keys and the package's textures name the
// app's own screens by.
const (
	keyCredits      = "credits"       // the text naming who made the app
	keyDistribution = "-distribution" // the end of the key of the words before a publisher's logo
	keyIntro        = "intro"         // the start of that key, for the screen before the story
	picDisclaimer   = "disclaimer"
	picTitle        = "title"
	picLogo         = "logo_"
)

// monthNames is the twelve texts of the one family of keys PREFIX01 to
// PREFIX12 of a strings table, by month; nil if it has none, or several.
func monthNames(strs map[string]string) []string {
	var found []string
	for k := range strs {
		p, ok := strings.CutSuffix(k, "12")
		if !ok || !strings.Contains(strings.ToLower(p), "month") {
			continue
		}
		var names []string
		for m := 1; m <= 12; m++ {
			if v := strings.Map(halfWidth, strings.TrimSpace(strs[p+fmt.Sprintf("%02d", m)])); v != "" && !strings.ContainsAny(v, "\r\n") {
				names = append(names, v)
			}
		}
		if len(names) != 12 {
			continue
		}
		if found != nil {
			return nil
		}
		found = names
	}
	return found
}

// fullZero is the full-width digit nought.
const fullZero = 0xff10

// halfWidth is r, a full-width digit as the plain one, to go with the
// day's and the year's.
func halfWidth(r rune) rune {
	if r >= fullZero && r < fullZero+10 {
		return '0' + r - fullZero
	}
	return r
}

// cardsOf is the cards before each of n parts, prologues of them having
// no choice, in the order the app shows them: a notice before the
// first part; who made the app before the second; who published and
// supported it, then the title, before the last. A screen the package
// doesn't have, or has more than one of, is left out. looked is every
// texture that choice was made from, used or not: a copy of the package
// with them has the same cards.
func cardsOf(opt Options, n int) (out [][]Card, looked []string) {
	out = make([][]Card, n)
	add := func(part int, c Card) {
		if c.Text != "" || c.Picture != "" {
			out[part] = append(out[part], c)
		}
	}
	// The screens' pictures: a texture named by what it is and, last, by
	// the story's language.
	screen := func(word string) (PictureEntry, bool) {
		var found []PictureEntry
		for b, es := range opt.Pictures {
			if lang := cmp.Or(opt.Assets, opt.Lang); lang != "" && strings.Contains(b, word) && strings.HasSuffix(b, "_"+lang) {
				found = append(found, es...)
			}
		}
		for _, e := range found {
			looked = append(looked, e.Path)
		}
		if len(found) != 1 {
			return PictureEntry{}, false
		}
		return found[0], true
	}
	notice, _ := screen(picDisclaimer)
	title, hasTitle := screen(picTitle)
	if !hasTitle {
		// With no title screen in the story's language, its cards are not
		// known to be shown before the story at all.
		return nil, sortedSet(looked)
	}
	add(0, Card{Picture: notice.Path})
	last := n - 1

	var lines []string
	for _, l := range strings.Split(strings.ReplaceAll(opt.Strings[keyCredits], "\r", ""), "\n") {
		if l = Clean(l); l != "" {
			lines = append(lines, l)
		}
	}
	if len(lines) > 0 {
		add(min(1, last), Card{Text: lines[0]})
	}
	who, logos := publisher(opt.Pictures, title.Folder, opt.Strings[keyCredits])
	under, unders := titlePicture(opt, title)
	looked = append(append(looked, logos...), unders...)
	if by := Clean(opt.Strings[keyIntro+keyDistribution]); by != "" && who != "" {
		add(last, Card{Text: by + " " + who})
	}
	if len(lines) > 1 {
		add(last, Card{Text: strings.Join(lines[1:], " ")})
	}
	add(last, Card{Text: opt.Title, Picture: under})
	return out, sortedSet(looked)
}

// sortedSet is s in order, each once.
func sortedSet(s []string) []string {
	slices.Sort(s)
	return slices.Compact(s)
}

// publisher is NAME, where one texture LOGO_NAME alone in folder has a name
// that credits lacks: "" if none has, or several; logos is every such
// one.
func publisher(x PictureIndex, folder, credits string) (who string, logos []string) {
	for b, es := range x {
		if !strings.HasPrefix(b, picLogo) || strings.Contains(strings.ToLower(credits), b[len(picLogo):]) {
			continue
		}
		for _, e := range es {
			if e.Folder != folder {
				continue
			}
			logos = append(logos, e.Path)
			f := path.Base(e.Path)
			who = strings.TrimSuffix(f, path.Ext(f))[len(picLogo):]
		}
	}
	if len(logos) != 1 {
		who = ""
	}
	return who, logos
}

// titlePicture is the title screen's picture: title, its words, over the
// one other texture of its folder at least as large in both sides that
// no language names, if there is one with square sides of a power of two,
// the size a full screen's art is stored at; else title alone. unders is every such other one.
func titlePicture(opt Options, title PictureEntry) (pic string, unders []string) {
	for _, es := range opt.Pictures {
		for _, e := range es {
			if e.Folder != title.Folder || e.W != e.H || e.W < title.W || e.H < title.H || e.W&(e.W-1) != 0 {
				continue
			}
			if e.Path != title.Path {
				unders = append(unders, e.Path)
			}
		}
	}
	if len(unders) != 1 {
		return title.Path, unders
	}
	return unders[0] + " + " + title.Path, unders
}

// startDates is the date and time each of n parts starts at, in the order
// they play, from found, those the app's code holds: nil unless they
// are one for each part.
func startDates(found []time.Time, n int) []time.Time {
	ds := slices.Clone(found)
	slices.SortFunc(ds, time.Time.Compare)
	ds = slices.CompactFunc(ds, time.Time.Equal)
	if len(ds) != n {
		return nil
	}
	return ds
}

// dateLine is t as a line of the app's own, in the story's language with
// its month names: with the year if year.
func (h *Host) dateLine(t time.Time, year bool) string {
	d, m, y := strconv.Itoa(t.Day()), h.d.Months[int(t.Month())-1], ""
	if year {
		y = strconv.Itoa(t.Year())
	}
	clock := t.Format("15:04")
	lang, _, _ := strings.Cut(h.d.Lang, "-") // es-419 as es
	switch lang {
	case "ja", "zh":
		if y != "" {
			y += "年"
		}
		return "[" + y + m + d + "日 " + clock + "]"
	case "en":
		if y != "" {
			y = ", " + y
		}
		return "[" + upperFirst(m) + " " + d + y + ", " + t.Format("3:04 PM") + "]"
	case "de":
		d += "."
	case "fr":
		if t.Day() == 1 {
			d = "1er"
		}
	case "es", "pt":
		m = "de " + m
		if y != "" {
			y = "de " + y
		}
	}
	if y != "" {
		y = " " + y
	}
	return "[" + d + " " + m + y + ", " + clock + "]"
}

// upperFirst is s with its first letter a capital.
func upperFirst(s string) string {
	for i, r := range s {
		return strings.ToUpper(string(r)) + s[i+len(string(r)):]
	}
	return s
}

// dates is each part's start, nil when they are not known.
func (e *Engine) dates() []time.Time {
	if len(e.host.d.Dates) != len(e.parts) || len(e.host.d.Months) != 12 {
		return nil
	}
	return e.host.d.Dates
}

// clockBase is the date day 0 of the story clock is, and the time of day
// that is when the clock starts, from the first part that has one.
func (e *Engine) clockBase() (time.Time, bool) {
	if ds := e.dates(); ds != nil {
		if i := slices.Index(e.clocked, true); i >= 0 {
			return ds[i], true
		}
	}
	return time.Time{}, false
}

// dayLine is the line that says a new story day, day of the play, started
// at clock: its date and time, the year too if it is the play's first; or,
// with no dates known, its number, and the time if the story sets its
// clock. "" for the first day when no date is known.
func (e *Engine) dayLine(day int, c Clock) string {
	if base, ok := e.clockBase(); ok {
		y, mo, d := base.Date()
		at := time.Date(y, mo, d+c.Date(), 0, 0, 0, 0, time.UTC).Add(c.Since() % clockDay)
		return e.host.dateLine(at, day == 1)
	}
	if day < 2 {
		return ""
	}
	if e.k != longWaitFactor {
		return "[" + dayLabel(day) + "]"
	}
	t := c.Since() % clockDay
	return fmt.Sprintf("[%s, %02d:%02d]", dayLabel(day), int(t.Hours()), int(t.Minutes())%60)
}

// opening is what the app shows before part's first line: its cards,
// then, for a part with no clock, the date it starts on (one with a clock
// has it from the new-day rule).
func (e *Engine) opening(part int) (cards []Card, date string) {
	if part < len(e.host.d.Cards) {
		cards = e.host.d.Cards[part]
	}
	if ds := e.dates(); ds != nil && !e.clocked[part] {
		date = e.host.dateLine(ds[part], true)
	}
	return cards, date
}
