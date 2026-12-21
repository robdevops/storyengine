package unity

import (
	"strconv"
	"strings"
)

// Version is a Unity version's major number, the year from 2017 on,
// and its minor number: 2019.1 of "2019.1.0f2".
type Version struct{ Major, Minor int }

// ParseVersion is the version s gives, as a serialized file's header
// has it; false if s gives none, as a build made with its version
// stripped.
func ParseVersion(s string) (Version, bool) {
	major, rest, ok := strings.Cut(s, ".")
	if !ok {
		return Version{}, false
	}
	minor := rest
	if i := strings.IndexFunc(rest, func(r rune) bool { return r < '0' || r > '9' }); i >= 0 {
		minor = rest[:i]
	}
	a, err1 := strconv.Atoi(major)
	b, err2 := strconv.Atoi(minor)
	if err1 != nil || err2 != nil || a <= 0 || b < 0 {
		return Version{}, false
	}
	return Version{a, b}, true
}

// AtLeast reports whether v is w or later.
func (v Version) AtLeast(w Version) bool {
	return v.Major > w.Major || v.Major == w.Major && v.Minor >= w.Minor
}

func (v Version) String() string { return strconv.Itoa(v.Major) + "." + strconv.Itoa(v.Minor) }

// The versions in which the layouts of the objects read here changed.
var (
	Unity5_5    = Version{5, 5}
	Unity5_6    = Version{5, 6}
	Unity2017   = Version{2017, 1}
	Unity2017_3 = Version{2017, 3}
	Unity2018   = Version{2018, 1}
	Unity2018_2 = Version{2018, 2}
	Unity2019   = Version{2019, 1}
	Unity2019_3 = Version{2019, 3}
	Unity2020   = Version{2020, 1}
	Unity2020_2 = Version{2020, 2}
	Unity2021   = Version{2021, 1}
	Unity2022_2 = Version{2022, 2}
)
