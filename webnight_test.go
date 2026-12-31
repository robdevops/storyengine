package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestWebNightMode checks the reader's night mode: as the story or the device
// has it until it is picked, then over both, and kept for the next story; and
// that a story which keeps to its skin and sets a mode doesn't offer it.
func TestWebNightMode(t *testing.T) {
	const play = `
const open = async () => { await handleInput([{ file: new File([STORY], "gate.twee"), path: "gate.twee" }]); if (!CS.on) throw new Error($("#startMsg").textContent); };
const cs = $("#cs"), P = $("#panel"), out = [], look = () => getComputedStyle(cs).colorScheme + " " + getComputedStyle(cs).getPropertyValue("--bg") + " " + matchMedia("(prefers-color-scheme:dark)").matches;
const row = (s) => [...P.querySelectorAll("[data-row]")].find((b) => b.querySelector("span").firstChild.textContent === s);
await open(); await sleep(100); out.push(look()); CSM.settings(); await sleep(50); const r = row("Night mode"); if (!r) return [out[0], "none"];
out.push(r.querySelector("em").textContent); r.click(); await sleep(50);
for (const k of ["On", "Off", "Auto", "On"]) { row(k).click(); await sleep(50); out.push(look() + " " + getComputedStyle(P).colorScheme + " " + [...P.querySelectorAll("[aria-checked=true]")].map((b) => b.textContent)); }
const led = () => [...document.styleSheets].flatMap((s) => [...s.cssRules]).filter((r) => r.media && r.media.mediaText.includes("min-width: 0px")).length > 0; out.push(led(), JSON.parse(lsGet("prefs")).night);
PANEL.close(); await sleep(50); await open(); await sleep(100); out.push(look()); return out;`
	// (the look alone: a step in the settings has their state after it)
	colours := func(v any) string { s, _ := v.(string); return strings.Join(strings.Fields(s)[:2], " ") }
	run := func(set string) []any {
		story, _ := json.Marshal(skinStory(set))
		var got []any
		webPageOf(t, ownPlayer(t), "", strings.Replace(play, "STORY", string(story), 1), &got)
		return got
	}
	// (the browser's device is a light one)
	start := map[string]string{"skin: riot": "light", "lock skin: off\nmode: dark": "dark", "lock skin: off\nmode: light": "light"}
	for set, first := range start {
		t.Run(set, func(t *testing.T) {
			t.Parallel()
			got := run(set)
			if len(got) != 9 {
				t.Fatalf("%v", got)
			}
			for i, want := range map[int]string{0: first, 2: "dark", 3: "light", 4: first, 5: "dark", 8: "dark"} {
				if s, _ := got[i].(string); !strings.HasPrefix(s, want+" ") {
					t.Errorf("step %d: %v, want it %s", i, got[i], want)
				}
			}
			for i, want := range map[int]string{2: " dark On", 3: " light Off", 4: " " + first + " Auto"} {
				if s, _ := got[i].(string); !strings.HasSuffix(s, want) {
					t.Errorf("step %d: %v, want the settings%s", i, got[i], want)
				}
			}
			if got[1] != "Auto" || got[6] != true || got[7] != "on" || got[2] != got[5] {
				t.Errorf("%v", got)
			}
			if c := colours; c(got[0]) != c(got[4]) || c(got[2]) != c(got[8]) || c(got[2]) == c(got[3]) {
				t.Errorf("the colours don't follow: %v", got)
			}
		})
	}
	t.Run("locked", func(t *testing.T) {
		if got := run("mode: dark"); len(got) != 2 || got[1] != "none" {
			t.Errorf("offered with the mode locked: %v", got)
		}
		if got := run("skin: neon"); len(got) != 9 {
			t.Errorf("not offered with only the skin locked: %v", got)
		}
	})
}
