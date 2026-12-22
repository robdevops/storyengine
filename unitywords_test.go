package main

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/i2"
	"github.com/robdevops/storyengine/internal/i2/i2test"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/layout"
	"github.com/robdevops/storyengine/internal/unity/unitytest"
	"github.com/robdevops/storyengine/story"
)

// The invented words' keys: the busy line's, the contact's away text,
// begins with the contact's name.
const (
	wordAway     = "Others/Alice AwayText"
	wordStatus   = "Others/status_away"
	wordReminder = "Others/NotiReminder"
	wordDay      = "Statistics/Stats_Header"
)

// wordTerms are invented words in English and German.
func wordTerms() []i2test.Term {
	return []i2test.Term{
		{Key: wordAway, Texts: []string{"Alice is out with Bob", "Alice ist mit Bob weg"}},
		{Key: wordReminder, Texts: []string{"Alice waits for your word", "Alice wartet auf dich"}},
		{Key: wordDay, Texts: []string{"Round", "Runde"}},
	}
}

// wordsSet is the I2 sources of a build of one global source, of terms
// in langs with opt.
func wordsSet(t *testing.T, langs []i2test.Lang, terms []i2test.Term, opt i2test.Options) i2.Set {
	t.Helper()
	b := i2test.Build{Sources: []i2test.Source{{Name: i2.GlobalName, Resource: "I2Languages", Body: i2test.Asset(langs, terms, opt)}}}
	d, err := i2test.Domain("")
	if err != nil {
		t.Fatal(err)
	}
	ub, err := unity.OpenBuild(b.FS())
	if err != nil {
		t.Fatal(err)
	}
	defer ub.Close()
	v, _ := unity.ParseVersion(ub.Unity())
	srcs, _, err := i2.Find(ub, layout.NewFor(layout.CLR(d), v))
	if err != nil || len(srcs) != 1 {
		t.Fatalf("%d sources: %v", len(srcs), err)
	}
	return i2.Set(srcs)
}

// checkWordNotes fails t if a note holds an invented word or name.
func checkWordNotes(t *testing.T, notes []string, terms []i2test.Term) {
	t.Helper()
	for _, n := range notes {
		if strings.Contains(n, "Alice") || strings.Contains(n, "Bob") {
			t.Errorf("note %q names a contact", n)
		}
		for _, tm := range terms {
			for _, x := range tm.Texts {
				if x = strings.TrimSpace(x); x != "" && strings.Contains(n, x) {
					t.Errorf("note %q holds a term's text", n)
				}
			}
		}
	}
}

// TestCanvasWords: each word is its term's text in the language asked,
// the busy line and the reminder in brackets unless already wholly so.
func TestCanvasWords(t *testing.T) {
	terms := wordTerms()
	terms[1].Texts[1] = "[Alice wartet auf dich]"
	set := wordsSet(t, glueLangs("en", "de"), terms, i2test.Options{})
	for _, tc := range []struct {
		lang string
		want story.SceneCanvasWords
	}{
		{"en", story.SceneCanvasWords{Busy: "[Alice is out with Bob]", Waiting: "[Alice waits for your word]", Day: "Round"}},
		{"de", story.SceneCanvasWords{Busy: "[Alice ist mit Bob weg]", Waiting: "[Alice wartet auf dich]", Day: "Runde"}},
	} {
		got, notes := canvasWords(set, tc.lang)
		if got != tc.want || len(notes) != 0 {
			t.Errorf("%s: %+v, notes %q", tc.lang, got, notes)
		}
	}
	if got, notes := canvasWords(nil, "en"); got != (story.SceneCanvasWords{}) || notes != nil {
		t.Errorf("no source: %+v, %q", got, notes)
	}
}

// TestCanvasWordsMissing: a word whose term lacks the language takes
// another language's text where the source falls back, and else keeps
// storyengine's English, with a note.
func TestCanvasWordsMissing(t *testing.T) {
	terms := wordTerms()
	terms[1].Texts[1] = ""
	set := wordsSet(t, glueLangs("en", "de"), terms, i2test.Options{Missing: i2.MissingFallback})
	if got, notes := canvasWords(set, "de"); got.Waiting != "[Alice waits for your word]" || len(notes) != 0 {
		t.Errorf("fallback: %+v, %q", got, notes)
	}
	for _, missing := range []int32{i2.MissingEmpty, i2.MissingShowWarning} {
		set = wordsSet(t, glueLangs("en", "de"), terms, i2test.Options{Missing: missing})
		got, notes := canvasWords(set, "de")
		if got.Waiting != "" || got.Busy == "" || got.Day == "" || len(notes) != 1 || !strings.HasPrefix(notes[0], "storyengine's English for the reminder: ") {
			t.Errorf("missing %d: %+v, %q", missing, got, notes)
		}
		checkWordNotes(t, notes, terms)
	}
}

