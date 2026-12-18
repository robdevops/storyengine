package main

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// A game package can also go in the stories folder itself, with no
// folder of its own: its story id is then made from the app's package id
// in its AndroidManifest.xml, so it doesn't change when the file is
// renamed (appStoryIDs), a Unity build's from its product name (unityID),
// else from the file's name. Its add-ons go beside
// it, named after the story's id, ID_XX.add.twee, or after the package
// file, FILE_XX.add.twee.

// maxAppID is the longest id made from an app's package id, so that its
// extra stories' ids, ID.extra12_XX, fit in a story id.
const maxAppID = 28

// storeWords are the words an app's package id may end in that name the
// store it is built for, not the game: org.example.alice.google is alice.
// The first four are cut off the end of its last part too: alicegoog.
var storeWords = []string{"google", "goog", "android", "amazon", "play", "gp", "app"}

// appStoryIDs is the story ids an app's package id gives, best first:
// its last part, lowercased, then its last two joined by "-", and so on;
// none for "". Its last parts are left out while each is a word in
// storeWords, and the last part loses google, goog, android or amazon
// stuck to its end if 3 letters are left: org.example.alicegoog is alice
// too. A character that can't be in an id is "-" (so _ is, and an id
// never looks like a language), and an id is cut to maxAppID characters:
// its last part's end, or the start of parts joined.
func appStoryIDs(app string) []string {
	parts := strings.Split(strings.ToLower(app), ".")
	for len(parts) > 1 && slices.Contains(storeWords, parts[len(parts)-1]) {
		parts = parts[:len(parts)-1]
	}
	last := parts[len(parts)-1]
	for _, w := range storeWords[:4] {
		if rest, ok := strings.CutSuffix(last, w); ok && len(rest) >= 3 {
			parts[len(parts)-1] = rest
			break
		}
	}
	var out []string
	for n := 1; n <= len(parts); n++ {
		id := cleanID(strings.Join(parts[len(parts)-n:], "-"))
		if n > 1 && len(id) > maxAppID { // keep the parts that tell it apart
			id = strings.Trim(id[len(id)-maxAppID:], "-")
		}
		if id = cutID(id); id != "" && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

// cleanID is s as an id made from an app's package id or a file's name:
// lowercased, each character that can't be in one "-", with no "-" at
// either end.
func cleanID(s string) string {
	b := []byte(strings.ToLower(s))
	for i, c := range b {
		if !('a' <= c && c <= 'z' || '0' <= c && c <= '9') {
			b[i] = "-"[0]
		}
	}
	return strings.Trim(string(b), "-")
}

// cutID is id cut to maxAppID characters.
func cutID(id string) string { return strings.Trim(id[:min(len(id), maxAppID)], "-") }

// isStoriesFolder reports whether dir is the stories folder, whose
// package files are each a story, for storyengine check: STORY_DIR if
// it is set, else a folder named stories.
func isStoriesFolder(dir string) bool {
	if d := os.Getenv("STORY_DIR"); d != "" {
		a, err1 := filepath.Abs(d)
		b, err2 := filepath.Abs(dir)
		return err1 == nil && err2 == nil && a == b
	}
	abs, err := filepath.Abs(dir)
	return err == nil && strings.EqualFold(filepath.Base(abs), "stories")
}

// dropped is a package file in the stories folder itself: the story id
// it takes, why that is not its app's first (appStoryIDs), and how its
// variants' add-ons are found.
type dropped struct {
	path, id, why string
	addOn         func(stem, id string) string
}

// droppedIn is the package files in the stories folder dir, with the ids
// they take, and notes on those it leaves out. apps is the game folder
// there whose package each app is, by its package id; nil reads them.
//
// Each takes the first of its app's ids (appStoryIDs) that no folder or
// story file in any language in dir has, and no other package wants: when
// two do, each takes its next, so an id depends on the apps there, not
// on the files' names. A package with no manifest takes its file's name.
// A package of an app a game folder there has, or a package before it
// (by name, in any case) has, is left out, as is one with no id left.
// Its add-ons are ID_XX.add.twee, else FILE_XX.add.twee, unless that is
// a story file's or another package's by id.
func droppedIn(dir string, apps map[string]string, report ...func(error)) ([]dropped, []string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		reportStoryError(err, report)
		return nil, nil
	}
	if apps == nil {
		apps = folderApps(dir, entries)
	}
	taken := map[string]string{} // ids of folders and story files here, by what has each
	top := map[string]bool{}     // the ids of story files here
	for _, e := range entries {
		id := strings.ToLower(e.Name())
		if !e.IsDir() {
			if !isTwee(id) {
				continue
			}
			id = strings.TrimSuffix(id, filepath.Ext(id))
			top[id] = true
			if _, ok := langOf(id); ok {
				id = id[:strings.LastIndexAny(id, "_.")]
			}
		}
		if _, ok := taken[id]; !ok {
			taken[id] = e.Name()
		}
	}
	find := func(want string) string { // a file in dir named want, whatever its case
		for _, e := range entries {
			if !e.IsDir() && strings.EqualFold(e.Name(), want) {
				return filepath.Join(dir, e.Name())
			}
		}
		return ""
	}
	pkgs := slices.DeleteFunc(slices.Clone(entries), func(e os.DirEntry) bool { return e.IsDir() || !isPackage(e.Name()) })
	slices.SortStableFunc(pkgs, func(a, b os.DirEntry) int { return cmp.Compare(strings.ToLower(a.Name()), strings.ToLower(b.Name())) })
	var ps []dropped
	var ids [][]string // each package's ids, best first
	var notes []string
	read := map[string]string{} // the package file read for each app
	for _, e := range pkgs {
		path := filepath.Join(dir, e.Name())
		app := readApp(path)
		switch {
		case app != "" && apps[app] != "":
			notes = append(notes, fmt.Sprintf("%s: left out: it is the same app as the game folder %s/, %s", path, apps[app], app))
			continue
		case app != "" && read[app] != "":
			notes = append(notes, fmt.Sprintf("%s: left out: it is the same app as %s, %s", path, read[app], app))
			continue
		case app != "":
			read[app] = e.Name()
		}
		mine := appStoryIDs(app)
		if app == "" { // a Unity build: its product name's
			if id := unityID(unityZipData(path)); id != "" {
				mine = []string{id}
			}
		}
		if len(mine) == 0 {
			if id := cutID(cleanID(strings.TrimSuffix(e.Name(), filepath.Ext(e.Name())))); id != "" {
				mine = []string{id}
			}
		}
		if len(mine) == 0 {
			notes = append(notes, path+": left out: no id can be made from its app or its name")
			continue
		}
		ps, ids = append(ps, dropped{path: path}), append(ids, mine)
	}
	at := make([]int, len(ps)) // which of its ids each takes
	for moved := true; moved; {
		moved = false
		want := map[string][]int{} // the packages that want each id
		for i := range ps {
			if at[i] < len(ids[i]) {
				id := ids[i][at[i]]
				want[id] = append(want[id], i)
			}
		}
		for id, is := range want {
			if taken[id] == "" && len(is) == 1 {
				continue
			}
			for _, i := range is {
				if at[i] == 0 {
					var by []string
					for _, j := range is {
						if j != i {
							by = append(by, filepath.Base(ps[j].path))
						}
					}
					ps[i].why = strings.Join(by, ", ") + ", beside it, wants it too"
					if taken[id] != "" {
						ps[i].why = taken[id] + ", beside it, has it"
					}
				}
				at[i], moved = at[i]+1, true
			}
		}
	}
	pkgIDs := map[string]bool{}
	for i := range ps {
		if at[i] < len(ids[i]) {
			pkgIDs[ids[i][at[i]]] = true
		}
	}
	var out []dropped
	for i, p := range ps {
		if at[i] >= len(ids[i]) {
			notes = append(notes, fmt.Sprintf("%s: left out: a folder, story file or other package here has or wants each id it could take: %s", p.path, strings.Join(ids[i], ", ")))
			continue
		}
		p.id = ids[i][at[i]]
		if p.why != "" {
			p.why = fmt.Sprintf("story id %s, not %s: %s", p.id, ids[i][0], p.why)
		}
		stem := strings.TrimSuffix(filepath.Base(p.path), filepath.Ext(p.path))
		p.addOn = func(_, id string) string { // ID_XX.add.twee, else FILE_XX.add.twee if no other story's
			byFile := stem + strings.TrimPrefix(id, p.id)
			if a := find(id + addOnExt); a != "" || pkgIDs[strings.ToLower(stem)] || top[strings.ToLower(byFile)] {
				return a
			}
			return find(byFile + addOnExt)
		}
		out = append(out, p)
	}
	return out, notes
}

// folderApps is the game folder in the stories folder dir, of its
// entries, whose package each app is, by its package id.
func folderApps(dir string, entries []os.DirEntry) map[string]string {
	apps := map[string]string{}
	for _, e := range entries {
		if e.IsDir() {
			if vs, _ := scanFolder(filepath.Join(dir, e.Name())); len(vs) > 0 && vs[0].app != nil && vs[0].app.id != "" {
				apps[vs[0].app.id] = e.Name()
			}
		}
	}
	return apps
}

// droppedVariants is the variants of the stories folder dir's package at
// path, and notes on it: on why it is left out, or its id is not its
// first, and on what it leaves out.
func droppedVariants(dir, path string) ([]variant, []string) {
	ds, notes := droppedIn(dir, nil)
	notes = slices.DeleteFunc(notes, func(n string) bool { return !strings.HasPrefix(n, path+": ") })
	for _, d := range ds {
		if d.path == path {
			if d.why != "" {
				notes = append(notes, path+": "+d.why)
			}
			vs, more := scanPackage(d.path, d.id, d.addOn)
			return vs, append(notes, more...)
		}
	}
	return nil, notes
}
