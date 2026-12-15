package main

import (
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/robdevops/storyengine/internal/dex"
	"github.com/robdevops/storyengine/story"
)

// A Twee game's app keeps some of the rules an add-on would give in its
// compiled code, classes*.dex: appCode is what derive.go takes of it,
// each found by the shape of the code that holds it, never by a name of
// the game's. Read once for all of a package's languages.

// appCode is what a package's code says of its story.
type appCode struct {
	joined  bool          // a regular expression of two links joined by "|": choices: joined
	consts  []string      // the strings its code loads, each once
	rewinds []rewindCode  // each method that loads a rewind label's id
	named   [][][2]string // each method's speaker tags, each with the strings passed on after it is compared
	choices []varChoice   // each choice of two strings by a story variable
	dialogs [][]string    // each method's rewind dialog's label ids, by number
	resets  [][]string    // in each method, the one string passed before each call of a callee given none, "" for none first
	tags    [][]string    // each method's strings it compares another with, two or more
}

// varChoice is code that reads a story variable, name, compares it with
// value, and passes on equal if it is, other if not.
type varChoice struct{ name, value, equal, other string }

// rewindCode is a method that loads a rewind label's id.
type rewindCode struct {
	keys   []string    // the label ids it loads, in order
	pairs  [][2]string // a label id and the string passed with it to one call
	arrays [][]string  // the String[] arrays it fills
}

// rewindPrefix starts a rewind label's id in a strings file.
const rewindPrefix = "dialog_rewind_option_"

