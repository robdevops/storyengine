package main

import (
	"errors"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/robdevops/storyengine/internal/arsc"
	"github.com/robdevops/storyengine/internal/dex"
	"github.com/robdevops/storyengine/internal/dexvm"
	"github.com/robdevops/storyengine/internal/machocode"
	"github.com/robdevops/storyengine/story"
)

// A Twee game's app keeps some of the rules a story's special passages
// would give in its compiled code, classes*.dex: appCode is what
// derive.go takes of it, each found by the shape of the code that holds
// it, never by a name of the game's. Read once for all of a package's
// languages.

// appCode is what a package's code says of its story.
type appCode struct {
	joined  bool               // a regular expression of two links joined by "|": choices: joined
	consts  []string           // the strings its code loads, each once
	rewinds []rewindCode       // each method that loads a rewind label's id
	named   [][][2]string      // each method's speaker tags, each with the strings passed on after it is compared
	untold  string             // the speaker of a line with no tag, where lostRules has it; "" if not known
	choices []varChoice        // each choice of two strings by a story variable
	dialogs [][]string         // each method's rewind dialog's label ids, by number
	resets  [][]string         // in each method, the one string passed before each call of a callee given none, "" for none first
	fills   [][2]string        // each "$word" of a string an iPhone app's code puts another in the place of, with that one's id
	tags    [][]string         // each method's strings it compares another with, two or more
	macros  []codeMacro        // each macro the code runs, <<name n>>
	pics    []codePicture      // each rule by which the list shows a picture
	status  statusCode         // the header above the story
	styled  []styleFace        // each rule by which an iPhone app's list shows a picture for a line's style
	faces   []map[string]int64 // in each method that puts two or more, the numbers it puts in a map, by their string keys
	gets    map[string]bool    // the strings the code gets from a map by
	titled  map[string]bool    // the strings the code looks up, alone, where it titles a notification
}

// codeMacro is a macro the app's code runs: a line <<name n>> matches a
// regular expression of the code's, whose group is read as a whole
// number and passed to a method of the story's class, prog, or, if err
// isn't nil, one that can't be run.
type codeMacro struct {
	name string
	prog ruleCode
	err  error
}

// codePicture is a rule by which the app's list shows a picture: a line
// with marker in it, its text with the marker replaced by nothing, and
// the picture whose resource id, or in an iPhone app name, the method
// prog returns, or, if err isn't nil, one that can't be run.
type codePicture struct {
	marker string
	prog   ruleCode
	err    error
	names  []string // the strings an iPhone app's holds, the pictures' names among them
}

// varChoice is code that reads a story variable, name, compares it with
// value, and passes on equal if it is, other if not.
type varChoice struct{ name, value, equal, other string }

