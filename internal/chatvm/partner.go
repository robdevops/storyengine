package chatvm

import (
	"slices"
	"strings"
	"unicode"

	"github.com/robdevops/storyengine/internal/clr"
)

// partner is the name the chat shows the partner's lines by; "" if the
// code doesn't say. It is a string constant that is loaded both by the
// code that sets up a line on the screen (a method, of a class that is
// stubbed, with a string and a message type among its parameters) and by
// the chapters, which show the partner's status by it. A constant with
// no letter, or that is markup ("[…", "#…"), is no name. If more than
// one is left, it is the one the chat window's own coroutines load too,
// as they say who is typing.
//
// A constant is as keys.key reads it: a literal, or a static string
// field that its type's static constructor sets to one.
func (g *Game) partner() string {
	k := keys{a: g.Asm, fields: map[*clr.Field]string{}}
	line, ok := g.dom.Resolve(g.Sender.Sig.Params[1].Named())
	if !ok {
		return ""
	}
	var rows, chapters []*clr.Method
	for _, t := range g.Asm.Types {
		if g.kept[t] {
			continue
		}
		for _, m := range t.Methods {
			if m.Sig == nil || enumerator(m.Sig.Ret) {
				continue
			}
			text, kind := false, false
			for _, p := range m.Sig.Params {
				text = text || p.Elem == clr.ElemString
				if p.Elem == clr.ElemValueType {
					t, ok := g.dom.Resolve(p.Named())
					kind = kind || ok && t == line
				}
			}
			if text && kind {
				rows = append(rows, m)
			}
		}
	}
	for _, c := range g.Code.Chapters {
		chapters = append(append(chapters, c.Type.Methods...), nestedMoveNexts(g.Asm, c.Type)...)
	}
	inChapters := k.names(chapters)
	var found []string
	for s := range k.names(rows) {
		if inChapters[s] {
			found = append(found, s)
		}
	}
	if len(found) > 1 {
		window := k.names(nestedMoveNexts(g.Asm, g.Display))
		found = slices.DeleteFunc(found, func(s string) bool { return !window[s] })
	}
	if len(found) != 1 {
		return ""
	}
	return strings.TrimSpace(found[0])
}

// names are the constants ms load that could be a name.
func (k *keys) names(ms []*clr.Method) map[string]bool {
	out := map[string]bool{}
	for _, m := range ms {
		ins, err := m.Instructions()
		if err != nil {
			continue
		}
		for _, in := range ins {
			s, ok := k.key(in)
			if ok && strings.ContainsFunc(s, unicode.IsLetter) && !strings.HasPrefix(s, "[") && !strings.HasPrefix(s, "#") {
				out[s] = true
			}
		}
	}
	return out
}