var (
	// joinedRE is the app's regular expression of two links joined by "|".
	joinedRE = regexp.MustCompile(`(?s)\\\[\\\[.*\\\]\\\].*\\\|.*\\\[\\\[.*\\\]\\\]`)
	tagRE    = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9-]*$`)
	varRE    = regexp.MustCompile(`^\$[A-Za-z_]\w*$`)
	digitsRE = regexp.MustCompile(`^\d+$`)
	numRE    = regexp.MustCompile(`^([A-Za-z_]\w*?)(\d+)$`) // a key and a number
)

// pkgApp is a package's code, read when first asked for, and its app's
// package id.
type pkgApp struct {
	id   string // the app's package id, "" if it has none
	once sync.Once
	dex  [][]byte
	code appCode
}

// get is p's appCode; nil if p is.
func (p *pkgApp) get() *appCode {
	if p == nil {
		return nil
	}
	p.once.Do(func() { p.code, p.dex = readAppCode(p.dex), nil })
	return &p.code
}

// pkgRef is the Twee story of a package's English variant, else its
// first with a language: the one the names of the speakers derived for its others follow
// (textSpeakers). Read when first asked for.
type pkgRef struct {
	once sync.Once
	v    variant
	st   *story.Story
}

// get is r's story; nil if r is, or it can't be read.
func (r *pkgRef) get() *story.Story {
	if r == nil || r.v.twee == "" {
		return nil
	}
	r.once.Do(func() {
		if f, err := r.v.open(r.v.twee); err == nil {
			r.st, _ = story.Parse(f, r.v.title)
			f.Close()
		}
	})
	return r.st
}

// readAppCode reads the dex files given. A damaged one is read as far as
// it can be.
func readAppCode(files [][]byte) appCode {
	var out appCode
	seen := map[string]bool{}
	for _, b := range files {
		f, err := dex.Read(b)
		if err != nil {
			continue
		}
		out.joined = out.joined || slices.ContainsFunc(f.Strings(), joinedRE.MatchString)
		for _, m := range f.Methods() {
			c, err := f.Code(m)
			if err != nil {
				continue
			}
			rw := rewindCode{arrays: c.Arrays}
			var named [][2]string
			var tags []string
			tag := "" // the string last compared
			for _, o := range c.Ops {
				if o.Str != "" && !seen[o.Str] {
					seen[o.Str] = true
					out.consts = append(out.consts, o.Str)
				}
				if strings.HasPrefix(o.Str, rewindPrefix) {
					rw.keys = append(rw.keys, o.Str)
				}
				for i, a := range o.Args {
					if strings.HasPrefix(a, rewindPrefix) && i+1 < len(o.Args) && o.Args[i+1] != "" {
						rw.pairs = append(rw.pairs, [2]string{a, o.Args[i+1]})
					}
				}
				switch {
				case o.Call == "Ljava/lang/String;->equals" || o.Call == "Ljava/lang/String;->equalsIgnoreCase":
					tag = ""
					if o.Known == 1 {
						tag = longest(o.Args)
						tags = append(tags, tag)
					}
				case o.Call != "" && o.Known == 1 && tag != "": // a name's id, or a call between
					named = append(named, [2]string{tag, longest(o.Args)})
				}
			}
			for i := range c.Ops {
				if ch, ok := choiceAt(c.Ops, i); ok {
					out.choices = append(out.choices, ch)
				}
			}
			if d := dialog(c.Ops); d != nil {
				out.dialogs = append(out.dialogs, d)
			}
			out.resets = append(out.resets, resets(c.Ops)...)
			if len(rw.keys) > 0 {
				out.rewinds = append(out.rewinds, rw)
			}
			if len(named) > 0 {
				out.named = append(out.named, named)
			}
			if len(tags) > 1 {
				out.tags = append(out.tags, tags)
			}
		}
	}
	return out
}

// longest is the longest of a call's arguments: the string it passes.
func longest(args []string) string {
	return slices.MaxFunc(args, func(a, b string) int { return len(a) - len(b) })
}

// past is the first of ops from i that isn't a move-result or a
// check-cast.
func past(ops []dex.Op, i int) int {
	for i < len(ops) && (ops[i].Op >= 0x0a && ops[i].Op <= 0x0c || ops[i].Op == 0x1f) {
		i++
	}
	return i
}

// loadAt is the first of ops at or after code unit at that loads a
// string, -1 if none.
func loadAt(ops []dex.Op, at uint32) int {
	return slices.IndexFunc(ops, func(x dex.Op) bool { return x.At >= at && x.Str != "" })
}

// choiceAt is the choice ops make from ops[i]: a get of a story
// variable, "$name", perhaps an if-eqz on null going where the other
// string is loaded, a number it is compared with next, and a branch on
// that, forward, the string loaded first after it and that loaded first
// where it branches to.
func choiceAt(ops []dex.Op, i int) (varChoice, bool) {
	o := ops[i]
	if !strings.HasSuffix(o.Call, "->get") || o.Known != 1 || !varRE.MatchString(longest(o.Args)) {
		return varChoice{}, false
	}
	j, null := past(ops, i+1), -1
	if j < len(ops) && ops[j].Op == 0x38 {
		null, j = j, j+1
	}
	if j+1 >= len(ops) || !digitsRE.MatchString(ops[j].Str) || ops[j+1].Known != 1 || longest(ops[j+1].Args) != ops[j].Str ||
		ops[j+1].Call != "Ljava/lang/String;->equals" && ops[j+1].Call != "Ljava/lang/String;->equalsIgnoreCase" {
		return varChoice{}, false
	}
	k := past(ops, j+2)
	if k+1 >= len(ops) || ops[k].Op != 0x38 && ops[k].Op != 0x39 || ops[k+1].Str == "" || ops[k].To <= ops[k+1].At {
		return varChoice{}, false
	}
	b := loadAt(ops, ops[k].To)
	if b < 0 {
		return varChoice{}, false
	}
	ch, other := varChoice{longest(o.Args), ops[j].Str, ops[k+1].Str, ops[b].Str}, b
	if ops[k].Op == 0x39 { // if-nez: on to the second if equal
		ch.equal, ch.other, other = ch.other, ch.equal, k+1
	}
	if null >= 0 && loadAt(ops, ops[null].To) != other {
		return varChoice{}, false
	}
	return ch, true
}

// dialog is the rewind label ids ops pass, each with a key and a number
// passed next, the same key for each, by number: nil unless each string
// passed that is the key and a number is one, numbered 0 to n-1, n two
// or more.
func dialog(ops []dex.Op) []string {
	var args []string
	for _, o := range ops {
		args = append(args, slices.DeleteFunc(slices.Clone(o.Args), func(a string) bool { return a == "" })...)
	}
	key := "" // the key, from the first label's
	for i := 1; i < len(args) && key == ""; i++ {
		if m := numRE.FindStringSubmatch(args[i]); m != nil && m[2] == "0" && strings.HasPrefix(args[i-1], "dialog_rewind_") && !strings.HasPrefix(args[i], "dialog_rewind_") {
			key = m[1]
		}
	}
	var out []string
	for i, a := range args {
		if m := numRE.FindStringSubmatch(a); m != nil && m[1] == key {
			if i == 0 || !strings.HasPrefix(args[i-1], "dialog_rewind_") || m[2] != strconv.Itoa(len(out)) {
				return nil
			}
			out = append(out, args[i-1])
		}
	}
	if len(out) < 2 {
		return nil
	}
	return out
}

// resets is, for each callee ops call two or more times, passing a
// string none of them, the string passed before each call, "" for none
// before the first: where each passes but one, the first one or none.
func resets(ops []dex.Op) [][]string {
	calls := map[string][]int{}
	for i, o := range ops {
		if o.Call != "" {
			calls[o.Call] = append(calls[o.Call], i)
		}
	}
	var out [][]string
	for _, r := range slices.Sorted(maps.Keys(calls)) {
		at := calls[r]
		if len(at) < 2 || slices.ContainsFunc(at, func(i int) bool { return ops[i].Known > 0 }) {
			continue
		}
		var seg []string
		from := 0
		for k, i := range at {
			var s []string
			for _, o := range ops[from:i] {
				for _, a := range o.Args {
					if a != "" {
						s = append(s, a)
					}
				}
			}
			if len(s) > 1 || len(s) == 0 && k > 0 {
				seg = nil
				break
			}
			seg, from = append(seg, strings.Join(s, "")), i+1
		}
		if seg != nil {
			out = append(out, seg)
		}
	}
	return out
}
