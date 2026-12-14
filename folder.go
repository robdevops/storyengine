package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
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

// variant is one language of a folder story: its id, and its files.
type variant struct {
	id, title  string
	waypoints  string
	categories string // "" if it has none
	strs       string // its strings file, "" if it has none
	addOn      string // "" if it has none
}

// folderVariants is the variants of the folder story in dir, by id.
func folderVariants(dir string) []variant {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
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
	slices.SortFunc(out, func(a, b variant) int { return strings.Compare(a.id, b.id) })
	return out
}

// readVariant parses a folder story's variant, with its strings file and
// its add-on if it has them. A strings file that can't be read is
// reported by the story's check, and left out.
func readVariant(v variant) (*story.Story, error) {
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
		for _, f := range []string{v.waypoints, v.categories, v.strs, v.addOn} {
			if f != "" && strings.EqualFold(filepath.Base(f), filepath.Base(path)) {
				return v, true
			}
		}
	}
	return variant{}, false
}

// checkVariants checks each variant of a folder story, as checkFiles does
// a file; it is 1 if any has a problem.
func checkVariants(label string, vs []variant, out io.Writer) int {
	if len(vs) == 0 {
		fmt.Fprintf(out, "%s: no waypoints_XX.json in it\n", label)
		return 1
	}
	if st, err := os.Stat(label); err == nil && st.IsDir() {
		for _, f := range unpairedStrings(label, vs) {
			fmt.Fprintf(out, "%s: ignored, as there's no waypoints file in its language\n", f)
		}
	}
	code := 0
	for _, v := range vs {
		st, err := readVariant(v)
		code = max(code, report(v.waypoints, st, err, out))
	}
	return code
}

// report writes the problems in st, read from path, to out: err, or
// its problems, after what it left out by design; it is 1 if it has a
// problem.
func report(path string, st *story.Story, err error, out io.Writer) int {
	if err != nil {
		fmt.Fprintf(out, "%s: %v\n", path, err)
		return 1
	}
	for _, n := range st.Notes {
		fmt.Fprintf(out, "%s: %s\n", path, n)
	}
	problems := story.Check(st)
	if len(problems) == 0 {
		fmt.Fprintf(out, "%s: ok, %d passages, %d endings\n", path, len(st.Order), len(st.Endings()))
		return 0
	}
	for _, p := range problems {
		fmt.Fprintf(out, "%s: %s\n", path, p)
	}
	return 1
}
