package chatvm_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/chatvm/chatvmtest"
)

// TestRefHash: H is SHA-256 over each item's byte length, a colon and
// its bytes.
func TestRefHash(t *testing.T) {
	sum := func(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
	for _, c := range []struct {
		items []string
		want  string
	}{
		{nil, sum("")},
		{[]string{"ab"}, sum("2:ab")},
		{[]string{"", "é\tx"}, sum("0:4:é\tx")},
	} {
		if got := refHash(c.items); got != c.want {
			t.Errorf("H(%q) = %s, want %s", c.items, got, c.want)
		}
	}
}

// TestRefRNG: the seeded choices are splitmix64's.
func TestRefRNG(t *testing.T) {
	r := splitmix{0}
	if got := r.next(); got != 0xE220A8397B1DCDAF {
		t.Errorf("first of seed 0: %#x", got)
	}
	if got := r.next(); got != 0x6E789E6AA1B965F4 {
		t.Errorf("second of seed 0: %#x", got)
	}
}

// TestRefParse: choice lines as the driver reads them.
func TestRefParse(t *testing.T) {
	s, err := parseRefLine("ch=2-3 seed=4-6 name=Bob%20B screen=%20bob%20 icons=k,3 flags=2:1,1:3 level=1 icon0=1:2 label=x", 7, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(s) != 3 || s[0].seed != 4 || s[2].seed != 6 || s[0].first != 2 || s[0].last != 3 || s[0].line != 7 {
		t.Fatalf("%+v", s)
	}
	if s[1].name != "Bob B" || s[1].screen != "bob" || s[1].icons[2] != 3 || len(s[1].flags) != 2 || s[1].level != 1 || s[1].icon0 != [2]int{1, 2} || s[1].label != "x" {
		t.Errorf("%+v", s[1])
	}
	s, err = parseRefLine("ch=all answers=1,3", 1, 5)
	if err != nil || len(s) != 1 || s[0].last != refAll || len(s[0].answers) != 2 {
		t.Errorf("%+v %v", s, err)
	}
	for _, bad := range []string{
		"ch=1", "seed=1 answers=1", "seed=1 seed=2", "ch=2-1 seed=1", "answers=1 icons=r", "seed=2-1",
		"seed=1 answers=4", "seed=1 name=", "seed=1 name=Alice%20Alice%20A", "seed=1 icons=13", "seed=1 flags=1:1,1:2",
		"seed=1 icon0=0:1", "seed=1 colour=red", "seed=1 x", "ch=1-2-3 seed=1",
	} {
		if _, err := parseRefLine(bad, 1, 5); err == nil {
			t.Errorf("%q: no error", bad)
		}
	}
	// the driver's .NET readings: numbers with one sign and blanks
	// around, escapes kept when they aren't %XX of valid UTF-8, tokens
	// split on spaces only, and an icons list no longer than the game
	for _, c := range []struct{ text, want string }{
		{"seed=-1", "not a number"},
		{"seed=18446744073709551616", "not a number"},
		{"seed=1-", "not a number"},
		{"seed=-0", "not a number"},
		{"seed=--0", "range is A-B"},
		{"seed=+-3", "not a number"},
		{"seed=++3", "not a number"},
		{"seed=1 flags=99", "flag is idx:value"},
		{"seed=1\tch=2", "not a number"},
		{"seed=1 icons=k,k,k", "icons list longer than the chapters"},
	} {
		if _, err := parseRefLine(c.text, 1, 2); err == nil || err.Error() != c.want {
			t.Errorf("%q: %v, want %s", c.text, err, c.want)
		}
	}
	for _, c := range []struct {
		text       string
		seed       uint64
		first      int
		name, scrn string
	}{
		{"seed=+3", 3, 1, "Alice", "alice"},
		{"seed=0-+0", 0, 1, "Alice", "alice"},
		{"ch=\t2  seed=5\t name=%zz screen=%FF", 5, 2, "%zz", "%FF"},
		{"seed=1 name=B%C3%A9%FFb screen=%E2%82%2", 1, 1, "Bé%FFb", "%E2%82%2"},
		{"seed=1 name=%e2%82%ac%41 screen=%85x", 1, 1, "€A", "%85x"},
		{"seed=1 name=%ED%A0%80 screen=%C3", 1, 1, "%ED%A0%80", "%C3"},
	} {
		s, err := parseRefLine(c.text, 1, 2)
		if err != nil || len(s) != 1 || s[0].seed != c.seed || s[0].first != c.first || s[0].name != c.name || s[0].screen != c.scrn {
			t.Errorf("%q: %+v %v", c.text, s, err)
		}
	}
}

// TestRefJSON: the driver's quoting.
func TestRefJSON(t *testing.T) {
	if got := refJSON("a\"b\\c\td<é>"); got != `"a\"b\\c\u0009d<é>"` {
		t.Errorf("%s", got)
	}
}

// TestRefRun: runs of the invented game, as the driver prints them: a
// seeded run's answers replay it, the name the run sets is the one the
// game reads, and a run out of answers says so.
func TestRefRun(t *testing.T) {
	g := chatvmtest.Build(t, chatvmtest.Options{}).G
	k, err := findRefKeys(g)
	if err != nil {
		t.Fatal(err)
	}
	if k.name != "name" || k.screen != "" || k.icon != "" || len(k.flags) != 0 {
		t.Fatalf("keys %+v", k)
	}
	type line struct {
		Status     string `json:"status"`
		Hash       string `json:"hash"`
		THash      string `json:"thash"`
		Prefs      string `json:"prefs"`
		Events     int    `json:"events"`
		Answers    string `json:"answers"`
		Icons      string `json:"icons"`
		Unused     *int   `json:"unused_answers"`
		Counts     map[string]int
		PerChapter []struct {
			Ch     int    `json:"ch"`
			Hash   string `json:"hash"`
			Events int    `json:"events"`
			Ended  bool   `json:"ended"`
		} `json:"per_chapter"`
	}
	run := func(text string) (line, string) {
		t.Helper()
		specs, err := parseRefLine(text, 1, len(g.Story()))
		if err != nil || len(specs) != 1 {
			t.Fatalf("%q: %v", text, err)
		}
		out := refRun(g, k, specs[0])
		var l line
		if err := json.Unmarshal([]byte(out), &l); err != nil {
			t.Fatalf("%q: %v", text, err)
		}
		return l, out
	}
	n := len(g.Story())
	for _, seed := range []string{"1", "2", "3"} {
		l, out := run("ch=all seed=" + seed)
		if l.Status != "end" || len(l.PerChapter) != n || l.Counts["chapter"] != n || l.Counts["icon"] != n || l.Icons != strings.TrimSuffix(strings.Repeat("k,", n), ",") {
			t.Fatalf("seed %s: %s", seed, out)
		}
		for i, c := range l.PerChapter {
			if c.Ch != i+1 || !c.Ended {
				t.Errorf("seed %s, chapter %d: %+v", seed, i+1, c)
			}
		}
		again, _ := run("ch=all answers=" + l.Answers)
		if again.Hash != l.Hash || again.THash != l.THash || again.Prefs != l.Prefs || again.Unused == nil || *again.Unused != 0 {
			t.Errorf("seed %s replayed: %+v, want %+v", seed, again, l)
		}
		if _, out2 := run("ch=all seed=" + seed); out2 != out {
			t.Errorf("seed %s: two runs differ", seed)
		}
		bob, _ := run("ch=all seed=" + seed + " name=Bob")
		if bob.Hash == l.Hash || bob.Prefs == l.Prefs {
			t.Errorf("seed %s: the name changes nothing", seed)
		}
	}
	if l, out := run("ch=all answers="); l.Status != "answers" || l.Answers != "" || strings.Contains(out, `"why"`) {
		t.Errorf("no answers: %s", out)
	}
	if _, out := run("ch=9 seed=1"); !strings.Contains(out, `"status":"badline"`) {
		t.Errorf("chapter 9: %s", out)
	}
}
