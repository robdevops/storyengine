package main

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestUnityLangServerCache: the server reads a build made with IL2CPP
// as a story in each language, and after a restart takes them from the
// story cache, and its languages from the unity-langs memo, reading
// nothing of the build; the stories are the same.
func TestUnityLangServerCache(t *testing.T) {
	resetCanvasGames(t)
	r := newRig(t, nil)
	t.Cleanup(func() { setUnityLangDir("") })
	glueAPK(t, filepath.Join(r.dir, "stories"), "alice", glueLangs("en", "de"))
	restart := func(hit bool) map[string]string {
		t.Helper()
		canvasGames.Lock()
		canvasGames.m = map[string]*canvasGameEntry{}
		canvasGames.Unlock()
		before, logs := canvasBuilds.Load(), len(r.logs.String())
		r.restart(nil)
		if built := canvasBuilds.Load() != before; built == hit {
			t.Errorf("hit %v: built %v", hit, built)
		}
		_, line, ok := strings.Cut(r.logs.String()[logs:], "(2 stories) ")
		line, _, _ = strings.Cut(line, "\n")
		if !ok || strings.HasSuffix(line, " (cached)") != hit {
			t.Errorf("hit %v: %s", hit, r.logs.String()[logs:])
		}
		got := map[string]string{}
		for _, id := range []string{"alice_en", "alice_de"} {
			st := r.s.stories[id]
			if st == nil {
				t.Fatalf("hit %v: no %s: %v", hit, id, slices.Sorted(maps.Keys(r.s.stories)))
			}
			var b strings.Builder
			for _, name := range st.Order {
				b.WriteString(name + "\n" + st.Passages[name].Body + "\n")
			}
			got[id] = b.String()
		}
		if !strings.Contains(got["alice_de"], glueTexts["de"][0]) || !strings.Contains(got["alice_en"], glueTexts["en"][0]) {
			t.Errorf("hit %v: not in their languages", hit)
		}
		return got
	}
	first := restart(false)
	if again := restart(true); !maps.Equal(first, again) {
		t.Error("the cached stories differ")
	}
}
