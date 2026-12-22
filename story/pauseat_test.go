package story

import (
	"math/rand"
	"strings"
	"testing"
)

// pauseAtAll is pauseAt as it was, walking every match with no
// pre-check: pauseAt must find the same pause in every body.
func pauseAtAll(body string) (at, end int, inside string, ok bool) {
	depth, silent := 0, 0
	for _, m := range macroOrLink.FindAllStringSubmatchIndex(body, -1) {
		switch {
		case m[2] >= 0:
			switch name, _ := macroName(body[m[2]:m[3]]); name {
			case "if":
				depth++
			case "endif":
				depth = max(depth-1, 0)
			case "silently":
				silent++
			case "endsilently":
				silent = max(silent-1, 0)
			}
		case m[4] >= 0 && depth == 0 && silent == 0:
			in := body[m[4]:m[5]]
			if strings.Contains(in, "[[") || strings.Contains(in, "|") || strings.Contains(in, "->") || strings.Contains(in, "<-") {
				continue
			}
			text, _, _ := strings.Cut(in, "^")
			if _, delay, _ := delayLink(text); delay {
				return m[0], m[1], in, true
			}
		}
	}
	return 0, 0, "", false
}

func TestPauseAt(t *testing.T) {
	for _, c := range []struct {
		body, inside string
	}{
		{"Alice waves.", ""},
		{"Alice waves.\n[[Bob]]", ""},
		{"Alice waits.\n[[delay 2m]]\nBob", "delay 2m"},
		{"[[  DeLaY 1h ]]", "  DeLaY 1h "},
		{"[[DELAY 5s^Bob is busy]]", "DELAY 5s^Bob is busy"},
		{"[[Delay the launch]]", ""},
		{"[[delayed]]", ""},
		{"[[delay 2m|Bob]]", ""},
		{"[[delay 2m->Bob]]", ""},
		{"<<if $a>>[[delay 1m]]<<endif>>[[delay 2m]]", "delay 2m"},
		{"<<silently>>[[delay 1m]]<</silently>>", ""},
		{"<<set $d to \"delay\">>[[Bob]]", ""},
		{"[[Alice]] then [[Bob]] and [[delay 3m]] and [[delay 4m]]", "delay 3m"},
		{"\x02[[delay 1m]]\x03", ""},
		{"<<choice [[delay 1m]]>>", ""},
		{"[[delay\n1m]]", ""},
		{"[[\u00a0 delay 1m\u3000]]", "\u00a0 delay 1m\u3000"},
		{"[[[delay 1m]]", ""},
		{"Bob's delay: [[Alice]]", ""},
	} {
		at, end, inside, ok := pauseAt(c.body)
		wat, wend, winside, wok := pauseAtAll(c.body)
		if at != wat || end != wend || inside != winside || ok != wok {
			t.Errorf("pauseAt(%q) = %d %d %q %v, want %d %d %q %v", c.body, at, end, inside, ok, wat, wend, winside, wok)
		}
		if inside != c.inside || ok != (c.inside != "") {
			t.Errorf("pauseAt(%q) = %q %v, want %q", c.body, inside, ok, c.inside)
		}
	}
}

// TestPauseAtSame checks pauseAt against the full walk on bodies made at
// random from the pieces a pause hangs on.
func TestPauseAtSame(t *testing.T) {
	bits := []string{"[[", "]]", "<<", ">>", "if $a", "endif", "/if", "silently", "/silently",
		"delay", "DELAY", "Delay", "dElAy", " ", "\n", "|", "->", "<-", "^", "1m", "2h", "x",
		"Alice", "Bob", "\x02", "\x03", "choice ", "\xff", "é",
		"[[delay 1m]]", "[[ Delay 2h^Bob]]", "[[[", "\t", "\u00a0", "\u3000", "\u0130", "\u212a", "<<if $a>>", "<<endif>>", "<<silently>>", "<</silently>>"}
	r := rand.New(rand.NewSource(1))
	hits := 0
	for range 200000 {
		var b strings.Builder
		for range r.Intn(16) {
			b.WriteString(bits[r.Intn(len(bits))])
		}
		body := b.String()
		at, end, inside, ok := pauseAt(body)
		wat, wend, winside, wok := pauseAtAll(body)
		if at != wat || end != wend || inside != winside || ok != wok {
			t.Fatalf("pauseAt(%q) = %d %d %q %v, want %d %d %q %v", body, at, end, inside, ok, wat, wend, winside, wok)
		}
		if ok {
			hits++
		}
	}
	if hits == 0 {
		t.Fatal("no body had a pause")
	}
}

func TestMayPause(t *testing.T) {
	for s, want := range map[string]bool{
		"": false, "[[": false, "[[dela": false, "[[delay": true, "x[[DeLaY]]": true,
		"[[ \t\u00a0\u3000Delay": true, "[[[delay": true, "[[Bob]] delay": false,
		"delay [[Bob]]": false, "[[ d elay": false, "[[\xc4elay": false, "[[x]][[ delay": true,
	} {
		if got := mayPause(s); got != want {
			t.Errorf("mayPause(%q) = %v, want %v", s, got, want)
		}
	}
}
