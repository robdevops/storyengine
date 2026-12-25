package main

import (
	"cmp"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/robdevops/storyengine/internal/ink"
	"github.com/robdevops/storyengine/story"
)

// inkChat is an author's compiled ink story in the chat format, a
// story.ChatSource: each line the ink shows is a message or a bracket
// line, as in Twee. Its settings are tags at its top.
type inkChat struct {
	p     *ink.Program
	lines func() []story.ChatLine
}

// parseInkChat is the story of b, an ink story exported to JSON; title is
// its title if it has no "title" tag.
func parseInkChat(b []byte, title string) (*story.Story, error) {
	p, err := ink.Load(b)
	if err != nil {
		return nil, err
	}
	p.Hosted()
	tags := p.TopTags()
	chat := false
	for _, t := range tags {
		k, v, _ := strings.Cut(t, ":")
		switch v = strings.TrimSpace(v); strings.ToLower(strings.TrimSpace(k)) {
		case "title":
			title = cmp.Or(v, title)
		case "format":
			chat = strings.EqualFold(v, "chat")
		}
	}
	if !chat {
		return nil, fmt.Errorf("an ink story with no line %q at its top, before the story: only ink in the chat format can be read", "# format: chat")
	}
	if _, err := ink.New(p); err != nil {
		return nil, err
	}
	c := &inkChat{p: p}
	c.lines = sync.OnceValue(c.written)
	return story.NewChat(title, tags, c), nil
}

// The methods of story.ChatSource.

func (c *inkChat) Digest() string          { return c.p.Digest()[:16] }
func (c *inkChat) Lines() []story.ChatLine { return c.lines() }
func (c *inkChat) Check(bool) []string     { return nil }
func (c *inkChat) HasVar(name string) bool { return c.p.IsGlobal(name) }
func (c *inkChat) decl(name string) ink.Decl { // of a variable, the zero Decl of none
	for _, d := range c.p.GlobalDecl() {
		if d.Name == name {
			return d
		}
	}
	return ink.Decl{}
}

func (c *inkChat) Open(seed uint64, kept story.Vars) (story.ChatScript, error) {
	st, err := ink.New(c.p)
	if err != nil {
		return nil, err
	}
	st.SetSeed(seed)
	p := &inkPlay{c: c, st: st}
	return p, p.Rekeep(kept)
}

func (c *inkChat) Restore(b []byte) (story.ChatScript, error) {
	st, err := ink.Restore(c.p, b)
	if err != nil {
		return nil, err
	}
	return &inkPlay{c: c, st: st}, nil
}

// Offers is story.ChatSource's: every text of the ink's, as only one that
// is a picture's (story.ChatEngine) is looked for among them.
func (c *inkChat) Offers() []story.ChatLine {
	var out []story.ChatLine
	c.p.Root.Walk(func(o *ink.Object) bool {
		if o.Kind == ink.KText {
			where := "the start"
			if n := ink.Named(o); n != "" {
				where = fmt.Sprintf("knot %q", n)
			}
			out = append(out, story.ChatLine{Where: where, Text: story.Plain(strings.TrimSpace(o.Text))})
		}
		return true
	})
	return out
}

func (c *inkChat) Sites() []string {
	var out []string
	c.p.Root.Walk(func(o *ink.Object) bool {
		if o.Kind == ink.KChoice && o.Flags&ink.ChoiceInvisibleDefault == 0 {
			out = append(out, o.Path())
		}
		return true
	})
	slices.Sort(out)
	return out
}

// written is the story's lines, as ChatSource's Lines: those of each
// container in the order of the file, those of a condition's branches
// with it.
func (c *inkChat) written() []story.ChatLine {
	w := &inkWritten{}
	w.container(c.p.Root)
	w.flush(c.p.Root)
	return w.out
}

// inkWritten collects an ink story's lines: line is the one being read,
// broken whether a line break came since it was last cleared, and expr
// and quiet how deep in an expression, or in a string or tag, it is.
type inkWritten struct {
	out         []story.ChatLine
	line        strings.Builder
	broken      bool
	expr, quiet int
}

// flush ends the line, in o.
func (w *inkWritten) flush(o *ink.Object) {
	if text := story.Plain(strings.TrimSpace(w.line.String())); text != "" {
		where := "the start"
		if n := ink.Named(o); n != "" {
			where = fmt.Sprintf("knot %q", n)
		}
		w.out = append(w.out, story.ChatLine{Where: where, Text: text})
	}
	w.line.Reset()
}

