package main

import (
	"bufio"
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/robdevops/storyengine/story"
)

// A node-graph story (story/nge.go) is a game package whose assets/
// hold, in folders, the story's .nge file in each language, the
// interface strings tables, Localization.xml, and the engine's settings,
// game.cfg. Its lines
//
//	localization.language.CODE.path=FOLDER/SUB
//
// name each language's strings folder, the root one, with no SUB, being
// the default's; the story files' folders are named as those SUBs.

// The files of a node-graph story: its story files' extension, its
// strings tables' name and its engine's settings' name, in lower case.
const (
	graphExt    = ".nge"
	sheetFile   = "localization.xml"
	graphConfig = "game.cfg"
)

// graphAliases are other names for a language's folder, by the code
// langs has, that only a node-graph story's folders are read with.
var graphAliases = map[string]string{"jp": "ja"}

// graphLangs is what a node-graph story's game.cfg says of its
// languages: the language of each folder named in it, the root folder's,
// and each language's strings folder.
type graphLangs struct {
	folder map[string]string // a folder's name → its language
	root   string            // the root folder's language, "" for none
	strs   map[string]string // a language → its strings folder, the last one named
	def    string            // the default strings folder, "" if none is named
}

// readGraphConfig reads the languages a node-graph story's game.cfg
// names. A language whose folder is the root one is the root story
// file's, unless it has a folder of its own: the first such, the
// default aside.
func readGraphConfig(b []byte) graphLangs {
	g := graphLangs{folder: map[string]string{}, strs: map[string]string{}}
	type entry struct{ code, path string }
	var es []entry
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		k, v, ok := strings.Cut(strings.TrimSpace(sc.Text()), "=")
		if !ok {
			continue
		}
		rest, ok := strings.CutPrefix(strings.TrimSpace(k), "localization.language.")
		code, ok2 := strings.CutSuffix(rest, ".path")
		v = strings.Trim(strings.TrimSpace(v), "/")
		if !ok || !ok2 || code == "" || strings.Contains(code, ".") || v == "" {
			continue
		}
		es = append(es, entry{strings.ToLower(code), v})
		g.strs[strings.ToLower(code)] = v
	}
	g.def = g.strs["default"]
	if g.def == "" { // else the folder most others are in
		n := map[string]int{}
		for _, e := range es {
			n[path.Dir(e.path)]++
		}
		for _, d := range slices.Sorted(maps.Keys(n)) {
			if n[d] > n[g.def] {
				g.def = d
			}
		}
	}
	for _, e := range es {
		if e.code == "default" || path.Dir(e.path) != g.def {
			continue
		}
		if l, ok := findLang(e.code); ok {
			if _, dup := g.folder[strings.ToLower(path.Base(e.path))]; !dup {
				g.folder[strings.ToLower(path.Base(e.path))] = l.code
			}
		}
	}
	for _, e := range es {
		if e.code == "default" || e.path != g.def {
			continue
		}
		l, ok := findLang(e.code)
		if ok && !slices.Contains(slices.Collect(maps.Values(g.folder)), l.code) {
			g.root = l.code
			break
		}
	}
	return g
}

// graphLang is the language of a folder of a node-graph story's files,
// named folder: as game.cfg names it, else by its name.
func (g graphLangs) graphLang(folder string) (string, bool) {
	folder = strings.ToLower(folder)
	if c, ok := g.folder[folder]; ok {
		return c, true
	}
	if c, ok := graphAliases[folder]; ok {
		folder = c
	}
	l, ok := findLang(folder)
	return l.code, ok
}

