package chatvm

import (
	"github.com/robdevops/storyengine/internal/clr"
)

// Profile is where a game saves what the player gives it before a
// chapter, outside the chapters' own code: the keys of its saved values
// (Prefs). Each is "" if the game's code has no such value, by the
// shapes Game.Profile looks for.
type Profile struct {
	// Name is the player's name, which the chapters read, and Screen
	// the name the chat shows the player's lines by. The game's sign-in
	// saves both, each trimmed, in one method.
	Name, Screen string
	// Icon is the picture the player picks for a chapter: an enum value,
	// saved as an int.
	Icon string
}

// Profile finds where the game saves the player's names and icon:
//
//   - the names: the one method, of any class, that saves two strings
//     to PlayerPrefs, each trimmed (String.Trim) just before, under two
//     keys; the name is the one whose getter (a method of the class of
//     saved values that reads it, with no parameters, and gives a
//     string) the chapters call, and the screen name the other; if the
//     chapters call both or neither, the first saved is the name;
//   - the icon: the one method of the class of saved values with no
//     parameters that gives an enum of the game's own and reads an int
//     from PlayerPrefs.
//
// A key is a string constant, or a static string field of the game's
// that its type's static constructor sets to one.
func (g *Game) Profile() Profile {
	var p Profile
	if g.Values == nil {
		return p
	}
	k := keys{a: g.Asm, fields: map[*clr.Field]string{}}
	var signIns [][]string
	for _, t := range g.Asm.Types {
		for _, m := range t.Methods {
			if saved := k.trimmedSaves(m); len(saved) == 2 && saved[0] != saved[1] {
				signIns = append(signIns, saved)
			}
		}
	}
	if len(signIns) == 1 {
		name, screen := signIns[0][0], signIns[0][1]
		read := k.chapterReads(g)
		if read[screen] && !read[name] {
			name, screen = screen, name
		}
		p.Name, p.Screen = name, screen
	}
	var icons []string
	for _, m := range g.Values.Methods {
		s := m.Sig
		if !m.Static() || s == nil || len(s.Params) != 0 || !g.ownEnum(s.Ret) {
			continue
		}
		if key, ok := k.reads(m, "GetInt"); ok {
			icons = append(icons, key)
		}
	}
	if len(icons) == 1 {
		p.Icon = icons[0]
	}
	return p
}

// ownEnum reports whether s is an enum the game's assembly defines.
func (g *Game) ownEnum(s *clr.Sig) bool {
	if s == nil || s.Elem != clr.ElemValueType {
		return false
	}
	t, ok := g.dom.Resolve(s.Type)
	return ok && t.Assembly == g.Asm && t.Extends != nil && t.Extends.Named().Is("System", "Enum")
}

// keys reads the keys code saves and reads values under.
type keys struct {
	a      *clr.Assembly
	fields map[*clr.Field]string // static fields' constants, as found
	read   map[*clr.Type]bool    // types whose static constructors are read
}

// key is the key in, an instruction that loads one, gives; false if it
// gives none.
func (k *keys) key(in clr.Instr) (string, bool) {
	switch in.Op {
	case clr.OpLdstr:
		return k.a.UserString(in.Token())
	case clr.OpLdsfld:
		mem, ok := k.a.Member(in.Token())
		if !ok {
			return "", false
		}
		f, ok := mem.Def.(*clr.Field)
		if !ok || f.Sig == nil || f.Sig.Elem != clr.ElemString {
			return "", false
		}
		k.constants(f.Type)
		s, ok := k.fields[f]
		return s, ok
	}
	return "", false
}

// constants reads the string constants t's static constructor sets its
// static fields to: each "ldstr; stsfld" pair.
func (k *keys) constants(t *clr.Type) {
	if k.read == nil {
		k.read = map[*clr.Type]bool{}
	}
	if k.read[t] {
		return
	}
	k.read[t] = true
	cctor := t.Method(".cctor")
	if cctor == nil {
		return
	}
	ins, err := cctor.Instructions()
	if err != nil {
		return
	}
	for i := 1; i < len(ins); i++ {
		if ins[i].Op != clr.OpStsfld || ins[i-1].Op != clr.OpLdstr {
			continue
		}
		mem, ok := t.Assembly.Member(ins[i].Token())
		if !ok {
			continue
		}
		f, ok := mem.Def.(*clr.Field)
		s, sok := t.Assembly.UserString(ins[i-1].Token())
		if ok && sok && f.Type == t {
			k.fields[f] = s
		}
	}
}

