package fungus

import (
	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/unity"
	"github.com/robdevops/storyengine/internal/unity/layout"
)

// How a persistent call passes its argument, as Unity's
// PersistentListenerMode numbers it.
const (
	modeVoid   = 1
	modeString = 5
	callOff    = 0 // UnityEventCallState.Off
)

// hotspots finds the scene's hotspots: the persistent calls of its
// script objects' events, in the order the file has them, that send a
// Fungus message. A call sends one when it calls a flowchart's
// SendFungusMessage or BroadcastFungusMessage with a string; or, given
// the game's code, a method of the game's own that passes its string on
// to one of them, or that sends a string field of its object.
func (r *reader) hotspots(s *Scene, objs []*object, byID map[int64]*object,
	gameObject func(unity.PPtr) (unity.GameObject, bool)) {
	for _, o := range objs {
		if !o.class.events {
			continue
		}
		v, ok := r.decode(o)
		if !ok {
			continue
		}
		g, _ := gameObject(o.mb.GameObject)
		active := o.mb.Enabled && g.Active
		calls(v, 0, func(c layout.Value) {
			if num(c, "m_CallState") == callOff {
				return
			}
			p := ref(c, "m_Target")
			t := byID[p.PathID]
			if p.FileID != 0 || t == nil {
				return
			}
			method := str(c, "m_MethodName")
			mode := num(c, "m_Mode")
			arg, _ := c.Get("m_Arguments", "m_StringArgument")
			h := Hotspot{Active: active}
			switch {
			case t.class.is(ClassFlowchart) && mode == modeString &&
				(method == sendMessage || method == broadcastMessage):
				h.Message = arg.String
				if method == sendMessage {
					h.Flowchart = s.flowcharts[t.id]
				}
			case r.code != nil && mode == modeString && r.passes(t, method):
				h.Message = arg.String
			case r.code != nil && mode == modeVoid:
				field := r.sendsField(t, method)
				if field == "" {
					return
				}
				tv, ok := r.decode(t)
				if !ok {
					return
				}
				h.Message = str(tv, field)
			default:
				return
			}
			if h.Message != "" {
				h.Label = h.Message
				s.Hotspots = append(s.Hotspots, h)
			}
		})
	}
}

// calls calls fn on each persistent call in v.
func calls(v layout.Value, depth int, fn func(layout.Value)) {
	if depth > 2*layout.MaxDepth+5 {
		return
	}
	switch v.Kind {
	case layout.KindStruct:
		if v.Type == callGroup {
			list, _ := v.Field("m_Calls")
			for _, c := range list.Items {
				fn(c)
			}
			return
		}
		for _, e := range v.Fields {
			calls(e.Value, depth+1, fn)
		}
	case layout.KindList:
		for _, i := range v.Items {
			calls(i, depth+1, fn)
		}
	}
}

// method is the code of method name of o's class, or of the nearest
// class it derives from that has one, taking params parameters.
func (r *reader) method(o *object, name string, params int) (*clr.Method, bool) {
	t, ok := r.code.Lookup(o.class.asm, o.script.Namespace, o.script.Class)
	for i := 0; ok && i < maxBases; i++ {
		for _, m := range t.Methods {
			if m.Name == name && m.Sig != nil && len(m.Sig.Params) == params {
				return m, true
			}
		}
		t, _, ok = r.code.Base(t)
	}
	return nil, false
}

// sends reports whether instruction i of m's code calls a flowchart's
// SendFungusMessage or BroadcastFungusMessage.
func sends(m *clr.Method, in clr.Instr) bool {
	if in.Op != clr.OpCall && in.Op != clr.OpCallvirt {
		return false
	}
	mem, ok := m.Type.Assembly.Member(in.Token())
	return ok && (mem.Is("Fungus", "Flowchart", sendMessage) || mem.Is("Fungus", "Flowchart", broadcastMessage))
}

// passes reports whether method name of o's class takes a string and
// sends it straight on as a Fungus message.
func (r *reader) passes(o *object, name string) bool {
	m, ok := r.method(o, name, 1)
	if !ok || m.Sig.Params[0].Elem != clr.ElemString {
		return false
	}
	ins, err := m.Instructions()
	if err != nil {
		return false
	}
	arg := clr.OpLdarg1
	if m.Static() {
		arg = clr.OpLdarg0
	}
	for i := 1; i < len(ins); i++ {
		if ins[i-1].Op == arg && sends(m, ins[i]) {
			return true
		}
	}
	return false
}

// sendsField is the string field of its own object that method name of
// o's class, taking nothing, sends as a Fungus message; "" if none.
func (r *reader) sendsField(o *object, name string) string {
	m, ok := r.method(o, name, 0)
	if !ok || m.Static() {
		return ""
	}
	ins, err := m.Instructions()
	if err != nil {
		return ""
	}
	for i := 2; i < len(ins); i++ {
		if ins[i-2].Op != clr.OpLdarg0 || ins[i-1].Op != clr.OpLdfld || !sends(m, ins[i]) {
			continue
		}
		mem, ok := m.Type.Assembly.Member(ins[i-1].Token())
		if ok && mem.Field != nil && mem.Field.Elem == clr.ElemString {
			return mem.Name
		}
	}
	return ""
}
