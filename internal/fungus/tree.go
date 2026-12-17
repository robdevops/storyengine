package fungus

import "github.com/robdevops/storyengine/internal/unity"

// maxParents is the most game objects above one that are looked
// through, for a tree that loops.
const maxParents = 256

// tree is a scene's tree of game objects, by their transforms.
type tree struct {
	trees map[int64]unity.Transform // each transform's place, by path id
	trOf  map[int64]int64           // a game object's transform
	up    map[int64]int64           // a transform's parent's
}

// readTree reads the tree of the scene in f.
func readTree(f *unity.SFile) *tree {
	t := &tree{trees: map[int64]unity.Transform{}, trOf: map[int64]int64{}, up: map[int64]int64{}}
	for _, ob := range f.Objects() {
		if ob.ClassID != unity.ClassTransform && ob.ClassID != unity.ClassRectTransform {
			continue
		}
		if tr, err := f.Transform(ob); err == nil && tr.GameObject.FileID == 0 {
			t.trees[ob.PathID] = tr
			t.trOf[tr.GameObject.PathID] = ob.PathID
		}
	}
	// A transform's parent is its father, else the one that has it as a
	// child.
	for id, tr := range t.trees {
		if !tr.Father.Null() && tr.Father.FileID == 0 {
			t.up[id] = tr.Father.PathID
		}
	}
	for id, tr := range t.trees {
		for _, c := range tr.Children {
			if _, ok := t.up[c.PathID]; !ok && c.FileID == 0 && !c.Null() {
				t.up[c.PathID] = id
			}
		}
	}
	return t
}

// children are the game objects right below game object g.
func (t *tree) children(g int64) []int64 {
	tr, ok := t.trOf[g]
	if !ok {
		return nil
	}
	var out []int64
	for _, c := range t.trees[tr].Children {
		if ct, ok := t.trees[c.PathID]; ok && c.FileID == 0 {
			out = append(out, ct.GameObject.PathID)
		}
	}
	return out
}

// parents are the game objects above game object g, nearest first.
func (t *tree) parents(g int64) []int64 {
	var out []int64
	tr, ok := t.trOf[g]
	for ok && len(out) < maxParents {
		tr, ok = t.up[tr]
		if !ok {
			break
		}
		p, found := t.trees[tr]
		if !found {
			break
		}
		out = append(out, p.GameObject.PathID)
	}
	return out
}