// graphVariants is the variants of the node-graph story name among the
// files names, paths in dir, from pkg if they are a package's, with
// addOn finding each one's add-on, and notes on the files it leaves out.
// The story files are the .nge files of the name most of them have; the
// one in the folder nearest the top is the root language's.
func graphVariants(dir, name string, names []string, pkg map[string][]byte, addOn func(stem, id string) string) ([]variant, []string) {
	var nges, sheets []string
	cfg := ""
	byBase := map[string]int{}
	for _, n := range names {
		n = filepath.ToSlash(n)
		base := strings.ToLower(path.Base(n))
		switch {
		case !strings.Contains(n, "/"):
		case strings.HasSuffix(base, graphExt) && len(base) > len(graphExt):
			nges = append(nges, n)
			byBase[base]++
		case base == sheetFile:
			sheets = append(sheets, n)
		case base == graphConfig && (cfg == "" || strings.Count(n, "/") < strings.Count(cfg, "/")):
			cfg = n
		}
	}
	if len(nges) == 0 {
		return nil, nil
	}
	main := ""
	for _, b := range slices.Sorted(maps.Keys(byBase)) {
		if byBase[b] > byBase[main] {
			main = b
		}
	}
	full := func(n string) string { return filepath.Join(dir, filepath.FromSlash(n)) }
	var g graphLangs
	if cfg != "" {
		g = readGraphConfig(variant{pkg: pkg}.small(full(cfg)))
	}
	var notes []string
	var files []string
	for _, n := range nges {
		if strings.ToLower(path.Base(n)) == main {
			files = append(files, n)
		} else {
			notes = append(notes, fmt.Sprintf("%s: left out, as the story's node-graph files are named %s", full(n), path.Base(files0(nges, main))))
		}
	}
	top := slices.MinFunc(files, func(a, b string) int { return cmp.Compare(strings.Count(a, "/"), strings.Count(b, "/")) })
	rootDir := path.Dir(top)
	if allIn := func(d string) bool { // a story with no root file: its folders' parent
		return !slices.ContainsFunc(files, func(n string) bool { return path.Dir(path.Dir(n)) != d })
	}; len(files) > 1 && allIn(path.Dir(rootDir)) {
		if _, ok := g.graphLang(path.Base(rootDir)); ok {
			rootDir = path.Dir(rootDir)
		}
	}
	rootLang := g.root
	if cfg == "" { // the root file is English, unless a folder is
		rootLang = "en"
		for _, n := range files {
			if c, ok := g.graphLang(path.Base(path.Dir(n))); ok && c == "en" && path.Dir(n) != rootDir {
				rootLang = ""
			}
		}
	}
	findSheet := func(folder string) string { // the strings table in folder, relative to assets/
		i := slices.IndexFunc(sheets, func(s string) bool { return strings.EqualFold(path.Dir(s), folder) })
		if i < 0 {
			return ""
		}
		return full(sheets[i])
	}
	sheetDir := g.def
	if sheetDir == "" && len(sheets) > 0 {
		sheetDir = path.Dir(slices.MinFunc(sheets, func(a, b string) int { return cmp.Compare(strings.Count(a, "/"), strings.Count(b, "/")) }))
	}
	var out []variant
	for _, n := range files {
		code, folder := rootLang, ""
		if d := path.Dir(n); d != rootDir {
			if path.Dir(d) != rootDir {
				notes = append(notes, full(n)+": left out, as it is two folders below the story's root file")
				continue
			}
			folder = path.Base(d)
			c, ok := g.graphLang(folder)
			if !ok {
				notes = append(notes, fmt.Sprintf("%s: left out, as its folder, %s, is no language's", full(n), folder))
				continue
			}
			code = c
		}
		id := strings.ToLower(name)
		if code != "" {
			id += "_" + code
		}
		if i := slices.IndexFunc(out, func(v variant) bool { return v.id == id }); i >= 0 {
			notes = append(notes, fmt.Sprintf("%s: left out: %s is story %s too", full(n), out[i].nge, id))
			continue
		}
		v := variant{id: id, title: name, nge: full(n), pkg: pkg, addOn: addOn("", id)}
		switch {
		case code != "" && g.strs[code] != "":
			v.loc = findSheet(g.strs[code])
		case folder != "" && sheetDir != "":
			v.loc = findSheet(path.Join(sheetDir, folder))
		}
		if sheetDir != "" {
			v.locDefault = findSheet(sheetDir)
		}
		if v.loc == "" {
			v.loc = v.locDefault
		}
		out = append(out, v)
	}
	return out, notes
}

// files0 is the first of names whose base name, in lower case, is base.
func files0(names []string, base string) string {
	i := slices.IndexFunc(names, func(n string) bool { return strings.ToLower(path.Base(n)) == base })
	if i < 0 {
		return base
	}
	return names[i]
}

// readGraph parses a node-graph story's variant, with its strings
// tables and its add-on if it has them. Its title is its app's name,
// if the package gives one.
func readGraph(v variant) (*story.Story, error) {
	f, err := v.open(v.nge)
	if err != nil {
		return nil, err
	}
	defer f.Close()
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
	var opt story.NGEOptions
	for _, s := range []struct {
		path string
		to   *io.Reader
	}{{v.loc, &opt.Strings}, {v.locDefault, &opt.Fallback}} {
		if s.path == "" || s.path == v.loc && s.to == &opt.Fallback {
			continue
		}
		r, err := v.open(s.path)
		switch {
		case err == nil:
			defer r.Close()
			*s.to = r
		case !errors.Is(err, fs.ErrNotExist):
			*s.to = errReader{err}
		}
	}
	name := v.title
	var derived []string
	label := v.app.label(v.id)
	if label != "" {
		name = label
	}
	st, err := story.ParseNGE(f, opt, name, adds...)
	if err != nil {
		return nil, err
	}
	if label != "" && st.Title == label { // the story's own StoryTitle wins: only then is the label its title
		derived = append(derived, "derived title: the app's name, from its manifest, in the story's language where it has one")
	}
	st.Derived = append(st.Derived, derived...)
	return st, nil
}
