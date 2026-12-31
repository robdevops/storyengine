package main

import (
	"bufio"
	"bytes"
	"cmp"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/robdevops/storyengine/story"
)

// A folder story is a folder, NAME, of one of two kinds.
//
// A game's folder holds the game, a package (package.go) or a Unity build
// (unity.go). Each language XX of its story is the story NAME_XX. A
// package's story is Twee files in its assets/, or the
// waypoints/categories JSON format, waypoints_XX.json and
// categories_XX.json for each language XX with strings_XX.json if it has
// one, or a node-graph story (graph.go). Story files beside the game are
// left out. A game's files copied out of its package are no story.
//
// An author's folder holds Twee files (.twee, .tw or .txt), or ink
// exported to JSON (ownstory.go), and no game:
// a file whose name ends in a language, FILE_XX.txt or FILE.XX.txt, is
// the story NAME_XX, and one with none is the story NAME, so an author's
// files keep their own names in a folder named after the story. A .txt
// file with no "::" passage line (notes, a licence) is left out.

// variant is one language of a folder story: its id, and its files.
type variant struct {
	archive    string // package path for startup caching
	zipped     string // the zip an author's story is unpacked from (storyzip.go), "" for others
	id, title  string
	waypoints  string              // "" for a Twee file's
	categories string              // "" if it has none
	strs       string              // its strings file, "" if it has none
	engine     string              // a waypoints story's app's engine.js, "" if it has none
	styles     string              // and its styles.json
	twee       string              // its Twee file, "" for others
	nge        string              // its node-graph file (graph.go), "" for others
	loc        string              // a node-graph story's strings table in its language, "" if it has none
	locDefault string              // and in the default language
	old        string              // an author's Twee file's id were it in the stories folder itself
	older      []string            // the ids of the Twee file in no language that is an older copy of this one, if any (dropOlderCopy)
	pkg        map[string][]byte   // its files, by path, if they are a package's
	app        *pkgApp             // its package's code, if it is a package's
	ref        *pkgRef             // its package's story other languages' speaker names follow, if it is a package's
	fix        *fixSet             // its fix file's fixes, if it is a package's and has one (fix.go)
	fetched    []string            // lines on the fix files downloaded for it (remote.go), for check -v
	unity      string              // its Unity build's data folder, or ZIP!DIR for one in a zip (unity.go); "" for others
	unityLang  string              // the language of its Unity build made with IL2CPP, one story of the build's each (unitylang.go); "" for others
	inkOwn     string              // an author's own ink story, exported to JSON (ownstory.go)
	ink        []string            // a compiled-ink story's parts (ink.go), by name; readInk plays them in play order
	inkStrings string              // and its strings table in its language
	inkPeers   map[string][]string // by part, the same part in the package's other languages (inkPeersOf)
	inkOther   []string            // and its package's other JSON files, read for what else they hold
}

// variantEngine identifies the reader that produces a variant's story.
type variantEngine string

const (
	unityEngine     variantEngine = "unity"
	tweeEngine      variantEngine = "twee"
	graphEngine     variantEngine = "graph"
	waypointsEngine variantEngine = "waypoints"
	inkEngine       variantEngine = "ink"
	ownEngine       variantEngine = "own" // an author's own file
)

func (v variant) readerEngine() variantEngine {
	switch {
	case v.own():
		return ownEngine
	case v.unity != "":
		return unityEngine
	case v.twee != "":
		return tweeEngine
	case v.nge != "":
		return graphEngine
	case len(v.ink) > 0:
		return inkEngine
	default:
		return waypointsEngine
	}
}

// fromPackage is whether the variant is a game's own story, read from its
// package or its app's files, not an author's file in a folder.
func (v variant) fromPackage() bool { return !v.own() }

// file is the variant's story file: its waypoints or Twee file, or its
// first ink part.
func (v variant) file() string {
	if len(v.ink) > 0 {
		return cmp.Or(v.twee, v.waypoints, v.nge, v.unity, v.ink[0])
	}
	return cmp.Or(v.twee, v.waypoints, v.nge, v.unity, v.inkOwn)
}

// label is v's file as check names it: with its language, if it is
// another language's file, translated.
func (v variant) label() string {
	if v.zipped != "" {
		dir := filepath.Dir(v.file())
		v.zipped, v.twee, v.inkOwn = "", strings.Replace(v.twee, dir, v.zipped, 1), strings.Replace(v.inkOwn, dir, v.zipped, 1)
		return v.label()
	}
	if v.fix != nil && (v.fix.made || v.fix.base != "") {
		return v.file() + " (" + v.fix.lang + ")"
	}
	return v.file()
}

