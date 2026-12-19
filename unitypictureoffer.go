package main

import (
	"slices"
	"strings"

	"github.com/robdevops/storyengine/internal/clr"
	"github.com/robdevops/storyengine/internal/fungus"
)

// pictureOfferIn recognizes a picture sent from a command to a UI controller.
// Two scene click handlers on that controller must dismiss the same panel,
// and only the opening handler must read a sprite from that panel.
func pictureOfferIn(g *fungus.Game, command *clr.Type) bool {
	for _, receive := range managedCalls(command.Method("OnEnter")) {
		if receive.Type == command || !pictureMessage(receive) {
			continue
		}
		ns, name := receive.Type.Full()
		class := fullNameOf(ns, name)
		for _, scene := range g.Scenes {
			var handlers []*clr.Method
			for _, click := range scene.Clicks {
				if click.Class != class || !strings.EqualFold(click.Asm, receive.Type.Assembly.Name) || click.String {
					continue
				}
				if m := receive.Type.Method(click.Method); m != nil && !slices.Contains(handlers, m) {
					handlers = append(handlers, m)
				}
			}
			if pairedPictureHandlers(receive, handlers) {
				return true
			}
		}
	}
	return false
}

func pairedPictureHandlers(receive *clr.Method, handlers []*clr.Method) bool {
	for _, present := range managedCalls(receive) {
		panel := present.Type
		if panel == receive.Type || !pictureMessage(present) ||
			!slices.ContainsFunc(methodCalls(present), func(m *clr.Member) bool {
				return m.Is("UnityEngine.UI", "Image", "set_sprite")
			}) {
			continue
		}
		opens, dismisses := map[*clr.Method]bool{}, map[*clr.Method]bool{}
		for _, handler := range handlers {
			calls := managedCalls(handler)
			readsPicture := slices.ContainsFunc(calls, func(m *clr.Method) bool {
				return m.Type == panel && m.Sig != nil && len(m.Sig.Params) == 0 && isSprite(m.Sig.Ret)
			})
			for _, call := range calls {
				if call.Type == panel && call.Sig != nil && len(call.Sig.Params) == 0 &&
					call.Sig.Ret != nil && call.Sig.Ret.Elem == clr.ElemVoid {
					if readsPicture {
						opens[call] = true
					} else {
						dismisses[call] = true
					}
					if opens[call] && dismisses[call] {
						return true
					}
				}
			}
		}
	}
	return false
}

func pictureMessage(m *clr.Method) bool {
	if m.Sig == nil || len(m.Sig.Params) < 2 || len(m.Sig.Params) > 3 {
		return false
	}
	var sprites, texts int
	for _, arg := range m.Sig.Params {
		switch {
		case isSprite(arg):
			sprites++
		case arg.Elem == clr.ElemString:
			texts++
		case arg.Elem == clr.ElemBool:
			// A flag may accompany the picture and its text.
		default:
			return false
		}
	}
	return sprites == 1 && texts == 1
}

func isSprite(sig *clr.Sig) bool {
	return sig != nil && sig.Elem == clr.ElemClass && sig.Type.Is(nsUnity, "Sprite")
}

func managedCalls(m *clr.Method) []*clr.Method {
	var calls []*clr.Method
	for _, called := range methodCalls(m) {
		if callee, ok := called.Def.(*clr.Method); ok {
			calls = append(calls, callee)
		}
	}
	return calls
}

func methodCalls(m *clr.Method) []*clr.Member {
	if m == nil {
		return nil
	}
	instructions, err := m.Instructions()
	if err != nil {
		return nil
	}
	var calls []*clr.Member
	for _, in := range instructions {
		if in.Op != clr.OpCall && in.Op != clr.OpCallvirt {
			continue
		}
		mem, ok := m.Type.Assembly.Member(in.Token())
		if ok {
			calls = append(calls, mem)
		}
	}
	return calls
}

// pictureOfferContinues checks whether the command can continue its block
// independently of the notification's click handlers.
func pictureOfferContinues(command *clr.Type) bool {
	onEnter := command.Method("OnEnter")
	continues := func(e ilEvent) bool { return e.kind == evContinue }
	if slices.ContainsFunc(methodEvents(onEnter), continues) {
		return true
	}
	return slices.ContainsFunc(methodCalls(onEnter), func(m *clr.Member) bool {
		return m.Is(nsUnity, "MonoBehaviour", "StartCoroutine")
	}) && codeOf(command).has(continues)
}
