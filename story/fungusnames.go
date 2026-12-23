package story

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/robdevops/storyengine/internal/fungus"
)

// maxSpeakerName limits a SetText's name, in characters.
const maxSpeakerName = 40

// fNames holds each possible name of a speaker at one command: "" means
// its dialog box's original name. It is empty for unreached commands.
type fNames map[string]bool

func (n fNames) add(o fNames) (grew bool) {
	for name := range o {
		if !n[name] {
			n[name], grew = true, true
		}
	}
	return grew
}

// fRename follows one speaker's name through one scene's blocks.
type fRename struct {
	c        *fConv
	key      string
	label    int64
	in, out  map[*fBlock]fNames
	lines    map[*fungus.Cmd]fNames
	grew     bool
	entering map[*fBlock]bool // blocks another of the scene leads to
}

// findRenames tags lines following a SetText of their dialog box's name
// text, as when someone else speaks through that box. Each name lasts
// until another SetText or scene load. Lines reachable under several
// names keep their speaker's original.
func (c *fConv) findRenames() {
	c.renamed, c.renames = map[*fungus.Cmd]string{}, map[*fungus.Cmd]bool{}
	tags := map[string]string{} // by name
	for _, key := range slices.Sorted(maps.Keys(c.o.NameTexts)) {
		sp, ok := c.tags[key]
		if !ok || sp.Italic || c.o.Player != "" && strings.EqualFold(sp.Tag, c.o.Player) {
			continue
		}
		for _, s := range c.g.Scenes {
			label, ok := c.o.NameTexts[key][s.Index]
			if !ok {
				continue
			}
			var fbs []*fBlock
			any := false
			r := &fRename{c: c, key: key, label: label, in: map[*fBlock]fNames{}, out: map[*fBlock]fNames{},
				lines: map[*fungus.Cmd]fNames{}, entering: map[*fBlock]bool{}}
			for _, fb := range c.order {
				if fb.scene != s {
					continue
				}
				fbs = append(fbs, fb)
				r.in[fb], r.out[fb] = fNames{}, fNames{}
				for _, cm := range fb.cmds {
					if _, ok := r.name(s, cm); ok {
						c.renames[cm], any = true, true
					}
					for _, t := range r.targets(fb, cm) {
						if t != fb {
							r.entering[t] = true
						}
					}
				}
			}
			if !any {
				continue
			}
			// What nothing else in the scene leads to is where it starts.
			for _, fb := range fbs {
				if !r.entering[fb] {
					r.in[fb][""] = true
				}
			}
			for r.grew = true; r.grew; {
				r.grew = false
				for _, fb := range fbs {
					r.into(r.out[fb], r.seq(fb, fb.tree, maps.Clone(r.in[fb])))
				}
			}
			for _, fb := range fbs {
				for _, cm := range fb.cmds {
					names := r.lines[cm]
					if len(names) != 1 {
						if len(names) > 1 {
							c.notes["lines said under more than one name, kept as the speaker's own"]++
						}
						continue
					}
					for name := range names {
						if name == "" || name == sp.Name {
							continue
						}
						if tags[name] == "" {
							tags[name] = fmt.Sprintf("r%d", len(tags)+1)
							c.tags = maps.Clone(c.tags)
							c.tags["Fungus.SetText "+name] = FungusSpeaker{Tag: tags[name], Name: name}
						}
						c.renamed[cm] = tags[name]
					}
				}
			}
		}
	}
}

// into adds names to a block's, noting whether any was new.
func (r *fRename) into(to, names fNames) {
	if to.add(names) {
		r.grew = true
	}
}

// name is the name a SetText command gives the speaker, and whether it
// gives one: a plain text on one line, no longer than a name.
func (r *fRename) name(s *fungus.Scene, cm *fungus.Cmd) (string, bool) {
	if cm.Class != fcSetText || !fRef(cm.F, "text", "stringRef").Null() {
		return "", false
	}
	to := fRef(cm.F, "targetTextObject")
	if to.Null() || to.FileID != 0 || to.PathID != r.label && s.Owners[to.PathID] != r.label {
		return "", false
	}
	name := strings.TrimSpace(fStr(cm.F, "text", "stringVal"))
	if name == "" || fungusUnsafe.MatchString(name) || utf8.RuneCountInString(name) > maxSpeakerName {
		return "", false
	}
	return name, true
}

// targets are the blocks of the scene command cm of block fb leads to.
func (r *fRename) targets(fb *fBlock, cm *fungus.Cmd) []*fBlock {
	c := r.c
	var out []*fBlock
	if ch, ok := c.o.Chains[cm.Class]; ok {
		for _, n := range c.numbered(fb.scene, ch.Prefix) {
			out = append(out, c.listeners(fb.scene, nil, fmt.Sprintf("%s%d", ch.Prefix, n), n)...)
		}
		return out
	}
	switch cm.Class {
	case fcCall, fcMenu:
		if t := c.blocks[fb.scene.Block(fRef(cm.F, "targetBlock"))]; t != nil {
			out = append(out, t)
		}
	case fcInvoke:
		if t, _, _ := c.runOf(fb, cm); t != nil {
			out = append(out, t)
		}
	case fcSendMessage:
		var fc *fungus.Flowchart
		if fInt(cm.F, "messageTarget") == 0 {
			fc = fb.fc
		}
		out = c.listeners(fb.scene, fc, fStr(cm.F, "_message", "stringVal"), -1)
	}
	return out
}

// seq follows nodes from the names at their start to those at their end.
func (r *fRename) seq(fb *fBlock, nodes []fNode, names fNames) fNames {
	for _, n := range nodes {
		if n.cmd == nil {
			after, all := fNames{}, false
			for _, b := range n.branches {
				all = all || b.cond == nil
				after.add(r.seq(fb, b.body, maps.Clone(names)))
			}
			if !all {
				after.add(names)
			}
			names = after
			continue
		}
		cm := n.cmd
		if name, ok := r.name(fb.scene, cm); ok {
			if len(names) > 0 {
				names = fNames{name: true}
			}
			continue
		}
		if cm.Is(fcSay) && r.c.key(cm) == r.key {
			if r.lines[cm] == nil {
				r.lines[cm] = fNames{}
			}
			r.into(r.lines[cm], names)
		}
		ts := r.targets(fb, cm)
		for _, t := range ts {
			r.into(r.in[t], names)
		}
		mode := int64(-1)
		if cm.Class == fcCall {
			mode = fInt(cm.F, "callMode")
		}
		switch {
		case cm.Class == fcStop || cm.Class == fcStopFlow || mode == callStop || mode == callStopThenCall:
			return fNames{}
		case cm.Class == fcMenu || len(ts) == 0:
		default: // what follows is played after the block called
			after := fNames{}
			if mode == callContinue {
				after.add(names)
			}
			for _, t := range ts {
				after.add(r.out[t])
			}
			names = after
		}
	}
	return names
}