// TestCanvasWordsBusy: the busy line is the one Others term ending in
// AwayText; with two, or none, it is the game's away status; with
// neither, storyengine's English, with a note. One in another category
// is not taken.
func TestCanvasWordsBusy(t *testing.T) {
	status := i2test.Term{Key: wordStatus, Texts: []string{"Away", "Weg"}}
	two := append(wordTerms(), i2test.Term{Key: "Others/Bob AwayText", Texts: []string{"Bob is out", "Bob ist weg"}}, status)
	if got, notes := canvasWords(wordsSet(t, glueLangs("en", "de"), two, i2test.Options{}), "de"); got.Busy != "[Weg]" || len(notes) != 0 {
		t.Errorf("two away texts: %+v, %q", got, notes)
	}
	elsewhere := wordTerms()
	elsewhere[0].Key = "Tag1/Alice AwayText"
	got, notes := canvasWords(wordsSet(t, glueLangs("en", "de"), elsewhere, i2test.Options{}), "en")
	if want := "storyengine's English for the busy line: no Others term ending in AwayText; no term Others/status_away"; got.Busy != "" || got.Waiting == "" || len(notes) != 1 || notes[0] != want {
		t.Errorf("neither: %+v, %q", got, notes)
	}
	checkWordNotes(t, notes, elsewhere)
	if got, _ := canvasWords(wordsSet(t, glueLangs("en", "de"), append(elsewhere, status), i2test.Options{}), "en"); got.Busy != "[Away]" {
		t.Errorf("status alone: %+v", got)
	}
}

// TestCanvasWordsShape: a word that is blank, on two lines, too long,
// holds a Twee link or macro mark, or, for the day, two words or a
// digit, keeps storyengine's English, each with a note.
func TestCanvasWordsShape(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		term       int // index in wordTerms
	}{
		{"blank", "  \t ", 1},
		{"two lines", "Alice waits.\nBob waits.", 1},
		{"long", strings.Repeat("Alice waits. ", 7), 1},
		{"link", "Alice [[waits]]", 1},
		{"macro", "Alice <<waits>>", 0},
		{"brackets", "Alice] waits [Bob", 0},
		{"day words", "Round of Alice", 2},
		{"day digit", "Round1", 2},
		{"day long", strings.Repeat("Round", 9), 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			terms := wordTerms()
			terms[tc.term].Texts[0] = tc.text
			got, notes := canvasWords(wordsSet(t, glueLangs("en", "de"), terms, i2test.Options{}), "en")
			want := story.SceneCanvasWords{Busy: "[Alice is out with Bob]", Waiting: "[Alice waits for your word]", Day: "Round"}
			name := []string{"the busy line", "the reminder", "the day labels"}[tc.term]
			switch tc.term {
			case 0:
				want.Busy = ""
			case 1:
				want.Waiting = ""
			case 2:
				want.Day = ""
			}
			if got != want || len(notes) != 1 || !strings.HasPrefix(notes[0], "storyengine's English for "+name+": ") {
				t.Errorf("%+v, notes %q", got, notes)
			}
			checkWordNotes(t, notes, terms)
		})
	}
}

