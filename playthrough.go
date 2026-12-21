package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/robdevops/storyengine/story"
)

type trialRow struct {
	// title, file (the base name of its package or story file) and
	// lang (its language code, "" if it has none) name the row in the
	// table, and extra is its number among its story's extra stories,
	// 0 for the story itself; none is saved.
	title, file, lang string
	extra             int
	SHA256            string `json:"sha256"`
	Index             int    `json:"story"`
	// Variant names the story within its archive by a hash of its
	// language and, for an extra story, its start, so no identifier is
	// saved: -compare matches rows by it, as Index changes when a story
	// is added before another.
	Variant string `json:"variant,omitempty"`
	story.Counts
}

// variantKey is the Variant of story id, of an extra story of it
// starting at passage extra, if extra isn't "". An id is the archive's
// name and then its language, so only the language is kept: renaming
// the archive doesn't change its rows' Variants.
func variantKey(id, extra string) string {
	key, _ := langOf(id)
	if extra != "" {
		key += "\x00" + extra
	}
	return sha256Hex([]byte(key))[:variantKeyLen]
}

// variantKeyLen is how many hex digits of the hash a Variant keeps.
const variantKeyLen = 16

type trialReport struct {
	Format int        `json:"format"`
	Seed   uint64     `json:"seed"`
	Runs   int        `json:"runs_per_story"`
	Steps  int        `json:"steps"`
	Rows   []trialRow `json:"results"`
}

// playthroughUsage is playthrough's usage line.
const playthroughUsage = "usage: storyengine playthrough STORY|FOLDER [-runs 100] [-seed 1] [-steps 10000] [-hash] [-json] [-o FILE] [-compare FILE]"

// playthrough runs the stories and writes the table to out, or with
// -json the results as JSON alone; then the comparison, which with
// -json goes to errOut, as do the messages, so out holds only JSON.
func playthrough(args []string, out, errOut io.Writer) int {
	r := trialReport{Format: 1}
	f := flag.NewFlagSet("playthrough", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	f.Uint64Var(&r.Seed, "seed", 1, "")
	f.IntVar(&r.Runs, "runs", 100, "")
	f.IntVar(&r.Steps, "steps", 10000, "")
	dest := f.String("o", "", "")
	compare := f.String("compare", "", "")
	hash := f.Bool("hash", false, "")
	asJSON := f.Bool("json", false, "")
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		args = append(append([]string{}, args[1:]...), args[0])
	}
	err := f.Parse(args)
	msgs := out
	if *asJSON || (err != nil && err != flag.ErrHelp) { // Parse may stop before -json
		msgs = errOut
	}
	if err != nil || f.NArg() != 1 || r.Runs < 1 || r.Steps < 1 {
		fmt.Fprintln(msgs, playthroughUsage)
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	path := filepath.Clean(f.Arg(0))
	info, err := os.Stat(path)
	if err != nil || (!info.IsDir() && !info.Mode().IsRegular()) {
		fmt.Fprintln(msgs, "cannot read input")
		return 1
	}
	if info.IsDir() && *dest == "" {
		*dest = filepath.Join(path, "playthrough-results.json")
	}
	var old *trialReport
	// Never replace an unrelated file, even if the caller chose it with -o.
	for _, file := range []string{*dest, *compare} {
		if file == "" {
			continue
		}
		data, err := os.ReadFile(file)
		if errors.Is(err, os.ErrNotExist) && file != *compare {
			continue
		}
		var before trialReport
		if err != nil || json.Unmarshal(data, &before) != nil || before.Format != r.Format || len(before.Rows) == 0 {
			fmt.Fprintln(msgs, "cannot read previous results")
			return 1
		}
		old = &before
	}
	fixes, err := newRemote(os.Getenv("STORY_TRANSLATIONS"), nil)
	if err != nil {
		fmt.Fprintln(msgs, "invalid STORY_TRANSLATIONS")
		return 1
	}
	prev := remote
	remote = fixes
	defer func() { remote = prev }()
	if err := r.collect(path, info.IsDir()); err != nil || len(r.Rows) == 0 {
		fmt.Fprintln(msgs, "cannot read story collection or no stories found")
		return 1
	}
	if *asJSON {
		if err := r.encode(out); err != nil {
			fmt.Fprintln(msgs, "cannot write results")
			return 1
		}
		r.printComparison(msgs, old)
	} else {
		r.print(out, old, *hash)
	}
	if *dest != "" {
		if err := r.save(*dest); err != nil {
			fmt.Fprintln(msgs, "cannot save results")
			return 1
		}
	}
	for _, row := range r.Rows {
		if row.Errors+row.Stuck > 0 {
			return 1
		}
	}
	return 0
}

// encode writes the results as the results file holds them.
func (r *trialReport) encode(w io.Writer) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(r)
}

func (r *trialReport) save(path string) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".playthrough-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = r.encode(f)
	if closeErr := f.Close(); err != nil {
		return err
	} else if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