// folderVariants is the variants of the folder story in dir, by id.
func folderVariants(dir string) []variant {
	vs, _ := scanFolder(dir)
	return vs
}

// isTwee reports whether a file's name is a Twee story file's.
func isTwee(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".twee", ".tw", ".txt":
		return true
	}
	return false
}

// hasPassage reports whether a file, r, has a Twee passage line, one
// starting with "::", so a .txt file of notes or a licence beside a
// game's story files is not taken for a story.
func hasPassage(r io.Reader) bool {
	sc := bufio.NewScanner(r)
	sc.Buffer(nil, 1<<24)
	for sc.Scan() {
		if strings.HasPrefix(strings.TrimLeft(strings.TrimPrefix(sc.Text(), "\ufeff"), " \t"), "::") {
			return true
		}
	}
	return sc.Err() != nil
}

// reportStoryError passes an otherwise skipped filesystem error to the caller.
func reportStoryError(err error, report []func(error)) {
	for _, f := range report {
		f(err)
	}
}

// scanFolder is the variants of the folder story in dir, by id, and
// notes on the files in it that it leaves out. A folder with a game in
// it is read from the game: the first of its game packages that has a
// story, a slim copy before its full package (slimFirst) and a game's
// Android package before its iPhone one (androidFirst), else its Unity
// build; story files beside the game are left out.
// A folder with no game is read from its own story files.
func scanFolder(dir string, report ...func(error)) ([]variant, []string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		reportStoryError(err, report)
		return nil, []string{err.Error()}
	}
	name := filepath.Base(dir)
	if abs, err := filepath.Abs(dir); err == nil {
		name = filepath.Base(abs) // "." is the folder's own name
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	own, notes := scanFiles(dir, name, names, nil, inkFiles{}) // an author's story files
	var out []variant
	used := "" // the game the story is read from: a package, else a Unity build
	pkgs, refused := without32(packagesIn(dir, entries))
	notes = append(notes, refused...)
	pkgs, why := slimFirst(pkgs)
	pkgs, android := androidFirst(pkgs)
	for _, p := range pkgs {
		if slices.Contains(android[p], used) {
			notes = append(notes, iphoneBesideNote(p, filepath.Base(used)))
			continue
		}
		if used != "" && why[p] != "" {
			notes = append(notes, p+": "+why[p])
			continue
		}
		if used != "" {
			notes = append(notes, fmt.Sprintf("%s: ignored, as the folder's package is %s", p, filepath.Base(used)))
			continue
		}
		vs, more := scanPackage(p, name, report...)
		if notes = append(notes, more...); len(vs) > 0 {
			out, used = vs, p
		}
	}
	if used == "" { // a Unity build, unpacked here (unity.go)
		if data := unityDir(dir, report...); data != "" {
			out, used = unityVariants(data, name), data
		}
	}
	if used == "" {
		return own, append(notes, wrongExports(dir, names, own)...)
	}
	for _, v := range own { // a game's folder holds the game alone
		if v.fix == nil {
			notes = append(notes, fmt.Sprintf("%s: ignored, as the folder's story is its game, %s; put a story of your own in a folder of its own", v.file(), filepath.Base(used)))
		}
	}
	return out, notes
}

// waypointsCode is the language of a waypoints file, waypoints_XX.json,
// from its name, and whether name is one.
func waypointsCode(name string) (string, bool) {
	code, pre := strings.CutPrefix(strings.ToLower(name), "waypoints_")
	code, suf := strings.CutSuffix(code, ".json")
	return code, pre && suf && code != ""
}

