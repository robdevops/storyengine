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
// else from the file's name.

// maxAppID is the longest id made from an app's package id, so that its
// extra stories' ids, ID.extra12_XX, fit in a story id.
const maxAppID = 28

// storeWords are the words an app's package id may end in that name the
// store it is built for, not the game: org.example.alice.google is alice.
// The first five are cut off the end of its last part too: alicegoog.
var storeWords = []string{"google", "goog", "android", "amazon", "aapl", "play", "gp", "app"}

// appStoryIDs is the story ids an app's package id gives, best first:
// its last part, lowercased, then its last two joined by "-", and so on;
// none for "". Its last parts are left out while each is a word in
// storeWords, and the last part loses google, goog, android, amazon
// or aapl stuck to its end if 3 letters are left: org.example.alicegoog is alice
// too. A character that can't be in an id is "-" (so _ is, and an id
// never looks like a language), and an id is cut to maxAppID characters:
// its last part's end, or the start of parts joined.
func appStoryIDs(app string) []string {
	parts := strings.Split(strings.ToLower(app), ".")
	for len(parts) > 1 && slices.Contains(storeWords, parts[len(parts)-1]) {
		parts = parts[:len(parts)-1]
	}
	last := parts[len(parts)-1]
	for _, w := range storeWords[:5] {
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

// appGame is the first of the ids an app's package id gives, "" if none:
// the same for one game's apps for Android and iPhone.
func appGame(app string) string {
	if ids := appStoryIDs(app); len(ids) > 0 {
		return ids[0]
	}
	return ""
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
// it takes, and why that is not its app's first (appStoryIDs).
type dropped struct {
	path, id, why string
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
// (by name, in any case) has, is left out, as is one with no id left,
// and an iPhone package whose app's first id is that of an Android
// package's or a game folder's app there: the same game's;
// but a slim copy of a full package there is read in its place
// (slimOrder), whatever their names. A 32-bit iPhone app (isOnly32) is
// left out first, so it keeps no id, nor its game, from another package.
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
	for _, e := range entries {
		id := strings.ToLower(e.Name())
		if !e.IsDir() {
			if !isTwee(id) {
				continue
			}
			id = strings.TrimSuffix(id, filepath.Ext(id))
			if _, ok := langOf(id); ok {
				id = id[:strings.LastIndexAny(id, "_.")]
			}
		}
		if _, ok := taken[id]; !ok {
			taken[id] = e.Name()
		}
	}
	pkgs := slices.DeleteFunc(slices.Clone(entries), func(e os.DirEntry) bool { return e.IsDir() || !isPackage(e.Name()) })
	slices.SortStableFunc(pkgs, func(a, b os.DirEntry) int { return cmp.Compare(strings.ToLower(a.Name()), strings.ToLower(b.Name())) })
	paths := make([]string, len(pkgs))
	for i, e := range pkgs {
		paths[i] = filepath.Join(dir, e.Name())
	}
	paths, notes := without32(paths)
	keys, metas := appKeys(paths)
	games := map[string]string{} // what has each game of an Android package or a folder here, by its app's first id
	for app, folder := range apps {
		if id := appGame(app); id != "" {
			games[id] = "the game folder " + folder + "/"
		}
	}
	iphone := map[string]bool{}
	for i, path := range paths {
		if iphone[path] = metas[i].platform == iosPlatform; iphone[path] {
			continue
		}
		if id := appGame(metas[i].id); id != "" && games[id] == "" {
			games[id] = filepath.Base(path)
		}
	}
	paths, keys, why := slimOrder(paths, keys, metas)
	var ps []dropped
	var ids [][]string          // each package's ids, best first
	read := map[string]string{} // the package file read for each app
	for i, path := range paths {
		key, name := keys[i], filepath.Base(path)
		app, unity := key, ""
		if id, ok := strings.CutPrefix(key, unityKey); ok {
			app, unity = "", id
		}
		switch {
		case app != "" && apps[app] != "":
			notes = append(notes, fmt.Sprintf("%s: left out: it is the same app as the game folder %s/, %s", path, apps[app], app))
			continue
		case key != "" && why[path] != "":
			notes = append(notes, path+": "+why[path])
			continue
		case app != "" && read[key] != "":
			notes = append(notes, fmt.Sprintf("%s: left out: it is the same app as %s, %s", path, read[key], app))
			continue
		case iphone[path] && games[appGame(app)] != "": // the game's Android package keeps the id, and the saves
			notes = append(notes, fmt.Sprintf("%s: left out: it is the iPhone app of the same game as %s", path, games[appGame(app)]))
			continue
		case unity != "" && read[key] != "": // the same game built for another system
			notes = append(notes, fmt.Sprintf("%s: left out: it is the same Unity game as %s, %s", path, read[key], unity))
			continue
		case key != "":
			read[key] = name
		}
		mine := appStoryIDs(app)
		if unity != "" {
			mine = []string{unity}
		}
		if len(mine) == 0 {
			if id := cutID(cleanID(strings.TrimSuffix(name, filepath.Ext(name)))); id != "" {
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
			vs, more := scanPackage(d.path, d.id)
			return vs, append(notes, more...)
		}
	}
	return nil, notes
}

// appKeys is the app each of the package files pkgs is of, as
// slimOrder groups them: its package id, else a Unity build's product
// name after unityKey, else ""; and what each one's manifest gives.
func appKeys(pkgs []string) ([]string, []appMeta) {
	keys, metas := make([]string, len(pkgs)), make([]appMeta, len(pkgs))
	for i, p := range pkgs {
		metas[i] = readAppMeta(p)
		keys[i] = metas[i].id
		if keys[i] == "" {
			if id := unityID(unityZipData(p)); id != "" {
				keys[i] = unityKey + id
			}
		}
	}
	return keys, metas
}

// slimFirst is the package files pkgs of a game's folder, in the order
// they are tried, in slimOrder's order, and why each is left out for a
// slim copy; pkgs as they are, read no further, if none is a slim copy.
func slimFirst(pkgs []string) ([]string, map[string]string) {
	if len(pkgs) < 2 || !slices.ContainsFunc(pkgs, func(p string) bool { _, ok := slimRevisionOf(p); return ok }) {
		return pkgs, nil
	}
	keys, metas := appKeys(pkgs)
	pkgs, _, why := slimOrder(pkgs, keys, metas)
	return pkgs, why
}

// unityKey starts the key slimOrder groups a Unity build with no
// manifest by, before its product name (unityID).
const unityKey = "\x00unity "

// slimOrder is the package files pkgs, tried in this order, of the apps
// keys gives ("" for none), with each app's package to read moved to
// where that app's first package is, and keys in the same order; and,
// by path, why each package is left out for a slim copy, the note's text
// after "PATH: ". An app's package to read is its first, unless the
// first full package of the app among them has a slim copy among them
// (slimRevisionOf): then the first copy made from that full package's
// version of the app, which its own manifest gives, and the full
// package, and each other of that version, is left out, as the copy is
// its slim copy. A copy of another version is left out, to be remade,
// as is one from an older storyengine without its list (slimStaleNote),
// and if all are, the full package is read. A package whose manifest
// gives no version, as a Unity build's zip has none, is taken as of any
// version. Of two full packages, or two copies, the first is read, and
// a copy and its full package give the same story ids, as their app's.
func slimOrder(pkgs, keys []string, metas []appMeta) ([]string, []string, map[string]string) {
	groups := map[string][]int{}
	for i, k := range keys {
		if k != "" {
			groups[k] = append(groups[k], i)
		}
	}
	why := map[string]string{}
	first := map[int]int{} // the package read, by where its app's first is
	moved := map[int]bool{}
	for _, is := range groups {
		if len(is) < 2 {
			continue
		}
		var fulls, slims []int
		for _, i := range is {
			if _, ok := slimRevisionOf(pkgs[i]); ok {
				slims = append(slims, i)
			} else {
				fulls = append(fulls, i)
			}
		}
		if len(fulls) == 0 || len(slims) == 0 {
			continue
		}
		full, pick := fulls[0], -1
		for _, s := range slims {
			switch {
			case !sameVersion(metas[s], metas[full]):
				why[pkgs[s]] = fmt.Sprintf("left out: it is a slim copy of the app at %s, and %s beside it is at %s; %s",
					versionText(metas[s]), filepath.Base(pkgs[full]), versionText(metas[full]), slimRemake)
			case slimStaleNote(pkgs[s]) != "": // without files this storyengine reads, and no list to tell
				why[pkgs[s]] = "left out: it is a " + slimStaleText
			case pick < 0:
				pick = s
			}
		}
		if pick < 0 {
			pick = full
		} else {
			for _, f := range fulls {
				switch {
				case f == full:
					why[pkgs[f]] = fmt.Sprintf("left out: %s is its slim copy", filepath.Base(pkgs[pick]))
				case sameVersion(metas[f], metas[pick]):
					why[pkgs[f]] = fmt.Sprintf("left out: %s, of the same app, is read", filepath.Base(pkgs[pick]))
				}
			}
		}
		if pick != is[0] {
			first[is[0]], moved[pick] = pick, true
		}
	}
	if len(first) == 0 {
		return pkgs, keys, why
	}
	var outPkgs, outKeys []string
	for i := range pkgs {
		if moved[i] {
			continue
		}
		if p, ok := first[i]; ok {
			outPkgs, outKeys = append(outPkgs, pkgs[p]), append(outKeys, keys[p])
		}
		outPkgs, outKeys = append(outPkgs, pkgs[i]), append(outKeys, keys[i])
	}
	return outPkgs, outKeys, why
}

// sameVersion reports whether two packages of one app, whose manifests
// give the metas a and b, can be of one version of it: false only when
// both name their version, and the names or the builds differ.
func sameVersion(a, b appMeta) bool {
	if a.version == "" && a.build == "" || b.version == "" && b.build == "" {
		return true
	}
	return a.version == b.version && a.build == b.build
}

// versionText is the version of an app's package, of meta, as a note
// gives it: its version name, and its build.
func versionText(m appMeta) string {
	switch {
	case m.version == "":
		return "build " + m.build
	case m.build == "":
		return "version " + m.version
	}
	return "version " + m.version + " (build " + m.build + ")"
}