// wordsAPK writes an Android package of glueGraph made with IL2CPP in
// English and German, its terms with words, as dir/alice/game.apk, and
// is its path.
func wordsAPK(t *testing.T, dir string, words []i2test.Term) string {
	t.Helper()
	langs := glueLangs("en", "de")
	var terms []i2test.Term
	for i, k := range []string{"Tag1/hello", "Tag1/answer", "Tag1/bye"} {
		terms = append(terms, i2test.Term{Key: k, Texts: []string{glueTexts["en"][i], glueTexts["de"][i]}})
	}
	terms = append(terms, words...)
	var bun unitytest.Bundle
	fs := glueGraph().FS()
	for _, name := range slices.Sorted(maps.Keys(fs)) {
		bun.Add(name, fs[name], true)
	}
	src := i2test.Build{NoResources: true, Sources: []i2test.Source{{Name: i2.GlobalName, Body: i2test.Asset(langs, terms, i2test.Options{})}}}
	bun.Add("resources.assets", src.FS()["resources.assets"], true)
	bin, meta := glueIL2CPP(t)
	files := map[string][]byte{
		glueAndroid + "/Managed/Metadata/global-metadata.dat": meta,
		"lib/arm64-v8a/libil2cpp.so":                          bin,
		glueAndroid + "/data.unity3d":                         bun.Bytes(),
	}
	p := filepath.Join(dir, "alice", "game.apk")
	writeTree(t, filepath.Dir(p), map[string][]byte{"game.apk": zipBytes(t, files, true)})
	return p
}

// TestUnityCanvasWords: an IL2CPP build's stories take the game's words
// in their own language: the busy line, the reminder and the day label;
// without the terms, storyengine's English, each with a note.
func TestUnityCanvasWords(t *testing.T) {
	resetCanvasGames(t)
	p := wordsAPK(t, t.TempDir(), wordTerms())
	vs, _ := scanPackage(p, "alice")
	if got := ids(vs); !slices.Equal(got, []string{"alice_en", "alice_de"}) {
		t.Fatalf("ids %v", got)
	}
	for i, v := range vs {
		st, err := readVariant(v)
		if err != nil {
			t.Fatalf("%s: %v", v.id, err)
		}
		busy, wait := "["+wordTerms()[0].Texts[i]+"]", "["+wordTerms()[1].Texts[i]+"]"
		if got := renderedLine(t, st, st.Busy); got != busy {
			t.Errorf("%s: busy %q", v.id, got)
		}
		if got := renderedLine(t, st, st.Wait); got != wait {
			t.Errorf("%s: waiting %q", v.id, got)
		}
		if len(st.Checkpoints) != 1 || st.Checkpoints[0].Text != wordTerms()[2].Texts[i]+" 1" {
			t.Errorf("%s: checkpoints %+v", v.id, st.Checkpoints)
		}
		if slices.ContainsFunc(st.Notes, func(n string) bool { return strings.HasPrefix(n, "storyengine's English") }) {
			t.Errorf("%s: notes %q", v.id, st.Notes)
		}
	}
	resetCanvasGames(t)
	p = wordsAPK(t, t.TempDir(), nil)
	vs, _ = scanPackage(p, "alice")
	st, err := readVariant(vs[1])
	if err != nil {
		t.Fatal(err)
	}
	if st.Busy != nil || st.Wait != nil || len(st.Checkpoints) != 1 || st.Checkpoints[0].Text != "Day 1" {
		t.Errorf("no words: busy %+v, waiting %+v, checkpoints %+v", st.Busy, st.Wait, st.Checkpoints)
	}
	var english []string
	for _, n := range st.Notes {
		if strings.HasPrefix(n, "storyengine's English") {
			english = append(english, n)
		}
	}
	if len(english) != 3 {
		t.Errorf("notes %q", st.Notes)
	}
	checkWordNotes(t, english, wordTerms())
}

// renderedLine is passage ps of st as played, "" if there is none.
func renderedLine(t *testing.T, st *story.Story, ps *story.Passage) string {
	t.Helper()
	if ps == nil {
		return ""
	}
	r, err := st.RenderWith(ps, story.Vars{}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(strings.Join(r.Lines, "\n"))
}

// TestUnityWordsRevision: the Unity reader's revision is 32 or later,
// since its stories took the game's words, and an IL2CPP build's cache
// key changes with it.
func TestUnityWordsRevision(t *testing.T) {
	if readerCacheRevisions.unity < 32 {
		t.Fatalf("unity revision %d", readerCacheRevisions.unity)
	}
	archive := filepath.Join(t.TempDir(), "alice.zip")
	if err := os.WriteFile(archive, []byte("synthetic archive"), 0600); err != nil {
		t.Fatal(err)
	}
	vs := []variant{{archive: archive, id: "alice_de", title: "Alice", unity: archive + "!assets/bin/Data", unityLang: "de"}}
	before := readerCacheRevisions
	before.unity = 31
	if packageKey(vs, readerCacheRevisions) == packageKey(vs, before) {
		t.Error("the cache key is the same at revision 31")
	}
}