// scanFiles is the variants of the story name of the files in dir with
// the names given, from pkg if they are a package's, with the
// compiled-ink files ink found in it, and notes on the files it leaves
// out.
func scanFiles(dir, name string, names []string, pkg map[string][]byte, ink inkFiles) ([]variant, []string) {
	find := func(want string) string { // a file named want, whatever its case
		if i := slices.IndexFunc(names, func(n string) bool { return strings.EqualFold(n, want) }); i >= 0 {
			return filepath.Join(dir, names[i])
		}
		return ""
	}
	var out []variant
	var notes []string
	for _, n := range names {
		code, ok := waypointsCode(n)
		if !ok || pkg == nil { // only a package's are read
			continue
		}
		id := strings.ToLower(name + "_" + code)
		out = append(out, variant{id: id, title: name, waypoints: filepath.Join(dir, n), pkg: pkg,
			categories: find("categories_" + code + ".json"), strs: find("strings_" + code + ".json"),
			engine: find(engineFile), styles: find(stylesFile)})
	}
	if len(out) == 0 && pkg != nil && len(ink.parts) > 0 {
		is, more := inkVariants(dir, name, pkg, ink)
		if notes = append(notes, more...); len(is) > 0 {
			return is, notes
		}
	}
	if len(out) == 0 {
		gs, more := graphVariants(dir, name, names, pkg)
		if notes = append(notes, more...); len(gs) > 0 {
			slices.SortFunc(gs, func(a, b variant) int { return strings.Compare(a.id, b.id) })
			return gs, notes
		}
	}
	if len(out) == 0 {
		var inks []string // an author's ink files, after the Twee ones
		if pkg == nil {
			for _, n := range names {
				if isInk(filepath.Join(dir, n)) {
					inks = append(inks, n)
				}
			}
		}
		for i, n := range slices.Concat(names, inks) { // in order of name
			ink := i >= len(names)
			if !ink && !isTwee(n) {
				continue
			}
			path := filepath.Join(dir, n)
			if strings.EqualFold(filepath.Ext(n), ".txt") && !passageIn(pkg, path) {
				if pkg == nil { // packages ship such files: no note
					notes = append(notes, path+": ignored, as it has no :: passage line, so it isn't a Twee story")
				}
				continue
			}
			stem := strings.TrimSuffix(n, filepath.Ext(n))
			id := strings.ToLower(name)
			if _, ok := langOf(stem); ok {
				id += "_" + strings.ToLower(stem[strings.LastIndexAny(stem, "_.")+1:])
			}
			if i := slices.IndexFunc(out, func(v variant) bool { return v.id == id }); i >= 0 {
				notes = append(notes, fmt.Sprintf("%s: left out: %s is story %s too", path, filepath.Base(out[i].file()), id))
				continue
			}
			code := "en" // a file in no language takes the English strings
			if _, ok := langOf(stem); ok {
				code = strings.ToLower(stem[strings.LastIndexAny(stem, "_.")+1:])
			}
			v := variant{id: id, title: name, twee: path, pkg: pkg}
			if ink {
				v.twee, v.inkOwn = "", path
			}
			if pkg != nil {
				v.strs = cmp.Or(find("strings_"+code+".xml"), find("strings_"+code+".json"))
			} else {
				v.old = strings.ToLower(stem) // an author's file, moved here from the stories folder, keeps its saves
			}
			out = append(out, v)
		}
	}
	slices.SortFunc(out, func(a, b variant) int { return strings.Compare(a.id, b.id) })
	out, notes = dropOlderCopy(out, notes)
	if pkg == nil {
		var more []string
		out, more = ownTranslations(out)
		notes = append(notes, more...)
	}
	return out, notes
}

// passageIn reports whether the file at path, in pkg or else the
// folder, has a Twee passage line, as hasPassage does.
func passageIn(pkg map[string][]byte, path string) bool {
	f, err := variant{pkg: pkg}.open(path)
	if err != nil {
		return true // let reading it report the error
	}
	defer f.Close()
	return hasPassage(f)
}