// rewindCode is a method that loads a rewind label's id.
type rewindCode struct {
	keys   []string    // the label ids it loads, in order
	pairs  [][2]string // a label id and the string passed with it to one call
	arrays [][]string  // the String[] arrays it fills
	// loose is, in an iPhone app's, the strings it loads between the
	// first label's id and the pattern of the others', an array's of
	// passages among them.
	loose []string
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

// isJoined is whether s matches joinedRE. Strings without the
// literal pieces every match holds are passed over before the regular
// expression is run, as nearly all of a dex file's are.
func isJoined(s string) bool {
	return strings.Contains(s, `\|`) && strings.Contains(s, `\[\[`) && strings.Contains(s, `\]\]`) && joinedRE.MatchString(s)
}

// pkgApp is a package's code, read when first asked for, and its app's
// package id.
type pkgApp struct {
	id   string // the app's package id, "" if it has none
	once sync.Once
	dex  [][]byte // its code, if given here rather than by readDex; dropped once its code is read (get)
	// readDex reads its code, its classes*.dex files, when first asked
	// for; nil if it is given in dex.
	readDex func() [][]byte
	// noScreens is whether none of its package's stories is one whose
	// map mapFor reads, a Twee story: then get reads no screens, as no
	// map asks for them, and screenCode is nil.
	noScreens bool
	iphone    bool // whether it is an iPhone app, of whose code less is read (machapp.go)
	code      appCode
	// open reads a file of the app beside its assets/, by its path in
	// the app, "res/…", at most limit bytes; nil if it can't.
	open  func(name string, limit uint64) ([]byte, error)
	tOnce sync.Once
	table *arsc.Table // its resources.arsc, read when first asked for; nil if it has none that can be read
	// list reads the files of the app whose paths start with prefix, at
	// most limit bytes in all; nil if it can't.
	list   func(prefix string, limit uint64) [][]byte
	lOnce  sync.Once
	layout [][]byte // its layouts, read when first asked for
	// files opens the app's files, its split APKs' too; nil if it can't.
	files func() *appFiles
	// screens is its code's buttons that open a screen of its own, and
	// that code, kept for mapScreen, read with its code (get), from the
	// same dex files; nil if it has none, or noScreens.
	screens *screenCode
	mOnce   sync.Once
	mapped  *mapScreen    // its map screen, read when first asked for, an iPhone app's with its code; nil if it has none
	pairs   [][][2]string // the lists of pairs beside an iPhone app's code, if that can't be read (machocode.Pairs)
	rOnce   sync.Once
	pOnce   sync.Once
	pics    map[string]bool // an iPhone app's pictures' files, read when first asked for
	cOnce   sync.Once
	named   map[string]bool // the pictures an iPhone app's asset catalog has, read when first asked for
	rTable  *arsc.Table     // its resource table with its split APKs', read when first asked for
}

// maxTable is the most an app's resources.arsc may hold.
const maxTable = 16 << 20

// resources is p's resource table; nil if it has none that can be read.
func (p *pkgApp) resources() *arsc.Table {
	if p == nil || p.open == nil {
		return nil
	}
	p.tOnce.Do(func() {
		if b, err := p.open("resources.arsc", maxTable); err == nil {
			p.table, _ = arsc.Read(b)
		}
	})
	return p.table
}

// get is p's appCode; nil if p is. Its screens are read with it, unless
// noScreens, and its dex files are then dropped: read apart, as two
// lazy reads, a package that only ever asks for one would keep the dex
// files for as long as its stories hold the app.
func (p *pkgApp) get() *appCode {
	if p == nil {
		return nil
	}
	p.once.Do(func() {
		dex := p.dex
		if p.readDex != nil {
			dex = p.readDex()
		}
		p.code = readAppCode(dex)
		if !p.noScreens {
			p.screens = readScreenCode(dex)
		}
		if p.iphone && !p.noScreens {
			for _, b := range dex {
				if p.mapped == nil && isMach(b) {
					p.mapped = p.readIPAMap(b)
				}
			}
			if p.mapped == nil && p.code.unread() {
				for _, b := range dex {
					if isMach(b) {
						p.pairs = append(p.pairs, machocode.Pairs(b)...)
					}
				}
				p.mapped = p.lostMapScreen()
			}
		}
		p.dex, p.readDex = nil, nil
	})
	return &p.code
}

// screenCode is p's code's buttons that open a screen of its own; nil
// if p is, or it has none, or noScreens.
func (p *pkgApp) screenCode() *screenCode {
	if p.get() == nil {
		return nil
	}
	return p.screens
}

// pkgRef is the Twee story of a package's English variant, else its
// first with a language: the one the names of the speakers derived for its others follow
// (textSpeakers). Read when first asked for, with its lines, which
// each of its other languages compares, and the names of its speakers
// by each list of tags asked for, worked out once for them all.
type pkgRef struct {
	once  sync.Once
	v     variant
	st    *story.Story
	lines *story.Lines

	mu    sync.Mutex
	names map[string][]string // SpeakerNames, by its tags joined by NUL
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
		if r.st != nil {
			r.lines = r.st.Lines()
		}
	})
	return r.st
}

// speakerNames is r's story's SpeakerNames(tags), lines its Lines; nil
// if r's story is.
func (r *pkgRef) speakerNames(tags []string) (names []string, lines *story.Lines) {
	if r.get() == nil {
		return nil, nil
	}
	key := strings.Join(tags, "\x00")
	r.mu.Lock()
	defer r.mu.Unlock()
	names, ok := r.names[key]
	if !ok {
		names = r.lines.SpeakerNames(tags)
		if r.names == nil {
			r.names = map[string][]string{}
		}
		r.names[key] = names
	}
	return slices.Clone(names), r.lines
}

