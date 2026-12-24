package unity

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// PlayerSettings is what a build's settings say of its app: who made it,
// its name, and its version, "" where that isn't certain.
type PlayerSettings struct{ Company, Product, Version string }

// Where PlayerSettings has its strings, by the type trees of the player
// builds of Unity 2017.1 to 6000.1. All have the same fields up to the
// logos of the splash screen: the company's name after playerHead bytes,
// the product's, playerSplash bytes, and the logos, of playerLogo bytes
// each. After them the fields differ from one patch release to the next,
// but the category for the Mac App Store, which a new project has as
// "public.app-category.games", is always the string before the version,
// between playerGapMin and playerGapMax bytes before it, or, from late
// releases of 2022.3 on, before the versions for visionOS and tvOS, which
// are just before it.
const (
	playerHead     = 36
	playerSplash   = 104
	playerLogo     = 16
	playerGapMin   = 84
	playerGapMax   = 144
	playerCategory = "public.app-category."
	maxPlayerName  = 255
	maxPlayerVer   = 32
)

// playerVersion is what a version number looks like: 1, 1.0.2b, v2.1-beta.
var playerVersion = regexp.MustCompile(`^v?[0-9][0-9A-Za-z._+-]*$`)

// PlayerSettings reads a build's PlayerSettings: an error unless its
// company and product are both where every version of Unity read here has
// them. Its version is left out unless exactly one string can be it.
func (f *SFile) PlayerSettings(o Object) (PlayerSettings, error) {
	var ps PlayerSettings
	err := f.read(o, ClassPlayerSettings, func(c *cursor) {
		c.skip(playerHead)
		ps.Company, ps.Product = c.plain(maxPlayerName), c.plain(maxPlayerName)
		if c.err == nil && (strings.TrimSpace(ps.Company) == "" || strings.TrimSpace(ps.Product) == "") {
			c.err = fmt.Errorf("%w: player settings with no company or product", ErrFormat)
		}
		if c.err != nil {
			return
		}
		rest := &cursor{b: c.b, p: c.p, order: c.order} // whose errors only leave out the version
		rest.skip(playerSplash)
		rest.skip(playerLogo * rest.count(playerLogo))
		if rest.err == nil {
			ps.Version = playerVersionAfter(rest)
		}
	})
	if err != nil {
		return PlayerSettings{}, err
	}
	return ps, nil
}

// playerVersionAfter is the app's version in the player settings whose
// fields after the splash screen's logos start at c; "" unless certain.
func playerVersionAfter(c *cursor) string {
	at := func(p, limit int) (string, int) { // the string at p, and where it ends
		s := &cursor{b: c.b, p: p, order: c.order}
		text := s.plain(limit)
		if s.err != nil {
			return "", p
		}
		return text, s.p
	}
	end := 0 // of the category
	for p := c.p; p+4 <= len(c.b); p += 4 {
		if s, e := at(p, maxPlayerName); strings.HasPrefix(s, playerCategory) {
			if end != 0 {
				return ""
			}
			end = e
		}
	}
	if end == 0 {
		return ""
	}
	// The strings that look like versions, one after another.
	var run []string
	next := 0
	for p := end + playerGapMin; p <= end+playerGapMax || len(run) > 0 && p == next; {
		s, e := at(p, maxPlayerVer)
		if !playerVersion.MatchString(s) {
			p += 4
			continue
		}
		if len(run) > 0 && p != next {
			return ""
		}
		run, next, p = append(run, s), e, e
	}
	if len(run) != 1 && len(run) != 3 { // 3: visionOS's, tvOS's and the app's
		return ""
	}
	return run[len(run)-1]
}

// plain reads a string of at most limit bytes that is text: UTF-8 with no
// control characters, and zeros up to the next multiple of 4.
func (c *cursor) plain(limit int) string {
	n := c.count(1)
	b := c.take(n)
	from := c.p
	c.align()
	if c.err != nil {
		return ""
	}
	s := string(b)
	if n > limit || !utf8.ValidString(s) || strings.ContainsFunc(s, unicode.IsControl) || strings.Trim(string(c.b[from:c.p]), "\x00") != "" {
		c.err = ErrFormat
		return ""
	}
	return s
}

// PlayerSettings is the build's player settings, an error if it has none
// or more than one, or they can't be read for certain.
func (b *Build) PlayerSettings() (PlayerSettings, error) {
	f, err := b.File("globalgamemanagers")
	if err != nil {
		return PlayerSettings{}, err
	}
	var found []Object
	for _, o := range f.objects {
		if o.ClassID == ClassPlayerSettings {
			found = append(found, o)
		}
	}
	if len(found) != 1 {
		return PlayerSettings{}, fmt.Errorf("%w: %d player settings", ErrFormat, len(found))
	}
	return f.PlayerSettings(found[0])
}