// readVariant parses a folder story's variant, with its strings file if
// it has one. A strings file that can't be read is
// reported by the story's check, and left out.
func readVariant(v variant) (*story.Story, error) {
	switch v.readerEngine() {
	case unityEngine:
		read := readUnity
		if v.unityLang != "" {
			read = readUnityLang
		}
		st, err := read(v)
		if err == nil {
			unityTitle(v, st)
			v.fixLines(st)
		}
		return st, err
	case ownEngine:
		return readOwn(v)
	case tweeEngine:
		return readTwee(v)
	case graphEngine:
		return readGraph(v)
	case inkEngine:
		return readInk(v)
	}
	if v.categories == "" {
		return nil, errors.New("no categories file for its waypoints file")
	}
	w, err := v.open(v.waypoints)
	if err != nil {
		return nil, err
	}
	defer w.Close()
	c, err := v.open(v.categories)
	if err != nil {
		return nil, err
	}
	defer c.Close()
	var strs io.Reader
	if v.strs != "" {
		f, err := v.open(v.strs)
		switch {
		case err == nil:
			defer f.Close()
			strs = f
		case !errors.Is(err, fs.ErrNotExist):
			strs = errReader{err}
		}
	}
	opt := story.WaypointsOptions{Strings: strs}
	opt.Engine, opt.Styles = v.small(v.engine), v.small(v.styles)
	var derived []string
	if v.app != nil && opt.Engine != nil { // an app of the engine's, whose code is read
		var why string
		if opt.Status, why = v.app.statusOf(); opt.Status == nil {
			opt.Status = v.lostStatus()
		}
		if opt.Status == nil {
			derived = append(derived, "derived StoryStatus: not made, as "+why)
		} else {
			what := "derived StoryStatus: the header the code shows above the story"
			if !v.app.iphone {
				what += ", its views in the app's layouts"
			}
			derived = append(derived, what)
		}
		if opt.Styles != nil {
			if f, why := v.app.facesOf(opt.Styles, v.id); f != nil {
				opt.Faces = f
				derived = append(derived, fmt.Sprintf("derived speakers' pictures: %d styles' pictures, as the code maps them, a line in no style shown as one style's", len(f.Pictures)))
			} else if code := v.app.get(); len(code.faces)+len(code.styled) > 0 && !strings.Contains(why, "maps no styles") {
				derived = append(derived, "derived speakers' pictures: not made, as "+why)
			}
		}
	}
	name := v.title
	label := v.app.label(v.id)
	if label != "" {
		name = label
	}
	st, err := story.ParseWaypointsWith(w, c, opt, name)
	if err != nil {
		return nil, err
	}
	if label != "" && st.Title == label { // the story's own StoryTitle wins: only then is the label its title
		derived = append(derived, labelTitle(st, v.id, v.app, label))
	}
	st.Derived = append(st.Derived, derived...)
	v.fixLines(st)
	return st, nil
}

// fixLines adds to st, v's story, the lines check gives on what was
// downloaded for it and on its fixes.
func (v variant) fixLines(st *story.Story) {
	st.Derived = append(st.Derived, v.fetched...)
	if v.fix == nil || v.fix.path == "" {
		return
	}
	if line, warn := v.fix.report(); warn {
		st.Notes = append(st.Notes, line)
	} else {
		st.Derived = append(st.Derived, line)
	}
}

// labelTitle titles st, package story id, which its app, app, names
// label, as appTitle says, and is the line for st.Derived that says how.
func labelTitle(st *story.Story, id string, app *pkgApp, label string) string {
	appID := ""
	if app != nil {
		appID = app.id
	}
	title, full := appTitle(knownGames, id, appID, label)
	st.Title = title
	if full {
		return "derived title: the game's full English title, built in (GAMES-CAVEATS.md), as the app's name is shorter"
	}
	return "derived title: the app's name, from its manifest, in the story's language where it has one"
}

// The files of a waypoints story's app beside its story files: its
// engine's script and its styles.
const (
	engineFile = "engine.js"
	stylesFile = "styles.json"
)

// maxSmall is the most a file read whole for what it says, engine.js or
// styles.json, may hold.
const maxSmall = 4 << 20

// small is the file at path, of v's, read whole; nil if there is none,
// or it can't be read, or it is over maxSmall.
func (v variant) small(path string) []byte {
	if path == "" {
		return nil
	}
	f, err := v.open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxSmall+1))
	if err != nil || len(b) > maxSmall {
		return nil
	}
	return b
}

// readTwee parses a package's Twee file, plus the passages it derives.
func readTwee(v variant) (*story.Story, error) {
	f, err := v.open(v.twee)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	src, err := io.ReadAll(io.LimitReader(f, int64(maxEntry)+1)) // read twice: alone, to derive, then layered
	if err != nil {
		return nil, err
	} else if uint64(len(src)) > maxEntry {
		return nil, fmt.Errorf("it is over the %d MB limit", maxEntry>>20)
	}
	base, err := story.Parse(bytes.NewReader(src), v.title)
	if err != nil {
		return nil, err
	}
	d, items := derive(v, base)
	st, err := story.ParseLayered(bytes.NewReader(src), v.title, strings.NewReader(d.Twee()))
	if err != nil {
		return nil, err
	}
	note, detail := deriveNotes(items)
	made, more := codeRules(v, st)
	switch {
	case len(made) > 0 && note != "":
		note = strings.Replace(note, " (storyengine check -v", ", "+strings.Join(made, ", ")+" (storyengine check -v", 1)
	case len(made) > 0:
		note = "derived from its package: " + strings.Join(made, ", ") + " (storyengine check -v says how)"
	}
	if note != "" {
		st.Notes = append(st.Notes, note)
	}
	st.Derived = append(detail, more...)
	v.fixLines(st)
	if len(st.Sounds()) > 0 {
		st.Sound = packageSound(v.app)
	}
	if m := mapFor(v, st); m != nil {
		st.Map = m
		st.Derived = append(st.Derived, m.summary())
	}
	return st, nil
}

