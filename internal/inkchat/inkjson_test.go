package inkchat

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/robdevops/storyengine/internal/ink"
)

// The engine's fixtures: invented chat stories written as compiled ink
// JSON, in a set of directive heads. Alice texts, Bob reads. A story has
// a lexicon knot no play reaches, which teaches the host the set's heads,
// status words and speakers; the root and the other knots are what plays.

// tale is one invented story.
type tale struct {
	s       set
	root    []any
	knots   map[string][]any
	globals [][2]any // name, start value, in declaration order
	bare    bool     // no lexicon (a prologue part)
}

// The statement items, as raw ink JSON tokens.

// show prints a global after a text: "Alice = Coins 10".
func show(prefix, v string) []any {
	return []any{"^" + prefix, "ev", map[string]any{"VAR?": v}, "out", "/ev", "\n"}
}

// less subtracts c from a global.
func less(v string, c int) []any {
	return []any{"ev", map[string]any{"VAR?": v}, c, "-", "/ev", map[string]any{"VAR=": v, "re": true}}
}

// assign sets a global to c.
func assign(v string, c int) []any {
	return []any{"ev", c, "/ev", map[string]any{"VAR=": v, "re": true}}
}

// branch diverts to knot when v op c holds.
func branch(v, op string, c int, knot string) []any {
	return []any{"ev", map[string]any{"VAR?": v}, c, op, "/ev", map[string]any{"->": knot, "c": true}}
}

// goTo diverts to a knot.
func goTo(knot string) []any { return []any{map[string]any{"->": knot}} }

// finish is an "end".
func finish() []any { return []any{"end"} }

// lexicon is the knot that teaches the host a set: enough uses of every
// head in its place, the status words and the speaker convention.
func lexicon(s set) []any {
	var items []any
	add := func(n int, tpl string) {
		items = append(items, repeat(n, func(i int) string { return strings.ReplaceAll(tpl, "{i}", fmt.Sprint(i)) })...)
	}
	add(40, "Alice = Hello number {i}")
	add(14, "Bob = Fine number {i}")
	add(3, "{W} 10m {S1}")
	add(3, "{W} 5m {S2}")
	add(4, "{W} 20s")
	add(20, "{C} 7:05")
	add(20, "Alice = {P} beach")
	add(6, "Alice = {V} hello_1")
	add(6, "Alice = {T} 2000")
	add(3, "{Q} 3")
	add(2, "{Q} HUSH")
	m := menu{}
	for i := range 4 {
		m = append(m, choice{"{P} beach", []any{fmt.Sprintf("Bob = We went there %d", i)}})
	}
	return append(items, m)
}

// items turns story items into ink content in the tale's set: a string
// is a line (its heads written in the set), a menu a container of
// choice-only choices, a []any raw tokens.
func (tl tale) items(in []any) []any {
	var out []any
	for _, it := range in {
		switch v := it.(type) {
		case string:
			out = append(out, "^"+tl.s.sub(v), "\n")
		case menu:
			c := []any{}
			named := map[string]any{}
			for i, ch := range v {
				name := fmt.Sprintf("c-%d", i)
				c = append(c, "ev", "str", "^"+tl.s.sub(ch.text), "/str", "/ev", map[string]any{"*": ".^." + name, "flg": 20})
				named[name] = append(tl.items(ch.body), map[string]any{"#f": 5})
			}
			out = append(out, append(c, named))
		case []any:
			out = append(out, v...)
		default:
			panic(fmt.Sprintf("item %T", it))
		}
	}
	return out
}

// json is the tale as compiled ink JSON.
func (tl tale) json() []byte {
	root := append(tl.items(tl.root), "done")
	named := map[string]any{"#f": 1}
	for k, v := range tl.knots {
		named[k] = append(tl.items(v), nil)
	}
	if !tl.bare {
		named["lexicon"] = append(tl.items(lexicon(tl.s)), "done", nil)
	}
	if len(tl.globals) > 0 {
		decl := []any{"ev"}
		for _, g := range tl.globals {
			decl = append(decl, g[1], map[string]any{"VAR=": g[0]})
		}
		named[ink.GlobalDeclName] = append(decl, "/ev", "end", nil)
	}
	root = append(root, named)
	b, err := json.Marshal(map[string]any{"inkVersion": 21, "root": root, "listDefs": map[string]any{}})
	if err != nil {
		panic(err)
	}
	return b
}

// load loads the tale.
func (tl tale) load(t *testing.T) *ink.Program {
	t.Helper()
	p, err := ink.Load(tl.json())
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	return p
}

// engine builds the engine for tales played in order, the host learned
// from them in the first tale's set.
func engine(t *testing.T, opt Options, tales ...tale) *Engine {
	t.Helper()
	var parts []*ink.Program
	for _, tl := range tales {
		parts = append(parts, tl.load(t))
	}
	s := tales[len(tales)-1].s
	opt.Lang, opt.Strings, opt.Pictures, opt.Voices = "en", s.table(), pictures(), voices()
	h, err := Learn(parts, opt)
	if err != nil {
		t.Fatal(err)
	}
	e, err := New(parts, h, opt)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// withK makes e play at the long-wait factor k, as if calibration had
// found it.
func withK(e *Engine, k float64) *Engine {
	e.k, e.sharp = k, true
	e.SetCache(cacheSize)
	return e
}

// The main fixture: a day that turns at a status wait, a floor and a
// global under it, a journey, a menu with a picture choice, and two
// endings.
var mainGlobals = [][2]any{{"today", 0}, {"coins", 10}, {"mood", 0}, {"spot", 0}}

func mainTale(s set) tale {
	return tale{s: s, globals: mainGlobals,
		root: []any{
			"Alice = Morning Bob",
			"{C} 23:50",
			"Alice = Late here",
			assign("spot", 4),
			"{W} 10m {S1}",
			show("Alice = Day ", "today"),
			show("Alice = Now ", "today"),
			"{W} 20s",
			"Alice = Coffee or tea?",
			menu{
				{"Coffee", []any{"Bob = Coffee, please", less("coins", 30), "Alice = Coffee it is", show("Alice = Coins ", "coins"), assign("spot", 7), goTo("middle")}},
				{"Tea", []any{"Bob = Tea, please", less("mood", 3), show("Alice = Mood ", "mood"), assign("spot", 7), goTo("middle")}},
				{"{P} beach", []any{"Alice = Nice beach", goTo("middle")}},
			},
		},
		knots: map[string][]any{
			"middle": {
				assign("spot", 7),
				"Alice = What now?",
				assign("spot", 4),
				"{W} 5m {S2}",
				"Alice = Back again",
				assign("spot", 7),
				branch("mood", "<", -2, "gloomy"),
				branch("coins", ">", 5, "rich"),
				branch("today", ">", 1, "late"),
				"Alice = Not late",
				goTo("late"),
			},
			"rich":   {"Alice = Rich", goTo("late")},
			"gloomy": {"Alice = Gloomy", goTo("late")},
			"late": {
				"Alice = Shall we?",
				menu{
					{"Yes", []any{"Bob = Yes", goTo("happy")}},
					{"No", []any{"Bob = No", goTo("sad")}},
				},
			},
			"happy": {"Alice = {V} hello_1", "Alice = See you", finish()},
			"sad":   {"Alice = Bye then", finish()},
		},
	}
}
