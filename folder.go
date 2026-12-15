package main

import (
	"bufio"
	"cmp"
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

// A folder story is a folder, NAME, of waypoints_XX.json and
// categories_XX.json for each language XX, in the waypoints/categories
// JSON format, with strings_XX.json if it has one: each language is a
// story, NAME_XX, titled NAME. Its add-on is NAME_XX.add.twee in the
// folder.
//
// A folder of Twee files (.twee, .tw or .txt) is a folder story too: a
// file whose name ends in a language, FILE_XX.txt or FILE.XX.txt, is the
// story NAME_XX, and one with none is the story NAME, so a game's files
// keep their own names in a folder named after the game. Its add-on is
// beside it, FILE_XX.add.twee, as for a story file. A .txt file with no
// "::" passage line (notes, a licence) is left out. A folder with
// waypoints files is read as those alone.

// variant is one language of a folder story: its id, and its files.
type variant struct {
	id, title  string
	waypoints  string // "" for a Twee file's
	categories string // "" if it has none
	strs       string // its strings file, "" if it has none
	addOn      string // "" if it has none
	twee       string // its Twee file, "" for waypoints
	old        string // a Twee file's id were it in the stories folder itself
}

// file is the variant's story file: its waypoints or Twee file.
func (v variant) file() string { return cmp.Or(v.twee, v.waypoints) }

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

// hasPassage reports whether the file at path has a Twee passage line,
// one starting with "::", so a .txt file of notes or a licence beside a
// game's story files is not taken for a story.
func hasPassage(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return true // let reading it report the error
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<24)
	for sc.Scan() {
		if strings.HasPrefix(strings.TrimLeft(strings.TrimPrefix(sc.Text(), "\ufeff"), " \t"), "::") {
			return true
		}
	}
	return sc.Err() != nil
}

// scanFolder is the variants of the folder story in dir, by id, and
// notes on the files in it that it leaves out.
func scanFolder(dir string) ([]variant, []string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil
	}
	name := filepath.Base(dir)
	if abs, err := filepath.Abs(dir); err == nil {
		name = filepath.Base(abs) // "." is the folder's own name
	}
	find := func(want string) string { // a file in dir named want, whatever its case
		for _, e := range entries {
			if !e.IsDir() && strings.EqualFold(e.Name(), want) {
				return filepath.Join(dir, e.Name())
			}
		}
		return ""
	}
	var out []variant
	for _, e := range entries {
		lower := strings.ToLower(e.Name())
		code, pre := strings.CutPrefix(lower, "waypoints_")
		code, suf := strings.CutSuffix(code, ".json")
		if e.IsDir() || !pre || !suf || code == "" {
			continue
		}
		id := strings.ToLower(name + "_" + code)
		out = append(out, variant{id: id, title: name, waypoints: filepath.Join(dir, e.Name()),
			categories: find("categories_" + code + ".json"), strs: find("strings_" + code + ".json"), addOn: find(id + addOnExt)})
	}
	var notes []string
	if len(out) > 0 {
		for _, e := range entries {
			if !e.IsDir() && isTwee(e.Name()) {
				notes = append(notes, filepath.Join(dir, e.Name())+": ignored, as the folder's story is its waypoints files")
			}
		}
	} else {
		for _, e := range entries { // in order of name, as ReadDir gives them
			if e.IsDir() || !isTwee(e.Name()) {
				continue
			}
			path := filepath.Join(dir, e.Name())
			if strings.EqualFold(filepath.Ext(e.Name()), ".txt") && !hasPassage(path) {
				notes = append(notes, path+": ignored, as it has no :: passage line, so it isn't a Twee story")
				continue
			}
			stem := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
			id := strings.ToLower(name)
			if _, ok := langOf(stem); ok {
				id += "_" + strings.ToLower(stem[strings.LastIndexAny(stem, "_.")+1:])
			}
			if i := slices.IndexFunc(out, func(v variant) bool { return v.id == id }); i >= 0 {
				notes = append(notes, fmt.Sprintf("%s: left out: %s is story %s too", path, filepath.Base(out[i].twee), id))
				continue
			}
			add := find(stem + addOnExt)
			out = append(out, variant{id: id, title: name, twee: path, addOn: add, old: strings.ToLower(stem)})
		}
	}
	slices.SortFunc(out, func(a, b variant) int { return strings.Compare(a.id, b.id) })
	return out, notes
}

