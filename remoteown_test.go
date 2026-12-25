package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const ownRemoteSrc = ":: StoryTitle\nGate\n\n:: StorySettings\nformat: chat\n\n:: Start\n[chat Alice]\nAlice: Are you awake?\n[ending Morning]\n"

// ownRemoteFix is a translation whose one fix gives Alice's line, was
// in the story, text.
func ownRemoteFix(lang, was, text string) string {
	return `{"lang":"` + lang + `","kind":"translation","fixes":[` + fixLine("T:Start#1", was, text) + `]}`
}

// ownEntry is an index entry of a translation of story file id.
func ownEntry(path, lang, id string) map[string]any {
	return map[string]any{"path": path, "kind": "translation", "lang": lang, "packages": []map[string]any{{"platform": "story", "id": id}}}
}

// TestRemoteOwn: an author's own story takes the translations the index
// lists for its file's name, in a folder and loose; not one for another
// file, none of whose lines fit, or in a language it has by hand. A
// reload takes a changed one, and offline the one kept is used.
func TestRemoteOwn(t *testing.T) {
	const line = "Alice: Are you awake?"
	files := map[string]string{
		"g/fr.json": ownRemoteFix("fr", line, "Alice: Tu dors ?"),
		"g/de.json": ownRemoteFix("de", line, "Alice: Von fern."),
		"g/it.json": ownRemoteFix("it", "Alice: Another story.", "Alice: Altro."),
		"g/pl.json": ownRemoteFix("pl", line, "Alice: Inny plik."),
	}
	for _, sub := range []string{"", "gate"} {
		entries := []map[string]any{ownEntry("g/fr.json", "fr", "gate_en.twee"), ownEntry("g/de.json", "de", "gate_en.twee"),
			ownEntry("g/it.json", "it", "gate_en.twee"), ownEntry("g/pl.json", "pl", "other_en.twee")}
		site := remoteSite(t, files, entries...)
		r := newRig(t, nil)
		stories := filepath.Join(r.dir, "stories")
		dir := filepath.Join(stories, sub)
		writeFiles(t, dir, map[string]string{"gate_en.twee": ownRemoteSrc,
			"gate_en.twee.fix.de.json": ownRemoteFix("de", line, "Alice: Von Hand.")})
		site.use(t, nil)
		r.restart(nil)
		if ids := storyIDs(r); !slices.Contains(ids, "gate_fr") || !slices.Contains(ids, "gate_de") || slices.Contains(ids, "gate_it") {
			t.Fatalf("%q: loaded %q\n%s", sub, ids, r.logs)
		}
		if b, _ := chatPlay(t, r.s.stories["gate_fr"], ""); !strings.Contains(strings.Join(b, " "), "Tu dors") {
			t.Errorf("%q: %q", sub, b)
		}
		vs, notes := ownVariants(dir)
		if ids := ownIDs(vs); !slices.Equal(ids, []string{"gate_de", "gate_en", "gate_fr"}) {
			t.Fatalf("%q: stories %q, notes %q", sub, ids, notes)
		}
		if len(notes) != 1 || !strings.Contains(notes[0], "none of its lines") {
			t.Errorf("%q: notes %q", sub, notes)
		}
		if site.count("g/de.json")+site.count("g/pl.json") != 0 {
			t.Errorf("%q: fetched one not wanted", sub)
		}
		if _, err := os.Stat(filepath.Join(dir, "gate_en.twee.fix.fr.fetched.json")); err != nil {
			t.Error(err)
		}
		out, _ := checkOut("-vv", filepath.Join(dir, "gate_en.twee"))
		if !strings.Contains(out, "downloads: fr: g/fr.json, downloaded before") || !strings.Contains(out, "translation fr: 1 applied, 0 skipped") {
			t.Errorf("%q: check\n%s", sub, out)
		}

		site.mu.Lock()
		site.files["g/fr.json"] = ownRemoteFix("fr", line, "Alice: Tu es là ?")
		site.files["index.json"] = indexOf(site.files, ownEntry("g/fr.json", "fr", "gate_en.twee"))
		site.mu.Unlock()
		if got, err := r.s.reloadProgress(nil); err != nil || got != (reloaded{updated: 1}) {
			t.Errorf("%q: reload %+v %v", sub, got, err)
		}
		if b, _ := chatPlay(t, r.s.stories["gate_fr"], ""); !strings.Contains(strings.Join(b, " "), "Tu es là") {
			t.Errorf("%q: reloaded %q", sub, b)
		}

		site.srv.Close()
		for _, idx := range []bool{true, false} { // with the index kept, and without
			if !idx {
				os.Remove(filepath.Join(dir, remoteIndexCache))
			}
			remote.newRun()
			if vs, _ := ownVariants(dir); !slices.Contains(ownIDs(vs), "gate_fr") {
				t.Errorf("%q: offline, index %v: %q", sub, idx, ownIDs(vs))
			}
		}
		files["g/fr.json"] = ownRemoteFix("fr", line, "Alice: Tu dors ?")
	}
}

// ownVariants is the stories of gate_en.twee in dir.
func ownVariants(dir string) ([]variant, []string) {
	return fileVariants(filepath.Join(dir, "gate_en.twee"))
}
