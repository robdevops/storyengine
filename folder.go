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
// (unity.go), with its add-ons beside it. Each language XX of its story
// is the story NAME_XX, its add-on FILE_XX.add.twee, named after the
// story file in the package, else NAME_XX.add.twee. A package's story is
// Twee files in its assets/, or the waypoints/categories JSON format,
// waypoints_XX.json and categories_XX.json for each language XX with
// strings_XX.json if it has one, or a node-graph story (graph.go). Story
// files beside the game are left out, as are waypoints files and an
// app's assets/ copied out of a package (looseWaypointsNote,
// unpackedNote): a slim copy of the package takes their place.
//
// An author's folder holds Twee files (.twee, .tw or .txt) and no game:
// a file whose name ends in a language, FILE_XX.txt or FILE.XX.txt, is
// the story NAME_XX, and one with none is the story NAME, so an author's
// files keep their own names in a folder named after the story. Its
// add-on is beside it, FILE_XX.add.twee, as for a story file, else
// NAME_XX.add.twee. A .txt file with no "::" passage line (notes, a
// licence) is left out.

// variant is one language of a folder story: its id, and its files.
type variant struct {
	archive    string // package path for startup caching
	id, title  string
	waypoints  string            // "" for a Twee file's
	categories string            // "" if it has none
	strs       string            // its strings file, "" if it has none
	engine     string            // a waypoints story's app's engine.js, "" if it has none
	styles     string            // and its styles.json
	addOn      string            // "" if it has none
	twee       string            // its Twee file, "" for waypoints
	nge        string            // its node-graph file (graph.go), "" for others
	loc        string            // a node-graph story's strings table in its language, "" if it has none
	locDefault string            // and in the default language
	old        string            // a Twee file's id were it in the stories folder itself
	older      []string          // the ids of the Twee file in no language that is an older copy of this one, if any (dropOlderCopy)
	pkg        map[string][]byte // its files, by path, if they are a package's
	app        *pkgApp           // its package's code, if it is a package's
	ref        *pkgRef           // its package's story other languages' speaker names follow, if it is a package's
	fix        *fixSet           // its fix file's fixes, if it is a package's and has one (fix.go)
	fetched    []string          // lines on the fix files downloaded for it (remote.go), for check -v
	unity      string            // its Unity build's data folder, or ZIP!DIR for one in a zip (unity.go); "" for others
}

// variantEngine identifies the reader that produces a variant's story.
type variantEngine string

const (
	unityEngine     variantEngine = "unity"
	tweeEngine      variantEngine = "twee"
	graphEngine     variantEngine = "graph"
	waypointsEngine variantEngine = "waypoints"
)

func (v variant) readerEngine() variantEngine {
	switch {
	case v.unity != "":
		return unityEngine
	case v.twee != "":
		return tweeEngine
	case v.nge != "":
		return graphEngine
	default:
		return waypointsEngine
	}
}

// file is the variant's story file: its waypoints or Twee file.
func (v variant) file() string { return cmp.Or(v.twee, v.waypoints, v.nge, v.unity) }

// folderVariants is the variants of the folder story in dir, by id.
func folderVariants(dir string) []variant {
	vs, _ := scanFolder(dir)
	return vs
}