// container reads the content of c, and after it the parts only named.
func (w *inkWritten) container(c *ink.Object) {
	for _, o := range c.Content {
		switch o.Kind {
		case ink.KContainer:
			if last := len(o.Content) - 1; last >= 0 && o.Content[last].Kind == ink.KDivert && o.Content[last].Var {
				continue // what a choice's text begins with, not a line
			}
			w.container(o)
		case ink.KText:
			if w.quiet == 0 && w.expr == 0 {
				w.line.WriteString(o.Text)
			}
		case ink.KNewline:
			if w.quiet == 0 && w.expr == 0 {
				w.flush(o)
				w.broken = true
			}
		case ink.KCmd:
			switch o.Text {
			case "ev":
				w.expr++
			case "/ev":
				w.expr--
			case "str", "#":
				w.quiet++
			case "/str", "/#":
				w.quiet--
			case "out":
				if w.quiet == 0 {
					w.line.WriteString(story.Unknown)
				}
			}
		}
	}
	for _, o := range c.NamedOnly {
		if o.Name == ink.GlobalDeclName {
			continue
		}
		outer := w.line.String()
		w.line.Reset()
		was := w.broken
		w.broken = false
		w.container(o)
		if w.broken || strings.TrimSpace(outer) == "" && o.Knot() != c.Knot() {
			w.flush(o)
		} else if w.line.Len() > 0 { // a word or so of the line it is in
			outer += story.Unknown
		}
		w.line.Reset()
		w.line.WriteString(outer)
		w.broken = w.broken || was
	}
}

// inkPlay is a play of an inkChat, a story.ChatScript.
type inkPlay struct {
	c  *inkChat
	st *ink.State
	// echo is the text of the choice just taken, if the ink shows it
	// again as its next line, or as the start of it: * Not me -> next.
	echo string
}

// inkSpaces is a run of spaces in a line, one as ink shows it.
var inkSpaces = regexp.MustCompile(`[ \t]+`)

// inkLine is t, a line or a choice, with one space where it has several
// and none at its ends.
func inkLine(t string) string { return strings.TrimSpace(inkSpaces.ReplaceAllString(t, " ")) }

// takeEcho cuts echo off line, if it starts with it.
func (p *inkPlay) takeEcho(line string) string {
	rest, ok := strings.CutPrefix(line, p.echo)
	if ok && p.echo != "" && (rest == "" || strings.HasPrefix(rest, " ")) {
		line = strings.TrimSpace(rest)
	}
	p.echo = ""
	return line
}

func (p *inkPlay) Next() (string, bool, error) {
	for p.st.CanContinue() {
		line, err := p.st.Continue()
		if err != nil {
			return "", false, err
		}
		if line = inkLine(line); line == "" {
			continue
		}
		if line = p.takeEcho(line); line != "" {
			return story.Plain(line), true, nil
		}
	}
	return "", false, p.st.Err()
}

func (p *inkPlay) Choices() []story.Link {
	var out []story.Link
	for _, c := range p.st.Choices() {
		out = append(out, story.Link{Text: story.Plain(inkLine(c.Text))})
	}
	return out
}

func (p *inkPlay) Choose(i int) error {
	if cs := p.st.Choices(); i >= 0 && i < len(cs) {
		if o, err := p.c.p.At(cs[i].Path); err == nil && o.Flags&(ink.ChoiceHasStartContent|ink.ChoiceHasChoiceOnly) == ink.ChoiceHasStartContent {
			p.echo = inkLine(cs[i].Text)
		}
	}
	return p.st.Choose(i)
}

func (p *inkPlay) Offered() []string {
	var out []string
	for _, c := range p.st.Choices() {
		out = append(out, c.Path)
	}
	return out
}

// Set is story.ChatScript's. A variable that starts as a number takes only
// a number: ink can't compare one with text, so another answer leaves it
// as it is.
func (p *inkPlay) Set(name, value string) error {
	number := strings.TrimSpace(value)
	switch p.c.decl(name).Kind {
	case ink.KInt, ink.KFloat:
		if n, err := strconv.ParseInt(number, 10, 32); err == nil {
			return p.st.SetVar(name, ink.IntVal(int(n)))
		} else if f, err := strconv.ParseFloat(number, 32); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) {
			return p.st.SetVar(name, ink.FloatVal(float32(f)))
		}
		return nil
	}
	return p.st.SetVar(name, ink.StringVal(value))
}

func (p *inkPlay) Kept(names []string) story.Vars {
	out := story.Vars{}
	for _, n := range names {
		switch v, _ := p.st.Var(n); v.Kind {
		case ink.ValInt:
			if p.c.p.IsGlobal(n) {
				out[n] = float64(v.Int)
			}
		case ink.ValFloat:
			if f := float64(v.Float); !math.IsNaN(f) && !math.IsInf(f, 0) { // JSON can't save those
				out[n] = f
			}
		case ink.ValString:
			out[n] = v.Str
		}
	}
	return out
}

func (p *inkPlay) Rekeep(kept story.Vars) error {
	for n, x := range kept {
		if !p.c.p.IsGlobal(n) {
			continue
		}
		var v ink.Value
		switch x := x.(type) {
		case float64:
			if v = ink.IntVal(int(x)); float64(v.Int) != x || p.c.decl(n).Kind == ink.KFloat {
				v = ink.FloatVal(float32(x))
			}
		case string:
			v = ink.StringVal(x)
		default:
			continue
		}
		if err := p.st.SetVar(n, v); err != nil {
			return err
		}
	}
	return nil
}

func (p *inkPlay) Clone() story.ChatScript { return &inkPlay{p.c, p.st.Clone(), p.echo} }

func (p *inkPlay) Save() ([]byte, error) { return p.st.State(), nil }