// errReader is a file that can't be read: each read is its error.
type errReader struct{ err error }

func (r errReader) Read([]byte) (int, error) { return 0, r.err }

// checkVariants checks each variant of a folder story, as checkFiles does
// a file, each passage no path reaches on a line of its own if each is
// set, after notes on what it left out; it is 1 if any has a problem.
func checkVariants(label string, vs []variant, notes []string, each bool, out io.Writer) int {
	dir := "" // the folder whose story vs is
	if st, err := os.Stat(label); err == nil && st.IsDir() {
		dir = label
	} else if err == nil && isPackage(label) {
		dir = filepath.Dir(label)
	}
	refused := false // vs is empty as its package is a 32-bit iPhone app
	beside := false  // or as it is the iPhone app of a game whose Android package is read: nothing is wrong
	for _, n := range notes {
		if len(vs) == 0 && isIPhoneBesideNote(n) {
			beside = true
			shown(out, "%s\n", n)
			continue
		}
		if isOnly32Note(n) {
			if refused = len(vs) == 0; refused {
				critical(out, "%s\n", n)
			} else {
				shown(out, "%s\n", n)
			}
			continue
		}
		if isWrongExport(n) {
			shown(out, "%s\n", n)
			continue
		}
		if strings.HasSuffix(n, slimRemake) { // a slim copy's, shown at every level, as the copy should be remade
			shown(out, "%s\n", n)
			continue
		}
		fmt.Fprintln(out, n)
	}
	if dir != "" && !(isPackage(label) && isStoriesFolder(dir)) { // a package there takes no story file's id
		for _, n := range clashes(dir, vs) {
			fmt.Fprintln(out, n)
		}
	}
	if len(vs) == 0 && isPackage(label) { // one left out for another copy of its game, say
		reportSigner(label, nil, each, out)
	}
	if refused {
		return 1
	}
	if beside {
		return 0
	}
	if len(vs) == 0 {
		if isPackage(label) && dir != "" {
			critical(out, "%s: no story in it\n", label)
		} else {
			critical(out, "%s: no game package, Unity build, or Twee or ink story file in it\n", label)
		}
		return 1
	}
	code := 0
	var ids []string
	var sts []*story.Story
	read := map[string]*story.Story{}
	l, _ := out.(*checkLog)
	needs := slimCopyCheck(vs, func() []*story.Story {
		all := make([]*story.Story, len(vs))
		for i, v := range vs {
			l.story(i, len(vs))
			st, err := readVariant(v)
			reportVideos(v.label(), v, st, out)
			code = max(code, report(v.label(), st, err, each, out))
			if _, lang := langOf(v.id); st != nil && lang { // one with no language is listed apart
				read[v.id] = st
			}
			if st != nil {
				ids, sts = append(ids, v.id), append(sts, st)
			}
			all[i] = st
		}
		return all
	})
	if n := slimLeftOutNote(vs[0].archive, needs); n != "" { // shown at every level, as the copy should be remade
		shown(out, "%s\n", n)
	}
	pkgs := []string{} // the packages the stories are from
	for _, v := range vs {
		if v.archive != "" && !slices.Contains(pkgs, v.archive) {
			pkgs = append(pkgs, v.archive)
			reportSigner(v.archive, sts, each, out)
		}
	}
	if shareTitle(ids, sts) {
		how := "the title most of them have"
		if fullTitle(knownGames, sts[0].Title) {
			how = "the English one's, the game's full title"
		}
		fmt.Fprintf(out, "%s: its languages' titles differ: each is listed with %s\n", label, how)
	}
	if l != nil && len(sts) > 0 {
		l.title = sts[0].Title // the title they share
	}
	if d := releaseDates(read, slices.Sorted(maps.Keys(read))); len(d) > 1 {
		fmt.Fprintf(out, "%s: its languages' release dates differ (%s): it is listed by the earliest\n", label, strings.Join(d, ", "))
	}
	if h, all := categoryOf(read, slices.Sorted(maps.Keys(read))); len(all) > 1 {
		fmt.Fprintf(out, "%s: its languages' categories differ (%s): it is listed under %q\n", label, quoteAll(all), h)
	}
	return code
}