// isTwee reports whether a file's name is a Twee story file's, not an
// add-on's.
func isTwee(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".twee", ".tw", ".txt":
		return !isAddOn(name)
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
// story, else its Unity build; story files beside the game are left out.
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
	find := func(want string) string { // a file in dir named want, whatever its case
		for _, e := range entries {
			if !e.IsDir() && strings.EqualFold(e.Name(), want) {
				return filepath.Join(dir, e.Name())
			}
		}
		return ""
	}
	addOn := func(stem, id string) string { // the file's own add-on, else the id's, else the only one for its language
		return cmp.Or(find(cmp.Or(stem, id)+addOnExt), find(id+addOnExt), onlyAddOn(dir, names, id))
	}
	own, notes := scanFiles(dir, name, names, nil, addOn) // an author's story files
	if n := unpackedNote(dir); n != "" {
		notes = append(notes, n)
	}
	var out []variant
	used := "" // the game the story is read from: a package, else a Unity build
	for _, p := range packagesIn(dir, entries) {
		if used != "" {
			notes = append(notes, fmt.Sprintf("%s: ignored, as the folder's package is %s", p, filepath.Base(used)))
			continue
		}
		vs, more := scanPackage(p, name, addOn, report...)
		if notes = append(notes, more...); len(vs) > 0 {
			out, used = vs, p
		}
	}
	if used == "" { // a Unity build, unpacked here (unity.go)
		if data := unityDir(dir, report...); data != "" {
			out, used = []variant{unityVariant(data, name, addOn)}, data
		}
	}
	if used == "" {
		return own, notes
	}
	for _, v := range own { // a game's folder holds the game and its add-ons alone
		notes = append(notes, fmt.Sprintf("%s: ignored, as the folder's story is its game, %s; put a story of your own in a folder of its own", v.twee, filepath.Base(used)))
	}
	return out, notes
}

// onlyAddOn is the one add-on among names in dir for id's language,
// whatever the rest of its name: one whose name ends in the same
// language code as id, or, for an id with no language, the one with
// none. Two or more such files give nothing, as does none.
func onlyAddOn(dir string, names []string, id string) string {
	code, _ := langOf(id)
	found := ""
	for _, n := range names {
		stem, ok := strings.CutSuffix(strings.ToLower(n), addOnExt)
		if !ok {
			continue
		}
		if c, _ := langOf(stem); c != code {
			continue
		}
		if found != "" {
			return ""
		}
		found = filepath.Join(dir, n)
	}
	return found
}

// waypointsCode is the language of a waypoints file, waypoints_XX.json,
// from its name, and whether name is one.
func waypointsCode(name string) (string, bool) {
	code, pre := strings.CutPrefix(strings.ToLower(name), "waypoints_")
	code, suf := strings.CutSuffix(code, ".json")
	return code, pre && suf && code != ""
}

// looseWaypointsNote is the note on a folder, dir, holding waypoints
// files of its own, copied out of a package: they are not read, and a
// package, or a slim copy of one, takes their place.
func looseWaypointsNote(dir string) string {
	return fmt.Sprintf("%s: %s: put the game's package in the folder in their place, or a slim copy of it (%s)",
		dir, looseWaypoints, slimHint(dir))
}

// looseWaypoints begins the note on a folder of waypoints files.
const looseWaypoints = "its waypoints_XX.json files are ignored, as a folder of waypoints files is no longer read"

// scanFiles is the variants of the story name of the files in dir with
// the names given, from pkg if they are a package's, with addOn finding
// each one's add-on by its file's stem and its id, and notes on the files
// it leaves out.
func scanFiles(dir, name string, names []string, pkg map[string][]byte, addOn func(stem, id string) string) ([]variant, []string) {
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
		if !ok {
			continue
		}
		if pkg == nil { // copied out of a package: no longer read
			if len(notes) == 0 {
				notes = append(notes, looseWaypointsNote(dir))
			}
			continue
		}
		id := strings.ToLower(name + "_" + code)
		out = append(out, variant{id: id, title: name, waypoints: filepath.Join(dir, n), pkg: pkg,
			categories: find("categories_" + code + ".json"), strs: find("strings_" + code + ".json"), addOn: addOn("", id),
			engine: find(engineFile), styles: find(stylesFile)})
	}
	if len(out) == 0 {
		gs, more := graphVariants(dir, name, names, pkg, addOn)
		if notes = append(notes, more...); len(gs) > 0 {
			slices.SortFunc(gs, func(a, b variant) int { return strings.Compare(a.id, b.id) })
			return gs, notes
		}
	}
	if len(out) == 0 {
		for _, n := range names { // in order of name
			if !isTwee(n) {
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
				notes = append(notes, fmt.Sprintf("%s: left out: %s is story %s too", path, filepath.Base(out[i].twee), id))
				continue
			}
			code := "en" // a file in no language takes the English strings
			if _, ok := langOf(stem); ok {
				code = strings.ToLower(stem[strings.LastIndexAny(stem, "_.")+1:])
			}
			v := variant{id: id, title: name, twee: path, pkg: pkg, addOn: addOn(stem, id), old: strings.ToLower(stem)}
			if pkg != nil {
				v.strs = find("strings_" + code + ".xml")
			}
			out = append(out, v)
		}
	}
	slices.SortFunc(out, func(a, b variant) int { return strings.Compare(a.id, b.id) })
	out, notes = dropOlderCopy(out, notes)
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

