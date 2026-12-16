package fungus

import (
	"strings"
	"unicode/utf8"

	"github.com/robdevops/storyengine/internal/unity"
)

// The classes a dialog box is made of.
const (
	classSayDialog = "Fungus.SayDialog"
	classWriter    = "Fungus.Writer"
	classText      = "UnityEngine.UI.Text"
	classTMPText   = "TMPro.TMP_Text"
)

// The most game objects of a dialog's tree looked through, and the
// longest name a label may show, in characters.
const (
	maxDialogTree = 1000
	maxLabel      = 40
)

// Dialog is a dialog box of a scene that lines are said in, a Fungus
// SayDialog: the classes of the other scripts on its game object, by
// full name, and the name it shows beside each line. That is a text of
// its own besides the one its lines are written in: its name text if it
// has one, else another text in its tree. Named is false if it has no
// such text; Name is the text's, if it is a name, short and on one line.
type Dialog struct {
	Scripts []string
	Name    string
	Named   bool
}

// dialogs finds the scene's dialog boxes, in the order the file has
// them.
func (r *reader) dialogs(s *Scene, f *unity.SFile, objs []*object, byID map[int64]*object) {
	byGO := map[int64][]*object{}
	var says []*object
	for _, o := range objs {
		if o.mb.GameObject.FileID != 0 {
			continue
		}
		byGO[o.mb.GameObject.PathID] = append(byGO[o.mb.GameObject.PathID], o)
		if o.class.is(classSayDialog) {
			says = append(says, o)
		}
	}
	if len(says) == 0 {
		return
	}
	// Each game object's place in the tree, by its transform.
	trees := map[int64]unity.Transform{}
	trOf := map[int64]int64{} // a game object's transform
	for _, ob := range f.Objects() {
		if ob.ClassID != unity.ClassTransform && ob.ClassID != unity.ClassRectTransform {
			continue
		}
		if t, err := f.Transform(ob); err == nil && t.GameObject.FileID == 0 {
			trees[ob.PathID] = t
			trOf[t.GameObject.PathID] = ob.PathID
		}
	}
	for _, o := range says {
		d := Dialog{}
		gid := o.mb.GameObject.PathID
		skip := map[int64]bool{} // the game objects its lines are written in
		v, _ := r.decode(o)
		if t := byIDIn(byID, ref(v, "storyText")); t != nil {
			skip[t.mb.GameObject.PathID] = true
		}
		if p := ref(v, "storyTextGO"); !p.Null() && p.FileID == 0 {
			skip[p.PathID] = true
		}
		for _, c := range byGO[gid] {
			if c == o {
				continue
			}
			d.Scripts = append(d.Scripts, c.class.name)
			if c.class.is(classWriter) {
				if wv, ok := r.decode(c); ok {
					if p := ref(wv, "targetTextObject"); !p.Null() && p.FileID == 0 {
						skip[p.PathID] = true
					}
				}
			}
		}
		// Its name text, else the first other text in its tree.
		label := int64(-1)
		if t := byIDIn(byID, ref(v, "nameText")); t != nil {
			label = t.mb.GameObject.PathID
		} else if p := ref(v, "nameTextGO"); !p.Null() && p.FileID == 0 {
			label = p.PathID
		}
		if label < 0 || skip[label] {
			label = -1
			seen := map[int64]bool{}
			queue := []int64{gid}
			for len(queue) > 0 && len(seen) < maxDialogTree {
				g := queue[0]
				queue = queue[1:]
				if seen[g] {
					continue
				}
				seen[g] = true
				if !skip[g] && r.textOn(byGO[g]) != nil {
					label = g
					break
				}
				tr, ok := trOf[g]
				if !ok {
					continue
				}
				for _, c := range trees[tr].Children {
					if t, ok := trees[c.PathID]; ok && c.FileID == 0 {
						queue = append(queue, t.GameObject.PathID)
					}
				}
			}
		}
		if label >= 0 {
			if t := r.textOn(byGO[label]); t != nil {
				d.Named = true
				d.Name = r.labelOf(t)
			}
		}
		s.Dialogs = append(s.Dialogs, d)
	}
}

// byIDIn is the script object p refers to, among byID's; nil if none.
func byIDIn(byID map[int64]*object, p unity.PPtr) *object {
	if p.Null() || p.FileID != 0 {
		return nil
	}
	return byID[p.PathID]
}

// textOn is the text among objs, a game object's scripts; nil if none.
func (r *reader) textOn(objs []*object) *object {
	for _, o := range objs {
		if o.class.is(classText) || o.class.is(classTMPText) {
			return o
		}
	}
	return nil
}

// labelOf is the name text o shows; "" if it shows none, or more than a
// name.
func (r *reader) labelOf(o *object) string {
	v, ok := r.decode(o)
	if !ok {
		return ""
	}
	s := str(v, "m_Text")
	if s == "" {
		s = str(v, "m_text")
	}
	s = strings.TrimSpace(s)
	if strings.ContainsAny(s, "\r\n") || utf8.RuneCountInString(s) > maxLabel {
		return ""
	}
	return s
}