// clashes is a note for each variant in vs, of the folder story in dir,
// whose id a story file beside the folder has: that file is played, and
// the variant left out.
func clashes(dir string, vs []variant) []string {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil
	}
	entries, _ := os.ReadDir(filepath.Dir(abs))
	var out []string
	for _, e := range entries {
		if e.IsDir() || !isOwnStory(filepath.Join(filepath.Dir(abs), e.Name())) {
			continue
		}
		id := strings.ToLower(strings.TrimSuffix(e.Name(), filepath.Ext(e.Name())))
		if i := slices.IndexFunc(vs, func(v variant) bool { return v.id == id }); i >= 0 {
			out = append(out, fmt.Sprintf("%s: left out: %s, beside the folder, is story %s too", vs[i].file(), e.Name(), id))
		}
	}
	return out
}

// shareTitle gives a folder story's variants, sts with their ids,
// one title, so they are listed as one: the English one's if it is a
// built-in game's full title (fullTitle), else the title most of them
// have, on a tie the English one's, else the first one's. It is true if
// they had more than one.
func shareTitle(ids []string, sts []*story.Story) bool {
	if len(sts) < 2 {
		return false
	}
	n := map[string]int{}
	for _, st := range sts {
		n[st.Title]++
	}
	if len(n) == 1 {
		return false
	}
	best, english := sts[0].Title, false
	for i, id := range ids {
		if code, _ := langOf(id); code == "en" {
			best, english = sts[i].Title, true
		}
	}
	if !english || !fullTitle(knownGames, best) {
		for _, st := range sts {
			if n[st.Title] > n[best] {
				best = st.Title
			}
		}
	}
	for _, st := range sts {
		st.Title = best
	}
	return true
}

// report writes the problems in st, read from path, to out: err, or
// its problems, after what it left out by design and its extra stories,
// with each passage no path reaches on a line of its own if each is set;
// it is 1 if it has a problem.
func report(path string, st *story.Story, err error, each bool, out io.Writer) int {
	if l, ok := out.(*checkLog); ok && err == nil { // a language that can be played
		l.stories++
		l.setTitle(st.Title)
	}
	if err != nil {
		critical(out, "%s: %v\n", path, err)
		return 1
	}
	for _, n := range st.Notes {
		fmt.Fprintf(out, "%s: %s\n", path, n)
	}
	if n := st.MacroUses("img"); n > 0 && (st.Picture == nil || st.Picture.Open == nil) {
		fmt.Fprintf(out, "%s: %d <<img>> pictures left out, as no game package has them\n", path, n)
	}
	if each {
		for _, n := range st.Derived {
			fmt.Fprintf(out, "%s: %s\n", path, n)
		}
		fmt.Fprintf(out, "%s: pace: %s\n", path, paceNote(st))
	}
	for i, x := range st.Extras {
		fmt.Fprintf(out, "%s: extra story %q, from %q: %d endings\n", path, x.Text, x.Target, len(st.Extra(i).Endings()))
	}
	problems := story.Check(st)
	if each {
		problems = story.CheckEach(st)
	}
	if st.Engine != nil {
		return reportEngine(path, st, problems, out)
	}
	if len(problems) == 0 {
		fmt.Fprintf(out, "%s: ok, %d passages, %d endings\n", path, len(st.Order), len(st.Endings()))
		return 0
	}
	for _, p := range problems {
		fmt.Fprintf(out, "%s: %s\n", path, p)
	}
	return 1
}

// The sample of plays the check of an engine story runs, as the
// playthrough command would: its seed, its runs, and the most Steps a
// run takes.
const (
	sampleSeed  = 1
	sampleRuns  = 30
	sampleSteps = 10000
)