// readVariant parses a folder story's variant, with its strings file and
// its add-on if it has them. A strings file that can't be read is
// reported by the story's check, and left out.
func readVariant(v variant) (*story.Story, error) {
	switch v.readerEngine() {
	case unityEngine:
		return readUnity(v)
	case tweeEngine:
		return readTwee(v)
	case graphEngine:
		return readGraph(v)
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
	var adds []io.Reader
	if v.addOn != "" {
		a, err := os.Open(v.addOn)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		if err == nil {
			defer a.Close()
			adds = append(adds, a)
		}
	}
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
			derived = append(derived, "derived StoryStatus: not made, as "+why)
		} else {
			derived = append(derived, "derived StoryStatus: the header the code shows above the story, its views in the app's layouts")
		}
		if opt.Styles != nil {
			if f, why := v.app.facesOf(opt.Styles); f != nil {
				opt.Faces = f
				derived = append(derived, fmt.Sprintf("derived speakers' pictures: %d styles' pictures, as the code maps them, a line in no style shown as one style's", len(f.Pictures)))
			} else if len(v.app.get().faces) > 0 && !strings.Contains(why, "maps no styles") {
				derived = append(derived, "derived speakers' pictures: not made, as "+why)
			}
		}
	}
	name := v.title
	label := v.app.label(v.id)
	if label != "" {
		name = label
	}
	st, err := story.ParseWaypointsWith(w, c, opt, name, adds...)
	if err != nil {
		return nil, err
	}
	if label != "" && st.Title == label { // the story's own StoryTitle wins: only then is the label its title
		derived = append(derived, "derived title: the app's name, from its manifest, in the story's language where it has one")
	}
	st.Derived = append(st.Derived, derived...)
	st.Derived = append(st.Derived, v.fetched...)
	if v.fix != nil {
		if line, warn := v.fix.report(); warn {
			st.Notes = append(st.Notes, line)
		} else {
			st.Derived = append(st.Derived, line)
		}
	}
	return st, nil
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

// readTwee parses a folder story's Twee file, with its add-on if it
// has one, plus, for a package's story, the passages it derives.
func readTwee(v variant) (*story.Story, error) {
	f, err := v.open(v.twee)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var add []byte
	var adds []io.Reader
	if v.addOn != "" {
		if add, err = os.ReadFile(v.addOn); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		if err == nil {
			adds = append(adds, bytes.NewReader(add))
		}
	}
	if v.pkg == nil {
		return story.Parse(f, v.title, adds...)
	}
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
	if story.AddOnPassage(add, "StorySpeakers") != nil { // the add-on's speakers replace those derived, and their default
		d.DefaultSpeaker = ""
		items = slices.DeleteFunc(items, func(it item) bool { return it.name == "default speaker" })
	}
	layer := d.Twee()
	if sp := story.AddOnPassage(add, "StorySettings"); sp != nil && len(d.Settings()) > 0 {
		adds = append(adds, strings.NewReader(mergeSettings(sp.Body, d.Settings())))
	}
	st, err := story.ParseLayered(bytes.NewReader(src), v.title, strings.NewReader(layer), adds...)
	if err != nil {
		return nil, err
	}
	note, detail := deriveNotes(items, layer, add, st)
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
	if m := mapFor(v, st); m != nil {
		st.Map = m
		st.Derived = append(st.Derived, m.summary())
	}
	return st, nil
}

