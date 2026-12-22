package chatvm_test

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/robdevops/storyengine/internal/chaticon"
	"github.com/robdevops/storyengine/internal/chatvm"
	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/clrvm"
)

// This file is the Go side of the reference driver's runs (the #47
// reference driver, kept outside the repo): a choice line of its format
// played on a chatvm.Machine, printed as the driver prints it, one JSON
// line of hashes and counts. Local tests compare the two on the real
// package (ref_local_test.go); the tests here check it on the invented
// game.

// refHash is H(items): SHA-256 over each item as its UTF-8 byte length,
// a colon, and its bytes; in hex.
func refHash(items []string) string {
	h := sha256.New()
	for _, s := range items {
		h.Write([]byte(strconv.Itoa(len(s)) + ":"))
		h.Write([]byte(s))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// splitmix is the driver's seeded choices: splitmix64.
type splitmix struct{ s uint64 }

func (r *splitmix) next() uint64 {
	r.s += 0x9E3779B97F4A7C15
	z := r.s
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	return z ^ (z >> 31)
}

// refSpec is one run of a choice line.
type refSpec struct {
	line         int
	label        string
	first, last  int // last is maxInt for "all"
	seed         uint64
	answers      []int // nil with a seed
	name, screen string
	icons        map[int]int // chapter -> 1..12, -1 random, 0 keep
	flags        [][2]int
	level        int // -1 unset
	icon0        [2]int
}

const refAll = int(^uint(0) >> 1)

// parseRefLine is the runs of choice line text, line number ln, of a
// game of chapters chapters, as the driver reads them: tokens split on
// spaces, numbers as .NET's Integer style (blanks around, one sign),
// names unescaped as Uri.UnescapeDataString.
func parseRefLine(text string, ln, chapters int) ([]refSpec, error) {
	s := refSpec{line: ln, first: 1, last: 1, name: "Alice", screen: "alice", icons: map[int]int{}, level: -1}
	var lo, hi uint64
	seeded := false
	seen := map[string]bool{}
	num := func(x string) (int, error) {
		n, err := strconv.ParseInt(strings.Trim(x, refBlanks), 10, 32)
		if err != nil {
			return 0, errors.New("not a number")
		}
		return int(n), nil
	}
	rng := func(v string) ([]string, error) {
		p := strings.Split(v, "-")
		if len(p) != 2 {
			return nil, errors.New("range is A-B")
		}
		return p, nil
	}
	icon := func(x string) (int, error) {
		i, err := num(x)
		if err != nil {
			return 0, err
		}
		if i < 1 || i > 12 {
			return 0, errors.New("icon is k, r or 1..12")
		}
		return i, nil
	}
	name := func(v string) (string, error) {
		raw := refUnescape(v)
		n := len(utf16.Encode([]rune(raw)))
		if n == 0 {
			return "", errors.New("name empty")
		}
		if n > 12 {
			return "", errors.New("name longer than 12")
		}
		return strings.TrimFunc(raw, unicode.IsSpace), nil
	}
	for _, tok := range strings.Split(strings.TrimSpace(text), " ") {
		if tok == "" {
			continue
		}
		eq := strings.IndexByte(tok, '=')
		if eq <= 0 {
			return nil, errors.New("token without '='")
		}
		k, v := tok[:eq], tok[eq+1:]
		if seen[k] {
			return nil, errors.New("key given twice")
		}
		seen[k] = true
		var err error
		switch k {
		case "ch":
			switch {
			case v == "all":
				s.first, s.last = 1, refAll
			case strings.Contains(v, "-"):
				var p []string
				if p, err = rng(v); err == nil {
					if s.first, err = num(p[0]); err == nil {
						s.last, err = num(p[1])
					}
				}
			default:
				s.first, err = num(v)
				s.last = s.first
			}
		case "seed":
			seeded = true
			p := []string{v, v}
			if strings.Contains(v, "-") {
				p, err = rng(v)
			}
			if err == nil {
				if lo, err = refUint(p[0]); err == nil {
					hi, err = refUint(p[1])
				}
				if err == nil && hi < lo {
					err = errors.New("seed range reversed")
				}
			}
		case "answers":
			s.answers = []int{}
			if v != "" {
				for _, a := range strings.Split(v, ",") {
					n, e := num(a)
					if e == nil && (n < 1 || n > 3) {
						e = errors.New("answers are 1..3")
					}
					if e != nil {
						return nil, e
					}
					s.answers = append(s.answers, n)
				}
			}
		case "name":
			s.name, err = name(v)
		case "screen":
			s.screen, err = name(v)
		case "icons":
			parts := strings.Split(v, ",")
			if len(parts) > chapters {
				return nil, errors.New("icons list longer than the chapters")
			}
			for i, p := range parts {
				switch p {
				case "k", "":
					s.icons[i+1] = 0
				case "r":
					s.icons[i+1] = -1
				default:
					if s.icons[i+1], err = icon(p); err != nil {
						return nil, err
					}
				}
			}
		case "flags":
			for _, f := range strings.Split(v, ",") {
				if f == "" {
					continue
				}
				p := strings.Split(f, ":")
				if len(p) != 2 {
					return nil, errors.New("flag is idx:value")
				}
				idx, e := num(p[0])
				if e != nil {
					return nil, e
				}
				val, e := num(p[1])
				if e != nil {
					return nil, e
				}
				if slices.ContainsFunc(s.flags, func(x [2]int) bool { return x[0] == idx }) {
					return nil, errors.New("flag index given twice")
				}
				s.flags = append(s.flags, [2]int{idx, val})
			}
		case "icon0":
			p := strings.Split(v, ":")
			if len(p) != 2 {
				return nil, errors.New("icon0 is chapter:pick")
			}
			if s.icon0[0], err = num(p[0]); err == nil {
				s.icon0[1], err = icon(p[1])
			}
			if err == nil && s.icon0[0] < 1 {
				err = errors.New("icon0 chapter from 1")
			}
		case "level":
			s.level, err = num(v)
		case "label":
			s.label = v
		default:
			err = errors.New("unknown key")
		}
		if err != nil {
			return nil, err
		}
	}
	switch {
	case seeded && s.answers != nil:
		return nil, errors.New("seed and answers both given")
	case !seeded && s.answers == nil:
		return nil, errors.New("need seed= or answers=")
	case s.answers != nil && randomIcon(s.icons):
		return nil, errors.New("random icons need seed=")
	case s.first > s.last:
		return nil, errors.New("chapter range reversed")
	}
	if s.answers != nil {
		return []refSpec{s}, nil
	}
	if hi-lo > 1_000_000 {
		return nil, errors.New("seed range too large")
	}
	var out []refSpec
	for x := lo; ; x++ {
		c := s
		c.seed = x
		out = append(out, c)
		if x == hi {
			break
		}
	}
	return out, nil
}

// refBlanks are the blanks .NET's Integer number style allows around
// a number.
const refBlanks = "\t\n\v\f\r "

// refUint is x as .NET's ulong.TryParse in the Integer style reads it:
// blanks around, then an optional sign. A "-" never gets here, as the
// seed's range is split on it first.
func refUint(x string) (uint64, error) {
	n, err := strconv.ParseUint(strings.TrimPrefix(strings.Trim(x, refBlanks), "+"), 10, 64)
	if err != nil {
		return 0, errors.New("not a number")
	}
	return n, nil
}

// refUnescape is v as Uri.UnescapeDataString decodes it: each %XX of
// hex digits is its byte, a run of such bytes is decoded as UTF-8, and
// a byte that is not part of a valid UTF-8 sequence, like an escape
// that is not %XX, is kept as written.
func refUnescape(v string) string {
	var b strings.Builder
	for i := 0; i < len(v); {
		var run []byte
		j := i
		for j+2 < len(v) && v[j] == '%' && isHex(v[j+1]) && isHex(v[j+2]) {
			x, _ := strconv.ParseUint(v[j+1:j+3], 16, 8)
			run = append(run, byte(x))
			j += 3
		}
		if run == nil {
			b.WriteByte(v[i])
			i++
			continue
		}
		for k := 0; k < len(run); {
			r, size := utf8.DecodeRune(run[k:])
			if r == utf8.RuneError && size <= 1 {
				b.WriteString(v[i+3*k : i+3*k+3])
				k++
				continue
			}
			b.WriteRune(r)
			k += size
		}
		i = j
	}
	return b.String()
}

func isHex(c byte) bool {
	return '0' <= c && c <= '9' || 'a' <= c && c <= 'f' || 'A' <= c && c <= 'F'
}

func randomIcon(icons map[int]int) bool {
	for _, v := range icons {
		if v == -1 {
			return true
		}
	}
	return false
}

// refFlag is a carried flag: the values class's static property setter
// that saves it, its key, and whether it takes a bool.
type refFlag struct {
	set  *clr.Method
	key  string
	bool bool
}

// refKeys are what a run sets before it starts: the keys of the name,
// the screen name, the icon and the current level ("" where the game
// has none), the carried flags, and each chapter's icons by value.
type refKeys struct {
	name, screen, icon, level string
	flags                     []refFlag
	icons                     [][]int32
	// buddy is the stub whose calls the driver counts as "buddy": the
	// one instance method that takes a string, an enum, a string and a
	// bool and gives nothing (a side buddy's status, which the chat
	// leaves out); nil if not one.
	buddy *clr.Method
}

const specialName = 0x800

// findRefKeys finds g's keys by the shape of its values class: each of
// its static methods that calls PlayerPrefs saves under the string its
// code loads first. Of those that are no property's accessor and take
// nothing, the two that give a string are the name's and then the
// screen name's, the one that gives an enum is the icon's, and the one
// that gives an int is the current level's. The flags are its static
// property setters of an int or a bool that save an int, in the order
// it declares them. The icons are chaticon's lists.
func findRefKeys(g *chatvm.Game) (refKeys, error) {
	var k refKeys
	vm := chatvm.New(g).VM()
	var strs, ints, enums []string
	for _, m := range g.Values.Methods {
		if !m.Static() || m.RVA == 0 || m.Sig == nil {
			continue
		}
		call, key, err := prefsKey(g, vm, m)
		if err != nil {
			return k, err
		}
		if call == "" {
			continue
		}
		s := m.Sig
		switch {
		case m.Flags&specialName == 0 && len(s.Params) == 0 && strings.HasPrefix(call, "Get"):
			switch s.Ret.Elem {
			case clr.ElemString:
				strs = append(strs, key)
			case clr.ElemI4:
				ints = append(ints, key)
			case clr.ElemValueType:
				enums = append(enums, key)
			}
		case m.Flags&specialName != 0 && len(s.Params) == 1 && s.Ret.Elem == clr.ElemVoid && call == "SetInt" &&
			(s.Params[0].Elem == clr.ElemI4 || s.Params[0].Elem == clr.ElemBool):
			k.flags = append(k.flags, refFlag{set: m, key: key, bool: s.Params[0].Elem == clr.ElemBool})
		}
	}
	if len(strs) > 2 || len(ints) > 1 || len(enums) > 1 {
		return k, fmt.Errorf("%d string, %d int and %d enum getters", len(strs), len(ints), len(enums))
	}
	pick := func(l []string, i int) string {
		if i < len(l) {
			return l[i]
		}
		return ""
	}
	k.name, k.screen, k.level, k.icon = pick(strs, 0), pick(strs, 1), pick(ints, 0), pick(enums, 0)
	k.buddy = buddyOf(g)
	d := &clr.Domain{}
	if err := d.Add(g.Asm); err != nil {
		return k, err
	}
	if l, err := chaticon.Scan(d); err == nil {
		k.icons = l.Chapters
	}
	return k, nil
}

func buddyOf(g *chatvm.Game) *clr.Method {
	var found []*clr.Method
	for _, t := range g.Asm.Types {
		for _, m := range t.Methods {
			s := m.Sig
			if m.Static() || s == nil || s.Ret.Elem != clr.ElemVoid || len(s.Params) != 4 {
				continue
			}
			p := s.Params
			if p[0].Elem == clr.ElemString && p[1].Elem == clr.ElemValueType && p[2].Elem == clr.ElemString && p[3].Elem == clr.ElemBool {
				found = append(found, m)
			}
		}
	}
	if len(found) != 1 {
		return nil
	}
	return found[0]
}

// prefsKey is the PlayerPrefs method m calls, and the string its code
// loads first, the key; "" if m calls none.
func prefsKey(g *chatvm.Game, vm *clrvm.VM, m *clr.Method) (string, string, error) {
	ins, err := m.Instructions()
	if err != nil {
		return "", "", nil
	}
	call := ""
	for _, in := range ins {
		if in.Op != clr.OpCall && in.Op != clr.OpCallvirt {
			continue
		}
		if mem, ok := g.Asm.Member(in.Token()); ok && mem.Owner != nil && mem.Owner.Named().Is("UnityEngine", "PlayerPrefs") {
			if call != "" && call != mem.Name {
				return "", "", nil
			}
			call = mem.Name
		}
	}
	if call == "" || len(ins) == 0 {
		return "", "", nil
	}
	switch in := ins[0]; in.Op {
	case clr.OpLdstr:
		s, ok := g.Asm.UserString(in.Token())
		if !ok {
			return "", "", errors.New("a key it can't read")
		}
		return call, s, nil
	case clr.OpLdsfld:
		mem, ok := g.Asm.Member(in.Token())
		if !ok {
			return "", "", errors.New("a key of no field")
		}
		f, isField := mem.Def.(*clr.Field)
		if !isField {
			return "", "", errors.New("a key of no field")
		}
		v, err := vm.Static(f)
		if err != nil {
			return "", "", err
		}
		s, ok := v.AsString()
		if !ok {
			return "", "", errors.New("a key of no string")
		}
		return call, s, nil
	}
	return "", "", nil
}

var errOutOfAnswers = errors.New("out of answers")

// refRun plays spec s on g, its chapters by the place in g's Story, and
// is the line the driver prints for it.
func refRun(g *chatvm.Game, k refKeys, s refSpec) string {
	order := g.Story()
	bad := func(why string) string {
		return `{"line":` + strconv.Itoa(s.line) + `,"status":"badline","why":` + refJSON(why) + `}`
	}
	last := min(s.last, len(order))
	if s.first < 1 || s.first > last {
		return bad("chapter out of range")
	}
	if len(s.icons) > 0 {
		mx := 0
		for c := range s.icons {
			mx = max(mx, c)
		}
		if mx > last {
			return bad("icons list longer than the chapters run")
		}
	}
	if c := s.icon0[0]; c != 0 && (c > len(order) || c > len(k.icons) || s.icon0[1] > len(k.icons[c-1])) {
		return bad("icon0 out of range")
	}
	m := chatvm.New(g)
	if k.name != "" {
		m.Prefs[k.name] = chatvm.Pref{String: s.name, IsString: true}
	}
	if k.screen != "" {
		m.Prefs[k.screen] = chatvm.Pref{String: s.screen, IsString: true}
	}
	if s.level >= 0 && k.level != "" {
		m.Prefs[k.level] = chatvm.Pref{Int: int32(s.level)}
	}
	if c := s.icon0[0]; c != 0 {
		m.Prefs[k.icon] = chatvm.Pref{Int: k.icons[c-1][s.icon0[1]-1]}
	}
	for _, f := range s.flags {
		if f[0] < 1 || f[0] > len(k.flags) {
			return bad("flag index out of range")
		}
		fl := k.flags[f[0]-1]
		v := clrvm.Int(int32(f[1]))
		if fl.bool {
			v = clrvm.Bool(f[1] != 0)
		}
		if _, err := m.VM().Call(fl.set, v); err != nil {
			return bad("flag " + err.Error())
		}
	}
	// the writes before the run make no events
	m.Events = nil
	clear(m.Counts)

	rng := splitmix{s.seed}
	var picks []int
	ai := 0
	choose := func([3]string) (int, error) {
		var c int
		if s.answers != nil {
			if ai >= len(s.answers) {
				return 0, errOutOfAnswers
			}
			c = s.answers[ai]
			ai++
		} else {
			c = int(rng.next()%3) + 1
		}
		picks = append(picks, c)
		return c, nil
	}

	status, why := "end", ""
	var perCh, iconsUsed []string
	var total int64
	for c := s.first; c <= last; c++ {
		if err := m.NewChapter(); err != nil {
			status, why = "error", "InvalidOperationException"
			break
		}
		from := len(m.Events)
		m.Note("chapter", strconv.Itoa(c))
		pick := s.icons[c]
		if pick == -1 {
			pick = int(rng.next()%12) + 1
		}
		if pick == 0 {
			iconsUsed = append(iconsUsed, "k")
		} else {
			iconsUsed = append(iconsUsed, strconv.Itoa(pick))
			if c > len(k.icons) || pick > len(k.icons[c-1]) {
				status, why = "badline", "icon index out of range"
				break
			}
			m.Prefs[k.icon] = chatvm.Pref{Int: k.icons[c-1][pick-1]}
		}
		icon := int32(1)
		if p, ok := m.Prefs[k.icon]; ok && !p.IsString {
			icon = p.Int
		}
		m.Note("icon", strconv.Itoa(int(icon)))
		err := m.Run(order[c-1], c, choose)
		evs := m.Events[from:]
		total += m.Now()
		choices, ended := 0, false
		for _, e := range evs {
			choices += b2i(e.Kind == "choice")
			ended = ended || e.Kind == "end"
		}
		perCh = append(perCh, fmt.Sprintf(`{"ch":%d,"hash":"%s","thash":"%s","events":%d,"choices":%d,"ms":%d,"ended":%t}`,
			c, refHash(refPlain(evs)), refHash(refTimed(evs)), len(evs), choices, m.Now(), ended))
		if err != nil {
			switch {
			case errors.Is(err, errOutOfAnswers):
				status, why = "answers", ""
			case errors.Is(err, chatvm.ErrBudget):
				status, why = "budget", "step budget"
			default:
				// the error's type alone: its text could hold the game's
				status, why = "error", fmt.Sprintf("%T", err)
			}
			break
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, `{"line":%d`, s.line)
	if s.label != "" {
		b.WriteString(`,"label":` + refJSON(s.label))
	}
	fmt.Fprintf(&b, `,"chapters":"%d-%d"`, s.first, last)
	if s.answers == nil {
		fmt.Fprintf(&b, `,"seed":%d`, s.seed)
	} else {
		b.WriteString(`,"seed":null`)
	}
	b.WriteString(`,"status":"` + status + `"`)
	if why != "" && status != "answers" {
		b.WriteString(`,"why":` + refJSON(why))
	}
	fmt.Fprintf(&b, `,"hash":"%s","thash":"%s","events":%d,"clock_ms":%d`, refHash(refPlain(m.Events)), refHash(refTimed(m.Events)), len(m.Events), total)
	ps := make([]string, len(picks))
	for i, p := range picks {
		ps[i] = strconv.Itoa(p)
	}
	b.WriteString(`,"answers":"` + strings.Join(ps, ",") + `","icons":"` + strings.Join(iconsUsed, ",") + `"`)
	if s.answers != nil {
		fmt.Fprintf(&b, `,"unused_answers":%d`, max(0, len(s.answers)-ai))
	}
	b.WriteString(`,"prefs":"` + refHash(m.Prefs.Items()) + `"`)
	if k.buddy != nil {
		m.Counts["buddy"] = m.Stubs[k.buddy]
	}
	keys := make([]string, 0, len(m.Counts))
	for c, n := range m.Counts {
		if n > 0 {
			keys = append(keys, c)
		}
	}
	sort.Strings(keys)
	b.WriteString(`,"counts":{`)
	for i, c := range keys {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `%s:%d`, refJSON(c), m.Counts[c])
	}
	b.WriteString(`},"per_chapter":[` + strings.Join(perCh, ",") + `]`)
	fmt.Fprintf(&b, `,"steps":%d}`, m.Steps())
	return b.String()
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func refPlain(evs []chatvm.Event) []string {
	out := make([]string, len(evs))
	for i, e := range evs {
		out[i] = e.String()
	}
	return out
}

func refTimed(evs []chatvm.Event) []string {
	out := make([]string, len(evs))
	for i, e := range evs {
		out[i] = "t" + strconv.FormatInt(e.T, 10) + "\t" + e.String()
	}
	return out
}

// refJSON is s as the driver quotes it: '"' and '\' escaped, control
// characters as \u00XX, the rest as it is.
func refJSON(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r < 0x20:
			fmt.Fprintf(&b, `\u%04x`, r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
