package main

import (
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/dex/dextest"
)

// TestAppCodeLibrary: readAppCode reads the code of an app's own
// classes, but none of a library's, however like a story's rules its
// code is; a namespace that only starts like a library's is the app's.
func TestAppCodeLibrary(t *testing.T) {
	code := func(cls string) appCode {
		var f dextest.File
		f.Code(cls+"Busy;", "run", choiceCode(&f, "$met", "1", "story_alice_is_busy", "story_bob_is_busy", false, false)...)
		f.Code(cls+"Rewind;", "run", dialogCode(&f, "dialog_rewind_start", "dialog_rewind_gate_day2")...)
		f.Code(cls+"Reset;", "run", resetCode(&f, "", "", "Gate")...)
		return readAppCode([][]byte{f.Bytes()})
	}
	for _, cls := range []string{"Lgarden/", "Lcom/garden/", "Landroidgarden/", "Lcom/googlegarden/", "Lkotlinish/",
		"Lrxgarden/", "Lcom/tunes/", "Lcom/fusegarden/", "Lde/garden/", "Lcom/upsightly/"} {
		if c := code(cls); len(c.choices) != 1 || len(c.dialogs) != 1 || len(c.resets) != 1 || len(c.consts) == 0 {
			t.Errorf("%s: %d choices, %d dialogs, %d resets, %d strings, want 1, 1, 1 and some", cls, len(c.choices), len(c.dialogs), len(c.resets), len(c.consts))
		}
	}
	for _, cls := range []string{"Landroid/garden/", "Landroidx/garden/", "Lkotlin/garden/", "Lcom/google/garden/", "Lorg/apache/garden/",
		"Lrx/garden/", "Lcom/upsight/garden/", "Lcom/tune/garden/", "Lde/greenrobot/garden/", "Lcom/fuse/garden/"} {
		if c := code(cls); len(c.choices)+len(c.dialogs)+len(c.resets)+len(c.consts) != 0 {
			t.Errorf("%s: %d choices, %d dialogs, %d resets, %d strings, want none", cls, len(c.choices), len(c.dialogs), len(c.resets), len(c.consts))
		}
	}
}

// TestIsJoined: isJoined, which passes over strings that can't match
// before running joinedRE, says what joinedRE says, for each string.
func TestIsJoined(t *testing.T) {
	ss := []string{"", "Alice", `[[Alice]]|[[Bob]]`, `\[\[.*\]\]`,
		`\[\[.*\]\].*\|.*\[\[.*\]\]`, `(?s)\[\[(.*?)\]\]\s*\|\s*\[\[(.*?)\]\]`,
		`\|\[\[Alice\]\]`, `\[\[Alice\]\]\|`, `\[\[A\]\]\n\|\n\[\[B\]\]`, `\]\]\|\[\[`}
	for _, a := range ss {
		for _, b := range ss {
			s := a + b
			if got, want := isJoined(s), joinedRE.MatchString(s); got != want {
				t.Errorf("isJoined(%q) = %v, want %v", s, got, want)
			}
		}
	}
	if !isJoined(`\[\[(.+)\]\]\|\[\[(.+)\]\]`) || isJoined(strings.Repeat("[[Alice]]|", 3)) {
		t.Error("isJoined: wrong on the app's expression or a story's links")
	}
}
