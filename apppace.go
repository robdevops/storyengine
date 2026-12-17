package main

import (
	"iter"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/robdevops/storyengine/internal/dex"
	"github.com/robdevops/storyengine/story"
)

// A class's name in dex code, Lcom/example/Story;, starts with classStart
// and splits its package by classSep; an app's id splits by idSep.
const (
	classStart = "L"
	classSep   = "/"
	idSep      = "."
)

// An app's pace, the time it gives a line to be read before the next
// comes, read from its own files where they say it plainly; a story
// whose app's can't be read keeps story.DefaultTiming.
//
// A Twee game's app works it out in its code, classes*.dex: a method
// takes a line's length, as a double, and makes of it, with constants,
// a time in seconds that grows with it, which it adds to the time of the
// next line. paceCode keeps each such method; timing follows its code
// from there, as the app runs it for a reader in the story's language,
// fast modes off: the last time it works out that grows with the
// length, before adding it to one it doesn't know, is the wait, its
// constant part the time to read any line and its slope a character's.
// The method's first constant of more than a second and less than ten,
// at least that, is the wait before a passage's first line, as the
// app's wait after a pick; else that is the time to read any line.
//
// A waypoints game's app gives it in its engine.js, as settings: a line
// waits for so many characters more than it has, at so many characters
// a second, by language.

// paceCode is a method of an app's code that may time a line by its
// length: its code, and where it takes the length.
type paceCode struct {
	class string // as "Lpkg/Class;"
	ops   []dex.Op
	at    int
}

// Opcodes and calls paceCode follows.
const (
	opMove          = 0x01
	opMove16        = 0x02
	opMoveWide      = 0x04
	opMoveWide16    = 0x05
	opMoveResult    = 0x0a
	opMoveResultObj = 0x0c
	opReturnVoid    = 0x0e
	opReturnObject  = 0x11
	opConst4        = 0x12
	opConst         = 0x14
	opGoto          = 0x28
	opGoto32        = 0x2a
	opIfEqz         = 0x38
	opIfNez         = 0x39
	opIntToDouble   = 0x83
	opAddDouble     = 0xab
	opDivDouble     = 0xae
	opAddDouble2    = 0xcb
	opDivDouble2    = 0xce
	lengthCall      = "Ljava/lang/String;->length"
	equalsCall      = "Ljava/lang/String;->equals"
	equalsCaseCall  = "Ljava/lang/String;->equalsIgnoreCase"
	maxPaceSteps    = 120 // the most ops followed from the length
	maxPaceLookBack = 24  // how many ops before the length are followed
)

// readPaces adds to out each method of ops that takes a string's length
// and makes a double of it.
func readPaces(out *[]paceCode, class string, ops []dex.Op) {
	for i, o := range ops {
		if o.Call != lengthCall {
			continue
		}
		for k := i + 1; k < min(i+4, len(ops)); k++ {
			if ops[k].Op == opIntToDouble {
				*out = append(*out, paceCode{class, ops, i})
				return
			}
		}
	}
}

// lin is a number known as a + b × the line's length; ok if known.
type lin struct {
	a, b float64
	ok   bool
}

// timing is the pace the app's code gives a line in language lang (""
// for none): false if no method gives one, or they differ. Where they
// do, those of the classes nearest the app's package id, id, count:
// an app may carry an older engine's code it doesn't run.
func timing(paces []paceCode, id, lang string) (story.Timing, bool) {
	var found []story.Timing
	best := -1
	for _, pc := range paces {
		t, ok := pc.timing(lang)
		if !ok {
			continue
		}
		cls := strings.ReplaceAll(strings.TrimPrefix(pc.class, classStart), classSep, idSep)
		n := 0 // the dotted parts it shares with id
		for a, b := range zipParts(strings.Split(cls, idSep), strings.Split(id, idSep)) {
			if a != b {
				break
			}
			n++
		}
		switch {
		case n > best:
			best, found = n, []story.Timing{t}
		case n == best && !slices.Contains(found, t):
			found = append(found, t)
		}
	}
	if len(found) != 1 {
		return story.Timing{}, false
	}
	return found[0], true
}