// readVariant parses a folder story's variant, with its strings file and
// its add-on if it has them. A strings file that can't be read is
// reported by the story's check, and left out.
func readVariant(v variant) (*story.Story, error) {
	if v.twee != "" {
		return readTwee(v)
	}
	if v.categories == "" {
		return nil, errors.New("no categories file for its waypoints file")
	}
	w, err := os.Open(v.waypoints)
	if err != nil {
		return nil, err
	}
	defer w.Close()
	c, err := os.Open(v.categories)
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
		f, err := os.Open(v.strs)
		switch {
		case err == nil:
			defer f.Close()
			strs = f
		case !errors.Is(err, fs.ErrNotExist):
			strs = errReader{err}
		}
	}
	return story.ParseWaypointsStrings(w, c, strs, v.title, adds...)
}

// readTwee parses a folder story's Twee file, with its add-on if it
// has one.
func readTwee(v variant) (*story.Story, error) {
	f, err := os.Open(v.twee)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if v.addOn == "" {
		return story.Parse(f, v.title)
	}
	a, err := os.Open(v.addOn)
	if errors.Is(err, fs.ErrNotExist) {
		return story.Parse(f, v.title)
	}
	if err != nil {
		return nil, err
	}
	defer a.Close()
	return story.Parse(f, v.title, a)
}

// errReader is a file that can't be read: each read is its error.
type errReader struct{ err error }

func (r errReader) Read([]byte) (int, error) { return 0, r.err }

// unpairedStrings is the strings files in dir with no waypoints file of
// their language, which are ignored.
func unpairedStrings(dir string, vs []variant) []string {
	entries, _ := os.ReadDir(dir)
	var out []string
	for _, e := range entries {
		lower := strings.ToLower(e.Name())
		if e.IsDir() || !strings.HasPrefix(lower, "strings_") || !strings.HasSuffix(lower, ".json") {
			continue
		}
		if !slices.ContainsFunc(vs, func(v variant) bool { return strings.EqualFold(filepath.Base(v.strs), e.Name()) }) {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	return out
}

// variantOfFile is the variant of a folder story that path, its
// waypoints file or its add-on, belongs to.
func variantOfFile(path string) (variant, bool) {
	for _, v := range folderVariants(filepath.Dir(path)) {
		for _, f := range []string{v.waypoints, v.categories, v.strs, v.addOn, v.twee} {
			if f != "" && strings.EqualFold(filepath.Base(f), filepath.Base(path)) {
				return v, true
			}
		}
	}
	return variant{}, false
}

// checkVariants checks each variant of a folder story, as checkFiles does
// a file, each passage no path reaches on a line of its own if each is
// set; it is 1 if any has a problem.
func checkVariants(label string, vs []variant, each bool, out io.Writer) int {
	if len(vs) == 0 {
		fmt.Fprintf(out, "%s: no waypoints_XX.json or Twee story file in it\n", label)
		return 1
	}
	if st, err := os.Stat(label); err == nil && st.IsDir() {
		for _, f := range unpairedStrings(label, vs) {
			fmt.Fprintf(out, "%s: ignored, as there's no waypoints file in its language\n", f)
		}
		_, notes := scanFolder(label)
		for _, n := range notes {
			fmt.Fprintln(out, n)
		}
		for _, n := range clashes(label, vs) {
			fmt.Fprintln(out, n)
		}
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
		if st != nil && v.twee != "" {
			ids, sts = append(ids, v.id), append(sts, st)
		}
	}
	if shareTitle(ids, sts) {
		fmt.Fprintf(out, "%s: its languages' titles differ: each is listed with the title most of them have\n", label)
	}
	if d := releaseDates(read, slices.Sorted(maps.Keys(read))); len(d) > 1 {
		fmt.Fprintf(out, "%s: its languages' release dates differ (%s): it is listed by the earliest\n", label, strings.Join(d, ", "))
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

// shareTitle gives a folder story's Twee variants, sts with their ids,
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
	if err != nil {
		fmt.Fprintf(out, "%s: %v\n", path, err)
		return 1
	}
	for _, n := range st.Notes {
		fmt.Fprintf(out, "%s: %s\n", path, n)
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