// libraryPrefixes start the names of classes of common libraries apps
// carry in their dex files: the Android framework and its support
// libraries, the Java and Kotlin standard libraries, Google's and
// Firebase's, and widely used third-party ones for networking, JSON,
// logging, crash reports, analytics, ads, attribution, reactive
// streams, event buses and dependency injection.
// None is ever a game's own code, so readAppCode reads none of their
// methods. A publisher's or studio's own namespace is never listed, as a
// game's code can share it.
var libraryPrefixes = []string{
	"Landroid/", "Landroidx/", "Lcom/android/", "Ldalvik/",
	"Ljava/", "Ljavax/", "Lsun/", "Lkotlin/", "Lkotlinx/",
	"Lorg/intellij/", "Lorg/jetbrains/",
	"Lcom/google/", "Lcom/firebase/",
	"Lorg/apache/", "Lorg/mozilla/", "Lorg/json/", "Lorg/slf4j/", "Lorg/springframework/",
	"Lokio/", "Lokhttp3/", "Lretrofit2/", "Lcom/squareup/",
	"Lcom/jayway/", "Lnet/minidev/", "Lcom/fasterxml/",
	"Lio/fabric/", "Lcom/crashlytics/", "Lcom/flurry/", "Lcom/kochava/",
	"Lcom/mobileapptracker/", "Lcom/kontagent/", "Lcom/playhaven/",
	"Lcom/facebook/", "Lcom/amazon/", "Lio/reactivex/", "Lrx/",
	"Lcom/upsight/", "Lcom/fuse/", "Lcom/tune/", "Lde/greenrobot/",
	"Lbutterknife/", "Ltimber/", "Ldagger/",
}

// isLibrary is whether class, a class's name, is in a library of
// libraryPrefixes.
func isLibrary(class string) bool {
	return slices.ContainsFunc(libraryPrefixes, func(p string) bool { return strings.HasPrefix(class, p) })
}