// zipParts is the pairs of a and b, by place, as far as both go.
func zipParts(a, b []string) iter.Seq2[string, string] {
	return func(yield func(string, string) bool) {
		for i := range min(len(a), len(b)) {
			if !yield(a[i], b[i]) {
				return
			}
		}
	}
}

// timing is the pace pc's code gives a line in language lang.
func (pc paceCode) timing(lang string) (story.Timing, bool) {
	ops := pc.ops
	start := max(pc.at-maxPaceLookBack, 0) // from a little before, where its modes are tested
	regs := map[uint32]lin{}
	set := func(o dex.Op) { // what an op of the code before start sets
		switch {
		case o.HasWide:
			regs[o.A], regs[o.A+1] = lin{a: math.Float64frombits(o.Wide), ok: true}, lin{}
		case o.Op >= opConst4 && o.Op <= opConst && o.HasLit:
			regs[o.A] = lin{a: float64(o.Lit), ok: true}
		case o.Op == opMove || o.Op == opMove16 || o.Op == opMoveWide || o.Op == opMoveWide16 || o.Op == opIntToDouble:
			regs[o.A] = regs[o.B]
		case o.Op >= opMoveResult && o.Op <= opMoveResultObj || o.Op >= opAddDouble && o.Op <= opDivDouble || o.Op >= opAddDouble2 && o.Op <= opDivDouble2:
			delete(regs, o.A)
		}
	}
	for _, o := range ops[:start] {
		set(o)
	}
	index := func(at uint32) int {
		i, _ := slices.BinarySearchFunc(ops, at, func(o dex.Op, at uint32) int { return int(o.At) - int(at) })
		return i
	}
	var last lin
	pending := lin{} // what the call just made returns, for a move-result
	for i, steps := start, 0; i < len(ops) && steps < maxPaceSteps; steps++ {
		o := ops[i]
		i++
		ret := lin{}
		switch {
		case o.Call == lengthCall:
			ret = lin{b: 1, ok: true}
		case (o.Call == equalsCall || o.Call == equalsCaseCall) && o.Known == 1:
			l, ok := findLang(longest(o.Args))
			ret = lin{ok: true}
			if ok && l.code == lang {
				ret.a = 1
			}
		case strings.HasSuffix(o.Sig, ")Z"): // a mode of the player's: off
			ret = lin{ok: true}
		case o.Call != "" && strings.HasSuffix(o.Call, "->add") && last.ok: // the time put in a list
			i = len(ops)
		case o.Op >= opReturnVoid && o.Op <= opReturnObject:
			i = len(ops)
		case o.Op >= opMoveResult && o.Op <= opMoveResultObj:
			regs[o.A] = pending
		case o.Op >= opAddDouble && o.Op <= opDivDouble:
			regs[o.A] = arith(o.Op-opAddDouble, regs[o.B], regs[o.C])
			if r := regs[o.A]; r.ok && r.b > 0 {
				last = r
			}
		case o.Op >= opAddDouble2 && o.Op <= opDivDouble2:
			regs[o.A] = arith(o.Op-opAddDouble2, regs[o.A], regs[o.B])
			if r := regs[o.A]; r.ok && r.b > 0 {
				last = r
			}
		case o.Op == opIfEqz || o.Op == opIfNez: // a test of what's known decided, else not taken
			if r := regs[o.A]; r.ok && r.b == 0 && (r.a == 0) == (o.Op == opIfEqz) {
				i = index(o.To)
			}
		case o.Op >= opGoto && o.Op <= opGoto32: // a loop ends at maxPaceSteps
			i = index(o.To)
		default:
			set(o)
		}
		pending = ret
	}
	read := time.Duration(last.a * float64(time.Second))
	char := time.Duration(last.b * float64(time.Second))
	if !last.ok || read < 200*time.Millisecond || read > 10*time.Second || char < 5*time.Millisecond || char > 500*time.Millisecond {
		return story.Timing{}, false
	}
	t := story.Timing{Read: read, PerChar: char, First: read, From: "the app's code"}
	for _, o := range ops {
		if f := math.Float64frombits(o.Wide); o.HasWide && f > 1 && f < 10 {
			if d := time.Duration(f * float64(time.Second)); d >= read {
				t.First = d
			}
			break
		}
	}
	return t, true
}

