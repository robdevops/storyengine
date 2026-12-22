package main

import (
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
	for _, cls := range []string{"Lgarden/", "Lcom/garden/", "Landroidgarden/", "Lcom/googlegarden/", "Lkotlinish/"} {
		if c := code(cls); len(c.choices) != 1 || len(c.dialogs) != 1 || len(c.resets) != 1 || len(c.consts) == 0 {
			t.Errorf("%s: %d choices, %d dialogs, %d resets, %d strings, want 1, 1, 1 and some", cls, len(c.choices), len(c.dialogs), len(c.resets), len(c.consts))
		}
	}
	for _, cls := range []string{"Landroid/garden/", "Landroidx/garden/", "Lkotlin/garden/", "Lcom/google/garden/", "Lorg/apache/garden/"} {
		if c := code(cls); len(c.choices)+len(c.dialogs)+len(c.resets)+len(c.consts) != 0 {
			t.Errorf("%s: %d choices, %d dialogs, %d resets, %d strings, want none", cls, len(c.choices), len(c.dialogs), len(c.resets), len(c.consts))
		}
	}
}
