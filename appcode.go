package main

import (
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/robdevops/storyengine/internal/dex"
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
}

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
						tag = slices.MaxFunc(o.Args, func(a, b string) int { return len(a) - len(b) })
					}
				case o.Call != "" && o.Known == 1 && tag != "": // a name's id, or a call between
					named = append(named, [2]string{tag, slices.MaxFunc(o.Args, func(a, b string) int { return len(a) - len(b) })})
				}
			}
			if len(rw.keys) > 0 {
				out.rewinds = append(out.rewinds, rw)
			}
			if len(named) > 0 {
				out.named = append(out.named, named)
			}
		}
	}
	return out
}