// reads is the key m reads with PlayerPrefs' method get: m's code is a
// key, a default (a constant), the call and a return.
func (k *keys) reads(m *clr.Method, get string) (string, bool) {
	ins, err := m.Instructions()
	if err != nil || len(ins) != 4 || ins[3].Op != clr.OpRet || ins[2].Op != clr.OpCall {
		return "", false
	}
	mem, ok := k.a.Member(ins[2].Token())
	if !ok || !mem.Is("UnityEngine", "PlayerPrefs", get) {
		return "", false
	}
	if _, isInt := ins[1].Int(); !isInt && ins[1].Op != clr.OpLdstr {
		return "", false
	}
	return k.key(ins[0])
}

// chapterReads are the keys whose getters, string methods of the class
// of saved values with no parameters, the chapters call.
func (k *keys) chapterReads(g *Game) map[string]bool {
	out := map[string]bool{}
	for _, cs := range g.chapterCalls() {
		for _, def := range cs {
			s := def.Sig
			if def.Type != g.Values || !def.Static() || len(s.Params) != 0 || s.Ret == nil || s.Ret.Elem != clr.ElemString {
				continue
			}
			if key, ok := k.reads(def, "GetString"); ok {
				out[key] = true
			}
		}
	}
	return out
}

// sval is a value on the stack as trimmedSaves follows it: a key, a
// trimmed string, or anything else.
type sval struct {
	key     string
	isKey   bool
	trimmed bool
}

// trimmedSaves are the keys m saves a trimmed string under with
// PlayerPrefs.SetString, in order: the call's value made by String.Trim
// right before it, its key loaded as a constant. It follows the stack
// through loads, field reads and calls; at any other instruction it
// forgets what it holds.
func (k *keys) trimmedSaves(m *clr.Method) []string {
	ins, err := m.Instructions()
	if err != nil {
		return nil
	}
	var out []string
	var st []sval
	pop := func(n int) {
		if n > len(st) {
			st = st[:0]
			return
		}
		st = st[:len(st)-n]
	}
	for _, in := range ins {
		if _, ok := in.Int(); ok {
			st = append(st, sval{})
			continue
		}
		switch in.Op {
		case clr.OpLdstr, clr.OpLdsfld:
			key, ok := k.key(in)
			st = append(st, sval{key: key, isKey: ok})
		case clr.OpLdarg0, clr.OpLdarg1, clr.OpLdarg2, clr.OpLdarg3, clr.OpLdargS, clr.OpLdarg,
			clr.OpLdloc0, clr.OpLdloc0 + 1, clr.OpLdloc0 + 2, clr.OpLdloc0 + 3, clr.OpLdlocS, clr.OpLdnull:
			st = append(st, sval{})
		case clr.OpLdfld:
			pop(1)
			st = append(st, sval{})
		case clr.OpCall, clr.OpCallvirt:
			mem, ok := k.a.Member(in.Token())
			if !ok || mem.Method == nil {
				st = st[:0]
				continue
			}
			ms := mem.Method
			n := len(ms.Params)
			if ms.HasThis {
				n++
			}
			switch {
			case mem.Is("System", "String", "Trim") && n == 1:
				pop(1)
				st = append(st, sval{trimmed: true})
				continue
			case mem.Is("UnityEngine", "PlayerPrefs", "SetString") && n == 2 && len(st) >= 2:
				if v, key := st[len(st)-1], st[len(st)-2]; v.trimmed && key.isKey {
					out = append(out, key.key)
				}
			}
			pop(n)
			if ms.Ret != nil && ms.Ret.Elem != clr.ElemVoid {
				st = append(st, sval{})
			}
		default:
			st = st[:0]
		}
	}
	return out
}
