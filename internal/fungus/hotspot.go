package fungus

import (
	"unicode/utf8"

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

// The kinds of an EventTrigger entry, as Unity's EventTriggerType
// numbers them, that a click or a press of Submit sets off.
const (
	pointerDown  = 2
	pointerUp    = 3
	pointerClick = 4
	submit       = 15
	noTrigger    = -1 // not an EventTrigger entry's call
)

// hotspots finds the scene's hotspots: the persistent calls of its
// script objects' events, in the order the file has them, that send a
// Fungus message. A call sends one when it calls a flowchart's
// SendFungusMessage or BroadcastFungusMessage with a string; or, given
// the game's code, a method of the game's own that passes its string on
// to one of them, or that sends a string field of its object.
func (r *reader) hotspots(s *Scene, tr *tree, objs []*object, byID map[int64]*object,
	gameObject func(unity.PPtr) (unity.GameObject, bool)) {
	for _, o := range objs {
		// A Fungus command's or handler's events are the flowchart's
		// doing, not a click's.
		if !o.class.events || o.class.fungusObject() {
			continue
		}
		v, ok := r.decode(o)
		if !ok {
			continue
		}
		g, _ := gameObject(o.mb.GameObject)
		active := o.mb.Enabled && g.Active
		var parents []Parent
		if o.mb.GameObject.FileID == 0 {
			for _, id := range tr.parents(o.mb.GameObject.PathID) {
				p := unity.PPtr{PathID: id}
				pg, ok := gameObject(p)
				// One that can't be read is taken as active.
				parents = append(parents, Parent{GameObject: p, Active: !ok || pg.Active})
			}
		}
		calls(v, 0, noTrigger, func(c layout.Value) {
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
			if (mode == modeVoid || mode == modeString) && method != "" {
				click := Click{Class: t.class.name, Asm: t.class.asm, Method: method, String: mode == modeString, Arg: arg.String, Target: t.id}
				if o.mb.GameObject.FileID == 0 {
					click.Source = o.mb.GameObject.PathID
				}
				s.Clicks = append(s.Clicks, click)
			}
			h := Hotspot{GameObject: o.mb.GameObject, Active: active, Parents: parents}
			switch {
			case t.class.is(ClassFlowchart) && mode == modeString &&
				(method == sendMessage || method == broadcastMessage):
				h.Message = arg.String
				if method == sendMessage {
					// Sent to a flowchart that can't be read, it reaches
					// nothing.
					if h.Flowchart = s.flowcharts[t.id]; h.Flowchart == nil {
						return
					}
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
				s.Hotspots = append(s.Hotspots, h)
			}
		})
	}
}

// hotspotLabels labels each of the scene's hotspots by the caption its
// button shows, once readClickText has read the scene's texts: the
// text on its own game object, else the one text in the tree below it;
// by its message if it has none, more than one, or one too long for a
// label.
func (s *Scene) hotspotLabels() {
	for i := range s.Hotspots {
		h := &s.Hotspots[i]
		h.Label = h.Message
		if h.GameObject.FileID != 0 || s.clickTree == nil {
			continue
		}
		if c := s.captionBelow(h.GameObject.PathID); c != "" && utf8.RuneCountInString(c) <= maxLabel {
			h.Label = c
		}
	}
}

// captionBelow is the caption of game object g, else the one caption in
// the tree below it; "" if there are none or several.
func (s *Scene) captionBelow(g int64) string {
	if c := s.clickText[g]; c != "" {
		return c
	}
	caption := ""
	seen := map[int64]bool{g: true}
	queue := s.clickTree.children(g)
	for len(queue) > 0 && len(seen) < maxDialogTree {
		o := queue[0]
		queue = queue[1:]
		if seen[o] {
			continue
		}
		seen[o] = true
		if c := s.clickText[o]; c != "" {
			if caption != "" && caption != c {
				return ""
			}
			caption = c
		}
		queue = append(queue, s.clickTree.children(o)...)
	}
	return caption
}

// calls calls fn on each persistent call in v that a click sets off:
// all of them but those of an EventTrigger entry of another kind, such
// as the pointer entering. trigger is the kind of the entry v is in.
func calls(v layout.Value, depth int, trigger int64, fn func(layout.Value)) {
	if depth > 2*layout.MaxDepth+5 {
		return
	}
	switch v.Kind {
	case layout.KindStruct:
		if _, ok := v.Field("callback"); ok {
			if _, ok := v.Field("eventID"); ok {
				trigger = num(v, "eventID")
			}
		}
		if v.Type == callGroup {
			switch trigger {
			case noTrigger, pointerDown, pointerUp, pointerClick, submit:
			default:
				return
			}
			list, _ := v.Field("m_Calls")
			for _, c := range list.Items {
				fn(c)
			}
			return
		}
		for _, e := range v.Fields {
			calls(e.Value, depth+1, trigger, fn)
		}
	case layout.KindList:
		for _, i := range v.Items {
			calls(i, depth+1, trigger, fn)
		}
	}
}

// method is the code of method name of o's class, or of the nearest
// class it derives from that has one, taking no parameter, or one
// string if str: the one a persistent call of that mode calls.
func (r *reader) method(o *object, name string, str bool) (*clr.Method, bool) {
	t, ok := r.code.Lookup(o.class.asm, o.script.Namespace, o.script.Class)
	for i := 0; ok && i < maxBases; i++ {
		for _, m := range t.Methods {
			if m.Name != name || m.Sig == nil {
				continue
			}
			if p := m.Sig.Params; (!str && len(p) == 0) || (str && len(p) == 1 && p[0].Elem == clr.ElemString) {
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
	m, ok := r.method(o, name, true)
	if !ok {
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
	m, ok := r.method(o, name, false)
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
