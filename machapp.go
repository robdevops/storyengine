package main

import (
	"regexp"
	"slices"
	"strings"

	"github.com/robdevops/storyengine/internal/machocode"
)

// An iPhone app's compiled code gives some of the rules an Android app's
// does (appcode.go), each found here too by the shape of the code that
// holds it. A Swift app's names for its strings file's ids are the cases
// of an enum: one function gives each case's id by its number, another
// passes its first argument on to it and looks the id up, and the rest
// of the code calls that one with a number.

var fillRE = regexp.MustCompile(`\$[A-Za-z_]\w*`) // a word of a string the code puts another in the place of

// machRef is a string or, if id, a strings file's id, as code uses it.
type machRef struct {
	s  string
	id bool
}

// readMach adds to c what the 64-bit code of b, an iPhone app's
// executable, says; nothing if it has none that can be read.
func (c *appCode) readMach(b []byte) {
	fns, err := machocode.Read(b)
	if err != nil {
		return
	}
	enums := map[uint64][]string{} // the ids by number, of each function giving or looking one up
	var tables [][]string
	for _, f := range fns {
		if f.Cases != nil {
			enums[f.At] = f.Cases
			tables = append(tables, f.Cases)
		}
	}
	for _, f := range fns {
		if f.Cases != nil {
			continue
		}
		for _, o := range f.Ops {
			if ids := enums[o.Call]; ids != nil && o.Pass {
				enums[f.At] = ids
				break
			}
		}
	}
	id := func(o machocode.Op) string {
		if ids := enums[o.Call]; o.Call != 0 && o.Num >= 0 && o.Num < len(ids) {
			return ids[o.Num]
		}
		return ""
	}
	for _, f := range fns {
		var refs []machRef
		var sets []machocode.Op
		name := "" // the story variable last named
		for _, o := range f.Ops {
			switch {
			case o.Set:
				sets = append(sets, o)
			case o.Then != 0 && name != "" && !strings.ContainsFunc(o.Str, notWord):
				ch := varChoice{name: name, value: o.Str}
				for _, to := range []struct {
					at uint64
					id *string
				}{{o.Then, &ch.equal}, {o.Else, &ch.other}} {
					for _, p := range f.Path(to.at) {
						if *to.id = id(p); *to.id != "" {
							break
						}
					}
				}
				if ch.equal != "" && ch.other != "" {
					c.choices = append(c.choices, ch)
				}
			case o.Call != 0:
				if s := id(o); s != "" {
					refs = append(refs, machRef{s, true})
				}
			case o.Str != "":
				if varRE.MatchString(o.Str) {
					name = o.Str
				}
				refs = append(refs, machRef{o.Str, false})
			}
		}
		for _, ids := range tables {
			var named [][2]string
			for _, o := range sets {
				if o.Num < len(ids) && ids[o.Num] != "" {
					named = append(named, [2]string{o.Str, ids[o.Num]})
				}
			}
			if len(named) > 1 {
				c.named = append(c.named, named)
			}
		}
		for i, r := range refs[:max(0, len(refs)-1)] {
			if next := refs[i+1]; !r.id && next.id && varRE.MatchString(r.s) {
				c.fills = append(c.fills, [2]string{r.s, next.s})
			}
		}
		if rw, ok := machRewind(refs); ok {
			c.rewinds = append(c.rewinds, rw)
		}
	}
}

// notWord is whether r isn't a letter or digit of ASCII.
func notWord(r rune) bool {
	return (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9')
}

// machRewind is what a function whose strings and ids are refs says of
// rewind labels, in one of three shapes: each label but the first has a
// string before it, its passage; or the labels are listed again and
// again, each time one fewer, each list but the last after the string
// that must have been reached for its last label; or the first label's
// id, and a pattern of the others' ids by number, with strings between
// (loose).
func machRewind(refs []machRef) (rewindCode, bool) {
	var rw rewindCode
	type list struct {
		before string
		labels []string
	}
	var lists []list
	first, pattern := -1, -1
	for i, r := range refs {
		if !strings.Contains(r.s, rewindPrefix) { // an app of two stories has a word before it, for one's
			continue
		}
		if !r.id {
			switch r.s {
			case rewindPrefix + "1":
				first = i
			case rewindPrefix + "%ld", rewindPrefix + "%d", rewindPrefix + "%lu":
				pattern = i
			}
			continue
		}
		before := ""
		if i > 0 && !refs[i-1].id {
			before = refs[i-1].s
		}
		if n := len(lists); n == 0 || before != "" || slices.Contains(lists[n-1].labels, r.s) {
			lists = append(lists, list{before: before})
		}
		l := &lists[len(lists)-1]
		l.labels = append(l.labels, r.s)
	}
	if first >= 0 && pattern > first {
		rw.keys = []string{rewindPrefix + "1"}
		for _, r := range refs[first+1 : pattern] {
			rw.loose = append(rw.loose, r.s)
		}
		return rw, true
	}
	if len(lists) < 2 {
		return rw, false
	}
	if all := lists[0].labels; len(all) == len(lists) && len(all) > 1 { // fewer each time
		for i, l := range lists {
			n := len(all) - i
			if !slices.Equal(l.labels, all[:n]) || n > 1 && l.before == "" {
				return rw, false
			}
			if n > 1 {
				rw.pairs = append([][2]string{{all[n-1], l.before}}, rw.pairs...)
			}
		}
		rw.keys = all
		return rw, true
	}
	for i, l := range lists {
		if len(l.labels) != 1 || slices.Contains(rw.keys, l.labels[0]) {
			return rewindCode{}, false
		}
		rw.keys = append(rw.keys, l.labels[0])
		if i > 0 {
			rw.pairs = append(rw.pairs, [2]string{l.labels[0], l.before})
		}
	}
	return rw, true
}