// Walk collections one package at a time, including multiple versions of
// the same app. Unlike the live server, do not drop duplicate app IDs.
func (r *trialReport) collect(path string, dir bool) error {
	if !dir {
		if isPackage(path) {
			vs, _ := packageVariants(path)
			if len(vs) == 0 {
				vs, _ = standalonePackage(path)
			}
			return r.variants(path, vs)
		}
		id := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		st, err := readStory(path, id)
		return r.add(fileDigest(path), filepath.Base(path), id, st, err)
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}
	packages := packagesIn(path, entries)
	if len(packages) > 0 {
		drops, _ := droppedIn(path, nil)
		byPath := map[string]dropped{}
		for _, d := range drops {
			byPath[d.path] = d
		}
		for _, pkg := range packages {
			var vs []variant
			if len(packages) == 1 && !isStoriesFolder(path) {
				vs, _ = scanFolder(path)
			} else if d, ok := byPath[pkg]; ok {
				vs, _ = scanPackage(pkg, d.id)
			} else {
				vs, _ = standalonePackage(pkg)
			}
			if err := r.variants(pkg, vs); err != nil {
				return err
			}
		}
	}
	for _, e := range entries {
		p := filepath.Join(path, e.Name())
		if e.IsDir() {
			if isUnityData(p) {
				sum, err := unityChecksum(p)
				if err != nil {
					return err
				}
				v := unityVariant(p, filepath.Base(path))
				st, err := readVariant(v)
				if err := r.add(sum, e.Name(), v.id, st, err); err != nil {
					return err
				}
				continue
			}
			if strings.HasPrefix(e.Name(), ".") {
				continue
			}
		} else if !e.Type().IsRegular() || !isTwee(e.Name()) || strings.EqualFold(filepath.Ext(p), ".txt") && !passageIn(nil, p) {
			continue
		}
		if err := r.collect(p, e.IsDir()); err != nil {
			return err
		}
	}
	return nil
}

func (r *trialReport) variants(path string, vs []variant) error {
	sum, file := fileDigest(path), filepath.Base(path)
	if len(vs) == 0 {
		return r.add(sum, file, "", nil, errors.New("no variants"))
	}
	for _, v := range vs {
		st, err := readVariant(v)
		if err := r.add(sum, file, v.id, st, err); err != nil {
			return err
		}
	}
	return nil
}

func (r *trialReport) add(sum, file, id string, st *story.Story, err error) error {
	if sum == "" {
		return errors.New("no checksum")
	}
	index := 1
	for _, row := range r.Rows {
		if row.SHA256 == sum {
			index++
		}
	}
	lang, _ := langOf(id)
	row := trialRow{file: file, lang: lang, SHA256: sum, Index: index, Variant: variantKey(id, "")}
	if err != nil || st == nil {
		row.Counts = story.Counts{Errors: 1}
		r.Rows = append(r.Rows, row)
		return nil
	}
	row.title, row.Counts = displayTitle(st.Title), st.Playthrough(r.Seed, r.Runs, r.Steps)
	r.Rows = append(r.Rows, row)
	for i := range st.Extras {
		extra := st.Extra(i)
		row.title, row.Index, row.extra = displayTitle(extra.Title), index+i+1, i+1
		row.Variant, row.Counts = variantKey(id, extra.Start), extra.Playthrough(r.Seed, r.Runs, r.Steps)
		r.Rows = append(r.Rows, row)
	}
	return nil
}

// rowKey is what -compare matches a row by: its archive and its story,
// by Variant where both reports have one, else by Index; n counts the
// rows before it with the same, so none is lost.
type rowKey struct {
	sum, variant string
	index, n     int
}

// keys is the rowKey of each of rows.
func keys(rows []trialRow, byVariant bool) []rowKey {
	out := make([]rowKey, len(rows))
	seen := map[rowKey]int{}
	for i, v := range rows {
		k := rowKey{sum: v.SHA256}
		if byVariant {
			k.variant = v.Variant
		} else {
			k.index = v.Index
		}
		k.n = seen[k]
		seen[k]++
		out[i] = k
	}
	return out
}

// haveVariants reports whether every row of rows has a Variant: a
// report saved before them has none.
func haveVariants(rows []trialRow) bool {
	return !slices.ContainsFunc(rows, func(v trialRow) bool { return v.Variant == "" })
}

// checksumLen is how many hex digits of a package's SHA-256 the
// table's Checksum column shows: the start of the results file's sha256.
const checksumLen = 12

// language is a row's Language cell: its language code, "-" if it has
// none, and for an extra story its number, as "en, extra 1".
func (v trialRow) language() string {
	lang := v.lang
	if lang == "" {
		lang = "-"
	}
	if v.extra > 0 {
		lang += fmt.Sprintf(", extra %d", v.extra)
	}
	return lang
}

// cellTitle is a row's title on one line, with | escaped for Markdown.
func (v trialRow) cellTitle() string {
	title := strings.Join(strings.Fields(v.title), " ")
	if title == "" {
		title = "Untitled"
	}
	return strings.ReplaceAll(title, "|", `\|`)
}