// reportEngine is the end of report for an engine story, st, with
// problems, its Check: it plays the sample, whose counts are notes and
// whose errors, ran-out ends and stuck runs are problems too. Only the
// check command runs it, never the server as it reads the stories.
func reportEngine(path string, st *story.Story, problems []string, out io.Writer) int {
	c := st.Playthrough(sampleSeed, sampleRuns, sampleSteps)
	fmt.Fprintf(out, "%s: sample of %d runs: %d of %d endings reached, %d errors, %d stuck, %d choice points never offered\n",
		path, c.Runs, c.Reached, c.Listed, c.Errors, c.Stuck, c.NeverOffered)
	counts := c.Engine.Map()
	for _, k := range slices.Sorted(maps.Keys(counts)) {
		n := counts[k]
		fmt.Fprintf(out, "%s: sample %s: %d in all, %d to %d a run\n", path, k, n.Sum, n.Min, n.Max)
	}
	if c.Errors > 0 {
		problems = append(problems, fmt.Sprintf("%d of %d sample runs end in an error or run out", c.Errors, c.Runs))
	}
	if c.Stuck > 0 {
		problems = append(problems, fmt.Sprintf("%d of %d sample runs reach no ending in %d steps", c.Stuck, c.Runs, sampleSteps))
	}
	if len(problems) == 0 {
		fmt.Fprintf(out, "%s: ok, interpreted, %d endings\n", path, len(st.Endings()))
		return 0
	}
	for _, p := range problems {
		fmt.Fprintf(out, "%s: %s\n", path, p)
	}
	return 1
}

// dropOlderCopy leaves out of a folder story's variants, vs, its Twee
// file in no language if it is an older copy of one language's: if, of
// that one alone, it has 90% or more of its passages, each a passage of
// the same name and text, line endings, trailing spaces and a byte order
// mark aside. The language's variant takes its saves, by its id and its
// old one (older), and a note says so.
func dropOlderCopy(vs []variant, notes []string) ([]variant, []string) {
	nolang := slices.IndexFunc(vs, func(v variant) bool { _, lang := langOf(v.id); return v.twee != "" && !lang })
	if nolang < 0 || len(vs) < 2 {
		return vs, notes
	}
	mine := passageHashes(vs[nolang])
	if len(mine) == 0 {
		return vs, notes
	}
	match, same := -1, 0
	for j, v := range vs {
		if _, lang := langOf(v.id); !lang || v.twee == "" {
			continue
		}
		theirs, n := passageHashes(v), 0
		for h := range mine {
			if theirs[h] {
				n++
			}
		}
		if n*10 >= len(mine)*9 {
			if match >= 0 {
				return vs, notes // a copy of two languages' is no one's
			}
			match, same = j, n
		}
	}
	if match < 0 {
		return vs, notes
	}
	code, _ := langOf(vs[match].id)
	note := fmt.Sprintf("%s: an older copy of the _%s story (%d of %d passages the same); not listed", vs[nolang].twee, code, same, len(mine))
	notes = append(notes, note)
	vs[match].older = []string{vs[nolang].id}
	if vs[nolang].old != "" {
		vs[match].older = append(vs[match].older, vs[nolang].old)
	}
	return slices.Delete(vs, nolang, nolang+1), notes
}

// passageHashes is a hash of each passage of a Twee variant's file, of
// its name and its text, line endings, trailing spaces and a byte order
// mark aside; none if it can't be read.
func passageHashes(v variant) map[[sha256.Size]byte]bool {
	f, err := v.open(v.twee)
	if err != nil {
		return nil
	}
	defer f.Close()
	st, err := story.Parse(io.LimitReader(f, int64(maxEntry)), v.id)
	if err != nil {
		return nil
	}
	out := map[[sha256.Size]byte]bool{}
	for name, p := range st.Passages {
		body := strings.ReplaceAll(strings.ReplaceAll(strings.TrimPrefix(p.Body, "\ufeff"), "\r\n", "\n"), "\r", "\n")
		lines := strings.Split(body, "\n")
		for k, l := range lines {
			lines[k] = strings.TrimRight(l, " \t")
		}
		out[sha256.Sum256([]byte(name+"\x00"+strings.TrimRight(strings.Join(lines, "\n"), "\n")))] = true
	}
	return out
}

// paceNote says st's pace, for check -v: the story's own, from its
// StorySettings, or the engine's one default.
func paceNote(st *story.Story) string {
	if st.Timing != nil {
		return "the story's own, " + st.Timing.String() + ", from StorySettings"
	}
	t := story.DefaultTiming
	return "default, " + t.String() + ", " + t.Wide.String() + " a Chinese or Japanese character, a Korean syllable two characters"
}