// errReader is a file that can't be read: each read is its error.
type errReader struct{ err error }

func (r errReader) Read([]byte) (int, error) { return 0, r.err }

// variantOfFile is the variant of a folder story that path, its add-on,
// belongs to, or, in the stories folder, of a package there that path is
// the add-on of.
func variantOfFile(path string) (variant, bool) {
	dir := filepath.Dir(path)
	of := func(vs []variant) (variant, bool) {
		for _, v := range vs {
			if v.addOn != "" && strings.EqualFold(filepath.Base(v.addOn), filepath.Base(path)) {
				return v, true
			}
		}
		return variant{}, false
	}
	if !isStoriesFolder(dir) {
		return of(folderVariants(dir))
	}
	ds, _ := droppedIn(dir, nil) // an add-on of a package there
	for _, d := range ds {
		if vs, _ := scanPackage(d.path, d.id, d.addOn); len(vs) > 0 {
			if v, ok := of(vs); ok {
				return v, true
			}
		}
	}
	return variant{}, false
}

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
	for _, n := range notes {
		fmt.Fprintln(out, n)
	}
	if dir != "" && !(isPackage(label) && isStoriesFolder(dir)) { // a package there takes no story file's id
		for _, n := range clashes(dir, vs) {
			fmt.Fprintln(out, n)
		}
	}
	if len(vs) == 0 {
		if isPackage(label) && dir != "" {
			critical(out, "%s: no story in it\n", label)
		} else {
			critical(out, "%s: no game package, Unity build or Twee story file in it\n", label)
		}
		return 1
	}
	code := 0
	var ids []string
	var sts []*story.Story
	read := map[string]*story.Story{}
	for _, v := range vs {
		st, err := readVariant(v)
		code = max(code, report(v.file(), st, err, each, out))
		if _, lang := langOf(v.id); st != nil && lang { // one with no language is listed apart
			read[v.id] = st
		}
		if st != nil {
			ids, sts = append(ids, v.id), append(sts, st)
		}
	}
	if shareTitle(ids, sts) {
		fmt.Fprintf(out, "%s: its languages' titles differ: each is listed with the title most of them have\n", label)
	}
	if l, ok := out.(*checkLog); ok && len(sts) > 0 {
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
		if e.IsDir() || !isTwee(e.Name()) {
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
// one title, so they are listed as one: the title most of them have, on
// a tie the English one's, else the first one's. It is true if they had
// more than one.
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
	best := sts[0].Title
	for i, id := range ids {
		if code, _ := langOf(id); code == "en" {
			best = sts[i].Title
		}
	}
	for _, st := range sts {
		if n[st.Title] > n[best] {
			best = st.Title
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
	if n := st.MacroUses("img") + st.MacroUses("offerimg"); n > 0 && (st.Picture == nil || st.Picture.Open == nil) {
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
	if len(problems) == 0 {
		fmt.Fprintf(out, "%s: ok, %d passages, %d endings\n", path, len(st.Order), len(st.Endings()))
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
// old one (older), and a note says so, and that its add-on is not used.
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
	if a := vs[nolang].addOn; a != "" {
		note += fmt.Sprintf(", nor its add-on, %s", filepath.Base(a))
	}
	notes = append(notes, note)
	vs[match].older = []string{vs[nolang].id, vs[nolang].old}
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
// StorySettings or an add-on, or the engine's one default.
func paceNote(st *story.Story) string {
	if st.Timing != nil {
		return "the story's own, " + st.Timing.String() + ", from StorySettings"
	}
	t := story.DefaultTiming
	return "default, " + t.String() + ", " + t.Wide.String() + " a Chinese or Japanese character, a Korean syllable two characters"
}
