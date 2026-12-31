package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/story"
)

// lostTalk is a story whose app's rules are kept, not read: two links
// not joined by "|" are no choice in it.
const lostTalk = ":: StoryTitle\nPicnic\n\n:: Start\n<<set $tea = \"mint\">>The kettle whistles.\n[[Gate]]\n\n:: Gate\nA gate, and a dog.\n[[Hill]]\n\n:: Hill\nUp the hill.\n[[Pour the tea|Pour]] | [[Open the hamper|Hamper]]\n\n:: Pour\nTwo cups.\n\n:: Hamper\nBread.\n"

const lostApp = "com.example.alicepicnicaapl"

func lostOne(value string) lostRule {
	p := namePrint
	return lostRule{App: p(lostApp), Name: p("$tea"), Value: p(value),
		Busy:    [2]string{p("story_alice_is_busy"), p("story_bob_is_busy")},
		Waiting: [2]string{p("story_alice_is_waiting_for_you"), p("story_bob_is_waiting_for_you")},
		Checkpoints: [][2]string{
			{p(rewindPrefix + "1"), ""}, {p(rewindPrefix + "2"), p("Gate")}, {p(rewindPrefix + "3_new"), p("Hill")},
		}}
}

func lostStrings() map[string]string {
	return map[string]string{"story_alice_is_busy": "[Alice is busy]", "story_bob_is_busy": "[Bob is busy]",
		"story_alice_is_waiting_for_you": "[Alice waits]", "story_bob_is_waiting_for_you": "[Bob waits]",
		rewindPrefix + "1": "From the kettle", rewindPrefix + "2": "From the gate", rewindPrefix + "3_new": "From the hill"}
}

// TestLostRules: the rules kept for an iPhone app whose code is encrypted
// are the story's in storyengine and in the web player alike: its joined
// choices, its lines chosen by a variable and its checkpoints; none of
// them for another app, nor if a name of them isn't in the package.
func TestLostRules(t *testing.T) {
	was := lostRules
	t.Cleanup(func() { lostRules = was })
	tea := func(set string) string { return strings.ReplaceAll(lostTalk, `"mint"`, set) }
	for _, c := range []struct {
		name, app, src string
		kept           bool
		value          string
		so             bool // the variable has the value
	}{
		{"kept", lostApp, lostTalk, true, "mint", true},
		{"true", lostApp, tea("true"), true, "true", true},
		{"false", lostApp, tea("true>><<set $tea = false"), true, "true", false},
		{"another app", "com.example.bobpicnicaapl", lostTalk, false, "mint", true},
		{"no such passage", lostApp, strings.ReplaceAll(lostTalk, "Gate", "Fence"), false, "mint", true},
		{"another value", lostApp, strings.ReplaceAll(lostTalk, "mint", "black"), false, "mint", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			lostRules = append(was[:len(was):len(was)], lostOne(c.value))
			row, _ := json.Marshal(lostOne(c.value))
			strs := string(stringsJSON(lostStrings()))
			files := map[string]string{"StoryData_en.txt": c.src, "strings_en.json": strs, "Picnic": string(arm64Code(true))}
			pkg := filepath.Join(t.TempDir(), "a.ipa")
			writeFiles(t, filepath.Dir(pkg), map[string]string{"a.ipa": ipaOf(t, c.app, files)})
			vs, notes, _ := packageStories(pkg, "picnic")
			if len(vs) != 1 {
				t.Fatal(len(vs), notes)
			}
			st, err := story.Parse(strings.NewReader(c.src), "picnic")
			if err != nil {
				t.Fatal(err)
			}
			d, items := derive(vs[0], st)
			want := story.Derived{}
			if c.kept {
				want.Joined = true
				want.Busy = []story.Said{{If: "$tea is " + c.value, Text: "[Alice is busy]"}, {Text: "[Bob is busy]"}}
				want.Waiting = []story.Said{{If: "$tea is " + c.value, Text: "[Alice waits]"}, {Text: "[Bob waits]"}}
				want.Checkpoints = []story.Link{{Text: "From the kettle", Target: "Start"}, {Text: "From the gate", Target: "Gate"}, {Text: "From the hill", Target: "Hill"}}
			}
			if got := (story.Derived{Joined: d.Joined, Busy: d.Busy, Waiting: d.Waiting, Checkpoints: d.Checkpoints}); !reflect.DeepEqual(got, want) {
				t.Errorf("storyengine: %+v, items %+v", got, items)
			}
			var got any
			fanPage(t, pkg, nil, `LOST.push(`+string(row)+`); await open(); await sleep(60000);
const at = (id) => [E.chapterLabel(id), id], busy = () => [E.busyText(null), E.waitingText(null)], w = (await loadLangData("en")).w;
const out = { joined: !!w.joined, said: busy(), other: !w.said ? null : [w.said.StoryBusy.not, w.said.StoryWaiting.not], points: w.appCheckpoints ? w.checkpoints.map((c) => [c.text, c.target]) : null, reached: w.appCheckpoints ? E.getChapters(true).map(at) : null };
return out;`, &got)
			b, _ := json.Marshal(got)
			said := `{"joined":false,"other":null,"points":null,"reached":null,"said":[null,null]}`
			if c.kept {
				points := `[["From the kettle","Start"],["From the gate","Gate"],["From the hill","Hill"]]`
				said = `{"joined":true,"other":["[Bob is busy]","[Bob waits]"],"points":` + points + `,"reached":` + points + `,"said":["[Alice is busy]","[Alice waits]"]}`
				if !c.so {
					said = strings.ReplaceAll(said, `["[Alice is busy]","[Alice waits]"]`, `["[Bob is busy]","[Bob waits]"]`)
				}
			}
			if string(b) != said {
				t.Errorf("web player:\n%s\nwant\n%s", b, said)
			}
		})
	}
}

// TestLostRulesSame: the web player keeps the same rules.
func TestLostRulesSame(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("web", "player.html"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?s)\nconst LOST = (\[.*?\n\]);`).FindSubmatch(b)
	if m == nil {
		t.Fatal("no LOST in the web player")
	}
	var got []lostRule
	if err := json.Unmarshal(regexp.MustCompile(`,\s*\]$`).ReplaceAll(m[1], []byte("]")), &got); err != nil || !reflect.DeepEqual(got, lostRules) {
		t.Errorf("web %+v, storyengine %+v, %v", got, lostRules, err)
	}
}