// print writes the table and, if old isn't nil, the comparison with it.
func (r *trialReport) print(out io.Writer, old *trialReport, hash bool) {
	r.printTable(out, hash)
	r.printComparison(out, old)
}

// printTable writes a Markdown table of the rows for each package or
// story file, headed by its file name. Columns are padded by display
// width, so wide characters line up in a terminal.
func (r *trialReport) printTable(out io.Writer, hash bool) {
	fmt.Fprintf(out, "Seed %d, %d runs per story, %d steps per run\n", r.Seed, r.Runs, r.Steps)
	headings := []string{"Language", "Title", "Runs", "Endings reached/listed", "Errors", "Stuck", "Never offered"}
	if hash {
		headings = append([]string{"Checksum"}, headings...)
	}
	// left is how many columns, from the first, are text, not counts.
	left := len(headings) - 5
	widths := make([]int, len(headings))
	for i, heading := range headings {
		widths[i] = displayWidth(heading)
	}
	rows := make([][]string, 0, len(r.Rows))
	for _, v := range r.Rows {
		row := []string{
			v.language(), v.cellTitle(), fmt.Sprint(v.Runs),
			fmt.Sprintf("%d/%d", v.Reached, v.Listed), fmt.Sprint(v.Errors),
			fmt.Sprint(v.Stuck), fmt.Sprint(v.NeverOffered),
		}
		if hash {
			row = append([]string{v.SHA256[:min(checksumLen, len(v.SHA256))]}, row...)
		}
		for i, cell := range row {
			widths[i] = max(widths[i], displayWidth(cell))
		}
		rows = append(rows, row)
	}
	printRow := func(row []string) {
		for i, cell := range row {
			pad := strings.Repeat(" ", widths[i]-displayWidth(cell))
			if i < left {
				fmt.Fprint(out, "| ", cell, pad, " ")
			} else {
				fmt.Fprint(out, "| ", pad, cell, " ")
			}
		}
		fmt.Fprintln(out, "|")
	}
	for i, row := range rows {
		v := r.Rows[i]
		if i == 0 || v.file != r.Rows[i-1].file || v.SHA256 != r.Rows[i-1].SHA256 {
			fmt.Fprintf(out, "\n### %s\n\n", strings.Join(strings.Fields(v.file), " "))
			printRow(headings)
			for j, width := range widths {
				if j < left {
					fmt.Fprint(out, "|", strings.Repeat("-", width+2))
				} else {
					fmt.Fprint(out, "|", strings.Repeat("-", width+1), ":")
				}
			}
			fmt.Fprintln(out, "|")
		}
		printRow(row)
	}
}

// printComparison writes how the counts changed since old, if it isn't
// nil: a line for each story whose counts changed, named as in the
// table, and the totals.
func (r *trialReport) printComparison(out io.Writer, old *trialReport) {
	if old == nil {
		return
	}
	if r.Seed != old.Seed || r.Steps != old.Steps || r.Runs != old.Runs {
		fmt.Fprintln(out, "\nComparison skipped: different seed, runs or step limit.")
		return
	}
	byVariant := haveVariants(old.Rows) && haveVariants(r.Rows)
	before := map[rowKey]story.Counts{}
	for i, k := range keys(old.Rows, byVariant) {
		before[k] = old.Rows[i].Counts
	}
	changed, added := 0, 0
	now := keys(r.Rows, byVariant)
	for i, v := range r.Rows {
		k := now[i]
		b, ok := before[k]
		delete(before, k)
		if !ok {
			added++
			continue
		}
		if b != v.Counts {
			changed++
			fmt.Fprintf(out, "\n%s (%s, %s) changes: runs %+d, reached %+d, listed %+d, errors %+d, stuck %+d, never offered %+d\n", v.cellTitle(), v.file, v.language(), v.Runs-b.Runs, v.Reached-b.Reached, v.Listed-b.Listed, v.Errors-b.Errors, v.Stuck-b.Stuck, v.NeverOffered-b.NeverOffered)
		}
	}
	fmt.Fprintf(out, "\nChanged %d, added %d, removed %d\n", changed, added, len(before))
}

// A second version of an app in one collection may have no drop-in ID.
func standalonePackage(path string) ([]variant, []string) {
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	return scanPackage(path, name)
}

// An unpacked build has no archive. Hash relative paths and file digests
// in lexical order so moving the build does not change its key.
func unityChecksum(dir string) (string, error) {
	h := sha256.New()
	err := filepath.WalkDir(dir, func(path string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.Type().IsRegular() {
			sum := fileDigest(path)
			if sum == "" {
				return errors.New("unreadable build")
			}
			fmt.Fprintf(h, "%q %s\n", filepath.ToSlash(strings.TrimPrefix(path, dir)), sum)
		}
		return nil
	})
	return fmt.Sprintf("%x", h.Sum(nil)), err
}