// readAppCode reads the dex files given, all but their library code
// (isLibrary). A damaged one is read as far as it can be.
func readAppCode(files [][]byte) appCode {
	var out appCode
	var ss statusShapes
	seen := map[string]bool{}
	for _, b := range files {
		if isMach(b) {
			out.joined = out.joined || machJoined(b)
			out.readMach(b)
			out.readObjC(b)
			out.readSwift(b)
			continue
		}
		f, err := dex.Read(b)
		if err != nil {
			continue
		}
		out.joined = out.joined || slices.ContainsFunc(f.Strings(), isJoined)
		var sh shapes
		for _, m := range f.Methods() {
			if isLibrary(m.Class) {
				continue
			}
			c, err := f.Code(m)
			if err != nil {
				continue
			}
			sh.read(m, c.Ops)
			ss.read(f, m, c.Ops)
			out.readFaces(c.Ops)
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
		out.macros = append(out.macros, sh.macros(f)...)
		out.pics = append(out.pics, sh.pictures(f)...)
	}
	if out.status.why == "" && out.status.rule == nil { // no iPhone app's
		out.status = ss.finish()
	}
	return out
}

// shapes is what readAppCode finds of the shapes of code macros and
// picture rows in one dex file's methods, read one at a time.
type shapes struct {
	methods map[string]dex.Method // each method, by class, name and descriptor
	// macroField is the macro, by name, whose regular expression each
	// field holds, by field; reads, each method that reads a field of
	// regular expressions, and its code.
	macroField map[string]string
	reads      []methodOps
	// rows are the picture rows found, contains each class and string it
	// tests a line for.
	rows     []pictureRow
	contains map[[2]string]bool
}

type methodOps struct {
	m   dex.Method
	ops []dex.Op
}

// pictureRow is a picture row's shape: in class cls, a line's text with
// marker replaced by nothing, and an image set to the number of the
// Integer the method of cls chooser returns.
type pictureRow struct{ cls, marker, chooser string }

const (
	patternType  = ":Ljava/util/regex/Pattern;"
	integerSig   = "()Ljava/lang/Integer;"
	replaceCall  = "Ljava/lang/String;->replace"
	containsCall = "Ljava/lang/String;->contains"
)

// macroRE is a code macro's regular expression: <<name (.+?)>>.
var macroRE = regexp.MustCompile(`^<<([A-Za-z]\w*) \(\.\+\?\)>>$`)

func (sh *shapes) read(m dex.Method, ops []dex.Op) {
	if sh.methods == nil {
		sh.methods, sh.macroField, sh.contains = map[string]dex.Method{}, map[string]string{}, map[[2]string]bool{}
	}
	sh.methods[m.Class+"->"+m.Name+m.Sig] = m
	pattern := false
	for i, o := range ops {
		if mm := macroRE.FindStringSubmatch(o.Str); mm != nil { // compiled, then kept in a field
			for k := i + 1; k < min(i+6, len(ops)); k++ {
				if ops[k].Op == 0x5b && strings.HasSuffix(ops[k].Field, patternType) {
					sh.macroField[ops[k].Field] = mm[1]
					break
				}
			}
		}
		if o.Op == 0x54 && strings.HasSuffix(o.Field, patternType) {
			pattern = true
		}
		if o.Call == containsCall && len(o.Args) == 2 && o.Args[1] != "" {
			sh.contains[[2]string{m.Class, o.Args[1]}] = true
		}
		if o.Call == replaceCall && len(o.Args) == 3 && o.Known == 2 && o.Args[1] != "" && o.Args[2] == "" {
			// the marker replaced by nothing, then an image set to the
			// number of an Integer a method of the class gives
			for k := i + 1; k < min(i+16, len(ops)); k++ {
				if c := ops[k]; strings.HasPrefix(c.Call, m.Class+"->") && c.Sig == integerSig {
					j := past(ops, k+1)
					if l := past(ops, j+1); l < len(ops) && ops[j].Call == "Ljava/lang/Integer;->intValue" && ops[l].Call == "Landroid/widget/ImageView;->setImageResource" {
						sh.rows = append(sh.rows, pictureRow{m.Class, o.Args[1], strings.TrimPrefix(c.Call, m.Class+"->")})
					}
					break
				}
			}
		}
	}
	if pattern {
		sh.reads = append(sh.reads, methodOps{m, ops})
	}
}

// macros is the code macros found: each field a macro's regular
// expression is kept in, read where, after it, a whole number is read
// (Integer.parseInt) and passed to a method of the class, of one int,
// returning nothing, before any other field of regular expressions is
// read. A name found twice, with two methods, is none.
func (sh *shapes) macros(f *dex.File) []codeMacro {
	found := map[string]string{} // name → method
	var names []string
	for _, r := range sh.reads {
		for i, o := range r.ops {
			name := sh.macroField[o.Field]
			if o.Op != 0x54 || name == "" {
				continue
			}
			parsed := false
		scan:
			for _, c := range r.ops[i+1:] {
				switch {
				case c.Op == 0x54 && strings.HasSuffix(c.Field, patternType) && c.Field != o.Field:
					break scan
				case c.Call == "Ljava/lang/Integer;->parseInt":
					parsed = true
				case parsed && strings.HasPrefix(c.Call, r.m.Class+"->") && c.Sig == "(I)V":
					if prev, ok := found[name]; ok && prev != c.Call {
						found[name] = "" // two methods: none
					} else if !ok {
						found[name] = c.Call
						names = append(names, name)
					}
					break scan
				}
			}
		}
	}
	var out []codeMacro
	for _, name := range names {
		if found[name] == "" {
			continue
		}
		cm := codeMacro{name: strings.ToLower(name)}
		if m, ok := sh.methods[found[name]+"(I)V"]; ok {
			cm.prog, cm.err = dexRule(f, m)
		} else {
			cm.err = errNoCode
		}
		out = append(out, cm)
	}
	return out
}

// dexRule is the method m of f as a ruleCode; the error says why none can be made.
func dexRule(f *dex.File, m dex.Method) (ruleCode, error) {
	p, err := dexvm.Load(f, m)
	if err != nil {
		return nil, err
	}
	return p, nil
}

// errNoCode is a method found in the code's shapes that has no code.
var errNoCode = errors.New("its method has no code")

// pictures is the picture rules found: each picture row whose class also
// tests a line for its marker.
func (sh *shapes) pictures(f *dex.File) []codePicture {
	var out []codePicture
	for _, r := range sh.rows {
		if !sh.contains[[2]string{r.cls, r.marker}] || slices.ContainsFunc(out, func(p codePicture) bool { return p.marker == r.marker }) {
			continue
		}
		cp := codePicture{marker: r.marker}
		if m, ok := sh.methods[r.cls+"->"+r.chooser+integerSig]; ok {
			cp.prog, cp.err = dexRule(f, m)
		} else {
			cp.err = errNoCode
		}
		out = append(out, cp)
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