// arith is x op y, op 0 to 4 for add, sub, mul, div and rem, where the
// result is a + b × the length; unknown if not.
func arith(op byte, x, y lin) lin {
	if !x.ok || !y.ok {
		return lin{}
	}
	switch op {
	case 0:
		return lin{x.a + y.a, x.b + y.b, true}
	case 1:
		return lin{x.a - y.a, x.b - y.b, true}
	case 2:
		switch {
		case x.b == 0:
			return lin{x.a * y.a, x.a * y.b, true}
		case y.b == 0:
			return lin{x.a * y.a, x.b * y.a, true}
		}
	case 3:
		if y.b == 0 && y.a != 0 {
			return lin{x.a / y.a, x.b / y.a, true}
		}
	}
	return lin{}
}

// engineSetting is a setting of a waypoints app's engine.js:
// Settings.NAME = VALUE;
var engineSetting = regexp.MustCompile(`Settings\.([A-Z_]+)\s*=\s*([^;]+);`)

// engineRate is a language's rate in an engine.js setting's object:
// "ja": 10.
var engineRate = regexp.MustCompile(`"?([A-Za-z_-]+)"?\s*:\s*([0-9.]+)`)

// The settings of engine.js that time a line: a line waits for
// baseChars characters more than it has, at charsPerSecond characters a
// second, by language, "default" for any other.
const (
	baseChars      = "BASE_DELAY_IN_CHARS"
	charsPerSecond = "CHARS_PER_SECOND"
	anyLanguage    = "default"
)

// engineTiming is the pace engine.js, js, gives a line in language lang
// ("" for none): false if it gives none.
func engineTiming(js []byte, lang string) (story.Timing, bool) {
	vals := map[string]string{}
	for _, m := range engineSetting.FindAllSubmatch(js, -1) {
		vals[string(m[1])] = strings.TrimSpace(string(m[2]))
	}
	base, err := strconv.ParseFloat(vals[baseChars], 64)
	if err != nil || base < 0 {
		return story.Timing{}, false
	}
	cps := 0.0
	for _, m := range engineRate.FindAllStringSubmatch(vals[charsPerSecond], -1) {
		n, err := strconv.ParseFloat(m[2], 64)
		if err != nil || n <= 0 {
			continue
		}
		if l, ok := findLang(m[1]); ok && l.code == lang || m[1] == anyLanguage && cps == 0 {
			cps = n
		}
	}
	if cps <= 0 {
		return story.Timing{}, false
	}
	char := time.Duration(float64(time.Second) / cps)
	read := time.Duration(base * float64(char))
	if read > 10*time.Second || char < 5*time.Millisecond || char > 500*time.Millisecond {
		return story.Timing{}, false
	}
	return story.Timing{Read: read, PerChar: char, First: read, From: "the app's engine.js"}, true
}

// setPace gives st its app's pace, as v's files say it, engine its
// engine.js if it has one, unless the story or its add-on gives its
// own, and says how in st.Derived.
func setPace(v variant, st *story.Story, engine []byte) {
	if st.Timing != nil {
		return
	}
	lang, _ := langOf(v.id)
	var t story.Timing
	var ok bool
	switch {
	case engine != nil:
		t, ok = engineTiming(engine, lang)
	case v.app != nil:
		t, ok = timing(v.app.get().paces, v.app.id, lang)
	default:
		return
	}
	if ok {
		st.Timing = &t
		st.Derived = append(st.Derived, "derived pace: "+t.String()+", from "+t.From)
	}
}

// paceNote says st's pace, for check -v: its app's, the story's own or
// the default.
func paceNote(st *story.Story) string {
	switch {
	case st.Timing == nil:
		return "default, " + story.DefaultTiming.String() + ", Chinese and Japanese characters counting three, Korean two"
	case st.Timing.From == "StorySettings":
		return "the story's own, " + st.Timing.String() + ", from StorySettings"
	}
	return "official, " + st.Timing.String() + ", from " + st.Timing.From
}
