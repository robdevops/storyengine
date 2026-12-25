package main

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
)

// Translations of an author's own story file (ownstory.go): a file
// FILE.fix.XX.json beside it, FILE its whole name, of the kind
// "translation", as a package's is (fix.go), makes the story in language
// XX from it. Its fingerprints are of FILE's text, in whatever language
// that is; what it leaves out is as in FILE, or in the author's file in
// the language its "base" names. With an address to fetch them from
// (remote.go), a language with no such file, nor a story file of its own,
// takes the translation the index there lists for FILE.

// ownTranslations adds to vs, an author's files of one story, those their
// translations make, and is them by id, with notes on the fix files left
// out.
func ownTranslations(vs []variant) ([]variant, []string) {
	vs = slices.Clone(vs)
	var made []variant
	var notes []string
	hand := make([]map[string]string, len(vs)) // each file's translations beside it, which win over any downloaded
	for i, v := range vs {
		hand[i] = fixFilesOf(v.file())
	}
	for i, v := range vs {
		files := maps.Clone(hand[i])
		if _, from := cutLang(v.id); from != "" {
			var fetched map[string]string
			fetched, vs[i].fetched = remote.ownFixesFor(v.file(), func(code string) bool {
				in := func(id string) bool { return sameLang(id, code) }
				return slices.ContainsFunc(slices.Concat(vs, made), func(o variant) bool { return in(o.id) }) ||
					slices.ContainsFunc(hand, func(files map[string]string) bool {
						return slices.ContainsFunc(slices.Collect(maps.Keys(files)), func(c string) bool { return in("_" + c) })
					})
			})
			maps.Copy(files, fetched)
		}
		for _, code := range slices.Sorted(maps.Keys(files)) {
			note := func(format string, args ...any) {
				notes = append(notes, files[code]+": ignored, as "+fmt.Sprintf(format, args...))
			}
			has := func(id string) bool { return sameLang(id, code) }
			ff, err := readFixFile(files[code], code)
			_, known := findLang(code)
			stem, from := cutLang(v.id)
			in := slices.IndexFunc(vs, func(o variant) bool { return has(o.id) })
			twin := slices.IndexFunc(made, func(o variant) bool { return has(o.id) })
			switch {
			case err != nil:
				note("%v", err)
				continue
			case ff.Kind != kindTranslation:
				note("it isn't a translation: correct the story file itself")
				continue
			case !known:
				note("storyengine doesn't know the language code %q", code)
				continue
			case from == "":
				note("%s doesn't say its own language: name it %s_en%s if it is in English", filepath.Base(v.file()), strings.TrimSuffix(filepath.Base(v.file()), filepath.Ext(v.file())), filepath.Ext(v.file()))
				continue
			case in >= 0:
				note("%s is the story in that language", filepath.Base(vs[in].file()))
				continue
			case twin >= 0:
				note("%s is the story in that language", filepath.Base(made[twin].fix.path))
				continue
			}
			f := &fixSet{path: files[code], lang: code, made: true, from: filepath.Base(v.file()), hasEn: true}
			t := v
			if base := strings.ToLower(ff.Base); base != "" && !sameLang(v.id, base) {
				b := slices.IndexFunc(vs, func(o variant) bool { return sameLang(o.id, base) && (o.inkOwn != "") == (v.inkOwn != "") })
				if b < 0 {
					note("the story has no file in %q, its base", ff.Base)
					continue
				}
				t, f.base, f.made = vs[b], base, false
				f.from = filepath.Base(t.file())
			}
			if v.inkOwn != "" {
				f.ti, f.ei, f.read = []string{t.inkOwn}, []string{v.inkOwn}, f.rawOpen
			} else {
				f.tt, f.et = t.twee, v.twee
			}
			t.id, t.title = stem+v.id[len(stem):len(stem)+1]+code, v.title
			t.old, t.older, t.fetched, t.fix = "", nil, nil, f
			if hand[i][code] == "" { // downloaded, by the file's name alone: perhaps for another story of that name
				if f.apply(); f.counts.applied == 0 {
					note("none of its lines is for this story")
					continue
				}
			}
			made = append(made, t)
		}
	}
	vs = append(vs, made...)
	slices.SortStableFunc(vs, func(a, b variant) int { return strings.Compare(a.id, b.id) })
	return vs, notes
}
